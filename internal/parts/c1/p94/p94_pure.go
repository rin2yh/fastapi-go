//go:build !arm64 && !amd64

package p94

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p93"
	"unsafe"
)

func Fn3705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, Z, bm, x, aa, H, ab, I, ac, bn, bo, J, ad, K, ae int32
	var y, bp, bq, br, bs, bt, af, L, N, ag, bu, ah, ai, O, j, k int32
	var bv, bw, bx, by, aj, r, s, ak, bz, bA, al, am, z, bB, an, ao int32
	var c, P, e, d, bC, bD, ap, bE, Q, aq, R, ar, as, S, T, at int32
	var au, bF, bG, bH, av, aw, ax, ay, A, g, az, aA, aB, bI, U, bJ int32
	var t, aC, aD, bK, bL, bM, aE, f, bN, bO, V, W, aF, aG, aH, aI int32
	var l, h, aJ, aK, bP, i, aL, B, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, X, n, Y, o, u, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, p, q, ba, bb, C, bc, bd, D, be, bf, v int32
	var E, bQ, bR, bS, F, bg, bh, G, bi, bj, bk, w int32
	var bT int64
	_, _ = br, bS
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	bT = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	if l3 == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto o
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto p
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 28131
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 29282
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, y+107279, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	bk = m.G1
	Fn3552(m, bk+28112, 541, bk+3459)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 28131
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 29282
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, E+107279, b+32)
	a = m.M
	goto b
G:
	v = j + 2
	goto a
H:
	v = j + 3
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bz = m.G11
	if ak == bz {
		goto I
	}
	bA = m.G13
	if ak != bA {
		goto J
	}
I:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		am = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al + 1
	am = 0
K:
	ao = 0
	c = s
	P = am
L:
	e = ao
	d = 0
h:
	if P != 0 {
		goto M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bC != bD {
		goto N
	}
	if ap <= e {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(bE+e<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aq < 1073741824 {
		as = aq
		S = Q
		goto q
	}
	T = Q
r:
	A = e + 1
	g = T
O:
	if d == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aB = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[3])))
	bJ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bI, U, bJ)
	a = m.M
	if t == 0 {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		f = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aC + 1
	f = t
s:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bO = m.G32
	if bN == bO {
		goto Q
	}
	l = f
	h = 0
	aJ = -2147483647
	aK = b + 68
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bP = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[4])))
	if i == 0 {
		aT = l
		aU = h
		goto S
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + 1
T:
	B = m.Env.PyObject_Vectorcall(m, l, aK, aJ, i)
	a = m.M
	if h == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if B != 0 {
		goto U
	}
	aS = 0
	aT = aS
	aU = aS
S:
	X = 545
	n = aT
	Y = g
	o = aU
	u = c
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if o == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto l
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	a7 = X
	a8 = Y
V:
	a9 = m.G1
	Fn3552(m, a9+28112, a7, a9+3459)
	a = m.M
	p = a8
	q = 0
x:
	if p == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		w = q
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		w = q
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		w = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = q
	goto d
y:
	af = (2 - l2) & 3
	if af == 0 {
		O = l2
		goto W
	}
	L = l2
	N = b + 56 + l2<<2
	ag = af
X:
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if bu == 0 {
		v = L
		goto a
	}
	ah = L + 1
	ai = ag + -1
	if ai != 0 {
		L = ah
		N = N + 4
		ag = ai
		goto X
	}
	O = ah
W:
	if uint32(l2+1) < 3 {
		goto e
	}
	j = O
	k = b + 56 + O<<2
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if bv == 0 {
		v = j
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bw != 0 {
		goto Z
	}
	v = j + 1
	goto a
D:
	bs = m.G1
	bt = Fn3650(m, l3, aa, b+64, b+56, l2, x, bs+28131)
	a = m.M
	if bt < 0 {
		goto b
	}
	goto y
o:
	if l2 != 2 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto e
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bn = m.G1
	bo = Fn3650(m, l3, aa, b+64, b+56, l2, x, bn+28131)
	a = m.M
	if bo < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto y
E:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto p
Z:
	bx = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bx == 0 {
		goto G
	}
	by = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if by == 0 {
		goto H
	}
	aj = j + 4
	if aj != 2 {
		j = aj
		k = k + 16
		goto Y
	}
	goto e
z:
	a0 = 0
	X = aX
	n = a0
	Y = aY
	o = a0
	u = aZ
	goto v
J:
	z = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if z == 0 {
		a7 = 544
		a8 = 0
		goto V
	}
	bB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	if an != 0 {
		ao = -1
		c = z
		P = an
		goto L
	}
	aX = 544
	aY = 0
	aZ = z
	goto z
ae:
	aX = 545
	aY = g
	aZ = c
	goto z
f:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto A
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		p = d
		q = r
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
	p = d
	q = r
	goto x
M:
	at = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if at != 0 {
		A = e
		g = at
		goto O
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto f
	}
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = Fn3576(m, au, bG)
	a = m.M
	if bH != 0 {
		goto af
	}
	av = 0
	X = 544
	n = av
	Y = d
	o = av
	u = c
	goto v
q:
	*(*int32)(unsafe.Add(a, uint32(S))) = as + 1
	T = S
	goto r
N:
	if ap <= e {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16+e<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		T = R
		goto r
	}
	as = ar
	S = R
	goto q
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
B:
	goto ae
P:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ag
	}
	bK = m.G20
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, aD, bL)
	a = m.M
	if bM == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aE = Fn3555(m, U)
	a = m.M
	if aE == 0 {
		goto B
	}
	f = aE
	goto s
Q:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aF + 1
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
ai:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	l = V
	h = W
	aJ = 2
	aK = b + 64
	goto R
U:
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		e = A
		d = g
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		e = A
		d = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = A
	d = g
	goto h
}
func Fn4017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bo, b, bp, e, s, t, P, u, Q, v, bq, br, bs, w, R int32
	var bt, bu, S, bv, bw, bx, by, T, bz, bA, bB, bC, U, bD, bE, bF int32
	var bG, V, bH, bI, bJ, bK, W, bL, bM, bN, bO, x, X, bP, bQ, Y int32
	var bR, bS, bT, bU, Z, bV, bW, bX, bY, aa, bZ, b0, b1, b2, ab, b3 int32
	var b4, b5, b6, ac, b7, b8, b9, ca, ad, cb, cc, cd, ce, ae, cf, cg int32
	var ch, ci, af, cj, ck, cl, cm, ag, cn, co, cp, cq, ah, cr, cs, ct int32
	var y, ai, cu, cv, aj, cw, cx, cy, cz, ak, cA, cB, cC, cD, al, cE int32
	var cF, am, i, an, j, ao, cG, ap, cH, aq, k, ar, cI, as, cJ, at int32
	var l, cK, z, cL, A, au, B, av, cM, C, aw, cN, cO, ax, cP, cQ int32
	var cR, cS, ay, cT, cU, cV, cW, az, cX, cY, cZ, c0, aA, c1, c2, c3 int32
	var c4, aB, c5, c6, c7, c8, D, aC, c9, da, aD, db, dc, dd, de, aE int32
	var df, dg, dh, di, aF, dj, dk, dl, dm, aG, dn, do, dp, dq, aH, dr int32
	var ds, dt, du, aI, dv, dw, dx, dy, aJ, dz, dA, dB, dC, aK, dD, dE int32
	var dF, dG, aL, dH, dI, dJ, dK, aM, dL, dM, dN, E, aN, dO, dP, aO int32
	var dQ, dR, dS, dT, aP, dU, dV, dW, dX, aQ, dY, dZ, aR, n, aS, F int32
	var aT, d0, aU, d1, aV, G, aW, d2, aX, d3, aY, o, d4, d5, d6, f int32
	var g, h, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, aZ, H, eu, a0, ev, ew, c int32
	var I, a1, J, ex, d, a2, ey, ez, a3, a4, a5, a6, a7, a8, a9, K int32
	var ba, bb, bc, bd, be, L, p, bf, bg, bh, bi, q, eA, eB, eC, N int32
	var r, bj, bk, bl, bm, bn int32
	_, _ = d6, eC
	O = 0
	bo = m.G0
	b = bo - 288
	m.G0 = b
	base.MemoryFill(m, b+176, O, int32(104))
	bp = m.G1
	base.MemoryCopy(m, b+64, bp+767072, int32(108))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 13583
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+107279, b)
	a = m.M
c:
	N = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(b+176+N)))
	if r == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bl = N + 4
	if bl != 104 {
		N = bl
		goto o
	}
	bm = m.G1
	Fn3811(m, bm+13554, 1824, bm+1634)
	a = m.M
	bn = 0
p:
	m.G0 = b + 288
	return bn
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 13583
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+107279, b+32)
	a = m.M
	goto c
b:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+216))
	el = *(*int32)(unsafe.Add(a, uint32(b)+212))
	em = *(*int32)(unsafe.Add(a, uint32(b)+208))
	en = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	er = *(*int32)(unsafe.Add(a, uint32(b)+188))
	es = *(*int32)(unsafe.Add(a, uint32(b)+184))
	et = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aZ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[6])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if a0 == 0 {
		goto q
	}
	ev = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, H, aZ)
	a = m.M
	c = ev
r:
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		J = I
		goto s
	}
	a1 = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	J = a1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ex = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[7])))
	if d == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
u:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[8])))
	a3 = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if a3 == 0 {
		goto a
	}
	be = a3
v:
	L = 0
w:
	p = *(*int32)(unsafe.Add(a, uint32(b+176+L)))
	if p == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	bh = L + 4
	if bh != 104 {
		L = bh
		goto w
	}
	bn = be
	goto p
f:
	if l2 != 2 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	cM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cM != 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
z:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cN != 0 {
		goto B
	}
	cO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ax {
		goto C
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ax + 1
C:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cQ
B:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cR != 0 {
		goto D
	}
	cS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ay {
		goto E
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = ay + 1
E:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
D:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cV != 0 {
		goto F
	}
	cW = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < az {
		goto G
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = az + 1
G:
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cY
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cZ != 0 {
		goto H
	}
	c0 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aA {
		goto I
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aA + 1
I:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c3 != 0 {
		goto J
	}
	c4 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aB {
		goto K
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aB + 1
K:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c6
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7 != 0 {
		goto L
	}
	c8 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[5])))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = D
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c9 != 0 {
		goto N
	}
	da = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aD {
		goto O
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aD + 1
O:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dc
N:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd != 0 {
		goto P
	}
	de = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aE {
		goto Q
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = aE + 1
Q:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
P:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dh != 0 {
		goto R
	}
	di = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aF {
		goto S
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aF + 1
S:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dk
R:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dl != 0 {
		goto T
	}
	dm = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aG {
		goto U
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aG + 1
U:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = do
T:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dp != 0 {
		goto V
	}
	dq = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aH {
		goto W
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aH + 1
W:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ds
V:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dt != 0 {
		goto X
	}
	du = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aI {
		goto Y
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = aI + 1
Y:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dw
X:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dx != 0 {
		goto Z
	}
	dy = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aJ {
		goto aa
	}
	dz = m.G14
	*(*int32)(unsafe.Add(a, uint32(dz))) = aJ + 1
aa:
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dA
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dB != 0 {
		goto ab
	}
	dC = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aK {
		goto ac
	}
	dD = m.G14
	*(*int32)(unsafe.Add(a, uint32(dD))) = aK + 1
ac:
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dF != 0 {
		goto ad
	}
	dG = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < aL {
		goto ae
	}
	dH = m.G14
	*(*int32)(unsafe.Add(a, uint32(dH))) = aL + 1
ae:
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
ad:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dJ != 0 {
		goto af
	}
	dK = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < aM {
		goto ag
	}
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(dL))) = aM + 1
ag:
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dM
af:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dN != 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = E
ah:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dO != 0 {
		goto aj
	}
	dP = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < aO {
		goto ak
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aO + 1
ak:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dR
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dS != 0 {
		goto al
	}
	dT = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < aP {
		goto am
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = aP + 1
am:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dV
al:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dW != 0 {
		goto an
	}
	dX = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aQ {
		goto ao
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = aQ + 1
ao:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dZ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aR != 0 {
		F = aR
		goto ap
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	F = n
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aT != 0 {
		G = aT
		goto ar
	}
	d0 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < aU {
		goto as
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = aU + 1
as:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aV
	G = aV
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aW != 0 {
		f = aW
		g = G
		h = F
		goto b
	}
	d2 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < aX {
		goto at
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = aX + 1
at:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aY
	f = aY
	g = G
	h = F
	goto b
g:
	v = 0
	bq = m.G1
	br = Fn3972(m, l3, l1+l2<<2, b+64, v, b+176, l2, s, bq+13583, v)
	a = m.M
	if br < v {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs != 0 {
		goto au
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w
au:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bt != 0 {
		goto aw
	}
	bu = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < S {
		goto ax
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = S + 1
ax:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bx != 0 {
		goto ay
	}
	by = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < T {
		goto az
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = T + 1
az:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bA
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bB != 0 {
		goto aA
	}
	bC = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < U {
		goto aB
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = U + 1
aB:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bF != 0 {
		goto aC
	}
	bG = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < V {
		goto aD
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = V + 1
aD:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bI
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bJ != 0 {
		goto aE
	}
	bK = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < W {
		goto aF
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = W + 1
aF:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bN != 0 {
		goto aG
	}
	bO = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[5])))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bP != 0 {
		goto aI
	}
	bQ = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Y {
		goto aJ
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = Y + 1
aJ:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bS
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bT != 0 {
		goto aK
	}
	bU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Z {
		goto aL
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = Z + 1
aL:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
aK:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bX != 0 {
		goto aM
	}
	bY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aa {
		goto aN
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aa + 1
aN:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 != 0 {
		goto aO
	}
	b2 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ab {
		goto aP
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab + 1
aP:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b4
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if b5 != 0 {
		goto aQ
	}
	b6 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ac {
		goto aR
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ac + 1
aR:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b8
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if b9 != 0 {
		goto aS
	}
	ca = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ad {
		goto aT
	}
	cb = m.G26
	*(*int32)(unsafe.Add(a, uint32(cb))) = ad + 1
aT:
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cc
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cd != 0 {
		goto aU
	}
	ce = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ae {
		goto aV
	}
	cf = m.G14
	*(*int32)(unsafe.Add(a, uint32(cf))) = ae + 1
aV:
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cg
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ch != 0 {
		goto aW
	}
	ci = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < af {
		goto aX
	}
	cj = m.G14
	*(*int32)(unsafe.Add(a, uint32(cj))) = af + 1
aX:
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cl != 0 {
		goto aY
	}
	cm = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ag {
		goto aZ
	}
	cn = m.G14
	*(*int32)(unsafe.Add(a, uint32(cn))) = ag + 1
aZ:
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cp != 0 {
		goto a0
	}
	cq = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah {
		goto a1
	}
	cr = m.G26
	*(*int32)(unsafe.Add(a, uint32(cr))) = ah + 1
a1:
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
a0:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct != 0 {
		goto a2
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cu != 0 {
		goto a4
	}
	cv = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aj {
		goto a5
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aj + 1
a5:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cy != 0 {
		goto a6
	}
	cz = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ak {
		goto a7
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = ak + 1
a7:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cB
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cC != 0 {
		goto a8
	}
	cD = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < al {
		goto a9
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = al + 1
a9:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
a8:
	am = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if am != 0 {
		j = am
		goto ba
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i
	j = i
ba:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ao != 0 {
		k = ao
		goto bc
	}
	cG = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ap {
		goto bd
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = ap + 1
bd:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
	k = aq
bc:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ar != 0 {
		l = ar
		goto be
	}
	cI = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < as {
		goto bf
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = as + 1
bf:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = at
	l = at
be:
	if 1 < uint32(l2) {
		f = l
		g = k
		h = j
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if cK == 0 {
		bi = l2
		goto i
	}
	z = l2 + 1
	if z == 2 {
		f = l
		g = k
		h = j
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+176+z<<2)))
	if cL == 0 {
		bi = z
		goto i
	}
	f = l
	g = k
	h = j
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Q {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	goto h
q:
	ew = m.Env.PyObject_GetAttr(m, H, aZ)
	a = m.M
	c = ew
	goto r
a:
	bd = m.G1
	Fn3811(m, bd+13554, 2195, bd+1634)
	a = m.M
	be = 0
	goto v
t:
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		bb = K
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba
bi:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn4018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bo, b, bp, e, s, t, P, u, Q, v, bq, br, bs, w, R int32
	var bt, bu, S, bv, bw, bx, by, T, bz, bA, bB, bC, U, bD, bE, bF int32
	var bG, V, bH, bI, bJ, bK, W, bL, bM, bN, bO, x, X, bP, bQ, Y int32
	var bR, bS, bT, bU, Z, bV, bW, bX, bY, aa, bZ, b0, b1, b2, ab, b3 int32
	var b4, b5, b6, ac, b7, b8, b9, ca, ad, cb, cc, cd, ce, ae, cf, cg int32
	var ch, ci, af, cj, ck, cl, cm, ag, cn, co, cp, cq, ah, cr, cs, ct int32
	var y, ai, cu, cv, aj, cw, cx, cy, cz, ak, cA, cB, cC, cD, al, cE int32
	var cF, am, i, an, j, ao, cG, ap, cH, aq, k, ar, cI, as, cJ, at int32
	var l, cK, z, cL, A, au, B, av, cM, C, aw, cN, cO, ax, cP, cQ int32
	var cR, cS, ay, cT, cU, cV, cW, az, cX, cY, cZ, c0, aA, c1, c2, c3 int32
	var c4, aB, c5, c6, c7, c8, D, aC, c9, da, aD, db, dc, dd, de, aE int32
	var df, dg, dh, di, aF, dj, dk, dl, dm, aG, dn, do, dp, dq, aH, dr int32
	var ds, dt, du, aI, dv, dw, dx, dy, aJ, dz, dA, dB, dC, aK, dD, dE int32
	var dF, dG, aL, dH, dI, dJ, dK, aM, dL, dM, dN, E, aN, dO, dP, aO int32
	var dQ, dR, dS, dT, aP, dU, dV, dW, dX, aQ, dY, dZ, aR, n, aS, F int32
	var aT, d0, aU, d1, aV, G, aW, d2, aX, d3, aY, o, d4, d5, d6, f int32
	var g, h, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, aZ, H, eu, a0, ev, ew, c int32
	var I, a1, J, ex, d, a2, ey, ez, a3, a4, a5, a6, a7, a8, a9, K int32
	var ba, bb, bc, bd, be, L, p, bf, bg, bh, bi, q, eA, eB, eC, N int32
	var r, bj, bk, bl, bm, bn int32
	_, _ = d6, eC
	O = 0
	bo = m.G0
	b = bo - 288
	m.G0 = b
	base.MemoryFill(m, b+176, O, int32(104))
	bp = m.G1
	base.MemoryCopy(m, b+64, bp+767072, int32(108))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 7771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+107279, b)
	a = m.M
c:
	N = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(b+176+N)))
	if r == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bl = N + 4
	if bl != 104 {
		N = bl
		goto o
	}
	bm = m.G1
	Fn3811(m, bm+7742, 2223, bm+1634)
	a = m.M
	bn = 0
p:
	m.G0 = b + 288
	return bn
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 7771
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+107279, b+32)
	a = m.M
	goto c
b:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+216))
	el = *(*int32)(unsafe.Add(a, uint32(b)+212))
	em = *(*int32)(unsafe.Add(a, uint32(b)+208))
	en = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	er = *(*int32)(unsafe.Add(a, uint32(b)+188))
	es = *(*int32)(unsafe.Add(a, uint32(b)+184))
	et = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aZ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[6])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if a0 == 0 {
		goto q
	}
	ev = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, H, aZ)
	a = m.M
	c = ev
r:
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		J = I
		goto s
	}
	a1 = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	J = a1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ex = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[7])))
	if d == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
u:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[9])))
	a3 = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if a3 == 0 {
		goto a
	}
	be = a3
v:
	L = 0
w:
	p = *(*int32)(unsafe.Add(a, uint32(b+176+L)))
	if p == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	bh = L + 4
	if bh != 104 {
		L = bh
		goto w
	}
	bn = be
	goto p
f:
	if l2 != 2 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	cM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cM != 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
z:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cN != 0 {
		goto B
	}
	cO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ax {
		goto C
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ax + 1
C:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cQ
B:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cR != 0 {
		goto D
	}
	cS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ay {
		goto E
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = ay + 1
E:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
D:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cV != 0 {
		goto F
	}
	cW = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < az {
		goto G
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = az + 1
G:
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cY
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cZ != 0 {
		goto H
	}
	c0 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aA {
		goto I
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aA + 1
I:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c3 != 0 {
		goto J
	}
	c4 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aB {
		goto K
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aB + 1
K:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c6
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7 != 0 {
		goto L
	}
	c8 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[5])))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = D
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c9 != 0 {
		goto N
	}
	da = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aD {
		goto O
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aD + 1
O:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dc
N:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd != 0 {
		goto P
	}
	de = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aE {
		goto Q
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = aE + 1
Q:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
P:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dh != 0 {
		goto R
	}
	di = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aF {
		goto S
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aF + 1
S:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dk
R:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dl != 0 {
		goto T
	}
	dm = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aG {
		goto U
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aG + 1
U:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = do
T:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dp != 0 {
		goto V
	}
	dq = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aH {
		goto W
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aH + 1
W:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ds
V:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dt != 0 {
		goto X
	}
	du = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aI {
		goto Y
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = aI + 1
Y:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dw
X:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dx != 0 {
		goto Z
	}
	dy = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aJ {
		goto aa
	}
	dz = m.G14
	*(*int32)(unsafe.Add(a, uint32(dz))) = aJ + 1
aa:
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dA
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dB != 0 {
		goto ab
	}
	dC = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aK {
		goto ac
	}
	dD = m.G14
	*(*int32)(unsafe.Add(a, uint32(dD))) = aK + 1
ac:
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dF != 0 {
		goto ad
	}
	dG = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < aL {
		goto ae
	}
	dH = m.G14
	*(*int32)(unsafe.Add(a, uint32(dH))) = aL + 1
ae:
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
ad:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dJ != 0 {
		goto af
	}
	dK = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < aM {
		goto ag
	}
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(dL))) = aM + 1
ag:
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dM
af:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dN != 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = E
ah:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dO != 0 {
		goto aj
	}
	dP = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < aO {
		goto ak
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aO + 1
ak:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dR
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dS != 0 {
		goto al
	}
	dT = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < aP {
		goto am
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = aP + 1
am:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dV
al:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dW != 0 {
		goto an
	}
	dX = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aQ {
		goto ao
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = aQ + 1
ao:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dZ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aR != 0 {
		F = aR
		goto ap
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	F = n
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aT != 0 {
		G = aT
		goto ar
	}
	d0 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < aU {
		goto as
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = aU + 1
as:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aV
	G = aV
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aW != 0 {
		f = aW
		g = G
		h = F
		goto b
	}
	d2 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < aX {
		goto at
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = aX + 1
at:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aY
	f = aY
	g = G
	h = F
	goto b
g:
	v = 0
	bq = m.G1
	br = Fn3972(m, l3, l1+l2<<2, b+64, v, b+176, l2, s, bq+7771, v)
	a = m.M
	if br < v {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs != 0 {
		goto au
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w
au:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bt != 0 {
		goto aw
	}
	bu = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < S {
		goto ax
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = S + 1
ax:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bx != 0 {
		goto ay
	}
	by = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < T {
		goto az
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = T + 1
az:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bA
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bB != 0 {
		goto aA
	}
	bC = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < U {
		goto aB
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = U + 1
aB:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bF != 0 {
		goto aC
	}
	bG = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < V {
		goto aD
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = V + 1
aD:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bI
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bJ != 0 {
		goto aE
	}
	bK = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < W {
		goto aF
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = W + 1
aF:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bN != 0 {
		goto aG
	}
	bO = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[5])))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bP != 0 {
		goto aI
	}
	bQ = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Y {
		goto aJ
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = Y + 1
aJ:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bS
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bT != 0 {
		goto aK
	}
	bU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Z {
		goto aL
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = Z + 1
aL:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
aK:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bX != 0 {
		goto aM
	}
	bY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aa {
		goto aN
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aa + 1
aN:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 != 0 {
		goto aO
	}
	b2 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ab {
		goto aP
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab + 1
aP:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b4
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if b5 != 0 {
		goto aQ
	}
	b6 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ac {
		goto aR
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ac + 1
aR:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b8
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if b9 != 0 {
		goto aS
	}
	ca = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ad {
		goto aT
	}
	cb = m.G26
	*(*int32)(unsafe.Add(a, uint32(cb))) = ad + 1
aT:
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cc
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cd != 0 {
		goto aU
	}
	ce = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ae {
		goto aV
	}
	cf = m.G14
	*(*int32)(unsafe.Add(a, uint32(cf))) = ae + 1
aV:
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cg
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ch != 0 {
		goto aW
	}
	ci = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < af {
		goto aX
	}
	cj = m.G14
	*(*int32)(unsafe.Add(a, uint32(cj))) = af + 1
aX:
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cl != 0 {
		goto aY
	}
	cm = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ag {
		goto aZ
	}
	cn = m.G14
	*(*int32)(unsafe.Add(a, uint32(cn))) = ag + 1
aZ:
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cp != 0 {
		goto a0
	}
	cq = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah {
		goto a1
	}
	cr = m.G26
	*(*int32)(unsafe.Add(a, uint32(cr))) = ah + 1
a1:
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
a0:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct != 0 {
		goto a2
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cu != 0 {
		goto a4
	}
	cv = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aj {
		goto a5
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aj + 1
a5:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cy != 0 {
		goto a6
	}
	cz = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ak {
		goto a7
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = ak + 1
a7:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cB
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cC != 0 {
		goto a8
	}
	cD = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < al {
		goto a9
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = al + 1
a9:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
a8:
	am = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if am != 0 {
		j = am
		goto ba
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i
	j = i
ba:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ao != 0 {
		k = ao
		goto bc
	}
	cG = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ap {
		goto bd
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = ap + 1
bd:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
	k = aq
bc:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ar != 0 {
		l = ar
		goto be
	}
	cI = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < as {
		goto bf
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = as + 1
bf:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = at
	l = at
be:
	if 1 < uint32(l2) {
		f = l
		g = k
		h = j
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if cK == 0 {
		bi = l2
		goto i
	}
	z = l2 + 1
	if z == 2 {
		f = l
		g = k
		h = j
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+176+z<<2)))
	if cL == 0 {
		bi = z
		goto i
	}
	f = l
	g = k
	h = j
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Q {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	goto h
q:
	ew = m.Env.PyObject_GetAttr(m, H, aZ)
	a = m.M
	c = ew
	goto r
a:
	bd = m.G1
	Fn3811(m, bd+7742, 2599, bd+1634)
	a = m.M
	be = 0
	goto v
t:
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		bb = K
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba
bi:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn4019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bo, b, bp, e, s, t, P, u, Q, v, bq, br, bs, w, R int32
	var bt, bu, S, bv, bw, bx, by, T, bz, bA, bB, bC, U, bD, bE, bF int32
	var bG, V, bH, bI, bJ, bK, W, bL, bM, bN, bO, x, X, bP, bQ, Y int32
	var bR, bS, bT, bU, Z, bV, bW, bX, bY, aa, bZ, b0, b1, b2, ab, b3 int32
	var b4, b5, b6, ac, b7, b8, b9, ca, ad, cb, cc, cd, ce, ae, cf, cg int32
	var ch, ci, af, cj, ck, cl, cm, ag, cn, co, cp, cq, ah, cr, cs, ct int32
	var y, ai, cu, cv, aj, cw, cx, cy, cz, ak, cA, cB, cC, cD, al, cE int32
	var cF, am, i, an, j, ao, cG, ap, cH, aq, k, ar, cI, as, cJ, at int32
	var l, cK, z, cL, A, au, B, av, cM, C, aw, cN, cO, ax, cP, cQ int32
	var cR, cS, ay, cT, cU, cV, cW, az, cX, cY, cZ, c0, aA, c1, c2, c3 int32
	var c4, aB, c5, c6, c7, c8, D, aC, c9, da, aD, db, dc, dd, de, aE int32
	var df, dg, dh, di, aF, dj, dk, dl, dm, aG, dn, do, dp, dq, aH, dr int32
	var ds, dt, du, aI, dv, dw, dx, dy, aJ, dz, dA, dB, dC, aK, dD, dE int32
	var dF, dG, aL, dH, dI, dJ, dK, aM, dL, dM, dN, E, aN, dO, dP, aO int32
	var dQ, dR, dS, dT, aP, dU, dV, dW, dX, aQ, dY, dZ, aR, n, aS, F int32
	var aT, d0, aU, d1, aV, G, aW, d2, aX, d3, aY, o, d4, d5, d6, f int32
	var g, h, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, aZ, H, eu, a0, ev, ew, c int32
	var I, a1, J, ex, d, a2, ey, ez, a3, a4, a5, a6, a7, a8, a9, K int32
	var ba, bb, bc, bd, be, L, p, bf, bg, bh, bi, q, eA, eB, eC, N int32
	var r, bj, bk, bl, bm, bn int32
	_, _ = d6, eC
	O = 0
	bo = m.G0
	b = bo - 288
	m.G0 = b
	base.MemoryFill(m, b+176, O, int32(104))
	bp = m.G1
	base.MemoryCopy(m, b+64, bp+767072, int32(108))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 7835
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+107279, b)
	a = m.M
c:
	N = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(b+176+N)))
	if r == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bl = N + 4
	if bl != 104 {
		N = bl
		goto o
	}
	bm = m.G1
	Fn3811(m, bm+7806, 2627, bm+1634)
	a = m.M
	bn = 0
p:
	m.G0 = b + 288
	return bn
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 7835
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+107279, b+32)
	a = m.M
	goto c
b:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+216))
	el = *(*int32)(unsafe.Add(a, uint32(b)+212))
	em = *(*int32)(unsafe.Add(a, uint32(b)+208))
	en = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	er = *(*int32)(unsafe.Add(a, uint32(b)+188))
	es = *(*int32)(unsafe.Add(a, uint32(b)+184))
	et = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aZ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[6])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if a0 == 0 {
		goto q
	}
	ev = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, H, aZ)
	a = m.M
	c = ev
r:
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		J = I
		goto s
	}
	a1 = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	J = a1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ex = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[7])))
	if d == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
u:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[10])))
	a3 = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if a3 == 0 {
		goto a
	}
	be = a3
v:
	L = 0
w:
	p = *(*int32)(unsafe.Add(a, uint32(b+176+L)))
	if p == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	bh = L + 4
	if bh != 104 {
		L = bh
		goto w
	}
	bn = be
	goto p
f:
	if l2 != 2 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	cM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cM != 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
z:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cN != 0 {
		goto B
	}
	cO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ax {
		goto C
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ax + 1
C:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cQ
B:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cR != 0 {
		goto D
	}
	cS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ay {
		goto E
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = ay + 1
E:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
D:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cV != 0 {
		goto F
	}
	cW = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < az {
		goto G
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = az + 1
G:
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cY
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cZ != 0 {
		goto H
	}
	c0 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aA {
		goto I
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aA + 1
I:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c3 != 0 {
		goto J
	}
	c4 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aB {
		goto K
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aB + 1
K:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c6
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7 != 0 {
		goto L
	}
	c8 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[5])))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = D
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c9 != 0 {
		goto N
	}
	da = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aD {
		goto O
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aD + 1
O:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dc
N:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd != 0 {
		goto P
	}
	de = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aE {
		goto Q
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = aE + 1
Q:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
P:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dh != 0 {
		goto R
	}
	di = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aF {
		goto S
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aF + 1
S:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dk
R:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dl != 0 {
		goto T
	}
	dm = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aG {
		goto U
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aG + 1
U:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = do
T:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dp != 0 {
		goto V
	}
	dq = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aH {
		goto W
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aH + 1
W:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ds
V:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dt != 0 {
		goto X
	}
	du = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aI {
		goto Y
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = aI + 1
Y:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dw
X:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dx != 0 {
		goto Z
	}
	dy = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aJ {
		goto aa
	}
	dz = m.G14
	*(*int32)(unsafe.Add(a, uint32(dz))) = aJ + 1
aa:
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dA
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dB != 0 {
		goto ab
	}
	dC = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aK {
		goto ac
	}
	dD = m.G14
	*(*int32)(unsafe.Add(a, uint32(dD))) = aK + 1
ac:
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dF != 0 {
		goto ad
	}
	dG = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < aL {
		goto ae
	}
	dH = m.G14
	*(*int32)(unsafe.Add(a, uint32(dH))) = aL + 1
ae:
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
ad:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dJ != 0 {
		goto af
	}
	dK = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < aM {
		goto ag
	}
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(dL))) = aM + 1
ag:
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dM
af:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dN != 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = E
ah:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dO != 0 {
		goto aj
	}
	dP = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < aO {
		goto ak
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aO + 1
ak:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dR
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dS != 0 {
		goto al
	}
	dT = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < aP {
		goto am
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = aP + 1
am:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dV
al:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dW != 0 {
		goto an
	}
	dX = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aQ {
		goto ao
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = aQ + 1
ao:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dZ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aR != 0 {
		F = aR
		goto ap
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	F = n
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aT != 0 {
		G = aT
		goto ar
	}
	d0 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < aU {
		goto as
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = aU + 1
as:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aV
	G = aV
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aW != 0 {
		f = aW
		g = G
		h = F
		goto b
	}
	d2 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < aX {
		goto at
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = aX + 1
at:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aY
	f = aY
	g = G
	h = F
	goto b
g:
	v = 0
	bq = m.G1
	br = Fn3972(m, l3, l1+l2<<2, b+64, v, b+176, l2, s, bq+7835, v)
	a = m.M
	if br < v {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs != 0 {
		goto au
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w
au:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bt != 0 {
		goto aw
	}
	bu = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < S {
		goto ax
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = S + 1
ax:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bx != 0 {
		goto ay
	}
	by = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < T {
		goto az
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = T + 1
az:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bA
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bB != 0 {
		goto aA
	}
	bC = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < U {
		goto aB
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = U + 1
aB:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bF != 0 {
		goto aC
	}
	bG = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < V {
		goto aD
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = V + 1
aD:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bI
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bJ != 0 {
		goto aE
	}
	bK = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < W {
		goto aF
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = W + 1
aF:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bN != 0 {
		goto aG
	}
	bO = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[5])))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bP != 0 {
		goto aI
	}
	bQ = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Y {
		goto aJ
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = Y + 1
aJ:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bS
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bT != 0 {
		goto aK
	}
	bU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Z {
		goto aL
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = Z + 1
aL:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
aK:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bX != 0 {
		goto aM
	}
	bY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aa {
		goto aN
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aa + 1
aN:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 != 0 {
		goto aO
	}
	b2 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ab {
		goto aP
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab + 1
aP:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b4
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if b5 != 0 {
		goto aQ
	}
	b6 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ac {
		goto aR
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ac + 1
aR:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b8
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if b9 != 0 {
		goto aS
	}
	ca = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ad {
		goto aT
	}
	cb = m.G26
	*(*int32)(unsafe.Add(a, uint32(cb))) = ad + 1
aT:
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cc
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cd != 0 {
		goto aU
	}
	ce = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ae {
		goto aV
	}
	cf = m.G14
	*(*int32)(unsafe.Add(a, uint32(cf))) = ae + 1
aV:
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cg
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ch != 0 {
		goto aW
	}
	ci = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < af {
		goto aX
	}
	cj = m.G14
	*(*int32)(unsafe.Add(a, uint32(cj))) = af + 1
aX:
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cl != 0 {
		goto aY
	}
	cm = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ag {
		goto aZ
	}
	cn = m.G14
	*(*int32)(unsafe.Add(a, uint32(cn))) = ag + 1
aZ:
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cp != 0 {
		goto a0
	}
	cq = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah {
		goto a1
	}
	cr = m.G26
	*(*int32)(unsafe.Add(a, uint32(cr))) = ah + 1
a1:
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
a0:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct != 0 {
		goto a2
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cu != 0 {
		goto a4
	}
	cv = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aj {
		goto a5
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aj + 1
a5:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cy != 0 {
		goto a6
	}
	cz = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ak {
		goto a7
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = ak + 1
a7:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cB
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cC != 0 {
		goto a8
	}
	cD = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < al {
		goto a9
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = al + 1
a9:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
a8:
	am = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if am != 0 {
		j = am
		goto ba
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i
	j = i
ba:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ao != 0 {
		k = ao
		goto bc
	}
	cG = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ap {
		goto bd
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = ap + 1
bd:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
	k = aq
bc:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ar != 0 {
		l = ar
		goto be
	}
	cI = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < as {
		goto bf
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = as + 1
bf:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = at
	l = at
be:
	if 1 < uint32(l2) {
		f = l
		g = k
		h = j
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if cK == 0 {
		bi = l2
		goto i
	}
	z = l2 + 1
	if z == 2 {
		f = l
		g = k
		h = j
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+176+z<<2)))
	if cL == 0 {
		bi = z
		goto i
	}
	f = l
	g = k
	h = j
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Q {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	goto h
q:
	ew = m.Env.PyObject_GetAttr(m, H, aZ)
	a = m.M
	c = ew
	goto r
a:
	bd = m.G1
	Fn3811(m, bd+7806, 3003, bd+1634)
	a = m.M
	be = 0
	goto v
t:
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		bb = K
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba
bi:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn4020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bo, b, bp, e, s, t, P, u, Q, v, bq, br, bs, w, R int32
	var bt, bu, S, bv, bw, bx, by, T, bz, bA, bB, bC, U, bD, bE, bF int32
	var bG, V, bH, bI, bJ, bK, W, bL, bM, bN, bO, x, X, bP, bQ, Y int32
	var bR, bS, bT, bU, Z, bV, bW, bX, bY, aa, bZ, b0, b1, b2, ab, b3 int32
	var b4, b5, b6, ac, b7, b8, b9, ca, ad, cb, cc, cd, ce, ae, cf, cg int32
	var ch, ci, af, cj, ck, cl, cm, ag, cn, co, cp, cq, ah, cr, cs, ct int32
	var y, ai, cu, cv, aj, cw, cx, cy, cz, ak, cA, cB, cC, cD, al, cE int32
	var cF, am, i, an, j, ao, cG, ap, cH, aq, k, ar, cI, as, cJ, at int32
	var l, cK, z, cL, A, au, B, av, cM, C, aw, cN, cO, ax, cP, cQ int32
	var cR, cS, ay, cT, cU, cV, cW, az, cX, cY, cZ, c0, aA, c1, c2, c3 int32
	var c4, aB, c5, c6, c7, c8, D, aC, c9, da, aD, db, dc, dd, de, aE int32
	var df, dg, dh, di, aF, dj, dk, dl, dm, aG, dn, do, dp, dq, aH, dr int32
	var ds, dt, du, aI, dv, dw, dx, dy, aJ, dz, dA, dB, dC, aK, dD, dE int32
	var dF, dG, aL, dH, dI, dJ, dK, aM, dL, dM, dN, E, aN, dO, dP, aO int32
	var dQ, dR, dS, dT, aP, dU, dV, dW, dX, aQ, dY, dZ, aR, n, aS, F int32
	var aT, d0, aU, d1, aV, G, aW, d2, aX, d3, aY, o, d4, d5, d6, f int32
	var g, h, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, aZ, H, eu, a0, ev, ew, c int32
	var I, a1, J, ex, d, a2, ey, ez, a3, a4, a5, a6, a7, a8, a9, K int32
	var ba, bb, bc, bd, be, L, p, bf, bg, bh, bi, q, eA, eB, eC, N int32
	var r, bj, bk, bl, bm, bn int32
	_, _ = d6, eC
	O = 0
	bo = m.G0
	b = bo - 288
	m.G0 = b
	base.MemoryFill(m, b+176, O, int32(104))
	bp = m.G1
	base.MemoryCopy(m, b+64, bp+767072, int32(108))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 63660
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+107279, b)
	a = m.M
c:
	N = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(b+176+N)))
	if r == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bl = N + 4
	if bl != 104 {
		N = bl
		goto o
	}
	bm = m.G1
	Fn3811(m, bm+63631, 3031, bm+1634)
	a = m.M
	bn = 0
p:
	m.G0 = b + 288
	return bn
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 63660
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+107279, b+32)
	a = m.M
	goto c
b:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+216))
	el = *(*int32)(unsafe.Add(a, uint32(b)+212))
	em = *(*int32)(unsafe.Add(a, uint32(b)+208))
	en = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	er = *(*int32)(unsafe.Add(a, uint32(b)+188))
	es = *(*int32)(unsafe.Add(a, uint32(b)+184))
	et = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aZ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[6])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if a0 == 0 {
		goto q
	}
	ev = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, H, aZ)
	a = m.M
	c = ev
r:
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		J = I
		goto s
	}
	a1 = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	J = a1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ex = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[7])))
	if d == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
u:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[11])))
	a3 = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if a3 == 0 {
		goto a
	}
	be = a3
v:
	L = 0
w:
	p = *(*int32)(unsafe.Add(a, uint32(b+176+L)))
	if p == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	bh = L + 4
	if bh != 104 {
		L = bh
		goto w
	}
	bn = be
	goto p
f:
	if l2 != 2 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	cM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cM != 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
z:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cN != 0 {
		goto B
	}
	cO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ax {
		goto C
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ax + 1
C:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cQ
B:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cR != 0 {
		goto D
	}
	cS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ay {
		goto E
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = ay + 1
E:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
D:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cV != 0 {
		goto F
	}
	cW = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < az {
		goto G
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = az + 1
G:
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cY
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cZ != 0 {
		goto H
	}
	c0 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aA {
		goto I
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aA + 1
I:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c3 != 0 {
		goto J
	}
	c4 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aB {
		goto K
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aB + 1
K:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c6
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7 != 0 {
		goto L
	}
	c8 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[5])))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = D
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c9 != 0 {
		goto N
	}
	da = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aD {
		goto O
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aD + 1
O:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dc
N:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd != 0 {
		goto P
	}
	de = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aE {
		goto Q
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = aE + 1
Q:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
P:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dh != 0 {
		goto R
	}
	di = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aF {
		goto S
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aF + 1
S:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dk
R:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dl != 0 {
		goto T
	}
	dm = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aG {
		goto U
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aG + 1
U:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = do
T:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dp != 0 {
		goto V
	}
	dq = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aH {
		goto W
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aH + 1
W:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ds
V:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dt != 0 {
		goto X
	}
	du = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aI {
		goto Y
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = aI + 1
Y:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dw
X:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dx != 0 {
		goto Z
	}
	dy = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aJ {
		goto aa
	}
	dz = m.G14
	*(*int32)(unsafe.Add(a, uint32(dz))) = aJ + 1
aa:
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dA
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dB != 0 {
		goto ab
	}
	dC = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aK {
		goto ac
	}
	dD = m.G14
	*(*int32)(unsafe.Add(a, uint32(dD))) = aK + 1
ac:
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dF != 0 {
		goto ad
	}
	dG = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < aL {
		goto ae
	}
	dH = m.G14
	*(*int32)(unsafe.Add(a, uint32(dH))) = aL + 1
ae:
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
ad:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dJ != 0 {
		goto af
	}
	dK = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < aM {
		goto ag
	}
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(dL))) = aM + 1
ag:
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dM
af:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dN != 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = E
ah:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dO != 0 {
		goto aj
	}
	dP = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < aO {
		goto ak
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aO + 1
ak:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dR
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dS != 0 {
		goto al
	}
	dT = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < aP {
		goto am
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = aP + 1
am:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dV
al:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dW != 0 {
		goto an
	}
	dX = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aQ {
		goto ao
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = aQ + 1
ao:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dZ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aR != 0 {
		F = aR
		goto ap
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	F = n
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aT != 0 {
		G = aT
		goto ar
	}
	d0 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < aU {
		goto as
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = aU + 1
as:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aV
	G = aV
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aW != 0 {
		f = aW
		g = G
		h = F
		goto b
	}
	d2 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < aX {
		goto at
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = aX + 1
at:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aY
	f = aY
	g = G
	h = F
	goto b
g:
	v = 0
	bq = m.G1
	br = Fn3972(m, l3, l1+l2<<2, b+64, v, b+176, l2, s, bq+63660, v)
	a = m.M
	if br < v {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs != 0 {
		goto au
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w
au:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bt != 0 {
		goto aw
	}
	bu = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < S {
		goto ax
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = S + 1
ax:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bx != 0 {
		goto ay
	}
	by = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < T {
		goto az
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = T + 1
az:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bA
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bB != 0 {
		goto aA
	}
	bC = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < U {
		goto aB
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = U + 1
aB:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bF != 0 {
		goto aC
	}
	bG = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < V {
		goto aD
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = V + 1
aD:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bI
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bJ != 0 {
		goto aE
	}
	bK = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < W {
		goto aF
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = W + 1
aF:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bN != 0 {
		goto aG
	}
	bO = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[5])))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bP != 0 {
		goto aI
	}
	bQ = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Y {
		goto aJ
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = Y + 1
aJ:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bS
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bT != 0 {
		goto aK
	}
	bU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Z {
		goto aL
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = Z + 1
aL:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
aK:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bX != 0 {
		goto aM
	}
	bY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aa {
		goto aN
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aa + 1
aN:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 != 0 {
		goto aO
	}
	b2 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ab {
		goto aP
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab + 1
aP:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b4
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if b5 != 0 {
		goto aQ
	}
	b6 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ac {
		goto aR
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ac + 1
aR:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b8
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if b9 != 0 {
		goto aS
	}
	ca = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ad {
		goto aT
	}
	cb = m.G26
	*(*int32)(unsafe.Add(a, uint32(cb))) = ad + 1
aT:
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cc
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cd != 0 {
		goto aU
	}
	ce = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ae {
		goto aV
	}
	cf = m.G14
	*(*int32)(unsafe.Add(a, uint32(cf))) = ae + 1
aV:
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cg
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ch != 0 {
		goto aW
	}
	ci = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < af {
		goto aX
	}
	cj = m.G14
	*(*int32)(unsafe.Add(a, uint32(cj))) = af + 1
aX:
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cl != 0 {
		goto aY
	}
	cm = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ag {
		goto aZ
	}
	cn = m.G14
	*(*int32)(unsafe.Add(a, uint32(cn))) = ag + 1
aZ:
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cp != 0 {
		goto a0
	}
	cq = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah {
		goto a1
	}
	cr = m.G26
	*(*int32)(unsafe.Add(a, uint32(cr))) = ah + 1
a1:
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
a0:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct != 0 {
		goto a2
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cu != 0 {
		goto a4
	}
	cv = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aj {
		goto a5
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aj + 1
a5:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cy != 0 {
		goto a6
	}
	cz = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ak {
		goto a7
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = ak + 1
a7:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cB
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cC != 0 {
		goto a8
	}
	cD = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < al {
		goto a9
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = al + 1
a9:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
a8:
	am = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if am != 0 {
		j = am
		goto ba
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i
	j = i
ba:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ao != 0 {
		k = ao
		goto bc
	}
	cG = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ap {
		goto bd
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = ap + 1
bd:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
	k = aq
bc:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ar != 0 {
		l = ar
		goto be
	}
	cI = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < as {
		goto bf
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = as + 1
bf:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = at
	l = at
be:
	if 1 < uint32(l2) {
		f = l
		g = k
		h = j
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if cK == 0 {
		bi = l2
		goto i
	}
	z = l2 + 1
	if z == 2 {
		f = l
		g = k
		h = j
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+176+z<<2)))
	if cL == 0 {
		bi = z
		goto i
	}
	f = l
	g = k
	h = j
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Q {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	goto h
q:
	ew = m.Env.PyObject_GetAttr(m, H, aZ)
	a = m.M
	c = ew
	goto r
a:
	bd = m.G1
	Fn3811(m, bd+63631, 3402, bd+1634)
	a = m.M
	be = 0
	goto v
t:
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		bb = K
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba
bi:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn4021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bo, b, bp, e, s, t, P, u, Q, v, bq, br, bs, w, R int32
	var bt, bu, S, bv, bw, bx, by, T, bz, bA, bB, bC, U, bD, bE, bF int32
	var bG, V, bH, bI, bJ, bK, W, bL, bM, bN, bO, x, X, bP, bQ, Y int32
	var bR, bS, bT, bU, Z, bV, bW, bX, bY, aa, bZ, b0, b1, b2, ab, b3 int32
	var b4, b5, b6, ac, b7, b8, b9, ca, ad, cb, cc, cd, ce, ae, cf, cg int32
	var ch, ci, af, cj, ck, cl, cm, ag, cn, co, cp, cq, ah, cr, cs, ct int32
	var y, ai, cu, cv, aj, cw, cx, cy, cz, ak, cA, cB, cC, cD, al, cE int32
	var cF, am, i, an, j, ao, cG, ap, cH, aq, k, ar, cI, as, cJ, at int32
	var l, cK, z, cL, A, au, B, av, cM, C, aw, cN, cO, ax, cP, cQ int32
	var cR, cS, ay, cT, cU, cV, cW, az, cX, cY, cZ, c0, aA, c1, c2, c3 int32
	var c4, aB, c5, c6, c7, c8, D, aC, c9, da, aD, db, dc, dd, de, aE int32
	var df, dg, dh, di, aF, dj, dk, dl, dm, aG, dn, do, dp, dq, aH, dr int32
	var ds, dt, du, aI, dv, dw, dx, dy, aJ, dz, dA, dB, dC, aK, dD, dE int32
	var dF, dG, aL, dH, dI, dJ, dK, aM, dL, dM, dN, E, aN, dO, dP, aO int32
	var dQ, dR, dS, dT, aP, dU, dV, dW, dX, aQ, dY, dZ, aR, n, aS, F int32
	var aT, d0, aU, d1, aV, G, aW, d2, aX, d3, aY, o, d4, d5, d6, f int32
	var g, h, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, aZ, H, eu, a0, ev, ew, c int32
	var I, a1, J, ex, d, a2, ey, ez, a3, a4, a5, a6, a7, a8, a9, K int32
	var ba, bb, bc, bd, be, L, p, bf, bg, bh, bi, q, eA, eB, eC, N int32
	var r, bj, bk, bl, bm, bn int32
	_, _ = d6, eC
	O = 0
	bo = m.G0
	b = bo - 288
	m.G0 = b
	base.MemoryFill(m, b+176, O, int32(104))
	bp = m.G1
	base.MemoryCopy(m, b+64, bp+767072, int32(108))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 20840
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+107279, b)
	a = m.M
c:
	N = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(b+176+N)))
	if r == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bl = N + 4
	if bl != 104 {
		N = bl
		goto o
	}
	bm = m.G1
	Fn3811(m, bm+20811, 3430, bm+1634)
	a = m.M
	bn = 0
p:
	m.G0 = b + 288
	return bn
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 20840
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+107279, b+32)
	a = m.M
	goto c
b:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+216))
	el = *(*int32)(unsafe.Add(a, uint32(b)+212))
	em = *(*int32)(unsafe.Add(a, uint32(b)+208))
	en = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	er = *(*int32)(unsafe.Add(a, uint32(b)+188))
	es = *(*int32)(unsafe.Add(a, uint32(b)+184))
	et = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aZ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[6])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if a0 == 0 {
		goto q
	}
	ev = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, H, aZ)
	a = m.M
	c = ev
r:
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		J = I
		goto s
	}
	a1 = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	J = a1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ex = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[7])))
	if d == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
u:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[12])))
	a3 = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if a3 == 0 {
		goto a
	}
	be = a3
v:
	L = 0
w:
	p = *(*int32)(unsafe.Add(a, uint32(b+176+L)))
	if p == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	bh = L + 4
	if bh != 104 {
		L = bh
		goto w
	}
	bn = be
	goto p
f:
	if l2 != 2 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	cM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cM != 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
z:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cN != 0 {
		goto B
	}
	cO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ax {
		goto C
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ax + 1
C:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cQ
B:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cR != 0 {
		goto D
	}
	cS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ay {
		goto E
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = ay + 1
E:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
D:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cV != 0 {
		goto F
	}
	cW = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < az {
		goto G
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = az + 1
G:
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cY
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cZ != 0 {
		goto H
	}
	c0 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aA {
		goto I
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aA + 1
I:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c3 != 0 {
		goto J
	}
	c4 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aB {
		goto K
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aB + 1
K:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c6
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7 != 0 {
		goto L
	}
	c8 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[5])))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = D
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c9 != 0 {
		goto N
	}
	da = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aD {
		goto O
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aD + 1
O:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dc
N:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd != 0 {
		goto P
	}
	de = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aE {
		goto Q
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = aE + 1
Q:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
P:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dh != 0 {
		goto R
	}
	di = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aF {
		goto S
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aF + 1
S:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dk
R:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dl != 0 {
		goto T
	}
	dm = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aG {
		goto U
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aG + 1
U:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = do
T:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dp != 0 {
		goto V
	}
	dq = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aH {
		goto W
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aH + 1
W:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ds
V:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dt != 0 {
		goto X
	}
	du = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aI {
		goto Y
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = aI + 1
Y:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dw
X:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dx != 0 {
		goto Z
	}
	dy = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aJ {
		goto aa
	}
	dz = m.G14
	*(*int32)(unsafe.Add(a, uint32(dz))) = aJ + 1
aa:
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dA
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dB != 0 {
		goto ab
	}
	dC = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aK {
		goto ac
	}
	dD = m.G14
	*(*int32)(unsafe.Add(a, uint32(dD))) = aK + 1
ac:
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dF != 0 {
		goto ad
	}
	dG = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < aL {
		goto ae
	}
	dH = m.G14
	*(*int32)(unsafe.Add(a, uint32(dH))) = aL + 1
ae:
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
ad:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dJ != 0 {
		goto af
	}
	dK = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < aM {
		goto ag
	}
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(dL))) = aM + 1
ag:
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dM
af:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dN != 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = E
ah:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dO != 0 {
		goto aj
	}
	dP = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < aO {
		goto ak
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aO + 1
ak:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dR
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dS != 0 {
		goto al
	}
	dT = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < aP {
		goto am
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = aP + 1
am:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dV
al:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dW != 0 {
		goto an
	}
	dX = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aQ {
		goto ao
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = aQ + 1
ao:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dZ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aR != 0 {
		F = aR
		goto ap
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	F = n
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aT != 0 {
		G = aT
		goto ar
	}
	d0 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < aU {
		goto as
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = aU + 1
as:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aV
	G = aV
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aW != 0 {
		f = aW
		g = G
		h = F
		goto b
	}
	d2 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < aX {
		goto at
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = aX + 1
at:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aY
	f = aY
	g = G
	h = F
	goto b
g:
	v = 0
	bq = m.G1
	br = Fn3972(m, l3, l1+l2<<2, b+64, v, b+176, l2, s, bq+20840, v)
	a = m.M
	if br < v {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs != 0 {
		goto au
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w
au:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bt != 0 {
		goto aw
	}
	bu = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < S {
		goto ax
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = S + 1
ax:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bx != 0 {
		goto ay
	}
	by = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < T {
		goto az
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = T + 1
az:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bA
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bB != 0 {
		goto aA
	}
	bC = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < U {
		goto aB
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = U + 1
aB:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bF != 0 {
		goto aC
	}
	bG = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < V {
		goto aD
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = V + 1
aD:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bI
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bJ != 0 {
		goto aE
	}
	bK = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < W {
		goto aF
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = W + 1
aF:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bN != 0 {
		goto aG
	}
	bO = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[5])))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bP != 0 {
		goto aI
	}
	bQ = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Y {
		goto aJ
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = Y + 1
aJ:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bS
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bT != 0 {
		goto aK
	}
	bU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Z {
		goto aL
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = Z + 1
aL:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
aK:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bX != 0 {
		goto aM
	}
	bY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aa {
		goto aN
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aa + 1
aN:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 != 0 {
		goto aO
	}
	b2 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ab {
		goto aP
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab + 1
aP:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b4
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if b5 != 0 {
		goto aQ
	}
	b6 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ac {
		goto aR
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ac + 1
aR:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b8
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if b9 != 0 {
		goto aS
	}
	ca = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ad {
		goto aT
	}
	cb = m.G26
	*(*int32)(unsafe.Add(a, uint32(cb))) = ad + 1
aT:
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cc
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cd != 0 {
		goto aU
	}
	ce = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ae {
		goto aV
	}
	cf = m.G14
	*(*int32)(unsafe.Add(a, uint32(cf))) = ae + 1
aV:
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cg
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ch != 0 {
		goto aW
	}
	ci = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < af {
		goto aX
	}
	cj = m.G14
	*(*int32)(unsafe.Add(a, uint32(cj))) = af + 1
aX:
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cl != 0 {
		goto aY
	}
	cm = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ag {
		goto aZ
	}
	cn = m.G14
	*(*int32)(unsafe.Add(a, uint32(cn))) = ag + 1
aZ:
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cp != 0 {
		goto a0
	}
	cq = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah {
		goto a1
	}
	cr = m.G26
	*(*int32)(unsafe.Add(a, uint32(cr))) = ah + 1
a1:
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
a0:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct != 0 {
		goto a2
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cu != 0 {
		goto a4
	}
	cv = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aj {
		goto a5
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aj + 1
a5:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cy != 0 {
		goto a6
	}
	cz = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ak {
		goto a7
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = ak + 1
a7:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cB
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cC != 0 {
		goto a8
	}
	cD = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < al {
		goto a9
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = al + 1
a9:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
a8:
	am = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if am != 0 {
		j = am
		goto ba
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i
	j = i
ba:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ao != 0 {
		k = ao
		goto bc
	}
	cG = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ap {
		goto bd
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = ap + 1
bd:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
	k = aq
bc:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ar != 0 {
		l = ar
		goto be
	}
	cI = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < as {
		goto bf
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = as + 1
bf:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = at
	l = at
be:
	if 1 < uint32(l2) {
		f = l
		g = k
		h = j
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if cK == 0 {
		bi = l2
		goto i
	}
	z = l2 + 1
	if z == 2 {
		f = l
		g = k
		h = j
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+176+z<<2)))
	if cL == 0 {
		bi = z
		goto i
	}
	f = l
	g = k
	h = j
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Q {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	goto h
q:
	ew = m.Env.PyObject_GetAttr(m, H, aZ)
	a = m.M
	c = ew
	goto r
a:
	bd = m.G1
	Fn3811(m, bd+20811, 3801, bd+1634)
	a = m.M
	be = 0
	goto v
t:
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		bb = K
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba
bi:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn4022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bo, b, bp, e, s, t, P, u, Q, v, bq, br, bs, w, R int32
	var bt, bu, S, bv, bw, bx, by, T, bz, bA, bB, bC, U, bD, bE, bF int32
	var bG, V, bH, bI, bJ, bK, W, bL, bM, bN, bO, x, X, bP, bQ, Y int32
	var bR, bS, bT, bU, Z, bV, bW, bX, bY, aa, bZ, b0, b1, b2, ab, b3 int32
	var b4, b5, b6, ac, b7, b8, b9, ca, ad, cb, cc, cd, ce, ae, cf, cg int32
	var ch, ci, af, cj, ck, cl, cm, ag, cn, co, cp, cq, ah, cr, cs, ct int32
	var y, ai, cu, cv, aj, cw, cx, cy, cz, ak, cA, cB, cC, cD, al, cE int32
	var cF, am, i, an, j, ao, cG, ap, cH, aq, k, ar, cI, as, cJ, at int32
	var l, cK, z, cL, A, au, B, av, cM, C, aw, cN, cO, ax, cP, cQ int32
	var cR, cS, ay, cT, cU, cV, cW, az, cX, cY, cZ, c0, aA, c1, c2, c3 int32
	var c4, aB, c5, c6, c7, c8, D, aC, c9, da, aD, db, dc, dd, de, aE int32
	var df, dg, dh, di, aF, dj, dk, dl, dm, aG, dn, do, dp, dq, aH, dr int32
	var ds, dt, du, aI, dv, dw, dx, dy, aJ, dz, dA, dB, dC, aK, dD, dE int32
	var dF, dG, aL, dH, dI, dJ, dK, aM, dL, dM, dN, E, aN, dO, dP, aO int32
	var dQ, dR, dS, dT, aP, dU, dV, dW, dX, aQ, dY, dZ, aR, n, aS, F int32
	var aT, d0, aU, d1, aV, G, aW, d2, aX, d3, aY, o, d4, d5, d6, f int32
	var g, h, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, aZ, H, eu, a0, ev, ew, c int32
	var I, a1, J, ex, d, a2, ey, ez, a3, a4, a5, a6, a7, a8, a9, K int32
	var ba, bb, bc, bd, be, L, p, bf, bg, bh, bi, q, eA, eB, eC, N int32
	var r, bj, bk, bl, bm, bn int32
	_, _ = d6, eC
	O = 0
	bo = m.G0
	b = bo - 288
	m.G0 = b
	base.MemoryFill(m, b+176, O, int32(104))
	bp = m.G1
	base.MemoryCopy(m, b+64, bp+767072, int32(108))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 80028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+107279, b)
	a = m.M
c:
	N = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(b+176+N)))
	if r == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bl = N + 4
	if bl != 104 {
		N = bl
		goto o
	}
	bm = m.G1
	Fn3811(m, bm+79999, 3829, bm+1634)
	a = m.M
	bn = 0
p:
	m.G0 = b + 288
	return bn
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 80028
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+107279, b+32)
	a = m.M
	goto c
b:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+216))
	el = *(*int32)(unsafe.Add(a, uint32(b)+212))
	em = *(*int32)(unsafe.Add(a, uint32(b)+208))
	en = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	er = *(*int32)(unsafe.Add(a, uint32(b)+188))
	es = *(*int32)(unsafe.Add(a, uint32(b)+184))
	et = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aZ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[6])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if a0 == 0 {
		goto q
	}
	ev = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, H, aZ)
	a = m.M
	c = ev
r:
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		J = I
		goto s
	}
	a1 = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	J = a1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ex = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[7])))
	if d == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
u:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[13])))
	a3 = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if a3 == 0 {
		goto a
	}
	be = a3
v:
	L = 0
w:
	p = *(*int32)(unsafe.Add(a, uint32(b+176+L)))
	if p == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	bh = L + 4
	if bh != 104 {
		L = bh
		goto w
	}
	bn = be
	goto p
f:
	if l2 != 2 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	cM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cM != 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
z:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cN != 0 {
		goto B
	}
	cO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ax {
		goto C
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ax + 1
C:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cQ
B:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cR != 0 {
		goto D
	}
	cS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ay {
		goto E
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = ay + 1
E:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
D:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cV != 0 {
		goto F
	}
	cW = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < az {
		goto G
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = az + 1
G:
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cY
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cZ != 0 {
		goto H
	}
	c0 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aA {
		goto I
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aA + 1
I:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c3 != 0 {
		goto J
	}
	c4 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aB {
		goto K
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aB + 1
K:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c6
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7 != 0 {
		goto L
	}
	c8 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[5])))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = D
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c9 != 0 {
		goto N
	}
	da = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aD {
		goto O
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aD + 1
O:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dc
N:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd != 0 {
		goto P
	}
	de = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aE {
		goto Q
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = aE + 1
Q:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
P:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dh != 0 {
		goto R
	}
	di = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aF {
		goto S
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aF + 1
S:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dk
R:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dl != 0 {
		goto T
	}
	dm = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aG {
		goto U
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aG + 1
U:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = do
T:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dp != 0 {
		goto V
	}
	dq = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aH {
		goto W
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aH + 1
W:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ds
V:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dt != 0 {
		goto X
	}
	du = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aI {
		goto Y
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = aI + 1
Y:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dw
X:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dx != 0 {
		goto Z
	}
	dy = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aJ {
		goto aa
	}
	dz = m.G14
	*(*int32)(unsafe.Add(a, uint32(dz))) = aJ + 1
aa:
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dA
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dB != 0 {
		goto ab
	}
	dC = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aK {
		goto ac
	}
	dD = m.G14
	*(*int32)(unsafe.Add(a, uint32(dD))) = aK + 1
ac:
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dF != 0 {
		goto ad
	}
	dG = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < aL {
		goto ae
	}
	dH = m.G14
	*(*int32)(unsafe.Add(a, uint32(dH))) = aL + 1
ae:
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
ad:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dJ != 0 {
		goto af
	}
	dK = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < aM {
		goto ag
	}
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(dL))) = aM + 1
ag:
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dM
af:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dN != 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = E
ah:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dO != 0 {
		goto aj
	}
	dP = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < aO {
		goto ak
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aO + 1
ak:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dR
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dS != 0 {
		goto al
	}
	dT = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < aP {
		goto am
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = aP + 1
am:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dV
al:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dW != 0 {
		goto an
	}
	dX = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aQ {
		goto ao
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = aQ + 1
ao:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dZ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aR != 0 {
		F = aR
		goto ap
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	F = n
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aT != 0 {
		G = aT
		goto ar
	}
	d0 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < aU {
		goto as
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = aU + 1
as:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aV
	G = aV
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aW != 0 {
		f = aW
		g = G
		h = F
		goto b
	}
	d2 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < aX {
		goto at
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = aX + 1
at:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aY
	f = aY
	g = G
	h = F
	goto b
g:
	v = 0
	bq = m.G1
	br = Fn3972(m, l3, l1+l2<<2, b+64, v, b+176, l2, s, bq+80028, v)
	a = m.M
	if br < v {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs != 0 {
		goto au
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w
au:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bt != 0 {
		goto aw
	}
	bu = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < S {
		goto ax
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = S + 1
ax:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bx != 0 {
		goto ay
	}
	by = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < T {
		goto az
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = T + 1
az:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bA
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bB != 0 {
		goto aA
	}
	bC = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < U {
		goto aB
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = U + 1
aB:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bF != 0 {
		goto aC
	}
	bG = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < V {
		goto aD
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = V + 1
aD:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bI
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bJ != 0 {
		goto aE
	}
	bK = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < W {
		goto aF
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = W + 1
aF:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bN != 0 {
		goto aG
	}
	bO = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[5])))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bP != 0 {
		goto aI
	}
	bQ = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Y {
		goto aJ
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = Y + 1
aJ:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bS
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bT != 0 {
		goto aK
	}
	bU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Z {
		goto aL
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = Z + 1
aL:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
aK:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bX != 0 {
		goto aM
	}
	bY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aa {
		goto aN
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aa + 1
aN:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 != 0 {
		goto aO
	}
	b2 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ab {
		goto aP
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab + 1
aP:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b4
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if b5 != 0 {
		goto aQ
	}
	b6 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ac {
		goto aR
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ac + 1
aR:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b8
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if b9 != 0 {
		goto aS
	}
	ca = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ad {
		goto aT
	}
	cb = m.G26
	*(*int32)(unsafe.Add(a, uint32(cb))) = ad + 1
aT:
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cc
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cd != 0 {
		goto aU
	}
	ce = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ae {
		goto aV
	}
	cf = m.G14
	*(*int32)(unsafe.Add(a, uint32(cf))) = ae + 1
aV:
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cg
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ch != 0 {
		goto aW
	}
	ci = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < af {
		goto aX
	}
	cj = m.G14
	*(*int32)(unsafe.Add(a, uint32(cj))) = af + 1
aX:
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cl != 0 {
		goto aY
	}
	cm = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ag {
		goto aZ
	}
	cn = m.G14
	*(*int32)(unsafe.Add(a, uint32(cn))) = ag + 1
aZ:
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cp != 0 {
		goto a0
	}
	cq = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah {
		goto a1
	}
	cr = m.G26
	*(*int32)(unsafe.Add(a, uint32(cr))) = ah + 1
a1:
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
a0:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct != 0 {
		goto a2
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cu != 0 {
		goto a4
	}
	cv = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aj {
		goto a5
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aj + 1
a5:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cy != 0 {
		goto a6
	}
	cz = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ak {
		goto a7
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = ak + 1
a7:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cB
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cC != 0 {
		goto a8
	}
	cD = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < al {
		goto a9
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = al + 1
a9:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
a8:
	am = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if am != 0 {
		j = am
		goto ba
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i
	j = i
ba:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ao != 0 {
		k = ao
		goto bc
	}
	cG = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ap {
		goto bd
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = ap + 1
bd:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
	k = aq
bc:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ar != 0 {
		l = ar
		goto be
	}
	cI = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < as {
		goto bf
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = as + 1
bf:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = at
	l = at
be:
	if 1 < uint32(l2) {
		f = l
		g = k
		h = j
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if cK == 0 {
		bi = l2
		goto i
	}
	z = l2 + 1
	if z == 2 {
		f = l
		g = k
		h = j
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+176+z<<2)))
	if cL == 0 {
		bi = z
		goto i
	}
	f = l
	g = k
	h = j
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Q {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	goto h
q:
	ew = m.Env.PyObject_GetAttr(m, H, aZ)
	a = m.M
	c = ew
	goto r
a:
	bd = m.G1
	Fn3811(m, bd+79999, 4200, bd+1634)
	a = m.M
	be = 0
	goto v
t:
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		bb = K
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba
bi:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn4023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bo, b, bp, e, s, t, P, u, Q, v, bq, br, bs, w, R int32
	var bt, bu, S, bv, bw, bx, by, T, bz, bA, bB, bC, U, bD, bE, bF int32
	var bG, V, bH, bI, bJ, bK, W, bL, bM, bN, bO, x, X, bP, bQ, Y int32
	var bR, bS, bT, bU, Z, bV, bW, bX, bY, aa, bZ, b0, b1, b2, ab, b3 int32
	var b4, b5, b6, ac, b7, b8, b9, ca, ad, cb, cc, cd, ce, ae, cf, cg int32
	var ch, ci, af, cj, ck, cl, cm, ag, cn, co, cp, cq, ah, cr, cs, ct int32
	var y, ai, cu, cv, aj, cw, cx, cy, cz, ak, cA, cB, cC, cD, al, cE int32
	var cF, am, i, an, j, ao, cG, ap, cH, aq, k, ar, cI, as, cJ, at int32
	var l, cK, z, cL, A, au, B, av, cM, C, aw, cN, cO, ax, cP, cQ int32
	var cR, cS, ay, cT, cU, cV, cW, az, cX, cY, cZ, c0, aA, c1, c2, c3 int32
	var c4, aB, c5, c6, c7, c8, D, aC, c9, da, aD, db, dc, dd, de, aE int32
	var df, dg, dh, di, aF, dj, dk, dl, dm, aG, dn, do, dp, dq, aH, dr int32
	var ds, dt, du, aI, dv, dw, dx, dy, aJ, dz, dA, dB, dC, aK, dD, dE int32
	var dF, dG, aL, dH, dI, dJ, dK, aM, dL, dM, dN, E, aN, dO, dP, aO int32
	var dQ, dR, dS, dT, aP, dU, dV, dW, dX, aQ, dY, dZ, aR, n, aS, F int32
	var aT, d0, aU, d1, aV, G, aW, d2, aX, d3, aY, o, d4, d5, d6, f int32
	var g, h, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, aZ, H, eu, a0, ev, ew, c int32
	var I, a1, J, ex, d, a2, ey, ez, a3, a4, a5, a6, a7, a8, a9, K int32
	var ba, bb, bc, bd, be, L, p, bf, bg, bh, bi, q, eA, eB, eC, N int32
	var r, bj, bk, bl, bm, bn int32
	_, _ = d6, eC
	O = 0
	bo = m.G0
	b = bo - 288
	m.G0 = b
	base.MemoryFill(m, b+176, O, int32(104))
	bp = m.G1
	base.MemoryCopy(m, b+64, bp+767072, int32(108))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 58210
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+107279, b)
	a = m.M
c:
	N = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(b+176+N)))
	if r == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bl = N + 4
	if bl != 104 {
		N = bl
		goto o
	}
	bm = m.G1
	Fn3811(m, bm+58181, 4228, bm+1634)
	a = m.M
	bn = 0
p:
	m.G0 = b + 288
	return bn
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 58210
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+107279, b+32)
	a = m.M
	goto c
b:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+216))
	el = *(*int32)(unsafe.Add(a, uint32(b)+212))
	em = *(*int32)(unsafe.Add(a, uint32(b)+208))
	en = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	er = *(*int32)(unsafe.Add(a, uint32(b)+188))
	es = *(*int32)(unsafe.Add(a, uint32(b)+184))
	et = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aZ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[6])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if a0 == 0 {
		goto q
	}
	ev = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, H, aZ)
	a = m.M
	c = ev
r:
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		J = I
		goto s
	}
	a1 = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	J = a1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ex = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[7])))
	if d == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
u:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[14])))
	a3 = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if a3 == 0 {
		goto a
	}
	be = a3
v:
	L = 0
w:
	p = *(*int32)(unsafe.Add(a, uint32(b+176+L)))
	if p == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	bh = L + 4
	if bh != 104 {
		L = bh
		goto w
	}
	bn = be
	goto p
f:
	if l2 != 2 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	cM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cM != 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
z:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cN != 0 {
		goto B
	}
	cO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ax {
		goto C
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ax + 1
C:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cQ
B:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cR != 0 {
		goto D
	}
	cS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ay {
		goto E
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = ay + 1
E:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
D:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cV != 0 {
		goto F
	}
	cW = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < az {
		goto G
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = az + 1
G:
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cY
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cZ != 0 {
		goto H
	}
	c0 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aA {
		goto I
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aA + 1
I:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c3 != 0 {
		goto J
	}
	c4 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aB {
		goto K
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aB + 1
K:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c6
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7 != 0 {
		goto L
	}
	c8 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[5])))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = D
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c9 != 0 {
		goto N
	}
	da = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aD {
		goto O
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aD + 1
O:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dc
N:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd != 0 {
		goto P
	}
	de = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aE {
		goto Q
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = aE + 1
Q:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
P:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dh != 0 {
		goto R
	}
	di = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aF {
		goto S
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aF + 1
S:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dk
R:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dl != 0 {
		goto T
	}
	dm = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aG {
		goto U
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aG + 1
U:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = do
T:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dp != 0 {
		goto V
	}
	dq = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aH {
		goto W
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aH + 1
W:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ds
V:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dt != 0 {
		goto X
	}
	du = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aI {
		goto Y
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = aI + 1
Y:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dw
X:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dx != 0 {
		goto Z
	}
	dy = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aJ {
		goto aa
	}
	dz = m.G14
	*(*int32)(unsafe.Add(a, uint32(dz))) = aJ + 1
aa:
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dA
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dB != 0 {
		goto ab
	}
	dC = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aK {
		goto ac
	}
	dD = m.G14
	*(*int32)(unsafe.Add(a, uint32(dD))) = aK + 1
ac:
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dF != 0 {
		goto ad
	}
	dG = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < aL {
		goto ae
	}
	dH = m.G14
	*(*int32)(unsafe.Add(a, uint32(dH))) = aL + 1
ae:
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
ad:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dJ != 0 {
		goto af
	}
	dK = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < aM {
		goto ag
	}
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(dL))) = aM + 1
ag:
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dM
af:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dN != 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = E
ah:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dO != 0 {
		goto aj
	}
	dP = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < aO {
		goto ak
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aO + 1
ak:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dR
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dS != 0 {
		goto al
	}
	dT = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < aP {
		goto am
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = aP + 1
am:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dV
al:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dW != 0 {
		goto an
	}
	dX = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aQ {
		goto ao
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = aQ + 1
ao:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dZ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aR != 0 {
		F = aR
		goto ap
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	F = n
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aT != 0 {
		G = aT
		goto ar
	}
	d0 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < aU {
		goto as
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = aU + 1
as:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aV
	G = aV
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aW != 0 {
		f = aW
		g = G
		h = F
		goto b
	}
	d2 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < aX {
		goto at
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = aX + 1
at:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aY
	f = aY
	g = G
	h = F
	goto b
g:
	v = 0
	bq = m.G1
	br = Fn3972(m, l3, l1+l2<<2, b+64, v, b+176, l2, s, bq+58210, v)
	a = m.M
	if br < v {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs != 0 {
		goto au
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w
au:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bt != 0 {
		goto aw
	}
	bu = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < S {
		goto ax
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = S + 1
ax:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bx != 0 {
		goto ay
	}
	by = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < T {
		goto az
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = T + 1
az:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bA
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bB != 0 {
		goto aA
	}
	bC = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < U {
		goto aB
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = U + 1
aB:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bF != 0 {
		goto aC
	}
	bG = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < V {
		goto aD
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = V + 1
aD:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bI
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bJ != 0 {
		goto aE
	}
	bK = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < W {
		goto aF
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = W + 1
aF:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bN != 0 {
		goto aG
	}
	bO = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[5])))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bP != 0 {
		goto aI
	}
	bQ = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Y {
		goto aJ
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = Y + 1
aJ:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bS
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bT != 0 {
		goto aK
	}
	bU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Z {
		goto aL
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = Z + 1
aL:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
aK:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bX != 0 {
		goto aM
	}
	bY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aa {
		goto aN
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aa + 1
aN:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 != 0 {
		goto aO
	}
	b2 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ab {
		goto aP
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab + 1
aP:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b4
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if b5 != 0 {
		goto aQ
	}
	b6 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ac {
		goto aR
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ac + 1
aR:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b8
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if b9 != 0 {
		goto aS
	}
	ca = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ad {
		goto aT
	}
	cb = m.G26
	*(*int32)(unsafe.Add(a, uint32(cb))) = ad + 1
aT:
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cc
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cd != 0 {
		goto aU
	}
	ce = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ae {
		goto aV
	}
	cf = m.G14
	*(*int32)(unsafe.Add(a, uint32(cf))) = ae + 1
aV:
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cg
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ch != 0 {
		goto aW
	}
	ci = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < af {
		goto aX
	}
	cj = m.G14
	*(*int32)(unsafe.Add(a, uint32(cj))) = af + 1
aX:
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cl != 0 {
		goto aY
	}
	cm = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ag {
		goto aZ
	}
	cn = m.G14
	*(*int32)(unsafe.Add(a, uint32(cn))) = ag + 1
aZ:
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cp != 0 {
		goto a0
	}
	cq = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah {
		goto a1
	}
	cr = m.G26
	*(*int32)(unsafe.Add(a, uint32(cr))) = ah + 1
a1:
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
a0:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct != 0 {
		goto a2
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cu != 0 {
		goto a4
	}
	cv = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aj {
		goto a5
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aj + 1
a5:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cy != 0 {
		goto a6
	}
	cz = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ak {
		goto a7
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = ak + 1
a7:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cB
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cC != 0 {
		goto a8
	}
	cD = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < al {
		goto a9
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = al + 1
a9:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
a8:
	am = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if am != 0 {
		j = am
		goto ba
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i
	j = i
ba:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ao != 0 {
		k = ao
		goto bc
	}
	cG = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ap {
		goto bd
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = ap + 1
bd:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
	k = aq
bc:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ar != 0 {
		l = ar
		goto be
	}
	cI = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < as {
		goto bf
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = as + 1
bf:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = at
	l = at
be:
	if 1 < uint32(l2) {
		f = l
		g = k
		h = j
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if cK == 0 {
		bi = l2
		goto i
	}
	z = l2 + 1
	if z == 2 {
		f = l
		g = k
		h = j
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+176+z<<2)))
	if cL == 0 {
		bi = z
		goto i
	}
	f = l
	g = k
	h = j
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Q {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	goto h
q:
	ew = m.Env.PyObject_GetAttr(m, H, aZ)
	a = m.M
	c = ew
	goto r
a:
	bd = m.G1
	Fn3811(m, bd+58181, 4604, bd+1634)
	a = m.M
	be = 0
	goto v
t:
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		bb = K
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba
bi:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn4024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bo, b, bp, e, s, t, P, u, Q, v, bq, br, bs, w, R int32
	var bt, bu, S, bv, bw, bx, by, T, bz, bA, bB, bC, U, bD, bE, bF int32
	var bG, V, bH, bI, bJ, bK, W, bL, bM, bN, bO, x, X, bP, bQ, Y int32
	var bR, bS, bT, bU, Z, bV, bW, bX, bY, aa, bZ, b0, b1, b2, ab, b3 int32
	var b4, b5, b6, ac, b7, b8, b9, ca, ad, cb, cc, cd, ce, ae, cf, cg int32
	var ch, ci, af, cj, ck, cl, cm, ag, cn, co, cp, cq, ah, cr, cs, ct int32
	var y, ai, cu, cv, aj, cw, cx, cy, cz, ak, cA, cB, cC, cD, al, cE int32
	var cF, am, i, an, j, ao, cG, ap, cH, aq, k, ar, cI, as, cJ, at int32
	var l, cK, z, cL, A, au, B, av, cM, C, aw, cN, cO, ax, cP, cQ int32
	var cR, cS, ay, cT, cU, cV, cW, az, cX, cY, cZ, c0, aA, c1, c2, c3 int32
	var c4, aB, c5, c6, c7, c8, D, aC, c9, da, aD, db, dc, dd, de, aE int32
	var df, dg, dh, di, aF, dj, dk, dl, dm, aG, dn, do, dp, dq, aH, dr int32
	var ds, dt, du, aI, dv, dw, dx, dy, aJ, dz, dA, dB, dC, aK, dD, dE int32
	var dF, dG, aL, dH, dI, dJ, dK, aM, dL, dM, dN, E, aN, dO, dP, aO int32
	var dQ, dR, dS, dT, aP, dU, dV, dW, dX, aQ, dY, dZ, aR, n, aS, F int32
	var aT, d0, aU, d1, aV, G, aW, d2, aX, d3, aY, o, d4, d5, d6, f int32
	var g, h, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, aZ, H, eu, a0, ev, ew, c int32
	var I, a1, J, ex, d, a2, ey, ez, a3, a4, a5, a6, a7, a8, a9, K int32
	var ba, bb, bc, bd, be, L, p, bf, bg, bh, bi, q, eA, eB, eC, N int32
	var r, bj, bk, bl, bm, bn int32
	_, _ = d6, eC
	O = 0
	bo = m.G0
	b = bo - 288
	m.G0 = b
	base.MemoryFill(m, b+176, O, int32(104))
	bp = m.G1
	base.MemoryCopy(m, b+64, bp+767072, int32(108))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 74920
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+107279, b)
	a = m.M
c:
	N = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(b+176+N)))
	if r == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bl = N + 4
	if bl != 104 {
		N = bl
		goto o
	}
	bm = m.G1
	Fn3811(m, bm+74891, 4632, bm+1634)
	a = m.M
	bn = 0
p:
	m.G0 = b + 288
	return bn
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 74920
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+107279, b+32)
	a = m.M
	goto c
b:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+216))
	el = *(*int32)(unsafe.Add(a, uint32(b)+212))
	em = *(*int32)(unsafe.Add(a, uint32(b)+208))
	en = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	er = *(*int32)(unsafe.Add(a, uint32(b)+188))
	es = *(*int32)(unsafe.Add(a, uint32(b)+184))
	et = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aZ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[6])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if a0 == 0 {
		goto q
	}
	ev = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, H, aZ)
	a = m.M
	c = ev
r:
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		J = I
		goto s
	}
	a1 = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	J = a1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ex = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[7])))
	if d == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
u:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[15])))
	a3 = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if a3 == 0 {
		goto a
	}
	be = a3
v:
	L = 0
w:
	p = *(*int32)(unsafe.Add(a, uint32(b+176+L)))
	if p == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	bh = L + 4
	if bh != 104 {
		L = bh
		goto w
	}
	bn = be
	goto p
f:
	if l2 != 2 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	cM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cM != 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
z:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cN != 0 {
		goto B
	}
	cO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ax {
		goto C
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ax + 1
C:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cQ
B:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cR != 0 {
		goto D
	}
	cS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ay {
		goto E
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = ay + 1
E:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
D:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cV != 0 {
		goto F
	}
	cW = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < az {
		goto G
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = az + 1
G:
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cY
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cZ != 0 {
		goto H
	}
	c0 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aA {
		goto I
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aA + 1
I:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c3 != 0 {
		goto J
	}
	c4 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aB {
		goto K
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aB + 1
K:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c6
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7 != 0 {
		goto L
	}
	c8 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[5])))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = D
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c9 != 0 {
		goto N
	}
	da = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aD {
		goto O
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aD + 1
O:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dc
N:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd != 0 {
		goto P
	}
	de = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aE {
		goto Q
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = aE + 1
Q:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
P:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dh != 0 {
		goto R
	}
	di = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aF {
		goto S
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aF + 1
S:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dk
R:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dl != 0 {
		goto T
	}
	dm = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aG {
		goto U
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aG + 1
U:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = do
T:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dp != 0 {
		goto V
	}
	dq = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aH {
		goto W
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aH + 1
W:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ds
V:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dt != 0 {
		goto X
	}
	du = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aI {
		goto Y
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = aI + 1
Y:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dw
X:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dx != 0 {
		goto Z
	}
	dy = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aJ {
		goto aa
	}
	dz = m.G14
	*(*int32)(unsafe.Add(a, uint32(dz))) = aJ + 1
aa:
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dA
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dB != 0 {
		goto ab
	}
	dC = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aK {
		goto ac
	}
	dD = m.G14
	*(*int32)(unsafe.Add(a, uint32(dD))) = aK + 1
ac:
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dF != 0 {
		goto ad
	}
	dG = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < aL {
		goto ae
	}
	dH = m.G14
	*(*int32)(unsafe.Add(a, uint32(dH))) = aL + 1
ae:
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
ad:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dJ != 0 {
		goto af
	}
	dK = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < aM {
		goto ag
	}
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(dL))) = aM + 1
ag:
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dM
af:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dN != 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = E
ah:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dO != 0 {
		goto aj
	}
	dP = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < aO {
		goto ak
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aO + 1
ak:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dR
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dS != 0 {
		goto al
	}
	dT = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < aP {
		goto am
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = aP + 1
am:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dV
al:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dW != 0 {
		goto an
	}
	dX = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aQ {
		goto ao
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = aQ + 1
ao:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dZ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aR != 0 {
		F = aR
		goto ap
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	F = n
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aT != 0 {
		G = aT
		goto ar
	}
	d0 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < aU {
		goto as
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = aU + 1
as:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aV
	G = aV
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aW != 0 {
		f = aW
		g = G
		h = F
		goto b
	}
	d2 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < aX {
		goto at
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = aX + 1
at:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aY
	f = aY
	g = G
	h = F
	goto b
g:
	v = 0
	bq = m.G1
	br = Fn3972(m, l3, l1+l2<<2, b+64, v, b+176, l2, s, bq+74920, v)
	a = m.M
	if br < v {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs != 0 {
		goto au
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w
au:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bt != 0 {
		goto aw
	}
	bu = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < S {
		goto ax
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = S + 1
ax:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bx != 0 {
		goto ay
	}
	by = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < T {
		goto az
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = T + 1
az:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bA
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bB != 0 {
		goto aA
	}
	bC = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < U {
		goto aB
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = U + 1
aB:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bF != 0 {
		goto aC
	}
	bG = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < V {
		goto aD
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = V + 1
aD:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bI
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bJ != 0 {
		goto aE
	}
	bK = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < W {
		goto aF
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = W + 1
aF:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bN != 0 {
		goto aG
	}
	bO = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[5])))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bP != 0 {
		goto aI
	}
	bQ = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Y {
		goto aJ
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = Y + 1
aJ:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bS
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bT != 0 {
		goto aK
	}
	bU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Z {
		goto aL
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = Z + 1
aL:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
aK:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bX != 0 {
		goto aM
	}
	bY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aa {
		goto aN
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aa + 1
aN:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 != 0 {
		goto aO
	}
	b2 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ab {
		goto aP
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab + 1
aP:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b4
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if b5 != 0 {
		goto aQ
	}
	b6 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ac {
		goto aR
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ac + 1
aR:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b8
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if b9 != 0 {
		goto aS
	}
	ca = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ad {
		goto aT
	}
	cb = m.G26
	*(*int32)(unsafe.Add(a, uint32(cb))) = ad + 1
aT:
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cc
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cd != 0 {
		goto aU
	}
	ce = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ae {
		goto aV
	}
	cf = m.G14
	*(*int32)(unsafe.Add(a, uint32(cf))) = ae + 1
aV:
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cg
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ch != 0 {
		goto aW
	}
	ci = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < af {
		goto aX
	}
	cj = m.G14
	*(*int32)(unsafe.Add(a, uint32(cj))) = af + 1
aX:
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cl != 0 {
		goto aY
	}
	cm = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ag {
		goto aZ
	}
	cn = m.G14
	*(*int32)(unsafe.Add(a, uint32(cn))) = ag + 1
aZ:
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cp != 0 {
		goto a0
	}
	cq = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah {
		goto a1
	}
	cr = m.G26
	*(*int32)(unsafe.Add(a, uint32(cr))) = ah + 1
a1:
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
a0:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct != 0 {
		goto a2
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cu != 0 {
		goto a4
	}
	cv = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aj {
		goto a5
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aj + 1
a5:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cy != 0 {
		goto a6
	}
	cz = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ak {
		goto a7
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = ak + 1
a7:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cB
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cC != 0 {
		goto a8
	}
	cD = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < al {
		goto a9
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = al + 1
a9:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
a8:
	am = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if am != 0 {
		j = am
		goto ba
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i
	j = i
ba:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ao != 0 {
		k = ao
		goto bc
	}
	cG = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ap {
		goto bd
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = ap + 1
bd:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
	k = aq
bc:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ar != 0 {
		l = ar
		goto be
	}
	cI = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < as {
		goto bf
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = as + 1
bf:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = at
	l = at
be:
	if 1 < uint32(l2) {
		f = l
		g = k
		h = j
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if cK == 0 {
		bi = l2
		goto i
	}
	z = l2 + 1
	if z == 2 {
		f = l
		g = k
		h = j
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+176+z<<2)))
	if cL == 0 {
		bi = z
		goto i
	}
	f = l
	g = k
	h = j
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Q {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	goto h
q:
	ew = m.Env.PyObject_GetAttr(m, H, aZ)
	a = m.M
	c = ew
	goto r
a:
	bd = m.G1
	Fn3811(m, bd+74891, 5003, bd+1634)
	a = m.M
	be = 0
	goto v
t:
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		bb = K
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba
bi:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn6966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bp, b, bq, f, v, w, P, x, Q, y, br, bs, bt, z, R int32
	var bu, bv, S, bw, bx, by, bz, T, bA, bB, bC, bD, U, bE, bF, bG int32
	var bH, V, bI, bJ, bK, bL, W, bM, bN, bO, bP, A, X, bQ, bR, Y int32
	var bS, bT, bU, bV, Z, bW, bX, bY, bZ, aa, b0, b1, b2, b3, ab, b4 int32
	var b5, b6, b7, ac, b8, b9, ca, cb, ad, cc, cd, ce, cf, ae, cg, ch int32
	var ci, cj, af, ck, cl, cm, cn, ag, co, cp, cq, cr, ah, cs, ct, cu int32
	var B, ai, cv, cw, aj, cx, cy, cz, cA, ak, cB, cC, cD, cE, al, cF int32
	var cG, am, l, an, n, ao, cH, ap, cI, aq, o, ar, cJ, as, cK, at int32
	var p, cL, C, cM, D, au, E, av, cN, F, aw, cO, cP, ax, cQ, cR int32
	var cS, cT, ay, cU, cV, cW, cX, az, cY, cZ, c0, c1, aA, c2, c3, c4 int32
	var c5, aB, c6, c7, c8, c9, G, aC, da, db, aD, dc, dd, de, df, aE int32
	var dg, dh, di, dj, aF, dk, dl, dm, dn, aG, do, dp, dq, dr, aH, ds int32
	var dt, du, dv, aI, dw, dx, dy, dz, aJ, dA, dB, dC, dD, aK, dE, dF int32
	var dG, dH, aL, dI, dJ, dK, dL, aM, dM, dN, dO, H, aN, dP, dQ, aO int32
	var dR, dS, dT, dU, aP, dV, dW, dX, dY, aQ, dZ, d0, aR, q, aS, I int32
	var aT, d1, aU, d2, aV, J, aW, d3, aX, d4, aY, r, d5, d6, d7, g int32
	var h, i, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, d, aZ, c, eu, K, a0, ev, ew int32
	var a1, ex, ey, e, a2, ez, eA, a3, a4, a5, a6, a7, a8, a9, j, ba int32
	var bb, bc, bd, k, be, bf, L, s, bg, bh, bi, bj, t, eB, eC, eD int32
	var N, u, bk, bl, bm, bn, bo int32
	_, _ = d7, eD
	O = 0
	bp = m.G0
	b = bp - 288
	m.G0 = b
	base.MemoryFill(m, b+64, O, int32(104))
	bq = m.G1
	base.MemoryCopy(m, b+176, bq+822640, int32(108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 13583
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29282
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+107279, b)
	a = m.M
c:
	N = 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	if u == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	bm = N + 4
	if bm != 104 {
		N = bm
		goto p
	}
	bn = m.G1
	Fn6255(m, bn+13410, 3916, bn+2714)
	a = m.M
	bo = 0
q:
	m.G0 = b + 288
	return bo
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 13583
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+107279, b+32)
	a = m.M
	goto c
a:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	el = *(*int32)(unsafe.Add(a, uint32(b)+100))
	em = *(*int32)(unsafe.Add(a, uint32(b)+96))
	en = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	er = *(*int32)(unsafe.Add(a, uint32(b)+76))
	es = *(*int32)(unsafe.Add(a, uint32(b)+72))
	et = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
r:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto s
	}
	j = 4301
t:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c == 0 {
		k = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		k = j
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
b:
	be = m.G1
	Fn6255(m, be+13410, k, be+2714)
	a = m.M
	bf = 0
u:
	L = 0
v:
	s = *(*int32)(unsafe.Add(a, uint32(b+64+L)))
	if s == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	bi = L + 4
	if bi != 104 {
		L = bi
		goto v
	}
	bo = bf
	goto q
f:
	if l2 != 2 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cN != 0 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
y:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cO != 0 {
		goto A
	}
	cP = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ax {
		goto B
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ax + 1
B:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
A:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cS != 0 {
		goto C
	}
	cT = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ay {
		goto D
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = ay + 1
D:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
C:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cW != 0 {
		goto E
	}
	cX = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < az {
		goto F
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = az + 1
F:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
E:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c0 != 0 {
		goto G
	}
	c1 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aA {
		goto H
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aA + 1
H:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c4 != 0 {
		goto I
	}
	c5 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aB {
		goto J
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aB + 1
J:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c8 != 0 {
		goto K
	}
	c9 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[16])))
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aC + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
K:
	da = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if da != 0 {
		goto M
	}
	db = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aD {
		goto N
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aD + 1
N:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de != 0 {
		goto O
	}
	df = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aE {
		goto P
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aE + 1
P:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dh
O:
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di != 0 {
		goto Q
	}
	dj = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aF {
		goto R
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = aF + 1
R:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dm != 0 {
		goto S
	}
	dn = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aG {
		goto T
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aG + 1
T:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dp
S:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dq != 0 {
		goto U
	}
	dr = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < aH {
		goto V
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = aH + 1
V:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
U:
	du = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if du != 0 {
		goto W
	}
	dv = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < aI {
		goto X
	}
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(dw))) = aI + 1
X:
	dx = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
W:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dy != 0 {
		goto Y
	}
	dz = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < aJ {
		goto Z
	}
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(dA))) = aJ + 1
Z:
	dB = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dC != 0 {
		goto aa
	}
	dD = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aK {
		goto ab
	}
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(dE))) = aK + 1
ab:
	dF = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
aa:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dG != 0 {
		goto ac
	}
	dH = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < aL {
		goto ad
	}
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(dI))) = aL + 1
ad:
	dJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dJ
ac:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dK != 0 {
		goto ae
	}
	dL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < aM {
		goto af
	}
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(dM))) = aM + 1
af:
	dN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
ae:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dO != 0 {
		goto ag
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
ag:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dP != 0 {
		goto ai
	}
	dQ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < aO {
		goto aj
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = aO + 1
aj:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dS
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT != 0 {
		goto ak
	}
	dU = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < aP {
		goto al
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = aP + 1
al:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
ak:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dX != 0 {
		goto am
	}
	dY = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < aQ {
		goto an
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aQ + 1
an:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d0
am:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aR != 0 {
		I = aR
		goto ao
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	I = q
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aT != 0 {
		J = aT
		goto aq
	}
	d1 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < aU {
		goto ar
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = aU + 1
ar:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	J = aV
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aW != 0 {
		g = I
		h = J
		i = aW
		goto a
	}
	d3 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < aX {
		goto as
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = aX + 1
as:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	g = I
	h = J
	i = aY
	goto a
g:
	y = 0
	br = m.G1
	bs = Fn6687(m, l3, l1+l2<<2, b+176, y, b+64, l2, v, br+13583, y)
	a = m.M
	if bs < y {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bt != 0 {
		goto at
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
at:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bu != 0 {
		goto av
	}
	bv = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < S {
		goto aw
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = S + 1
aw:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
av:
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != 0 {
		goto ax
	}
	bz = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < T {
		goto ay
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = T + 1
ay:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		goto az
	}
	bD = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < U {
		goto aA
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = U + 1
aA:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
az:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG != 0 {
		goto aB
	}
	bH = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < V {
		goto aC
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = V + 1
aC:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bK != 0 {
		goto aD
	}
	bL = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < W {
		goto aE
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = W + 1
aE:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bO != 0 {
		goto aF
	}
	bP = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[16])))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bQ != 0 {
		goto aH
	}
	bR = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Y {
		goto aI
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = Y + 1
aI:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bU != 0 {
		goto aJ
	}
	bV = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Z {
		goto aK
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = Z + 1
aK:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY != 0 {
		goto aL
	}
	bZ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aa {
		goto aM
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aa + 1
aM:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 != 0 {
		goto aN
	}
	b3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ab {
		goto aO
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab + 1
aO:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
aN:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b6 != 0 {
		goto aP
	}
	b7 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ac {
		goto aQ
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = ac + 1
aQ:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ca != 0 {
		goto aR
	}
	cb = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ad {
		goto aS
	}
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(cc))) = ad + 1
aS:
	cd = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
aR:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ce != 0 {
		goto aT
	}
	cf = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ae {
		goto aU
	}
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(cg))) = ae + 1
aU:
	ch = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ch
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ci != 0 {
		goto aV
	}
	cj = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < af {
		goto aW
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = af + 1
aW:
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
aV:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cm != 0 {
		goto aX
	}
	cn = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ag {
		goto aY
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = ag + 1
aY:
	cp = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cp
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cq != 0 {
		goto aZ
	}
	cr = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ah {
		goto a0
	}
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(cs))) = ah + 1
a0:
	ct = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cu != 0 {
		goto a1
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
a1:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cv != 0 {
		goto a3
	}
	cw = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aj {
		goto a4
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aj + 1
a4:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
a3:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cz != 0 {
		goto a5
	}
	cA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ak {
		goto a6
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = ak + 1
a6:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cC
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cD != 0 {
		goto a7
	}
	cE = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < al {
		goto a8
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = al + 1
a8:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cG
a7:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am != 0 {
		n = am
		goto a9
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	n = l
a9:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ao != 0 {
		o = ao
		goto bb
	}
	cH = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ap {
		goto bc
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = ap + 1
bc:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aq
	o = aq
bb:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ar != 0 {
		p = ar
		goto bd
	}
	cJ = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < as {
		goto be
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = as + 1
be:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = at
	p = at
bd:
	if 1 < uint32(l2) {
		g = n
		h = o
		i = p
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cL == 0 {
		bj = l2
		goto i
	}
	C = l2 + 1
	if C == 2 {
		g = n
		h = o
		i = p
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+64+C<<2)))
	if cM == 0 {
		bj = C
		goto i
	}
	g = n
	h = o
	i = p
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto g
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto h
s:
	eu = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[17])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[17])))
	a1 = ew
bh:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	ey = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[18])))
	if e == 0 {
		goto bi
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
bj:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[19])))
	a3 = m.Env.PyObject_VectorcallMethod(m, eA, b+176, int32(-2147483647), e)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if a3 != 0 {
		bf = a3
		goto u
	}
	k = 4290
	goto b
bi:
	j = 4290
	goto t
}
func Fn6967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bp, b, bq, f, v, w, P, x, Q, y, br, bs, bt, z, R int32
	var bu, bv, S, bw, bx, by, bz, T, bA, bB, bC, bD, U, bE, bF, bG int32
	var bH, V, bI, bJ, bK, bL, W, bM, bN, bO, bP, A, X, bQ, bR, Y int32
	var bS, bT, bU, bV, Z, bW, bX, bY, bZ, aa, b0, b1, b2, b3, ab, b4 int32
	var b5, b6, b7, ac, b8, b9, ca, cb, ad, cc, cd, ce, cf, ae, cg, ch int32
	var ci, cj, af, ck, cl, cm, cn, ag, co, cp, cq, cr, ah, cs, ct, cu int32
	var B, ai, cv, cw, aj, cx, cy, cz, cA, ak, cB, cC, cD, cE, al, cF int32
	var cG, am, l, an, n, ao, cH, ap, cI, aq, o, ar, cJ, as, cK, at int32
	var p, cL, C, cM, D, au, E, av, cN, F, aw, cO, cP, ax, cQ, cR int32
	var cS, cT, ay, cU, cV, cW, cX, az, cY, cZ, c0, c1, aA, c2, c3, c4 int32
	var c5, aB, c6, c7, c8, c9, G, aC, da, db, aD, dc, dd, de, df, aE int32
	var dg, dh, di, dj, aF, dk, dl, dm, dn, aG, do, dp, dq, dr, aH, ds int32
	var dt, du, dv, aI, dw, dx, dy, dz, aJ, dA, dB, dC, dD, aK, dE, dF int32
	var dG, dH, aL, dI, dJ, dK, dL, aM, dM, dN, dO, H, aN, dP, dQ, aO int32
	var dR, dS, dT, dU, aP, dV, dW, dX, dY, aQ, dZ, d0, aR, q, aS, I int32
	var aT, d1, aU, d2, aV, J, aW, d3, aX, d4, aY, r, d5, d6, d7, g int32
	var h, i, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, d, aZ, c, eu, K, a0, ev, ew int32
	var a1, ex, ey, e, a2, ez, eA, a3, a4, a5, a6, a7, a8, a9, j, ba int32
	var bb, bc, bd, k, be, bf, L, s, bg, bh, bi, bj, t, eB, eC, eD int32
	var N, u, bk, bl, bm, bn, bo int32
	_, _ = d7, eD
	O = 0
	bp = m.G0
	b = bp - 288
	m.G0 = b
	base.MemoryFill(m, b+64, O, int32(104))
	bq = m.G1
	base.MemoryCopy(m, b+176, bq+822640, int32(108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 7771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29282
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+107279, b)
	a = m.M
c:
	N = 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	if u == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	bm = N + 4
	if bm != 104 {
		N = bm
		goto p
	}
	bn = m.G1
	Fn6255(m, bn+7712, 4319, bn+2714)
	a = m.M
	bo = 0
q:
	m.G0 = b + 288
	return bo
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 7771
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+107279, b+32)
	a = m.M
	goto c
a:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	el = *(*int32)(unsafe.Add(a, uint32(b)+100))
	em = *(*int32)(unsafe.Add(a, uint32(b)+96))
	en = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	er = *(*int32)(unsafe.Add(a, uint32(b)+76))
	es = *(*int32)(unsafe.Add(a, uint32(b)+72))
	et = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
r:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto s
	}
	j = 4709
t:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c == 0 {
		k = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		k = j
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
b:
	be = m.G1
	Fn6255(m, be+7712, k, be+2714)
	a = m.M
	bf = 0
u:
	L = 0
v:
	s = *(*int32)(unsafe.Add(a, uint32(b+64+L)))
	if s == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	bi = L + 4
	if bi != 104 {
		L = bi
		goto v
	}
	bo = bf
	goto q
f:
	if l2 != 2 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cN != 0 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
y:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cO != 0 {
		goto A
	}
	cP = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ax {
		goto B
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ax + 1
B:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
A:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cS != 0 {
		goto C
	}
	cT = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ay {
		goto D
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = ay + 1
D:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
C:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cW != 0 {
		goto E
	}
	cX = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < az {
		goto F
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = az + 1
F:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
E:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c0 != 0 {
		goto G
	}
	c1 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aA {
		goto H
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aA + 1
H:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c4 != 0 {
		goto I
	}
	c5 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aB {
		goto J
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aB + 1
J:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c8 != 0 {
		goto K
	}
	c9 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[16])))
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aC + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
K:
	da = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if da != 0 {
		goto M
	}
	db = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aD {
		goto N
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aD + 1
N:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de != 0 {
		goto O
	}
	df = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aE {
		goto P
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aE + 1
P:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dh
O:
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di != 0 {
		goto Q
	}
	dj = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aF {
		goto R
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = aF + 1
R:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dm != 0 {
		goto S
	}
	dn = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aG {
		goto T
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aG + 1
T:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dp
S:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dq != 0 {
		goto U
	}
	dr = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < aH {
		goto V
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = aH + 1
V:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
U:
	du = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if du != 0 {
		goto W
	}
	dv = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < aI {
		goto X
	}
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(dw))) = aI + 1
X:
	dx = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
W:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dy != 0 {
		goto Y
	}
	dz = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < aJ {
		goto Z
	}
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(dA))) = aJ + 1
Z:
	dB = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dC != 0 {
		goto aa
	}
	dD = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aK {
		goto ab
	}
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(dE))) = aK + 1
ab:
	dF = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
aa:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dG != 0 {
		goto ac
	}
	dH = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < aL {
		goto ad
	}
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(dI))) = aL + 1
ad:
	dJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dJ
ac:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dK != 0 {
		goto ae
	}
	dL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < aM {
		goto af
	}
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(dM))) = aM + 1
af:
	dN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
ae:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dO != 0 {
		goto ag
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
ag:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dP != 0 {
		goto ai
	}
	dQ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < aO {
		goto aj
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = aO + 1
aj:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dS
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT != 0 {
		goto ak
	}
	dU = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < aP {
		goto al
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = aP + 1
al:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
ak:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dX != 0 {
		goto am
	}
	dY = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < aQ {
		goto an
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aQ + 1
an:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d0
am:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aR != 0 {
		I = aR
		goto ao
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	I = q
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aT != 0 {
		J = aT
		goto aq
	}
	d1 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < aU {
		goto ar
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = aU + 1
ar:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	J = aV
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aW != 0 {
		g = I
		h = J
		i = aW
		goto a
	}
	d3 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < aX {
		goto as
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = aX + 1
as:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	g = I
	h = J
	i = aY
	goto a
g:
	y = 0
	br = m.G1
	bs = Fn6687(m, l3, l1+l2<<2, b+176, y, b+64, l2, v, br+7771, y)
	a = m.M
	if bs < y {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bt != 0 {
		goto at
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
at:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bu != 0 {
		goto av
	}
	bv = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < S {
		goto aw
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = S + 1
aw:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
av:
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != 0 {
		goto ax
	}
	bz = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < T {
		goto ay
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = T + 1
ay:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		goto az
	}
	bD = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < U {
		goto aA
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = U + 1
aA:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
az:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG != 0 {
		goto aB
	}
	bH = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < V {
		goto aC
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = V + 1
aC:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bK != 0 {
		goto aD
	}
	bL = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < W {
		goto aE
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = W + 1
aE:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bO != 0 {
		goto aF
	}
	bP = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[16])))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bQ != 0 {
		goto aH
	}
	bR = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Y {
		goto aI
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = Y + 1
aI:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bU != 0 {
		goto aJ
	}
	bV = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Z {
		goto aK
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = Z + 1
aK:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY != 0 {
		goto aL
	}
	bZ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aa {
		goto aM
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aa + 1
aM:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 != 0 {
		goto aN
	}
	b3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ab {
		goto aO
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab + 1
aO:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
aN:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b6 != 0 {
		goto aP
	}
	b7 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ac {
		goto aQ
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = ac + 1
aQ:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ca != 0 {
		goto aR
	}
	cb = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ad {
		goto aS
	}
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(cc))) = ad + 1
aS:
	cd = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
aR:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ce != 0 {
		goto aT
	}
	cf = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ae {
		goto aU
	}
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(cg))) = ae + 1
aU:
	ch = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ch
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ci != 0 {
		goto aV
	}
	cj = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < af {
		goto aW
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = af + 1
aW:
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
aV:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cm != 0 {
		goto aX
	}
	cn = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ag {
		goto aY
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = ag + 1
aY:
	cp = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cp
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cq != 0 {
		goto aZ
	}
	cr = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ah {
		goto a0
	}
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(cs))) = ah + 1
a0:
	ct = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cu != 0 {
		goto a1
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
a1:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cv != 0 {
		goto a3
	}
	cw = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aj {
		goto a4
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aj + 1
a4:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
a3:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cz != 0 {
		goto a5
	}
	cA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ak {
		goto a6
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = ak + 1
a6:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cC
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cD != 0 {
		goto a7
	}
	cE = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < al {
		goto a8
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = al + 1
a8:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cG
a7:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am != 0 {
		n = am
		goto a9
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	n = l
a9:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ao != 0 {
		o = ao
		goto bb
	}
	cH = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ap {
		goto bc
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = ap + 1
bc:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aq
	o = aq
bb:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ar != 0 {
		p = ar
		goto bd
	}
	cJ = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < as {
		goto be
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = as + 1
be:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = at
	p = at
bd:
	if 1 < uint32(l2) {
		g = n
		h = o
		i = p
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cL == 0 {
		bj = l2
		goto i
	}
	C = l2 + 1
	if C == 2 {
		g = n
		h = o
		i = p
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+64+C<<2)))
	if cM == 0 {
		bj = C
		goto i
	}
	g = n
	h = o
	i = p
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto g
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto h
s:
	eu = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[20])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[20])))
	a1 = ew
bh:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	ey = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[18])))
	if e == 0 {
		goto bi
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
bj:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[19])))
	a3 = m.Env.PyObject_VectorcallMethod(m, eA, b+176, int32(-2147483647), e)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if a3 != 0 {
		bf = a3
		goto u
	}
	k = 4698
	goto b
bi:
	j = 4698
	goto t
}
func Fn6968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bp, b, bq, f, v, w, P, x, Q, y, br, bs, bt, z, R int32
	var bu, bv, S, bw, bx, by, bz, T, bA, bB, bC, bD, U, bE, bF, bG int32
	var bH, V, bI, bJ, bK, bL, W, bM, bN, bO, bP, A, X, bQ, bR, Y int32
	var bS, bT, bU, bV, Z, bW, bX, bY, bZ, aa, b0, b1, b2, b3, ab, b4 int32
	var b5, b6, b7, ac, b8, b9, ca, cb, ad, cc, cd, ce, cf, ae, cg, ch int32
	var ci, cj, af, ck, cl, cm, cn, ag, co, cp, cq, cr, ah, cs, ct, cu int32
	var B, ai, cv, cw, aj, cx, cy, cz, cA, ak, cB, cC, cD, cE, al, cF int32
	var cG, am, l, an, n, ao, cH, ap, cI, aq, o, ar, cJ, as, cK, at int32
	var p, cL, C, cM, D, au, E, av, cN, F, aw, cO, cP, ax, cQ, cR int32
	var cS, cT, ay, cU, cV, cW, cX, az, cY, cZ, c0, c1, aA, c2, c3, c4 int32
	var c5, aB, c6, c7, c8, c9, G, aC, da, db, aD, dc, dd, de, df, aE int32
	var dg, dh, di, dj, aF, dk, dl, dm, dn, aG, do, dp, dq, dr, aH, ds int32
	var dt, du, dv, aI, dw, dx, dy, dz, aJ, dA, dB, dC, dD, aK, dE, dF int32
	var dG, dH, aL, dI, dJ, dK, dL, aM, dM, dN, dO, H, aN, dP, dQ, aO int32
	var dR, dS, dT, dU, aP, dV, dW, dX, dY, aQ, dZ, d0, aR, q, aS, I int32
	var aT, d1, aU, d2, aV, J, aW, d3, aX, d4, aY, r, d5, d6, d7, g int32
	var h, i, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, d, aZ, c, eu, K, a0, ev, ew int32
	var a1, ex, ey, e, a2, ez, eA, a3, a4, a5, a6, a7, a8, a9, j, ba int32
	var bb, bc, bd, k, be, bf, L, s, bg, bh, bi, bj, t, eB, eC, eD int32
	var N, u, bk, bl, bm, bn, bo int32
	_, _ = d7, eD
	O = 0
	bp = m.G0
	b = bp - 288
	m.G0 = b
	base.MemoryFill(m, b+64, O, int32(104))
	bq = m.G1
	base.MemoryCopy(m, b+176, bq+822640, int32(108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 7835
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29282
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+107279, b)
	a = m.M
c:
	N = 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	if u == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	bm = N + 4
	if bm != 104 {
		N = bm
		goto p
	}
	bn = m.G1
	Fn6255(m, bn+7775, 4727, bn+2714)
	a = m.M
	bo = 0
q:
	m.G0 = b + 288
	return bo
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 7835
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+107279, b+32)
	a = m.M
	goto c
a:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	el = *(*int32)(unsafe.Add(a, uint32(b)+100))
	em = *(*int32)(unsafe.Add(a, uint32(b)+96))
	en = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	er = *(*int32)(unsafe.Add(a, uint32(b)+76))
	es = *(*int32)(unsafe.Add(a, uint32(b)+72))
	et = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
r:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto s
	}
	j = 5117
t:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c == 0 {
		k = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		k = j
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
b:
	be = m.G1
	Fn6255(m, be+7775, k, be+2714)
	a = m.M
	bf = 0
u:
	L = 0
v:
	s = *(*int32)(unsafe.Add(a, uint32(b+64+L)))
	if s == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	bi = L + 4
	if bi != 104 {
		L = bi
		goto v
	}
	bo = bf
	goto q
f:
	if l2 != 2 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cN != 0 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
y:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cO != 0 {
		goto A
	}
	cP = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ax {
		goto B
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ax + 1
B:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
A:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cS != 0 {
		goto C
	}
	cT = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ay {
		goto D
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = ay + 1
D:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
C:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cW != 0 {
		goto E
	}
	cX = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < az {
		goto F
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = az + 1
F:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
E:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c0 != 0 {
		goto G
	}
	c1 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aA {
		goto H
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aA + 1
H:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c4 != 0 {
		goto I
	}
	c5 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aB {
		goto J
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aB + 1
J:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c8 != 0 {
		goto K
	}
	c9 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[16])))
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aC + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
K:
	da = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if da != 0 {
		goto M
	}
	db = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aD {
		goto N
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aD + 1
N:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de != 0 {
		goto O
	}
	df = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aE {
		goto P
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aE + 1
P:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dh
O:
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di != 0 {
		goto Q
	}
	dj = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aF {
		goto R
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = aF + 1
R:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dm != 0 {
		goto S
	}
	dn = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aG {
		goto T
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aG + 1
T:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dp
S:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dq != 0 {
		goto U
	}
	dr = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < aH {
		goto V
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = aH + 1
V:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
U:
	du = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if du != 0 {
		goto W
	}
	dv = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < aI {
		goto X
	}
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(dw))) = aI + 1
X:
	dx = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
W:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dy != 0 {
		goto Y
	}
	dz = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < aJ {
		goto Z
	}
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(dA))) = aJ + 1
Z:
	dB = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dC != 0 {
		goto aa
	}
	dD = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aK {
		goto ab
	}
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(dE))) = aK + 1
ab:
	dF = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
aa:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dG != 0 {
		goto ac
	}
	dH = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < aL {
		goto ad
	}
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(dI))) = aL + 1
ad:
	dJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dJ
ac:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dK != 0 {
		goto ae
	}
	dL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < aM {
		goto af
	}
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(dM))) = aM + 1
af:
	dN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
ae:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dO != 0 {
		goto ag
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
ag:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dP != 0 {
		goto ai
	}
	dQ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < aO {
		goto aj
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = aO + 1
aj:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dS
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT != 0 {
		goto ak
	}
	dU = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < aP {
		goto al
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = aP + 1
al:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
ak:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dX != 0 {
		goto am
	}
	dY = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < aQ {
		goto an
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aQ + 1
an:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d0
am:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aR != 0 {
		I = aR
		goto ao
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	I = q
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aT != 0 {
		J = aT
		goto aq
	}
	d1 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < aU {
		goto ar
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = aU + 1
ar:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	J = aV
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aW != 0 {
		g = I
		h = J
		i = aW
		goto a
	}
	d3 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < aX {
		goto as
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = aX + 1
as:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	g = I
	h = J
	i = aY
	goto a
g:
	y = 0
	br = m.G1
	bs = Fn6687(m, l3, l1+l2<<2, b+176, y, b+64, l2, v, br+7835, y)
	a = m.M
	if bs < y {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bt != 0 {
		goto at
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
at:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bu != 0 {
		goto av
	}
	bv = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < S {
		goto aw
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = S + 1
aw:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
av:
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != 0 {
		goto ax
	}
	bz = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < T {
		goto ay
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = T + 1
ay:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		goto az
	}
	bD = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < U {
		goto aA
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = U + 1
aA:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
az:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG != 0 {
		goto aB
	}
	bH = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < V {
		goto aC
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = V + 1
aC:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bK != 0 {
		goto aD
	}
	bL = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < W {
		goto aE
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = W + 1
aE:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bO != 0 {
		goto aF
	}
	bP = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[16])))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bQ != 0 {
		goto aH
	}
	bR = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Y {
		goto aI
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = Y + 1
aI:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bU != 0 {
		goto aJ
	}
	bV = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Z {
		goto aK
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = Z + 1
aK:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY != 0 {
		goto aL
	}
	bZ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aa {
		goto aM
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aa + 1
aM:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 != 0 {
		goto aN
	}
	b3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ab {
		goto aO
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab + 1
aO:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
aN:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b6 != 0 {
		goto aP
	}
	b7 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ac {
		goto aQ
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = ac + 1
aQ:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ca != 0 {
		goto aR
	}
	cb = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ad {
		goto aS
	}
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(cc))) = ad + 1
aS:
	cd = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
aR:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ce != 0 {
		goto aT
	}
	cf = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ae {
		goto aU
	}
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(cg))) = ae + 1
aU:
	ch = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ch
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ci != 0 {
		goto aV
	}
	cj = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < af {
		goto aW
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = af + 1
aW:
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
aV:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cm != 0 {
		goto aX
	}
	cn = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ag {
		goto aY
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = ag + 1
aY:
	cp = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cp
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cq != 0 {
		goto aZ
	}
	cr = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ah {
		goto a0
	}
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(cs))) = ah + 1
a0:
	ct = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cu != 0 {
		goto a1
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
a1:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cv != 0 {
		goto a3
	}
	cw = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aj {
		goto a4
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aj + 1
a4:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
a3:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cz != 0 {
		goto a5
	}
	cA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ak {
		goto a6
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = ak + 1
a6:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cC
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cD != 0 {
		goto a7
	}
	cE = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < al {
		goto a8
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = al + 1
a8:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cG
a7:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am != 0 {
		n = am
		goto a9
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	n = l
a9:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ao != 0 {
		o = ao
		goto bb
	}
	cH = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ap {
		goto bc
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = ap + 1
bc:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aq
	o = aq
bb:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ar != 0 {
		p = ar
		goto bd
	}
	cJ = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < as {
		goto be
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = as + 1
be:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = at
	p = at
bd:
	if 1 < uint32(l2) {
		g = n
		h = o
		i = p
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cL == 0 {
		bj = l2
		goto i
	}
	C = l2 + 1
	if C == 2 {
		g = n
		h = o
		i = p
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+64+C<<2)))
	if cM == 0 {
		bj = C
		goto i
	}
	g = n
	h = o
	i = p
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto g
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto h
s:
	eu = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[21])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[21])))
	a1 = ew
bh:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	ey = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[18])))
	if e == 0 {
		goto bi
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
bj:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[19])))
	a3 = m.Env.PyObject_VectorcallMethod(m, eA, b+176, int32(-2147483647), e)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if a3 != 0 {
		bf = a3
		goto u
	}
	k = 5106
	goto b
bi:
	j = 5106
	goto t
}
func Fn6969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bp, b, bq, f, v, w, P, x, Q, y, br, bs, bt, z, R int32
	var bu, bv, S, bw, bx, by, bz, T, bA, bB, bC, bD, U, bE, bF, bG int32
	var bH, V, bI, bJ, bK, bL, W, bM, bN, bO, bP, A, X, bQ, bR, Y int32
	var bS, bT, bU, bV, Z, bW, bX, bY, bZ, aa, b0, b1, b2, b3, ab, b4 int32
	var b5, b6, b7, ac, b8, b9, ca, cb, ad, cc, cd, ce, cf, ae, cg, ch int32
	var ci, cj, af, ck, cl, cm, cn, ag, co, cp, cq, cr, ah, cs, ct, cu int32
	var B, ai, cv, cw, aj, cx, cy, cz, cA, ak, cB, cC, cD, cE, al, cF int32
	var cG, am, l, an, n, ao, cH, ap, cI, aq, o, ar, cJ, as, cK, at int32
	var p, cL, C, cM, D, au, E, av, cN, F, aw, cO, cP, ax, cQ, cR int32
	var cS, cT, ay, cU, cV, cW, cX, az, cY, cZ, c0, c1, aA, c2, c3, c4 int32
	var c5, aB, c6, c7, c8, c9, G, aC, da, db, aD, dc, dd, de, df, aE int32
	var dg, dh, di, dj, aF, dk, dl, dm, dn, aG, do, dp, dq, dr, aH, ds int32
	var dt, du, dv, aI, dw, dx, dy, dz, aJ, dA, dB, dC, dD, aK, dE, dF int32
	var dG, dH, aL, dI, dJ, dK, dL, aM, dM, dN, dO, H, aN, dP, dQ, aO int32
	var dR, dS, dT, dU, aP, dV, dW, dX, dY, aQ, dZ, d0, aR, q, aS, I int32
	var aT, d1, aU, d2, aV, J, aW, d3, aX, d4, aY, r, d5, d6, d7, g int32
	var h, i, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, d, aZ, c, eu, K, a0, ev, ew int32
	var a1, ex, ey, e, a2, ez, eA, a3, a4, a5, a6, a7, a8, a9, j, ba int32
	var bb, bc, bd, k, be, bf, L, s, bg, bh, bi, bj, t, eB, eC, eD int32
	var N, u, bk, bl, bm, bn, bo int32
	_, _ = d7, eD
	O = 0
	bp = m.G0
	b = bp - 288
	m.G0 = b
	base.MemoryFill(m, b+64, O, int32(104))
	bq = m.G1
	base.MemoryCopy(m, b+176, bq+822640, int32(108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 63660
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29282
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+107279, b)
	a = m.M
c:
	N = 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	if u == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	bm = N + 4
	if bm != 104 {
		N = bm
		goto p
	}
	bn = m.G1
	Fn6255(m, bn+63598, 5135, bn+2714)
	a = m.M
	bo = 0
q:
	m.G0 = b + 288
	return bo
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 63660
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+107279, b+32)
	a = m.M
	goto c
a:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	el = *(*int32)(unsafe.Add(a, uint32(b)+100))
	em = *(*int32)(unsafe.Add(a, uint32(b)+96))
	en = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	er = *(*int32)(unsafe.Add(a, uint32(b)+76))
	es = *(*int32)(unsafe.Add(a, uint32(b)+72))
	et = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
r:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto s
	}
	j = 5520
t:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c == 0 {
		k = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		k = j
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
b:
	be = m.G1
	Fn6255(m, be+63598, k, be+2714)
	a = m.M
	bf = 0
u:
	L = 0
v:
	s = *(*int32)(unsafe.Add(a, uint32(b+64+L)))
	if s == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	bi = L + 4
	if bi != 104 {
		L = bi
		goto v
	}
	bo = bf
	goto q
f:
	if l2 != 2 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cN != 0 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
y:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cO != 0 {
		goto A
	}
	cP = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ax {
		goto B
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ax + 1
B:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
A:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cS != 0 {
		goto C
	}
	cT = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ay {
		goto D
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = ay + 1
D:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
C:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cW != 0 {
		goto E
	}
	cX = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < az {
		goto F
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = az + 1
F:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
E:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c0 != 0 {
		goto G
	}
	c1 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aA {
		goto H
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aA + 1
H:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c4 != 0 {
		goto I
	}
	c5 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aB {
		goto J
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aB + 1
J:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c8 != 0 {
		goto K
	}
	c9 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[16])))
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aC + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
K:
	da = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if da != 0 {
		goto M
	}
	db = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aD {
		goto N
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aD + 1
N:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de != 0 {
		goto O
	}
	df = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aE {
		goto P
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aE + 1
P:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dh
O:
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di != 0 {
		goto Q
	}
	dj = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aF {
		goto R
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = aF + 1
R:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dm != 0 {
		goto S
	}
	dn = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aG {
		goto T
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aG + 1
T:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dp
S:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dq != 0 {
		goto U
	}
	dr = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < aH {
		goto V
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = aH + 1
V:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
U:
	du = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if du != 0 {
		goto W
	}
	dv = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < aI {
		goto X
	}
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(dw))) = aI + 1
X:
	dx = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
W:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dy != 0 {
		goto Y
	}
	dz = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < aJ {
		goto Z
	}
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(dA))) = aJ + 1
Z:
	dB = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dC != 0 {
		goto aa
	}
	dD = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aK {
		goto ab
	}
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(dE))) = aK + 1
ab:
	dF = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
aa:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dG != 0 {
		goto ac
	}
	dH = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < aL {
		goto ad
	}
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(dI))) = aL + 1
ad:
	dJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dJ
ac:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dK != 0 {
		goto ae
	}
	dL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < aM {
		goto af
	}
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(dM))) = aM + 1
af:
	dN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
ae:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dO != 0 {
		goto ag
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
ag:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dP != 0 {
		goto ai
	}
	dQ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < aO {
		goto aj
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = aO + 1
aj:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dS
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT != 0 {
		goto ak
	}
	dU = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < aP {
		goto al
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = aP + 1
al:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
ak:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dX != 0 {
		goto am
	}
	dY = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < aQ {
		goto an
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aQ + 1
an:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d0
am:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aR != 0 {
		I = aR
		goto ao
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	I = q
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aT != 0 {
		J = aT
		goto aq
	}
	d1 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < aU {
		goto ar
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = aU + 1
ar:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	J = aV
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aW != 0 {
		g = I
		h = J
		i = aW
		goto a
	}
	d3 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < aX {
		goto as
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = aX + 1
as:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	g = I
	h = J
	i = aY
	goto a
g:
	y = 0
	br = m.G1
	bs = Fn6687(m, l3, l1+l2<<2, b+176, y, b+64, l2, v, br+63660, y)
	a = m.M
	if bs < y {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bt != 0 {
		goto at
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
at:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bu != 0 {
		goto av
	}
	bv = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < S {
		goto aw
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = S + 1
aw:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
av:
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != 0 {
		goto ax
	}
	bz = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < T {
		goto ay
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = T + 1
ay:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		goto az
	}
	bD = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < U {
		goto aA
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = U + 1
aA:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
az:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG != 0 {
		goto aB
	}
	bH = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < V {
		goto aC
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = V + 1
aC:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bK != 0 {
		goto aD
	}
	bL = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < W {
		goto aE
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = W + 1
aE:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bO != 0 {
		goto aF
	}
	bP = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[16])))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bQ != 0 {
		goto aH
	}
	bR = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Y {
		goto aI
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = Y + 1
aI:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bU != 0 {
		goto aJ
	}
	bV = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Z {
		goto aK
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = Z + 1
aK:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY != 0 {
		goto aL
	}
	bZ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aa {
		goto aM
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aa + 1
aM:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 != 0 {
		goto aN
	}
	b3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ab {
		goto aO
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab + 1
aO:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
aN:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b6 != 0 {
		goto aP
	}
	b7 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ac {
		goto aQ
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = ac + 1
aQ:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ca != 0 {
		goto aR
	}
	cb = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ad {
		goto aS
	}
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(cc))) = ad + 1
aS:
	cd = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
aR:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ce != 0 {
		goto aT
	}
	cf = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ae {
		goto aU
	}
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(cg))) = ae + 1
aU:
	ch = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ch
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ci != 0 {
		goto aV
	}
	cj = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < af {
		goto aW
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = af + 1
aW:
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
aV:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cm != 0 {
		goto aX
	}
	cn = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ag {
		goto aY
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = ag + 1
aY:
	cp = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cp
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cq != 0 {
		goto aZ
	}
	cr = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ah {
		goto a0
	}
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(cs))) = ah + 1
a0:
	ct = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cu != 0 {
		goto a1
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
a1:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cv != 0 {
		goto a3
	}
	cw = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aj {
		goto a4
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aj + 1
a4:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
a3:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cz != 0 {
		goto a5
	}
	cA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ak {
		goto a6
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = ak + 1
a6:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cC
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cD != 0 {
		goto a7
	}
	cE = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < al {
		goto a8
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = al + 1
a8:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cG
a7:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am != 0 {
		n = am
		goto a9
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	n = l
a9:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ao != 0 {
		o = ao
		goto bb
	}
	cH = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ap {
		goto bc
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = ap + 1
bc:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aq
	o = aq
bb:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ar != 0 {
		p = ar
		goto bd
	}
	cJ = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < as {
		goto be
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = as + 1
be:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = at
	p = at
bd:
	if 1 < uint32(l2) {
		g = n
		h = o
		i = p
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cL == 0 {
		bj = l2
		goto i
	}
	C = l2 + 1
	if C == 2 {
		g = n
		h = o
		i = p
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+64+C<<2)))
	if cM == 0 {
		bj = C
		goto i
	}
	g = n
	h = o
	i = p
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto g
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto h
s:
	eu = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[22])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[22])))
	a1 = ew
bh:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	ey = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[18])))
	if e == 0 {
		goto bi
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
bj:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[19])))
	a3 = m.Env.PyObject_VectorcallMethod(m, eA, b+176, int32(-2147483647), e)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if a3 != 0 {
		bf = a3
		goto u
	}
	k = 5509
	goto b
bi:
	j = 5509
	goto t
}
func Fn6970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bp, b, bq, f, v, w, P, x, Q, y, br, bs, bt, z, R int32
	var bu, bv, S, bw, bx, by, bz, T, bA, bB, bC, bD, U, bE, bF, bG int32
	var bH, V, bI, bJ, bK, bL, W, bM, bN, bO, bP, A, X, bQ, bR, Y int32
	var bS, bT, bU, bV, Z, bW, bX, bY, bZ, aa, b0, b1, b2, b3, ab, b4 int32
	var b5, b6, b7, ac, b8, b9, ca, cb, ad, cc, cd, ce, cf, ae, cg, ch int32
	var ci, cj, af, ck, cl, cm, cn, ag, co, cp, cq, cr, ah, cs, ct, cu int32
	var B, ai, cv, cw, aj, cx, cy, cz, cA, ak, cB, cC, cD, cE, al, cF int32
	var cG, am, l, an, n, ao, cH, ap, cI, aq, o, ar, cJ, as, cK, at int32
	var p, cL, C, cM, D, au, E, av, cN, F, aw, cO, cP, ax, cQ, cR int32
	var cS, cT, ay, cU, cV, cW, cX, az, cY, cZ, c0, c1, aA, c2, c3, c4 int32
	var c5, aB, c6, c7, c8, c9, G, aC, da, db, aD, dc, dd, de, df, aE int32
	var dg, dh, di, dj, aF, dk, dl, dm, dn, aG, do, dp, dq, dr, aH, ds int32
	var dt, du, dv, aI, dw, dx, dy, dz, aJ, dA, dB, dC, dD, aK, dE, dF int32
	var dG, dH, aL, dI, dJ, dK, dL, aM, dM, dN, dO, H, aN, dP, dQ, aO int32
	var dR, dS, dT, dU, aP, dV, dW, dX, dY, aQ, dZ, d0, aR, q, aS, I int32
	var aT, d1, aU, d2, aV, J, aW, d3, aX, d4, aY, r, d5, d6, d7, g int32
	var h, i, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, d, aZ, c, eu, K, a0, ev, ew int32
	var a1, ex, ey, e, a2, ez, eA, a3, a4, a5, a6, a7, a8, a9, j, ba int32
	var bb, bc, bd, k, be, bf, L, s, bg, bh, bi, bj, t, eB, eC, eD int32
	var N, u, bk, bl, bm, bn, bo int32
	_, _ = d7, eD
	O = 0
	bp = m.G0
	b = bp - 288
	m.G0 = b
	base.MemoryFill(m, b+64, O, int32(104))
	bq = m.G1
	base.MemoryCopy(m, b+176, bq+822640, int32(108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 20840
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29282
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+107279, b)
	a = m.M
c:
	N = 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	if u == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	bm = N + 4
	if bm != 104 {
		N = bm
		goto p
	}
	bn = m.G1
	Fn6255(m, bn+20777, 5538, bn+2714)
	a = m.M
	bo = 0
q:
	m.G0 = b + 288
	return bo
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 20840
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+107279, b+32)
	a = m.M
	goto c
a:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	el = *(*int32)(unsafe.Add(a, uint32(b)+100))
	em = *(*int32)(unsafe.Add(a, uint32(b)+96))
	en = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	er = *(*int32)(unsafe.Add(a, uint32(b)+76))
	es = *(*int32)(unsafe.Add(a, uint32(b)+72))
	et = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
r:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto s
	}
	j = 5923
t:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c == 0 {
		k = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		k = j
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
b:
	be = m.G1
	Fn6255(m, be+20777, k, be+2714)
	a = m.M
	bf = 0
u:
	L = 0
v:
	s = *(*int32)(unsafe.Add(a, uint32(b+64+L)))
	if s == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	bi = L + 4
	if bi != 104 {
		L = bi
		goto v
	}
	bo = bf
	goto q
f:
	if l2 != 2 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cN != 0 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
y:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cO != 0 {
		goto A
	}
	cP = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ax {
		goto B
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ax + 1
B:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
A:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cS != 0 {
		goto C
	}
	cT = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ay {
		goto D
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = ay + 1
D:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
C:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cW != 0 {
		goto E
	}
	cX = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < az {
		goto F
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = az + 1
F:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
E:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c0 != 0 {
		goto G
	}
	c1 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aA {
		goto H
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aA + 1
H:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c4 != 0 {
		goto I
	}
	c5 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aB {
		goto J
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aB + 1
J:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c8 != 0 {
		goto K
	}
	c9 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[16])))
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aC + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
K:
	da = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if da != 0 {
		goto M
	}
	db = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aD {
		goto N
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aD + 1
N:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de != 0 {
		goto O
	}
	df = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aE {
		goto P
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aE + 1
P:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dh
O:
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di != 0 {
		goto Q
	}
	dj = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aF {
		goto R
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = aF + 1
R:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dm != 0 {
		goto S
	}
	dn = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aG {
		goto T
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aG + 1
T:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dp
S:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dq != 0 {
		goto U
	}
	dr = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < aH {
		goto V
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = aH + 1
V:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
U:
	du = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if du != 0 {
		goto W
	}
	dv = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < aI {
		goto X
	}
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(dw))) = aI + 1
X:
	dx = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
W:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dy != 0 {
		goto Y
	}
	dz = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < aJ {
		goto Z
	}
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(dA))) = aJ + 1
Z:
	dB = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dC != 0 {
		goto aa
	}
	dD = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aK {
		goto ab
	}
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(dE))) = aK + 1
ab:
	dF = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
aa:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dG != 0 {
		goto ac
	}
	dH = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < aL {
		goto ad
	}
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(dI))) = aL + 1
ad:
	dJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dJ
ac:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dK != 0 {
		goto ae
	}
	dL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < aM {
		goto af
	}
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(dM))) = aM + 1
af:
	dN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
ae:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dO != 0 {
		goto ag
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
ag:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dP != 0 {
		goto ai
	}
	dQ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < aO {
		goto aj
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = aO + 1
aj:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dS
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT != 0 {
		goto ak
	}
	dU = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < aP {
		goto al
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = aP + 1
al:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
ak:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dX != 0 {
		goto am
	}
	dY = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < aQ {
		goto an
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aQ + 1
an:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d0
am:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aR != 0 {
		I = aR
		goto ao
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	I = q
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aT != 0 {
		J = aT
		goto aq
	}
	d1 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < aU {
		goto ar
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = aU + 1
ar:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	J = aV
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aW != 0 {
		g = I
		h = J
		i = aW
		goto a
	}
	d3 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < aX {
		goto as
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = aX + 1
as:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	g = I
	h = J
	i = aY
	goto a
g:
	y = 0
	br = m.G1
	bs = Fn6687(m, l3, l1+l2<<2, b+176, y, b+64, l2, v, br+20840, y)
	a = m.M
	if bs < y {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bt != 0 {
		goto at
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
at:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bu != 0 {
		goto av
	}
	bv = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < S {
		goto aw
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = S + 1
aw:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
av:
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != 0 {
		goto ax
	}
	bz = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < T {
		goto ay
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = T + 1
ay:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		goto az
	}
	bD = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < U {
		goto aA
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = U + 1
aA:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
az:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG != 0 {
		goto aB
	}
	bH = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < V {
		goto aC
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = V + 1
aC:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bK != 0 {
		goto aD
	}
	bL = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < W {
		goto aE
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = W + 1
aE:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bO != 0 {
		goto aF
	}
	bP = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[16])))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bQ != 0 {
		goto aH
	}
	bR = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Y {
		goto aI
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = Y + 1
aI:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bU != 0 {
		goto aJ
	}
	bV = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Z {
		goto aK
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = Z + 1
aK:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY != 0 {
		goto aL
	}
	bZ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aa {
		goto aM
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aa + 1
aM:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 != 0 {
		goto aN
	}
	b3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ab {
		goto aO
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab + 1
aO:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
aN:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b6 != 0 {
		goto aP
	}
	b7 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ac {
		goto aQ
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = ac + 1
aQ:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ca != 0 {
		goto aR
	}
	cb = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ad {
		goto aS
	}
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(cc))) = ad + 1
aS:
	cd = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
aR:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ce != 0 {
		goto aT
	}
	cf = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ae {
		goto aU
	}
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(cg))) = ae + 1
aU:
	ch = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ch
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ci != 0 {
		goto aV
	}
	cj = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < af {
		goto aW
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = af + 1
aW:
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
aV:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cm != 0 {
		goto aX
	}
	cn = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ag {
		goto aY
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = ag + 1
aY:
	cp = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cp
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cq != 0 {
		goto aZ
	}
	cr = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ah {
		goto a0
	}
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(cs))) = ah + 1
a0:
	ct = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cu != 0 {
		goto a1
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
a1:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cv != 0 {
		goto a3
	}
	cw = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aj {
		goto a4
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aj + 1
a4:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
a3:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cz != 0 {
		goto a5
	}
	cA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ak {
		goto a6
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = ak + 1
a6:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cC
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cD != 0 {
		goto a7
	}
	cE = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < al {
		goto a8
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = al + 1
a8:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cG
a7:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am != 0 {
		n = am
		goto a9
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	n = l
a9:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ao != 0 {
		o = ao
		goto bb
	}
	cH = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ap {
		goto bc
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = ap + 1
bc:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aq
	o = aq
bb:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ar != 0 {
		p = ar
		goto bd
	}
	cJ = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < as {
		goto be
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = as + 1
be:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = at
	p = at
bd:
	if 1 < uint32(l2) {
		g = n
		h = o
		i = p
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cL == 0 {
		bj = l2
		goto i
	}
	C = l2 + 1
	if C == 2 {
		g = n
		h = o
		i = p
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+64+C<<2)))
	if cM == 0 {
		bj = C
		goto i
	}
	g = n
	h = o
	i = p
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto g
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto h
s:
	eu = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[23])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[23])))
	a1 = ew
bh:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	ey = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[18])))
	if e == 0 {
		goto bi
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
bj:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[19])))
	a3 = m.Env.PyObject_VectorcallMethod(m, eA, b+176, int32(-2147483647), e)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if a3 != 0 {
		bf = a3
		goto u
	}
	k = 5912
	goto b
bi:
	j = 5912
	goto t
}
func Fn11151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cZ, b, aG, c0, aa, aH, ak, aI, al, aJ, am, c1, c2, an, aK, ao int32
	var aL, ab, c3, c4, c5, ap, c6, c7, aM, aq, ar, aN, c8, aO, aP, as int32
	var x, y, c9, da, db, dc, aQ, dd, c, de, df, f, aR, dg, aS, aT int32
	var dh, aU, di, aV, dj, dk, g, dl, aW, dm, aX, dn, do, l, aY, aZ int32
	var a0, a1, a2, dp, dq, dr, ds, z, a3, a4, a5, a6, a7, dt, at, du int32
	var K, a8, a9, dv, dw, dx, ba, n, dy, bb, dz, bc, dA, dB, d, bd int32
	var be, bf, dC, bg, dD, bh, dE, dF, h, bi, au, dG, dH, L, bj, av int32
	var bk, bl, bm, bn, dI, dJ, bo, bp, bq, br, bs, bt, bu, i, dK, bv int32
	var bw, bx, dL, by, dM, bz, dN, dO, j, dP, bA, dQ, bB, dR, dS, o int32
	var bC, bD, bE, bF, bG, dT, dU, dV, dW, A, bH, bI, bJ, bK, bL, dX int32
	var aw, dY, N, bM, bN, dZ, d0, d1, bO, p, d2, bP, d3, bQ, d4, d5 int32
	var e, bR, bS, bT, d6, bU, d7, bV, d8, d9, k, bW, ax, ea, eb, O int32
	var bX, ay, bY, bZ, b0, ec, ed, b1, b2, b3, b4, b5, b6, b7, u, b8 int32
	var ee, az, ef, P, b9, ca, eg, eh, ei, cb, q, ej, cc, ek, cd, el int32
	var em, r, ce, cf, en, eo, aA, aB, cg, ch, ci, cj, Q, B, ck, cl int32
	var cm, cn, co, cp, cq, cr, cs, ac, ad, ct, R, S, T, cu, cv, cw int32
	var cx, cy, aC, ae, aD, cz, cA, aE, C, D, E, F, G, cB, cC, cD int32
	var cE, cF, cG, cH, s, H, I, U, cI, cJ, cK, aF, V, W, X, cL int32
	var cM, v, w, cN, cO, J, cP, t, af, cQ, cR, ag, cS, cT, Y, ah int32
	var ep, eq, er, ai, cU, cV, aj, cW, cX, cY, Z int32
	var es int64
	_, _ = c5, er
	cZ = m.G0
	b = cZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aG = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c0
	es = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = es
	if l3 == 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto d
	}
	if aa == 0 {
		goto x
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto y
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 58577
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 29282
	c3 = m.G16
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, ab+107279, b)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == 0 {
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cW {
		goto m
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cX
	if cX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	cY = m.G1
	Fn10833(m, cY+58516, 910, cY+3421)
	a = m.M
	Z = 0
f:
	m.G0 = b + 80
	return Z
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ai == 0 {
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cU {
		goto e
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cV
	if cV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 58577
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 29282
	ep = m.G16
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, ah+107279, b+32)
	a = m.M
	goto d
ad:
	Y = x + 2
	goto a
ae:
	Y = x + 3
	goto a
g:
	dd = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	de = m.G14
	df = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aR = base.B2i32(c == df) | (base.B2i32(c == de) | base.B2i32(c == dd))
	if aR != 1 {
		goto af
	}
	dg = m.G26
	aT = base.B2i32(c == dg)
ag:
	if aT == 0 {
		goto ah
	}
	dh = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[26])))
	di = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if aV == 0 {
		goto ai
	}
	dj = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, f, aU)
	a = m.M
	g = dj
aj:
	if g != 0 {
		goto ak
	}
	J = 915
b:
	cP = m.G1
	Fn10833(m, cP+58516, J, cP+3421)
	a = m.M
	t = 0
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cQ {
		goto n
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cR
	if cR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag == 0 {
		Z = t
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cS {
		Z = t
		goto f
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cT
	if cT != 0 {
		Z = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	Z = t
	goto f
z:
	aM = (2 - l2) & 3
	if aM == 0 {
		as = l2
		goto al
	}
	aq = l2
	ar = b + 56 + l2<<2
	aN = aM
am:
	c8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if c8 == 0 {
		Y = aq
		goto a
	}
	aO = aq + 1
	aP = aN + -1
	if aP != 0 {
		aq = aO
		ar = ar + 4
		aN = aP
		goto am
	}
	as = aO
al:
	if uint32(l2+1) < 3 {
		goto g
	}
	x = as
	y = b + 56 + as<<2
an:
	c9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c9 == 0 {
		Y = x
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if da != 0 {
		goto ao
	}
	Y = x + 1
	goto a
aa:
	ap = 0
	c6 = m.G1
	c7 = Fn11022(m, l3, aH, b+64, ap, b+56, l2, aa, c6+58577, ap)
	a = m.M
	if c7 < ap {
		goto d
	}
	goto z
x:
	if l2 != 2 {
		goto ac
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aK {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aK + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	goto g
y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aJ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aJ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	am = 0
	c1 = m.G1
	c2 = Fn11022(m, l3, aH, b+64, am, b+56, l2, aa, c1+58577, am)
	a = m.M
	if c2 < am {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto z
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	goto y
ao:
	db = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if db == 0 {
		goto ad
	}
	dc = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dc == 0 {
		goto ae
	}
	aQ = x + 4
	if aQ != 2 {
		x = aQ
		y = y + 16
		goto an
	}
	goto g
af:
	aS = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aS {
		aT = aS
		goto ag
	}
	J = 916
	goto b
i:
	if w == 0 {
		t = v
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cN {
		t = v
		goto h
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cO
	if cO != 0 {
		t = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	t = v
	goto h
o:
	cL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cL {
		v = V
		w = W
		goto i
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cM
	if cM != 0 {
		v = V
		w = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	v = V
	w = W
	goto i
c:
	if s == 0 {
		goto p
	}
	cI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cI {
		goto p
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cJ
	if cJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	cK = m.G1
	Fn10833(m, cK+58516, U, cK+3421)
	a = m.M
	aF = 0
	if I == aF {
		v = aF
		w = H
		goto i
	}
	V = aF
	W = H
	X = I
	goto o
A:
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	s = cD
	H = cF
	I = cG
	U = cH
	goto c
j:
	cB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cB {
		s = C
		H = E
		I = F
		U = G
		goto c
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cC
	if cC != 0 {
		s = C
		H = E
		I = F
		U = G
		goto c
	}
	cD = C
	cE = D
	cF = E
	cG = F
	cH = G
	goto A
B:
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto C
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	if aC == 0 {
		J = aD
		goto b
	}
	aE = 0
	C = aE
	D = aC
	E = aE
	F = aE
	G = aD
	goto j
D:
	aC = 0
	ae = cx
	aD = cy
	goto B
k:
	if aR == 0 {
		goto at
	}
	dK = m.G26
	bx = base.B2i32(c == dK)
au:
	if bx == 0 {
		goto av
	}
	dL = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[27])))
	dM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bz == 0 {
		goto aw
	}
	dN = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, f, by)
	a = m.M
	j = dN
ax:
	if j != 0 {
		goto ay
	}
	ac = 920
	ad = 0
q:
	ct = m.G1
	Fn10833(m, ct+58516, ac, ct+3421)
	a = m.M
	V = 0
	W = ad
	X = i
	goto o
ah:
	a7 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[28])))
	at = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[29])))
	du = *(*int32)(unsafe.Add(a, uint32(at)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dt, at, du)
	a = m.M
	if K == 0 {
		goto az
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a8 {
		n = K
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a8 + 1
	n = K
E:
	dy = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[30])))
	dz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bc == 0 {
		goto aA
	}
	dA = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, n, bb)
	a = m.M
	d = dA
aB:
	if d != 0 {
		goto aC
	}
	cx = n
	cy = 917
	goto D
ai:
	dk = m.Env.PyObject_GetAttr(m, f, aU)
	a = m.M
	g = dk
	goto aj
ak:
	dl = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[31])))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if aX == 0 {
		goto aD
	}
	dn = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	l = dn
aE:
	aY = 915
	if l == 0 {
		cx = g
		cy = aY
		goto D
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	if a1 == 0 {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 == 0 {
		goto F
	}
	dp = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, g, l)
	a = m.M
	z = dp
G:
	if z == 0 {
		aC = l
		ae = g
		aD = aY
		goto B
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		i = z
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		i = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = z
	goto k
aD:
	do = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	l = do
	goto aE
F:
	if a0 == 0 {
		goto aF
	}
	dq = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if dq != 0 {
		dr = Fn11146(m, g, l)
		a = m.M
		z = dr
		goto G
	}
aF:
	ds = Fn11147(m, g, l)
	a = m.M
	z = ds
	goto G
az:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto I
	}
	dv = m.G20
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, a9, dw)
	a = m.M
	if dx != 0 {
		goto aG
	}
	J = 917
	goto b
I:
	ba = Fn10840(m, at)
	a = m.M
	if ba != 0 {
		n = ba
		goto E
	}
	J = 917
	goto b
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aA:
	dB = m.Env.PyObject_GetAttr(m, n, bb)
	a = m.M
	d = dB
	goto aB
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
aH:
	dC = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[26])))
	dD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bh == 0 {
		goto aI
	}
	dE = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, f, bg)
	a = m.M
	h = dE
aJ:
	if h != 0 {
		goto aK
	}
	bn = 0
aL:
	C = d
	D = d
	E = bn
	F = 0
	G = 917
	goto j
aI:
	dF = m.Env.PyObject_GetAttr(m, f, bg)
	a = m.M
	h = dF
	goto aJ
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bo = m.Env.PyObject_VectorcallMethod(m, dJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if bo != 0 {
		i = bo
		goto k
	}
	J = 917
	goto b
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bi + 1
aN:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	L = m.Env.PyObject_VectorcallMethod(m, dH, b+64, int32(-2147483647), au)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto r
	}
	av = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		bl = av
		goto aO
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk
aO:
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if L != 0 {
		goto aM
	}
	bn = au
	goto aL
s:
	cu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cu {
		s = R
		H = 0
		I = i
		U = T
		goto c
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cv
	cw = 0
	if cv != 0 {
		s = R
		H = cw
		I = i
		U = T
		goto c
	}
	cD = R
	cE = S
	cF = cw
	cG = i
	cH = T
	goto A
at:
	bv = 0
	bw = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bv <= bw {
		bx = bw
		goto au
	}
	ac = 921
	ad = bv
	goto q
t:
	ac = 922
	ad = 0
	goto q
N:
	C = e
	D = e
	E = cs
	F = i
	G = 922
	goto j
l:
	b8 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[28])))
	az = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[29])))
	ef = *(*int32)(unsafe.Add(a, uint32(az)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ee, az, ef)
	a = m.M
	if P == 0 {
		goto aP
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b9 {
		q = P
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b9 + 1
	q = P
O:
	ej = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[30])))
	ek = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if cd == 0 {
		goto aQ
	}
	el = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, q, cc)
	a = m.M
	r = el
aR:
	if r != 0 {
		goto aS
	}
	C = 0
	D = q
	E = u
	F = i
	G = 924
	goto j
av:
	bL = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[28])))
	aw = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[29])))
	dY = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aw, dY)
	a = m.M
	if N == 0 {
		goto aT
	}
	bM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bM {
		p = N
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bM + 1
	p = N
P:
	d2 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[30])))
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bQ == 0 {
		goto aU
	}
	d4 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, p, bP)
	a = m.M
	e = d4
aV:
	if e != 0 {
		goto aW
	}
	R = 0
	S = p
	T = 922
	goto s
aw:
	dO = m.Env.PyObject_GetAttr(m, f, by)
	a = m.M
	j = dO
	goto ax
ay:
	dP = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[34])))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bB == 0 {
		goto aX
	}
	dR = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	o = dR
aY:
	bC = 920
	if o != 0 {
		goto aZ
	}
	R = 0
	S = j
	T = bC
	goto s
aX:
	dS = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	o = dS
	goto aY
aZ:
	bD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+52))
	bF = *(*int32)(unsafe.Add(a, uint32(bD)+56))
	if bF == 0 {
		goto Q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if bG == 0 {
		goto Q
	}
	dT = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, j, o)
	a = m.M
	A = dT
R:
	if A == 0 {
		R = o
		S = j
		T = bC
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto S
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		u = A
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		u = A
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	u = A
	goto l
Q:
	if bE == 0 {
		goto a0
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if dU != 0 {
		dV = Fn11146(m, j, o)
		a = m.M
		A = dV
		goto R
	}
a0:
	dW = Fn11147(m, j, o)
	a = m.M
	A = dW
	goto R
aT:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto a1
	}
	dZ = m.G20
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bN, d0)
	a = m.M
	if d1 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	bO = Fn10840(m, aw)
	a = m.M
	if bO == 0 {
		goto t
	}
	p = bO
	goto P
aU:
	d5 = m.Env.PyObject_GetAttr(m, p, bP)
	a = m.M
	e = d5
	goto aV
aW:
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		goto T
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	if bS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bT + 1
a2:
	d6 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[27])))
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bV == 0 {
		goto a3
	}
	d8 = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, f, bU)
	a = m.M
	k = d8
a4:
	if k != 0 {
		goto a5
	}
	cs = 0
	goto N
a3:
	d9 = m.Env.PyObject_GetAttr(m, f, bU)
	a = m.M
	k = d9
	goto a4
a5:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bW + 1
a6:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	O = m.Env.PyObject_VectorcallMethod(m, eb, b+64, int32(-2147483647), ax)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		goto u
	}
	ay = bX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		bZ = ay
		goto a7
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bY {
		goto u
	}
	bZ = bY
a7:
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if O == 0 {
		cs = ax
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	b1 = m.Env.PyObject_VectorcallMethod(m, ed, b+64, int32(-2147483646), int32(0))
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto U
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	b4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b4 {
		goto V
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b5
	if b5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto W
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b7
	if b7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	if b1 == 0 {
		goto t
	}
	u = b1
	goto l
v:
	ac = 924
	ad = u
	goto q
aP:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto a8
	}
	eg = m.G20
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, ca, eh)
	a = m.M
	if ei == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	cb = Fn10840(m, az)
	a = m.M
	if cb == 0 {
		goto v
	}
	q = cb
	goto O
aQ:
	em = m.Env.PyObject_GetAttr(m, q, cc)
	a = m.M
	r = em
	goto aR
aS:
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	en = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eo = m.G32
	if en == eo {
		goto a9
	}
	Q = r
	B = 0
	ck = b + 68
	cl = -2147483646
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	cm = 0
	cn = Fn10825(m, Q, ck, cl, cm)
	a = m.M
	if B == cm {
		goto w
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < co {
		goto w
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cp
	if cp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cq {
		goto Y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cr
	if cr != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Y:
	if cn != 0 {
		V = cn
		W = u
		X = i
		goto o
	}
	goto v
a9:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cg {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cg + 1
bb:
	ch = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ch {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ch + 1
bc:
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	Q = aA
	B = aB
	ck = b + 64
	cl = 3
	goto ba
}
