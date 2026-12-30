//go:build !arm64 && !amd64

package p69

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p68"
	"unsafe"
)

func Fn703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, v, az, w, x, J, y, K, z, L, A, N, B, aA, aB int32
	var O, aC, P, aD, Q, g, R, aE, S, aF, T, h, aG, C, aH, D int32
	var i, U, V, j, W, E, F, G, X, H, Y, aI, Z, aJ, aa, I int32
	var aK, ab, aL, ac, c, aM, ad, ae, aN, aO, aP, d, e, aQ, aR, k int32
	var l, af, ag, n, ah, ai, o, aj, ak, p, al, am, an, q, aS, aT int32
	var aU, r, ao, ap, s, aq, ar, t, as, at, u, au, av, aw, f int32
	var ax, aV, aW int64
	_, _, _ = aM, aP, aU
	ay = m.G0
	b = ay - 112
	m.G0 = b
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	v = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	aV = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 93994
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 30434
	aM = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	ad = c + 6331
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 2 {
		goto w
	}
	ae = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, c+123345, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aw = m.G1
	Fn388(m, aw+93975, 2352, aw+2422)
	a = m.M
	f = 0
c:
	m.G0 = b + 112
	return f
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 93994
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30434
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+123345, b+32)
	a = m.M
	goto d
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = Fn704(m, aQ, aR, e, d)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		f = k
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		f = k
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		f = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = k
	goto c
k:
	D = 0
	switch l2 + -2 {
	case 0:
		E = D
		F = D
		goto q
	case 1:
		V = D
		goto r
	case 2:
		goto y
	default:
		goto t
	}
l:
	B = 0
	aA = m.G1
	aB = Fn524(m, l3, l1+l2<<2, b+64, B, b+96, l2, w, aA+93994, B)
	a = m.M
	if aB < B {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O != 0 {
		g = O
		goto z
	}
	aC = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < P {
		goto A
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = P + 1
A:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	g = Q
z:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R != 0 {
		h = R
		goto B
	}
	aE = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < S {
		goto C
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = S + 1
C:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	h = T
B:
	if 1 < uint32(l2) {
		d = h
		e = g
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aG == 0 {
		an = l2
		goto p
	}
	C = l2 + 1
	if C == 2 {
		d = h
		e = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aH == 0 {
		an = C
		goto p
	}
	d = h
	e = g
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto m
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto n
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	if F != 0 {
		I = F
		goto J
	}
	aI = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Z {
		goto K
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Z + 1
K:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	I = aa
J:
	if E != 0 {
		d = E
		e = I
		goto a
	}
	aK = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ab {
		goto L
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = ab + 1
L:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	d = ac
	e = I
	goto a
r:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	E = V
	F = j
	goto q
y:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	V = i
	goto r
u:
	ad = c + 7301
	goto v
w:
	ae = 2
	goto x
}
func Fn903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, dj, c, a9, ai, ba, aH, bb, aI, bc, aJ, bd, aK, dk, dl, aL int32
	var be, aM, bf, aN, bg, aj, dm, dn, do, aO, dp, dq, bh, bi, aP, aQ int32
	var dr, aR, aS, v, w, ds, dt, du, dv, bj, H, I, k, bk, dw, dx int32
	var bl, dy, dz, dA, x, bm, dB, dC, bn, dD, dE, dF, r, bo, bp, bq int32
	var br, aT, y, bs, s, bt, bu, bv, bw, z, bx, A, by, bz, bA, bB int32
	var bC, d, bD, bE, bF, dG, dH, bG, dI, dJ, dK, b, dL, bH, dM, dN int32
	var dO, dP, J, aU, bI, bJ, dQ, bK, dR, dS, dT, dU, dV, bL, dW, bM int32
	var dX, K, dY, bN, bO, B, ak, bP, bQ, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, bR, d8, bS, d9, ea, eb, L, aV, bT, bU, ec, bV, ed, ee int32
	var ef, eg, eh, bW, ei, bX, ej, N, ek, bY, C, al, bZ, b0, el, b1 int32
	var em, en, eo, O, aW, b2, b3, ep, b4, eq, er, es, et, eu, b5, ev int32
	var b6, ew, P, ex, b7, b8, D, am, b9, ca, ey, cb, ez, eA, eB, Q int32
	var aX, cc, cd, eC, ce, eD, eE, eF, eG, eH, cf, eI, cg, eJ, R, eK int32
	var ch, aY, ci, cj, aZ, eL, a0, ck, S, cl, T, cm, cn, eM, E, co int32
	var cp, cq, F, cr, cs, ct, i, cu, cv, cw, a1, eN, a2, U, cx, V int32
	var cy, cz, eO, G, cA, cB, cC, an, cD, cE, cF, cG, ao, ap, h, cH int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, cI, cJ, eZ, e0, aq, e1 int32
	var e2, W, cK, cL, cM, e, f, g, cN, cO, X, Y, Z, aa, ab, a3 int32
	var ar, a4, a5, a6, a7, cP, cQ, as, at, au, av, aw, cR, cS, ac, ad int32
	var ae, af, l, n, o, p, cT, cU, ax, ay, az, cV, t, j, u, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, q, aA, c6, c7, aB, c8, c9 int32
	var aC, da, db, ag, aD, e3, e4, e5, aE, dc, dd, aF, de, df, aG, dg int32
	var dh, di, ah int32
	var e6, e7 int64
	_, _, _, _ = do, eT, eY, e5
	a8 = 0
	dj = m.G0
	c = dj - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = a8
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 0
	a9 = m.G1
	e6 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = e7
	if l3 == a8 {
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto f
	}
	if ai == 0 {
		goto H
	}
	ba = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj + 51583
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aj + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj + 30434
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, aj+123345, c+32)
	a = m.M
g:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if aF == 0 {
		goto v
	}
	de = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < de {
		goto v
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = df
	if df != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
v:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if aG == 0 {
		goto w
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dg {
		goto w
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dh
	if dh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
w:
	di = m.G1
	Fn388(m, di+51572, 6344, di+2422)
	a = m.M
	ah = 0
h:
	m.G0 = c + 128
	return ah
f:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aE == 0 {
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dc {
		goto g
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dd
	if dd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(c+80))) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 3
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aD + 51583
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aD + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aD + 30434
	e3 = m.G10
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, aD+123345, c+64)
	a = m.M
	goto f
ah:
	ag = w + 2
	goto d
ai:
	ag = w + 3
	goto d
aj:
	ag = l2 + aQ
	goto d
i:
	H = *(*int32)(unsafe.Add(a, uint32(c)+116))
	I = *(*int32)(unsafe.Add(a, uint32(c)+112))
	k = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dw = m.G9
	dx = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[5])))
	if bk == dw {
		goto ak
	}
	dy = m.G28
	if bk != dy {
		goto al
	}
ak:
	dz = Fn782(m, k, bl)
	a = m.M
	x = dz
am:
	if x == 0 {
		goto an
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dB = m.G9
	dC = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[6])))
	if bm == dB {
		goto ao
	}
	dD = m.G28
	if bm != dD {
		goto ap
	}
ao:
	dE = Fn782(m, k, bn)
	a = m.M
	r = dE
aq:
	if r != 0 {
		goto ar
	}
	bq = 6353
as:
	br = 0
	e = br
	f = br
	g = bq
a:
	cN = m.G1
	Fn388(m, cN+51572, g, cN+2422)
	a = m.M
	t = e
	j = 0
	u = f
x:
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto K
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	if r == 0 {
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cY {
		goto y
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cZ
	if cZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if u == 0 {
		goto z
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c0 {
		goto z
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c1
	if c1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	if t == 0 {
		goto A
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c2 {
		goto A
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c3
	if c3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	if j != 0 {
		goto at
	}
	q = 0
j:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aA == 0 {
		goto B
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c6 {
		goto B
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c7
	if c7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
B:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if aB == 0 {
		goto C
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c8 {
		goto C
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c9
	if c9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if aC == 0 {
		ah = q
		goto h
	}
	da = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < da {
		ah = q
		goto h
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = db
	if db != 0 {
		ah = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	ah = q
	goto h
L:
	bh = 3
	bi = l2 & bh
	if bi == bh {
		aS = l2
		goto au
	}
	aP = c + 112 + l2<<2
	aQ = 0
av:
	dr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if dr == 0 {
		goto aj
	}
	aR = aQ + 1
	if bi^aR != 3 {
		aP = aP + 4
		aQ = aR
		goto av
	}
	aS = l2 + aR
au:
	if uint32(l2) < 3 {
		goto i
	}
	v = c + 112 + aS<<2
	w = aS
aw:
	ds = *(*int32)(unsafe.Add(a, uint32(v)))
	if ds == 0 {
		ag = w
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if dt != 0 {
		goto ax
	}
	ag = w + 1
	goto d
ae:
	aO = 0
	dp = m.G1
	dq = Fn524(m, l3, ba, c+96, aO, c+112, l2, ai, dp+51583, aO)
	a = m.M
	if dq < aO {
		goto f
	}
	goto L
H:
	if l2 != 3 {
		goto ag
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < be {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = be + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bf + 1
az:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bg + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aN
	goto i
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bd {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bd + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aJ
	aK = 0
	dk = m.G1
	dl = Fn524(m, l3, ba, c+96, aK, c+112, l2, ai, dk+51583, aK)
	a = m.M
	if dl < aK {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto L
J:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bc {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bc + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aI
	goto I
af:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bb {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bb + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aH
	goto J
ax:
	du = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if du == 0 {
		goto ah
	}
	dv = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if dv == 0 {
		goto ai
	}
	bj = w + 4
	if bj != 3 {
		v = v + 16
		w = bj
		goto aw
	}
	goto i
al:
	dA = m.Env.PyObject_GetItem(m, k, bl)
	a = m.M
	x = dA
	goto am
k:
	cV = m.G1
	Fn388(m, cV+51572, az, cV+2422)
	a = m.M
	t = ax
	j = 0
	u = ay
	goto x
c:
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		ax = l
		ay = n
		az = o
		goto k
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if cU != 0 {
		ax = l
		ay = n
		az = o
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ax = l
	ay = n
	az = o
	goto k
l:
	if af == 0 {
		ax = ac
		ay = ad
		az = ae
		goto k
	}
	l = ac
	n = ad
	o = ae
	p = af
	goto c
M:
	cR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cR {
		ac = as
		ad = at
		ae = av
		af = aw
		goto l
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cS
	if cS != 0 {
		ac = as
		ad = at
		ae = av
		af = aw
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ac = as
	ad = at
	ae = av
	af = aw
	goto l
N:
	cP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cP {
		goto O
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cQ
	if cQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
O:
	if a5 == 0 {
		ac = a3
		ad = a4
		ae = a6
		af = a7
		goto l
	}
	as = a3
	at = a4
	au = a5
	av = a6
	aw = a7
	goto M
e:
	a3 = X
	ar = Y
	a4 = Z
	a5 = aa
	a6 = ab
	a7 = 0
	goto N
P:
	cO = 0
	as = 0
	at = cO
	au = s
	av = 6354
	aw = cO
	goto M
m:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cJ
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e0
	aq = 6367
	e1 = m.G25
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	W = Fn399(m, e2, c+100, -2147483647)
	a = m.M
	if W == cJ {
		e = b
		f = d
		g = aq
		goto a
	}
	cK = 0
	Fn401(m, W, cK, cK)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cL {
		e = b
		f = d
		g = aq
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cM
	if cM != 0 {
		e = b
		f = d
		g = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	e = b
	f = d
	g = aq
	goto a
Q:
	l = b
	n = d
	o = 6365
	p = cI
	goto c
R:
	eU = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eU
	eV = m.G1
	eW = m.G10
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, eV+81690, c+16)
	a = m.M
	cI = i
	goto Q
S:
	eP = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	eQ = m.G1
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, eQ+81690, c)
	a = m.M
	e = b
	f = d
	g = 6365
	goto a
b:
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cH {
		t = b
		j = h
		u = d
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cH + 1
	t = b
	j = h
	u = d
	goto x
n:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	h = ao
	goto b
o:
	aY = m.Env.PyObject_Size(m, d)
	a = m.M
	if aY != -1 {
		goto aE
	}
	e = b
	f = d
	g = 6364
	goto a
D:
	ey = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[8])))
	if b == cb {
		goto o
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eA = m.G17
	if ez != eA {
		goto aF
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eB != 1 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aX = Q & 32
	cc = int32(uint32(Q)>>2) & 7
	if cc == 1 {
		goto aG
	}
	if cc != 2 {
		goto aH
	}
	if aX == 0 {
		goto aI
	}
	if Q&64 != 0 {
		goto aJ
	}
	cd = 28
aK:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(b+cd))))
	R = eC
p:
	if R == 94 {
		goto o
	}
	goto m
q:
	b8 = 0
	D = Fn590(m, I, d, b8)
	a = m.M
	if D != 0 {
		goto aL
	}
	e = b
	f = d
	g = 6362
	goto a
E:
	el = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[9])))
	if b == b1 {
		goto q
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+4))
	en = m.G17
	if em != en {
		goto aM
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eo != 1 {
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aW = O & 32
	b2 = int32(uint32(O)>>2) & 7
	if b2 == 1 {
		goto aN
	}
	if b2 != 2 {
		goto aO
	}
	if aW == 0 {
		goto aP
	}
	if O&64 != 0 {
		goto aQ
	}
	b3 = 28
aR:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(b+b3))))
	P = ep
r:
	if P == 61 {
		goto q
	}
	goto D
s:
	C = Fn590(m, d, I, 0)
	a = m.M
	if C != 0 {
		goto aS
	}
	e = b
	f = d
	g = 6360
	goto a
F:
	d8 = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[10])))
	if b == bS {
		goto s
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ea = m.G17
	if d9 != ea {
		goto aT
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eb != 1 {
		goto E
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aV = L & 32
	bT = int32(uint32(L)>>2) & 7
	if bT == 1 {
		goto aU
	}
	if bT != 2 {
		goto aV
	}
	if aV == 0 {
		goto aW
	}
	if L&64 != 0 {
		goto aX
	}
	bU = 28
aY:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(b+bU))))
	N = ec
t:
	if N == 62 {
		goto s
	}
	goto E
an:
	bR = m.G1
	Fn388(m, bR+51572, 6352, bR+2422)
	a = m.M
	q = 0
	goto j
ap:
	dF = m.Env.PyObject_GetItem(m, k, bn)
	a = m.M
	r = dF
	goto aq
aZ:
	aT = 0
	y = m.Env.PyLong_FromSsize_t(m, bp)
	a = m.M
	if y == aT {
		e = aT
		f = aT
		g = bo
		goto a
	}
	bs = 0
	s = Fn626(m, x, y, bs)
	a = m.M
	if s != 0 {
		goto a0
	}
	bt = 0
	X = bs
	Y = y
	Z = bt
	aa = bt
	ab = 6354
	goto e
ar:
	bo = 6354
	bp = m.Env.PyObject_Size(m, I)
	a = m.M
	if bp != -1 {
		goto aZ
	}
	bq = bo
	goto as
a0:
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto T
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	bw = m.Env.PyObject_Size(m, H)
	a = m.M
	if bw == -1 {
		goto P
	}
	z = m.Env.PyLong_FromSsize_t(m, bw)
	a = m.M
	if z == 0 {
		goto P
	}
	bx = 0
	A = Fn626(m, s, z, bx)
	a = m.M
	if A == 0 {
		X = bx
		Y = z
		Z = 0
		aa = s
		ab = 6354
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		goto U
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	if bz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bA {
		goto V
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bB
	if bB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	bC = 0
	d = Fn572(m, r, A, bC)
	a = m.M
	if d == 0 {
		l = bC
		n = 0
		o = 6354
		p = A
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bD {
		goto W
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bE
	if bE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	bF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dG = m.G9
	dH = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[11])))
	if bF == dG {
		goto a1
	}
	dI = m.G28
	if bF != dI {
		goto a2
	}
a1:
	dJ = Fn782(m, k, bG)
	a = m.M
	b = dJ
a3:
	if b != 0 {
		goto a4
	}
	e = 0
	f = d
	g = 6356
	goto a
a2:
	dK = m.Env.PyObject_GetItem(m, k, bG)
	a = m.M
	b = dK
	goto a3
a4:
	dL = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[12])))
	if b == bH {
		goto G
	}
	dM = m.G5
	if b == dM {
		goto a5
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dO = m.G17
	if dN != dO {
		goto a6
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dP != 1 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aU = J & 32
	bI = int32(uint32(J)>>2) & 7
	if bI == 1 {
		goto a7
	}
	if bI != 2 {
		goto a8
	}
	if aU == 0 {
		goto a9
	}
	if J&64 != 0 {
		goto ba
	}
	bJ = 28
bb:
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(b+bJ))))
	K = dQ
u:
	if K == 60 {
		goto G
	}
	goto F
a5:
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[10])))
	d1 = m.G5
	if d0 == d1 {
		goto s
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[9])))
	d4 = m.G5
	if d3 == d4 {
		goto q
	}
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[8])))
	d7 = m.G5
	if d6 != d7 {
		goto m
	}
	goto o
G:
	bO = 0
	B = Fn590(m, I, H, bO)
	a = m.M
	if B != 0 {
		goto bc
	}
	e = b
	f = d
	g = 6358
	goto a
a6:
	dY = m.Env.PyObject_RichCompare(m, b, bH, int32(2))
	a = m.M
	bN = Fn423(m, dY)
	a = m.M
	if 0 <= bN {
		goto bd
	}
	e = b
	f = d
	g = 6357
	goto a
a8:
	if aU == 0 {
		goto be
	}
	if J&64 != 0 {
		goto bf
	}
	bL = 28
bg:
	bM = b + bL
bh:
	dX = *(*int32)(unsafe.Add(a, uint32(bM)))
	K = dX
	goto u
a9:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(dU))))
	K = dV
	goto u
a7:
	if aU == 0 {
		goto bi
	}
	if J&64 != 0 {
		goto bj
	}
	bK = 28
bk:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b+bK))))
	K = dR
	goto u
ba:
	bJ = 20
	goto bb
bi:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	K = dT
	goto u
bj:
	bK = 20
	goto bk
be:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bM = dW
	goto bh
bf:
	bL = 20
	goto bg
bd:
	if bN == 0 {
		goto F
	}
	goto G
bc:
	ak = Fn590(m, B, d, 0)
	a = m.M
	if ak == 0 {
		X = b
		Y = B
		Z = d
		aa = bO
		ab = 6358
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bP {
		h = ak
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ
	if bQ == 0 {
		ao = ak
		ap = B
		goto n
	}
	h = ak
	goto b
aT:
	ek = m.Env.PyObject_RichCompare(m, b, bS, int32(2))
	a = m.M
	bY = Fn423(m, ek)
	a = m.M
	if 0 <= bY {
		goto bl
	}
	e = b
	f = d
	g = 6359
	goto a
aV:
	if aV == 0 {
		goto bm
	}
	if L&64 != 0 {
		goto bn
	}
	bW = 28
bo:
	bX = b + bW
bp:
	ej = *(*int32)(unsafe.Add(a, uint32(bX)))
	N = ej
	goto t
aW:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(eg))))
	N = eh
	goto t
aU:
	if aV == 0 {
		goto bq
	}
	if L&64 != 0 {
		goto br
	}
	bV = 28
bs:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b+bV))))
	N = ed
	goto t
aX:
	bU = 20
	goto aY
bq:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	N = ef
	goto t
br:
	bV = 20
	goto bs
bm:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bX = ei
	goto bp
bn:
	bW = 20
	goto bo
bl:
	if bY == 0 {
		goto E
	}
	goto s
aS:
	al = Fn590(m, C, H, 0)
	a = m.M
	if al == 0 {
		l = b
		n = d
		o = 6360
		p = C
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		h = al
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 == 0 {
		ao = al
		ap = C
		goto n
	}
	h = al
	goto b
aM:
	ex = m.Env.PyObject_RichCompare(m, b, b1, int32(2))
	a = m.M
	b7 = Fn423(m, ex)
	a = m.M
	if 0 <= b7 {
		goto bt
	}
	e = b
	f = d
	g = 6361
	goto a
aO:
	if aW == 0 {
		goto bu
	}
	if O&64 != 0 {
		goto bv
	}
	b5 = 28
bw:
	b6 = b + b5
bx:
	ew = *(*int32)(unsafe.Add(a, uint32(b6)))
	P = ew
	goto r
aP:
	et = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(et))))
	P = eu
	goto r
aN:
	if aW == 0 {
		goto by
	}
	if O&64 != 0 {
		goto bz
	}
	b4 = 28
bA:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b+b4))))
	P = eq
	goto r
aQ:
	b3 = 20
	goto aR
by:
	er = *(*int32)(unsafe.Add(a, uint32(b)+28))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	P = es
	goto r
bz:
	b4 = 20
	goto bA
bu:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b6 = ev
	goto bx
bv:
	b5 = 20
	goto bw
bt:
	if b7 == 0 {
		goto D
	}
	goto q
aL:
	am = Fn590(m, D, H, 0)
	a = m.M
	if am == 0 {
		X = b
		Y = D
		Z = d
		aa = b8
		ab = 6362
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b9 {
		h = am
		goto b
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ca
	if ca == 0 {
		ao = am
		ap = D
		goto n
	}
	h = am
	goto b
aF:
	eK = m.Env.PyObject_RichCompare(m, b, cb, int32(2))
	a = m.M
	ch = Fn423(m, eK)
	a = m.M
	if 0 <= ch {
		goto bB
	}
	e = b
	f = d
	g = 6363
	goto a
aH:
	if aX == 0 {
		goto bC
	}
	if Q&64 != 0 {
		goto bD
	}
	cf = 28
bE:
	cg = b + cf
bF:
	eJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	R = eJ
	goto p
aI:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(eG))))
	R = eH
	goto p
aG:
	if aX == 0 {
		goto bG
	}
	if Q&64 != 0 {
		goto bH
	}
	ce = 28
bI:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b+ce))))
	R = eD
	goto p
aJ:
	cd = 20
	goto aK
bG:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	R = eF
	goto p
bH:
	ce = 20
	goto bI
bC:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cg = eI
	goto bF
bD:
	cf = 20
	goto bE
bB:
	if ch == 0 {
		goto m
	}
	goto o
aE:
	ci = base.I32_div_s(aY, int32(2))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cj)+56))
	if aZ == 0 {
		goto S
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if eL == 0 {
		goto S
	}
	a0 = 6365
	ck = ci - base.B2i32(aY < ci<<1)
	S = m.Env.PyLong_FromSsize_t(m, ck)
	a = m.M
	if S == 0 {
		e = b
		f = d
		g = a0
		goto a
	}
	cl = m.G5
	T = m.Env.PySlice_New(m, cl, S, cl)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cm {
		goto X
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cn
	if cn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
X:
	if T == 0 {
		e = b
		f = d
		g = a0
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	E = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	if E == 0 {
		e = b
		f = d
		g = a0
		goto a
	}
	cq = 0
	F = Fn590(m, E, I, cq)
	a = m.M
	if F == cq {
		cI = E
		goto Q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cr {
		goto Z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cs
	if cs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	ct = 0
	i = Fn590(m, F, H, ct)
	a = m.M
	if i == 0 {
		X = b
		Y = F
		Z = d
		aa = ct
		ab = 6365
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cu {
		goto aa
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cv
	if cv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cw)+56))
	if a1 == 0 {
		goto R
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if eN == 0 {
		goto R
	}
	a2 = 6365
	U = m.Env.PyLong_FromSsize_t(m, ck)
	a = m.M
	if U == 0 {
		l = b
		n = d
		o = a2
		p = i
		goto c
	}
	cx = m.G5
	V = m.Env.PySlice_New(m, U, cx, cx)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		goto ab
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cz
	if cz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ab:
	if V == 0 {
		l = b
		n = d
		o = a2
		p = i
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	G = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cA {
		goto ac
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cB
	if cB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ac:
	if G == 0 {
		l = b
		n = d
		o = a2
		p = i
		goto c
	}
	cC = 0
	an = Fn590(m, i, G, cC)
	a = m.M
	if an == 0 {
		a3 = b
		ar = G
		a4 = d
		a5 = cC
		a6 = 6365
		a7 = i
		goto N
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto ad
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cF {
		h = an
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cG
	if cG != 0 {
		h = an
		goto b
	}
	ao = an
	ap = G
	goto n
at:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c4 {
		q = j
		goto j
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c5
	if c5 != 0 {
		q = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = j
	goto j
}
func Fn2884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, dr, b, g, ds, dt, au, aS, du, dv, dw, aT, dx, av, dy, N int32
	var aU, aV, dz, dA, dB, aW, k, dC, dD, aw, ax, aX, aY, aZ, a0, a1 int32
	var A, a2, H, dE, dF, O, a3, dG, a4, a5, ay, a6, a7, a8, a9, ba int32
	var P, bb, bc, dH, bd, be, B, dI, bf, bg, dJ, dK, bh, c, bi, dL int32
	var bj, bk, C, az, bl, bm, aA, dM, aB, s, dN, Y, aC, bn, bo, bp int32
	var bq, Q, br, bs, bt, bu, Z, aa, bv, bw, bx, by, bz, bA, aD, bB int32
	var bC, dO, aE, D, dP, bD, aF, bE, aG, bF, dQ, d, e, f, bG, dR int32
	var aH, dS, R, bH, bI, dT, dU, dV, bJ, l, dW, bK, dX, bL, dY, dZ int32
	var i, bM, bN, d0, bO, aI, d1, bP, d2, d3, n, d4, bQ, d5, bR, d6 int32
	var d7, o, bS, bT, d8, bU, aJ, d9, bV, ea, eb, p, bW, ec, ed, ab int32
	var aK, bX, bY, bZ, b0, S, b1, E, b2, ee, t, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, u, cg, ch, ci, cj, aL, ck, cl int32
	var ac, cm, cn, co, cp, cq, cr, cs, ct, aM, ad, cu, cv, ef, eg, aN int32
	var aO, cw, cx, T, U, v, V, cy, cz, cA, cB, cC, cD, eh, cE, ei int32
	var cF, ej, ek, el, cG, em, en, eo, ep, I, cH, cI, cJ, cK, ae, af int32
	var ag, ah, ai, aj, ak, al, am, cL, w, q, J, j, r, x, an, cM int32
	var cN, cO, cP, cQ, cR, cS, ao, cT, cU, cV, eq, er, es, K, et, cW int32
	var eu, ev, ew, cX, ex, ey, ez, eA, h, cY, cZ, c0, c1, eB, eC, eD int32
	var eE, eF, aP, c2, c3, eG, eH, eI, eJ, aQ, c4, ap, c5, c6, c7, c8 int32
	var W, aq, c9, da, eK, aR, eL, eM, db, dc, eN, dd, F, G, X, y int32
	var z, ar, de, df, dg, dh, di, dj, as, dk, dl, at, dm, dn, eO, do int32
	var eP, dp int32
	var dq int64
	L = 0
	dr = m.G0
	b = dr - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ds {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
		dp = L
	}
al:
	m.G0 = b + 32
	return dp
D:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dp = eP
	goto al
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto D
b:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ar == 0 {
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < de {
		goto i
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = df
	if df != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
i:
	if y == 0 {
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dg {
		goto j
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dh
	if dh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	if z == 0 {
		goto k
	}
	di = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < di {
		goto k
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dj
	if dj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if as == 0 {
		goto l
	}
	dk = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dk {
		goto l
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dl
	if dl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
l:
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if at == 0 {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dm {
		goto m
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dn
	if dn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
m:
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eO == 0 {
		goto f
	}
	Fn2880(m, 0)
	a = m.M
	do = m.G1
	Fn2373(m, do+73128, X, do+2299)
	a = m.M
	goto f
a:
	X = F
	y = 0
	z = G
	goto b
c:
	dd = 0
	X = 118
	y = dd
	z = dd
	goto b
d:
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < dc {
		goto f
	}
	eN = m.G5
	*(*int32)(unsafe.Add(a, uint32(eN))) = dc + 1
	goto f
e:
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if an == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cO
	if w == cO {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cP {
		goto o
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cQ
	if cQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	if x == 0 {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cR {
		goto p
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cS
	if cS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ao == 0 {
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cT {
		goto q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cU
	if cU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
q:
	cV = m.G1
	Fn2373(m, cV+73056, 119, cV+2299)
	a = m.M
	Fn2882(m, l1, b+24, b+20, b+16)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = er
	es = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = es
	K = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if K == 0 {
		goto r
	}
	et = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(et)+64))
	if cW != 0 {
		goto am
	}
	eu = m.Env.PyObject_Call(m, j, K, int32(0))
	a = m.M
	h = eu
E:
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cY {
		goto F
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ
	if cZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	c0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c0 {
		goto G
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c1
	if c1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	if h == 0 {
		goto r
	}
	eB = m.G31
	if h == eB {
		goto H
	}
	eC = m.G30
	if h == eC {
		goto H
	}
	eD = m.G5
	if h != eD {
		goto an
	}
H:
	eE = m.G31
	aP = base.B2i32(h == eE)
ao:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c2 {
		goto I
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c3
	if c3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	if aP < 0 {
		goto r
	}
	if aP != 0 {
		goto ap
	}
	eG = m.Env.PyThreadState_Get(m)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn2403(m, eG, eH, eI, eJ)
	a = m.M
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
r:
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = J
	if ap == 0 {
		goto s
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c5 {
		goto s
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c6
	if c6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	if q == 0 {
		goto t
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c7 {
		goto t
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c8
	if c8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	W = 0
	aq = 118
	if r == W {
		F = aq
		G = W
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c9 {
		F = aq
		G = W
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	if da != 0 {
		F = aq
		G = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	X = aq
	y = 0
	z = W
	goto b
g:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cL
	w = ai
	q = aj
	J = ak
	j = al
	r = am
	x = cL
	goto e
h:
	ai = 0
	aj = ae
	ak = af
	al = ag
	am = ah
	goto g
J:
	if T == 0 {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cy {
		goto u
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cz
	if cz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
u:
	if U == 0 {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cA {
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	if V == 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	if v == 0 {
		goto d
	}
	eh = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[13])))
	ei = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(ei)+64))
	if cF != 0 {
		goto aq
	}
	ej = m.Env.PyObject_Call(m, v, cE, int32(0))
	a = m.M
	I = ej
K:
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto L
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	if I == 0 {
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cJ {
		goto d
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cK
	if cK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
x:
	aN = 0
	aO = 118
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		F = aO
		G = aN
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		F = aO
		G = aN
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	X = aO
	y = 0
	z = aN
	goto b
ar:
	ef = m.G4
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.Env.PyErr_SetObject(m, eg, bk)
	a = m.M
	goto x
M:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cu {
		w = p
		q = d
		J = e
		j = c
		r = f
		x = ad
		goto e
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cv
	if cv != 0 {
		w = p
		q = d
		J = e
		j = c
		r = f
		x = ad
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	w = p
	q = d
	J = e
	j = c
	r = f
	x = ad
	goto e
as:
	if u == 0 {
		goto y
	}
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		goto y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM
	w = aM
	q = d
	J = e
	j = c
	r = f
	x = aM
	goto e
ak:
	co = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dq = 0
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = dq
	cq = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = dq
	if l2 == 0 {
		ae = co
		af = cr
		ag = cp
		ah = cq
		goto h
	}
	T = co
	U = cr
	v = cp
	V = cq
	goto J
aj:
	dt = m.G5
	if l2 == dt {
		goto at
	}
	au = 0
	aS = 117
	if l2 == au {
		F = aS
		G = au
		goto a
	}
	du = m.G1
	dv = m.G10
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	m.Env.PyErr_SetString(m, dw, du+78268)
	a = m.M
	F = aS
	G = au
	goto a
at:
	aT = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[14])))
	av = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[15])))
	dy = *(*int32)(unsafe.Add(a, uint32(av)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dx, av, dy)
	a = m.M
	if N == 0 {
		goto au
	}
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aU {
		k = N
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aU + 1
	k = N
N:
	dC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dD = m.G43
	if dC == dD {
		goto av
	}
	a1 = b + 8
	A = 0
	a2 = -2147483648
	H = k
aw:
	dE = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	dF = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	if O != 0 {
		goto ax
	}
	bb = A
	bc = H
ay:
	X = 118
	y = bb
	z = bc
	goto b
au:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto az
	}
	dz = m.G11
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, aV, dA)
	a = m.M
	if dB == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aW = Fn2376(m, av)
	a = m.M
	if aW == 0 {
		goto c
	}
	k = aW
	goto N
av:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aX {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aX + 1
aA:
	aY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aY {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aY + 1
aB:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto O
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	a1 = b + 4
	A = ax
	a2 = 1
	H = aw
	goto aw
aC:
	dH = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[17])))
	B = m.Env.X_PyType_Lookup(m, bd, be)
	a = m.M
	if B == 0 {
		goto aD
	}
	dI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dI)+136))
	if bf != 0 {
		goto aE
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		c = B
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bg + 1
	c = B
P:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi
	dL = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[18])))
	C = m.Env.X_PyType_Lookup(m, bj, bk)
	a = m.M
	if C == bi {
		goto ar
	}
	az = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(az)+136))
	if bl != 0 {
		goto aF
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		aB = az
		s = C
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bm + 1
	aB = az
	s = C
Q:
	dN = m.G43
	if aB == dN {
		goto aG
	}
	Q = s
	br = b + 8
	bs = 0
	bt = -2147483648
aH:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	Z = Fn2369(m, Q, br, bt)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aa == bu {
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bv {
		goto z
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw
	if bw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bx {
		goto R
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = by
	if by != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	if Z == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bz {
		goto S
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bA
	if bA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bB {
		goto T
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bC
	if bC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aE = dO
aI:
	D = *(*int32)(unsafe.Add(a, uint32(aE)))
	if D == 0 {
		goto aJ
	}
	dP = m.G5
	if D != dP {
		goto aK
	}
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if bD != 0 {
		aE = bD
		goto aI
	}
	aF = 0
	d = aF
	e = aF
	f = aF
aL:
	bG = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[14])))
	aH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[19])))
	dS = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aH, dS)
	a = m.M
	if R == 0 {
		goto aM
	}
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bH {
		l = R
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bH + 1
	l = R
U:
	dW = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[20])))
	dX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bL == 0 {
		goto aN
	}
	dY = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, l, bK)
	a = m.M
	i = dY
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		ai = l
		aj = d
		ak = e
		al = c
		am = f
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto V
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	d0 = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[21])))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bP == 0 {
		goto aP
	}
	d2 = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, aI, bO)
	a = m.M
	n = d2
aQ:
	if n == 0 {
		ae = d
		af = e
		ag = c
		ah = f
		goto h
	}
	d4 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[22])))
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bR == 0 {
		goto aR
	}
	d6 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, n, bQ)
	a = m.M
	o = d6
aS:
	if o == 0 {
		ai = n
		aj = d
		ak = e
		al = c
		am = f
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto W
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	d8 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[23])))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bV == 0 {
		goto aT
	}
	ea = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, aJ, bU)
	a = m.M
	p = ea
aU:
	bW = 0
	if p == bW {
		ad = bW
		goto M
	}
	ec = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ed = m.G43
	if ec == ed {
		goto aV
	}
	S = i
	b1 = b + 8
	E = 0
	b2 = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	ee = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if t == 0 {
		ad = E
		goto M
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b3 + 1
aX:
	b4 = m.Env.PyObject_Vectorcall(m, S, b1, b2, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b4
	if E == 0 {
		goto A
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		goto A
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b6
	if b6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
A:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b9 {
		goto Y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ca
	if ca != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto Z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cc
	if cc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cd {
		goto aa
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ce
	if ce != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cf
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if b4 == cf {
		goto as
	}
	cg = Fn2879(m, l0, u, b+28)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ch {
		goto ab
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ci
	if ci != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cj
	if cg == 1 {
		goto aY
	}
	if cg != 0 {
		ai = cj
		aj = d
		ak = e
		al = c
		am = f
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ck {
		goto ac
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cl
	if cl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	T = d
	U = e
	v = c
	V = f
	goto J
ax:
	a3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a3 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a3 + 1
aZ:
	dG = m.Env.PyObject_Vectorcall(m, H, a1, a2, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dG
	if A == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a6 {
		goto ad
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7
	if a7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ad:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto ae
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P != 0 {
		goto aC
	}
	bb = 0
	bc = a8
	goto ay
aE:
	bh = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, B, P, bd)
	a = m.M
	if bh == 0 {
		goto c
	}
	c = bh
	goto P
aD:
	dJ = m.G4
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	m.Env.PyErr_SetObject(m, dK, be)
	a = m.M
	goto c
aF:
	aA = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, C, P, bj)
	a = m.M
	if aA == 0 {
		goto x
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = dM
	s = aA
	goto Q
aG:
	Y = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	aC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bn {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bn + 1
a0:
	bo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bo {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bo + 1
a1:
	bp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bp {
		goto af
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bq
	if bq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
af:
	Q = aC
	br = b + 4
	bs = Y
	bt = 1
	goto aH
aK:
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bE {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bE + 1
a2:
	aG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bF {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bF + 1
a3:
	dQ = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	d = aG
	e = D
	f = dQ
	goto aL
aM:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto a4
	}
	dT = m.G11
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, bI, dU)
	a = m.M
	if dV == 0 {
		ae = d
		af = e
		ag = c
		ah = f
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	bJ = Fn2376(m, aH)
	a = m.M
	if bJ == 0 {
		ae = d
		af = e
		ag = c
		ah = f
		goto h
	}
	l = bJ
	goto U
aN:
	dZ = m.Env.PyObject_GetAttr(m, l, bK)
	a = m.M
	i = dZ
	goto aO
aP:
	d3 = m.Env.PyObject_GetAttr(m, aI, bO)
	a = m.M
	n = d3
	goto aQ
aR:
	d7 = m.Env.PyObject_GetAttr(m, n, bQ)
	a = m.M
	o = d7
	goto aS
aT:
	eb = m.Env.PyObject_GetAttr(m, aJ, bU)
	a = m.M
	p = eb
	goto aU
aV:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bX {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bX + 1
a5:
	bY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bY {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bY + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto ag
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	S = ab
	b1 = b + 4
	E = aK
	b2 = 2
	goto aW
aY:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cm {
		goto C
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cn
	if cn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto D
aq:
	ek = m.G1
	el = m.Env.Py_EnterRecursiveCall(m, ek+19374)
	a = m.M
	if el != 0 {
		goto ah
	}
	cG = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, v, cE, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cG != 0 {
		I = cG
		goto K
	}
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em != 0 {
		goto ah
	}
	en = m.G1
	eo = m.G12
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	m.Env.PyErr_SetString(m, ep, en+55649)
	a = m.M
ah:
	I = 0
	goto K
ap:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2278(m, eK)
	a = m.M
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	eL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn2278(m, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR
	eM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn2278(m, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	Fn2886(m, l1, q, J, r)
	a = m.M
	goto d
am:
	ev = m.G1
	ew = m.Env.Py_EnterRecursiveCall(m, ev+19374)
	a = m.M
	if ew != 0 {
		goto ai
	}
	cX = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, j, K, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cX != 0 {
		h = cX
		goto E
	}
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex != 0 {
		goto ai
	}
	ey = m.G1
	ez = m.G12
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	m.Env.PyErr_SetString(m, eA, ey+55649)
	a = m.M
ai:
	h = 0
	goto E
an:
	eF = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aP = eF
	goto ao
}
func Fn7510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, c8, b, g, c9, da, aR, db, dc, dd, de, q, df, s, aS, dg int32
	var aq, dh, aT, r, di, dj, dk, dl, dm, Z, aU, aV, dn, H, ar, aW int32
	var as, aX, aY, aZ, a0, I, a1, at, au, av, do, dp, aw, a2, dq, dr int32
	var J, a3, a4, a5, a6, ds, dt, K, a7, aa, a8, du, a9, ax, dv, ba int32
	var dw, dx, j, dy, dz, dA, dB, bb, bc, bd, be, bf, ab, dC, dD, L int32
	var ay, bg, bh, dE, bi, az, dF, bj, dG, dH, k, dI, dJ, dK, dL, bk int32
	var bl, bm, bn, bo, N, dM, ac, dN, bp, dO, dP, o, O, bq, aA, dQ int32
	var dR, br, P, dS, Q, bs, bt, bu, bv, dT, bw, bx, by, dU, bz, aB int32
	var dV, bA, dW, dX, p, bB, aC, dY, dZ, bC, bD, R, bE, d0, d1, bF int32
	var bG, bH, bI, aD, bJ, d2, bK, d3, bL, d4, d5, t, bM, d6, aE, d7 int32
	var S, bN, bO, d8, d9, ea, bP, u, bQ, bR, bS, bT, bU, eb, bV, aF int32
	var ec, bW, ed, ee, l, aG, bX, ef, eg, eh, T, bY, aH, bZ, b0, b1 int32
	var b2, b3, b4, ad, b5, b6, ei, ej, ek, el, em, b7, b8, en, eo, ep int32
	var eq, er, aI, aJ, aK, i, ae, aL, es, b9, aM, et, ca, eu, ev, n int32
	var aN, cb, cc, ew, ex, U, cd, aO, ce, cf, cg, ch, ci, cj, ck, ey int32
	var af, cl, cm, ag, cn, co, ez, eA, eB, eC, cp, cq, cr, cs, ct, cu int32
	var eD, eE, eF, cv, cw, x, eG, cx, cy, cz, eH, cA, aP, eI, cB, eJ int32
	var eK, h, cC, cD, cE, eL, eM, eN, cF, cG, V, cH, eO, eP, ah, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, eQ, eR, eS, cS, ai, cT, eT int32
	var eU, eV, cU, eW, cV, y, z, A, B, W, C, D, cW, cX, cY, cZ int32
	var E, F, aj, ak, al, am, an, c0, c1, c2, eX, eY, ao, eZ, e0, X int32
	var aQ, c3, c4, c, e, d, f, e1, c5, v, w, ap, e2, c6, c7 int32
	var G float64
	_, _, _, _, _, _ = em, er, eF, eN, eS, eV
	Y = 0
	c8 = m.G0
	b = c8 - 96
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c9 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	default:
		c6 = b
		c7 = Y
	}
Z:
	m.G0 = c6 + 96
	return c7
i:
	e2 = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	c6 = ap
	c7 = e2
	goto Z
c:
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = -1
	Fn7386(m, v)
	a = m.M
	ap = w
	goto i
a:
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if e1 == 0 {
		v = c
		w = d
		goto c
	}
	c5 = m.G1
	Fn7503(m)
	a = m.M
	Fn7375(m, c5+69330, f, c5+2679)
	a = m.M
	v = c
	w = d
	goto c
e:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c2
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eY
	ao = 69
	eZ = m.G25
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	X = Fn7372(m, e0, b+88, -2147483647)
	a = m.M
	if X == c2 {
		c = l0
		e = l1
		d = b
		f = ao
		goto a
	}
	aQ = 0
	Fn7407(m, X, aQ, aQ, aQ)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c3 {
		c = l0
		e = l1
		d = b
		f = ao
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c4
	if c4 != 0 {
		c = l0
		e = l1
		d = b
		f = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	c = l0
	e = l1
	d = b
	f = ao
	goto a
t:
	c0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c0 {
		c = aj
		e = ak
		d = am
		f = an
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c1
	if c1 != 0 {
		c = aj
		e = ak
		d = am
		f = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	c = aj
	e = ak
	d = am
	f = an
	goto a
f:
	if E == 0 {
		c = l0
		e = l1
		d = b
		f = F
		goto a
	}
	aj = l0
	ak = l1
	al = E
	am = b
	an = F
	goto t
j:
	cW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cW {
		goto u
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cX
	if cX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	if D == 0 {
		E = B
		F = C
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cY {
		E = B
		F = C
		goto f
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cZ
	if cZ != 0 {
		E = B
		F = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	E = B
	F = C
	goto f
d:
	B = 0
	W = y
	C = z
	D = A
	goto j
v:
	y = t
	z = 78
	A = 0
	goto d
k:
	i = aI
	ae = aJ
	aL = aK
l:
	switch ae {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	if ag == 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cn {
		goto m
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = co
	if co != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
m:
	ez = m.G31
	if i == ez {
		goto w
	}
	eA = m.G30
	if i == eA {
		goto w
	}
	eB = m.G5
	if i != eB {
		goto ac
	}
w:
	eC = m.G31
	cq = base.B2i32(i == eC)
ad:
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cr {
		goto x
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cs
	if cs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if cq == 0 {
		goto ae
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ct != 0 {
		goto af
	}
	cu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cu + 58272
	eD = m.G27
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, cu+11168, b)
	a = m.M
	c = l0
	e = l1
	d = b
	f = 87
	goto a
b:
	du = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[26])))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if ba == 0 {
		goto ag
	}
	dw = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, ax, a9)
	a = m.M
	j = dw
ah:
	if j != 0 {
		goto ai
	}
	c = l0
	e = l1
	d = b
	f = 71
	goto a
y:
	if a8 != 0 {
		goto e
	}
	goto b
g:
	a8 = int32(uint32(aa) >> 31)
	goto y
n:
	if K == 0 {
		goto b
	}
	if H&2 != 0 {
		goto aj
	}
	a7 = K
ak:
	aa = a7
	goto g
al:
	aI = l2
	aJ = 2
	aK = Y
	goto k
am:
	ds = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(q)+12))
	K = ds - dt
	goto n
Y:
	if l2 != 0 {
		goto an
	}
	c = l0
	e = l1
	d = b
	f = 84
	goto a
X:
	if l2 != 0 {
		goto ao
	}
	c = l0
	e = l1
	d = b
	f = 79
	goto a
W:
	da = m.G5
	if l2 == da {
		goto ap
	}
	aR = 67
	if l2 == 0 {
		c = l0
		e = l1
		d = b
		f = aR
		goto a
	}
	db = m.G1
	dc = m.G10
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	m.Env.PyErr_SetString(m, dd, db+78268)
	a = m.M
	c = l0
	e = l1
	d = b
	f = aR
	goto a
ap:
	de = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[27])))
	df = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if q == df {
		goto z
	}
	if s == q {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dg = m.G35
	if aS != dg {
		goto aq
	}
	G = *(*float64)(unsafe.Add(a, uint32(s)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 15 < uint32(aq) {
		goto ar
	}
	dh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if base.F64_lt(G, base.F64_convert_i32_s(dh*(1-aq&3))) == 0 {
		goto b
	}
	goto e
h:
	if 0 <= J {
		a8 = J
		goto y
	}
	c = l0
	e = l1
	d = b
	f = 68
	goto a
z:
	dq = m.Env.PyObject_RichCompare(m, s, q, int32(0))
	a = m.M
	dr = Fn7367(m, dq)
	a = m.M
	J = dr
	goto h
aq:
	dn = m.G36
	if aS != dn {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if H != ar {
		goto as
	}
	I = int32(uint32(H) >> 3)
at:
	if I == 0 {
		goto b
	}
	if I == 1 {
		goto am
	}
	a1 = I<<2 + 8
	at = I
	au = s + a1
	av = q + a1
au:
	do = *(*int32)(unsafe.Add(a, uint32(au)))
	dp = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = do - dp
	if uint32(at) < 2 {
		K = aw
		goto n
	}
	a2 = -4
	if aw == 0 {
		at = at + -1
		au = au + a2
		av = av + a2
		goto au
	}
	K = aw
	goto n
ar:
	if uint64(base.I64_reinterpret_f64(G)<<1) < 18437736874454810624 {
		goto av
	}
	if base.F64_lt(G, float64(0)) != 0 {
		goto e
	}
	goto b
av:
	aT = aq & 3
	if base.F64_ge(G, float64(0)) == 0 {
		goto aw
	}
	if 1 < uint32(aT) {
		goto b
	}
	if base.F64_lt(G, float64(1.073741824e+09)) != 0 {
		goto e
	}
ax:
	r = m.Env.PyObject_RichCompare(m, s, q, int32(0))
	a = m.M
	if r != 0 {
		goto ay
	}
	c = l0
	e = l1
	d = b
	f = 68
	goto a
aw:
	if aT == 0 {
		goto e
	}
	if base.F64_gt(G, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto ax
ay:
	di = m.G31
	if r == di {
		goto A
	}
	dj = m.G30
	if r == dj {
		goto A
	}
	dk = m.G5
	if r != dk {
		goto az
	}
A:
	dl = m.G31
	Z = base.B2i32(r == dl)
aA:
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		J = Z
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		J = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	J = Z
	goto h
az:
	dm = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	Z = dm
	goto aA
as:
	aW = 3
	as = H & aW
	aX = ar & aW
	if !(uint32(as) <= uint32(aX)) {
		aa = -1
		goto g
	}
	if !(uint32(aX) <= uint32(as)) {
		aa = 1
		goto g
	}
	aY = 3
	aZ = int32(uint32(H) >> (uint(aY) % 32))
	a0 = (aZ - int32(uint32(ar)>>(uint(aY)%32))) * (1 - as)
	if a0 != 0 {
		aa = a0
		goto g
	}
	I = aZ
	goto at
ao:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a3 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l2
	v = l0
	w = b
	goto c
an:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a4 {
		goto al
	}
	a5 = 1
	a6 = a4 + a5
	*(*int32)(unsafe.Add(a, uint32(l2))) = a6
	aI = l2
	aJ = a5
	aK = a6
	goto k
aj:
	a7 = 0 - K
	goto ak
ag:
	dx = m.Env.PyObject_GetAttr(m, ax, a9)
	a = m.M
	j = dx
	goto ah
ai:
	dy = m.G31
	if j == dy {
		goto B
	}
	dz = m.G30
	if j == dz {
		goto B
	}
	dA = m.G5
	if j != dA {
		goto aC
	}
B:
	dB = m.G31
	bd = base.B2i32(j == dB)
aD:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if bd == 0 {
		goto aE
	}
	ab = 72
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[28])))
	L = Fn7366(m, dD)
	a = m.M
	if L == 0 {
		c = l0
		e = l1
		d = b
		f = ab
		goto a
	}
	ay = 0
	Fn7407(m, L, ay, ay, ay)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		c = l0
		e = l1
		d = b
		f = ab
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		c = l0
		e = l1
		d = b
		f = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	c = l0
	e = l1
	d = b
	f = ab
	goto a
aC:
	bb = 0
	bc = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bb <= bc {
		bd = bc
		goto aD
	}
	y = j
	z = 71
	A = bb
	goto d
aE:
	dE = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[29])))
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(az)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bj == 0 {
		goto aF
	}
	dG = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, az, bi)
	a = m.M
	k = dG
aG:
	if k != 0 {
		goto aH
	}
	c = l0
	e = l1
	d = b
	f = 74
	goto a
aF:
	dH = m.Env.PyObject_GetAttr(m, az, bi)
	a = m.M
	k = dH
	goto aG
aH:
	dI = m.G31
	if k == dI {
		goto D
	}
	dJ = m.G30
	if k == dJ {
		goto D
	}
	dK = m.G5
	if k != dK {
		goto aI
	}
D:
	dL = m.G31
	bm = base.B2i32(k == dL)
aJ:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	N = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bm == 0 {
		goto aK
	}
	dN = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[29])))
	if ac == 0 {
		goto aL
	}
	dO = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, N, bp)
	a = m.M
	o = dO
aM:
	O = 75
	if o == 0 {
		c = l0
		e = l1
		d = b
		f = O
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bq)+56))
	if aA == 0 {
		goto F
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if dQ == 0 {
		goto F
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	br = m.G5
	P = m.Env.PySlice_New(m, br, dR, br)
	a = m.M
	if P == 0 {
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	Q = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, o, P)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	if Q == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	dT = m.G37
	bw = Fn7372(m, dT, b+88, -2147483647)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	if bw == 0 {
		c = l0
		e = l1
		d = b
		f = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bw
	dU = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[29])))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bA == 0 {
		goto aN
	}
	dW = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, aB, bz)
	a = m.M
	p = dW
aO:
	if p != 0 {
		goto aP
	}
	c = l0
	e = l1
	d = b
	f = 76
	goto a
aI:
	bk = 0
	bl = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bk <= bl {
		bm = bl
		goto aJ
	}
	y = k
	z = 74
	A = bk
	goto d
aQ:
	aI = u
	aJ = 0
	aK = Y
	goto k
J:
	en = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = en
	eo = m.G1
	ep = m.G10
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, eo+49892, b+80)
	a = m.M
	y = p
	z = 76
	A = 0
	goto d
o:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b7 {
		c = l0
		e = l1
		d = b
		f = O
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	if b8 != 0 {
		c = l0
		e = l1
		d = b
		f = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = l0
	e = l1
	d = b
	f = O
	goto a
F:
	ei = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ei
	ej = m.G1
	ek = m.G10
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, ej+81690, b+64)
	a = m.M
	goto o
aK:
	d3 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[30])))
	if ac == 0 {
		goto aR
	}
	d4 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, N, bL)
	a = m.M
	t = d4
aS:
	if t != 0 {
		goto aT
	}
	c = l0
	e = l1
	d = b
	f = 78
	goto a
aL:
	dP = m.Env.PyObject_GetAttr(m, N, bp)
	a = m.M
	o = dP
	goto aM
aN:
	dX = m.Env.PyObject_GetAttr(m, aB, bz)
	a = m.M
	p = dX
	goto aO
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bB)+56))
	if aC == 0 {
		goto J
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if dY == 0 {
		goto J
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bC = 76
	bD = m.G5
	R = m.Env.PySlice_New(m, bD, dZ, bD)
	a = m.M
	if R == 0 {
		y = p
		z = bC
		A = 0
		goto d
	}
	bE = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	d1 = m.T0[d0].(func(*base.Module, int32, int32, int32) int32)(m, p, R, bE)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	if d1 < 0 {
		y = p
		z = bC
		A = bE
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bJ {
		bK = aD
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bJ + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bK = d2
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK
	v = l0
	w = b
	goto c
aR:
	d5 = m.Env.PyObject_GetAttr(m, N, bL)
	a = m.M
	t = d5
	goto aS
aT:
	bM = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[31])))
	aE = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[32])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aE, d7)
	a = m.M
	if S == 0 {
		goto aV
	}
	bN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bN {
		u = S
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bN + 1
	u = S
M:
	bQ = m.Env.PyObject_IsInstance(m, t, u)
	a = m.M
	if bQ != -1 {
		goto aW
	}
	B = u
	W = t
	C = 78
	D = 0
	goto j
aV:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aX
	}
	d8 = m.G11
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bO, d9)
	a = m.M
	if ea == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bP = Fn7378(m, aE)
	a = m.M
	if bP == 0 {
		goto v
	}
	u = bP
	goto M
aW:
	bR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bR {
		goto N
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bS
	if bS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto O
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	if bU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	if bQ == 0 {
		goto aQ
	}
	eb = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[30])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bW == 0 {
		goto aY
	}
	ed = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, aF, bV)
	a = m.M
	l = ed
aZ:
	aG = 79
	if l == 0 {
		c = l0
		e = l1
		d = b
		f = aG
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bX {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bX + 1
a0:
	ef = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ef
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	T = m.Env.PyObject_VectorcallMethod(m, eh, b+84, int32(-2147483646), int32(0))
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bY {
		goto p
	}
	aH = bY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		b0 = aH
		goto a1
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto p
	}
	b0 = bZ
a1:
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b1
	if b1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if T == 0 {
		c = l0
		e = l1
		d = b
		f = aG
		goto a
	}
	b2 = Fn7502(m, l0, T, b+92)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b3 {
		goto P
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	if b2 == 1 {
		goto a2
	}
	if b2 != 0 {
		c = l0
		e = l1
		d = b
		f = aG
		goto a
	}
	v = l0
	w = b
	goto c
aY:
	ee = m.Env.PyObject_GetAttr(m, aF, bV)
	a = m.M
	l = ee
	goto aZ
a2:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b5 {
		goto q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b6
	if b6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ap = b
	goto i
a3:
	i = ck
	ae = 1
	aL = ey
	goto l
ab:
	if 1073741823 < aL {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + 1
a4:
	ae = 2
	goto l
aa:
	es = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[30])))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	et = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if ca == 0 {
		goto a5
	}
	eu = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, aM, b9)
	a = m.M
	n = eu
a6:
	aN = 84
	if n == 0 {
		c = l0
		e = l1
		d = b
		f = aN
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cb {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cb + 1
a7:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cc
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	U = m.Env.PyObject_VectorcallMethod(m, ex, b+84, int32(-2147483647), cc)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cd {
		goto r
	}
	aO = cd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		cf = aO
		goto a8
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto r
	}
	cf = ce
a8:
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if U == 0 {
		c = l0
		e = l1
		d = b
		f = aN
		goto a
	}
	ch = Fn7502(m, l0, U, b+92)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ci {
		goto Q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cj
	if cj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Q:
	if ch == 1 {
		goto a9
	}
	if ch != 0 {
		c = l0
		e = l1
		d = b
		f = aN
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(ck)))
	goto a3
a5:
	ev = m.Env.PyObject_GetAttr(m, aM, b9)
	a = m.M
	n = ev
	goto a6
a9:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ap = b
	goto i
ae:
	ae = 0
	goto l
af:
	cv = 87
	cw = m.Env.PyObject_Size(m, ct)
	a = m.M
	if cw == -1 {
		c = l0
		e = l1
		d = b
		f = cv
		goto a
	}
	x = m.Env.PyLong_FromSsize_t(m, cw)
	a = m.M
	if x == 0 {
		c = l0
		e = l1
		d = b
		f = cv
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cx = Fn7511(m, x, eG)
	a = m.M
	if 0 <= cx {
		goto ba
	}
	aj = l0
	ak = l1
	al = x
	am = b
	an = 87
	goto t
bb:
	E = i
	F = 84
	goto f
ac:
	cp = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cp < 0 {
		goto bb
	}
	cq = cp
	goto ad
ba:
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cy {
		goto R
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cz
	if cz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	if cx == 0 {
		goto bc
	}
	eH = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[29])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if cB == 0 {
		goto bd
	}
	eJ = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, aP, cA)
	a = m.M
	h = eJ
be:
	if h != 0 {
		goto bf
	}
	c = l0
	e = l1
	d = b
	f = 89
	goto a
bc:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ai != 0 {
		goto bg
	}
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cT + 58272
	eT = m.G27
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, cT+11168, b+16)
	a = m.M
	c = l0
	e = l1
	d = b
	f = 92
	goto a
bd:
	eK = m.Env.PyObject_GetAttr(m, aP, cA)
	a = m.M
	h = eK
	goto be
bf:
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cC + 1
bh:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cD != 0 {
		goto bi
	}
	cE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cE + 58272
	eL = m.G27
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, cE+11168, b+32)
	a = m.M
	cH = 0
bj:
	B = cH
	W = h
	C = 89
	D = h
	goto j
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	ah = m.Env.PyObject_VectorcallMethod(m, eP, b+84, int32(-2147483646), int32(0))
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cI {
		goto S
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cJ
	if cJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	cK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cK {
		goto T
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cL
	if cL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		goto U
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cN
	if cN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	if ah != 0 {
		goto bl
	}
	c = l0
	e = l1
	d = b
	f = 89
	goto a
bi:
	cF = 0
	cG = g + 12
	V = Fn7512(m, cD, cG, cF)
	a = m.M
	if V != 0 {
		goto bk
	}
	cH = cF
	goto bj
bl:
	cO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cO {
		goto V
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cP
	if cP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cQ == 0 {
		cR = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = cR + 58272
		eQ = m.G27
		eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
		eS = m.Env.PyErr_Format(m, eR, cR+11168, b+48)
		a = m.M
		c = l0
		e = l1
		d = b
		f = 90
		goto a
	}
	cS = Fn7512(m, cQ, 0, cG)
	a = m.M
	if cS == 0 {
		c = l0
		e = l1
		d = b
		f = 90
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cS
	Fn7350(m, 0)
	a = m.M
	v = l0
	w = b
	goto c
bg:
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cU {
		cV = ai
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cU + 1
	eW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cV = eW
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cV
	Fn7350(m, 0)
	a = m.M
	v = l0
	w = b
	goto c
}
func Fn9297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cX, b, r, cY, V, W, aD, X, aE, Y, aF, Z, aG, aa, aH, ab int32
	var aI, ac, aJ, ad, aK, ae, cZ, c0, aL, c1, aM, c2, aN, g, c3, af int32
	var c4, ag, c5, ah, c6, ai, c7, aj, c8, ak, c9, z, aO, al, am, aP int32
	var an, aQ, ao, aR, ap, aS, aq, aT, ar, aU, as, aV, da, aW, db, aX int32
	var s, dc, aY, aZ, dd, de, df, e, dg, a0, a1, a2, a3, a4, a5, a6 int32
	var c, dh, a7, di, dj, a8, a9, dk, ba, dl, bb, dm, dn, bc, bd, do int32
	var at, dp, t, be, bf, dq, dr, ds, bg, f, dt, bh, du, bi, dv, dw int32
	var h, A, bj, dx, dy, au, av, bk, bl, bm, bn, bo, u, p, bp, aw int32
	var k, bq, br, bs, bt, dz, bu, dA, bv, dB, dC, bw, bx, by, l, dD int32
	var bz, dE, bA, dF, dG, bB, bC, bD, dH, bE, dI, bF, dJ, dK, bG, dL int32
	var bH, dM, bI, dN, dO, bJ, dP, bK, dQ, bL, dR, dS, bM, dT, bN, dU int32
	var bO, dV, dW, bP, dX, bQ, dY, bR, dZ, d0, bS, d1, bT, d2, bU, d3 int32
	var d4, d5, d6, bV, d7, bW, d8, bX, d9, ea, eb, ec, bY, ax, ed, ee int32
	var i, ef, bZ, eg, b0, eh, ei, j, B, b1, ej, ek, ay, az, b2, b3 int32
	var b4, b5, b6, v, aA, b7, b8, n, b9, ca, el, cb, em, cc, en, eo int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, w, x, cn, co, aB, aC int32
	var d, cp, q, C, cq, cr, D, cs, ct, E, cu, cv, F, cw, cx, G int32
	var cy, cz, H, cA, cB, I, cC, cD, J, cE, cF, o, K, ep, eq, er int32
	var L, cG, cH, N, cI, cJ, O, cK, cL, P, cM, cN, Q, cO, cP, R int32
	var cQ, cR, S, cS, cT, T, cU, cV, cW, y int32
	var U, es, et, eu, ev int64
	_, _, _ = dc, df, er
	cX = m.G0
	b = cX - 144
	m.G0 = b
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	r = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cY
	es = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = es
	et = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	if l3 == 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto f
	}
	if V == 0 {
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
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 30434
	dc = base.B2i32(l2 < 7)
	if l2 < 7 {
		goto V
	}
	aY = s + 6331
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 7 {
		goto X
	}
	aZ = 8
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	dd = m.G10
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, s+123345, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if N == 0 {
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cI {
		goto g
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cJ
	if cJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if O == 0 {
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cK {
		goto h
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cL
	if cL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if P == 0 {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cM {
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cN
	if cN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if Q == 0 {
		goto j
	}
	cO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cO {
		goto j
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cP
	if cP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if R == 0 {
		goto k
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cQ {
		goto k
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cR
	if cR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if S == 0 {
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cS {
		goto l
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cT
	if cT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if T == 0 {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cU {
		goto m
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cV
	if cV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	cW = m.G1
	Fn8947(m, cW+100214, 279, cW+967)
	a = m.M
	y = 0
e:
	m.G0 = b + 144
	return y
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cG {
		goto d
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cH
	if cH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 7
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 30434
	ep = m.G10
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, K+123345, b+32)
	a = m.M
	goto f
b:
	dg = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[40])))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dh)+76))
	if a7 == 0 {
		goto Z
	}
	di = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, a6)
	a = m.M
	a8 = di
aa:
	a9 = 0
	if a9 <= a8 {
		goto ab
	}
	d = 281
a:
	cp = m.G1
	Fn8947(m, cp+100214, d, cp+967)
	a = m.M
	q = a9
G:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cq {
		goto n
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cr
	if cr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cs {
		goto o
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ct
	if ct != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if E == 0 {
		goto p
	}
	cu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cu {
		goto p
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cv
	if cv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if F == 0 {
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cw {
		goto q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cx
	if cx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if G == 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if H == 0 {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	I = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if I == 0 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cC {
		goto t
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cD
	if cD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	J = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if J == 0 {
		y = q
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cE {
		y = q
		goto e
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cF
	if cF != 0 {
		y = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = q
	goto e
x:
	switch l2 + -7 {
	case 0:
		al = 0
		goto H
	case 1:
		goto ac
	default:
		goto U
	}
y:
	ae = 0
	cZ = m.G1
	c0 = Fn9245(m, l3, l1+l2<<2, b+64, ae, b+112, l2, V, cZ+103078, ae)
	a = m.M
	if c0 < ae {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aL != 0 {
		g = aL
		goto ad
	}
	c1 = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aM {
		goto ae
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aM + 1
ae:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aN
	g = aN
ad:
	if 6 < uint32(l2) {
		e = g
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if c3 != 0 {
		goto af
	}
	o = l2
	goto c
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	goto y
A:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aJ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	goto z
B:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	goto A
C:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aH {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	goto B
D:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Z
	goto C
E:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	goto D
F:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = X
	goto E
T:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = W
	goto F
af:
	af = l2 + 1
	if af == 7 {
		e = g
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b+112+af<<2)))
	if c4 == 0 {
		o = af
		goto c
	}
	ag = l2 + 2
	if ag == 7 {
		e = g
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b+112+ag<<2)))
	if c5 == 0 {
		o = ag
		goto c
	}
	ah = l2 + 3
	if ah == 7 {
		e = g
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b+112+ah<<2)))
	if c6 == 0 {
		o = ah
		goto c
	}
	ai = l2 + 4
	if ai == 7 {
		e = g
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b+112+ai<<2)))
	if c7 == 0 {
		o = ai
		goto c
	}
	aj = l2 + 5
	if aj == 7 {
		e = g
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b+112+aj<<2)))
	if c8 == 0 {
		o = aj
		goto c
	}
	ak = l2 + 6
	if ak == 7 {
		e = g
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b+112+ak<<2)))
	if c9 == 0 {
		o = ak
		goto c
	}
	e = g
	goto b
H:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aU + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	if al != 0 {
		e = al
		goto b
	}
	da = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aW {
		goto av
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aW + 1
av:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	e = aX
	goto b
ac:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aO + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	al = z
	goto H
V:
	aY = s + 7301
	goto W
X:
	aZ = 7
	goto Y
Z:
	dj = m.Env.PyObject_SetAttr(m, c, a0, a6)
	a = m.M
	a8 = dj
	goto aa
ab:
	dk = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[41])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if bb == 0 {
		goto ax
	}
	dm = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, a5)
	a = m.M
	bc = dm
ay:
	if 0 <= bc {
		goto az
	}
	d = 282
	goto a
ax:
	dn = m.Env.PyObject_SetAttr(m, c, ba, a5)
	a = m.M
	bc = dn
	goto ay
az:
	bd = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[42])))
	at = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[43])))
	dp = *(*int32)(unsafe.Add(a, uint32(at)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, do, at, dp)
	a = m.M
	if t == 0 {
		goto aA
	}
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		f = t
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = be + 1
	f = t
I:
	dt = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[44])))
	du = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bi == 0 {
		goto aB
	}
	dv = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, f, bh)
	a = m.M
	h = dv
aC:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto aD
	}
	if 1073741823 < A {
		goto J
	}
	bj = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	dx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dy = m.G43
	if dx == dy {
		goto aE
	}
	bo = b + 68
	u = h
	p = 0
	bp = -2147483648
aF:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	k = Fn8957(m, u, bo, bp, aw)
	a = m.M
	if p == aw {
		goto u
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto u
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if k != 0 {
		goto aG
	}
	d = 285
	goto a
aA:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto L
	}
	dq = m.G11
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, bf, dr)
	a = m.M
	if ds != 0 {
		goto aH
	}
	d = 285
	goto a
L:
	bg = Fn8967(m, at)
	a = m.M
	if bg != 0 {
		f = bg
		goto I
	}
	d = 285
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aB:
	dw = m.Env.PyObject_GetAttr(m, f, bh)
	a = m.M
	h = dw
	goto aC
v:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	d = aB
	goto a
w:
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cn {
		d = w
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = co
	if co != 0 {
		d = w
		goto a
	}
	aB = w
	aC = x
	goto v
aD:
	if A <= 1073741823 {
		goto aI
	}
	d = 285
	goto a
aE:
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bk {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bk + 1
aJ:
	bl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bl {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bl + 1
aK:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto M
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bo = b + 64
	u = au
	p = av
	bp = 1
	goto aF
aG:
	dz = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[45])))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dA)+76))
	if bv == 0 {
		goto aL
	}
	dB = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, k)
	a = m.M
	bw = dB
aM:
	if 0 <= bw {
		goto aN
	}
	w = 285
	x = k
	goto w
aL:
	dC = m.Env.PyObject_SetAttr(m, c, bu, k)
	a = m.M
	bw = dC
	goto aM
aN:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	l = m.Env.PyList_New(m, int32(0))
	a = m.M
	if l == 0 {
		d = 286
		goto a
	}
	dD = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[46])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if bA == 0 {
		goto aO
	}
	dF = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, c, bz, l)
	a = m.M
	bB = dF
aP:
	if 0 <= bB {
		goto aQ
	}
	w = 286
	x = l
	goto w
aO:
	dG = m.Env.PyObject_SetAttr(m, c, bz, l)
	a = m.M
	bB = dG
	goto aP
aQ:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto O
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	dH = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[47])))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dI)+76))
	if bF == 0 {
		goto aR
	}
	dJ = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, c, bE, a4)
	a = m.M
	bG = dJ
aS:
	if 0 <= bG {
		goto aT
	}
	d = 287
	goto a
aR:
	dK = m.Env.PyObject_SetAttr(m, c, bE, a4)
	a = m.M
	bG = dK
	goto aS
aT:
	dL = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[48])))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dM)+76))
	if bI == 0 {
		goto aU
	}
	dN = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, c, bH, a2)
	a = m.M
	bJ = dN
aV:
	if 0 <= bJ {
		goto aW
	}
	d = 288
	goto a
aU:
	dO = m.Env.PyObject_SetAttr(m, c, bH, a2)
	a = m.M
	bJ = dO
	goto aV
aW:
	dP = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[49])))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dQ)+76))
	if bL == 0 {
		goto aX
	}
	dR = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, c, bK, a3)
	a = m.M
	bM = dR
aY:
	if 0 <= bM {
		goto aZ
	}
	d = 289
	goto a
aX:
	dS = m.Env.PyObject_SetAttr(m, c, bK, a3)
	a = m.M
	bM = dS
	goto aY
aZ:
	dT = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[50])))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dU)+76))
	if bO == 0 {
		goto a0
	}
	dV = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, a1)
	a = m.M
	bP = dV
a1:
	if 0 <= bP {
		goto a2
	}
	d = 290
	goto a
a0:
	dW = m.Env.PyObject_SetAttr(m, c, bN, a1)
	a = m.M
	bP = dW
	goto a1
a2:
	dX = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[51])))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dY)+76))
	if bR == 0 {
		goto a3
	}
	dZ = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, c, bQ, e)
	a = m.M
	bS = dZ
a4:
	if 0 <= bS {
		goto a5
	}
	d = 291
	goto a
a3:
	d0 = m.Env.PyObject_SetAttr(m, c, bQ, e)
	a = m.M
	bS = d0
	goto a4
a5:
	d1 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[52])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(d2)+76))
	if bU == 0 {
		goto a6
	}
	d3 = m.G30
	d4 = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, c, bT, d3)
	a = m.M
	bV = d4
a7:
	if 0 <= bV {
		goto a8
	}
	d = 292
	goto a
a6:
	d5 = m.G30
	d6 = m.Env.PyObject_SetAttr(m, c, bT, d5)
	a = m.M
	bV = d6
	goto a7
a8:
	d7 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[53])))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(d8)+76))
	if bX == 0 {
		goto a9
	}
	d9 = m.G5
	ea = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, c, bW, d9)
	a = m.M
	bY = ea
ba:
	if 0 <= bY {
		goto bb
	}
	d = 293
	goto a
a9:
	eb = m.G5
	ec = m.Env.PyObject_SetAttr(m, c, bW, eb)
	a = m.M
	bY = ec
	goto ba
bb:
	ax = 294
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[54])))
	i = Fn8951(m, ee)
	a = m.M
	if i == 0 {
		d = ax
		goto a
	}
	ef = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[55])))
	eg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if b0 == 0 {
		goto bc
	}
	eh = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, i, bZ)
	a = m.M
	j = eh
bd:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto be
	}
	if 1073741823 < B {
		goto P
	}
	b1 = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	ej = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ek = m.G43
	if ej == ek {
		goto bf
	}
	b6 = b + 68
	v = j
	aA = 0
	b7 = -2147483648
bg:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	n = Fn8957(m, v, b6, b7, b8)
	a = m.M
	Fn8899(m, aA)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	if n == 0 {
		d = ax
		goto a
	}
	el = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[56])))
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(em)+76))
	if cc == 0 {
		goto bh
	}
	en = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, c, cb, n)
	a = m.M
	cd = en
bi:
	if 0 <= cd {
		goto bj
	}
	w = 294
	x = n
	goto w
bc:
	ei = m.Env.PyObject_GetAttr(m, i, bZ)
	a = m.M
	j = ei
	goto bd
be:
	if 1073741823 < B {
		d = ax
		goto a
	}
	cj = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cj
	ck = 294
	if cj == 0 {
		aB = ck
		aC = i
		goto v
	}
	d = ck
	goto a
bf:
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b2 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b2 + 1
bk:
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b3 + 1
bl:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	b6 = b + 64
	v = ay
	aA = az
	b7 = 1
	goto bg
bh:
	eo = m.Env.PyObject_SetAttr(m, c, cb, n)
	a = m.M
	cd = eo
	goto bi
bj:
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto S
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		q = cg
		goto G
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch + 1
	q = ci
	goto G
aI:
	cl = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	cm = 285
	if cl != 0 {
		d = cm
		goto a
	}
	aB = cm
	aC = f
	goto v
}
func Fn10577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, dt, b, du, aA, aB, a3, dv, dw, A, X, dx, dy, dz, Y, a4 int32
	var c, a5, dA, a6, dB, a7, dC, Z, dD, dE, dF, a8, a9, dG, x, ba int32
	var aa, dH, ab, dI, dJ, dK, bb, G, bc, bd, dL, dM, be, bf, bg, dN int32
	var dO, dP, dQ, bh, dR, dS, bi, j, bj, aC, dT, dU, bk, bl, B, Q int32
	var bm, bn, dV, bo, dW, bp, dX, dY, h, H, dZ, d0, d1, bq, br, bs int32
	var d2, ac, aD, bt, t, d3, ad, d4, d5, d6, bu, I, bv, bw, d7, d8 int32
	var J, bx, by, bz, bA, bB, aE, bC, bD, d9, bE, ea, bF, eb, ec, k int32
	var bG, ed, ee, ef, eg, bH, bI, bJ, bK, bL, eh, bM, ei, bN, ej, ek int32
	var C, K, aF, bO, bP, R, ae, el, bQ, bR, bS, bT, af, em, bU, bV int32
	var en, aG, bW, aH, eo, r, ag, aI, ah, D, ai, bX, bY, ep, aj, bZ int32
	var ak, al, am, eq, b0, er, b1, es, b2, et, aJ, aK, aL, aM, b3, eu int32
	var b4, b5, ev, b6, u, b7, ew, ex, ey, L, b8, b9, ca, cb, cc, aN int32
	var cd, ce, ez, cf, eA, cg, eB, eC, l, ch, eD, eE, eF, eG, ci, cj int32
	var ck, cl, cm, eH, cn, eI, co, eJ, eK, E, N, aO, cp, cq, S, an int32
	var eL, cr, cs, ct, cu, ao, eM, cv, cw, eN, aP, cx, aQ, eO, s, ap int32
	var aR, aq, F, ar, cy, cz, eP, as, cA, at, au, av, eQ, cB, eR, cC int32
	var eS, cD, eT, aS, aT, aU, aV, cE, eU, cF, cG, eV, cH, v, cI, eW int32
	var eX, eY, O, cJ, cK, cL, cM, cN, aW, cO, cP, eZ, cQ, e0, cR, e1 int32
	var e2, n, cS, e3, e4, e5, e6, cT, cU, cV, cW, cX, e7, cY, e8, cZ int32
	var e9, fa, g, aw, aX, fb, c0, c1, fc, fd, fe, ff, fg, fh, fi, fj int32
	var fk, fl, fm, ax, fn, ay, aY, c2, y, fo, fp, P, c3, c4, c5, c6 int32
	var c7, aZ, c8, c9, fq, da, fr, db, fs, ft, o, dc, fu, fv, fw, fx int32
	var dd, de, df, dg, dh, fy, fz, di, a0, dj, dk, a1, dl, dm, i, p int32
	var q, d, e, f, dn, fA, T, U, do, dp, w, z, az, dq, dr, ds int32
	var V, W int32
	var fB int64
	_, _, _, _ = dz, dF, en, eN
	a2 = 0
	dt = m.G0
	b = dt - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	du = m.G1
	fB = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fB
	if l3 == a2 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto d
	}
	if aA == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 20078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 123923
	dD = m.G10
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, Z+123345, b)
	a = m.M
d:
	ds = m.G1
	Fn10459(m, ds+20057, 87, ds+1804)
	a = m.M
	V = b
	W = 0
e:
	m.G0 = V + 96
	return W
t:
	ba = 0
	aa = 88
	if x == ba {
		i = aa
		goto b
	}
	dH = m.G1
	ab = m.Env.PyObject_Repr(m, x)
	a = m.M
	if ab != 0 {
		goto Z
	}
	d = 0
	e = x
	f = aa
a:
	Fn10436(m, e)
	a = m.M
	Fn10436(m, d)
	a = m.M
	dn = m.G1
	Fn10459(m, dn+20057, f, dn+1804)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	T = fA
	U = ba
aa:
	if T == 0 {
		w = b
		z = U
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < do {
		w = b
		z = U
		goto f
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dp
	if dp != 0 {
		w = b
		z = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	w = b
	z = U
f:
	az = *(*int32)(unsafe.Add(a, uint32(w)+60))
	if az == 0 {
		V = w
		W = z
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dq {
		V = w
		W = z
		goto e
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dr
	if dr != 0 {
		V = w
		W = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	V = w
	W = z
	goto e
ab:
	dG = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	x = dG
	goto t
ac:
	if A == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
m:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	dA = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[58])))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if a7 == a5 {
		goto ab
	}
	dC = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	x = dC
	goto t
r:
	if l2 != 1 {
		goto Y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a4 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	c = Y
	goto m
s:
	dv = m.G1
	dw = Fn10565(m, l3, l1+l2<<2, b+80, b+60, l2, aA, dv+20078)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dw < 0 {
		goto ac
	}
	if l2 != 0 {
		c = A
		goto m
	}
	if A != 0 {
		c = A
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 20078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 123923
	dx = m.G10
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, X+123345, b+32)
	a = m.M
	goto d
X:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a3 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	goto s
c:
	d = p
	e = 0
	f = q
	goto a
b:
	p = 0
	q = i
	goto c
Z:
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[59])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dK = m.G17
	if dJ == dK {
		G = ab
		goto u
	}
	bb = Fn10578(m, ab, dI)
	a = m.M
	if bb != 0 {
		G = bb
		goto u
	}
	d = 0
	e = x
	f = aa
	goto a
u:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[60])))
	be = m.Env.PyUnicode_Concat(m, dM, G)
	a = m.M
	if be == 0 {
		p = G
		q = aa
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[61])))
	dP = m.Env.PyObject_GetOptionalAttr(m, c, dO, b+80)
	a = m.M
	if dP != 0 {
		goto af
	}
	dQ = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < bh {
		goto ag
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = bh + 1
ag:
	dS = m.G5
	B = dS
	Q = 0
g:
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto x
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	if Q == 0 {
		goto h
	}
	dV = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[61])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bp == 0 {
		goto ah
	}
	dX = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, bo)
	a = m.M
	h = dX
ai:
	H = 90
	if h == 0 {
		i = H
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d0 = m.G20
	if dZ != d0 {
		goto y
	}
	d1 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, h)
	a = m.M
	if d1 == 0 {
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if bq <= 1073741823 {
		goto aj
	}
	t = h
n:
	d3 = m.G1
	ad = m.Env.PyObject_Repr(m, t)
	a = m.M
	if ad == 0 {
		p = t
		q = H
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[59])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	d6 = m.G17
	if d5 == d6 {
		I = ad
		goto ak
	}
	bu = Fn10578(m, ad, d4)
	a = m.M
	if bu == 0 {
		p = t
		q = H
		goto c
	}
	I = bu
ak:
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		goto z
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[62])))
	J = m.Env.PyUnicode_Concat(m, d8, I)
	a = m.M
	if J != 0 {
		goto al
	}
	d = 0
	e = I
	f = H
	goto a
af:
	bi = 89
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j == 0 {
		i = bi
		goto b
	}
	bj = m.G31
	aC = base.B2i32(j == bj)
	if j == bj {
		B = j
		Q = aC
		goto g
	}
	dT = m.G30
	if j == dT {
		B = j
		Q = aC
		goto g
	}
	dU = m.G5
	if j == dU {
		B = j
		Q = aC
		goto g
	}
	bk = 0
	bl = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bl < bk {
		d = bk
		e = j
		f = bi
		goto a
	}
	B = j
	Q = bl
	goto g
h:
	d9 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[63])))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bF == 0 {
		goto am
	}
	eb = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	k = eb
an:
	bG = 91
	if k == 0 {
		i = bG
		goto b
	}
	ed = m.G31
	if k == ed {
		goto A
	}
	ee = m.G30
	if k == ee {
		goto A
	}
	ef = m.G5
	if k != ef {
		goto ao
	}
A:
	eg = m.G31
	bJ = base.B2i32(k == eg)
ap:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		goto B
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if bJ == 0 {
		goto i
	}
	eh = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[63])))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bN == 0 {
		goto aq
	}
	ej = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, c, bM)
	a = m.M
	C = ej
ar:
	K = 92
	if C == 0 {
		i = K
		goto b
	}
	aF = m.Env.PyObject_Size(m, C)
	a = m.M
	if aF != -1 {
		goto as
	}
	d = 0
	e = C
	f = K
	goto a
ah:
	dY = m.Env.PyObject_GetAttr(m, c, bo)
	a = m.M
	h = dY
	goto ai
C:
	if 1073741823 < aD {
		t = ac
		goto n
	}
	bt = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		t = ac
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = ac
	goto n
y:
	bs = m.Env.PySequence_List(m, h)
	a = m.M
	if bs != 0 {
		goto at
	}
	d = 0
	e = h
	f = H
	goto a
aj:
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	ac = h
	aD = br
	goto C
at:
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = bs
	aD = d2
	goto C
al:
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bx {
		goto D
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = by
	if by != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	bz = Fn10579(m, b+76, J)
	a = m.M
	if bz == 0 {
		p = J
		q = H
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	bC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto h
am:
	ec = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	k = ec
	goto an
ao:
	bH = 0
	bI = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bI < bH {
		d = bH
		e = k
		f = bG
		goto a
	}
	bJ = bI
	goto ap
i:
	ez = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[64])))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if cg == 0 {
		goto au
	}
	eB = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, c, cf)
	a = m.M
	l = eB
av:
	ch = 93
	if l == 0 {
		i = ch
		goto b
	}
	eD = m.G31
	if l == eD {
		goto F
	}
	eE = m.G30
	if l == eE {
		goto F
	}
	eF = m.G5
	if l != eF {
		goto aw
	}
F:
	eG = m.G31
	ck = base.B2i32(l == eG)
ax:
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cl {
		goto G
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if ck == 0 {
		goto j
	}
	eH = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[64])))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if co == 0 {
		goto ay
	}
	eJ = m.T0[co].(func(*base.Module, int32, int32) int32)(m, c, cn)
	a = m.M
	E = eJ
az:
	N = 94
	if E == 0 {
		i = N
		goto b
	}
	aO = m.Env.PyObject_Size(m, E)
	a = m.M
	if aO != -1 {
		goto aA
	}
	d = 0
	e = E
	f = N
	goto a
aq:
	ek = m.Env.PyObject_GetAttr(m, c, bM)
	a = m.M
	C = ek
	goto ar
as:
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bO {
		goto H
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bP
	if bP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	R = b + 95
	ae = aF
aB:
	el = m.G1
	bQ = 100
	bR = base.I32_div_s(ae, bQ)
	bS = ae - bR*bQ
	bT = bS >> 31
	af = bS ^ bT - bT
	em = int32(*(*uint16)(unsafe.Add(a, uint32(el+497952+af<<1))))
	*(*uint16)(unsafe.Add(a, uint32(R+-3))) = uint16(em)
	bU = R + -2
	if 198 < uint32(ae+99) {
		R = bU
		ae = bR
		goto aB
	}
	bV = R + -3
	en = base.B2i32(uint32(af) < 10)
	if uint32(af) < 10 {
		goto aC
	}
	aG = bV
aD:
	bW = b + 94 - aG
	if -1 < aF {
		r = bW
		ag = aG
		goto aE
	}
	if uint32(af) < 10 {
		goto aF
	}
	aH = R + -4
aG:
	eo = 45
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(eo)
	r = bW + 1
	ag = aH
aE:
	if r == 1 {
		goto aH
	}
	aI = 0
	if aI < r {
		goto aI
	}
	ah = aI
aJ:
	D = m.Env.PyUnicode_New(m, ah, int32(127))
	a = m.M
	if D == 0 {
		p = aI
		q = K
		goto c
	}
	ai = ah - r
	bX = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bX&32 == 0 {
		goto aK
	}
	if bX&64 != 0 {
		goto aL
	}
	bY = 28
aM:
	aj = D + bY
aN:
	if ai < 1 {
		goto I
	}
	if ai == 0 {
		goto I
	}
	base.MemoryFill(m, aj, int32(32), ai)
I:
	if r < 1 {
		u = D
		goto o
	}
	bZ = r & 3
	if uint32(r) < 4 {
		aK = 0
		goto aO
	}
	ak = 0
aP:
	al = aj + ai + ak
	am = ag + ak
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(eq)
	b0 = 1
	er = int32(*(*uint8)(unsafe.Add(a, uint32(am+b0))))
	*(*uint8)(unsafe.Add(a, uint32(al+b0))) = uint8(er)
	b1 = 2
	es = int32(*(*uint8)(unsafe.Add(a, uint32(am+b1))))
	*(*uint8)(unsafe.Add(a, uint32(al+b1))) = uint8(es)
	b2 = 3
	et = int32(*(*uint8)(unsafe.Add(a, uint32(am+b2))))
	*(*uint8)(unsafe.Add(a, uint32(al+b2))) = uint8(et)
	aJ = ak + 4
	if r&2147483644 != aJ {
		ak = aJ
		goto aP
	}
	if bZ == 0 {
		u = D
		goto o
	}
	aK = aJ
aO:
	aL = ag + aK
	aM = aj + (aK + ah - r)
	b3 = bZ
aQ:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(eu)
	b4 = 1
	b5 = b3 + -1
	if b5 != 0 {
		aL = aL + b4
		aM = aM + b4
		b3 = b5
		goto aQ
	}
	u = D
o:
	b7 = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	ey = *(*int32)(unsafe.Add(a, uint32(u)+8))
	L = Fn10575(m, b+64, 3, ey+11, 0)
	a = m.M
	if L != 0 {
		goto aR
	}
	d = 0
	e = u
	f = K
	goto a
aC:
	aG = bU
	goto aD
aF:
	aH = bV
	goto aG
aH:
	ev = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	b6 = m.Env.PyUnicode_FromOrdinal(m, ev)
	a = m.M
	if b6 == 0 {
		i = K
		goto b
	}
	u = b6
	goto o
aI:
	ah = r
	goto aJ
aK:
	ep = *(*int32)(unsafe.Add(a, uint32(D)+28))
	aj = ep
	goto aN
aL:
	bY = 20
	goto aM
aR:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		goto J
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	ca = Fn10579(m, b+76, L)
	a = m.M
	if ca == 0 {
		p = L
		q = K
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cb {
		goto K
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cc
	if cc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ca
	cd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cd {
		goto i
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ce
	if ce != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto i
au:
	eC = m.Env.PyObject_GetAttr(m, c, cf)
	a = m.M
	l = eC
	goto av
aw:
	ci = 0
	cj = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cj < ci {
		d = ci
		e = l
		f = ch
		goto a
	}
	ck = cj
	goto ax
j:
	eZ = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[67])))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if cR == 0 {
		goto aS
	}
	e1 = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, c, cQ)
	a = m.M
	n = e1
aT:
	cS = 95
	if n == 0 {
		i = cS
		goto b
	}
	e3 = m.G31
	if n == e3 {
		goto L
	}
	e4 = m.G30
	if n == e4 {
		goto L
	}
	e5 = m.G5
	if n != e5 {
		goto aU
	}
L:
	e6 = m.G31
	cV = base.B2i32(n == e6)
aV:
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cW {
		goto M
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cX
	if cX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if cV == 0 {
		goto k
	}
	e7 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[67])))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if cZ == 0 {
		goto aW
	}
	e9 = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, c, cY)
	a = m.M
	g = e9
aX:
	aw = 96
	if g == 0 {
		i = aw
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fb = m.G17
	if aX != fb {
		goto aY
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c0 <= 1073741823 {
		goto aZ
	}
	y = g
p:
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[68])))
	P = m.Env.PyUnicode_Concat(m, fp, y)
	a = m.M
	if P == 0 {
		p = y
		q = aw
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c3 {
		goto N
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c4
	if c4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	c5 = Fn10579(m, b+76, P)
	a = m.M
	if c5 != 0 {
		goto a0
	}
	d = 0
	e = P
	f = aw
	goto a
ay:
	eK = m.Env.PyObject_GetAttr(m, c, cn)
	a = m.M
	E = eK
	goto az
aA:
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto O
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	S = b + 95
	an = aO
a1:
	eL = m.G1
	cr = 100
	cs = base.I32_div_s(an, cr)
	ct = an - cs*cr
	cu = ct >> 31
	ao = ct ^ cu - cu
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(eL+497952+ao<<1))))
	*(*uint16)(unsafe.Add(a, uint32(S+-3))) = uint16(eM)
	cv = S + -2
	if 198 < uint32(an+99) {
		S = cv
		an = cs
		goto a1
	}
	cw = S + -3
	eN = base.B2i32(uint32(ao) < 10)
	if uint32(ao) < 10 {
		goto a2
	}
	aP = cw
a3:
	cx = b + 94 - aP
	if -1 < aO {
		s = cx
		ap = aP
		goto a4
	}
	if uint32(ao) < 10 {
		goto a5
	}
	aQ = S + -4
a6:
	eO = 45
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(eO)
	s = cx + 1
	ap = aQ
a4:
	if s == 1 {
		goto a7
	}
	aR = 0
	if aR < s {
		goto a8
	}
	aq = aR
a9:
	F = m.Env.PyUnicode_New(m, aq, int32(127))
	a = m.M
	if F == 0 {
		p = aR
		q = N
		goto c
	}
	ar = aq - s
	cy = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if cy&32 == 0 {
		goto ba
	}
	if cy&64 != 0 {
		goto bb
	}
	cz = 28
bc:
	as = F + cz
bd:
	if ar < 1 {
		goto P
	}
	if ar == 0 {
		goto P
	}
	base.MemoryFill(m, as, int32(32), ar)
P:
	if s < 1 {
		v = F
		goto q
	}
	cA = s & 3
	if uint32(s) < 4 {
		aT = 0
		goto be
	}
	at = 0
bf:
	au = as + ar + at
	av = ap + at
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(eQ)
	cB = 1
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(av+cB))))
	*(*uint8)(unsafe.Add(a, uint32(au+cB))) = uint8(eR)
	cC = 2
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(av+cC))))
	*(*uint8)(unsafe.Add(a, uint32(au+cC))) = uint8(eS)
	cD = 3
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(av+cD))))
	*(*uint8)(unsafe.Add(a, uint32(au+cD))) = uint8(eT)
	aS = at + 4
	if s&2147483644 != aS {
		at = aS
		goto bf
	}
	if cA == 0 {
		v = F
		goto q
	}
	aT = aS
be:
	aU = ap + aT
	aV = as + (aT + aq - s)
	cE = cA
bg:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(eU)
	cF = 1
	cG = cE + -1
	if cG != 0 {
		aU = aU + cF
		aV = aV + cF
		cE = cG
		goto bg
	}
	v = F
q:
	cI = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	eY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	O = Fn10575(m, b+64, 3, eY+11, 0)
	a = m.M
	if O != 0 {
		goto bh
	}
	d = 0
	e = v
	f = N
	goto a
a2:
	aP = cv
	goto a3
a5:
	aQ = cw
	goto a6
a7:
	eV = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	cH = m.Env.PyUnicode_FromOrdinal(m, eV)
	a = m.M
	if cH == 0 {
		i = N
		goto b
	}
	v = cH
	goto q
a8:
	aq = s
	goto a9
ba:
	eP = *(*int32)(unsafe.Add(a, uint32(F)+28))
	as = eP
	goto bd
bb:
	cz = 20
	goto bc
bh:
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cJ {
		goto Q
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cK
	if cK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	cL = Fn10579(m, b+76, O)
	a = m.M
	if cL == 0 {
		p = O
		q = N
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cM {
		goto R
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cN
	if cN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cL
	cO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cO {
		goto j
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cP
	if cP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto j
aS:
	e2 = m.Env.PyObject_GetAttr(m, c, cQ)
	a = m.M
	n = e2
	goto aT
aU:
	cT = 0
	cU = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cU < cT {
		d = cT
		e = n
		f = cS
		goto a
	}
	cV = cU
	goto aV
k:
	fq = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[70])))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if db == 0 {
		goto bi
	}
	fs = m.T0[db].(func(*base.Module, int32, int32) int32)(m, c, da)
	a = m.M
	o = fs
bj:
	dc = 97
	if o == 0 {
		i = dc
		goto b
	}
	fu = m.G31
	if o == fu {
		goto S
	}
	fv = m.G30
	if o == fv {
		goto S
	}
	fw = m.G5
	if o != fw {
		goto bk
	}
S:
	fx = m.G31
	df = base.B2i32(o == fx)
bl:
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		goto T
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dh
	if dh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	if df == 0 {
		goto l
	}
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[71])))
	di = Fn10579(m, b+76, fz)
	a = m.M
	if di != 0 {
		goto bm
	}
	p = 0
	q = 98
	goto c
aW:
	fa = m.Env.PyObject_GetAttr(m, c, cY)
	a = m.M
	g = fa
	goto aX
U:
	if 1073741823 < aY {
		y = ay
		goto p
	}
	c2 = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c2
	if c2 != 0 {
		y = ay
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	y = ay
	goto p
aY:
	fc = m.G36
	if aX != fc {
		goto bn
	}
	fd = m.G36
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+44))
	ff = m.T0[fe].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ax = ff
V:
	if ax != 0 {
		goto bo
	}
	d = 0
	e = g
	f = aw
	goto a
aZ:
	c1 = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = c1
	ay = g
	aY = c1
	goto U
bn:
	fg = m.G35
	if aX == fg {
		fh = m.G35
		fi = *(*int32)(unsafe.Add(a, uint32(fh)+44))
		fj = m.T0[fi].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ax = fj
		goto V
	}
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[59])))
	fm = m.Env.PyObject_Format(m, g, fl)
	a = m.M
	ax = fm
	goto V
bo:
	fn = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = ax
	aY = fn
	goto U
a0:
	c6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c6 {
		goto W
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c7
	if c7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c5
	c8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto k
bi:
	ft = m.Env.PyObject_GetAttr(m, c, da)
	a = m.M
	o = ft
	goto bj
bk:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if de < dd {
		d = o
		e = dd
		f = dc
		goto a
	}
	df = de
	goto bl
l:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dl {
		w = b
		z = a1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dl + 1
	dm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	T = dm
	U = dm
	goto aa
bm:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dj {
		goto l
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dk
	if dk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto l
}
func Fn10756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, dX, b, dY, aY, aZ, bn, dZ, d0, K, aE, d1, d2, d3, aF, bo int32
	var e, bp, d4, a0, d5, af, bq, aG, d6, d7, d8, br, bs, bt, d9, ea int32
	var eb, bu, s, ec, bv, ed, bw, ee, ef, t, ag, bx, by, eg, eh, a1 int32
	var a2, bz, bA, bB, bC, bD, ah, T, bE, c, bF, bG, bH, bI, a3, ei int32
	var ej, ek, el, bJ, bK, bL, bM, bN, bO, bP, em, en, bQ, bR, bS, aH int32
	var eo, bT, a4, j, aI, u, f, ep, eq, bU, er, a5, bV, a6, bW, a7 int32
	var bX, a8, bY, bZ, es, et, eu, b0, b1, b2, b3, ev, a9, ew, ai, b4 int32
	var b5, ex, ey, ez, b6, v, eA, b7, eB, b8, eC, eD, h, L, b9, ca int32
	var cb, cc, eE, eF, cd, ce, cf, i, k, U, eG, eH, eI, eJ, eK, cg int32
	var eL, eM, ch, eN, eO, eP, eQ, ci, aj, cj, ck, cl, cm, cn, co, eR int32
	var eS, aJ, cp, cq, cr, cs, ct, cu, cv, eT, eU, cw, cx, cy, aK, eV int32
	var cz, g, ba, aL, l, n, eW, eX, cA, eY, bb, cB, bc, cC, cD, bd int32
	var be, cE, cF, eZ, e0, e1, cG, cH, cI, cJ, cK, d, V, cL, cM, cN int32
	var cO, e2, e3, p, cP, cQ, cR, bf, e4, e5, e6, e7, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, e8, e9, ak, c0, c1, c2, c3, fa, c4, aM, q, bg int32
	var c5, fb, fc, fd, c6, c7, fe, ff, W, c8, c9, da, fg, fh, fi, db int32
	var dc, dd, fj, fk, fl, fm, fn, aN, de, df, dg, dh, di, dj, bh, bi int32
	var dk, dl, dm, aO, o, dn, do, dp, dq, fo, fp, aP, dr, ds, dt, du int32
	var bj, bk, bl, al, am, an, ao, dv, dw, dx, dy, dz, dA, ap, aq, X int32
	var ar, as, at, au, dB, dC, dD, w, x, y, r, z, A, B, dE, dF int32
	var av, aw, ax, ay, az, aA, aB, dG, dH, Y, Z, aa, ab, ac, ad, ae int32
	var aQ, aR, aS, aT, aU, aV, aW, dI, dJ, N, O, P, Q, R, S, dK int32
	var dL, dM, dN, dO, C, D, E, F, dP, H, I, G, J, dQ, dR, dS int32
	var dT, aX, dU, dV, dW, aC, aD int32
	var fq int64
	_, _ = d3, d8
	bm = 0
	dX = m.G0
	b = dX - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	dY = m.G1
	fq = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fq
	if l3 == bm {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto c
	}
	if aY == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 26039
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG + 123923
	d6 = m.G10
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, aG+123345, b)
	a = m.M
c:
	dW = m.G1
	Fn10638(m, dW+26023, 208, dW+1175)
	a = m.M
	aC = 0
	aD = b
f:
	m.G0 = aD + 64
	return aC
d:
	if J == 0 {
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dQ {
		goto k
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dR
	if dR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if H == 0 {
		goto l
	}
	dS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dS {
		goto l
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dT
	if dT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	aX = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if aX == 0 {
		aC = I
		aD = G
		goto f
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dU {
		aC = I
		aD = G
		goto f
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dV
	if dV != 0 {
		aC = I
		aD = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aC = I
	aD = G
	goto f
a:
	dP = m.G1
	Fn10638(m, dP+26023, E, dP+1175)
	a = m.M
	H = C
	I = 0
	G = D
	J = F
	goto d
y:
	C = dO
	D = b
	E = 209
	F = 0
	goto a
z:
	dO = 0
	goto y
m:
	ec = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[73])))
	ed = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bw == 0 {
		goto ao
	}
	ee = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, s, bv)
	a = m.M
	t = ee
ap:
	if t != 0 {
		goto aq
	}
	ag = 0
	av = ag
	aw = ag
	ax = s
	ay = ag
	az = 209
	aA = ag
	aB = ag
A:
	dG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dG {
		Y = av
		Z = aw
		aa = b
		ab = ay
		ac = az
		ad = aA
		ae = aB
		goto g
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dH
	if dH != 0 {
		Y = av
		Z = aw
		aa = b
		ab = ay
		ac = az
		ad = aA
		ae = aB
		goto g
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	Y = av
	Z = aw
	aa = b
	ab = ay
	ac = az
	ad = aA
	ae = aB
g:
	if ab == 0 {
		N = Y
		O = Z
		P = aa
		Q = ac
		R = ad
		S = ae
		goto n
	}
	aQ = Y
	aR = Z
	aS = aa
	aT = ab
	aU = ac
	aV = ad
	aW = ae
ar:
	dI = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dI {
		N = aQ
		O = aR
		P = aS
		Q = aU
		R = aV
		S = aW
		goto n
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dJ
	if dJ != 0 {
		N = aQ
		O = aR
		P = aS
		Q = aU
		R = aV
		S = aW
		goto n
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	N = aQ
	O = aR
	P = aS
	Q = aU
	R = aV
	S = aW
n:
	if S == 0 {
		goto o
	}
	dK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dK {
		goto o
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dL
	if dL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	if N == 0 {
		C = O
		D = P
		E = Q
		F = R
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dM {
		C = O
		D = P
		E = Q
		F = R
		goto a
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN != 0 {
		C = O
		D = P
		E = Q
		F = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	C = O
	D = P
	E = Q
	F = R
	goto a
as:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto at
	}
	d9 = m.G11
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bt, ea)
	a = m.M
	if eb == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bu = Fn10640(m, a0)
	a = m.M
	if bu == 0 {
		goto z
	}
	s = bu
	goto m
au:
	if K == 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < br {
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bs
	if bs != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
p:
	bp = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[74])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[75])))
	d5 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, d4, a0, d5)
	a = m.M
	if af == 0 {
		goto as
	}
	bq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bq {
		s = af
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bq + 1
	s = af
	goto m
w:
	if l2 != 1 {
		goto an
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bo {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bo + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	e = aF
	goto p
x:
	dZ = m.G1
	d0 = Fn10726(m, l3, l1+l2<<2, b+56, b+52, l2, aY, dZ+26039)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if d0 < 0 {
		goto au
	}
	if l2 != 0 {
		e = K
		goto p
	}
	if K != 0 {
		e = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE + 26039
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE + 123923
	d1 = m.G10
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, aE+123345, b+32)
	a = m.M
	goto c
am:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bn + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	goto x
ao:
	ef = m.Env.PyObject_GetAttr(m, s, bv)
	a = m.M
	t = ef
	goto ap
aq:
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		goto B
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = by
	if by != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	eg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eh = m.G43
	if eg == eh {
		goto ax
	}
	bD = b + 60
	ah = t
	T = 0
	bE = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	c = Fn10641(m, ah, bD, bE)
	a = m.M
	if T == 0 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bF {
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	bH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bH {
		goto C
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bI
	if bI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	a3 = 0
	if c == a3 {
		dO = a3
		goto y
	}
	ei = m.G31
	if c == ei {
		goto D
	}
	ej = m.G30
	if c == ej {
		goto D
	}
	ek = m.G5
	if c != ek {
		goto az
	}
D:
	el = m.G31
	bK = base.B2i32(c == el)
aA:
	if bK != 0 {
		goto aB
	}
	bL = 0
	bM = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < bN {
		H = bL
		I = bM
		G = b
		J = c
		goto d
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN + 1
	H = bL
	I = bO
	G = b
	J = c
	goto d
ax:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bz {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bz + 1
aC:
	bA = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bA {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bA + 1
aD:
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto E
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	bD = b + 56
	ah = a1
	T = a2
	bE = 2
	goto ay
az:
	bJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bJ {
		bK = bJ
		goto aA
	}
	C = 0
	D = b
	E = 210
	F = c
	goto a
aB:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	em = m.G20
	if bP == em {
		goto aE
	}
	en = m.G21
	if bP != en {
		goto aF
	}
aE:
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		a4 = bQ
		j = c
		aI = bQ
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
	bS = 0
	a4 = bS
	j = c
	aI = bS
F:
	u = a4
	f = 0
r:
	if aI != 0 {
		goto aG
	}
	ep = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eq = m.G20
	bU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ep != eq {
		goto aH
	}
	if bU <= u {
		goto h
	}
	er = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(er+u<<2)))
	bV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if bV < 1073741824 {
		a7 = a5
		bX = bV
		goto G
	}
	a8 = a5
H:
	aO = u + 1
	o = a8
aI:
	if f == 0 {
		goto s
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dn {
		goto s
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	if do != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dp + 1
aJ:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dq
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	aP = m.Env.PyObject_VectorcallMethod(m, fp, b+56, int32(-2147483647), dq)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dr {
		goto I
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ds
	if ds != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	if aP != 0 {
		goto aK
	}
	al = o
	am = j
	an = 0
	ao = 214
i:
	dv = al
	dw = am
	dx = an
	dy = 0
	dz = ao
aL:
	dA = 0
	ap = dA
	aq = dv
	X = dw
	ar = dx
	as = dy
	at = dz
	au = dA
t:
	dB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dB {
		goto J
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dC
	if dC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
J:
	dD = 0
	if ar == dD {
		Y = ap
		Z = aq
		aa = b
		ab = as
		ac = at
		ad = c
		ae = au
		goto g
	}
	w = ap
	x = aq
	y = dD
	r = ar
	z = as
	A = at
	B = au
b:
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dE {
		goto K
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dF
	if dF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	if y == 0 {
		Y = w
		Z = x
		aa = b
		ab = z
		ac = A
		ad = c
		ae = B
		goto g
	}
	av = w
	aw = x
	ax = y
	ay = z
	az = A
	aA = c
	aB = B
	goto A
u:
	al = bj
	am = bk
	an = 0
	ao = bl
	goto i
aF:
	aH = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aH == 0 {
		C = a3
		D = b
		E = 213
		F = c
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	if bT != 0 {
		a4 = -1
		j = aH
		aI = bT
		goto F
	}
	bj = 0
	bk = aH
	bl = 213
	goto u
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		goto L
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b2 + 1
aM:
	b3 = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[74])))
	a9 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[75])))
	ew = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, ev, a9, ew)
	a = m.M
	if ai == 0 {
		goto aN
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b4 {
		v = ai
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b4 + 1
	v = ai
M:
	eA = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[77])))
	eB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if b8 == 0 {
		goto aO
	}
	eC = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, v, b7)
	a = m.M
	h = eC
aP:
	L = 216
	b9 = 0
	if h != 0 {
		goto aQ
	}
	ca = 0
	w = b9
	x = f
	y = ca
	r = v
	z = e
	A = L
	B = ca
	goto b
aG:
	bY = m.T0[aI].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if bY != 0 {
		aO = u
		o = bY
		goto aI
	}
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto h
	}
	es = m.G22
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = Fn10671(m, bZ, et)
	a = m.M
	if eu != 0 {
		goto aR
	}
	bj = f
	bk = j
	bl = 213
	goto u
G:
	*(*int32)(unsafe.Add(a, uint32(a7))) = bX + 1
	a8 = a7
	goto H
aH:
	if bU <= u {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j+16+u<<2)))
	bW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bW {
		a8 = a6
		goto H
	}
	a7 = a6
	bX = bW
	goto G
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
N:
	dm = 0
	aQ = dm
	aR = f
	aS = b
	aT = e
	aU = 216
	aV = c
	aW = dm
	goto ar
aN:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto aS
	}
	ex = m.G11
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, b5, ey)
	a = m.M
	if ez == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	b6 = Fn10640(m, a9)
	a = m.M
	if b6 == 0 {
		goto N
	}
	v = b6
	goto M
aO:
	eD = m.Env.PyObject_GetAttr(m, v, b7)
	a = m.M
	h = eD
	goto aP
aQ:
	cb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cc
	if cc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = m.G21
	if eE != eF {
		goto aT
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		i = c
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cd + 1
	i = c
P:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto aU
	}
	w = b9
	x = f
	y = h
	r = i
	z = e
	A = L
	B = 0
	goto b
aT:
	ce = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if ce != 0 {
		i = ce
		goto P
	}
	cf = 0
	av = cf
	aw = f
	ax = h
	ay = e
	az = 216
	aA = c
	aB = cf
	goto A
aU:
	U = 0
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[78])))
	eI = m.G31
	eJ = m.Env.PyDict_SetItem(m, k, eH, eI)
	a = m.M
	if eJ < U {
		w = U
		x = f
		y = h
		r = i
		z = e
		A = L
		B = k
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eK)+64))
	if cg == 0 {
		goto aV
	}
	eL = m.G1
	eM = m.Env.Py_EnterRecursiveCall(m, eL+19374)
	a = m.M
	if eM != 0 {
		w = U
		x = f
		y = h
		r = i
		z = e
		A = L
		B = k
		goto b
	}
	ch = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, h, i, k)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ch != 0 {
		aj = ch
		goto Q
	}
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN != 0 {
		w = U
		x = f
		y = h
		r = i
		z = e
		A = L
		B = k
		goto b
	}
	eO = m.G1
	eP = m.G12
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	m.Env.PyErr_SetString(m, eQ, eO+55649)
	a = m.M
	w = U
	x = f
	y = h
	r = i
	z = e
	A = L
	B = k
	goto b
Q:
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto R
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cl {
		goto S
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cm
	if cm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cn {
		goto T
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = co
	if co != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	aJ = m.Env.PyObject_VectorcallMethod(m, eS, b+56, int32(-2147483646), int32(0))
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto U
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	cr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cr {
		goto V
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cs
	if cs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	if aJ != 0 {
		goto aW
	}
	C = f
	D = b
	E = 216
	F = c
	goto a
aV:
	ci = m.Env.PyObject_Call(m, h, i, k)
	a = m.M
	if ci == 0 {
		w = U
		x = f
		y = h
		r = i
		z = e
		A = L
		B = k
		goto b
	}
	aj = ci
	goto Q
aW:
	ct = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ct {
		goto W
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cu
	if cu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = m.G20
	if cv == eT {
		goto aX
	}
	eU = m.G21
	if cv != eU {
		goto aY
	}
aX:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		g = c
		ba = cw
		aL = cw
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx + 1
	cy = 0
	g = c
	ba = cy
	aL = cy
X:
	l = f
	n = ba
e:
	if aL != 0 {
		goto aZ
	}
	eW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eX = m.G20
	cA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eW != eX {
		goto a0
	}
	if cA <= n {
		goto j
	}
	eY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(eY+n<<2)))
	cB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cB < 1073741824 {
		cD = cB
		bd = bb
		goto Y
	}
	be = bb
Z:
	d = be
	V = n + 1
a1:
	if l == 0 {
		goto v
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cL {
		goto v
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cM
	if cM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cN + 1
a2:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cO
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	p = m.Env.PyObject_VectorcallMethod(m, e3, b+56, int32(-2147483647), cO)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	cR = 219
	bf = 0
	if p != 0 {
		goto a3
	}
	al = d
	am = g
	an = bf
	ao = cR
	goto i
ab:
	bj = dk
	bk = dl
	bl = 218
	goto u
aY:
	aK = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aK == 0 {
		C = f
		D = b
		E = 218
		F = c
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(eV)+112))
	if cz == 0 {
		dk = f
		dl = aK
		goto ab
	}
	g = aK
	ba = -1
	aL = cz
	goto X
a4:
	ap = 0
	aq = d
	X = g
	ar = bh
	as = e
	at = bi
	au = q
	goto t
j:
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		goto ac
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cH
	if cH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	cI = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < cJ {
		H = l
		I = cI
		G = b
		J = c
		goto d
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = cJ + 1
	H = l
	I = cK
	G = b
	J = c
	goto d
aZ:
	cE = m.T0[aL].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cE != 0 {
		d = cE
		V = n
		goto a1
	}
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto j
	}
	eZ = m.G22
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = Fn10671(m, cF, e0)
	a = m.M
	if e1 == 0 {
		dk = l
		dl = g
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
Y:
	*(*int32)(unsafe.Add(a, uint32(bd))) = cD + 1
	be = bd
	goto Z
a0:
	if cA <= n {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+16+n<<2)))
	cC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cC {
		be = bc
		goto Z
	}
	cD = cC
	bd = bc
	goto Y
a3:
	e4 = m.G31
	if p == e4 {
		goto ad
	}
	e5 = m.G30
	if p == e5 {
		goto ad
	}
	e6 = m.G5
	if p != e6 {
		goto a5
	}
ad:
	e7 = m.G31
	cV = base.B2i32(p == e7)
a6:
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cW {
		goto ae
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cX
	if cX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	if cV != 0 {
		l = d
		n = V
		goto e
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cY + 1
a7:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cZ
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ak = m.Env.PyObject_VectorcallMethod(m, e9, b+56, int32(-2147483647), cZ)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto af
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c1
	if c1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	if ak != 0 {
		goto a8
	}
	al = d
	am = g
	an = bf
	ao = 221
	goto i
a5:
	cS = 0
	cT = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cS <= cT {
		cV = cT
		goto a6
	}
	cU = 0
	ap = p
	aq = d
	X = g
	ar = cU
	as = cU
	at = cR
	au = cS
	goto t
a8:
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c2 {
		goto ag
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3
	if c3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ag:
	fa = m.G5
	if ak == fa {
		l = d
		n = V
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c4 + 1
a9:
	aM = 223
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		dv = d
		dw = g
		dx = bf
		dy = e
		dz = aM
		goto aL
	}
	bg = 0
	c5 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[82])))
	fc = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[83])))
	fd = m.Env.PyDict_SetItem(m, q, fb, fc)
	a = m.M
	if fd < bg {
		bh = bg
		bi = aM
		goto ah
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c6 + 1
ba:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c7
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	W = m.Env.PyObject_VectorcallMethod(m, ff, b+56, int32(-2147483647), c7)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c8 {
		goto ai
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c9
	if c9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	if W != 0 {
		goto bb
	}
	bh = bg
	bi = 224
ah:
	goto a4
bb:
	da = 0
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[81])))
	fi = m.Env.PyDict_SetItem(m, q, fh, W)
	a = m.M
	if !(da <= fi) {
		ap = da
		aq = d
		X = g
		ar = W
		as = e
		at = aM
		au = q
		goto t
	}
	db = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < db {
		goto aj
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dc
	if dc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aj:
	dd = 0
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[84])))
	fl = m.Env.PyDict_SetItem(m, q, fk, d)
	a = m.M
	if fl < dd {
		bh = dd
		bi = aM
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	aN = m.Env.PyObject_VectorcallMethod(m, fn, b+56, int32(-2147483646), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < de {
		goto ak
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = df
	if df != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	dg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dg {
		goto al
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dh
	if dh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	if aN == 0 {
		al = d
		am = g
		an = 0
		ao = 222
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < di {
		l = d
		n = V
		goto e
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dj
	if dj != 0 {
		l = d
		n = V
		goto e
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	l = d
	n = V
	goto e
aK:
	dt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dt {
		u = aO
		f = o
		goto r
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = du
	if du != 0 {
		u = aO
		f = o
		goto r
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	u = aO
	f = o
	goto r
}
func Fn11080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, df, b, I, ao, ap, aR, aq, aS, ar, aT, as, aU, at, aV, au int32
	var aW, av, aX, dg, dh, aY, di, aZ, dj, a0, o, a1, dk, a2, dl, a3 int32
	var p, a4, dm, a5, dn, a6, q, do, aw, dp, ax, dq, ay, dr, az, J int32
	var a7, a8, K, a9, ba, bb, L, bc, aA, aB, aC, aD, bd, aE, be, aF int32
	var bf, aG, bg, ds, bh, dt, bi, aH, du, bj, dv, bk, aI, dw, bl, dx int32
	var bm, w, dy, bn, bo, dz, dA, dB, k, h, i, l, dC, dD, dE, c int32
	var bp, dF, dG, dH, bq, br, N, aJ, dI, dJ, dK, bs, bt, dL, dM, e int32
	var bu, bv, bw, bx, dN, dO, O, by, aK, bz, bA, bB, bC, bD, dP, bE int32
	var dQ, bF, dR, dS, bG, bH, bI, bJ, dT, bK, dU, dV, bL, bM, dW, bN int32
	var dX, bO, dY, dZ, f, bP, d0, bQ, d1, bR, d2, d3, r, bS, bT, d4 int32
	var d5, P, bU, bV, bW, bX, bY, bZ, b0, d6, b1, d7, b2, d8, d9, j int32
	var ea, b3, eb, b4, ec, ed, n, ee, b5, ef, b6, eg, eh, s, ei, ej int32
	var Q, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ek, ch, ci, el, aL int32
	var em, x, cj, ck, en, eo, ep, cl, g, eq, cm, er, cn, es, et, t int32
	var co, cp, eu, ev, ew, R, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, aM, aN, aO, S, aP, cD, cE, y, z, A, B, cF, cG int32
	var C, D, E, T, U, V, cH, cI, F, G, W, X, cJ, cK, d, cL int32
	var u, Y, cM, cN, Z, cO, cP, aa, cQ, cR, ab, cS, cT, ac, cU, cV int32
	var ad, cW, cX, ae, cY, cZ, af, ag, ex, ey, ez, ah, c0, c1, ai, c2 int32
	var c3, aj, c4, c5, ak, c6, c7, al, c8, c9, am, da, db, an, dc, dd int32
	var de, H int32
	var aQ, eA, eB, eC, eD int64
	_, _, _ = dy, dB, ez
	v = 0
	df = m.G0
	b = df - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	I = m.G1
	eA = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eD
	if l3 == v {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto g
	}
	if ao == 0 {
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
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30434
	dy = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto ad
	}
	bn = w + 6331
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	if l2 < 4 {
		goto af
	}
	bo = 7
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	dz = m.G10
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, w+123345, b)
	a = m.M
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ai == 0 {
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c2 {
		goto h
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c3
	if c3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
h:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c4 {
		goto i
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5
	if c5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak == 0 {
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c6 {
		goto j
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c7
	if c7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if am == 0 {
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < da {
		goto l
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = db
	if db != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an == 0 {
		goto m
	}
	dc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dc {
		goto m
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dd
	if dd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
m:
	de = m.G1
	Fn10781(m, de+99306, 1251, de+933)
	a = m.M
	H = 0
d:
	m.G0 = b + 128
	return H
g:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ah == 0 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c0 {
		goto c
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c1
	if c1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 30434
	ex = m.G10
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, ag+123345, b+32)
	a = m.M
	goto g
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto ah
	}
	dC = m.G1
	dD = m.G6
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	m.Env.PyErr_SetString(m, dE, dC+54851)
	a = m.M
	d = 1253
a:
	cL = m.G1
	Fn10781(m, cL+99306, d, cL+933)
	a = m.M
	u = 0
E:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cO {
		goto o
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cP
	if cP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aa == 0 {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto p
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
p:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab == 0 {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cS {
		goto q
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cT
	if cT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ac == 0 {
		goto r
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		goto r
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ad == 0 {
		goto s
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cW {
		goto s
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cX
	if cX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ae == 0 {
		H = u
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cY {
		H = u
		goto d
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cZ
	if cZ != 0 {
		H = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	H = u
	goto d
w:
	az = 0
	switch l2 + -4 {
	case 0:
		aA = v
		aB = az
		aC = az
		goto F
	case 1:
		ba = az
		bb = v
		goto G
	case 2:
		a8 = v
		goto H
	case 3:
		goto ai
	default:
		goto ac
	}
x:
	dg = m.G1
	dh = Fn10947(m, l3, l1+l2<<2, b+64, b+96, l2, ao, dg+103078)
	a = m.M
	if dh < 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aY != 0 {
		o = aY
		goto aj
	}
	di = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aZ {
		goto ak
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aZ + 1
ak:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	o = a0
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a1 != 0 {
		p = a1
		goto al
	}
	dk = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < a2 {
		goto am
	}
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(dl))) = a2 + 1
am:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	p = a3
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a4 != 0 {
		q = a4
		goto an
	}
	dm = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < a5 {
		goto ao
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = a5 + 1
ao:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	q = a6
an:
	if 3 < uint32(l2) {
		k = q
		h = o
		i = p
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if do != 0 {
		goto ap
	}
	af = l2
	goto e
y:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aX {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aX + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	goto x
z:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aW + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	goto y
A:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aV + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	goto z
B:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aU + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	goto A
C:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aT + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	goto B
D:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	goto C
ab:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aR + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	goto D
ap:
	aw = l2 + 1
	if aw == 4 {
		k = q
		h = o
		i = p
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b+96+aw<<2)))
	if dp == 0 {
		af = aw
		goto e
	}
	ax = l2 + 2
	if ax == 4 {
		k = q
		h = o
		i = p
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b+96+ax<<2)))
	if dq == 0 {
		af = ax
		goto e
	}
	ay = l2 + 3
	if ay == 4 {
		k = q
		h = o
		i = p
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b+96+ay<<2)))
	if dr == 0 {
		af = ay
		goto e
	}
	k = q
	h = o
	i = p
	goto b
F:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bd {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bd + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < be {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = be + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bf + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bg + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	if aB != 0 {
		aH = aB
		goto aB
	}
	ds = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < bh {
		goto aC
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = bh + 1
aC:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	aH = bi
aB:
	if aC != 0 {
		aI = aC
		goto aD
	}
	du = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bj {
		goto aE
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bj + 1
aE:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
	aI = bk
aD:
	if aA != 0 {
		k = aA
		h = aH
		i = aI
		goto b
	}
	dw = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < bl {
		goto aF
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = bl + 1
aF:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	k = bm
	h = aH
	i = aI
	goto b
G:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bc + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	aA = bb
	aB = L
	aC = ba
	goto F
H:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a9 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	ba = K
	bb = a8
	goto G
ai:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	a8 = J
	goto H
ad:
	bn = w + 7301
	goto ae
af:
	bo = 4
	goto ag
ah:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bp + 1
aJ:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bq = b + 68
	br = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[90])))
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[91])))
	if aJ != dI {
		goto aK
	}
	bs = 24
aL:
	bt = *(*int32)(unsafe.Add(a, uint32(N+bs)))
	if bt == 0 {
		goto I
	}
	dL = m.T0[bt].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, bq, -2147483646, 0)
	a = m.M
	e = dL
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bw = 1253
	if e == 0 {
		d = bw
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bx + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dH
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	O = m.Env.PyObject_VectorcallMethod(m, dO, b+64, int32(-2147483643), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto t
	}
	aK = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		bA = aK
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto t
	}
	bA = bz
aO:
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if O == 0 {
		d = bw
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto K
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
K:
	dP = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[93])))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dQ)+76))
	if bF == 0 {
		goto aP
	}
	dR = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, c, bE, h)
	a = m.M
	bG = dR
aQ:
	if 0 <= bG {
		goto aR
	}
	d = 1254
	goto a
I:
	dM = m.Env.PyObject_VectorcallDict(m, N, bq, int32(-2147483646), int32(0))
	a = m.M
	e = dM
	goto aM
aK:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+85)))
	if dJ&8 == 0 {
		goto I
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	bs = dK
	goto aL
aP:
	dS = m.Env.PyObject_SetAttr(m, c, bE, h)
	a = m.M
	bG = dS
	goto aQ
aR:
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[94])))
	bJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[95])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dT)+76))
	if bK == 0 {
		goto aS
	}
	dU = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, c, bJ, bI)
	a = m.M
	bL = dU
aT:
	if 0 <= bL {
		goto aU
	}
	d = 1255
	goto a
aS:
	dV = m.Env.PyObject_SetAttr(m, c, bJ, bI)
	a = m.M
	bL = dV
	goto aT
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
aV:
	dW = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[96])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bO == 0 {
		goto aW
	}
	dY = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	f = dY
aX:
	if f != 0 {
		goto aY
	}
	bP = 0
	y = 1256
	z = c
	A = bP
	B = bP
L:
	cF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cF {
		C = y
		D = A
		E = B
		goto u
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cG
	if cG != 0 {
		C = y
		D = A
		E = B
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	C = y
	D = A
	E = B
u:
	if E == 0 {
		F = C
		G = D
		goto v
	}
	T = C
	U = D
	V = E
aZ:
	cH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cH {
		F = T
		G = U
		goto v
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cI
	if cI != 0 {
		F = T
		G = U
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	F = T
	G = U
v:
	if G == 0 {
		d = F
		goto a
	}
	W = F
	X = G
a0:
	cJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cJ {
		d = W
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cK
	if cK != 0 {
		d = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	d = W
	goto a
aW:
	dZ = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	f = dZ
	goto aX
aY:
	d0 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[97])))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bR == 0 {
		goto a1
	}
	d2 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, f, bQ)
	a = m.M
	r = d2
a2:
	if r != 0 {
		goto a3
	}
	cz = 1256
	cA = c
	cB = f
	cC = 0
a4:
	aM = cz
	aN = cA
	aO = 0
	S = cB
	aP = cC
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cD {
		goto M
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cE
	if cE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	if aN == 0 {
		C = aM
		D = aO
		E = aP
		goto u
	}
	y = aM
	z = aN
	A = aO
	B = aP
	goto L
a1:
	d3 = m.Env.PyObject_GetAttr(m, f, bQ)
	a = m.M
	r = d3
	goto a2
a3:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[98])))
	P = m.Env.PyObject_VectorcallMethod(m, d5, b+64, int32(-2147483645), int32(0))
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	if P == 0 {
		d = 1256
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + 1
a6:
	d6 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[99])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if b2 == 0 {
		goto a7
	}
	d8 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, c, b1)
	a = m.M
	j = d8
a8:
	if j != 0 {
		goto a9
	}
	W = 1258
	X = c
	goto a0
a7:
	d9 = m.Env.PyObject_GetAttr(m, c, b1)
	a = m.M
	j = d9
	goto a8
a9:
	ea = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[100])))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if b4 == 0 {
		goto ba
	}
	ec = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	n = ec
bb:
	if n != 0 {
		goto bc
	}
	y = 1258
	z = j
	A = c
	B = 0
	goto L
ba:
	ed = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	n = ed
	goto bb
bc:
	ee = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[101])))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if b6 == 0 {
		goto bd
	}
	eg = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	s = eg
be:
	if s != 0 {
		goto bf
	}
	aM = 1258
	aN = j
	aO = c
	S = n
	aP = 0
	goto a5
bd:
	eh = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	s = eh
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, ej, b+64, int32(-2147483644), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto S
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	if Q == 0 {
		d = 1258
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
V:
	ek = m.G5
	if i == ek {
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
bg:
	ci = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[102])))
	aL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[103])))
	em = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, el, aL, em)
	a = m.M
	if x == 0 {
		goto bh
	}
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cj {
		g = x
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cj + 1
	g = x
W:
	eq = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[104])))
	er = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if cn == 0 {
		goto bi
	}
	es = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, g, cm)
	a = m.M
	t = es
bj:
	if t != 0 {
		goto bk
	}
	cz = 1261
	cA = 0
	cB = g
	cC = c
	goto a4
X:
	T = 1261
	U = 0
	V = c
	goto aZ
f:
	cw = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < cx {
		u = cw
		goto E
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = cx + 1
	u = cy
	goto E
bh:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto bl
	}
	en = m.G11
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, ck, eo)
	a = m.M
	if ep == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cl = Fn10802(m, aL)
	a = m.M
	if cl == 0 {
		goto X
	}
	g = cl
	goto W
bi:
	et = m.Env.PyObject_GetAttr(m, g, cm)
	a = m.M
	t = et
	goto bj
bk:
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	R = m.Env.PyObject_VectorcallMethod(m, ew, b+64, int32(-2147483644), int32(0))
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto Z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cs {
		goto aa
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ct
	if ct != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	if R == 0 {
		d = 1261
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cu {
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cv
	if cv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto f
}
func Fn11960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, dB, b, p, a0, F, dC, at, t, dD, a1, au, a2, av, a3, dE int32
	var G, j, k, a4, dF, aw, dG, P, a5, a6, dH, dI, dJ, a7, ax, q int32
	var dK, a8, dL, a9, dM, dN, ay, ba, bb, bc, bd, dO, az, dP, Q, be int32
	var bf, dQ, dR, dS, bg, i, dT, bh, dU, dV, dW, dX, bi, dY, dZ, d0 int32
	var d1, d2, aA, aB, bj, bk, bl, bm, bn, H, u, bo, d3, d4, d5, v int32
	var bp, d6, bq, br, bs, bt, bu, bv, I, bw, bx, by, d7, bz, d8, d9 int32
	var ea, w, eb, ec, J, R, bA, bB, aC, aD, bC, bD, X, r, x, Y int32
	var ed, bE, S, bF, bG, bH, bI, bJ, bK, bL, Z, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, aa, bY, y, z, A, ab, bZ, b0, b1 int32
	var b2, b3, b4, ac, b5, b6, b7, b8, b9, ca, cb, cc, ee, c, ef, B int32
	var eg, g, eh, ei, ej, T, aE, aF, cd, ce, aG, aH, cf, aI, ek, aJ int32
	var cg, el, ch, aK, ci, aL, aM, cj, ck, aN, cl, em, d, ad, en, eo int32
	var cm, cn, co, K, ae, af, ep, eq, ag, cp, cq, cr, cs, ct, cu, aO int32
	var cv, er, ah, C, s, es, cw, et, eu, ev, ew, ex, aP, cx, aQ, cy int32
	var ey, cz, aR, cA, ez, eA, aS, cB, l, cC, D, cD, eB, eC, eD, eE int32
	var cE, cF, eF, eG, e, cG, cH, eH, eI, eJ, eK, eL, cI, cJ, cK, cL int32
	var E, cM, eM, eN, eO, eP, cN, eQ, eR, ai, cO, cP, eS, cQ, cR, cS int32
	var aj, eT, L, eU, ak, cT, cU, cV, cW, cX, cY, aT, eV, aU, aV, cZ int32
	var c0, f, h, c1, n, aW, eW, c2, c3, aX, c4, U, c5, aY, c6, V int32
	var W, c7, c8, c9, da, al, db, dc, dd, de, df, dg, N, am, an, eX int32
	var eY, ao, dh, di, dj, dk, dl, dm, o, dn, ap, do, dp, dq, dr, ds int32
	var dt, aq, du, dv, ar, dw, dx, as, dy, dz, dA, aZ int32
	_, _, _, _, _, _, _, _ = dW, d0, ea, eq, eD, eO, eU, eY
	O = 0
	dB = m.G0
	b = dB - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a0 = b + 80
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(F)+92))
	at = dC
ai:
	t = *(*int32)(unsafe.Add(a, uint32(at)))
	if t == 0 {
		goto aj
	}
	dD = m.G5
	if t != dD {
		goto ak
	}
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if a1 != 0 {
		at = a1
		goto ai
	}
	au = 0
	G = au
	j = au
	k = au
al:
	a4 = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[105])))
	aw = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[106])))
	dG = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aw, dG)
	a = m.M
	if P == 0 {
		goto am
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a5 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a5 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	q = P
ao:
	dK = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[107])))
	dL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if a9 == 0 {
		goto ap
	}
	dM = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, q, a8)
	a = m.M
	ay = dM
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	if ay == 0 {
		aa = q
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto O
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	bd = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[105])))
	az = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[108])))
	dP = *(*int32)(unsafe.Add(a, uint32(az)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dO, az, dP)
	a = m.M
	if Q == bc {
		goto ar
	}
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < be {
		i = Q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = be + 1
	i = Q
P:
	dT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if dT != 0 {
		goto as
	}
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh + 46983
	dU = m.G15
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, bh+76954, b+32)
	a = m.M
at:
	bX = 0
	y = bX
	z = i
	A = bX
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab == 0 {
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bZ {
		goto h
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b0
	if b0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
	if y == b1 {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b2 {
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b3
	if b3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == b4 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b7
	if A == b7 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	cc = *(*int32)(unsafe.Add(a, uint32(F)+88))
	if cc != 0 {
		goto au
	}
	c = 0
av:
	ef = m.G74
	B = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = m.G75
	if c == B {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(eg)))
	if c == g {
		goto m
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+84))
	if -1 < ei {
		goto Q
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ej&64 == 0 {
		goto Q
	}
	if B == 0 {
		goto aw
	}
	T = 1
	if c == B {
		d = T
		goto a
	}
	if c == g {
		d = T
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aE != 0 {
		goto ax
	}
	aF = c
ay:
	if aF == 0 {
		goto az
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aF)+128))
	if cd != B {
		aF = cd
		goto ay
	}
	d = T
a:
	ad = d
n:
	cm = ad
aA:
	if cm == 0 {
		goto aB
	}
m:
	cn = m.G1
	Fn11698(m, cn+60489, 1030, cn+1714)
	a = m.M
	Fn11877(m, F, b+108, b+100, b+104)
	a = m.M
	co = m.Env.PyThreadState_Get(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if af == 0 {
		goto R
	}
	ep = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if ep == K {
		goto R
	}
	eq = m.Env.PyException_SetTraceback(m, af, K)
	a = m.M
R:
	ag = *(*int32)(unsafe.Add(a, uint32(co)+88))
	*(*int32)(unsafe.Add(a, uint32(co)+88)) = af
	if ag == 0 {
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq
	if cq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	if ae == 0 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto p
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	if K == 0 {
		goto q
	}
	ct = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ct {
		goto q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cu
	if cu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	o = 1032
b:
	dn = *(*int32)(unsafe.Add(a, uint32(F)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = G
	if ap == 0 {
		goto r
	}
	do = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < do {
		goto r
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dp
	if dp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dq {
		goto s
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dr
	if dr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if k == 0 {
		goto t
	}
	ds = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ds {
		goto t
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	if dt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		goto u
	}
	du = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < du {
		goto u
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dv
	if dv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
u:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ar == 0 {
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dw {
		goto v
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dx
	if dx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
v:
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as == 0 {
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dy {
		goto w
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dz
	if dz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
w:
	dA = m.G1
	Fn11698(m, dA+60489, o, dA+1714)
	a = m.M
	aZ = 0
S:
	m.G0 = b + 112
	return aZ
ak:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a2 + 1
aC:
	av = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a3 + 1
aD:
	dE = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	G = t
	j = av
	k = dE
	goto al
d:
	bY = 0
	y = aa
	z = bY
	A = bY
	goto g
x:
	aa = 0
	goto d
am:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto T
	}
	dH = m.G11
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, a6, dI)
	a = m.M
	if dJ != 0 {
		goto aE
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	aa = a7
	goto d
T:
	ax = Fn11701(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	if ax == 0 {
		goto x
	}
	q = ax
	goto ao
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
ap:
	dN = m.Env.PyObject_GetAttr(m, q, a8)
	a = m.M
	ay = dN
	goto aq
ar:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aF
	}
	dQ = m.G11
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bf, dR)
	a = m.M
	if dS == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bg = Fn11701(m, az)
	a = m.M
	if bg == 0 {
		goto x
	}
	i = bg
	goto P
as:
	dX = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if dX == 0 {
		bi = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi + 43267
		dY = m.G15
		dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
		d0 = m.Env.PyErr_Format(m, dZ, bi+76954, b+48)
		a = m.M
		goto at
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d2 = m.G43
	if d1 == d2 {
		goto aG
	}
	bn = a0
	H = i
	u = 0
	bo = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d3
	d5 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[109])))
	if v == 0 {
		bx = H
		by = u
		goto aI
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bp + 1
aJ:
	d6 = m.Env.PyObject_Vectorcall(m, H, bn, bo, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d6
	if u == 0 {
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bs {
		goto U
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bt
	if bt != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		goto V
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bv
	if bv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I != 0 {
		goto aK
	}
	bw = 0
	bx = bw
	by = bw
aI:
	y = 0
	z = bx
	A = by
	goto g
aG:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bj {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bj + 1
aL:
	bk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bk {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bk + 1
aM:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto W
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	bn = b + 76
	H = aA
	u = aB
	bo = 2
	goto aH
aK:
	d7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if d7 == 0 {
		bz = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = bz + 75139
		d8 = m.G15
		d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
		ea = m.Env.PyErr_Format(m, d9, bz+76954, b+64)
		a = m.M
		aa = I
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ec = m.G43
	if eb == ec {
		goto aN
	}
	X = a0
	r = 0
	x = w
	Y = -2147483646
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	ed = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ed
	bE = 0
	S = Fn11686(m, x, X, Y, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	if r == bE {
		goto A
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto A
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bH {
		goto X
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bI
	if bI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		goto Y
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	if S == Z {
		y = bJ
		z = Z
		A = Z
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		goto Z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bN
	if bN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	if j == 0 {
		goto B
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto B
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if G == 0 {
		goto C
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto C
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	if k == 0 {
		goto D
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto D
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		aZ = bU
		goto S
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	aZ = bW
	goto S
aN:
	J = *(*int32)(unsafe.Add(a, uint32(w)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bA + 1
aO:
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bB + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	aC = 3
	aD = b + 76
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		X = aD
		r = R
		x = J
		Y = aC
		goto z
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		X = aD
		r = R
		x = J
		Y = aC
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	X = aD
	r = R
	x = J
	Y = aC
	goto z
au:
	ee = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	c = ee
	goto av
aB:
	cv = *(*int32)(unsafe.Add(a, uint32(F)+88))
	er = m.G70
	ah = 1030
	if cv == 0 {
		o = ah
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	s = *(*int32)(unsafe.Add(a, uint32(er)))
	if C == s {
		goto E
	}
	es = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(es)+84))
	if cw&67108864 == 0 {
		goto aQ
	}
	et = Fn11706(m, C, s)
	a = m.M
	aS = et
aa:
	if aS == 0 {
		o = ah
		goto b
	}
E:
	cB = m.G1
	Fn11698(m, cB+60489, 1030, cB+1714)
	a = m.M
	Fn11877(m, F, b+104, b+100, b+108)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cC {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cC + 1
aR:
	D = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if D != 0 {
		goto aS
	}
	cD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cD + 75139
	eB = m.G15
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, cD+76954, b)
	a = m.M
	eE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f = eE
	h = 1034
c:
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+92))
	n = *(*int32)(unsafe.Add(a, uint32(c1)))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(c1))) = aW
	if n == aW {
		goto aT
	}
	eW = m.G5
	if n != eW {
		goto aU
	}
aT:
	if n == 0 {
		goto F
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto F
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c3
	if c3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	c6 = 0
	V = c6
	W = c6
	c7 = aW
aV:
	Fn11877(m, f, b+96, b+92, b+88)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c8 {
		goto ab
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c9
	if c9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	da = *(*int32)(unsafe.Add(a, uint32(f)+92))
	al = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = c7
	if al == 0 {
		goto G
	}
	db = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < db {
		goto G
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dc
	if dc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
G:
	if V == 0 {
		goto H
	}
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dd {
		goto H
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = de
	if de != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
H:
	if W == 0 {
		goto I
	}
	df = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < df {
		goto I
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dg
	if dg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	am = *(*int32)(unsafe.Add(a, uint32(b)+96))
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if an == 0 {
		goto ac
	}
	eX = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if eX == N {
		goto ac
	}
	eY = m.Env.PyException_SetTraceback(m, an, N)
	a = m.M
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = an
	if ao == 0 {
		goto J
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dh {
		goto J
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = di
	if di != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
J:
	if am == 0 {
		goto K
	}
	dj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dj {
		goto K
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dk
	if dk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	if N == 0 {
		o = h
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dl {
		o = h
		goto b
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dm
	if dm != 0 {
		o = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	o = h
	goto b
Q:
	en = m.Env.PyErr_GivenExceptionMatches(m, c, B)
	a = m.M
	if en != 0 {
		goto m
	}
	eo = m.Env.PyErr_GivenExceptionMatches(m, c, g)
	a = m.M
	cm = eo
	goto aA
aw:
	ch = 1
	if c == g {
		d = ch
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aK == 0 {
		goto aW
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if 1 <= ci {
		goto aX
	}
	ad = 0
	goto n
az:
	ek = m.G14
	if B == ek {
		d = T
		goto a
	}
	aJ = c
aY:
	if aJ == 0 {
		goto aZ
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aJ)+128))
	if cg != g {
		aJ = cg
		goto aY
	}
	d = T
	goto a
ax:
	ce = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if !(1 <= ce) {
		ad = 0
		goto n
	}
	aG = aE + 16
	aH = ce + -1
a0:
	cf = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = base.B2i32(cf == B) | base.B2i32(cf == g)
	if aI != 0 {
		d = aI
		goto a
	}
	if aH != 0 {
		aG = aG + 4
		aH = aH + -1
		goto a0
	}
	d = aI
	goto a
aZ:
	el = m.G14
	ad = base.B2i32(g == el)
	goto n
aW:
	aN = c
a1:
	if aN == 0 {
		goto a2
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aN)+128))
	if cl != g {
		aN = cl
		goto a1
	}
	d = ch
	goto a
aX:
	aL = aK + 16
	aM = ci + -1
a3:
	cj = *(*int32)(unsafe.Add(a, uint32(aL)))
	ck = base.B2i32(cj == g)
	if cj == g {
		d = ck
		goto a
	}
	if aM != 0 {
		aL = aL + 4
		aM = aM + -1
		goto a3
	}
	d = ck
	goto a
a2:
	em = m.G14
	d = base.B2i32(g == em)
	goto a
aQ:
	eu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+84))
	if -1 < ev {
		goto e
	}
	if -1 < cw {
		goto e
	}
	ew = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if ew&1073741824 == 0 {
		goto e
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if ex&64 == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if aP == 0 {
		goto a4
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if cx < 1 {
		o = ah
		goto b
	}
	aQ = aP + 16
	cy = cx
a5:
	ey = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ey == s {
		goto E
	}
	cz = cy + -1
	if cz == 0 {
		o = ah
		goto b
	}
	aQ = aQ + 4
	cy = cz
	goto a5
e:
	eA = m.Env.PyErr_GivenExceptionMatches(m, C, s)
	a = m.M
	aS = eA
	goto aa
a4:
	aR = C
a6:
	if aR == 0 {
		goto a7
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aR)+128))
	if cA != s {
		aR = cA
		goto a6
	}
	goto E
a7:
	ez = m.G14
	aS = base.B2i32(s == ez)
	goto aa
aS:
	cE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cE {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cE + 1
a8:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cF
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	e = m.Env.PyObject_VectorcallMethod(m, eG, b+76, int32(-2147483647), cF)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cG {
		goto ad
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cH
	if cH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	if e == 0 {
		eH = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = eH
		h = 1034
		goto c
	}
	eI = m.G31
	if e == eI {
		goto ae
	}
	eJ = m.G30
	if e == eJ {
		goto ae
	}
	eK = m.G5
	if e != eK {
		goto a9
	}
ae:
	eL = m.G31
	cJ = base.B2i32(e == eL)
ba:
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	if cJ == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if E != 0 {
		goto bb
	}
	cM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cM + 75139
	eM = m.G15
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, cM+76954, b+16)
	a = m.M
	eP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f = eP
	h = 1035
	goto c
bc:
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = 1034
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cZ {
		f = aU
		h = aV
		goto c
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c0
	if c0 != 0 {
		f = aU
		h = aV
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = aU
	h = aV
	goto c
a9:
	cI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cI < 0 {
		goto bc
	}
	cJ = cI
	goto ba
f:
	cS = m.Env.PyThreadState_Get(m)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eT == L {
		goto bd
	}
	eU = m.Env.PyException_SetTraceback(m, l, L)
	a = m.M
bd:
	ak = *(*int32)(unsafe.Add(a, uint32(cS)+88))
	*(*int32)(unsafe.Add(a, uint32(cS)+88)) = l
	if ak == 0 {
		goto L
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cT {
		goto L
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cU
	if cU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	if aj == 0 {
		goto M
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto M
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
M:
	if L == 0 {
		goto N
	}
	cX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cX {
		goto N
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cY
	if cY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	eV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f = eV
	h = 1036
	goto c
bb:
	cN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cN {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cN + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	ai = m.Env.PyObject_VectorcallMethod(m, eR, b+76, int32(-2147483646), int32(0))
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cO {
		goto ag
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cP
	if cP != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	if ai == 0 {
		eS = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = eS
		h = 1035
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cQ {
		goto f
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cR
	if cR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto f
aU:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < c4 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = c4 + 1
bf:
	U = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if U != 0 {
		goto bg
	}
	aY = 0
ah:
	V = aX
	W = aY
	c7 = n
	goto aV
bg:
	c5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c5 {
		aY = U
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c5 + 1
	aY = U
	goto ah
}
func Fn12787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var di, b, K, dj, ah, ai, aH, aj, aI, ak, aJ, dk, dl, aK, dm, aL int32
	var dn, aM, al, aN, do, aO, dp, aP, am, aQ, dq, aR, dr, aS, an, aT int32
	var ds, L, aU, ao, aV, dt, aW, du, aX, ap, dv, N, dw, dx, dy, O int32
	var aY, aZ, aq, P, a0, a1, Q, a2, ar, as, at, a3, dz, a4, dA, a5 int32
	var a6, dB, a7, dC, a8, a9, dD, ba, dE, dF, dG, R, bb, dH, bc, dI int32
	var bd, dJ, g, s, au, av, aw, l, be, bf, bg, dK, ax, dL, x, bh int32
	var u, dM, bi, bj, bk, dN, dO, dP, S, bl, bm, T, bn, bo, U, bp int32
	var bq, V, br, bs, W, bt, bu, bv, bw, dQ, dR, dS, bx, n, dT, dU int32
	var ay, az, by, bz, bA, bB, bC, y, v, bD, f, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, dV, aA, dW, z, bM, bN, dX, dY, dZ, bO, o, d0, d1 int32
	var aB, aC, bP, bQ, bR, bS, A, w, bT, bU, B, bV, bW, bX, bY, bZ int32
	var b0, b1, d2, b2, d3, d4, d5, d6, C, b3, d7, d8, b4, D, b5, d9 int32
	var b6, ea, b7, b8, eb, ec, b9, ca, cb, cc, cd, ce, cf, h, i, ed int32
	var ee, ef, eg, cg, ch, ci, cj, eh, ei, ck, cl, cm, cn, co, j, cp int32
	var ej, aD, ek, E, cq, cr, el, em, en, cs, p, eo, ct, ep, cu, eq int32
	var er, q, cv, cw, es, et, aE, aF, cx, cy, cz, cA, cB, k, r, cC int32
	var eu, t, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, X, F, G, H, cS, Y, cT, cU, cV, cW, cX, cY, cZ, c0, c int32
	var d, e, c1, Z, I, aa, c2, c3, c4, c5, ab, c6, c7, ac, c8, c9 int32
	var ad, da, db, ae, dc, dd, af, de, df, ag, dg, dh, J int32
	var aG, ev, ew, ex int64
	_, _, _ = dy, dM, dP
	di = m.G0
	b = di - 128
	m.G0 = b
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	K = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dj
	ev = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ex
	if l3 == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto d
	}
	if ah == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 83088
	dM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ah
	}
	bi = u + 6331
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	if l2 < 1 {
		goto aj
	}
	bj = 3
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	if l2 < 1 {
		goto al
	}
	bk = u + 30434
am:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	dN = m.G10
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, u+123345, b)
	a = m.M
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if S == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bm
	if bm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < br {
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bs
	if bs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if W == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	bv = m.G1
	Fn12714(m, bv+83081, 235, bv+3029)
	a = m.M
	J = 0
c:
	m.G0 = b + 128
	return J
z:
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		goto A
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	c4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c4 {
		goto B
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c5
	if c5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ab == 0 {
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c6 {
		goto j
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c7
	if c7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == 0 {
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < da {
		goto l
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = db
	if db != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		goto m
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dc {
		goto m
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dd
	if dd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af == 0 {
		goto n
	}
	de = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < de {
		goto n
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = df
	if df != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag == 0 {
		J = I
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dg {
		J = I
		goto c
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dh
	if dh != 0 {
		J = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	J = I
	goto c
a:
	c1 = m.G1
	Fn12714(m, c1+83081, d, c1+3029)
	a = m.M
	Z = c
	I = 0
	aa = e
	goto z
o:
	dT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dU = m.G43
	if dT == dU {
		goto an
	}
	bC = b + 68
	y = n
	v = 0
	bD = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	f = Fn12713(m, y, bC, bD)
	a = m.M
	if v == 0 {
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
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto C
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	if bH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	if f != 0 {
		goto ap
	}
	c = l
	d = 237
	e = g
	goto a
aq:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto D
	}
	dQ = m.G11
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bw, dR)
	a = m.M
	if dS != 0 {
		goto ar
	}
	c = l
	d = 237
	e = g
	goto a
q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = be + 1
as:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bf + 1
at:
	bg = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[117])))
	ax = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[118])))
	dL = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, dK, ax, dL)
	a = m.M
	if x == 0 {
		goto aq
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		n = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bh + 1
	n = x
	goto o
v:
	aq = 0
	switch l2 + -1 {
	case 0:
		ar = aq
		as = aq
		goto E
	case 1:
		a1 = aq
		goto F
	case 2:
		goto au
	default:
		goto ag
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ
	if aZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto b
w:
	dk = m.G1
	dl = Fn12760(m, l3, l1+l2<<2, b+64, b+96, l2, ah, dk+83088)
	a = m.M
	if dl < 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aK != 0 {
		al = aK
		goto av
	}
	dm = m.G30
	aL = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aL {
		goto aw
	}
	dn = m.G30
	*(*int32)(unsafe.Add(a, uint32(dn))) = aL + 1
aw:
	aM = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	al = aM
av:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN != 0 {
		am = aN
		goto ax
	}
	do = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < aO {
		goto ay
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = aO + 1
ay:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	am = aP
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ != 0 {
		an = aQ
		goto az
	}
	dq = m.G31
	aR = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aR {
		goto aA
	}
	dr = m.G31
	*(*int32)(unsafe.Add(a, uint32(dr))) = aR + 1
aA:
	aS = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	an = aS
az:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aT != 0 {
		ao = aT
		goto aB
	}
	ds = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[116])))
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aU + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	ao = L
aB:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aV != 0 {
		ap = aV
		goto aD
	}
	dt = m.G30
	aW = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < aW {
		goto aE
	}
	du = m.G30
	*(*int32)(unsafe.Add(a, uint32(du))) = aW + 1
aE:
	aX = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	ap = aX
aD:
	if l2 != 0 {
		g = am
		s = al
		au = an
		av = ao
		aw = ap
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dv != 0 {
		g = am
		s = al
		au = an
		av = ao
		aw = ap
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 83088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 123923
	dw = m.G10
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, N+123345, b+32)
	a = m.M
	goto d
x:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aJ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aJ + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	goto w
y:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	goto x
af:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	goto y
E:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a3 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	if as != 0 {
		a6 = as
		goto aJ
	}
	dz = m.G30
	a4 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < a4 {
		goto aK
	}
	dA = m.G30
	*(*int32)(unsafe.Add(a, uint32(dA))) = a4 + 1
aK:
	a5 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	a6 = a5
aJ:
	if ar != 0 {
		a9 = ar
		goto aL
	}
	dB = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < a7 {
		goto aM
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = a7 + 1
aM:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = a8
aL:
	dD = m.G31
	ba = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < ba {
		goto aN
	}
	dE = m.G31
	*(*int32)(unsafe.Add(a, uint32(dE))) = ba + 1
aN:
	dF = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dF
	dG = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[116])))
	bb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bb {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bb + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	dH = m.G30
	bc = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bc {
		goto aP
	}
	dI = m.G30
	*(*int32)(unsafe.Add(a, uint32(dI))) = bc + 1
aP:
	bd = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	dJ = m.G31
	g = a9
	s = a6
	au = dJ
	av = R
	aw = bd
	goto q
F:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a2 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a2 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	ar = a1
	as = Q
	goto E
au:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a0 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	a1 = P
	goto F
ah:
	bi = u + 7301
	goto ai
aj:
	bj = 1
	goto ak
al:
	bk = u + 123923
	goto am
D:
	bx = Fn12720(m, ax)
	a = m.M
	if bx != 0 {
		n = bx
		goto o
	}
	c = l
	d = 237
	e = g
	goto a
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
an:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	by = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < by {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = by + 1
aS:
	bz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bz {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bz + 1
aT:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	bC = b + 64
	y = ay
	v = az
	bD = 2
	goto ao
ap:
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
	bK = m.G5
	if g != bK {
		goto aU
	}
	h = f
	i = bK
aV:
	ed = m.G31
	if s == ed {
		goto I
	}
	ee = m.G30
	if s == ee {
		goto I
	}
	ef = m.G5
	if s != ef {
		goto aW
	}
I:
	eg = m.G31
	ch = base.B2i32(s == eg)
aX:
	if ch == 0 {
		j = h
		goto J
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ci {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ci + 1
aY:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ck = m.Env.PyObject_VectorcallMethod(m, ei, b+64, int32(-2147483647), cj)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cl {
		goto K
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cm
	if cm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	if ck != 0 {
		goto aZ
	}
	c = h
	d = 245
	e = i
	goto a
r:
	c = f
	d = 242
	e = g
	goto a
L:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	c = cX
	d = cY
	e = cZ
	goto a
M:
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		goto N
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cU
	if cU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	if cS != 0 {
		c = F
		d = G
		e = H
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cV {
		c = F
		d = G
		e = H
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cW
	if cW != 0 {
		c = F
		d = G
		e = H
		goto a
	}
	cX = F
	cY = G
	cZ = H
	c0 = Y
	goto L
O:
	X = f
	F = f
	G = 243
	H = B
	cS = cQ
	Y = cR
	goto M
aU:
	bL = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[117])))
	aA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[118])))
	dW = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aA, dW)
	a = m.M
	if z == 0 {
		goto a0
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		o = z
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bM + 1
	o = z
P:
	d0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d1 = m.G43
	if d0 == d1 {
		goto a1
	}
	A = o
	w = 0
	bT = b + 68
	bU = -2147483647
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	B = Fn12713(m, A, bT, bU)
	a = m.M
	if w == 0 {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bV {
		goto s
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bW
	if bW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if B == 0 {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bZ {
		goto R
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b1 + 1
a3:
	d2 = m.G37
	b2 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < b2 {
		goto a4
	}
	d3 = m.G37
	*(*int32)(unsafe.Add(a, uint32(d3))) = b2 + 1
a4:
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[120])))
	d6 = m.G37
	C = m.Env.PyNumber_Add(m, d5, B)
	a = m.M
	if C != 0 {
		goto a5
	}
	cQ = 0
	cR = d6
	goto O
a0:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto a6
	}
	dX = m.G11
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bN, dY)
	a = m.M
	if dZ == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	bO = Fn12720(m, aA)
	a = m.M
	if bO == 0 {
		goto r
	}
	o = bO
	goto P
a1:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bP {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bP + 1
a7:
	bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bQ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bQ + 1
a8:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	A = aB
	w = aC
	bT = b + 64
	bU = 2
	goto a2
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	b3 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[122])))
	b4 = m.G37
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b4
	D = m.Env.PyObject_VectorcallMethod(m, d8, b+64, int32(-2147483645), int32(0))
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < b5 {
		goto T
	}
	d9 = m.G37
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = b6
	if b6 != 0 {
		goto T
	}
	ea = m.G37
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	if D == 0 {
		cQ = 1
		cR = 0
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	b9 = m.Env.PyObject_VectorcallMethod(m, ec, b+64, int32(-2147483646), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cc {
		goto W
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cd
	if cd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	if b9 == 0 {
		c = f
		d = 243
		e = B
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	h = b9
	i = B
	goto aV
aW:
	cg = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= cg {
		ch = cg
		goto aX
	}
	c = h
	d = 244
	e = i
	goto a
J:
	cp = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[117])))
	aD = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[124])))
	ek = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, ej, aD, ek)
	a = m.M
	if E == 0 {
		goto a9
	}
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		p = E
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cq + 1
	p = E
Y:
	eo = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[125])))
	ep = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if cu == 0 {
		goto ba
	}
	eq = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, p, ct)
	a = m.M
	q = eq
bb:
	if q != 0 {
		goto bc
	}
	X = p
	F = j
	G = 246
	H = i
	cS = 1
	Y = 0
	goto M
aZ:
	cn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cn {
		goto Z
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = co
	if co != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	j = ck
	goto J
a9:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto aa
	}
	el = m.G11
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, cr, em)
	a = m.M
	if en != 0 {
		goto bd
	}
	c = j
	d = 246
	e = i
	goto a
aa:
	cs = Fn12720(m, aD)
	a = m.M
	if cs != 0 {
		p = cs
		goto Y
	}
	c = j
	d = 246
	e = i
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
ba:
	er = m.Env.PyObject_GetAttr(m, p, ct)
	a = m.M
	q = er
	goto bb
bc:
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cv {
		goto ab
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cw
	if cw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	es = *(*int32)(unsafe.Add(a, uint32(q)+4))
	et = m.G43
	if es == et {
		goto be
	}
	cB = b + 64 | 4
	k = 0
	r = q
	cC = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	eu = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[126])))
	if t == 0 {
		goto bg
	}
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cD + 1
bh:
	cE = m.Env.PyObject_Vectorcall(m, r, cB, cC, t)
	a = m.M
	if k == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cF {
		goto t
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cG
	if cG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cH {
		goto ac
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cI
	if cI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	cJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cJ {
		goto ad
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cK
	if cK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	if cE != 0 {
		Z = j
		I = cE
		aa = i
		goto z
	}
	c = j
	d = 246
	e = i
	goto a
be:
	aE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cx + 1
bi:
	cy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cy {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cy + 1
bj:
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cz {
		goto ae
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cA
	if cA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	cB = b + 64
	k = aF
	r = aE
	cC = 2
	goto bf
bg:
	if k == 0 {
		goto u
	}
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cL {
		goto u
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cM
	if cM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	cN = *(*int32)(unsafe.Add(a, uint32(r)))
	if !(cN <= 1073741823) {
		c = j
		d = 246
		e = i
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cO
	cP = 246
	if cO != 0 {
		c = j
		d = cP
		e = i
		goto a
	}
	cX = j
	cY = cP
	cZ = i
	c0 = r
	goto L
}
func Fn13058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, dz, b, bs, ax, bt, aT, bu, aU, bv, aV, bw, dA, dB, aW, bx int32
	var aX, by, aY, bz, ay, dC, dD, dE, dF, dG, bA, bB, aZ, a0, dH, a1 int32
	var a2, E, F, dI, dJ, dK, dL, bC, dM, c, f, a3, a4, bD, dN, dO int32
	var a5, dP, dQ, dR, dS, dT, bE, bF, bG, dU, U, dV, bH, dW, dX, dY int32
	var dZ, d0, a6, bI, d1, d2, d3, d4, a7, d5, d6, d7, d8, v, az, aA int32
	var bJ, bK, w, G, V, aB, a8, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, d, d9, a9, ea, eb, ec, ed, ee, ef, eg, u, e int32
	var ba, bY, bZ, b0, eh, bb, ei, W, b1, b2, ej, ek, el, b3, h, b4 int32
	var em, bc, en, X, b5, b6, eo, ep, eq, b7, x, Y, b8, b9, ca, er int32
	var es, bd, be, cb, cc, cd, ce, H, Z, cf, cg, j, ch, ci, cj, ck int32
	var cl, cm, cn, et, bf, eu, aa, co, cp, ev, ew, ex, cq, k, ey, ez int32
	var bg, bh, cr, cs, ct, cu, ab, cv, I, cw, y, cx, cy, cz, cA, J int32
	var ac, bi, cB, eA, bj, eB, ad, cC, cD, eC, eD, eE, cE, g, cF, eF int32
	var bk, eG, ae, cG, cH, eH, eI, eJ, cI, z, af, cJ, cK, eK, eL, bl int32
	var bm, cL, cM, cN, cO, ag, K, cP, cQ, bn, cR, cS, cT, cU, cV, cW int32
	var cX, cY, ah, cZ, c0, aC, l, n, o, i, p, q, r, s, c1, c2 int32
	var bo, L, N, O, P, Q, R, S, c3, c4, ai, aj, ak, al, am, an int32
	var aD, aE, aF, aG, aH, aI, c5, c6, A, ao, ap, aJ, B, c7, c8, c9 int32
	var da, db, bp, aK, aL, dc, aq, ar, as, dd, de, C, D, df, dg, at int32
	var T, dh, di, dj, dk, t, aM, dl, dm, aN, dn, do, aO, dp, dq, au int32
	var aP, eM, eN, eO, aQ, dr, ds, aR, dt, du, aS, dv, dw, dx, av int32
	var eP, eQ int64
	var eR, bq, eS, eT, eU, dy, aw, eV, eW float64
	_, _ = dE, eO
	br = 0
	dz = m.G0
	b = dz - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bs = m.G1
	eP = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eQ
	if l3 == br {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto f
	}
	if ax == 0 {
		goto A
	}
	bt = l1 + l2<<2
	switch l2 {
	case 0:
		goto al
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 92758
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay + 30434
	dC = m.G10
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, ay+123345, b)
	a = m.M
g:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aR == 0 {
		goto p
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dt {
		goto p
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = du
	if du != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
p:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aS == 0 {
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dv {
		goto q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dw
	if dw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
q:
	dx = m.G1
	Fn12988(m, dx+92749, 99, dx+828)
	a = m.M
	av = 0
h:
	m.G0 = b + 96
	return av
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aQ == 0 {
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dr {
		goto g
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ds
	if ds != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 92758
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 30434
	eM = m.G10
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, aP+123345, b+32)
	a = m.M
	goto f
ao:
	au = F + 2
	goto b
ap:
	au = F + 3
	goto b
aq:
	au = l2 + a0
	goto b
i:
	dM = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[129])))
	if f == a3 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dN = m.G35
	if bD != dN {
		goto ar
	}
	eR = *(*float64)(unsafe.Add(a, uint32(f)+8))
	bq = eR
E:
	bG = base.F64_eq(bq, float64(0))
as:
	if bG != 0 {
		goto D
	}
	dU = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[130])))
	dV = m.G5
	if U == dV {
		goto F
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = m.G35
	if bH != dW {
		goto at
	}
	eS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eT = *(*float64)(unsafe.Add(a, uint32(U)+8))
	if base.F64_le(eS, eT) != 0 {
		goto r
	}
au:
	w = Fn13030(m, c, f)
	a = m.M
	if w != 0 {
		goto av
	}
	T = 105
c:
	dh = m.G1
	Fn12988(m, dh+92749, T, dh+828)
	a = m.M
	t = 0
d:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aM == 0 {
		goto s
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dl {
		goto s
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dm
	if dm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
s:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aN == 0 {
		goto t
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dn {
		goto t
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = do
	if do != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
t:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO == 0 {
		av = t
		goto h
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dp {
		av = t
		goto h
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dq
	if dq != 0 {
		av = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	av = t
	goto h
G:
	bA = 3
	bB = l2 & bA
	if bB == bA {
		a2 = l2
		goto aw
	}
	aZ = b + 64 + l2<<2
	a0 = 0
ax:
	dH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if dH == 0 {
		goto aq
	}
	a1 = a0 + 1
	if bB^a1 != 3 {
		aZ = aZ + 4
		a0 = a1
		goto ax
	}
	a2 = l2 + a1
aw:
	if uint32(l2) < 3 {
		goto i
	}
	E = b + 64 + a2<<2
	F = a2
ay:
	dI = *(*int32)(unsafe.Add(a, uint32(E)))
	if dI == 0 {
		au = F
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if dJ != 0 {
		goto az
	}
	au = F + 1
	goto b
al:
	dF = m.G1
	dG = Fn13028(m, l3, bt, b+80, b+64, l2, ax, dF+92758)
	a = m.M
	if dG < 0 {
		goto f
	}
	goto G
A:
	if l2 != 3 {
		goto an
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bx {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bx + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < by {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = by + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bz {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bz + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	goto i
B:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bw {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bw + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	dA = m.G1
	dB = Fn13028(m, l3, bt, b+80, b+64, l2, ax, dA+92758)
	a = m.M
	if dB < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto G
C:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bv {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	goto B
am:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bu {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bu + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	goto C
az:
	dK = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if dK == 0 {
		goto ao
	}
	dL = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if dL == 0 {
		goto ap
	}
	bC = F + 4
	if bC != 3 {
		E = E + 16
		F = bC
		goto ay
	}
	goto i
aG:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = di + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = c
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dj + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = c
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dk + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = c
	t = at
	goto d
D:
	at = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if at != 0 {
		goto aG
	}
	T = 101
	goto c
H:
	bF = Fn13039(m, bE)
	a = m.M
	if 0 <= bF {
		bG = bF
		goto as
	}
	T = 100
	goto c
aK:
	dT = m.Env.PyObject_RichCompare(m, f, a3, int32(2))
	a = m.M
	bE = dT
	goto H
aL:
	dQ = m.G35
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+100))
	dS = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, a3, f, 2)
	a = m.M
	bE = dS
	goto H
ar:
	dO = m.G36
	if bD != dO {
		goto aK
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a5&1 != 0 {
		bq = float64(0)
		goto E
	}
	if 15 < uint32(a5) {
		goto aL
	}
	dP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bq = base.F64_convert_i32_s(dP * (1 - a5&2))
	goto E
j:
	if D == 0 {
		t = C
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < df {
		t = C
		goto d
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dg
	if dg != 0 {
		t = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = C
	goto d
u:
	dd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dd {
		C = aq
		D = as
		goto j
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = de
	if de != 0 {
		C = aq
		D = as
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	C = aq
	D = as
	goto j
k:
	dc = m.G1
	Fn12988(m, dc+92749, aK, dc+828)
	a = m.M
	aq = 0
	ar = d
	as = aL
	goto u
l:
	if A == 0 {
		goto v
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c7 {
		goto v
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c8
	if c8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	if B == 0 {
		goto w
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c9 {
		goto w
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = da
	if da != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	db = m.G1
	Fn12988(m, db+92749, aJ, db+828)
	a = m.M
	bp = 0
	if ao == bp {
		C = bp
		D = ap
		goto j
	}
	aq = bp
	ar = ao
	as = ap
	goto u
I:
	c5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c5 {
		A = aD
		ao = aF
		ap = aG
		aJ = aH
		B = aI
		goto l
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c6
	if c6 != 0 {
		A = aD
		ao = aF
		ap = aG
		aJ = aH
		B = aI
		goto l
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	A = aD
	ao = aF
	ap = aG
	aJ = aH
	B = aI
	goto l
m:
	if aj == 0 {
		A = ai
		ao = ak
		ap = al
		aJ = am
		B = an
		goto l
	}
	aD = ai
	aE = aj
	aF = ak
	aG = al
	aH = am
	aI = an
	goto I
n:
	c3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c3 {
		ai = L
		aj = O
		ak = P
		al = Q
		am = R
		an = S
		goto m
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c4
	if c4 != 0 {
		ai = L
		aj = O
		ak = P
		al = Q
		am = R
		an = S
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ai = L
	aj = O
	ak = P
	al = Q
	am = R
	an = S
	goto m
J:
	bo = 0
	L = bo
	N = h
	O = bo
	P = d
	Q = e
	R = 107
	S = bo
	goto n
a:
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto K
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if n == 0 {
		ai = l
		aj = o
		ak = p
		al = q
		am = r
		an = s
		goto m
	}
	L = l
	N = n
	O = o
	P = p
	Q = q
	R = r
	S = s
	goto n
e:
	d9 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[131])))
	ea = m.G5
	if a9 == ea {
		goto aM
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = m.G35
	if eb != ec {
		goto aN
	}
	eV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eW = *(*float64)(unsafe.Add(a, uint32(a9)+8))
	ed = m.Env.PyFloat_FromDouble(m, base.F64_mul(eV, eW))
	a = m.M
	u = ed
L:
	if u != 0 {
		goto aO
	}
	aK = 106
	aL = 0
	goto k
M:
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	d = bX
	goto e
aP:
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bU {
		d = aB
		goto e
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bV
	if bV != 0 {
		d = aB
		goto e
	}
	bW = G
	bX = aB
	goto M
O:
	bR = 0
	l = bL
	n = bM
	o = bN
	i = bO
	p = bR
	q = bR
	r = bP
	s = bQ
	goto a
r:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d1 = m.G35
	d2 = m.G1
	if bI != d1 {
		goto aQ
	}
	eU = *(*float64)(unsafe.Add(a, uint32(f)+8))
	aw = eU
o:
	d8 = m.Env.PyFloat_FromDouble(m, base.F64_add(aw, float64(1)))
	a = m.M
	v = d8
aR:
	if v != 0 {
		goto aS
	}
	T = 103
	goto c
P:
	if 0 <= a6 {
		goto aT
	}
	T = 102
	goto c
F:
	dZ = m.Env.PyObject_RichCompare(m, c, U, int32(1))
	a = m.M
	d0 = Fn13039(m, dZ)
	a = m.M
	a6 = d0
	goto P
at:
	dX = m.G36
	if bH != dX {
		goto F
	}
	if c == U {
		goto r
	}
	dY = Fn13045(m, c, U)
	a = m.M
	a6 = dY
	goto P
aT:
	if a6 == 0 {
		goto au
	}
	goto r
aQ:
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[132])))
	d4 = m.G36
	if bI != d4 {
		goto aU
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a7&1 != 0 {
		aw = float64(0)
		goto o
	}
	if 15 < uint32(a7) {
		goto aV
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aw = base.F64_convert_i32_s(d5 * (1 - a7&2))
	goto o
aU:
	d7 = m.Env.PyNumber_Add(m, d3, f)
	a = m.M
	v = d7
	goto aR
aV:
	dy = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(dy, float64(-1)) != 0 {
		aw = dy
		goto o
	}
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		aw = float64(-1)
		goto o
	}
	T = 103
	goto c
aS:
	az = Fn13059(m, c, v)
	a = m.M
	if az == 0 {
		aA = 0
		bL = aA
		bM = aA
		bN = aA
		bO = v
		bP = 103
		bQ = aA
		goto O
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		d = az
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	if bK == 0 {
		bW = v
		bX = az
		goto M
	}
	d = az
	goto e
av:
	G = Fn13059(m, c, f)
	a = m.M
	if G == 0 {
		V = 0
		L = V
		N = w
		O = V
		P = V
		Q = V
		R = 105
		S = V
		goto n
	}
	aB = Fn13031(m, w, G)
	a = m.M
	if aB != 0 {
		goto aP
	}
	a8 = 0
	bL = a8
	bM = w
	bN = a8
	bO = G
	bP = 105
	bQ = a8
	goto O
aM:
	ef = m.G5
	eg = m.Env.PyNumber_Multiply(m, ef, c)
	a = m.M
	u = eg
	goto L
aN:
	ee = Fn13029(m, a9, c)
	a = m.M
	u = ee
	goto L
aO:
	e = Fn13031(m, u, d)
	a = m.M
	if e == 0 {
		ba = 0
		aD = ba
		aE = u
		aF = d
		aG = ba
		aH = 106
		aI = ba
		goto I
	}
	bY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	b0 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[133])))
	bb = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[134])))
	ei = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eh, bb, ei)
	a = m.M
	if W == 0 {
		goto aW
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b1 {
		h = W
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b1 + 1
	h = W
R:
	b4 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[133])))
	bc = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[135])))
	en = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, em, bc, en)
	a = m.M
	if X == 0 {
		goto aX
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b5 {
		x = X
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b5 + 1
	x = X
S:
	Y = Fn13030(m, a4, x)
	a = m.M
	if Y != 0 {
		goto aY
	}
	b8 = 0
	L = x
	N = h
	O = b8
	P = d
	Q = e
	R = 107
	S = b8
	goto n
aW:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto T
	}
	ej = m.G11
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_GivenExceptionMatches(m, b2, ek)
	a = m.M
	if el != 0 {
		goto aZ
	}
	aK = 107
	aL = e
	goto k
T:
	b3 = Fn13060(m, bb)
	a = m.M
	if b3 != 0 {
		h = b3
		goto R
	}
	aK = 107
	aL = e
	goto k
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aX:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto a0
	}
	eo = m.G11
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, b6, ep)
	a = m.M
	if eq == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	b7 = Fn13060(m, bc)
	a = m.M
	if b7 == 0 {
		goto J
	}
	x = b7
	goto S
aY:
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	er = *(*int32)(unsafe.Add(a, uint32(h)+4))
	es = m.G43
	if er == es {
		goto a1
	}
	H = 0
	Z = h
	cf = b + 80 | 4
	cg = -2147483645
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	j = Fn13008(m, Z, cf, cg)
	a = m.M
	if H == 0 {
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ch {
		goto x
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ci
	if ci != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	cj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cj {
		goto V
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ck
	if ck != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto W
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cm
	if cm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	if j != 0 {
		goto a3
	}
	aK = 107
	aL = e
	goto k
a1:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	be = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cb + 1
a4:
	cc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cc + 1
a5:
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		goto X
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	H = be
	Z = bd
	cf = b + 80
	cg = 4
	goto a2
a3:
	cn = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[133])))
	bf = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[134])))
	eu = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, et, bf, eu)
	a = m.M
	if aa == 0 {
		goto a6
	}
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		k = aa
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = co + 1
	k = aa
Y:
	ey = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ez = m.G43
	if ey == ez {
		goto a7
	}
	ab = k
	cv = b + 80 | 4
	I = 0
	cw = -2147483645
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	y = Fn13008(m, ab, cv, cw)
	a = m.M
	if I == 0 {
		goto y
	}
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cx {
		goto y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cy
	if cy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		goto Z
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	J = 107
	ac = 0
	if y != 0 {
		goto a9
	}
	bi = 0
	l = bi
	n = bi
	o = ac
	i = j
	p = d
	q = e
	r = J
	s = bi
	goto a
aa:
	aC = 0
	l = aC
	n = aC
	o = aC
	i = j
	p = d
	q = e
	r = 107
	s = aC
	goto a
a6:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto ba
	}
	ev = m.G11
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, cp, ew)
	a = m.M
	if ex == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cq = Fn13060(m, bf)
	a = m.M
	if cq == 0 {
		goto aa
	}
	k = cq
	goto Y
a7:
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cr {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cr + 1
bb:
	cs = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cs {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cs + 1
bc:
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ct {
		goto ab
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cu
	if cu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ab:
	ab = bg
	cv = b + 80
	I = bh
	cw = 4
	goto a8
a9:
	cB = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[133])))
	bj = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[134])))
	eB = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, eA, bj, eB)
	a = m.M
	if ad == 0 {
		goto bd
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cC {
		g = ad
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC + 1
	g = ad
ac:
	cF = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[133])))
	bk = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[135])))
	eG = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, eF, bk, eG)
	a = m.M
	if ae == 0 {
		goto be
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cG {
		z = ae
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cG + 1
	z = ae
ad:
	af = Fn13031(m, a4, z)
	a = m.M
	if af == 0 {
		l = g
		n = y
		o = ac
		i = j
		p = d
		q = e
		r = J
		s = z
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cJ {
		goto ae
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cK
	if cK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	eK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eL = m.G43
	if eK == eL {
		goto bf
	}
	ag = g
	K = 0
	cP = b + 80 | 4
	cQ = -2147483645
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	bn = Fn13008(m, ag, cP, cQ)
	a = m.M
	if K == 0 {
		goto z
	}
	cR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cR {
		goto z
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cS
	if cS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	cT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cT {
		goto af
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cU
	if cU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
af:
	cV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cV {
		goto ag
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cW
	if cW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ag:
	cX = 0
	if bn != 0 {
		goto bh
	}
	cY = 0
	l = cY
	n = y
	o = cY
	i = j
	p = d
	q = e
	r = J
	s = cX
	goto a
ah:
	l = 0
	n = y
	o = cZ
	i = j
	p = d
	q = e
	r = J
	s = c0
	goto a
ai:
	cZ = ac
	c0 = 0
	goto ah
bd:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bi
	}
	eC = m.G11
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, cD, eD)
	a = m.M
	if eE == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cE = Fn13060(m, bj)
	a = m.M
	if cE == 0 {
		goto ai
	}
	g = cE
	goto ac
be:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto aj
	}
	eH = m.G11
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, cH, eI)
	a = m.M
	if eJ != 0 {
		goto bj
	}
	l = g
	n = y
	o = ac
	i = j
	p = d
	q = e
	r = J
	s = 0
	goto a
aj:
	cI = Fn13060(m, bk)
	a = m.M
	if cI != 0 {
		z = cI
		goto ad
	}
	l = g
	n = y
	o = ac
	i = j
	p = d
	q = e
	r = J
	s = 0
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bf:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cL + 1
bk:
	cM = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cM {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cM + 1
bl:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto ak
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ak:
	ag = bl
	K = bm
	cP = b + 80
	cQ = 4
	goto bg
bh:
	ah = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ah == 0 {
		cZ = bn
		c0 = cX
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = bn
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = j
	aq = ah
	ar = d
	as = e
	goto u
}
func Fn13412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, cT, b, cU, am, an, aP, cV, aQ, cW, o, V, cX, cY, cZ, W int32
	var aR, c, ao, c0, aS, c1, aT, c2, X, c3, c4, c5, aU, aV, c6, p int32
	var aW, c7, ap, c8, G, aX, aY, c9, da, db, aZ, q, a0, a1, a2, a3 int32
	var a4, dc, Y, dd, a5, de, df, H, dg, a6, dh, a7, di, dj, Z, r int32
	var dk, a8, dl, dm, dn, a9, do, dp, dq, ba, dr, ds, j, s, n, dt int32
	var bb, bc, t, du, bd, be, bf, d, dv, bg, bh, u, bi, bj, bk, aa int32
	var dw, v, bl, dx, ab, aq, bm, bn, bo, bp, I, C, bq, br, bs, J int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, K, dy, ar, w, dz, bC, as int32
	var bD, at, bE, dA, ac, x, y, dB, bF, dC, bG, dD, dE, z, au, av int32
	var bH, dF, aw, dG, L, bI, bJ, dH, dI, dJ, ax, D, bK, bL, bM, bN int32
	var bO, bP, dK, ad, dL, bQ, dM, dN, E, ay, dO, bR, dP, bS, dQ, dR int32
	var ae, A, dS, bT, dT, dU, dV, bU, dW, dX, az, dY, bV, dZ, d0, i int32
	var N, aA, bW, d1, aB, d2, O, bX, bY, d3, d4, d5, aC, P, bZ, b0 int32
	var b1, b2, b3, d6, aD, d7, Q, b4, b5, d8, d9, ea, aE, b6, b7, eb int32
	var ec, b8, b9, ed, ee, R, ca, cb, cc, cd, ce, cf, ef, aF, cg, eg int32
	var eh, ei, aG, ch, ej, ek, B, ci, af, cj, ck, cl, cm, cn, co, el int32
	var cp, em, cq, en, eo, ep, cr, eq, er, es, et, F, cs, ct, cu, cv int32
	var aH, aI, cw, g, h, eu, ev, cx, aJ, aK, aL, S, l, cy, cz, cA int32
	var cB, ew, ex, ey, ez, eA, aM, cC, cD, eB, aN, cE, cF, cG, e, f int32
	var ag, cH, cI, ah, ai, cJ, cK, T, aj, cL, cM, ak, cN, cO, cP, k int32
	var al, cQ, cR, cS, U int32
	var eC int64
	_, _ = cZ, c5
	aO = 0
	cT = m.G0
	b = cT - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	cU = m.G1
	eC = *(*int64)(unsafe.Add(a, uint32(cU)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eC
	if l3 == aO {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto c
	}
	if am == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 10049
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 123923
	c3 = m.G10
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, X+123345, b)
	a = m.M
c:
	cS = m.G1
	Fn13203(m, cS+10017, 566, cS+2568)
	a = m.M
	U = 0
f:
	m.G0 = b + 80
	return U
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	if p != 0 {
		goto Y
	}
	T = 580
g:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj == 0 {
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cL {
		goto h
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cM
	if cM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cN {
		goto i
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cO
	if cO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
i:
	cP = m.G1
	Fn13203(m, cP+10017, T, cP+2568)
	a = m.M
	k = 0
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al == 0 {
		U = k
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cQ {
		U = k
		goto f
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cR
	if cR != 0 {
		U = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	U = k
	goto f
Z:
	c6 = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	p = c6
	goto u
aa:
	if o == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
j:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	c0 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[137])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if aT == ao {
		goto Z
	}
	c2 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	p = c2
	goto u
s:
	if l2 != 1 {
		goto X
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aR {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aR + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	c = W
	goto j
t:
	cV = m.G1
	aQ = 0
	cW = Fn13324(m, l3, l1+l2<<2, b+56, b+52, l2, am, cV+10049, aQ)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cW < aQ {
		goto aa
	}
	if l2 != 0 {
		c = o
		goto j
	}
	if o != 0 {
		c = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 10049
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 123923
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, V+123345, b+32)
	a = m.M
	goto c
W:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aP + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	goto t
Y:
	aW = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[138])))
	ap = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[139])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, c7, ap, c8)
	a = m.M
	if G == 0 {
		goto ad
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		q = G
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
	q = G
v:
	a0 = Fn13350(m, p, q)
	a = m.M
	if 0 <= a0 {
		goto ae
	}
	e = q
	f = 580
a:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cH {
		goto k
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cI
	if cI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	if e == 0 {
		T = f
		goto g
	}
	ah = e
	ai = f
af:
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cJ {
		T = ai
		goto g
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cK
	if cK != 0 {
		T = ai
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	T = ai
	goto g
w:
	e = 0
	f = 580
	goto a
ad:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto ag
	}
	c9 = m.G11
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, aY, da)
	a = m.M
	if db == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aZ = Fn13206(m, ap)
	a = m.M
	if aZ == 0 {
		goto w
	}
	q = aZ
	goto v
ae:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto x
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if a0 == 0 {
		goto ah
	}
	dd = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[140])))
	if Y == 0 {
		goto ai
	}
	de = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	H = de
aj:
	if H != 0 {
		goto ak
	}
	e = 0
	f = 581
	goto a
ah:
	dq = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[141])))
	if Y == 0 {
		goto al
	}
	dr = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	j = dr
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	s = 0
	n = 584
	if j == s {
		e = s
		f = n
		goto a
	}
	dt = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[142])))
	t = m.Env.X_PyType_Lookup(m, bb, bc)
	a = m.M
	if t == 0 {
		goto an
	}
	du = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(du)+136))
	if bd != 0 {
		goto ao
	}
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		d = t
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = be + 1
	d = t
z:
	dv = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[143])))
	u = m.Env.X_PyType_Lookup(m, bg, bh)
	a = m.M
	if u == 0 {
		goto ap
	}
	bi = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+136))
	if bj != 0 {
		goto aq
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bk + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	v = u
	bl = bi
as:
	dx = m.G43
	if bl == dx {
		goto at
	}
	I = v
	C = 0
	bq = b + 60
	br = -2147483648
au:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	J = Fn13193(m, I, bq, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	if C == bs {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto A
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	if J == bx {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		goto B
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto C
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(K)+92))
	ar = dy
av:
	w = *(*int32)(unsafe.Add(a, uint32(ar)))
	if w == 0 {
		goto aw
	}
	dz = m.G5
	if w != dz {
		goto ax
	}
aw:
	bC = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bC != 0 {
		ar = bC
		goto av
	}
	as = 0
	ac = as
	x = as
	y = as
ay:
	dB = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[137])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bG == 0 {
		goto az
	}
	dD = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	z = dD
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	au = 587
	av = 0
	if z == av {
		g = av
		h = au
		goto b
	}
	bH = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[138])))
	aw = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[139])))
	dG = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aw, dG)
	a = m.M
	if L == 0 {
		goto aB
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bI + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	D = L
aD:
	bK = Fn13350(m, z, D)
	a = m.M
	if 0 <= bK {
		goto aE
	}
	g = D
	h = au
b:
	Fn13174(m, g)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn13174(m, eu)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn13174(m, ev)
	a = m.M
	cx = m.G1
	Fn13203(m, cx+10017, h, cx+2568)
	a = m.M
	Fn13334(m, K, b+68, b+72, b+76)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	S = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if S == 0 {
		goto n
	}
	l = Fn13200(m, d, S)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto D
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		goto E
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cB
	if cB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	if l == 0 {
		goto n
	}
	ew = m.G31
	if l == ew {
		goto F
	}
	ex = m.G30
	if l == ex {
		goto F
	}
	ey = m.G5
	if l != ey {
		goto aF
	}
F:
	ez = m.G31
	aM = base.B2i32(l == ez)
aG:
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cC {
		goto G
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cD
	if cD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if aM < 0 {
		goto n
	}
	if aM != 0 {
		goto aH
	}
	eB = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13227(m, eB, aJ, aK, aL)
	a = m.M
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
n:
	Fn13335(m, K, x, ac, y)
	a = m.M
	e = 0
	f = n
	goto a
ai:
	df = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	H = df
	goto aj
ak:
	dg = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[144])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if a7 == 0 {
		goto aI
	}
	di = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	Z = di
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	if Z != 0 {
		goto aK
	}
	ah = H
	ai = 581
	goto af
aI:
	dj = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	Z = dj
	goto aJ
aK:
	r = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	if r == 0 {
		e = H
		f = 581
		goto a
	}
	dk = m.G31
	a8 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < a8 {
		goto aL
	}
	dl = m.G31
	*(*int32)(unsafe.Add(a, uint32(dl))) = a8 + 1
aL:
	dm = m.G31
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = dm
	dn = m.G30
	a9 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < a9 {
		goto aM
	}
	do = m.G30
	*(*int32)(unsafe.Add(a, uint32(do))) = a9 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = H
	dp = m.G30
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = dp
	k = r
	goto d
al:
	ds = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	j = ds
	goto am
o:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = cw
	g = cw
	h = aI
	goto b
e:
	ci = *(*int32)(unsafe.Add(a, uint32(K)+92))
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ac
	if af == 0 {
		goto p
	}
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cj {
		goto p
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ck
	if ck != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
p:
	if x == 0 {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	if y == 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cn {
		goto r
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	if co != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	el = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[145])))
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(em)+64))
	if cq != 0 {
		goto aN
	}
	en = m.Env.PyObject_Call(m, d, cp, int32(0))
	a = m.M
	F = en
H:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto I
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if F != 0 {
		goto aO
	}
	e = 0
	f = n
	goto a
J:
	ei = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[146])))
	ch = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ch {
		B = aG
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ch + 1
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[146])))
	B = ek
	goto e
K:
	ca = 0
	cb = Fn13350(m, i, R)
	a = m.M
	if cb < ca {
		g = ca
		h = N
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		goto L
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto M
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if cb != 0 {
		goto J
	}
	ef = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[147])))
	cg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cg {
		B = aF
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cg + 1
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[147])))
	B = eh
	goto e
an:
	ed = m.G4
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetObject(m, ee, bc)
	a = m.M
	e = s
	f = n
	goto a
ao:
	bf = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, t, j, bb)
	a = m.M
	if bf == 0 {
		e = s
		f = n
		goto a
	}
	d = bf
	goto z
m:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		e = s
		f = n
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		e = s
		f = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = s
	f = n
	goto a
ap:
	eb = m.G4
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	m.Env.PyErr_SetObject(m, ec, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto m
aq:
	aa = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, u, j, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	if aa == 0 {
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	v = aa
	bl = dw
	goto as
at:
	ab = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bm {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bm + 1
aP:
	bn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bn {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bn + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		goto N
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	I = ab
	C = aq
	bq = b + 56
	br = 1
	goto au
ax:
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bD + 1
aR:
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bE {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bE + 1
aS:
	dA = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	ac = w
	x = at
	y = dA
	goto ay
az:
	dE = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	z = dE
	goto aA
aB:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto O
	}
	dH = m.G11
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, bJ, dI)
	a = m.M
	if dJ != 0 {
		goto aT
	}
	aH = b + 76
	aI = 587
	goto o
O:
	ax = Fn13206(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	if ax == 0 {
		g = av
		h = au
		goto b
	}
	D = ax
	goto aD
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aE:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto P
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bP
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bK == bP {
		goto aU
	}
	dL = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[140])))
	if ad == 0 {
		goto aV
	}
	dM = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	E = dM
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	ay = 588
	if E != 0 {
		goto aX
	}
	g = 0
	h = ay
	goto b
aU:
	dY = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[137])))
	if ad == 0 {
		goto aY
	}
	dZ = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, bV)
	a = m.M
	i = dZ
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	N = 589
	aA = 0
	if i == aA {
		g = aA
		h = N
		goto b
	}
	bW = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[138])))
	aB = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[148])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aB, d2)
	a = m.M
	if O == 0 {
		goto a0
	}
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bX + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = O
a2:
	bZ = 0
	b0 = Fn13350(m, i, P)
	a = m.M
	if b0 < bZ {
		g = bZ
		h = N
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if b0 != 0 {
		goto a3
	}
	b3 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[138])))
	aD = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[149])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aD, d7)
	a = m.M
	if Q == 0 {
		goto a4
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b4 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = Q
	goto K
aV:
	dN = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	E = dN
	goto aW
aX:
	dO = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[144])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bS == 0 {
		goto a6
	}
	dQ = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	ae = dQ
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	if ae == 0 {
		g = E
		h = ay
		goto b
	}
	A = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	if A == 0 {
		g = E
		h = ay
		goto b
	}
	dS = m.G31
	bT = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < bT {
		goto a8
	}
	dT = m.G31
	*(*int32)(unsafe.Add(a, uint32(dT))) = bT + 1
a8:
	dU = m.G31
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = dU
	dV = m.G30
	bU = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bU {
		goto a9
	}
	dW = m.G30
	*(*int32)(unsafe.Add(a, uint32(dW))) = bU + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = E
	dX = m.G30
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = dX
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	B = A
	goto e
a6:
	dR = m.Env.PyObject_GetAttr(m, c, bR)
	a = m.M
	ae = dR
	goto a7
aY:
	d0 = m.Env.PyObject_GetAttr(m, c, bV)
	a = m.M
	i = d0
	goto aZ
a0:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto S
	}
	d3 = m.G11
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bY, d4)
	a = m.M
	if d5 != 0 {
		goto ba
	}
	aH = b + 72
	aI = 589
	goto o
S:
	aC = Fn13206(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	if aC == 0 {
		g = aA
		h = N
		goto b
	}
	P = aC
	goto a2
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
a3:
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		goto T
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto J
a4:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto U
	}
	d8 = m.G11
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, b5, d9)
	a = m.M
	if ea != 0 {
		goto bb
	}
	aH = b + 72
	aI = 589
	goto o
U:
	aE = Fn13206(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	if aE != 0 {
		R = aE
		goto K
	}
	g = 0
	h = N
	goto b
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aN:
	eo = m.G1
	ep = m.Env.Py_EnterRecursiveCall(m, eo+19374)
	a = m.M
	if ep != 0 {
		goto V
	}
	cr = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, d, cp, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cr != 0 {
		F = cr
		goto H
	}
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq != 0 {
		goto V
	}
	er = m.G1
	es = m.G12
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	m.Env.PyErr_SetString(m, et, er+55649)
	a = m.M
V:
	F = 0
	goto H
aO:
	cu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cu {
		k = B
		goto d
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cv
	if cv != 0 {
		k = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	k = B
	goto d
aH:
	Fn13174(m, aJ)
	a = m.M
	Fn13174(m, aK)
	a = m.M
	Fn13174(m, aL)
	a = m.M
	Fn13335(m, K, x, ac, y)
	a = m.M
	cE = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < cF {
		k = cE
		goto d
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = cF + 1
	k = cG
	goto d
aF:
	eA = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aM = eA
	goto aG
}
func Fn13758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, dI, b, dJ, aH, aI, bi, dK, dL, v, ad, dM, dN, dO, ae, bj int32
	var J, bk, bl, w, dP, aJ, x, dQ, bm, aK, af, dR, dS, dT, bn, bo int32
	var bp, aL, bq, dU, B, l, n, br, dV, aM, dW, K, bs, bt, dX, dY int32
	var dZ, aN, aO, aP, y, d0, bu, d1, bv, d2, d3, j, bw, bx, by, d4 int32
	var bz, d5, bA, d6, d7, z, d8, d9, ag, aQ, bB, bC, bD, bE, L, C int32
	var bF, bG, d, bH, bI, bJ, bK, ah, bL, bM, bN, bO, ea, eb, bP, bQ int32
	var ai, bR, ec, bS, aj, bT, bU, N, ed, ee, ef, eg, aR, bV, bW, eh int32
	var ei, ej, aS, O, bX, P, bY, aT, aU, bZ, b0, b1, i, b2, b3, aV int32
	var ek, aW, o, Q, b4, b5, b6, b7, el, b8, b9, em, en, eo, ep, eq int32
	var ca, cb, k, e, aX, cc, cd, ce, cf, cg, ch, er, es, et, eu, D int32
	var ci, ev, ew, cj, ck, cl, cm, ex, aY, ey, R, cn, co, ez, eA, eB int32
	var aZ, q, eC, eD, ak, al, cp, cq, cr, cs, S, ct, E, cu, a0, cv int32
	var cw, cx, cy, eE, cz, eF, cA, eG, g, h, am, cB, cC, cD, cE, cF int32
	var an, cG, cH, cI, cJ, cK, r, a1, cL, F, cM, G, cN, c, p, cO int32
	var eH, a2, eI, T, cP, cQ, eJ, eK, eL, cR, f, eM, eN, eO, eP, cS int32
	var eQ, cT, a3, cU, cV, a4, cW, eR, cX, a5, cY, eS, U, cZ, a6, a7 int32
	var c0, eT, c1, a8, H, eU, eV, eW, ao, a9, c2, ba, c3, eX, c4, bb int32
	var c5, eY, c6, V, bc, eZ, ap, c7, c8, e0, e1, aq, c9, da, db, dc int32
	var dd, de, ar, df, dg, I, as, at, e2, e3, au, dh, di, dj, dk, dl int32
	var dm, av, aw, ax, dn, ay, do, dp, dq, dr, ds, dt, du, W, X, Y int32
	var Z, dv, dw, s, t, u, az, dx, dy, aA, dz, dA, dB, bd, be, aB int32
	var e4, bf, aC, aD, bg, dC, aa, ab, aE, aF, dD, dE, A, aG, dF, dG int32
	var dH, ac int32
	var e5 int64
	_, _, _, _, _, _, _ = dO, dT, eg, ej, eo, e1, e3
	bh = 0
	dI = m.G0
	b = dI - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	dJ = m.G1
	e5 = *(*int64)(unsafe.Add(a, uint32(dJ)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e5
	if l3 == bh {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto c
	}
	if aH == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af + 12462
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af + 123923
	dR = m.G10
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, af+123345, b+48)
	a = m.M
c:
	dH = m.G1
	Fn13657(m, dH+12392, 273, dH+1762)
	a = m.M
	ac = 0
g:
	m.G0 = b + 128
	return ac
M:
	br = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[151])))
	aM = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[152])))
	dW = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aM, dW)
	a = m.M
	if K == 0 {
		goto aq
	}
	bs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bs {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bs + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	y = K
as:
	d0 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[153])))
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bv == 0 {
		goto at
	}
	d2 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, y, bu)
	a = m.M
	j = d2
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	bw = 0
	if j != 0 {
		goto av
	}
	g = 0
	h = bw
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if am == 0 {
		goto l
	}
	cB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cB {
		goto l
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cC
	if cC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
l:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cD
	if h == cD {
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cE {
		goto m
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an == 0 {
		goto n
	}
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cG {
		goto n
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cH
	if cH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	if g == cI {
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		goto o
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	if cK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	r = *(*int32)(unsafe.Add(a, uint32(w)+88))
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	if r != 0 {
		goto aw
	}
	cL = 0
	c = cL
	p = cL
p:
	cO = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[151])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[154])))
	eI = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eH, a2, eI)
	a = m.M
	if T == 0 {
		goto ax
	}
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cP {
		f = T
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cP + 1
	f = T
N:
	if c == f {
		ap = 1
		goto h
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+84))
	if -1 < eN {
		goto q
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if eO&64 == 0 {
		goto q
	}
	eP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(eP)+84))
	if -1 < cS {
		goto O
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if eQ&64 == 0 {
		goto O
	}
	cT = 1
	if c == f {
		U = cT
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a3 == 0 {
		goto ay
	}
	cU = 0
	cV = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if cV < 1 {
		U = cU
		goto d
	}
	a4 = a3 + 16
	cW = cV
az:
	eR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if eR == f {
		goto aA
	}
	cX = cW + -1
	if cX == 0 {
		U = cU
		goto d
	}
	a4 = a4 + 4
	cW = cX
	goto az
aB:
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bp + 1
aC:
	aL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bq + 1
aD:
	dU = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	B = x
	l = aL
	n = dU
	goto M
aE:
	if v == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	if bo != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
r:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
	bl = b + 108
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(w)+92))
	aJ = dP
aF:
	x = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if x == 0 {
		goto aG
	}
	dQ = m.G5
	if x != dQ {
		goto aB
	}
aG:
	bm = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if bm != 0 {
		aJ = bm
		goto aF
	}
	aK = 0
	B = aK
	l = aK
	n = aK
	goto M
K:
	if l2 != 1 {
		goto ap
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bj {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bj + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	J = ae
	goto r
L:
	dK = m.G1
	dL = Fn13703(m, l3, l1+l2<<2, b+104, b+100, l2, aH, dK+12462)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dL < 0 {
		goto aE
	}
	if l2 != 0 {
		J = v
		goto r
	}
	if v != 0 {
		J = v
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad + 12462
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad + 123923
	dM = m.G10
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, ad+123345, b+80)
	a = m.M
	goto c
ao:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bi {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bi + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	goto L
i:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aG == 0 {
		ac = A
		goto g
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dF {
		ac = A
		goto g
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dG
	if dG != 0 {
		ac = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ac = A
	goto g
P:
	dD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dD {
		A = aE
		goto i
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dE
	if dE != 0 {
		A = aE
		goto i
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	A = aE
	goto i
j:
	if ab == 0 {
		A = aa
		goto i
	}
	aE = aa
	aF = ab
	goto P
Q:
	if 1073741823 < bf {
		aa = aC
		ab = aD
		goto j
	}
	dC = bf + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dC
	if dC != 0 {
		aa = aC
		ab = aD
		goto j
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aa = aC
	ab = aD
	goto j
R:
	if aB == 0 {
		aa = bd
		ab = be
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	bf = e4
	aC = bd
	aD = be
	bg = aB
	goto Q
b:
	az = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if az == 0 {
		goto s
	}
	dx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dx {
		goto s
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dy
	if dy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aA == 0 {
		goto t
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dz {
		goto t
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dA
	if dA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	dB = m.G1
	Fn13657(m, dB+12392, u, dB+1762)
	a = m.M
	bd = 0
	be = s
	aB = t
	goto R
S:
	if W == 0 {
		s = X
		t = Y
		u = Z
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dv {
		s = X
		t = Y
		u = Z
		goto b
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dw
	if dw != 0 {
		s = X
		t = Y
		u = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	s = X
	t = Y
	u = Z
	goto b
aq:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto T
	}
	dX = m.G11
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bt, dY)
	a = m.M
	if dZ != 0 {
		goto aJ
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	g = aN
	h = aN
	goto a
T:
	aO = Fn13659(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = 0
	if aO == aP {
		g = aP
		h = aP
		goto a
	}
	y = aO
	goto as
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
at:
	d3 = m.Env.PyObject_GetAttr(m, y, bu)
	a = m.M
	j = d3
	goto au
av:
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto U
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	d4 = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[155])))
	d5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bA == 0 {
		goto aK
	}
	d6 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, J, bz)
	a = m.M
	z = d6
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	if z != 0 {
		goto aM
	}
	g = j
	h = bw
	goto a
aK:
	d7 = m.Env.PyObject_GetAttr(m, J, bz)
	a = m.M
	z = d7
	goto aL
aM:
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d9 = m.G43
	if d8 == d9 {
		goto aN
	}
	L = j
	C = 0
	bF = -2147483647
	bG = bl
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	d = Fn13652(m, L, bG, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if C == 0 {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bH {
		goto u
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bI
	if bI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bJ {
		goto V
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bK
	if bK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	bL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bL {
		goto W
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bM
	if bM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	if d == bN {
		aS = ah
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ea = m.G21
	if bO == ea {
		goto aP
	}
	eb = m.G20
	if bO != eb {
		goto aQ
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bP != 2 {
		N = bP
		goto X
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bR {
		bS = bQ
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bR + 1
	ec = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = ec
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bT {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	aT = aj
	aU = ai
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto Z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	k = aT
	e = aU
w:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	if l == aX {
		goto x
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto x
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cd
	if cd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if B == 0 {
		goto y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if n == 0 {
		goto z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	er = m.G5
	if k == er {
		goto aT
	}
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[156])))
	if et == 0 {
		goto aa
	}
	eu = m.G5
	if e == eu {
		goto aa
	}
	D = m.Env.PyObject_Repr(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	ci = 284
	if D == 0 {
		s = k
		t = e
		u = ci
		goto b
	}
	ev = m.G23
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	Fn13719(m, ew, D)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cj {
		goto ab
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ck
	if ck != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	s = k
	t = e
	u = ci
	goto b
aN:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bB {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bB + 1
aU:
	bC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bC {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bC + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto ac
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	L = ag
	C = aQ
	bF = 2
	bG = b + 104
	goto aO
aQ:
	b1 = 0
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i == b1 {
		g = ah
		h = b1
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto ad
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	ek = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ek)+112))
	o = m.T0[aW].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	if o == aV {
		b4 = aV
		goto aW
	}
	Q = m.T0[aW].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	if Q != 0 {
		goto aX
	}
	b4 = 1
aW:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		goto ae
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	b7 = 0
	el = Fn13711(m)
	a = m.M
	if el != 0 {
		g = o
		h = b7
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4
	b8 = m.G1
	if o != 0 {
		goto aY
	}
	b9 = 30434
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8 + b9
	em = m.G25
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, b8+59554, b+32)
	a = m.M
	g = o
	h = b7
	goto a
a0:
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bX + 1
a1:
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		aT = P
		aU = O
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bY + 1
	aT = P
	aU = O
	goto Y
v:
	g = aS
	h = 0
	goto a
X:
	if N < 3 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ed = m.G1
	ee = m.G25
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, ed+123429, b)
	a = m.M
	g = ah
	h = 0
	goto a
aP:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bU == 2 {
		goto a0
	}
	N = bU
	goto X
a2:
	aR = 0
	if N < aR {
		aS = aR
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	bV = m.G1
	if N == 1 {
		goto a3
	}
	bW = 30434
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bV + bW
	eh = m.G25
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, bV+59554, b+16)
	a = m.M
	aS = aR
	goto v
a3:
	bW = 123923
	goto a4
aX:
	ep = m.T0[aW].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	eq = Fn13710(m, ep, 2)
	a = m.M
	if 0 <= eq {
		goto a5
	}
	g = o
	h = i
	goto a
aY:
	b9 = 123923
	goto aZ
a5:
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		k = Q
		e = o
		goto w
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		k = Q
		e = o
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = Q
	e = o
	goto w
aT:
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	eF = m.G5
	if cz <= 1073741823 {
		goto a6
	}
	aE = e
	aF = eF
	goto P
aa:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[151])))
	aY = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[157])))
	ey = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aY, ey)
	a = m.M
	if R == cl {
		goto a7
	}
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cn + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	q = R
a9:
	eC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eD = m.G43
	if eC == eD {
		goto ba
	}
	S = q
	ct = -2147483647
	E = 0
	cu = bl
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	a0 = Fn13652(m, S, cu, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a0
	if E == 0 {
		goto A
	}
	cv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cv {
		goto A
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cw
	if cw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cx {
		goto af
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cy
	if cy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if a0 != 0 {
		goto bc
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	W = eE
	X = k
	Y = e
	Z = 285
	goto S
a7:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto ag
	}
	ez = m.G11
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, co, eA)
	a = m.M
	if eB != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	s = k
	t = e
	u = 285
	goto b
ag:
	aZ = Fn13659(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	if aZ == 0 {
		s = k
		t = e
		u = 285
		goto b
	}
	q = aZ
	goto a9
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
ba:
	ak = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cp {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cp + 1
be:
	cq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cq {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cq + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	cr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cr {
		goto ah
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cs
	if cs != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	S = al
	ct = 2
	E = ak
	cu = b + 104
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bd = a0
	be = k
	aB = e
	goto R
a6:
	cA = cz + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	eG = m.G5
	bf = cA
	aC = e
	aD = eG
	bg = e
	goto Q
aw:
	F = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	cM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cM {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cM + 1
bg:
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	if G == 0 {
		c = F
		p = 0
		goto p
	}
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cN {
		c = F
		p = G
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cN + 1
	c = F
	p = G
	goto p
k:
	dn = *(*int32)(unsafe.Add(a, uint32(w)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = B
	if ay == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < do {
		goto B
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dp
	if dp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
B:
	if l == 0 {
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dq {
		goto C
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dr
	if dr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	ds = 0
	if n == ds {
		goto D
	}
	dt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dt {
		goto D
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = du
	if du != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	W = aw
	X = 0
	Y = ds
	Z = ax
	goto S
ax:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto ai
	}
	eJ = m.G11
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, cQ, eK)
	a = m.M
	if eL != 0 {
		goto bh
	}
	aw = c
	ax = 281
	goto k
ai:
	cR = Fn13659(m, a2)
	a = m.M
	if cR != 0 {
		f = cR
		goto N
	}
	aw = c
	ax = 281
	goto k
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
h:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c7 {
		goto aj
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	if c8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	if r == 0 {
		goto ak
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if e0 == p {
		goto ak
	}
	e1 = m.Env.PyException_SetTraceback(m, r, p)
	a = m.M
ak:
	aq = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = r
	if aq == 0 {
		goto E
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c9 {
		goto E
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = da
	if da != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
E:
	if c == 0 {
		goto F
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		goto F
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dc
	if dc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if p == 0 {
		goto G
	}
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	if ap != 0 {
		goto bi
	}
	aw = ar
	ax = 280
	goto k
q:
	eZ = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	ap = eZ
	goto h
O:
	if cS&67108864 == 0 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= a6 {
		goto bj
	}
	bc = 0
al:
	ap = bc
	goto h
am:
	ap = cZ
	goto h
d:
	cZ = U
	goto am
ay:
	a5 = c
bk:
	if a5 == 0 {
		goto bl
	}
	cY = *(*int32)(unsafe.Add(a, uint32(a5)+128))
	if cY != f {
		a5 = cY
		goto bk
	}
	U = cT
	goto d
aA:
	cZ = 1
	goto am
bl:
	eS = m.G14
	U = base.B2i32(f == eS)
	goto d
bj:
	a7 = f + 16
	c0 = a6
bm:
	eT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if c == eT {
		goto bn
	}
	c1 = c0 + -1
	if c1 != 0 {
		a7 = a7 + 4
		c0 = c1
		goto bm
	}
	a8 = 0
bo:
	H = *(*int32)(unsafe.Add(a, uint32(f+16+a8<<2)))
	eU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+84))
	if -1 < eV {
		goto e
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if eW&64 == 0 {
		goto e
	}
	ao = 1
	if c == H {
		V = ao
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a9 == 0 {
		goto bp
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if c2 < 1 {
		goto e
	}
	ba = a9 + 16
	c3 = c2
bq:
	eX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if eX == H {
		V = ao
		goto f
	}
	c4 = c3 + -1
	if c4 == 0 {
		goto e
	}
	ba = ba + 4
	c3 = c4
	goto bq
bn:
	bc = 1
	goto al
f:
	bc = V
	goto al
br:
	V = 0
	goto f
e:
	c6 = a8 + 1
	if c6 != a6 {
		a8 = c6
		goto bo
	}
	goto br
bp:
	bb = c
bs:
	if bb == 0 {
		goto bt
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if c5 != H {
		bb = c5
		goto bs
	}
	V = ao
	goto f
bt:
	eY = m.G14
	if H == eY {
		V = ao
		goto f
	}
	goto e
bi:
	df = m.G1
	Fn13657(m, df+12392, 280, df+1762)
	a = m.M
	Fn13733(m, w, b+116, b+120, b+124)
	a = m.M
	dg = m.Env.PyThreadState_Get(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+124))
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at == 0 {
		goto an
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if e2 == I {
		goto an
	}
	e3 = m.Env.PyException_SetTraceback(m, at, I)
	a = m.M
an:
	au = *(*int32)(unsafe.Add(a, uint32(dg)+88))
	*(*int32)(unsafe.Add(a, uint32(dg)+88)) = at
	if au == 0 {
		goto H
	}
	dh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dh {
		goto H
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = di
	if di != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
H:
	if as == 0 {
		goto I
	}
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dj {
		goto I
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dk
	if dk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
I:
	if I == 0 {
		goto J
	}
	dl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dl {
		goto J
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dm
	if dm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	aw = av
	ax = 282
	goto k
}
func Fn14186(m *base.Module, l0 int32) int32 {
	a := m.M
	var cN, d, cO, aY, cP, cQ, cR, aZ, a0, N, am, a1, a2, a3, a4, a5 int32
	var a6, an, cS, cT, cU, cV, ao, a7, ap, a8, cW, a9, aq, cX, ba, cY int32
	var bb, bc, bd, be, ar, bf, bg, as, O, at, au, bh, cZ, bi, bj, P int32
	var c0, Q, c1, bk, f, g, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, av, dW int32
	var dX, dY, dZ, aw, d0, d1, bl, d2, d3, R, d4, d5, bm, S, d6, d7 int32
	var w, bn, d8, d9, ea, bo, bp, T, eb, ec, q, ed, k, ax, ee, ef int32
	var ay, B, eg, bq, eh, ei, az, ej, ek, el, aA, br, C, em, en, U int32
	var aB, eo, bs, bt, V, aC, aD, aE, ep, eq, er, es, x, et, eu, ev int32
	var bu, bv, bw, bx, by, aF, ew, ex, ey, ez, W, eA, eB, l, eC, bz int32
	var eD, bA, eE, eF, i, X, bB, bC, eG, eH, D, eI, eJ, Y, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, y, bL, bM, eK, eL, eM, bN, bO, bP, bQ int32
	var Z, aa, E, bR, bS, F, ab, G, bT, bU, ac, bV, bW, bX, c, b int32
	var eN, eO, eP, eQ, eR, H, I, eS, ad, bY, eT, ae, aG, J, aH, aI int32
	var aJ, eU, eV, eW, eX, eY, bZ, b0, aK, b1, eZ, af, b2, n, aL, r int32
	var b3, j, b4, b5, aM, b6, b7, b8, b9, ca, cb, e0, e1, cc, cd, ce int32
	var z, e, A, ag, cf, cg, ch, ci, cj, ck, e2, s, ah, cl, cm, e3 int32
	var o, cn, e4, ai, aN, K, aO, aP, aQ, e5, co, cp, L, aR, e6, aS int32
	var cq, cr, cs, t, e7, e8, ct, aT, aU, e9, p, aj, aV, ak, cu, cv int32
	var aW, u, cw, cx, cy, cz, cA, fa, fb, cB, fc, cC, cD, h, fd, fe int32
	var cE, v, ff, cF, cG, cH, cI, cJ, fg, al, fh, cK, cL, fi, fj, cM int32
	var aX int32
	var fk, fl, fm, fn, fo, fp, fq, fr int64
	_, _, _, _ = cW, es, e1, ff
	cN = m.G0
	d = cN - 256
	m.G0 = d
	cO = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[158])))
	if aY == 0 {
		goto J
	}
	if aY != l0 {
		goto K
	}
	aX = 0
l:
	m.G0 = d + 256
	return aX
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aZ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ + 1
L:
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[158]))) = l0
	N = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[159]))) = N
	am = 0
	if N != 0 {
		goto M
	}
	c = am
	b = 1
a:
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[158])))
	if eO == 0 {
		goto N
	}
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[159])))
	if c^1|base.B2i32(eQ == 0) != 0 {
		goto c
	}
	eR = m.G1
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[160])))
	if I == 0 {
		goto f
	}
	eS = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[161])))
	if ad < 1 {
		goto m
	}
	bY = ad + -1
	eT = *(*int32)(unsafe.Add(a, uint32(I+bY<<3)+4))
	if eT < b {
		goto f
	}
	if ad == 1 {
		goto m
	}
	ae = 0
	aG = bY
O:
	J = int32(uint32(aG-ae)>>1) + ae
	aH = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+4))
	if b < aH {
		aI = ae
		aJ = J
		goto P
	}
	if b <= aH {
		aK = J
		goto Q
	}
	aI = J + 1
	aJ = aG
P:
	if aI < aJ {
		ae = aI
		aG = aJ
		goto O
	}
	bZ = J
	b0 = aH
R:
	aK = bZ + base.B2i32(b0 < b)
Q:
	if ad <= aK {
		goto f
	}
	b1 = I + aK<<3
	eZ = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if eZ != b {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b2 {
		h = af
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b2 + 1
	h = af
b:
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[159])))
	cE = 0
	v = m.Env.PyFrame_New(m, H, h, fe, cE)
	a = m.M
	if v == cE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = b
	ff = m.Env.PyTraceBack_Here(m, v)
	a = m.M
S:
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		goto n
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if v == 0 {
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto c
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto c
	}
	cJ = v
T:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
c:
	fg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[158])))
	if al == 0 {
		goto d
	}
	fh = m.G1
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[158]))) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		goto d
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	if cL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
d:
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[158])))
	if fj != 0 {
		goto U
	}
	cM = -1
V:
	aX = cM
	goto l
K:
	cP = m.G1
	cQ = m.G6
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetString(m, cR, cP+118784)
	a = m.M
	aX = -1
	goto l
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a1 + 1
W:
	a2 = m.G1
	a3 = m.Env.PyImport_AddModuleRef(m, a2+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[162]))) = a3
	if a3 == 0 {
		c = am
		b = 1
		goto a
	}
	a4 = m.G1
	a5 = m.Env.PyImport_AddModuleRef(m, a4+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[163]))) = a5
	if a5 == 0 {
		c = am
		b = 1
		goto a
	}
	a6 = 0
	an = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[158])))
	cT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[162])))
	cU = m.Env.PyObject_SetAttrString(m, cS, an+104650, cT)
	a = m.M
	if !(a6 <= cU) {
		c = a6
		b = 1
		goto a
	}
	cV = m.G7
	ao = *(*int32)(unsafe.Add(a, uint32(cV)))
	if ao&-65536 == 51314688 {
		goto X
	}
	a7 = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ao) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ao)>>(uint(a7)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ap + 23945
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ap + 61061
	a8 = d + 48
	cW = m.Env.PyOS_snprintf(m, a8, int32(200), ap+91543, d+a7)
	a = m.M
	a9 = 1
	aq = 0
	cX = m.Env.PyErr_WarnEx(m, aq, a8, a9)
	a = m.M
	if cX < aq {
		c = aq
		b = a9
		goto a
	}
X:
	ba = 0
	cY = m.G1
	bb = m.Env.PyTuple_New(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[164]))) = bb
	if bb == 0 {
		c = ba
		b = 1
		goto a
	}
	bc = 0
	bd = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, bd+123923, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[165]))) = be
	if be == 0 {
		c = bc
		b = 1
		goto a
	}
	ar = 0
	bf = m.G1
	bg = m.Env.PyUnicode_FromStringAndSize(m, bf+123923, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[166]))) = bg
	if bg == ar {
		c = ar
		b = 1
		goto a
	}
	as = 0
	O = as
	at = as
	au = as
Y:
	bh = m.G1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bh+634896+O))))
	bi = cZ & 31
	bj = 0
	P = m.Env.PyUnicode_DecodeUTF8(m, bh+634976+at, bi, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = P
	if P == bj {
		Q = P
		goto o
	}
	if uint32(au) < 2 {
		Q = P
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	Q = c0
o:
	if Q == 0 {
		goto Z
	}
	c1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c1+1005444+O+28))) = Q
	bk = au + 1
	if bk != 18 {
		O = O + 4
		at = at + bi
		au = bk
		goto Y
	}
	f = 0
	g = 1
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[167])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = f
		b = g
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[168])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = f
		b = g
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[169])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = f
		b = g
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[170])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = f
		b = g
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[171])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = f
		b = g
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[172])))
	dj = m.Env.PyObject_Hash(m, di)
	a = m.M
	if dj == -1 {
		c = f
		b = g
		goto a
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[173])))
	dm = m.Env.PyObject_Hash(m, dl)
	a = m.M
	if dm == -1 {
		c = f
		b = g
		goto a
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[174])))
	dp = m.Env.PyObject_Hash(m, do)
	a = m.M
	if dp == -1 {
		c = f
		b = g
		goto a
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[175])))
	ds = m.Env.PyObject_Hash(m, dr)
	a = m.M
	if ds == -1 {
		c = f
		b = g
		goto a
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[176])))
	dv = m.Env.PyObject_Hash(m, du)
	a = m.M
	if dv == -1 {
		c = f
		b = g
		goto a
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[177])))
	dy = m.Env.PyObject_Hash(m, dx)
	a = m.M
	if dy == -1 {
		c = f
		b = g
		goto a
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[178])))
	dB = m.Env.PyObject_Hash(m, dA)
	a = m.M
	if dB == -1 {
		c = f
		b = g
		goto a
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[179])))
	dE = m.Env.PyObject_Hash(m, dD)
	a = m.M
	if dE == -1 {
		c = f
		b = g
		goto a
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[180])))
	dH = m.Env.PyObject_Hash(m, dG)
	a = m.M
	if dH == -1 {
		c = f
		b = g
		goto a
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[181])))
	dK = m.Env.PyObject_Hash(m, dJ)
	a = m.M
	if dK == -1 {
		c = f
		b = g
		goto a
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[182])))
	dN = m.Env.PyObject_Hash(m, dM)
	a = m.M
	if dN == -1 {
		c = f
		b = g
		goto a
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[183])))
	dQ = m.Env.PyObject_Hash(m, dP)
	a = m.M
	if dQ == -1 {
		c = f
		b = g
		goto a
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[184])))
	dT = m.Env.PyObject_Hash(m, dS)
	a = m.M
	if dT == -1 {
		c = f
		b = g
		goto a
	}
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[185])))
	if dV == 0 {
		goto aa
	}
	av = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[158])))
	dX = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[176])))
	dY = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[174])))
	dZ = m.Env.PyObject_SetAttr(m, dW, dX, dY)
	a = m.M
	if dZ < 0 {
		goto e
	}
aa:
	aw = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aw == 0 {
		goto e
	}
	d0 = m.G1
	d1 = m.Env.PyDict_GetItemString(m, aw, d0+23945)
	a = m.M
	if d1 != 0 {
		goto ab
	}
	bl = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[158])))
	d3 = m.Env.PyDict_SetItemString(m, aw, bl+23945, d2)
	a = m.M
	if d3 < 0 {
		goto e
	}
ab:
	R = m.G1
	fk = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fk
	d4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = d5
	bm = m.Env.PyTuple_FromArray(m, d+48, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[186]))) = bm
	if bm == 0 {
		goto e
	}
	S = 0
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[179])))
	w = Fn14187(m, d7, S, S)
	a = m.M
	if w == S {
		goto e
	}
	bn = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[159])))
	d9 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[179])))
	ea = m.Env.PyDict_SetItem(m, d8, d9, w)
	a = m.M
	if 0 <= ea {
		goto ac
	}
	Z = 1
	aa = S
	E = w
p:
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	if aa == 0 {
		goto ad
	}
	F = Z
	ab = aa
	G = 0
ae:
	bT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bT {
		goto r
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bU
	if bU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	ac = 1
	if G == 0 {
		c = ac
		b = F
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		c = ac
		b = F
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		c = ac
		b = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	c = ac
	b = F
	goto a
e:
	bX = 1
	c = bX
	b = bX
	goto a
ad:
	c = 1
	b = Z
	goto a
s:
	Z = 2
	aa = bQ
	E = k
	goto p
Z:
	c = 0
	b = 1
	goto a
ac:
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	T = m.G1
	fl = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fl
	eb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ec
	q = 1
	ed = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[180])))
	k = Fn14187(m, ed, d+48, 4)
	a = m.M
	if k == 0 {
		c = q
		b = 2
		goto a
	}
	ax = m.G1
	fm = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fm
	ee = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ef
	ay = 0
af:
	B = *(*int32)(unsafe.Add(a, uint32(d+48+ay)))
	eg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bq == 0 {
		goto ag
	}
	eh = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, k, B)
	a = m.M
	az = eh
ah:
	if az != 0 {
		x = az
		goto u
	}
	ej = m.G4
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_ExceptionMatches(m, ek)
	a = m.M
	if el == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aA = 0
	br = m.Env.PyModule_GetName(m, k)
	a = m.M
	if br == aA {
		goto v
	}
	C = m.Env.PyUnicode_FromString(m, br)
	a = m.M
	if C == 0 {
		goto v
	}
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[167])))
	U = m.Env.PyUnicode_Concat(m, C, en)
	a = m.M
	if U == 0 {
		bs = C
		goto w
	}
	aB = m.Env.PyUnicode_Concat(m, U, B)
	a = m.M
	if aB != 0 {
		goto aj
	}
	V = aA
	aC = C
	aD = U
	aE = 0
x:
	Fn14185(m, aE)
	a = m.M
	Fn14185(m, aD)
	a = m.M
	Fn14185(m, aC)
	a = m.M
	if V != 0 {
		x = V
		goto u
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	ep = m.G1
	eq = m.G3
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, ep+114068, d)
	a = m.M
	bQ = 0
	goto s
ak:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto y
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	aF = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[159])))
	ex = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[173])))
	ey = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[186])))
	ez = m.Env.PyDict_SetItem(m, ew, ex, ey)
	a = m.M
	if 0 <= ez {
		goto al
	}
	c = q
	b = 5
	goto a
ag:
	ei = m.Env.PyObject_GetAttr(m, k, B)
	a = m.M
	az = ei
	goto ah
u:
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[159])))
	ev = m.Env.PyDict_SetItem(m, eu, B, x)
	a = m.M
	if ev < 0 {
		bQ = x
		goto s
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		goto z
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	if bv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	bw = ay + 4
	if bw != 16 {
		ay = bw
		goto af
	}
	goto ak
w:
	bt = 0
	V = aA
	aC = bs
	aD = bt
	aE = bt
	goto x
v:
	bs = 0
	goto w
aj:
	eo = m.Env.PyImport_GetModule(m, aB)
	a = m.M
	V = eo
	aC = C
	aD = U
	aE = aB
	goto x
al:
	W = 8
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[179])))
	l = Fn14188(m, eB)
	a = m.M
	if l == 0 {
		c = q
		b = W
		goto a
	}
	eC = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[171])))
	eD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bA == 0 {
		goto am
	}
	eE = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, l, bz)
	a = m.M
	i = eE
an:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if i == 0 {
		goto ao
	}
	if 1073741823 < X {
		goto A
	}
	bB = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bC + 1
ap:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[169])))
	D = Fn14188(m, eH)
	a = m.M
	if D != 0 {
		goto aq
	}
	F = 8
	ab = i
	G = i
	goto ae
am:
	eF = m.Env.PyObject_GetAttr(m, l, bz)
	a = m.M
	i = eF
	goto an
ao:
	if 1073741823 < X {
		c = q
		b = W
		goto a
	}
	bP = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	if bP != 0 {
		c = q
		b = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = q
	b = W
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = D
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = i
	Y = m.Env.PyObject_VectorcallMethod(m, eJ, d+48, int32(-2147483646), int32(0))
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto B
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		goto C
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto D
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	if Y == 0 {
		c = q
		b = 8
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bJ {
		goto E
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bK
	if bK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		goto e
	}
	bL = 0
	bM = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[159])))
	eL = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[178])))
	eM = m.Env.PyDict_SetItem(m, eK, eL, y)
	a = m.M
	if !(bL <= eM) {
		Z = 1
		aa = bL
		E = y
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bN {
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bO
	if bO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(H)+88))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = aL
	if n == aL {
		goto ar
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = b3 + 1
as:
	j = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if j == 0 {
		goto F
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b4 + 1
F:
	b5 = m.G1
	aM = m.Env.PyCode_NewEmpty(m, b5+1240, b5+23940, b)
	a = m.M
	if aM != 0 {
		goto at
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b6 {
		goto G
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b7
	if b7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto H
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	if j == 0 {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		goto c
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	if cb == 0 {
		cJ = j
		goto T
	}
	goto c
m:
	eY = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bZ = 0
	b0 = eY
	goto R
N:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU != 0 {
		goto d
	}
	eV = m.G1
	eW = m.G3
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	m.Env.PyErr_SetString(m, eX, eV+23940)
	a = m.M
	goto d
g:
	ag = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = n
	if ag == 0 {
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cf {
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cg
	if cg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
h:
	if A == 0 {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ch {
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ci
	if ci != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	if z == 0 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	e2 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[160])))
	if s != 0 {
		goto au
	}
	ah = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if ah == 0 {
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(ah))) = e
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[160]))) = ah
	*(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[161]))) = 274877906945
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
	h = e
	goto b
ar:
	cc = 0
	cd = m.G1
	ce = m.Env.PyCode_NewEmpty(m, cd+1240, cd+23940, b)
	a = m.M
	if ce == cc {
		goto c
	}
	z = cc
	e = ce
	A = aL
	goto g
at:
	e0 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if e0 == j {
		z = j
		e = aM
		A = r
		goto g
	}
	e1 = m.Env.PyException_SetTraceback(m, n, j)
	a = m.M
	z = j
	e = aM
	A = r
	goto g
au:
	e3 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[161])))
	if o < 1 {
		goto I
	}
	cn = o + -1
	e4 = *(*int32)(unsafe.Add(a, uint32(s+cn<<3)+4))
	if e4 < b {
		t = o
		goto k
	}
	if o == 1 {
		goto I
	}
	ai = 0
	aN = cn
av:
	K = int32(uint32(aN-ai)>>1) + ai
	aO = *(*int32)(unsafe.Add(a, uint32(s+K<<3)+4))
	if b < aO {
		aP = ai
		aQ = K
		goto aw
	}
	if b <= aO {
		L = K
		goto ax
	}
	aP = K + 1
	aQ = aN
aw:
	if aP < aQ {
		ai = aP
		aN = aQ
		goto av
	}
	co = K
	cp = aO
ay:
	L = co + base.B2i32(cp < b)
ax:
	if o <= L {
		t = L
		goto k
	}
	aR = s + L<<3
	e6 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if e6 != b {
		t = L
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = e
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
az:
	cr = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cr {
		h = e
		goto b
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cs
	if cs != 0 {
		h = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	h = e
	goto b
k:
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[187])))
	if o != e8 {
		p = o
		aj = s
		goto aA
	}
	ct = o + 64
	aT = m.Env.PyMem_Realloc(m, s, ct<<3)
	a = m.M
	if aT == 0 {
		h = e
		goto b
	}
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[187]))) = ct
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[160]))) = aT
	e9 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[161])))
	p = e9
	aj = aT
aA:
	if p <= t {
		cB = p
		goto aB
	}
	aV = (p - t) & 3
	if aV == 0 {
		aW = p
		goto aC
	}
	ak = p<<3 + aj + -8
	cu = aV
aD:
	fn = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(ak+8))) = fn
	cv = cu + -1
	if cv != 0 {
		ak = ak + -8
		cu = cv
		goto aD
	}
	aW = p - aV
aC:
	if 4294967292 < uint32(t-p) {
		goto aE
	}
	u = aW<<3 + aj + -32
	cw = aW
aF:
	cx = u + 24
	fo = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(u+32))) = fo
	cy = u + 16
	fp = *(*int64)(unsafe.Add(a, uint32(cy)))
	cz = u + 8
	fq = *(*int64)(unsafe.Add(a, uint32(cz)))
	*(*int64)(unsafe.Add(a, uint32(cy))) = fq
	*(*int64)(unsafe.Add(a, uint32(cx))) = fp
	fr = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(cz))) = fr
	cA = cw + -4
	if t < cA {
		u = u + -32
		cw = cA
		goto aF
	}
aE:
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[161])))
	cB = fb
aB:
	fc = m.G1
	*(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[161]))) = cB + 1
	cC = aj + t<<3
	*(*int32)(unsafe.Add(a, uint32(cC))) = e
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = b
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cD + 1
	h = e
	goto b
I:
	e5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	co = 0
	cp = e5
	goto ay
U:
	cM = 0
	goto V
}
