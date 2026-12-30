//go:build !arm64 && !amd64

package p82

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p81"
	"unsafe"
)

func Fn2238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, c, i, o, S, T, U, p, q, f, r, s, t, V, k, W int32
	var g, u, v, X, Y, Z, w, b, aa, ab, ac, l, n, x, y, z int32
	var A, e, h, B, C, ad, D, E, F, G, H, I, ae, af, ag, J int32
	var K, L, j, N, O, P, Q, d int32
	_ = ag
	R = m.G0
	c = R - 32
	m.G0 = c
	if l2 == 0 {
		goto d
	}
	i = 0
	o = m.Env.PyDict_Size(m, l2)
	a = m.M
	if o < i {
		d = i
		goto a
	}
	if o == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T&4 != 0 {
		goto i
	}
	U = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if U == 0 {
		d = i
		goto a
	}
i:
	p = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if p == 0 {
		d = i
		goto a
	}
	f = p
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
k:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	V = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[1])))
	W = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, V, k, W)
	a = m.M
	if g == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		b = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
	b = g
e:
	aa = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aa == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = m.G27
	if ab == ac {
		goto n
	}
	e = 0
	h = b
	B = c + 16 | 4
	C = -2147483645
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad
	D = Fn2107(m, h, B, C)
	a = m.M
	if e == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if D == 0 {
		goto b
	}
	j = D
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		d = j
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		d = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = j
a:
	m.G0 = c + 32
	return d
d:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		f = q
		goto j
	}
	d = 0
	goto a
b:
	L = m.G1
	Fn2115(m, L+41351, 65, L+2373)
	a = m.M
	j = 0
	goto p
l:
	v = m.Env.PyErr_Occurred(m)
	a = m.M
	if v == 0 {
		goto q
	}
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_GivenExceptionMatches(m, v, Y)
	a = m.M
	if Z == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	w = Fn2118(m, k)
	a = m.M
	if w == 0 {
		goto b
	}
	b = w
	goto e
m:
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 72201
	ae = m.G11
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, I+61685, c)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
r:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	e = n
	h = l
	B = c + 16
	C = 4
	goto o
}
func Fn2345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dw, b, aO, dx, aa, aP, ar, aQ, as, aR, dy, dz, at, aS, au, aT int32
	var ab, dA, dB, dC, dD, dE, aU, av, aw, aV, dF, aW, aX, ax, F, G int32
	var dG, dH, dI, dJ, aY, dK, aZ, r, j, dL, a0, dM, dN, k, dO, dP int32
	var dQ, dR, ay, a1, a2, a3, a4, a5, a6, a7, a8, a9, dS, ba, dT, bb int32
	var dU, dV, q, az, dW, bc, bd, B, dX, be, bf, dY, dZ, bg, c, d0 int32
	var bh, bi, C, aA, bj, bk, aB, d1, t, aC, d2, aD, aE, bl, bm, bn int32
	var bo, N, H, bp, bq, br, ac, bs, bt, bu, bv, bw, bx, by, bz, u int32
	var d3, aF, D, d4, bA, aG, bB, aH, bC, d5, v, d, e, d6, bD, d7 int32
	var bE, d8, d9, i, ad, ea, eb, ec, ed, bF, bG, bH, bI, bJ, ee, ef int32
	var O, P, bK, bL, aI, aJ, bM, bN, w, E, ae, af, bO, ag, bP, bQ int32
	var bR, bS, bT, bU, eg, bV, eh, bW, ei, ej, ek, el, bX, em, bY, en int32
	var bZ, ah, b0, b1, b2, b3, b4, b5, eo, b6, ep, b7, eq, b8, b9, ca int32
	var cb, cc, cd, er, ce, es, cf, et, cg, ch, I, ci, f, cj, ck, eu int32
	var cl, l, cm, n, cn, co, cp, cq, Q, cr, cs, ct, cu, g, h, s int32
	var cv, cw, J, ev, cx, ew, ex, ey, cy, ez, eA, eB, eC, o, cz, cA int32
	var cB, cC, eD, eE, eF, eG, eH, aK, cD, cE, eI, aL, R, S, T, cF int32
	var ai, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aj int32
	var cU, cV, cW, cX, cY, cZ, eJ, eK, c0, eL, eM, eN, eO, K, c1, c2 int32
	var c3, c4, c5, eP, eQ, c6, eR, eS, eT, eU, L, c7, c8, c9, eV, da int32
	var eW, eX, eY, eZ, aM, aN, db, dc, ak, al, U, V, W, X, dd, de int32
	var x, y, z, df, dg, dh, di, A, dj, dk, dl, dm, p, am, dn, do int32
	var an, dp, dq, Y, ao, e0, e1, e2, ap, dr, ds, aq, dt, du, dv, Z int32
	var e3 int64
	_, _ = dC, e2
	dw = m.G0
	b = dw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aO = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dx
	e3 = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e3
	if l3 == 0 {
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto h
	}
	if aa == 0 {
		goto M
	}
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto N
	case 2:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 66270
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 27185
	dA = m.G10
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, ab+122245, b)
	a = m.M
i:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 0 {
		goto m
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dt {
		goto m
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = du
	if du != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
m:
	dv = m.G1
	Fn2299(m, dv+66240, 18, dv+3318)
	a = m.M
	Z = 0
j:
	m.G0 = b + 80
	return Z
h:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap == 0 {
		goto i
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dr {
		goto i
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ds
	if ds != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 66270
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27185
	e0 = m.G10
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, ao+122245, b+32)
	a = m.M
	goto h
as:
	Y = F + 2
	goto d
at:
	Y = F + 3
	goto d
k:
	dK = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[4])))
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if a0 == 0 {
		goto au
	}
	dM = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, j, aZ)
	a = m.M
	k = dM
av:
	if k != 0 {
		goto aw
	}
	A = 28
a:
	dj = m.G1
	Fn2299(m, dj+66240, A, dj+3318)
	a = m.M
	p = 0
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if am == 0 {
		goto n
	}
	dn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dn {
		goto n
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = do
	if do != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
n:
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an == 0 {
		Z = p
		goto j
	}
	dp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dp {
		Z = p
		goto j
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dq
	if dq != 0 {
		Z = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	Z = p
	goto j
O:
	aU = (2 - l2) & 3
	if aU == 0 {
		ax = l2
		goto ax
	}
	av = l2
	aw = b + 56 + l2<<2
	aV = aU
ay:
	dF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dF == 0 {
		Y = av
		goto d
	}
	aW = av + 1
	aX = aV + -1
	if aX != 0 {
		av = aW
		aw = aw + 4
		aV = aX
		goto ay
	}
	ax = aW
ax:
	if uint32(l2+1) < 3 {
		goto k
	}
	F = ax
	G = b + 56 + ax<<2
az:
	dG = *(*int32)(unsafe.Add(a, uint32(G)))
	if dG == 0 {
		Y = F
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if dH != 0 {
		goto aA
	}
	Y = F + 1
	goto d
ap:
	dD = m.G1
	dE = Fn2339(m, l3, aP, b+64, b+56, l2, aa, dD+66270)
	a = m.M
	if dE < 0 {
		goto h
	}
	goto O
M:
	if l2 != 2 {
		goto ar
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aT + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	goto k
N:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	dy = m.G1
	dz = Fn2339(m, l3, aP, b+64, b+56, l2, aa, dy+66270)
	a = m.M
	if dz < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto O
aq:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	goto N
aA:
	dI = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if dI == 0 {
		goto as
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if dJ == 0 {
		goto at
	}
	aY = F + 4
	if aY != 2 {
		F = aY
		G = G + 16
		goto az
	}
	goto k
au:
	dN = m.Env.PyObject_GetAttr(m, j, aZ)
	a = m.M
	k = dN
	goto av
c:
	dk = m.G21
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < dl {
		p = dk
		goto b
	}
	dm = m.G21
	*(*int32)(unsafe.Add(a, uint32(dm))) = dl + 1
	p = dm
	goto b
aw:
	dO = m.G22
	if k == dO {
		goto P
	}
	dP = m.G21
	if k == dP {
		goto P
	}
	dQ = m.G5
	if k != dQ {
		goto aF
	}
P:
	dR = m.G22
	a4 = base.B2i32(k == dR)
aG:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto Q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	if a4 == 0 {
		goto aH
	}
	a7 = m.G21
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		p = a7
		goto b
	}
	a9 = m.G21
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	p = a9
	goto b
e:
	if y == 0 {
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < df {
		goto o
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dg
	if dg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if x == 0 {
		A = z
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dh {
		A = z
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = di
	if di != 0 {
		A = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	A = z
	goto a
p:
	dd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dd {
		x = V
		y = W
		z = X
		goto e
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = de
	if de != 0 {
		x = V
		y = W
		z = X
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	x = V
	y = W
	z = X
	goto e
aF:
	ay = 0
	a1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if ay <= a1 {
		a4 = a1
		goto aG
	}
	a2 = 28
	a3 = 0
	if k != 0 {
		U = k
		V = a3
		W = ay
		X = a2
		goto p
	}
	x = a3
	y = ay
	z = a2
	goto e
aH:
	dS = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[5])))
	dT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bb == 0 {
		goto aI
	}
	dU = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, j, ba)
	a = m.M
	q = dU
aJ:
	az = 31
	if q == 0 {
		A = az
		goto a
	}
	dW = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[6])))
	B = m.Env.X_PyType_Lookup(m, bc, bd)
	a = m.M
	if B == 0 {
		goto aK
	}
	dX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dX)+136))
	if be != 0 {
		goto aL
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		c = B
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bf + 1
	c = B
R:
	d0 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[7])))
	C = m.Env.X_PyType_Lookup(m, bh, bi)
	a = m.M
	if C == 0 {
		goto aM
	}
	aA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(aA)+136))
	if bj != 0 {
		goto aN
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		t = C
		aC = aA
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bk + 1
	t = C
	aC = aA
S:
	d2 = m.G27
	if aC == d2 {
		goto aO
	}
	N = t
	H = 0
	bp = b + 68
	bq = -2147483648
aP:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	ac = Fn2319(m, N, bp, bq)
	a = m.M
	if H == br {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto T
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
T:
	if ac == 0 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bw {
		goto U
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bx
	if bx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < by {
		goto V
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bz
	if bz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aF = d3
aQ:
	D = *(*int32)(unsafe.Add(a, uint32(aF)))
	if D == 0 {
		goto aR
	}
	d4 = m.G5
	if D != d4 {
		goto aS
	}
aR:
	bA = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bA != 0 {
		aF = bA
		goto aQ
	}
	aG = 0
	v = aG
	d = aG
	e = aG
aT:
	d6 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[4])))
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bE == 0 {
		goto aU
	}
	d8 = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, j, bD)
	a = m.M
	i = d8
aV:
	ad = 32
	if i == 0 {
		I = ad
		goto f
	}
	ea = m.G22
	if i == ea {
		goto W
	}
	eb = m.G21
	if i == eb {
		goto W
	}
	ec = m.G5
	if i != ec {
		goto aW
	}
W:
	ed = m.G22
	bG = base.B2i32(i == ed)
aX:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto X
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	if bG != 0 {
		goto aY
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ + 1
aZ:
	ee = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ef = m.G27
	if ee == ef {
		goto a0
	}
	w = 0
	E = r
	ae = -2147483648
	af = b + 68
s:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	ag = Fn2319(m, E, af, ae)
	a = m.M
	if w == bO {
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto t
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto Y
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Y:
	if ag != 0 {
		goto a1
	}
	I = 33
f:
	ci = m.G1
	Fn2299(m, ci+66240, I, ci+3318)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(u)+88))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = cj
	if f != 0 {
		goto a2
	}
	ck = *(*int32)(unsafe.Add(a, uint32(u)+92))
	eu = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	g = cj
	h = cl
	s = eu
g:
	if s == 0 {
		goto u
	}
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto u
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	J = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if J == 0 {
		R = g
		S = f
		T = h
		goto v
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(ev)+64))
	if cx != 0 {
		goto a3
	}
	ew = m.Env.PyObject_Call(m, c, J, int32(0))
	a = m.M
	o = ew
Z:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	if o == 0 {
		R = g
		S = f
		T = h
		goto v
	}
	eD = m.G22
	if o == eD {
		goto ac
	}
	eE = m.G21
	if o == eE {
		goto ac
	}
	eF = m.G5
	if o != eF {
		goto a4
	}
ac:
	eG = m.G22
	aK = base.B2i32(o == eG)
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cD {
		goto ad
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cE
	if cE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	if aK < 0 {
		R = g
		S = f
		T = h
		goto v
	}
	if aK != 0 {
		goto a6
	}
	eI = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2346(m, eI, g, f, h)
	a = m.M
	aL = 0
	R = aL
	S = aL
	T = aL
v:
	cF = *(*int32)(unsafe.Add(a, uint32(u)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = v
	if ai == 0 {
		goto w
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cG {
		goto w
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cH
	if cH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cI {
		goto x
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ
	if cJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	cK = 31
	if d == 0 {
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cL {
		goto y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cM
	if cM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if R != 0 {
		U = R
		V = S
		W = T
		X = cK
		goto p
	}
	x = S
	y = T
	z = cK
	goto e
aI:
	dV = m.Env.PyObject_GetAttr(m, j, ba)
	a = m.M
	q = dV
	goto aJ
l:
	U = q
	V = ak
	W = 0
	X = al
	goto p
ae:
	ak = 0
	al = 31
	goto l
aL:
	bg = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, B, q, bc)
	a = m.M
	if bg != 0 {
		c = bg
		goto R
	}
	goto ae
aK:
	dY = m.G4
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	m.Env.PyErr_SetObject(m, dZ, bd)
	a = m.M
	goto ae
r:
	aM = 0
	aN = 31
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		ak = aM
		al = aN
		goto l
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dc
	if dc != 0 {
		ak = aM
		al = aN
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ak = aM
	al = aN
	goto l
aM:
	eY = m.G4
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	m.Env.PyErr_SetObject(m, eZ, bi)
	a = m.M
	goto r
aN:
	aB = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, C, q, bh)
	a = m.M
	if aB == 0 {
		goto r
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	t = aB
	aC = d1
	goto S
aO:
	aD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bl {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bl + 1
a7:
	bm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bm {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bm + 1
a8:
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto af
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	N = aD
	H = aE
	bp = b + 64
	bq = 1
	goto aP
aS:
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bB + 1
a9:
	aH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bC {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bC + 1
ba:
	d5 = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	v = D
	d = d5
	e = aH
	goto aT
aU:
	d9 = m.Env.PyObject_GetAttr(m, j, bD)
	a = m.M
	i = d9
	goto aV
z:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c7 {
		goto ag
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c8
	if c8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	if L == 0 {
		A = az
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(L)))
	eV = m.G22
	if 1073741823 < c9 {
		p = eV
		goto b
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = da
	eW = m.G22
	if da != 0 {
		p = eW
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	eX = m.G22
	p = eX
	goto b
bb:
	eP = m.G1
	eQ = m.Env.Py_EnterRecursiveCall(m, eP+12537)
	a = m.M
	if eQ != 0 {
		goto ah
	}
	c6 = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, c, b6, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c6 != 0 {
		L = c6
		goto z
	}
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR != 0 {
		goto ah
	}
	eS = m.G1
	eT = m.G16
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.Env.PyErr_SetString(m, eU, eS+50997)
	a = m.M
ah:
	L = 0
	goto z
ai:
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	goto c
A:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	if K == 0 {
		A = az
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c3 {
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c4
	if c4 != 0 {
		goto c
	}
	c5 = K
	goto ai
bc:
	eJ = m.G1
	eK = m.Env.Py_EnterRecursiveCall(m, eJ+12537)
	a = m.M
	if eK != 0 {
		goto ak
	}
	c0 = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, c, ce, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c0 != 0 {
		K = c0
		goto A
	}
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL != 0 {
		goto ak
	}
	eM = m.G1
	eN = m.G16
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	m.Env.PyErr_SetString(m, eO, eM+50997)
	a = m.M
ak:
	K = 0
	goto A
bd:
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cg {
		I = ad
		goto f
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ch
	if ch != 0 {
		I = ad
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	I = ad
	goto f
aW:
	bF = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bF < 0 {
		goto bd
	}
	bG = bF
	goto aX
aY:
	if e == 0 {
		goto B
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto B
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if v == 0 {
		goto C
	}
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto C
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if d == 0 {
		goto D
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto D
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	er = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[8])))
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(es)+64))
	if cf != 0 {
		goto bc
	}
	et = m.Env.PyObject_Call(m, c, ce, int32(0))
	a = m.M
	K = et
	goto A
a0:
	O = *(*int32)(unsafe.Add(a, uint32(r)+8))
	P = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bK + 1
be:
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bL + 1
bf:
	aI = 1
	aJ = b + 64
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		w = P
		E = O
		ae = aI
		af = aJ
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		w = P
		E = O
		ae = aI
		af = aJ
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	w = P
	E = O
	ae = aI
	af = aJ
	goto s
a1:
	bT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bT {
		goto al
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bU
	if bU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
al:
	eg = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[4])))
	eh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eh)+76))
	if bW == 0 {
		goto bg
	}
	ei = m.G22
	ej = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, j, bV, ei)
	a = m.M
	bX = ej
bh:
	if 0 <= bX {
		goto bi
	}
	I = 34
	goto f
bg:
	ek = m.G22
	el = m.Env.PyObject_SetAttr(m, j, bV, ek)
	a = m.M
	bX = el
	goto bh
bi:
	em = m.G22
	bY = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < bY {
		goto bj
	}
	en = m.G22
	*(*int32)(unsafe.Add(a, uint32(en))) = bY + 1
bj:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = v
	if ah == 0 {
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b0 {
		goto E
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b1
	if b1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
E:
	if e == 0 {
		goto F
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto F
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if d == 0 {
		goto G
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto G
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	eo = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[8])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(ep)+64))
	if b7 != 0 {
		goto bb
	}
	eq = m.Env.PyObject_Call(m, c, b6, int32(0))
	a = m.M
	L = eq
	goto z
a2:
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cm {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cm + 1
bk:
	n = m.Env.PyException_GetTraceback(m, f)
	a = m.M
	if n == 0 {
		goto am
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cn + 1
am:
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < co {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = co + 1
bl:
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cp + 1
bm:
	cq = *(*int32)(unsafe.Add(a, uint32(u)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = f
	cr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cr {
		goto an
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cs
	if cs != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	if n == 0 {
		g = l
		h = 0
		s = Q
		goto g
	}
bn:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		g = l
		h = n
		s = Q
		goto g
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		g = l
		h = n
		s = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = l
	h = n
	s = Q
	goto g
an:
	if n != 0 {
		goto bn
	}
	g = l
	h = 0
	s = Q
	goto g
a6:
	if g == 0 {
		goto H
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto H
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	if f == 0 {
		goto I
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cP {
		goto I
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ
	if cQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if h == 0 {
		goto J
	}
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto J
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	cT = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = v
	if aj == 0 {
		goto K
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cU {
		goto K
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cV
	if cV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	if e == 0 {
		goto L
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto L
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	if cX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	if d == 0 {
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto c
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cZ
	if cZ == 0 {
		c5 = d
		goto ai
	}
	goto c
a3:
	ex = m.G1
	ey = m.Env.Py_EnterRecursiveCall(m, ex+12537)
	a = m.M
	if ey != 0 {
		goto ao
	}
	cy = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, c, J, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cy != 0 {
		o = cy
		goto Z
	}
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez != 0 {
		goto ao
	}
	eA = m.G1
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	m.Env.PyErr_SetString(m, eC, eA+50997)
	a = m.M
ao:
	o = 0
	goto Z
a4:
	eH = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aK = eH
	goto a5
}
func Fn3020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, ex, b, ey, aZ, a0, bq, a1, ez, eA, E, aD, eB, eC, eD, aE int32
	var br, c, eE, bs, eF, bt, eG, aF, eH, eI, eJ, bu, bv, eK, n, bw int32
	var eL, eM, eN, eO, bx, by, bz, bA, bB, eP, bC, eQ, bD, eR, eS, o int32
	var eT, eU, eV, eW, bE, bF, bG, bH, bI, eX, bJ, eY, bK, eZ, e0, p int32
	var bL, e1, e2, e3, e4, bM, bN, bO, bP, bQ, e5, bR, e6, bS, e7, e8 int32
	var F, a2, w, bT, bU, bV, bW, bX, bY, e9, fa, e, bZ, b0, b1, fb int32
	var b2, a3, fc, fd, fe, ff, V, a4, b3, b4, fg, b5, fh, fi, fj, fk int32
	var fl, b6, fm, b7, fn, W, b8, fo, b9, X, ca, cb, cc, fp, a5, fq int32
	var Y, cd, ce, fr, fs, ft, cf, r, fu, cg, fv, ch, fw, fx, g, L int32
	var ci, cj, ck, fy, cl, fz, cm, fA, fB, G, cn, co, cp, cq, cr, a6 int32
	var Z, cs, ct, fC, fD, h, cu, cv, cw, cx, cy, cz, cA, cB, cC, fE int32
	var fF, fG, fH, fI, fJ, fK, f, fL, cD, fM, fN, fO, fP, aa, a7, cE int32
	var cF, fQ, cG, fR, fS, fT, fU, fV, cH, fW, cI, fX, ab, cJ, fY, cK int32
	var aG, cL, cM, aH, fZ, f0, aI, f1, f2, ac, N, cN, cO, cP, f3, f4 int32
	var cQ, d, cR, cS, cT, f5, f6, cU, cV, aJ, cW, f7, a8, aK, cX, f8 int32
	var cY, a9, cZ, c0, ad, f9, ga, gb, gc, c1, c2, c3, gd, ge, gf, aL int32
	var c4, aM, c5, ba, c6, c7, bb, c8, c9, ae, af, ag, da, db, i, dc int32
	var dd, gg, gh, aN, O, de, gi, P, gj, ah, df, gk, gl, dg, dh, di int32
	var dj, dk, dl, dm, s, t, u, dn, gm, do, gn, dp, gp, gq, v, dq int32
	var dr, ds, dt, du, dv, gr, gs, Q, dw, dx, dy, ai, bc, bd, be, bf int32
	var dz, dA, gt, gu, dB, dC, dD, dE, dF, bg, bh, bi, dG, dH, gv, gw int32
	var gx, gy, gz, dI, j, k, l, dJ, dK, dL, R, S, T, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, aO, aj, dX, ak, dY, dZ, d0, d1 int32
	var d2, d3, d4, d5, gA, gB, gC, gD, gE, al, U, am, an, ao, ap, aq int32
	var ar, as, d6, d7, aP, aQ, aR, aS, aT, aU, aV, aW, d8, d9, x, y int32
	var z, A, B, C, D, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, bj int32
	var bk, bl, bm, bn, at, au, aX, av, aw, ek, bo, ax, ay, az, aA, aB int32
	var el, em, H, I, J, K, en, eo, ep, eq, er, es, et, q, aY, eu int32
	var ev, ew, aC int32
	var gF int64
	_, _, _, _, _, _, _ = eD, eJ, fI, gc, gf, gz, gE
	bp = 0
	ex = m.G0
	b = ex - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bp
	ey = m.G1
	gF = *(*int64)(unsafe.Add(a, uint32(ey)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gF
	if l3 == bp {
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ < 0 {
		goto b
	}
	if aZ == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF + 40751
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF + 122704
	eH = m.G10
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, aF+122245, b+80)
	a = m.M
b:
	ew = m.G1
	Fn2709(m, ew+40738, 1442, ew+4148)
	a = m.M
	aC = 0
g:
	m.G0 = b + 160
	return aC
z:
	bw = 1446
	if n == 0 {
		aj = bw
		goto e
	}
	eL = m.G22
	if n == eL {
		goto A
	}
	eM = m.G21
	if n == eM {
		goto A
	}
	eN = m.G5
	if n != eN {
		goto ao
	}
A:
	eO = m.G22
	bz = base.B2i32(n == eO)
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto B
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if bz != 0 {
		goto h
	}
	eP = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[11])))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if bD == 0 {
		goto aq
	}
	eR = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	o = eR
ar:
	if o == 0 {
		aj = bw
		goto e
	}
	eT = m.G22
	if o == eT {
		goto C
	}
	eU = m.G21
	if o == eU {
		goto C
	}
	eV = m.G5
	if o != eV {
		goto as
	}
C:
	eW = m.G22
	bG = base.B2i32(o == eW)
at:
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bH {
		goto D
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bI
	if bI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	if bG != 0 {
		goto h
	}
	eX = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[12])))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if bK == 0 {
		goto au
	}
	eZ = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, c, bJ)
	a = m.M
	p = eZ
av:
	bL = 1447
	if p == 0 {
		aj = bL
		goto e
	}
	e1 = m.G22
	if p == e1 {
		goto E
	}
	e2 = m.G21
	if p == e2 {
		goto E
	}
	e3 = m.G5
	if p != e3 {
		goto aw
	}
E:
	e4 = m.G22
	bO = base.B2i32(p == e4)
ax:
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto F
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if bO == 0 {
		goto h
	}
	e5 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[12])))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if bS == 0 {
		goto ay
	}
	e7 = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	F = e7
az:
	if F == 0 {
		aj = bL
		goto e
	}
	a2 = 0
	w = Fn2852(m, F, a2, a2)
	a = m.M
	if w != 0 {
		goto aA
	}
	j = F
	k = a2
	l = 1447
a:
	dJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if dJ <= 1073741823 {
		goto aB
	}
	dK = 0
	at = k
	au = dK
	aX = l
	av = 0
	aw = dK
n:
	ek = m.G1
	Fn2709(m, ek+40738, aX, ek+4148)
	a = m.M
	bo = 0
	if at == bo {
		H = bo
		I = au
		J = av
		K = aw
		goto o
	}
	ax = bo
	ay = at
	az = au
	aA = av
	aB = aw
G:
	el = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < el {
		H = ax
		I = az
		J = aA
		K = aB
		goto o
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = em
	if em != 0 {
		H = ax
		I = az
		J = aA
		K = aB
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	H = ax
	I = az
	J = aA
	K = aB
o:
	if J == 0 {
		goto p
	}
	en = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < en {
		goto p
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eo
	if eo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if K == 0 {
		goto q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ep {
		goto q
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eq
	if eq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if I == 0 {
		q = H
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < er {
		q = H
		goto c
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = es
	if es != 0 {
		q = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	q = H
c:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aY == 0 {
		aC = q
		goto g
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eu {
		aC = q
		goto g
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ev
	if ev != 0 {
		aC = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aC = q
	goto g
aC:
	eK = m.Env.PyObject_GetAttr(m, c, bs)
	a = m.M
	n = eK
	goto z
aD:
	if E == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
r:
	eE = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[10])))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if bt == 0 {
		goto aC
	}
	eG = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, c, bs)
	a = m.M
	n = eG
	goto z
x:
	if l2 != 1 {
		goto an
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < br {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = br + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	c = aE
	goto r
y:
	a1 = 0
	ez = m.G1
	eA = Fn2835(m, l3, l1+l2<<2, b+144, a1, b+140, l2, aZ, ez+40751, a1)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eA < a1 {
		goto aD
	}
	if l2 != 0 {
		c = E
		goto r
	}
	if E != 0 {
		c = E
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD + 40751
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD + 122704
	eB = m.G10
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, aD+122245, b+112)
	a = m.M
	goto b
am:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bq {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bq + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a0
	goto y
h:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		q = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = et + 1
	q = c
	goto c
s:
	at = bk
	au = bn
	aX = bl
	av = bm
	aw = bj
	goto n
H:
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
	bj = ee
	bk = eg
	bl = eh
	bm = ei
	bn = ej
	goto s
f:
	if B == 0 {
		goto t
	}
	ea = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ea {
		goto t
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eb
	if eb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if y == 0 {
		bj = x
		bk = z
		bl = A
		bm = C
		bn = D
		goto s
	}
	ec = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ec {
		bj = x
		bk = z
		bl = A
		bm = C
		bn = D
		goto s
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ed
	if ed != 0 {
		at = z
		au = D
		aX = A
		av = C
		aw = x
		goto n
	}
	ee = x
	ef = y
	eg = z
	eh = A
	ei = C
	ej = D
	goto H
I:
	d8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d8 {
		x = aP
		y = aQ
		z = aR
		A = aS
		B = aU
		C = aV
		D = aW
		goto f
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d9
	if d9 != 0 {
		x = aP
		y = aQ
		z = aR
		A = aS
		B = aU
		C = aV
		D = aW
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	x = aP
	y = aQ
	z = aR
	A = aS
	B = aU
	C = aV
	D = aW
	goto f
i:
	d6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d6 {
		goto J
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d7
	if d7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	if ap == 0 {
		x = al
		y = am
		z = an
		A = ao
		B = aq
		C = ar
		D = as
		goto f
	}
	aP = al
	aQ = am
	aR = an
	aS = ao
	aT = ap
	aU = aq
	aV = ar
	aW = as
	goto I
K:
	gA = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gA
	gB = m.G1
	gC = m.G10
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, gB+64768, b)
	a = m.M
	al = dY
	U = dZ
	am = d0
	an = d1
	ao = d2
	ap = bV
	aq = 0
	ar = d4
	as = d5
	goto i
L:
	ak = 0
	dY = ak
	dZ = w
	d0 = ak
	d1 = ak
	d2 = 1447
	d3 = bW
	d4 = ak
	d5 = ak
	goto K
e:
	dX = m.G1
	Fn2709(m, dX+40738, aj, dX+4148)
	a = m.M
	q = 0
	goto c
u:
	aj = 1448
	goto e
M:
	aO = 0
	al = aO
	U = dS
	am = dT
	an = aO
	ao = dU
	ap = dV
	aq = dW
	ar = aO
	as = aO
	goto i
N:
	dR = m.G1
	Fn2709(m, dR+40738, dN, dR+4148)
	a = m.M
	ax = 0
	ay = h
	az = dO
	aA = dP
	aB = dQ
	goto G
d:
	dM = 0
	dN = S
	dO = dM
	dP = T
	dQ = dM
	goto N
ao:
	bx = 0
	by = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if bx <= by {
		bz = by
		goto ap
	}
	j = n
	k = bx
	l = 1446
	goto a
aq:
	eS = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	o = eS
	goto ar
as:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bE <= bF {
		bG = bF
		goto at
	}
	j = o
	k = bE
	l = 1446
	goto a
au:
	e0 = m.Env.PyObject_GetAttr(m, c, bJ)
	a = m.M
	p = e0
	goto av
aw:
	bM = 0
	bN = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if bM <= bN {
		bO = bN
		goto ax
	}
	j = p
	k = bM
	l = 1447
	goto a
ay:
	e8 = m.Env.PyObject_GetAttr(m, c, bR)
	a = m.M
	F = e8
	goto az
aA:
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		goto O
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	if bU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+56))
	if bX == bV {
		goto L
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if bY == 0 {
		goto L
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[13])))
	e = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, w, fa)
	a = m.M
	if e != 0 {
		goto aG
	}
	bZ = 0
	co = w
	cp = 1447
	cq = bZ
	cr = bZ
aH:
	dS = co
	dT = 0
	dU = cp
	dV = cq
	dW = cr
	goto M
aI:
	a6 = 0
	Z = Fn2852(m, G, a6, a6)
	a = m.M
	if Z != 0 {
		goto aJ
	}
	dS = g
	dT = a6
	dU = cn
	dV = G
	dW = g
	goto M
aG:
	b0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b0 {
		goto P
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	fb = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[14])))
	if e == b2 {
		goto Q
	}
	a3 = 0
	fc = m.G5
	if e == fc {
		X = a3
		goto j
	}
	fd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fe = m.G26
	if fd != fe {
		goto aK
	}
	ff = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ff != 1 {
		X = a3
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a4 = V & 32
	b3 = int32(uint32(V)>>2) & 7
	if b3 == 1 {
		goto aL
	}
	if b3 != 2 {
		goto aM
	}
	if a4 == 0 {
		goto aN
	}
	if V&64 != 0 {
		goto aO
	}
	b4 = 28
aP:
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(e+b4))))
	W = fg
k:
	if W == 126 {
		goto Q
	}
	X = a3
j:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	if X == 0 {
		goto h
	}
	cc = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[15])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[16])))
	fq = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fp, a5, fq)
	a = m.M
	if Y == 0 {
		goto aQ
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		r = Y
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cd + 1
	r = Y
S:
	fu = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[17])))
	fv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if ch == 0 {
		goto aR
	}
	fw = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, r, cg)
	a = m.M
	g = fw
aS:
	if g != 0 {
		goto aT
	}
	L = 0
	aP = L
	aQ = L
	aR = L
	aS = 1448
	aT = r
	aU = L
	aV = L
	aW = L
	goto I
Q:
	X = 1
	goto j
aK:
	b8 = 0
	fo = m.Env.PyObject_RichCompare(m, e, b2, int32(2))
	a = m.M
	b9 = Fn2843(m, fo)
	a = m.M
	if b8 <= b9 {
		X = b9
		goto j
	}
	j = e
	k = b8
	l = 1447
	goto a
aM:
	if a4 == 0 {
		goto aU
	}
	if V&64 != 0 {
		goto aV
	}
	b6 = 28
aW:
	b7 = e + b6
aX:
	fn = *(*int32)(unsafe.Add(a, uint32(b7)))
	W = fn
	goto k
aN:
	fk = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(fk))))
	W = fl
	goto k
aL:
	if a4 == 0 {
		goto aY
	}
	if V&64 != 0 {
		goto aZ
	}
	b5 = 28
a0:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(e+b5))))
	W = fh
	goto k
aO:
	b4 = 20
	goto aP
aY:
	fi = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	W = fj
	goto k
aZ:
	b5 = 20
	goto a0
aU:
	fm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b7 = fm
	goto aX
aV:
	b6 = 20
	goto aW
aQ:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto a1
	}
	fr = m.G13
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, ce, fs)
	a = m.M
	if ft == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	cf = Fn2728(m, a5)
	a = m.M
	if cf == 0 {
		goto u
	}
	r = cf
	goto S
aR:
	fx = m.Env.PyObject_GetAttr(m, r, cg)
	a = m.M
	g = fx
	goto aS
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ci {
		goto T
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cj
	if cj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ck {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ck + 1
a2:
	fy = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[12])))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if cm == 0 {
		goto a3
	}
	fA = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, c, cl)
	a = m.M
	G = fA
a4:
	cn = 1448
	if G != 0 {
		goto aI
	}
	co = g
	cp = cn
	cq = 0
	cr = g
	goto aH
a3:
	fB = m.Env.PyObject_GetAttr(m, c, cl)
	a = m.M
	G = fB
	goto a4
aJ:
	cs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cs {
		goto U
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ct
	if ct != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	h = m.Env.PyObject_VectorcallMethod(m, fD, b+144, int32(-2147483646), int32(0))
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto V
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto W
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cy {
		goto X
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cz
	if cz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	if h == 0 {
		goto u
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+56))
	if cB == 0 {
		goto a5
	}
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if cC != 0 {
		goto a6
	}
a5:
	fE = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fE
	fF = m.G1
	fG = m.G10
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, fF+64768, b+16)
	a = m.M
a7:
	S = 1449
	T = 0
	goto d
a8:
	fL = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[14])))
	if f != cD {
		goto a9
	}
	aG = 1
v:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	if aG == 0 {
		goto ba
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aH
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f0
	aI = 1450
	f1 = m.G6
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	ac = Fn2720(m, f2, b+148, -2147483647, aH)
	a = m.M
	if ac == aH {
		S = aI
		T = aH
		goto d
	}
	N = 0
	Fn2757(m, ac, N, N, N)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cN {
		S = aI
		T = N
		goto d
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cO
	if cO != 0 {
		S = aI
		T = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	S = aI
	T = N
	goto d
a6:
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[13])))
	f = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, h, fK)
	a = m.M
	if f != 0 {
		goto a8
	}
	goto a7
a9:
	fM = m.G5
	if f == fM {
		aG = 0
		goto v
	}
	fN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fO = m.G26
	if fN != fO {
		goto bb
	}
	fP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fP != 1 {
		goto bc
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a7 = aa & 32
	cE = int32(uint32(aa)>>2) & 7
	if cE == 1 {
		goto bd
	}
	if cE != 2 {
		goto be
	}
	if a7 == 0 {
		goto bf
	}
	if aa&64 != 0 {
		goto bg
	}
	cF = 28
bh:
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(f+cF))))
	ab = fQ
l:
	if ab == 126 {
		cJ = 2
		goto bi
	}
bc:
	cJ = 3
bi:
	aG = base.B2i32(2 == cJ)
	goto v
bb:
	fY = m.Env.PyObject_RichCompare(m, f, cD, int32(2))
	a = m.M
	cK = Fn2843(m, fY)
	a = m.M
	if 0 <= cK {
		aG = cK
		goto v
	}
	j = f
	k = h
	l = 1449
	goto a
be:
	if a7 == 0 {
		goto bj
	}
	if aa&64 != 0 {
		goto bk
	}
	cH = 28
bl:
	cI = f + cH
bm:
	fX = *(*int32)(unsafe.Add(a, uint32(cI)))
	ab = fX
	goto l
bf:
	fU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(fU))))
	ab = fV
	goto l
bd:
	if a7 == 0 {
		goto bn
	}
	if aa&64 != 0 {
		goto bo
	}
	cG = 28
bp:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(f+cG))))
	ab = fR
	goto l
bg:
	cF = 20
	goto bh
bn:
	fS = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	ab = fT
	goto l
bo:
	cG = 20
	goto bp
bj:
	fW = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cI = fW
	goto bm
bk:
	cH = 20
	goto bl
ba:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cP + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	cQ = 0
	d = m.Env.PyObject_VectorcallMethod(m, f4, b+144, int32(-2147483646), cQ)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto Z
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cS
	if cS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	if d == 0 {
		S = 1451
		T = cQ
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f5 = m.G29
	if cT == f5 {
		goto br
	}
	f6 = m.G28
	if cT != f6 {
		goto bs
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cU != 3 {
		ad = cU
		goto aa
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cW {
		a8 = cV
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cW + 1
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = f7
bt:
	aK = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cX {
		cY = a8
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cX + 1
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cY = f8
bu:
	a9 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cZ <= 1073741823 {
		c7 = cZ
		bb = a9
		c8 = aJ
		c9 = aK
		goto ab
	}
	ae = a9
	af = aJ
	ag = aK
ac:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		s = ae
		t = af
		u = ag
		goto m
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db == 0 {
		dj = d
		dk = ae
		dl = af
		dm = ag
		goto ad
	}
	s = ae
	t = af
	u = ag
m:
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dn + 1
bv:
	gm = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[12])))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if dp == 0 {
		goto bw
	}
	gp = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, c, do)
	a = m.M
	v = gp
bx:
	dq = 0
	if v != 0 {
		goto by
	}
	dr = 0
	bc = dq
	bd = 1452
	be = dr
	bf = dr
ae:
	al = u
	U = c
	am = bc
	an = h
	ao = bd
	ap = be
	aq = bf
	ar = t
	as = s
	goto i
w:
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dG {
		goto af
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dH
	if dH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	gv = Fn2904(m)
	a = m.M
	if gv != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	gw = m.G1
	gx = m.G17
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, gw+52540, b+64)
	a = m.M
bz:
	dI = 0
	x = dI
	y = bi
	z = h
	A = 1451
	B = O
	C = 0
	D = dI
	goto f
ad:
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	s = dk
	t = dl
	u = dm
	goto m
bs:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto bA
	}
	j = d
	k = h
	l = 1451
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(bb))) = c7 + 1
	ae = bb
	af = c8
	ag = c9
	goto ac
bB:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c4 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = c4 + 1
bC:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c5 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = c5 + 1
bD:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741824 <= c6 {
		ae = ba
		af = aL
		ag = aM
		goto ac
	}
	c7 = c6
	bb = ba
	c8 = aL
	c9 = aM
	goto ab
aa:
	if ad < 4 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	f9 = m.G1
	ga = m.G17
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, f9+122329, b+32)
	a = m.M
	j = d
	k = h
	l = 1451
	goto a
br:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c0 == 3 {
		goto bB
	}
	ad = c0
	goto aa
bE:
	c1 = 1451
	if ad < 0 {
		j = d
		k = h
		l = c1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	c2 = m.G1
	if ad == 1 {
		goto bF
	}
	c3 = 27185
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2 + c3
	gd = m.G17
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, c2+52540, b+48)
	a = m.M
	j = d
	k = h
	l = c1
	goto a
bF:
	c3 = 122704
	goto bG
bA:
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		goto ag
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	if dd != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(gh)+112))
	O = m.T0[aN].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if O == 0 {
		de = 0
		bg = gg + 27185
		bh = de
		bi = de
		goto w
	}
	gi = m.G1
	P = m.T0[aN].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if P == 0 {
		bg = gi + 122704
		bh = 1
		bi = 0
		goto w
	}
	gj = m.G1
	ah = m.T0[aN].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ah == 0 {
		bg = gj + 27185
		bh = 2
		bi = P
		goto w
	}
	df = 0
	gk = m.T0[aN].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	gl = Fn2903(m, gk, 3)
	a = m.M
	if !(df <= gl) {
		dg = 0
		al = dg
		U = ah
		am = P
		an = h
		ao = 1451
		ap = i
		aq = O
		ar = dg
		as = df
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dh {
		s = ah
		t = O
		u = P
		goto m
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	if di != 0 {
		s = ah
		t = O
		u = P
		goto m
	}
	dj = i
	dk = ah
	dl = O
	dm = P
	goto ad
bw:
	gq = m.Env.PyObject_GetAttr(m, c, do)
	a = m.M
	v = gq
	goto bx
ah:
	dY = u
	dZ = c
	d0 = v
	d1 = h
	d2 = 1452
	d3 = ds
	d4 = t
	d5 = s
	goto K
bH:
	dz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dz {
		goto ai
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dA
	if dA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	dB = m.Env.PyObject_VectorcallMethod(m, gu, b+144, int32(-2147483644), int32(0))
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto aj
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	if dD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	dE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dE {
		goto ak
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dF
	if dF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ak:
	if dB == 0 {
		goto bI
	}
	ax = dB
	ay = h
	az = s
	aA = t
	aB = u
	goto G
by:
	ds = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+56))
	if dt == 0 {
		goto ah
	}
	du = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if du == 0 {
		goto ah
	}
	dv = 1452
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[22])))
	Q = m.T0[du].(func(*base.Module, int32, int32) int32)(m, v, gs)
	a = m.M
	if Q == 0 {
		dw = 0
		bc = v
		bd = dv
		be = dw
		bf = dw
		goto ae
	}
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dx {
		goto al
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dy
	if dy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	ai = Fn2899(m, s, Q)
	a = m.M
	if ai != 0 {
		goto bH
	}
	bc = dq
	bd = dv
	be = 0
	bf = Q
	goto ae
bI:
	dN = 1452
	dO = s
	dP = t
	dQ = u
	goto N
aB:
	dL = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dL
	R = 0
	if dL != 0 {
		at = k
		au = R
		aX = l
		av = R
		aw = R
		goto n
	}
	ee = R
	ef = j
	eg = k
	eh = l
	ei = R
	ej = R
	goto H
}
func Fn3121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, dF, b, dG, aA, aB, bm, dH, dI, C, ai, dJ, dK, dL, aj, bn int32
	var aC, D, dM, aD, E, dN, bo, aE, ak, dO, dP, dQ, bp, bq, br, aF int32
	var bs, dR, F, i, j, bt, dS, aG, dT, N, bu, bv, dU, dV, dW, bw int32
	var o, dX, bx, dY, by, dZ, d0, r, al, bz, d1, d2, aH, aI, bA, bB int32
	var bC, bD, O, bE, J, bF, s, bG, bH, bI, bJ, d3, bK, d4, bL, d5 int32
	var d6, f, am, bM, h, d7, aJ, bN, d8, P, aK, bO, aL, bP, bQ, bR int32
	var bS, Q, bT, aM, aN, aO, d9, ea, aP, bU, eb, ec, ed, ee, aQ, bV int32
	var bW, bX, bY, ef, eg, R, bZ, an, S, b0, b1, b2, eh, b3, b4, aR int32
	var t, b5, T, w, b6, b7, b8, b9, ca, cb, cc, cd, aS, U, ei, G int32
	var x, ej, ce, ek, el, em, en, eo, aT, cf, cg, aU, ep, ch, aV, ci int32
	var eq, er, aW, es, ao, cj, ap, ck, cl, et, aX, cm, eu, ev, V, cn int32
	var aq, co, cp, cq, cr, cs, ct, cu, ar, cv, cw, cx, cy, cz, cA, cB int32
	var cC, c, k, cD, ew, aY, ex, W, cE, cF, ey, ez, eA, cG, p, eB int32
	var cH, eC, cI, eD, eE, d, as, cJ, X, eF, eG, e, cK, eH, eI, aZ int32
	var cL, eJ, cM, cN, a0, u, eK, eL, eM, eN, eO, at, cO, cP, eP, cQ int32
	var eQ, Y, a1, cR, a2, cS, cT, cU, cV, Z, a3, cW, a4, a5, a6, eR int32
	var eS, a7, cX, eT, eU, eV, eW, eX, cY, eY, eZ, cZ, e0, e1, e2, e3 int32
	var e4, c0, e5, e6, e7, e8, a8, v, e9, fa, fb, fc, fd, au, c1, c2 int32
	var y, c3, c4, c5, fe, ff, aa, c6, av, aw, g, c7, c8, c9, da, a9 int32
	var l, fg, ba, db, fh, ab, bb, dc, bc, dd, de, df, dg, ac, dh, bd int32
	var be, bf, fi, fj, bg, di, fk, fl, fm, fn, bh, fo, fp, ad, dj, ax int32
	var ae, dk, dl, dm, fq, dn, do, bi, z, dp, af, dq, dr, A, ds, dt int32
	var K, H, I, du, dv, dw, dx, dy, dz, B, dA, fr, bj, ay, bk, dB int32
	var q, n, az, dC, dD, dE, ag, ah int32
	var fs int64
	var ft, fu, L float64
	_, _ = dL, dQ
	bl = 0
	dF = m.G0
	b = dF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl
	dG = m.G1
	fs = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fs
	if l3 == bl {
		goto J
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto f
	}
	if aA == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 57489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 122704
	dO = m.G10
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, ak+122245, b)
	a = m.M
f:
	dE = m.G1
	Fn3041(m, dE+57477, 23, dE+1693)
	a = m.M
	ag = 0
	ah = b
k:
	m.G0 = ah + 64
	return ag
L:
	bt = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[24])))
	aG = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[25])))
	dT = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aG, dT)
	a = m.M
	if N == 0 {
		goto ap
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		o = N
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bu + 1
	o = N
M:
	dX = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[26])))
	dY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if by == 0 {
		goto aq
	}
	dZ = m.T0[by].(func(*base.Module, int32, int32) int32)(m, o, bx)
	a = m.M
	r = dZ
ar:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if r == 0 {
		goto as
	}
	if 1073741823 < al {
		goto N
	}
	bz = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	d1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d2 = m.G27
	if d1 == d2 {
		goto at
	}
	O = r
	bE = -2147483647
	J = 0
	bF = b + 60
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	s = Fn3071(m, O, bF, bE)
	a = m.M
	if J == 0 {
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		goto t
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
O:
	if s == 0 {
		goto b
	}
	d3 = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[27])))
	d4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bL == 0 {
		goto av
	}
	d5 = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, s, bK)
	a = m.M
	f = d5
aw:
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if f == 0 {
		goto ax
	}
	if 1073741823 < am {
		goto P
	}
	bM = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	h = m.Env.PyLong_FromLong(m, int32(8388608))
	a = m.M
	if h == 0 {
		goto j
	}
	d7 = m.G5
	if h == d7 {
		goto Q
	}
	aJ = 0
	if h == f {
		S = aJ
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d8 = m.G24
	if bN != d8 {
		goto ay
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if P != aK {
		goto az
	}
	Q = int32(uint32(P) >> 3)
aA:
	if Q == 0 {
		S = aJ
		goto l
	}
	if Q == 1 {
		goto aB
	}
	bT = Q<<2 + 8
	aM = h + bT
	aN = Q
	aO = f + bT
aC:
	d9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	ea = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = d9 - ea
	if uint32(aN) < 2 {
		R = aP
		goto R
	}
	bU = -4
	if aP == 0 {
		aM = aM + bU
		aN = aN + -1
		aO = aO + bU
		goto aC
	}
	R = aP
R:
	if R == 0 {
		S = aJ
		goto l
	}
	if P&2 != 0 {
		goto aD
	}
	bZ = R
aE:
	an = bZ
u:
	S = base.B2i32(0 < an)
l:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	if S == 0 {
		goto aF
	}
	b2 = m.Env.PyLong_FromLong(m, int32(8388608))
	a = m.M
	if b2 == 0 {
		goto j
	}
	eh = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = eh
	t = b2
aG:
	if 1073741823 < aR {
		goto T
	}
	b5 = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		w = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 1
	if T == 1073741823 {
		w = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	if T != 0 {
		w = t
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	w = t
m:
	if i == 0 {
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		goto v
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if F == 0 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	if j == 0 {
		c = w
		k = b
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		c = w
		k = b
		goto g
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	if cb != 0 {
		c = w
		k = b
		goto g
	}
	cC = w
aH:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = cC
	k = b
g:
	cD = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[24])))
	aY = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[28])))
	ex = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aY, ex)
	a = m.M
	if W == 0 {
		goto aI
	}
	cE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cE {
		p = W
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cE + 1
	p = W
U:
	eB = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[29])))
	eC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if cI == 0 {
		goto aJ
	}
	eD = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, p, cH)
	a = m.M
	d = eD
aK:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
		goto aL
	}
	if 1073741823 < as {
		goto V
	}
	cJ = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	if cJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eF = m.G25
	eG = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[30])))
	if X != eF {
		goto aM
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eH = m.G25
	if cK != eH {
		goto aN
	}
	ft = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fu = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_lt(ft, fu) == 0 {
		goto c
	}
	g = 1
a:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		goto W
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c8
	if c8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if g != 0 {
		goto aO
	}
	A = c
x:
	ds = *(*int32)(unsafe.Add(a, uint32(A)))
	if ds <= 1073741823 {
		goto aP
	}
	q = A
	n = k
h:
	az = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if az == 0 {
		ag = q
		ah = n
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dC {
		ag = q
		ah = n
		goto k
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dD
	if dD != 0 {
		ag = q
		ah = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ag = q
	ah = n
	goto k
aQ:
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = br + 1
aR:
	aF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bs {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bs + 1
aS:
	dR = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	F = E
	i = aF
	j = dR
	goto L
aT:
	if C == 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto f
y:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aD = dM
aU:
	E = *(*int32)(unsafe.Add(a, uint32(aD)))
	if E == 0 {
		goto aV
	}
	dN = m.G5
	if E != dN {
		goto aQ
	}
aV:
	bo = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bo != 0 {
		aD = bo
		goto aU
	}
	aE = 0
	F = aE
	i = aE
	j = aE
	goto L
J:
	if l2 != 1 {
		goto ao
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bn {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bn + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	aC = aj
	goto y
K:
	dH = m.G1
	dI = Fn3122(m, l3, l1+l2<<2, b+56, b+52, l2, aA, dH+57489)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dI < 0 {
		goto aT
	}
	if l2 != 0 {
		aC = C
		goto y
	}
	if C != 0 {
		aC = C
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 57489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 122704
	dJ = m.G10
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ai+122245, b+32)
	a = m.M
	goto f
an:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bm {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bm + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	goto K
b:
	U = *(*int32)(unsafe.Add(a, uint32(D)+88))
	ei = m.G51
	if U == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(U)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ei)))
	if G != x {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = 0
	ap = U
aZ:
	ck = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ck {
		goto z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cl
	if cl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	et = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[31])))
	cm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cm {
		V = aX
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cm + 1
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[31])))
	V = ev
a0:
	cn = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = F
	if aq == 0 {
		goto A
	}
	co = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < co {
		goto A
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cp
	if cp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
A:
	if i == 0 {
		goto B
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto B
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if j == 0 {
		c = V
		k = b
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		c = V
		k = b
		goto g
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct == 0 {
		cC = V
		goto aH
	}
	c = V
	k = b
	goto g
ap:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto a1
	}
	dU = m.G13
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bv, dV)
	a = m.M
	if dW == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	bw = Fn3053(m, aG)
	a = m.M
	if bw == 0 {
		goto b
	}
	o = bw
	goto M
aq:
	d0 = m.Env.PyObject_GetAttr(m, o, bx)
	a = m.M
	r = d0
	goto ar
C:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto b
j:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto b
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto b
	}
	aS = f
	goto C
aB:
	ef = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = ef - eg
	goto R
as:
	if 1073741823 < al {
		goto b
	}
	bY = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto b
	}
	aS = o
	goto C
at:
	aH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bA {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bA + 1
a2:
	bB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bB {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bB + 1
a3:
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto X
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	O = aH
	bE = 2
	J = aI
	bF = b + 56
	goto au
av:
	d6 = m.Env.PyObject_GetAttr(m, s, bK)
	a = m.M
	f = d6
	goto aw
a4:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto j
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto j
ax:
	if 1073741823 < am {
		goto b
	}
	bV = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV == 0 {
		aS = s
		goto C
	}
	goto b
Y:
	if aQ < 0 {
		goto a4
	}
	S = aQ
	goto l
Q:
	ed = m.Env.PyObject_RichCompare(m, h, f, int32(4))
	a = m.M
	ee = Fn3124(m, ed)
	a = m.M
	aQ = ee
	goto Y
ay:
	eb = m.G25
	if bN != eb {
		goto Q
	}
	ec = Fn3123(m, h, f)
	a = m.M
	aQ = ec
	goto Y
az:
	bO = 3
	aL = P & bO
	bP = aK & bO
	if !(uint32(aL) <= uint32(bP)) {
		an = -1
		goto u
	}
	if !(uint32(bP) <= uint32(aL)) {
		an = 1
		goto u
	}
	bQ = 3
	bR = int32(uint32(P) >> (uint(bQ) % 32))
	bS = (bR - int32(uint32(aK)>>(uint(bQ)%32))) * (1 - aL)
	if bS != 0 {
		an = bS
		goto u
	}
	Q = bR
	goto aA
aD:
	bZ = 0 - R
	goto aE
aF:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(b3 <= 1073741823) {
		w = f
		goto m
	}
	b4 = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	aR = b4
	t = f
	goto aG
n:
	cu = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = F
	if ar == 0 {
		goto D
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cv {
		goto D
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cw
	if cw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
D:
	if i == 0 {
		goto E
	}
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cx {
		goto E
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cy
	if cy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto F
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	cB = m.G1
	Fn3041(m, cB+57477, 32, cB+1693)
	a = m.M
	q = 0
	n = b
	goto h
aY:
	ej = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(ej)+84))
	if ce&67108864 == 0 {
		goto a5
	}
	ek = Fn3047(m, G, x)
	a = m.M
	aW = ek
Z:
	if aW == 0 {
		goto n
	}
	es = *(*int32)(unsafe.Add(a, uint32(D)+88))
	ao = es
aa:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = cj
	if ao == cj {
		goto z
	}
	ap = ao
	goto aZ
a5:
	el = *(*int32)(unsafe.Add(a, uint32(G)+4))
	em = *(*int32)(unsafe.Add(a, uint32(el)+84))
	if -1 < em {
		goto o
	}
	if -1 < ce {
		goto o
	}
	en = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if en&1073741824 == 0 {
		goto o
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if eo&64 == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(G)+172))
	if aT == 0 {
		goto a6
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if cf < 1 {
		goto n
	}
	cg = cf
	aU = aT + 16
a7:
	ep = *(*int32)(unsafe.Add(a, uint32(aU)))
	if ep == x {
		ao = U
		goto aa
	}
	ch = cg + -1
	if ch == 0 {
		goto n
	}
	cg = ch
	aU = aU + 4
	goto a7
o:
	er = m.Env.PyErr_GivenExceptionMatches(m, G, x)
	a = m.M
	aW = er
	goto Z
a6:
	aV = G
a8:
	if aV == 0 {
		goto a9
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aV)+128))
	if ci != x {
		aV = ci
		goto a8
	}
	ao = U
	goto aa
a9:
	eq = m.G15
	aW = base.B2i32(x == eq)
	goto Z
ab:
	if 1073741823 < bj {
		q = ay
		n = k
		goto h
	}
	dB = bj + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = dB
	if dB != 0 {
		q = ay
		n = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	q = ay
	n = k
	goto h
d:
	dA = m.G1
	Fn3041(m, dA+57477, B, dA+1693)
	a = m.M
	if c != 0 {
		goto ba
	}
	q = 0
	n = k
	goto h
aI:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto ac
	}
	ey = m.G13
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, cF, ez)
	a = m.M
	if eA != 0 {
		goto bb
	}
	B = 37
	goto d
ac:
	cG = Fn3053(m, aY)
	a = m.M
	if cG != 0 {
		p = cG
		goto U
	}
	B = 37
	goto d
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
aJ:
	eE = m.Env.PyObject_GetAttr(m, p, cH)
	a = m.M
	d = eE
	goto aK
ad:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	B = dz
	goto d
p:
	du = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < du {
		goto ae
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dv
	if dv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	if H == 0 {
		B = I
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dw {
		B = I
		goto d
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dx
	if dx != 0 {
		B = I
		goto d
	}
	dy = H
	dz = I
	goto ad
c:
	g = 0
	goto a
q:
	K = d
	H = aw
	I = 37
	goto p
r:
	g = int32(uint32(av) >> 31)
	goto a
G:
	if aa == 0 {
		g = a3
		goto a
	}
	if Y&2 != 0 {
		goto bc
	}
	c6 = aa
bd:
	av = c6
	goto r
be:
	fe = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = fe - ff
	goto G
aL:
	if as <= 1073741823 {
		goto bf
	}
	B = 37
	goto d
af:
	g = int32(uint32(cY) >> 31)
	goto a
e:
	c3 = 0
	if y < c3 {
		aw = c3
		goto q
	}
	g = y
	goto a
i:
	a8 = 0
	v = m.Env.PyObject_RichCompare(m, d, e, a8)
	a = m.M
	if v == a8 {
		aw = a8
		goto q
	}
	e9 = m.G22
	if v == e9 {
		goto ag
	}
	fa = m.G21
	if v == fa {
		goto ag
	}
	fb = m.G5
	if v != fb {
		goto bg
	}
ag:
	fc = m.G22
	au = base.B2i32(v == fc)
bh:
	c1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c1 {
		y = au
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c2
	if c2 != 0 {
		y = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	y = au
	goto e
aM:
	eP = m.G24
	if X != eP {
		goto bi
	}
	if d == e {
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = m.G24
	if cQ != eQ {
		goto bj
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Y != a1 {
		goto bk
	}
	Z = int32(uint32(Y) >> 3)
bl:
	a3 = 0
	if Z == a3 {
		g = a3
		goto a
	}
	if Z == 1 {
		goto be
	}
	cW = Z<<2 + 8
	a4 = Z
	a5 = e + cW
	a6 = d + cW
bm:
	eR = *(*int32)(unsafe.Add(a, uint32(a6)))
	eS = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = eR - eS
	if uint32(a4) < 2 {
		aa = a7
		goto G
	}
	cX = -4
	if a7 == 0 {
		a4 = a4 + -1
		a5 = a5 + cX
		a6 = a6 + cX
		goto bm
	}
	aa = a7
	goto G
aN:
	eI = m.G24
	if cK != eI {
		goto i
	}
	L = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aZ) {
		goto bn
	}
	cL = 1
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_lt(L, base.F64_convert_i32_s(eJ*(cL-aZ&3))) != 0 {
		g = cL
		goto a
	}
	goto c
bn:
	if uint64(base.I64_reinterpret_f64(L)<<1) < 18437736874454810624 {
		goto bo
	}
	if base.F64_lt(L, float64(0)) == 0 {
		goto c
	}
	g = 1
	goto a
bo:
	cM = aZ & 3
	if base.F64_ge(L, float64(0)) == 0 {
		goto bp
	}
	cN = 1
	if uint32(cN) < uint32(cM) {
		goto c
	}
	if base.F64_lt(L, float64(1.073741824e+09)) != 0 {
		g = cN
		goto a
	}
bq:
	a0 = 0
	u = m.Env.PyObject_RichCompare(m, d, e, a0)
	a = m.M
	if u == a0 {
		aw = a0
		goto q
	}
	eK = m.G22
	if u == eK {
		goto ah
	}
	eL = m.G21
	if u == eL {
		goto ah
	}
	eM = m.G5
	if u != eM {
		goto br
	}
ah:
	eN = m.G22
	at = base.B2i32(u == eN)
bs:
	cO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cO {
		y = at
		goto e
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cP
	if cP != 0 {
		y = at
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	y = at
	goto e
bp:
	if cM == 0 {
		g = 1
		goto a
	}
	if base.F64_gt(L, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto bq
br:
	eO = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	at = eO
	goto bs
bi:
	eV = m.G26
	if X != eV {
		goto bt
	}
	if d == e {
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eX = m.G26
	if eW != eX {
		goto i
	}
	cY = m.Env.PyUnicode_Compare(m, d, e)
	a = m.M
	if cY != -1 {
		goto af
	}
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto af
	}
	aw = 0
	goto q
bj:
	eT = m.G25
	if cQ != eT {
		goto i
	}
	eU = Fn3125(m, d, e)
	a = m.M
	y = eU
	goto e
bk:
	cR = 3
	a2 = Y & cR
	cS = a1 & cR
	if !(uint32(a2) <= uint32(cS)) {
		av = -1
		goto r
	}
	if !(uint32(cS) <= uint32(a2)) {
		av = 1
		goto r
	}
	cT = 3
	cU = int32(uint32(Y) >> (uint(cT) % 32))
	cV = (cU - int32(uint32(a1)>>(uint(cT)%32))) * (1 - a2)
	if cV != 0 {
		av = cV
		goto r
	}
	Z = cU
	goto bl
bt:
	eZ = m.G30
	if X != eZ {
		goto bu
	}
	if d == e {
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e0 = m.G30
	if cZ != e0 {
		goto bv
	}
	e1 = Fn3126(m, d, e)
	a = m.M
	g = e1
	goto a
bu:
	e4 = m.G31
	if X != e4 {
		goto i
	}
	if d == e {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e5 = m.G31
	if c0 != e5 {
		goto bw
	}
	e6 = Fn3128(m, d, e)
	a = m.M
	g = e6
	goto a
bv:
	e2 = m.G31
	if cZ != e2 {
		goto i
	}
	e3 = Fn3127(m, d, e)
	a = m.M
	g = e3
	goto a
bw:
	e7 = m.G30
	if c0 != e7 {
		goto i
	}
	e8 = Fn3129(m, d, e)
	a = m.M
	g = e8
	goto a
bg:
	fd = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	au = fd
	goto bh
bf:
	c4 = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	c5 = 37
	if c4 != 0 {
		B = c5
		goto d
	}
	dy = p
	dz = c5
	goto ad
bc:
	c6 = 0 - aa
	goto bd
aO:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c9 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
bx:
	da = 0
	a9 = 38
	l = m.Env.PyLong_FromLong(m, int32(1073741824))
	a = m.M
	if l == 0 {
		K = c
		H = da
		I = a9
		goto p
	}
	fg = m.G5
	if l == fg {
		goto ai
	}
	ba = 0
	if l == c {
		ae = ba
		goto s
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = m.G24
	if db != fh {
		goto by
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab != bb {
		goto bz
	}
	ac = int32(uint32(ab) >> 3)
bA:
	if ac == 0 {
		ae = ba
		goto s
	}
	if ac == 1 {
		goto bB
	}
	dh = ac<<2 + 8
	bd = ac
	be = l + dh
	bf = c + dh
bC:
	fi = *(*int32)(unsafe.Add(a, uint32(be)))
	fj = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = fi - fj
	if uint32(bd) < 2 {
		ad = bg
		goto aj
	}
	di = -4
	if bg == 0 {
		bd = bd + -1
		be = be + di
		bf = bf + di
		goto bC
	}
	ad = bg
aj:
	if ad == 0 {
		ae = ba
		goto s
	}
	if ab&2 != 0 {
		goto bD
	}
	dj = ad
bE:
	ax = dj
H:
	ae = int32(uint32(ax) >> 31)
s:
	dk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dk {
		goto ak
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dl
	if dl != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	if ae == 0 {
		goto bF
	}
	dm = m.Env.PyLong_FromLong(m, int32(1073741824))
	a = m.M
	if dm == 0 {
		K = c
		H = da
		I = a9
		goto p
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = fq
	z = dm
bG:
	if 1073741823 < bi {
		goto al
	}
	dp = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dp
	if dp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
	if af == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af
	if af != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		A = z
		goto x
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dr
	if dr != 0 {
		A = z
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = z
	goto x
bB:
	fo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = fo - fp
	goto aj
am:
	if 0 <= bh {
		ae = bh
		goto s
	}
	K = c
	H = l
	I = a9
	goto p
ai:
	fm = m.Env.PyObject_RichCompare(m, l, c, int32(0))
	a = m.M
	fn = Fn3124(m, fm)
	a = m.M
	bh = fn
	goto am
by:
	fk = m.G25
	if db != fk {
		goto ai
	}
	fl = Fn3125(m, l, c)
	a = m.M
	bh = fl
	goto am
bz:
	dc = 3
	bc = ab & dc
	dd = bb & dc
	if !(uint32(bc) <= uint32(dd)) {
		ax = -1
		goto H
	}
	if !(uint32(dd) <= uint32(bc)) {
		ax = 1
		goto H
	}
	de = 3
	df = int32(uint32(ab) >> (uint(de) % 32))
	dg = (df - int32(uint32(bb)>>(uint(de)%32))) * (1 - bc)
	if dg != 0 {
		ax = dg
		goto H
	}
	ac = df
	goto bA
bD:
	dj = 0 - ad
	goto bE
bF:
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(dn <= 1073741823) {
		q = c
		n = k
		goto h
	}
	do = dn + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = do
	bi = do
	z = c
	goto bG
aP:
	dt = ds + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = dt
	bj = dt
	ay = A
	bk = A
	goto ab
ba:
	fr = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = fr
	ay = 0
	bk = c
	goto ab
}
func Fn4116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, b, aP, dV, aQ, aR, bi, dW, dX, bj, dY, bk, dZ, bl, aS, bm int32
	var d0, bn, d1, bo, aT, bp, d2, bq, d3, br, aU, d4, au, d5, d6, d7 int32
	var av, bs, bt, aV, bu, d8, aw, d9, bv, ea, eb, ec, bw, ed, bx, by int32
	var aW, aX, ax, d, bz, bA, ee, ef, J, bB, ay, eg, eh, ei, az, bC int32
	var bD, aA, bE, bF, aB, bG, bH, bI, ej, ek, e, bJ, S, bK, bL, aY int32
	var el, em, en, v, aZ, bM, eo, bN, bO, ep, f, bP, T, h, U, bQ int32
	var bR, bS, eq, er, K, bT, es, et, c, V, bU, bV, bW, eu, a0, ev int32
	var W, bX, bY, ew, ex, ey, bZ, r, ez, b0, eA, b1, eB, eC, s, b2 int32
	var b3, b4, eD, eE, a1, a2, b5, b6, b7, b8, b9, X, ca, L, o, cb int32
	var cc, cd, ce, t, a3, eF, eG, eH, eI, cf, cg, ch, ci, eJ, cj, eK int32
	var eL, Y, Z, ck, cl, a4, a5, cm, cn, aC, w, z, aD, p, co, cp int32
	var cq, cr, eM, eN, eO, eP, cs, ct, cu, cv, eQ, cw, eR, cx, eS, eT int32
	var a6, cy, cz, n, eU, eV, cA, eW, cB, eX, eY, a7, cC, cD, g, cE int32
	var eZ, a8, e0, aa, cF, cG, e1, e2, e3, cH, q, e4, e5, N, A, cI int32
	var cJ, cK, cL, e6, cM, a9, e7, cN, B, cO, cP, ab, ac, cQ, O, cR int32
	var cS, cT, cU, cV, cW, cX, e8, e9, ad, ae, cY, cZ, ba, bb, c0, c1 int32
	var x, aE, u, aF, fa, C, c2, aG, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, bc, bd, de, df, be, aH, bf, bg, bh, dg, dh, D, E int32
	var F, G, di, dj, aI, aJ, aK, i, j, k, l, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, P, H, Q, R, af, dw, dx, dy, ag int32
	var ah, ai, aj, ak, al, am, dz, dA, an, ao, ap, aq, ar, as, dB, dC int32
	var dD, dE, dF, dG, dH, dI, I, y, dJ, dK, aL, dL, dM, aM, dN, dO int32
	var aN, dP, dQ, aO, dR, dS, at int32
	var dT, fb, fc int64
	_, _ = d7, ei
	dU = m.G0
	b = dU - 112
	m.G0 = b
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dT
	aP = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dV
	fb = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fc
	if l3 == 0 {
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto h
	}
	if aQ == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 81564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay + 122704
	eg = m.G10
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, ay+122245, b)
	a = m.M
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if az == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aA == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aB == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
k:
	bI = m.G1
	Fn4056(m, bI+81533, 123, bI+1758)
	a = m.M
	at = 0
e:
	m.G0 = b + 112
	return at
b:
	dJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dJ {
		goto F
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dK
	if dK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aL == 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dL {
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dM
	if dM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aM == 0 {
		goto m
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dN {
		goto m
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dO
	if dO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN == 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dP {
		goto n
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dQ
	if dQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aO == 0 {
		at = y
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dR {
		at = y
		goto e
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dS
	if dS != 0 {
		at = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	at = y
	goto e
am:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[35])))
	e = Fn4052(m, J, ek)
	a = m.M
	if e != 0 {
		goto an
	}
	bJ = 0
	ds = J
	dt = bJ
	du = bJ
	dv = 141
ao:
	P = 0
	H = ds
	Q = dt
	R = du
	af = dv
f:
	dw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dw {
		goto G
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dx
	if dx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	dy = m.G1
	Fn4056(m, dy+81533, af, dy+1758)
	a = m.M
	ag = 0
	if e == ag {
		an = P
		ao = d
		ap = ag
		aq = Q
		ar = R
		as = ag
		goto ap
	}
	ah = P
	ai = d
	aj = Q
	ak = R
	al = ag
	am = ag
g:
	dz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dz {
		goto H
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dA
	if dA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	an = ah
	ao = ai
	ap = al
	aq = aj
	ar = ak
	as = am
ap:
	if ar == 0 {
		goto o
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dB {
		goto o
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dC
	if dC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	if aq == 0 {
		goto p
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dD {
		goto p
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dE
	if dE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
p:
	if an == 0 {
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dF {
		goto q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dG
	if dG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	if as == 0 {
		I = ao
		y = ap
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dH {
		I = ao
		y = ap
		goto b
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dI
	if dI != 0 {
		I = ao
		y = ap
		goto b
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	I = ao
	y = ap
	goto b
r:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
aq:
	bA = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[36])))
	J = Fn4051(m, ef, b+64, 1)
	a = m.M
	if J != 0 {
		goto am
	}
	bB = m.G1
	Fn4056(m, bB+81533, 141, bB+1758)
	a = m.M
	I = d
	y = 0
	goto b
D:
	if l2 != 1 {
		goto al
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bu {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bu + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	d8 = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(d8)))
	if aw < 1073741824 {
		goto as
	}
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d9
I:
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eb
	ec = m.G22
	bw = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < bw {
		goto at
	}
	ed = m.G22
	*(*int32)(unsafe.Add(a, uint32(ed))) = bw + 1
at:
	bx = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	by = m.G5
	aW = by
	aX = by
	ax = bx
	goto r
h:
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if av == 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bs {
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bt
	if bt != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto d
E:
	dW = m.G1
	dX = Fn4097(m, l3, l1+l2<<2, b+64, b+96, l2, aQ, dW+81564)
	a = m.M
	if dX < 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bj != 0 {
		aS = bj
		goto au
	}
	dY = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bk {
		goto av
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bk + 1
av:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	aS = bl
au:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bm != 0 {
		aT = bm
		goto aw
	}
	d0 = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < bn {
		goto ax
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = bn + 1
ax:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	aT = bo
aw:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bp != 0 {
		aU = bp
		goto ay
	}
	d2 = m.G22
	bq = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < bq {
		goto az
	}
	d3 = m.G22
	*(*int32)(unsafe.Add(a, uint32(d3))) = bq + 1
az:
	br = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	aU = br
ay:
	if l2 != 0 {
		aW = aS
		aX = aT
		ax = aU
		goto r
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if d4 != 0 {
		aW = aS
		aX = aT
		ax = aU
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 81564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 122704
	d5 = m.G10
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, au+122245, b+32)
	a = m.M
	goto h
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bi {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bi + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	goto E
as:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = aw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	if aw == 1073741823 {
		goto I
	}
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(ea))) = aw + 2
	goto I
an:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
	if S == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto J
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	if bL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	aY = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = el
	em = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = em
	en = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[39])))
	v = Fn4051(m, en, b+64, 2)
	a = m.M
	if v != 0 {
		goto aB
	}
	aZ = 0
	dl = aZ
	dm = d
	dn = 144
	do = aZ
	dp = aZ
	dq = 0
aC:
	dr = m.G1
	Fn4056(m, dr+81533, dn, dr+1758)
	a = m.M
	ah = dl
	ai = dm
	aj = do
	ak = dp
	al = 0
	am = dq
	goto g
aB:
	bM = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[38])))
	bN = 144
	bO = 0
	ep = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[37])))
	f = Fn4052(m, v, ep)
	a = m.M
	if f == 0 {
		bP = 0
		P = bO
		H = v
		Q = bP
		R = bP
		af = bN
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
	if T == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	h = Fn4052(m, v, eo)
	a = m.M
	if h == 0 {
		P = bO
		H = v
		Q = 0
		R = f
		af = bN
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	if U == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bQ {
		goto K
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bR
	if bR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	bS = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[41])))
	K = Fn4051(m, er, b+64, 1)
	a = m.M
	if K != 0 {
		goto aD
	}
	bT = 0
	i = bT
	j = d
	k = bT
	l = 145
a:
	dk = m.G1
	Fn4056(m, dk+81533, l, dk+1758)
	a = m.M
	ah = i
	ai = j
	aj = h
	ak = f
	al = 0
	am = k
	goto g
aD:
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[40])))
	c = Fn4052(m, K, et)
	a = m.M
	if c == 0 {
		ds = K
		dt = h
		du = f
		dv = 145
		goto ao
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
	if V == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bU {
		goto L
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bV
	if bV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	bW = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[42])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[43])))
	ev = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eu, a0, ev)
	a = m.M
	if W == 0 {
		goto aE
	}
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bX {
		r = W
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bX + 1
	r = W
M:
	ez = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[44])))
	eA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if b1 == 0 {
		goto aF
	}
	eB = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, r, b0)
	a = m.M
	s = eB
aG:
	if s != 0 {
		goto aH
	}
	b2 = 0
	be = d
	aH = r
	bf = b2
	bg = 147
	bh = b2
aI:
	dg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dg {
		goto N
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dh
	if dh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
N:
	if bh != 0 {
		D = be
		E = bf
		F = bg
		G = bh
		goto c
	}
	aI = be
	aJ = bf
	aK = bg
w:
	i = c
	j = aI
	k = aJ
	l = aK
	goto a
O:
	i = c
	j = d
	k = 0
	l = 147
	goto a
aE:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto aJ
	}
	ew = m.G13
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, bY, ex)
	a = m.M
	if ey == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bZ = Fn4058(m, a0)
	a = m.M
	if bZ == 0 {
		goto O
	}
	r = bZ
	goto M
aF:
	eC = m.Env.PyObject_GetAttr(m, r, b0)
	a = m.M
	s = eC
	goto aG
c:
	di = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < di {
		aI = D
		aJ = E
		aK = F
		goto w
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dj
	if dj != 0 {
		aI = D
		aJ = E
		aK = F
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aI = D
	aJ = E
	aK = F
	goto w
aK:
	D = g
	E = 0
	F = 151
	G = q
	goto c
aH:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto P
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	eD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eE = m.G27
	if eD == eE {
		goto aL
	}
	b9 = b + 68
	X = s
	ca = -2147483647
	L = 0
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	o = Fn4077(m, X, b9, ca)
	a = m.M
	if L == 0 {
		goto x
	}
	cb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cb {
		goto x
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cc
	if cc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cd {
		goto Q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ce
	if ce != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	t = 0
	a3 = 147
	if o == t {
		i = c
		j = d
		k = t
		l = a3
		goto a
	}
	eF = m.G22
	if o == eF {
		goto R
	}
	eG = m.G21
	if o == eG {
		goto R
	}
	eH = m.G5
	if o != eH {
		goto aN
	}
R:
	eI = m.G22
	cg = base.B2i32(o == eI)
aO:
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	if cg == 0 {
		goto T
	}
	eJ = m.Env.PyObject_IsSubclass(m, d, f)
	a = m.M
	switch eJ + 1 {
	case 0:
		i = c
		j = d
		k = t
		l = a3
		goto a
	case 1:
		goto T
	default:
	}
aP:
	eQ = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[45])))
	eR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cx == 0 {
		goto aQ
	}
	eS = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, d, cw)
	a = m.M
	a6 = eS
aR:
	if a6 != 0 {
		goto aS
	}
	i = c
	j = d
	k = t
	l = 148
	goto a
aL:
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b5 + 1
aT:
	b6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b6 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b6 + 1
aU:
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	b9 = b + 64
	X = a1
	ca = 2
	L = a2
	goto aM
aN:
	cf = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= cf {
		cg = cf
		goto aO
	}
	P = c
	H = o
	Q = h
	R = f
	af = 147
	goto f
V:
	eU = m.Env.PyObject_IsInstance(m, n, h)
	a = m.M
	switch eU + 1 {
	case 0:
		i = c
		j = n
		k = t
		l = 149
		goto a
	case 1:
		g = n
		goto W
	default:
	}
	eV = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[46])))
	eW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if cB == 0 {
		goto aV
	}
	eX = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, n, cA)
	a = m.M
	a7 = eX
aW:
	if a7 != 0 {
		goto aX
	}
	i = c
	j = n
	k = t
	l = 150
	goto a
T:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
aY:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eL = m.G27
	if eK == eL {
		goto aZ
	}
	aC = b + 68
	w = 0
	z = c
	aD = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	p = Fn4077(m, z, aC, aD)
	a = m.M
	if w == 0 {
		goto z
	}
	co = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < co {
		goto z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cp
	if cp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cq {
		goto X
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cr
	if cr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	if p != 0 {
		goto a0
	}
	i = c
	j = d
	k = 0
	l = a3
	goto a
aZ:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ck {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck + 1
a1:
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cl + 1
a2:
	a4 = 2
	a5 = b + 64
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		aC = a5
		w = Z
		z = Y
		aD = a4
		goto y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		aC = a5
		w = Z
		z = Y
		aD = a4
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aC = a5
	w = Z
	z = Y
	aD = a4
	goto y
a0:
	eM = m.G22
	if p == eM {
		goto Y
	}
	eN = m.G21
	if p == eN {
		goto Y
	}
	eO = m.G5
	if p != eO {
		goto a3
	}
Y:
	eP = m.G22
	ct = base.B2i32(p == eP)
a4:
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cu {
		goto Z
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cv
	if cv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	if ct == 0 {
		n = d
		goto V
	}
	goto aP
a3:
	cs = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= cs {
		ct = cs
		goto a4
	}
	P = c
	H = p
	Q = h
	R = f
	af = 147
	goto f
aQ:
	eT = m.Env.PyObject_GetAttr(m, d, cw)
	a = m.M
	a6 = eT
	goto aR
aS:
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	n = a6
	goto V
W:
	cE = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[42])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[47])))
	e0 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eZ, a8, e0)
	a = m.M
	if aa == 0 {
		goto a5
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cF {
		q = aa
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cF + 1
	q = aa
ab:
	e4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e5 = m.G27
	if e4 != e5 {
		goto a6
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)+8))
	A = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cI {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cI + 1
a7:
	cJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cJ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cJ + 1
a8:
	cK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cK {
		goto ac
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cL
	if cL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	e6 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[48])))
	if cM == 0 {
		goto a9
	}
	B = cM
	cO = b + 64
	cP = 2
	ab = N
	ac = A
ba:
	cQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cQ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ + 1
bb:
	O = m.Env.PyObject_Vectorcall(m, ab, cO, cP, B)
	a = m.M
	if ac == 0 {
		goto A
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cR {
		goto A
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cS
	if cS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cT {
		goto ad
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cU
	if cU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	cV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cV {
		goto ae
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cW
	if cW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ae:
	if O != 0 {
		goto bc
	}
	i = c
	j = g
	k = t
	l = 151
	goto a
aV:
	eY = m.Env.PyObject_GetAttr(m, n, cA)
	a = m.M
	a7 = eY
	goto aW
aX:
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto af
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cD
	if cD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	g = a7
	goto W
a5:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto ag
	}
	e1 = m.G13
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, cG, e2)
	a = m.M
	if e3 != 0 {
		goto bd
	}
	i = c
	j = g
	k = t
	l = 151
	goto a
ag:
	cH = Fn4058(m, a8)
	a = m.M
	if cH != 0 {
		q = cH
		goto ab
	}
	i = c
	j = g
	k = t
	l = 151
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
be:
	be = g
	aH = x
	bf = O
	bg = 153
	bh = u
	goto aI
a9:
	bc = 0
	bd = 151
	de = *(*int32)(unsafe.Add(a, uint32(A)))
	if de <= 1073741823 {
		goto bf
	}
	D = g
	E = bc
	F = bd
	G = N
	goto c
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	e7 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[48])))
	if cN == a9 {
		goto aK
	}
	B = cN
	cO = b + 68
	cP = -2147483647
	ab = q
	ac = a9
	goto ba
bc:
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cX + 1
bg:
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e9 = m.G27
	if e8 == e9 {
		goto bh
	}
	x = e
	aE = b + 64 | 4
	u = 0
	aF = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	fa = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[49])))
	if C == 0 {
		goto be
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c2 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = c2 + 1
bi:
	aG = m.Env.PyObject_Vectorcall(m, x, aE, aF, C)
	a = m.M
	if u == 0 {
		goto C
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c3 {
		goto C
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c4
	if c4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	c5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c5 {
		goto ah
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c6
	if c6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		goto ai
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c8
	if c8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ai:
	if aG != 0 {
		goto bj
	}
	dl = c
	dm = g
	dn = 153
	do = h
	dp = f
	dq = O
	goto aC
bh:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cY {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cY + 1
bk:
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cZ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cZ + 1
bl:
	ba = 2
	bb = b + 64
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		x = ad
		aE = bb
		u = ae
		aF = ba
		goto B
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c1
	if c1 != 0 {
		x = ad
		aE = bb
		u = ae
		aF = ba
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	x = ad
	aE = bb
	u = ae
	aF = ba
	goto B
bj:
	c9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c9 {
		goto aj
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = da
	if da != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aj:
	db = m.G5
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if !(dc <= 1073741823) {
		ah = c
		ai = g
		aj = h
		ak = f
		al = db
		am = O
		goto g
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = dc + 1
	ah = c
	ai = g
	aj = h
	ak = f
	al = dd
	am = O
	goto g
bf:
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = df
	if df != 0 {
		D = g
		E = bc
		F = bd
		G = N
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	D = g
	E = bc
	F = bd
	G = N
	goto c
}
func Fn5297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, en, b, aV, aW, aX, bz, aY, bA, aZ, bB, a0, bC, eo, ep, bD int32
	var eq, bE, er, bF, F, es, a1, et, a2, eu, a3, ev, a4, bG, a5, bH int32
	var a6, bI, a7, bJ, ew, bK, ex, bL, au, ey, ez, eA, o, eB, c, eC int32
	var G, bM, eD, eE, d, bN, bO, bP, bQ, eF, eG, bR, bS, av, bT, eH int32
	var bU, a8, bV, bW, W, eI, eJ, eK, eL, bX, bY, eM, eN, eO, aw, bZ int32
	var a9, b0, b1, b2, ba, X, Y, b3, b4, e, b5, b6, eP, bb, s, Z int32
	var b7, eQ, eR, aa, b8, b9, ca, cb, cc, h, i, cd, eS, bc, eT, ab int32
	var ce, cf, eU, eV, eW, cg, l, eX, ch, eY, ci, eZ, e0, f, H, cj int32
	var ck, cl, bd, e1, e2, j, cm, cn, co, e3, e4, e5, e6, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, be, cy, cz, cA, bf, p, e7, cB, e8, cC int32
	var e9, fa, g, bg, bh, cD, fb, bi, fc, ac, cE, cF, fd, fe, ff, cG int32
	var k, fg, cH, fh, cI, fi, fj, I, cJ, fk, fl, bj, bk, cK, cL, cM int32
	var cN, ad, cO, cP, J, q, cQ, cR, cS, cT, cU, cV, cW, fm, cX, fn int32
	var cY, fo, fp, r, cZ, c0, fq, c1, fr, c2, fs, ft, t, fu, fv, bl int32
	var bm, c3, c4, c5, c6, c7, K, c8, u, fw, v, c9, da, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, w, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, ae, af, ag, ah, ai, dA, dB, dC, fx int32
	var dD, dE, fy, fz, fA, x, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var L, N, O, P, Q, R, S, T, U, V, dF, dG, aj, ak, al, am int32
	var an, ao, ap, aq, y, dH, dI, ax, ay, az, aA, aB, aC, aD, aE, dJ int32
	var dK, z, A, B, ar, as, aF, C, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, bx, aG, aH, aI, dU, dV, D, E, dW, dX, dY, dZ, d0, n, aJ int32
	var d1, d2, aK, d3, d4, aL, d5, d6, aM, d7, d8, aN, d9, ea, aO, aP int32
	var fB, fC, fD, aQ, eb, ec, aR, ed, ee, aS, ef, eg, aT, eh, ei, aU int32
	var ej, ek, el, at int32
	var em, fE, fF, fG int64
	_, _, _, _, _ = eA, eL, eO, fA, fD
	by = 0
	en = m.G0
	b = en - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	em = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = em
	aV = m.G1
	fE = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fG
	if l3 == by {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto i
	}
	if aW == 0 {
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
		goto G
	case 4:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au + 83498
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au + 27185
	ey = m.G10
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, au+122245, b+48)
	a = m.M
d:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR == 0 {
		goto j
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ed {
		goto j
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ee
	if ee != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
j:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aS == 0 {
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ef {
		goto k
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eg
	if eg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
k:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aT == 0 {
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eh {
		goto l
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ei
	if ei != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
l:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aU == 0 {
		goto m
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ej {
		goto m
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ek
	if ek != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
m:
	el = m.G1
	Fn4944(m, el+83447, 1281, el+3579)
	a = m.M
	at = 0
e:
	m.G0 = b + 176
	return at
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ == 0 {
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eb {
		goto d
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ec
	if ec != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP + 83498
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP + 27185
	fB = m.G10
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, aP+122245, b+80)
	a = m.M
	goto i
a:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bM + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eC
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = G
	d = m.Env.PyObject_VectorcallMethod(m, eE, b+144, int32(-2147483644), int32(0))
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bN {
		goto H
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bO
	if bO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	if d != 0 {
		goto ar
	}
	bP = m.G1
	Fn4944(m, bP+83447, 1290, bP+3579)
	a = m.M
	n = 0
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ == 0 {
		goto n
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d1 {
		goto n
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d2
	if d2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aK == 0 {
		goto o
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d3 {
		goto o
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d4
	if d4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
o:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		goto p
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d5 {
		goto p
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d6
	if d6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
p:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aM == 0 {
		goto q
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d7 {
		goto q
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8
	if d8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
q:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aN == 0 {
		at = n
		goto e
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d9 {
		at = n
		goto e
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ea
	if ea != 0 {
		at = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	at = n
	goto e
C:
	if l2 != 4 {
		goto ap
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bG + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bH {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bH + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bI + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bJ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bJ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a7
	ew = m.G22
	bK = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < bK {
		goto aw
	}
	ex = m.G22
	*(*int32)(unsafe.Add(a, uint32(ex))) = bK + 1
aw:
	bL = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
	o = bL
	goto a
D:
	eo = m.G1
	ep = Fn5146(m, l3, l1+l2<<2, b+144, b+112, l2, aW, eo+83498)
	a = m.M
	if ep < 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bD != 0 {
		F = bD
		goto ax
	}
	eq = m.G22
	bE = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < bE {
		goto ay
	}
	er = m.G22
	*(*int32)(unsafe.Add(a, uint32(er))) = bE + 1
ay:
	bF = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
	F = bF
ax:
	if 3 < uint32(l2) {
		o = F
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if es != 0 {
		goto az
	}
	aO = l2
	goto f
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bC {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bC + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	goto D
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bB {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bB + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	goto E
G:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bA {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bA + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
	goto F
ao:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bz {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bz + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	goto G
az:
	a1 = l2 + 1
	if a1 == 4 {
		o = F
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(b+112+a1<<2)))
	if et == 0 {
		aO = a1
		goto f
	}
	a2 = l2 + 2
	if a2 == 4 {
		o = F
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b+112+a2<<2)))
	if eu == 0 {
		aO = a2
		goto f
	}
	a3 = l2 + 3
	if a3 == 4 {
		o = F
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b+112+a3<<2)))
	if ev == 0 {
		aO = a3
		goto f
	}
	o = F
	goto a
ar:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eF = m.G29
	if bQ == eF {
		goto aE
	}
	eG = m.G28
	if bQ != eG {
		goto aF
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bR != 2 {
		W = bR
		goto I
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bT {
		bU = bS
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bT + 1
	eH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bU = eH
aG:
	a8 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if bV <= 1073741823 {
		b1 = bV
		b2 = av
		ba = a8
		goto J
	}
	X = av
	Y = a8
K:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		h = X
		i = Y
		goto g
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 == 0 {
		ca = d
		cb = X
		cc = Y
		goto L
	}
	h = X
	i = Y
g:
	cd = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[54])))
	bc = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[55])))
	eT = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eS, bc, eT)
	a = m.M
	if ab == 0 {
		goto aH
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ce {
		l = ab
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce + 1
	l = ab
M:
	eX = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[56])))
	eY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if ci == 0 {
		goto aI
	}
	eZ = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, l, ch)
	a = m.M
	f = eZ
aJ:
	if f != 0 {
		goto aK
	}
	H = 0
	L = H
	N = l
	O = H
	P = H
	Q = H
	R = h
	S = i
	T = 1291
	U = H
	V = H
r:
	dF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dF {
		aj = L
		ak = O
		al = P
		am = Q
		an = R
		ao = S
		ap = T
		aq = U
		y = V
		goto s
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dG
	if dG != 0 {
		aj = L
		ak = O
		al = P
		am = Q
		an = R
		ao = S
		ap = T
		aq = U
		y = V
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	aj = L
	ak = O
	al = P
	am = Q
	an = R
	ao = S
	ap = T
	aq = U
	y = V
s:
	if y == 0 {
		goto t
	}
	dH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dH {
		goto t
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dI
	if dI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	if am == 0 {
		z = aj
		A = ak
		B = al
		ar = an
		as = ao
		aF = ap
		C = aq
		goto u
	}
	ax = aj
	ay = ak
	az = al
	aA = am
	aB = an
	aC = ao
	aD = ap
	aE = aq
aL:
	dJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dJ {
		z = ax
		A = ay
		B = az
		ar = aB
		as = aC
		aF = aD
		C = aE
		goto u
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dK
	if dK != 0 {
		z = ax
		A = ay
		B = az
		ar = aB
		as = aC
		aF = aD
		C = aE
		goto u
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	z = ax
	A = ay
	B = az
	ar = aB
	as = aC
	aF = aD
	C = aE
u:
	if z == 0 {
		goto v
	}
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dL {
		goto v
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dM
	if dM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if B == 0 {
		goto w
	}
	dN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dN {
		goto w
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dO
	if dO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if A == 0 {
		goto x
	}
	dP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dP {
		goto x
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dQ
	if dQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if C == 0 {
		goto y
	}
	dR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dR {
		goto y
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dS
	if dS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	dT = m.G1
	Fn4944(m, dT+83447, aF, dT+3579)
	a = m.M
	bx = 0
	if ar == bx {
		D = bx
		E = as
		goto z
	}
	aG = bx
	aH = ar
	aI = as
aM:
	dU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dU {
		D = aG
		E = aI
		goto z
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dV
	if dV != 0 {
		D = aG
		E = aI
		goto z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	D = aG
	E = aI
z:
	if E == 0 {
		n = D
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dW {
		n = D
		goto b
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dX
	if dX != 0 {
		n = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	n = D
	goto b
h:
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dY {
		goto N
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dZ
	if dZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	d0 = m.G1
	Fn4944(m, d0+83447, 1290, d0+3579)
	a = m.M
	n = 0
	goto b
O:
	if bo == 0 {
		aj = bn
		ak = bp
		al = bq
		am = br
		an = bs
		ao = bt
		ap = bu
		aq = bv
		y = bw
		goto s
	}
	L = bn
	N = bo
	O = bp
	P = bq
	Q = br
	R = bs
	S = bt
	T = bu
	U = bv
	V = bw
	goto r
P:
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dB {
		goto Q
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dC
	if dC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	fx = Fn5162(m)
	a = m.M
	if fx != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dA
	dD = m.G1
	if s != 0 {
		goto aO
	}
	dE = 27185
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dD + dE
	fy = m.G17
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_Format(m, fz, dD+52540, b+32)
	a = m.M
aN:
	x = 0
	bn = x
	bo = s
	bp = x
	bq = x
	br = x
	bs = 0
	bt = x
	bu = 1290
	bv = x
	bw = x
	goto O
L:
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	h = cb
	i = cc
	goto g
aF:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e == 0 {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto R
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(eP)+112))
	s = m.T0[bb].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if s != 0 {
		goto aQ
	}
	dA = 0
	goto P
J:
	*(*int32)(unsafe.Add(a, uint32(ba))) = b1 + 1
	X = b2
	Y = ba
	goto K
aR:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bZ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bZ + 1
aS:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741824 <= b0 {
		X = aw
		Y = a9
		goto K
	}
	b1 = b0
	b2 = aw
	ba = a9
	goto J
I:
	if W < 3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eI = m.G1
	eJ = m.G17
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, eI+122329, b)
	a = m.M
	goto h
aE:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bW == 2 {
		goto aR
	}
	W = bW
	goto I
aT:
	if W < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	bX = m.G1
	if W == 1 {
		goto aU
	}
	bY = 27185
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bX + bY
	eM = m.G17
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, bX+52540, b+16)
	a = m.M
	goto h
aU:
	bY = 122704
	goto aV
aQ:
	Z = m.T0[bb].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if Z == 0 {
		dA = 1
		goto P
	}
	b7 = 0
	eQ = m.T0[bb].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	eR = Fn5165(m, eQ, 2)
	a = m.M
	if !(b7 <= eR) {
		aa = 0
		L = b7
		N = s
		O = aa
		P = aa
		Q = e
		R = aa
		S = aa
		T = 1290
		U = aa
		V = Z
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		h = s
		i = Z
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		h = s
		i = Z
		goto g
	}
	ca = e
	cb = s
	cc = Z
	goto L
c:
	L = ae
	N = p
	O = af
	P = ag
	Q = f
	R = h
	S = i
	T = ah
	U = ai
	V = 0
	goto r
S:
	dz = 0
	ae = g
	af = dz
	ag = bg
	ah = 1295
	ai = dz
	goto c
T:
	aG = dy
	aH = h
	aI = i
	goto aM
U:
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cw {
		goto V
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cx
	if cx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	if cv != 0 {
		goto aW
	}
	be = m.G21
	cy = *(*int32)(unsafe.Add(a, uint32(be)))
	if cy < 1073741824 {
		cA = cy
		bf = be
		goto W
	}
	p = be
X:
	e7 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[58])))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if cC == 0 {
		goto aX
	}
	e9 = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, c, cB)
	a = m.M
	g = e9
aY:
	bg = 0
	if g != 0 {
		goto aZ
	}
	bh = 0
	ae = bh
	af = bh
	ag = bg
	ah = 1294
	ai = bh
	goto c
Y:
	cu = m.G1
	Fn4944(m, cu+83447, 1291, cu+3579)
	a = m.M
	dy = 0
	goto T
aH:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto a0
	}
	eU = m.G13
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cf, eV)
	a = m.M
	if eW == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	cg = Fn4947(m, bc)
	a = m.M
	if cg == 0 {
		goto Y
	}
	l = cg
	goto M
aI:
	e0 = m.Env.PyObject_GetAttr(m, l, ch)
	a = m.M
	f = e0
	goto aJ
aK:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto Z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cl + 1
a1:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bd
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	j = m.Env.PyObject_VectorcallMethod(m, e2, b+144, int32(-2147483647), bd)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto aa
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if j != 0 {
		goto a2
	}
	co = 0
	cr = co
	cs = bd
	ct = co
a3:
	ax = cr
	ay = cs
	az = ct
	aA = f
	aB = h
	aC = i
	aD = 1293
	aE = 0
	goto aL
a2:
	e3 = m.G22
	if j == e3 {
		goto ab
	}
	e4 = m.G21
	if j == e4 {
		goto ab
	}
	e5 = m.G5
	if j != e5 {
		goto a4
	}
ab:
	e6 = m.G22
	cv = base.B2i32(j == e6)
	goto U
a4:
	cp = 0
	cq = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if cp <= cq {
		cv = cq
		goto U
	}
	cr = j
	cs = 0
	ct = cp
	goto a3
W:
	*(*int32)(unsafe.Add(a, uint32(bf))) = cA + 1
	p = bf
	goto X
aW:
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cz {
		p = o
		goto X
	}
	cA = cz
	bf = o
	goto W
aX:
	fa = m.Env.PyObject_GetAttr(m, c, cB)
	a = m.M
	g = fa
	goto aY
aZ:
	cD = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[54])))
	bi = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[59])))
	fc = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fb, bi, fc)
	a = m.M
	if ac == 0 {
		goto a5
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cE {
		k = ac
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cE + 1
	k = ac
ac:
	fg = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[60])))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if cI == 0 {
		goto a6
	}
	fi = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, c, cH)
	a = m.M
	I = fi
a7:
	cJ = 1295
	if I != 0 {
		goto a8
	}
	ae = g
	af = k
	ag = bg
	ah = cJ
	ai = 0
	goto c
a5:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto a9
	}
	fd = m.G13
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, cF, fe)
	a = m.M
	if ff == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	cG = Fn4947(m, bi)
	a = m.M
	if cG == 0 {
		goto S
	}
	k = cG
	goto ac
a6:
	fj = m.Env.PyObject_GetAttr(m, c, cH)
	a = m.M
	I = fj
	goto a7
a8:
	fk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fl = m.G27
	if fk == fl {
		goto ba
	}
	ad = k
	cO = b + 148
	cP = -2147483647
	J = 0
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = J
	q = Fn4931(m, ad, cO, cP)
	a = m.M
	if J == 0 {
		goto A
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	cS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cS {
		goto ad
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cT
	if cT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	cU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cU {
		goto ae
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cV
	if cV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ae:
	cW = 0
	if q != 0 {
		goto bc
	}
	cZ = 0
	c0 = cJ
bd:
	ae = g
	af = 0
	ag = cZ
	ah = c0
	ai = cW
	goto c
ba:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cK + 1
be:
	cL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cL {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cL + 1
bf:
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cM {
		goto af
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cN
	if cN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	ad = bj
	cO = b + 144
	cP = 2
	J = bk
	goto bb
bg:
	fq = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[61])))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if c2 == 0 {
		goto bh
	}
	fs = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, c, c1)
	a = m.M
	t = fs
bi:
	if t != 0 {
		goto bj
	}
	ae = g
	af = r
	ag = q
	ah = 1297
	ai = cW
	goto c
bc:
	fm = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[62])))
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if cY == 0 {
		goto bk
	}
	fo = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, c, cX)
	a = m.M
	r = fo
bl:
	if r != 0 {
		goto bg
	}
	cZ = q
	c0 = 1296
	goto bd
bk:
	fp = m.Env.PyObject_GetAttr(m, c, cX)
	a = m.M
	r = fp
	goto bl
bh:
	ft = m.Env.PyObject_GetAttr(m, c, c1)
	a = m.M
	t = ft
	goto bi
bj:
	fu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fv = m.G27
	if fu == fv {
		goto bm
	}
	c7 = b + 144 | 4
	K = f
	c8 = -2147483647
	u = 0
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	fw = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[63])))
	if v != 0 {
		goto bo
	}
	dr = g
	ds = p
	dt = r
	du = q
	dv = K
	dw = t
	dx = u
bp:
	bn = dr
	bo = ds
	bp = dt
	bq = du
	br = dv
	bs = h
	bt = i
	bu = 1291
	bv = dw
	bw = dx
	goto O
bm:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c3 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c3 + 1
bq:
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c4 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c4 + 1
br:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c5 {
		goto ag
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c6
	if c6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	c7 = b + 144
	K = bl
	c8 = 2
	u = bm
	goto bn
bo:
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c9 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = c9 + 1
bs:
	da = m.Env.PyObject_Vectorcall(m, K, c7, c8, v)
	a = m.M
	if u == 0 {
		goto B
	}
	db = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < db {
		goto B
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dc
	if dc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		goto ah
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = de
	if de != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	df = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < df {
		goto ai
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dg
	if dg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	dh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dh {
		goto aj
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = di
	if di != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dj {
		goto ak
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dk
	if dk != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dl {
		goto al
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dm
	if dm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
al:
	dn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dn {
		goto am
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = do
	if do != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dp {
		goto an
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dq
	if dq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
an:
	if da != 0 {
		dy = da
		goto T
	}
	w = 0
	dr = w
	ds = w
	dt = w
	du = w
	dv = w
	dw = w
	dx = w
	goto bp
aO:
	dE = 122704
	goto aP
}
func Fn5363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dB, b, aV, d, dC, as, dD, N, aW, aX, dE, dF, dG, aY, r, dH int32
	var dI, at, au, aZ, a0, a1, a2, O, a3, A, a4, e, a5, a6, a7, a8 int32
	var P, av, dJ, dK, dL, dM, aw, a9, ba, bb, bc, aj, bd, dN, dO, dP int32
	var be, dQ, f, ax, ak, dR, bf, dS, bg, dT, dU, j, bh, bi, bj, bk int32
	var dV, dW, dX, dY, h, bl, bm, dZ, d0, d1, ay, az, bn, bo, bp, bq int32
	var B, Q, br, bs, d2, R, bt, bu, bv, bw, bx, d3, d4, aA, aB, by int32
	var bz, bA, bB, C, bC, bD, S, bE, bF, bG, bH, bI, bJ, bK, bL, d5 int32
	var aC, d6, T, bM, bN, d7, d8, d9, bO, s, ea, eb, aD, aE, bP, bQ int32
	var bR, bS, D, bT, U, bU, c, bV, bW, bX, bY, E, ec, bZ, ed, ee int32
	var k, b0, ef, eg, eh, ei, b1, b2, ej, ek, b3, aF, b4, b5, b6, el int32
	var b7, em, b8, en, eo, y, b9, ep, eq, er, es, ca, et, eu, cb, al int32
	var cc, cd, ev, ew, ce, ex, cf, ey, i, cg, ez, aG, eA, V, ch, ci int32
	var eB, eC, eD, cj, t, eE, ck, cl, cm, aH, F, eF, eG, aI, aJ, cn int32
	var co, cp, cq, G, cr, W, cs, w, ct, cu, cv, cw, cx, cy, eH, cz int32
	var eI, aK, eJ, X, cA, cB, eK, eL, eM, cC, g, am, cD, eN, eO, eP int32
	var eQ, cE, eR, cF, eS, eT, H, eU, eV, aL, aM, cG, cH, cI, cJ, cK int32
	var Y, I, cL, Z, cM, cN, cO, cP, cQ, cR, cS, z, cT, eW, eX, eY int32
	var cU, eZ, e0, an, cV, cW, cX, cY, ao, ap, cZ, e1, e2, e3, c0, e4 int32
	var x, e5, e6, aN, aO, c1, c2, c3, c4, aa, c5, J, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, e7, e8, e9, K, L, dg, dh, di, dj, ab int32
	var aq, dk, dl, dm, fa, fb, fc, dn, fd, aP, do, fe, ff, ac, ar, dp int32
	var dq, aQ, aR, u, v, aS, aT, aU, dr, l, n, o, p, q, ds, ad int32
	var ae, af, ag, ah, dt, du, dv, dw, dx, dy, dz, dA, ai int32
	_, _, _, _, _, _, _, _ = dP, eh, er, eP, eY, e3, e9, fc
	dB = m.G0
	b = dB - 128
	m.G0 = b
	aV = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[54])))
	as = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[64])))
	dD = *(*int32)(unsafe.Add(a, uint32(as)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dC, as, dD)
	a = m.M
	if N == 0 {
		goto am
	}
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		r = N
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
	r = N
v:
	dH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dI = m.G27
	if dH == dI {
		goto an
	}
	O = r
	a3 = b + 120
	A = 0
	a4 = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	e = Fn4931(m, O, a3, a4)
	a = m.M
	if A == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	a7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	P = 0
	av = 2358
	if e == P {
		u = P
		v = av
		goto b
	}
	dJ = m.G22
	if e == dJ {
		goto x
	}
	dK = m.G21
	if e == dK {
		goto x
	}
	dL = m.G5
	if e != dL {
		goto ap
	}
x:
	dM = m.G22
	ba = base.B2i32(e == dM)
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto y
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if ba == 0 {
		goto ar
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aj != 0 {
		goto as
	}
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd + 77293
	dN = m.G11
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, bd+61685, b+96)
	a = m.M
	u = P
	v = 2359
b:
	aS = u
	aT = 0
	aU = v
z:
	dr = 0
	l = aS
	n = dr
	o = aT
	p = dr
	q = aU
a:
	ds = m.G1
	Fn4944(m, ds+41793, q, ds+3579)
	a = m.M
	ad = l
	ae = 0
	af = n
	ag = o
	ah = p
at:
	if af == 0 {
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dt {
		goto g
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = du
	if du != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
g:
	if ah == 0 {
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dv {
		goto h
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dw
	if dw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
h:
	if ag == 0 {
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dx {
		goto i
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dy
	if dy != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
i:
	if ad == 0 {
		ai = ae
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dz {
		ai = ae
		goto c
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dA
	if dA != 0 {
		ai = ae
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ai = ae
c:
	m.G0 = b + 128
	return ai
A:
	u = 0
	v = 2358
	goto b
am:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto au
	}
	dE = m.G13
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_GivenExceptionMatches(m, aX, dF)
	a = m.M
	if dG == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aY = Fn4947(m, as)
	a = m.M
	if aY == 0 {
		goto A
	}
	r = aY
	goto v
an:
	at = *(*int32)(unsafe.Add(a, uint32(r)+8))
	au = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aZ + 1
av:
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
aw:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	O = at
	a3 = b + 116
	A = au
	a4 = 2
	goto ao
j:
	u = aR
	v = 2361
	goto b
k:
	l = aQ
	n = c
	o = 0
	p = i
	q = 2372
	goto a
l:
	l = 0
	n = c
	o = w
	p = i
	q = 2374
	goto a
C:
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		goto D
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dq
	if dq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	l = 0
	n = c
	o = w
	p = i
	q = 2374
	goto a
E:
	l = ao
	n = c
	o = w
	p = i
	q = 2377
	goto a
F:
	aS = 0
	aT = aw
	aU = av
	goto z
d:
	l = E
	n = ac
	o = 0
	p = ac
	q = ar
	goto a
ax:
	dm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dm + 61014
	fa = m.G11
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, dm+61685, b+16)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(k)))
	fd = m.G5
	aP = 2366
	if 1073741823 < dn {
		ac = fd
		ar = aP
		goto d
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = do
	fe = m.G5
	if do != 0 {
		ac = fe
		ar = aP
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ff = m.G5
	ac = ff
	ar = aP
	goto d
m:
	if f == 0 {
		goto n
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		goto n
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dh
	if dh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if L == 0 {
		goto o
	}
	di = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < di {
		goto o
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dj
	if dj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	ab = 0
	aq = 2359
	if K == ab {
		u = ab
		v = aq
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dk {
		u = ab
		v = aq
		goto b
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dl
	if dl != 0 {
		u = ab
		v = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	u = ab
	v = aq
	goto b
G:
	df = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = df + 56383
	e7 = m.G11
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, df+61685, b+112)
	a = m.M
	K = de
	L = ax
	goto m
ay:
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto F
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	if dd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aS = 0
	aT = aw
	aU = av
	goto z
ap:
	aw = 0
	a9 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a9 < aw {
		goto ay
	}
	ba = a9
	goto aq
ar:
	bL = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[54])))
	aC = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[65])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aC, d6)
	a = m.M
	if T == 0 {
		goto az
	}
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bM {
		s = T
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bM + 1
	s = T
H:
	ea = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eb = m.G27
	if ea == eb {
		goto aA
	}
	D = 0
	bT = b + 120
	U = s
	bU = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	c = Fn4931(m, U, bT, bU)
	a = m.M
	if D == 0 {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bV {
		goto p
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bW
	if bW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto I
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bY
	if bY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
I:
	E = 0
	if c == E {
		aR = E
		goto j
	}
	ec = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < bZ {
		goto aC
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = bZ + 1
aC:
	ee = m.G5
	if c != ee {
		goto J
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k != 0 {
		goto aD
	}
	b0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b0 + 56383
	ef = m.G11
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, b0+61685, b)
	a = m.M
	ei = m.G5
	ac = ei
	ar = 2366
	goto d
as:
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < be {
		f = aj
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = be + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = dQ
aE:
	ax = 0
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ak == ax {
		de = ax
		goto G
	}
	dR = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[66])))
	dS = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bg == 0 {
		goto aF
	}
	dT = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, ak, bf)
	a = m.M
	j = dT
aG:
	if j == 0 {
		goto K
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+52))
	bj = *(*int32)(unsafe.Add(a, uint32(bh)+56))
	if bj == 0 {
		goto L
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if bk == 0 {
		goto L
	}
	dV = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, j, l1)
	a = m.M
	h = dV
M:
	if h != 0 {
		goto aH
	}
	K = 0
	L = j
	goto m
aF:
	dU = m.Env.PyObject_GetAttr(m, ak, bf)
	a = m.M
	j = dU
	goto aG
aI:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d4 = m.G27
	if d3 == d4 {
		goto aJ
	}
	C = 0
	bC = -2147483647
	bD = b + 120
	S = f
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	bE = Fn4931(m, S, bD, bC)
	a = m.M
	if C == 0 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bJ {
		goto O
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bK
	if bK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
O:
	if bE != 0 {
		ai = bE
		goto c
	}
	u = 0
	v = 2359
	goto b
K:
	bx = 0
	K = bx
	L = bx
	goto m
L:
	if bi == 0 {
		goto aL
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if dW != 0 {
		dX = Fn4948(m, j, l1)
		a = m.M
		h = dX
		goto M
	}
aL:
	dY = Fn4949(m, j, l1)
	a = m.M
	h = dY
	goto M
aH:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto P
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dZ == 0 {
		de = h
		goto G
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d1 = m.G27
	if d0 == d1 {
		goto aM
	}
	B = 0
	Q = h
	br = b + 120
	bs = -2147483646
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d2
	R = Fn4931(m, Q, br, bs)
	a = m.M
	if B == 0 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bv {
		goto Q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bw
	if bw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	if R != 0 {
		goto aI
	}
	goto K
aM:
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bn {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bn + 1
aO:
	bo = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bo {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bo + 1
aP:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto R
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	B = az
	Q = ay
	br = b + 116
	bs = 3
	goto aN
aJ:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < by {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = by + 1
aQ:
	bz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bz {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bz + 1
aR:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto S
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	C = aB
	bC = 2
	bD = b + 116
	S = aA
	goto aK
az:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aS
	}
	d7 = m.G13
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bN, d8)
	a = m.M
	if d9 == 0 {
		aR = P
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bO = Fn4947(m, aC)
	a = m.M
	if bO == 0 {
		aR = P
		goto j
	}
	s = bO
	goto H
aA:
	aD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bP {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bP + 1
aT:
	bQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bQ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bQ + 1
aU:
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto T
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	D = aE
	bT = b + 116
	U = aD
	bU = 2
	goto aB
e:
	cg = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[54])))
	aG = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[67])))
	eA = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aG, eA)
	a = m.M
	if V == 0 {
		goto aV
	}
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ch {
		t = V
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ch + 1
	t = V
U:
	eE = m.G5
	if c == eE {
		goto aW
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if ck < 1073741824 {
		cm = ck
		aH = c
		goto V
	}
	F = c
W:
	eF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eG = m.G27
	if eF == eG {
		goto aX
	}
	G = 0
	cr = b + 120
	W = t
	cs = -2147483647
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	w = Fn4931(m, W, cr, cs)
	a = m.M
	if G == 0 {
		goto s
	}
	ct = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ct {
		goto s
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cu
	if cu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	cx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cx {
		goto Y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cy
	if cy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	if w != 0 {
		goto aZ
	}
	aQ = 0
	goto k
J:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y != 0 {
		goto a0
	}
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b9 + 56383
	ep = m.G11
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, b9+61685, b+32)
	a = m.M
	es = m.G5
	l = E
	n = c
	o = 0
	p = es
	q = 2369
	goto a
aD:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b1 + 1
a1:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b2 == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	b3 = 0
	aF = m.Env.PyObject_VectorcallMethod(m, ek, b+116, int32(-2147483645), b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto Z
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Z:
	b6 = m.G5
	if aF == 0 {
		l = 0
		n = b6
		o = b3
		p = b6
		q = 2366
		goto a
	}
	el = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < b7 {
		goto aa
	}
	em = m.G5
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = b8
	if b8 != 0 {
		goto aa
	}
	en = m.G5
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
aa:
	eo = m.G5
	if aF != eo {
		i = aF
		goto e
	}
	goto J
a0:
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ca {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ca + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	cb = 0
	al = m.Env.PyObject_VectorcallMethod(m, eu, b+116, int32(-2147483645), cb)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cc {
		goto ab
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cd
	if cd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	ev = m.G5
	if al == 0 {
		l = 0
		n = c
		o = cb
		p = ev
		q = 2369
		goto a
	}
	ew = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ce {
		i = al
		goto e
	}
	ex = m.G5
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = cf
	if cf != 0 {
		i = al
		goto e
	}
	ey = m.G5
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	i = al
	goto e
aV:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto a3
	}
	eB = m.G13
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, ci, eC)
	a = m.M
	if eD == 0 {
		aQ = E
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cj = Fn4947(m, aG)
	a = m.M
	if cj == 0 {
		aQ = E
		goto k
	}
	t = cj
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(aH))) = cm + 1
	F = aH
	goto W
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cl {
		F = l1
		goto W
	}
	cm = cl
	aH = l1
	goto V
aX:
	aI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cn {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cn + 1
a4:
	co = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < co {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = co + 1
a5:
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto ac
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cq
	if cq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	G = aJ
	cr = b + 116
	W = aI
	cs = 2
	goto aY
aZ:
	eH = m.G5
	if w != eH {
		goto a6
	}
	ao = 0
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ap != 0 {
		goto a7
	}
	cZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cZ + 77293
	e1 = m.G11
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, cZ+61685, b+48)
	a = m.M
	goto E
a6:
	cz = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[54])))
	aK = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[70])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eI, aK, eJ)
	a = m.M
	if X == 0 {
		goto a8
	}
	cA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cA {
		g = X
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cA + 1
	g = X
ae:
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if am != 0 {
		goto a9
	}
	cD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cD + 56383
	eN = m.G11
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, cD+61685, b+64)
	a = m.M
	goto C
a8:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto ba
	}
	eK = m.G13
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, cB, eL)
	a = m.M
	if eM == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cC = Fn4947(m, aK)
	a = m.M
	if cC == 0 {
		goto l
	}
	g = cC
	goto ae
a9:
	eQ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[71])))
	eR = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cF == 0 {
		goto bb
	}
	eS = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, am, cE)
	a = m.M
	H = eS
bc:
	if H == 0 {
		goto C
	}
	eU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eV = m.G27
	if eU == eV {
		goto bd
	}
	cK = b + 120
	Y = g
	I = 0
	cL = -2147483646
be:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	Z = Fn4931(m, Y, cK, cL)
	a = m.M
	if I == 0 {
		goto t
	}
	cM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cM {
		goto t
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cN
	if cN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	cO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cO {
		goto af
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cP
	if cP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
af:
	cQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cQ {
		goto ag
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cR
	if cR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	if Z == 0 {
		goto l
	}
	cS = m.G5
	if Z == cS {
		ao = cS
		goto ad
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z != 0 {
		goto bf
	}
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cT + 56383
	eW = m.G11
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, cT+61685, b+80)
	a = m.M
bg:
	l = Z
	n = c
	o = w
	p = i
	q = 2376
	goto a
bb:
	eT = m.Env.PyObject_GetAttr(m, am, cE)
	a = m.M
	H = eT
	goto bc
bd:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cG {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cG + 1
bh:
	cH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cH {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cH + 1
bi:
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
	cK = b + 116
	Y = aL
	I = aM
	cL = 3
	goto be
bj:
	cX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cX {
		goto ai
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cY
	if cY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ai:
	ao = Z
	goto ad
bf:
	cU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cU {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cU + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	an = m.Env.PyObject_VectorcallMethod(m, e0, b+116, int32(-2147483645), int32(0))
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cV {
		goto aj
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cW
	if cW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	if an != 0 {
		goto bj
	}
	goto bg
a7:
	c0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c0 {
		x = ap
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c0 + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = e4
bl:
	e5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e6 = m.G27
	if e5 == e6 {
		goto bm
	}
	aa = x
	c5 = b + 120
	J = 0
	c6 = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	c7 = Fn4931(m, aa, c5, c6)
	a = m.M
	if J == 0 {
		goto u
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c8 {
		goto u
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c9
	if c9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	da = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < da {
		goto ak
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = db
	if db != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ak:
	if c7 == 0 {
		goto E
	}
	ad = ao
	ae = c7
	af = c
	ag = w
	ah = i
	goto at
bm:
	aN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c1 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c1 + 1
bo:
	c2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c2 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = c2 + 1
bp:
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto al
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
al:
	aa = aN
	c5 = b + 116
	J = aO
	c6 = 2
	goto bn
}
func Fn5368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b5, eN, b, b6, aq, b7, bo, b8, bp, b9, bq, ca, eO, eP, br, cb int32
	var bs, cc, bt, cd, ar, eQ, eR, eS, eT, eU, ce, cf, bu, bv, eV, bw int32
	var bx, x, y, eW, eX, eY, eZ, cg, k, ch, F, z, ci, e0, by, e1 int32
	var G, cj, ck, e2, e3, e4, cl, l, e5, e6, bz, bA, cm, cn, co, cp int32
	var H, A, cq, cr, cs, B, ct, cu, cv, cw, n, e7, e8, cx, e9, cy int32
	var fa, fb, f, bB, cz, fc, fd, cA, cB, cC, cD, cE, as, bC, fe, cF int32
	var at, ff, bD, au, av, aw, cG, ax, g, I, d, c, o, fg, fh, cH int32
	var fi, bE, cI, bF, cJ, cK, bG, bH, cL, cM, fj, fk, fl, cN, cO, cP int32
	var fm, bI, fn, J, cQ, cR, fo, fp, fq, cS, p, fr, fs, bJ, bK, cT int32
	var cU, cV, cW, C, K, cX, cY, e, cZ, c0, c1, c2, c3, ft, fu, c4 int32
	var c5, ay, c6, fv, c7, bL, c8, c9, L, fw, fx, fy, fz, bM, da, db int32
	var dc, fA, fB, fC, az, dd, bN, de, df, bO, dg, N, O, dh, di, h int32
	var dj, dk, fD, bP, s, P, dl, fE, fF, bQ, dm, dn, do, dp, dq, i int32
	var j, dr, Q, ds, fG, fH, R, dt, du, dv, dw, dx, fI, bR, fJ, S int32
	var dy, dz, fK, fL, fM, dA, q, fN, fO, bS, bT, dB, dC, dD, dE, D int32
	var dF, t, dG, fP, u, dH, aA, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, fQ, dT, dU, fR, fS, fT, aB, bU, E, aC, dV, dW, dX, fU int32
	var fV, aD, dY, dZ, d0, d1, T, U, V, W, bV, X, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, ef, eg, Y, Z int32
	var aa, v, ab, ac, ad, ae, af, eh, ei, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, ej, ek, aW, aX, w, aY, aZ, a0, a1, el, em, a2, a3, a4, a5 int32
	var a6, a7, ag, a8, a9, ba, bb, bc, bd, be, bf, en, ah, bg, ai, r int32
	var aj, ak, al, am, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int32
	var bh, eA, eB, bi, eC, eD, bj, eE, eF, an, bk, fW, fX, fY, bl, eG int32
	var eH, bm, eI, eJ, bn, eK, eL, eM, ao, ap int32
	var fZ, f0 int64
	_, _, _, _, _ = eS, fz, fC, fT, fY
	b5 = 0
	eN = m.G0
	b = eN - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	b6 = m.G1
	fZ = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f0
	if l3 == b5 {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto H
	}
	b7 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aq
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 78321
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 27185
	eQ = m.G10
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, ar+122245, b+48)
	a = m.M
c:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bm == 0 {
		goto l
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eI {
		goto l
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eJ
	if eJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
l:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bn == 0 {
		goto m
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eK {
		goto m
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eL
	if eL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
m:
	eM = m.G1
	Fn4944(m, eM+78270, 2484, eM+3579)
	a = m.M
	ao = 0
	ap = b
d:
	m.G0 = ap + 144
	return ao
b:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bl == 0 {
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eG {
		goto c
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eH
	if eH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk + 78321
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk + 27185
	fW = m.G10
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, bk+122245, b+80)
	a = m.M
	goto b
at:
	an = y + 2
	goto a
au:
	an = y + 3
	goto a
av:
	an = l2 + bv
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ch {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ch + 1
aw:
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ci = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[54])))
	by = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[75])))
	e1 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, e0, by, e1)
	a = m.M
	if G == 0 {
		goto ax
	}
	cj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cj {
		l = G
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cj + 1
	l = G
K:
	e5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e6 = m.G27
	if e5 == e6 {
		goto ay
	}
	H = l
	A = 0
	cq = b + 132
	cr = -2147483648
az:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	B = Fn4931(m, H, cq, cr)
	a = m.M
	if A == cs {
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ct {
		goto n
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cu
	if cu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	cv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cv {
		goto L
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cw
	if cw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	if B == 0 {
		goto o
	}
	n = 0
	e7 = m.Env.PyObject_IsInstance(m, F, B)
	a = m.M
	switch e7 + 1 {
	case 0:
		a8 = n
		a9 = k
		ba = b
		bb = n
		bc = n
		bd = n
		be = B
		bf = 2489
		goto p
	case 1:
		X = k
		d2 = n
		d3 = n
		d4 = n
		d5 = n
		goto M
	default:
	}
	e8 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[76])))
	e9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if cy == 0 {
		goto aA
	}
	fa = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, F, cx)
	a = m.M
	f = fa
aB:
	if f != 0 {
		goto aC
	}
	bB = 0
	a8 = bB
	a9 = k
	ba = b
	bb = bB
	bc = bB
	bd = n
	be = B
	bf = 2490
p:
	en = m.G1
	Fn4944(m, en+78270, bf, en+3579)
	a = m.M
	ah = a8
	bg = a9
	ai = 0
	r = ba
	aj = bb
	ak = bc
	al = bd
	am = be
aD:
	if am == 0 {
		goto q
	}
	eo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eo {
		goto q
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ep
	if ep != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
q:
	if ah == 0 {
		goto r
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eq {
		goto r
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = er
	if er != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	if ak == 0 {
		goto s
	}
	es = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < es {
		goto s
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = et
	if et != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
s:
	if aj == 0 {
		goto t
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eu {
		goto t
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ev
	if ev != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	if al == 0 {
		goto u
	}
	ew = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ew {
		goto u
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ex
	if ex != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
u:
	ey = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ey {
		goto N
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ez
	if ez != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
N:
	bh = *(*int32)(unsafe.Add(a, uint32(r)+112))
	if bh == 0 {
		goto v
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eA {
		goto v
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eB
	if eB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(r)+116))
	if bi == 0 {
		goto w
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eC {
		goto w
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eD
	if eD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
w:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+120))
	if bj == 0 {
		ao = ai
		ap = r
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eE {
		ao = ai
		ap = r
		goto d
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eF
	if eF != 0 {
		ao = ai
		ap = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	ao = ai
	ap = r
	goto d
O:
	ce = 3
	cf = l2 & ce
	if cf == ce {
		bx = l2
		goto aE
	}
	bu = b + 112 + l2<<2
	bv = 0
aF:
	eV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if eV == 0 {
		goto av
	}
	bw = bv + 1
	if cf^bw != 3 {
		bu = bu + 4
		bv = bw
		goto aF
	}
	bx = l2 + bw
aE:
	if uint32(l2) < 3 {
		goto e
	}
	x = b + 112 + bx<<2
	y = bx
aG:
	eW = *(*int32)(unsafe.Add(a, uint32(x)))
	if eW == 0 {
		an = y
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if eX != 0 {
		goto aH
	}
	an = y + 1
	goto a
aq:
	eT = m.G1
	eU = Fn5146(m, l3, b7, b+128, b+112, l2, aq, eT+78321)
	a = m.M
	if eU < 0 {
		goto b
	}
	goto O
H:
	if l2 != 3 {
		goto as
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cb {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cb + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cc {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cc + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cd + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bt
	goto e
I:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ca {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ca + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	eO = m.G1
	eP = Fn5146(m, l3, b7, b+128, b+112, l2, aq, eO+78321)
	a = m.M
	if eP < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto O
J:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b9 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b9 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	goto I
ar:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b8 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b8 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	goto J
aH:
	eY = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if eY == 0 {
		goto at
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if eZ == 0 {
		goto au
	}
	cg = y + 4
	if cg != 3 {
		x = x + 16
		y = cg
		goto aG
	}
	goto e
o:
	ag = 0
	a8 = ag
	a9 = k
	ba = b
	bb = ag
	bc = ag
	bd = ag
	be = ag
	bf = 2487
	goto p
ax:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto aO
	}
	e2 = m.G13
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, ck, e3)
	a = m.M
	if e4 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	cl = Fn4947(m, by)
	a = m.M
	if cl == 0 {
		goto o
	}
	l = cl
	goto K
ay:
	bz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cm {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cm + 1
aP:
	cn = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cn {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cn + 1
aQ:
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < co {
		goto P
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cp
	if cp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	H = bz
	A = bA
	cq = b + 128
	cr = 1
	goto az
f:
	a8 = a2
	a9 = a5
	ba = b
	bb = a3
	bc = a4
	bd = a6
	be = B
	bf = a7
	goto p
g:
	if w == 0 {
		goto x
	}
	el = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < el {
		goto x
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = em
	if em != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	a2 = aW
	a3 = a1
	a4 = aX
	a5 = aY
	a6 = aZ
	a7 = a0
	goto f
Q:
	ej = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ej {
		aW = aO
		aX = aP
		w = aQ
		aY = aR
		aZ = aT
		a0 = aU
		a1 = aV
		goto g
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ek
	if ek != 0 {
		aW = aO
		aX = aP
		w = aQ
		aY = aR
		aZ = aT
		a0 = aU
		a1 = aV
		goto g
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aW = aO
	aX = aP
	w = aQ
	aY = aR
	aZ = aT
	a0 = aU
	a1 = aV
	goto g
h:
	if v == 0 {
		goto y
	}
	eh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eh {
		goto y
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ei
	if ei != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if ac == 0 {
		aW = Y
		aX = Z
		w = aa
		aY = ab
		aZ = ad
		a0 = ae
		a1 = af
		goto g
	}
	aO = Y
	aP = Z
	aQ = aa
	aR = ab
	aS = ac
	aT = ad
	aU = ae
	aV = af
	goto Q
R:
	ef = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ef {
		Y = aE
		Z = aF
		aa = aG
		v = aI
		ab = aJ
		ac = aK
		ad = aL
		ae = aM
		af = aN
		goto h
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eg
	if eg != 0 {
		Y = aE
		Z = aF
		aa = aG
		v = aI
		ab = aJ
		ac = aK
		ad = aL
		ae = aM
		af = aN
		goto h
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	Y = aE
	Z = aF
	aa = aG
	v = aI
	ab = aJ
	ac = aK
	ad = aL
	ae = aM
	af = aN
	goto h
z:
	aE = bW
	aF = bX
	aG = 0
	aH = bY
	aI = bZ
	aJ = b0
	aK = b1
	aL = b2
	aM = b3
	aN = b4
	goto R
S:
	ee = 0
	bW = d7
	bX = d8
	bY = d9
	bZ = ee
	b0 = ea
	b1 = ee
	b2 = eb
	b3 = ec
	b4 = ed
	goto z
M:
	d6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d6 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = d6 + 1
aR:
	ah = d5
	bg = X
	ai = X
	r = b
	aj = d2
	ak = d4
	al = d3
	am = B
	goto aD
aA:
	fb = m.Env.PyObject_GetAttr(m, F, cx)
	a = m.M
	f = fb
	goto aB
aC:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fc = m.G28
	if cz == fc {
		goto aS
	}
	fd = m.G29
	if cz != fd {
		goto aT
	}
aS:
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if cA <= 1073741823 {
		goto aU
	}
	ax = 0
	g = f
	I = 0
A:
	d = 0
	c = k
	o = ax
B:
	if I != 0 {
		goto aV
	}
	fg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fh = m.G28
	cH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fg != fh {
		goto aW
	}
	if cH <= o {
		goto i
	}
	fi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(fi+o<<2)))
	cI = *(*int32)(unsafe.Add(a, uint32(bE)))
	if cI < 1073741824 {
		cK = cI
		bG = bE
		goto T
	}
	bH = bE
U:
	E = bH
	aC = o + 1
aX:
	if d == 0 {
		goto C
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dV {
		goto C
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dW
	if dW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	dX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dX {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dX + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	aD = m.Env.PyObject_VectorcallMethod(m, fV, b+128, int32(-2147483645), int32(0))
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dY {
		goto V
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dZ
	if dZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	if aD != 0 {
		goto aZ
	}
	T = E
	U = 0
	V = g
	W = 2491
j:
	bV = 0
	aO = T
	aP = U
	aQ = bV
	aR = c
	aS = V
	aT = bV
	aU = W
	aV = bV
	goto Q
W:
	if 1073741823 < bD {
		ax = au
		g = av
		I = aw
		goto A
	}
	cG = bD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cG
	if cG != 0 {
		ax = au
		g = av
		I = aw
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ax = au
	g = av
	I = aw
	goto A
aT:
	cD = 2490
	cE = 0
	as = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if as != 0 {
		goto a0
	}
	bC = 0
	d7 = cE
	d8 = bC
	d9 = f
	ea = k
	eb = bC
	ec = cD
	ed = bC
	goto S
aU:
	cB = cA + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	cC = 0
	bD = cB
	au = cC
	av = f
	aw = cC
	goto W
a0:
	fe = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fe)+112))
	if cF == 0 {
		at = 0
		bW = cE
		bX = at
		bY = f
		bZ = at
		b0 = k
		b1 = as
		b2 = at
		b3 = cD
		b4 = at
		goto z
	}
	ff = *(*int32)(unsafe.Add(a, uint32(f)))
	bD = ff
	au = -1
	av = as
	aw = cF
	goto W
i:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto X
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	cP = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[54])))
	bI = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[78])))
	fn = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, fm, bI, fn)
	a = m.M
	if J == 0 {
		goto a1
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cQ {
		p = J
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cQ + 1
	p = J
Y:
	fr = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fs = m.G27
	if fr == fs {
		goto a2
	}
	C = 0
	K = p
	cX = -2147483647
	cY = b + 132
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	e = Fn4931(m, K, cY, cX)
	a = m.M
	if C == 0 {
		goto D
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cZ {
		goto D
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c0
	if c0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	c1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c1 {
		goto Z
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c2
	if c2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	if e == 0 {
		goto E
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ft = m.G29
	if c3 == ft {
		goto a4
	}
	fu = m.G28
	if c3 != fu {
		goto a5
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c4 != 2 {
		L = c4
		goto aa
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c6 {
		c7 = c5
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = c6 + 1
	fv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c7 = fv
a6:
	bL = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if c8 <= 1073741823 {
		df = c8
		bO = bL
		dg = ay
		goto ab
	}
	N = bL
	O = ay
ac:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		i = N
		j = O
		goto k
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di == 0 {
		do = N
		dp = O
		dq = e
		goto ad
	}
	i = N
	j = O
k:
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dr + 1
a7:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q != 0 {
		goto a8
	}
	d7 = d
	d8 = j
	d9 = c
	ea = c
	eb = 0
	ec = 2494
	ed = i
	goto S
aV:
	cL = m.T0[I].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cL != 0 {
		E = cL
		aC = o
		goto aX
	}
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto i
	}
	fj = m.G18
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = Fn4968(m, cM, fk)
	a = m.M
	if fl != 0 {
		goto a9
	}
	T = d
	U = 0
	V = g
	W = 2490
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(bG))) = cK + 1
	bH = bG
	goto U
aW:
	if cH <= o {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g+16+o<<2)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cJ {
		bH = bF
		goto U
	}
	cK = cJ
	bG = bF
	goto T
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
E:
	bU = 0
	a2 = d
	a3 = bU
	a4 = bU
	a5 = c
	a6 = bU
	a7 = 2493
	goto f
a1:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto ba
	}
	fo = m.G13
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, cR, fp)
	a = m.M
	if fq == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cS = Fn4947(m, bI)
	a = m.M
	if cS == 0 {
		goto E
	}
	p = cS
	goto Y
a2:
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cT {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cT + 1
bb:
	cU = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cU {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cU + 1
bc:
	cV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cV {
		goto ae
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cW
	if cW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	C = bK
	K = bJ
	cX = 2
	cY = b + 128
	goto a3
af:
	dR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dR {
		goto ag
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dS
	if dS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	fQ = Fn5162(m)
	a = m.M
	if fQ != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dQ
	dT = m.G1
	if s != 0 {
		goto be
	}
	dU = 27185
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT + dU
	fR = m.G17
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, dT+52540, b+32)
	a = m.M
bd:
	aB = 0
	Y = d
	Z = 0
	aa = aB
	v = s
	ab = c
	ac = aB
	ad = aB
	ae = 2493
	af = aB
	goto h
ad:
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	i = do
	j = dp
	goto k
bg:
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dj {
		goto ah
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dk
	if dk != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	fD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(fD)+112))
	s = m.T0[bP].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if s != 0 {
		goto bh
	}
	dQ = 0
	goto af
ai:
	T = d
	U = 0
	V = e
	W = 2493
	goto j
a5:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto bg
	}
	goto ai
ab:
	*(*int32)(unsafe.Add(a, uint32(bO))) = df + 1
	N = bO
	O = dg
	goto ac
bi:
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dd {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dd + 1
bj:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	de = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741824 <= de {
		N = bN
		O = az
		goto ac
	}
	df = de
	bO = bN
	dg = az
	goto ab
aa:
	if L < 3 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fw = m.G1
	fx = m.G17
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, fw+122329, b)
	a = m.M
	goto ai
a4:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c9 == 2 {
		goto bi
	}
	L = c9
	goto aa
bk:
	bM = 0
	da = 2493
	if L < bM {
		T = d
		U = bM
		V = e
		W = da
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	db = m.G1
	if L == 1 {
		goto bl
	}
	dc = 27185
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = db + dc
	fA = m.G17
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, db+52540, b+16)
	a = m.M
	T = d
	U = bM
	V = e
	W = da
	goto j
bl:
	dc = 122704
	goto bm
bh:
	P = m.T0[bP].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if P == 0 {
		dQ = 1
		goto af
	}
	dl = 0
	fE = m.T0[bP].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	fF = Fn5165(m, fE, 2)
	a = m.M
	if !(dl <= fF) {
		bQ = 0
		aE = d
		aF = dl
		aG = h
		aH = P
		aI = s
		aJ = c
		aK = bQ
		aL = bQ
		aM = 2493
		aN = bQ
		goto R
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dm {
		i = P
		j = s
		goto k
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dn
	if dn != 0 {
		i = P
		j = s
		goto k
	}
	do = P
	dp = s
	dq = h
	goto ad
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	ds = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	R = m.Env.PyObject_VectorcallMethod(m, fH, b+128, int32(-2147483645), int32(0))
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	dv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dv {
		goto ak
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dw
	if dw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ak:
	if R == 0 {
		a2 = d
		a3 = i
		a4 = j
		a5 = c
		a6 = 0
		a7 = 2494
		goto f
	}
	dx = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[54])))
	bR = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[80])))
	fJ = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fI, bR, fJ)
	a = m.M
	if S == 0 {
		goto bn
	}
	dy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dy {
		q = S
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dy + 1
	q = S
al:
	fN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fO = m.G27
	if fN == fO {
		goto bo
	}
	D = q
	dF = -2147483647
	t = 0
	dG = b + 128 | 4
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	fP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[81])))
	if u == 0 {
		goto bq
	}
	dH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dH {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dH + 1
br:
	aA = m.Env.PyObject_Vectorcall(m, D, dG, dF, u)
	a = m.M
	if t == 0 {
		goto F
	}
	dI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dI {
		goto F
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dJ
	if dJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	dK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dK {
		goto am
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dL
	if dL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	dM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dM {
		goto an
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dN
	if dN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	if aA == 0 {
		goto G
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dO {
		goto ao
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dP
	if dP != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ao:
	X = c
	d2 = i
	d3 = R
	d4 = j
	d5 = d
	goto M
G:
	a2 = d
	a3 = i
	a4 = j
	a5 = c
	a6 = R
	a7 = 2495
	goto f
bn:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto bs
	}
	fK = m.G13
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, dz, fL)
	a = m.M
	if fM == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	dA = Fn4947(m, bR)
	a = m.M
	if dA == 0 {
		goto G
	}
	q = dA
	goto al
bo:
	bS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dB {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dB + 1
bt:
	dC = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dC {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dC + 1
bu:
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dD {
		goto ap
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dE
	if dE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ap:
	D = bS
	dF = 2
	t = bT
	dG = b + 128
	goto bp
bq:
	bW = d
	bX = j
	bY = D
	bZ = t
	b0 = c
	b1 = 0
	b2 = R
	b3 = 2495
	b4 = i
	goto z
be:
	dU = 122704
	goto bf
aZ:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		d = E
		c = aD
		o = aC
		goto B
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d1
	if d1 != 0 {
		d = E
		c = aD
		o = aC
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = E
	c = aD
	o = aC
	goto B
}
func Fn7718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, dU, b, dV, aJ, aK, bl, aL, dW, dX, y, at, dY, dZ, d0, au int32
	var bm, e, bn, d1, bo, d2, bp, d3, av, d4, d5, d6, bq, br, d7, q int32
	var bs, bt, bu, d8, aM, d9, af, bv, bw, ea, eb, ec, bx, aN, by, z int32
	var ed, bz, ee, bA, ef, eg, X, bB, bC, bD, bE, bF, eh, aO, ei, ag int32
	var bG, bH, ej, ek, el, bI, aP, bJ, bK, d, em, bL, en, bM, eo, ep int32
	var t, bN, bO, bP, eq, aQ, er, ah, bQ, bR, es, et, eu, aR, aS, aT int32
	var A, ev, bS, ew, bT, ex, ey, Y, bU, bV, bW, bX, bY, bZ, b0, ez int32
	var aU, eA, ai, b1, b2, eB, eC, eD, b3, eE, b4, eF, b5, eG, eH, aV int32
	var f, c, b6, b7, eI, b8, eJ, b9, eK, eL, h, aW, eM, ca, eN, eO int32
	var eP, cb, eQ, eR, cc, eS, cd, ce, cf, cg, B, ch, ci, eT, eU, aX int32
	var aY, cj, ck, eV, aw, ax, aj, aZ, a0, Z, cl, cm, cn, co, ay, r int32
	var s, eW, aa, cp, cq, cr, ak, cs, ct, cu, eX, az, eY, al, cv, cw int32
	var eZ, e0, e1, e2, e3, e4, cx, e5, e6, e7, e8, e9, cy, cz, cA, cB int32
	var cC, cD, cE, fa, a1, fb, am, cF, cG, fc, fd, fe, cH, u, ff, cI int32
	var fg, cJ, fh, fi, w, aA, cK, cL, fj, fk, v, fl, fm, fn, fo, fp int32
	var a2, cM, cN, cO, cP, cQ, fq, cR, fr, cS, fs, ft, ab, cT, cU, cV int32
	var fu, fv, cW, fw, cX, fx, fy, C, cY, cZ, fz, fA, fB, c0, c1, c2 int32
	var fC, a3, fD, an, c3, c4, fE, fF, fG, c5, g, a4, c6, a5, fH, fI int32
	var fJ, fK, a6, fL, fM, fN, fO, c7, fP, c8, fQ, fR, D, fS, c9, p int32
	var fT, fU, da, db, dc, a7, fV, fW, fX, fY, fZ, f0, dd, f1, de, f2 int32
	var df, f3, f4, dg, f5, f6, f7, f8, a8, dh, di, dj, dk, dl, dm, dn int32
	var E, do, dp, dq, f9, ac, ad, dr, ds, dt, du, ao, ap, dv, dw, dx int32
	var dy, dz, aB, aC, dA, a9, ba, bb, bc, dB, i, j, k, l, n, o int32
	var ga, aq, bd, be, bf, bg, bh, bi, dC, dD, F, G, H, I, J, K int32
	var dE, dF, L, N, O, P, Q, dG, dH, R, S, ae, T, aD, dI, dJ int32
	var dK, bj, aE, aF, aG, aH, dL, dM, U, x, V, W, dN, dO, dP, dQ int32
	var aI, dR, dS, dT, ar, as int32
	var gb int64
	_, _, _, _, _ = d0, d6, eP, e4, e9
	bk = 0
	dU = m.G0
	b = dU - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	dV = m.G1
	gb = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gb
	if l3 == bk {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto b
	}
	if aJ == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 68838
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 122704
	d4 = m.G10
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, av+122245, b+32)
	a = m.M
b:
	dT = m.G1
	Fn7562(m, dT+68812, 818, dT+2283)
	a = m.M
	ar = 0
	as = b
e:
	m.G0 = as + 112
	return ar
z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	bs = 0
	if q != 0 {
		goto ap
	}
	bt = 0
	R = bt
	S = bs
	ae = 831
	T = bt
c:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aD == 0 {
		goto i
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dI {
		goto i
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dJ
	if dJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
i:
	dK = m.G1
	Fn7562(m, dK+68812, ae, dK+2283)
	a = m.M
	bj = 0
	if R == bj {
		U = bj
		x = b
		V = S
		W = T
		goto j
	}
	aE = bj
	aF = R
	aG = S
	aH = T
aq:
	dL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dL {
		U = aE
		x = b
		V = aG
		W = aH
		goto j
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dM
	if dM != 0 {
		U = aE
		x = b
		V = aG
		W = aH
		goto j
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	U = aE
	x = b
	V = aG
	W = aH
j:
	if V == 0 {
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dN {
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dO
	if dO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	if W == 0 {
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dP {
		goto l
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dQ
	if dQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+96))
	if aI == 0 {
		ar = U
		as = x
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dR {
		ar = U
		as = x
		goto e
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dS
	if dS != 0 {
		ar = U
		as = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	ar = U
	as = x
	goto e
ar:
	d7 = m.Env.PyObject_GetAttr(m, e, bo)
	a = m.M
	q = d7
	goto z
as:
	if y == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bq {
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	if br != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
m:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	d1 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[83])))
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bp == bn {
		goto ar
	}
	d3 = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, e, bo)
	a = m.M
	q = d3
	goto z
x:
	if l2 != 1 {
		goto ao
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bm {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bm + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	e = au
	goto m
y:
	aL = 0
	dW = m.G1
	dX = Fn7687(m, l3, l1+l2<<2, b+88, aL, b+96, l2, aJ, dW+68838, aL)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dX < aL {
		goto as
	}
	if l2 != 0 {
		e = y
		goto m
	}
	if y != 0 {
		e = y
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at + 68838
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at + 122704
	dY = m.G10
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, at+122245, b+64)
	a = m.M
	goto b
an:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bl {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bl + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	goto y
ap:
	bu = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[84])))
	aM = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[85])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aM, d9)
	a = m.M
	if af == 0 {
		goto av
	}
	bv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bv {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bv + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	z = af
ax:
	ed = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[86])))
	ee = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if bA == 0 {
		goto ay
	}
	ef = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, z, bz)
	a = m.M
	X = ef
az:
	if X != 0 {
		goto aA
	}
	aB = q
	aC = 832
n:
	dA = 0
	a9 = dA
	ba = dA
	bb = aB
	bc = aC
A:
	dB = 0
	i = a9
	j = ba
	k = bb
	l = dB
	n = bc
	o = dB
a:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aq = ga
	bd = i
	be = j
	bf = k
	bg = l
	bh = n
	bi = o
aB:
	if aq == 0 {
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dC {
		goto o
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dD
	if dD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	if be == 0 {
		L = bd
		N = bf
		O = bg
		P = bh
		Q = bi
		goto p
	}
	F = bd
	G = be
	H = bf
	I = bg
	J = bh
	K = bi
f:
	dE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dE {
		L = F
		N = H
		O = I
		P = J
		Q = K
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dF
	if dF != 0 {
		L = F
		N = H
		O = I
		P = J
		Q = K
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	L = F
	N = H
	O = I
	P = J
	Q = K
p:
	if L == 0 {
		R = N
		S = O
		ae = P
		T = Q
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dG {
		R = N
		S = O
		ae = P
		T = Q
		goto c
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dH
	if dH != 0 {
		R = N
		S = O
		ae = P
		T = Q
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	R = N
	S = O
	ae = P
	T = Q
	goto c
av:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto B
	}
	ea = m.G13
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, bw, eb)
	a = m.M
	if ec != 0 {
		goto aC
	}
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	by = bx
aD:
	R = q
	S = by
	ae = 832
	T = 0
	goto c
B:
	aN = Fn7565(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	if aN != 0 {
		z = aN
		goto ax
	}
	by = bs
	goto aD
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ay:
	eg = m.Env.PyObject_GetAttr(m, z, bz)
	a = m.M
	X = eg
	goto az
aA:
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto C
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	if bC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bD {
		goto D
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bE
	if bE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	if q != X {
		d = q
		goto aE
	}
	bF = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[84])))
	aO = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[87])))
	ei = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, eh, aO, ei)
	a = m.M
	if ag == 0 {
		goto aF
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bG {
		aP = ag
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bG + 1
	aP = ag
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		goto F
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bK
	if bK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	d = aP
aE:
	em = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[88])))
	en = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bM == 0 {
		goto aG
	}
	eo = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, e, bL)
	a = m.M
	t = eo
aH:
	bN = 835
	bO = 0
	if t != 0 {
		goto aI
	}
	a9 = bO
	ba = 0
	bb = d
	bc = bN
	goto A
G:
	aB = q
	aC = 833
	goto n
aF:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aJ
	}
	ej = m.G13
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_GivenExceptionMatches(m, bH, ek)
	a = m.M
	if el == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bI = Fn7565(m, aO)
	a = m.M
	if bI == 0 {
		goto G
	}
	aP = bI
	goto E
aG:
	ep = m.Env.PyObject_GetAttr(m, e, bL)
	a = m.M
	t = ep
	goto aH
aI:
	bP = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[84])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[85])))
	er = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, eq, aQ, er)
	a = m.M
	if ah == 0 {
		goto aK
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bQ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bQ + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	A = ah
aM:
	ev = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[86])))
	ew = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bT == 0 {
		goto aN
	}
	ex = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, A, bS)
	a = m.M
	Y = ex
aO:
	if Y == 0 {
		a9 = bO
		ba = t
		bb = d
		bc = bN
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bU {
		goto H
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bV
	if bV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bY {
		goto J
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bZ
	if bZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	if t != Y {
		goto aP
	}
	b0 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[84])))
	aU = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[87])))
	eA = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aU, eA)
	a = m.M
	if ai == 0 {
		goto aQ
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b1 {
		f = ai
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b1 + 1
	f = ai
q:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto aR
	}
	b6 = 0
	ao = b6
	ap = b6
g:
	i = ao
	j = ap
	k = d
	l = f
	n = 841
	o = 0
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	F = dv
	G = dw
	H = d
	I = dx
	J = dy
	K = dz
	goto f
aK:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto L
	}
	es = m.G13
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_GivenExceptionMatches(m, bR, et)
	a = m.M
	if eu != 0 {
		goto aS
	}
	aR = 0
	dv = aR
	dw = t
	dx = aR
	dy = 835
	dz = aR
	goto K
L:
	aS = Fn7565(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	if aS != 0 {
		A = aS
		goto aM
	}
	aT = 0
	F = aT
	G = t
	H = d
	I = aT
	J = 835
	K = aT
	goto f
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aN:
	ey = m.Env.PyObject_GetAttr(m, A, bS)
	a = m.M
	Y = ey
	goto aO
M:
	aB = d
	aC = 836
	goto n
aP:
	eE = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[88])))
	eF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if b5 == 0 {
		goto aT
	}
	eG = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, e, b4)
	a = m.M
	aV = eG
aU:
	if aV != 0 {
		f = aV
		goto q
	}
	aB = d
	aC = 838
	goto n
aQ:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aV
	}
	eB = m.G13
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, b2, eC)
	a = m.M
	if eD == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	b3 = Fn7565(m, aU)
	a = m.M
	if b3 != 0 {
		f = b3
		goto q
	}
	goto M
aT:
	eH = m.Env.PyObject_GetAttr(m, e, b4)
	a = m.M
	aV = eH
	goto aU
aR:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	eI = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[89])))
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if b9 == b7 {
		goto aW
	}
	eK = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, e, b8)
	a = m.M
	h = eK
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	aW = 0
	if h == aW {
		goto N
	}
	eM = m.G5
	if h != eM {
		goto aY
	}
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ca + 19817
	eN = m.G4
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, ca+122409, b)
	a = m.M
	ao = c
	ap = aW
	goto g
aW:
	eL = m.Env.PyObject_GetAttr(m, e, b8)
	a = m.M
	h = eL
	goto aX
N:
	ao = c
	ap = aW
	goto g
aY:
	cb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eQ = m.G9
	eR = m.G1
	if cb == eQ {
		goto aZ
	}
	cc = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[90])))
	eS = m.G33
	if cb != eS {
		goto a0
	}
aZ:
	cd = m.Env.PyDict_Size(m, h)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if ce <= 1073741823 {
		goto a1
	}
	aj = h
	aZ = 1
	a0 = cd
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	if aj == 0 {
		goto N
	}
	Z = aj
	cl = aZ
	cm = a0
a2:
	cn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cn {
		goto P
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = co
	if co != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	r = ay
	s = ay
Q:
	eW = Fn7693(m, Z, cm, b+104, b+100, b+108, cl)
	a = m.M
	switch eW + 1 {
	case 0:
		ac = r
		ad = s
		goto R
	case 1:
		goto a3
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto r
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cr
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == cr {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cs {
		goto s
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ct
	if ct != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	cu = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[84])))
	az = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[91])))
	eY = *(*int32)(unsafe.Add(a, uint32(az)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, eX, az, eY)
	a = m.M
	if al == 0 {
		goto a4
	}
	cv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cv {
		E = al
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cv + 1
	E = al
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	do = m.Env.PySequence_Contains(m, E, aa)
	a = m.M
	if do < 0 {
		goto T
	}
	dp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dp {
		goto U
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dq
	if dq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if do != 1 {
		r = aa
		s = ak
		goto Q
	}
	f9 = m.Env.PyDict_SetItem(m, c, aa, ak)
	a = m.M
	if f9 == 0 {
		r = aa
		s = ak
		goto Q
	}
	ac = aa
	ad = ak
R:
	if ac == 0 {
		goto t
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dr {
		goto t
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ds
	if ds != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	if ad == 0 {
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dt {
		goto u
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = du
	if du != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	ao = c
	ap = Z
	goto g
V:
	Z = B
	cl = cg
	cm = 0
	goto a2
a0:
	if cc == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	cg = 0
	B = m.Env.PyObject_VectorcallMethod(m, cc, b+88, int32(-2147483647), cg)
	a = m.M
	if B != 0 {
		goto a6
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	ao = c
	ap = ch
	goto g
a1:
	cf = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce + cf
	aj = h
	aZ = cf
	a0 = cd
	goto O
h:
	aj = aw
	aZ = 0
	a0 = ax
	goto O
a5:
	eV = m.Env.PyObject_GetIter(m, h)
	a = m.M
	aw = eV
	ax = 0
	goto h
a6:
	ci = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eT = m.G29
	if ci == eT {
		goto V
	}
	eU = m.G28
	if ci == eU {
		goto V
	}
	aX = m.Env.PyObject_GetIter(m, B)
	a = m.M
	aY = 0
	cj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cj {
		aw = aX
		ax = aY
		goto h
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ck
	if ck != 0 {
		aw = aX
		ax = aY
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aw = aX
	ax = aY
	goto h
T:
	ac = aa
	ad = ak
	goto R
a3:
	cy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cy {
		goto W
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cz
	if cz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	if r == 0 {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cA {
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if s == 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	cE = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[84])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[92])))
	fb = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fa, a1, fb)
	a = m.M
	if am == 0 {
		goto a7
	}
	cF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cF {
		u = am
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cF + 1
	u = am
X:
	ff = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[93])))
	fg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if cJ == 0 {
		goto a8
	}
	fh = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, u, cI)
	a = m.M
	w = fh
a9:
	aA = 842
	if w != 0 {
		goto ba
	}
	i = u
	j = 0
	k = d
	l = f
	n = aA
	o = c
	goto a
a4:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto bb
	}
	eZ = m.G13
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cw, e0)
	a = m.M
	if e1 == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[94])))
	e4 = m.Env.PyObject_GetOptionalAttr(m, e3, az, b+88)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cx != 0 {
		E = cx
		goto S
	}
	e5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e5 != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	e6 = m.G1
	e7 = m.G11
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, e6+70190, b+16)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto T
Z:
	dn = 0
	i = dn
	j = dn
	k = d
	l = f
	n = dm
	o = c
	goto a
a7:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto bc
	}
	fc = m.G13
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, cG, fd)
	a = m.M
	if fe == 0 {
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cH = Fn7565(m, a1)
	a = m.M
	if cH != 0 {
		u = cH
		goto X
	}
bd:
	dm = 842
	goto Z
a8:
	fi = m.Env.PyObject_GetAttr(m, u, cI)
	a = m.M
	w = fi
	goto a9
ba:
	cK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cK {
		goto aa
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cL
	if cL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[95])))
	v = m.Env.PyObject_RichCompare(m, w, fk, int32(5))
	a = m.M
	if v == 0 {
		i = 0
		j = w
		k = d
		l = f
		n = aA
		o = c
		goto a
	}
	fl = m.G22
	if v == fl {
		goto ab
	}
	fm = m.G21
	if v == fm {
		goto ab
	}
	fn = m.G5
	if v != fn {
		goto be
	}
ab:
	fo = m.G22
	a2 = base.B2i32(v == fo)
bf:
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		goto ac
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cN
	if cN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	cO = 0
	if a2 < cO {
		i = cO
		j = w
		k = d
		l = f
		n = aA
		o = c
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cP {
		goto ad
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cQ
	if cQ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	if a2 == 0 {
		goto d
	}
	fq = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[96])))
	fr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cS == 0 {
		goto bg
	}
	fs = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, e, cR)
	a = m.M
	ab = fs
bh:
	cT = 0
	if ab != 0 {
		goto bi
	}
	i = 0
	j = cT
	k = d
	l = f
	n = aA
	o = c
	goto a
be:
	fp = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	a2 = fp
	goto bf
d:
	c2 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[84])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[97])))
	fD = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fC, a3, fD)
	a = m.M
	if an == 0 {
		goto bj
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		g = an
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = c3 + 1
	g = an
ae:
	a4 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	if a4 != 0 {
		goto bk
	}
	F = 0
	G = g
	H = d
	I = f
	J = 844
	K = c
	goto f
bg:
	ft = m.Env.PyObject_GetAttr(m, e, cR)
	a = m.M
	ab = ft
	goto bh
bi:
	cU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cU {
		goto af
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cV
	if cV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
af:
	fu = m.G5
	if ab == fu {
		goto d
	}
	fv = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[96])))
	fw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fw)+72))
	if cX == 0 {
		goto bl
	}
	fx = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, e, cW)
	a = m.M
	C = fx
bm:
	cY = 843
	if C != 0 {
		goto bn
	}
	i = 0
	j = cT
	k = d
	l = f
	n = cY
	o = c
	goto a
bl:
	fy = m.Env.PyObject_GetAttr(m, e, cW)
	a = m.M
	C = fy
	goto bm
bn:
	cZ = 0
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[98])))
	fB = m.Env.PyDict_SetItem(m, c, fA, C)
	a = m.M
	if !(cZ <= fB) {
		i = cZ
		j = C
		k = d
		l = f
		n = cY
		o = c
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c0 {
		goto d
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c1
	if c1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
ag:
	dm = 844
	goto Z
bj:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bo
	}
	fE = m.G13
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, c4, fF)
	a = m.M
	if fG == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	c5 = Fn7565(m, a3)
	a = m.M
	if c5 == 0 {
		goto ag
	}
	g = c5
	goto ae
bk:
	c6 = 0
	a5 = 844
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[83])))
	fJ = m.Env.PyDict_SetItem(m, a4, fI, d)
	a = m.M
	if fJ < c6 {
		i = c6
		j = g
		k = d
		l = f
		n = a5
		o = c
		goto a
	}
	fK = m.G1
	a6 = 0
	fL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fM = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[88])))
	fN = m.Env.PyDict_SetItem(m, fL, fM, f)
	a = m.M
	if fN < a6 {
		i = a6
		j = g
		k = d
		l = f
		n = a5
		o = c
		goto a
	}
	fO = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[99])))
	fP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if c8 == 0 {
		goto bp
	}
	fQ = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, e, c7)
	a = m.M
	D = fQ
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	if D == 0 {
		i = a6
		j = g
		k = d
		l = f
		n = a5
		o = c
		goto a
	}
	fS = m.G1
	c9 = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[99])))
	fU = m.Env.PyDict_SetItem(m, p, fT, D)
	a = m.M
	if c9 <= fU {
		goto br
	}
	aq = p
	bd = c9
	be = g
	bf = d
	bg = f
	bh = 844
	bi = c
	goto aB
bp:
	fR = m.Env.PyObject_GetAttr(m, e, c7)
	a = m.M
	D = fR
	goto bq
br:
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < da {
		goto ah
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = db
	if db != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dc
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	fW = m.G33
	if a7 == fW {
		goto ai
	}
	if fV&536870912 != 0 {
		goto ai
	}
	fX = m.G33
	fY = m.Env.PyType_IsSubtype(m, a7, fX)
	a = m.M
	if fY == 0 {
		goto bs
	}
ai:
	fZ = Fn7704(m, p, c)
	a = m.M
	dd = fZ
bt:
	if 0 <= dd {
		goto bu
	}
	i = p
	j = g
	k = d
	l = f
	n = 844
	o = c
	goto a
bs:
	f0 = Fn7705(m, p, c)
	a = m.M
	dd = f0
	goto bt
bu:
	f1 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[100])))
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	df = *(*int32)(unsafe.Add(a, uint32(f2)+64))
	if df == 0 {
		goto bv
	}
	f3 = m.G1
	f4 = m.Env.Py_EnterRecursiveCall(m, f3+12537)
	a = m.M
	if f4 != 0 {
		goto aj
	}
	dg = m.T0[df].(func(*base.Module, int32, int32, int32) int32)(m, g, de, p)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dg != 0 {
		dh = dg
		goto ak
	}
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 != 0 {
		goto aj
	}
	f6 = m.G1
	f7 = m.G16
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	m.Env.PyErr_SetString(m, f8, f6+50997)
	a = m.M
aj:
	dv = p
	dw = g
	dx = f
	dy = 844
	dz = c
	goto K
ak:
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < di {
		goto al
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dj
	if dj != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	dk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dk {
		goto am
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dl
	if dl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aE = dh
	aF = d
	aG = f
	aH = c
	goto aq
bv:
	a8 = m.Env.PyObject_Call(m, g, de, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	if a8 != 0 {
		dh = a8
		goto ak
	}
	F = p
	G = g
	H = d
	I = f
	J = 844
	K = c
	goto f
}
func Fn8223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ei, b, bq, ej, ao, br, aM, bs, aN, bt, ek, el, aO, bu, aP, bv int32
	var ap, em, en, eo, ep, eq, bw, aQ, aR, bx, er, by, bz, aS, S, T int32
	var es, et, eu, ev, bA, aT, bB, c, bC, bD, ew, ex, bE, ey, ez, eA int32
	var i, aU, aV, bF, bG, eB, eC, bH, bI, bJ, aq, bK, eD, bL, eE, aW int32
	var ar, as, at, bM, au, ac, j, k, z, eF, eG, bN, eH, aX, bO, aY int32
	var bP, aZ, bQ, a0, bR, bS, eI, eJ, eK, bT, bU, bV, bW, e, bX, a1 int32
	var av, bY, eL, eM, A, bZ, b0, eN, eO, eP, b1, b2, b3, eQ, eR, eS int32
	var ad, d, b4, b5, o, a2, b6, b7, eT, eU, ae, b8, b9, ca, eV, eW int32
	var cb, cc, cd, ce, cf, cg, ch, a3, B, eX, eY, p, eZ, e0, e1, e2 int32
	var e3, a4, ci, cj, ck, cl, cm, cn, e4, e5, e6, a5, C, e7, e8, q int32
	var e9, fa, fb, fc, fd, a6, co, cp, cq, cr, cs, ct, fe, ff, fg, cu int32
	var D, fh, fi, cv, fj, cw, cx, cy, cz, fk, fl, fm, cA, E, fn, fo int32
	var cB, fp, cC, cD, cE, cF, fq, fr, fs, cG, F, ft, fu, cH, fv, cI int32
	var cJ, cK, cL, fw, fx, fy, cM, G, fz, fA, fB, cN, fC, cO, cP, cQ int32
	var cR, fD, fE, fF, cS, cT, cU, cV, cW, a7, a8, g, h, cX, f, cY int32
	var cZ, c0, c1, fG, a9, fH, af, c2, c3, fI, fJ, fK, c4, l, c5, fL int32
	var ba, fM, ag, c6, c7, fN, fO, fP, c8, H, c9, da, db, fQ, dc, fR int32
	var dd, de, df, dg, I, fS, fT, bb, bc, dh, di, dj, dk, U, ah, dl int32
	var dm, J, dn, do, dp, dq, dr, ds, dt, du, fU, bd, fV, be, dv, dw int32
	var aw, dx, dy, dz, dA, dB, dC, r, s, t, u, v, w, dD, bf, V int32
	var x, W, X, dE, dF, bg, bh, bi, bj, bk, bl, bm, bn, bo, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, dS, dT, K, ai, L, aj, N, aG, ak, O, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, d2, bp, Y, Z, aa, ab, d3, d4, P, Q, R int32
	var d5, d6, d7, d8, n, y, aH, d9, ea, aI, eb, ec, al, aJ, fW, fX int32
	var fY, aK, ed, ee, aL, ef, eg, eh, am, an int32
	var fZ int64
	_, _ = eo, fY
	ei = m.G0
	b = ei - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bq = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej
	fZ = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fZ
	if l3 == 0 {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto f
	}
	if ao == 0 {
		goto H
	}
	br = l1 + l2<<2
	switch l2 {
	case 0:
		goto an
	case 1:
		goto I
	case 2:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 79912
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 27185
	em = m.G10
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, ap+122245, b)
	a = m.M
g:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aL == 0 {
		goto n
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ef {
		goto n
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eg
	if eg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
n:
	eh = m.G1
	Fn8000(m, eh+79872, 907, eh+3548)
	a = m.M
	am = b
	an = 0
h:
	m.G0 = am + 80
	return an
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aK == 0 {
		goto g
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ed {
		goto g
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ee
	if ee != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ + 79912
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ + 27185
	fW = m.G10
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, aJ+122245, b+32)
	a = m.M
	goto f
aq:
	al = S + 2
	goto e
ar:
	al = S + 3
	goto e
i:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bB = 0
	c = m.Env.PyList_New(m, bB)
	a = m.M
	if c != 0 {
		goto as
	}
	bC = m.G1
	Fn8000(m, bC+79872, 916, bC+3548)
	a = m.M
	n = b
	y = bB
j:
	aH = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if aH == 0 {
		goto o
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d9 {
		goto o
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ea
	if ea != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
o:
	aI = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if aI == 0 {
		am = n
		an = y
		goto h
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eb {
		am = n
		an = y
		goto h
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ec
	if ec != 0 {
		am = n
		an = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	am = n
	an = y
	goto h
J:
	bw = (2 - l2) & 3
	if bw == 0 {
		aS = l2
		goto at
	}
	aQ = l2
	aR = b + 72 + l2<<2
	bx = bw
au:
	er = *(*int32)(unsafe.Add(a, uint32(aR)))
	if er == 0 {
		al = aQ
		goto e
	}
	by = aQ + 1
	bz = bx + -1
	if bz != 0 {
		aQ = by
		aR = aR + 4
		bx = bz
		goto au
	}
	aS = by
at:
	if uint32(l2+1) < 3 {
		goto i
	}
	S = aS
	T = b + 72 + aS<<2
av:
	es = *(*int32)(unsafe.Add(a, uint32(T)))
	if es == 0 {
		al = S
		goto e
	}
	et = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if et != 0 {
		goto aw
	}
	al = S + 1
	goto e
an:
	ep = m.G1
	eq = Fn8137(m, l3, br, b+56, b+72, l2, ao, ep+79912)
	a = m.M
	if eq < 0 {
		goto f
	}
	goto J
H:
	if l2 != 2 {
		goto ap
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bu {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bu + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bv {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bv + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	goto i
I:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bt {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bt + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	ek = m.G1
	el = Fn8137(m, l3, br, b+56, b+72, l2, ao, ek+79912)
	a = m.M
	if el < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto J
ao:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bs {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bs + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	goto I
aw:
	eu = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if eu == 0 {
		goto aq
	}
	ev = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if ev == 0 {
		goto ar
	}
	bA = S + 4
	if bA != 2 {
		S = bA
		T = T + 16
		goto av
	}
	goto i
as:
	bD = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	ew = m.G9
	ex = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[103])))
	if bD == ew {
		goto aB
	}
	ey = m.G33
	if bD != ey {
		goto aC
	}
aB:
	ez = Fn8158(m, aT, bE)
	a = m.M
	i = ez
aD:
	aU = 916
	aV = 0
	if i != 0 {
		goto aE
	}
	bF = 0
	dy = bF
	dz = aV
	dA = aU
	dB = bF
	dC = c
aF:
	r = dy
	s = dz
	t = 0
	u = dA
	v = dB
	w = dC
b:
	dK = r
	dL = s
	dM = t
	dN = u
	dO = v
	dP = w
	dQ = 0
aG:
	dR = 0
	ax = dR
	ay = dK
	az = dR
	aA = dL
	aB = dM
	aC = dN
	aD = dO
	aE = dP
	aF = dQ
aH:
	dS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dS {
		K = ax
		ai = ay
		L = az
		aj = aA
		N = aB
		aG = aC
		ak = aD
		O = aF
		goto p
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dT
	if dT != 0 {
		K = ax
		ai = ay
		L = az
		aj = aA
		N = aB
		aG = aC
		ak = aD
		O = aF
		goto p
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	K = ax
	ai = ay
	L = az
	aj = aA
	N = aB
	aG = aC
	ak = aD
	O = aF
p:
	if N == 0 {
		goto q
	}
	dU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dU {
		goto q
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dV
	if dV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	if O == 0 {
		goto r
	}
	dW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dW {
		goto r
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dX
	if dX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	if L == 0 {
		goto s
	}
	dY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dY {
		goto s
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dZ
	if dZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	if K == 0 {
		goto t
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d0 {
		goto t
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d1
	if d1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	d2 = m.G1
	Fn8000(m, d2+79872, aG, d2+3548)
	a = m.M
	bp = 0
	if aj == bp {
		P = ai
		Q = bp
		R = ak
		goto u
	}
	Y = ai
	Z = aj
	aa = bp
	ab = ak
v:
	d3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d3 {
		P = Y
		Q = aa
		R = ab
		goto u
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d4
	if d4 != 0 {
		P = Y
		Q = aa
		R = ab
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	P = Y
	Q = aa
	R = ab
u:
	if R == 0 {
		goto w
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d5 {
		goto w
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d6
	if d6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	if P == 0 {
		n = b
		y = Q
		goto j
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d7 {
		n = b
		y = Q
		goto j
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d8
	if d8 != 0 {
		n = b
		y = Q
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	n = b
	y = Q
	goto j
aC:
	eA = m.Env.PyObject_GetItem(m, aT, bE)
	a = m.M
	i = eA
	goto aD
K:
	dJ = 0
	dK = dJ
	dL = dG
	dM = dH
	dN = aU
	dO = dJ
	dP = c
	dQ = dI
	goto aG
L:
	bo = 0
	if bm == bo {
		K = bg
		ai = bo
		L = bh
		aj = bi
		N = bj
		aG = bk
		ak = bl
		O = bn
		goto p
	}
	ax = bg
	ay = bo
	az = bh
	aA = bi
	aB = bj
	aC = bk
	aD = bl
	aE = bm
	aF = bn
	goto aH
d:
	dE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dE {
		goto M
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dF
	if dF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	bg = V
	bh = W
	bi = 0
	bj = X
	bk = 916
	bl = 0
	bm = c
	bn = j
	goto L
N:
	bf = 0
	V = bf
	x = f
	W = bf
	X = bf
	goto d
k:
	dD = 0
	V = dD
	x = f
	W = l
	X = dD
	goto d
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eB = m.G28
	if bG == eB {
		goto aI
	}
	eC = m.G29
	if bG != eC {
		goto aJ
	}
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if bH <= 1073741823 {
		goto aK
	}
	au = 0
	ac = 0
	j = i
x:
	k = 0
	z = au
aL:
	if ac != 0 {
		goto aM
	}
	eF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eG = m.G28
	bN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eF != eG {
		goto aN
	}
	if bN <= z {
		goto l
	}
	eH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(eH+z<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if bO < 1073741824 {
		aZ = aX
		bQ = bO
		goto O
	}
	a0 = aX
P:
	f = a0
	cY = z + 1
aO:
	if k == 0 {
		goto y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cZ {
		goto y
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c0
	if c0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	c1 = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[104])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[105])))
	fH = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fG, a9, fH)
	a = m.M
	if af == 0 {
		goto aP
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c2 {
		l = af
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c2 + 1
	l = af
Q:
	c5 = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[104])))
	ba = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[106])))
	fM = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fL, ba, fM)
	a = m.M
	if ag == 0 {
		goto aQ
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c6 {
		H = ag
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c6 + 1
	H = ag
R:
	c9 = m.Env.PyObject_IsInstance(m, f, H)
	a = m.M
	if c9 != -1 {
		goto aR
	}
	V = H
	x = f
	W = l
	X = 0
	goto d
S:
	if 1073741823 < aW {
		au = ar
		ac = as
		j = at
		goto x
	}
	bM = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		au = ar
		ac = as
		j = at
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	au = ar
	ac = as
	j = at
	goto x
aJ:
	aq = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if aq != 0 {
		goto aS
	}
	bK = 0
	r = bK
	s = aV
	t = i
	u = aU
	v = bK
	w = c
	goto b
aK:
	bI = bH + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	bJ = 0
	aW = bI
	ar = bJ
	as = bJ
	at = i
	goto S
aS:
	eD = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(eD)+112))
	if bL == 0 {
		dG = aV
		dH = i
		dI = aq
		goto K
	}
	eE = *(*int32)(unsafe.Add(a, uint32(i)))
	aW = eE
	ar = -1
	as = bL
	at = aq
	goto S
aT:
	bY = 0
	eL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch eL + 1 {
	case 0:
		g = bY
		h = 919
		goto a
	default:
	case 2:
		goto aU
	}
	b3 = 0
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[107])))
	eS = m.Env.PyDict_SetItem(m, e, eR, c)
	a = m.M
	if b3 <= eS {
		goto m
	}
	g = b3
	h = 922
a:
	cX = m.G1
	Fn8000(m, cX+79872, h, cX+3548)
	a = m.M
	Y = g
	Z = c
	aa = bY
	ab = e
	goto v
aV:
	av = 0
	if k != 0 {
		V = av
		x = k
		W = av
		X = av
		goto d
	}
	dG = 0
	dH = av
	dI = j
	goto K
l:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	if k == 0 {
		goto z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto aT
	}
	bX = m.G1
	Fn8000(m, bX+79872, 918, bX+3548)
	a = m.M
	a1 = 0
	Y = a1
	Z = c
	aa = a1
	ab = a1
	goto v
aM:
	bR = m.T0[ac].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if bR != 0 {
		f = bR
		cY = z
		goto aO
	}
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto l
	}
	eI = m.G18
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = Fn8024(m, bS, eJ)
	a = m.M
	if eK == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
O:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bQ + 1
	a0 = aZ
	goto P
aN:
	if bN <= z {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j+16+z<<2)))
	bP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bP {
		a0 = aY
		goto P
	}
	aZ = aY
	bQ = bP
	goto O
m:
	ad = 0
	d = m.Env.PySet_New(m, ad)
	a = m.M
	if d == ad {
		cb = ad
		cc = ad
		goto aW
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b4 + 1
aX:
	b5 = 0
	o = b5
	a2 = b5
	b6 = -1
aY:
	b7 = b6 + 1
	eT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eT <= b7 {
		goto aZ
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(eU+a2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b8 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b8 + 1
a0:
	if o == 0 {
		goto A
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b9 {
		goto A
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ca
	if ca != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	eV = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eW = m.Env.PySet_Add(m, d, eV)
	a = m.M
	if eW == 0 {
		o = ae
		a2 = a2 + 4
		b6 = b7
		goto aY
	}
	cb = ae
	cc = c
aW:
	Fn7968(m, cb)
	a = m.M
	cd = 0
	bg = cd
	bh = ad
	bi = c
	bj = cd
	bk = 924
	bl = e
	bm = d
	bn = cc
	goto L
aU:
	eM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(eM)))
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bZ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bZ + 1
a1:
	b0 = 0
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[108])))
	eP = m.Env.PyDict_SetItem(m, e, eO, A)
	a = m.M
	if !(b0 <= eP) {
		dy = b0
		dz = c
		dA = 920
		dB = e
		dC = A
		goto aF
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto m
aZ:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto U
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if o == 0 {
		goto B
	}
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto B
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	a3 = 0
	B = m.Env.PySet_New(m, a3)
	a = m.M
	if B == 0 {
		g = d
		h = 925
		goto a
	}
	eX = m.G26
	eY = m.Env.PySet_Add(m, B, eX)
	a = m.M
	if eY < 0 {
		a8 = a3
		goto C
	}
	p = m.Env.PyObject_RichCompare(m, d, B, int32(2))
	a = m.M
	if p == 0 {
		a8 = a3
		goto C
	}
	eZ = m.G22
	if p == eZ {
		goto V
	}
	e0 = m.G21
	if p == e0 {
		goto V
	}
	e1 = m.G5
	if p != e1 {
		goto a2
	}
V:
	e2 = m.G22
	a4 = base.B2i32(p == e2)
a3:
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	ck = 0
	if a4 < ck {
		a8 = ck
		goto C
	}
	cl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cl {
		goto X
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cm
	if cm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	if a4 == 0 {
		goto a4
	}
	cn = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[109])))
	e5 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[110])))
	e6 = m.Env.PyDict_SetItem(m, e, e4, e5)
	a = m.M
	if 0 <= e6 {
		goto c
	}
	g = d
	h = 926
	goto a
C:
	r = d
	s = c
	t = a8
	u = 925
	v = e
	w = B
	goto b
a2:
	e3 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	a4 = e3
	goto a3
D:
	r = d
	s = c
	t = a7
	u = 927
	v = e
	w = C
	goto b
Y:
	r = d
	s = c
	t = cW
	u = 929
	v = e
	w = D
	goto b
Z:
	r = d
	s = c
	t = cV
	u = 931
	v = e
	w = E
	goto b
aa:
	r = d
	s = c
	t = cU
	u = 933
	v = e
	w = F
	goto b
ab:
	r = d
	s = c
	t = cT
	u = 935
	v = e
	w = G
	goto b
c:
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cS + 1
a5:
	Y = d
	Z = c
	aa = e
	ab = e
	goto v
a4:
	a5 = 0
	C = m.Env.PySet_New(m, a5)
	a = m.M
	if C == 0 {
		g = d
		h = 927
		goto a
	}
	e7 = m.G24
	e8 = m.Env.PySet_Add(m, C, e7)
	a = m.M
	if e8 < 0 {
		a7 = a5
		goto D
	}
	q = m.Env.PyObject_RichCompare(m, d, C, int32(2))
	a = m.M
	if q == 0 {
		a7 = a5
		goto D
	}
	e9 = m.G22
	if q == e9 {
		goto ac
	}
	fa = m.G21
	if q == fa {
		goto ac
	}
	fb = m.G5
	if q != fb {
		goto a6
	}
ac:
	fc = m.G22
	a6 = base.B2i32(q == fc)
a7:
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto ad
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	cq = 0
	if a6 < cq {
		a7 = cq
		goto D
	}
	cr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cr {
		goto ae
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cs
	if cs != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ae:
	if a6 == 0 {
		goto a8
	}
	ct = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[109])))
	ff = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[111])))
	fg = m.Env.PyDict_SetItem(m, e, fe, ff)
	a = m.M
	if 0 <= fg {
		goto c
	}
	g = d
	h = 928
	goto a
a6:
	fd = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	a6 = fd
	goto a7
a8:
	cu = 0
	D = m.Env.PySet_New(m, cu)
	a = m.M
	if D == 0 {
		g = d
		h = 929
		goto a
	}
	fh = m.G25
	fi = m.Env.PySet_Add(m, D, fh)
	a = m.M
	if fi < 0 {
		cW = cu
		goto Y
	}
	cv = 0
	fj = m.Env.PyObject_RichCompare(m, d, D, int32(2))
	a = m.M
	cw = Fn8153(m, fj)
	a = m.M
	if cw < cv {
		cW = cv
		goto Y
	}
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cx {
		goto af
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cy
	if cy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	if cw == 0 {
		goto a9
	}
	cz = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[109])))
	fl = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[112])))
	fm = m.Env.PyDict_SetItem(m, e, fk, fl)
	a = m.M
	if 0 <= fm {
		goto c
	}
	g = d
	h = 930
	goto a
a9:
	cA = 0
	E = m.Env.PySet_New(m, cA)
	a = m.M
	if E == 0 {
		g = d
		h = 931
		goto a
	}
	fn = m.G42
	fo = m.Env.PySet_Add(m, E, fn)
	a = m.M
	if fo < 0 {
		cV = cA
		goto Z
	}
	cB = 0
	fp = m.Env.PyObject_RichCompare(m, d, E, int32(2))
	a = m.M
	cC = Fn8153(m, fp)
	a = m.M
	if cC < cB {
		cV = cB
		goto Z
	}
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cD {
		goto ag
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cE
	if cE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	if cC == 0 {
		goto ba
	}
	cF = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[109])))
	fr = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[113])))
	fs = m.Env.PyDict_SetItem(m, e, fq, fr)
	a = m.M
	if 0 <= fs {
		goto c
	}
	g = d
	h = 932
	goto a
ba:
	cG = 0
	F = m.Env.PySet_New(m, cG)
	a = m.M
	if F == 0 {
		g = d
		h = 933
		goto a
	}
	ft = m.G28
	fu = m.Env.PySet_Add(m, F, ft)
	a = m.M
	if fu < 0 {
		cU = cG
		goto aa
	}
	cH = 0
	fv = m.Env.PyObject_RichCompare(m, d, F, int32(2))
	a = m.M
	cI = Fn8153(m, fv)
	a = m.M
	if cI < cH {
		cU = cH
		goto aa
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cJ {
		goto ah
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cK
	if cK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ah:
	if cI == 0 {
		goto bb
	}
	cL = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[109])))
	fx = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[114])))
	fy = m.Env.PyDict_SetItem(m, e, fw, fx)
	a = m.M
	if 0 <= fy {
		goto c
	}
	g = d
	h = 934
	goto a
bb:
	cM = 0
	G = m.Env.PySet_New(m, cM)
	a = m.M
	if G == 0 {
		g = d
		h = 935
		goto a
	}
	fz = m.G5
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	fB = m.Env.PySet_Add(m, G, fA)
	a = m.M
	if fB < 0 {
		cT = cM
		goto ab
	}
	cN = 0
	fC = m.Env.PyObject_RichCompare(m, d, G, int32(2))
	a = m.M
	cO = Fn8153(m, fC)
	a = m.M
	if cO < cN {
		cT = cN
		goto ab
	}
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cP {
		goto ai
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cQ
	if cQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ai:
	if cO == 0 {
		goto c
	}
	cR = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[109])))
	fE = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[115])))
	fF = m.Env.PyDict_SetItem(m, e, fD, fE)
	a = m.M
	if 0 <= fF {
		goto c
	}
	g = d
	h = 936
	goto a
aP:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto bc
	}
	fI = m.G13
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_GivenExceptionMatches(m, c3, fJ)
	a = m.M
	if fK == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	c4 = Fn8003(m, a9)
	a = m.M
	if c4 == 0 {
		goto N
	}
	l = c4
	goto Q
aQ:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto bd
	}
	fN = m.G13
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_GivenExceptionMatches(m, c7, fO)
	a = m.M
	if fP == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	c8 = Fn8003(m, ba)
	a = m.M
	if c8 == 0 {
		goto k
	}
	H = c8
	goto R
aR:
	da = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < da {
		goto aj
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = db
	if db != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	if c9 == 0 {
		goto be
	}
	fQ = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[116])))
	fR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if dd == 0 {
		goto bf
	}
	de = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, f, dc)
	a = m.M
	if de == 0 {
		goto k
	}
	I = de
E:
	fS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fT = m.G27
	if fS == fT {
		goto bg
	}
	U = 0
	ah = l
	dl = -2147483647
	dm = b + 60
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	J = Fn7993(m, ah, dm, dl)
	a = m.M
	if U == 0 {
		goto F
	}
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dn {
		goto F
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = do
	if do != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dp {
		goto ak
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dq
	if dq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	dr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dr {
		goto al
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ds
	if ds != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
al:
	dt = 0
	if J != 0 {
		goto bi
	}
	du = 0
	V = dt
	x = f
	W = du
	X = du
	goto d
be:
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		I = f
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dg + 1
	I = f
	goto E
bf:
	df = m.Env.PyObject_GetAttr(m, f, dc)
	a = m.M
	if df == 0 {
		goto k
	}
	I = df
	goto E
bg:
	bb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dh {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dh + 1
bj:
	di = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < di {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = di + 1
bk:
	dj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dj {
		goto am
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dk
	if dk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
am:
	U = bc
	ah = bb
	dl = 2
	dm = b + 56
	goto bh
bi:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fU <= bd {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bd + 1
	fV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fV+bd<<2))) = J
	aw = 0
G:
	dx = 0
	if aw == dx {
		k = f
		z = cY
		goto aL
	}
	V = dt
	x = f
	W = dx
	X = J
	goto d
bl:
	be = m.Env.PyList_Append(m, c, J)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dv {
		aw = be
		goto G
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dw
	if dw != 0 {
		aw = be
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aw = be
	goto G
}
func Fn8287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, dx, b, a0, al, a1, aD, a2, aE, a3, aF, a4, dy, dz, aG, a5 int32
	var aH, a6, aI, a7, am, dA, dB, dC, dD, dE, a8, a9, aJ, aK, dF, aL int32
	var aM, N, O, dG, dH, dI, dJ, ba, P, ae, c, Q, bb, bc, l, bd int32
	var dK, dL, be, bf, an, dM, bg, af, g, bh, aN, aO, r, h, f, e int32
	var dN, dO, bi, dP, aP, bj, aQ, bk, aR, bl, aS, bm, bn, dQ, dR, dS int32
	var bo, bp, bq, i, br, bs, dT, dU, dV, bt, dW, dX, dY, dZ, bu, d0 int32
	var d1, d2, d3, d4, d5, d6, bv, bw, bx, by, d7, d8, bz, o, bA, bB int32
	var d9, ea, eb, ec, bC, aT, ed, ee, ef, eg, bD, eh, ei, ej, bE, bF int32
	var bG, d, ao, bH, bI, bJ, ek, el, j, bK, bL, bM, bN, bO, bP, bQ int32
	var em, en, bR, eo, ep, eq, R, bS, er, es, p, bT, bU, bV, bW, bX int32
	var bY, et, eu, n, bZ, aU, b0, b1, b2, b3, b4, ag, ap, ev, ew, b5 int32
	var b6, b7, ex, ey, b8, ez, eA, eB, S, eC, eD, q, b9, ca, cb, cc int32
	var eE, eF, eG, eH, cd, ce, cf, cg, ch, ci, eI, eJ, T, cj, ck, cl int32
	var cm, eK, eL, eM, cn, co, U, eN, cp, eO, eP, cq, eQ, eR, eS, s int32
	var aq, cr, eT, eU, cs, eV, eW, eX, k, ct, cu, eY, ah, eZ, e0, aV int32
	var e1, e2, e3, t, cv, e4, e5, e6, e7, e8, aW, cw, cx, cy, cz, e9 int32
	var ai, cA, cB, cC, ar, cD, fa, fb, cE, cF, cG, cH, cI, cJ, cK, V int32
	var W, cL, cM, v, w, x, y, z, A, B, cN, C, D, X, as, at int32
	var au, av, E, F, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, aX int32
	var cZ, aY, c0, c1, c2, c3, c4, G, H, I, J, K, L, c5, Y, Z int32
	var aa, ab, ac, ad, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, u, aw, dk, dl, ax, dm, dn, ay, do, dp, aj, az, fc, fd int32
	var fe, aA, dq, dr, aB, ds, dt, aC, du, dv, dw, ak int32
	var ff, fg int64
	_, _ = dC, fe
	aZ = 0
	dx = m.G0
	b = dx - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a0 = m.G1
	ff = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fg
	if l3 == aZ {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto f
	}
	if al == 0 {
		goto G
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 75522
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 27185
	dA = m.G10
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, am+122245, b)
	a = m.M
g:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aB == 0 {
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ds {
		goto n
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dt
	if dt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
n:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC == 0 {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < du {
		goto o
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dv
	if dv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
o:
	dw = m.G1
	Fn8000(m, dw+75482, 2078, dw+3548)
	a = m.M
	ak = 0
h:
	m.G0 = b + 96
	return ak
f:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aA == 0 {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dq {
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dr
	if dr != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az + 75522
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az + 27185
	fc = m.G10
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, az+122245, b+32)
	a = m.M
	goto f
as:
	aj = O + 2
	goto d
at:
	aj = O + 3
	goto d
au:
	aj = l2 + aK
	goto d
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q != 0 {
		goto av
	}
	bb = m.G1
	Fn8000(m, bb+75482, 2089, bb+3548)
	a = m.M
	u = 0
j:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dm {
		goto q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dn
	if dn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
q:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay == 0 {
		ak = u
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < do {
		ak = u
		goto h
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dp
	if dp != 0 {
		ak = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	ak = u
	goto h
J:
	a8 = 3
	a9 = l2 & a8
	if a9 == a8 {
		aM = l2
		goto aw
	}
	aJ = b + 80 + l2<<2
	aK = 0
ax:
	dF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dF == 0 {
		goto au
	}
	aL = aK + 1
	if a9^aL != 3 {
		aJ = aJ + 4
		aK = aL
		goto ax
	}
	aM = l2 + aL
aw:
	if uint32(l2) < 3 {
		goto i
	}
	N = b + 80 + aM<<2
	O = aM
ay:
	dG = *(*int32)(unsafe.Add(a, uint32(N)))
	if dG == 0 {
		aj = O
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if dH != 0 {
		goto az
	}
	aj = O + 1
	goto d
ap:
	dD = m.G1
	dE = Fn8137(m, l3, a1, b+64, b+80, l2, al, dD+75522)
	a = m.M
	if dE < 0 {
		goto f
	}
	goto J
G:
	if l2 != 3 {
		goto ar
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a5 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a5 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a6 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a6 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a7 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a7 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	goto i
H:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a4 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	dy = m.G1
	dz = Fn8137(m, l3, a1, b+64, b+80, l2, al, dy+75522)
	a = m.M
	if dz < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto J
I:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a3 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a3 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	goto H
aq:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a2 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a2 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	goto I
az:
	dI = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if dI == 0 {
		goto as
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if dJ == 0 {
		goto at
	}
	ba = O + 4
	if ba != 3 {
		N = N + 16
		O = ba
		goto ay
	}
	goto i
av:
	bc = 0
	l = m.Env.PyList_New(m, bc)
	a = m.M
	if l != 0 {
		goto aG
	}
	cZ = 2090
aH:
	aY = 0
	c0 = cZ
	c1 = aY
	c2 = aY
	c3 = aY
aI:
	c4 = 0
	G = c0
	H = c4
	I = c4
	J = c1
	K = c2
	L = c3
a:
	c5 = m.G1
	Fn8000(m, c5+75482, G, c5+3548)
	a = m.M
	Y = H
	Z = I
	aa = bc
	ab = J
	ac = K
	ad = L
K:
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c6 {
		goto L
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c7
	if c7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	if l == 0 {
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c8 {
		goto r
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c9
	if c9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if ab == 0 {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < da {
		goto s
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = db
	if db != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	if ac == 0 {
		goto t
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dc {
		goto t
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dd
	if dd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	if ad == 0 {
		goto u
	}
	de = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < de {
		goto u
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = df
	if df != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	if Z == 0 {
		goto v
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dg {
		goto v
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dh
	if dh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
v:
	if Y == 0 {
		u = aa
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < di {
		u = aa
		goto j
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dj
	if dj != 0 {
		u = aa
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	u = aa
	goto j
aG:
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dK = m.G28
	if bd == dK {
		goto aJ
	}
	dL = m.G29
	if bd != dL {
		goto aK
	}
aJ:
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		bf = 0
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
	bf = 0
aL:
	g = ae
	bh = bf
	aN = 0
aM:
	aO = 0
	r = bh
	h = aO
	f = aO
	e = aO
w:
	if aN != 0 {
		goto aN
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dO = m.G28
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dN != dO {
		goto aO
	}
	if bi <= r {
		goto k
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(dP+r<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if bj < 1073741824 {
		aR = aP
		bl = bj
		goto M
	}
	aS = aP
N:
	d = aS
	ao = r + 1
aP:
	if h == 0 {
		goto x
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto x
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, el, b+64, int32(-2147483646), int32(0))
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	bM = 0
	if j != 0 {
		goto aR
	}
	cL = 2092
	cM = f
aS:
	v = g
	w = cL
	x = d
	y = cM
	z = e
	A = 0
	B = bM
b:
	cN = 0
	C = cN
	D = cN
	X = v
	as = w
	at = x
	au = y
	av = z
	E = A
	F = B
y:
	cO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cO {
		goto P
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cP
	if cP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
P:
	if C == 0 {
		goto z
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cQ {
		goto z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cR
	if cR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	if D == 0 {
		goto A
	}
	cS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cS {
		goto A
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cT
	if cT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if F == 0 {
		goto B
	}
	cU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cU {
		goto B
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cV
	if cV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	if E == 0 {
		goto C
	}
	cW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cW {
		goto C
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cX
	if cX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	cY = m.G1
	Fn8000(m, cY+75482, as, cY+3548)
	a = m.M
	aX = 0
	Y = aX
	Z = aX
	aa = aX
	ab = at
	ac = au
	ad = av
	goto K
aK:
	an = m.Env.PyObject_GetIter(m, ae)
	a = m.M
	if an == 0 {
		cZ = 2091
		goto aH
	}
	dM = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dM)+112))
	if bg != 0 {
		g = an
		bh = -1
		aN = bg
		goto aM
	}
	af = 0
	v = an
	w = 2091
	x = af
	y = af
	z = af
	A = af
	B = af
	goto b
Q:
	cL = bS
	cM = j
	goto aS
c:
	v = g
	w = V
	x = d
	y = j
	z = n
	A = W
	B = 0
	goto b
R:
	C = cH
	D = 0
	X = g
	as = cI
	at = d
	au = j
	av = n
	E = cJ
	F = cK
	goto y
S:
	cH = cE
	cI = cF
	cJ = cG
	cK = 0
	goto R
T:
	V = 2102
	W = U
	goto c
k:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto U
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto aT
	}
	c0 = 2104
	c1 = h
	c2 = f
	c3 = e
	goto aI
aN:
	bm = m.T0[aN].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if bm != 0 {
		d = bm
		ao = r
		goto aP
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto k
	}
	dQ = m.G18
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = Fn8024(m, bn, dR)
	a = m.M
	if dS != 0 {
		goto aU
	}
	bo = 0
	v = g
	w = 2091
	x = h
	y = f
	z = e
	A = bo
	B = bo
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(aR))) = bl + 1
	aS = aR
	goto N
aO:
	if bi <= r {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g+16+r<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bk {
		aS = aQ
		goto N
	}
	aR = aQ
	bl = bk
	goto M
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aT:
	br = 0
	bs = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[109])))
	dU = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[120])))
	dV = m.Env.PyDict_SetItem(m, i, dT, dU)
	a = m.M
	if dV < br {
		bG = br
		goto V
	}
	bt = 0
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[121])))
	dY = m.Env.PyDict_SetItem(m, i, dX, Q)
	a = m.M
	if dY < bt {
		bG = bt
		goto V
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dZ == 0 {
		goto W
	}
	bu = 0
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[122])))
	d2 = m.Env.PyDict_SetItem(m, i, d1, l)
	a = m.M
	if bu <= d2 {
		goto W
	}
	G = 2106
	H = bu
	I = i
	J = h
	K = f
	L = e
	goto a
V:
	v = i
	w = 2104
	x = h
	y = f
	z = e
	A = bG
	B = 0
	goto b
W:
	d3 = m.G22
	if P == d3 {
		goto X
	}
	d4 = m.G21
	if P == d4 {
		goto X
	}
	d5 = m.G5
	if P != d5 {
		goto aV
	}
X:
	d6 = m.G22
	bx = base.B2i32(P == d6)
aW:
	if bx == 0 {
		goto aX
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bz = 0
	o = m.Env.PyObject_VectorcallMethod(m, d8, b+64, int32(-2147483646), bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto Y
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if o != 0 {
		goto aZ
	}
	G = 2109
	H = bz
	I = i
	J = h
	K = f
	L = e
	goto a
aV:
	bv = 0
	bw = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if bv <= bw {
		bx = bw
		goto aW
	}
	G = 2108
	H = bv
	I = i
	J = h
	K = f
	L = e
	goto a
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bF + 1
a0:
	Y = bE
	Z = i
	aa = i
	ab = h
	ac = f
	ad = e
	goto K
aa:
	if bD == 0 {
		goto ab
	}
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[124])))
	ej = m.Env.PyDict_SetItem(m, i, ei, o)
	a = m.M
	if 0 <= ej {
		goto ab
	}
	G = 2111
	H = o
	I = i
	J = h
	K = f
	L = e
	goto a
aX:
	aT = 0
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[124])))
	ef = m.G21
	eg = m.Env.PyDict_SetItem(m, i, ee, ef)
	a = m.M
	if aT <= eg {
		bE = aT
		goto Z
	}
	G = 2113
	H = aT
	I = i
	J = h
	K = f
	L = e
	goto a
aZ:
	d9 = m.G22
	if o == d9 {
		goto ac
	}
	ea = m.G21
	if o == ea {
		goto ac
	}
	eb = m.G5
	if o != eb {
		goto a1
	}
ac:
	ec = m.G22
	bD = base.B2i32(o == ec)
	goto aa
a1:
	bC = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bC {
		bD = bC
		goto aa
	}
	G = 2110
	H = o
	I = i
	J = h
	K = f
	L = e
	goto a
ab:
	bE = o
	goto Z
aR:
	if f == 0 {
		goto D
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
a2:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	em = m.G9
	en = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[125])))
	if bQ == em {
		goto a3
	}
	eo = m.G33
	if bQ != eo {
		goto a4
	}
a3:
	ep = Fn8158(m, d, bR)
	a = m.M
	R = ep
a5:
	bS = 2093
	if R != 0 {
		goto a6
	}
	v = g
	w = bS
	x = d
	y = j
	z = e
	A = c
	B = bM
	goto b
a4:
	eq = m.Env.PyObject_GetItem(m, d, bR)
	a = m.M
	R = eq
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	p = m.Env.PyObject_VectorcallMethod(m, es, b+64, int32(-2147483646), int32(0))
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto ad
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		goto ae
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	if p == 0 {
		goto Q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bX + 1
a7:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	n = m.Env.PyObject_VectorcallMethod(m, eu, b+64, int32(-2147483647), bY)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bZ {
		goto E
	}
	aU = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		b1 = aU
		goto a8
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto E
	}
	b1 = b0
a8:
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b2
	if b2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if n == 0 {
		goto Q
	}
	if e == 0 {
		goto F
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto F
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	ag = 0
	ap = 2094
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[127])))
	b5 = m.Env.PySequence_Contains(m, n, ew)
	a = m.M
	if b5 < ag {
		V = ap
		W = ag
		goto c
	}
	if b5 != 0 {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
a9:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ex = m.G9
	ey = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[125])))
	if b7 == ex {
		goto ba
	}
	ez = m.G33
	if b7 != ez {
		goto bb
	}
ba:
	eA = Fn8158(m, d, b8)
	a = m.M
	S = eA
bc:
	if S != 0 {
		goto bd
	}
	v = g
	w = ap
	x = d
	y = j
	z = n
	A = ag
	B = c
	goto b
e:
	U = 0
	eN = m.Env.PyDict_SetItem(m, Q, j, n)
	a = m.M
	if U <= eN {
		goto be
	}
	V = 2096
	W = U
	goto c
bb:
	eB = m.Env.PyObject_GetItem(m, d, b8)
	a = m.M
	S = eB
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, eD, b+64, int32(-2147483646), int32(0))
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto af
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cb {
		goto ag
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cc
	if cc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	if q == 0 {
		V = ap
		W = ag
		goto c
	}
	eE = m.G22
	if q == eE {
		goto ah
	}
	eF = m.G21
	if q == eF {
		goto ah
	}
	eG = m.G5
	if q != eG {
		goto bf
	}
ah:
	eH = m.G22
	cf = base.B2i32(q == eH)
bg:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto ai
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	if cf == 0 {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	T = m.Env.PyObject_VectorcallMethod(m, eJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto aj
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	cl = 2095
	if T == 0 {
		V = cl
		W = ag
		goto c
	}
	cm = 0
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[127])))
	eM = m.Env.PyObject_SetItem(m, n, eL, T)
	a = m.M
	if eM < cm {
		cE = T
		cF = cl
		cG = cm
		goto S
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cn {
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = co
	if co != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
bf:
	cd = 0
	ce = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cd <= ce {
		cf = ce
		goto bg
	}
	cH = q
	cI = ap
	cJ = 0
	cK = cd
	goto R
be:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eO = m.G9
	eP = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[125])))
	if cp == eO {
		goto bi
	}
	eQ = m.G33
	if cp != eQ {
		goto bj
	}
bi:
	eR = Fn8158(m, d, cq)
	a = m.M
	s = eR
bk:
	aq = 2098
	if s == 0 {
		V = aq
		W = U
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eT = m.G9
	eU = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[109])))
	if cr == eT {
		goto bl
	}
	eV = m.G33
	if cr != eV {
		goto bm
	}
bl:
	eW = Fn8158(m, s, cs)
	a = m.M
	k = eW
bn:
	if k == 0 {
		cE = s
		cF = aq
		cG = U
		goto S
	}
	ct = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ct {
		goto ak
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cu
	if cu != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	eY = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[130])))
	eZ = m.G5
	if ah != eZ {
		goto bo
	}
	e0 = m.G5
	if k != e0 {
		goto l
	}
	ai = 0
m:
	cA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cA {
		goto al
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cB
	if cB != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	if ai == 0 {
		r = ao
		h = d
		f = j
		e = n
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cC <= ar {
		goto am
	}
	if ar <= cC>>1 {
		goto am
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cD + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ar + 1
	fa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(fa+ar<<2))) = j
	r = ao
	h = d
	f = j
	e = n
	goto w
bj:
	eS = m.Env.PyObject_GetItem(m, d, cq)
	a = m.M
	s = eS
	goto bk
bm:
	eX = m.Env.PyObject_GetItem(m, s, cs)
	a = m.M
	k = eX
	goto bn
bq:
	e9 = m.Env.PyUnicode_Equal(m, k, ah)
	a = m.M
	ai = base.B2i32(e9 == 0)
	goto m
l:
	t = m.Env.PyObject_RichCompare(m, k, ah, int32(3))
	a = m.M
	if t != 0 {
		goto br
	}
	cv = 0
	C = cv
	D = k
	X = g
	as = aq
	at = d
	au = j
	av = n
	E = U
	F = cv
	goto y
bo:
	aV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e1 = m.G25
	if aV == e1 {
		goto l
	}
	e2 = m.G24
	if aV != e2 {
		goto bs
	}
	if k != ah {
		goto l
	}
	ai = 0
	goto m
bs:
	e3 = m.G26
	if aV != e3 {
		goto l
	}
	if k != ah {
		goto bq
	}
	ai = 0
	goto m
br:
	e4 = m.G22
	if t == e4 {
		goto an
	}
	e5 = m.G21
	if t == e5 {
		goto an
	}
	e6 = m.G5
	if t != e6 {
		goto bt
	}
an:
	e7 = m.G22
	aW = base.B2i32(t == e7)
bu:
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cw {
		goto ao
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cx
	if cx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	cy = 0
	if cy <= aW {
		ai = aW
		goto m
	}
	cz = 0
	C = cz
	D = k
	X = g
	as = aq
	at = d
	au = j
	av = n
	E = cz
	F = cy
	goto y
bt:
	e8 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aW = e8
	goto bu
am:
	fb = m.Env.PyList_Append(m, l, j)
	a = m.M
	if fb != -1 {
		r = ao
		h = d
		f = j
		e = n
		goto w
	}
	goto T
	goto T
}
func Fn9787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, dV, b, dW, aR, aS, by, aT, dX, dY, F, aC, dZ, d0, d1, aD int32
	var bz, n, d2, bA, d3, aU, d4, Y, bB, aE, d5, d6, d7, bC, bD, bE int32
	var d8, d9, ea, bF, eb, ec, bG, w, bH, o, bI, ed, ee, bJ, bK, aF int32
	var bL, bM, ef, bN, k, aV, bO, bP, i, eg, eh, bQ, S, ei, aW, bR int32
	var aX, bS, aY, bT, ej, aZ, a0, bU, bV, ek, el, em, bW, bX, bY, bZ int32
	var b0, d, b1, b2, b3, b4, en, eo, s, b5, b6, a1, ep, eq, er, es int32
	var b7, b8, b9, ca, et, eu, ev, cb, ew, ex, G, ey, cc, cd, H, I int32
	var a2, a3, ce, cf, c, cg, ez, a4, eA, Z, ch, ci, eB, eC, eD, cj int32
	var aG, ck, e, cl, l, cm, cn, co, aa, a5, cp, eE, aH, eF, eG, aI int32
	var cq, a6, eH, j, cr, a7, eI, eJ, eK, E, eL, eM, cs, ct, cu, eN int32
	var cv, a8, eO, eP, eQ, cw, cx, eR, eS, f, cy, cz, cA, T, U, V int32
	var W, a9, cB, cC, ab, cD, cE, cF, cG, cH, cI, cJ, eT, cK, eU, eV int32
	var eW, eX, cL, eY, eZ, cM, e0, cN, cO, cP, ba, J, cQ, e1, e2, bb int32
	var bc, cR, cS, e3, aJ, aK, aL, bd, be, e4, e5, e6, x, y, z, A int32
	var B, ac, ad, ae, af, ag, cT, cU, K, ah, ai, aj, cV, cW, X, g int32
	var cX, cY, cZ, p, q, e7, e8, bf, c0, e9, bg, bh, c1, fa, c2, fb int32
	var bi, fc, bj, c3, fd, bk, fe, ff, bl, c4, c5, bm, c6, bn, c7, c8 int32
	var fg, fh, fi, aM, c9, da, db, dc, dd, de, fj, fk, fl, h, fm, fn int32
	var ak, al, df, am, dg, dh, di, aN, fo, fp, fq, fr, fs, dj, dk, dl int32
	var ft, fu, fv, C, dm, dn, do, fw, bo, L, an, dp, fx, dq, dr, fy int32
	var fz, fA, aO, ds, dt, fB, fC, fD, fE, bp, du, dv, fF, fG, fH, aP int32
	var dw, dx, dy, dz, dA, t, u, dB, dC, dD, dE, fI, bq, br, bs, N int32
	var O, D, P, Q, R, dF, dG, bt, bu, bv, dH, dI, bw, ao, ap, aq int32
	var ar, as, at, dJ, au, av, aw, ax, ay, az, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, r, v, aQ, dT, dU, aA, aB int32
	var fJ int64
	_, _, _, _, _, _, _ = d1, d7, eW, ft, fv, fA, fE
	bx = 0
	dV = m.G0
	b = dV - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bx
	dW = m.G1
	fJ = *(*int64)(unsafe.Add(a, uint32(dW)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fJ
	if l3 == bx {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto f
	}
	if aR == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE + 55578
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE + 122704
	d5 = m.G10
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, aE+122245, b+80)
	a = m.M
f:
	dS = m.G1
	Fn9731(m, dS+55559, 150, dS+3107)
	a = m.M
	aA = b
	aB = 0
i:
	m.G0 = aA + 176
	return aB
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+136))
	if aQ == 0 {
		aA = r
		aB = v
		goto i
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dT {
		aA = r
		aB = v
		goto i
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dU
	if dU != 0 {
		aA = r
		aB = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	aA = r
	aB = v
	goto i
F:
	if ay == 0 {
		goto n
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dK {
		goto n
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dL
	if dL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
n:
	if av == 0 {
		goto o
	}
	dM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dM {
		goto o
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dN
	if dN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	if aw == 0 {
		goto p
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dO {
		goto p
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dP
	if dP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	if au == 0 {
		r = ax
		v = az
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dQ {
		r = ax
		v = az
		goto b
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dR
	if dR != 0 {
		r = ax
		v = az
		goto b
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	r = ax
	v = az
	goto b
g:
	dJ = m.G1
	Fn9731(m, dJ+55559, at, dJ+3107)
	a = m.M
	au = ao
	av = ap
	aw = aq
	ax = ar
	ay = as
	az = 0
	goto F
G:
	bw = 0
	ao = dH
	ap = bw
	aq = bw
	ar = b
	as = bw
	at = dI
	goto g
H:
	dH = 0
	dI = 152
	goto G
ao:
	eb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+87)))
	if ec&32 == 0 {
		goto ap
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bG {
		c = n
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bG + 1
	c = n
I:
	cg = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[132])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[133])))
	eA = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ez, a4, eA)
	a = m.M
	if Z == 0 {
		goto aq
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		aG = Z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ch + 1
	aG = Z
J:
	ck = 0
	e = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if e != 0 {
		goto ar
	}
	cy = aG
	cz = ck
	cA = 0
as:
	T = cy
	U = cz
	V = cA
	W = 0
q:
	a9 = 161
	cB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cB {
		x = U
		y = V
		z = c
		A = W
		B = a9
		goto c
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cC
	if cC != 0 {
		x = U
		y = V
		z = c
		A = W
		B = a9
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	x = U
	y = V
	z = c
	A = W
	B = a9
c:
	if A == 0 {
		K = x
		ah = y
		ai = z
		aj = B
		goto r
	}
	ac = x
	ad = y
	ae = z
	af = A
	ag = B
K:
	cT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cT {
		K = ac
		ah = ad
		ai = ae
		aj = ag
		goto r
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cU
	if cU != 0 {
		K = ac
		ah = ad
		ai = ae
		aj = ag
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	K = ac
	ah = ad
	ai = ae
	aj = ag
r:
	if K == 0 {
		goto s
	}
	cV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cV {
		goto s
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cW
	if cW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	X = 0
	if ah != 0 {
		N = X
		O = X
		D = ah
		P = ai
		Q = X
		R = aj
		goto d
	}
	ao = X
	ap = X
	aq = X
	ar = b
	as = ai
	at = aj
	goto g
at:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto au
	}
	d8 = m.G13
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bE, d9)
	a = m.M
	if ea == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	bF = Fn9733(m, aU)
	a = m.M
	if bF != 0 {
		r = b
		v = bF
		goto b
	}
	goto H
av:
	if F == 0 {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto f
t:
	d2 = m.G5
	if n != d2 {
		goto ao
	}
	bA = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[132])))
	aU = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[133])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aU, d4)
	a = m.M
	if Y == 0 {
		goto at
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bB {
		r = b
		v = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bB + 1
	r = b
	v = Y
	goto b
D:
	if l2 != 1 {
		goto an
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bz {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bz + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aD
	n = aD
	goto t
E:
	aT = 0
	dX = m.G1
	dY = Fn9773(m, l3, l1+l2<<2, b+144, aT, b+136, l2, aR, dX+55578, aT)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dY < aT {
		goto av
	}
	if l2 != 0 {
		n = F
		goto t
	}
	if F != 0 {
		n = F
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC + 55578
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC + 122704
	dZ = m.G10
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, aC+122245, b+112)
	a = m.M
	goto f
am:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < by {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = by + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	goto E
L:
	bv = 0
	ao = bv
	ap = bv
	aq = bv
	ar = b
	as = c
	at = 161
	goto g
u:
	ao = bt
	ap = f
	aq = 0
	ar = b
	as = bu
	at = 164
	goto g
d:
	dF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dF {
		goto M
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dG
	if dG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	ao = N
	ap = Q
	aq = O
	ar = b
	as = P
	at = R
	goto g
N:
	cZ = 0
	p = cZ
	q = cZ
ay:
	if cY == 0 {
		goto az
	}
	e7 = m.Env.PyDict_Size(m, g)
	a = m.M
	if cX != e7 {
		goto aA
	}
	e8 = m.Env.PyDict_Next(m, g, b+140, b+144, b+172)
	a = m.M
	if e8 == 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	c0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c0 {
		bg = bf
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c0 + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bg = e9
aB:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	c1 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < c1 {
		t = bg
		u = bh
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = c1 + 1
	fa = *(*int32)(unsafe.Add(a, uint32(b)+172))
	t = bg
	u = fa
e:
	if p == 0 {
		goto v
	}
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		goto v
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if q == 0 {
		goto w
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dD {
		goto w
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dE
	if dE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	fI = m.Env.PyObject_SetAttr(m, f, t, u)
	a = m.M
	if fI != -1 {
		p = t
		q = u
		goto ay
	}
	N = u
	O = t
	D = g
	P = c
	Q = f
	R = 165
	goto d
O:
	g = J
	cX = 0
	cY = 0
	goto N
ap:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		dH = 0
		dI = 158
		goto G
	}
	bH = 158
	o = m.Env.PyObject_Dir(m, n)
	a = m.M
	if o != 0 {
		goto aC
	}
	bL = 0
aD:
	bM = 0
	ac = bL
	ad = bM
	ae = bM
	af = w
	ag = bH
	goto K
P:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	i = 0
j:
	if aV != 0 {
		goto aE
	}
	eg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eh = m.G28
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eg != eh {
		goto aF
	}
	if bQ <= S {
		goto k
	}
	ei = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ei+S<<2)))
	bR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if bR < 1073741824 {
		aY = aW
		bT = bR
		goto R
	}
	aZ = S
	a0 = aW
S:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ + 1
	d = a0
aG:
	if i == 0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto x
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b3 + 1
aH:
	b4 = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	s = m.Env.PyObject_VectorcallMethod(m, eo, b+144, int32(-2147483646), int32(0))
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto T
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	a1 = 0
	if s == a1 {
		H = d
		I = a1
		goto l
	}
	ep = m.G22
	if s == ep {
		goto U
	}
	eq = m.G21
	if s == eq {
		goto U
	}
	er = m.G5
	if s != er {
		goto aI
	}
U:
	es = m.G22
	b8 = base.B2i32(s == es)
aJ:
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto V
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	if b8 != 0 {
		i = d
		goto j
	}
	et = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et)+87)))
	if eu&16 == 0 {
		goto W
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cb == 0 {
		goto W
	}
	ew = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, n, d)
	a = m.M
	G = ew
aK:
	if G == 0 {
		H = d
		I = a1
		goto l
	}
	ey = m.Env.PyDict_SetItem(m, w, d, G)
	a = m.M
	if ey == 0 {
		goto aL
	}
	H = d
	I = G
l:
	a2 = 158
	a3 = 0
	ce = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ce {
		x = I
		y = k
		z = a3
		A = w
		B = a2
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cf
	if cf != 0 {
		x = I
		y = k
		z = a3
		A = w
		B = a2
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = I
	y = k
	z = a3
	A = w
	B = a2
	goto c
aM:
	ef = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ef)+112))
	if bN != 0 {
		k = aF
		aV = bN
		goto P
	}
	ac = o
	ad = aF
	ae = 0
	af = w
	ag = bH
	goto K
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ed = m.G28
	if bI == ed {
		goto aN
	}
	ee = m.G29
	if bI != ee {
		goto aO
	}
aN:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ + 1
aP:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bK
	k = o
	aV = bK
	goto P
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = -1
	aF = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if aF != 0 {
		goto aM
	}
	bL = o
	goto aD
aQ:
	b0 = 0
	if i == b0 {
		goto aR
	}
	H = i
	I = 0
	goto l
k:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto X
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	if i == 0 {
		goto y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		goto y
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	c = w
	goto I
aE:
	bU = m.T0[aV].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if bU != 0 {
		d = bU
		goto aG
	}
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto k
	}
	ek = m.G18
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = Fn9788(m, bV, el)
	a = m.M
	if em == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
R:
	*(*int32)(unsafe.Add(a, uint32(aY))) = bT + 1
	ej = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aZ = ej
	a0 = aY
	goto S
aF:
	if bQ <= S {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k+16+S<<2)))
	bS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bS {
		aZ = S
		a0 = aX
		goto S
	}
	aY = aX
	bT = bS
	goto R
aR:
	x = 0
	y = k
	z = b0
	A = w
	B = 158
	goto c
aI:
	b7 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= b7 {
		b8 = b7
		goto aJ
	}
	H = d
	I = s
	goto l
W:
	ex = m.Env.PyObject_GetAttr(m, n, d)
	a = m.M
	G = ex
	goto aK
aL:
	cc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cc {
		i = d
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cd
	if cd != 0 {
		i = d
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = d
	goto j
aq:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto aS
	}
	eB = m.G13
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, ci, eC)
	a = m.M
	if eD == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	cj = Fn9733(m, a4)
	a = m.M
	if cj == 0 {
		goto L
	}
	aG = cj
	goto J
aT:
	e4 = m.G1
	e5 = m.G10
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	m.Env.PyErr_SetString(m, e6, e4+24229)
	a = m.M
	x = 0
	y = l
	z = c
	A = e
	B = 161
	goto c
aU:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
	if ab == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cD {
		goto Y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cE
	if cE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Y:
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto Z
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	cH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cH {
		goto aa
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cI
	if cI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cJ
	eT = m.G5
	if c != eT {
		goto aV
	}
	cK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cK + 19817
	eU = m.G4
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, cK+122409, b)
	a = m.M
	eX = m.G5
	bt = cJ
	bu = eX
	goto u
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aG
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
aW:
	l = Fn9722(m, e)
	a = m.M
	if l == 0 {
		T = e
		U = ck
		V = 0
		W = e
		goto q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto ab
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	co = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= co {
		goto aX
	}
	a6 = 0
aY:
	eH = m.G8
	if a6 != 0 {
		goto aZ
	}
	j = eH
a0:
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cr + 1
a1:
	a7 = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[136])))
	eJ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[137])))
	eK = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[138])))
	E = Fn9724(m, j, l, eI, eJ, 0, eK)
	a = m.M
	if E != 0 {
		goto a2
	}
	T = j
	U = 0
	V = l
	W = e
	goto q
aX:
	aa = 0
	a5 = l + 16
	cp = co
a3:
	eE = *(*int32)(unsafe.Add(a, uint32(a5)))
	aH = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	if aa != 0 {
		goto a4
	}
	aI = aH
ac:
	cq = cp + -1
	if cq != 0 {
		aa = aI
		a5 = a5 + 4
		cp = cq
		goto a3
	}
	a6 = aI
	goto aY
a4:
	eF = m.Env.PyType_IsSubtype(m, aa, aH)
	a = m.M
	if eF != 0 {
		aI = aa
		goto ac
	}
	eG = m.Env.PyType_IsSubtype(m, aH, aa)
	a = m.M
	if eG == 0 {
		goto aT
	}
	aI = aH
	goto ac
aZ:
	j = a6
	goto a0
a2:
	if l == e {
		goto a5
	}
	eL = m.G1
	eM = m.Env.PyDict_SetItemString(m, E, eL+95045, e)
	a = m.M
	if eM < 0 {
		T = j
		U = E
		V = l
		W = e
		goto q
	}
a5:
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto ad
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	if ct != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	cu = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	cv = b + 144 | 4
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[139])))
	if a8 != eO {
		goto a6
	}
	cw = 24
a7:
	cx = *(*int32)(unsafe.Add(a, uint32(j+cw)))
	if cx == 0 {
		goto ae
	}
	eR = m.T0[cx].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, cv, -2147483645, 0)
	a = m.M
	f = eR
a8:
	if f != 0 {
		goto aU
	}
	cy = j
	cz = E
	cA = l
	goto as
ae:
	eS = m.Env.PyObject_VectorcallDict(m, j, cv, int32(-2147483645), int32(0))
	a = m.M
	f = eS
	goto a8
a6:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+85)))
	if eP&8 == 0 {
		goto ae
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	cw = eQ
	goto a7
aV:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eY = m.G9
	eZ = m.G1
	if cL == eY {
		goto a9
	}
	cM = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[140])))
	e0 = m.G33
	if cL != e0 {
		goto ba
	}
a9:
	cN = m.Env.PyDict_Size(m, c)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if cO <= 1073741823 {
		goto bb
	}
	aL = c
	bd = cN
	be = 1
af:
	if aL != 0 {
		g = aL
		cX = bd
		cY = be
		goto N
	}
	bt = 0
	bu = c
	goto u
ba:
	if cM == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	ba = 0
	J = m.Env.PyObject_VectorcallMethod(m, cM, b+144, int32(-2147483647), ba)
	a = m.M
	if J == ba {
		bt = ba
		bu = c
		goto u
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e1 = m.G29
	if cQ == e1 {
		goto O
	}
	e2 = m.G28
	if cQ == e2 {
		goto O
	}
	bb = m.Env.PyObject_GetIter(m, J)
	a = m.M
	bc = 0
	cR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cR {
		aJ = bb
		aK = bc
		goto A
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cS
	if cS != 0 {
		aJ = bb
		aK = bc
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aJ = bb
	aK = bc
A:
	aL = aJ
	bd = aK
	be = 0
	goto af
bb:
	cP = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO + cP
	aL = c
	bd = cN
	be = cP
	goto af
bc:
	e3 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	aJ = e3
	aK = 0
	goto A
B:
	N = q
	O = p
	D = g
	P = c
	Q = f
	R = 164
	goto d
C:
	Fn9712(m, C)
	a = m.M
	Fn9712(m, bq)
	a = m.M
	Fn9712(m, br)
	a = m.M
	Fn9712(m, bs)
	a = m.M
	goto B
ag:
	bq = L
	br = an
	bs = 0
	goto C
m:
	fm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+87)))
	if fn&4 == 0 {
		goto bd
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ak != 2 {
		goto be
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+16))
	df = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < df {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = df + 1
bf:
	am = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dg + 1
bg:
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		t = al
		u = am
		goto e
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di != 0 {
		t = al
		u = am
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = al
	u = am
	goto e
ah:
	au = q
	av = f
	aw = p
	ax = b
	ay = c
	az = f
	goto F
aA:
	fj = m.G1
	fk = m.G6
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	m.Env.PyErr_SetString(m, fl, fj+48271)
	a = m.M
	goto B
a:
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		goto ai
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dd
	if dd != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < de {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = de + 1
	goto ah
az:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fb = m.G29
	if c2 != fb {
		goto bh
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+140))
	fc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fc <= bi {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bi + 1
	bj = *(*int32)(unsafe.Add(a, uint32(g+16+bi<<2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if c3 < 1073741824 {
		c5 = c3
		bm = bj
		goto aj
	}
	h = bj
	goto m
bi:
	c6 = m.Env.PyIter_Next(m, g)
	a = m.M
	if c6 != 0 {
		h = c6
		goto m
	}
	bn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(bn)+88))
	if c7 == 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if c8 == 0 {
		goto a
	}
	fg = m.G18
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = Fn9788(m, c8, fh)
	a = m.M
	if fi == 0 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(bn)+88))
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(bn)+88)) = c9
	if aM == c9 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < da {
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = db
	if db != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(bm))) = c5 + 1
	h = bm
	goto m
bh:
	fd = m.G28
	if c2 != fd {
		goto bi
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+140))
	fe = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fe <= bk {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bk + 1
	ff = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ff+bk<<2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741824 <= c4 {
		h = bl
		goto m
	}
	c5 = c4
	bm = bl
	goto aj
bd:
	C = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if C != 0 {
		goto bj
	}
	dm = 0
	bq = dm
	br = dm
	bs = h
	goto C
be:
	aN = 164
	if ak < 0 {
		N = q
		O = p
		D = g
		P = c
		Q = f
		R = aN
		goto d
	}
	fo = m.G5
	if h == fo {
		fp = m.G1
		fq = m.G10
		fr = *(*int32)(unsafe.Add(a, uint32(fq)))
		m.Env.PyErr_SetString(m, fr, fp+64693)
		a = m.M
		N = q
		O = p
		D = g
		P = c
		Q = f
		R = aN
		goto d
	}
	fs = m.G17
	dj = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1 < uint32(ak) {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	dk = m.G1
	if ak == 1 {
		goto bl
	}
	dl = 27185
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dk + dl
	ft = m.Env.PyErr_Format(m, dj, dk+52540, b+48)
	a = m.M
	N = q
	O = p
	D = g
	P = c
	Q = f
	R = aN
	goto d
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	fu = m.G1
	fv = m.Env.PyErr_Format(m, dj, fu+122329, b+64)
	a = m.M
	N = q
	O = p
	D = g
	P = c
	Q = f
	R = aN
	goto d
bl:
	dl = 122704
	goto bm
bj:
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	fw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(fw)+112))
	L = m.T0[bo].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if L != 0 {
		goto bn
	}
	dp = 0
bo:
	fx = Fn9789(m)
	a = m.M
	if fx != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dp
	dq = m.G1
	if L != 0 {
		goto bq
	}
	dr = 27185
br:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dq + dr
	fy = m.G17
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_Format(m, fz, dq+52540, b+16)
	a = m.M
bp:
	bq = L
	br = 0
	bs = 0
	goto C
bs:
	aO = m.T0[bo].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if aO == 0 {
		goto bt
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ds {
		goto al
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dt
	if dt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	fB = m.G1
	fC = m.G17
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, fB+122329, b+32)
	a = m.M
	goto ag
bn:
	an = m.T0[bo].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if an != 0 {
		goto bs
	}
	dp = 1
	goto bo
bq:
	dr = 122704
	goto br
bt:
	bp = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(bp)+88))
	if du == 0 {
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if dv == 0 {
		goto h
	}
	fF = m.G18
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = Fn9788(m, dv, fG)
	a = m.M
	if fH == 0 {
		goto ag
	}
	aP = *(*int32)(unsafe.Add(a, uint32(bp)+88))
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(bp)+88)) = dw
	if aP == dw {
		goto h
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dx {
		goto h
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dy
	if dy != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
h:
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dz {
		t = L
		u = an
		goto e
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dA
	if dA != 0 {
		t = L
		u = an
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = L
	u = an
	goto e
}
func Fn11328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, dR, b, j, a9, dS, aG, aH, ba, aI, bb, dT, dU, bc, dV, bd int32
	var dW, be, aJ, dX, ai, dY, dZ, d0, aj, bf, bg, ak, bh, aK, aL, bi int32
	var d1, bj, d2, bk, e, l, bl, bm, bn, d3, d4, d, bo, bp, bq, L int32
	var d5, br, bs, bt, d6, d7, d8, f, bu, d9, bv, ea, bw, eb, ec, g int32
	var bx, ed, by, ee, ef, eg, bz, eh, ei, bA, ej, bB, bC, bD, bE, C int32
	var bF, bG, ek, el, aM, aN, bH, bI, em, al, am, X, aO, aP, D, bJ int32
	var bK, bL, bM, bN, an, h, i, en, t, bO, bP, bQ, c, bR, bS, eo int32
	var bT, ep, bU, eq, er, n, ao, es, et, eu, ev, bV, bW, bX, bY, bZ int32
	var ew, b0, ex, b1, ey, ez, E, b2, b3, b4, eA, b5, eB, b6, eC, eD int32
	var F, aQ, N, b7, b8, b9, eE, ca, cb, cc, O, cd, eF, ce, cf, eG int32
	var cg, eH, ch, eI, eJ, o, ci, eK, eL, eM, eN, cj, ck, cl, cm, cn int32
	var co, eO, eP, P, cp, cq, cr, cs, eQ, ct, cu, aR, cv, cw, eR, ap int32
	var cx, cy, cz, cA, eS, aS, eT, Y, cB, cC, eU, eV, eW, aT, u, eX int32
	var eY, Q, R, cD, cE, aU, aV, cF, cG, v, G, aq, ar, eZ, e0, cH int32
	var as, cI, cJ, cK, cL, cM, cN, cO, e1, e2, S, aW, cP, cQ, e3, cR int32
	var e4, cS, e5, T, cT, e6, aX, e7, Z, cU, cV, e8, e9, fa, aY, w int32
	var fb, fc, U, aa, cW, cX, aZ, a0, cY, cZ, x, H, at, au, fd, fe int32
	var c0, ab, c1, c2, c3, c4, c5, c6, c7, c8, c9, ff, fg, ac, da, db int32
	var dc, dd, de, df, dg, k, ad, ae, af, ag, dh, di, a1, a2, p, q int32
	var r, s, av, dj, dk, y, z, A, B, I, aw, dl, dm, dn, do, dp int32
	var dq, dr, fh, ds, dt, a3, du, dv, dw, dx, a4, a5, a6, a7, a8, ax int32
	var ay, az, aA, aB, dy, dz, J, V, W, K, dA, dB, dC, dD, dE, dF int32
	var aC, dG, dH, aD, dI, dJ, dK, dL, aE, dM, dN, dO, dP, dQ, ah int32
	var fi int64
	_, _, _, _ = d0, d5, d8, eg
	aF = 0
	dR = m.G0
	b = dR - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == aF {
		ah = aF
		goto e
	}
	a9 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dS
	fi = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fi
	if l3 == 0 {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto j
	}
	if aG == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 11619
	d5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ao
	}
	br = L + 6388
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	if l2 < 1 {
		goto aq
	}
	bs = 2
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	if l2 < 1 {
		goto as
	}
	bt = L + 27185
at:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	d6 = m.G10
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, L+122245, b)
	a = m.M
f:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aE == 0 {
		goto k
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dM {
		goto k
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dN
	if dN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
k:
	dO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= dO {
		goto D
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dP
	if dP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	dQ = m.G1
	Fn11121(m, dQ+11592, 608, dQ+2982)
	a = m.M
	ah = aF
e:
	m.G0 = b + 112
	return ah
g:
	if K == 0 {
		goto l
	}
	dA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dA {
		goto l
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dB
	if dB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	if J == 0 {
		goto m
	}
	dC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dC {
		goto m
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dD
	if dD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	dE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dE {
		goto E
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dF
	if dF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aC == 0 {
		goto n
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dG {
		goto n
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dH
	if dH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
n:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD == 0 {
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dI {
		goto o
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dJ
	if dJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= dK {
		ah = W
		goto e
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dL
	if dL != 0 {
		ah = W
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ah = W
	goto e
F:
	dy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dy {
		J = ax
		V = ay
		W = az
		K = aA
		goto g
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dz
	if dz != 0 {
		J = ax
		V = ay
		W = az
		K = aA
		goto g
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	J = ax
	V = ay
	W = az
	K = aA
	goto g
G:
	if a8 == 0 {
		J = a4
		V = a5
		W = a6
		K = a7
		goto g
	}
	ax = a4
	ay = a5
	az = a6
	aA = a7
	aB = a8
	goto F
au:
	a4 = y
	a5 = z
	a6 = 0
	a7 = A
	a8 = B
	goto G
H:
	if 1073741823 < a3 {
		goto I
	}
	dx = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dx
	if dx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	a4 = ds
	a5 = dt
	a6 = du
	a7 = dv
	a8 = dw
	goto G
J:
	fh = *(*int32)(unsafe.Add(a, uint32(d)))
	ds = do
	dt = dp
	a3 = fh
	du = 0
	dv = dq
	dw = dr
	goto H
b:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aw == 0 {
		goto p
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		goto p
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dm
	if dm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	dn = m.G1
	Fn11121(m, dn+11592, I, dn+2982)
	a = m.M
	if d == 0 {
		goto au
	}
	do = y
	dp = z
	dq = A
	dr = B
	goto J
av:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aw
	}
	a1 = 0
	a2 = 616
K:
	p = 0
	q = e
	r = a1
	s = a2
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av == 0 {
		y = p
		z = q
		A = r
		B = f
		I = s
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dj {
		y = p
		z = q
		A = r
		B = f
		I = s
		goto b
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dk
	if dk != 0 {
		y = p
		z = q
		A = r
		B = f
		I = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	y = p
	z = q
	A = r
	B = f
	I = s
	goto b
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bl + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bm + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	bn = 0
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[143])))
	d = m.Env.PyObject_VectorcallMethod(m, d4, b+80, int32(-2147483646), bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto L
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if d != 0 {
		goto av
	}
	bq = 0
	y = bn
	z = e
	A = bq
	B = bq
	I = 615
	goto b
A:
	switch l2 + -1 {
	case 0:
		aK = 0
		goto M
	case 1:
		goto az
	default:
		goto an
	}
j:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto f
B:
	dT = m.G1
	dU = Fn11252(m, l3, l1+l2<<2, b+80, j, b+72, l2, aG, dT+11619, 1)
	a = m.M
	if dU < 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bc != 0 {
		aJ = bc
		goto aA
	}
	dV = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bd {
		goto aB
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = bd + 1
aB:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	aJ = be
aA:
	if l2 != 0 {
		e = aJ
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dX != 0 {
		e = aJ
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai + 11619
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai + 122704
	dY = m.G10
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ai+122245, b+48)
	a = m.M
	goto j
C:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bb {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bb + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	goto B
am:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ba {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ba + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	goto C
M:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bi {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bi + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	if aK != 0 {
		e = aK
		goto h
	}
	d1 = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bj {
		goto aF
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = bj + 1
aF:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	e = bk
	goto h
az:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bh + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	aK = ak
	goto M
ao:
	br = L + 6849
	goto ap
aq:
	bs = 1
	goto ar
as:
	bt = L + 122704
	goto at
aw:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	d9 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[144])))
	ea = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bw == bu {
		goto aH
	}
	eb = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, l, bv)
	a = m.M
	g = eb
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	if g != 0 {
		goto aJ
	}
	bx = 0
	y = bx
	z = e
	A = bx
	B = f
	I = 617
	goto b
aH:
	ec = m.Env.PyObject_GetAttr(m, l, bv)
	a = m.M
	g = ec
	goto aI
aJ:
	ed = m.G5
	if g != ed {
		goto aK
	}
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 19817
	ee = m.G4
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, by+122409, b+32)
	a = m.M
aL:
	a1 = 0
	a2 = 617
	goto K
N:
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	bN = b + 80 | 4
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	h = an
	i = an
P:
	en = Fn11264(m, D, bJ, b+104, b+100, b+108, bK)
	a = m.M
	switch en + 1 {
	case 0:
		ad = h
		ae = D
		af = i
		ag = 617
		goto q
	case 1:
		goto aM
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if h == bQ {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		goto s
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	eo = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[145])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bU == 0 {
		goto aN
	}
	eq = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	n = eq
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	ao = 618
	if n == 0 {
		k = ao
		goto a
	}
	es = m.G22
	if n == es {
		goto Q
	}
	et = m.G21
	if n == et {
		goto Q
	}
	eu = m.G5
	if n != eu {
		goto aP
	}
Q:
	ev = m.G22
	bW = base.B2i32(n == ev)
aQ:
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bX {
		goto R
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bY
	if bY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	if bW == bZ {
		goto S
	}
	ew = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[146])))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if b1 == 0 {
		goto aR
	}
	ey = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, c, b0)
	a = m.M
	E = ey
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	if E == 0 {
		k = ao
		goto a
	}
	b2 = m.Env.PyDict_Contains(m, j, E)
	a = m.M
	if b2 < 0 {
		k = ao
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if b2 != 1 {
		goto S
	}
	eA = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[146])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if b6 == 0 {
		goto aT
	}
	eC = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	F = eC
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	aQ = 619
	if F == 0 {
		k = aQ
		goto a
	}
	N = Fn11266(m, j, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	if N == 0 {
		k = aQ
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b9
	eE = m.Env.PyDict_SetItem(m, f, t, N)
	a = m.M
	if eE < b9 {
		k = aQ
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ca {
		goto d
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cb
	if cb == 0 {
		aR = N
		goto t
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	h = c
	i = t
	goto P
V:
	D = C
	bJ = 0
	bK = bE
	goto N
aK:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eh = m.G9
	ei = m.G1
	if bz == eh {
		goto aV
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[147])))
	ej = m.G33
	if bz != ej {
		goto aW
	}
aV:
	bB = m.Env.PyDict_Size(m, g)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if bC <= 1073741823 {
		goto aX
	}
	X = g
	aO = bB
	aP = 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	if X != 0 {
		D = X
		bJ = aO
		bK = aP
		goto N
	}
	goto aL
aW:
	if bA == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	bE = 0
	C = m.Env.PyObject_VectorcallMethod(m, bA, b+80, int32(-2147483647), bE)
	a = m.M
	if C != 0 {
		goto aZ
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	a1 = bF
	a2 = 617
	goto K
aX:
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC + bD
	X = g
	aO = bB
	aP = bD
	goto W
i:
	X = al
	aO = am
	aP = 0
	goto W
aY:
	em = m.Env.PyObject_GetIter(m, g)
	a = m.M
	al = em
	am = 0
	goto i
aZ:
	bG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ek = m.G29
	if bG == ek {
		goto V
	}
	el = m.G28
	if bG == el {
		goto V
	}
	aM = m.Env.PyObject_GetIter(m, C)
	a = m.M
	aN = 0
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bH {
		al = aM
		am = aN
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bI
	if bI != 0 {
		al = aM
		am = aN
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	al = aM
	am = aN
	goto i
q:
	dh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dh {
		p = ad
		q = e
		r = af
		s = ag
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = di
	if di != 0 {
		p = ad
		q = e
		r = af
		s = ag
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	p = ad
	q = e
	r = af
	s = ag
	goto c
a:
	ad = c
	ae = D
	af = t
	ag = k
	goto q
aM:
	cv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	eR = m.G1
	ap = Fn11279(m, eR+1007628, f, j)
	a = m.M
	if ap != 0 {
		goto a0
	}
	p = h
	q = e
	r = i
	s = 624
	goto c
aN:
	er = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	n = er
	goto aO
aP:
	bV = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if bV < 0 {
		k = ao
		goto a
	}
	bW = bV
	goto aQ
t:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto d
S:
	cc = m.Env.PyDict_Contains(m, j, t)
	a = m.M
	if 0 <= cc {
		goto a1
	}
	k = 620
	goto a
aR:
	ez = m.Env.PyObject_GetAttr(m, c, b0)
	a = m.M
	E = ez
	goto aS
aT:
	eD = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	F = eD
	goto aU
a1:
	if cc != 1 {
		goto a2
	}
	O = Fn11266(m, j, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	cd = 621
	if O == 0 {
		k = cd
		goto a
	}
	eF = m.Env.PyDict_SetItem(m, f, t, O)
	a = m.M
	if eF < 0 {
		k = cd
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf == 0 {
		aR = O
		goto t
	}
	goto d
a2:
	eG = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[148])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if ch == 0 {
		goto a3
	}
	eI = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, c, cg)
	a = m.M
	o = eI
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	ci = 622
	if o == 0 {
		k = ci
		goto a
	}
	eK = m.G22
	if o == eK {
		goto Y
	}
	eL = m.G21
	if o == eL {
		goto Y
	}
	eM = m.G5
	if o != eM {
		goto a5
	}
Y:
	eN = m.G22
	ck = base.B2i32(o == eN)
a6:
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cl {
		goto Z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cm
	if cm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if ck != 0 {
		h = c
		i = t
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
a7:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	P = m.Env.PyObject_VectorcallMethod(m, eP, b+80, int32(-2147483647), co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto aa
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cr
	cs = 623
	if P == cr {
		k = cs
		goto a
	}
	eQ = m.Env.PyDict_SetItem(m, f, t, P)
	a = m.M
	if eQ < 0 {
		k = cs
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ct {
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cu
	if cu != 0 {
		goto d
	}
	aR = P
	goto t
a3:
	eJ = m.Env.PyObject_GetAttr(m, c, cg)
	a = m.M
	o = eJ
	goto a4
a5:
	cj = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cj < 0 {
		k = ci
		goto a
	}
	ck = cj
	goto a6
a0:
	cx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cx {
		goto ab
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cy
	if cy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ab:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cz
	cA = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[150])))
	aS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[151])))
	eT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eS, aS, eT)
	a = m.M
	if Y == cz {
		goto a8
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cB {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cB + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	u = Y
ba:
	eX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eY = m.G27
	if eX == eY {
		goto bb
	}
	v = 0
	G = u
	aq = bN
	ar = -2147483645
u:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e0
	cH = 0
	as = Fn11107(m, G, aq, ar, cH)
	a = m.M
	if v == cH {
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cI {
		goto v
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cJ
	if cJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cK {
		goto ac
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cL
	if cL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	if as == cM {
		goto w
	}
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cN {
		goto ad
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cO
	if cO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	e1 = m.G5
	if e == e1 {
		goto bc
	}
	T = e
bd:
	cT = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[150])))
	aX = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[151])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, e6, aX, e7)
	a = m.M
	if Z == 0 {
		goto be
	}
	cU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cU {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cU + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	w = Z
bg:
	fb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fc = m.G27
	if fb == fc {
		goto bh
	}
	x = 0
	H = w
	at = bN
	au = -2147483645
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fe
	c0 = 0
	ab = Fn11107(m, H, at, au, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	if x == c0 {
		goto y
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c1 {
		goto y
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c2
	if c2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		goto ae
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
	if ab == c5 {
		goto z
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c6 {
		goto af
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c7
	if c7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
af:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c8 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c8 + 1
bi:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	ac = m.Env.PyObject_VectorcallMethod(m, fg, b+80, int32(-2147483647), c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if ac != 0 {
		goto bj
	}
	dc = m.G1
	Fn11121(m, dc+11592, 629, dc+2982)
	a = m.M
	do = h
	dp = T
	dq = i
	dr = f
	goto J
w:
	y = h
	z = e
	A = i
	B = f
	I = 625
	goto b
a8:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto ah
	}
	eU = m.G13
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cC, eV)
	a = m.M
	if eW != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto w
ah:
	aT = Fn11124(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	if aT == 0 {
		goto w
	}
	u = aT
	goto ba
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bb:
	Q = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cD {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cD + 1
bl:
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cE {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cE + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	aU = 4
	aV = b + 80
	cF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cF {
		v = Q
		G = R
		aq = aV
		ar = aU
		goto u
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cG
	if cG != 0 {
		v = Q
		G = R
		aq = aV
		ar = aU
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	v = Q
	G = R
	aq = aV
	ar = aU
	goto u
bc:
	e2 = m.G5
	S = Fn11277(m, j)
	a = m.M
	if S == 0 {
		p = h
		q = e2
		r = i
		s = 627
		goto c
	}
	aW = m.Env.PySet_New(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	if aW == 0 {
		ad = h
		ae = S
		af = i
		ag = 627
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cP {
		goto ai
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cQ
	if cQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	e3 = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < cR {
		goto aj
	}
	e4 = m.G5
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = cS
	if cS != 0 {
		goto aj
	}
	e5 = m.G5
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	T = aW
	goto bd
z:
	p = h
	q = T
	r = i
	s = 628
	goto c
be:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto ak
	}
	e8 = m.G13
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, cV, e9)
	a = m.M
	if fa != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto z
ak:
	aY = Fn11124(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	if aY == 0 {
		goto z
	}
	w = aY
	goto bg
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bh:
	U = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cW {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cW + 1
bo:
	cX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cX + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	aZ = 4
	a0 = b + 80
	cY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cY {
		x = aa
		H = U
		at = a0
		au = aZ
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cZ
	if cZ != 0 {
		x = aa
		H = U
		at = a0
		au = aZ
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = aa
	H = U
	at = a0
	au = aZ
	goto x
bj:
	dd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dd {
		goto al
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = de
	if de != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(df <= 1073741823) {
		ax = h
		ay = T
		az = d
		aA = i
		aB = f
		goto F
	}
	dg = df + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dg
	ds = h
	dt = T
	a3 = dg
	du = d
	dv = i
	dw = f
	goto H
}
