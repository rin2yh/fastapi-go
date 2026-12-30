//go:build !arm64 && !amd64

package p41

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p40"
	"unsafe"
)

func Fn582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var av, b, aw, ax, x, ay, az, aA, aB, aC, i, aD, e, u, y, v int32
	var z, aE, f, aF, aG, k, A, g, h, w, n, aH, aI, aJ, aK, aL int32
	var B, aM, C, d, aN, c, D, E, aO, F, aP, G, aQ, H, I, J int32
	var K, L, N, O, P, aR, Q, R, S, aS, T, aT, aU, U, V, aV int32
	var aW, o, p, W, X, Y, Z, q, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, j, ak, al, r, s, am, an, ao, ap, t, aq, ar, as, at int32
	var l, au int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt int64
	av = m.G0
	b = av - 160
	m.G0 = b
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+196)))
	if aw != 0 {
		goto q
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+195)))
	if ax&1 == 0 {
		goto r
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = b + 160
	return
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l6)))
	aA = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l4)))
	aC = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = b + 120
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = ay
	u = l2
	y = x * 36
s:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741824 <= z {
		f = v
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = z + 1
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	f = aE
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn545(m, b+112, aB, aA, b, l5)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aF != 1 {
		goto u
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
d:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
b:
	au = y + -36
	if au != 0 {
		e = e + 36
		u = l
		y = au
		goto s
	}
	goto n
v:
	r = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = S
	s = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = R
	if s == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	if r == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = Q
	if t == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		l = c
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		l = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = c
	goto b
c:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		l = j
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		l = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = j
	goto b
w:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aR != 0 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = f
	R = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = h
	S = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = g
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e+32))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+199)))
	aT = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Fn452(m, b+112, aT+8, b+4, l5)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aU != 1 {
		goto y
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
z:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	o = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = R
	p = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = S
	if o == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if p == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = Q
	if q == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
u:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aG != 1 {
		j = u
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
A:
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	w = m.Env.PyObject_GetAttr(m, aD, k)
	a = m.M
	if w != 0 {
		c = w
		goto B
	}
	n = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if n == 0 {
		goto C
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[0])))
	if aJ == 2 {
		goto D
	}
	Fn187(m, b+159)
	a = m.M
D:
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[1])))
	if aI == aL {
		goto E
	}
	B = 0
	aM = m.G0
	C = 48
	d = aM - C
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(B)
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aN)
	Fn3039(m, d+36, d+47)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = a4
	m.G0 = d + C
	a5 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
F:
	c = u
B:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		goto o
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if w != 0 {
		goto G
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
k:
	if h == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if g == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
E:
	Fn193(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn189(m, b+80)
	a = m.M
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+194)))
	F = e + 28
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	if aP != 0 {
		goto H
	}
	G = 0
I:
	Fn776(m, b+8, c, aO, az, G)
	a = m.M
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aQ != 1 {
		goto w
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto k
H:
	G = F
	goto I
x:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if h == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if g == 0 {
		j = c
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		j = c
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = c
	goto c
y:
	if T&255 == 2 {
		goto J
	}
	U = T
K:
	if U&255 == 1 {
		goto L
	}
	V = 0
M:
	aV = *(*int32)(unsafe.Add(a, uint32(e+V)))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn579(m, b+112, aC, aV, aW)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if bl != 1 {
		goto v
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	goto z
J:
	U = aS
	goto K
L:
	V = 16
	goto M
}
func Fn604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aS, b, aT, E, aa, aU, F, aV, aW, aX, ab, aY, c, u, aZ, a0 int32
	var a1, a2, a3, G, v, ac, a4, d, a5, a6, a7, a8, a9, ba, bb, ad int32
	var bc, ae, w, bd, af, ag, be, H, bf, I, bg, ah, J, ai, aj, ak int32
	var bh, K, al, am, an, x, y, ao, L, ap, aq, N, O, bi, bj, bk int32
	var ar, bl, as, at, au, P, z, av, Q, aw, ax, R, S, k, bm, bn int32
	var l, T, bo, bp, bq, ay, br, az, bs, A, bt, bu, bv, bw, bx, B int32
	var aA, by, aB, e, bz, bA, bB, bC, n, bD, bE, U, aC, p, bF, V int32
	var W, X, aD, aE, g, h, i, aF, aG, aH, aI, q, r, s, aJ, bG int32
	var o, bH, aK, bI, aL, C, Y, aM, j, aN, aO, f, aP, aQ, bJ, Z int32
	var D, bK, bL, t, aR, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	aS = m.G0
	b = aS - 144
	m.G0 = b
	aT = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[2])))
	if E <= -1 {
		goto p
	}
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2]))) = E + 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[3]))))
	if aU == 0 {
		goto q
	}
	Fn186(m)
	a = m.M
q:
	F = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	aV = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 143
	if aV != 2 {
		goto r
	}
	ab = F + 502492
s:
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	c = m.Env.PyObject_GetAttr(m, l0, aY)
	a = m.M
	if c != 0 {
		goto t
	}
	u = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if u == 0 {
		goto u
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[0])))
	if a1 == 2 {
		goto v
	}
	Fn187(m, b+143)
	a = m.M
v:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[1])))
	if a0 == a3 {
		goto w
	}
	G = 48
	v = b + G
	ac = 0
	a4 = m.G0
	d = a4 - G
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ac)
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a5)
	Fn3039(m, d+36, d+47)
	a = m.M
	bO = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = bR
	m.G0 = d + G
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	q = a7
	r = a6
	s = a8
c:
	if s == 1 {
		Z = q
		D = r
		goto g
	}
	aJ = m.G1
	bG = m.G0
	o = bG - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ + 205295
	bH = m.G2
	aK = 8
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(bH+aK)<<32 | base.I64_extend_i32_u(o)
	bI = m.G1
	Fn217(m, bI+3861, o+aK, aJ+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aR = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[2]))) = bM + -1
	m.G0 = b + 144
	return t
g:
	if Z != 0 {
		goto y
	}
	m.Env.PyErr_SetRaisedException(m, D)
	a = m.M
z:
	t = 0
	goto a
A:
	bJ = m.G1
	Fn167(m, bJ+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if H != 0 {
		t = f
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		t = f
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		t = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = f
	goto a
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= aM {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aM + 1
B:
	j = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if j == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Y
	if aL != 0 {
		f = j
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		f = j
		goto b
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		f = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	f = j
	goto b
i:
	T = m.G1
	bS = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bS
	bo = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 143
	if bo != 2 {
		goto C
	}
	ay = T + 502508
D:
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	bs = m.Env.PyObject_GetOptionalAttr(m, l0, br, b+84)
	a = m.M
	switch bs {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	A = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if A == 0 {
		goto G
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[0])))
	if bv == 2 {
		goto H
	}
	Fn187(m, b+143)
	a = m.M
H:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[1])))
	if bu == bx {
		goto I
	}
	B = b + 104
	aA = 0
	by = m.G0
	aB = 48
	e = by - aB
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aA)
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bz)
	Fn3039(m, e+36, e+47)
	a = m.M
	bT = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(B))) = bW
	m.G0 = e + aB
J:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	g = bB
	h = bA
	i = bC
d:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if H != 0 {
		q = g
		r = h
		s = i
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		q = g
		r = h
		s = i
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		q = g
		r = h
		s = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	r = h
	s = i
	goto c
K:
	Fn423(m, b+84, l0+36)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj == -1 {
		goto L
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	K = m.Env.PyUnicode_FromStringAndSize(m, ak, bh)
	a = m.M
	if K == 0 {
		goto M
	}
	if aj == 0 {
		x = K
		goto e
	}
	m.Env.Free(m, ak)
	a = m.M
	x = K
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if y == 0 {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if ao < 1073741824 {
		aq = ao
		N = y
		goto k
	}
	O = y
l:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bi == -1 {
		goto O
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ar = m.Env.PyUnicode_FromStringAndSize(m, bj, bk)
	a = m.M
	if ar != 0 {
		P = ar
		goto f
	}
	bl = m.G1
	Fn167(m, bl+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn193(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bf = m.G0
	I = bf - 16
	m.G0 = I
	if E != -1 {
		goto Q
	}
	bg = m.G2
	ah = 8
	J = m.G1
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = base.I64_extend_i32_u(bg+ah)<<32 | base.I64_extend_i32_u(J+525876)
	Fn217(m, J+3861, I+ah, J+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aW = m.G1
	aX = Fn272(m, aW+502488, b+84)
	a = m.M
	ab = aX
	goto s
t:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+87)))
	if ba&4 != 0 {
		goto R
	}
	bb = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741824 <= ad {
		goto S
	}
	bc = m.G16
	*(*int32)(unsafe.Add(a, uint32(bc))) = ad + 1
S:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
T:
	w = m.Env.Malloc(m, int32(8))
	a = m.M
	if w == 0 {
		goto P
	}
	bd = m.G16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	be = m.G1
	Z = w
	D = be + 526564
	goto g
u:
	Fn189(m, b+48)
	a = m.M
	goto x
R:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H == 0 {
		goto K
	}
	l = c
	goto i
Q:
	ai = m.G1
	Fn217(m, ai+205496, 125, ai+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bn = m.G1
	Fn167(m, bn+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		x = al
		goto e
	}
	an = m.G15
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	x = an
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
	O = N
	goto l
N:
	L = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		O = L
		goto l
	}
	aq = ap
	N = L
	goto k
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if z == 0 {
		goto U
	}
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if av < 1073741824 {
		ax = av
		R = z
		goto n
	}
	S = z
o:
	k = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if k != 0 {
		goto V
	}
	bm = m.G1
	Fn167(m, bm+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		P = as
		goto f
	}
	au = m.G15
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	P = au
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(R))) = ax + 1
	S = R
	goto o
U:
	Q = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aw {
		S = Q
		goto o
	}
	ax = aw
	R = Q
	goto n
V:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = x
	l = k
	goto i
C:
	bp = m.G1
	bq = Fn272(m, bp+502504, b+84)
	a = m.M
	ay = bq
	goto D
W:
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		g = W
		h = V
		i = X
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		g = W
		h = V
		i = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = W
	h = V
	i = X
	goto d
X:
	bF = m.G1
	Fn167(m, bF+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn193(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn605(m, b, n)
	a = m.M
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bD != 0 {
		goto W
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bE != 1 {
		aL = 0
		C = n
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aC + 1
Y:
	p = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if p == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = U
	f = p
	goto b
E:
	aL = 1
	C = az
	goto h
G:
	Fn189(m, b+104)
	a = m.M
	goto J
y:
	bK = *(*int32)(unsafe.Add(a, uint32(D+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(D+12)))
	Fn190(m, Z, bK, bL)
	a = m.M
	goto z
}
func Fn714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ay, b, c, k, az, J, aA, aB, K, L, p, q, N, O, A, P int32
	var aC, Q, r, s, e, i, aD, B, aE, t, aF, g, C, R, aG, S int32
	var D, aH, aI, aJ, aK, aL, l, aM, d, T, aN, U, V, aO, aP, W int32
	var aQ, X, aR, Y, aS, aT, aU, aV, aW, Z, E, aa, ab, aX, aY, ac int32
	var u, v, ad, ae, af, ag, ah, ai, aj, w, x, ak, al, am, an, ao int32
	var ap, aq, F, y, n, f, j, aZ, G, a0, z, a1, h, H, ar, a2 int32
	var as, I, a3, a4, a5, a6, a7, o, a8, at, au, av, aw int32
	var ax, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	ay = m.G0
	b = ay - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if az == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == J {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	aA = m.G2
	ax = base.I64_extend_i32_u(aA+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax | base.I64_extend_i32_u(b+100)
	aB = m.G1
	Fn214(m, b+52, aB+718, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	K = b + 48
	Fn548(m, l0+8, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn422(m, K)
	a = m.M
c:
	m.G0 = b + 112
	return
h:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= L {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
q:
	p = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if q == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= N {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
i:
	if p == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1 + 28
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == A {
		F = A
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = 0
	r = Q
	s = Q
r:
	if k != r {
		goto s
	}
	e = m.Env.Malloc(m, int32(47))
	a = m.M
	if e == 0 {
		goto t
	}
	i = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(e)+39)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(e))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 201863462912
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = -4294967249
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if aD != 0 {
		goto u
	}
	Fn422(m, b+48)
	a = m.M
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	Fn411(m, b+16)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto c
	}
v:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
a:
	Fn411(m, b+16)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto c
	}
	goto v
w:
	Fn194(m, 1, 45)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn194(m, 1, 47)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if uint32(k) <= uint32(F) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+F<<2+16)))
	n = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = n + 1
	if n == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = n
	if n != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	f = m.Env.Malloc(m, int32(45))
	a = m.M
	if f == 0 {
		goto w
	}
	j = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(f)+37)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(f))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 193273528320
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = -4294967251
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if aZ != 0 {
		goto x
	}
	Fn422(m, b+48)
	a = m.M
	goto d
y:
	F = ap
	goto k
s:
	d = *(*int32)(unsafe.Add(a, uint32(c+s+16)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
z:
	Fn520(m, b+48, b+16, r)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aN == 0 {
		goto A
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V == 0 {
		ah = d
		goto l
	}
	goto a
u:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if B != aE {
		goto m
	}
	t = l3 + 144
	aF = m.G0
	g = aF - 16
	m.G0 = g
	C = 4
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	S = R << 1
	if uint32(C) < uint32(S) {
		goto B
	}
	D = C
C:
	Fn259(m, g+C, R, aG, D, 4, 36)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aH != 1 {
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, aI, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = B + 1
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	l = aL + B*36
	bf = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bi
	aM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = aM
	goto d
B:
	D = S
	goto C
D:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aK
	m.G0 = g + 16
	goto m
b:
	ap = r + 1
	aq = s + 4
	if P<<2 != aq {
		r = ap
		s = aq
		goto r
	}
	goto y
n:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto b
E:
	w = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = W
	x = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = X
	if x == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	if w == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	if an != 0 {
		goto b
	}
	ao = w
	goto n
F:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj == 0 {
		ao = d
		goto n
	}
	goto b
l:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto a
A:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO != 1 {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = aQ
	X = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = aP
	aR = *(*int32)(unsafe.Add(a, uint32(aC+s)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	Y = aR + 8
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if aS != 1 {
		Z = Y
		goto G
	}
	aT = m.G1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[20]))))
	if aU == 3 {
		goto H
	}
	Fn406(m)
	a = m.M
H:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[21])))
	Z = aW + 8
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 100
	Fn702(m, b+88, l4, b+48)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aX == -1 {
		goto E
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aY
	bn = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bn
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	u = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = W
	v = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = X
	if v == ac {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	if u == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto a
	}
	ah = u
	goto l
x:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if G != a0 {
		goto p
	}
	z = l3 + 144
	a1 = m.G0
	h = a1 - 16
	m.G0 = h
	H = 4
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	as = ar << 1
	if uint32(H) < uint32(as) {
		goto I
	}
	I = H
J:
	Fn259(m, h+H, ar, a2, I, 4, 36)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a3 != 1 {
		goto K
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, a4, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = G + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	o = a7 + G*36
	bu = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(o))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bx
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = a8
	goto d
I:
	I = as
	goto J
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = I
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a6
	m.G0 = h + 16
	goto p
}
func Fn742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ay, b, c, k, az, J, aA, aB, K, L, p, q, N, O, A, P int32
	var aC, Q, r, s, e, i, aD, B, aE, t, aF, g, C, R, aG, S int32
	var D, aH, aI, aJ, aK, aL, l, aM, d, T, aN, U, V, aO, aP, W int32
	var aQ, X, aR, Y, aS, aT, aU, aV, aW, Z, E, aa, ab, aX, aY, ac int32
	var u, v, ad, ae, af, ag, ah, ai, aj, w, x, ak, al, am, an, ao int32
	var ap, aq, F, y, n, f, j, aZ, G, a0, z, a1, h, H, ar, a2 int32
	var as, I, a3, a4, a5, a6, a7, o, a8, at, au, av, aw int32
	var ax, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	ay = m.G0
	b = ay - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if az == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == J {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	aA = m.G2
	ax = base.I64_extend_i32_u(aA+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax | base.I64_extend_i32_u(b+100)
	aB = m.G1
	Fn214(m, b+52, aB+718, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	K = b + 48
	Fn548(m, l0+8, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn422(m, K)
	a = m.M
c:
	m.G0 = b + 112
	return
h:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= L {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
q:
	p = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if q == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= N {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
i:
	if p == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1 + 28
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == A {
		F = A
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = 0
	r = Q
	s = Q
r:
	if k != r {
		goto s
	}
	e = m.Env.Malloc(m, int32(47))
	a = m.M
	if e == 0 {
		goto t
	}
	i = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(e)+39)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(e))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 201863462912
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = -4294967249
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if aD != 0 {
		goto u
	}
	Fn422(m, b+48)
	a = m.M
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	Fn411(m, b+16)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto c
	}
v:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
a:
	Fn411(m, b+16)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto c
	}
	goto v
w:
	Fn194(m, 1, 45)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn194(m, 1, 47)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if uint32(k) <= uint32(F) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+F<<2+16)))
	n = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = n + 1
	if n == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = n
	if n != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	f = m.Env.Malloc(m, int32(45))
	a = m.M
	if f == 0 {
		goto w
	}
	j = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(f)+37)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(f))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 193273528320
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = -4294967251
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if aZ != 0 {
		goto x
	}
	Fn422(m, b+48)
	a = m.M
	goto d
y:
	F = ap
	goto k
s:
	d = *(*int32)(unsafe.Add(a, uint32(c+s+16)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
z:
	Fn520(m, b+48, b+16, r)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aN == 0 {
		goto A
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V == 0 {
		ah = d
		goto l
	}
	goto a
u:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if B != aE {
		goto m
	}
	t = l3 + 144
	aF = m.G0
	g = aF - 16
	m.G0 = g
	C = 4
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	S = R << 1
	if uint32(C) < uint32(S) {
		goto B
	}
	D = C
C:
	Fn259(m, g+C, R, aG, D, 4, 36)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aH != 1 {
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, aI, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = B + 1
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	l = aL + B*36
	bf = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bi
	aM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = aM
	goto d
B:
	D = S
	goto C
D:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aK
	m.G0 = g + 16
	goto m
b:
	ap = r + 1
	aq = s + 4
	if P<<2 != aq {
		r = ap
		s = aq
		goto r
	}
	goto y
n:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto b
E:
	w = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = W
	x = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = X
	if x == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	if w == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	if an != 0 {
		goto b
	}
	ao = w
	goto n
F:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj == 0 {
		ao = d
		goto n
	}
	goto b
l:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto a
A:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO != 1 {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = aQ
	X = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = aP
	aR = *(*int32)(unsafe.Add(a, uint32(aC+s)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	Y = aR + 8
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if aS != 1 {
		Z = Y
		goto G
	}
	aT = m.G1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[20]))))
	if aU == 3 {
		goto H
	}
	Fn406(m)
	a = m.M
H:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[21])))
	Z = aW + 8
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 100
	Fn730(m, b+88, l4, b+48)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aX == -1 {
		goto E
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aY
	bn = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bn
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	u = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = W
	v = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = X
	if v == ac {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	if u == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto a
	}
	ah = u
	goto l
x:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if G != a0 {
		goto p
	}
	z = l3 + 144
	a1 = m.G0
	h = a1 - 16
	m.G0 = h
	H = 4
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	as = ar << 1
	if uint32(H) < uint32(as) {
		goto I
	}
	I = H
J:
	Fn259(m, h+H, ar, a2, I, 4, 36)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a3 != 1 {
		goto K
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, a4, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = G + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	o = a7 + G*36
	bu = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(o))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bx
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = a8
	goto d
I:
	I = as
	goto J
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = I
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a6
	m.G0 = h + 16
	goto p
}
func Fn823(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var bp, b, bq, c, l, aa, ab, br, B, ac, ad, C, bs, bt, bu, s int32
	var f, ae, af, bv, ag, ah, ai, D, aj, ak, k, E, al, am, bw, n int32
	var t, an, e, ao, d, bx, by, F, ap, aq, u, ar, as, bz, at, bA int32
	var bB, au, G, av, bC, aw, ax, bD, H, bE, o int32
	var I, v, ay, az, w, aA, bF, aB, bG, x, bH, J, aC, K, L, N int64
	var y, aD, aE, aF, aG, z, O, aH, aI, P, aJ, aK, h, Q, bI, A int64
	var R, aL, aM, bJ, aN, bK, aO, aP, aQ, aR, aS, bL, aT, bM, aU, aV int64
	var p, aW, bN, aX, bO, q, S, aY, T, aZ, U, a0, V, a1, r, a2 int64
	var W, g, a3, a4, X, a5, a6, i, a7, a8, a9, ba, bb, bc, bd, Y int64
	var Z, be, bf, j, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	_ = bs
	bp = m.G0
	b = bp - 128
	m.G0 = b
	bq = 45
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bq)
	I = base.I64_reinterpret_f64(l0)
	v = I & 4503599627370495
	c = l1 + base.I32_wrap_i64(int64(uint64(I)>>63))
	l = base.I32_wrap_i64(int64(uint64(I)>>52)) & 2047
	if l != 0 {
		goto e
	}
	if v == 0 {
		goto f
	}
	f = -324
	O = v
	ae = -1073
	aH = -2
g:
	aI = 2
	P = O << (uint(aI) % 64)
	af = int32(uint32(f*3976597)>>16) + ae
	aJ = base.I64_extend_i32_u(af)
	aK = (P + aH) << (uint(aJ) % 64)
	h = 0
	bv = m.G1
	ag = bv + 480040 + (292-f)<<4
	Q = *(*int64)(unsafe.Add(a, uint32(ag)))
	m.Env.X__multi3(m, b+48, aK, h, Q, h)
	a = m.M
	bI = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	A = 1
	R = bI + A
	m.Env.X__multi3(m, b+32, aK, h, R, h)
	a = m.M
	aL = (P | aI) << (uint(aJ) % 64)
	m.Env.X__multi3(m, b+80, aL, h, Q, h)
	a = m.M
	m.Env.X__multi3(m, b+64, aL, h, R, h)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	aN = aM + bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aO = O & A
	aP = base.I64_extend_i32_u(base.B2i32(uint64(aN) < uint64(aM))) + bK | base.I64_extend_i32_u(base.B2i32(uint64(A) < uint64(aN))) - aO
	aQ = 40
	aR = base.I64_div_u_s(aP, aQ)
	aS = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aT = aS + bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aU = base.I64_extend_i32_u(base.B2i32(uint64(aT) < uint64(aS))) + bM | base.I64_extend_i32_u(base.B2i32(uint64(A) < uint64(aT))) + aO
	if uint64(aU) <= uint64(aR*aQ) {
		goto h
	}
	aV = P << (uint(base.I64_extend_i32_u(af&63)) % 64)
	p = 0
	m.Env.X__multi3(m, b+16, aV, p, Q, p)
	a = m.M
	m.Env.X__multi3(m, b, aV, p, R, p)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aX = aW + bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	q = base.I64_extend_i32_u(base.B2i32(uint64(aX) < uint64(aW))) + bO
	S = int64(uint64(q) >> 2)
	aY = 1
	T = S + aY
	aZ = (T + S) << (uint(aY) % 64)
	if p <= q-aZ {
		goto i
	}
	D = 1
d:
	if D != 0 {
		goto j
	}
	a1 = T
k:
	if uint64(aU) <= uint64(q&-4) {
		goto l
	}
	r = T
m:
	if l != 0 {
		k = f
		g = r
		goto a
	}
	if 9999999999999999 < uint64(r) {
		k = f
		g = r
		goto a
	}
	aj = f
	a2 = r
n:
	ak = aj + -1
	W = a2 * 10
	if W < 10000000000000000 {
		aj = ak
		a2 = W
		goto n
	}
	k = ak
	g = W
a:
	a3 = base.I64_div_u_s(g, int64(100000000))
	E = base.I32_wrap_i64(a3)
	al = 100000000
	am = base.I32_div_u_s(E, al)
	bw = am + 48
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bw)
	n = c + 1
	t = n + base.B2i32(99999999 < uint32(E))
	a4 = base.I64_extend_i32_u(E - am*al)
	X = 40
	a5 = int64(uint64(a4*109951163)>>(uint(X)%64))*4294957296 + a4
	a6 = int64(uint64(a5*5243)>>19)&545460846719*65436 + a5
	i = int64(uint64(a6*103)>>10)&4222189076152335*246 + a6
	a7 = 56
	a8 = 65280
	a9 = 16711680
	ba = 24
	bb = 4278190080
	bc = 8
	bd = i<<(uint(a7)%64) | i&a8<<(uint(X)%64) | (i&a9<<(uint(ba)%64) | i&bb<<(uint(bc)%64)) | (int64(uint64(i)>>(uint(bc)%64))&bb | int64(uint64(i)>>(uint(ba)%64))&a9 | (int64(uint64(i)>>(uint(X)%64))&a8 | int64(uint64(i)>>(uint(a7)%64))))
	*(*int64)(unsafe.Add(a, uint32(t))) = bd | 3472328296227680304
	if 9999999999999999 < g {
		goto o
	}
	an = 15
p:
	e = an + k
	Y = g - a3*100000000
	if Y == 0 {
		bn = bd
		ao = t
		goto q
	}
	Z = 40
	be = int64(uint64(Y*109951163)>>(uint(Z)%64))*4294957296 + Y
	bf = int64(uint64(be*5243)>>19)&545460846719*65436 + be
	j = int64(uint64(bf*103)>>10)&4222189076152335*246 + bf
	bg = 56
	bh = 65280
	bi = 16711680
	bj = 24
	bk = 4278190080
	bl = 8
	bm = j<<(uint(bg)%64) | j&bh<<(uint(Z)%64) | (j&bi<<(uint(bj)%64) | j&bk<<(uint(bl)%64)) | (int64(uint64(j)>>(uint(bl)%64))&bk | int64(uint64(j)>>(uint(bj)%64))&bi | (int64(uint64(j)>>(uint(Z)%64))&bh | int64(uint64(j)>>(uint(bg)%64))))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bm | 3472328296227680304
	bn = bm
	ao = t + 8
q:
	bo = 1
	d = ao + int32(uint32(70-base.I32_wrap_i64(base.I64_clz(bn<<(uint(bo)%64)|bo)))>>3) - n
	if uint32(e+5) < 21 {
		goto r
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	by = 46
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bx)
	F = 1
	ap = c + d + base.B2i32(uint32(F) < uint32(d))
	aq = e >> 31
	u = e ^ aq - aq
	ar = ap + base.B2i32(9 < u)
	as = int32(uint32(u*5243) >> 19)
	bz = as + 48
	*(*uint8)(unsafe.Add(a, uint32(ar)+1)) = uint8(bz)
	at = ar + F + base.B2i32(99 < u)
	bA = m.G1
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bA+489912+as*-200+u<<(uint(F)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(bB)
	if e < 0 {
		goto s
	}
	au = 11109
t:
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(au)
	o = at + 2
b:
	m.G0 = b + 128
	return o
c:
	f = (s + ab) >> 20
	O = ay
	ae = l + -1074
	aH = z
	goto g
f:
	bt = 48
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bt)
	bu = 11824
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bu)
	o = c + 3
	goto b
e:
	aa = l + -1075
	ab = aa * 315653
	ay = v | 4503599627370496
	if v == 0 {
		z = -1
		s = -131072
		goto c
	}
	br = m.G1
	B = ab >> 20
	ac = br + 480040 + (292-B)<<4
	az = *(*int64)(unsafe.Add(a, uint32(ac)))
	w = 0
	ad = B*-217707>>16 + aa
	aA = ay << (uint(base.I64_extend_i32_u(ad+1)) % 64)
	m.Env.X__multi3(m, b+112, az, w, aA, w)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	m.Env.X__multi3(m, b+96, bF, w, aA, w)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	x = aB + bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	J = base.I64_extend_i32_u(base.B2i32(uint64(x) < uint64(aB))) + bH
	aC = base.I64_rem_u_s(J, int64(10))
	C = 0
	K = -2
	if x == int64(-9223372036854775807-1) {
		z = K
		s = C
		goto c
	}
	L = aC<<60 | int64(uint64(x)>>4)
	N = int64(uint64(az) >> (uint(base.I64_extend_i32_u(4-ad)) % 64))
	if L == N {
		z = K
		s = C
		goto c
	}
	y = L + N
	if 18446744073709551613 < uint64(y+6917529027641081855) {
		z = K
		s = C
		goto c
	}
	bs = base.B2i32(11529215046068469759 < uint64(y))
	if 11529215046068469759 < uint64(y) {
		goto u
	}
	aD = 0
v:
	aE = J - aC + aD
	if 11529215046068469759 < uint64(y) {
		goto w
	}
	aF = J + int64(uint64(x)>>63)
x:
	if uint64(L) <= uint64(N) {
		goto y
	}
	aG = aF
z:
	k = B
	g = aG
	goto a
u:
	aD = 10
	goto v
w:
	aF = aE
	goto x
y:
	aG = aE
	goto z
i:
	if q|base.I64_extend_i32_u(base.B2i32(1 < uint64(aX))) == aZ {
		goto A
	}
	D = 0
	goto d
h:
	U = aR * 10
	if l != 0 {
		k = f
		g = U
		goto a
	}
	if 39999999999999999 < uint64(aP) {
		k = f
		g = U
		goto a
	}
	ah = f
	a0 = U
B:
	ai = ah + -1
	V = a0 * 10
	if V < 10000000000000000 {
		ah = ai
		a0 = V
		goto B
	}
	k = ai
	g = V
	goto a
A:
	D = base.B2i32(q&4 == 0)
	goto d
j:
	a1 = S
	goto k
l:
	r = a1
	goto m
o:
	an = 16
	goto p
r:
	if d+-1 <= e {
		goto C
	}
	if -1 < e {
		goto D
	}
	G = 1 - e
	av = c + G
	if d == 0 {
		goto E
	}
	base.MemoryCopy(m, av, n, d)
E:
	if G == 0 {
		goto F
	}
	base.MemoryFill(m, c, int32(48), G)
F:
	bC = 46
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bC)
	o = av + d
	goto b
s:
	au = 11621
	goto t
D:
	H = e + 1
	if H == 0 {
		goto G
	}
	base.MemoryCopy(m, c, n, H)
G:
	bE = 46
	*(*uint8)(unsafe.Add(a, uint32(c+H))) = uint8(bE)
	o = c + d + 1
	goto b
C:
	if d == 0 {
		goto H
	}
	base.MemoryCopy(m, c, n, d)
H:
	aw = e + 3
	ax = aw - d
	if ax == 0 {
		goto I
	}
	base.MemoryFill(m, c+d, int32(48), ax)
I:
	bD = 46
	*(*uint8)(unsafe.Add(a, uint32(c+e+1))) = uint8(bD)
	o = c + aw
	goto b
}
func Fn1074(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, i, X, Y, Z, o, g, aa, ab, ac, j, ad, ae, af, p int32
	var ag, k, e, ah, ai, aj, q, ak, c, al, r, am, f, l, an, ao int32
	var ap, s, aq, ar, n, t, as, at, au, u, av, d, aw, v, w, x int32
	var y, z, ax, ay, az, A, B, C, D, aA, E, aB, F, G, H, I int32
	var J, aC, aD, K, aE, L, N, aF, O, P, h, Q, R int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, S, T, U, V int64
	W = m.G0
	b = W - 336
	m.G0 = b
	i = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = aG
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if X != 2 {
		goto h
	}
	o = i + 511228
i:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn962(m, b+24, g, aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ab != 1 {
		goto j
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 336
	return
h:
	Y = m.G1
	Z = Fn272(m, Y+511224, b+288)
	a = m.M
	o = Z
	goto i
j:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	j = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = aL
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if ad != 2 {
		goto k
	}
	p = j + 511292
l:
	Fn974(m, b+24, g, p)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ag != 1 {
		goto m
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
k:
	ae = m.G1
	af = Fn272(m, ae+511288, b+288)
	a = m.M
	p = af
	goto l
m:
	k = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = aQ
	ah = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if ah != 2 {
		goto n
	}
	q = k + 511244
o:
	Fn1049(m, b+24, g, q)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ak != 1 {
		goto p
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	if 0 < ay {
		goto q
	}
	Fn224(m, e)
	a = m.M
	goto a
n:
	ai = m.G1
	aj = Fn272(m, ai+511240, b+288)
	a = m.M
	q = aj
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
r:
	az = *(*int32)(unsafe.Add(a, uint32(b)+300))
	A = *(*int32)(unsafe.Add(a, uint32(b)+296))
	B = *(*int32)(unsafe.Add(a, uint32(b)+292))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aA != 0 {
		goto s
	}
	E = 0
t:
	Fn1110(m, b+288, l1, E, 2)
	a = m.M
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if aB != 1 {
		goto u
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+146)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+154)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+162)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+170)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	F = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G + -1
	if G != F {
		goto v
	}
	Fn489(m, b+136)
	a = m.M
v:
	Fn402(m, b+132)
	a = m.M
	if B == 0 {
		goto w
	}
	m.Env.Free(m, A)
	a = m.M
w:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
p:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if al != 0 {
		goto x
	}
	r = 0
y:
	Fn850(m, b+24, b+16, r, l2)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if am != 1 {
		goto z
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
f:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
x:
	r = b + 12
	goto y
z:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	l = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aZ
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 335
	if an != 2 {
		goto A
	}
	s = l + 511260
B:
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn973(m, b+216, g, aq)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+216)))
	if ar != 1 {
		goto C
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x + -1
	if x != 1 {
		goto f
	}
	Fn489(m, b+20)
	a = m.M
	goto f
A:
	ao = m.G1
	ap = Fn272(m, ao+511256, b+24)
	a = m.M
	s = ap
	goto B
C:
	n = m.G1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+217)))
	a4 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = a4
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 335
	if as != 2 {
		goto D
	}
	u = n + 511276
E:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	d = m.Env.PyObject_GetAttr(m, e, av)
	a = m.M
	if d != 0 {
		goto F
	}
	Fn286(m, b+24)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if a5 != 1 {
		goto G
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a9
H:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
D:
	at = m.G1
	au = Fn272(m, at+511272, b+24)
	a = m.M
	u = au
	goto E
F:
	Fn434(m, b+288, d)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if aw != 1 {
		goto r
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
G:
	Fn189(m, b+256)
	a = m.M
	goto H
s:
	E = b + 12
	goto t
u:
	if t == 2 {
		goto I
	}
	J = t
J:
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	aC = 27
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(base.B2i32(aD == K))
	aE = Fn1054(m, b+24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aE
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn323(m, aF)
	a = m.M
	goto b
I:
	J = 0
	goto J
}
func Fn1128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aD, b, p, aE, aF, aG, J, aH, aI, aJ, c, K, q, L, N, O int32
	var P, Q, r, aK, s, R, t, S, T, u, U, V, aL, aM, aN, j int32
	var v, w, W, X, aO, aP, d, aQ, aR, aS, Y, x, Z, aa, ab, ac int32
	var ad, y, n, ae, k, aT, z, af, A, ag, ah, B, ai, aj, aU, aV int32
	var aW, aX, aY, o, ak, aZ, e, C, al, D, am, a0, an, E, F, a1 int32
	var a2, a3, a4, a5, G, f, a6, a7, ao, a8, H, ap, aq, ar, as, a9 int32
	var g, at, au, ba, bb, bc, l, h, i, bd, be, I, av, aw, ax, ay int32
	var az, aA int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, aB, aC, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP int64
	aD = m.G0
	b = aD - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	p = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = bf
	aE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 239
	if aE != 2 {
		goto i
	}
	J = p + 501164
j:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn1137(m, b+40, aH, aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aJ != 1 {
		goto k
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 240
	return
i:
	aF = m.G1
	aG = Fn272(m, aF+501160, b+200)
	a = m.M
	J = aG
	goto j
l:
	Fn194(m, 4, 144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= K {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
n:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	N = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 96
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 239
	if uint32(q) < uint32(O) {
		goto o
	}
	P = O
p:
	if P == 0 {
		j = c
		goto e
	}
	Q = c
	r = L
q:
	aK = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(aK+r<<2)))
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = R + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r + 1
	Fn1138(m, b+200, b+120, s)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	if t != 254 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	U = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(T) < uint32(U) {
		goto t
	}
	V = U
u:
	if uint32(S) < uint32(V) {
		Q = u
		r = S
		goto q
	}
	j = u
e:
	v = 4
	w = 0
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if W <= 1073741823 {
		goto v
	}
	l = 0
	h = v
	i = w
b:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if bJ != 1 {
		goto w
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	bd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	be = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if i == 0 {
		goto x
	}
	I = h
	av = i
y:
	Fn508(m, I)
	a = m.M
	aw = av + -1
	if aw != 0 {
		I = I + 36
		av = aw
		goto y
	}
x:
	if l == 0 {
		goto z
	}
	m.Env.Free(m, h)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = be
	bN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay == 0 {
		goto c
	}
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	goto a
A:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = br
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+190)))
	*(*uint8)(unsafe.Add(a, uint32(b)+122)) = uint8(aO)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+188)))
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(aP)
	d = m.Env.Malloc(m, int32(144))
	a = m.M
	if d == 0 {
		goto l
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(d))) = bv
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(t)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d)+33)) = uint16(aQ)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+122)))
	*(*uint8)(unsafe.Add(a, uint32(d)+35)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 4
	bw = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bw
	aB = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Y = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aS
	x = base.I32_wrap_i64(aC)
	Z = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b + 239
	ab = base.I32_wrap_i64(aB)
	if uint32(ab) < uint32(Z) {
		goto B
	}
	ac = Z
C:
	if uint32(ac) <= uint32(aa) {
		g = x
		goto d
	}
	ad = b + 233
	y = x
	n = aa
	ae = d
	k = 1
f:
	aT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = *(*int32)(unsafe.Add(a, uint32(aT+n<<2)))
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n + 1
	Fn1138(m, b+200, b+188, z)
	a = m.M
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	if A != 254 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+128))
	B = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ai = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(ah) < uint32(ai) {
		goto F
	}
	aj = ai
G:
	if uint32(ag) < uint32(aj) {
		y = B
		n = ag
		goto f
	}
	g = B
d:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	l = ba
	h = bb
	i = bc
	goto b
o:
	P = q
	goto p
s:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+233)))
	*(*uint16)(unsafe.Add(a, uint32(b)+188)) = uint16(aL)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+235)))
	*(*uint8)(unsafe.Add(a, uint32(b)+190)) = uint8(aM)
	if t != 255 {
		goto A
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	j = aN
	goto e
t:
	V = T
	goto u
v:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		l = 0
		h = v
		i = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = 0
	h = v
	i = w
	goto b
B:
	ac = ab
	goto C
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	g = a9
	goto d
E:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bA
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(aU)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+150)) = uint8(aV)
	if A == 255 {
		goto H
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bE
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+150)))
	*(*uint8)(unsafe.Add(a, uint32(b)+190)) = uint8(aW)
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+148)))
	*(*uint16)(unsafe.Add(a, uint32(b)+188)) = uint16(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k != aY {
		G = ae
		goto h
	}
	o = b + 108
	ak = 1
	aZ = m.G0
	e = aZ - 16
	m.G0 = e
	C = ak + k
	if uint32(ak) <= uint32(C) {
		goto I
	}
	al = 0
	Fn257(m, al, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aj = ah
	goto G
h:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+200))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+208))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+216))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+224))
	f = G + k*36
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bI
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bH
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bG
	*(*int64)(unsafe.Add(a, uint32(f))) = bF
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+190)))
	*(*uint8)(unsafe.Add(a, uint32(f)+35)) = uint8(a6)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+188)))
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(a7)
	ao = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a8
	H = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ap = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b + 239
	if uint32(aq) < uint32(ap) {
		goto J
	}
	as = ap
K:
	if uint32(ar) < uint32(as) {
		y = H
		n = ar
		ae = G
		k = ao
		goto f
	}
	g = H
	goto d
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	G = a5
	goto h
I:
	D = 4
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	an = am << 1
	if uint32(C) < uint32(an) {
		goto M
	}
	E = C
N:
	if uint32(E) < uint32(D) {
		goto O
	}
	F = E
P:
	Fn259(m, e+D, am, a0, F, 4, 36)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a1 != 1 {
		goto Q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, a2, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	E = an
	goto N
O:
	F = D
	goto P
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a4
	m.G0 = e + 16
	goto L
J:
	as = aq
	goto K
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1153(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aG, b, w, E, h, F, G, aH, e, H, c, aI, aJ, aK, n, aL int32
	var aM, aN, I, aO, aP, k, x, p, aQ, J, K, L, aR, aS, aT, aU int32
	var aV, aW, N, O, aX, aY, aZ, a0, P, Q, i, q, R, a1, a2, a3 int32
	var a4, a5, a6, S, a7, a8, a9, r, ba, bb, T, s, U, bc, V, d int32
	var bd, be, g, W, y, o, X, bf, bg, bh, Y, Z, j, t, bi, aa int32
	var ab, ac, ad, bj, z, bk, f, ae, af, bl, ag, ah, ai, aj, ak, al int32
	var am, A, an, ao, B, u, C, bm, ap, aq, ar, as, at, au, av, aw int32
	var bn, l, D, ax, bo, bp, bq, ay, az, br, bs, aA, aB, aC, aD int32
	var bt, v, bu, bv, bw, bx, by, bz, aE, aF, bA int64
	aG = m.G0
	b = aG - 160
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(E) < uint32(F) {
		goto o
	}
	G = F
p:
	if uint32(G) <= uint32(w) {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e = *(*int32)(unsafe.Add(a, uint32(aH+w<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
q:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w + 1
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+87)))
	if aJ&16 != 0 {
		goto r
	}
	aK = m.G6
	n = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741824 <= n {
		goto d
	}
	aL = m.G6
	*(*int32)(unsafe.Add(a, uint32(aL))) = n + 1
	if n == 1073741823 {
		goto d
	}
	aM = m.G6
	*(*int32)(unsafe.Add(a, uint32(aM))) = n
	if n != 0 {
		goto d
	}
	aN = m.G6
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
d:
	Fn484(m, b+8, e)
	a = m.M
	I = 1
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aO != I {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aP == 0 {
		i = h
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if x == 0 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if p == 0 {
		goto u
	}
	m.T0[p].(func(*base.Module, int32))(m, x)
	a = m.M
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aQ == 0 {
		i = p
		goto c
	}
	m.Env.Free(m, x)
	a = m.M
	i = p
c:
	v = m.Env.PyLong_AsLongLong(m, e)
	a = m.M
	if v != -1 {
		goto v
	}
	q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if q == 0 {
		goto f
	}
	R = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[0])))
	if a2 == 2 {
		goto w
	}
	Fn187(m, b+159)
	a = m.M
w:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[1])))
	if a1 != a4 {
		goto x
	}
	Fn193(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = b + 160
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0))) = aB
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto g
o:
	G = E
	goto p
i:
	bA = *(*int64)(unsafe.Add(a, uint32(c)))
	if bA == 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bn == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+32))
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if D == 0 {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if ax == 0 {
		goto z
	}
	m.T0[ax].(func(*base.Module, int32))(m, D)
	a = m.M
z:
	bo = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bo == 0 {
		goto a
	}
	m.Env.Free(m, D)
	a = m.M
a:
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	br = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+37)) = uint16(br)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(bs)
	goto e
j:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		C = B
		goto k
	}
	u = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		C = u
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	C = u
k:
	bm = m.G1
	ap = ao | al&255
	aq = 0
	if an != 0 {
		goto A
	}
	aA = aq
	aB = am
	aC = ap
	aD = A
	goto h
l:
	al = ag
	am = ah
	A = ai
	an = aj
	ao = ak
	goto j
B:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	z = m.G1
	bk = m.G0
	f = bk - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 461977
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z + 526252
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 159
	ae = m.G2
	aE = 32
	af = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(ae+28)<<(uint(aE)%64) | base.I64_extend_i32_u(f+af)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(ae+af)<<(uint(aE)%64) | base.I64_extend_i32_u(f)
	bl = m.G1
	Fn217(m, bl+3518, f+16, z+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = bj
	aB = J
	aC = e
	aD = K
	goto h
f:
	ab = base.I32_wrap_i64(v)
	ac = ab >> 31
	ad = ab ^ ac - ac
	ag = ad
	ah = 2
	ai = i
	aj = 0
	ak = ad & -256
	goto l
b:
	t = m.Env.Malloc(m, int32(8))
	a = m.M
	if t == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 47
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(t))) = bi + 52444
	aa = 0
	al = aa
	am = j
	A = t
	an = 1
	ao = aa
	goto j
F:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[2])))
	if 0 < bh {
		goto G
	}
	Fn224(m, g)
	a = m.M
	j = g
	goto b
m:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if X == 0 {
		goto H
	}
	m.T0[X].(func(*base.Module, int32))(m, y)
	a = m.M
H:
	bf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bf == 0 {
		j = o
		goto b
	}
	m.Env.Free(m, y)
	a = m.M
	j = o
	goto b
x:
	s = b + 112
	U = 0
	bc = m.G0
	V = 48
	d = bc - V
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(U)
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bd)
	Fn3039(m, d+36, d+47)
	a = m.M
	bw = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = bz
	m.G0 = d + V
	be = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if be == 0 {
		j = R
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+136))
	W = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if W == 0 {
		goto F
	}
	y = W
	o = g
	goto m
s:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = T
	ah = I
	ai = h
	aj = 0
	ak = T & -256
	goto l
t:
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[2])))
	if 0 < a0 {
		goto I
	}
	Fn224(m, k)
	a = m.M
	i = h
	goto c
r:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	K = m.Env.PyUnicode_AsUTF8AndSize(m, e, b+8)
	a = m.M
	if K != 0 {
		goto E
	}
	L = b + 85
	Fn239(m, b+56)
	a = m.M
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto n
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aX)
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aY)
	ar = aR
	as = aS
	at = aT
	au = aU
	aF = bt
	av = aV
	aw = aW
	goto i
I:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		i = h
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = h
	goto c
v:
	a5 = m.G1
	if -2147483648 <= v {
		goto J
	}
	S = a5 + 85979
K:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4294967296
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7 + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 144
	a8 = Fn439(m, b+8, S, 38)
	a = m.M
	if a8 != 0 {
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	bu = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	r = m.Env.Malloc(m, int32(12))
	a = m.M
	if r == 0 {
		goto C
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ba
	bv = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(r))) = bv
	bb = m.G1
	y = r
	o = bb + 526548
	goto m
J:
	a6 = m.G1
	if v < 2147483648 {
		goto f
	}
	S = a6 + 85941
	goto K
G:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		j = g
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		j = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = g
	goto b
A:
	ar = aq
	as = bm + 493664
	at = A
	au = 1
	aF = 0
	av = C
	aw = ap
	goto i
y:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[2])))
	if !(0 < bq) {
		Fn224(m, l)
		a = m.M
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
}
func Fn1636(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, j, Q, R, S, q, e, T, c, U, V, g, r, s, k int32
	var W, X, Y, t, u, Z, l, aa, ab, ac, h, n, ad, ae, af, v int32
	var ag, ah, ai, w, x, d, o, aj, ak, al, y, am, an, ao, z, A int32
	var ap, aq, B, C, D, p, ar, as, at, E, au, F, i, av, f, aw int32
	var ax, G, ay, H, az, aA, aB, aC, I, J int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, K, L, N, O int64
	P = m.G0
	b = P - 336
	m.G0 = b
	j = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = aD
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if Q != 2 {
		goto e
	}
	q = j + 506428
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1728(m, b+8, e, q)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T != 1 {
		goto g
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 336
	return
e:
	R = m.G1
	S = Fn272(m, R+506424, b+288)
	a = m.M
	q = S
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto c
	}
	Fn1727(m, b+208, c)
	a = m.M
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if U == 0 {
		goto h
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
j:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[2])))
	if 0 < aC {
		goto k
	}
	Fn224(m, c)
	a = m.M
	goto a
c:
	k = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = aM
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if W != 2 {
		goto l
	}
	t = k + 502540
m:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn973(m, b+288, e, u)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if Z != 1 {
		goto n
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
o:
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if c == 0 {
		goto a
	}
	goto j
p:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
	if V != 0 {
		goto c
	}
	g = m.Env.Malloc(m, int32(8))
	a = m.M
	if g == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 36
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(r)
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 59995
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = s + 493680
	goto i
l:
	X = m.G1
	Y = Fn272(m, X+502536, b+288)
	a = m.M
	t = Y
	goto m
n:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	if l2 == 0 {
		h = l
		goto d
	}
	if l&255 != 2 {
		h = l
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, b+248, aa, u)
	a = m.M
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	if ab != 0 {
		goto o
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+249)))
	h = ac
d:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	n = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = aR
	ad = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 335
	if ad != 2 {
		goto q
	}
	v = n + 506492
r:
	Fn1728(m, b+288, e, v)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ag != 1 {
		goto s
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if c == 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	if 0 < ai {
		goto t
	}
	Fn224(m, c)
	a = m.M
	goto a
q:
	ae = m.G1
	af = Fn272(m, ae+506488, b+248)
	a = m.M
	v = af
	goto r
s:
	d = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	o = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = aW
	aj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 335
	if aj != 2 {
		goto u
	}
	y = o + 506444
v:
	Fn1728(m, b+288, e, y)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if am != 1 {
		goto w
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if d == 0 {
		goto b
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	if 0 < ao {
		goto x
	}
	Fn224(m, d)
	a = m.M
b:
	if c == 0 {
		goto a
	}
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[2])))
	if 0 < aq {
		goto y
	}
	Fn224(m, c)
	a = m.M
	goto a
t:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
u:
	ak = m.G1
	al = Fn272(m, ak+506440, b+248)
	a = m.M
	y = al
	goto v
w:
	D = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = D
	p = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = a1
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 335
	if ar != 2 {
		goto z
	}
	E = p + 506460
A:
	Fn1728(m, b+288, e, E)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if au != 1 {
		goto B
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn985(m, b+204)
	a = m.M
	Fn985(m, b+200)
	a = m.M
	Fn985(m, b+196)
	a = m.M
	goto a
x:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
y:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
z:
	as = m.G1
	at = Fn272(m, as+506456, b+248)
	a = m.M
	E = at
	goto A
B:
	F = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	i = m.G1
	av = m.G0
	f = av - 16
	m.G0 = f
	a6 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = a6
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 15
	if aw != 2 {
		goto C
	}
	G = i + 506476
D:
	m.G0 = f + 16
	Fn1728(m, b+288, e, G)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ay != 1 {
		goto E
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn985(m, b+156)
	a = m.M
	Fn985(m, b+204)
	a = m.M
	Fn985(m, b+200)
	a = m.M
	Fn985(m, b+196)
	a = m.M
	goto a
C:
	ax = Fn272(m, i+506472, f)
	a = m.M
	G = ax
	goto D
E:
	if h&255 == 2 {
		goto F
	}
	H = h
G:
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(H)
	az = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 20
	aA = Fn1054(m, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA
	goto a
F:
	H = 0
	goto G
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1659(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, b, s, V, W, X, z, o, A, Y, t, Z, aa, ab, q, u int32
	var ac, ad, ae, B, af, ag, ah, v, d, ai, aj, ak, C, al, am, an int32
	var w, D, ao, ap, aq, E, ar, as, at, x, F, au, av, aw, G, ax int32
	var ay, az, H, aA, aB, aC, I, aD, aE, aF, aG, g, h, i, aH, J int32
	var e, aI, aJ, aK, p, aL, c, K, r int32
	var aM, aN, aO, aP, aQ, aR, L, aS, aT, aU, j, aV, N, aW, aX, aY int64
	var aZ, a0, O, a1, a2, a3, a4, a5, P, a6, a7, a8, a9, Q, ba, bb int64
	var bc, bd, be, bf, k, l, n, f, bg, bh, bi, bj, y, R, S, T int64
	U = m.G0
	b = U - 208
	m.G0 = b
	s = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = aM
	V = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 207
	if V != 2 {
		goto e
	}
	z = s + 502540
f:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn973(m, b+160, o, A)
	a = m.M
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if Y != 1 {
		goto g
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
h:
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+166)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+174)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+182)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+190)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	r = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 208
	return
e:
	W = m.G1
	X = Fn272(m, W+502536, b+160)
	a = m.M
	z = X
	goto f
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+161)))
	if l2 == 0 {
		q = t
		goto d
	}
	if t&255 != 2 {
		q = t
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, b+120, Z, A)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if aa != 0 {
		goto h
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	q = ab
d:
	u = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = aR
	ac = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 207
	if ac != 2 {
		goto i
	}
	B = u + 501484
j:
	Fn1746(m, b+160, o, B)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if af != 1 {
		goto k
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+196))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+188))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+176))
	g = ah
	h = ag
	i = base.I32_wrap_i64(L)
	k = int64(uint64(L) >> 32)
	l = aS
	n = aT
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k<<32 | base.I64_extend_i32_u(i)
	r = 1
	goto c
i:
	ad = m.G1
	ae = Fn272(m, ad+501480, b+120)
	a = m.M
	B = ae
	goto j
l:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	J = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if d != 2 {
		f = j
		e = d
		goto a
	}
	if D != 2 {
		f = j
		e = d
		goto a
	}
	if F != 2 {
		f = j
		e = d
		goto a
	}
	if H != 2 {
		f = j
		e = d
		goto a
	}
	if I != 2 {
		f = j
		e = d
		goto a
	}
	if J != -1 {
		f = j
		e = d
		goto a
	}
	f = 0
	e = -1
a:
	Fn1745(m, b+40, l1, l2)
	a = m.M
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if aI == 0 {
		goto m
	}
	p = b + 40
n:
	bg = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	r = 1
	goto c
k:
	v = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(b)+176))
	j = *(*int64)(unsafe.Add(a, uint32(b)+168))
	d = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aV = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = aV
	ai = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 207
	if ai != 2 {
		goto o
	}
	C = v + 501532
p:
	Fn1746(m, b+160, o, C)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if al != 1 {
		goto q
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	am = *(*int32)(unsafe.Add(a, uint32(b)+196))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+188))
	an = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+176))
	g = an
	h = am
	i = base.I32_wrap_i64(N)
	k = int64(uint64(N) >> 32)
	l = aW
	n = aX
	goto b
o:
	aj = m.G1
	ak = Fn272(m, aj+501528, b+120)
	a = m.M
	C = ak
	goto p
q:
	w = m.G1
	aY = *(*int64)(unsafe.Add(a, uint32(b)+176))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	D = *(*int32)(unsafe.Add(a, uint32(b)+164))
	a0 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = a0
	ao = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 207
	if ao != 2 {
		goto r
	}
	E = w + 501500
s:
	Fn1746(m, b+160, o, E)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ar != 1 {
		goto t
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	as = *(*int32)(unsafe.Add(a, uint32(b)+196))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+188))
	at = *(*int32)(unsafe.Add(a, uint32(b)+184))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	g = at
	h = as
	i = base.I32_wrap_i64(O)
	k = int64(uint64(O) >> 32)
	l = a1
	n = a2
	goto b
r:
	ap = m.G1
	aq = Fn272(m, ap+501496, b+120)
	a = m.M
	E = aq
	goto s
t:
	x = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	F = *(*int32)(unsafe.Add(a, uint32(b)+164))
	a5 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = a5
	au = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 207
	if au != 2 {
		goto u
	}
	G = x + 501516
v:
	Fn1746(m, b+160, o, G)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ax != 1 {
		goto w
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+196))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+188))
	az = *(*int32)(unsafe.Add(a, uint32(b)+184))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	g = az
	h = ay
	i = base.I32_wrap_i64(P)
	k = int64(uint64(P) >> 32)
	l = a6
	n = a7
	goto b
u:
	av = m.G1
	aw = Fn272(m, av+501512, b+120)
	a = m.M
	G = aw
	goto v
w:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	H = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn1741(m, b+160, l1)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aA == 1 {
		Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
		aB = *(*int32)(unsafe.Add(a, uint32(b)+196))
		ba = *(*int64)(unsafe.Add(a, uint32(b)+188))
		aC = *(*int32)(unsafe.Add(a, uint32(b)+184))
		bb = *(*int64)(unsafe.Add(a, uint32(b)+176))
		g = aC
		h = aB
		i = base.I32_wrap_i64(Q)
		k = int64(uint64(Q) >> 32)
		l = ba
		n = bb
		goto b
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+168))
	I = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn1744(m, b+160, l1)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aD != 1 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+188))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+184))
	be = *(*int64)(unsafe.Add(a, uint32(b)+176))
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(b)+172)))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	g = aF
	h = aE
	i = aG
	k = bf
	l = bd
	n = be
	goto b
x:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	c = m.Env.Malloc(m, int32(112))
	a = m.M
	if c == 0 {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+110)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(aJ)
	if q&255 == 2 {
		goto z
	}
	K = q
A:
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = a8
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = aU
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	r = 0
	goto c
m:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	Fn1742(m, b+80, l2)
	a = m.M
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if aK == 0 {
		goto x
	}
	p = b + 80
	goto n
y:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	K = 0
	goto A
}
func Fn1787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ah, b, ai, aj, ak, al, am, an, q, j, ao, ap, aq, r, k, s int32
	var t, ar, l, as, at, au, D, av, h, u, aw, n, ax, ay, az, aA int32
	var v, aB, aC, aD, i, w, E, aE, F, aF, G, aG, H, I, J, aH int32
	var aI, c, K, L, o, aJ, aK, N, O, aL, x, y, aM, e, P, aN int32
	var z, A, aO, f, Q, aP, B, C, aQ, g, R, aR, aS, aT, d, S int32
	var T, p int32
	var aU, aV, aW, aX, U, V, W, X, Y, aY, aZ, a0, a1, Z, a2, a3 int64
	var a4, a5, aa, a6, a7, a8, a9, ab, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, ac, ad, ae, af, ag int64
	var bj float64
	ah = m.G0
	b = ah - 96
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn450(m, b+48)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aj == 1 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+52))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if ai == al {
		goto j
	}
	Fn450(m, b+48)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if am == 1 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q = *(*int32)(unsafe.Add(a, uint32(an)+8))
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = j + 1
	if j == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	if j != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	ao = Fn340(m, l1)
	a = m.M
	if ao != 0 {
		goto l
	}
	Fn450(m, b+48)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ap == 1 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	k = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= k {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = k + 1
	if k == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	if k != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	if l2 != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if t&268435456 != 0 {
		goto o
	}
	ar = m.G6
	l = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741824 <= l {
		h = s
		u = t
		goto f
	}
	as = m.G6
	*(*int32)(unsafe.Add(a, uint32(as))) = l + 1
	if l == 1073741823 {
		h = s
		u = t
		goto f
	}
	at = m.G6
	*(*int32)(unsafe.Add(a, uint32(at))) = l
	if l != 0 {
		h = s
		u = t
		goto f
	}
	au = m.G6
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(D)+84))
	h = D
	u = av
f:
	if u&134217728 != 0 {
		goto p
	}
	aw = m.G25
	n = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741824 <= n {
		v = h
		goto g
	}
	ax = m.G25
	*(*int32)(unsafe.Add(a, uint32(ax))) = n + 1
	if n == 1073741823 {
		v = h
		goto g
	}
	ay = m.G25
	*(*int32)(unsafe.Add(a, uint32(ay))) = n
	if n != 0 {
		v = h
		goto g
	}
	az = m.G25
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = aA
g:
	aB = m.G18
	if v == aB {
		goto q
	}
	Fn1779(m, b+48, l1)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aC == 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aD == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if E == 0 {
		goto t
	}
	m.T0[E].(func(*base.Module, int32))(m, w)
	a = m.M
t:
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aE == 0 {
		goto a
	}
	m.Env.Free(m, w)
	a = m.M
a:
	Fn353(m, b+48, l1)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aL == 0 {
		goto u
	}
	Fn633(m, b+48)
	a = m.M
n:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < S {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + 1
w:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	T = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	bi = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bi
	p = m.G1
	ac = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
b:
	m.G0 = b + 96
	return
x:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bh
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
h:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto b
c:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aS == -1 {
		goto x
	}
	goto h
r:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+56))
	Fn1790(m, b+8, l1, ba, 0)
	a = m.M
	goto c
y:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	B = m.G1
	C = 8
	aQ = m.G0
	g = aQ - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 206064
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B + 525636
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + C
	R = m.G2
	ab = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(R+28)<<(uint(ab)%64) | base.I64_extend_i32_u(g+C)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(R+C)<<(uint(ab)%64) | base.I64_extend_i32_u(g)
	aR = m.G1
	Fn217(m, aR+3518, g+16, B+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	z = m.G1
	A = 8
	aO = m.G0
	f = aO - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 206064
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z + 525636
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + A
	Q = m.G2
	aa = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(Q+28)<<(uint(aa)%64) | base.I64_extend_i32_u(f+A)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(Q+A)<<(uint(aa)%64) | base.I64_extend_i32_u(f)
	aP = m.G1
	Fn217(m, aP+3518, f+16, z+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	x = m.G1
	y = 8
	aM = m.G0
	e = aM - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 206064
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x + 525636
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + y
	P = m.G2
	Z = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(P+28)<<(uint(Z)%64) | base.I64_extend_i32_u(e+y)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(P+y)<<(uint(Z)%64) | base.I64_extend_i32_u(e)
	aN = m.G1
	Fn217(m, aN+3518, e+16, x+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[2])))
	if 0 < aK {
		goto z
	}
	Fn224(m, i)
	a = m.M
	goto a
q:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	L = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	aX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aX
	o = m.G1
	U = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	goto h
p:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1788(m, b+8, l1, l1+16, aI, l3)
	a = m.M
	goto c
o:
	Fn1265(m, b+48, l1)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	J = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if J == -1 {
		goto B
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aH
	aU = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	goto b
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = G + 1
C:
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 12884901887
	goto b
j:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + 1
D:
	aF = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 12884901887
	goto b
B:
	Fn1788(m, b+8, l1, I, H, l3)
	a = m.M
	goto c
z:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
u:
	bj = *(*float64)(unsafe.Add(a, uint32(b)+56))
	Fn1789(m, b+8, l1, bj)
	a = m.M
	Fn633(m, b+48)
	a = m.M
	goto c
v:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1807(m *base.Module, l0 int32) int32 {
	a := m.M
	var av, b, i, aw, n, z, E, ax, ay, az, F, G, o, p, H, I int32
	var A, J, K, L, N, O, P, Q, aA, R, S, T, U, V, B, j int32
	var aB, g, C, aC, aD, aE, W, q, X, r, t, aF, aG, aH, aI, aJ int32
	var u, Y, aK, Z, c, aL, aM, aa, ab, aN, ac, aO, aP, k, v, aQ int32
	var aR, aS, aT, aU, w, ad, aV, ae, d, aW, af, ag, aX, ah, aY, ai int32
	var aZ, aj, ak, x, a0, a1, a2, a3, a4, y, al, a5, am, e, a6, l int32
	var a7, s, D, an, a8, a9, ba, ao, ap, f, aq, ar, as, at, h, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, au, bB, bC, bD, bE int64
	av = m.G0
	b = av - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	i = m.Env.PyUnicode_AsUTF8AndSize(m, l0, b+8)
	a = m.M
	if i != 0 {
		goto m
	}
	Fn239(m, b+120)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aw == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+144))
	z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if z == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if E == 0 {
		goto o
	}
	m.T0[E].(func(*base.Module, int32))(m, z)
	a = m.M
o:
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ax == 0 {
		goto c
	}
	m.Env.Free(m, z)
	a = m.M
	h = 0
b:
	m.G0 = b + 160
	return h
e:
	bb = m.G1
	Fn2785(m, i, o, j, o, bb+500312)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = i + o
p:
	if i != p {
		goto q
	}
	h = 0
	goto b
c:
	h = 0
	goto b
n:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[2])))
	if !(0 < az) {
		Fn224(m, n)
		a = m.M
		h = 0
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
r:
	j = B - i + 1
	if j == 0 {
		goto d
	}
	if uint32(j) < uint32(o) {
		goto s
	}
	if o == j {
		goto d
	}
	goto e
q:
	H = -1
	I = p + H
	A = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if H < A {
		V = A
		B = I
		goto t
	}
	J = p + -2
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	L = base.I32_extend8_s(K)
	if L < -64 {
		goto u
	}
	T = K & 31
	U = J
v:
	V = T<<6 | A&63
	B = U
t:
	if V&2097119 != 69 {
		p = B
		goto p
	}
	goto r
u:
	N = p + -3
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	P = base.I32_extend8_s(O)
	if P < -64 {
		goto w
	}
	R = O & 15
	S = N
x:
	T = R<<6 | L&63
	U = S
	goto v
w:
	Q = p + -4
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	R = aA&7<<6 | P&63
	S = Q
	goto x
d:
	g = m.Env.PyUnicode_FromStringAndSize(m, i+j, o-j)
	a = m.M
	if g == 0 {
		goto y
	}
	C = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bc
	aC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 159
	if aC != 2 {
		goto z
	}
	W = C + 503452
A:
	q = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	r = m.Env.PyObject_VectorcallMethod(m, q, b+112, int32(-2147483647), int32(0))
	a = m.M
	if r != 0 {
		goto f
	}
	t = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if t == 0 {
		goto C
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[0])))
	if aH == 2 {
		goto D
	}
	Fn187(m, b+159)
	a = m.M
D:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[1])))
	if aG == aJ {
		goto E
	}
	u = b + 120
	Y = 0
	aK = m.G0
	Z = 48
	c = aK - Z
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(Y)
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aL)
	Fn3039(m, c+36, c+47)
	a = m.M
	bd = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = bg
	m.G0 = c + Z
	bh = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
f:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	if r != 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	bl = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
G:
	Fn440(m, b+8)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	h = 0
	goto b
s:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(i+j))))
	if aB < -64 {
		goto e
	}
	goto d
E:
	Fn193(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn189(m, b+48)
	a = m.M
	goto f
y:
	aM = m.G1
	Fn167(m, aM+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aD = m.G1
	aE = Fn272(m, aD+503448, b+112)
	a = m.M
	W = aE
	goto A
F:
	aN = m.G30
	ac = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ac {
		goto H
	}
	aO = m.G30
	*(*int32)(unsafe.Add(a, uint32(aO))) = ac + 1
H:
	aP = m.G30
	k = m.Env.PyObject_CallOneArg(m, aP, r)
	a = m.M
	if k == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
J:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	aX = m.G30
	ah = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ah {
		goto j
	}
	aY = m.G30
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ai
	if ai != 0 {
		goto j
	}
	aZ = m.G30
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
j:
	if k == 0 {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	au = m.Env.PyLong_AsLongLong(m, k)
	a = m.M
	if au != -1 {
		goto l
	}
	x = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if x == 0 {
		goto l
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[0])))
	if a2 == 2 {
		goto K
	}
	Fn187(m, b+159)
	a = m.M
K:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[1])))
	if a1 != a4 {
		goto L
	}
	Fn193(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	v = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if v == 0 {
		goto M
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[0])))
	if aS == 2 {
		goto N
	}
	Fn187(m, b+159)
	a = m.M
N:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[1])))
	if aR == aU {
		goto O
	}
	w = b + 120
	ad = 0
	aV = m.G0
	ae = 48
	d = aV - ae
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ad)
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aW)
	Fn3039(m, d+36, d+47)
	a = m.M
	bp = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = bs
	m.G0 = d + ae
	bt = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
P:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto J
O:
	Fn193(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn189(m, b+80)
	a = m.M
	goto P
a:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		h = f
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		h = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = f
	goto b
L:
	y = b + 120
	al = 0
	a5 = m.G0
	am = 48
	e = a5 - am
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(al)
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(a6)
	Fn3039(m, e+36, e+47)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(y))) = bE
	m.G0 = e + am
	l = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a7 == 0 {
		f = l
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+144))
	D = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if D == 0 {
		goto Q
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if an == 0 {
		goto R
	}
	m.T0[an].(func(*base.Module, int32))(m, D)
	a = m.M
R:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if a8 == 0 {
		f = l
		goto a
	}
	m.Env.Free(m, D)
	a = m.M
	f = l
	goto a
l:
	f = base.B2i32(uint64(au+-4301) < 18446744073709543015)
	goto a
Q:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[2])))
	if !(0 < ba) {
		Fn224(m, s)
		a = m.M
		f = l
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		f = l
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = l
	goto a
}
func Fn1834(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a6, b, a7, a8, x, Q, h, R, a9, d, o, y, S, z, A, T int32
	var U, V, W, ba, p, X, Y, bb, Z, aa, ab, bc, bd, ac, ad, ae int32
	var af, ag, q, i, be, bf, bg, B, ah, j, ai, bh, e, r, C, aj int32
	var D, E, ak, al, am, an, bi, s, ao, ap, bj, aq, ar, as, bk, bl int32
	var k, at, f, t, F, au, G, H, av, aw, ax, ay, bm, u, az, aA int32
	var bn, aB, I, bo, bp, l, aC, g, v, J, aD, K, L, aE, aF, aG int32
	var aH, bq, w, aI, aJ, br, aK, N, bs, bt, bu, bv, n, aL, aM, bw int32
	var bx, c, O, aN, by, aO, bz, aP, bA, bB, aQ, bC, bD, aR, P, aS int32
	var aT, bE, bF int32
	var bG, bH, bI, aU, bJ, aV, aW, bK, bL, bM, bN, aX, bO, aY, aZ, bP int64
	var bQ, bR, bS, a0, bT, a1, a2, bU, bV, bW, bX, a3, bY, a4, a5, bZ int64
	var b0, b1 int64
	a6 = m.G0
	b = a6 - 176
	m.G0 = b
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[2])))
	if a8 <= 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	Fn1844(m, b+16, l0, b+4)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if h == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	bH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	Fn1845(m, b+56)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = R & o
	bI = *(*int64)(unsafe.Add(a, uint32(d+y)))
	aU = bI & -9187201950435737472
	if aU != 0 {
		T = y
		aW = aU
		goto e
	}
	S = y
	z = 8
f:
	A = (S + z) & o
	bJ = *(*int64)(unsafe.Add(a, uint32(d+A)))
	aV = bJ & -9187201950435737472
	if aV == 0 {
		S = A
		z = z + 8
		goto f
	}
	T = A
	aW = aV
e:
	U = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aW)))>>3) + T) & o
	V = int32(*(*int8)(unsafe.Add(a, uint32(d+U))))
	if V < 0 {
		p = U
		X = V
		goto g
	}
	bK = *(*int64)(unsafe.Add(a, uint32(d)))
	W = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bK&-9187201950435737472))) >> 3)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d+W))))
	p = W
	X = ba
g:
	Y = int32(uint32(R) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(Y)
	bb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bb - X&Z
	*(*uint8)(unsafe.Add(a, uint32(d+(p+-8)&o+8))) = uint8(Y)
	aa = 136
	ab = d + (0-p)*aa
	base.MemoryCopy(m, ab+-136, b+40, aa)
	bc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bc + Z
	ac = ab
h:
	ad = ac + -120
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae == 0 {
		c = ad
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = b + 24
	q = ad
	i = af
j:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	switch be {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[2])))
	if bg <= 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ah + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	bL = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	Fn1844(m, b+16, q, b+4)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bh
	bM = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bM
	Fn1845(m, b+56)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	C = ai & r
	bN = *(*int64)(unsafe.Add(a, uint32(e+C)))
	aX = bN & -9187201950435737472
	if aX != 0 {
		ak = C
		aZ = aX
		goto p
	}
	aj = C
	D = 8
q:
	E = (aj + D) & r
	bO = *(*int64)(unsafe.Add(a, uint32(e+E)))
	aY = bO & -9187201950435737472
	if aY == 0 {
		aj = E
		D = D + 8
		goto q
	}
	ak = E
	aZ = aY
p:
	al = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aZ)))>>3) + ak) & r
	am = int32(*(*int8)(unsafe.Add(a, uint32(e+al))))
	if am < 0 {
		s = al
		ao = am
		goto r
	}
	bP = *(*int64)(unsafe.Add(a, uint32(e)))
	an = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bP&-9187201950435737472))) >> 3)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e+an))))
	s = an
	ao = bi
r:
	ap = int32(uint32(ai) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(e+s))) = uint8(ap)
	bj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bj - ao&aq
	*(*uint8)(unsafe.Add(a, uint32(e+(s+-8)&r+8))) = uint8(ap)
	ar = 136
	as = e + (0-s)*ar
	base.MemoryCopy(m, as+-136, b+40, ar)
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bk + aq
	n = as
a:
	aL = n + -120
	aM = i + 16
	if aM != af+ae<<4 {
		q = aL
		i = aM
		goto j
	}
	c = aL
i:
	O = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if uint32(O) < 2 {
		goto s
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aN != O {
		aO = aN
		goto t
	}
	Fn1843(m, c+96)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aO = by
t:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aP = bz + aO*12
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = bA
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = b0
	bB = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bB + 1
u:
	m.G0 = b + 176
	return
b:
	bw = m.G1
	bx = m.G1
	Fn217(m, bx+206209, 145, bw+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = bd
	goto h
m:
	bu = m.G1
	bv = m.G1
	Fn217(m, bv+206209, 145, bu+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(i)+4)))
	Fn1846(m, b+40, q+48, 0-bV)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto v
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn1845(m, b+40)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	J = aC & v
	bX = *(*int64)(unsafe.Add(a, uint32(g+J)))
	a3 = bX & -9187201950435737472
	if a3 != 0 {
		aE = J
		a5 = a3
		goto w
	}
	aD = J
	K = 8
x:
	L = (aD + K) & v
	bY = *(*int64)(unsafe.Add(a, uint32(g+L)))
	a4 = bY & -9187201950435737472
	if a4 == 0 {
		aD = L
		K = K + 8
		goto x
	}
	aE = L
	a5 = a4
w:
	aF = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(a5)))>>3) + aE) & v
	aG = int32(*(*int8)(unsafe.Add(a, uint32(g+aF))))
	if aG < 0 {
		w = aF
		aI = aG
		goto y
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(g)))
	aH = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bZ&-9187201950435737472))) >> 3)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g+aH))))
	w = aH
	aI = bq
y:
	aJ = int32(uint32(aC) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(g+w))) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(g+(w+-8)&v+8))) = uint8(aJ)
	br = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = br - aI&aK
	N = g - w<<7
	*(*int64)(unsafe.Add(a, uint32(N+-128))) = bW
	base.MemoryCopy(m, N+-120, b+40, int32(120))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bs + aK
	n = N
	goto a
k:
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(i)+4)))
	Fn1846(m, b+40, q+48, bQ)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k == 0 {
		goto z
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn1845(m, b+40)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	t = *(*int32)(unsafe.Add(a, uint32(k)+4))
	F = at & t
	bS = *(*int64)(unsafe.Add(a, uint32(f+F)))
	a0 = bS & -9187201950435737472
	if a0 != 0 {
		av = F
		a2 = a0
		goto A
	}
	au = F
	G = 8
B:
	H = (au + G) & t
	bT = *(*int64)(unsafe.Add(a, uint32(f+H)))
	a1 = bT & -9187201950435737472
	if a1 == 0 {
		au = H
		G = G + 8
		goto B
	}
	av = H
	a2 = a1
A:
	aw = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(a2)))>>3) + av) & t
	ax = int32(*(*int8)(unsafe.Add(a, uint32(f+aw))))
	if ax < 0 {
		u = aw
		az = ax
		goto C
	}
	bU = *(*int64)(unsafe.Add(a, uint32(f)))
	ay = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bU&-9187201950435737472))) >> 3)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f+ay))))
	u = ay
	az = bm
C:
	aA = int32(uint32(at) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(f+u))) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(f+(u+-8)&t+8))) = uint8(aA)
	bn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bn - az&aB
	I = f - u<<7
	*(*int64)(unsafe.Add(a, uint32(I+-128))) = bR
	base.MemoryCopy(m, I+-120, b+40, int32(120))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bo + aB
	n = I
	goto a
o:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = bl
	goto a
z:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = bp
	goto a
v:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = bt
	goto a
s:
	aQ = c + 100
	if O == 1 {
		goto D
	}
	aR = aQ
	P = c + 112
	aS = 0
E:
	aT = aR + aS*12
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bE
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(aT))) = b1
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bF + 1
	goto u
D:
	Fn1843(m, c+96)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aR = bD
	P = aQ
	aS = bC
	goto E
}
func Fn1882(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) {
	a := m.M
	var S, b, T, U, V, W, r, X, Y, Z, aa, ab, p, s, ac, ad int32
	var g, c, h, i, j, t, k, u, e, v, q, ae, af, ag, ah, ai int32
	var w, aj, x, l, ak, al, am, an, ao, n, y, ap, z, d, aq, o int32
	var ar, f, as, at, au, av, A, B, C, aw, D, ax, E, ay, az, aA int32
	var F, G, aB, aC, H, I int32
	var J, K, L, N, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, O, P, Q, R, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh int64
	S = m.G0
	b = S - 192
	m.G0 = b
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if T != 2 {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if U != 1 {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+36)))
	if V&1 != 0 {
		goto h
	}
e:
	W = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if W != 0 {
		goto i
	}
	r = 0
j:
	Fn777(m, b+80, l1+12, r)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X == 0 {
		goto k
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = N
	aD = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = L
	aE = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = K
	aF = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = J
	aG = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aG
	Y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Y
a:
	m.G0 = b + 192
	return
b:
	if v == 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[2])))
	if 0 < aC {
		goto l
	}
	Fn224(m, e)
	a = m.M
	goto a
m:
	C = 8
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1891(m, b+C, aw+C, b+4, l4)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch D + 1 {
	case 0:
		goto n
	default:
	case 4:
		E = D
		goto f
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if ax == 1 {
		E = 2
		goto f
	}
	if l2 != 1 {
		goto o
	}
	Fn1892(m, l0, b+8, l3)
	a = m.M
c:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[2])))
	if 0 < aA {
		goto p
	}
	Fn224(m, f)
	a = m.M
	goto b
q:
	Fn193(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
s:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if e == 0 {
		goto r
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if v == 0 {
		f = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 4
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q + 42288
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q + 42292
	ae = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 191
	if ae != 2 {
		goto u
	}
	af = m.G1
	w = af + 604388
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	x = m.Env.PyObject_CallOneArg(m, aj, e)
	a = m.M
	if x != 0 {
		f = x
		goto g
	}
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto w
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(l)+4))
	am = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[0])))
	if am == 2 {
		goto x
	}
	Fn187(m, b+191)
	a = m.M
x:
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[1])))
	if al == ao {
		goto q
	}
	n = b + 152
	y = 0
	ap = m.G0
	z = 48
	d = ap - z
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(y)
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aq)
	Fn3039(m, d+36, d+47)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = a0
	m.G0 = d + z
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	o = b + 152
	a1 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a8
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ar
z:
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[2])))
	if 0 < av {
		goto A
	}
	Fn224(m, e)
	a = m.M
	goto a
h:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[62])))
	if aa == 2 {
		goto B
	}
	Fn215(m, b+191)
	a = m.M
B:
	ab = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[63])))
	s = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < s {
		g = p
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = s + 1
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[63])))
	g = ad
C:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto t
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h < 1073741824 {
		goto D
	}
	i = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	t = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	aR = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	if l2 != 1 {
		goto E
	}
	k = m.Env.Malloc(m, int32(48))
	a = m.M
	if k == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	u = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
i:
	r = l4 + 28
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
	j = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	if h == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
F:
	O = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = R
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = Q
	ba = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = P
	bb = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = O
	bc = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bc
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = at
	goto z
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if as != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto b
u:
	ag = m.G1
	Fn453(m, b+80, ag+604384, b+48)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ah != 0 {
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	w = ai
	goto v
w:
	Fn189(m, b+152)
	a = m.M
	goto y
A:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
n:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	Fn1261(m, b+8)
	a = m.M
	goto c
o:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	goto c
p:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
l:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn1929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aq, b, F, n, o, G, ar, H, v, as, at, au, w, I, av, h int32
	var x, i, aw, s, y, d, J, K, p, L, z, q, ax, ay, az, aA int32
	var aB, N, t, O, aC, P, c, aD, aE, j, Q, R, aF, A, S, aG int32
	var T, U, V, W, X, B, Y, Z, aa, ab, ac, ad, aH, r, aI, aJ int32
	var aK, l, C, aL, k, aM, u, D, e, ae, af, ag, ah, aN, aO, aP int32
	var ai, aj, E, aQ, f, ak, al, aR, aS, aT, am, g, aU, aV int32
	var aW, aX, an float64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, ao, ap int64
	aq = m.G0
	b = aq - 176
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = o + 1
	if o == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
c:
	if n != F {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741824 <= G {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = G + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
a:
	m.G0 = b + 176
	return
n:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn194(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aS = m.G1
	aT = m.G0
	am = 32
	g = aT - am
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	aU = m.G2
	ap = base.I64_extend_i32_u(aU+am) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ap | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ap | base.I64_extend_i32_u(g+12)
	aV = m.G1
	Fn217(m, aV+1375, g+16, aS+492912)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	E = m.G1
	aQ = m.G0
	f = aQ - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 475994
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E + 492800
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 96
	ak = m.G2
	ao = 32
	al = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(ak+28)<<(uint(ao)%64) | base.I64_extend_i32_u(f+al)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(ak+al)<<(uint(ao)%64) | base.I64_extend_i32_u(f)
	aR = m.G1
	Fn217(m, aR+3518, f+16, E+492928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if H == 2 {
		goto r
	}
	v = H
s:
	if v&1 == 0 {
		goto t
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if as&255 == 0 {
		goto u
	}
t:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((at+-1)&255) {
		goto v
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(au)
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	I = *(*int32)(unsafe.Add(a, uint32(w)+136))
	if I == 0 {
		goto b
	}
	Fn2009(m, b+8, l2, v&1)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if av != -1 {
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if x == 1 {
		goto x
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+24))
	an = aW
y:
	p = m.Env.PyFloat_FromDouble(m, an)
	a = m.M
	if p == 0 {
		goto z
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	z = m.Env.PyDict_GetItemRef(m, I, p, b+92)
	a = m.M
	if z < L {
		goto A
	}
	if z != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	j = 0
e:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	if z < 0 {
		goto C
	}
	if j == 0 {
		goto g
	}
	Fn484(m, b+128, j)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aF == 1 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+132))
	S = *(*int32)(unsafe.Add(a, uint32(w)+120))
	if uint32(S) <= uint32(A) {
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)+116))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	V = aG + A<<2
	if x == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(V)))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		aa = B
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(V)))
	if Z == 0 {
		goto b
	}
	aa = Z
D:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	goto a
b:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ad {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad + 1
E:
	Fn404(m, b+128, l2, F)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aH != 1 {
		goto F
	}
	r = b + 136
	aI = Fn2051(m, r)
	a = m.M
	if aI != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ba = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bh
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aJ
	goto a
z:
	aE = m.G1
	Fn167(m, aE+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn194(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn1261(m, b+8)
	a = m.M
	goto b
x:
	aX = *(*float64)(unsafe.Add(a, uint32(h)+8))
	an = aX
	goto y
u:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if i != 0 {
		goto J
	}
	y = 1
i:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto H
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < J {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = J + 1
K:
	K = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
r:
	v = ar
	goto s
J:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = m.Env.Malloc(m, i)
	a = m.M
	if s == 0 {
		goto I
	}
	if i == 0 {
		y = s
		goto i
	}
	base.MemoryCopy(m, s, aw, i)
	y = s
	goto i
j:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	j = q
	goto e
L:
	Fn189(m, b+96)
	a = m.M
	goto j
M:
	t = b + 136
	O = 0
	aC = m.G0
	P = 48
	c = aC - P
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(O)
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aD)
	Fn3039(m, c+36, c+47)
	a = m.M
	aY = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = a1
	m.G0 = c + P
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	goto j
B:
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	j = N
	goto e
A:
	q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if q == 0 {
		goto L
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(q)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[0])))
	if az == 2 {
		goto N
	}
	Fn187(m, b+175)
	a = m.M
N:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[1])))
	if ay != aB {
		goto M
	}
	Fn193(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if x == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
C:
	Fn612(m, b+48)
	a = m.M
	goto g
G:
	l = *(*int32)(unsafe.Add(a, uint32(b)+160))
	C = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 0 {
		goto O
	}
	D = 1
k:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae + 1
P:
	af = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = af
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483613
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if aL == ag {
		goto a
	}
	if C == 0 {
		goto Q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if ah == 0 {
		goto R
	}
	m.T0[ah].(func(*base.Module, int32))(m, C)
	a = m.M
R:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aN == 0 {
		goto a
	}
	m.Env.Free(m, C)
	a = m.M
	goto a
F:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
O:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = m.Env.Malloc(m, k)
	a = m.M
	if u == 0 {
		goto o
	}
	if k == 0 {
		D = u
		goto k
	}
	base.MemoryCopy(m, u, aM, k)
	D = u
	goto k
Q:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[2])))
	if !(0 < aP) {
		Fn224(m, l)
		a = m.M
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
}
func Fn1978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, b, c, ag, ah, ai, j, aj, ak, al, am, r, an, ao, ap, aq int32
	var ar, u, o, k, s, as, f, v, w, at, x, au, av, y, aw, ax int32
	var ay, z, az, A, p, aA, aB, B, g, C, h, aC, aD, aE, D, aF int32
	var E, q, aG, aH, aI, F, G, H, aJ, aK, d, I, J, l, K, L int32
	var N, O, aL, i, t, P, aM, aN, aO, Q, R, e, S, T, n int32
	var aP, aQ, aR, aS, U, aT, V, W, X, Y, Z, aU, aa, ab, ac, ad int64
	var ae int64
	af = m.G0
	b = af - 112
	m.G0 = b
	if l3 != 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	Fn1955(m, l0, l1)
	a = m.M
a:
	m.G0 = b + 112
	return
c:
	x = c + 4
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	av = Fn2403(m, au)
	a = m.M
	if av == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= y {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 12884901887
	goto a
l:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	s = m.G1
	as = m.G0
	f = as - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 475994
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s + 492800
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	v = m.G2
	U = 32
	w = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(v+28)<<(uint(U)%64) | base.I64_extend_i32_u(f+w)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(v+w)<<(uint(U)%64) | base.I64_extend_i32_u(f)
	at = m.G1
	Fn217(m, at+3518, f+16, s+515212)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(u)))
	k = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = k + 1
	if k == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
n:
	ap = m.G1
	Fn449(m, b+56, ap+604900, b)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aq != 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	u = ar
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
i:
	Fn1956(m, l0, l1)
	a = m.M
	goto a
h:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if ah&32 != 0 {
		goto o
	}
	ai = m.G14
	j = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741824 <= j {
		goto e
	}
	aj = m.G14
	*(*int32)(unsafe.Add(a, uint32(aj))) = j + 1
	if j == 1073741823 {
		goto e
	}
	ak = m.G14
	*(*int32)(unsafe.Add(a, uint32(ak))) = j
	if j != 0 {
		goto e
	}
	al = m.G14
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
e:
	if l2 != 0 {
		goto c
	}
	am = Fn448(m, c)
	a = m.M
	if am != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 15
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r + 202508
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 60672
	an = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 111
	if an != 2 {
		goto n
	}
	ao = m.G1
	u = ao + 604904
	goto f
j:
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+87)))
	if ax&4 != 0 {
		goto p
	}
	ay = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < z {
		goto q
	}
	az = m.G16
	*(*int32)(unsafe.Add(a, uint32(az))) = z + 1
q:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
r:
	p = m.Env.Malloc(m, int32(8))
	a = m.M
	if p == 0 {
		goto s
	}
	aA = m.G16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 526564
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if t == 0 {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P == 0 {
		goto u
	}
	m.T0[P].(func(*base.Module, int32))(m, t)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aM == 0 {
		goto b
	}
	m.Env.Free(m, t)
	a = m.M
b:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
w:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	T = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	aU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aU
	n = m.G1
	aa = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
v:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	B = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if B != 2 {
		goto z
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
A:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if aD&32 != 0 {
		goto B
	}
	aE = m.G14
	D = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < D {
		goto C
	}
	aF = m.G14
	*(*int32)(unsafe.Add(a, uint32(aF))) = D + 1
C:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
D:
	q = m.Env.Malloc(m, int32(8))
	a = m.M
	if q == 0 {
		goto y
	}
	aG = m.G14
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aH)
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 526564
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
z:
	Fn589(m, b+8, B, 2)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aL == 0 {
		goto b
	}
	goto d
B:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aK = Fn2403(m, aJ)
	a = m.M
	if aK != 0 {
		goto F
	}
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	J = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	aT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aT
	l = m.G1
	V = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 12884901887
	goto a
t:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[2])))
	if !(0 < aO) {
		Fn224(m, i)
		a = m.M
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn2003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aN, b, A, aO, aP, aQ, Q, aR, o, k, r, aS, aT, aU, aV, aW int32
	var s, R, aX, S, f, aY, aZ, T, U, a0, n, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, V, t, W, bb, p, X, Y, bc, bd, Z, be int32
	var bf, B, bg, aa, bh, bi, bj, ab, C, ac, u, bk, ad, bl, q, bm int32
	var ae, c, v, bn, bo, bp, bq, br, bs, af, w, ag, bt, ah, ai, bu int32
	var d, D, bv, aj, ak, bw, E, bx, al, am, by, F, bz, an, ao, bA int32
	var G, bB, ap, aq, bC, H, bD, ar, as, bE, I, bF, at, au, bG, J int32
	var bH, av, aw, bI, K, bJ, ax, ay, bK, L, bL, az, aA, bM, N, bN int32
	var bO, g, bP, bQ, aB, h, bR, bS, e, O, bT, x, y, bU, l, aC int32
	var bV, aD, P, aE, bW, bX, bY, bZ, b0, b1, b2, b3, b4, aF, b5, i int32
	var b6, aG, b7, j, b8, b9, ca, aH, aI, cb, z, aJ, cc, cd, ce, aK int32
	var aL int32
	var cf, cg, ch, ci, cj, aM, ck, cl, cm, cn int64
	aN = m.G0
	b = aN - 112
	m.G0 = b
	if l1 != 0 {
		goto j
	}
	A = m.G1
	cf = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cf
	aO = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 111
	if aO != 2 {
		goto k
	}
	Q = A + 502116
l:
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	o = m.Env.PyUnicode_FromStringAndSize(m, l3, l4)
	a = m.M
	if o == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	k = m.Env.PyObject_VectorcallMethod(m, aR, b+8, int32(-2147483646), int32(0))
	a = m.M
	if k != 0 {
		goto f
	}
	r = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if r == 0 {
		goto n
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[0])))
	if aU == 2 {
		goto o
	}
	Fn187(m, b+111)
	a = m.M
o:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[1])))
	if aT == aW {
		goto p
	}
	s = b + 56
	R = 0
	aX = m.G0
	S = 48
	f = aX - S
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(R)
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(aY)
	Fn3039(m, f+36, f+47)
	a = m.M
	cg = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = cj
	m.G0 = f + S
f:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	if k != 0 {
		goto q
	}
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cb)
	z = b + 56
	ck = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
c:
	m.G0 = b + 112
	return
r:
	b9 = m.G1
	ca = m.G1
	Fn217(m, ca+76658, 115, b9+495748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn193(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aG = m.G1
	b7 = m.G0
	j = b7 - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 87
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aG + 56662
	b8 = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(b8)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aG + 504448
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2772(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aF = m.G1
	b5 = m.G0
	i = b5 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 87
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aF + 56662
	b6 = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aF + 504448
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2772(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn189(m, b+56)
	a = m.M
	goto f
m:
	b4 = m.G1
	Fn167(m, b4+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+82)))
	if a0 == 2 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(U)+96))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a1 != 1 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(l4) < uint32(a2) {
		goto h
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+28)))
	if a3&1 == 0 {
		goto d
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+32)))
	if a4&2 == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a5 != 1 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(l4) <= uint32(a6) {
		goto d
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
e:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b3)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(b2)
	goto c
k:
	aP = m.G1
	aQ = Fn272(m, aP+502112, b+8)
	a = m.M
	Q = aQ
	goto l
d:
	a7 = m.G1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[75]))))
	if a8 != 1 {
		goto u
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[77])))
	p = ba
v:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+760))
	if p != X {
		goto w
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+760)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l2
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	be = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ab = Z
	C = l2
	ac = bd + (be+-1)&-8 + 8
	u = p
x:
	bk = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	m.T0[bk].(func(*base.Module, int32, int32, int32, int32))(m, b+36, ac, C, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	if u != 2 {
		goto y
	}
	ad = m.G1
	bl = m.G0
	q = bl - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ad + 208736
	bm = m.G1
	ae = bm + 521820
	Fn784(m, 1, q+8, ae, q+12, ae, 0, b, ad+495860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	V = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[76]))) = t + 1
	if t == 0 {
		goto t
	}
	W = m.G1
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[75]))) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[77]))) = t
	p = t
	goto v
y:
	*(*int32)(unsafe.Add(a, uint32(C)+760)) = u
	goto e
z:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(B)+44))
	m.T0[bn].(func(*base.Module, int32, int32, int32, int32))(m, b+36, aa, v, b+8)
	a = m.M
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	if bo&1 != 0 {
		goto A
	}
	bp = m.G1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[75]))))
	if bq != 1 {
		goto B
	}
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[77])))
	ah = bs
C:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+772))
	if ai == 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+768))
	d = base.I32_rem_u_s(ah, ai)
	D = bu + d<<6
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aj)
	if bv != aj {
		e = D
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+772))
	if uint32(ak) <= uint32(d) {
		g = ak
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+768))
	E = bw + d<<6
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(al)
	if bx != al {
		e = E
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+772))
	if uint32(am) <= uint32(d) {
		g = am
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+768))
	F = by + d<<6
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(an)
	if bz != an {
		e = F
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+772))
	if uint32(ao) <= uint32(d) {
		g = ao
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+768))
	G = bA + d<<6
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ap)
	if bB != ap {
		e = G
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+772))
	if uint32(aq) <= uint32(d) {
		g = aq
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+768))
	H = bC + d<<6
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ar)
	if bD != ar {
		e = H
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+772))
	if uint32(as) <= uint32(d) {
		g = as
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+768))
	I = bE + d<<6
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(at)
	if bF != at {
		e = I
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+772))
	if uint32(au) <= uint32(d) {
		g = au
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+768))
	J = bG + d<<6
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(av)
	if bH != av {
		e = J
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+772))
	if uint32(aw) <= uint32(d) {
		g = aw
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+768))
	K = bI + d<<6
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ax)
	if bJ != ax {
		e = K
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+772))
	if uint32(ay) <= uint32(d) {
		g = ay
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+768))
	L = bK + d<<6
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(az)
	if bL != az {
		e = L
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+772))
	if uint32(aA) <= uint32(d) {
		g = aA
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+768))
	N = bM + d<<6
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bO)
	if bN == 0 {
		e = N
		goto a
	}
A:
	Fn1415(m, v)
	a = m.M
	m.Env.Free(m, v)
	a = m.M
	goto e
w:
	Fn2366(m, b+88, l2, p, X)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aa = bf + (bg+-1)&-8 + 8
	bh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bh != 1 {
		goto z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ab = B
	C = bj
	ac = aa
	u = bi
	goto x
a:
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if O != bT {
		goto i
	}
	x = 4
	y = e + x
	bU = m.G0
	l = bU - 16
	m.G0 = l
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aD = aC << 1
	if uint32(x) < uint32(aD) {
		goto D
	}
	P = x
E:
	aE = 4
	Fn259(m, l+x, aC, bV, P, aE, aE)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bW != 1 {
		goto F
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, bX, bY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bP = m.G1
	bQ = m.G0
	aB = 32
	h = bQ - aB
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	bR = m.G2
	aM = base.I64_extend_i32_u(bR+aB) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aM | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aM | base.I64_extend_i32_u(h+12)
	bS = m.G1
	Fn217(m, bS+1375, h+16, bP+495764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	af = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[76]))) = w + 1
	if w == 0 {
		goto s
	}
	ag = m.G1
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[75]))) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[77]))) = w
	ah = w
	goto C
i:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b0+O<<2))) = v
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O + 1
	goto e
D:
	P = aD
	goto E
F:
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = P
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bZ
	m.G0 = l + 16
	goto i
q:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aJ)
	cc = m.G15
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(k != cc))
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[2])))
	if !(aJ < ce) {
		Fn224(m, k)
		a = m.M
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
}
func Fn2080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var S, b, T, U, V, W, r, X, Y, Z, aa, ab, p, s, ac, ad int32
	var g, c, h, i, j, t, k, u, e, v, q, ae, af, ag, ah, ai int32
	var w, aj, x, l, ak, al, am, an, ao, n, y, ap, z, d, aq, o int32
	var ar, f, as, at, au, av, A, B, C, aw, D, ax, E, ay, az, aA int32
	var F, G, aB, aC, H, I int32
	var J, K, L, N, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, O, P, Q, R, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh int64
	S = m.G0
	b = S - 192
	m.G0 = b
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if T != 2 {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if U != 1 {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+36)))
	if V&1 != 0 {
		goto h
	}
e:
	W = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if W != 0 {
		goto i
	}
	r = 0
j:
	Fn777(m, b+80, l1+12, r)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X == 0 {
		goto k
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = N
	aD = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = L
	aE = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = K
	aF = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = J
	aG = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aG
	Y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Y
a:
	m.G0 = b + 192
	return
b:
	if v == 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[2])))
	if 0 < aC {
		goto l
	}
	Fn224(m, e)
	a = m.M
	goto a
m:
	C = 8
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1891(m, b+C, aw+C, b+4, l4)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch D + 1 {
	case 0:
		goto n
	default:
	case 4:
		E = D
		goto f
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if ax == 1 {
		E = 2
		goto f
	}
	if l2 != 1 {
		goto o
	}
	Fn2247(m, l0, b+8, l3)
	a = m.M
c:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[2])))
	if 0 < aA {
		goto p
	}
	Fn224(m, f)
	a = m.M
	goto b
q:
	Fn193(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
s:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if e == 0 {
		goto r
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if v == 0 {
		f = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 4
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q + 42288
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q + 42292
	ae = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 191
	if ae != 2 {
		goto u
	}
	af = m.G1
	w = af + 604388
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	x = m.Env.PyObject_CallOneArg(m, aj, e)
	a = m.M
	if x != 0 {
		f = x
		goto g
	}
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto w
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(l)+4))
	am = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[0])))
	if am == 2 {
		goto x
	}
	Fn187(m, b+191)
	a = m.M
x:
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[1])))
	if al == ao {
		goto q
	}
	n = b + 152
	y = 0
	ap = m.G0
	z = 48
	d = ap - z
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(y)
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aq)
	Fn3039(m, d+36, d+47)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = a0
	m.G0 = d + z
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	o = b + 152
	a1 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a8
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ar
z:
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[2])))
	if 0 < av {
		goto A
	}
	Fn224(m, e)
	a = m.M
	goto a
h:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[62])))
	if aa == 2 {
		goto B
	}
	Fn215(m, b+191)
	a = m.M
B:
	ab = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[63])))
	s = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < s {
		g = p
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = s + 1
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[63])))
	g = ad
C:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto t
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h < 1073741824 {
		goto D
	}
	i = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	t = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	aR = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	if l2 != 1 {
		goto E
	}
	k = m.Env.Malloc(m, int32(48))
	a = m.M
	if k == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	u = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(l3)
	goto a
i:
	r = l4 + 28
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
	j = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	if h == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
F:
	O = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = R
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = Q
	ba = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = P
	bb = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = O
	bc = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bc
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = at
	goto z
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if as != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto b
u:
	ag = m.G1
	Fn453(m, b+80, ag+604384, b+48)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ah != 0 {
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	w = ai
	goto v
w:
	Fn189(m, b+152)
	a = m.M
	goto y
A:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
n:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	Fn1261(m, b+8)
	a = m.M
	goto c
o:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	goto c
p:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
l:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2100(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, F, an, ao, ap, G, aq, ar, as, z, i, at, au, av, H int32
	var aw, ax, ay, az, aA, I, aB, J, K, aC, L, aD, A, N, aE, B int32
	var O, h, P, j, aF, aG, aH, aI, aJ, k, Q, aK, R, c, aL, S int32
	var T, l, aM, C, aN, aO, aP, U, aQ, aR, aS, n, aT, aU, aV, aW int32
	var aX, o, V, aY, W, d, aZ, p, a0, X, Y, a1, a2, a3, Z, a4 int32
	var g, a5, a6 int32
	var aa, ab, ac, ad, a7, a8, a9, ba, bb, e, q, r, s, t, u, v int64
	var w, f, x, y, ae, D, E, af, ag, ah, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, ai, aj, ak, al, bB, bC, bD, bE int64
	am = m.G0
	b = am - 160
	m.G0 = b
	F = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[80])))
	if an != 2 {
		goto e
	}
	G = F + 604716
f:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1994(m, b, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if ar != 1 {
		goto g
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ad
	a7 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ac
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ab
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aa
	ba = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ba
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = as
a:
	m.G0 = b + 160
	return
h:
	Fn193(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a6 = m.G1
	Fn167(m, a6+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Z = m.G1
	a4 = m.G0
	g = a4 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 67
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z + 204582
	a5 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Z + 525620
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2772(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a2 = m.G1
	a3 = m.G1
	Fn296(m, a3+76355, 43, a2+525604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = al
	bB = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ak
	bC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aj
	bD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ai
	bE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bE
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a1
	goto a
e:
	Fn2105(m, b, b+159)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if ao != 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = ap
	goto f
g:
	z = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bb
	at = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 159
	if at != 2 {
		goto n
	}
	H = z + 501964
o:
	e = *(*int64)(unsafe.Add(a, uint32(l2)))
	q = 8
	r = 4278190080
	s = 24
	t = 16711680
	u = 40
	v = 65280
	w = 56
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	ay = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[83])))
	if ay == 2 {
		goto p
	}
	Fn458(m)
	a = m.M
p:
	x = e<<(uint(w)%64) | e&v<<(uint(u)%64) | (e&t<<(uint(s)%64) | e&r<<(uint(q)%64)) | (int64(uint64(e)>>(uint(q)%64))&r | int64(uint64(e)>>(uint(s)%64))&t | (int64(uint64(e)>>(uint(u)%64))&v | int64(uint64(e)>>(uint(w)%64))))
	y = f<<(uint(w)%64) | f&v<<(uint(u)%64) | (f&t<<(uint(s)%64) | f&r<<(uint(q)%64)) | (int64(uint64(f)>>(uint(q)%64))&r | int64(uint64(f)>>(uint(s)%64))&t | (int64(uint64(f)>>(uint(u)%64))&v | int64(uint64(f)>>(uint(w)%64))))
	az = m.G1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[84]))))
	if aA != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	I = m.Env.PyLong_FromNativeBytes(m, b, int32(16), int32(7))
	a = m.M
	if I != 0 {
		h = I
		goto b
	}
	aB = m.G1
	Fn167(m, aB+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	au = m.G1
	av = Fn272(m, au+501960, b)
	a = m.M
	H = av
	goto o
b:
	P = m.Env.PyObject_GenericSetAttr(m, i, ax, h)
	a = m.M
	if P != -1 {
		goto c
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto r
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[0])))
	if aH == 2 {
		goto s
	}
	Fn187(m, b+159)
	a = m.M
s:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[1])))
	if aG == aJ {
		goto i
	}
	k = b + 80
	Q = 0
	aK = m.G0
	R = 48
	c = aK - R
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(Q)
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aL)
	Fn3039(m, c+36, c+47)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = bf
	m.G0 = c + R
c:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if P != -1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	l = b + 80
	bg = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bn
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aM
u:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
q:
	if x != 0 {
		goto v
	}
	ae = base.I64_clz(y) + 64
w:
	J = base.I32_div_u_s((-99-base.I32_wrap_i64(ae))&255, int32(30))
	switch J {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	N = m.Env.PyLongWriter_Create(m, A, J, b)
	a = m.M
	if N == A {
		goto k
	}
	if e|f == 0 {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	B = aE
	D = x
	E = y
A:
	*(*int32)(unsafe.Add(a, uint32(B))) = base.I32_wrap_i64(E) & 1073741823
	af = 30
	ag = int64(uint64(E)>>(uint(af)%64)) | D<<34
	ah = int64(uint64(D) >> (uint(af) % 64))
	if ag|ah != 0 {
		B = B + 4
		D = ah
		E = ag
		goto A
	}
z:
	O = m.Env.PyLongWriter_Finish(m, N)
	a = m.M
	if O == 0 {
		goto j
	}
	h = O
	goto b
y:
	if e|f == 0 {
		goto l
	}
	L = m.Env.PyLong_FromUInt32(m, base.I32_wrap_i64(y)&1073741823)
	a = m.M
	if L != 0 {
		h = L
		goto b
	}
	aD = m.G1
	Fn167(m, aD+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	K = m.Env.Py_GetConstant(m, int32(5))
	a = m.M
	if K != 0 {
		h = K
		goto b
	}
	aC = m.G1
	Fn167(m, aC+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ae = base.I64_clz(x)
	goto w
r:
	Fn189(m, b+80)
	a = m.M
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto a
t:
	C = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bo
	aN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 159
	if aN != 2 {
		goto C
	}
	U = C + 501980
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	aS = m.Env.PyObject_GenericSetAttr(m, i, aQ, aR)
	a = m.M
	if aS != -1 {
		goto B
	}
	n = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if n == 0 {
		goto E
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[0])))
	if aV == 2 {
		goto F
	}
	Fn187(m, b+159)
	a = m.M
F:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[1])))
	if aU == aX {
		goto h
	}
	o = b + 120
	V = 0
	aY = m.G0
	W = 48
	d = aY - W
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(V)
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aZ)
	Fn3039(m, d+36, d+47)
	a = m.M
	bp = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = bs
	m.G0 = d + W
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	p = b + 120
	bt = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bA
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a0
	goto u
C:
	aO = m.G1
	aP = Fn272(m, aO+501976, b)
	a = m.M
	U = aP
	goto D
E:
	Fn189(m, b+120)
	a = m.M
	goto G
}
func Fn2149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, b, t, D, u, al, am, an, ao, E, f, h, ap, aq, ar, F int32
	var as, at, au, av, i, G, aw, ax, ay, j, az, H, v, k, aA, aB int32
	var aC, aD, aE, l, I, aF, J, c, aG, n, K, o, aH, aI, L, w int32
	var N, p, x, O, y, z, P, aJ, aK, aL, aM, A, q, Q, aN, aO int32
	var aP, aQ, aR, aS, aT, R, S, r, aU, d, aV, g, s, T, U, aW int32
	var aX, V, W, B, X, Y, C, aY, e, Z, aa, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, ab, ac, ad, ae int64
	var bc, bd, be, bf, bg, bh, bi, bj, af, ag, ah, ai, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, aj int64
	ak = m.G0
	b = ak - 384
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
	if D < 0 {
		goto f
	}
	u = m.G1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	Fn2042(m, b+8, u+41811, 17, t, l3, al, am)
	a = m.M
	an = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[87]))))
	if an != 3 {
		goto m
	}
	F = u + 513304
n:
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	at = m.G8
	Fn222(m, b+336, at, as)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if au == 0 {
		goto o
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a3
	Fn2044(m, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bb
	av = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = av
b:
	m.G0 = b + 384
	return
p:
	C = m.G1
	aY = m.G0
	e = aY - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 24
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 206518
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C + 495540
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 383
	Z = m.G2
	aj = 32
	aa = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(Z+28)<<(uint(aj)%64) | base.I64_extend_i32_u(e+aa)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(Z+aa)<<(uint(aj)%64) | base.I64_extend_i32_u(e)
	aZ = m.G1
	Fn217(m, aZ+3518, e+16, C+494384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+212))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+208))
	g = aV
q:
	if g == -1 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+208))
	if s == g {
		goto r
	}
	T = s
s:
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = T
	if s != g {
		g = s
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
t:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+201)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aW)
	by = *(*int64)(unsafe.Add(a, uint32(d)+152))
	*(*int64)(unsafe.Add(a, uint32(l3))) = by
	aX = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = aX + -1
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+212))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
h:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = v
	goto h
i:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bx
	Fn2194(m, l0, b+264, l2)
	a = m.M
	goto a
c:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if v != 0 {
		goto u
	}
	r = b + 304
	bq = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bt
	goto i
d:
	q = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if q == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	*(*uint8)(unsafe.Add(a, uint32(b)+232)) = uint8(aN)
	Fn2187(m, b+336, l2)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if aO != 1 {
		goto v
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = ai
	bk = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = ah
	bl = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = ag
	bm = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = af
	bn = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bn
	aP = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aP
	Fn2217(m, b+216)
	a = m.M
	goto a
w:
	Fn193(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	A = aM
	goto d
y:
	aK = m.G1
	aL = m.G1
	Fn217(m, aL+206209, 145, aK+494528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn189(m, b+304)
	a = m.M
	goto c
f:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aJ = m.G1
	Fn225(m, b+344, aJ+41811, 17)
	a = m.M
	goto f
m:
	ao = m.G0
	E = 16
	f = ao - E
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h + 513884
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h + 68004
	ap = m.G2
	Fn196(m, b+336, h+513264, ap+299, h+41811, 17, f+4)
	a = m.M
	m.G0 = f + E
	aq = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if aq != 0 {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+340))
	F = ar
	goto n
o:
	i = *(*int32)(unsafe.Add(a, uint32(b)+340))
	G = 8
	base.MemoryCopy(m, i+G, b+G, int32(200))
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if aw != 0 {
		goto B
	}
	Fn2187(m, b+336, l2)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if ax == 0 {
		goto C
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = ae
	bc = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = ad
	bd = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = ac
	be = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = ab
	bf = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bf
	ay = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ay
	goto a
B:
	n = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if n == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if K < 1073741824 {
		w = n
		N = K
		goto l
	}
	p = n
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
E:
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y != 0 {
		goto F
	}
	A = 0
	goto d
C:
	j = *(*int32)(unsafe.Add(a, uint32(b)+340))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = H
	v = m.Env.PyObject_Vectorcall(m, az, b+340, int32(-2147483646), H)
	a = m.M
	if v != 0 {
		goto c
	}
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		goto z
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[0])))
	if aC == 2 {
		goto G
	}
	Fn187(m, b+383)
	a = m.M
G:
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[1])))
	if aB == aE {
		goto w
	}
	l = b + 304
	I = 0
	aF = m.G0
	J = 48
	c = aF - J
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(I)
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aG)
	Fn3039(m, c+36, c+47)
	a = m.M
	bg = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = bj
	m.G0 = c + J
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
	p = w
	goto e
D:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if o == 0 {
		p = 0
		goto e
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[2])))
	if aI <= 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		p = o
		goto e
	}
	w = o
	N = L
	goto l
F:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if P < 1073741824 {
		goto x
	}
	A = z
	goto d
v:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = bp
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 212
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn2218(m, b+336, aS, b+236)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if aT == 0 {
		goto h
	}
	goto i
r:
	T = g + 1
	goto s
}
func Fn2211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a6, b, ah, ai, a7, r, s, a8, G, a9, H, aj, ak, I, t, J int32
	var ba, al, am, an, ao, K, u, v, f, g, L, d, N, ap, O, o int32
	var h, c, i, w, P, e, j, aq, ar, as, x, y, at, bb, bc, p int32
	var bd, be, bf, au, av, bg, z, bh, k, Q, aw, bi, ax, R, ay, bj int32
	var bk, bl, bm, bn, S, az, aA, q, aB, bo, bp, bq, A, br, l, T int32
	var aC, U, aD, bs, aE, V, W, bt, bu, bv, bw, bx, by, X, Y, aF int32
	var Z, aa, aG, aH, aI, ab, bz, n, ac, aJ, bA, aK, ad, bB, bC, bD int32
	var bE, bF, aL, B, aM, C, aN, aO, aP, ae, aQ, bG, aR, aS, aT, aU int32
	var af, aV, bH, D, bI, aW, aX, aY, bJ, E, bK, aZ, a0, ag, a1, bL int32
	var F, bM, a2, a3, a4, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var b5, a5, b6, b7, b8, b9, ca, cb, cc, cd int64
	_ = ba
	a6 = m.G0
	b = a6 - 288
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	if ah != 0 {
		goto o
	}
	r = 10
p:
	if 1073741823 < uint32(r) {
		goto f
	}
	s = r << 2
	if 2147483645 <= uint32(s) {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	H = 0
	if s == H {
		ak = H
		I = 4
		goto q
	}
	aj = m.Env.Malloc(m, s)
	a = m.M
	if aj == 0 {
		goto r
	}
	ak = r
	I = aj
q:
	t = b + 112
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 34359738368
	ba = base.B2i32(l2 == l3)
	if l2 == l3 {
		goto s
	}
	al = J
t:
	if l2 == l3 {
		goto u
	}
	am = 16
v:
	an = b + 64 | 4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G)+37)))
	K = 0
	u = b + 272
	f = l2
	L = K
	N = H
	O = I
	h = al
	i = l2 + am
	P = 8
	j = K
	v = f
	g = L
	d = N
	ap = O
	o = h
	c = i
	w = P
	e = j
c:
	if c != l3 {
		goto w
	}
	aq = 2
	if o != aq {
		as = ao
		x = aq
		y = c
		goto g
	}
x:
	E = l0 + 4
	if g == 0 {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bK
	cc = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(E))) = cc
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if d == aZ {
		goto z
	}
	ag = a0
	a1 = d
A:
	bL = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ag)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[2])))
	if 0 < bM {
		goto B
	}
	Fn224(m, F)
	a = m.M
d:
	a4 = a1 + -1
	if a4 != 0 {
		ag = ag + 4
		a1 = a4
		goto A
	}
z:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bN == 0 {
		goto b
	}
	m.Env.Free(m, a0)
	a = m.M
b:
	m.G0 = b + 288
	return
h:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if d == 0 {
		goto C
	}
	af = aU
	aV = d
D:
	bH = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(af)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[2])))
	if 0 < bI {
		goto E
	}
	Fn224(m, D)
	a = m.M
e:
	aY = aV + -1
	if aY != 0 {
		af = af + 4
		aV = aY
		goto D
	}
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bJ == 0 {
		goto b
	}
	m.Env.Free(m, aU)
	a = m.M
	goto b
F:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn194(m, 4, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aT = m.G1
	Fn217(m, aT+202154, 35, aT+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	r = ai
	goto p
s:
	al = 2
	goto t
u:
	am = 0
	goto v
a:
	Fn1268(m, b+52)
	a = m.M
	goto h
G:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cb
	goto a
g:
	*(*uint8)(unsafe.Add(a, uint32(G)+37)) = uint8(as)
	if o&1 == 0 {
		goto H
	}
	at = b + 216
	Fn2024(m, at|4, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = -2147483620
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn2212(m, b+104, at, bb, e)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bV
	goto a
w:
	if o == 2 {
		goto x
	}
	ar = 0
	as = ar
	x = ar
	y = c + 16
	goto g
H:
	Fn1873(m, b+64, a8, v, G)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	switch bc + 1 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	case 3:
		goto K
	}
	goto G
K:
	Fn1261(m, b+64)
	a = m.M
	f = c
	h = x
	i = y
	j = e + 1
	v = f
	o = h
	c = i
	e = j
	goto c
J:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn2373(m, b+216, b+8)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bp == -1 {
		goto L
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b5
	Fn1268(m, an)
	a = m.M
	goto a
I:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn2373(m, b+216, b+8)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bd == -1 {
		goto M
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b0
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[2])))
	if 0 < bf {
		goto N
	}
	Fn224(m, p)
	a = m.M
	goto a
M:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d != bg {
		S = ap
		goto i
	}
	z = b + 40
	bh = m.G0
	k = bh - 16
	m.G0 = k
	Q = 4
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	bi = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ax = aw << 1
	if uint32(Q) < uint32(ax) {
		goto O
	}
	R = Q
P:
	ay = 4
	Fn3040(m, k+Q, aw, bi, R, ay, ay)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bj != 1 {
		goto Q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, bk, bl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(S+d<<2))) = p
	az = 1
	aA = d + az
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	f = c
	N = aA
	O = S
	h = x
	i = y
	j = e + az
	v = f
	d = N
	ap = O
	o = h
	c = i
	e = j
	goto c
R:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = bn
	goto i
O:
	R = ax
	goto P
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = R
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bm
	m.G0 = k + 16
	goto R
L:
	if base.B2i32(ao&255 != K)&base.B2i32(c == l3) != 0 {
		goto S
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(q) <= uint32(bq-g) {
		goto T
	}
	A = b + 52
	br = m.G0
	l = br - 16
	m.G0 = l
	T = q + g
	if uint32(q) <= uint32(T) {
		goto U
	}
	aC = 0
	Fn257(m, aC, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f = c
	L = aR
	h = x
	i = y
	P = aS
	j = e + 1
	v = f
	g = L
	o = h
	c = i
	w = P
	e = j
	goto c
S:
	Fn1268(m, an)
	a = m.M
	aR = g
	aS = w
	goto j
k:
	if bo == 0 {
		goto V
	}
	m.Env.Free(m, aB)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	if a9&1 == 0 {
		aR = ae
		aS = aQ
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bG
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto h
l:
	aF = 72
	a5 = base.I64_extend_i32_u(e)
	Z = aB
	aa = Y + X*aF
	aG = X
	aH = q * aF
W:
	base.MemoryCopy(m, b+216, Z, int32(72))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aI == -1 {
		goto X
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ab != aI {
		goto m
	}
	bz = m.G0
	n = bz - 16
	m.G0 = n
	ac = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aK = aJ << 1
	if uint32(ac) < uint32(aK) {
		goto Y
	}
	ad = ac
Z:
	Fn259(m, n+ac, aJ, bA, ad, 8, 16)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bB != 1 {
		goto aa
	}
	bC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, bC, bD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if q == 0 {
		ae = g
		aQ = w
		goto k
	}
	X = g
	Y = w
	goto l
ab:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	by = *(*int32)(unsafe.Add(a, uint32(b)+60))
	X = by
	Y = bx
	goto l
U:
	U = 4
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	bs = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aE = aD << 1
	if uint32(T) < uint32(aE) {
		goto ac
	}
	V = T
ad:
	if uint32(V) < uint32(U) {
		goto ae
	}
	W = V
af:
	Fn259(m, l+U, aD, bs, W, 8, 72)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bt != 1 {
		goto ag
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, bu, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	V = aE
	goto ad
ae:
	W = U
	goto af
ag:
	bw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = W
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bw
	m.G0 = l + 16
	goto ab
ah:
	ae = aO
	aQ = Y
	goto k
n:
	C = 72
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aM
	aN = b + 144
	base.MemoryCopy(m, aN, b+216, C)
	base.MemoryCopy(m, aa, aN, C)
	aO = aG + 1
	aP = aH + -72
	if aP != 0 {
		Z = Z + C
		aa = aa + C
		aG = aO
		aH = aP
		goto W
	}
	goto ah
X:
	B = m.Env.Malloc(m, int32(48))
	a = m.M
	if B == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(B))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 3
	aM = 1
	goto n
m:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+276))
	aL = bF + ab<<4
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(aL))) = 2
	aM = ab + 1
	goto n
Y:
	ad = aK
	goto Z
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bE
	m.G0 = n + 16
	goto m
E:
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
y:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bO
	cd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(E))) = cd
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn1268(m, b+52)
	a = m.M
	goto b
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	if a3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
}
func Fn2224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bJ, w, bK, b, Z, aa, bL, bM, ab, ac, ad, bN, bO, F, ae, af int32
	var ag, ah, ai, r, aj, G, ak, al, am, an, s, H, t, ao, ap, l int32
	var bP, aq, x, ar, bQ, bR, as, at, au, av, y, aw, bS, bT, I, ax int32
	var J, bU, bV, bW, bX, ay, az, c, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, e, f, bY, bZ, b0, z, o, aL, b1, b2, K, aM, aN int32
	var b3, b4, b5, aO, b6, aP, aQ, b7, b8, b9, aR, aS, ca, aT, aU, A int32
	var n, cb, aV, B, aW, cc, cd, aX, aY, aZ, a0, C, a1, ce, cf, L int32
	var a2, N, cg, ch, ci, cj, a3, a4, d, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, g, h, ck, cl, cm, D, E, bg, cn, co, O, bh int32
	var bi, bj, bk, bl, cp, cq, P, bm, u int32
	var i, Q, cr, bn, bo, bp, R, S, j, T, cs, bq, br, bs, U, p int64
	var bt, bu, q, bv, bw, ct, bx, V, cu, cv, by, bz, W, bA, cw, cx int64
	var cy, cz, cA, cB, cC, cD, cE, k, bB, bC, cF, bD, X, cG, cH, bE int64
	var bF, Y, bG, cI, cJ, cK, cL, cM, cN int64
	var v, bH, bI, cO float64
	bJ = l3
	w = l4
	bK = m.G0
	b = bK - 144
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Z < 0 {
		goto q
	}
	aa = 3
r:
	switch aa + -2 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	case 3:
		goto u
	}
h:
	P = m.Env.Malloc(m, int32(72))
	a = m.M
	if P == 0 {
		goto v
	}
	Fn2183(m, b, l1)
	a = m.M
	bm = b + 56
	Fn2184(m, bm, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -1
	u = m.G1
	cJ = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cN
	base.MemoryCopy(m, P, bm, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
c:
	m.G0 = b + 144
	return
v:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+60)))
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	bj = 3600
	bk = base.I32_div_u_s(D, bj)
	bl = 60
	cp = base.I32_div_u_s((D-bk*bj)&65535, bl)
	cq = base.I32_rem_u_s(D, bl)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cI<<32 | base.I64_extend_i32_u(bk|cp<<8&65280|cq<<16)
	goto c
f:
	bg = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(bg+599152+E<<2)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(bg+490676+E))))
	O = m.Env.Malloc(m, int32(72))
	a = m.M
	if O == 0 {
		goto w
	}
	Fn2183(m, b, l1)
	a = m.M
	bh = b + 56
	Fn2184(m, bh, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -2147483575
	base.MemoryCopy(m, O, bh, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
d:
	n = b + 56
	if k < -62167219200 {
		goto y
	}
	if 253402300799 < k {
		goto z
	}
	bB = k + 62167219200
	bC = base.I64_div_u_s(bB, int64(31536000))
	cF = base.I64_div_u_s(bB, int64(86400))
	if k < -62135683200 {
		bE = 0
		goto A
	}
	bD = -1
	X = bC + bD
	cG = base.I64_div_u_s(X, int64(100))
	cH = base.I64_div_u_s(X, int64(400))
	bE = int64(uint64(X)>>2) - cG + cH ^ bD
A:
	cb = base.I32_rem_u_s(base.I32_wrap_i64(cF), int32(365))
	aV = base.I32_wrap_i64(bE + base.I64_extend_i32_u(cb))
	B = base.I32_wrap_i64(bC)
	aW = B & 65535
	cc = base.I32_rem_u_s(aW, int32(100))
	if cc == 0 {
		goto B
	}
	aX = B & 3
C:
	aY = aV + 1
	if 32767 <= uint32(aV&65535) {
		goto D
	}
	a3 = base.B2i32(aX == 0)
	a4 = B
	d = aY
E:
	if a3 != 0 {
		goto F
	}
	a5 = d & 65535
	if uint32(a5) < 32 {
		goto G
	}
	if uint32(a5) < 60 {
		goto H
	}
	a6 = d & 65535
	if uint32(a6) < 91 {
		goto I
	}
	if uint32(a6) < 121 {
		goto J
	}
	a7 = d & 65535
	if uint32(a7) < 152 {
		goto K
	}
	if uint32(a7) < 182 {
		goto L
	}
	a8 = d & 65535
	if uint32(a8) < 213 {
		goto M
	}
	if uint32(a8) < 244 {
		goto N
	}
	a9 = d & 65535
	if uint32(a9) < 274 {
		goto O
	}
	if uint32(a9) < 305 {
		goto P
	}
	if uint32(d&65535) < 335 {
		goto Q
	}
	g = 786432
	h = d + -78
a:
	bF = 86400
	Y = base.I64_rem_s(k, bF)
	if Y < 0 {
		goto R
	}
	bG = Y
S:
	*(*uint32)(unsafe.Add(a, uint32(n)+8)) = uint32(bG)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h<<24 | g | a4&65535
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ck)
i:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if cl == 0 {
		goto T
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	E = cm
	goto f
U:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aT = 1000000
	aU = base.I32_div_u_s(r, aT)
	A = r - aU*aT
	k = S + base.I64_extend_i32_u(aU)
	goto d
W:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+4))
	cE = *(*int64)(unsafe.Add(a, uint32(b)+12))
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(ca)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cE
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
X:
	aR = b + 128
	Fn2183(m, aR, l1)
	a = m.M
	aS = b + 56
	Fn2184(m, aS, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -2147483575
	base.MemoryCopy(m, F, aS, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
t:
	if l2 != 0 {
		goto h
	}
	v = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(v, v) != 0 {
		goto Y
	}
	bH = base.F64_floor(v)
	if w&255 == 2 {
		goto Z
	}
	aj = w
aa:
	G = aj & 255
	if G == 1 {
		goto ab
	}
	bI = float64(1e+06)
ac:
	cO = m.Env.Round(m, base.F64_mul(base.F64_sub(v, bH), bI))
	a = m.M
	j = base.I64_trunc_sat_f64_s(bH)
	switch G {
	default:
		s = G
		p = j
	case 1:
		goto ad
	case 2:
		goto ae
	}
g:
	H = 39
	t = s + base.I32_trunc_sat_f64_u(cO)
	if uint32(t) < uint32(s) {
		o = H
		goto e
	}
	if 1000000 <= uint32(t) {
		goto af
	}
	ap = t
	q = p
ag:
	l = b + 56
	if q < -62167219200 {
		goto ah
	}
	if 253402300799 < q {
		goto ai
	}
	bv = q + 62167219200
	bw = base.I64_div_u_s(bv, int64(31536000))
	ct = base.I64_div_u_s(bv, int64(86400))
	if q < -62135683200 {
		by = 0
		goto aj
	}
	bx = -1
	V = bw + bx
	cu = base.I64_div_u_s(V, int64(100))
	cv = base.I64_div_u_s(V, int64(400))
	by = int64(uint64(V)>>2) - cu + cv ^ bx
aj:
	bP = base.I32_rem_u_s(base.I32_wrap_i64(ct), int32(365))
	aq = base.I32_wrap_i64(by + base.I64_extend_i32_u(bP))
	x = base.I32_wrap_i64(bw)
	ar = x & 65535
	bQ = base.I32_rem_u_s(ar, int32(100))
	if bQ == 0 {
		goto ak
	}
	as = x & 3
al:
	at = aq + 1
	if 32767 <= uint32(aq&65535) {
		goto am
	}
	ay = base.B2i32(as == 0)
	az = x
	c = at
an:
	if ay != 0 {
		goto ao
	}
	aA = c & 65535
	if uint32(aA) < 32 {
		goto ap
	}
	if uint32(aA) < 60 {
		goto aq
	}
	aB = c & 65535
	if uint32(aB) < 91 {
		goto ar
	}
	if uint32(aB) < 121 {
		goto as
	}
	aC = c & 65535
	if uint32(aC) < 152 {
		goto at
	}
	if uint32(aC) < 182 {
		goto au
	}
	aD = c & 65535
	if uint32(aD) < 213 {
		goto av
	}
	if uint32(aD) < 244 {
		goto aw
	}
	aE = c & 65535
	if uint32(aE) < 274 {
		goto ax
	}
	if uint32(aE) < 305 {
		goto ay
	}
	if uint32(c&65535) < 335 {
		goto az
	}
	e = 786432
	f = c + -78
b:
	bz = 86400
	W = base.I64_rem_s(q, bz)
	if W < 0 {
		goto aA
	}
	bA = W
aB:
	*(*uint32)(unsafe.Add(a, uint32(l)+8)) = uint32(bA)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f<<24 | e | az&65535
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bY)
j:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if bZ == 0 {
		goto aC
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	o = b0
e:
	aL = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(aL+599312+o<<2)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aL+490716+o))))
	K = m.Env.Malloc(m, int32(72))
	a = m.M
	if K == 0 {
		goto U
	}
	aM = b + 128
	Fn2183(m, aM, l1)
	a = m.M
	aN = b + 56
	Fn2184(m, aN, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -2147483575
	base.MemoryCopy(m, K, aN, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
aD:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cA
	goto c
aE:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ae = w & 255
	switch ae {
	default:
		A = ae
		k = i
		goto d
	case 1:
		goto aF
	case 2:
		goto aG
	}
u:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(bJ)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(w)
	Fn1784(m, b, bM, bL, b+40)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if ab != 2 {
		goto W
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ad = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ad+598992+ac<<2)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ac+(ad+490636)))))
	F = m.Env.Malloc(m, int32(72))
	a = m.M
	if F != 0 {
		goto X
	}
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if l2 == 0 {
		goto aE
	}
	goto h
q:
	aa = Z ^ -2147483648
	goto r
k:
	if 999999 < uint32(r) {
		goto V
	}
	A = r
	k = S
	goto d
aG:
	if -1 < i {
		bn = i
		goto l
	}
	if i != int64(-9223372036854775807-1) {
		goto aH
	}
	E = 37
	goto f
aF:
	Q = base.I64_rem_s(i, int64(1000))
	af = base.I32_wrap_i64(Q) * 1000
	if Q < 0 {
		goto aI
	}
	ag = af
aJ:
	cr = base.I64_div_s(i, int64(1000))
	r = ag
	S = Q>>63 + cr
	goto k
aI:
	ag = af + 1000000
	goto aJ
l:
	if uint64(bn) < 20000000001 {
		A = 0
		k = i
		goto d
	}
	bo = 1000
	bp = base.I64_div_s(i, bo)
	R = i - bp*bo
	ah = base.I32_wrap_i64(R) * 1000
	if R < 0 {
		goto aK
	}
	ai = ah
aL:
	r = ai
	S = R>>63 + bp
	goto k
aH:
	bn = 0 - i
	goto l
aK:
	ai = ah + 1000000
	goto aL
m:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b8
	cB = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cC
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(b9)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
aM:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 8589934591
	aO = 60
	b6 = base.I32_rem_u_s(z, aO)
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(b6)
	aP = 3600
	aQ = base.I32_div_u_s(z, aP)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aQ)
	b7 = base.I32_div_u_s((z-aQ*aP)&65535, aO)
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(b7)
	goto m
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 24
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = -2147483575
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b3 + 41362
	Fn2204(m, b, b+56, l1)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b4 == -1 {
		goto m
	}
	goto aD
Z:
	aj = base.F64_gt(base.F64_abs(v), float64(2e+10))
	goto aa
ab:
	bI = float64(1000)
	goto ac
ae:
	if -1 < j {
		bq = j
		goto n
	}
	if j != int64(-9223372036854775807-1) {
		goto aN
	}
	o = 37
	goto e
ad:
	T = base.I64_rem_s(j, int64(1000))
	ak = base.I32_wrap_i64(T) * 1000
	if T < 0 {
		goto aO
	}
	al = ak
aP:
	cs = base.I64_div_s(j, int64(1000))
	s = al
	p = T>>63 + cs
	goto g
aO:
	al = ak + 1000000
	goto aP
n:
	if uint64(bq) < 20000000001 {
		s = 0
		p = j
		goto g
	}
	br = 1000
	bs = base.I64_div_s(j, br)
	U = j - bs*br
	am = base.I32_wrap_i64(U) * 1000
	if U < 0 {
		goto aQ
	}
	an = am
aR:
	s = an
	p = U>>63 + bs
	goto g
aN:
	bq = 0 - j
	goto n
aQ:
	an = am + 1000000
	goto aR
af:
	ao = base.I32_div_u_s(t, int32(1000000))
	bt = base.I64_extend_i32_u(ao)
	bu = p + bt
	if base.B2i32(bt < 0)^base.B2i32(bu < p) != 0 {
		o = H
		goto e
	}
	ap = t - ao*1000000
	q = bu
	goto ag
ai:
	bW = 38
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(bW)
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bX)
	goto j
ah:
	bU = 37
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(bU)
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bV)
	goto j
ak:
	bR = base.I32_rem_u_s(ar, int32(400))
	as = bR
	goto al
am:
	au = x
	av = at
aS:
	y = au + -1
	aw = y & 65535
	bS = base.I32_rem_u_s(aw, int32(100))
	if bS == 0 {
		goto aT
	}
	I = y & 3
aU:
	if I != 0 {
		goto aV
	}
	ax = 366
aW:
	J = base.I32_extend16_s(ax + av)
	if J < 1 {
		au = y
		av = J
		goto aS
	}
	ay = base.B2i32(I == 0)
	az = y
	c = J
	goto an
aT:
	bT = base.I32_rem_u_s(aw, int32(400))
	I = bT
	goto aU
aV:
	ax = 365
	goto aW
aX:
	e = 655360
	f = c + -18
	goto b
aY:
	e = 589824
	f = c + 12
	goto b
aZ:
	e = 524288
	f = c + 43
	goto b
a0:
	e = 458752
	f = c + 74
	goto b
a1:
	e = 393216
	f = c + 104
	goto b
a2:
	e = 327680
	f = c + -121
	goto b
a3:
	e = 262144
	f = c + -91
	goto b
a4:
	e = 196608
	f = c + -60
	goto b
a5:
	e = 131072
	f = c + -31
	goto b
a6:
	e = 65536
	f = c
	goto b
ay:
	e = 655360
	f = c + -17
	goto b
ax:
	e = 589824
	f = c + 13
	goto b
aw:
	e = 524288
	f = c + 44
	goto b
av:
	e = 458752
	f = c + 75
	goto b
au:
	e = 393216
	f = c + 105
	goto b
at:
	e = 327680
	f = c + -120
	goto b
as:
	e = 262144
	f = c + -90
	goto b
ar:
	e = 196608
	f = c + -59
	goto b
aq:
	e = 131072
	f = c + -31
	goto b
ap:
	e = 65536
	f = c
	goto b
o:
	e = 720896
	f = aK
	goto b
ao:
	aF = c & 65535
	if uint32(aF) < 32 {
		goto a6
	}
	if uint32(aF) < 61 {
		goto a5
	}
	aG = c & 65535
	if uint32(aG) < 92 {
		goto a4
	}
	if uint32(aG) < 122 {
		goto a3
	}
	aH = c & 65535
	if uint32(aH) < 153 {
		goto a2
	}
	if uint32(aH) < 183 {
		goto a1
	}
	aI = c & 65535
	if uint32(aI) < 214 {
		goto a0
	}
	if uint32(aI) < 245 {
		goto aZ
	}
	aJ = c & 65535
	if uint32(aJ) < 275 {
		goto aY
	}
	if uint32(aJ) < 306 {
		goto aX
	}
	if uint32(c&65535) < 336 {
		goto a7
	}
	e = 786432
	f = c + -79
	goto b
az:
	aK = c + -48
	goto o
a7:
	aK = c + -49
	goto o
aA:
	bA = W + bz
	goto aB
aC:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(z) < 86400 {
		goto aM
	}
	o = H
	goto e
z:
	ci = 38
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(ci)
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(cj)
	goto i
y:
	cg = 37
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(cg)
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ch)
	goto i
B:
	cd = base.I32_rem_u_s(aW, int32(400))
	aX = cd
	goto C
D:
	aZ = B
	a0 = aY
a8:
	C = aZ + -1
	a1 = C & 65535
	ce = base.I32_rem_u_s(a1, int32(100))
	if ce == 0 {
		goto a9
	}
	L = C & 3
ba:
	if L != 0 {
		goto bb
	}
	a2 = 366
bc:
	N = base.I32_extend16_s(a2 + a0)
	if N < 1 {
		aZ = C
		a0 = N
		goto a8
	}
	a3 = base.B2i32(L == 0)
	a4 = C
	d = N
	goto E
a9:
	cf = base.I32_rem_u_s(a1, int32(400))
	L = cf
	goto ba
bb:
	a2 = 365
	goto bc
bd:
	g = 655360
	h = d + -18
	goto a
be:
	g = 589824
	h = d + 12
	goto a
bf:
	g = 524288
	h = d + 43
	goto a
bg:
	g = 458752
	h = d + 74
	goto a
bh:
	g = 393216
	h = d + 104
	goto a
bi:
	g = 327680
	h = d + -121
	goto a
bj:
	g = 262144
	h = d + -91
	goto a
bk:
	g = 196608
	h = d + -60
	goto a
bl:
	g = 131072
	h = d + -31
	goto a
bm:
	g = 65536
	h = d
	goto a
P:
	g = 655360
	h = d + -17
	goto a
O:
	g = 589824
	h = d + 13
	goto a
N:
	g = 524288
	h = d + 44
	goto a
M:
	g = 458752
	h = d + 75
	goto a
L:
	g = 393216
	h = d + 105
	goto a
K:
	g = 327680
	h = d + -120
	goto a
J:
	g = 262144
	h = d + -90
	goto a
I:
	g = 196608
	h = d + -59
	goto a
H:
	g = 131072
	h = d + -31
	goto a
G:
	g = 65536
	h = d
	goto a
p:
	g = 720896
	h = bf
	goto a
F:
	ba = d & 65535
	if uint32(ba) < 32 {
		goto bm
	}
	if uint32(ba) < 61 {
		goto bl
	}
	bb = d & 65535
	if uint32(bb) < 92 {
		goto bk
	}
	if uint32(bb) < 122 {
		goto bj
	}
	bc = d & 65535
	if uint32(bc) < 153 {
		goto bi
	}
	if uint32(bc) < 183 {
		goto bh
	}
	bd = d & 65535
	if uint32(bd) < 214 {
		goto bg
	}
	if uint32(bd) < 245 {
		goto bf
	}
	be = d & 65535
	if uint32(be) < 275 {
		goto be
	}
	if uint32(be) < 306 {
		goto bd
	}
	if uint32(d&65535) < 336 {
		goto bn
	}
	g = 786432
	h = d + -79
	goto a
Q:
	bf = d + -48
	goto p
bn:
	bf = d + -49
	goto p
R:
	bG = Y + bF
	goto S
T:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(D) < 86400 {
		goto x
	}
	E = 39
	goto f
}
func Fn2282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var W, b, D, X, e, o, w, l, n, Y, g, p, Z, aa, ab, ac int32
	var ad, q, E, ae, F, d, af, ag, G, H, ah, ai, aj, I, ak, al int32
	var am, an, ao, i, ap, r, x, f, s, y, aq, ar, j, as, t, z int32
	var J, K, L, at, au, av, k, aw, u, A, c, v, B, ax, ay, az int32
	var N, O, C, aA, h, P, Q, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, R, S, T, U, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, V int64
	W = m.G0
	b = W - 128
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if X == 2 {
		goto k
	}
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto l
	}
	if l3 == 0 {
		w = 1
		goto d
	}
	o = m.Env.Malloc(m, l3)
	a = m.M
	if o == 0 {
		goto m
	}
	if l3 == 0 {
		w = o
		goto d
	}
	base.MemoryCopy(m, o, l2, l3)
	w = o
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	l = m.G1
	aC = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aG
a:
	m.G0 = b + 128
	return
c:
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	if g == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	ah = m.G15
	if g == ah {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Fn2049(m, b+40, ai, b+4)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aj == -1 {
		goto p
	}
	Fn1261(m, b+40)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar == -2 {
		goto r
	}
	Fn2342(m, l0, l1, l2, l3)
	a = m.M
b:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[2])))
	if 0 < az {
		goto s
	}
	Fn224(m, g)
	a = m.M
	goto a
t:
	Fn193(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn189(m, b+40)
	a = m.M
	goto c
v:
	ag = m.G1
	Fn167(m, ag+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	n = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if n == 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g = m.Env.PyObject_CallOneArg(m, Y, n)
	a = m.M
	if g != 0 {
		goto c
	}
	p = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if p == 0 {
		goto u
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[0])))
	if ab == 2 {
		goto w
	}
	Fn187(m, b+127)
	a = m.M
w:
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[1])))
	if aa == ad {
		goto t
	}
	q = b + 88
	E = 0
	ae = m.G0
	F = 48
	d = ae - F
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(E)
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(af)
	Fn3039(m, d+36, d+47)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = aK
	m.G0 = d + F
	aL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	goto c
x:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn194(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	C = m.G1
	aA = m.G0
	h = aA - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 461977
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C + 495508
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 127
	P = m.G2
	V = 32
	Q = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(P+28)<<(uint(V)%64) | base.I64_extend_i32_u(h+Q)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(P+Q)<<(uint(V)%64) | base.I64_extend_i32_u(h)
	aB = m.G1
	Fn217(m, aB+3518, h+16, C+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn194(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn194(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	R = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = U
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = T
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = S
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = R
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a2
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aq
	goto a
o:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao == -2 {
		goto F
	}
	Fn2342(m, b+80, l1, l2, l3)
	a = m.M
G:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto b
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if I == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+48))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	Fn2216(m, l0, al+8, l2, l3, l4)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am == -1 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	Fn2341(m, b+80, l0, an)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	goto b
F:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if i != 0 {
		goto H
	}
	x = 1
f:
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto D
	}
	if l3 == 0 {
		y = 1
		goto g
	}
	s = m.Env.Malloc(m, l3)
	a = m.M
	if s == 0 {
		goto C
	}
	if l3 == 0 {
		y = s
		goto g
	}
	base.MemoryCopy(m, s, l2, l3)
	y = s
g:
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483560
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	goto G
H:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	r = m.Env.Malloc(m, i)
	a = m.M
	if r == 0 {
		goto E
	}
	if i == 0 {
		x = r
		goto f
	}
	base.MemoryCopy(m, r, ap, i)
	x = r
	goto f
r:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if j != 0 {
		goto I
	}
	z = 1
h:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	K = m.Env.PyObject_Str(m, g)
	a = m.M
	if K != 0 {
		goto J
	}
	Fn239(m, b+88)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	L = 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	at = m.G1
	au = Fn425(m, g, b+40, b+8, at+518148)
	a = m.M
	if au != 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	k = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if k != 0 {
		goto L
	}
	A = 1
i:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto y
	}
	if l3 == 0 {
		B = 1
		goto j
	}
	v = m.Env.Malloc(m, l3)
	a = m.M
	if v == 0 {
		goto x
	}
	if l3 == 0 {
		B = v
		goto j
	}
	base.MemoryCopy(m, v, l2, l3)
	B = v
j:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = a8
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ax
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
I:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	t = m.Env.Malloc(m, j)
	a = m.M
	if t == 0 {
		goto B
	}
	if j == 0 {
		z = t
		goto h
	}
	base.MemoryCopy(m, t, as, j)
	z = t
	goto h
J:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	L = J
	goto K
L:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	u = m.Env.Malloc(m, k)
	a = m.M
	if u == 0 {
		goto z
	}
	if k == 0 {
		A = u
		goto i
	}
	base.MemoryCopy(m, u, aw, k)
	A = u
	goto i
s:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
}
func Fn2333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, as, b, at, au, p, av, G, H, aw, ax, ay, az, aA, I, g int32
	var aB, J, e, K, aC, aD, f, h, L, aE, aF, i, j, N, O, q int32
	var r, s, t, u, P, Q, R, S, aG, v, T, U, V, W, aH, X int32
	var c, k, w, Y, aI, aJ, aK, aL, aM, aN, Z, aO, aP, x, aQ, aR int32
	var aS, l, n, aa, y, z, A, B, C, ab, ac, ad, ae, aT, D, af int32
	var ag, ah, ai, aU, aj, d, o, E, ak, aV, aW, aX, aY, al, am, aZ int32
	var an, ao int32
	var a0, a1, a2, a3, ap, a4, a5, a6, a7, a8, a9, ba, aq, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, ar, bl, bm, bn, bo, bp int64
	F = 0
	as = m.G0
	b = as - 144
	m.G0 = b
	Fn2353(m, b+80, l2, l3, F)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+80))
	switch at + 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	ap = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	G = base.I32_wrap_i64(ap)
	if G == -1 {
		goto d
	}
	H = G
n:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+17)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ax)
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a5
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ay
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
a:
	m.G0 = b + 144
	return
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch aB {
	default:
	case 1:
		goto o
	case 2:
		J = I
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == -2 {
		goto p
	}
	K = 0
q:
	if g == -2 {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = aC
s:
	h = e + K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if L == 0 {
		goto t
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+37)))
	Fn1871(m, b, h, f, aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if aF == 0 {
		goto u
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if uint32(i) < uint32(f) {
		goto v
	}
	j = f
w:
	N = 1
	O = 0
	q = O
	r = O
	s = f
	t = h
	u = N
x:
	if s != 0 {
		goto y
	}
	P = j - r
	if uint32(j) < uint32(P) {
		goto z
	}
	Q = P
A:
	U = Q
	V = u
B:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	W = m.G2
	aq = 32
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(W+145)<<(uint(aq)%64) | base.I64_extend_i32_u(b+120)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_u(W+146)<<(uint(aq)%64) | base.I64_extend_i32_u(b+56)
	aH = m.G1
	Fn214(m, b+80|4, aH+1321, b+128)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -2147483647
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == X {
		goto C
	}
	if l3 != 0 {
		goto D
	}
	w = 1
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	bb = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bf
	Y = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Y
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch aI + Y {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
G:
	if g == -2 {
		goto H
	}
	if 4294967293 < uint32(g+-1) {
		goto a
	}
	m.Env.Free(m, e)
	a = m.M
	goto a
l:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = a8
	goto d
m:
	au = *(*int32)(unsafe.Add(a, uint32(b)+92))
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p + au*72
	Fn1870(m, b|4, b+56)
	a = m.M
	H = F
	goto n
e:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(J)
	goto f
o:
	if I&255 != 0 {
		goto f
	}
	J = 0
	goto e
p:
	K = 16
	goto q
r:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = aD
	goto s
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto G
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.Env.Free(m, aZ)
	a = m.M
	goto b
I:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if g == -2 {
		goto K
	}
	if 4294967293 < uint32(g+-1) {
		goto a
	}
	m.Env.Free(m, e)
	a = m.M
	goto a
t:
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(aP)
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+121)) = uint8(x)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+37)))
	*(*uint8)(unsafe.Add(a, uint32(b)+123)) = uint8(aQ)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+122)) = uint8(aR)
	Fn1262(m, b+56, b+120, h, f)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aS == -1 {
		goto L
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	bj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	if uint32(l) < uint32(f) {
		goto M
	}
	n = f
N:
	aa = 1
	y = x
	z = 0
	A = f
	B = h
	C = aa
O:
	if A != 0 {
		goto P
	}
	ab = n - z
	if uint32(n) < uint32(ab) {
		goto Q
	}
	ac = ab
R:
	ag = ac
	ah = C
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = m.G2
	ar = 32
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(ai+145)<<(uint(ar)%64) | base.I64_extend_i32_u(b+40)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_u(ai+146)<<(uint(ar)%64) | base.I64_extend_i32_u(b)
	aU = m.G1
	Fn214(m, b+80|4, aU+1321, b+128)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -2147483647
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == aj {
		goto J
	}
	if l3 != 0 {
		goto T
	}
	E = 1
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	bl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bp
	ak = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ak
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	switch aV + ak {
	case 0:
		goto U
	case 1:
		goto V
	default:
		goto b
	}
k:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.Env.Free(m, aO)
	a = m.M
	goto c
W:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+13)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+16)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+18)))
	Z = b + 40
	Fn1873(m, l0, L+8, Z, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = aM | aN<<16
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bi
	Fn1269(m, Z)
	a = m.M
	goto i
v:
	j = i
	goto w
X:
	U = j + N - v
	V = T
	goto B
y:
	R = q + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aG = base.B2i32(S == 10)
	if S == 10 {
		goto Y
	}
	v = r
Z:
	T = u + aG
	if q != i {
		q = R
		r = v
		s = s + -1
		t = t + 1
		u = T
		goto x
	}
	goto X
z:
	Q = 0
	goto A
Y:
	v = R
	goto Z
D:
	k = m.Env.Malloc(m, l3)
	a = m.M
	if k == 0 {
		goto W
	}
	if l3 == 0 {
		w = k
		goto g
	}
	base.MemoryCopy(m, k, l2, l3)
	w = k
	goto g
F:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aK != 0 {
		goto k
	}
	goto c
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ == 0 {
		goto c
	}
	goto k
L:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY
	goto i
M:
	n = l
	goto N
aa:
	ag = n + aa - D
	ah = af
	goto S
P:
	ad = y + 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aT = base.B2i32(ae == 10)
	if ae == 10 {
		goto ab
	}
	D = z
ac:
	af = C + aT
	if y != l {
		y = ad
		z = D
		A = A + -1
		B = B + 1
		C = af
		goto O
	}
	goto aa
Q:
	ac = 0
	goto R
ab:
	D = ad
	goto ac
T:
	o = m.Env.Malloc(m, l3)
	a = m.M
	if o == 0 {
		goto I
	}
	if l3 == 0 {
		E = o
		goto j
	}
	base.MemoryCopy(m, o, l2, l3)
	E = o
	goto j
V:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aX != 0 {
		goto h
	}
	goto b
U:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aW == 0 {
		goto b
	}
	goto h
K:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
H:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, ar, b, as, D, v, E, at, au, F, w, G, n, H, I, J int32
	var K, L, e, N, O, P, Q, R, S, T, U, x, o, f, y, z int32
	var V, W, X, Y, k, p, av, aw, ax, ay, az, q, Z, aA, aa, d int32
	var aB, r, aC, ab, ac, ad, ae, A, aD, c, af, s, B, l, ag, aE int32
	var h, aF, t, C, i, aG, j, aH, ah, ai, aj, ak, al, am, an, aI int32
	var aJ, ao, u, ap, aq int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	g = 0
	ar = m.G0
	b = ar - 272
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l4)+37)) = uint8(g)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+93)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+18)))
	if D == 2 {
		goto m
	}
	v = D
n:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+12)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+91)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+17)))
	if F == 2 {
		goto o
	}
	w = F
p:
	if w&3 == 2 {
		goto e
	}
	G = 1
	if w&G != 0 {
		goto e
	}
	if v&1 != 0 {
		L = G
		goto f
	}
	n = m.Env.Malloc(m, int32(8))
	a = m.M
	if n == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 73
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 53106
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J + 493680
a:
	m.G0 = b + 272
	return
m:
	v = as
	goto n
g:
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
b:
	Fn1268(m, b+28)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = W
	*(*uint8)(unsafe.Add(a, uint32(l4)+36)) = uint8(X)
	if ao == 0 {
		goto a
	}
	u = ao
	goto g
r:
	Fn194(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn193(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aJ = m.G1
	Fn167(m, aJ+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aI = m.G1
	Fn167(m, aI+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto w
	}
	if E == 255 {
		goto x
	}
	N = E
y:
	switch N & 255 {
	default:
	case 1:
		x = 0
		o = 1
		f = g
		y = g
		z = g
		goto h
	case 2:
		goto z
	}
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		goto v
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if Q != 0 {
		goto A
	}
	R = P
B:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if S != 0 {
		goto C
	}
	T = 0
D:
	x = 2
	o = P
	f = O
	y = R
	z = T
h:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
E:
	W = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = e
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+36)))
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+36)) = uint8(Y)
	k = m.Env.PySet_New(m, Y)
	a = m.M
	if k != 0 {
		goto F
	}
	p = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if p == 0 {
		goto G
	}
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[0])))
	if ax == 2 {
		goto H
	}
	Fn187(m, b+271)
	a = m.M
H:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[1])))
	if aw == az {
		goto u
	}
	q = b + 232
	Z = 0
	aA = m.G0
	aa = 48
	d = aA - aa
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(Z)
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aB)
	Fn3039(m, d+36, d+47)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = aN
	m.G0 = d + aa
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	r = b + 232
	aO = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aV
	aC = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aC
	if o != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = W
	*(*uint8)(unsafe.Add(a, uint32(l4)+36)) = uint8(X)
	u = e
	goto g
e:
	if v&1 != 0 {
		goto J
	}
	K = 2
K:
	L = K
	goto f
o:
	w = au
	goto p
J:
	K = 3
	goto K
z:
	U = 1
	x = U
	o = U
	f = g
	y = g
	z = g
	goto h
x:
	N = at
	goto y
A:
	R = Q + 8
	goto B
C:
	T = S + 8
	goto D
F:
	*(*uint8)(unsafe.Add(a, uint32(b)+57)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 34359738368
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+90)))
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(aD)
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == A {
		goto t
	}
	af = 1
	if l3 == 0 {
		B = af
		goto j
	}
	s = m.Env.Malloc(m, l3)
	a = m.M
	if s == 0 {
		goto s
	}
	if l3 == 0 {
		B = s
		goto j
	}
	base.MemoryCopy(m, s, l2, l3)
	B = s
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	l = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a0
	ag = c + 72
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l1
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = -2147483612
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = ba
	aE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aE
	h = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if h == 0 {
		C = af
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	t = m.Env.Malloc(m, h)
	a = m.M
	if t == 0 {
		goto r
	}
	if h == 0 {
		C = t
		goto k
	}
	base.MemoryCopy(m, t, aF, h)
	C = t
k:
	Fn981(m, b+168)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h
	i = b + 172
	bb = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	aG = *(*int32)(unsafe.Add(a, uint32(i)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483636
	bh = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(c))) = bi
	j = c + 20
	bj = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(j))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = bo
	aH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = b + 60
	Fn1886(m, ah)
	a = m.M
	Fn1887(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if o != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
G:
	Fn189(m, b+232)
	a = m.M
	goto I
}
func Fn2559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aB, b, aC, C, R, aD, D, aE, aF, aG, S, aH, c, u, aI, aJ int32
	var aK, aL, aM, E, v, T, aN, d, aO, aP, aQ, aR, aS, aT, aU, U int32
	var aV, V, w, aW, W, X, aX, F, Y, Z, aY, aa, aZ, a0, ab, G int32
	var ac, o, a1, a2, a3, ad, ae, x, a4, H, a5, af, I, ag, a6, a7 int32
	var a8, a9, ba, g, J, bb, bc, bd, ah, be, ai, bf, y, bg, bh, bi int32
	var bj, bk, z, aj, bl, ak, e, bm, bn, bo, bp, l, bq, br, K, al int32
	var p, bs, L, N, O, am, an, h, i, j, ao, ap, aq, ar, q, r int32
	var s, as, bt, n, bu, at, bv, au, A, P, av, k, aw, ax, f, ay int32
	var az, bw, Q, B, bx, by, t, aA, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	aB = m.G0
	b = aB - 144
	m.G0 = b
	aC = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[2])))
	if C <= -1 {
		goto j
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2]))) = C + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[3]))))
	if aD == 0 {
		goto k
	}
	Fn186(m)
	a = m.M
k:
	D = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	aE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 143
	if aE != 2 {
		goto l
	}
	S = D + 502460
m:
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	c = m.Env.PyObject_GetAttr(m, l0, aH)
	a = m.M
	if c != 0 {
		goto n
	}
	u = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if u == 0 {
		goto o
	}
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[0])))
	if aK == 2 {
		goto p
	}
	Fn187(m, b+143)
	a = m.M
p:
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[1])))
	if aJ == aM {
		goto q
	}
	E = 48
	v = b + E
	T = 0
	aN = m.G0
	d = aN - E
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(T)
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aO)
	Fn3039(m, d+36, d+47)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = bE
	m.G0 = d + E
r:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	q = aQ
	r = aP
	s = aR
c:
	if s == 1 {
		Q = q
		B = r
		goto f
	}
	as = m.G1
	bt = m.G0
	n = bt - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(n))) = as + 205295
	bu = m.G2
	at = 8
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(bu+at)<<32 | base.I64_extend_i32_u(n)
	bv = m.G1
	Fn217(m, bv+3861, n+at, as+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aA = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[2]))) = bz + -1
	m.G0 = b + 144
	return t
f:
	if Q != 0 {
		goto s
	}
	m.Env.PyErr_SetRaisedException(m, B)
	a = m.M
t:
	t = 0
	goto a
u:
	bw = m.G1
	Fn167(m, bw+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if F != 0 {
		t = f
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		t = f
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		t = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = f
	goto a
g:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741824 <= av {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = av + 1
v:
	k = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if k == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = P
	if au != 0 {
		f = k
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aw {
		f = k
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ax
	if ax != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	f = k
	goto b
d:
	J = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	bb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 143
	if bb != 2 {
		goto w
	}
	ah = J + 502476
x:
	be = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	bf = m.Env.PyObject_GetOptionalAttr(m, l0, be, b+84)
	a = m.M
	switch bf {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	y = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if y == 0 {
		goto A
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[0])))
	if bi == 2 {
		goto B
	}
	Fn187(m, b+143)
	a = m.M
B:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[1])))
	if bh == bk {
		goto C
	}
	z = b + 104
	aj = 0
	bl = m.G0
	ak = 48
	e = bl - ak
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aj)
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bm)
	Fn3039(m, e+36, e+47)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = bJ
	m.G0 = e + ak
D:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	h = bo
	i = bn
	j = bp
e:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if F != 0 {
		q = h
		r = i
		s = j
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		q = h
		r = i
		s = j
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		q = h
		r = i
		s = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = h
	r = i
	s = j
	goto c
E:
	ba = m.G1
	Fn167(m, ba+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	a9 = m.G1
	Fn167(m, a9+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	a8 = m.G1
	Fn167(m, a8+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	a7 = m.G1
	Fn167(m, a7+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a6 = m.G1
	Fn167(m, a6+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn193(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a4 = m.G0
	H = a4 - 16
	m.G0 = H
	if C != -1 {
		goto K
	}
	a5 = m.G2
	af = 8
	I = m.G1
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(a5+af)<<32 | base.I64_extend_i32_u(I+525876)
	Fn217(m, I+3861, H+af, I+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aF = m.G1
	aG = Fn272(m, aF+502456, b+84)
	a = m.M
	S = aG
	goto m
n:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+87)))
	if aT&4 != 0 {
		goto L
	}
	aU = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741824 <= U {
		goto M
	}
	aV = m.G16
	*(*int32)(unsafe.Add(a, uint32(aV))) = U + 1
M:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
N:
	w = m.Env.Malloc(m, int32(8))
	a = m.M
	if w == 0 {
		goto J
	}
	aW = m.G16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	aX = m.G1
	Q = w
	B = aX + 526564
	goto f
o:
	Fn189(m, b+48)
	a = m.M
	goto r
L:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F != 0 {
		g = c
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aY == 0 {
		goto O
	}
	aa = m.Env.PyUnicode_FromStringAndSize(m, Z, Y)
	a = m.M
	if aa == 0 {
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	ab = m.Env.PyUnicode_FromStringAndSize(m, aZ, a0)
	a = m.M
	if ab == 0 {
		goto H
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
P:
	o = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if o != 0 {
		goto Q
	}
	a1 = m.G1
	Fn167(m, a1+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aa
	g = o
	goto d
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ad = m.Env.PyUnicode_FromStringAndSize(m, Z, Y)
	a = m.M
	if ad == 0 {
		goto G
	}
	ae = m.Env.PyUnicode_FromStringAndSize(m, a3, a2)
	a = m.M
	if ae == 0 {
		goto F
	}
	x = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if x == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ad
	g = x
	goto d
K:
	ag = m.G1
	Fn217(m, ag+205496, 125, ag+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bc = m.G1
	bd = Fn272(m, bc+502472, b+84)
	a = m.M
	ah = bd
	goto x
R:
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		h = N
		i = L
		j = O
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		h = N
		i = L
		j = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = N
	i = L
	j = O
	goto e
S:
	bs = m.G1
	Fn167(m, bs+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn193(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn605(m, b, l)
	a = m.M
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bq != 0 {
		goto R
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if br != 1 {
		au = 0
		A = l
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = al + 1
T:
	p = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if p == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = K
	f = p
	goto b
y:
	au = 1
	A = ai
	goto g
A:
	Fn189(m, b+104)
	a = m.M
	goto D
s:
	bx = *(*int32)(unsafe.Add(a, uint32(B+4)))
	by = *(*int32)(unsafe.Add(a, uint32(B+12)))
	Fn190(m, Q, bx, by)
	a = m.M
	goto t
}
func Fn2898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bv, d, aB, C, x, D, bw, bx, by, O, bz, X, Y, b, aC, aD int32
	var P, y, E, bA, F, Z, bB, G, s, bC, aa, bD, ab, bE, ac, bF int32
	var ad, bG, ae, bH, af, bI, ag, bJ, ah, ai, aE, H, bK, bL, bM, aF int32
	var I, bN, bO, bP, c, aj, z, J, bQ, t, aG, bR, aH, bS, aI, bT int32
	var aJ, bU, aK, bV, aL, bW, aM, bX, aN, bY, ak, Q, bZ, b0, b1, aO int32
	var g, b2, l, al, aP, b3, b4, n, K, aQ, e, b5, u, aR, b6, aS int32
	var b7, aT, b8, aU, b9, aV, ca, aW, cb, aX, cc, aY, cd, am, R, ce int32
	var cf, cg, aZ, i, an, a0, ch, ci, j, cj, S, ck, A, L, cl, v int32
	var a1, cm, a2, cn, a3, co, a4, cp, a5, cq, a6, cr, a7, cs, a8, ct int32
	var ao, T, cu, cv, cw, a9, h, cx, o, ap, ba, cy, cz, p, N, bb int32
	var f, cA, w, bc, cB, bd, cC, be, cD, bf, cE, bg, cF, bh, cG, bi int32
	var cH, bj, cI, aq, U, cJ, cK, cL, bk, k, ar, bl, cM, cN, as, B int32
	var cO, at, cP, au, cQ, av, cR, aw, cS, ax, cT, ay, cU, bm, bn, q int32
	var r, az, cV, aA, cW, bo, bp, V, W, bq, br, bs, bt int32
	var cX, cY, cZ, c0, c1, c2, c3, bu int64
	_, _, _, _ = bw, bA, cU, cW
	bv = m.G0
	d = bv - 32
	m.G0 = d
	aB = l4 & 255
	if aB == 45 {
		goto B
	}
	if aB != 78 {
		X = l4
		Y = 1
		b = l3
		goto u
	}
	if l5 != 0 {
		goto C
	}
	bq = l3
	br = 11
	bu = 0
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bq
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0))) = br
a:
	m.G0 = d + 32
	return
p:
	if uint32(x) < uint32(l2) {
		goto E
	}
	az = x
F:
	if uint32(x) < uint32(l2) {
		goto G
	}
	V = az
	W = 6
q:
	bq = V
	br = W
	bu = base.I64_extend_i32_u(C)
	goto D
u:
	aC = X & 255
	if aC == 48 {
		goto H
	}
	if aC == 73 {
		goto I
	}
	if uint32((X+-49)&255) < 9 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 13
	goto a
B:
	O = l3 + 1
	if uint32(O) < uint32(l2) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto a
C:
	C = l3 + 3
	x = l3 + 1
	D = l3 + 2
	bw = base.B2i32(uint32(l2) <= uint32(D))
	if uint32(l2) <= uint32(D) {
		goto p
	}
	if uint32(C) < uint32(x) {
		goto p
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(l1+x))))
	if bx != 20065 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
K:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1+O))))
	X = bz
	Y = 0
	b = O
	goto u
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	goto a
r:
	if uint32(y) < uint32(l2) {
		goto L
	}
	as = y
M:
	if uint32(l2) <= uint32(y) {
		goto m
	}
	B = 10
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+y))))
	if cO == 110 {
		goto N
	}
	q = B
	r = y
	goto c
v:
	p = d + 12
	N = b + 2
	if uint32(N) < uint32(l2) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(p))) = 6
n:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bl == -1 {
		goto P
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cM
	c3 = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0))) = bl
	goto a
Q:
	A = d + 12
	L = b + 2
	if uint32(L) < uint32(l2) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(A))) = 6
s:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ba == -1 {
		goto S
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cy
	c2 = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = ba
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
T:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+F))))
	if S == 46 {
		goto Q
	}
	if S == 69 {
		goto v
	}
	if S == 101 {
		goto v
	}
	if 10 <= uint32((S+-48)&255) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = 13
	goto a
J:
	G = b + 1
	if uint32(G) < uint32(l2) {
		goto U
	}
	s = G
V:
	if uint32(l2) <= uint32(G) {
		j = s
		goto h
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1+G))))
	if 9 < uint32((bC+-48)&255) {
		c = G
		goto b
	}
	aa = b + 2
	if uint32(l2) <= uint32(aa) {
		j = s
		goto h
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aa))))
	if 9 < uint32((bD+-48)&255) {
		c = aa
		goto b
	}
	ab = b + 3
	if uint32(l2) <= uint32(ab) {
		j = s
		goto h
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ab))))
	if 9 < uint32((bE+-48)&255) {
		c = ab
		goto b
	}
	ac = b + 4
	if uint32(l2) <= uint32(ac) {
		j = s
		goto h
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ac))))
	if 9 < uint32((bF+-48)&255) {
		c = ac
		goto b
	}
	ad = b + 5
	if uint32(l2) <= uint32(ad) {
		j = s
		goto h
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ad))))
	if 9 < uint32((bG+-48)&255) {
		c = ad
		goto b
	}
	ae = b + 6
	if uint32(l2) <= uint32(ae) {
		j = s
		goto h
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ae))))
	if 9 < uint32((bH+-48)&255) {
		c = ae
		goto b
	}
	af = b + 7
	if uint32(l2) <= uint32(af) {
		j = s
		goto h
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1+af))))
	if 9 < uint32((bI+-48)&255) {
		c = af
		goto b
	}
	ag = b + 8
	if uint32(l2) <= uint32(ag) {
		j = s
		goto h
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ag))))
	if 10 <= uint32((bJ+-48)&255) {
		c = ag
		goto b
	}
	ah = b + 9
	ai = l3 + (Y ^ 1)
	aE = ai + 4300
	if uint32(aE) <= uint32(ah) {
		I = ah
		goto x
	}
	H = ah
W:
	if l2 != H {
		goto X
	}
	j = l2
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(cj)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
Y:
	Z = l1 + y
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(Z))))
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(Z+6))))
	cZ = int64(*(*uint16)(unsafe.Add(a, uint32(Z+4))))
	if cX|(cY<<48|cZ<<32) != 34186468354778734 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
H:
	F = b + 1
	if uint32(F) < uint32(l2) {
		goto T
	}
	goto w
I:
	if l5 != 0 {
		goto Z
	}
	if Y != 0 {
		goto aa
	}
	aD = 13
ab:
	q = aD
	r = b
	goto c
Z:
	P = b + 8
	y = b + 1
	E = b + 7
	bA = base.B2i32(uint32(l2) <= uint32(E))
	if uint32(l2) <= uint32(E) {
		goto r
	}
	if uint32(y) <= uint32(P) {
		goto Y
	}
	goto r
aa:
	aD = 11
	goto ab
U:
	s = l2
	goto V
y:
	n = d + 12
	K = c + 1
	if uint32(K) < uint32(l2) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(n))) = 6
o:
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a0 == -1 {
		goto ad
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ch
	c1 = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0
	goto a
ae:
	z = d + 12
	J = c + 1
	if uint32(J) < uint32(l2) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(z))) = 6
t:
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aP == -1 {
		goto ag
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b3
	c0 = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = aP
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ai + 4301
	goto a
b:
	if uint32(l2) <= uint32(c) {
		goto ai
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	if aj == 46 {
		goto ae
	}
	if aj == 69 {
		goto y
	}
	if aj == 101 {
		goto y
	}
ai:
	j = c
	goto h
x:
	if uint32(l2) <= uint32(I) {
		c = I
		goto b
	}
	bN = m.G1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+I))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bN+201386+bO))))
	if bP != 0 {
		goto ah
	}
	c = I
	goto b
aj:
	I = aE
	goto x
X:
	bK = m.G1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1+H))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bK+201386+bL))))
	if bM != 1 {
		c = H
		goto b
	}
	aF = H + 1
	if -4291-ai+aF != 9 {
		H = aF
		goto W
	}
	goto aj
af:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+J))))
	if 9 < uint32((bQ+-48)&255) {
		goto ak
	}
	t = l2 + (J ^ -1)
	if t == 0 {
		l = l2
		goto i
	}
	aG = c + 2
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aG))))
	if 9 < uint32((bR+-48)&255) {
		g = aG
		goto d
	}
	if t == 1 {
		l = l2
		goto i
	}
	aH = c + 3
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aH))))
	if 9 < uint32((bS+-48)&255) {
		g = aH
		goto d
	}
	if t == 2 {
		l = l2
		goto i
	}
	aI = c + 4
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aI))))
	if 9 < uint32((bT+-48)&255) {
		g = aI
		goto d
	}
	if t == 3 {
		l = l2
		goto i
	}
	aJ = c + 5
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aJ))))
	if 9 < uint32((bU+-48)&255) {
		g = aJ
		goto d
	}
	if t == 4 {
		l = l2
		goto i
	}
	aK = c + 6
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aK))))
	if 9 < uint32((bV+-48)&255) {
		g = aK
		goto d
	}
	if t == 5 {
		l = l2
		goto i
	}
	aL = c + 7
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aL))))
	if 9 < uint32((bW+-48)&255) {
		g = aL
		goto d
	}
	if t == 6 {
		l = l2
		goto i
	}
	aM = c + 8
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aM))))
	if 9 < uint32((bX+-48)&255) {
		g = aM
		goto d
	}
	if t == 7 {
		l = l2
		goto i
	}
	aN = c + 9
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aN))))
	if 10 <= uint32((bY+-48)&255) {
		g = aN
		goto d
	}
	ak = c + 10
	if uint32(l2) <= uint32(ak) {
		g = ak
		goto d
	}
	Q = ak
al:
	bZ = m.G1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Q))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+201386+b0))))
	if b1 != 1 {
		g = Q
		goto d
	}
	aO = Q + 1
	if l2 != aO {
		Q = aO
		goto al
	}
	l = l2
i:
	*(*int32)(unsafe.Add(a, uint32(z))) = -1
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	goto t
am:
	Fn2900(m, z, l1, l2, g+1)
	a = m.M
	goto t
d:
	if uint32(l2) <= uint32(g) {
		goto an
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	if b2|32 == 101 {
		goto am
	}
an:
	l = g
	goto i
ak:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(z))) = 13
	goto t
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = al
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
ac:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+K))))
	switch aQ + -43 {
	case 0, 2:
		goto ao
	default:
	}
	if uint32((aQ+-48)&255) < 10 {
		e = K
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(n))) = 13
	goto o
z:
	if uint32(e) < uint32(l2) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(n))) = 6
	goto o
ao:
	e = c + 2
	goto z
ap:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+e))))
	if 9 < uint32((b5+-48)&255) {
		goto aq
	}
	u = l2 + (e ^ -1)
	if u == 0 {
		goto k
	}
	aR = e + 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aR))))
	if 9 < uint32((b6+-48)&255) {
		i = aR
		goto e
	}
	if u == 1 {
		goto k
	}
	aS = e + 2
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aS))))
	if 9 < uint32((b7+-48)&255) {
		i = aS
		goto e
	}
	if u == 2 {
		goto k
	}
	aT = e + 3
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aT))))
	if 9 < uint32((b8+-48)&255) {
		i = aT
		goto e
	}
	if u == 3 {
		goto k
	}
	aU = e + 4
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aU))))
	if 9 < uint32((b9+-48)&255) {
		i = aU
		goto e
	}
	if u == 4 {
		goto k
	}
	aV = e + 5
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aV))))
	if 9 < uint32((ca+-48)&255) {
		i = aV
		goto e
	}
	if u == 5 {
		goto k
	}
	aW = e + 6
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aW))))
	if 9 < uint32((cb+-48)&255) {
		i = aW
		goto e
	}
	if u == 6 {
		goto k
	}
	aX = e + 7
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aX))))
	if 9 < uint32((cc+-48)&255) {
		i = aX
		goto e
	}
	if u == 7 {
		goto k
	}
	aY = e + 8
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aY))))
	if 10 <= uint32((cd+-48)&255) {
		i = aY
		goto e
	}
	am = e + 9
	if uint32(l2) <= uint32(am) {
		i = am
		goto e
	}
	R = am
ar:
	ce = m.G1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l1+R))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ce+201386+cf))))
	if cg != 1 {
		i = R
		goto e
	}
	aZ = R + 1
	if l2 != aZ {
		R = aZ
		goto ar
	}
k:
	i = l2
e:
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i
	goto o
aq:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(n))) = 13
	goto o
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = an
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ci)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
R:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1+L))))
	if 9 < uint32((cl+-48)&255) {
		goto as
	}
	v = l2 + (L ^ -1)
	if v == 0 {
		o = l2
		goto j
	}
	a1 = b + 3
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a1))))
	if 9 < uint32((cm+-48)&255) {
		h = a1
		goto f
	}
	if v == 1 {
		o = l2
		goto j
	}
	a2 = b + 4
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a2))))
	if 9 < uint32((cn+-48)&255) {
		h = a2
		goto f
	}
	if v == 2 {
		o = l2
		goto j
	}
	a3 = b + 5
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a3))))
	if 9 < uint32((co+-48)&255) {
		h = a3
		goto f
	}
	if v == 3 {
		o = l2
		goto j
	}
	a4 = b + 6
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a4))))
	if 9 < uint32((cp+-48)&255) {
		h = a4
		goto f
	}
	if v == 4 {
		o = l2
		goto j
	}
	a5 = b + 7
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a5))))
	if 9 < uint32((cq+-48)&255) {
		h = a5
		goto f
	}
	if v == 5 {
		o = l2
		goto j
	}
	a6 = b + 8
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a6))))
	if 9 < uint32((cr+-48)&255) {
		h = a6
		goto f
	}
	if v == 6 {
		o = l2
		goto j
	}
	bs = 9
	a7 = b + bs
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a7))))
	if uint32(bs) < uint32((cs+-48)&255) {
		h = a7
		goto f
	}
	if v == 7 {
		o = l2
		goto j
	}
	bt = 10
	a8 = b + bt
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a8))))
	if uint32(bt) <= uint32((ct+-48)&255) {
		h = a8
		goto f
	}
	ao = b + 11
	if uint32(l2) <= uint32(ao) {
		h = ao
		goto f
	}
	T = ao
at:
	cu = m.G1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1+T))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cu+201386+cv))))
	if cw != 1 {
		h = T
		goto f
	}
	a9 = T + 1
	if l2 != a9 {
		T = a9
		goto at
	}
	o = l2
j:
	*(*int32)(unsafe.Add(a, uint32(A))) = -1
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = o
	goto s
au:
	Fn2900(m, A, l1, l2, h+1)
	a = m.M
	goto s
f:
	if uint32(l2) <= uint32(h) {
		goto av
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	if cx|32 == 101 {
		goto au
	}
av:
	o = h
	goto j
as:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(A))) = 13
	goto s
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ap
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(cz)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
O:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1+N))))
	switch bb + -43 {
	case 0, 2:
		goto aw
	default:
	}
	if uint32((bb+-48)&255) < 10 {
		f = N
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(p))) = 13
	goto n
A:
	if uint32(f) < uint32(l2) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(p))) = 6
	goto n
aw:
	f = b + 3
	goto A
ax:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+f))))
	if 9 < uint32((cA+-48)&255) {
		goto ay
	}
	w = l2 + (f ^ -1)
	if w == 0 {
		goto l
	}
	bc = f + 1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bc))))
	if 9 < uint32((cB+-48)&255) {
		k = bc
		goto g
	}
	if w == 1 {
		goto l
	}
	bd = f + 2
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bd))))
	if 9 < uint32((cC+-48)&255) {
		k = bd
		goto g
	}
	if w == 2 {
		goto l
	}
	be = f + 3
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1+be))))
	if 9 < uint32((cD+-48)&255) {
		k = be
		goto g
	}
	if w == 3 {
		goto l
	}
	bf = f + 4
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bf))))
	if 9 < uint32((cE+-48)&255) {
		k = bf
		goto g
	}
	if w == 4 {
		goto l
	}
	bg = f + 5
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bg))))
	if 9 < uint32((cF+-48)&255) {
		k = bg
		goto g
	}
	if w == 5 {
		goto l
	}
	bh = f + 6
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bh))))
	if 9 < uint32((cG+-48)&255) {
		k = bh
		goto g
	}
	if w == 6 {
		goto l
	}
	bi = f + 7
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bi))))
	if 9 < uint32((cH+-48)&255) {
		k = bi
		goto g
	}
	if w == 7 {
		goto l
	}
	bj = f + 8
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bj))))
	if 10 <= uint32((cI+-48)&255) {
		k = bj
		goto g
	}
	aq = f + 9
	if uint32(l2) <= uint32(aq) {
		k = aq
		goto g
	}
	U = aq
az:
	cJ = m.G1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+U))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+201386+cK))))
	if cL != 1 {
		k = U
		goto g
	}
	bk = U + 1
	if l2 != bk {
		U = bk
		goto az
	}
l:
	k = l2
g:
	*(*int32)(unsafe.Add(a, uint32(p))) = -1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	goto n
ay:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(p))) = 13
	goto n
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ar
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(cN)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
L:
	as = l2
	goto M
m:
	q = 6
	r = as
	goto c
N:
	at = b + 2
	if uint32(l2) <= uint32(at) {
		goto m
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+at))))
	if cP != 102 {
		q = B
		r = at
		goto c
	}
	au = b + 3
	if uint32(l2) <= uint32(au) {
		goto m
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+au))))
	if cQ != 105 {
		q = B
		r = au
		goto c
	}
	av = b + 4
	if uint32(l2) <= uint32(av) {
		goto m
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l1+av))))
	if cR != 110 {
		q = B
		r = av
		goto c
	}
	aw = b + 5
	if uint32(l2) <= uint32(aw) {
		goto m
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aw))))
	if cS != 105 {
		q = B
		r = aw
		goto c
	}
	ax = b + 6
	if uint32(l2) <= uint32(ax) {
		goto m
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ax))))
	if cT != 116 {
		q = B
		r = ax
		goto c
	}
	if uint32(l2) <= uint32(E) {
		q = 6
		r = as
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1+E))))
	cU = base.B2i32(ay == 121)
	if ay == 121 {
		goto aA
	}
	bm = E
aB:
	if ay == 121 {
		goto aC
	}
	bn = 10
aD:
	q = bn
	r = bm
	goto c
aA:
	bm = P
	goto aB
aC:
	bn = 6
	goto aD
E:
	az = l2
	goto F
G:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	if cV != 97 {
		V = x
		W = 10
		goto q
	}
	if uint32(l2) <= uint32(D) {
		V = az
		W = 6
		goto q
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+D))))
	cW = base.B2i32(aA == 78)
	if aA == 78 {
		goto aE
	}
	bo = 10
aF:
	if aA == 78 {
		goto aG
	}
	bp = D
aH:
	V = bp
	W = bo
	goto q
aE:
	bo = 6
	goto aF
aG:
	bp = C
	goto aH
}
func Fn3009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var S, aj, bz, D, h, bA, b, ak, bB, E, i, bC, F, bD, G, bE int32
	var c, bF, bG, bH, bI, bJ, bK, bL, H, bM, I, bN, d, bO, bP, bQ int32
	var bR, bS, bT, bU, e, bV, al, t, T, U, am, u, J, f, j, an int32
	var ao, ap, v, K, V, aq, ar, as, at, au, av, aw, ax, ay, az, W int32
	var aA, X, Y, aB, aC, aD, aE, aF, aG, aH, L, aI, aJ, aK, aL, Z int32
	var aa, bW, aM, bX, k, bY, aN, bZ, ab, l, aO, b0, b1, aP, b2, w int32
	var N, g, n, aQ, aR, aS, x, O, ac, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, ad, a3, ae, af, a4, a5, a6, a7, a8, a9, ba, P, bb int32
	var bc, bd, be, ag, ah, b3, bf, b4, o, b5, bg, bh, b6, ai, p, bi int32
	var b7, b8, bj, bk, y, b9, bl, bm, bn, q, r, s, ca, cb, bo, bp int32
	var z, cc, bq, br, bs, bt, bu, A, B, C, cd int32
	var Q, bv, bw, R, bx, by, ce int64
	_, _ = b9, cc
	S = 0
	if l2 == S {
		b = S
		goto c
	}
	aj = l2 << 2
	bz = *(*int32)(unsafe.Add(a, uint32(l1+aj+-4)))
	if bz == 0 {
		goto q
	}
	b = l2
c:
	ak = l4 << 2
	bB = *(*int32)(unsafe.Add(a, uint32(l3+ak+-4)))
	if bB != 0 {
		e = l4
		goto h
	}
	E = ak
	i = l4
r:
	if E != 0 {
		goto s
	}
	e = 0
h:
	bV = base.B2i32(uint32(b) < uint32(e))
	if b == e {
		goto t
	}
	am = base.B2i32(uint32(e) < uint32(b)) - bV
u:
	switch am & 255 {
	case 0:
		goto i
	case 1:
		goto v
	default:
	}
	u = e << 2
	if e != 0 {
		goto w
	}
	f = 4
j:
	if uint32(e) < uint32(b) {
		goto x
	}
	j = b
y:
	an = j << 2
	if j == 0 {
		goto d
	}
	ao = 0
	if j == 1 {
		Y = ao
		aB = ao
		goto z
	}
	ap = 0
	v = f
	K = l1
	V = ap
	aq = ap
A:
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	at = ar - as
	*(*int32)(unsafe.Add(a, uint32(v))) = at - V
	au = 4
	av = v + au
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(K+au)))
	ay = aw - ax
	az = base.B2i32(uint32(ar) < uint32(as)) | base.B2i32(uint32(at) < uint32(V))
	*(*int32)(unsafe.Add(a, uint32(av))) = ay - az
	W = base.B2i32(uint32(aw) < uint32(ax)) | base.B2i32(uint32(ay) < uint32(az))
	aA = 8
	X = aq + 2
	if j&-2 != X {
		v = v + aA
		K = K + aA
		V = W
		aq = X
		goto A
	}
	if j&1 == 0 {
		goto B
	}
	Y = W
	aB = X
z:
	aC = aB << 2
	aD = f + aC
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(l1+aC)))
	aG = aE - aF
	*(*int32)(unsafe.Add(a, uint32(aD))) = aG - Y
	if uint32(aE) < uint32(aF) {
		goto e
	}
	if uint32(aG) < uint32(Y) {
		goto e
	}
d:
	aL = 2
	Z = b<<(uint(aL)%32) - j<<(uint(aL)%32)
	aa = l1 + an
C:
	if Z == 0 {
		goto D
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bW == 0 {
		Z = Z + -4
		aa = aa + 4
		goto C
	}
k:
	aM = m.G1
	bX = m.G0
	k = bX - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aM + 203602
	bY = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(bY)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aM + 524844
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2772(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	H = 0
	bM = m.G1
	I = bM + 525068
	bN = m.G0
	d = bN - 32
	m.G0 = d
	if uint32(l2) < uint32(H) {
		goto F
	}
	if uint32(l2) < uint32(h) {
		goto G
	}
	bO = m.G2
	R = base.I64_extend_i32_u(bO+32) << 32
	if uint32(H) <= uint32(h) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = R | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = R | base.I64_extend_i32_u(d+8)
	bP = m.G1
	Fn217(m, bP+1206, d+16, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	D = aj
	h = l2
I:
	if D == 0 {
		b = S
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1+-4+D)))
	if bA == 0 {
		D = D + -4
		h = h + -1
		goto I
	}
	if uint32(l2) < uint32(h) {
		goto E
	}
	b = h
	goto c
J:
	if uint32(l4) < uint32(i) {
		goto K
	}
	e = i
	goto h
s:
	bC = *(*int32)(unsafe.Add(a, uint32(l3+-4+E)))
	if bC == 0 {
		E = E + -4
		i = i + -1
		goto r
	}
	goto J
K:
	F = 0
	bD = m.G1
	G = bD + 525084
	bE = m.G0
	c = bE - 32
	m.G0 = c
	if uint32(l4) < uint32(F) {
		goto L
	}
	if uint32(l4) < uint32(i) {
		goto M
	}
	bF = m.G2
	Q = base.I64_extend_i32_u(bF+32) << 32
	if uint32(F) <= uint32(i) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q | base.I64_extend_i32_u(c+8)
	bG = m.G1
	Fn217(m, bG+1206, c+16, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q | base.I64_extend_i32_u(c+8)
	bL = m.G1
	Fn217(m, bL+1881, c+16, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	bJ = m.G2
	bw = base.I64_extend_i32_u(bJ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bw | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bw | base.I64_extend_i32_u(c+8)
	bK = m.G1
	Fn217(m, bK+1881, c+16, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	bH = m.G2
	bv = base.I64_extend_i32_u(bH+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bv | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bv | base.I64_extend_i32_u(c+8)
	bI = m.G1
	Fn217(m, bI+1824, c+16, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = R | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = R | base.I64_extend_i32_u(d+8)
	bU = m.G1
	Fn217(m, bU+1881, d+16, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	bS = m.G2
	by = base.I64_extend_i32_u(bS+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = by | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = by | base.I64_extend_i32_u(d+8)
	bT = m.G1
	Fn217(m, bT+1881, d+16, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	bQ = m.G2
	bx = base.I64_extend_i32_u(bQ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bx | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bx | base.I64_extend_i32_u(d+8)
	bR = m.G1
	Fn217(m, bR+1824, d+16, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cd)
	return
l:
	bu = 0
	A = bu
	B = bu
	C = bt
	goto b
O:
	br = z << 2
	bs = Fn2822(m, f, u, 4, br)
	a = m.M
	if bs != 0 {
		A = z
		B = z
		C = bs
		goto b
	}
	Fn194(m, 4, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.Env.Free(m, f)
	a = m.M
	bt = 4
	goto l
P:
	if uint32(l) < uint32(e) {
		goto Q
	}
	z = e
R:
	cc = base.B2i32(uint32(l) < uint32(int32(uint32(e)>>2)))
	if uint32(l) < uint32(int32(uint32(e)>>2)) {
		goto S
	}
	if uint32(l) < uint32(int32(uint32(e)>>2)) {
		goto T
	}
	bq = e
U:
	A = bq
	B = z
	C = f
	goto b
V:
	cb = base.B2i32(uint32(e) < 4)
	if cb == 0 {
		goto m
	}
	bo = 0
	if uint32(e) < 4 {
		goto W
	}
	bp = bo
X:
	A = bp
	B = bo
	C = f
	goto b
Y:
	Fn194(m, 4, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	ca = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ca)
	return
Z:
	bm = y << 2
	bn = Fn2822(m, g, w, 4, bm)
	a = m.M
	if bn == 0 {
		goto Y
	}
	q = y
	r = y
	s = bn
	goto a
n:
	m.Env.Free(m, g)
	a = m.M
	q = 0
	r = bg
	s = 4
	goto a
aa:
	if uint32(p) < uint32(b) {
		goto ab
	}
	y = b
ac:
	b9 = base.B2i32(uint32(p) < uint32(int32(uint32(b)>>2)))
	if uint32(p) < uint32(int32(uint32(b)>>2)) {
		goto ad
	}
	if uint32(p) < uint32(int32(uint32(b)>>2)) {
		goto ae
	}
	bl = b
af:
	q = bl
	r = y
	s = g
	goto a
ag:
	b8 = base.B2i32(uint32(b) < 4)
	if b8 == 0 {
		goto n
	}
	bj = 0
	if uint32(b) < 4 {
		goto ah
	}
	bk = bj
ai:
	q = bk
	r = bj
	s = g
	goto a
aj:
	Fn194(m, 4, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn194(m, 4, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	w = b << 2
	if b != 0 {
		goto al
	}
	g = 4
o:
	if uint32(b) < uint32(e) {
		goto am
	}
	n = e
an:
	aQ = n << 2
	if n == 0 {
		goto f
	}
	aR = 0
	if n == 1 {
		af = aR
		a4 = aR
		goto ao
	}
	aS = 0
	x = g
	O = l3
	ac = aS
	aT = aS
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	aW = aU - aV
	*(*int32)(unsafe.Add(a, uint32(x))) = aW - ac
	aX = 4
	aY = x + aX
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(O+aX)))
	a1 = aZ - a0
	a2 = base.B2i32(uint32(aU) < uint32(aV)) | base.B2i32(uint32(aW) < uint32(ac))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a1 - a2
	ad = base.B2i32(uint32(aZ) < uint32(a0)) | base.B2i32(uint32(a1) < uint32(a2))
	a3 = 8
	ae = aT + 2
	if n&-2 != ae {
		x = x + a3
		O = O + a3
		ac = ad
		aT = ae
		goto ap
	}
	if n&1 == 0 {
		goto aq
	}
	af = ad
	a4 = ae
ao:
	a5 = a4 << 2
	a6 = g + a5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l3+a5)))
	a9 = a7 - a8
	*(*int32)(unsafe.Add(a, uint32(a6))) = a9 - af
	if uint32(a7) < uint32(a8) {
		goto g
	}
	if uint32(a9) < uint32(af) {
		goto g
	}
f:
	be = 2
	ag = e<<(uint(be)%32) - n<<(uint(be)%32)
	ah = l3 + aQ
ar:
	if ag == 0 {
		goto as
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if b3 == 0 {
		ag = ag + -4
		ah = ah + 4
		goto ar
	}
p:
	bf = m.G1
	b4 = m.G0
	o = b4 - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bf + 203602
	b5 = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(b5)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = bf + 524844
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn2772(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b1)
	aP = m.G1
	ce = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ce
	b2 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b2
	return
t:
	al = -4
	t = b << 2
at:
	if t == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1+al+t)))
	U = *(*int32)(unsafe.Add(a, uint32(l3+al+t)))
	if T == U {
		t = t + -4
		goto at
	}
	am = base.B2i32(uint32(U) < uint32(T)) - base.B2i32(uint32(T) < uint32(U))
	goto u
w:
	J = m.Env.Malloc(m, u)
	a = m.M
	if J == 0 {
		goto ak
	}
	if u == 0 {
		f = J
		goto j
	}
	base.MemoryCopy(m, J, l3, u)
	f = J
	goto j
x:
	j = e
	goto y
D:
	if e == 0 {
		bt = f
		goto l
	}
	aN = e << 2
	bZ = *(*int32)(unsafe.Add(a, uint32(f+aN+-4)))
	if bZ == 0 {
		goto au
	}
	A = e
	B = e
	C = f
	goto b
e:
	if uint32(e) <= uint32(b) {
		goto k
	}
	aH = 2
	L = f + an
	aI = e<<(uint(aH)%32) - j<<(uint(aH)%32)
av:
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aJ + -1
	if aJ != 0 {
		goto d
	}
	aK = aI + -4
	if aK == 0 {
		goto k
	}
	L = L + 4
	aI = aK
	goto av
B:
	if W == 0 {
		goto d
	}
	goto e
au:
	ab = aN
	l = e
aw:
	if ab == 0 {
		goto V
	}
	aO = ab + -4
	b0 = *(*int32)(unsafe.Add(a, uint32(aO+f)))
	if b0 != 0 {
		goto P
	}
	ab = aO
	l = l + -1
	goto aw
al:
	N = m.Env.Malloc(m, w)
	a = m.M
	if N == 0 {
		goto aj
	}
	if w == 0 {
		g = N
		goto o
	}
	base.MemoryCopy(m, N, l1, w)
	g = N
	goto o
am:
	n = b
	goto an
as:
	bg = 0
	if b != 0 {
		goto ax
	}
	q = 0
	r = bg
	s = g
	goto a
g:
	if uint32(b) <= uint32(e) {
		goto p
	}
	ba = 2
	P = g + aQ
	bb = b<<(uint(ba)%32) - n<<(uint(ba)%32)
ay:
	bc = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bc + -1
	if bc != 0 {
		goto f
	}
	bd = bb + -4
	if bd == 0 {
		goto p
	}
	P = P + 4
	bb = bd
	goto ay
aq:
	if ad == 0 {
		goto f
	}
	goto g
ax:
	bh = b << 2
	b6 = *(*int32)(unsafe.Add(a, uint32(g+bh+-4)))
	if b6 != 0 {
		q = b
		r = b
		s = g
		goto a
	}
	ai = bh
	p = b
az:
	if ai == 0 {
		goto ag
	}
	bi = ai + -4
	b7 = *(*int32)(unsafe.Add(a, uint32(bi+g)))
	if b7 != 0 {
		goto aa
	}
	ai = bi
	p = p + -1
	goto az
ah:
	bk = b
	goto ai
ab:
	y = p
	goto ac
ad:
	if p != 0 {
		goto Z
	}
	goto n
ae:
	bl = 0
	goto af
W:
	bp = e
	goto X
Q:
	z = l
	goto R
S:
	if l != 0 {
		goto O
	}
	goto m
T:
	bq = 0
	goto U
}
func Fn3053(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var u, y, f, h, ag, z, ah, q, cq, ai, aj, ak, r, al, P, Q int32
	var A, am, an, cr, i, cs, g, s, ao, v, R, S, ap, aq, ar, as int32
	var at, T, U, au, av, aw, ct, ax, cu, ay, b, az, aA, V, aB, W int32
	var X, aC, aD, cv, B, aE, C, D, E, cw, aF, aG, d, aH, Y, Z int32
	var aI, aa, aJ, aK, aL, aM, aN, j, aO, ab, cx, aP, e, aQ, cy, aR int32
	var cz, aS, c, aT, ac, w, aU, ad, ae, aV, aW, cA, x, aX, cB, aY int32
	var aZ, n, t, cC, cD, cE, a0, cF, cG, a1, cH, cI, a2, cJ, cK, a3 int32
	var cL, cM, a4, cN, a5, cO, cP, a6, a7, cQ, a8, cR, k, cS, a9, cT int32
	var l, cU int32
	var ba, cV, af, cW, bb, bc, F, bd, cX, be, cY, cZ, c0, c1, bf, bg int64
	var G, bh, bi, H, bj, o, bk, bl, I, bm, bn, bo, bp, J, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var c2, bI, c3, bJ, bK, c4, c5, c6, c7, bL, bM, bN, bO, bP, bQ, bR int64
	var c8, bS, c9, bT, da, db, dc, dd, bU, bV, K, bW, bX, L, bY, p int64
	var bZ, b0, N, b1, b2, b3, b4, O, b5, b6, b7, b8, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, de, cn, df, co, cp, dg int64
	var dh, di, dj int64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = u + 1
	if y == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = f + 1
	ag = int32(uint32(h) >> 3)
	if uint32(f) < 8 {
		goto h
	}
	z = ag * 7
i:
	if uint32(y) <= uint32(int32(uint32(z)>>1)) {
		goto j
	}
	ah = z + 1
	if uint32(ah) < uint32(y) {
		goto k
	}
	q = ah
l:
	if uint32(q) < 15 {
		goto m
	}
	if 536870911 < uint32(q) {
		goto n
	}
	cq = base.I32_div_u_s(q<<3, int32(7))
	r = int32(1) << (uint(32-base.I32_clz(cq+-1)) % 32)
o:
	ba = base.I64_extend_i32_u(r) * 28
	if base.I32_wrap_i64(int64(uint64(ba)>>32)) != 0 {
		goto a
	}
	al = base.I32_wrap_i64(ba)
	if 4294967288 < uint32(al) {
		goto a
	}
	P = (al + 4) & -8
	Q = r + 8
	A = P + Q
	if uint32(A) < uint32(P) {
		goto a
	}
	if 2147483640 < uint32(A) {
		goto a
	}
	am = m.Env.Malloc(m, A)
	a = m.M
	if am != 0 {
		goto p
	}
	Fn2748(m, A, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a9 = m.G1
	cT = m.G0
	l = cT - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a9 + 86859
	cU = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(cU)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = a9 + 523016
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn2772(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a8 = m.G1
	cR = m.G0
	k = cR - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a8 + 86859
	cS = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(cS)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = a8 + 523016
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2772(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return -1
j:
	if h == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = 0
	Y = ag + base.B2i32(h&7 != aH)
	if Y == 1 {
		aM = aH
		goto q
	}
	Z = 0
	aI = Y & 1073741822
r:
	aa = d + Z
	bL = *(*int64)(unsafe.Add(a, uint32(aa)))
	bM = -1
	bN = 7
	bO = 72340172838076673
	bP = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(aa))) = int64(uint64(bL^bM)>>(uint(bN)%64))&bO + (bL | bP)
	aJ = aa + 8
	bQ = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = int64(uint64(bQ^bM)>>(uint(bN)%64))&bO + (bQ | bP)
	aK = Z + 16
	aL = aI + -2
	if aL != 0 {
		Z = aK
		aI = aL
		goto r
	}
	if Y&1 == 0 {
		goto s
	}
	aM = aK
q:
	aN = d + aM
	bR = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(aN))) = int64(uint64(bR^-1)>>7)&72340172838076673 + (bR | 9187201950435737471)
s:
	if uint32(h) < 8 {
		goto t
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d+h))) = c8
e:
	j = 0
u:
	aO = j + 1
	ab = d + j
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cx != 128 {
		goto c
	}
	aP = -28
	e = d + aO*aP
	aQ = d + (0-j)*28
v:
	cy = *(*int32)(unsafe.Add(a, uint32(aQ+aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+-24)))
	bS = 0
	cz = m.G0
	aS = 80
	c = cz - aS
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bS
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bS
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l2 ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l2 ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l1 ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l1 ^ 8317987319222330741
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aR
	aT = c + 8
	Fn3055(m, aT, c+76, 4)
	a = m.M
	Fn3055(m, aT, cy, aR)
	a = m.M
	c9 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	da = int64(*(*uint32)(unsafe.Add(a, uint32(c)+64)))
	db = *(*int64)(unsafe.Add(a, uint32(c)+56))
	dc = *(*int64)(unsafe.Add(a, uint32(c)+32))
	dd = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + aS
	bU = db | da<<56
	bV = dc ^ bU
	K = 16
	bW = bV + dd
	bX = base.I64_rotl(bV, K) ^ bW
	L = 21
	bY = bT + c9
	p = 32
	bZ = bX + base.I64_rotl(bY, p)
	b0 = base.I64_rotl(bX, L) ^ bZ
	N = 13
	b1 = base.I64_rotl(bT, N) ^ bY
	b2 = bW + b1
	b3 = b0 + (base.I64_rotl(b2, p) ^ 255)
	b4 = base.I64_rotl(b0, K) ^ b3
	O = 17
	b5 = b2 ^ base.I64_rotl(b1, O)
	b6 = bZ ^ bU + b5
	b7 = b4 + base.I64_rotl(b6, p)
	b8 = base.I64_rotl(b4, L) ^ b7
	b9 = b6 ^ base.I64_rotl(b5, N)
	ca = b9 + b3
	cb = b8 + base.I64_rotl(ca, p)
	cc = base.I64_rotl(b8, K) ^ cb
	cd = ca ^ base.I64_rotl(b9, O)
	ce = cd + b7
	cf = cc + base.I64_rotl(ce, p)
	cg = base.I64_rotl(cc, L) ^ cf
	ch = base.I64_rotl(cd, N) ^ ce
	ci = ch + cb
	cj = cg + base.I64_rotl(ci, p)
	ck = base.I64_rotl(ch, O) ^ ci
	cl = base.I64_rotl(ck, N) ^ (ck + cf)
	cm = cl + cj
	ac = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(cg, K)^cj, L) ^ base.I64_rotl(cl, O) ^ base.I64_rotl(cm, p) ^ cm)
	w = f & ac
	de = *(*int64)(unsafe.Add(a, uint32(d+w)))
	cn = de & -9187201950435737472
	if cn != 0 {
		cp = cn
		aV = w
		goto w
	}
	aU = w
	ad = 8
x:
	ae = (aU + ad) & f
	df = *(*int64)(unsafe.Add(a, uint32(d+ae)))
	co = df & -9187201950435737472
	if co == 0 {
		aU = ae
		ad = ad + 8
		goto x
	}
	cp = co
	aV = ae
w:
	aW = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(cp)))>>3) + aV) & f
	cA = int32(*(*int8)(unsafe.Add(a, uint32(d+aW))))
	if cA < 0 {
		x = aW
		goto y
	}
	dg = *(*int64)(unsafe.Add(a, uint32(d)))
	x = int32(uint32(base.I32_wrap_i64(base.I64_ctz(dg&-9187201950435737472))) >> 3)
y:
	if uint32((x-w^(j-w))&f) < 8 {
		goto f
	}
	aX = d + x
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	aY = int32(uint32(ac) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(d+(x+-8)&f+8))) = uint8(aY)
	aZ = -28
	n = d + x*aZ
	t = n + aZ
	if cB == 255 {
		goto z
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	*(*int32)(unsafe.Add(a, uint32(t))) = cC
	cE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = n + -24
	cF = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(a0))) = cE
	cG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = n + -20
	cH = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(a1))) = cG
	cI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = n + -16
	cJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(a2))) = cI
	cK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = n + -12
	cL = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cL
	*(*int32)(unsafe.Add(a, uint32(a3))) = cK
	cM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a4 = n + -8
	cN = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cN
	*(*int32)(unsafe.Add(a, uint32(a4))) = cM
	a5 = n + -4
	cO = *(*int32)(unsafe.Add(a, uint32(a5)))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cP
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cO
	goto v
h:
	z = f
	goto i
p:
	g = am + P
	if Q == 0 {
		goto A
	}
	base.MemoryFill(m, g, int32(255), Q)
A:
	s = r + -1
	if uint32(r) < 9 {
		goto B
	}
	ao = int32(uint32(r)>>3) * 7
C:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		goto D
	}
	cV = *(*int64)(unsafe.Add(a, uint32(v)))
	R = 0
	S = v
	af = (cV ^ -1) & -9187201950435737472
	ap = u
E:
	if af != 0 {
		U = R
		au = S
		F = af
		goto F
	}
	aq = R
	ar = S
G:
	as = 8
	at = aq + as
	T = ar + as
	cW = *(*int64)(unsafe.Add(a, uint32(T)))
	bb = -9187201950435737472
	bc = cW & bb
	if bc == bb {
		aq = at
		ar = T
		goto G
	}
	U = at
	au = T
	F = bc ^ -9187201950435737472
F:
	av = int32(uint32(base.I32_wrap_i64(base.I64_ctz(F)))>>3) + U
	aw = v + (0-av)*28
	ct = *(*int32)(unsafe.Add(a, uint32(aw+-28)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+-24)))
	bd = 0
	cu = m.G0
	ay = 80
	b = cu - ay
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l2 ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l2 ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l1 ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l1 ^ 8317987319222330741
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	az = b + 8
	Fn3055(m, az, b+76, 4)
	a = m.M
	Fn3055(m, az, ct, ax)
	a = m.M
	cX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	be = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+64)))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + ay
	bf = cZ | cY<<56
	bg = c0 ^ bf
	G = 16
	bh = bg + c1
	bi = base.I64_rotl(bg, G) ^ bh
	H = 21
	bj = be + cX
	o = 32
	bk = bi + base.I64_rotl(bj, o)
	bl = base.I64_rotl(bi, H) ^ bk
	I = 13
	bm = base.I64_rotl(be, I) ^ bj
	bn = bh + bm
	bo = bl + (base.I64_rotl(bn, o) ^ 255)
	bp = base.I64_rotl(bl, G) ^ bo
	J = 17
	bq = bn ^ base.I64_rotl(bm, J)
	br = bk ^ bf + bq
	bs = bp + base.I64_rotl(br, o)
	bt = base.I64_rotl(bp, H) ^ bs
	bu = br ^ base.I64_rotl(bq, I)
	bv = bu + bo
	bw = bt + base.I64_rotl(bv, o)
	bx = base.I64_rotl(bt, G) ^ bw
	by = bv ^ base.I64_rotl(bu, J)
	bz = by + bs
	bA = bx + base.I64_rotl(bz, o)
	bB = base.I64_rotl(bx, H) ^ bA
	bC = base.I64_rotl(by, I) ^ bz
	bD = bC + bw
	bE = bB + base.I64_rotl(bD, o)
	bF = base.I64_rotl(bC, J) ^ bD
	bG = base.I64_rotl(bF, I) ^ (bF + bA)
	bH = bG + bE
	aA = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(bB, G)^bE, H) ^ base.I64_rotl(bG, J) ^ base.I64_rotl(bH, o) ^ bH)
	V = s & aA
	c2 = *(*int64)(unsafe.Add(a, uint32(g+V)))
	bI = c2 & -9187201950435737472
	if bI != 0 {
		aC = V
		bK = bI
		goto H
	}
	aB = V
	W = 8
I:
	X = (aB + W) & s
	c3 = *(*int64)(unsafe.Add(a, uint32(g+X)))
	bJ = c3 & -9187201950435737472
	if bJ == 0 {
		aB = X
		W = W + 8
		goto I
	}
	aC = X
	bK = bJ
H:
	aD = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bK)))>>3) + aC) & s
	cv = int32(*(*int8)(unsafe.Add(a, uint32(g+aD))))
	if cv < 0 {
		B = aD
		goto J
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(g)))
	B = int32(uint32(base.I32_wrap_i64(base.I64_ctz(c4&-9187201950435737472))) >> 3)
J:
	aE = int32(uint32(aA) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(g+B))) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(g+(B+-8)&s+8))) = uint8(aE)
	C = -28
	D = g + B*C + C
	E = v + av*C + C
	cw = *(*int32)(unsafe.Add(a, uint32(E)+24))
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = cw
	c5 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(D))) = c7
	aF = ap + -1
	if aF != 0 {
		R = U
		S = au
		af = (F + -1) & F
		ap = aF
		goto E
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ao - u
	if f == 0 {
		goto b
	}
	aG = (h*28 + 4) & -8
	if f+aG == -9 {
		goto b
	}
	m.Env.Free(m, v-aG)
	a = m.M
	return -1
n:
	an = m.G1
	cr = m.G0
	i = cr - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = an + 86859
	cs = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(cs)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = an + 523016
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2772(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ai = 4
	aj = 8
	if uint32(q) < uint32(ai) {
		goto K
	}
	ak = q&aj + aj
L:
	r = ak
	goto o
k:
	q = y
	goto l
K:
	ak = ai
	goto L
B:
	ao = s
	goto C
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z - u
	goto b
t:
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, d+8, d, h)
	goto e
c:
	if j != f {
		j = aO
		goto u
	}
	goto d
z:
	a7 = 255
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(d+(j+-8)&f+8))) = uint8(a7)
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = cQ
	dh = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(t))) = dj
	goto c
f:
	a6 = int32(uint32(ac) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(d+(j+-8)&f+8))) = uint8(a6)
	goto c
	goto f
}
func Fn3329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, aq, b, ar, as, s, at, E, r, c, d, n, F, au, av, t int32
	var G, u, H, I, J, K, L, N, v, e, aw, o, ax, p, O, q int32
	var ay, P, az, w, Q, aA, x, y, z, R, S, aB, f, aC, aD, aE int32
	var aF, aG, aH, aI, T, A, aJ, aK, U, aL, g, aM, aN, V, W, X int32
	var Y, aO, Z, B, aP, aQ, aa, aR, h, aS, aT, aU, aV, ab, ac, ad int32
	var aW, i, aX, ae, af, aY, j, aZ, a0, a1, ag, a2, a3, ah, a4, a5 int32
	var C, ai, a6, k, a7, aj, ak, al, a8, l, a9 int32
	var ba, bb, am, an, bc, bd, be, bf, ao, ap int64
	D = 0
	aq = m.G0
	b = aq - 96
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ar != 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+2368))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+2372))
	at = *(*int32)(unsafe.Add(a, uint32(s)+8))
	E = as + (at+-1)&-8 + 8
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	F = *(*int32)(unsafe.Add(a, uint32(s)+20))
	m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+40, E, r, c, d, n)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if au != 1 {
		x = s
		y = D
		z = D
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2388)))
	if av&1 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	if uint32(c) < uint32(t) {
		goto b
	}
	if uint32(t+1) < uint32(d) {
		goto b
	}
	G = m.G1
	Fn217(m, G+211340, 81, G+531256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aj = m.G2
	ak = 32
	ap = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(aj+ak)<<(uint(ap)%64) | base.I64_extend_i32_u(b+68)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(aj+358)<<(uint(ap)%64) | base.I64_extend_i32_u(b+80)
	al = m.G1
	a8 = m.G0
	l = a8 - ak
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = al + 1606
	a9 = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = al + 526796
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn2772(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	if uint32(c) < uint32(C) {
		goto b
	}
	if uint32(C+1) < uint32(d) {
		goto b
	}
	ai = m.G1
	a6 = m.G0
	k = a6 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ai + 208285
	a7 = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ai + 531224
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2772(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 96
	return
d:
	Fn3334(m, l0, l1, l2, l3)
	a = m.M
	goto a
k:
	a4 = m.G1
	a5 = m.G1
	Fn296(m, a5+76355, 43, a4+531272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ah = m.G1
	Fn217(m, ah+211340, 81, ah+528984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a2 = m.G1
	a3 = m.G1
	Fn296(m, a3+76355, 43, a2+531272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ag = m.G1
	Fn217(m, ag+211340, 81, ag+528984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a0 = m.G1
	a1 = m.G1
	Fn296(m, a1+76355, 43, a0+531192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	af = m.G1
	aY = m.G0
	j = aY - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = af + 208285
	aZ = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = af + 531176
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2772(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ae = m.G1
	Fn217(m, ae+211340, 81, ae+531208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	ab = m.G2
	ac = 32
	ao = 32
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(ab+ac)<<(uint(ao)%64) | base.I64_extend_i32_u(b+76)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(ab+358)<<(uint(ao)%64) | base.I64_extend_i32_u(b+68)
	ad = m.G1
	aW = m.G0
	i = aW - ac
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad + 1606
	aX = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ad + 526796
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2772(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aU = m.G1
	aV = m.G1
	Fn296(m, aV+76355, 43, aU+531240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if I&1 != 0 {
		goto l
	}
	if am^2|an == 0 {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if aO == 2 {
		goto k
	}
	Fn3332(m, b+40, l1, H, l3)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Z != 2 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if uint32(aP) < 2 {
		goto u
	}
	aQ = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(aQ+369)<<32 | base.I64_extend_i32_u(b+80)
	aa = m.G1
	aR = m.G0
	h = aR - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa + 3000
	aS = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aa + 534108
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2772(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if p&1 != 0 {
		goto d
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	goto a
w:
	V = 1
	W = R
	X = q
	Y = p
	goto g
h:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if aH == 1 {
		goto n
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bc^2|bd == 0 {
		goto x
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if aI == 2 {
		goto m
	}
	Fn3332(m, b+40, l1, l2+216, l3)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if T != 2 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if uint32(aJ) < 2 {
		goto z
	}
	aK = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(aK+369)<<32 | base.I64_extend_i32_u(b+80)
	U = m.G1
	aL = m.G0
	g = aL - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = U + 3000
	aM = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = U + 534108
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2772(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aF = m.G1
	aG = m.G1
	Fn296(m, aG+76355, 43, aF+531160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aD = m.G1
	aE = m.G1
	Fn296(m, aE+76355, 43, aD+531144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if uint32(q) <= uint32(R) {
		goto w
	}
	S = m.G1
	aB = m.G0
	f = aB - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S + 206688
	aC = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = S + 527552
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2772(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = 0
	W = x
	X = y
	Y = z
	goto g
i:
	u = l1 + 1712
	ba = *(*int64)(unsafe.Add(a, uint32(u)))
	bb = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if ba^2|bb == 0 {
		goto j
	}
	H = l2 + 216
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	K = 0
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	L = K
	N = d
	v = K
D:
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(e) < uint32(v) {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	if uint32(c) < uint32(e) {
		goto b
	}
	o = e + 1
	if uint32(o) < uint32(d) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+200))
	if ax == 2 {
		goto r
	}
	Fn3330(m, b+40, u, l2+24, b+8, L)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O == 2 {
		goto v
	}
	if O != 1 {
		w = N
		Q = v
		goto E
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	if uint32(c) < uint32(n) {
		goto e
	}
	if uint32(n+1) < uint32(q) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	if I&1 != 0 {
		goto q
	}
	if am^2|an == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if ay == 2 {
		goto o
	}
	Fn3331(m, b+80, l1, H, b+40)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 2 {
		goto d
	}
	if P != 1 {
		goto C
	}
	if e == -1 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+84))
	w = o
	Q = az
E:
	if uint32(n) <= uint32(w) {
		x = e
		y = w
		z = p
		goto c
	}
	if e == -1 {
		goto A
	}
	m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+40, E, r, c, o, n)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aA != 0 {
		L = aw
		N = o
		v = Q
		goto D
	}
	x = e
	y = o
	z = p
	goto c
y:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	be = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	goto a
z:
	m.Env.Free(m, A)
	a = m.M
	Fn3334(m, l0, l1, l2, l3)
	a = m.M
	goto a
x:
	Fn3334(m, l0, l1, l2, l3)
	a = m.M
	goto a
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	goto a
u:
	m.Env.Free(m, B)
	a = m.M
	Fn3334(m, l0, l1, l2, l3)
	a = m.M
	goto a
s:
	Fn3334(m, l0, l1, l2, l3)
	a = m.M
	goto a
}
func Fn3553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, b, e, n, o, p, q, S, T, U, V, W, X, Y, r, s int32
	var t, f, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, u, l, ak int32
	var al, am, an, ao, v, w, ap, aq, x, y, z, g, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, A, aC, aD, aE, aF, aG, aH, aI, B int32
	var C, D, h, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, E, aU int32
	var aV, aW, aX, aY, aZ, a0, F, G, H, i, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, I, bc, bd, be, bf, J, bg, bh, bi, K, d int32
	var bj, j, L, bk, N, O, P, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, Q, bD, bE, bF, bG, bH, k int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, c int32
	var b3 int64
	R = m.G0
	b = R - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n < 0 {
		goto b
	}
	o = 4
c:
	switch o {
	default:
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	}
	p = 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e + p
	q = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, q+209438, 15)
	a = m.M
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	X = m.G2
	Y = Fn302(m, b+16, q+210768, 3, b+p, X+403)
	a = m.M
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	t = r | s
	if r != 1 {
		c = t
		goto a
	}
	if s&1 != 0 {
		c = t
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if Z&128 != 0 {
		goto h
	}
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+75474, 2)
	a = m.M
	c = ae
a:
	m.G0 = b + 32
	return c & 1
g:
	I = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	bf = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, bc, I+210829, 9)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	bg = m.G2
	bh = Fn302(m, b+8, I+210784, 7, e+12, bg+404)
	a = m.M
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if bi == J {
		goto i
	}
	c = 1
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e + 4
	E = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, aU, E+210811, 18)
	a = m.M
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	aZ = m.G2
	a0 = Fn302(m, b+16, E+210784, 7, b+8, aZ+405)
	a = m.M
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	H = F | G
	if F != 1 {
		c = H
		goto a
	}
	if G&1 != 0 {
		c = H
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if a1&128 != 0 {
		goto j
	}
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a6 = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, a3, a2+75474, 2)
	a = m.M
	c = a6
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e + 4
	A = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, aC, A+210798, 13)
	a = m.M
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	aH = m.G2
	aI = Fn302(m, b+16, A+210784, 7, b+8, aH+405)
	a = m.M
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	D = B | C
	if B != 1 {
		c = D
		goto a
	}
	if C&1 != 0 {
		c = D
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if aJ&128 != 0 {
		goto k
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, aL, aK+75474, 2)
	a = m.M
	c = aO
	goto a
d:
	u = 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e + u
	l = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, ak, l+210771, 13)
	a = m.M
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	v = 7
	w = m.G2
	ap = Fn302(m, b+16, l+210784, v, e+4, w+404)
	a = m.M
	aq = Fn302(m, ap, l+210791, v, b+u, w+113)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	z = x | y
	if x != 1 {
		c = z
		goto a
	}
	if y&1 != 0 {
		c = z
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if ar&128 != 0 {
		goto l
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, as+75474, 2)
	a = m.M
	c = aw
	goto a
b:
	o = n ^ -2147483648
	goto c
h:
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, af+208778, 1)
	a = m.M
	c = aj
	goto a
l:
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, ay, ax+208778, 1)
	a = m.M
	c = aB
	goto a
k:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, aQ, aP+208778, 1)
	a = m.M
	c = aT
	goto a
j:
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	bb = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, a8, a7+208778, 1)
	a = m.M
	c = bb
	goto a
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	d = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if bj&128 != 0 {
		goto m
	}
	j = 1
	L = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	N = K & j
	if N != 0 {
		goto n
	}
	O = L + 75293
o:
	if N != 0 {
		goto p
	}
	P = 3
q:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, bk, O, P)
	a = m.M
	if bn != 0 {
		c = j
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	bs = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, bp, bo+480022, 4)
	a = m.M
	if bs != 0 {
		c = j
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, bu, bt+209496, 2)
	a = m.M
	if bx != 0 {
		c = j
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bC = Fn786(m, by, bz, bA, bB)
	a = m.M
	if bC != 0 {
		c = j
		goto a
	}
r:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if bS&128 != 0 {
		goto s
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bX = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, bU, bT+75474, 2)
	a = m.M
	c = bX
	goto a
m:
	Q = 1
	if K&Q != 0 {
		goto t
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bH = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, bE, bD+75296, 3)
	a = m.M
	if bH != 0 {
		c = Q
		goto a
	}
t:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(k)
	b3 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b3
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	bJ = Fn840(m, b+16, bI+480022, 4)
	a = m.M
	if bJ != 0 {
		c = k
		goto a
	}
	bK = m.G1
	bL = Fn840(m, b+16, bK+209496, 2)
	a = m.M
	if bL != 0 {
		c = k
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bP = Fn786(m, bN, bO, b+16, bM+521948)
	a = m.M
	if bP != 0 {
		c = k
		goto a
	}
	bQ = m.G1
	bR = Fn840(m, b+16, bQ+75299, 2)
	a = m.M
	if bR == 0 {
		goto r
	}
	c = 1
	goto a
n:
	O = L + 208740
	goto o
p:
	P = 2
	goto q
s:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	b2 = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, bZ, bY+208778, 1)
	a = m.M
	c = b2
	goto a
}
func Fn3692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bm, V, e, r, C, s, t, f, W, X, Y, Z, aa, bn, D, g int32
	var E, ab, ac, ad, ae, bo, F, af, ag, ah, bp, ai, h, aj, ak, al int32
	var am, an, bq, ao, i, G, ap, aq, ar, as, br, H, at, au, av, bs int32
	var aw, I, ax, ay, u, az, aA, bt, bu, aB, aC, aD, c, aE, bv, bw int32
	var aF, bx, by, aG, bz, bA, aH, bB, bC, aI, J, aJ, aK, aL, aM, v int32
	var aN, aO, bD, bE, aP, aQ, aR, d, aS, bF, bG, aT, bH, bI, aU, bJ int32
	var bK, aV, bL, bM, aW, l, n, w, bN, aX, x, aY, bO, bP, aZ, a0 int32
	var a1, b, o, j, K, y, a2, bQ, bR, a3, L, a4, a5, z, a6, bS int32
	var bT, a7, A, a8, bU, k, N, a9, O, ba, bV, bb, P, Q, bW, bX int32
	var bY, bZ, b0, R, bc, S, b1, p, T, q, bd, be, b2, bf, U, bg int32
	var bh, bi, B, bj, b3, b4, bk, b5, b6, b7, b8, bl int32
	var b9, ca int64
	bm = m.G0
	V = bm - 16
	m.G0 = V
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if C == -1 {
		a0 = e
		a1 = r
		goto e
	}
	if r == -1 {
		b = e
		o = r
		j = C
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(e+s) <= uint32(l1) {
		b = e
		o = r
		j = C
		goto a
	}
	t = s << 4
	if l2&1 == 0 {
		goto l
	}
	if s == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	W = t + -16
	if W&16 != 0 {
		D = f
		goto g
	}
	X = f + 16
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(Y) < 5 {
		D = X
		goto g
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aa+Y+-4)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bn
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	D = X
g:
	if W == 0 {
		goto f
	}
	g = D
m:
	E = g + 8
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(ab) < 5 {
		goto n
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = ac
	*(*uint8)(unsafe.Add(a, uint32(g+12))) = uint8(ac)
	ad = 4
	ae = *(*int32)(unsafe.Add(a, uint32(g+ad)))
	bo = *(*int32)(unsafe.Add(a, uint32(ae+ab+-4)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bo
	*(*int32)(unsafe.Add(a, uint32(E))) = ad
n:
	F = g + 24
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(af) < 5 {
		goto o
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = ag
	*(*uint8)(unsafe.Add(a, uint32(g+28))) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(g+20)))
	bp = *(*int32)(unsafe.Add(a, uint32(ah+af+-4)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bp
	*(*int32)(unsafe.Add(a, uint32(F))) = 4
o:
	ai = g + 32
	if ai != f+t {
		g = ai
		goto m
	}
f:
	if e == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aj = e << 4
	ak = aj + -16
	if ak&16 != 0 {
		ao = h
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(al) < 5 {
		goto q
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = am
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(an+al+-4)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bq
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
q:
	if ak == 0 {
		goto b
	}
	ao = h + 16
p:
	i = ao
r:
	G = i + 8
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(ap) < 5 {
		goto s
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = aq
	*(*uint8)(unsafe.Add(a, uint32(i+12))) = uint8(aq)
	ar = 4
	as = *(*int32)(unsafe.Add(a, uint32(i+ar)))
	br = *(*int32)(unsafe.Add(a, uint32(as+ap+-4)))
	*(*int32)(unsafe.Add(a, uint32(as))) = br
	*(*int32)(unsafe.Add(a, uint32(G))) = ar
s:
	H = i + 24
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(at) < 5 {
		goto t
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	*(*uint8)(unsafe.Add(a, uint32(i+28))) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(i+20)))
	bs = *(*int32)(unsafe.Add(a, uint32(av+at+-4)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bs
	*(*int32)(unsafe.Add(a, uint32(H))) = 4
t:
	aw = i + 32
	if aw != h+aj {
		i = aw
		goto r
	}
b:
	Fn3237(m, l3)
	a = m.M
	Fn3237(m, l4)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if w == -1 {
		a0 = l
		a1 = n
		goto e
	}
	if n == -1 {
		b = l
		o = n
		j = w
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(bN+l) <= uint32(l1) {
		b = l
		o = n
		j = w
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if l == 0 {
		goto u
	}
	x = aX
	aY = l
v:
	bO = *(*int32)(unsafe.Add(a, uint32(x)))
	if bO == 0 {
		goto w
	}
	bP = *(*int32)(unsafe.Add(a, uint32(x+4)))
	m.Env.Free(m, bP)
	a = m.M
w:
	aZ = aY + -1
	if aZ != 0 {
		x = x + 16
		aY = aZ
		goto v
	}
u:
	if n == 0 {
		goto x
	}
	m.Env.Free(m, aX)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	L = w
y:
	if L == -1 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 == 0 {
		goto z
	}
	z = a4
	a6 = a5
A:
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	if bS == 0 {
		goto B
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z+4)))
	m.Env.Free(m, bT)
	a = m.M
B:
	a7 = a6 + -1
	if a7 != 0 {
		z = z + 16
		a6 = a7
		goto A
	}
z:
	if L == 0 {
		goto h
	}
	m.Env.Free(m, a4)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
c:
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b8
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ca
	m.G0 = V + 16
	return
C:
	bl = m.G1
	Fn217(m, bl+211091, 137, bl+534620)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(b) <= uint32(j-A) {
		goto E
	}
	a8 = 16
	bU = m.G0
	k = bU - a8
	m.G0 = k
	N = b + A
	if uint32(b) <= uint32(N) {
		goto F
	}
	a9 = 0
	Fn257(m, a9, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if o == -1 {
		L = j
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if j != -1 {
		goto D
	}
	if b == 0 {
		goto c
	}
	y = K
	a2 = b
G:
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if bQ == 0 {
		goto H
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y+4)))
	m.Env.Free(m, bR)
	a = m.M
H:
	a3 = a2 + -1
	if a3 != 0 {
		y = y + 16
		a2 = a3
		goto G
	}
	goto c
e:
	b = a0
	o = a1
	j = -1
	goto a
l:
	if s == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ax = t + -16
	ay = (int32(uint32(ax)>>4) + 1) & 3
	if ay == 0 {
		aD = I
		goto I
	}
	u = I
	az = ay << 4
J:
	aA = u + 8
	bt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(bt) < 5 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = 4
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(u+12))) = uint8(bu)
K:
	aB = u + 16
	aC = az + -16
	if aC != 0 {
		u = aB
		az = aC
		goto J
	}
	aD = aB
I:
	if uint32(ax) < 48 {
		goto i
	}
	c = aD
L:
	aE = c + 8
	bv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(bv) < 5 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = 4
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(c+12))) = uint8(bw)
M:
	aF = c + 24
	bx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(bx) < 5 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 4
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(c+28))) = uint8(by)
N:
	aG = c + 40
	bz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(bz) < 5 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = 4
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(c+44))) = uint8(bA)
O:
	aH = c + 56
	bB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(bB) < 5 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = 4
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(c+60))) = uint8(bC)
P:
	aI = c + 64
	if aI != I+t {
		c = aI
		goto L
	}
i:
	if e == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aJ = 4
	aK = e << (uint(aJ) % 32)
	aL = aK + -16
	aM = (int32(uint32(aL)>>(uint(aJ)%32)) + 1) & 3
	if aM == 0 {
		aR = J
		goto Q
	}
	v = J
	aN = aM << 4
R:
	aO = v + 8
	bD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if uint32(bD) < 5 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 4
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(v+12))) = uint8(bE)
S:
	aP = v + 16
	aQ = aN + -16
	if aQ != 0 {
		v = aP
		aN = aQ
		goto R
	}
	aR = aP
Q:
	if uint32(aL) < 48 {
		goto b
	}
	d = aR
T:
	aS = d + 8
	bF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(bF) < 5 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = 4
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(d+12))) = uint8(bG)
U:
	aT = d + 24
	bH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(bH) < 5 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = 4
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(d+28))) = uint8(bI)
V:
	aU = d + 40
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if uint32(bJ) < 5 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = 4
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(d+44))) = uint8(bK)
W:
	aV = d + 56
	bL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(bL) < 5 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 4
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(d+60))) = uint8(bM)
X:
	aW = d + 64
	if aW != J+aK {
		d = aW
		goto T
	}
	goto b
d:
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b5 == -1 {
		goto c
	}
	Fn3237(m, l3)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b6 == -1 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(l1) < uint32(b7) {
		goto C
	}
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = T
	if K+S == q+16 {
		goto d
	}
	B = q + 20
	bj = int32(uint32(S-p+-16) >> 4)
Z:
	b3 = *(*int32)(unsafe.Add(a, uint32(B+-4)))
	if b3 == 0 {
		goto aa
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(B)))
	m.Env.Free(m, b4)
	a = m.M
aa:
	bk = bj + -1
	if bk != 0 {
		B = B + 16
		bj = bk
		goto Z
	}
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bi
	goto d
k:
	bc = 4
	S = b << (uint(bc) % 32)
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	p = 0
	T = R
ab:
	q = K + p
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if bd == -1 {
		goto Y
	}
	be = 12
	b2 = *(*int32)(unsafe.Add(a, uint32(q+be)))
	bf = 4
	b9 = *(*int64)(unsafe.Add(a, uint32(q+bf)))
	U = b1 + R<<(uint(bc)%32) + p
	*(*int32)(unsafe.Add(a, uint32(U))) = bd
	*(*int64)(unsafe.Add(a, uint32(U+bf))) = b9
	*(*int32)(unsafe.Add(a, uint32(U+be))) = b2
	bg = T + 1
	bh = p + 16
	if S != bh {
		p = bh
		T = bg
		goto ab
	}
	bi = bg
	goto j
E:
	if b == 0 {
		bi = A
		goto j
	}
	R = A
	goto k
ac:
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	R = b0
	goto k
F:
	O = 4
	ba = *(*int32)(unsafe.Add(a, uint32(l3)))
	bV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bb = ba << 1
	if uint32(N) < uint32(bb) {
		goto ad
	}
	P = N
ae:
	if uint32(P) < uint32(O) {
		goto af
	}
	Q = P
ag:
	Fn3691(m, k+O, ba, bV, Q, 4, a8)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bW != 1 {
		goto ah
	}
	bX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, bX, bY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	P = bb
	goto ae
af:
	Q = O
	goto ag
ah:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = Q
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bZ
	m.G0 = k + 16
	goto ac
}
func Fn3730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, d, e, s, B, C, D, E, o, t, F, u, v, G, H int32
	var I, i, p, J, K, w, L, N, O, P, q, x, Q, y, z, R int32
	var S, T, j, r, U, V, W, g, f, k, h, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, l, av, aw, ax, ay, az, aA, aB, aC, aD, aE, n, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, c, aR, aS, aT, aU int32
	A = m.G0
	b = A - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e+-9) < 5 {
		goto b
	}
	if e == 32 {
		goto b
	}
	if uint32(e) < 133 {
		goto h
	}
	s = int32(uint32(e) >> 8)
	switch s + -22 {
	case 0:
		goto i
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto d
	case 10:
		goto j
	case 26:
		goto k
	default:
	}
	if s != 0 {
		goto d
	}
	D = m.G1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+462338+e&255))))
	if E&1 != 0 {
		goto b
	}
d:
	if uint32(e+-127) < 33 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if uint32(e) < 128 {
		goto l
	}
	o = e&63 | -128
	t = int32(uint32(e) >> 6)
	if 2048 <= uint32(e) {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(o)
	F = t | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(F)
	i = 2
f:
	p = m.Env.Malloc(m, i)
	a = m.M
	if p == 0 {
		goto n
	}
	if i == 0 {
		goto o
	}
	base.MemoryCopy(m, p, b+32, i)
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
p:
	if uint32(d+-9) < 5 {
		goto c
	}
	if d == 32 {
		goto c
	}
	if uint32(d) < 133 {
		goto q
	}
	w = int32(uint32(d) >> 8)
	switch w + -22 {
	case 0:
		goto r
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto e
	case 10:
		goto s
	case 26:
		goto t
	default:
	}
	if w != 0 {
		goto e
	}
	O = m.G1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+462338+d&255))))
	if P&1 != 0 {
		goto c
	}
e:
	if uint32(d+-127) < 33 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if uint32(d) < 128 {
		goto u
	}
	q = d&63 | -128
	x = int32(uint32(d) >> 6)
	if 2048 <= uint32(d) {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(q)
	Q = x | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(Q)
	j = 2
g:
	r = m.Env.Malloc(m, j)
	a = m.M
	if r == 0 {
		goto w
	}
	if j == 0 {
		goto x
	}
	base.MemoryCopy(m, r, b+32, j)
x:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
y:
	W = m.G1
	g = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(k)+12))
	X = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, W+462120, 17)
	a = m.M
	if X != 0 {
		c = g
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if Y&128 != 0 {
		goto z
	}
	Z = m.G1
	aa = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, Z+75293, 3)
	a = m.M
	if aa != 0 {
		c = g
		goto a
	}
	ab = m.G1
	ac = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, ab+212268, 5)
	a = m.M
	if ac != 0 {
		c = g
		goto a
	}
	ad = m.G1
	ae = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, ad+209496, 2)
	a = m.M
	if ae != 0 {
		c = g
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = Fn786(m, af, ag, f, k)
	a = m.M
	if ah != 0 {
		c = g
		goto a
	}
	ai = m.G1
	aj = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, ai+208740, 2)
	a = m.M
	if aj != 0 {
		c = g
		goto a
	}
	ak = m.G1
	al = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, ak+212273, 3)
	a = m.M
	if al != 0 {
		c = g
		goto a
	}
	am = m.G1
	an = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, am+209496, 2)
	a = m.M
	if an != 0 {
		c = g
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = Fn786(m, ao, ap, f, k)
	a = m.M
	if aq != 0 {
		c = g
		goto a
	}
	ar = m.G1
	as = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, ar+75474, 2)
	a = m.M
	c = as
a:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aR == 0 {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.Env.Free(m, aS)
	a = m.M
A:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aT == 0 {
		goto B
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.Env.Free(m, aU)
	a = m.M
B:
	m.G0 = b + 48
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	J = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(J+362)<<32 | base.I64_extend_i32_u(b+16)
	K = m.G1
	Fn214(m, b+4, K+311, b+32)
	a = m.M
	goto p
h:
	if 31 < uint32(e) {
		goto d
	}
	goto b
j:
	B = m.G1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+462338+e&255))))
	if C&2 != 0 {
		goto b
	}
	goto d
k:
	if e == 12288 {
		goto b
	}
	goto d
i:
	if e == 5760 {
		goto b
	}
	goto d
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(e)
	i = 1
	goto f
m:
	u = int32(uint32(e) >> 12)
	v = t&63 | -128
	if !(65535 < uint32(e)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(o)
		*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(v)
		G = u | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(G)
		i = 3
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(v)
	H = u&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(H)
	I = int32(uint32(e)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(I)
	i = 4
	goto f
n:
	Fn194(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	U = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(U+362)<<32 | base.I64_extend_i32_u(b+28)
	V = m.G1
	Fn214(m, b+16, V+311, b+32)
	a = m.M
	goto y
q:
	if 31 < uint32(d) {
		goto e
	}
	goto c
s:
	L = m.G1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+462338+d&255))))
	if N&2 != 0 {
		goto c
	}
	goto e
t:
	if d == 12288 {
		goto c
	}
	goto e
r:
	if d == 5760 {
		goto c
	}
	goto e
u:
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(d)
	j = 1
	goto g
v:
	y = int32(uint32(d) >> 12)
	z = x&63 | -128
	if !(65535 < uint32(d)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(q)
		*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(z)
		R = y | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(R)
		j = 3
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(z)
	S = y&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(S)
	T = int32(uint32(d)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(T)
	j = 4
	goto g
w:
	Fn194(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	at = m.G1
	au = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, at+75296, 3)
	a = m.M
	if au != 0 {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(l)
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
	aw = Fn840(m, b+32, av+212268, 5)
	a = m.M
	if aw != 0 {
		c = l
		goto a
	}
	ax = m.G1
	ay = Fn840(m, b+32, ax+209496, 2)
	a = m.M
	if ay != 0 {
		c = l
		goto a
	}
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aC = Fn786(m, aA, aB, b+32, az+521948)
	a = m.M
	if aC != 0 {
		c = l
		goto a
	}
	aD = m.G1
	aE = Fn840(m, b+32, aD+75299, 2)
	a = m.M
	if aE != 0 {
		c = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(n)
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
	aG = Fn840(m, b+32, aF+212273, 3)
	a = m.M
	if aG != 0 {
		c = n
		goto a
	}
	aH = m.G1
	aI = Fn840(m, b+32, aH+209496, 2)
	a = m.M
	if aI != 0 {
		c = n
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aM = Fn786(m, aK, aL, b+32, aJ+521948)
	a = m.M
	if aM != 0 {
		c = n
		goto a
	}
	aN = m.G1
	aO = Fn840(m, b+32, aN+75299, 2)
	a = m.M
	if aO != 0 {
		c = 1
		goto a
	}
	aP = m.G1
	aQ = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, aP+208778, 1)
	a = m.M
	c = aQ
	goto a
}
func Fn3914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bq, A, br, p, c, v, d, w, B, bs, ap, W, bt, aq, bu, j int32
	var C, ar, bv, bw, bx, by, n, H, bz, q, X, as, at, bA, au, av int32
	var Y, Z, bB, bC, bD, bE, I, D, bF, bG, aw, bH, bI, ax, bJ, bK int32
	var J, K, ay, az, aA, bL, aB, aa, x, aC, bM, bN, ab, e, f, ac int32
	var i, aD, b, bO, bP, L, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, aE, b3, b4, b5, b6, aF, o, b7, b8, N, b9, r, ad int32
	var aG, aH, ca, aI, aJ, ae, af, cb, cc, cd, ce, cf, aK, cg, ch, aL int32
	var g, O, aM, ci, ag, h, aN, ah, aO, aP, P, aQ, ai, aj, aR, aS int32
	var cj, aT, s, aU, aV, aW, ck, aX, cl, aY, aZ, E, a0, cm, cn, co int32
	var a1, a2, a3, cp, y, F, cq, ak, a4, a5, a6, a7, a8, cr, al, cs int32
	var a9, ba, bb, bc, ct, bd, Q, be, R, bf, k, cu, G, z, S, cv int32
	var bg, bh, bi, cw, T, cx, U, cy, cz, cA, bj, t, cB, cC, cD, V int32
	var cE, u, am, bk, bl, cF, bm, bn, an, ao, cG, cH, cI, cJ, cK, cL int32
	var bo, bp, l int32
	bq = m.G0
	A = bq - 16
	m.G0 = A
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l3
	c = br
z:
	if p != l4 {
		goto A
	}
	ay = p
	az = p
	aA = 0
B:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	Fn3928(m, l1, ay, aA, 0, bL, 2)
	a = m.M
	aB = az
C:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(x) < uint32(c) {
		goto D
	}
	aC = 0
	if c == aC {
		goto d
	}
	if c == x {
		goto d
	}
	bM = int32(*(*int8)(unsafe.Add(a, uint32(aa+c))))
	if -65 < bM {
		goto d
	}
D:
	bN = m.G1
	Fn2785(m, aa, x, c, x, bN+596264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = A + 16
	return
m:
	b = i + f
	switch f ^ -1 + aD {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
		l = e
	case 5:
		goto J
	}
b:
	if ac != 0 {
		p = ab
		c = l
		goto z
	}
K:
	goto E
A:
	v = p
	d = p
	w = l4 - p
L:
	B = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if B <= -1 {
		goto M
	}
	j = d + 1
	C = B & 255
e:
	switch C + -9 {
	case 0, 1, 4:
		goto N
	default:
	case 26:
		goto O
	case 38:
		goto P
	case 54:
		goto Q
	}
f:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ax == 0 {
		J = v
		K = w
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+20)))
	Fn3920(m, ax, bK, C, j, l4)
	a = m.M
	J = v
	K = w
n:
	if j != l4 {
		v = J
		d = j
		w = K
		goto L
	}
	ay = J
	az = j
	aA = K
	goto B
M:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ap = bs & 63
	W = B & 31
	if !(4294967263 < uint32(B)) {
		j = d + 2
		C = W<<6 | ap
		goto e
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aq = ap<<6 | bt&63
	if !(4294967280 <= uint32(B)) {
		j = d + 3
		C = aq | W<<12
		goto e
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	j = d + 4
	C = aq<<6 | bu&63 | W<<18&1835008
	goto e
R:
	Fn3928(m, l1, v, w, l4-d, ar, 2)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if by != n {
		goto o
	}
	H = 1
	bz = m.G0
	q = bz - 16
	m.G0 = q
	X = H + n
	if uint32(H) <= uint32(X) {
		goto S
	}
	as = 0
	Fn257(m, as, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn3928(m, l1, v, w, l4-d, 0, 2)
	a = m.M
	aB = d
	goto C
Q:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if bx != 0 {
		goto f
	}
	goto p
N:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	Fn3928(m, l1, v, w, l4-d, bw, 2)
	a = m.M
	J = j
	K = l4 - j
	goto n
O:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if bv != 0 {
		goto f
	}
	goto p
P:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if ar != 2 {
		goto R
	}
	goto f
o:
	I = n + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = 47
	*(*uint8)(unsafe.Add(a, uint32(D+n))) = uint8(bF)
	if uint32(n) < uint32(c) {
		goto T
	}
	if c != 0 {
		goto U
	}
	aw = 0
V:
	ab = j
	e = I
	f = aw
	ac = 1
	i = D
	aD = n
	goto m
S:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = 8
	av = at << 1
	if uint32(X) < uint32(av) {
		goto W
	}
	Y = X
X:
	if uint32(Y) < uint32(au) {
		goto Y
	}
	Z = Y
Z:
	Fn3910(m, q+4, at, bA, Z, H, H)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bB != 1 {
		goto aa
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, bC, bD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Y = av
	goto X
Y:
	Z = au
	goto Z
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bE
	m.G0 = q + 16
	goto o
ab:
	bI = m.G1
	Fn2785(m, D, I, c, n, bI+596280)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bH = m.G1
	Fn2785(m, D, I, c, n, bH+596280)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(D+c))))
	if bG <= -65 {
		goto ab
	}
	aw = c
	goto V
d:
	ab = aB
	e = x
	f = c
	ac = aC
	i = aa
	aD = x
	goto m
q:
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bp
	l = bp
	goto b
a:
	if uint32(f) <= uint32(e) {
		goto ac
	}
	g = e
ad:
	if g != 0 {
		goto ae
	}
	k = 0
c:
	if k == l2 {
		goto r
	}
	cu = m.G0
	G = cu - 16
	m.G0 = G
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(z) <= uint32(l2) {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 == 0 {
		goto af
	}
	cv = int32(*(*int8)(unsafe.Add(a, uint32(S+l2))))
	if cv <= -65 {
		goto ag
	}
af:
	bg = S + l2
	bh = z - l2
	bi = bh
ah:
	Fn2798(m, G+8, 47, bg, bi)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if cw != 1 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bg+T))))
	if cx == 47 {
		goto ai
	}
	if uint32(bh) < uint32(T) {
		goto s
	}
	bi = T
	goto ah
h:
	if uint32(f) <= uint32(e) {
		goto aj
	}
	o = e
ak:
	if o == 0 {
		goto t
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(i+o+-1))))
	if b7 != 47 {
		goto t
	}
	l = o
	goto b
H:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	aE = b + 2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if (b2^12837|(b3^101))&65535 == 0 {
		goto h
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if (b4^12837|(b5^69))&65535 != 0 {
		l = e
		goto b
	}
	goto h
F:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if b1 != 46 {
		l = e
		goto b
	}
	goto h
I:
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	if bX == 778383909 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	if bY == 776286757 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if bZ == 1697785134 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b0 == 1160914222 {
		goto a
	}
	l = e
	goto b
J:
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	L = b + 4
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if bP^627388965|(bQ^25906) == 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if bR^627388965|(bS^17714) == 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if bT^625291813|(bU^25906) == 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if bV^625291813|(bW^17714) == 0 {
		goto a
	}
	l = e
	goto b
G:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if bO != 11822 {
		l = e
		goto b
	}
	goto a
aj:
	if f == 0 {
		goto i
	}
	if uint32(e) <= uint32(f) {
		goto i
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if -65 < b6 {
		goto i
	}
	aF = m.G1
	Fn217(m, aF+476100, 97, aF+596312)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	o = f
	goto ak
t:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b8 != o {
		aK = i
		goto u
	}
	N = 1
	b9 = m.G0
	r = b9 - 16
	m.G0 = r
	ad = N + o
	if uint32(N) <= uint32(ad) {
		goto al
	}
	aG = 0
	Fn257(m, aG, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cg = 47
	*(*uint8)(unsafe.Add(a, uint32(aK+o))) = uint8(cg)
	bo = o
	goto q
am:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = cf
	goto u
al:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = 8
	aJ = aH << 1
	if uint32(ad) < uint32(aJ) {
		goto an
	}
	ae = ad
ao:
	if uint32(ae) < uint32(aI) {
		goto ap
	}
	af = ae
aq:
	Fn3910(m, r+4, aH, ca, af, N, N)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cb != 1 {
		goto ar
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, cc, cd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	ae = aJ
	goto ao
ap:
	af = aI
	goto aq
ar:
	ce = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ce
	m.G0 = r + 16
	goto am
ac:
	if f == 0 {
		goto j
	}
	if uint32(e) <= uint32(f) {
		goto j
	}
	ch = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if -65 < ch {
		goto j
	}
	aL = m.G1
	Fn217(m, aL+476100, 97, aL+596328)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	g = f
	goto ad
ae:
	O = i + g
	aM = O + -1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if ci != 47 {
		k = g
		goto c
	}
	ag = g + -1
	h = ag
as:
	aN = A + 8
	ah = (i+3)&-4 - i
	if uint32(h) < uint32(ah) {
		P = h
		aQ = h
		goto at
	}
	aO = (h - ah) & 7
	aP = h - aO
	if uint32(h) < uint32(aO) {
		goto au
	}
	P = aP
	aQ = ah
at:
	ai = h - P
	aj = h + i + -1
av:
	if ai == 0 {
		goto aw
	}
	aR = -1
	aS = ai + aR
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cj != 47 {
		ai = aS
		aj = aj + aR
		goto av
	}
	a1 = aS + P
ax:
	a2 = a1
	a3 = 1
ay:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(aN))) = a3
	cp = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cp&1 == 0 {
		k = g
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if uint32(ag) <= uint32(y) {
		goto v
	}
	F = i + y
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cq != 47 {
		goto v
	}
	if uint32(y) < uint32(l2) {
		k = g
		goto c
	}
	ak = g - y
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(F)+1)))
	if a4 < -64 {
		goto az
	}
	a5 = ak + -1
	if uint32(a5) < 2 {
		goto k
	}
	if 25 < uint32((a4&223+-65)&255) {
		goto k
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	if a6 == 124 {
		goto aA
	}
	if a6 != 58 {
		goto k
	}
aA:
	if a5 == 2 {
		k = g
		goto c
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+3)))
	a8 = a7 + -35
	if uint32(a8) <= 28 {
		goto aB
	}
aC:
	if a7 == 92 {
		k = g
		goto c
	}
k:
	al = -1
	cs = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	if al < cs {
		R = al
		goto l
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(O+-2))))
	ba = base.I32_extend8_s(a9)
	if ba <= -65 {
		goto aD
	}
	Q = a9 & 31
aE:
	if uint32(Q) < 2 {
		R = al
		goto l
	}
	if uint32(Q) < 32 {
		R = -2
		goto l
	}
	if uint32(Q) < 1024 {
		goto aF
	}
	be = -4
aG:
	R = be
l:
	bf = R + g
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bf
	k = bf
	goto c
az:
	cr = m.G1
	Fn2785(m, F, ak, 1, ak, cr+596984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	if int32(1)<<(uint(a8)%32)&268439553 == 0 {
		goto aC
	}
	k = g
	goto c
aH:
	co = m.G1
	Fn241(m, 0, s, h, co+522148)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cn = m.G1
	Fn241(m, aP, h, h, cn+522164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	aT = 791621423
	s = P
aI:
	if uint32(s) <= uint32(aQ) {
		goto aJ
	}
	aU = -8
	aV = 16843008
	aW = i + s
	ck = *(*int32)(unsafe.Add(a, uint32(aW+aU)))
	aX = ck ^ aT
	cl = *(*int32)(unsafe.Add(a, uint32(aW+-4)))
	aY = cl ^ aT
	aZ = -2139062144
	if (aV-aX|aX)&(aV-aY|aY)&aZ == aZ {
		s = s + aU
		goto aI
	}
aJ:
	if uint32(h) < uint32(s) {
		goto aH
	}
	E = s
aK:
	if E == 0 {
		a2 = E
		a3 = 0
		goto ay
	}
	a0 = E + -1
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(i+-1+E))))
	if cm == 47 {
		a1 = a0
		goto ax
	}
	E = a0
	goto aK
v:
	if uint32(y) <= uint32(ag) {
		h = y
		goto as
	}
	k = g
	goto c
aD:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(O+-3))))
	bc = base.I32_extend8_s(bb)
	if bc < -64 {
		goto aL
	}
	bd = bb & 15
aM:
	Q = bd<<6 | ba&63
	goto aE
aL:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(O+-4))))
	bd = ct&7<<6 | bc&63
	goto aM
aF:
	be = -3
	goto aG
r:
	if ac == 0 {
		goto K
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto w
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB+t+-1))))
	if cC != 47 {
		goto w
	}
	l = t
	goto b
g:
	m.G0 = G + 16
	goto r
aN:
	if uint32(z) < uint32(U) {
		goto g
	}
	if uint32(z) <= uint32(U) {
		goto x
	}
	cA = int32(*(*int8)(unsafe.Add(a, uint32(S+U))))
	if -65 < cA {
		goto x
	}
	bj = m.G1
	Fn296(m, bj+476100, 48, bj+596696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cz = m.G1
	Fn247(m, cz+596664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	cy = m.G1
	Fn258(m, S, z, l2, z, cy+596648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	U = l2 + T + 1
	goto aN
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	goto g
w:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cD != t {
		goto y
	}
	V = 1
	cE = m.G0
	u = cE - 16
	m.G0 = u
	am = V + t
	if uint32(V) <= uint32(am) {
		goto aO
	}
	bk = 0
	Fn257(m, bk, bk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cL = 47
	*(*uint8)(unsafe.Add(a, uint32(cK+t))) = uint8(cL)
	bo = t
	goto q
aO:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = 8
	bn = bl << 1
	if uint32(am) < uint32(bn) {
		goto aP
	}
	an = am
aQ:
	if uint32(an) < uint32(bm) {
		goto aR
	}
	ao = an
aS:
	Fn3910(m, u+4, bl, cF, ao, V, V)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cG != 1 {
		goto aT
	}
	cH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn257(m, cH, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	an = bn
	goto aQ
aR:
	ao = bm
	goto aS
aT:
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cJ
	m.G0 = u + 16
	goto y
}
func Fn3922(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aW, b, c, d, aX, e, w, aY, an, L, aZ, ao, a0, y, z, A int32
	var a1, a2, g, ap, N, aq, a3, a4, ar, a5, a6, a7, as, a8, at, a9 int32
	var ba, bb, au, bc, av, bd, h, be, bf, bg, bh, aw, bi, f, O, t int32
	var o, B, bj, bk, ax, i, ay, P, az, bl, bm, aA, aB, bn, j, bo int32
	var aC, bp, C, Q, p, R, S, D, bq, q, T, aD, aE, br, aF, U int32
	var aG, V, bs, bt, bu, bv, aH, W, X, E, u, aI, v, F, bw, bx int32
	var r, aJ, Y, aK, by, bz, aL, bA, k, bB, aM, bC, Z, l, G, aa int32
	var bD, H, bE, s, ab, aN, aO, bF, aP, ac, aQ, ad, bG, bH, bI, bJ int32
	var bK, bL, ae, I, af, ag, ah, aR, x, J, aS, ai, bM, n, aT, aU int32
	var aj, bN, bO, ak, al, am, bP, bQ, aV, K int32
	var bR, bS int64
	aW = m.G0
	b = aW - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto t
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aX == 91 {
		goto u
	}
t:
	e = c
v:
	if e == c+d {
		goto w
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if w <= -1 {
		goto x
	}
	y = e + 1
	z = w & 255
c:
	switch z {
	case 0, 9, 10, 13, 32, 35, 47, 58, 60, 62, 63, 64, 91, 92, 93, 94, 124:
		goto y
	default:
		e = y
		goto v
	}
a:
	m.G0 = K + 32
	return
f:
	m.Env.Free(m, c)
	a = m.M
	K = aV
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bP)
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bQ < 1 {
		K = b
		goto a
	}
	aV = b
	goto f
g:
	ak = n
	al = n
	am = aj
	goto d
z:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn194(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bO
	K = b
	goto a
h:
	if n != 0 {
		goto C
	}
	aU = 0
	ak = aU
	al = aU
	am = 1
	goto d
i:
	bM = m.Env.Memcmp(m, ai, c, d)
	a = m.M
	if bM == 0 {
		goto B
	}
	n = aS
	aT = ai
	goto h
e:
	if x != d {
		n = x
		aT = J
		goto h
	}
	aS = x
	ai = J
	goto i
j:
	if o == 0 {
		x = f
		J = O
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.I32_extend8_s(B) <= -1 {
		goto k
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj+476192+int32(uint32(B)>>3)&28)))
	if int32(uint32(bk)>>(uint(B)%32))&1 != 0 {
		goto k
	}
	ax = 1
	i = ax
D:
	if o != i {
		goto E
	}
	C = 0
	Q = t
	p = o
	R = ax
l:
	S = m.Env.Malloc(m, f)
	a = m.M
	if S == 0 {
		goto z
	}
	if f == 0 {
		goto F
	}
	base.MemoryCopy(m, S, O, f)
F:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	D = b + 12
	bq = m.G0
	q = bq - 16
	m.G0 = q
	T = p + f
	if uint32(p) <= uint32(T) {
		goto G
	}
	aD = 0
	Fn257(m, aD, aD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aw = 3
	bi = m.G1
	f = aw
	O = bi + 203716 + A*aw
	t = c + 1
	o = d + -1
	goto j
b:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1 <= bh {
		aV = b
		goto f
	}
	K = b
	goto a
H:
	bg = m.G1
	Fn2785(m, c, d, 1, as, bg+596120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bf = m.G1
	Fn2785(m, c, d, 1, 0, bf+596120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	av = m.G1
	bd = m.G0
	h = bd - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = av + 211082
	be = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(be)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = av + 525388
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2772(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+d+-1))))
	if a6 == 93 {
		goto K
	}
	a7 = 1279
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a7)
	goto b
y:
	a5 = 1535
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a5)
	goto b
w:
	if d != 0 {
		goto L
	}
	x = 0
	J = 1
	goto e
x:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	an = aY & 63
	L = w & 31
	if !(4294967263 < uint32(w)) {
		y = e + 2
		z = L<<6 | an
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ao = an<<6 | aZ&63
	if !(4294967280 <= uint32(w)) {
		y = e + 3
		z = ao | L<<12
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	y = e + 4
	z = ao<<6 | a0&63 | L<<18&1835008
	goto c
L:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.I32_extend8_s(A) <= -1 {
		goto m
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+476192+int32(uint32(A)>>3)&28)))
	if int32(uint32(a2)>>(uint(A)%32))&1 != 0 {
		goto m
	}
	g = 1
M:
	if d != g {
		goto N
	}
	aS = d
	ai = c
	goto i
n:
	if uint32(d) <= uint32(ar) {
		goto J
	}
	f = g
	O = c
	t = ap
	o = d - g
	goto j
O:
	ar = g + -1
	goto n
N:
	ap = c + g
	N = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if !(-1 < N) {
		ar = g + -1
		goto n
	}
	aq = 1
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+476192+int32(uint32(N)>>3)&536870908)))
	if int32(uint32(a4)>>(uint(N)%32))&aq == 0 {
		g = g + aq
		goto M
	}
	goto O
K:
	as = d + -1
	if as == 0 {
		goto I
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if a8 <= -65 {
		goto H
	}
	at = 1
	Fn3935(m, b+12, c+at, d+-2)
	a = m.M
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if a9 == at {
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ba)
		bb = 255
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bb)
		goto b
	}
	au = b + 13
	bR = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+9)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(l0)+1)) = bS
	bc = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bc)
	goto b
k:
	aC = 3
	bp = m.G1
	C = o + -1
	Q = bp + 203716 + B*aC
	p = aC
	R = t + 1
	goto l
o:
	if uint32(o) <= uint32(aA) {
		goto P
	}
	C = o - i
	Q = t
	p = i
	R = ay
	goto l
Q:
	aA = i + -1
	goto o
E:
	ay = t + i
	P = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	if !(-1 < P) {
		aA = i + -1
		goto o
	}
	az = 1
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl+476192+int32(uint32(P)>>3)&536870908)))
	if int32(uint32(bm)>>(uint(P)%32))&az == 0 {
		i = i + az
		goto D
	}
	goto Q
P:
	aB = m.G1
	bn = m.G0
	j = bn - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aB + 211082
	bo = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aB + 525388
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2772(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if p == 0 {
		goto S
	}
	base.MemoryCopy(m, W+aH, Q, p)
S:
	X = aH + p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	if C == 0 {
		ag = X
		ah = W
		goto p
	}
	E = X
	u = C
	aI = W
	v = R
T:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.I32_extend8_s(F) <= -1 {
		goto q
	}
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw+476192+int32(uint32(F)>>3)&28)))
	if int32(uint32(bx)>>(uint(F)%32))&1 != 0 {
		goto q
	}
	r = 1
U:
	if u != r {
		goto V
	}
	Z = v
	l = u
	G = 0
	aa = 1
r:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(l) <= uint32(bD-E) {
		ae = E
		I = aI
		goto s
	}
	H = b + 12
	bE = m.G0
	s = bE - 16
	m.G0 = s
	ab = l + E
	if uint32(l) <= uint32(ab) {
		goto W
	}
	aN = 0
	Fn257(m, aN, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	br = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aF = aE << 1
	if uint32(T) < uint32(aF) {
		goto X
	}
	U = T
Y:
	aG = 8
	if uint32(aG) < uint32(U) {
		goto Z
	}
	V = aG
aa:
	Fn3023(m, q+4, aE, br, V)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bs != 1 {
		goto ab
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, bt, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	U = aF
	goto Y
Z:
	V = U
	goto aa
ab:
	bv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = V
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bv
	m.G0 = q + 16
	goto R
p:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aR != -1 {
		ak = ag
		al = aR
		am = ah
		goto d
	}
	x = ag
	J = ah
	goto e
ac:
	ag = af
	ah = I
	goto p
q:
	aM = 3
	bC = m.G1
	Z = bC + 203716 + F*aM
	l = aM
	G = u + -1
	aa = v + 1
	goto r
ad:
	if uint32(u) <= uint32(r+-1) {
		goto ae
	}
	Z = v
	l = r
	G = u - r
	aa = aJ
	goto r
V:
	aJ = v + r
	Y = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	if Y <= -1 {
		goto af
	}
	aK = 1
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by+476192+int32(uint32(Y)>>3)&536870908)))
	if int32(uint32(bz)>>(uint(Y)%32))&aK == 0 {
		r = r + aK
		goto U
	}
af:
	goto ad
ae:
	aL = m.G1
	bA = m.G0
	k = bA - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aL + 211082
	bB = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(bB)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aL + 525388
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2772(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if l == 0 {
		goto ag
	}
	base.MemoryCopy(m, I+ae, Z, l)
ag:
	af = ae + l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	if G != 0 {
		E = af
		u = G
		aI = I
		v = aa
		goto T
	}
	goto ac
ah:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ae = bL
	I = bK
	goto s
W:
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	bF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aP = aO << 1
	if uint32(ab) < uint32(aP) {
		goto ai
	}
	ac = ab
aj:
	aQ = 8
	if uint32(aQ) < uint32(ac) {
		goto ak
	}
	ad = aQ
al:
	Fn3023(m, s+4, aO, bF, ad)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bG != 1 {
		goto am
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn257(m, bH, bI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	ac = aP
	goto aj
ak:
	ad = ac
	goto al
am:
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(H))) = ad
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bJ
	m.G0 = s + 16
	goto ah
C:
	aj = Fn252(m, n, 1)
	a = m.M
	if aj == 0 {
		goto A
	}
	if n == 0 {
		goto g
	}
	base.MemoryCopy(m, aj, aT, n)
	goto g
}
