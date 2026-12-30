//go:build !arm64 && !amd64

package p64

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p63"
	"unsafe"
)

func Fn3542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, b int32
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if H == 0 {
		goto q
	}
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if I != 0 {
		b = I
		goto a
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if J == 0 {
		goto r
	}
	K = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, J, l2)
	a = m.M
	if K != 0 {
		b = K
		goto a
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if L == 0 {
		goto s
	}
	N = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, L, l2)
	a = m.M
	if N != 0 {
		b = N
		goto a
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if O == 0 {
		goto t
	}
	P = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, O, l2)
	a = m.M
	if P != 0 {
		b = P
		goto a
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if Q == 0 {
		goto u
	}
	R = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Q, l2)
	a = m.M
	if R != 0 {
		b = R
		goto a
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if S == 0 {
		goto v
	}
	T = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, S, l2)
	a = m.M
	if T != 0 {
		b = T
		goto a
	}
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if U == 0 {
		goto w
	}
	V = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, U, l2)
	a = m.M
	if V != 0 {
		b = V
		goto a
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if W == 0 {
		goto x
	}
	X = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, W, l2)
	a = m.M
	if X != 0 {
		b = X
		goto a
	}
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if Y == 0 {
		goto y
	}
	Z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Y, l2)
	a = m.M
	if Z != 0 {
		b = Z
		goto a
	}
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if aa == 0 {
		goto z
	}
	ab = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aa, l2)
	a = m.M
	if ab != 0 {
		b = ab
		goto a
	}
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ac == 0 {
		goto A
	}
	ad = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ac, l2)
	a = m.M
	if ad != 0 {
		b = ad
		goto a
	}
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ae == 0 {
		goto B
	}
	af = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ae, l2)
	a = m.M
	if af != 0 {
		b = af
		goto a
	}
B:
	b = 0
a:
	return b
}
func Fn7106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6845(m, l0)
	a = m.M
	goto c
a:
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fp == 0 {
		goto b
	}
	Fn7095(m, 0)
	a = m.M
	dx = m.G1
	Fn6832(m, dx+94887, b, dx+1435)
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
	Fn6868(m, fo, aO, aO, aO)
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
	fg = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[3])))
	aK = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[4])))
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
	R = Fn6824(m, Q, c9, da)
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
	dh = Fn7091(m, l0, R, c+12)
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
	O = Fn6824(m, N, cH, cI)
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
	cP = Fn7091(m, l0, O, c+12)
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
	bO = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[5])))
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
	ef = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[3])))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[6])))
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
	G = Fn6824(m, F, bB, bC)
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
	bJ = Fn7091(m, l0, G, c+12)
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
	ba = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[1])))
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
	m.Env.PyErr_SetString(m, dE, dC+77816)
	a = m.M
	b = aQ
	goto a
aL:
	dF = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[0])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[1])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[2])))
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
	a4 = Fn7091(m, l0, B, c+12)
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
	bc = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[7])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[8])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[5])))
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
	bj = Fn6835(m, ap)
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
	bw = Fn6835(m, ar)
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
	es = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[3])))
	aw = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[9])))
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
	ex = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[3])))
	ax = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[10])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[1])))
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
	bW = Fn6835(m, aw)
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
	b0 = Fn6835(m, ax)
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
	b5 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[7])))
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
	cf = Fn6824(m, J, cd, ce)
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
	co = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[1])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[11])))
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
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[12])))
	if eV == 0 {
		goto bq
	}
	eW = m.G5
	if y == eW {
		eX = m.G23
		eY = *(*int32)(unsafe.Add(a, uint32(eX)))
		aC = 0
		Fn6868(m, eY, aC, aC, aC)
		a = m.M
		b = 138
		goto a
	}
bq:
	eZ = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[1])))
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
	e8 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[3])))
	aE = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[13])))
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
	cC = Fn6835(m, aE)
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
	Fn6856(m, l0+16)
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
	c4 = Fn6835(m, aK)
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
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
}
func Fn7173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, dE, b, e, dF, dG, aR, dH, dI, dJ, dK, dL, aS, dM, ag, dN int32
	var z, aT, aU, dO, dP, dQ, aV, g, dR, aW, dS, aX, dT, dU, d, W int32
	var aY, aZ, dV, ah, dW, A, a0, a1, dX, dY, dZ, a2, f, a3, d0, ai int32
	var d1, B, a4, a5, d2, d3, d4, a6, s, d5, d6, aj, ak, a7, a8, a9 int32
	var ba, C, t, bb, bc, d7, D, bd, be, bf, bg, bh, bi, d8, d9, al int32
	var am, bj, bk, bl, bm, u, bn, E, bo, an, bp, bq, br, bs, bt, bu int32
	var ea, eb, bv, ao, ec, ed, n, ee, ef, ap, aq, bw, bx, by, bz, ar int32
	var bA, F, bB, G, bC, bD, bE, bF, bG, as, bH, bI, bJ, bK, eg, eh int32
	var p, ei, q, bL, ej, ek, el, H, at, bM, au, bN, bO, bP, bQ, I int32
	var bR, av, aw, ax, em, en, ay, bS, eo, ep, az, aA, bT, eq, er, J int32
	var bU, X, bV, bW, bX, es, bY, et, aB, eu, K, bZ, b0, ev, ew, ex int32
	var b1, i, ey, ez, aC, aD, b2, b3, b4, b5, L, v, b6, b7, b8, N int32
	var b9, ca, cb, cc, cd, ce, cf, cg, aE, ch, ci, o, cj, eA, eB, ck int32
	var aF, eC, Y, cl, cm, cn, co, eD, eE, eF, eG, eH, eI, eJ, eK, cp int32
	var cq, eL, r, aG, cr, cs, ct, eM, aH, eN, O, cu, cv, eO, eP, eQ int32
	var cw, j, eR, eS, aI, aJ, cx, cy, cz, cA, P, w, cB, cC, cD, Q int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, aK, cM, cN, aL, cO, eT, R, Z int32
	var cP, cQ, eU, cR, cS, cT, cU, aa, cV, cW, eV, eW, cX, cY, cZ, ab int32
	var x, c0, c1, ac, c2, c3, c4, eX, aM, eY, S, c5, c6, eZ, e0, e1 int32
	var c7, k, e2, e3, aN, aO, c8, c9, da, db, T, y, dc, dd, de, U int32
	var df, dg, dh, di, dj, dk, dl, dm, aP, dn, do, aQ, dp, e4, V, ad int32
	var dq, dr, e5, ds, dt, du, dv, ae, dw, dx, e6, e7, dy, dz, dA, c int32
	var e8, dB, e9, af, h int32
	var fa, fb, dC, dD int64
	var fc float64
	l = 0
	dE = m.G0
	b = dE - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dF {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	case 5:
		goto ap
	case 6:
		goto aq
	default:
		h = l
	}
b:
	m.G0 = b + 16
	return h
y:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = V
	m.Env.PyObject_GC_Track(m, af)
	a = m.M
	h = af
	goto b
e:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = e9
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6845(m, l0)
	a = m.M
	goto e
a:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if e8 == 0 {
		goto c
	}
	Fn7095(m, 1)
	a = m.M
	dB = m.G1
	Fn6832(m, dB+19913, c, dB+1435)
	a = m.M
	goto c
ar:
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[14])))
	dy = m.Env.X_PyObject_GC_New(m, e7)
	a = m.M
	if dy != 0 {
		af = dy
		goto y
	}
	dz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dz {
		h = l
		goto b
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dA
	if dA != 0 {
		h = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	h = l
	goto b
as:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ae == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dw {
		goto k
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dx
	if dx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dp {
		V = aQ
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dp + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = e4
at:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dq {
		goto l
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dr
	if dr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	e5 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[15])))
	if ds == 0 {
		goto ar
	}
	dt = m.G1
	du = ds + -1
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[15]))) = du
	dv = *(*int32)(unsafe.Add(a, uint32(dt+937076+du<<2+2488)))
	m.Env.X_Py_NewReference(m, dv)
	a = m.M
	af = dv
	goto y
z:
	c4 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[3])))
	aM = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[4])))
	eY = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eX, aM, eY)
	a = m.M
	if S == 0 {
		goto au
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c5 {
		k = S
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c5 + 1
	k = S
A:
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e3 = m.G43
	if e2 == e3 {
		goto av
	}
	T = k
	y = 0
	dc = b + 4
	dd = -2147483648
aw:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	U = Fn6824(m, T, dc, dd)
	a = m.M
	if y == de {
		goto m
	}
	df = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < df {
		goto m
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dg
	if dg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dh {
		goto B
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = di
	if di != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	dj = 528
	if U == 0 {
		c = dj
		goto a
	}
	dk = Fn7091(m, l0, U, b+12)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dl {
		goto C
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dm
	if dm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	if dk == 1 {
		goto as
	}
	if dk != 0 {
		c = dj
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dn {
		goto f
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = do
	if do != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto f
n:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto D
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c1
	if c1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	ac = 531
	if x == 0 {
		c = ac
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c2 {
		c = ac
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c3
	if c3 != 0 {
		c = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = ac
	goto a
o:
	x = 0
	goto n
E:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = R
	m.Env.PyObject_GC_Track(m, ab)
	a = m.M
	h = ab
	goto b
ax:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[14])))
	cX = m.Env.X_PyObject_GC_New(m, eW)
	a = m.M
	if cX != 0 {
		ab = cX
		goto E
	}
	cY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cY {
		h = l
		goto b
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cZ
	if cZ != 0 {
		h = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	h = l
	goto b
ay:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cV {
		goto p
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cW
	if cW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	goto e
g:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cO {
		R = aL
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cO + 1
	eT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = eT
az:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cP {
		goto q
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cQ
	if cQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	eU = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[15])))
	if cR == 0 {
		goto ax
	}
	cS = m.G1
	cT = cR + -1
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[15]))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(cS+937076+cT<<2+2488)))
	m.Env.X_Py_NewReference(m, cU)
	a = m.M
	ab = cU
	goto E
d:
	if r != 0 {
		goto aA
	}
	c = 538
	goto a
aB:
	cp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if cn != 0 {
		goto aC
	}
	cq = cp
aD:
	eL = m.Env.PyLong_FromLong(m, cq+-1)
	a = m.M
	r = eL
	goto d
aE:
	eI = m.G35
	if cj != eI {
		goto aF
	}
	fc = *(*float64)(unsafe.Add(a, uint32(o)+8))
	eJ = m.Env.PyFloat_FromDouble(m, base.F64_add(fc, float64(-1)))
	a = m.M
	r = eJ
	goto d
aG:
	cn = aF & 2
	co = int32(uint32(aF) >> 3)
	if co == 1 {
		goto aB
	}
	if co != 2 {
		goto aH
	}
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	dC = fa<<30 | fb
	if cn != 0 {
		goto aI
	}
	dD = dC
aJ:
	eD = m.Env.PyLong_FromLongLong(m, dD+-1)
	a = m.M
	r = eD
	goto d
aK:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		goto r
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto e
F:
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eA = m.G36
	eB = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[16])))
	if cj != eA {
		goto aE
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aF&1 == 0 {
		goto aG
	}
	eC = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	r = eC
	goto d
aL:
	bY = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[3])))
	aB = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[6])))
	eu = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, et, aB, eu)
	a = m.M
	if K == 0 {
		goto aM
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		i = K
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ + 1
	i = K
G:
	ey = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ez = m.G43
	if ey == ez {
		goto aN
	}
	L = i
	v = 0
	b6 = b + 4
	b7 = -2147483648
aO:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	N = Fn6824(m, L, b6, b7)
	a = m.M
	if v == b8 {
		goto s
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b9 {
		goto s
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ca
	if ca != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	cb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cb {
		goto H
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cc
	if cc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	cd = 537
	if N == 0 {
		c = cd
		goto a
	}
	ce = Fn7091(m, l0, N, b+12)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cf {
		goto I
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cg
	if cg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	if ce == 1 {
		goto aK
	}
	if ce != 0 {
		c = cd
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ch {
		goto J
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ci
	if ci != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto F
h:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < bX {
		goto c
	}
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(es))) = bX + 1
	goto c
K:
	if bV != 0 {
		goto aL
	}
	goto h
i:
	bV = base.B2i32(0 < X)
	goto K
t:
	if J == 0 {
		goto h
	}
	if H&2 != 0 {
		goto aP
	}
	bU = J
aQ:
	X = bU
	goto i
aR:
	eq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	er = *(*int32)(unsafe.Add(a, uint32(p)+12))
	J = eq - er
	goto t
aS:
	aA = 531
	if 1073741823 < W {
		c = aA
		goto a
	}
	bT = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	if bT != 0 {
		c = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = aA
	goto a
L:
	eh = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[17])))
	ei = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p == ei {
		goto M
	}
	if q == p {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ej = m.G35
	if bL != ej {
		goto aT
	}
	ek = Fn7159(m, q, p)
	a = m.M
	az = ek
aU:
	if 0 <= az {
		bV = az
		goto K
	}
	c = 536
	goto a
aV:
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto e
j:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		goto c
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = bK + 1
	goto c
u:
	dR = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[18])))
	dS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if aX == 0 {
		goto aW
	}
	dT = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, g, aW)
	a = m.M
	d = dT
aX:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto aS
	}
	if 1073741823 < W {
		goto N
	}
	aY = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	aZ = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[3])))
	ah = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[9])))
	dW = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dV, ah, dW)
	a = m.M
	if A == 0 {
		goto aY
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		f = A
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a0 + 1
	f = A
O:
	a3 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[3])))
	ai = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[19])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, d0, ai, d1)
	a = m.M
	if B == 0 {
		goto aZ
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		s = B
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a4 + 1
	s = B
P:
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d6 = m.G43
	if d5 == d6 {
		goto a0
	}
	C = f
	t = 0
	bb = b + 4
	bc = -2147483646
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d7
	D = Fn6824(m, C, bb, bc)
	a = m.M
	if t == 0 {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bd {
		goto v
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto Q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto R
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	if D == 0 {
		goto o
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d9 = m.G43
	if d8 == d9 {
		goto a2
	}
	u = 0
	bn = b + 4
	E = d
	bo = -2147483647
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	an = Fn6824(m, E, bn, bo)
	a = m.M
	if u == 0 {
		goto w
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto w
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < br {
		goto S
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	if bs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bt {
		goto T
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bu
	if bu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	if an != 0 {
		goto a4
	}
	c = 531
	goto a
aq:
	if l2 != 0 {
		goto L
	}
	c = 540
	goto a
ap:
	if l2 != 0 {
		goto g
	}
	c = 539
	goto a
ao:
	if l2 != 0 {
		goto F
	}
	c = 537
	goto a
an:
	if l2 != 0 {
		goto j
	}
	c = 533
	goto a
a5:
	aS = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[3])))
	ag = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[20])))
	dN = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dM, ag, dN)
	a = m.M
	if z == 0 {
		goto a6
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		g = z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aT + 1
	g = z
	goto u
am:
	if l2 != 0 {
		goto z
	}
	c = 529
	goto a
al:
	if l2 != 0 {
		goto f
	}
	c = 528
	goto a
ak:
	dG = m.G5
	if l2 == dG {
		goto a7
	}
	aR = 525
	if l2 == 0 {
		c = aR
		goto a
	}
	dH = m.G1
	dI = m.G10
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	m.Env.PyErr_SetString(m, dJ, dH+34095)
	a = m.M
	c = aR
	goto a
a7:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dL = m.G5
	if dK != dL {
		goto a5
	}
	goto z
a6:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto U
	}
	dO = m.G11
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, aU, dP)
	a = m.M
	if dQ != 0 {
		goto a8
	}
	c = 531
	goto a
U:
	aV = Fn6835(m, ag)
	a = m.M
	if aV != 0 {
		g = aV
		goto u
	}
	c = 531
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aW:
	dU = m.Env.PyObject_GetAttr(m, g, aW)
	a = m.M
	d = dU
	goto aX
aY:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto a9
	}
	dX = m.G11
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, a1, dY)
	a = m.M
	if dZ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	a2 = Fn6835(m, ah)
	a = m.M
	if a2 == 0 {
		goto o
	}
	f = a2
	goto O
aZ:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto ba
	}
	d2 = m.G11
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, a5, d3)
	a = m.M
	if d4 == 0 {
		x = f
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	a6 = Fn6835(m, ai)
	a = m.M
	if a6 == 0 {
		x = f
		goto n
	}
	s = a6
	goto P
a0:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a7 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a7 + 1
bb:
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a8 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a8 + 1
bc:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto V
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	C = aj
	t = ak
	bb = b
	bc = 3
	goto a1
a2:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bj {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bj + 1
bd:
	bk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bk {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bk + 1
be:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto W
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	u = am
	bn = b
	E = al
	bo = 2
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[17])))
	bv = Fn7154(m, an, eb)
	a = m.M
	if !(0 <= bv) {
		c = 532
		goto a
	}
	if bv == 0 {
		goto L
	}
	ao = 533
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[4])))
	n = Fn6822(m, ed)
	a = m.M
	if n == 0 {
		c = ao
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ef = m.G43
	if ee == ef {
		goto bf
	}
	ar = 0
	bA = b + 4
	F = n
	bB = -2147483648
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	G = Fn6824(m, F, bA, bB)
	a = m.M
	Fn6787(m, ar)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto X
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	if G == 0 {
		c = ao
		goto a
	}
	bE = Fn7091(m, l0, G, b+12)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bF {
		goto Y
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bG
	if bG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	if bE == 1 {
		goto aV
	}
	if bE != 0 {
		c = ao
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto j
bf:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bw {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bw + 1
bh:
	bx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bx + 1
bi:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto Z
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	ar = aq
	bA = b
	F = ap
	bB = 1
	goto bg
M:
	eo = m.Env.PyObject_RichCompare(m, q, p, int32(4))
	a = m.M
	ep = Fn6823(m, eo)
	a = m.M
	az = ep
	goto aU
aT:
	el = m.G36
	if bL != el {
		goto M
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+8))
	at = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if H != at {
		goto bj
	}
	I = int32(uint32(H) >> 3)
bk:
	if I == 0 {
		goto h
	}
	if I == 1 {
		goto aR
	}
	bR = I<<2 + 8
	av = I
	aw = q + bR
	ax = p + bR
bl:
	em = *(*int32)(unsafe.Add(a, uint32(aw)))
	en = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = em - en
	if uint32(av) < 2 {
		J = ay
		goto t
	}
	bS = -4
	if ay == 0 {
		av = av + -1
		aw = aw + bS
		ax = ax + bS
		goto bl
	}
	J = ay
	goto t
bj:
	bM = 3
	au = H & bM
	bN = at & bM
	if !(uint32(au) <= uint32(bN)) {
		X = -1
		goto i
	}
	if !(uint32(bN) <= uint32(au)) {
		X = 1
		goto i
	}
	bO = 3
	bP = int32(uint32(H) >> (uint(bO) % 32))
	bQ = (bP - int32(uint32(at)>>(uint(bO)%32))) * (1 - au)
	if bQ != 0 {
		X = bQ
		goto i
	}
	I = bP
	goto bk
aP:
	bU = 0 - J
	goto aQ
aM:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto aa
	}
	ev = m.G11
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, b0, ew)
	a = m.M
	if ex != 0 {
		goto bm
	}
	c = 537
	goto a
aa:
	b1 = Fn6835(m, aB)
	a = m.M
	if b1 != 0 {
		i = b1
		goto G
	}
	c = 537
	goto a
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aN:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b2 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b2 + 1
bn:
	b3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b3 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b3 + 1
bo:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b4 {
		goto ab
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	if b5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	L = aC
	v = aD
	b6 = b
	b7 = 1
	goto aO
aH:
	eE = m.G36
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+48))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	eH = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, o, ck)
	a = m.M
	r = eH
	goto d
aI:
	dD = 0 - dC
	goto aJ
aF:
	eK = m.Env.PyNumber_InPlaceSubtract(m, o, ck)
	a = m.M
	r = eK
	goto d
aC:
	cq = 0 - cp
	goto aD
aA:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	cr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cr {
		goto ac
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cs
	if cs != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ac:
	ct = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[3])))
	aH = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[13])))
	eN = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aH, eN)
	a = m.M
	if O == 0 {
		goto bp
	}
	cu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cu {
		j = O
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cu + 1
	j = O
ad:
	eR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eS = m.G43
	if eR == eS {
		goto bq
	}
	P = j
	w = 0
	cB = b + 4
	cC = -2147483648
br:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	Q = Fn6824(m, P, cB, cC)
	a = m.M
	if w == cD {
		goto x
	}
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cE {
		goto x
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cF
	if cF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	cG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cG {
		goto ae
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cH
	if cH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	cI = 539
	if Q == 0 {
		c = cI
		goto a
	}
	cJ = Fn7091(m, l0, Q, b+12)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	if cJ == 1 {
		goto ay
	}
	if cJ != 0 {
		c = cI
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cM {
		goto g
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cN
	if cN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto g
bp:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto ag
	}
	eO = m.G11
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, cv, eP)
	a = m.M
	if eQ != 0 {
		goto bs
	}
	c = 539
	goto a
ag:
	cw = Fn6835(m, aH)
	a = m.M
	if cw != 0 {
		j = cw
		goto ad
	}
	c = 539
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bq:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cx {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cx + 1
bt:
	cy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cy {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cy + 1
bu:
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto ah
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ah:
	P = aI
	w = aJ
	cB = b
	cC = 1
	goto br
au:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto ai
	}
	eZ = m.G11
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, c6, e0)
	a = m.M
	if e1 != 0 {
		goto bv
	}
	c = 528
	goto a
ai:
	c7 = Fn6835(m, aM)
	a = m.M
	if c7 != 0 {
		k = c7
		goto A
	}
	c = 528
	goto a
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
av:
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c8 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c8 + 1
bw:
	c9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c9 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = c9 + 1
bx:
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < da {
		goto aj
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = db
	if db != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	T = aN
	y = aO
	dc = b
	dd = 1
	goto aw
}
func Fn8801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var es, c, bY, et, a7, a8, bZ, a9, b0, ba, eu, ev, b1, ew, b2, ex int32
	var b3, bb, ey, am, ez, eA, eB, an, b4, b5, ao, b6, bc, bd, b7, eC int32
	var b8, eD, b9, d, ca, eE, eF, be, eG, J, cb, eH, D, eI, cc, cd int32
	var ce, eJ, eK, eL, ap, cf, cg, ch, ci, cj, eM, eN, eO, bf, eP, K int32
	var bg, ck, eQ, eR, bh, eS, eT, h, cl, cm, eU, eV, cn, E, co, cp int32
	var cq, cr, eW, eX, eY, aq, cs, ct, g, cu, e, eZ, bi, cv, e0, e1 int32
	var L, cw, e2, bj, e3, N, cx, cy, e4, e5, e6, cz, o, e7, cA, e8 int32
	var cB, e9, fa, p, bk, bl, cC, cD, fb, fc, bm, bn, cE, cF, cG, cH int32
	var O, cI, F, cJ, cK, j, cL, cM, cN, cO, cP, fd, fe, cQ, cR, cS int32
	var ar, ff, cT, cU, fg, bo, as, at, au, cV, av, f, P, cW, aw, cX int32
	var b, v, k, w, q, x, l, y, fh, fi, cY, fj, bp, cZ, bq, c0 int32
	var c1, br, bs, c2, c3, fk, fl, fm, c4, c5, n, ax, c6, c7, c8, c9 int32
	var da, db, fn, fo, G, bt, dc, dd, de, fp, fq, fr, fs, ft, fu, fv int32
	var fw, df, dg, fx, H, i, dh, di, fy, Q, fz, dj, fA, fB, fC, fD int32
	var dk, fE, R, bu, dl, bv, dm, dn, do, dp, S, dq, bw, bx, by, fF int32
	var fG, bz, dr, fH, bA, fI, ds, r, fJ, fK, fL, fM, fN, ay, dt, du int32
	var fO, fP, fQ, dv, fR, fS, dw, fT, az, bB, aA, fU, fV, bC, fW, aB int32
	var dx, fX, aC, bD, aD, fY, dy, fZ, bE, f0, aE, dz, f1, dA, f2, aF int32
	var bF, aG, dB, f3, dC, f4, bG, f5, aH, dD, f6, aI, bH, aJ, dE, f7 int32
	var f8, bI, f9, aK, dF, s, ga, gb, gc, gd, ge, aL, dG, dH, u, dI int32
	var gf, gg, dJ, T, dK, dL, dM, dN, dO, dP, dQ, z, U, V, dR, dS int32
	var dT, bJ, t, aM, aN, aO, dU, aP, dV, gh, gi, dW, dX, dY, aQ, bK int32
	var bL, W, bM, bN, bO, bP, bQ, dZ, d0, X, Y, Z, aa, ab, ac, ad int32
	var ae, aR, aS, aT, aU, aV, aW, aX, aY, d1, d2, aZ, a0, a1, a2, a3 int32
	var A, B, a4, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, bR, bS, bT int32
	var bU, bV, bW, bX, ed, af, C, ag, ah, ai, aj, ee, ef, eg, eh, ei int32
	var ej, ek, el, a5, em, en, a6, eo, ep, ak, al int32
	var gj, gk, gl, eq, er int64
	var gm, gn, gp, I float64
	_, _, _ = eB, eI, eL
	es = m.G0
	c = es - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	bY = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = et
	gj = *(*int64)(unsafe.Add(a, uint32(bY)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gj
	if l3 == 0 {
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a7 < 0 {
		goto o
	}
	if a7 == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 66163
	eI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto as
	}
	cc = D + 6181
at:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cc
	if l2 < 1 {
		goto au
	}
	cd = 2
av:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cd
	if l2 < 1 {
		goto aw
	}
	ce = D + 30144
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ce
	eJ = m.G10
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, D+122397, c)
	a = m.M
g:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ap == 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	ch = m.G1
	Fn8628(m, ch+66159, 355, ch+726)
	a = m.M
	ak = c
	al = 0
h:
	m.G0 = ak + 80
	return al
K:
	if ah == 0 {
		goto q
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ee {
		goto q
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ef
	if ef != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	if af == 0 {
		goto r
	}
	eg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eg {
		goto r
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eh
	if eh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	if aj == 0 {
		goto s
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ei {
		goto s
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ej
	if ej != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	if ag == 0 {
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ek {
		goto t
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = el
	if el != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+72))
	if a5 == 0 {
		goto u
	}
	em = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < em {
		goto u
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = en
	if en != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+76))
	if a6 == 0 {
		ak = C
		al = ai
		goto h
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eo {
		ak = C
		al = ai
		goto h
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ep
	if ep != 0 {
		ak = C
		al = ai
		goto h
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	ak = C
	al = ai
	goto h
v:
	ed = m.G1
	Fn8628(m, ed+66159, bW, ed+726)
	a = m.M
	af = bS
	C = bT
	ag = bU
	ah = bV
	ai = 0
	aj = bX
	goto K
L:
	bR = 0
	bS = bR
	bT = c
	bU = eb
	bV = bR
	bW = ec
	bX = bR
	goto v
M:
	eb = 0
	ec = 361
	goto L
N:
	ea = 0
	bS = ea
	bT = c
	bU = d7
	bV = d8
	bW = d9
	bX = ea
	goto v
i:
	if B == 0 {
		goto w
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d3 {
		goto w
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d4
	if d4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if A == 0 {
		goto x
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d5 {
		goto x
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d6
	if d6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	bS = a2
	bT = aZ
	bU = a0
	bV = a1
	bW = a3
	bX = a4
	goto v
O:
	d1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d1 {
		aZ = c
		a0 = aS
		a1 = aT
		a2 = aU
		a3 = aV
		A = aW
		B = aX
		a4 = aY
		goto i
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d2
	if d2 != 0 {
		aZ = c
		a0 = aS
		a1 = aT
		a2 = aU
		a3 = aV
		A = aW
		B = aX
		a4 = aY
		goto i
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	aZ = c
	a0 = aS
	a1 = aT
	a2 = aU
	a3 = aV
	A = aW
	B = aX
	a4 = aY
	goto i
j:
	if X == 0 {
		aZ = c
		a0 = Y
		a1 = Z
		a2 = aa
		a3 = ab
		A = ac
		B = ad
		a4 = ae
		goto i
	}
	aR = X
	aS = Y
	aT = Z
	aU = aa
	aV = ab
	aW = ac
	aX = ad
	aY = ae
	goto O
y:
	dZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dZ {
		goto P
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d0
	if d0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
P:
	X = bK
	Y = bM
	Z = bN
	aa = bO
	ab = bP
	ac = bQ
	ad = 0
	ae = bL
	goto j
d:
	cu = 0
	e = m.Env.PyList_New(m, cu)
	a = m.M
	if e != 0 {
		goto ay
	}
	d7 = cu
	d8 = g
	d9 = 366
	goto N
z:
	bh = 0
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[23])))
	h = Fn8617(m, eT, bh, bh)
	a = m.M
	if h != 0 {
		goto az
	}
	eb = bh
	ec = 363
	goto L
Q:
	if 1073741823 < bg {
		goto R
	}
	ck = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	if ck != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	eQ = m.G5
	if K == eQ {
		goto z
	}
	g = 0
	goto d
aA:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto aB
	}
	eM = m.G11
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, cj, eN)
	a = m.M
	if eO == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bf = Fn8635(m, be)
	a = m.M
	if bf == 0 {
		goto M
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bf)))
	K = bf
	bg = eP
	goto Q
aC:
	ci = cb + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = ci
	K = J
	bg = ci
	goto Q
k:
	ca = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	eF = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[24])))
	be = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[25])))
	eG = *(*int32)(unsafe.Add(a, uint32(be)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, eF, be, eG)
	a = m.M
	if J == 0 {
		goto aA
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if cb < 1073741824 {
		goto aC
	}
	eH = m.G5
	if J == eH {
		goto z
	}
	g = 0
	goto d
H:
	switch l2 + -1 {
	case 0:
		bc = 0
		goto S
	case 1:
		goto aD
	default:
		goto ar
	}
o:
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if an == 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b4 {
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = b5
	if b5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto g
I:
	ba = 0
	eu = m.G1
	ev = Fn8746(m, l3, l1+l2<<2, c+56, ba, c+72, l2, a7, eu+66163, ba)
	a = m.M
	if ev < ba {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if b1 != 0 {
		bb = b1
		goto aE
	}
	ew = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < b2 {
		goto aF
	}
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(ex))) = b2 + 1
aF:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b3
	bb = b3
aE:
	if l2 != 0 {
		d = bb
		goto k
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ey != 0 {
		d = bb
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = am + 66163
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = am + 7131
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = am + 122975
	ez = m.G10
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, am+122397, c+32)
	a = m.M
	goto o
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b0 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a9
	goto I
aq:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bZ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bZ + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a8
	goto J
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bd
	if bc != 0 {
		d = bc
		goto k
	}
	eC = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < b8 {
		goto aJ
	}
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(eD))) = b8 + 1
aJ:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b9
	d = b9
	goto k
aD:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b6 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b6 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ao
	bc = ao
	goto S
as:
	cc = D + 7131
	goto at
au:
	cd = 1
	goto av
aw:
	ce = D + 122975
	goto ax
R:
	eR = m.G5
	if K == eR {
		goto z
	}
	g = 0
	goto d
az:
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cl {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cl + 1
aL:
	cm = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	cn = 0
	E = m.Env.PyObject_VectorcallMethod(m, eV, c+56, int32(-2147483646), cn)
	a = m.M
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
	if E == 0 {
		d7 = cn
		d8 = h
		d9 = 364
		goto N
	}
	cq = 0
	cr = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[24])))
	eX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[25])))
	eY = m.Env.PyDict_SetItem(m, eW, eX, E)
	a = m.M
	if !(cq <= eY) {
		aq = 0
		bK = cq
		bL = aq
		W = E
		bM = aq
		bN = h
		bO = aq
		bP = 364
		bQ = aq
		goto y
	}
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cs {
		g = h
		goto d
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ct
	if ct != 0 {
		g = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	g = h
	goto d
ay:
	eZ = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[28])))
	cv = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cv {
		L = bi
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cv + 1
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[28])))
	L = e1
aM:
	cw = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[24])))
	bj = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[25])))
	e3 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, e2, bj, e3)
	a = m.M
	if N == 0 {
		goto aN
	}
	cx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cx {
		o = N
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cx + 1
	o = N
U:
	e7 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[29])))
	e8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if cB == 0 {
		goto aO
	}
	e9 = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, o, cA)
	a = m.M
	p = e9
aP:
	bk = 367
	if p != 0 {
		goto aQ
	}
	bl = 0
	X = L
	Y = bl
	Z = g
	aa = e
	ab = bk
	ac = bl
	ad = o
	ae = bl
	goto j
V:
	aQ = 0
	X = L
	Y = aQ
	Z = g
	aa = e
	ab = dY
	ac = aQ
	ad = aQ
	ae = aQ
	goto j
W:
	dY = 367
	goto V
aN:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto aR
	}
	e4 = m.G11
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_GivenExceptionMatches(m, cy, e5)
	a = m.M
	if e6 == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	cz = Fn8635(m, bj)
	a = m.M
	if cz == 0 {
		goto W
	}
	o = cz
	goto U
aO:
	fa = m.Env.PyObject_GetAttr(m, o, cA)
	a = m.M
	p = fa
	goto aP
aQ:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto X
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	fb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fc = m.G43
	if fb == fc {
		goto aS
	}
	O = p
	cI = c + 60
	F = 0
	cJ = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eE
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = F
	cK = 0
	j = Fn8626(m, O, cI, cJ, cK)
	a = m.M
	if F == cK {
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cL {
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cM
	if cM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto Y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	if j == 0 {
		dY = bk
		goto V
	}
	cP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fd = m.G20
	if cP == fd {
		goto aU
	}
	fe = m.G21
	if cP != fe {
		goto aV
	}
aU:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if cQ <= 1073741823 {
		goto aW
	}
	av = 0
	f = j
	P = 0
B:
	cW = 16
	aw = d + cW
	cX = 0
	v = L
	w = cX
	x = av
	y = cX
	b = v
	k = w
	q = x
	l = y
C:
	if P != 0 {
		goto aX
	}
	fh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fi = m.G20
	cY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fh != fi {
		goto aY
	}
	if cY <= q {
		goto l
	}
	fj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(fj+q<<2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if cZ < 1073741824 {
		c1 = cZ
		br = bp
		goto Z
	}
	bs = bp
aa:
	n = bs
	ax = q + 1
aZ:
	if k == 0 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		goto D
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c8 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c8 + 1
a0:
	if l == 0 {
		goto E
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c9 {
		goto E
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = da
	if da != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	db = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fn = m.G36
	fo = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[28])))
	if db != fn {
		goto a1
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bt&1 == 0 {
		goto a2
	}
	dc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dc {
		i = G
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dc + 1
	i = G
ab:
	dh = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dh {
		goto ac
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	if di != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ac:
	fy = m.G5
	if d == fy {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fz = m.G35
	if Q != fz {
		goto a3
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fA = m.G35
	if dj != fA {
		goto a4
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+8))
	gp = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_gt(gn, gp) == 0 {
		goto a
	}
b:
	dM = *(*int32)(unsafe.Add(a, uint32(f)))
	if dM <= 1073741823 {
		goto a5
	}
	z = i
	U = n
	V = b
m:
	dR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dR {
		goto ad
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dS
	if dS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dT {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dT + 1
a6:
	af = e
	C = c
	ag = U
	ah = g
	ai = e
	aj = V
	goto K
aS:
	bm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cE {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cE + 1
a7:
	cF = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cF {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cF + 1
a8:
	cG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cG {
		goto ae
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cH
	if cH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	O = bm
	cI = c + 56
	F = bn
	cJ = 2
	goto aT
af:
	if 1073741823 < bo {
		av = as
		f = at
		P = au
		goto B
	}
	cV = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	if cV != 0 {
		av = as
		f = at
		P = au
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	av = as
	f = at
	P = au
	goto B
aV:
	ar = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if ar != 0 {
		goto a9
	}
	cU = 0
ba:
	bK = L
	bL = 0
	W = j
	bM = 0
	bN = g
	bO = e
	bP = 367
	bQ = cU
	goto y
aW:
	cR = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	cS = 0
	bo = cR
	as = cS
	at = j
	au = cS
	goto af
bb:
	fg = *(*int32)(unsafe.Add(a, uint32(j)))
	bo = fg
	as = -1
	at = ar
	au = cT
	goto af
a9:
	ff = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ff)+112))
	if cT != 0 {
		goto bb
	}
	cU = ar
	goto ba
bc:
	dU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dU <= aP {
		goto ag
	}
	if aP <= dU>>1 {
		goto ag
	}
	dV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dV {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dV + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aP + 1
	gh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(gh+aP<<2))) = t
be:
	dW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dW {
		v = i
		w = n
		x = ax
		y = b
		b = v
		k = w
		q = x
		l = y
		goto C
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dX
	if dX != 0 {
		v = i
		w = n
		x = ax
		y = b
		b = v
		k = w
		q = x
		l = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	v = i
	w = n
	x = ax
	y = b
	b = v
	k = w
	q = x
	l = y
	goto C
n:
	aR = aM
	aS = n
	aT = g
	aU = e
	aV = aN
	aW = f
	aX = aO
	aY = b
	goto O
a:
	bJ = 0
	t = Fn8773(m, n, bJ, bJ)
	a = m.M
	if t != 0 {
		goto bc
	}
	aM = i
	aN = 370
	aO = bJ
	goto n
ah:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	z = dO
	U = dP
	V = dQ
	goto m
l:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c4 <= 1073741823 {
		goto bf
	}
	z = b
	U = k
	V = l
	goto m
aX:
	c2 = m.T0[P].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if c2 != 0 {
		n = c2
		ax = q
		goto aZ
	}
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto l
	}
	fk = m.G22
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = Fn8650(m, c3, fl)
	a = m.M
	if fm != 0 {
		goto bg
	}
	X = b
	Y = k
	Z = g
	aa = e
	ab = bk
	ac = f
	ad = 0
	ae = l
	goto j
Z:
	*(*int32)(unsafe.Add(a, uint32(br))) = c1 + 1
	bs = br
	goto aa
aY:
	if cY <= q {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f+cW+q<<2)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c0 {
		bs = bq
		goto aa
	}
	c1 = c0
	br = bq
	goto Z
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bf:
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	if c5 == 0 {
		dO = b
		dP = k
		dQ = l
		goto ah
	}
	z = b
	U = k
	V = l
	goto m
f:
	if H != 0 {
		i = H
		goto ab
	}
	aM = b
	aN = 367
	aO = 0
	goto n
bh:
	df = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dd != 0 {
		goto bi
	}
	dg = df
bj:
	fx = m.Env.PyLong_FromLong(m, dg+1)
	a = m.M
	H = fx
	goto f
a1:
	fu = m.G35
	if db != fu {
		goto bk
	}
	gm = *(*float64)(unsafe.Add(a, uint32(b)+8))
	fv = m.Env.PyFloat_FromDouble(m, base.F64_add(gm, float64(1)))
	a = m.M
	H = fv
	goto f
a2:
	dd = bt & 2
	de = int32(uint32(bt) >> 3)
	if de == 1 {
		goto bh
	}
	if de != 2 {
		goto bl
	}
	gk = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	gl = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	eq = gk<<30 | gl
	if dd != 0 {
		goto bm
	}
	er = eq
bn:
	fp = m.Env.PyLong_FromLongLong(m, er+1)
	a = m.M
	H = fp
	goto f
bl:
	fq = m.G36
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+48))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, b, G)
	a = m.M
	H = ft
	goto f
bm:
	er = 0 - eq
	goto bn
bk:
	fw = m.Env.PyNumber_Add(m, b, G)
	a = m.M
	H = fw
	goto f
bi:
	dg = 0 - df
	goto bj
ai:
	if dL <= 0 {
		goto a
	}
	goto b
F:
	if T == 0 {
		goto a
	}
	if R&2 != 0 {
		goto bo
	}
	dK = T
bp:
	dL = dK
	goto ai
G:
	aM = i
	aN = 368
	aO = 0
	goto n
aj:
	if dJ == 0 {
		goto a
	}
	goto b
bq:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = gf - gg
	goto F
c:
	dI = 0
	if dI <= u {
		dJ = u
		goto aj
	}
	aM = i
	aN = 368
	aO = dI
	goto n
e:
	s = m.Env.PyObject_RichCompare(m, b, d, int32(4))
	a = m.M
	if s == 0 {
		goto G
	}
	ga = m.G31
	if s == ga {
		goto ak
	}
	gb = m.G30
	if s == gb {
		goto ak
	}
	gc = m.G5
	if s != gc {
		goto br
	}
ak:
	gd = m.G31
	aL = base.B2i32(s == gd)
bs:
	dG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dG {
		u = aL
		goto c
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		u = aL
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	u = aL
	goto c
a3:
	fD = m.G36
	if Q != fD {
		goto bt
	}
	if b == d {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fE = m.G36
	if dk != fE {
		goto bu
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if R != bu {
		goto bv
	}
	S = int32(uint32(R) >> 3)
bw:
	if S == 0 {
		goto a
	}
	if S == 1 {
		goto bq
	}
	dq = S << 2
	bw = S
	bx = d + 8 + dq
	by = b + dq + 8
bx:
	fF = *(*int32)(unsafe.Add(a, uint32(by)))
	fG = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = fF - fG
	if uint32(bw) < 2 {
		T = bz
		goto F
	}
	dr = -4
	if bz == 0 {
		bw = bw + -1
		bx = bx + dr
		by = by + dr
		goto bx
	}
	T = bz
	goto F
a4:
	fB = m.G36
	if dj != fB {
		goto e
	}
	fC = Fn8747(m, b, d)
	a = m.M
	u = fC
	goto c
bt:
	fO = m.G17
	if Q != fO {
		goto by
	}
	if b == d {
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fQ = m.G17
	if fP != fQ {
		goto e
	}
	dv = m.Env.PyUnicode_Compare(m, b, d)
	a = m.M
	if dv != -1 {
		goto bz
	}
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR != 0 {
		goto G
	}
bz:
	dJ = base.B2i32(0 < dv)
	goto aj
bu:
	fH = m.G35
	if dk != fH {
		goto e
	}
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(bA) {
		goto bA
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_lt(I, base.F64_convert_i32_s(fI*(1-bA&3))) == 0 {
		goto a
	}
	goto b
bv:
	dl = 3
	bv = R & dl
	dm = bu & dl
	if !(uint32(bv) <= uint32(dm)) {
		goto a
	}
	if !(uint32(dm) <= uint32(bv)) {
		goto b
	}
	dn = 3
	do = int32(uint32(R) >> (uint(dn) % 32))
	dp = (do - int32(uint32(bu)>>(uint(dn)%32))) * (1 - bv)
	if dp != 0 {
		dL = dp
		goto ai
	}
	S = do
	goto bw
bA:
	if uint64(base.I64_reinterpret_f64(I)<<1) < 18437736874454810624 {
		goto bB
	}
	if base.F64_lt(I, float64(0)) == 0 {
		goto a
	}
	goto b
bB:
	ds = bA & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto bC
	}
	if 1 < uint32(ds) {
		goto a
	}
	if base.F64_lt(I, float64(1.073741824e+09)) != 0 {
		goto b
	}
bD:
	r = m.Env.PyObject_RichCompare(m, b, d, int32(4))
	a = m.M
	if r == 0 {
		goto G
	}
	fJ = m.G31
	if r == fJ {
		goto al
	}
	fK = m.G30
	if r == fK {
		goto al
	}
	fL = m.G5
	if r != fL {
		goto bE
	}
al:
	fM = m.G31
	ay = base.B2i32(r == fM)
bF:
	dt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dt {
		u = ay
		goto c
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = du
	if du != 0 {
		u = ay
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	u = ay
	goto c
bC:
	if ds == 0 {
		goto b
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bD
bE:
	fN = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	ay = fN
	goto bF
by:
	fS = m.G37
	if Q != fS {
		goto bG
	}
	if b == d {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fT = m.G37
	if dw != fT {
		goto bH
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if az < bB {
		goto bI
	}
	aA = bB
bJ:
	if aA != 0 {
		goto bK
	}
	if az == 0 {
		goto a
	}
	goto b
bG:
	f1 = m.G38
	if Q != f1 {
		goto e
	}
	if b == d {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f2 = m.G38
	if dA != f2 {
		goto bL
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aF < bF {
		goto bM
	}
	aG = bF
bN:
	if aG != 0 {
		goto bO
	}
	if aF == 0 {
		goto a
	}
	goto b
bH:
	fX = m.G38
	if dw != fX {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aC < bD {
		goto bP
	}
	aD = bD
bQ:
	if aD != 0 {
		goto bR
	}
	if aC == 0 {
		goto a
	}
	goto b
bK:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bC = fU - fV
	if aA < 2 {
		aB = bC
		goto am
	}
	if bC != 0 {
		aB = bC
		goto am
	}
	fW = m.Env.Memcmp(m, b+16, aw, aA)
	a = m.M
	aB = fW
am:
	if aB != 0 {
		goto bS
	}
	dx = az - bB
bT:
	if dx <= 0 {
		goto a
	}
	goto b
bI:
	aA = az
	goto bJ
bS:
	dx = aB
	goto bT
bR:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	bE = fY - fZ
	if aD < 2 {
		aE = bE
		goto an
	}
	if bE != 0 {
		aE = bE
		goto an
	}
	f0 = m.Env.Memcmp(m, b+16, dy, aD)
	a = m.M
	aE = f0
an:
	if aE != 0 {
		goto bU
	}
	dz = aC - bD
bV:
	if dz <= 0 {
		goto a
	}
	goto b
bP:
	aD = aC
	goto bQ
bU:
	dz = aE
	goto bV
bL:
	f6 = m.G37
	if dA != f6 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aI < bH {
		goto bW
	}
	aJ = bH
bX:
	if aJ != 0 {
		goto bY
	}
	if aI == 0 {
		goto a
	}
	goto b
bO:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	bG = f3 - f4
	if aG < 2 {
		aH = bG
		goto ao
	}
	if bG != 0 {
		aH = bG
		goto ao
	}
	f5 = m.Env.Memcmp(m, dB, dC, aG)
	a = m.M
	aH = f5
ao:
	if aH != 0 {
		goto bZ
	}
	dD = aF - bF
b0:
	if dD <= 0 {
		goto a
	}
	goto b
bM:
	aG = aF
	goto bN
bZ:
	dD = aH
	goto b0
bY:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bI = f7 - f8
	if aJ < 2 {
		aK = bI
		goto ap
	}
	if bI != 0 {
		aK = bI
		goto ap
	}
	f9 = m.Env.Memcmp(m, dE, aw, aJ)
	a = m.M
	aK = f9
ap:
	if aK != 0 {
		goto b1
	}
	dF = aI - bH
b2:
	if dF <= 0 {
		goto a
	}
	goto b
bW:
	aJ = aI
	goto bX
b1:
	dF = aK
	goto b2
br:
	ge = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aL = ge
	goto bs
bo:
	dK = 0 - T
	goto bp
a5:
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dN
	if dN != 0 {
		z = i
		U = n
		V = b
		goto m
	}
	dO = i
	dP = n
	dQ = b
	goto ah
ag:
	gi = m.Env.PyList_Append(m, e, t)
	a = m.M
	if gi != -1 {
		goto be
	}
	bK = i
	bL = b
	W = t
	bM = n
	bN = g
	bO = e
	bP = 370
	bQ = f
	goto y
}
func Fn9748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dq = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dq
	fj = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[31])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 87294
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 30144
	dt = m.G10
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, Y+122397, b)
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
	Fn9575(m, do+87246, 241, do+1036)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 87294
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 30144
	fg = m.G10
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, ao+122397, b+32)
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
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[32])))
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
	Fn9575(m, dd+87246, e, dd+1036)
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
	dx = Fn9685(m, l3, aM, b+64, aw, b+56, l2, X, dw+87294, aw)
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
	ds = Fn9685(m, l3, aM, b+64, at, b+56, l2, X, dr+87294, at)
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
	bf = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[33])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[34])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[34])))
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
	Fn9609(m, dI, L, aX)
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
	Fn9609(m, dT, N, ba)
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
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[35])))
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
	d4 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[36])))
	aD = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[37])))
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
	bw = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[38])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[34])))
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
	bv = Fn9578(m, aD)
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg
	Z = Fn9579(m, P, bE, bF)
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
	bP = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[40])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[41])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[40])))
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
	b6 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[42])))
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
	b0 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[41])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[43])))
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
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[44])))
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
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[45])))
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
	co = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[46])))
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
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[47])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[46])))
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
	e1 = Fn9610(m, cB, e0)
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
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[48])))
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
func Fn9814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, dC, b, dD, aB, aC, a3, dE, dF, w, ad, dG, dH, dI, ae, a4 int32
	var d, a5, dJ, aD, dK, K, a6, af, dL, dM, dN, a7, a8, a9, dO, dP int32
	var dQ, ba, k, dR, bb, dS, bc, dT, dU, l, bd, be, dV, dW, aE, aF int32
	var bf, bg, bh, bi, L, y, bj, bk, c, bl, bm, bn, bo, bp, bq, dX int32
	var dY, h, br, bs, bt, dZ, d0, d1, d2, bu, bv, bw, bx, by, bz, aG int32
	var d3, d4, i, bA, bB, d5, d6, d7, d8, bC, bD, bE, bF, bG, z, d9 int32
	var ea, r, eb, bH, bI, aH, bJ, bK, ec, ed, ee, ef, aI, N, aJ, bL int32
	var bM, eg, bN, bO, bP, aK, O, aL, bQ, bR, bS, bT, eh, bU, bV, ei int32
	var aM, P, aN, bW, bX, f, bY, ag, bZ, b0, aO, ej, ek, s, b1, b2 int32
	var el, aP, em, b3, en, eo, ep, eq, A, b4, b5, b6, er, es, ah, b7 int32
	var b8, b9, ca, aQ, cb, cc, et, cd, eu, ce, ev, ew, B, cf, cg, ex int32
	var ch, ey, ci, ez, cj, eA, eB, x, ck, eC, ai, eD, eE, eF, cl, C int32
	var cm, cn, eG, eH, Q, co, cp, cq, eI, eJ, aj, cr, cs, ct, cu, cv int32
	var cw, eK, cx, eL, cy, eM, eN, g, eO, eP, eQ, eR, cz, cA, cB, cC int32
	var cD, eS, aR, eT, R, cE, cF, eU, eV, eW, cG, n, eX, cH, eY, cI int32
	var eZ, e0, j, cJ, cK, cL, cM, cN, cO, e1, cP, e2, cQ, e3, e4, D int32
	var cR, e5, e6, aS, aT, cS, cT, cU, cV, cW, E, S, cX, e, cY, cZ int32
	var c0, c1, c2, c3, c4, aU, e7, c5, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, ak, c6, o, c7, fj, fk, fl, c8, c9, T, da, db, dc int32
	var fm, fn, al, dd, de, df, dg, dh, di, U, dj, dk, aV, aW, aX, aY int32
	var am, an, V, ao, ap, dl, dm, F, G, H, I, J, dn, do, W, X int32
	var Y, Z, aq, ar, as, at, dp, dq, aa, ab, au, dr, av, aw, ds, dt int32
	var ax, p, q, du, dv, aZ, fo, ay, a0, az, a1, dw, t, u, dx, dy int32
	var v, aA, dz, dA, dB, ac int32
	var fp int64
	_, _ = dI, dN
	a2 = 0
	dC = m.G0
	b = dC - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	dD = m.G1
	fp = *(*int64)(unsafe.Add(a, uint32(dD)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fp
	if l3 == a2 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto c
	}
	if aB == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 47627
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 122975
	dL = m.G10
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, af+122397, b)
	a = m.M
c:
	dB = m.G1
	Fn9775(m, dB+47608, 9, dB+1587)
	a = m.M
	ac = 0
g:
	m.G0 = b + 96
	return ac
e:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aA == 0 {
		ac = v
		goto g
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dz {
		ac = v
		goto g
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dA
	if dA != 0 {
		ac = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	ac = v
	goto g
f:
	if t == 0 {
		v = u
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dx {
		v = u
		goto e
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dy
	if dy != 0 {
		v = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	v = u
	goto e
A:
	if 1073741823 < a0 {
		t = ay
		u = az
		goto f
	}
	dw = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dw
	if dw != 0 {
		t = ay
		u = az
		goto f
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	t = ay
	u = az
	goto f
B:
	fo = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ay = dv
	a0 = fo
	az = 0
	a1 = aZ
	goto A
b:
	du = m.G1
	Fn9775(m, du+47608, q, du+1587)
	a = m.M
	dv = p
	aZ = c
	goto B
h:
	p = 0
	q = ax
	goto b
C:
	ds = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ds {
		ax = aw
		goto h
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dt
	if dt != 0 {
		ax = aw
		goto h
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	ax = aw
	goto h
i:
	dr = m.G1
	Fn9775(m, dr+47608, au, dr+1587)
	a = m.M
	if ab != 0 {
		dv = aa
		aZ = ab
		goto B
	}
	t = aa
	u = 0
	goto f
D:
	dp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dp {
		aa = aq
		ab = ar
		au = at
		goto i
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dq
	if dq != 0 {
		aa = aq
		ab = ar
		au = at
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aa = aq
	ab = ar
	au = at
	goto i
j:
	if Y == 0 {
		aa = W
		ab = X
		au = Z
		goto i
	}
	aq = W
	ar = X
	as = Y
	at = Z
	goto D
k:
	dn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dn {
		W = F
		X = H
		Y = I
		Z = J
		goto j
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = do
	if do != 0 {
		W = F
		X = H
		Y = I
		Z = J
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	W = F
	X = H
	Y = I
	Z = J
	goto j
p:
	dl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dl {
		goto E
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dm
	if dm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	if an == 0 {
		W = am
		X = c
		Y = ao
		Z = ap
		goto j
	}
	F = am
	G = an
	H = c
	I = ao
	J = ap
	goto k
q:
	am = 0
	an = aV
	V = aW
	ao = aX
	ap = aY
	goto p
F:
	F = 0
	G = c
	H = c
	I = x
	J = ck
	goto k
r:
	p = 0
	q = 22
	goto b
l:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if dj <= 1073741823 {
		goto as
	}
	t = U
	u = c
	goto f
at:
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		goto G
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cO
	if cO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	e1 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[53])))
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if cQ == 0 {
		goto au
	}
	e3 = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, d, cP)
	a = m.M
	D = e3
av:
	if D != 0 {
		goto aw
	}
	cR = 0
	aV = cR
	aW = j
	aX = cR
	aY = 22
	goto q
H:
	cM = 0
	F = cM
	G = cJ
	H = cK
	I = cM
	J = cL
	goto k
d:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
ax:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b0 + 1
ay:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	s = m.Env.PyObject_VectorcallMethod(m, ek, b+80, int32(-2147483647), aO)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto I
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if s != 0 {
		goto az
	}
	aq = aO
	ar = c
	as = c
	at = 16
	goto D
J:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if bE != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = m.G20
	ea = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[55])))
	if z != d9 {
		goto aA
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eb == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bH + 1
aB:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = r
	bJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bJ {
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = bK
	if bK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto d
L:
	av = bD
	aw = 12
	goto C
M:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	if bw == 0 {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
aC:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	i = m.Env.PyObject_VectorcallMethod(m, d4, b+80, int32(-2147483647), aG)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if i == 0 {
		p = aG
		q = bt
		goto b
	}
	d5 = m.G31
	if i == d5 {
		goto P
	}
	d6 = m.G30
	if i == d6 {
		goto P
	}
	d7 = m.G5
	if i != d7 {
		goto aD
	}
P:
	d8 = m.G31
	bE = base.B2i32(i == d8)
	goto J
s:
	bv = m.G1
	Fn9775(m, bv+47608, 10, bv+1587)
	a = m.M
	v = 0
	goto e
t:
	dR = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[52])))
	dS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bc == 0 {
		goto aE
	}
	dT = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, k, bb)
	a = m.M
	l = dT
aF:
	if l != 0 {
		goto aG
	}
	cJ = k
	cK = 0
	cL = 10
	goto H
aH:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto aI
	}
	dO = m.G11
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, a9, dP)
	a = m.M
	if dQ == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	ba = Fn9781(m, aD)
	a = m.M
	if ba == 0 {
		goto s
	}
	k = ba
	goto t
aJ:
	if w == 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
u:
	a5 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[50])))
	aD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[51])))
	dK = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, aD, dK)
	a = m.M
	if K == 0 {
		goto aH
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		k = K
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a6 + 1
	k = K
	goto t
y:
	if l2 != 1 {
		goto ar
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	d = ae
	goto u
z:
	dE = m.G1
	dF = Fn9815(m, l3, l1+l2<<2, b+80, b+64, l2, aB, dE+47627)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dF < 0 {
		goto aJ
	}
	if l2 != 0 {
		d = w
		goto u
	}
	if w != 0 {
		d = w
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 47627
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 122975
	dG = m.G10
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, ad+122397, b+32)
	a = m.M
	goto c
aq:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a3 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	goto z
aE:
	dU = m.Env.PyObject_GetAttr(m, k, bb)
	a = m.M
	l = dU
	goto aF
aG:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto Q
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	dV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dW = m.G43
	if dV == dW {
		goto aM
	}
	L = l
	y = 0
	bj = b + 84
	bk = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	c = Fn9774(m, L, bj, bk)
	a = m.M
	if y == 0 {
		goto v
	}
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bl {
		goto v
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bm
	if bm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto R
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	if c == 0 {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
aO:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	h = m.Env.PyObject_VectorcallMethod(m, dY, b+80, int32(-2147483647), bq)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto S
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	bt = 12
	if h == 0 {
		ax = bt
		goto h
	}
	dZ = m.G31
	if h == dZ {
		goto T
	}
	d0 = m.G30
	if h == d0 {
		goto T
	}
	d1 = m.G5
	if h != d1 {
		goto aP
	}
T:
	d2 = m.G31
	bw = base.B2i32(h == d2)
	goto M
aM:
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bf {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bf + 1
aQ:
	bg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bg {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bg + 1
aR:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto U
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	L = aE
	y = aF
	bj = b + 80
	bk = 2
	goto aN
aP:
	bu = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bu {
		bw = bu
		goto M
	}
	bD = h
	goto L
aD:
	bC = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bC {
		bE = bC
		goto J
	}
	bD = i
	goto L
n:
	p = ag
	q = 14
	goto b
a:
	bY = 0
	if bY <= f {
		goto d
	}
	ag = bY
	goto n
m:
	aM = 0
	P = m.Env.PyLong_FromSsize_t(m, aM)
	a = m.M
	if P == aM {
		ag = aM
		goto n
	}
	aN = m.Env.PyObject_SetItem(m, c, P, r)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		f = aN
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	if bX != 0 {
		f = aN
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	f = aN
	goto a
aA:
	ec = m.G9
	if z != ec {
		goto aS
	}
	ed = m.G9
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+56))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	aI = 0
	N = m.Env.PyLong_FromSsize_t(m, aI)
	a = m.M
	if N == aI {
		ag = aI
		goto n
	}
	aJ = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, c, N, r)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bL {
		f = aJ
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bM
	if bM != 0 {
		f = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	f = aJ
	goto a
aS:
	eg = *(*int32)(unsafe.Add(a, uint32(z)+84))
	bN = eg & 96
	if bN == 32 {
		goto w
	}
	bO = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if bO == 0 {
		goto w
	}
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if bP == 0 {
		goto w
	}
	aK = 0
	O = m.Env.PyLong_FromSsize_t(m, aK)
	a = m.M
	if O == aK {
		ag = aK
		goto n
	}
	aL = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, c, O, r)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		f = aL
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		f = aL
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	f = aL
	goto a
w:
	bS = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if bS == 0 {
		goto aT
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if bT != 0 {
		eh = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, c, 0, r)
		a = m.M
		f = eh
		goto a
	}
aT:
	if bN != 32 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if bU == 0 {
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if bV == 0 {
		goto m
	}
	ei = Fn9816(m, c, bV, 0, r)
	a = m.M
	f = ei
	goto a
az:
	el = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[57])))
	em = m.G5
	if aP == em {
		goto aU
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	en = *(*int32)(unsafe.Add(a, uint32(b3)+84))
	eo = m.G17
	if b3 == eo {
		goto V
	}
	if en&268435456 == 0 {
		goto V
	}
aU:
	ep = m.Env.PyNumber_Remainder(m, aP, s)
	a = m.M
	A = ep
aV:
	if A != 0 {
		goto aW
	}
	aV = 0
	aW = s
	aX = c
	aY = 16
	goto q
V:
	eq = m.Env.PyUnicode_Format(m, aP, s)
	a = m.M
	A = eq
	goto aV
aW:
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	b6 = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = er
	es = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, es, b+80, int32(-2147483645), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b9 {
		goto Y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ca
	if ca != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	aQ = 0
	if ah == 0 {
		p = aQ
		q = 16
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cb {
		goto Z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cc
	if cc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Z:
	et = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[60])))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if ce == 0 {
		goto aX
	}
	ev = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, d, cd)
	a = m.M
	B = ev
aY:
	if B != 0 {
		goto aZ
	}
	p = aQ
	q = 18
	goto b
aX:
	ew = m.Env.PyObject_GetAttr(m, d, cd)
	a = m.M
	B = ew
	goto aY
aZ:
	cf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cf {
		goto aa
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cg
	if cg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	ex = m.G5
	if B == ex {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
a0:
	ey = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[60])))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if cj == 0 {
		goto a1
	}
	eA = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, d, ci)
	a = m.M
	x = eA
a2:
	ck = 19
	if x != 0 {
		goto a3
	}
	F = 0
	G = c
	H = c
	I = 0
	J = ck
	goto k
o:
	eK = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[53])))
	eL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cy == 0 {
		goto a4
	}
	eM = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, d, cx)
	a = m.M
	g = eM
a5:
	if g != 0 {
		goto a6
	}
	p = aQ
	q = 21
	goto b
a1:
	eB = m.Env.PyObject_GetAttr(m, d, ci)
	a = m.M
	x = eB
	goto a2
a3:
	eC = m.G1
	ai = m.Env.PyObject_Repr(m, x)
	a = m.M
	if ai == 0 {
		goto F
	}
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[61])))
	eE = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eF = m.G17
	if eE == eF {
		C = ai
		goto a7
	}
	cl = Fn9817(m, ai, eD)
	a = m.M
	if cl == 0 {
		goto F
	}
	C = cl
a7:
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cm {
		goto ab
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cn
	if cn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[62])))
	Q = m.Env.PyUnicode_Concat(m, eH, C)
	a = m.M
	if Q == 0 {
		aV = c
		aW = C
		aX = 0
		aY = 19
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < co {
		goto ac
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cp
	if cp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	cq = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, eJ, b+80, int32(-2147483645), int32(0))
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto ad
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cs
	if cs != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	ct = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ct {
		goto ae
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cu
	if cu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ae:
	if aj == 0 {
		p = 0
		q = 19
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cv {
		goto o
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw
	if cw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto o
a4:
	eN = m.Env.PyObject_GetAttr(m, d, cx)
	a = m.M
	g = eN
	goto a5
a6:
	eO = m.G31
	if g == eO {
		goto af
	}
	eP = m.G30
	if g == eP {
		goto af
	}
	eQ = m.G5
	if g != eQ {
		goto a8
	}
af:
	eR = m.G31
	cA = base.B2i32(g == eR)
a9:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto ag
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	if cA != 0 {
		goto ba
	}
	U = 0
	goto l
a8:
	cz = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= cz {
		cA = cz
		goto a9
	}
	av = g
	aw = 21
	goto C
ba:
	cD = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[50])))
	aR = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[64])))
	eT = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eS, aR, eT)
	a = m.M
	if R == 0 {
		goto bb
	}
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cE {
		n = R
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cE + 1
	n = R
ah:
	eX = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[65])))
	eY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if cI == 0 {
		goto bc
	}
	eZ = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, n, cH)
	a = m.M
	j = eZ
bd:
	if j != 0 {
		goto at
	}
	cJ = n
	cK = c
	cL = 22
	goto H
bb:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto be
	}
	eU = m.G11
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cF, eV)
	a = m.M
	if eW == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cG = Fn9781(m, aR)
	a = m.M
	if cG == 0 {
		goto r
	}
	n = cG
	goto ah
bc:
	e0 = m.Env.PyObject_GetAttr(m, n, cH)
	a = m.M
	j = e0
	goto bd
au:
	e4 = m.Env.PyObject_GetAttr(m, d, cP)
	a = m.M
	D = e4
	goto av
aw:
	e5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e6 = m.G43
	if e5 == e6 {
		goto bf
	}
	cW = b + 84
	E = 0
	S = j
	cX = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	e = Fn9774(m, S, cW, cX)
	a = m.M
	if E == 0 {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	c0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c0 {
		goto ai
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c1
	if c1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	c2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c2 {
		goto aj
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c3
	if c3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aj:
	if e == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c4 + 1
bh:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e7 = m.G17
	if aU != e7 {
		goto bi
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c5 {
		o = e
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c5 + 1
	o = e
ak:
	c7 = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	fl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c8 = 7
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	T = Fn9818(m, b+80, 3, fl+c8, c9<<25>>31+int32(uint32(c9)>>2)&c8)
	a = m.M
	if T != 0 {
		goto bj
	}
	am = e
	an = o
	V = c
	ao = 0
	ap = 23
	goto p
bf:
	aS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cS {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cS + 1
bk:
	cT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cT {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cT + 1
bl:
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cU {
		goto al
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	if cV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
al:
	cW = b + 80
	E = aT
	S = aS
	cX = 2
	goto bg
bi:
	e8 = m.G36
	if aU != e8 {
		goto bm
	}
	e9 = m.G36
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+44))
	fb = m.T0[fa].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ak = fb
am:
	if ak != 0 {
		o = ak
		goto ak
	}
	c6 = 0
	am = e
	an = c6
	V = c
	ao = c6
	ap = 23
	goto p
bm:
	fc = m.G35
	if aU == fc {
		fd = m.G35
		fe = *(*int32)(unsafe.Add(a, uint32(fd)+44))
		ff = m.T0[fe].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		ak = ff
		goto am
	}
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[61])))
	fi = m.Env.PyObject_Format(m, e, fh)
	a = m.M
	ak = fi
	goto am
bj:
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < da {
		goto an
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = db
	if db != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	dc = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	al = m.Env.PyObject_VectorcallMethod(m, fn, b+68, int32(-2147483645), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto ao
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	df = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < df {
		goto ap
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dg
	if dg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ap:
	if al == 0 {
		p = e
		q = 23
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dh {
		U = e
		goto l
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = di
	if di != 0 {
		U = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	U = e
	goto l
as:
	dk = dj + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	ay = U
	a0 = dk
	az = c
	a1 = c
	goto A
}
func Fn9846(m *base.Module, l0 int32) int32 {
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
	aG = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[68])))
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
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[68]))) = l0
	V = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[69]))) = V
	ah = 0
	if V != 0 {
		goto P
	}
	b = ah
	c = 1
a:
	fC = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[68])))
	if cW == 0 {
		goto Q
	}
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[69])))
	if b^1|base.B2i32(fE == 0) != 0 {
		ag = cW
		goto R
	}
	aE = m.G1
	Fn9856(m, aE+27749, c, aE+1890)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[68])))
	if cX == 0 {
		goto d
	}
	ag = cX
R:
	fF = m.G1
	*(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[68]))) = 0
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
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[68])))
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
	m.Env.PyErr_SetString(m, c5, c3+119802)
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
	aL = m.Env.PyImport_AddModuleRef(m, aK+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[70]))) = aL
	if aL == 0 {
		b = ah
		c = 1
		goto a
	}
	aM = m.G1
	aN = m.Env.PyImport_AddModuleRef(m, aM+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[71]))) = aN
	if aN == 0 {
		b = ah
		c = 1
		goto a
	}
	aO = 0
	ai = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[68])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[70])))
	c8 = m.Env.PyObject_SetAttrString(m, c6, ai+104043, c7)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ak + 27754
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ak + 60639
	aQ = d + 48
	da = m.Env.PyOS_snprintf(m, aQ, int32(200), ak+90976, d+aP)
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
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[72]))) = aT
	if aT == 0 {
		b = aS
		c = 1
		goto a
	}
	aU = 0
	aV = m.G1
	aW = m.Env.PyBytes_FromStringAndSize(m, aV+122975, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[73]))) = aW
	if aW == 0 {
		b = aU
		c = 1
		goto a
	}
	aX = 0
	aY = m.G1
	aZ = m.Env.PyUnicode_FromStringAndSize(m, aY+122975, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[74]))) = aZ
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
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd+475680+an))))
	y = a1
	W = de | 65280
	q = an + 1
X:
	if W&1 == 0 {
		goto Y
	}
	df = m.G1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df+475680+q))))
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
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk+475360+aa))))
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
	a4 = dh + 475680 + q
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
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di+475680+q+2))))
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
	m.Env.PyErr_SetString(m, fB, fz+89267)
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
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[75]))) = bc
	if bc == 0 {
		goto e
	}
	dp = m.G1
	bd = m.Env.PyBytes_FromStringAndSize(m, r+246, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[76]))) = bd
	if bd == 0 {
		goto e
	}
	dq = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, r+278, int32(70))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[77]))) = be
	if be == 0 {
		goto e
	}
	dr = m.G1
	bf = m.Env.PyBytes_FromStringAndSize(m, r+348, int32(39))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[78]))) = bf
	if bf == 0 {
		goto e
	}
	ds = m.G1
	bg = m.Env.PyBytes_FromStringAndSize(m, r+387, int32(40))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[79]))) = bg
	if bg == 0 {
		goto e
	}
	dt = m.G1
	bh = m.Env.PyBytes_FromStringAndSize(m, r+427, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[80]))) = bh
	if bh == 0 {
		goto e
	}
	du = m.G1
	bi = m.Env.PyBytes_FromStringAndSize(m, r+460, int32(77))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[81]))) = bi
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
	dw = *(*int32)(unsafe.Add(a, uint32(dv+960596+av)))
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
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[82]))) = bm
	if bm == K {
		b = K
		c = ad
		goto a
	}
	dz = m.G1
	bn = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[83]))) = bn
	if bn == 0 {
		b = K
		c = ad
		goto a
	}
	dA = m.G1
	bo = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[84]))) = bo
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
	L = m.Env.PyUnicode_FromStringAndSize(m, dB+112165, int32(9))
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
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[85]))) = bs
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
	by = Fn9847(m, 0, bx+813744, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[86]))) = by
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
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[86])))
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
	*(*int32)(unsafe.Add(a, uint32(dn+960596+aa+124))) = ac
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
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[85]))) = bv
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[87])))
	if dL == 0 {
		goto an
	}
	aw = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[68])))
	dN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[88])))
	dO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[89])))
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
	dR = m.Env.PyDict_GetItemString(m, ax, dQ+27754)
	a = m.M
	if dR != 0 {
		goto ao
	}
	bC = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[68])))
	dT = m.Env.PyDict_SetItemString(m, ax, bC+27754, dS)
	a = m.M
	if dT < 0 {
		goto b
	}
ao:
	dU = Fn9848(m)
	a = m.M
	if dU < 0 {
		goto b
	}
	dV = Fn9849(m)
	a = m.M
	if dV < 0 {
		goto b
	}
	dW = Fn9850(m)
	a = m.M
	if dW < 0 {
		goto b
	}
	dX = Fn9851(m)
	a = m.M
	if dX < 0 {
		goto b
	}
	ay = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[69])))
	dZ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[90])))
	d0 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[91])))
	d1 = m.Env.PyDict_SetItem(m, dY, dZ, d0)
	a = m.M
	if d1 < 0 {
		goto b
	}
	e = 1
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[92])))
	z = Fn9852(m, d3)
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
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[69])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[93])))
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
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[94])))
	A = Fn9852(m, d8)
	a = m.M
	if A == 0 {
		b = e
		c = 4
		goto a
	}
	bH = 0
	bI = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[69])))
	ea = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[94])))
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
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[95])))
	B = Fn9852(m, ed)
	a = m.M
	if B == 0 {
		b = e
		c = 5
		goto a
	}
	bL = 0
	bM = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[69])))
	ef = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[95])))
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
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[96])))
	C = Fn9852(m, ei)
	a = m.M
	if C == 0 {
		b = e
		c = 6
		goto a
	}
	bP = 0
	bQ = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[69])))
	ek = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[96])))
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
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[97])))
	D = Fn9852(m, en)
	a = m.M
	if D == 0 {
		b = e
		c = 7
		goto a
	}
	bT = 0
	bU = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[69])))
	ep = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[97])))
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
	er = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[98])))
	es = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[99])))
	et = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[69])))
	eu = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[100])))
	s = Fn9853(m, P+813664, er, es, et, eu)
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
	ew = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[69])))
	ex = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[98])))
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
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[101])))
	E = Fn9854(m, eA, d+52, -2147483648)
	a = m.M
	if E == 0 {
		b = e
		c = 17
		goto a
	}
	b1 = 0
	b2 = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[69])))
	eC = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[102])))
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
	eE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[103])))
	eF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[99])))
	eG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[69])))
	eH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[104])))
	t = Fn9853(m, Q+813680, eE, eF, eG, eH)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[69])))
	eK = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[103])))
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
	eM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[105])))
	eN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[99])))
	eO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[69])))
	eP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[106])))
	u = Fn9853(m, R+813696, eM, eN, eO, eP)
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
	eR = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[69])))
	eS = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[105])))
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
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[97])))
	l = Fn9855(m, eV)
	a = m.M
	if l == 0 {
		b = e
		c = 37
		goto a
	}
	eW = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[107])))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[93])))
	n = Fn9855(m, e1)
	a = m.M
	if n == 0 {
		ae = 37
		af = 0
		U = j
		goto r
	}
	e2 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[108])))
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
	ck = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[109])))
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
	fa = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[69])))
	fb = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[110])))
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
	fd = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[69])))
	fe = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[111])))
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
	fg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[112])))
	fh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[99])))
	fi = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[69])))
	fj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[113])))
	w = Fn9853(m, S+813712, fg, fh, fi, fj)
	a = m.M
	if w == 0 {
		b = e
		c = 41
		goto a
	}
	fk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	cy = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[69])))
	fm = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[112])))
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
	fo = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[114])))
	fp = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[99])))
	fq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[69])))
	fr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[115])))
	x = Fn9853(m, T+813728, fo, fp, fq, fr)
	a = m.M
	if x == 0 {
		b = e
		c = 57
		goto a
	}
	fs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	cB = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[69])))
	fu = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[114])))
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
	fw = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[69])))
	fx = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[116])))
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
	m.Env.PyErr_SetString(m, fJ, fH+27749)
	a = m.M
	goto d
S:
	c0 = 0
	goto T
}
func Fn10755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eP = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[118])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 48582
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 122975
	dP = m.G10
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, Z+122397, b)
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
	Fn10638(m, a9+48452, 170, a9+1126)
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
	Fn10638(m, dp+48452, L, dp+1126)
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
	bc = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[119])))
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
	C = Fn10641(m, O, bl, bm)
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
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d3
	d4 = m.G6
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	D = Fn10641(m, d5, b+68, -2147483647)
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
	bb = Fn10640(m, aC)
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
	dN = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[121])))
	aC = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[122])))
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
	dA = Fn10726(m, l3, l1+l2<<2, b+64, b+88, l2, au, dz+48582)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 48582
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 122975
	dG = m.G10
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, V+122397, b+32)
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
	d6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[121])))
	aF = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[123])))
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
	r = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[124])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[125])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[126])))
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
	c = Fn10641(m, R, ca, cb)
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
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[127])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[128])))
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
	Fn10670(m, D, aE, aE)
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
	aG = Fn10640(m, aF)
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
	eI = m.Env.Py_EnterRecursiveCall(m, eH+19140)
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
	m.Env.PyErr_SetString(m, eM, eK+55227)
	a = m.M
ac:
	K = 0
	goto W
aV:
	cB = m.G1
	Fn10638(m, cB+48452, 205, cB+1126)
	a = m.M
	Fn10734(m, S, b+100, b+108, b+104)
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
	Fn10665(m, eG, G, H, I)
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
	ew = m.Env.Py_EnterRecursiveCall(m, ev+19140)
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
	m.Env.PyErr_SetString(m, eA, ey+55227)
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
func Fn11056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fg = *(*int64)(unsafe.Add(a, uint32(dM)+uint32(_consts[129])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 64546
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 122975
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, af+122397, b)
	a = m.M
b:
	dK = m.G1
	Fn10781(m, dK+64497, 1039, dK+884)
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
	Fn10781(m, dC+64497, J, dC+884)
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
	ba = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[130])))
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
	dO = Fn10947(m, l3, l1+l2<<2, b+64, b+60, l2, az, dN+64546)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 64546
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 122975
	dP = m.G10
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, ad+122397, b+32)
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
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[131])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[133])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[134])))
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
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eh
	N = Fn10786(m, L, bE, bF)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[136])))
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
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[137])))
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
	c6 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[130])))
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
	c9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[138])))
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
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[139])))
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
	bu = Fn10802(m, aF)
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
	ew = m.G74
	B = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = m.G75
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
	Fn10781(m, ch+64497, 1044, ch+884)
	a = m.M
	Fn10782(m, y, b+108, b+104, b+100)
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
	eK = Fn10800(m, C, v)
	a = m.M
	aY = eK
Y:
	if aY == 0 {
		w = aq
		goto j
	}
C:
	cv = m.G1
	Fn10781(m, cv+64497, 1044, cv+884)
	a = m.M
	Fn10782(m, y, b+100, b+104, b+108)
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
	eS = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[141])))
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
	Fn10976(m, at, b+84, b+80, b+76)
	a = m.M
	Fn10782(m, at, b+96, b+92, b+88)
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
	Fn10783(m, at, eY, eZ, e0)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10827(m, at, e1, e2, e3)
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
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[142])))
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
func Fn11268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fe = *(*int64)(unsafe.Add(a, uint32(dP)+uint32(_consts[143])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 48259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 122975
	dX = m.G10
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, X+122397, b)
	a = m.M
d:
	dN = m.G1
	Fn11106(m, dN+48230, 648, dN+2201)
	a = m.M
	U = 0
l:
	m.G0 = b + 112
	return U
R:
	d1 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[144])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[145])))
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
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[146])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[147])))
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
	Fn11106(m, dH+48230, t, dH+2201)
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
	dR = Fn11177(m, l3, l1+l2<<2, b+64, b+60, l2, at, dQ+48259)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 48259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 122975
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, V+122397, b+32)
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
	em = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[148])))
	aC = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[149])))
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
	Fn11106(m, ci+48230, u, ci+2201)
	a = m.M
	Fn11107(m, h, b+104, b+100, b+108)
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
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[147])))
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
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[150])))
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
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[151])))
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
	bU = Fn11122(m, aC)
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
	eI = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[148])))
	aP = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[152])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[153])))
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
	cB = Fn11122(m, aP)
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
	Fn11106(m, c2+48230, u, c2+2201)
	a = m.M
	Fn11107(m, h, b+104, b+100, b+108)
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
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[151])))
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
	Fn11259(m, am, b+84, b+80, b+76)
	a = m.M
	Fn11107(m, am, b+96, b+92, b+88)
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
	Fn11108(m, am, e8, e9, fa)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11175(m, am, fb, fc, fd)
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
func Fn12195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dE, b, aV, dF, ab, aW, ax, aX, ay, aY, dG, dH, az, aZ, aA, a0 int32
	var ac, dI, dJ, dK, dL, dM, a1, aB, aC, a2, dN, a3, a4, aD, u, v int32
	var dO, dP, dQ, dR, a5, dS, a6, J, d, dT, a7, dU, dV, p, a8, dW int32
	var aE, dX, K, a9, ba, dY, dZ, d0, bb, j, d1, bc, d2, bd, d3, d4 int32
	var w, be, bf, bg, bh, bi, bj, bk, d5, bl, bm, d6, d7, q, bn, d8 int32
	var aF, d9, L, bo, bp, ea, eb, ec, bq, k, ed, br, ee, bs, ef, eg int32
	var x, bt, bu, bv, bw, bx, by, aG, eh, ei, bz, ej, ek, N, ad, bA int32
	var bB, aH, bC, el, bD, em, bE, en, eo, l, ep, bF, eq, bG, er, es int32
	var g, bH, aI, bI, bJ, aJ, et, bK, bL, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, ae, eF, aK, af, bM, i, bN, eG, eH, eI, bO, bP int32
	var O, bQ, bR, bS, eJ, eK, P, bT, bU, bV, ag, bW, bX, aL, bY, eL int32
	var bZ, b0, eM, eN, b1, b2, eO, b3, eP, b4, eQ, eR, y, b5, b6, eS int32
	var eT, b7, eU, b8, eV, eW, h, b9, ca, aM, eX, eY, ah, cb, aN, cc int32
	var cd, ce, cf, cg, eZ, e0, ch, e1, ci, e2, e3, e4, e5, cj, aO, ck int32
	var e6, aP, e7, Q, cl, cm, e8, e9, fa, cn, n, fb, co, fc, cp, fd int32
	var fe, o, ai, aj, cq, cr, cs, ff, fg, aQ, aR, ct, cu, cv, cw, z int32
	var R, cx, cy, cz, c, cA, cB, cC, cD, cE, cF, fh, fi, A, cG, cH int32
	var cI, cJ, cK, cL, ak, fj, cM, fk, cN, fl, fm, B, cO, fn, fo, r int32
	var cP, cQ, cR, cS, fp, cT, fq, cU, fr, fs, cV, cW, cX, cY, ft, cZ int32
	var fu, c0, fv, fw, C, fx, fy, s, c1, c2, c3, c4, fz, c5, fA, c6 int32
	var fB, fC, c7, c8, c9, da, db, t, dc, dd, de, df, dg, aS, aT, aU int32
	var dh, di, dj, dk, dl, al, S, am, an, ao, dm, dn, D, E, F, G int32
	var do, dp, T, U, V, W, X, Y, dq, dr, ap, aq, ar, e, f, ds int32
	var H, I, dt, du, as, dv, dw, at, dx, dy, Z, au, fD, fE, fF, av int32
	var dz, dA, aw, dB, dC, dD, aa int32
	var fG int64
	_, _ = dK, fF
	dE = m.G0
	b = dE - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aV = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dF
	fG = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fG
	if l3 == 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto r
	}
	aW = l1 + l2<<2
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
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 79094
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 30144
	dI = m.G10
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, ac+122397, b)
	a = m.M
e:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aw == 0 {
		goto h
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dB {
		goto h
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dC
	if dC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
h:
	dD = m.G1
	Fn12095(m, dD+79069, 49, dD+798)
	a = m.M
	aa = 0
f:
	m.G0 = b + 96
	return aa
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if av == 0 {
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dz {
		goto e
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dA
	if dA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 79094
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 30144
	fD = m.G10
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, au+122397, b+32)
	a = m.M
	goto d
ag:
	Z = u + 2
	goto c
ah:
	Z = u + 3
	goto c
g:
	dS = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[156])))
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if a7 == 0 {
		goto ai
	}
	dU = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, d, a6)
	a = m.M
	p = dU
aj:
	if p != 0 {
		goto ak
	}
	e = 0
	f = 51
a:
	ds = m.G1
	Fn12095(m, ds+79069, f, ds+798)
	a = m.M
	H = e
	I = 0
t:
	if H == 0 {
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dt {
		goto i
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = du
	if du != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 0 {
		goto j
	}
	dv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dv {
		goto j
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dw
	if dw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		aa = I
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dx {
		aa = I
		goto f
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dy
	if dy != 0 {
		aa = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	aa = I
	goto f
u:
	a1 = (2 - l2) & 3
	if a1 == 0 {
		aD = l2
		goto al
	}
	aB = l2
	aC = b + 64 + l2<<2
	a2 = a1
am:
	dN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dN == 0 {
		Z = aB
		goto c
	}
	a3 = aB + 1
	a4 = a2 + -1
	if a4 != 0 {
		aB = a3
		aC = aC + 4
		a2 = a4
		goto am
	}
	aD = a3
al:
	if uint32(l2+1) < 3 {
		goto g
	}
	u = aD
	v = b + 64 + aD<<2
an:
	dO = *(*int32)(unsafe.Add(a, uint32(v)))
	if dO == 0 {
		Z = u
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if dP != 0 {
		goto ao
	}
	Z = u + 1
	goto c
ad:
	dL = m.G1
	dM = Fn12189(m, l3, aW, b+80, b+64, l2, ab, dL+79094)
	a = m.M
	if dM < 0 {
		goto d
	}
	goto u
r:
	if l2 != 2 {
		goto af
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aZ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aZ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a0 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	goto g
s:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aY {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aY + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	dG = m.G1
	dH = Fn12189(m, l3, aW, b+80, b+64, l2, ab, dG+79094)
	a = m.M
	if dH < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	goto s
ao:
	dQ = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if dQ == 0 {
		goto ag
	}
	dR = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if dR == 0 {
		goto ah
	}
	a5 = u + 4
	if a5 != 2 {
		u = a5
		v = v + 16
		goto an
	}
	goto g
ai:
	dV = m.Env.PyObject_GetAttr(m, d, a6)
	a = m.M
	p = dV
	goto aj
ak:
	a8 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[157])))
	aE = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[158])))
	dX = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dW, aE, dX)
	a = m.M
	if K == 0 {
		goto at
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a9 {
		j = K
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a9 + 1
	j = K
v:
	d1 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[159])))
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bd == 0 {
		goto au
	}
	d3 = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, j, bc)
	a = m.M
	w = d3
av:
	if w != 0 {
		goto aw
	}
	aS = p
	aT = j
	aU = 51
w:
	dh = 0
	al = dh
	S = aS
	am = aT
	an = dh
	ao = aU
x:
	dm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dm {
		goto y
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dn
	if dn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	if am == 0 {
		T = al
		U = an
		V = ao
		goto k
	}
	D = al
	E = am
	F = an
	G = ao
l:
	do = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < do {
		T = D
		U = F
		V = G
		goto k
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dp
	if dp != 0 {
		T = D
		U = F
		V = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	T = D
	U = F
	V = G
k:
	if T == 0 {
		e = U
		f = V
		goto a
	}
	W = T
	X = U
	Y = V
z:
	dq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dq {
		e = X
		f = Y
		goto a
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dr
	if dr != 0 {
		e = X
		f = Y
		goto a
	}
	ap = W
	aq = X
	ar = Y
m:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	e = aq
	f = ar
	goto a
A:
	dl = 0
	al = di
	S = dj
	am = dl
	an = dl
	ao = dk
	goto x
B:
	di = 0
	dj = p
	dk = 51
	goto A
at:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto ax
	}
	dY = m.G11
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, ba, dZ)
	a = m.M
	if d0 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	bb = Fn12098(m, aE)
	a = m.M
	if bb == 0 {
		goto B
	}
	j = bb
	goto v
au:
	d4 = m.Env.PyObject_GetAttr(m, j, bc)
	a = m.M
	w = d4
	goto av
C:
	W = q
	X = 0
	Y = 52
	goto z
aw:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto E
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p == w {
		goto ay
	}
	d5 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[156])))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if bm == 0 {
		goto az
	}
	d6 = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, d, bl)
	a = m.M
	q = d6
aA:
	if q != 0 {
		goto aB
	}
	e = 0
	f = 52
	goto a
G:
	e = 0
	f = 66
	goto a
aC:
	df = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = df
	dg = 0
	if df != 0 {
		e = dg
		f = aj
		goto a
	}
	ap = ai
	aq = dg
	ar = aj
	goto m
b:
	dc = m.G5
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < dd {
		H = t
		I = dc
		goto t
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = dd + 1
	H = t
	I = de
	goto t
aD:
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto H
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cs
	if cs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	ff = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fg = m.G43
	if ff == fg {
		goto aE
	}
	z = 0
	R = o
	cx = b + 84
	cy = -2147483648
aF:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	c = Fn12094(m, R, cx, cy)
	a = m.M
	if z == cz {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cB
	if cB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	cC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cC {
		goto I
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cD
	if cD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	if c != 0 {
		goto aG
	}
	e = 0
	f = 66
	goto a
J:
	cq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cq <= 1073741823 {
		goto aC
	}
	e = 0
	f = aj
	goto a
ay:
	eL = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[160])))
	b0 = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if b0 == 0 {
		goto aH
	}
	eM = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, d, bZ, J)
	a = m.M
	b1 = eM
aI:
	b2 = 0
	if b2 <= b1 {
		goto aJ
	}
	e = 0
	f = 58
	goto a
az:
	d7 = m.Env.PyObject_GetAttr(m, d, bl)
	a = m.M
	q = d7
	goto aA
aB:
	bn = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[157])))
	aF = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[158])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aF, d9)
	a = m.M
	if L == 0 {
		goto aK
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		k = L
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bo + 1
	k = L
K:
	ed = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[161])))
	ee = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if bs == 0 {
		goto aL
	}
	ef = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, k, br)
	a = m.M
	x = ef
aM:
	if x != 0 {
		goto aN
	}
	di = q
	dj = k
	dk = 52
	goto A
aK:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aO
	}
	ea = m.G11
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, bp, eb)
	a = m.M
	if ec == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bq = Fn12098(m, aF)
	a = m.M
	if bq == 0 {
		goto C
	}
	k = bq
	goto K
aL:
	eg = m.Env.PyObject_GetAttr(m, k, br)
	a = m.M
	x = eg
	goto aM
aN:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bt {
		goto L
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bu
	if bu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto M
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	if q != x {
		goto aP
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ei
	bz = 53
	ej = m.G6
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	N = Fn12094(m, ek, b+84, -2147483647)
	a = m.M
	if N == aG {
		e = aG
		f = bz
		goto a
	}
	ad = 0
	Fn12126(m, N, ad, ad, ad)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		e = ad
		f = bz
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	aH = 0
	bC = 53
	if bB == aH {
		ap = N
		aq = aH
		ar = bC
		goto m
	}
	e = aH
	f = bC
	goto a
aP:
	el = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[156])))
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bE == 0 {
		goto aQ
	}
	en = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	l = en
aR:
	if l != 0 {
		goto aS
	}
	e = 0
	f = 55
	goto a
aQ:
	eo = m.Env.PyObject_GetAttr(m, d, bD)
	a = m.M
	l = eo
	goto aR
aS:
	ep = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[163])))
	eq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bG == 0 {
		goto aT
	}
	er = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, l, bF)
	a = m.M
	g = er
aU:
	bH = 55
	aI = 0
	if g == aI {
		aS = l
		aT = aI
		aU = bH
		goto w
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	et = m.G17
	if aJ != et {
		goto aV
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if bK <= 1073741823 {
		goto aW
	}
	i = g
o:
	bN = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	eI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bO = 31
	bP = *(*int32)(unsafe.Add(a, uint32(i)+16))
	O = Fn12196(m, b+80, 3, eI+bO, bP<<25>>(uint(bO)%32)+int32(uint32(bP)>>2)&7)
	a = m.M
	if O == 0 {
		aS = i
		aT = aI
		aU = bH
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bQ {
		goto P
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bR
	if bR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	eJ = m.G6
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	P = Fn12094(m, eK, b+76, -2147483647)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	bV = 54
	if P == 0 {
		e = bS
		f = bV
		goto a
	}
	ag = 0
	Fn12126(m, P, ag, ag, ag)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		e = ag
		f = bV
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	aL = 0
	bY = 54
	if bX == aL {
		ap = P
		aq = aL
		ar = bY
		goto m
	}
	e = aL
	f = bY
	goto a
aT:
	es = m.Env.PyObject_GetAttr(m, l, bF)
	a = m.M
	g = es
	goto aU
R:
	if 1073741823 < aK {
		i = af
		goto o
	}
	bM = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bM
	if bM != 0 {
		i = af
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = af
	goto o
aV:
	eu = m.G36
	if aJ != eu {
		goto aX
	}
	ev = m.G36
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+44))
	ex = m.T0[ew].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ae = ex
S:
	if ae != 0 {
		goto aY
	}
	ai = g
	aj = 55
	goto J
aW:
	bL = bK + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	aK = bL
	af = g
	goto R
aX:
	ey = m.G35
	if aJ == ey {
		ez = m.G35
		eA = *(*int32)(unsafe.Add(a, uint32(ez)+44))
		eB = m.T0[eA].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ae = eB
		goto S
	}
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[166])))
	eE = m.Env.PyObject_Format(m, g, eD)
	a = m.M
	ae = eE
	goto S
aY:
	eF = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = eF
	af = ae
	goto R
aH:
	eN = m.Env.PyObject_SetAttr(m, d, bZ, J)
	a = m.M
	b1 = eN
	goto aI
aJ:
	eO = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[167])))
	eP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if b4 == 0 {
		goto aZ
	}
	eQ = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, d, b3)
	a = m.M
	y = eQ
a0:
	if y != 0 {
		goto a1
	}
	e = 0
	f = 60
	goto a
aZ:
	eR = m.Env.PyObject_GetAttr(m, d, b3)
	a = m.M
	y = eR
	goto a0
a1:
	b5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b5 {
		goto T
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b6
	if b6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	eS = m.G5
	if y == eS {
		goto p
	}
	eT = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[167])))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if b8 == 0 {
		goto a2
	}
	eV = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, d, b7)
	a = m.M
	h = eV
a3:
	b9 = 61
	if h == 0 {
		e = b2
		f = b9
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ca {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ca + 1
a4:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	ah = m.Env.PyObject_VectorcallMethod(m, eY, b+80, int32(-2147483647), aM)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cb {
		goto q
	}
	aN = cb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		cd = aN
		goto a5
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cc {
		goto q
	}
	cd = cc
a5:
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if ah == 0 {
		e = aM
		f = b9
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	eZ = m.G5
	if J != eZ {
		goto a6
	}
	e0 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[167])))
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(e1)+76))
	if ci == 0 {
		goto a7
	}
	e2 = m.G5
	e3 = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, d, ch, e2)
	a = m.M
	cj = e3
a8:
	aO = 0
	if aO <= cj {
		t = aO
		goto b
	}
	e = aO
	f = 64
	goto a
a2:
	eW = m.Env.PyObject_GetAttr(m, d, b7)
	a = m.M
	h = eW
	goto a3
a6:
	ck = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[157])))
	aP = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[169])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, e6, aP, e7)
	a = m.M
	if Q == 0 {
		goto a9
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cl {
		n = Q
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl + 1
	n = Q
U:
	fb = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[170])))
	fc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fc)+72))
	if cp == 0 {
		goto ba
	}
	fd = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, n, co)
	a = m.M
	o = fd
bb:
	if o != 0 {
		goto aD
	}
	ai = n
	aj = 66
	goto J
a7:
	e4 = m.G5
	e5 = m.Env.PyObject_SetAttr(m, d, ch, e4)
	a = m.M
	cj = e5
	goto a8
a9:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto bc
	}
	e8 = m.G11
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, cm, e9)
	a = m.M
	if fa == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cn = Fn12098(m, aP)
	a = m.M
	if cn == 0 {
		goto G
	}
	n = cn
	goto U
ba:
	fe = m.Env.PyObject_GetAttr(m, n, co)
	a = m.M
	o = fe
	goto bb
aE:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ct {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ct + 1
bd:
	cu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cu {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cu + 1
be:
	cv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	z = aR
	R = aQ
	cx = b + 80
	cy = 1
	goto aF
aG:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cE + 1
bf:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	A = m.Env.PyObject_VectorcallMethod(m, fi, b+80, int32(-2147483647), cF)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto W
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if A == 0 {
		e = c
		f = 67
		goto a
	}
	cI = 0
	cJ = Fn12197(m, J, A)
	a = m.M
	if !(cI <= cJ) {
		D = cI
		E = A
		F = c
		G = 67
		goto l
	}
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cK {
		goto X
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cL
	if cL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if cJ == 0 {
		goto bg
	}
	if 1073741823 < ak {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
bh:
	fj = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[172])))
	fk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cN == 0 {
		goto bi
	}
	fl = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, d, cM)
	a = m.M
	B = fl
bj:
	if B != 0 {
		goto bk
	}
	cO = 0
	al = cO
	S = c
	am = cO
	an = c
	ao = 68
	goto x
Y:
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	t = c
	goto b
bg:
	if 1073741823 < ak {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
bl:
	ft = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[172])))
	fu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if c0 == 0 {
		goto bm
	}
	fv = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, d, cZ)
	a = m.M
	C = fv
bn:
	if C != 0 {
		goto bo
	}
	W = c
	X = c
	Y = 70
	goto z
bi:
	fm = m.Env.PyObject_GetAttr(m, d, cM)
	a = m.M
	B = fm
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	r = m.Env.PyObject_VectorcallMethod(m, fo, b+80, int32(-2147483646), int32(0))
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto Z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ
	if cQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto aa
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	if r == 0 {
		e = c
		f = 68
		goto a
	}
	fp = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[167])))
	fq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fq)+76))
	if cU == 0 {
		goto bp
	}
	fr = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, d, cT, r)
	a = m.M
	cV = fr
bq:
	cW = 0
	if cW <= cV {
		goto br
	}
	D = cW
	E = r
	F = c
	G = 68
	goto l
bp:
	fs = m.Env.PyObject_SetAttr(m, d, cT, r)
	a = m.M
	cV = fs
	goto bq
br:
	cX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cX {
		t = c
		goto b
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cY
	if cY == 0 {
		db = r
		goto Y
	}
	t = c
	goto b
bm:
	fw = m.Env.PyObject_GetAttr(m, d, cZ)
	a = m.M
	C = fw
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	s = m.Env.PyObject_VectorcallMethod(m, fy, b+80, int32(-2147483645), int32(0))
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto ab
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	c3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c3 {
		goto ac
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c4
	if c4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ac:
	if s == 0 {
		e = c
		f = 70
		goto a
	}
	fz = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[167])))
	fA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fA)+76))
	if c6 == 0 {
		goto bs
	}
	fB = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, d, c5, s)
	a = m.M
	c7 = fB
bt:
	c8 = 0
	if c8 <= c7 {
		goto bu
	}
	D = c8
	E = s
	F = c
	G = 70
	goto l
bs:
	fC = m.Env.PyObject_SetAttr(m, d, c5, s)
	a = m.M
	c7 = fC
	goto bt
bu:
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c9 {
		t = c
		goto b
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = da
	if da != 0 {
		t = c
		goto b
	}
	db = s
	goto Y
}
func Fn12800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dS = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dS
	fz = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[176])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at + 82386
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at + 30144
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, at+122397, b+16)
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
	Fn12714(m, dP+82379, 415, dP+2921)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM + 82386
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM + 30144
	fw = m.G10
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, aM+122397, b+48)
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
	d5 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[177])))
	aX = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[178])))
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
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[179])))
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
	Fn12714(m, dA+82379, dz, dA+2921)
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
	dZ = Fn12760(m, l3, bj, b+72, b+88, l2, as, dY+82386)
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
	dU = Fn12760(m, l3, bj, b+72, b+88, l2, as, dT+82386)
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
	Fn12714(m, do+82379, y, do+2921)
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
	bx = Fn12720(m, aX)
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
	fj = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[177])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[180])))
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
	c3 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[181])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[177])))
	aY = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[178])))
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
	bQ = Fn12720(m, aY)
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
	eq = Fn12801(m, k, l)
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
	ey = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[177])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[178])))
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
	ce = Fn12720(m, a7)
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
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[179])))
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
	Fn12777(m, c, cq, eP+122352, cp)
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
	fa = m.Env.PyErr_Format(m, e9, e7+122758, b)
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
	ax = Fn12776(m, d, h, 1)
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
	c2 = Fn12720(m, a9)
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
	U = Fn12713(m, ae, dc, db)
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
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[182])))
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
func Fn13064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, ev, b, bw, au, bx, a2, by, a3, bz, a4, bA, ew, ex, a5, bB int32
	var a6, bC, a7, bD, av, ey, ez, eA, eB, eC, bE, bF, a8, a9, eD, ba int32
	var bb, Q, R, eE, eF, eG, eH, bG, f, e, bH, d, bI, bJ, bc, bK int32
	var V, bL, eI, bM, bN, bd, s, bO, W, k, bP, bQ, aw, bR, bS, bT int32
	var bU, bV, bW, X, bX, eJ, bY, bZ, ax, be, b0, c, b1, b2, b3, b4 int32
	var Y, b5, b6, b7, b8, b9, ay, ca, eK, cb, cc, bf, t, cd, Z, l int32
	var ce, cf, az, cg, ch, ci, cj, ck, cl, aA, cm, eL, cn, co, bg, aB int32
	var cp, n, cq, cr, cs, ct, aa, v, q, cu, ab, cv, ac, eM, bh, cw int32
	var eN, eO, cx, eP, bi, cy, eQ, eR, cz, r, cA, i, cB, S, g, bj int32
	var cC, cD, cE, T, h, cF, cG, cH, cI, U, o, cJ, cK, ad, cL, cM int32
	var aC, cN, cO, eS, eT, eU, eV, bk, eW, eX, eY, cP, eZ, e0, e1, e2 int32
	var bl, e3, e4, e5, e6, w, cQ, aD, cR, cS, e7, x, cT, ae, aE, cU int32
	var cV, cW, cX, j, cY, e8, e9, fa, fb, bm, fc, fd, fe, ff, p, cZ int32
	var c0, c1, fg, fh, fi, fj, bn, fk, fl, fm, fn, u, c2, c3, c4, c5 int32
	var af, c6, c7, c8, c9, da, db, dc, dd, de, df, aF, bo, bp, bq, br int32
	var bs, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, bt, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, y, z, A int32
	var B, C, D, E, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, ag, ah int32
	var aG, aH, ai, aj, aI, ak, al, am, an, aJ, aK, ao, dR, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, dS, dT, F, G, H, I, J, K, L int32
	var N, O, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, aV, ea, eb, aW, ec, ed, aX, ee, ef, ap, aY, fo, fp, fq int32
	var aZ, eg, eh, a0, ei, ej, a1, ek, el, em, aq int32
	var fr, fs int64
	var ft, en, fu, eo, ar, as, fv, ep, at, fw, eq, P, bu, er, es, et float64
	var eu float64
	_, _ = eA, fq
	bv = 0
	ev = m.G0
	b = ev - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bw = m.G1
	fr = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fs
	if l3 == bv {
		goto H
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto d
	}
	if au == 0 {
		goto H
	}
	bx = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 4638
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 30144
	ey = m.G10
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, av+122397, b)
	a = m.M
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a0 == 0 {
		goto o
	}
	ei = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ei {
		goto o
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ej
	if ej != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a1 == 0 {
		goto p
	}
	ek = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ek {
		goto p
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = el
	if el != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
p:
	em = m.G1
	Fn12988(m, em+4629, 125, em+779)
	a = m.M
	aq = 0
f:
	m.G0 = b + 96
	return aq
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aZ == 0 {
		goto e
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eg {
		goto e
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eh
	if eh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY + 4638
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY + 30144
	fo = m.G10
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_Format(m, fp, aY+122397, b+32)
	a = m.M
	goto d
ag:
	ap = R + 2
	goto c
ah:
	ap = R + 3
	goto c
ai:
	ap = l2 + a9
	goto c
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bH + 1
aj:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bI + 1
ak:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
al:
	bc = 0
	bK = Fn13042(m, e, d)
	a = m.M
	if bc <= bK {
		goto am
	}
	V = 0
	bR = d
	bS = V
	bT = V
	bU = V
	bV = V
	bW = V
an:
	X = 0
	ag = X
	ah = X
	aG = X
	aH = bR
	ai = X
	aj = bS
	aI = 126
	ak = bT
	al = bU
	am = bV
	an = bW
	aJ = e
	aK = f
	ao = X
q:
	Fn12981(m, aJ)
	a = m.M
	Fn12981(m, aK)
	a = m.M
	Fn12981(m, aH)
	a = m.M
	Fn12981(m, aG)
	a = m.M
	dR = m.G1
	Fn12988(m, dR+4629, aI, dR+779)
	a = m.M
	if ag == 0 {
		F = ah
		G = ai
		H = aj
		I = bc
		J = ak
		K = al
		L = am
		N = an
		O = ao
		goto r
	}
	aL = ag
	aM = ah
	aN = ai
	aO = aj
	aP = bc
	aQ = ak
	aR = al
	aS = am
	aT = an
	aU = ao
ao:
	dS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dS {
		F = aM
		G = aN
		H = aO
		I = aP
		J = aQ
		K = aR
		L = aS
		N = aT
		O = aU
		goto r
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dT
	if dT != 0 {
		F = aM
		G = aN
		H = aO
		I = aP
		J = aQ
		K = aR
		L = aS
		N = aT
		O = aU
		goto r
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	F = aM
	G = aN
	H = aO
	I = aP
	J = aQ
	K = aR
	L = aS
	N = aT
	O = aU
r:
	if G == 0 {
		goto s
	}
	dU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dU {
		goto s
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dV
	if dV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if O == 0 {
		goto t
	}
	dW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dW {
		goto t
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dX
	if dX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	if F == 0 {
		goto u
	}
	dY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dY {
		goto u
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dZ
	if dZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	if H == 0 {
		goto v
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d0 {
		goto v
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d1
	if d1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	if J == 0 {
		goto w
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d2 {
		goto w
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d3
	if d3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	if K == 0 {
		goto x
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d4 {
		goto x
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d5
	if d5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	if L == 0 {
		goto y
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d6 {
		goto y
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d7
	if d7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	if N == 0 {
		goto z
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d8 {
		goto z
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d9
	if d9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
z:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aV == 0 {
		goto A
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ea {
		goto A
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eb
	if eb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
A:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aW == 0 {
		goto B
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ec {
		goto B
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ed
	if ed != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
B:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aX == 0 {
		aq = I
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ee {
		aq = I
		goto f
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ef
	if ef != 0 {
		aq = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aq = I
	goto f
K:
	bE = 3
	bF = l2 & bE
	if bF == bE {
		bb = l2
		goto ap
	}
	a8 = b + 80 + l2<<2
	a9 = 0
aq:
	eD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if eD == 0 {
		goto ai
	}
	ba = a9 + 1
	if bF^ba != 3 {
		a8 = a8 + 4
		a9 = ba
		goto aq
	}
	bb = l2 + ba
ap:
	if uint32(l2) < 3 {
		goto g
	}
	Q = b + 80 + bb<<2
	R = bb
ar:
	eE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if eE == 0 {
		ap = R
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if eF != 0 {
		goto as
	}
	ap = R + 1
	goto c
ad:
	eB = m.G1
	eC = Fn13028(m, l3, bx, b+64, b+80, l2, au, eB+4638)
	a = m.M
	if eC < 0 {
		goto d
	}
	goto K
H:
	if l2 != 3 {
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bB + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bC {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bC + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	goto g
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bA {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bA + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	ew = m.G1
	ex = Fn13028(m, l3, bx, b+64, b+80, l2, au, ew+4638)
	a = m.M
	if ex < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto K
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bz {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bz + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	goto I
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < by {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = by + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	goto J
as:
	eG = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if eG == 0 {
		goto ag
	}
	eH = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if eH == 0 {
		goto ah
	}
	bG = R + 4
	if bG != 3 {
		Q = Q + 16
		R = bG
		goto ar
	}
	goto g
az:
	if bQ == 0 {
		goto aA
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bX {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bX + 1
aB:
	eJ = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = f
	be = eJ
aC:
	if 1073741823 < be {
		c = ax
		goto C
	}
	b0 = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b0
	if b0 != 0 {
		c = ax
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = ax
C:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto L
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
	if Y == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b5 + 1
aD:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b6 + 1
aE:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b7 + 1
aF:
	b8 = 0
	b9 = Fn13043(m, e, d)
	a = m.M
	if b8 <= b9 {
		goto aG
	}
	ay = 0
	cg = b8
	ch = ay
	ci = ay
	cj = ay
	ck = ay
	cl = d
aH:
	aA = 0
	ag = c
	ah = aA
	aG = f
	aH = aA
	ai = aA
	aj = cg
	aI = 127
	ak = ch
	al = ci
	am = cj
	an = ck
	aJ = e
	aK = cl
	ao = aA
	goto q
am:
	if bK == 0 {
		goto aI
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bL + 1
aJ:
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = eI
	s = e
aK:
	if 1073741823 < bd {
		goto N
	}
	bO = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		k = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
	if W == 1073741823 {
		k = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W
	if W != 0 {
		k = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = s
h:
	bP = 0
	bQ = Fn13042(m, f, k)
	a = m.M
	if bP <= bQ {
		goto az
	}
	aw = 0
	bR = k
	bS = bP
	bT = aw
	bU = aw
	bV = aw
	bW = aw
	goto an
aI:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		k = d
		goto h
	}
	bN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	bd = bN
	s = d
	goto aK
aA:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(bY <= 1073741823) {
		c = k
		goto C
	}
	bZ = bY + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	ax = k
	be = bZ
	goto aC
aL:
	if cf == 0 {
		goto aM
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cm + 1
aN:
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	bg = eL
	aB = f
aO:
	if 1073741823 < bg {
		n = aB
		goto E
	}
	cp = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cp
	if cp != 0 {
		n = aB
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = aB
E:
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cq {
		goto O
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cr
	if cr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto P
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	if ct != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	if aa == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	v = Fn13031(m, c, n)
	a = m.M
	if v != 0 {
		goto aP
	}
	q = 0
	ag = c
	ah = q
	aG = q
	aH = q
	ai = n
	aj = q
	aI = 128
	ak = q
	al = q
	am = q
	an = q
	aJ = q
	aK = q
	ao = q
	goto q
aG:
	if b9 == 0 {
		goto aQ
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ca + 1
aR:
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = eK
	t = e
aS:
	if 1073741823 < bf {
		goto Q
	}
	cd = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		l = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Z + 1
	if Z == 1073741823 {
		l = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		l = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = t
i:
	ce = 0
	cf = Fn13043(m, f, l)
	a = m.M
	if ce <= cf {
		goto aL
	}
	az = 0
	cg = ce
	ch = az
	ci = az
	cj = az
	ck = az
	cl = l
	goto aH
aQ:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		l = d
		goto i
	}
	cc = cb + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	bf = cc
	t = d
	goto aS
aM:
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(cn <= 1073741823) {
		n = l
		goto E
	}
	co = cn + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = co
	bg = co
	aB = l
	goto aO
aP:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
aT:
	ab = 0
	cv = Fn13044(m, n, c)
	a = m.M
	if ab <= cv {
		goto aU
	}
	bt = 130
R:
	ds = 0
	dt = bt
aV:
	du = ds
	dv = dt
	dw = 0
aW:
	dx = du
	dy = dv
	dz = dw
	dA = 0
aX:
	dB = dx
	dC = dy
	dD = dz
	dE = dA
	dF = ab
	dG = 0
aY:
	y = dB
	z = dC
	A = dD
	B = dE
	C = dF
	D = dG
	E = 0
a:
	dH = 0
	dI = dH
	dJ = y
	dK = z
	dL = A
	dM = B
	dN = C
	dO = D
	dP = E
	dQ = dH
aZ:
	ag = c
	ah = c
	aG = 0
	aH = dI
	ai = n
	aj = dJ
	aI = dK
	ak = dL
	al = dM
	am = dN
	an = dO
	aJ = dP
	aK = dQ
	ao = v
	goto q
aU:
	if cv == 0 {
		goto a0
	}
	ac = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ac != 0 {
		goto a1
	}
	bt = 131
	goto R
S:
	dI = dm
	dJ = i
	dK = dn
	dL = g
	dM = do
	dN = dp
	dO = dq
	dP = dr
	dQ = 0
	goto aZ
T:
	dm = dh
	dn = di
	do = dj
	dp = dk
	dq = dl
	dr = 0
	goto S
U:
	y = i
	z = dg
	A = g
	B = h
	C = o
	D = 0
	E = ad
	goto a
V:
	dm = p
	dn = cZ
	do = h
	dp = o
	dq = j
	dr = ad
	goto S
G:
	*(*int32)(unsafe.Add(a, uint32(aF)+24)) = c
	aL = c
	aM = c
	aN = n
	aO = bo
	aP = aF
	aQ = bp
	aR = bq
	aS = br
	aT = bs
	aU = v
	goto ao
W:
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
	aF = da
	bo = dc
	bp = df
	bq = de
	br = dd
	bs = db
	goto G
a0:
	i = m.Env.PyNumber_TrueDivide(m, v, c)
	a = m.M
	if i != 0 {
		goto a2
	}
	bt = 132
	goto R
a1:
	eM = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[185])))
	cw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cw {
		cx = bh
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cw + 1
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[185])))
	cx = eO
a3:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = cx
	eP = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[185])))
	cy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cy {
		cz = bi
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cy + 1
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[185])))
	cz = eR
a4:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = cz
	r = 0
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if cA < 1073741824 {
		c9 = cA
		da = ac
		db = r
		dc = r
		dd = r
		de = r
		df = r
		goto W
	}
	aF = ac
	bo = r
	bp = r
	bq = r
	br = r
	bs = r
	goto G
a2:
	cB = 133
	S = Fn13031(m, c, d)
	a = m.M
	if S == 0 {
		ds = i
		dt = cB
		goto aV
	}
	g = m.Env.PyNumber_TrueDivide(m, S, v)
	a = m.M
	if g == 0 {
		bj = 0
		y = i
		z = cB
		A = bj
		B = bj
		C = ab
		D = bj
		E = S
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cC {
		goto X
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cD
	if cD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
X:
	cE = 134
	T = Fn13031(m, c, e)
	a = m.M
	if T == 0 {
		du = i
		dv = cE
		dw = g
		goto aW
	}
	h = m.Env.PyNumber_TrueDivide(m, T, v)
	a = m.M
	if h == 0 {
		cF = 0
		dh = T
		di = cE
		dj = cF
		dk = ab
		dl = cF
		goto T
	}
	cG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cG {
		goto Y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cH
	if cH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	cI = 135
	U = Fn13031(m, c, f)
	a = m.M
	if U == 0 {
		dx = i
		dy = cI
		dz = g
		dA = h
		goto aX
	}
	o = m.Env.PyNumber_TrueDivide(m, U, v)
	a = m.M
	if o == 0 {
		y = i
		z = cI
		A = g
		B = h
		C = ab
		D = 0
		E = U
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cJ {
		goto Z
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cK
	if cK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Z:
	ad = 0
	cL = Fn13044(m, d, c)
	a = m.M
	if !(ad <= cL) {
		dg = 136
		goto U
	}
	if cL == 0 {
		goto a5
	}
	cM = Fn13031(m, o, h)
	a = m.M
	if cM != 0 {
		j = cM
		goto b
	}
	dg = 137
	goto U
b:
	cY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e8 = m.G35
	e9 = m.G1
	if cY != e8 {
		goto a6
	}
	fv = *(*float64)(unsafe.Add(a, uint32(j)+8))
	at = fv
j:
	ff = m.Env.PyFloat_FromDouble(m, base.F64_div(at, float64(6)))
	a = m.M
	p = ff
a7:
	cZ = 142
	if p != 0 {
		goto a8
	}
	c0 = cZ
a9:
	y = i
	z = c0
	A = g
	B = h
	C = o
	D = j
	E = ad
	goto a
a5:
	aC = 0
	cN = Fn13044(m, e, c)
	a = m.M
	if aC <= cN {
		goto ba
	}
	ae = 138
k:
	dB = i
	dC = ae
	dD = g
	dE = h
	dF = o
	dG = aC
	goto aY
aa:
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	j = cW
	goto b
bb:
	aE = Fn13031(m, x, o)
	a = m.M
	if aE != 0 {
		goto bc
	}
	dh = x
	di = cT
	dj = h
	dk = o
	dl = aC
	goto T
ba:
	if cN == 0 {
		goto bd
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eS = m.G35
	eT = m.G1
	if cO != eS {
		goto be
	}
	ft = *(*float64)(unsafe.Add(a, uint32(g)+8))
	as = ft
l:
	e7 = m.Env.PyFloat_FromDouble(m, base.F64_add(as, float64(2)))
	a = m.M
	x = e7
bf:
	cT = 139
	if x != 0 {
		goto bb
	}
	ae = cT
	goto k
bd:
	cP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eZ = m.G35
	e0 = m.G1
	if cP != eZ {
		goto bg
	}
	fu = *(*float64)(unsafe.Add(a, uint32(h)+8))
	ar = fu
m:
	e6 = m.Env.PyFloat_FromDouble(m, base.F64_add(ar, float64(4)))
	a = m.M
	w = e6
bh:
	cQ = 141
	if w == 0 {
		ae = cQ
		goto k
	}
	aD = Fn13031(m, w, g)
	a = m.M
	if aD != 0 {
		goto bi
	}
	y = i
	z = cQ
	A = g
	B = h
	C = o
	D = aC
	E = w
	goto a
be:
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[186])))
	eV = m.G36
	if cO != eV {
		goto bj
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bk&1 != 0 {
		as = float64(0)
		goto l
	}
	if 15 < uint32(bk) {
		goto bk
	}
	eW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = base.F64_convert_i32_s(eW * (1 - bk&2))
	goto l
bj:
	eY = m.Env.PyNumber_Add(m, eU, g)
	a = m.M
	x = eY
	goto bf
bk:
	en = m.Env.PyLong_AsDouble(m, g)
	a = m.M
	if base.F64_ne(en, float64(-1)) != 0 {
		as = en
		goto l
	}
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		as = float64(-1)
		goto l
	}
	ae = 139
	goto k
bg:
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[187])))
	e2 = m.G36
	if cP != e2 {
		goto bl
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bl&1 != 0 {
		ar = float64(0)
		goto m
	}
	if 15 < uint32(bl) {
		goto bm
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = base.F64_convert_i32_s(e3 * (1 - bl&2))
	goto m
bl:
	e5 = m.Env.PyNumber_Add(m, e1, h)
	a = m.M
	w = e5
	goto bh
bm:
	eo = m.Env.PyLong_AsDouble(m, h)
	a = m.M
	if base.F64_ne(eo, float64(-1)) != 0 {
		ar = eo
		goto m
	}
	e4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e4 == 0 {
		ar = float64(-1)
		goto m
	}
	ae = 141
	goto k
bi:
	cR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cR {
		j = aD
		goto b
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cS
	if cS != 0 {
		j = aD
		goto b
	}
	cW = aD
	cX = w
	goto aa
bc:
	cU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cU {
		j = aE
		goto b
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cV
	if cV != 0 {
		j = aE
		goto b
	}
	cW = aE
	cX = x
	goto aa
a8:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fg = m.G35
	fh = m.G1
	if c1 != fg {
		goto bn
	}
	fw = *(*float64)(unsafe.Add(a, uint32(p)+8))
	P = fw
n:
	bu = base.F64_copysign(base.F64_sub(P, base.F64_trunc(P)), P)
	er = float64(0)
	if base.F64_lt(bu, er) != 0 {
		goto bo
	}
	es = er
bp:
	et = float64(0)
	if base.F64_ne(bu, et) != 0 {
		goto bq
	}
	eu = et
br:
	fn = m.Env.PyFloat_FromDouble(m, eu)
	a = m.M
	u = fn
bs:
	if u == 0 {
		goto V
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c2 {
		goto ab
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c3
	if c3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c4 {
		goto ac
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c5
	if c5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	af = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if af != 0 {
		goto bt
	}
	y = i
	z = 143
	A = g
	B = h
	C = o
	D = u
	E = ad
	goto a
a6:
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[188])))
	fb = m.G36
	if cY != fb {
		goto bu
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bm&1 != 0 {
		at = float64(0)
		goto j
	}
	if 15 < uint32(bm) {
		goto bv
	}
	fc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	at = base.F64_convert_i32_s(fc * (1 - bm&2))
	goto j
bu:
	fe = m.Env.PyNumber_TrueDivide(m, j, fa)
	a = m.M
	p = fe
	goto a7
bv:
	ep = m.Env.PyLong_AsDouble(m, j)
	a = m.M
	if base.F64_ne(ep, float64(-1)) != 0 {
		at = ep
		goto j
	}
	fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if fd == 0 {
		at = float64(-1)
		goto j
	}
	c0 = 142
	goto a9
bn:
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[189])))
	fj = m.G36
	if c1 != fj {
		goto bw
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bn&1 != 0 {
		P = float64(0)
		goto n
	}
	if 15 < uint32(bn) {
		goto bx
	}
	fk = *(*int32)(unsafe.Add(a, uint32(p)+12))
	P = base.F64_convert_i32_s(fk * (1 - bn&2))
	goto n
bw:
	fm = m.Env.PyNumber_Remainder(m, p, fi)
	a = m.M
	u = fm
	goto bs
bx:
	eq = m.Env.PyLong_AsDouble(m, p)
	a = m.M
	if base.F64_ne(eq, float64(-1)) != 0 {
		P = eq
		goto n
	}
	fl = m.Env.PyErr_Occurred(m)
	a = m.M
	if fl == 0 {
		P = float64(-1)
		goto n
	}
	goto V
bo:
	es = float64(1)
	goto bp
bq:
	eu = base.F64_add(bu, es)
	goto br
bt:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c6 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = u
	c7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c7 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c7 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = i
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= c8 {
		aF = af
		bo = i
		bp = g
		bq = h
		br = o
		bs = u
		goto G
	}
	c9 = c8
	da = af
	db = u
	dc = i
	dd = o
	de = h
	df = g
	goto W
}
