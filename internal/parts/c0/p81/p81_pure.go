//go:build !arm64 && !amd64

package p81

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p80"
	"unsafe"
)

func Fn776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 19467
	cr = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	aD = B + 5792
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
	aF = B + 24710
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, B+98279, b)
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
	Fn393(m, aI+19448, 3667, aI+1936)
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
	Fn393(m, b6+19448, al, b6+1936)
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
	cg = Fn529(m, l3, l1+l2<<2, b+56, Q, b+72, l2, N, cf+19467, Q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 19467
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 98896
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, E+98279, b+32)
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
	aD = B + 6863
	goto X
Y:
	aE = 1
	goto Z
aa:
	aF = B + 98896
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
	Fn393(m, b3+19448, A, b3+1936)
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
	Fn393(m, bZ+19448, v, bZ+1936)
	a = m.M
	b0 = w
	goto B
z:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[7])))
	a7 = Fn551(m, d, cX, -1)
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
	a5 = Fn428(m, cS)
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
	u = Fn387(m, dh)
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
	br = Fn404(m, C, bp, bq)
	a = m.M
	Fn373(m, ab)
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
	Fn393(m, bE+19448, 3698, bE+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 6967
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 98896
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, R+98279, b)
	a = m.M
b:
	cF = m.G1
	Fn1375(m, cF+6953, 666, cF+2201)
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
	B = *(*int32)(unsafe.Add(a, uint32(aU+782420+aV<<2)+2708))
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
	h = Fn1568(m, cZ, cY+681, c0, q, c1, c2, c3)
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
	m.Env.PyErr_SetString(m, c8, c6+51657)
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
	Fn1375(m, cA+6953, A, cA+2201)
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
	cK = Fn1500(m, l3, l1+l2<<2, b+56, aj, b+52, l2, ah, cJ+6967, aj)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 6967
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 98896
	cL = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, P+98279, b+32)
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
	aI = Fn1367(m, L, co, cp)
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
	da = Fn1391(m, h, c9, b+56)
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
	Fn1375(m, a5+27476, an, a5+2201)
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
	Fn1344(m, dC)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	dD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1344(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	Fn1344(m, av)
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
	Fn1375(m, aw+6953, U, aw+2201)
	a = m.M
	Fn1518(m, F, b+76, b+68, b+72)
	a = m.M
	bI = 682
	dH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[32])))
	k = Fn1362(m, dH)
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
	b0 = Fn1367(m, J, bZ, bY)
	a = m.M
	Fn1344(m, aB)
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
	aq = Fn1378(m, ap)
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
	aH = Fn1367(m, K, cf, ce)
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
	v = *(*int32)(unsafe.Add(a, uint32(br+782420+bs<<2)+2744))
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
	d = Fn1568(m, dv, du+682, dw, w, dx, dy, dz)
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
	Fn1375(m, bE+27476, bD, bE+2201)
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
	aF = Fn1378(m, ay)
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
func Fn2024(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn2025(m, b)
	a = m.M
	return c
}
func Fn2465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1986(m, l0)
	a = m.M
	goto j
a:
	es = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if es == 0 {
		goto b
	}
	cs = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, cs+46269, b, cs+1003)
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
	eb = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[40])))
	aB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[41])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[42])))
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
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ep
	cc = 0
	R = Fn1968(m, F, ca, cb, cc)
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
	bR = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[38])))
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
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cM
	H = 1770
	cN = m.G25
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	r = Fn1968(m, cO, c+4, -2147483647, Y)
	a = m.M
	if r == Y {
		b = H
		goto a
	}
	Z = 0
	Fn2007(m, r, Z, Z, Z)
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
	m.Env.PyErr_SetString(m, cz, cx+64609)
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
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cE
	G = 1768
	cF = m.G25
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	p = Fn1968(m, cG, c+4, -2147483647, W)
	a = m.M
	if p == W {
		b = G
		goto a
	}
	X = 0
	Fn2007(m, p, X, X, X)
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
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cU
	I = 1772
	cV = m.G25
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	t = Fn1968(m, cW, c+4, -2147483647, aa)
	a = m.M
	if t == aa {
		b = I
		goto a
	}
	ab = 0
	Fn2007(m, t, ab, ab, ab)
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
	aU = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[37])))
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
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c3
	J = 1774
	c4 = m.G25
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	v = Fn1968(m, c5, c+4, -2147483647, ad)
	a = m.M
	if v == ad {
		b = J
		goto a
	}
	ae = 0
	Fn2007(m, v, ae, ae, ae)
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
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = db
	K = 1776
	dc = m.G25
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	x = Fn1968(m, dd, c+4, -2147483647, af)
	a = m.M
	if x == af {
		b = K
		goto a
	}
	ag = 0
	Fn2007(m, x, ag, ag, ag)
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
	aW = Fn2269(m, c1)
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
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dh
	L = 1778
	di = m.G25
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	y = Fn1968(m, dj, c+4, -2147483647, ah)
	a = m.M
	if y == ah {
		b = L
		goto a
	}
	ai = 0
	Fn2007(m, y, ai, ai, ai)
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
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dn
	N = 1780
	do = m.G25
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	z = Fn1968(m, dp, c+4, -2147483647, aj)
	a = m.M
	if z == aj {
		b = N
		goto a
	}
	ak = 0
	Fn2007(m, z, ak, ak, ak)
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
	be = Fn1968(m, A, bc, bd, ao)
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
	bk = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[38])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[51])))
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
	by = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[39])))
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
	bM = Fn2298(m, l0, D, c+44)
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
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[52])))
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
	b2 = Fn1978(m, aB)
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
func Fn2467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1986(m, l0)
	a = m.M
	goto j
a:
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ew == 0 {
		goto b
	}
	cA = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, cA+74900, b, cA+1003)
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
	bZ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[38])))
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
	ef = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[40])))
	aA = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[41])))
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
	cb = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[42])))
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
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = et
	ck = 0
	V = Fn1968(m, G, ci, cj, ck)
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
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cN
	H = 1802
	cO = m.G25
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	s = Fn1968(m, cP, c+4, -2147483647, aa)
	a = m.M
	if s == aa {
		b = H
		goto a
	}
	ab = 0
	Fn2007(m, s, ab, ab, ab)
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
	m.Env.PyErr_SetString(m, cH, cF+64609)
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
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cV
	I = 1804
	cW = m.G25
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	u = Fn1968(m, cX, c+4, -2147483647, ac)
	a = m.M
	if u == ac {
		b = I
		goto a
	}
	ad = 0
	Fn2007(m, u, ad, ad, ad)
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
	aR = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[37])))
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
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c4
	J = 1806
	c5 = m.G25
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	w = Fn1968(m, c6, c+4, -2147483647, af)
	a = m.M
	if w == af {
		b = J
		goto a
	}
	ag = 0
	Fn2007(m, w, ag, ag, ag)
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
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dc
	K = 1808
	dd = m.G25
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	y = Fn1968(m, de, c+4, -2147483647, ah)
	a = m.M
	if y == ah {
		b = K
		goto a
	}
	ai = 0
	Fn2007(m, y, ai, ai, ai)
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
	aT = Fn2269(m, c2)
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
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = di
	L = 1810
	dj = m.G25
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	z = Fn1968(m, dk, c+4, -2147483647, aj)
	a = m.M
	if z == aj {
		b = L
		goto a
	}
	ak = 0
	Fn2007(m, z, ak, ak, ak)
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
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = do
	N = 1812
	dp = m.G25
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	A = Fn1968(m, dq, c+4, -2147483647, al)
	a = m.M
	if A == al {
		b = N
		goto a
	}
	am = 0
	Fn2007(m, A, am, am, am)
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
	bg = Fn1968(m, B, be, bf, ar)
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
	bm = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[38])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[54])))
	dK = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dL = m.G17
	if dK == dL {
		n = O
		goto ay
	}
	bt = Fn2310(m, O, dJ)
	a = m.M
	if bt == 0 {
		b = bs
		goto a
	}
	n = bt
ay:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[55])))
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
	bG = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[39])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[52])))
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
	bU = Fn2298(m, l0, E, c+44)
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
	b8 = Fn1978(m, aA)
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
func Fn2545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eT = *(*int64)(unsafe.Add(a, uint32(dz)+uint32(_consts[56])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF + 21748
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aF + 98896
	dF = m.G10
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, aF+98279, b+16)
	a = m.M
c:
	dv = m.G1
	Fn2500(m, dv+21727, 24, dv+1554)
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
	Fn2500(m, dm+21727, j, dm+1554)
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
	dB = Fn2540(m, l3, l1+l2<<2, b+80, b+76, l2, a0, dA+21748)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD + 21748
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD + 98896
	dC = m.G10
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, aD+98279, b+48)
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
	dK = Fn2546(m, b+108)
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
	dP = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[57])))
	dQ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[58])))
	dR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[59])))
	dS = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[60])))
	e = Fn2497(m, W+652704, dP, dQ, dR, dS)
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
	eQ = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	eS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	c1 = Fn2550(m, b+80, 3, eS+5, c0<<25>>31+int32(uint32(c0)>>2)&7)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[63])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[63])))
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
	w = Fn2548(m, d, bI, bI)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[64])))
	bC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bC {
		aH = a3
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bC + 1
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[64])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[65])))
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
	bH = Fn2547(m, dY)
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
	G = Fn2548(m, w, bJ, bJ)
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
	X = Fn2549(m, G)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = cV + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eA
	eB = m.G10
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, cV+24481, b)
	a = m.M
	bl = cS
	bm = c
	bn = d
	bo = e
	bp = cU
	goto D
aD:
	bk = 0
	P = Fn2548(m, O, bk, bk)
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
	ac = Fn2549(m, P)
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
	cl = Fn2547(m, eg)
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
	p = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[66])))
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bS + 1
aL:
	aI = 36
	aJ = 0
	H = Fn2548(m, d, aJ, aJ)
	a = m.M
	if H == aJ {
		bV = aJ
		goto aM
	}
	aK = 0
	I = Fn2548(m, H, aK, aK)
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
	r = Fn2549(m, I)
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
	bR = Fn2547(m, d4)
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
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[67])))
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
	J = Fn2548(m, d, 1, a8)
	a = m.M
	if J == a8 {
		cB = p
		cC = aI
		cD = r
		cE = a8
		goto N
	}
	a9 = 0
	K = Fn2548(m, J, a9, a9)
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
	Y = Fn2549(m, K)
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
	l = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[68])))
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < co {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = co + 1
aU:
	bg = 0
	L = Fn2548(m, d, bg, bg)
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
	N = Fn2548(m, L, bh, bh)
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
	q = Fn2549(m, N)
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
	cv = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[63])))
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
	O = Fn2548(m, d, -1, 1)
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
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[67])))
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
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[69])))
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
func Fn4276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ef = *(*int64)(unsafe.Add(a, uint32(cE)+uint32(_consts[70])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 40080
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T + 98896
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, T+98279, c)
	a = m.M
c:
	cC = m.G1
	Fn4117(m, cC+40051, 612, cC+1880)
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
	Fn4117(m, cz+40051, f, cz+1880)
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
	as = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[71])))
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
	cG = Fn4188(m, l3, l1+l2<<2, c+64, c+60, l2, af, cF+40080)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R + 40080
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = R + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = R + 98896
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, R+98279, c+32)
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
	cR = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[72])))
	ah = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[73])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[74])))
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
	az = Fn4133(m, ah)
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
	aE = Fn4240(m, d, u)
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
	c0 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[72])))
	ak = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[73])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[75])))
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
	aK = Fn4133(m, ak)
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
	aP = Fn4240(m, d, v)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[72])))
	am = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[73])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[76])))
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
	aV = Fn4133(m, am)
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
	a0 = Fn4240(m, d, w)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[77])))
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
	be = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[77])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[71])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[78])))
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
	dB = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[72])))
	ao = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[73])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[79])))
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
	br = Fn4133(m, ao)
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
	by = Fn4240(m, p, x)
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
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[80])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[73])))
	r = Fn4121(m, dO)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[74])))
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
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[81])))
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
	bT = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[82])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[83])))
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
	b0 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[84])))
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
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[85])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[86])))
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
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[87])))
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
func Fn4314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eo = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[89])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 30826
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 24710
	c8 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ac
	}
	a0 = E + 5792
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
	db = m.Env.PyErr_Format(m, da, E+98279, b)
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
	Fn4117(m, c0+30797, 924, c0+1880)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 30826
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 24710
	el = m.G10
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ar+98279, b+32)
	a = m.M
	goto l
d:
	dc = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[90])))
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
	Fn4117(m, cM+30797, f, cM+1880)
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
	c3 = Fn4188(m, l3, l1+l2<<2, b+80, b+64, l2, aw, c2+30826)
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
	S = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[91])))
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
	V = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[91])))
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
	a0 = E + 6863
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
	a9 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[90])))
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
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[92])))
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
	dq = m.G63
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
	d8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[72])))
	aN = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[93])))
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
	cb = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[94])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[95])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[72])))
	aK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[96])))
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
	bC = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[97])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[82])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[98])))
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
	bB = Fn4133(m, aK)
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
	bK = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[82])))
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
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[99])))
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
	bP = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[90])))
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
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[100])))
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
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[101])))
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
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[102])))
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
	ca = Fn4133(m, aN)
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
	ek = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ek
	y = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[104])))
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
func Fn4906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, S, bz, F, G, T, H, U, I, bA, bB, V, bC, W, bD int32
	var X, J, bE, u, bF, bG, bH, v, Y, Z, w, aa, K, L, ab, bI int32
	var ac, bJ, ad, o, bK, ae, c, bL, af, bM, bN, p, bO, ag, ah, ai int32
	var bP, bQ, bR, x, aj, ak, al, bS, bT, am, an, ao, ap, bU, bV, g int32
	var aq, ar, bW, bX, bY, bZ, as, at, au, av, aw, ax, ay, az, b0, aA int32
	var b1, aB, b2, b3, d, aC, b4, b5, q, N, aD, aE, aF, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, aG, aH, ce, r, j, aI, aJ, cf, aK, cg, aL int32
	var ch, ci, aM, aN, aO, cj, aP, ck, aQ, cl, cm, s, aR, aS, cn, co int32
	var aT, cp, aU, cq, cr, f, aV, cs, k, aW, ct, cu, h, aX, aY, aZ int32
	var a0, a1, a2, O, P, Q, R, y, z, A, a3, a4, l, n, a5, a6 int32
	var cv, cw, cx, cy, a7, a8, a9, ba, bb, bc, bd, cz, be, cA, bf, cB int32
	var cC, cD, cE, bg, cF, bh, cG, bi, cH, cI, bj, bk, bl, bm, B, C int32
	var bn, bo, bp, bq, e, br, i, D, bs, bt, E, bu, bv, t int32
	var cJ, cK, cL, bw, bx int64
	var cM float64
	_, _, _ = bH, bO, bR
	by = m.G0
	b = by - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	S = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bz
	cJ = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	if l3 == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto h
	}
	if F == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 47196
	bO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	ag = p + 5792
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto K
	}
	ah = 2
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto M
	}
	ai = p + 24710
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, p+98279, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	al = m.G1
	Fn4709(m, al+47100, 192, al+1425)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
n:
	an = 0
	if an <= am {
		goto O
	}
	e = 214
a:
	br = m.G1
	Fn4709(m, br+47100, e, br+1425)
	a = m.M
	i = an
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		t = i
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		t = i
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		t = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = i
	goto e
P:
	bS = m.G30
	bT = m.Env.PyObject_SetAttr(m, c, ae, bS)
	a = m.M
	am = bT
	goto n
f:
	bK = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[107])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bL)+76))
	if af == 0 {
		goto P
	}
	bM = m.G30
	bN = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, bM)
	a = m.M
	am = bN
	goto n
k:
	switch l2 + -1 {
	case 0:
		K = 0
		goto o
	case 1:
		goto Q
	default:
		goto H
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
l:
	I = 0
	bA = m.G1
	bB = Fn4877(m, l3, l1+l2<<2, b+56, I, b+72, l2, F, bA+47196, I)
	a = m.M
	if bB < I {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V != 0 {
		J = V
		goto R
	}
	bC = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < W {
		goto S
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = W + 1
S:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	J = X
R:
	if l2 != 0 {
		o = J
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bE != 0 {
		o = J
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 47196
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, u+98279, b+32)
	a = m.M
	goto h
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	goto l
G:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto m
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	if K != 0 {
		o = K
		goto f
	}
	bI = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ac {
		goto W
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ac + 1
W:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	o = ad
	goto f
Q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	K = w
	goto o
I:
	ag = p + 6863
	goto J
K:
	ah = 1
	goto L
M:
	ai = p + 98896
	goto N
O:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
Y:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bV, b+56, int32(-2147483647), ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if g == 0 {
		e = 215
		goto a
	}
	bW = m.G31
	if g == bW {
		goto q
	}
	bX = m.G30
	if g == bX {
		goto q
	}
	bY = m.G5
	if g != bY {
		goto Z
	}
q:
	bZ = m.G31
	au = base.B2i32(g == bZ)
aa:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if au == 0 {
		goto ab
	}
	ax = m.G30
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		i = ax
		goto b
	}
	az = m.G30
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	i = az
	goto b
s:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	e = bp
	goto a
t:
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		e = B
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		e = B
		goto a
	}
	bp = B
	bq = C
	goto s
u:
	cz = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[112])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if bf == 0 {
		goto ac
	}
	cB = m.G31
	cC = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, c, be, cB)
	a = m.M
	bg = cC
ad:
	if 0 <= bg {
		goto ae
	}
	e = 230
	goto a
af:
	cv = m.G31
	if h == cv {
		goto v
	}
	cw = m.G30
	if h == cw {
		goto v
	}
	cx = m.G5
	if h != cx {
		goto ag
	}
v:
	cy = m.G31
	a8 = base.B2i32(h == cy)
ah:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto w
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if a8 == 0 {
		goto u
	}
	bb = m.G31
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		i = bb
		goto b
	}
	bd = m.G31
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	i = bd
	goto b
g:
	if n == 0 {
		e = l
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		e = l
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 == 0 {
		bp = l
		bq = n
		goto s
	}
	e = l
	goto a
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		l = y
		n = A
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		l = y
		n = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = y
	n = A
	goto g
y:
	if Q == 0 {
		l = P
		n = R
		goto g
	}
	y = P
	z = Q
	A = R
	goto x
Z:
	as = 0
	at = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if as <= at {
		au = at
		goto aa
	}
	P = 215
	Q = g
	R = as
	goto y
ab:
	b0 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[109])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aB == 0 {
		goto ai
	}
	b2 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	d = b2
aj:
	if d != 0 {
		goto ak
	}
	e = 217
	goto a
ai:
	b3 = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	d = b3
	goto aj
ak:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = m.G36
	b5 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[110])))
	if aC != b4 {
		goto al
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N&1 == 0 {
		goto am
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		j = q
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
	j = q
z:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	cf = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[109])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cg)+76))
	if aL == 0 {
		goto an
	}
	ch = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, j)
	a = m.M
	aM = ch
ao:
	if 0 <= aM {
		goto ap
	}
	B = 217
	C = j
	goto t
c:
	if r != 0 {
		j = r
		goto z
	}
	y = 217
	z = d
	A = 0
	goto x
aq:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aE != 0 {
		goto ar
	}
	aH = aG
as:
	ce = m.Env.PyLong_FromLong(m, aH+1)
	a = m.M
	r = ce
	goto c
al:
	cb = m.G35
	if aC != cb {
		goto at
	}
	cM = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cc = m.Env.PyFloat_FromDouble(m, base.F64_add(cM, float64(1)))
	a = m.M
	r = cc
	goto c
am:
	aE = N & 2
	aF = int32(uint32(N) >> 3)
	if aF == 1 {
		goto aq
	}
	if aF != 2 {
		goto au
	}
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bw = cK<<30 | cL
	if aE != 0 {
		goto av
	}
	bx = bw
aw:
	b6 = m.Env.PyLong_FromLongLong(m, bx+1)
	a = m.M
	r = b6
	goto c
au:
	b7 = m.G36
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+48))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, d, q)
	a = m.M
	r = ca
	goto c
av:
	bx = 0 - bw
	goto aw
at:
	cd = m.Env.PyNumber_InPlaceAdd(m, d, q)
	a = m.M
	r = cd
	goto c
ar:
	aH = 0 - aG
	goto as
an:
	ci = m.Env.PyObject_SetAttr(m, c, aK, j)
	a = m.M
	aM = ci
	goto ao
ap:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	cj = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[111])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aQ == 0 {
		goto ax
	}
	cl = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	s = cl
ay:
	if s != 0 {
		goto az
	}
	e = 223
	goto a
ax:
	cm = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	s = cm
	goto ay
az:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	cn = m.G5
	if s == cn {
		goto u
	}
	co = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[111])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aU == 0 {
		goto aA
	}
	cq = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	f = cq
aB:
	if f != 0 {
		goto aC
	}
	e = 224
	goto a
aA:
	cr = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	f = cr
	goto aB
aC:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aV + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	cs = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[114])))
	if k != 0 {
		goto aE
	}
	O = f
aF:
	P = 224
	Q = O
	R = O
	goto y
aE:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aW + 1
aG:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[115])))
	h = m.Env.PyObject_VectorcallMethod(m, cu, b+56, int32(-2147483647), k)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto E
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto F
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if h != 0 {
		goto af
	}
	O = 0
	goto aF
ag:
	a7 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= a7 {
		a8 = a7
		goto ah
	}
	B = 224
	C = h
	goto t
ac:
	cD = m.G31
	cE = m.Env.PyObject_SetAttr(m, c, be, cD)
	a = m.M
	bg = cE
	goto ad
ae:
	cF = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[113])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cG)+76))
	if bi == 0 {
		goto aH
	}
	cH = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, c, bh, o)
	a = m.M
	bj = cH
aI:
	if 0 <= bj {
		goto aJ
	}
	e = 231
	goto a
aH:
	cI = m.Env.PyObject_SetAttr(m, c, bh, o)
	a = m.M
	bj = cI
	goto aI
aJ:
	bk = m.G31
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bl {
		i = bk
		goto b
	}
	bm = m.G31
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl + 1
	i = bm
	goto b
}
func Fn5587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d7 = *(*int64)(unsafe.Add(a, uint32(cP)+uint32(_consts[116])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 61545
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 98896
	cY = m.G10
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, Z+98279, b)
	a = m.M
b:
	cN = m.G1
	Fn5456(m, cN+61344, 70, cN+939)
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
	Fn5456(m, cI+61344, e, cI+939)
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
	aa = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[117])))
	ar = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[118])))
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
	m.Env.PyErr_SetString(m, cX, cV+46286)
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
	cR = Fn5575(m, l3, l1+l2<<2, b+64, aq, b+60, l2, ao, cQ+61545, aq)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 61545
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 98896
	cS = m.G10
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, X+98279, b+32)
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
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[119])))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[120])))
	at = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[121])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[122])))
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
	a6 = Fn5459(m, at)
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
	l = Fn5445(m, N, bf, bg, ax)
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
	ac = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[123])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[124])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[120])))
	aC = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[125])))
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
	bP = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[126])))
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
	bO = Fn5459(m, aC)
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
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[127])))
	dR = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dS = m.G17
	if dR == dS {
		r = ag
		goto aX
	}
	bU = Fn5588(m, ag, dQ)
	a = m.M
	if bU == 0 {
		goto F
	}
	r = bU
aX:
	bV = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	dV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	C = Fn5589(m, b+84, dV+81, bW<<25>>31+int32(uint32(bW)>>2)&7)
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
	dY = m.G69
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dZ
	d0 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[130])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[123])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[131])))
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
func Fn6353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dW = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[132])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 21342
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 98896
	cL = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, L+98279, b)
	a = m.M
b:
	cy = m.G1
	Fn6214(m, cy+21297, 114, cy+2050)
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
	Fn6214(m, cs+21297, 115, cs+2050)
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
	ap = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[133])))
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
	cE = Fn6335(m, l3, l1+l2<<2, b+56, b+52, l2, aa, cD+21342, an)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 21342
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 98896
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, J+98279, b+32)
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
	au = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[134])))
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
	az = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[135])))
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
	G = Fn6204(m, F, aI, aJ)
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
	aX = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[136])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[137])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[136])))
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
	Fn6214(m, bS+21297, A, bS+2050)
	a = m.M
	Fn6345(m, P, b+72, b+68, b+76)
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
	Fn6238(m, dV, B, p, C)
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
	bn = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[138])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[139])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[140])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[136])))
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
	dD = m.Env.Py_EnterRecursiveCall(m, dC+15237)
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
	m.Env.PyErr_SetString(m, dH, dF+46857)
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
	dL = m.Env.Py_EnterRecursiveCall(m, dK+15237)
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
	m.Env.PyErr_SetString(m, dP, dN+46857)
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
func Fn6832(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn6834(m, l0)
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
	ag = Fn6848(m, e)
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
	aj = Fn6837(m, l0, G, l1, H)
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
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[141])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[142])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 11894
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
	ac = 11888
	goto r
s:
	ad = 11926
	goto t
}
func Fn6842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn6834(m, l0)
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
	aS = Fn6848(m, c)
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
	bj = Fn6837(m, l0, t, b, t)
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
	Fn6850(m, l1, l2, l3, 0)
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
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[143])))
	if F == aT {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[142])))
	if F != aU {
		goto O
	}
N:
	ad = Fn6842(m, c, l1, l2, l3, l4, l5)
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
	Fn6838(m, l0)
	a = m.M
	goto h
O:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[144])))
	if F == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn6842(m, aX, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		h = ae
		goto g
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[145])))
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
	ba = Fn6815(m, f, b|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	e = ba
	goto e
T:
	a4 = m.G1
	a5 = m.Env.Py_EnterRecursiveCall(m, a4+15237)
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
	m.Env.PyErr_SetString(m, a9, a7+46857)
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
	bd = Fn6849(m, bc, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = 0
	be = Fn6837(m, l0, n, b+28, ar)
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
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[141])))
	au = 0
	Fn6840(m, i, base.B2i32(bh == bi), au)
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
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[141])))
	ax = 0
	Fn6840(m, j, base.B2i32(bl == bm), ax)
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
func Fn6848(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[143])))
	if e != x {
		goto e
	}
	y = Fn6832(m, l0, b+4)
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
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[142])))
	if e == A {
		B = Fn6832(m, l0, b+4)
		a = m.M
		c = B
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[144])))
	if e != D {
		goto h
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = Fn6832(m, E, b+8)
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
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[146])))
	if e == G {
		H = Fn6852(m, l0, b)
		a = m.M
		d = H
		j = 0
		goto c
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[147])))
	if e == J {
		K = Fn6853(m, l0, b)
		a = m.M
		d = K
		j = 0
		goto c
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[148])))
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
	o = Fn6815(m, f, b+8|4, -2147483648)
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
func Fn6852(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn6857(m, l0, ap, 1)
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
	aA = m.G82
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
	m.Env.PyErr_SetString(m, aR, aP+11926)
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
func Fn6853(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn6858(m, l0, ap, 1)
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
	aA = m.G82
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
	m.Env.PyErr_SetString(m, aR, aP+11926)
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
func Fn6857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, E, C+17031)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn6859(m, F, k, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5180
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+53355, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+98490)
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
	B = Fn6842(m, g, A, i, j, 0, 1)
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
func Fn6858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, as, aq+17031)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn6859(m, au, G, 0)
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
	z = 60597
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+53355, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+98404)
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
	z = 3793
	goto r
h:
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	if b == 0 {
		e = j
		goto b
	}
	aB = m.G82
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
	m.Env.PyErr_SetString(m, az, ax+11888)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn6842(m, B, al, D, E, 0, 1)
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
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[149])))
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
func Fn7113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6828(m, l0)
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
	Fn7084(m, 0)
	a = m.M
	cN = m.G1
	Fn6817(m, cN+33704, d, cN+2180)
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
	cs = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[150])))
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
	cy = Fn7094(m, l0, z, b+44)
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
	Fn6845(m, dS, dT, dU, dV)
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
	Fn6772(m, C)
	a = m.M
	aw = 0
	Fn6772(m, aw)
	a = m.M
	Fn6772(m, aw)
	a = m.M
	bT = m.G1
	Fn6817(m, bT+33619, 162, bT+2180)
	a = m.M
	Fn7085(m, l1, b+36, b+40, b+32)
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
	I = Fn6854(m, e, H, 0)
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
	bY = Fn7094(m, l0, I, b+44)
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
	bH = Fn7094(m, l0, x, b+44)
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
	dw = m.Env.Py_EnterRecursiveCall(m, dv+15237)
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
	m.Env.PyErr_SetString(m, dA, dy+46857)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi + 74698
	dd = m.G15
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, bi+63452, b+16)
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
	m.Env.PyErr_SetString(m, cU, cS+64609)
	a = m.M
	d = aB
	goto a
ax:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	if n == 0 {
		aC = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = aC + 55428
		cW = m.G15
		cX = *(*int32)(unsafe.Add(a, uint32(cW)))
		cY = m.Env.PyErr_Format(m, cX, aC+63452, b)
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
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[151])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[152])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[153])))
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
	B = Fn6815(m, F, aX, aY)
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
	a5 = Fn7094(m, l0, B, b+44)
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
	dk = m.Env.Py_EnterRecursiveCall(m, dj+15237)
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
	m.Env.PyErr_SetString(m, do, dm+46857)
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
	bx = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[150])))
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
	d0 = m.Env.Py_EnterRecursiveCall(m, dZ+15237)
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
	m.Env.PyErr_SetString(m, d4, d2+46857)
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
func Fn7694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, cX, b, u, al, am, aN, an, aO, ao, aP, ap, cY, cZ, c0, c1 int32
	var aq, aQ, c2, c3, aR, c4, c5, c6, c7, ar, aS, aT, c8, B, aU, as int32
	var aV, c9, aW, da, aX, at, aY, db, aZ, dc, a0, au, a1, dd, a2, de int32
	var a3, av, a4, df, a5, dg, a6, aw, dh, C, di, dj, dk, D, a7, a8 int32
	var ax, a9, E, ba, bb, ay, bc, dl, bd, dm, az, be, dn, do, bf, dp int32
	var dq, dr, ds, aA, bg, bh, dt, F, bi, aB, bj, du, bk, dv, bl, aC int32
	var bm, dw, bn, dx, bo, aD, bp, dy, bq, dz, br, aE, bs, dA, bt, dB int32
	var bu, v, G, H, I, w, dC, dD, dE, dF, dG, dH, dI, o, dJ, bv int32
	var bw, bx, dK, dL, dM, J, by, bz, K, bA, bB, L, bC, bD, N, bE int32
	var bF, O, bG, bH, P, bI, bJ, Q, bK, bL, R, bM, bN, bO, dN, bP int32
	var dO, aF, dP, x, bQ, bR, dQ, dR, dS, bS, d, dT, dU, aG, aH, bT int32
	var bU, bV, bW, c, e, bX, bY, dV, i, bZ, j, b0, b1, b2, b3, b4 int32
	var b5, b6, dW, aI, dX, y, b7, b8, dY, dZ, d0, b9, f, d1, d2, aJ int32
	var aK, ca, cb, cc, cd, k, g, ce, cf, d3, l, cg, S, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, T, U, cs, ct, cu, p, q, r int32
	var n, cv, cw, V, W, X, cx, cy, z, Y, cz, aL, cA, s, t, cB int32
	var cC, cD, d4, d5, aM, Z, cE, h, aa, cF, cG, ab, cH, cI, ac, cJ int32
	var cK, ad, cL, cM, ae, cN, cO, af, cP, cQ, ag, cR, cS, ah, cT, cU int32
	var ai, cV, cW, A int32
	var aj, d6, d7, d8, d9, ea int64
	_, _, _ = dk, dJ, dM
	ak = 0
	cX = m.G0
	b = cX - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ak
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	u = m.G1
	d6 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ea
	if l3 == ak {
		goto C
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto i
	}
	if al == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 22993
	dJ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	bv = o + 5792
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	if l2 < 1 {
		goto aa
	}
	bw = 3
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bw
	if l2 < 1 {
		goto ac
	}
	bx = o + 24710
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bx
	dK = m.G10
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, o+98279, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if K == 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		goto k
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if L == 0 {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		goto l
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bD
	if bD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if N == 0 {
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto m
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if O == 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bG {
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if P == 0 {
		goto o
	}
	bI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bI {
		goto o
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bJ
	if bJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q == 0 {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		goto p
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	R = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if R == 0 {
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		goto q
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
q:
	bO = m.G1
	Fn7465(m, bO+22989, 908, bO+1473)
	a = m.M
	A = 0
d:
	m.G0 = b + 160
	return A
a:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa == 0 {
		goto r
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cF {
		goto r
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cG
	if cG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ab == 0 {
		goto s
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cH {
		goto s
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cI
	if cI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ac == 0 {
		goto t
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		goto t
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ad == 0 {
		goto u
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cL {
		goto u
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cM
	if cM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ae == 0 {
		goto v
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		goto v
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cO
	if cO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	af = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if af == 0 {
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ag == 0 {
		goto x
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cR {
		goto x
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS
	if cS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
x:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ah == 0 {
		goto y
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto y
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ai == 0 {
		A = h
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cV {
		A = h
		goto d
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cW
	if cW != 0 {
		A = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	A = h
	goto d
e:
	cE = m.G1
	Fn7465(m, cE+22989, Z, cE+1473)
	a = m.M
	h = 0
	goto a
G:
	d4 = m.G23
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aM = 0
	Fn7453(m, d5, aM, aM, aM)
	a = m.M
	Z = cD
	goto e
H:
	bP = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[163])))
	aF = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[164])))
	dP = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aF, dP)
	a = m.M
	if x == 0 {
		goto ae
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		d = x
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ + 1
	d = x
I:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dU = m.G43
	if dT == dU {
		goto af
	}
	c = 0
	e = d
	bX = b + 64 | 4
	bY = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dV = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[165])))
	if i == 0 {
		goto ah
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ + 1
ai:
	j = m.Env.PyObject_Vectorcall(m, e, bX, bY, i)
	a = m.M
	if c == 0 {
		goto z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto z
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto J
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto K
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if j != 0 {
		goto aj
	}
	Z = 916
	goto e
ak:
	dN = m.G5
	if v != dN {
		goto H
	}
	cD = 914
	goto G
f:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dH = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[162])))
	if dH == 0 {
		goto H
	}
	dI = m.G5
	if w != dI {
		goto ak
	}
	cD = 913
	goto G
C:
	switch l2 + -1 {
	case 0:
		bb = ak
		goto L
	case 1:
		goto M
	case 2:
		goto al
	default:
		goto X
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
D:
	ap = 0
	cY = m.G1
	cZ = Fn7598(m, l3, l1+l2<<2, b+64, ap, b+112, l2, al, cY+22993, ap)
	a = m.M
	if cZ < ap {
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c0 != 0 {
		goto am
	}
	c1 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[159])))
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aQ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
am:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c2 != 0 {
		goto ao
	}
	c3 = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aR {
		goto ap
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = aR + 1
ap:
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c5
ao:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c6 != 0 {
		goto aq
	}
	c7 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[160])))
	aS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aS + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
aq:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aT != 0 {
		as = aT
		goto as
	}
	c8 = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[161])))
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aU + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	as = B
as:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aV != 0 {
		at = aV
		goto au
	}
	c9 = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < aW {
		goto av
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = aW + 1
av:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	at = aX
au:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aY != 0 {
		au = aY
		goto aw
	}
	db = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aZ {
		goto ax
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aZ + 1
ax:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	au = a0
aw:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a1 != 0 {
		av = a1
		goto ay
	}
	dd = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < a2 {
		goto az
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = a2 + 1
az:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	av = a3
ay:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a4 != 0 {
		aw = a4
		goto aA
	}
	df = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < a5 {
		goto aB
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = a5 + 1
aB:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a6
	aw = a6
aA:
	if l2 != 0 {
		v = av
		G = as
		H = at
		I = au
		w = aw
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dh != 0 {
		v = av
		G = as
		H = at
		I = au
		w = aw
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 22993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 98896
	di = m.G10
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, C+98279, b+32)
	a = m.M
	goto i
E:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aP + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	goto D
F:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aO {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aO + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	goto E
W:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aN {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aN + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	goto F
L:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bc {
		bd = bb
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bc + 1
	dl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bd = dl
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	if bd != 0 {
		goto aG
	}
	dm = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[159])))
	be = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < be {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = be + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
aG:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dn != 0 {
		goto aI
	}
	do = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < bf {
		goto aJ
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = bf + 1
aJ:
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dq
aI:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dr != 0 {
		goto aK
	}
	ds = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[160])))
	bg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bg {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bg + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
aK:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bh != 0 {
		aB = bh
		goto aM
	}
	dt = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[161])))
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bi + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	aB = F
aM:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bj != 0 {
		aC = bj
		goto aO
	}
	du = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bk {
		goto aP
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bk + 1
aP:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl
	aC = bl
aO:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bm != 0 {
		aD = bm
		goto aQ
	}
	dw = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < bn {
		goto aR
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = bn + 1
aR:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bo
	aD = bo
aQ:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bp != 0 {
		aE = bp
		goto aS
	}
	dy = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bq {
		goto aT
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = bq + 1
aT:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = br
	aE = br
aS:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bs != 0 {
		v = aE
		G = aB
		H = aC
		I = aD
		w = bs
		goto f
	}
	dA = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < bt {
		goto aU
	}
	dB = m.G5
	*(*int32)(unsafe.Add(a, uint32(dB))) = bt + 1
aU:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bu
	v = aE
	G = aB
	H = aC
	I = aD
	w = bu
	goto f
M:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ba + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	bb = E
	goto L
al:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a9 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a9 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	goto M
Y:
	bv = o + 6863
	goto Z
aa:
	bw = 1
	goto ab
ac:
	bx = o + 98896
	goto ad
ae:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto N
	}
	dQ = m.G11
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bR, dR)
	a = m.M
	if dS != 0 {
		goto aX
	}
	Z = 916
	goto e
N:
	bS = Fn7466(m, aF)
	a = m.M
	if bS != 0 {
		d = bS
		goto I
	}
	Z = 916
	goto e
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
af:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bT {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bT + 1
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bU {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bU + 1
aZ:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	c = aH
	e = aG
	bX = b + 64
	bY = 2
	goto ag
g:
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cB {
		h = t
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		h = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = t
	goto a
A:
	cA = m.G1
	Fn7465(m, cA+22989, 922, cA+1473)
	a = m.M
	s = j
	t = 0
	goto g
h:
	cz = m.G1
	Fn7465(m, cz+22989, Y, cz+1473)
	a = m.M
	aL = 0
	if z == aL {
		h = aL
		goto a
	}
	s = z
	t = aL
	goto g
P:
	cx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cx {
		z = V
		Y = X
		goto h
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cy
	if cy != 0 {
		z = V
		Y = X
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	z = V
	Y = X
	goto h
b:
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cv {
		goto Q
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cw
	if cw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	if q == 0 {
		z = p
		Y = r
		goto h
	}
	V = p
	W = q
	X = r
	goto P
a0:
	cu = 922
	if g == 0 {
		V = j
		W = k
		X = cu
		goto P
	}
	p = j
	q = k
	r = cu
	n = g
	goto b
ah:
	T = 916
	U = 0
	if c != 0 {
		goto a1
	}
	p = 0
	q = U
	r = T
	n = e
	goto b
aj:
	b6 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[163])))
	aI = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[166])))
	dX = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, dW, aI, dX)
	a = m.M
	if y == 0 {
		goto a2
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		f = y
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b7 + 1
	f = y
R:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d2 = m.G43
	if d1 == d2 {
		goto a3
	}
	k = f
	g = 0
	ce = b + 64 | 4
	cf = -2147483645
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d3 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[167])))
	if l == 0 {
		goto a0
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cg {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cg + 1
a5:
	S = m.Env.PyObject_Vectorcall(m, k, ce, cf, l)
	a = m.M
	if g == 0 {
		goto B
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ch {
		goto B
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ci
	if ci != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto S
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto T
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	if S == 0 {
		goto A
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto U
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	cp = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < cq {
		s = j
		t = cp
		goto g
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = cq + 1
	s = j
	t = cr
	goto g
a2:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto a6
	}
	dY = m.G11
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, b8, dZ)
	a = m.M
	if d0 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	b9 = Fn7466(m, aI)
	a = m.M
	if b9 == 0 {
		goto A
	}
	f = b9
	goto R
a3:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ca {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ca + 1
a7:
	cb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cb {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cb + 1
a8:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto V
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	k = aJ
	g = aK
	ce = b + 64
	cf = 4
	goto a4
a1:
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(cs <= 1073741823) {
		p = 0
		q = U
		r = T
		n = e
		goto b
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		p = 0
		q = U
		r = T
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = 0
	q = U
	r = T
	n = e
	goto b
}
func Fn9572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, cM, b, aH, Q, aI, aj, aJ, ak, aK, al, aL, am, cN, cO, an int32
	var aM, ao, aN, ap, aO, R, cP, cQ, cR, aq, cS, cT, aP, aQ, ar, as int32
	var cU, at, au, s, t, cV, cW, cX, cY, aR, cZ, c0, o, c, aS, aT int32
	var aU, u, aV, c1, c2, c3, aW, aX, aY, c4, c5, p, S, aZ, a0, a1 int32
	var a2, a3, c6, av, c7, D, a4, a5, c8, c9, da, a6, k, db, a7, dc int32
	var a8, dd, de, g, a9, ba, df, dg, E, dh, di, aw, ax, bb, bc, bd int32
	var be, F, bf, v, bg, bh, h, bi, bj, bk, bl, bm, bn, dj, dk, dl int32
	var dm, bo, bp, bq, br, bs, bt, bu, bv, bw, dn, ay, do, G, bx, by int32
	var dp, dq, dr, bz, l, ds, bA, dt, bB, du, dv, i, bC, bD, dw, dx int32
	var H, dy, dz, az, aA, bE, bF, bG, bH, w, I, bI, bJ, bK, x, bL int32
	var bM, bN, bO, bP, bQ, bR, dA, dB, dC, bS, bT, dD, bU, dE, dF, dG int32
	var dH, J, dI, dJ, bV, d, bW, dK, bX, dL, bY, bZ, dM, dN, dO, dP int32
	var b0, dQ, b1, dR, dS, j, K, dT, dU, aB, aC, b2, b3, b4, b5, L int32
	var y, b6, b7, T, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var U, N, V, W, ck, cl, aD, X, z, Y, Z, cm, cn, aE, aF, co int32
	var cp, cq, aa, ab, cr, cs, e, f, ct, cu, A, B, C, cv, cw, q int32
	var r, cx, cy, n, ac, cz, cA, ad, cB, cC, ae, cD, cE, O, af, dV int32
	var dW, dX, ag, cF, cG, ah, cH, cI, ai, cJ, cK, cL, P int32
	var dY, dZ int64
	_, _ = cR, dX
	aG = 0
	cM = m.G0
	b = cM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aH = m.G1
	dY = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dZ
	if l3 == aG {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto c
	}
	if Q == 0 {
		goto s
	}
	aI = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 76758
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 24710
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, R+98279, b)
	a = m.M
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cH {
		goto j
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cI
	if cI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	cL = m.G1
	Fn9448(m, cL+76531, 188, cL+741)
	a = m.M
	P = 0
e:
	m.G0 = b + 96
	return P
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag == 0 {
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cF {
		goto d
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cG
	if cG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 76758
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 24710
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, af+98279, b+32)
	a = m.M
	goto c
ae:
	O = t + 2
	goto b
af:
	O = t + 3
	goto b
ag:
	O = l2 + as
	goto b
f:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto ah
	}
	aS = m.G1
	Fn9448(m, aS+76531, 189, aS+741)
	a = m.M
	n = 0
g:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cz {
		goto l
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cA
	if cA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cB {
		goto m
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC
	if cC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		P = n
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cD {
		P = n
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cE
	if cE != 0 {
		P = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	P = n
	goto e
v:
	aP = 3
	aQ = l2 & aP
	if aQ == aP {
		au = l2
		goto ai
	}
	ar = b + 80 + l2<<2
	as = 0
aj:
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cU == 0 {
		goto ag
	}
	at = as + 1
	if aQ^at != 3 {
		ar = ar + 4
		as = at
		goto aj
	}
	au = l2 + at
ai:
	if uint32(l2) < 3 {
		goto f
	}
	s = b + 80 + au<<2
	t = au
ak:
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if cV == 0 {
		O = t
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cW != 0 {
		goto al
	}
	O = t + 1
	goto b
ab:
	aq = 0
	cS = m.G1
	cT = Fn9537(m, l3, aI, b+64, aq, b+80, l2, Q, cS+76758, aq)
	a = m.M
	if cT < aq {
		goto c
	}
	goto v
s:
	if l2 != 3 {
		goto ad
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aM + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aO + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	goto f
t:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	am = 0
	cN = m.G1
	cO = Fn9537(m, l3, aI, b+64, am, b+80, l2, Q, cN+76758, am)
	a = m.M
	if cO < am {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto v
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	goto t
ac:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	goto u
al:
	cX = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if cX == 0 {
		goto ae
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if cY == 0 {
		goto af
	}
	aR = t + 4
	if aR != 3 {
		s = s + 16
		t = aR
		goto ak
	}
	goto f
ah:
	aT = 189
	aU = 0
	u = m.Env.PyList_New(m, aU)
	a = m.M
	if u != 0 {
		goto as
	}
	U = 0
	N = c
	V = aU
	W = aT
w:
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ck {
		goto x
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cl
	if cl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	aD = 0
	if U == aD {
		aE = V
		aF = aD
		co = W
		goto at
	}
	X = aD
	z = U
	Y = V
	Z = W
n:
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cm {
		goto y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cn
	if cn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	aE = Y
	aF = X
	co = Z
at:
	cp = m.G1
	Fn9448(m, cp+76531, co, cp+741)
	a = m.M
	cq = 0
	if aE != 0 {
		A = aE
		B = aF
		C = cq
		goto h
	}
	q = aF
	r = cq
o:
	if q == 0 {
		n = r
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		n = r
		goto g
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		n = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	n = r
	goto g
h:
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cv {
		q = B
		r = C
		goto o
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cw
	if cw != 0 {
		q = B
		r = C
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = B
	r = C
	goto o
z:
	A = c
	B = cu
	C = 0
	goto h
a:
	ct = m.G1
	Fn9448(m, ct+76531, f, ct+741)
	a = m.M
	cu = e
	goto z
A:
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		e = p
		f = aa
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		e = p
		f = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	e = p
	f = aa
	goto a
as:
	aV = 0
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[170])))
	c3 = m.Env.PyDict_SetItem(m, c, c2, u)
	a = m.M
	if !(aV <= c3) {
		U = u
		N = c
		V = aV
		W = aT
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aY + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	p = 0
	S = m.Env.PyObject_VectorcallMethod(m, c5, b+64, int32(-2147483645), p)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if S == 0 {
		e = p
		f = 190
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
D:
	a3 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[172])))
	av = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[173])))
	c7 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, c6, av, c7)
	a = m.M
	if D == 0 {
		goto av
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		k = D
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a4 + 1
	k = D
E:
	db = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[174])))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if a8 == 0 {
		goto aw
	}
	dd = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, k, a7)
	a = m.M
	g = dd
ax:
	if g != 0 {
		goto ay
	}
	aa = 191
	ab = k
	goto A
av:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto F
	}
	c8 = m.G11
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, a5, c9)
	a = m.M
	if da != 0 {
		goto az
	}
	e = p
	f = 191
	goto a
F:
	a6 = Fn9455(m, av)
	a = m.M
	if a6 != 0 {
		k = a6
		goto E
	}
	e = p
	f = 191
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aw:
	de = m.Env.PyObject_GetAttr(m, k, a7)
	a = m.M
	g = de
	goto ax
ay:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[175])))
	E = Fn9573(m, c, dg)
	a = m.M
	if E == 0 {
		goto aA
	}
	dh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	di = m.G43
	if dh == di {
		goto aB
	}
	F = g
	bf = b + 68
	v = 0
	bg = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bh = 0
	h = Fn9439(m, F, bf, bg, bh)
	a = m.M
	if v == bh {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto H
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	if h != 0 {
		goto aD
	}
	e = 0
	f = 191
	goto a
J:
	U = ch
	N = ci
	V = c
	W = cj
	goto w
K:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	if bt == 0 {
		goto i
	}
	bw = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[172])))
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[173])))
	do = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dn, ay, do)
	a = m.M
	if G == 0 {
		goto aE
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		l = G
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bx + 1
	l = G
M:
	ds = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[176])))
	dt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bB == 0 {
		goto aF
	}
	du = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, l, bA)
	a = m.M
	i = du
aG:
	if i != 0 {
		goto aH
	}
	aa = 192
	ab = l
	goto A
aA:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	bs = m.G1
	Fn9448(m, bs+76531, 191, bs+741)
	a = m.M
	cu = 0
	goto z
aB:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bb {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bb + 1
aI:
	bc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bc {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bc + 1
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto O
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	F = aw
	bf = b + 64
	v = ax
	bg = 2
	goto aC
aD:
	dj = m.G31
	if h == dj {
		goto P
	}
	dk = m.G30
	if h == dk {
		goto P
	}
	dl = m.G5
	if h != dl {
		goto aK
	}
P:
	dm = m.G31
	bt = base.B2i32(h == dm)
	goto K
aK:
	bo = 0
	bp = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bo <= bp {
		bt = bp
		goto K
	}
	ch = bo
	ci = h
	cj = 191
	goto J
Q:
	e = 0
	f = 192
	goto a
i:
	dD = m.G17
	bU = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bU {
		goto aL
	}
	dE = m.G17
	*(*int32)(unsafe.Add(a, uint32(dE))) = bU + 1
aL:
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[175])))
	dH = m.G17
	J = Fn9573(m, c, dG)
	a = m.M
	if J != 0 {
		goto aM
	}
	X = 0
	z = dH
	Y = c
	Z = 193
	goto n
aE:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aN
	}
	dp = m.G11
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, by, dq)
	a = m.M
	if dr == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bz = Fn9455(m, ay)
	a = m.M
	if bz == 0 {
		goto Q
	}
	l = bz
	goto M
aF:
	dv = m.Env.PyObject_GetAttr(m, l, bA)
	a = m.M
	i = dv
	goto aG
aH:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto R
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[175])))
	H = Fn9573(m, c, dx)
	a = m.M
	if H == 0 {
		X = 0
		z = i
		Y = c
		Z = 192
		goto n
	}
	dy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dz = m.G43
	if dy == dz {
		goto aO
	}
	w = 0
	I = i
	bI = b + 68
	bJ = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	bK = 0
	x = Fn9439(m, I, bI, bJ, bK)
	a = m.M
	if w == bK {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bL {
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bM
	if bM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	bN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bN {
		goto S
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bO
	if bO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		goto T
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	if x != 0 {
		goto aQ
	}
	e = 0
	f = 192
	goto a
aO:
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bE {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bE + 1
aR:
	bF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bF {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bF + 1
aS:
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto U
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	w = aA
	I = az
	bI = b + 64
	bJ = 2
	goto aP
aQ:
	bR = 0
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[175])))
	dC = m.Env.PyDict_SetItem(m, c, dB, x)
	a = m.M
	if !(bR <= dC) {
		ch = bR
		ci = x
		cj = 192
		goto J
	}
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bS {
		goto i
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bT
	if bT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto i
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[177])))
	bV = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bV
	d = m.Env.PyObject_VectorcallMethod(m, dJ, b+64, int32(-2147483645), int32(0))
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		goto V
	}
	dK = m.G17
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = bX
	if bX != 0 {
		goto V
	}
	dL = m.G17
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
V:
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bY {
		goto W
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bZ
	if bZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	if d == 0 {
		e = 0
		f = 193
		goto a
	}
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[175])))
	dO = m.Env.PyDict_DelItem(m, c, dN)
	a = m.M
	if !(0 <= dO) {
		e = d
		f = 194
		goto a
	}
	dP = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[178])))
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if b1 == 0 {
		goto aT
	}
	dR = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, b0)
	a = m.M
	j = dR
aU:
	if j != 0 {
		goto aV
	}
	e = d
	f = 195
	goto a
aT:
	dS = m.Env.PyObject_GetAttr(m, d, b0)
	a = m.M
	j = dS
	goto aU
aV:
	K = m.Env.PyDict_Copy(m, c)
	a = m.M
	if K == 0 {
		X = d
		z = j
		Y = c
		Z = 195
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dU = m.G43
	if dT == dU {
		goto aW
	}
	L = j
	y = 0
	b6 = b + 68
	b7 = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	T = m.Env.PyObject_VectorcallDict(m, L, b6, b7, K)
	a = m.M
	if y == 0 {
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto r
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto X
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		goto Y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	if T != 0 {
		goto aY
	}
	e = d
	f = 195
	goto a
aW:
	aB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b2 + 1
aZ:
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b3 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b3 + 1
a0:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto Z
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	L = aB
	y = aC
	b6 = b + 64
	b7 = 2
	goto aX
aY:
	ce = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ce {
		goto aa
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cf
	if cf != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(cg <= 1073741823) {
		A = c
		B = d
		C = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cg + 1
	A = c
	B = d
	C = d
	goto h
}
func Fn9992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, cZ, b, g, aN, aO, k, aP, aQ, aR, aq, ar, aS, as, aT, aU int32
	var aV, c0, c1, aW, c2, aX, c3, aY, T, aZ, at, au, a0, c4, a1, a2 int32
	var av, A, B, c5, c6, c7, c8, a3, aw, a4, ax, a5, c9, a6, da, a7 int32
	var l, c, a8, a9, ba, db, dc, f, bb, bc, U, dd, de, df, dg, H int32
	var dh, di, ay, dj, dk, dl, bd, n, be, dm, dn, do, dp, dq, az, bf int32
	var bg, bh, dr, I, bi, bj, bk, bl, ds, dt, C, bm, bn, bo, bp, bq int32
	var br, du, dv, p, dw, dx, dy, bs, dz, dA, o, bt, bu, bv, dB, dC int32
	var aA, aB, bw, bx, by, bz, J, D, bA, bB, bC, V, bD, bE, bF, bG int32
	var bH, bI, aC, bJ, dD, h, dE, bK, bL, dF, dG, u, aD, dH, dI, aE int32
	var aF, bM, bN, bO, bP, E, bQ, v, bR, dJ, w, bS, d, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, aG, b1, b2, b3, dK, b4, dL, b5, dM, dN, e int32
	var K, i, dO, b6, dP, dQ, b7, dR, dS, dT, dU, b8, W, b9, ca, cb int32
	var cc, cd, ce, dV, dW, dX, dY, cf, cg, dZ, d0, ch, d1, d2, d3, ci int32
	var d4, d5, X, cj, ck, cl, cm, cn, co, cp, q, j, r, s, cq, cr int32
	var L, cs, aH, aI, aJ, aK, aL, Y, Z, aa, ab, ac, ct, cu, N, O int32
	var P, Q, ad, ae, af, ag, cv, cw, R, x, ah, cx, cy, cz, aM, F int32
	var G, cA, cB, ai, cC, y, aj, cD, cE, ak, cF, cG, al, cH, cI, cJ int32
	var cK, cL, cM, cN, S, am, d6, d7, d8, an, cO, cP, ao, cQ, cR, ap int32
	var cS, cT, cU, cV, cW, cX, cY, z int32
	var d9, ea int64
	_, _ = df, d8
	t = 0
	cZ = m.G0
	b = cZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == t {
		z = t
		goto b
	}
	aN = 2
	if aN < l2 {
		goto ad
	}
	aO = aN
ae:
	k = m.Env.PyTuple_FromArray(m, l1+8, aO+-2)
	a = m.M
	if k != 0 {
		goto af
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		z = t
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ == 0 {
		cN = t
		goto y
	}
	z = t
b:
	m.G0 = b + 96
	return z
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cQ {
		goto o
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cR
	if cR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap == 0 {
		goto p
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		goto p
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cT
	if cT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	cU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= cU {
		goto z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cV
	if cV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto A
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	cY = m.G1
	Fn9771(m, cY+9073, 1183, cY+2156)
	a = m.M
	z = t
	goto b
q:
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if an == 0 {
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cO {
		goto c
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cP
	if cP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 9096
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 24710
	d6 = m.G10
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, am+98279, b+32)
	a = m.M
	goto q
ag:
	S = B + 2
	goto d
ah:
	S = B + 3
	goto d
y:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	z = cN
	goto b
af:
	aR = m.G1
	d9 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ea
	if l3 == 0 {
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto q
	}
	if aq == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aS + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
aj:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aT + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
ai:
	aU = 2
	if l2 < aU {
		goto am
	}
	aV = aU
an:
	c0 = m.G1
	c1 = Fn9873(m, l3, l1+l2<<2, b+64, g, b+80, aV, aq, c0+9096, 1)
	a = m.M
	if c1 < 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aW != 0 {
		T = aW
		goto ao
	}
	c2 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aX {
		goto ap
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = aX + 1
ap:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	T = aY
ao:
	if 1 < l2 {
		l = T
		goto g
	}
	aZ = (2 - l2) & 3
	if aZ == 0 {
		av = l2
		goto aq
	}
	at = b + 80 + l2<<2
	au = l2
	a0 = aZ
ar:
	c4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if c4 == 0 {
		S = au
		goto d
	}
	a1 = au + 1
	a2 = a0 + -1
	if a2 != 0 {
		at = at + 4
		au = a1
		a0 = a2
		goto ar
	}
	av = a1
aq:
	if uint32(l2+1) < 3 {
		l = T
		goto g
	}
	A = b + 80 + av<<2
	B = av
as:
	c5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if c5 == 0 {
		S = B
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if c6 != 0 {
		goto at
	}
	S = B + 1
	goto d
ad:
	aO = l2
	goto ae
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aj == 0 {
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cD {
		goto r
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cE
	if cE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ak == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
s:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al == 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	cJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= cJ {
		goto C
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cK
	if cK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		z = y
		goto b
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM != 0 {
		z = y
		goto b
	}
	cN = y
	goto y
h:
	cC = m.G1
	Fn9771(m, cC+9073, ai, cC+2156)
	a = m.M
	y = 0
	goto e
au:
	dg = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[181])))
	dh = m.G5
	if H != dh {
		goto av
	}
	di = m.G5
	if f != di {
		goto i
	}
	I = 0
j:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if I != 0 {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 1
aw:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.Env.PyObject_VectorcallMethod(m, dt, b+64, int32(-2147483647), bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if C != 0 {
		goto ax
	}
	ai = 1185
	goto h
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 9096
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 24710
	dd = m.G10
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, U+98279, b)
	a = m.M
	goto c
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, dc, b+64, int32(-2147483647), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if f != 0 {
		goto au
	}
	ai = 1184
	goto h
B:
	if l2 < 2 {
		goto ay
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a4 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a4 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a5 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a5 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	c9 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < a6 {
		goto aC
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = a6 + 1
aC:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	l = a7
	goto g
am:
	aV = l2
	goto an
at:
	c7 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if c7 == 0 {
		goto ag
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if c8 == 0 {
		goto ah
	}
	a3 = B + 4
	if a3 != 2 {
		A = A + 16
		B = a3
		goto as
	}
	l = T
	goto g
k:
	cA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cA {
		y = F
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cB
	if cB != 0 {
		y = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	y = F
	goto e
l:
	if x == 0 {
		goto u
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cx {
		goto u
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cy
	if cy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	cz = m.G1
	Fn9771(m, cz+9073, ah, cz+2156)
	a = m.M
	aM = 0
	if R == aM {
		y = aM
		goto e
	}
	F = aM
	G = R
	goto k
H:
	cv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cv {
		R = ae
		x = af
		ah = ag
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cw
	if cw != 0 {
		R = ae
		x = af
		ah = ag
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	R = ae
	x = af
	ah = ag
	goto l
m:
	if N == 0 {
		R = O
		x = P
		ah = Q
		goto l
	}
	ad = N
	ae = O
	af = P
	ag = Q
	goto H
I:
	ct = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ct {
		N = Z
		O = aa
		P = ab
		Q = ac
		goto m
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cu
	if cu != 0 {
		N = Z
		O = aa
		P = ab
		Q = ac
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	N = Z
	O = aa
	P = ab
	Q = ac
	goto m
J:
	if aH == 0 {
		N = aI
		O = aJ
		P = aK
		Q = aL
		goto m
	}
	Y = aH
	Z = aI
	aa = aJ
	ab = aK
	ac = aL
	goto I
f:
	cs = m.G1
	Fn9771(m, cs+9073, L, cs+2156)
	a = m.M
	F = 0
	G = d
	goto k
a:
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto K
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	aH = q
	aI = 0
	aJ = r
	aK = 0
	aL = s
	goto J
aD:
	dr = m.Env.PyUnicode_Equal(m, f, H)
	a = m.M
	I = base.B2i32(dr == 0)
	goto j
i:
	bd = 1184
	n = m.Env.PyObject_RichCompare(m, f, H, int32(3))
	a = m.M
	if n != 0 {
		goto aE
	}
	be = 0
	q = be
	j = f
	r = be
	s = bd
	goto a
av:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dj = m.G35
	if ay == dj {
		goto i
	}
	dk = m.G36
	if ay != dk {
		goto aF
	}
	if f != H {
		goto i
	}
	I = 0
	goto j
aF:
	dl = m.G17
	if ay != dl {
		goto i
	}
	if f != H {
		goto aD
	}
	I = 0
	goto j
aE:
	dm = m.G31
	if n == dm {
		goto L
	}
	dn = m.G30
	if n == dn {
		goto L
	}
	do = m.G5
	if n != do {
		goto aG
	}
L:
	dp = m.G31
	az = base.B2i32(n == dp)
aH:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto M
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	bh = 0
	if bh <= az {
		I = az
		goto j
	}
	q = bh
	j = f
	r = 0
	s = bd
	goto a
aG:
	dq = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	az = dq
	goto aH
n:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bJ {
		h = aC
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bJ + 1
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = dD
aI:
	dE = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[184])))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if bL == 0 {
		goto aJ
	}
	dF = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, c, bK)
	a = m.M
	u = dF
aK:
	if u != 0 {
		goto aL
	}
	aD = 0
	Y = h
	Z = aD
	aa = aD
	ab = aD
	ac = 1187
	goto I
E:
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[185])))
	p = m.Env.PyNumber_Add(m, dv, a9)
	a = m.M
	if p != 0 {
		goto aM
	}
	ai = 1186
	goto h
ax:
	bo = 0
	bp = Fn9925(m, C, a9)
	a = m.M
	if !(bo <= bp) {
		q = 0
		j = C
		r = bo
		s = 1185
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	if bp == 0 {
		goto n
	}
	goto E
aM:
	dw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+87)))
	if dx&16 == 0 {
		goto O
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bs == 0 {
		goto O
	}
	dz = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	o = dz
aN:
	if o != 0 {
		goto aO
	}
	bt = 0
	ad = p
	ae = bt
	af = bt
	ag = 1186
	goto H
O:
	dA = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	o = dA
	goto aN
aO:
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		goto P
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	dB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dC = m.G43
	if dB == dC {
		goto aP
	}
	J = o
	D = 0
	bA = -2147483648
	bB = b + 68
aQ:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	V = Fn9763(m, J, bB, bA)
	a = m.M
	if D == bC {
		goto v
	}
	bD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bD {
		goto v
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bE
	if bE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		goto Q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
	if bG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	if V != 0 {
		goto aR
	}
	ai = 1186
	goto h
aP:
	aA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bw + 1
aS:
	bx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bx {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bx + 1
aT:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto R
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	J = aA
	D = aB
	bA = 1
	bB = b + 64
	goto aQ
aR:
	bH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bH {
		goto n
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bI
	if bI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto n
aJ:
	dG = m.Env.PyObject_GetAttr(m, c, bK)
	a = m.M
	u = dG
	goto aK
aL:
	dH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dI = m.G43
	if dH == dI {
		goto aU
	}
	E = h
	bQ = b + 68
	v = 0
	bR = -2147483648
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	dJ = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[186])))
	if w == 0 {
		b1 = E
		b2 = u
		b3 = v
		goto aW
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bS + 1
aX:
	d = m.Env.PyObject_Vectorcall(m, E, bQ, bR, w)
	a = m.M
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
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bV {
		goto S
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	if bW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bX {
		goto T
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bY
	if bY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	bZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bZ {
		goto U
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b0
	if b0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	if d != 0 {
		goto aY
	}
	aG = 0
	b1 = aG
	b2 = aG
	b3 = aG
aW:
	aH = b1
	aI = b2
	aJ = 0
	aK = b3
	aL = 1187
	goto J
aU:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bM {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bM + 1
aZ:
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bN {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bN + 1
a0:
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	E = aE
	bQ = b + 64
	v = aF
	bR = 1
	goto aV
aY:
	dK = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[187])))
	dL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if b5 == 0 {
		goto a1
	}
	dM = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, b4)
	a = m.M
	e = dM
a2:
	if e != 0 {
		goto a3
	}
	L = 1188
	goto f
a1:
	dN = m.Env.PyObject_GetAttr(m, d, b4)
	a = m.M
	e = dN
	goto a2
a3:
	K = 1188
	i = m.Env.PyDict_Copy(m, g)
	a = m.M
	if i == 0 {
		q = 0
		j = e
		r = d
		s = K
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dO)+64))
	if b6 == 0 {
		goto a4
	}
	dP = m.G1
	dQ = m.Env.Py_EnterRecursiveCall(m, dP+15237)
	a = m.M
	if dQ != 0 {
		q = i
		j = e
		r = d
		s = K
		goto a
	}
	b7 = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, e, k, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b7 != 0 {
		W = b7
		goto W
	}
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR != 0 {
		q = i
		j = e
		r = d
		s = K
		goto a
	}
	dS = m.G1
	dT = m.G12
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	m.Env.PyErr_SetString(m, dU, dS+46857)
	a = m.M
	q = i
	j = e
	r = d
	s = K
	goto a
W:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto X
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto Y
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cd {
		goto Z
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ce
	if ce != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Z:
	dV = m.G31
	if l == dV {
		goto aa
	}
	dW = m.G30
	if l == dW {
		goto aa
	}
	dX = m.G5
	if l != dX {
		goto a5
	}
aa:
	dY = m.G31
	cg = base.B2i32(l == dY)
a6:
	if cg == 0 {
		goto x
	}
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[188])))
	ch = m.Env.PySequence_Contains(m, d, d0)
	a = m.M
	if 0 <= ch {
		goto a7
	}
	L = 1189
	goto f
a4:
	b8 = m.Env.PyObject_Call(m, e, k, i)
	a = m.M
	if b8 == 0 {
		q = i
		j = e
		r = d
		s = K
		goto a
	}
	W = b8
	goto W
a5:
	cf = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cf {
		cg = cf
		goto a6
	}
	L = 1189
	goto f
x:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	X = m.Env.PyObject_VectorcallMethod(m, d5, b+64, int32(-2147483646), int32(0))
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto ab
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if X != 0 {
		goto a9
	}
	L = 1191
	goto f
a7:
	if ch != 0 {
		goto x
	}
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[190])))
	d3 = m.Env.PyObject_SetItem(m, d, d2, l)
	a = m.M
	if 0 <= d3 {
		goto x
	}
	L = 1190
	goto f
a9:
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cl {
		goto ac
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cm
	if cm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ac:
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < co {
		F = cn
		G = d
		goto k
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = co + 1
	F = cp
	G = d
	goto k
}
