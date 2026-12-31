//go:build !arm64 && !amd64

package p126

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p125"
	"unsafe"
)

func Fn344(m *base.Module, l0 int32) {
	a := m.M
	var aG, aH, aI, aJ, aK, aL, aM, b, D, E, c, F, G, d, H, I int32
	var e, J, K, f, L, N, g, O, P, h, Q, R, i, S, T, j int32
	var U, V, k, W, X, l, Y, Z, n, aa, ab, o, ac, ad, p, ae int32
	var af, q, ag, ah, r, ai, aj, s, ak, al, t, am, an, u, ao, ap int32
	var v, aq, ar, w, as, at, x, au, av, y, aw, ax, z, ay, az, A int32
	var aA, aB, B, aC, aD, aN, aE, C, aO, aF, aP int32
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+196))
	if aH == 0 {
		goto a
	}
	aI = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aI != 0 {
		goto a
	}
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	if aL != aJ+12 {
		goto a
	}
	aM = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aM != 0 {
		goto B
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto A
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	if aD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	aN = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	if 7 < C {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if aO != 120 {
		goto C
	}
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[0]))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(aF+912244+C<<2+3088))) = l0
	return
B:
	return
C:
	aP = *(*int32)(unsafe.Add(a, uint32(aE)+160))
	m.T0[aP].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto B
}
func Fn1530(m *base.Module) int32 {
	a := m.M
	var O, b, u, d, g, P, Q, R, S, T, U, V, W, v, i, X int32
	var Y, Z, aa, ab, ac, w, j, ad, ae, af, ag, ah, ai, x, k, aj int32
	var ak, al, am, an, ao, y, e, ap, aq, ar, as, at, au, av, aw, z int32
	var o, ax, ay, az, aA, aB, A, l, aC, aD, aE, aF, aG, aH, B, p int32
	var aI, aJ, aK, aL, aM, C, q, aN, aO, aP, aQ, aR, D, f, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, E, c, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, F, h, bl int32
	var bm, bn, bo, bp, bq, br, bs, G, n, bt, bu, bv, bw, bx, by, H int32
	var I, J, s, K, t, L, N, r int32
	var bz int64
	O = m.G0
	b = O - 128
	m.G0 = b
	u = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		r = u
		goto b
	}
	g = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	v = Fn1542(m, b+60, b+64, U, V, W, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = v
	if v == 0 {
		goto a
	}
	i = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	w = Fn1542(m, b+56, b+64, aa, ab, ac, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	x = Fn1542(m, b+52, b+64, ag, ah, ai, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	y = Fn1542(m, b+48, b+64, am, an, ao, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26]))) = y
	if y == 0 {
		goto a
	}
	e = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	bz = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bz
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	z = Fn1542(m, b+44, b+64, au, av, aw, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35]))) = z
	if z == 0 {
		goto a
	}
	o = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	A = Fn1542(m, b+40, b+64, az, aA, aB, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39]))) = A
	if A == 0 {
		goto a
	}
	l = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6])))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43])))
	B = Fn1542(m, b+36, b+64, aF, aG, aH, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44]))) = B
	if B == 0 {
		goto a
	}
	p = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	C = Fn1542(m, b+32, b+64, aK, aL, aM, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48]))) = C
	if C == 0 {
		goto a
	}
	q = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[51])))
	D = Fn1542(m, b+28, b+64, aP, aQ, aR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	E = Fn1542(m, b+24, b+64, aY, aZ, a0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58]))) = E
	if E == 0 {
		goto a
	}
	c = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	F = Fn1542(m, b+20, b+64, bi, bj, bk, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = F
	if F == 0 {
		goto a
	}
	h = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	G = Fn1542(m, b+16, b+64, bq, br, bs, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78]))) = G
	if G == 0 {
		goto a
	}
	n = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	by = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81])))
	H = Fn1542(m, b+12, b+64, bw, bx, by, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[82]))) = H
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		r = 0
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	s = 0
	if J == s {
		N = s
		goto c
	}
	r = s
b:
	m.G0 = b + 128
	return r
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = N
	goto b
a:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		r = u
		goto b
	}
	t = -1
	L = K + t
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		r = t
		goto b
	}
	N = t
	goto c
}
func Fn1820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ax, b, ay, v, w, F, az, aA, f, q, aB, aC, aD, r, G int32
	var c, x, H, y, aE, aF, g, I, aG, aH, l, J, K, L, N, O int32
	var aI, z, aJ, n, P, s, aK, aL, aM, Q, R, S, aN, aO, aP, T int32
	var d, aQ, aR, A, B, U, V, W, X, Y, o, h, Z, i, aa, ab int32
	var ac, ad, ae, aS, aT, t, af, ag, ah, ai, aj, aU, aV, aW, ak, al int32
	var am, an, ao, C, D, ap, j, k, aq, ar, as, at, e, u, au, av int32
	var aw, p int32
	var aX int64
	_, _ = aD, aM
	E = 0
	ax = m.G0
	b = ax - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	ay = m.G1
	aX = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	if l3 == E {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 56387
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107899
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, s+107279, b)
	a = m.M
a:
	aw = m.G1
	Fn1773(m, aw+56372, 36, aw+1457)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		p = e
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		p = e
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		p = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = e
	goto c
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if j == 0 {
		e = k
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		e = k
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		e = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = k
	goto b
f:
	ap = m.G1
	Fn1773(m, ap+56372, D, ap+1457)
	a = m.M
	j = C
	k = 0
	goto e
g:
	C = 0
	D = 42
	goto f
d:
	ao = m.G1
	Fn1773(m, ao+56372, 41, ao+1457)
	a = m.M
	e = 0
	goto b
v:
	if 1073741823 < y {
		goto d
	}
	an = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = m.G32
	if aQ == aR {
		goto w
	}
	Y = b + 60
	o = d
	h = 0
	Z = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	i = Fn1793(m, o, Y, Z)
	a = m.M
	if h == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if i == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	t = m.Env.PyObject_VectorcallMethod(m, aT, b+56, int32(-2147483646), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if t != 0 {
		goto z
	}
	C = i
	D = 43
	goto f
A:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto B
	}
	aN = m.G20
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, S, aO)
	a = m.M
	if aP == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	T = Fn1814(m, z)
	a = m.M
	if T == 0 {
		goto g
	}
	d = T
	goto h
C:
	if f == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		y = x
		goto D
	}
	H = x + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	y = H
D:
	aE = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aF = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[84])))
	if g == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
E:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[85])))
	l = m.Env.PyObject_VectorcallMethod(m, aH, b+56, int32(-2147483647), g)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto p
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto q
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if l == 0 {
		goto d
	}
	O = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[87])))
	z = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[88])))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aI, z, aJ)
	a = m.M
	if n == 0 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		d = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = P + 1
	d = n
	goto h
k:
	if l2 != 1 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto j
l:
	az = m.G1
	aA = Fn1813(m, l3, l1+l2<<2, b+56, b+52, l2, v, az+56387)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aA < 0 {
		goto C
	}
	if l2 != 0 {
		c = f
		goto j
	}
	if f != 0 {
		c = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 56387
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107899
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+107279, b+32)
	a = m.M
	goto a
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto l
w:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
H:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto r
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	Y = b + 56
	o = A
	h = B
	Z = 2
	goto x
z:
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	aj = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[89])))
	aV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[90])))
	aW = m.Env.PyObject_SetItem(m, c, aU, aV)
	a = m.M
	if !(0 <= aW) {
		C = i
		D = 44
		goto f
	}
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		j = i
		k = ak
		goto e
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	j = i
	k = am
	goto e
}
func Fn1889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, G, ay, n, H, u, I, v, J, w, az, aA, x, K, y int32
	var L, o, aB, aC, aD, z, aE, aF, N, A, B, O, aG, P, Q, C int32
	var h, i, aH, aI, aJ, aK, R, e, d, f, aL, aM, aN, S, T, U int32
	var p, D, aO, aP, aQ, V, W, aR, aS, c, X, Y, Z, aT, aU, q int32
	var aa, E, ab, ac, ad, ae, af, aV, ag, aW, ah, aX, aY, ai, aj, ak int32
	var al, am, an, F, j, ao, ap, g, aq, ar, k, r, aZ, a0, a1, s int32
	var as, at, t, au, av, aw, l int32
	var a2 int64
	_, _ = aD, a1
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	a2 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+107279, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	aw = m.G1
	Fn1841(m, aw+84248, 100, aw+1324)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29282
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+107279, b+32)
	a = m.M
	goto b
t:
	k = h + 2
	goto a
u:
	k = h + 3
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto v
	}
	aL = m.G1
	aM = m.G6
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+53379)
	a = m.M
l:
	an = m.G1
	Fn1841(m, an+84248, 101, an+1324)
	a = m.M
	F = 0
	if d == F {
		g = F
		goto g
	}
	j = F
h:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		g = j
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		g = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = j
g:
	if e == 0 {
		l = g
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		l = g
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = g
	goto d
m:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto w
	}
	A = l2
	B = b + 56 + l2<<2
	O = N
x:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if aG == 0 {
		k = A
		goto a
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto x
	}
	C = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = C
	i = b + 56 + C<<2
y:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if aH == 0 {
		k = h
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aI != 0 {
		goto z
	}
	k = h + 1
	goto a
q:
	z = 0
	aE = m.G1
	aF = Fn1882(m, l3, H, b+64, z, b+56, l2, n, aE+87756, z)
	a = m.M
	if aF < z {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = 0
	az = m.G1
	aA = Fn1882(m, l3, H, b+64, w, b+56, l2, n, az+87756, w)
	a = m.M
	if aA < w {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto k
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aJ == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aK == 0 {
		goto u
	}
	R = h + 4
	if R != 2 {
		h = R
		i = i + 16
		goto y
	}
	goto e
v:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	T = b + 68
	U = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[93])))
	D = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[94])))
	if D != aO {
		goto F
	}
	V = 24
G:
	W = *(*int32)(unsafe.Add(a, uint32(p+V)))
	if W == 0 {
		goto n
	}
	aR = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, T, -2147483646, 0)
	a = m.M
	c = aR
H:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if c == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto i
	}
	E = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		ac = E
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab
J:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if q == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	aV = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[96])))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if ah == 0 {
		goto K
	}
	aX = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, d, ag, e)
	a = m.M
	ai = aX
L:
	if -1 < ai {
		goto M
	}
	aj = m.G1
	Fn1841(m, aj+84248, 102, aj+1324)
	a = m.M
	j = 0
	goto h
n:
	aS = m.Env.PyObject_VectorcallDict(m, p, T, int32(-2147483646), int32(0))
	a = m.M
	c = aS
	goto H
F:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if aP&8 == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+28))
	V = aQ
	goto G
K:
	aY = m.Env.PyObject_SetAttr(m, d, ag, e)
	a = m.M
	ai = aY
	goto L
M:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		j = ak
		goto h
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	j = am
	goto h
}
func Fn2035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ar, b, as, v, w, z, at, au, h, n, av, aw, ax, o, A int32
	var c, ay, B, az, C, aA, p, aB, aC, aD, D, E, aE, d, F, aF int32
	var aG, G, aH, H, aI, aJ, aK, aL, e, I, J, aM, K, aN, L, aO int32
	var aP, f, aQ, aR, aS, aT, N, O, P, Q, R, aU, S, T, aV, aW int32
	var i, j, U, V, aX, W, aY, X, aZ, a0, Y, Z, aa, a1, ab, ac int32
	var a2, a3, a4, a5, ad, ae, af, q, r, ag, ah, k, ai, aj, s, ak int32
	var al, am, a6, x, t, an, g, u, ao, ap, aq, l int32
	var a7 int64
	_, _ = ax, aD
	y = 0
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	as = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	if l3 == y {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 73111
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+107279, b)
	a = m.M
a:
	aq = m.G1
	Fn1914(m, aq+73083, 210, aq+2217)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
i:
	if d != 0 {
		goto u
	}
	F = m.G1
	Fn1914(m, F+73083, 211, F+2217)
	a = m.M
	g = 0
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		l = g
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		l = g
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = g
	goto d
v:
	aE = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	d = aE
	goto i
w:
	if h == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	ay = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[98])))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if C == 0 {
		goto v
	}
	aA = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	d = aA
	goto i
g:
	if l2 != 1 {
		goto t
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	c = o
	goto f
h:
	at = m.G1
	au = Fn2001(m, l3, l1+l2<<2, b+64, b+76, l2, v, at+73111)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au < 0 {
		goto w
	}
	if l2 != 0 {
		c = h
		goto f
	}
	if h != 0 {
		c = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 73111
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+107279, b+32)
	a = m.M
	goto a
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto h
u:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = m.G11
	if aF != aG {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if G <= aH>>1 {
		goto A
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+H<<2)))
	e = aJ
j:
	if e != 0 {
		goto B
	}
	aj = 211
	s = d
C:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	am = m.G1
	Fn1914(m, am+73083, aj, am+2217)
	a = m.M
	if e != 0 {
		goto l
	}
	g = 0
	goto b
z:
	aL = Fn2009(m, d)
	a = m.M
	e = aL
	goto j
A:
	aK = Fn2008(m, d)
	a = m.M
	e = aK
	goto j
m:
	if 1073741823 < x {
		g = t
		goto b
	}
	an = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		g = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = t
	goto b
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	x = a6
	t = 0
	goto m
B:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto n
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aM = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[98])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if L == 0 {
		goto D
	}
	aO = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	f = aO
E:
	if f != 0 {
		goto F
	}
	k = 212
c:
	ai = m.G1
	Fn1914(m, ai+73083, k, ai+2217)
	a = m.M
	goto l
D:
	aP = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	f = aP
	goto E
F:
	aQ = m.G26
	if f == aQ {
		goto o
	}
	aR = m.G14
	if f == aR {
		goto o
	}
	aS = m.G5
	if f != aS {
		goto G
	}
o:
	aT = m.G26
	O = base.B2i32(f == aT)
H:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto p
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O == 0 {
		goto I
	}
	aU = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[98])))
	T = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if T == 0 {
		goto J
	}
	aV = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	i = aV
K:
	if i != 0 {
		goto L
	}
	k = 213
	goto c
q:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		k = r
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		k = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = r
	goto c
G:
	N = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= N {
		O = N
		goto H
	}
	q = f
	r = 212
	goto q
e:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae <= 1073741823 {
		goto M
	}
	g = e
	goto b
I:
	a1 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[99])))
	ac = *(*int32)(unsafe.Add(a, uint32(R)+76))
	if ac == 0 {
		goto N
	}
	a2 = m.G5
	a3 = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, a2)
	a = m.M
	ad = a3
O:
	if 0 <= ad {
		goto e
	}
	k = 215
	goto c
J:
	aW = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	i = aW
	goto K
L:
	j = Fn2018(m, i, -1, 1)
	a = m.M
	if j == 0 {
		q = i
		r = 213
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto r
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	aX = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[99])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aY)+76))
	if X == 0 {
		goto P
	}
	aZ = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, j)
	a = m.M
	Y = aZ
Q:
	if 0 <= Y {
		goto R
	}
	aj = 213
	s = j
	goto C
P:
	a0 = m.Env.PyObject_SetAttr(m, c, W, j)
	a = m.M
	Y = a0
	goto Q
R:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
N:
	a4 = m.G5
	a5 = m.Env.PyObject_SetAttr(m, c, ab, a4)
	a = m.M
	ad = a5
	goto O
M:
	af = ae + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	x = af
	t = e
	goto m
}
func Fn2236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, az, b, aA, y, z, E, aB, aC, e, r, aD, aE, aF, s, F int32
	var i, G, aG, A, aH, j, H, t, aI, aJ, aK, I, J, K, aL, aM int32
	var aN, L, d, aO, N, aP, O, aQ, aR, c, u, P, Q, v, R, aS int32
	var S, T, f, aT, aU, U, V, W, X, Y, g, Z, aV, k, aW, aX int32
	var aY, aZ, a0, l, aa, ab, a1, a2, n, ac, ad, ae, af, ag, B, C int32
	var ah, ai, aj, ak, al, o, h, am, an, ao, ap, aq, ar, as, at, au int32
	var av, p, w, aw, ax, ay, q int32
	var a3, x int64
	_, _, _ = aF, aK, aT
	D = 0
	az = m.G0
	b = az - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	aA = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	if l3 == D {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 90445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 107899
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+107279, b)
	a = m.M
b:
	ay = m.G1
	Fn2071(m, ay+89940, 568, ay+2406)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		q = p
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		q = p
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = p
	goto c
a:
	av = m.G1
	Fn2071(m, av+89940, 569, av+2406)
	a = m.M
	p = 0
	goto j
d:
	aO = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[103])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if O == 0 {
		goto u
	}
	aQ = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	c = aQ
v:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto w
	}
	if 1073741823 < u {
		goto k
	}
	P = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	Q = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[104])))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[105])))
	if R < 1 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aS != 32 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[105]))) = T
	f = *(*int32)(unsafe.Add(a, uint32(S+929636+T<<2)+1456))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(f))) = x
	aT = m.Env.PyObject_Init(m, f, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
x:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
y:
	aV = m.G2
	k = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	l = Fn2225(m, aW, aV+1015, aX, g, aY, aZ, a0)
	a = m.M
	if l == 0 {
		n = g
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = m.G32
	if a1 == a2 {
		goto z
	}
	al = b + 60
	o = c
	h = 0
	am = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	an = Fn2063(m, o, al, am)
	a = m.M
	if h == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if an == 0 {
		goto a
	}
	p = an
	goto j
B:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto C
	}
	aL = m.G20
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, K, aM)
	a = m.M
	if aN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	L = Fn2074(m, A)
	a = m.M
	if L == 0 {
		goto a
	}
	d = L
	goto d
D:
	if e == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	G = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[101])))
	A = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[102])))
	aH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aG, A, aH)
	a = m.M
	if j == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		d = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
	d = j
	goto d
h:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	i = s
	goto g
i:
	aB = m.G1
	aC = Fn2161(m, l3, l1+l2<<2, b+56, b+52, l2, y, aB+90445)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aC < 0 {
		goto D
	}
	if l2 != 0 {
		i = e
		goto g
	}
	if e != 0 {
		i = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 90445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 107899
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+107279, b+32)
	a = m.M
	goto b
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto i
u:
	aR = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	c = aR
	goto v
p:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto a
z:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
G:
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
H:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	al = b + 56
	o = B
	h = C
	am = 2
	goto A
e:
	ac = m.G1
	Fn2071(m, ac+37103, 569, ac+2406)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag == 0 {
		au = c
		goto p
	}
	goto a
w:
	if 1073741823 < u {
		goto a
	}
	Y = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto a
	}
	au = d
	goto p
l:
	aU = *(*int32)(unsafe.Add(a, uint32(v)+152))
	U = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if U != 0 {
		g = U
		goto x
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		n = V
		goto e
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	n = X
	goto e
}
func Fn2393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, t, av, k, D, u, E, v, F, w, aw, ax, x, ay, az int32
	var aA, aB, l, aC, aD, aE, y, aF, aG, G, H, z, A, aH, I, J int32
	var B, d, e, aI, aJ, aK, aL, K, f, i, n, aM, aN, aO, g, aP int32
	var L, h, c, aQ, N, aR, aS, O, P, aT, Q, aU, R, aV, aW, S int32
	var aX, T, aY, U, aZ, a0, V, W, X, Y, C, Z, j, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, a1, a2, a3, a4, a5, o, ak, al, p int32
	var am, an, q, ao, ap, r, aq, ar, as, s int32
	var at, a6, a7 int64
	_, _, _, _ = aB, aE, aO, a5
	au = m.G0
	b = au - 144
	m.G0 = b
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	t = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	a6 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto k
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 12021
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 29282
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, l+107279, b+16)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if q == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if r == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	as = m.G1
	Fn2266(m, as+11895, 198, as+777)
	a = m.M
	s = 0
g:
	m.G0 = b + 144
	return s
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if o == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
l:
	aj = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 12021
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, aj+97391, b+48)
	a = m.M
	goto a
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if g != 0 {
		goto v
	}
	ai = b + 96 | 12
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n + 12021
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n + 29282
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, n+107279, b+64)
	a = m.M
	goto a
w:
	i = e + 3
	goto b
x:
	i = e + 2
	goto b
y:
	i = e + 1
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if f != 0 {
		goto u
	}
	ai = b + 96 | 8
	goto l
m:
	G = (2 - l2) & 3
	if G == 0 {
		B = l2
		goto z
	}
	H = G
	z = b + 128 + l2<<2
	A = l2
A:
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if aH == 0 {
		i = A
		goto b
	}
	I = A + 1
	J = H + -1
	if J != 0 {
		H = J
		z = z + 4
		A = I
		goto A
	}
	B = I
z:
	if uint32(l2+1) < 3 {
		goto h
	}
	d = b + 128 + B<<2
	e = B
B:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI == 0 {
		i = e
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aJ == 0 {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aK == 0 {
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aL == 0 {
		goto w
	}
	K = e + 4
	if K != 2 {
		d = d + 16
		e = K
		goto B
	}
	goto h
r:
	y = 0
	aF = m.G1
	aG = Fn2356(m, l3, D, b+96, y, b+128, l2, k, aF+12021, y)
	a = m.M
	if aG < y {
		goto a
	}
	goto m
j:
	if l2 != 2 {
		goto t
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 12021
	ay = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, x+97391, b)
	a = m.M
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	w = 0
	aw = m.G1
	ax = Fn2356(m, l3, D, b+96, w, b+128, l2, k, aw+12021, w)
	a = m.M
	if ax < w {
		goto a
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto m
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	goto k
v:
	aP = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[115])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+76))
	if N == 0 {
		goto E
	}
	aR = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, c, L, h)
	a = m.M
	O = aR
F:
	P = 0
	if P <= O {
		goto G
	}
	C = 199
n:
	Z = m.G1
	Fn2266(m, Z+11895, C, Z+777)
	a = m.M
	j = P
o:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if h == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		s = j
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		s = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = j
	goto g
E:
	aS = m.Env.PyObject_SetAttr(m, c, L, h)
	a = m.M
	O = aS
	goto F
G:
	aT = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[116])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aU)+76))
	if R == 0 {
		goto H
	}
	aV = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, c, Q, f)
	a = m.M
	S = aV
I:
	if 0 <= S {
		goto J
	}
	C = 200
	goto n
H:
	aW = m.Env.PyObject_SetAttr(m, c, Q, f)
	a = m.M
	S = aW
	goto I
J:
	aX = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[117])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aY)+76))
	if U == 0 {
		goto K
	}
	aZ = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, g)
	a = m.M
	V = aZ
L:
	if 0 <= V {
		goto M
	}
	C = 201
	goto n
K:
	a0 = m.Env.PyObject_SetAttr(m, c, T, g)
	a = m.M
	V = a0
	goto L
M:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		j = W
		goto o
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	j = Y
	goto o
}
func Fn2399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, at, b, I, n, J, t, K, u, L, v, N, w, au, av, x int32
	var O, y, P, z, Q, o, aw, ax, ay, A, az, aA, R, S, B, C int32
	var aB, D, E, d, e, aC, aD, aE, aF, T, f, g, h, i, U, aG int32
	var aH, aI, F, aJ, aK, V, aL, W, aM, aN, aO, aP, c, X, Y, Z int32
	var aQ, aR, aa, ab, G, ac, ad, ae, af, j, ag, ah, ai, aj, ak, al int32
	var k, p, aS, aT, aU, q, am, an, r, ao, ap, s, aq, ar, as, l int32
	var aV, aW int64
	_, _ = ay, aU
	H = 0
	at = m.G0
	b = at - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	I = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	if l3 == H {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto k
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 44116
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+107279, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	as = m.G1
	Fn2266(m, as+44095, 254, as+777)
	a = m.M
	l = 0
d:
	m.G0 = b + 96
	return l
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 44116
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29282
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, p+107279, b+32)
	a = m.M
	goto b
u:
	k = e + 2
	goto a
v:
	k = e + 3
	goto a
w:
	k = l2 + C
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	U = b + 80 | 4
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[120])))
	aI = m.G8
	F = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if aH != F {
		goto x
	}
	V = 24
y:
	aL = m.G8
	W = *(*int32)(unsafe.Add(a, uint32(aL+V)))
	if W == 0 {
		goto o
	}
	aM = m.G8
	aN = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, aM, U, -2147483645, 0)
	a = m.M
	c = aN
z:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if c == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, aR, b+80, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto h
	}
	G = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		ad = G
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac
B:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if aa != 0 {
		j = aa
		goto C
	}
n:
	af = m.G1
	Fn2266(m, af+44095, 255, af+777)
	a = m.M
	j = 0
C:
	if h == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if f == 0 {
		l = j
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		l = j
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		l = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = j
	goto d
q:
	R = 3
	S = l2 & R
	if S == R {
		E = l2
		goto D
	}
	B = b + 64 + l2<<2
	C = 0
E:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		goto w
	}
	D = C + 1
	if S^D != 3 {
		B = B + 4
		C = D
		goto E
	}
	E = l2 + D
D:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 64 + E<<2
	e = E
F:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC == 0 {
		k = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aD != 0 {
		goto G
	}
	k = e + 1
	goto a
r:
	A = 0
	az = m.G1
	aA = Fn2356(m, l3, J, b+80, A, b+64, l2, n, az+44116, A)
	a = m.M
	if aA < A {
		goto b
	}
	goto q
k:
	if l2 != 3 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto e
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	w = 0
	au = m.G1
	av = Fn2356(m, l3, J, b+80, w, b+64, l2, n, au+44116, w)
	a = m.M
	if av < w {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	goto l
s:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	goto m
G:
	aE = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aE == 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aF == 0 {
		goto v
	}
	T = e + 4
	if T != 3 {
		d = d + 16
		e = T
		goto F
	}
	goto e
o:
	aO = m.G8
	aP = m.Env.PyObject_VectorcallDict(m, aO, U, int32(-2147483645), int32(0))
	a = m.M
	c = aP
	goto z
x:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+85)))
	if aJ&8 == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(F)+28))
	V = aK
	goto y
}
func Fn2432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ax, b, G, n, H, t, I, u, J, v, K, w, ay, az, x int32
	var L, y, N, z, O, o, aA, aB, aC, A, aD, aE, P, Q, B, C int32
	var aF, D, E, f, g, aG, aH, aI, aJ, R, aK, S, j, c, h, aL int32
	var T, aM, aN, d, U, V, aO, aP, e, W, X, aQ, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, i, ak, al, am, an, ao, ap, k int32
	var p, aR, aS, aT, q, aq, ar, r, as, at, s, au, av, aw, l int32
	var aU, aV int64
	_, _ = aC, aT
	F = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	G = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == F {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 67320
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+107279, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aw = m.G1
	Fn2266(m, aw+67284, 596, aw+777)
	a = m.M
	l = 0
e:
	m.G0 = b + 96
	return l
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 67320
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29282
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, p+107279, b+32)
	a = m.M
	goto c
x:
	k = g + 2
	goto a
y:
	k = g + 3
	goto a
z:
	k = l2 + C
	goto a
f:
	aK = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[124])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if T == 0 {
		goto A
	}
	aM = m.T0[T].(func(*base.Module, int32, int32) int32)(m, h, S)
	a = m.M
	d = aM
B:
	if d == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
C:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aP, b+64, int32(-2147483647), V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	aQ = m.Env.PyObject_SetItem(m, d, e, j)
	a = m.M
	if aQ < 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ac
		goto q
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ae
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if c == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if j == 0 {
		l = i
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		l = i
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		l = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	goto e
s:
	P = 3
	Q = l2 & P
	if Q == P {
		E = l2
		goto D
	}
	B = b + 80 + l2<<2
	C = 0
E:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto z
	}
	D = C + 1
	if Q^D != 3 {
		B = B + 4
		C = D
		goto E
	}
	E = l2 + D
D:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + E<<2
	g = E
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		k = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto G
	}
	k = g + 1
	goto a
u:
	A = 0
	aD = m.G1
	aE = Fn2356(m, l3, H, b+64, A, b+80, l2, n, aD+67320, A)
	a = m.M
	if aE < A {
		goto c
	}
	goto s
j:
	if l2 != 3 {
		goto w
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto f
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = 0
	ay = m.G1
	az = Fn2356(m, l3, H, b+64, w, b+80, l2, n, ay+67320, w)
	a = m.M
	if az < w {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto k
v:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	goto l
G:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto y
	}
	R = g + 4
	if R != 3 {
		f = f + 16
		g = R
		goto F
	}
	goto f
A:
	aN = m.Env.PyObject_GetAttr(m, h, S)
	a = m.M
	d = aN
	goto B
b:
	aj = m.G1
	Fn2266(m, aj+67284, 600, aj+777)
	a = m.M
	i = 0
	goto q
n:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if e == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
}
func Fn2434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aB, b, L, k, N, w, O, x, P, y, Q, z, aC, aD, A int32
	var R, B, S, C, T, l, aE, aF, aG, D, aH, aI, U, V, E, F int32
	var aJ, G, H, d, e, aK, aL, aM, aN, W, aO, n, o, X, Y, Z int32
	var aa, aP, aQ, aR, aS, c, aT, aU, I, J, ab, ac, ad, ae, g, f int32
	var af, ag, ah, ai, aj, ak, al, am, an, h, p, ao, ap, q, aq, ar int32
	var r, as, at, i, s, aV, aW, aX, t, au, av, u, aw, ax, v, ay int32
	var az, aA, j int32
	var aY, aZ int64
	_, _ = aG, aX
	K = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	aY = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	if l3 == K {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto k
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 95387
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, l+107279, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aA = m.G1
	Fn2266(m, aA+94343, 606, aA+777)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 95387
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29282
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+107279, b+32)
	a = m.M
	goto b
v:
	i = e + 2
	goto a
w:
	i = e + 3
	goto a
x:
	i = l2 + F
	goto a
e:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+52))
	Z = *(*int32)(unsafe.Add(a, uint32(X)+56))
	if Z == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aa == 0 {
		goto n
	}
	aP = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, o, n)
	a = m.M
	c = aP
o:
	if c == 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G32
	if aT == aU {
		goto z
	}
	g = c
	f = 0
	af = b + 68
	ag = -2147483646
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ah = 0
	ai = Fn2257(m, g, af, ag, ah)
	a = m.M
	if f == ah {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if ai != 0 {
		h = ai
		goto B
	}
y:
	an = m.G1
	Fn2266(m, an+94343, 616, an+777)
	a = m.M
	h = 0
B:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		j = h
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		j = h
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = h
	goto d
q:
	U = 3
	V = l2 & U
	if V == U {
		H = l2
		goto C
	}
	E = b + 80 + l2<<2
	F = 0
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if aJ == 0 {
		goto x
	}
	G = F + 1
	if V^G != 3 {
		E = E + 4
		F = G
		goto D
	}
	H = l2 + G
C:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + H<<2
	e = H
E:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if aK == 0 {
		i = e
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aL != 0 {
		goto F
	}
	i = e + 1
	goto a
s:
	D = 0
	aH = m.G1
	aI = Fn2356(m, l3, N, b+64, D, b+80, l2, k, aH+95387, D)
	a = m.M
	if aI < D {
		goto b
	}
	goto q
k:
	if l2 != 3 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = 0
	aC = m.G1
	aD = Fn2356(m, l3, N, b+64, z, b+80, l2, k, aC+95387, z)
	a = m.M
	if aD < z {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto l
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto m
F:
	aM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aM == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aN == 0 {
		goto w
	}
	W = e + 4
	if W != 3 {
		d = d + 16
		e = W
		goto E
	}
	goto e
n:
	if Y == 0 {
		goto M
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if aQ != 0 {
		aR = Fn2435(m, o, n)
		a = m.M
		c = aR
		goto o
	}
M:
	aS = Fn2436(m, o, n)
	a = m.M
	c = aS
	goto o
z:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
O:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	g = I
	f = J
	af = b + 64
	ag = 3
	goto A
}
func Fn3181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aK, b, aL, F, G, S, aM, aN, n, w, aO, aP, aQ, x, T int32
	var o, U, c, V, y, aR, aS, aT, W, X, Y, aU, aV, Z, aa, z int32
	var aW, ab, ac, ad, d, H, g, f, aX, aY, ae, aZ, I, af, J, ag int32
	var K, ah, L, ai, aj, a0, a1, a2, ak, al, am, an, h, N, ao, ap int32
	var O, aq, s, a3, a4, ar, as, at, a5, P, au, a6, a7, A, av, aw int32
	var e, ax, B, ay, a8, a9, i, p, j, k, az, aA, aB, aC, t, u int32
	var aD, ba, Q, C, D, aE, q, r, aF, aG, l, E, aH, aI, aJ, v int32
	var bb int64
	_, _ = aQ, aT
	R = 0
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	aL = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == R {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 49778
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 107899
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, y+107279, b)
	a = m.M
a:
	aJ = m.G1
	Fn3061(m, aJ+49766, 218, aJ+1860)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		v = l
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		v = l
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aI
	if aI != 0 {
		v = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	v = l
	goto c
w:
	Y = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aU = m.G11
	if Y == aU {
		goto x
	}
	aV = m.G13
	if Y != aV {
		goto y
	}
x:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		aa = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
	aa = 0
z:
	ad = 0
	d = o
	H = aa
A:
	g = ad
	f = 0
m:
	if H != 0 {
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = m.G11
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aX != aY {
		goto C
	}
	if ae <= g {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(aZ+g<<2)))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if af < 1073741824 {
		K = I
		ah = af
		goto n
	}
	L = I
o:
	h = L
	N = g + 1
D:
	if f == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	O = 0
	aq = 223
	s = Fn3182(m, h, 1, O)
	a = m.M
	if s != 0 {
		goto E
	}
	i = h
	p = d
	j = aq
	k = O
e:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if k == 0 {
		t = i
		u = j
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		t = i
		u = j
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		t = i
		u = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = i
	u = j
f:
	aD = m.G1
	Fn3061(m, aD+49766, u, aD+1860)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = ba
	C = 0
	D = t
F:
	if 1073741823 < Q {
		q = C
		r = D
		goto h
	}
	aE = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		q = C
		r = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = C
	r = D
h:
	if r == 0 {
		l = q
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		l = q
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		l = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = q
	goto b
G:
	if n == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
i:
	U = 0
	c = m.Env.PyList_New(m, U)
	a = m.M
	if c != 0 {
		goto w
	}
	V = m.G1
	Fn3061(m, V+49766, 219, V+1860)
	a = m.M
	l = U
	goto b
k:
	if l2 != 1 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	o = x
	goto i
l:
	aM = m.G1
	aN = Fn3150(m, l3, l1+l2<<2, b+64, b+76, l2, F, aM+49778)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aN < 0 {
		goto G
	}
	if l2 != 0 {
		o = n
		goto i
	}
	if n != 0 {
		o = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 49778
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 107899
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+107279, b+32)
	a = m.M
	goto a
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto l
y:
	z = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if z == 0 {
		t = 0
		u = 222
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aW)+112))
	if ab != 0 {
		ad = -1
		d = z
		H = ab
		goto A
	}
	ac = 0
	i = ac
	p = z
	j = 222
	k = ac
	goto e
q:
	i = e
	p = d
	j = 225
	k = O
	goto e
d:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am <= 1073741823 {
		goto J
	}
	q = c
	r = f
	goto h
B:
	ai = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ai != 0 {
		h = ai
		N = g
		goto D
	}
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto d
	}
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = Fn3083(m, aj, a1)
	a = m.M
	if a2 != 0 {
		goto K
	}
	i = f
	p = d
	j = 222
	k = 0
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
	L = K
	goto o
C:
	if ae <= g {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		L = J
		goto o
	}
	K = J
	ah = ag
	goto n
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
J:
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	Q = an
	C = c
	D = f
	goto F
E:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[129])))
	ar = m.Env.PySequence_Contains(m, s, a4)
	a = m.M
	if !(0 <= ar) {
		i = h
		p = d
		j = aq
		k = s
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if ar == 1 {
		goto L
	}
	e = h
j:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ax <= B {
		goto t
	}
	if B <= ax>>1 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a8+B<<2))) = e
	g = N
	f = e
	goto m
L:
	a5 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[130])))
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		A = P
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[130])))
	A = a7
N:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		e = A
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		e = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = A
	goto j
t:
	a9 = m.Env.PyList_Append(m, c, e)
	a = m.M
	if a9 != -1 {
		g = N
		f = e
		goto m
	}
	goto q
	goto q
}
func Fn3911(m *base.Module, l0 int32) {
	a := m.M
	var aG, aH, aI, aJ, aK, aL, aM, b, D, E, c, F, G, d, H, I int32
	var e, J, K, f, L, N, g, O, P, h, Q, R, i, S, T, j int32
	var U, V, k, W, X, l, Y, Z, n, aa, ab, o, ac, ad, p, ae int32
	var af, q, ag, ah, r, ai, aj, s, ak, al, t, am, an, u, ao, ap int32
	var v, aq, ar, w, as, at, x, au, av, y, aw, ax, z, ay, az, A int32
	var aA, aB, B, aC, aD, aN, aE, C, aO, aF, aP int32
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+196))
	if aH == 0 {
		goto a
	}
	aI = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aI != 0 {
		goto a
	}
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	if aL != aJ+2002 {
		goto a
	}
	aM = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aM != 0 {
		goto B
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto A
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	if aD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	aN = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[131])))
	if 7 < C {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if aO != 112 {
		goto C
	}
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[131]))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(aF+943860+C<<2+2528))) = l0
	return
B:
	return
C:
	aP = *(*int32)(unsafe.Add(a, uint32(aE)+160))
	m.T0[aP].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto B
}
func Fn4030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, N, aC, s, O, B, P, C, Q, D, aD, aE, E, R, F int32
	var S, t, aF, aG, aH, G, aI, aJ, T, H, I, U, aK, V, W, J int32
	var h, i, aL, aM, aN, aO, X, Y, u, K, L, Z, aP, aa, ab, l int32
	var aQ, aR, ac, ad, ae, af, ag, c, ah, ai, v, d, aj, aS, aT, aU int32
	var ak, aV, aW, aX, n, al, aY, aZ, a0, a1, e, o, p, am, an, j int32
	var k, ao, g, f, ap, aq, w, ar, as, x, at, au, q, y, a2, a3 int32
	var a4, z, av, aw, A, ax, ay, az, r int32
	var a5, aA int64
	_, _, _ = aH, aQ, a4
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	a5 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 43162
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29282
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, t+107279, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	az = m.G1
	Fn3811(m, az+43133, 5115, az+1634)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 43162
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29282
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, y+107279, b+32)
	a = m.M
	goto c
t:
	q = h + 2
	goto b
u:
	q = h + 3
	goto b
f:
	Y = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[134])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[135])))
	if Z < 1 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aP != 16 {
		goto n
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[135]))) = ab
	l = *(*int32)(unsafe.Add(a, uint32(aa+943860+ab<<2)+2672))
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l))) = aA
	aQ = m.Env.PyObject_Init(m, l, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	c = l
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ai {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ai + 1
x:
	v = 5156
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		j = v
		k = c
		goto a
	}
	aj = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[136])))
	aT = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[137])))
	aU = m.Env.PyDict_SetItem(m, d, aS, aT)
	a = m.M
	if aU < 0 {
		goto i
	}
	ak = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[138])))
	aW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[137])))
	aX = m.Env.PyDict_SetItem(m, d, aV, aW)
	a = m.M
	if aX < 0 {
		goto i
	}
	n = m.G1
	al = 0
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[139])))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[141])))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[142])))
	e = Fn3795(m, n+767268, al, aY, c, aZ, a0, a1)
	a = m.M
	if e == al {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		g = c
		f = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		g = c
		f = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		g = c
		f = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = c
	f = e
g:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		r = f
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		r = f
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
		r = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = f
	goto e
p:
	T = (2 - l2) & 3
	if T == 0 {
		J = l2
		goto y
	}
	H = l2
	I = b + 72 + l2<<2
	U = T
z:
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if aK == 0 {
		q = H
		goto b
	}
	V = H + 1
	W = U + -1
	if W != 0 {
		H = V
		I = I + 4
		U = W
		goto z
	}
	J = V
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = J
	i = b + 72 + J<<2
A:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if aL == 0 {
		q = h
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aM != 0 {
		goto B
	}
	q = h + 1
	goto b
q:
	G = 0
	aI = m.G1
	aJ = Fn3972(m, l3, O, b+56, G, b+72, l2, s, aI+43162, G)
	a = m.M
	if aJ < G {
		goto c
	}
	goto p
l:
	if l2 != 2 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = 0
	aD = m.G1
	aE = Fn3972(m, l3, O, b+56, D, b+72, l2, s, aD+43162, D)
	a = m.M
	if aE < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
B:
	aN = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aN == 0 {
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aO == 0 {
		goto u
	}
	X = h + 4
	if X != 2 {
		h = X
		i = i + 16
		goto A
	}
	goto f
a:
	ao = m.G1
	Fn3811(m, ao+43133, j, ao+1634)
	a = m.M
	g = k
	f = 0
	goto g
n:
	aR = *(*int32)(unsafe.Add(a, uint32(u)+152))
	ac = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if ac != 0 {
		c = ac
		goto v
	}
	ad = 5115
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		j = ad
		k = ae
		goto a
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	j = ad
	k = ag
	goto a
i:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		j = v
		k = c
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		j = v
		k = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = v
	k = c
	goto a
}
func Fn4075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, aT, aU, P, aV, aW, aX, aY, Q, c, R, aZ, d, a0, a1 int32
	var a2, a3, S, a4, T, z, U, A, B, V, W, C, X, a5, i, Y int32
	var D, E, Z, a6, aa, F, f, a7, a8, a9, r, G, ab, H, ac, ba int32
	var ad, I, ae, bb, af, j, J, bc, K, bd, ag, ah, ai, s, aj, ak int32
	var be, al, bf, am, bg, bh, bi, an, bj, bk, bl, k, ao, ap, bm, aq int32
	var ar, t, as, at, g, au, av, bn, L, u, aw, ax, bo, bp, l, ay int32
	var az, aA, aB, aC, aD, bq, aE, br, bs, bt, bu, bv, v, bw, N, aF int32
	var aG, bx, by, bz, bA, w, aH, aI, bB, bC, bD, bE, aJ, aK, bF, O int32
	var h, n, aL, aM, aN, bG, bH, bI, bJ, bK, bL, bM, bN, o, p, x int32
	var bO, y, aO, aP, q, aQ, aR, e int32
	_, _, _, _ = bl, bp, bK, bO
	aS = m.G0
	b = aS - 64
	m.G0 = b
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	if aT == 0 {
		goto y
	}
	P = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[143])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G34
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 58699
A:
	m.Env.PyErr_SetString(m, aY, P+Q)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
B:
	aZ = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if l1 == d {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if -1 < a1 {
		goto h
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if a2&64 == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < S {
		goto o
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a4&64 == 0 {
		goto o
	}
	T = 1
	if l1 == d {
		i = T
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= U {
		goto E
	}
	Y = 0
F:
	K = Y
p:
	if K == 0 {
		goto G
	}
C:
	bd = Fn4081(m, c)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == ai {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if 0 <= bd {
		goto g
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aQ = Fn4070(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 58727
	goto A
g:
	bq = m.G5
	if l3 == bq {
		v = 0
		goto j
	}
	aE = 0
	if l3 == aE {
		v = aE
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bs = m.G28
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+68548)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[143])))
	if al != bf {
		goto I
	}
	am = Fn4075(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	g = am
f:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		goto J
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bn)
	e = g
	goto b
h:
	bc = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = bc
	goto p
o:
	if S&67108864 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto K
	}
	J = 0
s:
	K = J
	goto p
c:
	Y = i
	goto F
D:
	C = l1
L:
	if C == 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if X != d {
		C = X
		goto L
	}
	i = T
	goto c
E:
	A = z + 16
	B = U + -1
N:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = base.B2i32(V == d)
	if V == d {
		i = W
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto N
	}
	i = W
	goto c
M:
	a5 = m.G23
	i = base.B2i32(d == a5)
	goto c
K:
	E = d + 16
	Z = D
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a6 {
		goto P
	}
	aa = Z + -1
	if aa != 0 {
		E = E + 4
		Z = aa
		goto O
	}
	F = 0
Q:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if -1 < a8 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a9&64 == 0 {
		goto d
	}
	r = 1
	if l1 == f {
		j = r
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto R
	}
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ab < 1 {
		goto d
	}
	H = G + 16
	ac = ab
S:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == f {
		j = r
		goto e
	}
	ad = ac + -1
	if ad == 0 {
		goto d
	}
	H = H + 4
	ac = ad
	goto S
P:
	J = 1
	goto s
e:
	J = j
	goto s
T:
	j = 0
	goto e
d:
	af = F + 1
	if af != D {
		F = af
		goto Q
	}
	goto T
R:
	I = l1
U:
	if I == 0 {
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ae != f {
		I = ae
		goto U
	}
	j = r
	goto e
V:
	bb = m.G23
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn4071(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[144])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn4075(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[145])))
	bl = m.Env.PyObject_GetOptionalAttr(m, c, bk, b+32)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		goto X
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto W
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	e = aq
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto Y
	}
	ar = 1
Z:
	t = Fn4045(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		g = t
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		g = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = t
	goto f
Y:
	ar = 2
	goto Z
J:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	bo = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = Fn4082(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn4070(m, l0, l, b+60, ay)
	a = m.M
	if l == ay {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 1 {
		e = aD
		goto b
	}
	Fn4073(m, az, aD, 0)
	a = m.M
	e = aC
	goto b
j:
	bw = m.G5
	if l2 == bw {
		goto aa
	}
	N = l2
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if aG&1073741824 == 0 {
		goto ac
	}
	if N != 0 {
		goto ad
	}
	o = l1
	p = 0
	x = aF
m:
	m.Env.PyErr_SetObject(m, x, o)
	a = m.M
	if v == 0 {
		goto ae
	}
	bO = m.Env.PyException_SetTraceback(m, o, v)
	a = m.M
ae:
	if p == 0 {
		goto a
	}
	y = p
af:
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
aa:
	N = 0
	goto ab
ac:
	if -1 < aG {
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bA&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ag
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if aH&1073741824 == 0 {
		aJ = aH
		goto v
	}
	aI = 0
	if w != l1 {
		goto ah
	}
	o = l2
	p = aI
	x = l1
	goto m
ad:
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+62056)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+48367)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, h, int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if bG&64 == 0 {
		goto ai
	}
	o = n
	p = n
	x = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	h = O
	goto n
v:
	if aJ&67108864 == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aK {
		h = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK + 1
	h = l2
	goto n
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+84))
	aJ = bE
	goto v
ag:
	bC = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bC
	goto x
ah:
	bB = m.Env.PyObject_IsSubclass(m, w, l1)
	a = m.M
	switch bB + 1 {
	case 0:
		goto a
	case 1:
		goto ak
	default:
		o = l2
		p = aI
		x = w
		goto m
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bF = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bF
	goto x
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	bH = m.G1
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+97449, b)
	a = m.M
	y = n
	goto af
H:
	Fn4073(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn5039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aE, b, L, j, N, x, O, y, P, z, Q, aF, aG, A, R int32
	var B, S, C, T, k, aH, aI, aJ, aK, aL, U, V, D, E, aM, F int32
	var G, e, f, aN, aO, aP, aQ, W, X, l, H, I, J, Y, aR, Z int32
	var aa, n, aS, aT, ab, ac, ad, ae, c, af, ag, ah, aU, o, aV, aW int32
	var ai, aX, p, aj, ak, g, al, am, an, ao, ap, aq, d, q, ar, as int32
	var r, at, au, s, av, aw, h, t, aY, aZ, a0, u, ax, ay, v, az int32
	var aA, w, aB, aC, aD, i int32
	var a1, a2 int64
	_, _, _ = aJ, aS, a0
	K = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == K {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 23169
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29282
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, k+107279, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aD = m.G1
	Fn4659(m, aD+23142, 1300, aD+1823)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 23169
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+107279, b+32)
	a = m.M
	goto b
u:
	h = f + 2
	goto a
v:
	h = f + 3
	goto a
w:
	h = l2 + E
	goto a
e:
	X = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[148])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[149])))
	if Y < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aR != 104 {
		goto o
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[149]))) = aa
	n = *(*int32)(unsafe.Add(a, uint32(Z+950452+aa<<2)+uint32(_consts[150])))
	base.MemoryFill(m, n, int32(0), int32(104))
	aS = m.Env.PyObject_Init(m, n, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = I
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
A:
	aU = m.G2
	o = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[151])))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152])))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[153])))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
	p = Fn4943(m, aV, aU+2567, aW, c, ai, ai, aX)
	a = m.M
	if p == 0 {
		g = c
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = p
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		i = d
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		i = d
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = d
	goto d
q:
	U = 3
	V = l2 & U
	if V == U {
		G = l2
		goto B
	}
	D = b + 80 + l2<<2
	E = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if aM == 0 {
		goto w
	}
	F = E + 1
	if V^F != 3 {
		D = D + 4
		E = F
		goto C
	}
	G = l2 + F
B:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + G<<2
	f = G
D:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN == 0 {
		h = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aO != 0 {
		goto E
	}
	h = f + 1
	goto a
r:
	aK = m.G1
	aL = Fn4926(m, l3, N, b+64, b+80, l2, j, aK+23169)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aF = m.G1
	aG = Fn4926(m, l3, N, b+64, b+80, l2, j, aF+23169)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aQ == 0 {
		goto v
	}
	W = f + 4
	if W != 3 {
		e = e + 16
		f = W
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	d = aq
	goto f
i:
	al = m.G1
	Fn4659(m, al+23142, 1300, al+1823)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		d = 0
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	ao = 0
	if an != 0 {
		d = ao
		goto f
	}
	ap = g
	aq = ao
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+152))
	ab = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto x
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		g = ac
		goto i
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	g = ae
	goto i
}
func Fn5195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, aT, aU, P, aV, aW, aX, aY, Q, c, R, aZ, d, a0, a1 int32
	var a2, a3, S, a4, T, z, U, A, B, V, W, C, X, a5, i, Y int32
	var D, E, Z, a6, aa, F, f, a7, a8, a9, r, G, ab, H, ac, ba int32
	var ad, I, ae, bb, af, j, J, bc, K, bd, ag, ah, ai, s, aj, ak int32
	var be, al, bf, am, bg, bh, bi, an, bj, bk, bl, k, ao, ap, bm, aq int32
	var ar, t, as, at, g, au, av, bn, L, u, aw, ax, bo, bp, l, ay int32
	var az, aA, aB, aC, aD, bq, aE, br, bs, bt, bu, bv, v, bw, N, aF int32
	var aG, bx, by, bz, bA, w, aH, aI, bB, bC, bD, bE, aJ, aK, bF, O int32
	var h, n, aL, aM, aN, bG, bH, bI, bJ, bK, bL, bM, bN, o, p, x int32
	var bO, y, aO, aP, q, aQ, aR, e int32
	_, _, _, _ = bl, bp, bK, bO
	aS = m.G0
	b = aS - 64
	m.G0 = b
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	if aT == 0 {
		goto y
	}
	P = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[155])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G34
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 58699
A:
	m.Env.PyErr_SetString(m, aY, P+Q)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
B:
	aZ = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if l1 == d {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if -1 < a1 {
		goto h
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if a2&64 == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < S {
		goto o
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a4&64 == 0 {
		goto o
	}
	T = 1
	if l1 == d {
		i = T
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= U {
		goto E
	}
	Y = 0
F:
	K = Y
p:
	if K == 0 {
		goto G
	}
C:
	bd = Fn5202(m, c)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == ai {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if 0 <= bd {
		goto g
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aQ = Fn5190(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 58727
	goto A
g:
	bq = m.G5
	if l3 == bq {
		v = 0
		goto j
	}
	aE = 0
	if l3 == aE {
		v = aE
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bs = m.G28
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+68548)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[155])))
	if al != bf {
		goto I
	}
	am = Fn5195(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	g = am
f:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		goto J
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bn)
	e = g
	goto b
h:
	bc = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = bc
	goto p
o:
	if S&67108864 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto K
	}
	J = 0
s:
	K = J
	goto p
c:
	Y = i
	goto F
D:
	C = l1
L:
	if C == 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if X != d {
		C = X
		goto L
	}
	i = T
	goto c
E:
	A = z + 16
	B = U + -1
N:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = base.B2i32(V == d)
	if V == d {
		i = W
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto N
	}
	i = W
	goto c
M:
	a5 = m.G23
	i = base.B2i32(d == a5)
	goto c
K:
	E = d + 16
	Z = D
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a6 {
		goto P
	}
	aa = Z + -1
	if aa != 0 {
		E = E + 4
		Z = aa
		goto O
	}
	F = 0
Q:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if -1 < a8 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a9&64 == 0 {
		goto d
	}
	r = 1
	if l1 == f {
		j = r
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto R
	}
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ab < 1 {
		goto d
	}
	H = G + 16
	ac = ab
S:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == f {
		j = r
		goto e
	}
	ad = ac + -1
	if ad == 0 {
		goto d
	}
	H = H + 4
	ac = ad
	goto S
P:
	J = 1
	goto s
e:
	J = j
	goto s
T:
	j = 0
	goto e
d:
	af = F + 1
	if af != D {
		F = af
		goto Q
	}
	goto T
R:
	I = l1
U:
	if I == 0 {
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ae != f {
		I = ae
		goto U
	}
	j = r
	goto e
V:
	bb = m.G23
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn5191(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[156])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn5195(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[157])))
	bl = m.Env.PyObject_GetOptionalAttr(m, c, bk, b+32)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		goto X
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto W
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	e = aq
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto Y
	}
	ar = 1
Z:
	t = Fn5198(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		g = t
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		g = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = t
	goto f
Y:
	ar = 2
	goto Z
J:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	bo = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = Fn5203(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn5190(m, l0, l, b+60, ay)
	a = m.M
	if l == ay {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 1 {
		e = aD
		goto b
	}
	Fn5193(m, az, aD, 0)
	a = m.M
	e = aC
	goto b
j:
	bw = m.G5
	if l2 == bw {
		goto aa
	}
	N = l2
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if aG&1073741824 == 0 {
		goto ac
	}
	if N != 0 {
		goto ad
	}
	o = l1
	p = 0
	x = aF
m:
	m.Env.PyErr_SetObject(m, x, o)
	a = m.M
	if v == 0 {
		goto ae
	}
	bO = m.Env.PyException_SetTraceback(m, o, v)
	a = m.M
ae:
	if p == 0 {
		goto a
	}
	y = p
af:
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
aa:
	N = 0
	goto ab
ac:
	if -1 < aG {
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bA&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ag
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if aH&1073741824 == 0 {
		aJ = aH
		goto v
	}
	aI = 0
	if w != l1 {
		goto ah
	}
	o = l2
	p = aI
	x = l1
	goto m
ad:
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+62056)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+48367)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, h, int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if bG&64 == 0 {
		goto ai
	}
	o = n
	p = n
	x = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	h = O
	goto n
v:
	if aJ&67108864 == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aK {
		h = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK + 1
	h = l2
	goto n
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+84))
	aJ = bE
	goto v
ag:
	bC = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bC
	goto x
ah:
	bB = m.Env.PyObject_IsSubclass(m, w, l1)
	a = m.M
	switch bB + 1 {
	case 0:
		goto a
	case 1:
		goto ak
	default:
		o = l2
		p = aI
		x = w
		goto m
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bF = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bF
	goto x
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	bH = m.G1
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+97449, b)
	a = m.M
	y = n
	goto af
H:
	Fn5193(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn5283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, c, aR, aS, aT, L, aU, aV, aW, N, aX, C, aY, u, O, P int32
	var aZ, a0, a1, Q, b, n, A, d, R, a2, D, a3, v, S, T, a4 int32
	var a5, a6, U, e, o, V, E, a7, a8, w, W, X, a9, ba, F, G int32
	var Y, Z, aa, ab, ac, x, p, ad, q, ae, af, ag, ah, ai, aj, ak int32
	var bb, bc, bd, al, am, be, bf, H, I, an, ao, ap, aq, f, g, ar int32
	var as, at, bg, l, au, av, aw, ax, ay, az, aA, aB, aC, aD, B, y int32
	var aE, aF, i, j, k, r, s, t, z, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, h, J, bh, aO, K, aP int32
	aQ = m.G0
	c = aQ - 16
	m.G0 = c
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aR != 0 {
		aP = 0
		goto v
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = m.G5
	if l2 == aT {
		goto w
	}
	L = 20
	if l2 == 0 {
		h = L
		goto a
	}
	aU = m.G1
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+68829)
	a = m.M
	h = L
a:
	J = 0
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bh == J {
		K = J
		goto g
	}
	aO = m.G1
	Fn5280(m)
	a = m.M
	Fn5172(m, aO+42943, h, aO+1420)
	a = m.M
	K = J
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5182(m, l0)
	a = m.M
	aP = K
v:
	m.G0 = c + 16
	return aP
w:
	N = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[158])))
	C = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[159])))
	aY = *(*int32)(unsafe.Add(a, uint32(C)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, aX, C, aY)
	a = m.M
	if u == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < O {
		b = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
	b = u
h:
	n = 25
	A = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == A {
		i = A
		j = n
		k = b
		goto b
	}
	R = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[158])))
	D = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[160])))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, a2, D, a3)
	a = m.M
	if v == 0 {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < S {
		e = v
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = S + 1
	e = v
i:
	o = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = V + 1
z:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	w = m.Env.PyObject_VectorcallMethod(m, a8, c+4, int32(-2147483647), E)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if w == 0 {
		r = E
		s = e
		t = n
		z = b
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ba = m.G32
	if a9 == ba {
		goto A
	}
	ac = c + 8
	x = e
	p = 0
	ad = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	q = Fn5198(m, x, ac, ad)
	a = m.M
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ah
	if ah != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aj
	if aj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if q != 0 {
		goto C
	}
	i = 0
	j = n
	k = b
b:
	r = i
	s = 0
	t = j
	z = k
k:
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	if d == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if r == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	if s == 0 {
		h = t
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		h = t
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		h = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = t
	goto a
x:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto o
	}
	aZ = m.G20
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, P, a0)
	a = m.M
	if a1 != 0 {
		goto D
	}
	h = 23
	goto a
o:
	Q = Fn5214(m, C)
	a = m.M
	if Q != 0 {
		b = Q
		goto h
	}
	h = 23
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
y:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto E
	}
	a4 = m.G20
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, T, a5)
	a = m.M
	if a6 == 0 {
		i = A
		j = n
		k = b
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	U = Fn5214(m, D)
	a = m.M
	if U == 0 {
		i = A
		j = n
		k = b
		goto b
	}
	e = U
	goto i
A:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
F:
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
G:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ac = c + 4
	x = F
	p = G
	ad = 2
	goto B
C:
	ak = 0
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[162])))
	bd = m.Env.PyDict_SetItem(m, d, bc, q)
	a = m.M
	if bd < ak {
		r = q
		s = ak
		t = n
		z = b
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = m.G32
	if be == bf {
		goto H
	}
	f = 0
	g = b
	ar = c + 8
	as = -2147483648
I:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	at = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bg
	l = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[164])))
	if l == 0 {
		goto J
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 1
K:
	av = m.Env.PyObject_Vectorcall(m, g, ar, as, l)
	a = m.M
	if f == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto s
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if av != 0 {
		K = av
		goto g
	}
	h = 23
	goto a
H:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = an + 1
L:
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ao {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ao + 1
M:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	f = I
	g = H
	ar = c + 4
	as = 1
	goto I
J:
	B = 23
	y = 0
	if f == y {
		i = y
		j = B
		k = g
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		i = y
		j = B
		k = g
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		i = y
		j = B
		k = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = y
	j = B
	k = g
	goto b
}
func Fn5413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, aT, aU, P, aV, aW, aX, aY, Q, c, R, aZ, d, a0, a1 int32
	var a2, a3, S, a4, T, z, U, A, B, V, W, C, X, a5, i, Y int32
	var D, E, Z, a6, aa, F, f, a7, a8, a9, r, G, ab, H, ac, ba int32
	var ad, I, ae, bb, af, j, J, bc, K, bd, ag, ah, ai, s, aj, ak int32
	var be, al, bf, am, bg, bh, bi, an, bj, bk, bl, k, ao, ap, bm, aq int32
	var ar, t, as, at, g, au, av, bn, L, u, aw, ax, bo, bp, l, ay int32
	var az, aA, aB, aC, aD, bq, aE, br, bs, bt, bu, bv, v, bw, N, aF int32
	var aG, bx, by, bz, bA, w, aH, aI, bB, bC, bD, bE, aJ, aK, bF, O int32
	var h, n, aL, aM, aN, bG, bH, bI, bJ, bK, bL, bM, bN, o, p, x int32
	var bO, y, aO, aP, q, aQ, aR, e int32
	_, _, _, _ = bl, bp, bK, bO
	aS = m.G0
	b = aS - 64
	m.G0 = b
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	if aT == 0 {
		goto y
	}
	P = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[165])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G34
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 58699
A:
	m.Env.PyErr_SetString(m, aY, P+Q)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
B:
	aZ = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if l1 == d {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if -1 < a1 {
		goto h
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if a2&64 == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < S {
		goto o
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a4&64 == 0 {
		goto o
	}
	T = 1
	if l1 == d {
		i = T
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= U {
		goto E
	}
	Y = 0
F:
	K = Y
p:
	if K == 0 {
		goto G
	}
C:
	bd = Fn5420(m, c)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == ai {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if 0 <= bd {
		goto g
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aQ = Fn5408(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 58727
	goto A
g:
	bq = m.G5
	if l3 == bq {
		v = 0
		goto j
	}
	aE = 0
	if l3 == aE {
		v = aE
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bs = m.G28
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+68548)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[165])))
	if al != bf {
		goto I
	}
	am = Fn5413(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	g = am
f:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		goto J
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bn)
	e = g
	goto b
h:
	bc = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = bc
	goto p
o:
	if S&67108864 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto K
	}
	J = 0
s:
	K = J
	goto p
c:
	Y = i
	goto F
D:
	C = l1
L:
	if C == 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if X != d {
		C = X
		goto L
	}
	i = T
	goto c
E:
	A = z + 16
	B = U + -1
N:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = base.B2i32(V == d)
	if V == d {
		i = W
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto N
	}
	i = W
	goto c
M:
	a5 = m.G23
	i = base.B2i32(d == a5)
	goto c
K:
	E = d + 16
	Z = D
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a6 {
		goto P
	}
	aa = Z + -1
	if aa != 0 {
		E = E + 4
		Z = aa
		goto O
	}
	F = 0
Q:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if -1 < a8 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a9&64 == 0 {
		goto d
	}
	r = 1
	if l1 == f {
		j = r
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto R
	}
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ab < 1 {
		goto d
	}
	H = G + 16
	ac = ab
S:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == f {
		j = r
		goto e
	}
	ad = ac + -1
	if ad == 0 {
		goto d
	}
	H = H + 4
	ac = ad
	goto S
P:
	J = 1
	goto s
e:
	J = j
	goto s
T:
	j = 0
	goto e
d:
	af = F + 1
	if af != D {
		F = af
		goto Q
	}
	goto T
R:
	I = l1
U:
	if I == 0 {
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ae != f {
		I = ae
		goto U
	}
	j = r
	goto e
V:
	bb = m.G23
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn5409(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[166])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn5413(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[167])))
	bl = m.Env.PyObject_GetOptionalAttr(m, c, bk, b+32)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		goto X
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto W
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	e = aq
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto Y
	}
	ar = 1
Z:
	t = Fn5416(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		g = t
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		g = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = t
	goto f
Y:
	ar = 2
	goto Z
J:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	bo = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = Fn5421(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn5408(m, l0, l, b+60, ay)
	a = m.M
	if l == ay {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 1 {
		e = aD
		goto b
	}
	Fn5411(m, az, aD, 0)
	a = m.M
	e = aC
	goto b
j:
	bw = m.G5
	if l2 == bw {
		goto aa
	}
	N = l2
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if aG&1073741824 == 0 {
		goto ac
	}
	if N != 0 {
		goto ad
	}
	o = l1
	p = 0
	x = aF
m:
	m.Env.PyErr_SetObject(m, x, o)
	a = m.M
	if v == 0 {
		goto ae
	}
	bO = m.Env.PyException_SetTraceback(m, o, v)
	a = m.M
ae:
	if p == 0 {
		goto a
	}
	y = p
af:
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
aa:
	N = 0
	goto ab
ac:
	if -1 < aG {
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bA&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ag
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if aH&1073741824 == 0 {
		aJ = aH
		goto v
	}
	aI = 0
	if w != l1 {
		goto ah
	}
	o = l2
	p = aI
	x = l1
	goto m
ad:
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+62056)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+48367)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, h, int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if bG&64 == 0 {
		goto ai
	}
	o = n
	p = n
	x = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	h = O
	goto n
v:
	if aJ&67108864 == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aK {
		h = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK + 1
	h = l2
	goto n
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+84))
	aJ = bE
	goto v
ag:
	bC = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bC
	goto x
ah:
	bB = m.Env.PyObject_IsSubclass(m, w, l1)
	a = m.M
	switch bB + 1 {
	case 0:
		goto a
	case 1:
		goto ak
	default:
		o = l2
		p = aI
		x = w
		goto m
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bF = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bF
	goto x
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	bH = m.G1
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+97449, b)
	a = m.M
	y = n
	goto af
H:
	Fn5411(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn5845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, z, aA, t, A, aB, aC, c, aD, B, C, aE, aF, aG, aH int32
	var aI, D, E, u, aJ, aK, aL, aM, aN, F, aO, G, aP, aQ, d, H int32
	var aR, aS, aT, aU, I, J, K, L, aV, n, aW, N, aX, aY, v, aZ int32
	var O, a0, a1, f, o, a2, P, a3, Q, a4, a5, e, p, R, a6, S int32
	var a7, T, a8, a9, U, ba, bb, bc, bd, V, W, g, X, Y, Z, aa int32
	var be, bf, ab, ac, w, ad, ae, af, ag, ah, ai, aj, ak, q, bg, bh int32
	var bi, al, am, an, x, y, ao, ap, aq, h, ar, j, k, as, at, i int32
	var r, au, av, s, aw, ax, ay, l int32
	var bj int64
	_, _, _ = aI, aM, bi
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	A = 0
	aB = m.G1
	aC = Fn5817(m, l3, l1+l2<<2, b+56, b+72, A, t, aB+640)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aC < A {
		goto q
	}
	if c != 0 {
		goto r
	}
	B = b + 56
s:
	C = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 640
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, C+97391, b+48)
	a = m.M
q:
	if c == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ay = m.G1
	Fn5720(m, ay+618, 273, ay+1906)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = i
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		l = i
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = i
	goto c
e:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		i = k
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		i = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = k
	goto d
a:
	ar = m.G1
	Fn5720(m, ar+618, h, ar+1906)
	a = m.M
	j = c
	k = 0
	goto e
h:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5720(m, ao+618, y, ao+1906)
	a = m.M
	aq = 0
	if ap != 0 {
		j = ap
		k = aq
		goto e
	}
	i = aq
	goto d
f:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		h = o
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	an = 276
	if am != 0 {
		h = an
		goto a
	}
	x = e
	y = an
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 640
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 29282
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, q+107279, b+16)
	a = m.M
	goto b
t:
	aN = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[171])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if G == 0 {
		goto u
	}
	aP = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	d = aP
v:
	H = 274
	if d == 0 {
		h = H
		goto a
	}
	aR = m.G26
	if d == aR {
		goto l
	}
	aS = m.G14
	if d == aS {
		goto l
	}
	aT = m.G5
	if d != aT {
		goto w
	}
l:
	aU = m.G26
	J = base.B2i32(d == aU)
x:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if J == 0 {
		goto y
	}
	aW = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[171])))
	if n == 0 {
		goto z
	}
	aX = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	v = aX
A:
	if v != 0 {
		j = c
		k = v
		goto e
	}
	h = 275
	goto a
j:
	if l2 != 0 {
		goto k
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 640
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, u+97391, b)
	a = m.M
	goto b
r:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD != 0 {
		goto t
	}
	B = b + 56 | 4
	goto s
u:
	aQ = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	d = aQ
	goto v
B:
	if 1073741823 < p {
		h = o
		goto a
	}
	aj = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	ak = 276
	if aj == 0 {
		x = f
		y = ak
		goto h
	}
	h = ak
	goto a
C:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		h = H
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	ai = 274
	if ah != 0 {
		h = ai
		goto a
	}
	x = d
	y = ai
	goto h
w:
	I = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if I < 0 {
		goto C
	}
	J = I
	goto x
y:
	aZ = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[172])))
	if n == 0 {
		goto D
	}
	a0 = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	f = a0
E:
	o = 276
	if f == 0 {
		h = o
		goto a
	}
	a2 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[173])))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if Q == 0 {
		goto F
	}
	a4 = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, P)
	a = m.M
	e = a4
G:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		goto B
	}
	if 1073741823 < p {
		goto n
	}
	R = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	a6 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[174])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a7)+64))
	if T == 0 {
		goto H
	}
	a8 = m.G1
	a9 = m.Env.Py_EnterRecursiveCall(m, a8+14230)
	a = m.M
	if a9 != 0 {
		goto f
	}
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, e, S, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if U != 0 {
		g = U
		goto o
	}
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba != 0 {
		goto f
	}
	bb = m.G1
	bc = m.G24
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+53532)
	a = m.M
	goto f
z:
	aY = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	v = aY
	goto A
D:
	a1 = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	f = a1
	goto E
F:
	a5 = m.Env.PyObject_GetAttr(m, f, P)
	a = m.M
	e = a5
	goto G
o:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
I:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ab = m.Env.PyObject_VectorcallMethod(m, bf, b+56, int32(-2147483647), aa)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto i
	}
	w = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		ae = w
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad
J:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if ab == 0 {
		h = o
		goto a
	}
	j = c
	k = ab
	goto e
H:
	V = 0
	W = m.Env.PyObject_Call(m, e, S, V)
	a = m.M
	if W == V {
		goto f
	}
	g = W
	goto o
}
func Fn6979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, N, aC, s, O, B, P, C, Q, D, aD, aE, E, R, F int32
	var S, t, aF, aG, aH, G, aI, aJ, T, H, I, U, aK, V, W, J int32
	var h, i, aL, aM, aN, aO, X, Y, u, K, L, Z, aP, aa, ab, l int32
	var aQ, aR, ac, ad, ae, af, ag, c, ah, ai, v, d, aj, aS, aT, aU int32
	var ak, aV, aW, aX, n, al, aY, aZ, a0, a1, e, o, p, am, an, j int32
	var k, ao, g, f, ap, aq, w, ar, as, x, at, au, q, y, a2, a3 int32
	var a4, z, av, aw, A, ax, ay, az, r int32
	var a5, aA int64
	_, _, _ = aH, aQ, a4
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	a5 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 9734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29282
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, t+107279, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	az = m.G1
	Fn6255(m, az+9670, 7217, az+2714)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 9734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29282
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, y+107279, b+32)
	a = m.M
	goto c
t:
	q = h + 2
	goto b
u:
	q = h + 3
	goto b
f:
	Y = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[178])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[179])))
	if Z < 1 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aP != 16 {
		goto n
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[179]))) = ab
	l = *(*int32)(unsafe.Add(a, uint32(aa+965924+ab<<2)+uint32(_consts[180])))
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l))) = aA
	aQ = m.Env.PyObject_Init(m, l, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	c = l
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ai {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ai + 1
x:
	v = 7245
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		j = v
		k = c
		goto a
	}
	aj = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[181])))
	aT = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[182])))
	aU = m.Env.PyDict_SetItem(m, d, aS, aT)
	a = m.M
	if aU < 0 {
		goto i
	}
	ak = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[183])))
	aW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[182])))
	aX = m.Env.PyDict_SetItem(m, d, aV, aW)
	a = m.M
	if aX < 0 {
		goto i
	}
	n = m.G1
	al = 0
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[184])))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[185])))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[186])))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[187])))
	e = Fn6233(m, n+822796, al, aY, c, aZ, a0, a1)
	a = m.M
	if e == al {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		g = c
		f = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		g = c
		f = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		g = c
		f = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = c
	f = e
g:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		r = f
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		r = f
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
		r = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = f
	goto e
p:
	T = (2 - l2) & 3
	if T == 0 {
		J = l2
		goto y
	}
	H = l2
	I = b + 72 + l2<<2
	U = T
z:
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if aK == 0 {
		q = H
		goto b
	}
	V = H + 1
	W = U + -1
	if W != 0 {
		H = V
		I = I + 4
		U = W
		goto z
	}
	J = V
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = J
	i = b + 72 + J<<2
A:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if aL == 0 {
		q = h
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aM != 0 {
		goto B
	}
	q = h + 1
	goto b
q:
	G = 0
	aI = m.G1
	aJ = Fn6687(m, l3, O, b+56, G, b+72, l2, s, aI+9734, G)
	a = m.M
	if aJ < G {
		goto c
	}
	goto p
l:
	if l2 != 2 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = 0
	aD = m.G1
	aE = Fn6687(m, l3, O, b+56, D, b+72, l2, s, aD+9734, D)
	a = m.M
	if aE < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
B:
	aN = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aN == 0 {
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aO == 0 {
		goto u
	}
	X = h + 4
	if X != 2 {
		h = X
		i = i + 16
		goto A
	}
	goto f
a:
	ao = m.G1
	Fn6255(m, ao+9670, j, ao+2714)
	a = m.M
	g = k
	f = 0
	goto g
n:
	aR = *(*int32)(unsafe.Add(a, uint32(u)+152))
	ac = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if ac != 0 {
		c = ac
		goto v
	}
	ad = 7217
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		j = ad
		k = ae
		goto a
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	j = ad
	k = ag
	goto a
i:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		j = v
		k = c
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		j = v
		k = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = v
	k = c
	goto a
}
func Fn7114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aC, b, aD, s, F, y, G, aE, aF, aG, aH, aI, t, aJ, aK int32
	var aL, z, H, I, aM, A, aN, o, J, u, aO, aP, aQ, K, aR, aS int32
	var aT, L, c, N, aU, B, aV, p, O, P, aW, aX, aY, Q, d, R int32
	var e, S, T, aZ, a0, a1, a2, a3, C, D, U, V, W, X, j, Y int32
	var f, Z, aa, a4, l, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, v, an, ao, ap, g, h, k, i, aq, ar, as, at, au, av, n int32
	var aw, q, w, ax, ay, x, az, aA, aB, r int32
	var a5 int64
	_, _ = aL, aQ
	E = 0
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aD = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == E {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 39587
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107899
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+107279, b)
	a = m.M
b:
	aB = m.G1
	Fn7008(m, aB+39431, 31, aB+808)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = q
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		r = q
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = q
	goto d
a:
	aw = m.G1
	Fn7008(m, aw+39431, n, aw+808)
	a = m.M
	q = 0
	goto k
e:
	N = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[189])))
	B = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[191])))
	aV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aU, B, aV)
	a = m.M
	if p == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		d = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	d = p
l:
	R = 44
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto y
	}
	g = 0
	h = d
	k = c
	i = R
c:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if h == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if g == 0 {
		n = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		n = i
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		n = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = i
	goto a
z:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto n
	}
	aR = m.G20
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, K, aS)
	a = m.M
	if aT != 0 {
		goto A
	}
	n = 41
	goto a
g:
	I = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[189])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[190])))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aM, A, aN)
	a = m.M
	if o == 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		c = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
	c = o
	goto e
i:
	if l2 != 1 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto g
u:
	aG = m.G1
	aH = Fn7109(m, l3, F, b+64, b+60, l2, s, aG+39587)
	a = m.M
	if aH < 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 39587
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107899
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+107279, b+32)
	a = m.M
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	aE = m.G1
	aF = Fn7109(m, l3, F, b+64, b+60, l2, s, aE+39587)
	a = m.M
	if 0 <= aF {
		goto g
	}
	goto j
n:
	L = Fn7011(m, A)
	a = m.M
	if L != 0 {
		c = L
		goto e
	}
	n = 41
	goto a
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
o:
	ap = 0
	g = ap
	h = ap
	k = c
	i = 42
	goto c
x:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto D
	}
	aW = m.G20
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, P, aX)
	a = m.M
	if aY == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	Q = Fn7011(m, B)
	a = m.M
	if Q == 0 {
		goto o
	}
	d = Q
	goto l
y:
	S = 0
	T = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[192])))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[193])))
	a1 = m.Env.PyDict_SetItem(m, e, aZ, a0)
	a = m.M
	if a1 < S {
		g = e
		h = d
		k = c
		i = R
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G32
	if a2 == a3 {
		goto E
	}
	j = c
	Y = b + 64 | 4
	f = S
	Z = -2147483648
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	aa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	l = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[195])))
	if l == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
H:
	ac = m.Env.PyObject_Vectorcall(m, j, Y, Z, l)
	a = m.M
	if f == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if ac != 0 {
		q = ac
		goto k
	}
	n = 41
	goto a
E:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
J:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto t
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	j = C
	Y = b + 64
	f = D
	Z = 1
	goto F
G:
	v = 41
	if f == 0 {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = e
	h = d
	k = j
	i = v
	goto c
}
func Fn7425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aC, b, aD, s, F, y, G, aE, aF, aG, aH, aI, t, aJ, aK int32
	var aL, z, H, I, aM, A, aN, o, J, u, aO, aP, aQ, K, aR, aS int32
	var aT, L, c, N, aU, B, aV, p, O, P, aW, aX, aY, Q, d, R int32
	var e, S, T, aZ, a0, a1, a2, a3, C, D, U, V, W, X, j, Y int32
	var f, Z, aa, a4, l, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, v, an, ao, ap, g, h, k, i, aq, ar, as, at, au, av, n int32
	var aw, q, w, ax, ay, x, az, aA, aB, r int32
	var a5 int64
	_, _ = aL, aQ
	E = 0
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aD = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == E {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 39587
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107899
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+107279, b)
	a = m.M
b:
	aB = m.G1
	Fn7312(m, aB+39556, 401, aB+3488)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = q
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		r = q
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = q
	goto d
a:
	aw = m.G1
	Fn7312(m, aw+39556, n, aw+3488)
	a = m.M
	q = 0
	goto k
e:
	N = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[197])))
	B = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[199])))
	aV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aU, B, aV)
	a = m.M
	if p == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		d = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	d = p
l:
	R = 420
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto y
	}
	g = 0
	h = d
	k = c
	i = R
c:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if h == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if g == 0 {
		n = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		n = i
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		n = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = i
	goto a
z:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto n
	}
	aR = m.G20
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, K, aS)
	a = m.M
	if aT != 0 {
		goto A
	}
	n = 417
	goto a
g:
	I = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[197])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[198])))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aM, A, aN)
	a = m.M
	if o == 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		c = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
	c = o
	goto e
i:
	if l2 != 1 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto g
u:
	aG = m.G1
	aH = Fn7418(m, l3, F, b+64, b+60, l2, s, aG+39587)
	a = m.M
	if aH < 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 39587
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107899
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+107279, b+32)
	a = m.M
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	aE = m.G1
	aF = Fn7418(m, l3, F, b+64, b+60, l2, s, aE+39587)
	a = m.M
	if 0 <= aF {
		goto g
	}
	goto j
n:
	L = Fn7319(m, A)
	a = m.M
	if L != 0 {
		c = L
		goto e
	}
	n = 417
	goto a
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
o:
	ap = 0
	g = ap
	h = ap
	k = c
	i = 418
	goto c
x:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto D
	}
	aW = m.G20
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, P, aX)
	a = m.M
	if aY == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	Q = Fn7319(m, B)
	a = m.M
	if Q == 0 {
		goto o
	}
	d = Q
	goto l
y:
	S = 0
	T = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[200])))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[201])))
	a1 = m.Env.PyDict_SetItem(m, e, aZ, a0)
	a = m.M
	if a1 < S {
		g = e
		h = d
		k = c
		i = R
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G32
	if a2 == a3 {
		goto E
	}
	j = c
	Y = b + 64 | 4
	f = S
	Z = -2147483648
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	aa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	l = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[203])))
	if l == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
H:
	ac = m.Env.PyObject_Vectorcall(m, j, Y, Z, l)
	a = m.M
	if f == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if ac != 0 {
		q = ac
		goto k
	}
	n = 417
	goto a
E:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
J:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto t
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	j = C
	Y = b + 64
	f = D
	Z = 1
	goto F
G:
	v = 417
	if f == 0 {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = e
	h = d
	k = j
	i = v
	goto c
}
func Fn7439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, H, aF, A, B, I, C, J, aG, aH, K, aI, L, aJ, N int32
	var D, aK, q, aL, aM, aN, r, O, P, s, Q, E, F, R, aO, S int32
	var aP, T, aQ, k, aR, U, V, W, aS, aT, aU, t, X, Y, Z, d int32
	var aa, u, G, aV, aW, ab, n, c, g, ac, f, o, e, aX, ad, aY int32
	var ae, aZ, a0, af, ag, ah, a1, ai, a2, aj, a3, a4, j, a5, a6, h int32
	var ak, al, a7, am, a8, an, a9, ba, ao, v, ap, aq, ar, as, at, au int32
	var w, x, av, aw, ax, ay, i, az, l, y, aA, aB, z, aC, aD, p int32
	var bb int64
	_, _, _ = aN, aR, aU
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	bb = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto f
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 87756
	aR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto t
	}
	U = k + 7868
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if l2 < 1 {
		goto v
	}
	V = 2
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	if l2 < 1 {
		goto x
	}
	W = k + 29282
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, k+107279, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	Z = m.G1
	Fn7312(m, Z+84465, 666, Z+3488)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		p = l
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		p = l
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		p = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = l
	goto e
a:
	az = m.G1
	Fn7312(m, az+84465, i, az+3488)
	a = m.M
	l = 0
	goto h
b:
	if n == 0 {
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		e = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
	e = g
c:
	aX = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[206])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aY)+76))
	if ae == 0 {
		goto A
	}
	aZ = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, e)
	a = m.M
	af = aZ
B:
	if 0 <= af {
		goto C
	}
	w = 677
	x = e
D:
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		i = w
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aw
	if aw != 0 {
		i = w
		goto a
	}
	ax = w
	ay = x
E:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	i = ax
	goto a
j:
	aa = m.G26
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = base.B2i32(d == aa)
	if d == aa {
		n = G
		c = u
		g = d
		goto b
	}
	aV = m.G14
	if d == aV {
		n = G
		c = u
		g = d
		goto b
	}
	aW = m.G5
	if d == aW {
		n = G
		c = u
		g = d
		goto b
	}
	ab = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ab {
		n = ab
		c = u
		g = d
		goto b
	}
	i = 684
	goto a
k:
	switch l2 + -1 {
	case 0:
		E = 0
		goto n
	case 1:
		goto F
	default:
		goto s
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
l:
	aG = m.G1
	aH = Fn7418(m, l3, l1+l2<<2, b+56, b+72, l2, A, aG+87756)
	a = m.M
	if aH < 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K != 0 {
		D = K
		goto G
	}
	aI = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < L {
		goto H
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = L + 1
H:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	D = N
G:
	if l2 != 0 {
		d = D
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aK != 0 {
		d = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107899
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, q+107279, b+32)
	a = m.M
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	goto l
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	if E != 0 {
		d = E
		goto j
	}
	aO = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < S {
		goto L
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = S + 1
L:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = 0
	c = aQ
	g = T
	goto b
F:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	E = s
	goto n
t:
	U = k + 8549
	goto u
v:
	V = 1
	goto w
x:
	W = k + 107899
	goto y
z:
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	if f == 0 {
		i = 684
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	if o == 1073741823 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		e = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = f
	goto c
A:
	a0 = m.Env.PyObject_SetAttr(m, c, ad, e)
	a = m.M
	af = a0
	goto B
C:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	a1 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[206])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if aj == 0 {
		goto N
	}
	a3 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	j = a3
O:
	if j != 0 {
		goto P
	}
	i = 693
	goto a
N:
	a4 = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	j = a4
	goto O
P:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[207])))
	h = m.Env.PyUnicode_Join(m, a6, j)
	a = m.M
	if h == 0 {
		w = 693
		x = j
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	a7 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[208])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if an == 0 {
		goto Q
	}
	a9 = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, h)
	a = m.M
	ao = a9
R:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if ao < 0 {
		goto S
	}
	if 1073741823 < v {
		goto q
	}
	ap = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		l = aq
		goto h
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	l = as
	goto h
Q:
	ba = m.Env.PyObject_SetAttr(m, c, am, h)
	a = m.M
	ao = ba
	goto R
S:
	if !(v <= 1073741823) {
		i = 685
		goto a
	}
	at = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	au = 685
	if at != 0 {
		i = au
		goto a
	}
	ax = au
	ay = h
	goto E
}
func Fn7550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aC, b, aD, s, F, y, G, aE, aF, aG, aH, aI, t, aJ, aK int32
	var aL, z, H, I, aM, A, aN, o, J, u, aO, aP, aQ, K, aR, aS int32
	var aT, L, c, N, aU, B, aV, p, O, P, aW, aX, aY, Q, d, R int32
	var e, S, T, aZ, a0, a1, a2, a3, C, D, U, V, W, X, j, Y int32
	var f, Z, aa, a4, l, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, v, an, ao, ap, g, h, k, i, aq, ar, as, at, au, av, n int32
	var aw, q, w, ax, ay, x, az, aA, aB, r int32
	var a5 int64
	_, _ = aL, aQ
	E = 0
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aD = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == E {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 39587
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107899
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+107279, b)
	a = m.M
b:
	aB = m.G1
	Fn7457(m, aB+39351, 80, aB+2538)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = q
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		r = q
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = q
	goto d
a:
	aw = m.G1
	Fn7457(m, aw+39351, n, aw+2538)
	a = m.M
	q = 0
	goto k
e:
	N = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[210])))
	B = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[212])))
	aV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aU, B, aV)
	a = m.M
	if p == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		d = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	d = p
l:
	R = 84
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto y
	}
	g = 0
	h = d
	k = c
	i = R
c:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if h == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if g == 0 {
		n = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		n = i
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		n = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = i
	goto a
z:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto n
	}
	aR = m.G20
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, K, aS)
	a = m.M
	if aT != 0 {
		goto A
	}
	n = 81
	goto a
g:
	I = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[210])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[211])))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aM, A, aN)
	a = m.M
	if o == 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		c = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
	c = o
	goto e
i:
	if l2 != 1 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto g
u:
	aG = m.G1
	aH = Fn7545(m, l3, F, b+64, b+60, l2, s, aG+39587)
	a = m.M
	if aH < 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 39587
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107899
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+107279, b+32)
	a = m.M
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	aE = m.G1
	aF = Fn7545(m, l3, F, b+64, b+60, l2, s, aE+39587)
	a = m.M
	if 0 <= aF {
		goto g
	}
	goto j
n:
	L = Fn7459(m, A)
	a = m.M
	if L != 0 {
		c = L
		goto e
	}
	n = 81
	goto a
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
o:
	ap = 0
	g = ap
	h = ap
	k = c
	i = 82
	goto c
x:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto D
	}
	aW = m.G20
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, P, aX)
	a = m.M
	if aY == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	Q = Fn7459(m, B)
	a = m.M
	if Q == 0 {
		goto o
	}
	d = Q
	goto l
y:
	S = 0
	T = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[213])))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[214])))
	a1 = m.Env.PyDict_SetItem(m, e, aZ, a0)
	a = m.M
	if a1 < S {
		g = e
		h = d
		k = c
		i = R
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G32
	if a2 == a3 {
		goto E
	}
	j = c
	Y = b + 64 | 4
	f = S
	Z = -2147483648
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	aa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	l = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[216])))
	if l == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
H:
	ac = m.Env.PyObject_Vectorcall(m, j, Y, Z, l)
	a = m.M
	if f == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if ac != 0 {
		q = ac
		goto k
	}
	n = 81
	goto a
E:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
J:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto t
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	j = C
	Y = b + 64
	f = D
	Z = 1
	goto F
G:
	v = 81
	if f == 0 {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = e
	h = d
	k = j
	i = v
	goto c
}
func Fn8469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aG, b, J, y, z, K, A, L, B, N, C, aH, aI, O, aJ int32
	var P, aK, Q, k, aL, D, aM, l, R, E, F, S, G, T, aN, U int32
	var aO, V, g, aP, W, X, aQ, aR, aS, f, Y, n, H, I, Z, aT int32
	var aa, ab, d, aU, aV, ac, ad, ae, af, c, ag, ah, ai, aW, o, aX int32
	var aY, aj, aZ, p, ak, al, h, am, an, ao, ap, aq, ar, e, q, as int32
	var at, r, au, av, s, aw, ax, ay, t, a0, a1, a2, u, az, aA, v int32
	var aB, aC, w, aD, aE, aF, i int32
	var a3, a4, j int64
	_, _, _, _ = aP, aS, aU, a2
	x = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	J = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == x {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 47241
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29282
	aP = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	W = g + 7868
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 2 {
		goto w
	}
	X = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, g+107279, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aF = m.G1
	Fn8167(m, aF+47225, 286, aF+1010)
	a = m.M
	i = 0
c:
	m.G0 = b + 96
	return i
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 47241
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+107279, b+32)
	a = m.M
	goto e
a:
	Y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[219])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[220])))
	if Z < 1 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aT != 40 {
		goto p
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[220]))) = ab
	d = *(*int32)(unsafe.Add(a, uint32(aa+984276+ab<<2)+2904))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	aU = m.Env.PyObject_Init(m, d, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
B:
	aW = m.G2
	o = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[221])))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[222])))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[223])))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[224])))
	p = Fn8428(m, aX, aW+4690, aY, c, aj, aj, aZ)
	a = m.M
	if p == 0 {
		h = c
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		e = p
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al == 0 {
		aq = c
		ar = p
		goto q
	}
	e = p
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		i = e
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		i = e
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = e
	goto c
k:
	switch l2 + -2 {
	case 0:
		E = x
		goto r
	case 1:
		goto C
	default:
		goto t
	}
l:
	C = 0
	aH = m.G1
	aI = Fn8404(m, l3, l1+l2<<2, b+64, C, b+80, l2, y, aH+47241, C)
	a = m.M
	if aI < C {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O != 0 {
		k = O
		goto D
	}
	aJ = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < P {
		goto E
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = P + 1
E:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	k = Q
D:
	if 1 < uint32(l2) {
		f = k
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aL == 0 {
		ay = l2
		goto o
	}
	D = l2 + 1
	if D == 2 {
		f = k
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+80+D<<2)))
	if aM == 0 {
		ay = D
		goto o
	}
	f = k
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto m
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto n
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	if E != 0 {
		f = E
		goto a
	}
	aN = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < U {
		goto K
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = U + 1
K:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	f = V
	goto a
C:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	E = l
	goto r
u:
	W = g + 8549
	goto v
w:
	X = 2
	goto x
q:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	e = ar
	goto d
h:
	am = m.G1
	Fn8167(m, am+47225, 286, am+1010)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		e = 0
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	ap = 0
	if ao != 0 {
		e = ap
		goto d
	}
	aq = h
	ar = ap
	goto q
p:
	aV = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ac = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ac != 0 {
		c = ac
		goto y
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		h = ad
		goto h
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	h = af
	goto h
}
func Fn8878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ax, b, ay, w, x, E, az, aA, h, q, aB, aC, aD, r, F int32
	var f, G, aE, y, aF, k, H, s, aG, aH, aI, I, J, K, aJ, aK int32
	var aL, L, e, aM, N, aN, O, aO, aP, d, P, Q, aQ, R, aR, S int32
	var aS, aT, c, aU, aV, aW, T, U, aX, aY, z, aZ, A, t, V, g int32
	var a0, W, a1, X, a2, a3, i, a4, a5, B, C, Y, Z, aa, ab, j int32
	var l, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, u, an, ao, n int32
	var ap, aq, ar, as, at, o, v, au, av, aw, p int32
	var a6 int64
	_, _ = aD, aI
	D = 0
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	ay = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == D {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 89413
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107899
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, s+107279, b)
	a = m.M
b:
	aw = m.G1
	Fn8677(m, aw+89394, 943, aw+1614)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = o
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		p = o
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = o
	goto c
a:
	at = m.G1
	Fn8677(m, at+89394, 945, at+1614)
	a = m.M
	o = 0
	goto j
d:
	aM = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[228])))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if O == 0 {
		goto y
	}
	aO = m.T0[O].(func(*base.Module, int32, int32) int32)(m, e, N)
	a = m.M
	d = aO
z:
	if d == 0 {
		u = e
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aQ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[229])))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if S == 0 {
		goto A
	}
	aS = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	c = aS
B:
	if c == 0 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = m.G27
	if aU != aV {
		goto C
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aW&2 != 0 {
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T <= 1073741823 {
		goto E
	}
	g = c
e:
	a0 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[230])))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if X == 0 {
		goto F
	}
	a2 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, f, W)
	a = m.M
	i = a2
G:
	if i == 0 {
		n = g
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = m.G32
	if a4 == a5 {
		goto H
	}
	j = 0
	l = d
	ac = b + 68
	ad = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ae = Fn8663(m, l, ac, ad)
	a = m.M
	if j == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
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
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if ae == 0 {
		goto a
	}
	o = ae
	goto j
J:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto K
	}
	aJ = m.G20
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, K, aK)
	a = m.M
	if aL == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	L = Fn8673(m, y)
	a = m.M
	if L == 0 {
		goto a
	}
	e = L
	goto d
L:
	if h == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	G = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[226])))
	y = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[227])))
	aF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aE, y, aF)
	a = m.M
	if k == 0 {
		goto J
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		e = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
	e = k
	goto d
h:
	if l2 != 1 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	f = r
	goto g
i:
	az = m.G1
	aA = Fn8778(m, l3, l1+l2<<2, b+64, b+60, l2, w, az+89413)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA < 0 {
		goto L
	}
	if l2 != 0 {
		f = h
		goto g
	}
	if h != 0 {
		f = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 89413
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107899
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+107279, b+32)
	a = m.M
	goto b
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto i
y:
	aP = m.Env.PyObject_GetAttr(m, e, N)
	a = m.M
	d = aP
	goto z
n:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if n == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
m:
	n = 0
	goto n
k:
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if d == 0 {
		goto a
	}
	goto m
A:
	aT = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	c = aT
	goto B
t:
	if 1073741823 < A {
		g = t
		goto e
	}
	V = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		g = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = t
	goto e
u:
	if z == 0 {
		u = c
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aZ
	t = z
	goto t
C:
	aY = m.Env.PyNumber_Absolute(m, c)
	a = m.M
	z = aY
	goto u
D:
	aX = Fn8780(m, c)
	a = m.M
	z = aX
	goto u
E:
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	A = U
	t = c
	goto t
F:
	a3 = m.Env.PyObject_GetAttr(m, f, W)
	a = m.M
	i = a3
	goto G
H:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
O:
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
P:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto v
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	j = C
	l = B
	ac = b + 64
	ad = 3
	goto I
}
func Fn9191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ay, b, F, s, t, G, u, H, v, I, w, az, aA, aB, aC int32
	var J, aD, aE, aF, x, aG, y, K, L, z, N, A, O, aH, P, aI int32
	var aJ, f, aK, Q, R, aL, aM, aN, aO, g, S, T, U, aP, B, aQ int32
	var h, V, W, aR, aS, aT, X, c, aU, aV, C, D, Y, Z, aa, ab int32
	var i, e, ac, ad, ae, af, ag, ah, ai, aj, d, k, ak, al, l, am int32
	var an, n, ao, ap, aq, o, aW, aX, aY, p, ar, as, q, at, au, r int32
	var av, aw, ax, j int32
	var aZ, a0 int64
	_, _, _ = aK, aN, aY
	E = 0
	ay = m.G0
	b = ay - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	if l3 == E {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 88073
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 29282
	aK = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	Q = f + 7868
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if l2 < 2 {
		goto y
	}
	R = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, f+107279, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	ax = m.G1
	Fn8953(m, ax+87948, 395, ax+1770)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 88073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29282
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, o+107279, b+32)
	a = m.M
	goto d
a:
	aO = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aO != S {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		d = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = T + 1
	d = g
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 0 {
		j = d
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		j = d
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = d
	goto c
k:
	switch l2 + -2 {
	case 0:
		L = 1
		goto p
	case 1:
		goto B
	default:
		goto v
	}
l:
	w = 0
	az = m.G1
	aA = Fn9114(m, l3, l1+l2<<2, b+64, w, b+80, l2, s, az+88073, w)
	a = m.M
	if aA < w {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aB != 0 {
		goto C
	}
	aC = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < J {
		goto D
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = J + 1
D:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
C:
	if 1 < uint32(l2) {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aF == 0 {
		aq = l2
		goto o
	}
	x = l2 + 1
	if x == 2 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+80+x<<2)))
	if aG == 0 {
		aq = x
		goto o
	}
	goto a
m:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	goto l
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto m
u:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	goto n
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	if L == 0 {
		goto a
	}
	aH = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < P {
		goto J
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = P + 1
J:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	goto a
B:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	L = 0
	goto p
w:
	Q = f + 8549
	goto x
y:
	R = 2
	goto z
A:
	U = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[233])))
	B = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[234])))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aP, B, aQ)
	a = m.M
	if h == 0 {
		goto L
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		c = h
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
	c = h
q:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = m.G32
	if aU == aV {
		goto M
	}
	i = c
	e = 0
	ac = b + 68
	ad = -2147483646
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ae = Fn8941(m, i, ac, ad)
	a = m.M
	if e == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if ae != 0 {
		d = ae
		goto g
	}
s:
	aj = m.G1
	Fn8953(m, aj+87948, 398, aj+1770)
	a = m.M
	d = 0
	goto g
L:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto O
	}
	aR = m.G20
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, W, aS)
	a = m.M
	if aT == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	X = Fn8951(m, B)
	a = m.M
	if X == 0 {
		goto s
	}
	c = X
	goto q
M:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
P:
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto t
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	i = C
	e = D
	ac = b + 64
	ad = 3
	goto N
}
func Fn9478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aE, b, L, j, N, x, O, y, P, z, Q, aF, aG, A, R int32
	var B, S, C, T, k, aH, aI, aJ, aK, aL, U, V, D, E, aM, F int32
	var G, e, f, aN, aO, aP, aQ, W, X, l, H, I, J, Y, aR, Z int32
	var aa, n, aS, aT, ab, ac, ad, ae, c, af, ag, ah, aU, o, aV, aW int32
	var ai, aX, p, aj, ak, g, al, am, an, ao, ap, aq, d, q, ar, as int32
	var r, at, au, s, av, aw, h, t, aY, aZ, a0, u, ax, ay, v, az int32
	var aA, w, aB, aC, aD, i int32
	var a1, a2 int64
	_, _, _ = aJ, aS, a0
	K = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == K {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 40251
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29282
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, k+107279, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aD = m.G1
	Fn9297(m, aD+40246, 164, aD+3054)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 40251
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+107279, b+32)
	a = m.M
	goto b
u:
	h = f + 2
	goto a
v:
	h = f + 3
	goto a
w:
	h = l2 + E
	goto a
e:
	X = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[237])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[238])))
	if Y < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aR != 92 {
		goto o
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[238]))) = aa
	n = *(*int32)(unsafe.Add(a, uint32(Z+994404+aa<<2)+1628))
	base.MemoryFill(m, n, int32(0), int32(92))
	aS = m.Env.PyObject_Init(m, n, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
A:
	aU = m.G2
	o = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[239])))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[240])))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[241])))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[242])))
	p = Fn9460(m, aV, aU+5351, aW, c, ai, ai, aX)
	a = m.M
	if p == 0 {
		g = c
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = p
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		i = d
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		i = d
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = d
	goto d
q:
	U = 3
	V = l2 & U
	if V == U {
		G = l2
		goto B
	}
	D = b + 80 + l2<<2
	E = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if aM == 0 {
		goto w
	}
	F = E + 1
	if V^F != 3 {
		D = D + 4
		E = F
		goto C
	}
	G = l2 + F
B:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + G<<2
	f = G
D:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN == 0 {
		h = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aO != 0 {
		goto E
	}
	h = f + 1
	goto a
r:
	aK = m.G1
	aL = Fn9448(m, l3, N, b+64, b+80, l2, j, aK+40251)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aF = m.G1
	aG = Fn9448(m, l3, N, b+64, b+80, l2, j, aF+40251)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aQ == 0 {
		goto v
	}
	W = f + 4
	if W != 3 {
		e = e + 16
		f = W
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	d = aq
	goto f
i:
	al = m.G1
	Fn9297(m, al+40246, 164, al+3054)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		d = 0
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	ao = 0
	if an != 0 {
		d = ao
		goto f
	}
	ap = g
	aq = ao
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+152))
	ab = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto x
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		g = ac
		goto i
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	g = ae
	goto i
}
func Fn9487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, au, c, av, A, B, N, aw, ax, h, u, ay, az, aA, v, O int32
	var g, aB, P, aC, aD, aE, aF, Q, w, aG, aH, aI, R, S, aJ, x int32
	var b, aK, T, aL, aM, aN, aO, k, C, U, V, aP, W, aQ, aR, aS int32
	var aT, aU, X, aV, Y, aW, l, aX, D, d, aY, aZ, Z, a0, E, aa int32
	var a1, ab, f, a2, a3, a4, a5, a6, y, ac, ad, a7, z, F, ae, af int32
	var ag, ah, ai, n, aj, G, H, I, a8, a9, J, ak, ba, bb, o, p int32
	var q, al, bc, bd, K, e, am, an, i, ao, ap, be, bf, r, aq, j int32
	var ar, as, at, s int32
	var bg int64
	var t float64
	_, _ = aA, aI
	L = 0
	au = m.G0
	c = au - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = L
	av = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bg
	if l3 == L {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 51389
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w + 107899
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, w+107279, c)
	a = m.M
b:
	at = m.G1
	Fn9297(m, at+51384, 252, at+3054)
	a = m.M
	s = 0
f:
	m.G0 = c + 80
	return s
j:
	if g == 0 {
		s = j
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		s = j
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		s = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = j
	goto f
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	be = m.G14
	bf = m.G26
	if i != 0 {
		goto u
	}
	r = be
v:
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		j = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
	j = r
	goto j
a:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		i = e
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = e
	goto c
d:
	e = 0
	goto a
k:
	e = base.B2i32(K == 0)
	goto a
w:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = bc - bd
	goto k
e:
	Fn9265(m, p)
	a = m.M
	Fn9265(m, q)
	a = m.M
	al = m.G1
	Fn9297(m, al+51384, 253, al+3054)
	a = m.M
	j = 0
	goto j
x:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	x = 0
	b = Fn9488(m, g, x, x)
	a = m.M
	if b != 0 {
		goto y
	}
	p = 0
	q = x
	goto e
z:
	if h == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	aB = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[244])))
	aC = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aC != 0 {
		goto x
	}
	aD = m.G1
	aE = m.G19
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+72942)
	a = m.M
	Q = 0
	p = Q
	q = Q
	goto e
m:
	if l2 != 1 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		g = v
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
	g = v
	goto g
n:
	aw = m.G1
	ax = Fn9448(m, l3, l1+l2<<2, c+64, c+76, l2, A, aw+51389)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ax < 0 {
		goto z
	}
	if l2 != 0 {
		g = h
		goto g
	}
	if h != 0 {
		g = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u + 51389
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u + 107899
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, u+107279, c+32)
	a = m.M
	goto b
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = B
	goto n
y:
	aK = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[245])))
	if b == T {
		i = 1
		goto c
	}
	aL = m.G5
	if b == aL {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = m.G33
	if aM != aN {
		goto B
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aO != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = k & 32
	U = int32(uint32(k)>>2) & 7
	if U == 1 {
		goto C
	}
	if U != 2 {
		goto D
	}
	if C == 0 {
		goto E
	}
	if k&64 != 0 {
		goto F
	}
	V = 28
G:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(b+V))))
	l = aP
h:
	if l == 46 {
		i = 1
		goto c
	}
l:
	d = m.Env.PyLong_FromLong(m, aJ)
	a = m.M
	if d == 0 {
		p = b
		q = x
		goto e
	}
	aY = m.G5
	if d != aY {
		goto H
	}
	aZ = m.G5
	if b != aZ {
		goto p
	}
	e = 1
	goto a
B:
	aX = m.Env.PyObject_RichCompare(m, b, T, int32(2))
	a = m.M
	D = Fn9472(m, aX)
	a = m.M
	if 0 <= D {
		goto I
	}
	p = b
	q = 0
	goto e
D:
	if C == 0 {
		goto J
	}
	if k&64 != 0 {
		goto K
	}
	X = 28
L:
	Y = b + X
M:
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	l = aW
	goto h
E:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	l = aU
	goto h
C:
	if C == 0 {
		goto N
	}
	if k&64 != 0 {
		goto O
	}
	W = 28
P:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+W))))
	l = aQ
	goto h
F:
	V = 20
	goto G
N:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	l = aS
	goto h
O:
	W = 20
	goto P
J:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Y = aV
	goto M
K:
	X = 20
	goto L
I:
	if D != 0 {
		i = D
		goto c
	}
	goto l
q:
	p = b
	q = d
	goto e
i:
	if 0 <= o {
		e = o
		goto a
	}
	goto q
p:
	ba = m.Env.PyObject_RichCompare(m, b, d, int32(2))
	a = m.M
	bb = Fn9472(m, ba)
	a = m.M
	o = bb
	goto i
H:
	if b == d {
		e = 1
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = m.G25
	if Z != a0 {
		goto Q
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(E) {
		goto R
	}
	aa = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(t, base.F64_convert_i32_s(a1*(aa-E&3))) != 0 {
		e = aa
		goto a
	}
	goto d
Q:
	a7 = m.G27
	if Z != a7 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z != F {
		goto S
	}
	n = int32(uint32(z) >> 3)
T:
	if n == 0 {
		e = 1
		goto a
	}
	if n == 1 {
		goto w
	}
	aj = n<<2 + 8
	G = n
	H = b + aj
	I = d + aj
U:
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	J = a8 - a9
	if uint32(G) < 2 {
		K = J
		goto k
	}
	ak = -4
	if J == 0 {
		G = G + -1
		H = H + ak
		I = I + ak
		goto U
	}
	K = J
	goto k
R:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(t)<<1) {
		goto d
	}
	ab = E & 3
	if base.F64_ge(t, float64(0)) == 0 {
		goto V
	}
	if 1 < uint32(ab) {
		goto d
	}
	if base.F64_lt(t, float64(1.073741824e+09)) != 0 {
		goto d
	}
W:
	f = m.Env.PyObject_RichCompare(m, b, d, int32(2))
	a = m.M
	if f == 0 {
		goto q
	}
	a2 = m.G26
	if f == a2 {
		goto r
	}
	a3 = m.G14
	if f == a3 {
		goto r
	}
	a4 = m.G5
	if f != a4 {
		goto X
	}
r:
	a5 = m.G26
	y = base.B2i32(f == a5)
Y:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		o = y
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		o = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = y
	goto i
V:
	if ab == 0 {
		goto d
	}
	if base.F64_gt(t, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto W
X:
	a6 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	y = a6
	goto Y
S:
	ae = 3
	af = z & ae
	if af != F&ae {
		e = 0
		goto a
	}
	ag = 0
	ah = 3
	ai = int32(uint32(z) >> (uint(ah) % 32))
	if base.B2i32(ai-int32(uint32(F)>>(uint(ah)%32)) != ag)&base.B2i32(af != 1) != 0 {
		e = ag
		goto a
	}
	n = ai
	goto T
u:
	r = bf
	goto v
}
func Fn9528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, f, Q, d, R, q, S, T, U, g, V, W, X, Y, r, s int32
	var n, t, Z, u, h, v, w, e, x, aa, ab, ac, b, y, z, i int32
	var ad, ae, af, ag, A, B, C, D, o, E, ah, F, j, G, H, I int32
	var J, K, L, N, c, p, ai, O, k, l int32
	P = m.G0
	f = P - 16
	m.G0 = f
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch Q {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		l = 0
	}
c:
	m.G0 = f + 16
	return l
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9308(m, l0)
	a = m.M
	l = k
	goto c
a:
	p = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ai == p {
		k = p
		goto b
	}
	O = m.G1
	Fn9465(m)
	a = m.M
	Fn9297(m, O+15716, c, O+3054)
	a = m.M
	k = p
	goto b
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		c = i
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
d:
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		k = I
		goto b
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	k = K
	goto b
g:
	if s == 0 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		u = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = Z
q:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	l = u
	goto c
n:
	if l2 != 0 {
		goto d
	}
	c = 534
	goto a
m:
	if l2 != 0 {
		goto d
	}
	c = 532
	goto a
l:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = m.G5
	if l2 == R {
		goto r
	}
	q = 526
	if l2 == 0 {
		c = q
		goto a
	}
	S = m.G1
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+38944)
	a = m.M
	c = q
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = m.G26
	if g == V {
		goto h
	}
	W = m.G14
	if g == W {
		goto h
	}
	X = m.G5
	if g != X {
		goto s
	}
h:
	Y = m.G26
	s = base.B2i32(g == Y)
	goto g
s:
	r = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= r {
		s = r
		goto g
	}
	c = 529
	goto a
p:
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
t:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	b = m.Env.PyObject_VectorcallMethod(m, ac, f+8, int32(-2147483646), int32(0))
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	i = 533
	if b == 0 {
		c = i
		goto a
	}
	ad = m.G26
	if b == ad {
		goto j
	}
	ae = m.G14
	if b == ae {
		goto j
	}
	af = m.G5
	if b != af {
		goto u
	}
j:
	ag = m.G26
	B = base.B2i32(b == ag)
v:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto k
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	if B == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		F = o
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = ah
w:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	l = F
	goto c
u:
	A = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if A < 0 {
		goto o
	}
	B = A
	goto v
}
func Fn9609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aF, b, c, A, B, f, C, D, aG, v, w, E, F, G, aH int32
	var aI, g, H, I, J, K, L, N, O, P, Q, R, p, S, q, aJ int32
	var aK, aL, r, T, aM, x, aN, n, U, V, aO, aP, aQ, W, h, aR int32
	var aS, y, z, X, Y, Z, aa, o, k, ab, ac, d, ad, ae, af, ag int32
	var e, aT, ah, aU, aV, ai, aW, aX, aY, aZ, aj, s, ak, al, am, an int32
	var ao, ap, aq, ar, as, l, t, at, au, av, aw, ax, ay, az, u, a0 int32
	var a1, a2, aA, aB, aC, aD, aE, j int32
	var a3 int64
	_, _ = aL, a2
	i = 0
	aF = m.G0
	b = aF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == i {
		j = i
		goto b
	}
	A = 1
	if A < l2 {
		goto u
	}
	B = A
v:
	f = m.Env.PyTuple_FromArray(m, l1+4, B+-1)
	a = m.M
	if f != 0 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		j = i
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D == 0 {
		az = i
		goto i
	}
	j = i
b:
	m.G0 = b + 64
	return j
a:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aE = m.G1
	Fn9547(m, aE+5355, 162, aE+3069)
	a = m.M
	j = i
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 5363
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107899
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+107279, b+32)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = az
	goto b
w:
	aG = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto m
	}
	if l2 == 0 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
x:
	F = 1
	if l2 < F {
		goto z
	}
	G = F
A:
	aH = m.G1
	aI = Fn9599(m, l3, l1+l2<<2, b+56, c, b+52, G, v, aH+5363, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aI < 0 {
		goto B
	}
	if 0 < l2 {
		r = g
		goto e
	}
	H = (1 - l2) & 7
	if H == 0 {
		N = l2
		goto C
	}
	I = l2
	J = H
D:
	if g == 0 {
		goto l
	}
	K = I + 1
	L = J + -1
	if L != 0 {
		I = K
		J = L
		goto D
	}
	N = K
C:
	if uint32(l2+6) < 7 {
		r = g
		goto e
	}
	O = N + -1
E:
	if g == 0 {
		goto l
	}
	P = O + 8
	if P != 0 {
		O = P
		goto E
	}
	r = g
e:
	T = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[248])))
	x = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[249])))
	aN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aM, x, aN)
	a = m.M
	if n == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		h = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = U + 1
	h = n
n:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = m.G32
	if aR == aS {
		goto G
	}
	o = h
	k = 0
	ab = -2147483647
	ac = b + 60
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	d = Fn9545(m, o, ac, ab)
	a = m.M
	if k == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if d == 0 {
		goto c
	}
	e = m.Env.PyDict_Copy(m, c)
	a = m.M
	if e == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aT)+64))
	if ah == 0 {
		goto I
	}
	aU = m.G1
	aV = m.Env.Py_EnterRecursiveCall(m, aU+14230)
	a = m.M
	if aV != 0 {
		goto d
	}
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, d, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ai != 0 {
		s = ai
		goto p
	}
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW != 0 {
		goto d
	}
	aX = m.G1
	aY = m.G24
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.Env.PyErr_SetString(m, aZ, aX+53532)
	a = m.M
d:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	as = m.G1
	Fn9547(m, as+5355, 167, as+3069)
	a = m.M
	l = 0
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		j = l
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		j = l
		goto b
	}
	az = l
	goto i
u:
	B = l2
	goto v
m:
	if l2 < 1 {
		goto J
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	r = p
	goto e
z:
	G = l2
	goto A
B:
	if g == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 5363
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107899
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+107279, b)
	a = m.M
	goto a
F:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto L
	}
	aO = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, V, aP)
	a = m.M
	if aQ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	W = Fn9556(m, x)
	a = m.M
	if W == 0 {
		goto c
	}
	h = W
	goto n
G:
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
M:
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
N:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto s
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	o = y
	k = z
	ab = 2
	ac = b + 56
	goto H
p:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		l = s
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		l = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = s
	goto g
I:
	aj = m.Env.PyObject_Call(m, d, f, e)
	a = m.M
	if aj == 0 {
		goto d
	}
	s = aj
	goto p
}
func Fn10270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aw, b, ax, t, u, B, v, ay, az, g, l, aA, aB, aC, n int32
	var C, c, h, aD, aE, aF, o, aG, aH, aI, D, E, F, G, H, p int32
	var w, aJ, aK, aL, I, J, aM, aN, e, K, L, N, O, aO, aP, q int32
	var P, x, Q, R, S, T, U, aQ, V, aR, W, aS, aT, d, r, aU int32
	var aV, aW, aX, X, Y, Z, aa, aY, ab, aZ, ac, a0, a1, f, ad, ae int32
	var af, a2, a3, s, ag, y, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var i, ar, as, at, z, j, au, av, k int32
	var a4 int64
	_, _ = aC, aI
	A = 0
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	ax = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == A {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 57721
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107899
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, o+107279, b)
	a = m.M
a:
	as = m.G1
	Fn10121(m, as+57696, 466, as+1036)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
d:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		k = j
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto c
f:
	at = m.G1
	Fn10121(m, at+57696, 467, at+1036)
	a = m.M
	z = 0
	if c == z {
		k = z
		goto c
	}
	j = z
	goto d
s:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	G = b + 68
	H = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[251])))
	w = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[252])))
	if w != aJ {
		goto u
	}
	I = 24
v:
	J = *(*int32)(unsafe.Add(a, uint32(p+I)))
	if J == 0 {
		goto l
	}
	aM = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, G, -2147483646, 0)
	a = m.M
	e = aM
w:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if e == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
x:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	q = m.Env.PyObject_VectorcallMethod(m, aP, b+64, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto g
	}
	x = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		R = x
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto g
	}
	R = Q
y:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if q == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	aQ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[254])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if W == 0 {
		goto z
	}
	aS = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = aS
A:
	r = 468
	if d == 0 {
		i = r
		goto b
	}
	aU = m.G26
	if d == aU {
		goto o
	}
	aV = m.G14
	if d == aV {
		goto o
	}
	aW = m.G5
	if d != aW {
		goto B
	}
o:
	aX = m.G26
	Y = base.B2i32(d == aX)
C:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if Y == 0 {
		goto h
	}
	aY = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[254])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if ac == 0 {
		goto D
	}
	a0 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	f = a0
E:
	ad = 469
	if f == 0 {
		i = ad
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
F:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	s = m.Env.PyObject_VectorcallMethod(m, a3, b+64, int32(-2147483647), af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto i
	}
	y = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		ai = y
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah
G:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if s == 0 {
		i = ad
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		j = am
		goto d
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	j = ao
	goto d
H:
	if g == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto s
	}
	aD = m.G1
	aE = m.G6
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+53379)
	a = m.M
	goto f
j:
	if l2 != 1 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		c = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
	c = n
	goto e
k:
	v = 0
	ay = m.G1
	az = Fn10222(m, l3, l1+l2<<2, b+64, v, b+60, l2, t, ay+57721, v)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az < v {
		goto H
	}
	if l2 != 0 {
		c = g
		goto e
	}
	if g != 0 {
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 57721
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107899
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, l+107279, b+32)
	a = m.M
	goto a
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < B {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto k
l:
	aN = m.Env.PyObject_VectorcallDict(m, p, G, int32(-2147483646), int32(0))
	a = m.M
	e = aN
	goto w
u:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(w)+85)))
	if aK&8 == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)+28))
	I = aL
	goto v
z:
	aT = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = aT
	goto A
b:
	ar = m.G1
	Fn10121(m, ar+57696, i, ar+1036)
	a = m.M
	j = 0
	goto d
J:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		i = r
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		i = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = r
	goto b
B:
	X = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if X < 0 {
		goto J
	}
	Y = X
	goto C
D:
	a1 = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	f = a1
	goto E
}
func Fn10370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aF, b, aG, A, B, H, C, aH, aI, h, q, aJ, aK, aL, r int32
	var I, c, aM, J, aN, K, aO, s, aP, aQ, aR, L, N, aS, k, O int32
	var P, Q, aT, aU, R, aV, S, aW, aX, e, T, U, V, aY, D, aZ int32
	var W, a0, a1, a2, a3, l, X, Y, Z, aa, ab, ac, a4, E, ad, a5 int32
	var a6, d, a7, ae, a8, af, a9, ba, f, ag, bb, ah, bc, ai, bd, be int32
	var n, aj, ak, al, bf, am, bg, an, bh, bi, i, ao, ap, aq, F, g int32
	var ar, bj, bk, as, at, au, av, aw, ax, ay, t, u, v, o, w, az int32
	var x, y, aA, aB, j, z, aC, aD, aE, p int32
	var bl int64
	_, _ = aL, aR
	G = 0
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	aG = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == G {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 91234
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107899
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+107279, b)
	a = m.M
a:
	aE = m.G1
	Fn10121(m, aE+91207, 1575, aE+1036)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
i:
	O = 0
	if k != 0 {
		goto s
	}
	U = 1576
t:
	V = 0
	X = V
	Y = V
	Z = U
u:
	aa = 0
	t = aa
	u = X
	v = Y
	o = aa
	w = Z
d:
	Fn10088(m, u)
	a = m.M
	Fn10088(m, v)
	a = m.M
	Fn10088(m, t)
	a = m.M
	az = m.G1
	Fn10121(m, az+91207, w, az+1036)
	a = m.M
	if o == 0 {
		j = O
		goto e
	}
	x = o
	y = O
v:
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		j = y
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		j = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = y
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		p = j
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		p = j
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		p = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = j
	goto c
w:
	aS = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	k = aS
	goto i
x:
	if h == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	aM = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[255])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if K == 0 {
		goto w
	}
	aO = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	k = aO
	goto i
g:
	if l2 != 1 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	c = r
	goto f
h:
	C = 0
	aH = m.G1
	aI = Fn10222(m, l3, l1+l2<<2, b+64, C, b+76, l2, A, aH+91234, C)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aI < C {
		goto x
	}
	if l2 != 0 {
		c = h
		goto f
	}
	if h != 0 {
		c = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 91234
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107899
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+107279, b+32)
	a = m.M
	goto a
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto h
b:
	a7 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[257])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if af == 0 {
		goto A
	}
	a9 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	f = a9
B:
	ag = 1580
	if f != 0 {
		goto C
	}
	aj = 0
D:
	ax = 0
	ay = aj
E:
	t = 0
	u = ax
	v = ay
	o = d
	w = ag
	goto d
F:
	a4 = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[256])))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		d = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[256])))
	d = a6
	goto b
G:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		d = l
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		d = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = l
	goto b
H:
	aY = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[260])))
	aZ = m.G5
	if D == aZ {
		goto I
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(W)+84))
	a1 = m.G33
	if W == a1 {
		goto j
	}
	if a0&268435456 == 0 {
		goto j
	}
I:
	a2 = m.Env.PyNumber_Remainder(m, D, e)
	a = m.M
	l = a2
J:
	if l != 0 {
		goto G
	}
	X = e
	Y = 0
	Z = T
	goto u
s:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aT = m.G5
	if k == aT {
		goto F
	}
	aU = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[255])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if S == 0 {
		goto K
	}
	aW = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	e = aW
L:
	T = 1577
	if e != 0 {
		goto H
	}
	U = T
	goto t
K:
	aX = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	e = aX
	goto L
j:
	a3 = m.Env.PyUnicode_Format(m, D, e)
	a = m.M
	l = a3
	goto J
A:
	ba = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	f = ba
	goto B
M:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto l
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	bf = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[259])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if an == 0 {
		goto N
	}
	bh = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	i = bh
O:
	if i == 0 {
		goto m
	}
	ao = m.Env.PyObject_Size(m, i)
	a = m.M
	if ao == -1 {
		aw = i
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	F = m.Env.PyLong_FromSsize_t(m, ao)
	a = m.M
	if F == 0 {
		goto m
	}
	g = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if g == 0 {
		ax = n
		ay = F
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
P:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = d
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[261])))
	as = m.Env.PyUnicode_Format(m, bk, g)
	a = m.M
	if as != 0 {
		goto Q
	}
	at = 0
	t = g
	u = at
	v = at
	o = d
	w = ag
	goto d
C:
	bb = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[258])))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ai == 0 {
		goto R
	}
	bd = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	n = bd
S:
	if n != 0 {
		goto M
	}
	aj = f
	goto D
R:
	be = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	n = be
	goto S
N:
	bi = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	i = bi
	goto O
n:
	t = 0
	u = n
	v = aw
	o = d
	w = 1581
	goto d
m:
	aw = 0
	goto n
Q:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	x = d
	y = as
	goto v
}
func Fn10705(m *base.Module) int32 {
	a := m.M
	var S, b, w, c, d, T, U, V, W, X, Y, Z, aa, x, r, ab int32
	var ac, ad, ae, af, y, j, ag, ah, ai, aj, ak, al, z, s, am, an int32
	var ao, ap, aq, A, k, ar, as, at, au, av, aw, B, l, ax, ay, az int32
	var aA, aB, aC, C, n, aD, aE, aF, aG, aH, aI, D, f, aJ, aK, aL int32
	var aM, aN, aO, aP, E, o, aQ, aR, aS, aT, aU, aV, F, g, aW, aX int32
	var aY, aZ, a0, a1, a2, G, p, a3, a4, a5, a6, a7, a8, H, e, a9 int32
	var ba, bb, bc, bd, be, bf, bg, I, h, bh, bi, bj, bk, bl, bm, bn int32
	var J, q, bo, bp, bq, br, bs, bt, K, i, bu, bv, bw, bx, by, bz int32
	var bA, L, N, O, u, P, v, Q, R, t int32
	S = m.G0
	b = S - 80
	m.G0 = b
	w = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		t = w
		goto b
	}
	d = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	x = Fn10725(m, b+60, b+64, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[270]))) = x
	if x == 0 {
		goto a
	}
	r = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[267])))
	ae = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[273])))
	af = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[274])))
	y = Fn10725(m, b+56, b+64, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[275]))) = y
	if y == 0 {
		goto a
	}
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[267])))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[278])))
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[279])))
	z = Fn10725(m, b+52, b+64, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[280]))) = z
	if z == 0 {
		goto a
	}
	s = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[267])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[273])))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[274])))
	A = Fn10725(m, b+48, b+64, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[282]))) = A
	if A == 0 {
		goto a
	}
	k = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[267])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[278])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[279])))
	B = Fn10725(m, b+44, b+64, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[284]))) = B
	if B == 0 {
		goto a
	}
	l = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[267])))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[287])))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[288])))
	C = Fn10725(m, b+40, b+64, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[289]))) = C
	if C == 0 {
		goto a
	}
	n = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[267])))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[292])))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[293])))
	D = Fn10725(m, b+36, b+64, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[294]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[267])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[297])))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[298])))
	E = Fn10725(m, b+32, b+64, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[299]))) = E
	if E == 0 {
		goto a
	}
	o = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[267])))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[301])))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[302])))
	F = Fn10725(m, b+28, b+64, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[303]))) = F
	if F == 0 {
		goto a
	}
	g = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[267])))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[306])))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[307])))
	G = Fn10725(m, b+24, b+64, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[308]))) = G
	if G == 0 {
		goto a
	}
	p = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[267])))
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[310])))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[302])))
	H = Fn10725(m, b+20, b+64, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[311]))) = H
	if H == 0 {
		goto a
	}
	e = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267])))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[313])))
	I = Fn10725(m, b+16, b+64, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[314]))) = I
	if I == 0 {
		goto a
	}
	h = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[317])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[318])))
	J = Fn10725(m, b+12, b+64, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[319]))) = J
	if J == 0 {
		goto a
	}
	q = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[267])))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[321])))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[322])))
	K = Fn10725(m, b+8, b+64, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[323]))) = K
	if K == 0 {
		goto a
	}
	i = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[267])))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[325])))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[274])))
	L = Fn10725(m, b+4, b+64, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[326]))) = L
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		t = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	u = 0
	if O == u {
		R = u
		goto c
	}
	t = u
b:
	m.G0 = b + 80
	return t
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = R
	goto b
a:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		t = w
		goto b
	}
	v = -1
	Q = P + v
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		t = v
		goto b
	}
	R = v
	goto c
}
func Fn11096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aE, b, aF, v, w, G, x, aG, aH, f, r, aI, aJ, aK, s int32
	var H, y, I, aL, z, aM, i, J, t, aN, aO, aP, K, L, N, aQ int32
	var aR, aS, O, c, P, aT, A, aU, j, Q, R, aV, aW, aX, S, d int32
	var aY, T, aZ, U, a0, a1, e, V, W, a2, a3, B, C, X, Y, Z int32
	var aa, k, g, ab, ac, ad, l, ae, af, ag, ah, a4, a5, D, E, ai int32
	var aj, ak, al, n, h, am, an, ao, ap, aq, ar, as, at, au, av, o int32
	var aw, ax, ay, az, aA, p, u, aB, aC, aD, q int32
	var a6 int64
	_, _ = aK, aP
	F = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	aF = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	if l3 == F {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 14831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 107899
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+107279, b)
	a = m.M
b:
	aD = m.G1
	Fn10833(m, aD+14799, 504, aD+3421)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		q = p
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		q = p
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = p
	goto c
a:
	aA = m.G1
	Fn10833(m, aA+14799, 511, aA+3421)
	a = m.M
	p = 0
	goto k
d:
	P = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[328])))
	A = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[330])))
	aU = *(*int32)(unsafe.Add(a, uint32(A)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aT, A, aU)
	a = m.M
	if j == 0 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
	d = j
l:
	aY = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[331])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if U == 0 {
		goto x
	}
	a0 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	e = a0
y:
	if e == 0 {
		o = d
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = m.G32
	if a2 == a3 {
		goto z
	}
	k = e
	g = 0
	ab = b + 60
	ac = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ad = 0
	l = Fn10825(m, k, ab, ac, ad)
	a = m.M
	if g == ad {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if l == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G32
	if a4 == a5 {
		goto B
	}
	n = c
	h = 0
	am = b + 60
	an = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ao = 0
	ap = Fn10825(m, n, am, an, ao)
	a = m.M
	if h == ao {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if ap != 0 {
		p = ap
		goto k
	}
	goto a
D:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto E
	}
	aQ = m.G20
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, N, aR)
	a = m.M
	if aS == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	O = Fn10840(m, z)
	a = m.M
	if O == 0 {
		goto a
	}
	c = O
	goto d
F:
	if f == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
h:
	I = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[328])))
	z = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[329])))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aL, z, aM)
	a = m.M
	if i == 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
	c = i
	goto d
i:
	if l2 != 1 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	y = s
	goto h
j:
	x = 0
	aG = m.G1
	aH = Fn11022(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, aG+14831, x)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < x {
		goto F
	}
	if l2 != 0 {
		y = f
		goto h
	}
	if f != 0 {
		y = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 14831
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 107899
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+107279, b+32)
	a = m.M
	goto b
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto j
m:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if o == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
f:
	o = 0
	goto m
w:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto I
	}
	aV = m.G20
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, R, aW)
	a = m.M
	if aX == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	S = Fn10840(m, A)
	a = m.M
	if S == 0 {
		goto f
	}
	d = S
	goto l
x:
	a1 = m.Env.PyObject_GetAttr(m, d, T)
	a = m.M
	e = a1
	goto y
z:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
J:
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
K:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto s
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	k = B
	g = C
	ab = b + 56
	ac = 2
	goto A
B:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ai {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ai + 1
L:
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
M:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	n = D
	h = E
	am = b + 56
	an = 2
	goto C
}
func Fn11118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aB, b, aC, v, w, E, x, aD, aE, f, q, aF, aG, aH, r int32
	var F, d, G, H, aI, aJ, k, I, J, K, aK, y, aL, l, L, s int32
	var aM, aN, aO, N, O, P, aP, aQ, aR, Q, c, aS, R, aT, S, aU int32
	var aV, h, aW, aX, z, A, T, U, V, W, n, X, i, Y, Z, e int32
	var aa, ab, ac, ad, ae, af, aY, aZ, B, C, ag, ah, ai, aj, j, ak int32
	var o, al, am, an, ao, ap, aq, ar, as, at, au, t, av, aw, ax, g int32
	var u, ay, az, aA, p int32
	var a0 int64
	_, _ = aH, aO
	D = 0
	aB = m.G0
	b = aB - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	aC = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == D {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 20201
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107899
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, s+107279, b)
	a = m.M
b:
	aA = m.G1
	Fn10833(m, aA+20169, 685, aA+3421)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		p = g
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		p = g
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		p = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = g
	goto c
t:
	ax = m.G1
	Fn10833(m, ax+20169, 686, ax+3421)
	a = m.M
	g = 0
	goto d
k:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		g = t
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		g = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = t
	goto d
a:
	au = m.G1
	Fn10833(m, au+20169, 687, au+3421)
	a = m.M
	t = 0
	goto k
e:
	aS = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[336])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if S == 0 {
		goto u
	}
	aU = m.T0[S].(func(*base.Module, int32, int32) int32)(m, d, R)
	a = m.M
	h = aU
v:
	if h == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G32
	if aW == aX {
		goto x
	}
	n = c
	X = b + 60
	i = 0
	Y = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	Z = 0
	e = Fn10825(m, n, X, Y, Z)
	a = m.M
	if i == Z {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if e == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = m.G32
	if aY == aZ {
		goto z
	}
	j = 0
	ak = b + 60
	o = e
	al = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	am = 0
	an = Fn10825(m, o, ak, al, am)
	a = m.M
	if j == am {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if an == 0 {
		goto a
	}
	t = an
	goto k
B:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto C
	}
	aP = m.G20
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, P, aQ)
	a = m.M
	if aR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	Q = Fn10840(m, y)
	a = m.M
	if Q == 0 {
		goto a
	}
	c = Q
	goto e
D:
	if f == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
E:
	H = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	k = m.Env.PyObject_VectorcallMethod(m, aJ, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto o
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if k == 0 {
		goto t
	}
	K = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[328])))
	y = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[335])))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aK, y, aL)
	a = m.M
	if l == 0 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		c = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = L + 1
	c = l
	goto e
i:
	if l2 != 1 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	d = r
	goto h
j:
	x = 0
	aD = m.G1
	aE = Fn11022(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, aD+20201, x)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE < x {
		goto D
	}
	if l2 != 0 {
		d = f
		goto h
	}
	if f != 0 {
		d = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 20201
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107899
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+107279, b+32)
	a = m.M
	goto b
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto j
u:
	aV = m.Env.PyObject_GetAttr(m, d, R)
	a = m.M
	h = aV
	goto v
w:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
x:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
H:
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	n = z
	X = b + 56
	i = A
	Y = 2
	goto y
z:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ag + 1
J:
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ah + 1
K:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	j = C
	ak = b + 56
	o = B
	al = 2
	goto A
}
func Fn12167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, F, ax, l, G, t, H, u, I, ay, az, v, J, w, K int32
	var n, aA, aB, aC, aD, aE, L, x, y, N, aF, O, P, z, d, e int32
	var aG, aH, aI, aJ, Q, aK, A, aL, B, R, aM, aN, aO, aP, f, S int32
	var aQ, C, aR, h, T, U, aS, aT, aU, V, c, aV, aW, D, E, W int32
	var X, Y, Z, aa, i, g, ab, j, ac, ad, ae, af, ag, aX, ah, ai int32
	var aj, ak, al, am, o, an, ao, p, ap, aq, k, q, aY, aZ, a0, r int32
	var ar, as, s, at, au, av int32
	var a1 int64
	_, _ = aC, a0
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	a1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto k
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto l
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 55400
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, n+107279, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	av = m.G1
	Fn11890(m, av+55375, 461, av+1278)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 55400
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, q+107279, b+32)
	a = m.M
	goto c
u:
	k = d + 2
	goto a
v:
	k = d + 3
	goto a
f:
	aK = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[339])))
	aL = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == aL {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(R)+84))
	aN = m.G33
	if R == aN {
		goto m
	}
	if aM&268435456 == 0 {
		goto m
	}
w:
	aO = m.Env.PyNumber_Remainder(m, A, B)
	a = m.M
	f = aO
x:
	if f == 0 {
		goto y
	}
	S = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[340])))
	C = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[341])))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, C, aR)
	a = m.M
	if h == 0 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		c = h
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = T + 1
	c = h
n:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = m.G32
	if aV == aW {
		goto A
	}
	aa = b + 60
	i = c
	g = 0
	ab = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	j = Fn11883(m, i, aa, ab)
	a = m.M
	if g == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if j == 0 {
		goto b
	}
	ag = 0
	aX = m.G5
	Fn11924(m, j, ag, ag, aX)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
b:
	aj = m.G1
	Fn11890(m, aj+55375, 464, aj+1278)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto e
p:
	L = (2 - l2) & 3
	if L == 0 {
		z = l2
		goto C
	}
	x = l2
	y = b + 72 + l2<<2
	N = L
D:
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if aF == 0 {
		k = x
		goto a
	}
	O = x + 1
	P = N + -1
	if P != 0 {
		x = O
		y = y + 4
		N = P
		goto D
	}
	z = O
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	d = z
	e = b + 72 + z<<2
E:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if aG == 0 {
		k = d
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aH != 0 {
		goto F
	}
	k = d + 1
	goto a
r:
	aD = m.G1
	aE = Fn12076(m, l3, G, b+56, b+72, l2, l, aD+55400)
	a = m.M
	if aE < 0 {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto f
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	ay = m.G1
	az = Fn12076(m, l3, G, b+56, b+72, l2, l, ay+55400)
	a = m.M
	if az < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
s:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto l
F:
	aI = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aI == 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aJ == 0 {
		goto v
	}
	Q = d + 4
	if Q != 2 {
		d = Q
		e = e + 16
		goto E
	}
	goto f
m:
	aP = m.Env.PyUnicode_Format(m, A, B)
	a = m.M
	f = aP
	goto x
y:
	am = m.G1
	Fn11890(m, am+55375, 463, am+1278)
	a = m.M
	goto i
z:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto K
	}
	aS = m.G20
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, U, aT)
	a = m.M
	if aU == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	V = Fn11897(m, C)
	a = m.M
	if V == 0 {
		goto b
	}
	c = V
	goto n
A:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
L:
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
M:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aa = b + 56
	i = D
	g = E
	ab = 2
	goto B
}
func Fn12544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aJ, b, D, j, E, F, U, G, V, H, W, I, X, J, Y int32
	var aK, aL, Z, k, aa, e, ab, l, ac, f, aM, K, aN, L, aO, n int32
	var ad, ae, o, af, N, O, P, ag, Q, ah, R, ai, p, aj, S, q int32
	var ak, g, aP, al, am, aQ, aR, aS, c, d, aT, aU, aV, r, s, an int32
	var ao, t, ap, aq, u, ar, as, v, at, au, w, av, aw, T, x, aW int32
	var aX, aY, y, ax, ay, z, az, aA, A, aB, aC, B, aD, aE, C, aF int32
	var aG, aH, h int32
	var aI, aZ, a0, a1 int64
	_, _, _ = aP, aS, aY
	i = 0
	aJ = m.G0
	b = aJ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	D = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == i {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto d
	}
	if E == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4644
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29282
	aP = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	al = g + 7868
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	if l2 < 3 {
		goto z
	}
	am = 5
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, g+107279, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	aH = m.G1
	Fn12438(m, aH+4631, 221, aH+2383)
	a = m.M
	h = 0
c:
	m.G0 = b + 128
	return h
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 4644
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29282
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, x+107279, b+32)
	a = m.M
	goto d
a:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r = Fn12545(m, aT, aU, aV, d, c)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		h = r
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		h = r
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		h = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	h = r
	goto c
n:
	switch l2 + -3 {
	case 0:
		N = i
		O = 0
		goto t
	case 1:
		ae = i
		goto u
	case 2:
		goto B
	default:
		goto w
	}
o:
	aK = m.G1
	aL = Fn12516(m, l3, l1+l2<<2, b+64, b+96, l2, E, aK+4644)
	a = m.M
	if aL < 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z != 0 {
		e = Z
		goto C
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	e = k
C:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ab != 0 {
		f = ab
		goto E
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	f = l
E:
	if 2 < uint32(l2) {
		c = f
		d = e
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aM != 0 {
		goto G
	}
	T = l2
	goto i
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	goto o
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto p
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto r
v:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	goto s
G:
	K = l2 + 1
	if K == 3 {
		c = f
		d = e
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+96+K<<2)))
	if aN == 0 {
		T = K
		goto i
	}
	L = l2 + 2
	if L == 3 {
		c = f
		d = e
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if aO == 0 {
		T = L
		goto i
	}
	c = f
	d = e
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	if O != 0 {
		S = O
		goto P
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	S = p
P:
	if N != 0 {
		c = N
		d = S
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	c = q
	d = S
	goto a
u:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = af + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	N = ae
	O = o
	goto t
B:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	ae = n
	goto u
x:
	al = g + 8549
	goto y
z:
	am = 3
	goto A
}
