//go:build !arm64 && !amd64

package p72

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p71"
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 23280
	cr = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	aD = B + 6181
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
	aF = B + 30144
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, B+122397, b)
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
	Fn388(m, aI+23261, 3667, aI+2351)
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
	Fn388(m, b6+23261, al, b6+2351)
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
	cg = Fn524(m, l3, l1+l2<<2, b+56, Q, b+72, l2, N, cf+23280, Q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 23280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 122975
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, E+122397, b+32)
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
	aD = B + 7131
	goto X
Y:
	aE = 1
	goto Z
aa:
	aF = B + 122975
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
	Fn388(m, b3+23261, A, b3+2351)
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
	Fn388(m, bZ+23261, v, bZ+2351)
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
	Fn388(m, bE+23261, 3698, bE+2351)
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
func Fn2152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, aR, b, w, aS, aT, O, aU, aV, aW, F, aX, aY, aZ, k, a0 int32
	var a1, l, P, Q, R, S, T, G, U, a2, g, a3, a4, H, I, V int32
	var W, X, Y, Z, q, o, aa, h, ab, ac, ad, ae, af, a5, J, a6 int32
	var r, ag, ah, a7, a8, a9, ai, e, ba, aj, bb, ak, bc, bd, al, am int32
	var an, ao, ap, be, aq, bf, x, ar, as, bg, n, bh, bi, i, at, bj int32
	var K, bk, s, au, av, bl, bm, bn, aw, bo, ax, bp, ay, bq, br, az int32
	var aA, aB, bs, bt, bu, bv, bw, bx, f, by, aC, bz, aD, bA, bB, aE int32
	var aF, aG, aH, aI, aJ, bC, bD, bE, bF, p, bG, bH, aK, aL, y, z int32
	var A, aM, aN, t, u, v, B, C, D, aO, aP, c, d, L, bI, aQ int32
	var E, N int32
	var bJ int64
	j = 0
	aR = m.G0
	b = aR - 48
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aS {
	case 0:
		goto v
	case 1:
		goto w
	default:
		N = j
	}
g:
	m.G0 = b + 48
	return N
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2035(m, l0)
	a = m.M
	N = E
	goto g
a:
	L = 0
	bI = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bI == L {
		E = L
		goto b
	}
	aQ = m.G1
	Fn2140(m)
	a = m.M
	Fn2018(m, aQ+90251, d, aQ+2120)
	a = m.M
	E = L
	goto b
h:
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		c = B
		d = C
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aP
	if aP != 0 {
		c = B
		d = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = B
	d = C
	goto a
c:
	if v == 0 {
		c = t
		d = u
		goto a
	}
	B = t
	C = u
	D = v
	goto h
i:
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		t = l1
		u = z
		v = A
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		t = l1
		u = z
		v = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = l1
	u = z
	v = A
	goto c
j:
	y = aK
	z = aL
	A = 0
	goto i
k:
	aK = h
	aL = 188
	goto j
w:
	if l2 != 0 {
		goto x
	}
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn2135(m, n, b+32, b+28, b+24)
	a = m.M
	Fn2019(m, n, b+44, b+40, b+36)
	a = m.M
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[26])))
	i = Fn2014(m, bi)
	a = m.M
	if i != 0 {
		goto y
	}
z:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2020(m, n, bC, bD, bE)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2002(m, bF)
	a = m.M
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	bG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2002(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	bH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2002(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	t = n
	u = 192
	v = i
	goto c
v:
	aT = m.G5
	if l2 == aT {
		goto A
	}
	O = 182
	if l2 == 0 {
		c = l1
		d = O
		goto a
	}
	aU = m.G1
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+34003)
	a = m.M
	c = l1
	d = O
	goto a
A:
	F = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	k = Fn2012(m, aY, b+12, 1, aZ, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k == 0 {
		c = l1
		d = 186
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[22])))
	l = Fn2013(m, k, a1)
	a = m.M
	if l == 0 {
		aK = k
		aL = 186
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
B:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	G = *(*int32)(unsafe.Add(a, uint32(w)+8))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		g = G
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	g = a2
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = m.G43
	if a3 == a4 {
		goto D
	}
	Z = b + 16
	q = g
	o = 0
	aa = -2147483646
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	bJ = *(*int64)(unsafe.Add(a, uint32(w)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	h = Fn2021(m, q, Z, aa)
	a = m.M
	if o == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if h != 0 {
		goto F
	}
	c = l1
	d = 188
	goto a
D:
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
G:
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
H:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	Z = b + 12
	q = H
	o = I
	aa = 3
	goto E
F:
	af = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[25])))
	J = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[26])))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a5, J, a6)
	a = m.M
	if r == 0 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
	e = r
p:
	ba = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[27])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if ak == 0 {
		goto J
	}
	bc = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, e, aj, h)
	a = m.M
	al = bc
K:
	if 0 <= al {
		goto L
	}
	y = h
	z = 188
	A = e
	goto i
I:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto M
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ah, a8)
	a = m.M
	if a9 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ai = Fn2025(m, J)
	a = m.M
	if ai == 0 {
		goto k
	}
	e = ai
	goto p
J:
	bd = m.Env.PyObject_SetAttr(m, e, aj, h)
	a = m.M
	al = bd
	goto K
L:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	be = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < aq {
		goto N
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = aq + 1
N:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bg = m.G5
	N = bg
	goto g
f:
	by = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[27])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	if aD == 0 {
		goto O
	}
	bA = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, f, aC, 0)
	a = m.M
	aE = bA
P:
	if 0 <= aE {
		goto Q
	}
	B = l1
	C = 192
	D = f
	goto h
y:
	bo = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[27])))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bp)+76))
	if ay == 0 {
		goto R
	}
	bq = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, i, ax, 0)
	a = m.M
	az = bq
S:
	if az < 0 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto s
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2020(m, n, bs, bt, bu)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2051(m, n, bv, bw, bx)
	a = m.M
	c = n
	d = 190
	goto a
x:
	at = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[25])))
	K = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[26])))
	bk = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bj, K, bk)
	a = m.M
	if s == 0 {
		goto T
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		f = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	f = s
	goto f
T:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto t
	}
	bl = m.G11
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, av, bm)
	a = m.M
	if bn != 0 {
		goto U
	}
	c = l1
	d = 192
	goto a
t:
	aw = Fn2025(m, K)
	a = m.M
	if aw != 0 {
		f = aw
		goto f
	}
	c = l1
	d = 192
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
R:
	br = m.Env.PyObject_SetAttr(m, i, ax, int32(0))
	a = m.M
	az = br
	goto S
O:
	bB = m.Env.PyObject_SetAttr(m, f, aC, int32(0))
	a = m.M
	aE = bB
	goto P
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		E = aH
		goto b
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	E = aJ
	goto b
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
	Fn6319(m, cJ+54816, h, cJ+2662)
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
	Fn6319(m, b6+54772, ac, b6+2662)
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
	dR = m.Env.PyErr_Format(m, dQ, dO+76502, b)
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
	bV = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bS + 74687
	dy = m.G15
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, bS+76502, b+16)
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
	aY = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[29])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[30])))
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
	c9 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[31])))
	da = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[32])))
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
	dc = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[33])))
	dd = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[34])))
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
	df = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[35])))
	dg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[36])))
	dh = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[37])))
	di = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[38])))
	Y = Fn6313(m, O+754768, br, df, d, dg, dh, di)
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
	aa = dj + 50442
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
	m.Env.PyErr_SetString(m, cT, cR+77816)
	a = m.M
	h = aD
	goto a
aA:
	aE = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[37])))
	an = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[39])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[40])))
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
		aa = do + 66154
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
		aa = dq + 91684
		ab = av
		goto f
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if dt == 0 {
		aa = ds + 26100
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
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[41])))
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
	dF = m.Env.Py_EnterRecursiveCall(m, dE+19140)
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
	m.Env.PyErr_SetString(m, dJ, dH+55227)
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
	dY = m.Env.Py_EnterRecursiveCall(m, dX+19140)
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
	m.Env.PyErr_SetString(m, d2, d0+55227)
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
func Fn6539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, dd, b, a1, a2, k, a3, aw, ax, a4, ay, a5, a6, a7, de, df int32
	var a8, dg, a9, dh, ba, X, bb, az, aA, bc, di, bd, be, aB, w, x int32
	var dj, dk, dl, dm, bf, aC, bg, aD, bh, dn, bi, do, bj, Y, bk, Z int32
	var dp, d, bl, dq, bm, bn, C, dr, aa, ds, dt, du, dv, bo, bp, bq int32
	var br, bs, f, g, aE, aF, bt, bu, bv, dw, dx, dy, bw, bx, dz, dA int32
	var dB, aG, D, dC, dD, dE, dF, l, E, by, F, dG, dH, ab, bz, bA int32
	var bB, bC, bD, dI, aH, dJ, G, bE, bF, dK, dL, dM, bG, h, dN, dO int32
	var aI, aJ, bH, bI, bJ, bK, y, H, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var aK, bT, dP, aL, dQ, I, bU, bV, dR, dS, dT, bW, i, dU, dV, aM int32
	var aN, bX, bY, bZ, b0, z, J, b1, b2, dW, e, b3, b4, b5, b6, aO int32
	var b7, dX, aP, dY, K, b8, b9, dZ, d0, d1, ca, j, d2, d3, aQ, aR int32
	var cb, cc, cd, ce, L, cf, A, cg, ch, c, ci, cj, ck, cl, cm, d4 int32
	var d5, ac, cn, co, cp, cq, cr, n, d6, d7, d8, d9, ea, ad, cs, ct int32
	var cu, cv, cw, cx, B, cy, cz, eb, ec, N, cA, cB, ae, cC, cD, cE int32
	var cF, aS, af, ag, o, p, q, cG, cH, cI, aT, aU, ah, aV, aW, aX int32
	var aY, aZ, cJ, cK, ai, aj, ak, al, am, cL, cM, O, an, P, Q, cN int32
	var a0, R, S, T, U, cO, cP, r, s, t, cQ, cR, cS, cT, u, v int32
	var cU, cV, ao, cW, cX, ap, cY, cZ, aq, c0, c1, c2, c3, V, ar, ed int32
	var ee, ef, as, c4, c5, at, c6, c7, au, c8, c9, da, db, dc, W int32
	var eg, eh int64
	_, _, _ = dr, du, ef
	av = 0
	dd = m.G0
	b = dd - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a1 = 2
	if a1 < l2 {
		goto aa
	}
	a2 = a1
ab:
	k = m.Env.PyTuple_FromArray(m, l1+8, a2+-2)
	a = m.M
	if k == 0 {
		W = av
		goto c
	}
	a3 = m.G1
	eg = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eh
	if l3 == 0 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto x
	}
	if aw == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a4 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a5 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a5 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
ac:
	a6 = 2
	if l2 < a6 {
		goto ag
	}
	a7 = a6
ah:
	de = m.G1
	df = Fn6475(m, l3, l1+l2<<2, b+80, b+64, a7, aw, de+57172)
	a = m.M
	if df < 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a8 != 0 {
		X = a8
		goto ai
	}
	dg = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < a9 {
		goto aj
	}
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(dh))) = a9 + 1
aj:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	X = ba
ai:
	if 1 < l2 {
		Y = X
		goto d
	}
	bb = (2 - l2) & 3
	if bb == 0 {
		aB = l2
		goto ak
	}
	az = b + 64 + l2<<2
	aA = l2
	bc = bb
al:
	di = *(*int32)(unsafe.Add(a, uint32(az)))
	if di == 0 {
		V = aA
		goto e
	}
	bd = aA + 1
	be = bc + -1
	if be != 0 {
		az = az + 4
		aA = bd
		bc = be
		goto al
	}
	aB = bd
ak:
	if uint32(l2+1) < 3 {
		Y = X
		goto d
	}
	w = b + 64 + aB<<2
	x = aB
am:
	dj = *(*int32)(unsafe.Add(a, uint32(w)))
	if dj == 0 {
		V = x
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if dk != 0 {
		goto an
	}
	V = x + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 57172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 30144
	ed = m.G10
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, ar+122397, b+32)
	a = m.M
x:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 0 {
		goto f
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c4 {
		goto f
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c5
	if c5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c6 {
		goto h
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c7
	if c7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
h:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au == 0 {
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c8 {
		goto i
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c9
	if c9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
i:
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= da {
		goto y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = db
	if db != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	dc = m.G1
	Fn6319(m, dc+57139, 488, dc+2662)
	a = m.M
	W = av
c:
	m.G0 = b + 112
	return W
aa:
	a2 = l2
	goto ab
ao:
	V = x + 2
	goto e
ap:
	V = x + 3
	goto e
b:
	cU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cU {
		goto z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cV
	if cV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ao == 0 {
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cW {
		goto j
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cX
	if cX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ap == 0 {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cY {
		goto k
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cZ
	if cZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq == 0 {
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c0 {
		goto l
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c1
	if c1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
l:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= c2 {
		W = v
		goto c
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		W = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	W = v
	goto c
aq:
	bu = 0
	bv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[44])))
	dx = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[45])))
	dy = m.Env.PyDict_SetItem(m, g, dw, dx)
	a = m.M
	if dy < bu {
		aT = bu
		goto m
	}
	bw = 0
	bx = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[33])))
	dA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[34])))
	dB = m.Env.PyDict_SetItem(m, g, dz, dA)
	a = m.M
	if dB < bw {
		aT = bw
		goto m
	}
	aG = 0
	D = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[46])))
	dD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[36])))
	dE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[37])))
	dF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[47])))
	l = Fn6313(m, D+754816, aG, dC, f, dD, dE, dF)
	a = m.M
	if l == aG {
		aT = aG
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = g
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 1
	if E == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = by + 1
ar:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	ab = m.Env.PyObject_VectorcallMethod(m, dH, b+80, int32(-2147483647), F)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto A
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if ab != 0 {
		goto as
	}
	af = 523
	ag = F
o:
	o = af
	p = 0
	q = ag
a:
	cG = m.G1
	Fn6319(m, cG+57139, o, cG+2662)
	a = m.M
	cH = p
	cI = q
at:
	R = cH
	S = 0
	T = cI
	U = l
B:
	cO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cO {
		r = R
		s = S
		t = T
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cP
	if cP != 0 {
		r = R
		s = S
		t = T
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	r = R
	s = S
	t = T
p:
	if t == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if r == 0 {
		u = f
		v = s
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cS {
		u = f
		v = s
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cT
	if cT != 0 {
		u = f
		v = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	u = f
	v = s
	goto b
r:
	bt = m.G1
	Fn6319(m, bt+57139, aF, bt+2662)
	a = m.M
	u = aE
	v = 0
	goto b
C:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto aq
	}
	aE = f
	aF = 511
	goto r
D:
	dv = *(*int32)(unsafe.Add(a, uint32(Z)+152))
	bo = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, Z, 0)
	a = m.M
	if bo != 0 {
		f = bo
		goto C
	}
	bp = 488
	bq = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
		aE = bq
		aF = bp
		goto r
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = br + 1
	aE = bs
	aF = bp
	goto r
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 57172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 30144
	ds = m.G10
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, aa+122397, b)
	a = m.M
	goto f
d:
	bk = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[49])))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[50])))
	if bl < 1 {
		goto D
	}
	dq = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if dq != 12 {
		goto D
	}
	bm = m.G1
	bn = bl + -1
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[50]))) = bn
	C = *(*int32)(unsafe.Add(a, uint32(bm+933348+bn<<2)+2112))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	dr = m.Env.PyObject_Init(m, C, Z)
	a = m.M
	m.Env.PyObject_GC_Track(m, C)
	a = m.M
	f = C
	goto C
w:
	if l2 < 2 {
		goto au
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bg {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bg + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bh + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	dn = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < bi {
		goto ax
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = bi + 1
ax:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	Y = bj
	goto d
ag:
	a7 = l2
	goto ah
an:
	dl = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if dl == 0 {
		goto ao
	}
	dm = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if dm == 0 {
		goto ap
	}
	bf = x + 4
	if bf != 2 {
		w = w + 16
		x = bf
		goto am
	}
	Y = X
	goto d
g:
	cN = m.G1
	Fn6319(m, cN+57139, an, cN+2662)
	a = m.M
	a0 = 0
	if Q == a0 {
		r = O
		s = a0
		t = P
		goto p
	}
	R = O
	S = a0
	T = P
	U = Q
	goto B
E:
	cL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cL {
		O = ai
		an = aj
		P = al
		Q = am
		goto g
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cM
	if cM != 0 {
		O = ai
		an = aj
		P = al
		Q = am
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	O = ai
	an = aj
	P = al
	Q = am
	goto g
F:
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cJ {
		goto G
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cK
	if cK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	if aX == 0 {
		O = aV
		an = aW
		P = aY
		Q = aZ
		goto g
	}
	ai = aV
	aj = aW
	ak = aX
	al = aY
	am = aZ
	goto E
m:
	aU = 0
	ah = g
	aV = aT
	aW = 511
	aX = aU
	aY = aU
	aZ = aU
	goto F
as:
	bB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bB {
		goto H
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bC
	if bC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	bD = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[37])))
	aH = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[51])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aH, dJ)
	a = m.M
	if G == 0 {
		goto ay
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		h = G
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bE + 1
	h = G
I:
	dN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dO = m.G43
	if dN == dO {
		goto az
	}
	y = 0
	H = h
	bL = -2147483648
	bM = b + 84
aA:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	bO = Fn6312(m, H, bM, bL)
	a = m.M
	if y == bN {
		goto s
	}
	bP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bP {
		goto s
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bQ
	if bQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	bR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	aK = 0
	if bO == aK {
		aS = aK
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bO
	bT = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[37])))
	aL = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[52])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dP, aL, dQ)
	a = m.M
	if I == 0 {
		goto aB
	}
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bU {
		i = I
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bU + 1
	i = I
K:
	dU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dV = m.G43
	if dU == dV {
		goto aC
	}
	z = 0
	J = i
	b1 = -2147483647
	b2 = b + 84
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	dW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dW
	e = Fn6312(m, J, b2, b1)
	a = m.M
	if z == 0 {
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b3 {
		goto u
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b4
	if b4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto L
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
L:
	aO = 0
	if e != 0 {
		goto aE
	}
	o = 525
	p = aO
	q = 0
	goto a
t:
	af = 524
	ag = aS
	goto o
ay:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aF
	}
	dK = m.G11
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bF, dL)
	a = m.M
	if dM == 0 {
		aS = F
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bG = Fn6322(m, aH)
	a = m.M
	if bG == 0 {
		aS = F
		goto t
	}
	h = bG
	goto I
az:
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bH {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bH + 1
aG:
	bI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bI + 1
aH:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	y = aJ
	H = aI
	bL = 1
	bM = b + 80
	goto aA
N:
	af = 525
	ag = aK
	goto o
aB:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto aI
	}
	dR = m.G11
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, bV, dS)
	a = m.M
	if dT == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bW = Fn6322(m, aL)
	a = m.M
	if bW == 0 {
		goto N
	}
	i = bW
	goto K
aC:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bX {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bX + 1
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bY + 1
aK:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	z = aN
	J = aM
	b1 = 2
	b2 = b + 80
	goto aD
aE:
	b7 = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[37])))
	aP = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[51])))
	dY = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aP, dY)
	a = m.M
	if K == 0 {
		goto aL
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b8 {
		j = K
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b8 + 1
	j = K
P:
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d3 = m.G43
	if d2 == d3 {
		goto aM
	}
	L = j
	cf = b + 84
	A = 0
	cg = -2147483648
aN:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	c = Fn6312(m, L, cf, cg)
	a = m.M
	if A == ch {
		goto v
	}
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ci {
		goto v
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cj
	if cj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	ck = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ck {
		goto Q
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cl
	if cl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	if c != 0 {
		goto aO
	}
	af = 526
	ag = e
	goto o
aL:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto R
	}
	dZ = m.G11
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, b9, d0)
	a = m.M
	if d1 != 0 {
		goto aP
	}
	o = 526
	p = aO
	q = e
	goto a
R:
	ca = Fn6322(m, aP)
	a = m.M
	if ca != 0 {
		j = ca
		goto P
	}
	o = 526
	p = aO
	q = e
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aM:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cb {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cb + 1
aQ:
	cc = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cc {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cc + 1
aR:
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cd {
		goto S
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ce
	if ce != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	L = aQ
	cf = b + 80
	A = aR
	cg = 1
	goto aN
aO:
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cm + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, d5, b+80, int32(-2147483646), int32(0))
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto T
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if ac == 0 {
		o = 527
		p = c
		q = e
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto U
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
aT:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		ai = c
		aj = 528
		ak = d
		al = e
		am = l
		goto E
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[53])))
	d8 = m.Env.PyDict_SetItem(m, n, d7, e)
	a = m.M
	if !(0 <= d8) {
		ah = n
		aV = c
		aW = 528
		aX = d
		aY = e
		aZ = l
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dp
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	ad = m.Env.PyObject_VectorcallMethod(m, ea, b+80, int32(-2147483642), int32(0))
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto V
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cu {
		goto W
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cv
	if cv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	if ad == 0 {
		o = 528
		p = c
		q = e
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cw {
		goto X
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cx
	if cx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
X:
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cy {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cy + 1
aU:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cz
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	N = m.Env.PyObject_VectorcallMethod(m, ec, b+80, int32(-2147483647), cz)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cA {
		goto Y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cB
	if cB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	if N == 0 {
		o = 529
		p = c
		q = e
		goto a
	}
	ae = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ae == 0 {
		goto aV
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cC + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = c
	R = c
	S = ae
	T = e
	U = l
	goto B
aV:
	cD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	cF = m.G1
	Fn6319(m, cF+57139, 529, cF+2662)
	a = m.M
	cH = c
	cI = e
	goto at
}
func Fn7116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, c9, b, c, da, db, as, aX, dc, dd, de, df, aY, dg, dh, aZ int32
	var at, di, dj, dk, dl, J, au, a0, a1, a2, a3, a4, dm, av, dn, K int32
	var a5, a6, do, dp, dq, a7, n, dr, ds, V, aw, a8, a9, ba, bb, bc int32
	var bd, L, be, dt, du, W, bf, bg, bh, bi, bj, bk, bl, ax, bm, bn int32
	var bo, bp, bq, dv, br, dw, bs, bt, bu, dx, X, Y, Z, aa, ab, ac int32
	var ad, bv, bw, dy, bx, by, bz, bA, bB, bC, bD, bE, bF, ay, ae, bG int32
	var bH, az, dz, dA, y, aA, af, dB, bI, bJ, bK, bL, f, bM, bN, r int32
	var bO, bP, z, aB, A, B, C, aC, bQ, dC, dD, dE, ag, bR, bS, dF int32
	var aD, t, dG, bT, aE, bU, aF, bV, dH, u, v, w, bW, bX, dI, aG int32
	var dJ, N, bY, bZ, dK, dL, dM, b0, O, aH, dN, D, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, ah, b9, ca, dO, dP, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, dQ, cm, dR, aI, aJ, aK, aL, aM, ai, g, h, P int32
	var i, j, aj, dS, dT, dU, dV, cn, dW, dX, aN, dY, dZ, s, d0, d1 int32
	var aO, aP, co, cp, cq, cr, Q, cs, aQ, ct, R, cu, cv, cw, cx, cy int32
	var aR, cz, cA, E, F, G, H, cB, cC, d2, aS, cD, cE, aT, cF, cG int32
	var cH, cI, aU, cJ, cK, d3, d4, d5, S, d6, d7, d8, d9, cL, I, o int32
	var p, cM, ak, cN, cO, cP, cQ, cR, cS, cT, cU, cV, ea, eb, al, ec int32
	var ed, T, cW, ee, cX, cY, x, ef, cZ, eg, eh, ei, ej, d, e, am int32
	var c0, c1, k, l, an, c2, c3, c4, c5, U, ao, c6, c7, ek, c8, ap int32
	var el, aq, ar int32
	var aV, aW int64
	q = 0
	c9 = m.G0
	b = c9 - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	da = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch da {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	default:
		aq = b
		ar = q
	}
i:
	m.G0 = aq + 32
	return ar
j:
	el = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	aq = ap
	ar = el
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6845(m, l0)
	a = m.M
	ap = b
	goto j
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ao == 0 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c6 {
		goto k
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c7
	if c7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
k:
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ek == 0 {
		goto d
	}
	Fn7095(m, 1)
	a = m.M
	c8 = m.G1
	Fn6832(m, c8+89845, U, c8+1435)
	a = m.M
	goto d
b:
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if an == 0 {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c2 {
		goto l
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c3
	if c3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	if k == 0 {
		U = l
		goto f
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c4 {
		U = l
		goto f
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c5
	if c5 != 0 {
		U = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	U = l
	goto f
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if am == 0 {
		k = d
		l = e
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c0 {
		k = d
		l = e
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c1
	if c1 != 0 {
		k = d
		l = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	k = d
	l = e
	goto b
w:
	d = 0
	e = 181
	goto a
ab:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cZ = m.Env.PyList_AsTuple(m, ef)
	a = m.M
	if cZ != 0 {
		goto ac
	}
	Fn7099(m, l1, i, h, j)
	a = m.M
	d = g
	e = 195
	goto a
c:
	Fn7099(m, l1, i, h, j)
	a = m.M
	d = g
	e = x
	goto a
x:
	if cU == 0 {
		goto ab
	}
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eb
	al = 193
	ec = m.G25
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	T = Fn6824(m, ed, b+12, -2147483647)
	a = m.M
	if T == cV {
		x = al
		goto c
	}
	cW = 0
	ee = m.G5
	Fn6868(m, T, cW, cW, ee)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cX {
		x = al
		goto c
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cY
	if cY != 0 {
		x = al
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	Fn7099(m, l1, i, h, j)
	a = m.M
	d = g
	e = al
	goto a
e:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = I
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cN
	if ak == cN {
		goto m
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cO {
		goto m
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cP
	if cP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
m:
	if o == 0 {
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cQ {
		goto n
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cR
	if cR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if p == 0 {
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		goto d
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	if cT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
ad:
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d6 = m.G31
	if S == d6 {
		goto y
	}
	d7 = m.G30
	if S == d7 {
		goto y
	}
	d8 = m.G5
	if S != d8 {
		goto ae
	}
y:
	d9 = m.G31
	cU = base.B2i32(S == d9)
	goto x
af:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d3
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = P
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ap = b
	goto j
g:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < cC {
		goto ag
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = cC + 1
ag:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cD {
		goto z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cE
	if cE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cF {
		goto A
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cG
	if cG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cH {
		goto B
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cI
	if cI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cJ {
		I = F
		o = G
		p = H
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cK
	if cK != 0 {
		I = F
		o = G
		p = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	I = F
	o = G
	p = H
	goto e
h:
	aj = 0
	Fn6787(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	Fn6787(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	dS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn6787(m, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	dT = m.G63
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = Fn7093(m, l1, dU)
	a = m.M
	if dV != 0 {
		goto ah
	}
	Fn7099(m, l1, i, h, j)
	a = m.M
	d = g
	e = 187
	goto a
o:
	ai = 0
	g = aI
	h = aJ
	P = aK
	i = aL
	j = aM
	goto h
C:
	d = 0
	e = 198
	goto a
D:
	z = l2
	aB = bM
	A = bN
	B = bO
	C = bP
E:
	switch aB {
	case 0:
		goto ai
	default:
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dP = Fn7118(m, dO, z)
	a = m.M
	if dP == -1 {
		ai = z
		g = f
		h = A
		P = r
		i = B
		j = C
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cb {
		goto F
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cc
	if cc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cd
	if B == cd {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto p
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	if A == 0 {
		goto q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cg {
		goto q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ch
	if ch != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	if C == 0 {
		goto r
	}
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ci {
		goto r
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cj
	if cj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	aB = 0
	goto E
G:
	bF = 0
	ay = m.Env.PyList_New(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	if ay != 0 {
		goto aj
	}
	k = bF
	l = 184
	goto b
aa:
	if l2 == 0 {
		goto C
	}
	goto G
Z:
	X = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aW
	aa = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aW
	ac = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	if l2 != 0 {
		goto ak
	}
	Fn7099(m, l1, ab, aa, ac)
	a = m.M
	d = Y
	e = 195
	goto a
Y:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aV
	bs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aV
	bu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dx
	if l2 != 0 {
		E = br
		F = bs
		G = bt
		H = bu
		goto g
	}
	Fn7099(m, l1, bt, bs, bu)
	a = m.M
	d = br
	e = 190
	goto a
X:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ax
	bm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ax
	bn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l2 == ax {
		aI = bl
		aJ = bo
		aK = bp
		aL = bm
		aM = bn
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bq {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bq + 1
al:
	f = bl
	bM = 1
	bN = bo
	r = bp
	bO = bm
	bP = bn
	goto D
W:
	db = m.G5
	if l2 == db {
		goto am
	}
	as = 0
	aX = 175
	if l2 == as {
		d = as
		e = aX
		goto a
	}
	dc = m.G1
	dd = m.G10
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	m.Env.PyErr_SetString(m, de, dc+34095)
	a = m.M
	d = as
	e = aX
	goto a
am:
	df = m.G1
	aY = 0
	dg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[57])))
	aZ = Fn7117(m, dg, dh)
	a = m.M
	if !(aY <= aZ) {
		d = aY
		e = 178
		goto a
	}
	if aZ == 0 {
		goto an
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dj
	dk = m.G25
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	J = Fn6824(m, dl, b+12, -2147483647)
	a = m.M
	Fn6787(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	if J != 0 {
		goto ao
	}
	U = 179
	goto f
an:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3
	a4 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[59])))
	av = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[60])))
	dn = *(*int32)(unsafe.Add(a, uint32(av)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dm, av, dn)
	a = m.M
	if K == a3 {
		goto ap
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a5 {
		n = K
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a5 + 1
	n = K
H:
	dr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ds = m.G43
	if dr == ds {
		goto aq
	}
	bc = 0
	bd = b + 12
	L = n
	be = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	dt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dt
	du = Fn6824(m, L, bd, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = du
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if W == 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
I:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bk != 0 {
		goto as
	}
	k = bh
	l = 181
	goto b
ao:
	au = 0
	Fn6868(m, J, au, au, au)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a0 {
		goto J
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a1
	if a1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a2
	k = a2
	l = 179
	goto b
ap:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto at
	}
	do = m.G11
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, a6, dp)
	a = m.M
	if dq == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	a7 = Fn6835(m, av)
	a = m.M
	if a7 == 0 {
		goto w
	}
	n = a7
	goto H
aq:
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	aw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a8 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a8 + 1
au:
	a9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a9 + 1
av:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto K
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bc = V
	bd = b + 8
	L = aw
	be = 2
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bk
	goto G
ak:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
		goto aw
	}
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(dy))) = bw + 1
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bx {
		goto L
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = by
	if by != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
N:
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bD {
		I = aa
		o = ab
		p = ac
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bE
	if bE != 0 {
		I = aa
		o = ab
		p = ac
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	I = aa
	o = ab
	p = ac
	goto e
aj:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	if ae == 0 {
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bG {
		goto t
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bH
	if bH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
t:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	dz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dz
	dA = m.G53
	y = Fn6824(m, dA, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	aA = 185
	if y == az {
		k = az
		l = aA
		goto b
	}
	af = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if af == 0 {
		d = 0
		e = aA
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dB)+112))
	if bI == 0 {
		d = af
		e = aA
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		goto O
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bL
	f = af
	bM = bL
	bN = q
	r = bI
	bO = q
	bP = q
	goto D
ax:
	z = b8
	aB = 1
	A = u
	B = v
	C = w
	goto E
P:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto Q
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cm = m.Env.PyList_AsTuple(m, dQ)
	a = m.M
	if cm == 0 {
		goto C
	}
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	dR = Fn7113(m, cm)
	a = m.M
	aq = b
	ar = dR
	goto i
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
ai:
	aC = m.T0[r].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC
	if aC != 0 {
		goto az
	}
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto P
	}
	dC = m.G22
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = Fn6869(m, bQ, dD)
	a = m.M
	if dE != 0 {
		goto ay
	}
	d = f
	e = 185
	goto a
az:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aC
	if ag == 0 {
		goto u
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bR {
		goto u
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bS
	if bS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aD = dF
aA:
	t = *(*int32)(unsafe.Add(a, uint32(aD)))
	if t == 0 {
		goto aB
	}
	dG = m.G5
	if t != dG {
		goto aC
	}
aB:
	bT = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bT != 0 {
		aD = bT
		goto aA
	}
	aE = 0
	u = aE
	v = aE
	w = aE
aD:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bW
	bX = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[59])))
	aG = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[61])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aG, dJ)
	a = m.M
	if N == bW {
		goto aE
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bY {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bY + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	O = N
aG:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	dN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dN
	D = Fn6824(m, O, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	if D == b3 {
		ai = aH
		g = f
		h = u
		P = r
		i = v
		j = w
		goto h
	}
	b4 = Fn7091(m, l0, D, b+28)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b7
	if b4 == 1 {
		goto aH
	}
	if b4 != 0 {
		ai = b7
		g = f
		h = u
		P = r
		i = v
		j = w
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto ax
aC:
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bU + 1
aI:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bV {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bV + 1
aJ:
	dH = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	u = t
	v = aF
	w = dH
	goto aD
aE:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto aK
	}
	dK = m.G11
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bZ, dL)
	a = m.M
	if dM == 0 {
		aI = f
		aJ = u
		aK = r
		aL = v
		aM = w
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	b0 = Fn6835(m, aG)
	a = m.M
	if b0 == 0 {
		aI = f
		aJ = u
		aK = r
		aL = v
		aM = w
		goto o
	}
	O = b0
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b9 {
		goto v
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ca
	if ca != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ap = b
	goto j
ah:
	cn = m.G1
	Fn6832(m, cn+89829, 187, cn+1435)
	a = m.M
	Fn7094(m, l1, b+24, b+16, b+20)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	if dX != 0 {
		goto ad
	}
	aN = 190
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[62])))
	s = Fn6822(m, dZ)
	a = m.M
	if s == 0 {
		x = aN
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d1 = m.G43
	if d0 == d1 {
		goto aL
	}
	Q = s
	cs = b + 12
	aQ = 0
	ct = -2147483648
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	R = Fn6824(m, Q, cs, ct)
	a = m.M
	Fn6787(m, aQ)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cu {
		goto T
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cv
	if cv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	if R == 0 {
		x = aN
		goto c
	}
	cw = Fn7091(m, l0, R, b+28)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cx {
		goto U
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cy
	if cy != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
U:
	if cw == 1 {
		goto af
	}
	if cw != 0 {
		x = aN
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cz {
		E = g
		F = h
		G = i
		H = j
		goto g
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cA
	if cA != 0 {
		E = g
		F = h
		G = i
		H = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	E = g
	F = h
	G = i
	H = j
	goto g
aL:
	aO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	co = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < co {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = co + 1
aN:
	cp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cp {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cp + 1
aO:
	cq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	Q = aO
	cs = b + 8
	aQ = aP
	ct = 1
	goto aM
ae:
	cL = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if 0 <= cL {
		cU = cL
		goto x
	}
	x = 192
	goto c
ac:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eg
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	eh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eh
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = P
	ei = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ei
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ej = Fn7113(m, cZ)
	a = m.M
	aq = b
	ar = ej
	goto i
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
	aD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aD
	eo = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eo
	aE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[65])))
	aF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[66])))
	aG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[67])))
	N = Fn8629(m, b+232, b+240, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[68]))) = N
	if N == 0 {
		goto a
	}
	d = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aL
	ep = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = ep
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aS
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = O
	eq = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eq
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	P = Fn8629(m, b+224, b+240, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85]))) = P
	if P == 0 {
		goto a
	}
	k = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = a1
	er = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = er
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	Q = Fn8629(m, b+216, b+240, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94]))) = Q
	if Q == 0 {
		goto a
	}
	B = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a6
	es = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = es
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[65])))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[97])))
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[98])))
	R = Fn8629(m, b+208, b+240, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99]))) = R
	if R == 0 {
		goto a
	}
	r = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bd
	et = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = et
	be = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[65])))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[102])))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[98])))
	S = Fn8629(m, b+200, b+240, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[103]))) = S
	if S == 0 {
		goto a
	}
	x = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bj
	eu = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eu
	bk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[65])))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[107])))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[98])))
	T = Fn8629(m, b+192, b+240, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[108]))) = T
	if T == 0 {
		goto a
	}
	s = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bq
	ev = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ev
	br = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[65])))
	bs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[114])))
	bt = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	U = Fn8629(m, b+184, b+240, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116]))) = U
	if U == 0 {
		goto a
	}
	o = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = by
	ew = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ew
	bz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	V = Fn8629(m, b+176, b+240, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122]))) = V
	if V == 0 {
		goto a
	}
	p = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bG
	ex = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ex
	bH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[65])))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[127])))
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128])))
	W = Fn8629(m, b+168, b+240, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129]))) = W
	if W == 0 {
		goto a
	}
	g = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bT
	ey = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ey
	bU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	X = Fn8629(m, b+160, b+240, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143]))) = X
	if X == 0 {
		goto a
	}
	G = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bX
	ez = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ez
	bY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[65])))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[146])))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[147])))
	Y = Fn8629(m, b+152, b+240, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[148]))) = Y
	if Y == 0 {
		goto a
	}
	l = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b6
	eA = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eA
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155])))
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156])))
	Z = Fn8629(m, b+144, b+240, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157]))) = Z
	if Z == 0 {
		goto a
	}
	h = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ch
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aa
	eB = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eB
	ci = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	ab = Fn8629(m, b+136, b+240, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168]))) = ab
	if ab == 0 {
		goto a
	}
	t = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = co
	eC = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eC
	cp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[65])))
	cq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[172])))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[173])))
	ac = Fn8629(m, b+128, b+240, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[174]))) = ac
	if ac == 0 {
		goto a
	}
	C = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cs
	ad = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ad
	eD = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eD
	ct = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[65])))
	cu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[176])))
	cv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[177])))
	ae = Fn8629(m, b+120, b+240, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[178]))) = ae
	if ae == 0 {
		goto a
	}
	u = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cz
	eE = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eE
	cA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[65])))
	cB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[181])))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182])))
	af = Fn8629(m, b+112, b+240, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[183]))) = af
	if af == 0 {
		goto a
	}
	v = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cG
	eF = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eF
	cH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[65])))
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[188])))
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[189])))
	ag = Fn8629(m, b+104, b+240, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[190]))) = ag
	if ag == 0 {
		goto a
	}
	n = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cP
	eG = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eG
	cQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	cR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[196])))
	cS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[197])))
	ah = Fn8629(m, b+96, b+240, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[198]))) = ah
	if ah == 0 {
		goto a
	}
	y = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cV
	eH = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eH
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[65])))
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[202])))
	cY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[203])))
	ai = Fn8629(m, b+88, b+240, cW, cX, cY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[204]))) = ai
	if ai == 0 {
		goto a
	}
	f = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c9
	eI = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eI
	da = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	db = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	dc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	aj = Fn8629(m, b+80, b+240, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212]))) = aj
	if aj == 0 {
		goto a
	}
	i = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dg
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = am
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215])))
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	eJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eJ
	an = Fn8629(m, b+72, b+240, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[218]))) = an
	if an == 0 {
		goto a
	}
	w = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dn
	eK = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eK
	do = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[65])))
	dp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[223])))
	dq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[224])))
	ao = Fn8629(m, b+64, b+240, do, dp, dq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[225]))) = ao
	if ao == 0 {
		goto a
	}
	q = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dv
	eL = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eL
	dw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	dx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[227])))
	dy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[228])))
	ap = Fn8629(m, b+56, b+240, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[229]))) = ap
	if ap == 0 {
		goto a
	}
	j = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	dH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[227])))
	dI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232])))
	eM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eM
	aq = Fn8629(m, b+48, b+240, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[234]))) = aq
	if aq == 0 {
		goto a
	}
	z = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dL
	eN = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eN
	dM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[65])))
	dN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[237])))
	dO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[238])))
	ar = Fn8629(m, b+40, b+240, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[239]))) = ar
	if ar == 0 {
		goto a
	}
	A = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dR
	eO = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eO
	dS = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[65])))
	dT = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[237])))
	dU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[242])))
	as = Fn8629(m, b+32, b+240, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[243]))) = as
	if as == 0 {
		goto a
	}
	H = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dV
	eP = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eP
	dW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[65])))
	dX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[245])))
	dY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[246])))
	at = Fn8629(m, b+24, b+240, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[247]))) = at
	if at == 0 {
		goto a
	}
	D = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d0
	eQ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eQ
	d1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[65])))
	d2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[249])))
	d3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[250])))
	au = Fn8629(m, b+16, b+240, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[251]))) = au
	if au == 0 {
		goto a
	}
	E = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d5
	eR = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eR
	d6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[65])))
	d7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[255])))
	d8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[256])))
	av = Fn8629(m, b+8, b+240, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[257]))) = av
	if av == 0 {
		goto a
	}
	e = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ek
	eS = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b))) = eS
	el = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	em = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
	en = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
	aw = Fn8629(m, b, b+240, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267]))) = aw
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
func Fn9764(m *base.Module, l0 int32) int32 {
	a := m.M
	var cy, d, cz, aC, cA, cB, cC, aD, aE, P, ab, aF, aG, aH, aI, aJ int32
	var aK, ac, cD, cE, cF, cG, ad, aL, ae, aM, cH, aN, af, cI, aO, cJ int32
	var aP, aQ, aR, aS, aT, aU, aV, ag, f, F, aW, aX, ah, cK, cL, t int32
	var Q, n, cM, cN, aY, aZ, cO, a0, a1, ai, G, cP, cQ, aj, R, ak int32
	var al, S, T, am, U, an, ao, cR, cS, a2, a3, V, cT, W, a4, a5 int32
	var cU, a6, a7, cV, X, a8, cW, a9, cX, ba, cY, bb, bc, bd, ap, be int32
	var cZ, c0, c1, bf, H, c2, bg, aq, c3, bh, c4, bi, c5, bj, I, bk int32
	var bl, bm, bn, c6, c7, bo, c8, c9, da, db, ar, dc, dd, de, df, as int32
	var dg, dh, bp, di, dj, dk, dl, dm, dn, u, do, dp, v, bq, dq, dr int32
	var ds, br, bs, bt, J, dt, du, w, bu, dv, dw, dx, bv, bw, x, dy int32
	var dz, y, bx, dA, dB, dC, by, bz, at, dD, au, dE, dF, o, bA, dG int32
	var bB, z, dH, dI, dJ, bC, bD, bE, bF, av, dK, e, dL, dM, p, bG int32
	var dN, bH, A, dO, dP, dQ, bI, bJ, bK, bL, K, dR, dS, dT, dU, q int32
	var dV, bM, bN, dW, dX, dY, bO, bP, j, dZ, d0, k, d1, bQ, d2, bR int32
	var d3, d4, B, Y, bS, l, bT, bU, L, d5, d6, d7, d8, C, d9, D int32
	var bV, bW, bX, bY, bZ, b0, ea, eb, ec, b1, b2, N, ed, ee, ef, eg int32
	var r, eh, b3, b4, ei, ej, ek, b5, b6, O, el, em, en, eo, s, ep int32
	var b7, b8, eq, er, es, b9, ca, E, cb, cc, et, eu, ev, cd, ce, cf int32
	var cg, ch, ci, cj, g, i, h, ck, cl, Z, cm, cn, co, aw, ax, cp int32
	var cq, ew, ex, ey, ay, az, cr, cs, b, c, ez, ct, eA, eB, aA, cu int32
	var aa, eC, cv, cw, eD, eE, eF, eG, eH, eI, cx, aB int32
	_, _, _, _, _ = cH, dV, d9, eh, ep
	cy = m.G0
	d = cy - 256
	m.G0 = d
	cz = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[268])))
	if aC == 0 {
		goto C
	}
	if aC != l0 {
		goto D
	}
	aB = 0
f:
	m.G0 = d + 256
	return aB
C:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aD {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aD + 1
E:
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[268]))) = l0
	P = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[269]))) = P
	ab = 0
	if P != 0 {
		goto F
	}
	b = ab
	c = 1
a:
	ez = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[268])))
	if ct == 0 {
		goto G
	}
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[269])))
	if b^1|base.B2i32(eB == 0) != 0 {
		aa = ct
		goto H
	}
	aA = m.G1
	Fn9775(m, aA+25901, c, aA+1587)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[268])))
	if cu == 0 {
		goto d
	}
	aa = cu
H:
	eC = m.G1
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[268]))) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cv {
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cw
	if cw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
d:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[268])))
	if eI != 0 {
		goto I
	}
	cx = -1
J:
	aB = cx
	goto f
D:
	cA = m.G1
	cB = m.G6
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	m.Env.PyErr_SetString(m, cC, cA+118985)
	a = m.M
	aB = -1
	goto f
F:
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aF {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aF + 1
K:
	aG = m.G1
	aH = m.Env.PyImport_AddModuleRef(m, aG+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[270]))) = aH
	if aH == 0 {
		b = ab
		c = 1
		goto a
	}
	aI = m.G1
	aJ = m.Env.PyImport_AddModuleRef(m, aI+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[271]))) = aJ
	if aJ == 0 {
		b = ab
		c = 1
		goto a
	}
	aK = 0
	ac = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[268])))
	cE = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[270])))
	cF = m.Env.PyObject_SetAttrString(m, cD, ac+104043, cE)
	a = m.M
	if !(aK <= cF) {
		b = aK
		c = 1
		goto a
	}
	cG = m.G7
	ad = *(*int32)(unsafe.Add(a, uint32(cG)))
	if ad&-65536 == 51314688 {
		goto L
	}
	aL = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ad) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ad)>>(uint(aL)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ae + 25906
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ae + 60639
	aM = d + 48
	cH = m.Env.PyOS_snprintf(m, aM, int32(200), ae+90976, d+aL)
	a = m.M
	aN = 1
	af = 0
	cI = m.Env.PyErr_WarnEx(m, af, aM, aN)
	a = m.M
	if cI < af {
		b = af
		c = aN
		goto a
	}
L:
	aO = 0
	cJ = m.G1
	aP = m.Env.PyTuple_New(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[272]))) = aP
	if aP == 0 {
		b = aO
		c = 1
		goto a
	}
	aQ = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+122975, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[273]))) = aS
	if aS == 0 {
		b = aQ
		c = 1
		goto a
	}
	aT = 0
	aU = m.G1
	aV = m.Env.PyUnicode_FromStringAndSize(m, aU+122975, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[274]))) = aV
	if aV == 0 {
		b = aT
		c = 1
		goto a
	}
	ag = 0
	f = m.Env.PyBytes_FromStringAndSize(m, ag, int32(1385))
	a = m.M
	if f == ag {
		b = ag
		c = 1
		goto a
	}
	F = f + 16
	aW = 0
	aX = aW
	ah = aW
M:
	cK = m.G1
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK+473648+ah))))
	t = aX
	Q = cL | 65280
	n = ah + 1
N:
	if Q&1 == 0 {
		goto O
	}
	cM = m.G1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM+473648+n))))
	*(*uint8)(unsafe.Add(a, uint32(F+t))) = uint8(cN)
	aY = 1
	S = t + aY
	T = n + aY
P:
	if 1385 <= uint32(S) {
		goto Q
	}
	if Q&512 == 0 {
		aX = S
		ah = T
		goto M
	}
	t = S
	Q = int32(uint32(Q) >> 1)
	n = T
	goto N
Q:
	if T != 1089 {
		goto R
	}
	am = 0
	U = am
	an = am
	ao = am
S:
	cR = m.G1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+473296+U))))
	a2 = cS & 31
	a3 = 0
	V = m.Env.PyUnicode_DecodeUTF8(m, F+an, a2, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = V
	if V == a3 {
		W = V
		goto g
	}
	if uint32(ao) < 16 {
		W = V
		goto g
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(d)+48))
	W = cT
g:
	if W != 0 {
		goto T
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	b = 0
	c = 1
	goto a
O:
	aZ = n + 2
	cO = m.G1
	a0 = cO + 473648 + n
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	ai = a1 & 255
	G = int32(*(*uint8)(unsafe.Add(a, uint32(a0+1))))
	if a1 <= -1 {
		goto U
	}
	aj = aZ
	R = G
	ak = ai
i:
	al = R + 3
	if al == 0 {
		goto V
	}
	base.MemoryCopy(m, F+t, F+(t-(ak+R))+-3, al)
V:
	S = al + t
	T = aj
	goto P
U:
	if !(base.I32_extend8_s(G) < 0) {
		aj = aZ
		R = G & 31
		ak = G<<2&384 + ai
		goto i
	}
	cP = m.G1
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP+473648+n+2))))
	aj = n + 3
	R = cQ
	ak = G<<7&16256 + ai
	goto i
R:
	ew = m.G1
	ex = m.G6
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	m.Env.PyErr_SetString(m, ey, ew+89267)
	a = m.M
	ay = 0
	az = 1
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		b = ay
		c = az
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	if cs != 0 {
		b = ay
		c = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = ay
	c = az
	goto a
W:
	cV = m.G1
	X = F + a6
	a8 = m.Env.PyBytes_FromStringAndSize(m, X, int32(130))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[275]))) = a8
	if a8 == 0 {
		goto e
	}
	cW = m.G1
	a9 = m.Env.PyBytes_FromStringAndSize(m, X+130, int32(219))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[276]))) = a9
	if a9 == 0 {
		goto e
	}
	cX = m.G1
	ba = m.Env.PyBytes_FromStringAndSize(m, X+349, int32(239))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[277]))) = ba
	if ba == 0 {
		goto e
	}
	cY = m.G1
	bb = m.Env.PyBytes_FromStringAndSize(m, X+588, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[278]))) = bb
	if bb == 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ap = 112
X:
	be = 1
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ+959828+ap)))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		goto Y
	}
	bf = ap + 4
	if bf != 480 {
		ap = bf
		goto X
	}
	H = 0
	c2 = m.G1
	bg = m.Env.PyLong_FromLong(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[279]))) = bg
	if bg == H {
		b = H
		c = be
		goto a
	}
	aq = 1
	c3 = m.G1
	bh = m.Env.PyLong_FromLong(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[280]))) = bh
	if bh == 0 {
		b = H
		c = aq
		goto a
	}
	c4 = m.G1
	bi = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[281]))) = bi
	if bi == 0 {
		b = H
		c = aq
		goto a
	}
	c5 = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = c5
	bj = 1
	I = m.Env.PyTuple_Pack(m, bj, d)
	a = m.M
	if I == 0 {
		goto Z
	}
	bk = m.G1
	bl = Fn9765(m, 0, bk+812720, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[282]))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		bo = bl
		goto aa
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ab:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[282])))
	bo = c7
aa:
	if bo != 0 {
		goto k
	}
Z:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto k
	}
	b = 1
	c = bj
	goto a
T:
	cU = m.G1
	*(*int32)(unsafe.Add(a, uint32(cU+959828+U+112))) = W
	a6 = an + a2
	a7 = ao + 1
	if a7 != 88 {
		U = U + 4
		an = a6
		ao = a7
		goto S
	}
	goto W
e:
	aw = 0
	ax = 1
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		b = aw
		c = ax
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		b = aw
		c = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = aw
	c = ax
	goto a
c:
	co = 1
	b = co
	c = co
	goto a
b:
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ck {
		goto l
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cl
	if cl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	Z = 1
	if h == 0 {
		b = Z
		c = g
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		b = Z
		c = g
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		b = Z
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = Z
	c = g
	goto a
m:
	g = 1
	i = ci
	h = cj
	goto b
Y:
	b = 0
	c = be
	goto a
k:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 != 0 {
		goto c
	}
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[283])))
	if db == 0 {
		goto ac
	}
	ar = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[268])))
	dd = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[284])))
	de = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[285])))
	df = m.Env.PyObject_SetAttr(m, dc, dd, de)
	a = m.M
	if df < 0 {
		goto c
	}
ac:
	as = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if as == 0 {
		goto c
	}
	dg = m.G1
	dh = m.Env.PyDict_GetItemString(m, as, dg+25906)
	a = m.M
	if dh != 0 {
		goto ad
	}
	bp = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[268])))
	dj = m.Env.PyDict_SetItemString(m, as, bp+25906, di)
	a = m.M
	if dj < 0 {
		goto c
	}
ad:
	dk = Fn9766(m)
	a = m.M
	if dk < 0 {
		goto c
	}
	dl = Fn9767(m)
	a = m.M
	if dl < 0 {
		goto c
	}
	dm = Fn9768(m)
	a = m.M
	if dm < 0 {
		goto c
	}
	dn = Fn9769(m)
	a = m.M
	if dn < 0 {
		goto c
	}
	u = 0
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[286])))
	v = Fn9770(m, dp, u, u, u, u)
	a = m.M
	if v == u {
		goto c
	}
	bq = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[269])))
	dr = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[286])))
	ds = m.Env.PyDict_SetItem(m, dq, dr, v)
	a = m.M
	if ds < 0 {
		ci = v
		cj = u
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	bt = 1
	J = 0
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[287])))
	w = Fn9770(m, du, J, J, J, J)
	a = m.M
	if w == 0 {
		b = bt
		c = 2
		goto a
	}
	bu = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[269])))
	dw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[287])))
	dx = m.Env.PyDict_SetItem(m, dv, dw, w)
	a = m.M
	if !(0 <= dx) {
		g = 2
		i = w
		h = J
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	x = 0
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[288])))
	y = Fn9770(m, dz, x, x, x, x)
	a = m.M
	if y == 0 {
		b = bt
		c = 3
		goto a
	}
	bx = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[269])))
	dB = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[288])))
	dC = m.Env.PyDict_SetItem(m, dA, dB, y)
	a = m.M
	if !(0 <= dC) {
		g = 3
		i = y
		h = x
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	at = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dD
	au = 1
	dE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[290])))
	dF = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[291])))
	o = Fn9770(m, dE, d+48, au, dF, au)
	a = m.M
	if o == 0 {
		b = au
		c = 5
		goto a
	}
	bA = 5
	dG = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[289])))
	z = Fn9771(m, o, bB)
	a = m.M
	if z == 0 {
		g = bA
		i = o
		h = x
		goto b
	}
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[269])))
	dJ = m.Env.PyDict_SetItem(m, dI, bB, z)
	a = m.M
	if !(0 <= dJ) {
		g = bA
		i = o
		h = z
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bE {
		goto r
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	av = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dK
	e = 1
	dL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[290])))
	dM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[291])))
	p = Fn9770(m, dL, d+48, e, dM, e)
	a = m.M
	if p == 0 {
		b = e
		c = 6
		goto a
	}
	bG = 6
	dN = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[292])))
	A = Fn9771(m, p, bH)
	a = m.M
	if A == 0 {
		g = bG
		i = p
		h = 0
		goto b
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[269])))
	dQ = m.Env.PyDict_SetItem(m, dP, bH, A)
	a = m.M
	if dQ < 0 {
		g = bG
		i = p
		h = A
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bI {
		goto s
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ
	if bJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	bK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bK {
		goto t
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	if bL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	K = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[293])))
	dS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[294])))
	dT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[269])))
	dU = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[295])))
	q = Fn9772(m, K+812656, dR, dS, dT, dU)
	a = m.M
	if q == 0 {
		b = e
		c = 9
		goto a
	}
	dV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	bM = 0
	bN = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[269])))
	dX = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[293])))
	dY = m.Env.PyDict_SetItem(m, dW, dX, q)
	a = m.M
	if !(bM <= dY) {
		g = 9
		i = q
		h = bM
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto u
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	j = 28
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[287])))
	k = Fn9773(m, d0)
	a = m.M
	if k == 0 {
		b = e
		c = j
		goto a
	}
	d1 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[296])))
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bR == 0 {
		goto ae
	}
	d3 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, k, bQ)
	a = m.M
	B = d3
af:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if B == 0 {
		goto ag
	}
	if 1073741823 < Y {
		goto v
	}
	bS = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	l = Fn9774(m, B, d+52, -2147483648)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if l == 0 {
		b = e
		c = j
		goto a
	}
	L = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[297])))
	d6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[294])))
	d7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[269])))
	d8 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[298])))
	C = Fn9772(m, L+812672, d5, d6, d7, d8)
	a = m.M
	if C == 0 {
		goto ah
	}
	d9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	D = Fn9774(m, l, d+52, -2147483647)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bV {
		goto x
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bW
	if bW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bX {
		goto y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bY
	if bY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if D == 0 {
		b = e
		c = j
		goto a
	}
	bZ = 0
	b0 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[269])))
	eb = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[297])))
	ec = m.Env.PyDict_SetItem(m, ea, eb, D)
	a = m.M
	if bZ <= ec {
		goto ai
	}
	g = 28
	i = D
	h = bZ
	goto b
ae:
	d4 = m.Env.PyObject_GetAttr(m, k, bQ)
	a = m.M
	B = d4
	goto af
ag:
	if 1073741823 < Y {
		b = e
		c = j
		goto a
	}
	ch = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		b = e
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = e
	c = j
	goto a
ah:
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cf {
		b = e
		c = j
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		b = e
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = e
	c = j
	goto a
ai:
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b1 {
		goto z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b2
	if b2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	N = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[299])))
	ee = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[294])))
	ef = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[269])))
	eg = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[300])))
	r = Fn9772(m, N+812688, ed, ee, ef, eg)
	a = m.M
	if r == 0 {
		b = e
		c = 34
		goto a
	}
	eh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	b3 = 0
	b4 = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[269])))
	ej = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[299])))
	ek = m.Env.PyDict_SetItem(m, ei, ej, r)
	a = m.M
	if !(b3 <= ek) {
		g = 34
		i = r
		h = b3
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b5 {
		goto A
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b6
	if b6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	O = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[301])))
	em = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[294])))
	en = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[269])))
	eo = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[302])))
	s = Fn9772(m, O+812704, el, em, en, eo)
	a = m.M
	if s == 0 {
		b = e
		c = 69
		goto a
	}
	ep = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	b7 = 0
	b8 = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[269])))
	er = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[301])))
	es = m.Env.PyDict_SetItem(m, eq, er, s)
	a = m.M
	if !(b7 <= es) {
		g = 69
		i = s
		h = b7
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto B
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		goto c
	}
	cb = 0
	cc = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[269])))
	eu = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[303])))
	ev = m.Env.PyDict_SetItem(m, et, eu, E)
	a = m.M
	if ev < cb {
		ci = E
		cj = cb
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cd {
		goto d
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
G:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD != 0 {
		goto d
	}
	eE = m.G1
	eF = m.G3
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	m.Env.PyErr_SetString(m, eG, eE+25901)
	a = m.M
	goto d
I:
	cx = 0
	goto J
}
func Fn10285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, cY, b, c, cZ, c0, aC, c1, c2, c3, c4, aD, ag, c5, aE, c6 int32
	var c7, p, c8, aF, aG, v, c9, aH, aI, aJ, q, da, aK, aL, w, aM int32
	var aN, aO, O, db, x, aP, dc, P, ah, aQ, aR, aS, aT, I, C, aU int32
	var aV, aW, D, aX, aY, aZ, a0, a1, a2, a3, a4, a5, dd, Q, a6, a7 int32
	var ai, de, a8, a9, aj, ak, R, ba, e, al, bb, bc, df, am, y, dg int32
	var bd, an, be, ao, bf, dh, h, i, j, bg, di, ap, dj, J, bh, bi int32
	var dk, dl, dm, bj, bk, dn, do, dp, aq, ar, as, bl, bm, bn, dq, dr int32
	var z, at, bo, bp, ds, dt, l, du, bq, dv, br, dw, dx, r, S, bs int32
	var bt, dy, bu, au, dz, bv, dA, dB, bw, bx, by, bz, dC, bA, av, dD int32
	var bB, dE, dF, g, bC, bD, bE, dG, dH, K, bF, aw, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, ax, bT, s, T, bU, bV, U int32
	var bW, bX, bY, dI, dJ, dK, E, dL, bZ, dM, dN, dO, b0, dP, dQ, dR int32
	var dS, A, b1, b2, b3, b4, b5, b6, b7, dT, b8, b9, dU, dV, dW, k int32
	var L, F, t, u, dX, dY, dZ, d0, d1, ay, ca, cb, d2, d3, d4, d5 int32
	var az, G, n, o, cc, V, cd, ce, cf, cg, W, ch, ci, X, cj, ck int32
	var cl, Y, cm, cn, co, Z, cp, cq, cr, aa, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, f, d6, cB, d7, cC, d8, d9, ea, cD, eb, ec, ed, ee int32
	var B, cE, cF, cG, cH, cI, cJ, cK, ef, ab, cL, cM, aA, aB, cN, cO int32
	var cP, eg, d, ac, cQ, cR, N, ad, cS, cT, ae, cU, cV, eh, cW, ei int32
	var cX int32
	var af int64
	H = 0
	cY = m.G0
	b = cY - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cZ {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	default:
		cX = H
	}
af:
	m.G0 = b + 32
	return cX
h:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cX = ei
	goto af
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10033(m, l0)
	a = m.M
	goto h
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ad == 0 {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cS {
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cT
	if cT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ae == 0 {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cU {
		goto l
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cV
	if cV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eh == 0 {
		goto i
	}
	cW = m.G1
	Fn10202(m)
	a = m.M
	Fn10022(m, cW+9076, N, cW+1667)
	a = m.M
	goto i
a:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ac == 0 {
		N = d
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cQ {
		N = d
		goto e
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cR
	if cR != 0 {
		N = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	N = d
	goto e
f:
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < cP {
		goto i
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = cP + 1
	goto i
D:
	if 1073741823 < aB {
		goto f
	}
	cN = aB + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cN
	if cN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto f
c:
	if f == 0 {
		goto f
	}
	d6 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[304])))
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(d7)+64))
	if cC != 0 {
		goto ag
	}
	d8 = m.Env.PyObject_Call(m, f, cB, int32(0))
	a = m.M
	B = d8
E:
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cE {
		goto F
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cF
	if cF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	cG = 598
	if B == 0 {
		d = cG
		goto a
	}
	cH = Fn10201(m, l0, B, b+28)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cI {
		goto G
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cJ
	if cJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	if cH == 1 {
		goto ah
	}
	if cH != 0 {
		d = cG
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(cK)))
	aA = cK
	aB = ef
	goto D
H:
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	f = cz
	goto c
ai:
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if X == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cl
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Y == cl {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto n
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	if cn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = co
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Z == co {
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cq
	if cq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = L
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cs
	if aa == cs {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ct {
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cu
	if cu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
p:
	if t == 0 {
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cv {
		goto q
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cw
	if cw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if u == 0 {
		f = F
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cx {
		f = F
		goto c
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cy
	if cy != 0 {
		f = F
		goto c
	}
	cz = F
	cA = u
	goto H
d:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	V = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = G
	if V == 0 {
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cd {
		goto r
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ce
	if ce != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	if n == 0 {
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto s
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	W = 598
	if o == 0 {
		d = W
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		d = W
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		d = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = W
	goto a
t:
	dX = m.G31
	if k == dX {
		goto I
	}
	dY = m.G30
	if k == dY {
		goto I
	}
	dZ = m.G5
	if k != dZ {
		goto aj
	}
I:
	d0 = m.G31
	ay = base.B2i32(k == d0)
ak:
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto J
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if ay < 0 {
		G = L
		n = t
		o = u
		goto d
	}
	if ay != 0 {
		goto ai
	}
	d2 = m.Env.PyThreadState_Get(m)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10050(m, d2, d3, d4, d5)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	G = L
	n = t
	o = u
	goto d
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if T == 0 {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bU {
		goto u
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bV
	if bV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
u:
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if U == 0 {
		goto v
	}
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bW {
		goto v
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bX
	if bX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	bY = m.G1
	Fn10022(m, bY+9054, s, bY+1667)
	a = m.M
	Fn10204(m, l1, b+20, b+16, b+24)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dK
	E = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if E == 0 {
		G = h
		n = i
		o = j
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dL)+64))
	if bZ != 0 {
		goto al
	}
	dM = m.Env.PyObject_Call(m, e, E, int32(0))
	a = m.M
	A = dM
K:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto L
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	if A == 0 {
		G = h
		n = i
		o = j
		goto d
	}
	b5 = Fn10201(m, l0, A, b+28)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b6 {
		goto N
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	if b5 == 1 {
		goto am
	}
	if b5 != 0 {
		G = h
		n = i
		o = j
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b8
	k = dT
	L = h
	F = b8
	t = i
	u = j
	goto t
O:
	du = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[305])))
	dv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if br == 0 {
		goto an
	}
	dw = m.T0[br].(func(*base.Module, int32, int32) int32)(m, l, bq)
	a = m.M
	r = dw
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if r == 0 {
		goto ap
	}
	if 1073741823 < S {
		goto P
	}
	bs = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bt
	dy = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[306])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dz)+76))
	if bv == bt {
		goto aq
	}
	dA = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, au, bu, r)
	a = m.M
	bw = dA
ar:
	if 0 <= bw {
		goto as
	}
	s = 599
	goto b
w:
	d = 598
	goto a
at:
	ds = m.G4
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	m.Env.PyErr_SetObject(m, dt, aG)
	a = m.M
	goto w
g:
	at = 598
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		d = at
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	if bp != 0 {
		d = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = at
	goto a
au:
	dq = m.G4
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.Env.PyErr_SetObject(m, dr, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	z = q
	goto g
ae:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	if l2 == 0 {
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bm {
		goto f
	}
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bn
	aA = l2
	aB = bn
	goto D
ad:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = af
	do = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = af
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = af
	as = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = do
	if l2 == 0 {
		G = aq
		n = ar
		o = as
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bl {
		k = l2
		L = aq
		F = bk
		t = ar
		u = as
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bl + 1
	k = l2
	L = aq
	F = bk
	t = ar
	u = as
	goto t
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bb {
		goto Q
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bc
	if bc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	am = df
av:
	y = *(*int32)(unsafe.Add(a, uint32(am)))
	if y == 0 {
		goto aw
	}
	dg = m.G5
	if y != dg {
		goto ax
	}
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if bd != 0 {
		am = bd
		goto av
	}
	an = 0
	h = an
	i = an
	j = an
ay:
	bg = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[307])))
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[308])))
	dj = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, di, ap, dj)
	a = m.M
	if J == 0 {
		goto az
	}
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bh + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	l = J
	goto O
R:
	if 1073741823 < ak {
		e = R
		goto j
	}
	ba = ak + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ba
	if ba != 0 {
		e = R
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = R
	goto j
ac:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	de = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = de
	if l2 == 0 {
		z = ai
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a8 {
		e = ai
		goto j
	}
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = a9
	aj = l2
	ak = a9
	R = ai
	goto R
ab:
	c0 = m.G5
	if l2 == c0 {
		goto aB
	}
	aC = 592
	if l2 == 0 {
		d = aC
		goto a
	}
	c1 = m.G1
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.Env.PyErr_SetString(m, c3, c1+77816)
	a = m.M
	d = aC
	goto a
aB:
	c4 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[309])))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if aE == 0 {
		goto aC
	}
	c6 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, ag, aD)
	a = m.M
	p = c6
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p != 0 {
		goto aE
	}
	N = 598
	goto e
aC:
	c7 = m.Env.PyObject_GetAttr(m, ag, aD)
	a = m.M
	p = c7
	goto aD
aE:
	c8 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[310])))
	v = m.Env.X_PyType_Lookup(m, aF, aG)
	a = m.M
	if v == 0 {
		goto at
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(c9)+136))
	if aH != 0 {
		goto aF
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		q = v
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aI + 1
	q = v
S:
	da = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[311])))
	w = m.Env.X_PyType_Lookup(m, aK, aL)
	a = m.M
	if w == 0 {
		goto au
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+136))
	if aN != 0 {
		goto aG
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	x = w
	aP = aM
aI:
	dc = m.G43
	if aP == dc {
		goto aJ
	}
	I = x
	C = 0
	aU = b + 8
	aV = -2147483648
aK:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = Fn10021(m, I, aU, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	if C == aW {
		goto x
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto x
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aZ {
		goto T
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a0
	if a0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	if D == a1 {
		z = q
		goto g
	}
	a2 = Fn10201(m, l0, D, b+28)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto U
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if a2 == 1 {
		goto aL
	}
	if a2 != 0 {
		z = q
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(a5)))
	aj = a5
	ak = dd
	R = q
	goto R
aF:
	aJ = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, v, p, aF)
	a = m.M
	if aJ == 0 {
		goto w
	}
	q = aJ
	goto S
aG:
	O = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, w, p, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	if O == 0 {
		z = q
		goto g
	}
	db = *(*int32)(unsafe.Add(a, uint32(O)+4))
	x = O
	aP = db
	goto aI
aJ:
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aQ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aQ + 1
aM:
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aR {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aR + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto V
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	I = P
	C = ah
	aU = b + 4
	aV = 1
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a6 {
		goto y
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a7
	if a7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
ax:
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < be {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = be + 1
aO:
	ao = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bf {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bf + 1
aP:
	dh = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	h = y
	i = ao
	j = dh
	goto ay
az:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto W
	}
	dk = m.G11
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, bi, dl)
	a = m.M
	if dm != 0 {
		goto aQ
	}
	s = 599
	goto b
W:
	bj = Fn10029(m, ap)
	a = m.M
	if bj != 0 {
		l = bj
		goto O
	}
	s = 599
	goto b
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
an:
	dx = m.Env.PyObject_GetAttr(m, l, bq)
	a = m.M
	r = dx
	goto ao
ap:
	ax = 599
	if 1073741823 < S {
		s = ax
		goto b
	}
	bT = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		s = ax
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	s = ax
	goto b
aq:
	dB = m.Env.PyObject_SetAttr(m, au, bu, r)
	a = m.M
	bw = dB
	goto ar
as:
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		goto X
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bz
	dC = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[309])))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bB == bz {
		goto aR
	}
	dE = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, av, bA)
	a = m.M
	g = dE
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	bC = 600
	if g == 0 {
		s = bC
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bD + 1
aT:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	K = m.Env.PyObject_VectorcallMethod(m, dH, b+4, int32(-2147483647), bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if bF < 1073741824 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
z:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	if K == bJ {
		s = bC
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		goto Y
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bL
	if bL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Y:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bM
	if i == bM {
		goto A
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bN {
		goto A
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bO
	if bO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if h == 0 {
		goto B
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		goto B
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if j == 0 {
		f = e
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		f = e
		goto c
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS == 0 {
		cz = e
		cA = j
		goto H
	}
	f = e
	goto c
aR:
	dF = m.Env.PyObject_GetAttr(m, av, bA)
	a = m.M
	g = dF
	goto aS
aU:
	aw = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bH = aw
aW:
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	if bI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto z
aV:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto z
	}
	bH = bG
	goto aW
al:
	dN = m.G1
	dO = m.Env.Py_EnterRecursiveCall(m, dN+19140)
	a = m.M
	if dO != 0 {
		goto Z
	}
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, e, E, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b0 != 0 {
		A = b0
		goto K
	}
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP != 0 {
		goto Z
	}
	dQ = m.G1
	dR = m.G12
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	m.Env.PyErr_SetString(m, dS, dQ+55227)
	a = m.M
Z:
	A = 0
	goto K
am:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b9
	dU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dV
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b9
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	dW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dW
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto h
aj:
	d1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	ay = d1
	goto ak
ag:
	d9 = m.G1
	ea = m.Env.Py_EnterRecursiveCall(m, d9+19140)
	a = m.M
	if ea != 0 {
		goto aa
	}
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, f, cB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cD != 0 {
		B = cD
		goto E
	}
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb != 0 {
		goto aa
	}
	ec = m.G1
	ed = m.G12
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetString(m, ee, ec+55227)
	a = m.M
aa:
	B = 0
	goto E
ah:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		goto C
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM
	if cM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto h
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
	Fn10781(m, c4+4864, c, c4+884)
	a = m.M
	goto c
e:
	dh = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[313])))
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
	m.Env.PyErr_SetString(m, db, c9+77816)
	a = m.M
	c = aK
	goto a
ad:
	aL = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[314])))
	al = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[315])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[316])))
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
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[317])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[318])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[319])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[320])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[321])))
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
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[322])))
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
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[323])))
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
	cl = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[324])))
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
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[325])))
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
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[326])))
	q = Fn10785(m, eh)
	a = m.M
	if q == 0 {
		cU = 0
		goto G
	}
	ei = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[327])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[328])))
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
	v = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[329])))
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
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[330])))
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
func Fn11001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10781(m, c4+45582, c, c4+884)
	a = m.M
	goto c
e:
	dh = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[313])))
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
	aj = 419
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
	c = 432
	goto a
V:
	c8 = m.G5
	if l2 == c8 {
		goto ad
	}
	aK = 413
	if l2 == 0 {
		c = aK
		goto a
	}
	c9 = m.G1
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	m.Env.PyErr_SetString(m, db, c9+77816)
	a = m.M
	c = aK
	goto a
ad:
	aL = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[314])))
	al = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[315])))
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
	c = 419
	goto a
v:
	aO = Fn10802(m, al)
	a = m.M
	if aO != 0 {
		n = aO
		goto e
	}
	c = 419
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
	c = 419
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
	a7 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[316])))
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
	I = 420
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
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[317])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[318])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	S = 421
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
	cX = 431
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
	aI = 429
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
	dK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dK
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[331])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[321])))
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
	c = 426
	goto a
aB:
	dN = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	e = dN
	goto aC
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b2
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
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[322])))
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
	c = 427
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
	aa = 423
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
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aD
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cg {
		ch = aD
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = d2
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[323])))
	ac = m.Env.PyObject_VectorcallMethod(m, d4, b, int32(-2147483646), int32(0))
	a = m.M
	Fn10759(m, ab)
	a = m.M
	if ac == 0 {
		c = 428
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
	cl = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[332])))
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
	ea = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eb
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	ed = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ed
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[325])))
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
	c = 429
	goto a
aX:
	d9 = m.Env.PyObject_GetAttr(m, ad, cl)
	a = m.M
	E = d9
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cn
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cq + 1
a0:
	cr = 0
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[326])))
	q = Fn10785(m, eh)
	a = m.M
	if q == 0 {
		cU = 0
		goto G
	}
	ei = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[327])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[328])))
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
	es = *(*int32)(unsafe.Add(a, uint32(d)+12))
	et = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = es
	eu = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[329])))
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
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[330])))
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
		c = 430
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
	ex = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = Fn10981(m, l0, ex, b+28)
	a = m.M
	if cP == 1 {
		goto bc
	}
	if cP == 0 {
		goto c
	}
	c = 432
	goto a
bc:
	Fn10820(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto u
}
func Fn11004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10781(m, c4+52030, c, c4+884)
	a = m.M
	goto c
e:
	dh = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[313])))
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
	aj = 459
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
	c = 472
	goto a
V:
	c8 = m.G5
	if l2 == c8 {
		goto ad
	}
	aK = 451
	if l2 == 0 {
		c = aK
		goto a
	}
	c9 = m.G1
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	m.Env.PyErr_SetString(m, db, c9+77816)
	a = m.M
	c = aK
	goto a
ad:
	aL = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[314])))
	al = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[315])))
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
	c = 459
	goto a
v:
	aO = Fn10802(m, al)
	a = m.M
	if aO != 0 {
		n = aO
		goto e
	}
	c = 459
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
	c = 459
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
	a7 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[316])))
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
	I = 460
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
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[317])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[318])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	S = 461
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
	cX = 471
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
	aI = 469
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
	dK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dK
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[333])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[321])))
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
	c = 466
	goto a
aB:
	dN = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	e = dN
	goto aC
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b2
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
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[322])))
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
	c = 467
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
	aa = 463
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
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aD
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cg {
		ch = aD
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = d2
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[323])))
	ac = m.Env.PyObject_VectorcallMethod(m, d4, b, int32(-2147483646), int32(0))
	a = m.M
	Fn10759(m, ab)
	a = m.M
	if ac == 0 {
		c = 468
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
	cl = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[334])))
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
	ea = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eb
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	ed = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ed
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[325])))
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
	c = 469
	goto a
aX:
	d9 = m.Env.PyObject_GetAttr(m, ad, cl)
	a = m.M
	E = d9
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cn
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cq + 1
a0:
	cr = 0
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[326])))
	q = Fn10785(m, eh)
	a = m.M
	if q == 0 {
		cU = 0
		goto G
	}
	ei = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[327])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[328])))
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
	es = *(*int32)(unsafe.Add(a, uint32(d)+12))
	et = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = es
	eu = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[329])))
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
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[330])))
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
		c = 470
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
	ex = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = Fn10981(m, l0, ex, b+28)
	a = m.M
	if cP == 1 {
		goto bc
	}
	if cP == 0 {
		goto c
	}
	c = 472
	goto a
bc:
	Fn10820(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto u
}
func Fn11019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, c6, b, d, c7, c8, aK, c9, da, db, aL, dc, al, dd, G, aM int32
	var aN, de, df, dg, aO, aP, n, dh, aQ, di, aR, dj, dk, o, aS, aT int32
	var aU, dl, dm, am, an, aV, aW, aX, aY, H, z, aZ, a0, dn, Q, a1 int32
	var a2, a3, a4, a5, a6, do, a7, ao, dp, a8, dq, dr, i, I, ds, dt int32
	var du, dv, a9, ba, bb, bc, A, bd, be, dw, dx, k, bf, bg, dy, bh int32
	var bi, dz, dA, dB, dC, bj, R, bk, bl, bm, dD, dE, S, dF, dG, J int32
	var ap, bn, bo, dH, aq, r, dI, bp, ar, bq, as, br, dJ, T, f, g int32
	var B, bs, dK, dL, bt, bu, bv, U, bw, bx, by, V, bz, bA, bB, bC int32
	var bD, bE, bF, dM, e, dN, s, dO, j, dP, dQ, dR, K, at, au, bG int32
	var bH, av, aw, bI, ax, dS, ay, bJ, dT, bK, az, bL, aA, aB, bM, bN int32
	var aC, bO, dU, h, W, dV, dW, bP, X, bQ, bR, bS, bT, Y, bU, bV int32
	var bW, bX, bY, bZ, C, b0, b1, dX, dY, b2, b3, b4, b5, Z, b6, b7 int32
	var b8, b9, aa, ca, cb, D, cc, cd, dZ, d0, aD, ce, cf, ab, cg, d1 int32
	var ch, d2, d3, ac, ci, cj, p, ck, d4, ad, d5, cl, d6, cm, d7, d8 int32
	var E, d9, ea, eb, ec, ed, ee, ef, cn, co, cp, t, cq, cr, eg, eh int32
	var q, ei, cs, ej, ct, ek, el, l, cu, cv, em, cw, aE, en, cx, eo int32
	var ep, u, eq, er, aF, aG, cy, cz, cA, cB, ae, F, cC, cD, es, et int32
	var eu, v, cE, L, cF, cG, cH, cI, cJ, cK, aH, ev, ew, af, cL, cM int32
	var cN, cO, ex, cP, ag, cQ, cR, aI, cS, cT, cU, N, O, P, cV, cW int32
	var cX, ah, ai, aj, ak, cY, cZ, w, x, y, c0, c1, c2, c3, c, ey int32
	var c4, ez, c5 int32
	var eA float64
	var eB int64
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
	Fn10781(m, c4+46059, c, c4+884)
	a = m.M
	goto c
e:
	dh = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[313])))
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
	aj = 593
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
	c = 609
	goto a
V:
	c8 = m.G5
	if l2 == c8 {
		goto ad
	}
	aK = 587
	if l2 == 0 {
		c = aK
		goto a
	}
	c9 = m.G1
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	m.Env.PyErr_SetString(m, db, c9+77816)
	a = m.M
	c = aK
	goto a
ad:
	aL = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[314])))
	al = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[315])))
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
	c = 593
	goto a
v:
	aO = Fn10802(m, al)
	a = m.M
	if aO != 0 {
		n = aO
		goto e
	}
	c = 593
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
	dn = *(*int32)(unsafe.Add(a, uint32(d)+32))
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
	c = 593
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
	a7 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[316])))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if a8 == 0 {
		goto am
	}
	dq = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, ao, a7)
	a = m.M
	i = dq
an:
	I = 594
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
	A = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bd + 1
aq:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[317])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[318])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	S = 595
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
	cX = 608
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
	aI = 605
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
	B = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bs + 1
ax:
	eB = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(eB, int64(32))
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	bt = m.Env.PyObject_VectorcallMethod(m, dL, b, int32(-2147483645), int32(0))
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
	dN = m.G80
	s = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = m.G79
	if e == s {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(dO)))
	if e == j {
		goto m
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+84))
	if -1 < dQ {
		goto J
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if dR&64 == 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b0 + 1
aJ:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	b2 = m.Env.PyObject_VectorcallMethod(m, dY, b, int32(-2147483647), b1)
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
	c = 601
	goto a
aB:
	dM = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	e = dM
	goto aC
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b2
	D = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cc + 1
aL:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	aD = m.Env.PyObject_VectorcallMethod(m, d0, b, int32(-2147483647), cd)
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
	c = 602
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
	aa = 597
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
	dV = m.Env.PyErr_GivenExceptionMatches(m, e, s)
	a = m.M
	if dV != 0 {
		goto m
	}
	dW = m.Env.PyErr_GivenExceptionMatches(m, e, j)
	a = m.M
	bP = dW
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
	dS = m.G14
	if s == dS {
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
	dT = m.G14
	W = base.B2i32(j == dT)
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
	dU = m.G14
	h = base.B2i32(j == dU)
	goto b
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aD
	ab = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cg {
		ch = aD
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ch = d1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[323])))
	ac = m.Env.PyObject_VectorcallMethod(m, d3, b, int32(-2147483646), int32(0))
	a = m.M
	Fn10759(m, ab)
	a = m.M
	if ac == 0 {
		c = 603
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
	p = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ck {
		ad = p
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ck + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ad = d4
aW:
	d5 = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[336])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if cm == 0 {
		goto aX
	}
	d7 = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, ad, cl)
	a = m.M
	E = d7
aY:
	if E == 0 {
		goto as
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ec
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	ed = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ed
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[337])))
	cn = m.Env.PyObject_VectorcallMethod(m, ef, b, int32(-2147483641), int32(0))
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
	c = 605
	goto a
aX:
	d8 = m.Env.PyObject_GetAttr(m, ad, cl)
	a = m.M
	E = d8
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cn
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cq + 1
a0:
	cr = 0
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[326])))
	q = Fn10785(m, eh)
	a = m.M
	if q == 0 {
		cU = 0
		goto G
	}
	ei = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[327])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[338])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+28))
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
	es = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = es
	et = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = et
	eu = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[329])))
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
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[330])))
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
		c = 607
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
	ex = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cP = Fn10981(m, l0, ex, b+28)
	a = m.M
	if cP == 1 {
		goto bc
	}
	if cP == 0 {
		goto c
	}
	c = 609
	goto a
bc:
	Fn10820(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto u
}
func Fn11030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, cZ, b, c, c0, c1, aK, c2, c3, c4, c5, aL, at, c6, aM, c7 int32
	var c8, g, c9, aN, au, da, aO, db, dc, h, dd, aP, aQ, aR, aS, t int32
	var aT, aU, de, df, aV, aW, aX, u, aY, aZ, dg, dh, U, a0, a1, a2 int32
	var a3, v, a4, a5, di, dj, E, a6, a7, a8, a9, ba, bb, av, bc, bd int32
	var V, be, bf, bg, aw, ax, bh, bi, l, bj, dk, bk, ay, dl, bl, dm int32
	var dn, p, do, dp, dq, q, bm, dr, ds, F, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, dt, W, bw, bx, az, w, by, bz, du, dv, X, bA, bB int32
	var bC, bD, G, dw, dx, dy, dz, bE, bF, x, bG, bH, dA, dB, Y, bI int32
	var bJ, bK, bL, dC, bM, aA, dD, bN, dE, dF, n, dG, bO, aB, dH, bP int32
	var dI, dJ, r, dK, dL, bQ, bR, bS, bT, bU, y, z, f, Z, bV, bW int32
	var bX, bY, bZ, i, aC, dM, b0, b1, aD, b2, H, b3, aE, b4, j, k int32
	var aF, A, b5, aa, dN, dO, ab, b6, b7, b8, b9, I, dP, dQ, dR, dS int32
	var ca, cb, cc, B, cd, aG, dT, dU, ac, ce, cf, cg, ch, dV, ci, aH int32
	var dW, cj, dX, dY, o, aI, dZ, ck, aJ, d0, cl, d1, d2, s, d3, d4 int32
	var cm, cn, co, cp, cq, ad, cr, cs, ct, cu, cv, cw, C, ae, af, d5 int32
	var d6, ag, cx, cy, cz, cA, ah, cB, cC, cD, J, K, L, cE, ai, cF int32
	var cG, cH, cI, cJ, cK, aj, cL, cM, cN, ak, cO, cP, cQ, al, cR, cS int32
	var N, O, P, Q, am, an, ao, ap, cT, cU, R, S, T, aq, ar, as int32
	var cV, cW, d, e, d7, cX, d8, cY int32
	var d9 int64
	_ = d6
	D = 0
	cZ = m.G0
	b = cZ - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c0 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	default:
		cY = D
	}
ai:
	m.G0 = b + 48
	return cY
g:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cY = d8
	goto ai
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10810(m, l0)
	a = m.M
	goto g
a:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if d7 == 0 {
		goto h
	}
	cX = m.G1
	Fn10982(m)
	a = m.M
	Fn10781(m, cX+68145, e, cX+884)
	a = m.M
	goto h
B:
	cV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cV {
		d = aq
		e = ar
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cW
	if cW != 0 {
		d = aq
		e = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	d = aq
	e = ar
	goto a
b:
	if T == 0 {
		d = R
		e = S
		goto a
	}
	aq = R
	ar = S
	as = T
	goto B
C:
	cT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cT {
		R = am
		S = ao
		T = ap
		goto b
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cU
	if cU != 0 {
		R = am
		S = ao
		T = ap
		goto b
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	R = am
	S = ao
	T = ap
	goto b
c:
	if O == 0 {
		R = N
		S = P
		T = Q
		goto b
	}
	am = N
	an = O
	ao = P
	ap = Q
	goto C
i:
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	if z == Z {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	if y == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+92))
	i = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aC
	if i == aC {
		goto aj
	}
	dM = m.G5
	if i != dM {
		goto ak
	}
aj:
	if i == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	b4 = 0
	j = b4
	k = b4
	aF = aC
al:
	Fn10782(m, f, b+40, b+36, b+32)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = b5 + 1
am:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	ab = m.Env.PyObject_VectorcallMethod(m, dO, b, int32(-2147483647), aa)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b6 {
		goto D
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	if ab != 0 {
		goto an
	}
	cD = 744
ao:
	J = 0
	K = cD
	L = aa
d:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aF
	if ai == 0 {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cF {
		goto m
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cG
	if cG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cI
	if cI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cJ {
		goto o
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cK
	if cK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aj == 0 {
		goto p
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cL {
		goto p
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cM
	if cM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
p:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cN
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ak == cN {
		goto q
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cO {
		goto q
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cP
	if cP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cQ
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if al == cQ {
		goto r
	}
	cR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cR {
		goto r
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cS
	if cS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	N = f
	O = J
	P = K
	Q = L
	goto c
s:
	bU = 0
	y = bU
	z = bU
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = by + 1
ap:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	X = m.Env.PyObject_VectorcallMethod(m, dv, b, int32(-2147483647), bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if X != 0 {
		goto aq
	}
	d = l1
	e = 744
	goto a
F:
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bj + 1
ar:
	dk = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[342])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dl = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bl == 0 {
		goto as
	}
	dm = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, ay, bk)
	a = m.M
	p = dm
at:
	if p != 0 {
		goto au
	}
	y = 0
	z = l
	goto i
G:
	aw = 0
	ax = 736
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		N = l1
		O = h
		P = ax
		Q = aw
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		N = l1
		O = h
		P = ax
		Q = aw
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	N = l1
	O = h
	P = ax
	Q = aw
	goto c
ah:
	if l2 == 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bg {
		az = l2
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bg + 1
	az = l2
	goto t
ag:
	if l2 != 0 {
		goto F
	}
	d = l1
	e = 739
	goto a
af:
	c1 = m.G5
	if l2 == c1 {
		goto av
	}
	aK = 735
	if l2 == 0 {
		d = l1
		e = aK
		goto a
	}
	c2 = m.G1
	c3 = m.G10
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	m.Env.PyErr_SetString(m, c4, c2+77816)
	a = m.M
	d = l1
	e = aK
	goto a
av:
	c5 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[339])))
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aM == 0 {
		goto aw
	}
	c7 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, at, aL)
	a = m.M
	g = c7
ax:
	if g != 0 {
		goto ay
	}
	d = l1
	e = 736
	goto a
aw:
	c8 = m.Env.PyObject_GetAttr(m, at, aL)
	a = m.M
	g = c8
	goto ax
ay:
	c9 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[340])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	da = *(*int32)(unsafe.Add(a, uint32(au)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if aO == 0 {
		goto az
	}
	db = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, au, aN)
	a = m.M
	h = db
aA:
	if h == 0 {
		goto G
	}
	dd = m.Env.PyObject_DelItem(m, g, h)
	a = m.M
	if dd < 0 {
		goto G
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto H
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto I
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aT + 1
aB:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	aV = m.Env.PyObject_VectorcallMethod(m, df, b, int32(-2147483647), aU)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto J
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	if aV != 0 {
		goto aC
	}
	d = l1
	e = 737
	goto a
az:
	dc = m.Env.PyObject_GetAttr(m, au, aN)
	a = m.M
	h = dc
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aV
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aY + 1
aD:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	U = m.Env.PyObject_VectorcallMethod(m, dh, b, int32(-2147483647), aZ)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto K
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if U == 0 {
		d = l1
		e = 738
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a2 {
		goto L
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a3
	if a3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
L:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a4 + 1
aE:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	E = m.Env.PyObject_VectorcallMethod(m, dj, b, int32(-2147483647), a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto M
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	a8 = 739
	if E == 0 {
		d = l1
		e = a8
		goto a
	}
	a9 = Fn10981(m, l0, E, b+44)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto N
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	if a9 == 1 {
		goto aF
	}
	if a9 != 0 {
		d = l1
		e = a8
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bc {
		goto O
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bd
	if bd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto F
aF:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < be {
		goto u
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bf
	if bf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
as:
	dn = m.Env.PyObject_GetAttr(m, ay, bk)
	a = m.M
	p = dn
	goto at
au:
	d9 = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	do = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dp = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = do
	dq = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[346])))
	if q == 0 {
		y = p
		z = l
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bm + 1
aG:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[347])))
	F = m.Env.PyObject_VectorcallMethod(m, ds, b, int32(-2147483643), q)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bn {
		goto P
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	if bo != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto Q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	if F == 0 {
		goto s
	}
	bt = Fn10981(m, l0, F, b+44)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		goto S
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	if bt == 1 {
		goto aH
	}
	if bt != 0 {
		goto s
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	az = dt
	goto t
aH:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bw {
		goto v
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bx
	if bx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto g
aq:
	bC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dw = m.G31
	if G == dw {
		goto U
	}
	dx = m.G30
	if G == dx {
		goto U
	}
	dy = m.G5
	if G != dy {
		goto aI
	}
U:
	dz = m.G31
	bF = base.B2i32(G == dz)
aJ:
	if bF == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bG {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bG + 1
aK:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Y = m.Env.PyObject_VectorcallMethod(m, dB, b, int32(-2147483647), bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto V
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ
	if bJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	if Y != 0 {
		goto aL
	}
	d = l1
	e = 746
	goto a
aI:
	bE = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if 0 <= bE {
		bF = bE
		goto aJ
	}
	d = l1
	e = 745
	goto a
e:
	dC = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[339])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bN == 0 {
		goto aM
	}
	dE = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, aA, bM)
	a = m.M
	n = dE
aN:
	if n != 0 {
		goto aO
	}
	d = l1
	e = 747
	goto a
aL:
	bK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bK {
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	if bL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto e
aM:
	dF = m.Env.PyObject_GetAttr(m, aA, bM)
	a = m.M
	n = dF
	goto aN
aO:
	dG = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[340])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dH = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bP == 0 {
		goto aP
	}
	dI = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, aB, bO)
	a = m.M
	r = dI
aQ:
	if r != 0 {
		goto aR
	}
	aq = l1
	ar = 747
	as = n
	goto B
aP:
	dJ = m.Env.PyObject_GetAttr(m, aB, bO)
	a = m.M
	r = dJ
	goto aQ
aR:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dL = m.Env.PyObject_SetItem(m, n, r, dK)
	a = m.M
	if !(0 <= dL) {
		am = l1
		an = r
		ao = 747
		ap = n
		goto C
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto W
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bS {
		goto X
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bT
	if bT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	goto h
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b2 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b2 + 1
aS:
	H = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if H != 0 {
		goto aT
	}
	aE = 0
Y:
	j = aE
	k = aD
	aF = i
	goto al
aT:
	b3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b3 {
		aE = H
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b3 + 1
	aE = H
	goto Y
an:
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto Z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dP = m.G31
	if I == dP {
		goto aa
	}
	dQ = m.G30
	if I == dQ {
		goto aa
	}
	dR = m.G5
	if I != dR {
		goto aU
	}
aa:
	dS = m.G31
	cc = base.B2i32(I == dS)
aV:
	if cc == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cd {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cd + 1
aW:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	ac = m.Env.PyObject_VectorcallMethod(m, dU, b, int32(-2147483647), aG)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto ab
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	if ac != 0 {
		goto aX
	}
	J = aG
	K = 746
	L = 0
	goto d
aU:
	ca = 0
	cb = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if ca <= cb {
		cc = cb
		goto aV
	}
	J = ca
	K = 745
	L = 0
	goto d
f:
	dV = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[339])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dW = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if cj == 0 {
		goto aY
	}
	dX = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, aH, ci)
	a = m.M
	o = dX
aZ:
	aI = 747
	if o == 0 {
		cD = aI
		goto ao
	}
	dZ = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[340])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d0 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if cl == 0 {
		goto a0
	}
	d1 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, aJ, ck)
	a = m.M
	s = d1
a1:
	if s == 0 {
		J = o
		K = aI
		L = aa
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d4 = m.Env.PyObject_SetItem(m, o, s, d3)
	a = m.M
	if 0 <= d4 {
		goto a2
	}
	J = o
	K = aI
	L = s
	goto d
aX:
	cg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cg {
		goto f
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch
	if ch != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto f
aY:
	dY = m.Env.PyObject_GetAttr(m, aH, ci)
	a = m.M
	o = dY
	goto aZ
a0:
	d2 = m.Env.PyObject_GetAttr(m, aJ, ck)
	a = m.M
	s = d2
	goto a1
a2:
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cm {
		goto ac
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cn
	if cn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < co {
		goto ad
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cp
	if cp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	cq = *(*int32)(unsafe.Add(a, uint32(f)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aF
	if ad == 0 {
		goto w
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	if k == 0 {
		goto x
	}
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ct {
		goto x
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cu
	if cu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if j == 0 {
		goto y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cv {
		goto y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cw
	if cw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	af = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if af == 0 {
		goto ae
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if d5 == C {
		goto ae
	}
	d6 = m.Env.PyException_SetTraceback(m, af, C)
	a = m.M
ae:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = af
	if ag == 0 {
		goto z
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		goto z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy
	if cy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	if ae == 0 {
		goto A
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto A
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	ah = 741
	if C == 0 {
		d = f
		e = ah
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cB {
		d = f
		e = ah
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cC
	if cC != 0 {
		d = f
		e = ah
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = f
	e = ah
	goto a
}
func Fn12576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, cO, b, cP, ao, ap, aK, aq, cQ, cR, s, X, cS, cT, cU, Y int32
	var aL, c, t, cV, cW, cX, Z, cY, cZ, c0, aM, aN, aO, aP, aQ, aa int32
	var ar, c1, c2, c3, aR, aS, c4, c5, g, aT, aU, aV, aW, K, c6, c7 int32
	var ab, aX, as, aY, aZ, a0, a1, a2, a3, c8, at, c9, L, a4, a5, da int32
	var db, dc, a6, n, dd, a7, de, a8, df, dg, o, au, a9, ba, dh, di int32
	var av, aw, bb, bc, bd, be, bf, A, N, bg, ax, l, bh, bi, bj, bk int32
	var ay, dj, dk, dl, dm, bl, bm, bn, bo, bp, dn, ac, do, ad, dp, dq int32
	var f, dr, ds, dt, bq, br, bs, du, az, p, bt, O, h, dv, aA, aB int32
	var P, bu, dw, B, bv, bw, bx, by, dx, dy, ae, bz, bA, bB, bC, bD int32
	var dz, af, bE, bF, dA, dB, i, dC, dD, dE, dF, bG, bH, bI, bJ, bK int32
	var bL, dG, aC, dH, Q, bM, bN, dI, dJ, dK, bO, q, dL, bP, dM, bQ int32
	var dN, dO, j, bR, bS, bT, dP, aD, aE, ag, dQ, dR, dS, bU, r, bV int32
	var dT, dU, dV, bW, C, bX, bY, dW, dX, aF, aG, bZ, b0, b1, b2, u int32
	var D, b3, b4, dY, dZ, d0, v, b5, ah, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, d1, ch, d2, ci, d3, d4, k, cj, ck, aH, d5, d6 int32
	var ai, cl, aI, cm, cn, co, cp, cq, cr, cs, ct, w, cu, cv, cw, cx int32
	var R, E, S, T, U, cy, cz, aj, ak, al, am, cA, cB, x, y, z int32
	var cC, cD, V, cE, cF, F, G, H, cG, cH, d, e, cI, I, J, cJ int32
	var cK, an, cL, cM, cN, W int32
	var d7 int64
	_, _ = cU, c0
	aJ = 0
	cO = m.G0
	b = cO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	cP = m.G1
	d7 = *(*int64)(unsafe.Add(a, uint32(cP)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d7
	if l3 == aJ {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto b
	}
	if ao == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 73654
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 122975
	cY = m.G10
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, Z+122397, b)
	a = m.M
b:
	cN = m.G1
	Fn12445(m, cN+73389, 70, cN+854)
	a = m.M
	W = 0
d:
	m.G0 = b + 96
	return W
g:
	if I == 0 {
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cJ {
		goto h
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cK
	if cK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an == 0 {
		W = J
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cL {
		W = J
		goto d
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cM
	if cM != 0 {
		W = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	W = J
	goto d
a:
	cI = m.G1
	Fn12445(m, cI+73389, e, cI+854)
	a = m.M
	I = d
	J = 0
	goto g
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aO + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aP = b + 68
	aQ = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[350])))
	ar = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[351])))
	if ar != c1 {
		goto aa
	}
	aR = 24
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(aa+aR)))
	if aS == 0 {
		goto t
	}
	c4 = m.T0[aS].(func(*base.Module, int32, int32, int32, int32) int32)(m, aa, aP, -2147483646, 0)
	a = m.M
	g = c4
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	aV = 71
	if g != 0 {
		goto ad
	}
	d = 0
	e = aV
	goto a
ae:
	if s == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto Y
	}
	cV = m.G1
	cW = m.G6
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	m.Env.PyErr_SetString(m, cX, cV+54429)
	a = m.M
	d = 0
	e = 71
	goto a
r:
	if l2 != 1 {
		goto X
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	c = Y
	goto i
s:
	aq = 0
	cQ = m.G1
	cR = Fn12564(m, l3, l1+l2<<2, b+64, aq, b+60, l2, ao, cQ+73654, aq)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cR < aq {
		goto ae
	}
	if l2 != 0 {
		c = s
		goto i
	}
	if s != 0 {
		c = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 73654
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 122975
	cS = m.G10
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, X+122397, b+32)
	a = m.M
	goto b
W:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aK + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	goto s
t:
	c5 = m.Env.PyObject_VectorcallDict(m, aa, aP, int32(-2147483646), int32(0))
	a = m.M
	g = c5
	goto ac
aa:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+85)))
	if c2&8 == 0 {
		goto t
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	aR = c3
	goto ab
ad:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aW + 1
ah:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ab = m.Env.PyObject_VectorcallMethod(m, c7, b+64, int32(-2147483647), K)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto j
	}
	as = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		aZ = as
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY
ai:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if ab == 0 {
		d = K
		e = aV
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a1 {
		goto v
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = a2
	if a2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	a3 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[353])))
	at = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[354])))
	c9 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, c8, at, c9)
	a = m.M
	if L == 0 {
		goto aj
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a4 {
		n = L
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a4 + 1
	n = L
w:
	dd = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[355])))
	de = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if a8 == 0 {
		goto ak
	}
	df = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, n, a7)
	a = m.M
	o = df
al:
	if o != 0 {
		goto am
	}
	au = 0
	R = au
	E = n
	S = au
	T = 72
	U = au
k:
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cz
	if cz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	if S == 0 {
		x = R
		y = T
		z = U
		goto l
	}
	aj = R
	ak = S
	al = T
	am = U
an:
	cA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cA {
		x = aj
		y = al
		z = am
		goto l
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB
	if cB != 0 {
		x = aj
		y = al
		z = am
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	x = aj
	y = al
	z = am
l:
	if z == 0 {
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cC {
		goto m
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cD
	if cD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	V = 0
	if x == V {
		d = V
		e = y
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		d = V
		e = y
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		d = V
		e = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	d = V
	e = y
	goto a
aj:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto y
	}
	da = m.G11
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, a5, db)
	a = m.M
	if dc != 0 {
		goto ao
	}
	d = K
	e = 72
	goto a
y:
	a6 = Fn12448(m, at)
	a = m.M
	if a6 != 0 {
		n = a6
		goto w
	}
	d = K
	e = 72
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ak:
	dg = m.Env.PyObject_GetAttr(m, n, a7)
	a = m.M
	o = dg
	goto al
e:
	cG = *(*int32)(unsafe.Add(a, uint32(F)))
	if cG <= 1073741823 {
		goto ap
	}
	d = G
	e = H
	goto a
z:
	d = 0
	e = 77
	goto a
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	dh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	di = m.G43
	if dh == di {
		goto aq
	}
	bf = b + 68
	A = 0
	N = o
	bg = -2147483648
ar:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	l = Fn12434(m, N, bf, bg, ax)
	a = m.M
	if A == ax {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bj {
		goto B
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bk
	if bk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
B:
	ay = 0
	if l != 0 {
		goto as
	}
	d = ay
	e = 72
	goto a
aq:
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bb + 1
at:
	bc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bc {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bc + 1
au:
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	bf = b + 64
	A = aw
	N = av
	bg = 1
	goto ar
as:
	dj = m.G31
	if l == dj {
		goto D
	}
	dk = m.G30
	if l == dk {
		goto D
	}
	dl = m.G5
	if l != dl {
		goto av
	}
D:
	dm = m.G31
	bn = base.B2i32(l == dm)
aw:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	dn = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[356])))
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bn != 0 {
		goto ax
	}
	if ad == 0 {
		goto ay
	}
	dp = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	f = dp
az:
	if f != 0 {
		goto aA
	}
	d = ay
	e = 73
	goto a
av:
	bl = 0
	bm = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bl <= bm {
		bn = bm
		goto aw
	}
	F = l
	G = bl
	H = 72
	goto e
F:
	cx = 0
	R = aE
	E = j
	S = cx
	T = aD
	U = cx
	goto k
aB:
	R = u
	E = D
	S = 0
	T = aD
	U = C
	goto k
c:
	cu = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if cv <= 1073741823 {
		goto aC
	}
	I = w
	J = cu
	goto g
G:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	w = cs
	goto c
ax:
	if ad == 0 {
		goto aD
	}
	dA = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	i = dA
aE:
	if i != 0 {
		goto aF
	}
	d = ay
	e = 76
	goto a
ay:
	dq = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	f = dq
	goto az
aA:
	dr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ds = m.G20
	if dr != ds {
		goto H
	}
	dt = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if dt == 0 {
		goto H
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if bq <= 1073741823 {
		goto aG
	}
	h = f
f:
	dv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= dv {
		goto aH
	}
	af = 0
aI:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		w = af
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bF
	if bF == 0 {
		cs = af
		ct = h
		goto G
	}
	w = af
	goto c
I:
	if 1073741823 < az {
		goto J
	}
	bt = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		h = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	if O == 1073741823 {
		h = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		h = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = p
	goto f
H:
	bs = m.Env.PySequence_List(m, f)
	a = m.M
	if bs != 0 {
		goto aJ
	}
	F = f
	G = 0
	H = 73
	goto e
aG:
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	az = br
	p = f
	goto I
aJ:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	az = du
	p = bs
	goto I
aH:
	aA = 0
	aB = aA
	P = aA
	bu = aA
aK:
	dw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	B = *(*int32)(unsafe.Add(a, uint32(dw+aB)))
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bv {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bv + 1
aL:
	if P == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ae = m.Env.PyObject_VectorcallMethod(m, dy, b+64, int32(-2147483646), int32(0))
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto K
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if ae != 0 {
		goto aN
	}
	F = h
	G = B
	H = 74
	goto e
aO:
	af = B
	goto aI
aN:
	bB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bB {
		goto L
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bC
	if bC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
L:
	bD = bu + 1
	dz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bD < dz {
		aB = aB + 4
		P = B
		bu = bD
		goto aK
	}
	goto aO
aD:
	dB = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	i = dB
	goto aE
aF:
	dC = m.G31
	if i == dC {
		goto M
	}
	dD = m.G30
	if i == dD {
		goto M
	}
	dE = m.G5
	if i != dE {
		goto aP
	}
M:
	dF = m.G31
	bI = base.B2i32(i == dF)
aQ:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	if bI != 0 {
		goto aR
	}
	w = 0
	goto c
aP:
	bG = 0
	bH = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bG <= bH {
		bI = bH
		goto aQ
	}
	F = i
	G = bG
	H = 76
	goto e
aR:
	bL = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[353])))
	aC = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[358])))
	dH = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dG, aC, dH)
	a = m.M
	if Q == 0 {
		goto aS
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bM {
		q = Q
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bM + 1
	q = Q
O:
	dL = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[359])))
	dM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bQ == 0 {
		goto aT
	}
	dN = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, q, bP)
	a = m.M
	j = dN
aU:
	if j != 0 {
		goto aV
	}
	bR = 0
	aj = bR
	ak = q
	al = 77
	am = bR
	goto an
aS:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aW
	}
	dI = m.G11
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bN, dJ)
	a = m.M
	if dK == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bO = Fn12448(m, aC)
	a = m.M
	if bO == 0 {
		goto z
	}
	q = bO
	goto O
aT:
	dO = m.Env.PyObject_GetAttr(m, q, bP)
	a = m.M
	j = dO
	goto aU
aV:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto P
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	dP = m.G1
	aD = 77
	aE = 0
	ag = m.Env.PyObject_Repr(m, c)
	a = m.M
	if ag == aE {
		goto F
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[360])))
	dR = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dS = m.G17
	if dR == dS {
		r = ag
		goto aX
	}
	bU = Fn12577(m, ag, dQ)
	a = m.M
	if bU == 0 {
		goto F
	}
	r = bU
aX:
	bV = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	dV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	C = Fn12578(m, b+84, dV+81, bW<<25>>31+int32(uint32(bW)>>2)&7)
	a = m.M
	if C == 0 {
		R = aE
		E = j
		S = r
		T = aD
		U = 0
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	dW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dX = m.G43
	if dW == dX {
		goto aY
	}
	u = 0
	D = j
	b3 = b + 64 | 4
	b4 = -2147483646
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	dY = m.G71
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dZ
	d0 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[363])))
	if v == 0 {
		goto aB
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b5 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = b5 + 1
a0:
	ah = m.Env.PyObject_Vectorcall(m, D, b3, b4, v)
	a = m.M
	if u == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	ce = 0
	if ah != 0 {
		goto a1
	}
	d = ce
	e = 77
	goto a
aY:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bZ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bZ + 1
a2:
	b0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b0 + 1
a3:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	u = aG
	D = aF
	b3 = b + 64
	b4 = 3
	goto aZ
a1:
	cf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	d1 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[356])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if ci == 0 {
		goto a4
	}
	d3 = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, c, ch)
	a = m.M
	k = d3
a5:
	cj = 82
	if k == 0 {
		d = ce
		e = cj
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ck + 1
a6:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ai = m.Env.PyObject_VectorcallMethod(m, d6, b+64, int32(-2147483647), aH)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto q
	}
	aI = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		cn = aI
		goto a7
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto q
	}
	cn = cm
a7:
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = co
	if co != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if ai == 0 {
		d = aH
		e = cj
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cp <= 1073741823 {
		goto a8
	}
	w = 0
	goto c
a4:
	d4 = m.Env.PyObject_GetAttr(m, c, ch)
	a = m.M
	k = d4
	goto a5
a8:
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cq
	cr = 0
	if cq != 0 {
		w = cr
		goto c
	}
	cs = cr
	ct = ai
	goto G
aC:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv + 1
	I = w
	J = cw
	goto g
ap:
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cH
	if cH != 0 {
		d = G
		e = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	d = G
	e = H
	goto a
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
	d9 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[366])))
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
	c0 = Fn12564(m, l3, l1+l2<<2, b+96, 0, b+80, aX, as, cZ+39726, aY)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an + 39726
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an + 30144
	d6 = m.G10
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, an+122397, b+48)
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
	Fn12445(m, cX+39684, 932, cX+854)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[353])))
	aE = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[367])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[368])))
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
	Fn12445(m, cB+39684, ai, cB+854)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 39726
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 30144
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, U+122397, b)
	a = m.M
	goto e
q:
	cC = m.G1
	Fn12445(m, cC+39684, aO, cC+854)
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
	Fn12445(m, cq+39684, 933, cq+854)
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
	bD = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[369])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[353])))
	aI = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[370])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[371])))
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
	bw = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[372])))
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
	d5 = m.Env.PyErr_Format(m, d4, d2+33861, b+32)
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
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[373])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[360])))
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
	A = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[374])))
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
	Fn12445(m, cp+39684, ab, cp+854)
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
	cc = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[375])))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[376])))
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
