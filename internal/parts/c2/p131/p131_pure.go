//go:build !arm64 && !amd64

package p131

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p130"
	"unsafe"
)

func Fn728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		return d
	}
	return 0
}
func Fn972(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, g, I, J, K, L, N, O, P, Q, s, e, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, t, h, ad, ae, af int32
	var ag, ah, ai, aj, ak, u, j, al, am, an, ao, ap, aq, ar, v, l int32
	var as, at, au, av, aw, ax, w, k, ay, az, aA, aB, aC, aD, aE, x int32
	var i, aF, aG, aH, aI, aJ, aK, aL, aM, y, d, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, z, f, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, A, n, a8, a9, ba, bb, bc, B, C, D, p, E, q, F int32
	var G, o int32
	var bd int64
	H = m.G0
	b = H - 96
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	g = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	s = Fn993(m, b+44, b+48, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	t = Fn993(m, b+40, b+48, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	u = Fn993(m, b+36, b+48, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24]))) = u
	if u == 0 {
		goto a
	}
	j = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	an = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	v = Fn993(m, b+32, b+48, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31]))) = v
	if v == 0 {
		goto a
	}
	l = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	w = Fn993(m, b+28, b+48, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36]))) = w
	if w == 0 {
		goto a
	}
	k = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	x = Fn993(m, b+24, b+48, aC, aD, aE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41]))) = x
	if x == 0 {
		goto a
	}
	i = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	y = Fn993(m, b+20, b+48, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48]))) = y
	if y == 0 {
		goto a
	}
	d = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	z = Fn993(m, b+16, b+48, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))) = z
	if z == 0 {
		goto a
	}
	f = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	bd = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	A = Fn993(m, b+12, b+48, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64])))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	B = Fn993(m, b+8, b+48, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66]))) = B
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		o = 0
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	p = 0
	if D == p {
		G = p
		goto c
	}
	o = p
b:
	m.G0 = b + 96
	return o
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = G
	goto b
a:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		o = r
		goto b
	}
	q = -1
	F = E + q
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		o = q
		goto b
	}
	G = q
	goto c
}
func Fn2210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, as, b, d, x, y, f, z, A, at, v, w, B, C, D, au int32
	var av, g, E, F, G, H, I, J, K, L, N, O, q, P, r, aw int32
	var ax, ay, j, az, Q, aA, R, aB, aC, h, p, aD, S, aE, T, aF int32
	var aG, c, U, V, e, aH, W, aI, aJ, X, aK, aL, aM, aN, Y, Z int32
	var aa, ab, ac, ad, k, l, ae, af, s, t, ag, ah, o, ai, aj, ak int32
	var al, am, u, aO, aP, aQ, an, ao, ap, aq, ar, n int32
	var aR int64
	_, _ = ay, aQ
	i = 0
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		n = i
		goto b
	}
	x = 1
	if x < l2 {
		goto p
	}
	y = x
q:
	f = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if f != 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		n = i
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A == 0 {
		am = i
		goto f
	}
	n = i
b:
	m.G0 = b + 80
	return n
a:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ar = m.G1
	Fn2087(m, ar+49732, 460, ar+4378)
	a = m.M
	n = i
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 49844
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 124857
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+124398, b+32)
	a = m.M
	goto a
f:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = am
	goto b
r:
	at = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	if l2 == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
s:
	C = 1
	if l2 < C {
		goto u
	}
	D = C
v:
	au = m.G1
	av = Fn2189(m, l3, l1+l2<<2, b+64, d, b+76, D, v, au+49844, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av < 0 {
		goto w
	}
	if 0 < l2 {
		j = g
		goto d
	}
	E = (1 - l2) & 7
	if E == 0 {
		J = l2
		goto x
	}
	F = l2
	G = E
y:
	if g == 0 {
		goto i
	}
	H = F + 1
	I = G + -1
	if I != 0 {
		F = H
		G = I
		goto y
	}
	J = H
x:
	if uint32(l2+6) < 7 {
		j = g
		goto d
	}
	K = J + -1
z:
	if g == 0 {
		goto i
	}
	L = K + 8
	if L != 0 {
		K = L
		goto z
	}
	j = g
d:
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[68])))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if R == 0 {
		goto A
	}
	aB = m.T0[R].(func(*base.Module, int32, int32) int32)(m, j, Q)
	a = m.M
	h = aB
B:
	p = 0
	if h == p {
		k = p
		l = p
		goto c
	}
	aD = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[69])))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if T == 0 {
		goto C
	}
	aF = m.T0[T].(func(*base.Module, int32, int32) int32)(m, h, S)
	a = m.M
	c = aF
D:
	if c != 0 {
		goto E
	}
	k = 0
	l = h
c:
	Fn2058(m, l)
	a = m.M
	Fn2058(m, k)
	a = m.M
	ae = m.G1
	Fn2087(m, ae+49732, 461, ae+4378)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		o = p
		goto e
	}
	s = af
	t = p
F:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		o = t
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		o = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	o = t
e:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		n = o
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		n = o
		goto b
	}
	am = o
	goto f
p:
	y = l2
	goto q
j:
	if l2 < 1 {
		goto G
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	j = q
	goto d
u:
	D = l2
	goto v
w:
	if g == 0 {
		goto a
	}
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
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 49844
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 124857
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, r+124398, b)
	a = m.M
	goto a
A:
	aC = m.Env.PyObject_GetAttr(m, j, Q)
	a = m.M
	h = aC
	goto B
C:
	aG = m.Env.PyObject_GetAttr(m, h, S)
	a = m.M
	c = aG
	goto D
E:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		k = c
		l = 0
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aH)+64))
	if W == 0 {
		goto I
	}
	aI = m.G1
	aJ = m.Env.Py_EnterRecursiveCall(m, aI+12755)
	a = m.M
	if aJ != 0 {
		k = c
		l = e
		goto c
	}
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if X != 0 {
		Z = X
		goto m
	}
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK != 0 {
		k = c
		l = e
		goto c
	}
	aL = m.G1
	aM = m.G20
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+51292)
	a = m.M
	k = c
	l = e
	goto c
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	s = j
	t = Z
	goto F
I:
	Y = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if Y == 0 {
		k = c
		l = e
		goto c
	}
	Z = Y
	goto m
}
func Fn2211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, av, b, c, x, y, d, z, A, aw, v, w, B, C, D, ax int32
	var ay, e, E, F, G, H, I, J, K, L, p, N, k, O, q, P int32
	var az, Q, R, g, aA, r, aB, aC, aD, S, T, aE, U, V, W, X int32
	var f, Y, Z, aa, aF, l, aG, aH, aI, aJ, aK, s, ab, ac, n, ad int32
	var ae, af, ag, ah, ai, i, t, aj, ak, al, am, an, ao, ap, u, aL int32
	var aM, aN, aq, ar, as, at, au, j int32
	var aO, o int64
	_, _, _ = aA, aD, aN
	h = 0
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == h {
		j = h
		goto b
	}
	x = 1
	if x < l2 {
		goto o
	}
	y = x
p:
	d = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if d != 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		j = h
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A == 0 {
		ap = h
		goto g
	}
	j = h
b:
	m.G0 = b + 80
	return j
a:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	au = m.G1
	Fn2087(m, au+50029, 463, au+4378)
	a = m.M
	j = h
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 50163
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 124857
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, u+124398, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = ap
	goto b
q:
	aw = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	if l2 == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
r:
	C = 1
	if l2 < C {
		goto t
	}
	D = C
u:
	ax = m.G1
	ay = Fn2189(m, l3, l1+l2<<2, b+64, c, b+76, D, v, ax+50163, 1)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay < 0 {
		goto v
	}
	if 0 < l2 {
		k = e
		goto d
	}
	E = (1 - l2) & 7
	if E == 0 {
		J = l2
		goto w
	}
	F = l2
	G = E
x:
	if e == 0 {
		goto j
	}
	H = F + 1
	I = G + -1
	if I != 0 {
		F = H
		G = I
		goto x
	}
	J = H
w:
	if uint32(l2+6) < 7 {
		k = e
		goto d
	}
	K = J + -1
y:
	if e == 0 {
		goto j
	}
	L = K + 8
	if L != 0 {
		K = L
		goto y
	}
	k = e
d:
	O = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[70])))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[71])))
	if P < 1 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if az != 40 {
		goto l
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[71]))) = R
	g = *(*int32)(unsafe.Add(a, uint32(Q+963700+R<<2)+1228))
	o = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(g))) = o
	aA = m.Env.PyObject_Init(m, g, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	f = g
z:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
C:
	aF = m.G2
	l = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74])))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[75])))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	s = Fn2213(m, aG, aF+1033, aH, f, aI, aJ, aK)
	a = m.M
	if s == 0 {
		n = f
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		i = s
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac == 0 {
		ah = f
		ai = s
		goto m
	}
	i = s
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		j = i
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		j = i
		goto b
	}
	ap = i
	goto g
o:
	y = l2
	goto p
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	i = ai
	goto c
e:
	ad = m.G1
	Fn2087(m, ad+50029, 463, ad+4378)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		i = 0
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	ag = 0
	if af != 0 {
		i = ag
		goto c
	}
	ah = n
	ai = ag
	goto m
l:
	aE = *(*int32)(unsafe.Add(a, uint32(q)+152))
	U = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if U != 0 {
		f = U
		goto z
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
v:
	if e == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 50163
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 124857
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, r+124398, b)
	a = m.M
	goto a
k:
	if l2 < 1 {
		goto D
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	k = p
	goto d
t:
	D = l2
	goto u
}
func Fn2689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, af, b, ag, v, w, z, ah, ai, i, s, aj, ak, al, t, A int32
	var d, am, B, an, C, ao, u, ap, aq, ar, D, E, as, c, l, at int32
	var au, av, aw, F, G, H, j, I, ax, J, ay, K, az, aA, h, L int32
	var N, aB, x, aC, n, O, P, aD, aE, aF, Q, e, aG, R, aH, S int32
	var aI, aJ, k, T, U, V, W, X, Y, aK, aL, o, Z, p, q, aa int32
	var ab, f, g, ac, ad, ae, r int32
	var aM int64
	_, _ = al, ar
	y = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ag = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == y {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 52345
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 124857
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, u+124398, b)
	a = m.M
a:
	ae = m.G1
	Fn2636(m, ae+52311, 60, ae+1518)
	a = m.M
	r = 0
c:
	m.G0 = b + 80
	return r
h:
	l = 0
	if c == l {
		p = l
		q = l
		goto d
	}
	at = m.G18
	if c == at {
		goto i
	}
	au = m.G17
	if c == au {
		goto i
	}
	av = m.G5
	if c != av {
		goto r
	}
i:
	aw = m.G18
	H = base.B2i32(c == aw)
s:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if H != 0 {
		goto t
	}
	if 1073741823 < j {
		goto j
	}
	I = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	ax = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[79])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if K == 0 {
		goto u
	}
	az = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	h = az
v:
	L = 0
	if h != 0 {
		goto w
	}
	p = L
	q = L
d:
	Fn2620(m, q)
	a = m.M
	Fn2620(m, p)
	a = m.M
	aa = m.G1
	Fn2636(m, aa+52311, 63, aa+1518)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		r = l
		goto c
	}
	f = ab
	g = l
b:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		r = g
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		r = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = g
	goto c
x:
	as = m.Env.PyObject_GetAttr(m, d, B)
	a = m.M
	c = as
	goto h
y:
	if i == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
e:
	am = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[78])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if C == 0 {
		goto x
	}
	ao = m.T0[C].(func(*base.Module, int32, int32) int32)(m, d, B)
	a = m.M
	c = ao
	goto h
f:
	if l2 != 1 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	d = t
	goto e
g:
	ah = m.G1
	ai = Fn2682(m, l3, l1+l2<<2, b+64, b+76, l2, v, ah+52345)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto y
	}
	if l2 != 0 {
		d = i
		goto e
	}
	if i != 0 {
		d = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 52345
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 124857
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, s+124398, b+32)
	a = m.M
	goto a
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto g
r:
	F = 0
	G = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if F <= G {
		H = G
		goto s
	}
	p = F
	q = c
	goto d
w:
	N = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[80])))
	x = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[81])))
	aC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aB, x, aC)
	a = m.M
	if n == 0 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		e = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
	e = n
k:
	aG = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[82])))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if S == 0 {
		goto C
	}
	aI = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	k = aI
D:
	if k != 0 {
		goto E
	}
	p = e
	q = h
	goto d
t:
	if j <= 1073741823 {
		goto F
	}
	f = d
	g = c
	goto b
u:
	aA = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	h = aA
	goto v
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		f = d
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		f = d
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = d
	g = c
	goto b
l:
	p = 0
	q = h
	goto d
B:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto G
	}
	aD = m.G22
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, P, aE)
	a = m.M
	if aF == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	Q = Fn2638(m, x)
	a = m.M
	if Q == 0 {
		goto l
	}
	e = Q
	goto k
C:
	aJ = m.Env.PyObject_GetAttr(m, e, R)
	a = m.M
	k = aJ
	goto D
E:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	aK = m.G17
	aL = m.G18
	if h == k {
		goto H
	}
	o = aK
I:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		f = d
		g = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
	f = d
	g = o
	goto b
H:
	o = aL
	goto I
}
func Fn2811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, av, b, o, aw, u, d, E, ax, ay, az, aA, F, aB, aC, aD int32
	var G, aE, aF, H, aG, I, J, K, v, h, L, aH, aI, w, x, N int32
	var O, aJ, p, q, r, y, z, c, P, Q, l, aK, s, aL, R, S int32
	var aM, T, A, aN, U, aO, aP, i, V, aQ, B, aR, n, W, X, aS int32
	var aT, aU, Y, e, aV, Z, aW, aa, aX, aY, k, j, ab, ac, ad, ae int32
	var af, ag, ah, ai, aZ, aj, a0, ak, a1, al, a2, a3, a4, am, a5, an int32
	var a6, ao, a7, a8, f, t, ap, aq, ar, as, C, a9, at, g, au int32
	_, _ = az, aD
	D = 0
	av = m.G0
	b = av - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aw != 0 {
		au = D
		goto n
	}
	u = 0
	if l2 == u {
		f = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if d != 0 {
		goto o
	}
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 117058
	ax = m.G41
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, E+9011, b)
	a = m.M
	f = u
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	if f == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	C = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a9 == C {
		g = C
		goto a
	}
	at = m.G1
	Fn2822(m)
	a = m.M
	Fn2715(m, at+35791, 40, at+1481)
	a = m.M
	g = C
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2726(m, l0)
	a = m.M
	au = g
n:
	m.G0 = b + 32
	return au
o:
	aA = m.G5
	if d == aA {
		F = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = F + 22916
		aB = m.G4
		aC = *(*int32)(unsafe.Add(a, uint32(aB)))
		aD = m.Env.PyErr_Format(m, aC, F+124562, b+16)
		a = m.M
		f = 0
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = m.G16
	aF = m.G1
	if G == aE {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[83])))
	aG = m.G35
	if G != aG {
		goto q
	}
p:
	I = m.Env.PyDict_Size(m, d)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		r = d
		y = I
		z = 1
		goto h
	}
	K = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = J + K
	r = d
	y = I
	z = K
h:
	if r == 0 {
		goto c
	}
	c = r
	P = y
	Q = z
r:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
s:
	aK = Fn2813(m, c, P, b+24, 0, b+20, Q)
	a = m.M
	switch aK + 1 {
	case 0:
		j = l
		goto d
	case 1:
		goto t
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aL
	if s == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	aM = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[84])))
	A = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if U == 0 {
		goto u
	}
	aO = m.T0[U].(func(*base.Module, int32, int32) int32)(m, A, T)
	a = m.M
	i = aO
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		j = l
		goto d
	}
	V = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[85])))
	B = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[86])))
	aR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, B, aR)
	a = m.M
	if n == 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		e = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = W + 1
	e = n
i:
	aV = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[87])))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if aa == 0 {
		goto x
	}
	aX = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, e, Z)
	a = m.M
	k = aX
y:
	if k != 0 {
		goto z
	}
	j = e
d:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		f = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		f = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = j
	goto b
j:
	c = h
	P = 0
	Q = v
	goto r
q:
	if H == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	v = 0
	h = m.Env.PyObject_VectorcallMethod(m, H, b+28, int32(-2147483647), v)
	a = m.M
	if h == v {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = m.G13
	if L == aH {
		goto j
	}
	aI = m.G14
	if L == aI {
		goto j
	}
	w = m.Env.PyObject_GetIter(m, h)
	a = m.M
	x = 0
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		p = w
		q = x
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		p = w
		q = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = w
	q = x
g:
	r = p
	y = q
	z = 0
	goto h
A:
	aJ = m.Env.PyObject_GetIter(m, d)
	a = m.M
	p = aJ
	q = 0
	goto g
t:
	a4 = m.G17
	am = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < am {
		goto B
	}
	a5 = m.G17
	*(*int32)(unsafe.Add(a, uint32(a5))) = am + 1
B:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = m.G17
	if 1073741823 < an {
		g = a6
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	a7 = m.G17
	if ao != 0 {
		g = a7
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a8 = m.G17
	g = a8
	goto a
C:
	aZ = m.G18
	aj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < aj {
		goto D
	}
	a0 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a0))) = aj + 1
D:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = m.G18
	if 1073741823 < ak {
		g = a1
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	a2 = m.G18
	if al != 0 {
		g = a2
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a3 = m.G18
	g = a3
	goto a
z:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if i != k {
		goto s
	}
	goto C
u:
	aP = m.Env.PyObject_GetAttr(m, A, T)
	a = m.M
	i = aP
	goto v
w:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto E
	}
	aS = m.G22
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, X, aT)
	a = m.M
	if aU == 0 {
		j = l
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	Y = Fn2718(m, B)
	a = m.M
	if Y == 0 {
		j = l
		goto d
	}
	e = Y
	goto i
x:
	aY = m.Env.PyObject_GetAttr(m, e, Z)
	a = m.M
	k = aY
	goto y
}
func Fn3731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, al, b, am, s, t, z, u, an, ao, f, o, ap, aq, ar, p int32
	var A, c, B, C, as, v, at, h, D, q, au, av, aw, E, F, G int32
	var ax, ay, az, H, d, aA, I, aB, J, aC, aD, e, K, L, aE, aF int32
	var w, x, N, O, P, Q, i, g, R, S, T, j, U, V, W, X int32
	var aG, aH, Y, Z, aa, ab, ac, k, ad, ae, af, ag, ah, l, r, ai int32
	var aj, ak, n int32
	var aI int64
	_, _ = ar, aw
	y = 0
	al = m.G0
	b = al - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	am = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == y {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 52536
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 124857
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, q+124398, b)
	a = m.M
a:
	ak = m.G1
	Fn3445(m, ak+52523, 1170, ak+4445)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		n = l
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		n = l
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = l
	goto c
b:
	ah = m.G1
	Fn3445(m, ah+52523, 1174, ah+4445)
	a = m.M
	l = 0
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if k == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
d:
	k = 0
	goto k
e:
	aA = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[91])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if J == 0 {
		goto t
	}
	aC = m.T0[J].(func(*base.Module, int32, int32) int32)(m, d, I)
	a = m.M
	e = aC
u:
	if e == 0 {
		k = d
		goto k
	}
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
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = m.G12
	if aE == aF {
		goto v
	}
	i = e
	g = 0
	R = b + 60
	S = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	T = 0
	j = Fn3456(m, i, R, S, T)
	a = m.M
	if g == T {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Y = m.Env.PyObject_VectorcallMethod(m, aH, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if Y != 0 {
		l = Y
		goto j
	}
	goto b
x:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto y
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, G, ay)
	a = m.M
	if az == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	H = Fn3464(m, v)
	a = m.M
	if H == 0 {
		goto d
	}
	d = H
	goto e
z:
	if f == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
A:
	C = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[89])))
	v = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[90])))
	at = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, as, v, at)
	a = m.M
	if h == 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	d = h
	goto e
h:
	if l2 != 1 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	c = p
	goto g
i:
	u = 0
	an = m.G1
	ao = Fn3571(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, an+52536, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao < u {
		goto z
	}
	if l2 != 0 {
		c = f
		goto g
	}
	if f != 0 {
		c = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 52536
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 124857
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+124398, b+32)
	a = m.M
	goto a
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto i
t:
	aD = m.Env.PyObject_GetAttr(m, d, I)
	a = m.M
	e = aD
	goto u
v:
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
D:
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
E:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto q
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	i = w
	g = x
	R = b + 56
	S = 2
	goto w
}
func Fn3737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, C, al, k, D, r, E, s, F, t, am, an, u, G, v int32
	var H, l, ao, ap, aq, w, ar, as, I, x, y, J, at, K, L, z int32
	var e, f, au, av, aw, ax, N, h, c, A, O, B, ay, az, d, P int32
	var aA, aB, n, Q, R, S, T, U, V, W, X, Y, Z, aa, g, ab int32
	var ac, ad, ae, i, o, aC, aD, aE, p, af, ag, q, ah, ai, aj, j int32
	var aF int64
	_, _ = aq, aE
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	C = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	aF = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 68794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, l+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aj = m.G1
	Fn3445(m, aj+68781, 1232, aj+4445)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 68794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124398, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto u
	}
	O = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	B = O
u:
	ay = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	az = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[95])))
	if d == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
w:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[96])))
	n = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483646), d)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if n == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		g = W
		goto m
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	g = Y
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if h == 0 {
		j = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		j = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto d
o:
	I = (2 - l2) & 3
	if I == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 56 + l2<<2
	J = I
y:
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if at == 0 {
		i = x
		goto a
	}
	K = x + 1
	L = J + -1
	if L != 0 {
		x = K
		y = y + 4
		J = L
		goto y
	}
	z = K
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = z
	f = b + 56 + z<<2
z:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if au == 0 {
		i = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if av != 0 {
		goto A
	}
	i = e + 1
	goto a
p:
	w = 0
	ar = m.G1
	as = Fn3571(m, l3, D, b+64, w, b+56, l2, k, ar+68794, w)
	a = m.M
	if as < w {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	am = m.G1
	an = Fn3571(m, l3, D, b+64, t, b+56, l2, k, am+68794, t)
	a = m.M
	if an < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	aw = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aw == 0 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ax == 0 {
		goto t
	}
	N = e + 4
	if N != 2 {
		e = N
		f = f + 16
		goto z
	}
	goto e
f:
	aa = m.G1
	Fn3445(m, aa+68781, 1237, aa+4445)
	a = m.M
	g = 0
	goto m
v:
	if 1073741823 < B {
		goto f
	}
	Z = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn4370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aq, b, ar, y, z, D, as, at, f, u, au, av, aw, v, E int32
	var c, ax, F, ay, G, az, w, aA, aB, aC, H, I, aD, g, l, J int32
	var K, L, aE, N, aF, O, aG, aH, h, A, P, Q, n, R, d, aI int32
	var aJ, S, aK, T, aL, aM, e, U, V, W, aN, aO, aP, aQ, aR, X int32
	var aS, aT, aU, Y, Z, aa, ab, ac, ad, ae, j, i, k, af, ag, o int32
	var p, ah, ai, q, x, aj, ak, al, B, am, r, s, an, ao, ap, t int32
	var aV int64
	_, _, _ = aw, aC, aR
	C = 0
	aq = m.G0
	b = aq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	ar = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	if l3 == C {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 114928
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 124857
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, w+124398, b+16)
	a = m.M
a:
	ap = m.G1
	Fn4106(m, ap+114910, 1581, ap+3479)
	a = m.M
	t = 0
b:
	m.G0 = b + 96
	return t
i:
	if g == 0 {
		goto c
	}
	l = Fn4116(m, g, -2, 1)
	a = m.M
	if l != 0 {
		goto s
	}
	J = 0
	j = J
	i = g
	k = J
d:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if k == 0 {
		q = j
		goto e
	}
	o = j
	p = k
k:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		q = o
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		q = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = o
e:
	if q == 0 {
		goto c
	}
	x = q
t:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
c:
	al = m.G1
	Fn4106(m, al+114910, 1582, al+3479)
	a = m.M
	B = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am == B {
		t = B
		goto b
	}
	r = am
	s = B
l:
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		t = s
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		t = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	t = s
	goto b
u:
	aD = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	g = aD
	goto i
v:
	if f == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	ax = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[98])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if G == 0 {
		goto u
	}
	az = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	g = az
	goto i
g:
	if l2 != 1 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	c = v
	goto f
h:
	as = m.G1
	at = Fn4198(m, l3, l1+l2<<2, b+80, b+92, l2, y, as+114928)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if at < 0 {
		goto v
	}
	if l2 != 0 {
		c = f
		goto f
	}
	if f != 0 {
		c = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 114928
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 124857
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, u+124398, b+48)
	a = m.M
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	goto h
s:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	aE = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[98])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if O == 0 {
		goto y
	}
	aG = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	h = aG
z:
	if h != 0 {
		goto A
	}
	o = 0
	p = l
	goto k
y:
	aH = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	h = aH
	goto z
A:
	A = Fn4116(m, h, -1, 1)
	a = m.M
	if A == 0 {
		j = 0
		i = h
		k = l
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n == 0 {
		o = A
		p = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = l
	R = 0
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d == 0 {
		j = 0
		i = n
		k = R
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aI))) = n
	aJ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[98])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if T == 0 {
		goto B
	}
	aL = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	e = aL
C:
	if e == 0 {
		x = d
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if V == 0 {
		goto D
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if W != 0 {
		goto E
	}
D:
	aN = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = m.G1
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, aO+9060, b)
	a = m.M
	j = d
	i = e
	k = R
	goto d
B:
	aM = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	e = aM
	goto C
E:
	X = 0
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[99])))
	aU = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, e, aT, d)
	a = m.M
	if aU < X {
		j = d
		i = e
		k = X
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		r = c
		s = ac
		goto l
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	r = c
	s = ae
	goto l
}
func Fn4391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, au, b, av, A, B, F, aw, ax, g, w, ay, az, aA, x, G int32
	var r, aB, H, aC, I, aD, y, aE, aF, aG, J, K, aH, d, L, aI int32
	var aJ, N, aK, O, aL, aM, aN, aO, c, e, aP, aQ, P, Q, f, aR int32
	var R, C, aS, aT, D, S, aU, aV, aW, aX, T, U, n, V, W, X int32
	var aY, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, o, h, i int32
	var p, q, ak, s, t, u, al, am, j, k, l, an, ao, ap, aq, z int32
	var ar, as, at, v int32
	var aZ int64
	_, _ = aA, aG
	E = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	av = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	if l3 == E {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 67290
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 124857
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, y+124398, b)
	a = m.M
a:
	at = m.G1
	Fn4106(m, at+67272, 1728, at+3479)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
j:
	L = 0
	if d != 0 {
		goto s
	}
	ad = 1729
t:
	ae = 0
	af = ad
u:
	ag = ae
	ah = 0
	ai = af
v:
	aj = 0
	o = aj
	h = ag
	i = ah
	p = ai
	q = aj
b:
	Fn4091(m, o)
	a = m.M
	Fn4091(m, q)
	a = m.M
	ak = m.G1
	Fn4106(m, ak+67272, p, ak+3479)
	a = m.M
	if d == 0 {
		j = h
		k = i
		l = L
		goto d
	}
	s = h
	t = i
	u = L
k:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		j = s
		k = t
		l = u
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		j = s
		k = t
		l = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = s
	k = t
	l = u
d:
	if j == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	if k == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		v = l
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		v = l
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	if as != 0 {
		v = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	v = l
	goto c
w:
	aH = m.Env.PyObject_GetAttr(m, r, H)
	a = m.M
	d = aH
	goto j
x:
	if g == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
g:
	aB = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[98])))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if I == 0 {
		goto w
	}
	aD = m.T0[I].(func(*base.Module, int32, int32) int32)(m, r, H)
	a = m.M
	d = aD
	goto j
h:
	if l2 != 1 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	r = x
	goto g
i:
	aw = m.G1
	ax = Fn4198(m, l3, l1+l2<<2, b+64, b+76, l2, A, aw+67290)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax < 0 {
		goto x
	}
	if l2 != 0 {
		r = g
		goto g
	}
	if g != 0 {
		r = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 67290
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 124857
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, w+124398, b+32)
	a = m.M
	goto a
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto i
s:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = m.G14
	if aI != aJ {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if N <= aK>>1 {
		goto B
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+O<<2)))
	c = aM
l:
	if c != 0 {
		goto C
	}
	ad = 1730
	goto t
A:
	aO = Fn4319(m, d)
	a = m.M
	c = aO
	goto l
B:
	aN = Fn4318(m, d)
	a = m.M
	c = aN
	goto l
C:
	e = Fn4116(m, d, -1, 1)
	a = m.M
	if e == 0 {
		ae = c
		af = 1731
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G13
	if aP != aQ {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		f = c
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
	f = c
m:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aR)+64))
	if R == 0 {
		goto E
	}
	C = 1732
	aS = m.G1
	aT = m.Env.Py_EnterRecursiveCall(m, aS+12755)
	a = m.M
	if aT == 0 {
		goto F
	}
	o = f
	h = c
	i = e
	p = C
	q = 0
	goto b
D:
	Q = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if Q != 0 {
		f = Q
		goto m
	}
	ag = c
	ah = e
	ai = 1732
	goto v
n:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	X = 0
	aY = Fn4362(m, d, -1, n)
	a = m.M
	if X <= aY {
		goto G
	}
	o = X
	h = c
	i = e
	p = 1732
	q = n
	goto b
E:
	T = 0
	U = m.Env.PyObject_Call(m, e, f, T)
	a = m.M
	if U != 0 {
		n = U
		goto n
	}
	o = f
	h = c
	i = e
	p = 1732
	q = T
	goto b
F:
	D = 0
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, e, f, D)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		n = S
		goto n
	}
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU != 0 {
		o = f
		h = c
		i = e
		p = C
		q = D
		goto b
	}
	aV = m.G1
	aW = m.G20
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+51292)
	a = m.M
	o = f
	h = c
	i = e
	p = C
	q = D
	goto b
G:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		s = c
		t = e
		u = aa
		goto k
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	s = c
	t = e
	u = ac
	goto k
}
func Fn4411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ah, b, ai, r, s, y, aj, ak, e, l, al, am, an, n, z int32
	var h, ao, A, ap, B, aq, o, ar, as, at, C, D, au, c, av, aw int32
	var E, ax, F, ay, az, aA, aB, f, p, G, H, aC, t, aD, i, I int32
	var J, aE, aF, aG, K, d, aH, aI, u, v, L, N, O, P, g, j int32
	var Q, R, k, S, T, U, V, w, W, X, Y, Z, aa, ab, ac, ad int32
	var q, ae, af, ag int32
	var aJ int64
	_, _ = an, at
	x = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ai = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	if l3 == x {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 44931
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 124857
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, o+124398, b)
	a = m.M
a:
	ag = m.G1
	Fn4106(m, ag+44913, 1884, ag+3479)
	a = m.M
c:
	m.G0 = b + 64
	return 0
i:
	if c == 0 {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G14
	if av != aw {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E <= ax>>1 {
		goto t
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(ay+F<<2)))
	f = az
j:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto u
	}
	if 1073741823 < p {
		goto k
	}
	G = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	H = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[100])))
	t = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[101])))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aC, t, aD)
	a = m.M
	if i == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	d = i
l:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = m.G12
	if aH == aI {
		goto w
	}
	g = 0
	j = d
	Q = b + 60
	R = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	k = Fn4115(m, j, Q, R)
	a = m.M
	if g == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if k == 0 {
		goto b
	}
	w = 0
	Fn4154(m, k, w, w, w)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b:
	Y = m.G1
	Fn4106(m, Y+44913, 1886, Y+3479)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
y:
	au = m.Env.PyObject_GetAttr(m, h, A)
	a = m.M
	c = au
	goto i
z:
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
f:
	ao = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[98])))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if B == 0 {
		goto y
	}
	aq = m.T0[B].(func(*base.Module, int32, int32) int32)(m, h, A)
	a = m.M
	c = aq
	goto i
g:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	h = n
	goto f
h:
	aj = m.G1
	ak = Fn4198(m, l3, l1+l2<<2, b+56, b+52, l2, r, aj+44931)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ak < 0 {
		goto z
	}
	if l2 != 0 {
		h = e
		goto f
	}
	if e != 0 {
		h = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 44931
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 124857
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124398, b+32)
	a = m.M
	goto a
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto h
r:
	ad = m.G1
	Fn4106(m, ad+44913, 1885, ad+3479)
	a = m.M
	goto d
s:
	aB = Fn4319(m, c)
	a = m.M
	f = aB
	goto j
t:
	aA = Fn4318(m, c)
	a = m.M
	f = aA
	goto j
u:
	if 1073741823 < p {
		goto n
	}
	ab = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ac = m.G1
	Fn4106(m, ac+44913, 1885, ac+3479)
	a = m.M
	goto d
v:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto C
	}
	aE = m.G22
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, J, aF)
	a = m.M
	if aG == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	K = Fn4119(m, t)
	a = m.M
	if K == 0 {
		goto b
	}
	d = K
	goto l
w:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
D:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
E:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	g = v
	j = u
	Q = b + 56
	R = 2
	goto x
}
func Fn4705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, az, b, aA, B, C, J, aB, aC, h, s, aD, aE, aF, t, K int32
	var l, aG, L, aH, N, aI, u, aJ, aK, aL, O, P, aM, c, D, E int32
	var aN, aO, Q, R, S, n, aP, T, aQ, U, f, F, G, V, aR, o int32
	var d, W, aS, X, aT, v, Y, Z, w, aa, ab, H, aU, x, p, y int32
	var e, j, ac, ad, ae, af, ag, aV, aW, aX, k, ah, ai, aj, aY, aZ int32
	var ak, a0, a1, q, al, am, an, ao, ap, z, aq, ar, as, at, au, g int32
	var av, i, A, aw, ax, ay, r int32
	var a2 int64
	_, _ = aF, aL
	I = 0
	az = m.G0
	b = az - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aA = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	if l3 == I {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 99803
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 124857
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, u+124398, b)
	a = m.M
b:
	ay = m.G1
	Fn4649(m, ay+99643, 26, ay+3620)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
j:
	D = 28
	if c == 0 {
		g = D
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G14
	if E == aN {
		goto v
	}
	aO = m.G13
	if E != aO {
		goto w
	}
v:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q <= 1073741823 {
		goto x
	}
	o = 0
	d = c
	W = E
y:
	aS = m.G14
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W != aS {
		goto z
	}
	if X <= o {
		k = d
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = *(*int32)(unsafe.Add(a, uint32(aT+o<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		e = v
		j = d
		goto e
	}
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	x = Z
	p = v
	y = d
k:
	if 1073741823 < x {
		e = p
		j = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = x + 1
	e = p
	j = y
e:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		i = e
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		i = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = e
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A == 0 {
		r = i
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aw {
		r = i
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ax
	if ax != 0 {
		r = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = i
	goto c
A:
	aM = m.Env.PyObject_GetAttr(m, l, L)
	a = m.M
	c = aM
	goto j
B:
	if h == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	aG = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[103])))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if N == 0 {
		goto A
	}
	aI = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l, L)
	a = m.M
	c = aI
	goto j
h:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	l = t
	goto g
i:
	aB = m.G1
	aC = Fn4700(m, l3, l1+l2<<2, b+56, b+52, l2, B, aB+99803)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aC < 0 {
		goto B
	}
	if l2 != 0 {
		l = h
		goto g
	}
	if h != 0 {
		l = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 99803
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 124857
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+124398, b+32)
	a = m.M
	goto b
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto i
a:
	av = m.G1
	Fn4649(m, av+99643, g, av+3620)
	a = m.M
	i = 0
	goto f
m:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	g = au
	goto a
n:
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aq {
		g = D
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ar
	as = 28
	if ar != 0 {
		g = as
		goto a
	}
	at = z
	au = as
	goto m
o:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if n == 0 {
		g = D
		goto a
	}
	z = n
	goto n
d:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	ak = 30
	a0 = m.G6
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	q = Fn4642(m, a1, b+60, -2147483647)
	a = m.M
	if q == aj {
		g = ak
		goto a
	}
	Fn4707(m, q)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		g = ak
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	an = 30
	if am == 0 {
		at = q
		au = an
		goto m
	}
	g = an
	goto a
E:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		k = f
		goto d
	}
	aV = m.G25
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = Fn4706(m, ag, aW)
	a = m.M
	if aX == 0 {
		z = f
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	k = f
	goto d
F:
	H = m.T0[G].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if H == 0 {
		goto E
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	x = aU
	p = H
	y = f
	goto k
r:
	if 1073741823 < F {
		goto s
	}
	V = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if G != 0 {
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = U
	d = f
	W = aR
	goto y
w:
	n = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if n == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aP)+112))
	if T == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	U = -1
	f = n
	F = aQ
	G = T
	goto r
x:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	S = 0
	U = S
	f = c
	F = R
	G = S
	goto r
z:
	if X <= o {
		k = d
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+o<<2+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		e = w
		j = d
		goto e
	}
	ab = aa + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	x = ab
	p = w
	y = d
	goto k
}
func Fn5909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 114256
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5680(m, ag+114122, 448, ag+3791)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 114256
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124398, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[108])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if Q == 0 {
		goto f
	}
	h = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5882(m, l3, A, b+56, b+72, l2, k, ao+114256)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn5882(m, l3, A, b+56, b+72, l2, k, aj+114256)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5680(m, X+114122, 448, X+3791)
	a = m.M
	h = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5683(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 113392
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5680(m, ag+113258, 449, ag+3791)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 113392
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124398, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[108])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if Q == 0 {
		goto f
	}
	h = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5882(m, l3, A, b+56, b+72, l2, k, ao+113392)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn5882(m, l3, A, b+56, b+72, l2, k, aj+113392)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5680(m, X+113258, 449, X+3791)
	a = m.M
	h = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5683(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 112423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5680(m, ag+112293, 450, ag+3791)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 112423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124398, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[108])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if Q == 0 {
		goto f
	}
	h = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5882(m, l3, A, b+56, b+72, l2, k, ao+112423)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn5882(m, l3, A, b+56, b+72, l2, k, aj+112423)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5680(m, X+112293, 450, X+3791)
	a = m.M
	h = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5683(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 111760
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5680(m, ag+111709, 451, ag+3791)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 111760
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124398, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[108])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if Q == 0 {
		goto f
	}
	h = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5882(m, l3, A, b+56, b+72, l2, k, ao+111760)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn5882(m, l3, A, b+56, b+72, l2, k, aj+111760)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5680(m, X+111709, 451, X+3791)
	a = m.M
	h = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5683(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, l, A, r, B, s, C, aj, ak, t, D, u, E int32
	var n, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, g, L, av, y, aw, h, N, O, ax int32
	var ay, az, P, f, aA, aB, Q, R, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, j, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, k int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 112920
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5680(m, ag+112869, 471, ag+3791)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 112920
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124398, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[108])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	f = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if Q == 0 {
		goto f
	}
	i = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		k = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		k = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		j = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 56 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5882(m, l3, A, b+64, b+56, l2, l, ao+112920)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aj = m.G1
	ak = Fn5882(m, l3, A, b+64, b+56, l2, l, aj+112920)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5680(m, X+112869, 471, X+3791)
	a = m.M
	i = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5683(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, l, A, r, B, s, C, aj, ak, t, D, u, E int32
	var n, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, g, L, av, y, aw, h, N, O, ax int32
	var ay, az, P, f, aA, aB, Q, R, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, j, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, k int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 112044
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5680(m, ag+111993, 472, ag+3791)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 112044
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124398, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[108])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	f = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if Q == 0 {
		goto f
	}
	i = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		k = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		k = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		j = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 56 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5882(m, l3, A, b+64, b+56, l2, l, ao+112044)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aj = m.G1
	ak = Fn5882(m, l3, A, b+64, b+56, l2, l, aj+112044)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5680(m, X+111993, 472, X+3791)
	a = m.M
	i = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5683(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, l, A, r, B, s, C, aj, ak, t, D, u, E int32
	var n, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, g, L, av, y, aw, h, N, O, ax int32
	var ay, az, P, f, aA, aB, Q, R, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, j, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, k int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 111456
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5680(m, ag+111405, 473, ag+3791)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 111456
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124398, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[108])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	f = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if Q == 0 {
		goto f
	}
	i = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		k = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		k = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		j = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 56 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5882(m, l3, A, b+64, b+56, l2, l, ao+111456)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aj = m.G1
	ak = Fn5882(m, l3, A, b+64, b+56, l2, l, aj+111456)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5680(m, X+111405, 473, X+3791)
	a = m.M
	i = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5683(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, l, A, r, B, s, C, aj, ak, t, D, u, E int32
	var n, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, g, L, av, y, aw, h, N, O, ax int32
	var ay, az, P, f, aA, aB, Q, R, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, j, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, k int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 110913
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5680(m, ag+110862, 474, ag+3791)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 110913
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124398, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[108])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	f = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if Q == 0 {
		goto f
	}
	i = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		k = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		k = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		j = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 56 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5882(m, l3, A, b+64, b+56, l2, l, ao+110913)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aj = m.G1
	ak = Fn5882(m, l3, A, b+64, b+56, l2, l, aj+110913)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5680(m, X+110862, 474, X+3791)
	a = m.M
	i = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5683(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, l, A, r, B, s, C, aj, ak, t, D, u, E int32
	var n, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, g, L, av, y, aw, h, N, O, ax int32
	var ay, az, P, f, aA, aB, Q, R, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, j, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, k int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 110223
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5680(m, ag+110172, 475, ag+3791)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 110223
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124398, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[108])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	f = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if Q == 0 {
		goto f
	}
	i = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		k = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		k = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		j = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 56 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5882(m, l3, A, b+64, b+56, l2, l, ao+110223)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aj = m.G1
	ak = Fn5882(m, l3, A, b+64, b+56, l2, l, aj+110223)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5680(m, X+110172, 475, X+3791)
	a = m.M
	i = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5683(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, l, A, r, B, s, C, aj, ak, t, D, u, E int32
	var n, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, g, L, av, y, aw, h, N, O, ax int32
	var ay, az, P, f, aA, aB, Q, R, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, j, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, k int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 116805
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5680(m, ag+116754, 476, ag+3791)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 116805
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124398, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[108])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	f = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if Q == 0 {
		goto f
	}
	i = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		k = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		k = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		j = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 56 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5882(m, l3, A, b+64, b+56, l2, l, ao+116805)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aj = m.G1
	ak = Fn5882(m, l3, A, b+64, b+56, l2, l, aj+116805)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5680(m, X+116754, 476, X+3791)
	a = m.M
	i = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5683(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, l, A, r, B, s, C, aj, ak, t, D, u, E int32
	var n, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, g, L, av, y, aw, h, N, O, ax int32
	var ay, az, P, f, aA, aB, Q, R, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, j, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, k int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 116339
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5680(m, ag+116288, 477, ag+3791)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 116339
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124398, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[108])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	f = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if Q == 0 {
		goto f
	}
	i = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		k = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		k = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		j = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 56 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5882(m, l3, A, b+64, b+56, l2, l, ao+116339)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aj = m.G1
	ak = Fn5882(m, l3, A, b+64, b+56, l2, l, aj+116339)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5680(m, X+116288, 477, X+3791)
	a = m.M
	i = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5683(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, t, ap, k, F, u, G, v, H, w, I, x, J, aq, ar int32
	var y, K, z, L, A, N, B, O, l, as, at, au, av, aw, P, Q int32
	var C, R, D, ax, S, T, E, c, d, ay, az, aA, aB, U, V, e int32
	var f, g, h, n, W, X, Y, Z, aa, ab, ac, ad, i, o, aC, aD int32
	var aE, p, ae, af, q, ag, ah, r, ai, aj, s, ak, al, am, j int32
	var an, aF, aG int64
	_, _ = au, aE
	ao = m.G0
	b = ao - 112
	m.G0 = b
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	t = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aF = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto l
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 81391
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+124398, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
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
	am = m.G1
	Fn5680(m, am+81340, 732, am+3791)
	a = m.M
	j = 0
e:
	m.G0 = b + 112
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 81391
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124398, b+32)
	a = m.M
	goto c
t:
	i = d + 2
	goto a
u:
	i = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n = Fn5999(m, e, f, g, h)
	a = m.M
	if e == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if h == 0 {
		j = n
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		j = n
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		j = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = n
	goto e
p:
	P = 0
	Q = (P - l2) & 3
	if Q == P {
		E = l2
		goto v
	}
	C = b + 96 + l2<<2
	R = Q
	D = l2
w:
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if ax == 0 {
		i = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		C = C + 4
		R = T
		D = S
		goto w
	}
	E = S
v:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + E<<2
	d = E
x:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay == 0 {
		i = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if az != 0 {
		goto y
	}
	i = d + 1
	goto a
q:
	av = m.G1
	aw = Fn5882(m, l3, F, b+64, b+96, l2, k, av+81391)
	a = m.M
	if aw < 0 {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	aq = m.G1
	ar = Fn5882(m, l3, F, b+64, b+96, l2, k, aq+81391)
	a = m.M
	if ar < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aA == 0 {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aB == 0 {
		goto u
	}
	U = 4
	V = d + U
	if V != U {
		c = c + 16
		d = V
		goto x
	}
	goto b
	goto b
}
func Fn6036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, t, ap, k, F, u, G, v, H, w, I, x, J, aq, ar int32
	var y, K, z, L, A, N, B, O, l, as, at, au, av, aw, P, Q int32
	var C, R, D, ax, S, T, E, c, d, ay, az, aA, aB, U, V, e int32
	var f, g, h, n, W, X, Y, Z, aa, ab, ac, ad, i, o, aC, aD int32
	var aE, p, ae, af, q, ag, ah, r, ai, aj, s, ak, al, am, j int32
	var an, aF, aG int64
	_, _ = au, aE
	ao = m.G0
	b = ao - 112
	m.G0 = b
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	t = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aF = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto l
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 84317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+124398, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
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
	am = m.G1
	Fn5680(m, am+84266, 1341, am+3791)
	a = m.M
	j = 0
e:
	m.G0 = b + 112
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 84317
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124398, b+32)
	a = m.M
	goto c
t:
	i = d + 2
	goto a
u:
	i = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n = Fn6037(m, e, f, g, h)
	a = m.M
	if e == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if h == 0 {
		j = n
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		j = n
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		j = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = n
	goto e
p:
	P = 0
	Q = (P - l2) & 3
	if Q == P {
		E = l2
		goto v
	}
	C = b + 96 + l2<<2
	R = Q
	D = l2
w:
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if ax == 0 {
		i = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		C = C + 4
		R = T
		D = S
		goto w
	}
	E = S
v:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + E<<2
	d = E
x:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay == 0 {
		i = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if az != 0 {
		goto y
	}
	i = d + 1
	goto a
q:
	av = m.G1
	aw = Fn5882(m, l3, F, b+64, b+96, l2, k, av+84317)
	a = m.M
	if aw < 0 {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	aq = m.G1
	ar = Fn5882(m, l3, F, b+64, b+96, l2, k, aq+84317)
	a = m.M
	if ar < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aA == 0 {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aB == 0 {
		goto u
	}
	U = 4
	V = d + U
	if V != U {
		c = c + 16
		d = V
		goto x
	}
	goto b
	goto b
}
func Fn6057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, c, b, aI, aJ, aK, aL, aM, f, N, aN, aO, aP, p, aQ, aR int32
	var O, P, q, aS, Q, r, A, R, S, aT, g, B, e, aU, T, aV int32
	var C, U, D, V, W, E, F, X, i, G, Y, Z, aW, aX, aY, j int32
	var aa, ab, ac, ad, ae, af, k, ag, ah, s, ai, aj, ak, aZ, H, a0 int32
	var n, al, am, a1, a2, a3, an, d, a4, a5, ao, a6, a7, a8, a9, ba int32
	var I, J, ap, aq, ar, as, at, o, l, au, bb, bc, bd, av, aw, ax int32
	var ay, az, t, aA, aB, u, v, w, x, y, aC, aD, h, aE, aF, K int32
	var be, aG, z, L int32
	_, _ = aP, a8
	aH = m.G0
	c = aH - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto u
	case 1:
		goto v
	default:
		L = 0
	}
k:
	m.G0 = c + 32
	return L
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5693(m, l0)
	a = m.M
	L = z
	goto k
a:
	K = 0
	be = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if be == K {
		z = K
		goto b
	}
	aG = m.G1
	Fn6027(m)
	a = m.M
	Fn5680(m, aG+35791, 1813, aG+3791)
	a = m.M
	z = K
	goto b
c:
	if h == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
l:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		h = y
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		h = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = y
	goto c
f:
	if v == 0 {
		h = w
		goto c
	}
	x = v
	y = w
	goto l
d:
	v = u
	w = 0
	goto f
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	if s == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ak = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[107])))
	H = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[119])))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, H, a0)
	a = m.M
	if n == 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		d = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = al + 1
	d = n
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if a5 != 0 {
		goto x
	}
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao + 45523
	a6 = m.G11
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, ao+62460, c+16)
	a = m.M
	v = k
	w = d
	goto f
e:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		z = ac
		goto b
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	z = ae
	goto b
p:
	Y = m.T0[G].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Y != 0 {
		af = X
		k = i
		ag = Y
		ah = G
		goto m
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		j = i
		goto e
	}
	aW = m.G25
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = Fn5704(m, Z, aX)
	a = m.M
	if aY == 0 {
		u = i
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	j = i
	goto e
h:
	aU = m.G14
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B != aU {
		goto y
	}
	if T <= g {
		j = e
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aV+g<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if U < 1073741824 {
		W = U
		E = C
		goto q
	}
	F = C
r:
	af = g + 1
	k = e
	ag = F
	ah = 0
	goto m
v:
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	if l2 == A {
		v = r
		w = A
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if S != 0 {
		X = R
		i = r
		G = S
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = R
	B = aT
	e = r
	goto h
u:
	aJ = m.G5
	if l2 == aJ {
		goto z
	}
	if l2 == 0 {
		goto a
	}
	aK = m.G1
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+36494)
	a = m.M
	goto a
z:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = N + 117058
		aN = m.G41
		aO = *(*int32)(unsafe.Add(a, uint32(aN)))
		aP = m.Env.PyErr_Format(m, aO, N+9011, c)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = m.G14
	if p == aQ {
		goto A
	}
	aR = m.G13
	if p != aR {
		goto B
	}
A:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		g = O
		B = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
	g = O
	B = p
	e = f
	goto h
B:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	if Q != 0 {
		X = -1
		i = q
		G = Q
		goto p
	}
	x = q
	y = 0
	goto l
q:
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
	F = E
	goto r
y:
	if T <= g {
		j = e
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		F = D
		goto r
	}
	W = V
	E = D
	goto q
w:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto C
	}
	a1 = m.G22
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, am, a2)
	a = m.M
	if a3 == 0 {
		u = k
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	an = Fn5683(m, H)
	a = m.M
	if an == 0 {
		u = k
		goto d
	}
	d = an
	goto n
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G12
	if a9 == ba {
		goto D
	}
	at = c + 24
	o = d
	l = 0
	au = -2147483646
E:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bd
	av = Fn5667(m, o, at, au)
	a = m.M
	if l == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if av == 0 {
		u = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	L = av
	goto k
D:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ap {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ap + 1
F:
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aq {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aq + 1
G:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	at = c + 20
	o = I
	l = J
	au = 3
	goto E
}
func Fn6102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, s, ao, t, u, F, v, G, w, H, x, I, ap, aq, J int32
	var ar, K, as, L, d, at, y, au, z, av, g, N, A, B, O, C int32
	var P, D, Q, aw, R, ax, S, e, ay, T, U, az, aA, aB, c, aC int32
	var aD, aE, h, i, V, W, j, X, Y, k, Z, aa, l, ab, ac, E int32
	var n, aF, aG, aH, o, ad, ae, p, af, ag, q, ah, ai, r, aj, ak int32
	var al, f int32
	var am, aI, aJ int64
	_, _, _ = ay, aB, aH
	an = m.G0
	b = an - 112
	m.G0 = b
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	s = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	aI = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 48251
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 27538
	ay = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto t
	}
	T = e + 6718
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 3 {
		goto v
	}
	U = 4
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, e+124398, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	al = m.G1
	Fn5680(m, al+48200, 2406, al+3791)
	a = m.M
	f = 0
c:
	m.G0 = b + 112
	return f
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 48251
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, n+124398, b+32)
	a = m.M
	goto d
a:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = Fn6103(m, aC, aD, aE, c)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		f = h
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		f = h
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		f = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = h
	goto c
l:
	switch l2 + -3 {
	case 0:
		A = 0
		goto q
	case 1:
		goto x
	default:
		goto s
	}
m:
	ap = m.G1
	aq = Fn5882(m, l3, l1+l2<<2, b+64, b+96, l2, t, ap+48251)
	a = m.M
	if aq < 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J != 0 {
		d = J
		goto y
	}
	ar = m.G18
	K = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < K {
		goto z
	}
	as = m.G18
	*(*int32)(unsafe.Add(a, uint32(as))) = K + 1
z:
	L = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	d = L
y:
	if 2 < uint32(l2) {
		c = d
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if at != 0 {
		goto A
	}
	E = l2
	goto h
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	goto m
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto o
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto p
A:
	y = l2 + 1
	if y == 3 {
		c = d
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+96+y<<2)))
	if au == 0 {
		E = y
		goto h
	}
	z = l2 + 2
	if z == 3 {
		c = d
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+96+z<<2)))
	if av == 0 {
		E = z
		goto h
	}
	c = d
	goto a
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	if A != 0 {
		c = A
		goto a
	}
	aw = m.G18
	R = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < R {
		goto I
	}
	ax = m.G18
	*(*int32)(unsafe.Add(a, uint32(ax))) = R + 1
I:
	S = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	c = S
	goto a
x:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	A = g
	goto q
t:
	T = e + 7192
	goto u
v:
	U = 3
	goto w
}
func Fn6697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, ar, b, B, s, t, C, u, D, v, E, w, as, at, F, au int32
	var G, av, H, h, aw, x, ax, i, I, y, z, J, A, K, ay, L int32
	var az, N, f, aA, O, P, aB, aC, aD, c, aE, Q, R, d, aF, S int32
	var aG, aH, T, U, aI, V, aJ, W, aK, aL, X, Y, Z, aa, ab, ac int32
	var e, j, ad, ae, k, af, ag, l, ah, ai, aj, n, aM, aN, aO, o int32
	var ak, al, p, am, an, q, ao, ap, aq, g int32
	var aP, aQ int64
	_, _, _ = aA, aD, aO
	r = 0
	ar = m.G0
	b = ar - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == r {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 27538
	aA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto r
	}
	O = f + 6718
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if l2 < 2 {
		goto t
	}
	P = 3
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, f+124398, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	aq = m.G1
	Fn6524(m, aq+88633, 719, aq+2958)
	a = m.M
	g = 0
c:
	m.G0 = b + 96
	return g
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, n+124398, b+32)
	a = m.M
	goto d
a:
	aE = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[125])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	if S == 0 {
		goto v
	}
	aG = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, Q, R)
	a = m.M
	T = aG
w:
	U = 0
	if U <= T {
		goto x
	}
	ab = 720
y:
	ac = m.G1
	Fn6524(m, ac+88633, ab, ac+2958)
	a = m.M
	e = U
n:
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		g = e
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		g = e
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		g = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = e
	goto c
i:
	switch l2 + -2 {
	case 0:
		y = r
		goto o
	case 1:
		goto z
	default:
		goto q
	}
j:
	w = 0
	as = m.G1
	at = Fn6625(m, l3, l1+l2<<2, b+64, w, b+80, l2, s, as+93776, w)
	a = m.M
	if at < w {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F != 0 {
		h = F
		goto A
	}
	au = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < G {
		goto B
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = G + 1
B:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	h = H
A:
	if 1 < uint32(l2) {
		c = h
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aw == 0 {
		aj = l2
		goto m
	}
	x = l2 + 1
	if x == 2 {
		c = h
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+80+x<<2)))
	if ax == 0 {
		aj = x
		goto m
	}
	c = h
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	goto j
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto k
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	goto l
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	if y != 0 {
		c = y
		goto a
	}
	ay = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < L {
		goto H
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = L + 1
H:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	c = N
	goto a
z:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	y = i
	goto o
r:
	O = f + 7192
	goto s
t:
	P = 2
	goto u
v:
	aH = m.Env.PyObject_SetAttr(m, d, Q, R)
	a = m.M
	T = aH
	goto w
x:
	aI = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[126])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aJ)+76))
	if W == 0 {
		goto J
	}
	aK = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, d, V, c)
	a = m.M
	X = aK
K:
	if 0 <= X {
		goto L
	}
	ab = 721
	goto y
J:
	aL = m.Env.PyObject_SetAttr(m, d, V, c)
	a = m.M
	X = aL
	goto K
L:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		e = Y
		goto n
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	e = aa
	goto n
}
func Fn6844(m *base.Module) int32 {
	a := m.M
	var O, b, t, c, k, P, Q, R, S, T, u, h, U, V, W, X int32
	var Y, Z, v, d, aa, ab, ac, ad, ae, af, ag, ah, ai, w, f, aj int32
	var ak, al, am, an, ao, ap, x, l, aq, ar, as, at, au, y, e, av int32
	var z, aw, ax, ay, az, aA, aB, A, n, aC, aD, aE, aF, aG, B, i int32
	var aH, aI, aJ, aK, aL, aM, C, g, aN, aO, D, aP, aQ, aR, aS, E int32
	var o, aT, aU, aV, aW, aX, F, p, aY, aZ, a0, a1, a2, G, j, a3 int32
	var a4, a5, a6, a7, a8, H, I, J, r, K, s, L, N, q int32
	var a9 int64
	O = m.G0
	b = O - 80
	m.G0 = b
	t = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		q = t
		goto b
	}
	k = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	u = Fn6862(m, b+44, b+48, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132]))) = u
	if u == 0 {
		goto a
	}
	h = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	v = Fn6862(m, b+40, b+48, X, Y, Z, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137]))) = v
	if v == 0 {
		goto a
	}
	d = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	w = Fn6862(m, b+36, b+48, ag, ah, ai, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	x = Fn6862(m, b+32, b+48, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	y = Fn6862(m, b+28, b+48, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155]))) = y
	if y == 0 {
		goto a
	}
	e = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	a9 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = base.I64_rotl(a9, int64(32))
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	A = Fn6862(m, b+24, b+48, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[162])))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[163])))
	B = Fn6862(m, b+20, b+48, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[164]))) = B
	if B == 0 {
		goto a
	}
	i = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	C = Fn6862(m, b+16, b+48, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169]))) = C
	if C == 0 {
		goto a
	}
	g = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	E = Fn6862(m, b+12, b+48, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174]))) = E
	if E == 0 {
		goto a
	}
	o = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176])))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	F = Fn6862(m, b+8, b+48, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178]))) = F
	if F == 0 {
		goto a
	}
	p = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129])))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[180])))
	G = Fn6862(m, b+4, b+48, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[181]))) = G
	if G == 0 {
		goto a
	}
	j = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	H = Fn6862(m, b, b+48, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187]))) = H
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		q = 0
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	r = 0
	if J == r {
		N = r
		goto c
	}
	q = r
b:
	m.G0 = b + 80
	return q
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = N
	goto b
a:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		q = t
		goto b
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		q = s
		goto b
	}
	N = s
	goto c
}
func Fn7205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, t, ap, k, F, u, G, v, H, w, I, x, J, aq, ar int32
	var y, K, z, L, A, N, B, O, l, as, at, au, av, aw, P, Q int32
	var C, R, D, ax, S, T, E, c, d, ay, az, aA, aB, U, V, e int32
	var f, g, h, n, W, X, Y, Z, aa, ab, ac, ad, i, o, aC, aD int32
	var aE, p, ae, af, q, ag, ah, r, ai, aj, s, ak, al, am, j int32
	var an, aF, aG int64
	_, _ = au, aE
	ao = m.G0
	b = ao - 112
	m.G0 = b
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	t = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aF = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto l
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 18291
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+124398, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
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
	am = m.G1
	Fn7156(m, am+18261, 87, am+3439)
	a = m.M
	j = 0
e:
	m.G0 = b + 112
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 18291
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124398, b+32)
	a = m.M
	goto c
t:
	i = d + 2
	goto a
u:
	i = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n = Fn7206(m, e, f, g, h)
	a = m.M
	if e == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if h == 0 {
		j = n
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		j = n
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		j = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = n
	goto e
p:
	P = 0
	Q = (P - l2) & 3
	if Q == P {
		E = l2
		goto v
	}
	C = b + 96 + l2<<2
	R = Q
	D = l2
w:
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if ax == 0 {
		i = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		C = C + 4
		R = T
		D = S
		goto w
	}
	E = S
v:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + E<<2
	d = E
x:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay == 0 {
		i = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if az != 0 {
		goto y
	}
	i = d + 1
	goto a
q:
	av = m.G1
	aw = Fn7196(m, l3, F, b+64, b+96, l2, k, av+18291)
	a = m.M
	if aw < 0 {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	aq = m.G1
	ar = Fn7196(m, l3, F, b+64, b+96, l2, k, aq+18291)
	a = m.M
	if ar < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aA == 0 {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aB == 0 {
		goto u
	}
	U = 4
	V = d + U
	if V != U {
		c = c + 16
		d = V
		goto x
	}
	goto b
	goto b
}
func Fn7690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, al, b, am, A, B, F, an, ao, g, v, ap, aq, ar, w, G int32
	var p, H, x, I, as, J, K, q, at, y, au, av, aw, L, N, ax int32
	var O, P, Q, R, S, T, c, U, C, ay, az, V, aA, l, aB, aC int32
	var h, W, X, Y, Z, aa, d, D, ab, aD, aE, aF, ac, aG, aH, aI int32
	var r, aJ, aK, aL, aM, e, s, t, n, o, ad, ae, i, j, af, f int32
	var k, ag, ah, z, ai, aj, u int32
	var aN, ak int64
	_, _, _ = ar, at, aw
	E = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	am = m.G1
	aN = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == E {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 48441
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 124857
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, y+124398, b)
	a = m.M
b:
	T = m.G1
	Fn7645(m, T+48421, 252, T+3107)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
c:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		u = f
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ai {
		u = f
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aj
	if aj != 0 {
		u = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = f
	goto d
a:
	af = m.G1
	Fn7645(m, af+48421, j, af+3107)
	a = m.M
	f = 0
	k = i
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = U + 1
q:
	C = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[195])))
	V = 1
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[196])))
	l = Fn7642(m, az, b+64, V, aA, V)
	a = m.M
	if l != 0 {
		goto r
	}
	i = c
	j = 263
	goto a
l:
	ax = *(*int32)(unsafe.Add(a, uint32(x)+152))
	O = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if O != 0 {
		c = O
		goto k
	}
	P = 252
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		i = Q
		j = P
		goto a
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	i = S
	j = P
	goto a
s:
	if g == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
e:
	H = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[192])))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[193])))
	if I < 1 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if as != 16 {
		goto l
	}
	J = m.G1
	K = I + -1
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[193]))) = K
	q = *(*int32)(unsafe.Add(a, uint32(J+1016084+K<<2)+1408))
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(q))) = ak
	at = m.Env.PyObject_Init(m, q, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	c = q
	goto k
h:
	if l2 != 1 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	p = w
	goto e
i:
	an = m.G1
	ao = Fn7691(m, l3, l1+l2<<2, b+64, b+76, l2, A, an+48441)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao < 0 {
		goto s
	}
	if l2 != 0 {
		p = g
		goto e
	}
	if g != 0 {
		p = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 48441
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 124857
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, v+124398, b+32)
	a = m.M
	goto b
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = F + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto i
r:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[194])))
	h = Fn7643(m, l, aC)
	a = m.M
	if h != 0 {
		goto v
	}
	n = l
	o = 263
f:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		i = c
		j = o
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		i = c
		j = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = c
	j = o
	goto a
v:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		i = c
		j = 265
		goto a
	}
	D = 265
	ab = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[197])))
	aE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[198])))
	aF = m.Env.PyDict_SetItem(m, d, aD, aE)
	a = m.M
	if aF < 0 {
		n = d
		o = D
		goto f
	}
	ac = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[199])))
	aH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[200])))
	aI = m.Env.PyDict_SetItem(m, d, aG, aH)
	a = m.M
	if aI < 0 {
		n = d
		o = D
		goto f
	}
	r = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[201])))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[202])))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[203])))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[204])))
	e = Fn7644(m, r+877576, aJ, c, aK, aL, aM)
	a = m.M
	if e == 0 {
		n = d
		o = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	if s == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= t {
		f = e
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	if t == 1073741823 {
		f = e
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		f = e
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	k = c
	goto c
}
func Fn8238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ai, b, y, j, z, r, A, s, B, aj, ak, t, al, am, an int32
	var ao, k, ap, aq, ar, as, at, C, u, v, D, au, E, F, w, d int32
	var e, av, aw, ax, ay, G, f, H, az, aA, aB, aC, aD, aE, I, g int32
	var c, aF, J, aG, aH, K, L, aI, N, aJ, O, aK, aL, P, Q, R int32
	var S, T, U, h, V, W, X, Y, Z, aa, i, l, aM, aN, aO, n int32
	var ab, ac, o, ad, ae, p, af, ag, ah, q int32
	var aP, aQ int64
	_, _, _, _ = ao, ar, aD, aO
	x = 0
	ai = m.G0
	b = ai - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	y = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	if l3 == x {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto j
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 27538
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+124398, b+16)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if p == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	ah = m.G1
	Fn8194(m, ah+91890, 90, ah+1717)
	a = m.M
	q = 0
f:
	m.G0 = b + 128
	return q
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if n == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l + 27538
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, l+124398, b+64)
	a = m.M
	goto a
q:
	i = d + 2
	goto b
r:
	i = d + 3
	goto b
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if f != 0 {
		goto s
	}
	H = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, H+109593, b+48)
	a = m.M
	goto a
k:
	C = (2 - l2) & 3
	if C == 0 {
		w = l2
		goto t
	}
	u = l2
	v = b + 112 + l2<<2
	D = C
u:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if au == 0 {
		i = u
		goto b
	}
	E = u + 1
	F = D + -1
	if F != 0 {
		u = E
		v = v + 4
		D = F
		goto u
	}
	w = E
t:
	if uint32(l2+1) < 3 {
		goto g
	}
	d = w
	e = b + 112 + w<<2
v:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av == 0 {
		i = d
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aw != 0 {
		goto w
	}
	i = d + 1
	goto b
n:
	as = m.G1
	at = Fn8239(m, l3, z, b+96, b+112, l2, j, as+93776)
	a = m.M
	if at < 0 {
		goto a
	}
	goto k
i:
	if l2 != 2 {
		goto p
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 93776
	al = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, t+109593, b)
	a = m.M
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	aj = m.G1
	ak = Fn8239(m, l3, z, b+96, b+112, l2, j, aj+93776)
	a = m.M
	if ak < 0 {
		goto a
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	goto j
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ax == 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ay == 0 {
		goto r
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto v
	}
	goto g
s:
	aE = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[208])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	if J == 0 {
		goto z
	}
	aG = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, c, I, g)
	a = m.M
	K = aG
A:
	L = 0
	if L <= K {
		goto B
	}
	T = 91
C:
	U = m.G1
	Fn8194(m, U+91890, T, U+1717)
	a = m.M
	h = L
l:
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
	if g == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		q = h
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		q = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto f
z:
	aH = m.Env.PyObject_SetAttr(m, c, I, g)
	a = m.M
	K = aH
	goto A
B:
	aI = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[207])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aJ)+76))
	if O == 0 {
		goto D
	}
	aK = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, c, N, f)
	a = m.M
	P = aK
E:
	if 0 <= P {
		goto F
	}
	T = 92
	goto C
D:
	aL = m.Env.PyObject_SetAttr(m, c, N, f)
	a = m.M
	P = aL
	goto E
F:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		h = Q
		goto l
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	h = S
	goto l
}
func Fn8287(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, c, cd, d, ce, cf int32
	var e, f, g int32
	b = m.Env.X_PyDict_NewPresized(m, int32(34))
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[210])))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.Env.PyDict_SetItem(m, b, o, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[211])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = m.Env.PyDict_SetItem(m, b, t, v)
	a = m.M
	if w < 0 {
		goto a
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[212])))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = m.Env.PyDict_SetItem(m, b, y, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[213])))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	G = m.Env.PyDict_SetItem(m, b, D, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[214])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+28))
	L = m.Env.PyDict_SetItem(m, b, I, K)
	a = m.M
	if L < 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[215])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	R = m.Env.PyDict_SetItem(m, b, O, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[216])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	W = m.Env.PyDict_SetItem(m, b, T, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[217])))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	ab = m.Env.PyDict_SetItem(m, b, Y, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[218])))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	ag = m.Env.PyDict_SetItem(m, b, ad, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[219])))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	al = m.Env.PyDict_SetItem(m, b, ai, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[220])))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = m.Env.PyDict_SetItem(m, b, an, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[221])))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = *(*int32)(unsafe.Add(a, uint32(at)+56))
	av = m.Env.PyDict_SetItem(m, b, as, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[222])))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	aA = m.Env.PyDict_SetItem(m, b, ax, az)
	a = m.M
	if aA < 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[223])))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	aF = m.Env.PyDict_SetItem(m, b, aC, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[224])))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+68))
	aK = m.Env.PyDict_SetItem(m, b, aH, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[225])))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	aP = m.Env.PyDict_SetItem(m, b, aM, aO)
	a = m.M
	if aP < 0 {
		goto a
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[226])))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	aU = m.Env.PyDict_SetItem(m, b, aR, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[227])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+80))
	aZ = m.Env.PyDict_SetItem(m, b, aW, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[228])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	a4 = m.Env.PyDict_SetItem(m, b, a1, a3)
	a = m.M
	if a4 < 0 {
		goto a
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[229])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	a9 = m.Env.PyDict_SetItem(m, b, a6, a8)
	a = m.M
	if a9 < 0 {
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[230])))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	be = m.Env.PyDict_SetItem(m, b, bb, bd)
	a = m.M
	if be < 0 {
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[231])))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+96))
	bj = m.Env.PyDict_SetItem(m, b, bg, bi)
	a = m.M
	if bj < 0 {
		goto a
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[232])))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+100))
	bo = m.Env.PyDict_SetItem(m, b, bl, bn)
	a = m.M
	if bo < 0 {
		goto a
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[233])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+104))
	bt = m.Env.PyDict_SetItem(m, b, bq, bs)
	a = m.M
	if bt < 0 {
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[234])))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+108))
	by = m.Env.PyDict_SetItem(m, b, bv, bx)
	a = m.M
	if by < 0 {
		goto a
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[235])))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	bD = m.Env.PyDict_SetItem(m, b, bA, bC)
	a = m.M
	if bD < 0 {
		goto a
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[236])))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+116))
	bI = m.Env.PyDict_SetItem(m, b, bF, bH)
	a = m.M
	if bI < 0 {
		goto a
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[237])))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+120))
	bN = m.Env.PyDict_SetItem(m, b, bK, bM)
	a = m.M
	if bN < 0 {
		goto a
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[238])))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+124))
	bS = m.Env.PyDict_SetItem(m, b, bP, bR)
	a = m.M
	if bS < 0 {
		goto a
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[239])))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	bX = m.Env.PyDict_SetItem(m, b, bU, bW)
	a = m.M
	if bX < 0 {
		goto a
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[240])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+132))
	b2 = m.Env.PyDict_SetItem(m, b, bZ, b1)
	a = m.M
	if b2 < 0 {
		goto a
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[241])))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+136))
	b7 = m.Env.PyDict_SetItem(m, b, b4, b6)
	a = m.M
	if b7 < 0 {
		goto a
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[242])))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+140))
	cc = m.Env.PyDict_SetItem(m, b, b9, cb)
	a = m.M
	if cc < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	cd = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < d {
		goto c
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cf
	return c
b:
	g = m.G1
	Fn8298(m, g+94800, 1082, g+2515)
	a = m.M
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn8289(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, c, cc, d, cd, ce, e int32
	var f, g int32
	b = m.Env.X_PyDict_NewPresized(m, int32(34))
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[210])))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.Env.PyDict_SetItem(m, b, o, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[211])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = m.Env.PyDict_SetItem(m, b, t, v)
	a = m.M
	if w < 0 {
		goto a
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[212])))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = m.Env.PyDict_SetItem(m, b, y, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[213])))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	G = m.Env.PyDict_SetItem(m, b, D, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[214])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+28))
	L = m.Env.PyDict_SetItem(m, b, I, K)
	a = m.M
	if L < 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[215])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	R = m.Env.PyDict_SetItem(m, b, O, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[216])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	W = m.Env.PyDict_SetItem(m, b, T, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[217])))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	ab = m.Env.PyDict_SetItem(m, b, Y, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[218])))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	ag = m.Env.PyDict_SetItem(m, b, ad, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[219])))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	al = m.Env.PyDict_SetItem(m, b, ai, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[220])))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = m.Env.PyDict_SetItem(m, b, an, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[221])))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = *(*int32)(unsafe.Add(a, uint32(at)+56))
	av = m.Env.PyDict_SetItem(m, b, as, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[222])))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	aA = m.Env.PyDict_SetItem(m, b, ax, az)
	a = m.M
	if aA < 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[223])))
	aD = m.G52
	aE = m.Env.PyDict_SetItem(m, b, aC, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[224])))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+64))
	aJ = m.Env.PyDict_SetItem(m, b, aG, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[225])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[226])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[227])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[228])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+80))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[229])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+84))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[230])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+88))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[231])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+92))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[232])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+96))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[233])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+100))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[234])))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+104))
	bx = m.Env.PyDict_SetItem(m, b, bu, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[235])))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+108))
	bC = m.Env.PyDict_SetItem(m, b, bz, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[236])))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+112))
	bH = m.Env.PyDict_SetItem(m, b, bE, bG)
	a = m.M
	if bH < 0 {
		goto a
	}
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[237])))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+116))
	bM = m.Env.PyDict_SetItem(m, b, bJ, bL)
	a = m.M
	if bM < 0 {
		goto a
	}
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[238])))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+120))
	bR = m.Env.PyDict_SetItem(m, b, bO, bQ)
	a = m.M
	if bR < 0 {
		goto a
	}
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[239])))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+124))
	bW = m.Env.PyDict_SetItem(m, b, bT, bV)
	a = m.M
	if bW < 0 {
		goto a
	}
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[240])))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	b1 = m.Env.PyDict_SetItem(m, b, bY, b0)
	a = m.M
	if b1 < 0 {
		goto a
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[241])))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+132))
	b6 = m.Env.PyDict_SetItem(m, b, b3, b5)
	a = m.M
	if b6 < 0 {
		goto a
	}
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[242])))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+136))
	cb = m.Env.PyDict_SetItem(m, b, b8, ca)
	a = m.M
	if cb < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	cc = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < d {
		goto c
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ce
	return c
b:
	g = m.G1
	Fn8298(m, g+94800, 1162, g+2515)
	a = m.M
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn8291(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, c, cd, d, ce, cf int32
	var e, f, g int32
	b = m.Env.X_PyDict_NewPresized(m, int32(34))
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[210])))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.Env.PyDict_SetItem(m, b, o, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[211])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = m.Env.PyDict_SetItem(m, b, t, v)
	a = m.M
	if w < 0 {
		goto a
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[212])))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = m.Env.PyDict_SetItem(m, b, y, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[213])))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	G = m.Env.PyDict_SetItem(m, b, D, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[214])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+28))
	L = m.Env.PyDict_SetItem(m, b, I, K)
	a = m.M
	if L < 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[215])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	R = m.Env.PyDict_SetItem(m, b, O, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[216])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	W = m.Env.PyDict_SetItem(m, b, T, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[217])))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	ab = m.Env.PyDict_SetItem(m, b, Y, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[218])))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	ag = m.Env.PyDict_SetItem(m, b, ad, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[219])))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	al = m.Env.PyDict_SetItem(m, b, ai, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[220])))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = m.Env.PyDict_SetItem(m, b, an, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[221])))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = *(*int32)(unsafe.Add(a, uint32(at)+56))
	av = m.Env.PyDict_SetItem(m, b, as, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[222])))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	aA = m.Env.PyDict_SetItem(m, b, ax, az)
	a = m.M
	if aA < 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[223])))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	aF = m.Env.PyDict_SetItem(m, b, aC, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[224])))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+68))
	aK = m.Env.PyDict_SetItem(m, b, aH, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[225])))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	aP = m.Env.PyDict_SetItem(m, b, aM, aO)
	a = m.M
	if aP < 0 {
		goto a
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[226])))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	aU = m.Env.PyDict_SetItem(m, b, aR, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[227])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+80))
	aZ = m.Env.PyDict_SetItem(m, b, aW, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[228])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	a4 = m.Env.PyDict_SetItem(m, b, a1, a3)
	a = m.M
	if a4 < 0 {
		goto a
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[229])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	a9 = m.Env.PyDict_SetItem(m, b, a6, a8)
	a = m.M
	if a9 < 0 {
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[230])))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	be = m.Env.PyDict_SetItem(m, b, bb, bd)
	a = m.M
	if be < 0 {
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[231])))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+96))
	bj = m.Env.PyDict_SetItem(m, b, bg, bi)
	a = m.M
	if bj < 0 {
		goto a
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[232])))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+100))
	bo = m.Env.PyDict_SetItem(m, b, bl, bn)
	a = m.M
	if bo < 0 {
		goto a
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[233])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+104))
	bt = m.Env.PyDict_SetItem(m, b, bq, bs)
	a = m.M
	if bt < 0 {
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[234])))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+108))
	by = m.Env.PyDict_SetItem(m, b, bv, bx)
	a = m.M
	if by < 0 {
		goto a
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[235])))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	bD = m.Env.PyDict_SetItem(m, b, bA, bC)
	a = m.M
	if bD < 0 {
		goto a
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[236])))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+116))
	bI = m.Env.PyDict_SetItem(m, b, bF, bH)
	a = m.M
	if bI < 0 {
		goto a
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[237])))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+120))
	bN = m.Env.PyDict_SetItem(m, b, bK, bM)
	a = m.M
	if bN < 0 {
		goto a
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[238])))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+124))
	bS = m.Env.PyDict_SetItem(m, b, bP, bR)
	a = m.M
	if bS < 0 {
		goto a
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[239])))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	bX = m.Env.PyDict_SetItem(m, b, bU, bW)
	a = m.M
	if bX < 0 {
		goto a
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[240])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+132))
	b2 = m.Env.PyDict_SetItem(m, b, bZ, b1)
	a = m.M
	if b2 < 0 {
		goto a
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[241])))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+136))
	b7 = m.Env.PyDict_SetItem(m, b, b4, b6)
	a = m.M
	if b7 < 0 {
		goto a
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[242])))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+140))
	cc = m.Env.PyDict_SetItem(m, b, b9, cb)
	a = m.M
	if cc < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	cd = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < d {
		goto c
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cf
	return c
b:
	g = m.G1
	Fn8298(m, g+94800, 1245, g+2515)
	a = m.M
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn8292(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, c, cd, d, ce, cf int32
	var e, f, g int32
	b = m.Env.X_PyDict_NewPresized(m, int32(34))
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[210])))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.Env.PyDict_SetItem(m, b, o, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[211])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = m.Env.PyDict_SetItem(m, b, t, v)
	a = m.M
	if w < 0 {
		goto a
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[212])))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = m.Env.PyDict_SetItem(m, b, y, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[213])))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	G = m.Env.PyDict_SetItem(m, b, D, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[214])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+28))
	L = m.Env.PyDict_SetItem(m, b, I, K)
	a = m.M
	if L < 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[215])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	R = m.Env.PyDict_SetItem(m, b, O, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[216])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	W = m.Env.PyDict_SetItem(m, b, T, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[217])))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	ab = m.Env.PyDict_SetItem(m, b, Y, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[218])))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	ag = m.Env.PyDict_SetItem(m, b, ad, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[219])))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	al = m.Env.PyDict_SetItem(m, b, ai, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[220])))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = m.Env.PyDict_SetItem(m, b, an, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[221])))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = *(*int32)(unsafe.Add(a, uint32(at)+56))
	av = m.Env.PyDict_SetItem(m, b, as, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[222])))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	aA = m.Env.PyDict_SetItem(m, b, ax, az)
	a = m.M
	if aA < 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[223])))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	aF = m.Env.PyDict_SetItem(m, b, aC, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[224])))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+68))
	aK = m.Env.PyDict_SetItem(m, b, aH, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[225])))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	aP = m.Env.PyDict_SetItem(m, b, aM, aO)
	a = m.M
	if aP < 0 {
		goto a
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[226])))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	aU = m.Env.PyDict_SetItem(m, b, aR, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[227])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+80))
	aZ = m.Env.PyDict_SetItem(m, b, aW, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[228])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	a4 = m.Env.PyDict_SetItem(m, b, a1, a3)
	a = m.M
	if a4 < 0 {
		goto a
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[229])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	a9 = m.Env.PyDict_SetItem(m, b, a6, a8)
	a = m.M
	if a9 < 0 {
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[230])))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	be = m.Env.PyDict_SetItem(m, b, bb, bd)
	a = m.M
	if be < 0 {
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[231])))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+96))
	bj = m.Env.PyDict_SetItem(m, b, bg, bi)
	a = m.M
	if bj < 0 {
		goto a
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[232])))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+100))
	bo = m.Env.PyDict_SetItem(m, b, bl, bn)
	a = m.M
	if bo < 0 {
		goto a
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[233])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+104))
	bt = m.Env.PyDict_SetItem(m, b, bq, bs)
	a = m.M
	if bt < 0 {
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[234])))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+108))
	by = m.Env.PyDict_SetItem(m, b, bv, bx)
	a = m.M
	if by < 0 {
		goto a
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[235])))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	bD = m.Env.PyDict_SetItem(m, b, bA, bC)
	a = m.M
	if bD < 0 {
		goto a
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[236])))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+116))
	bI = m.Env.PyDict_SetItem(m, b, bF, bH)
	a = m.M
	if bI < 0 {
		goto a
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[237])))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+120))
	bN = m.Env.PyDict_SetItem(m, b, bK, bM)
	a = m.M
	if bN < 0 {
		goto a
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[238])))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+124))
	bS = m.Env.PyDict_SetItem(m, b, bP, bR)
	a = m.M
	if bS < 0 {
		goto a
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[239])))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	bX = m.Env.PyDict_SetItem(m, b, bU, bW)
	a = m.M
	if bX < 0 {
		goto a
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[240])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+132))
	b2 = m.Env.PyDict_SetItem(m, b, bZ, b1)
	a = m.M
	if b2 < 0 {
		goto a
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[241])))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+136))
	b7 = m.Env.PyDict_SetItem(m, b, b4, b6)
	a = m.M
	if b7 < 0 {
		goto a
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[242])))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+140))
	cc = m.Env.PyDict_SetItem(m, b, b9, cb)
	a = m.M
	if cc < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	cd = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < d {
		goto c
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cf
	return c
b:
	g = m.G1
	Fn8298(m, g+94800, 1288, g+2515)
	a = m.M
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn8988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, z, aj, i, A, r, B, s, C, ak, al, t, D, u, E int32
	var j, am, an, ao, ap, aq, F, v, w, G, ar, H, I, x, d, e int32
	var as, at, au, av, J, c, K, L, aw, y, ax, g, N, O, ay, az int32
	var aA, P, f, Q, aB, aC, R, S, T, U, V, W, X, Y, k, l int32
	var Z, aa, ab, ac, h, n, aD, aE, aF, o, ad, ae, p, af, ag, ah int32
	var q int32
	var aG int64
	_, _ = ao, aF
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	aG = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 58353
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27538
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, j+124398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ah = m.G1
	Fn8736(m, ah+58313, 1377, ah+3760)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 58353
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+124398, b+32)
	a = m.M
	goto b
s:
	h = d + 2
	goto a
t:
	h = d + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[245])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[246])))
	ax = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aw, y, ax)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	Q = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	R = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483645), int32(0))
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if R == 0 {
		goto e
	}
	k = R
w:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		q = k
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		q = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = k
	goto g
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if ar == 0 {
		h = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = x
	e = b + 56 + x<<2
z:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as == 0 {
		h = d
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if at != 0 {
		goto A
	}
	h = d + 1
	goto a
p:
	ap = m.G1
	aq = Fn8873(m, l3, A, b+64, b+56, l2, i, ap+58353)
	a = m.M
	if aq < 0 {
		goto b
	}
	goto n
i:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	ak = m.G1
	al = Fn8873(m, l3, A, b+64, b+56, l2, i, ak+58353)
	a = m.M
	if al < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	au = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if au == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if av == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto d
e:
	Y = m.G1
	Fn8736(m, Y+58313, 1390, Y+3760)
	a = m.M
	k = 0
	goto w
o:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ay = m.G22
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, O, az)
	a = m.M
	if aA == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn8739(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto k
}
func Fn9107(m *base.Module) int32 {
	a := m.M
	var X, b, u, Y, v, d, Z, aa, ab, ac, ad, ae, af, ag, w, i int32
	var ah, ai, x, j, aj, ak, y, c, al, am, an, ao, ap, aq, ar, as int32
	var at, z, k, au, av, A, B, C, f, aw, ax, ay, D, l, az, aA int32
	var E, F, aB, G, n, aC, aD, H, o, aE, aF, I, J, aG, K, L int32
	var aH, N, p, aI, aJ, O, q, aK, aL, P, e, aM, aN, aO, aP, aQ int32
	var Q, r, aR, aS, R, g, aT, aU, aV, S, h, aW, aX, aY, T, s int32
	var aZ, a0, U, t, a1, a2, V, W int32
	var a3 int64
	X = m.G0
	b = X - 48
	m.G0 = b
	u = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[250]))) = v
	if v == 0 {
		goto a
	}
	d = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	w = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[262]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[265]))) = y
	if y == 0 {
		goto a
	}
	c = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	z = m.Env.PyTuple_FromArray(m, b, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[267]))) = z
	if z == 0 {
		goto a
	}
	k = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[270]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(a3, int64(32))
	C = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[272]))) = C
	if C == 0 {
		goto a
	}
	f = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	D = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[275]))) = D
	if D == 0 {
		goto a
	}
	l = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[278]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[279]))) = G
	if G == 0 {
		goto a
	}
	n = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	H = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[282]))) = H
	if H == 0 {
		goto a
	}
	o = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[285]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[287]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	N = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[289]))) = N
	if N == 0 {
		goto a
	}
	p = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	O = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[291]))) = O
	if O == 0 {
		goto a
	}
	q = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[293]))) = P
	if P == 0 {
		goto a
	}
	e = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	Q = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297]))) = Q
	if Q == 0 {
		goto a
	}
	r = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[298]))) = R
	if R == 0 {
		goto a
	}
	g = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	S = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[299]))) = S
	if S == 0 {
		goto a
	}
	h = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	T = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[300]))) = T
	if T == 0 {
		goto a
	}
	s = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[301]))) = U
	if U == 0 {
		goto a
	}
	t = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	V = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[304]))) = V
	if V != 0 {
		W = 0
		goto b
	}
a:
	W = -1
b:
	m.G0 = b + 48
	return W
}
func Fn9305(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ay, b, az, v, F, aA, aB, g, w, aC, aD, aE, aF, G, h, H int32
	var aG, x, I, aH, aI, d, aJ, y, J, aK, aL, e, K, aM, z, aN int32
	var n, L, N, aO, aP, aQ, O, f, aR, P, aS, Q, aT, aU, c, s int32
	var R, t, aV, aW, aX, aY, S, T, u, aZ, a0, a1, A, B, C, U int32
	var o, a2, a3, D, E, V, W, X, Y, Z, i, p, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, j, k, l, ao, q, ap int32
	var r, aq, ar, as, at, au, av, aw, ax int32
	ay = m.G0
	b = ay - 80
	m.G0 = b
	az = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[305])))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		g = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[305])))
	g = aB
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	w = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = Fn9193(m, b+48, 5, aF<<1+12, G<<25>>31+int32(uint32(G)>>2)&7)
	a = m.M
	if h != 0 {
		goto o
	}
	H = 0
	j = H
	k = 1344
	l = H
a:
	ao = m.G1
	Fn9125(m, ao+5714, k, ao+2093)
	a = m.M
	q = j
	ap = 0
	r = l
p:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if h == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	if r == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
c:
	if q == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	m.G0 = b + 80
	return ap
o:
	aG = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[309])))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		d = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[309])))
	d = aI
q:
	aJ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[310])))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		e = y
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[310])))
	e = aL
r:
	K = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[311])))
	z = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[312])))
	aN = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aM, z, aN)
	a = m.M
	if n == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		f = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
	f = n
h:
	aR = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[313])))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if Q == 0 {
		goto t
	}
	aT = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, P)
	a = m.M
	c = aT
u:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto v
	}
	if 1073741823 < s {
		goto i
	}
	R = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	t = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	u = 7
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = 25
	B = 31
	C = 2
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = Fn9193(m, b+16, u, aZ+a0+a1+15, T<<(uint(A)%32)>>(uint(B)%32)+int32(uint32(T)>>(uint(C)%32))&u|(S<<(uint(A)%32)>>(uint(B)%32)+int32(uint32(S)>>(uint(C)%32))&u)|(U<<(uint(A)%32)>>(uint(B)%32)+int32(uint32(U)>>(uint(C)%32))&u))
	a = m.M
	if o == 0 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G12
	if a2 == a3 {
		goto x
	}
	Z = b + 12
	i = 0
	p = c
	aa = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	ab = Fn9118(m, p, Z, aa)
	a = m.M
	if i == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if ab != 0 {
		q = e
		ap = ab
		r = d
		goto p
	}
f:
	j = e
	k = 1347
	l = d
	goto a
s:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto z
	}
	aO = m.G22
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, N, aP)
	a = m.M
	if aQ == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	O = Fn9128(m, z)
	a = m.M
	if O == 0 {
		goto f
	}
	f = O
	goto h
t:
	aU = m.Env.PyObject_GetAttr(m, f, P)
	a = m.M
	c = aU
	goto u
l:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto f
w:
	ak = 1347
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		j = e
		k = ak
		l = d
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		j = e
		k = ak
		l = d
		goto a
	}
	an = c
	goto l
v:
	ai = 1347
	if 1073741823 < s {
		j = e
		k = ai
		l = d
		goto a
	}
	aj = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj == 0 {
		an = f
		goto l
	}
	j = e
	k = ai
	l = d
	goto a
x:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
A:
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
B:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	Z = b + 8
	i = E
	p = D
	aa = 2
	goto y
}
func Fn10388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, B, ak, i, C, r, D, s, E, al, am, t, F, u, G int32
	var j, an, ao, ap, aq, ar, H, v, w, I, as, J, K, x, e, f int32
	var at, au, av, aw, L, c, y, N, z, A, ax, ay, d, O, az, aA int32
	var k, P, Q, R, S, T, U, V, W, X, Y, Z, g, l, aa, ab int32
	var ac, ad, h, n, aB, aC, aD, o, ae, af, p, ag, ah, ai, q int32
	var aE int64
	_, _ = ap, aD
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	B = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	aE = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 106134
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27538
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, j+124398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ai = m.G1
	Fn10248(m, ai+106110, 82, ai+2765)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 106134
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, n+124398, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		z = y
		goto u
	}
	N = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	z = N
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	d = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[322])))
	if d == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
w:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[323])))
	k = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483647), d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto n
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		q = g
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	H = (2 - l2) & 3
	if H == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	I = H
y:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == 0 {
		h = v
		goto a
	}
	J = v + 1
	K = I + -1
	if K != 0 {
		v = J
		w = w + 4
		I = K
		goto y
	}
	x = J
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = x
	f = b + 56 + x<<2
z:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		h = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	aq = m.G1
	ar = Fn10381(m, l3, C, b+64, b+56, l2, i, aq+106134)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	al = m.G1
	am = Fn10381(m, l3, C, b+64, b+56, l2, i, al+106134)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aw == 0 {
		goto t
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto z
	}
	goto d
e:
	Z = m.G1
	Fn10248(m, Z+106110, 84, Z+2765)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < z {
		goto e
	}
	Y = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn11139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ah, b, E, j, F, r, G, s, H, t, I, u, ai, aj, v int32
	var J, w, K, x, L, k, ak, al, am, y, an, ao, N, O, z, A int32
	var ap, B, C, d, e, aq, ar, as, at, P, f, c, Q, au, av, g int32
	var R, S, T, U, V, l, W, X, Y, Z, h, n, aw, ax, ay, o int32
	var aa, ab, p, ac, ad, q, ae, af, ag, i int32
	var az, aA int64
	_, _ = am, ay
	D = 0
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == D {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 44703
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+124398, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn11015(m, ag+44671, 130, ag+2158)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 44703
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124398, b+32)
	a = m.M
	goto c
r:
	h = e + 2
	goto a
s:
	h = e + 3
	goto a
t:
	h = l2 + A
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, av, b+64, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g != 0 {
		goto v
	}
	T = m.G1
	Fn11015(m, T+44671, 132, T+2158)
	a = m.M
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if f == 0 {
		i = g
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		i = g
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
n:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto w
	}
	z = b + 80 + l2<<2
	A = 0
x:
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if ap == 0 {
		goto t
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto x
	}
	C = l2 + B
w:
	if uint32(l2) < 3 {
		goto b
	}
	d = b + 80 + C<<2
	e = C
y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq == 0 {
		h = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ar != 0 {
		goto z
	}
	h = e + 1
	goto a
o:
	y = 0
	an = m.G1
	ao = Fn11120(m, l3, F, b+64, y, b+80, l2, j, an+44703, y)
	a = m.M
	if ao < y {
		goto c
	}
	goto n
i:
	if l2 != 3 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto b
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	ai = m.G1
	aj = Fn11120(m, l3, F, b+64, u, b+80, l2, j, ai+44703, u)
	a = m.M
	if aj < u {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
z:
	as = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if at == 0 {
		goto s
	}
	P = e + 4
	if P != 3 {
		d = d + 16
		e = P
		goto y
	}
	goto b
	goto b
}
func Fn11321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ai, b, aj, w, x, A, ak, al, e, q, am, an, ao, r, B int32
	var g, C, ap, aq, D, ar, as, s, at, au, av, E, F, aw, d, i int32
	var G, t, H, ax, I, J, j, ay, az, K, L, N, O, f, P, aA int32
	var k, aB, aC, aD, aE, aF, c, Q, R, S, T, aG, aH, y, aI, aJ int32
	var aK, l, U, V, W, aL, aM, aN, h, X, Y, aO, aP, Z, aa, ab int32
	var n, o, ac, ad, u, v, ae, af, ag, p int32
	var aQ, ah int64
	_, _, _, _ = ao, av, ay, aM
	z = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	aj = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == z {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 72515
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 124857
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, s+124398, b)
	a = m.M
a:
	ag = m.G1
	Fn11198(m, ag+72488, 86, ag+1772)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
i:
	i = 0
	if d == i {
		n = i
		o = i
		goto c
	}
	G = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[329])))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[330])))
	if H < 1 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ax != 16 {
		goto j
	}
	I = m.G1
	J = H + -1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[330]))) = J
	j = *(*int32)(unsafe.Add(a, uint32(I+1055988+J<<2)+1000))
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(j))) = ah
	ay = m.Env.PyObject_Init(m, j, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	f = j
q:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
r:
	aA = m.G2
	k = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[331])))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[332])))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[333])))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[334])))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[335])))
	c = Fn11318(m, aB, aA+6137, aC, f, aD, aE, aF)
	a = m.M
	if c == 0 {
		l = f
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aH)
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	if aG == y {
		goto s
	}
	aI = m.G1
	aJ = m.G9
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.Env.PyErr_SetString(m, aK, aI+54673)
	a = m.M
	n = c
	o = y
c:
	Fn11178(m, o)
	a = m.M
	Fn11178(m, n)
	a = m.M
	ac = m.G1
	Fn11198(m, ac+72488, 87, ac+1772)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		p = i
		goto b
	}
	u = ad
	v = i
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		p = v
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		p = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = v
	goto b
u:
	aw = m.Env.PyObject_GetItem(m, g, D)
	a = m.M
	d = aw
	goto i
v:
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = m.G16
	aq = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[328])))
	if C == ap {
		goto w
	}
	ar = m.G35
	if C != ar {
		goto u
	}
w:
	as = Fn11319(m, g, D)
	a = m.M
	d = as
	goto i
g:
	if l2 != 1 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	g = r
	goto e
h:
	ak = m.G1
	al = Fn11299(m, l3, l1+l2<<2, b+64, b+76, l2, w, ak+72515)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < 0 {
		goto v
	}
	if l2 != 0 {
		g = e
		goto e
	}
	if e != 0 {
		g = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 72515
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 124857
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, q+124398, b+32)
	a = m.M
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto h
f:
	n = 0
	o = d
	goto c
s:
	aL = m.G5
	aM = Fn11217(m, c, aL, b+64)
	a = m.M
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aN)
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if h != 0 {
		goto z
	}
	n = c
	o = 0
	goto c
d:
	U = m.G1
	Fn11198(m, U+34623, 87, U+1772)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
j:
	az = *(*int32)(unsafe.Add(a, uint32(t)+152))
	K = m.T0[az].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if K != 0 {
		f = K
		goto q
	}
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		l = L
		goto d
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	l = O
	goto d
z:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[336])))
	Z = m.Env.PyUnicode_Join(m, aP, h)
	a = m.M
	if Z == 0 {
		n = 0
		o = h
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	u = g
	v = Z
	goto t
}
func Fn11436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, G, ap, n, H, v, I, w, J, x, aq, ar, y, K, z int32
	var L, o, as, at, au, A, av, aw, N, B, C, O, ax, P, Q, D int32
	var e, f, ay, az, aA, aB, R, aC, aD, p, g, aE, aF, aG, S, E int32
	var aH, T, c, aI, U, aJ, V, aK, aL, W, aM, aN, aO, X, q, Y int32
	var Z, aa, ab, ac, aP, h, ad, F, ae, i, j, af, ag, d, r, ah int32
	var ai, k, s, aQ, aR, aS, t, aj, ak, u, al, am, an, l int32
	var aT int64
	_, _ = au, aS
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aT = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	if l3 == 0 {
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
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 21517
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27538
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+124398, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	an = m.G1
	Fn11354(m, an+21498, 108, an+1743)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 21517
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27538
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, s+124398, b+32)
	a = m.M
	goto c
r:
	k = e + 2
	goto a
s:
	k = e + 3
	goto a
f:
	aC = m.G1
	aD = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aE = m.G15
	if p != aD {
		goto t
	}
	aa = aE
	ab = aC + 62359
	ac = 0
u:
	aP = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.Env.PyErr_SetString(m, aP, ab)
	a = m.M
	h = ac
b:
	Fn11336(m, h)
	a = m.M
	ad = m.G1
	Fn11354(m, ad+21498, 116, ad+1743)
	a = m.M
	F = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == F {
		d = F
		goto h
	}
	i = ae
	j = F
i:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		d = j
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		d = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = j
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = d
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		l = d
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		l = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = d
	goto e
l:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto v
	}
	B = l2
	C = b + 72 + l2<<2
	O = N
w:
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if ax == 0 {
		k = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto w
	}
	D = P
v:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = D
	f = b + 72 + D<<2
x:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if ay == 0 {
		k = e
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if az != 0 {
		goto y
	}
	k = e + 1
	goto a
o:
	A = 0
	av = m.G1
	aw = Fn11437(m, l3, H, b+56, A, b+72, l2, n, av+21517, A)
	a = m.M
	if aw < A {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	aq = m.G1
	ar = Fn11437(m, l3, H, b+56, x, b+72, l2, n, aq+21517, x)
	a = m.M
	if ar < x {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
y:
	aA = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aA == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aB == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto x
	}
	goto f
t:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aG = m.G16
	if aF != aG {
		goto D
	}
	S = m.Env.PyDict_Copy(m, p)
	a = m.M
	if S != 0 {
		c = S
		goto m
	}
	h = 0
	goto b
m:
	aI = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[339])))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	if V == 0 {
		goto E
	}
	aK = m.G1
	aL = m.Env.Py_EnterRecursiveCall(m, aK+12755)
	a = m.M
	if aL == 0 {
		goto F
	}
	h = c
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	aH = m.G16
	T = Fn11362(m, aH, b+60, -2147483647)
	a = m.M
	if T == E {
		h = E
		goto b
	}
	c = T
	goto m
G:
	aa = aN
	ab = aM + 51292
	ac = c
	goto u
n:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		i = g
		j = q
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		i = g
		j = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = g
	j = q
	goto i
E:
	X = m.Env.PyObject_Call(m, g, U, c)
	a = m.M
	if X != 0 {
		q = X
		goto n
	}
	h = c
	goto b
F:
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, g, U, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if W != 0 {
		q = W
		goto n
	}
	aM = m.G1
	aN = m.G20
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto G
	}
	h = c
	goto b
}
func Fn11706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, l, c, ay, az, aA, aB, aC, j, H, aD, aE, aF, I, aG, aH int32
	var J, K, n, aI, L, N, v, aJ, aK, w, b, k, f, aL, aM, O int32
	var aN, x, P, y, Q, R, z, A, S, T, aO, aP, aQ, U, V, W int32
	var X, Y, o, Z, p, aa, ab, aR, ac, B, aS, ad, aT, aU, d, q int32
	var aV, aW, aX, aY, ae, af, ag, ah, aZ, ai, C, a0, aj, a1, a2, e int32
	var a3, a4, a5, a6, ak, al, am, an, a7, ao, D, a8, ap, a9, ba, E int32
	var r, aq, ar, g, h, s, t, as, at, i, au, av, F, bb, aw, u int32
	var G int32
	_ = aF
	ax = m.G0
	l = ax - 16
	m.G0 = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ay {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = l + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11520(m, l0)
	a = m.M
	G = u
	goto i
a:
	F = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bb == F {
		u = F
		goto c
	}
	aw = m.G1
	Fn11652(m)
	a = m.M
	Fn11507(m, aw+35791, 841, aw+2541)
	a = m.M
	u = F
	goto c
d:
	if i == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		i = t
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		i = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = t
	goto d
b:
	if g == 0 {
		i = h
		goto d
	}
	s = g
	t = h
	goto j
f:
	f = w
k:
	if k != 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = m.G14
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL != aM {
		goto v
	}
	if O <= f {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aN+f<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if P < 1073741824 {
		R = P
		z = x
		goto l
	}
	A = x
m:
	o = f + 1
	Z = A
w:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	if p == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	aR = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[340])))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if ad == 0 {
		goto x
	}
	aT = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, B, ac)
	a = m.M
	d = aT
y:
	q = 0
	if d == q {
		g = b
		h = q
		goto b
	}
	aV = m.G18
	if d == aV {
		goto n
	}
	aW = m.G17
	if d == aW {
		goto n
	}
	aX = m.G5
	if d != aX {
		goto z
	}
n:
	aY = m.G18
	af = base.B2i32(d == aY)
A:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if af != 0 {
		f = o
		goto k
	}
	aZ = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[341])))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aj == 0 {
		goto B
	}
	a1 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, C, ai)
	a = m.M
	e = a1
C:
	if e == 0 {
		g = b
		h = q
		goto b
	}
	a3 = m.G18
	if e == a3 {
		goto p
	}
	a4 = m.G17
	if e == a4 {
		goto p
	}
	a5 = m.G5
	if e != a5 {
		goto D
	}
p:
	a6 = m.G18
	al = base.B2i32(e == a6)
E:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if al == 0 {
		f = o
		goto k
	}
	a7 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[342])))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ap == 0 {
		goto F
	}
	a9 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, D, ao)
	a = m.M
	E = a9
G:
	if E == 0 {
		g = b
		h = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = E
	goto i
t:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	if l2 == v {
		g = N
		h = v
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = aK
	b = N
	k = aJ
	goto f
s:
	az = m.G5
	if l2 == az {
		goto H
	}
	if l2 == 0 {
		goto a
	}
	aA = m.G1
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+36494)
	a = m.M
	goto a
H:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = H + 117058
		aD = m.G41
		aE = *(*int32)(unsafe.Add(a, uint32(aD)))
		aF = m.Env.PyErr_Format(m, aE, H+9011, l)
		a = m.M
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aG = m.G14
	if I == aG {
		goto I
	}
	aH = m.G13
	if I != aH {
		goto J
	}
I:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		K = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
	K = 0
K:
	w = 0
	b = j
	k = K
	goto f
J:
	n = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if n == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aI)+112))
	if L != 0 {
		w = -1
		b = n
		k = L
		goto f
	}
	s = n
	t = 0
	goto j
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto r
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		u = W
		goto c
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	u = Y
	goto c
u:
	S = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if S != 0 {
		o = f
		Z = S
		goto w
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto e
	}
	aO = m.G25
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = Fn11531(m, T, aP)
	a = m.M
	if aQ != 0 {
		goto L
	}
	g = b
	h = 0
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
	A = z
	goto m
v:
	if O <= f {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		A = y
		goto m
	}
	R = Q
	z = y
	goto l
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
x:
	aU = m.Env.PyObject_GetAttr(m, B, ac)
	a = m.M
	d = aU
	goto y
z:
	ae = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ae {
		af = ae
		goto A
	}
	g = b
	h = d
	goto b
B:
	a2 = m.Env.PyObject_GetAttr(m, C, ai)
	a = m.M
	e = a2
	goto C
D:
	ak = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ak {
		al = ak
		goto E
	}
	g = b
	h = e
	goto b
F:
	ba = m.Env.PyObject_GetAttr(m, D, ao)
	a = m.M
	E = ba
	goto G
}
func Fn11709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, l, c, ay, az, aA, aB, aC, j, H, aD, aE, aF, I, aG, aH int32
	var J, K, n, aI, L, N, v, aJ, aK, w, b, k, f, aL, aM, O int32
	var aN, x, P, y, Q, R, z, A, S, T, aO, aP, aQ, U, V, W int32
	var X, Y, o, Z, p, aa, ab, aR, ac, B, aS, ad, aT, aU, d, q int32
	var aV, aW, aX, aY, ae, af, ag, ah, aZ, ai, C, a0, aj, a1, a2, e int32
	var a3, a4, a5, a6, ak, al, am, an, a7, ao, D, a8, ap, a9, ba, E int32
	var r, aq, ar, g, h, s, t, as, at, i, au, av, F, bb, aw, u int32
	var G int32
	_ = aF
	ax = m.G0
	l = ax - 16
	m.G0 = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ay {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = l + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11520(m, l0)
	a = m.M
	G = u
	goto i
a:
	F = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bb == F {
		u = F
		goto c
	}
	aw = m.G1
	Fn11652(m)
	a = m.M
	Fn11507(m, aw+35791, 842, aw+2541)
	a = m.M
	u = F
	goto c
d:
	if i == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		i = t
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		i = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = t
	goto d
b:
	if g == 0 {
		i = h
		goto d
	}
	s = g
	t = h
	goto j
f:
	f = w
k:
	if k != 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = m.G14
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL != aM {
		goto v
	}
	if O <= f {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aN+f<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if P < 1073741824 {
		R = P
		z = x
		goto l
	}
	A = x
m:
	o = f + 1
	Z = A
w:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	if p == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	aR = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[340])))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if ad == 0 {
		goto x
	}
	aT = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, B, ac)
	a = m.M
	d = aT
y:
	q = 0
	if d == q {
		g = b
		h = q
		goto b
	}
	aV = m.G18
	if d == aV {
		goto n
	}
	aW = m.G17
	if d == aW {
		goto n
	}
	aX = m.G5
	if d != aX {
		goto z
	}
n:
	aY = m.G18
	af = base.B2i32(d == aY)
A:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if af != 0 {
		f = o
		goto k
	}
	aZ = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[341])))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aj == 0 {
		goto B
	}
	a1 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, C, ai)
	a = m.M
	e = a1
C:
	if e == 0 {
		g = b
		h = q
		goto b
	}
	a3 = m.G18
	if e == a3 {
		goto p
	}
	a4 = m.G17
	if e == a4 {
		goto p
	}
	a5 = m.G5
	if e != a5 {
		goto D
	}
p:
	a6 = m.G18
	al = base.B2i32(e == a6)
E:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if al != 0 {
		f = o
		goto k
	}
	a7 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[342])))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ap == 0 {
		goto F
	}
	a9 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, D, ao)
	a = m.M
	E = a9
G:
	if E == 0 {
		g = b
		h = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = E
	goto i
t:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	if l2 == v {
		g = N
		h = v
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = aK
	b = N
	k = aJ
	goto f
s:
	az = m.G5
	if l2 == az {
		goto H
	}
	if l2 == 0 {
		goto a
	}
	aA = m.G1
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+36494)
	a = m.M
	goto a
H:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = H + 117058
		aD = m.G41
		aE = *(*int32)(unsafe.Add(a, uint32(aD)))
		aF = m.Env.PyErr_Format(m, aE, H+9011, l)
		a = m.M
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aG = m.G14
	if I == aG {
		goto I
	}
	aH = m.G13
	if I != aH {
		goto J
	}
I:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		K = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
	K = 0
K:
	w = 0
	b = j
	k = K
	goto f
J:
	n = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if n == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aI)+112))
	if L != 0 {
		w = -1
		b = n
		k = L
		goto f
	}
	s = n
	t = 0
	goto j
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto r
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		u = W
		goto c
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	u = Y
	goto c
u:
	S = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if S != 0 {
		o = f
		Z = S
		goto w
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto e
	}
	aO = m.G25
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = Fn11531(m, T, aP)
	a = m.M
	if aQ != 0 {
		goto L
	}
	g = b
	h = 0
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
	A = z
	goto m
v:
	if O <= f {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		A = y
		goto m
	}
	R = Q
	z = y
	goto l
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
x:
	aU = m.Env.PyObject_GetAttr(m, B, ac)
	a = m.M
	d = aU
	goto y
z:
	ae = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ae {
		af = ae
		goto A
	}
	g = b
	h = d
	goto b
B:
	a2 = m.Env.PyObject_GetAttr(m, C, ai)
	a = m.M
	e = a2
	goto C
D:
	ak = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ak {
		al = ak
		goto E
	}
	g = b
	h = e
	goto b
F:
	ba = m.Env.PyObject_GetAttr(m, D, ao)
	a = m.M
	E = ba
	goto G
}
func Fn11727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, au, b, C, D, u, v, E, w, F, x, av, aw, G, g, H int32
	var y, I, ax, J, ay, K, z, az, h, aA, aB, aC, i, L, N, j int32
	var O, A, B, P, k, Q, R, aD, S, aE, T, l, n, aF, U, c int32
	var aG, V, aH, d, aI, W, X, Y, aJ, aK, aL, o, Z, aa, p, ab int32
	var ac, ad, aM, ae, af, aN, ag, aO, ah, aP, aQ, ai, aj, ak, al, am int32
	var an, e, q, ao, ap, r, aq, ar, s, as, at, f int32
	var aR, aS int64
	_, _, _ = aC, aI, aL
	t = 0
	au = m.G0
	b = au - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == t {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 93776
	aI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	W = d + 6718
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 1 {
		goto s
	}
	X = 2
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	if l2 < 1 {
		goto u
	}
	Y = d + 27538
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, d+124398, b)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	ad = m.G1
	Fn11507(m, ad+88588, 1207, ad+2541)
	a = m.M
	f = 0
b:
	m.G0 = b + 96
	return f
l:
	af = 0
	if af <= ae {
		goto w
	}
	am = 1208
x:
	an = m.G1
	Fn11507(m, an+88588, am, an+2541)
	a = m.M
	e = af
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		f = e
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		f = e
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = e
	goto b
y:
	aM = m.Env.PyObject_SetAttr(m, c, U, n)
	a = m.M
	ae = aM
	goto l
h:
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[345])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	if V == 0 {
		goto y
	}
	aH = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, n)
	a = m.M
	ae = aH
	goto l
i:
	switch l2 + -1 {
	case 0:
		A = t
		goto n
	case 1:
		goto z
	default:
		goto p
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	x = 0
	av = m.G1
	aw = Fn11625(m, l3, l1+l2<<2, b+64, x, b+80, l2, u, av+93776, x)
	a = m.M
	if aw < x {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if G != 0 {
		y = G
		goto A
	}
	g = *(*int32)(unsafe.Add(a, uint32(D)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	y = g
A:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I != 0 {
		z = I
		goto C
	}
	ax = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < J {
		goto D
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = J + 1
D:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	z = K
C:
	if l2 != 0 {
		l = z
		n = y
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if az != 0 {
		l = z
		n = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 124857
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, h+124398, b+32)
	a = m.M
	goto c
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	goto j
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	goto k
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	if A != 0 {
		R = A
		goto H
	}
	k = *(*int32)(unsafe.Add(a, uint32(D)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	R = k
H:
	aD = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < S {
		goto J
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = S + 1
J:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	l = T
	n = R
	goto h
z:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	A = j
	goto n
q:
	W = d + 7192
	goto r
s:
	X = 1
	goto t
u:
	Y = d + 124857
	goto v
w:
	aN = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[346])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if ah == 0 {
		goto L
	}
	aP = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, l)
	a = m.M
	ai = aP
M:
	if 0 <= ai {
		goto N
	}
	am = 1209
	goto x
L:
	aQ = m.Env.PyObject_SetAttr(m, c, ag, l)
	a = m.M
	ai = aQ
	goto M
N:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		e = aj
		goto m
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	e = al
	goto m
}
