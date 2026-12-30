//go:build !arm64 && !amd64

package p74

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p73"
	"unsafe"
)

func Fn771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 23534
	cr = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	aD = B + 6331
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
	aF = B + 30434
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, B+123345, b)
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
	Fn388(m, aI+23515, 3667, aI+2422)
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
	Fn388(m, b6+23515, al, b6+2422)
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
	cg = Fn524(m, l3, l1+l2<<2, b+56, Q, b+72, l2, N, cf+23534, Q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 23534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 123923
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, E+123345, b+32)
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
	aD = B + 7301
	goto X
Y:
	aE = 1
	goto Z
aa:
	aF = B + 123923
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
	Fn388(m, b3+23515, A, b3+2422)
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
	Fn388(m, bZ+23515, v, bZ+2422)
	a = m.M
	b0 = w
	goto B
z:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[7])))
	a7 = Fn546(m, d, cX, -1)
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
	a5 = Fn423(m, cS)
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
	u = Fn382(m, dh)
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
	br = Fn399(m, C, bp, bq)
	a = m.M
	Fn368(m, ab)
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
	Fn388(m, bE+23515, 3698, bE+2422)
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
func Fn1648(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn1650(m, l0)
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
	ag = Fn1665(m, e)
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
	aj = Fn1653(m, l0, G, l1, H)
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
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[23])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 11987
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
	ac = 11981
	goto r
s:
	ad = 12019
	goto t
}
func Fn1659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn1650(m, l0)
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
	aS = Fn1665(m, c)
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
	bj = Fn1653(m, l0, t, b, t)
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
	Fn1667(m, l1, l2, l3)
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
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[24])))
	if F == aT {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[23])))
	if F != aU {
		goto O
	}
N:
	ad = Fn1659(m, c, l1, l2, l3, l4, l5)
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
	Fn1654(m, l0)
	a = m.M
	goto h
O:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[25])))
	if F == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn1659(m, aX, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		h = ae
		goto g
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[26])))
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
	ba = Fn1631(m, f, b|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	e = ba
	goto e
T:
	a4 = m.G1
	a5 = m.Env.Py_EnterRecursiveCall(m, a4+19374)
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
	m.Env.PyErr_SetString(m, a9, a7+55649)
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
	bd = Fn1666(m, bc, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = 0
	be = Fn1653(m, l0, n, b+28, ar)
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
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[22])))
	au = 0
	Fn1657(m, i, base.B2i32(bh == bi), au)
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
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[22])))
	ax = 0
	Fn1657(m, j, base.B2i32(bl == bm), ax)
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
func Fn1665(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	if e != x {
		goto e
	}
	y = Fn1648(m, l0, b+4)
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
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[23])))
	if e == A {
		B = Fn1648(m, l0, b+4)
		a = m.M
		c = B
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[25])))
	if e != D {
		goto h
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = Fn1648(m, E, b+8)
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
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[27])))
	if e == G {
		H = Fn1669(m, l0, b)
		a = m.M
		d = H
		j = 0
		goto c
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[28])))
	if e == J {
		K = Fn1670(m, l0, b)
		a = m.M
		d = K
		j = 0
		goto c
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[29])))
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
	o = Fn1631(m, f, b+8|4, -2147483648)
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
func Fn1669(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn1674(m, l0, ap, 1)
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
	m.Env.PyErr_SetString(m, aR, aP+12019)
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
func Fn1670(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn1675(m, l0, ap, 1)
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
	m.Env.PyErr_SetString(m, aR, aP+12019)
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
func Fn1674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, E, C+20999)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn1676(m, F, k, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5680
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+63528, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+123517)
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
	B = Fn1659(m, g, A, i, j, 0, 1)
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
func Fn1675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, as, aq+20999)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn1676(m, au, G, 0)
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
	z = 73128
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+63528, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+123470)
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
	z = 4734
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
	m.Env.PyErr_SetString(m, az, ax+11981)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn1659(m, B, al, D, E, 0, 1)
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
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[30])))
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
func Fn2390(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2392(m, l0)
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
	ag = Fn2406(m, e)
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
	aj = Fn2395(m, l0, G, l1, H)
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
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[32])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 11987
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
	ac = 11981
	goto r
s:
	ad = 12019
	goto t
}
func Fn2400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn2392(m, l0)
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
	aS = Fn2406(m, c)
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
	bj = Fn2395(m, l0, t, b, t)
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
	Fn2408(m, l1, l2, l3, 0)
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
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[33])))
	if F == aT {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[32])))
	if F != aU {
		goto O
	}
N:
	ad = Fn2400(m, c, l1, l2, l3, l4, l5)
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
	Fn2396(m, l0)
	a = m.M
	goto h
O:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[34])))
	if F == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn2400(m, aX, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		h = ae
		goto g
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[35])))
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
	ba = Fn2369(m, f, b|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	e = ba
	goto e
T:
	a4 = m.G1
	a5 = m.Env.Py_EnterRecursiveCall(m, a4+19374)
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
	m.Env.PyErr_SetString(m, a9, a7+55649)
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
	bd = Fn2407(m, bc, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = 0
	be = Fn2395(m, l0, n, b+28, ar)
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
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[31])))
	au = 0
	Fn2398(m, i, base.B2i32(bh == bi), au)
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
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[31])))
	ax = 0
	Fn2398(m, j, base.B2i32(bl == bm), ax)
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
func Fn2406(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[33])))
	if e != x {
		goto e
	}
	y = Fn2390(m, l0, b+4)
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
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[32])))
	if e == A {
		B = Fn2390(m, l0, b+4)
		a = m.M
		c = B
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[34])))
	if e != D {
		goto h
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = Fn2390(m, E, b+8)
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
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[36])))
	if e == G {
		H = Fn2410(m, l0, b)
		a = m.M
		d = H
		j = 0
		goto c
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[37])))
	if e == J {
		K = Fn2411(m, l0, b)
		a = m.M
		d = K
		j = 0
		goto c
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[38])))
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
	o = Fn2369(m, f, b+8|4, -2147483648)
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
func Fn2410(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn2414(m, l0, ap, 1)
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
	m.Env.PyErr_SetString(m, aR, aP+12019)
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
func Fn2411(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn2415(m, l0, ap, 1)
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
	m.Env.PyErr_SetString(m, aR, aP+12019)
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
func Fn2414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, E, C+20999)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn2416(m, F, k, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5680
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+63528, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+123517)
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
	B = Fn2400(m, g, A, i, j, 0, 1)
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
func Fn2415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, as, aq+20999)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn2416(m, au, G, 0)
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
	z = 73128
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+63528, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+123470)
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
	z = 4734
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
	m.Env.PyErr_SetString(m, az, ax+11981)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn2400(m, B, al, D, E, 0, 1)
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
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[39])))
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
func Fn2984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, bT, b, c, bU, bV, al, bW, bX, bY, bZ, R, am, b0, b1, F int32
	var an, b2, S, b3, v, ao, ap, b4, b5, b6, aq, f, b7, ar, b8, as int32
	var b9, ca, d, G, at, au, av, cb, aw, T, cc, ax, cd, ce, g, ay int32
	var cf, az, cg, aA, ch, ci, h, aB, aC, cj, aD, U, ck, aE, cl, cm int32
	var j, aF, cn, co, V, W, aG, aH, aI, aJ, q, k, aK, aL, cp, cq int32
	var l, aM, w, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var cr, X, H, a0, a1, Y, Z, aa, a2, a3, i, e, I, J, cs, a4 int32
	var ab, ct, a5, cu, cv, n, cw, cx, ac, ad, a6, a7, a8, a9, ba, r int32
	var bb, o, cy, p, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var x, bo, bp, bq, br, bs, ae, af, ag, ah, s, t, bt, bu, bv, bw int32
	var bx, by, K, bz, bA, ai, aj, bB, bC, bD, bE, L, N, O, P, Q int32
	var y, z, A, B, C, D, E, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, u, cz, bR, cA, bS int32
	ak = 0
	bT = m.G0
	b = bT - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bU {
	case 0:
		goto I
	case 1:
		goto J
	default:
		bS = ak
	}
K:
	m.G0 = b + 32
	return bS
q:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bS = cA
	goto K
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto q
b:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cz == 0 {
		goto a
	}
	Fn2880(m, 0)
	a = m.M
	bR = m.G1
	Fn2373(m, bR+37689, u, bR+2299)
	a = m.M
	goto a
r:
	if B == 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
d:
	if y == 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bH {
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bI
	if bI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	if E == 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto f
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	if z == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	if C == 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	if bO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	if D == 0 {
		u = A
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		u = A
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ
	if bQ != 0 {
		u = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = A
	goto b
c:
	y = 0
	z = L
	A = N
	B = F
	C = O
	D = P
	E = Q
	goto r
s:
	L = bB
	N = bC
	O = bD
	P = bE
	Q = 0
	goto c
i:
	aj = 0
	bB = aj
	bC = ai
	bD = aj
	bE = aj
	goto s
t:
	ai = 598
	goto i
L:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bd
	if K == 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto a
j:
	if t == 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bt {
		goto k
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bu
	if bu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	bv = 0
	if s == bv {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	by = 0
	y = ae
	z = by
	A = af
	B = ag
	C = ah
	D = bv
	E = by
	goto r
m:
	cs = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[45])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a5 == 0 {
		goto M
	}
	cu = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, ab, a4)
	a = m.M
	n = cu
N:
	if n != 0 {
		goto O
	}
	ae = i
	af = 601
	ag = e
	ah = 0
	s = I
	t = J
	goto j
J:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a2
	if l2 != 0 {
		goto P
	}
	ae = 0
	af = 598
	ag = aa
	ah = a2
	s = Y
	t = Z
	goto j
I:
	bV = m.G5
	if l2 == bV {
		goto Q
	}
	al = 596
	if l2 == 0 {
		u = al
		goto b
	}
	bW = m.G1
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.Env.PyErr_SetString(m, bY, bW+78268)
	a = m.M
	u = al
	goto b
Q:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		F = R
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	F = b1
R:
	an = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[40])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[41])))
	b3 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b2, S, b3)
	a = m.M
	if v == 0 {
		goto S
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		f = v
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ao + 1
	f = v
u:
	b7 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[42])))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if as == 0 {
		goto T
	}
	b9 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, f, ar)
	a = m.M
	d = b9
U:
	G = 598
	if d != 0 {
		goto V
	}
	at = 0
	bB = f
	bC = G
	bD = at
	bE = at
	goto s
S:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto W
	}
	b4 = m.G11
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, ap, b5)
	a = m.M
	if b6 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aq = Fn2376(m, S)
	a = m.M
	if aq == 0 {
		goto t
	}
	f = aq
	goto u
T:
	ca = m.Env.PyObject_GetAttr(m, f, ar)
	a = m.M
	d = ca
	goto U
V:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	cb = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[43])))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if ax == 0 {
		goto X
	}
	cd = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, T, aw)
	a = m.M
	g = cd
Y:
	ay = 0
	if g != 0 {
		goto Z
	}
	aF = 0
aa:
	L = 0
	N = 599
	O = d
	P = aF
	Q = ay
	goto c
X:
	ce = m.Env.PyObject_GetAttr(m, T, aw)
	a = m.M
	g = ce
	goto Y
ab:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G43
	if cn == co {
		goto ac
	}
	q = d
	k = 0
	aK = b | 4
	aL = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	cp = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	cq = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[46])))
	if l == 0 {
		L = j
		N = G
		O = q
		P = h
		Q = k
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aM + 1
ae:
	w = m.Env.PyObject_Vectorcall(m, q, aK, aL, l)
	a = m.M
	if k == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	if w == 0 {
		ai = G
		goto i
	}
	aX = Fn2879(m, l0, w, b+28)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if aX == 1 {
		goto af
	}
	if aX != 0 {
		ai = G
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	i = cr
	e = F
	I = X
	J = X
	goto m
Z:
	cf = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[44])))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aA == 0 {
		goto ag
	}
	ch = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, g, az)
	a = m.M
	h = ch
ah:
	if h != 0 {
		goto ai
	}
	L = g
	N = 599
	O = d
	P = 0
	Q = ay
	goto c
ag:
	ci = m.Env.PyObject_GetAttr(m, g, az)
	a = m.M
	h = ci
	goto ah
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto B
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cj = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[45])))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aE == 0 {
		goto aj
	}
	cl = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, U, aD)
	a = m.M
	j = cl
ak:
	if j != 0 {
		goto ab
	}
	aF = h
	goto aa
aj:
	cm = m.Env.PyObject_GetAttr(m, U, aD)
	a = m.M
	j = cm
	goto ak
ac:
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aG + 1
al:
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
am:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	q = V
	k = W
	aK = b
	aL = 2
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto q
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a3 {
		i = l2
		e = aa
		I = Y
		J = Z
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a3 + 1
	i = l2
	e = aa
	I = Y
	J = Z
	goto m
M:
	cv = m.Env.PyObject_GetAttr(m, ab, a4)
	a = m.M
	n = cv
	goto N
O:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = m.G43
	if cw == cx {
		goto an
	}
	ba = b + 4
	r = e
	bb = -2147483647
	o = I
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	cy = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[47])))
	if p == 0 {
		bo = i
		bp = r
		bq = n
		br = o
		bs = J
		goto ap
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bc + 1
aq:
	bd = m.Env.PyObject_Vectorcall(m, r, ba, bb, p)
	a = m.M
	if o == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto E
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	if bd != 0 {
		goto L
	}
	x = 0
	bo = x
	bp = x
	bq = x
	br = x
	bs = x
ap:
	ae = bo
	af = 597
	ag = bp
	ah = bq
	s = br
	t = bs
	goto j
an:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a6 + 1
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a7 + 1
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	ba = b
	r = ac
	bb = 2
	o = ad
	goto ao
}
func Fn6532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6332(m, l0)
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
	Fn6495(m)
	a = m.M
	Fn6319(m, cJ+55238, h, cJ+2770)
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
	Fn6319(m, b6+55194, ac, b6+2770)
	a = m.M
	Fn6478(m, l1, b+72, b+68, b+64)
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
	Fn6349(m, d8, d9, ea, eb)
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
	dR = m.Env.PyErr_Format(m, dQ, dO+76954, b)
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
	bV = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[48])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bS + 75139
	dy = m.G15
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, bS+76954, b+16)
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
	Fn6342(m, l0+16)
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
	r = Fn6312(m, L, aQ, aP)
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
	aY = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[49])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[50])))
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
	ar = Fn6312(m, N, bc, bd)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[51])))
	da = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[52])))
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
	dc = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[53])))
	dd = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[54])))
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
	df = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[55])))
	dg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[56])))
	dh = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[57])))
	di = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[58])))
	Y = Fn6313(m, O+764096, br, df, d, dg, dh, di)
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
	aa = dj + 50796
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
	m.Env.PyErr_SetString(m, cT, cR+78268)
	a = m.M
	h = aD
	goto a
aA:
	aE = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[57])))
	an = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[59])))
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
	ao = Fn6322(m, an)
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
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[60])))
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
		aa = do + 66589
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
		aa = dq + 92251
		ab = av
		goto f
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if dt == 0 {
		aa = ds + 26371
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
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[61])))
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
	bH = Fn6494(m, l0, G, b+76)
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
	dF = m.Env.Py_EnterRecursiveCall(m, dE+19374)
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
	m.Env.PyErr_SetString(m, dJ, dH+55649)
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
	dY = m.Env.Py_EnterRecursiveCall(m, dX+19374)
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
	m.Env.PyErr_SetString(m, d2, d0+55649)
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
func Fn6849(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn6851(m, l0)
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
	ag = Fn6866(m, e)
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
	aj = Fn6854(m, l0, G, l1, H)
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
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[62])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[63])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 11987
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
	ac = 11981
	goto r
s:
	ad = 12019
	goto t
}
func Fn6860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn6851(m, l0)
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
	aS = Fn6866(m, c)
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
	bj = Fn6854(m, l0, t, b, t)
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
	Fn6868(m, l1, l2, l3, 0)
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
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[64])))
	if F == aT {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[63])))
	if F != aU {
		goto O
	}
N:
	ad = Fn6860(m, c, l1, l2, l3, l4, l5)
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
	Fn6855(m, l0)
	a = m.M
	goto h
O:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[65])))
	if F == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn6860(m, aX, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		h = ae
		goto g
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[66])))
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
	ba = Fn6824(m, f, b|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	e = ba
	goto e
T:
	a4 = m.G1
	a5 = m.Env.Py_EnterRecursiveCall(m, a4+19374)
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
	m.Env.PyErr_SetString(m, a9, a7+55649)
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
	bd = Fn6867(m, bc, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = 0
	be = Fn6854(m, l0, n, b+28, ar)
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
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[62])))
	au = 0
	Fn6858(m, i, base.B2i32(bh == bi), au)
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
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[62])))
	ax = 0
	Fn6858(m, j, base.B2i32(bl == bm), ax)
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
func Fn6866(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	if e != x {
		goto e
	}
	y = Fn6849(m, l0, b+4)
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
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[63])))
	if e == A {
		B = Fn6849(m, l0, b+4)
		a = m.M
		c = B
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[65])))
	if e != D {
		goto h
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = Fn6849(m, E, b+8)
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
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[67])))
	if e == G {
		H = Fn6870(m, l0, b)
		a = m.M
		d = H
		j = 0
		goto c
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[68])))
	if e == J {
		K = Fn6871(m, l0, b)
		a = m.M
		d = K
		j = 0
		goto c
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[69])))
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
	o = Fn6824(m, f, b+8|4, -2147483648)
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
func Fn6870(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn6875(m, l0, ap, 1)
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
	m.Env.PyErr_SetString(m, aR, aP+12019)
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
func Fn6871(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn6876(m, l0, ap, 1)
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
	m.Env.PyErr_SetString(m, aR, aP+12019)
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
func Fn6875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, E, C+20999)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn6877(m, F, k, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5680
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+63528, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+123517)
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
	B = Fn6860(m, g, A, i, j, 0, 1)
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
func Fn6876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, as, aq+20999)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn6877(m, au, G, 0)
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
	z = 73128
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+63528, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+123470)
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
	z = 4734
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
	m.Env.PyErr_SetString(m, az, ax+11981)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn6860(m, B, al, D, E, 0, 1)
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
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[70])))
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
func Fn8607(m *base.Module) int32 {
	a := m.M
	var aC, b, L, c, F, aD, aE, aF, aG, N, d, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, O, aT, aU, aV, P, k, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, Q, B, a5, a6, a7, a8, a9, R, r, ba int32
	var bb, bc, bd, be, bf, bg, S, x, bh, bi, bj, bk, bl, bm, T, s int32
	var bn, bo, bp, bq, br, bs, bt, U, o, bu, bv, bw, bx, by, bz, bA int32
	var bB, V, p, bC, bD, bE, bF, bG, bH, bI, bJ, W, g, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, X, G, bX, bY, bZ, b0 int32
	var Y, l, b1, b2, b3, b4, b5, b6, b7, b8, b9, Z, h, ca, cb, cc int32
	var cd, ce, cf, cg, ch, aa, ci, cj, ck, ab, t, cl, cm, cn, co, cp int32
	var cq, cr, ac, C, cs, ad, ct, cu, cv, ae, u, cw, cx, cy, cz, cA int32
	var cB, cC, af, v, cD, cE, cF, cG, cH, cI, cJ, ag, n, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, ah, y, cT, cU, cV, cW, cX, cY, ai, f int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, aj, i int32
	var dd, de, df, dg, ak, al, am, dh, di, dj, an, w, dk, dl, dm, dn int32
	var do, dp, dq, ao, q, dr, ds, dt, du, dv, dw, dx, dy, ap, j, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, aq, z, dJ, dK, dL, dM, dN int32
	var dO, ar, A, dP, dQ, dR, dS, dT, dU, as, H, dV, dW, dX, dY, at int32
	var D, dZ, d0, d1, d2, d3, au, E, d4, d5, d6, d7, d8, av, e, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, aw, ax int32
	var ay, J, az, K, aA, aB, I int32
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD int64
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int64
	aC = m.G0
	b = aC - 304
	m.G0 = b
	L = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		I = L
		goto b
	}
	F = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aD
	eo = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eo
	aE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[73])))
	aF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[74])))
	aG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[75])))
	N = Fn8629(m, b+232, b+240, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[76]))) = N
	if N == 0 {
		goto a
	}
	d = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aL
	ep = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = ep
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aS
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = O
	eq = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eq
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	P = Fn8629(m, b+224, b+240, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93]))) = P
	if P == 0 {
		goto a
	}
	k = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = a1
	er = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = er
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	Q = Fn8629(m, b+216, b+240, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102]))) = Q
	if Q == 0 {
		goto a
	}
	B = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a6
	es = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = es
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[73])))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[105])))
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[106])))
	R = Fn8629(m, b+208, b+240, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[107]))) = R
	if R == 0 {
		goto a
	}
	r = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bd
	et = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = et
	be = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[73])))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[110])))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	S = Fn8629(m, b+200, b+240, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[111]))) = S
	if S == 0 {
		goto a
	}
	x = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bj
	eu = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eu
	bk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[73])))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[115])))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[106])))
	T = Fn8629(m, b+192, b+240, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[116]))) = T
	if T == 0 {
		goto a
	}
	s = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bq
	ev = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ev
	br = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[73])))
	bs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[122])))
	bt = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[123])))
	U = Fn8629(m, b+184, b+240, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[124]))) = U
	if U == 0 {
		goto a
	}
	o = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = by
	ew = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ew
	bz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[128])))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	V = Fn8629(m, b+176, b+240, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130]))) = V
	if V == 0 {
		goto a
	}
	p = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bG
	ex = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ex
	bH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[135])))
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
	W = Fn8629(m, b+168, b+240, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[137]))) = W
	if W == 0 {
		goto a
	}
	g = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bT
	ey = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ey
	bU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	X = Fn8629(m, b+160, b+240, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[151]))) = X
	if X == 0 {
		goto a
	}
	G = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bX
	ez = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ez
	bY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[73])))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[154])))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[155])))
	Y = Fn8629(m, b+152, b+240, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[156]))) = Y
	if Y == 0 {
		goto a
	}
	l = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b6
	eA = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eA
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163])))
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	Z = Fn8629(m, b+144, b+240, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[165]))) = Z
	if Z == 0 {
		goto a
	}
	h = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ch
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aa
	eB = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eB
	ci = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	ab = Fn8629(m, b+136, b+240, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176]))) = ab
	if ab == 0 {
		goto a
	}
	t = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = co
	eC = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eC
	cp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[73])))
	cq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[180])))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[181])))
	ac = Fn8629(m, b+128, b+240, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[182]))) = ac
	if ac == 0 {
		goto a
	}
	C = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cs
	ad = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ad
	eD = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eD
	ct = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[73])))
	cu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[184])))
	cv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[185])))
	ae = Fn8629(m, b+120, b+240, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[186]))) = ae
	if ae == 0 {
		goto a
	}
	u = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cz
	eE = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eE
	cA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[73])))
	cB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[189])))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[190])))
	af = Fn8629(m, b+112, b+240, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[191]))) = af
	if af == 0 {
		goto a
	}
	v = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cG
	eF = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eF
	cH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[73])))
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[196])))
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[197])))
	ag = Fn8629(m, b+104, b+240, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[198]))) = ag
	if ag == 0 {
		goto a
	}
	n = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cP
	eG = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eG
	cQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73])))
	cR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[204])))
	cS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[205])))
	ah = Fn8629(m, b+96, b+240, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[206]))) = ah
	if ah == 0 {
		goto a
	}
	y = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cV
	eH = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eH
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[73])))
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[210])))
	cY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[211])))
	ai = Fn8629(m, b+88, b+240, cW, cX, cY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[212]))) = ai
	if ai == 0 {
		goto a
	}
	f = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c9
	eI = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eI
	da = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	db = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	dc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219])))
	aj = Fn8629(m, b+80, b+240, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[220]))) = aj
	if aj == 0 {
		goto a
	}
	i = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dg
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = am
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[223])))
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[224])))
	eJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eJ
	an = Fn8629(m, b+72, b+240, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[226]))) = an
	if an == 0 {
		goto a
	}
	w = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dn
	eK = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eK
	do = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[73])))
	dp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[231])))
	dq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[232])))
	ao = Fn8629(m, b+64, b+240, do, dp, dq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[233]))) = ao
	if ao == 0 {
		goto a
	}
	q = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dv
	eL = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eL
	dw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[73])))
	dx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[235])))
	dy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[236])))
	ap = Fn8629(m, b+56, b+240, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[237]))) = ap
	if ap == 0 {
		goto a
	}
	j = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	dH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[235])))
	dI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[240])))
	eM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eM
	aq = Fn8629(m, b+48, b+240, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[242]))) = aq
	if aq == 0 {
		goto a
	}
	z = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dL
	eN = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eN
	dM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[73])))
	dN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[245])))
	dO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[246])))
	ar = Fn8629(m, b+40, b+240, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[247]))) = ar
	if ar == 0 {
		goto a
	}
	A = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dR
	eO = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eO
	dS = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[73])))
	dT = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[245])))
	dU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[250])))
	as = Fn8629(m, b+32, b+240, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[251]))) = as
	if as == 0 {
		goto a
	}
	H = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dV
	eP = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eP
	dW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[73])))
	dX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[253])))
	dY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[254])))
	at = Fn8629(m, b+24, b+240, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[255]))) = at
	if at == 0 {
		goto a
	}
	D = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d0
	eQ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eQ
	d1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[73])))
	d2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[257])))
	d3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[258])))
	au = Fn8629(m, b+16, b+240, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[259]))) = au
	if au == 0 {
		goto a
	}
	E = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d5
	eR = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eR
	d6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[73])))
	d7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[263])))
	d8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[264])))
	av = Fn8629(m, b+8, b+240, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[265]))) = av
	if av == 0 {
		goto a
	}
	e = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ek
	eS = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b))) = eS
	el = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	em = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[273])))
	en = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[274])))
	aw = Fn8629(m, b, b+240, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[275]))) = aw
	if aw == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		I = 0
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	J = 0
	if ay == J {
		aB = J
		goto c
	}
	I = J
b:
	m.G0 = b + 304
	return I
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = aB
	goto b
a:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		I = L
		goto b
	}
	K = -1
	aA = az + K
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		I = K
		goto b
	}
	aB = K
	goto c
}
func Fn9454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8975(m, l0)
	a = m.M
	goto j
a:
	es = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if es == 0 {
		goto b
	}
	cs = m.G1
	Fn9279(m)
	a = m.M
	Fn8947(m, cs+54834, b, cs+967)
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
	eb = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[279])))
	aB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[280])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[281])))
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
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ep
	cc = 0
	R = Fn8957(m, F, ca, cb, cc)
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
	bR = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[277])))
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
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cM
	H = 1770
	cN = m.G25
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	r = Fn8957(m, cO, c+4, -2147483647, Y)
	a = m.M
	if r == Y {
		b = H
		goto a
	}
	Z = 0
	Fn8996(m, r, Z, Z, Z)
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
	m.Env.PyErr_SetString(m, cz, cx+78268)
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
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cE
	G = 1768
	cF = m.G25
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	p = Fn8957(m, cG, c+4, -2147483647, W)
	a = m.M
	if p == W {
		b = G
		goto a
	}
	X = 0
	Fn8996(m, p, X, X, X)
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
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cU
	I = 1772
	cV = m.G25
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	t = Fn8957(m, cW, c+4, -2147483647, aa)
	a = m.M
	if t == aa {
		b = I
		goto a
	}
	ab = 0
	Fn8996(m, t, ab, ab, ab)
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
	aU = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[276])))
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
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c3
	J = 1774
	c4 = m.G25
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	v = Fn8957(m, c5, c+4, -2147483647, ad)
	a = m.M
	if v == ad {
		b = J
		goto a
	}
	ae = 0
	Fn8996(m, v, ae, ae, ae)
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
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = db
	K = 1776
	dc = m.G25
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	x = Fn8957(m, dd, c+4, -2147483647, af)
	a = m.M
	if x == af {
		b = K
		goto a
	}
	ag = 0
	Fn8996(m, x, ag, ag, ag)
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
	aW = Fn9258(m, c1)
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
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dh
	L = 1778
	di = m.G25
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	y = Fn8957(m, dj, c+4, -2147483647, ah)
	a = m.M
	if y == ah {
		b = L
		goto a
	}
	ai = 0
	Fn8996(m, y, ai, ai, ai)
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
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dn
	N = 1780
	do = m.G25
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	z = Fn8957(m, dp, c+4, -2147483647, aj)
	a = m.M
	if z == aj {
		b = N
		goto a
	}
	ak = 0
	Fn8996(m, z, ak, ak, ak)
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
	be = Fn8957(m, A, bc, bd, ao)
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
	bk = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[277])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[290])))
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
	by = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[278])))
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
	bM = Fn9287(m, l0, D, c+44)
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
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[291])))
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
	b2 = Fn8967(m, aB)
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
func Fn9456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aG, cC, c, d, cD, cE, aH, cF, cG, cH, r, cI, cJ, cK, cL, aI int32
	var aJ, aK, aa, cM, cN, H, cO, cP, s, ab, aL, aM, t, cQ, cR, cS int32
	var cT, aN, aO, ac, cU, cV, I, cW, cX, u, ad, aP, aQ, cY, v, aR int32
	var aS, cZ, c0, c1, c2, aT, ae, af, c3, c4, J, c5, c6, w, ag, aU int32
	var aV, x, c7, c8, c9, da, aW, aX, ah, db, dc, K, dd, de, y, ai int32
	var aY, aZ, df, dg, aj, dh, di, L, dj, dk, z, ak, a0, a1, dl, dm int32
	var al, dn, do, N, dp, dq, A, am, a2, a3, k, an, a4, dr, a5, ds int32
	var a6, a7, a8, ao, a9, dt, j, du, dv, ap, aq, ba, bb, bc, bd, l int32
	var B, be, bf, ar, bg, bh, bi, bj, bk, dw, bl, dx, dy, dz, bm, as int32
	var dA, bn, dB, dC, f, dD, dE, dF, dG, bo, bp, bq, br, dH, bs, dI int32
	var O, dJ, dK, dL, bt, n, dM, dN, bu, P, Q, bv, bw, bx, by, at int32
	var bz, bA, o, bB, dO, dP, dQ, dR, R, bC, bD, bE, bF, dS, bG, au int32
	var dT, bH, dU, dV, g, av, dW, C, dX, dY, aw, ax, bI, bJ, bK, bL int32
	var p, D, bM, bN, dZ, d0, d1, d2, d3, E, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, d4, S, bX, bY, ay, d5, bZ, az, d6, b0, d7, d8, e int32
	var T, d9, ea, eb, ec, b1, b2, b3, b4, ed, ee, b5, ef, aA, eg, F int32
	var b6, b7, eh, ei, ej, b8, b9, ca, h, ek, cb, el, cc, em, en, i int32
	var U, cd, eo, ep, aB, aC, ce, cf, cg, ch, G, q, ci, cj, eq, er int32
	var es, et, ck, V, cl, cm, cn, co, cp, cq, W, aD, cr, eu, cs, aE int32
	var ct, ev, cu, X, cv, cw, aF, cx, Y, Z, cy, cz, b, ew, cA, ex int32
	var cB int32
	var ey float64
	var ez, eA int64
	aG = 0
	cC = m.G0
	c = cC - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aG
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cD {
	case 0:
		goto K
	case 1:
		goto L
	default:
		cB = aG
	}
M:
	m.G0 = c + 48
	return cB
j:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cB = ex
	goto M
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8975(m, l0)
	a = m.M
	goto j
a:
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ew == 0 {
		goto b
	}
	cA = m.G1
	Fn9279(m)
	a = m.M
	Fn8947(m, cA+92453, b, cA+967)
	a = m.M
	goto b
k:
	cy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cy {
		b = Z
		goto a
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cz
	if cz != 0 {
		b = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	b = Z
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ay
	d5 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[277])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+48))
	d6 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if b0 == 0 {
		goto N
	}
	d7 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, az, bZ)
	a = m.M
	e = d7
O:
	T = 1825
	if e == 0 {
		b = T
		goto a
	}
	d9 = m.G31
	if e == d9 {
		goto l
	}
	ea = m.G30
	if e == ea {
		goto l
	}
	eb = m.G5
	if e != eb {
		goto P
	}
l:
	ec = m.G31
	b2 = base.B2i32(e == ec)
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if b2 == 0 {
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ee = m.G5
	if ed == ee {
		goto c
	}
	b5 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[279])))
	aA = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[280])))
	eg = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aA, eg)
	a = m.M
	if F == 0 {
		goto R
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b6 {
		h = F
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = b6 + 1
	h = F
n:
	ek = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[281])))
	el = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if cc == 0 {
		goto S
	}
	em = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, h, cb)
	a = m.M
	i = em
T:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto U
	}
	if 1073741823 < U {
		goto o
	}
	cd = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cd
	if cd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	eo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ep = m.G43
	if eo == ep {
		goto V
	}
	G = i
	q = 0
	ci = c | 4
	cj = -2147483645
W:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	eq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = er
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = et
	ck = 0
	V = Fn8957(m, G, ci, cj, ck)
	a = m.M
	if q == ck {
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cl {
		goto f
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cm
	if cm != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	cn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cn {
		goto p
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = co
	if co != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	if V != 0 {
		goto X
	}
	b = 1826
	goto a
q:
	if aK == 0 {
		goto Y
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cN
	H = 1802
	cO = m.G25
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	s = Fn8957(m, cP, c+4, -2147483647, aa)
	a = m.M
	if s == aa {
		b = H
		goto a
	}
	ab = 0
	Fn8996(m, s, ab, ab, ab)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		b = H
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		b = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = H
	goto a
L:
	if l2 != 0 {
		goto Z
	}
	b = 1822
	goto a
K:
	cE = m.G5
	if l2 == cE {
		goto aa
	}
	aH = 1795
	if l2 == 0 {
		b = aH
		goto a
	}
	cF = m.G1
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.Env.PyErr_SetString(m, cH, cF+78268)
	a = m.M
	b = aH
	goto a
aa:
	r = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cI = m.G31
	if r == cI {
		goto r
	}
	cJ = m.G30
	if r == cJ {
		goto r
	}
	cK = m.G5
	if r != cK {
		goto ab
	}
r:
	cL = m.G31
	aK = base.B2i32(r == cL)
	goto q
ab:
	aI = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= aI {
		aK = aI
		goto q
	}
	b = 1801
	goto a
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aJ {
		ay = l2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ + 1
	ay = l2
	goto e
Y:
	t = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cQ = m.G31
	if t == cQ {
		goto s
	}
	cR = m.G30
	if t == cR {
		goto s
	}
	cS = m.G5
	if t != cS {
		goto ac
	}
s:
	cT = m.G31
	aO = base.B2i32(t == cT)
ad:
	if aO == 0 {
		goto ae
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cV
	I = 1804
	cW = m.G25
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	u = Fn8957(m, cX, c+4, -2147483647, ac)
	a = m.M
	if u == ac {
		b = I
		goto a
	}
	ad = 0
	Fn8996(m, u, ad, ad, ad)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		b = I
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		b = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	b = I
	goto a
ac:
	aN = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= aN {
		aO = aN
		goto ad
	}
	b = 1803
	goto a
ae:
	cY = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[276])))
	if v == aR {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cZ = m.G36
	if aS != cZ {
		goto af
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ae = (c0 ^ -1) & 1
u:
	if ae == 0 {
		goto t
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c4
	J = 1806
	c5 = m.G25
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	w = Fn8957(m, c6, c+4, -2147483647, af)
	a = m.M
	if w == af {
		b = J
		goto a
	}
	ag = 0
	Fn8996(m, w, ag, ag, ag)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		b = J
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		b = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	b = J
	goto a
t:
	x = *(*int32)(unsafe.Add(a, uint32(d)+68))
	c7 = m.G31
	if x == c7 {
		goto v
	}
	c8 = m.G30
	if x == c8 {
		goto v
	}
	c9 = m.G5
	if x != c9 {
		goto ag
	}
v:
	da = m.G31
	aX = base.B2i32(x == da)
ah:
	if aX == 0 {
		goto ai
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dc
	K = 1808
	dd = m.G25
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	y = Fn8957(m, de, c+4, -2147483647, ah)
	a = m.M
	if y == ah {
		b = K
		goto a
	}
	ai = 0
	Fn8996(m, y, ai, ai, ai)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		b = K
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		b = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	b = K
	goto a
af:
	c1 = m.G35
	if aS == c1 {
		ey = *(*float64)(unsafe.Add(a, uint32(v)+8))
		ae = base.F64_ne(ey, float64(0))
		goto u
	}
	c2 = m.Env.PyObject_RichCompare(m, v, aR, int32(3))
	a = m.M
	aT = Fn9258(m, c2)
	a = m.M
	if 0 <= aT {
		ae = aT
		goto u
	}
	b = 1805
	goto a
ag:
	aW = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= aW {
		aX = aW
		goto ah
	}
	b = 1807
	goto a
ai:
	df = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dg = m.G5
	if df == dg {
		goto aj
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = di
	L = 1810
	dj = m.G25
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	z = Fn8957(m, dk, c+4, -2147483647, aj)
	a = m.M
	if z == aj {
		b = L
		goto a
	}
	ak = 0
	Fn8996(m, z, ak, ak, ak)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		b = L
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		b = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	b = L
	goto a
aj:
	dl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dm = m.G5
	if dl == dm {
		goto ak
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = do
	N = 1812
	dp = m.G25
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	A = Fn8957(m, dq, c+4, -2147483647, al)
	a = m.M
	if A == al {
		b = N
		goto a
	}
	am = 0
	Fn8996(m, A, am, am, am)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		b = N
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		b = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	b = N
	goto a
ak:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		b = 1814
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a4 {
		a5 = an
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a4 + 1
	dr = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a5 = dr
al:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = a5
	ds = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a6 = m.Env.PyNumber_Add(m, k, ds)
	a = m.M
	if a6 == 0 {
		Y = k
		Z = 1814
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a6
	ao = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a9 {
		j = ao
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a9 + 1
	dt = *(*int32)(unsafe.Add(a, uint32(d)+44))
	j = dt
am:
	du = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dv = m.G43
	if du == dv {
		goto an
	}
	l = 0
	B = j
	be = c + 4
	bf = -2147483648
ao:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	bg = Fn8957(m, B, be, bf, ar)
	a = m.M
	if l == ar {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	if bg != 0 {
		goto ap
	}
	b = 1815
	goto a
an:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ba {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ba + 1
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bb {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bb + 1
ar:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	l = aq
	B = ap
	be = c
	bf = 1
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bg
	dw = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < bl {
		goto as
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = bl + 1
as:
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dy
	dz = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[277])))
	as = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dA = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bn == 0 {
		goto at
	}
	dB = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, as, bm)
	a = m.M
	f = dB
au:
	if f != 0 {
		goto av
	}
	b = 1817
	goto a
at:
	dC = m.Env.PyObject_GetAttr(m, as, bm)
	a = m.M
	f = dC
	goto au
av:
	dD = m.G31
	if f == dD {
		goto z
	}
	dE = m.G30
	if f == dE {
		goto z
	}
	dF = m.G5
	if f != dF {
		goto aw
	}
z:
	dG = m.G31
	bp = base.B2i32(f == dG)
ax:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto A
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if bp == 0 {
		goto d
	}
	dH = m.G1
	bs = 1820
	dI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	O = m.Env.PyObject_Repr(m, dI)
	a = m.M
	if O == 0 {
		b = bs
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[293])))
	dK = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dL = m.G17
	if dK == dL {
		n = O
		goto ay
	}
	bt = Fn9299(m, O, dJ)
	a = m.M
	if bt == 0 {
		b = bs
		goto a
	}
	n = bt
ay:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[294])))
	bu = m.Env.PyUnicode_Concat(m, dN, n)
	a = m.M
	if bu != 0 {
		goto az
	}
	P = n
	Q = 1820
aA:
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		b = Q
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		b = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	b = Q
	goto a
d:
	dS = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[278])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dT = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bH == 0 {
		goto aB
	}
	dU = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, au, bG)
	a = m.M
	g = dU
aC:
	av = 1822
	if g == 0 {
		b = av
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	C = m.Env.PyDict_Copy(m, dW)
	a = m.M
	if C != 0 {
		goto aD
	}
	Y = g
	Z = 1824
	goto k
az:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		goto B
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = by
	if by != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bu
	bz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bz {
		goto C
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bA
	if bA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
C:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bB + 1
aE:
	dO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dP
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dO
	ez = *(*int64)(unsafe.Add(a, uint32(d)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ez
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	R = m.Env.PyObject_VectorcallMethod(m, dR, c, int32(-2147483643), int32(0))
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bC {
		goto D
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bD
	if bD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	if R != 0 {
		goto aF
	}
	b = 1821
	goto a
aw:
	bo = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bo {
		bp = bo
		goto ax
	}
	P = f
	Q = 1817
	goto aA
aF:
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
aB:
	dV = m.Env.PyObject_GetAttr(m, au, bG)
	a = m.M
	g = dV
	goto aC
aD:
	dX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dY = m.G43
	if dX == dY {
		goto aG
	}
	p = 0
	D = g
	bM = c | 4
	bN = -2147483641
aH:
	dZ = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dZ
	eA = *(*int64)(unsafe.Add(a, uint32(d)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eA
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d0
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d3
	E = m.Env.PyObject_VectorcallDict(m, D, bM, bN, C)
	a = m.M
	if p == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bQ {
		goto E
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bR
	if bR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		goto F
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	if E == 0 {
		b = av
		goto a
	}
	bU = Fn9287(m, l0, E, c+44)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bV {
		goto G
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bW
	if bW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	if bU == 1 {
		goto aI
	}
	if bU != 0 {
		b = av
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	ay = d4
	goto e
aG:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bI {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bI + 1
aJ:
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bJ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bJ + 1
aK:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	p = ax
	D = aw
	bM = c
	bN = 8
	goto aH
aI:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	if bY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
N:
	d8 = m.Env.PyObject_GetAttr(m, az, bZ)
	a = m.M
	e = d8
	goto O
U:
	aF = 1826
	if 1073741823 < U {
		b = aF
		goto a
	}
	cx = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		b = aF
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = aF
	goto a
c:
	W = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if W != 0 {
		goto aL
	}
	b = 1827
	goto a
aM:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		b = T
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		b = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = T
	goto a
P:
	b1 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if b1 < 0 {
		goto aM
	}
	b2 = b1
	goto Q
R:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto I
	}
	eh = m.G11
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, b7, ei)
	a = m.M
	if ej != 0 {
		goto aN
	}
	b = 1826
	goto a
I:
	b8 = Fn8967(m, aA)
	a = m.M
	if b8 != 0 {
		h = b8
		goto n
	}
	b = 1826
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
S:
	en = m.Env.PyObject_GetAttr(m, h, cb)
	a = m.M
	i = en
	goto T
V:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ce {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ce + 1
aO:
	cf = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cf {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cf + 1
aP:
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cg {
		goto J
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ch
	if ch != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	G = aB
	q = aC
	ci = c
	cj = 4
	goto W
X:
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		goto c
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto c
aL:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cr = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cr {
		cs = aD
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cr + 1
	eu = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cs = eu
aQ:
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = cs
	aE = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ct = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ct {
		cu = aE
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ct + 1
	ev = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cu = ev
aR:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = cu
	X = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = W
	if X == 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cv {
		goto b
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cw
	if cw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto b
}
func Fn10997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, c6, b, d, c7, c8, aK, c9, da, db, aL, dc, al, dd, G, aM int32
	var aN, de, df, dg, aO, aP, n, dh, aQ, di, aR, dj, dk, o, aS, aT int32
	var aU, dl, dm, am, an, aV, aW, aX, aY, H, z, aZ, a0, dn, Q, a1 int32
	var a2, a3, a4, a5, a6, do, a7, ao, dp, a8, dq, dr, i, I, ds, dt int32
	var du, dv, a9, ba, bb, bc, A, bd, be, dw, dx, k, bf, bg, dy, bh int32
	var bi, dz, dA, dB, dC, bj, R, bk, bl, bm, dD, dE, S, dF, dG, J int32
	var ap, bn, bo, dH, aq, r, dI, bp, ar, bq, as, br, dJ, T, f, g int32
	var B, bs, dK, dL, dM, bt, bu, bv, U, bw, bx, by, V, bz, bA, bB int32
	var bC, bD, bE, bF, dN, e, dO, s, dP, j, dQ, dR, dS, K, at, au int32
	var bG, bH, av, aw, bI, ax, dT, ay, bJ, dU, bK, az, bL, aA, aB, bM int32
	var bN, aC, bO, dV, h, W, dW, dX, bP, X, bQ, bR, bS, bT, Y, bU int32
	var bV, bW, bX, bY, bZ, C, b0, b1, dY, dZ, b2, b3, b4, b5, Z, b6 int32
	var b7, b8, b9, aa, ca, cb, D, cc, cd, d0, d1, aD, ce, cf, ab, cg int32
	var d2, ch, d3, d4, ac, ci, cj, p, ck, d5, ad, d6, cl, d7, cm, d8 int32
	var d9, E, ea, eb, ec, ed, ee, ef, cn, co, cp, t, cq, cr, eg, eh int32
	var q, ei, cs, ej, ct, ek, el, l, cu, cv, em, cw, aE, en, cx, eo int32
	var ep, u, eq, er, aF, aG, cy, cz, cA, cB, ae, F, cC, cD, es, et int32
	var eu, v, cE, L, cF, cG, cH, cI, cJ, cK, aH, ev, ew, af, cL, cM int32
	var cN, cO, ex, cP, ag, cQ, cR, aI, cS, cT, cU, N, O, P, cV, cW int32
	var cX, ah, ai, aj, ak, cY, cZ, w, x, y, c0, c1, c2, c3, c, ey int32
	var c4, ez, c5 int32
	var eA float64
	aJ = 0
	c6 = m.G0
	b = c6 - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c7 {
	case 0:
		goto V
	case 1:
		goto W
	default:
		c5 = aJ
	}
X:
	m.G0 = b + 32
	return c5
u:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c5 = ez
	goto X
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10810(m, l0)
	a = m.M
	goto u
a:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ey == 0 {
		goto c
	}
	c4 = m.G1
	Fn10982(m)
	a = m.M
	Fn10781(m, c4+5014, c, c4+933)
	a = m.M
	goto c
e:
	dh = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[295])))
	di = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if aR == 0 {
		goto Y
	}
	dj = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, n, aQ)
	a = m.M
	o = dj
Z:
	if o != 0 {
		goto aa
	}
	aS = 0
	ah = aS
	ai = n
	aj = 378
	ak = aS
ab:
	cY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cY {
		w = ah
		x = aj
		y = ak
		goto f
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cZ
	if cZ != 0 {
		w = ah
		x = aj
		y = ak
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	w = ah
	x = aj
	y = ak
f:
	if w == 0 {
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c0 {
		goto g
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c1
	if c1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if y == 0 {
		c = x
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		c = x
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	if c3 != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = x
	goto a
W:
	if l2 != 0 {
		goto ac
	}
	c = 391
	goto a
V:
	c8 = m.G5
	if l2 == c8 {
		goto ad
	}
	aK = 371
	if l2 == 0 {
		c = aK
		goto a
	}
	c9 = m.G1
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	m.Env.PyErr_SetString(m, db, c9+78268)
	a = m.M
	c = aK
	goto a
ad:
	aL = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[296])))
	al = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[297])))
	dd = *(*int32)(unsafe.Add(a, uint32(al)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dc, al, dd)
	a = m.M
	if G == 0 {
		goto ae
	}
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aM {
		n = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aM + 1
	n = G
	goto e
ae:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto v
	}
	de = m.G11
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, aN, df)
	a = m.M
	if dg != 0 {
		goto af
	}
	c = 378
	goto a
v:
	aO = Fn10802(m, al)
	a = m.M
	if aO != 0 {
		n = aO
		goto e
	}
	c = 378
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
Y:
	dk = m.Env.PyObject_GetAttr(m, n, aQ)
	a = m.M
	o = dk
	goto Z
aa:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dm = m.G43
	if dl == dm {
		goto ah
	}
	H = o
	z = 0
	aZ = b + 4
	a0 = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	dn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	Q = Fn10786(m, H, aZ, a0)
	a = m.M
	if z == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if Q != 0 {
		goto aj
	}
	c = 378
	goto a
ah:
	am = *(*int32)(unsafe.Add(a, uint32(o)+8))
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aV + 1
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aW + 1
al:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	H = am
	z = an
	aZ = b
	a0 = 2
	goto ai
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a5 {
		goto z
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	do = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[298])))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if a8 == 0 {
		goto am
	}
	dq = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, ao, a7)
	a = m.M
	i = dq
an:
	I = 379
	if i == 0 {
		c = I
		goto a
	}
	ds = m.G31
	if i == ds {
		goto A
	}
	dt = m.G30
	if i == dt {
		goto A
	}
	du = m.G5
	if i != du {
		goto ao
	}
A:
	dv = m.G31
	ba = base.B2i32(i == dv)
ap:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if ba == 0 {
		goto C
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bd + 1
aq:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	k = m.Env.PyObject_VectorcallMethod(m, dx, b, int32(-2147483647), be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	if k == 0 {
		c = I
		goto a
	}
	dy = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[300])))
	if k != bh {
		goto ar
	}
	R = 0
i:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	if R == 0 {
		goto C
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	S = 380
	dF = m.G25
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	J = Fn10786(m, dG, b+4, -2147483647)
	a = m.M
	if J == bm {
		c = S
		goto a
	}
	ap = 0
	Fn10831(m, J, ap, ap, ap)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		c = S
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = S
	goto a
am:
	dr = m.Env.PyObject_GetAttr(m, ao, a7)
	a = m.M
	i = dr
	goto an
d:
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cV {
		goto F
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cW
	if cW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	cX = 390
	if O == 0 {
		w = N
		x = cX
		y = P
		goto f
	}
	ah = N
	ai = O
	aj = cX
	ak = P
	goto ab
G:
	N = cU
	O = cr
	P = 0
	goto d
as:
	aI = 388
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		c = aI
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	if cT != 0 {
		c = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = aI
	goto a
H:
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		c = I
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	c = I
	goto a
ao:
	a9 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if a9 < 0 {
		ag = i
		goto H
	}
	ba = a9
	goto ap
C:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aq = dH
at:
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	if r == 0 {
		goto au
	}
	dI = m.G5
	if r != dI {
		goto av
	}
au:
	bp = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bp != 0 {
		aq = bp
		goto at
	}
	ar = 0
	T = ar
	f = ar
	g = ar
aw:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bs + 1
ax:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dK
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	bt = m.Env.PyObject_VectorcallMethod(m, dM, b, int32(-2147483646), int32(0))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	if bt == 0 {
		goto ay
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt
	if U == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	V = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = T
	if V == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dz = m.G36
	if bi == dz {
		dA = *(*int32)(unsafe.Add(a, uint32(k)+8))
		R = (dA ^ -1) & 1
		goto i
	}
	dB = m.G35
	if bi == dB {
		eA = *(*float64)(unsafe.Add(a, uint32(k)+8))
		R = base.F64_ne(eA, float64(0))
		goto i
	}
	dC = m.Env.PyObject_RichCompare(m, k, bh, int32(3))
	a = m.M
	bj = Fn10977(m, dC)
	a = m.M
	if bj < 0 {
		ag = k
		goto H
	}
	R = bj
	goto i
av:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bq + 1
az:
	as = *(*int32)(unsafe.Add(a, uint32(r)+4))
	br = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < br {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = br + 1
aA:
	dJ = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	T = r
	f = as
	g = dJ
	goto aw
ay:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bF != 0 {
		goto aB
	}
	e = 0
aC:
	dO = m.G80
	s = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = m.G79
	if e == s {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(dP)))
	if e == j {
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+84))
	if -1 < dR {
		goto J
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if dS&64 == 0 {
		goto J
	}
	if s == 0 {
		goto aD
	}
	K = 1
	if e == s {
		h = K
		goto b
	}
	if e == j {
		h = K
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if at != 0 {
		goto aE
	}
	au = e
aF:
	if au == 0 {
		goto aG
	}
	bG = *(*int32)(unsafe.Add(a, uint32(au)+128))
	if bG != s {
		au = bG
		goto aF
	}
	h = K
b:
	W = h
n:
	bP = W
aH:
	if bP == 0 {
		goto aI
	}
m:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bQ
	if X == bQ {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto o
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = T
	if Y == 0 {
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bU {
		goto p
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV
	if bV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto r
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b0 + 1
aJ:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	b2 = m.Env.PyObject_VectorcallMethod(m, dZ, b, int32(-2147483647), b1)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b3 {
		goto K
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	if b4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if b2 != 0 {
		goto aK
	}
	c = 385
	goto a
aB:
	dN = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	e = dN
	goto aC
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b2
	D = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cc + 1
aL:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	aD = m.Env.PyObject_VectorcallMethod(m, d1, b, int32(-2147483647), cd)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ce {
		goto L
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cf
	if cf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if aD != 0 {
		goto aM
	}
	c = 386
	goto a
aI:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = T
	if Z == 0 {
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	if f == 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aa = 382
	if g == 0 {
		c = aa
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		c = aa
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		c = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = aa
	goto a
J:
	dW = m.Env.PyErr_GivenExceptionMatches(m, e, s)
	a = m.M
	if dW != 0 {
		goto m
	}
	dX = m.Env.PyErr_GivenExceptionMatches(m, e, j)
	a = m.M
	bP = dX
	goto aH
aD:
	bK = 1
	if e == j {
		h = bK
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if az == 0 {
		goto aN
	}
	bL = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if 1 <= bL {
		goto aO
	}
	W = 0
	goto n
aG:
	dT = m.G14
	if s == dT {
		h = K
		goto b
	}
	ay = e
aP:
	if ay == 0 {
		goto aQ
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bJ != j {
		ay = bJ
		goto aP
	}
	h = K
	goto b
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if !(1 <= bH) {
		W = 0
		goto n
	}
	av = at + 16
	aw = bH + -1
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = base.B2i32(bI == s) | base.B2i32(bI == j)
	if ax != 0 {
		h = ax
		goto b
	}
	if aw != 0 {
		av = av + 4
		aw = aw + -1
		goto aR
	}
	h = ax
	goto b
aQ:
	dU = m.G14
	W = base.B2i32(j == dU)
	goto n
aN:
	aC = e
aS:
	if aC == 0 {
		goto aT
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if bO != j {
		aC = bO
		goto aS
	}
	h = bK
	goto b
aO:
	aA = az + 16
	aB = bL + -1
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(aA)))
	bN = base.B2i32(bM == j)
	if bM == j {
		h = bN
		goto b
	}
	if aB != 0 {
		aA = aA + 4
		aB = aB + -1
		goto aU
	}
	h = bN
	goto b
aT:
	dV = m.G14
	h = base.B2i32(j == dV)
	goto b
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cg {
		ch = aD
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ch = d2
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[305])))
	ac = m.Env.PyObject_VectorcallMethod(m, d4, b, int32(-2147483646), int32(0))
	a = m.M
	Fn10759(m, ab)
	a = m.M
	if ac == 0 {
		c = 387
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ci {
		goto M
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cj
	if cj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
M:
	p = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ck {
		ad = p
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ck + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ad = d5
aW:
	d6 = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[306])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if cm == 0 {
		goto aX
	}
	d8 = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, ad, cl)
	a = m.M
	E = d8
aY:
	if E == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	ea = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ea
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	cn = m.Env.PyObject_VectorcallMethod(m, ef, b, int32(-2147483642), int32(0))
	a = m.M
	Fn10759(m, p)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < co {
		goto N
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cp
	if cp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	if cn != 0 {
		goto aZ
	}
	c = 388
	goto a
aX:
	d9 = m.Env.PyObject_GetAttr(m, ad, cl)
	a = m.M
	E = d9
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cn
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cq + 1
a0:
	cr = 0
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[308])))
	q = Fn10785(m, eh)
	a = m.M
	if q == 0 {
		cU = 0
		goto G
	}
	ei = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[309])))
	ej = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if ct == 0 {
		goto a1
	}
	ek = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, q, cs)
	a = m.M
	l = ek
a2:
	if l == 0 {
		cU = q
		goto G
	}
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cu {
		goto O
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	em = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[310])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	en = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if cx == 0 {
		goto a3
	}
	eo = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, aE, cw)
	a = m.M
	u = eo
a4:
	if u != 0 {
		goto a5
	}
	N = 0
	O = cr
	P = l
	goto d
a1:
	el = m.Env.PyObject_GetAttr(m, q, cs)
	a = m.M
	l = el
	goto a2
a3:
	ep = m.Env.PyObject_GetAttr(m, aE, cw)
	a = m.M
	u = ep
	goto a4
a5:
	eq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	er = m.G43
	if eq == er {
		goto a6
	}
	ae = 0
	F = l
	cC = -2147483646
	cD = b | 4
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	es = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = es
	et = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = et
	eu = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[311])))
	if v == 0 {
		N = u
		O = ae
		P = F
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cE {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cE + 1
a8:
	L = m.Env.PyObject_Vectorcall(m, F, cD, cC, v)
	a = m.M
	Fn10759(m, ae)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cF {
		goto P
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cG
	if cG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto Q
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	cJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cJ {
		goto R
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cK
	if cK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	if L != 0 {
		goto a9
	}
	aH = 0
	N = aH
	O = aH
	P = aH
	goto d
a6:
	aF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cy {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cy + 1
ba:
	cz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cz {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cz + 1
bb:
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cA {
		goto S
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cB
	if cB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	ae = aG
	F = aF
	cC = 3
	cD = b
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	af = m.Env.PyObject_VectorcallMethod(m, ew, b, int32(-2147483646), int32(0))
	a = m.M
	Fn10759(m, t)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cL {
		goto T
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cM
	if cM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	if af == 0 {
		c = 389
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cN {
		goto U
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cO
	if cO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	ex = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cP = Fn10981(m, l0, ex, b+28)
	a = m.M
	if cP == 1 {
		goto bc
	}
	if cP == 0 {
		goto c
	}
	c = 391
	goto a
bc:
	Fn10820(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto u
}
func Fn11265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ef = *(*int64)(unsafe.Add(a, uint32(cE)+uint32(_consts[313])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 48451
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T + 123923
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, T+123345, c)
	a = m.M
c:
	cC = m.G1
	Fn11106(m, cC+48422, 612, cC+2272)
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
	Fn11106(m, cz+48422, f, cz+2272)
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
	as = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[314])))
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
	cG = Fn11177(m, l3, l1+l2<<2, c+64, c+60, l2, af, cF+48451)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R + 48451
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = R + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = R + 123923
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, R+123345, c+32)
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
	cR = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[315])))
	ah = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[316])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[317])))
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
	az = Fn11122(m, ah)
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
	aE = Fn11229(m, d, u)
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
	c0 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[315])))
	ak = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[316])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[318])))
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
	aK = Fn11122(m, ak)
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
	aP = Fn11229(m, d, v)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[315])))
	am = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[316])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[319])))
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
	aV = Fn11122(m, am)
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
	a0 = Fn11229(m, d, w)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[320])))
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
	be = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[320])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[314])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[321])))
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
	dB = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[315])))
	ao = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[316])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[322])))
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
	br = Fn11122(m, ao)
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
	by = Fn11229(m, p, x)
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
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[323])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[316])))
	r = Fn11110(m, dO)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[317])))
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
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[324])))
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
	bT = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[325])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[326])))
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
	b0 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[327])))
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
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[328])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[329])))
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
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[330])))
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
func Fn12686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, cY, b, aQ, aR, h, aS, as, at, aT, au, aU, av, aV, aW, aX int32
	var cZ, aY, c0, aZ, a0, aw, ax, c1, ay, az, F, G, c2, c3, c4, c5 int32
	var a1, aA, a2, aB, a3, aC, a4, U, c6, c7, c8, a5, aD, V, k, c9 int32
	var aE, da, K, a6, a7, db, dc, dd, a8, l, de, a9, df, ba, dg, dh int32
	var n, bb, bc, bd, di, dj, aF, aG, be, bf, bg, bh, H, L, bi, bj int32
	var aH, g, bk, bl, bm, bn, bo, dk, aI, dl, N, bp, bq, dm, dn, do int32
	var br, o, dp, bs, dq, bt, dr, ds, c, W, bu, bv, dt, bw, du, bx int32
	var dv, dw, d, by, bz, bA, bB, bC, dx, bD, dy, bE, dz, dA, p, I int32
	var O, bF, bG, bH, e, bI, bJ, aJ, dB, bK, bL, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, X, dN, Y, aK, bM, v, dO, dP, y, bN int32
	var bO, i, bP, bQ, bR, bS, dQ, dR, aL, aM, bT, bU, bV, bW, J, bX int32
	var bY, z, dS, dT, A, bZ, f, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, dU, cc, dV, cd, dW, dX, w, dY, Z, ce, cf, cg, dZ int32
	var d0, aa, ch, ci, cj, ck, cl, cm, cn, aN, co, ab, cp, d1, d2, d3 int32
	var d4, d5, cq, q, r, j, s, t, u, cr, cs, ac, ad, ae, af, ag int32
	var ah, ct, cu, B, C, P, ai, D, cv, cw, cx, cy, cz, cA, cB, aj int32
	var aO, aP, cC, Q, x, E, cD, cE, cF, cG, R, ak, cH, cI, al, cJ int32
	var cK, am, cL, cM, cN, cO, S, an, d6, d7, d8, ao, cP, cQ, ap, cR int32
	var cS, aq, cT, cU, cV, cW, cX, T int32
	var d9, ea int64
	_, _, _ = c8, d5, d8
	ar = 0
	cY = m.G0
	b = cY - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aQ = 3
	if aQ < l2 {
		goto W
	}
	aR = aQ
X:
	h = m.Env.PyTuple_FromArray(m, l1+12, aR+-3)
	a = m.M
	if h == 0 {
		T = ar
		goto b
	}
	aS = m.G1
	d9 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ea
	if l3 == 0 {
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto x
	}
	if as == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	default:
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aT {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aT + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
aa:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aU {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aU + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
Z:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aV {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aV + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
Y:
	aW = 3
	if l2 < aW {
		goto ae
	}
	aX = aW
af:
	cZ = m.G1
	aY = 0
	c0 = Fn12564(m, l3, l1+l2<<2, b+96, 0, b+80, aX, as, cZ+40080, aY)
	a = m.M
	if c0 < aY {
		goto x
	}
	if 2 < l2 {
		goto c
	}
	aZ = 3
	a0 = l2 & aZ
	if a0 == aZ {
		az = l2
		goto ag
	}
	aw = b + 80 + l2<<2
	ax = 0
ah:
	c1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if c1 == 0 {
		goto ai
	}
	ay = ax + 1
	if a0^ay != 3 {
		aw = aw + 4
		ax = ay
		goto ah
	}
	az = l2 + ay
ag:
	if uint32(l2) < 3 {
		goto c
	}
	F = az
	G = b + 80 + az<<2
aj:
	c2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if c2 == 0 {
		S = F
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if c3 != 0 {
		goto ak
	}
	S = F + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an + 40080
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an + 30434
	d6 = m.G10
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, an+123345, b+48)
	a = m.M
x:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ao == 0 {
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cP {
		goto e
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cQ
	if cQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
e:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cR {
		goto g
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cS
	if cS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq == 0 {
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cT {
		goto h
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cU
	if cU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
h:
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= cV {
		goto y
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cW
	if cW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	cX = m.G1
	Fn12445(m, cX+40038, 932, cX+903)
	a = m.M
	T = ar
b:
	m.G0 = b + 128
	return T
W:
	aR = l2
	goto X
al:
	S = F + 2
	goto d
am:
	S = F + 3
	goto d
ai:
	S = l2 + ax
	goto d
c:
	a5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c9 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[333])))
	aE = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[334])))
	da = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, c9, aE, da)
	a = m.M
	if K == 0 {
		goto an
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		l = K
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a6 + 1
	l = K
z:
	de = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[335])))
	df = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if ba == 0 {
		goto ao
	}
	dg = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, l, a9)
	a = m.M
	n = dg
ap:
	if n != 0 {
		goto aq
	}
	bb = 0
	by = l
	bz = bb
	bA = bb
	bB = 933
ar:
	bC = 0
	ac = by
	ad = bC
	ae = bz
	af = bA
	ag = bB
	ah = bC
as:
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ct {
		B = ad
		C = ae
		P = af
		ai = ag
		D = ah
		goto i
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cu
	if cu != 0 {
		B = ad
		C = ae
		P = af
		ai = ag
		D = ah
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	B = ad
	C = ae
	P = af
	ai = ag
	D = ah
i:
	if D == 0 {
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cv {
		goto j
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cw
	if cw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	if B == 0 {
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cx {
		goto k
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cy
	if cy != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	if C == 0 {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cz {
		goto l
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cA
	if cA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	cB = m.G1
	Fn12445(m, cB+40038, ai, cB+903)
	a = m.M
	aj = 0
	if P == aj {
		R = aj
		goto A
	}
	Q = aj
	x = aj
	E = P
f:
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cD {
		goto B
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cE
	if cE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	if x == 0 {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cF {
		goto m
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cG
	if cG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	R = Q
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak == 0 {
		goto n
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cI
	if cI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cJ {
		goto o
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cK
	if cK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto p
	}
	cL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cL {
		goto p
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cM
	if cM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= cN {
		T = R
		goto b
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cO
	if cO != 0 {
		T = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	T = R
	goto b
w:
	if l2 < 3 {
		goto at
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a2 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a2 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a3 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a4 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a4 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	goto c
ae:
	aX = l2
	goto af
ak:
	c4 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if c4 == 0 {
		goto al
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if c5 == 0 {
		goto am
	}
	a1 = F + 4
	if a1 != 3 {
		F = a1
		G = G + 16
		goto aj
	}
	goto c
at:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 40080
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 30434
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, U+123345, b)
	a = m.M
	goto e
q:
	cC = m.G1
	Fn12445(m, cC+40038, aO, cC+903)
	a = m.M
	Q = 0
	x = aP
	E = g
	goto f
C:
	aO = 934
	aP = 0
	goto q
a:
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto D
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if q == 0 {
		B = r
		C = s
		P = g
		ai = t
		D = u
		goto i
	}
	ac = q
	ad = r
	ae = s
	af = g
	ag = t
	ah = u
	goto as
r:
	cq = m.G1
	Fn12445(m, cq+40038, 933, cq+903)
	a = m.M
	R = 0
	goto A
an:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto ax
	}
	db = m.G11
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, a7, dc)
	a = m.M
	if dd == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	a8 = Fn12448(m, aE)
	a = m.M
	if a8 == 0 {
		goto r
	}
	l = a8
	goto z
ao:
	dh = m.Env.PyObject_GetAttr(m, l, a9)
	a = m.M
	n = dh
	goto ap
ay:
	dx = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[336])))
	dy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bE == 0 {
		goto az
	}
	dz = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, k, bD)
	a = m.M
	p = dz
aA:
	I = 0
	O = 935
	if p != 0 {
		goto aB
	}
	bF = 0
	q = c
	r = bF
	j = d
	s = bF
	t = O
	u = I
	goto a
aq:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	di = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dj = m.G43
	if di == dj {
		goto aC
	}
	H = 0
	L = n
	bi = b + 100
	bj = -2147483648
aD:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	g = Fn12434(m, L, bi, bj, aH)
	a = m.M
	if H == aH {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	if g == 0 {
		goto r
	}
	bo = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[333])))
	aI = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[337])))
	dl = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dk, aI, dl)
	a = m.M
	if N == 0 {
		goto aE
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bp {
		o = N
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bp + 1
	o = N
G:
	dp = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[338])))
	dq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if bt == 0 {
		goto aF
	}
	dr = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, o, bs)
	a = m.M
	c = dr
aG:
	if c != 0 {
		goto aH
	}
	W = 0
	q = W
	r = W
	j = o
	s = W
	t = 934
	u = W
	goto a
aC:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	be = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < be {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = be + 1
aI:
	bf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bf {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bf + 1
aJ:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	H = aG
	L = aF
	bi = b + 96
	bj = 1
	goto aD
aE:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aK
	}
	dm = m.G11
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, bq, dn)
	a = m.M
	if do == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	br = Fn12448(m, aI)
	a = m.M
	if br == 0 {
		goto C
	}
	o = br
	goto G
aF:
	ds = m.Env.PyObject_GetAttr(m, o, bs)
	a = m.M
	c = ds
	goto aG
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	dt = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[339])))
	du = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bx == 0 {
		goto aL
	}
	dv = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, k, bw)
	a = m.M
	d = dv
aM:
	if d != 0 {
		goto ay
	}
	by = c
	bz = 0
	bA = g
	bB = 934
	goto ar
aL:
	dw = m.Env.PyObject_GetAttr(m, k, bw)
	a = m.M
	d = dw
	goto aM
az:
	dA = m.Env.PyObject_GetAttr(m, k, bD)
	a = m.M
	p = dA
	goto aA
aB:
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+112))
	if bH == 0 {
		goto aN
	}
	e = m.T0[bH].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if e != 0 {
		goto aO
	}
	Fn12687(m)
	a = m.M
	q = c
	r = p
	j = d
	s = 0
	t = O
	u = I
	goto a
aN:
	d1 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d1
	d2 = m.G1
	d3 = m.G10
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, d2+34194, b+32)
	a = m.M
	q = c
	r = p
	j = d
	s = 0
	t = O
	u = I
	goto a
aO:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto J
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dB = m.G17
	if aJ != dB {
		goto aP
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if bK <= 1073741823 {
		goto aQ
	}
	v = e
t:
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[340])))
	y = m.Env.PyUnicode_Concat(m, dP, v)
	a = m.M
	if y != 0 {
		goto aR
	}
	q = c
	r = v
	j = d
	s = 0
	t = O
	u = I
	goto a
K:
	if 1073741823 < aK {
		v = Y
		goto t
	}
	bM = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		v = Y
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	v = Y
	goto t
aP:
	dC = m.G36
	if aJ != dC {
		goto aS
	}
	dD = m.G36
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+44))
	dF = m.T0[dE].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	X = dF
L:
	if X != 0 {
		goto aT
	}
	q = c
	r = 0
	j = d
	s = e
	t = O
	u = I
	goto a
aQ:
	bL = bK + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	Y = e
	aK = bL
	goto K
aS:
	dG = m.G35
	if aJ == dG {
		dH = m.G35
		dI = *(*int32)(unsafe.Add(a, uint32(dH)+44))
		dJ = m.T0[dI].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		X = dJ
		goto L
	}
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[341])))
	dM = m.Env.PyObject_Format(m, e, dL)
	a = m.M
	X = dM
	goto L
aT:
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = X
	aK = dN
	goto K
aR:
	bN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bN {
		goto M
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bO
	if bO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	i = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if i == 0 {
		q = c
		r = 0
		j = d
		s = y
		t = 936
		u = I
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bP + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	bQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = V
	bR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bR {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bR + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aD
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bS + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = h
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = m.G43
	if dQ == dR {
		goto aY
	}
	J = c
	bX = b + 96 | 4
	bY = -2147483648
	z = 0
aZ:
	dS = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	dT = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[342])))
	if A == 0 {
		goto a0
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bZ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bZ + 1
a1:
	f = m.Env.PyObject_Vectorcall(m, J, bX, bY, A)
	a = m.M
	if z == 0 {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto u
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto N
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b4 {
		goto O
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b5
	if b5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		goto P
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		goto Q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	if f != 0 {
		goto a2
	}
	ab = 934
v:
	cp = m.G1
	Fn12445(m, cp+40038, ab, cp+903)
	a = m.M
	Q = 0
	x = f
	E = g
	goto f
aY:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bT {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bT + 1
a3:
	bU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bU {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bU + 1
a4:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto S
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	J = aL
	bX = b + 96
	bY = 1
	z = aM
	goto aZ
a0:
	q = J
	r = i
	j = d
	s = y
	t = 934
	u = z
	goto a
a2:
	dU = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[343])))
	dV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if cd == 0 {
		goto a5
	}
	dW = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, k, cc)
	a = m.M
	w = dW
a6:
	if w != 0 {
		goto a7
	}
	aO = 938
	aP = f
	goto q
a5:
	dX = m.Env.PyObject_GetAttr(m, k, cc)
	a = m.M
	w = dX
	goto a6
a7:
	dY = m.Env.PyObject_SetItem(m, w, V, f)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if dY < 0 {
		goto a8
	}
	if 1073741823 < Z {
		goto T
	}
	ce = Z + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cf + 1
a9:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cg
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	aa = m.Env.PyObject_VectorcallMethod(m, d0, b+96, int32(-2147483647), cg)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto U
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	if aa != 0 {
		goto ba
	}
	aO = 939
	aP = f
	goto q
a8:
	aN = 938
	if 1073741823 < Z {
		ab = aN
		goto v
	}
	co = Z + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = co
	if co != 0 {
		ab = aN
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ab = aN
	goto v
ba:
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		goto V
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	cl = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < cm {
		Q = cl
		x = f
		E = g
		goto f
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = cm + 1
	Q = cn
	x = f
	E = g
	goto f
}
func Fn13342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dW = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[345])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 25711
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 123923
	cL = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, L+123345, b)
	a = m.M
b:
	cy = m.G1
	Fn13203(m, cy+25666, 114, cy+2568)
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
	Fn13203(m, cs+25666, 115, cs+2568)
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
	ap = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[346])))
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
	cE = Fn13324(m, l3, l1+l2<<2, b+56, b+52, l2, aa, cD+25711, an)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 25711
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 123923
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, J+123345, b+32)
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
	au = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[347])))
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
	az = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[348])))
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
	G = Fn13193(m, F, aI, aJ)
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
	aX = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[349])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[350])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[349])))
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
	Fn13203(m, bS+25666, A, bS+2568)
	a = m.M
	Fn13334(m, P, b+72, b+68, b+76)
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
	Fn13227(m, dV, B, p, C)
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
	bn = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[351])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[352])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[353])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[349])))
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
	dD = m.Env.Py_EnterRecursiveCall(m, dC+19374)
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
	m.Env.PyErr_SetString(m, dH, dF+55649)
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
	dL = m.Env.Py_EnterRecursiveCall(m, dK+19374)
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
	m.Env.PyErr_SetString(m, dP, dN+55649)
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
func Fn13821(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn13823(m, l0)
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
	ag = Fn13837(m, e)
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
	aj = Fn13826(m, l0, G, l1, H)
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
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[354])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[355])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 11987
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
	ac = 11981
	goto r
s:
	ad = 12019
	goto t
}
func Fn13831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn13823(m, l0)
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
	aS = Fn13837(m, c)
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
	bj = Fn13826(m, l0, t, b, t)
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
	Fn13839(m, l1, l2, l3, 0)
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
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[356])))
	if F == aT {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[355])))
	if F != aU {
		goto O
	}
N:
	ad = Fn13831(m, c, l1, l2, l3, l4, l5)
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
	Fn13827(m, l0)
	a = m.M
	goto h
O:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[357])))
	if F == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn13831(m, aX, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		h = ae
		goto g
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[358])))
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
	ba = Fn13804(m, f, b|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	e = ba
	goto e
T:
	a4 = m.G1
	a5 = m.Env.Py_EnterRecursiveCall(m, a4+19374)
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
	m.Env.PyErr_SetString(m, a9, a7+55649)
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
	bd = Fn13838(m, bc, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = 0
	be = Fn13826(m, l0, n, b+28, ar)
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
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[354])))
	au = 0
	Fn13829(m, i, base.B2i32(bh == bi), au)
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
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[354])))
	ax = 0
	Fn13829(m, j, base.B2i32(bl == bm), ax)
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
func Fn13837(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[356])))
	if e != x {
		goto e
	}
	y = Fn13821(m, l0, b+4)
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
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[355])))
	if e == A {
		B = Fn13821(m, l0, b+4)
		a = m.M
		c = B
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[357])))
	if e != D {
		goto h
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = Fn13821(m, E, b+8)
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
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[359])))
	if e == G {
		H = Fn13841(m, l0, b)
		a = m.M
		d = H
		j = 0
		goto c
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[360])))
	if e == J {
		K = Fn13842(m, l0, b)
		a = m.M
		d = K
		j = 0
		goto c
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[361])))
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
	o = Fn13804(m, f, b+8|4, -2147483648)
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
func Fn13841(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn13846(m, l0, ap, 1)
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
	m.Env.PyErr_SetString(m, aR, aP+12019)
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
func Fn13842(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn13847(m, l0, ap, 1)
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
	m.Env.PyErr_SetString(m, aR, aP+12019)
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
func Fn13846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, E, C+20999)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn13848(m, F, k, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5680
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+63528, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+123517)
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
	B = Fn13831(m, g, A, i, j, 0, 1)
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
func Fn13847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, as, aq+20999)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn13848(m, au, G, 0)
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
	z = 73128
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+63528, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+123470)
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
	z = 4734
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
	m.Env.PyErr_SetString(m, az, ax+11981)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn13831(m, B, al, D, E, 0, 1)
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
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[362])))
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
func Fn14102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn13817(m, l0)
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
	Fn14073(m, 0)
	a = m.M
	cN = m.G1
	Fn13806(m, cN+39301, d, cN+2798)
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
	cs = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[363])))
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
	cy = Fn14083(m, l0, z, b+44)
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
	Fn13834(m, dS, dT, dU, dV)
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
	Fn13761(m, C)
	a = m.M
	aw = 0
	Fn13761(m, aw)
	a = m.M
	Fn13761(m, aw)
	a = m.M
	bT = m.G1
	Fn13806(m, bT+39216, 162, bT+2798)
	a = m.M
	Fn14074(m, l1, b+36, b+40, b+32)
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
	I = Fn13843(m, e, H, 0)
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
	bY = Fn14083(m, l0, I, b+44)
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
	bH = Fn14083(m, l0, x, b+44)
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
	dw = m.Env.Py_EnterRecursiveCall(m, dv+19374)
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
	m.Env.PyErr_SetString(m, dA, dy+55649)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi + 92251
	dd = m.G15
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, bi+76954, b+16)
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
	m.Env.PyErr_SetString(m, cU, cS+78268)
	a = m.M
	d = aB
	goto a
ax:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	if n == 0 {
		aC = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = aC + 66589
		cW = m.G15
		cX = *(*int32)(unsafe.Add(a, uint32(cW)))
		cY = m.Env.PyErr_Format(m, cX, aC+76954, b)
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
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[364])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[365])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[366])))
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
	B = Fn13804(m, F, aX, aY)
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
	a5 = Fn14083(m, l0, B, b+44)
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
	dk = m.Env.Py_EnterRecursiveCall(m, dj+19374)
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
	m.Env.PyErr_SetString(m, do, dm+55649)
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
	bx = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[363])))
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
	d0 = m.Env.Py_EnterRecursiveCall(m, dZ+19374)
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
	m.Env.PyErr_SetString(m, d4, d2+55649)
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
