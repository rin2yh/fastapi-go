//go:build !arm64 && !amd64

package p66

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p65"
	"unsafe"
)

func Fn2935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, A, at, u, v, B, au, av, C, aw, D, ax, E, w, ay int32
	var k, az, aA, aB, l, F, G, x, H, aC, I, aD, J, n, K, L int32
	var aE, y, aF, f, N, o, aG, aH, aI, p, O, P, Q, R, aJ, aK int32
	var aL, S, c, aM, aN, q, d, T, U, V, W, aO, X, z, aP, Y int32
	var g, e, h, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, r int32
	var al, am, an, i, s, ao, ap, t, aq, ar, j int32
	var aQ int64
	_, _ = aB, aI
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	A = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	aQ = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 81354
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, o+124823, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	Q = m.G1
	Fn2382(m, Q+81334, 246, Q+2328)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		j = i
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		j = i
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = i
	goto c
a:
	an = m.G1
	Fn2382(m, an+81334, 261, an+2328)
	a = m.M
	i = 0
	goto l
g:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G43
	if aM != aN {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
u:
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = U + 1
v:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aO = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[4])))
	if X == 0 {
		goto w
	}
	g = q
	e = X
	h = d
	Z = b + 64
	aa = 2
x:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ab + 1
y:
	ac = m.Env.PyObject_Vectorcall(m, g, Z, aa, e)
	a = m.M
	if h == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if ac == 0 {
		goto a
	}
	i = ac
	goto l
z:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto A
	}
	aJ = m.G11
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, R, aK)
	a = m.M
	if aL == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	S = Fn2385(m, y)
	a = m.M
	if S == 0 {
		goto a
	}
	c = S
	goto g
i:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	y = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
	aF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aE, y, aF)
	a = m.M
	if f == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		c = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	c = f
	goto g
j:
	if l2 != 1 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aC = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < I {
		goto C
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = I + 1
C:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	n = J
	goto i
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
k:
	au = m.G1
	av = Fn2878(m, l3, l1+l2<<2, b+64, b+56, l2, u, au+81354)
	a = m.M
	if av < 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C != 0 {
		w = C
		goto D
	}
	aw = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < D {
		goto E
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = D + 1
E:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	w = E
D:
	if l2 != 0 {
		n = w
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay != 0 {
		n = w
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 81354
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+124823, b+32)
	a = m.M
	goto d
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	goto k
p:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
w:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	r = q
	goto p
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	aP = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
	if Y == z {
		r = c
		goto p
	}
	g = c
	e = Y
	h = z
	Z = b + 68
	aa = -2147483647
	goto x
}
func Fn7343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, dz, c, d, dA, dB, aQ, dC, dD, dE, dF, aR, al, dG, aS, dH int32
	var dI, e, aT, dJ, aU, am, dK, aV, dL, dM, t, aW, dN, dO, B, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, dP, Y, a7, a8, a9, an, dQ int32
	var ba, ao, dR, bb, dS, dT, h, dU, bc, dV, bd, dW, dX, q, be, bf int32
	var bg, dY, ap, dZ, C, bh, bi, d0, d1, d2, bj, u, bk, bl, bm, bn int32
	var d3, bo, aq, d4, bp, d5, d6, g, d7, d8, d9, ea, bq, D, eb, ec int32
	var ed, ee, br, bs, bt, ef, ar, eg, E, bu, bv, eh, ei, ej, bw, i int32
	var ek, el, as, at, bx, by, bz, bA, v, F, bB, bC, bD, G, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, au, bM, bN, em, bO, av, en, bP, eo, ep int32
	var Z, bQ, bR, eq, er, bS, bT, es, aw, et, H, bU, bV, eu, ev, ew int32
	var bW, f, bX, ex, ax, ey, I, bY, bZ, ez, eA, eB, b0, o, eC, b1 int32
	var ay, eD, b2, eE, eF, j, b3, b4, eG, b5, eH, b6, eI, eJ, w, b7 int32
	var b8, eK, eL, az, aA, b9, ca, cb, cc, J, x, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, eM, co, aB, eN, cp, eO, eP, k, eQ, cq int32
	var eR, cr, eS, eT, y, cs, ct, eU, eV, eW, eX, eY, aC, eZ, cu, aD int32
	var e0, cv, e1, e2, cw, K, e3, e4, e5, e6, cx, cy, e7, cz, e8, aE int32
	var e9, L, cA, cB, fa, fb, fc, cC, l, fd, fe, aF, aG, cD, cE, cF int32
	var cG, z, N, cH, cI, cJ, O, cK, cL, cM, cN, cO, cP, cQ, cR, aH int32
	var aI, cS, cT, p, aJ, cU, ff, cV, cW, cX, cY, cZ, c0, c1, fg, aK int32
	var fh, P, c2, c3, fi, fj, fk, c4, n, fl, fm, aL, aM, c5, c6, c7 int32
	var c8, c9, Q, A, da, db, R, dc, dd, de, df, dg, dh, di, dj, aN int32
	var dk, dl, fn, fo, aO, dm, S, T, dn, do, aa, ab, ac, ad, U, dp int32
	var dq, ae, af, ag, ah, dr, ds, V, W, X, ai, aj, ak, dt, du, r int32
	var s, dv, dw, b, fp, dx, fq, dy int32
	aP = 0
	dz = m.G0
	c = dz - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aP
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dA {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	case 4:
		goto ap
	default:
		dy = aP
	}
aq:
	m.G0 = c + 16
	return dy
c:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dy = fq
	goto aq
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7081(m, l0)
	a = m.M
	goto c
a:
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fp == 0 {
		goto b
	}
	Fn7332(m, 0)
	a = m.M
	dx = m.G1
	Fn7068(m, dx+96630, b, dx+1506)
	a = m.M
	goto b
e:
	if s == 0 {
		b = r
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dv {
		b = r
		goto a
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dw
	if dw != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = r
	goto a
t:
	dt = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dt {
		r = aj
		s = ak
		goto e
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = du
	if du != 0 {
		r = aj
		s = ak
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	r = aj
	s = ak
	goto e
f:
	if V == 0 {
		r = W
		s = X
		goto e
	}
	ai = V
	aj = W
	ak = X
	goto t
u:
	dr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dr {
		V = ae
		W = ag
		X = ah
		goto f
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ds
	if ds != 0 {
		V = ae
		W = ag
		X = ah
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	V = ae
	W = ag
	X = ah
	goto f
g:
	dp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dp {
		goto v
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dq
	if dq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	if ab == 0 {
		V = aa
		W = ac
		X = ad
		goto f
	}
	ae = aa
	af = ab
	ag = ac
	ah = ad
	goto u
h:
	dn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dn {
		b = T
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = do
	if do != 0 {
		b = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	b = T
	goto a
w:
	dm = 0
	ae = dm
	af = q
	ag = 126
	ah = dm
	goto u
i:
	fn = m.G63
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	aO = 0
	Fn7104(m, fo, aO, aO, aO)
	a = m.M
	b = 130
	goto a
x:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cZ {
		goto y
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if cY != 0 {
		goto i
	}
	c1 = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[8])))
	aK = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[9])))
	fh = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, fg, aK, fh)
	a = m.M
	if P == 0 {
		goto ar
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c2 {
		n = P
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = c2 + 1
	n = P
z:
	fl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fm = m.G43
	if fl == fm {
		goto as
	}
	c9 = c + 4
	Q = n
	A = 0
	da = -2147483648
at:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	R = Fn7060(m, Q, c9, da)
	a = m.M
	if A == db {
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dc {
		goto j
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dd
	if dd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	de = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < de {
		goto A
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = df
	if df != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	dg = 128
	if R == 0 {
		b = dg
		goto a
	}
	dh = Fn7328(m, l0, R, c+12)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < di {
		goto B
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dj
	if dj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	if dh == 1 {
		goto au
	}
	if dh != 0 {
		b = dg
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dk {
		goto C
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dl
	if dl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto i
D:
	ai = f
	aj = 136
	ak = 0
	goto t
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cU {
		cV = aJ
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cU + 1
	ff = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cV = ff
av:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cV
	if p == 0 {
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cW {
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cX
	if cX != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
k:
	fd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fe = m.G43
	if fd == fe {
		goto aw
	}
	z = 0
	N = l
	cH = c + 4
	cI = -2147483648
ax:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	O = Fn7060(m, N, cH, cI)
	a = m.M
	if z == cJ {
		goto l
	}
	cK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cK {
		goto l
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cL
	if cL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	cM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cM {
		goto E
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cN
	if cN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	cO = 141
	if O == 0 {
		b = cO
		goto a
	}
	cP = Fn7328(m, l0, O, c+12)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cQ {
		goto F
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cR
	if cR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	if cP == 1 {
		goto ay
	}
	if cP != 0 {
		b = cO
		goto a
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cS {
		p = aH
		goto d
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cT
	if cT != 0 {
		p = aH
		goto d
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	p = aH
	goto d
m:
	b = 141
	goto a
G:
	if 0 <= bS {
		goto az
	}
	b = 135
	goto a
aA:
	eq = m.G31
	er = m.Env.PyObject_SetAttr(m, av, bO, eq)
	a = m.M
	bS = er
	goto G
aB:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bQ {
		goto n
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bR
	if bR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto c
o:
	em = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[10])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	en = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(en)+76))
	if bP == 0 {
		goto aA
	}
	eo = m.G31
	ep = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, av, bO, eo)
	a = m.M
	bS = ep
	goto G
H:
	if bs != 0 {
		goto o
	}
	bt = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[8])))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[11])))
	eg = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, ef, ar, eg)
	a = m.M
	if E == 0 {
		goto aC
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		i = E
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bu + 1
	i = E
I:
	ek = *(*int32)(unsafe.Add(a, uint32(i)+4))
	el = m.G43
	if ek == el {
		goto aD
	}
	v = 0
	F = i
	bB = c + 4
	bC = -2147483648
aE:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	G = Fn7060(m, F, bB, bC)
	a = m.M
	if v == bD {
		goto p
	}
	bE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bE {
		goto p
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bF
	if bF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	bI = 133
	if G == 0 {
		b = bI
		goto a
	}
	bJ = Fn7328(m, l0, G, c+12)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bK {
		goto K
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bL
	if bL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	if bJ == 1 {
		goto aB
	}
	if bJ != 0 {
		b = bI
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto o
ap:
	if l2 != 0 {
		p = 0
		goto d
	}
	goto m
ao:
	if l2 != 0 {
		goto o
	}
	b = 133
	goto a
aF:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eb = m.G31
	if D == eb {
		goto M
	}
	ec = m.G30
	if D == ec {
		goto M
	}
	ed = m.G5
	if D != ed {
		goto aG
	}
M:
	ee = m.G31
	bs = base.B2i32(D == ee)
	goto H
an:
	if l2 != 0 {
		goto i
	}
	b = 128
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	dQ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[6])))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if bb == 0 {
		goto aH
	}
	dS = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, ao, ba)
	a = m.M
	h = dS
aI:
	if h != 0 {
		goto aJ
	}
	b = 126
	goto a
am:
	if l2 != 0 {
		goto aK
	}
	b = 125
	goto a
al:
	dB = m.G5
	if l2 == dB {
		goto aL
	}
	aQ = 124
	if l2 == 0 {
		b = aQ
		goto a
	}
	dC = m.G1
	dD = m.G10
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	m.Env.PyErr_SetString(m, dE, dC+79133)
	a = m.M
	b = aQ
	goto a
aL:
	dF = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[5])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if aS == 0 {
		goto aM
	}
	dH = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, al, aR)
	a = m.M
	e = dH
aN:
	if e != 0 {
		goto aO
	}
	b = 125
	goto a
aM:
	dI = m.Env.PyObject_GetAttr(m, al, aR)
	a = m.M
	e = dI
	goto aN
aO:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aT + 1
aP:
	dJ = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[6])))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if aV == 0 {
		goto aQ
	}
	dL = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, am, aU)
	a = m.M
	t = dL
aR:
	if t != 0 {
		goto aS
	}
	aW = 0
	aa = aW
	ab = e
	ac = 125
	ad = aW
	U = e
	goto g
aQ:
	dM = m.Env.PyObject_GetAttr(m, am, aU)
	a = m.M
	t = dM
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	B = m.Env.PyObject_VectorcallMethod(m, dO, c, int32(-2147483646), int32(0))
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto N
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto O
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto P
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	a3 = 125
	if B == 0 {
		b = a3
		goto a
	}
	a4 = Fn7328(m, l0, B, c+12)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto Q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	if a4 == 1 {
		goto aT
	}
	if a4 != 0 {
		b = a3
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	an = dP
	goto q
aT:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a7 {
		goto r
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a8
	if a8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
aK:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a9 {
		an = l2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a9 + 1
	an = l2
	goto q
aH:
	dT = m.Env.PyObject_GetAttr(m, ao, ba)
	a = m.M
	h = dT
	goto aI
aJ:
	dU = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[12])))
	dV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bd == 0 {
		goto aU
	}
	dW = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, h, bc)
	a = m.M
	q = dW
aV:
	if q != 0 {
		goto aW
	}
	S = h
	T = 126
	goto h
aU:
	dX = m.Env.PyObject_GetAttr(m, h, bc)
	a = m.M
	q = dX
	goto aV
aW:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto R
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	bg = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[8])))
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[13])))
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dY, ap, dZ)
	a = m.M
	if C == 0 {
		goto aX
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		u = C
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bh + 1
	u = C
S:
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bk {
		goto T
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bl
	if bl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto U
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if q != u {
		goto aF
	}
	d3 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[10])))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bp == 0 {
		goto aY
	}
	d5 = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, aq, bo)
	a = m.M
	g = d5
aZ:
	if g != 0 {
		goto a0
	}
	b = 127
	goto a
aX:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto a1
	}
	d0 = m.G11
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bi, d1)
	a = m.M
	if d2 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	bj = Fn7071(m, ap)
	a = m.M
	if bj == 0 {
		goto w
	}
	u = bj
	goto S
aY:
	d6 = m.Env.PyObject_GetAttr(m, aq, bo)
	a = m.M
	g = d6
	goto aZ
a0:
	d7 = m.G31
	if g == d7 {
		goto V
	}
	d8 = m.G30
	if g == d8 {
		goto V
	}
	d9 = m.G5
	if g != d9 {
		goto a2
	}
V:
	ea = m.G31
	cY = base.B2i32(g == ea)
	goto x
a2:
	bq = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bq {
		cY = bq
		goto x
	}
	S = g
	T = 127
	goto h
aG:
	br = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if 0 <= br {
		bs = br
		goto H
	}
	b = 132
	goto a
aC:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto W
	}
	eh = m.G11
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bv, ei)
	a = m.M
	if ej != 0 {
		goto a3
	}
	b = 133
	goto a
W:
	bw = Fn7071(m, ar)
	a = m.M
	if bw != 0 {
		i = bw
		goto I
	}
	b = 133
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aD:
	as = *(*int32)(unsafe.Add(a, uint32(i)+8))
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bx {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bx + 1
a4:
	by = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < by {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = by + 1
a5:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto X
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	v = at
	F = as
	bB = c
	bC = 1
	goto aE
az:
	bT = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[8])))
	aw = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[14])))
	et = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, es, aw, et)
	a = m.M
	if H == 0 {
		goto a6
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		f = H
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bU + 1
	f = H
Y:
	bX = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[8])))
	ax = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[15])))
	ey = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, ex, ax, ey)
	a = m.M
	if I == 0 {
		goto a7
	}
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bY {
		o = I
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bY + 1
	o = I
Z:
	eC = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[6])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if b2 == 0 {
		goto a8
	}
	eE = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, ay, b1)
	a = m.M
	j = eE
a9:
	b3 = 0
	b4 = 136
	if j != 0 {
		goto ba
	}
	aa = f
	ab = b3
	ac = b4
	ad = 0
	U = o
	goto g
a6:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto aa
	}
	eu = m.G11
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bV, ev)
	a = m.M
	if ew != 0 {
		goto bb
	}
	b = 136
	goto a
aa:
	bW = Fn7071(m, aw)
	a = m.M
	if bW != 0 {
		f = bW
		goto Y
	}
	b = 136
	goto a
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
a7:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto bc
	}
	ez = m.G11
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, bZ, eA)
	a = m.M
	if eB == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	b0 = Fn7071(m, ax)
	a = m.M
	if b0 == 0 {
		goto D
	}
	o = b0
	goto Z
a8:
	eF = m.Env.PyObject_GetAttr(m, ay, b1)
	a = m.M
	j = eF
	goto a9
ba:
	eG = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[12])))
	eH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if b6 == 0 {
		goto bd
	}
	eI = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, j, b5)
	a = m.M
	w = eI
be:
	if w == 0 {
		aa = f
		ab = b3
		ac = b4
		ad = j
		U = o
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b7 {
		goto ab
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	eK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eL = m.G43
	if eK == eL {
		goto bf
	}
	J = f
	x = 0
	cd = c + 4
	ce = -2147483646
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	cf = Fn7060(m, J, cd, ce)
	a = m.M
	if x == 0 {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cg {
		goto s
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ch
	if ch != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ci {
		goto ac
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cj
	if cj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	cm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cm {
		goto ae
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cn
	if cn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	if cf != 0 {
		goto bh
	}
	b = 136
	goto a
bd:
	eJ = m.Env.PyObject_GetAttr(m, j, b5)
	a = m.M
	w = eJ
	goto be
bf:
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b9 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b9 + 1
bi:
	ca = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ca {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ca + 1
bj:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto af
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	J = az
	x = aA
	cd = c
	ce = 3
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cf
	eM = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[6])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eN = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if cp == 0 {
		goto bk
	}
	eO = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, aB, co)
	a = m.M
	k = eO
bl:
	if k != 0 {
		goto bm
	}
	b = 137
	goto a
bk:
	eP = m.Env.PyObject_GetAttr(m, aB, co)
	a = m.M
	k = eP
	goto bl
bm:
	eQ = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[16])))
	eR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cr == 0 {
		goto bn
	}
	eS = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, k, cq)
	a = m.M
	y = eS
bo:
	if y != 0 {
		goto bp
	}
	S = k
	T = 137
	goto h
bn:
	eT = m.Env.PyObject_GetAttr(m, k, cq)
	a = m.M
	y = eT
	goto bo
bp:
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cs {
		goto ag
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ct
	if ct != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[17])))
	if eV == 0 {
		goto bq
	}
	eW = m.G5
	if y == eW {
		eX = m.G23
		eY = *(*int32)(unsafe.Add(a, uint32(eX)))
		aC = 0
		Fn7104(m, eY, aC, aC, aC)
		a = m.M
		b = 138
		goto a
	}
bq:
	eZ = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[6])))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(e0)+76))
	if cv == 0 {
		goto br
	}
	e1 = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, aD, cu, y)
	a = m.M
	cw = e1
bs:
	if 0 <= cw {
		goto bt
	}
	b = 139
	goto a
br:
	e2 = m.Env.PyObject_SetAttr(m, aD, cu, y)
	a = m.M
	cw = e2
	goto bs
bt:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e3 = m.G31
	if K == e3 {
		goto ah
	}
	e4 = m.G30
	if K == e4 {
		goto ah
	}
	e5 = m.G5
	if K != e5 {
		goto bu
	}
ah:
	e6 = m.G31
	cy = base.B2i32(K == e6)
bv:
	if cy == 0 {
		goto bw
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = e7
	goto d
bu:
	cx = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if 0 <= cx {
		cy = cx
		goto bv
	}
	b = 140
	goto a
bw:
	cz = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[8])))
	aE = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[18])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, e8, aE, e9)
	a = m.M
	if L == 0 {
		goto bx
	}
	cA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cA {
		l = L
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cA + 1
	l = L
	goto k
bx:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto by
	}
	fa = m.G11
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, cB, fb)
	a = m.M
	if fc == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	cC = Fn7071(m, aE)
	a = m.M
	if cC != 0 {
		l = cC
		goto k
	}
	goto m
aw:
	aF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cD {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cD + 1
bz:
	cE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cE {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cE + 1
bA:
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		goto ai
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cG
	if cG != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	z = aG
	N = aF
	cH = c
	cI = 1
	goto ax
ay:
	Fn7092(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto c
ar:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto aj
	}
	fi = m.G11
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, c3, fj)
	a = m.M
	if fk != 0 {
		goto bB
	}
	b = 128
	goto a
aj:
	c4 = Fn7071(m, aK)
	a = m.M
	if c4 != 0 {
		n = c4
		goto z
	}
	b = 128
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
as:
	aL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c5 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = c5 + 1
bC:
	c6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c6 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = c6 + 1
bD:
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto ak
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ak:
	c9 = c
	Q = aL
	A = aM
	da = 1
	goto at
au:
	Fn7092(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
}
func Fn8156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, dR, b, c, dS, dT, a8, dU, dV, dW, aF, dX, dY, dZ, w, d0 int32
	var d1, p, a9, ba, bb, bc, bd, aG, aH, be, d2, q, d3, d4, ac, aI int32
	var bf, bg, bh, bi, bj, R, J, bk, bl, x, bm, bn, bo, bp, aJ, d5 int32
	var bq, br, y, d6, bs, bt, bu, r, bv, d7, bw, bx, z, by, bz, bA int32
	var ad, d8, A, bB, d9, ae, af, bC, bD, bE, bF, S, K, bG, bH, bI int32
	var T, bJ, bK, bL, bM, bN, bO, bP, bQ, ea, eb, aK, aL, bR, aM, U int32
	var g, bS, bT, ec, aN, B, ed, bU, aO, bV, aP, bW, ee, h, i, j int32
	var ef, bX, aQ, eg, bY, eh, ei, e, bZ, b0, ej, ek, b1, b2, b3, ag int32
	var el, b4, em, aR, ah, ai, aj, b5, ak, s, V, en, l, W, eo, ep int32
	var b6, eq, aS, b7, aT, b8, aU, b9, aV, ca, aW, cb, er, es, et, aX int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, al, am, cm, cn, C, co int32
	var eu, cp, aY, ev, cq, ew, ex, L, ey, ez, eA, eB, an, cr, cs, ct int32
	var cu, cv, cw, aZ, cx, cy, eC, eD, eE, eF, D, a0, cz, cA, cB, cC int32
	var cD, eG, eH, eI, a1, a2, a3, cE, E, F, ao, cF, cG, t, X, cH int32
	var ap, cI, cJ, cK, cL, cM, aq, cN, cO, cP, eJ, eK, eL, N, eM, cQ int32
	var eN, eO, eP, cR, eQ, eR, eS, eT, G, cS, cT, cU, cV, cW, cX, cY int32
	var eU, cZ, c0, eV, eW, eX, k, O, Y, u, v, eY, eZ, e0, e1, e2 int32
	var a4, c1, c2, e3, e4, e5, e6, a5, P, n, o, c3, ar, c4, c5, c6 int32
	var c7, as, c8, c9, at, da, db, dc, au, dd, de, df, av, dg, dh, di int32
	var aw, dj, dk, dl, dm, dn, do, dp, dq, dr, f, e7, ds, e8, dt, e9 int32
	var fa, fb, du, fc, fd, fe, ff, H, dv, dw, dx, dy, dz, dA, dB, fg int32
	var ax, dC, dD, a6, a7, dE, dF, dG, fh, d, dH, ay, az, dI, dJ, Z int32
	var I, aA, aB, dK, dL, aC, dM, dN, fi, dO, aa, aD, ab, fj, dP, dQ int32
	var aE int64
	Q = 0
	dR = m.G0
	b = dR - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dS {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	default:
		dP = b
		dQ = Q
	}
ap:
	m.G0 = dP + 32
	return dQ
g:
	fj = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	dP = ab
	dQ = fj
	goto ap
h:
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = -1
	Fn7992(m, aa)
	a = m.M
	ab = aD
	goto g
i:
	aB = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aB == 0 {
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dK {
		goto k
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dL
	if dL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if aC == 0 {
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dM {
		goto l
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dN
	if dN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
l:
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fi == 0 {
		aa = Z
		aD = I
		goto h
	}
	dO = m.G1
	Fn8127(m)
	a = m.M
	Fn7979(m, dO+68599, aA, dO+2741)
	a = m.M
	aa = Z
	aD = I
	goto h
H:
	dI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dI {
		Z = l0
		I = b
		aA = az
		goto i
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dJ
	if dJ != 0 {
		Z = l0
		I = b
		aA = az
		goto i
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	Z = l0
	I = b
	aA = az
	goto i
a:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dH == 0 {
		Z = l0
		I = b
		aA = d
		goto i
	}
	ay = dH
	az = d
	goto H
d:
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < dG {
		aa = l0
		aD = b
		goto h
	}
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = dG + 1
	aa = l0
	aD = b
	goto h
I:
	if 1073741823 < a7 {
		goto d
	}
	dE = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dE
	if dE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto d
b:
	if f == 0 {
		goto d
	}
	e7 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[19])))
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(e8)+64))
	if dt != 0 {
		goto aq
	}
	e9 = m.Env.PyObject_Call(m, f, ds, int32(0))
	a = m.M
	H = e9
J:
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dv {
		goto K
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dw
	if dw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	dx = 146
	if H == 0 {
		d = dx
		goto a
	}
	dy = Fn8126(m, l0, H, b+28)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dz {
		goto L
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dA
	if dA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	if dy == 1 {
		goto ar
	}
	if dy != 0 {
		d = dx
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	fg = *(*int32)(unsafe.Add(a, uint32(dB)))
	a6 = dB
	a7 = fg
	goto I
M:
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	f = dq
	goto b
as:
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if at == 0 {
		goto m
	}
	da = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < da {
		goto m
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = db
	if db != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
m:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dc
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if au == dc {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dd {
		goto n
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = de
	if de != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
n:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = df
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if av == df {
		goto o
	}
	dg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dg {
		goto o
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dh
	if dh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	di = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = Y
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dj
	if aw == dj {
		goto p
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dk {
		goto p
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dl
	if dl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	if u == 0 {
		goto q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dm {
		goto q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dn
	if dn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if v == 0 {
		f = O
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < do {
		f = O
		goto b
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dp
	if dp != 0 {
		f = O
		goto b
	}
	dq = O
	dr = v
	goto M
c:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = P
	if ar == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
r:
	if n == 0 {
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c6 {
		goto s
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c7
	if c7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	as = 146
	if o == 0 {
		d = as
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c8 {
		d = as
		goto a
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c9
	if c9 != 0 {
		d = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = as
	goto a
t:
	eY = m.G31
	if k == eY {
		goto N
	}
	eZ = m.G30
	if k == eZ {
		goto N
	}
	e0 = m.G5
	if k != e0 {
		goto at
	}
N:
	e1 = m.G31
	a4 = base.B2i32(k == e1)
au:
	c1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c1 {
		goto O
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c2
	if c2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	if a4 < 0 {
		P = Y
		n = u
		o = v
		goto c
	}
	if a4 != 0 {
		goto as
	}
	e3 = m.Env.PyThreadState_Get(m)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn8009(m, e3, e4, e5, e6)
	a = m.M
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	P = Y
	n = u
	o = v
	goto c
e:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cH
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ap == cH {
		goto u
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cI {
		goto u
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cJ
	if cJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cK
	if t == cK {
		goto v
	}
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cL {
		goto v
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cM
	if cM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aq == 0 {
		goto w
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cN {
		goto w
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cO
	if cO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
w:
	cP = m.G1
	Fn7979(m, cP+68493, X, cP+2741)
	a = m.M
	Fn8129(m, l1, b+24, b+16, b+20)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eL
	N = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if N == 0 {
		P = h
		n = i
		o = j
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(eM)+64))
	if cQ != 0 {
		goto av
	}
	eN = m.Env.PyObject_Call(m, g, N, int32(0))
	a = m.M
	G = eN
P:
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cS {
		goto Q
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cT
	if cT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	cU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cU {
		goto R
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cV
	if cV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	if G == 0 {
		P = h
		n = i
		o = j
		goto c
	}
	cW = Fn8126(m, l0, G, b+28)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		goto S
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	if cW == 1 {
		goto aw
	}
	if cW != 0 {
		P = h
		n = i
		o = j
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cZ
	k = eU
	O = cZ
	Y = h
	u = i
	v = j
	goto t
j:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao == 0 {
		t = E
		X = F
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cF {
		t = E
		X = F
		goto e
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cG
	if cG != 0 {
		t = E
		X = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	t = E
	X = F
	goto e
an:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aE
	eH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aE
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aE
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eH
	if l2 == 0 {
		P = a1
		n = a2
		o = a3
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cE {
		k = l2
		O = cD
		Y = a1
		u = a2
		v = a3
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cE + 1
	k = l2
	O = cD
	Y = a1
	u = a2
	v = a3
	goto t
ao:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	if l2 != 0 {
		goto ax
	}
	d = 146
	goto a
f:
	a0 = 146
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		d = a0
		goto a
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cA
	if cA != 0 {
		d = a0
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = a0
	goto a
ay:
	eE = m.G4
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	m.Env.PyErr_SetObject(m, eF, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	D = r
	goto f
az:
	eC = m.G4
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	m.Env.PyErr_SetObject(m, eD, br)
	a = m.M
	d = aJ
	goto a
x:
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		goto T
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bT
	if bT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aN = ec
aA:
	B = *(*int32)(unsafe.Add(a, uint32(aN)))
	if B == 0 {
		goto aB
	}
	ed = m.G5
	if B != ed {
		goto aC
	}
aB:
	bU = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if bU != 0 {
		aN = bU
		goto aA
	}
	aO = 0
	h = aO
	i = aO
	j = aO
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aM
	ef = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[20])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bY == 0 {
		goto aE
	}
	eh = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, aQ, bX)
	a = m.M
	e = eh
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	bZ = 147
	if e != 0 {
		goto aG
	}
	E = 0
	F = bZ
	goto j
am:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	if l2 == 0 {
		D = aK
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bR {
		aM = l2
		U = aL
		g = aK
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bR + 1
	aM = l2
	U = aL
	g = aK
	goto x
al:
	dT = m.G5
	if l2 == dT {
		goto aH
	}
	a8 = 141
	if l2 == 0 {
		d = a8
		goto a
	}
	dU = m.G1
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	m.Env.PyErr_SetString(m, dW, dU+79133)
	a = m.M
	d = a8
	goto a
aH:
	aF = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[22])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[23])))
	w = Fn7969(m, dY, b, 1, dZ, 2)
	a = m.M
	if w == 0 {
		d = 144
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[21])))
	p = Fn7970(m, w, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if p == 0 {
		ay = w
		az = 144
		goto H
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a9 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto U
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto V
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < be {
		q = aH
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = be + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = d2
aJ:
	d3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d4 = m.G43
	if d3 == d4 {
		goto aK
	}
	bj = b + 4
	R = q
	J = aG
	bk = -2147483648
aL:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	x = Fn7972(m, R, bj, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	if J == bl {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bo {
		goto W
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bp
	if bp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	aJ = 146
	if x == 0 {
		d = aJ
		goto a
	}
	d5 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	br = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[24])))
	y = m.Env.X_PyType_Lookup(m, bq, br)
	a = m.M
	if y == 0 {
		goto az
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(d6)+136))
	if bs != 0 {
		goto aM
	}
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		r = y
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bt + 1
	r = y
X:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv
	d7 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[25])))
	z = m.Env.X_PyType_Lookup(m, bw, bx)
	a = m.M
	if z == bv {
		goto ay
	}
	by = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+136))
	if bz != 0 {
		goto aN
	}
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bA + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	A = z
	bB = by
aP:
	d9 = m.G43
	if bB == d9 {
		goto aQ
	}
	S = A
	K = 0
	bG = b + 4
	bH = -2147483648
aR:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	T = Fn7972(m, S, bG, bH)
	a = m.M
	if K == bI {
		goto z
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		goto z
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bK
	if bK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bL {
		goto Y
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	if bM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Y:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bN
	if T == bN {
		D = r
		goto f
	}
	bO = Fn8126(m, l0, T, b+28)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bP {
		goto Z
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bQ
	if bQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Z:
	if bO == 1 {
		goto aS
	}
	if bO != 0 {
		D = r
		goto f
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	eb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aM = ea
	U = eb
	g = r
	goto x
aK:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	aI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bf {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bf + 1
aT:
	bg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bg {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bg + 1
aU:
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto aa
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	bj = b
	R = aI
	J = ac
	bk = 1
	goto aL
aM:
	bu = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, y, x, bq)
	a = m.M
	if bu == 0 {
		d = aJ
		goto a
	}
	r = bu
	goto X
aN:
	ad = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, z, x, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	if ad == 0 {
		D = r
		goto f
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	A = ad
	bB = d8
	goto aP
aQ:
	ae = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bC {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bC + 1
aV:
	bD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bD {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bD + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bE {
		goto ab
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bF
	if bF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	S = af
	K = ae
	bG = b
	bH = 1
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	Fn8002(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ab = b
	goto g
aC:
	bV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bV + 1
aX:
	aP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bW {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bW + 1
aY:
	ee = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	h = B
	i = aP
	j = ee
	goto aD
aE:
	ei = m.Env.PyObject_GetAttr(m, aQ, bX)
	a = m.M
	e = ei
	goto aF
aG:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ej = m.G20
	if b0 == ej {
		goto aZ
	}
	ek = m.G21
	if b0 != ek {
		goto a0
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b1 <= 1073741823 {
		goto a1
	}
	ak = 0
	s = e
	V = 0
A:
	en = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = ak
	W = en
B:
	if V != 0 {
		goto a2
	}
	eo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ep = m.G20
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eo != ep {
		goto a3
	}
	if b6 <= l {
		goto ac
	}
	eq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(eq+l<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if b7 < 1073741824 {
		aU = aS
		b9 = b7
		goto ad
	}
	aV = aS
ae:
	cl = aV
	al = l + 1
a4:
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cl
	if am == 0 {
		goto C
	}
	cm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cm {
		goto C
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cn
	if cn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	co = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < co {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = co + 1
a5:
	eu = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[26])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cq == 0 {
		goto a6
	}
	ew = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, aY, cp)
	a = m.M
	L = ew
a7:
	if L == 0 {
		cv = C
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	ey = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ey
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	an = m.Env.PyObject_VectorcallMethod(m, eB, b, int32(-2147483644), int32(0))
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cr {
		goto af
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cs
	if cs != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
af:
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ct {
		goto ag
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cu
	if cu != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	if an != 0 {
		goto a9
	}
	cv = 0
a8:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cw
	E = cv
	F = 148
	goto j
ah:
	if 1073741823 < aR {
		ak = ah
		s = ai
		V = aj
		goto A
	}
	b5 = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		ak = ah
		s = ai
		V = aj
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ak = ah
	s = ai
	V = aj
	goto A
a0:
	ag = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	if ag != 0 {
		goto ba
	}
	t = 0
	X = 147
	goto e
a1:
	b2 = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	b3 = 0
	aR = b2
	ah = b3
	ai = e
	aj = b3
	goto ah
ba:
	el = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(el)+112))
	if b4 == 0 {
		E = 0
		F = 147
		goto j
	}
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = em
	ah = -1
	ai = ag
	aj = b4
	goto ah
D:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cc {
		goto ai
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cd
	if cd != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ai:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ce
	if i == ce {
		goto E
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto E
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if h == 0 {
		goto F
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ch {
		goto F
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	if ci != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if j == 0 {
		f = g
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cj {
		f = g
		goto b
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ck
	if ck == 0 {
		dq = g
		dr = j
		goto M
	}
	f = g
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto D
a2:
	ca = m.T0[V].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ca != 0 {
		cl = ca
		al = l
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == aW {
		goto D
	}
	er = m.G22
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = Fn8015(m, cb, es)
	a = m.M
	if et == 0 {
		E = aW
		F = bZ
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ad:
	*(*int32)(unsafe.Add(a, uint32(aU))) = b9 + 1
	aV = aU
	goto ae
a3:
	if b6 <= l {
		goto ac
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s+16+l<<2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b8 {
		aV = aT
		goto ae
	}
	aU = aT
	b9 = b8
	goto ad
a6:
	ex = m.Env.PyObject_GetAttr(m, aY, cp)
	a = m.M
	L = ex
	goto a7
a9:
	aZ = 0
	cx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cx {
		l = al
		W = aZ
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cy
	if cy != 0 {
		l = al
		W = aZ
		goto B
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	l = al
	W = aZ
	goto B
ax:
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cB {
		goto d
	}
	cC = cB + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cC
	a6 = l2
	a7 = cC
	goto I
av:
	eO = m.G1
	eP = m.Env.Py_EnterRecursiveCall(m, eO+19531)
	a = m.M
	if eP != 0 {
		goto aj
	}
	cR = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, g, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cR != 0 {
		G = cR
		goto P
	}
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ != 0 {
		goto aj
	}
	eR = m.G1
	eS = m.G12
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	m.Env.PyErr_SetString(m, eT, eR+56327)
	a = m.M
aj:
	G = 0
	goto P
aw:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c0
	eV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eW
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	eX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = eX
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ab = b
	goto g
at:
	e2 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	a4 = e2
	goto au
aq:
	fa = m.G1
	fb = m.Env.Py_EnterRecursiveCall(m, fa+19531)
	a = m.M
	if fb != 0 {
		goto ak
	}
	du = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, f, ds, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if du != 0 {
		H = du
		goto J
	}
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc != 0 {
		goto ak
	}
	fd = m.G1
	fe = m.G12
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	m.Env.PyErr_SetString(m, ff, fd+56327)
	a = m.M
ak:
	H = 0
	goto J
ar:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ax == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dC {
		goto G
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dD
	if dD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ab = b
	goto g
}
func Fn9642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, du, b, c, dv, dw, aY, dx, dy, dz, dA, dB, dC, dD, F, aZ int32
	var dE, dF, dG, ad, a0, a1, a2, a3, K, dH, dI, dJ, dK, a4, a5, a6 int32
	var a7, dL, ae, dM, o, a8, a9, dN, dO, dP, ba, bb, bc, dQ, dR, dS int32
	var bd, p, dT, be, dU, bf, dV, dW, L, af, bg, at, bh, t, dX, bi int32
	var dY, bj, dZ, d0, f, bk, bl, au, bm, d1, j, bn, bo, d2, bp, bq int32
	var ag, av, br, k, bs, bt, N, bu, bv, A, bw, d3, bx, d4, aw, by int32
	var d5, d6, bz, ax, bA, ah, O, d7, d8, d9, ea, bB, bC, bD, ay, bE int32
	var eb, q, bF, ec, ed, r, bG, bH, bI, ee, bJ, bK, az, ai, bL, w int32
	var bM, bN, P, aA, bO, bP, ef, bQ, eg, eh, bR, ei, aB, bS, ej, B int32
	var bT, aC, bU, ek, l, el, em, en, bV, bW, bX, bY, eo, Q, aD, bZ int32
	var b0, G, ep, aj, b1, b2, ak, b3, b4, b5, al, b6, b7, C, b8, eq int32
	var b9, aE, er, ca, es, et, H, aF, eu, ev, ew, ex, R, cb, cc, cd int32
	var ce, aG, cf, cg, ch, ci, ey, am, cj, ck, ez, S, eA, eB, eC, eD int32
	var cl, cm, cn, x, co, aH, cp, eE, n, eF, eG, eH, cq, cr, cs, ct int32
	var eI, T, aI, cu, cv, I, eJ, an, cw, cx, aJ, cy, eK, U, eL, eM int32
	var eN, V, cz, cA, cB, cC, aK, cD, cE, cF, cG, aL, cH, cI, eO, eP int32
	var cJ, ao, cK, cL, aM, cM, cN, y, z, cO, cP, aN, cQ, eQ, cR, eR int32
	var eS, cS, cT, eT, cU, eU, eV, eW, eX, W, cV, eY, eZ, X, e0, e1 int32
	var ap, cW, cX, cY, cZ, aO, aP, aQ, g, u, h, i, s, aq, c0, c1 int32
	var c2, c3, c4, c5, c6, v, aR, e2, c7, c8, aS, c9, Y, da, aT, db int32
	var aU, aV, aW, e3, aX, dc, e4, e5, dd, e6, e7, e8, e9, Z, de, df int32
	var fa, fb, dg, aa, fc, fd, ar, dh, di, D, E, fe, ff, fg, dj, dk int32
	var fh, fi, fj, dl, dm, as, dn, do, dp, ab, ac, dq, dr, d, e, fk int32
	var ds, fl, dt int32
	J = 0
	du = m.G0
	b = du - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dv {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	default:
		dt = J
	}
al:
	m.G0 = b + 32
	return dt
k:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dt = fl
	goto al
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9221(m, l0)
	a = m.M
	goto k
a:
	fk = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if fk == 0 {
		goto l
	}
	ds = m.G1
	Fn9526(m)
	a = m.M
	Fn9193(m, ds+60446, e, ds+967)
	a = m.M
	goto l
m:
	dq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dq {
		d = l1
		e = ab
		goto a
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dr
	if dr != 0 {
		d = l1
		e = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = l1
	e = ab
	goto a
C:
	dn = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dn {
		goto D
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = do
	if do != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
D:
	dp = 974
	if f == 0 {
		d = l1
		e = dp
		goto a
	}
	ab = dp
	ac = f
	goto m
b:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	if g == aq {
		goto n
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c0 {
		goto n
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c1
	if c1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if i == 0 {
		goto o
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c2 {
		goto o
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c3
	if c3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if h == 0 {
		goto p
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c4 {
		goto p
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c5
	if c5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	v = *(*int32)(unsafe.Add(a, uint32(c6)))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c6))) = aR
	if v == aR {
		goto am
	}
	e2 = m.G5
	if v != e2 {
		goto an
	}
am:
	if v == 0 {
		goto q
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c7 {
		goto q
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c8
	if c8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	db = 0
	aU = db
	aV = db
	aW = aR
ao:
	Fn9194(m, s, b+24, b+20, b+16)
	a = m.M
	e3 = m.G1
	aX = 0
	dc = 993
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e5 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[28])))
	dd = Fn9515(m, e4, e5)
	a = m.M
	if dd < aX {
		D = aX
		E = dc
		goto r
	}
	if dd == 0 {
		goto e
	}
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[29])))
	e9 = m.Env.PyObject_HasAttrWithError(m, e7, e8)
	a = m.M
	switch e9 + 1 {
	case 0:
		D = aX
		E = dc
		goto r
	case 1:
		goto e
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	de = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < de {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = de + 1
ap:
	df = 994
	fa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dg = 0
	aa = Fn9614(m, fa, fb, dg)
	a = m.M
	if aa == dg {
		D = Z
		E = df
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	ar = m.Env.PyObject_VectorcallMethod(m, fd, b, int32(-2147483646), int32(0))
	a = m.M
	Fn9145(m, Z)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dh {
		goto E
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = di
	if di != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
E:
	if ar != 0 {
		goto aq
	}
	D = 0
	E = df
r:
	Fn9195(m, s, aU, aW, aV)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9145(m, fe)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9145(m, ff)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9145(m, fg)
	a = m.M
	if D != 0 {
		goto ar
	}
	d = s
	e = E
	goto a
s:
	g = aO
	u = aP
	h = aQ
	i = 0
	goto b
F:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cQ {
		cR = aN
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cQ + 1
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cR = eQ
as:
	Fn9145(m, cP)
	a = m.M
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[28])))
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cS
	cT = 993
	eT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cU = Fn9515(m, eT, eS)
	a = m.M
	if cU < cS {
		d = l1
		e = cT
		goto a
	}
	if cU == 0 {
		goto f
	}
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[29])))
	eX = m.Env.PyObject_HasAttrWithError(m, eV, eW)
	a = m.M
	switch eX + 1 {
	case 0:
		d = l1
		e = cT
		goto a
	case 1:
		goto f
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cV {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cV + 1
at:
	eY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	X = Fn9614(m, eY, eZ, 0)
	a = m.M
	if X != 0 {
		goto au
	}
	ab = 994
	ac = W
	goto m
c:
	cO = 0
	g = cO
	u = y
	h = z
	i = cO
	goto b
t:
	bA = l2
	ah = ax
u:
	switch ah {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cJ = Fn9614(m, eO, eP, 1)
	a = m.M
	if cJ != 0 {
		goto ax
	}
	y = 990
	z = 0
	goto c
G:
	a7 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[30])))
	ae = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[31])))
	dM = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, dL, ae, dM)
	a = m.M
	if a6 == 0 {
		goto ay
	}
	if o == 0 {
		goto az
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		t = o
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a8 + 1
	t = o
H:
	dX = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[32])))
	dY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bj == 0 {
		goto aA
	}
	dZ = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, t, bi)
	a = m.M
	f = dZ
aB:
	if f != 0 {
		goto aC
	}
	as = t
	goto C
ak:
	if l2 != 0 {
		goto aD
	}
	y = 989
	z = 0
	goto c
aj:
	if l2 != 0 {
		goto aE
	}
	y = 986
	z = 0
	goto c
ai:
	dw = m.G5
	if l2 == dw {
		goto aF
	}
	aY = 970
	if l2 == 0 {
		d = l1
		e = aY
		goto a
	}
	dx = m.G1
	dy = m.G10
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	m.Env.PyErr_SetString(m, dz, dx+79133)
	a = m.M
	d = l1
	e = aY
	goto a
aF:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[29])))
	dD = m.Env.PyObject_HasAttrWithError(m, dB, dC)
	a = m.M
	switch dD + 1 {
	case 0:
		d = l1
		e = 971
		goto a
	case 1:
		goto g
	default:
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ + 1
aG:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	ad = m.Env.PyObject_VectorcallMethod(m, dG, b, int32(-2147483646), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a0 {
		goto I
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	if a1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	if ad != 0 {
		goto aH
	}
	d = l1
	e = 972
	goto a
g:
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dH = m.G31
	if K == dH {
		goto J
	}
	dI = m.G30
	if K == dI {
		goto J
	}
	dJ = m.G5
	if K != dJ {
		goto aI
	}
J:
	dK = m.G31
	a6 = base.B2i32(K == dK)
	goto G
aH:
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto g
aI:
	a4 = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if 0 <= a4 {
		a6 = a4
		goto G
	}
	d = l1
	e = 975
	goto a
aE:
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a5 + 1
aJ:
	ax = 1
	goto t
aD:
	ax = 2
	goto t
aK:
	if j != 0 {
		as = j
		goto C
	}
	ab = 974
	ac = f
	goto m
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	d3 = m.G38
	bx = Fn9203(m, d3, b+4, -2147483647, bw)
	a = m.M
	if bx != 0 {
		goto aL
	}
	d = l1
	e = 977
	goto a
K:
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	A = bv
	goto d
ay:
	if o == 0 {
		goto aM
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		p = o
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bb + 1
	p = o
L:
	dT = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[32])))
	dU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bf == 0 {
		goto aN
	}
	dV = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, p, be)
	a = m.M
	L = dV
aO:
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if L == 0 {
		goto aP
	}
	if 1073741823 < af {
		A = L
		goto d
	}
	bg = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		A = L
		goto d
	}
	bu = p
	bv = L
	goto K
az:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto M
	}
	dN = m.G11
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, a9, dO)
	a = m.M
	if dP != 0 {
		goto aQ
	}
	d = l1
	e = 974
	goto a
M:
	ba = Fn9213(m, ae)
	a = m.M
	if ba != 0 {
		t = ba
		goto H
	}
	d = l1
	e = 974
	goto a
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aM:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto N
	}
	dQ = m.G11
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bc, dR)
	a = m.M
	if dS != 0 {
		goto aR
	}
	d = l1
	e = 975
	goto a
N:
	bd = Fn9213(m, ae)
	a = m.M
	if bd != 0 {
		p = bd
		goto L
	}
	d = l1
	e = 975
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aN:
	dW = m.Env.PyObject_GetAttr(m, p, be)
	a = m.M
	L = dW
	goto aO
aP:
	at = 975
	if 1073741823 < af {
		d = l1
		e = at
		goto a
	}
	bh = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		d = l1
		e = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = l1
	e = at
	goto a
aA:
	d0 = m.Env.PyObject_GetAttr(m, t, bi)
	a = m.M
	f = d0
	goto aB
aC:
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto O
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bm {
		j = au
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bm + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = d1
aS:
	bn = Fn9643(m, f, j)
	a = m.M
	if bn < 0 {
		goto aK
	}
	if bn == 0 {
		goto aT
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
aU:
	d2 = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = f
	av = d2
aV:
	if 1073741823 < av {
		k = ag
		goto v
	}
	br = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		k = ag
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = ag
v:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto P
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if N <= 1073741823 {
		goto aW
	}
	A = k
	goto d
aT:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(bp <= 1073741823) {
		k = j
		goto v
	}
	bq = bp + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	ag = j
	av = bq
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	if N == 1073741823 {
		A = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		A = k
		goto d
	}
	bu = k
	bv = k
	goto K
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	d4 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[28])))
	by = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < by {
		bz = aw
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = by + 1
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[28])))
	bz = d6
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bz
	ax = 0
	goto t
aY:
	bA = ey
	ah = 1
	goto u
ax:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cJ
	cM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cM {
		goto Q
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cN
	if cN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
Q:
	ah = 0
	goto u
aZ:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cK {
		goto w
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cL
	if cL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto k
aw:
	ez = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bA
	Fn9145(m, ez)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eA = m.G31
	if S == eA {
		goto R
	}
	eB = m.G30
	if S == eB {
		goto R
	}
	eC = m.G5
	if S != eC {
		goto a0
	}
R:
	eD = m.G31
	cn = base.B2i32(S == eD)
a1:
	if cn != 0 {
		goto a2
	}
	cP = 0
	goto F
av:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d7 = m.G31
	if O == d7 {
		goto S
	}
	d8 = m.G30
	if O == d8 {
		goto S
	}
	d9 = m.G5
	if O != d9 {
		goto a3
	}
S:
	ea = m.G31
	bD = base.B2i32(O == ea)
a4:
	if bD == 0 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bE {
		q = ay
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bE + 1
	eb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = eb
a5:
	bF = 982
	ec = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+40))
	r = Fn9625(m, ec, ed)
	a = m.M
	if r != 0 {
		goto a6
	}
	aO = q
	aP = bF
	aQ = 0
	goto s
T:
	aB = 985
	bS = 0
	ej = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = m.Env.PyMemoryView_FromObject(m, ej)
	a = m.M
	if B != 0 {
		goto a7
	}
	bT = 0
	g = bT
	u = aB
	h = bT
	i = bS
	goto b
a6:
	bG = 0
	bH = Fn9643(m, q, r)
	a = m.M
	if bH < bG {
		g = q
		u = bF
		h = bG
		i = r
		goto b
	}
	if bH == 0 {
		goto a8
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bI {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bI + 1
a9:
	ee = *(*int32)(unsafe.Add(a, uint32(r)))
	az = ee
	ai = q
ba:
	if 1073741823 < az {
		w = ai
		goto x
	}
	bL = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		w = ai
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	w = ai
x:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto U
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	if bN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
	if P == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P
	if P != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	bO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
V:
	ef = m.G1
	bQ = 0
	eg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[28])))
	bR = Fn9644(m, eg, eh)
	a = m.M
	if bQ <= bR {
		goto bb
	}
	y = 983
	z = bQ
	goto c
bc:
	y = 981
	z = bB
	goto c
a3:
	bB = 0
	bC = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if bC < bB {
		goto bc
	}
	bD = bC
	goto a4
a8:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if !(bJ <= 1073741823) {
		w = r
		goto x
	}
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	az = bK
	ai = r
	goto ba
bb:
	if bR == 0 {
		goto T
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cP = ei
	goto F
a7:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bU {
		l = aC
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bU + 1
	ek = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = ek
bd:
	el = m.G5
	if l == el {
		aj = 2147483647
		goto z
	}
	em = *(*int32)(unsafe.Add(a, uint32(l)+4))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em)+87)))
	if en&1 == 0 {
		goto be
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bW = int32(uint32(bV) >> 3)
	switch bW {
	case 0:
		aj = bW
		goto z
	case 1:
		goto bf
	default:
	}
	eo = m.Env.PyLong_AsSsize_t(m, l)
	a = m.M
	G = eo
h:
	if G != -1 {
		aj = G
		goto z
	}
bg:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep != 0 {
		g = B
		u = aB
		h = l
		i = bS
		goto b
	}
	aj = -1
z:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		goto W
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	ak = 0
	b3 = m.Env.PySequence_GetSlice(m, B, ak, aj)
	a = m.M
	if b3 == ak {
		aO = B
		aP = aB
		aQ = ak
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b4 {
		goto X
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b5
	if b5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	al = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b3
	if al == 0 {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b6 {
		goto A
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b7
	if b7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b8 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b8 + 1
bh:
	eq = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[33])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	er = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if ca == 0 {
		goto bi
	}
	es = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, aE, b9)
	a = m.M
	H = es
bj:
	aF = 986
	if H == 0 {
		aO = C
		aP = aF
		aQ = ak
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ev
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	R = m.Env.PyObject_VectorcallMethod(m, ex, b, int32(-2147483644), int32(0))
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cb {
		goto Y
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cc
	if cc != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	cd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cd {
		goto Z
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ce
	if ce != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	aG = 0
	if R == aG {
		y = aF
		z = aG
		goto c
	}
	cf = Fn9534(m, l0, R, b+28)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		goto aa
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ch
	if ch != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	if cf == 1 {
		goto bk
	}
	ci = 0
	if cf != 0 {
		g = ci
		u = aF
		h = aG
		i = ci
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto aY
be:
	Q = m.Env.PyNumber_Index(m, l)
	a = m.M
	if Q == 0 {
		goto bg
	}
	aD = Fn9525(m, Q)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bZ {
		G = aD
		goto h
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b0
	if b0 != 0 {
		G = aD
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = aD
	goto h
bf:
	bX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bV&2 != 0 {
		goto bl
	}
	bY = bX
bm:
	G = bY
	goto h
bl:
	bY = 0 - bX
	goto bm
bi:
	et = m.Env.PyObject_GetAttr(m, aE, b9)
	a = m.M
	H = et
	goto bj
bk:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cj {
		goto B
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ck
	if ck != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
a2:
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	co = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < co {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = co + 1
bn:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cp {
		n = aH
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cp + 1
	eE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = eE
bo:
	eF = m.G5
	if n == eF {
		an = 2147483647
		goto i
	}
	eG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+87)))
	if eH&1 == 0 {
		goto bp
	}
	cq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cr = int32(uint32(cq) >> 3)
	switch cr {
	case 0:
		an = cr
		goto i
	case 1:
		goto bq
	default:
	}
	eI = m.Env.PyLong_AsSsize_t(m, n)
	a = m.M
	I = eI
j:
	if I != -1 {
		an = I
		goto i
	}
br:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		an = -1
		goto i
	}
	g = n
	u = 989
	h = 0
	i = x
	goto b
bs:
	y = 987
	z = cl
	goto c
a0:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if cm < cl {
		goto bs
	}
	cn = cm
	goto a1
i:
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cw {
		goto ab
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cx
	if cx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	aJ = 989
	cy = 0
	eK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	U = m.Env.PySequence_GetSlice(m, eK, cy, an)
	a = m.M
	if U != 0 {
		goto bt
	}
	g = 0
	u = aJ
	h = cy
	i = x
	goto b
bp:
	T = m.Env.PyNumber_Index(m, n)
	a = m.M
	if T == 0 {
		goto br
	}
	aI = Fn9525(m, T)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cu {
		I = aI
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cv
	if cv != 0 {
		I = aI
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	I = aI
	goto j
bq:
	cs = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cq&2 != 0 {
		goto bu
	}
	ct = cs
bv:
	I = ct
	goto j
bu:
	ct = 0 - cs
	goto bv
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	eL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eL
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	V = m.Env.PyObject_VectorcallMethod(m, eN, b, int32(-2147483645), int32(0))
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cz {
		goto ac
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cA
	if cA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	cB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cB {
		goto ad
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cC
	if cC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ad:
	aK = 0
	if V == aK {
		y = aJ
		z = aK
		goto c
	}
	cD = Fn9534(m, l0, V, b+28)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cE {
		goto ae
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ae:
	if cD == 1 {
		goto aZ
	}
	cG = 0
	if cD != 0 {
		g = cG
		u = aJ
		h = aK
		i = cG
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cH {
		goto af
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cI
	if cI != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ah = 2
	goto u
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cR
	goto l
au:
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	ap = m.Env.PyObject_VectorcallMethod(m, e1, b, int32(-2147483646), int32(0))
	a = m.M
	Fn9145(m, W)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cW {
		goto ag
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cX
	if cX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ag:
	if ap == 0 {
		d = l1
		e = 994
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cY {
		goto f
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cZ
	if cZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto f
an:
	aS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c9 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c9 + 1
bw:
	Y = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if Y != 0 {
		goto bx
	}
	aT = 0
ah:
	aU = aS
	aV = aT
	aW = v
	goto ao
bx:
	da = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < da {
		aT = Y
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = da + 1
	aT = Y
	goto ah
ar:
	dl = *(*int32)(unsafe.Add(a, uint32(D)))
	if dl <= 1073741823 {
		goto by
	}
	d = s
	e = E
	goto a
e:
	Fn9195(m, s, aU, aW, aV)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9238(m, s, fh, fi, fj)
	a = m.M
	d = s
	e = u
	goto a
aq:
	dj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dj {
		goto e
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dk
	if dk != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto e
by:
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dm
	if dm != 0 {
		d = s
		e = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = s
	e = E
	goto a
}
func Fn9996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dp, b, aL, dq, X, aM, ar, aN, as, aO, at, dr, ds, au, aP, av int32
	var aQ, Y, dt, du, dv, aw, dw, dx, aR, ax, ay, aS, dy, aT, aU, az int32
	var C, D, dz, dA, dB, dC, aV, dD, u, c, dE, dF, dG, aW, L, aX int32
	var dH, dI, aY, aZ, aA, a0, dJ, a1, dK, a2, dL, dM, E, aB, a3, a4 int32
	var a5, dN, dO, a6, dP, a7, dQ, dR, v, N, a8, a9, ba, dS, dT, bb int32
	var bc, bd, be, dU, bf, dV, bg, dW, dX, j, bh, bi, w, dY, dZ, k int32
	var bj, aC, bk, bl, bm, d0, d1, d2, d3, bn, bo, bp, bq, br, bs, d4 int32
	var aD, d5, O, bt, bu, d6, d7, d8, bv, o, d9, bw, ea, bx, eb, ec int32
	var p, by, bz, ed, ee, aE, aF, bA, bB, bC, bD, F, P, bE, bF, ef int32
	var eg, Z, bG, bH, bI, bJ, bK, bL, eh, bM, ei, bN, ej, ek, bO, el int32
	var bP, em, bQ, en, eo, q, ep, bR, eq, bS, er, es, G, bT, bU, bV int32
	var bW, bX, et, eu, bY, ev, bZ, ew, ex, r, ey, b0, ez, b1, eA, eB int32
	var b2, b3, b4, b5, eC, b6, eD, b7, eE, eF, s, b8, eG, b9, eH, ca int32
	var eI, eJ, H, cb, cc, eK, eL, aa, cd, ce, cf, cg, ch, ci, cj, ab int32
	var eM, eN, ac, ck, cl, cm, cn, eO, co, eP, cp, eQ, eR, h, cq, eS int32
	var eT, cr, cs, ct, ad, eU, cu, eV, ae, aG, af, ag, cv, g, ah, Q int32
	var i, l, eW, eX, cw, eY, aH, cx, aI, cy, aJ, cz, aK, cA, cB, eZ int32
	var e0, e1, cC, cD, e2, cE, e3, cF, e4, e5, e6, e7, cG, cH, cI, cJ int32
	var f, R, cK, cL, cM, cN, e8, e9, n, cO, cP, cQ, cR, fa, fb, fc int32
	var fd, cS, cT, cU, cV, cW, fe, ff, ai, cX, cY, cZ, c0, I, x, y int32
	var c1, c2, c3, c4, c5, c6, c7, c8, z, t, A, B, c9, da, S, T int32
	var U, db, dc, aj, ak, al, d, e, dd, J, K, de, df, am, dg, dh int32
	var an, di, dj, V, ao, fg, fh, fi, ap, dk, dl, aq, dm, dn, do, W int32
	var fj int64
	_, _ = dv, fi
	dp = m.G0
	b = dp - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aL = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dq
	fj = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fj
	if l3 == 0 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto d
	}
	if X == 0 {
		goto v
	}
	aM = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto w
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 88931
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 30796
	dt = m.G10
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, Y+124823, b)
	a = m.M
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 0 {
		goto n
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dm {
		goto n
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dn
	if dn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	do = m.G1
	Fn9822(m, do+88883, 241, do+1085)
	a = m.M
	W = 0
f:
	m.G0 = b + 80
	return W
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap == 0 {
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dk {
		goto e
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dl
	if dl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 88931
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 30796
	fg = m.G10
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, ao+124823, b+32)
	a = m.M
	goto d
af:
	V = C + 2
	goto c
ag:
	V = C + 3
	goto c
g:
	dD = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[38])))
	if dE == 0 {
		goto x
	}
	dF = m.G5
	if u != dF {
		goto ah
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dG
	aW = 242
	L = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if L != 0 {
		goto ai
	}
	d = 0
	e = aW
a:
	dd = m.G1
	Fn9822(m, dd+88883, e, dd+1085)
	a = m.M
	J = d
	K = 0
y:
	if J == 0 {
		goto o
	}
	de = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < de {
		goto o
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = df
	if df != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if am == 0 {
		goto p
	}
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		goto p
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dh
	if dh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an == 0 {
		W = K
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < di {
		W = K
		goto f
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dj
	if dj != 0 {
		W = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	W = K
	goto f
z:
	aR = (2 - l2) & 3
	if aR == 0 {
		az = l2
		goto aj
	}
	ax = l2
	ay = b + 56 + l2<<2
	aS = aR
ak:
	dy = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dy == 0 {
		V = ax
		goto c
	}
	aT = ax + 1
	aU = aS + -1
	if aU != 0 {
		ax = aT
		ay = ay + 4
		aS = aU
		goto ak
	}
	az = aT
aj:
	if uint32(l2+1) < 3 {
		goto g
	}
	C = az
	D = b + 56 + az<<2
al:
	dz = *(*int32)(unsafe.Add(a, uint32(D)))
	if dz == 0 {
		V = C
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if dA != 0 {
		goto am
	}
	V = C + 1
	goto c
ac:
	aw = 0
	dw = m.G1
	dx = Fn9933(m, l3, aM, b+64, aw, b+56, l2, X, dw+88931, aw)
	a = m.M
	if dx < aw {
		goto d
	}
	goto z
v:
	if l2 != 2 {
		goto ae
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aP {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aP + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aQ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	goto g
w:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aO + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	at = 0
	dr = m.G1
	ds = Fn9933(m, l3, aM, b+64, at, b+56, l2, X, dr+88931, at)
	a = m.M
	if ds < at {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto z
ad:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aN {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aN + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	goto w
am:
	dB = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dB == 0 {
		goto af
	}
	dC = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if dC == 0 {
		goto ag
	}
	aV = C + 4
	if aV != 2 {
		C = aV
		D = D + 16
		goto al
	}
	goto g
h:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	d = aj
	e = ak
	goto a
q:
	db = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < db {
		d = S
		e = T
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dc
	if dc != 0 {
		d = S
		e = T
		goto a
	}
	aj = S
	ak = T
	al = U
	goto h
b:
	c9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = da
	if da != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	if B == 0 {
		d = z
		e = A
		goto a
	}
	S = z
	T = A
	U = B
	goto q
B:
	c8 = 0
	z = c8
	t = c6
	A = c7
	B = c8
	goto b
x:
	dU = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[39])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bg == 0 {
		goto ar
	}
	dW = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, bf)
	a = m.M
	j = dW
as:
	bh = 244
	if j != 0 {
		goto at
	}
	d = 0
	e = bh
	goto a
ah:
	dJ = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[40])))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if a2 == 0 {
		goto au
	}
	dL = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	E = dL
av:
	aB = 0
	a3 = 243
	if E == aB {
		d = aB
		e = a3
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	dN = m.G5
	if E == dN {
		goto x
	}
	dO = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[40])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if a7 == 0 {
		goto aw
	}
	dQ = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	v = dQ
ax:
	if v == 0 {
		d = aB
		e = a3
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	N = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if N != 0 {
		goto ay
	}
	c6 = v
	c7 = 243
	goto B
ai:
	aX = 0
	dH = m.G23
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	Fn9856(m, dI, L, aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aY {
		d = aX
		e = aW
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aZ
	aA = 0
	a0 = 242
	if aZ == aA {
		aj = aA
		ak = a0
		al = L
		goto h
	}
	d = aA
	e = a0
	goto a
au:
	dM = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	E = dM
	goto av
aw:
	dR = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	v = dR
	goto ax
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	ba = 0
	dS = m.G23
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	Fn9856(m, dT, N, ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if !(bb <= 1073741823) {
		d = ba
		e = 243
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bc
	bd = 0
	be = 243
	if bc != 0 {
		d = bd
		e = be
		goto a
	}
	aj = bd
	ak = be
	al = N
	goto h
ar:
	dX = m.Env.PyObject_GetAttr(m, c, bf)
	a = m.M
	j = dX
	goto as
at:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bi + 1
az:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	k = m.Env.PyObject_VectorcallMethod(m, dZ, b+64, int32(-2147483647), w)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto r
	}
	aC = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		bl = aC
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk
aA:
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if k == 0 {
		d = w
		e = bh
		goto a
	}
	d0 = m.G31
	if k == d0 {
		goto E
	}
	d1 = m.G30
	if k == d1 {
		goto E
	}
	d2 = m.G5
	if k != d2 {
		goto aB
	}
E:
	d3 = m.G31
	bp = base.B2i32(k == d3)
aC:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	if bp == 0 {
		goto i
	}
	bs = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[42])))
	aD = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[43])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aD, d5)
	a = m.M
	if O == 0 {
		goto aD
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		o = O
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bt + 1
	o = O
G:
	d9 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[44])))
	ea = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bx == 0 {
		goto aE
	}
	eb = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, o, bw)
	a = m.M
	p = eb
aF:
	if p != 0 {
		goto aG
	}
	c6 = o
	c7 = 245
	goto B
j:
	c1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c1 {
		goto H
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c2
	if c2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	if y == 0 {
		d = w
		e = x
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c3 {
		d = w
		e = x
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c4
	c5 = 0
	if c4 != 0 {
		d = c5
		e = x
		goto a
	}
	aj = c5
	ak = x
	al = y
	goto h
aB:
	bn = 0
	bo = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bn <= bo {
		bp = bo
		goto aC
	}
	I = k
	x = 244
	y = bn
	goto j
i:
	eh = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[40])))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ei)+76))
	if bN == 0 {
		goto aH
	}
	ej = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, c, bM, u)
	a = m.M
	bO = ej
aI:
	if 0 <= bO {
		goto aJ
	}
	d = 0
	e = 246
	goto a
aD:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto I
	}
	d6 = m.G11
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bu, d7)
	a = m.M
	if d8 != 0 {
		goto aK
	}
	d = w
	e = 245
	goto a
I:
	bv = Fn9825(m, aD)
	a = m.M
	if bv != 0 {
		o = bv
		goto G
	}
	d = w
	e = 245
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aE:
	ec = m.Env.PyObject_GetAttr(m, o, bw)
	a = m.M
	p = ec
	goto aF
aG:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	ed = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ee = m.G43
	if ed == ee {
		goto aL
	}
	F = 0
	P = p
	bE = b + 64 | 4
	bF = -2147483645
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg
	Z = Fn9826(m, P, bE, bF)
	a = m.M
	if F == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bI {
		goto K
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bJ
	if bJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	if Z != 0 {
		goto aN
	}
	d = 0
	e = 245
	goto a
aL:
	aE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bA + 1
aO:
	bB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bB {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bB + 1
aP:
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	F = aF
	P = aE
	bE = b + 64
	bF = 4
	goto aM
aN:
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto i
aH:
	ek = m.Env.PyObject_SetAttr(m, c, bM, u)
	a = m.M
	bO = ek
	goto aI
aJ:
	el = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[46])))
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bQ == 0 {
		goto aQ
	}
	en = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	q = en
aR:
	if q != 0 {
		goto aS
	}
	d = 0
	e = 248
	goto a
aQ:
	eo = m.Env.PyObject_GetAttr(m, c, bP)
	a = m.M
	q = eo
	goto aR
aS:
	ep = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[47])))
	eq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bS == 0 {
		goto aT
	}
	er = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, q, bR)
	a = m.M
	G = er
aU:
	bT = 0
	if G != 0 {
		goto aV
	}
	I = q
	x = 248
	y = bT
	goto j
aT:
	es = m.Env.PyObject_GetAttr(m, q, bR)
	a = m.M
	G = es
	goto aU
aV:
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bU {
		goto M
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bV
	if bV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	et = m.G5
	if G != et {
		goto k
	}
	eu = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[46])))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if bZ == 0 {
		goto aW
	}
	ew = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	r = ew
aX:
	if r != 0 {
		goto aY
	}
	d = 0
	e = 251
	goto a
k:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b5 + 1
aZ:
	eC = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[48])))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if b7 == 0 {
		goto a0
	}
	eE = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, c, b6)
	a = m.M
	s = eE
a1:
	b8 = 252
	if s != 0 {
		goto a2
	}
	I = c
	x = b8
	y = bT
	goto j
aW:
	ex = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	r = ex
	goto aX
aY:
	ey = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[47])))
	ez = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)+76))
	if b1 == 0 {
		goto a3
	}
	eA = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, r, b0, u)
	a = m.M
	b2 = eA
a4:
	if 0 <= b2 {
		goto a5
	}
	S = 0
	T = 251
	U = r
	goto q
a3:
	eB = m.Env.PyObject_SetAttr(m, r, b0, u)
	a = m.M
	b2 = eB
	goto a4
a5:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto k
a0:
	eF = m.Env.PyObject_GetAttr(m, c, b6)
	a = m.M
	s = eF
	goto a1
a2:
	eG = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[49])))
	eH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if ca == 0 {
		goto a6
	}
	eI = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, s, b9)
	a = m.M
	H = eI
a7:
	if H != 0 {
		goto a8
	}
	I = c
	x = b8
	y = s
	goto j
a6:
	eJ = m.Env.PyObject_GetAttr(m, s, b9)
	a = m.M
	H = eJ
	goto a7
a8:
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cc
	if cc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, eL, b+64, int32(-2147483646), int32(0))
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto P
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cf {
		goto Q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cg
	if cg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	if aa == 0 {
		d = 0
		e = 252
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ch {
		goto R
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ci
	if ci != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
R:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
a9:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, eN, b+64, int32(-2147483647), ab)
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
	if ac == 0 {
		d = ab
		e = 254
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
T:
	eO = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[52])))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if cp == 0 {
		goto ba
	}
	eQ = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, c, co)
	a = m.M
	h = eQ
bb:
	if h != 0 {
		goto bc
	}
	d = ab
	e = 258
	goto a
ba:
	eR = m.Env.PyObject_GetAttr(m, c, co)
	a = m.M
	h = eR
	goto bb
bc:
	cq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eS = m.G20
	if cq == eS {
		goto bd
	}
	eT = m.G21
	if cq != eT {
		goto be
	}
bd:
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	if cr <= 1073741823 {
		goto bf
	}
	g = h
	ah = 0
	Q = 0
t:
	i = 0
	l = ah
l:
	if Q != 0 {
		goto bg
	}
	eW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eX = m.G20
	cw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eW != eX {
		goto bh
	}
	if cw <= l {
		goto m
	}
	eY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(eY+l<<2)))
	cx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cx < 1073741824 {
		aJ = aH
		cz = cx
		goto U
	}
	aK = aH
V:
	f = aK
	R = l + 1
bi:
	if i == 0 {
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		goto u
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cM + 1
bj:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	n = m.Env.PyObject_VectorcallMethod(m, e9, b+64, int32(-2147483647), cN)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto W
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	cQ = 259
	cR = 0
	if n != 0 {
		goto bk
	}
	z = f
	t = g
	A = cQ
	B = cR
	goto b
X:
	if 1073741823 < aG {
		g = ae
		ah = af
		Q = ag
		goto t
	}
	cv = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	if cv != 0 {
		g = ae
		ah = af
		Q = ag
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = ae
	ah = af
	Q = ag
	goto t
be:
	ad = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if ad != 0 {
		goto bl
	}
	S = 0
	T = 258
	U = h
	goto q
bf:
	cs = cr + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cs
	ct = 0
	ae = h
	aG = cs
	af = ct
	ag = ct
	goto X
bl:
	eU = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eU)+112))
	if cu == 0 {
		z = 0
		t = ad
		A = 258
		B = h
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = ad
	aG = eV
	af = -1
	ag = cu
	goto X
m:
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cC {
		goto Y
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cD
	if cD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	e2 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[52])))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(e3)+76))
	if cF == 0 {
		goto bm
	}
	e4 = m.G5
	e5 = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, c, cE, e4)
	a = m.M
	cG = e5
bn:
	if 0 <= cG {
		goto bo
	}
	d = i
	e = 261
	goto a
bg:
	cA = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cA != 0 {
		f = cA
		R = l
		goto bi
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto m
	}
	eZ = m.G22
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = Fn9857(m, cB, e0)
	a = m.M
	if e1 != 0 {
		goto bp
	}
	z = i
	t = g
	A = 258
	B = 0
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cz + 1
	aK = aJ
	goto V
bh:
	if cw <= l {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+16+l<<2)))
	cy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cy {
		aK = aI
		goto V
	}
	aJ = aI
	cz = cy
	goto U
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bm:
	e6 = m.G5
	e7 = m.Env.PyObject_SetAttr(m, c, cE, e6)
	a = m.M
	cG = e7
	goto bn
bo:
	cH = m.G5
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < cI {
		J = i
		K = cH
		goto y
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cI + 1
	J = i
	K = cJ
	goto y
bk:
	fa = m.G31
	if n == fa {
		goto Z
	}
	fb = m.G30
	if n == fb {
		goto Z
	}
	fc = m.G5
	if n != fc {
		goto bq
	}
Z:
	fd = m.G31
	cT = base.B2i32(n == fd)
br:
	cU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cU {
		goto aa
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cV
	if cV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	if cT != 0 {
		i = f
		l = R
		goto l
	}
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cW {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cW + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ai = m.Env.PyObject_VectorcallMethod(m, ff, b+64, int32(-2147483646), int32(0))
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cX {
		goto ab
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cY
	if cY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	if ai != 0 {
		goto bt
	}
	z = f
	t = g
	A = 260
	B = cR
	goto b
bq:
	cS = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= cS {
		cT = cS
		goto br
	}
	z = f
	t = g
	A = cQ
	B = n
	goto b
bt:
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cZ {
		i = f
		l = R
		goto l
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c0
	if c0 != 0 {
		i = f
		l = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	i = f
	l = R
	goto l
}
func Fn10094(m *base.Module, l0 int32) int32 {
	a := m.M
	var c1, d, c2, aG, c3, c4, c5, aH, aI, V, ah, aJ, aK, aL, aM, aN int32
	var aO, ai, c6, c7, c8, c9, aj, aP, ak, aQ, da, aR, al, db, aS, dc int32
	var aT, aU, aV, aW, aX, aY, aZ, am, f, I, a0, a1, an, dd, de, y int32
	var W, q, df, dg, a2, a3, dh, a4, a5, ao, J, di, dj, ap, X, aq int32
	var ar, Y, Z, as, aa, at, au, dk, dl, a6, a7, ab, dm, ac, a8, a9 int32
	var dn, ba, bb, do, r, bc, dp, bd, dq, be, dr, bf, ds, bg, dt, bh int32
	var du, bi, bj, bk, av, ad, dv, dw, dx, bl, K, dy, bm, dz, bn, dA int32
	var bo, bp, dB, L, N, bq, br, bs, bt, bu, dC, bv, dD, dE, dF, bw int32
	var O, bx, by, bz, bA, dG, dH, bB, dI, dJ, dK, dL, aw, dM, dN, dO int32
	var dP, ax, dQ, dR, bC, dS, dT, dU, dV, dW, dX, ay, dY, dZ, d0, d1 int32
	var e, d2, d3, z, bD, bE, d4, d5, d6, bF, bG, d7, d8, A, bH, bI int32
	var d9, ea, eb, bJ, bK, ec, ed, B, bL, bM, ee, ef, eg, bN, bO, eh int32
	var ei, C, bP, bQ, ej, ek, el, bR, bS, em, en, D, bT, bU, eo, ep int32
	var eq, bV, bW, P, er, es, et, eu, s, ev, bX, bY, ew, ex, ey, bZ int32
	var b0, ez, eA, E, b1, b2, eB, eC, eD, b3, b4, Q, eE, eF, eG, eH int32
	var t, eI, b5, b6, eJ, eK, eL, b7, b8, R, eM, eN, eO, eP, u, eQ int32
	var az, b9, eR, eS, eT, ca, cb, eU, eV, l, eW, cc, eX, cd, eY, eZ int32
	var j, ce, cf, e0, e1, n, e2, cg, e3, ch, e4, e5, k, ci, cj, e6 int32
	var ck, e7, cl, e8, e9, v, cm, cn, F, co, cp, cq, cr, cs, fa, fb int32
	var fc, ct, cu, G, cv, fd, fe, ff, cw, cx, S, fg, fh, fi, fj, w int32
	var fk, cy, fl, fm, fn, cz, cA, T, fo, fp, fq, fr, x, fs, cB, ft int32
	var fu, fv, cC, cD, H, cE, fw, fx, fy, cF, cG, cH, h, g, i, cI int32
	var cJ, ae, af, U, cK, cL, o, p, cM, cN, cO, aA, aB, cP, cQ, fz int32
	var fA, fB, aC, aD, cR, cS, cT, cU, cV, b, c, fC, cW, fD, fE, aE int32
	var cX, ag, fF, cY, cZ, fG, fH, fI, fJ, fK, fL, c0, aF int32
	_, _, _, _, _, _ = da, ev, eI, eQ, fk, fs
	c1 = m.G0
	d = c1 - 256
	m.G0 = d
	c2 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[55])))
	if aG == 0 {
		goto M
	}
	if aG != l0 {
		goto N
	}
	aF = 0
h:
	m.G0 = d + 256
	return aF
M:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aH {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH + 1
O:
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[55]))) = l0
	V = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[56]))) = V
	ah = 0
	if V != 0 {
		goto P
	}
	b = ah
	c = 1
a:
	fC = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[55])))
	if cW == 0 {
		goto Q
	}
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[56])))
	if b^1|base.B2i32(fE == 0) != 0 {
		ag = cW
		goto R
	}
	aE = m.G1
	Fn10104(m, aE+28376, c, aE+1990)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[55])))
	if cX == 0 {
		goto d
	}
	ag = cX
R:
	fF = m.G1
	*(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[55]))) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cY {
		goto d
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cZ
	if cZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
d:
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[55])))
	if fL != 0 {
		goto S
	}
	c0 = -1
T:
	aF = c0
	goto h
N:
	c3 = m.G1
	c4 = m.G6
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	m.Env.PyErr_SetString(m, c5, c3+122067)
	a = m.M
	aF = -1
	goto h
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ + 1
U:
	aK = m.G1
	aL = m.Env.PyImport_AddModuleRef(m, aK+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[57]))) = aL
	if aL == 0 {
		b = ah
		c = 1
		goto a
	}
	aM = m.G1
	aN = m.Env.PyImport_AddModuleRef(m, aM+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[58]))) = aN
	if aN == 0 {
		b = ah
		c = 1
		goto a
	}
	aO = 0
	ai = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[55])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[57])))
	c8 = m.Env.PyObject_SetAttrString(m, c6, ai+106005, c7)
	a = m.M
	if !(aO <= c8) {
		b = aO
		c = 1
		goto a
	}
	c9 = m.G7
	aj = *(*int32)(unsafe.Add(a, uint32(c9)))
	if aj&-65536 == 51314688 {
		goto V
	}
	aP = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(aj) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(aj)>>(uint(aP)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ak + 28381
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ak + 61814
	aQ = d + 48
	da = m.Env.PyOS_snprintf(m, aQ, int32(200), ak+92658, d+aP)
	a = m.M
	aR = 1
	al = 0
	db = m.Env.PyErr_WarnEx(m, al, aQ, aR)
	a = m.M
	if db < al {
		b = al
		c = aR
		goto a
	}
V:
	aS = 0
	dc = m.G1
	aT = m.Env.PyTuple_New(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[59]))) = aT
	if aT == 0 {
		b = aS
		c = 1
		goto a
	}
	aU = 0
	aV = m.G1
	aW = m.Env.PyBytes_FromStringAndSize(m, aV+125401, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[60]))) = aW
	if aW == 0 {
		b = aU
		c = 1
		goto a
	}
	aX = 0
	aY = m.G1
	aZ = m.Env.PyUnicode_FromStringAndSize(m, aY+125401, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[61]))) = aZ
	if aZ == 0 {
		b = aX
		c = 1
		goto a
	}
	am = 0
	f = m.Env.PyBytes_FromStringAndSize(m, am, int32(1411))
	a = m.M
	if f == am {
		b = am
		c = 1
		goto a
	}
	I = f + 16
	a0 = 0
	a1 = a0
	an = a0
W:
	dd = m.G1
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd+487760+an))))
	y = a1
	W = de | 65280
	q = an + 1
X:
	if W&1 == 0 {
		goto Y
	}
	df = m.G1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df+487760+q))))
	*(*uint8)(unsafe.Add(a, uint32(I+y))) = uint8(dg)
	a2 = 1
	Y = y + a2
	Z = q + a2
Z:
	if 1411 <= uint32(Y) {
		goto aa
	}
	if W&512 == 0 {
		a1 = Y
		an = Z
		goto W
	}
	y = Y
	W = int32(uint32(W) >> 1)
	q = Z
	goto X
aa:
	if Z != 1100 {
		goto ab
	}
	as = 0
	aa = as
	at = as
	au = as
ac:
	dk = m.G1
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk+487440+aa))))
	a6 = dl & 63
	a7 = 0
	ab = m.Env.PyUnicode_DecodeUTF8(m, I+at, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ab
	if ab == a7 {
		ac = ab
		goto i
	}
	if uint32(au) < 12 {
		ac = ab
		goto i
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ac = dm
i:
	if ac != 0 {
		goto ad
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	cV = 1
ae:
	b = 0
	c = cV
	goto a
Y:
	a3 = q + 2
	dh = m.G1
	a4 = dh + 487760 + q
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	ao = a5 & 255
	J = int32(*(*uint8)(unsafe.Add(a, uint32(a4+1))))
	if a5 <= -1 {
		goto af
	}
	ap = a3
	X = J
	aq = ao
k:
	ar = X + 3
	if ar == 0 {
		goto ag
	}
	base.MemoryCopy(m, I+y, I+(y-(aq+X))+-3, ar)
ag:
	Y = ar + y
	Z = ap
	goto Z
af:
	if !(base.I32_extend8_s(J) < 0) {
		ap = a3
		X = J & 31
		aq = J<<2&384 + ao
		goto k
	}
	di = m.G1
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di+487760+q+2))))
	ap = q + 3
	X = dj
	aq = J<<7&16256 + ao
	goto k
l:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = cT
	c = cU
	goto a
ab:
	fz = m.G1
	fA = m.G6
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	m.Env.PyErr_SetString(m, fB, fz+90949)
	a = m.M
	aC = 1
	aD = 0
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		b = aD
		c = aC
		goto a
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		b = aD
		c = aC
		goto a
	}
	cT = aD
	cU = aC
	goto l
ah:
	do = m.G1
	r = I + ba
	bc = m.Env.PyBytes_FromStringAndSize(m, r, int32(246))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[62]))) = bc
	if bc == 0 {
		goto e
	}
	dp = m.G1
	bd = m.Env.PyBytes_FromStringAndSize(m, r+246, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[63]))) = bd
	if bd == 0 {
		goto e
	}
	dq = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, r+278, int32(70))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[64]))) = be
	if be == 0 {
		goto e
	}
	dr = m.G1
	bf = m.Env.PyBytes_FromStringAndSize(m, r+348, int32(39))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[65]))) = bf
	if bf == 0 {
		goto e
	}
	ds = m.G1
	bg = m.Env.PyBytes_FromStringAndSize(m, r+387, int32(40))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[66]))) = bg
	if bg == 0 {
		goto e
	}
	dt = m.G1
	bh = m.Env.PyBytes_FromStringAndSize(m, r+427, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[67]))) = bh
	if bh == 0 {
		goto e
	}
	du = m.G1
	bi = m.Env.PyBytes_FromStringAndSize(m, r+460, int32(77))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[68]))) = bi
	if bi == 0 {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	av = 124
ai:
	ad = 1
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv+990020+av)))
	dx = m.Env.PyObject_Hash(m, dw)
	a = m.M
	if dx == -1 {
		cV = ad
		goto ae
	}
	bl = av + 4
	if bl != 464 {
		av = bl
		goto ai
	}
	K = 0
	dy = m.G1
	bm = m.Env.PyLong_FromLong(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[69]))) = bm
	if bm == K {
		b = K
		c = ad
		goto a
	}
	dz = m.G1
	bn = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[70]))) = bn
	if bn == 0 {
		b = K
		c = ad
		goto a
	}
	dA = m.G1
	bo = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[71]))) = bo
	if bo == 0 {
		b = K
		c = ad
		goto a
	}
	bp = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if bp == 0 {
		goto g
	}
	dB = m.G1
	L = m.Env.PyUnicode_FromStringAndSize(m, dB+114226, int32(9))
	a = m.M
	if L == 0 {
		goto g
	}
	N = m.Env.PyObject_GetItem(m, bp, L)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	if N == 0 {
		goto g
	}
	bs = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if bs == -1 {
		goto g
	}
	dC = m.G1
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[72]))) = bs
aj:
	dF = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = dF
	bw = 1
	O = m.Env.PyTuple_Pack(m, bw, d)
	a = m.M
	if O == 0 {
		goto ak
	}
	bx = m.G1
	by = Fn10095(m, 0, bx+838832, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[73]))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		bB = by
		goto al
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[73])))
	bB = dH
al:
	if bB != 0 {
		goto p
	}
ak:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto p
	}
	b = bw
	c = 1
	goto a
ad:
	dn = m.G1
	*(*int32)(unsafe.Add(a, uint32(dn+990020+aa+124))) = ac
	ba = at + a6
	bb = au + 1
	if bb != 78 {
		aa = aa + 4
		at = ba
		au = bb
		goto ac
	}
	goto ah
e:
	aA = 1
	aB = 0
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cP {
		b = aB
		c = aA
		goto a
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ
	if cQ == 0 {
		cT = aB
		cU = aA
		goto l
	}
	b = aB
	c = aA
	goto a
g:
	bv = 1
	dD = m.G1
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[72]))) = bv
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto aj
	}
	b = bv
	c = 1
	goto a
p:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ != 0 {
		goto b
	}
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[74])))
	if dL == 0 {
		goto an
	}
	aw = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[55])))
	dN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[75])))
	dO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[76])))
	dP = m.Env.PyObject_SetAttr(m, dM, dN, dO)
	a = m.M
	if dP < 0 {
		goto b
	}
an:
	ax = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ax == 0 {
		goto b
	}
	dQ = m.G1
	dR = m.Env.PyDict_GetItemString(m, ax, dQ+28381)
	a = m.M
	if dR != 0 {
		goto ao
	}
	bC = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[55])))
	dT = m.Env.PyDict_SetItemString(m, ax, bC+28381, dS)
	a = m.M
	if dT < 0 {
		goto b
	}
ao:
	dU = Fn10096(m)
	a = m.M
	if dU < 0 {
		goto b
	}
	dV = Fn10097(m)
	a = m.M
	if dV < 0 {
		goto b
	}
	dW = Fn10098(m)
	a = m.M
	if dW < 0 {
		goto b
	}
	dX = Fn10099(m)
	a = m.M
	if dX < 0 {
		goto b
	}
	ay = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[56])))
	dZ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[77])))
	d0 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[78])))
	d1 = m.Env.PyDict_SetItem(m, dY, dZ, d0)
	a = m.M
	if d1 < 0 {
		goto b
	}
	e = 1
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[79])))
	z = Fn10100(m, d3)
	a = m.M
	if z != 0 {
		goto ap
	}
	b = e
	c = 3
	goto a
b:
	cO = 1
	b = cO
	c = cO
	goto a
ap:
	bD = 0
	bE = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[56])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[80])))
	d6 = m.Env.PyDict_SetItem(m, d4, d5, z)
	a = m.M
	if bD <= d6 {
		goto aq
	}
	h = 3
	g = z
	i = bD
c:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto q
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if i == 0 {
		b = e
		c = h
		goto a
	}
	ae = h
	af = 0
	U = i
r:
	cK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cK {
		goto s
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cL
	if cL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	if af == 0 {
		b = e
		c = ae
		goto a
	}
	o = ae
	p = af
f:
	cM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cM {
		b = e
		c = o
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cN
	if cN != 0 {
		b = e
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = e
	c = o
	goto a
aq:
	bF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bF {
		goto t
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bG
	if bG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[81])))
	A = Fn10100(m, d8)
	a = m.M
	if A == 0 {
		b = e
		c = 4
		goto a
	}
	bH = 0
	bI = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[56])))
	ea = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[81])))
	eb = m.Env.PyDict_SetItem(m, d9, ea, A)
	a = m.M
	if !(bH <= eb) {
		h = 4
		g = A
		i = bH
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto u
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bK
	if bK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[82])))
	B = Fn10100(m, ed)
	a = m.M
	if B == 0 {
		b = e
		c = 5
		goto a
	}
	bL = 0
	bM = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[56])))
	ef = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[82])))
	eg = m.Env.PyDict_SetItem(m, ee, ef, B)
	a = m.M
	if !(bL <= eg) {
		h = 5
		g = B
		i = bL
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bO
	if bO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[83])))
	C = Fn10100(m, ei)
	a = m.M
	if C == 0 {
		b = e
		c = 6
		goto a
	}
	bP = 0
	bQ = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[56])))
	ek = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[83])))
	el = m.Env.PyDict_SetItem(m, ej, ek, C)
	a = m.M
	if !(bP <= el) {
		h = 6
		g = C
		i = bP
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bR {
		goto w
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bS
	if bS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[84])))
	D = Fn10100(m, en)
	a = m.M
	if D == 0 {
		b = e
		c = 7
		goto a
	}
	bT = 0
	bU = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[56])))
	ep = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[84])))
	eq = m.Env.PyDict_SetItem(m, eo, ep, D)
	a = m.M
	if !(bT <= eq) {
		h = 7
		g = D
		i = bT
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bV {
		goto x
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bW
	if bW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	P = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[85])))
	es = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[86])))
	et = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[56])))
	eu = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[87])))
	s = Fn10101(m, P+838752, er, es, et, eu)
	a = m.M
	if s == 0 {
		b = e
		c = 10
		goto a
	}
	ev = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	bX = 0
	bY = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[56])))
	ex = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[85])))
	ey = m.Env.PyDict_SetItem(m, ew, ex, s)
	a = m.M
	if !(bX <= ey) {
		h = 10
		g = s
		i = bX
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[88])))
	E = Fn10102(m, eA, d+52, -2147483648)
	a = m.M
	if E == 0 {
		b = e
		c = 17
		goto a
	}
	b1 = 0
	b2 = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[56])))
	eC = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[89])))
	eD = m.Env.PyDict_SetItem(m, eB, eC, E)
	a = m.M
	if !(b1 <= eD) {
		h = 17
		g = E
		i = b1
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	Q = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[90])))
	eF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[86])))
	eG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[56])))
	eH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[91])))
	t = Fn10101(m, Q+838768, eE, eF, eG, eH)
	a = m.M
	if t == 0 {
		b = e
		c = 20
		goto a
	}
	eI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	b5 = 0
	b6 = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[56])))
	eK = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[90])))
	eL = m.Env.PyDict_SetItem(m, eJ, eK, t)
	a = m.M
	if !(b5 <= eL) {
		h = 20
		g = t
		i = b5
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b7 {
		goto A
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b8
	if b8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	R = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[92])))
	eN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[86])))
	eO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[56])))
	eP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[93])))
	u = Fn10101(m, R+838784, eM, eN, eO, eP)
	a = m.M
	if u == 0 {
		b = e
		c = 30
		goto a
	}
	eQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	az = 0
	b9 = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[56])))
	eS = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[92])))
	eT = m.Env.PyDict_SetItem(m, eR, eS, u)
	a = m.M
	if !(az <= eT) {
		h = 30
		g = u
		i = az
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto B
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[84])))
	l = Fn10103(m, eV)
	a = m.M
	if l == 0 {
		b = e
		c = 37
		goto a
	}
	eW = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[94])))
	eX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if cd == 0 {
		goto ar
	}
	eY = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, l, cc)
	a = m.M
	j = eY
as:
	if j != 0 {
		goto at
	}
	h = 37
	g = l
	i = az
	goto c
ar:
	eZ = m.Env.PyObject_GetAttr(m, l, cc)
	a = m.M
	j = eZ
	goto as
at:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto C
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[80])))
	n = Fn10103(m, e1)
	a = m.M
	if n == 0 {
		ae = 37
		af = 0
		U = j
		goto r
	}
	e2 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[95])))
	e3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if ch == 0 {
		goto au
	}
	e4 = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, n, cg)
	a = m.M
	k = e4
av:
	if k == 0 {
		cH = n
		goto D
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ci {
		goto E
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cj
	if cj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	e6 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[96])))
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if cl == 0 {
		goto aw
	}
	e8 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, k, ck)
	a = m.M
	v = e8
ax:
	if v != 0 {
		goto ay
	}
	ae = 37
	af = k
	U = j
	goto r
au:
	e5 = m.Env.PyObject_GetAttr(m, n, cg)
	a = m.M
	k = e5
	goto av
D:
	h = 37
	g = cH
	i = j
	goto c
aw:
	e9 = m.Env.PyObject_GetAttr(m, k, ck)
	a = m.M
	v = e9
	goto ax
ay:
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto F
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = j
	F = m.Env.PyTuple_FromArray(m, d+48, int32(2))
	a = m.M
	if F == 0 {
		cH = v
		goto D
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		goto G
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	cq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cq {
		goto H
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cr
	if cr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	cs = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[56])))
	fb = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[97])))
	fc = m.Env.PyDict_SetItem(m, fa, fb, F)
	a = m.M
	if !(0 <= fc) {
		o = 37
		p = F
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ct {
		goto I
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cu
	if cu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	G = m.Env.PySet_New(m, int32(0))
	a = m.M
	if G == 0 {
		b = e
		c = 38
		goto a
	}
	cv = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[56])))
	fe = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[98])))
	ff = m.Env.PyDict_SetItem(m, fd, fe, G)
	a = m.M
	if !(0 <= ff) {
		o = 38
		p = G
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cw {
		goto J
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cx
	if cx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	S = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[99])))
	fh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[86])))
	fi = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[56])))
	fj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[100])))
	w = Fn10101(m, S+838800, fg, fh, fi, fj)
	a = m.M
	if w == 0 {
		b = e
		c = 41
		goto a
	}
	fk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	cy = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[56])))
	fm = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[99])))
	fn = m.Env.PyDict_SetItem(m, fl, fm, w)
	a = m.M
	if !(0 <= fn) {
		o = 41
		p = w
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cz {
		goto K
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cA
	if cA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	T = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[101])))
	fp = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[86])))
	fq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[56])))
	fr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[102])))
	x = Fn10101(m, T+838816, fo, fp, fq, fr)
	a = m.M
	if x == 0 {
		b = e
		c = 57
		goto a
	}
	fs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	cB = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[56])))
	fu = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[101])))
	fv = m.Env.PyDict_SetItem(m, ft, fu, x)
	a = m.M
	if !(0 <= fv) {
		o = 57
		p = x
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cC {
		goto L
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cD
	if cD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		goto b
	}
	cE = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[56])))
	fx = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[103])))
	fy = m.Env.PyDict_SetItem(m, fw, fx, H)
	a = m.M
	if !(0 <= fy) {
		o = 1
		p = H
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cF {
		goto d
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cG
	if cG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
Q:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG != 0 {
		goto d
	}
	fH = m.G1
	fI = m.G3
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	m.Env.PyErr_SetString(m, fJ, fH+28376)
	a = m.M
	goto d
S:
	c0 = 0
	goto T
}
func Fn10859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cY, b, am, cZ, ab, ac, an, ad, ao, c0, c1, ap, c2, aq, c3, ar int32
	var ae, c4, L, c5, c6, c7, N, as, at, O, au, af, ag, av, c8, aw int32
	var c9, ax, w, da, ay, c, db, az, dc, dd, D, de, aA, aB, aC, df int32
	var dg, dh, P, aD, aE, aF, di, dj, aG, aH, aI, dk, dl, dm, dn, aJ int32
	var aK, aL, aM, aN, do, dp, t, aO, aP, B, dq, dr, ds, dt, aQ, aR int32
	var aS, aT, aU, aV, du, dv, Q, aW, aX, aY, aZ, dw, a0, dx, a1, dy int32
	var dz, C, dA, dB, a2, a3, a4, dC, a5, dD, a6, dE, dF, j, a7, dG int32
	var dH, a8, ah, dI, a9, ba, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, bb int32
	var dS, bc, dT, dU, n, dV, bd, be, dW, dX, dY, bf, dZ, bg, bh, bi int32
	var d0, R, bj, bk, d1, bl, d2, bm, d3, d4, o, bn, bo, ai, d5, d6 int32
	var S, bp, aj, bq, br, bs, bt, bu, bv, l, bw, bx, d7, by, d8, bz int32
	var d9, ea, bA, bB, bC, bD, d, eb, bE, ec, bF, ed, ee, p, H, ef int32
	var eg, eh, ei, bG, bH, bI, bJ, k, ej, bK, ek, bL, el, em, q, en int32
	var eo, ep, eq, bM, bN, bO, bP, er, bQ, es, bR, et, eu, r, bS, bT int32
	var bU, ev, ew, h, bV, ak, bW, bX, bY, bZ, b0, b1, b2, ex, ey, u int32
	var b3, b4, ez, eA, eB, eC, b5, b6, b7, b8, b9, ca, cb, cc, eD, eE int32
	var eF, T, cd, ce, cf, cg, eG, ch, eH, ci, eI, eJ, s, cj, ck, cl int32
	var eK, eL, i, cm, al, cn, co, cp, cq, cr, cs, ct, eM, eN, v, cu int32
	var cv, eO, eP, eQ, eR, cw, cx, cy, cz, cA, eS, eT, eU, U, cB, cC int32
	var cD, cE, x, y, z, A, cF, cG, I, J, cH, cI, V, cJ, cK, cL int32
	var cM, W, X, Y, e, f, g, cN, E, F, G, cO, cP, cQ, cR, Z int32
	var cS, cT, aa, cU, cV, K int32
	var eV, eW, eX, cW, cX int64
	var eY, eZ float64
	_, _, _ = c7, de, dh
	cY = m.G0
	b = cY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	am = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cZ
	eV = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eV
	if l3 == 0 {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto m
	}
	if ab == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 49368
	de = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ac
	}
	aA = D + 6360
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 1 {
		goto ae
	}
	aB = 2
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	if l2 < 1 {
		goto ag
	}
	aC = D + 30796
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, D+124823, b)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aD {
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aE
	if aE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	aF = m.G1
	Fn10708(m, aF+49347, 252, aF+1833)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
A:
	aH = 0
	if aH <= aG {
		goto ai
	}
	aI = 0
	e = aI
	f = aI
	g = 264
a:
	cN = m.G1
	Fn10708(m, cN+49347, g, cN+1833)
	a = m.M
	E = e
	F = f
	G = aH
B:
	if E == 0 {
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cO {
		goto o
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cP
	if cP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if F == 0 {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cQ {
		goto p
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cR
	if cR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z == 0 {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cS {
		goto q
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cT
	if cT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == 0 {
		K = G
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cU {
		K = G
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cV
	if cV != 0 {
		K = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	K = G
	goto f
aj:
	di = m.G31
	dj = m.Env.PyObject_SetAttr(m, c, ay, di)
	a = m.M
	aG = dj
	goto A
g:
	da = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[106])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(db)+76))
	if az == 0 {
		goto aj
	}
	dc = m.G31
	dd = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, c, ay, dc)
	a = m.M
	aG = dd
	goto A
x:
	switch l2 + -1 {
	case 0:
		af = 0
		goto C
	case 1:
		goto ak
	default:
		goto ab
	}
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
y:
	c0 = m.G1
	c1 = Fn10815(m, l3, l1+l2<<2, b+56, b+72, l2, ab, c0+49368)
	a = m.M
	if c1 < 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap != 0 {
		ae = ap
		goto al
	}
	c2 = m.G30
	aq = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aq {
		goto am
	}
	c3 = m.G30
	*(*int32)(unsafe.Add(a, uint32(c3))) = aq + 1
am:
	ar = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	ae = ar
al:
	if l2 != 0 {
		w = ae
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c4 != 0 {
		w = ae
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 49368
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 125401
	c5 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, L+124823, b+32)
	a = m.M
	goto m
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ao {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ao + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	goto y
aa:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < an {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = an + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	goto z
C:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < av {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = av + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	if af != 0 {
		w = af
		goto g
	}
	c8 = m.G30
	aw = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aw {
		goto aq
	}
	c9 = m.G30
	*(*int32)(unsafe.Add(a, uint32(c9))) = aw + 1
aq:
	ax = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	w = ax
	goto g
ak:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	af = O
	goto C
ac:
	aA = D + 7330
	goto ad
ae:
	aB = 1
	goto af
ag:
	aC = D + 125401
	goto ah
ai:
	dk = m.G31
	if w == dk {
		goto D
	}
	dl = m.G30
	if w == dl {
		goto D
	}
	dm = m.G5
	if w != dm {
		goto as
	}
D:
	dn = m.G31
	aL = base.B2i32(w == dn)
at:
	if aL == 0 {
		goto d
	}
h:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
au:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	t = m.Env.PyObject_VectorcallMethod(m, dp, b+56, int32(-2147483647), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	B = 0
	if t != 0 {
		goto av
	}
	e = 0
	f = B
	g = 266
	goto a
as:
	aJ = 0
	aK = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if aJ <= aK {
		aL = aK
		goto at
	}
	e = 0
	f = aJ
	g = 265
	goto a
i:
	e = W
	f = X
	g = Y
	goto a
F:
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	W = cJ
	X = cL
	Y = cM
	goto i
r:
	cH = *(*int32)(unsafe.Add(a, uint32(I)))
	if cH <= 1073741823 {
		goto aw
	}
	e = 0
	f = B
	g = J
	goto a
b:
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cF {
		W = x
		X = z
		Y = A
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cG
	if cG == 0 {
		cJ = x
		cK = y
		cL = z
		cM = A
		goto F
	}
	e = x
	f = z
	g = A
	goto a
d:
	d = 0
j:
	eb = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[108])))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bF == 0 {
		goto ax
	}
	ed = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	p = ed
ay:
	H = 0
	if p != 0 {
		goto az
	}
	e = d
	f = H
	g = 273
	goto a
av:
	dq = m.G31
	if t == dq {
		goto G
	}
	dr = m.G30
	if t == dr {
		goto G
	}
	ds = m.G5
	if t != ds {
		goto aA
	}
G:
	dt = m.G31
	aR = base.B2i32(t == dt)
aB:
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto H
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if aR != 0 {
		goto aC
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
aD:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, dv, b+56, int32(-2147483647), aV)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto I
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if Q != 0 {
		goto aE
	}
	e = 0
	f = B
	g = 267
	goto a
aA:
	aQ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto aB
	}
	I = t
	J = 266
	goto r
c:
	if l != 0 {
		goto aF
	}
	I = j
	J = 269
	goto r
k:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	if R == 0 {
		goto d
	}
	d1 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[110])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bm == 0 {
		goto aG
	}
	d3 = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	o = d3
aH:
	bn = 271
	if o != 0 {
		goto aI
	}
	e = 0
	f = B
	g = bn
	goto a
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if a9 != 0 {
		goto aK
	}
	bi = bh
aL:
	d0 = m.Env.PyLong_FromLong(m, bi+-1)
	a = m.M
	l = d0
	goto c
aC:
	dR = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[111])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bc == 0 {
		goto aM
	}
	dT = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	n = dT
aN:
	if n != 0 {
		goto aO
	}
	e = 0
	f = B
	g = 270
	goto a
aE:
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aY {
		goto K
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aZ
	if aZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
K:
	dw = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[111])))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if a1 == 0 {
		goto aP
	}
	dy = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, a0)
	a = m.M
	C = dy
aQ:
	if C != 0 {
		goto aR
	}
	e = 0
	f = B
	g = 268
	goto a
aP:
	dz = m.Env.PyObject_GetAttr(m, c, a0)
	a = m.M
	C = dz
	goto aQ
aR:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[112])))
	a2 = Fn10858(m, C, dB)
	a = m.M
	if !(0 <= a2) {
		I = C
		J = 268
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto L
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	if a2 == 0 {
		goto h
	}
	dC = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[111])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if a6 == 0 {
		goto aS
	}
	dE = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	j = dE
aT:
	if j != 0 {
		goto aU
	}
	e = 0
	f = B
	g = 269
	goto a
aS:
	dF = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	j = dF
	goto aT
aU:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dG = m.G36
	dH = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[113])))
	if a7 != dG {
		goto aV
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ah&1 == 0 {
		goto aW
	}
	dI = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	l = dI
	goto c
aV:
	dO = m.G35
	if a7 != dO {
		goto aX
	}
	eY = *(*float64)(unsafe.Add(a, uint32(j)+8))
	dP = m.Env.PyFloat_FromDouble(m, base.F64_add(eY, float64(-1)))
	a = m.M
	l = dP
	goto c
aW:
	a9 = ah & 2
	ba = int32(uint32(ah) >> 3)
	if ba == 1 {
		goto aJ
	}
	if ba != 2 {
		goto aY
	}
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	cW = eW<<30 | eX
	if a9 != 0 {
		goto aZ
	}
	cX = cW
a0:
	dJ = m.Env.PyLong_FromLongLong(m, cX+-1)
	a = m.M
	l = dJ
	goto c
aY:
	dK = m.G36
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+48))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	dN = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, j, a8)
	a = m.M
	l = dN
	goto c
aZ:
	cX = 0 - cW
	goto a0
aX:
	dQ = m.Env.PyNumber_InPlaceSubtract(m, j, a8)
	a = m.M
	l = dQ
	goto c
aM:
	dU = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	n = dU
	goto aN
aO:
	dV = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[112])))
	if n == bd {
		R = 1
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dW = m.G36
	if be == dW {
		dX = *(*int32)(unsafe.Add(a, uint32(n)+8))
		R = dX & 1
		goto k
	}
	dY = m.G35
	if be == dY {
		eZ = *(*float64)(unsafe.Add(a, uint32(n)+8))
		R = base.F64_eq(eZ, float64(0))
		goto k
	}
	bf = 0
	dZ = m.Env.PyObject_RichCompare(m, n, bd, int32(2))
	a = m.M
	bg = Fn10839(m, dZ)
	a = m.M
	if bf <= bg {
		R = bg
		goto k
	}
	x = bf
	y = n
	z = 0
	A = 270
	goto b
aK:
	bi = 0 - bh
	goto aL
aG:
	d4 = m.Env.PyObject_GetAttr(m, c, bl)
	a = m.M
	o = d4
	goto aH
aI:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bo + 1
a1:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	S = m.Env.PyObject_VectorcallMethod(m, d6, b+56, int32(-2147483647), ai)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto s
	}
	aj = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		br = aj
		goto a2
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto s
	}
	br = bq
a2:
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	bt = 0
	if S == bt {
		e = bt
		f = ai
		g = bn
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bu {
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bv
	if bv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
aF:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	d7 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[111])))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(d8)+76))
	if bz == 0 {
		goto a3
	}
	d9 = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, c, by, l)
	a = m.M
	bA = d9
a4:
	bB = 0
	if bB <= bA {
		goto a5
	}
	x = bB
	y = l
	z = 0
	A = 269
	goto b
a3:
	ea = m.Env.PyObject_SetAttr(m, c, by, l)
	a = m.M
	bA = ea
	goto a4
a5:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto h
ax:
	ee = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	p = ee
	goto ay
az:
	ef = m.G31
	if p == ef {
		goto N
	}
	eg = m.G30
	if p == eg {
		goto N
	}
	eh = m.G5
	if p != eh {
		goto a6
	}
N:
	ei = m.G31
	bH = base.B2i32(p == ei)
a7:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	if bH != 0 {
		goto a8
	}
	k = 0
l:
	ej = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[115])))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if bL == 0 {
		goto a9
	}
	el = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, c, bK)
	a = m.M
	q = el
ba:
	if q != 0 {
		goto bb
	}
	e = d
	f = k
	g = 277
	goto a
a6:
	bG = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= bG {
		bH = bG
		goto a7
	}
	x = d
	y = p
	z = 0
	A = 273
	goto b
a8:
	eG = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[108])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if ci == 0 {
		goto bc
	}
	eI = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, c, ch)
	a = m.M
	s = eI
bd:
	cj = 274
	if s == 0 {
		e = d
		f = H
		g = cj
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ck + 1
be:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cl
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	i = m.Env.PyObject_VectorcallMethod(m, eL, b+56, int32(-2147483647), cl)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cm {
		goto t
	}
	al = cm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		co = al
		goto bf
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto t
	}
	co = cn
bf:
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cp
	if cp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if i == 0 {
		e = d
		f = H
		g = cj
		goto a
	}
	if d == 0 {
		goto u
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto u
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cs + 1
bg:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ct
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	v = m.Env.PyObject_VectorcallMethod(m, eN, b+56, int32(-2147483647), ct)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto P
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	if v != 0 {
		goto bh
	}
	W = i
	X = H
	Y = 275
	goto i
a9:
	em = m.Env.PyObject_GetAttr(m, c, bK)
	a = m.M
	q = em
	goto ba
bb:
	en = m.G31
	if q == en {
		goto Q
	}
	eo = m.G30
	if q == eo {
		goto Q
	}
	ep = m.G5
	if q != ep {
		goto bi
	}
Q:
	eq = m.G31
	bN = base.B2i32(q == eq)
bj:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	if bN == 0 {
		goto bk
	}
	er = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[115])))
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if bR == 0 {
		goto bl
	}
	et = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	r = et
bm:
	bS = 278
	if r == 0 {
		e = d
		f = k
		g = bS
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bT + 1
bn:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	h = m.Env.PyObject_VectorcallMethod(m, ew, b+56, int32(-2147483647), bU)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto v
	}
	ak = bV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		bX = ak
		goto bo
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto v
	}
	bX = bW
bo:
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if h == 0 {
		e = d
		f = k
		g = bS
		goto a
	}
	if k == 0 {
		goto w
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bZ {
		goto w
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b0
	if b0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b1 + 1
bp:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	u = m.Env.PyObject_VectorcallMethod(m, ey, b+56, int32(-2147483647), b2)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto S
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	if u != 0 {
		goto bq
	}
	e = d
	f = h
	g = 279
	goto a
bi:
	bM = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= bM {
		bN = bM
		goto bj
	}
	x = d
	y = q
	z = k
	A = 277
	goto b
T:
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto U
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if b9 != 0 {
		k = h
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cc {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cc + 1
br:
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eD
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	T = m.Env.PyObject_VectorcallMethod(m, eF, b+56, int32(-2147483646), int32(0))
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	if T != 0 {
		goto bs
	}
	e = d
	f = h
	g = 280
	goto a
bk:
	b6 = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		E = d
		F = k
		G = b6
		goto B
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7 + 1
	E = d
	F = k
	G = b8
	goto B
bl:
	eu = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	r = eu
	goto bm
bq:
	ez = m.G31
	if u == ez {
		goto W
	}
	eA = m.G30
	if u == eA {
		goto W
	}
	eB = m.G5
	if u != eB {
		goto bt
	}
W:
	eC = m.G31
	b9 = base.B2i32(u == eC)
	goto T
bt:
	b5 = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= b5 {
		b9 = b5
		goto T
	}
	x = d
	y = u
	z = h
	A = 279
	goto b
bs:
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		k = h
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		k = h
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	k = h
	goto l
bc:
	eJ = m.Env.PyObject_GetAttr(m, c, ch)
	a = m.M
	s = eJ
	goto bd
bh:
	eO = m.G31
	if v == eO {
		goto X
	}
	eP = m.G30
	if v == eP {
		goto X
	}
	eQ = m.G5
	if v != eQ {
		goto bu
	}
X:
	eR = m.G31
	cx = base.B2i32(v == eR)
bv:
	cy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cy {
		goto Y
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cz
	if cz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	if cx != 0 {
		d = i
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cA + 1
bw:
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eS
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	U = m.Env.PyObject_VectorcallMethod(m, eU, b+56, int32(-2147483646), int32(0))
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cB {
		goto Z
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	if U != 0 {
		goto bx
	}
	W = i
	X = H
	Y = 276
	goto i
bu:
	cw = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= cw {
		cx = cw
		goto bv
	}
	x = i
	y = v
	z = 0
	A = 275
	goto b
bx:
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cD {
		d = i
		goto j
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cE
	if cE != 0 {
		d = i
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = i
	goto j
aw:
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cI
	V = 0
	if cI != 0 {
		e = V
		f = V
		g = J
		goto a
	}
	cJ = V
	cK = I
	cL = V
	cM = J
	goto F
}
func Fn11006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, dy, b, aR, au, av, aS, dz, dA, aT, dB, aU, dC, aV, aw, aW int32
	var dD, aX, dE, aY, ax, dF, V, dG, dH, dI, W, aZ, a0, ay, a1, dJ int32
	var X, dK, a2, dL, az, aA, aB, dM, Y, a3, dN, aC, dO, N, a4, Z int32
	var dP, dQ, dR, aa, a5, a6, ab, a7, a8, a9, ba, dS, dT, dU, bb, l int32
	var dV, bc, dW, bd, dX, dY, h, be, bf, bg, dZ, d0, ac, ad, bh, bi int32
	var bj, bk, bl, O, B, bm, bn, C, bo, bp, bq, br, bs, aD, bt, bu int32
	var bv, d1, bw, d2, d3, d4, d5, D, bx, aE, by, bz, bA, bB, bC, d6 int32
	var aF, d7, P, bD, bE, d8, d9, ea, bF, aG, o, eb, ec, ae, af, bG int32
	var bH, bI, bJ, E, Q, bK, bL, ed, r, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, ee, s, bV, bW, t, ef, bX, bY, eg, eh, bZ, d, ei, b0 int32
	var b1, u, b2, b3, b4, ag, ej, b5, v, ek, ah, aH, b6, b7, b8, b9 int32
	var F, R, ca, cb, cc, c, cd, ce, cf, cg, ch, ci, cj, S, el, aI int32
	var w, em, ck, aJ, cl, aK, cm, en, ai, e, f, cn, eo, ep, aj, co int32
	var cp, cq, cr, ak, cs, ct, cu, cv, cw, cx, cy, eq, cz, er, cA, es int32
	var cB, G, H, I, J, et, cC, eu, ev, ew, cD, ex, ey, ez, eA, g int32
	var cE, cF, cG, cH, eB, eC, eD, eE, eF, aL, cI, cJ, eG, aM, cK, al int32
	var cL, cM, cN, cO, T, am, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, an, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, eH, eI, da, eJ int32
	var eK, eL, eM, K, db, dc, dd, de, eN, eO, aN, aO, df, dg, x, y int32
	var i, j, k, ao, dh, di, z, n, L, ap, dj, dk, dl, dm, aq, dn int32
	var do, dp, aP, p, q, dq, dr, A, ar, ds, dt, as, du, dv, at, dw int32
	var dx, U int32
	var eP, eQ int64
	_, _ = dI, dR
	aQ = 0
	dy = m.G0
	b = dy - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aR = m.G1
	eP = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eQ
	if l3 == aQ {
		goto I
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto i
	}
	if au == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 49574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 125401
	dP = m.G10
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, Z+124823, b)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ab == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	a9 = m.G1
	Fn10888(m, a9+49444, 170, a9+1175)
	a = m.M
	U = 0
g:
	m.G0 = b + 112
	return U
h:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == 0 {
		goto l
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ds {
		goto l
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dt
	if dt != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if as == 0 {
		goto m
	}
	du = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < du {
		goto m
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dv
	if dv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if at == 0 {
		U = A
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dw {
		U = A
		goto g
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dx
	if dx != 0 {
		U = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	U = A
	goto g
c:
	dq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dq {
		A = q
		goto h
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dr
	if dr != 0 {
		A = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	A = q
	goto h
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto n
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dj {
		goto n
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dk
	if dk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
n:
	if n == 0 {
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dl {
		goto o
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dm
	if dm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aq == 0 {
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dn {
		goto p
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = do
	if do != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
p:
	dp = m.G1
	Fn10888(m, dp+49444, L, dp+1175)
	a = m.M
	aP = 0
	if z == aP {
		A = aP
		goto h
	}
	p = z
	q = aP
	goto c
a:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ao == 0 {
		z = i
		n = j
		L = k
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dh {
		z = i
		n = j
		L = k
		goto d
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = di
	if di != 0 {
		z = i
		n = j
		L = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	z = i
	n = j
	L = k
	goto d
b:
	i = 0
	j = x
	k = y
	goto a
K:
	x = 0
	y = 199
	goto b
q:
	dV = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[121])))
	dW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bd == 0 {
		goto al
	}
	dX = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, l, bc)
	a = m.M
	h = dX
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	be = 199
	if h == 0 {
		x = l
		y = be
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d0 = m.G43
	if dZ == d0 {
		goto an
	}
	bl = b + 68
	O = h
	B = 0
	bm = -2147483648
ao:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	C = Fn10891(m, O, bl, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	if B == bn {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	if C == aD {
		i = aD
		j = bq
		k = be
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	d1 = m.G5
	if C == d1 {
		goto ap
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d3
	d4 = m.G6
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	D = Fn10891(m, d5, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	bx = 201
	if D != 0 {
		goto aq
	}
	z = bv
	n = 0
	L = bx
	goto d
ar:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto as
	}
	dS = m.G11
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, ba, dT)
	a = m.M
	if dU == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bb = Fn10890(m, aC)
	a = m.M
	if bb == 0 {
		goto K
	}
	l = bb
	goto q
s:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	a3 = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[123])))
	aC = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[124])))
	dO = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dN, aC, dO)
	a = m.M
	if N == Y {
		goto ar
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a4 {
		l = N
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a4 + 1
	l = N
	goto q
I:
	if l2 != 1 {
		goto ak
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a1 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a1 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	dJ = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if X < 1073741824 {
		goto au
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dK
O:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	aA = az
	aB = az
	goto s
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto f
J:
	dz = m.G1
	dA = Fn10977(m, l3, l1+l2<<2, b+64, b+88, l2, au, dz+49574)
	a = m.M
	if dA < 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aT != 0 {
		aw = aT
		goto av
	}
	dB = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < aU {
		goto aw
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = aU + 1
aw:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	aw = aV
av:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aW != 0 {
		ax = aW
		goto ax
	}
	dD = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aX {
		goto ay
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = aX + 1
ay:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	ax = aY
ax:
	if l2 != 0 {
		aA = ax
		aB = aw
		goto s
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dF != 0 {
		aA = ax
		aB = aw
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 49574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 125401
	dG = m.G10
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, V+124823, b+32)
	a = m.M
	goto i
aj:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aS {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aS + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	goto J
au:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = X + 1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a2
	if X == 1073741823 {
		goto O
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = X + 2
	goto O
al:
	dY = m.Env.PyObject_GetAttr(m, l, bc)
	a = m.M
	h = dY
	goto am
an:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bh {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bh + 1
aA:
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bi {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bi + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto P
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	bl = b + 64
	O = ad
	B = ac
	bm = 1
	goto ao
ap:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	bC = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[123])))
	aF = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[125])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aF, d7)
	a = m.M
	if P == bB {
		goto aC
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bD + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	o = P
aE:
	eb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ec = m.G43
	if eb == ec {
		goto aF
	}
	E = 0
	Q = o
	bK = b + 68
	bL = -2147483648
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	ed = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[126])))
	if r == 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bM + 1
aH:
	bN = m.Env.PyObject_Vectorcall(m, Q, bK, bL, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	if E == 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	if bP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bQ {
		goto Q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bU
	if bN == bU {
		goto e
	}
	ee = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[127])))
	t = m.Env.X_PyType_Lookup(m, bV, bW)
	a = m.M
	if t == 0 {
		goto aI
	}
	ef = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ef)+136))
	if bX != 0 {
		goto aJ
	}
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bY {
		d = t
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bY + 1
	d = t
S:
	ei = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[128])))
	u = m.Env.X_PyType_Lookup(m, b0, b1)
	a = m.M
	if u == 0 {
		goto aK
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+136))
	if b3 != 0 {
		goto aL
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b4 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b4 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	b5 = b2
	v = u
aN:
	ek = m.G43
	if b5 == ek {
		goto aO
	}
	F = 0
	R = v
	ca = b + 68
	cb = -2147483648
aP:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	c = Fn10891(m, R, ca, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	if F == cc {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	cf = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cf {
		goto T
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cg
	if cg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
T:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	if c == ch {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aI = el
aQ:
	w = *(*int32)(unsafe.Add(a, uint32(aI)))
	if w == 0 {
		goto aR
	}
	em = m.G5
	if w != em {
		goto aS
	}
aR:
	ck = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if ck != 0 {
		aI = ck
		goto aQ
	}
	aJ = 0
	ai = aJ
	e = aJ
	f = aJ
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dM
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, ep, b+64, int32(-2147483646), int32(0))
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto V
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cp
	if cp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cq
	if aj == cq {
		goto aV
	}
	cr = *(*int32)(unsafe.Add(a, uint32(S)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ai
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cs
	if ak == cs {
		goto w
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ct {
		goto w
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cu
	if cu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto x
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		goto y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	eq = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[130])))
	er = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(er)+64))
	if cA != 0 {
		goto aW
	}
	es = m.Env.PyObject_Call(m, d, cz, int32(0))
	a = m.M
	K = es
W:
	db = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < db {
		goto X
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dc
	if dc != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if K != 0 {
		goto aX
	}
	i = c
	j = 0
	k = 204
	goto a
aq:
	aE = 0
	Fn10920(m, D, aE, aE)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		goto Y
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bz
	if bz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	z = aE
	n = bA
	L = bx
	goto d
e:
	x = 0
	y = 204
	goto b
aC:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto Z
	}
	d8 = m.G11
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bE, d9)
	a = m.M
	if ea != 0 {
		goto aY
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	x = bF
	y = 204
	goto b
Z:
	aG = Fn10890(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	if aG == 0 {
		goto e
	}
	o = aG
	goto aE
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aF:
	ae = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bG {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bG + 1
aZ:
	bH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bH {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bH + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto aa
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	E = ae
	Q = af
	bK = b + 64
	bL = 1
	goto aG
aJ:
	bZ = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, t, s, bV)
	a = m.M
	if bZ == 0 {
		goto e
	}
	d = bZ
	goto S
aI:
	eg = m.G4
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.Env.PyErr_SetObject(m, eh, bW)
	a = m.M
	goto e
v:
	aN = 0
	aO = 204
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		x = aN
		y = aO
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dg
	if dg != 0 {
		x = aN
		y = aO
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	x = aN
	y = aO
	goto b
aK:
	eN = m.G4
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	m.Env.PyErr_SetObject(m, eO, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto v
aL:
	ag = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, u, s, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	if ag == 0 {
		goto v
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	b5 = ej
	v = ag
	goto aN
aO:
	ah = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b6 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b6 + 1
a1:
	b7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b7 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b7 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b8 {
		goto ab
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	if b9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ab:
	F = aH
	R = ah
	ca = b + 64
	cb = 1
	goto aP
aS:
	cl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cl {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cl + 1
a3:
	aK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cm {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cm + 1
a4:
	en = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	ai = w
	e = aK
	f = en
	goto aT
aW:
	eH = m.G1
	eI = m.Env.Py_EnterRecursiveCall(m, eH+19531)
	a = m.M
	if eI != 0 {
		goto ac
	}
	da = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, d, cz, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if da != 0 {
		K = da
		goto W
	}
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ != 0 {
		goto ac
	}
	eK = m.G1
	eL = m.G12
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	m.Env.PyErr_SetString(m, eM, eK+56327)
	a = m.M
ac:
	K = 0
	goto W
aV:
	cB = m.G1
	Fn10888(m, cB+49444, 205, cB+1175)
	a = m.M
	Fn10985(m, S, b+100, b+108, b+104)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if J == 0 {
		goto z
	}
	et = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(et)+64))
	if cC != 0 {
		goto a5
	}
	eu = m.Env.PyObject_Call(m, d, J, int32(0))
	a = m.M
	g = eu
ad:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto ae
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	cG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cG {
		goto af
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cH
	if cH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	if g == 0 {
		goto z
	}
	eB = m.G31
	if g == eB {
		goto ag
	}
	eC = m.G30
	if g == eC {
		goto ag
	}
	eD = m.G5
	if g != eD {
		goto a6
	}
ag:
	eE = m.G31
	aL = base.B2i32(g == eE)
a7:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto ah
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	if aL < 0 {
		goto z
	}
	if aL != 0 {
		goto a8
	}
	eG = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10915(m, eG, G, H, I)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
z:
	cK = *(*int32)(unsafe.Add(a, uint32(S)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = ai
	if al == 0 {
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cL {
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cM
	if cM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
A:
	if e == 0 {
		goto B
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cN {
		goto B
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cO
	if cO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	T = 0
	am = 204
	if f == T {
		i = c
		j = T
		k = am
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cP {
		i = c
		j = T
		k = am
		goto a
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ
	if cQ != 0 {
		i = c
		j = T
		k = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = T
	k = am
	goto a
a8:
	if G == 0 {
		goto C
	}
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cR {
		goto C
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cS
	if cS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cT
	if H == cT {
		goto D
	}
	cU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cU {
		goto D
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cV
	if cV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cW
	if I == cW {
		goto E
	}
	cX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cX {
		goto E
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cY
	if cY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	cZ = *(*int32)(unsafe.Add(a, uint32(S)+92))
	an = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ai
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c0
	if an == c0 {
		goto F
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c1 {
		goto F
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c2
	if c2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	if e == 0 {
		goto G
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c3 {
		goto G
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c4
	if c4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	if f == 0 {
		goto H
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c5 {
		goto H
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c6
	if c6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	c7 = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < c8 {
		p = c
		q = c7
		goto c
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8 + 1
	p = c
	q = c9
	goto c
a5:
	ev = m.G1
	ew = m.Env.Py_EnterRecursiveCall(m, ev+19531)
	a = m.M
	if ew != 0 {
		goto ai
	}
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, d, J, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cD != 0 {
		g = cD
		goto ad
	}
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex != 0 {
		goto ai
	}
	ey = m.G1
	ez = m.G12
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	m.Env.PyErr_SetString(m, eA, ey+56327)
	a = m.M
ai:
	g = 0
	goto ad
a6:
	eF = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	aL = eF
	goto a7
aX:
	dd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dd {
		p = c
		q = aj
		goto c
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = de
	if de != 0 {
		p = c
		q = aj
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	p = c
	q = aj
	goto c
}
func Fn11262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bg, d6, b, f, d7, d8, bh, d9, ea, eb, bi, ec, aF, ed, X, bj int32
	var bk, ee, ef, eg, bl, bm, r, eh, bn, ei, bo, ej, ek, s, aG, bp int32
	var bq, el, em, aH, aI, br, bs, bt, bu, Y, N, bv, bw, en, ai, bx int32
	var by, bz, bA, bB, bC, eo, bD, aJ, ep, bE, eq, er, l, bF, es, et int32
	var eu, ev, bG, bH, bI, bJ, O, bK, bL, ew, ex, o, bM, bN, ey, bO int32
	var bP, ez, eA, eB, eC, bQ, aj, bR, bS, bT, eD, eE, ak, eF, eG, Z int32
	var aK, bU, bV, eH, aL, A, eI, bW, aM, bX, aN, bY, eJ, B, h, i int32
	var P, bZ, eK, eL, eM, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, eN int32
	var g, eO, C, eP, n, eQ, eR, eS, aa, aO, aP, ca, cb, aQ, aR, cc int32
	var aS, eT, aT, cd, eU, ce, aU, cf, aV, aW, cg, ch, aX, ci, eV, j int32
	var al, eW, eX, cj, am, ck, cl, cm, eY, aY, cn, eZ, e0, co, an, cp int32
	var cq, cr, ao, cs, ct, cu, cv, cw, cx, cy, ap, cz, cA, cB, cC, aq int32
	var cD, cE, cF, e1, cG, k, e2, u, e3, cH, e4, e5, e6, ar, aZ, cI int32
	var cJ, cK, cL, cM, ab, cN, a0, a1, a2, e7, e8, a3, cO, e9, fa, a4 int32
	var fb, fc, a5, D, cP, cQ, as, cR, cS, fd, cT, cU, Q, cV, cW, fe int32
	var ff, cX, cY, cZ, R, c0, c1, fg, fh, a6, c2, c3, at, c4, fi, c5 int32
	var fj, fk, au, c6, c7, v, c8, fl, av, fm, c9, fn, da, fo, fp, w int32
	var db, dc, dd, fq, S, de, T, a7, df, fr, dg, fs, ft, fu, fv, fw int32
	var fx, dh, di, dj, dk, dl, dm, dn, p, do, fy, fz, x, fA, dp, fB int32
	var dq, fC, fD, q, dr, ds, fE, dt, a8, fF, du, fG, fH, y, dv, fI int32
	var fJ, a9, ba, dw, dx, dy, dz, E, ac, dA, dB, fK, fL, fM, F, dC int32
	var ad, dD, dE, dF, dG, dH, dI, fN, fO, aw, dJ, dK, dL, dM, fP, dN int32
	var dO, dP, ax, ay, az, aA, aB, ae, dQ, dR, bb, aC, bc, bd, be, dS int32
	var dT, G, H, I, J, dU, dV, af, ag, ah, U, V, W, dW, dX, K int32
	var L, dY, dZ, d0, aD, aE, d1, d2, c, d, e, fQ, d3, t, z, bf int32
	var fR, d4, d5 int32
	var fS float64
	bg = 0
	d6 = m.G0
	b = d6 - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bg
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch d7 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
		d4 = b
		d5 = bg
	}
ah:
	m.G0 = d4 + 32
	return d5
x:
	fR = *(*int32)(unsafe.Add(a, uint32(bf)+28))
	d4 = bf
	d5 = fR
	goto ah
c:
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = -1
	Fn11061(m, t)
	a = m.M
	bf = z
	goto x
a:
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fQ == 0 {
		t = c
		z = d
		goto c
	}
	d3 = m.G1
	Fn11234(m)
	a = m.M
	Fn11032(m, d3+55723, e, d3+933)
	a = m.M
	t = c
	z = d
	goto c
g:
	eh = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[131])))
	ei = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bo == 0 {
		goto ai
	}
	ej = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, r, bn)
	a = m.M
	s = ej
aj:
	if s != 0 {
		goto ak
	}
	aG = 0
	bb = aG
	aC = r
	bc = 543
	bd = aG
	be = aG
al:
	dS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dS {
		goto y
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dT
	if dT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
y:
	if bb == 0 {
		af = bc
		ag = bd
		ah = be
		goto h
	}
	G = bb
	H = bc
	I = bd
	J = be
f:
	dU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dU {
		af = H
		ag = I
		ah = J
		goto h
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dV
	if dV != 0 {
		af = H
		ag = I
		ah = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	af = H
	ag = I
	ah = J
h:
	if ag == 0 {
		K = af
		L = ah
		goto i
	}
	U = af
	V = ag
	W = ah
j:
	dW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dW {
		K = U
		L = W
		goto i
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dX
	if dX != 0 {
		K = U
		L = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	K = U
	L = W
i:
	if L == 0 {
		c = l0
		d = b
		e = K
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dY {
		c = l0
		d = b
		e = K
		goto a
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dZ
	if dZ != 0 {
		c = l0
		d = b
		e = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	c = l0
	d = b
	e = K
	goto a
ag:
	if l2 != 0 {
		goto am
	}
	c = l0
	d = b
	e = 563
	goto a
af:
	d8 = m.G5
	if l2 == d8 {
		goto an
	}
	bh = 533
	if l2 == 0 {
		c = l0
		d = b
		e = bh
		goto a
	}
	d9 = m.G1
	ea = m.G10
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	m.Env.PyErr_SetString(m, eb, d9+79133)
	a = m.M
	c = l0
	d = b
	e = bh
	goto a
an:
	bi = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[132])))
	aF = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[133])))
	ed = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aF, ed)
	a = m.M
	if X == 0 {
		goto ao
	}
	bj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bj {
		r = X
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bj + 1
	r = X
	goto g
ao:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto z
	}
	ee = m.G11
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bk, ef)
	a = m.M
	if eg != 0 {
		goto ap
	}
	c = l0
	d = b
	e = 543
	goto a
z:
	bl = Fn11053(m, aF)
	a = m.M
	if bl != 0 {
		r = bl
		goto g
	}
	c = l0
	d = b
	e = 543
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
am:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bm {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bm + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	t = l0
	z = b
	goto c
ai:
	ek = m.Env.PyObject_GetAttr(m, r, bn)
	a = m.M
	s = ek
	goto aj
A:
	d1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d1 {
		c = l0
		d = b
		e = aE
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d2
	if d2 != 0 {
		c = l0
		d = b
		e = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	c = l0
	d = b
	e = aE
	goto a
B:
	aD = d0
	aE = 544
	goto A
ak:
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		goto C
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bq
	if bq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	el = *(*int32)(unsafe.Add(a, uint32(s)+4))
	em = m.G43
	if el == em {
		goto ar
	}
	Y = s
	N = 0
	bv = b + 4
	bw = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	en = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = en
	ai = Fn11037(m, Y, bv, bw)
	a = m.M
	if N == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	bz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	if ai != 0 {
		goto at
	}
	c = l0
	d = b
	e = 543
	goto a
ar:
	aH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < br {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = br + 1
au:
	bs = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bs {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bs + 1
av:
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto E
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	Y = aH
	N = aI
	bv = b
	bw = 2
	goto as
at:
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bB {
		goto F
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC
	if bC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
F:
	eo = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[134])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ep = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bE == 0 {
		goto aw
	}
	eq = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, aJ, bD)
	a = m.M
	l = eq
ax:
	bF = 544
	if l == 0 {
		c = l0
		d = b
		e = bF
		goto a
	}
	es = m.G31
	if l == es {
		goto G
	}
	et = m.G30
	if l == et {
		goto G
	}
	eu = m.G5
	if l != eu {
		goto ay
	}
G:
	ev = m.G31
	bH = base.B2i32(l == ev)
az:
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto H
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if bH == 0 {
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bK {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bK + 1
aA:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	o = m.Env.PyObject_VectorcallMethod(m, ex, b, int32(-2147483647), bL)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		goto J
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	if o == 0 {
		c = l0
		d = b
		e = bF
		goto a
	}
	ey = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[136])))
	if o != bO {
		goto aB
	}
	aj = 0
l:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	if aj == 0 {
		goto I
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eE
	ak = 545
	eF = m.G25
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	Z = Fn11037(m, eG, b+4, -2147483647)
	a = m.M
	if Z == bT {
		c = l0
		d = b
		e = ak
		goto a
	}
	aK = 0
	Fn11082(m, Z, aK, aK, aK)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		c = l0
		d = b
		e = ak
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV
	if bV != 0 {
		c = l0
		d = b
		e = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	c = l0
	d = b
	e = ak
	goto a
aw:
	er = m.Env.PyObject_GetAttr(m, aJ, bD)
	a = m.M
	l = er
	goto ax
ay:
	bG = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bG < 0 {
		d0 = l
		goto B
	}
	bH = bG
	goto az
I:
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aL = eH
aC:
	A = *(*int32)(unsafe.Add(a, uint32(aL)))
	if A == 0 {
		goto aD
	}
	eI = m.G5
	if A != eI {
		goto aE
	}
aD:
	bW = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if bW != 0 {
		aL = bW
		goto aC
	}
	aM = 0
	B = aM
	h = aM
	i = aM
aF:
	P = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bZ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ + 1
aG:
	eK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eK
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	b0 = m.Env.PyObject_VectorcallMethod(m, eM, b, int32(-2147483646), int32(0))
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto L
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
L:
	if b0 == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = b0
	if h == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if i == 0 {
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 != 0 {
		goto d
	}
aI:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	cF = 551
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cG = m.Env.PyObject_Size(m, e1)
	a = m.M
	if cG == -1 {
		c = l0
		d = b
		e = cF
		goto a
	}
	k = m.Env.PyLong_FromSsize_t(m, cG)
	a = m.M
	if k == 0 {
		c = l0
		d = b
		e = cF
		goto a
	}
	e2 = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if k != e2 {
		goto aJ
	}
	e3 = m.G5
	if u != e3 {
		goto M
	}
	D = 1
e:
	cP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cP {
		goto N
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cQ
	if cQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	if D == 0 {
		goto aK
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < cS {
		goto aL
	}
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(fd))) = cS + 1
aL:
	if as == 0 {
		t = l0
		z = b
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cT {
		t = l0
		z = b
		goto c
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cU
	if cU != 0 {
		t = l0
		z = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	t = l0
	z = b
	goto c
aB:
	bP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ez = m.G36
	if bP == ez {
		eA = *(*int32)(unsafe.Add(a, uint32(o)+8))
		aj = (eA ^ -1) & 1
		goto l
	}
	eB = m.G35
	if bP == eB {
		fS = *(*float64)(unsafe.Add(a, uint32(o)+8))
		aj = base.F64_ne(fS, float64(0))
		goto l
	}
	eC = m.Env.PyObject_RichCompare(m, o, bO, int32(3))
	a = m.M
	bQ = Fn11229(m, eC)
	a = m.M
	if bQ < 0 {
		d0 = o
		goto B
	}
	aj = bQ
	goto l
aE:
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bX {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bX + 1
aM:
	aN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bY {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bY + 1
aN:
	eJ = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	B = A
	h = aN
	i = eJ
	goto aF
aH:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b9 != 0 {
		goto aO
	}
	g = 0
aP:
	eO = m.G80
	C = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = m.G79
	if g == C {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(eP)))
	if g == n {
		goto o
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+84))
	if -1 < eR {
		goto O
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if eS&64 == 0 {
		goto O
	}
	if C == 0 {
		goto aQ
	}
	aa = 1
	if g == C {
		j = aa
		goto b
	}
	if g == n {
		j = aa
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if aO != 0 {
		goto aR
	}
	aP = g
aS:
	if aP == 0 {
		goto aT
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if ca != C {
		aP = ca
		goto aS
	}
	j = aa
b:
	al = j
p:
	cj = al
aU:
	if cj == 0 {
		goto aV
	}
o:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = ck
	if am == ck {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
q:
	eY = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[136])))
	cn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cn {
		co = aY
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cn + 1
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[136])))
	co = e0
aW:
	an = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = co
	if an == 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cp {
		goto r
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cq
	if cq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
r:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = B
	if ao == 0 {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cs {
		goto s
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ct
	if ct != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
s:
	if h == 0 {
		goto t
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cu {
		goto t
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	if cv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if i == 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx == 0 {
		goto aI
	}
	goto d
aO:
	eN = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	g = eN
	goto aP
aV:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = B
	if ap == 0 {
		goto u
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cz {
		goto u
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cA
	if cA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	if h == 0 {
		goto v
	}
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		goto v
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cC
	if cC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aq = 547
	if i == 0 {
		c = l0
		d = b
		e = aq
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		c = l0
		d = b
		e = aq
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		c = l0
		d = b
		e = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = l0
	d = b
	e = aq
	goto a
O:
	eW = m.Env.PyErr_GivenExceptionMatches(m, g, C)
	a = m.M
	if eW != 0 {
		goto o
	}
	eX = m.Env.PyErr_GivenExceptionMatches(m, g, n)
	a = m.M
	cj = eX
	goto aU
aQ:
	ce = 1
	if g == n {
		j = ce
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if aU == 0 {
		goto aX
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if 1 <= cf {
		goto aY
	}
	al = 0
	goto p
aT:
	eT = m.G14
	if C == eT {
		j = aa
		goto b
	}
	aT = g
aZ:
	if aT == 0 {
		goto a0
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aT)+128))
	if cd != n {
		aT = cd
		goto aZ
	}
	j = aa
	goto b
aR:
	cb = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if !(1 <= cb) {
		al = 0
		goto p
	}
	aQ = aO + 16
	aR = cb + -1
a1:
	cc = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = base.B2i32(cc == C) | base.B2i32(cc == n)
	if aS != 0 {
		j = aS
		goto b
	}
	if aR != 0 {
		aQ = aQ + 4
		aR = aR + -1
		goto a1
	}
	j = aS
	goto b
a0:
	eU = m.G14
	al = base.B2i32(n == eU)
	goto p
aX:
	aX = g
a2:
	if aX == 0 {
		goto a3
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aX)+128))
	if ci != n {
		aX = ci
		goto a2
	}
	j = ce
	goto b
aY:
	aV = aU + 16
	aW = cf + -1
a4:
	cg = *(*int32)(unsafe.Add(a, uint32(aV)))
	ch = base.B2i32(cg == n)
	if cg == n {
		j = ch
		goto b
	}
	if aW != 0 {
		aV = aV + 4
		aW = aW + -1
		goto a4
	}
	j = ch
	goto b
a3:
	eV = m.G14
	j = base.B2i32(n == eV)
	goto b
w:
	D = base.B2i32(a5 == 0)
	goto e
a5:
	fb = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a5 = fb - fc
	goto w
P:
	if 0 <= a4 {
		D = a4
		goto e
	}
	aD = k
	aE = 551
	goto A
M:
	e9 = m.Env.PyObject_RichCompare(m, u, k, int32(2))
	a = m.M
	fa = Fn11229(m, e9)
	a = m.M
	a4 = fa
	goto P
aJ:
	if u == k {
		D = 1
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e4 = m.G35
	if cH == e4 {
		e5 = Fn11223(m, u, k)
		a = m.M
		a4 = e5
		goto P
	}
	e6 = m.G36
	if cH != e6 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ar != aZ {
		goto a6
	}
	ab = int32(uint32(ar) >> 3)
a7:
	if ab == 0 {
		D = 1
		goto e
	}
	if ab == 1 {
		goto a5
	}
	cN = ab<<2 + 8
	a0 = ab
	a1 = u + cN
	a2 = k + cN
a8:
	e7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	e8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = e7 - e8
	if uint32(a0) < 2 {
		a5 = a3
		goto w
	}
	cO = -4
	if a3 == 0 {
		a0 = a0 + -1
		a1 = a1 + cO
		a2 = a2 + cO
		goto a8
	}
	a5 = a3
	goto w
a6:
	cI = 3
	cJ = ar & cI
	if cJ != aZ&cI {
		D = 0
		goto e
	}
	cK = 0
	cL = 3
	cM = int32(uint32(ar) >> (uint(cL) % 32))
	if base.B2i32(cM-int32(uint32(aZ)>>(uint(cL)%32)) != cK)&base.B2i32(cJ != 1) != 0 {
		D = cK
		goto e
	}
	ab = cM
	goto a7
aK:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cV {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cV + 1
a9:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	cX = m.Env.PyObject_VectorcallMethod(m, ff, b, int32(-2147483647), cW)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cY {
		goto Q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cZ
	if cZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	if cX == 0 {
		c = l0
		d = b
		e = 555
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cX
	R = *(*int32)(unsafe.Add(a, uint32(f)+32))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = c0 + 1
ba:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c1
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	a6 = m.Env.PyObject_VectorcallMethod(m, fh, b, int32(-2147483647), c1)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c2 {
		goto R
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c3
	if c3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	if a6 == 0 {
		c = l0
		d = b
		e = 556
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a6
	at = *(*int32)(unsafe.Add(a, uint32(f)+28))
	c4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c4 {
		c5 = a6
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c4 + 1
	fi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c5 = fi
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[141])))
	au = m.Env.PyObject_VectorcallMethod(m, fk, b, int32(-2147483646), int32(0))
	a = m.M
	Fn11010(m, at)
	a = m.M
	if au == 0 {
		c = l0
		d = b
		e = 557
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c6 {
		goto S
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c7
	if c7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	v = *(*int32)(unsafe.Add(a, uint32(f)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c8 {
		av = v
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = c8 + 1
	fl = *(*int32)(unsafe.Add(a, uint32(f)+28))
	av = fl
bc:
	fm = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[142])))
	fn = *(*int32)(unsafe.Add(a, uint32(av)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if da == 0 {
		goto bd
	}
	fo = m.T0[da].(func(*base.Module, int32, int32) int32)(m, av, c9)
	a = m.M
	w = fo
be:
	if w != 0 {
		goto bf
	}
	db = 0
	G = v
	H = 559
	I = db
	J = db
	goto f
bd:
	fp = m.Env.PyObject_GetAttr(m, av, c9)
	a = m.M
	w = fp
	goto be
bf:
	dc = 560
	dd = 0
	fq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = m.Env.PyMemoryView_FromObject(m, fq)
	a = m.M
	if S != 0 {
		goto bg
	}
	de = 0
	ax = v
	ay = de
	az = dc
	aA = dd
	aB = de
	ae = w
T:
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dQ {
		goto U
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dR
	if dR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	if ay == 0 {
		G = ax
		H = az
		I = aA
		J = aB
		goto f
	}
	bb = ax
	aC = ay
	bc = az
	bd = aA
	be = aB
	goto al
bg:
	T = m.Env.PyList_New(m, int32(1))
	a = m.M
	if T == 0 {
		ax = v
		ay = S
		az = dc
		aA = dd
		aB = 0
		ae = w
		goto T
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	df = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < df {
		dg = a7
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = df + 1
	fr = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dg = fr
bh:
	fs = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(fs))) = dg
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	ft = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ft
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	dh = m.Env.PyObject_VectorcallMethod(m, fx, b, int32(-2147483641), int32(0))
	a = m.M
	Fn11010(m, v)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < di {
		goto V
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dj
	if dj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	dk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dk {
		goto W
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dl
	if dl != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	dm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dm {
		goto X
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dn
	if dn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
X:
	if dh == 0 {
		c = l0
		d = b
		e = 559
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dh
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	do = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < do {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = do + 1
bi:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[144])))
	x = Fn11036(m, fz)
	a = m.M
	if x == 0 {
		U = 562
		V = p
		W = 0
		goto j
	}
	fA = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[145])))
	fB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if dq == 0 {
		goto bj
	}
	fC = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, x, dp)
	a = m.M
	q = fC
bk:
	if q != 0 {
		goto bl
	}
	G = x
	H = 562
	I = p
	J = 0
	goto f
bj:
	fD = m.Env.PyObject_GetAttr(m, x, dp)
	a = m.M
	q = fD
	goto bk
bl:
	dr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dr {
		goto Y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ds
	if ds != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	fE = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[146])))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fF = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	du = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if du == 0 {
		goto bm
	}
	fG = m.T0[du].(func(*base.Module, int32, int32) int32)(m, a8, dt)
	a = m.M
	y = fG
bn:
	dv = 562
	if y == 0 {
		U = dv
		V = p
		W = q
		goto j
	}
	fI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fJ = m.G43
	if fI == fJ {
		goto bo
	}
	E = q
	ac = 0
	dA = b | 4
	dB = -2147483646
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	fK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fL
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fK
	fM = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[147])))
	if F == 0 {
		goto bq
	}
	dC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dC + 1
br:
	ad = m.Env.PyObject_Vectorcall(m, E, dA, dB, F)
	a = m.M
	Fn11010(m, ac)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dD {
		goto Z
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dE
	if dE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	dF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dF {
		goto aa
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dG
	if dG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	dH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dH {
		goto ab
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dI
	if dI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	if ad != 0 {
		goto bs
	}
	U = dv
	V = p
	W = 0
	goto j
bm:
	fH = m.Env.PyObject_GetAttr(m, a8, dt)
	a = m.M
	y = fH
	goto bn
bo:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dw {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dw + 1
bt:
	dx = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dx {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dx + 1
bu:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		goto ac
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dz
	if dz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	E = a9
	ac = ba
	dA = b
	dB = 3
	goto bp
bq:
	dO = 0
	dP = 562
	if ac == dO {
		G = y
		H = dP
		I = p
		J = E
		goto f
	}
	ax = y
	ay = dO
	az = dP
	aA = p
	aB = E
	ae = ac
	goto T
bs:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	aw = m.Env.PyObject_VectorcallMethod(m, fO, b, int32(-2147483646), int32(0))
	a = m.M
	Fn11010(m, p)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dJ {
		goto ad
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dK
	if dK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ad:
	if aw == 0 {
		c = l0
		d = b
		e = 561
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dL {
		goto ae
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dM
	if dM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ae:
	fP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dN = Fn11233(m, l0, fP, b+28)
	a = m.M
	if dN == 1 {
		goto bv
	}
	if dN == 0 {
		t = l0
		z = b
		goto c
	}
	c = l0
	d = b
	e = 563
	goto a
bv:
	Fn11071(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bf = b
	goto x
}
func Fn11308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, dL, b, dM, az, aA, a8, dN, dO, x, ad, dP, dQ, dR, ae, a9 int32
	var c, r, dS, ba, dT, bb, dU, af, dV, dW, dX, bc, bd, dY, h, aB int32
	var be, bf, aC, dZ, d0, o, bg, aD, bh, bi, bj, bk, d1, d2, d3, d4 int32
	var aE, bl, bm, bn, bo, bp, bq, br, d5, aF, d6, K, bs, bt, d7, d8 int32
	var d9, bu, s, ea, bv, eb, bw, ec, ed, p, bx, by, bz, ee, ef, ag int32
	var ah, bA, bB, bC, bD, D, L, bE, bF, eg, eh, N, bG, bH, bI, bJ int32
	var bK, aG, bL, bM, y, ei, aH, z, ej, bN, aI, bO, aJ, bP, ek, A int32
	var e, f, el, bQ, em, bR, en, eo, k, bS, bT, ep, eq, u, bU, aK int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, er, es, et, eu, O int32
	var b6, ev, d, ew, B, ex, l, ey, ez, eA, P, aL, aM, b7, b8, aN int32
	var aO, b9, aP, eB, aQ, ca, eC, cb, aR, cc, aS, aT, cd, ce, aU, cf int32
	var eD, i, ai, eE, eF, cg, ch, ci, E, aj, ak, eG, eH, al, cj, ck int32
	var cl, cm, am, an, ao, ap, cn, co, cp, eI, aq, C, v, eJ, cq, eK int32
	var eL, eM, eN, eO, aV, cr, aW, cs, eP, ct, aX, cu, eQ, eR, aY, cv int32
	var j, cw, cx, cy, eS, eT, ar, cz, cA, cB, cC, eU, cD, eV, aZ, cE int32
	var cF, cG, cH, a0, cI, cJ, cK, cL, cM, as, cN, cO, cP, cQ, eW, cR int32
	var eX, cS, cT, at, cU, cV, eY, eZ, e0, e1, e2, e3, a1, Q, R, S int32
	var T, a2, w, cW, au, cX, cY, cZ, c0, U, c1, c2, F, G, c3, c4 int32
	var c5, e4, c6, e5, c7, e6, e7, g, a3, a4, c8, e8, c9, e9, da, fa int32
	var fb, H, fc, fd, V, db, dc, dd, de, df, dg, a5, dh, di, dj, a6 int32
	var fe, ff, W, dk, dl, dm, dn, do, dp, dq, dr, ds, X, Y, dt, t int32
	var I, J, av, du, dv, dw, dx, aw, dy, dz, ax, dA, dB, dC, Z, aa int32
	var dD, dE, dF, dG, dH, q, n, ay, dI, dJ, dK, ab, ac int32
	var fg int64
	_, _, _ = dR, dX, eH
	a7 = 0
	dL = m.G0
	b = dL - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	dM = m.G1
	fg = *(*int64)(unsafe.Add(a, uint32(dM)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fg
	if l3 == a7 {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto b
	}
	if az == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 65734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 125401
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, af+124823, b)
	a = m.M
b:
	dK = m.G1
	Fn11032(m, dK+65685, 1039, dK+933)
	a = m.M
	ab = 0
	ac = b
g:
	m.G0 = ac + 112
	return ab
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	aB = 1040
	if h != 0 {
		goto aj
	}
	be = 0
	t = be
	I = be
	J = aB
e:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av == 0 {
		goto l
	}
	du = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < du {
		goto l
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dv
	if dv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
l:
	if t == 0 {
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dw {
		goto m
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dx
	if dx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw == 0 {
		goto n
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dy {
		goto n
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dz
	if dz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ax == 0 {
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dA {
		goto o
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dB
	if dB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
o:
	dC = m.G1
	Fn11032(m, dC+65685, J, dC+933)
	a = m.M
	Z = 0
	aa = I
ak:
	if aa == 0 {
		q = Z
		n = b
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dD {
		q = Z
		n = b
		goto c
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dE
	if dE != 0 {
		q = Z
		n = b
		goto c
	}
	dF = Z
	dG = aa
	dH = b
al:
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	q = dF
	n = dH
c:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if ay == 0 {
		ab = q
		ac = n
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dI {
		ab = q
		ac = n
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dJ
	if dJ != 0 {
		ab = q
		ac = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	ab = q
	ac = n
	goto g
am:
	dY = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	h = dY
	goto H
an:
	if x == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
p:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	dS = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[150])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bb == r {
		goto am
	}
	dU = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	h = dU
	goto H
F:
	if l2 != 1 {
		goto ai
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a9 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a9 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	c = ae
	goto p
G:
	dN = m.G1
	dO = Fn11199(m, l3, l1+l2<<2, b+64, b+60, l2, az, dN+65734)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dO < 0 {
		goto an
	}
	if l2 != 0 {
		c = x
		goto p
	}
	if x != 0 {
		c = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 65734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 125401
	dP = m.G10
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, ad+124823, b+32)
	a = m.M
	goto b
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a8 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a8 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	goto G
aj:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 1
aq:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	o = m.Env.PyObject_VectorcallMethod(m, d0, b+64, int32(-2147483647), aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bg {
		goto q
	}
	aD = bg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		bi = aD
		goto ar
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh
ar:
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	if o == bk {
		F = aC
		G = aB
		goto d
	}
	d1 = m.G31
	if o == d1 {
		goto I
	}
	d2 = m.G30
	if o == d2 {
		goto I
	}
	d3 = m.G5
	if o != d3 {
		goto as
	}
I:
	d4 = m.G31
	bm = base.B2i32(o == d4)
at:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	if bm == bp {
		goto au
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	br = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[132])))
	aF = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[152])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aF, d6)
	a = m.M
	if K == bq {
		goto av
	}
	bs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bs {
		s = K
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bs + 1
	s = K
K:
	ea = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[153])))
	eb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if bw == 0 {
		goto aw
	}
	ec = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, s, bv)
	a = m.M
	p = ec
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	bx = 1041
	if p == 0 {
		F = s
		G = bx
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	ee = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ef = m.G43
	if ee == ef {
		goto ay
	}
	D = 0
	L = p
	bE = b + 68
	bF = -2147483646
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eh
	N = Fn11037(m, L, bE, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	if D == 0 {
		goto r
	}
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto r
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bH
	if bH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	if N == aG {
		t = bI
		I = aG
		J = bx
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
au:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aH = ei
aA:
	z = *(*int32)(unsafe.Add(a, uint32(aH)))
	if z == 0 {
		goto aB
	}
	ej = m.G5
	if z != ej {
		goto aC
	}
aB:
	bN = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if bN != 0 {
		aH = bN
		goto aA
	}
	aI = 0
	A = aI
	e = aI
	f = aI
aD:
	el = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[155])))
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bR == 0 {
		goto aE
	}
	en = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	k = en
aF:
	if k == 0 {
		goto O
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bS + 1
aG:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	u = m.Env.PyObject_VectorcallMethod(m, eq, b+64, int32(-2147483647), bT)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if bU < 1073741824 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
s:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	if u == bY {
		goto O
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	if f == bZ {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto t
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if A == 0 {
		goto u
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b2 {
		goto u
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b3
	if b3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto v
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	er = m.G31
	if u == er {
		goto P
	}
	es = m.G30
	if u == es {
		goto P
	}
	et = m.G5
	if u != et {
		goto aI
	}
P:
	eu = m.G31
	c5 = base.B2i32(u == eu)
aJ:
	if c5 == 0 {
		goto aK
	}
	e4 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[150])))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if c7 == 0 {
		goto aL
	}
	e6 = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, c, c6)
	a = m.M
	g = e6
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	a3 = 0
	a4 = 1056
	if g == a3 {
		X = a3
		Y = a4
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c8 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c8 + 1
aN:
	e8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[157])))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if da == 0 {
		goto aO
	}
	fa = m.T0[da].(func(*base.Module, int32, int32) int32)(m, c, c9)
	a = m.M
	H = fa
aP:
	if H == 0 {
		X = a3
		Y = a4
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	V = m.Env.PyObject_VectorcallMethod(m, fd, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < db {
		goto Q
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dc
	if dc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dd {
		goto R
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = de
	if de != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	df = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < df {
		goto S
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dg
	if dg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	if V == a5 {
		X = a5
		Y = a4
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dh {
		goto h
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = di
	if di == 0 {
		do = V
		goto T
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dp = m.G5
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < dq {
		ds = dp
		goto aQ
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = dq + 1
	ds = dr
aQ:
	Z = ds
	aa = u
	goto ak
U:
	dt = 0
	t = dt
	I = dt
	J = 1041
	goto e
f:
	t = X
	I = u
	J = Y
	goto e
aI:
	c3 = 0
	c4 = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if c3 <= c4 {
		c5 = c4
		goto aJ
	}
	X = c3
	Y = 1052
	goto f
d:
	t = F
	I = 0
	J = G
	goto e
as:
	aE = 0
	bl = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bl < aE {
		t = aE
		I = aE
		J = aB
		goto e
	}
	bm = bl
	goto at
av:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aR
	}
	d7 = m.G11
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bt, d8)
	a = m.M
	if d9 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bu = Fn11053(m, aF)
	a = m.M
	if bu == 0 {
		goto U
	}
	s = bu
	goto K
aw:
	ed = m.Env.PyObject_GetAttr(m, s, bv)
	a = m.M
	p = ed
	goto ax
ay:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bA {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bA + 1
aS:
	bB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bB {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto V
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	D = ag
	L = ah
	bE = b + 64
	bF = 3
	goto az
aC:
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bO {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bO + 1
aU:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bP {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bP + 1
aV:
	ek = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	e = ek
	f = aJ
	goto aD
aE:
	eo = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	k = eo
	goto aF
O:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if b6 == O {
		d = O
		goto aW
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	d = ev
aW:
	ew = m.G75
	B = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = m.G76
	if d == B {
		goto w
	}
	l = *(*int32)(unsafe.Add(a, uint32(ex)))
	if d == l {
		goto w
	}
	ey = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+84))
	if -1 < ez {
		goto W
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if eA&64 == 0 {
		goto W
	}
	if B == 0 {
		goto aX
	}
	P = 1
	if d == B {
		i = P
		goto a
	}
	if d == l {
		i = P
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aL != 0 {
		goto aY
	}
	aM = d
aZ:
	if aM == 0 {
		goto a0
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if b7 != B {
		aM = b7
		goto aZ
	}
	i = P
a:
	ai = i
x:
	cg = ai
a1:
	if cg == 0 {
		goto a2
	}
w:
	ch = m.G1
	Fn11032(m, ch+65685, 1044, ch+933)
	a = m.M
	Fn11033(m, y, b+108, b+104, b+100)
	a = m.M
	ci = m.Env.PyThreadState_Get(m)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak == 0 {
		goto X
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if eG == E {
		goto X
	}
	eH = m.Env.PyException_SetTraceback(m, ak, E)
	a = m.M
X:
	al = *(*int32)(unsafe.Add(a, uint32(ci)+88))
	*(*int32)(unsafe.Add(a, uint32(ci)+88)) = ak
	if al == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
y:
	if aj == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	am = 1046
	an = b + 100
	ao = b + 104
	ap = b + 108
	if E == 0 {
		Q = an
		R = am
		S = ao
		T = ap
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cn {
		Q = an
		R = am
		S = ao
		T = ap
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = co
	if co != 0 {
		Q = an
		R = am
		S = ao
		T = ap
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	Q = an
	R = am
	S = ao
	T = ap
i:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = a2
	*(*int32)(unsafe.Add(a, uint32(T))) = a2
	*(*int32)(unsafe.Add(a, uint32(Q))) = a2
	w = R
j:
	cW = *(*int32)(unsafe.Add(a, uint32(y)+92))
	au = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = A
	if au == 0 {
		goto A
	}
	cX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cX {
		goto A
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cY
	if cY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c0
	if c0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	U = 0
	if e == U {
		F = U
		G = w
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c1 {
		F = U
		G = w
		goto d
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c2
	if c2 != 0 {
		F = U
		G = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = U
	G = w
	goto d
aH:
	aK = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bW = aK
a4:
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto s
a3:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto s
	}
	bW = bV
	goto a4
a2:
	cp = *(*int32)(unsafe.Add(a, uint32(y)+88))
	eI = m.G70
	aq = 1044
	if cp == 0 {
		w = aq
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	v = *(*int32)(unsafe.Add(a, uint32(eI)))
	if C == v {
		goto C
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eJ)+84))
	if cq&67108864 == 0 {
		goto a5
	}
	eK = Fn11051(m, C, v)
	a = m.M
	aY = eK
Y:
	if aY == 0 {
		w = aq
		goto j
	}
C:
	cv = m.G1
	Fn11032(m, cv+65685, 1044, cv+933)
	a = m.M
	Fn11033(m, y, b+100, b+104, b+108)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cw {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cw + 1
a6:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	cy = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ar = m.Env.PyObject_VectorcallMethod(m, eT, b+64, int32(-2147483645), int32(0))
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto Z
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	if ar == 0 {
		goto a8
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cB {
		goto aa
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cC
	if cC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aa:
	eU = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < cD {
		goto a9
	}
	eV = m.G5
	*(*int32)(unsafe.Add(a, uint32(eV))) = cD + 1
a9:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cE {
		goto ab
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cF
	if cF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ab:
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cG {
		goto ac
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	if cH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cI {
		goto ad
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cJ
	if cJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ad:
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cK {
		goto ae
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cL
	if cL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	cM = *(*int32)(unsafe.Add(a, uint32(y)+92))
	as = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = A
	if as == 0 {
		goto D
	}
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cN {
		goto D
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cO
	if cO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
D:
	if f == 0 {
		goto E
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cP {
		goto E
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ
	if cQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	eW = m.G5
	if e == 0 {
		q = eW
		n = b
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	eX = m.G5
	if 1073741823 < cR {
		q = eX
		n = b
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cS
	cT = m.G5
	if cS == 0 {
		dF = cT
		dG = e
		dH = b
		goto al
	}
	q = cT
	n = b
	goto c
W:
	eE = m.Env.PyErr_GivenExceptionMatches(m, d, B)
	a = m.M
	if eE != 0 {
		goto w
	}
	eF = m.Env.PyErr_GivenExceptionMatches(m, d, l)
	a = m.M
	cg = eF
	goto a1
aX:
	cb = 1
	if d == l {
		i = cb
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aR == 0 {
		goto ba
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if 1 <= cc {
		goto bb
	}
	ai = 0
	goto x
a0:
	eB = m.G14
	if B == eB {
		i = P
		goto a
	}
	aQ = d
bc:
	if aQ == 0 {
		goto bd
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aQ)+128))
	if ca != l {
		aQ = ca
		goto bc
	}
	i = P
	goto a
aY:
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if !(1 <= b8) {
		ai = 0
		goto x
	}
	aN = aL + 16
	aO = b8 + -1
be:
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = base.B2i32(b9 == B) | base.B2i32(b9 == l)
	if aP != 0 {
		i = aP
		goto a
	}
	if aO != 0 {
		aN = aN + 4
		aO = aO + -1
		goto be
	}
	i = aP
	goto a
bd:
	eC = m.G14
	ai = base.B2i32(l == eC)
	goto x
ba:
	aU = d
bf:
	if aU == 0 {
		goto bg
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aU)+128))
	if cf != l {
		aU = cf
		goto bf
	}
	i = cb
	goto a
bb:
	aS = aR + 16
	aT = cc + -1
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(aS)))
	ce = base.B2i32(cd == l)
	if cd == l {
		i = ce
		goto a
	}
	if aT != 0 {
		aS = aS + 4
		aT = aT + -1
		goto bh
	}
	i = ce
	goto a
bg:
	eD = m.G14
	i = base.B2i32(l == eD)
	goto a
a5:
	eL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+84))
	if -1 < eM {
		goto k
	}
	if -1 < cq {
		goto k
	}
	eN = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if eN&1073741824 == 0 {
		goto k
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if eO&64 == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if aV == 0 {
		goto bi
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if cr < 1 {
		w = aq
		goto j
	}
	aW = aV + 16
	cs = cr
bj:
	eP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if eP == v {
		goto C
	}
	ct = cs + -1
	if ct == 0 {
		w = aq
		goto j
	}
	aW = aW + 4
	cs = ct
	goto bj
k:
	eR = m.Env.PyErr_GivenExceptionMatches(m, C, v)
	a = m.M
	aY = eR
	goto Y
bi:
	aX = C
bk:
	if aX == 0 {
		goto bl
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aX)+128))
	if cu != v {
		aX = cu
		goto bk
	}
	goto C
bl:
	eQ = m.G14
	aY = base.B2i32(v == eQ)
	goto Y
a8:
	at = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn11228(m, at, b+84, b+80, b+76)
	a = m.M
	Fn11033(m, at, b+96, b+92, b+88)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cU {
		goto af
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	if cV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11034(m, at, eY, eZ, e0)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11078(m, at, e1, e2, e3)
	a = m.M
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	Q = b + 76
	R = 1048
	S = b + 80
	T = b + 84
	goto i
T:
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	goto h
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dj + 1
bm:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	W = m.Env.PyObject_VectorcallMethod(m, ff, b+64, int32(-2147483647), a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto ag
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if W != 0 {
		goto bn
	}
	X = a6
	Y = 1058
	goto f
aL:
	e7 = m.Env.PyObject_GetAttr(m, c, c6)
	a = m.M
	g = e7
	goto aM
aO:
	fb = m.Env.PyObject_GetAttr(m, c, c9)
	a = m.M
	H = fb
	goto aP
bn:
	dm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dm {
		goto h
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dn
	if dn != 0 {
		goto h
	}
	do = W
	goto T
}
func Fn11520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, dO, b, dP, at, au, a2, dQ, dR, x, V, dS, dT, dU, W, a3 int32
	var c, p, h, dV, av, y, dW, a4, aw, X, dX, dY, dZ, a5, a6, a7 int32
	var ax, a8, d0, z, i, k, d1, a9, d2, ba, d3, d4, j, Y, d5, d6 int32
	var d7, d8, bb, bc, bd, be, d9, bf, ea, bg, eb, ec, o, bh, bi, bj int32
	var ed, ee, I, bk, ay, bl, bm, bn, bo, bp, bq, az, ef, eg, J, br int32
	var bs, bt, bu, bv, aA, eh, ei, K, bw, bx, by, bz, bA, ej, ek, el int32
	var bB, L, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, u, v int32
	var aB, bO, A, bP, B, bQ, q, d, bR, em, aC, en, N, bS, bT, eo int32
	var ep, eq, bU, f, er, es, et, eu, bV, ev, bW, aD, bX, aE, aF, bY int32
	var bZ, aG, b0, ew, O, b1, aH, aI, b2, ex, b3, aJ, C, ey, ez, eA int32
	var Z, aK, b4, aL, b5, eB, b6, aM, b7, eC, b8, P, aN, eD, aa, b9 int32
	var ca, eE, eF, ab, cb, cc, cd, ce, cf, cg, ch, ci, cj, aO, eG, eH int32
	var ac, ck, cl, cm, cn, ad, co, cp, ae, cq, cr, af, cs, ct, w, cu int32
	var cv, D, cw, E, cx, r, e, cy, eI, aP, eJ, Q, cz, cA, eK, eL int32
	var eM, cB, s, eN, cC, eO, cD, eP, eQ, g, cE, cF, eR, eS, eT, eU int32
	var cG, eV, cH, aQ, cI, aR, aS, cJ, cK, aT, cL, eW, R, cM, aU, aV int32
	var cN, eX, cO, aW, F, eY, eZ, e0, ag, aX, cP, aY, cQ, e1, cR, aZ int32
	var cS, e2, cT, S, a0, e3, ah, cU, cV, e4, e5, ai, cW, cX, cY, cZ int32
	var c0, c1, T, c2, l, c3, c4, e6, e7, aj, c5, c6, c7, c8, c9, da int32
	var ak, db, dc, dd, de, al, df, dg, dh, am, di, dj, e8, e9, fa, fb int32
	var fc, fd, G, dk, dl, an, dm, dn, do, dp, dq, dr, n, t, ds, ao int32
	var dt, du, dv, dw, dx, dy, ap, dz, dA, aq, dB, dC, ar, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, H, as, dL, dM, dN, U int32
	var fe int64
	_, _, _, _ = dU, dZ, eF, e5
	a1 = 0
	dO = m.G0
	b = dO - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	dP = m.G1
	fe = *(*int64)(unsafe.Add(a, uint32(dP)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fe
	if l3 == a1 {
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at < 0 {
		goto d
	}
	if at == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 49251
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 125401
	dX = m.G10
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, X+124823, b)
	a = m.M
d:
	dN = m.G1
	Fn11358(m, dN+49222, 648, dN+2301)
	a = m.M
	U = 0
l:
	m.G0 = b + 112
	return U
R:
	d1 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[163])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if ba == 0 {
		goto az
	}
	d3 = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	j = d3
aA:
	Y = 650
	if j == 0 {
		u = Y
		goto e
	}
	d5 = m.G31
	if j == d5 {
		goto S
	}
	d6 = m.G30
	if j == d6 {
		goto S
	}
	d7 = m.G5
	if j != d7 {
		goto aB
	}
S:
	d8 = m.G31
	bc = base.B2i32(j == d8)
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto T
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	if bc != 0 {
		goto m
	}
	d9 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[164])))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bg == 0 {
		goto aD
	}
	eb = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, bf)
	a = m.M
	o = eb
aE:
	bh = 651
	if o == 0 {
		u = bh
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bi {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bi + 1
aF:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	I = m.Env.PyObject_VectorcallMethod(m, ee, b+64, int32(-2147483647), bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if bk < 1073741824 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
n:
	if I == 0 {
		u = bh
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
aH:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	J = m.Env.PyObject_VectorcallMethod(m, eg, b+64, int32(-2147483647), az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto U
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if J != 0 {
		goto aI
	}
	n = az
	t = 657
a:
	ds = *(*int32)(unsafe.Add(a, uint32(h)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = z
	if ao == 0 {
		goto o
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dt {
		goto o
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = du
	if du != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	if i == 0 {
		goto p
	}
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dv {
		goto p
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dw
	if dw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if k == 0 {
		goto q
	}
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		goto q
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	if dy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ap == 0 {
		goto r
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dz {
		goto r
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dA
	if dA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq == 0 {
		goto s
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dB {
		goto s
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dC
	if dC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ar == 0 {
		goto t
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dD {
		goto t
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dE
	if dE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	dF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dF {
		goto u
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dG
	if dG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	dH = m.G1
	Fn11358(m, dH+49222, t, dH+2301)
	a = m.M
	H = 0
V:
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as == 0 {
		U = H
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dL {
		U = H
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dM
	if dM != 0 {
		U = H
		goto l
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	U = H
	goto l
aJ:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a7 + 1
aK:
	ax = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a8 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a8 + 1
aL:
	d0 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	z = y
	i = ax
	k = d0
	goto R
aM:
	if x == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
v:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(h)+92))
	av = dV
aN:
	y = *(*int32)(unsafe.Add(a, uint32(av)))
	if y == 0 {
		goto aO
	}
	dW = m.G5
	if y != dW {
		goto aJ
	}
aO:
	a4 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if a4 != 0 {
		av = a4
		goto aN
	}
	aw = 0
	z = aw
	i = aw
	k = aw
	goto R
P:
	if l2 != 1 {
		goto ay
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a3 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	c = W
	goto v
Q:
	dQ = m.G1
	dR = Fn11429(m, l3, l1+l2<<2, b+64, b+60, l2, at, dQ+49251)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dR < 0 {
		goto aM
	}
	if l2 != 0 {
		c = x
		goto v
	}
	if x != 0 {
		c = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 49251
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 125401
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, V+124823, b+32)
	a = m.M
	goto d
ax:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a2 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a2 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	goto Q
az:
	d4 = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	j = d4
	goto aA
b:
	dI = m.G5
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < dJ {
		H = dI
		goto V
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = dJ + 1
	H = dK
	goto V
W:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(h)+88))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	if v != 0 {
		goto aR
	}
	bO = 0
	q = bO
	d = bO
w:
	bR = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[167])))
	aC = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[168])))
	en = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, em, aC, en)
	a = m.M
	if N == 0 {
		goto aS
	}
	bS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bS {
		f = N
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bS + 1
	f = N
X:
	if d == f {
		aa = 1
		goto x
	}
	er = *(*int32)(unsafe.Add(a, uint32(d)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+84))
	if -1 < es {
		goto y
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if et&64 == 0 {
		goto y
	}
	eu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eu)+84))
	if -1 < bV {
		goto Y
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if ev&64 == 0 {
		goto Y
	}
	bW = 1
	if d == f {
		O = bW
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aD == 0 {
		goto aT
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if 1 <= bX {
		goto aU
	}
	b1 = 0
aV:
	aa = b1
x:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto Z
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	if v == 0 {
		goto aa
	}
	eE = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if eE == q {
		goto aa
	}
	eF = m.Env.PyException_SetTraceback(m, v, q)
	a = m.M
aa:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = v
	if ab == 0 {
		goto z
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cb {
		goto z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cc
	if cc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
z:
	if d == 0 {
		goto A
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto A
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if q == 0 {
		goto B
	}
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		goto B
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	if cg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ch
	if aa == ch {
		goto aW
	}
	ci = m.G1
	Fn11358(m, ci+49222, u, ci+2301)
	a = m.M
	Fn11359(m, h, b+104, b+100, b+108)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
aX:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, eH, b+64, int32(-2147483647), aO)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto ab
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if ac != 0 {
		goto aY
	}
	n = aO
	t = 653
	goto a
aZ:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		u = Y
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		u = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	u = Y
	goto e
aB:
	bb = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bb < 0 {
		goto aZ
	}
	bc = bb
	goto aC
aD:
	ec = m.Env.PyObject_GetAttr(m, c, bf)
	a = m.M
	o = ec
	goto aE
aG:
	ay = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bm = ay
a1:
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto n
a0:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl
	goto a1
aI:
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		goto ac
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bu
	if bu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + 1
a2:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	K = m.Env.PyObject_VectorcallMethod(m, ei, b+64, int32(-2147483647), aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto ad
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if K == 0 {
		n = aA
		t = 658
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		goto ae
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
a3:
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ej
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bB = 0
	L = m.Env.PyObject_VectorcallMethod(m, el, b+64, int32(-2147483646), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto af
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if L == 0 {
		n = bB
		t = 659
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		goto ag
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	if i == 0 {
		goto C
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto C
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if z == 0 {
		goto D
	}
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		goto D
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	if bJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	if k == 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL != 0 {
		goto b
	}
	goto W
aR:
	A = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bP + 1
a4:
	B = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	if B == 0 {
		q = 0
		d = A
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bQ {
		q = B
		d = A
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ + 1
	q = B
	d = A
	goto w
ah:
	n = 0
	t = 652
	goto a
aS:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto a5
	}
	eo = m.G11
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, bT, ep)
	a = m.M
	if eq == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	bU = Fn11374(m, aC)
	a = m.M
	if bU == 0 {
		goto ah
	}
	f = bU
	goto X
y:
	eD = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	aa = eD
	goto x
Y:
	if bV&67108864 == 0 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= aH {
		goto a6
	}
	aN = 0
ai:
	aa = aN
	goto x
f:
	b1 = O
	goto aV
aT:
	aG = d
a7:
	if aG == 0 {
		goto a8
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if b0 != f {
		aG = b0
		goto a7
	}
	O = bW
	goto f
aU:
	aE = aD + 16
	aF = bX + -1
a9:
	bY = *(*int32)(unsafe.Add(a, uint32(aE)))
	bZ = base.B2i32(bY == f)
	if bY == f {
		O = bZ
		goto f
	}
	if aF != 0 {
		aE = aE + 4
		aF = aF + -1
		goto a9
	}
	O = bZ
	goto f
a8:
	ew = m.G14
	O = base.B2i32(f == ew)
	goto f
a6:
	aI = f + 16
	b2 = aH
ba:
	ex = *(*int32)(unsafe.Add(a, uint32(aI)))
	if d == ex {
		goto bb
	}
	b3 = b2 + -1
	if b3 != 0 {
		aI = aI + 4
		b2 = b3
		goto ba
	}
	aJ = 0
bc:
	C = *(*int32)(unsafe.Add(a, uint32(f+16+aJ<<2)))
	ey = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+84))
	if -1 < ez {
		goto g
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if eA&64 == 0 {
		goto g
	}
	Z = 1
	if d == C {
		P = Z
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aK == 0 {
		goto bd
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if b4 < 1 {
		goto g
	}
	aL = aK + 16
	b5 = b4
be:
	eB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if eB == C {
		P = Z
		goto h
	}
	b6 = b5 + -1
	if b6 == 0 {
		goto g
	}
	aL = aL + 4
	b5 = b6
	goto be
bb:
	aN = 1
	goto ai
h:
	aN = P
	goto ai
bf:
	P = 0
	goto h
g:
	b8 = aJ + 1
	if b8 != aH {
		aJ = b8
		goto bc
	}
	goto bf
bd:
	aM = d
bg:
	if aM == 0 {
		goto bh
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if b7 != C {
		aM = b7
		goto bg
	}
	P = Z
	goto h
bh:
	eC = m.G14
	if C == eC {
		P = Z
		goto h
	}
	goto g
c:
	dl = *(*int32)(unsafe.Add(a, uint32(h)+92))
	an = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = z
	if an == 0 {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dm {
		goto E
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dn
	if dn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
E:
	if i == 0 {
		goto F
	}
	do = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < do {
		goto F
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dp
	if dp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	if k == 0 {
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dq {
		goto b
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dr
	if dr == 0 {
		goto W
	}
	goto b
aj:
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	goto c
aW:
	w = *(*int32)(unsafe.Add(a, uint32(h)+88))
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	if w != 0 {
		goto bi
	}
	cv = 0
	r = cv
	e = cv
G:
	cy = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[167])))
	aP = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[171])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eI, aP, eJ)
	a = m.M
	if Q == 0 {
		goto bj
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cz {
		s = Q
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cz + 1
	s = Q
ak:
	eN = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[172])))
	eO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if cD == 0 {
		goto bk
	}
	eP = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, s, cC)
	a = m.M
	g = eP
bl:
	if g != 0 {
		goto bm
	}
	n = s
	t = 654
	goto a
aY:
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cm {
		goto al
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cn
	if cn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
al:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == 0 {
		goto H
	}
	co = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < co {
		goto H
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cp
	if cp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
H:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae == 0 {
		goto I
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cq {
		goto I
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cr
	if cr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
I:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af == 0 {
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cs {
		goto c
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ct
	if ct != 0 {
		goto c
	}
	dk = af
	goto aj
bi:
	D = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cw {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cw + 1
bn:
	E = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	if E == 0 {
		r = 0
		e = D
		goto G
	}
	cx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cx {
		r = E
		e = D
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cx + 1
	r = E
	e = D
	goto G
am:
	n = 0
	t = 654
	goto a
bj:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto bo
	}
	eK = m.G11
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, cA, eL)
	a = m.M
	if eM == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cB = Fn11374(m, aP)
	a = m.M
	if cB == 0 {
		goto am
	}
	s = cB
	goto ak
bk:
	eQ = m.Env.PyObject_GetAttr(m, s, cC)
	a = m.M
	g = eQ
	goto bl
bm:
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cE {
		goto an
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cF
	if cF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	if e == g {
		ah = 1
		goto J
	}
	eR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+84))
	if -1 < eS {
		goto K
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if eT&64 == 0 {
		goto K
	}
	eU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(eU)+84))
	if -1 < cG {
		goto ao
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if eV&64 == 0 {
		goto ao
	}
	cH = 1
	if e == g {
		R = cH
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aQ == 0 {
		goto bp
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if 1 <= cI {
		goto bq
	}
	cM = 0
br:
	ah = cM
J:
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cU {
		goto ap
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	if cV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	if w == 0 {
		goto aq
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if e4 == r {
		goto aq
	}
	e5 = m.Env.PyException_SetTraceback(m, w, r)
	a = m.M
aq:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = w
	if ai == 0 {
		goto L
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cW {
		goto L
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cX
	if cX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
L:
	if e == 0 {
		goto M
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cY {
		goto M
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cZ
	if cZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if r == 0 {
		goto N
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto N
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if ah == T {
		n = T
		t = u
		goto a
	}
	c2 = m.G1
	Fn11358(m, c2+49222, u, c2+2301)
	a = m.M
	Fn11359(m, h, b+104, b+100, b+108)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c3 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c3 + 1
bs:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c4 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, e7, b+64, int32(-2147483646), int32(0))
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto ar
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	if aj == 0 {
		goto bu
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c7 {
		goto as
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c8
	if c8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
as:
	c9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c9 {
		goto at
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = da
	if da != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak == 0 {
		goto O
	}
	db = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < db {
		goto O
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dc
	if dc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
O:
	dd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dd {
		goto au
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = de
	if de != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
au:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al == 0 {
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < df {
		goto c
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dg
	if dg == 0 {
		dk = al
		goto aj
	}
	goto c
K:
	e3 = m.Env.PyErr_GivenExceptionMatches(m, e, g)
	a = m.M
	ah = e3
	goto J
ao:
	if cG&67108864 == 0 {
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= aU {
		goto bv
	}
	a0 = 0
av:
	ah = a0
	goto J
i:
	cM = R
	goto br
bp:
	aT = e
bw:
	if aT == 0 {
		goto bx
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aT)+128))
	if cL != g {
		aT = cL
		goto bw
	}
	R = cH
	goto i
bq:
	aR = aQ + 16
	aS = cI + -1
by:
	cJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	cK = base.B2i32(cJ == g)
	if cJ == g {
		R = cK
		goto i
	}
	if aS != 0 {
		aR = aR + 4
		aS = aS + -1
		goto by
	}
	R = cK
	goto i
bx:
	eW = m.G14
	R = base.B2i32(g == eW)
	goto i
bv:
	aV = g + 16
	cN = aU
bz:
	eX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if e == eX {
		goto bA
	}
	cO = cN + -1
	if cO != 0 {
		aV = aV + 4
		cN = cO
		goto bz
	}
	aW = 0
bB:
	F = *(*int32)(unsafe.Add(a, uint32(g+16+aW<<2)))
	eY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+84))
	if -1 < eZ {
		goto j
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if e0&64 == 0 {
		goto j
	}
	ag = 1
	if e == F {
		S = ag
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aX == 0 {
		goto bC
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if cP < 1 {
		goto j
	}
	aY = aX + 16
	cQ = cP
bD:
	e1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if e1 == F {
		S = ag
		goto k
	}
	cR = cQ + -1
	if cR == 0 {
		goto j
	}
	aY = aY + 4
	cQ = cR
	goto bD
bA:
	a0 = 1
	goto av
k:
	a0 = S
	goto av
bE:
	S = 0
	goto k
j:
	cT = aW + 1
	if cT != aU {
		aW = cT
		goto bB
	}
	goto bE
bC:
	aZ = e
bF:
	if aZ == 0 {
		goto bG
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aZ)+128))
	if cS != F {
		aZ = cS
		goto bF
	}
	S = ag
	goto k
bG:
	e2 = m.G14
	if F == e2 {
		S = ag
		goto k
	}
	goto j
bu:
	dh = 0
	am = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dh
	Fn11511(m, am, b+84, b+80, b+76)
	a = m.M
	Fn11359(m, am, b+96, b+92, b+88)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < di {
		goto aw
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dj
	if dj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aw:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11360(m, am, e8, e9, fa)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11427(m, am, fb, fc, fd)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	n = dh
	t = 655
	goto a
}
func Fn13058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dR, b, bi, dS, as, bj, aP, bk, aQ, bl, dT, dU, aR, bm, aS, bn int32
	var at, dV, dW, dX, dY, dZ, bo, aT, aU, bp, d0, bq, br, aV, O, P int32
	var d1, d2, d3, d4, bs, Q, f, aW, o, p, e, bt, bu, d5, aX, d6 int32
	var V, bv, bw, d7, d8, d9, bx, R, ea, eb, i, by, bz, bA, bB, bC int32
	var bD, bE, ec, ed, ee, ef, bF, bG, bH, bI, bJ, bK, bL, bM, j, d int32
	var k, bN, eg, aY, eh, W, bO, bP, ei, ej, ek, bQ, l, el, aZ, bR int32
	var em, X, a0, bS, a1, bT, bU, bV, bW, Y, bX, bY, a2, a3, a4, en int32
	var eo, a5, bZ, ep, eq, a6, q, er, es, et, eu, ev, au, b0, b1, Z int32
	var b2, ew, ex, b3, aa, b4, b5, I, b6, b7, b8, b9, ca, cb, ey, a7 int32
	var ez, ab, cc, cd, eA, eB, eC, ce, c, ac, S, cf, g, cg, eD, eE int32
	var ch, eF, ci, cj, eG, eH, eI, eJ, ck, cl, eK, eL, cm, eM, cn, eN int32
	var co, eO, eP, cp, cq, eQ, eR, cr, cs, eS, ct, cu, eT, eU, eV, cv int32
	var eW, cw, cx, eX, eY, cy, cz, eZ, cA, e0, cB, e1, cC, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, J, fc, av, a8, aw, cD, r, cE, cF int32
	var fd, fe, h, cG, cH, cI, cJ, cK, cL, cM, ff, fg, fh, fi, cN, cO int32
	var cP, cQ, cR, ax, cS, cT, cU, cV, cW, cX, cY, s, cZ, fj, a9, fk int32
	var ad, c0, c1, fl, fm, fn, c2, t, fo, c3, fp, c4, fq, fr, u, c5 int32
	var c6, fs, ft, ba, bb, c7, c8, c9, da, ae, T, db, dc, U, dd, de int32
	var df, dg, dh, di, dj, fu, fv, ay, dk, dl, dm, dn, v, w, x, y int32
	var do, az, aA, aB, aC, aD, dp, z, A, B, C, n, D, E, dq, dr int32
	var ds, aE, aF, aG, aH, aI, aJ, dt, du, G, af, H, ag, ah, ai, aj int32
	var dv, dw, dx, dy, bc, bd, be, bf, dz, dA, bg, ak, al, am, an, ao int32
	var dB, dC, K, L, F, N, dD, dE, dF, dG, aK, dH, dI, aL, dJ, dK int32
	var ap, aM, fw, fx, fy, aN, dL, dM, aO, dN, dO, dP, aq, ar int32
	var fz int64
	var dQ, bh, fA float64
	_, _, _ = dX, fa, fy
	dR = m.G0
	b = dR - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bi = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dS
	fz = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fz
	if l3 == 0 {
		goto E
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto h
	}
	if as == 0 {
		goto E
	}
	bj = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto F
	case 2:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at + 83904
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at + 30796
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, at+124823, b+16)
	a = m.M
i:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aO == 0 {
		goto p
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dN {
		goto p
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dO
	if dO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
p:
	dP = m.G1
	Fn12972(m, dP+83897, 415, dP+3058)
	a = m.M
	aq = 0
	ar = b
j:
	m.G0 = ar + 96
	return aq
h:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aN == 0 {
		goto i
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dL {
		goto i
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dM
	if dM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM + 83904
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM + 30796
	fw = m.G10
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, aM+124823, b+48)
	a = m.M
	goto h
as:
	ap = O + 2
	goto e
at:
	ap = O + 3
	goto e
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aW = 0
	o = aW
	p = aW
	e = aW
q:
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bt + 1
au:
	bu = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[175])))
	aX = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[176])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aX, d6)
	a = m.M
	if V == 0 {
		goto av
	}
	bv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bv {
		R = V
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bv + 1
	R = V
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	i = m.Env.PyObject_VectorcallMethod(m, eb, b+72, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	bA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	if i != 0 {
		goto aw
	}
	bc = o
	bd = b
	be = p
	bf = e
	dz = 417
ax:
	dA = m.G1
	Fn12972(m, dA+83897, dz, dA+3058)
	a = m.M
	bg = 0
	if be == bg {
		K = bg
		L = bc
		F = bd
		N = bf
		goto r
	}
	ak = bg
	al = bc
	am = bd
	an = be
	ao = bf
J:
	dB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dB {
		K = ak
		L = al
		F = am
		N = ao
		goto r
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dC
	if dC != 0 {
		K = ak
		L = al
		F = am
		N = ao
		goto r
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	K = ak
	L = al
	F = am
	N = ao
r:
	if N == 0 {
		goto s
	}
	dD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dD {
		goto s
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dE
	if dE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	if L == 0 {
		goto t
	}
	dF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dF {
		goto t
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dG
	if dG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	aK = *(*int32)(unsafe.Add(a, uint32(F)+88))
	if aK == 0 {
		goto u
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dH {
		goto u
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dI
	if dI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
u:
	aL = *(*int32)(unsafe.Add(a, uint32(F)+92))
	if aL == 0 {
		aq = K
		ar = F
		goto j
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dJ {
		aq = K
		ar = F
		goto j
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dK
	if dK != 0 {
		aq = K
		ar = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	aq = K
	ar = F
	goto j
K:
	bo = (2 - l2) & 3
	if bo == 0 {
		aV = l2
		goto ay
	}
	aT = l2
	aU = b + 88 + l2<<2
	bp = bo
az:
	d0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if d0 == 0 {
		ap = aT
		goto e
	}
	bq = aT + 1
	br = bp + -1
	if br != 0 {
		aT = bq
		aU = aU + 4
		bp = br
		goto az
	}
	aV = bq
ay:
	if uint32(l2+1) < 3 {
		goto k
	}
	O = aV
	P = b + 88 + aV<<2
aA:
	d1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if d1 == 0 {
		ap = O
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if d2 != 0 {
		goto aB
	}
	ap = O + 1
	goto e
ap:
	dY = m.G1
	dZ = Fn13018(m, l3, bj, b+72, b+88, l2, as, dY+83904)
	a = m.M
	if dZ < 0 {
		goto h
	}
	goto K
E:
	if l2 != 2 {
		goto ar
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bm {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bm + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bn {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bn + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	goto k
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bl {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bl + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aQ
	dT = m.G1
	dU = Fn13018(m, l3, bj, b+72, b+88, l2, as, dT+83904)
	a = m.M
	if dU < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto K
aq:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bk {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bk + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	goto F
aB:
	d3 = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if d3 == 0 {
		goto as
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if d4 == 0 {
		goto at
	}
	bs = O + 4
	if bs != 2 {
		O = bs
		P = P + 16
		goto aA
	}
	goto k
f:
	if G == 0 {
		goto v
	}
	dv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dv {
		goto v
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dw
	if dw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	if H == 0 {
		goto w
	}
	dx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dx {
		goto w
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dy
	if dy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	bc = aj
	bd = af
	be = ag
	bf = ah
	dz = ai
	goto ax
L:
	dt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dt {
		G = aF
		af = b
		H = aG
		ag = aH
		ah = e
		ai = aI
		aj = aJ
		goto f
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = du
	if du != 0 {
		G = aF
		af = b
		H = aG
		ag = aH
		ah = e
		ai = aI
		aj = aJ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	G = aF
	af = b
	H = aG
	ag = aH
	ah = e
	ai = aI
	aj = aJ
	goto f
M:
	ds = 0
	aE = f
	aF = ds
	aG = ds
	aH = p
	aI = 417
	aJ = o
	goto L
a:
	dq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dq {
		goto N
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dr
	if dr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	if z == 0 {
		G = A
		af = b
		H = B
		ag = C
		ah = e
		ai = D
		aj = E
		goto f
	}
	aE = z
	aF = A
	aG = B
	aH = C
	aI = D
	aJ = E
	goto L
l:
	dp = 0
	z = az
	A = dp
	B = dp
	C = aA
	n = aB
	D = aC
	E = aD
	goto a
O:
	az = 0
	aA = d
	aB = k
	aC = 418
	aD = j
	goto l
aG:
	do = m.G1
	Fn12972(m, do+83897, y, do+3058)
	a = m.M
	ak = 0
	al = v
	am = b
	an = w
	ao = x
	goto J
av:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto aH
	}
	d7 = m.G11
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bw, d8)
	a = m.M
	if d9 == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bx = Fn12978(m, aX)
	a = m.M
	if bx == 0 {
		goto M
	}
	R = bx
	goto G
aw:
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bC + 1
aI:
	if p == 0 {
		goto x
	}
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto x
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	ec = m.G31
	if i == ec {
		goto P
	}
	ed = m.G30
	if i == ed {
		goto P
	}
	ee = m.G5
	if i != ee {
		goto aJ
	}
P:
	ef = m.G31
	bH = base.B2i32(i == ef)
aK:
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	if bH == 0 {
		goto aL
	}
	bK = 418
	bL = m.Env.PyObject_Size(m, i)
	a = m.M
	if bL != -1 {
		goto aM
	}
	v = o
	w = i
	x = e
	y = bK
b:
	goto aG
aJ:
	bF = 0
	bG = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bF <= bG {
		bH = bG
		goto aK
	}
	az = bF
	aA = i
	aB = i
	aC = 417
	aD = o
	goto l
R:
	cZ = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[175])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[178])))
	fk = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fj, a9, fk)
	a = m.M
	if ad == 0 {
		goto aN
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c0 {
		t = ad
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = c0 + 1
	t = ad
S:
	fo = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[179])))
	fp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if c4 == 0 {
		goto aO
	}
	fq = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, t, c3)
	a = m.M
	u = fq
aP:
	if u != 0 {
		goto aQ
	}
	az = 0
	aA = d
	aB = t
	aC = 420
	aD = s
	goto l
T:
	az = 0
	aA = d
	aB = f
	aC = 418
	aD = j
	goto l
aL:
	cV = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < cW {
		cY = cV
		goto aR
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = cW + 1
	cY = cX
aR:
	ak = cY
	al = o
	am = b
	an = i
	ao = e
	goto J
aM:
	bM = bL
	j = o
	d = i
aS:
	k = m.Env.PyLong_FromSsize_t(m, bM)
	a = m.M
	if k != 0 {
		goto aT
	}
	v = j
	w = d
	x = e
	y = bK
	goto b
aU:
	v = h
	w = ax
	x = e
	y = 418
	goto b
aT:
	bN = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[175])))
	aY = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[176])))
	eh = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aY, eh)
	a = m.M
	if W == 0 {
		goto aV
	}
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bO {
		l = W
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bO + 1
	l = W
U:
	el = m.G5
	if k == el {
		goto V
	}
	aZ = 0
	if k == l {
		I = aZ
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	em = m.G36
	if bR != em {
		goto aW
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if X != a0 {
		goto aX
	}
	Y = int32(uint32(X) >> 3)
aY:
	if Y == 0 {
		I = aZ
		goto c
	}
	if Y == 1 {
		goto aZ
	}
	bX = Y << 2
	bY = 8
	a2 = k + bX + bY
	a3 = Y
	a4 = l + bX + bY
a0:
	en = *(*int32)(unsafe.Add(a, uint32(a2)))
	eo = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = en - eo
	if uint32(a3) < 2 {
		aa = a5
		goto W
	}
	bZ = -4
	if a5 == 0 {
		a2 = a2 + bZ
		a3 = a3 + -1
		a4 = a4 + bZ
		goto a0
	}
	aa = a5
W:
	if aa == 0 {
		I = aZ
		goto c
	}
	if X&2 != 0 {
		goto a1
	}
	b4 = aa
a2:
	b5 = b4
a3:
	I = int32(uint32(b5) >> 31)
c:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	if I != 0 {
		goto a4
	}
	s = j
	goto R
aV:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto a5
	}
	ei = m.G11
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, bP, ej)
	a = m.M
	if ek == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	bQ = Fn12978(m, aY)
	a = m.M
	if bQ == 0 {
		goto O
	}
	l = bQ
	goto U
Z:
	z = b3
	A = l
	B = 0
	C = d
	n = k
	D = 418
	E = j
	goto a
aZ:
	ew = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aa = ew - ex
	goto W
m:
	b2 = 0
	if Z < b2 {
		b3 = b2
		goto Z
	}
	I = Z
	goto c
V:
	a6 = 0
	q = m.Env.PyObject_RichCompare(m, k, l, a6)
	a = m.M
	if q == a6 {
		b3 = a6
		goto Z
	}
	er = m.G31
	if q == er {
		goto aa
	}
	es = m.G30
	if q == es {
		goto aa
	}
	et = m.G5
	if q != et {
		goto a6
	}
aa:
	eu = m.G31
	au = base.B2i32(q == eu)
a7:
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		Z = au
		goto m
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		Z = au
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Z = au
	goto m
aW:
	ep = m.G35
	if bR != ep {
		goto V
	}
	eq = Fn13059(m, k, l)
	a = m.M
	Z = eq
	goto m
aX:
	bS = 3
	a1 = X & bS
	bT = a0 & bS
	if !(uint32(a1) <= uint32(bT)) {
		I = 1
		goto c
	}
	if !(uint32(bT) <= uint32(a1)) {
		I = 0
		goto c
	}
	bU = 3
	bV = int32(uint32(X) >> (uint(bU) % 32))
	bW = (bV - int32(uint32(a0)>>(uint(bU)%32))) * (1 - a1)
	if bW != 0 {
		b5 = bW
		goto a3
	}
	Y = bV
	goto aY
a6:
	ev = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	au = ev
	goto a7
a1:
	b4 = 0 - aa
	goto a2
a4:
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ca + 1
a8:
	cb = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[175])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[176])))
	ez = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, ey, a7, ez)
	a = m.M
	if ab == 0 {
		goto a9
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		c = ab
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cc + 1
	c = ab
ab:
	ac = 0
	S = 418
	cf = m.Env.PyObject_Size(m, d)
	a = m.M
	if cf != -1 {
		goto ba
	}
	z = c
	A = ac
	B = 0
	C = d
	n = f
	D = S
	E = j
	goto a
a9:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto bb
	}
	eA = m.G11
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, cd, eB)
	a = m.M
	if eC == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	ce = Fn12978(m, a7)
	a = m.M
	if ce == 0 {
		goto T
	}
	c = ce
	goto ab
ba:
	g = m.Env.PyLong_FromSsize_t(m, cf)
	a = m.M
	if g == 0 {
		z = c
		A = ac
		B = 0
		C = d
		n = f
		D = S
		E = j
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = m.G35
	if cg != eD {
		goto bc
	}
	eE = m.G5
	if g == eE {
		goto bd
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(ch) {
		goto be
	}
	eF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ci = eF * (1 - ch&3)
	if ci != 0 {
		goto bf
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if cj <= 1073741823 {
		goto bg
	}
	r = c
g:
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto ac
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	h = m.Env.PyObject_VectorcallMethod(m, fe, b+72, int32(-2147483646), int32(0))
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cG {
		goto ad
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	if cH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cI {
		goto ae
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	if cJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	if h != 0 {
		goto bh
	}
	v = j
	w = d
	x = e
	y = 418
	goto b
af:
	if 1073741823 < a8 {
		r = aw
		goto g
	}
	cD = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		r = aw
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = aw
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	a8 = av
	aw = c
	goto af
d:
	if J == 0 {
		z = c
		A = ac
		B = g
		C = d
		n = f
		D = S
		E = j
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = fc
	aw = J
	goto af
bc:
	eQ = m.G36
	if cg != eQ {
		goto bi
	}
	eR = m.G5
	if g == eR {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cr) {
		goto bj
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(cs) {
		goto ag
	}
	eS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ct = eS * (1 - cs&3)
	if ct != 0 {
		goto bk
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if cu <= 1073741823 {
		goto bl
	}
	r = c
	goto g
bd:
	eI = m.G5
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eJ)+48))
	if ck == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if cl == 0 {
		goto n
	}
	eK = m.G41
	eL = m.G5
	cm = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, c, eL)
	a = m.M
	if eK != cm {
		J = cm
		goto d
	}
	eM = m.G41
	cn = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < cn {
		goto n
	}
	eN = m.G41
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = co
	if co != 0 {
		goto n
	}
	eO = m.G41
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
n:
	eP = m.G1
	cp = 0
	cq = m.G5
	Fn13035(m, c, cq, eP+124778, cp)
	a = m.M
	z = c
	A = cp
	B = cq
	C = d
	n = f
	D = S
	E = j
	goto a
A:
	fA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eH = m.Env.PyFloat_FromDouble(m, base.F64_sub(fA, bh))
	a = m.M
	J = eH
	goto d
bf:
	bh = base.F64_convert_i32_s(ci)
	goto A
be:
	dQ = m.Env.PyLong_AsDouble(m, g)
	a = m.M
	if base.F64_ne(dQ, float64(-1)) != 0 {
		bh = dQ
		goto A
	}
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		bh = float64(-1)
		goto A
	}
	z = c
	A = ac
	B = g
	C = d
	n = f
	D = S
	E = j
	goto a
bg:
	av = cj + 1
	goto y
bi:
	fb = m.Env.PyNumber_Subtract(m, c, g)
	a = m.M
	J = fb
	goto d
z:
	eY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(eY)+48))
	if cy == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz == 0 {
		goto o
	}
	eZ = m.G41
	cA = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	if eZ != cA {
		J = cA
		goto d
	}
	e0 = m.G41
	cB = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < cB {
		goto o
	}
	e1 = m.G41
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = cC
	if cC != 0 {
		goto o
	}
	e2 = m.G41
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 45
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e4
	e7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	e8 = m.G10
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, e7+125184, b)
	a = m.M
	z = c
	A = ac
	B = g
	C = d
	n = f
	D = S
	E = j
	goto a
ag:
	eW = m.G36
	cw = *(*int32)(unsafe.Add(a, uint32(eW)+48))
	if cw == 0 {
		goto z
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if cx == 0 {
		goto z
	}
	eX = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	J = eX
	goto d
bj:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if eV&1 == 0 {
		goto ag
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if cv <= 1073741823 {
		goto bm
	}
	r = c
	goto g
bk:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eU = m.Env.PyLong_FromSsize_t(m, eT*(1-cr&3)-ct)
	a = m.M
	J = eU
	goto d
bl:
	av = cu + 1
	goto y
bm:
	av = cv + 1
	goto y
bh:
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cK + 1
bn:
	if j == 0 {
		goto B
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cL {
		goto B
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	if cM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	ff = m.G31
	if h == ff {
		goto ah
	}
	fg = m.G30
	if h == fg {
		goto ah
	}
	fh = m.G5
	if h != fh {
		goto bo
	}
ah:
	fi = m.G31
	cP = base.B2i32(h == fi)
bp:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cQ {
		goto ai
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	if cR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ai:
	if cP == 0 {
		s = h
		goto R
	}
	ax = Fn13034(m, d, h, 1)
	a = m.M
	if ax != 0 {
		goto bq
	}
	v = h
	w = d
	x = e
	y = 419
	goto b
bo:
	cN = 0
	cO = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if cN <= cO {
		cP = cO
		goto bp
	}
	G = h
	af = b
	H = cN
	ag = d
	ah = e
	ai = 418
	aj = h
	goto f
bq:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cS {
		goto aj
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cT
	if cT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	cU = m.Env.PyObject_Size(m, ax)
	a = m.M
	if cU != -1 {
		bM = cU
		j = h
		d = ax
		goto aS
	}
	goto aU
aN:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto ak
	}
	fl = m.G11
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_GivenExceptionMatches(m, c1, fm)
	a = m.M
	if fn != 0 {
		goto br
	}
	v = s
	w = d
	x = e
	y = 420
	goto b
ak:
	c2 = Fn12978(m, a9)
	a = m.M
	if c2 != 0 {
		t = c2
		goto S
	}
	v = s
	w = d
	x = e
	y = 420
	goto b
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
aO:
	fr = m.Env.PyObject_GetAttr(m, t, c3)
	a = m.M
	u = fr
	goto aP
aQ:
	c5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c5 {
		goto al
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c6
	if c6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
al:
	fs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ft = m.G43
	if fs == ft {
		goto bs
	}
	ae = u
	T = 0
	db = -2147483647
	dc = b + 76
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	U = Fn12971(m, ae, dc, db)
	a = m.M
	if T == 0 {
		goto C
	}
	dd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dd {
		goto C
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = de
	if de != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	df = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < df {
		goto am
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dg
	if dg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
am:
	if U != 0 {
		goto bu
	}
	v = s
	w = d
	x = e
	y = 420
	goto b
bs:
	ba = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < c7 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = c7 + 1
bv:
	c8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c8 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = c8 + 1
bw:
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c9 {
		goto an
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = da
	if da != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	ae = ba
	T = bb
	db = 2
	dc = b + 72
	goto bt
bu:
	if e == 0 {
		goto D
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		goto D
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	dj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dj {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dj + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	ay = m.Env.PyObject_VectorcallMethod(m, fv, b+72, int32(-2147483646), int32(0))
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dk {
		goto ao
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dl
	if dl != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	if ay == 0 {
		v = s
		w = d
		x = U
		y = 421
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dm {
		o = s
		p = d
		e = U
		goto q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dn
	if dn != 0 {
		o = s
		p = d
		e = U
		goto q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	o = s
	p = d
	e = U
	goto q
}
func Fn14521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, d7, b, d8, ba, bb, bD, bc, d9, ea, y, au, eb, ec, ed, av int32
	var bE, d, bd, bF, ee, i, bG, ef, be, eg, R, bH, aw, eh, ei, ej int32
	var bI, bJ, bK, ek, el, em, bL, z, bM, bN, bO, bP, bQ, bR, bS, en int32
	var bf, eo, S, bT, bU, ep, eq, er, bV, A, bW, bX, bY, bZ, b0, es int32
	var et, bg, b1, b2, b3, b4, O, eu, ev, b5, b6, ew, ex, ey, ez, b7 int32
	var eA, k, eB, b8, eC, eD, T, U, b9, ca, bh, bi, cb, cc, t, B int32
	var ax, ay, cd, ce, cf, cg, ch, ci, bj, cj, eE, bk, eF, V, ck, cl int32
	var eG, eH, eI, eJ, eK, cm, o, eL, cn, eM, co, eN, eO, p, eP, az int32
	var cp, cq, eQ, eR, bl, bm, cr, cs, ct, cu, W, P, cv, cw, cx, l int32
	var cy, cz, cA, cB, eS, X, eT, cC, eU, eV, Y, Z, cD, cE, bn, bo int32
	var cF, cG, C, aa, aA, aB, cH, cI, cJ, eW, eX, eY, cK, n, eZ, cL int32
	var e0, cM, e1, e2, cN, e3, e4, ab, ac, cO, cP, bp, bq, cQ, cR, D int32
	var ad, aC, aD, e5, e6, cS, cT, cU, e7, e8, e9, cV, c, fa, cW, fb int32
	var cX, fc, fd, fe, ff, fg, cY, fh, cZ, c0, fi, fj, ae, af, c1, c2 int32
	var br, bs, c3, c4, E, ag, aE, aF, c5, c6, c7, c8, fk, fl, fm, fn int32
	var q, fo, fp, fq, ah, fr, fs, ai, aj, c9, da, bt, bu, db, dc, F int32
	var ak, aG, aH, al, dd, de, df, dg, ft, bv, dh, di, fu, dj, dk, dl int32
	var dm, r, j, fv, fw, dn, fx, fy, fz, fA, G, fB, bw, do, s, dp int32
	var fC, dq, fD, fE, fF, fG, dr, fH, ds, H, fI, Q, dt, du, dv, dw int32
	var fJ, dx, aI, dy, dz, dA, fK, dB, fL, dC, fM, bx, by, bz, bA, bB int32
	var aJ, dD, dE, dF, dG, am, an, aK, aL, aM, aN, aO, aP, aQ, dH, dI int32
	var aR, aS, aT, aU, aV, aW, aX, dJ, dK, ao, ap, aq, ar, as, I, dL int32
	var dM, aY, aZ, a0, a1, a2, dN, dO, dP, dQ, dR, dS, dT, a3, a4, dU int32
	var e, f, g, h, dV, u, v, w, x, a5, a6, a7, a8, dW, dX, J int32
	var K, L, N, dY, dZ, d0, d1, d2, d3, a9, d4, d5, d6, at int32
	var fN int64
	_, _ = ed, ej
	bC = 0
	d7 = m.G0
	b = d7 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bC
	d8 = m.G1
	fN = *(*int64)(unsafe.Add(a, uint32(d8)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fN
	if l3 == bC {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba < 0 {
		goto c
	}
	if ba == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 724
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 125401
	eh = m.G10
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, aw+124823, b)
	a = m.M
c:
	d6 = m.G1
	Fn14474(m, d6+630, 62, d6+760)
	a = m.M
	at = 0
d:
	m.G0 = b + 64
	return at
e:
	if K == 0 {
		goto g
	}
	dY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dY {
		goto g
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dZ
	if dZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	if L == 0 {
		goto h
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d0 {
		goto h
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d1
	if d1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	if N == 0 {
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d2 {
		goto i
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d3
	if d3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a9 == 0 {
		at = J
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < d4 {
		at = J
		goto d
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = d5
	if d5 != 0 {
		at = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	at = J
	goto d
A:
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dW {
		J = a5
		K = a6
		L = a7
		N = a8
		goto e
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dX
	if dX != 0 {
		J = a5
		K = a6
		L = a7
		N = a8
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	J = a5
	K = a6
	L = a7
	N = a8
	goto e
b:
	if i == 0 {
		J = u
		K = v
		L = w
		N = x
		goto e
	}
	a5 = u
	a6 = v
	a7 = w
	a8 = x
	goto A
a:
	dV = m.G1
	Fn14474(m, dV+630, h, dV+760)
	a = m.M
	u = 0
	v = e
	w = f
	x = g
	goto b
f:
	dU = 0
	e = dU
	f = dU
	g = a3
	h = a4
	goto a
B:
	a3 = 0
	a4 = 70
	goto f
j:
	bM = 0
	bN = m.Env.PySequence_Contains(m, z, i)
	a = m.M
	if bM <= bN {
		goto ad
	}
	dE = z
	dF = bM
	dG = 70
ae:
	am = 0
	an = dE
	aK = am
	aL = am
	aM = am
	aN = dF
	aO = dG
	aP = am
	aQ = am
C:
	dH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dH {
		goto D
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dI
	if dI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
D:
	if aP == 0 {
		ao = aK
		ap = aL
		aq = aM
		ar = aN
		as = aO
		I = aQ
		goto k
	}
	aR = aK
	aS = aL
	aT = aM
	aU = aN
	aV = aO
	aW = aP
	aX = aQ
af:
	dJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dJ {
		ao = aR
		ap = aS
		aq = aT
		ar = aU
		as = aV
		I = aX
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dK
	if dK != 0 {
		ao = aR
		ap = aS
		aq = aT
		ar = aU
		as = aV
		I = aX
		goto k
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	ao = aR
	ap = aS
	aq = aT
	ar = aU
	as = aV
	I = aX
k:
	if I == 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dL {
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dM
	if dM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	if ar == 0 {
		e = ao
		f = ap
		g = aq
		h = as
		goto a
	}
	aY = ao
	aZ = ap
	a0 = aq
	a1 = ar
	a2 = as
ag:
	dN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dN {
		e = aY
		f = aZ
		g = a0
		h = a2
		goto a
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dO
	if dO != 0 {
		e = aY
		f = aZ
		g = a0
		h = a2
		goto a
	}
	dP = aY
	dQ = aZ
	dR = a0
	dS = a1
	dT = a2
ah:
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	e = dP
	f = dQ
	g = dR
	h = dT
	goto a
ai:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aj
	}
	ek = m.G11
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bK, el)
	a = m.M
	if em == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	bL = Fn14477(m, be)
	a = m.M
	if bL == 0 {
		goto B
	}
	z = bL
	goto j
ak:
	if y == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
m:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bF {
		i = bd
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bF + 1
	ee = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = ee
al:
	bG = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[182])))
	be = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[183])))
	eg = *(*int32)(unsafe.Add(a, uint32(be)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ef, be, eg)
	a = m.M
	if R == 0 {
		goto ai
	}
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bH {
		z = R
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bH + 1
	z = R
	goto j
y:
	if l2 != 1 {
		goto ac
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	d = av
	goto m
z:
	bc = 0
	d9 = m.G1
	ea = Fn14522(m, l3, l1+l2<<2, b+56, bc, b+52, l2, ba, d9+724, bc)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ea < bc {
		goto ak
	}
	if l2 != 0 {
		d = y
		goto m
	}
	if y != 0 {
		d = y
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 724
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 125401
	eb = m.G10
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, au+124823, b+32)
	a = m.M
	goto c
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bD {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bD + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	goto z
ad:
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bO {
		goto E
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bP
	if bP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	if bN != 1 {
		goto ao
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		aJ = bQ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + 1
	aJ = bQ
n:
	dD = 0
	u = d
	v = dD
	w = dD
	x = aJ
	goto b
F:
	a3 = 0
	a4 = 72
	goto f
ao:
	bS = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[182])))
	bf = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[184])))
	eo = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, en, bf, eo)
	a = m.M
	if S == 0 {
		goto ap
	}
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bT {
		A = S
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bT + 1
	A = S
G:
	bW = 0
	bX = m.Env.PySequence_Contains(m, A, i)
	a = m.M
	if bW <= bX {
		goto aq
	}
	dE = A
	dF = bW
	dG = 72
	goto ae
ap:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto ar
	}
	ep = m.G11
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bU, eq)
	a = m.M
	if er == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	bV = Fn14477(m, bf)
	a = m.M
	if bV == 0 {
		goto F
	}
	A = bV
	goto G
aq:
	bY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bY {
		goto H
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bZ
	if bZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	if bX != 1 {
		goto as
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b0 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	bg = 0
	b1 = m.Env.PyObject_VectorcallMethod(m, et, b+56, int32(-2147483646), bg)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto I
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if b1 == 0 {
		goto au
	}
	b4 = 0
	a5 = b1
	a6 = b4
	a7 = b4
	a8 = bg
	goto A
as:
	O = 0
	eu = m.G8
	ev = m.Env.PyObject_IsSubclass(m, i, eu)
	a = m.M
	switch ev + 1 {
	case 0:
		e = O
		f = O
		g = O
		h = 76
		goto a
	case 1:
		goto av
	default:
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		aJ = b5
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b6 + 1
	aJ = b5
	goto n
au:
	a3 = bg
	a4 = 73
	goto f
av:
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[186])))
	ey = m.Env.PyObject_GetOptionalAttr(m, i, ex, b+56)
	a = m.M
	if ey != 0 {
		goto aw
	}
	ez = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < b7 {
		goto J
	}
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(eA))) = b7 + 1
J:
	cj = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[182])))
	bk = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[187])))
	eF = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eE, bk, eF)
	a = m.M
	if V == 0 {
		goto ax
	}
	ck = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ck {
		o = V
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ck + 1
	o = V
K:
	eL = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[188])))
	eM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if co == 0 {
		goto ay
	}
	eN = m.T0[co].(func(*base.Module, int32, int32) int32)(m, o, cn)
	a = m.M
	p = eN
az:
	eP = m.G5
	if p != 0 {
		goto aA
	}
	az = 0
	aR = eP
	aS = az
	aT = az
	aU = az
	aV = 84
	aW = o
	aX = az
	goto af
aw:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k == 0 {
		a3 = O
		a4 = 80
		goto f
	}
	eB = m.G5
	if k == eB {
		goto J
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b8 + 1
aB:
	eC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eD = m.G43
	if eC == eD {
		goto aC
	}
	t = 0
	B = k
	ax = b + 60
	ay = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	cd = 0
	ce = Fn14476(m, B, ax, ay, cd)
	a = m.M
	if t == cd {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ch {
		goto L
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ci
	if ci != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	bj = 0
	if ce == bj {
		goto aD
	}
	u = ce
	v = k
	w = 0
	x = bj
	goto b
aC:
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b9 + 1
aE:
	ca = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ca {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ca + 1
aF:
	bh = 2
	bi = b + 56
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		t = U
		B = T
		ax = bi
		ay = bh
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		t = U
		B = T
		ax = bi
		ay = bh
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = U
	B = T
	ax = bi
	ay = bh
	goto o
aD:
	e = k
	f = 0
	g = bj
	h = 82
	goto a
q:
	e = bA
	f = 0
	g = bB
	h = 84
	goto a
ax:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto aG
	}
	eG = m.G11
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.G5
	eJ = m.Env.PyErr_GivenExceptionMatches(m, cl, eH)
	a = m.M
	if eJ == 0 {
		bA = eI
		bB = O
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	eK = m.G5
	cm = Fn14477(m, bk)
	a = m.M
	if cm == 0 {
		bA = eK
		bB = O
		goto q
	}
	o = cm
	goto K
ay:
	eO = m.Env.PyObject_GetAttr(m, o, cn)
	a = m.M
	p = eO
	goto az
aA:
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto M
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	eQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eR = m.G43
	if eQ == eR {
		goto aH
	}
	W = p
	P = 0
	cv = b + 60
	cw = -2147483647
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	cx = 0
	l = Fn14476(m, W, cv, cw, cx)
	a = m.M
	if P == cx {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cA {
		goto N
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cB
	if cB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	eS = m.G5
	X = 0
	if l == X {
		bA = eS
		bB = X
		goto q
	}
	eT = m.G5
	if l == eT {
		goto aJ
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cC {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cC + 1
aK:
	eU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eV = m.G43
	if eU == eV {
		goto aL
	}
	C = l
	aa = 0
	aA = b + 60
	aB = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	cH = Fn14476(m, C, aA, aB, 0)
	a = m.M
	Fn14452(m, aa)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cI {
		goto O
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cJ
	if cJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	eW = m.G5
	if cH != 0 {
		r = l
		j = cH
		goto t
	}
	e = eW
	f = l
	g = 0
	h = 86
	goto a
aH:
	bl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cr {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cr + 1
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cs {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cs + 1
aN:
	ct = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ct {
		goto P
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cu
	if cu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	W = bl
	P = bm
	cv = b + 56
	cw = 2
	goto aI
t:
	fv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+87)))
	if fw&16 == 0 {
		goto aO
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	fx = m.G5
	if 1073741823 < dn {
		u = d
		v = fx
		w = r
		x = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dn + 1
	dC = d
aP:
	fM = m.G5
	u = dC
	v = fM
	w = r
	x = j
	goto b
aJ:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[189])))
	cK = m.G5
	n = Fn14523(m, d, eY)
	a = m.M
	if n != 0 {
		goto aQ
	}
	e = cK
	f = cK
	g = X
	h = 88
	goto a
aL:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cD {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cD + 1
aR:
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE + 1
aS:
	bn = 2
	bo = b + 56
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		C = Y
		aa = Z
		aA = bo
		aB = bn
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cG
	if cG != 0 {
		C = Y
		aa = Z
		aA = bo
		aB = bn
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	C = Y
	aa = Z
	aA = bo
	aB = bn
	goto s
aQ:
	eZ = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < cL {
		goto Q
	}
	e0 = m.G5
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = cM
	if cM != 0 {
		goto Q
	}
	e1 = m.G5
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
Q:
	e2 = m.G5
	if n == e2 {
		goto aT
	}
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cN + 1
aU:
	e3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e4 = m.G43
	if e3 == e4 {
		goto aV
	}
	D = n
	ad = 0
	aC = b + 60
	aD = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e6
	cS = Fn14476(m, D, aC, aD, 0)
	a = m.M
	Fn14452(m, ad)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		goto R
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cU
	if cU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	e7 = m.G5
	if cS == 0 {
		goto aW
	}
	r = n
	j = cS
	goto t
aT:
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[191])))
	cV = m.G5
	c = Fn14523(m, d, e9)
	a = m.M
	if c != 0 {
		goto aX
	}
	e = cV
	f = cV
	g = X
	h = 92
	goto a
aV:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cO {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cO + 1
aY:
	cP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cP {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cP + 1
aZ:
	bp = 2
	bq = b + 56
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cQ {
		D = ab
		ad = ac
		aC = bq
		aD = bp
		goto u
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cR
	if cR != 0 {
		D = ab
		ad = ac
		aC = bq
		aD = bp
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	D = ab
	ad = ac
	aC = bq
	aD = bp
	goto u
aW:
	e = e7
	f = n
	g = 0
	h = 90
	goto a
aX:
	fa = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < cW {
		goto S
	}
	fb = m.G5
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = cX
	if cX != 0 {
		goto S
	}
	fc = m.G5
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
S:
	fd = m.G31
	if c == fd {
		goto T
	}
	fe = m.G30
	if c == fe {
		goto T
	}
	ff = m.G5
	if c != ff {
		goto a0
	}
T:
	fg = m.G31
	cZ = base.B2i32(c == fg)
a1:
	if cZ == 0 {
		goto a2
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c0 + 1
a3:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = m.G43
	if fi == fj {
		goto a4
	}
	E = c
	ag = 0
	aE = b + 60
	aF = -2147483648
v:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	c6 = Fn14476(m, E, aE, aF, c5)
	a = m.M
	Fn14452(m, ag)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c7 {
		goto U
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c8
	if c8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	fk = m.G5
	if c6 != 0 {
		r = c
		j = c6
		goto t
	}
	e = fk
	f = c
	g = 0
	h = 94
	goto a
a0:
	cY = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	fh = m.G5
	if 0 <= cY {
		cZ = cY
		goto a1
	}
	e = fh
	f = c
	g = 0
	h = 93
	goto a
a2:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[192])))
	fn = m.G5
	q = Fn14466(m, fm)
	a = m.M
	if q != 0 {
		goto a5
	}
	e = fn
	f = c
	g = X
	h = 96
	goto a
a4:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c1 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c1 + 1
a6:
	c2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c2 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = c2 + 1
a7:
	br = 1
	bs = b + 56
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		E = ae
		ag = af
		aE = bs
		aF = br
		goto v
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c4
	if c4 != 0 {
		E = ae
		ag = af
		aE = bs
		aF = br
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	E = ae
	ag = af
	aE = bs
	aF = br
	goto v
a5:
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[193])))
	fq = m.G5
	ah = m.Env.PyUnicode_Format(m, fp, i)
	a = m.M
	if ah == 0 {
		aY = fq
		aZ = c
		a0 = 0
		a1 = q
		a2 = 96
		goto ag
	}
	fr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fs = m.G43
	if fr == fs {
		goto a8
	}
	F = q
	ak = 0
	aG = b + 60
	aH = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	al = Fn14476(m, F, aG, aH, 0)
	a = m.M
	Fn14452(m, ak)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dd {
		goto V
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = de
	if de != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	df = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < df {
		goto W
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dg
	if dg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	ft = m.G5
	bv = 0
	dh = 96
	if al == bv {
		e = ft
		f = c
		g = bv
		h = dh
		goto a
	}
	Fn14524(m, al)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(al)))
	fu = m.G5
	if 1073741823 < di {
		e = fu
		f = c
		g = bv
		h = dh
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dj
	dk = m.G5
	dl = 0
	dm = 96
	if dj != 0 {
		e = dk
		f = c
		g = dl
		h = dm
		goto a
	}
	dP = dk
	dQ = c
	dR = dl
	dS = al
	dT = dm
	goto ah
a8:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c9 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c9 + 1
a9:
	da = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < da {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = da + 1
ba:
	bt = 2
	bu = b + 56
	db = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < db {
		F = ai
		ak = aj
		aG = bu
		aH = bt
		goto w
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dc
	if dc != 0 {
		F = ai
		ak = aj
		aG = bu
		aH = bt
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	F = ai
	ak = aj
	aG = bu
	aH = bt
	goto w
x:
	an = G
	aK = bx
	aL = r
	aM = j
	aN = by
	aO = do
	aP = 0
	aQ = bz
	goto C
aO:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[194])))
	fA = m.G5
	G = Fn14466(m, fz)
	a = m.M
	if G == 0 {
		e = fA
		f = r
		g = j
		h = 100
		goto a
	}
	fB = m.G5
	bw = 0
	do = 100
	s = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if s == 0 {
		bx = fB
		by = 0
		bz = bw
		goto x
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dp + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = d
	fC = m.G5
	dq = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < dq {
		goto bc
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = dq + 1
bc:
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fG = m.G21
	if fF != fG {
		goto bd
	}
	dr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dr {
		H = j
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dr + 1
	H = j
X:
	fI = m.G5
	Q = m.Env.PyNumber_Add(m, s, H)
	a = m.M
	if Q == 0 {
		an = G
		aK = fI
		aL = r
		aM = j
		aN = s
		aO = do
		aP = H
		aQ = bw
		goto C
	}
	dt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dt {
		goto Y
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = du
	if du != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	dv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dv {
		goto Z
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dw
	if dw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	fJ = m.G5
	dx = 0
	aI = Fn14502(m, G, Q, dx)
	a = m.M
	if aI != 0 {
		goto be
	}
	bx = fJ
	by = dx
	bz = Q
	goto x
bd:
	fH = m.G5
	ds = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if ds == 0 {
		bx = fH
		by = s
		bz = bw
		goto x
	}
	H = ds
	goto X
be:
	dy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dy {
		goto aa
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dz
	if dz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	fK = m.G5
	if 1073741823 < dA {
		u = aI
		v = fK
		w = r
		x = j
		goto b
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dB
	fL = m.G5
	if dB != 0 {
		u = aI
		v = fL
		w = r
		x = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	dC = aI
	goto aP
}
