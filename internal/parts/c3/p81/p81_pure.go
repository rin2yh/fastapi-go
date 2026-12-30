//go:build !arm64 && !amd64

package p81

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p80"
	"unsafe"
)

func Fn389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a9, d, U, ba, H, bb, v, V, bc, W, X, bd, be, bf, I, bg int32
	var w, J, Y, bh, bi, bj, K, Z, bk, bl, b, bm, L, aa, bn, bo int32
	var c, ab, bp, N, bq, x, ac, ad, br, bs, bt, ae, i, bu, af, bv int32
	var ag, bw, bx, e, ah, ai, aj, by, bz, ak, bA, bB, al, am, an, ao int32
	var ap, n, aq, bC, O, bD, y, ar, as, bE, bF, bG, at, j, bH, au int32
	var bI, av, bJ, bK, t, aw, ax, bL, bM, P, Q, ay, az, aA, aB, u int32
	var z, aC, aD, aE, o, aF, aG, aH, aI, aJ, aK, aL, aM, B, aN, bN int32
	var bO, bP, C, aO, aP, aQ, aR, D, R, S, aS, aT, E, F, aU, aV int32
	var p, q, aW, aX, aY, aZ, k, l, a0, bQ, T, bR, A, a1, a2, bS int32
	var bT, bU, a3, f, g, h, a4, r, s, G, a5, a6, a7, a8 int32
	a9 = m.G0
	d = a9 - 48
	m.G0 = d
	U = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
	H = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
	bb = *(*int32)(unsafe.Add(a, uint32(H)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, ba, H, bb)
	a = m.M
	if v == 0 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if V < 1073741824 {
		goto z
	}
	bc = m.G5
	if v == bc {
		goto b
	}
i:
	aZ = 0
	k = aZ
	l = aZ
c:
	a0 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[0])))
	T = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[1])))
	bR = *(*int32)(unsafe.Add(a, uint32(T)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, T, bR)
	a = m.M
	if A == 0 {
		goto A
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		r = k
		s = l
		G = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a1 + 1
	r = k
	s = l
	G = A
d:
	if r == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	if s == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	m.G0 = d + 48
	return G
a:
	a4 = m.G1
	Fn265(m, a4+3628, h, a4+1573)
	a = m.M
	r = f
	s = g
	G = 0
	goto d
j:
	aY = 0
	f = aY
	g = aY
	h = 143
	goto a
b:
	bj = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[2])))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		b = K
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[2])))
	b = bl
B:
	bm = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[3])))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		c = L
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[3])))
	c = bo
C:
	ab = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[0])))
	N = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	bq = *(*int32)(unsafe.Add(a, uint32(N)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bp, N, bq)
	a = m.M
	if x == 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ac {
		i = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ac + 1
	i = x
k:
	bu = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[5])))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ag == 0 {
		goto E
	}
	bw = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, i, af)
	a = m.M
	e = bw
F:
	if e != 0 {
		goto G
	}
	aQ = i
	aR = 146
H:
	D = aQ
	R = 0
	S = aR
I:
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	if e == 0 {
		p = R
		q = S
		goto g
	}
	E = R
	F = S
J:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		p = E
		q = F
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		p = E
		q = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = E
	q = F
g:
	if p == 0 {
		f = b
		g = c
		h = q
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		f = b
		g = c
		h = q
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		f = b
		g = c
		h = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = b
	g = c
	h = q
	goto a
m:
	if 1073741823 < J {
		goto n
	}
	Y = J + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	bh = m.G5
	if w != bh {
		goto i
	}
	goto b
y:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto K
	}
	bd = m.G18
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, X, be)
	a = m.M
	if bf == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	I = Fn268(m, H)
	a = m.M
	if I == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	w = I
	J = bg
	goto m
z:
	W = V + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	w = v
	J = W
	goto m
n:
	bi = m.G5
	if w != bi {
		goto i
	}
	goto b
D:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto o
	}
	br = m.G18
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, ad, bs)
	a = m.M
	if bt != 0 {
		goto L
	}
	f = b
	g = c
	h = 146
	goto a
o:
	ae = Fn268(m, N)
	a = m.M
	if ae != 0 {
		i = ae
		goto k
	}
	f = b
	g = c
	h = 146
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
E:
	bx = m.Env.PyObject_GetAttr(m, i, af)
	a = m.M
	e = bx
	goto F
G:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b
	aj = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bz
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = 25
	an = 31
	ao = 2
	ap = 7
	n = Fn387(m, d+16, 5, bA+bB<<1+8, al<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(al)>>(uint(ao)%32))&ap|(ak<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(ak)>>(uint(ao)%32))&ap))
	a = m.M
	if n == 0 {
		E = 0
		F = 147
		goto J
	}
	aq = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[0])))
	O = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[4])))
	bD = *(*int32)(unsafe.Add(a, uint32(O)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bC, O, bD)
	a = m.M
	if y == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		j = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ar + 1
	j = y
q:
	bH = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[8])))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if av == 0 {
		goto N
	}
	bJ = m.T0[av].(func(*base.Module, int32, int32) int32)(m, j, au)
	a = m.M
	t = bJ
O:
	if t != 0 {
		goto P
	}
	D = n
	R = j
	S = 147
	goto I
r:
	aQ = n
	aR = 147
	goto H
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto Q
	}
	bE = m.G18
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, as, bF)
	a = m.M
	if bG == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	at = Fn268(m, O)
	a = m.M
	if at == 0 {
		goto r
	}
	j = at
	goto q
N:
	bK = m.Env.PyObject_GetAttr(m, j, au)
	a = m.M
	t = bK
	goto O
P:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = m.G23
	if bL == bM {
		goto R
	}
	u = 0
	z = e
	aC = d + 8
	aD = -2147483646
S:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	aE = 0
	o = Fn261(m, z, aC, aD, aE)
	a = m.M
	if u == aE {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	B = 146
	if o == 0 {
		f = b
		g = c
		h = B
		goto a
	}
	aN = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	bO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[1])))
	bP = m.Env.PyDict_SetItem(m, bN, bO, o)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if bP < 0 {
		goto T
	}
	if 1073741823 < C {
		k = b
		l = c
		goto c
	}
	aO = C + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		k = b
		l = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	k = b
	l = c
	goto c
R:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay + 1
U:
	az = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = az + 1
V:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	u = Q
	z = P
	aC = d + 4
	aD = 3
	goto S
T:
	if 1073741823 < C {
		f = b
		g = c
		h = B
		goto a
	}
	aP = C + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		f = b
		g = c
		h = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = b
	g = c
	h = B
	goto a
A:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto x
	}
	bS = m.G18
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, a2, bT)
	a = m.M
	if bU != 0 {
		goto W
	}
	f = k
	g = l
	h = 149
	goto a
x:
	a3 = Fn268(m, T)
	a = m.M
	if a3 != 0 {
		r = k
		s = l
		G = a3
		goto d
	}
	f = k
	g = l
	h = 149
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
}
func Fn2026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, dx, b, dy, aF, aG, ba, dz, dA, E, aj, dB, dC, dD, ak, bb int32
	var p, aH, bc, dE, aI, dF, P, bd, al, dG, dH, dI, be, bf, bg, dJ int32
	var dK, dL, bh, aJ, bi, bj, Q, bk, bl, bm, bn, bo, bp, dM, aK, dN int32
	var R, bq, br, dO, dP, dQ, bs, aL, q, dR, dS, am, aM, bt, bu, bv int32
	var bw, bx, S, H, by, e, bz, bA, bB, bC, bD, aN, bE, bF, bG, bH int32
	var r, dT, aO, F, dU, bI, aP, bJ, aQ, bK, dV, aR, h, i, bL, bM int32
	var dW, aS, dX, T, bN, bO, dY, dZ, d0, bP, f, d1, bQ, d2, bR, d3 int32
	var d4, g, an, bS, d5, d6, ao, ap, bT, bU, bV, bW, bX, U, I, bY int32
	var J, bZ, b0, b1, b2, b3, b4, aq, b5, b6, b7, b8, b9, ca, cb, ar int32
	var cc, cd, ce, as, cf, cg, ch, ci, at, cj, ck, s, aT, cl, K, cm int32
	var L, cn, j, c, co, d7, aU, d8, V, cp, cq, d9, ea, eb, cr, k int32
	var ec, cs, ed, ct, ee, ef, d, cu, cv, eg, eh, ei, ej, cw, ek, cx int32
	var aV, cy, aW, aX, cz, cA, aY, cB, el, W, cC, aZ, a0, cD, em, cE int32
	var a1, N, en, eo, ep, au, a2, cF, a3, cG, eq, cH, a4, cI, er, cJ int32
	var X, a5, es, av, cK, cL, et, eu, aw, cM, cN, cO, cP, cQ, cR, O int32
	var ax, ev, a6, ew, Y, cS, cT, ex, ey, ez, cU, l, eA, cV, eB, cW int32
	var eC, eD, n, Z, cX, cY, eE, eF, aa, ab, cZ, c0, a7, a8, c1, c2 int32
	var t, G, ay, az, c3, ac, c4, c5, c6, c7, ad, c8, c9, da, ae, af int32
	var u, v, w, db, aA, dc, dd, de, df, dg, dh, x, y, z, A, aB int32
	var di, dj, dk, dl, ag, B, ah, aC, dm, dn, aD, do, dp, dq, dr, ds int32
	var C, D, dt, du, o, aE, dv, dw, ai int32
	var eG int64
	_, _, _ = dD, dI, eu
	a9 = 0
	dx = m.G0
	b = dx - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	dy = m.G1
	eG = *(*int64)(unsafe.Add(a, uint32(dy)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eG
	if l3 == a9 {
		goto H
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto b
	}
	if aF == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 27262
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 100125
	dG = m.G15
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, al+99579, b)
	a = m.M
b:
	bj = m.G1
	Fn1806(m, bj+27239, 580, bj+1136)
	a = m.M
	ai = 0
k:
	m.G0 = b + 80
	return ai
c:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE == 0 {
		ai = o
		goto k
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dv {
		ai = o
		goto k
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dw
	if dw != 0 {
		ai = o
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ai = o
	goto k
d:
	if C == 0 {
		o = D
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dt {
		o = D
		goto c
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = du
	if du != 0 {
		o = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = D
	goto c
e:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aC == 0 {
		goto n
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dm {
		goto n
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dn
	if dn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
n:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aD == 0 {
		goto o
	}
	do = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < do {
		goto o
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dp
	if dp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	if B == 0 {
		goto p
	}
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dq {
		goto p
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dr
	if dr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	ds = m.G1
	Fn1806(m, ds+27239, ah, ds+1136)
	a = m.M
	C = ag
	D = 0
	goto d
J:
	bk = m.Env.PyObject_IsInstance(m, p, Q)
	a = m.M
	if bk != -1 {
		goto ai
	}
	bE = 0
	bF = 581
aj:
	bG = 0
	x = bG
	y = bG
	z = bE
	A = bF
l:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB == 0 {
		goto q
	}
	di = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < di {
		goto q
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dj
	if dj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	if y == 0 {
		ag = x
		B = z
		ah = A
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dk {
		ag = x
		B = z
		ah = A
		goto e
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dl
	if dl != 0 {
		ag = x
		B = z
		ah = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	ag = x
	B = z
	ah = A
	goto e
ak:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto K
	}
	dJ = m.G18
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bg, dK)
	a = m.M
	if dL != 0 {
		goto al
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	bi = bh
am:
	ag = 0
	B = bi
	ah = 581
	goto e
an:
	if E == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
r:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	bc = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[10])))
	aI = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[11])))
	dF = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aI, dF)
	a = m.M
	if P == aH {
		goto ak
	}
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bd {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bd + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	Q = P
	goto J
H:
	if l2 != 1 {
		goto ah
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bb {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bb + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	p = ak
	goto r
I:
	dz = m.G1
	dA = Fn1933(m, l3, l1+l2<<2, b+56, b+52, l2, aF, dz+27262)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dA < 0 {
		goto an
	}
	if l2 != 0 {
		p = E
		goto r
	}
	if E != 0 {
		p = E
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 27262
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 100125
	dB = m.G15
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, aj+99579, b+32)
	a = m.M
	goto b
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ba {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ba + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	goto I
K:
	aJ = Fn1809(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	if aJ != 0 {
		Q = aJ
		goto J
	}
	bi = 0
	goto am
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ar:
	bH = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aO = dT
as:
	F = *(*int32)(unsafe.Add(a, uint32(aO)))
	if F == 0 {
		goto at
	}
	dU = m.G5
	if F != dU {
		goto au
	}
at:
	bI = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if bI != 0 {
		aO = bI
		goto as
	}
	aP = 0
	aR = aP
	h = aP
	i = aP
av:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	bM = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[10])))
	aS = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[12])))
	dX = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dW, aS, dX)
	a = m.M
	if T == bL {
		goto aw
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		f = T
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bN + 1
	f = T
L:
	d1 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[13])))
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bR == 0 {
		goto ax
	}
	d3 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, f, bQ)
	a = m.M
	g = d3
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto az
	}
	if 1073741823 < an {
		goto M
	}
	bS = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d6 = m.G23
	if d5 == d6 {
		goto aA
	}
	bX = -2147483647
	U = g
	I = 0
	bY = bH
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = Fn1802(m, U, bY, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	if I == 0 {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bZ {
		goto s
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b0
	if b0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		goto N
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b2
	if b2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	if J == b3 {
		goto aC
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aR
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	if aq == b5 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto u
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if i == 0 {
		C = e
		D = J
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		C = e
		D = J
		goto d
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		C = e
		D = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	C = e
	D = J
	goto d
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		goto O
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	if bm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	if bk == bn {
		goto aD
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		o = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bo + 1
	o = p
	goto c
aD:
	bp = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[10])))
	aK = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[14])))
	dN = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dM, aK, dN)
	a = m.M
	if R == 0 {
		goto aE
	}
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bq {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bq + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	q = R
aG:
	dR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dS = m.G23
	if dR == dS {
		goto aH
	}
	bx = b + 60
	S = q
	H = 0
	by = -2147483647
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	e = Fn1802(m, S, bx, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	if H == 0 {
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bz {
		goto v
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bB {
		goto P
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bC
	if bC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	if e != 0 {
		goto ar
	}
	aN = bD
Q:
	bE = aN
	bF = 584
	goto aj
aE:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto R
	}
	dO = m.G18
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, br, dP)
	a = m.M
	if dQ != 0 {
		goto aJ
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	aN = bs
	goto Q
R:
	aL = Fn1809(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	if aL != 0 {
		q = aL
		goto aG
	}
	aN = 0
	goto Q
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aH:
	am = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bt {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bt + 1
aK:
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bu {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bu + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto S
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	bx = b + 56
	S = am
	H = aM
	by = 2
	goto aI
au:
	bJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bJ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ + 1
aM:
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bK {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bK + 1
aN:
	dV = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	aR = F
	h = aQ
	i = dV
	goto av
f:
	s = *(*int32)(unsafe.Add(a, uint32(r)+88))
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	if s != 0 {
		goto aO
	}
	cl = 0
	j = cl
	c = cl
w:
	co = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[10])))
	aU = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[12])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, d7, aU, d8)
	a = m.M
	if V == 0 {
		goto aP
	}
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		k = V
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cp + 1
	k = V
T:
	ec = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[15])))
	ed = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if ct == 0 {
		goto aQ
	}
	ee = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, k, cs)
	a = m.M
	d = ee
aR:
	if d != 0 {
		goto aS
	}
	u = k
	v = 0
	w = 588
m:
	db = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = aR
	if aA == 0 {
		goto x
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dc {
		goto x
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dd
	if dd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	if h == 0 {
		goto y
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < de {
		goto y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = df
	if df != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if i == 0 {
		x = e
		y = u
		z = v
		A = w
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dg {
		x = e
		y = u
		z = v
		A = w
		goto l
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	if dh != 0 {
		x = e
		y = u
		z = v
		A = w
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	x = e
	y = u
	z = v
	A = w
	goto l
a:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cj {
		goto f
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ck
	if ck != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto f
aw:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aT
	}
	dY = m.G18
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bO, dZ)
	a = m.M
	if d0 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bP = Fn1809(m, aS)
	a = m.M
	if bP == 0 {
		goto a
	}
	f = bP
	goto L
ax:
	d4 = m.Env.PyObject_GetAttr(m, f, bQ)
	a = m.M
	g = d4
	goto ay
U:
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	goto a
az:
	if 1073741823 < an {
		goto f
	}
	ch = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto a
	}
	ci = f
	goto U
aA:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bT {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bT + 1
aU:
	bU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bU {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bU + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bV {
		goto V
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bW
	if bW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	bX = 2
	U = ap
	I = ao
	bY = b + 56
	goto aB
aC:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar == 0 {
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cc {
		goto z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cd
	if cd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
z:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ce
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == ce {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cf {
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cg
	if cg == 0 {
		ci = as
		goto U
	}
	goto a
aO:
	K = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	cm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cm {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cm + 1
aW:
	L = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	if L == 0 {
		j = 0
		c = K
		goto w
	}
	cn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cn {
		j = L
		c = K
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cn + 1
	j = L
	c = K
	goto w
g:
	u = 0
	v = ae
	w = af
	goto m
W:
	ae = 0
	af = 588
	goto g
aP:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto aX
	}
	d9 = m.G18
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, cq, ea)
	a = m.M
	if eb == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	cr = Fn1809(m, aU)
	a = m.M
	if cr == 0 {
		goto W
	}
	k = cr
	goto T
aQ:
	ef = m.Env.PyObject_GetAttr(m, k, cs)
	a = m.M
	d = ef
	goto aR
aS:
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cu {
		goto X
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	if cv != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	if c == d {
		av = 1
		goto A
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+84))
	if -1 < eh {
		goto B
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ei&64 == 0 {
		goto B
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ej)+84))
	if -1 < cw {
		goto Y
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if ek&64 == 0 {
		goto Y
	}
	cx = 1
	if c == d {
		W = cx
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aV == 0 {
		goto aY
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if 1 <= cy {
		goto aZ
	}
	cC = 0
a0:
	av = cC
A:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto Z
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	if s == 0 {
		goto aa
	}
	et = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if et == j {
		goto aa
	}
	eu = m.Env.PyException_SetTraceback(m, s, j)
	a = m.M
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = s
	if aw == 0 {
		goto C
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cM {
		goto C
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cN
	if cN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
C:
	if c == 0 {
		goto D
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		goto D
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	if cP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if j == 0 {
		goto E
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		goto E
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	if av != 0 {
		goto a1
	}
	u = O
	v = 0
	w = 587
	goto m
B:
	es = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	av = es
	goto A
Y:
	if cw&67108864 == 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= aZ {
		goto a2
	}
	a5 = 0
ab:
	av = a5
	goto A
h:
	cC = W
	goto a0
aY:
	aY = c
a3:
	if aY == 0 {
		goto a4
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aY)+128))
	if cB != d {
		aY = cB
		goto a3
	}
	W = cx
	goto h
aZ:
	aW = aV + 16
	aX = cy + -1
a5:
	cz = *(*int32)(unsafe.Add(a, uint32(aW)))
	cA = base.B2i32(cz == d)
	if cz == d {
		W = cA
		goto h
	}
	if aX != 0 {
		aW = aW + 4
		aX = aX + -1
		goto a5
	}
	W = cA
	goto h
a4:
	el = m.G21
	W = base.B2i32(d == el)
	goto h
a2:
	a0 = d + 16
	cD = aZ
a6:
	em = *(*int32)(unsafe.Add(a, uint32(a0)))
	if c == em {
		goto a7
	}
	cE = cD + -1
	if cE != 0 {
		a0 = a0 + 4
		cD = cE
		goto a6
	}
	a1 = 0
a8:
	N = *(*int32)(unsafe.Add(a, uint32(d+16+a1<<2)))
	en = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+84))
	if -1 < eo {
		goto i
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if ep&64 == 0 {
		goto i
	}
	au = 1
	if c == N {
		X = au
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a2 == 0 {
		goto a9
	}
	cF = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if cF < 1 {
		goto i
	}
	a3 = a2 + 16
	cG = cF
ba:
	eq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if eq == N {
		X = au
		goto j
	}
	cH = cG + -1
	if cH == 0 {
		goto i
	}
	a3 = a3 + 4
	cG = cH
	goto ba
a7:
	a5 = 1
	goto ab
j:
	a5 = X
	goto ab
bb:
	X = 0
	goto j
i:
	cJ = a1 + 1
	if cJ != aZ {
		a1 = cJ
		goto a8
	}
	goto bb
a9:
	a4 = c
bc:
	if a4 == 0 {
		goto bd
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a4)+128))
	if cI != N {
		a4 = cI
		goto bc
	}
	X = au
	goto j
bd:
	er = m.G21
	if N == er {
		X = au
		goto j
	}
	goto i
a1:
	ax = m.G1
	Fn1806(m, ax+27239, 587, ax+1136)
	a = m.M
	Fn1943(m, r, b+72, b+68, b+76)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[10])))
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[16])))
	ew = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, ev, a6, ew)
	a = m.M
	if Y == 0 {
		goto be
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cS {
		l = Y
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cS + 1
	l = Y
ac:
	eA = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[17])))
	eB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if cW == 0 {
		goto bf
	}
	eC = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, l, cV)
	a = m.M
	n = eC
bg:
	Z = 589
	if n == 0 {
		u = O
		v = l
		w = Z
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto ad
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cY
	if cY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	eE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eF = m.G23
	if eE == eF {
		goto bh
	}
	t = 0
	G = n
	ay = bH
	az = -2147483648
F:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	ac = Fn1802(m, G, ay, az)
	a = m.M
	if t == c3 {
		goto G
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		goto G
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c5
	if c5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	c6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c6 {
		goto ae
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c7
	if c7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ae:
	ad = 0
	if ac == ad {
		ae = ad
		af = Z
		goto g
	}
	c8 = 0
	Fn1843(m, ac, c8, c8)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c9 {
		ae = ad
		af = Z
		goto g
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = da
	if da != 0 {
		ae = ad
		af = Z
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ae = ad
	af = Z
	goto g
af:
	u = O
	v = 0
	w = 589
	goto m
be:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto bi
	}
	ex = m.G18
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, cT, ey)
	a = m.M
	if ez == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cU = Fn1809(m, a6)
	a = m.M
	if cU == 0 {
		goto af
	}
	l = cU
	goto ac
bf:
	eD = m.Env.PyObject_GetAttr(m, l, cV)
	a = m.M
	n = eD
	goto bg
bh:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cZ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cZ + 1
bj:
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c0 + 1
bk:
	a7 = 1
	a8 = b + 56
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		t = ab
		G = aa
		ay = a8
		az = a7
		goto F
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		t = ab
		G = aa
		ay = a8
		az = a7
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	t = ab
	G = aa
	ay = a8
	az = a7
	goto F
}
func Fn2321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, cY, b, cZ, ax, ay, a9, c0, c1, D, Z, c2, c3, c4, aa, ba int32
	var c, bb, c5, bc, c6, bd, c7, ab, c8, c9, da, be, bf, db, g, A int32
	var bg, az, dc, bh, bi, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var ac, N, do, aA, ad, bj, d, dp, bk, dq, bl, dr, ds, E, ae, K int32
	var i, bm, bn, aB, dt, bo, bp, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, af, aC, dF, ag, aD, bq, f, dG, br, dH, bs, dI, dJ, F int32
	var j, bt, bu, bv, aE, dK, bw, bx, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, ah, by, dW, aF, ai, bz, k, dX, bA, dY, bB, dZ, d0 int32
	var G, bC, l, bD, bE, aG, d1, bF, bG, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, eb, ec, aj, bH, bI, ed, aH, ak, bJ, n, ee, bK, ef, bL int32
	var eg, eh, H, o, bM, bN, aI, ei, bO, bP, ej, ek, el, em, en, eo int32
	var ep, eq, er, es, et, al, eu, am, aJ, bQ, q, aK, aL, ev, ew, bR int32
	var ex, ey, ez, eA, eB, bS, O, P, Q, R, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, eC, b7, eD, b8, eE, eF, B, aM int32
	var aN, eG, eH, s, eI, eJ, eK, eL, eM, aO, b9, ca, cb, cc, cd, ce int32
	var eN, aP, eO, S, cf, cg, eP, eQ, eR, ch, I, J, p, ci, cj, aQ int32
	var eS, ck, cl, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, an, e4 int32
	var aR, ao, cm, r, cn, e5, e6, e7, co, e, cp, cq, h, ap, cr, cs int32
	var aq, ct, e8, e9, fa, fb, fc, fd, fe, aS, ff, fg, cu, cv, cw, fh int32
	var aT, fi, fj, aU, cx, cy, fk, aV, cz, ar, cA, cB, fl, as, aW, aX int32
	var cC, fm, at, L, cD, cE, aY, cF, cG, au, av, aZ, a0, cH, cI, cJ int32
	var cK, a1, cL, cM, T, U, V, cN, cO, cP, cQ, cR, a2, a3, a4, a5 int32
	var a6, a7, t, u, v, w, x, y, z, cS, fn, W, X, cT, cU, C int32
	var aw, cV, cW, cX, Y int32
	var fo int64
	_, _ = c4, da
	a8 = 0
	cY = m.G0
	b = cY - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	cZ = m.G1
	fo = *(*int64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fo
	if l3 == a8 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto c
	}
	if ax == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 81993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 100125
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, ab+99579, b)
	a = m.M
c:
	cX = m.G1
	Fn2272(m, cX+81812, 47, cX+1623)
	a = m.M
	Y = 0
e:
	m.G0 = b + 128
	return Y
t:
	A = 49
	bg = 0
	if g == bg {
		cL = A
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dc = m.G14
	if az != dc {
		goto ag
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if bh <= 1073741823 {
		goto ah
	}
	d = g
i:
	dp = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[21])))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if bl == 0 {
		goto ai
	}
	dr = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	E = dr
aj:
	if E != 0 {
		goto ak
	}
	ae = 0
	a2 = ae
	a3 = ae
	a4 = ae
	a5 = ae
	a6 = A
	a7 = d
v:
	t = 0
	u = a2
	v = a3
	w = a4
	x = a5
	y = a6
	z = a7
a:
	Fn2256(m, t)
	a = m.M
	Fn2256(m, z)
	a = m.M
	Fn2256(m, x)
	a = m.M
	Fn2256(m, w)
	a = m.M
	Fn2256(m, v)
	a = m.M
	Fn2256(m, u)
	a = m.M
	cS = m.G1
	Fn2272(m, cS+81812, y, cS+1623)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	W = fn
	X = bg
al:
	if W == 0 {
		C = X
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cT {
		C = X
		goto f
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cU
	if cU != 0 {
		C = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	C = X
f:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == 0 {
		Y = C
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cV {
		Y = C
		goto e
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cW
	if cW != 0 {
		Y = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	Y = C
	goto e
am:
	db = m.Env.PyObject_GetAttr(m, c, bc)
	a = m.M
	g = db
	goto t
an:
	if D == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
j:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bb
	c5 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[19])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bd == bb {
		goto am
	}
	c7 = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	g = c7
	goto t
r:
	if l2 != 1 {
		goto af
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ba {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	c = aa
	goto j
s:
	c0 = m.G1
	c1 = Fn2313(m, l3, l1+l2<<2, b+80, b+60, l2, ax, c0+81993)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if c1 < 0 {
		goto an
	}
	if l2 != 0 {
		c = D
		goto j
	}
	if D != 0 {
		c = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 81993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 100125
	c2 = m.G15
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, Z+99579, b+32)
	a = m.M
	goto c
ae:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a9 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a9 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	goto s
w:
	cR = 0
	a2 = cN
	a3 = cO
	a4 = cP
	a5 = cR
	a6 = cQ
	a7 = cR
	goto v
d:
	cN = T
	cO = U
	cP = 0
	cQ = V
	goto w
u:
	cM = 0
	T = cM
	U = cM
	V = cL
	goto d
x:
	if 1073741823 < aA {
		d = ad
		goto i
	}
	bj = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		d = ad
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = ad
	goto i
ag:
	dd = m.G12
	if az != dd {
		goto aq
	}
	de = m.G12
	df = *(*int32)(unsafe.Add(a, uint32(de)+44))
	dg = m.T0[df].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ac = dg
y:
	if ac != 0 {
		goto ar
	}
	N = 0
	t = g
	u = N
	v = N
	w = N
	x = N
	y = A
	z = N
	goto a
ah:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	aA = bi
	ad = g
	goto x
aq:
	dh = m.G34
	if az == dh {
		di = m.G34
		dj = *(*int32)(unsafe.Add(a, uint32(di)+44))
		dk = m.T0[dj].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ac = dk
		goto y
	}
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[20])))
	dn = m.Env.PyObject_Format(m, g, dm)
	a = m.M
	ac = dn
	goto y
ar:
	do = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = do
	ad = ac
	goto x
ai:
	ds = m.Env.PyObject_GetAttr(m, c, bk)
	a = m.M
	E = ds
	goto aj
ak:
	K = 0
	i = Fn2314(m, E, K)
	a = m.M
	if i == K {
		cK = E
		goto z
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto A
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
A:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dt = m.G14
	if aB != dt {
		goto as
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if bo <= 1073741823 {
		goto at
	}
	f = i
k:
	dG = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[21])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bs == 0 {
		goto au
	}
	dI = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	F = dI
av:
	if F == 0 {
		cK = f
		goto z
	}
	j = Fn2314(m, F, 1)
	a = m.M
	if j != 0 {
		goto aw
	}
	bt = 0
	t = f
	u = K
	v = bt
	w = bt
	x = F
	y = A
	z = d
	goto a
z:
	a1 = 0
	t = cK
	u = K
	v = a1
	w = a1
	x = a1
	y = A
	z = d
	goto a
B:
	if 1073741823 < aD {
		f = ag
		goto k
	}
	bq = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		f = ag
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = ag
	goto k
as:
	du = m.G12
	if aB != du {
		goto ax
	}
	dv = m.G12
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+44))
	dx = m.T0[dw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	af = dx
C:
	if af != 0 {
		goto ay
	}
	aC = 0
	a2 = aC
	a3 = aC
	a4 = aC
	a5 = i
	a6 = A
	a7 = d
	goto v
at:
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	ag = i
	aD = bp
	goto B
ax:
	dy = m.G34
	if aB == dy {
		dz = m.G34
		dA = *(*int32)(unsafe.Add(a, uint32(dz)+44))
		dB = m.T0[dA].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		af = dB
		goto C
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[20])))
	dE = m.Env.PyObject_Format(m, i, dD)
	a = m.M
	af = dE
	goto C
ay:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = af
	aD = dF
	goto B
au:
	dJ = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	F = dJ
	goto av
aw:
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		goto D
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	aE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dK = m.G14
	if aE != dK {
		goto az
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if bw <= 1073741823 {
		goto aA
	}
	k = j
l:
	dX = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[22])))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bB == 0 {
		goto aB
	}
	dZ = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	G = dZ
aC:
	if G != 0 {
		goto aD
	}
	bH = K
	bI = 0
aE:
	t = f
	u = bH
	v = bI
	w = 0
	x = k
	y = 50
	z = d
	goto a
E:
	if 1073741823 < aF {
		k = ai
		goto l
	}
	bz = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		k = ai
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = ai
	goto l
az:
	dL = m.G12
	if aE != dL {
		goto aF
	}
	dM = m.G12
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+44))
	dO = m.T0[dN].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ah = dO
F:
	if ah != 0 {
		goto aG
	}
	by = 0
	t = f
	u = K
	v = by
	w = j
	x = by
	y = A
	z = d
	goto a
aA:
	bx = bw + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	aF = bx
	ai = j
	goto E
aF:
	dP = m.G34
	if aE == dP {
		dQ = m.G34
		dR = *(*int32)(unsafe.Add(a, uint32(dQ)+44))
		dS = m.T0[dR].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		ah = dS
		goto F
	}
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[20])))
	dV = m.Env.PyObject_Format(m, j, dU)
	a = m.M
	ah = dV
	goto F
aG:
	dW = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = dW
	ai = ah
	goto E
aB:
	d0 = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	G = d0
	goto aC
G:
	t = f
	u = cI
	v = 0
	w = cJ
	x = k
	y = 50
	z = d
	goto a
H:
	cI = 0
	cJ = cH
	goto G
g:
	ee = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[22])))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bL == 0 {
		goto aH
	}
	eg = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, c, bK)
	a = m.M
	H = eg
aI:
	if H == 0 {
		cH = n
		goto H
	}
	o = Fn2314(m, H, 1)
	a = m.M
	if o != 0 {
		goto aJ
	}
	t = f
	u = 0
	v = H
	w = n
	x = k
	y = 50
	z = d
	goto a
I:
	if 1073741823 < aH {
		n = ak
		goto g
	}
	bJ = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		n = ak
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = ak
	goto g
aK:
	ed = *(*int32)(unsafe.Add(a, uint32(l)))
	aH = ed
	ak = aj
	goto I
aD:
	bC = 0
	l = Fn2314(m, G, bC)
	a = m.M
	if l == bC {
		cH = G
		goto H
	}
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d1 = m.G14
	if aG != d1 {
		goto aL
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if bF <= 1073741823 {
		goto aM
	}
	n = l
	goto g
aL:
	d2 = m.G12
	if aG != d2 {
		goto aN
	}
	d3 = m.G12
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+44))
	d5 = m.T0[d4].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	aj = d5
K:
	if aj != 0 {
		goto aK
	}
	bH = 0
	bI = l
	goto aE
aM:
	bG = bF + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	aH = bG
	ak = l
	goto I
aN:
	d6 = m.G34
	if aG == d6 {
		d7 = m.G34
		d8 = *(*int32)(unsafe.Add(a, uint32(d7)+44))
		d9 = m.T0[d8].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		aj = d9
		goto K
	}
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[20])))
	ec = m.Env.PyObject_Format(m, l, eb)
	a = m.M
	aj = ec
	goto K
aH:
	eh = m.Env.PyObject_GetAttr(m, c, bK)
	a = m.M
	H = eh
	goto aI
aJ:
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ei = m.G14
	if aI != ei {
		goto aO
	}
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if bO <= 1073741823 {
		goto aP
	}
	q = o
m:
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	ev = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	ex = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(k)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	O = 25
	P = 31
	Q = 2
	R = 7
	bT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bW = Fn2322(m, b+80, 10, ex+ey+ez+eA+eB+48, bS<<(uint(O)%32)>>(uint(P)%32)+int32(uint32(bS)>>(uint(Q)%32))&R|(bR<<(uint(O)%32)>>(uint(P)%32)+int32(uint32(bR)>>(uint(Q)%32))&R)|(bT<<(uint(O)%32)>>(uint(P)%32)+int32(uint32(bT)>>(uint(Q)%32))&R)|(bU<<(uint(O)%32)>>(uint(P)%32)+int32(uint32(bU)>>(uint(Q)%32))&R)|(bV<<(uint(O)%32)>>(uint(P)%32)+int32(uint32(bV)>>(uint(Q)%32))&R))
	a = m.M
	if bW != 0 {
		goto aQ
	}
	t = f
	u = 0
	v = q
	w = n
	x = k
	y = A
	z = d
	goto a
M:
	if 1073741823 < aJ {
		q = am
		goto m
	}
	bQ = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		q = am
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = am
	goto m
aO:
	ej = m.G12
	if aI != ej {
		goto aR
	}
	ek = m.G12
	el = *(*int32)(unsafe.Add(a, uint32(ek)+44))
	em = m.T0[el].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	al = em
N:
	if al == 0 {
		cI = o
		cJ = n
		goto G
	}
	eu = *(*int32)(unsafe.Add(a, uint32(o)))
	am = al
	aJ = eu
	goto M
aP:
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	am = o
	aJ = bP
	goto M
aR:
	en = m.G34
	if aI == en {
		eo = m.G34
		ep = *(*int32)(unsafe.Add(a, uint32(eo)+44))
		eq = m.T0[ep].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		al = eq
		goto N
	}
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[20])))
	et = m.Env.PyObject_Format(m, o, es)
	a = m.M
	al = et
	goto N
aQ:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto O
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		goto P
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	eC = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[21])))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if b8 == 0 {
		goto aS
	}
	eE = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, c, b7)
	a = m.M
	B = eE
aT:
	aM = 52
	aN = 0
	if B == aN {
		au = aN
		av = aM
		goto h
	}
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[26])))
	s = m.Env.PyObject_RichCompare(m, B, eH, int32(2))
	a = m.M
	if s == 0 {
		T = B
		U = aN
		V = aM
		goto d
	}
	eI = m.G9
	if s == eI {
		goto T
	}
	eJ = m.G10
	if s == eJ {
		goto T
	}
	eK = m.G5
	if s != eK {
		goto aU
	}
T:
	eL = m.G9
	aO = base.B2i32(s == eL)
aV:
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	cb = 0
	if aO < cb {
		aZ = B
		a0 = aM
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cc {
		goto V
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cd
	if cd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	if aO == 0 {
		goto o
	}
	ce = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[27])))
	aP = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[28])))
	eO = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eN, aP, eO)
	a = m.M
	if S == 0 {
		goto aW
	}
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cf {
		I = S
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cf + 1
	I = S
W:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	J = 53
	p = Fn2274(m, I, b+64|4, -2147483648)
	a = m.M
	if p == 0 {
		aZ = I
		a0 = J
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto X
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eS = m.G14
	if aQ != eS {
		goto aX
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if ck <= 1073741823 {
		goto aY
	}
	r = p
p:
	cn = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	e7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	co = *(*int32)(unsafe.Add(a, uint32(r)+16))
	e = Fn2322(m, b+64, 3, e7+75, co<<25>>31+int32(uint32(co)>>2)&7)
	a = m.M
	if e == 0 {
		aZ = r
		a0 = J
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto Y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ap != 0 {
		goto aZ
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if cr <= 1073741823 {
		goto a0
	}
	at = e
	L = h
q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	cD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cD {
		goto o
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cE
	if cE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cF {
		C = aY
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cF + 1
	cG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	W = cG
	X = cG
	goto al
aS:
	eF = m.Env.PyObject_GetAttr(m, c, b7)
	a = m.M
	B = eF
	goto aT
n:
	cN = aZ
	cO = 0
	cP = cb
	cQ = a0
	goto w
Z:
	cL = 53
	goto u
h:
	T = 0
	U = au
	V = av
	goto d
aU:
	eM = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aO = eM
	goto aV
aW:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a1
	}
	eP = m.G18
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, cg, eQ)
	a = m.M
	if eR == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	ch = Fn2279(m, aP)
	a = m.M
	if ch == 0 {
		goto Z
	}
	I = ch
	goto W
aa:
	if 1073741823 < aR {
		r = ao
		goto p
	}
	cm = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cm
	if cm != 0 {
		r = ao
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	r = ao
	goto p
aX:
	eT = m.G12
	if aQ != eT {
		goto a2
	}
	eU = m.G12
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+44))
	eW = m.T0[eV].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	an = eW
ab:
	if an == 0 {
		au = p
		av = J
		goto h
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(p)))
	aR = e4
	ao = an
	goto aa
aY:
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = cl
	aR = cl
	ao = p
	goto aa
a2:
	eX = m.G34
	if aQ == eX {
		eY = m.G34
		eZ = *(*int32)(unsafe.Add(a, uint32(eY)+44))
		e0 = m.T0[eZ].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		an = e0
		goto ab
	}
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[20])))
	e3 = m.Env.PyObject_Format(m, p, e2)
	a = m.M
	an = e3
	goto ab
ac:
	if 1073741823 < aX {
		at = as
		L = aW
		goto q
	}
	cC = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	if cC != 0 {
		at = as
		L = aW
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	at = as
	L = fm
	goto q
aZ:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aq != 0 {
		goto a3
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ct {
		ar = h
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ct + 1
	ar = h
ad:
	cA = ar
	cB = ar
a4:
	fl = *(*int32)(unsafe.Add(a, uint32(e)))
	as = cA
	aW = cB
	aX = fl
	goto ac
a0:
	cs = cr + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	as = e
	aW = h
	aX = cs
	goto ac
a3:
	if !(ap <= aq^2147483647) {
		e8 = m.G1
		e9 = m.G24
		fa = *(*int32)(unsafe.Add(a, uint32(e9)))
		m.Env.PyErr_SetString(m, fa, e8+11009)
		a = m.M
		T = 0
		U = e
		V = J
		goto d
	}
	if h == e {
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)))
	if fb != 1 {
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fc != -1 {
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fe = m.G14
	if fd != fe {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aS&3 != 0 {
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fg = m.G14
	if ff != fg {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cv = 2
	cw = 7
	if uint32(int32(uint32(aS)>>(uint(cv)%32))&cw) < uint32(int32(uint32(cu)>>(uint(cv)%32))&cw) {
		goto b
	}
	if aS&64 == 0 {
		goto a5
	}
	if cu&64 == 0 {
		goto b
	}
a5:
	fh = m.Env.PyUnicode_Resize(m, b+124, aq+ap)
	a = m.M
	if fh != 0 {
		au = e
		av = J
		goto h
	}
	aT = 0
	fi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fj = m.Env.PyUnicode_CopyCharacters(m, fi, ap, e, aT, aq)
	a = m.M
	if fj < aT {
		T = aT
		U = e
		V = J
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cx {
		ar = aU
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cx + 1
	cy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aV = cy
	cz = cy
a6:
	if aV == 0 {
		au = e
		av = J
		goto h
	}
	cA = aV
	cB = cz
	goto a4
b:
	fk = m.Env.PyUnicode_Concat(m, h, e)
	a = m.M
	aV = fk
	cz = h
	goto a6
}
func Fn3838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, b, a3, dc, O, a4, aq, a5, ar, a6, dd, de, as, a7, at, a8 int32
	var P, df, dg, dh, di, dj, a9, au, av, ba, dk, bb, bc, aw, x, y int32
	var dl, dm, dn, do, bd, be, ax, z, dp, ay, q, dq, bf, az, bg, aA int32
	var bh, dr, Q, e, f, bi, bj, ds, aB, dt, G, bk, bl, du, dv, dw int32
	var aC, n, dx, dy, A, B, bm, bn, aD, aE, bo, bp, r, o, R, S int32
	var bq, C, br, bs, bt, bu, bv, T, bw, bx, by, bz, bA, bB, U, bC int32
	var bD, D, V, bE, bF, aF, bG, dz, W, s, p, dA, bH, dB, dC, dD int32
	var dE, dF, aG, bI, aH, bJ, dG, bK, aI, bL, dH, dI, aJ, X, aK, bM int32
	var bN, dJ, bO, dK, dL, d, H, Y, dM, bP, dN, dO, dP, dQ, bQ, dR int32
	var dS, bR, dT, bS, bT, bU, bV, t, bW, bX, dU, dV, aL, aM, bY, bZ int32
	var dW, Z, aa, ab, aN, aO, c, b0, b1, b2, b3, u, dX, dY, dZ, d0 int32
	var d1, b4, aP, b5, b6, d2, b7, d3, aQ, d4, d5, aR, d6, d7, aS, b8 int32
	var b9, d8, v, I, aT, ca, cb, aU, g, cc, cd, d9, ce, ea, cf, eb int32
	var ec, E, cg, ch, ed, ci, ee, cj, ef, eg, aV, aW, ck, cl, aX, cm int32
	var cn, aY, co, cp, cq, cr, cs, ac, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, eh, ei, ej, ek, J, ad, ae, aZ, a0, a1, cD, j, k, w int32
	var l, F, cE, af, cF, cG, cH, cI, cJ, cK, ag, cL, cM, ah, cN, cO int32
	var ai, cP, cQ, cR, cS, cT, cU, cV, cW, cX, a2, aj, ak, cY, cZ, c0 int32
	var c1, i, h, al, c2, c3, am, c4, c5, K, an, el, em, en, ao, c6 int32
	var c7, ap, c8, c9, da, L, N int32
	var eo int64
	_, _, _ = dh, dP, en
	db = m.G0
	b = db - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	a3 = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dc
	eo = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eo
	if l3 == 0 {
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
		goto I
	}
	a4 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto J
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P + 32801
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P + 20997
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, P+99579, b+16)
	a = m.M
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ap == 0 {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto n
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
n:
	da = m.G1
	Fn3764(m, da+32773, 219, da+1116)
	a = m.M
	L = 0
	N = b
g:
	m.G0 = N + 128
	return L
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ao == 0 {
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c6 {
		goto f
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c7
	if c7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an + 32801
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an + 20997
	el = m.G15
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, an+99579, b+48)
	a = m.M
	goto e
af:
	K = x + 2
	goto c
ag:
	K = x + 3
	goto c
h:
	be = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(z)+92))
	ay = dp
ah:
	q = *(*int32)(unsafe.Add(a, uint32(ay)))
	if q == 0 {
		goto ai
	}
	dq = m.G5
	if q != dq {
		goto aj
	}
ai:
	bf = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bf != 0 {
		ay = bf
		goto ah
	}
	az = 0
	Q = az
	e = az
	f = az
ak:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
	bj = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[33])))
	aB = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[34])))
	dt = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aB, dt)
	a = m.M
	if G == bi {
		goto al
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bk + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	n = G
an:
	dx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dy = m.G23
	if dx == dy {
		goto ao
	}
	r = n
	o = 0
	R = b + 84
	S = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	bq = 0
	C = Fn3757(m, r, R, S, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	if o == bq {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	if C == 0 {
		goto ap
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = Q
	if T == 0 {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if f == 0 {
		i = C
		h = b
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		i = C
		h = b
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB == 0 {
		c0 = C
		c1 = f
		goto L
	}
	i = C
	h = b
a:
	al = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if al == 0 {
		goto s
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c2 {
		goto s
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c3
	if c3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if am == 0 {
		L = i
		N = h
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		L = i
		N = h
		goto g
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		L = i
		N = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	L = i
	N = h
	goto g
M:
	a9 = (2 - l2) & 3
	if a9 == 0 {
		aw = l2
		goto aq
	}
	au = l2
	av = b + 96 + l2<<2
	ba = a9
ar:
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if dk == 0 {
		K = au
		goto c
	}
	bb = au + 1
	bc = ba + -1
	if bc != 0 {
		au = bb
		av = av + 4
		ba = bc
		goto ar
	}
	aw = bb
aq:
	if uint32(l2+1) < 3 {
		goto h
	}
	x = aw
	y = b + 96 + aw<<2
as:
	dl = *(*int32)(unsafe.Add(a, uint32(y)))
	if dl == 0 {
		K = x
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dm != 0 {
		goto at
	}
	K = x + 1
	goto c
ac:
	di = m.G1
	dj = Fn3804(m, l3, a4, b+80, b+96, l2, O, di+32801)
	a = m.M
	if dj < 0 {
		goto e
	}
	goto M
I:
	if l2 != 2 {
		goto ae
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a7 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a7 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a8 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a8 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	goto h
J:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a6 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	dd = m.G1
	de = Fn3804(m, l3, a4, b+80, b+96, l2, O, dd+32801)
	a = m.M
	if de < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto M
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a5 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a5 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	goto J
at:
	dn = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dn == 0 {
		goto af
	}
	do = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if do == 0 {
		goto ag
	}
	bd = x + 4
	if bd != 2 {
		x = bd
		y = y + 16
		goto as
	}
	goto h
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bg + 1
ay:
	aA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bh {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bh + 1
az:
	dr = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	Q = q
	e = aA
	f = dr
	goto ak
L:
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	i = c0
	h = b
	goto a
b:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if V == D {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	bG = *(*int32)(unsafe.Add(a, uint32(z)+88))
	dz = m.G26
	W = 229
	if bG == aF {
		ad = D
		ae = W
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dz)))
	if s == p {
		goto u
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dA)+84))
	if bH&67108864 == 0 {
		goto aA
	}
	dB = Fn3805(m, s, p)
	a = m.M
	aJ = dB
N:
	X = 0
	if aJ == X {
		j = X
		k = X
		w = X
		l = D
		F = W
		goto d
	}
u:
	aK = m.G1
	Fn3764(m, aK+32773, 229, aK+1116)
	a = m.M
	Fn3807(m, z, b+120, b+112, b+116)
	a = m.M
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[35])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bO == bM {
		goto aB
	}
	dK = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, ax, bN)
	a = m.M
	d = dK
aC:
	H = 232
	Y = 0
	if d == Y {
		ad = Y
		ae = H
		goto i
	}
	dM = m.G5
	if d != dM {
		goto aD
	}
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bP + 18047
	dN = m.G4
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, bP+99830, b)
	a = m.M
	dQ = m.G5
	aZ = dQ
	a0 = Y
	a1 = H
O:
	cD = 0
	j = cD
	k = aZ
	w = cD
	l = a0
	F = a1
d:
	cE = *(*int32)(unsafe.Add(a, uint32(z)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = Q
	if af == 0 {
		goto v
	}
	cF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cF {
		goto v
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cG
	if cG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cH {
		goto w
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cI
	if cI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cJ {
		goto x
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cK
	if cK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ag == 0 {
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cL {
		goto y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cM
	if cM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
y:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah == 0 {
		goto z
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cN {
		goto z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cO
	if cO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
z:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ai == 0 {
		goto A
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cP {
		goto A
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cQ
	if cQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
A:
	if j == 0 {
		goto B
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto B
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cS
	if cS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if k == 0 {
		goto C
	}
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		goto C
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if l == 0 {
		goto D
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cV {
		goto D
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cW
	if cW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	cX = m.G1
	Fn3764(m, cX+32773, F, cX+1116)
	a = m.M
	a2 = 0
	if w == a2 {
		i = a2
		h = b
		goto a
	}
	aj = a2
	ak = w
aE:
	cY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cY {
		i = aj
		h = b
		goto a
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cZ
	if cZ != 0 {
		i = aj
		h = b
		goto a
	}
	c0 = aj
	c1 = ak
	goto L
al:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aF
	}
	du = m.G18
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bl, dv)
	a = m.M
	if dw == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	aC = Fn3770(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	if aC == 0 {
		goto b
	}
	n = aC
	goto an
ao:
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	B = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bm {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bm + 1
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bn + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	aD = 2
	aE = b + 80
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		r = B
		o = A
		R = aE
		S = aD
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		r = B
		o = A
		R = aE
		S = aD
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	r = B
	o = A
	R = aE
	S = aD
	goto o
ap:
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if U == 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bC {
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bD
	if bD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto b
i:
	aZ = 0
	a0 = ad
	a1 = ae
	goto O
aA:
	dC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+84))
	if -1 < dD {
		goto j
	}
	if -1 < bH {
		goto j
	}
	dE = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if dE&1073741824 == 0 {
		goto j
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dF&64 == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if aG == 0 {
		goto aI
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if bI < 1 {
		ad = D
		ae = W
		goto i
	}
	aH = aG + 16
	bJ = bI
aJ:
	dG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dG == p {
		goto u
	}
	bK = bJ + -1
	if bK == 0 {
		ad = D
		ae = W
		goto i
	}
	aH = aH + 4
	bJ = bK
	goto aJ
j:
	dI = m.Env.PyErr_GivenExceptionMatches(m, s, p)
	a = m.M
	aJ = dI
	goto N
aI:
	aI = s
aK:
	if aI == 0 {
		goto aL
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aI)+128))
	if bL != p {
		aI = bL
		goto aK
	}
	goto u
aL:
	dH = m.G21
	aJ = base.B2i32(p == dH)
	goto N
aB:
	dL = m.Env.PyObject_GetAttr(m, ax, bN)
	a = m.M
	d = dL
	goto aC
aD:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dR = m.G11
	dS = m.G1
	if bQ == dR {
		goto aM
	}
	bR = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[36])))
	dT = m.G33
	if bQ != dT {
		goto aN
	}
aM:
	bS = m.Env.PyDict_Size(m, d)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if bT <= 1073741823 {
		goto aO
	}
	ab = d
	aN = bS
	aO = 1
P:
	if ab != 0 {
		c = ab
		b0 = aN
		b1 = aO
		goto Q
	}
	aZ = d
	a0 = Y
	a1 = H
	goto O
Q:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto R
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	u = 0
aP:
	if b1 == 0 {
		goto aQ
	}
	dX = m.Env.PyDict_Size(m, c)
	a = m.M
	if b0 == dX {
		goto aR
	}
	dY = m.G1
	dZ = m.G6
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	m.Env.PyErr_SetString(m, d0, dY+37622)
	a = m.M
	v = 0
	I = -1
k:
	switch I + 1 {
	case 0:
		j = c
		k = 0
		w = u
		l = v
		F = H
		goto d
	case 1:
		cA = v
		goto S
	default:
		g = v
	}
l:
	if u == 0 {
		goto E
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto E
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	d9 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[37])))
	ea = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if cf == 0 {
		goto aS
	}
	eb = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, g, ce)
	a = m.M
	E = eb
aT:
	if E != 0 {
		goto aU
	}
	cz = 233
aV:
	j = c
	k = 0
	w = g
	l = 0
	F = cz
	goto d
T:
	c = t
	b0 = 0
	b1 = 0
	goto Q
aN:
	if bR == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bV = 0
	t = m.Env.PyObject_VectorcallMethod(m, bR, b+80, int32(-2147483647), bV)
	a = m.M
	if t != 0 {
		goto aX
	}
	bW = 0
	j = bV
	k = d
	w = bW
	l = bW
	F = H
	goto d
aO:
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT + bU
	ab = d
	aN = bS
	aO = bU
	goto P
m:
	ab = Z
	aN = 0
	aO = aa
	goto P
aW:
	dW = m.Env.PyObject_GetIter(m, d)
	a = m.M
	Z = dW
	aa = 0
	goto m
aX:
	bX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dU = m.G32
	if bX == dU {
		goto T
	}
	dV = m.G31
	if bX == dV {
		goto T
	}
	aL = m.Env.PyObject_GetIter(m, t)
	a = m.M
	aM = 0
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bY {
		Z = aL
		aa = aM
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bZ
	if bZ != 0 {
		Z = aL
		aa = aM
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	Z = aL
	aa = aM
	goto m
S:
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto U
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	if cC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	eh = m.Env.PyThreadState_Get(m)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn3840(m, eh, ei, ej, ek)
	a = m.M
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	j = J
	k = J
	w = u
	l = cA
	F = 236
	goto d
V:
	cA = 0
	goto S
aY:
	ed = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[38])))
	ee = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if cj == 0 {
		goto aZ
	}
	ef = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, g, ci)
	a = m.M
	aV = ef
a0:
	if aV != 0 {
		goto a1
	}
	cz = 234
	goto aV
W:
	*(*int32)(unsafe.Add(a, uint32(aU))) = cb + 1
	g = aU
	goto l
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ + 1
	aT = *(*int32)(unsafe.Add(a, uint32(c+16+aQ<<2)))
	ca = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741824 <= ca {
		g = aT
		goto l
	}
	cb = ca
	aU = aT
	goto W
aQ:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d3 = m.G32
	if b7 != d3 {
		goto a3
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ < d4 {
		goto a2
	}
	goto V
aR:
	d1 = m.Env.PyDict_Next(m, c, b+108, b+80, b+124)
	a = m.M
	if d1 == 0 {
		b4 = 0
		v = b4
		I = b4
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b5 {
		v = aP
		I = 1
		goto k
	}
	b6 = 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = b5 + b6
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	v = d2
	I = b6
	goto k
a3:
	d5 = m.G31
	if b7 != d5 {
		goto a4
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d6 <= aR {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d7+aR<<2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741824 <= b8 {
		g = aS
		goto l
	}
	cb = b8
	aU = aS
	goto W
a4:
	b9 = m.Env.PyIter_Next(m, c)
	a = m.M
	if b9 != 0 {
		g = b9
		goto l
	}
	d8 = Fn3839(m)
	a = m.M
	v = 0
	I = d8
	goto k
aS:
	ec = m.Env.PyObject_GetAttr(m, g, ce)
	a = m.M
	E = ec
	goto aT
aU:
	cg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cg {
		goto X
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ch
	if ch != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	if E != be {
		u = g
		goto aP
	}
	goto aY
aZ:
	eg = m.Env.PyObject_GetAttr(m, g, ci)
	a = m.M
	aV = eg
	goto a0
a1:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ck = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cm {
		goto Z
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cn
	if cn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	co = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < co {
		goto aa
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cp
	if cp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto ab
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	cs = *(*int32)(unsafe.Add(a, uint32(z)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = Q
	if ac == 0 {
		goto F
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ct {
		goto F
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cu
	if cu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	if e == 0 {
		goto G
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto G
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	if f == 0 {
		goto H
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		goto H
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	aj = aV
	ak = g
	goto aE
}
func Fn5579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, dd, b, d, de, au, av, aV, df, dg, o, ad, dh, di, dj, ae int32
	var aW, e, aX, dk, aw, dl, F, aY, af, dm, dn, do, aZ, a0, a1, dp int32
	var dq, dr, a2, h, a3, ds, ax, dt, G, a4, a5, du, dv, dw, a6, i int32
	var dx, a7, dy, a8, dz, dA, p, a9, dB, dC, ay, az, ba, bb, bc, bd int32
	var z, q, be, bf, dD, dE, r, bg, H, bh, bi, bj, bk, bl, bm, bn int32
	var bo, aA, bp, bq, br, dF, dG, aB, aC, bs, bt, bu, bv, bw, A, I int32
	var bx, by, c, bz, bA, bB, bC, bD, bE, bF, s, B, bG, bH, dH, bI int32
	var k, l, dI, aD, bJ, dJ, g, aE, bK, dK, f, bL, bM, bN, bO, dL int32
	var dM, bP, bQ, n, dN, dO, bR, bS, bT, bU, bV, bW, bX, bY, dP, dQ int32
	var ag, bZ, b0, b1, b2, b3, b4, b5, dR, aF, dS, J, b6, b7, dT, dU int32
	var dV, b8, j, b9, aG, dW, dX, K, ca, cb, L, dY, dZ, N, O, cc int32
	var cd, aH, aI, ce, cf, P, t, ah, ai, aj, cg, ch, ci, cj, ck, d0 int32
	var u, cl, d1, d2, cm, cn, co, cp, cq, cr, aJ, ak, cs, ct, v, d3 int32
	var cu, cv, cw, cx, d4, d5, d6, d7, cy, C, D, cz, cA, cB, cC, cD int32
	var d8, d9, ea, cE, Q, R, cF, cG, aK, aL, aM, aN, aO, aP, S, cH int32
	var cI, aQ, cJ, cK, cL, cM, cN, aR, al, am, E, an, ao, ap, aq, ar int32
	var as, cO, cP, T, U, V, W, cQ, X, aS, aT, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, aU, Y, Z, aa, c2, c3, w, x, c4, c5 int32
	var y, at, c6, c7, c8, c9, da, db, dc, ab int32
	var eb int64
	_, _ = dj, do
	ac = 0
	dd = m.G0
	b = dd - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == ac {
		ab = ac
		goto d
	}
	de = m.G1
	eb = *(*int64)(unsafe.Add(a, uint32(de)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eb
	if l3 == 0 {
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto a
	}
	if au == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 15782
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 100125
	dm = m.G15
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, af+99579, b)
	a = m.M
a:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto A
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	dc = m.G1
	Fn5423(m, dc+15753, 163, dc+1681)
	a = m.M
	ab = ac
d:
	m.G0 = b + 80
	return ab
b:
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at == 0 {
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c6 {
		goto g
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c7
	if c7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
g:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c8 {
		ab = y
		goto d
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c9
	if c9 != 0 {
		ab = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ab = y
	goto d
e:
	if x == 0 {
		y = w
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c4 {
		y = w
		goto b
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c5
	if c5 != 0 {
		y = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	y = w
	goto b
h:
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		w = Y
		x = aa
		goto e
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		w = Y
		x = aa
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	w = Y
	x = aa
	goto e
B:
	if W == 0 {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cR {
		goto i
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cS
	if cS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	if X == 0 {
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		goto j
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cU
	if cU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	if V == 0 {
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cV {
		goto k
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cW
	if cW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	if U == 0 {
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cX {
		goto l
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cY
	if cY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	if T == 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cZ {
		goto m
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c0
	if c0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	c1 = m.G1
	Fn5423(m, c1+15753, cQ, c1+1681)
	a = m.M
	aU = 0
	if aS == aU {
		w = aU
		x = aT
		goto e
	}
	Y = aU
	Z = aS
	aa = aT
	goto h
f:
	cO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cO {
		goto C
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cP
	if cP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	T = al
	U = am
	V = an
	W = ap
	cQ = aq
	X = ao
	aS = ar
	aT = as
	goto B
D:
	aR = 0
	al = cJ
	am = cK
	E = h
	an = cL
	ao = cM
	ap = aR
	aq = cN
	ar = aR
	as = aR
	goto f
E:
	aQ = 0
	cJ = aQ
	cK = aQ
	cL = cH
	cM = aQ
	cN = cI
	goto D
F:
	cH = 0
	cI = 164
	goto E
G:
	S = 0
	if aL == S {
		T = aK
		U = S
		V = aM
		W = aN
		cQ = aO
		X = S
		aS = c
		aT = aP
		goto B
	}
	al = aK
	am = S
	E = aL
	an = aM
	ao = S
	ap = aN
	aq = aO
	ar = c
	as = aP
	goto f
c:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cF {
		goto H
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cG
	if cG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	aK = Q
	aL = c
	aM = R
	aN = s
	aO = 165
	aP = 0
	goto G
aj:
	d8 = m.G1
	d9 = m.G6
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	m.Env.PyErr_SetString(m, ea, d8+37622)
	a = m.M
	cE = 0
	Q = cE
	R = cE
	goto c
n:
	cD = m.G1
	Fn5423(m, cD+15753, 164, cD+1681)
	a = m.M
	y = 0
	goto b
o:
	a3 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[40])))
	ax = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[41])))
	dt = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, ds, ax, dt)
	a = m.M
	if G == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		i = G
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a4 + 1
	i = G
I:
	dx = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[42])))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if a8 == 0 {
		goto al
	}
	dz = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, e, a7)
	a = m.M
	p = dz
am:
	a9 = 164
	if p == 0 {
		cH = i
		cI = a9
		goto E
	}
	dB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dC = m.G23
	if dB == dC {
		goto an
	}
	z = i
	q = 0
	be = b + 60
	bf = -2147483647
ao:
	dD = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	dE = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[43])))
	if r == 0 {
		bp = p
		bq = z
		br = q
		goto ap
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bg + 1
aq:
	H = m.Env.PyObject_Vectorcall(m, z, be, bf, r)
	a = m.M
	if q == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if H != 0 {
		goto ar
	}
	aA = 0
	bp = aA
	bq = aA
	br = aA
ap:
	cJ = 0
	cK = bp
	cL = bq
	cM = br
	cN = a9
	goto D
as:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto at
	}
	dp = m.G18
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, a1, dq)
	a = m.M
	if dr == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	a2 = Fn5426(m, aw)
	a = m.M
	if a2 == 0 {
		goto n
	}
	h = a2
	goto o
au:
	if o == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
q:
	aX = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[40])))
	aw = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[44])))
	dl = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dk, aw, dl)
	a = m.M
	if F == 0 {
		goto as
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		h = F
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
	h = F
	goto o
y:
	if l2 != 1 {
		goto ai
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aW + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	e = ae
	goto q
z:
	df = m.G1
	dg = Fn5541(m, l3, l1+l2<<2, b+56, d, b+52, l2, au, df+15782, 1)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dg < 0 {
		goto au
	}
	if l2 != 0 {
		e = o
		goto q
	}
	if o != 0 {
		e = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 15782
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 100125
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ad+99579, b+32)
	a = m.M
	goto a
ah:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aV {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aV + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	goto z
ak:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto ax
	}
	du = m.G18
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, a5, dv)
	a = m.M
	if dw == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	a6 = Fn5426(m, ax)
	a = m.M
	if a6 == 0 {
		goto F
	}
	i = a6
	goto I
al:
	dA = m.Env.PyObject_GetAttr(m, e, a7)
	a = m.M
	p = dA
	goto am
an:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ba {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ba + 1
ay:
	bb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bb {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bb + 1
az:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto M
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	z = ay
	q = az
	be = b + 56
	bf = 2
	goto ao
ar:
	dF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dG = m.G23
	if dF == dG {
		goto aA
	}
	bw = -2147483647
	A = 0
	I = h
	bx = b + 60
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	by = 0
	c = Fn5418(m, I, bx, bw, by)
	a = m.M
	if A == by {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	bD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if c == 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + 1
aC:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s != 0 {
		goto aD
	}
	B = 0
	al = B
	am = B
	E = c
	an = B
	ao = B
	ap = B
	aq = 165
	ar = c
	as = B
	goto f
aA:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bs {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bs + 1
aE:
	bt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bt {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bt + 1
aF:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto P
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	bw = 2
	A = aC
	I = aB
	bx = b + 56
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bG = m.Env.PyDict_Size(m, d)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bH + 1
aG:
	dH = m.Env.PyDict_Size(m, d)
	a = m.M
	if bG != dH {
		goto aj
	}
	bI = 0
	k = bI
	l = bI
aH:
	dI = m.Env.PyDict_Next(m, d, b+72, b+56, b+76)
	a = m.M
	if dI == 0 {
		goto aI
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bJ {
		g = aD
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bJ + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = dJ
aJ:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bK {
		f = aE
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bK + 1
	dK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = dK
aK:
	if l == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto s
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if k == 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	dL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dM = m.G14
	if dL != dM {
		goto aL
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		n = g
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bP + 1
	n = g
Q:
	dN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dO = m.G14
	if dN != dO {
		goto aM
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		v = f
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bR + 1
	v = f
R:
	d3 = m.Env.PyDict_SetItem(m, s, n, v)
	a = m.M
	if d3 != 0 {
		C = n
		D = v
		goto S
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cu {
		goto T
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cv
	if cv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	cw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cw {
		goto U
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cx
	if cx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	d4 = m.Env.PyDict_Size(m, d)
	a = m.M
	if bG == d4 {
		k = f
		l = g
		goto aH
	}
	d5 = m.G1
	d6 = m.G6
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	m.Env.PyErr_SetString(m, d7, d5+37622)
	a = m.M
aN:
	cy = 0
	C = cy
	D = cy
S:
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	if f == 0 {
		Q = C
		R = D
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cB {
		Q = C
		R = D
		goto c
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	if cC != 0 {
		Q = C
		R = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	Q = C
	R = D
	goto c
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto W
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if l == 0 {
		goto u
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto u
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if k == 0 {
		goto v
	}
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, dQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto Y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	if ag != 0 {
		goto aO
	}
	ak = 165
w:
	cs = m.G1
	Fn5423(m, cs+15753, ak, cs+1681)
	a = m.M
	ct = 0
	Y = ct
	Z = c
	aa = ct
	goto h
aL:
	bQ = m.Env.PyObject_Str(m, g)
	a = m.M
	if bQ == 0 {
		goto aN
	}
	n = bQ
	goto Q
aM:
	bS = m.Env.PyObject_Str(m, f)
	a = m.M
	if bS != 0 {
		v = bS
		goto R
	}
	C = n
	D = 0
	goto S
aO:
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b3 {
		goto Z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b4
	if b4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Z:
	b5 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[40])))
	aF = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[46])))
	dS = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aF, dS)
	a = m.M
	if J == 0 {
		goto aP
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		j = J
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = b6 + 1
	j = J
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b9 + 1
aQ:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	K = m.Env.PyObject_VectorcallMethod(m, dX, b+56, int32(-2147483647), aG)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto ab
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if K != 0 {
		goto aR
	}
	L = 0
	al = L
	am = L
	E = j
	an = aG
	ao = L
	ap = L
	aq = 166
	ar = c
	as = L
	goto f
aP:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto ac
	}
	dT = m.G18
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, b7, dU)
	a = m.M
	if dV != 0 {
		goto aS
	}
	ak = 166
	goto w
ac:
	b8 = Fn5426(m, aF)
	a = m.M
	if b8 != 0 {
		j = b8
		goto aa
	}
	ak = 166
	goto w
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
aR:
	dY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dZ = m.G23
	if dY == dZ {
		goto aT
	}
	P = 0
	t = j
	ah = -2147483647
	ai = b + 60
x:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	aj = Fn5418(m, t, ai, ah, 0)
	a = m.M
	Fn5398(m, P)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cg {
		goto ad
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ch
	if ch != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto ae
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	if aj != 0 {
		goto aU
	}
	ak = 166
	goto w
aT:
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cc {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cc + 1
aV:
	cd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cd {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cd + 1
aW:
	aH = 2
	aI = b + 56
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		P = O
		t = N
		ah = aH
		ai = aI
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	if cf != 0 {
		P = O
		t = N
		ah = aH
		ai = aI
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	P = O
	t = N
	ah = aH
	ai = aI
	goto x
aU:
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ck + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	d0 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[48])))
	if u != 0 {
		goto aY
	}
	cr = e
aZ:
	aJ = 0
	aK = aJ
	aL = cr
	aM = aJ
	aN = aJ
	aO = 167
	aP = aj
	goto G
aY:
	cl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cl {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cl + 1
a0:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[49])))
	cm = m.Env.PyObject_VectorcallMethod(m, d2, b+56, int32(-2147483647), u)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto af
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cp {
		goto ag
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cq
	if cq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	if cm != 0 {
		Y = cm
		Z = c
		aa = aj
		goto h
	}
	cr = 0
	goto aZ
}
func Fn5584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, b, aQ, c7, Y, aR, ap, aS, aq, aT, ar, c8, c9, as, aU, at int32
	var aV, Z, da, db, dc, au, dd, de, aW, av, aw, aX, df, aY, aZ, ax int32
	var y, z, dg, dh, di, dj, a0, h, a1, j, dk, dl, ay, a2, dm, a3 int32
	var a4, d, a5, dn, az, do, D, a6, a7, dp, dq, dr, a8, f, a9, ds int32
	var aA, dt, E, ba, bb, du, dv, dw, bc, k, dx, bd, dy, be, dz, dA int32
	var t, dB, dC, aB, aC, bf, bg, bh, bi, A, bj, u, bk, dD, dE, v int32
	var bl, F, bm, bn, bo, bp, bq, br, bs, bt, dF, dG, aD, aE, bu, bv int32
	var bw, bx, G, by, bz, B, bA, c, bB, bC, bD, bE, bF, bG, bH, dH int32
	var dI, bI, bJ, bK, aa, bL, dJ, bM, aF, g, ab, e, l, dK, dL, bN int32
	var dM, aG, bO, aH, bP, aI, bQ, aJ, bR, bS, dN, dO, dP, bT, bU, bV int32
	var dQ, aK, dR, H, bW, bX, dS, dT, dU, bY, i, bZ, b0, dV, dW, I int32
	var b1, b2, dX, dY, dZ, J, K, b3, b4, aL, aM, b5, b6, ac, o, w int32
	var ad, b7, L, b8, b9, ca, cb, cc, cd, aN, ce, cf, d0, x, cg, d1 int32
	var d2, ch, ci, cj, ck, cl, aO, ae, af, aP, cm, C, ag, cn, co, cp int32
	var d3, d4, d5, ah, cq, cr, cs, ct, N, O, P, cu, cv, cw, cx, cy int32
	var cz, cA, p, q, r, cB, Q, R, S, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, T, U, V, cL, cM, cN, cO, cP, cQ, cR, cS, cT, ai, aj int32
	var cU, n, s, cV, cW, ak, cX, cY, al, cZ, c0, W, am, d6, d7, d8 int32
	var an, c1, c2, ao, c3, c4, c5, X int32
	var d9 int64
	_, _ = dc, d8
	c6 = m.G0
	b = c6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aQ = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c7
	d9 = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d9
	if l3 == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto d
	}
	if Y == 0 {
		goto x
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto y
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 15733
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 20997
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, Z+99579, b)
	a = m.M
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao == 0 {
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c3 {
		goto i
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c4
	if c4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
i:
	c5 = m.G1
	Fn5423(m, c5+15704, 173, c5+1681)
	a = m.M
	X = 0
f:
	m.G0 = b + 80
	return X
d:
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == 0 {
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c1 {
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c2
	if c2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 15733
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 20997
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, am+99579, b+32)
	a = m.M
	goto d
af:
	W = y + 2
	goto b
ag:
	W = y + 3
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a1 + 1
ah:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+87)))
	if dl&16 == 0 {
		d = h
		goto z
	}
	ay = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ay != 0 {
		goto ai
	}
	ai = 175
	aj = h
j:
	cU = m.G1
	Fn5423(m, cU+15704, ai, cU+1681)
	a = m.M
	n = 0
	s = aj
c:
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak == 0 {
		goto k
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto k
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al == 0 {
		X = n
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		X = n
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		X = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	X = n
	goto f
B:
	aW = (2 - l2) & 3
	if aW == 0 {
		ax = l2
		goto aj
	}
	av = l2
	aw = b + 56 + l2<<2
	aX = aW
ak:
	df = *(*int32)(unsafe.Add(a, uint32(aw)))
	if df == 0 {
		W = av
		goto b
	}
	aY = av + 1
	aZ = aX + -1
	if aZ != 0 {
		av = aY
		aw = aw + 4
		aX = aZ
		goto ak
	}
	ax = aY
aj:
	if uint32(l2+1) < 3 {
		goto g
	}
	y = ax
	z = b + 56 + ax<<2
al:
	dg = *(*int32)(unsafe.Add(a, uint32(z)))
	if dg == 0 {
		W = y
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if dh != 0 {
		goto am
	}
	W = y + 1
	goto b
ac:
	au = 0
	dd = m.G1
	de = Fn5541(m, l3, aR, b+64, au, b+56, l2, Y, dd+15733, au)
	a = m.M
	if de < au {
		goto d
	}
	goto B
x:
	if l2 != 2 {
		goto ae
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aU + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aV {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aV + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto g
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = 0
	c8 = m.G1
	c9 = Fn5541(m, l3, aR, b+64, ar, b+56, l2, Y, c8+15733, ar)
	a = m.M
	if c9 < ar {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto B
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	goto y
am:
	di = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if di == 0 {
		goto af
	}
	dj = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if dj == 0 {
		goto ag
	}
	a0 = y + 4
	if a0 != 2 {
		y = a0
		z = z + 16
		goto al
	}
	goto g
z:
	a5 = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[40])))
	az = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[44])))
	do = *(*int32)(unsafe.Add(a, uint32(az)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dn, az, do)
	a = m.M
	if D == 0 {
		goto ar
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		f = D
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a6 + 1
	f = D
C:
	a9 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[40])))
	aA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[41])))
	dt = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aA, dt)
	a = m.M
	if E == 0 {
		goto as
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		k = E
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ba + 1
	k = E
D:
	dx = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[42])))
	dy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if be == 0 {
		goto at
	}
	dz = m.T0[be].(func(*base.Module, int32, int32) int32)(m, j, bd)
	a = m.M
	t = dz
au:
	if t != 0 {
		goto av
	}
	cJ = 0
	cK = k
aw:
	T = cJ
	U = cK
	V = 0
ax:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto E
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if V == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cN {
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cO
	if cO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	if U == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	if T == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	cT = m.G1
	Fn5423(m, cT+15704, 176, cT+1681)
	a = m.M
	n = 0
	s = d
	goto c
ai:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a2 + 1
ay:
	dm = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(dm))) = h
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	d = ay
	goto z
ar:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto G
	}
	dp = m.G18
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, a7, dq)
	a = m.M
	if dr != 0 {
		goto az
	}
	ai = 176
	aj = d
	goto j
G:
	a8 = Fn5426(m, az)
	a = m.M
	if a8 != 0 {
		f = a8
		goto C
	}
	ai = 176
	aj = d
	goto j
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
o:
	cI = 0
	cJ = cI
	cK = cI
	goto aw
as:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto aA
	}
	du = m.G18
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bb, dv)
	a = m.M
	if dw == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bc = Fn5426(m, aA)
	a = m.M
	if bc == 0 {
		goto o
	}
	k = bc
	goto D
at:
	dA = m.Env.PyObject_GetAttr(m, j, bd)
	a = m.M
	t = dA
	goto au
av:
	dB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dC = m.G23
	if dB == dC {
		goto aB
	}
	A = k
	bj = b + 68
	u = 0
	bk = -2147483647
aC:
	dD = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	dE = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[43])))
	if v == 0 {
		T = t
		U = A
		V = u
		goto ax
	}
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bl {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bl + 1
aD:
	F = m.Env.PyObject_Vectorcall(m, A, bj, bk, v)
	a = m.M
	if u == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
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
	if F == 0 {
		goto o
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dG = m.G23
	if dF == dG {
		goto aE
	}
	G = f
	by = -2147483647
	bz = b + 68
	B = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	bA = 0
	c = Fn5418(m, G, bz, by, bA)
	a = m.M
	if B == bA {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	if bC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		goto K
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	if c != 0 {
		goto aG
	}
	ai = 176
	aj = d
	goto j
aB:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bf {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bf + 1
aH:
	bg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bg {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bg + 1
aI:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto M
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	A = aB
	bj = b + 64
	u = aC
	bk = 2
	goto aC
aE:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bu {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bu + 1
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bv {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bv + 1
aK:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	G = aD
	by = 2
	bz = b + 64
	B = aE
	goto aF
aG:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = m.G31
	if bH == dH {
		goto aL
	}
	dI = m.G32
	if bH != dI {
		goto aM
	}
aL:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		aF = bI
		g = d
		ab = bI
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
	bK = 0
	aF = bK
	g = d
	ab = bK
O:
	e = 0
	l = aF
r:
	if ab != 0 {
		goto aN
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dL = m.G31
	bN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dK != dL {
		goto aO
	}
	if bN <= l {
		goto h
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(dM+l<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bO < 1073741824 {
		aI = aG
		bQ = bO
		goto P
	}
	aJ = aG
Q:
	C = aJ
	ag = l + 1
aP:
	if e == 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto s
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cp + 1
aQ:
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, d5, b+64, int32(-2147483645), int32(0))
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if ah != 0 {
		goto aR
	}
	N = C
	O = 178
	P = g
S:
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	if cu <= 1073741823 {
		goto aS
	}
	p = N
	q = 0
	r = O
a:
	cB = m.G1
	Fn5423(m, cB+15704, r, cB+1681)
	a = m.M
	Q = 0
	R = p
	S = q
aT:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		goto T
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if R == 0 {
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cE {
		goto t
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cF
	if cF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	if S == 0 {
		n = Q
		s = d
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cG {
		n = Q
		s = d
		goto c
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cH
	if cH != 0 {
		n = Q
		s = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	n = Q
	s = d
	goto c
U:
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	p = cx
	q = cy
	r = cz
	goto a
aM:
	aa = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aa == 0 {
		bL = 0
		p = bL
		q = bL
		r = 177
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dJ)+112))
	if bM != 0 {
		aF = -1
		g = aa
		ab = bM
		goto O
	}
	N = 0
	O = 177
	P = aa
	goto S
h:
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bT {
		goto V
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	if bU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	bV = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[40])))
	aK = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[46])))
	dR = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aK, dR)
	a = m.M
	if H == 0 {
		goto aU
	}
	bW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bW {
		i = H
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bW + 1
	i = H
W:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
aV:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	I = m.Env.PyObject_VectorcallMethod(m, dW, b+64, int32(-2147483647), b0)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto X
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	if I != 0 {
		goto aW
	}
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = dX
	ae = 0
	af = 179
	aP = i
aX:
	if 1073741823 < aO {
		p = e
		q = ae
		r = af
		goto a
	}
	cm = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cm
	if cm == 0 {
		cx = e
		cy = ae
		cz = af
		cA = aP
		goto U
	}
	p = e
	q = ae
	r = af
	goto a
aN:
	bR = m.T0[ab].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if bR != 0 {
		C = bR
		ag = l
		goto aP
	}
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto h
	}
	dN = m.G27
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = Fn5458(m, bS, dO)
	a = m.M
	if dP != 0 {
		goto aY
	}
	N = e
	O = 177
	P = g
	goto S
P:
	*(*int32)(unsafe.Add(a, uint32(aI))) = bQ + 1
	aJ = aI
	goto Q
aO:
	if bN <= l {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+16+l<<2)))
	bP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bP {
		aJ = aH
		goto Q
	}
	aI = aH
	bQ = bP
	goto P
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
u:
	p = e
	q = 0
	r = 179
	goto a
aU:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aZ
	}
	dS = m.G18
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bX, dT)
	a = m.M
	if dU == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bY = Fn5426(m, aK)
	a = m.M
	if bY == 0 {
		goto u
	}
	i = bY
	goto W
aW:
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dZ = m.G23
	if dY == dZ {
		goto a0
	}
	ac = -2147483647
	o = 0
	w = i
	ad = b + 68
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	b7 = 0
	L = Fn5418(m, w, ad, ac, b7)
	a = m.M
	if o == b7 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cc {
		goto Z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cd
	if cd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	if L == 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		cf = aN
		goto a1
	}
	ce = aN + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ce
	cf = ce
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	d0 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[48])))
	if x == 0 {
		goto a2
	}
	cg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cg {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cg + 1
a3:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[49])))
	ch = m.Env.PyObject_VectorcallMethod(m, d2, b+64, int32(-2147483647), x)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ci {
		goto aa
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cj
	if cj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	ck = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ck {
		goto ab
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cl
	if cl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	if ch != 0 {
		Q = ch
		R = e
		S = L
		goto aT
	}
	p = e
	q = L
	r = 180
	goto a
a0:
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b3 + 1
a4:
	b4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b4 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = b4 + 1
a5:
	aL = 2
	aM = b + 64
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		ac = aL
		o = K
		w = J
		ad = aM
		goto v
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		ac = aL
		o = K
		w = J
		ad = aM
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ac = aL
	o = K
	w = J
	ad = aM
	goto v
a2:
	aO = cf
	ae = L
	af = 180
	aP = j
	goto aX
aR:
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cs {
		e = C
		l = ag
		goto r
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct
	if ct != 0 {
		e = C
		l = ag
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	e = C
	l = ag
	goto r
aS:
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cv
	cw = 0
	if cv != 0 {
		p = N
		q = cw
		r = O
		goto a
	}
	cx = N
	cy = cw
	cz = O
	cA = P
	goto U
}
func Fn6595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c0, b, ah, c1, ai, aj, aP, ak, aQ, al, aR, am, aS, c2, c3, aT int32
	var c4, aU, c5, aV, Q, aW, c6, aX, c7, aY, R, c8, an, c9, ao, S int32
	var aZ, a0, T, a1, ap, aq, ar, a2, as, a3, da, a4, db, a5, at, dc int32
	var a6, dd, a7, D, de, a8, a9, df, dg, dh, y, f, ba, c, au, di int32
	var bb, dj, bc, dk, dl, bd, be, dm, bf, dn, bg, do, dp, bh, av, v int32
	var dq, bi, dr, bj, ds, dt, bk, bl, bm, bn, e, bo, bp, du, aw, dv int32
	var E, bq, br, dw, dx, dy, bs, ax, F, dz, bt, dA, bu, dB, dC, w int32
	var ay, bv, dD, bw, bx, by, bz, bA, dE, az, dF, G, bB, bC, dG, dH int32
	var dI, bD, aA, H, dJ, bE, dK, bF, dL, dM, x, bG, dN, bH, bI, bJ int32
	var bK, bL, dO, bM, dP, bN, dQ, dR, bO, bP, bQ, bR, dS, bS, bT, dT int32
	var dU, dV, bU, dW, bV, bW, aB, q, bX, bY, dX, dY, aC, bZ, b0, dZ int32
	var z, b1, d, U, aD, g, h, d0, d1, d2, d3, d4, aE, b2, d5, b3 int32
	var aF, b4, d6, b5, b6, d7, aG, d8, aH, b7, d9, aI, ea, eb, aJ, b8 int32
	var b9, aK, ca, ec, V, cb, cc, i, ed, ee, cd, aL, ce, aM, cf, cg int32
	var ch, ci, ef, aN, cj, ck, aO, cl, cm, cn, eg, eh, I, co, cp, cq int32
	var cr, J, K, cs, ct, cu, cv, n, o, p, r, s, t, u, cw, cx int32
	var j, k, l, W, cy, cz, L, N, O, X, cA, cB, cC, A, B, C int32
	var cD, cE, cF, cG, Y, cH, cI, Z, cJ, cK, aa, cL, cM, ab, cN, cO int32
	var cP, ac, ei, ej, ek, ad, cQ, cR, ae, cS, cT, af, cU, cV, ag, cW int32
	var cX, cY, P int32
	var cZ, el, em int64
	_, _, _ = de, dh, ek
	c0 = m.G0
	b = c0 - 128
	m.G0 = b
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cZ
	ah = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c1
	el = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = el
	em = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = em
	if l3 == 0 {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto j
	}
	if ai == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 20997
	de = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Z
	}
	a8 = D + 4790
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	if l2 < 2 {
		goto ab
	}
	a9 = 4
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, D+99579, b)
	a = m.M
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae == 0 {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cS {
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cT
	if cT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
k:
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if af == 0 {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cU {
		goto l
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cV
	if cV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
l:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ag == 0 {
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cW {
		goto m
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cX
	if cX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
m:
	cY = m.G1
	Fn6495(m, cY+75501, 19, cY+1380)
	a = m.M
	P = 0
f:
	m.G0 = b + 128
	return P
j:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ad == 0 {
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cQ {
		goto e
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cR
	if cR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 20997
	ei = m.G15
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, ac+99579, b+32)
	a = m.M
	goto j
c:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	di = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[56])))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dj)+76))
	if bc == au {
		goto ad
	}
	dk = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, c, bb, ba)
	a = m.M
	bd = dk
ae:
	be = 0
	if be <= bd {
		goto af
	}
	j = be
	k = 0
	l = 25
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		L = j
		N = k
		O = l
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		L = j
		N = k
		O = l
		goto g
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		L = j
		N = k
		O = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	L = j
	N = k
	O = l
g:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cB
	if cB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	cC = m.G1
	Fn6495(m, cC+75501, O, cC+1380)
	a = m.M
	A = L
	B = 0
	C = N
F:
	if A == 0 {
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cD {
		goto o
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cE
	if cE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	if C == 0 {
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cF {
		goto p
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cG
	if cG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y == 0 {
		goto q
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		goto q
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cI
	if cI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		goto r
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cJ {
		goto r
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cK
	if cK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aa == 0 {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cL {
		goto s
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cM
	if cM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab == 0 {
		P = B
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cN {
		P = B
		goto f
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cO
	if cO != 0 {
		P = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	P = B
	goto f
z:
	ao = 0
	switch l2 + -2 {
	case 0:
		ap = ao
		aq = ao
		goto G
	case 1:
		a0 = ao
		goto H
	case 2:
		goto ag
	default:
		goto Y
	}
A:
	c2 = m.G1
	c3 = Fn6596(m, l3, l1+l2<<2, b+64, b+96, l2, ai, c2+76841)
	a = m.M
	if c3 < 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT != 0 {
		Q = aT
		goto ah
	}
	c4 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aU {
		goto ai
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aU + 1
ai:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	Q = aV
ah:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aW != 0 {
		R = aW
		goto aj
	}
	c6 = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aX {
		goto ak
	}
	c7 = m.G10
	*(*int32)(unsafe.Add(a, uint32(c7))) = aX + 1
ak:
	aY = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	R = aY
aj:
	if 1 < uint32(l2) {
		y = R
		f = Q
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if c8 == 0 {
		cP = l2
		goto E
	}
	an = l2 + 1
	if an == 2 {
		y = R
		f = Q
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b+96+an<<2)))
	if c9 == 0 {
		cP = an
		goto E
	}
	y = R
	f = Q
	goto c
B:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aS {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aS + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	goto A
C:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	goto B
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aQ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	goto C
X:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aP + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	goto D
G:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a2 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a2 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a3 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	if aq != 0 {
		at = aq
		goto ar
	}
	da = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < a4 {
		goto as
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = a4 + 1
as:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	at = a5
ar:
	if ap != 0 {
		y = ap
		f = at
		goto c
	}
	dc = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < a6 {
		goto at
	}
	dd = m.G10
	*(*int32)(unsafe.Add(a, uint32(dd))) = a6 + 1
at:
	a7 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	y = a7
	f = at
	goto c
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a1 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a1 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	ap = a0
	aq = T
	goto G
ag:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	a0 = S
	goto H
Z:
	a8 = D + 5543
	goto aa
ab:
	a9 = 2
	goto ac
ad:
	dl = m.Env.PyObject_SetAttr(m, c, bb, ba)
	a = m.M
	bd = dl
	goto ae
af:
	dm = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[57])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dn)+76))
	if bg == 0 {
		goto aw
	}
	do = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, c, bf, y)
	a = m.M
	bh = do
ax:
	av = 0
	if av <= bh {
		goto ay
	}
	j = av
	k = 0
	l = 26
	goto b
aw:
	dp = m.Env.PyObject_SetAttr(m, c, bf, y)
	a = m.M
	bh = dp
	goto ax
ay:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		j = av
		k = 0
		l = 27
		goto b
	}
	dq = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[58])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dr)+76))
	if bj == 0 {
		goto az
	}
	ds = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, c, bi, v)
	a = m.M
	bk = ds
aA:
	bl = 0
	if bl <= bk {
		goto aB
	}
	n = bl
	o = v
	p = 27
a:
	r = n
	s = o
	t = 0
	u = p
d:
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		j = r
		k = t
		l = u
		goto b
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cx
	if cx != 0 {
		j = r
		k = t
		l = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = r
	k = t
	l = u
	goto b
az:
	dt = m.Env.PyObject_SetAttr(m, c, bi, v)
	a = m.M
	bk = dt
	goto aA
aB:
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		bo = 0
		j = bo
		k = bo
		l = 29
		goto b
	}
	bp = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[59])))
	aw = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[60])))
	dv = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, du, aw, dv)
	a = m.M
	if E == 0 {
		goto aC
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bq + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	F = E
aE:
	dz = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[61])))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bu == 0 {
		goto aF
	}
	dB = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	w = dB
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	ay = 29
	if w != 0 {
		goto aH
	}
	n = 0
	o = e
	p = ay
	goto a
aC:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto J
	}
	dw = m.G18
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, br, dx)
	a = m.M
	if dy != 0 {
		goto aI
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bs
	n = bs
	o = e
	p = 29
	goto a
J:
	ax = Fn6537(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	if ax != 0 {
		F = ax
		goto aE
	}
	n = 0
	o = e
	p = 29
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aF:
	dC = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	w = dC
	goto aG
aH:
	bv = 0
	dD = m.Env.PyDict_SetItem(m, e, F, w)
	a = m.M
	if dD < bv {
		n = bv
		o = e
		p = ay
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		goto K
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	bA = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[59])))
	az = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[62])))
	dF = *(*int32)(unsafe.Add(a, uint32(az)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dE, az, dF)
	a = m.M
	if G == 0 {
		goto aJ
	}
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bB + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	H = G
aL:
	dJ = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[63])))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bF == 0 {
		goto aM
	}
	dL = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	x = dL
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	if x == 0 {
		goto M
	}
	bG = 0
	dN = m.Env.PyDict_SetItem(m, e, H, x)
	a = m.M
	if dN < bG {
		n = bG
		o = e
		p = ay
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto O
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	dO = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[64])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dP)+76))
	if bN == bL {
		goto aO
	}
	dQ = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, c, bM, e)
	a = m.M
	bO = dQ
aP:
	bP = 0
	if bP <= bO {
		goto aQ
	}
	n = bP
	o = e
	p = 28
	goto a
M:
	n = 0
	o = e
	p = 30
	goto a
aJ:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto P
	}
	dG = m.G18
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bC, dH)
	a = m.M
	if dI != 0 {
		goto aR
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	n = bD
	o = e
	p = 30
	goto a
P:
	aA = Fn6537(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	if aA == 0 {
		goto M
	}
	H = aA
	goto aL
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aM:
	dM = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	x = dM
	goto aN
aO:
	dR = m.Env.PyObject_SetAttr(m, c, bM, e)
	a = m.M
	bO = dR
	goto aP
aQ:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto Q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	dS = m.G5
	if f != dS {
		goto aS
	}
	bS = 0
	J = bS
	K = bS
t:
	cs = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ct {
		A = J
		B = cs
		C = K
		goto F
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct + 1
	A = J
	B = cu
	C = K
	goto F
R:
	L = 0
	N = cv
	O = 33
	goto g
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dT = m.G33
	dU = m.G11
	dV = m.G1
	bU = base.B2i32(bT != dU) & base.B2i32(bT != dT)
	if bU != 0 {
		goto aT
	}
	dW = m.Env.PyDict_Size(m, f)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bV + 1
aU:
	d = f
	U = dW
u:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	g = aD
	h = aD
aV:
	if bU != 0 {
		goto aW
	}
	d0 = m.Env.PyDict_Size(m, d)
	a = m.M
	if U == d0 {
		goto aX
	}
	d1 = m.G1
	d2 = m.G6
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	m.Env.PyErr_SetString(m, d3, d1+37622)
	a = m.M
	V = -1
v:
	switch V + 1 {
	case 0:
		r = g
		s = d
		t = h
		u = 33
		goto d
	case 1:
		goto w
	default:
	}
S:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if g == 0 {
		goto x
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto x
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if h == 0 {
		goto y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cl {
		goto y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cm
	if cm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	I = m.Env.PyObject_VectorcallMethod(m, eh, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto T
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if I != 0 {
		goto aZ
	}
	r = aN
	s = d
	t = aO
	u = 34
	goto d
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[66])))
	if bW == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aB = 0
	q = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483647), aB)
	a = m.M
	if q != 0 {
		goto a1
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	cv = bX
	goto R
h:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	b1 = 0
	if z == b1 {
		cv = b1
		goto R
	}
	d = z
	U = 0
	goto u
a0:
	dZ = m.Env.PyObject_GetIter(m, f)
	a = m.M
	z = dZ
	goto h
a1:
	bY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dX = m.G32
	if bY == dX {
		d = q
		U = aB
		goto u
	}
	dY = m.G31
	if bY == dY {
		d = q
		U = aB
		goto u
	}
	aC = m.Env.PyObject_GetIter(m, q)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		z = aC
		goto h
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		z = aC
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	z = aC
	goto h
i:
	ed = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+87)))
	if ee&4 == 0 {
		goto a2
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cd != 2 {
		goto a3
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ce {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ce + 1
a4:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cf {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cf + 1
a5:
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cg {
		goto U
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ch
	if ch != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aL
	goto S
w:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		J = g
		K = h
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		J = g
		K = h
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	J = g
	K = h
	goto t
aW:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d7 = m.G32
	if b6 != d7 {
		goto a6
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d8 <= aG {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG + 1
	aH = *(*int32)(unsafe.Add(a, uint32(d+16+aG<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if b7 < 1073741824 {
		b9 = b7
		aK = aH
		goto V
	}
	i = aH
	goto i
aX:
	d4 = m.Env.PyDict_Next(m, d, b+112, b+64, b+124)
	a = m.M
	if d4 == 0 {
		V = 0
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b2 {
		b3 = aE
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b2 + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b3 = d5
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b3
	aF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b4 {
		b5 = aF
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b4 + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b5 = d6
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	V = 1
	goto v
a9:
	ca = m.Env.PyIter_Next(m, d)
	a = m.M
	if ca != 0 {
		i = ca
		goto i
	}
	ec = Fn6597(m)
	a = m.M
	V = ec
	goto v
V:
	*(*int32)(unsafe.Add(a, uint32(aK))) = b9 + 1
	i = aK
	goto i
a6:
	d9 = m.G31
	if b6 != d9 {
		goto a9
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ea <= aI {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI + 1
	eb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(eb+aI<<2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= b8 {
		i = aJ
		goto i
	}
	b9 = b8
	aK = aJ
	goto V
a2:
	ef = Fn6599(m, i, b+120, b+116)
	a = m.M
	if ef == 0 {
		goto S
	}
	r = g
	s = d
	t = h
	u = 33
	goto d
a3:
	ci = 33
	if cd < 0 {
		r = g
		s = d
		t = h
		u = ci
		goto d
	}
	Fn6598(m, i)
	a = m.M
	r = g
	s = d
	t = h
	u = ci
	goto d
aZ:
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		goto W
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	if cr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g = aN
	h = aO
	goto aV
}
func Fn7270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, dY, b, dZ, aQ, aR, br, aS, d0, d1, A, am, d2, d3, d4, an int32
	var bs, v, q, bt, ao, d5, d6, d7, bu, bv, bw, bx, d8, d9, by, l int32
	var bz, bA, bB, bC, ea, eb, bD, bE, bF, bG, bH, ap, aT, ec, bI, bJ int32
	var ed, aU, aq, ar, as, bK, at, e, W, aV, d, o, f, p, ee, ef int32
	var bL, eg, aW, bM, aX, bN, bO, aY, aZ, bP, bQ, eh, ei, ej, a0, bR int32
	var bS, bT, bU, c, X, bV, bW, au, ek, el, bX, em, bY, en, bZ, eo int32
	var ep, r, eq, b0, er, b1, a1, a2, es, et, b2, eu, ev, ew, ex, b3 int32
	var b4, i, b5, b6, b7, ey, ez, b8, b9, av, ca, eA, cb, a3, cc, cd int32
	var Y, eB, eC, eD, eE, a4, ce, cf, eF, eG, eH, aw, cg, a5, ch, ci int32
	var a6, cj, Z, aa, ck, cl, n, cm, cn, eI, a7, w, ab, eJ, eK, co int32
	var cp, cq, cr, cs, x, y, ct, cu, cv, cw, eL, S, cx, cy, cz, cA int32
	var cB, cC, cD, cE, g, h, cF, cG, eM, eN, j, cH, cI, cJ, cK, cL int32
	var cM, eO, eP, k, cN, cO, cP, cQ, cR, cS, eQ, eR, eS, eT, cT, cU int32
	var cV, eU, eV, eW, eX, cW, cX, cY, cZ, eY, a8, eZ, ac, c0, c1, e0 int32
	var e1, e2, c2, s, e3, c3, e4, c4, e5, e6, t, c5, c6, e7, e8, a9 int32
	var ba, c7, c8, c9, da, db, T, ad, dc, dd, U, de, df, dg, dh, di int32
	var dj, e9, dk, dl, bb, bc, bd, be, bf, bg, dm, dn, do, dp, dq, ae int32
	var af, ag, ah, ai, dr, ds, dt, fa, du, dv, fb, fc, fd, aj, dw, ax int32
	var ay, az, aA, V, aB, aC, aD, aE, aF, aG, dx, dy, bh, bi, bj, bk int32
	var bl, bm, bn, bo, dz, dA, B, C, D, E, F, G, H, I, dB, dC int32
	var J, K, aH, aI, aJ, aK, L, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, fe, aL, aM, aN, bp, aO, dO, N, O, P, Q, R, dP, dQ int32
	var dR, dS, dT, dU, z, u, aP, dV, dW, dX, ak, al int32
	var ff int64
	_, _, _, _, _ = d4, d7, eE, eH, fd
	bq = 0
	dY = m.G0
	b = dY - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	dZ = m.G1
	ff = *(*int64)(unsafe.Add(a, uint32(dZ)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ff
	if l3 == bq {
		goto A
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto b
	}
	if aQ == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 30777
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao + 100125
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, ao+99579, b+48)
	a = m.M
b:
	dX = m.G1
	Fn7086(m, dX+30758, 47, dX+964)
	a = m.M
	ak = 0
	al = b
e:
	m.G0 = al + 112
	return ak
c:
	aP = *(*int32)(unsafe.Add(a, uint32(u)+100))
	if aP == 0 {
		ak = z
		al = u
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dV {
		ak = z
		al = u
		goto e
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dW
	if dW != 0 {
		ak = z
		al = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	ak = z
	al = u
	goto e
ai:
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bw + 1
aj:
	bx = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	by = 0
	l = m.Env.PyObject_VectorcallMethod(m, d9, b+104, int32(-2147483646), by)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto C
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if l != 0 {
		goto ak
	}
	bB = 0
	dJ = bB
	dK = bB
	dL = by
	dM = 60
al:
	dN = m.G1
	Fn7086(m, dN+30758, dM, dN+964)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = 0
	aM = dJ
	aN = dK
	bp = fe
	aO = dL
am:
	if 1073741823 < bp {
		N = aL
		O = aM
		P = aN
		Q = b
		R = aO
		goto m
	}
	dO = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dO
	if dO != 0 {
		N = aL
		O = aM
		P = aN
		Q = b
		R = aO
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	N = aL
	O = aM
	P = aN
	Q = b
	R = aO
m:
	if P == 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dP {
		goto n
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dQ
	if dQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	if O == 0 {
		goto o
	}
	dR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dR {
		goto o
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dS
	if dS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	if R == 0 {
		z = N
		u = Q
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dT {
		z = N
		u = Q
		goto c
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dU
	if dU != 0 {
		z = N
		u = Q
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	z = N
	u = Q
	goto c
an:
	if A == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bu {
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bv
	if bv != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
p:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		goto ai
	}
	bt = m.G1
	Fn7086(m, bt+30758, 59, bt+964)
	a = m.M
	z = 0
	u = b
	goto c
A:
	if l2 != 1 {
		goto ah
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bs {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bs + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	v = an
	goto p
B:
	aS = 0
	d0 = m.G1
	d1 = Fn7271(m, l3, l1+l2<<2, b+104, aS, b+100, l2, aQ, d0+30777, aS)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if d1 < aS {
		goto an
	}
	if l2 != 0 {
		v = A
		goto p
	}
	if A != 0 {
		v = A
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am + 30777
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am + 100125
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, am+99579, b+80)
	a = m.M
	goto b
ag:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < br {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = br + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	goto B
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ea = m.G31
	if bC == ea {
		goto aq
	}
	eb = m.G32
	if bC != eb {
		goto ar
	}
aq:
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if bD <= 1073741823 {
		goto as
	}
	at = 0
	e = l
	W = 0
q:
	aV = 0
	d = aV
	o = aV
	f = aV
	p = at
f:
	if W != 0 {
		goto at
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ef = m.G31
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ee != ef {
		goto au
	}
	if bL <= p {
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(eg+p<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if bM < 1073741824 {
		bO = bM
		aY = aW
		goto D
	}
	aZ = aW
E:
	c = aZ
	X = p + 1
av:
	if o == 0 {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto r
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	au = 0
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[70])))
	bX = m.Env.PySequence_Contains(m, c, el)
	a = m.M
	if au <= bX {
		goto aw
	}
	dz = 61
ax:
	dA = 0
	B = dA
	C = au
	D = f
	E = c
	F = dz
	G = d
	H = e
	I = dA
h:
	dB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dB {
		J = B
		K = C
		aH = D
		aI = E
		aJ = F
		aK = G
		L = I
		goto s
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dC
	if dC != 0 {
		J = B
		K = C
		aH = D
		aI = E
		aJ = F
		aK = G
		L = I
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	J = B
	K = C
	aH = D
	aI = E
	aJ = F
	aK = G
	L = I
s:
	if J == 0 {
		goto t
	}
	dD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dD {
		goto t
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dE
	if dE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	if L == 0 {
		goto u
	}
	dF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dF {
		goto u
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dG
	if dG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	if K == 0 {
		goto v
	}
	dH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dH {
		goto v
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dI
	if dI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	dJ = aK
	dK = aI
	dL = aH
	dM = aJ
	goto al
F:
	if bn != 0 {
		B = bh
		C = bi
		D = bj
		E = bk
		F = bl
		G = bm
		H = bn
		I = bo
		goto h
	}
	J = bh
	K = bi
	aH = bj
	aI = bk
	aJ = bl
	aK = bm
	L = bo
	goto s
i:
	dx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dx {
		goto G
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dy
	if dy != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	bh = 0
	bi = aG
	bj = aC
	bk = aD
	bl = aE
	bm = aA
	bn = aF
	bo = aB
	goto F
j:
	aA = d
	V = r
	aB = 0
	aC = f
	aD = c
	aE = ay
	aF = e
	aG = az
	goto i
k:
	B = i
	C = ax
	D = f
	E = c
	F = 62
	G = d
	H = e
	I = 0
	goto h
H:
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		goto I
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dt
	if dt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	fa = Fn7273(m)
	a = m.M
	if fa != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr
	du = m.G1
	if w != 0 {
		goto az
	}
	dv = 20997
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = du + dv
	fb = m.G26
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, du+42843, b+32)
	a = m.M
ay:
	aj = 0
	dw = 62
	if w != 0 {
		aA = d
		V = w
		aB = aj
		aC = f
		aD = c
		aE = dw
		aF = e
		aG = aj
		goto i
	}
	B = aj
	C = aj
	D = f
	E = c
	F = dw
	G = d
	H = e
	I = aj
	goto h
d:
	bh = ae
	bi = 0
	bj = af
	bk = c
	bl = ag
	bm = ah
	bn = e
	bo = ai
	goto F
J:
	ae = dp
	af = k
	ag = dq
	ah = j
	ai = 0
	goto d
K:
	dp = do
	dq = 68
	goto J
L:
	dn = 0
	ae = dn
	af = k
	ag = 70
	ah = j
	ai = dn
	goto d
w:
	dm = 0
	aA = bb
	V = bc
	aB = dm
	aC = bd
	aD = be
	aE = bf
	aF = bg
	aG = dm
	goto i
M:
	if 1073741823 < aU {
		at = aq
		e = ar
		W = as
		goto q
	}
	bK = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		at = aq
		e = ar
		W = as
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	at = aq
	e = ar
	W = as
	goto q
ar:
	bG = 60
	bH = 0
	ap = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if ap != 0 {
		goto aB
	}
	aT = 0
	bb = aT
	bc = l
	bd = aT
	be = bH
	bf = bG
	bg = aT
	goto w
as:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	bF = 0
	aU = bE
	aq = bF
	ar = l
	as = bF
	goto M
aB:
	ec = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(ec)+112))
	if bI == 0 {
		bJ = 0
		bb = bJ
		bc = l
		bd = bJ
		be = bH
		bf = bG
		bg = ap
		goto w
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = ed
	aq = -1
	ar = ap
	as = bI
	goto M
g:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto N
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	if bT <= 1073741823 {
		goto aC
	}
	N = q
	O = d
	P = o
	Q = b
	R = f
	goto m
at:
	bP = m.T0[W].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bP != 0 {
		c = bP
		X = p
		goto av
	}
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto g
	}
	eh = m.G27
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = Fn7137(m, bQ, ei)
	a = m.M
	if ej != 0 {
		goto aD
	}
	a0 = 0
	B = a0
	C = a0
	D = f
	E = o
	F = 60
	G = d
	H = e
	I = a0
	goto h
D:
	*(*int32)(unsafe.Add(a, uint32(aY))) = bO + 1
	aZ = aY
	goto E
au:
	if bL <= p {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e+16+p<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bN {
		aZ = aX
		goto E
	}
	bO = bN
	aY = aX
	goto D
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aC:
	bU = bT + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = bU
	aL = q
	aM = d
	aN = o
	bp = bU
	aO = f
	goto am
aw:
	if bX != 1 {
		goto aE
	}
	em = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[69])))
	en = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bZ == 0 {
		goto aF
	}
	eo = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	r = eo
aG:
	if r != 0 {
		goto aH
	}
	dz = 62
	goto ax
a:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cF + 1
aI:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cG
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	j = m.Env.PyObject_VectorcallMethod(m, eN, b+104, int32(-2147483647), cG)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto O
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	cJ = 67
	cK = 0
	if j != 0 {
		goto aJ
	}
	ae = cK
	af = h
	ag = cJ
	ah = g
	ai = 0
	goto d
P:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = cD
	h = cE
	goto a
aE:
	eL = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[72])))
	cx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cx {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cx + 1
aK:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cy + 1
aL:
	if d == 0 {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		goto x
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cA
	if cA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if f != 0 {
		goto aM
	}
	g = S
	h = c
	goto a
aF:
	ep = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	r = ep
	goto aG
aH:
	eq = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[73])))
	er = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(er)+64))
	if b1 == 0 {
		goto aN
	}
	a1 = 62
	a2 = 0
	es = m.G1
	et = m.Env.Py_EnterRecursiveCall(m, es+10430)
	a = m.M
	if et != 0 {
		ay = a1
		az = a2
		goto j
	}
	b2 = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, r, b0, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b2 != 0 {
		i = b2
		goto Q
	}
	eu = m.Env.PyErr_Occurred(m)
	a = m.M
	if eu != 0 {
		ay = a1
		az = a2
		goto j
	}
	ev = m.G1
	ew = m.G19
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	m.Env.PyErr_SetString(m, ex, ev+41256)
	a = m.M
	ay = a1
	az = a2
	goto j
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b5 {
		goto R
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b6
	if b6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ey = m.G32
	if b7 == ey {
		goto aO
	}
	ez = m.G31
	if b7 != ez {
		goto aP
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b8 != 2 {
		Y = b8
		goto S
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	av = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ca {
		cb = b9
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ca + 1
	eA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cb = eA
aQ:
	a3 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cc <= 1073741823 {
		ci = av
		a6 = a3
		cj = cc
		goto T
	}
	Z = av
	aa = a3
U:
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ck {
		x = Z
		y = aa
		goto l
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cl
	if cl == 0 {
		cq = i
		cr = Z
		cs = aa
		goto V
	}
	x = Z
	y = aa
l:
	if d == 0 {
		goto y
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		goto y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if cu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if f == 0 {
		g = x
		h = y
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cv {
		g = x
		h = y
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw == 0 {
		cD = x
		cE = y
		goto P
	}
	g = x
	h = y
	goto a
aN:
	b3 = 0
	b4 = m.Env.PyObject_Call(m, r, b0, b3)
	a = m.M
	if b4 != 0 {
		i = b4
		goto Q
	}
	ay = 62
	az = b3
	goto j
V:
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	x = cr
	y = cs
	goto l
aP:
	n = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if n == 0 {
		ax = au
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cm {
		goto W
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	if cn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	eI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(eI)+112))
	w = m.T0[a7].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if w != 0 {
		goto aR
	}
	dr = 0
	goto H
T:
	*(*int32)(unsafe.Add(a, uint32(a6))) = cj + 1
	Z = ci
	aa = a6
	goto U
aS:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cg {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cg + 1
aT:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741824 <= ch {
		Z = aw
		aa = a5
		goto U
	}
	ci = aw
	a6 = a5
	cj = ch
	goto T
S:
	if Y < 3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eB = m.G1
	eC = m.G26
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, eB+99663, b)
	a = m.M
	ax = au
	goto k
aO:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cd == 2 {
		goto aS
	}
	Y = cd
	goto S
aU:
	a4 = 0
	if Y < a4 {
		ax = a4
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	ce = m.G1
	if Y != 0 {
		goto aV
	}
	cf = 20997
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ce + cf
	eF = m.G26
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, ce+42843, b+16)
	a = m.M
	ax = a4
	goto k
aV:
	cf = 100125
	goto aW
aR:
	ab = m.T0[a7].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ab == 0 {
		dr = 1
		goto H
	}
	eJ = m.T0[a7].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	eK = Fn7272(m, eJ)
	a = m.M
	if !(0 <= eK) {
		aA = d
		V = w
		aB = ab
		aC = f
		aD = c
		aE = 62
		aF = e
		aG = n
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		x = w
		y = ab
		goto l
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		x = w
		y = ab
		goto l
	}
	cq = n
	cr = w
	cs = ab
	goto V
aM:
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(cB <= 1073741823) {
		g = S
		h = c
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	if cC != 0 {
		g = S
		h = c
		goto a
	}
	cD = S
	cE = c
	goto P
aJ:
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cL {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cL + 1
aX:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	k = m.Env.PyObject_VectorcallMethod(m, eP, b+104, int32(-2147483647), cM)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cN {
		goto X
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cO
	if cO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	if k == 0 {
		ae = cK
		af = h
		ag = cJ
		ah = g
		ai = j
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cP {
		goto Y
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cQ
	if cQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto Z
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	eQ = m.G9
	if j == eQ {
		goto aa
	}
	eR = m.G10
	if j == eR {
		goto aa
	}
	eS = m.G5
	if j != eS {
		goto aY
	}
aa:
	eT = m.G9
	cV = base.B2i32(j == eT)
aZ:
	if cV != 0 {
		goto a0
	}
	eU = m.G9
	if k == eU {
		goto ab
	}
	eV = m.G10
	if k == eV {
		goto ab
	}
	eW = m.G5
	if k != eW {
		goto a1
	}
ab:
	eX = m.G9
	cY = base.B2i32(k == eX)
a2:
	if cY == 0 {
		d = j
		o = c
		f = k
		p = X
		goto f
	}
a0:
	cZ = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[74])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[75])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eY, a8, eZ)
	a = m.M
	if ac == 0 {
		goto a3
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c0 {
		s = ac
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c0 + 1
	s = ac
ac:
	e3 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[76])))
	e4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if c4 == 0 {
		goto a4
	}
	e5 = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, s, c3)
	a = m.M
	t = e5
a5:
	if t != 0 {
		goto a6
	}
	bb = j
	bc = s
	bd = k
	be = c
	bf = 70
	bg = e
	goto w
aY:
	cT = 0
	cU = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if cU < cT {
		do = cT
		goto K
	}
	cV = cU
	goto aZ
a1:
	cW = 0
	cX = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cX < cW {
		do = cW
		goto K
	}
	cY = cX
	goto a2
a3:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto a7
	}
	e0 = m.G18
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, c1, e1)
	a = m.M
	if e2 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	c2 = Fn7102(m, a8)
	a = m.M
	if c2 == 0 {
		goto L
	}
	s = c2
	goto ac
a4:
	e6 = m.Env.PyObject_GetAttr(m, s, c3)
	a = m.M
	t = e6
	goto a5
a6:
	c5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c5 {
		goto ad
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c6
	if c6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	e7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e8 = m.G23
	if e7 == e8 {
		goto a8
	}
	db = -2147483647
	T = 0
	ad = t
	dc = b + 108
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	dd = 0
	U = Fn7097(m, ad, dc, db, dd)
	a = m.M
	if T == dd {
		goto z
	}
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		goto z
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = df
	if df != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
z:
	dg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dg {
		goto ae
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dh
	if dh != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ae:
	di = 70
	if U != 0 {
		goto ba
	}
	dp = 0
	dq = di
	goto J
a8:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c7 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = c7 + 1
bb:
	c8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c8 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c8 + 1
bc:
	c9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c9 {
		goto af
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = da
	if da != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	db = 2
	T = ba
	ad = a9
	dc = b + 104
	goto a9
ba:
	dj = 0
	e9 = m.Env.PyDict_SetItem(m, q, j, U)
	a = m.M
	if !(dj <= e9) {
		ae = U
		af = k
		ag = di
		ah = j
		ai = dj
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dk {
		d = j
		o = c
		f = k
		p = X
		goto f
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dl
	if dl != 0 {
		d = j
		o = c
		f = k
		p = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = j
	o = c
	f = k
	p = X
	goto f
az:
	dv = 100125
	goto aA
}
func Fn9257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, bZ, b, e, q, r, aa, s, ab, t, ac, u, ad, v, ae, w int32
	var af, x, ag, y, ah, z, ai, A, aj, B, ak, C, b0, b1, b2, b3 int32
	var D, al, b4, b5, E, am, b6, b7, F, an, b8, b9, ao, ca, cb, cc int32
	var cd, ap, ce, cf, cg, ch, aq, ci, cj, ck, cl, ar, cm, cn, co, cp int32
	var as, cq, cr, cs, ct, at, cu, cv, cw, cx, G, au, cy, cz, av, cA int32
	var cB, aw, cC, i, ax, H, cD, j, cE, cF, cG, I, ay, J, az, K int32
	var aA, L, aB, N, aC, O, aD, P, aE, Q, aF, R, aG, k, aH, aI int32
	var S, aJ, cH, aK, cI, T, aL, cJ, cK, U, aM, cL, cM, V, aN, cN int32
	var cO, aO, cP, cQ, cR, cS, aP, cT, cU, cV, cW, aQ, cX, cY, cZ, c0 int32
	var aR, c1, c2, c3, c4, aS, c5, c6, c7, c8, aT, c9, da, db, dc, W int32
	var aU, dd, de, aV, df, dg, aW, dh, l, aX, h, di, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, c, dj, ba, dk, f, dl, bb, bc int32
	var bd, dm, dn, do, X, n, be, bf, bg, bh, dp, bi, bj, dq, bk, dr int32
	var bl, ds, dt, bm, du, bn, dv, bo, dw, dx, bp, dy, bq, dz, br, dA int32
	var dB, bs, dC, bt, dD, bu, dE, dF, bv, dG, bw, dH, bx, dI, dJ, by int32
	var dK, bz, dL, bA, dM, dN, bB, dO, bC, dP, bD, dQ, dR, bE, dS, bF int32
	var dT, bG, dU, dV, bH, dW, bI, dX, bJ, dY, dZ, bK, d0, bL, d1, bM int32
	var d2, d3, bN, d4, bO, d5, bP, d6, d7, bQ, bR, bS, bT, d, bU, Y int32
	var Z, o, bV, bW, bX, bY int32
	var g, d8, d9, ea, eb, ec, ed, ee int64
	_, _, _ = cG, dl, do
	p = 0
	bZ = m.G0
	b = bZ - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = p
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	e = m.G1
	d8 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ee
	if l3 == p {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	case 11:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 76841
	dl = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto F
	}
	bb = f + 4790
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	if l2 < 1 {
		goto H
	}
	bc = 11
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	if l2 < 1 {
		goto J
	}
	bd = f + 20997
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	dm = m.G15
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, f+99579, b)
	a = m.M
c:
	X = 0
L:
	n = *(*int32)(unsafe.Add(a, uint32(b+128+X)))
	if n == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	bg = X + 4
	if bg != 52 {
		X = bg
		goto L
	}
	bh = m.G1
	Fn9184(m, bh+72968, 112, bh+1877)
	a = m.M
	bY = 0
M:
	m.G0 = b + 192
	return bY
r:
	bj = 0
	if bj <= bi {
		goto N
	}
	d = 126
a:
	bU = m.G1
	Fn9184(m, bU+72968, d, bU+1877)
	a = m.M
	Y = bj
s:
	Z = 0
O:
	o = *(*int32)(unsafe.Add(a, uint32(b+128+Z)))
	if o == 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	bX = Z + 4
	if bX != 52 {
		Z = bX
		goto O
	}
	bY = Y
	goto M
P:
	dp = m.Env.PyObject_SetAttr(m, c, aY, a9)
	a = m.M
	bi = dp
	goto r
b:
	di = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[88])))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dj)+76))
	if ba == 0 {
		goto P
	}
	dk = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, c, aY, a9)
	a = m.M
	bi = dk
	goto r
f:
	switch l2 + -1 {
	case 0:
		aI = p
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8:
		goto B
	case 9:
		goto C
	case 10:
		goto Q
	default:
		goto E
	}
g:
	C = 0
	b0 = m.G1
	b1 = Fn9258(m, l3, l1+l2<<2, b+64, C, b+128, l2, q, b0+76841, C)
	a = m.M
	if b1 < C {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b2 != 0 {
		goto R
	}
	b3 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[84])))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
R:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b4 != 0 {
		goto T
	}
	b5 = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[85])))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < am {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = am + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
T:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b6 != 0 {
		goto V
	}
	b7 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[85])))
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = an + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = F
V:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b8 != 0 {
		goto X
	}
	b9 = m.G9
	ao = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ao {
		goto Y
	}
	ca = m.G9
	*(*int32)(unsafe.Add(a, uint32(ca))) = ao + 1
Y:
	cb = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cb
X:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cc != 0 {
		goto Z
	}
	cd = m.G9
	ap = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ap {
		goto aa
	}
	ce = m.G9
	*(*int32)(unsafe.Add(a, uint32(ce))) = ap + 1
aa:
	cf = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cf
Z:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cg != 0 {
		goto ab
	}
	ch = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aq {
		goto ac
	}
	ci = m.G10
	*(*int32)(unsafe.Add(a, uint32(ci))) = aq + 1
ac:
	cj = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
ab:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ck != 0 {
		goto ad
	}
	cl = m.G9
	ar = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ar {
		goto ae
	}
	cm = m.G9
	*(*int32)(unsafe.Add(a, uint32(cm))) = ar + 1
ae:
	cn = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cn
ad:
	co = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if co != 0 {
		goto af
	}
	cp = m.G9
	as = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < as {
		goto ag
	}
	cq = m.G9
	*(*int32)(unsafe.Add(a, uint32(cq))) = as + 1
ag:
	cr = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cr
af:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cs != 0 {
		goto ah
	}
	ct = m.G9
	at = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < at {
		goto ai
	}
	cu = m.G9
	*(*int32)(unsafe.Add(a, uint32(cu))) = at + 1
ai:
	cv = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cv
ah:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cw != 0 {
		goto aj
	}
	cx = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[86])))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = G
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cy != 0 {
		goto al
	}
	cz = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < av {
		goto am
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = av + 1
am:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cB
al:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aw != 0 {
		H = aw
		goto an
	}
	cC = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[87])))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ax + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = i
	H = i
an:
	if l2 != 0 {
		h = H
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cD != 0 {
		h = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 100125
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, j+99579, b+32)
	a = m.M
	goto c
h:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ak {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ak + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto g
i:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aj {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aj + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	goto h
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ai {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ai + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	goto i
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ah {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ah + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = y
	goto j
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = x
	goto k
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ae {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ae + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	goto m
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ad + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	goto n
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ac + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = t
	goto o
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ab + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s
	goto p
D:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aa + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r
	goto q
t:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aJ {
		aK = aI
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aJ + 1
	cH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aK = cH
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	if aK != 0 {
		goto aB
	}
	cI = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[84])))
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aL {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aL + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
aB:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cJ != 0 {
		goto aD
	}
	cK = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[85])))
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aM {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
aD:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cL != 0 {
		goto aF
	}
	cM = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[85])))
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aN {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aN + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
aF:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cN != 0 {
		goto aH
	}
	cO = m.G9
	aO = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < aO {
		goto aI
	}
	cP = m.G9
	*(*int32)(unsafe.Add(a, uint32(cP))) = aO + 1
aI:
	cQ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cQ
aH:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cR != 0 {
		goto aJ
	}
	cS = m.G9
	aP = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aP {
		goto aK
	}
	cT = m.G9
	*(*int32)(unsafe.Add(a, uint32(cT))) = aP + 1
aK:
	cU = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cU
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cV != 0 {
		goto aL
	}
	cW = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < aQ {
		goto aM
	}
	cX = m.G10
	*(*int32)(unsafe.Add(a, uint32(cX))) = aQ + 1
aM:
	cY = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cY
aL:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cZ != 0 {
		goto aN
	}
	c0 = m.G9
	aR = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aR {
		goto aO
	}
	c1 = m.G9
	*(*int32)(unsafe.Add(a, uint32(c1))) = aR + 1
aO:
	c2 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c2
aN:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if c3 != 0 {
		goto aP
	}
	c4 = m.G9
	aS = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aS {
		goto aQ
	}
	c5 = m.G9
	*(*int32)(unsafe.Add(a, uint32(c5))) = aS + 1
aQ:
	c6 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c6
aP:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if c7 != 0 {
		goto aR
	}
	c8 = m.G9
	aT = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aT {
		goto aS
	}
	c9 = m.G9
	*(*int32)(unsafe.Add(a, uint32(c9))) = aT + 1
aS:
	da = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = da
aR:
	db = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if db != 0 {
		goto aT
	}
	dc = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[86])))
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aU {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aU + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = W
aT:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dd != 0 {
		goto aV
	}
	de = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aV {
		goto aW
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = aV + 1
aW:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dg
aV:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aW != 0 {
		h = aW
		goto b
	}
	dh = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[87])))
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aX + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l
	h = l
	goto b
u:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aH + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	aI = k
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aG {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aG + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	goto u
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aF {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
	goto v
x:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aE {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aE + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	goto w
y:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aD {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aD + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	goto x
z:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aC {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aC + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = N
	goto y
A:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aB {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aB + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = L
	goto z
B:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aA {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aA + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = K
	goto A
C:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < az {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = az + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = J
	goto B
Q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ay + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	goto C
F:
	bb = f + 5543
	goto G
H:
	bc = 1
	goto I
J:
	bd = f + 100125
	goto K
N:
	dq = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[89])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dr)+76))
	if bl == 0 {
		goto a8
	}
	ds = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, c, bk, a8)
	a = m.M
	bm = ds
a9:
	if 0 <= bm {
		goto ba
	}
	d = 127
	goto a
a8:
	dt = m.Env.PyObject_SetAttr(m, c, bk, a8)
	a = m.M
	bm = dt
	goto a9
ba:
	du = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[90])))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dv)+76))
	if bo == 0 {
		goto bb
	}
	dw = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, c, bn, a7)
	a = m.M
	bp = dw
bc:
	if 0 <= bp {
		goto bd
	}
	d = 128
	goto a
bb:
	dx = m.Env.PyObject_SetAttr(m, c, bn, a7)
	a = m.M
	bp = dx
	goto bc
bd:
	dy = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[91])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dz)+76))
	if br == 0 {
		goto be
	}
	dA = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, c, bq, a6)
	a = m.M
	bs = dA
bf:
	if 0 <= bs {
		goto bg
	}
	d = 129
	goto a
be:
	dB = m.Env.PyObject_SetAttr(m, c, bq, a6)
	a = m.M
	bs = dB
	goto bf
bg:
	dC = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[92])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dD)+76))
	if bu == 0 {
		goto bh
	}
	dE = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, c, bt, a5)
	a = m.M
	bv = dE
bi:
	if 0 <= bv {
		goto bj
	}
	d = 130
	goto a
bh:
	dF = m.Env.PyObject_SetAttr(m, c, bt, a5)
	a = m.M
	bv = dF
	goto bi
bj:
	dG = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[93])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dH)+76))
	if bx == 0 {
		goto bk
	}
	dI = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, c, bw, a4)
	a = m.M
	by = dI
bl:
	if 0 <= by {
		goto bm
	}
	d = 131
	goto a
bk:
	dJ = m.Env.PyObject_SetAttr(m, c, bw, a4)
	a = m.M
	by = dJ
	goto bl
bm:
	dK = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[94])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dL)+76))
	if bA == 0 {
		goto bn
	}
	dM = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, c, bz, a3)
	a = m.M
	bB = dM
bo:
	if 0 <= bB {
		goto bp
	}
	d = 132
	goto a
bn:
	dN = m.Env.PyObject_SetAttr(m, c, bz, a3)
	a = m.M
	bB = dN
	goto bo
bp:
	dO = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[95])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dP)+76))
	if bD == 0 {
		goto bq
	}
	dQ = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, c, bC, a2)
	a = m.M
	bE = dQ
br:
	if 0 <= bE {
		goto bs
	}
	d = 133
	goto a
bq:
	dR = m.Env.PyObject_SetAttr(m, c, bC, a2)
	a = m.M
	bE = dR
	goto br
bs:
	dS = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[96])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dT)+76))
	if bG == 0 {
		goto bt
	}
	dU = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, c, bF, a1)
	a = m.M
	bH = dU
bu:
	if 0 <= bH {
		goto bv
	}
	d = 134
	goto a
bt:
	dV = m.Env.PyObject_SetAttr(m, c, bF, a1)
	a = m.M
	bH = dV
	goto bu
bv:
	dW = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[97])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dX)+76))
	if bJ == 0 {
		goto bw
	}
	dY = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, c, bI, a0)
	a = m.M
	bK = dY
bx:
	if 0 <= bK {
		goto by
	}
	d = 135
	goto a
bw:
	dZ = m.Env.PyObject_SetAttr(m, c, bI, a0)
	a = m.M
	bK = dZ
	goto bx
by:
	d0 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[98])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(d1)+76))
	if bM == 0 {
		goto bz
	}
	d2 = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, c, bL, aZ)
	a = m.M
	bN = d2
bA:
	if 0 <= bN {
		goto bB
	}
	d = 136
	goto a
bz:
	d3 = m.Env.PyObject_SetAttr(m, c, bL, aZ)
	a = m.M
	bN = d3
	goto bA
bB:
	d4 = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[99])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if bP == 0 {
		goto bC
	}
	d6 = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, c, bO, h)
	a = m.M
	bQ = d6
bD:
	if 0 <= bQ {
		goto bE
	}
	d = 137
	goto a
bC:
	d7 = m.Env.PyObject_SetAttr(m, c, bO, h)
	a = m.M
	bQ = d7
	goto bD
bE:
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		Y = bR
		goto s
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	Y = bT
	goto s
}
func Fn9266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cX, c, aP, cY, Z, aQ, am, aR, an, aS, ao, cZ, c0, ap, aT, aq int32
	var aU, aa, c1, c2, c3, ar, c4, c5, aV, as, at, aW, c6, aX, aY, au int32
	var t, u, c7, c8, c9, da, aZ, db, i, av, aw, a0, dc, dd, K, de int32
	var a1, df, a2, dg, dh, l, di, a3, dj, a4, dk, dl, d, a5, a6, ax int32
	var a7, b, a8, j, dm, dn, ay, L, az, a9, aA, ba, bb, bc, bd, N int32
	var be, bf, aB, aC, aD, do, dp, aE, bg, bh, dq, bi, dr, ds, O, bj int32
	var ab, P, bk, bl, bm, dt, du, v, aF, bn, bo, bp, dv, dw, dx, dy int32
	var dz, dA, dB, dC, bq, br, bs, bt, bu, dD, w, n, bv, bw, bx, by int32
	var dE, dF, dG, dH, e, ac, ad, bz, bA, bB, bC, bD, dI, bE, dJ, dK int32
	var dL, dM, Q, aG, bF, bG, dN, bH, dO, dP, dQ, dR, dS, bI, dT, bJ int32
	var dU, R, dV, bK, ae, bL, bM, bN, bO, bP, bQ, bR, dW, dX, dY, dZ int32
	var q, d0, d1, S, T, bS, bT, aH, aI, bU, bV, af, r, o, ag, k int32
	var bW, bX, bY, bZ, b0, b1, d2, d3, d4, d5, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, d6, d7, x, aJ, ca, cb, cc, d8, d9, ea, eb, ec, ed, ee int32
	var ef, cd, eg, eh, y, aK, ce, cf, cg, ei, ej, ek, el, em, en, eo int32
	var ep, ch, ci, eq, cj, ck, er, z, U, cl, cm, A, s, es, et, eu int32
	var cn, co, cp, ev, ew, B, aL, cq, cr, cs, ex, ey, ez, eA, eB, eC int32
	var eD, eE, ct, cu, eF, C, V, cv, cw, cx, D, cy, E, F, G, cz int32
	var cA, aM, aN, aO, f, g, h, cB, H, p, I, J, cC, cD, cE, cF int32
	var ah, cG, cH, ai, cI, cJ, W, aj, eG, eH, eI, ak, cK, cL, al, cM int32
	var cN, cO, X, Y int32
	var eJ, eK, eL, cP, cQ, eM, eN, cR, cS, eO, eP, cT, cU, eQ, eR, cV int64
	var cW int64
	var eS, eT, eU, eV float64
	_, _ = c3, eI
	cX = m.G0
	c = cX - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	aP = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cY
	eJ = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eJ
	if l3 == 0 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto h
	}
	if Z == 0 {
		goto y
	}
	aQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto z
	case 2:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 17087
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa + 20997
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, aa+99579, c)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if al == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	cO = m.G1
	Fn9184(m, cO+17066, 179, cO+1877)
	a = m.M
	X = c
	Y = 0
j:
	m.G0 = X + 80
	return Y
h:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ak == 0 {
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cK {
		goto i
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cL
	if cL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj + 17087
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aj + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj + 20997
	eG = m.G15
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aj+99579, c+32)
	a = m.M
	goto h
ab:
	W = t + 2
	goto b
ac:
	W = t + 3
	goto b
k:
	db = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+76))
	av = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[102])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a0 {
		K = aw
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a0 + 1
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[102])))
	K = dd
ad:
	de = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[103])))
	df = *(*int32)(unsafe.Add(a, uint32(av)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if a2 == 0 {
		goto ae
	}
	dg = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, av, a1)
	a = m.M
	l = dg
af:
	if l != 0 {
		goto ag
	}
	f = K
	g = 189
	h = 0
a:
	cB = m.G1
	Fn9184(m, cB+17066, g, cB+1877)
	a = m.M
	H = f
	p = c
	I = 0
	J = h
A:
	if H == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	if J == 0 {
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cE {
		goto p
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cF
	if cF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if ah == 0 {
		goto q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cG {
		goto q
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cH
	if cH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(p)+76))
	if ai == 0 {
		X = p
		Y = I
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		X = p
		Y = I
		goto j
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cJ
	if cJ != 0 {
		X = p
		Y = I
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	X = p
	Y = I
	goto j
B:
	aV = (2 - l2) & 3
	if aV == 0 {
		au = l2
		goto ah
	}
	as = l2
	at = c + 72 + l2<<2
	aW = aV
ai:
	c6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if c6 == 0 {
		W = as
		goto b
	}
	aX = as + 1
	aY = aW + -1
	if aY != 0 {
		as = aX
		at = at + 4
		aW = aY
		goto ai
	}
	au = aX
ah:
	if uint32(l2+1) < 3 {
		goto k
	}
	t = au
	u = c + 72 + au<<2
aj:
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if c7 == 0 {
		W = t
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if c8 != 0 {
		goto ak
	}
	W = t + 1
	goto b
Y:
	ar = 0
	c4 = m.G1
	c5 = Fn9258(m, l3, aQ, c+56, ar, c+72, l2, Z, c4+17087, ar)
	a = m.M
	if c5 < ar {
		goto h
	}
	goto B
y:
	if l2 != 2 {
		goto aa
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aT + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aU + 1
am:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aq
	goto k
z:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aS + 1
an:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = an
	ao = 0
	cZ = m.G1
	c0 = Fn9258(m, l3, aQ, c+56, ao, c+72, l2, Z, cZ+17087, ao)
	a = m.M
	if c0 < ao {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto B
Z:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aR {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aR + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = am
	goto z
ak:
	c9 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if c9 == 0 {
		goto ab
	}
	da = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if da == 0 {
		goto ac
	}
	aZ = t + 4
	if aZ != 2 {
		t = aZ
		u = u + 16
		goto aj
	}
	goto k
ae:
	dh = m.Env.PyObject_GetAttr(m, av, a1)
	a = m.M
	l = dh
	goto af
ag:
	di = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[104])))
	dj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if a4 == 0 {
		goto ap
	}
	dk = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, l, a3)
	a = m.M
	d = dk
aq:
	if d != 0 {
		goto ar
	}
	E = K
	F = l
	G = 189
r:
	cz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cz {
		f = E
		g = G
		h = d
		goto a
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cA
	if cA != 0 {
		f = E
		g = G
		h = d
		goto a
	}
	aM = E
	aN = F
	aO = G
C:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	f = aM
	g = aO
	h = d
	goto a
ap:
	dl = m.Env.PyObject_GetAttr(m, l, a3)
	a = m.M
	d = dl
	goto aq
ar:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	ax = 190
	a7 = m.Env.PyObject_Size(m, i)
	a = m.M
	if a7 == -1 {
		f = K
		g = ax
		h = d
		goto a
	}
	b = K
	a8 = a7
as:
	j = m.Env.PyLong_FromSsize_t(m, a8+-1)
	a = m.M
	if j == 0 {
		f = b
		g = ax
		h = d
		goto a
	}
	dm = m.G5
	if b == dm {
		goto E
	}
	dn = m.G5
	if j == dn {
		goto E
	}
	ay = 0
	if b == j {
		P = ay
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if L != az {
		goto at
	}
	N = int32(uint32(L) >> 3)
au:
	if N == 0 {
		P = ay
		goto l
	}
	if N == 1 {
		goto av
	}
	be = N << 2
	bf = 8
	aB = b + be + bf
	aC = N
	aD = j + be + bf
aw:
	do = *(*int32)(unsafe.Add(a, uint32(aB)))
	dp = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = do - dp
	if uint32(aC) < 2 {
		O = aE
		goto F
	}
	bg = -4
	if aE == 0 {
		aB = aB + bg
		aC = aC + -1
		aD = aD + bg
		goto aw
	}
	O = aE
F:
	if O == 0 {
		P = ay
		goto l
	}
	if L&2 != 0 {
		goto ax
	}
	bj = O
ay:
	ab = bj
s:
	P = int32(uint32(ab) >> 31)
l:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	if P == 0 {
		goto az
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = m.G12
	du = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[105])))
	if bm != dt {
		goto aA
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aF&1 == 0 {
		goto aB
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		n = v
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bn + 1
	n = v
H:
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+52))
	bx = *(*int32)(unsafe.Add(a, uint32(bv)+56))
	if bx == 0 {
		goto I
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if by == 0 {
		goto I
	}
	dE = m.T0[by].(func(*base.Module, int32, int32) int32)(m, i, n)
	a = m.M
	e = dE
J:
	if e != 0 {
		goto aC
	}
	ac = n
	ad = 191
aD:
	bz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bz {
		f = b
		g = ad
		h = d
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bA
	if bA == 0 {
		aM = b
		aN = ac
		aO = ad
		goto C
	}
	f = b
	g = ad
	h = d
	goto a
aE:
	f = D
	g = ax
	h = d
	goto a
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bD = 1
	dI = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[106])))
	if e == bE {
		ae = bD
		goto t
	}
	dJ = m.G5
	if e == dJ {
		goto L
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dL = m.G14
	if dK != dL {
		goto aF
	}
	dM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dM != 1 {
		goto L
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = Q & 32
	bF = int32(uint32(Q)>>2) & 7
	if bF == 1 {
		goto aG
	}
	if bF != 2 {
		goto aH
	}
	if aG == 0 {
		goto aI
	}
	if Q&64 != 0 {
		goto aJ
	}
	bG = 28
aK:
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(e+bG))))
	R = dN
m:
	if R == 32 {
		ae = bD
		goto t
	}
L:
	ae = 0
t:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto M
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if ae == 0 {
		goto N
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bN + 1
aL:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+52))
	bQ = *(*int32)(unsafe.Add(a, uint32(bO)+56))
	if bQ == 0 {
		goto O
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if bR == 0 {
		goto O
	}
	dW = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, i, b)
	a = m.M
	q = dW
P:
	if q == 0 {
		goto aM
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d1 = m.G23
	if d0 == d1 {
		goto aN
	}
	af = -2147483647
	r = d
	o = 0
	ag = c + 60
u:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	k = Fn9180(m, r, ag, af)
	a = m.M
	if o == 0 {
		goto v
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto v
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	if k != 0 {
		goto aO
	}
	f = b
	g = 191
	h = d
	goto a
av:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(j)+12))
	O = dr - ds
	goto F
E:
	bh = 0
	dq = m.Env.PyObject_RichCompare(m, b, j, bh)
	a = m.M
	bi = Fn9267(m, dq)
	a = m.M
	if bh <= bi {
		P = bi
		goto l
	}
	ac = j
	ad = 190
	goto aD
at:
	a9 = 3
	aA = L & a9
	ba = az & a9
	if !(uint32(aA) <= uint32(ba)) {
		ab = -1
		goto s
	}
	if !(uint32(ba) <= uint32(aA)) {
		ab = 1
		goto s
	}
	bb = 3
	bc = int32(uint32(L) >> (uint(bb) % 32))
	bd = (bc - int32(uint32(az)>>(uint(bb)%32))) * (1 - aA)
	if bd != 0 {
		ab = bd
		goto s
	}
	N = bc
	goto au
ax:
	bj = 0 - O
	goto ay
c:
	if w != 0 {
		n = w
		goto H
	}
	f = b
	g = 191
	h = d
	goto a
aP:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bo != 0 {
		goto aQ
	}
	bu = bt
aR:
	dD = m.Env.PyLong_FromLong(m, bu+1)
	a = m.M
	w = dD
	goto c
az:
	bq = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
		H = b
		p = c
		I = bq
		J = d
		goto A
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = br + 1
	H = b
	p = c
	I = bs
	J = d
	goto A
aA:
	dA = m.G34
	if bm != dA {
		goto aS
	}
	eS = *(*float64)(unsafe.Add(a, uint32(b)+8))
	dB = m.Env.PyFloat_FromDouble(m, base.F64_add(eS, float64(1)))
	a = m.M
	w = dB
	goto c
aB:
	bo = aF & 2
	bp = int32(uint32(aF) >> 3)
	if bp == 1 {
		goto aP
	}
	if bp != 2 {
		goto aT
	}
	eK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	eL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	cP = eK<<30 | eL
	if bo != 0 {
		goto aU
	}
	cQ = cP
aV:
	dv = m.Env.PyLong_FromLongLong(m, cQ+1)
	a = m.M
	w = dv
	goto c
aT:
	dw = m.G12
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+48))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	w = dz
	goto c
aU:
	cQ = 0 - cP
	goto aV
aS:
	dC = m.Env.PyNumber_Add(m, b, v)
	a = m.M
	w = dC
	goto c
aQ:
	bu = 0 - bt
	goto aR
I:
	if bw == 0 {
		goto aW
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if dF != 0 {
		dG = Fn9268(m, i, n)
		a = m.M
		e = dG
		goto J
	}
aW:
	dH = Fn9269(m, i, n)
	a = m.M
	e = dH
	goto J
aF:
	dV = m.Env.PyObject_RichCompare(m, e, bE, int32(2))
	a = m.M
	bK = Fn9267(m, dV)
	a = m.M
	if 0 <= bK {
		ae = bK
		goto t
	}
	E = b
	F = e
	G = 191
	goto r
aH:
	if aG == 0 {
		goto aX
	}
	if Q&64 != 0 {
		goto aY
	}
	bI = 28
aZ:
	bJ = e + bI
a0:
	dU = *(*int32)(unsafe.Add(a, uint32(bJ)))
	R = dU
	goto m
aI:
	dR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	R = dS
	goto m
aG:
	if aG == 0 {
		goto a1
	}
	if Q&64 != 0 {
		goto a2
	}
	bH = 28
a3:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(e+bH))))
	R = dO
	goto m
aJ:
	bG = 20
	goto aK
a1:
	dP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	R = dQ
	goto m
a2:
	bH = 20
	goto a3
aX:
	dT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bJ = dT
	goto a0
aY:
	bI = 20
	goto aZ
d:
	cy = m.Env.PyObject_Size(m, i)
	a = m.M
	if cy != -1 {
		b = D
		a8 = cy
		goto as
	}
	goto aE
S:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	D = cx
	goto d
w:
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[107])))
	eu = m.Env.PyObject_SetItem(m, i, s, et)
	a = m.M
	if 0 <= eu {
		goto a4
	}
	E = b
	F = s
	G = 192
	goto r
e:
	if A != 0 {
		s = A
		goto w
	}
	f = b
	g = 192
	h = d
	goto a
x:
	cl = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cl {
		D = U
		goto d
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cm
	if cm == 0 {
		cx = U
		goto S
	}
	D = U
	goto d
f:
	if z != 0 {
		U = z
		goto x
	}
	f = b
	g = 195
	h = d
	goto a
a5:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cf != 0 {
		goto a6
	}
	ck = cj
a7:
	er = m.Env.PyLong_FromLong(m, ck+1)
	a = m.M
	z = er
	goto f
a8:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cb != 0 {
		goto a9
	}
	ci = ch
ba:
	eq = m.Env.PyLong_FromLong(m, ci+1)
	a = m.M
	A = eq
	goto e
N:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eg = m.G12
	eh = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[105])))
	if cd != eg {
		goto bb
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK&1 == 0 {
		goto bc
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		U = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ce + 1
	U = y
	goto x
O:
	if bP == 0 {
		goto bd
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if dX != 0 {
		dY = Fn9268(m, i, b)
		a = m.M
		q = dY
		goto P
	}
bd:
	dZ = Fn9269(m, i, b)
	a = m.M
	q = dZ
	goto P
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	if b6 == 0 {
		goto N
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d6 = m.G12
	d7 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[105])))
	if b9 != d6 {
		goto be
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aJ&1 == 0 {
		goto bf
	}
	ca = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ca {
		s = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ca + 1
	s = x
	goto w
aM:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b3 <= 1073741823 {
		goto bg
	}
	f = b
	g = 191
	h = d
	goto a
aN:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bS {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bS + 1
bh:
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bT {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bT + 1
bi:
	aH = 2
	aI = c + 56
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		af = aH
		r = S
		o = T
		ag = aI
		goto u
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		af = aH
		r = S
		o = T
		ag = aI
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	af = aH
	r = S
	o = T
	ag = aI
	goto u
aO:
	d2 = m.G9
	if k == d2 {
		goto V
	}
	d3 = m.G10
	if k == d3 {
		goto V
	}
	d4 = m.G5
	if k != d4 {
		goto bj
	}
V:
	d5 = m.G9
	b6 = base.B2i32(k == d5)
	goto T
bj:
	b2 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= b2 {
		b6 = b2
		goto T
	}
	E = b
	F = k
	G = 191
	goto r
bg:
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	b5 = 191
	if b4 != 0 {
		f = b
		g = b5
		h = d
		goto a
	}
	aM = b
	aN = d
	aO = b5
	goto C
be:
	ed = m.G34
	if b9 != ed {
		goto bk
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ee = m.Env.PyFloat_FromDouble(m, base.F64_add(eT, float64(1)))
	a = m.M
	A = ee
	goto e
bf:
	cb = aJ & 2
	cc = int32(uint32(aJ) >> 3)
	if cc == 1 {
		goto a8
	}
	if cc != 2 {
		goto bl
	}
	eM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	cR = eM<<30 | eN
	if cb != 0 {
		goto bm
	}
	cS = cR
bn:
	d8 = m.Env.PyLong_FromLongLong(m, cS+1)
	a = m.M
	A = d8
	goto e
bl:
	d9 = m.G12
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+48))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, b, x)
	a = m.M
	A = ec
	goto e
bm:
	cS = 0 - cR
	goto bn
bk:
	ef = m.Env.PyNumber_Add(m, b, x)
	a = m.M
	A = ef
	goto e
bb:
	en = m.G34
	if cd != en {
		goto bo
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+8))
	eo = m.Env.PyFloat_FromDouble(m, base.F64_add(eU, float64(1)))
	a = m.M
	z = eo
	goto f
bc:
	cf = aK & 2
	cg = int32(uint32(aK) >> 3)
	if cg == 1 {
		goto a5
	}
	if cg != 2 {
		goto bp
	}
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	cT = eO<<30 | eP
	if cf != 0 {
		goto bq
	}
	cU = cT
br:
	ei = m.Env.PyLong_FromLongLong(m, cU+1)
	a = m.M
	z = ei
	goto f
bp:
	ej = m.G12
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+48))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.T0[el].(func(*base.Module, int32, int32) int32)(m, b, y)
	a = m.M
	z = em
	goto f
bq:
	cU = 0 - cT
	goto br
bo:
	ep = m.Env.PyNumber_InPlaceAdd(m, b, y)
	a = m.M
	z = ep
	goto f
a9:
	ci = 0 - ch
	goto ba
a6:
	ck = 0 - cj
	goto a7
a4:
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto W
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ev = m.G12
	ew = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[108])))
	if cp != ev {
		goto bs
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL&1 == 0 {
		goto bt
	}
	cq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cq {
		V = B
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cq + 1
	V = B
X:
	cv = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cv {
		D = V
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cw
	if cw != 0 {
		D = V
		goto d
	}
	cx = V
	goto S
g:
	if C != 0 {
		V = C
		goto X
	}
	f = b
	g = 193
	h = d
	goto a
bu:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cr != 0 {
		goto bv
	}
	cu = ct
bw:
	eF = m.Env.PyLong_FromLong(m, cu+2)
	a = m.M
	C = eF
	goto g
bs:
	eC = m.G34
	if cp != eC {
		goto bx
	}
	eV = *(*float64)(unsafe.Add(a, uint32(b)+8))
	eD = m.Env.PyFloat_FromDouble(m, base.F64_add(eV, float64(2)))
	a = m.M
	C = eD
	goto g
bt:
	cr = aL & 2
	cs = int32(uint32(aL) >> 3)
	if cs == 1 {
		goto bu
	}
	if cs != 2 {
		goto by
	}
	eQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	cV = eQ<<30 | eR
	if cr != 0 {
		goto bz
	}
	cW = cV
bA:
	ex = m.Env.PyLong_FromLongLong(m, cW+2)
	a = m.M
	C = ex
	goto g
by:
	ey = m.G12
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+48))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, b, B)
	a = m.M
	C = eB
	goto g
bz:
	cW = 0 - cV
	goto bA
bx:
	eE = m.Env.PyNumber_InPlaceAdd(m, b, B)
	a = m.M
	C = eE
	goto g
bv:
	cu = 0 - ct
	goto bw
}
func Fn9448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, de, b, df, aI, aJ, a0, aK, dg, dh, A, as, di, dj, dk, at int32
	var a1, d, dl, a2, dm, a3, dn, au, do, dp, dq, a4, a5, dr, p, a6 int32
	var Q, ds, aL, B, dt, a7, aM, a8, aN, a9, du, C, D, E, ba, dv int32
	var aO, dw, ab, bb, bc, dx, dy, dz, bd, q, be, bf, bg, bh, dA, dB int32
	var dC, dD, r, bi, bj, dE, bk, dF, bl, dG, dH, aP, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, dI, dJ, dK, av, bz, bA, bB int32
	var s, dL, bC, dM, bD, dN, dO, F, t, bE, bF, bG, dP, dQ, dR, dS int32
	var bH, bI, bJ, bK, bL, bM, bN, aQ, bO, bP, aR, bQ, bR, bS, bT, dT int32
	var G, dU, dV, dW, h, bU, bV, bW, dX, bX, dY, bY, dZ, d0, x, aS int32
	var d1, bZ, d2, b0, d3, d4, z, b1, b2, b3, d5, b4, aT, aw, d6, d7 int32
	var d8, b5, c, b6, b7, d9, b8, ea, b9, eb, ec, y, aU, u, ed, ca int32
	var ee, cb, ef, eg, H, cc, cd, eh, ax, ei, ej, ek, ce, e, cf, cg int32
	var el, ch, ay, em, en, eo, ci, f, ep, cj, eq, ck, er, es, g, ac int32
	var cl, et, cm, cn, co, az, eu, ev, cp, ew, ex, ey, ez, I, eA, eB int32
	var v, cq, cr, cs, ct, eC, eD, cu, cv, R, S, cw, cx, eE, eF, eG int32
	var w, cy, cz, cA, J, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, cB, T, U, V, W, cC, cD, cE, cF, cG, aA, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, ad, ae, af, ag, cU, j int32
	var k, l, i, n, o, cV, cW, aV, aW, aX, aY, cX, aB, aC, aD, aE int32
	var aF, aG, cY, cZ, ah, ai, aj, ak, al, am, an, ao, ap, aq, c0, c1 int32
	var K, L, N, O, c2, c3, c4, c5, c6, c7, X, Y, c8, Z, aa, c9 int32
	var da, P, aH, db, dc, dd, ar int32
	var eU int64
	_, _ = dk, dq
	aZ = 0
	de = m.G0
	b = de - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	df = m.G1
	eU = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eU
	if l3 == aZ {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto b
	}
	if aI == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 100125
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, au+99579, b)
	a = m.M
b:
	dd = m.G1
	Fn9343(m, dd+83522, 155, dd+2269)
	a = m.M
	ar = 0
d:
	m.G0 = b + 128
	return ar
w:
	if p != 0 {
		goto ad
	}
	a6 = m.G1
	Fn9343(m, a6+83522, 156, a6+2269)
	a = m.M
	P = 0
h:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		ar = P
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < db {
		ar = P
		goto d
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dc
	if dc != 0 {
		ar = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ar = P
	goto d
ae:
	dr = m.Env.PyObject_GetAttr(m, d, a2)
	a = m.M
	p = dr
	goto w
af:
	if A == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
i:
	dl = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[110])))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if a3 == 0 {
		goto ae
	}
	dn = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, d, a2)
	a = m.M
	p = dn
	goto w
u:
	if l2 != 1 {
		goto ac
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	d = at
	goto i
v:
	aK = 0
	dg = m.G1
	dh = Fn9435(m, l3, l1+l2<<2, b+64, aK, b+60, l2, aI, dg+84038, aK)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dh < aK {
		goto af
	}
	if l2 != 0 {
		d = A
		goto i
	}
	if A != 0 {
		d = A
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 100125
	di = m.G15
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, as+99579, b+32)
	a = m.M
	goto b
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a0 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	goto v
ad:
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aL = ds
ai:
	B = *(*int32)(unsafe.Add(a, uint32(aL)))
	if B == 0 {
		goto aj
	}
	dt = m.G5
	if B != dt {
		goto ak
	}
aj:
	a7 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if a7 != 0 {
		aL = a7
		goto ai
	}
	aM = 0
	C = aM
	D = aM
	E = aM
al:
	ba = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[111])))
	aO = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[112])))
	dw = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, dv, aO, dw)
	a = m.M
	if ab == 0 {
		goto am
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bb {
		q = ab
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb + 1
	q = ab
x:
	be = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+52))
	bg = *(*int32)(unsafe.Add(a, uint32(be)+56))
	if bg == 0 {
		goto y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if bh == 0 {
		goto y
	}
	dA = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, q, p)
	a = m.M
	r = dA
z:
	if r != 0 {
		goto an
	}
	bx = q
	by = 0
ao:
	Fn9327(m, bx)
	a = m.M
	Fn9327(m, by)
	a = m.M
	dI = m.G38
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = Fn9342(m, Q, dJ)
	a = m.M
	if dK == 0 {
		goto ap
	}
	av = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+88)) = bz
	if av == bz {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bA {
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bB
	if bB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
j:
	Fn9345(m, Q, D, C, E)
	a = m.M
	s = p
aq:
	dL = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[113])))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bD == 0 {
		goto ar
	}
	dN = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, d, bC)
	a = m.M
	F = dN
as:
	if F != 0 {
		goto at
	}
	X = s
	Y = 162
c:
	c8 = m.G1
	Fn9343(m, c8+83522, Y, c8+2269)
	a = m.M
	Z = 0
	aa = X
k:
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c9 {
		P = Z
		goto h
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = da
	if da != 0 {
		P = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	P = Z
	goto h
ak:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a8 + 1
au:
	aN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = a9 + 1
av:
	du = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	D = aN
	E = du
	goto al
e:
	if L == 0 {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c2 {
		goto l
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c3
	if c3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	if K == 0 {
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c4 {
		goto m
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c5
	if c5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	if O == 0 {
		X = s
		Y = N
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c6 {
		X = s
		Y = N
		goto c
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c7
	if c7 != 0 {
		X = s
		Y = N
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	X = s
	Y = N
	goto c
n:
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c0 {
		K = am
		L = ao
		N = ap
		O = aq
		goto e
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if c1 != 0 {
		K = am
		L = ao
		N = ap
		O = aq
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	K = am
	L = ao
	N = ap
	O = aq
	goto e
f:
	if ai == 0 {
		K = ah
		L = aj
		N = ak
		O = al
		goto e
	}
	am = ah
	an = ai
	ao = aj
	ap = ak
	aq = al
	goto n
A:
	cY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cY {
		ah = aB
		ai = aD
		aj = aE
		ak = aF
		al = aG
		goto f
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cZ
	if cZ != 0 {
		ah = aB
		ai = aD
		aj = aE
		ak = aF
		al = aG
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	ah = aB
	ai = aD
	aj = aE
	ak = aF
	al = aG
	goto f
o:
	cX = 0
	aB = cX
	aC = aV
	aD = aW
	aE = aX
	aF = aY
	aG = cX
	goto A
B:
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto C
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	if bK == 0 {
		goto aw
	}
	bN = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[113])))
	bO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741824 <= bO {
		G = aQ
		goto D
	}
	bR = bO
	bS = aQ
	bT = bN + 918208
ax:
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR + 1
	dT = *(*int32)(unsafe.Add(a, uint32(bT)))
	G = dT
D:
	dU = m.G5
	if G != dU {
		h = G
		goto ay
	}
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[114])))
	h = dW
ay:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bU + 1
az:
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		goto E
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	dX = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[115])))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bY == 0 {
		goto aA
	}
	dZ = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, d, bX)
	a = m.M
	x = dZ
aB:
	if x != 0 {
		goto aC
	}
	aS = 0
	am = aS
	an = h
	ao = aS
	ap = 163
	aq = aS
	goto n
ap:
	Fn9345(m, Q, D, C, E)
	a = m.M
	X = p
	Y = 158
	goto c
F:
	bx = 0
	by = bw
	goto ao
G:
	bw = 0
	goto F
am:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aD
	}
	dx = m.G18
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bc, dy)
	a = m.M
	if dz == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bd = Fn9362(m, aO)
	a = m.M
	if bd == 0 {
		goto G
	}
	q = bd
	goto x
y:
	if bf == 0 {
		goto aE
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if dB != 0 {
		dC = Fn9449(m, q, p)
		a = m.M
		r = dC
		goto z
	}
aE:
	dD = Fn9450(m, q, p)
	a = m.M
	r = dD
	goto z
an:
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	dE = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[116])))
	dF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bl == 0 {
		goto aF
	}
	dG = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, r, bk)
	a = m.M
	aP = dG
aG:
	if aP == 0 {
		bw = r
		goto F
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	if D == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto p
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	if C == 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	if E == 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	s = aP
	goto aq
aF:
	dH = m.Env.PyObject_GetAttr(m, r, bk)
	a = m.M
	aP = dH
	goto aG
ar:
	dO = m.Env.PyObject_GetAttr(m, d, bC)
	a = m.M
	F = dO
	goto as
at:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	t = Fn9355(m, F, b+64|4, -2147483648)
	a = m.M
	if t == 0 {
		bE = 0
		aV = F
		aW = bE
		aX = bE
		aY = 162
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	dP = m.G9
	if t == dP {
		goto L
	}
	dQ = m.G10
	if t == dQ {
		goto L
	}
	dR = m.G5
	if t != dR {
		goto aH
	}
L:
	dS = m.G9
	bK = base.B2i32(t == dS)
	goto B
aH:
	bH = 0
	bI = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if bH <= bI {
		bK = bI
		goto B
	}
	bJ = 0
	ah = bJ
	ai = t
	aj = bH
	ak = 162
	al = bJ
	goto f
aw:
	bP = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[117])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bQ {
		G = aR
		goto D
	}
	bR = bQ
	bS = aR
	bT = bP + 918536
	goto ax
aA:
	d0 = m.Env.PyObject_GetAttr(m, d, bX)
	a = m.M
	x = d0
	goto aB
aC:
	d1 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[118])))
	d2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if b0 == 0 {
		goto aI
	}
	d3 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, x, bZ)
	a = m.M
	z = d3
aJ:
	if z != 0 {
		goto aK
	}
	b1 = 0
	ad = b1
	ae = x
	af = 163
	ag = b1
g:
	cU = 0
	j = cU
	k = ad
	l = cU
	i = ae
	n = af
	o = ag
a:
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto M
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if k == 0 {
		am = j
		an = h
		ao = l
		ap = n
		aq = o
		goto n
	}
	aB = j
	aC = k
	aD = h
	aE = l
	aF = n
	aG = o
	goto A
aI:
	d4 = m.Env.PyObject_GetAttr(m, x, bZ)
	a = m.M
	z = d4
	goto aJ
aK:
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b2 {
		goto N
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b3
	if b3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	d5 = m.G1
	b4 = 163
	aT = 0
	aw = m.Env.PyObject_Str(m, z)
	a = m.M
	if aw == aT {
		aV = z
		aW = h
		aX = aT
		aY = b4
		goto o
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[119])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	d8 = m.G14
	if d7 == d8 {
		c = aw
		goto aL
	}
	b5 = Fn9451(m, aw, d6)
	a = m.M
	if b5 == 0 {
		aV = z
		aW = h
		aX = aT
		aY = b4
		goto o
	}
	c = b5
aL:
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b6 {
		goto O
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b7
	if b7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	d9 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[115])))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if b9 == 0 {
		goto aM
	}
	eb = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, d, b8)
	a = m.M
	y = eb
aN:
	aU = 164
	u = 0
	if y != 0 {
		goto aO
	}
	ad = 0
	ae = c
	af = aU
	ag = u
	goto g
aM:
	ec = m.Env.PyObject_GetAttr(m, d, b8)
	a = m.M
	y = ec
	goto aN
aO:
	ed = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[120])))
	ee = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if cb == 0 {
		goto aP
	}
	ef = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, y, ca)
	a = m.M
	H = ef
aQ:
	if H == 0 {
		ad = y
		ae = c
		af = aU
		ag = u
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cc {
		goto P
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cd
	if cd != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	eh = m.G1
	ax = m.Env.PyObject_Str(m, H)
	a = m.M
	if ax == 0 {
		goto Q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[119])))
	ej = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ek = m.G14
	if ej == ek {
		e = ax
		goto aR
	}
	ce = Fn9451(m, ax, ei)
	a = m.M
	if ce == 0 {
		goto Q
	}
	e = ce
aR:
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cf {
		goto R
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cg
	if cg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	el = m.G1
	ch = 165
	ay = m.Env.PyObject_Repr(m, s)
	a = m.M
	if ay == 0 {
		ad = e
		ae = c
		af = ch
		ag = u
		goto g
	}
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[119])))
	en = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	eo = m.G14
	if en == eo {
		f = ay
		goto aS
	}
	ci = Fn9451(m, ay, em)
	a = m.M
	if ci == 0 {
		ad = e
		ae = c
		af = ch
		ag = u
		goto g
	}
	f = ci
aS:
	ep = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[121])))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if ck == 0 {
		goto aT
	}
	er = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, d, cj)
	a = m.M
	g = er
aU:
	ac = 166
	if g != 0 {
		goto aV
	}
	j = 0
	k = e
	l = f
	i = c
	n = ac
	o = u
	goto a
aP:
	eg = m.Env.PyObject_GetAttr(m, y, ca)
	a = m.M
	H = eg
	goto aQ
Q:
	cT = 0
	j = cT
	k = cT
	l = H
	i = c
	n = aU
	o = u
	goto a
aT:
	es = m.Env.PyObject_GetAttr(m, d, cj)
	a = m.M
	g = es
	goto aU
aV:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+87)))
	if et&1 == 0 {
		goto aW
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		I = g
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cm + 1
	I = g
s:
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[122])))
	v = m.Env.PyObject_Format(m, I, eB)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		goto S
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	if cr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	if v == 0 {
		j = g
		k = e
		l = f
		i = c
		n = ac
		o = u
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto T
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	cv = 167
	R = Fn9355(m, eD, b+68, -2147483647)
	a = m.M
	if R != 0 {
		goto aX
	}
	j = cu
	k = e
	l = f
	i = c
	n = cv
	o = v
	goto a
aW:
	cn = *(*int32)(unsafe.Add(a, uint32(cl)+48))
	if cn == 0 {
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(cn)+64))
	if co == 0 {
		goto t
	}
	az = m.T0[co].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if az == 0 {
		goto t
	}
	eu = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ev = m.G12
	if eu == ev {
		I = az
		goto s
	}
	cp = Fn9452(m, az)
	a = m.M
	if cp != 0 {
		I = cp
		goto s
	}
	j = g
	k = e
	l = f
	i = c
	n = ac
	o = u
	goto a
t:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew != 0 {
		j = g
		k = e
		l = f
		i = c
		n = ac
		o = u
		goto a
	}
	ex = m.G1
	ey = m.G15
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	m.Env.PyErr_SetString(m, ez, ex+64093)
	a = m.M
	j = g
	k = e
	l = f
	i = c
	n = ac
	o = u
	goto a
aX:
	S = m.Env.PyNumber_ToBase(m, R, int32(16))
	a = m.M
	if S == 0 {
		j = R
		k = e
		l = f
		i = c
		n = cv
		o = v
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cw {
		goto U
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cx
	if cx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
U:
	eE = m.G5
	if S != eE {
		w = S
		goto aY
	}
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[114])))
	w = eG
aY:
	cy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cy {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cy + 1
aZ:
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	J = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = 25
	U = 31
	V = 2
	W = 7
	cC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aA = Fn9453(m, b+64, 13, eO+eP+eQ+eR+eS+eT+29, cB<<(uint(T)%32)>>(uint(U)%32)+int32(uint32(cB)>>(uint(V)%32))&W|(cC<<(uint(T)%32)>>(uint(U)%32)+int32(uint32(cC)>>(uint(V)%32))&W)|(cD<<(uint(T)%32)>>(uint(U)%32)+int32(uint32(cD)>>(uint(V)%32))&W)|(cE<<(uint(T)%32)>>(uint(U)%32)+int32(uint32(cE)>>(uint(V)%32))&W)|(cF<<(uint(T)%32)>>(uint(U)%32)+int32(uint32(cF)>>(uint(V)%32))&W)|(cG<<(uint(T)%32)>>(uint(U)%32)+int32(uint32(cG)>>(uint(V)%32))&W))
	a = m.M
	if aA == 0 {
		j = w
		k = e
		l = f
		i = c
		n = 161
		o = v
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cH {
		goto W
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cI
	if cI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto X
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cN {
		goto Z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cO
	if cO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	cR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cR {
		Z = aA
		aa = s
		goto k
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cS
	if cS != 0 {
		Z = aA
		aa = s
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	Z = aA
	aa = s
	goto k
}
func Fn9511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cM, b, ay, cN, aj, ak, az, al, aA, am, cO, cP, aB, cQ, O, aC int32
	var an, cR, P, cS, cT, cU, Q, aD, aE, R, aF, ao, ap, aG, cV, S int32
	var aH, x, f, G, cW, cX, aI, y, cY, aJ, aK, aL, cZ, c0, c1, T int32
	var aM, aN, aO, aP, c2, c3, c4, c5, H, aQ, aR, aS, c6, aT, c7, aU int32
	var c8, c9, k, da, aV, aW, r, db, aX, aY, dc, dd, aZ, c, de, a0 int32
	var a1, s, a2, a3, a4, U, df, t, a5, dg, V, aq, a6, a7, a8, a9 int32
	var I, z, ba, bb, bc, J, bd, be, bf, bg, bh, bi, bj, bk, bl, W int32
	var dh, ar, u, di, bm, as, bn, at, bo, dj, v, d, e, dk, bp, dl int32
	var bq, dm, dn, p, q, X, br, bs, do, bt, dp, bu, dq, dr, bv, Y int32
	var bw, bx, ds, by, dt, bz, du, dv, i, bA, bB, dw, dx, K, bC, au int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, dy, bQ, dz int32
	var bR, dA, bS, bT, bU, Z, aa, bV, bW, A, bX, B, l, C, D, dB int32
	var bY, dC, dD, dE, bZ, dF, dG, dH, dI, j, b0, b1, b2, b3, dJ, dK int32
	var dL, dM, dN, av, b4, b5, dO, ab, w, b6, ac, b7, b8, b9, ca, ad int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ae, ck, cl, cm, cn, co, cp int32
	var dP, dQ, cq, dR, dS, dT, dU, E, cr, cs, ct, cu, cv, dV, dW, aw int32
	var ax, cw, cx, cy, cz, cA, g, h, af, cB, cC, n, o, ag, cD, cE int32
	var cF, cG, L, cH, F, ah, cI, cJ, ai, cK, cL, N int32
	var dX int64
	_, _, _ = cU, cY, c1
	cM = m.G0
	b = cM - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ay = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cN
	dX = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dX
	if l3 == 0 {
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto j
	}
	if aj == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 52639
	cY = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ac
	}
	aJ = y + 4790
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if l2 < 1 {
		goto ae
	}
	aK = 2
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	if l2 < 1 {
		goto ag
	}
	aL = y + 20997
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	cZ = m.G15
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, y+99579, b)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	aO = m.G1
	Fn9343(m, aO+52619, 524, aO+2269)
	a = m.M
	N = 0
h:
	m.G0 = b + 96
	return N
l:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ah == 0 {
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cI {
		goto m
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cJ
	if cJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ai == 0 {
		N = F
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cK {
		N = F
		goto h
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cL
	if cL != 0 {
		N = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	N = F
	goto h
e:
	cH = m.G1
	Fn9343(m, cH+52619, L, cH+2269)
	a = m.M
	F = 0
	goto l
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cD {
		goto n
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cE
	if cE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
n:
	if o == 0 {
		L = n
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cF {
		L = n
		goto e
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cG
	if cG != 0 {
		L = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	L = n
	goto e
a:
	af = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if af == 0 {
		n = g
		o = h
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		n = g
		o = h
		goto b
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		n = g
		o = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	n = g
	o = h
	goto b
ai:
	if aI == 0 {
		goto aj
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c3
	c4 = m.G26
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	H = Fn9355(m, c5, b+76, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	if H != 0 {
		goto ak
	}
	L = 532
	goto e
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[134])))
	aI = Fn9507(m, x, cX)
	a = m.M
	if G <= aI {
		goto ai
	}
	g = 531
	h = G
	goto a
D:
	switch l2 + -1 {
	case 0:
		ao = 0
		goto G
	case 1:
		goto al
	default:
		goto ab
	}
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto g
E:
	am = 0
	cO = m.G1
	cP = Fn9435(m, l3, l1+l2<<2, b+72, am, b+64, l2, aj, cO+52639, am)
	a = m.M
	if cP < am {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aB != 0 {
		an = aB
		goto am
	}
	cQ = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[134])))
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aC {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aC + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	an = O
am:
	if l2 != 0 {
		x = an
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cR != 0 {
		x = an
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 52639
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 100125
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, P+99579, b+32)
	a = m.M
	goto j
F:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aA {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aA + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	goto E
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < az {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = az + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	goto F
G:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aG {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aG + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	if ao != 0 {
		x = ao
		goto i
	}
	cV = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[134])))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aH {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aH + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	x = S
	goto i
al:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	ao = R
	goto G
ac:
	aJ = y + 5543
	goto ad
ae:
	aK = 1
	goto af
ag:
	aL = y + 100125
	goto ah
aj:
	c6 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[135])))
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if aU == 0 {
		goto at
	}
	c8 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, f, aT)
	a = m.M
	k = c8
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	if k != 0 {
		goto av
	}
	n = 533
	o = 0
	goto b
ak:
	Fn9469(m, H, 0)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aQ {
		goto H
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aR
	if aR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	n = 532
	o = aS
	goto b
at:
	c9 = m.Env.PyObject_GetAttr(m, f, aT)
	a = m.M
	k = c9
	goto au
av:
	da = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[136])))
	r = m.Env.X_PyType_Lookup(m, aV, aW)
	a = m.M
	if r == 0 {
		goto aw
	}
	db = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(db)+136))
	if aX != 0 {
		goto ax
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		c = r
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aY + 1
	c = r
I:
	de = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[137])))
	s = m.Env.X_PyType_Lookup(m, a0, a1)
	a = m.M
	if s == 0 {
		goto ay
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+136))
	if a3 != 0 {
		goto az
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a4 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	t = s
	a5 = a2
aB:
	dg = m.G23
	if a5 == dg {
		goto aC
	}
	I = t
	z = 0
	ba = b + 76
	bb = -2147483648
aD:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	J = Fn9355(m, I, ba, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	if z == bc {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	if J == bh {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto L
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(W)+92))
	ar = dh
aE:
	u = *(*int32)(unsafe.Add(a, uint32(ar)))
	if u == 0 {
		goto aF
	}
	di = m.G5
	if u != di {
		goto aG
	}
aF:
	bm = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bm != 0 {
		ar = bm
		goto aE
	}
	as = 0
	v = as
	d = as
	e = as
aH:
	dk = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[138])))
	dl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bq == 0 {
		goto aI
	}
	dm = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, f, bp)
	a = m.M
	p = dm
aJ:
	if p == 0 {
		goto c
	}
	q = Fn9500(m, p, x, 1)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto aK
	}
	if 1073741823 < X {
		goto M
	}
	br = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	do = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[138])))
	dp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dp)+76))
	if bu == bs {
		goto aL
	}
	dq = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, f, bt, q)
	a = m.M
	bv = dq
aM:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if bv < 0 {
		goto aN
	}
	if 1073741823 < Y {
		goto N
	}
	bw = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	ds = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[135])))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bz == bx {
		goto aO
	}
	du = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, f, by)
	a = m.M
	i = du
aP:
	bA = 535
	if i == 0 {
		A = bA
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bB + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	K = m.Env.PyObject_VectorcallMethod(m, dx, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if bC < 1073741824 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
q:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	if K == bG {
		A = bA
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
	if e == bJ {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto r
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if v == 0 {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bM {
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	if bN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	if bP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	dy = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[140])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dz)+64))
	if bR != 0 {
		goto aS
	}
	dA = m.Env.PyObject_Call(m, c, bQ, int32(0))
	a = m.M
	E = dA
P:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto Q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cs
	if cs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if E == 0 {
		goto u
	}
	ct = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ct {
		goto f
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cu
	if cu != 0 {
		goto f
	}
	cv = E
aT:
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
f:
	cy = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < cz {
		F = cy
		goto l
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = cz + 1
	F = cA
	goto l
u:
	g = 533
	h = 0
	goto a
ax:
	aZ = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, r, k, aV)
	a = m.M
	if aZ == 0 {
		goto u
	}
	c = aZ
	goto I
aw:
	dc = m.G4
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	m.Env.PyErr_SetObject(m, dd, aW)
	a = m.M
	goto u
p:
	aw = 533
	ax = 0
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		g = aw
		h = ax
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		g = aw
		h = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = aw
	h = ax
	goto a
ay:
	dV = m.G4
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	m.Env.PyErr_SetObject(m, dW, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto p
az:
	U = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, s, k, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	if U == 0 {
		goto p
	}
	df = *(*int32)(unsafe.Add(a, uint32(U)+4))
	t = U
	a5 = df
	goto aB
aC:
	V = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a6 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a6 + 1
aU:
	a7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a7 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a7 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a8 {
		goto R
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a9
	if a9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	I = V
	z = aq
	ba = b + 72
	bb = 1
	goto aD
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bn + 1
aW:
	at = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bo {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bo + 1
aX:
	dj = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	v = u
	d = dj
	e = at
	goto aH
aI:
	dn = m.Env.PyObject_GetAttr(m, f, bp)
	a = m.M
	p = dn
	goto aJ
aS:
	dP = m.G1
	dQ = m.Env.Py_EnterRecursiveCall(m, dP+10430)
	a = m.M
	if dQ != 0 {
		goto S
	}
	cq = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, c, bQ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cq != 0 {
		E = cq
		goto P
	}
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR != 0 {
		goto S
	}
	dS = m.G1
	dT = m.G19
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	m.Env.PyErr_SetString(m, dU, dS+41256)
	a = m.M
S:
	E = 0
	goto P
d:
	bX = m.G1
	Fn9343(m, bX+52619, A, bX+2269)
	a = m.M
	Fn9344(m, W, b+88, b+84, b+92)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	C = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if D == 0 {
		w = l
		goto v
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dB)+64))
	if bY != 0 {
		goto aY
	}
	dC = m.Env.PyObject_Call(m, c, D, int32(0))
	a = m.M
	j = dC
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto U
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b2 {
		goto V
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b3
	if b3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	if j == 0 {
		w = l
		goto v
	}
	dJ = m.G9
	if j == dJ {
		goto W
	}
	dK = m.G10
	if j == dK {
		goto W
	}
	dL = m.G5
	if j != dL {
		goto aZ
	}
W:
	dM = m.G9
	av = base.B2i32(j == dM)
a0:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto X
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	if av < 0 {
		w = l
		goto v
	}
	if av != 0 {
		goto a1
	}
	dO = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9433(m, dO, B, l, C)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	w = ab
v:
	b6 = *(*int32)(unsafe.Add(a, uint32(W)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = v
	if ac == 0 {
		goto w
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto x
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	ad = 533
	if d == 0 {
		g = ad
		h = w
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		g = ad
		h = w
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		g = ad
		h = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = ad
	h = w
	goto a
c:
	Z = 534
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa == 0 {
		A = Z
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bV {
		A = Z
		goto d
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bW
	if bW != 0 {
		A = Z
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	A = Z
	goto d
Y:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	goto c
aN:
	if 1073741823 < Y {
		goto c
	}
	bT = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto c
	}
	bU = q
	goto Y
aK:
	if 1073741823 < X {
		goto c
	}
	bS = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	if bS == 0 {
		bU = p
		goto Y
	}
	goto c
aL:
	dr = m.Env.PyObject_SetAttr(m, f, bt, q)
	a = m.M
	bv = dr
	goto aM
aO:
	dv = m.Env.PyObject_GetAttr(m, f, by)
	a = m.M
	i = dv
	goto aP
aR:
	au = bC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bE = au
a3:
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto q
a2:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD
	goto a3
a1:
	if B == 0 {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cd {
		goto y
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ce
	if ce != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if l == 0 {
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cf {
		goto z
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if C == 0 {
		goto A
	}
	ch = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ch {
		goto A
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ci
	if ci != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	cj = *(*int32)(unsafe.Add(a, uint32(W)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = v
	if ae == 0 {
		goto B
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ck {
		goto B
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cl
	if cl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto C
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if d == 0 {
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto f
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp == 0 {
		cv = d
		goto aT
	}
	goto f
aY:
	dD = m.G1
	dE = m.Env.Py_EnterRecursiveCall(m, dD+10430)
	a = m.M
	if dE != 0 {
		goto Z
	}
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, c, D, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bZ != 0 {
		j = bZ
		goto T
	}
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF != 0 {
		goto Z
	}
	dG = m.G1
	dH = m.G19
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	m.Env.PyErr_SetString(m, dI, dG+41256)
	a = m.M
Z:
	j = 0
	goto T
aZ:
	dN = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	av = dN
	goto a0
}
func Fn9603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, c4, b, aK, c5, al, c6, F, aL, aM, c7, c8, c9, am, G, da int32
	var aN, aO, s, db, aP, aQ, aR, c, aS, dc, aT, aU, t, an, aV, aW int32
	var ao, dd, o, ap, de, Q, aq, aX, aY, aZ, a0, H, a1, a2, a3, a4 int32
	var R, S, a5, a6, a7, a8, a9, ba, ar, bb, bc, bd, I, df, as, u int32
	var dg, be, at, bf, au, bg, dh, T, d, e, bh, di, av, dj, J, bi int32
	var bj, dk, dl, dm, bk, l, dn, bl, do, bm, dp, dq, i, bn, bo, dr int32
	var ds, x, K, bp, bq, aw, ax, br, bs, p, v, U, V, bt, f, bu int32
	var bv, bw, bx, W, dt, du, dv, ay, by, bz, az, dw, aA, L, bA, bB int32
	var bC, dx, aB, dy, N, bD, bE, dz, dA, dB, bF, n, dC, bG, dD, bH int32
	var dE, dF, j, bI, bJ, dG, dH, y, O, bK, bL, aC, aD, bM, bN, q int32
	var w, X, Y, bO, g, bP, bQ, bR, bS, Z, dI, dJ, dK, aE, bT, bU int32
	var aF, dL, aG, P, bV, aa, bW, bX, bY, bZ, b0, ab, aH, b1, b2, b3 int32
	var b4, b5, b6, dM, b7, dN, b8, dO, dP, dQ, b9, dR, dS, dT, dU, z int32
	var ca, cb, cc, cd, dV, dW, ce, cf, dX, dY, k, ac, cg, ch, r, ci int32
	var ad, cj, ck, cl, ae, cm, cn, co, cp, cq, cr, A, B, C, D, dZ int32
	var cs, d0, d1, d2, ct, d3, d4, d5, d6, h, cu, cv, cw, cx, d7, d8 int32
	var d9, ea, eb, aI, cy, cz, ec, aJ, cA, cB, cC, cD, cE, cF, cG, af int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, ag, cR, cS, cT, cU, cV int32
	var cW, ah, cX, cY, ai, cZ, c0, aj, c1, c2, c3, E int32
	ak = 0
	c4 = m.G0
	b = c4 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	aK = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[111])))
	al = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[141])))
	c6 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c5, al, c6)
	a = m.M
	if F == ak {
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aL + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	G = F
ag:
	da = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[136])))
	s = m.Env.X_PyType_Lookup(m, aN, aO)
	a = m.M
	if s == 0 {
		goto ah
	}
	db = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(db)+136))
	if aP != 0 {
		goto ai
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		c = s
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ + 1
	c = s
D:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS
	dc = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[137])))
	t = m.Env.X_PyType_Lookup(m, aT, aU)
	a = m.M
	if t == aS {
		goto aj
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(an)+136))
	if aV != 0 {
		goto ak
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		o = t
		ap = an
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aW + 1
	o = t
	ap = an
E:
	de = m.G23
	if ap == de {
		goto al
	}
	H = o
	a1 = 0
	a2 = b + 12
	a3 = -2147483648
am:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	R = Fn9355(m, H, a2, a3)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S == a4 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a6
	if a6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	if R == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
H:
	bd = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(I)+92))
	as = df
an:
	u = *(*int32)(unsafe.Add(a, uint32(as)))
	if u == 0 {
		goto ao
	}
	dg = m.G5
	if u != dg {
		goto ap
	}
ao:
	be = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if be != 0 {
		as = be
		goto an
	}
	at = 0
	T = at
	d = at
	e = at
aq:
	bh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[111])))
	av = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[112])))
	dj = *(*int32)(unsafe.Add(a, uint32(av)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, di, av, dj)
	a = m.M
	if J == 0 {
		goto ar
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		l = J
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bi + 1
	l = J
I:
	dn = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[142])))
	do = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bm == 0 {
		goto as
	}
	dp = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, l, bl)
	a = m.M
	i = dp
at:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		k = l
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	dr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ds = m.G23
	if dr == ds {
		goto au
	}
	p = 0
	v = i
	U = bd
	V = -2147483648
i:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	f = Fn9355(m, v, U, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if p == bt {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto K
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	if f == W {
		k = W
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	du = m.G31
	if dt != du {
		goto L
	}
	dv = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if dv == 0 {
		goto L
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		bz = ay
		goto av
	}
	by = ay + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	bz = by
av:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	aA = bz
	L = f
aw:
	if 1073741823 < aA {
		goto M
	}
	bA = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bB
	bC = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[111])))
	aB = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[143])))
	dy = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dx, aB, dy)
	a = m.M
	if N == bB {
		goto ax
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bD {
		n = N
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bD + 1
	n = N
N:
	dC = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[142])))
	dD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bH == 0 {
		goto ay
	}
	dE = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, n, bG)
	a = m.M
	j = dE
az:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		k = n
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	dG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dH = m.G23
	if dG == dH {
		goto aA
	}
	q = 0
	w = j
	X = bd
	Y = -2147483648
k:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	g = Fn9355(m, w, X, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if q == bO {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	if g == Z {
		k = Z
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dJ = m.G31
	if dI != dJ {
		goto Q
	}
	dK = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, g)
	a = m.M
	if dK == 0 {
		goto Q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		bU = aE
		goto aB
	}
	bT = aE + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	bU = bT
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	aG = bU
	P = g
aC:
	if 1073741823 < aG {
		goto R
	}
	bV = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	aa = m.Env.PyNumber_Add(m, L, P)
	a = m.M
	if aa != 0 {
		goto aD
	}
	r = 0
e:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ci
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ad == ci {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cl
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ae == cl {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cm {
		goto n
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cn
	if cn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = co
	if r == co {
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	cr = m.G1
	Fn9343(m, cr+48766, 1666, cr+2269)
	a = m.M
	Fn9344(m, I, b+28, b+20, b+24)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	D = m.Env.PyTuple_FromArray(m, b+8, int32(3))
	a = m.M
	if D == 0 {
		goto p
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(dZ)+64))
	if cs != 0 {
		goto aE
	}
	d0 = m.Env.PyObject_Call(m, c, D, int32(0))
	a = m.M
	h = d0
S:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto T
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cw {
		goto U
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cx
	if cx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
U:
	if h == 0 {
		goto p
	}
	d7 = m.G9
	if h == d7 {
		goto V
	}
	d8 = m.G10
	if h == d8 {
		goto V
	}
	d9 = m.G5
	if h != d9 {
		goto aF
	}
V:
	ea = m.G9
	aI = base.B2i32(h == ea)
aG:
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto W
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if cz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	if aI < 0 {
		goto p
	}
	if aI != 0 {
		goto aH
	}
	ec = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9433(m, ec, A, B, C)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aJ
p:
	cQ = *(*int32)(unsafe.Add(a, uint32(I)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = T
	if ag == 0 {
		goto q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cR {
		goto q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS
	if cS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto r
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if e == 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cV {
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cW
	if cW != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 0 {
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cX {
		goto c
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cY
	if cY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ai == 0 {
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cZ {
		goto s
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c0
	if c0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aj == 0 {
		goto t
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		goto t
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c2
	if c2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	c3 = m.G1
	Fn9343(m, c3+48766, 1665, c3+2269)
	a = m.M
	E = 0
d:
	m.G0 = b + 32
	return E
ae:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto aI
	}
	c7 = m.G18
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, aM, c8)
	a = m.M
	if c9 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	am = Fn9362(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	if am == 0 {
		goto c
	}
	G = am
	goto ag
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac == 0 {
		r = k
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cg {
		r = k
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch
	if ch != 0 {
		r = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	r = k
	goto e
f:
	k = 0
	goto b
ah:
	dX = m.G4
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	m.Env.PyErr_SetObject(m, dY, aO)
	a = m.M
	goto a
ai:
	aR = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, s, G, aN)
	a = m.M
	if aR == 0 {
		goto a
	}
	c = aR
	goto D
h:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
aj:
	dV = m.G4
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	m.Env.PyErr_SetObject(m, dW, aU)
	a = m.M
	goto h
ak:
	ao = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, t, G, aT)
	a = m.M
	if ao == 0 {
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	o = ao
	ap = dd
	goto E
al:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aX {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX + 1
aJ:
	aY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aY + 1
aK:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto X
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	H = aq
	a1 = Q
	a2 = b + 8
	a3 = 1
	goto am
ap:
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bf + 1
aL:
	au = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bg {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bg + 1
aM:
	dh = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	T = u
	d = au
	e = dh
	goto aq
ar:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto aN
	}
	dk = m.G18
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, bj, dl)
	a = m.M
	if dm == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bk = Fn9362(m, av)
	a = m.M
	if bk == 0 {
		goto f
	}
	l = bk
	goto I
as:
	dq = m.Env.PyObject_GetAttr(m, l, bl)
	a = m.M
	i = dq
	goto at
au:
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bp + 1
aO:
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bq + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	aw = 1
	ax = b + 8
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		p = K
		v = x
		U = ax
		V = aw
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		p = K
		v = x
		U = ax
		V = aw
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = K
	v = x
	U = ax
	V = aw
	goto i
L:
	az = m.Env.PySequence_List(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	if az == 0 {
		k = W
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = dw
	L = az
	goto aw
ax:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aQ
	}
	dz = m.G18
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, bE, dA)
	a = m.M
	if dB == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bF = Fn9362(m, aB)
	a = m.M
	if bF == 0 {
		goto f
	}
	n = bF
	goto N
ay:
	dF = m.Env.PyObject_GetAttr(m, n, bG)
	a = m.M
	j = dF
	goto az
aA:
	y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bK {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bK + 1
aR:
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bL {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bL + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	aC = 1
	aD = b + 8
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		q = O
		w = y
		X = aD
		Y = aC
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		q = O
		w = y
		X = aD
		Y = aC
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = O
	w = y
	X = aD
	Y = aC
	goto k
Q:
	aF = m.Env.PySequence_List(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	if aF == 0 {
		k = Z
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = dL
	P = aF
	goto aC
aD:
	bW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bW {
		goto Y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bX
	if bX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		goto Z
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = T
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	if ab == aH {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	dM = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[140])))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(dN)+64))
	if b8 != 0 {
		goto aT
	}
	dO = m.Env.PyObject_Call(m, c, b7, int32(0))
	a = m.M
	z = dO
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto ab
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if z == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cc {
		E = aa
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cd
	if cd != 0 {
		E = aa
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	E = aa
	goto d
aT:
	dP = m.G1
	dQ = m.Env.Py_EnterRecursiveCall(m, dP+10430)
	a = m.M
	if dQ != 0 {
		goto ac
	}
	b9 = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, c, b7, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b9 != 0 {
		z = b9
		goto aa
	}
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR != 0 {
		goto ac
	}
	dS = m.G1
	dT = m.G19
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	m.Env.PyErr_SetString(m, dU, dS+41256)
	a = m.M
ac:
	z = 0
	goto aa
aE:
	d1 = m.G1
	d2 = m.Env.Py_EnterRecursiveCall(m, d1+10430)
	a = m.M
	if d2 != 0 {
		goto ad
	}
	ct = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, c, D, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ct != 0 {
		h = ct
		goto S
	}
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 != 0 {
		goto ad
	}
	d4 = m.G1
	d5 = m.G19
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.Env.PyErr_SetString(m, d6, d4+41256)
	a = m.M
ad:
	h = 0
	goto S
aF:
	eb = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aI = eb
	goto aG
aH:
	if A == 0 {
		goto x
	}
	cA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cA {
		goto x
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cB
	if cB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if B == 0 {
		goto y
	}
	cC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cC {
		goto y
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cD
	if cD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if C == 0 {
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cE {
		goto z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cF
	if cF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	cG = *(*int32)(unsafe.Add(a, uint32(I)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = T
	if af == 0 {
		goto A
	}
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cH {
		goto A
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cI
	if cI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
A:
	if d == 0 {
		goto B
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		goto B
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cK
	if cK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto C
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	cN = m.G5
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < cO {
		E = cN
		goto d
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO + 1
	E = cP
	goto d
}
func Fn10234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, dx, b, dy, aF, aG, a5, aH, dz, dA, t, ag, dB, dC, dD, ah int32
	var a6, y, a7, dE, aI, dF, N, a8, dG, ai, dH, dI, dJ, a9, ba, bb int32
	var bc, dK, dL, dM, aJ, dN, aK, O, bd, dO, dP, be, dQ, aL, dR, P int32
	var bf, bg, dS, dT, dU, bh, o, dV, bi, dW, bj, dX, dY, k, bk, bl int32
	var bm, dZ, aM, d0, Q, bn, bo, d1, d2, d3, bp, p, d4, bq, d5, br int32
	var d6, d7, z, bs, bt, d8, d9, aN, aO, bu, bv, bw, bx, by, A, R int32
	var bz, ea, eb, B, bA, bB, bC, bD, bE, bF, bG, bH, ec, ed, ee, bI int32
	var bJ, bK, bL, ef, aP, eg, S, bM, bN, eh, ei, ej, bO, q, ek, bP int32
	var el, bQ, em, en, r, bR, bS, eo, ep, aQ, aR, bT, bU, bV, bW, bX int32
	var C, T, bY, c, bZ, b0, b1, b2, b3, b4, eq, er, es, et, b5, b6 int32
	var aj, b7, b8, b9, ca, ak, cb, cc, aS, eu, ev, e, cd, ce, cf, ew int32
	var ex, cg, ch, al, ci, ey, cj, aT, ck, cl, U, ez, eA, eB, eC, cm int32
	var cn, co, eD, eE, eF, am, cp, aU, cq, cr, aV, cs, V, W, ct, cu int32
	var n, cv, cw, cx, eG, aW, s, X, eH, eI, cy, cz, cA, cB, cC, l int32
	var d, eJ, eK, eL, eM, cD, an, eN, cE, eO, eP, cF, cG, cH, aX, f int32
	var eQ, cI, eR, eS, eT, eU, Y, aY, cJ, cK, eV, cL, eW, eX, eY, eZ int32
	var e0, cM, e1, cN, e2, Z, cO, e3, cP, D, E, F, G, H, cQ, cR int32
	var ao, cS, cT, e4, e5, cU, cV, cW, u, ap, cX, cY, cZ, c0, c1, e6 int32
	var c2, c3, e7, e8, e9, aZ, aq, ar, c4, c5, c6, c7, c8, c9, da, db int32
	var I, J, K, L, dc, as, at, au, av, dd, de, aa, ab, ac, aw, ax int32
	var ay, df, dg, az, dh, di, dj, dk, dl, ad, ae, dm, g, h, i, j int32
	var dn, a0, a1, a2, a3, aA, aB, aC, aD, do, dp, v, w, x, dq, dr int32
	var ds, dt, aE, du, dv, dw, af int32
	var fa int64
	_, _, _, _, _ = dD, dJ, eC, eF, e9
	a4 = 0
	dx = m.G0
	b = dx - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	dy = m.G1
	fa = *(*int64)(unsafe.Add(a, uint32(dy)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fa
	if l3 == a4 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto b
	}
	if aF == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai + 4811
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai + 100125
	dH = m.G15
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, ai+99579, b+48)
	a = m.M
b:
	dw = m.G1
	Fn9973(m, dw+4798, 1265, dw+2323)
	a = m.M
	af = 0
f:
	m.G0 = b + 128
	return af
g:
	if w == 0 {
		goto m
	}
	dq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dq {
		goto m
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dr
	if dr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if x == 0 {
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ds {
		goto n
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dt
	if dt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE == 0 {
		af = v
		goto f
	}
	du = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < du {
		af = v
		goto f
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dv
	if dv != 0 {
		af = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	af = v
	goto f
w:
	do = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < do {
		v = aB
		w = aC
		x = aD
		goto g
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dp
	if dp != 0 {
		v = aB
		w = aC
		x = aD
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	v = aB
	w = aC
	x = aD
	goto g
x:
	if a0 == 0 {
		v = a1
		w = a2
		x = a3
		goto g
	}
	aA = a0
	aB = a1
	aC = a2
	aD = a3
	goto w
a:
	dn = m.G1
	Fn9973(m, dn+4798, j, dn+2323)
	a = m.M
	a0 = g
	a1 = 0
	a2 = h
	a3 = i
	goto x
d:
	dm = 0
	g = ad
	h = dm
	i = dm
	j = ae
	goto a
y:
	ad = 0
	ae = 1268
	goto d
o:
	ad = 0
	ae = 1269
	goto d
z:
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	g = dh
	h = dj
	i = dk
	j = dl
	goto a
A:
	df = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < df {
		ad = aw
		ae = ay
		goto d
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dg
	az = 0
	if dg != 0 {
		g = aw
		h = az
		i = az
		j = ay
		goto a
	}
	dh = aw
	di = ax
	dj = az
	dk = az
	dl = ay
	goto z
h:
	if ac == 0 {
		ad = aa
		ae = ab
		goto d
	}
	aw = aa
	ax = ac
	ay = ab
	goto A
B:
	dd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dd {
		aa = as
		ab = au
		ac = av
		goto h
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = de
	if de != 0 {
		aa = as
		ab = au
		ac = av
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	aa = as
	ab = au
	ac = av
	goto h
C:
	dc = 0
	as = dc
	at = k
	au = 1269
	av = dc
	goto B
D:
	ad = 0
	ae = 1271
	goto d
e:
	if J == 0 {
		aa = I
		ab = K
		ac = L
		goto h
	}
	as = I
	at = J
	au = K
	av = L
	goto B
E:
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	I = c7
	J = c9
	K = da
	L = db
	goto e
al:
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c5
	c6 = 1273
	if c5 != 0 {
		I = c
		J = aq
		K = c6
		L = ar
		goto e
	}
	c7 = c
	c8 = s
	c9 = aq
	da = c6
	db = ar
	goto E
am:
	g = c
	h = 0
	i = aZ
	j = 1273
	goto a
F:
	c4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c4 <= 1073741823 {
		goto al
	}
	I = c
	J = aq
	K = 1273
	L = ar
	goto e
G:
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c0 {
		goto H
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c1
	if c1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	e6 = Fn10135(m)
	a = m.M
	if e6 != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cZ
	c2 = m.G1
	if s != 0 {
		goto ao
	}
	c3 = 20997
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c2 + c3
	e7 = m.G26
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, c2+42843, b+32)
	a = m.M
an:
	aZ = 0
	if s == aZ {
		goto am
	}
	aq = aZ
	ar = 0
	goto F
p:
	ap = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ap != 0 {
		goto aq
	}
	g = c
	h = l
	i = u
	j = 1276
	goto a
i:
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cS {
		goto I
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	if cT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if ao == 0 {
		u = d
		goto p
	}
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[147])))
	cU = m.Env.PyNumber_Add(m, e5, d)
	a = m.M
	if cU != 0 {
		goto ar
	}
	g = c
	h = l
	i = d
	j = 1275
	goto a
j:
	cQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cQ {
		g = D
		h = F
		i = G
		j = H
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cR
	if cR == 0 {
		dh = D
		di = E
		dj = F
		dk = G
		dl = H
		goto z
	}
	g = D
	h = F
	i = G
	j = H
	goto a
J:
	if cb == 0 {
		goto as
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
at:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	e = m.Env.PyObject_VectorcallMethod(m, ev, b+112, int32(-2147483647), aS)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto K
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if e != 0 {
		goto au
	}
	g = c
	h = aS
	i = 0
	j = 1273
	goto a
L:
	b7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if b7 <= 1073741823 {
		goto av
	}
	b8 = 0
	I = b8
	J = k
	K = 1269
	L = b8
	goto e
c:
	bL = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[145])))
	aP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[146])))
	eg = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aP, eg)
	a = m.M
	if S == 0 {
		goto aw
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		q = S
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bM + 1
	q = S
M:
	ek = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[149])))
	el = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if bQ == 0 {
		goto ax
	}
	em = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, q, bP)
	a = m.M
	r = em
ay:
	if r != 0 {
		goto az
	}
	aw = 0
	ax = q
	ay = 1271
	goto A
q:
	be = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[145])))
	aL = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[150])))
	dR = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aL, dR)
	a = m.M
	if P == 0 {
		goto aA
	}
	bf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bf {
		o = P
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bf + 1
	o = P
N:
	dV = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[151])))
	dW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bj == 0 {
		goto aB
	}
	dX = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, o, bi)
	a = m.M
	k = dX
aC:
	if k == 0 {
		aj = o
		goto L
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto O
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	bm = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[145])))
	aM = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[150])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aM, d0)
	a = m.M
	if Q == 0 {
		goto aD
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bn {
		p = Q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bn + 1
	p = Q
P:
	d4 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[152])))
	d5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	br = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if br == 0 {
		goto aE
	}
	d6 = m.T0[br].(func(*base.Module, int32, int32) int32)(m, p, bq)
	a = m.M
	z = d6
aF:
	if z == 0 {
		aj = p
		goto L
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto Q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d9 = m.G23
	if d8 == d9 {
		goto aG
	}
	by = b + 116
	A = 0
	R = k
	bz = -2147483646
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eb
	B = Fn9963(m, R, by, bz)
	a = m.M
	if A == 0 {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bA {
		goto r
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bB
	if bB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bC {
		goto R
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bD
	if bD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto S
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
S:
	if B == 0 {
		goto o
	}
	bG = 0
	bH = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[145])))
	ed = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[146])))
	ee = m.Env.PyDict_SetItem(m, ec, ed, B)
	a = m.M
	if bG <= ee {
		goto aI
	}
	bI = 0
	D = bG
	E = B
	F = bI
	G = bI
	H = 1269
	goto j
T:
	if 1073741823 < aK {
		goto U
	}
	bd = aK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bd
	if bd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	dO = m.G5
	if O == dO {
		goto q
	}
	goto c
aJ:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aK
	}
	dK = m.G18
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bc, dL)
	a = m.M
	if dM == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aJ = Fn9980(m, aI)
	a = m.M
	if aJ == 0 {
		goto y
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = dN
	O = aJ
	goto T
aL:
	bb = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = bb
	aK = bb
	O = N
	goto T
aM:
	if t == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
s:
	a7 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[145])))
	aI = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[146])))
	dF = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aI, dF)
	a = m.M
	if N == 0 {
		goto aJ
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a8 < 1073741824 {
		goto aL
	}
	dG = m.G5
	if N == dG {
		goto q
	}
	goto c
u:
	if l2 != 1 {
		goto ak
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a6 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a6 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	y = ah
	goto s
v:
	aH = 0
	dz = m.G1
	dA = Fn10103(m, l3, l1+l2<<2, b+112, aH, b+108, l2, aF, dz+4811, aH)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dA < aH {
		goto aM
	}
	if l2 != 0 {
		y = t
		goto s
	}
	if t != 0 {
		y = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag + 4811
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag + 100125
	dB = m.G15
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, ag+99579, b+80)
	a = m.M
	goto b
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a5 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a5 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	goto v
U:
	dP = m.G5
	if O != dP {
		goto c
	}
	goto q
aA:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aP
	}
	dS = m.G18
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bg, dT)
	a = m.M
	if dU == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bh = Fn9980(m, aL)
	a = m.M
	if bh == 0 {
		goto o
	}
	o = bh
	goto N
aB:
	dY = m.Env.PyObject_GetAttr(m, o, bi)
	a = m.M
	k = dY
	goto aC
aD:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto aQ
	}
	d1 = m.G18
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bo, d2)
	a = m.M
	if d3 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bp = Fn9980(m, aM)
	a = m.M
	if bp == 0 {
		goto C
	}
	p = bp
	goto P
aE:
	d7 = m.Env.PyObject_GetAttr(m, p, bq)
	a = m.M
	z = d7
	goto aF
aG:
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bu {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bu + 1
aR:
	bv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bv {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bv + 1
aS:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto V
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	by = b + 112
	A = aO
	R = aN
	bz = 3
	goto aH
aI:
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	if bK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
aw:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aT
	}
	eh = m.G18
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bN, ei)
	a = m.M
	if ej == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bO = Fn9980(m, aP)
	a = m.M
	if bO == 0 {
		goto D
	}
	q = bO
	goto M
ax:
	en = m.Env.PyObject_GetAttr(m, q, bP)
	a = m.M
	r = en
	goto ay
az:
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	eo = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ep = m.G23
	if eo == ep {
		goto aU
	}
	bX = b + 116
	C = 0
	T = r
	bY = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	c = Fn9963(m, T, bX, bY)
	a = m.M
	if C == 0 {
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		goto t
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b1 {
		goto X
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b2
	if b2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
X:
	b3 = 0
	if c != 0 {
		goto aW
	}
	b4 = 0
	g = b4
	h = b3
	i = b4
	j = 1271
	goto a
aU:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bT {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bT + 1
aX:
	bU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bU {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bU + 1
aY:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto Y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bW
	if bW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	bX = b + 112
	C = aR
	T = aQ
	bY = 2
	goto aV
aW:
	eq = m.G9
	if c == eq {
		goto Z
	}
	er = m.G10
	if c == er {
		goto Z
	}
	es = m.G5
	if c != es {
		goto aZ
	}
Z:
	et = m.G9
	cb = base.B2i32(c == et)
	goto J
aZ:
	b5 = 0
	b6 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if b5 <= b6 {
		cb = b6
		goto J
	}
	g = c
	h = 0
	i = b5
	j = 1272
	goto a
av:
	b9 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b9
	ca = 1269
	ak = 0
	if b9 != 0 {
		I = ak
		J = k
		K = ca
		L = ak
		goto e
	}
	c7 = ak
	c8 = aj
	c9 = k
	da = ca
	db = ak
	goto E
aa:
	if cH == 0 {
		u = d
		goto p
	}
	aX = 0
	f = Fn10127(m, d, aX, aX)
	a = m.M
	if f != 0 {
		goto a0
	}
	g = c
	h = l
	i = d
	j = 1274
	goto a
as:
	an = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if an != 0 {
		goto a1
	}
	g = c
	h = b3
	i = 0
	j = 1277
	goto a
au:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ew = m.G32
	if cf == ew {
		goto a2
	}
	ex = m.G31
	if cf != ex {
		goto a3
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cg != 2 {
		U = cg
		goto ab
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ci {
		cj = ch
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ci + 1
	ey = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cj = ey
a4:
	aT = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ck <= 1073741823 {
		cr = al
		aV = aT
		cs = ck
		goto ac
	}
	V = al
	W = aT
ad:
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		l = V
		d = W
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu == 0 {
		cA = e
		cB = V
		cC = W
		goto ae
	}
	l = V
	d = W
k:
	eJ = m.G9
	if d == eJ {
		goto af
	}
	eK = m.G10
	if d == eK {
		goto af
	}
	eL = m.G5
	if d != eL {
		goto a5
	}
af:
	eM = m.G9
	cH = base.B2i32(d == eM)
	goto aa
ae:
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	l = cB
	d = cC
	goto k
a6:
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		goto ag
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cx
	if cx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	eG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(eG)+112))
	s = m.T0[aW].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if s != 0 {
		goto a7
	}
	cZ = 0
	goto G
ah:
	cv = 0
	D = c
	E = e
	F = cv
	G = cv
	H = 1273
	goto j
a3:
	n = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if n != 0 {
		goto a6
	}
	goto ah
ac:
	*(*int32)(unsafe.Add(a, uint32(aV))) = cs + 1
	V = cr
	W = aV
	goto ad
a8:
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cp {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cp + 1
a9:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741824 <= cq {
		V = am
		W = aU
		goto ad
	}
	cr = am
	aV = aU
	cs = cq
	goto ac
ab:
	if U < 3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ez = m.G1
	eA = m.G26
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, ez+99663, b)
	a = m.M
	goto ah
a2:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cl == 2 {
		goto a8
	}
	U = cl
	goto ab
ba:
	cm = 0
	if U < cm {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	cn = m.G1
	if U == 1 {
		goto bc
	}
	co = 20997
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cn + co
	eD = m.G26
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, cn+42843, b+16)
	a = m.M
bb:
	D = c
	E = e
	F = cm
	G = 0
	H = 1273
	goto j
bc:
	co = 100125
	goto bd
a7:
	X = m.T0[aW].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if X == 0 {
		cZ = 1
		goto G
	}
	eH = m.T0[aW].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	eI = Fn10133(m, eH, 2)
	a = m.M
	if eI < 0 {
		aq = X
		ar = n
		goto F
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cy {
		l = s
		d = X
		goto k
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cz
	if cz != 0 {
		l = s
		d = X
		goto k
	}
	cA = n
	cB = s
	cC = X
	goto ae
a5:
	cD = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cD {
		cH = cD
		goto aa
	}
	g = c
	h = l
	i = d
	j = 1274
	goto a
a1:
	eN = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < cE {
		goto be
	}
	eO = m.G5
	*(*int32)(unsafe.Add(a, uint32(eO))) = cE + 1
be:
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = eP
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cF {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cF + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = y
	cG = 0
	a0 = c
	a1 = an
	a2 = cG
	a3 = cG
	goto x
a0:
	eQ = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[147])))
	if f == cI {
		ao = aX
		goto i
	}
	eR = m.G5
	if f == eR {
		ao = 1
		goto i
	}
	eS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eT = m.G14
	if eS != eT {
		goto bg
	}
	eU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eU != 1 {
		goto bh
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aY = Y & 32
	cJ = int32(uint32(Y)>>2) & 7
	if cJ == 1 {
		goto bi
	}
	if cJ != 2 {
		goto bj
	}
	if aY == 0 {
		goto bk
	}
	if Y&64 != 0 {
		goto bl
	}
	cK = 28
bm:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(f+cK))))
	Z = eV
l:
	if Z == 47 {
		cO = 2
		goto bn
	}
bh:
	cO = 3
bn:
	ao = base.B2i32(3 == cO)
	goto i
bg:
	e3 = m.Env.PyObject_RichCompare(m, f, cI, int32(3))
	a = m.M
	cP = Fn10117(m, e3)
	a = m.M
	if 0 <= cP {
		ao = cP
		goto i
	}
	D = c
	E = f
	F = l
	G = d
	H = 1274
	goto j
bj:
	if aY == 0 {
		goto bo
	}
	if Y&64 != 0 {
		goto bp
	}
	cM = 28
bq:
	cN = f + cM
br:
	e2 = *(*int32)(unsafe.Add(a, uint32(cN)))
	Z = e2
	goto l
bk:
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(eZ))))
	Z = e0
	goto l
bi:
	if aY == 0 {
		goto bs
	}
	if Y&64 != 0 {
		goto bt
	}
	cL = 28
bu:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(f+cL))))
	Z = eW
	goto l
bl:
	cK = 20
	goto bm
bs:
	eX = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	Z = eY
	goto l
bt:
	cL = 20
	goto bu
bo:
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cN = e1
	goto br
bp:
	cM = 20
	goto bq
ar:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		goto ai
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cW
	if cW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	u = cU
	goto p
aq:
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cX + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = l
	cY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cY {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cY + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = u
	aA = c
	aB = ap
	aC = l
	aD = u
	goto w
ao:
	c3 = 100125
	goto ap
}
func Fn11396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, b, aI, cW, L, aJ, ai, aK, aj, aL, ak, cX, cY, al, aM, am int32
	var aN, N, cZ, c0, c1, an, c2, c3, aO, ao, ap, aP, c4, aQ, aR, aq int32
	var z, A, c5, c6, c7, c8, aS, h, t, B, c9, ar, u, da, aT, as int32
	var aU, at, aV, db, O, c, d, v, dc, dd, de, aW, aX, aY, P, au int32
	var df, dg, dh, aZ, a0, di, dj, e, a1, a2, a3, dk, dl, F, a4, av int32
	var a5, a6, a7, a8, Q, a9, ba, bb, bc, bd, be, k, bf, dm, R, w int32
	var l, dn, bg, do, dp, dq, dr, ds, aw, bh, ax, bi, dt, bj, ay, bk int32
	var du, dv, az, S, bl, bm, bn, dw, dx, bo, g, bp, bq, T, dy, dz int32
	var dA, dB, br, bs, bt, bu, bv, bw, bx, aA, dC, dD, C, by, bz, bA int32
	var bB, bC, bD, bE, bF, D, U, V, dE, dF, W, bG, bH, bI, bJ, bK int32
	var bL, X, bM, dG, aB, dH, G, bN, bO, dI, dJ, dK, bP, i, dL, bQ int32
	var dM, bR, dN, dO, j, bS, bT, bU, dP, dQ, aC, aD, bV, bW, bX, bY int32
	var x, bZ, E, b0, dR, y, b1, H, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, aE, cc, cd, aF, ce, cf, aG, cg, ch, ci, Y, cj, ck, cl int32
	var cm, cn, co, cp, n, o, aH, p, q, r, s, I, cq, Z, cr, cs int32
	var ct, cu, cv, cw, aa, cx, cy, ab, cz, cA, ac, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, f, ad, cM, cN, ae, cO, cP, J, af, dS int32
	var dT, dU, ag, cQ, cR, ah, cS, cT, cU, K int32
	var dV int64
	_, _, _ = c1, dF, dU
	cV = m.G0
	b = cV - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aI = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cW
	dV = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dV
	if l3 == 0 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto F
	}
	aJ = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto G
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 34767
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 20997
	cZ = m.G15
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, N+99579, b)
	a = m.M
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cS {
		goto j
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cT
	if cT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	cU = m.G1
	Fn11290(m, cU+34716, 135, cU+2615)
	a = m.M
	K = 0
f:
	m.G0 = b + 96
	return K
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		goto e
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 34767
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 20997
	dS = m.G15
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, af+99579, b+32)
	a = m.M
	goto d
ag:
	J = z + 2
	goto c
ah:
	J = z + 3
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ar = c9
ai:
	u = *(*int32)(unsafe.Add(a, uint32(ar)))
	if u == 0 {
		goto aj
	}
	da = m.G5
	if u != da {
		goto ak
	}
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if aT != 0 {
		ar = aT
		goto ai
	}
	as = 0
	O = as
	c = as
	d = as
al:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto am
	}
	dc = m.G1
	dd = m.G6
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	m.Env.PyErr_SetString(m, de, dc+41105)
	a = m.M
H:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	bf = *(*int32)(unsafe.Add(a, uint32(B)+88))
	dm = m.G38
	R = 140
	if bf == k {
		n = k
		o = R
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	l = *(*int32)(unsafe.Add(a, uint32(dm)))
	if w == l {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dn)+84))
	if bg&67108864 == 0 {
		goto an
	}
	do = Fn11397(m, w, l)
	a = m.M
	az = do
I:
	S = 0
	if az == S {
		p = k
		q = S
		r = S
		s = S
		I = R
		goto h
	}
k:
	bl = m.G1
	Fn11290(m, bl+34716, 140, bl+2615)
	a = m.M
	Fn11385(m, B, b+92, b+84, b+88)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bm + 1
ao:
	bn = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	bo = 0
	g = m.Env.PyObject_VectorcallMethod(m, dx, b+72, int32(-2147483646), bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	T = 142
	if g == 0 {
		n = bo
		o = T
		goto a
	}
	dy = m.G9
	if g == dy {
		goto K
	}
	dz = m.G10
	if g == dz {
		goto K
	}
	dA = m.G5
	if g != dA {
		goto ap
	}
K:
	dB = m.G9
	bu = base.B2i32(g == dB)
aq:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto L
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if bu == 0 {
		goto M
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bx + 1
ar:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	C = m.Env.PyObject_VectorcallMethod(m, dD, b+72, int32(-2147483647), aA)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	if C == 0 {
		n = aA
		o = T
		goto a
	}
	bA = 0
	bB = m.Env.PySequence_Contains(m, C, h)
	a = m.M
	if bA <= bB {
		goto as
	}
	bC = 0
	p = bC
	q = bC
	r = C
	s = bA
	I = T
h:
	cq = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = O
	if Z == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ct {
		goto m
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cu
	if cu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		goto n
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto o
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cx {
		goto o
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cy
	if cy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab == 0 {
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		goto p
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac == 0 {
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cB {
		goto q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cC
	if cC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	if q == 0 {
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cD {
		goto r
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cE
	if cE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if r == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if p == 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if s == 0 {
		goto u
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cJ {
		goto u
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cK
	if cK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	cL = m.G1
	Fn11290(m, cL+34716, I, cL+2615)
	a = m.M
	f = 0
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto v
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cM {
		goto v
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cN
	if cN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		K = f
		goto f
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cO {
		K = f
		goto f
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cP
	if cP != 0 {
		K = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	K = f
	goto f
O:
	aO = (2 - l2) & 3
	if aO == 0 {
		aq = l2
		goto at
	}
	ao = l2
	ap = b + 64 + l2<<2
	aP = aO
au:
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if c4 == 0 {
		J = ao
		goto c
	}
	aQ = ao + 1
	aR = aP + -1
	if aR != 0 {
		ao = aQ
		ap = ap + 4
		aP = aR
		goto au
	}
	aq = aQ
at:
	if uint32(l2+1) < 3 {
		goto g
	}
	z = aq
	A = b + 64 + aq<<2
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if c5 == 0 {
		J = z
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if c6 != 0 {
		goto aw
	}
	J = z + 1
	goto c
ad:
	an = 0
	c2 = m.G1
	c3 = Fn11373(m, l3, aJ, b+72, an, b+64, l2, L, c2+34767, an)
	a = m.M
	if c3 < an {
		goto d
	}
	goto O
F:
	if l2 != 2 {
		goto af
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aM {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aM + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aN {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aN + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	goto g
G:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = 0
	cX = m.G1
	cY = Fn11373(m, l3, aJ, b+72, ak, b+64, l2, L, cX+34767, ak)
	a = m.M
	if cY < ak {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto O
ae:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	goto G
aw:
	c7 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if c7 == 0 {
		goto ag
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if c8 == 0 {
		goto ah
	}
	aS = z + 4
	if aS != 2 {
		z = aS
		A = A + 16
		goto av
	}
	goto g
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aU + 1
aB:
	at = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aV {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aV + 1
aC:
	db = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	O = u
	c = at
	d = db
	goto al
a:
	aH = 0
	p = n
	q = aH
	r = aH
	s = aH
	I = o
	goto h
P:
	n = 0
	o = 144
	goto a
Q:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = cp
	goto b
am:
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aW + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aX = b + 76
	aY = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[159])))
	au = *(*int32)(unsafe.Add(a, uint32(P)+4))
	df = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[160])))
	if au != df {
		goto aE
	}
	aZ = 24
aF:
	a0 = *(*int32)(unsafe.Add(a, uint32(P+aZ)))
	if a0 == 0 {
		goto R
	}
	di = m.T0[a0].(func(*base.Module, int32, int32, int32, int32) int32)(m, P, aX, -2147483646, 0)
	a = m.M
	e = di
aG:
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto S
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	if e == 0 {
		goto H
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a3 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	F = m.Env.PyObject_VectorcallMethod(m, dl, b+72, int32(-2147483646), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4 < 1073741824 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
w:
	if F == 0 {
		goto H
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = O
	if Q == 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a9 {
		goto x
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ba
	if ba != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if c == 0 {
		goto y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto y
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if d == 0 {
		f = F
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		f = F
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be == 0 {
		cp = F
		goto Q
	}
	f = F
	goto b
R:
	dj = m.Env.PyObject_VectorcallDict(m, P, aX, int32(-2147483646), int32(0))
	a = m.M
	e = dj
	goto aG
aE:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(au)+85)))
	if dg&8 == 0 {
		goto R
	}
	dh = *(*int32)(unsafe.Add(a, uint32(au)+28))
	aZ = dh
	goto aF
aI:
	av = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a6 = av
aK:
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto w
aJ:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto w
	}
	a6 = a5
	goto aK
an:
	dp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+84))
	if -1 < dq {
		goto i
	}
	if -1 < bg {
		goto i
	}
	dr = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if dr&1073741824 == 0 {
		goto i
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if ds&64 == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if aw == 0 {
		goto aL
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if bh < 1 {
		n = k
		o = R
		goto a
	}
	ax = aw + 16
	bi = bh
aM:
	dt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dt == l {
		goto k
	}
	bj = bi + -1
	if bj == 0 {
		n = k
		o = R
		goto a
	}
	ax = ax + 4
	bi = bj
	goto aM
i:
	dv = m.Env.PyErr_GivenExceptionMatches(m, w, l)
	a = m.M
	az = dv
	goto I
aL:
	ay = w
aN:
	if ay == 0 {
		goto aO
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bk != l {
		ay = bk
		goto aN
	}
	goto k
aO:
	du = m.G21
	az = base.B2i32(l == du)
	goto I
ap:
	br = 0
	bs = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if br <= bs {
		bu = bs
		goto aq
	}
	bt = 0
	p = br
	q = bt
	r = g
	s = bt
	I = T
	goto h
aP:
	bM = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[162])))
	aB = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[163])))
	dH = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dG, aB, dH)
	a = m.M
	if G == 0 {
		goto aQ
	}
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bN {
		i = G
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bN + 1
	i = G
T:
	dL = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[164])))
	dM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bR == 0 {
		goto aR
	}
	dN = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, i, bQ)
	a = m.M
	j = dN
aS:
	bS = 144
	if j == 0 {
		n = i
		o = bS
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		goto U
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	dP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dQ = m.G23
	if dP == dQ {
		goto aT
	}
	x = 0
	bZ = -2147483648
	E = j
	b0 = b + 76
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	dR = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[165])))
	if y == 0 {
		b9 = x
		ca = E
		goto aV
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b1 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b1 + 1
aW:
	H = m.Env.PyObject_Vectorcall(m, E, b0, bZ, y)
	a = m.M
	if x == 0 {
		goto z
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b2 {
		goto z
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b3
	if b3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b4 {
		goto V
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b5
	if b5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	b6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b6 {
		goto W
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b7
	if b7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	if H != 0 {
		goto aX
	}
	b8 = 0
	b9 = b8
	ca = b8
aV:
	cb = 0
	p = cb
	q = b9
	r = cb
	s = ca
	I = bS
	goto h
M:
	bF = m.Env.PyThreadState_Get(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if V == 0 {
		goto X
	}
	dE = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if dE == D {
		goto X
	}
	dF = m.Env.PyException_SetTraceback(m, V, D)
	a = m.M
X:
	W = *(*int32)(unsafe.Add(a, uint32(bF)+88))
	*(*int32)(unsafe.Add(a, uint32(bF)+88)) = V
	if W == 0 {
		goto A
	}
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto A
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	if bH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	if U == 0 {
		goto B
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		goto B
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ
	if bJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	if D == 0 {
		goto C
	}
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto C
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	n = X
	o = 143
	goto a
as:
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		goto Y
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	if bB != 0 {
		goto aP
	}
	goto M
aQ:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aY
	}
	dI = m.G18
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bO, dJ)
	a = m.M
	if dK == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bP = Fn11297(m, aB)
	a = m.M
	if bP == 0 {
		goto P
	}
	i = bP
	goto T
aR:
	dO = m.Env.PyObject_GetAttr(m, i, bQ)
	a = m.M
	j = dO
	goto aS
aT:
	aC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bV {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bV + 1
aZ:
	bW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bW {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bW + 1
a0:
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		goto Z
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bY
	if bY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	x = aD
	bZ = 1
	E = aC
	b0 = b + 72
	goto aU
aX:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cc = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cc {
		goto aa
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cd
	if cd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ce = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ce {
		goto ab
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cf
	if cf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ab:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ac:
	ci = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = O
	if Y == 0 {
		goto D
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cj {
		goto D
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ck
	if ck != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	if c == 0 {
		goto E
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto E
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if d == 0 {
		f = H
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		f = H
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	if co != 0 {
		f = H
		goto b
	}
	cp = H
	goto Q
}
