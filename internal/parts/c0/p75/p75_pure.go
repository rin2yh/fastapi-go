//go:build !arm64 && !amd64

package p75

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p74"
	"unsafe"
)

func Fn773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cd, b, am, ce, N, O, an, P, ao, Q, cf, cg, ap, ch, aq, ci int32
	var ar, R, cj, E, ck, cl, cm, F, as, at, G, au, S, T, av, cn int32
	var aw, co, ax, e, c, ay, az, aA, cp, cq, p, aB, aC, B, cr, aD int32
	var aE, aF, cs, ct, cu, H, aG, aH, aI, cv, cw, cx, cy, aJ, aK, aL int32
	var aM, aN, cz, U, aO, cA, cB, aP, aQ, cC, cD, q, aR, aS, cE, cF int32
	var cG, cH, aT, aU, aV, aW, aX, cI, V, aY, cJ, cK, aZ, a0, cL, cM int32
	var d, a1, a2, cN, a3, a4, cO, cP, cQ, cR, cS, a5, W, cT, X, a6 int32
	var cU, cV, cW, cX, a7, cY, Y, a8, cZ, c0, a9, ba, c1, c2, r, bb int32
	var bc, c3, c4, c5, c6, bd, be, bf, bg, c7, bh, c8, bi, c9, da, k int32
	var db, dc, dd, de, bj, df, dg, dh, di, bk, u, dj, dk, Z, aa, bl int32
	var bm, bn, bo, C, ab, bp, bq, br, bs, bt, dl, dm, bu, dn, bv, do int32
	var i, ac, bw, ad, dp, z, bx, dq, dr, s, by, bz, bA, bB, ds, dt int32
	var du, dv, bC, bD, bE, bF, bG, bH, dw, I, dx, J, dy, dz, l, dA int32
	var dB, dC, dD, bI, dE, dF, n, dG, dH, dI, dJ, bJ, bK, bL, bM, dK int32
	var ae, bN, dL, dM, dN, af, bO, dO, dP, bP, bQ, bR, dQ, ag, bS, dR int32
	var dS, dT, ah, bT, dU, dV, bU, bV, bW, dW, ai, bX, dX, dY, dZ, aj int32
	var bY, d0, d1, v, w, bZ, b0, t, A, x, y, b1, b2, b3, ak, f int32
	var g, h, b4, b5, al, b6, j, o, b7, b8, K, b9, ca, L, cb, cc int32
	var D int32
	var d2 int64
	var d3 float64
	_, _, _ = cm, cr, cu
	cd = m.G0
	b = cd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	am = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	d2 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d2
	if l3 == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto i
	}
	if N == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 23866
	cr = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	aD = B + 6360
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	if l2 < 1 {
		goto Y
	}
	aE = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	if l2 < 1 {
		goto aa
	}
	aF = B + 30796
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, B+124823, b)
	a = m.M
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	aI = m.G1
	Fn389(m, aI+23847, 3667, aI+2451)
	a = m.M
	D = 0
f:
	m.G0 = b + 80
	return D
b:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b7 {
		goto p
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	if b8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b9 {
		goto k
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ca
	if ca != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		D = j
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cb {
		D = j
		goto f
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cc
	if cc != 0 {
		D = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	D = j
	goto f
l:
	b6 = m.G1
	Fn389(m, b6+23847, al, b6+2451)
	a = m.M
	j = 0
	o = e
	goto b
ac:
	cv = m.G31
	if p == cv {
		goto q
	}
	cw = m.G30
	if p == cw {
		goto q
	}
	cx = m.G5
	if p != cx {
		goto ad
	}
q:
	cy = m.G31
	aL = base.B2i32(p == cy)
ae:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if aL == 0 {
		goto af
	}
	cz = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[10])))
	aO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aO {
		j = U
		o = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aO + 1
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[10])))
	j = cB
	o = e
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay + 1
ag:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
ah:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	p = m.Env.PyObject_VectorcallMethod(m, cq, b+56, int32(-2147483647), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if p != 0 {
		goto ac
	}
	al = 3682
	goto l
m:
	switch l2 + -1 {
	case 0:
		S = 0
		goto t
	case 1:
		goto ai
	default:
		goto V
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
n:
	Q = 0
	cf = m.G1
	cg = Fn526(m, l3, l1+l2<<2, b+56, Q, b+72, l2, N, cf+23866, Q)
	a = m.M
	if cg < Q {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap != 0 {
		R = ap
		goto aj
	}
	ch = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aq {
		goto ak
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = aq + 1
ak:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	R = ar
aj:
	if l2 != 0 {
		e = R
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cj != 0 {
		e = R
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 23866
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 125401
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, E+124823, b+32)
	a = m.M
	goto i
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	goto n
U:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto o
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	if S != 0 {
		e = S
		goto g
	}
	cn = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aw {
		goto ao
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = aw + 1
ao:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	e = ax
	goto g
ai:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = au + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	S = G
	goto t
W:
	aD = B + 7330
	goto X
Y:
	aE = 1
	goto Z
aa:
	aF = B + 125401
	goto ab
a:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		j = f
		o = g
		goto b
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	if b5 != 0 {
		j = f
		o = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = f
	o = g
	goto b
d:
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	b3 = m.G1
	Fn389(m, b3+23847, A, b3+2451)
	a = m.M
	ak = 0
	if y == ak {
		j = ak
		o = x
		goto b
	}
	f = ak
	g = x
	h = y
	goto a
ad:
	aJ = 0
	aK = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if aJ <= aK {
		aL = aK
		goto ae
	}
	t = p
	A = 3682
	x = e
	y = aJ
	goto d
af:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 1
aq:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	q = m.Env.PyObject_VectorcallMethod(m, cD, b+56, int32(-2147483647), aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if q == 0 {
		al = 3684
		goto l
	}
	cE = m.G31
	if q == cE {
		goto w
	}
	cF = m.G30
	if q == cF {
		goto w
	}
	cG = m.G5
	if q != cG {
		goto ar
	}
w:
	cH = m.G31
	aV = base.B2i32(q == cH)
as:
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if aV == 0 {
		goto at
	}
	cI = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[11])))
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aY {
		j = V
		o = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aY + 1
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[11])))
	j = cK
	o = e
	goto b
ar:
	aT = 0
	aU = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if aT <= aU {
		aV = aU
		goto as
	}
	t = q
	A = 3684
	x = e
	y = aT
	goto d
at:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + 1
au:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, cM, b+56, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto y
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if d == 0 {
		al = 3686
		goto l
	}
	cN = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[5])))
	if d == a3 {
		goto av
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = m.G36
	if a4 != cO {
		goto aw
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cP&-6 != 8 {
		goto z
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = base.B2i32(cQ == 1)
A:
	if W == 0 {
		goto z
	}
av:
	cT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[6])))
	a6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a6 {
		f = X
		g = e
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a6 + 1
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[6])))
	f = cV
	g = e
	h = d
	goto a
B:
	f = 0
	g = b0
	h = d
	goto a
c:
	bZ = m.G1
	Fn389(m, bZ+23847, v, bZ+2451)
	a = m.M
	b0 = w
	goto B
z:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[7])))
	a7 = Fn548(m, d, cX, -1)
	a = m.M
	if 0 <= a7 {
		goto ax
	}
	v = 3689
	w = e
	goto c
aw:
	cR = m.G35
	if a4 == cR {
		d3 = *(*float64)(unsafe.Add(a, uint32(d)+8))
		W = base.F64_eq(d3, float64(1))
		goto A
	}
	cS = m.Env.PyObject_RichCompare(m, d, a3, int32(2))
	a = m.M
	a5 = Fn424(m, cS)
	a = m.M
	if 0 <= a5 {
		W = a5
		goto A
	}
	v = 3687
	w = e
	goto c
ax:
	if a7 == 0 {
		goto ay
	}
	cY = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[12])))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a8 {
		f = Y
		g = e
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a8 + 1
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[12])))
	f = c0
	g = e
	h = d
	goto a
ay:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
az:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	r = m.Env.PyObject_VectorcallMethod(m, c2, b+56, int32(-2147483647), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto C
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if r == 0 {
		v = 3691
		w = e
		goto c
	}
	c3 = m.G31
	if r == c3 {
		goto D
	}
	c4 = m.G30
	if r == c4 {
		goto D
	}
	c5 = m.G5
	if r != c5 {
		goto aA
	}
D:
	c6 = m.G31
	be = base.B2i32(r == c6)
aB:
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if be == 0 {
		goto aC
	}
	c7 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[13])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if bi == 0 {
		goto aD
	}
	c9 = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, bh)
	a = m.M
	k = c9
aE:
	if k != 0 {
		goto aF
	}
	v = 3692
	w = e
	goto c
aA:
	bd = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= bd {
		be = bd
		goto aB
	}
	t = r
	A = 3691
	x = e
	y = d
	goto d
F:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto G
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	if bU == 0 {
		goto aG
	}
	dW = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[14])))
	bX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bX {
		f = ai
		g = e
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bX + 1
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[14])))
	f = dY
	g = e
	h = d
	goto a
aC:
	df = m.G5
	if e != df {
		i = e
		goto aH
	}
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[15])))
	di = m.G5
	bk = 3697
	u = Fn383(m, dh)
	a = m.M
	if u == 0 {
		v = bk
		w = di
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dk = m.G43
	if dj == dk {
		goto aI
	}
	C = u
	ab = 0
	bp = b + 60
	bq = -2147483648
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	br = Fn400(m, C, bp, bq)
	a = m.M
	Fn369(m, ab)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto H
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	dl = m.G5
	if br == 0 {
		v = bk
		w = dl
		goto c
	}
	dm = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < bu {
		goto I
	}
	dn = m.G5
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = bv
	if bv != 0 {
		goto I
	}
	do = m.G5
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
I:
	i = br
aH:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		ad = ac
		goto aK
	}
	bw = ac + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	ad = bw
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	dp = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[9])))
	if z == 0 {
		goto aL
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bx + 1
aM:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[16])))
	s = m.Env.PyObject_VectorcallMethod(m, dr, b+56, int32(-2147483647), z)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	if s == 0 {
		goto h
	}
	ds = m.G31
	if s == ds {
		goto L
	}
	dt = m.G30
	if s == dt {
		goto L
	}
	du = m.G5
	if s != du {
		goto aN
	}
L:
	dv = m.G31
	bF = base.B2i32(s == dv)
aO:
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	dw = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[13])))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bF == 0 {
		goto aP
	}
	if J == 0 {
		goto aQ
	}
	dy = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	l = dy
aR:
	if l != 0 {
		goto aS
	}
	v = 3699
	w = i
	goto c
aD:
	da = m.Env.PyObject_GetAttr(m, c, bh)
	a = m.M
	k = da
	goto aE
aF:
	db = m.G31
	if k == db {
		goto N
	}
	dc = m.G30
	if k == dc {
		goto N
	}
	dd = m.G5
	if k != dd {
		goto aT
	}
N:
	de = m.G31
	bU = base.B2i32(k == de)
	goto F
aT:
	bj = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= bj {
		bU = bj
		goto F
	}
	t = k
	A = 3692
	x = e
	y = d
	goto d
aI:
	Z = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bl {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bl + 1
aU:
	bm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bm {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bm + 1
aV:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	C = Z
	ab = aa
	bp = b + 56
	bq = 1
	goto aJ
h:
	bE = m.G1
	Fn389(m, bE+23847, 3698, bE+2451)
	a = m.M
	b0 = i
	goto B
aL:
	if 1073741823 < ad {
		goto h
	}
	bD = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
aN:
	bC = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= bC {
		bF = bC
		goto aO
	}
	t = s
	A = 3698
	x = i
	y = d
	goto d
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		goto Q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	if bR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if bP == 0 {
		goto aW
	}
	dQ = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[17])))
	bS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bS {
		f = ag
		g = i
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bS + 1
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[17])))
	f = dS
	g = i
	h = d
	goto a
aP:
	if J == 0 {
		goto aX
	}
	dE = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	n = dE
aY:
	if n != 0 {
		goto aZ
	}
	v = 3704
	w = i
	goto c
aQ:
	dz = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	l = dz
	goto aR
aS:
	dA = m.G31
	if l == dA {
		goto R
	}
	dB = m.G30
	if l == dB {
		goto R
	}
	dC = m.G5
	if l != dC {
		goto a0
	}
R:
	dD = m.G31
	bP = base.B2i32(l == dD)
	goto P
a0:
	bI = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bI {
		bP = bI
		goto P
	}
	t = l
	A = 3699
	x = i
	y = d
	goto d
aX:
	dF = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	n = dF
	goto aY
aZ:
	dG = m.G31
	if n == dG {
		goto S
	}
	dH = m.G30
	if n == dH {
		goto S
	}
	dI = m.G5
	if n != dI {
		goto a1
	}
S:
	dJ = m.G31
	bK = base.B2i32(n == dJ)
a2:
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto T
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	if bK == 0 {
		goto a3
	}
	dK = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[18])))
	bN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bN {
		f = ae
		g = i
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bN + 1
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[18])))
	f = dM
	g = i
	h = d
	goto a
a1:
	bJ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bJ {
		bK = bJ
		goto a2
	}
	t = n
	A = 3704
	x = i
	y = d
	goto d
a3:
	dN = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[19])))
	bO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bO {
		f = af
		g = i
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bO + 1
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[19])))
	f = dP
	g = i
	h = d
	goto a
aW:
	dT = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[20])))
	bT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bT {
		f = ah
		g = i
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bT + 1
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[20])))
	f = dV
	g = i
	h = d
	goto a
aG:
	dZ = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[21])))
	bY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bY {
		f = aj
		g = e
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bY + 1
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[21])))
	f = d1
	g = e
	h = d
	goto a
}
func Fn1583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, cH, b, cI, ah, ai, aM, aj, cJ, cK, p, P, cL, cM, cN, Q int32
	var aN, c, ak, cO, aO, cP, aP, cQ, R, cR, cS, cT, aQ, aR, cU, g int32
	var al, aS, S, aT, cV, aU, aV, B, cW, cX, aW, aX, aY, aZ, q, a0 int32
	var cY, C, cZ, c0, c1, c2, c3, h, a1, a2, a3, a4, c4, c5, am, c6 int32
	var c7, c8, D, an, a5, a6, a7, c9, da, ao, e, a8, a9, db, dc, dd int32
	var de, ba, bb, bc, bd, be, bf, bg, df, ap, dg, E, bh, bi, dh, di int32
	var dj, aq, bj, F, dk, ar, r, dl, bk, as, bl, at, bm, dm, s, t int32
	var u, dn, bn, do, bo, dp, dq, i, bp, T, bq, dr, br, bs, v, ds int32
	var dt, bt, bu, bv, bw, w, bx, du, G, dv, dw, dx, dy, dz, d, by int32
	var bz, bA, bB, dA, dB, bC, H, bD, bE, bF, bG, bH, au, av, U, dC int32
	var V, dD, dE, dF, dG, aw, bI, dH, k, dI, dJ, dK, W, ax, bJ, l int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, dL, ay, dM, I, bT, az, aA int32
	var bU, bV, bW, bX, aB, J, bY, bZ, b0, b1, b2, aC, b3, b4, aD, b5 int32
	var b6, aE, b7, b8, b9, dN, dO, dP, aF, aG, n, dQ, dR, X, Y, ca int32
	var cb, cc, cd, y, K, ce, cf, aH, cg, ch, ci, cj, o, dS, dT, Z int32
	var aa, ck, cl, cm, cn, co, z, L, cp, aI, cq, cr, cs, ct, f, ab int32
	var cu, cv, N, x, A, ac, cw, cx, ad, cy, cz, cA, aJ, ae, af, cB int32
	var cC, j, ag, cD, cE, cF, O int32
	var dU, cG, aK int64
	_, _, _, _, _ = cN, cT, cW, da, ds
	aL = 0
	cH = m.G0
	b = cH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	cI = m.G1
	dU = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dU
	if l3 == aL {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto b
	}
	if ah == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 7434
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 125401
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, R+124823, b)
	a = m.M
b:
	cF = m.G1
	Fn1374(m, cF+7420, 666, cF+2848)
	a = m.M
	O = 0
f:
	m.G0 = b + 80
	return O
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	al = 672
	if g == 0 {
		N = al
		goto c
	}
	aS = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[23])))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[24])))
	if aT < 1 {
		goto v
	}
	cV = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if cV != 16 {
		goto v
	}
	aU = m.G1
	aV = aT + -1
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[24]))) = aV
	B = *(*int32)(unsafe.Add(a, uint32(aU+926532+aV<<2)+2708))
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(B))) = cG
	cW = m.Env.PyObject_Init(m, B, S)
	a = m.M
	m.Env.PyObject_GC_Track(m, B)
	a = m.M
	q = B
X:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a0 + 1
Y:
	cY = m.G2
	C = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[25])))
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[26])))
	c1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[27])))
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[28])))
	c3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[29])))
	h = Fn1568(m, cZ, cY+685, c0, q, c1, c2, c3)
	a = m.M
	if h == 0 {
		D = q
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+60)))
	c5 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(c5)
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	if c4 == am {
		goto Z
	}
	c6 = m.G1
	c7 = m.G25
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	m.Env.PyErr_SetString(m, c8, c6+62585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	x = am
	A = al
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cw {
		goto i
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx
	if cx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cy {
		goto j
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cz
	if cz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	cA = m.G1
	Fn1374(m, cA+7420, A, cA+2848)
	a = m.M
	aJ = 0
	if x == aJ {
		j = aJ
		goto e
	}
	ae = x
	af = aJ
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cB {
		j = af
		goto e
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cC
	if cC != 0 {
		j = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	j = af
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag == 0 {
		O = j
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cD {
		O = j
		goto f
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cE
	if cE != 0 {
		O = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	O = j
	goto f
ab:
	cU = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	g = cU
	goto u
ac:
	if p == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
k:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	cO = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[30])))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if aP == ak {
		goto ab
	}
	cQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	g = cQ
	goto u
s:
	if l2 != 1 {
		goto W
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aN {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	c = Q
	goto k
t:
	aj = 0
	cJ = m.G1
	cK = Fn1500(m, l3, l1+l2<<2, b+56, aj, b+52, l2, ah, cJ+7434, aj)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cK < aj {
		goto ac
	}
	if l2 != 0 {
		c = p
		goto k
	}
	if p != 0 {
		c = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 7434
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 125401
	cL = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, P+124823, b+32)
	a = m.M
	goto b
V:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aM {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aM + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	goto t
c:
	x = 0
	A = N
	goto d
a:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		N = f
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cu {
		N = f
		goto c
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cv
	if cv != 0 {
		N = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	N = f
	goto c
y:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	if bb == be {
		goto af
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[31])))
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[32])))
	dg = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, df, ap, dg)
	a = m.M
	if E == bf {
		goto ag
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bh + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	o = E
ai:
	dS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dT = m.G43
	if dS == dT {
		goto aj
	}
	co = b + 60
	z = 0
	L = o
	cp = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aI = Fn1366(m, L, co, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	if z == 0 {
		goto l
	}
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cq {
		goto l
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cr
	if cr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cs {
		goto A
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ct
	if ct != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if aI != 0 {
		j = aI
		goto e
	}
	f = 673
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	f = an
	goto a
Z:
	c9 = m.G5
	da = Fn1390(m, h, c9, b+56)
	a = m.M
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(ao)
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	if e == ao {
		x = ao
		A = al
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	db = m.G31
	if e == db {
		goto D
	}
	dc = m.G30
	if e == dc {
		goto D
	}
	dd = m.G5
	if e != dd {
		goto al
	}
D:
	de = m.G31
	bb = base.B2i32(e == de)
	goto y
h:
	an = 672
	a5 = m.G1
	Fn1374(m, a5+32629, an, a5+2848)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	f = an
	goto a
v:
	cX = *(*int32)(unsafe.Add(a, uint32(S)+152))
	aW = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, S, 0)
	a = m.M
	if aW != 0 {
		q = aW
		goto X
	}
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		D = aX
		goto h
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	D = aZ
	goto h
al:
	ba = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ba {
		bb = ba
		goto y
	}
	f = 672
	goto a
af:
	bj = b + 60
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(F)+92))
	ar = dk
am:
	r = *(*int32)(unsafe.Add(a, uint32(ar)))
	if r == 0 {
		goto an
	}
	dl = m.G5
	if r != dl {
		goto ao
	}
an:
	bk = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bk != 0 {
		ar = bk
		goto am
	}
	as = 0
	s = as
	t = as
	u = as
ap:
	dn = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[30])))
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bo == 0 {
		goto aq
	}
	dp = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	i = dp
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	if i != 0 {
		goto as
	}
	av = 0
	U = 679
E:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1343(m, dC)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	dD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1343(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	Fn1343(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	dE = m.G58
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = Fn1511(m, F, dF)
	a = m.M
	if dG == V {
		aG = U
		goto m
	}
	aw = m.G1
	Fn1374(m, aw+7420, U, aw+2848)
	a = m.M
	Fn1518(m, F, b+76, b+68, b+72)
	a = m.M
	bI = 682
	dH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[32])))
	k = Fn1361(m, dH)
	a = m.M
	if k == 0 {
		aG = bI
		goto m
	}
	dI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dJ = m.G43
	if dI == dJ {
		goto at
	}
	aB = 0
	J = k
	bY = -2147483647
	bZ = bj
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	b0 = Fn1366(m, J, bZ, bY)
	a = m.M
	Fn1343(m, aB)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto F
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	if b0 == 0 {
		aG = bI
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b3 {
		goto G
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = b4
	if b4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
G:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b5 {
		goto H
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = b6
	if b6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
H:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b7 {
		goto I
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = b8
	if b8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
I:
	Fn1512(m, F, t, s, u)
	a = m.M
	j = b0
	goto e
ag:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto J
	}
	dh = m.G11
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bi, di)
	a = m.M
	if dj != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	f = 673
	goto a
J:
	aq = Fn1377(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	if aq != 0 {
		o = aq
		goto ai
	}
	f = 673
	goto a
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ao:
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bl {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bl + 1
aw:
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bm {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bm + 1
ax:
	dm = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	s = r
	t = at
	u = dm
	goto ap
aq:
	dq = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	i = dq
	goto ar
K:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dR = m.G43
	if dQ == dR {
		goto ay
	}
	y = 0
	K = n
	ce = -2147483646
	cf = bj
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aH = Fn1366(m, K, cf, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	if y == 0 {
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cg {
		goto n
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ch
	if ch != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ci {
		goto L
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cj
	if cj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if aH != 0 {
		goto aA
	}
	x = l
	A = 684
	goto d
m:
	Fn1512(m, F, t, s, u)
	a = m.M
	f = aG
	goto a
aB:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto M
	}
	dN = m.G11
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, b9, dO)
	a = m.M
	if dP != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	x = l
	A = 684
	goto d
at:
	az = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bU + 1
aD:
	bV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bV {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bV + 1
aE:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	aB = aA
	J = az
	bY = 2
	bZ = b + 56
	goto au
g:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bK
	if t == bK {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto o
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto p
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if u == 0 {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	bS = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[31])))
	ay = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[33])))
	dM = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dL, ay, dM)
	a = m.M
	if I == bR {
		goto aB
	}
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bT + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	n = I
	goto K
O:
	if 1073741823 < ax {
		l = W
		goto g
	}
	bJ = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		l = W
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = W
	goto g
aG:
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	W = au
	ax = dK
	goto O
as:
	bp = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[34])))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[35])))
	if bq < 1 {
		goto P
	}
	dr = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if dr != 28 {
		goto P
	}
	br = m.G1
	bs = bq + -1
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[35]))) = bs
	v = *(*int32)(unsafe.Add(a, uint32(br+926532+bs<<2)+2744))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(v))) = aK
	ds = m.Env.PyObject_Init(m, v, T)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	w = v
aH:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bx + 1
aI:
	du = m.G2
	G = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[25])))
	dw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[36])))
	dx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[27])))
	dy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[28])))
	dz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[29])))
	d = Fn1568(m, dv, du+686, dw, w, dx, dy, dz)
	a = m.M
	if d == 0 {
		H = w
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto Q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto R
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dB = m.G21
	if dA != dB {
		goto aJ
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if bC <= 1073741823 {
		goto aK
	}
	l = d
	goto g
aJ:
	au = m.Env.PySequence_Tuple(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	if au != 0 {
		goto aG
	}
	av = d
	U = 677
	goto E
aK:
	bH = bC + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	W = d
	ax = bH
	goto O
r:
	bD = 678
	bE = m.G1
	Fn1374(m, bE+32629, bD, bE+2848)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		goto S
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bG
	if bG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	av = 0
	U = bD
	goto E
P:
	dt = *(*int32)(unsafe.Add(a, uint32(T)+152))
	bt = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, T, 0)
	a = m.M
	if bt != 0 {
		w = bt
		goto aH
	}
	bu = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < bv {
		H = bu
		goto r
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = bv + 1
	H = bw
	goto r
M:
	aF = Fn1377(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	if aF != 0 {
		n = aF
		goto K
	}
	x = l
	A = 684
	goto d
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
ay:
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ca {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ca + 1
aL:
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cb {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	y = X
	K = Y
	ce = 3
	cf = b + 56
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ae = l
	af = aH
	goto aa
aj:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ck {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck + 1
aN:
	cl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cl {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cl + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cm {
		goto U
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cn
	if cn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	co = b + 56
	z = Z
	L = aa
	cp = 2
	goto ak
}
func Fn1653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, e, A, ag, B, j, C, D, E, F, ah, ai, G, H, aj int32
	var o, I, J, ak, f, b, al, d, am, an, ao, h, p, q, K, L int32
	var r, s, N, t, ap, u, O, aq, P, v, Q, w, x, R, S, y int32
	var T, ar, c, k, as, at, U, l, i, V, W, X, au, Y, av, n int32
	var Z, aa, z, aw, ab, ax, ay, az, ac, ad, aA, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	Fn1655(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
l:
	ag = Fn1670(m, e)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ag != 0 {
		goto m
	}
k:
	ah = m.G29
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetNone(m, ai)
	a = m.M
m:
	G = 0
	H = 1
	aj = Fn1658(m, l0, G, l1, H)
	a = m.M
	switch aj + H {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = av
p:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	z = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[37])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 12016
r:
	if ab == ax {
		goto s
	}
	ad = ac
t:
	m.Env.PyErr_SetString(m, az, z+ad)
	a = m.M
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aA)
	goto j
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = m.G5
	if X != au {
		n = X
		goto p
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Y)
	return Y
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if J == I {
		g = G
		goto b
	}
	ak = m.G29
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	al = m.G22
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	if b == d {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if -1 < an {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if ao&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if K != f {
		q = K
		goto w
	}
	c = h
a:
	k = c
e:
	U = k
y:
	if U == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		g = i
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	as = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if as != 0 {
		goto d
	}
	at = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	U = at
	goto y
u:
	P = 1
	if b == d {
		c = P
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= Q {
		goto A
	}
	k = 0
	goto e
x:
	ap = m.G14
	if f == ap {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto B
	}
	c = h
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= L) {
		k = 0
		goto e
	}
	r = p + 16
	s = L + -1
D:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(N == f) | base.B2i32(N == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	aq = m.G14
	k = base.B2i32(d == aq)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if T != d {
		y = T
		goto E
	}
	c = P
	goto a
A:
	w = v + 16
	x = Q + -1
G:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(R == d)
	if R == d {
		c = S
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = S
	goto a
F:
	ar = m.G14
	c = base.B2i32(d == ar)
	goto a
q:
	ac = 12010
	goto r
s:
	ad = 12048
	goto t
}
func Fn1664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aB, b, aC, aD, c, H, aE, d, aF, aG, aH, aI, I, aJ, J, u int32
	var K, v, w, L, N, x, O, aK, k, P, y, z, Q, aL, R, A int32
	var g, aM, aN, aO, p, B, S, C, T, aP, U, D, V, aQ, W, l int32
	var E, aR, q, aS, X, Y, Z, r, aa, ab, ac, F, aT, aU, ad, aV int32
	var aW, aX, ae, aY, aZ, a0, f, af, ag, a1, ah, a2, ai, a3, a4, a5 int32
	var aj, a6, a7, a8, a9, ak, ba, e, al, am, h, an, ao, bb, G, s int32
	var ap, aq, bc, bd, n, ar, be, as, at, bf, i, bg, bh, bi, au, av int32
	var aw, t, bj, j, bk, bl, bm, ax, ay, az, aA, o int32
	_, _ = a0, bd
	aB = m.G0
	b = aB - 32
	m.G0 = b
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aD)
	if aC == 0 {
		goto u
	}
	Fn1655(m, l0)
	a = m.M
a:
	o = 0
f:
	m.G0 = b + 32
	return o
u:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
v:
	aE = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	if l1 == d {
		q = 1
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto j
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aH&64 == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < I {
		goto n
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aJ&64 == 0 {
		goto n
	}
	J = 1
	if l1 == d {
		k = J
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if u == 0 {
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= K {
		goto x
	}
	P = 0
y:
	q = P
i:
	if l5 == 0 {
		goto o
	}
	if q == 0 {
		goto o
	}
	aS = Fn1670(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == Z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if 0 <= aS {
		goto h
	}
z:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	bj = Fn1658(m, l0, t, b, t)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	switch bj {
	case 0:
		goto A
	case 1:
		o = j
		goto f
	default:
		goto a
	}
q:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto a
h:
	Fn1672(m, l1, l2, l3)
	a = m.M
	goto z
j:
	aR = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	q = aR
	goto i
n:
	if I&67108864 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= y {
		goto B
	}
	E = 0
r:
	q = E
	goto i
b:
	P = k
	goto y
w:
	x = l1
C:
	if x == 0 {
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if O != d {
		x = O
		goto C
	}
	k = J
	goto b
x:
	v = u + 16
	w = K + -1
E:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	N = base.B2i32(L == d)
	if L == d {
		k = N
		goto b
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto E
	}
	k = N
	goto b
D:
	aK = m.G14
	k = base.B2i32(d == aK)
	goto b
B:
	z = d + 16
	Q = y
F:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if l1 == aL {
		goto G
	}
	R = Q + -1
	if R != 0 {
		z = z + 4
		Q = R
		goto F
	}
	A = 0
H:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if -1 < aN {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aO&64 == 0 {
		goto c
	}
	p = 1
	if l1 == g {
		l = p
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if B == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if S < 1 {
		goto c
	}
	C = B + 16
	T = S
J:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP == g {
		l = p
		goto d
	}
	U = T + -1
	if U == 0 {
		goto c
	}
	C = C + 4
	T = U
	goto J
G:
	E = 1
	goto r
d:
	E = l
	goto r
K:
	l = 0
	goto d
c:
	W = A + 1
	if W != y {
		A = W
		goto H
	}
	goto K
I:
	D = l1
L:
	if D == 0 {
		goto M
	}
	V = *(*int32)(unsafe.Add(a, uint32(D)+128))
	if V != g {
		D = V
		goto L
	}
	l = p
	goto d
M:
	aQ = m.G14
	if g == aQ {
		l = p
		goto d
	}
	goto c
o:
	ac = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[39])))
	if F == aT {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[38])))
	if F != aU {
		goto O
	}
N:
	ad = Fn1664(m, c, l1, l2, l3, l4, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	h = ad
g:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if h == 0 {
		goto P
	}
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bb)
	o = h
	goto f
Q:
	Fn1659(m, l0)
	a = m.M
	goto h
O:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[40])))
	if F == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn1664(m, aX, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		h = ae
		goto g
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[41])))
	a0 = m.Env.PyObject_GetOptionalAttr(m, c, aZ, b)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto Q
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ah)
	o = ah
	goto f
R:
	if l4 == 0 {
		goto S
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a2)+64))
	if ai != 0 {
		goto T
	}
	a3 = m.Env.PyObject_Call(m, f, l4, int32(0))
	a = m.M
	e = a3
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		h = e
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		h = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = e
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	ba = Fn1636(m, f, b|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	e = ba
	goto e
T:
	a4 = m.G1
	a5 = m.Env.Py_EnterRecursiveCall(m, a4+19531)
	a = m.M
	if a5 != 0 {
		e = 0
		goto e
	}
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, f, l4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aj != 0 {
		e = aj
		goto e
	}
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 != 0 {
		e = 0
		goto e
	}
	a7 = m.G1
	a8 = m.G12
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+56327)
	a = m.M
	e = 0
	goto e
U:
	ak = 2
	goto V
P:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == G {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	bc = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bd = Fn1671(m, bc, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = 0
	be = Fn1658(m, l0, n, b+28, ar)
	a = m.M
	if n == ar {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bf)
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch be {
	case 0:
	case 1:
		o = i
		goto f
	default:
		goto a
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[37])))
	au = 0
	Fn1662(m, i, base.B2i32(bh == bi), au)
	a = m.M
	if i == au {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw == 0 {
		aA = i
		goto q
	}
	goto a
A:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[37])))
	ax = 0
	Fn1662(m, j, base.B2i32(bl == bm), ax)
	a = m.M
	if j == ax {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto a
	}
	aA = j
	goto q
}
func Fn1670(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, w, e, x, y, z, A, B, C, D, k, E, g, h, l int32
	var n, F, G, H, I, J, K, L, N, O, f, i, P, o, p, q int32
	var c, r, s, Q, d, j, t, u int32
	_ = O
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	w = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[39])))
	if e != x {
		goto e
	}
	y = Fn1653(m, l0, b+4)
	a = m.M
	c = y
a:
	r = -1
	if c == r {
		goto f
	}
	s = 0
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = Q
	j = s
c:
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	m.G0 = b + 16
	return j
e:
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	if e == A {
		B = Fn1653(m, l0, b+4)
		a = m.M
		c = B
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[40])))
	if e != D {
		goto h
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = Fn1653(m, E, b+8)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == k {
		c = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < l {
		c = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	if n != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = g
	goto a
h:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[42])))
	if e == G {
		H = Fn1674(m, l0, b)
		a = m.M
		d = H
		j = 0
		goto c
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[43])))
	if e == J {
		K = Fn1675(m, l0, b)
		a = m.M
		d = K
		j = 0
		goto c
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[44])))
	O = m.Env.PyObject_GetOptionalAttr(m, l0, N, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto i
	}
	i = 0
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn1636(m, f, b+8|4, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if o != 0 {
		c = 0
		goto a
	}
	c = -1
	goto a
f:
	s = r
	goto g
}
func Fn1674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G29
	k = Fn1679(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G22
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G29
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G63
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+12048)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G14
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G14
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G14
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G14
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G14
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn1675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G29
	k = Fn1680(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G22
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G29
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G63
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+12048)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G14
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G14
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G14
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G14
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G14
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn1679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, p, q, r, s, t, c, u, e, v, w, x, f, g, d int32
	var y, h, z, i, j, A, B, C, D, E, k, F, l, n int32
	_ = x
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch p {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = q
f:
	d = 0
	switch l2 + -1 {
	case 0:
		i = d
		j = d
		goto a
	case 1:
		h = d
		goto b
	case 2:
		goto g
	default:
	}
	C = m.G1
	D = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+21297)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn1681(m, F, k, 0)
	a = m.M
	if l != 0 {
		n = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
c:
	n = 0
i:
	m.G0 = b + 16
	return n
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+70)))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5709
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+64281, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+124995)
	a = m.M
	goto c
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	g = c
	goto f
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn1664(m, g, A, i, j, 0, 1)
	a = m.M
	k = B
	goto h
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = z
	j = h
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = y
	goto b
}
func Fn1680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, i, Z, aa, ab, ac, ad, l, ae, af, y, z, ag, ah, ai, A int32
	var B, n, aj, C, ak, D, E, al, f, am, an, ao, ap, aq, ar, as int32
	var F, at, G, au, H, av, I, J, aw, K, L, ax, ay, az, N, aA int32
	var j, b, aB, g, aC, d, aD, aE, aF, h, o, p, O, P, q, r int32
	var Q, s, aG, t, R, aH, S, u, T, v, w, U, V, x, W, aI int32
	var c, k, aJ, aK, X, aL, aM, e int32
	_ = ai
	Y = m.G0
	i = Y - 16
	m.G0 = i
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch Z {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = aa
m:
	n = 0
	switch l2 + -1 {
	case 0:
		D = n
		E = n
		goto e
	case 1:
		C = n
		goto f
	case 2:
		goto n
	default:
	}
	aq = m.G1
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+21297)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn1681(m, au, G, 0)
	a = m.M
	if H != 0 {
		e = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+70)) = uint8(I)
	e = I
b:
	m.G0 = i + 16
	return e
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+70)))
	if ae == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = m.G1
	if af != 0 {
		goto q
	}
	z = 73993
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+64281, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+124948)
	a = m.M
	e = 0
	goto b
p:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+70)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = l
	goto m
q:
	z = 4763
	goto r
h:
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	if b == 0 {
		e = j
		goto b
	}
	aB = m.G63
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = m.G29
	if b == g {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b == d {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto i
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aF&64 == 0 {
		goto i
	}
	if g == 0 {
		goto s
	}
	h = 1
	if b == g {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto t
	}
	p = b
u:
	if p == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if O != g {
		p = O
		goto u
	}
	c = h
a:
	k = c
d:
	X = k
w:
	if X == 0 {
		e = j
		goto b
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aL = m.G22
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetNone(m, aM)
	a = m.M
	e = j
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	N = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aA)+70)) = uint8(N)
	j = N
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	J = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aw)+70)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ax = m.G1
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+12010)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn1664(m, B, al, D, E, 0, 1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am != 0 {
		G = f
		goto o
	}
	if f == 0 {
		goto g
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[45])))
	if ao == ap {
		goto x
	}
	j = f
	goto h
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = ak
	E = C
	goto e
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = aj
	goto f
i:
	aJ = m.Env.PyErr_GivenExceptionMatches(m, b, g)
	a = m.M
	if aJ != 0 {
		goto c
	}
	aK = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	X = aK
	goto w
s:
	S = 1
	if b == d {
		c = S
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= T {
		goto z
	}
	k = 0
	goto d
v:
	aG = m.G14
	if g == aG {
		c = h
		goto a
	}
	t = b
A:
	if t == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if R != d {
		t = R
		goto A
	}
	c = h
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= P) {
		k = 0
		goto d
	}
	q = o + 16
	r = P + -1
C:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(Q == g) | base.B2i32(Q == d)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	c = s
	goto a
B:
	aH = m.G14
	k = base.B2i32(d == aH)
	goto d
y:
	x = b
D:
	if x == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if W != d {
		x = W
		goto D
	}
	c = S
	goto a
z:
	v = u + 16
	w = T + -1
F:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = base.B2i32(U == d)
	if U == d {
		c = V
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	c = V
	goto a
E:
	aI = m.G14
	c = base.B2i32(d == aI)
	goto a
}
func Fn2273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cB, b, cC, ac, ad, aD, cD, cE, x, J, cF, cG, cH, K, aE int32
	var n, aF, F, cI, ae, y, cJ, aG, af, L, cK, cL, cM, aH, aI, aJ int32
	var ag, aK, cN, ah, o, p, cO, aL, cP, aM, cQ, cR, q, cS, aN, cT int32
	var aO, cU, cV, c, aP, aQ, aR, aS, cW, ai, cX, N, aT, aU, cY, cZ int32
	var c0, aV, aW, aj, c1, c2, c3, aX, z, c4, c5, c6, aY, aZ, c7, c8 int32
	var k, a0, a1, a2, ak, al, a3, a4, am, c9, da, O, a5, an, a6, a7 int32
	var a8, ao, ap, a9, ba, P, aq, bb, bc, ar, as, bd, be, G, db, dc int32
	var dd, bf, bg, bh, s, i, bi, de, at, df, bj, dg, dh, au, bk, di int32
	var dj, dk, dl, av, bl, t, bm, bn, dm, bo, dn, bp, do, dp, A, bq int32
	var br, h, bs, bt, aw, dq, bu, bv, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, Q, dC, R, ax, bw, j, ay, dD, bx, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, dO, S, r, by, bz, dP, bA, dQ, dR, bB int32
	var bC, bD, bE, bF, l, bG, bH, bI, bJ, bK, T, dS, dT, u, bL, az int32
	var bM, bN, bO, bP, bQ, dU, dV, bR, dW, dX, dY, dZ, B, d0, d1, U int32
	var aA, bS, bT, bU, bV, H, E, bW, bX, aB, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, V, C, D, b6, b7, W, b8, b9, ca, cb, cc, cd, f, d int32
	var e, g, ce, X, cf, cg, ch, ci, cj, ck, Y, cl, cm, Z, cn, co int32
	var aa, cp, cq, cr, cs, ct, cu, cv, v, w, cw, cx, ab, cy, cz, cA int32
	var I int32
	var d2 int64
	_, _, _ = cH, cM, dZ
	aC = 0
	cB = m.G0
	b = cB - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	cC = m.G1
	d2 = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d2
	if l3 == aC {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto b
	}
	if ac == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L + 106553
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L + 125401
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, L+124823, b+16)
	a = m.M
b:
	cA = m.G1
	Fn2190(m, cA+106368, 44, cA+1291)
	a = m.M
	I = 0
c:
	m.G0 = b + 112
	return I
x:
	cO = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[47])))
	cP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if aM == 0 {
		goto V
	}
	cQ = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, n, aL)
	a = m.M
	q = cQ
W:
	if q == 0 {
		goto y
	}
	cS = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[48])))
	cT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if aO == 0 {
		goto X
	}
	cU = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, q, aN)
	a = m.M
	c = cU
Y:
	if c == 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	aS = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[49])))
	ai = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[50])))
	cX = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cW, ai, cX)
	a = m.M
	if N == aR {
		goto Z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aT {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aT + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
ab:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 0 {
		goto ac
	}
	db = m.G1
	dc = m.G6
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	m.Env.PyErr_SetString(m, dd, db+55529)
	a = m.M
	bf = 52
ad:
	bg = 0
	f = bf
	d = bg
	e = bg
	g = c
a:
	ce = *(*int32)(unsafe.Add(a, uint32(F)+92))
	X = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ah
	if X == 0 {
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		goto f
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cg
	if cg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto g
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	if p == 0 {
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cj {
		goto h
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 0 {
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		goto i
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
i:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z == 0 {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cn {
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = co
	if co != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
k:
	if d == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if e == 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto m
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	cv = m.G1
	Fn2190(m, cv+106368, f, cv+1291)
	a = m.M
	v = g
	w = 0
d:
	if v == 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cw {
		goto n
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cx
	if cx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		I = w
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cy {
		I = w
		goto c
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cz
	if cz != 0 {
		I = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	I = w
	goto c
ae:
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
af:
	ag = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aK + 1
ag:
	cN = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	ah = y
	o = ag
	p = cN
	goto x
ah:
	if x == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
o:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(F)+92))
	ae = cI
ai:
	y = *(*int32)(unsafe.Add(a, uint32(ae)))
	if y == 0 {
		goto aj
	}
	cJ = m.G5
	if y != cJ {
		goto ae
	}
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aG != 0 {
		ae = aG
		goto ai
	}
	af = 0
	ah = af
	o = af
	p = af
	goto x
v:
	if l2 != 1 {
		goto U
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aE + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	n = K
	goto o
w:
	cD = m.G1
	cE = Fn2267(m, l3, l1+l2<<2, b+80, b+68, l2, ac, cD+106553)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cE < 0 {
		goto ah
	}
	if l2 != 0 {
		n = x
		goto o
	}
	if x != 0 {
		n = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 106553
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 125401
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, J+124823, b+48)
	a = m.M
	goto b
T:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aD {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	goto w
V:
	cR = m.Env.PyObject_GetAttr(m, n, aL)
	a = m.M
	q = cR
	goto W
e:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	W = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ah
	if W == b6 {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b8 {
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b9
	if b9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	if o == 0 {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if p == 0 {
		v = C
		w = D
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		v = C
		w = D
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		v = C
		w = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	v = C
	w = D
	goto d
A:
	f = 50
	d = 0
	e = b5
	g = c
	goto a
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bh + 1
am:
	s = 52
	i = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if i != 0 {
		goto an
	}
	f = s
	d = G
	e = 0
	g = c
	goto a
y:
	Fn2172(m, q)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	c1 = m.G11
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = Fn2274(m, F, c2)
	a = m.M
	if c3 != 0 {
		goto ao
	}
	ak = 46
	al = aj
B:
	a3 = 0
	f = ak
	d = a3
	e = al
	g = a3
	goto a
X:
	cV = m.Env.PyObject_GetAttr(m, q, aN)
	a = m.M
	c = cV
	goto Y
Z:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto C
	}
	cY = m.G11
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, aU, cZ)
	a = m.M
	if c0 != 0 {
		goto ap
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	b5 = aV
	goto A
C:
	aW = Fn2192(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	if aW != 0 {
		goto ab
	}
	bf = 50
	goto ad
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
aq:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a4 + 1
ar:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	O = m.Env.PyObject_VectorcallMethod(m, da, b+80, int32(-2147483647), am)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto r
	}
	an = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		a7 = an
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		goto r
	}
	a7 = a6
as:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	ao = 0
	if O == ao {
		f = a2
		d = ao
		e = am
		g = ao
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ar = b + 100
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bd {
		V = ar
		C = P
		D = O
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = be
	if be != 0 {
		V = ar
		C = P
		D = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	V = ar
	C = P
	D = O
	goto e
ao:
	aX = m.G1
	Fn2190(m, aX+106368, 46, aX+1291)
	a = m.M
	Fn2275(m, F, b+108, b+104, b+100)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z == 0 {
		c4 = m.G1
		c5 = m.G6
		c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
		m.Env.PyErr_SetString(m, c6, c4+55529)
		a = m.M
		ak = 48
		al = aj
		goto B
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aY + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	k = Fn2193(m, c8, b+84, -2147483646)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	a2 = 48
	if k != 0 {
		goto aq
	}
	ak = a2
	al = aZ
	goto B
an:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = G
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bi + 1
au:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = n
	de = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[52])))
	df = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(df)+64))
	if bj == 0 {
		goto av
	}
	dg = m.G1
	dh = m.Env.Py_EnterRecursiveCall(m, dg+19531)
	a = m.M
	if dh == 0 {
		goto aw
	}
	f = s
	d = 0
	e = i
	g = c
	goto a
G:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	dm = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[51])))
	dn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bp == 0 {
		goto ax
	}
	do = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, t, bo)
	a = m.M
	A = do
ay:
	if A != 0 {
		goto az
	}
	f = s
	d = t
	e = 0
	g = c
	goto a
av:
	av = 0
	bl = m.Env.PyObject_Call(m, at, i, av)
	a = m.M
	if bl == av {
		f = s
		d = av
		e = i
		g = c
		goto a
	}
	t = bl
	goto G
aw:
	au = 0
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, at, i, au)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bk != 0 {
		t = bk
		goto G
	}
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di != 0 {
		f = s
		d = au
		e = i
		g = c
		goto a
	}
	dj = m.G1
	dk = m.G12
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	m.Env.PyErr_SetString(m, dl, dj+56327)
	a = m.M
	f = s
	d = au
	e = i
	g = c
	goto a
ax:
	dp = m.Env.PyObject_GetAttr(m, t, bo)
	a = m.M
	A = dp
	goto ay
az:
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	h = Fn2193(m, A, b+80|4, -2147483648)
	a = m.M
	if h == 0 {
		f = s
		d = 0
		e = A
		g = c
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dq = m.G17
	if aw != dq {
		goto aA
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if bu <= 1073741823 {
		goto aB
	}
	j = h
s:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = m.G17
	if ay != dD {
		goto aC
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		r = c
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bx + 1
	r = c
K:
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	dP = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	bA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bC = 25
	bD = 31
	bE = 2
	bF = 7
	l = Fn2268(m, b+80, 5, dQ+dR+98, bB<<(uint(bC)%32)>>(uint(bD)%32)+int32(uint32(bB)>>(uint(bE)%32))&bF|(bA<<(uint(bC)%32)>>(uint(bD)%32)+int32(uint32(bA)>>(uint(bE)%32))&bF))
	a = m.M
	if l != 0 {
		goto aD
	}
	f = 51
	d = r
	e = j
	g = c
	goto a
L:
	if 1073741823 < ax {
		j = R
		goto s
	}
	bw = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		j = R
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = R
	goto s
aA:
	dr = m.G36
	if aw != dr {
		goto aE
	}
	ds = m.G36
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+44))
	du = m.T0[dt].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	Q = du
M:
	if Q != 0 {
		goto aF
	}
	f = s
	d = h
	e = 0
	g = c
	goto a
aB:
	bv = bu + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	R = h
	ax = bv
	goto L
aE:
	dv = m.G35
	if aw == dv {
		dw = m.G35
		dx = *(*int32)(unsafe.Add(a, uint32(dw)+44))
		dy = m.T0[dx].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		Q = dy
		goto M
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[55])))
	dB = m.Env.PyObject_Format(m, h, dA)
	a = m.M
	Q = dB
	goto M
aF:
	dC = *(*int32)(unsafe.Add(a, uint32(h)))
	R = Q
	ax = dC
	goto L
aC:
	dE = m.G36
	if ay != dE {
		goto aG
	}
	dF = m.G36
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+44))
	dH = m.T0[dG].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	S = dH
N:
	if S != 0 {
		r = S
		goto K
	}
	f = 56
	d = 0
	e = j
	g = c
	goto a
aG:
	dI = m.G35
	if ay == dI {
		dJ = m.G35
		dK = *(*int32)(unsafe.Add(a, uint32(dJ)+44))
		dL = m.T0[dK].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		S = dL
		goto N
	}
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[55])))
	dO = m.Env.PyObject_Format(m, c, dN)
	a = m.M
	S = dO
	goto N
aD:
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto O
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto P
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bK + 1
aH:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	u = m.Env.PyObject_VectorcallMethod(m, dT, b+72, int32(-2147483647), T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto t
	}
	az = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		bN = az
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto t
	}
	bN = bM
aI:
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	bP = 57
	if u == 0 {
		f = bP
		d = 0
		e = T
		g = c
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dU = m.G17
	if bQ == dU {
		goto aJ
	}
	dV = m.G5
	if u != dV {
		bR = m.G1
		dW = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = bR + 30862
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = dW
		dX = m.G10
		dY = *(*int32)(unsafe.Add(a, uint32(dX)))
		dZ = m.Env.PyErr_Format(m, dY, bR+30561, b)
		a = m.M
		f = bP
		d = 0
		e = T
		g = c
		goto a
	}
aJ:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d1 = m.G43
	if d0 == d1 {
		goto aK
	}
	H = B
	E = 0
	bW = -2147483647
	bX = b + 76
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	aB = Fn2193(m, H, bX, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	if E == 0 {
		goto u
	}
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		goto u
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bZ
	if bZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if aB != 0 {
		V = b + 108
		C = c
		D = aB
		goto e
	}
	b5 = b2
	goto A
aK:
	U = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bS {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bS + 1
aM:
	bT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bT {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bT + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bU {
		goto S
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bV
	if bV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	H = U
	E = aA
	bW = 2
	bX = b + 72
	goto aL
}
func Fn2399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, e, A, ag, B, j, C, D, E, F, ah, ai, G, H, aj int32
	var o, I, J, ak, f, b, al, d, am, an, ao, h, p, q, K, L int32
	var r, s, N, t, ap, u, O, aq, P, v, Q, w, x, R, S, y int32
	var T, ar, c, k, as, at, U, l, i, V, W, X, au, Y, av, n int32
	var Z, aa, z, aw, ab, ax, ay, az, ac, ad, aA, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	Fn2401(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
l:
	ag = Fn2415(m, e)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ag != 0 {
		goto m
	}
k:
	ah = m.G29
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetNone(m, ai)
	a = m.M
m:
	G = 0
	H = 1
	aj = Fn2404(m, l0, G, l1, H)
	a = m.M
	switch aj + H {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = av
p:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	z = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[57])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[58])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 12016
r:
	if ab == ax {
		goto s
	}
	ad = ac
t:
	m.Env.PyErr_SetString(m, az, z+ad)
	a = m.M
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aA)
	goto j
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = m.G5
	if X != au {
		n = X
		goto p
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Y)
	return Y
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if J == I {
		g = G
		goto b
	}
	ak = m.G29
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	al = m.G22
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	if b == d {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if -1 < an {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if ao&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if K != f {
		q = K
		goto w
	}
	c = h
a:
	k = c
e:
	U = k
y:
	if U == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		g = i
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	as = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if as != 0 {
		goto d
	}
	at = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	U = at
	goto y
u:
	P = 1
	if b == d {
		c = P
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= Q {
		goto A
	}
	k = 0
	goto e
x:
	ap = m.G14
	if f == ap {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto B
	}
	c = h
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= L) {
		k = 0
		goto e
	}
	r = p + 16
	s = L + -1
D:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(N == f) | base.B2i32(N == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	aq = m.G14
	k = base.B2i32(d == aq)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if T != d {
		y = T
		goto E
	}
	c = P
	goto a
A:
	w = v + 16
	x = Q + -1
G:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(R == d)
	if R == d {
		c = S
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = S
	goto a
F:
	ar = m.G14
	c = base.B2i32(d == ar)
	goto a
q:
	ac = 12010
	goto r
s:
	ad = 12048
	goto t
}
func Fn2409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aB, b, aC, aD, c, H, aE, d, aF, aG, aH, aI, I, aJ, J, u int32
	var K, v, w, L, N, x, O, aK, k, P, y, z, Q, aL, R, A int32
	var g, aM, aN, aO, p, B, S, C, T, aP, U, D, V, aQ, W, l int32
	var E, aR, q, aS, X, Y, Z, r, aa, ab, ac, F, aT, aU, ad, aV int32
	var aW, aX, ae, aY, aZ, a0, f, af, ag, a1, ah, a2, ai, a3, a4, a5 int32
	var aj, a6, a7, a8, a9, ak, ba, e, al, am, h, an, ao, bb, G, s int32
	var ap, aq, bc, bd, n, ar, be, as, at, bf, i, bg, bh, bi, au, av int32
	var aw, t, bj, j, bk, bl, bm, ax, ay, az, aA, o int32
	_, _ = a0, bd
	aB = m.G0
	b = aB - 32
	m.G0 = b
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aD)
	if aC == 0 {
		goto u
	}
	Fn2401(m, l0)
	a = m.M
a:
	o = 0
f:
	m.G0 = b + 32
	return o
u:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
v:
	aE = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	if l1 == d {
		q = 1
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto j
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aH&64 == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < I {
		goto n
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aJ&64 == 0 {
		goto n
	}
	J = 1
	if l1 == d {
		k = J
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if u == 0 {
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= K {
		goto x
	}
	P = 0
y:
	q = P
i:
	if l5 == 0 {
		goto o
	}
	if q == 0 {
		goto o
	}
	aS = Fn2415(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == Z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if 0 <= aS {
		goto h
	}
z:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	bj = Fn2404(m, l0, t, b, t)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	switch bj {
	case 0:
		goto A
	case 1:
		o = j
		goto f
	default:
		goto a
	}
q:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto a
h:
	Fn2417(m, l1, l2, l3, 0)
	a = m.M
	goto z
j:
	aR = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	q = aR
	goto i
n:
	if I&67108864 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= y {
		goto B
	}
	E = 0
r:
	q = E
	goto i
b:
	P = k
	goto y
w:
	x = l1
C:
	if x == 0 {
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if O != d {
		x = O
		goto C
	}
	k = J
	goto b
x:
	v = u + 16
	w = K + -1
E:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	N = base.B2i32(L == d)
	if L == d {
		k = N
		goto b
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto E
	}
	k = N
	goto b
D:
	aK = m.G14
	k = base.B2i32(d == aK)
	goto b
B:
	z = d + 16
	Q = y
F:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if l1 == aL {
		goto G
	}
	R = Q + -1
	if R != 0 {
		z = z + 4
		Q = R
		goto F
	}
	A = 0
H:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if -1 < aN {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aO&64 == 0 {
		goto c
	}
	p = 1
	if l1 == g {
		l = p
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if B == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if S < 1 {
		goto c
	}
	C = B + 16
	T = S
J:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP == g {
		l = p
		goto d
	}
	U = T + -1
	if U == 0 {
		goto c
	}
	C = C + 4
	T = U
	goto J
G:
	E = 1
	goto r
d:
	E = l
	goto r
K:
	l = 0
	goto d
c:
	W = A + 1
	if W != y {
		A = W
		goto H
	}
	goto K
I:
	D = l1
L:
	if D == 0 {
		goto M
	}
	V = *(*int32)(unsafe.Add(a, uint32(D)+128))
	if V != g {
		D = V
		goto L
	}
	l = p
	goto d
M:
	aQ = m.G14
	if g == aQ {
		l = p
		goto d
	}
	goto c
o:
	ac = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[59])))
	if F == aT {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[58])))
	if F != aU {
		goto O
	}
N:
	ad = Fn2409(m, c, l1, l2, l3, l4, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	h = ad
g:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if h == 0 {
		goto P
	}
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bb)
	o = h
	goto f
Q:
	Fn2405(m, l0)
	a = m.M
	goto h
O:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[60])))
	if F == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn2409(m, aX, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		h = ae
		goto g
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[61])))
	a0 = m.Env.PyObject_GetOptionalAttr(m, c, aZ, b)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto Q
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ah)
	o = ah
	goto f
R:
	if l4 == 0 {
		goto S
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a2)+64))
	if ai != 0 {
		goto T
	}
	a3 = m.Env.PyObject_Call(m, f, l4, int32(0))
	a = m.M
	e = a3
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		h = e
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		h = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = e
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	ba = Fn2378(m, f, b|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	e = ba
	goto e
T:
	a4 = m.G1
	a5 = m.Env.Py_EnterRecursiveCall(m, a4+19531)
	a = m.M
	if a5 != 0 {
		e = 0
		goto e
	}
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, f, l4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aj != 0 {
		e = aj
		goto e
	}
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 != 0 {
		e = 0
		goto e
	}
	a7 = m.G1
	a8 = m.G12
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+56327)
	a = m.M
	e = 0
	goto e
U:
	ak = 2
	goto V
P:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == G {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	bc = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bd = Fn2416(m, bc, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = 0
	be = Fn2404(m, l0, n, b+28, ar)
	a = m.M
	if n == ar {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bf)
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch be {
	case 0:
	case 1:
		o = i
		goto f
	default:
		goto a
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[57])))
	au = 0
	Fn2407(m, i, base.B2i32(bh == bi), au)
	a = m.M
	if i == au {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw == 0 {
		aA = i
		goto q
	}
	goto a
A:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[57])))
	ax = 0
	Fn2407(m, j, base.B2i32(bl == bm), ax)
	a = m.M
	if j == ax {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto a
	}
	aA = j
	goto q
}
func Fn2415(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, w, e, x, y, z, A, B, C, D, k, E, g, h, l int32
	var n, F, G, H, I, J, K, L, N, O, f, i, P, o, p, q int32
	var c, r, s, Q, d, j, t, u int32
	_ = O
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	w = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[59])))
	if e != x {
		goto e
	}
	y = Fn2399(m, l0, b+4)
	a = m.M
	c = y
a:
	r = -1
	if c == r {
		goto f
	}
	s = 0
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = Q
	j = s
c:
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	m.G0 = b + 16
	return j
e:
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[58])))
	if e == A {
		B = Fn2399(m, l0, b+4)
		a = m.M
		c = B
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[60])))
	if e != D {
		goto h
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = Fn2399(m, E, b+8)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == k {
		c = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < l {
		c = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	if n != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = g
	goto a
h:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[62])))
	if e == G {
		H = Fn2419(m, l0, b)
		a = m.M
		d = H
		j = 0
		goto c
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[63])))
	if e == J {
		K = Fn2420(m, l0, b)
		a = m.M
		d = K
		j = 0
		goto c
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[64])))
	O = m.Env.PyObject_GetOptionalAttr(m, l0, N, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto i
	}
	i = 0
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn2378(m, f, b+8|4, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if o != 0 {
		c = 0
		goto a
	}
	c = -1
	goto a
f:
	s = r
	goto g
}
func Fn2419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G29
	k = Fn2423(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G22
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G29
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G63
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+12048)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G14
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G14
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G14
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G14
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G14
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn2420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G29
	k = Fn2424(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G22
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G29
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G63
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+12048)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G14
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G14
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G14
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G14
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G14
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn2423(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, p, q, r, s, t, c, u, e, v, w, x, f, g, d int32
	var y, h, z, i, j, A, B, C, D, E, k, F, l, n int32
	_ = x
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch p {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = q
f:
	d = 0
	switch l2 + -1 {
	case 0:
		i = d
		j = d
		goto a
	case 1:
		h = d
		goto b
	case 2:
		goto g
	default:
	}
	C = m.G1
	D = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+21297)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn2425(m, F, k, 0)
	a = m.M
	if l != 0 {
		n = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
c:
	n = 0
i:
	m.G0 = b + 16
	return n
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+70)))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5709
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+64281, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+124995)
	a = m.M
	goto c
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	g = c
	goto f
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn2409(m, g, A, i, j, 0, 1)
	a = m.M
	k = B
	goto h
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = z
	j = h
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = y
	goto b
}
func Fn2424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, i, Z, aa, ab, ac, ad, l, ae, af, y, z, ag, ah, ai, A int32
	var B, n, aj, C, ak, D, E, al, f, am, an, ao, ap, aq, ar, as int32
	var F, at, G, au, H, av, I, J, aw, K, L, ax, ay, az, N, aA int32
	var j, b, aB, g, aC, d, aD, aE, aF, h, o, p, O, P, q, r int32
	var Q, s, aG, t, R, aH, S, u, T, v, w, U, V, x, W, aI int32
	var c, k, aJ, aK, X, aL, aM, e int32
	_ = ai
	Y = m.G0
	i = Y - 16
	m.G0 = i
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch Z {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = aa
m:
	n = 0
	switch l2 + -1 {
	case 0:
		D = n
		E = n
		goto e
	case 1:
		C = n
		goto f
	case 2:
		goto n
	default:
	}
	aq = m.G1
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+21297)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn2425(m, au, G, 0)
	a = m.M
	if H != 0 {
		e = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+70)) = uint8(I)
	e = I
b:
	m.G0 = i + 16
	return e
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+70)))
	if ae == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = m.G1
	if af != 0 {
		goto q
	}
	z = 73993
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+64281, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+124948)
	a = m.M
	e = 0
	goto b
p:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+70)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = l
	goto m
q:
	z = 4763
	goto r
h:
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	if b == 0 {
		e = j
		goto b
	}
	aB = m.G63
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = m.G29
	if b == g {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b == d {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto i
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aF&64 == 0 {
		goto i
	}
	if g == 0 {
		goto s
	}
	h = 1
	if b == g {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto t
	}
	p = b
u:
	if p == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if O != g {
		p = O
		goto u
	}
	c = h
a:
	k = c
d:
	X = k
w:
	if X == 0 {
		e = j
		goto b
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aL = m.G22
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetNone(m, aM)
	a = m.M
	e = j
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	N = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aA)+70)) = uint8(N)
	j = N
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	J = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aw)+70)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ax = m.G1
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+12010)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn2409(m, B, al, D, E, 0, 1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am != 0 {
		G = f
		goto o
	}
	if f == 0 {
		goto g
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[65])))
	if ao == ap {
		goto x
	}
	j = f
	goto h
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = ak
	E = C
	goto e
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = aj
	goto f
i:
	aJ = m.Env.PyErr_GivenExceptionMatches(m, b, g)
	a = m.M
	if aJ != 0 {
		goto c
	}
	aK = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	X = aK
	goto w
s:
	S = 1
	if b == d {
		c = S
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= T {
		goto z
	}
	k = 0
	goto d
v:
	aG = m.G14
	if g == aG {
		c = h
		goto a
	}
	t = b
A:
	if t == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if R != d {
		t = R
		goto A
	}
	c = h
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= P) {
		k = 0
		goto d
	}
	q = o + 16
	r = P + -1
C:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(Q == g) | base.B2i32(Q == d)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	c = s
	goto a
B:
	aH = m.G14
	k = base.B2i32(d == aH)
	goto d
y:
	x = b
D:
	if x == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if W != d {
		x = W
		goto D
	}
	c = S
	goto a
z:
	v = u + 16
	w = T + -1
F:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = base.B2i32(U == d)
	if U == d {
		c = V
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	c = V
	goto a
E:
	aI = m.G14
	c = base.B2i32(d == aI)
	goto a
}
func Fn6767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, cO, b, d, cP, cQ, aD, cR, cS, cT, aE, cU, an, cV, K, aF int32
	var aG, cW, cX, cY, ao, aH, aI, aJ, aK, u, cZ, c0, U, ap, aL, aM int32
	var aN, aO, aP, L, aQ, D, aR, r, aS, aT, aU, aV, aW, E, c1, aX int32
	var aY, z, c2, aZ, a0, a1, c, c3, a2, a3, A, a4, a5, a6, V, c4 int32
	var a7, B, c5, W, aq, a8, a9, ba, bb, F, N, bc, bd, be, ar, bf int32
	var bg, bh, bi, bj, bk, bl, c6, as, C, c7, bm, at, bn, au, bo, c8 int32
	var e, f, g, s, X, bp, c9, da, db, bq, dc, dd, de, O, br, df int32
	var dg, dh, di, Y, P, bs, dj, dk, v, bt, dl, bu, dm, dn, Z, bv int32
	var bw, bx, by, do, av, bz, w, bA, dp, aw, dq, dr, ds, dt, ax, x int32
	var ay, bB, du, dv, dw, dx, G, bC, bD, bE, bF, bG, bH, bI, bJ, az int32
	var bK, bL, Q, R, S, y, bM, bN, bO, bP, bQ, bR, bS, dy, dz, dA int32
	var aA, bT, bU, dB, bV, dC, bW, dD, dE, dF, bX, dG, dH, dI, dJ, H int32
	var bY, bZ, b0, b1, dK, dL, b2, b3, dM, dN, aa, ab, dO, dP, dQ, dR int32
	var l, n, o, p, q, i, ac, T, j, t, ad, b4, b5, b6, dS, dT int32
	var dU, I, dV, b7, dW, dX, dY, b8, dZ, d0, d1, d2, k, b9, ca, cb int32
	var cc, d3, d4, d5, d6, d7, aB, cd, ce, d8, d9, ea, eb, aC, cf, ae int32
	var cg, ch, ci, cj, af, ck, cl, ag, cm, cn, co, ah, cp, cq, cr, ai int32
	var cs, ct, cu, aj, cv, cw, cx, cy, cz, cA, cB, cC, h, ak, cD, cE int32
	var al, cF, cG, am, cH, cI, ec, cJ, cK, cL, ed, ee, cM int32
	var cN int64
	_, _ = dA, dR
	J = 0
	cO = m.G0
	b = cO - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cP {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		cM = J
	}
ab:
	m.G0 = b + 80
	return cM
z:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cM = ee
	goto ab
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6566(m, l0)
	a = m.M
	goto z
c:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < cL {
		goto d
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = cL + 1
	goto d
a:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		goto g
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cD {
		goto g
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cE
	if cE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
g:
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if al == 0 {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cF {
		goto h
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cG
	if cG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if am == 0 {
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cH {
		goto i
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cI
	if cI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
i:
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ec == 0 {
		goto d
	}
	cJ = m.G1
	Fn6730(m)
	a = m.M
	Fn6553(m, cJ+55916, h, cJ+2799)
	a = m.M
	goto d
A:
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	goto c
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b4 {
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5
	if b5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	b6 = m.G1
	Fn6553(m, b6+55872, ac, b6+2799)
	a = m.M
	Fn6713(m, l1, b+72, b+68, b+64)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dU
	I = m.Env.PyTuple_FromArray(m, b+32, int32(3))
	a = m.M
	if I == 0 {
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(dV)+64))
	if b7 != 0 {
		goto ac
	}
	dW = m.Env.PyObject_Call(m, t, I, int32(0))
	a = m.M
	k = dW
B:
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b9 {
		goto C
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ca
	if ca != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	cb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cb {
		goto D
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cc
	if cc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	if k == 0 {
		goto k
	}
	d3 = m.G31
	if k == d3 {
		goto E
	}
	d4 = m.G30
	if k == d4 {
		goto E
	}
	d5 = m.G5
	if k != d5 {
		goto ad
	}
E:
	d6 = m.G31
	aB = base.B2i32(k == d6)
ae:
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cd {
		goto F
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ce
	if ce != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	if aB < 0 {
		goto k
	}
	if aB != 0 {
		goto af
	}
	d8 = m.Env.PyThreadState_Get(m)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6583(m, d8, d9, ea, eb)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
k:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = T
	if ae == 0 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		goto l
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	if j == 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ci {
		goto m
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cj
	if cj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	af = 394
	if i == 0 {
		h = af
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ck {
		h = af
		goto a
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cl
	if cl != 0 {
		h = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	h = af
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	i = l
	ac = n
	T = o
	j = p
	t = q
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	dO = m.G1
	dP = m.G15
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, dO+77819, b)
	a = m.M
	l = e
	n = ab
	o = f
	p = g
	q = c
	goto b
ag:
	dM = m.G4
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	m.Env.PyErr_SetObject(m, dN, aY)
	a = m.M
	h = E
	goto a
n:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		h = E
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		h = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = E
	goto a
ah:
	dK = m.G4
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	m.Env.PyErr_SetObject(m, dL, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	goto n
ai:
	dB = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[66])))
	dC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dC)+64))
	if bW != 0 {
		goto aj
	}
	dD = m.Env.PyObject_Call(m, y, bV, int32(0))
	a = m.M
	H = dD
G:
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bY {
		goto H
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bZ
	if bZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	if H != 0 {
		goto ak
	}
	h = 394
	goto a
al:
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bS + 76004
	dy = m.G15
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, bS+77819, b+16)
	a = m.M
	aA = 407
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bT {
		i = e
		ac = aA
		T = f
		j = g
		t = c
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	if bU != 0 {
		i = e
		ac = aA
		T = f
		j = g
		t = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	i = e
	ac = aA
	T = f
	j = g
	t = c
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	Fn6576(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto z
I:
	if S == 0 {
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		goto o
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bN
	if bN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	if R == 0 {
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bO {
		goto p
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bP
	if bP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	if Q == 0 {
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bQ {
		goto q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bR
	if bR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if y != 0 {
		goto ai
	}
	goto c
J:
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c0 = m.G43
	if cZ == c0 {
		goto an
	}
	aP = -2147483648
	L = u
	aQ = b + 36
	D = 0
ao:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	r = Fn6546(m, L, aQ, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	if D == aR {
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto r
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto K
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aV
	if aV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	E = 394
	if r == aW {
		h = E
		goto a
	}
	c1 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[67])))
	z = m.Env.X_PyType_Lookup(m, aX, aY)
	a = m.M
	if z == 0 {
		goto ag
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(c2)+136))
	if aZ != 0 {
		goto ap
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		c = z
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a0 + 1
	c = z
L:
	c3 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[68])))
	A = m.Env.X_PyType_Lookup(m, a2, a3)
	a = m.M
	if A == 0 {
		goto ah
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+136))
	if a5 != 0 {
		goto aq
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a6 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	a7 = a4
	B = A
as:
	c5 = m.G43
	if a7 == c5 {
		goto at
	}
	F = 0
	N = B
	bc = b + 36
	bd = -2147483648
au:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	ar = Fn6546(m, N, bc, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	if F == be {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto M
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	if ar == bj {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto N
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	as = c6
av:
	C = *(*int32)(unsafe.Add(a, uint32(as)))
	if C == 0 {
		goto aw
	}
	c7 = m.G5
	if C != c7 {
		goto ax
	}
aw:
	bm = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if bm != 0 {
		as = bm
		goto av
	}
	at = 0
	e = at
	f = at
	g = at
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ar
	s = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	X = 396
	if s == 0 {
		l = e
		n = X
		o = f
		p = g
		q = c
		goto b
	}
	bp = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[69])))
	da = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[70])))
	db = m.Env.PyDict_SetItem(m, s, c9, da)
	a = m.M
	if db < 0 {
		l = e
		n = X
		o = f
		p = g
		q = c
		goto b
	}
	bq = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[71])))
	dd = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[72])))
	de = m.Env.PyDict_SetItem(m, s, dc, dd)
	a = m.M
	if de < 0 {
		l = e
		n = X
		o = f
		p = g
		q = c
		goto b
	}
	O = m.G1
	br = 0
	df = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[73])))
	dg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[74])))
	dh = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[75])))
	di = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[76])))
	Y = Fn6547(m, O+779552, br, df, d, dg, dh, di)
	a = m.M
	if Y == br {
		l = e
		n = X
		o = f
		p = g
		q = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = s
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < P {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = P + 1
	if P == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	if P != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Y
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	if v != 0 {
		goto az
	}
	aa = dj + 51474
	ab = 406
	goto f
aa:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = cN
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = cN
	if l2 != 0 {
		Q = aJ
		R = aK
		S = aH
		y = aI
		goto I
	}
	l = aJ
	n = 407
	o = aK
	p = aH
	q = aI
	goto b
Z:
	cQ = m.G5
	if l2 == cQ {
		goto aA
	}
	aD = 393
	if l2 == 0 {
		h = aD
		goto a
	}
	cR = m.G1
	cS = m.G10
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	m.Env.PyErr_SetString(m, cT, cR+79133)
	a = m.M
	h = aD
	goto a
aA:
	aE = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[75])))
	an = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[77])))
	cV = *(*int32)(unsafe.Add(a, uint32(an)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cU, an, cV)
	a = m.M
	if K == 0 {
		goto aB
	}
	aF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aF + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	u = K
	goto J
aB:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto O
	}
	cW = m.G11
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, aG, cX)
	a = m.M
	if cY != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	h = 394
	goto a
O:
	ao = Fn6556(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	if ao != 0 {
		u = ao
		goto J
	}
	h = 394
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
an:
	U = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aL {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aL + 1
aE:
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aM {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto P
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	aP = 1
	L = U
	aQ = b + 32
	D = ap
	goto ao
ap:
	a1 = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, z, r, aX)
	a = m.M
	if a1 == 0 {
		h = E
		goto a
	}
	c = a1
	goto L
aq:
	V = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, A, r, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	if V == 0 {
		goto n
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a7 = c4
	B = V
	goto as
at:
	W = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(B)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a8 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a8 + 1
aG:
	a9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a9 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto Q
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	F = aq
	N = W
	bc = b + 32
	bd = 1
	goto au
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bn + 1
aI:
	au = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bo {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bo + 1
aJ:
	c8 = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	e = c8
	f = C
	g = au
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bt {
		bu = Y
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bt + 1
	dl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bu = dl
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	Z = m.Env.PyObject_VectorcallMethod(m, dn, b+32, int32(-2147483646), int32(0))
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		goto R
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bw
	if bw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if Z == 0 {
		l = e
		n = 406
		o = f
		p = g
		q = c
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bx {
		goto S
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = by
	if by != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	do = m.G1
	av = 407
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(bz)+40))
	if w == 0 {
		aa = do + 67342
		ab = av
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		aw = bz
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bA + 1
	dp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = dp
aL:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	if dr == 0 {
		aa = dq + 93366
		ab = av
		goto f
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if dt == 0 {
		aa = ds + 26727
		ab = av
		goto f
	}
	ax = 407
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		l = e
		n = ax
		o = f
		p = g
		q = c
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(ay)+28))
	if bB == 0 {
		goto al
	}
	du = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dv
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	G = m.Env.PyObject_VectorcallMethod(m, dx, b+32, int32(-2147483643), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bE {
		goto U
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bF
	if bF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	if G == bG {
		l = e
		n = ax
		o = f
		p = g
		q = c
		goto b
	}
	bH = Fn6729(m, l0, G, b+76)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bI {
		goto V
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ
	if bJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if bH == 1 {
		goto am
	}
	if bH != 0 {
		l = e
		n = ax
		o = f
		p = g
		q = c
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bK {
		goto W
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bL
	if bL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Q = e
	R = f
	S = g
	y = c
	goto I
aj:
	dE = m.G1
	dF = m.Env.Py_EnterRecursiveCall(m, dE+19531)
	a = m.M
	if dF != 0 {
		goto X
	}
	bX = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, y, bV, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bX != 0 {
		H = bX
		goto G
	}
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG != 0 {
		goto X
	}
	dH = m.G1
	dI = m.G12
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	m.Env.PyErr_SetString(m, dJ, dH+56327)
	a = m.M
X:
	H = 0
	goto G
ak:
	b0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b0 {
		goto c
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b1
	if b1 != 0 {
		goto c
	}
	cC = H
	goto A
af:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag == 0 {
		goto u
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cm {
		goto u
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cn
	if cn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = co
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == co {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cr
	ai = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ai == cr {
		goto w
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cs {
		goto w
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ct
	if ct != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
w:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = T
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cv
	if aj == cv {
		goto x
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cw {
		goto x
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cx
	if cx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	if j == 0 {
		goto y
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cy {
		goto y
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cz
	if cz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if i == 0 {
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto c
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cB
	if cB != 0 {
		goto c
	}
	cC = i
	goto A
ac:
	dX = m.G1
	dY = m.Env.Py_EnterRecursiveCall(m, dX+19531)
	a = m.M
	if dY != 0 {
		goto Y
	}
	b8 = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, t, I, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b8 != 0 {
		k = b8
		goto B
	}
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ != 0 {
		goto Y
	}
	d0 = m.G1
	d1 = m.G12
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	m.Env.PyErr_SetString(m, d2, d0+56327)
	a = m.M
Y:
	k = 0
	goto B
ad:
	d7 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aB = d7
	goto ae
}
func Fn7085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, e, A, ag, B, j, C, D, E, F, ah, ai, G, H, aj int32
	var o, I, J, ak, f, b, al, d, am, an, ao, h, p, q, K, L int32
	var r, s, N, t, ap, u, O, aq, P, v, Q, w, x, R, S, y int32
	var T, ar, c, k, as, at, U, l, i, V, W, X, au, Y, av, n int32
	var Z, aa, z, aw, ab, ax, ay, az, ac, ad, aA, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	Fn7087(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
l:
	ag = Fn7102(m, e)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ag != 0 {
		goto m
	}
k:
	ah = m.G29
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetNone(m, ai)
	a = m.M
m:
	G = 0
	H = 1
	aj = Fn7090(m, l0, G, l1, H)
	a = m.M
	switch aj + H {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = av
p:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	z = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[80])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[81])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 12016
r:
	if ab == ax {
		goto s
	}
	ad = ac
t:
	m.Env.PyErr_SetString(m, az, z+ad)
	a = m.M
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aA)
	goto j
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = m.G5
	if X != au {
		n = X
		goto p
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Y)
	return Y
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if J == I {
		g = G
		goto b
	}
	ak = m.G29
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	al = m.G22
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	if b == d {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if -1 < an {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if ao&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if K != f {
		q = K
		goto w
	}
	c = h
a:
	k = c
e:
	U = k
y:
	if U == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		g = i
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	as = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if as != 0 {
		goto d
	}
	at = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	U = at
	goto y
u:
	P = 1
	if b == d {
		c = P
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= Q {
		goto A
	}
	k = 0
	goto e
x:
	ap = m.G14
	if f == ap {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto B
	}
	c = h
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= L) {
		k = 0
		goto e
	}
	r = p + 16
	s = L + -1
D:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(N == f) | base.B2i32(N == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	aq = m.G14
	k = base.B2i32(d == aq)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if T != d {
		y = T
		goto E
	}
	c = P
	goto a
A:
	w = v + 16
	x = Q + -1
G:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(R == d)
	if R == d {
		c = S
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = S
	goto a
F:
	ar = m.G14
	c = base.B2i32(d == ar)
	goto a
q:
	ac = 12010
	goto r
s:
	ad = 12048
	goto t
}
func Fn7096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aB, b, aC, aD, c, H, aE, d, aF, aG, aH, aI, I, aJ, J, u int32
	var K, v, w, L, N, x, O, aK, k, P, y, z, Q, aL, R, A int32
	var g, aM, aN, aO, p, B, S, C, T, aP, U, D, V, aQ, W, l int32
	var E, aR, q, aS, X, Y, Z, r, aa, ab, ac, F, aT, aU, ad, aV int32
	var aW, aX, ae, aY, aZ, a0, f, af, ag, a1, ah, a2, ai, a3, a4, a5 int32
	var aj, a6, a7, a8, a9, ak, ba, e, al, am, h, an, ao, bb, G, s int32
	var ap, aq, bc, bd, n, ar, be, as, at, bf, i, bg, bh, bi, au, av int32
	var aw, t, bj, j, bk, bl, bm, ax, ay, az, aA, o int32
	_, _ = a0, bd
	aB = m.G0
	b = aB - 32
	m.G0 = b
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aD)
	if aC == 0 {
		goto u
	}
	Fn7087(m, l0)
	a = m.M
a:
	o = 0
f:
	m.G0 = b + 32
	return o
u:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
v:
	aE = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	if l1 == d {
		q = 1
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto j
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aH&64 == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < I {
		goto n
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aJ&64 == 0 {
		goto n
	}
	J = 1
	if l1 == d {
		k = J
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if u == 0 {
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= K {
		goto x
	}
	P = 0
y:
	q = P
i:
	if l5 == 0 {
		goto o
	}
	if q == 0 {
		goto o
	}
	aS = Fn7102(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == Z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if 0 <= aS {
		goto h
	}
z:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	bj = Fn7090(m, l0, t, b, t)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	switch bj {
	case 0:
		goto A
	case 1:
		o = j
		goto f
	default:
		goto a
	}
q:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto a
h:
	Fn7104(m, l1, l2, l3, 0)
	a = m.M
	goto z
j:
	aR = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	q = aR
	goto i
n:
	if I&67108864 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= y {
		goto B
	}
	E = 0
r:
	q = E
	goto i
b:
	P = k
	goto y
w:
	x = l1
C:
	if x == 0 {
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if O != d {
		x = O
		goto C
	}
	k = J
	goto b
x:
	v = u + 16
	w = K + -1
E:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	N = base.B2i32(L == d)
	if L == d {
		k = N
		goto b
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto E
	}
	k = N
	goto b
D:
	aK = m.G14
	k = base.B2i32(d == aK)
	goto b
B:
	z = d + 16
	Q = y
F:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if l1 == aL {
		goto G
	}
	R = Q + -1
	if R != 0 {
		z = z + 4
		Q = R
		goto F
	}
	A = 0
H:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if -1 < aN {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aO&64 == 0 {
		goto c
	}
	p = 1
	if l1 == g {
		l = p
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if B == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if S < 1 {
		goto c
	}
	C = B + 16
	T = S
J:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP == g {
		l = p
		goto d
	}
	U = T + -1
	if U == 0 {
		goto c
	}
	C = C + 4
	T = U
	goto J
G:
	E = 1
	goto r
d:
	E = l
	goto r
K:
	l = 0
	goto d
c:
	W = A + 1
	if W != y {
		A = W
		goto H
	}
	goto K
I:
	D = l1
L:
	if D == 0 {
		goto M
	}
	V = *(*int32)(unsafe.Add(a, uint32(D)+128))
	if V != g {
		D = V
		goto L
	}
	l = p
	goto d
M:
	aQ = m.G14
	if g == aQ {
		l = p
		goto d
	}
	goto c
o:
	ac = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[82])))
	if F == aT {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[81])))
	if F != aU {
		goto O
	}
N:
	ad = Fn7096(m, c, l1, l2, l3, l4, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	h = ad
g:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if h == 0 {
		goto P
	}
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bb)
	o = h
	goto f
Q:
	Fn7091(m, l0)
	a = m.M
	goto h
O:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[83])))
	if F == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn7096(m, aX, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		h = ae
		goto g
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[84])))
	a0 = m.Env.PyObject_GetOptionalAttr(m, c, aZ, b)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto Q
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ah)
	o = ah
	goto f
R:
	if l4 == 0 {
		goto S
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a2)+64))
	if ai != 0 {
		goto T
	}
	a3 = m.Env.PyObject_Call(m, f, l4, int32(0))
	a = m.M
	e = a3
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		h = e
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		h = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = e
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	ba = Fn7060(m, f, b|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	e = ba
	goto e
T:
	a4 = m.G1
	a5 = m.Env.Py_EnterRecursiveCall(m, a4+19531)
	a = m.M
	if a5 != 0 {
		e = 0
		goto e
	}
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, f, l4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aj != 0 {
		e = aj
		goto e
	}
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 != 0 {
		e = 0
		goto e
	}
	a7 = m.G1
	a8 = m.G12
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+56327)
	a = m.M
	e = 0
	goto e
U:
	ak = 2
	goto V
P:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == G {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	bc = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bd = Fn7103(m, bc, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = 0
	be = Fn7090(m, l0, n, b+28, ar)
	a = m.M
	if n == ar {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bf)
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch be {
	case 0:
	case 1:
		o = i
		goto f
	default:
		goto a
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[80])))
	au = 0
	Fn7094(m, i, base.B2i32(bh == bi), au)
	a = m.M
	if i == au {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw == 0 {
		aA = i
		goto q
	}
	goto a
A:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[80])))
	ax = 0
	Fn7094(m, j, base.B2i32(bl == bm), ax)
	a = m.M
	if j == ax {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto a
	}
	aA = j
	goto q
}
func Fn7102(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, w, e, x, y, z, A, B, C, D, k, E, g, h, l int32
	var n, F, G, H, I, J, K, L, N, O, f, i, P, o, p, q int32
	var c, r, s, Q, d, j, t, u int32
	_ = O
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	w = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[82])))
	if e != x {
		goto e
	}
	y = Fn7085(m, l0, b+4)
	a = m.M
	c = y
a:
	r = -1
	if c == r {
		goto f
	}
	s = 0
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = Q
	j = s
c:
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	m.G0 = b + 16
	return j
e:
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[81])))
	if e == A {
		B = Fn7085(m, l0, b+4)
		a = m.M
		c = B
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[83])))
	if e != D {
		goto h
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = Fn7085(m, E, b+8)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == k {
		c = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < l {
		c = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	if n != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = g
	goto a
h:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[85])))
	if e == G {
		H = Fn7106(m, l0, b)
		a = m.M
		d = H
		j = 0
		goto c
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[86])))
	if e == J {
		K = Fn7107(m, l0, b)
		a = m.M
		d = K
		j = 0
		goto c
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	O = m.Env.PyObject_GetOptionalAttr(m, l0, N, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto i
	}
	i = 0
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn7060(m, f, b+8|4, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if o != 0 {
		c = 0
		goto a
	}
	c = -1
	goto a
f:
	s = r
	goto g
}
func Fn7106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G29
	k = Fn7111(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G22
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G29
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G63
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+12048)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G14
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G14
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G14
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G14
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G14
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn7107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G29
	k = Fn7112(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G22
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G29
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G63
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+12048)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G14
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G14
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G14
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G14
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G14
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn7111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, p, q, r, s, t, c, u, e, v, w, x, f, g, d int32
	var y, h, z, i, j, A, B, C, D, E, k, F, l, n int32
	_ = x
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch p {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = q
f:
	d = 0
	switch l2 + -1 {
	case 0:
		i = d
		j = d
		goto a
	case 1:
		h = d
		goto b
	case 2:
		goto g
	default:
	}
	C = m.G1
	D = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+21297)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn7113(m, F, k, 0)
	a = m.M
	if l != 0 {
		n = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
c:
	n = 0
i:
	m.G0 = b + 16
	return n
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+70)))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5709
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+64281, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+124995)
	a = m.M
	goto c
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	g = c
	goto f
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn7096(m, g, A, i, j, 0, 1)
	a = m.M
	k = B
	goto h
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = z
	j = h
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = y
	goto b
}
func Fn7112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, i, Z, aa, ab, ac, ad, l, ae, af, y, z, ag, ah, ai, A int32
	var B, n, aj, C, ak, D, E, al, f, am, an, ao, ap, aq, ar, as int32
	var F, at, G, au, H, av, I, J, aw, K, L, ax, ay, az, N, aA int32
	var j, b, aB, g, aC, d, aD, aE, aF, h, o, p, O, P, q, r int32
	var Q, s, aG, t, R, aH, S, u, T, v, w, U, V, x, W, aI int32
	var c, k, aJ, aK, X, aL, aM, e int32
	_ = ai
	Y = m.G0
	i = Y - 16
	m.G0 = i
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch Z {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = aa
m:
	n = 0
	switch l2 + -1 {
	case 0:
		D = n
		E = n
		goto e
	case 1:
		C = n
		goto f
	case 2:
		goto n
	default:
	}
	aq = m.G1
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+21297)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn7113(m, au, G, 0)
	a = m.M
	if H != 0 {
		e = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+70)) = uint8(I)
	e = I
b:
	m.G0 = i + 16
	return e
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+70)))
	if ae == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = m.G1
	if af != 0 {
		goto q
	}
	z = 73993
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+64281, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+124948)
	a = m.M
	e = 0
	goto b
p:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+70)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = l
	goto m
q:
	z = 4763
	goto r
h:
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	if b == 0 {
		e = j
		goto b
	}
	aB = m.G63
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = m.G29
	if b == g {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b == d {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto i
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aF&64 == 0 {
		goto i
	}
	if g == 0 {
		goto s
	}
	h = 1
	if b == g {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto t
	}
	p = b
u:
	if p == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if O != g {
		p = O
		goto u
	}
	c = h
a:
	k = c
d:
	X = k
w:
	if X == 0 {
		e = j
		goto b
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aL = m.G22
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetNone(m, aM)
	a = m.M
	e = j
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	N = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aA)+70)) = uint8(N)
	j = N
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	J = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aw)+70)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ax = m.G1
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+12010)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn7096(m, B, al, D, E, 0, 1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am != 0 {
		G = f
		goto o
	}
	if f == 0 {
		goto g
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[88])))
	if ao == ap {
		goto x
	}
	j = f
	goto h
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = ak
	E = C
	goto e
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = aj
	goto f
i:
	aJ = m.Env.PyErr_GivenExceptionMatches(m, b, g)
	a = m.M
	if aJ != 0 {
		goto c
	}
	aK = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	X = aK
	goto w
s:
	S = 1
	if b == d {
		c = S
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= T {
		goto z
	}
	k = 0
	goto d
v:
	aG = m.G14
	if g == aG {
		c = h
		goto a
	}
	t = b
A:
	if t == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if R != d {
		t = R
		goto A
	}
	c = h
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= P) {
		k = 0
		goto d
	}
	q = o + 16
	r = P + -1
C:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(Q == g) | base.B2i32(Q == d)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	c = s
	goto a
B:
	aH = m.G14
	k = base.B2i32(d == aH)
	goto d
y:
	x = b
D:
	if x == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if W != d {
		x = W
		goto D
	}
	c = S
	goto a
z:
	v = u + 16
	w = T + -1
F:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = base.B2i32(U == d)
	if U == d {
		c = V
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	c = V
	goto a
E:
	aI = m.G14
	c = base.B2i32(d == aI)
	goto a
}
func Fn9506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bK, b, bL, P, Q, am, R, bM, bN, n, B, bO, bP, bQ, C int32
	var an, c, S, ao, bR, T, bS, t, ap, D, bT, bU, bV, aq, ar, as int32
	var bW, bX, bY, U, at, u, bZ, b0, au, av, aw, V, b1, b2, ax, b3 int32
	var b4, v, W, ay, az, aA, E, b5, X, o, b6, aB, Y, aC, Z, aD int32
	var b7, r, e, f, aE, aF, b8, aa, b9, w, aG, aH, ca, cb, cc, aI int32
	var g, cd, aJ, ce, aK, cf, cg, h, aL, aM, aN, ch, ab, ci, x, aO int32
	var aP, cj, ck, cl, aQ, i, cm, aR, cn, aS, co, cp, s, aT, aU, aV int32
	var cq, cr, y, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, cs, ba, ct, cu, ac, F, bb, bc, bd, p, be, bf, bg, bh, bi int32
	var bj, cv, G, q, k, cw, bk, cx, cy, cz, cA, cB, ad, bl, bm, ae int32
	var cC, bn, af, bo, cD, cE, ag, ah, ai, cF, H, cG, cH, z, aj, bp int32
	var bq, d, br, I, bs, bt, bu, bv, bw, bx, l, J, by, bz, bA, bB int32
	var j, K, bC, bD, L, bE, bF, bG, ak, bH, N, O, bI, bJ, A int32
	var cI int64
	_, _ = bQ, bV
	al = 0
	bK = m.G0
	b = bK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	bL = m.G1
	cI = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	if l3 == al {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto c
	}
	if P == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 8874
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 125401
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, D+124823, b)
	a = m.M
c:
	at = m.G1
	Fn9193(m, at+8854, 91, at+967)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
t:
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bI {
		A = O
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ
	if bJ != 0 {
		A = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	A = O
	goto e
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	bG = m.G1
	Fn9193(m, bG+8854, j, bG+967)
	a = m.M
	ak = 0
	bH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH == ak {
		A = ak
		goto e
	}
	N = bH
	O = ak
	goto t
u:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[90])))
	au = m.Env.PyObject_HasAttrWithError(m, u, b0)
	a = m.M
	if au != -1 {
		goto N
	}
	l = 92
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J == 0 {
		j = l
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		j = l
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		j = l
		goto a
	}
	bA = J
	bB = l
O:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	j = bB
	goto a
P:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto v
	}
	bW = m.G11
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, as, bX)
	a = m.M
	if bY != 0 {
		goto Q
	}
	j = 92
	goto a
R:
	if n == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
k:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	ao = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[91])))
	T = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[92])))
	bS = *(*int32)(unsafe.Add(a, uint32(T)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bR, T, bS)
	a = m.M
	if t == S {
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ap + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	u = t
	goto u
r:
	if l2 != 1 {
		goto M
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < an {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = an + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	c = C
	goto k
s:
	R = 0
	bM = m.G1
	bN = Fn9492(m, l3, l1+l2<<2, b+64, R, b+60, l2, P, bM+8874, R)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bN < R {
		goto R
	}
	if l2 != 0 {
		c = n
		goto k
	}
	if n != 0 {
		c = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 8874
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 125401
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, B+124823, b+32)
	a = m.M
	goto c
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto s
v:
	U = Fn9213(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	if U != 0 {
		u = U
		goto u
	}
	j = 92
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
N:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if au != 0 {
		goto V
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	ax = 93
	b3 = m.G25
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	v = Fn9203(m, b4, b+68, -2147483647, V)
	a = m.M
	if v == V {
		j = ax
		goto a
	}
	W = 0
	Fn9242(m, v, W, W, W)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		j = ax
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	aA = 93
	if az == 0 {
		bA = v
		bB = aA
		goto O
	}
	j = aA
	goto a
V:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+92))
	X = b5
W:
	o = *(*int32)(unsafe.Add(a, uint32(X)))
	if o == 0 {
		goto X
	}
	b6 = m.G5
	if o != b6 {
		goto Y
	}
X:
	aB = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aB != 0 {
		X = aB
		goto W
	}
	Y = 0
	r = Y
	e = Y
	f = Y
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
aa:
	aF = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[91])))
	aa = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[92])))
	b9 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b8, aa, b9)
	a = m.M
	if w == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		g = w
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
	g = w
x:
	cd = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[94])))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aK == 0 {
		goto ac
	}
	cf = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, g, aJ)
	a = m.M
	h = cf
ad:
	if h == 0 {
		bd = g
		goto y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	aN = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[91])))
	ab = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[92])))
	ci = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ch, ab, ci)
	a = m.M
	if x == 0 {
		goto ae
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		i = x
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aO + 1
	i = x
A:
	cm = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[90])))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aS == 0 {
		goto af
	}
	co = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, i, aR)
	a = m.M
	s = co
ag:
	if s == 0 {
		F = i
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	aV = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, cr, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if y == 0 {
		goto ah
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if e == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto m
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	cs = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ba {
		goto ai
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = ba + 1
ai:
	cu = m.G5
	N = c
	O = cu
	goto t
Y:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aC + 1
aj:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
ak:
	b7 = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	r = o
	e = Z
	f = b7
	goto Z
d:
	bj = *(*int32)(unsafe.Add(a, uint32(E)+88))
	cv = m.G67
	G = 96
	if bj == 0 {
		d = G
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cv)))
	if q == k {
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cw)+84))
	if bk&67108864 == 0 {
		goto al
	}
	cx = Fn9211(m, q, k)
	a = m.M
	ag = cx
H:
	if ag == 0 {
		d = G
		goto b
	}
o:
	ah = m.G1
	Fn9193(m, ah+8854, 96, ah+967)
	a = m.M
	Fn9194(m, E, b+92, b+84, b+88)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	cF = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	H = 98
	cG = m.G25
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	z = Fn9203(m, cH, b+68, -2147483647, ai)
	a = m.M
	if z == ai {
		d = H
		goto b
	}
	aj = 0
	Fn9242(m, z, aj, aj, aj)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		d = H
		goto b
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	if bq != 0 {
		d = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = H
b:
	br = *(*int32)(unsafe.Add(a, uint32(E)+92))
	I = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = r
	if I == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if f == 0 {
		l = d
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		l = d
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		l = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = d
	goto f
g:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if p == 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	p = bd
	goto g
J:
	bd = 0
	goto y
ab:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto am
	}
	ca = m.G11
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aH, cb)
	a = m.M
	if cc == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aI = Fn9213(m, aa)
	a = m.M
	if aI == 0 {
		goto J
	}
	g = aI
	goto x
ac:
	cg = m.Env.PyObject_GetAttr(m, g, aJ)
	a = m.M
	h = cg
	goto ad
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bb {
		p = F
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc != 0 {
		p = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = F
	goto g
K:
	F = 0
	goto B
ae:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto an
	}
	cj = m.G11
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aP, ck)
	a = m.M
	if cl == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aQ = Fn9213(m, ab)
	a = m.M
	if aQ == 0 {
		goto K
	}
	i = aQ
	goto A
af:
	cp = m.Env.PyObject_GetAttr(m, i, aR)
	a = m.M
	s = cp
	goto ag
ah:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	goto d
al:
	cy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+84))
	if -1 < cz {
		goto h
	}
	if -1 < bk {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if cA&1073741824 == 0 {
		goto h
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cB&64 == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if ad == 0 {
		goto ao
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if bl < 1 {
		d = G
		goto b
	}
	bm = bl
	ae = ad + 16
ap:
	cC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cC == k {
		goto o
	}
	bn = bm + -1
	if bn == 0 {
		d = G
		goto b
	}
	bm = bn
	ae = ae + 4
	goto ap
h:
	cE = m.Env.PyErr_GivenExceptionMatches(m, q, k)
	a = m.M
	ag = cE
	goto H
ao:
	af = q
aq:
	if af == 0 {
		goto ar
	}
	bo = *(*int32)(unsafe.Add(a, uint32(af)+128))
	if bo != k {
		af = bo
		goto aq
	}
	goto o
ar:
	cD = m.G14
	ag = base.B2i32(k == cD)
	goto H
}
func Fn9701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, cu, c, d, cv, cw, aI, cx, cy, cz, cA, cB, cC, W, cD, cE int32
	var G, cF, cG, p, X, aJ, aK, q, cH, cI, cJ, cK, aL, aM, aN, Y int32
	var cL, cM, H, cN, cO, r, Z, aO, aP, s, cP, cQ, cR, cS, aQ, aR int32
	var aa, cT, cU, I, cV, cW, t, ab, aS, aT, cX, u, aU, aV, cY, cZ int32
	var c0, c1, aW, ac, ad, c2, c3, J, c4, c5, v, ae, aX, aY, w, c6 int32
	var c7, c8, c9, aZ, a0, af, da, db, K, dc, dd, x, ag, a1, a2, de int32
	var df, ah, dg, dh, L, di, dj, y, ai, a3, a4, dk, dl, aj, dm, dn int32
	var N, do, dp, z, ak, a5, a6, al, a7, dq, j, dr, ds, am, an, a8 int32
	var a9, ba, bb, k, A, bc, bd, ao, be, bf, bg, bh, bi, dt, bj, du int32
	var dv, dw, bk, ap, dx, bl, dy, dz, f, dA, dB, dC, dD, bm, bn, bo int32
	var bp, dE, aq, dF, ar, bq, dG, dH, dI, dJ, as, at, br, bs, l, bt int32
	var dK, dL, dM, dN, O, bu, bv, bw, bx, dO, by, au, dP, bz, dQ, dR int32
	var e, av, dS, B, dT, dU, aw, ax, bA, bB, bC, bD, n, C, bE, bF int32
	var dV, dW, dX, dY, dZ, D, bG, bH, bI, bJ, bK, bL, bM, bN, bO, d0 int32
	var P, bP, bQ, ay, d1, bR, az, d2, bS, d3, d4, g, d5, d6, d7, d8 int32
	var bT, aA, bU, bV, bW, bX, bY, d9, ea, bZ, eb, aB, ec, E, b0, b1 int32
	var ed, ee, ef, b2, h, eg, b3, eh, b4, ei, ej, i, Q, b5, ek, el int32
	var aC, aD, b6, b7, b8, b9, F, o, ca, cb, em, en, eo, ep, cc, R int32
	var cd, ce, cf, cg, ch, ci, S, aE, cj, eq, ck, aF, cl, er, cm, T int32
	var cn, co, aG, cp, U, V, cq, cr, b, es, cs, et, ct int32
	var eu float64
	var ev, ew int64
	aH = 0
	cu = m.G0
	c = cu - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aH
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cv {
	case 0:
		goto K
	case 1:
		goto L
	default:
		ct = aH
	}
M:
	m.G0 = c + 48
	return ct
j:
	et = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ct = et
	goto M
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9221(m, l0)
	a = m.M
	goto j
a:
	es = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if es == 0 {
		goto b
	}
	cs = m.G1
	Fn9526(m)
	a = m.M
	Fn9193(m, cs+55512, b, cs+967)
	a = m.M
	goto b
k:
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cq {
		b = V
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cr
	if cr != 0 {
		b = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	b = V
	goto a
l:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if bW == 0 {
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ea = m.G5
	if d9 == ea {
		goto c
	}
	bZ = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[91])))
	aB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[101])))
	ec = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aB, ec)
	a = m.M
	if E == 0 {
		goto N
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b0 {
		h = E
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = b0 + 1
	h = E
n:
	eg = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[102])))
	eh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if b4 == 0 {
		goto O
	}
	ei = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, h, b3)
	a = m.M
	i = ei
P:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto Q
	}
	if 1073741823 < Q {
		goto o
	}
	b5 = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	ek = *(*int32)(unsafe.Add(a, uint32(i)+4))
	el = m.G43
	if ek == el {
		goto R
	}
	F = i
	o = 0
	ca = c | 4
	cb = -2147483645
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	em = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = em
	en = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = en
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ep
	cc = 0
	R = Fn9203(m, F, ca, cb, cc)
	a = m.M
	if o == cc {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	if R != 0 {
		goto T
	}
	b = 1792
	goto a
U:
	aA = 1790
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		b = aA
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		b = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = aA
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ay
	d1 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[99])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+40))
	d2 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bS == 0 {
		goto V
	}
	d3 = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, az, bR)
	a = m.M
	g = d3
W:
	if g != 0 {
		goto X
	}
	b = 1791
	goto a
q:
	if aN == 0 {
		goto Y
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cM
	H = 1770
	cN = m.G25
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	r = Fn9203(m, cO, c+4, -2147483647, Y)
	a = m.M
	if r == Y {
		b = H
		goto a
	}
	Z = 0
	Fn9242(m, r, Z, Z, Z)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		b = H
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		b = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	b = H
	goto a
L:
	if l2 != 0 {
		goto Z
	}
	b = 1789
	goto a
K:
	cw = m.G5
	if l2 == cw {
		goto aa
	}
	aI = 1759
	if l2 == 0 {
		b = aI
		goto a
	}
	cx = m.G1
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+79133)
	a = m.M
	b = aI
	goto a
aa:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+87)))
	if cC&24 != 0 {
		goto ab
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cE
	G = 1768
	cF = m.G25
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	p = Fn9203(m, cG, c+4, -2147483647, W)
	a = m.M
	if p == W {
		b = G
		goto a
	}
	X = 0
	Fn9242(m, p, X, X, X)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		b = G
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		b = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = G
	goto a
ab:
	q = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cH = m.G31
	if q == cH {
		goto r
	}
	cI = m.G30
	if q == cI {
		goto r
	}
	cJ = m.G5
	if q != cJ {
		goto ac
	}
r:
	cK = m.G31
	aN = base.B2i32(q == cK)
	goto q
ac:
	aL = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= aL {
		aN = aL
		goto q
	}
	b = 1769
	goto a
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aM {
		ay = l2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aM + 1
	ay = l2
	goto f
Y:
	s = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cP = m.G31
	if s == cP {
		goto s
	}
	cQ = m.G30
	if s == cQ {
		goto s
	}
	cR = m.G5
	if s != cR {
		goto ad
	}
s:
	cS = m.G31
	aR = base.B2i32(s == cS)
ae:
	if aR != 0 {
		goto af
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cU
	I = 1772
	cV = m.G25
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	t = Fn9203(m, cW, c+4, -2147483647, aa)
	a = m.M
	if t == aa {
		b = I
		goto a
	}
	ab = 0
	Fn9242(m, t, ab, ab, ab)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		b = I
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		b = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	b = I
	goto a
ad:
	aQ = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto ae
	}
	b = 1771
	goto a
af:
	cX = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[98])))
	if u == aU {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cY = m.G36
	if aV != cY {
		goto ag
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ac = (cZ ^ -1) & 1
u:
	if ac == 0 {
		goto t
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c3
	J = 1774
	c4 = m.G25
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	v = Fn9203(m, c5, c+4, -2147483647, ad)
	a = m.M
	if v == ad {
		b = J
		goto a
	}
	ae = 0
	Fn9242(m, v, ae, ae, ae)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		b = J
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		b = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	b = J
	goto a
t:
	w = *(*int32)(unsafe.Add(a, uint32(d)+60))
	c6 = m.G31
	if w == c6 {
		goto v
	}
	c7 = m.G30
	if w == c7 {
		goto v
	}
	c8 = m.G5
	if w != c8 {
		goto ah
	}
v:
	c9 = m.G31
	a0 = base.B2i32(w == c9)
ai:
	if a0 == 0 {
		goto aj
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = db
	K = 1776
	dc = m.G25
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	x = Fn9203(m, dd, c+4, -2147483647, af)
	a = m.M
	if x == af {
		b = K
		goto a
	}
	ag = 0
	Fn9242(m, x, ag, ag, ag)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		b = K
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		b = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b = K
	goto a
ag:
	c0 = m.G35
	if aV == c0 {
		eu = *(*float64)(unsafe.Add(a, uint32(u)+8))
		ac = base.F64_ne(eu, float64(0))
		goto u
	}
	c1 = m.Env.PyObject_RichCompare(m, u, aU, int32(3))
	a = m.M
	aW = Fn9505(m, c1)
	a = m.M
	if 0 <= aW {
		ac = aW
		goto u
	}
	b = 1773
	goto a
ah:
	aZ = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= aZ {
		a0 = aZ
		goto ai
	}
	b = 1775
	goto a
aj:
	de = *(*int32)(unsafe.Add(a, uint32(d)+20))
	df = m.G5
	if de == df {
		goto ak
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dh
	L = 1778
	di = m.G25
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	y = Fn9203(m, dj, c+4, -2147483647, ah)
	a = m.M
	if y == ah {
		b = L
		goto a
	}
	ai = 0
	Fn9242(m, y, ai, ai, ai)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		b = L
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		b = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	b = L
	goto a
ak:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dl = m.G5
	if dk == dl {
		goto al
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dn
	N = 1780
	do = m.G25
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	z = Fn9203(m, dp, c+4, -2147483647, aj)
	a = m.M
	if z == aj {
		b = N
		goto a
	}
	ak = 0
	Fn9242(m, z, ak, ak, ak)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		b = N
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		b = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	b = N
	goto a
al:
	al = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a7 {
		j = al
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a7 + 1
	dq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	j = dq
am:
	dr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ds = m.G43
	if dr == ds {
		goto an
	}
	k = 0
	A = j
	bc = c + 4
	bd = -2147483648
ao:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	be = Fn9203(m, A, bc, bd, ao)
	a = m.M
	if k == ao {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	if be != 0 {
		goto ap
	}
	b = 1782
	goto a
an:
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a8 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a8 + 1
aq:
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto x
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	k = an
	A = am
	bc = c
	bd = 1
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = be
	dt = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < bj {
		goto as
	}
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(du))) = bj + 1
as:
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dv
	dw = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[99])))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dx = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bl == 0 {
		goto at
	}
	dy = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, ap, bk)
	a = m.M
	f = dy
au:
	if f != 0 {
		goto av
	}
	b = 1784
	goto a
at:
	dz = m.Env.PyObject_GetAttr(m, ap, bk)
	a = m.M
	f = dz
	goto au
av:
	dA = m.G31
	if f == dA {
		goto y
	}
	dB = m.G30
	if f == dB {
		goto y
	}
	dC = m.G5
	if f != dC {
		goto aw
	}
y:
	dD = m.G31
	bn = base.B2i32(f == dD)
ax:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if bn == 0 {
		goto d
	}
	dE = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[111])))
	dF = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aq == dF {
		goto ay
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(bq)+84))
	dH = m.G17
	if bq == dH {
		goto A
	}
	if dG&268435456 == 0 {
		goto A
	}
ay:
	dI = m.Env.PyNumber_Remainder(m, aq, ar)
	a = m.M
	as = dI
az:
	if as != 0 {
		goto aA
	}
	b = 1787
	goto a
aw:
	bm = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bm {
		bn = bm
		goto ax
	}
	U = f
	V = 1784
	goto k
d:
	dO = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[100])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dP = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bz == 0 {
		goto aB
	}
	dQ = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, au, by)
	a = m.M
	e = dQ
aC:
	av = 1789
	if e == 0 {
		b = av
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	B = m.Env.PyDict_Copy(m, dS)
	a = m.M
	if B == 0 {
		goto U
	}
	dT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dU = m.G43
	if dT == dU {
		goto aD
	}
	n = 0
	C = e
	bE = c | 4
	bF = -2147483641
aE:
	dV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dW
	ew = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ew
	dX = m.G31
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dX
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	dY = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dZ
	D = m.Env.PyObject_VectorcallDict(m, C, bE, bF, B)
	a = m.M
	if n == 0 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bG {
		goto h
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bH
	if bH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bI {
		goto B
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto C
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	if D == 0 {
		b = av
		goto a
	}
	bM = Fn9534(m, l0, D, c+44)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	if bM == 1 {
		goto aF
	}
	if bM != 0 {
		b = av
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	ay = d0
	goto f
A:
	dJ = m.Env.PyUnicode_Format(m, aq, ar)
	a = m.M
	as = dJ
	goto az
aA:
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = as
	br = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
E:
	l = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bt {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bt + 1
aG:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dL
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dK
	ev = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ev
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	O = m.Env.PyObject_VectorcallMethod(m, dN, c, int32(-2147483643), int32(0))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	if O == 0 {
		b = 1788
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
aB:
	dR = m.Env.PyObject_GetAttr(m, au, by)
	a = m.M
	e = dR
	goto aC
aD:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bA {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bA + 1
aH:
	bB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bB {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bB + 1
aI:
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	n = ax
	C = aw
	bE = c
	bF = 8
	goto aE
aF:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
V:
	d4 = m.Env.PyObject_GetAttr(m, az, bR)
	a = m.M
	g = d4
	goto W
X:
	d5 = m.G31
	if g == d5 {
		goto H
	}
	d6 = m.G30
	if g == d6 {
		goto H
	}
	d7 = m.G5
	if g != d7 {
		goto aJ
	}
H:
	d8 = m.G31
	bW = base.B2i32(g == d8)
	goto l
aJ:
	bT = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bT {
		bW = bT
		goto l
	}
	U = g
	V = 1791
	goto k
Q:
	aG = 1792
	if 1073741823 < Q {
		b = aG
		goto a
	}
	cp = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cp
	if cp != 0 {
		b = aG
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = aG
	goto a
c:
	S = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if S != 0 {
		goto aK
	}
	b = 1793
	goto a
N:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto I
	}
	ed = m.G11
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, b1, ee)
	a = m.M
	if ef != 0 {
		goto aL
	}
	b = 1792
	goto a
I:
	b2 = Fn9213(m, aB)
	a = m.M
	if b2 != 0 {
		h = b2
		goto n
	}
	b = 1792
	goto a
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
O:
	ej = m.Env.PyObject_GetAttr(m, h, b3)
	a = m.M
	i = ej
	goto P
R:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b6 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b6 + 1
aM:
	b7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b7 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b7 + 1
aN:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto J
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	F = aC
	o = aD
	ca = c
	cb = 4
	goto S
T:
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ch {
		goto c
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ci
	if ci != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto c
aK:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cj {
		ck = aE
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cj + 1
	eq = *(*int32)(unsafe.Add(a, uint32(d)+64))
	ck = eq
aO:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = ck
	aF = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cl {
		cm = aF
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cl + 1
	er = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cm = er
aP:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = cm
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = S
	if T == 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cn {
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = co
	if co != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto b
}
func Fn9781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, dy, b, dz, a0, a1, bt, dA, dB, v, aD, dC, dD, dE, aE, bu int32
	var o, a2, bv, bw, bx, aF, dF, dG, dH, by, bz, aG, dI, dJ, bA, dK int32
	var bB, c, dL, dM, a3, bC, dN, dO, aH, bD, bE, d, W, dP, dQ, dR int32
	var dS, e, dT, bF, bG, dU, dV, dW, dX, dY, bH, a4, bI, w, bJ, G int32
	var bK, bL, X, a5, bM, bN, bO, bP, dZ, a6, bQ, d0, d1, d2, d3, d4 int32
	var bR, a7, d5, d6, x, d7, d8, d9, p, bS, aI, aJ, H, aK, I, bT int32
	var bU, r, bV, bW, bX, bY, a8, J, a9, K, bZ, b0, Y, b1, b2, b3 int32
	var b4, ea, eb, s, b5, b6, b7, b8, b9, ca, cb, ec, ed, cc, cd, Z int32
	var ba, ce, bb, cf, cg, ch, ci, aa, cj, bc, bd, be, ee, ef, bf, ck int32
	var eg, cl, eh, ei, ab, cm, aL, cn, ej, l, co, bg, L, bh, N, cp int32
	var cq, q, cr, cs, ct, cu, ek, el, cv, bi, em, cw, cx, en, eo, ep int32
	var eq, er, es, et, eu, cy, cz, ev, n, cA, bj, O, cB, cC, cD, cE int32
	var bk, P, cF, cG, ac, cH, cI, ew, ex, t, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, ey, ez, cS, cT, cU, cV, eA, eB, eC, eD, bl, bm, bn int32
	var bo, bp, cW, cX, bq, y, k, br, eE, cY, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, ad, u, cZ, eQ, eR, eS, c0, c1, c2, c3, ae int32
	var af, ag, ah, ai, c4, c5, Q, R, S, T, U, aM, aN, aj, aO, aP int32
	var aQ, c6, c7, ak, al, am, an, ao, c8, c9, ap, aq, ar, as, at, au int32
	var av, aw, aR, aS, aT, aU, aV, aW, aX, aY, da, db, z, A, B, C int32
	var D, E, F, dc, dd, de, df, dg, dh, di, dj, dk, dl, f, g, h int32
	var i, j, dm, ax, ay, V, az, aA, dn, do, dp, dq, dr, ds, aZ, dt int32
	var du, dv, aB, aC int32
	var eT, eU, eV, dw, dx int64
	var eW, eX, eY float64
	_, _, _ = dE, dH, eD
	bs = 0
	dy = m.G0
	b = dy - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
	dz = m.G1
	eT = *(*int64)(unsafe.Add(a, uint32(dz)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eT
	if l3 == bs {
		goto w
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a0 < 0 {
		goto c
	}
	if a0 == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF + 26633
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aF + 125401
	dF = m.G10
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, aF+124823, b+16)
	a = m.M
c:
	dv = m.G1
	Fn9736(m, dv+26612, 24, dv+1928)
	a = m.M
	aB = b
	aC = 0
g:
	m.G0 = aB + 112
	return aC
y:
	if ax == 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dn {
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = do
	if do != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
k:
	if az == 0 {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dp {
		goto l
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dq
	if dq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
l:
	if ay == 0 {
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dr {
		goto m
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ds
	if ds != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(V)+76))
	if aZ == 0 {
		aB = V
		aC = aA
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dt {
		aB = V
		aC = aA
		goto g
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = du
	if du != 0 {
		aB = V
		aC = aA
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	aB = V
	aC = aA
	goto g
a:
	dm = m.G1
	Fn9736(m, dm+26612, j, dm+1928)
	a = m.M
	ax = f
	ay = g
	V = h
	az = i
	aA = 0
	goto y
ai:
	aG = m.Env.PyLong_FromSsize_t(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	if aG != 0 {
		goto aj
	}
	f = 0
	g = o
	h = b
	i = a2
	j = bw
	goto a
ak:
	if v == 0 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
n:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bv {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bv + 1
al:
	bw = 26
	bx = m.Env.PyObject_Size(m, o)
	a = m.M
	if bx != -1 {
		goto ai
	}
	f = 0
	g = o
	h = b
	i = a2
	j = bw
	goto a
w:
	if l2 != 1 {
		goto ah
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bu {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bu + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	o = aE
	goto n
x:
	dA = m.G1
	dB = Fn9776(m, l3, l1+l2<<2, b+80, b+76, l2, a0, dA+26633)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dB < 0 {
		goto ak
	}
	if l2 != 0 {
		o = v
		goto n
	}
	if v != 0 {
		o = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD + 26633
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD + 125401
	dC = m.G10
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, aD+124823, b+48)
	a = m.M
	goto c
ag:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bt {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bt + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	goto x
aj:
	dI = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dJ = m.G36
	if dI == dJ {
		c = aG
		goto ao
	}
	bA = 0
	dK = Fn9782(m, b+108)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dK < bA {
		goto ap
	}
	c = bB
ao:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dL&1 != 0 {
		goto aq
	}
	d = o
o:
	W = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[114])))
	dQ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[115])))
	dR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[116])))
	dS = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[117])))
	e = Fn9733(m, W+834096, dP, dQ, dR, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	if e != 0 {
		goto ar
	}
	f = c
	g = d
	h = b
	i = 0
	j = 30
	goto a
z:
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	f = dh
	g = di
	h = dj
	i = dk
	j = dl
	goto a
h:
	if B == 0 {
		goto p
	}
	dc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dc {
		goto p
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dd
	if dd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	if z != 0 {
		goto as
	}
	f = A
	g = E
	h = C
	i = D
	j = F
	goto a
A:
	da = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < da {
		z = aR
		A = aS
		B = aT
		C = aU
		D = aV
		E = aW
		F = aX
		goto h
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = db
	if db != 0 {
		z = aR
		A = aS
		B = aT
		C = aU
		D = aV
		E = aW
		F = aX
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	z = aR
	A = aS
	B = aT
	C = aU
	D = aV
	E = aW
	F = aX
	goto h
i:
	if aw == 0 {
		z = ap
		A = aq
		B = ar
		C = as
		D = at
		E = au
		F = av
		goto h
	}
	aR = ap
	aS = aq
	aT = ar
	aU = as
	aV = at
	aW = au
	aX = av
	aY = aw
	goto A
q:
	c8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c8 {
		ap = ak
		aq = c
		ar = al
		as = b
		at = e
		au = d
		av = am
		aw = ao
		goto i
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c9
	if c9 != 0 {
		ap = ak
		aq = c
		ar = al
		as = b
		at = e
		au = d
		av = am
		aw = ao
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ap = ak
	aq = c
	ar = al
	as = b
	at = e
	au = d
	av = am
	aw = ao
	goto i
r:
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c6 {
		goto B
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c7
	if c7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	if aP == 0 {
		ap = aM
		aq = c
		ar = aN
		as = b
		at = e
		au = d
		av = aO
		aw = aQ
		goto i
	}
	ak = aM
	al = aN
	am = aO
	an = aP
	ao = aQ
	goto q
d:
	aM = 0
	aN = Q
	aj = R
	aO = S
	aP = T
	aQ = U
	goto r
s:
	c4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c4 {
		f = af
		g = ag
		h = b
		i = ah
		j = ai
		goto a
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c5
	if c5 == 0 {
		dg = ae
		dh = af
		di = ag
		dj = b
		dk = ah
		dl = ai
		goto z
	}
	f = af
	g = ag
	h = b
	i = ah
	j = ai
	goto a
e:
	br = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eE = m.G17
	if br != eE {
		goto at
	}
	cY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cY + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	u = k
av:
	cZ = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	eS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	c1 = Fn9786(m, b+80, 3, eS+5, c0<<25>>31+int32(uint32(c0)>>2)&7)
	a = m.M
	if c1 != 0 {
		goto aw
	}
	ae = u
	af = c
	ag = k
	ah = e
	ai = 41
	goto s
b:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	k = y
	goto e
t:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	y = bq
	goto b
C:
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cW {
		y = t
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cX
	if cX != 0 {
		y = t
		goto b
	}
	bq = t
	goto t
D:
	if bl == 0 {
		f = bm
		g = bn
		h = b
		i = bo
		j = bp
		goto a
	}
	ae = bl
	af = bm
	ag = bn
	ah = bo
	ai = bp
	goto s
E:
	dZ = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[120])))
	if c == a6 {
		goto F
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = m.G36
	if bQ != d0 {
		goto ax
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d1&-6 != 8 {
		x = a6
		goto ay
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = base.B2i32(d2 == 2)
G:
	if a7 != 0 {
		goto F
	}
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[120])))
	x = d6
ay:
	d7 = m.G5
	if c == d7 {
		goto H
	}
	d8 = m.G5
	if x == d8 {
		goto H
	}
	if c != x {
		goto az
	}
	k = d
	goto e
I:
	bI = 0
	w = Fn9784(m, d, bI, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	if w != 0 {
		goto aA
	}
	f = c
	g = d
	h = b
	i = e
	j = 34
	goto a
u:
	if a4 == 0 {
		goto E
	}
	goto I
ap:
	bl = bB
	bm = 0
	bn = o
	bo = bA
	bp = 26
	goto D
aq:
	dM = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[121])))
	bC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bC {
		aH = a3
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bC + 1
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[121])))
	aH = dO
aB:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		d = aH
		goto o
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		d = aH
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = aH
	goto o
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dT = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[122])))
	if c == bF {
		goto I
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dU = m.G36
	if bG != dU {
		goto aC
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dV&-6 != 8 {
		goto E
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = base.B2i32(dW == 1)
	goto u
aC:
	dX = m.G35
	if bG == dX {
		eW = *(*float64)(unsafe.Add(a, uint32(c)+8))
		a4 = base.F64_eq(eW, float64(1))
		goto u
	}
	dY = m.Env.PyObject_RichCompare(m, c, bF, int32(2))
	a = m.M
	bH = Fn9783(m, dY)
	a = m.M
	if 0 <= bH {
		a4 = bH
		goto u
	}
	f = c
	g = d
	h = b
	i = e
	j = 33
	goto a
aA:
	bJ = 0
	G = Fn9784(m, w, bJ, bJ)
	a = m.M
	if G == 0 {
		ae = w
		af = c
		ag = d
		ah = e
		ai = 34
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bK {
		goto J
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bL
	if bL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	X = Fn9785(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	if X == 0 {
		a5 = 0
		Q = a5
		R = G
		S = 34
		T = a5
		U = a5
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bM {
		goto K
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bN
	if bN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		y = X
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	if bP == 0 {
		bq = X
		goto t
	}
	y = X
	goto b
L:
	cV = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cV + 30862
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eA
	eB = m.G10
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, cV+30561, b)
	a = m.M
	bl = cS
	bm = c
	bn = d
	bo = e
	bp = cU
	goto D
aD:
	bk = 0
	P = Fn9784(m, O, bk, bk)
	a = m.M
	if P == bk {
		Q = O
		R = n
		S = bj
		T = q
		U = l
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cF {
		goto M
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cG
	if cG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	ac = Fn9785(m, P)
	a = m.M
	if ac != 0 {
		goto aE
	}
	aM = P
	aN = 0
	aj = n
	aO = bj
	aP = q
	aQ = l
	goto r
N:
	Q = 0
	R = cB
	S = cC
	T = cD
	U = cE
	goto d
O:
	if cn != 0 {
		goto aF
	}
	k = d
	goto e
j:
	cn = base.B2i32(0 < aL)
	goto O
v:
	if ab != 0 {
		goto aG
	}
	k = d
	goto e
aH:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ab = eh - ei
	goto v
H:
	eg = m.Env.PyObject_RichCompare(m, c, x, int32(4))
	a = m.M
	cl = Fn9783(m, eg)
	a = m.M
	if 0 <= cl {
		cn = cl
		goto O
	}
	f = c
	g = d
	h = b
	i = e
	j = 37
	goto a
az:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if Z != ba {
		goto aI
	}
	aa = int32(uint32(Z) >> 3)
aJ:
	if aa != 0 {
		goto aK
	}
	k = d
	goto e
F:
	d9 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[123])))
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bS + 1
aL:
	aI = 36
	aJ = 0
	H = Fn9784(m, d, aJ, aJ)
	a = m.M
	if H == aJ {
		bV = aJ
		goto aM
	}
	aK = 0
	I = Fn9784(m, H, aK, aK)
	a = m.M
	if I == aK {
		b1 = aK
		b2 = H
		goto P
	}
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	r = Fn9785(m, I)
	a = m.M
	if r != 0 {
		goto aN
	}
	bV = I
aM:
	bW = 0
	Q = bW
	R = p
	S = aI
	T = bW
	U = bV
	goto d
ax:
	d3 = m.G35
	if bQ == d3 {
		eX = *(*float64)(unsafe.Add(a, uint32(c)+8))
		a7 = base.F64_eq(eX, float64(2))
		goto G
	}
	d4 = m.Env.PyObject_RichCompare(m, c, a6, int32(2))
	a = m.M
	bR = Fn9783(m, d4)
	a = m.M
	if 0 <= bR {
		a7 = bR
		goto G
	}
	f = c
	g = d
	h = b
	i = e
	j = 35
	goto a
aO:
	b3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	s = m.Env.PyObject_VectorcallMethod(m, eb, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
U:
	if s != 0 {
		goto aP
	}
	f = c
	g = d
	h = b
	i = e
	j = 36
	goto a
P:
	Q = b1
	R = p
	S = aI
	T = b2
	U = 0
	goto d
aN:
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	a8 = 0
	J = Fn9784(m, d, 1, a8)
	a = m.M
	if J == a8 {
		cB = p
		cC = aI
		cD = r
		cE = a8
		goto N
	}
	a9 = 0
	K = Fn9784(m, J, a9, a9)
	a = m.M
	if K == 0 {
		aM = a9
		aN = 0
		aj = p
		aO = aI
		aP = r
		aQ = J
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bZ {
		goto W
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b0
	if b0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	Y = Fn9785(m, K)
	a = m.M
	if Y != 0 {
		goto aO
	}
	b1 = K
	b2 = r
	goto P
aP:
	cb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ec = m.G17
	if cb == ec {
		goto aQ
	}
	ed = m.G5
	if s != ed {
		cS = s
		cT = cb
		cU = 36
		goto L
	}
aQ:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		y = s
		goto b
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd == 0 {
		bq = s
		goto t
	}
	y = s
	goto b
aI:
	ce = 3
	bb = Z & ce
	cf = ba & ce
	if !(uint32(bb) <= uint32(cf)) {
		aL = -1
		goto j
	}
	if !(uint32(cf) <= uint32(bb)) {
		aL = 1
		goto j
	}
	cg = 3
	ch = int32(uint32(Z) >> (uint(cg) % 32))
	ci = (ch - int32(uint32(ba)>>(uint(cg)%32))) * (1 - bb)
	if ci != 0 {
		aL = ci
		goto j
	}
	aa = ch
	goto aJ
aK:
	if aa == 1 {
		goto aH
	}
	cj = aa<<2 + 8
	bc = c + cj
	bd = aa
	be = x + cj
aR:
	ee = *(*int32)(unsafe.Add(a, uint32(bc)))
	ef = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = ee - ef
	if uint32(bd) < 2 {
		ab = bf
		goto v
	}
	ck = -4
	if bf == 0 {
		bc = bc + ck
		bd = bd + -1
		be = be + ck
		goto aR
	}
	ab = bf
	goto v
aG:
	if Z&2 != 0 {
		goto aS
	}
	cm = ab
aT:
	aL = cm
	goto j
aS:
	cm = 0 - ab
	goto aT
aF:
	ej = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[125])))
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < co {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = co + 1
aU:
	bg = 0
	L = Fn9784(m, d, bg, bg)
	a = m.M
	if L == 0 {
		aR = 0
		aS = c
		aT = bg
		aU = b
		aV = e
		aW = d
		aX = 38
		aY = l
		goto A
	}
	bh = 0
	N = Fn9784(m, L, bh, bh)
	a = m.M
	if N == 0 {
		ak = bh
		al = 0
		am = 38
		an = L
		ao = l
		goto q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cp {
		goto X
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cq
	if cq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	q = Fn9785(m, N)
	a = m.M
	if q == 0 {
		cr = 0
		Q = cr
		R = N
		S = 38
		T = cr
		U = l
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ct
	if ct != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Y:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ek = m.G36
	el = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[120])))
	if cu != ek {
		goto aV
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bi&1 == 0 {
		goto aW
	}
	em = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	n = em
f:
	if n != 0 {
		goto aX
	}
	cA = 0
	ak = cA
	al = cA
	am = 39
	an = q
	ao = l
	goto q
aY:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cw != 0 {
		goto aZ
	}
	cz = cy
a0:
	ev = m.Env.PyLong_FromLong(m, cz+-2)
	a = m.M
	n = ev
	goto f
aV:
	es = m.G35
	if cu != es {
		goto a1
	}
	eY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	et = m.Env.PyFloat_FromDouble(m, base.F64_add(eY, float64(-2)))
	a = m.M
	n = et
	goto f
aW:
	cw = bi & 2
	cx = int32(uint32(bi) >> 3)
	if cx == 1 {
		goto aY
	}
	if cx != 2 {
		goto a2
	}
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	dw = eU<<30 | eV
	if cw != 0 {
		goto a3
	}
	dx = dw
a4:
	en = m.Env.PyLong_FromLongLong(m, dx+-2)
	a = m.M
	n = en
	goto f
a2:
	eo = m.G36
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+48))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	er = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, c, cv)
	a = m.M
	n = er
	goto f
a3:
	dx = 0 - dw
	goto a4
a1:
	eu = m.Env.PyNumber_Subtract(m, c, cv)
	a = m.M
	n = eu
	goto f
aZ:
	cz = 0 - cy
	goto a0
aX:
	bj = 40
	O = Fn9784(m, d, -1, 1)
	a = m.M
	if O != 0 {
		goto aD
	}
	cB = n
	cC = bj
	cD = q
	cE = l
	goto N
aE:
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	t = m.Env.PyObject_VectorcallMethod(m, ex, b+80, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	cJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cJ {
		goto aa
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cK
	if cK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		goto ac
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cO
	if cO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	cP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cP {
		goto ad
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cQ
	if cQ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ad:
	if t == 0 {
		f = c
		g = d
		h = b
		i = e
		j = 38
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ey = m.G17
	if cR == ey {
		goto C
	}
	ez = m.G5
	if t == ez {
		goto C
	}
	cS = t
	cT = cR
	cU = 38
	goto L
at:
	eF = m.G36
	if br != eF {
		goto a5
	}
	eG = m.G36
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+44))
	eI = m.T0[eH].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	ad = eI
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	if ad != 0 {
		u = ad
		goto av
	}
	f = c
	g = k
	h = b
	i = e
	j = 41
	goto a
a5:
	eJ = m.G35
	if br == eJ {
		eK = m.G35
		eL = *(*int32)(unsafe.Add(a, uint32(eK)+44))
		eM = m.T0[eL].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		ad = eM
		goto ae
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[126])))
	eP = m.Env.PyObject_Format(m, k, eO)
	a = m.M
	ad = eP
	goto ae
aw:
	c2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c2 {
		goto af
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c3
	if c3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ax = c
	ay = k
	V = b
	az = e
	aA = c1
	goto y
as:
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	if !(de <= 1073741823) {
		f = A
		g = E
		h = C
		i = D
		j = F
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = df
	if df != 0 {
		f = A
		g = E
		h = C
		i = D
		j = F
		goto a
	}
	dg = z
	dh = A
	di = E
	dj = C
	dk = D
	dl = F
	goto z
}
func Fn11517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, cD, c, cE, af, ag, aq, cF, cG, t, R, cH, cI, cJ, S, ar int32
	var b, cK, as, cL, at, cM, T, cN, cO, cP, au, av, cQ, d, aw, cR int32
	var ah, cS, L, ax, ay, cT, cU, cV, az, k, cW, aA, cX, aB, cY, cZ int32
	var u, aC, aD, ai, aj, aE, aF, aG, aH, c0, ak, c1, N, aI, aJ, c2 int32
	var c3, c4, aK, l, c5, aL, c6, aM, c7, c8, v, aN, aO, al, aP, aQ int32
	var aR, aS, c9, am, da, O, aT, aU, db, dc, dd, aV, n, de, aW, df int32
	var aX, dg, dh, w, aY, aZ, an, a0, a1, a2, a3, a4, di, a5, dj, a6 int32
	var dk, a7, a8, a9, ba, bb, dl, E, bc, bd, dm, dn, be, do, bf, dp int32
	var dq, o, dr, bg, ds, bh, dt, du, dv, dw, bi, bj, bk, bl, dx, bm int32
	var dy, bn, dz, dA, p, bo, dB, ao, dC, P, bp, bq, dD, dE, dF, br int32
	var q, dG, bs, dH, bt, dI, dJ, x, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, U, dK, dL, dM, V, bD, bE, bF, bG, bH, bI, dN, dO, r, dP int32
	var bJ, dQ, bK, dR, dS, F, bL, bM, dT, dU, W, bN, bO, bP, bQ, bR int32
	var bS, dV, bT, dW, bU, dX, dY, e, bV, bW, dZ, bX, d0, bY, d1, d2 int32
	var y, bZ, d3, b0, d4, b1, d5, d6, G, d7, d8, z, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, d9, ca, ea, cb, eb, ec, cc, cd, ce, cf, cg, ch int32
	var ed, ee, X, ci, cj, ck, cl, cm, cn, co, cp, Y, Z, cq, g, h int32
	var i, j, A, H, I, J, K, cr, cs, aa, ab, ac, ad, ct, cu, B int32
	var C, D, cv, cw, cx, cy, f, cz, s, ae, cA, cB, cC, Q int32
	var ef int64
	_, _ = cJ, cP
	ap = 0
	cD = m.G0
	c = cD - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ap
	cE = m.G1
	ef = *(*int64)(unsafe.Add(a, uint32(cE)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ef
	if l3 == ap {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto c
	}
	if af == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 49089
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T + 125401
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, T+124823, c)
	a = m.M
c:
	cC = m.G1
	Fn11358(m, cC+49060, 612, cC+2301)
	a = m.M
	Q = 0
e:
	m.G0 = c + 80
	return Q
p:
	if d != 0 {
		goto aa
	}
	f = 614
a:
	cz = m.G1
	Fn11358(m, cz+49060, f, cz+2301)
	a = m.M
	s = 0
f:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ae == 0 {
		Q = s
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cA {
		Q = s
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cB
	if cB != 0 {
		Q = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	Q = s
	goto e
ab:
	cQ = m.Env.PyObject_GetAttr(m, b, as)
	a = m.M
	d = cQ
	goto p
ac:
	if t == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
k:
	cK = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[128])))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if at == 0 {
		goto ab
	}
	cM = m.T0[at].(func(*base.Module, int32, int32) int32)(m, b, as)
	a = m.M
	d = cM
	goto p
n:
	if l2 != 1 {
		goto Z
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = S
	b = S
	goto k
o:
	cF = m.G1
	cG = Fn11429(m, l3, l1+l2<<2, c+64, c+60, l2, af, cF+49089)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if cG < 0 {
		goto ac
	}
	if l2 != 0 {
		b = t
		goto k
	}
	if t != 0 {
		b = t
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R + 49089
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = R + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = R + 125401
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, R+124823, c+32)
	a = m.M
	goto c
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ag
	goto o
aa:
	aw = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[129])))
	ah = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[130])))
	cS = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, cR, ah, cS)
	a = m.M
	if L == 0 {
		goto af
	}
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ax {
		k = L
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ax + 1
	k = L
q:
	cW = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[131])))
	cX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if aB == 0 {
		goto ag
	}
	cY = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, k, aA)
	a = m.M
	u = cY
ah:
	if u != 0 {
		goto ai
	}
	g = d
	h = 0
	i = k
	j = 615
b:
	A = g
	H = h
	I = i
	J = 0
	K = j
g:
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		goto r
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cs
	if cs != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	if I == 0 {
		B = H
		C = J
		D = K
		goto l
	}
	aa = H
	ab = I
	ac = J
	ad = K
aj:
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ct {
		B = aa
		C = ac
		D = ad
		goto l
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cu
	if cu != 0 {
		B = aa
		C = ac
		D = ad
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	B = aa
	C = ac
	D = ad
l:
	if B == 0 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cv {
		goto m
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cw
	if cw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if C == 0 {
		f = D
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cx {
		f = D
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cy
	if cy != 0 {
		f = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	f = D
	goto a
h:
	cq = 0
	g = Y
	h = cq
	i = cq
	j = Z
	goto b
s:
	Y = d
	Z = 615
	goto h
af:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto ak
	}
	cT = m.G11
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, ay, cU)
	a = m.M
	if cV == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	az = Fn11374(m, ah)
	a = m.M
	if az == 0 {
		goto s
	}
	k = az
	goto q
ag:
	cZ = m.Env.PyObject_GetAttr(m, k, aA)
	a = m.M
	u = cZ
	goto ah
ai:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	ai = 0
	aj = 614
	aE = Fn11481(m, d, u)
	a = m.M
	if aE < ai {
		g = d
		h = u
		i = ai
		j = aj
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if aE != 0 {
		goto v
	}
	aH = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[129])))
	ak = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[130])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ak, c1)
	a = m.M
	if N == 0 {
		goto al
	}
	aI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aI {
		l = N
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aI + 1
	l = N
w:
	c5 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[132])))
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aM == 0 {
		goto am
	}
	c7 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, l, aL)
	a = m.M
	v = c7
an:
	if v != 0 {
		goto ao
	}
	g = d
	h = l
	i = ai
	j = 616
	goto b
x:
	Y = d
	Z = 616
	goto h
y:
	Y = d
	Z = 617
	goto h
z:
	if E != 0 {
		goto ap
	}
	f = 621
	goto a
aq:
	dl = m.Env.PyObject_GetAttr(m, b, a5)
	a = m.M
	E = dl
	goto z
i:
	a9 = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
		s = a9
		goto f
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba + 1
	s = bb
	goto f
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto i
al:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto ar
	}
	c2 = m.G11
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, aJ, c3)
	a = m.M
	if c4 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	aK = Fn11374(m, ak)
	a = m.M
	if aK == 0 {
		goto x
	}
	l = aK
	goto w
am:
	c8 = m.Env.PyObject_GetAttr(m, l, aL)
	a = m.M
	v = c8
	goto an
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	al = 0
	aP = Fn11481(m, d, v)
	a = m.M
	if !(al <= aP) {
		g = d
		h = al
		i = v
		j = aj
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	if aP != 0 {
		goto v
	}
	aS = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[129])))
	am = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[130])))
	da = *(*int32)(unsafe.Add(a, uint32(am)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, c9, am, da)
	a = m.M
	if O == 0 {
		goto as
	}
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aT {
		n = O
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aT + 1
	n = O
C:
	de = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[133])))
	df = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if aX == 0 {
		goto at
	}
	dg = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, n, aW)
	a = m.M
	w = dg
au:
	if w != 0 {
		goto av
	}
	g = d
	h = al
	i = n
	j = 617
	goto b
as:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto aw
	}
	db = m.G11
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, aU, dc)
	a = m.M
	if dd == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aV = Fn11374(m, am)
	a = m.M
	if aV == 0 {
		goto y
	}
	n = aV
	goto C
at:
	dh = m.Env.PyObject_GetAttr(m, n, aW)
	a = m.M
	w = dh
	goto au
av:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	an = 0
	a0 = Fn11481(m, d, w)
	a = m.M
	if !(an <= a0) {
		A = d
		H = w
		I = 0
		J = an
		K = aj
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if a0 != 0 {
		goto i
	}
	di = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[134])))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if a6 == 0 {
		goto aq
	}
	dk = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, b, a5)
	a = m.M
	E = dk
	goto z
ap:
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	dm = m.G5
	if E == dm {
		goto j
	}
	dn = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[134])))
	do = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bf == 0 {
		goto ax
	}
	dp = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, b, be)
	a = m.M
	o = dp
ay:
	if o != 0 {
		goto az
	}
	f = 622
	goto a
j:
	dx = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[128])))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bn == 0 {
		goto aA
	}
	dz = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, b, bm)
	a = m.M
	p = dz
aB:
	if p != 0 {
		goto aC
	}
	f = 623
	goto a
ax:
	dq = m.Env.PyObject_GetAttr(m, b, be)
	a = m.M
	o = dq
	goto ay
az:
	dr = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[135])))
	ds = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ds)+76))
	if bh == 0 {
		goto aD
	}
	dt = m.G31
	du = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, o, bg, dt)
	a = m.M
	bi = du
aE:
	bj = 0
	if bj <= bi {
		goto aF
	}
	g = o
	h = 0
	i = bj
	j = 622
	goto b
aD:
	dv = m.G31
	dw = m.Env.PyObject_SetAttr(m, o, bg, dv)
	a = m.M
	bi = dw
	goto aE
aF:
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto j
aA:
	dA = m.Env.PyObject_GetAttr(m, b, bm)
	a = m.M
	p = dA
	goto aB
aC:
	bo = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[129])))
	ao = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[130])))
	dC = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dB, ao, dC)
	a = m.M
	if P == 0 {
		goto aG
	}
	bp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bp {
		q = P
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bp + 1
	q = P
H:
	dG = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[136])))
	dH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bt == 0 {
		goto aH
	}
	dI = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, q, bs)
	a = m.M
	x = dI
aI:
	bu = 623
	if x != 0 {
		goto aJ
	}
	A = p
	H = q
	I = 0
	J = an
	K = bu
	goto g
I:
	Y = p
	Z = 623
	goto h
aG:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aK
	}
	dD = m.G11
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bq, dE)
	a = m.M
	if dF == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	br = Fn11374(m, ao)
	a = m.M
	if br == 0 {
		goto I
	}
	q = br
	goto H
aH:
	dJ = m.Env.PyObject_GetAttr(m, q, bs)
	a = m.M
	x = dJ
	goto aI
aJ:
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
	bx = 0
	by = Fn11481(m, p, x)
	a = m.M
	if by < bx {
		g = p
		h = bx
		i = x
		j = bu
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bz {
		goto K
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bA
	if bA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bB {
		goto L
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bC
	if bC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if by == 0 {
		goto aL
	}
	if 1073741823 < U {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 1
aM:
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dK
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	V = m.Env.PyObject_VectorcallMethod(m, dM, c+64, int32(-2147483646), int32(0))
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bD {
		goto M
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bE
	if bE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
M:
	if V != 0 {
		goto aN
	}
	f = 624
	goto a
d:
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < co {
		s = cn
		goto f
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = co + 1
	s = cp
	goto f
N:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	goto d
aL:
	if 1073741823 < U {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 1
aO:
	bH = 626
	bI = 0
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[130])))
	r = Fn11362(m, dO)
	a = m.M
	if r != 0 {
		goto aP
	}
	g = b
	h = 0
	i = bI
	j = bH
	goto b
aN:
	bF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bF {
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bG
	if bG == 0 {
		cm = V
		goto N
	}
	goto d
aP:
	dP = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[131])))
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bK == 0 {
		goto aQ
	}
	dR = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, r, bJ)
	a = m.M
	F = dR
aR:
	if F != 0 {
		goto aS
	}
	g = b
	h = r
	i = bI
	j = bH
	goto b
aQ:
	dS = m.Env.PyObject_GetAttr(m, r, bJ)
	a = m.M
	F = dS
	goto aR
aS:
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = F
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	W = m.Env.PyObject_VectorcallMethod(m, dU, c+64, int32(-2147483646), int32(0))
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bN {
		goto P
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bO
	if bO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
P:
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	if W == 0 {
		f = 626
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		goto R
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	dV = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[139])))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bU == 0 {
		goto aT
	}
	dX = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, b, bT)
	a = m.M
	e = dX
aU:
	bV = 627
	if e == 0 {
		f = bV
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bW + 1
aV:
	dZ = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[140])))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bY == 0 {
		goto aW
	}
	d1 = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, b, bX)
	a = m.M
	y = d1
aX:
	bZ = 0
	if y != 0 {
		goto aY
	}
	A = e
	H = 0
	I = bZ
	J = e
	K = 628
	goto g
aT:
	dY = m.Env.PyObject_GetAttr(m, b, bT)
	a = m.M
	e = dY
	goto aU
aW:
	d2 = m.Env.PyObject_GetAttr(m, b, bX)
	a = m.M
	y = d2
	goto aX
aY:
	d3 = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[141])))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if b1 == 0 {
		goto aZ
	}
	d5 = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, b, b0)
	a = m.M
	G = d5
a0:
	if G != 0 {
		goto a1
	}
	A = e
	H = y
	I = bZ
	J = e
	K = 629
	goto g
aZ:
	d6 = m.Env.PyObject_GetAttr(m, b, b0)
	a = m.M
	G = d6
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = y
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e
	z = m.Env.PyObject_VectorcallMethod(m, d8, c+64, int32(-2147483645), int32(0))
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto S
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		goto U
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b7
	if b7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	if z == 0 {
		f = bV
		goto a
	}
	d9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[143])))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ea)+76))
	if cb == 0 {
		goto a2
	}
	eb = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, b, ca, z)
	a = m.M
	cc = eb
a3:
	cd = 0
	if cd <= cc {
		goto a4
	}
	aa = cd
	ab = z
	ac = 0
	ad = 627
	goto aj
a2:
	ec = m.Env.PyObject_SetAttr(m, b, ca, z)
	a = m.M
	cc = ec
	goto a3
a4:
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ce {
		goto W
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cf
	if cf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	cg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cg {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cg + 1
a5:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ch
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	X = m.Env.PyObject_VectorcallMethod(m, ee, c+64, int32(-2147483647), ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ci {
		goto X
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	if cj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
X:
	if X == 0 {
		f = 631
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ck {
		goto d
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cl
	if cl != 0 {
		goto d
	}
	cm = X
	goto N
}
func Fn11555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, c1, b, aQ, aw, ax, aR, ay, aS, az, aT, c2, c3, aU, c4, S int32
	var aV, T, c5, aA, c6, U, aW, aB, aC, aX, aD, aY, c7, V, aZ, E int32
	var c8, a0, a1, c9, da, db, B, dc, a2, W, d, dd, a3, de, df, h int32
	var dg, dh, di, dj, a4, a5, a6, a7, a8, dk, a9, dl, ba, dm, dn, i int32
	var bb, bc, do, dp, X, bd, aE, be, bf, bg, bh, bi, dq, aF, Y, aG int32
	var bj, bk, aH, dr, bl, aI, bm, ds, dt, bn, du, bo, dv, dw, j, bp int32
	var bq, br, dx, dy, k, bs, aJ, bt, bu, bv, dz, dA, dB, dC, bw, bx int32
	var by, dD, aK, dE, F, bz, bA, dF, dG, dH, bB, l, dI, bC, dJ, bD int32
	var dK, dL, v, bE, bF, bG, bH, bI, bJ, dM, bK, dN, bL, dO, dP, c int32
	var bM, bN, G, e, Z, aa, ab, ac, bO, dQ, dR, dS, aL, dT, dU, dV int32
	var dW, bP, dX, bQ, dY, dZ, w, d0, d1, d2, bR, bS, bT, d3, d4, d5 int32
	var d6, d7, ad, bU, bV, bW, bX, bY, bZ, b0, b1, q, r, s, t, u int32
	var aM, b2, b3, b4, b5, b6, b7, d8, aN, d9, H, b8, b9, ea, eb, ec int32
	var ca, n, ed, cb, ee, cc, ef, eg, o, cd, ce, cf, eh, ei, aO, aP int32
	var cg, ch, ci, cj, C, ck, cl, x, ej, cm, ek, y, cn, ae, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, I, J, K, L, z, cA int32
	var cB, af, ag, ah, ai, cC, cD, N, O, P, aj, ak, al, cE, cF, am int32
	var A, an, cG, cH, cI, cJ, cK, cL, f, g, cM, D, p, ao, cN, cO int32
	var ap, cP, cQ, aq, cR, cS, cT, ar, el, em, en, as, cU, cV, at, cW int32
	var cX, au, cY, cZ, c0, Q, R int32
	var eo, ep int64
	_, _, _ = c8, db, en
	av = 0
	c1 = m.G0
	b = c1 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aQ = m.G1
	eo = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ep
	if l3 == av {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto l
	}
	if aw == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 35129
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 30796
	c8 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ac
	}
	a0 = E + 6360
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	if l2 < 2 {
		goto ae
	}
	a1 = 3
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, E+124823, b)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cW {
		goto m
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cX
	if cX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
m:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au == 0 {
		goto n
	}
	cY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cY {
		goto n
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cZ
	if cZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
n:
	c0 = m.G1
	Fn11358(m, c0+35100, 924, c0+2301)
	a = m.M
	Q = 0
	R = b
f:
	m.G0 = R + 112
	return Q
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 0 {
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cU {
		goto e
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cV
	if cV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 35129
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 30796
	el = m.G10
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ar+124823, b+32)
	a = m.M
	goto l
d:
	dc = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[147])))
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if a3 == 0 {
		goto ag
	}
	de = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, d, a2)
	a = m.M
	h = de
ah:
	if h != 0 {
		goto ai
	}
	f = 925
	g = b
a:
	cM = m.G1
	Fn11358(m, cM+35100, f, cM+2301)
	a = m.M
	D = 0
	p = g
C:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+64))
	if ao == 0 {
		goto o
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cN {
		goto o
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cO
	if cO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if ap == 0 {
		goto p
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cP {
		goto p
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cQ
	if cQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if aq == 0 {
		Q = D
		R = p
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cR {
		Q = D
		R = p
		goto f
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cS
	if cS != 0 {
		Q = D
		R = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	Q = D
	R = p
	goto f
x:
	switch l2 + -2 {
	case 0:
		aB = av
		goto D
	case 1:
		goto aj
	default:
		goto ab
	}
y:
	c2 = m.G1
	c3 = Fn11429(m, l3, l1+l2<<2, b+80, b+64, l2, aw, c2+35129)
	a = m.M
	if c3 < 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aU != 0 {
		T = aU
		goto ak
	}
	c4 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[148])))
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aV {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aV + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = S
ak:
	if 1 < uint32(l2) {
		B = T
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if c5 == 0 {
		cT = l2
		goto B
	}
	aA = l2 + 1
	if aA == 2 {
		B = T
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b+64+aA<<2)))
	if c6 == 0 {
		cT = aA
		goto B
	}
	B = T
	goto d
z:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aT + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	goto y
A:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aS + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	goto z
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aR {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aR + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	goto A
D:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aX {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aX + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aY {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aY + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	if aB != 0 {
		B = aB
		goto d
	}
	c7 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[148])))
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aZ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	B = V
	goto d
aj:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aW + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	aB = U
	goto D
ac:
	a0 = E + 7330
	goto ad
ae:
	a1 = 2
	goto af
ag:
	df = m.Env.PyObject_GetAttr(m, d, a2)
	a = m.M
	h = df
	goto ah
ai:
	dg = m.G31
	if h == dg {
		goto E
	}
	dh = m.G30
	if h == dh {
		goto E
	}
	di = m.G5
	if h != di {
		goto at
	}
E:
	dj = m.G31
	a6 = base.B2i32(h == dj)
au:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if a6 == 0 {
		goto q
	}
	dk = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[147])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if ba == 0 {
		goto av
	}
	dm = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	i = dm
aw:
	bb = 926
	if i == 0 {
		f = bb
		g = b
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bc + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	X = m.Env.PyObject_VectorcallMethod(m, dp, b+80, int32(-2147483646), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto r
	}
	aE = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		bf = aE
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto r
	}
	bf = be
ay:
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if X == 0 {
		f = bb
		g = b
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	dq = m.G67
	aF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(dq)))
	if aF == Y {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+172))
	if aG == 0 {
		goto az
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if bj < 1 {
		goto s
	}
	bk = bj
	aH = aG + 16
aA:
	dr = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dr == Y {
		goto g
	}
	bl = bk + -1
	if bl == 0 {
		goto s
	}
	bk = bl
	aH = aH + 4
	goto aA
b:
	cJ = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < cK {
		D = cJ
		p = b
		goto C
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = cK + 1
	D = cL
	p = b
	goto C
G:
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	goto b
h:
	if A == 0 {
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cG {
		goto t
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cH
	if cH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	f = an
	g = am
	goto a
H:
	cE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cE {
		am = b
		A = ak
		an = al
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cF
	if cF != 0 {
		am = b
		A = ak
		an = al
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	am = b
	A = ak
	an = al
	goto h
i:
	if N == 0 {
		am = b
		A = O
		an = P
		goto h
	}
	aj = N
	ak = O
	al = P
	goto H
I:
	cC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cC {
		N = af
		O = ah
		P = ai
		goto i
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cD
	if cD != 0 {
		N = af
		O = ah
		P = ai
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	N = af
	O = ah
	P = ai
	goto i
j:
	if z == 0 {
		goto u
	}
	cA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cA {
		goto u
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cB
	if cB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if J == 0 {
		N = I
		O = K
		P = L
		goto i
	}
	af = I
	ag = J
	ah = K
	ai = L
	goto I
J:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto K
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	if b4 == 0 {
		goto b
	}
	b7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[129])))
	aN = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[150])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aN, d9)
	a = m.M
	if H == 0 {
		goto aB
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b8 {
		n = H
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b8 + 1
	n = H
L:
	ed = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[151])))
	ee = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if cc == 0 {
		goto aC
	}
	ef = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, n, cb)
	a = m.M
	o = ef
aD:
	if o != 0 {
		goto aE
	}
	cd = 0
	af = cd
	ag = n
	ah = cd
	ai = 930
	goto I
c:
	aM = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b2 {
		I = aM
		J = r
		K = s
		L = t
		z = u
		goto j
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b3
	if b3 != 0 {
		I = aM
		J = r
		K = s
		L = t
		z = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	I = aM
	J = r
	K = s
	L = t
	z = u
	goto j
aF:
	bO = 0
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[152])))
	dS = m.Env.PyDict_SetItem(m, e, dR, B)
	a = m.M
	if bO <= dS {
		goto aG
	}
	q = c
	r = c
	s = bO
	t = G
	u = e
	goto c
k:
	q = Z
	r = aa
	s = ab
	t = ac
	u = 0
	goto c
at:
	a4 = 0
	a5 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if a4 <= a5 {
		a6 = a5
		goto au
	}
	Z = h
	aa = 0
	ab = a4
	ac = 925
	goto k
av:
	dn = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	i = dn
	goto aw
s:
	by = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[129])))
	aK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[153])))
	dE = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dD, aK, dE)
	a = m.M
	if F == 0 {
		goto aH
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		l = F
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bz + 1
	l = F
M:
	dI = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[154])))
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bD == 0 {
		goto aI
	}
	dK = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, l, bC)
	a = m.M
	v = dK
aJ:
	if v != 0 {
		goto aK
	}
	bE = 0
	Z = l
	aa = bE
	ab = bE
	ac = 931
	goto k
g:
	dt = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[139])))
	du = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bo == 0 {
		goto aL
	}
	dv = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, d, bn)
	a = m.M
	j = dv
aM:
	bp = 929
	if j == 0 {
		f = bp
		g = b
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bq + 1
aN:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	k = m.Env.PyObject_VectorcallMethod(m, dy, b+80, int32(-2147483647), br)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto v
	}
	aJ = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		bu = aJ
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto v
	}
	bu = bt
aO:
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if k == 0 {
		f = bp
		g = b
		goto a
	}
	dz = m.G31
	if k == dz {
		goto N
	}
	dA = m.G30
	if k == dA {
		goto N
	}
	dB = m.G5
	if k != dB {
		goto aP
	}
N:
	dC = m.G31
	b4 = base.B2i32(k == dC)
	goto J
az:
	aI = aF
aQ:
	if aI == 0 {
		goto aR
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aI)+128))
	if bm != Y {
		aI = bm
		goto aQ
	}
	goto g
aR:
	ds = m.G14
	if Y != ds {
		goto s
	}
	goto g
aL:
	dw = m.Env.PyObject_GetAttr(m, d, bn)
	a = m.M
	j = dw
	goto aM
aP:
	bw = 0
	bx = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bw <= bx {
		b4 = bx
		goto J
	}
	Z = k
	aa = 0
	ab = bw
	ac = 929
	goto k
aH:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto O
	}
	dF = m.G11
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, bA, dG)
	a = m.M
	if dH != 0 {
		goto aS
	}
	f = 931
	g = b
	goto a
O:
	bB = Fn11374(m, aK)
	a = m.M
	if bB != 0 {
		l = bB
		goto M
	}
	f = 931
	g = b
	goto a
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aI:
	dL = m.Env.PyObject_GetAttr(m, l, bC)
	a = m.M
	v = dL
	goto aJ
aK:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	bH = m.Env.PyObject_IsInstance(m, W, v)
	a = m.M
	if bH == -1 {
		aj = v
		ak = 0
		al = 931
		goto H
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	if bH != 0 {
		goto b
	}
	dM = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[139])))
	dN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bL == 0 {
		goto aT
	}
	dO = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, d, bK)
	a = m.M
	c = dO
aU:
	bM = 932
	if c == 0 {
		f = bM
		g = b
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
aV:
	G = 933
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto aF
	}
	Z = c
	aa = c
	ab = 0
	ac = G
	goto k
aT:
	dP = m.Env.PyObject_GetAttr(m, d, bK)
	a = m.M
	c = dP
	goto aU
aG:
	aL = 0
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[156])))
	dV = m.Env.PyDict_SetItem(m, e, dU, W)
	a = m.M
	if !(aL <= dV) {
		q = c
		r = c
		s = aL
		t = G
		u = e
		goto c
	}
	dW = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[147])))
	dX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bQ == 0 {
		goto aW
	}
	dY = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, d, bP)
	a = m.M
	w = dY
aX:
	if w != 0 {
		goto aY
	}
	q = c
	r = c
	s = aL
	t = 935
	u = e
	goto c
aW:
	dZ = m.Env.PyObject_GetAttr(m, d, bP)
	a = m.M
	w = dZ
	goto aX
aY:
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[157])))
	d2 = m.Env.PyDict_SetItem(m, e, d1, w)
	a = m.M
	if !(0 <= d2) {
		q = c
		r = c
		s = w
		t = G
		u = e
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto R
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	bT = 0
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[158])))
	d5 = m.Env.PyDict_SetItem(m, e, d4, d)
	a = m.M
	if !(bT <= d5) {
		q = c
		r = c
		s = bT
		t = G
		u = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, d7, b+80, int32(-2147483646), int32(0))
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto S
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto U
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if ad == 0 {
		f = bM
		g = b
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b0 {
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b1
	if b1 != 0 {
		goto b
	}
	cI = ad
	goto G
aB:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto V
	}
	ea = m.G11
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, b9, eb)
	a = m.M
	if ec != 0 {
		goto aZ
	}
	f = 930
	g = b
	goto a
V:
	ca = Fn11374(m, aN)
	a = m.M
	if ca != 0 {
		n = ca
		goto L
	}
	f = 930
	g = b
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aC:
	eg = m.Env.PyObject_GetAttr(m, n, cb)
	a = m.M
	o = eg
	goto aD
aE:
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto W
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	eh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ei = m.G43
	if eh == ei {
		goto a0
	}
	C = o
	ck = b + 80 | 4
	cl = -2147483645
	x = 0
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	ej = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	cm = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ek
	y = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[161])))
	if y == 0 {
		cv = C
		cw = x
		goto a2
	}
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cn {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cn + 1
a3:
	ae = m.Env.PyObject_Vectorcall(m, C, ck, cl, y)
	a = m.M
	if x == 0 {
		goto w
	}
	co = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < co {
		goto w
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cp
	if cp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cq {
		goto X
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cr
	if cr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	cs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ct
	if ct != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	if ae != 0 {
		goto a4
	}
	cu = 0
	cv = cu
	cw = cu
a2:
	cx = 0
	I = cv
	J = cx
	K = cx
	L = 930
	z = cw
	goto j
a0:
	aO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cg {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cg + 1
a5:
	ch = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ch {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ch + 1
a6:
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	C = aO
	ck = b + 80
	cl = 4
	x = aP
	goto a1
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cy {
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cz
	if cz == 0 {
		cI = ae
		goto G
	}
	goto b
	goto b
}
func Fn13601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, cB, b, cC, aa, ab, am, cD, an, cE, r, J, cF, cG, cH, K int32
	var ao, c, ac, cI, ap, cJ, aq, cK, L, cL, cM, cN, ar, as, cO, n int32
	var cP, at, au, s, cQ, av, aw, ax, d, cR, ay, az, t, aA, aB, aC int32
	var N, cS, u, aD, cT, O, ad, aE, aF, aG, aH, F, y, aI, aJ, aK int32
	var G, aL, aM, aN, aO, aP, aQ, aR, aS, aT, P, cU, ae, v, cV, aU int32
	var af, aV, ag, aW, cW, w, f, g, cX, aX, cY, aY, cZ, c0, e, aZ int32
	var a0, c1, c2, a1, ah, c3, a2, a3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, ai, a4, a5, de, df, a6, a7, dg, h, Q, a8, a9, dh, ba int32
	var di, bb, dj, dk, bc, bd, be, dl, bf, dm, bg, dn, do, i, dp, dq int32
	var dr, ds, bh, bi, bj, bk, bl, bm, dt, bn, du, bo, dv, dw, j, bp int32
	var bq, br, dx, dy, H, bs, aj, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, dz, bF, dA, bG, dB, dC, dD, bH, dE, dF, dG, dH, z int32
	var bI, bJ, bK, bL, R, S, bM, bN, bO, bP, o, T, bQ, bR, A, bS int32
	var B, p, C, D, dI, bT, dJ, dK, dL, bU, dM, dN, dO, dP, k, bV int32
	var bW, bX, bY, dQ, dR, dS, dT, dU, ak, bZ, b0, dV, U, x, b1, V int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, W, cf, cg int32
	var ch, ci, cj, ck, cl, l, X, cm, cn, q, Y, co, cp, cq, cr, cs int32
	var ct, cu, cv, E, Z, cw, cx, cy, I int32
	var dW, dX, dY, cz, cA int64
	var dZ float64
	_, _ = cH, cN
	al = 0
	cB = m.G0
	b = cB - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	cC = m.G1
	dW = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dW
	if l3 == al {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 26043
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 125401
	cL = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, L+124823, b)
	a = m.M
b:
	cy = m.G1
	Fn13461(m, cy+25998, 114, cy+2597)
	a = m.M
	I = 0
g:
	m.G0 = b + 80
	return I
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	if n != 0 {
		goto ab
	}
	q = 0
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		goto i
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
i:
	if q == 0 {
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cq {
		goto j
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cr
	if cr != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	cs = m.G1
	Fn13461(m, cs+25998, 115, cs+2597)
	a = m.M
	E = 0
D:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z == 0 {
		I = E
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		I = E
		goto g
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cx
	if cx != 0 {
		I = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	I = E
	goto g
ac:
	cO = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	n = cO
	goto C
ad:
	if r == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
k:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	cI = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[163])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aq == ac {
		goto ac
	}
	cK = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	n = cK
	goto C
A:
	if l2 != 1 {
		goto aa
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ao + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	c = K
	goto k
B:
	cD = m.G1
	an = 0
	cE = Fn13583(m, l3, l1+l2<<2, b+56, b+52, l2, aa, cD+26043, an)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cE < an {
		goto ad
	}
	if l2 != 0 {
		c = r
		goto k
	}
	if r != 0 {
		c = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 26043
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 125401
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, J+124823, b+32)
	a = m.M
	goto b
Z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < am {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = am + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	goto B
c:
	ct = m.G5
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < cu {
		E = ct
		goto D
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = cu + 1
	E = cv
	goto D
ab:
	cP = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(n)+4))
	au = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[164])))
	s = m.Env.X_PyType_Lookup(m, at, au)
	a = m.M
	if s == 0 {
		goto ag
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cQ)+136))
	if av != 0 {
		goto ah
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		d = s
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw + 1
	d = s
E:
	cR = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(n)+4))
	az = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[165])))
	t = m.Env.X_PyType_Lookup(m, ay, az)
	a = m.M
	if t == 0 {
		goto ai
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+136))
	if aB != 0 {
		goto aj
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aC + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	u = t
	aD = aA
al:
	cT = m.G43
	if aD == cT {
		goto am
	}
	F = u
	y = 0
	aI = b + 60
	aJ = -2147483648
an:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	G = Fn13451(m, F, aI, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	if y == aK {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aN {
		goto F
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aO
	if aO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
F:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	if G == aP {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aQ {
		goto G
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aR
	if aR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto H
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(P)+92))
	ae = cU
ao:
	v = *(*int32)(unsafe.Add(a, uint32(ae)))
	if v == 0 {
		goto ap
	}
	cV = m.G5
	if v != cV {
		goto aq
	}
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aU != 0 {
		ae = aU
		goto ao
	}
	af = 0
	w = af
	f = af
	g = af
ar:
	cX = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[166])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aY == 0 {
		goto as
	}
	cZ = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	e = cZ
at:
	aZ = 116
	if e == 0 {
		o = aZ
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c1 = m.G36
	c2 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[167])))
	if a0 != c1 {
		goto au
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ah&1 == 0 {
		goto av
	}
	c3 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	h = c3
e:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto aw
	}
	if 1073741823 < Q {
		goto I
	}
	a8 = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	dh = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[166])))
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(di)+76))
	if bb == a9 {
		goto ax
	}
	dj = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, h)
	a = m.M
	bc = dj
ay:
	if 0 <= bc {
		goto az
	}
	R = h
	S = 116
aA:
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		o = S
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		o = S
		goto d
	}
	bO = R
	bP = S
aB:
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	o = bP
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		A = o
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bQ {
		A = o
		goto f
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bR
	if bR != 0 {
		A = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	A = o
f:
	bS = m.G1
	Fn13461(m, bS+25998, A, bS+2597)
	a = m.M
	Fn13593(m, P, b+72, b+68, b+76)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	D = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if D == 0 {
		x = p
		goto n
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dI)+64))
	if bT != 0 {
		goto aC
	}
	dJ = m.Env.PyObject_Call(m, d, D, int32(0))
	a = m.M
	k = dJ
J:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto K
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bX {
		goto L
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bY
	if bY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if k == 0 {
		x = p
		goto n
	}
	dQ = m.G31
	if k == dQ {
		goto M
	}
	dR = m.G30
	if k == dR {
		goto M
	}
	dS = m.G5
	if k != dS {
		goto aD
	}
M:
	dT = m.G31
	ak = base.B2i32(k == dT)
aE:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bZ {
		goto N
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b0
	if b0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	if ak < 0 {
		x = p
		goto n
	}
	if ak != 0 {
		goto aF
	}
	dV = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13485(m, dV, B, p, C)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	x = U
n:
	b1 = *(*int32)(unsafe.Add(a, uint32(P)+92))
	V = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = w
	if V == 0 {
		goto o
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		goto o
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b3
	if b3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto p
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if f == 0 {
		l = x
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		l = x
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		l = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = x
a:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		q = l
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		q = l
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	if cn != 0 {
		q = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	q = l
	goto h
O:
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	goto c
q:
	l = 0
	goto a
aG:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if a2 != 0 {
		goto aH
	}
	a7 = a6
aI:
	dg = m.Env.PyLong_FromLong(m, a7+-1)
	a = m.M
	h = dg
	goto e
ag:
	de = m.G4
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	m.Env.PyErr_SetObject(m, df, au)
	a = m.M
	goto q
ah:
	ax = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, s, n, at)
	a = m.M
	if ax == 0 {
		goto q
	}
	d = ax
	goto E
m:
	ai = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		l = ai
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		l = ai
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = ai
	goto a
ai:
	dc = m.G4
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	m.Env.PyErr_SetObject(m, dd, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto m
aj:
	N = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, t, n, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	if N == 0 {
		goto m
	}
	cS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	u = N
	aD = cS
	goto al
am:
	O = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aE {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE + 1
aJ:
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aF {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aF + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto P
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	F = O
	y = ad
	aI = b + 56
	aJ = 1
	goto an
aq:
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aV + 1
aL:
	ag = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aW {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW + 1
aM:
	cW = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	f = cW
	g = ag
	goto ar
as:
	c0 = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	e = c0
	goto at
au:
	c9 = m.G35
	if a0 != c9 {
		goto aN
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	da = m.Env.PyFloat_FromDouble(m, base.F64_add(dZ, float64(-1)))
	a = m.M
	h = da
	goto e
av:
	a2 = ah & 2
	a3 = int32(uint32(ah) >> 3)
	if a3 == 1 {
		goto aG
	}
	if a3 != 2 {
		goto aO
	}
	dX = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	dY = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	cz = dX<<30 | dY
	if a2 != 0 {
		goto aP
	}
	cA = cz
aQ:
	c4 = m.Env.PyLong_FromLongLong(m, cA+-1)
	a = m.M
	h = c4
	goto e
aO:
	c5 = m.G36
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+48))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	c8 = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, e, a1)
	a = m.M
	h = c8
	goto e
aP:
	cA = 0 - cz
	goto aQ
aN:
	db = m.Env.PyNumber_InPlaceSubtract(m, e, a1)
	a = m.M
	h = db
	goto e
aH:
	a7 = 0 - a6
	goto aI
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto R
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if bk != 0 {
		goto aR
	}
	dt = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[168])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bo == 0 {
		goto aS
	}
	dv = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	j = dv
aT:
	bp = 118
	if j == 0 {
		A = bp
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bq + 1
aU:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	H = m.Env.PyObject_VectorcallMethod(m, dy, b+56, int32(-2147483647), br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if bs < 1073741824 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
r:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bw
	if H == bw {
		A = bp
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bx {
		goto S
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = by
	if by != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
aR:
	if g == 0 {
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto s
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if w == 0 {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto t
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto u
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	if bE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	dz = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[170])))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dA)+64))
	if bG != 0 {
		goto aW
	}
	dB = m.Env.PyObject_Call(m, d, bF, int32(0))
	a = m.M
	z = dB
T:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto U
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if z == 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto c
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto c
	}
	cl = z
	goto O
aw:
	if 1073741823 < Q {
		o = aZ
		goto d
	}
	bi = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	bj = 116
	if bi != 0 {
		o = bj
		goto d
	}
	bO = e
	bP = bj
	goto aB
ax:
	dk = m.Env.PyObject_SetAttr(m, c, ba, h)
	a = m.M
	bc = dk
	goto ay
az:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto V
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	dl = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[166])))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bg == 0 {
		goto aX
	}
	dn = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, bf)
	a = m.M
	i = dn
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	if i != 0 {
		goto aZ
	}
	o = 117
	goto d
aX:
	do = m.Env.PyObject_GetAttr(m, c, bf)
	a = m.M
	i = do
	goto aY
aZ:
	dp = m.G31
	if i == dp {
		goto W
	}
	dq = m.G30
	if i == dq {
		goto W
	}
	dr = m.G5
	if i != dr {
		goto a0
	}
W:
	ds = m.G31
	bk = base.B2i32(i == ds)
	goto Q
a0:
	bh = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bh {
		bk = bh
		goto Q
	}
	R = i
	S = 117
	goto aA
aS:
	dw = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	j = dw
	goto aT
aV:
	aj = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bu = aj
a2:
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto r
a1:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt
	goto a2
aW:
	dC = m.G1
	dD = m.Env.Py_EnterRecursiveCall(m, dC+19531)
	a = m.M
	if dD != 0 {
		goto X
	}
	bH = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, d, bF, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bH != 0 {
		z = bH
		goto T
	}
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE != 0 {
		goto X
	}
	dF = m.G1
	dG = m.G12
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	m.Env.PyErr_SetString(m, dH, dF+56327)
	a = m.M
X:
	z = 0
	goto T
aF:
	if B == 0 {
		goto v
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto v
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b9
	if b9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	if p == 0 {
		goto w
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto w
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cb
	if cb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if C == 0 {
		goto x
	}
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cc {
		goto x
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cd
	if cd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	ce = *(*int32)(unsafe.Add(a, uint32(P)+92))
	W = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = w
	if W == 0 {
		goto y
	}
	cf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cf {
		goto y
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cg
	if cg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	if g == 0 {
		goto z
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ch {
		goto z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ci
	if ci != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if f == 0 {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto c
	}
	cl = f
	goto O
aC:
	dK = m.G1
	dL = m.Env.Py_EnterRecursiveCall(m, dK+19531)
	a = m.M
	if dL != 0 {
		goto Y
	}
	bU = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, d, D, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bU != 0 {
		k = bU
		goto J
	}
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM != 0 {
		goto Y
	}
	dN = m.G1
	dO = m.G12
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	m.Env.PyErr_SetString(m, dP, dN+56327)
	a = m.M
Y:
	k = 0
	goto J
aD:
	dU = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	ak = dU
	goto aE
}
func Fn14080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, e, A, ag, B, j, C, D, E, F, ah, ai, G, H, aj int32
	var o, I, J, ak, f, b, al, d, am, an, ao, h, p, q, K, L int32
	var r, s, N, t, ap, u, O, aq, P, v, Q, w, x, R, S, y int32
	var T, ar, c, k, as, at, U, l, i, V, W, X, au, Y, av, n int32
	var Z, aa, z, aw, ab, ax, ay, az, ac, ad, aA, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	Fn14082(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
l:
	ag = Fn14096(m, e)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ag != 0 {
		goto m
	}
k:
	ah = m.G29
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetNone(m, ai)
	a = m.M
m:
	G = 0
	H = 1
	aj = Fn14085(m, l0, G, l1, H)
	a = m.M
	switch aj + H {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = av
p:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	z = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[171])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 12016
r:
	if ab == ax {
		goto s
	}
	ad = ac
t:
	m.Env.PyErr_SetString(m, az, z+ad)
	a = m.M
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aA)
	goto j
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = m.G5
	if X != au {
		n = X
		goto p
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Y)
	return Y
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if J == I {
		g = G
		goto b
	}
	ak = m.G29
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	al = m.G22
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	if b == d {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if -1 < an {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if ao&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if K != f {
		q = K
		goto w
	}
	c = h
a:
	k = c
e:
	U = k
y:
	if U == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		g = i
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	as = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if as != 0 {
		goto d
	}
	at = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	U = at
	goto y
u:
	P = 1
	if b == d {
		c = P
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= Q {
		goto A
	}
	k = 0
	goto e
x:
	ap = m.G14
	if f == ap {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto B
	}
	c = h
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= L) {
		k = 0
		goto e
	}
	r = p + 16
	s = L + -1
D:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(N == f) | base.B2i32(N == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	aq = m.G14
	k = base.B2i32(d == aq)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if T != d {
		y = T
		goto E
	}
	c = P
	goto a
A:
	w = v + 16
	x = Q + -1
G:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(R == d)
	if R == d {
		c = S
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = S
	goto a
F:
	ar = m.G14
	c = base.B2i32(d == ar)
	goto a
q:
	ac = 12010
	goto r
s:
	ad = 12048
	goto t
}
func Fn14090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aB, b, aC, aD, c, H, aE, d, aF, aG, aH, aI, I, aJ, J, u int32
	var K, v, w, L, N, x, O, aK, k, P, y, z, Q, aL, R, A int32
	var g, aM, aN, aO, p, B, S, C, T, aP, U, D, V, aQ, W, l int32
	var E, aR, q, aS, X, Y, Z, r, aa, ab, ac, F, aT, aU, ad, aV int32
	var aW, aX, ae, aY, aZ, a0, f, af, ag, a1, ah, a2, ai, a3, a4, a5 int32
	var aj, a6, a7, a8, a9, ak, ba, e, al, am, h, an, ao, bb, G, s int32
	var ap, aq, bc, bd, n, ar, be, as, at, bf, i, bg, bh, bi, au, av int32
	var aw, t, bj, j, bk, bl, bm, ax, ay, az, aA, o int32
	_, _ = a0, bd
	aB = m.G0
	b = aB - 32
	m.G0 = b
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aD)
	if aC == 0 {
		goto u
	}
	Fn14082(m, l0)
	a = m.M
a:
	o = 0
f:
	m.G0 = b + 32
	return o
u:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
v:
	aE = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	if l1 == d {
		q = 1
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto j
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aH&64 == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < I {
		goto n
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aJ&64 == 0 {
		goto n
	}
	J = 1
	if l1 == d {
		k = J
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if u == 0 {
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= K {
		goto x
	}
	P = 0
y:
	q = P
i:
	if l5 == 0 {
		goto o
	}
	if q == 0 {
		goto o
	}
	aS = Fn14096(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == Z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if 0 <= aS {
		goto h
	}
z:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	bj = Fn14085(m, l0, t, b, t)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	switch bj {
	case 0:
		goto A
	case 1:
		o = j
		goto f
	default:
		goto a
	}
q:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto a
h:
	Fn14098(m, l1, l2, l3, 0)
	a = m.M
	goto z
j:
	aR = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	q = aR
	goto i
n:
	if I&67108864 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= y {
		goto B
	}
	E = 0
r:
	q = E
	goto i
b:
	P = k
	goto y
w:
	x = l1
C:
	if x == 0 {
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if O != d {
		x = O
		goto C
	}
	k = J
	goto b
x:
	v = u + 16
	w = K + -1
E:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	N = base.B2i32(L == d)
	if L == d {
		k = N
		goto b
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto E
	}
	k = N
	goto b
D:
	aK = m.G14
	k = base.B2i32(d == aK)
	goto b
B:
	z = d + 16
	Q = y
F:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if l1 == aL {
		goto G
	}
	R = Q + -1
	if R != 0 {
		z = z + 4
		Q = R
		goto F
	}
	A = 0
H:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if -1 < aN {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aO&64 == 0 {
		goto c
	}
	p = 1
	if l1 == g {
		l = p
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if B == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if S < 1 {
		goto c
	}
	C = B + 16
	T = S
J:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP == g {
		l = p
		goto d
	}
	U = T + -1
	if U == 0 {
		goto c
	}
	C = C + 4
	T = U
	goto J
G:
	E = 1
	goto r
d:
	E = l
	goto r
K:
	l = 0
	goto d
c:
	W = A + 1
	if W != y {
		A = W
		goto H
	}
	goto K
I:
	D = l1
L:
	if D == 0 {
		goto M
	}
	V = *(*int32)(unsafe.Add(a, uint32(D)+128))
	if V != g {
		D = V
		goto L
	}
	l = p
	goto d
M:
	aQ = m.G14
	if g == aQ {
		l = p
		goto d
	}
	goto c
o:
	ac = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[173])))
	if F == aT {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[172])))
	if F != aU {
		goto O
	}
N:
	ad = Fn14090(m, c, l1, l2, l3, l4, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	h = ad
g:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if h == 0 {
		goto P
	}
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bb)
	o = h
	goto f
Q:
	Fn14086(m, l0)
	a = m.M
	goto h
O:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[174])))
	if F == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn14090(m, aX, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		h = ae
		goto g
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[175])))
	a0 = m.Env.PyObject_GetOptionalAttr(m, c, aZ, b)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto Q
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ah)
	o = ah
	goto f
R:
	if l4 == 0 {
		goto S
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a2)+64))
	if ai != 0 {
		goto T
	}
	a3 = m.Env.PyObject_Call(m, f, l4, int32(0))
	a = m.M
	e = a3
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		h = e
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		h = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = e
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	ba = Fn14063(m, f, b|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	e = ba
	goto e
T:
	a4 = m.G1
	a5 = m.Env.Py_EnterRecursiveCall(m, a4+19531)
	a = m.M
	if a5 != 0 {
		e = 0
		goto e
	}
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, f, l4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aj != 0 {
		e = aj
		goto e
	}
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 != 0 {
		e = 0
		goto e
	}
	a7 = m.G1
	a8 = m.G12
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+56327)
	a = m.M
	e = 0
	goto e
U:
	ak = 2
	goto V
P:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == G {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	bc = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bd = Fn14097(m, bc, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = 0
	be = Fn14085(m, l0, n, b+28, ar)
	a = m.M
	if n == ar {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bf)
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch be {
	case 0:
	case 1:
		o = i
		goto f
	default:
		goto a
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[171])))
	au = 0
	Fn14088(m, i, base.B2i32(bh == bi), au)
	a = m.M
	if i == au {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw == 0 {
		aA = i
		goto q
	}
	goto a
A:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[171])))
	ax = 0
	Fn14088(m, j, base.B2i32(bl == bm), ax)
	a = m.M
	if j == ax {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto a
	}
	aA = j
	goto q
}
func Fn14096(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, w, e, x, y, z, A, B, C, D, k, E, g, h, l int32
	var n, F, G, H, I, J, K, L, N, O, f, i, P, o, p, q int32
	var c, r, s, Q, d, j, t, u int32
	_ = O
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	w = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[173])))
	if e != x {
		goto e
	}
	y = Fn14080(m, l0, b+4)
	a = m.M
	c = y
a:
	r = -1
	if c == r {
		goto f
	}
	s = 0
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = Q
	j = s
c:
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	m.G0 = b + 16
	return j
e:
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
	if e == A {
		B = Fn14080(m, l0, b+4)
		a = m.M
		c = B
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[174])))
	if e != D {
		goto h
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = Fn14080(m, E, b+8)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == k {
		c = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < l {
		c = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	if n != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = g
	goto a
h:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[176])))
	if e == G {
		H = Fn14100(m, l0, b)
		a = m.M
		d = H
		j = 0
		goto c
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[177])))
	if e == J {
		K = Fn14101(m, l0, b)
		a = m.M
		d = K
		j = 0
		goto c
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[178])))
	O = m.Env.PyObject_GetOptionalAttr(m, l0, N, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto i
	}
	i = 0
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn14063(m, f, b+8|4, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if o != 0 {
		c = 0
		goto a
	}
	c = -1
	goto a
f:
	s = r
	goto g
}
func Fn14100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G29
	k = Fn14105(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G22
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G29
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G63
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+12048)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G14
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G14
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G14
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G14
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G14
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn14101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G29
	k = Fn14106(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G22
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G29
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G63
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+12048)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G14
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G14
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G14
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G14
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G14
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn14105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, p, q, r, s, t, c, u, e, v, w, x, f, g, d int32
	var y, h, z, i, j, A, B, C, D, E, k, F, l, n int32
	_ = x
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch p {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = q
f:
	d = 0
	switch l2 + -1 {
	case 0:
		i = d
		j = d
		goto a
	case 1:
		h = d
		goto b
	case 2:
		goto g
	default:
	}
	C = m.G1
	D = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+21297)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn14107(m, F, k, 0)
	a = m.M
	if l != 0 {
		n = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
c:
	n = 0
i:
	m.G0 = b + 16
	return n
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+70)))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5709
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+64281, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+124995)
	a = m.M
	goto c
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	g = c
	goto f
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn14090(m, g, A, i, j, 0, 1)
	a = m.M
	k = B
	goto h
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = z
	j = h
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = y
	goto b
}
func Fn14106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, i, Z, aa, ab, ac, ad, l, ae, af, y, z, ag, ah, ai, A int32
	var B, n, aj, C, ak, D, E, al, f, am, an, ao, ap, aq, ar, as int32
	var F, at, G, au, H, av, I, J, aw, K, L, ax, ay, az, N, aA int32
	var j, b, aB, g, aC, d, aD, aE, aF, h, o, p, O, P, q, r int32
	var Q, s, aG, t, R, aH, S, u, T, v, w, U, V, x, W, aI int32
	var c, k, aJ, aK, X, aL, aM, e int32
	_ = ai
	Y = m.G0
	i = Y - 16
	m.G0 = i
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch Z {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = aa
m:
	n = 0
	switch l2 + -1 {
	case 0:
		D = n
		E = n
		goto e
	case 1:
		C = n
		goto f
	case 2:
		goto n
	default:
	}
	aq = m.G1
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+21297)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn14107(m, au, G, 0)
	a = m.M
	if H != 0 {
		e = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+70)) = uint8(I)
	e = I
b:
	m.G0 = i + 16
	return e
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+70)))
	if ae == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = m.G1
	if af != 0 {
		goto q
	}
	z = 73993
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+64281, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+124948)
	a = m.M
	e = 0
	goto b
p:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+70)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = l
	goto m
q:
	z = 4763
	goto r
h:
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	if b == 0 {
		e = j
		goto b
	}
	aB = m.G63
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = m.G29
	if b == g {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b == d {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto i
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aF&64 == 0 {
		goto i
	}
	if g == 0 {
		goto s
	}
	h = 1
	if b == g {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto t
	}
	p = b
u:
	if p == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if O != g {
		p = O
		goto u
	}
	c = h
a:
	k = c
d:
	X = k
w:
	if X == 0 {
		e = j
		goto b
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aL = m.G22
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetNone(m, aM)
	a = m.M
	e = j
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	N = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aA)+70)) = uint8(N)
	j = N
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	J = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aw)+70)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ax = m.G1
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+12010)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn14090(m, B, al, D, E, 0, 1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am != 0 {
		G = f
		goto o
	}
	if f == 0 {
		goto g
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[179])))
	if ao == ap {
		goto x
	}
	j = f
	goto h
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = ak
	E = C
	goto e
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = aj
	goto f
i:
	aJ = m.Env.PyErr_GivenExceptionMatches(m, b, g)
	a = m.M
	if aJ != 0 {
		goto c
	}
	aK = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	X = aK
	goto w
s:
	S = 1
	if b == d {
		c = S
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= T {
		goto z
	}
	k = 0
	goto d
v:
	aG = m.G14
	if g == aG {
		c = h
		goto a
	}
	t = b
A:
	if t == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if R != d {
		t = R
		goto A
	}
	c = h
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= P) {
		k = 0
		goto d
	}
	q = o + 16
	r = P + -1
C:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(Q == g) | base.B2i32(Q == d)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	c = s
	goto a
B:
	aH = m.G14
	k = base.B2i32(d == aH)
	goto d
y:
	x = b
D:
	if x == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if W != d {
		x = W
		goto D
	}
	c = S
	goto a
z:
	v = u + 16
	w = T + -1
F:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = base.B2i32(U == d)
	if U == d {
		c = V
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	c = V
	goto a
E:
	aI = m.G14
	c = base.B2i32(d == aI)
	goto a
}
func Fn14362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, cP, b, c, cQ, cR, aB, cS, cT, cU, cV, n, aC, cW, cX, cY int32
	var aD, aE, cZ, c0, r, aF, aG, aH, ae, c1, aI, aJ, s, c2, aK, aL int32
	var aM, o, c3, aN, aO, t, aP, aQ, aR, K, c4, u, aS, c5, L, af int32
	var aT, aU, aV, aW, F, A, aX, aY, aZ, B, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, ag, c6, N, a8, a9, ah, c7, ba, bb, ai, aj, O, bc, e int32
	var ak, bd, be, c8, al, v, c9, bf, am, bg, an, bh, da, w, f, g int32
	var db, dc, bi, dd, de, df, dg, h, bj, dh, ao, di, bk, dj, dk, bl int32
	var dl, dm, dn, do, bm, P, bn, bo, bp, Q, ap, bq, br, bs, bt, bu int32
	var bv, bw, dp, bx, dq, by, dr, ds, dt, bz, du, aq, ar, as, bA, bB int32
	var bC, dv, dw, bD, dx, dy, dz, dA, x, bE, bF, bG, bH, bI, bJ, bK int32
	var dB, R, bL, bM, bN, bO, bP, at, au, S, bQ, G, dC, dD, y, av int32
	var bR, bS, dE, dF, C, aw, bT, dG, dH, dI, H, I, bU, bV, bW, bX int32
	var bY, bZ, b0, dJ, b1, dK, b2, dL, dM, i, J, p, j, q, dN, dO int32
	var dP, dQ, dR, ax, b3, b4, dS, dT, dU, dV, ay, D, k, l, b5, T int32
	var b6, b7, b8, b9, U, ca, cb, V, cc, cd, ce, W, cf, cg, ch, X int32
	var ci, cj, ck, Y, cl, cm, cn, co, cp, cq, cr, dW, cs, dX, ct, dY int32
	var dZ, d0, cu, d1, d2, d3, d4, z, cv, cw, cx, cy, cz, cA, cB, d5 int32
	var Z, cC, cD, az, aA, cE, cF, cG, d6, d, aa, cH, cI, ab, cJ, cK int32
	var ac, cL, cM, d7, cN, d8, cO int32
	var ad int64
	_, _ = cY, df
	E = 0
	cP = m.G0
	b = cP - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cQ {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	default:
		cO = E
	}
af:
	m.G0 = b + 48
	return cO
d:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cO = d8
	goto af
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn14076(m, l0)
	a = m.M
	goto d
a:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aa == 0 {
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cH {
		goto j
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cI
	if cI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ab == 0 {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ac == 0 {
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cL {
		goto l
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cM
	if cM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
l:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if d7 == 0 {
		goto e
	}
	Fn14333(m, 0)
	a = m.M
	cN = m.G1
	Fn14065(m, cN+39777, d, cN+2827)
	a = m.M
	goto e
f:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < cG {
		goto e
	}
	d6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d6))) = cG + 1
	goto e
D:
	if 1073741823 < aA {
		goto f
	}
	cE = aA + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cE
	if cE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto f
ag:
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if V == 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cc {
		goto m
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cd
	if cd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ce
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if W == ce {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cf {
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cg
	if cg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
n:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ch
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if X == ch {
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ci {
		goto o
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cj
	if cj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = J
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cl
	if Y == cl {
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto p
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	if cn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	if p == 0 {
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < co {
		goto q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cp
	if cp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if q == 0 {
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cq {
		goto r
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cr
	if cr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if j == 0 {
		goto f
	}
	dW = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[180])))
	dX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(dX)+64))
	if ct != 0 {
		goto ah
	}
	dY = m.Env.PyObject_Call(m, j, cs, int32(0))
	a = m.M
	z = dY
E:
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cv {
		goto F
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cw
	if cw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	cx = 161
	if z == 0 {
		d = cx
		goto a
	}
	cy = Fn14343(m, l0, z, b+44)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cz {
		goto G
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cA
	if cA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	if cy == 1 {
		goto ai
	}
	if cy != 0 {
		d = cx
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(cB)))
	az = cB
	aA = d5
	goto D
b:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	T = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = D
	if T == 0 {
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	if k == 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	U = 161
	if l == 0 {
		d = U
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		d = U
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		d = U
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = U
	goto a
u:
	dN = m.G31
	if i == dN {
		goto H
	}
	dO = m.G30
	if i == dO {
		goto H
	}
	dP = m.G5
	if i != dP {
		goto aj
	}
H:
	dQ = m.G31
	ax = base.B2i32(i == dQ)
ak:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto I
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if ax < 0 {
		D = J
		k = p
		l = q
		goto b
	}
	if ax != 0 {
		goto ag
	}
	dS = m.Env.PyThreadState_Get(m)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn14093(m, dS, dT, dU, dV)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	D = J
	k = p
	l = q
	goto b
c:
	Fn14020(m, C)
	a = m.M
	aw = 0
	Fn14020(m, aw)
	a = m.M
	Fn14020(m, aw)
	a = m.M
	bT = m.G1
	Fn14065(m, bT+39692, 162, bT+2827)
	a = m.M
	Fn14334(m, l1, b+36, b+40, b+32)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dI
	H = m.Env.PyTuple_FromArray(m, b+20, int32(3))
	a = m.M
	if H == aw {
		D = w
		k = f
		l = g
		goto b
	}
	I = Fn14102(m, e, H, 0)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto J
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	bW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bW {
		goto K
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bX
	if bX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	if I == 0 {
		D = w
		k = f
		l = g
		goto b
	}
	bY = Fn14343(m, l0, I, b+44)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bZ {
		goto L
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b0
	if b0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	if bY == 1 {
		goto al
	}
	if bY != 0 {
		D = w
		k = f
		l = g
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1
	i = dJ
	J = w
	p = f
	j = b1
	q = g
	goto u
am:
	dE = m.G4
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	m.Env.PyErr_SetObject(m, dF, aJ)
	a = m.M
	d = ae
	goto a
g:
	av = 161
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bR {
		d = av
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bS
	if bS != 0 {
		d = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = av
	goto a
an:
	dC = m.G4
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetObject(m, dD, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	y = o
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	goto e
M:
	if 1073741823 < au {
		G = S
		goto h
	}
	bQ = au + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bQ
	if bQ != 0 {
		G = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	G = S
	goto h
ae:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		goto ao
	}
	d = 161
	goto a
v:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto N
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	bG = 161
	if x == 0 {
		d = bG
		goto a
	}
	bH = Fn14343(m, l0, x, b+44)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	if bH == 1 {
		goto ap
	}
	if bH != 0 {
		d = bG
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(bK)))
	at = bK
	au = dB
	S = P
	goto M
aq:
	dv = m.G1
	dw = m.Env.Py_EnterRecursiveCall(m, dv+19531)
	a = m.M
	if dw != 0 {
		goto P
	}
	bD = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, e, bx, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bD != 0 {
		x = bD
		goto v
	}
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto P
	}
	dy = m.G1
	dz = m.G12
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+56327)
	a = m.M
P:
	x = 0
	goto v
ad:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	if l2 != 0 {
		goto ar
	}
	d = 161
	goto a
ac:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = ad
	bz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	du = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ad
	aq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = ad
	as = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = du
	if l2 == 0 {
		D = aq
		k = ar
		l = as
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bA {
		i = l2
		J = aq
		p = ar
		j = bz
		q = as
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bA + 1
	i = l2
	J = aq
	p = ar
	j = bz
	q = as
	goto u
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bd {
		goto Q
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = be
	if be != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Q:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	al = c8
as:
	v = *(*int32)(unsafe.Add(a, uint32(al)))
	if v == 0 {
		goto at
	}
	c9 = m.G5
	if v != c9 {
		goto au
	}
at:
	bf = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if bf != 0 {
		al = bf
		goto as
	}
	am = 0
	w = am
	f = am
	g = am
av:
	db = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+8))
	if dc != 0 {
		goto aw
	}
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi + 93366
	dd = m.G15
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, bi+77819, b+16)
	a = m.M
	C = 0
	goto c
R:
	if 1073741823 < aj {
		e = O
		goto i
	}
	bc = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bc
	if bc != 0 {
		e = O
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	e = O
	goto i
ab:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c7
	if l2 == 0 {
		y = ah
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	ba = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ba {
		e = ah
		goto i
	}
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bb
	ai = l2
	aj = bb
	O = ah
	goto R
aa:
	cR = m.G5
	if l2 == cR {
		goto ax
	}
	aB = 160
	if l2 == 0 {
		d = aB
		goto a
	}
	cS = m.G1
	cT = m.G10
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	m.Env.PyErr_SetString(m, cU, cS+79133)
	a = m.M
	d = aB
	goto a
ax:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	if n == 0 {
		aC = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = aC + 67342
		cW = m.G15
		cX = *(*int32)(unsafe.Add(a, uint32(cW)))
		cY = m.Env.PyErr_Format(m, cX, aC+77819, b)
		a = m.M
		d = 161
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aD + 1
ay:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	r = m.Env.PyObject_VectorcallMethod(m, c0, b+20, int32(-2147483647), aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto S
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	ae = 161
	if r == aH {
		d = ae
		goto a
	}
	c1 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[182])))
	s = m.Env.X_PyType_Lookup(m, aI, aJ)
	a = m.M
	if s == 0 {
		goto am
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(c2)+136))
	if aK != 0 {
		goto az
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		o = s
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aL + 1
	o = s
T:
	c3 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[183])))
	t = m.Env.X_PyType_Lookup(m, aN, aO)
	a = m.M
	if t == 0 {
		goto an
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+136))
	if aQ != 0 {
		goto aA
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aR + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	u = t
	aS = aP
aC:
	c5 = m.G43
	if aS == c5 {
		goto aD
	}
	F = u
	A = 0
	aX = b + 24
	aY = -2147483648
aE:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	B = Fn14063(m, F, aX, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	if A == aZ {
		goto w
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		goto U
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	if a3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	if B == a4 {
		y = o
		goto g
	}
	a5 = Fn14343(m, l0, B, b+44)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto V
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if a5 == 1 {
		goto aF
	}
	if a5 != 0 {
		y = o
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = ag
	aj = c6
	O = o
	goto R
az:
	aM = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, s, r, aI)
	a = m.M
	if aM == 0 {
		d = ae
		goto a
	}
	o = aM
	goto T
aA:
	K = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, t, r, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	if K == 0 {
		y = o
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	u = K
	aS = c4
	goto aC
aD:
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	af = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aT + 1
aG:
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aU + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto W
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	F = L
	A = af
	aX = b + 20
	aY = 1
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto x
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a9
	if a9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto d
au:
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bg + 1
aI:
	an = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bh {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bh + 1
aJ:
	da = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	f = an
	g = da
	goto av
aw:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = m.Env.PyDict_Copy(m, dg)
	a = m.M
	if h == 0 {
		C = 0
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	di = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(di)+64))
	if bk == 0 {
		goto aK
	}
	dj = m.G1
	dk = m.Env.Py_EnterRecursiveCall(m, dj+19531)
	a = m.M
	if dk != 0 {
		C = h
		goto c
	}
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, ao, bj, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bl != 0 {
		P = bl
		goto X
	}
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl != 0 {
		C = h
		goto c
	}
	dm = m.G1
	dn = m.G12
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	m.Env.PyErr_SetString(m, do, dm+56327)
	a = m.M
	C = h
	goto c
X:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto Y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = w
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	if Q == ap {
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto z
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if g == 0 {
		goto A
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto A
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bw
	if e == bw {
		G = P
		goto h
	}
	dp = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[180])))
	dq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dq)+64))
	if by != 0 {
		goto aq
	}
	dr = m.Env.PyObject_Call(m, e, bx, int32(0))
	a = m.M
	x = dr
	goto v
aK:
	bm = m.Env.PyObject_Call(m, ao, bj, h)
	a = m.M
	if bm == 0 {
		C = h
		goto c
	}
	P = bm
	goto X
ar:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bB {
		goto f
	}
	bC = bB + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bC
	az = l2
	aA = bC
	goto D
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		goto B
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bM
	if bM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto d
ao:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bO {
		G = bN
		goto h
	}
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bP
	at = l2
	au = bP
	S = bN
	goto M
al:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dK
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b2
	dL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dL
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	dM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dM
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto d
aj:
	dR = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	ax = dR
	goto ak
ah:
	dZ = m.G1
	d0 = m.Env.Py_EnterRecursiveCall(m, dZ+19531)
	a = m.M
	if d0 != 0 {
		goto Z
	}
	cu = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, j, cs, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cu != 0 {
		z = cu
		goto E
	}
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 != 0 {
		goto Z
	}
	d2 = m.G1
	d3 = m.G12
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	m.Env.PyErr_SetString(m, d4, d2+56327)
	a = m.M
Z:
	z = 0
	goto E
ai:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cC {
		goto C
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cD
	if cD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto d
}
