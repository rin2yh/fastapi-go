//go:build !arm64 && !amd64

package p61

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p60"
	"unsafe"
)

func Fn461(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn462(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn326(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn326(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn326(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn2101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, dY, b, dZ, aC, aD, ba, d0, d1, E, ai, d2, d3, d4, aj, bb int32
	var R, bc, aE, S, d5, aF, F, d6, bd, aG, ak, d7, d8, d9, be, bf int32
	var bg, aH, bh, ea, G, c, d, bi, eb, aI, ec, T, bj, bk, ed, ee int32
	var ef, aJ, H, eg, bl, eh, bm, ei, ej, g, bn, bo, ek, el, al, aK int32
	var bp, bq, br, bs, q, h, bt, bu, em, en, r, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, s, bE, bF, bG, bH, bI, aL, bJ, bK, aM, bL, bM int32
	var bN, am, bO, bP, bQ, bR, bS, bT, bU, j, bV, eo, an, I, t, ep int32
	var bW, eq, er, es, et, eu, aN, bX, bY, aO, ev, bZ, aP, b0, ew, ex int32
	var aQ, ao, ey, aR, ez, U, b1, b2, eA, eB, eC, b3, k, eD, b4, eE int32
	var b5, eF, eG, u, aS, ap, b6, b7, eH, eI, l, eJ, eK, eL, eM, eN int32
	var aT, b8, b9, ca, cb, cc, cd, eO, aq, ce, eP, P, eQ, eR, e, V int32
	var cf, cg, ch, eS, aU, eT, W, ci, cj, eU, eV, eW, ck, n, eX, cl int32
	var eY, cm, eZ, e0, i, aV, cn, co, e1, cp, e2, cq, e3, e4, J, e5 int32
	var e6, aW, aX, cr, cs, ct, cu, cv, K, cw, Q, e7, L, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, aY, cH, cI, cJ, cK, cL, e8, aZ, e9 int32
	var X, cM, cN, fa, fb, fc, cO, o, fd, cP, fe, cQ, ff, fg, p, cR int32
	var cS, cT, fh, fi, Y, Z, cU, cV, a0, a1, cW, cX, v, N, ar, as int32
	var cY, cZ, c0, c1, c2, c3, w, aa, ab, at, c4, c5, c6, au, c7, c8 int32
	var c9, av, da, db, dc, aw, dd, de, df, dg, dh, di, dj, dk, dl, f int32
	var O, ac, dm, a2, a3, a4, dn, a5, a6, a7, do, x, y, a8, dp, dq int32
	var dr, ds, dt, du, ad, z, A, B, C, D, ae, dv, ax, dw, dx, dy int32
	var dz, dA, dB, ay, dC, dD, dE, dF, az, dG, dH, aA, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, af, ag, dT, dU, aB, dV, dW, dX, ah int32
	var fj int64
	_, _ = d4, d9
	a9 = 0
	dY = m.G0
	b = dY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	dZ = m.G1
	fj = *(*int64)(unsafe.Add(a, uint32(dZ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fj
	if l3 == a9 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto b
	}
	if aC == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 54765
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 95378
	d7 = m.G10
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, ak+94797, b)
	a = m.M
b:
	dX = m.G1
	Fn1806(m, dX+54738, 266, dX+2056)
	a = m.M
	ah = 0
g:
	m.G0 = b + 80
	return ah
P:
	bi = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[1])))
	aI = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[2])))
	ec = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aI, ec)
	a = m.M
	if T == 0 {
		goto at
	}
	bj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bj {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bj + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	H = T
av:
	eg = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[3])))
	eh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if bm == 0 {
		goto aw
	}
	ei = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, H, bl)
	a = m.M
	g = ei
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	if g == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto Q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	ek = *(*int32)(unsafe.Add(a, uint32(g)+4))
	el = m.G21
	if ek == el {
		goto ay
	}
	q = g
	h = 0
	bt = aE
	bu = -2147483647
az:
	em = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	en = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	if r == 0 {
		goto aA
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bv + 1
aB:
	bw = m.Env.PyObject_Vectorcall(m, q, bt, bu, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	if h == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bz {
		goto R
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bA
	if bA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto S
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bw == bD {
		goto aC
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bE
	if c == bE {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	if bG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if G == 0 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bH {
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bI
	if bI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	aL = 0
	if d == aL {
		f = s
		O = aL
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		f = s
		O = aL
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	aM = 0
	if bK == aM {
		dk = s
		dl = aM
		goto T
	}
	f = s
	O = aM
c:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= ac {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ac + 1
	if ac == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	af = O
	ag = f
aD:
	if af == 0 {
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dT {
		goto n
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dU
	if dU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB == 0 {
		ah = ag
		goto g
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dV {
		ah = ag
		goto g
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dW
	if dW != 0 {
		ah = ag
		goto g
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ah = ag
	goto g
aE:
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bg + 1
aF:
	aH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bh + 1
aG:
	ea = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	G = F
	c = aH
	d = ea
	goto P
aH:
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
o:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	aE = b + 60
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aF = d5
aI:
	F = *(*int32)(unsafe.Add(a, uint32(aF)))
	if F == 0 {
		goto aJ
	}
	d6 = m.G5
	if F != d6 {
		goto aE
	}
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bd != 0 {
		aF = bd
		goto aI
	}
	aG = 0
	G = aG
	c = aG
	d = aG
	goto P
N:
	if l2 != 1 {
		goto as
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bb {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bb + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	R = aj
	goto o
O:
	d0 = m.G1
	d1 = Fn2072(m, l3, l1+l2<<2, b+56, b+52, l2, aC, d0+54765)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if d1 < 0 {
		goto aH
	}
	if l2 != 0 {
		R = E
		goto o
	}
	if E != 0 {
		R = E
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 54765
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 95378
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, ai+94797, b+32)
	a = m.M
	goto b
ar:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ba {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ba + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	goto O
e:
	dv = *(*int32)(unsafe.Add(a, uint32(S)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = G
	if ax == 0 {
		goto p
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dw {
		goto p
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dx
	if dx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
p:
	if c == 0 {
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		goto q
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	if dz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		goto r
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay == 0 {
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dC {
		goto s
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dD
	if dD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	if A == 0 {
		goto t
	}
	dE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dE {
		goto t
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dF
	if dF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if az == 0 {
		goto u
	}
	dG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dG {
		goto u
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dH
	if dH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aA == 0 {
		goto v
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dI {
		goto v
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dJ
	if dJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
v:
	if C == 0 {
		goto w
	}
	dK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dK {
		goto w
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dL
	if dL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if D == 0 {
		goto x
	}
	dM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dM {
		goto x
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dN
	if dN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if B == 0 {
		goto y
	}
	dO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dO {
		goto y
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dP
	if dP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if z == 0 {
		goto z
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dQ {
		goto z
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dR
	if dR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	dS = m.G1
	Fn1806(m, dS+54738, ae, dS+2056)
	a = m.M
	af = ad
	ag = 0
	goto aD
U:
	du = 0
	ad = du
	z = dp
	A = du
	B = dq
	C = dr
	D = ds
	ae = dt
	goto e
a:
	a8 = 0
	dp = x
	dq = a8
	dr = a8
	ds = a8
	dt = y
	goto U
V:
	x = j
	y = 272
	goto a
A:
	do = 0
	dp = a5
	dq = do
	dr = a6
	ds = do
	dt = a7
	goto U
B:
	dn = 0
	ad = e
	z = aq
	A = dn
	B = a2
	C = dn
	D = a3
	ae = a4
	goto e
W:
	dm = 0
	a2 = dm
	a3 = dm
	a4 = 275
	goto B
X:
	x = 0
	y = 277
	goto a
T:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = dk
	O = dl
	goto c
h:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bV = *(*int32)(unsafe.Add(a, uint32(S)+88))
	eo = m.G16
	an = 268
	if bV == j {
		x = j
		y = an
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	t = *(*int32)(unsafe.Add(a, uint32(eo)))
	if I == t {
		goto C
	}
	ep = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(ep)+84))
	if bW&67108864 == 0 {
		goto aM
	}
	eq = Fn2067(m, I, t)
	a = m.M
	aQ = eq
Y:
	if aQ == 0 {
		x = j
		y = an
		goto a
	}
C:
	ao = m.G1
	Fn1806(m, ao+54738, 268, ao+2056)
	a = m.M
	Fn2066(m, S, b+76, b+68, b+72)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[1])))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[5])))
	ez = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, ey, aR, ez)
	a = m.M
	if U == 0 {
		goto aN
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		k = U
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b1 + 1
	k = U
Z:
	eD = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[6])))
	eE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if b5 == 0 {
		goto aO
	}
	eF = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, k, b4)
	a = m.M
	u = eF
aP:
	aS = 272
	if u != 0 {
		goto aQ
	}
	ap = 0
	ad = ap
	z = j
	A = k
	B = ap
	C = ap
	D = ap
	ae = aS
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto h
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto f
at:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto aR
	}
	ed = m.G15
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, bk, ee)
	a = m.M
	if ef == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	aJ = Fn1813(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	if aJ == 0 {
		goto aa
	}
	H = aJ
	goto av
aw:
	ej = m.Env.PyObject_GetAttr(m, H, bl)
	a = m.M
	g = ej
	goto ax
aA:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bQ
	if h == bQ {
		goto D
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		goto D
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bT {
		goto h
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bU
	if bU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto h
d:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bN
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == bN {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bO {
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bP
	if bP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto f
ay:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bp {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bp + 1
aS:
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bq {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bq + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto ab
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	q = al
	h = aK
	bt = b + 56
	bu = 2
	goto az
aC:
	if s == 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
aM:
	er = *(*int32)(unsafe.Add(a, uint32(I)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+84))
	if -1 < es {
		goto i
	}
	if -1 < bW {
		goto i
	}
	et = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if et&1073741824 == 0 {
		goto i
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if eu&64 == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if aN == 0 {
		goto aU
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if bX < 1 {
		x = j
		y = an
		goto a
	}
	bY = bX
	aO = aN + 16
aV:
	ev = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ev == t {
		goto C
	}
	bZ = bY + -1
	if bZ == 0 {
		x = j
		y = an
		goto a
	}
	bY = bZ
	aO = aO + 4
	goto aV
i:
	ex = m.Env.PyErr_GivenExceptionMatches(m, I, t)
	a = m.M
	aQ = ex
	goto Y
aU:
	aP = I
aW:
	if aP == 0 {
		goto aX
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if b0 != t {
		aP = b0
		goto aW
	}
	goto C
aX:
	ew = m.G18
	aQ = base.B2i32(t == ew)
	goto Y
aN:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aY
	}
	eA = m.G15
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, b2, eB)
	a = m.M
	if eC == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	b3 = Fn1813(m, aR)
	a = m.M
	if b3 == 0 {
		goto V
	}
	k = b3
	goto Z
aO:
	eG = m.Env.PyObject_GetAttr(m, k, b4)
	a = m.M
	u = eG
	goto aP
aQ:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b6 {
		goto ac
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[7])))
	l = m.Env.PyObject_RichCompare(m, u, eI, int32(5))
	a = m.M
	if l == 0 {
		a5 = j
		a6 = u
		a7 = aS
		goto A
	}
	eJ = m.G12
	if l == eJ {
		goto ad
	}
	eK = m.G11
	if l == eK {
		goto ad
	}
	eL = m.G5
	if l != eL {
		goto aZ
	}
ad:
	eM = m.G12
	aT = base.B2i32(l == eM)
a0:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto ae
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	ca = 0
	if aT < ca {
		a5 = ca
		a6 = u
		a7 = aS
		goto A
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto af
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	if aT == 0 {
		goto a1
	}
	cd = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eO
	aq = 0
	ce = 273
	eP = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[9])))
	P = Fn1798(m, eP, b+56, 1)
	a = m.M
	if P == aq {
		x = aq
		y = ce
		goto a
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[8])))
	e = Fn1799(m, P, eR)
	a = m.M
	if e == 0 {
		a5 = aq
		a6 = P
		a7 = ce
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
	if V == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cf {
		goto ag
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cg
	if cg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ag:
	ch = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[1])))
	aU = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[2])))
	eT = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eS, aU, eT)
	a = m.M
	if W == 0 {
		goto a2
	}
	ci = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ci {
		n = W
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ci + 1
	n = W
ah:
	eX = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[3])))
	eY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if cm == 0 {
		goto a3
	}
	eZ = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, n, cl)
	a = m.M
	i = eZ
a4:
	aV = 275
	if i != 0 {
		goto a5
	}
	a2 = 0
	a3 = n
	a4 = aV
	goto B
aZ:
	eN = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aT = eN
	goto a0
ai:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at == 0 {
		goto F
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c4 {
		goto F
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c5
	if c5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
F:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c6
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au == c6 {
		goto G
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c7 {
		goto G
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c8
	if c8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
G:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == c9 {
		goto H
	}
	da = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < da {
		goto H
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = db
	if db != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
H:
	dc = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = G
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	if aw == dd {
		goto I
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < de {
		goto I
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = df
	if df != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
I:
	if c == 0 {
		goto J
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto J
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if d == 0 {
		f = aa
		O = ab
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < di {
		f = aa
		O = ab
		goto c
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dj
	if dj != 0 {
		f = aa
		O = ab
		goto c
	}
	dk = aa
	dl = ab
	goto T
a1:
	cL = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[1])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[2])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e8, aZ, e9)
	a = m.M
	if X == 0 {
		goto a6
	}
	cM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cM {
		o = X
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cM + 1
	o = X
aj:
	fd = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[3])))
	fe = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cQ == 0 {
		goto a7
	}
	ff = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, o, cP)
	a = m.M
	p = ff
a8:
	cR = 277
	if p == 0 {
		x = o
		y = cR
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		goto ak
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cT
	if cT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	fh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fi = m.G21
	if fh == fi {
		goto a9
	}
	v = 0
	N = p
	ar = -2147483647
	as = aE
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	cY = 0
	cZ = Fn1802(m, N, as, ar, cY)
	a = m.M
	if v == cY {
		goto L
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c0 {
		goto L
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c1
	if c1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	c2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c2 {
		goto al
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c3
	if c3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
al:
	w = 0
	if cZ == w {
		ad = w
		z = w
		A = w
		B = w
		C = w
		D = w
		ae = cR
		goto e
	}
	aa = cZ
	ab = w
	goto ai
a2:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto ba
	}
	eU = m.G15
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cj, eV)
	a = m.M
	if eW == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	ck = Fn1813(m, aU)
	a = m.M
	if ck == 0 {
		goto W
	}
	n = ck
	goto ah
a3:
	e0 = m.Env.PyObject_GetAttr(m, n, cl)
	a = m.M
	i = e0
	goto a4
a5:
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto am
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = co
	if co != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	e1 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[10])))
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if cq == 0 {
		goto bb
	}
	e3 = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, e, cp)
	a = m.M
	J = e3
bc:
	if J != 0 {
		goto bd
	}
	a2 = i
	a3 = 0
	a4 = aV
	goto B
bb:
	e4 = m.Env.PyObject_GetAttr(m, e, cp)
	a = m.M
	J = e4
	goto bc
bd:
	e5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e6 = m.G21
	if e5 == e6 {
		goto be
	}
	cv = -2147483647
	K = 0
	cw = aE
	Q = i
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	e7 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[11])))
	if L == 0 {
		cH = K
		cI = Q
		cJ = J
		goto bg
	}
	cx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cx {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cx + 1
bh:
	cy = m.Env.PyObject_Vectorcall(m, Q, cw, cv, L)
	a = m.M
	if K == 0 {
		goto M
	}
	cz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cz {
		goto M
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cA
	if cA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	cB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cB {
		goto an
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cC
	if cC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	cD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cD {
		goto ao
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cE
	if cE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ao:
	cF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cF {
		goto ap
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cG
	if cG != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ap:
	if cy != 0 {
		goto bi
	}
	aY = 0
	cH = aY
	cI = aY
	cJ = aY
bg:
	cK = 0
	ad = e
	z = cK
	A = cH
	B = cI
	C = cK
	D = cJ
	ae = aV
	goto e
be:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cr {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cr + 1
bj:
	cs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cs {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cs + 1
bk:
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ct {
		goto aq
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aq:
	cv = 2
	K = aX
	cw = b + 56
	Q = aW
	goto bf
bi:
	aa = cy
	ab = e
	goto ai
a6:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto bl
	}
	fa = m.G15
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, cN, fb)
	a = m.M
	if fc == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cO = Fn1813(m, aZ)
	a = m.M
	if cO == 0 {
		goto X
	}
	o = cO
	goto aj
a7:
	fg = m.Env.PyObject_GetAttr(m, o, cP)
	a = m.M
	p = fg
	goto a8
a9:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cU {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cU + 1
bm:
	cV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cV {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cV + 1
bn:
	a0 = 2
	a1 = b + 56
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cW {
		v = Z
		N = Y
		ar = a0
		as = a1
		goto K
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cX
	if cX != 0 {
		v = Z
		N = Y
		ar = a0
		as = a1
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	v = Z
	N = Y
	ar = a0
	as = a1
	goto K
}
func Fn2118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, dW, b, bj, aO, bk, dX, dY, D, E, s, aP, bl, dZ, d0, d1 int32
	var d2, d3, bm, bn, aQ, d4, d5, d6, d7, ak, t, d8, aR, F, d9, bo int32
	var aS, bp, aT, bq, ea, u, c, d, br, eb, aU, ec, U, bs, bt, ed int32
	var ee, ef, bu, i, eg, bv, eh, bw, ei, ej, l, al, bx, ek, el, V int32
	var W, by, bz, aV, aW, bA, bB, v, am, G, an, bC, w, bD, bE, bF int32
	var bG, em, bH, en, bI, eo, ep, e, bJ, bK, bL, bM, bN, bO, eq, er int32
	var es, et, j, ao, bP, eu, bQ, ev, bR, ew, ex, x, bS, bT, ey, ez int32
	var bU, bV, ap, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, aq, eA, eB, eC, cb, ar, cc, cd, aX, X, eD, H, y, eE int32
	var ce, eF, eG, eH, eI, eJ, aY, cf, aZ, cg, eK, ch, a0, ci, eL, eM int32
	var a1, eN, as, cj, at, ck, cl, eO, cm, eP, cn, au, co, cp, cq, cr int32
	var eQ, cs, eR, ct, cu, cv, av, cw, cx, cy, cz, cA, cB, cC, cD, f int32
	var cE, eS, a2, eT, Y, cF, cG, eU, eV, eW, cH, n, eX, eY, Z, aa int32
	var cI, cJ, a3, a4, cK, cL, aw, ax, z, I, cM, g, cN, cO, cP, cQ int32
	var a5, eZ, e0, ay, e1, cR, e2, cS, e3, e4, az, cT, k, cU, cV, cW int32
	var e5, a6, e6, ab, cX, cY, e7, e8, e9, cZ, o, fa, fb, ac, ad, c0 int32
	var c1, a7, a8, c2, c3, aA, J, aB, A, c4, p, c5, c6, c7, c8, fc int32
	var c9, fd, da, fe, ff, db, dc, fg, a9, fh, ae, dd, de, fi, fj, fk int32
	var df, q, fl, dg, fm, dh, fn, fo, r, di, dj, fp, fq, af, ag, dk int32
	var dl, ba, bb, dm, dn, aC, K, aD, B, do, dp, dq, dr, ds, dt, bc int32
	var bd, du, be, bf, bg, aE, dv, dw, aF, aG, aH, aI, dx, dy, bh, L int32
	var N, O, P, dz, dA, dB, dC, Q, R, ah, S, T, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, h, C, aJ, dL, dM, aK, dN, dO, aL, dP, dQ, aM int32
	var dR, dS, aN, dT, dU, dV, ai, aj int32
	var fr, fs int64
	_, _, _ = d3, d7, eC
	bi = 0
	dW = m.G0
	b = dW - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bj = m.G1
	fr = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fs
	if l3 == bi {
		goto M
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto c
	}
	if aO == 0 {
		goto M
	}
	if l2 != 0 {
		goto N
	}
	bk = 0
	dX = m.G1
	dY = Fn2072(m, l3, l1+l2<<2, b+64, b+80, bk, aO, dX+10634)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dY < bk {
		goto al
	}
	if D != 0 {
		goto am
	}
	aP = b + 64
O:
	bl = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl + 10634
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d0
	d1 = m.G10
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, bl+84514, b+48)
	a = m.M
al:
	if D == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
c:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aM == 0 {
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dR {
		goto j
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dS
	if dS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
j:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aN == 0 {
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dT {
		goto k
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dU
	if dU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
k:
	dV = m.G1
	Fn1806(m, dV+10607, 368, dV+2056)
	a = m.M
	ai = b
	aj = 0
f:
	m.G0 = ai + 96
	return aj
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if aJ == 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dL {
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dM
	if dM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
l:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if aK == 0 {
		goto m
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dN {
		goto m
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dO
	if dO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
m:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if aL == 0 {
		ai = h
		aj = C
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dP {
		ai = h
		aj = C
		goto f
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dQ
	if dQ != 0 {
		ai = h
		aj = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	ai = h
	aj = C
	goto f
n:
	dD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dD {
		goto P
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dE
	if dE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
P:
	if R == 0 {
		goto o
	}
	dF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dF {
		goto o
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dG
	if dG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	if Q == 0 {
		goto p
	}
	dH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dH {
		goto p
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dI
	if dI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	if T == 0 {
		h = b
		C = S
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dJ {
		h = b
		C = S
		goto d
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dK
	if dK != 0 {
		h = b
		C = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	h = b
	C = S
	goto d
b:
	cE = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[1])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[14])))
	eT = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eS, a2, eT)
	a = m.M
	if Y == 0 {
		goto an
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cF {
		n = Y
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cF + 1
	n = Y
Q:
	eX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eY = m.G21
	if eX == eY {
		goto ao
	}
	aw = ak
	ax = -2147483647
	z = 0
	I = n
q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	cM = 0
	g = Fn1802(m, I, aw, ax, cM)
	a = m.M
	if z == cM {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cN {
		goto r
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cO
	if cO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cP {
		goto R
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cQ
	if cQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	if g == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[15])))
	ay = Fn1802(m, e0, b+68, -2147483647, a5)
	a = m.M
	if ay != 0 {
		goto ap
	}
	L = 0
	N = g
	O = 381
	P = a5
e:
	dz = m.G1
	Fn1806(m, dz+10607, O, dz+2056)
	a = m.M
	dA = L
	dB = N
	dC = P
aq:
	Q = dA
	R = dB
	ah = f
	S = 0
	T = dC
	goto n
S:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = cD
	goto b
a:
	X = *(*int32)(unsafe.Add(a, uint32(t)+88))
	eD = m.G16
	if X == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(X)+4))
	y = *(*int32)(unsafe.Add(a, uint32(eD)))
	if H != y {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = 0
	at = X
as:
	ck = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ck {
		goto t
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cl
	if cl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	eO = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < cm {
		goto at
	}
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(eP))) = cm + 1
at:
	cn = *(*int32)(unsafe.Add(a, uint32(t)+92))
	au = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = u
	if au == 0 {
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < co {
		goto u
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cp
	if cp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	if c == 0 {
		goto v
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto v
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	eQ = m.G5
	if d == 0 {
		f = eQ
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	eR = m.G5
	if 1073741823 < cs {
		f = eR
		goto b
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	cu = m.G5
	if ct == 0 {
		cD = cu
		goto S
	}
	f = cu
	goto b
w:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto a
T:
	cc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cc {
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cd
	if cd != 0 {
		goto a
	}
	aX = ar
	goto w
h:
	cb = 0
	Q = cb
	R = b0
	ah = x
	S = s
	T = cb
	goto n
N:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + 10634
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq + 24961
	eA = m.G10
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, aq+94797, b+16)
	a = m.M
	goto c
au:
	ak = b + 68
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	aR = d8
av:
	F = *(*int32)(unsafe.Add(a, uint32(aR)))
	if F == 0 {
		goto aw
	}
	d9 = m.G5
	if F != d9 {
		goto ax
	}
aw:
	bo = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if bo != 0 {
		aR = bo
		goto av
	}
	aS = 0
	u = aS
	c = aS
	d = aS
ay:
	br = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[1])))
	aU = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[2])))
	ec = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aU, ec)
	a = m.M
	if U == 0 {
		goto az
	}
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bs {
		i = U
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bs + 1
	i = U
U:
	eg = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[3])))
	eh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if bw == 0 {
		goto aA
	}
	ei = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, i, bv)
	a = m.M
	l = ei
aB:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 0 {
		goto aC
	}
	if 1073741823 < al {
		goto V
	}
	bx = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	ek = *(*int32)(unsafe.Add(a, uint32(l)+4))
	el = m.G21
	if ek == el {
		goto aD
	}
	v = 0
	am = ak
	G = l
	an = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bC = 0
	w = Fn1802(m, G, am, an, bC)
	a = m.M
	if v == bC {
		goto y
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto y
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bF {
		goto W
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bG
	if bG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	if w == 0 {
		goto a
	}
	em = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[16])))
	en = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bI == 0 {
		goto aE
	}
	eo = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, w, bH)
	a = m.M
	e = eo
aF:
	if e != 0 {
		goto aG
	}
	ar = w
	goto T
M:
	if l2 != 0 {
		goto N
	}
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ + 10634
	d4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d4
	d5 = m.G10
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, aQ+84514, b)
	a = m.M
	goto c
am:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		aP = b + 64 | 4
		goto O
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s != 0 {
		goto au
	}
	aP = b + 64 | 8
	goto O
ax:
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bp + 1
aH:
	aT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bq {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bq + 1
aI:
	ea = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	u = F
	c = aT
	d = ea
	goto ay
az:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aJ
	}
	ed = m.G15
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, bt, ee)
	a = m.M
	if ef == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bu = Fn1813(m, aU)
	a = m.M
	if bu == 0 {
		goto a
	}
	i = bu
	goto U
aA:
	ej = m.Env.PyObject_GetAttr(m, i, bv)
	a = m.M
	l = ej
	goto aB
aK:
	if 1073741823 < ao {
		goto a
	}
	ca = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto a
	}
	aX = e
	goto w
aC:
	if 1073741823 < al {
		goto a
	}
	b9 = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 == 0 {
		aX = i
		goto w
	}
	goto a
aD:
	V = *(*int32)(unsafe.Add(a, uint32(l)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < by {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = by + 1
aL:
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bz {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bz + 1
aM:
	aV = 2
	aW = b + 64
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bA {
		v = W
		am = aW
		G = V
		an = aV
		goto x
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		v = W
		am = aW
		G = V
		an = aV
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	v = W
	am = aW
	G = V
	an = aV
	goto x
aE:
	ep = m.Env.PyObject_GetAttr(m, w, bH)
	a = m.M
	e = ep
	goto aF
aG:
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bJ {
		goto X
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	if bK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+52))
	bN = *(*int32)(unsafe.Add(a, uint32(bL)+56))
	if bN == 0 {
		goto Y
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if bO == 0 {
		goto Y
	}
	eq = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, e, E)
	a = m.M
	j = eq
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		goto aK
	}
	if 1073741823 < ao {
		goto aa
	}
	bP = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	if bP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	eu = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[18])))
	ev = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if bR == 0 {
		goto aN
	}
	ew = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, j, bQ)
	a = m.M
	x = ew
aO:
	if x != 0 {
		goto aP
	}
	ar = j
	goto T
Y:
	if bM == 0 {
		goto aQ
	}
	er = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if er != 0 {
		es = Fn2119(m, e, E)
		a = m.M
		j = es
		goto Z
	}
aQ:
	et = Fn2120(m, e, E)
	a = m.M
	j = et
	goto Z
aN:
	ex = m.Env.PyObject_GetAttr(m, j, bQ)
	a = m.M
	x = ex
	goto aO
aP:
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bS {
		goto ab
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bT
	if bT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	ey = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+87)))
	if ez&16 != 0 {
		goto aR
	}
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bU + 1
aS:
	bV = *(*int32)(unsafe.Add(a, uint32(t)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = u
	if ap == 0 {
		goto z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bW {
		goto z
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bX
	if bX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	if c == 0 {
		goto A
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto A
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	b0 = 0
	if d == b0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto h
aR:
	if c == 0 {
		goto B
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto B
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	if b4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if u == 0 {
		goto C
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b5 {
		goto C
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	if b6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if d == 0 {
		f = x
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		f = x
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		f = x
		goto b
	}
	cD = x
	goto S
g:
	cv = *(*int32)(unsafe.Add(a, uint32(t)+92))
	av = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = u
	if av == 0 {
		goto D
	}
	cw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cw {
		goto D
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cx
	if cx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
D:
	if c == 0 {
		goto E
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto E
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if d == 0 {
		goto F
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto F
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cB
	if cB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	cC = m.G1
	Fn1806(m, cC+10607, 372, cC+2056)
	a = m.M
	h = b
	C = 0
	goto d
ar:
	eE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eE)+84))
	if ce&67108864 == 0 {
		goto aT
	}
	eF = Fn2067(m, H, y)
	a = m.M
	a1 = eF
ac:
	if a1 == 0 {
		goto g
	}
	eN = *(*int32)(unsafe.Add(a, uint32(t)+88))
	as = eN
ad:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = cj
	if as == cj {
		goto t
	}
	at = as
	goto as
aT:
	eG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+84))
	if -1 < eH {
		goto i
	}
	if -1 < ce {
		goto i
	}
	eI = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if eI&1073741824 == 0 {
		goto i
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if eJ&64 == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)+172))
	if aY == 0 {
		goto aU
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if cf < 1 {
		goto g
	}
	aZ = aY + 16
	cg = cf
aV:
	eK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if eK == y {
		as = X
		goto ad
	}
	ch = cg + -1
	if ch == 0 {
		goto g
	}
	aZ = aZ + 4
	cg = ch
	goto aV
i:
	eM = m.Env.PyErr_GivenExceptionMatches(m, H, y)
	a = m.M
	a1 = eM
	goto ac
aU:
	a0 = H
aW:
	if a0 == 0 {
		goto aX
	}
	ci = *(*int32)(unsafe.Add(a, uint32(a0)+128))
	if ci != y {
		a0 = ci
		goto aW
	}
	as = X
	goto ad
aX:
	eL = m.G18
	a1 = base.B2i32(y == eL)
	goto ac
s:
	bh = 0
	L = bh
	N = bh
	O = 380
	P = bh
	goto e
an:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto aY
	}
	eU = m.G15
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cG, eV)
	a = m.M
	if eW == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cH = Fn1813(m, a2)
	a = m.M
	if cH == 0 {
		goto s
	}
	n = cH
	goto Q
ao:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cI {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cI + 1
aZ:
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cJ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cJ + 1
a0:
	a3 = 2
	a4 = b + 64
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		aw = a4
		ax = a3
		z = aa
		I = Z
		goto q
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		aw = a4
		ax = a3
		z = aa
		I = Z
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aw = a4
	ax = a3
	z = aa
	I = Z
	goto q
ap:
	e1 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[19])))
	e2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if cS == 0 {
		goto a1
	}
	e3 = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, s, cR)
	a = m.M
	az = e3
a2:
	if az != 0 {
		goto a3
	}
	cT = 0
	aF = cT
	aG = 381
	aH = ay
	aI = cT
a4:
	dx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dx {
		L = aF
		N = g
		O = aG
		P = aI
		goto e
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dy
	if dy != 0 {
		L = aF
		N = g
		O = aG
		P = aI
		goto e
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	L = aF
	N = g
	O = aG
	P = aI
	goto e
a1:
	e4 = m.Env.PyObject_GetAttr(m, s, cR)
	a = m.M
	az = e4
	goto a2
a3:
	k = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if k != 0 {
		goto a5
	}
	be = 381
	bf = ay
	bg = 0
	aE = az
a6:
	dv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dv {
		goto ae
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dw
	if dw != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ae:
	if bf == 0 {
		L = k
		N = g
		O = be
		P = bg
		goto e
	}
	aF = k
	aG = be
	aH = bf
	aI = bg
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ay
	cU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cU {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cU + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = E
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cV {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cV + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = f
	cW = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[1])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[20])))
	e6 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, e5, a6, e6)
	a = m.M
	if ab == 0 {
		goto a9
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cX {
		o = ab
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cX + 1
	o = ab
af:
	fa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fb = m.G21
	if fa == fb {
		goto ba
	}
	aA = ak
	J = o
	aB = -2147483647
	A = 0
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	c4 = 0
	p = Fn1802(m, J, aA, aB, c4)
	a = m.M
	if A == c4 {
		goto H
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c5 {
		goto H
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c6
	if c6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	c7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c7 {
		goto ag
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c8
	if c8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	if p == 0 {
		goto I
	}
	fc = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[21])))
	fd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fd)+76))
	if da == 0 {
		goto bb
	}
	fe = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, p, c9, g)
	a = m.M
	db = fe
bc:
	if 0 <= db {
		goto bd
	}
	bc = 385
	bd = p
ah:
	du = m.G1
	Fn1806(m, du+10607, bc, du+2056)
	a = m.M
	dA = k
	dB = g
	dC = bd
	goto aq
I:
	bc = 384
	bd = 0
	goto ah
a9:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto be
	}
	e7 = m.G15
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, cY, e8)
	a = m.M
	if e9 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cZ = Fn1813(m, a6)
	a = m.M
	if cZ == 0 {
		goto I
	}
	o = cZ
	goto af
ba:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = c0 + 1
bf:
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c1 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c1 + 1
bg:
	a7 = 2
	a8 = b + 64
	c2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c2 {
		aA = a8
		J = ac
		aB = a7
		A = ad
		goto G
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c3
	if c3 != 0 {
		aA = a8
		J = ac
		aB = a7
		A = ad
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aA = a8
	J = ac
	aB = a7
	A = ad
	goto G
bb:
	ff = m.Env.PyObject_SetAttr(m, p, c9, g)
	a = m.M
	db = ff
	goto bc
bd:
	dc = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[1])))
	a9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[22])))
	fh = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fg, a9, fh)
	a = m.M
	if ae == 0 {
		goto bh
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dd {
		q = ae
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dd + 1
	q = ae
ai:
	fl = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[23])))
	fm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if dh == 0 {
		goto bi
	}
	fn = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, q, dg)
	a = m.M
	r = fn
bj:
	if r != 0 {
		goto bk
	}
	be = 386
	bf = 0
	bg = p
	aE = q
	goto a6
J:
	bc = 386
	bd = p
	goto ah
bh:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto bl
	}
	fi = m.G15
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, de, fj)
	a = m.M
	if fk == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	df = Fn1813(m, a9)
	a = m.M
	if df == 0 {
		goto J
	}
	q = df
	goto ai
bi:
	fo = m.Env.PyObject_GetAttr(m, q, dg)
	a = m.M
	r = fo
	goto bj
bk:
	di = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < di {
		goto aj
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dj
	if dj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	fp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fq = m.G21
	if fp == fq {
		goto bm
	}
	aC = ak
	K = r
	aD = -2147483646
	B = 0
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	do = 0
	dp = Fn1802(m, K, aC, aD, do)
	a = m.M
	if B == do {
		goto L
	}
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dq {
		goto L
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dr
	if dr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ds {
		goto ak
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	if dp != 0 {
		Q = k
		R = g
		ah = f
		S = dp
		T = p
		goto n
	}
	goto J
bm:
	af = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dk {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dk + 1
bn:
	dl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dl {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dl + 1
bo:
	ba = 3
	bb = b + 64
	dm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dm {
		aC = bb
		K = af
		aD = ba
		B = ag
		goto K
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dn
	if dn != 0 {
		aC = bb
		K = af
		aD = ba
		B = ag
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aC = bb
	K = af
	aD = ba
	B = ag
	goto K
}
func Fn2182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bD, eu, b, c, ev, ew, bE, ex, ey, ez, bF, eA, a7, eB, W, bG int32
	var bH, eC, eD, eE, bI, u, v, K, X, bJ, Y, eF, bK, eG, eH, eI int32
	var eJ, eK, bL, o, eL, bM, a8, eM, bN, eN, eO, s, bO, bP, eP, bQ int32
	var eQ, bR, eR, eS, L, bS, bT, eT, eU, a9, ba, bU, bV, bW, bX, bY int32
	var Z, N, bZ, b0, O, b1, b2, b3, b4, b5, b6, b7, eV, eW, b8, b9 int32
	var ca, cb, aJ, bb, cc, eX, cd, ce, P, eY, eZ, cf, cg, ch, ci, w int32
	var cj, ck, e0, aa, e1, e2, e3, e4, e5, p, cl, cm, e6, e7, bc, ab int32
	var aK, cn, co, cp, bd, e8, e9, q, cq, cr, fa, fb, fc, fd, cs, ct int32
	var be, cu, cv, cw, aL, fe, ff, cx, fg, bf, fh, ac, cy, cz, fi, fj int32
	var fk, cA, cB, fl, bg, fm, ad, cC, cD, fn, fo, fp, cE, r, bh, fq int32
	var ae, aM, fr, fs, bi, bj, cF, cG, cH, cI, af, Q, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, ag, cW, ft, bk, fu, ah, cX int32
	var cY, fv, fw, fx, cZ, t, fy, fz, bl, bm, c0, c1, c2, c3, c4, ai int32
	var R, c5, fA, fB, c6, n, c7, c8, c9, da, fC, bn, fD, db, dc, dd int32
	var de, fE, fF, fG, fH, fI, df, fJ, aN, bo, dg, aO, dh, f, g, d int32
	var bp, D, S, aj, di, dj, dk, fK, aP, dl, dm, dn, fL, fM, do, dp int32
	var aQ, dq, fN, bq, aR, dr, fO, ds, br, dt, du, ak, fP, dv, fQ, fR int32
	var fS, fT, fU, dw, al, fV, fW, fX, fY, dx, dy, fZ, f0, f1, aS, dz int32
	var aT, dA, bs, dB, dC, dD, dE, bt, am, an, ao, dF, dG, h, dH, dI int32
	var f2, f3, aU, E, dJ, f4, T, f5, ap, f6, f7, dK, dL, bu, dM, dN int32
	var dO, aq, ar, as, at, aV, dP, dQ, aW, dR, dS, aX, dT, dU, f8, f9 int32
	var ga, bv, bw, aY, dV, dW, gb, gc, gd, ge, gf, au, dX, av, aw, ax int32
	var ay, az, aA, aB, dY, dZ, aZ, U, d0, d1, gg, d2, bx, a0, d3, d4 int32
	var aC, aD, aE, aF, aG, aH, aI, d5, i, j, k, l, d6, d7, V, d8 int32
	var d9, ea, eb, ec, ed, ee, x, y, z, A, B, C, by, bz, bA, bB int32
	var ef, a1, a2, a3, a4, a5, a6, eg, eh, F, G, H, I, J, ei, ej int32
	var ek, el, em, en, eo, ep, e, gh, eq, bC, gi, er, es int32
	var et int64
	_, _, _, _, _, _ = eY, e9, fI, fY, f1, gf
	bD = 0
	eu = m.G0
	b = eu - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ev {
	case 0:
		goto al
	case 1:
		goto am
	default:
		er = b
		es = bD
	}
an:
	m.G0 = er + 80
	return es
B:
	gi = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	er = bC
	es = gi
	goto an
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1817(m, l0)
	a = m.M
	bC = b
	goto B
a:
	gh = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gh == 0 {
		goto c
	}
	Fn2095(m, 0)
	a = m.M
	eq = m.G1
	Fn1806(m, eq+46211, e, eq+2056)
	a = m.M
	goto c
f:
	if H == 0 {
		goto i
	}
	ei = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ei {
		goto i
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ej
	if ej != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	if J == 0 {
		goto j
	}
	ek = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ek {
		goto j
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = el
	if el != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	if F == 0 {
		goto k
	}
	em = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < em {
		goto k
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = en
	if en != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	if I == 0 {
		e = G
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eo {
		e = G
		goto a
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ep
	if ep != 0 {
		e = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = G
	goto a
C:
	eg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eg {
		F = a1
		G = a2
		H = a4
		I = a5
		J = a6
		goto f
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eh
	if eh != 0 {
		F = a1
		G = a2
		H = a4
		I = a5
		J = a6
		goto f
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	F = a1
	G = a2
	H = a4
	I = a5
	J = a6
	goto f
l:
	ef = 0
	a1 = ef
	a2 = by
	a3 = bz
	a4 = bA
	a5 = ef
	a6 = bB
	goto C
d:
	if z == 0 {
		F = x
		G = y
		H = A
		I = B
		J = C
		goto f
	}
	a1 = x
	a2 = y
	a3 = z
	a4 = A
	a5 = B
	a6 = C
	goto C
D:
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	x = ed
	y = d9
	z = ea
	A = eb
	B = ec
	C = ee
	goto d
ao:
	d7 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d7
	V = 0
	if d7 != 0 {
		x = V
		y = aG
		z = aH
		A = aI
		B = V
		C = V
		goto d
	}
	d8 = aF
	d9 = aG
	ea = aH
	eb = aI
	ec = V
	ed = V
	ee = V
	goto D
b:
	d6 = 0
	x = d6
	y = i
	z = j
	A = k
	B = l
	C = d6
	goto d
m:
	d5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if d5 <= 1073741823 {
		goto ao
	}
	i = aG
	j = aH
	k = aI
	l = 0
	goto b
e:
	aF = aC
	aG = aD
	aH = aE
	aI = 0
	goto m
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	if a0 == 0 {
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d3 {
		goto c
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d4
	if d4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto c
o:
	d2 = 0
	by = 1296
	bz = ag
	bA = d2
	bB = d2
	goto l
g:
	m.Env.PyErr_Clear(m)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto E
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	Fn1763(m, gg)
	a = m.M
	goto c
p:
	dY = *(*int32)(unsafe.Add(a, uint32(av)))
	if dY <= 1073741823 {
		goto ap
	}
	x = aB
	y = aw
	z = ax
	A = ay
	B = az
	C = aA
	goto d
F:
	d = l2
	bp = dh
G:
	switch bp {
	case 0:
		goto aq
	default:
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fL = m.G31
	if dn == fL {
		goto ar
	}
	fM = m.G30
	if dn != fM {
		goto as
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if do != 3 {
		al = do
		goto H
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dq {
		bq = dp
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dq + 1
	fN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = fN
at:
	aR = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dr {
		ds = bq
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dr + 1
	fO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ds = fO
au:
	br = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(br)))
	if dt <= 1073741823 {
		dC = aQ
		dD = dt
		dE = aR
		bt = br
		goto I
	}
	am = aQ
	an = aR
	ao = br
J:
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dF {
		aq = d
		ar = am
		as = an
		at = ao
		goto h
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dG
	if dG == 0 {
		bu = d
		dM = am
		dN = an
		dO = ao
		goto K
	}
	aq = d
	ar = am
	as = an
	at = ao
h:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	if aV == 0 {
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dP {
		goto q
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dQ
	if dQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
q:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	if aW == 0 {
		goto r
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dR {
		goto r
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dS
	if dS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
r:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	if aX == 0 {
		goto s
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dT {
		goto s
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dU
	if dU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ga = m.Env.PyDict_SetItem(m, f, f8, f9)
	a = m.M
	if ga == 0 {
		goto av
	}
	i = 1295
	j = f
	k = g
	l = 0
	goto b
t:
	eL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[24])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if bN == 0 {
		goto aw
	}
	eN = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, a8, bM)
	a = m.M
	s = eN
ax:
	bO = 1288
	bP = 0
	if s != 0 {
		goto ay
	}
	by = bO
	bz = o
	bA = 0
	bB = bP
	goto l
am:
	u = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	if l2 != 0 {
		goto az
	}
	K = 0
	X = 1296
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bJ == K {
		i = X
		j = v
		k = u
		l = K
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if Y == 0 {
		i = X
		j = v
		k = u
		l = K
		goto b
	}
	eF = m.G52
	bK = *(*int32)(unsafe.Add(a, uint32(eF)))
	if Y == bK {
		aZ = v
		U = u
		goto g
	}
	eG = m.G25
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.G26
	if Y == eH {
		i = X
		j = v
		k = u
		l = K
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	if Y == eJ {
		i = X
		j = v
		k = u
		l = K
		goto b
	}
	eK = Fn1841(m, Y, bK)
	a = m.M
	if eK == 0 {
		i = X
		j = v
		k = u
		l = K
		goto b
	}
	aZ = v
	U = u
	goto g
al:
	ew = m.G5
	if l2 == ew {
		goto aA
	}
	bE = 1283
	if l2 == 0 {
		e = bE
		goto a
	}
	ex = m.G1
	ey = m.G10
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	m.Env.PyErr_SetString(m, ez, ex+56311)
	a = m.M
	e = bE
	goto a
aA:
	bF = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	a7 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[25])))
	eB = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eA, a7, eB)
	a = m.M
	if W == 0 {
		goto aB
	}
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		o = W
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bG + 1
	o = W
	goto t
aB:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto L
	}
	eC = m.G15
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bH, eD)
	a = m.M
	if eE != 0 {
		goto aC
	}
	e = 1288
	goto a
L:
	bI = Fn1813(m, a7)
	a = m.M
	if bI != 0 {
		o = bI
		goto t
	}
	e = 1288
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
az:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bL {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bL + 1
aD:
	dh = 1
	f = v
	g = u
	goto F
aw:
	eO = m.Env.PyObject_GetAttr(m, a8, bM)
	a = m.M
	s = eO
	goto ax
ay:
	eP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[18])))
	eQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if bR == 0 {
		goto aE
	}
	eR = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, s, bQ)
	a = m.M
	L = eR
aF:
	if L == 0 {
		by = bO
		bz = o
		bA = s
		bB = bP
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	eT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eU = m.G21
	if eT == eU {
		goto aG
	}
	bY = b + 68
	Z = o
	N = 0
	bZ = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	b0 = 0
	O = Fn1802(m, Z, bY, bZ, b0)
	a = m.M
	if N == b0 {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		goto N
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b4
	if b4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		goto O
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6
	if b6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
O:
	if O != 0 {
		goto aI
	}
	e = 1288
	goto a
aE:
	eS = m.Env.PyObject_GetAttr(m, s, bQ)
	a = m.M
	L = eS
	goto aF
aG:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bU {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bU + 1
aJ:
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
aK:
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	bY = b + 64
	Z = a9
	N = ba
	bZ = 2
	goto aH
aI:
	b7 = 0
	eV = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	b8 = m.Env.PySequence_Contains(m, O, eW)
	a = m.M
	if !(b7 <= b8) {
		aC = O
		aD = 1288
		aE = b7
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	if b8 != 1 {
		goto R
	}
	cb = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[26])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[27])))
	if cc < 1 {
		goto S
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if eX != 20 {
		goto S
	}
	cd = m.G1
	ce = cc + -1
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[27]))) = ce
	P = *(*int32)(unsafe.Add(a, uint32(cd+826084+ce<<2)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 0
	et = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(P))) = et
	eY = m.Env.PyObject_Init(m, P, aJ)
	a = m.M
	m.Env.PyObject_GC_Track(m, P)
	a = m.M
	w = P
aL:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bb
	ck = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ck {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = ck + 1
aN:
	e0 = m.G2
	aa = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[29])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[30])))
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[31])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[32])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[33])))
	p = Fn2089(m, e1, e0+937, e2, w, e3, e4, e5)
	a = m.M
	if p == 0 {
		ab = w
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cl {
		goto T
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cm
	if cm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+60)))
	e7 = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+60)) = uint8(e7)
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	if e6 == bc {
		goto aO
	}
	Fn1823(m, p)
	a = m.M
	aC = p
	aD = 1289
	aE = bc
	goto e
U:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cV
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag != 0 {
		goto aP
	}
	e = 1294
	goto a
aQ:
	cT = 0
	cU = m.Env.PyList_New(m, cT)
	a = m.M
	if cU == cT {
		e = aL
		goto a
	}
	cV = cU
	goto U
aR:
	cB = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[1])))
	bg = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[34])))
	fm = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fl, bg, fm)
	a = m.M
	if ad == 0 {
		goto aS
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cC {
		r = ad
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC + 1
	r = ad
V:
	bh = 0
	fq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ae = Fn2111(m, fq, bh, bh)
	a = m.M
	if ae != 0 {
		goto aT
	}
	aM = 0
	av = r
	aw = 1293
	ax = aM
	ay = aM
	az = bh
	aA = aM
	aB = aM
	goto p
aU:
	cx = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[1])))
	bf = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[35])))
	fh = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fg, bf, fh)
	a = m.M
	if ac == 0 {
		goto aV
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		bx = ac
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cy + 1
	bx = ac
	goto n
R:
	aL = 1293
	fe = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ff = m.Env.PyObject_Size(m, fe)
	a = m.M
	switch ff + 1 {
	case 0:
		e = aL
		goto a
	default:
		goto aQ
	case 2:
		goto aR
	}
aO:
	bd = 0
	e8 = m.G5
	e9 = Fn1826(m, p, e8, b+64, bd)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(p)+60)) = uint8(bd)
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q != 0 {
		goto aW
	}
	aC = p
	aD = 1289
	aE = bd
	goto e
v:
	aK = 1289
	cn = m.G1
	Fn1806(m, cn+30782, aK, cn+2056)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < co {
		e = aK
		goto a
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cp
	if cp != 0 {
		e = aK
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	e = aK
	goto a
S:
	eZ = *(*int32)(unsafe.Add(a, uint32(aJ)+152))
	cf = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, aJ, 0)
	a = m.M
	if cf != 0 {
		w = cf
		goto aL
	}
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		ab = cg
		goto v
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch + 1
	ab = ci
	goto v
aW:
	cq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cq {
		goto W
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cr
	if cr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	fa = m.G12
	if q == fa {
		goto X
	}
	fb = m.G11
	if q == fb {
		goto X
	}
	fc = m.G5
	if q != fc {
		goto aX
	}
X:
	fd = m.G12
	cu = base.B2i32(q == fd)
aY:
	cv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cv {
		goto Y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	if cw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	if cu == 0 {
		goto aU
	}
	goto R
aX:
	cs = 0
	ct = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cs <= ct {
		cu = ct
		goto aY
	}
	be = 0
	x = be
	y = 1289
	z = q
	A = be
	B = cs
	C = be
	goto d
aV:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto Z
	}
	fi = m.G15
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, cz, fj)
	a = m.M
	if fk != 0 {
		goto aZ
	}
	e = 1291
	goto a
Z:
	cA = Fn1813(m, bf)
	a = m.M
	if cA != 0 {
		bx = cA
		goto n
	}
	e = 1291
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aS:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto a0
	}
	fn = m.G15
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, cD, fo)
	a = m.M
	if fp == 0 {
		e = aL
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	cE = Fn1813(m, bg)
	a = m.M
	if cE == 0 {
		e = aL
		goto a
	}
	r = cE
	goto V
aT:
	fr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fs = m.G21
	if fr == fs {
		goto a1
	}
	af = r
	Q = 0
	cJ = b + 68
	cK = -2147483647
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	cL = 0
	cM = Fn1802(m, af, cJ, cK, cL)
	a = m.M
	if Q == cL {
		goto w
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cN {
		goto w
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cO
	if cO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	cP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aa:
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cR {
		goto ab
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cS
	if cS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ab:
	if cM != 0 {
		cV = cM
		goto U
	}
	e = 1293
	goto a
a1:
	bi = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cF {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cF + 1
a3:
	cG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cG {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cG + 1
a4:
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cH {
		goto ac
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cI
	if cI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	af = bi
	Q = bj
	cJ = b + 64
	cK = 2
	goto a2
aP:
	cW = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[1])))
	bk = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[36])))
	fu = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, ft, bk, fu)
	a = m.M
	if ah == 0 {
		goto a5
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cX {
		t = ah
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cX + 1
	t = ah
ad:
	fy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fz = m.G21
	if fy == fz {
		goto a6
	}
	c4 = b + 68
	ai = t
	R = 0
	c5 = -2147483646
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	fA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fB
	c6 = 0
	n = Fn1802(m, ai, c4, c5, c6)
	a = m.M
	if R == c6 {
		goto x
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c7 {
		goto x
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c8
	if c8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c9 {
		goto ae
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = da
	if da != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	if n == 0 {
		goto o
	}
	fC = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[37])))
	if bn != fD {
		goto a8
	}
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	if db <= 1073741823 {
		goto a9
	}
	aO = n
y:
	dh = 0
	f = ag
	g = aO
	goto F
a5:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto ba
	}
	fv = m.G15
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cY, fw)
	a = m.M
	if fx == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cZ = Fn1813(m, bk)
	a = m.M
	if cZ == 0 {
		goto o
	}
	t = cZ
	goto ad
a6:
	bl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c0 + 1
bb:
	c1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c1 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c1 + 1
bc:
	c2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c2 {
		goto af
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c3
	if c3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	c4 = b + 64
	ai = bl
	R = bm
	c5 = 3
	goto a7
ag:
	if 1073741823 < bo {
		aO = aN
		goto y
	}
	dg = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dg
	if dg != 0 {
		aO = aN
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aO = aN
	goto y
a8:
	dd = *(*int32)(unsafe.Add(a, uint32(bn)+40))
	if dd == 0 {
		goto bd
	}
	de = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if de != 0 {
		goto be
	}
bd:
	fE = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fE
	fF = m.G1
	fG = m.G10
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, fF+24824, b+48)
	a = m.M
	aC = n
	aD = 1296
	aE = ag
	goto e
a9:
	dc = db + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dc
	aN = n
	bo = dc
	goto ag
be:
	df = m.T0[de].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if df == 0 {
		aC = n
		aD = 1296
		aE = ag
		goto e
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = df
	bo = fJ
	goto ag
z:
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dV {
		goto ah
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dW
	if dW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	gb = Fn2077(m)
	a = m.M
	if gb != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv
	gc = m.G1
	gd = m.G24
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, gc+48057, b+32)
	a = m.M
bf:
	au = 0
	dX = 1296
	if E == au {
		x = au
		y = dX
		z = f
		A = g
		B = au
		C = aY
		goto d
	}
	av = E
	aw = dX
	ax = f
	ay = g
	az = au
	aA = aY
	aB = au
	goto p
bg:
	d = fK
	bp = 1
	goto G
K:
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	aq = bu
	ar = dM
	as = dN
	at = dO
	goto h
bh:
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dH {
		goto ai
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dI
	if dI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(f3)+112))
	E = m.T0[aU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if E != 0 {
		goto bi
	}
	dJ = 0
	bv = f2 + 24961
	bw = dJ
	aY = dJ
	goto z
aj:
	aF = d
	aG = 1296
	aH = f
	aI = g
	goto m
as:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto bh
	}
	goto aj
I:
	*(*int32)(unsafe.Add(a, uint32(bt))) = dD + 1
	am = dC
	an = dE
	ao = bt
	goto J
bj:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dz {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dz + 1
bk:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dA {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dA + 1
bl:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741824 <= dB {
		am = aS
		an = aT
		ao = bs
		goto J
	}
	dC = aS
	dD = dB
	dE = aT
	bt = bs
	goto I
H:
	if al < 4 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	fV = m.G1
	fW = m.G24
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, fV+94881, b)
	a = m.M
	goto aj
ar:
	dw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dw == 3 {
		goto bj
	}
	al = dw
	goto H
bn:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if du == 0 {
		i = S
		j = f
		k = g
		l = D
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if ak == 0 {
		i = S
		j = f
		k = g
		l = D
		goto b
	}
	fP = m.G52
	dv = *(*int32)(unsafe.Add(a, uint32(fP)))
	if ak == dv {
		aZ = f
		U = g
		goto g
	}
	fQ = m.G25
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.G26
	if ak == fR {
		i = S
		j = f
		k = g
		l = D
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	if ak == fT {
		i = S
		j = f
		k = g
		l = D
		goto b
	}
	fU = Fn1841(m, ak, dv)
	a = m.M
	if fU == 0 {
		i = S
		j = f
		k = g
		l = D
		goto b
	}
	aZ = f
	U = g
	goto g
aq:
	D = 0
	S = 1296
	aj = Fn2184(m, g)
	a = m.M
	if aj == D {
		i = S
		j = f
		k = g
		l = D
		goto b
	}
	di = Fn2140(m, l0, aj, b+76)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dj {
		goto ak
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dk
	if dk != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ak:
	if di == 1 {
		goto bo
	}
	if di != 0 {
		goto bn
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto bg
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aP == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dl {
		goto A
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dm
	if dm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bC = b
	goto B
bm:
	if al < 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	dx = m.G1
	if al == 1 {
		goto bq
	}
	dy = 24961
br:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dx + dy
	fZ = m.G24
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, dx+48057, b+16)
	a = m.M
bp:
	aF = d
	aG = 1296
	aH = f
	aI = g
	goto m
bq:
	dy = 95378
	goto br
bi:
	f4 = m.G1
	T = m.T0[aU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if T == 0 {
		bv = f4 + 95378
		bw = 1
		aY = 0
		goto z
	}
	f5 = m.G1
	ap = m.T0[aU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ap == 0 {
		bv = f5 + 24961
		bw = 2
		aY = T
		goto z
	}
	f6 = m.T0[aU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	f7 = Fn2080(m, f6, 3)
	a = m.M
	if !(0 <= f7) {
		av = E
		aw = 1296
		ax = f
		ay = g
		az = h
		aA = T
		aB = ap
		goto p
	}
	dK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dK {
		aq = d
		ar = E
		as = T
		at = ap
		goto h
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dL
	if dL != 0 {
		aq = h
		ar = E
		as = T
		at = ap
		goto h
	}
	bu = h
	dM = E
	dN = T
	dO = ap
	goto K
av:
	d = aq
	bp = 0
	goto G
ap:
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dZ
	if dZ != 0 {
		x = aB
		y = aw
		z = ax
		A = ay
		B = az
		C = aA
		goto d
	}
	d8 = av
	d9 = aw
	ea = ax
	eb = ay
	ec = az
	ed = aB
	ee = aA
	goto D
}
func Fn3087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, ci, b, cj, c, v, w, ay, ck, cl, cm, x, az, cn, y, aA int32
	var co, cp, aB, cq, cr, cs, ct, z, aC, cu, A, aD, cv, B, aE, cw int32
	var C, aF, cx, D, aG, cy, E, aH, cz, F, aI, cA, cB, aJ, cC, cD int32
	var cE, cF, aK, cG, cH, cI, cJ, aL, cK, cL, cM, cN, aM, cO, cP, cQ int32
	var cR, aN, cS, cT, cU, cV, aO, cW, cX, cY, cZ, aP, c0, c1, c2, c3 int32
	var aQ, c4, c5, c6, G, aR, c7, H, aS, c8, I, aT, c9, J, aU, da int32
	var K, aV, db, L, aW, dc, N, aX, dd, O, aY, de, P, aZ, df, Q int32
	var a0, dg, R, a1, dh, di, a2, dj, dk, dl, S, a3, dm, dn, a4, do int32
	var dp, a5, o, a6, T, a7, U, a8, V, a9, W, dq, X, ba, dr, ds int32
	var bb, dt, du, dv, dw, Y, bc, dx, Z, bd, dy, aa, be, dz, ab, bf int32
	var dA, ac, bg, dB, ad, bh, dC, ae, bi, dD, dE, bj, dF, dG, dH, dI int32
	var bk, dJ, dK, dL, dM, bl, dN, dO, dP, dQ, bm, dR, dS, dT, dU, bn int32
	var dV, dW, dX, dY, bo, dZ, d0, d1, d2, bp, d3, d4, d5, d6, bq, d7 int32
	var d8, d9, af, br, ea, ag, bs, eb, ah, bt, ec, ai, bu, ed, aj, bv int32
	var ee, ak, bw, ef, al, bx, eg, am, by, eh, an, bz, ei, ao, bA, ej int32
	var ap, bB, ek, el, bC, em, en, eo, aq, bD, ep, eq, bE, er, es, bF int32
	var p, bG, i, et, bH, bI, eu, ev, ew, ar, q, bJ, bK, bL, bM, j int32
	var as, bN, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, at, e4, k, bO, bP, e5, e6, e7, bQ, e, e8, bR, e9 int32
	var bS, fa, fb, g, r, bT, fc, fd, l, n, bU, bV, au, av, bW, bX int32
	var f, d, s, t, fe, h, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, aw, u, ce, cf, cg, ch int32
	_ = ew
	ax = 0
	ci = m.G0
	b = ci - 320
	m.G0 = b
	base.MemoryFill(m, b+32, ax, int32(132))
	cj = m.G1
	base.MemoryCopy(m, b+176, cj+679344, int32(136))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ax {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto k
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 5144
	et = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = et
	if -1 < l2 {
		goto u
	}
	bH = i + 7675
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	if -1 < l2 {
		goto w
	}
	bI = i + 24961
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	eu = m.G10
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, i+94797, b)
	a = m.M
k:
	ar = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+32+ar)))
	if q == 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bK
	if bK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c:
	bL = ar + 4
	if bL != 132 {
		ar = bL
		goto y
	}
	bM = m.G1
	Fn3024(m, bM+5120, 1386, bM+1802)
	a = m.M
	ch = 0
z:
	m.G0 = b + 320
	return ch
d:
	bN = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e3 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[39])))
	at = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[40])))
	e4 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, e3, at, e4)
	a = m.M
	if k == 0 {
		goto A
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bO + 1
	e = k
m:
	e8 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[41])))
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if bS == 0 {
		goto B
	}
	fa = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, e, bR)
	a = m.M
	g = fa
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto D
	}
	if 1073741823 < r {
		goto n
	}
	bT = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	fc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fd = m.G21
	if fc == fd {
		goto E
	}
	f = g
	d = 0
	s = b + 176 | 4
	t = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	fe = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[42])))
	if h == 0 {
		goto F
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bY + 1
G:
	bZ = m.Env.PyObject_Vectorcall(m, f, s, t, h)
	a = m.M
	if d == 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto f
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b2 {
		goto o
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b3
	if b3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto p
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bZ == 0 {
		goto a
	}
	cd = bZ
H:
	aw = 0
I:
	u = *(*int32)(unsafe.Add(a, uint32(b+32+aw)))
	if u == 0 {
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto g
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	cg = aw + 4
	if cg != 132 {
		aw = cg
		goto I
	}
	ch = cd
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	as = j
	goto d
j:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto t
	}
l:
	ck = m.G1
	cl = Fn3079(m, l3, l1+l2<<2, b+176, b+32, l2, v, ck+5144)
	a = m.M
	if cl < 0 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cm != 0 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
L:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cn != 0 {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aA + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
N:
	co = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if co != 0 {
		goto P
	}
	cp = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aB {
		goto Q
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aB + 1
Q:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cr
P:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cs != 0 {
		goto R
	}
	ct = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[38])))
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aC + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
R:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cu != 0 {
		goto T
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aD + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
T:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cv != 0 {
		goto V
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aE + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
V:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cw != 0 {
		goto X
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aF + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
X:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cx != 0 {
		goto Z
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aG + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
Z:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cy != 0 {
		goto ab
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
ab:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cz != 0 {
		goto ad
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aI + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cA != 0 {
		goto af
	}
	cB = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aJ {
		goto ag
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aJ + 1
ag:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
af:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cE != 0 {
		goto ah
	}
	cF = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aK {
		goto ai
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aK + 1
ai:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cH
ah:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cI != 0 {
		goto aj
	}
	cJ = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aL {
		goto ak
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aL + 1
ak:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cL
aj:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cM != 0 {
		goto al
	}
	cN = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aM {
		goto am
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aM + 1
am:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cP
al:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cQ != 0 {
		goto an
	}
	cR = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aN {
		goto ao
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = aN + 1
ao:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cT
an:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cU != 0 {
		goto ap
	}
	cV = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < aO {
		goto aq
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = aO + 1
aq:
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cX
ap:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cY != 0 {
		goto ar
	}
	cZ = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aP {
		goto as
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = aP + 1
as:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c1
ar:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c2 != 0 {
		goto at
	}
	c3 = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aQ {
		goto au
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = aQ + 1
au:
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
at:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c6 != 0 {
		goto av
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aR + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
av:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c7 != 0 {
		goto ax
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aS + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
ax:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c8 != 0 {
		goto az
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aT {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aT + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
az:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c9 != 0 {
		goto aB
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aU + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
aB:
	da = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if da != 0 {
		goto aD
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aV {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
aD:
	db = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if db != 0 {
		goto aF
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aW + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
aF:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dc != 0 {
		goto aH
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aX + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
aH:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dd != 0 {
		goto aJ
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aY + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
aJ:
	de = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if de != 0 {
		goto aL
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aZ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aZ + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
aL:
	df = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if df != 0 {
		goto aN
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+76))
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a0 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
aN:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dg != 0 {
		goto aP
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+80))
	a1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a1 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a1 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
aP:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dh != 0 {
		goto aR
	}
	di = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < a2 {
		goto aS
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = a2 + 1
aS:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dk
aR:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dl != 0 {
		goto aT
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a3 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
aT:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dm != 0 {
		goto aV
	}
	dn = m.G12
	a4 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < a4 {
		goto aW
	}
	do = m.G12
	*(*int32)(unsafe.Add(a, uint32(do))) = a4 + 1
aW:
	dp = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dp
aV:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a5 != 0 {
		as = a5
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a6 + 1
	j = o
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	dq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dq != 0 {
		goto aY
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
aY:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dr != 0 {
		goto a0
	}
	ds = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < bb {
		goto a1
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = bb + 1
a1:
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = du
a0:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dv != 0 {
		goto a2
	}
	dw = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[38])))
	bc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bc {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bc + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
a2:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dx != 0 {
		goto a4
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bd {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bd + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
a4:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dy != 0 {
		goto a6
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < be {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = be + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
a6:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dz != 0 {
		goto a8
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bf + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
a8:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dA != 0 {
		goto ba
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bg {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bg + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
ba:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dB != 0 {
		goto bc
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bh {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bh + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
bc:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dC != 0 {
		goto be
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bi {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bi + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
be:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dD != 0 {
		goto bg
	}
	dE = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < bj {
		goto bh
	}
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(dF))) = bj + 1
bh:
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dG
bg:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dH != 0 {
		goto bi
	}
	dI = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < bk {
		goto bj
	}
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bk + 1
bj:
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dK
bi:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dL != 0 {
		goto bk
	}
	dM = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < bl {
		goto bl
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = bl + 1
bl:
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dO
bk:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dP != 0 {
		goto bm
	}
	dQ = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < bm {
		goto bn
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = bm + 1
bn:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dS
bm:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dT != 0 {
		goto bo
	}
	dU = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < bn {
		goto bp
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = bn + 1
bp:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dW
bo:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dX != 0 {
		goto bq
	}
	dY = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bo {
		goto br
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bo + 1
br:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d0
bq:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if d1 != 0 {
		goto bs
	}
	d2 = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < bp {
		goto bt
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = bp + 1
bt:
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d4
bs:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if d5 != 0 {
		goto bu
	}
	d6 = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < bq {
		goto bv
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = bq + 1
bv:
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d8
bu:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d9 != 0 {
		goto bw
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	br = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < br {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = br + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
bw:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ea != 0 {
		goto by
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bs {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bs + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
by:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eb != 0 {
		goto bA
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bt {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bt + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
bA:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ec != 0 {
		goto bC
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bu {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bu + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
bC:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ed != 0 {
		goto bE
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bv {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bv + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
bE:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ee != 0 {
		goto bG
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bw {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bw + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
bG:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ef != 0 {
		goto bI
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bx + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = al
bI:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if eg != 0 {
		goto bK
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+68))
	by = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < by {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = by + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
bK:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if eh != 0 {
		goto bM
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bz {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bz + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
bM:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ei != 0 {
		goto bO
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bA {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bA + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ao
bO:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ej != 0 {
		goto bQ
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bB {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bB + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ap
bQ:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ek != 0 {
		goto bS
	}
	el = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < bC {
		goto bT
	}
	em = m.G5
	*(*int32)(unsafe.Add(a, uint32(em))) = bC + 1
bT:
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = en
bS:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if eo != 0 {
		goto bU
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bD {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bD + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aq
bU:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ep != 0 {
		goto bW
	}
	eq = m.G12
	bE = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < bE {
		goto bX
	}
	er = m.G12
	*(*int32)(unsafe.Add(a, uint32(er))) = bE + 1
bX:
	es = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = es
bW:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bF != 0 {
		as = bF
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bG + 1
	j = p
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(V))) = a9 + 1
	W = V
	goto h
J:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a8 {
		W = U
		goto h
	}
	V = U
	a9 = a8
	goto q
K:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if a7 < 1073741824 {
		V = T
		a9 = a7
		goto q
	}
	W = T
	goto h
u:
	bH = i + 7248
	goto v
w:
	bI = i + 95378
	goto x
a:
	cc = m.G1
	Fn3024(m, cc+5120, 1694, cc+1802)
	a = m.M
	cd = 0
	goto H
A:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto bY
	}
	e5 = m.G15
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, bP, e6)
	a = m.M
	if e7 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	bQ = Fn3031(m, at)
	a = m.M
	if bQ == 0 {
		goto a
	}
	e = bQ
	goto m
B:
	fb = m.Env.PyObject_GetAttr(m, e, bR)
	a = m.M
	g = fb
	goto C
r:
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	goto a
D:
	if 1073741823 < r {
		goto a
	}
	ca = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto a
	}
	cb = e
	goto r
E:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bU {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bU + 1
bZ:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bV + 1
b0:
	au = 1
	av = b + 176
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		f = l
		d = n
		s = av
		t = au
		goto e
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		f = l
		d = n
		s = av
		t = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	s = av
	t = au
	goto e
F:
	if d == 0 {
		goto i
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 == 0 {
		cb = f
		goto r
	}
	goto a
	goto a
}
func Fn3747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, dS, b, T, au, av, a2, aw, a3, ax, a4, ay, a5, az, a6, aA int32
	var a7, aB, a8, dT, dU, a9, dV, ba, dW, bb, U, bc, dX, bd, dY, be int32
	var V, bf, dZ, bg, d0, bh, W, bi, d1, bj, d2, bk, X, bl, d3, bm int32
	var d4, bn, Y, d5, aC, d6, aD, bo, aE, bp, aF, bq, aG, br, aH, bs int32
	var aI, bt, aJ, bu, bv, d7, bw, d8, bx, aK, by, d9, bz, ea, bA, aL int32
	var bB, eb, bC, ec, bD, aM, bE, ed, bF, ee, bG, aN, bH, ef, bI, eg int32
	var bJ, z, eh, bK, bL, ei, ej, ek, c, A, B, C, D, el, em, bM int32
	var en, eo, ep, eq, bN, bO, Z, bP, bQ, t, bR, er, aO, es, E, bS int32
	var bT, et, eu, ev, bU, d, bV, ew, aP, ex, F, bW, bX, ey, ez, eA int32
	var bY, e, bZ, eB, aQ, eC, G, b0, b1, eD, eE, eF, b2, h, aa, g int32
	var b3, eG, eH, eI, b4, eJ, eK, eL, b5, eM, eN, eO, eP, eQ, aR, aS int32
	var b6, b7, b8, b9, H, ca, u, cb, i, cc, cd, ce, cf, cg, ch, ci int32
	var cj, aT, eR, eS, I, o, ck, cl, cm, cn, eT, co, aU, eU, cp, cq int32
	var cr, cs, p, J, ct, cu, K, cv, v, cw, cx, cy, cz, cA, cB, cC int32
	var cD, q, eV, eW, eX, cE, cF, cG, ab, aV, eY, eZ, e0, cH, cI, e1 int32
	var e2, f, cJ, cK, cL, e3, r, cM, e4, e5, ac, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, aW, cY, cZ, c0, c1, L, N, O, P, c2 int32
	var c3, c4, c5, c6, c7, j, k, s, l, n, w, Q, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, aX, x, y, dj, dk, ad, aY, aZ, dl int32
	var ae, R, dm, dn, af, do, dp, ag, dq, dr, ah, ds, dt, ai, du, dv int32
	var aj, dw, dx, ak, dy, dz, al, dA, dB, dC, am, e6, e7, e8, an, dD int32
	var dE, ao, dF, dG, ap, dH, dI, aq, dJ, dK, ar, dL, dM, as, dN, dO int32
	var at, dP, dQ, dR, S int32
	var a0, e9, fa, fb, fc int64
	_, _, _ = eh, ek, e8
	a1 = 0
	dS = m.G0
	b = dS - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	T = m.G1
	e9 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fc
	if l3 == a1 {
		goto D
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto f
	}
	if au == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	case 7:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 24961
	eh = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto as
	}
	bK = z + 7248
at:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	if l2 < 2 {
		goto au
	}
	bL = 7
av:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bL
	ei = m.G10
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, z+94797, b)
	a = m.M
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto g
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dF {
		goto g
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dG
	if dG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto h
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dH {
		goto h
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dI
	if dI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		goto i
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dJ {
		goto i
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dK
	if dK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar == 0 {
		goto j
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dL {
		goto j
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dM
	if dM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if as == 0 {
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dN {
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dO
	if dO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at == 0 {
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dP {
		goto l
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dQ
	if dQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	dR = m.G1
	Fn3629(m, dR+71616, 442, dR+4345)
	a = m.M
	S = 0
d:
	m.G0 = b + 128
	return S
f:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an == 0 {
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dD {
		goto c
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dE
	if dE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 24961
	e6 = m.G10
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, am+94797, b+32)
	a = m.M
	goto f
a:
	el = *(*int32)(unsafe.Add(a, uint32(b)+100))
	em = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
aw:
	en = m.G12
	if c == en {
		goto M
	}
	eo = m.G11
	if c == eo {
		goto M
	}
	ep = m.G5
	if c != ep {
		goto ax
	}
M:
	eq = m.G12
	bO = base.B2i32(c == eq)
ay:
	if bO == 0 {
		goto az
	}
	t = c
m:
	bR = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[47])))
	aO = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[48])))
	es = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, er, aO, es)
	a = m.M
	if E == 0 {
		goto aA
	}
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bS {
		d = E
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bS + 1
	d = E
N:
	bV = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[47])))
	aP = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[49])))
	ex = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aP, ex)
	a = m.M
	if F == 0 {
		goto aB
	}
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		e = F
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bW + 1
	e = F
O:
	bZ = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[47])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[50])))
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aQ, eC)
	a = m.M
	if G == 0 {
		goto aC
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b0 {
		h = G
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b0 + 1
	h = G
P:
	aa = 523
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto aD
	}
	c2 = h
	c3 = d
	c4 = e
	c5 = 0
	c6 = aa
aE:
	c7 = 0
	j = c7
	k = c2
	s = c3
	l = c4
	n = c5
	w = c7
	Q = c6
e:
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c8 {
		goto Q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c9
	if c9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	if n == 0 {
		goto n
	}
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto n
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = db
	if db != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if l == 0 {
		goto o
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dc {
		goto o
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dd
	if dd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if k == 0 {
		goto p
	}
	de = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < de {
		goto p
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = df
	if df != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dg {
		goto q
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dh
	if dh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	di = m.G1
	Fn3629(m, di+71616, Q, di+4345)
	a = m.M
	aX = 0
	if w == aX {
		ad = aX
		goto r
	}
	x = aX
	y = w
s:
	dj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dj {
		ad = x
		goto r
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dk
	if dk != 0 {
		ad = x
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	ad = x
r:
	ae = t
	R = ad
aF:
	dm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dm {
		goto R
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dn
	if dn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
R:
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if af == 0 {
		goto t
	}
	do = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < do {
		goto t
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dp
	if dp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ag == 0 {
		goto u
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dq {
		goto u
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dr
	if dr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah == 0 {
		goto v
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ds {
		goto v
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dt
	if dt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai == 0 {
		goto w
	}
	du = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < du {
		goto w
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dv
	if dv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
w:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aj == 0 {
		goto x
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dw {
		goto x
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dx
	if dx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ak == 0 {
		goto y
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dy {
		goto y
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dz
	if dz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	al = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if al == 0 {
		S = R
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dA {
		S = R
		goto d
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dB
	if dB != 0 {
		S = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	S = R
	goto d
D:
	switch l2 + -2 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto W
	case 5:
		goto aG
	default:
		goto ar
	}
E:
	dT = m.G1
	dU = Fn3734(m, l3, l1+l2<<2, b+64, b+96, l2, au, dT+74495)
	a = m.M
	if dU < 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a9 != 0 {
		U = a9
		goto aH
	}
	dV = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ba {
		goto aI
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = ba + 1
aI:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	U = bb
aH:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bc != 0 {
		V = bc
		goto aJ
	}
	dX = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < bd {
		goto aK
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = bd + 1
aK:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	V = be
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bf != 0 {
		W = bf
		goto aL
	}
	dZ = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bg {
		goto aM
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bg + 1
aM:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
	W = bh
aL:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bi != 0 {
		X = bi
		goto aN
	}
	d1 = m.G12
	bj = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bj {
		goto aO
	}
	d2 = m.G12
	*(*int32)(unsafe.Add(a, uint32(d2))) = bj + 1
aO:
	bk = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
	X = bk
aN:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bl != 0 {
		Y = bl
		goto aP
	}
	d3 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bm {
		goto aQ
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = bm + 1
aQ:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bn
	Y = bn
aP:
	if 1 < uint32(l2) {
		c = V
		A = Y
		B = U
		C = W
		D = X
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if d5 == 0 {
		dC = l2
		goto L
	}
	aC = l2 + 1
	if aC == 2 {
		c = V
		A = Y
		B = U
		C = W
		D = X
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b+96+aC<<2)))
	if d6 == 0 {
		dC = aC
		goto L
	}
	c = V
	A = Y
	B = U
	C = W
	D = X
	goto a
F:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a8 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a8 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	goto E
G:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a7 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a7 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	goto F
H:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a6 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a6 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	goto G
I:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a5 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a5 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a4 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	goto I
K:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a3 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a3 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	goto J
aq:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a2 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a2 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	goto K
S:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bt {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bt + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bu {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bu + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	bv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bv != 0 {
		aK = bv
		goto a0
	}
	d7 = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bw {
		goto a1
	}
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d8))) = bw + 1
a1:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	aK = bx
a0:
	by = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if by != 0 {
		aL = by
		goto a2
	}
	d9 = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < bz {
		goto a3
	}
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(ea))) = bz + 1
a3:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	aL = bA
a2:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bB != 0 {
		aM = bB
		goto a4
	}
	eb = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bC {
		goto a5
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bC + 1
a5:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	aM = bD
a4:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bE != 0 {
		aN = bE
		goto a6
	}
	ed = m.G12
	bF = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bF {
		goto a7
	}
	ee = m.G12
	*(*int32)(unsafe.Add(a, uint32(ee))) = bF + 1
a7:
	bG = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bG
	aN = bG
a6:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bH != 0 {
		c = aL
		A = bH
		B = aK
		C = aM
		D = aN
		goto a
	}
	ef = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < bI {
		goto a8
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = bI + 1
a8:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	c = aL
	A = bJ
	B = aK
	C = aM
	D = aN
	goto a
T:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bs {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bs + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	goto S
U:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < br {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = br + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	goto T
V:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bq {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bq + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	goto U
W:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bp {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bp + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	goto V
aG:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bo {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bo + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	goto W
as:
	bK = z + 7675
	goto at
au:
	bL = 2
	goto av
z:
	dl = m.G1
	Fn3629(m, dl+71616, aZ, dl+4345)
	a = m.M
	ae = aY
	R = 0
	goto aF
ax:
	bN = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bN {
		bO = bN
		goto ay
	}
	aY = c
	aZ = 517
	goto z
az:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		aY = c
		aZ = 518
		goto z
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		t = Z
		goto m
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		t = Z
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = Z
	goto m
A:
	aY = t
	aZ = 519
	goto z
aA:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto be
	}
	et = m.G15
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, bT, eu)
	a = m.M
	if ev == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	bU = Fn3636(m, aO)
	a = m.M
	if bU == 0 {
		goto A
	}
	d = bU
	goto N
b:
	c2 = 0
	c3 = L
	c4 = N
	c5 = O
	c6 = P
	goto aE
X:
	c1 = 0
	L = d
	N = c1
	O = c1
	P = 520
	goto b
aB:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto bf
	}
	ey = m.G15
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, bX, ez)
	a = m.M
	if eA == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	bY = Fn3636(m, aP)
	a = m.M
	if bY == 0 {
		goto X
	}
	e = bY
	goto O
Y:
	L = d
	N = cZ
	O = 0
	P = c0
	goto b
Z:
	cZ = e
	c0 = 521
	goto Y
aC:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto bg
	}
	eD = m.G15
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, b1, eE)
	a = m.M
	if eF == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	b2 = Fn3636(m, aQ)
	a = m.M
	if b2 == 0 {
		goto Z
	}
	h = b2
	goto P
aD:
	b3 = 0
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[51])))
	eI = m.Env.PyDict_SetItem(m, g, eH, el)
	a = m.M
	if !(b3 <= eI) {
		j = g
		k = h
		s = d
		l = e
		n = b3
		w = 0
		Q = aa
		goto e
	}
	b4 = 0
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[52])))
	eL = m.Env.PyDict_SetItem(m, g, eK, A)
	a = m.M
	if !(b4 <= eL) {
		j = g
		k = h
		s = d
		l = e
		n = b4
		w = 0
		Q = aa
		goto e
	}
	b5 = 0
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[53])))
	eO = m.Env.PyDict_SetItem(m, g, eN, t)
	a = m.M
	if !(b5 <= eO) {
		j = g
		k = h
		s = d
		l = e
		n = 0
		w = b5
		Q = aa
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = m.G21
	if eP == eQ {
		goto bh
	}
	H = e
	ca = b + 68
	u = 0
	cb = -2147483646
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	i = Fn3627(m, H, ca, cb)
	a = m.M
	if u == 0 {
		goto B
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto B
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto aa
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		goto ab
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	ci = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ci {
		goto ac
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cj
	if cj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	aT = 0
	if i != 0 {
		goto bj
	}
	cZ = aT
	c0 = 520
	goto Y
bh:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b6 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b6 + 1
bk:
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b7 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = b7 + 1
bl:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto ad
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	H = aR
	ca = b + 64
	u = aS
	cb = 3
	goto bi
bj:
	eR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eS = m.G21
	if eR != eS {
		goto bm
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ck {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ck + 1
bn:
	cl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cl {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cl + 1
bo:
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		goto ae
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	eT = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[54])))
	if co == 0 {
		goto bp
	}
	p = co
	J = I
	ct = b + 64
	cu = 1
	K = o
bq:
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cv {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cv + 1
br:
	v = m.Env.PyObject_Vectorcall(m, J, ct, cu, p)
	a = m.M
	if K == 0 {
		goto C
	}
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cw {
		goto C
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cx
	if cx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	cA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cA {
		goto ag
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cB
	if cB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cC {
		goto ah
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cD
	if cD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	if v == 0 {
		goto A
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto bs
	}
	eV = m.G1
	eW = m.G6
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	m.Env.PyErr_SetString(m, eX, eV+45664)
	a = m.M
ai:
	cY = m.G1
	Fn3629(m, cY+71616, 529, cY+4345)
	a = m.M
	x = 0
	y = v
	goto s
bp:
	cq = 519
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cr {
		goto aj
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cs
	if cs != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	L = I
	N = aT
	O = i
	P = cq
	goto b
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	eU = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[54])))
	if cp != aU {
		p = cp
		J = d
		ct = b + 68
		cu = -2147483648
		K = aU
		goto bq
	}
	L = d
	N = 0
	O = i
	P = 519
	goto b
aj:
	L = I
	N = aT
	O = i
	P = cq
	goto b
bs:
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cE {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cE + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cF = b + 68
	cG = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[55])))
	aV = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[56])))
	if aV != eY {
		goto bu
	}
	cH = 24
bv:
	cI = *(*int32)(unsafe.Add(a, uint32(ab+cH)))
	if cI == 0 {
		goto ak
	}
	e1 = m.T0[cI].(func(*base.Module, int32, int32, int32, int32) int32)(m, ab, cF, -2147483646, 0)
	a = m.M
	f = e1
bw:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cJ {
		goto al
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cK
	if cK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	if f == 0 {
		goto ai
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cL + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	e3 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[57])))
	if r == 0 {
		goto by
	}
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cM {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cM + 1
bz:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[58])))
	ac = m.Env.PyObject_VectorcallMethod(m, e5, b+64, int32(-2147483647), r)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cN {
		goto am
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cO
	if cO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cP {
		goto an
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cQ
	if cQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto ao
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	if ac == 0 {
		goto ai
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cT {
		goto ap
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cU
	if cU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	cV = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < cW {
		x = cV
		y = v
		goto s
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = cW + 1
	x = cX
	y = v
	goto s
ak:
	e2 = m.Env.PyObject_VectorcallDict(m, ab, cF, int32(-2147483646), int32(0))
	a = m.M
	f = e2
	goto bw
bu:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+85)))
	if eZ&8 == 0 {
		goto ak
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	cH = e0
	goto bv
by:
	aW = 0
	j = aW
	k = aW
	s = f
	l = f
	n = aW
	w = v
	Q = 529
	goto e
}
func Fn4803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ee, b, bq, ef, aj, br, aR, bs, aS, bt, eg, eh, aT, bu, aU, bv int32
	var ak, ei, ej, ek, el, em, bw, aV, aW, bx, en, by, bz, aX, G, H int32
	var eo, ep, eq, er, bA, z, bB, I, bC, es, aY, et, N, bD, bE, eu int32
	var ev, ew, bF, r, ex, bG, ey, bH, ez, eA, g, aZ, bI, bJ, bK, eB int32
	var eC, d, bL, a0, bM, bN, bO, bP, bQ, bR, eD, a1, eE, O, bS, bT int32
	var eF, eG, eH, bU, s, eI, eJ, a2, a3, bV, bW, bX, bY, J, bZ, P int32
	var b0, c, b1, b2, b3, b4, b5, eK, a4, eL, Q, b6, b7, eM, eN, eO int32
	var b8, t, eP, b9, eQ, ca, eR, eS, u, cb, cc, cd, eT, a5, eU, R int32
	var ce, cf, eV, eW, eX, cg, K, ch, ci, cj, ck, cl, eY, a6, eZ, S int32
	var cm, cn, e0, e1, e2, co, v, e3, cp, e4, cq, e5, e6, w, a7, cr int32
	var cs, e7, e8, a8, a9, ct, cu, cv, cw, T, cx, L, cy, f, cz, cA int32
	var cB, cC, e9, fa, fb, cD, cE, cF, fc, ba, al, bb, cG, cH, e, cI int32
	var fd, fe, cJ, cK, am, ff, cL, cM, h, bc, x, k, fg, fh, cN, fi int32
	var bd, cO, be, cP, cQ, bf, bg, cR, cS, fj, fk, fl, cT, cU, cV, i int32
	var an, cW, cX, cY, cZ, fm, bh, fn, U, c0, c1, fo, fp, fq, c2, y int32
	var fr, c3, fs, c4, ft, fu, j, bi, c5, c6, c7, fv, fw, V, c8, bj int32
	var c9, da, db, fx, fy, W, X, dc, dd, bk, bl, de, df, ao, A, B int32
	var ap, Y, dg, dh, di, dj, dk, dl, dm, dn, do, fz, dp, aq, dq, fA int32
	var fB, dr, ds, dt, du, dv, dw, dx, bm, bn, dy, dz, dA, dB, dC, dD int32
	var dE, ar, as, Z, at, au, av, aw, ax, dF, dG, ay, az, aA, aB, aC int32
	var aD, aE, dH, dI, C, aa, ab, ac, aF, ad, dJ, dK, dL, dM, aG, aH int32
	var dN, dO, dP, dQ, ae, dR, dS, bo, bp, dT, dU, dV, l, n, o, p int32
	var q, dW, dX, D, E, af, ag, dY, dZ, d0, d1, aI, aJ, d2, aK, aL int32
	var d3, d4, F, aM, d5, d6, aN, d7, d8, ah, aO, fC, fD, fE, aP, d9 int32
	var ea, aQ, eb, ec, ed, ai int32
	var fF int64
	_, _ = ek, fE
	ee = m.G0
	b = ee - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bq = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ef
	fF = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fF
	if l3 == 0 {
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto d
	}
	if aj == 0 {
		goto D
	}
	br = l1 + l2<<2
	switch l2 {
	case 0:
		goto at
	case 1:
		goto E
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 54641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 24961
	ei = m.G10
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, ak+94797, b)
	a = m.M
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ == 0 {
		goto j
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eb {
		goto j
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ec
	if ec != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
j:
	ed = m.G1
	Fn4721(m, ed+54633, 70, ed+3023)
	a = m.M
	ai = 0
f:
	m.G0 = b + 80
	return ai
d:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aP == 0 {
		goto e
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d9 {
		goto e
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ea
	if ea != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO + 54641
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO + 24961
	fC = m.G10
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aO+94797, b+32)
	a = m.M
	goto d
aw:
	ah = G + 2
	goto b
ax:
	ah = G + 3
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bB + 1
ay:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bC = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[61])))
	aY = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[62])))
	et = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, es, aY, et)
	a = m.M
	if N == 0 {
		goto az
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bD {
		r = N
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bD + 1
	r = N
F:
	ex = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[63])))
	ey = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bH == 0 {
		goto aA
	}
	ez = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, r, bG)
	a = m.M
	g = ez
aB:
	if g != 0 {
		goto aC
	}
	aZ = 0
	dy = aZ
	dz = r
	dA = aZ
	dB = aZ
	dC = 72
	dD = z
aD:
	dE = 0
	ar = dE
	as = dy
	Z = dz
	at = dA
	au = dB
	av = dC
	aw = dD
	ax = dE
G:
	dF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dF {
		goto H
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dG
	if dG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
H:
	if ax == 0 {
		C = ar
		aa = as
		ab = at
		ac = au
		aF = av
		ad = aw
		goto k
	}
	ay = ar
	az = as
	aA = at
	aB = au
	aC = av
	aD = aw
	aE = ax
aE:
	dH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dH {
		C = ay
		aa = az
		ab = aA
		ac = aB
		aF = aC
		ad = aD
		goto k
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dI
	if dI != 0 {
		C = ay
		aa = az
		ab = aA
		ac = aB
		aF = aC
		ad = aD
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	C = ay
	aa = az
	ab = aA
	ac = aB
	aF = aC
	ad = aD
k:
	if C == 0 {
		goto l
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dJ {
		goto l
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dK
	if dK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	dL = m.G1
	Fn4721(m, dL+54633, aF, dL+3023)
	a = m.M
	dM = 0
	if aa != 0 {
		l = aa
		n = ab
		o = ac
		p = ad
		q = dM
		goto a
	}
	D = ab
	E = ac
	af = ad
	ag = dM
m:
	if D == 0 {
		goto n
	}
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dY {
		goto n
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dZ
	if dZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	if E == 0 {
		goto o
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d0 {
		goto o
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d1
	if d1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if af == 0 {
		F = ag
		goto p
	}
	aK = af
	aL = ag
aF:
	d3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d3 {
		F = aL
		goto p
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d4
	if d4 != 0 {
		F = aL
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	F = aL
p:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aM == 0 {
		goto q
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d5 {
		goto q
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d6
	if d6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
q:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN == 0 {
		ai = F
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d7 {
		ai = F
		goto f
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d8
	if d8 != 0 {
		ai = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ai = F
	goto f
I:
	bw = (2 - l2) & 3
	if bw == 0 {
		aX = l2
		goto aG
	}
	aV = l2
	aW = b + 56 + l2<<2
	bx = bw
aH:
	en = *(*int32)(unsafe.Add(a, uint32(aW)))
	if en == 0 {
		ah = aV
		goto b
	}
	by = aV + 1
	bz = bx + -1
	if bz != 0 {
		aV = by
		aW = aW + 4
		bx = bz
		goto aH
	}
	aX = by
aG:
	if uint32(l2+1) < 3 {
		goto g
	}
	G = aX
	H = b + 56 + aX<<2
aI:
	eo = *(*int32)(unsafe.Add(a, uint32(H)))
	if eo == 0 {
		ah = G
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if ep != 0 {
		goto aJ
	}
	ah = G + 1
	goto b
at:
	el = m.G1
	em = Fn4796(m, l3, br, b+64, b+56, l2, aj, el+54641)
	a = m.M
	if em < 0 {
		goto d
	}
	goto I
D:
	if l2 != 2 {
		goto av
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bu {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bu + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bv {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	goto g
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bt + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	eg = m.G1
	eh = Fn4796(m, l3, br, b+64, b+56, l2, aj, eg+54641)
	a = m.M
	if eh < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto I
au:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bs {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bs + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	goto E
aJ:
	eq = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if eq == 0 {
		goto aw
	}
	er = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if er == 0 {
		goto ax
	}
	bA = G + 4
	if bA != 2 {
		G = bA
		H = H + 16
		goto aI
	}
	goto g
h:
	d2 = m.G1
	Fn4721(m, d2+54633, aI, d2+3023)
	a = m.M
	aK = aJ
	aL = 0
	goto aF
r:
	aI = 72
	aJ = z
	goto h
az:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aO
	}
	eu = m.G15
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bE, ev)
	a = m.M
	if ew == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bF = Fn4727(m, aY)
	a = m.M
	if bF == 0 {
		goto r
	}
	r = bF
	goto F
aA:
	eA = m.Env.PyObject_GetAttr(m, r, bG)
	a = m.M
	g = eA
	goto aB
a:
	dW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dW {
		D = n
		E = o
		af = p
		ag = q
		goto m
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dX
	if dX != 0 {
		D = n
		E = o
		af = p
		ag = q
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	D = n
	E = o
	af = p
	ag = q
	goto m
J:
	dV = 0
	l = c
	n = dU
	o = dV
	p = d
	q = dV
	goto a
s:
	dT = m.G1
	Fn4721(m, dT+54633, bo, dT+3023)
	a = m.M
	dU = bp
	goto J
K:
	bo = dS
	bp = 0
	goto s
L:
	dS = 74
	goto K
c:
	dR = m.G1
	Fn4721(m, dR+54633, ae, dR+3023)
	a = m.M
	dU = 0
	goto J
M:
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	ae = dQ
	goto c
N:
	dN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dN {
		ae = aH
		goto c
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dO
	if dO != 0 {
		ae = aH
		goto c
	}
	dP = aG
	dQ = aH
	goto M
t:
	dS = 76
	goto K
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bK + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, eC, b+64, int32(-2147483646), int32(0))
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto u
	}
	a0 = bL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		bN = a0
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM
aQ:
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if d == 0 {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	bR = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[61])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[65])))
	eE = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eD, a1, eE)
	a = m.M
	if O == 0 {
		goto aR
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bS {
		s = O
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bS + 1
	s = O
Q:
	eI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eJ = m.G21
	if eI == eJ {
		goto aS
	}
	J = 0
	bZ = -2147483647
	P = s
	b0 = b + 68
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	c = Fn4720(m, P, b0, bZ)
	a = m.M
	if J == 0 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	if c != 0 {
		goto aU
	}
	aI = 73
	aJ = d
	goto h
aR:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto S
	}
	eF = m.G15
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, bT, eG)
	a = m.M
	if eH != 0 {
		goto aV
	}
	aI = 73
	aJ = d
	goto h
S:
	bU = Fn4727(m, a1)
	a = m.M
	if bU != 0 {
		s = bU
		goto Q
	}
	aI = 73
	aJ = d
	goto h
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aS:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bV {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bV + 1
aW:
	bW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bW {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bW + 1
aX:
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto T
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	J = a3
	bZ = 2
	P = a2
	b0 = b + 64
	goto aT
aU:
	b5 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[61])))
	a4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[62])))
	eL = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eK, a4, eL)
	a = m.M
	if Q == 0 {
		goto aY
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b6 {
		t = Q
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6 + 1
	t = Q
U:
	eP = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[63])))
	eQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if ca == 0 {
		goto aZ
	}
	eR = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, t, b9)
	a = m.M
	u = eR
a0:
	if u != 0 {
		goto a1
	}
	aG = t
	aH = 74
	goto N
aY:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto a2
	}
	eM = m.G15
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, b7, eN)
	a = m.M
	if eO == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	b8 = Fn4727(m, a4)
	a = m.M
	if b8 == 0 {
		goto L
	}
	t = b8
	goto U
aZ:
	eS = m.Env.PyObject_GetAttr(m, t, b9)
	a = m.M
	u = eS
	goto a0
a1:
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto V
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cc
	if cc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	cd = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[61])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[66])))
	eU = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eT, a5, eU)
	a = m.M
	if R == 0 {
		goto a3
	}
	ce = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ce {
		K = R
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ce + 1
	K = R
W:
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ch {
		goto X
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ci
	if ci != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cj {
		goto Y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	if ck != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Y:
	if u != K {
		goto a4
	}
	cl = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[61])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[67])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eY, a6, eZ)
	a = m.M
	if S == 0 {
		goto a5
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cm {
		v = S
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cm + 1
	v = S
Z:
	e3 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[68])))
	e4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if cq == 0 {
		goto a6
	}
	e5 = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, v, cp)
	a = m.M
	w = e5
a7:
	if w != 0 {
		goto a8
	}
	a7 = 0
	ay = a7
	az = c
	aA = a7
	aB = a7
	aC = 76
	aD = d
	aE = v
	goto aE
a9:
	dy = c
	dz = am
	dA = e
	dB = 0
	dC = 79
	dD = d
	goto aD
w:
	ar = bm
	as = c
	Z = h
	at = e
	au = i
	av = bn
	aw = d
	ax = c
	goto G
aa:
	bm = 0
	bn = 80
	goto w
ab:
	ar = 0
	as = c
	Z = h
	at = e
	au = dv
	av = dw
	aw = d
	ax = dx
	goto G
ac:
	dv = i
	dw = du
	dx = dm
	goto ab
ad:
	dr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dr {
		ae = 74
		goto c
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ds
	dt = 74
	if ds != 0 {
		ae = dt
		goto c
	}
	dP = u
	dQ = dt
	goto M
a3:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto ba
	}
	eV = m.G15
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, cf, eW)
	a = m.M
	if eX == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cg = Fn4727(m, a5)
	a = m.M
	if cg == 0 {
		goto ad
	}
	K = cg
	goto W
a4:
	cH = 0
	e = m.Env.PyList_New(m, cH)
	a = m.M
	if e != 0 {
		goto bb
	}
	bo = 78
	bp = cH
	goto s
a5:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto bc
	}
	e0 = m.G15
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, cn, e1)
	a = m.M
	if e2 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	co = Fn4727(m, a6)
	a = m.M
	if co == 0 {
		goto t
	}
	v = co
	goto Z
a6:
	e6 = m.Env.PyObject_GetAttr(m, v, cp)
	a = m.M
	w = e6
	goto a7
a8:
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cr {
		goto ae
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cs
	if cs != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	e7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e8 = m.G21
	if e7 == e8 {
		goto bd
	}
	T = w
	cx = b + 68
	L = 0
	cy = -2147483646
be:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	f = Fn4720(m, T, cx, cy)
	a = m.M
	if L == 0 {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cz {
		goto x
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cA
	if cA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	cB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	if f == 0 {
		goto t
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fa = m.G30
	if e9 != fa {
		goto ag
	}
	fb = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if fb == 0 {
		goto ag
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if cD <= 1073741823 {
		goto bf
	}
	l = c
	n = 0
	o = 0
	p = d
	q = f
	goto a
bd:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ct {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ct + 1
bg:
	cu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cu {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cu + 1
bh:
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cv {
		goto ah
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cw
	if cw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	T = a8
	cx = b + 64
	L = a9
	cy = 3
	goto be
ai:
	bb = 0
	if ba <= 1073741823 {
		goto bi
	}
	l = c
	n = bb
	o = 0
	p = d
	q = al
	goto a
ag:
	cF = m.Env.PySequence_List(m, f)
	a = m.M
	if cF != 0 {
		goto bj
	}
	aG = f
	aH = 76
	goto N
bf:
	cE = cD + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cE
	ba = cE
	al = f
	goto ai
bj:
	fc = *(*int32)(unsafe.Add(a, uint32(f)))
	ba = fc
	al = cF
	goto ai
bi:
	cG = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cG
	if cG != 0 {
		l = c
		n = bb
		o = 0
		p = d
		q = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = c
	n = bb
	o = 0
	p = d
	q = al
	goto a
bb:
	cI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fd = m.G30
	if cI == fd {
		goto bk
	}
	fe = m.G31
	if cI != fe {
		goto bl
	}
bk:
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cJ {
		cK = 0
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cJ + 1
	cK = 0
bm:
	cM = 0
	h = I
	bc = cK
bn:
	x = cM
	k = 0
y:
	if bc != 0 {
		goto bo
	}
	fg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fh = m.G30
	cN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fg != fh {
		goto bp
	}
	if cN <= x {
		goto i
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(fi+x<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cO < 1073741824 {
		cQ = cO
		bf = bd
		goto aj
	}
	bg = bd
ak:
	i = bg
	an = x + 1
bq:
	if k == 0 {
		goto z
	}
	cW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cW {
		goto z
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cX
	if cX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cY + 1
br:
	cZ = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[61])))
	bh = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[62])))
	fn = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fm, bh, fn)
	a = m.M
	if U == 0 {
		goto bs
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c0 {
		y = U
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c0 + 1
	y = U
al:
	fr = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[63])))
	fs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if c4 == 0 {
		goto bt
	}
	ft = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, y, c3)
	a = m.M
	j = ft
bu:
	bi = 80
	if j == 0 {
		bm = y
		bn = bi
		goto w
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c5 {
		goto am
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c6
	if c6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c7 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c7 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	V = m.Env.PyObject_VectorcallMethod(m, fw, b+64, int32(-2147483646), int32(0))
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto A
	}
	bj = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		da = bj
		goto bw
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9
bw:
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if V != 0 {
		goto bx
	}
	bm = 0
	bn = bi
	goto w
bl:
	am = m.Env.PyObject_GetIter(m, I)
	a = m.M
	if am == 0 {
		bo = 79
		bp = e
		goto s
	}
	ff = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(ff)+112))
	if cL == 0 {
		goto a9
	}
	cM = -1
	h = am
	bc = cL
	goto bn
an:
	du = 81
	goto ac
i:
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cT {
		goto ao
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cU
	if cU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	if cV <= 1073741823 {
		goto by
	}
	l = c
	n = e
	o = k
	p = d
	q = e
	goto a
bo:
	cR = m.T0[bc].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if cR != 0 {
		i = cR
		an = x
		goto bq
	}
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto i
	}
	fj = m.G25
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = Fn4742(m, cS, fk)
	a = m.M
	if fl != 0 {
		goto bz
	}
	dv = k
	dw = 79
	dx = 0
	goto ab
aj:
	*(*int32)(unsafe.Add(a, uint32(bf))) = cQ + 1
	bg = bf
	goto ak
bp:
	if cN <= x {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(h+16+x<<2)))
	cP = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cP {
		bg = be
		goto ak
	}
	cQ = cP
	bf = be
	goto aj
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
by:
	*(*int32)(unsafe.Add(a, uint32(e))) = cV + 1
	l = c
	n = e
	o = k
	p = d
	q = e
	goto a
bs:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto bA
	}
	fo = m.G15
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, c1, fp)
	a = m.M
	if fq == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	c2 = Fn4727(m, bh)
	a = m.M
	if c2 == 0 {
		goto aa
	}
	y = c2
	goto al
bt:
	fu = m.Env.PyObject_GetAttr(m, y, c3)
	a = m.M
	j = fu
	goto bu
bx:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = m.G21
	if fx == fy {
		goto bB
	}
	ao = -2147483647
	A = 0
	B = c
	ap = b + 68
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	Y = Fn4720(m, B, ap, ao)
	a = m.M
	if A == 0 {
		goto C
	}
	dg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dg {
		goto C
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dh
	if dh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	di = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < di {
		goto ap
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dj
	if dj != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	dk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dk {
		goto aq
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dl
	if dl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	dm = 0
	if Y == dm {
		du = bi
		goto ac
	}
	dn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dn {
		goto ar
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = do
	if do != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	fz = m.G5
	if Y != fz {
		x = an
		k = i
		goto y
	}
	dp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dp <= aq {
		goto as
	}
	if aq <= dp>>1 {
		goto as
	}
	dq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dq {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dq + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq + 1
	fA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fA+aq<<2))) = i
	x = an
	k = i
	goto y
bB:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dc {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dc + 1
bD:
	dd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dd {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dd + 1
bE:
	bk = 2
	bl = b + 64
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		ao = bk
		A = X
		B = W
		ap = bl
		goto B
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = df
	if df != 0 {
		ao = bk
		A = X
		B = W
		ap = bl
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ao = bk
	A = X
	B = W
	ap = bl
	goto B
as:
	fB = m.Env.PyList_Append(m, e, i)
	a = m.M
	if fB != -1 {
		x = an
		k = i
		goto y
	}
	goto an
	goto an
}
func Fn5077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, dp, b, aO, W, aP, al, aQ, am, aR, an, aS, dq, dr, ao, aT int32
	var ap, aU, aq, aV, X, ds, dt, du, dv, dw, aW, aX, ar, as, dx, at int32
	var au, A, B, dy, dz, dA, dB, aY, aZ, c, f, e, dC, av, dD, H int32
	var a0, a1, dE, dF, dG, a2, g, dH, a3, dI, a4, dJ, dK, x, Y, a5 int32
	var a6, a7, a8, a9, dL, ba, dM, bb, dN, dO, t, bc, aw, bd, dP, be int32
	var dQ, bf, dR, dS, y, u, bg, bh, bi, bj, dT, bk, dU, bl, dV, dW int32
	var v, ax, ay, dX, bm, dY, bn, dZ, d0, z, I, bo, bp, bq, br, d1 int32
	var d2, az, aA, bs, bt, bu, bv, C, bw, J, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, d3, d4, d5, bI, d6, aB, d7, K, bJ, bK, d8 int32
	var d9, ea, bL, eb, Z, bM, bN, bO, j, ec, bP, ed, bQ, ee, ef, k int32
	var bR, bS, eg, eh, aC, aD, bT, bU, bV, bW, bX, L, D, bY, h, bZ int32
	var b0, b1, b2, aE, ei, ej, ek, el, b3, b4, b5, b6, b7, em, aF, en int32
	var N, b8, b9, eo, ep, eq, ca, l, er, cb, es, cc, et, eu, n, aG int32
	var cd, ce, ev, ew, aH, aI, cf, cg, ch, ci, cj, O, E, ck, i, cl int32
	var cm, cn, co, ex, ey, ez, eA, cp, cq, cr, cs, ct, cu, eB, eC, P int32
	var cv, cw, eD, eE, aJ, aK, cx, cy, cz, cA, F, cB, Q, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, eF, eG, aL, aM, cL, cM, cN, cO, G, cP int32
	var R, cQ, eH, eI, cR, cS, cT, cU, cV, aa, ab, cW, cX, cY, cZ, c0 int32
	var o, p, q, r, w, c1, c2, c3, c4, c5, c6, c7, c8, S, T, c9 int32
	var da, ac, ad, d, db, s, ae, dc, dd, af, de, df, ag, dg, dh, U int32
	var ah, eJ, eK, eL, ai, di, dj, aj, dk, dl, ak, dm, dn, do, V int32
	var eM, eN int64
	_, _ = du, eL
	aN = 0
	dp = m.G0
	b = dp - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aO = m.G1
	eM = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eN
	if l3 == aN {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto e
	}
	if W == 0 {
		goto v
	}
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 39849
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 24961
	ds = m.G10
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, X+94797, b)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj == 0 {
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dk {
		goto i
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dl
	if dl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto j
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dm {
		goto j
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dn
	if dn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	do = m.G1
	Fn4859(m, do+39830, 1021, do+1878)
	a = m.M
	V = 0
g:
	m.G0 = b + 96
	return V
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai == 0 {
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < di {
		goto f
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dj
	if dj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 39849
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 24961
	eJ = m.G10
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, ah+94797, b+32)
	a = m.M
	goto e
ak:
	U = B + 2
	goto c
al:
	U = B + 3
	goto c
am:
	U = l2 + as
	goto c
h:
	aZ = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dC = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[71])))
	av = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[72])))
	dD = *(*int32)(unsafe.Add(a, uint32(av)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dC, av, dD)
	a = m.M
	if H == 0 {
		goto an
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		g = H
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a0 + 1
	g = H
y:
	dH = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[73])))
	dI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if a4 == 0 {
		goto ao
	}
	dJ = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, g, a3)
	a = m.M
	x = dJ
ap:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if x == 0 {
		goto aq
	}
	if 1073741823 < Y {
		goto z
	}
	a5 = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	a6 = m.Env.PyObject_IsInstance(m, f, x)
	a = m.M
	if a6 != -1 {
		goto ar
	}
	S = x
	T = 1032
A:
	c9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c9 {
		d = T
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = da
	if da != 0 {
		d = T
		goto a
	}
	ac = S
	ad = T
k:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = ad
a:
	db = m.G1
	Fn4859(m, db+39830, d, db+1878)
	a = m.M
	s = 0
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae == 0 {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dc {
		goto l
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dd
	if dd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < de {
		goto m
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = df
	if df != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		V = s
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dg {
		V = s
		goto g
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dh
	if dh != 0 {
		V = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	V = s
	goto g
B:
	aW = 3
	aX = l2 & aW
	if aX == aW {
		au = l2
		goto as
	}
	ar = b + 80 + l2<<2
	as = 0
at:
	dx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dx == 0 {
		goto am
	}
	at = as + 1
	if aX^at != 3 {
		ar = ar + 4
		as = at
		goto at
	}
	au = l2 + at
as:
	if uint32(l2) < 3 {
		goto h
	}
	A = b + 80 + au<<2
	B = au
au:
	dy = *(*int32)(unsafe.Add(a, uint32(A)))
	if dy == 0 {
		U = B
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if dz != 0 {
		goto av
	}
	U = B + 1
	goto c
ah:
	dv = m.G1
	dw = Fn4959(m, l3, aP, b+64, b+80, l2, W, dv+39849)
	a = m.M
	if dw < 0 {
		goto e
	}
	goto B
v:
	if l2 != 3 {
		goto aj
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aT + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aU {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aU + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aV {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aV + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	goto h
w:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aS {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aS + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	dq = m.G1
	dr = Fn4959(m, l3, aP, b+64, b+80, l2, W, dq+39849)
	a = m.M
	if dr < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto B
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	goto w
ai:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aQ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	goto x
av:
	dA = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dA == 0 {
		goto ak
	}
	dB = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dB == 0 {
		goto al
	}
	aY = B + 4
	if aY != 3 {
		A = A + 16
		B = aY
		goto au
	}
	goto h
an:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto C
	}
	dE = m.G15
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_GivenExceptionMatches(m, a1, dF)
	a = m.M
	if dG != 0 {
		goto aC
	}
	d = 1032
	goto a
C:
	a2 = Fn4855(m, av)
	a = m.M
	if a2 != 0 {
		g = a2
		goto y
	}
	d = 1032
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ao:
	dK = m.Env.PyObject_GetAttr(m, g, a3)
	a = m.M
	x = dK
	goto ap
b:
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if q == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if p == 0 {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto o
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if o == 0 {
		d = r
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c7 {
		d = r
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	if c8 == 0 {
		ac = o
		ad = r
		goto k
	}
	d = r
	goto a
E:
	o = cY
	p = 0
	q = cZ
	r = c0
	w = c
	goto b
p:
	ec = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[74])))
	ed = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bQ == 0 {
		goto aD
	}
	ee = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, j, bP)
	a = m.M
	k = ee
aE:
	if k != 0 {
		goto aF
	}
	aa = j
	ab = 1036
aG:
	cW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cW {
		d = ab
		goto a
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cX
	if cX == 0 {
		ac = aa
		ad = ab
		goto k
	}
	d = ab
	goto a
aq:
	if Y <= 1073741823 {
		goto aH
	}
	d = 1032
	goto a
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if a6 == 0 {
		goto aI
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
aJ:
	dL = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[75])))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bb == 0 {
		goto aK
	}
	dN = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, e, ba)
	a = m.M
	t = dN
aL:
	bc = 0
	aw = 1033
	if t != 0 {
		goto aM
	}
	bd = 0
	o = bc
	p = bd
	q = bd
	r = aw
	w = c
	goto b
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d3 = m.G33
	if bH == d3 {
		goto aN
	}
	d4 = m.G33
	d5 = m.Env.PyType_IsSubtype(m, bH, d4)
	a = m.M
	if d5 == 0 {
		goto aO
	}
aN:
	bI = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[71])))
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[76])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aB, d7)
	a = m.M
	if K == 0 {
		goto aP
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		j = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bJ + 1
	j = K
	goto p
aK:
	dO = m.Env.PyObject_GetAttr(m, e, ba)
	a = m.M
	t = dO
	goto aL
aM:
	dP = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[77])))
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bf == 0 {
		goto aQ
	}
	dR = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, f, be)
	a = m.M
	y = dR
aR:
	if y == 0 {
		cY = bc
		cZ = t
		c0 = aw
		goto E
	}
	u = Fn4975(m, t, y, 0)
	a = m.M
	if u != 0 {
		goto aS
	}
	o = 0
	p = y
	q = t
	r = aw
	w = c
	goto b
aQ:
	dS = m.Env.PyObject_GetAttr(m, f, be)
	a = m.M
	y = dS
	goto aR
aS:
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	dT = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[78])))
	dU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bl == 0 {
		goto aT
	}
	dV = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, e, bk)
	a = m.M
	v = dV
aU:
	ax = 0
	ay = 1034
	if v == ax {
		cY = u
		cZ = ax
		c0 = ay
		goto E
	}
	dX = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[79])))
	dY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bn == 0 {
		goto aV
	}
	dZ = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, f, bm)
	a = m.M
	z = dZ
aW:
	if z != 0 {
		goto aX
	}
	o = u
	p = v
	q = ax
	r = ay
	w = c
	goto b
aT:
	dW = m.Env.PyObject_GetAttr(m, e, bk)
	a = m.M
	v = dW
	goto aU
aV:
	d0 = m.Env.PyObject_GetAttr(m, f, bm)
	a = m.M
	z = d0
	goto aW
aX:
	I = Fn4975(m, v, z, 0)
	a = m.M
	if I == 0 {
		o = u
		p = v
		q = z
		r = ay
		w = c
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = m.G21
	if d1 == d2 {
		goto aY
	}
	C = 0
	bw = b + 68
	J = c
	bx = -2147483646
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	by = Fn4845(m, J, bw, bx)
	a = m.M
	if C == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	bD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	if by != 0 {
		s = by
		goto d
	}
	d = 1033
	goto a
aY:
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bs {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bs + 1
a0:
	bt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bt {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bt + 1
a1:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto N
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	C = aA
	bw = b + 64
	J = az
	bx = 3
	goto aZ
aO:
	eb = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[80])))
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bM {
		s = Z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bM + 1
	s = Z
	goto d
aP:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto O
	}
	d8 = m.G15
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bK, d9)
	a = m.M
	if ea != 0 {
		goto a2
	}
	d = 1036
	goto a
O:
	bL = Fn4855(m, aB)
	a = m.M
	if bL != 0 {
		j = bL
		goto p
	}
	d = 1036
	goto a
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aH:
	bN = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	bO = 1032
	if bN != 0 {
		d = bO
		goto a
	}
	ac = g
	ad = bO
	goto k
aD:
	ef = m.Env.PyObject_GetAttr(m, j, bP)
	a = m.M
	k = ef
	goto aE
aF:
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	eg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eh = m.G21
	if eg == eh {
		goto a3
	}
	bX = b + 68
	L = k
	D = 0
	bY = -2147483647
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	h = Fn4845(m, L, bX, bY)
	a = m.M
	if D == 0 {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bZ {
		goto r
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b0
	if b0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	aE = 1036
	if h == 0 {
		d = aE
		goto a
	}
	ei = m.G12
	if h == ei {
		goto R
	}
	ej = m.G11
	if h == ej {
		goto R
	}
	ek = m.G5
	if h != ek {
		goto a5
	}
R:
	el = m.G12
	b4 = base.B2i32(h == el)
a6:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	if b4 != 0 {
		goto T
	}
	b7 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[71])))
	aF = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[76])))
	en = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, em, aF, en)
	a = m.M
	if N == 0 {
		goto a7
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		l = N
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b8 + 1
	l = N
U:
	er = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[81])))
	es = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if cc == 0 {
		goto a8
	}
	et = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, l, cb)
	a = m.M
	n = et
a9:
	if n != 0 {
		goto ba
	}
	aG = 0
	o = aG
	p = aG
	q = aG
	r = 1036
	w = l
	goto b
a3:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bT {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bT + 1
bb:
	bU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bU {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bU + 1
bc:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto V
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	bX = b + 64
	L = aC
	D = aD
	bY = 2
	goto a4
a5:
	b3 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= b3 {
		b4 = b3
		goto a6
	}
	S = h
	T = 1036
	goto A
T:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cK + 1
bd:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = m.G21
	if eF == eG {
		goto be
	}
	G = 0
	cP = b + 68
	R = c
	cQ = -2147483646
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eI
	cR = Fn4845(m, R, cP, cQ)
	a = m.M
	if G == 0 {
		goto s
	}
	cS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cS {
		goto s
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cT
	if cT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	cU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cU {
		goto W
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cV
	if cV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	if cR != 0 {
		s = cR
		goto d
	}
	d = 1037
	goto a
a7:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto bg
	}
	eo = m.G15
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, b9, ep)
	a = m.M
	if eq == 0 {
		d = aE
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	ca = Fn4855(m, aF)
	a = m.M
	if ca == 0 {
		d = aE
		goto a
	}
	l = ca
	goto U
a8:
	eu = m.Env.PyObject_GetAttr(m, l, cb)
	a = m.M
	n = eu
	goto a9
ba:
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto X
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	ev = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ew = m.G21
	if ev == ew {
		goto bh
	}
	cj = b + 68
	O = n
	E = 0
	ck = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	i = Fn4845(m, O, cj, ck)
	a = m.M
	if E == 0 {
		goto t
	}
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		goto t
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cm
	if cm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	cn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cn {
		goto Y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = co
	if co != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	if i != 0 {
		goto bj
	}
	d = 1036
	goto a
bh:
	aH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cf {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cf + 1
bk:
	cg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cg {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cg + 1
bl:
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	cj = b + 64
	O = aH
	E = aI
	ck = 2
	goto bi
bj:
	ex = m.G12
	if i == ex {
		goto aa
	}
	ey = m.G11
	if i == ey {
		goto aa
	}
	ez = m.G5
	if i != ez {
		goto bm
	}
aa:
	eA = m.G12
	cq = base.B2i32(i == eA)
bn:
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cr {
		goto ab
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cs
	if cs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	if cq != 0 {
		goto T
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ct {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ct + 1
bo:
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cu {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cu + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	P = m.Env.PyObject_VectorcallMethod(m, eC, b+64, int32(-2147483646), int32(0))
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	if P != 0 {
		goto bq
	}
	aa = c
	ab = 1039
	goto aG
bm:
	cp = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= cp {
		cq = cp
		goto bn
	}
	S = i
	T = 1036
	goto A
bq:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = m.G21
	if eD == eE {
		goto br
	}
	F = 0
	cB = b + 68
	Q = c
	cC = -2147483646
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	cD = Fn4845(m, Q, cB, cC)
	a = m.M
	if F == 0 {
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cE {
		goto u
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cF
	if cF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	cG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cG {
		goto ad
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cH
	if cH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ad:
	cI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cI {
		goto ae
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cJ
	if cJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ae:
	if cD != 0 {
		s = cD
		goto d
	}
	d = 1039
	goto a
br:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cx {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cx + 1
bt:
	cy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cy {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cy + 1
bu:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto af
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	F = aK
	cB = b + 64
	Q = aJ
	cC = 3
	goto bs
be:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cL {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cL + 1
bv:
	cM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cM {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cM + 1
bw:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto ag
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	G = aM
	cP = b + 64
	R = aL
	cQ = 3
	goto bf
}
func Fn5376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, dS, b, bk, aX, aY, bl, aZ, bm, a0, bn, a1, dT, dU, bo, dV int32
	var bp, dW, bq, aB, dX, a2, dY, aC, br, a3, a4, bs, a5, bt, dZ, bu int32
	var d0, bv, ao, d1, bw, bx, d2, d3, d4, Z, d5, by, bz, f, d6, bA int32
	var d7, d8, E, bB, d9, ea, eb, ec, bC, ed, ee, bD, aa, c, bE, bF int32
	var ef, bG, eg, eh, bH, ei, ej, ap, aq, bI, bJ, a6, a7, bK, bL, F int32
	var A, aD, aE, d, bM, bN, bO, bP, ek, el, bQ, em, bR, en, eo, ab int32
	var ep, bS, bT, bU, eq, a8, er, ar, bV, bW, es, et, eu, ev, ew, bX int32
	var e, ex, a9, bY, x, bZ, ey, b0, ez, b1, eA, eB, k, eC, eD, eE int32
	var b2, b3, eF, b4, eG, ba, aF, b5, B, eH, i, b6, b7, b8, b9, eI int32
	var ca, eJ, cb, eK, eL, g, eM, G, cc, eN, cd, eO, eP, eQ, eR, eS int32
	var aG, ce, cf, eT, aH, eU, cg, ch, ci, h, eV, cj, eW, eX, eY, ck int32
	var eZ, e0, cl, e1, e2, e3, cm, H, cn, co, cp, cq, cr, cs, e4, ct int32
	var e5, cu, e6, I, e7, bb, J, e8, cv, bc, cw, bd, cx, e9, K, l int32
	var j, fa, cy, fb, cz, fc, fd, y, fe, cA, ff, cB, fg, fh, cC, aI int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, as, fi, L, C, fj, cL, fk, fl int32
	var fm, fn, fo, be, cM, bf, cN, fp, cO, bg, cP, fq, fr, bh, fs, aJ int32
	var cQ, aK, cR, cS, cT, aL, cU, cV, cW, cX, cY, cZ, c0, aM, c1, c2 int32
	var c3, c4, c5, c6, ft, N, c7, c8, fu, fv, p, c9, da, fw, db, dc int32
	var fx, fy, aN, dd, bi, de, df, dg, fz, fA, dh, fB, di, fC, at, au int32
	var z, av, dj, O, P, Q, R, S, dk, dl, dm, dn, do, fD, fE, q int32
	var n, r, s, t, u, v, w, dp, dq, ac, ad, ae, af, ag, ah, ai int32
	var dr, ds, aw, ax, ay, aO, T, U, dt, du, dv, dw, dx, bj, aj, ak int32
	var al, am, an, dy, dz, V, W, X, Y, dA, dB, dC, dD, o, D, aP int32
	var dE, dF, aQ, dG, dH, aR, dI, dJ, dK, aS, fF, fG, fH, aT, dL, dM int32
	var aU, dN, dO, aV, dP, dQ, dR, az, aA int32
	var fI, fJ int64
	_, _, _ = d1, d4, fH
	aW = 0
	dS = m.G0
	b = dS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bk = m.G1
	fI = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fJ
	if l3 == aW {
		goto K
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto n
	}
	if aX == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 74926
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 24961
	d1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto an
	}
	bw = ao + 7248
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	if l2 < 2 {
		goto ap
	}
	bx = 3
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, ao+94797, b)
	a = m.M
f:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aU == 0 {
		goto o
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dN {
		goto o
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dO
	if dO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
o:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aV == 0 {
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dP {
		goto p
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dQ
	if dQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
p:
	dR = m.G1
	Fn5134(m, dR+74827, 472, dR+2003)
	a = m.M
	az = b
	aA = 0
g:
	m.G0 = az + 96
	return aA
n:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aT == 0 {
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dL {
		goto f
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dM
	if dM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto f
O:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS + 74926
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS + 24961
	fF = m.G10
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, aS+94797, b+32)
	a = m.M
	goto n
d:
	d5 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[86])))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bA == 0 {
		goto ar
	}
	d7 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, f, by)
	a = m.M
	E = d7
as:
	if E != 0 {
		goto at
	}
	bB = m.G1
	Fn5134(m, bB+74827, 473, bB+2003)
	a = m.M
	o = b
	D = 0
h:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+80))
	if aP == 0 {
		goto q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dE {
		goto q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dF
	if dF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if aQ == 0 {
		goto r
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dG {
		goto r
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dH
	if dH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if aR == 0 {
		az = o
		aA = D
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dI {
		az = o
		aA = D
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dJ
	if dJ != 0 {
		az = o
		aA = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	az = o
	aA = D
	goto g
K:
	switch l2 + -2 {
	case 0:
		a3 = aW
		goto P
	case 1:
		goto au
	default:
		goto am
	}
L:
	a1 = 0
	dT = m.G1
	dU = Fn5294(m, l3, l1+l2<<2, b+64, a1, b+80, l2, aX, dT+74926, a1)
	a = m.M
	if dU < a1 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bo != 0 {
		aB = bo
		goto av
	}
	dV = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bp {
		goto aw
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = bp + 1
aw:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	aB = bq
av:
	if 1 < uint32(l2) {
		Z = aB
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if dX == 0 {
		dK = l2
		goto O
	}
	a2 = l2 + 1
	if a2 == 2 {
		Z = aB
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b+80+a2<<2)))
	if dY == 0 {
		dK = a2
		goto O
	}
	Z = aB
	goto d
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bn {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bn + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	goto L
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bm + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	goto M
al:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bl {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bl + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	goto N
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bs {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bs + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bt {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bt + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	if a3 != 0 {
		Z = a3
		goto d
	}
	dZ = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bu {
		goto aC
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bu + 1
aC:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	Z = bv
	goto d
au:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < br {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = br + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	a3 = aC
	goto P
an:
	bw = ao + 7675
	goto ao
ap:
	bx = 2
	goto aq
ar:
	d8 = m.Env.PyObject_GetAttr(m, f, by)
	a = m.M
	E = d8
	goto as
at:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[87])))
	eb = m.Env.PyObject_GetOptionalAttr(m, E, ea, b+64)
	a = m.M
	if eb != 0 {
		goto aE
	}
	ec = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < bC {
		goto aF
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = bC + 1
aF:
	ee = m.G5
	c = ee
aG:
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	ef = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < bG {
		goto aH
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = bG + 1
aH:
	eh = m.G5
	if c != eh {
		goto aI
	}
	N = 0
R:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c7 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c7 + 1
aJ:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	p = m.Env.PyObject_VectorcallMethod(m, fv, b+64, int32(-2147483647), c8)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c9 {
		goto S
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = da
	if da != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	fw = m.G5
	db = 488
	if p == 0 {
		O = fw
		P = db
		Q = b
		R = c
		S = N
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dc {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dc + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aN = m.Env.PyObject_VectorcallMethod(m, fy, b+64, int32(-2147483645), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		goto s
	}
	bi = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		df = bi
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < de {
		goto s
	}
	df = de
aL:
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dg
	if dg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	fz = m.G5
	if aN == 0 {
		O = fz
		P = db
		Q = b
		R = c
		S = N
		goto b
	}
	fA = m.G5
	dh = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < dh {
		at = b
		au = c
		z = aN
		av = N
		goto t
	}
	fB = m.G5
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = di
	if di != 0 {
		at = b
		au = c
		z = aN
		av = N
		goto t
	}
	fC = m.G5
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
	at = b
	au = c
	z = aN
	av = N
t:
	dj = *(*int32)(unsafe.Add(a, uint32(z)))
	if dj <= 1073741823 {
		goto aM
	}
	aj = z
	ak = at
	al = au
	am = z
	an = av
u:
	dy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dy {
		V = aj
		W = ak
		X = am
		Y = an
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dz
	if dz != 0 {
		V = aj
		W = ak
		X = am
		Y = an
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	V = aj
	W = ak
	X = am
	Y = an
v:
	if V == 0 {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	if Y == 0 {
		o = W
		D = X
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dC {
		o = W
		D = X
		goto h
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dD
	if dD != 0 {
		o = W
		D = X
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	o = W
	D = X
	goto h
i:
	if T == 0 {
		goto x
	}
	dt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dt {
		goto x
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = du
	if du != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	if U == 0 {
		goto y
	}
	dv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dv {
		goto y
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dw
	if dw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
y:
	dx = m.G1
	Fn5134(m, dx+74827, aO, dx+2003)
	a = m.M
	bj = 0
	if ax == bj {
		V = aw
		W = b
		X = bj
		Y = ay
		goto v
	}
	aj = aw
	ak = b
	al = ax
	am = bj
	an = ay
	goto u
j:
	dr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dr {
		aw = ac
		ax = ad
		ay = ae
		aO = af
		T = ag
		U = ah
		goto i
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ds
	if ds != 0 {
		aw = ac
		ax = ad
		ay = ae
		aO = af
		T = ag
		U = ah
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aw = ac
	ax = ad
	ay = ae
	aO = af
	T = ag
	U = ah
	goto i
a:
	dp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dp {
		goto T
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dq
	if dq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	if w == 0 {
		aw = q
		ax = r
		ay = s
		aO = t
		T = u
		U = v
		goto i
	}
	ac = q
	ad = r
	ae = s
	af = t
	ag = u
	ah = v
	ai = w
	goto j
aE:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bD != 0 {
		c = bD
		goto aG
	}
	aa = 0
	q = aa
	n = E
	r = aa
	s = aa
	t = 473
	u = aa
	v = aa
	w = aa
	goto a
U:
	fD = *(*int32)(unsafe.Add(a, uint32(do)))
	m.Env.PyErr_SetString(m, fD, dl)
	a = m.M
	fE = m.G5
	q = fE
	n = i
	r = c
	s = d
	t = G
	u = dm
	v = dn
	w = e
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(z))) = dj + 1
	aj = z
	ak = at
	al = au
	am = z
	an = av
	goto u
b:
	dk = m.G1
	Fn5134(m, dk+74827, P, dk+2003)
	a = m.M
	aj = O
	ak = Q
	al = R
	am = 0
	an = S
	goto u
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
aN:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ej = m.G21
	if ei == ej {
		goto aO
	}
	F = c
	A = 0
	aD = b + 68
	aE = -2147483646
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	d = Fn5122(m, F, aD, aE)
	a = m.M
	if A == 0 {
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bM {
		goto A
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bN
	if bN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	ek = m.G5
	if d != 0 {
		goto aP
	}
	O = ek
	P = 476
	Q = b
	R = c
	S = 0
	goto b
aO:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bI {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bI + 1
aQ:
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bJ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bJ + 1
aR:
	a6 = 3
	a7 = b + 64
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		F = ap
		A = aq
		aD = a7
		aE = a6
		goto z
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		F = ap
		A = aq
		aD = a7
		aE = a6
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	F = ap
	A = aq
	aD = a7
	aE = a6
	goto z
aP:
	el = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[86])))
	em = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bR == 0 {
		goto aS
	}
	en = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, f, bQ)
	a = m.M
	ab = en
aT:
	ep = m.G5
	if ab != 0 {
		goto aU
	}
	O = ep
	P = 477
	Q = b
	R = c
	S = d
	goto b
aS:
	eo = m.Env.PyObject_GetAttr(m, f, bQ)
	a = m.M
	ab = eo
	goto aT
aU:
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bS {
		goto W
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bT
	if bT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
W:
	if d == ab {
		N = d
		goto R
	}
	bU = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[89])))
	a8 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[90])))
	er = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, eq, a8, er)
	a = m.M
	if ar == 0 {
		goto aV
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bV {
		e = ar
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bV + 1
	e = ar
X:
	ex = m.G5
	a9 = 480
	bY = 0
	x = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if x != 0 {
		goto aW
	}
	ac = ex
	ad = c
	ae = d
	af = a9
	ag = 0
	ah = bY
	ai = e
	goto j
aV:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto Y
	}
	es = m.G15
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.G5
	ev = m.Env.PyErr_GivenExceptionMatches(m, bW, et)
	a = m.M
	if ev != 0 {
		goto aX
	}
	O = eu
	P = 480
	Q = b
	R = c
	S = d
	goto b
Y:
	ew = m.G5
	bX = Fn5132(m, a8)
	a = m.M
	if bX != 0 {
		e = bX
		goto X
	}
	O = ew
	P = 480
	Q = b
	R = c
	S = d
	goto b
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aW:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = d
	ey = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[91])))
	ez = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if b1 == 0 {
		goto aZ
	}
	eA = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, f, b0)
	a = m.M
	k = eA
a0:
	eC = m.G5
	if k == 0 {
		ac = eC
		ad = c
		ae = d
		af = a9
		ag = x
		ah = bY
		ai = e
		goto j
	}
	eD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eE = m.G31
	if eD != eE {
		goto a1
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b2 <= 1073741823 {
		goto a2
	}
	B = k
B:
	eH = m.G5
	i = m.Env.PyNumber_Add(m, x, B)
	a = m.M
	if i == 0 {
		ac = eH
		ad = c
		ae = d
		af = a9
		ag = x
		ah = B
		ai = e
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b6 {
		goto Z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto aa
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b9
	if b9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	eI = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[92])))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if cb == 0 {
		goto a3
	}
	eK = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, f, ca)
	a = m.M
	g = eK
a4:
	eM = m.G5
	G = 480
	if g != 0 {
		goto a5
	}
	cc = 0
	q = eM
	n = i
	r = c
	s = d
	t = G
	u = cc
	v = cc
	w = e
	goto a
aZ:
	eB = m.Env.PyObject_GetAttr(m, f, b0)
	a = m.M
	k = eB
	goto a0
ab:
	if 1073741823 < ba {
		B = aF
		goto B
	}
	b5 = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		B = aF
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	B = aF
	goto B
a1:
	eF = m.G5
	b4 = m.Env.PySequence_Tuple(m, k)
	a = m.M
	if b4 != 0 {
		goto a6
	}
	q = eF
	n = k
	r = c
	s = d
	t = 480
	u = x
	v = 0
	w = e
	goto a
a2:
	b3 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = b3
	ba = b3
	aF = k
	goto ab
a6:
	eG = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = eG
	aF = b4
	goto ab
a3:
	eL = m.Env.PyObject_GetAttr(m, f, ca)
	a = m.M
	g = eL
	goto a4
a5:
	eN = m.G1
	cd = m.G5
	eO = m.G10
	if g == cd {
		dl = eN + 55662
		dm = cd
		dn = 0
		do = eO
		goto U
	}
	eP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eQ = m.G9
	if eP != eQ {
		goto a7
	}
	eR = *(*int32)(unsafe.Add(a, uint32(g)))
	if eR != 1 {
		goto a8
	}
	h = g
e:
	eV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eV)+64))
	if cj == 0 {
		goto a9
	}
	eW = m.G1
	eX = m.G5
	eY = m.Env.Py_EnterRecursiveCall(m, eW+12646)
	a = m.M
	if eY == 0 {
		goto ba
	}
	q = eX
	n = i
	r = c
	s = d
	t = G
	u = 0
	v = h
	w = e
	goto a
ac:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = ci
	goto e
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eT = m.G9
	aH = Fn5122(m, eT, b+68, -2147483647)
	a = m.M
	eU = m.G5
	if aH != 0 {
		goto bb
	}
	q = eU
	n = i
	r = c
	s = d
	t = G
	u = g
	v = 0
	w = e
	goto a
a8:
	eS = m.G5
	aG = m.Env.PyDict_Copy(m, g)
	a = m.M
	if aG == 0 {
		q = eS
		n = i
		r = c
		s = d
		t = G
		u = g
		v = 0
		w = e
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ce {
		h = aG
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	if cf == 0 {
		ci = aG
		goto ac
	}
	h = aG
	goto e
bb:
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		h = aH
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		h = aH
		goto e
	}
	ci = aH
	goto ac
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto ae
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cp {
		goto af
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cq
	if cq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	e4 = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < ct {
		goto ah
	}
	e5 = m.G5
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = cu
	if cu != 0 {
		goto ah
	}
	e6 = m.G5
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
ah:
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(I)+92))
	bb = e7
bc:
	J = *(*int32)(unsafe.Add(a, uint32(bb)))
	if J == 0 {
		goto bd
	}
	e8 = m.G5
	if J != e8 {
		goto be
	}
bd:
	cv = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if cv != 0 {
		bb = cv
		goto bc
	}
	bc = 0
	K = bc
	l = bc
	j = bc
bf:
	fa = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[93])))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if cz == 0 {
		goto bg
	}
	fc = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, d, cy)
	a = m.M
	y = fc
bh:
	if y == 0 {
		goto k
	}
	fe = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[93])))
	ff = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ff)+76))
	if cB == 0 {
		goto bi
	}
	fg = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, H, cA, y)
	a = m.M
	cC = fg
bj:
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if cC < 0 {
		goto bk
	}
	if 1073741823 < aI {
		goto ai
	}
	cD = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cD
	if cD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ai:
	if j == 0 {
		goto C
	}
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto C
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if K == 0 {
		goto D
	}
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if l == 0 {
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto c
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto c
	}
bl:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	ft = m.G5
	if H != ft {
		at = b
		au = c
		z = H
		av = d
		goto t
	}
	N = d
	goto R
a9:
	e3 = m.G5
	cm = m.Env.PyObject_Call(m, e, i, h)
	a = m.M
	if cm != 0 {
		H = cm
		goto ad
	}
	q = e3
	n = i
	r = c
	s = d
	t = G
	u = 0
	v = h
	w = e
	goto a
ba:
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, e, i, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ck != 0 {
		H = ck
		goto ad
	}
	eZ = m.G1
	e0 = m.G5
	cl = 0
	e1 = m.G14
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 != 0 {
		q = e0
		n = i
		r = c
		s = d
		t = G
		u = cl
		v = h
		w = e
		goto a
	}
	dl = eZ + 45831
	dm = cl
	dn = h
	do = e1
	goto U
be:
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cw {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cw + 1
bm:
	bd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cx {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cx + 1
bn:
	e9 = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	K = J
	l = e9
	j = bd
	goto bf
bg:
	fd = m.Env.PyObject_GetAttr(m, d, cy)
	a = m.M
	y = fd
	goto bh
k:
	as = *(*int32)(unsafe.Add(a, uint32(I)+88))
	fi = m.G4
	if as == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(as)+4))
	C = *(*int32)(unsafe.Add(a, uint32(fi)))
	if L != C {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = 0
	aK = as
bp:
	cR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cR {
		goto E
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
E:
	cT = *(*int32)(unsafe.Add(a, uint32(I)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = K
	if aL == 0 {
		goto F
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cU {
		goto F
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cV
	if cV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
F:
	if j == 0 {
		goto G
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		goto G
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cX
	if cX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	if l == 0 {
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cY {
		goto c
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cZ
	if cZ == 0 {
		goto bl
	}
	goto c
bi:
	fh = m.Env.PyObject_SetAttr(m, H, cA, y)
	a = m.M
	cC = fh
	goto bj
bk:
	if 1073741823 < aI {
		goto k
	}
	cK = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto k
l:
	c0 = *(*int32)(unsafe.Add(a, uint32(I)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = K
	if aM == 0 {
		goto H
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c1 {
		goto H
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = c2
	if c2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
H:
	if j == 0 {
		goto I
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c3 {
		goto I
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c4
	if c4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if l == 0 {
		goto J
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c5 {
		goto J
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c6
	if c6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	O = H
	P = 482
	Q = b
	R = c
	S = d
	goto b
bo:
	fj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fj)+84))
	if cL&67108864 == 0 {
		goto bq
	}
	fk = Fn5141(m, L, C)
	a = m.M
	bh = fk
aj:
	if bh == 0 {
		goto l
	}
	fs = *(*int32)(unsafe.Add(a, uint32(I)+88))
	aJ = fs
ak:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = cQ
	if aJ == cQ {
		goto E
	}
	aK = aJ
	goto bp
bq:
	fl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+84))
	if -1 < fm {
		goto m
	}
	if -1 < cL {
		goto m
	}
	fn = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if fn&1073741824 == 0 {
		goto m
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if fo&64 == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if be == 0 {
		goto br
	}
	cM = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if cM < 1 {
		goto l
	}
	bf = be + 16
	cN = cM
bs:
	fp = *(*int32)(unsafe.Add(a, uint32(bf)))
	if fp == C {
		aJ = as
		goto ak
	}
	cO = cN + -1
	if cO == 0 {
		goto l
	}
	bf = bf + 4
	cN = cO
	goto bs
m:
	fr = m.Env.PyErr_GivenExceptionMatches(m, L, C)
	a = m.M
	bh = fr
	goto aj
br:
	bg = L
bt:
	if bg == 0 {
		goto bu
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bg)+128))
	if cP != C {
		bg = cP
		goto bt
	}
	aJ = as
	goto ak
bu:
	fq = m.G18
	bh = base.B2i32(C == fq)
	goto aj
}
func Fn5450(m *base.Module) int32 {
	a := m.M
	var aW, b, V, c, e, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, W, J, bc, bd, be, bf, bg, X, o, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, Y, f, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, Z, g, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, aa, B, bO, bP, bQ, bR, bS, bT, ab, C, bU, bV, bW, bX int32
	var bY, bZ, ac, t, b0, b1, b2, b3, b4, b5, ad, p, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, ae, h, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, af, z, cq, cr, cs, ct, cu, cv, cw, ag, K, cx, cy, cz int32
	var cA, cB, ah, q, cC, cD, cE, cF, cG, cH, cI, cJ, cK, ai, j, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aj, k, cW, cX, cY, cZ int32
	var c0, c1, ak, c2, c3, c4, c5, al, r, c6, c7, c8, c9, da, db, dc int32
	var dd, de, am, u, df, dg, dh, di, dj, dk, dl, dm, an, D, dn, do int32
	var dp, dq, dr, ds, ao, A, dt, du, dv, dw, dx, dy, dz, ap, E, dA int32
	var dB, dC, dD, dE, dF, aq, F, dG, dH, dI, dJ, dK, dL, ar, L, dM int32
	var dN, dO, dP, dQ, as, N, dR, dS, dT, dU, dV, at, G, dW, dX, dY int32
	var dZ, d0, d1, au, d, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, eh, ei, ej, ek, av, l, el, em, en, eo, ep, eq int32
	var er, es, et, eu, aw, s, ev, ew, ex, ey, ez, eA, eB, eC, eD, ax int32
	var O, eE, eF, eG, eH, eI, ay, P, eJ, eK, eL, eM, eN, az, H, eO int32
	var eP, eQ, eR, eS, eT, aA, Q, eU, eV, eW, eX, eY, aB, v, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, aC, I, e7, aD, e8, e9, fa, aE, w, fb int32
	var fc, aF, fd, fe, ff, fg, aG, x, fh, fi, aH, fj, fk, fl, fm, aI int32
	var n, fn, fo, fp, fq, aJ, fr, fs, ft, fu, aK, i, fv, fw, fx, fy int32
	var fz, aL, aM, fA, fB, fC, fD, aN, y, fE, fF, fG, aO, fH, fI, fJ int32
	var fK, aP, R, fL, fM, fN, fO, fP, aQ, aR, aS, T, aT, U, aU, aV int32
	var S int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY int64
	aW = m.G0
	b = aW - 240
	m.G0 = b
	V = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		S = V
		goto b
	}
	e = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	W = Fn5478(m, b+156, b+160, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109]))) = W
	if W == 0 {
		goto a
	}
	J = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[106])))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[112])))
	bg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[113])))
	X = Fn5478(m, b+152, b+160, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[114]))) = X
	if X == 0 {
		goto a
	}
	o = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106])))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	Y = Fn5478(m, b+148, b+160, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119]))) = Y
	if Y == 0 {
		goto a
	}
	f = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	Z = Fn5478(m, b+144, b+160, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128]))) = Z
	if Z == 0 {
		goto a
	}
	g = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bN
	aa = Fn5478(m, b+140, b+160, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135]))) = aa
	if aa == 0 {
		goto a
	}
	B = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[106])))
	bS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[138])))
	bT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[139])))
	ab = Fn5478(m, b+136, b+160, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[140]))) = ab
	if ab == 0 {
		goto a
	}
	C = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[106])))
	bY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[142])))
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[143])))
	ac = Fn5478(m, b+132, b+160, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[144]))) = ac
	if ac == 0 {
		goto a
	}
	t = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b1
	fQ = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fR
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[106])))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[148])))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[149])))
	ad = Fn5478(m, b+128, b+160, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[150]))) = ad
	if ad == 0 {
		goto a
	}
	p = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	ae = Fn5478(m, b+124, b+160, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157]))) = ae
	if ae == 0 {
		goto a
	}
	h = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ch
	fS = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = fS
	ci = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cp
	af = Fn5478(m, b+120, b+160, co, cn, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165]))) = af
	if af == 0 {
		goto a
	}
	z = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	cv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[168])))
	cw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[169])))
	ag = Fn5478(m, b+116, b+160, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[170]))) = ag
	if ag == 0 {
		goto a
	}
	K = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[106])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[112])))
	cB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[113])))
	ah = Fn5478(m, b+112, b+160, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[172]))) = ah
	if ah == 0 {
		goto a
	}
	q = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[106])))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[174])))
	cK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[175])))
	ai = Fn5478(m, b+108, b+160, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[176]))) = ai
	if ai == 0 {
		goto a
	}
	j = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178])))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[179])))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cV
	aj = Fn5478(m, b+104, b+160, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181]))) = aj
	if aj == 0 {
		goto a
	}
	k = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c1
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ak
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[183])))
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
	al = Fn5478(m, b+100, b+160, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185]))) = al
	if al == 0 {
		goto a
	}
	r = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = da
	db = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	dd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[187])))
	de = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[188])))
	am = Fn5478(m, b+96, b+160, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[189]))) = am
	if am == 0 {
		goto a
	}
	u = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[106])))
	dl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[191])))
	dm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[192])))
	an = Fn5478(m, b+92, b+160, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[193]))) = an
	if an == 0 {
		goto a
	}
	D = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[106])))
	dr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[195])))
	ds = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[196])))
	ao = Fn5478(m, b+88, b+160, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[197]))) = ao
	if ao == 0 {
		goto a
	}
	A = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[106])))
	dy = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[200])))
	dz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[201])))
	ap = Fn5478(m, b+84, b+160, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[202]))) = ap
	if ap == 0 {
		goto a
	}
	E = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[106])))
	dE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[204])))
	dF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[205])))
	aq = Fn5478(m, b+80, b+160, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[206]))) = aq
	if aq == 0 {
		goto a
	}
	F = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[106])))
	dK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[209])))
	dL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[210])))
	ar = Fn5478(m, b+76, b+160, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[211]))) = ar
	if ar == 0 {
		goto a
	}
	L = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[106])))
	dP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[213])))
	dQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[214])))
	as = Fn5478(m, b+72, b+160, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[215]))) = as
	if as == 0 {
		goto a
	}
	N = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[106])))
	dU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[217])))
	dV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[218])))
	at = Fn5478(m, b+68, b+160, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[219]))) = at
	if at == 0 {
		goto a
	}
	G = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[106])))
	d0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[222])))
	d1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[223])))
	au = Fn5478(m, b+64, b+160, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[224]))) = au
	if au == 0 {
		goto a
	}
	d = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d8
	fT = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = fT
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	ej = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	av = Fn5478(m, b+60, b+160, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242]))) = av
	if av == 0 {
		goto a
	}
	l = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = el
	em = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = em
	en = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[247])))
	eu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[248])))
	aw = Fn5478(m, b+56, b+160, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[249]))) = aw
	if aw == 0 {
		goto a
	}
	s = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[106])))
	eC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[253])))
	eD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[254])))
	ax = Fn5478(m, b+52, b+160, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[255]))) = ax
	if ax == 0 {
		goto a
	}
	O = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[106])))
	eH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[257])))
	eI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[258])))
	ay = Fn5478(m, b+48, b+160, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[259]))) = ay
	if ay == 0 {
		goto a
	}
	P = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[106])))
	eM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[261])))
	eN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[258])))
	az = Fn5478(m, b+44, b+160, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[262]))) = az
	if az == 0 {
		goto a
	}
	H = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[106])))
	eS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[265])))
	eT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[258])))
	aA = Fn5478(m, b+40, b+160, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[266]))) = aA
	if aA == 0 {
		goto a
	}
	Q = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[106])))
	eX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[268])))
	eY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[258])))
	aB = Fn5478(m, b+36, b+160, eW, eX, eY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[269]))) = aB
	if aB == 0 {
		goto a
	}
	v = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106])))
	e5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[272])))
	e6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[273])))
	aC = Fn5478(m, b+32, b+160, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[274]))) = aC
	if aC == 0 {
		goto a
	}
	I = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e7
	aD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	e8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e8
	fU = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = base.I64_rotl(fU, int64(32))
	e9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[106])))
	fa = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[277])))
	aE = Fn5478(m, b+28, b+160, e9, aD, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[278]))) = aE
	if aE == 0 {
		goto a
	}
	w = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fb
	fV = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fV
	fc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fc
	aF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aF
	fd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[106])))
	ff = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[281])))
	fg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[282])))
	aG = Fn5478(m, b+24, b+160, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[283]))) = aG
	if aG == 0 {
		goto a
	}
	x = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fh
	fW = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fW
	fi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fi
	aH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aH
	fj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[106])))
	fl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[285])))
	fm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[286])))
	aI = Fn5478(m, b+20, b+160, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[287]))) = aI
	if aI == 0 {
		goto a
	}
	n = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fn
	fX = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fX
	fo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fq
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aJ
	fr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	ft = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[290])))
	fu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[291])))
	aK = Fn5478(m, b+16, b+160, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[292]))) = aK
	if aK == 0 {
		goto a
	}
	i = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fv
	fY = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fY
	fw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fz
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aM
	fA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[295])))
	fD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[296])))
	aN = Fn5478(m, b+12, b+160, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[297]))) = aN
	if aN == 0 {
		goto a
	}
	y = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fG
	aO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	fH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[106])))
	fJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[261])))
	fK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[300])))
	aP = Fn5478(m, b+8, b+160, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[301]))) = aP
	if aP == 0 {
		goto a
	}
	R = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[106])))
	fO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[268])))
	fP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[303])))
	aQ = Fn5478(m, b+4, b+160, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[304]))) = aQ
	if aQ == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		S = 0
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	T = 0
	if aS == T {
		aV = T
		goto c
	}
	S = T
b:
	m.G0 = b + 240
	return S
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	S = aV
	goto b
a:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		S = V
		goto b
	}
	U = -1
	aU = aT + U
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		S = U
		goto b
	}
	aV = U
	goto c
}
func Fn8718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var di, b, z, dj, ah, ai, aC, dk, dl, aD, dm, aE, dn, aF, aj, aG int32
	var do, aH, dp, aI, ak, aJ, dq, aK, dr, aL, al, aM, ds, aN, dt, aO int32
	var am, aP, du, aQ, dv, aR, an, aS, dw, aT, dx, aU, ao, aV, dy, aW int32
	var dz, aX, ap, dA, G, dB, dC, dD, H, aY, aZ, aq, a0, dE, x, dF int32
	var a1, a2, dG, a3, dH, dI, a4, ar, dJ, dK, dL, dM, a5, dN, dO, dP int32
	var I, dQ, a6, dR, t, dS, J, g, h, e, K, L, N, dT, a7, c int32
	var dU, a8, dV, O, dW, dX, dY, P, a9, ba, Q, bb, bc, R, bd, be int32
	var S, bf, bg, T, bh, bi, U, bj, bk, V, bl, bm, bn, dZ, bo, bp int32
	var d0, d1, d2, d3, bq, br, bs, as, bt, at, bu, o, d4, bv, d5, bw int32
	var d6, d7, bx, by, bz, d8, d9, ea, eb, bA, bB, bC, au, bD, bE, av int32
	var p, ec, bF, ed, bG, ee, ef, bH, bI, bJ, eg, eh, ei, ej, bK, bL int32
	var bM, bN, ek, aw, el, A, bO, bP, em, en, eo, bQ, l, ep, bR, eq int32
	var bS, er, es, i, bT, bU, B, f, et, bV, eu, bW, ev, ew, bX, bY int32
	var bZ, ex, b0, ey, b1, ez, eA, b2, eB, b3, eC, b4, eD, eE, b5, eF int32
	var b6, eG, b7, eH, eI, b8, b9, eJ, ax, eK, C, ca, cb, eL, eM, eN int32
	var cc, q, eO, cd, eP, ce, eQ, eR, cf, cg, ch, ci, eS, ay, eT, D int32
	var cj, ck, eU, eV, eW, cl, r, eX, cm, eY, cn, eZ, e0, co, cp, cq int32
	var e1, e2, u, e3, cr, e4, cs, e5, e6, ct, cu, cv, v, e7, cw, e8 int32
	var cx, e9, fa, cy, cz, cA, fb, fc, s, fd, cB, fe, cC, ff, fg, n int32
	var cD, cE, fh, fi, az, aA, cF, cG, cH, cI, E, cJ, aB, cK, w, cL int32
	var cM, fj, cN, fk, cO, fl, fm, cP, cQ, cR, cS, cT, cU, W, X, cV int32
	var cW, j, k, cX, cY, cZ, c0, d, c1, y, Y, c2, c3, Z, c4, c5 int32
	var aa, c6, c7, ab, c8, c9, ac, da, db, ad, dc, dd, ae, de, df, af int32
	var dg, dh, F int32
	var ag, fn, fo, fp, fq int64
	_, _ = dD, dY
	di = m.G0
	b = di - 144
	m.G0 = b
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	z = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dj
	fn = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fq
	if l3 == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto f
	}
	if ah == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 95378
	dW = m.G10
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, O+94797, b)
	a = m.M
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if P == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Q == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bb {
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bc
	if bc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if R == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if S == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if T == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if U == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if V == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	bn = m.G1
	Fn8610(m, bn+71838, 296, bn+2627)
	a = m.M
	F = 0
e:
	m.G0 = b + 144
	return F
x:
	bp = 0
	if bp <= bo {
		goto ad
	}
	d = 339
a:
	c1 = m.G1
	Fn8610(m, c1+71838, d, c1+2627)
	a = m.M
	y = bp
y:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Y == 0 {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c2 {
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c3
	if c3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Z == 0 {
		goto o
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c4 {
		goto o
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c5
	if c5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aa == 0 {
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c6 {
		goto p
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c7
	if c7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
p:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ab == 0 {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c8 {
		goto q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c9
	if c9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ac == 0 {
		goto r
	}
	da = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < da {
		goto r
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = db
	if db != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ad == 0 {
		goto s
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dc {
		goto s
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd
	if dd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ae == 0 {
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < de {
		goto t
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = df
	if df != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if af == 0 {
		F = y
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dg {
		F = y
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dh
	if dh != 0 {
		F = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	F = y
	goto e
ae:
	dZ = m.Env.PyObject_SetAttr(m, c, a7, K)
	a = m.M
	bo = dZ
	goto x
u:
	dT = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[310])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dU)+76))
	if a8 == 0 {
		goto ae
	}
	dV = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a7, K)
	a = m.M
	bo = dV
	goto x
v:
	if l2 != 1 {
		goto ac
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a0 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	dE = m.G5
	x = *(*int32)(unsafe.Add(a, uint32(dE)))
	if x < 1073741824 {
		goto ag
	}
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dF
ah:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	dG = *(*int32)(unsafe.Add(a, uint32(a2)))
	ar = dG
ai:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dJ
	if 1073741823 < ar {
		goto z
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = ar + 1
z:
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < a5 {
		goto aj
	}
	dN = m.G12
	*(*int32)(unsafe.Add(a, uint32(dN))) = a5 + 1
aj:
	dO = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dO
	dP = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(dP)))
	if I < 1073741824 {
		goto ak
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dQ
A:
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	dS = m.G12
	J = t
	g = t
	h = t
	e = t
	K = t
	L = dS
	N = t
	goto u
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ
	if aZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
w:
	dk = m.G1
	dl = Fn8688(m, l3, l1+l2<<2, b+64, b+112, l2, ah, dk+74495)
	a = m.M
	if dl < 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aD != 0 {
		aj = aD
		goto al
	}
	dm = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aE {
		goto am
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aE + 1
am:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	aj = aF
al:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG != 0 {
		ak = aG
		goto an
	}
	do = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < aH {
		goto ao
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = aH + 1
ao:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	ak = aI
an:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ != 0 {
		al = aJ
		goto ap
	}
	dq = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aK {
		goto aq
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aK + 1
aq:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	al = aL
ap:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aM != 0 {
		am = aM
		goto ar
	}
	ds = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < aN {
		goto as
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = aN + 1
as:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	am = aO
ar:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP != 0 {
		an = aP
		goto at
	}
	du = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aQ {
		goto au
	}
	dv = m.G12
	*(*int32)(unsafe.Add(a, uint32(dv))) = aQ + 1
au:
	aR = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	an = aR
at:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aS != 0 {
		ao = aS
		goto av
	}
	dw = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < aT {
		goto aw
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = aT + 1
aw:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	ao = aU
av:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aV != 0 {
		ap = aV
		goto ax
	}
	dy = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aW {
		goto ay
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = aW + 1
ay:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	ap = aX
ax:
	if l2 != 0 {
		J = ap
		g = ak
		h = al
		e = am
		K = aj
		L = an
		N = ao
		goto u
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dA != 0 {
		J = ap
		g = ak
		h = al
		e = am
		K = aj
		L = an
		N = ao
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 95378
	dB = m.G10
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, G+94797, b+32)
	a = m.M
	goto f
ab:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aC {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aC + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	goto w
aA:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = x + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	if x < 1073741822 {
		goto aB
	}
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dH
	goto z
ag:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	if x != 1073741823 {
		goto aA
	}
	goto ah
aB:
	dI = m.G5
	a4 = x + 3
	*(*int32)(unsafe.Add(a, uint32(dI))) = a4
	ar = a4
	goto ai
ak:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a6
	if I == 1073741823 {
		goto A
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = I + 2
	goto A
ad:
	d0 = m.G12
	if g == d0 {
		goto B
	}
	d1 = m.G11
	if g == d1 {
		goto B
	}
	d2 = m.G5
	if g != d2 {
		goto aC
	}
B:
	d3 = m.G12
	br = base.B2i32(g == d3)
aD:
	if br == 0 {
		goto aE
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if bs < 1073741824 {
		at = g
		bu = bs
		goto C
	}
	o = g
D:
	d4 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[311])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if bw == 0 {
		goto aF
	}
	d6 = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, o)
	a = m.M
	bx = d6
aG:
	if 0 <= bx {
		goto aH
	}
	j = 340
	k = o
b:
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cX {
		d = j
		goto a
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cY
	if cY != 0 {
		d = j
		goto a
	}
	cZ = j
	c0 = k
aI:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	d = cZ
	goto a
aC:
	bq = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aD
	}
	d = 340
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(at))) = bu + 1
	o = at
	goto D
aE:
	as = m.G33
	bt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bt {
		o = as
		goto D
	}
	at = as
	bu = bt
	goto C
aF:
	d7 = m.Env.PyObject_SetAttr(m, c, bv, o)
	a = m.M
	bx = d7
	goto aG
aH:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto E
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	d8 = m.G12
	if h == d8 {
		goto F
	}
	d9 = m.G11
	if h == d9 {
		goto F
	}
	ea = m.G5
	if h != ea {
		goto aJ
	}
F:
	eb = m.G12
	bB = base.B2i32(h == eb)
aK:
	if bB == 0 {
		goto aL
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if bC < 1073741824 {
		bE = bC
		av = h
		goto G
	}
	p = h
H:
	ec = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[312])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if bG == 0 {
		goto aM
	}
	ee = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, c, bF, p)
	a = m.M
	bH = ee
aN:
	if 0 <= bH {
		goto aO
	}
	j = 341
	k = p
	goto b
aJ:
	bA = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bA {
		bB = bA
		goto aK
	}
	d = 341
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(av))) = bE + 1
	p = av
	goto H
aL:
	au = m.G34
	bD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bD {
		p = au
		goto H
	}
	bE = bD
	av = au
	goto G
aM:
	ef = m.Env.PyObject_SetAttr(m, c, bF, p)
	a = m.M
	bH = ef
	goto aN
aO:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	eg = m.G12
	if e == eg {
		goto J
	}
	eh = m.G11
	if e == eh {
		goto J
	}
	ei = m.G5
	if e != ei {
		goto aP
	}
J:
	ej = m.G12
	bL = base.B2i32(e == ej)
aQ:
	if bL == 0 {
		goto aR
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bM + 1
	f = e
c:
	et = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[313])))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eu)+76))
	if bW == 0 {
		goto aS
	}
	ev = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, c, bV, f)
	a = m.M
	bX = ev
aT:
	if 0 <= bX {
		goto aU
	}
	j = 342
	k = f
	goto b
aP:
	bK = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bK {
		bL = bK
		goto aQ
	}
	d = 342
	goto a
K:
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cV {
		d = W
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cW
	if cW != 0 {
		d = W
		goto a
	}
	cZ = W
	c0 = X
	goto aI
aR:
	bN = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[314])))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[315])))
	el = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ek, aw, el)
	a = m.M
	if A == 0 {
		goto aV
	}
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bO {
		l = A
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bO + 1
	l = A
L:
	ep = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[316])))
	eq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bS == 0 {
		goto aW
	}
	er = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, l, bR)
	a = m.M
	i = er
aX:
	if i != 0 {
		goto aY
	}
	W = 342
	X = l
	goto K
aV:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto M
	}
	em = m.G15
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_GivenExceptionMatches(m, bP, en)
	a = m.M
	if eo != 0 {
		goto aZ
	}
	d = 342
	goto a
M:
	bQ = Fn8632(m, aw)
	a = m.M
	if bQ != 0 {
		l = bQ
		goto L
	}
	d = 342
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aW:
	es = m.Env.PyObject_GetAttr(m, l, bR)
	a = m.M
	i = es
	goto aX
aY:
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto N
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bU
	if bU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	if B == 1073741823 {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		f = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = i
	goto c
aS:
	ew = m.Env.PyObject_SetAttr(m, c, bV, f)
	a = m.M
	bX = ew
	goto aT
aU:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	ex = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[317])))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ey)+76))
	if b1 == 0 {
		goto a0
	}
	ez = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, c, b0, L)
	a = m.M
	b2 = ez
a1:
	if 0 <= b2 {
		goto a2
	}
	d = 343
	goto a
a0:
	eA = m.Env.PyObject_SetAttr(m, c, b0, L)
	a = m.M
	b2 = eA
	goto a1
a2:
	eB = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[318])))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eC)+76))
	if b4 == 0 {
		goto a3
	}
	eD = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, c, b3, N)
	a = m.M
	b5 = eD
a4:
	if 0 <= b5 {
		goto a5
	}
	d = 344
	goto a
a3:
	eE = m.Env.PyObject_SetAttr(m, c, b3, N)
	a = m.M
	b5 = eE
	goto a4
a5:
	eF = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[319])))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eG)+76))
	if b7 == 0 {
		goto a6
	}
	eH = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, c, b6, J)
	a = m.M
	b8 = eH
a7:
	if 0 <= b8 {
		goto a8
	}
	d = 345
	goto a
a6:
	eI = m.Env.PyObject_SetAttr(m, c, b6, J)
	a = m.M
	b8 = eI
	goto a7
a8:
	b9 = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[314])))
	ax = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[320])))
	eK = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, ax, eK)
	a = m.M
	if C == 0 {
		goto a9
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ca {
		q = C
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ca + 1
	q = C
P:
	eO = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[321])))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eP)+76))
	if ce == 0 {
		goto ba
	}
	eQ = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, c, cd, q)
	a = m.M
	cf = eQ
bb:
	if 0 <= cf {
		goto bc
	}
	j = 346
	k = q
	goto b
a9:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto Q
	}
	eL = m.G15
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, cb, eM)
	a = m.M
	if eN != 0 {
		goto bd
	}
	d = 346
	goto a
Q:
	cc = Fn8632(m, ax)
	a = m.M
	if cc != 0 {
		q = cc
		goto P
	}
	d = 346
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
ba:
	eR = m.Env.PyObject_SetAttr(m, c, cd, q)
	a = m.M
	cf = eR
	goto bb
bc:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto R
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	ci = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[314])))
	ay = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[322])))
	eT = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, eS, ay, eT)
	a = m.M
	if D == 0 {
		goto be
	}
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cj {
		r = D
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cj + 1
	r = D
S:
	eX = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[323])))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eY)+76))
	if cn == 0 {
		goto bf
	}
	eZ = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, c, cm, r)
	a = m.M
	co = eZ
bg:
	if 0 <= co {
		goto bh
	}
	j = 347
	k = r
	goto b
be:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto T
	}
	eU = m.G15
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, ck, eV)
	a = m.M
	if eW != 0 {
		goto bi
	}
	d = 347
	goto a
T:
	cl = Fn8632(m, ay)
	a = m.M
	if cl != 0 {
		r = cl
		goto S
	}
	d = 347
	goto a
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
bf:
	e0 = m.Env.PyObject_SetAttr(m, c, cm, r)
	a = m.M
	co = e0
	goto bg
bh:
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto U
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[324])))
	u = Fn8614(m, e2)
	a = m.M
	if u == 0 {
		d = 348
		goto a
	}
	e3 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[325])))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(e4)+76))
	if cs == 0 {
		goto bj
	}
	e5 = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, c, cr, u)
	a = m.M
	ct = e5
bk:
	if 0 <= ct {
		goto bl
	}
	j = 348
	k = u
	goto b
bj:
	e6 = m.Env.PyObject_SetAttr(m, c, cr, u)
	a = m.M
	ct = e6
	goto bk
bl:
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cu {
		goto V
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cv
	if cv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		d = 349
		goto a
	}
	e7 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[326])))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(e8)+76))
	if cx == 0 {
		goto bm
	}
	e9 = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, c, cw, v)
	a = m.M
	cy = e9
bn:
	if 0 <= cy {
		goto bo
	}
	j = 349
	k = v
	goto b
bm:
	fa = m.Env.PyObject_SetAttr(m, c, cw, v)
	a = m.M
	cy = fa
	goto bn
bo:
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cz {
		goto W
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[327])))
	s = Fn8614(m, fc)
	a = m.M
	if s == 0 {
		d = 350
		goto a
	}
	fd = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[328])))
	fe = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cC == 0 {
		goto bp
	}
	ff = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, s, cB)
	a = m.M
	n = ff
bq:
	if n != 0 {
		goto br
	}
	W = 350
	X = s
	goto K
bp:
	fg = m.Env.PyObject_GetAttr(m, s, cB)
	a = m.M
	n = fg
	goto bq
br:
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto X
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	fh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fi = m.G21
	if fh == fi {
		goto bs
	}
	E = n
	cJ = b + 68
	aB = 0
	cK = -2147483647
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	w = Fn8622(m, E, cJ, cK)
	a = m.M
	Fn8597(m, aB)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Y:
	if w != 0 {
		goto bu
	}
	d = 350
	goto a
bs:
	az = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cF {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cF + 1
bv:
	cG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cG {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cG + 1
bw:
	cH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	E = az
	cJ = b + 64
	aB = aA
	cK = 2
	goto bt
bu:
	fj = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[329])))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fk)+76))
	if cO == 0 {
		goto bx
	}
	fl = m.T0[cO].(func(*base.Module, int32, int32, int32) int32)(m, c, cN, w)
	a = m.M
	cP = fl
by:
	if 0 <= cP {
		goto bz
	}
	j = 350
	k = w
	goto b
bx:
	fm = m.Env.PyObject_SetAttr(m, c, cN, w)
	a = m.M
	cP = fm
	goto by
bz:
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cQ {
		goto aa
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cR
	if cR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	cS = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < cT {
		y = cS
		goto y
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = cT + 1
	y = cU
	goto y
}
func Fn10017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dr, b, v, ds, I, ab, ac, aG, dt, aH, du, aI, dv, aJ, dw, aK int32
	var ad, aL, dx, aM, dy, aN, ae, aO, dz, aP, dA, aQ, af, aR, dB, aS int32
	var dC, aT, ag, aU, dD, aV, dE, aW, ah, aX, dF, aY, dG, aZ, ai, a0 int32
	var dH, a1, dI, a2, aj, a3, dJ, a4, dK, a5, ak, a6, dL, a7, dM, a8 int32
	var al, dN, J, dO, dP, dQ, am, a9, dR, w, dS, ba, bb, dT, bc, dU int32
	var dV, bd, an, dW, dX, be, K, dY, dZ, d0, L, ao, N, bf, bg, bh int32
	var bi, d1, d2, ap, d3, d4, bj, d5, d6, aq, d7, d8, bk, d9, ea, ar int32
	var eb, ec, bl, ed, ee, as, ef, eg, bm, eh, ei, at, ej, ek, i, p int32
	var d, O, P, Q, R, S, T, U, c, bn, bo, el, em, en, eo, bp int32
	var bq, br, ep, au, eq, A, bs, bt, er, es, et, bu, l, eu, ev, av int32
	var aw, bv, bw, bx, by, x, B, bz, bA, bB, V, bC, bD, bE, bF, bG int32
	var bH, j, bI, ew, ax, ex, C, bJ, bK, ey, ez, eA, bL, n, eB, eC int32
	var ay, az, bM, bN, bO, bP, y, bQ, D, bR, k, bS, bT, bU, bV, bW int32
	var bX, bY, eD, eE, h, bZ, aA, b0, b1, b2, eF, b3, eG, b4, eH, eI int32
	var b5, b6, eJ, b7, eK, aB, eL, E, b8, b9, eM, eN, eO, eP, eQ, ca int32
	var o, eR, eS, aC, aD, cb, cc, cd, ce, z, F, cf, cg, ch, ci, cj int32
	var ck, cl, cm, eT, eU, cn, eV, co, eW, e, eX, cp, eY, cq, eZ, e0 int32
	var cr, e1, cs, e2, ct, e3, e4, cu, e5, cv, e6, cw, e7, e8, q, e9 int32
	var cx, fa, cy, fb, fc, cz, cA, cB, fd, cC, fe, cD, ff, fg, r, fh int32
	var cE, fi, cF, fj, fk, cG, cH, cI, fl, cJ, fm, cK, fn, fo, s, fp int32
	var cL, fq, cM, fr, fs, cN, cO, cP, ft, cQ, fu, cR, fv, fw, cS, fx int32
	var cT, fy, cU, fz, fA, cV, fB, cW, fC, cX, fD, fE, cY, fF, cZ, fG int32
	var c0, fH, fI, c1, fJ, c2, fK, c3, fL, fM, c4, fN, c5, fO, c6, fP int32
	var fQ, c7, c8, c9, da, aE, G, db, dc, dd, f, g, de, W, X, df int32
	var dg, t, u, dh, Y, di, Z, dj, dk, dl, dm, aF, aa, dn, do, dp int32
	var dq int32
	var H, fR, fS, fT, fU, fV int64
	_, _ = dQ, d0
	dr = m.G0
	b = dr - 160
	m.G0 = b
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	v = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ds
	fR = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fV
	if l3 == 0 {
		goto m
	}
	I = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < I {
		L = I
		goto c
	}
	if ab == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 95378
	dY = m.G10
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, K+94797, b)
	a = m.M
	L = 0
c:
	ao = L
P:
	N = *(*int32)(unsafe.Add(a, uint32(b+112+ao)))
	if N == 0 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
d:
	bh = ao + 4
	if bh != 40 {
		ao = bh
		goto P
	}
	bi = m.G1
	Fn9972(m, bi+74171, 111, bi+3962)
	a = m.M
	dq = 0
Q:
	m.G0 = b + 160
	return dq
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bn + 1
R:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo + 1
S:
	el = m.G12
	if d == el {
		goto o
	}
	em = m.G11
	if d == em {
		goto o
	}
	en = m.G5
	if d != en {
		goto T
	}
o:
	eo = m.G12
	bq = base.B2i32(d == eo)
U:
	if bq == 0 {
		goto V
	}
	j = d
f:
	bI = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[336])))
	ax = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[337])))
	ex = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ew, ax, ex)
	a = m.M
	if C == 0 {
		goto W
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		n = C
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ + 1
	n = C
p:
	eB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eC = m.G21
	if eB == eC {
		goto X
	}
	y = 0
	bQ = b + 68
	D = n
	bR = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	k = Fn9965(m, D, bQ, bR)
	a = m.M
	if y == 0 {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	bU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bU {
		goto q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bV
	if bV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	bW = 126
	if k != 0 {
		goto Z
	}
	t = bW
	u = j
b:
	dh = m.G1
	Fn9972(m, dh+74171, t, dh+3962)
	a = m.M
	Y = p
	di = 0
	Z = u
aa:
	dj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dj {
		goto r
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dk
	if dk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	dl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dl {
		goto s
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dm
	if dm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	aF = 0
ab:
	aa = *(*int32)(unsafe.Add(a, uint32(b+112+aF)))
	if aa == 0 {
		goto h
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		goto h
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	if do != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
h:
	dp = aF + 4
	if dp != 40 {
		aF = dp
		goto ab
	}
	dq = di
	goto Q
t:
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d3
	if 1073741823 < ap {
		goto ac
	}
	d4 = m.G5
	bj = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d4))) = bj
	aq = bj
ad:
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d7
	if 1073741823 < aq {
		goto ae
	}
	d8 = m.G5
	bk = aq + 1
	*(*int32)(unsafe.Add(a, uint32(d8))) = bk
	ar = bk
af:
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eb
	if 1073741823 < ar {
		goto ag
	}
	ec = m.G5
	bl = ar + 1
	*(*int32)(unsafe.Add(a, uint32(ec))) = bl
	as = bl
ah:
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ef
	if 1073741823 < as {
		goto ai
	}
	eg = m.G5
	bm = as + 1
	*(*int32)(unsafe.Add(a, uint32(eg))) = bm
	at = bm
aj:
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ej
	if 1073741823 < at {
		goto ak
	}
	ek = m.G5
	*(*int32)(unsafe.Add(a, uint32(ek))) = at + 1
ak:
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	p = i
	d = i
	O = i
	P = i
	Q = i
	R = i
	S = i
	T = i
	U = i
	goto e
u:
	d1 = m.G5
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	ap = d2
	goto t
m:
	if l2 != 1 {
		goto O
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a9 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	dR = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(dR)))
	if w < 1073741824 {
		goto am
	}
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dS
an:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	dT = *(*int32)(unsafe.Add(a, uint32(bb)))
	an = dT
ao:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dW
	if 1073741823 < an {
		goto u
	}
	dX = m.G5
	be = an + 1
	*(*int32)(unsafe.Add(a, uint32(dX))) = be
	ap = be
	goto t
n:
	dt = m.G1
	aH = 0
	du = Fn10018(m, l3, l1+l2<<2, b+64, b+112, l2, ab, dt+74495, aH)
	a = m.M
	if du < aH {
		L = I
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aI != 0 {
		ad = aI
		goto ap
	}
	dv = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < aJ {
		goto aq
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = aJ + 1
aq:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	ad = aK
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL != 0 {
		ae = aL
		goto ar
	}
	dx = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < aM {
		goto as
	}
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(dy))) = aM + 1
as:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	ae = aN
ar:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO != 0 {
		af = aO
		goto at
	}
	dz = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < aP {
		goto au
	}
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(dA))) = aP + 1
au:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	af = aQ
at:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aR != 0 {
		ag = aR
		goto av
	}
	dB = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < aS {
		goto aw
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = aS + 1
aw:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	ag = aT
av:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aU != 0 {
		ah = aU
		goto ax
	}
	dD = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aV {
		goto ay
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = aV + 1
ay:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	ah = aW
ax:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aX != 0 {
		ai = aX
		goto az
	}
	dF = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < aY {
		goto aA
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = aY + 1
aA:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	ai = aZ
az:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a0 != 0 {
		aj = a0
		goto aB
	}
	dH = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < a1 {
		goto aC
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = a1 + 1
aC:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a2
	aj = a2
aB:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a3 != 0 {
		ak = a3
		goto aD
	}
	dJ = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < a4 {
		goto aE
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = a4 + 1
aE:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	ak = a5
aD:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a6 != 0 {
		al = a6
		goto aF
	}
	dL = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < a7 {
		goto aG
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = a7 + 1
aG:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a8
	al = a8
aF:
	if l2 != 0 {
		p = ae
		d = af
		O = ad
		P = ag
		Q = ah
		R = ai
		S = aj
		T = ak
		U = al
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dN != 0 {
		p = ae
		d = af
		O = ad
		P = ag
		Q = ah
		R = ai
		S = aj
		T = ak
		U = al
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 95378
	dO = m.G10
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, J+94797, b+32)
	a = m.M
	L = I
	goto c
N:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aG {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aG + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	goto n
aI:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = w + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	if w < 1073741822 {
		goto aJ
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dU
	goto u
am:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ba
	if w != 1073741823 {
		goto aI
	}
	goto an
aJ:
	dV = m.G5
	bd = w + 3
	*(*int32)(unsafe.Add(a, uint32(dV))) = bd
	an = bd
	goto ao
ac:
	d5 = m.G5
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	aq = d6
	goto ad
ae:
	d9 = m.G5
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ar = ea
	goto af
ag:
	ed = m.G5
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	as = ee
	goto ah
ai:
	eh = m.G5
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	at = ei
	goto aj
T:
	bp = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bp {
		bq = bp
		goto U
	}
	t = 124
	u = d
	goto b
V:
	br = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[336])))
	au = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[338])))
	eq = *(*int32)(unsafe.Add(a, uint32(au)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ep, au, eq)
	a = m.M
	if A == 0 {
		goto aK
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		l = A
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bs + 1
	l = A
v:
	eu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ev = m.G21
	if eu == ev {
		goto aL
	}
	x = 0
	B = l
	bz = b + 68
	bA = -2147483648
aM:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	V = Fn9965(m, B, bz, bA)
	a = m.M
	if x == bB {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bE {
		goto w
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bF
	if bF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if V != 0 {
		goto aN
	}
	t = 125
	u = d
	goto b
aK:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto x
	}
	er = m.G15
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, bt, es)
	a = m.M
	if et != 0 {
		goto aO
	}
	t = 125
	u = d
	goto b
x:
	bu = Fn9974(m, au)
	a = m.M
	if bu != 0 {
		l = bu
		goto v
	}
	t = 125
	u = d
	goto b
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
aL:
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bv {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv + 1
aP:
	bw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bw {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bw + 1
aQ:
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto y
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	x = aw
	B = av
	bz = b + 64
	bA = 1
	goto aM
aN:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		j = V
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		j = V
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = V
	goto f
z:
	t = 126
	u = j
	goto b
W:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aR
	}
	ey = m.G15
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, bK, ez)
	a = m.M
	if eA == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bL = Fn9974(m, ax)
	a = m.M
	if bL == 0 {
		goto z
	}
	n = bL
	goto p
X:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bM {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bM + 1
aS:
	bN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bN {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bN + 1
aT:
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto A
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	y = az
	bQ = b + 64
	D = ay
	bR = 2
	goto Y
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bX + 1
aU:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	h = m.Env.PyObject_VectorcallMethod(m, eE, b+64, int32(-2147483647), bY)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bZ {
		goto j
	}
	aA = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		b1 = aA
		goto aV
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		goto j
	}
	b1 = b0
aV:
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if h == 0 {
		t = bW
		u = j
		goto b
	}
	eF = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[340])))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eG)+76))
	if b4 == 0 {
		goto aW
	}
	eH = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, c, b3, O)
	a = m.M
	b5 = eH
aX:
	b6 = 0
	if b6 <= b5 {
		goto aY
	}
	f = p
	g = 127
a:
	de = m.G1
	Fn9972(m, de+74171, g, de+3962)
	a = m.M
	W = f
	X = b6
k:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		goto B
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	if dg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	Y = W
	di = X
	Z = j
	goto aa
aW:
	eI = m.Env.PyObject_SetAttr(m, c, b3, O)
	a = m.M
	b5 = eI
	goto aX
aY:
	eJ = m.G5
	if p != eJ {
		e = p
		goto C
	}
	b7 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[336])))
	aB = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[341])))
	eL = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, eK, aB, eL)
	a = m.M
	if E == 0 {
		goto aZ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b8 {
		o = E
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = b8 + 1
	o = E
D:
	eR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eS = m.G21
	if eR == eS {
		goto a0
	}
	z = 0
	F = o
	cf = b + 68
	cg = -2147483648
a1:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	ci = Fn9965(m, F, cf, cg)
	a = m.M
	if z == ch {
		goto l
	}
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cj {
		goto l
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ck
	if ck != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cl {
		goto E
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cm
	if cm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	eT = m.G5
	if ci != 0 {
		goto a2
	}
	f = eT
	g = 129
	goto a
C:
	eX = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[342])))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eY)+76))
	if cq == 0 {
		goto a3
	}
	eZ = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, c, cp, e)
	a = m.M
	cr = eZ
a4:
	if 0 <= cr {
		goto a5
	}
	f = e
	g = 130
	goto a
aZ:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto F
	}
	eM = m.G15
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.G5
	eP = m.Env.PyErr_GivenExceptionMatches(m, b9, eN)
	a = m.M
	if eP != 0 {
		goto a6
	}
	f = eO
	g = 129
	goto a
F:
	eQ = m.G5
	ca = Fn9974(m, aB)
	a = m.M
	if ca != 0 {
		o = ca
		goto D
	}
	f = eQ
	g = 129
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
a0:
	aC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cb {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cb + 1
a7:
	cc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cc {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cc + 1
a8:
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cd {
		goto G
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	if ce != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	z = aD
	F = aC
	cf = b + 64
	cg = 1
	goto a1
a2:
	eU = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < cn {
		goto H
	}
	eV = m.G5
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = co
	if co != 0 {
		goto H
	}
	eW = m.G5
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
H:
	e = ci
	goto C
a3:
	e0 = m.Env.PyObject_SetAttr(m, c, cp, e)
	a = m.M
	cr = e0
	goto a4
a5:
	e1 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[343])))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(e2)+76))
	if ct == 0 {
		goto a9
	}
	e3 = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, c, cs, j)
	a = m.M
	cu = e3
ba:
	if 0 <= cu {
		goto bb
	}
	f = e
	g = 131
	goto a
a9:
	e4 = m.Env.PyObject_SetAttr(m, c, cs, j)
	a = m.M
	cu = e4
	goto ba
bb:
	e5 = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[344])))
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if cw == 0 {
		goto bc
	}
	e7 = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, h, cv)
	a = m.M
	q = e7
bd:
	if q != 0 {
		goto be
	}
	f = e
	g = 132
	goto a
bc:
	e8 = m.Env.PyObject_GetAttr(m, h, cv)
	a = m.M
	q = e8
	goto bd
be:
	e9 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[344])))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fa)+76))
	if cy == 0 {
		goto bf
	}
	fb = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, c, cx, q)
	a = m.M
	cz = fb
bg:
	if 0 <= cz {
		goto bh
	}
	aE = 132
	G = q
I:
	db = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < db {
		goto J
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dc
	if dc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	dd = m.G1
	Fn9972(m, dd+74171, aE, dd+3962)
	a = m.M
	W = e
	X = 0
	goto k
bf:
	fc = m.Env.PyObject_SetAttr(m, c, cx, q)
	a = m.M
	cz = fc
	goto bg
bh:
	cA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cA {
		goto K
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cB
	if cB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	fd = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[345])))
	fe = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cD == 0 {
		goto bi
	}
	ff = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, h, cC)
	a = m.M
	r = ff
bj:
	if r != 0 {
		goto bk
	}
	f = e
	g = 133
	goto a
bi:
	fg = m.Env.PyObject_GetAttr(m, h, cC)
	a = m.M
	r = fg
	goto bj
bk:
	fh = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[345])))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fi)+76))
	if cF == 0 {
		goto bl
	}
	fj = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, c, cE, r)
	a = m.M
	cG = fj
bm:
	if 0 <= cG {
		goto bn
	}
	aE = 133
	G = r
	goto I
bl:
	fk = m.Env.PyObject_SetAttr(m, c, cE, r)
	a = m.M
	cG = fk
	goto bm
bn:
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cH {
		goto L
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cI
	if cI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	fl = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[346])))
	fm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if cK == 0 {
		goto bo
	}
	fn = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, h, cJ)
	a = m.M
	s = fn
bp:
	if s != 0 {
		goto bq
	}
	f = e
	g = 134
	goto a
bo:
	fo = m.Env.PyObject_GetAttr(m, h, cJ)
	a = m.M
	s = fo
	goto bp
bq:
	fp = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[346])))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(fq)+76))
	if cM == 0 {
		goto br
	}
	fr = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, c, cL, s)
	a = m.M
	cN = fr
bs:
	if 0 <= cN {
		goto bt
	}
	aE = 134
	G = s
	goto I
br:
	fs = m.Env.PyObject_SetAttr(m, c, cL, s)
	a = m.M
	cN = fs
	goto bs
bt:
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cO {
		goto M
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cP
	if cP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	ft = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[347])))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fu)+76))
	if cR == 0 {
		goto bu
	}
	fv = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, c, cQ, P)
	a = m.M
	cS = fv
bv:
	if 0 <= cS {
		goto bw
	}
	f = e
	g = 135
	goto a
bu:
	fw = m.Env.PyObject_SetAttr(m, c, cQ, P)
	a = m.M
	cS = fw
	goto bv
bw:
	fx = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[348])))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fy)+76))
	if cU == 0 {
		goto bx
	}
	fz = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, c, cT, Q)
	a = m.M
	cV = fz
by:
	if 0 <= cV {
		goto bz
	}
	f = e
	g = 136
	goto a
bx:
	fA = m.Env.PyObject_SetAttr(m, c, cT, Q)
	a = m.M
	cV = fA
	goto by
bz:
	fB = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[349])))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fC)+76))
	if cX == 0 {
		goto bA
	}
	fD = m.T0[cX].(func(*base.Module, int32, int32, int32) int32)(m, c, cW, R)
	a = m.M
	cY = fD
bB:
	if 0 <= cY {
		goto bC
	}
	f = e
	g = 137
	goto a
bA:
	fE = m.Env.PyObject_SetAttr(m, c, cW, R)
	a = m.M
	cY = fE
	goto bB
bC:
	fF = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[350])))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fG)+76))
	if c0 == 0 {
		goto bD
	}
	fH = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, c, cZ, S)
	a = m.M
	c1 = fH
bE:
	if 0 <= c1 {
		goto bF
	}
	f = e
	g = 138
	goto a
bD:
	fI = m.Env.PyObject_SetAttr(m, c, cZ, S)
	a = m.M
	c1 = fI
	goto bE
bF:
	fJ = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[351])))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(fK)+76))
	if c3 == 0 {
		goto bG
	}
	fL = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, c, c2, T)
	a = m.M
	c4 = fL
bH:
	if 0 <= c4 {
		goto bI
	}
	f = e
	g = 139
	goto a
bG:
	fM = m.Env.PyObject_SetAttr(m, c, c2, T)
	a = m.M
	c4 = fM
	goto bH
bI:
	fN = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[352])))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fO)+76))
	if c6 == 0 {
		goto bJ
	}
	fP = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, c, c5, U)
	a = m.M
	c7 = fP
bK:
	if 0 <= c7 {
		goto bL
	}
	f = e
	g = 140
	goto a
bJ:
	fQ = m.Env.PyObject_SetAttr(m, c, c5, U)
	a = m.M
	c7 = fQ
	goto bK
bL:
	c8 = m.G5
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < c9 {
		W = e
		X = c8
		goto k
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = c9 + 1
	W = e
	X = da
	goto k
}
func Fn11160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, dF, b, a3, W, a4, ax, a5, ay, a6, az, a7, dG, dH, aA, a8 int32
	var aB, a9, aC, ba, X, dI, dJ, dK, dL, dM, bb, bc, aD, aE, dN, aF int32
	var aG, v, w, dO, dP, dQ, dR, bd, be, G, r, d, dS, aH, dT, H int32
	var bf, bg, dU, dV, dW, bh, j, dX, dY, aI, aJ, bi, bj, bk, bl, bm int32
	var I, x, bn, g, bo, bp, bq, br, dZ, d0, d1, d2, bs, bt, bu, bv int32
	var bw, bx, d3, aK, d4, J, by, bz, d5, d6, d7, bA, d8, bB, d9, bC int32
	var ea, eb, s, bD, bE, bF, bG, ec, bH, ed, bI, ee, ef, t, bJ, bK int32
	var bL, p, bM, eg, aL, eh, K, bN, bO, ei, ej, ek, bP, u, bQ, bR int32
	var bS, bT, bU, bV, bW, el, aM, em, L, bX, bY, en, eo, ep, bZ, eq int32
	var b0, er, b1, es, et, f, b2, b3, b4, eu, ev, c, b5, aN, b6, b7 int32
	var b8, b9, ew, ex, ey, aO, Y, ca, cb, cc, cd, N, ce, cf, q, ez int32
	var cg, ch, eA, eB, y, ci, cj, eC, ck, cl, cm, eD, aP, eE, O, cn int32
	var co, eF, eG, eH, cp, k, eI, eJ, aQ, aR, cq, cr, cs, ct, cu, P int32
	var z, cv, cw, cx, cy, cz, cA, aS, aT, cB, h, eK, cC, eL, cD, eM int32
	var eN, l, Z, cE, eO, eP, aU, aV, cF, cG, cH, cI, A, Q, cJ, cK int32
	var eQ, eR, aa, cL, cM, cN, cO, cP, cQ, cR, cS, cT, ab, aW, aX, aY int32
	var ac, ad, ae, af, cU, cV, n, eS, cW, eT, cX, eU, eV, o, cY, ag int32
	var ah, ai, aj, cZ, c0, c1, c2, eW, eX, aZ, a0, c3, c4, c5, c6, B int32
	var R, c7, c8, eY, eZ, ak, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, C, D, E, al, am, an, dk, dl, ao, S, dm, ap, a1, F, T int32
	var dn, do, dp, dq, e, dr, i, aq, ds, dt, ar, du, dv, as, dw, dx int32
	var U, at, e0, e1, e2, au, dy, dz, av, dA, dB, aw, dC, dD, dE, V int32
	var e3, e4 int64
	_, _ = dK, e2
	a2 = 0
	dF = m.G0
	b = dF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a3 = m.G1
	e3 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e4
	if l3 == a2 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto d
	}
	if W == 0 {
		goto x
	}
	a4 = l1 + l2<<2
	switch l2 {
	case 0:
		goto am
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 53651
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 24961
	dI = m.G10
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, X+94797, b)
	a = m.M
e:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dA {
		goto j
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dB
	if dB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
j:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dC {
		goto k
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dD
	if dD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
k:
	dE = m.G1
	Fn11033(m, dE+53598, 313, dE+2830)
	a = m.M
	V = 0
f:
	m.G0 = b + 96
	return V
d:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dy {
		goto e
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dz
	if dz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 53651
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 24961
	e0 = m.G10
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, at+94797, b+32)
	a = m.M
	goto d
ap:
	U = w + 2
	goto c
aq:
	U = w + 3
	goto c
ar:
	U = l2 + aE
	goto c
g:
	be = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dS = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[355])))
	aH = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[356])))
	dT = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aH, dT)
	a = m.M
	if H == 0 {
		goto as
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		j = H
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bf + 1
	j = H
A:
	dX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dY = m.G21
	if dX == dY {
		goto at
	}
	bm = b + 84
	I = j
	x = 0
	bn = -2147483646
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	g = Fn11022(m, I, bm, bn)
	a = m.M
	if x == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	if g == 0 {
		goto m
	}
	dZ = m.G12
	if g == dZ {
		goto C
	}
	d0 = m.G11
	if g == d0 {
		goto C
	}
	d1 = m.G5
	if g != d1 {
		goto av
	}
C:
	d2 = m.G12
	bu = base.B2i32(g == d2)
aw:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto D
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if bu != 0 {
		goto ax
	}
	bx = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[355])))
	aK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[357])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aK, d4)
	a = m.M
	if J == 0 {
		goto ay
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		n = J
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = by + 1
	n = J
E:
	eS = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[358])))
	eT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if cX == 0 {
		goto az
	}
	eU = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, n, cW)
	a = m.M
	o = eU
aA:
	if o != 0 {
		goto aB
	}
	cY = 0
	ag = n
	ah = 338
	ai = cY
	aj = cY
aC:
	cZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cZ {
		C = ah
		D = ai
		E = aj
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c0
	if c0 == 0 {
		dg = ag
		dh = ah
		di = ai
		dj = aj
		goto F
	}
	C = ah
	D = ai
	E = aj
h:
	if E == 0 {
		ao = C
		S = D
		goto n
	}
	al = C
	am = D
	an = E
aD:
	dk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dk {
		ao = al
		S = am
		goto n
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dl
	if dl != 0 {
		ao = al
		S = am
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ao = al
	S = am
n:
	dm = m.G1
	Fn11033(m, dm+53598, ao, dm+2830)
	a = m.M
	ap = 0
	if S == ap {
		i = ap
		goto b
	}
	a1 = ap
	F = ap
	T = S
G:
	dn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dn {
		goto H
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = do
	if do != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
H:
	if F == 0 {
		goto o
	}
	dp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dp {
		goto o
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dq
	if dq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	i = a1
b:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ds {
		goto p
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dt
	if dt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
p:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar == 0 {
		goto q
	}
	du = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < du {
		goto q
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dv
	if dv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		V = i
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dw {
		V = i
		goto f
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dx
	if dx != 0 {
		V = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	V = i
	goto f
I:
	bb = 3
	bc = l2 & bb
	if bc == bb {
		aG = l2
		goto aE
	}
	aD = b + 64 + l2<<2
	aE = 0
aF:
	dN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dN == 0 {
		goto ar
	}
	aF = aE + 1
	if bc^aF != 3 {
		aD = aD + 4
		aE = aF
		goto aF
	}
	aG = l2 + aF
aE:
	if uint32(l2) < 3 {
		goto g
	}
	v = b + 64 + aG<<2
	w = aG
aG:
	dO = *(*int32)(unsafe.Add(a, uint32(v)))
	if dO == 0 {
		U = w
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if dP != 0 {
		goto aH
	}
	U = w + 1
	goto c
am:
	dL = m.G1
	dM = Fn11118(m, l3, a4, b+80, b+64, l2, W, dL+53651)
	a = m.M
	if dM < 0 {
		goto d
	}
	goto I
x:
	if l2 != 3 {
		goto ao
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a8 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a8 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a9 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a9 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ba {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ba + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	goto g
y:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a7 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a7 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	dG = m.G1
	dH = Fn11118(m, l3, a4, b+80, b+64, l2, W, dG+53651)
	a = m.M
	if dH < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto I
z:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a6 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a6 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	goto y
an:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a5 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a5 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	goto z
aH:
	dQ = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if dQ == 0 {
		goto ap
	}
	dR = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if dR == 0 {
		goto aq
	}
	bd = w + 4
	if bd != 3 {
		v = v + 16
		w = bd
		goto aG
	}
	goto g
J:
	i = 0
	goto b
a:
	dr = m.G1
	Fn11033(m, dr+53598, e, dr+2830)
	a = m.M
	goto J
m:
	e = 337
	goto a
as:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aO
	}
	dU = m.G15
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bg, dV)
	a = m.M
	if dW == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bh = Fn11036(m, aH)
	a = m.M
	if bh == 0 {
		goto m
	}
	j = bh
	goto A
at:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bi {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bi + 1
aP:
	bj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bj {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bj + 1
aQ:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto K
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bm = b + 80
	I = aI
	x = aJ
	bn = 3
	goto au
F:
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	C = dh
	D = di
	E = dj
	goto h
aB:
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto L
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	eW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eX = m.G21
	if eW == eX {
		goto aR
	}
	B = 0
	R = o
	c7 = b + 80 | 4
	c8 = -2147483645
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eZ
	ak = Fn11022(m, R, c7, c8)
	a = m.M
	if B == 0 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c9 {
		goto r
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = da
	if da != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	db = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < db {
		goto M
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dc
	if dc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
M:
	if ak != 0 {
		goto aT
	}
	e = 338
	goto a
N:
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		C = ad
		D = ae
		E = af
		goto h
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		C = ad
		D = ae
		E = af
		goto h
	}
	dg = ac
	dh = ad
	di = ae
	dj = af
	goto F
s:
	ac = aW
	ad = aX
	ae = aY
	af = 0
	goto N
av:
	bs = 0
	bt = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bs <= bt {
		bu = bt
		goto aw
	}
	aW = g
	aX = 337
	aY = bs
	goto s
ax:
	d8 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[360])))
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bC == 0 {
		goto aU
	}
	ea = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, d, bB)
	a = m.M
	s = ea
aV:
	if s != 0 {
		goto aW
	}
	e = 343
	goto a
ay:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto O
	}
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, bz, d6)
	a = m.M
	if d7 != 0 {
		goto aX
	}
	e = 338
	goto a
O:
	bA = Fn11036(m, aK)
	a = m.M
	if bA != 0 {
		n = bA
		goto E
	}
	e = 338
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aU:
	eb = m.Env.PyObject_GetAttr(m, d, bB)
	a = m.M
	s = eb
	goto aV
aW:
	bD = 0
	bE = m.Env.PySequence_Contains(m, s, r)
	a = m.M
	if bE < bD {
		ab = s
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	if bE != 0 {
		goto Q
	}
	ec = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[360])))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bI == 0 {
		goto aY
	}
	ee = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, d, bH)
	a = m.M
	t = ee
aZ:
	if t != 0 {
		goto a0
	}
	e = 343
	goto a
i:
	aW = ab
	aX = 343
	aY = bD
	goto s
t:
	eK = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[358])))
	eL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cD == 0 {
		goto a1
	}
	eM = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, h, cC)
	a = m.M
	l = eM
a2:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		goto a3
	}
	if 1073741823 < Z {
		goto R
	}
	cE = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	eO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eP = m.G21
	if eO == eP {
		goto a4
	}
	A = 0
	Q = l
	cJ = b + 84
	cK = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eR
	aa = Fn11022(m, Q, cJ, cK)
	a = m.M
	if A == 0 {
		goto u
	}
	cL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cL {
		goto u
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cM
	if cM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cN {
		goto S
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cO
	if cO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	if aa != 0 {
		goto a6
	}
	e = 344
	goto a
Q:
	eq = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[360])))
	er = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if b1 == 0 {
		goto a7
	}
	es = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, b0)
	a = m.M
	f = es
a8:
	b2 = 346
	if f == 0 {
		e = b2
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b3 + 1
a9:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	c = m.Env.PyObject_VectorcallMethod(m, ev, b+80, int32(-2147483647), b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto v
	}
	aN = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		b7 = aN
		goto ba
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto v
	}
	b7 = b6
ba:
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if c == 0 {
		e = b2
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b9 + 1
bb:
	ew = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aO = 0
	Y = m.Env.PyObject_VectorcallMethod(m, ey, b+80, int32(-2147483645), aO)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto T
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if Y != 0 {
		goto bc
	}
	aS = 347
	aT = aO
U:
	cB = m.G1
	Fn11033(m, cB+53598, aS, cB+2830)
	a = m.M
	a1 = 0
	F = aT
	T = c
	goto G
aY:
	ef = m.Env.PyObject_GetAttr(m, d, bH)
	a = m.M
	t = ef
	goto aZ
a0:
	bJ = m.Env.PyObject_Size(m, t)
	a = m.M
	if bJ == -1 {
		ab = t
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bK {
		goto V
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	p = m.Env.PyLong_FromSsize_t(m, bJ)
	a = m.M
	if p == 0 {
		e = 343
		goto a
	}
	bM = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[355])))
	aL = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[364])))
	eh = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aL, eh)
	a = m.M
	if K == 0 {
		goto bd
	}
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		u = K
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bN + 1
	u = K
W:
	bQ = 0
	bR = Fn11158(m, p, u)
	a = m.M
	if bQ <= bR {
		goto be
	}
	ac = p
	ad = 343
	ae = bQ
	af = u
	goto N
bd:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto bf
	}
	ei = m.G15
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, bO, ej)
	a = m.M
	if ek == 0 {
		ab = p
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	bP = Fn11036(m, aL)
	a = m.M
	if bP == 0 {
		ab = p
		goto i
	}
	u = bP
	goto W
be:
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto X
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bT
	if bT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	bU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bU {
		goto Y
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bV
	if bV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Y:
	if bR == 0 {
		goto Q
	}
	bW = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[355])))
	aM = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[357])))
	em = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, el, aM, em)
	a = m.M
	if L == 0 {
		goto bg
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		h = L
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bX + 1
	h = L
	goto t
bg:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto Z
	}
	en = m.G15
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, bY, eo)
	a = m.M
	if ep != 0 {
		goto bh
	}
	e = 344
	goto a
Z:
	bZ = Fn11036(m, aM)
	a = m.M
	if bZ != 0 {
		h = bZ
		goto t
	}
	e = 344
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
a7:
	et = m.Env.PyObject_GetAttr(m, d, b0)
	a = m.M
	f = et
	goto a8
bc:
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		goto aa
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cd
	if cd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aa:
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N == 0 {
		aS = 348
		aT = aO
		goto U
	}
	ce = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ce {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ce + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = r
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cf {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cf + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = G
	q = m.Env.PyList_New(m, int32(1))
	a = m.M
	if q == 0 {
		aW = N
		aX = 348
		aY = c
		goto s
	}
	ez = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(ez))) = N
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
bk:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ch
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	y = m.Env.PyObject_VectorcallMethod(m, eB, b+80, int32(-2147483647), ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto ab
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if y == 0 {
		al = 348
		am = c
		an = q
		goto aD
	}
	eC = m.Env.PyList_Extend(m, q, y)
	a = m.M
	if !(0 <= eC) {
		ag = y
		ah = 348
		ai = c
		aj = q
		goto aC
	}
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ck {
		goto ac
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cl
	if cl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	cm = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[355])))
	aP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[366])))
	eE = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eD, aP, eE)
	a = m.M
	if O == 0 {
		goto bl
	}
	cn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cn {
		k = O
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cn + 1
	k = O
ad:
	eI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eJ = m.G21
	if eI == eJ {
		goto bm
	}
	cu = b + 84
	P = k
	z = 0
	cv = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	cw = Fn11022(m, P, cu, cv)
	a = m.M
	if z == 0 {
		goto w
	}
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cx {
		goto w
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cy
	if cy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	cz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cz {
		goto ae
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cA
	if cA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	if cw != 0 {
		a1 = cw
		F = q
		T = c
		goto G
	}
af:
	aS = 349
	aT = q
	goto U
bl:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bo
	}
	eF = m.G15
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, co, eG)
	a = m.M
	if eH == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cp = Fn11036(m, aP)
	a = m.M
	if cp == 0 {
		goto af
	}
	k = cp
	goto ad
bm:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cq {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cq + 1
bp:
	cr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cr {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cr + 1
bq:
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
	cu = b + 80
	P = aQ
	z = aR
	cv = 2
	goto bn
a1:
	eN = m.Env.PyObject_GetAttr(m, h, cC)
	a = m.M
	l = eN
	goto a2
a3:
	if 1073741823 < Z {
		goto ah
	}
	cS = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	cT = m.G1
	Fn11033(m, cT+53598, 344, cT+2830)
	a = m.M
	goto J
a4:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cF {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cF + 1
br:
	cG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cG {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cG + 1
bs:
	cH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cH {
		goto ai
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cI
	if cI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	A = aV
	Q = aU
	cJ = b + 80
	cK = 2
	goto a5
a6:
	cP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cP {
		goto aj
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cQ
	if cQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		i = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cR + 1
	i = d
	goto b
az:
	eV = m.Env.PyObject_GetAttr(m, n, cW)
	a = m.M
	o = eV
	goto aA
aR:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c3 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c3 + 1
bt:
	c4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c4 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c4 + 1
bu:
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c5 {
		goto ak
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c6
	if c6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	B = a0
	R = aZ
	c7 = b + 80
	c8 = 4
	goto aS
aT:
	dd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dd {
		goto al
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = de
	if de != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
al:
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		i = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = df + 1
	i = d
	goto b
}
