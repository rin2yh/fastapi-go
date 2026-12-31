//go:build !arm64 && !amd64

package p43

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42"
	"math"
	"unsafe"
)

func Fn94(m *base.Module, l0 int32) {
	a := m.M
	var O, b, P, Q, n, o, R, S, p, c, q, i, r, T, s, U int32
	var V, W, t, X, Y, u, v, Z, w, aa, x, d, j, k, y, z int32
	var ab, ac, ad, l, A, B, ae, e, C, D, E, af, F, ag, G, ah int32
	var ai, f, H, I, g, J, K, h, L, N, aj, ak, al, am int32
	_ = ae
	O = m.G0
	b = O - 48
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+456)))
	if Q != 0 {
		goto a
	}
	n = b + 44
	o = b + 36
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	p = S + 88
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	*(*int32)(unsafe.Add(a, uint32(b+40))) = c
	if c != 0 {
		goto g
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	*(*int32)(unsafe.Add(a, uint32(o))) = q
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if s != 0 {
		t = s
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<2+-4)))
	t = W
i:
	X = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = Fn451(m, Y, b+4)
	a = m.M
	if u == 0 {
		goto b
	}
	if u != 67 {
		goto j
	}
	v = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if w == v {
		x = v
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = aa
k:
	if x != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(d+480)))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+j<<2+680)))
	if X <= k {
		goto b
	}
	y = j + -1
	z = *(*int32)(unsafe.Add(a, uint32(d+y<<2+1484)))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(d+y+484))))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = m.G0
	l = ad - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	A = -5
	if z == A {
		goto l
	}
	B = z + 1
m:
	ae = Fn89(m, l0, ac, k, B, k, 0, 16927563, b)
	a = m.M
	m.G0 = l + 16
b:
	e = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if e == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	E = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(af+88)))
	if F == E {
		G = E
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = ag
n:
	if G == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	if 0 < ai {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if f == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if g == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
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
	Fn2323(m, h)
	a = m.M
a:
	m.G0 = b + 48
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(c+4)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(n))) = i
	T = Fn1181(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	goto h
l:
	B = A
	goto m
f:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4452(m, am, aj, ak, al)
	a = m.M
	goto a
	goto a
}
func Fn121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, O, d, P, e, j, Q, R, q, S, r, f, T, c, u, v int32
	var b, w, h, k, U, l, V, W, X, Y, Z, aa, x, ab, ac, ad int32
	var y, ae, af, s, z, n, A, t, ag, ah, ai, B, i, C, D, g int32
	var E, F, G, aj, H, I, ak, al, am, an, ao, o, J, K, L, ap int32
	var N, aq, ar int32
	_, _, _ = R, S, T
	p = 0
	if l1 == p {
		d = p
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = O
d:
	if l2 == 0 {
		e = p
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = P
e:
	j = e + d
	Q = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(j) < 1073741825 {
		goto f
	}
	R = Fn4493(m)
	a = m.M
	c = 0
a:
	if c == 0 {
		goto b
	}
	if 1 <= d {
		goto g
	}
	i = 0
c:
	if e < 1 {
		goto b
	}
	if e == 1 {
		J = 0
		K = i
		goto h
	}
	C = i << 2
	D = 0
	g = 4
	E = D
i:
	F = 4
	G = c + F
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	H = -4
	I = l2 + F
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+g+H)))
	*(*int32)(unsafe.Add(a, uint32(aj+C+g+H))) = al
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+g)))
	*(*int32)(unsafe.Add(a, uint32(am+C+g))) = ao
	o = E + -2
	if D-e&2147483646 != o {
		g = g + 8
		E = o
		goto i
	}
	if e&1 == 0 {
		goto b
	}
	J = 0 - o
	K = i - o
h:
	L = 4
	ap = *(*int32)(unsafe.Add(a, uint32(c+L)))
	N = 2
	aq = *(*int32)(unsafe.Add(a, uint32(l2+L)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+J<<(uint(N)%32))))
	*(*int32)(unsafe.Add(a, uint32(ap+K<<(uint(N)%32)))) = ar
b:
	return c
f:
	if j != 0 {
		goto j
	}
	q = 0
k:
	if !(uint32(q) < 4294967284) {
		S = Fn4493(m)
		a = m.M
		c = 0
		goto a
	}
	r = q + 12
	f = Fn5197(m, Q, r)
	a = m.M
	if f != 0 {
		goto l
	}
	T = Fn4493(m)
	a = m.M
	c = 0
	goto a
j:
	q = j<<2 + -4
	goto k
l:
	if r == 0 {
		goto m
	}
	base.MemoryFill(m, f, int32(0), r)
m:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	c = f
	goto a
g:
	u = d & 3
	if uint32(d) < 4 {
		z = 0
		goto n
	}
	v = 0
	b = v
	w = v
o:
	h = 4
	k = c + h
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	l = l1 + h
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	W = *(*int32)(unsafe.Add(a, uint32(V+b)))
	*(*int32)(unsafe.Add(a, uint32(U+b))) = W
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+b+h)))
	*(*int32)(unsafe.Add(a, uint32(X+b+h))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	x = 8
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+b+x)))
	*(*int32)(unsafe.Add(a, uint32(aa+b+x))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	y = 12
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+b+y)))
	*(*int32)(unsafe.Add(a, uint32(ad+b+y))) = af
	s = w + h
	if d&2147483644 != s {
		b = b + 16
		w = s
		goto o
	}
	if u == 0 {
		i = d
		goto c
	}
	z = s
n:
	n = z << 2
	A = u
p:
	t = 4
	ag = *(*int32)(unsafe.Add(a, uint32(c+t)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+n)))
	*(*int32)(unsafe.Add(a, uint32(ag+n))) = ai
	B = A + -1
	if B != 0 {
		n = n + t
		A = B
		goto p
	}
	i = d
	goto c
}
func Fn142(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, c, e, d, f, h, i, j, k, a int32
	_ = k
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch e + -1 {
	case 0, 2, 3:
		a = 16862770
	case 1:
		a = 16862726
	case 4:
		a = 16939776
	case 5:
		a = 16862479
	case 6:
		a = 16870017
	case 7:
		a = 16781268
	case 8:
		a = 16863224
	case 9:
		a = 16863258
	case 10:
		a = 16863291
	case 11:
		a = 16862338
	case 12:
		a = 16862256
	case 13, 14:
		a = 16862687
	case 15:
		a = 16853358
	case 16:
		a = 16868767
	case 17, 19:
		a = 16862522
	case 18, 20:
		a = 16862502
	case 21:
		d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
		if d != 19619644 {
			if d != 19571624 {
				if d != 19571608 {
					if d == 19635908 {
						f = 16813569
					} else {
						f = 16870151
					}
					a = f
				} else {
					a = 16885565
				}
			} else {
				a = 16891682
			}
		} else {
			a = 16896318
		}
	case 22:
		a = 16889543
	case 23:
		a = 16786781
	case 24:
		a = 16927766
	case 25:
		a = 16898845
	case 26:
		a = 16785353
	case 27:
		a = 16901327
	default:
		h = *(*int32)(unsafe.Add(b, uint32(l0+20)))
		*(*int32)(unsafe.Add(b, uint32(c))) = e
		*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
		i = 0
		j = *(*int32)(unsafe.Add(b, _consts[3]))
		k = Fn4454(m, j, 17016254, c)
		b = m.M
		a = i
	}
	m.G0 = c + 16
	return a
}
func Fn209(m *base.Module, l0 int32) int32 {
	a := m.M
	var an, c, B, C, g, k, D, E, ao, F, G, H, I, ap, l, aq int32
	var n, ar, as, at, au, J, av, K, aw, L, ax, ay, az, q, aA, e int32
	var aB, aC, N, O, aD, aE, P, aF, aG, aH, aI, Q, h, R, aJ, aK int32
	var aL, r, aM, S, aN, T, U, s, V, t, aO, u, W, v, X, Y int32
	var i, aP, aQ, w, aR, aS, aT, aU, aV, b, f, aW, Z, aa, ab, ac int32
	var aX, o, aY, aZ, ad, x, a0, ae, a1, a2, j, af, y, z, ag, a3 int32
	var p, a4, a5, a6, ah, ai, a7, a8, A, aj, a9, ak, ba, al, d, am int32
	var bb int32
	_, _ = a0, a7
	an = m.G0
	c = an - 16
	m.G0 = c
	B = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	if C == 4000 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != 0 {
		goto n
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aq != 0 {
		d = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != ar {
		goto g
	}
	as = Fn64(m, l0)
	a = m.M
	if -1 < as {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
h:
	d = 0
a:
	am = l0 + 88
	bb = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bb + -1
	m.G0 = c + 16
	return d
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ap, 16891482)
	a = m.M
	goto f
n:
	k = m.G0
	D = *(*int32)(unsafe.Add(a, uint32(g+788)))
	E = 8192
	if uint32(D+E) < uint32(k) {
		I = 0
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if ao != 0 {
		G = 1
		H = D
		goto q
	}
	Fn4007(m, g)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(g+788)))
	G = base.B2i32(uint32(k) <= uint32(F+E))
	H = F
q:
	I = G & base.B2i32(uint32(H+-16384) <= uint32(k))
p:
	m.G0 = k
	if I == 0 {
		goto f
	}
	goto e
g:
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = *(*int32)(unsafe.Add(a, uint32(au+n<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(J+16)))
	K = 12
	aw = *(*int32)(unsafe.Add(a, uint32(J+K)))
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+K)))
	if L != ax {
		q = L
		goto r
	}
	ay = Fn64(m, l0)
	a = m.M
	if ay < 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = az
r:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(aA+q<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if aB != 1 {
		Q = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	aC = *(*int32)(unsafe.Add(a, uint32(e+4)))
	N = Fn793(m, aC)
	a = m.M
	if N != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
b:
	if h == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if R != aJ {
		r = R
		goto u
	}
	aK = Fn64(m, l0)
	a = m.M
	if aK < 0 {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = aL
u:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = *(*int32)(unsafe.Add(a, uint32(aM+r<<2)))
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	if aN != 53 {
		T = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	T = S
w:
	U = T
x:
	if U == 0 {
		goto j
	}
	s = Fn165(m, l0)
	a = m.M
	if s == 0 {
		goto y
	}
	V = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if t+-1 < V {
		i = V
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = t<<2 + aO + -4
	W = t
z:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(X+-4) < 3 {
		goto A
	}
	if X != 0 {
		i = v
		goto k
	}
A:
	Y = W + -1
	if 0 < Y {
		u = u + -4
		W = Y
		goto z
	}
	i = v
k:
	if i == 0 {
		d = l
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i+24)))
	aQ = *(*int32)(unsafe.Add(a, uint32(i+20)))
	w = Fn110(m, l0, h, 2)
	a = m.M
	if w != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
B:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if w != 0 {
		goto C
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aT, 16835742)
	a = m.M
	f = aS
c:
	if f != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
l:
	aj = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*int32)(unsafe.Add(a, uint32(a9+88)))
	if ak == aj {
		al = aj
		goto E
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	al = ba
E:
	if al == 0 {
		d = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto h
o:
	at = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if at != 0 {
		d = l
		goto a
	}
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto b
i:
	h = Q
	goto b
t:
	O = Fn75(m, l0, N)
	a = m.M
	if O == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		h = 0
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aE = *(*int32)(unsafe.Add(a, uint32(e+16)))
	P = 20
	aF = *(*int32)(unsafe.Add(a, uint32(e+P)))
	aG = *(*int32)(unsafe.Add(a, uint32(e+24)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	aI = Fn3795(m, O, 1, aD, aE, aF, aG, aH)
	a = m.M
	Q = aI
	goto i
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	U = 0
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	d = l
	goto a
D:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if 7 < aW {
		goto F
	}
	Z = l0 + 60
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 16893160
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = 16842889
	aX = m.G0
	o = aX - 16
	m.G0 = o
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aY == aa {
		goto G
	}
	aZ = Fn4469(m)
	a = m.M
	if aZ != 0 {
		goto m
	}
G:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ad != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	x = 0
	a0 = Fn89(m, l0, ab, x, x, x, -1, ac, c)
	a = m.M
m:
	m.G0 = o + 16
	A = aa
	goto l
C:
	if s == 0 {
		aU = 0
		aV = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, aV, 16835783)
		a = m.M
		f = aU
		goto c
	}
	b = Fn5197(m, aR, 36)
	a = m.M
	if b == 0 {
		f = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aP
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b+24))) = av
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aw
	*(*int32)(unsafe.Add(a, uint32(b+8))) = s
	*(*int32)(unsafe.Add(a, uint32(b+4))) = w
	f = b
	goto c
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 == 0 {
		d = f
		goto a
	}
	A = f
	goto l
H:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if ae != 0 {
		j = ae
		goto I
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+(ad+-1)<<2)))
	j = a2
I:
	af = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if af != -1 {
		goto J
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != ag {
		goto K
	}
	p = 0
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	a5 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	ah = a4 + 1
	if ah != 0 {
		goto L
	}
	ai = -1
M:
	a7 = Fn89(m, l0, ab, a5, p, a6, ai, ac, c)
	a = m.M
	goto m
J:
	p = af + 1
	goto d
K:
	if ag == 0 {
		p = z - 0
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y+2708)))
	p = z - a3
	goto d
L:
	ai = ah
	goto M
}
func Fn238(m *base.Module, l0 int32) int32 {
	a := m.M
	var T, b, o, p, d, g, q, r, U, s, t, u, v, V, W, w int32
	var X, x, y, Y, Z, aa, z, ab, ac, A, e, ad, B, ae, af, C int32
	var h, D, ag, ah, E, ai, i, j, F, G, aj, ak, al, k, am, an int32
	var ao, ap, aq, ar, H, as, I, at, J, au, K, av, aw, ax, L, ay int32
	var N, l, n, az, c, O, aA, P, aB, Q, aC, R, aD, aE, S, aF int32
	var aG, f int32
	T = m.G0
	b = T - 16
	m.G0 = b
	o = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	if p == 4000 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 0 {
		goto k
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if W == 0 {
		goto l
	}
	w = l0 + 88
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = X + -1
	f = 0
a:
	m.G0 = b + 16
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, V, 16891482)
	a = m.M
	goto d
k:
	g = m.G0
	q = *(*int32)(unsafe.Add(a, uint32(d+788)))
	r = 8192
	if uint32(q+r) < uint32(g) {
		v = 0
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if U != 0 {
		t = 1
		u = q
		goto n
	}
	Fn4007(m, d)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d+788)))
	t = base.B2i32(uint32(g) <= uint32(s+r))
	u = s
n:
	v = t & base.B2i32(uint32(u+-16384) <= uint32(g))
m:
	m.G0 = g
	if v == 0 {
		goto d
	}
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	x = 12
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	if y != Y {
		z = y
		goto o
	}
	Z = Fn64(m, l0)
	a = m.M
	if Z < 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = aa
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+z<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if A == 0 {
		goto e
	}
	e = A
q:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if ad != 1187 {
		goto r
	}
	B = 8
	ae = *(*int32)(unsafe.Add(a, uint32(e+B)))
	*(*int32)(unsafe.Add(a, uint32(l0+B))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(b+x))) = af
	h = 1
f:
	if h == 0 {
		goto s
	}
	D = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + -1
t:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = aG
	goto a
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ah == 0 {
		goto u
	}
	E = l0 + 88
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ai + -1
	f = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = -1
	goto f
e:
	h = 0
	goto f
r:
	C = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if C != 0 {
		e = C
		goto q
	}
	goto e
u:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = Fn244(m, l0)
	a = m.M
	if j == 0 {
		goto b
	}
	F = 12
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	if G != aj {
		k = G
		goto v
	}
	ak = Fn64(m, l0)
	a = m.M
	if ak < 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = al
v:
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am+k<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao != F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
g:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ap != 0 {
		goto b
	}
	aq = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if aq == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar == 0 {
		n = j
		goto h
	}
	H = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(as+88)))
	if I == H {
		J = H
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = at
x:
	if J != 0 {
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = au
h:
	az = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = Fn5197(m, az, 16)
	a = m.M
	if c != 0 {
		goto z
	}
A:
	S = l0 + 88
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aF + -1
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	aw = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aw == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ax == 0 {
		goto B
	}
	L = l0 + 88
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + -1
	f = 0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = l0 + 88
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = av + -1
	f = 0
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = l
	goto h
i:
	l = 0
	goto j
B:
	N = Fn245(m, l0)
	a = m.M
	if N != 0 {
		l = N
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto i
z:
	O = 4
	*(*int32)(unsafe.Add(a, uint32(c+O))) = n
	aA = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	P = aA + i<<2
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = 28
	aC = *(*int32)(unsafe.Add(a, uint32(aB+Q)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aC
	*(*int32)(unsafe.Add(a, uint32(c))) = 1187
	R = 8
	aD = *(*int32)(unsafe.Add(a, uint32(l0+R)))
	*(*int32)(unsafe.Add(a, uint32(c+R))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(aE+Q))) = c
	goto A
}
func Fn419(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, N, k, r, O, P, a4, Q, R, S, T, a5, l, a6, s, a7 int32
	var a8, a9, ba, U, V, W, X, Y, bb, bc, bd, n, be, bf, bg, bh int32
	var Z, aa, ab, ac, bi, bj, ad, t, ae, bk, bl, bm, u, bn, bo, bp int32
	var bq, af, v, ag, br, bs, bt, w, bu, bv, e, ah, bw, ai, bx, by int32
	var bz, x, bA, aj, bB, ak, al, am, an, bC, bD, ao, bE, ap, bF, aq int32
	var y, bG, bH, g, ar, bI, as, z, bJ, A, at, B, au, av, o, aw int32
	var bK, bL, bM, bN, bO, bP, bQ, b, i, bR, ax, bS, ay, bT, az, bU int32
	var aA, aB, bV, bW, bX, p, bY, bZ, b0, b1, aC, aD, aE, aF, b2, b3 int32
	var aG, C, aH, b4, b5, b6, D, b7, b8, b9, ca, aI, E, aJ, cb, cc int32
	var cd, F, ce, cf, f, aK, cg, aL, ch, ci, cj, G, ck, aM, cl, aN int32
	var aO, aP, aQ, cm, cn, aR, co, aS, cp, aT, H, cq, cr, h, aU, cs int32
	var aV, I, ct, J, aW, K, aX, aY, q, aZ, cu, cv, cw, cx, cy, cz int32
	var cA, c, j, cB, a0, cC, a1, cD, a2, d, a3, cE int32
	L = l0 + 88
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N + 1
	if N == 4000 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k != 0 {
		goto x
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	l = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a6 != 0 {
		d = l
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if s != a7 {
		goto o
	}
	a8 = Fn64(m, l0)
	a = m.M
	if -1 < a8 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
h:
	d = 0
a:
	a3 = l0 + 88
	cE = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cE + -1
	return d
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a5 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, a5, 16891482)
	a = m.M
	goto n
x:
	r = m.G0
	O = *(*int32)(unsafe.Add(a, uint32(k+788)))
	P = 8192
	if uint32(O+P) < uint32(r) {
		T = 0
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if a4 != 0 {
		R = 1
		S = O
		goto A
	}
	Fn4007(m, k)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(k+788)))
	R = base.B2i32(uint32(r) <= uint32(Q+P))
	S = Q
A:
	T = R & base.B2i32(uint32(S+-16384) <= uint32(r))
z:
	m.G0 = r
	if T == 0 {
		goto n
	}
	goto m
o:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = *(*int32)(unsafe.Add(a, uint32(ba+s<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(U+16)))
	W = *(*int32)(unsafe.Add(a, uint32(U+12)))
	X = l0 + 88
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y + 1
	if Y == 4000 {
		goto B
	}
	bb = Fn5331(m)
	a = m.M
	bc = Fn4006(m, bb, 1)
	a = m.M
	if bc == 0 {
		goto C
	}
B:
	Fn95(m, l0)
	a = m.M
C:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bd != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != be {
		goto p
	}
	bf = Fn64(m, l0)
	a = m.M
	if -1 < bf {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	e = 0
d:
	ah = l0 + 88
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bw + -1
	if e == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ai != bx {
		x = ai
		goto E
	}
	by = Fn64(m, l0)
	a = m.M
	if by < 0 {
		goto F
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = bz
E:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(bA+x<<2)))
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bB != 14 {
		ak = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	ak = aj
G:
	al = ak
H:
	if al == 0 {
		goto i
	}
	am = l0 + 88
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = an + 1
	if an == 4000 {
		goto I
	}
	bC = Fn5331(m)
	a = m.M
	bD = Fn4006(m, bC, 1)
	a = m.M
	if bD == 0 {
		goto J
	}
I:
	Fn95(m, l0)
	a = m.M
J:
	ao = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bE != 0 {
		g = ao
		goto f
	}
	ap = l0 + 8
	bF = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = Fn79(m, l0)
	a = m.M
	if aq == 0 {
		goto K
	}
	y = Fn130(m, l0, aq)
	a = m.M
	if y == 0 {
		goto L
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bG == 0 {
		g = y
		goto f
	}
L:
	bH = Fn4469(m)
	a = m.M
	if bH == 0 {
		g = y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
f:
	ar = l0 + 88
	bI = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bI + -1
	if g == 0 {
		goto i
	}
	as = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if z+-1 < as {
		o = as
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = z<<2 + bJ + -4
	at = z
M:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(au+-4) < 3 {
		goto N
	}
	if au != 0 {
		o = B
		goto q
	}
N:
	av = at + -1
	if 0 < av {
		A = A + -4
		at = av
		goto M
	}
	o = B
q:
	if o == 0 {
		d = l
		goto a
	}
	aw = 20
	bK = *(*int32)(unsafe.Add(a, uint32(o+aw)))
	bL = *(*int32)(unsafe.Add(a, uint32(o+24)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0+aw)))
	if e != 0 {
		goto O
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bO, 16850579)
	a = m.M
	i = bN
j:
	if i == 0 {
		goto P
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bR == 0 {
		d = i
		goto a
	}
P:
	ax = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, uint32(bS+88)))
	if ay == ax {
		az = ax
		goto Q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	az = bT
Q:
	if az == 0 {
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto h
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 != 0 {
		d = l
		goto a
	}
	goto o
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s
	bU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bU != 0 {
		d = l
		goto a
	}
	aA = l0 + 88
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB + 1
	if aB == 4000 {
		goto R
	}
	bV = Fn5331(m)
	a = m.M
	bW = Fn4006(m, bV, 1)
	a = m.M
	if bW == 0 {
		goto S
	}
R:
	Fn95(m, l0)
	a = m.M
S:
	bX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bX != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p != bY {
		goto r
	}
	bZ = Fn64(m, l0)
	a = m.M
	if -1 < bZ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
c:
	f = 0
e:
	aK = l0 + 88
	cg = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = cg + -1
	if f == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ch = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aL != ch {
		G = aL
		goto U
	}
	ci = Fn64(m, l0)
	a = m.M
	if ci < 0 {
		goto V
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = cj
U:
	ck = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(ck+G<<2)))
	cl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if cl != 15 {
		aN = 0
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	aN = aM
W:
	aO = aN
X:
	if aO == 0 {
		goto k
	}
	aP = l0 + 88
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ + 1
	if aQ == 4000 {
		goto Y
	}
	cm = Fn5331(m)
	a = m.M
	cn = Fn4006(m, cm, 1)
	a = m.M
	if cn == 0 {
		goto Z
	}
Y:
	Fn95(m, l0)
	a = m.M
Z:
	aR = 0
	co = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if co != 0 {
		h = aR
		goto g
	}
	aS = l0 + 8
	cp = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = Fn79(m, l0)
	a = m.M
	if aT == 0 {
		goto aa
	}
	H = Fn130(m, l0, aT)
	a = m.M
	if H == 0 {
		goto ab
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cq == 0 {
		h = H
		goto g
	}
ab:
	cr = Fn4469(m)
	a = m.M
	if cr == 0 {
		h = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
g:
	aU = l0 + 88
	cs = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cs + -1
	if h == 0 {
		goto k
	}
	aV = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if I+-1 < aV {
		q = aV
		goto s
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = I<<2 + ct + -4
	aW = I
ac:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	aX = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(aX+-4) < 3 {
		goto ad
	}
	if aX != 0 {
		q = K
		goto s
	}
ad:
	aY = aW + -1
	if 0 < aY {
		J = J + -4
		aW = aY
		goto ac
	}
	q = K
s:
	if q == 0 {
		d = l
		goto a
	}
	aZ = 20
	cu = *(*int32)(unsafe.Add(a, uint32(q+aZ)))
	cv = *(*int32)(unsafe.Add(a, uint32(q+24)))
	cw = *(*int32)(unsafe.Add(a, uint32(l0+aZ)))
	if f != 0 {
		goto ae
	}
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, cy, 16850579)
	a = m.M
	j = cx
l:
	if j == 0 {
		goto af
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cB == 0 {
		d = j
		goto a
	}
af:
	a0 = 0
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*int32)(unsafe.Add(a, uint32(cC+88)))
	if a1 == a0 {
		a2 = a0
		goto ag
	}
	cD = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	a2 = cD
ag:
	if a2 == 0 {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto h
p:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(bh+n<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	ac = Fn436(m, l0)
	a = m.M
	if ac != 0 {
		e = ac
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	bi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bi != 0 {
		goto b
	}
	bj = Fn70(m, l0, 14)
	a = m.M
	if bj == 0 {
		goto t
	}
	ad = Fn436(m, l0)
	a = m.M
	if ad == 0 {
		goto t
	}
	t = Fn76(m, l0)
	a = m.M
	if t == 0 {
		goto b
	}
	ae = 20
	bk = *(*int32)(unsafe.Add(a, uint32(t+ae)))
	bl = *(*int32)(unsafe.Add(a, uint32(t+24)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	u = Fn3773(m, 3, ad, ab, aa, bk, bl, bm)
	a = m.M
	if u == 0 {
		goto ah
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bn == 0 {
		e = u
		goto d
	}
ah:
	bo = Fn4469(m)
	a = m.M
	if bo == 0 {
		e = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
D:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bg != 0 {
		goto b
	}
	goto p
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	bp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bp != 0 {
		goto b
	}
	bq = Fn70(m, l0, 15)
	a = m.M
	if bq == 0 {
		goto u
	}
	af = Fn436(m, l0)
	a = m.M
	if af == 0 {
		goto u
	}
	v = Fn76(m, l0)
	a = m.M
	if v == 0 {
		goto b
	}
	ag = 20
	br = *(*int32)(unsafe.Add(a, uint32(v+ag)))
	bs = *(*int32)(unsafe.Add(a, uint32(v+24)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	w = Fn3773(m, 4, af, ab, aa, br, bs, bt)
	a = m.M
	if w == 0 {
		goto ai
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bu == 0 {
		e = w
		goto d
	}
ai:
	bv = Fn4469(m)
	a = m.M
	if bv == 0 {
		e = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	al = 0
	goto H
K:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bF
	g = ao
	goto f
O:
	if g == 0 {
		bP = 0
		bQ = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, bQ, 16850543)
		a = m.M
		i = bP
		goto j
	}
	b = Fn5197(m, bM, 36)
	a = m.M
	if b == 0 {
		i = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b+32))) = bL
	*(*int32)(unsafe.Add(a, uint32(b+28))) = bK
	*(*int32)(unsafe.Add(a, uint32(b+24))) = V
	*(*int32)(unsafe.Add(a, uint32(b+20))) = W
	*(*int32)(unsafe.Add(a, uint32(b+12))) = g
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	i = b
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s
	goto h
r:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(b1+p<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	aF = Fn436(m, l0)
	a = m.M
	if aF != 0 {
		f = aF
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b2 != 0 {
		goto c
	}
	b3 = Fn70(m, l0, 14)
	a = m.M
	if b3 == 0 {
		goto v
	}
	aG = Fn436(m, l0)
	a = m.M
	if aG == 0 {
		goto v
	}
	C = Fn76(m, l0)
	a = m.M
	if C == 0 {
		goto c
	}
	aH = 20
	b4 = *(*int32)(unsafe.Add(a, uint32(C+aH)))
	b5 = *(*int32)(unsafe.Add(a, uint32(C+24)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	D = Fn3773(m, 3, aG, aE, aD, b4, b5, b6)
	a = m.M
	if D == 0 {
		goto aj
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b7 == 0 {
		f = D
		goto e
	}
aj:
	b8 = Fn4469(m)
	a = m.M
	if b8 == 0 {
		f = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b0 != 0 {
		goto c
	}
	goto r
v:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b9 != 0 {
		goto c
	}
	ca = Fn70(m, l0, 15)
	a = m.M
	if ca == 0 {
		goto w
	}
	aI = Fn436(m, l0)
	a = m.M
	if aI == 0 {
		goto w
	}
	E = Fn76(m, l0)
	a = m.M
	if E == 0 {
		goto c
	}
	aJ = 20
	cb = *(*int32)(unsafe.Add(a, uint32(E+aJ)))
	cc = *(*int32)(unsafe.Add(a, uint32(E+24)))
	cd = *(*int32)(unsafe.Add(a, uint32(l0+aJ)))
	F = Fn3773(m, 4, aI, aE, aD, cb, cc, cd)
	a = m.M
	if F == 0 {
		goto ak
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ce == 0 {
		f = F
		goto e
	}
ak:
	cf = Fn4469(m)
	a = m.M
	if cf == 0 {
		f = F
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aO = 0
	goto X
aa:
	*(*int32)(unsafe.Add(a, uint32(aS))) = cp
	h = aR
	goto g
ae:
	if h == 0 {
		cz = 0
		cA = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, cA, 16850543)
		a = m.M
		j = cz
		goto l
	}
	c = Fn5197(m, cw, 36)
	a = m.M
	if c == 0 {
		j = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+32))) = cv
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cu
	*(*int32)(unsafe.Add(a, uint32(c+24))) = V
	*(*int32)(unsafe.Add(a, uint32(c+20))) = W
	*(*int32)(unsafe.Add(a, uint32(c+12))) = h
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 2
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	j = c
	goto l
}
func Fn498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, c, ax, P, ay, az, aA, Q, e, z, h, d, aB, aC, aD, b int32
	var aE, aF, aG, aH, aI, aJ, R, aK, aL, aM, aN, aO, S, T, U, V int32
	var aP, W, q, i, j, X, Y, A, B, f, aQ, r, s, C, aR, aS int32
	var t, Z, aa, ab, aT, D, ac, E, F, ad, k, aU, l, G, ae, aV int32
	var aW, aX, aY, af, H, aZ, a0, a1, a2, a3, n, I, ag, a4, a5, a6 int32
	var a7, a8, a9, J, ba, bb, u, bc, bd, be, v, bf, w, bg, x, bh int32
	var ah, y, bi, K, g, ai, aj, ak, al, L, am, an, ao, N, ap, aq int32
	var bj, o, ar, p, bk, O, as, bl, bm, bn, bo, at, au, bp, bq, br int32
	var av int32
	_, _, _, _, _, _ = ax, az, aA, aC, aJ, bq
	aw = 0
	c = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = Fn9475(m, l1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	if l2 != aw {
		ay = Fn9540(m, l2)
		a = m.M
		az = Fn9501(m, l2, 1, ay, P)
		a = m.M
	}
	aA = Fn9475(m, P)
	a = m.M
	Q = 0
	e = 100
	z = Q
	h = Q
t:
	d = Fn2577(m, z, e+h)
	a = m.M
	if d != 0 {
		goto u
	}
	Fn2578(m, z)
	a = m.M
	if c != 0 {
		goto v
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	return av
h:
	au = Fn2577(m, d, at+1)
	a = m.M
	if au != 0 {
		av = au
		goto g
	}
	Fn2578(m, d)
	a = m.M
	if c != 0 {
		goto w
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bo)
	at = h
	goto h
x:
	Fn2578(m, d)
	a = m.M
	if c != 0 {
		goto y
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	b = d + h
z:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	if aF == aE {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aH = *(*int32)(unsafe.Add(a, _consts[9]))
	if aG != aH {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, _consts[8]))
	aJ = m.T0[aI].(func(*base.Module) int32)(m)
	a = m.M
j:
	R = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = R
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aK < R {
		goto A
	}
	aL = Fn9469(m, l0)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aM & -49
	if aL == 0 {
		goto k
	}
	Fn9470(m, l0)
	a = m.M
B:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aO < 0 {
		goto C
	}
	S = Fn9469(m, l0)
	a = m.M
	if e < 2 {
		goto D
	}
	W = base.B2i32(S == 0)
E:
	q = b
	i = e + -1
F:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == X {
		t = q
		Z = i
		goto l
	}
	Y = X - j
	A = Fn9529(m, j, 10, Y)
	a = m.M
	if A != 0 {
		goto G
	}
	B = Y
H:
	if uint32(B) < uint32(i) {
		goto I
	}
	f = i
J:
	if f == 0 {
		goto K
	}
	base.MemoryCopy(m, q, j, f)
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = aQ + f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	s = q + f
	if A != 0 {
		k = s
		goto c
	}
	C = i - f
	if C == 0 {
		k = s
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == aR {
		t = s
		Z = C
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	D = s
	ac = C
	E = aS
L:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(E)
	F = D + 1
	if E&255 == 10 {
		k = F
		goto c
	}
	ad = ac + -1
	if ad != 0 {
		q = F
		i = ad
		goto F
	}
	k = F
c:
	if b != 0 {
		goto M
	}
	l = 0
d:
	if W != 0 {
		G = l
		goto m
	}
	Fn9470(m, l0)
	a = m.M
	G = l
m:
	ae = G
N:
	if ae != 0 {
		goto O
	}
	aV = *(*int32)(unsafe.Add(a, _consts[10]))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if -1 < aW {
		goto P
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = aX
n:
	if int32(uint32(H)>>4)&1 == 0 {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aZ < 0 {
		goto R
	}
	a0 = Fn9469(m, l0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a1 & -49
	if a0 == 0 {
		goto o
	}
	Fn9470(m, l0)
	a = m.M
S:
	goto i
T:
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = Fn1228(m, aB)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, aD)
	a = m.M
	return 0
v:
	Fn5299(m, c)
	a = m.M
	goto T
O:
	if b&3 == 0 {
		g = b
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bf != 0 {
		goto U
	}
	ar = b - b
V:
	p = ar + h
	if p != 0 {
		goto W
	}
	O = 100
	as = 0
X:
	if 0 <= O {
		e = O
		z = d
		h = as
		goto t
	}
	goto x
p:
	Fn2578(m, d)
	a = m.M
	return 0
Y:
	if c == 0 {
		goto Z
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+8)))
	u = 0
	bc = Fn5362(m)
	a = m.M
	if bc == u {
		v = u
		goto e
	}
	bd = Fn5336(m)
	a = m.M
	if bb != bd {
		v = u
		goto e
	}
	be = *(*int32)(unsafe.Add(a, _consts[11]))
	if be == 0 {
		v = u
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 0
	v = 1
e:
	if v == 0 {
		goto i
	}
	goto p
k:
	goto B
A:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN & -49
	goto k
f:
	if e != 1 {
		G = 0
		goto m
	}
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aP)
	ae = b
	goto N
D:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = V + -1 | V
	if S == 0 {
		goto f
	}
	Fn9470(m, l0)
	a = m.M
	goto f
C:
	T = 1
	if T < e {
		W = T
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = U + -1 | U
	goto f
l:
	aa = Fn9478(m, l0)
	a = m.M
	if -1 < aa {
		D = t
		ac = Z
		E = aa
		goto L
	}
	ab = 0
	if t == b {
		l = ab
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aT&16 == 0 {
		l = ab
		goto d
	}
	k = t
	goto c
G:
	B = A - j + 1
	goto H
I:
	f = B
	goto J
M:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aU)
	l = b
	goto d
Q:
	if aV != 27 {
		goto Y
	}
	if c != 0 {
		goto aa
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aY = Fn9469(m, l0)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aY == 0 {
		H = af
		goto n
	}
	Fn9470(m, l0)
	a = m.M
	H = af
	goto n
o:
	goto S
R:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a2 & -49
	goto o
ab:
	a3 = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	I = n + 12
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if ag&16 == a3 {
		goto ac
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = a4 & -17
	Fn4587(m, n)
	a = m.M
ac:
	if ag&8 == 0 {
		goto q
	}
	a5 = Fn4669(m, n)
	a = m.M
	if 0 <= a5 {
		goto q
	}
	J = -1
r:
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, ba)
	a = m.M
	if 0 <= J {
		goto z
	}
	goto p
aa:
	Fn5299(m, c)
	a = m.M
	goto ab
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	a7 = Fn5362(m)
	a = m.M
	if a7 == 0 {
		goto s
	}
	a8 = Fn5336(m)
	a = m.M
	if a6 != a8 {
		goto s
	}
	a9 = Fn7546(m, n)
	a = m.M
	if !(0 <= a9) {
		J = -1
		goto r
	}
s:
	J = 0
	goto r
Z:
	Fn5245(m, 16927742, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d+p+-1))))
	if bk == 10 {
		at = p
		goto h
	}
	O = p + 2
	as = p
	goto X
b:
	ar = o - b
	goto V
a:
	ai = g + -5
	aj = g + -4
ad:
	ak = 4
	al = ai + ak
	L = aj + ak
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	an = -2139062144
	if (16843008-am|am)&an == an {
		ai = al
		aj = L
		goto ad
	}
	ao = al
	N = L
ae:
	ap = 1
	aq = ao + ap
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bj != 0 {
		ao = aq
		N = N + ap
		goto ae
	}
	o = aq
	goto b
U:
	w = b + 1
	if w&3 == 0 {
		g = w
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bg == 0 {
		o = w
		goto b
	}
	x = b + 2
	if x&3 == 0 {
		g = x
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bh == 0 {
		o = x
		goto b
	}
	ah = 3
	y = b + ah
	if y&ah == 0 {
		g = y
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bi == 0 {
		o = y
		goto b
	}
	K = b + 4
	if K&3 != 0 {
		o = K
		goto b
	}
	g = K
	goto a
af:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, bm, 16876495)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, bn)
	a = m.M
	av = bl
	goto g
y:
	Fn5299(m, c)
	a = m.M
	goto af
ag:
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = Fn1228(m, bp)
	a = m.M
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, br)
	a = m.M
	return 0
w:
	Fn5299(m, c)
	a = m.M
	goto ag
}
func Fn585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, d, g, h, i, B, j, C, c, k, l, n, f, e, o, D int32
	var p, E, F, G, q, H, r, I, s, t, u, v, w, x, y, z int32
	var J, K, L, N, O, b int32
	_ = O
	A = m.G0
	d = A - 16
	m.G0 = d
	if l0 == 0 {
		goto e
	}
	if l1 != 0 {
		goto f
	}
e:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if i == g {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if B != 0 {
		b = g
		goto b
	}
g:
	j = 0
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	c = Fn3310(m, 16896653)
	a = m.M
	if c == j {
		goto d
	}
	Fn4458(m, h, C, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto d
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	b = j
b:
	m.G0 = d + 16
	return b
f:
	n = l0 + 4
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if e == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if o == 0 {
		goto h
	}
	D = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = D
	goto b
a:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	K = *(*int32)(unsafe.Add(a, uint32(J+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	O = Fn4454(m, N, 16927028, d)
	a = m.M
	b = L
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if p != 0 {
		E = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		b = E
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if F&32 != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if G == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if H&32 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if r == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if I == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if s == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(s+76)))
	if t == 0 {
		goto c
	}
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if u != 19620436 {
		b = u
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, _consts[14])) = w
	if w != 0 {
		goto c
	}
	Fn2323(m, 19620436)
	a = m.M
c:
	x = Fn540(m, l0, l1, 0)
	a = m.M
	if x != 19620436 {
		b = x
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, _consts[14])) = z
	if z != 0 {
		goto a
	}
	Fn2323(m, 19620436)
	a = m.M
	goto a
}
func Fn734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aT, s, ac, aU, aV, aW, b, c, x, U, ad, L, n, ae, aX, y int32
	var af, ag, z, aY, A, ah, ai, B, aZ, C, aj, ak, al, D, a0, am int32
	var k, e, f, a1, N, V, a2, an, ao, ap, W, X, O, t, u, P int32
	var aq, a3, ar, as, at, o, E, au, p, av, a4, F, aw, ax, G, a5 int32
	var H, ay, az, I, a6, J, aA, aB, aC, K, a7, aD, l, g, h, a8 int32
	var Q, Y, a9, aE, aF, aG, Z, aa, R, v, w, S, aH, ba, aI, aJ int32
	var T, i, bb, bc, d, bd, be, bf, bg, q, aK, bh, aL, aM, aN, r int32
	var aO, aP, aQ, ab, aR, bi, aS, j int32
	aT = m.G0
	s = aT - 48
	m.G0 = s
	if l1 != 19619644 {
		goto o
	}
	b = 17032556
	c = 6
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ad = 0
	if l2 == 1 {
		o = ad
		goto f
	}
	if x < 1 {
		o = ad
		goto f
	}
	L = 0
q:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(U+L))))
	ae = 0
	if b&3 == ae {
		goto j
	}
	if c == 0 {
		goto j
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aX != n&255 {
		goto r
	}
	t = b
	u = c
d:
	P = t
	aq = u
s:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if a3 != n&255 {
		goto t
	}
	as = P
u:
	if as == 0 {
		o = L
		goto f
	}
	at = L + 1
	if x != at {
		L = at
		goto q
	}
	o = x
f:
	if l2 != 0 {
		goto v
	}
	T = x
k:
	if l1 == 19619644 {
		goto w
	}
	Fn519(m, s+4)
	a = m.M
w:
	i = T - o
	if -1 < i {
		goto x
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bc, 16883941)
	a = m.M
	j = bb
a:
	m.G0 = s + 48
	return j
o:
	ac = 0
	aU = Fn524(m, l1, s+4, ac)
	a = m.M
	if aU != 0 {
		j = ac
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b = aW
	c = aV
	goto p
g:
	as = 0
	goto u
b:
	if k == 0 {
		goto g
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a1 == n&255 {
		X = e
		O = f
		goto l
	}
	if uint32(f) < 4 {
		X = e
		O = f
		goto l
	}
	N = e
	V = f
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(N)))
	an = a2 ^ n&255*16843009
	ao = -2139062144
	if (16843008-an|an)&ao != ao {
		t = N
		u = V
		goto d
	}
	ap = N + 4
	W = V + -4
	if 3 < uint32(W) {
		N = ap
		V = W
		goto y
	}
	X = ap
	O = W
l:
	if O == 0 {
		goto g
	}
	t = X
	u = O
	goto d
j:
	k = base.B2i32(c != ae)
	e = b
	f = c
	goto b
r:
	y = c + -1
	af = 0
	ag = base.B2i32(y != af)
	z = b + 1
	if z&3 == af {
		k = ag
		e = z
		f = y
		goto b
	}
	if y == 0 {
		k = ag
		e = z
		f = y
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aY == n&255 {
		t = z
		u = y
		goto d
	}
	A = c + -2
	ah = 0
	ai = base.B2i32(A != ah)
	B = b + 2
	if B&3 == ah {
		k = ai
		e = B
		f = A
		goto b
	}
	if A == 0 {
		k = ai
		e = B
		f = A
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aZ == n&255 {
		t = B
		u = A
		goto d
	}
	C = c + -3
	aj = 0
	ak = base.B2i32(C != aj)
	al = 3
	D = b + al
	if D&al == aj {
		k = ak
		e = D
		f = C
		goto b
	}
	if C == 0 {
		k = ak
		e = D
		f = C
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a0 == n&255 {
		t = D
		u = C
		goto d
	}
	am = c + -4
	k = base.B2i32(am != 0)
	e = b + 4
	f = am
	goto b
t:
	ar = aq + -1
	if ar != 0 {
		P = P + 1
		aq = ar
		goto s
	}
	goto g
v:
	E = x
z:
	au = E + -1
	if au < o {
		T = E
		goto k
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(U+-1+E))))
	av = 0
	if b&3 == av {
		goto m
	}
	if c == 0 {
		goto m
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a4 != p&255 {
		goto A
	}
	v = b
	w = c
e:
	S = v
	aH = w
B:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ba != p&255 {
		goto C
	}
	aJ = S
D:
	if aJ != 0 {
		E = au
		goto z
	}
	T = E
	goto k
h:
	aJ = 0
	goto D
c:
	if l == 0 {
		goto h
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a8 == p&255 {
		aa = g
		R = h
		goto n
	}
	if uint32(h) < 4 {
		aa = g
		R = h
		goto n
	}
	Q = g
	Y = h
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	aE = a9 ^ p&255*16843009
	aF = -2139062144
	if (16843008-aE|aE)&aF != aF {
		v = Q
		w = Y
		goto e
	}
	aG = Q + 4
	Z = Y + -4
	if 3 < uint32(Z) {
		Q = aG
		Y = Z
		goto E
	}
	aa = aG
	R = Z
n:
	if R == 0 {
		goto h
	}
	v = aa
	w = R
	goto e
m:
	l = base.B2i32(c != av)
	g = b
	h = c
	goto c
A:
	F = c + -1
	aw = 0
	ax = base.B2i32(F != aw)
	G = b + 1
	if G&3 == aw {
		l = ax
		g = G
		h = F
		goto c
	}
	if F == 0 {
		l = ax
		g = G
		h = F
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a5 == p&255 {
		v = G
		w = F
		goto e
	}
	H = c + -2
	ay = 0
	az = base.B2i32(H != ay)
	I = b + 2
	if I&3 == ay {
		l = az
		g = I
		h = H
		goto c
	}
	if H == 0 {
		l = az
		g = I
		h = H
		goto c
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a6 == p&255 {
		v = I
		w = H
		goto e
	}
	J = c + -3
	aA = 0
	aB = base.B2i32(J != aA)
	aC = 3
	K = b + aC
	if K&aC == aA {
		l = aB
		g = K
		h = J
		goto c
	}
	if J == 0 {
		l = aB
		g = K
		h = J
		goto c
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if a7 == p&255 {
		v = K
		w = J
		goto e
	}
	aD = c + -4
	l = base.B2i32(aD != 0)
	g = b + 4
	h = aD
	goto c
C:
	aI = aH + -1
	if aI != 0 {
		S = S + 1
		aH = aI
		goto B
	}
	goto h
x:
	d = Fn2328(m, 19573120)
	a = m.M
	if d == 0 {
		j = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 0
	if -1 < i {
		goto F
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, be, 16883995)
	a = m.M
	r = bd
i:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = r
	if r != 0 {
		goto G
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if aO <= 1073741823 {
		goto H
	}
	j = 0
	goto a
F:
	if i == 0 {
		r = 19690960
		goto i
	}
	if !(uint32(i) < 2147483631) {
		bf = 0
		bg = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, bg, 16905618)
		a = m.M
		r = bf
		goto i
	}
	q = Fn2589(m, i+17)
	a = m.M
	if q == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 19575216
	aK = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < aK {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = aK + 1
J:
	Fn2386(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(q+8))) = i
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(q+i+16))) = uint8(bh)
	aM = q
K:
	aN = aM
L:
	r = aN
	goto i
I:
	aL = Fn4493(m)
	a = m.M
	if aL != 0 {
		aM = aL
		goto K
	}
	aN = 0
	goto L
G:
	aQ = 16
	ab = r + aQ
	*(*int32)(unsafe.Add(a, uint32(d+20))) = ab
	*(*int32)(unsafe.Add(a, uint32(d+aQ))) = ab
	aR = 8
	bi = *(*int32)(unsafe.Add(a, uint32(r+aR)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = bi
	*(*int32)(unsafe.Add(a, uint32(d+aR))) = i
	aS = U + o
	if aS == 0 {
		j = d
		goto a
	}
	if T == o {
		j = d
		goto a
	}
	if i == 0 {
		j = d
		goto a
	}
	base.MemoryCopy(m, ab, aS, i)
	j = d
	goto a
H:
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		j = 0
		goto a
	}
	Fn2323(m, d)
	a = m.M
	j = 0
	goto a
}
func Fn865(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, X, b, Y, t, Z, aa, z, ab, u, ac, p, q, ad, ae, A int32
	var h, B, C, D, E, v, F, af, G, ag, c, i, H, d, I, J int32
	var K, ah, ai, aj, ak, al, f, L, am, N, l, w, j, O, P, r int32
	var e, an, ao, ap, aq, ar, g, Q, as, R, n, x, k, S, at, T int32
	var au, U, V, W, s, av int32
	var o int64
	y = 0
	X = m.G0
	b = X - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Y = Fn524(m, l1, b, y)
	a = m.M
	if Y != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 0 {
		goto g
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aa, 16837753)
	a = m.M
	s = Z
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if av == 0 {
		goto h
	}
	Fn519(m, b)
	a = m.M
h:
	m.G0 = b + 48
	return s
a:
	s = 0
	goto d
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = 0
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17])))
	if q == ac {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18]))) = ae + -1
	Fn2386(m, q)
	a = m.M
	h = q
j:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	base.MemoryFill(m, h+16, int32(0), int32(12))
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	v = h + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = v
	F = h + -4
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | af&3
	G = B + 3824
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = v
	c = h
k:
	if c == 0 {
		goto a
	}
	i = l0 + 16
	H = -1
	d = Fn796(m, i, z, ab, t, H, 1)
	a = m.M
	if H < d {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = I + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l0
	J = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = J + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 19690960
	K = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < K {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = K + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19690960
	s = c
	goto d
p:
	c = 0
	goto k
i:
	A = Fn4590(m, 19637168, 3)
	a = m.M
	if A != 0 {
		h = A
		goto j
	}
	goto p
l:
	if -1 < d {
		goto q
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ai, 16883995)
	a = m.M
	j = ah
b:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = j
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < O {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
r:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = u
	P = d + t
	r = i + P
	e = z - P
	if -1 < e {
		goto s
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ao, 16883995)
	a = m.M
	k = an
c:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = k
	S = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if T == S {
		U = S
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = au
t:
	if U == 0 {
		s = c
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
q:
	if i == 0 {
		goto u
	}
	if d == 1 {
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		j = aj*24 + 19690980
		goto b
	}
u:
	if d == 0 {
		j = 19690960
		goto b
	}
	if !(uint32(d) < 2147483631) {
		ak = 0
		al = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, al, 16905618)
		a = m.M
		j = ak
		goto b
	}
	f = Fn2589(m, d+17)
	a = m.M
	if f == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	L = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = L + 1
w:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = d
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(f+d+16))) = uint8(am)
	l = f
x:
	if i == 0 {
		w = l
		goto e
	}
	if d == 0 {
		w = l
		goto e
	}
	base.MemoryCopy(m, l+16, i, d)
	j = l
	goto b
e:
	j = w
	goto b
v:
	N = Fn4493(m)
	a = m.M
	if N != 0 {
		l = N
		goto x
	}
	w = 0
	goto e
s:
	if r == 0 {
		goto y
	}
	if e == 1 {
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
		k = ap*24 + 19690980
		goto c
	}
y:
	if e == 0 {
		k = 19690960
		goto c
	}
	if !(uint32(e) < 2147483631) {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, ar, 16905618)
		a = m.M
		k = aq
		goto c
	}
	g = Fn2589(m, e+17)
	a = m.M
	if g == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	Q = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < Q {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = Q + 1
A:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = e
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(g+e+16))) = uint8(as)
	n = g
B:
	if r == 0 {
		x = n
		goto f
	}
	if e == 0 {
		x = n
		goto f
	}
	base.MemoryCopy(m, n+16, r, e)
	k = n
	goto c
f:
	k = x
	goto c
z:
	R = Fn4493(m)
	a = m.M
	if R != 0 {
		n = R
		goto B
	}
	x = 0
	goto f
}
func Fn872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, X, b, Y, t, Z, aa, z, ab, u, ac, p, q, ad, ae, A int32
	var h, B, C, D, E, v, F, af, G, ag, c, i, H, d, I, J int32
	var K, ah, ai, aj, ak, al, f, L, am, N, l, w, j, O, P, r int32
	var e, an, ao, ap, aq, ar, g, Q, as, R, n, x, k, S, at, T int32
	var au, U, V, W, s, av int32
	var o int64
	y = 0
	X = m.G0
	b = X - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Y = Fn524(m, l1, b, y)
	a = m.M
	if Y != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 0 {
		goto g
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aa, 16837753)
	a = m.M
	s = Z
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if av == 0 {
		goto h
	}
	Fn519(m, b)
	a = m.M
h:
	m.G0 = b + 48
	return s
a:
	s = 0
	goto d
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = 0
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17])))
	if q == ac {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18]))) = ae + -1
	Fn2386(m, q)
	a = m.M
	h = q
j:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	base.MemoryFill(m, h+16, int32(0), int32(12))
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	v = h + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = v
	F = h + -4
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | af&3
	G = B + 3824
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = v
	c = h
k:
	if c == 0 {
		goto a
	}
	i = l0 + 16
	H = -1
	d = Fn796(m, i, z, ab, t, H, 2)
	a = m.M
	if H < d {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = I + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 19690960
	J = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = J + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 19690960
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < K {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = K + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l0
	s = c
	goto d
p:
	c = 0
	goto k
i:
	A = Fn4590(m, 19637168, 3)
	a = m.M
	if A != 0 {
		h = A
		goto j
	}
	goto p
l:
	if -1 < d {
		goto q
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ai, 16883995)
	a = m.M
	j = ah
b:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = j
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < O {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
r:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = u
	P = d + t
	r = i + P
	e = z - P
	if -1 < e {
		goto s
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ao, 16883995)
	a = m.M
	k = an
c:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = k
	S = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if T == S {
		U = S
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = au
t:
	if U == 0 {
		s = c
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
q:
	if i == 0 {
		goto u
	}
	if d == 1 {
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		j = aj*24 + 19690980
		goto b
	}
u:
	if d == 0 {
		j = 19690960
		goto b
	}
	if !(uint32(d) < 2147483631) {
		ak = 0
		al = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, al, 16905618)
		a = m.M
		j = ak
		goto b
	}
	f = Fn2589(m, d+17)
	a = m.M
	if f == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	L = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = L + 1
w:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = d
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(f+d+16))) = uint8(am)
	l = f
x:
	if i == 0 {
		w = l
		goto e
	}
	if d == 0 {
		w = l
		goto e
	}
	base.MemoryCopy(m, l+16, i, d)
	j = l
	goto b
e:
	j = w
	goto b
v:
	N = Fn4493(m)
	a = m.M
	if N != 0 {
		l = N
		goto x
	}
	w = 0
	goto e
s:
	if r == 0 {
		goto y
	}
	if e == 1 {
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
		k = ap*24 + 19690980
		goto c
	}
y:
	if e == 0 {
		k = 19690960
		goto c
	}
	if !(uint32(e) < 2147483631) {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, ar, 16905618)
		a = m.M
		k = aq
		goto c
	}
	g = Fn2589(m, e+17)
	a = m.M
	if g == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	Q = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < Q {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = Q + 1
A:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = e
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(g+e+16))) = uint8(as)
	n = g
B:
	if r == 0 {
		x = n
		goto f
	}
	if e == 0 {
		x = n
		goto f
	}
	base.MemoryCopy(m, n+16, r, e)
	k = n
	goto c
f:
	k = x
	goto c
z:
	R = Fn4493(m)
	a = m.M
	if R != 0 {
		n = R
		goto B
	}
	x = 0
	goto f
}
func Fn964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, I, J, K, f, l, L, N, O, P, Q, g, n, o, R, d int32
	var e, S, T, p, U, V, W, X, q, h, i, Y, Z, r, s, j int32
	var t, u, aa, ab, v, w, c, x, ac, b, y, z, A, B, C, D int32
	var k, E, ad, F, ae, G int32
	_ = Q
	if l0 == 19577000 {
		goto f
	}
	if l2 == 0 {
		goto a
	}
	H = 148
	I = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	J = *(*int32)(unsafe.Add(a, _consts[26]))
	if I == J {
		goto c
	}
a:
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if n == 2 {
		goto d
	}
	o = 2
	R = Fn4626(m, 16920322, n, o, o)
	a = m.M
	if R != 0 {
		goto d
	}
	return 0
c:
	K = m.G0
	f = K - 16
	m.G0 = f
	l = 1
	if l2 == 0 {
		g = l
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if L == 19611248 {
		goto g
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	g = 0
b:
	m.G0 = f + 16
	if g != 0 {
		goto a
	}
	return 0
f:
	if l2 == 0 {
		goto a
	}
	goto c
g:
	N = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if N == 0 {
		g = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 16920322
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[13]))
	Q = Fn4454(m, P, 16804505, f)
	a = m.M
	g = O
	goto b
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if e != 0 {
		goto h
	}
	p = 0
i:
	if p == 0 {
		U = 0
		V = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, V, 16904241)
		a = m.M
		return U
	}
	if d == 0 {
		goto j
	}
	if d != 19619644 {
		goto k
	}
j:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, X, 16896244)
	a = m.M
	return W
h:
	S = *(*int32)(unsafe.Add(a, uint32(e+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+64)))
	p = base.B2i32(T != 0)
	goto i
k:
	q = 0
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	if i == q {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20]))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25]))) = Z + -1
	Fn2386(m, i)
	a = m.M
	b = i
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
o:
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	B = *(*int32)(unsafe.Add(a, uint32(A+3836)))
	C = B + 4
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	E = b + -4
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D | ad&3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 224
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
	F = A + 3824
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	G = b
p:
	return G
l:
	r = 19577000
	s = 0
	j = *(*int32)(unsafe.Add(a, _consts[21]))
	t = *(*int32)(unsafe.Add(a, _consts[22]))
	if j&4 == s {
		w = t
		goto q
	}
	u = *(*int32)(unsafe.Add(a, _consts[23]))
	aa = *(*int32)(unsafe.Add(a, uint32(u+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(u+12)))
	v = aa + ab
	w = t + v<<2 + (v+3)&-4 + 4
q:
	c = Fn4589(m, w, (int32(uint32(j)>>14)&1+base.B2i32(j&24 != s))<<3)
	a = m.M
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = r
	x = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = x + 1
r:
	Fn2386(m, c)
	a = m.M
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if ac&4 == 0 {
		goto e
	}
	Fn2054(m, c, r)
	a = m.M
e:
	if c == 0 {
		G = q
		goto p
	}
	b = c
	goto m
}
func Fn1175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, f, b, L, t, u, N, O, P, Q, R, g, v, S, T, w int32
	var o, U, i, h, V, c, j, W, p, x, X, Y, Z, y, z, q int32
	var A, aa, ab, e, k, B, C, l, ac, D, ad, E, F, G, ae, H int32
	var af, r, ag, ah, ai, aj, ak, I, s, al, n, J, d int32
	_, _, _, _, _, _ = Q, X, Y, aa, ab, ak
	K = m.G0
	f = K - 32
	m.G0 = f
	b = Fn2867(m, l1, 19702964)
	a = m.M
	if b != 19619644 {
		goto f
	}
	L = 0
	t = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, _consts[27])) = u
	if u != 0 {
		goto c
	}
	Fn2323(m, 19619644)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	P = *(*int32)(unsafe.Add(a, _consts[13]))
	Q = Fn4454(m, P, 16903099, f)
	a = m.M
	d = L
a:
	m.G0 = f + 32
	return d
f:
	if b == 0 {
		goto g
	}
	R = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, uint32(b+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v+85))))
	if S&8 == R {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(v+28)))
	w = *(*int32)(unsafe.Add(a, uint32(b+T)))
	if w != 0 {
		goto i
	}
h:
	o = 0
	U = Fn889(m, g, b, o, o, o)
	a = m.M
	k = U
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		d = k
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		d = k
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = k
	goto a
g:
	l = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(ac+88)))
	if D == l {
		E = l
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = ad
k:
	if E != 0 {
		d = l
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if ae&32 != 0 {
		r = F
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if H == 0 {
		r = F
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(H+12)))
	r = base.B2i32(af != 0)
d:
	if r != 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ah
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[13]))
	ak = Fn4454(m, aj, 16903099, f+16)
	a = m.M
	d = ai
	goto a
i:
	i = 0
	h = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, i, i, i)
	a = m.M
	V = m.G0
	c = V - 64
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if h != 0 {
		goto m
	}
	if j == 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if W != 0 {
		e = 0
		goto b
	}
n:
	p = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if b == p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	X = Fn4459(m, g, x, 16854222, c+16)
	a = m.M
	e = p
b:
	m.G0 = c + 64
	k = e
	goto j
m:
	if j == 0 {
		e = h
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if Z == 0 {
		e = h
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
e:
	q = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if b == q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	aa = Fn4489(m, g, A, 16794399, c+48)
	a = m.M
	e = q
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	Y = Fn4459(m, g, x, 16854176, c)
	a = m.M
	e = p
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	ab = Fn4489(m, g, A, 16794356, c+32)
	a = m.M
	e = q
	goto b
l:
	I = Fn581(m, l1)
	a = m.M
	if I == -1 {
		d = l
		goto a
	}
	s = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	n = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, s)
	a = m.M
	if n == s {
		d = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n+8))) = I + -1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < J {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = J + 1
q:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = l1
	d = n
	goto a
}
func Fn1290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, f, g, an, ao, ap, d, aq, ar, j, k, as, at, C, D, s int32
	var h, E, F, G, H, I, t, J, au, K, av, b, L, aw, u, N int32
	var ax, v, O, w, P, ay, Q, x, R, S, c, l, T, U, az, i int32
	var aA, n, o, aB, aC, V, e, W, y, X, Y, Z, p, aD, aE, z int32
	var aa, ab, ac, ad, ae, af, A, ag, aF, ah, aG, B, ai, aj, aH, q int32
	var ak, al, r int32
	am = m.G0
	f = am - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	an = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if an != 2 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if ao == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ap != 0 {
		goto i
	}
	d = 3
j:
	if d != 0 {
		goto k
	}
	b = 19731580
b:
	if b != 0 {
		goto l
	}
	r = 0
c:
	m.G0 = f + 16
	return r
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if T == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	U = 3
	az = m.G0
	i = az - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	aA = 0
	n = *(*int32)(unsafe.Add(a, _consts[16]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	if o == aA {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17]))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18]))) = aC + -1
	Fn2386(m, o)
	a = m.M
	e = o
o:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	W = U
	y = e + 16
	X = 0
p:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y + 4
	Z = 1
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	if X&Z != 0 {
		z = Z
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+85))))
	z = int32(uint32(aE&64) >> 6)
q:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aa + 1
r:
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	ab = W + -1
	if ab != 0 {
		W = ab
		y = y + 4
		X = z
		goto p
	}
	if z == 0 {
		B = e
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[16]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	A = e + -8
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	ag = e + -4
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | aF&3
	ah = ac + 3824
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = A
	B = e
e:
	m.G0 = i + 16
	q = B
s:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		r = q
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		r = q
		goto c
	}
	Fn2323(m, c)
	a = m.M
	r = q
	goto c
d:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	c = g
	goto a
l:
	L = l0 + 12
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	u = *(*int32)(unsafe.Add(a, uint32(aw+16)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	v = *(*int32)(unsafe.Add(a, uint32(ax+20)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = w
	ay = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ay == 0 {
		c = b
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = Q + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 19619644
	x = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = R + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = x
	c = b
	goto a
i:
	d = 5
	goto j
k:
	if !(-1 < d) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto b
	}
	if 20 < uint32(d) {
		goto y
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[16]))
	j = ar + d<<3
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	if k == aq {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28]))) = as
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29]))) = at + -1
	Fn2386(m, k)
	a = m.M
	s = k
z:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = -1
	h = s
A:
	E = d << 2
	if E == 0 {
		goto B
	}
	base.MemoryFill(m, h+16, int32(0), E)
B:
	F = *(*int32)(unsafe.Add(a, _consts[16]))
	G = *(*int32)(unsafe.Add(a, uint32(F+3836)))
	H = G + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	t = h + -8
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	J = h + -4
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I | au&3
	K = F + 3824
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = G
	*(*int32)(unsafe.Add(a, uint32(H))) = t
	b = h
	goto b
g:
	b = 0
	goto b
C:
	D = Fn4493(m)
	a = m.M
	if D != 0 {
		h = D
		goto A
	}
	goto g
f:
	C = Fn4590(m, 19637168, d)
	a = m.M
	if C != 0 {
		s = C
		goto z
	}
	goto g
y:
	if 536870907 < uint32(d) {
		goto C
	}
	goto f
m:
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
D:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
E:
	aH = Fn2800(m, l, c)
	a = m.M
	q = aH
	goto s
h:
	B = 0
	goto e
n:
	V = Fn4590(m, 19637168, U)
	a = m.M
	if V != 0 {
		e = V
		goto o
	}
	goto h
	goto h
}
func Fn1300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, H, b, o, d, p, q, r, s, I, e, J, K, L, N, O int32
	var P, t, f, k, u, v, w, g, h, x, y, z, A, i, j, B int32
	var l, C, D, E, F, G, c int32
	n = 0
	H = m.G0
	b = H - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
i:
	*(*int32)(unsafe.Add(a, uint32(o))) = l1
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	s = 19731580
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	I = m.G0
	e = I - 16
	m.G0 = e
	J = *(*int32)(unsafe.Add(a, _consts[30]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&4 == 0 {
		goto d
	}
	if l2 == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if N&536870912 == 0 {
		goto d
	}
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	O = *(*int32)(unsafe.Add(a, _consts[31]))
	P = Fn4610(m, 19731596, O, l2, 0, 16839201, 19592544, e+12)
	a = m.M
	t = P
k:
	m.G0 = e + 16
	f = *(*int32)(unsafe.Add(a, _consts[32]))
	if t != 0 {
		goto l
	}
	if 1073741823 < f {
		c = -1
		goto a
	}
	k = -1
	u = f + k
	*(*int32)(unsafe.Add(a, _consts[32])) = u
	if u == 0 {
		F = s
		G = k
		goto e
	}
	c = k
a:
	m.G0 = b + 16
	return c
d:
	Fn4503(m, 16938006, 1435)
	a = m.M
	t = 0
	goto k
e:
	Fn2323(m, F)
	a = m.M
	c = G
	goto a
l:
	if 1073741823 < f {
		goto f
	}
	v = f + -1
	*(*int32)(unsafe.Add(a, _consts[32])) = v
	if v != 0 {
		goto f
	}
	Fn2323(m, s)
	a = m.M
f:
	w = l0 + 40
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
g:
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	if g == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	A = l0 + 36
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B + 1
h:
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	l = 0
	if i == l {
		c = l
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		c = l
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	E = 0
	if D != 0 {
		c = E
		goto a
	}
	F = i
	G = E
	goto e
}
func Fn1310(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, b, A, B, C, e, D, d, j, E, F, G, H, I, J, K int32
	var L, k, f, l, N, n, O, g, o, P, Q, p, q, r, s, R int32
	var h, t, S, T, u, c, v, w, x, y, i int32
	_, _ = G, L
	z = m.G0
	b = z - 64
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if A != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	i = B
a:
	m.G0 = b + 64
	return i
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	e = Fn2333(m, C)
	a = m.M
	if e == 0 {
		i = 0
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	d = Fn2333(m, D)
	a = m.M
	if d != 0 {
		goto f
	}
	c = 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	if d == 0 {
		i = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		i = c
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		i = c
		goto a
	}
	Fn2323(m, d)
	a = m.M
	i = c
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 16799253
		E = 0
		F = *(*int32)(unsafe.Add(a, _consts[13]))
		G = Fn4454(m, F, 16793923, b)
		a = m.M
		c = E
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(j+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if I&8 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16817289
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[13]))
		L = Fn4454(m, K, 16834694, b+16)
		a = m.M
		c = J
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if f < 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if l <= f {
		goto b
	}
	if k < 0 {
		goto b
	}
	if l < k {
		goto b
	}
	if k != f+1 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j+f+16))))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	n = b + 32
	O = m.G0
	g = O - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	o = g + 12
	Fn3245(m, o)
	a = m.M
	P = Fn3325(m, o, 16946796, n)
	a = m.M
	if -1 < P {
		goto g
	}
	Fn3249(m, g+12)
	a = m.M
	p = 0
h:
	m.G0 = g + 48
	c = p
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	q = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k + q
	r = 48
	s = b + r
	R = m.G0
	h = R - r
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	t = h + 12
	Fn3245(m, t)
	a = m.M
	S = Fn3325(m, t, 16946742, s)
	a = m.M
	if q < S {
		goto i
	}
	Fn3249(m, h+12)
	a = m.M
	u = 0
j:
	m.G0 = h + 48
	c = u
	goto c
g:
	Q = Fn3264(m, g+12)
	a = m.M
	p = Q
	goto h
i:
	T = Fn3264(m, h+12)
	a = m.M
	u = T
	goto j
}
func Fn1468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, z, j, k, A, B, C, l, D, Z, E, n, o, aa, ab, ac int32
	var e, ad, ae, af, F, ag, ah, G, ai, H, aj, I, J, p, K, q int32
	var r, L, N, O, s, P, ak, Q, t, u, al, am, an, f, ao, ap int32
	var aq, R, ar, as, S, at, T, au, U, V, av, g, v, aw, ax, h int32
	var ay, az, W, d, w int32
	var aA, aB, aC, b, x, aD, aE, aF, c, y float64
	var X, Y int64
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 19603868 {
		goto k
	}
	z = 19603868
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto l
	}
	k = i
m:
	if k != z {
		goto n
	}
	o = 1
e:
	if o == 0 {
		goto o
	}
k:
	aA = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	x = aA
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 19603868 {
		goto p
	}
	K = 19603868
	q = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if q != 0 {
		goto q
	}
	r = p
r:
	if r != K {
		goto s
	}
	u = 1
g:
	if u == 0 {
		goto t
	}
p:
	aD = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	y = aD
h:
	av = 0
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	if v == av {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35]))) = ax + -1
	d = v
i:
	Fn2386(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+8))) = base.F64_add(x, y)
	w = d
j:
	return w
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&1 == 0 {
		goto v
	}
	ac = m.G0
	e = ac - 16
	m.G0 = e
	if l0 != 0 {
		goto w
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	b = float64(-1)
a:
	m.G0 = e + 16
	if base.F64_ne(b, float64(-1)) != 0 {
		x = b
		goto f
	}
	G = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(ai+88)))
	if H == G {
		I = G
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = aj
x:
	if I == 0 {
		x = float64(-1)
		goto f
	}
	return 0
c:
	o = n
	goto e
l:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if C < 1 {
		n = B
		goto c
	}
	l = j + 16
	D = C
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if Z == z {
		goto z
	}
	E = D + -1
	if E == 0 {
		n = B
		goto c
	}
	l = l + 4
	D = E
	goto y
A:
	n = 0
	goto c
n:
	A = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if A != 0 {
		k = A
		goto m
	}
	goto A
z:
	o = 1
	goto e
v:
	J = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < J {
		w = 19620436
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = J + 1
	return 19620436
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&1 == 0 {
		af = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, af, 16928100)
		a = m.M
		b = float64(-1)
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(F)) {
		ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		b = base.F64_convert_i32_s(ag * (1 - F&3))
		goto a
	}
	aB = Fn1840(m, l0, e+8)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if !(X < 1025) {
		ah = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, ah, 16799542)
		a = m.M
		b = float64(-1)
		goto a
	}
	aC = Fn9437(m, aB, base.I32_wrap_i64(X))
	a = m.M
	b = aC
	goto a
t:
	al = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&1 == 0 {
		goto B
	}
	an = m.G0
	f = an - 16
	m.G0 = f
	if l1 != 0 {
		goto C
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	c = float64(-1)
b:
	m.G0 = f + 16
	if base.F64_ne(c, float64(-1)) != 0 {
		y = c
		goto h
	}
	S = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if T == S {
		U = S
		goto D
	}
	au = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = au
D:
	if U == 0 {
		y = float64(-1)
		goto h
	}
	return 0
d:
	u = t
	goto g
q:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if O < 1 {
		t = N
		goto d
	}
	s = q + 16
	P = O
E:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if ak == K {
		goto F
	}
	Q = P + -1
	if Q == 0 {
		t = N
		goto d
	}
	s = s + 4
	P = Q
	goto E
G:
	t = 0
	goto d
s:
	L = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if L != 0 {
		r = L
		goto r
	}
	goto G
F:
	u = 1
	goto g
B:
	V = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < V {
		w = 19620436
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = V + 1
	return 19620436
C:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if ap&1 == 0 {
		aq = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, aq, 16928100)
		a = m.M
		c = float64(-1)
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(R)) {
		ar = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		c = base.F64_convert_i32_s(ar * (1 - R&3))
		goto b
	}
	aE = Fn1840(m, l1, f+8)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if !(Y < 1025) {
		as = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, as, 16799542)
		a = m.M
		c = float64(-1)
		goto b
	}
	aF = Fn9437(m, aE, base.I32_wrap_i64(Y))
	a = m.M
	c = aF
	goto b
u:
	h = Fn2589(m, 16)
	a = m.M
	if h == 0 {
		ay = *(*int32)(unsafe.Add(a, _consts[0]))
		az = Fn1228(m, ay)
		a = m.M
		return az
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19603868
	W = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < W {
		d = h
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = W + 1
	d = h
	goto i
}
func Fn1469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, z, j, k, A, B, C, l, D, Z, E, n, o, aa, ab, ac int32
	var e, ad, ae, af, F, ag, ah, G, ai, H, aj, I, J, p, K, q int32
	var r, L, N, O, s, P, ak, Q, t, u, al, am, an, f, ao, ap int32
	var aq, R, ar, as, S, at, T, au, U, V, av, g, v, aw, ax, h int32
	var ay, az, W, d, w int32
	var aA, aB, aC, b, x, aD, aE, aF, c, y float64
	var X, Y int64
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 19603868 {
		goto k
	}
	z = 19603868
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto l
	}
	k = i
m:
	if k != z {
		goto n
	}
	o = 1
e:
	if o == 0 {
		goto o
	}
k:
	aA = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	x = aA
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 19603868 {
		goto p
	}
	K = 19603868
	q = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if q != 0 {
		goto q
	}
	r = p
r:
	if r != K {
		goto s
	}
	u = 1
g:
	if u == 0 {
		goto t
	}
p:
	aD = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	y = aD
h:
	av = 0
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	if v == av {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35]))) = ax + -1
	d = v
i:
	Fn2386(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+8))) = base.F64_sub(x, y)
	w = d
j:
	return w
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&1 == 0 {
		goto v
	}
	ac = m.G0
	e = ac - 16
	m.G0 = e
	if l0 != 0 {
		goto w
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	b = float64(-1)
a:
	m.G0 = e + 16
	if base.F64_ne(b, float64(-1)) != 0 {
		x = b
		goto f
	}
	G = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(ai+88)))
	if H == G {
		I = G
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = aj
x:
	if I == 0 {
		x = float64(-1)
		goto f
	}
	return 0
c:
	o = n
	goto e
l:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if C < 1 {
		n = B
		goto c
	}
	l = j + 16
	D = C
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if Z == z {
		goto z
	}
	E = D + -1
	if E == 0 {
		n = B
		goto c
	}
	l = l + 4
	D = E
	goto y
A:
	n = 0
	goto c
n:
	A = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if A != 0 {
		k = A
		goto m
	}
	goto A
z:
	o = 1
	goto e
v:
	J = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < J {
		w = 19620436
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = J + 1
	return 19620436
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&1 == 0 {
		af = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, af, 16928100)
		a = m.M
		b = float64(-1)
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(F)) {
		ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		b = base.F64_convert_i32_s(ag * (1 - F&3))
		goto a
	}
	aB = Fn1840(m, l0, e+8)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if !(X < 1025) {
		ah = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, ah, 16799542)
		a = m.M
		b = float64(-1)
		goto a
	}
	aC = Fn9437(m, aB, base.I32_wrap_i64(X))
	a = m.M
	b = aC
	goto a
t:
	al = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&1 == 0 {
		goto B
	}
	an = m.G0
	f = an - 16
	m.G0 = f
	if l1 != 0 {
		goto C
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	c = float64(-1)
b:
	m.G0 = f + 16
	if base.F64_ne(c, float64(-1)) != 0 {
		y = c
		goto h
	}
	S = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if T == S {
		U = S
		goto D
	}
	au = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = au
D:
	if U == 0 {
		y = float64(-1)
		goto h
	}
	return 0
d:
	u = t
	goto g
q:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if O < 1 {
		t = N
		goto d
	}
	s = q + 16
	P = O
E:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if ak == K {
		goto F
	}
	Q = P + -1
	if Q == 0 {
		t = N
		goto d
	}
	s = s + 4
	P = Q
	goto E
G:
	t = 0
	goto d
s:
	L = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if L != 0 {
		r = L
		goto r
	}
	goto G
F:
	u = 1
	goto g
B:
	V = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < V {
		w = 19620436
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = V + 1
	return 19620436
C:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if ap&1 == 0 {
		aq = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, aq, 16928100)
		a = m.M
		c = float64(-1)
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(R)) {
		ar = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		c = base.F64_convert_i32_s(ar * (1 - R&3))
		goto b
	}
	aE = Fn1840(m, l1, f+8)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if !(Y < 1025) {
		as = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, as, 16799542)
		a = m.M
		c = float64(-1)
		goto b
	}
	aF = Fn9437(m, aE, base.I32_wrap_i64(Y))
	a = m.M
	c = aF
	goto b
u:
	h = Fn2589(m, 16)
	a = m.M
	if h == 0 {
		ay = *(*int32)(unsafe.Add(a, _consts[0]))
		az = Fn1228(m, ay)
		a = m.M
		return az
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19603868
	W = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < W {
		d = h
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = W + 1
	d = h
	goto i
}
func Fn1470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, z, j, k, A, B, C, l, D, Z, E, n, o, aa, ab, ac int32
	var e, ad, ae, af, F, ag, ah, G, ai, H, aj, I, J, p, K, q int32
	var r, L, N, O, s, P, ak, Q, t, u, al, am, an, f, ao, ap int32
	var aq, R, ar, as, S, at, T, au, U, V, av, g, v, aw, ax, h int32
	var ay, az, W, d, w int32
	var aA, aB, aC, b, x, aD, aE, aF, c, y float64
	var X, Y int64
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 19603868 {
		goto k
	}
	z = 19603868
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto l
	}
	k = i
m:
	if k != z {
		goto n
	}
	o = 1
e:
	if o == 0 {
		goto o
	}
k:
	aA = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	x = aA
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 19603868 {
		goto p
	}
	K = 19603868
	q = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if q != 0 {
		goto q
	}
	r = p
r:
	if r != K {
		goto s
	}
	u = 1
g:
	if u == 0 {
		goto t
	}
p:
	aD = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	y = aD
h:
	av = 0
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	if v == av {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35]))) = ax + -1
	d = v
i:
	Fn2386(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+8))) = base.F64_mul(x, y)
	w = d
j:
	return w
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&1 == 0 {
		goto v
	}
	ac = m.G0
	e = ac - 16
	m.G0 = e
	if l0 != 0 {
		goto w
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	b = float64(-1)
a:
	m.G0 = e + 16
	if base.F64_ne(b, float64(-1)) != 0 {
		x = b
		goto f
	}
	G = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(ai+88)))
	if H == G {
		I = G
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = aj
x:
	if I == 0 {
		x = float64(-1)
		goto f
	}
	return 0
c:
	o = n
	goto e
l:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if C < 1 {
		n = B
		goto c
	}
	l = j + 16
	D = C
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if Z == z {
		goto z
	}
	E = D + -1
	if E == 0 {
		n = B
		goto c
	}
	l = l + 4
	D = E
	goto y
A:
	n = 0
	goto c
n:
	A = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if A != 0 {
		k = A
		goto m
	}
	goto A
z:
	o = 1
	goto e
v:
	J = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < J {
		w = 19620436
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = J + 1
	return 19620436
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&1 == 0 {
		af = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, af, 16928100)
		a = m.M
		b = float64(-1)
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(F)) {
		ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		b = base.F64_convert_i32_s(ag * (1 - F&3))
		goto a
	}
	aB = Fn1840(m, l0, e+8)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if !(X < 1025) {
		ah = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, ah, 16799542)
		a = m.M
		b = float64(-1)
		goto a
	}
	aC = Fn9437(m, aB, base.I32_wrap_i64(X))
	a = m.M
	b = aC
	goto a
t:
	al = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&1 == 0 {
		goto B
	}
	an = m.G0
	f = an - 16
	m.G0 = f
	if l1 != 0 {
		goto C
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	c = float64(-1)
b:
	m.G0 = f + 16
	if base.F64_ne(c, float64(-1)) != 0 {
		y = c
		goto h
	}
	S = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if T == S {
		U = S
		goto D
	}
	au = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = au
D:
	if U == 0 {
		y = float64(-1)
		goto h
	}
	return 0
d:
	u = t
	goto g
q:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if O < 1 {
		t = N
		goto d
	}
	s = q + 16
	P = O
E:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if ak == K {
		goto F
	}
	Q = P + -1
	if Q == 0 {
		t = N
		goto d
	}
	s = s + 4
	P = Q
	goto E
G:
	t = 0
	goto d
s:
	L = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if L != 0 {
		r = L
		goto r
	}
	goto G
F:
	u = 1
	goto g
B:
	V = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < V {
		w = 19620436
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = V + 1
	return 19620436
C:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if ap&1 == 0 {
		aq = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, aq, 16928100)
		a = m.M
		c = float64(-1)
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(R)) {
		ar = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		c = base.F64_convert_i32_s(ar * (1 - R&3))
		goto b
	}
	aE = Fn1840(m, l1, f+8)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if !(Y < 1025) {
		as = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, as, 16799542)
		a = m.M
		c = float64(-1)
		goto b
	}
	aF = Fn9437(m, aE, base.I32_wrap_i64(Y))
	a = m.M
	c = aF
	goto b
u:
	h = Fn2589(m, 16)
	a = m.M
	if h == 0 {
		ay = *(*int32)(unsafe.Add(a, _consts[0]))
		az = Fn1228(m, ay)
		a = m.M
		return az
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19603868
	W = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < W {
		d = h
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = W + 1
	d = h
	goto i
}
func Fn1574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, z, A, B, l, d, C, D, E, n, F, G, o, h, H int32
	var e, p, i, j, I, J, K, L, q, k, r, s, N, f, O, t int32
	var u, P, v, g, w, x, Q, c int32
	_, _ = A, E
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if z == 19605664 {
		goto c
	}
	A = 0
	B = m.G0
	l = 16
	d = B - l
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16937876
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 425
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = Fn4459(m, C, D, 16855515, d)
	a = m.M
	m.G0 = d + l
	c = -1
a:
	m.G0 = b + 16
	return c
c:
	if l1 == 19619644 {
		h = 0
		goto d
	}
	if l1 == 0 {
		goto b
	}
	n = 4
	F = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if G&n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
e:
	h = l1
d:
	H = 0
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))))
	if p == H {
		goto f
	}
	i = p
	j = e + 4464
g:
	if i&1 == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, 3, l0, h)
	a = m.M
	if !(-1 < J) {
		K = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
		*(*int32)(unsafe.Add(a, uint32(b))) = 16955300
		L = m.G0
		q = 16
		k = L - q
		m.G0 = k
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
		Fn4472(m, 16850923, b, 0)
		a = m.M
		m.G0 = k + q
	}
h:
	r = int32(uint32(i)>>1) & 127
	if r != 0 {
		i = r
		j = j + 4
		goto g
	}
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))))
	if s == 255 {
		goto i
	}
	N = s + 1
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))) = uint8(N)
i:
	f = 0
	O = *(*int32)(unsafe.Add(a, _consts[16]))
	t = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if uint32(t) < 2 {
		goto j
	}
	u = O + t&4095<<3
	P = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[39])))
	if P != l0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[39]))) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 1
j:
	v = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	if g == 0 {
		c = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		c = f
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		c = f
		goto a
	}
	Fn2323(m, g)
	a = m.M
	c = f
	goto a
b:
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, Q, 16814229)
	a = m.M
	c = -1
	goto a
}
func Fn1577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, z, A, l, d, B, C, D, E, F, n, h, G, e int32
	var o, i, j, H, I, J, K, p, k, q, r, L, f, N, s, t int32
	var O, u, g, v, w, P, c int32
	_, _ = z, D
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if y == 19605664 {
		goto c
	}
	z = 0
	A = m.G0
	l = 16
	d = A - l
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16937876
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 474
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = Fn4459(m, B, C, 16855515, d)
	a = m.M
	m.G0 = d + l
	c = -1
a:
	m.G0 = b + 16
	return c
c:
	if l1 == 19619644 {
		h = 0
		goto d
	}
	if l1 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if F&32 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
e:
	h = l1
d:
	G = 0
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))))
	if o == G {
		goto f
	}
	i = o
	j = e + 4464
g:
	if i&1 == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, 4, l0, h)
	a = m.M
	if !(-1 < I) {
		J = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
		*(*int32)(unsafe.Add(a, uint32(b))) = 16955333
		K = m.G0
		p = 16
		k = K - p
		m.G0 = k
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
		Fn4472(m, 16850923, b, 0)
		a = m.M
		m.G0 = k + p
	}
h:
	q = int32(uint32(i)>>1) & 127
	if q != 0 {
		i = q
		j = j + 4
		goto g
	}
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))))
	if r == 255 {
		goto i
	}
	L = r + 1
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))) = uint8(L)
i:
	f = 0
	N = *(*int32)(unsafe.Add(a, _consts[16]))
	s = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if uint32(s) < 2 {
		goto j
	}
	t = N + s&4095<<3
	O = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[39])))
	if O != l0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[39]))) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 1
j:
	u = l0 + 32
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	if g == 0 {
		c = f
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		c = f
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		c = f
		goto a
	}
	Fn2323(m, g)
	a = m.M
	c = f
	goto a
b:
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, P, 16814194)
	a = m.M
	c = -1
	goto a
}
func Fn1584(m *base.Module, l0 int32) {
	a := m.M
	var Q, b, l, n, o, R, p, q, c, d, S, T, U, V, r, e int32
	var s, W, f, t, u, g, X, v, w, x, y, Y, z, Z, A, aa int32
	var ab, ac, ad, h, B, C, i, D, E, j, F, G, ae, H, I, k int32
	var J, af, K, ag, L, ah, ai, N, aj, ak, O, P int32
	_ = ad
	Q = m.G0
	b = Q - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		o = l
	} else {
		n = 1
		*(*int32)(unsafe.Add(a, uint32(l0))) = n
		o = n
	}
	R = 0
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[37]))))
	if q == R {
		f = o
	} else {
		c = p + 4464
		d = q
		for {
			if d&1 == 0 {
			} else {
				S = *(*int32)(unsafe.Add(a, uint32(c)))
				T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, 1, l0, 0)
				a = m.M
				if -1 < T {
				} else {
					U = *(*int32)(unsafe.Add(a, uint32(l0+20)))
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
					*(*int32)(unsafe.Add(a, uint32(b))) = 16944656
					V = m.G0
					r = 16
					e = V - r
					m.G0 = e
					*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
					Fn4472(m, 16850923, b, 0)
					a = m.M
					m.G0 = e + r
				}
			}
			s = int32(uint32(d)>>1) & 127
			if s != 0 {
				c = c + 4
				d = s
				continue
			}
			break
			break
		}
		W = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = W
	}
	if 1073741823 < f {
	} else {
		t = f + -1
		*(*int32)(unsafe.Add(a, uint32(l0))) = t
		if t != 0 {
		} else {
			u = -4
			g = l0 + u
			X = *(*int32)(unsafe.Add(a, uint32(g)))
			v = X & u
			w = l0 + -8
			x = *(*int32)(unsafe.Add(a, uint32(w)))
			*(*int32)(unsafe.Add(a, uint32(v))) = x
			y = x + 4
			Y = *(*int32)(unsafe.Add(a, uint32(y)))
			*(*int32)(unsafe.Add(a, uint32(y))) = Y&3 | v
			z = 0
			*(*int32)(unsafe.Add(a, uint32(w))) = z
			Z = *(*int32)(unsafe.Add(a, _consts[16]))
			A = Z + 3824
			aa = *(*int32)(unsafe.Add(a, uint32(A)))
			*(*int32)(unsafe.Add(a, uint32(A))) = aa + -1
			ab = *(*int32)(unsafe.Add(a, uint32(g)))
			*(*int32)(unsafe.Add(a, uint32(g))) = ab & 1
			ac = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			if ac == z {
			} else {
				Fn3649(m, l0)
				a = m.M
			}
			ad = Fn1585(m, l0)
			a = m.M
			h = *(*int32)(unsafe.Add(a, uint32(l0+24)))
			B = *(*int32)(unsafe.Add(a, uint32(h)))
			if 1073741823 < B {
			} else {
				C = B + -1
				*(*int32)(unsafe.Add(a, uint32(h))) = C
				if C != 0 {
				} else {
					Fn2323(m, h)
					a = m.M
				}
			}
			i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
			D = *(*int32)(unsafe.Add(a, uint32(i)))
			if 1073741823 < D {
			} else {
				E = D + -1
				*(*int32)(unsafe.Add(a, uint32(i))) = E
				if E != 0 {
				} else {
					Fn2323(m, i)
					a = m.M
				}
			}
			j = *(*int32)(unsafe.Add(a, uint32(l0+20)))
			F = *(*int32)(unsafe.Add(a, uint32(j)))
			if 1073741823 < F {
			} else {
				G = F + -1
				*(*int32)(unsafe.Add(a, uint32(j))) = G
				if G != 0 {
				} else {
					Fn2323(m, j)
					a = m.M
				}
			}
			ae = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			H = *(*int32)(unsafe.Add(a, uint32(ae+84)))
			I = l0 + -8
			k = *(*int32)(unsafe.Add(a, uint32(I)))
			if k == 0 {
			} else {
				J = -4
				af = *(*int32)(unsafe.Add(a, uint32(l0+J)))
				K = af & J
				*(*int32)(unsafe.Add(a, uint32(K))) = k
				ag = 0
				*(*int32)(unsafe.Add(a, uint32(I))) = ag
				L = k + 4
				ah = *(*int32)(unsafe.Add(a, uint32(L)))
				*(*int32)(unsafe.Add(a, uint32(L))) = ah&3 | K
				ai = *(*int32)(unsafe.Add(a, _consts[16]))
				N = ai + 3824
				aj = *(*int32)(unsafe.Add(a, uint32(N)))
				*(*int32)(unsafe.Add(a, uint32(N))) = aj + -1
			}
			ak = *(*int32)(unsafe.Add(a, _consts[16]))
			O = ak + 3752
			P = *(*int32)(unsafe.Add(a, uint32(O)))
			if P < 1 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(O))) = P + -1
			}
			Fn2592(m, l0+(H<<17>>31-base.B2i32(H&24 != 0))<<3)
			a = m.M
		}
	}
	m.G0 = b + 16
	return
}
func Fn1587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+52)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+32)))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+40)))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0+44)))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0+36)))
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
	x = *(*int32)(unsafe.Add(a, uint32(l0+56)))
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
	z = *(*int32)(unsafe.Add(a, uint32(l0+60)))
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
	B = *(*int32)(unsafe.Add(a, uint32(l0+64)))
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
	D = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	b = 0
a:
	return b
}
func Fn1659(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, Y, f, v, Z, aa, w, q, ab, h, g, ac, b, i, ad, r int32
	var x, ae, af, ag, y, z, s, A, ah, ai, e, d, B, C, D, j int32
	var E, F, G, k, H, I, t, aj, ak, J, al, K, am, L, an, N int32
	var l, O, P, Q, n, R, S, T, o, U, V, u, W, X, p int32
	_, _, _, _ = ae, af, ah, ai
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 0 {
		return 0
	}
	Y = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v+85))))
	if Z&8 == Y {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v+28)))
	w = *(*int32)(unsafe.Add(a, uint32(c+aa)))
	if w != 0 {
		goto k
	}
j:
	q = 0
	ab = Fn889(m, f, c, q, q, q)
	a = m.M
	d = ab
l:
	if d == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if B == 0 {
		goto h
	}
	C = Fn2344(m, B, d, 2)
	a = m.M
	if C != 0 {
		goto m
	}
	return d
k:
	h = 0
	g = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, h, h, h)
	a = m.M
	ac = m.G0
	b = ac - 64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g != 0 {
		goto n
	}
	if i == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if ad != 0 {
		e = 0
		goto a
	}
o:
	r = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if c == r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	ae = Fn4459(m, f, x, 16854222, b+16)
	a = m.M
	e = r
a:
	m.G0 = b + 64
	d = e
	goto l
n:
	if i == 0 {
		e = g
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if ag == 0 {
		e = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto i
	}
	Fn2323(m, g)
	a = m.M
i:
	s = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if c == s {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	ah = Fn4489(m, f, A, 16794399, b+48)
	a = m.M
	e = s
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	af = Fn4459(m, f, x, 16854176, b)
	a = m.M
	e = r
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	ai = Fn4489(m, f, A, 16794356, b+32)
	a = m.M
	e = s
	goto a
c:
	return p
b:
	u = 0
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		p = u
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		p = u
		goto c
	}
	Fn2323(m, d)
	a = m.M
	p = u
	goto c
h:
	t = 0
	aj = *(*int32)(unsafe.Add(a, _consts[40]))
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if J == t {
		K = t
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = al
r:
	am = Fn4470(m, K, aj)
	a = m.M
	if am == 0 {
		goto d
	}
	L = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	N = an + 88
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if l == L {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto e
	}
	Fn2323(m, l)
	a = m.M
e:
	Q = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(Q)))
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto f
	}
	Fn2323(m, n)
	a = m.M
f:
	T = l0 + 12
	o = *(*int32)(unsafe.Add(a, uint32(T)))
	if o == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	Fn2323(m, o)
	a = m.M
d:
	if d == 0 {
		p = t
		goto c
	}
	goto b
m:
	if C < 1 {
		goto b
	}
	D = l0 + 8
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	if j == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto g
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto g
	}
	Fn2323(m, j)
	a = m.M
g:
	G = l0 + 12
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto b
	}
	Fn2323(m, k)
	a = m.M
	goto b
}
func Fn1673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, D, E, F, h, i, G, H, I, J, c, j, k, d, l, n int32
	var K, L, o, p, b, q, N, r, s, t, u, O, e, v, P, Q int32
	var w, x, y, z, f, A, R, B, S, C int32
	if l2 == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if g == 19608144 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if D&268435456 != 0 {
		goto b
	}
f:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, F, 16898219)
	a = m.M
	return E
b:
	h = 0
	if l3 == 19619644 {
		c = h
		goto a
	}
	i = 0
	if l3 == i {
		c = i
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&20 != 0 {
		c = l3
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, J, 16900787)
	a = m.M
	return I
a:
	j = 19608144
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[41]))
	l = *(*int32)(unsafe.Add(a, _consts[42]))
	if d&4 == k {
		p = l
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[43]))
	K = *(*int32)(unsafe.Add(a, uint32(n+16)))
	L = *(*int32)(unsafe.Add(a, uint32(n+12)))
	o = K + L
	p = l + o<<2 + (o+3)&-4 + 4
g:
	b = Fn4589(m, p, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != k))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = j
	q = *(*int32)(unsafe.Add(a, _consts[44]))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = q + 1
h:
	Fn2386(m, b)
	a = m.M
	N = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if N&4 == 0 {
		goto c
	}
	Fn2054(m, b, j)
	a = m.M
c:
	if b == 0 {
		C = h
		goto i
	}
	if l1 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = s + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	if c == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
e:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = u
	*(*int64)(unsafe.Add(a, uint32(b+20))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	if l0 == u {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = O & -2
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = e
	P = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = (P - Q&-2 + -128) >> 1
k:
	w = *(*int32)(unsafe.Add(a, _consts[16]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	f = b + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	A = b + -4
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | R&3
	B = w + 3824
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	C = b
i:
	return C
}
func Fn1703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, x, g, h, ag, ah, y, z, n, A, B, ai, aj, C, D int32
	var d, E, ak, e, al, F, G, H, I, o, J, am, K, an, L, i int32
	var j, ao, ap, N, b, aq, O, P, Q, R, p, S, ar, T, as, U int32
	var V, W, at, X, f, Y, au, Z, aa, ab, k, l, q, ac, r, ad int32
	var ae, s, t, u, af, v int32
	w = 0
	c = l2 - l1
	if w < c {
		goto e
	}
	x = 0
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	if h == x {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46]))) = ah + -1
	Fn2386(m, h)
	a = m.M
	e = h
g:
	al = 0
	F = *(*int32)(unsafe.Add(a, _consts[16]))
	G = *(*int32)(unsafe.Add(a, uint32(F+3836)))
	H = G + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	o = e + -8
	*(*int32)(unsafe.Add(a, uint32(I))) = o
	J = e + -4
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I | am&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = al
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 0
	K = F + 3824
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = an + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	return e
a:
	return v
e:
	L = 0
	i = *(*int32)(unsafe.Add(a, _consts[16]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	if j == L {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46]))) = ap + -1
	Fn2386(m, j)
	a = m.M
	b = j
i:
	aq = 0
	O = *(*int32)(unsafe.Add(a, _consts[16]))
	P = *(*int32)(unsafe.Add(a, uint32(O+3836)))
	Q = P + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	p = b + -8
	*(*int32)(unsafe.Add(a, uint32(R))) = p
	S = b + -4
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R | ar&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aq
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	T = O + 3824
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = as + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = p
	if 536870911 < uint32(c) {
		goto j
	}
	U = Fn2579(m, c<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = U
	if U != 0 {
		goto k
	}
j:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	at = Fn4493(m)
	a = m.M
	f = at
l:
	if f == 0 {
		v = w
		goto a
	}
	Y = 12
	au = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	Z = au + l1<<2
	aa = *(*int32)(unsafe.Add(a, uint32(f+Y)))
	if l2 == l1+1 {
		t = 0
		goto m
	}
	ab = 0
	k = aa
	l = Z
n:
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
o:
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	r = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
p:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = r
	ae = 8
	s = ab + 2
	if c&2147483646 != s {
		ab = s
		k = k + ae
		l = l + ae
		goto n
	}
	if c&1 == 0 {
		goto q
	}
	t = s
m:
	u = *(*int32)(unsafe.Add(a, uint32(Z+t<<2)))
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = af + 1
r:
	*(*int32)(unsafe.Add(a, uint32(aa+t<<2))) = u
q:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = c
	v = f
	goto a
f:
	y = 19608672
	z = 0
	n = *(*int32)(unsafe.Add(a, _consts[47]))
	A = *(*int32)(unsafe.Add(a, _consts[48]))
	if n&4 == z {
		D = A
		goto s
	}
	B = *(*int32)(unsafe.Add(a, _consts[49]))
	ai = *(*int32)(unsafe.Add(a, uint32(B+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(B+12)))
	C = ai + aj
	D = A + C<<2 + (C+3)&-4 + 4
s:
	d = Fn4589(m, D, (int32(uint32(n)>>14)&1+base.B2i32(n&24 != z))<<3)
	a = m.M
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = y
	E = *(*int32)(unsafe.Add(a, _consts[50]))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = E + 1
t:
	Fn2386(m, d)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if ak&4 == 0 {
		goto c
	}
	Fn2054(m, d, y)
	a = m.M
c:
	if d == 0 {
		v = x
		goto a
	}
	e = d
	goto g
d:
	f = X
	goto l
h:
	N = Fn4588(m, 19608672)
	a = m.M
	if N == 0 {
		X = L
		goto d
	}
	b = N
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	X = b
	goto d
}
func Fn1755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, z, e, h, b, i, j, l, n, A, o, k, d, p, q, f int32
	var r, s, t, g, u, B, C, v, D, w, x, y int32
	var E, F int64
	_ = C
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(uint32(l1) < uint32(c)) {
		z = *(*int32)(unsafe.Add(a, _consts[51]))
		Fn4467(m, z, 16906114)
		a = m.M
		return -1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = *(*int32)(unsafe.Add(a, uint32(e+l1<<2)))
	if l2 != 0 {
		goto e
	}
	b = c + -1
	if b <= l1 {
		goto b
	}
	i = (c + (l1 ^ -1)) & 3
	if i == 0 {
		k = l1
		goto f
	}
	j = e + l1<<2
	l = i
g:
	n = j + 4
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	o = l + -1
	if o != 0 {
		j = n
		l = o
		goto g
	}
	k = l1 + i
f:
	if uint32(c-l1+-2) < 3 {
		goto b
	}
	d = e + k<<2
	p = k ^ -1 + c
h:
	E = *(*int64)(unsafe.Add(a, uint32(d+4)))
	*(*int64)(unsafe.Add(a, uint32(d))) = E
	F = *(*int64)(unsafe.Add(a, uint32(d+12)))
	*(*int64)(unsafe.Add(a, uint32(d+8))) = F
	q = p + -4
	if q != 0 {
		d = d + 16
		p = q
		goto h
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if f < b {
		goto c
	}
	if f < 33 {
		goto i
	}
	if b < f>>1 {
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
a:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
d:
	return 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < v {
		w = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = v + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	w = D
j:
	*(*int32)(unsafe.Add(a, uint32(w+l1<<2))) = l2
	goto a
c:
	r = -4
	s = (c + b>>3 + 5) & r
	if s-b < -1 {
		goto k
	}
	t = s
l:
	if b != 0 {
		goto m
	}
	g = 0
n:
	if 536870911 < uint32(g) {
		goto o
	}
	u = Fn2581(m, e, g<<2)
	a = m.M
	if u != 0 {
		goto p
	}
o:
	if f <= b {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = g
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = u
	goto a
k:
	t = (c + 2) & r
	goto l
m:
	g = t
	goto n
q:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	C = Fn1228(m, B)
	a = m.M
	goto a
	goto a
}
func Fn2058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, e, j, ay, E, n, o, F, G, H, p, I, az, J, q, r int32
	var K, aA, aB, L, f, aC, aD, aE, aF, N, O, aG, aH, P, c, aI int32
	var Q, aJ, aK, R, k, S, T, s, U, t, u, V, W, X, v, Y int32
	var aL, Z, w, x, aa, aM, ab, ac, aN, ad, y, ae, z, aO, l, A int32
	var aP, aQ, aR, B, af, ag, ah, g, ai, aj, aS, h, aT, ak, al, d int32
	var aU, am, an, aV, ao, aW, ap, aq, aX, ar, as, at, au, av, C, aw int32
	var D, aY, aZ, a0, i, b int32
	_, _, _, _ = aA, aE, aN, aX
	ax = m.G0
	e = ax - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if ay&32 != 0 {
		goto m
	}
	if j == 19614240 {
		goto n
	}
	E = 19614240
	n = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if n != 0 {
		goto o
	}
	o = j
p:
	if o != E {
		goto q
	}
	r = 1
h:
	if r == 0 {
		goto r
	}
n:
	K = *(*int32)(unsafe.Add(a, _consts[13]))
	if l2 != 0 {
		goto s
	}
	Fn4467(m, K, 16855102)
	a = m.M
	b = -1
a:
	m.G0 = e + 16
	return b
m:
	if l2 != 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aF != 19646544 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if N != -1 {
		z = N
		goto i
	}
u:
	O = Fn2347(m, l1)
	a = m.M
	if O != -1 {
		z = O
		goto i
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	P = aH + 88
	c = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aG
	aI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Q = *(*int32)(unsafe.Add(a, _consts[13]))
	if aI == Q {
		goto v
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	R = aK + 88
	k = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	if k == aJ {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto d
	}
	Fn2323(m, k)
	a = m.M
d:
	b = -1
	goto a
r:
	aA = 0
	aB = m.G0
	L = 16
	f = aB - L
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 7373
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	aE = Fn4459(m, aC, aD, 16855515, f)
	a = m.M
	m.G0 = f + L
	b = -1
	goto a
e:
	r = q
	goto h
o:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if H < 1 {
		q = G
		goto e
	}
	p = n + 16
	I = H
w:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if az == E {
		goto x
	}
	J = I + -1
	if J == 0 {
		q = G
		goto e
	}
	p = p + 4
	I = J
	goto w
y:
	q = 0
	goto e
q:
	F = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if F != 0 {
		o = F
		goto p
	}
	goto y
x:
	r = 1
	goto h
s:
	Fn4467(m, K, 16789825)
	a = m.M
	b = -1
	goto a
t:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ai {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai + 1
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aj {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aj + 1
A:
	aS = m.G0
	h = aS - 16
	m.G0 = h
	aT = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aT != 19646544 {
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ak != -1 {
		D = ak
		goto j
	}
B:
	al = Fn2347(m, l1)
	a = m.M
	if al != -1 {
		D = al
		goto j
	}
	d = Fn4477(m)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	am = *(*int32)(unsafe.Add(a, _consts[13]))
	if aU == am {
		goto C
	}
	Fn4456(m, d)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	if au != 0 {
		goto k
	}
	Fn2323(m, l1)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < av {
		i = -1
		goto b
	}
	C = -1
	aw = av + C
	*(*int32)(unsafe.Add(a, uint32(l2))) = aw
	if aw != 0 {
		i = C
		goto b
	}
	Fn2323(m, l2)
	a = m.M
	i = C
b:
	m.G0 = h + 16
	b = i
	goto a
i:
	aO = m.G0
	l = aO - 16
	m.G0 = l
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if aP&32 != 0 {
		goto D
	}
	if A == 19614240 {
		goto E
	}
	aQ = Fn2866(m, A, 19614240)
	a = m.M
	if aQ == 0 {
		goto F
	}
E:
	aR = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, aR, 16855102)
	a = m.M
	g = -1
c:
	m.G0 = l + 16
	b = g
	goto a
v:
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if s != 19614240 {
		goto G
	}
	ab = 17017318
	ac = Q
H:
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	aN = Fn4454(m, ac, ab, e)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		b = -1
		goto a
	}
	y = -1
	ae = ad + y
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		b = y
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = y
	goto a
G:
	U = 19614240
	t = *(*int32)(unsafe.Add(a, uint32(s+172)))
	if t != 0 {
		goto I
	}
	u = s
J:
	if u != U {
		goto K
	}
	x = 1
l:
	if x != 0 {
		goto L
	}
	aa = 17017359
M:
	aM = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = aa
	ac = aM
	goto H
g:
	x = w
	goto l
I:
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if X < 1 {
		w = W
		goto g
	}
	v = t + 16
	Y = X
N:
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if aL == U {
		goto O
	}
	Z = Y + -1
	if Z == 0 {
		w = W
		goto g
	}
	v = v + 4
	Y = Z
	goto N
P:
	w = 0
	goto g
K:
	V = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if V != 0 {
		u = V
		goto J
	}
	goto P
O:
	x = 1
	goto l
L:
	aa = 17017318
	goto M
D:
	B = Fn1934(m, l0, l1, z, l+12)
	a = m.M
	if B == -3 {
		g = -1
		goto c
	}
	af = -1
	if B == af {
		goto Q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ag != 0 {
		goto R
	}
Q:
	Fn4463(m, l1)
	a = m.M
	g = af
	goto c
F:
	Fn4503(m, 16937485, 2946)
	a = m.M
	g = -1
	goto c
R:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if ah == 0 {
		goto S
	}
	Fn1942(m, ah, 2, l0, l1, 0)
	a = m.M
S:
	Fn1972(m, l0, z, B, ag)
	a = m.M
	g = 0
	goto c
j:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aY != 19614452 {
		goto T
	}
	aZ = Fn1961(m, l0, l1, D, l2)
	a = m.M
	i = aZ
	goto b
C:
	an = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if an != 19614240 {
		goto U
	}
	ap = 17017318
	aq = am
V:
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	aX = Fn4454(m, aq, ap, h)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
	goto f
U:
	aV = Fn2866(m, an, 19614240)
	a = m.M
	if aV != 0 {
		goto W
	}
	ao = 17017359
X:
	aW = *(*int32)(unsafe.Add(a, _consts[13]))
	ap = ao
	aq = aW
	goto V
W:
	ao = 17017318
	goto X
T:
	a0 = Fn1962(m, l0, l1, D, l2)
	a = m.M
	i = a0
	goto b
}
func Fn2167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, d, G, i, j, H, I, J, K, L, N, O, k, P, l, n int32
	var o, f, p, q, Q, R, r, s, b, t, S, e, u, v, w, x int32
	var g, y, T, z, A, U, V, B, C, h, D, E, W, X, Y, Z int32
	var aa, c int32
	_ = aa
	F = m.G0
	d = F - 16
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if G != 19617476 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if i&1 != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if H&1 == 0 {
		goto e
	}
d:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, J, 16795957)
	a = m.M
	c = I
a:
	m.G0 = d + 16
	return c
c:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(O+80)))
	if k != 0 {
		goto f
	}
	l = 0
g:
	if l == 0 {
		goto h
	}
	n = 19616524
	o = 0
	f = *(*int32)(unsafe.Add(a, _consts[52]))
	p = *(*int32)(unsafe.Add(a, _consts[53]))
	if f&4 == o {
		s = p
		goto i
	}
	q = *(*int32)(unsafe.Add(a, _consts[54]))
	Q = *(*int32)(unsafe.Add(a, uint32(q+16)))
	R = *(*int32)(unsafe.Add(a, uint32(q+12)))
	r = Q + R
	s = p + r<<2 + (r+3)&-4 + 4
i:
	b = Fn4589(m, s, (int32(uint32(f)>>14)&1+base.B2i32(f&24 != o))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = n
	t = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < t {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = t + 1
j:
	Fn2386(m, b)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if S&4 == 0 {
		goto b
	}
	Fn2054(m, b, n)
	a = m.M
b:
	if b != 0 {
		goto k
	}
	c = 0
	goto a
e:
	if i&32 != 0 {
		K = 0
		L = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, L, 16782719)
		a = m.M
		c = K
		goto a
	}
	N = Fn2162(m, j, l0+28)
	a = m.M
	c = N
	goto a
h:
	W = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[13]))
	aa = Fn4454(m, Z, 17024576, d)
	a = m.M
	c = Y
	goto a
f:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	l = base.B2i32(P != 0)
	goto g
k:
	e = 0
	u = *(*int32)(unsafe.Add(a, _consts[16]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	g = b + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	y = b + -4
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | T&3
	z = b + 20
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	A = u + 3824
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	V = Fn524(m, l0, b+16, l1)
	a = m.M
	if -1 < V {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		c = e
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		c = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = e
	goto a
l:
	h = Fn2162(m, b, 0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		c = h
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		c = h
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = h
	goto a
}
func Fn2184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, f, l, D, E, u, n, v, F, G, h, H, I, J, K, L int32
	var c, b, N, o, ak, al, am, e, an, O, P, w, g, p, Q, x int32
	var ao, ap, d, y, R, S, T, U, z, V, aq, W, ar, as, at, X int32
	var Y, A, au, av, B, i, r, Z, aa, q, s, ab, ac, aw, j, C int32
	var k, ad, ae, af, ag, ah, ai int32
	var aj int64
	_, _, _ = ap, as, av
	t = 0
	f = Fn3310(m, 16794920)
	a = m.M
	if f == t {
		c = t
		goto a
	}
	l = Fn3310(m, 16795009)
	a = m.M
	if l != 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		c = t
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	u = 0
	if E == u {
		L = u
		goto j
	}
	c = u
a:
	if c == 0 {
		return 0
	}
	b = Fn2579(m, 16)
	a = m.M
	if b == 0 {
		goto q
	}
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	N = 0
	o = Fn9540(m, l0)
	a = m.M
	if uint32(o) < 2147483631 {
		goto r
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, al, 16876307)
	a = m.M
	g = ak
c:
	if g == 0 {
		i = N
		goto d
	}
	p = Fn903(m, c, g)
	a = m.M
	if p == 0 {
		i = N
		goto d
	}
	Q = Fn2348(m, p, 16866932)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto s
	}
	q = p
b:
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if s == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto e
	}
	Fn2323(m, s)
	a = m.M
e:
	aw = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Fn2582(m, aw)
	a = m.M
	Fn2582(m, b)
	a = m.M
	j = g
	C = 0
	k = q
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
	Fn2323(m, c)
	a = m.M
l:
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
	Fn2323(m, j)
	a = m.M
f:
	if k == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto g
	}
	Fn2323(m, k)
	a = m.M
g:
	return C
j:
	Fn2323(m, f)
	a = m.M
	c = L
	goto a
p:
	n = Fn4799(m, f)
	a = m.M
	if n != 0 {
		goto t
	}
	h = 0
h:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto m
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto m
	}
	Fn2323(m, l)
	a = m.M
m:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = h
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		c = h
		goto a
	}
	L = h
	goto j
t:
	v = Fn2349(m, n, l)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		h = v
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		h = v
		goto h
	}
	Fn2323(m, n)
	a = m.M
	h = v
	goto h
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == 0 {
		q = i
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		q = i
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		q = i
		goto b
	}
	Fn2323(m, r)
	a = m.M
	q = i
	goto b
n:
	i = p
	goto d
q:
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	av = Fn1228(m, au)
	a = m.M
	B = 0
	j = B
	C = B
	k = B
	goto k
r:
	switch o {
	case 0:
		w = 19690960
		goto i
	case 1:
		goto u
	default:
	}
	e = Fn2589(m, o+17)
	a = m.M
	if e != 0 {
		goto v
	}
	an = Fn4493(m)
	a = m.M
	g = an
	goto c
i:
	g = w
	goto c
u:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = am*24 + 19690980
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19575216
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = O + 1
w:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = o
	P = o + 1
	if P == 0 {
		w = e
		goto i
	}
	base.MemoryCopy(m, e+16, l0, P)
	w = e
	goto i
s:
	x = Fn2579(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = x
	if x == 0 {
		ao = *(*int32)(unsafe.Add(a, _consts[0]))
		ap = Fn1228(m, ao)
		a = m.M
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	d = Fn4588(m, 19616524)
	a = m.M
	if d != 0 {
		goto x
	}
	A = 0
y:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = A
	if A == 0 {
		goto n
	}
	j = g
	C = b
	k = p
	goto k
x:
	y = 0
	R = *(*int32)(unsafe.Add(a, _consts[16]))
	S = *(*int32)(unsafe.Add(a, uint32(R+3836)))
	T = S + 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	z = d + -8
	*(*int32)(unsafe.Add(a, uint32(U))) = z
	V = d + -4
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U | aq&3
	*(*int32)(unsafe.Add(a, uint32(d+20))) = y
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	W = R + 3824
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	*(*int32)(unsafe.Add(a, uint32(T))) = z
	as = Fn533(m, d+16, y, x, l1, 0, 284)
	a = m.M
	at = Fn2162(m, d, y)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto o
	}
	Fn2323(m, d)
	a = m.M
o:
	A = at
	goto y
}
func Fn2204(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, i, r, s, t, u, v, w, c, l, j, x, y, R, k int32
	var f, z, S, n, A, B, T, U, V, W, C, X, Y, Z, h, D int32
	var E, g, aa, F, o, ab, ac, ad, ae, af, p, G, H, ag, I, ah int32
	var J, ai, K, aj, L, ak, al, am, an, ao, q, N, O, ap, d, P int32
	var aq, ar, as, e int32
	_, _, _, _ = Z, ad, am, as
	Q = m.G0
	b = Q - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if r < i {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i < 1 {
		e = s
		goto a
	}
	t = l0 + 28
	u = l0 + 32
	v = l0 + 36
	w = 0
	c = w
	l = s
	j = w
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1+16+c)))
	y = *(*int32)(unsafe.Add(a, _consts[51]))
	R = m.G0
	k = R - 16
	m.G0 = k
	f = Fn509(m, x)
	a = m.M
	if f != 0 {
		goto h
	}
	g = -1
d:
	m.G0 = k + 16
	if g == -1 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	F = *(*int32)(unsafe.Add(a, uint32(aa+c)))
	o = g>>31&F + g
	if o < 0 {
		goto j
	}
	if o < F {
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 1
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[51]))
	ad = Fn4454(m, ac, 16933664, b+32)
	a = m.M
	e = ab
a:
	m.G0 = b + 48
	return e
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[13]))
	as = Fn4454(m, ar, 16900145, b)
	a = m.M
	e = aq
	goto a
b:
	if d != 0 {
		goto l
	}
	e = 0
	goto a
i:
	I = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if J == I {
		K = I
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = ai
m:
	if K == 0 {
		goto n
	}
	e = 0
	goto a
h:
	z = Fn1792(m, f)
	a = m.M
	if z != -1 {
		h = z
		goto e
	}
	S = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if A == S {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if B == 0 {
		goto c
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	V = Fn4470(m, B, U)
	a = m.M
	if V == T {
		goto c
	}
	Fn4460(m, n)
	a = m.M
	if y != 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if W&3 == 2 {
		goto p
	}
	C = 2147483647
q:
	h = C
e:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		g = h
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		g = h
		goto d
	}
	Fn2323(m, f)
	a = m.M
	g = h
	goto d
c:
	h = -1
	goto e
o:
	X = *(*int32)(unsafe.Add(a, uint32(x+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	Z = Fn4459(m, n, y, 16846570, k)
	a = m.M
	goto c
p:
	C = -2147483648
	goto q
k:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+c)))
	p = l + af*o
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if G == 0 {
		d = p
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(G+c)))
	if H < 0 {
		d = p
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	d = ag + H
	goto b
n:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	L = *(*int32)(unsafe.Add(a, uint32(aj+c)))
	if !(0 < L) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 1
		ak = 0
		al = *(*int32)(unsafe.Add(a, _consts[51]))
		am = Fn4454(m, al, 16933664, b+16)
		a = m.M
		e = ak
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+c)))
	q = l + ao*(L+-1)
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if N == 0 {
		d = q
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(N+c)))
	if O < 0 {
		d = q
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	d = ap + O
	goto b
l:
	P = j + 1
	if i != P {
		c = c + 4
		l = d
		j = P
		goto g
	}
	e = d
	goto a
}
func Fn2209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, i, X, l, t, g, A, B, C, u, j, Y, Z, b, aa, n int32
	var ab, o, ac, D, p, ad, v, h, E, F, G, H, w, I, J, K int32
	var x, L, N, ae, k, O, af, ag, ah, e, ai, aj, ak, P, al, f int32
	var am, an, ao, ap, aq, Q, ar, as, at, au, av, aw, q, y, R, ax int32
	var c, z, ay, az, S, T, aA, aB, r, U, V, s, aC, aD, aE, aF int32
	var d int32
	_ = al
	W = m.G0
	i = W - 16
	m.G0 = i
	if l3 == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	t = X
h:
	g = 0
	A = Fn4625(m, l1, l2, g, l3, 19617716, g, 1, g, g, i+12)
	a = m.M
	if A == g {
		d = g
		goto a
	}
	B = A
	C = t
l:
	u = 0
	if l2 == u-C {
		f = u
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	if j == 19619644 {
		f = u
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+87))))
	if Z&16 == 0 {
		goto m
	}
	b = Fn3380(m, j, i+8)
	a = m.M
	if b == 0 {
		goto n
	}
	if b&3 == 0 {
		h = b
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aa != 0 {
		goto o
	}
	O = b - b
p:
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if O == af {
		f = b
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ag, 16842662)
	a = m.M
n:
	d = 0
a:
	m.G0 = i + 16
	return d
k:
	l = 0
	if l1 == l {
		t = l
		goto h
	}
	if uint32(l2) < 2 {
		B = l1
		C = l
		goto l
	}
	t = l
	goto h
e:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if am&1 != 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+8))))
	if ao&1 == 0 {
		goto r
	}
q:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aq, 16795957)
	a = m.M
	d = ap
	goto a
m:
	ah = m.G0
	e = ah - 16
	m.G0 = e
	ai = *(*int32)(unsafe.Add(a, _consts[13]))
	if j != 19619644 {
		goto s
	}
	P = 16896318
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17027689
	*(*int32)(unsafe.Add(a, uint32(e))) = 16816391
	al = Fn4454(m, ai, 16823403, e)
	a = m.M
	m.G0 = e + 16
	d = 0
	goto a
c:
	O = k - b
	goto p
b:
	E = h + -5
	F = h + -4
u:
	G = 4
	H = E + G
	w = F + G
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = w
		goto u
	}
	K = H
	x = w
v:
	L = 1
	N = K + L
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ae != 0 {
		K = N
		x = x + L
		goto v
	}
	k = N
	goto c
o:
	n = b + 1
	if n&3 == 0 {
		h = n
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ab == 0 {
		k = n
		goto c
	}
	o = b + 2
	if o&3 == 0 {
		h = o
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ac == 0 {
		k = o
		goto c
	}
	D = 3
	p = b + D
	if p&D == 0 {
		h = p
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ad == 0 {
		k = p
		goto c
	}
	v = b + 4
	if v&3 != 0 {
		k = v
		goto c
	}
	h = v
	goto b
s:
	aj = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	P = ak
	goto t
r:
	Q = 67
	if f == 0 {
		q = Q
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch ar + -65 {
	case 0:
		goto w
	default:
	case 2:
		goto x
	case 5:
		goto y
	}
f:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aw, 17030419)
	a = m.M
	d = av
	goto a
d:
	y = 0
	R = l0 + 36
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	c = Fn774(m, ax, y)
	a = m.M
	if c == 0 {
		d = y
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if z == 0 {
		S = c
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if ay == 0 {
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(z+20)))
	T = az
A:
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	aB = Fn2171(m, T, l0+28, aA, q)
	a = m.M
	if -1 < aB {
		goto B
	}
	if c == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if r == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto g
	}
	Fn2323(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	aC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[56])))
	if aC != 0 {
		goto C
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[56]))) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57]))) = c
D:
	d = y
	goto a
x:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if au == 0 {
		q = Q
		goto d
	}
	goto f
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if at != 0 {
		goto f
	}
	q = 65
	goto d
y:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if as != 0 {
		goto f
	}
	q = 70
	goto d
B:
	aE = *(*int32)(unsafe.Add(a, uint32(c+260)))
	aF = Fn776(m, c, aE)
	a = m.M
	d = aF
	goto a
i:
	T = S
	goto A
z:
	S = z + 16
	goto i
j:
	goto D
C:
	Fn2582(m, c)
	a = m.M
	goto j
}
func Fn2210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, p, Y, q, d, z, r, s, A, h, Z, c, aa, ab, ac, i int32
	var ad, B, C, D, E, ae, t, u, F, af, j, G, H, ag, I, k int32
	var J, K, v, ah, L, ai, N, f, g, O, aj, ak, al, am, l, an int32
	var ao, ap, aq, ar, w, P, as, b, x, at, au, Q, R, av, aw, y int32
	var ax, ay, S, T, az, aA, U, n, V, W, o, aB, aC, e int32
	X = m.G0
	p = X - 16
	m.G0 = p
	if l3 == 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	q = Y + l2
e:
	d = 0
	z = Fn4625(m, l1, l2, d, l3, 19617792, d, 2, d, d, p+8)
	a = m.M
	if z == d {
		e = d
		goto a
	}
	r = z
	s = q
m:
	if s != 0 {
		goto n
	}
	f = 0
	g = 1
b:
	O = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if O&1 != 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+8))))
	if ak&1 == 0 {
		goto p
	}
o:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, am, 16795957)
	a = m.M
	e = al
a:
	m.G0 = p + 16
	return e
l:
	if l1 == 0 {
		q = l2
		goto e
	}
	if 3 <= uint32(l2) {
		q = l2
		goto e
	}
	r = l1
	s = l2
	goto m
n:
	A = 1
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != A {
		goto q
	}
	if h != 0 {
		f = h
		g = A
		goto b
	}
q:
	Z = *(*int32)(unsafe.Add(a, uint32(r+4)))
	c = Fn509(m, Z)
	a = m.M
	if c == 0 {
		goto r
	}
	if c != 0 {
		goto s
	}
	Fn4503(m, 16937622, 714)
	a = m.M
f:
	I = -1
t:
	k = I
g:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	if k != -1 {
		f = h
		g = k
		goto b
	}
r:
	v = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if L == v {
		N = v
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = ai
u:
	if N != 0 {
		e = v
		goto a
	}
	f = h
	g = -1
	goto b
s:
	aa = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&1 == 0 {
		ac = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, ac, 16928100)
		a = m.M
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(i)) {
		ad = *(*int32)(unsafe.Add(a, uint32(c+12)))
		k = ad * (1 - i&3)
		goto g
	}
	B = 3
	C = int32(uint32(i) >> (uint(B) % 32))
	D = i & B
	E = C<<2 + c
	ae = *(*int32)(unsafe.Add(a, uint32(E+8)))
	t = ae
	u = E + 4
	F = C + -1
v:
	if 3 < uint32(t) {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	j = af | t<<30
	G = F + -1
	if 0 < G {
		t = j
		u = u + -4
		F = G
		goto v
	}
	if j < 0 {
		goto w
	}
	k = j * (1 - D)
	goto g
c:
	ag = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ag, 16800745)
	a = m.M
	goto f
w:
	if uint32(D) < 2 {
		goto c
	}
	H = -2147483648
	if j == H {
		I = H
		goto t
	}
	goto c
p:
	if O&10 != 0 {
		l = l0 + 24
		an = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
		ao = *(*int32)(unsafe.Add(a, uint32(l0+28)))
		ap = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		aq = Fn5797(m, ao, ap, f, g, 0)
		a = m.M
		ar = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = ar + -1
		e = aq
		goto a
	}
	w = 0
	P = l0 + 36
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	b = Fn774(m, as, w)
	a = m.M
	if b == 0 {
		e = w
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if x == 0 {
		Q = b
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if at == 0 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(x+20)))
	R = au
y:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	aw = Fn2171(m, R, l0+28, av, 67)
	a = m.M
	if aw <= -1 {
		U = w
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if y == 0 {
		S = b
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if ax == 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y+20)))
	T = ay
B:
	az = *(*int32)(unsafe.Add(a, uint32(b+260)))
	aA = Fn5797(m, T, az, f, g, 0)
	a = m.M
	U = aA
z:
	if b == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if n == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto d
	}
	Fn2323(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, _consts[16]))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	if aB != 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56]))) = 1
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57]))) = b
D:
	e = U
	goto a
i:
	R = Q
	goto y
x:
	Q = x + 16
	goto i
j:
	T = S
	goto B
A:
	S = y + 16
	goto j
k:
	goto D
C:
	Fn2582(m, b)
	a = m.M
	goto k
}
func Fn2662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, ae, v, w, g, x, h, i, y, z, A, j, B, af, C int32
	var k, l, n, ag, ah, D, ai, E, aj, ak, al, F, c, am, G, an int32
	var ao, H, e, I, J, ap, K, o, L, N, aq, O, f, P, Q, p int32
	var R, S, q, T, U, V, W, r, X, s, Y, Z, aa, t, ab, ac int32
	var u, ar, d int32
	_ = ap
	ad = m.G0
	b = ad - 16
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ae != 19646544 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if v != -1 {
		u = v
		goto b
	}
g:
	w = Fn2347(m, l1)
	a = m.M
	if w != -1 {
		u = w
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == 19634640 {
		goto h
	}
	x = 19634640
	h = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if h != 0 {
		goto i
	}
	i = g
j:
	if i != x {
		goto k
	}
	l = 1
f:
	if l == 0 {
		goto l
	}
h:
	n = 0
	ag = *(*int32)(unsafe.Add(a, _consts[13]))
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if D == n {
		E = n
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = ai
m:
	aj = Fn4470(m, E, ag)
	a = m.M
	if aj != 0 {
		goto n
	}
l:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	F = al + 88
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ak
	am = *(*int32)(unsafe.Add(a, uint32(c+4)))
	G = *(*int32)(unsafe.Add(a, _consts[13]))
	if am == G {
		goto o
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	H = ao + 88
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	if e == an {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	d = -1
a:
	m.G0 = b + 16
	return d
b:
	ar = Fn2663(m, l0, l1, u, b+12)
	a = m.M
	d = ar
	goto a
n:
	N = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	O = aq + 88
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	if f == N {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	R = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	S = p + R<<3
	if uint32(S) < uint32(p) {
		r = n
		goto p
	}
	q = p
	T = 0
q:
	U = *(*int32)(unsafe.Add(a, uint32(q+4)))
	V = (U^U<<16^89869747)*-650169129 ^ T
	W = q + 8
	if uint32(W) <= uint32(S) {
		q = W
		T = V
		goto q
	}
	r = V
p:
	X = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if (X+R)&1 != 0 {
		goto r
	}
	s = r ^ -444359339
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if (X-Y)&1 != 0 {
		goto t
	}
	Z = s
u:
	aa = 1927868237
	t = Z ^ (Y*aa + aa)
	ab = (int32(uint32(t)>>11)^int32(uint32(t)>>25)^t)*69069 + 907133923
	if ab == -1 {
		goto v
	}
	ac = ab
w:
	u = ac
	goto b
e:
	l = k
	goto f
i:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if A < 1 {
		k = z
		goto e
	}
	j = h + 16
	B = A
x:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if af == x {
		goto y
	}
	C = B + -1
	if C == 0 {
		k = z
		goto e
	}
	j = j + 4
	B = C
	goto x
z:
	k = 0
	goto e
k:
	y = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if y != 0 {
		i = y
		goto j
	}
	goto z
y:
	l = 1
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	ap = Fn4454(m, G, 17017394, b)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		d = -1
		goto a
	}
	o = -1
	L = K + o
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		d = o
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = o
	goto a
r:
	s = r
	goto s
t:
	Z = s ^ 1827548628
	goto u
v:
	ac = 590923713
	goto w
}
func Fn2668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, av, F, G, aw, ax, ay, H, az, b3, aA, I, J, aB, aC, K int32
	var L, aD, aE, aF, N, aG, b4, aH, O, P, aI, aJ, b5, b6, aK, aL int32
	var b7, Q, R, b8, b9, ca, n, aM, cb, cc, aN, aO, cd, aP, ce, cf int32
	var u, aQ, aR, cg, v, S, c, aS, aT, ch, T, aU, aV, aW, U, i int32
	var w, aX, V, W, aY, aZ, a0, X, a1, ci, a2, Y, Z, a3, a4, aa int32
	var ab, a5, a6, a7, ac, a8, cj, a9, ad, ae, ba, bb, ck, cl, bc, bd int32
	var cm, af, ag, cn, co, cp, o, be, cq, cr, bf, bg, cs, bh, ct, cu int32
	var x, bi, bj, cv, y, ah, d, bk, bl, cw, ai, bm, bn, bo, aj, g int32
	var cx, ak, al, cy, cz, cA, p, bp, cB, cC, bq, br, cD, bs, cE, cF int32
	var z, bt, bu, cG, A, am, e, bv, bw, cH, an, bx, by, bz, ao, j int32
	var bA, cI, cJ, cK, ap, aq, cL, cM, cN, q, bB, cO, cP, bC, bD, cQ int32
	var bE, cR, cS, B, bF, bG, cT, C, ar, f, bH, bI, cU, as, bJ, bK int32
	var bL, at, k, bM, cV, cW, au, cX, cY, cZ, c0, D, b, r, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, c1, bX, l, E, h, bY, bZ, b0 int32
	var b1, b2, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if t == 19634640 {
		goto m
	}
	if t == 19635216 {
		goto m
	}
	av = 19634640
	F = *(*int32)(unsafe.Add(a, uint32(t+172)))
	if F != 0 {
		goto L
	}
	G = t
M:
	if G != av {
		goto N
	}
	J = 1
t:
	if J != 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aC = 19635216
	K = *(*int32)(unsafe.Add(a, uint32(aB+172)))
	if K != 0 {
		goto O
	}
	L = aB
P:
	if L != aC {
		goto Q
	}
	P = 1
u:
	if P == 0 {
		return 19620436
	}
m:
	switch l2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	case 5:
		goto v
	default:
		s = 19620436
	}
f:
	return s
n:
	J = I
	goto t
L:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if ay < 1 {
		I = ax
		goto n
	}
	H = F + 16
	az = ay
W:
	b3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if b3 == av {
		goto X
	}
	aA = az + -1
	if aA == 0 {
		I = ax
		goto n
	}
	H = H + 4
	az = aA
	goto W
Y:
	I = 0
	goto n
N:
	aw = *(*int32)(unsafe.Add(a, uint32(G+128)))
	if aw != 0 {
		G = aw
		goto M
	}
	goto Y
X:
	J = 1
	goto t
o:
	P = O
	goto u
O:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if aF < 1 {
		O = aE
		goto o
	}
	N = K + 16
	aG = aF
Z:
	b4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if b4 == aC {
		goto aa
	}
	aH = aG + -1
	if aH == 0 {
		O = aE
		goto o
	}
	N = N + 4
	aG = aH
	goto Z
ab:
	O = 0
	goto o
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(L+128)))
	if aD != 0 {
		L = aD
		goto P
	}
	goto ab
aa:
	P = 1
	goto u
g:
	bY = Fn2345(m, h)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		goto w
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		goto w
	}
	Fn2323(m, h)
	a = m.M
w:
	b1 = 0
	if bY < b1 {
		s = b1
		goto f
	}
	if bY == 0 {
		goto ac
	}
	b2 = 19571624
ad:
	return b2
v:
	au = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if au == 19634640 {
		goto p
	}
	if au == 19635216 {
		goto p
	}
	cX = Fn2866(m, au, 19634640)
	a = m.M
	if cX != 0 {
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cZ = Fn2866(m, cY, 19635216)
	a = m.M
	if cZ == 0 {
		goto ae
	}
p:
	c0 = Fn2669(m, l1, l0)
	a = m.M
	E = c0
q:
	s = E
	goto f
V:
	bM = 12
	cV = *(*int32)(unsafe.Add(a, uint32(l0+bM)))
	cW = *(*int32)(unsafe.Add(a, uint32(l1+bM)))
	if cW < cV {
		goto v
	}
	return 19571624
R:
	bA = 12
	cI = *(*int32)(unsafe.Add(a, uint32(l0+bA)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l1+bA)))
	if cI < cJ {
		goto af
	}
	return 19571624
S:
	cx = m.G0
	ak = cx - 16
	m.G0 = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if al == 19634640 {
		goto h
	}
	if al == 19635216 {
		goto h
	}
	cy = Fn2866(m, al, 19634640)
	a = m.M
	if cy != 0 {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cA = Fn2866(m, cz, 19635216)
	a = m.M
	if cA != 0 {
		goto h
	}
	p = Fn2705(m, l0, l1)
	a = m.M
	if p != 0 {
		goto ag
	}
	j = 0
b:
	m.G0 = ak + 16
	return j
U:
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if w == 19634640 {
		goto i
	}
	if w == 19635216 {
		goto i
	}
	aX = 19634640
	V = *(*int32)(unsafe.Add(a, uint32(w+172)))
	if V != 0 {
		goto ah
	}
	W = w
ai:
	if W != aX {
		goto aj
	}
	Z = 1
x:
	if Z != 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a4 = 19635216
	aa = *(*int32)(unsafe.Add(a, uint32(a3+172)))
	if aa != 0 {
		goto ak
	}
	ab = a3
al:
	if ab != a4 {
		goto am
	}
	ae = 1
y:
	if ae != 0 {
		goto i
	}
	h = 19620436
	goto g
T:
	aI = 19571624
	aJ = 12
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+aJ)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1+aJ)))
	if b5 != b6 {
		s = aI
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aK == -1 {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if aL == -1 {
		goto z
	}
	if aK != aL {
		s = aI
		goto f
	}
z:
	b7 = m.G0
	Q = b7 - 16
	m.G0 = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if R == 19634640 {
		goto j
	}
	if R == 19635216 {
		goto j
	}
	b8 = Fn2866(m, R, 19634640)
	a = m.M
	if b8 != 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ca = Fn2866(m, b9, 19635216)
	a = m.M
	if ca != 0 {
		goto j
	}
	n = Fn2705(m, l0, l1)
	a = m.M
	if n != 0 {
		goto an
	}
	i = 0
c:
	m.G0 = Q + 16
	return i
j:
	aP = 12
	ce = *(*int32)(unsafe.Add(a, uint32(l0+aP)))
	cf = *(*int32)(unsafe.Add(a, uint32(l1+aP)))
	if ce <= cf {
		goto ao
	}
	i = 19571624
	goto c
an:
	aM = 12
	cb = *(*int32)(unsafe.Add(a, uint32(n+aM)))
	cc = *(*int32)(unsafe.Add(a, uint32(l0+aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto A
	}
	Fn2323(m, n)
	a = m.M
A:
	cd = Fn629(m, base.B2i32(cb == cc))
	a = m.M
	i = cd
	goto c
ao:
	u = 0
	aQ = 0
ap:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if u <= aR {
		goto aq
	}
	i = 19571608
	goto c
ar:
	i = U
	goto c
aq:
	cg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	v = cg + u<<3
	S = u
as:
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	if c == 0 {
		goto at
	}
	if c != 19635428 {
		goto au
	}
at:
	aS = S + 1
	if aS <= aR {
		v = v + 8
		S = aS
		goto as
	}
	i = 19571608
	goto c
au:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
av:
	ch = *(*int32)(unsafe.Add(a, uint32(v+4)))
	T = Fn2663(m, l1, c, ch, Q+12)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto B
	}
	Fn2323(m, c)
	a = m.M
B:
	if T != 0 {
		goto aw
	}
	aW = 19571624
ax:
	if -1 < T {
		goto ay
	}
	U = 0
az:
	if 0 < T {
		u = S + 1
		aQ = U
		goto ap
	}
	goto ar
aw:
	aW = aQ
	goto ax
ay:
	U = aW
	goto az
i:
	ba = 19571624
	bb = 12
	ck = *(*int32)(unsafe.Add(a, uint32(l0+bb)))
	cl = *(*int32)(unsafe.Add(a, uint32(l1+bb)))
	if ck != cl {
		h = ba
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bc == -1 {
		goto C
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if bd == -1 {
		goto C
	}
	if bc != bd {
		h = ba
		goto g
	}
C:
	cm = m.G0
	af = cm - 16
	m.G0 = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ag == 19634640 {
		goto k
	}
	if ag == 19635216 {
		goto k
	}
	cn = Fn2866(m, ag, 19634640)
	a = m.M
	if cn != 0 {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cp = Fn2866(m, co, 19635216)
	a = m.M
	if cp != 0 {
		goto k
	}
	o = Fn2705(m, l0, l1)
	a = m.M
	if o != 0 {
		goto aA
	}
	g = 0
d:
	m.G0 = af + 16
	if g != 0 {
		h = g
		goto g
	}
	return 0
r:
	Z = Y
	goto x
ah:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if a0 < 1 {
		Y = aZ
		goto r
	}
	X = V + 16
	a1 = a0
aB:
	ci = *(*int32)(unsafe.Add(a, uint32(X)))
	if ci == aX {
		goto aC
	}
	a2 = a1 + -1
	if a2 == 0 {
		Y = aZ
		goto r
	}
	X = X + 4
	a1 = a2
	goto aB
aD:
	Y = 0
	goto r
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(W+128)))
	if aY != 0 {
		W = aY
		goto ai
	}
	goto aD
aC:
	Z = 1
	goto x
s:
	ae = ad
	goto y
ak:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if a7 < 1 {
		ad = a6
		goto s
	}
	ac = aa + 16
	a8 = a7
aE:
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cj == a4 {
		goto aF
	}
	a9 = a8 + -1
	if a9 == 0 {
		ad = a6
		goto s
	}
	ac = ac + 4
	a8 = a9
	goto aE
aG:
	ad = 0
	goto s
am:
	a5 = *(*int32)(unsafe.Add(a, uint32(ab+128)))
	if a5 != 0 {
		ab = a5
		goto al
	}
	goto aG
aF:
	ae = 1
	goto y
k:
	bh = 12
	ct = *(*int32)(unsafe.Add(a, uint32(l0+bh)))
	cu = *(*int32)(unsafe.Add(a, uint32(l1+bh)))
	if ct <= cu {
		goto aH
	}
	g = 19571624
	goto d
aA:
	be = 12
	cq = *(*int32)(unsafe.Add(a, uint32(o+be)))
	cr = *(*int32)(unsafe.Add(a, uint32(l0+be)))
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		goto D
	}
	Fn2323(m, o)
	a = m.M
D:
	cs = Fn629(m, base.B2i32(cq == cr))
	a = m.M
	g = cs
	goto d
aH:
	x = 0
	bi = 0
aI:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if x <= bj {
		goto aJ
	}
	g = 19571608
	goto d
aK:
	g = aj
	goto d
aJ:
	cv = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	y = cv + x<<3
	ah = x
aL:
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	if d == 0 {
		goto aM
	}
	if d != 19635428 {
		goto aN
	}
aM:
	bk = ah + 1
	if bk <= bj {
		y = y + 8
		ah = bk
		goto aL
	}
	g = 19571608
	goto d
aN:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bl + 1
aO:
	cw = *(*int32)(unsafe.Add(a, uint32(y+4)))
	ai = Fn2663(m, l1, d, cw, af+12)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto E
	}
	Fn2323(m, d)
	a = m.M
E:
	if ai != 0 {
		goto aP
	}
	bo = 19571624
aQ:
	if -1 < ai {
		goto aR
	}
	aj = 0
aS:
	if 0 < ai {
		x = ah + 1
		bi = aj
		goto aI
	}
	goto aK
aP:
	bo = bi
	goto aQ
aR:
	aj = bo
	goto aS
h:
	bs = 12
	cE = *(*int32)(unsafe.Add(a, uint32(l0+bs)))
	cF = *(*int32)(unsafe.Add(a, uint32(l1+bs)))
	if cE <= cF {
		goto aT
	}
	j = 19571624
	goto b
ag:
	bp = 12
	cB = *(*int32)(unsafe.Add(a, uint32(p+bp)))
	cC = *(*int32)(unsafe.Add(a, uint32(l0+bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto F
	}
	Fn2323(m, p)
	a = m.M
F:
	cD = Fn629(m, base.B2i32(cB == cC))
	a = m.M
	j = cD
	goto b
aT:
	z = 0
	bt = 0
aU:
	bu = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if z <= bu {
		goto aV
	}
	j = 19571608
	goto b
aW:
	j = ao
	goto b
aV:
	cG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	A = cG + z<<3
	am = z
aX:
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	if e == 0 {
		goto aY
	}
	if e != 19635428 {
		goto aZ
	}
aY:
	bv = am + 1
	if bv <= bu {
		A = A + 8
		am = bv
		goto aX
	}
	j = 19571608
	goto b
aZ:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bw + 1
a0:
	cH = *(*int32)(unsafe.Add(a, uint32(A+4)))
	an = Fn2663(m, l1, e, cH, ak+12)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	if by != 0 {
		goto G
	}
	Fn2323(m, e)
	a = m.M
G:
	if an != 0 {
		goto a1
	}
	bz = 19571624
a2:
	if -1 < an {
		goto a3
	}
	ao = 0
a4:
	if 0 < an {
		z = am + 1
		bt = ao
		goto aU
	}
	goto aW
a1:
	bz = bt
	goto a2
a3:
	ao = bz
	goto a4
af:
	cK = m.G0
	ap = cK - 16
	m.G0 = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aq == 19634640 {
		goto l
	}
	if aq == 19635216 {
		goto l
	}
	cL = Fn2866(m, aq, 19634640)
	a = m.M
	if cL != 0 {
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cN = Fn2866(m, cM, 19635216)
	a = m.M
	if cN != 0 {
		goto l
	}
	q = Fn2705(m, l0, l1)
	a = m.M
	if q != 0 {
		goto a5
	}
	k = 0
e:
	m.G0 = ap + 16
	return k
l:
	bE = 12
	cR = *(*int32)(unsafe.Add(a, uint32(l0+bE)))
	cS = *(*int32)(unsafe.Add(a, uint32(l1+bE)))
	if cR <= cS {
		goto a6
	}
	k = 19571624
	goto e
a5:
	bB = 12
	cO = *(*int32)(unsafe.Add(a, uint32(q+bB)))
	cP = *(*int32)(unsafe.Add(a, uint32(l0+bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto H
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto H
	}
	Fn2323(m, q)
	a = m.M
H:
	cQ = Fn629(m, base.B2i32(cO == cP))
	a = m.M
	k = cQ
	goto e
a6:
	B = 0
	bF = 0
a7:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if B <= bG {
		goto a8
	}
	k = 19571608
	goto e
a9:
	k = at
	goto e
a8:
	cT = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	C = cT + B<<3
	ar = B
ba:
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	if f == 0 {
		goto bb
	}
	if f != 19635428 {
		goto bc
	}
bb:
	bH = ar + 1
	if bH <= bG {
		C = C + 8
		ar = bH
		goto ba
	}
	k = 19571608
	goto e
bc:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bI + 1
bd:
	cU = *(*int32)(unsafe.Add(a, uint32(C+4)))
	as = Fn2663(m, l1, f, cU, ap+12)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		goto I
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if bK != 0 {
		goto I
	}
	Fn2323(m, f)
	a = m.M
I:
	if as != 0 {
		goto be
	}
	bL = 19571624
bf:
	if -1 < as {
		goto bg
	}
	at = 0
bh:
	if 0 < as {
		B = ar + 1
		bF = at
		goto a7
	}
	goto a9
be:
	bL = bF
	goto bf
bg:
	at = bL
	goto bh
ae:
	D = 0
	b = Fn591(m, l1)
	a = m.M
	if b == D {
		l = D
		goto a
	}
bi:
	r = Fn592(m, b)
	a = m.M
	if r == 0 {
		goto bj
	}
	bN = Fn2723(m, l0, r)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bP
	if bP != 0 {
		goto J
	}
	Fn2323(m, r)
	a = m.M
J:
	if -1 < bN {
		goto bk
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bQ {
		l = D
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	if bR != 0 {
		l = D
		goto a
	}
	Fn2323(m, b)
	a = m.M
	E = 0
	goto q
a:
	E = l
	goto q
bj:
	bV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bV {
		goto K
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bW
	if bW != 0 {
		goto K
	}
	Fn2323(m, b)
	a = m.M
K:
	c1 = Fn4469(m)
	a = m.M
	if c1 != 0 {
		goto bl
	}
	bX = 19571608
bm:
	l = bX
	goto a
bn:
	bS = 19571624
	bT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bT {
		l = bS
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	if bU != 0 {
		l = bS
		goto a
	}
	Fn2323(m, b)
	a = m.M
	E = 19571624
	goto q
bk:
	if bN != 0 {
		goto bi
	}
	goto bn
bl:
	bX = 0
	goto bm
ac:
	b2 = 19571608
	goto ad
}
func Fn2676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, h, z, al, am, an, ao, o, p, A, ap, f, i, q, B, C int32
	var D, E, aq, ar, F, G, as, at, H, r, s, au, d, av, I, j int32
	var aw, ax, b, J, t, ay, K, az, aA, aB, L, aC, aD, aE, k, N int32
	var O, P, Q, R, S, T, u, U, aF, V, aG, l, v, W, X, Y int32
	var Z, aH, aI, aa, ab, aJ, aK, ac, w, x, aL, e, aM, ad, n, aN int32
	var aO, c, aP, ae, af, ag, ah, y, ai, aQ, aj, aR, g int32
	_ = ao
	if l3 == 0 {
		goto g
	}
	ak = m.G0
	h = ak - 16
	m.G0 = h
	z = 1
	if l3 == 0 {
		o = z
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if al == 0 {
		o = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 16794619
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[13]))
	ao = Fn4454(m, an, 16804549, h)
	a = m.M
	o = am
d:
	m.G0 = h + 16
	if o == 0 {
		return 0
	}
g:
	p = l2 & 2147483647
	if uint32(p) < 2 {
		goto h
	}
	A = 0
	ap = Fn4626(m, 16794619, p, A, 1)
	a = m.M
	if ap != 0 {
		goto e
	}
	g = A
a:
	return g
i:
	l = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	W = 1
	X = int32(uint32(v)>>14)&W + base.B2i32(v&24 != l)
	Y = 3
	Z = X << (uint(Y) % 32)
	aH = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aa = (aH + aI*W + Y) & -4
	if v&4 == l {
		w = aa
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	aK = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	ac = aJ + aK
	w = aa + ac<<2 + (ac+3)&-4 + 4
j:
	x = Fn2589(m, w+Z)
	a = m.M
	if x != 0 {
		goto k
	}
	aL = Fn4493(m)
	a = m.M
	c = aL
l:
	if c == 0 {
		g = l
		goto a
	}
	aP = 0
	ae = *(*int32)(unsafe.Add(a, _consts[16]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+3836)))
	ag = af + 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	y = c + -8
	*(*int32)(unsafe.Add(a, uint32(ah))) = y
	ai = c + -4
	aQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah | aQ&3
	*(*int32)(unsafe.Add(a, uint32(c+96))) = aP
	*(*int64)(unsafe.Add(a, uint32(c+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 0
	aj = ae + 3824
	aR = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	g = c
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	B = 1
	C = int32(uint32(q)>>14)&B + base.B2i32(q&24 != i)
	D = 3
	E = C << (uint(D) % 32)
	aq = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	F = (aq + ar*B + D) & -4
	if q&4 == i {
		r = F
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	as = *(*int32)(unsafe.Add(a, uint32(G+16)))
	at = *(*int32)(unsafe.Add(a, uint32(G+12)))
	H = as + at
	r = F + H<<2 + (H+3)&-4 + 4
m:
	s = Fn2589(m, r+E)
	a = m.M
	if s != 0 {
		goto n
	}
	au = Fn4493(m)
	a = m.M
	b = au
o:
	if b == 0 {
		g = i
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = J
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	if f == J {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if t == 19634640 {
		goto b
	}
	if t == 19635216 {
		goto b
	}
	ay = Fn2866(m, t, 19634640)
	a = m.M
	if ay != 0 {
		goto b
	}
	K = f + 4
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	aA = Fn2866(m, az, 19635216)
	a = m.M
	if aA == 0 {
		goto p
	}
b:
	aB = Fn2697(m, b, f)
	a = m.M
	k = aB
c:
	if k == 0 {
		goto f
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		g = N
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		g = N
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
h:
	if p == 0 {
		goto i
	}
	goto e
n:
	if C == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
q:
	d = s + E
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if av&64 == 0 {
		goto r
	}
	Fn4586(m, d)
	a = m.M
r:
	I = r + -8
	if I == 0 {
		goto s
	}
	base.MemoryFill(m, d+8, int32(0), I)
s:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aw != 0 {
		goto t
	}
	if 1073741823 < j {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
u:
	Fn2386(m, d)
	a = m.M
v:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if ax&4 == 0 {
		goto w
	}
	Fn2054(m, d, l0)
	a = m.M
w:
	b = d
	goto o
t:
	if 1073741823 < j {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
x:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = i
	goto v
f:
	Q = *(*int32)(unsafe.Add(a, _consts[16]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+3836)))
	S = R + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	u = b + -8
	*(*int32)(unsafe.Add(a, uint32(T))) = u
	U = b + -4
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T | aF&3
	V = Q + 3824
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = u
	return b
p:
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 19611248 {
		aC = Fn2698(m, b, f)
		a = m.M
		k = aC
		goto c
	}
	if L == 19614240 {
		aD = Fn2698(m, b, f)
		a = m.M
		k = aD
		goto c
	}
	aE = Fn2699(m, b, f)
	a = m.M
	k = aE
	goto c
k:
	if X == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
y:
	e = x + Z
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aM&64 == 0 {
		goto z
	}
	Fn4586(m, e)
	a = m.M
z:
	ad = w + -8
	if ad == 0 {
		goto A
	}
	base.MemoryFill(m, e+8, int32(0), ad)
A:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = l0
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aN != 0 {
		goto B
	}
	if 1073741823 < n {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
C:
	Fn2386(m, e)
	a = m.M
D:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if aO&4 == 0 {
		goto E
	}
	Fn2054(m, e, l0)
	a = m.M
E:
	c = e
	goto l
B:
	if 1073741823 < n {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
F:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l
	goto D
}
func Fn2682(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, s, k, t, u, v, w, Z, aa, x, y, ab, ac, z, l, n int32
	var ad, c, ae, A, h, af, ag, b, B, o, ah, C, ai, aj, ak, D int32
	var al, am, an, i, E, F, G, H, I, J, K, L, d, e, ao, N int32
	var ap, aq, O, P, Q, p, R, ar, q, r, f, S, as, at, au, T int32
	var U, av, V, W, X, aw, ax, ay, Y, az, aA, j int32
	g = 0
	s = 19635216
	k = *(*int32)(unsafe.Add(a, _consts[58]))
	t = 1
	u = int32(uint32(k)>>14)&t + base.B2i32(k&24 != g)
	v = 3
	w = u << (uint(v) % 32)
	Z = *(*int32)(unsafe.Add(a, _consts[59]))
	aa = *(*int32)(unsafe.Add(a, _consts[60]))
	x = (Z + aa*t + v) & -4
	if k&4 == g {
		l = x
		goto g
	}
	y = *(*int32)(unsafe.Add(a, _consts[61]))
	ab = *(*int32)(unsafe.Add(a, uint32(y+16)))
	ac = *(*int32)(unsafe.Add(a, uint32(y+12)))
	z = ab + ac
	l = x + z<<2 + (z+3)&-4 + 4
g:
	n = Fn2589(m, l+w)
	a = m.M
	if n != 0 {
		goto h
	}
	ad = Fn4493(m)
	a = m.M
	b = ad
i:
	if b == 0 {
		j = g
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = B
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	if l0 == B {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if o == 19634640 {
		goto b
	}
	if o == 19635216 {
		goto b
	}
	ah = Fn2866(m, o, 19634640)
	a = m.M
	if ah != 0 {
		goto b
	}
	C = l0 + 4
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	aj = Fn2866(m, ai, 19635216)
	a = m.M
	if aj == 0 {
		goto j
	}
b:
	ak = Fn2697(m, b, l0)
	a = m.M
	i = ak
c:
	if i == 0 {
		goto f
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		j = E
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		j = E
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return j
h:
	if u == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
k:
	c = n + w
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if ae&64 == 0 {
		goto l
	}
	Fn4586(m, c)
	a = m.M
l:
	A = l + -8
	if A == 0 {
		goto m
	}
	base.MemoryFill(m, c+8, int32(0), A)
m:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = s
	h = *(*int32)(unsafe.Add(a, _consts[63]))
	af = *(*int32)(unsafe.Add(a, _consts[60]))
	if af != 0 {
		goto n
	}
	if 1073741823 < h {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = h + 1
o:
	Fn2386(m, c)
	a = m.M
p:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if ag&4 == 0 {
		goto q
	}
	Fn2054(m, c, s)
	a = m.M
q:
	b = c
	goto i
n:
	if 1073741823 < h {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = h + 1
r:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g
	goto p
f:
	H = *(*int32)(unsafe.Add(a, _consts[16]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = 4
	K = I + J
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	d = b + -8
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	e = b + -4
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L | ao&3
	N = H + 3824
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	aq = *(*int32)(unsafe.Add(a, uint32(b+J)))
	if aq != 19635216 {
		goto d
	}
	O = 0
	P = b + 16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q < O {
		goto e
	}
	p = O
	R = Q
s:
	ar = *(*int32)(unsafe.Add(a, uint32(b+20)))
	q = p
	r = ar + p<<3
t:
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	if f == 0 {
		goto u
	}
	if f != 19635428 {
		goto v
	}
u:
	S = q + 1
	if S <= R {
		q = S
		r = r + 8
		goto t
	}
e:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	V = av & -4
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	X = W + 4
	aw = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aw&3 | V
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[16]))
	Y = ay + 3824
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + -1
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aA & 1
d:
	j = b
	goto a
j:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 19611248 {
		al = Fn2698(m, b, l0)
		a = m.M
		i = al
		goto c
	}
	if D == 19614240 {
		am = Fn2698(m, b, l0)
		a = m.M
		i = am
		goto c
	}
	an = Fn2699(m, b, l0)
	a = m.M
	i = an
	goto c
v:
	as = Fn4585(m, f)
	a = m.M
	if as == 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if at != 19637168 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	if au != 0 {
		goto d
	}
w:
	T = q + 1
	U = *(*int32)(unsafe.Add(a, uint32(P)))
	if T <= U {
		p = T
		R = U
		goto s
	}
	goto e
	goto e
}
func Fn2718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, I, k, d, l, n, o, f, p, J, g, e, b, q, r, s int32
	var t, h, u, i, K, v, w, x, y, z, A, L, B, C, D, E int32
	var F, G, H, c int32
	j = 0
	I = m.G0
	k = 16
	d = I - k
	m.G0 = d
	l = l1 + k
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n < j {
		c = j
		goto a
	}
	o = l0 + 12
	f = 0
	p = n
f:
	J = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	g = f
	e = J + f<<3
g:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		goto h
	}
	if b != 19635428 {
		goto i
	}
h:
	q = g + 1
	if q <= p {
		g = q
		e = e + 8
		goto g
	}
	c = 0
a:
	m.G0 = d + 16
	return c
j:
	c = 0
	goto a
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
k:
	s = *(*int32)(unsafe.Add(a, uint32(e+4)))
	t = Fn2663(m, l0, b, s, d+12)
	a = m.M
	if t < 0 {
		goto l
	}
	if t == 0 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = -1
	*(*int32)(unsafe.Add(a, uint32(h+4))) = u
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 19635428
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = K + u
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		goto b
	}
	Fn2323(m, i)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	G = g + 1
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if G <= H {
		f = G
		p = H
		goto f
	}
	goto j
c:
	c = -1
	goto a
e:
	Fn2323(m, b)
	a = m.M
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
n:
	L = Fn2657(m, l0, b, s)
	a = m.M
	if L == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto c
	}
	C = -1
	D = B + C
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = C
		goto a
	}
	goto e
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto c
	}
	y = -1
	z = x + y
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z == 0 {
		goto e
	}
	c = y
	goto a
}
func Fn2854(m *base.Module, l0 int32) {
	a := m.M
	var C, b, D, E, F, G, l, d, n, o, H, p, q, e, f, I int32
	var J, c, g, r, s, t, K, u, L, N, h, i, j, v, O, P int32
	var w, k, x, y, z, A, Q, R, B, S int32
	C = m.G0
	b = C - 16
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if D == 0 {
	} else {
		E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
		if E&2 == 0 {
			q = l0 + 180
		} else {
			F = *(*int32)(unsafe.Add(a, _consts[16]))
			G = *(*int32)(unsafe.Add(a, uint32(l0+180)))
			l = G + -1
			d = F + l*28
			n = d + 91548
			if 10 < uint32(l) {
				o = n
			} else {
				o = d + 97240
			}
			H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
			if H == l0 {
				p = n
			} else {
				p = o
			}
			q = p + 20
		}
		e = *(*int32)(unsafe.Add(a, uint32(q)))
		if e == 0 {
		} else {
			f = 0
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
			I = Fn1938(m, e, b+12, f, b+8, f)
			a = m.M
			if I == 0 {
			} else {
				for {
					J = *(*int32)(unsafe.Add(a, uint32(b)+8))
					c = *(*int32)(unsafe.Add(a, uint32(J+8)))
					if c == 19619644 {
					} else {
						g = *(*int32)(unsafe.Add(a, uint32(c)))
						if g < 1 {
						} else {
							if 1073741823 < uint32(g) {
							} else {
								*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
							}
							Fn2854(m, c)
							a = m.M
							r = *(*int32)(unsafe.Add(a, uint32(c)))
							if 1073741823 < r {
							} else {
								s = r + -1
								*(*int32)(unsafe.Add(a, uint32(c))) = s
								if s != 0 {
								} else {
									Fn2323(m, c)
									a = m.M
								}
							}
						}
					}
					t = 0
					K = Fn1938(m, e, b+12, t, b+8, t)
					a = m.M
					if K != 0 {
						continue
					}
					break
					break
				}
			}
		}
		u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+204))))
		if u == 0 {
		} else {
			L = 0
			N = *(*int32)(unsafe.Add(a, _consts[16]))
			h = N + 5692
			i = L
			j = u
			for {
				if j&1 == 0 {
				} else {
					v = *(*int32)(unsafe.Add(a, uint32(h)))
					if v == 0 {
					} else {
						O = m.T0[v].(func(*base.Module, int32) int32)(m, l0)
						a = m.M
						if -1 < O {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
							*(*int32)(unsafe.Add(a, uint32(b))) = i
							P = m.G0
							w = 16
							k = P - w
							m.G0 = k
							*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
							Fn4472(m, 16960343, b, 0)
							a = m.M
							m.G0 = k + w
						}
					}
				}
				x = 1
				y = int32(uint32(j) >> (uint(x) % 32))
				if y != 0 {
					h = h + 4
					i = i + x
					j = y
					continue
				}
				break
				break
			}
		}
		z = l0 + 192
		A = *(*int32)(unsafe.Add(a, uint32(z)))
		if A == 0 {
		} else {
			Q = 0
			R = *(*int32)(unsafe.Add(a, _consts[16]))
			*(*int32)(unsafe.Add(a, uint32(R+A&4095<<2)+uint32(_consts[65]))) = Q
		}
		B = 0
		*(*int32)(unsafe.Add(a, uint32(z))) = B
		S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
		if S&2 == B {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0+460))) = 0
		}
	}
	m.G0 = b + 16
	return
}
func Fn2936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, h, e, P, Q, R, j, v, S, T, w, U, o, V, W, p int32
	var x, k, y, z, i, A, B, f, g, X, d, l, Y, q, C, Z int32
	var aa, ab, D, E, r, F, ac, ad, b, n, s, t, G, H, u, I int32
	var ae, J, K, af, L, N, c int32
	_, _, _, _ = Z, aa, ac, ad
	O = m.G0
	h = O - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 != 19638356 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch P + -1 {
	case 0:
		goto h
	default:
	case 2:
		goto f
	}
i:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, T, 16804680)
	a = m.M
	c = S
a:
	m.G0 = h + 16
	return c
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0+156)))
	if w != 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	o = 0
	V = *(*int32)(unsafe.Add(a, _consts[13]))
	W = m.G0
	p = W - 16
	m.G0 = p
	x = e + 88
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = h
	if k == o {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto d
	}
	Fn2323(m, k)
	a = m.M
d:
	i = Fn3324(m, 16821320, h)
	a = m.M
	if i == 0 {
		goto e
	}
	Fn4458(m, e, V, i)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		goto e
	}
	Fn2323(m, i)
	a = m.M
e:
	m.G0 = p + 16
	c = o
	goto a
h:
	if l2 == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if Q != 0 {
		goto i
	}
k:
	R = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	j = *(*int32)(unsafe.Add(a, uint32(R+4)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
	c = j
	goto a
j:
	f = 0
	g = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	X = m.G0
	d = X - 64
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if g != 0 {
		goto l
	}
	if l == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if Y != 0 {
		b = 0
		goto b
	}
m:
	q = 0
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	if l0 == q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	Z = Fn4459(m, e, C, 16854222, d+16)
	a = m.M
	b = q
b:
	m.G0 = d + 64
	if b == 0 {
		c = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if n == l0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if s != 0 {
		goto o
	}
	t = n
p:
	if t == l0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(t+128)))
	if G != 0 {
		t = G
		goto p
	}
	if l0 == 19638760 {
		goto c
	}
	c = b
	goto a
l:
	if l == 0 {
		b = g
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ab == 0 {
		b = g
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto g
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto g
	}
	Fn2323(m, g)
	a = m.M
g:
	r = 0
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	if l0 == r {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l0
	ac = Fn4489(m, e, F, 16794399, d+48)
	a = m.M
	b = r
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	aa = Fn4459(m, e, C, 16854176, d)
	a = m.M
	b = q
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	ad = Fn4489(m, e, F, 16794356, d+32)
	a = m.M
	b = r
	goto b
c:
	K = *(*int32)(unsafe.Add(a, uint32(n+148)))
	if K != 0 {
		goto r
	}
	c = b
	goto a
o:
	H = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if !(1 <= H) {
		c = b
		goto a
	}
	u = s + 16
	I = H
s:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == l0 {
		goto c
	}
	J = I + -1
	if J != 0 {
		u = u + 4
		I = J
		goto s
	}
	c = b
	goto a
r:
	af = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, b, l1, l2)
	a = m.M
	if !(af <= -1) {
		c = b
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		c = f
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		c = f
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = f
	goto a
}
func Fn3005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, b, L, N, O, P, Q, R, S, g, r, T, s, k, U, V int32
	var t, W, u, X, Y, Z, aa, c, ab, h, ac, i, ad, v, j, ae int32
	var l, e, w, x, y, z, n, A, B, C, o, D, E, af, f, F int32
	var ag, ah, p, G, q, H, I, J, d int32
	_, _, _ = O, S, aa
	K = m.G0
	b = K - 64
	m.G0 = b
	if l1 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16943086
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	O = Fn4454(m, N, 17026985, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 64
	return d
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if P&1 != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16943086
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
		R = *(*int32)(unsafe.Add(a, _consts[13]))
		S = Fn4454(m, R, 17027074, b+48)
		a = m.M
		d = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16943086
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	g = -1
	r = b + 32
	T = m.G0
	s = 16
	k = T - s
	m.G0 = k
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	V = Fn5582(m, U, 16941618, 16963158, r)
	a = m.M
	m.G0 = k + s
	if V < 0 {
		d = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if W&16 == 0 {
		u = 12
		X = *(*int32)(unsafe.Add(a, uint32(t+u)))
		Y = *(*int32)(unsafe.Add(a, uint32(l0+u)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
		Z = *(*int32)(unsafe.Add(a, _consts[13]))
		aa = Fn4454(m, Z, 17026332, b+16)
		a = m.M
		d = g
		goto a
	}
	c = Fn3380(m, l1, b+60)
	a = m.M
	if c == 0 {
		d = g
		goto a
	}
	if c&3 == 0 {
		e = c
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab != 0 {
		goto e
	}
	F = c - c
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F != ag {
		ah = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, ah, 16808405)
		a = m.M
		d = g
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = c
	G = l0 + 432
	q = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < H {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = H + 1
g:
	*(*int32)(unsafe.Add(a, uint32(G))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		d = p
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = J
	if J != 0 {
		d = p
		goto a
	}
	Fn2323(m, q)
	a = m.M
	d = p
	goto a
c:
	F = f - c
	goto f
b:
	w = e + -5
	x = e + -4
h:
	y = 4
	z = w + y
	n = x + y
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = n
		goto h
	}
	C = z
	o = n
i:
	D = 1
	E = C + D
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if af != 0 {
		C = E
		o = o + D
		goto i
	}
	f = E
	goto c
e:
	h = c + 1
	if h&3 == 0 {
		e = h
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ac == 0 {
		f = h
		goto c
	}
	i = c + 2
	if i&3 == 0 {
		e = i
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ad == 0 {
		f = i
		goto c
	}
	v = 3
	j = c + v
	if j&v == 0 {
		e = j
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ae == 0 {
		f = j
		goto c
	}
	l = c + 4
	if l&3 != 0 {
		f = l
		goto c
	}
	e = l
	goto b
}
func Fn3025(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, g, A, h, B, o, C, c, d, aa, ab, k, D, s, ac int32
	var ad, ae, af, ag, i, ah, ai, aj, ak, t, E, F, G, H, p, I int32
	var e, f, al, am, l, J, u, an, ao, ap, aq, ar, j, as, at, au int32
	var av, v, K, L, N, aw, n, ax, O, q, ay, P, Q, w, r, az int32
	var x, R, y, S, aA, T, z, U, V, W, X, aB, aC, aD, Y, aE int32
	_, _ = af, aq
	Z = m.G0
	b = Z - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 19638356 {
		goto p
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	h = 19716844
	B = 12
	o = b + B
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	c = *(*int32)(unsafe.Add(a, uint32(g+192)))
	d = C + (c^2464605)&4095*B
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	if aa != c {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	if ab != h {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	if k != 0 {
		goto q
	}
	s = 1
i:
	*(*int32)(unsafe.Add(a, uint32(o))) = s
j:
	H = 19638356
	p = b + 8
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	e = *(*int32)(unsafe.Add(a, _consts[69]))
	f = I + (e^2464605)&4095*12
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	if al != e {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	if am != h {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	if l != 0 {
		goto r
	}
	u = 1
l:
	*(*int32)(unsafe.Add(a, uint32(p))) = u
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n&1 != 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	O = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto n
	}
	Fn2323(m, n)
	a = m.M
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q&1 != 0 {
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	P = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	if P != 0 {
		goto o
	}
	Fn2323(m, q)
	a = m.M
o:
	if 1 < uint32(n^aw) {
		goto a
	}
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if Q < 1 {
		goto d
	}
	w = 0
s:
	r = *(*int32)(unsafe.Add(a, uint32(l1+16+w<<2)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(r+206))))
	if 29999 < uint32(az) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if x == 0 {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if R < 1 {
		goto a
	}
	y = x + 16
	S = R
u:
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if aA == r {
		goto e
	}
	T = S + -1
	if T == 0 {
		goto a
	}
	y = y + 4
	S = T
	goto u
d:
	m.G0 = b + 16
	return
a:
	W = l0 + 192
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == 0 {
		goto v
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(aC+X&4095<<2)+uint32(_consts[65]))) = aB
v:
	aD = 30000
	*(*uint16)(unsafe.Add(a, uint32(l0+206))) = uint16(aD)
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = Y
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aE&2 == Y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+460))) = 0
	goto d
h:
	if c != 0 {
		i = c
		goto f
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(g+206))))
	if 999 < uint32(ac) {
		i = c
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, _consts[70]))
	if ad != 19646544 {
		i = c
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, _consts[71]))
	if 100 < ae {
		i = c
		goto f
	}
	af = Fn2851(m, C, g)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(g+192)))
	i = ag
f:
	ah = Fn2871(m, g, h, o)
	a = m.M
	if -1 < ah {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto j
q:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(D < 1073741824) {
		s = k | 1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	s = k
	goto i
w:
	if i == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[70]))
	if ai != 19646544 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[71]))
	if 100 < aj {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68]))) = ak & -2
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	E = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = E + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))) = h
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = G
	if G != 0 {
		goto b
	}
	Fn2323(m, t)
	a = m.M
b:
	goto j
k:
	if e != 0 {
		j = e
		goto g
	}
	an = int32(*(*uint16)(unsafe.Add(a, _consts[73])))
	if 999 < uint32(an) {
		j = e
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, _consts[70]))
	if ao != 19646544 {
		j = e
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, _consts[71]))
	if 100 < ap {
		j = e
		goto g
	}
	aq = Fn2851(m, I, H)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[69]))
	j = ar
g:
	as = Fn2871(m, H, h, p)
	a = m.M
	if -1 < as {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	goto m
r:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(J < 1073741824) {
		u = l | 1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	u = l
	goto l
y:
	if j == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, _consts[70]))
	if at != 19646544 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, _consts[71]))
	if 100 < au {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68]))) = av & -2
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	K = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66]))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67]))) = h
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	if N != 0 {
		goto c
	}
	Fn2323(m, v)
	a = m.M
c:
	goto m
e:
	V = w + 1
	if V != Q {
		w = V
		goto s
	}
	goto d
t:
	z = l0
A:
	if z == r {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(z+128)))
	if U != 0 {
		z = U
		goto A
	}
	if r != 19638760 {
		goto a
	}
	goto e
	goto e
}
func Fn3071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, d, e, b, K, L, N, O, j, k, g, l, n, P, Q, o int32
	var p, c, q, R, r, S, s, t, u, v, w, h, x, T, y, U int32
	var z, A, B, C, D, E, F, G, i, H, I, f int32
	_ = N
	J = m.G0
	d = J - 16
	m.G0 = d
	e = Fn1784(m, l2)
	a = m.M
	if e != 0 {
		goto f
	}
	f = -1
a:
	m.G0 = d + 16
	return f
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	b = Fn2970(m, 19699324, d+8, 2)
	a = m.M
	if b == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if K == 19617476 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	L = *(*int32)(unsafe.Add(a, _consts[13]))
	N = Fn4454(m, L, 16950123, d)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		f = -1
		goto a
	}
	i = -1
	H = G + i
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		f = i
		goto a
	}
	I = i
h:
	Fn2323(m, e)
	a = m.M
	f = I
	goto a
g:
	O = Fn524(m, b, l1, l2)
	a = m.M
	if O < 0 {
		goto c
	}
	j = 19638980
	k = 0
	g = *(*int32)(unsafe.Add(a, _consts[74]))
	l = *(*int32)(unsafe.Add(a, _consts[75]))
	if g&4 == k {
		p = l
		goto i
	}
	n = *(*int32)(unsafe.Add(a, _consts[76]))
	P = *(*int32)(unsafe.Add(a, uint32(n+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(n+12)))
	o = P + Q
	p = l + o<<2 + (o+3)&-4 + 4
i:
	c = Fn4589(m, p, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != k))<<3)
	a = m.M
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = j
	q = *(*int32)(unsafe.Add(a, _consts[77]))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = q + 1
j:
	Fn2386(m, c)
	a = m.M
	R = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if R&4 == 0 {
		goto d
	}
	Fn2054(m, c, j)
	a = m.M
d:
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
k:
	S = 0
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = 4
	v = t + u
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	h = c + -8
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	x = c + -4
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w | T&3
	*(*int32)(unsafe.Add(a, uint32(c+12))) = l0
	*(*int32)(unsafe.Add(a, uint32(l1+u))) = c
	y = s + 3824
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		f = S
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	D = 0
	if C != 0 {
		f = D
		goto a
	}
	I = D
	goto h
}
func Fn3140(m *base.Module, l0 int32) {
	a := m.M
	var j, k, h, G, l, n, o, p, q, H, I, r, J, K, i, b int32
	var s, t, c, u, v, d, w, x, e, y, z, f, A, B, g, C int32
	var D, L, N, E, F int32
	j = 0
	k = -4
	h = l0 + k
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	l = G & k
	n = l0 + -8
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	p = 4
	q = o + p
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = H&3 | l
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	r = I + 3824
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = J + -1
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K & 1
	i = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == j {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = t
			if t != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = v
			if v != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = x
			if x != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = z
			if z != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if f == 0 {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = B
			if B != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if g == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = D
			if D != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+160)))
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
	} else {
		F = E + -1
		*(*int32)(unsafe.Add(a, uint32(i))) = F
		if F != 0 {
		} else {
			Fn2323(m, i)
			a = m.M
		}
	}
	return
}
func Fn3153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, c, g, h, z, i, d, j, k, l, n, A, o, e, p, q int32
	var r, s, B, t, f, u, v, w, x, C, D, E, b int32
	_ = E
	y = m.G0
	c = y - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	if g != z {
		A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
		if g != A {
			B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
			if g != B {
				*(*int32)(unsafe.Add(a, uint32(c))) = l1
				C = 0
				D = *(*int32)(unsafe.Add(a, _consts[13]))
				E = Fn4454(m, D, 16959534, c)
				a = m.M
				b = C
			} else {
				t = l1 + 20
				f = *(*int32)(unsafe.Add(a, uint32(t)))
				u = *(*int32)(unsafe.Add(a, uint32(l2)))
				if 1073741823 < u {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l2))) = u + 1
				}
				*(*int32)(unsafe.Add(a, uint32(t))) = l2
				if f == 0 {
				} else {
					v = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < v {
					} else {
						w = v + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = w
						if w != 0 {
						} else {
							Fn2323(m, f)
							a = m.M
						}
					}
				}
				x = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < x {
					b = l1
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
					b = l1
				}
			}
		} else {
			o = l1 + 20
			e = *(*int32)(unsafe.Add(a, uint32(o)))
			p = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < p {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = p + 1
			}
			*(*int32)(unsafe.Add(a, uint32(o))) = l2
			if e == 0 {
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < q {
				} else {
					r = q + -1
					*(*int32)(unsafe.Add(a, uint32(e))) = r
					if r != 0 {
					} else {
						Fn2323(m, e)
						a = m.M
					}
				}
			}
			s = *(*int32)(unsafe.Add(a, uint32(l1)))
			if 1073741823 < s {
				b = l1
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
				b = l1
			}
		}
	} else {
		i = l1 + 32
		d = *(*int32)(unsafe.Add(a, uint32(i)))
		j = *(*int32)(unsafe.Add(a, uint32(l2)))
		if 1073741823 < j {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l2))) = j + 1
		}
		*(*int32)(unsafe.Add(a, uint32(i))) = l2
		if d == 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < k {
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = l
				if l != 0 {
				} else {
					Fn2323(m, d)
					a = m.M
				}
			}
		}
		n = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < n {
			b = l1
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
			b = l1
		}
	}
	m.G0 = c + 16
	return b
}
func Fn3705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, u, v, w, ay, d, x, az, aA, aB, I, J, f, aC, K int32
	var L, aD, N, aE, O, P, aF, Q, R, S, aG, i, T, U, V, n int32
	var o, y, g, aH, aI, p, aJ, aK, aL, aM, q, W, X, z, aN, e int32
	var A, aO, aP, aQ, Y, Z, h, aR, aa, ab, aS, ac, aT, ad, ae, aU int32
	var af, ag, ah, aV, j, ai, aj, ak, r, s, B, al, am, C, an, ao int32
	var ap, aq, aW, k, aX, D, aY, aZ, a0, ar, as, a1, E, l, t, F int32
	var at, au, a2, G, a3, a4, a5, av, aw, a6, H, c int32
	_, _ = aF, aU
	ax = m.G0
	b = ax - 16
	m.G0 = b
	if l2 != 0 {
		goto r
	}
	c = -1
a:
	m.G0 = b + 16
	return c
r:
	u = -1
	v = 19723804
	w = b + 8
	ay = m.G0
	d = ay - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x == 19614240 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if az&536870912 != 0 {
		goto d
	}
	aA = Fn2866(m, x, 19614240)
	a = m.M
	if aA != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	y = -1
k:
	m.G0 = d + 16
	if y < 0 {
		c = u
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aH != 19610276 {
		goto s
	}
	aI = m.G0
	p = aI - 16
	m.G0 = p
	aJ = Fn1789(m, g, p+12)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aK == 0 {
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aL, 16876685)
	a = m.M
t:
	m.G0 = p + 16
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83])))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto e
	}
	Fn2323(m, q)
	a = m.M
e:
	if aJ != aM {
		goto b
	}
	z = b + 12
	aN = m.G0
	e = aN - 16
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if A == 19614240 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A+84)))
	if aO&536870912 != 0 {
		goto f
	}
	aP = Fn2866(m, A, 19614240)
	a = m.M
	if aP != 0 {
		goto f
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	B = -1
l:
	m.G0 = e + 16
	if B < 0 {
		c = u
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if al == 0 {
		goto c
	}
	am = Fn2345(m, al)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < an {
		goto m
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ao
	if ao != 0 {
		goto m
	}
	Fn2323(m, C)
	a = m.M
m:
	if am == 0 {
		goto c
	}
	c = am
	goto a
d:
	aB = *(*int32)(unsafe.Add(a, _consts[81]))
	if aB != 19646544 {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, _consts[82]))
	if I != -1 {
		S = I
		goto n
	}
u:
	J = Fn2347(m, v)
	a = m.M
	if J != -1 {
		S = J
		goto n
	}
	f = Fn4477(m)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f+4)))
	K = *(*int32)(unsafe.Add(a, _consts[13]))
	if aC == K {
		goto v
	}
	Fn4456(m, f)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	y = -1
	goto k
n:
	aG = Fn1934(m, l1, v, S, d+12)
	a = m.M
	if aG != -3 {
		goto w
	}
	n = 0
	o = -1
h:
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	y = o
	goto k
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if L != 19614240 {
		goto x
	}
	O = 17017318
	P = K
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	aF = Fn4454(m, P, O, d)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto g
	}
	Fn2323(m, f)
	a = m.M
	goto g
x:
	aD = Fn2866(m, L, 19614240)
	a = m.M
	if aD != 0 {
		goto z
	}
	N = 17017359
A:
	aE = *(*int32)(unsafe.Add(a, _consts[13]))
	O = N
	P = aE
	goto y
z:
	N = 17017318
	goto A
w:
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i == 0 {
		T = 0
		n = T
		o = T
		goto h
	}
	U = 1
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		n = i
		o = U
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	n = i
	o = U
	goto h
c:
	if l3 != 0 {
		goto B
	}
	c = 0
	goto a
b:
	Fn1976(m, l1)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83])))
	k = Fn1784(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if k == 0 {
		c = u
		goto a
	}
	aX = 19723804
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if aY&32 != 0 {
		goto C
	}
	if D == 19614240 {
		goto D
	}
	aZ = Fn2866(m, D, 19614240)
	a = m.M
	if aZ == 0 {
		goto E
	}
D:
	a0 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, a0, 16789825)
	a = m.M
	E = -1
o:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if -1 < E {
		goto F
	}
	if 1073741823 < t {
		c = -1
		goto a
	}
	F = -1
	at = t + F
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		c = F
		goto a
	}
	Fn2323(m, l)
	a = m.M
	c = F
	goto a
s:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
	goto b
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aQ != 19646544 {
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if Y != -1 {
		ah = Y
		goto p
	}
G:
	Z = Fn2347(m, l2)
	a = m.M
	if Z != -1 {
		ah = Z
		goto p
	}
	h = Fn4477(m)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aa = *(*int32)(unsafe.Add(a, _consts[13]))
	if aR == aa {
		goto H
	}
	Fn4456(m, h)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	B = -1
	goto l
p:
	aV = Fn1934(m, l1, l2, ah, e+12)
	a = m.M
	if aV != -3 {
		goto I
	}
	r = 0
	s = -1
j:
	*(*int32)(unsafe.Add(a, uint32(z))) = r
	B = s
	goto l
H:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ab != 19614240 {
		goto J
	}
	ad = 17017318
	ae = aa
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	aU = Fn4454(m, ae, ad, e)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto i
	}
	Fn2323(m, h)
	a = m.M
	goto i
J:
	aS = Fn2866(m, ab, 19614240)
	a = m.M
	if aS != 0 {
		goto L
	}
	ac = 17017359
M:
	aT = *(*int32)(unsafe.Add(a, _consts[13]))
	ad = ac
	ae = aT
	goto K
L:
	ac = 17017318
	goto M
I:
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j == 0 {
		ai = 0
		r = ai
		s = ai
		goto j
	}
	aj = 1
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		r = j
		s = aj
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
	r = j
	s = aj
	goto j
C:
	ar = *(*int32)(unsafe.Add(a, _consts[84]))
	if 1073741823 < ar {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = ar + 1
N:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = as + 1
O:
	a1 = Fn1946(m, l1, aX, k)
	a = m.M
	E = a1
	goto o
E:
	Fn4503(m, 16937485, 2799)
	a = m.M
	E = -1
	goto o
F:
	if 1073741823 < t {
		goto c
	}
	au = t + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto c
	}
	Fn2323(m, l)
	a = m.M
	goto c
B:
	a2 = 19571608
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if a3&32 != 0 {
		goto P
	}
	if G == 19614240 {
		goto Q
	}
	a4 = Fn2866(m, G, 19614240)
	a = m.M
	if a4 == 0 {
		goto R
	}
Q:
	a5 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, a5, 16789825)
	a = m.M
	H = -1
q:
	c = H
	goto a
P:
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = av + 1
S:
	aw = *(*int32)(unsafe.Add(a, _consts[85]))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = aw + 1
T:
	a6 = Fn1946(m, l1, l2, a2)
	a = m.M
	H = a6
	goto q
R:
	Fn4503(m, 16937485, 2799)
	a = m.M
	H = -1
	goto q
}
func Fn3844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var av, f, o, H, aw, p, x, ax, ay, I, az, e, aA, b, J, n int32
	var y, c, aB, g, z, aC, aD, aE, aF, K, L, h, aG, N, aH, O int32
	var A, P, Q, aI, i, R, S, T, U, aJ, B, V, aK, W, X, Y int32
	var Z, aa, C, q, d, aL, j, D, aM, aN, aO, aP, ab, ac, k, aQ int32
	var ad, aR, ae, E, af, ag, aS, l, ah, aT, F, ai, aU, aj, ak, al int32
	var am, an, r, ao, ap, aV, s, aW, aX, t, aq, ar, as, u, at, au int32
	var v, aY, aZ, G int32
	var w int64
	_, _ = aH, aR
	av = m.G0
	f = av - 32
	m.G0 = f
	o = Fn581(m, l1)
	a = m.M
	if o != -1 {
		goto q
	}
	G = 0
g:
	m.G0 = f + 32
	return G
q:
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aw = 0
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	x = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
	if x == aw {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86]))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87]))) = ay + -1
	e = x
s:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e+28))) = 127
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(e+32))) = uint8(aA)
	b = e
t:
	if b == 0 {
		goto a
	}
	if o < 1 {
		goto h
	}
	J = 2
	if H == J {
		goto u
	}
	n = H
	y = 0
v:
	c = Fn508(m, l1, y)
	a = m.M
	if c == 0 {
		goto a
	}
	aB = m.G0
	g = aB - 16
	m.G0 = g
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if z == 19634640 {
		goto d
	}
	if z == 19635216 {
		goto d
	}
	aC = Fn2866(m, z, 19634640)
	a = m.M
	if aC != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aE = Fn2866(m, aD, 19635216)
	a = m.M
	if aE != 0 {
		goto d
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	i = -1
b:
	m.G0 = g + 16
	switch i + 1 {
	case 0:
		r = c
		goto i
	default:
		X = n
	case 2:
		goto w
	}
x:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	aa = y + 1
	if o != aa {
		n = X
		y = aa
		goto v
	}
h:
	aV = Fn3264(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87])))
	if aW != 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87]))) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86]))) = b
z:
	G = aV
	goto g
a:
	if b == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto f
	}
	Fn2323(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, _consts[16]))
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[87])))
	if aY != 0 {
		goto A
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[87]))) = 1
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[86]))) = b
B:
	G = 0
	goto g
r:
	I = Fn2579(m, 36)
	a = m.M
	if I != 0 {
		e = I
		goto s
	}
	az = Fn4493(m)
	a = m.M
	b = az
	goto t
l:
	Fn2323(m, as)
	a = m.M
	goto a
m:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto a
	}
	as = t
	goto l
i:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap == 0 {
		as = r
		goto l
	}
	goto a
u:
	C = 0
	q = J
C:
	d = Fn508(m, l1, C)
	a = m.M
	if d == 0 {
		goto a
	}
	aL = m.G0
	j = aL - 16
	m.G0 = j
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if D == 19634640 {
		goto e
	}
	if D == 19635216 {
		goto e
	}
	aM = Fn2866(m, D, 19634640)
	a = m.M
	if aM != 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aO = Fn2866(m, aN, 19635216)
	a = m.M
	if aO != 0 {
		goto e
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	l = -1
c:
	m.G0 = j + 16
	switch l + 1 {
	case 0:
		r = d
		goto i
	default:
		ak = q
	case 2:
		goto D
	}
E:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto n
	}
	Fn2323(m, d)
	a = m.M
n:
	an = C + 1
	if o != an {
		C = an
		q = ak
		goto C
	}
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	if n == 2 {
		goto F
	}
	R = 17032460
G:
	if n == 1 {
		goto H
	}
	S = R
I:
	T = 16
	U = f + T
	aJ = m.G0
	B = aJ - T
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = U
	V = b + 20
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	W = Fn3325(m, b, S, U)
	a = m.M
	if -1 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aK
J:
	m.G0 = B + 16
	if W <= -1 {
		t = c
		goto m
	}
	X = n + -1
	goto x
d:
	aF = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aF != 19646544 {
		goto K
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if K != -1 {
		Q = K
		goto o
	}
K:
	L = Fn2347(m, c)
	a = m.M
	if L != -1 {
		Q = L
		goto o
	}
	h = Fn4477(m)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(h+4)))
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	if aG == N {
		goto L
	}
	Fn4456(m, h)
	a = m.M
	i = -1
	goto b
o:
	aI = Fn2663(m, l0, c, Q, g+12)
	a = m.M
	i = aI
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	aH = Fn4454(m, N, 17017394, g)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		i = -1
		goto b
	}
	A = -1
	P = O + A
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		i = A
		goto b
	}
	Fn2323(m, h)
	a = m.M
	i = A
	goto b
F:
	R = 17031644
	goto G
H:
	S = 17030029
	goto I
D:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	if q == 1 {
		goto M
	}
	ah = 17031655
N:
	aT = m.G0
	F = aT - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = f
	ai = b + 20
	aU = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = Fn3325(m, b, ah, f)
	a = m.M
	if -1 < aj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aU
O:
	m.G0 = F + 16
	if aj < 0 {
		t = d
		goto m
	}
	ak = q + -1
	goto E
e:
	aP = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aP != 19646544 {
		goto P
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ab != -1 {
		ag = ab
		goto p
	}
P:
	ac = Fn2347(m, d)
	a = m.M
	if ac != -1 {
		ag = ac
		goto p
	}
	k = Fn4477(m)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ad = *(*int32)(unsafe.Add(a, _consts[13]))
	if aQ == ad {
		goto Q
	}
	Fn4456(m, k)
	a = m.M
	l = -1
	goto c
p:
	aS = Fn2663(m, l0, d, ag, j+12)
	a = m.M
	l = aS
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	aR = Fn4454(m, ad, 17017394, j)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		l = -1
		goto c
	}
	E = -1
	af = ae + E
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		l = E
		goto c
	}
	Fn2323(m, k)
	a = m.M
	l = E
	goto c
M:
	ah = 17030029
	goto N
y:
	Fn2582(m, b)
	a = m.M
	goto z
k:
	goto B
A:
	Fn2582(m, b)
	a = m.M
	goto k
}
func Fn3876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, p, q, d, r, s, e, t, u, f, v, w, g, x, y int32
	var h, z, A, i, B, C, j, D, E, k, F, G, l, H, I, n int32
	var J, K, b int32
	_ = K
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn614(m, q, l1, p)
	a = m.M
	switch d + 1 {
	case 0:
		b = d
	case 1:
		r = *(*int32)(unsafe.Add(a, uint32(l0+400)))
		s = *(*int32)(unsafe.Add(a, _consts[0]))
		e = Fn614(m, s, l1, r)
		a = m.M
		switch e + 1 {
		case 0:
			b = e
		case 1:
			t = *(*int32)(unsafe.Add(a, uint32(l0+316)))
			u = *(*int32)(unsafe.Add(a, _consts[0]))
			f = Fn614(m, u, l1, t)
			a = m.M
			switch f + 1 {
			case 0:
				b = f
			case 1:
				v = *(*int32)(unsafe.Add(a, uint32(l0+308)))
				w = *(*int32)(unsafe.Add(a, _consts[0]))
				g = Fn614(m, w, l1, v)
				a = m.M
				switch g + 1 {
				case 0:
					b = g
				case 1:
					x = *(*int32)(unsafe.Add(a, uint32(l0+212)))
					y = *(*int32)(unsafe.Add(a, _consts[0]))
					h = Fn614(m, y, l1, x)
					a = m.M
					switch h + 1 {
					case 0:
						b = h
					case 1:
						z = *(*int32)(unsafe.Add(a, uint32(l0+204)))
						A = *(*int32)(unsafe.Add(a, _consts[0]))
						i = Fn614(m, A, l1, z)
						a = m.M
						switch i + 1 {
						case 0:
							b = i
						case 1:
							B = *(*int32)(unsafe.Add(a, uint32(l0+268)))
							C = *(*int32)(unsafe.Add(a, _consts[0]))
							j = Fn614(m, C, l1, B)
							a = m.M
							switch j + 1 {
							case 0:
								b = j
							case 1:
								D = *(*int32)(unsafe.Add(a, uint32(l0+260)))
								E = *(*int32)(unsafe.Add(a, _consts[0]))
								k = Fn614(m, E, l1, D)
								a = m.M
								switch k + 1 {
								case 0:
									b = k
								case 1:
									F = *(*int32)(unsafe.Add(a, uint32(l0+236)))
									G = *(*int32)(unsafe.Add(a, _consts[0]))
									l = Fn614(m, G, l1, F)
									a = m.M
									switch l + 1 {
									case 0:
										b = l
									case 1:
										H = *(*int32)(unsafe.Add(a, uint32(l0+408)))
										I = *(*int32)(unsafe.Add(a, _consts[0]))
										n = Fn614(m, I, l1, H)
										a = m.M
										switch n + 1 {
										case 0:
											b = n
										case 1:
											*(*int32)(unsafe.Add(a, uint32(c))) = l1
											J = *(*int32)(unsafe.Add(a, _consts[13]))
											K = Fn4454(m, J, 16959078, c)
											a = m.M
											b = -1
										default:
											*(*int32)(unsafe.Add(a, uint32(l2))) = 10
											b = 0
										}
									default:
										*(*int32)(unsafe.Add(a, uint32(l2))) = 9
										b = 0
									}
								default:
									*(*int32)(unsafe.Add(a, uint32(l2))) = 8
									b = 0
								}
							default:
								*(*int32)(unsafe.Add(a, uint32(l2))) = 7
								b = 0
							}
						default:
							*(*int32)(unsafe.Add(a, uint32(l2))) = 6
							b = 0
						}
					default:
						*(*int32)(unsafe.Add(a, uint32(l2))) = 5
						b = 0
					}
				default:
					*(*int32)(unsafe.Add(a, uint32(l2))) = 4
					b = 0
				}
			default:
				*(*int32)(unsafe.Add(a, uint32(l2))) = 3
				b = 0
			}
		default:
			*(*int32)(unsafe.Add(a, uint32(l2))) = 2
			b = 0
		}
	default:
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		b = 0
	}
	m.G0 = c + 16
	return b
}
func Fn3885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, aa, j, A, ab, B, u, v, n, w, C, ac, D, o, ad, ae int32
	var af, e, ag, ah, ai, E, aj, c, ak, p, al, q, am, F, r, an int32
	var x, g, G, H, I, J, y, K, L, N, z, O, P, ao, k, Q int32
	var ap, aq, ar, s, as, h, R, S, at, au, T, av, i, b, l, aw int32
	var U, ax, V, W, f, X, Y, d int32
	var Z int64
	_, _ = aj, aw
	t = 0
	aa = m.G0
	j = aa - 16
	m.G0 = j
	A = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == t {
		B = t
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	B = ab
f:
	u = 0
	v = 1
	n = Fn4625(m, l1+16, A, l2, u, 19651312, v, v, v, u, j+4)
	a = m.M
	if n == u {
		d = t
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	C = 0
	ac = *(*int32)(unsafe.Add(a, uint32(n+4)))
	D = Fn2345(m, ac)
	a = m.M
	if D < C {
		d = C
		goto a
	}
	if B+A == 2 {
		s = 0
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&16 != 0 {
		goto g
	}
	af = m.G0
	e = af - 16
	m.G0 = e
	ag = *(*int32)(unsafe.Add(a, _consts[13]))
	if o != 19619644 {
		goto h
	}
	E = 16896318
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17028085
	*(*int32)(unsafe.Add(a, uint32(e))) = 16841177
	aj = Fn4454(m, ag, 16823403, e)
	a = m.M
	m.G0 = e + 16
	d = 0
a:
	m.G0 = j + 16
	return d
e:
	as = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	h = m.T0[as].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if h != 0 {
		goto j
	}
	d = 0
	goto a
g:
	c = Fn3380(m, o, j)
	a = m.M
	if c != 0 {
		goto k
	}
	d = 0
	goto a
h:
	ah = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	E = ai
	goto i
k:
	if c&3 == 0 {
		g = c
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ak != 0 {
		goto l
	}
	Q = c - c
m:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if Q == ap {
		s = c
		goto e
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ar, 16842662)
	a = m.M
	d = aq
	goto a
c:
	Q = k - c
	goto m
b:
	G = g + -5
	H = g + -4
n:
	I = 4
	J = G + I
	y = H + I
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = y
		goto n
	}
	N = J
	z = y
o:
	O = 1
	P = N + O
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ao != 0 {
		N = P
		z = z + O
		goto o
	}
	k = P
	goto c
l:
	p = c + 1
	if p&3 == 0 {
		g = p
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if al == 0 {
		k = p
		goto c
	}
	q = c + 2
	if q&3 == 0 {
		g = q
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if am == 0 {
		k = q
		goto c
	}
	F = 3
	r = c + F
	if r&F == 0 {
		g = r
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if an == 0 {
		k = r
		goto c
	}
	x = c + 4
	if x&3 != 0 {
		k = x
		goto c
	}
	g = x
	goto b
j:
	R = 16979106
	S = Fn9540(m, R)
	a = m.M
	if -1 < S {
		goto p
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, au, 16876201)
	a = m.M
	i = at
q:
	if i == 0 {
		d = 0
		goto a
	}
	b = Fn460(m)
	a = m.M
	if b != 0 {
		goto r
	}
	f = 0
d:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = f
	if f != 0 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if X <= 1073741823 {
		goto t
	}
	d = 0
	goto a
p:
	T = 0
	av = Fn3308(m, R, S, 1, T, T)
	a = m.M
	i = av
	goto q
r:
	l = Fn2579(m, 1024)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l == 0 {
		Fn461(m, b)
		a = m.M
		aw = Fn4493(m)
		a = m.M
		f = 0
		goto d
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = U
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l + 1024
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l
	if s == U {
		goto u
	}
	ax = Fn9540(m, s)
	a = m.M
	V = Fn492(m, s, ax, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+2700))) = V
	if V == 0 {
		Fn461(m, b)
		a = m.M
		f = 0
		goto d
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+2748))) = 41
	*(*int32)(unsafe.Add(a, uint32(b+2692))) = 2
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < W {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = W + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b+2724))) = w
	f = b
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(f+2284))) = i
	if D == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))) = 1
w:
	*(*int32)(unsafe.Add(a, uint32(h+28))) = 0
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(h+20))) = Z
	*(*int64)(unsafe.Add(a, uint32(h+12))) = Z
	d = h
	goto a
t:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		d = 0
		goto a
	}
	Fn2323(m, i)
	a = m.M
	d = 0
	goto a
}
func Fn3909(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, v, c, w, j, x, k, y, e, z, l, A, g, n, B, h int32
	var C, o, f, D, p, E, q, F, r, G, s, H, t, I, u, J int32
	var K, b, L, N, d int32
	i = 1
	v = Fn3896(m, l0, i)
	a = m.M
	if v == 0 {
		return 0
	}
	c = 16809817
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch w + -3 {
	case 0:
		goto d
	case 1:
		goto e
	default:
		b = c
	case 17, 18, 20:
		d = i
		goto b
	case 19:
		goto f
	}
a:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, N, b)
	a = m.M
	d = L
b:
	return d
g:
	if e == 19603868 {
		d = 1
		goto b
	}
	b = 16852727
	goto a
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 1 < uint32(C+-1) {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	switch D + -4 {
	case 0:
		goto h
	default:
		b = c
		goto a
	case 18:
		goto i
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if 1 < uint32(z+-3) {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if A != 22 {
		b = c
		goto a
	}
	g = 1
	n = 4
	B = *(*int32)(unsafe.Add(a, uint32(l+n)))
	h = *(*int32)(unsafe.Add(a, uint32(B+n)))
	if h == 19603868 {
		d = g
		goto b
	}
	if h == 19610276 {
		d = g
		goto b
	}
	if h != 19579228 {
		b = c
		goto a
	}
	d = g
	goto b
f:
	j = 0
	x = Fn3896(m, l0, 1)
	a = m.M
	if x == j {
		d = j
		goto b
	}
	k = 4
	y = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	e = *(*int32)(unsafe.Add(a, uint32(y+k)))
	if e == 19646544 {
		return 1
	}
	if e == 19579228 {
		return 1
	}
	if e == 19575216 {
		return 1
	}
	if e != 19610276 {
		goto g
	}
	return 1
c:
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if I != 22 {
		b = c
		goto a
	}
	u = 4
	J = *(*int32)(unsafe.Add(a, uint32(o+u)))
	K = *(*int32)(unsafe.Add(a, uint32(J+u)))
	if K != 19579228 {
		b = c
		goto a
	}
	return 1
h:
	F = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if 1 < uint32(F+-3) {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f+8)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G != 22 {
		b = c
		goto a
	}
	s = 4
	H = *(*int32)(unsafe.Add(a, uint32(r+s)))
	t = *(*int32)(unsafe.Add(a, uint32(H+s)))
	if t == 19603868 {
		goto c
	}
	if t != 19610276 {
		b = c
		goto a
	}
	goto c
i:
	p = 4
	E = *(*int32)(unsafe.Add(a, uint32(f+p)))
	q = *(*int32)(unsafe.Add(a, uint32(E+p)))
	if q == 19603868 {
		goto c
	}
	if q == 19610276 {
		goto c
	}
	b = c
	goto a
}
func Fn4045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, e, f, n, o, R, S, p, k, q, T, U, V, l, g, r int32
	var W, s, t, X, Y, Z, u, aa, v, w, ab, x, ac, ad, y, ae int32
	var af, z, c, ag, A, d, ah, ai, aj, B, h, C, D, E, F, i int32
	var G, H, I, J, K, ak, al, am, an, L, N, j, O, P, ao, b int32
	_ = al
	Q = m.G0
	e = Q - 16
	m.G0 = e
	f = l2 & -2
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = 3
	if n&o != o {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(f+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+208)))
	m.T0[S].(func(*base.Module, int32, int32, int32))(m, e+8, f, n>>2)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k != 0 {
		goto g
	}
	if p < 0 {
		goto h
	}
	q = 1
i:
	b = q
a:
	m.G0 = e + 16
	return b
f:
	U = *(*int32)(unsafe.Add(a, uint32(f+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U+112)))
	l = m.T0[V].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if l != 0 {
		goto j
	}
	g = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if r == 0 {
		b = g
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if W == 0 {
		b = g
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[40]))
	t = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if t != 0 {
		goto k
	}
	X = Fn4470(m, 0, s)
	a = m.M
	u = X
l:
	if u != 0 {
		goto m
	}
	b = 2
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p<<2 | 3
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	b = base.B2i32(1073741823 < T) | k
	goto a
h:
	q = 2
	goto i
j:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	b = base.B2i32(1073741823 < ao) | l
	goto a
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = aa & -2
	w = *(*int32)(unsafe.Add(a, uint32(v+112)))
	if w == 0 {
		goto n
	}
	x = w + 16
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x+11))))
	if ac == 0 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(v+27))))
	if ad&2 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	z = af + 88
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ae
	ag = m.G0
	A = 16
	d = ag - A
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	ah = Fn4941(m, y, l0, 11, l1, y, 3, d)
	a = m.M
	m.G0 = d + A
	if ah != 0 {
		goto p
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aj + 88
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	if h == ai {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
c:
	E = 0
	F = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if i == E {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	b = g
	goto a
k:
	Y = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Z = Fn4470(m, Y, s)
	a = m.M
	u = Z
	goto l
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = ab + 114036
	goto o
b:
	L = 0
	N = l0 + 88
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if j == L {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto e
	}
	Fn2323(m, j)
	a = m.M
e:
	b = g
	goto a
p:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[89]))
	if K == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, _consts[90]))
	al = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, ak)
	a = m.M
q:
	am = *(*int32)(unsafe.Add(a, uint32(c+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am+24)))
	m.T0[an].(func(*base.Module, int32))(m, c)
	a = m.M
	goto b
}
func Fn4274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, A, b, B, ak, f, j, r, al, C, am, s, an, t, u, D int32
	var E, v, ao, F, ap, d, G, aq, ar, H, as, at, I, J, au, K int32
	var w, x, L, av, c, aw, e, ax, ay, az, y, aA, N, l, O, aB int32
	var aC, P, aD, g, Q, aE, R, aF, aG, aH, aI, aJ, aK, S, T, aL int32
	var aM, aN, U, aO, h, V, W, i, n, o, X, Y, Z, aP, z, aa int32
	var aQ, ab, ac, p, ad, ae, af, q, ag, ah, ai int32
	var aR, aS, aT, aU, k int64
	_ = ar
	aj = m.G0
	A = 48
	b = aj - A
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(j+40)))
	if base.B2i32(uint32(r) < 7)&int32(base.Ui32(int32(89))>>(uint(r&255)%32))|base.B2i32(r == 5) != 0 {
		goto h
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j+52))))
	E = al & 3
	v = 0
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	F = 0
	ap = m.G0
	d = ap - 32
	m.G0 = d
	if l1 == F {
		goto e
	}
	G = Fn4235(m, l0, 19619644)
	a = m.M
	if 0 <= G {
		goto j
	}
	w = -1
f:
	m.G0 = d + 32
	if w < 0 {
		ai = F
		goto k
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	x = *(*int32)(unsafe.Add(a, uint32(f+728)))
	L = 0
	av = m.G0
	c = av - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	aw = *(*int32)(unsafe.Add(a, uint32(x+8)))
	e = Fn1692(m, aw)
	a = m.M
	if e == L {
		goto g
	}
	ax = Fn1939(m, x, c+4, c+12, c+8)
	a = m.M
	if ax == 0 {
		goto g
	}
l:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = Fn1790(m, ay)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if aA != 19637168 {
		l = y
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(y+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	l = N
m:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
n:
	aB = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(aB+az<<2))) = l
	aC = Fn1939(m, x, c+4, c+12, c+8)
	a = m.M
	if aC != 0 {
		goto l
	}
g:
	m.G0 = c + 16
	if e != 0 {
		goto o
	}
	P = 0
	i = P
	n = P
b:
	o = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	Fn2323(m, o)
	a = m.M
c:
	Z = b + 32
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	Fn2582(m, aP)
	a = m.M
	z = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = z
	aa = b + 16
	aQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	Fn2582(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa))) = z
	ab = b + 44
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == z {
		goto a
	}
	Fn5009(m, ac)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(ab)))
	if p == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto a
	}
	Fn2323(m, p)
	a = m.M
a:
	if i == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if af == 0 {
		goto q
	}
	q = af
r:
	ag = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if ag == 0 {
		goto s
	}
	Fn2582(m, ag)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn2582(m, q)
	a = m.M
	if ah != 0 {
		q = ah
		goto r
	}
q:
	Fn2582(m, i)
	a = m.M
p:
	ai = n
k:
	m.G0 = b + 48
	return ai
h:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(j+60))))
	am = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if am != 0 {
		goto t
	}
	s = 3
u:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j+52))))
	t = an & 3
	if t == 1 {
		goto v
	}
	u = s
w:
	if t == 3 {
		goto x
	}
	D = u
y:
	E = t
	v = C&768<<18 | C<<2&12 | D
	goto i
t:
	s = 19
	goto u
v:
	u = s | 32
	goto w
x:
	D = u | 512
	goto y
e:
	at = Fn4261(m, l0)
	a = m.M
	I = 0
	aT = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(d))) = aU
	J = -1
	au = Fn5004(m, at, 33, I, d)
	a = m.M
	if au == J {
		goto z
	}
	K = I
A:
	w = K
	goto f
j:
	aq = Fn4261(m, l0)
	a = m.M
	ar = 0
	aR = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aS
	H = -1
	as = Fn5004(m, aq, 81, G, d+16)
	a = m.M
	if as == H {
		w = H
		goto f
	}
	goto e
z:
	K = J
	goto A
o:
	aD = *(*int32)(unsafe.Add(a, uint32(f+28)))
	g = Fn4542(m, aD)
	a = m.M
	if g != 0 {
		goto B
	}
	h = 0
d:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		i = g
		n = h
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		i = g
		n = h
		goto b
	}
	Fn2323(m, e)
	a = m.M
	i = g
	n = h
	goto b
B:
	Q = 0
	aE = *(*int32)(unsafe.Add(a, uint32(f+736)))
	R = 8
	aF = *(*int32)(unsafe.Add(a, uint32(aE+R)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+24)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+R)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f+764)))
	aK = Fn4528(m, g, e, B, aF, aI, aJ)
	a = m.M
	if aK < Q {
		h = Q
		goto d
	}
	S = 0
	T = f + 720
	aL = Fn4544(m, g, T, b+4, b, b+8)
	a = m.M
	if aL < S {
		h = S
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	if E == 2 {
		goto C
	}
	U = v
D:
	aO = Fn3891(m, T, B, e, aM, b+8, aN, U|ao&33423360, ak)
	a = m.M
	h = aO
	goto d
C:
	U = v | 128
	goto D
}
func Fn4411(m *base.Module, l0 int32) int32 {
	a := m.M
	var af, c, ag, q, ah, ai, aj, x, ak, d, o, al, y, am, z, an int32
	var ao, A, f, ap, aq, ar, as, at, au, av, b, aw, ax, B, ay, r int32
	var az, C, g, aA, aB, h, D, s, E, aC, aD, F, aE, aF, G, H int32
	var aG, I, J, aH, K, L, aI, N, aJ, t, O, i, u, j, aK, k int32
	var P, v, Q, aL, aM, R, aN, aO, S, T, U, V, aP, W, X, aQ int32
	var Y, aR, Z, l, aa, w, aS, p, ab, aT, ac, n, ad, ae, aU, e int32
	_, _, _, _, _, _ = an, ar, av, ax, aE, aN
	af = m.G0
	c = af - 16
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ag != 19611248 {
		goto i
	}
	if l0 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q == 19614240 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if ah&536870912 != 0 {
		goto c
	}
	ai = Fn2866(m, q, 19614240)
	a = m.M
	if ai != 0 {
		goto c
	}
j:
	Fn4503(m, 16937485, 4611)
	a = m.M
	x = -1
k:
	d = x
l:
	if -1 < d {
		goto m
	}
	o = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if y == o {
		z = o
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(y+4)))
	z = am
n:
	if z != 0 {
		e = o
		goto a
	}
	an = 0
	ao = m.G0
	A = 16
	f = ao - A
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = 16938084
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2304
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = Fn4459(m, ap, aq, 16855515, f)
	a = m.M
	m.G0 = f + A
	e = o
a:
	m.G0 = c + 16
	return e
i:
	ak = Fn581(m, l0)
	a = m.M
	d = ak
	goto l
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = aj
	goto k
m:
	if d == 0 {
		as = 0
		at = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, at, 16924355)
		a = m.M
		e = as
		goto a
	}
	if uint32(d) < 268435455 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	av = Fn1228(m, au)
	a = m.M
d:
	e = 0
	goto a
o:
	b = Fn2576(m, d<<3+12, 1)
	a = m.M
	if b == 0 {
		aw = *(*int32)(unsafe.Add(a, _consts[0]))
		ax = Fn1228(m, aw)
		a = m.M
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	B = b + 12
	ay = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ay != 19611248 {
		goto p
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	az = Fn1938(m, l0, c+12, c+8, r, r)
	a = m.M
	if az == 0 {
		e = b
		goto a
	}
	C = b + 4
	g = B
q:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = m.G0
	h = aB - 16
	m.G0 = h
	D = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	s = Fn3380(m, aA, h+12)
	a = m.M
	if s == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = Fn9540(m, s)
	a = m.M
	if E == aC {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aD, 16842831)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	H = D
s:
	m.G0 = h + 16
	if H < 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aG + 1
	I = 8
	J = 0
	aH = Fn1938(m, l0, c+12, c+I, J, J)
	a = m.M
	if aH != 0 {
		g = g + I
		goto q
	}
	e = b
	goto a
b:
	Y = b + 8
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1 <= aR {
		goto t
	}
	p = 0
u:
	ab = b + 4
	aT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aT <= p {
		goto v
	}
	ac = p
	n = p<<3 + b + 12
w:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if ad == 0 {
		goto x
	}
	Fn2578(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
x:
	Fn4422(m, n)
	a = m.M
	ae = ac + 1
	aU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ae < aU {
		ac = ae
		n = n + 8
		goto w
	}
v:
	Fn2578(m, b)
	a = m.M
	goto d
p:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if aI&32 != 0 {
		t = K
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if N == 0 {
		t = K
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(N+12)))
	t = base.B2i32(aJ != 0)
f:
	if t == 0 {
		goto y
	}
	O = b + 4
	i = B
	u = 0
z:
	j = Fn508(m, l0, u)
	a = m.M
	if j == 0 {
		goto b
	}
	aK = m.G0
	k = aK - 16
	m.G0 = k
	P = -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = P
	v = Fn3380(m, j, k+12)
	a = m.M
	if v == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aL = Fn9540(m, v)
	a = m.M
	if Q == aL {
		goto A
	}
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aM, 16842831)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	T = P
B:
	m.G0 = k + 16
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto h
	}
	Fn2323(m, j)
	a = m.M
h:
	if T < 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = aP + W
	X = u + W
	if d != X {
		i = i + 8
		u = X
		goto z
	}
	e = b
	goto a
C:
	aF = Fn9536(m, F, s)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, uint32(g+4))) = G
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	H = G
	goto s
r:
	F = Fn2575(m, E+1)
	a = m.M
	if F != 0 {
		goto C
	}
	aE = Fn4493(m)
	a = m.M
	goto e
y:
	aQ = *(*int32)(unsafe.Add(a, _consts[93]))
	Fn4467(m, aQ, 16925257)
	a = m.M
	goto b
D:
	aO = Fn9536(m, R, v)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(i+4))) = S
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	T = S
	goto B
A:
	R = Fn2575(m, Q+1)
	a = m.M
	if R != 0 {
		goto D
	}
	aN = Fn4493(m)
	a = m.M
	goto g
t:
	Z = 0
	l = b + 12
E:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if aa == 0 {
		goto F
	}
	Fn2578(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
F:
	Fn4422(m, l)
	a = m.M
	w = Z + 1
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if w < aS {
		Z = w
		l = l + 8
		goto E
	}
	p = w
	goto u
}
func Fn4534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, c, f, ad, e, ae, l, n, y, z, A, B, C, D, o, E int32
	var F, G, H, g, I, j, J, p, K, af, L, q, N, O, ag, d int32
	var ah, r, s, P, Q, h, ai, aj, R, ak, S, t, al, am, u, k int32
	var v, T, U, an, V, ao, ap, aq, i, ar, W, X, as, w, Y, Z int32
	var at, au, x, aa, ab, b int32
	_, _, _ = ar, as, au
	ac = m.G0
	c = ac - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	f = c + 12
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	e = Fn4236(m, l2, ad, 0)
	a = m.M
	if e != 0 {
		goto k
	}
	I = -1
l:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < I {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		b = -1
		goto a
	}
	p = -1
	K = J + p
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		b = p
		goto a
	}
	Fn2323(m, j)
	a = m.M
	b = p
a:
	m.G0 = c + 16
	return b
k:
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ae != 19637168 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	n = *(*int32)(unsafe.Add(a, uint32(e+20)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	if A != 0 {
		goto d
	}
	Fn2323(m, l)
	a = m.M
d:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		g = B
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D == 0 {
		H = e
		goto e
	}
	g = B
b:
	I = g
	goto l
e:
	Fn2323(m, H)
	a = m.M
	g = 0
	goto b
n:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		g = E
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	if G != 0 {
		g = E
		goto b
	}
	H = o
	goto e
m:
	af = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	L = m.T0[af].(func(*base.Module, int32, int32) int32)(m, l3, j)
	a = m.M
	if L == 0 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	if O != 0 {
		goto f
	}
	Fn2323(m, q)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(L+12)))
	b = ag
	goto a
p:
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if uint32(d) < 2147483646 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ah, 16805123)
	a = m.M
	r = -1
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	Fn2323(m, s)
	a = m.M
	b = r
	goto a
q:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+84)))
	if aj&33554432 == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	S = l1 + 8
	t = *(*int32)(unsafe.Add(a, uint32(S)))
	if ak <= t {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = t + 1
	al = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(al+t<<2))) = h
	u = 0
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == 0 {
		goto t
	}
	v = -1
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		b = v
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		b = v
		goto a
	}
	Fn2323(m, k)
	a = m.M
	b = v
	goto a
g:
	Fn4503(m, 16937432, 569)
	a = m.M
	u = -1
	goto h
s:
	am = Fn1700(m, l1, h)
	a = m.M
	u = am
	goto h
t:
	an = Fn4723(m, l3, k, d)
	a = m.M
	if -1 < an {
		goto u
	}
	V = d + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if ap&2 != 0 {
		goto v
	}
	Fn4503(m, 16937432, 1095)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Z
	if Z != 0 {
		goto i
	}
	Fn2323(m, w)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	au = Fn1228(m, at)
	a = m.M
	b = -1
	goto a
u:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aa {
		b = d
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ab
	if ab != 0 {
		b = d
		goto a
	}
	Fn2323(m, x)
	a = m.M
	b = d
	goto a
v:
	if l1 != 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	i = Fn1703(m, l1, 0, aq)
	a = m.M
	if i != 0 {
		goto x
	}
	goto c
j:
	goto c
w:
	as = Fn1708(m, l1, d, V, 0)
	a = m.M
	goto c
x:
	ar = Fn1708(m, l1, d, V, i)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto j
	}
	Fn2323(m, i)
	a = m.M
	goto c
}
func Fn4577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, H, I, p, c, j, k, q, d, r, s, t, J, K, L, u int32
	var v, w, l, N, n, x, e, y, O, P, Q, z, o, A, b, f int32
	var B, g, C, R, S, T, U, V, W, D, h, E, X, F, G int32
	_, _ = Q, T
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l0 != i {
		H = 0
		I = *(*int32)(unsafe.Add(a, _consts[16]))
		p = I + 3824
		c = i
		j = H
		for {
			k = c + 4
			q = *(*int32)(unsafe.Add(a, uint32(k)))
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			r = *(*int32)(unsafe.Add(a, uint32(c+8)))
			if r < 1073741824 {
				u = 1
				v = 2
				w = q&u | r<<(uint(v)%32) | v
				l = j + u
			} else {
				s = q & -4
				*(*int32)(unsafe.Add(a, uint32(s))) = d
				t = d + 4
				J = *(*int32)(unsafe.Add(a, uint32(t)))
				*(*int32)(unsafe.Add(a, uint32(t))) = J&3 | s
				*(*int32)(unsafe.Add(a, uint32(c))) = 0
				K = *(*int32)(unsafe.Add(a, uint32(p)))
				*(*int32)(unsafe.Add(a, uint32(p))) = K + -1
				L = *(*int32)(unsafe.Add(a, uint32(k)))
				w = L & 1
				l = j
			}
			*(*int32)(unsafe.Add(a, uint32(k))) = w
			if l0 != d {
				c = d
				j = l
				continue
			}
			break
			break
		}
		N = *(*int32)(unsafe.Add(a, uint32(l0)))
		n = N
		x = l
	} else {
		n = i
		x = 0
	}
	if l0 == n {
	} else {
		e = n
		for {
			y = e + 8
			O = *(*int32)(unsafe.Add(a, uint32(e+12)))
			P = *(*int32)(unsafe.Add(a, uint32(O+92)))
			Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, y, 1779, y)
			a = m.M
			z = *(*int32)(unsafe.Add(a, uint32(e)))
			if l0 != z {
				e = z
				continue
			}
			break
			break
		}
	}
	o = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(o))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1))) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l0 != A {
		b = A
		f = l0
		for {
			B = 4
			g = b + B
			C = *(*int32)(unsafe.Add(a, uint32(g)))
			if uint32(C) < uint32(B) {
				V = *(*int32)(unsafe.Add(a, uint32(b)))
				*(*int32)(unsafe.Add(a, uint32(f))) = V
				W = *(*int32)(unsafe.Add(a, uint32(o)))
				D = W & -4
				*(*int32)(unsafe.Add(a, uint32(D))) = b | 1
				*(*int32)(unsafe.Add(a, uint32(g))) = D | C
				*(*int32)(unsafe.Add(a, uint32(b))) = l1 | 1
				*(*int32)(unsafe.Add(a, uint32(o))) = b
				h = f
			} else {
				R = *(*int32)(unsafe.Add(a, uint32(b+12)))
				S = *(*int32)(unsafe.Add(a, uint32(R+92)))
				T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, b+8, 1782, l0)
				a = m.M
				U = *(*int32)(unsafe.Add(a, uint32(g)))
				*(*int32)(unsafe.Add(a, uint32(g))) = U&1 | f&-3
				h = b
			}
			E = *(*int32)(unsafe.Add(a, uint32(h)))
			if l0 != E {
				b = E
				f = h
				continue
			}
			break
			break
		}
		X = *(*int32)(unsafe.Add(a, uint32(l1)))
		F = X
		G = h
	} else {
		F = l1
		G = l0
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = F & -2
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = G
	return x
}
func Fn4722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, l, F, G, n, o, b, g, h, i, H, I, J, K, p, L int32
	var N, q, O, P, Q, r, s, t, u, e, c, j, R, f, v, w int32
	var x, y, k, z, d, A, S, B, T, C, U int32
	var D float64
	E = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l = m.T0[E].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = l & (G + -1)
	o = *(*int32)(unsafe.Add(a, uint32(F+n<<2)))
	if o == 0 {
		return 0
	}
	g = o
	i = 0
	b = g
	h = i
b:
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if H != l {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+8)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l1, I)
	a = m.M
	if K != 0 {
		goto d
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 0 {
		g = p
		i = b
		b = g
		h = i
		goto b
	}
	return 0
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + -1
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h != 0 {
		goto e
	}
	q = N + n<<2
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	P = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	m.T0[Q].(func(*base.Module, int32))(m, b)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if base.F64_lt(base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(r), base.F32_convert_i32_u(s))), float64(0.1)) == 0 {
		goto a
	}
	t = 16
	D = base.F64_convert_i32_u(r)
	u = base.I32_trunc_sat_f64_u(base.F64_div(base.F64_add(D, D), float64(0.6)))
	if uint32(u) < uint32(t) {
		c = t
		goto g
	}
	e = 1
h:
	if uint32(e) < uint32(u) {
		e = e << 1
		goto h
	}
	c = e
g:
	if c == s {
		goto a
	}
	j = c << 2
	R = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	f = m.T0[R].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if f == 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, f, int32(0), j)
i:
	v = l0 + 8
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = l0 + 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto j
	}
	k = 0
k:
	z = *(*int32)(unsafe.Add(a, uint32(w+k<<2)))
	if z == 0 {
		goto l
	}
	d = z
m:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(d+4)))
	B = f + S&(c+-1)<<2
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	if A != 0 {
		d = A
		goto m
	}
l:
	C = k + 1
	if C != y {
		k = C
		goto k
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	m.T0[U].(func(*base.Module, int32))(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(x))) = c
a:
	return P
e:
	q = h
	goto f
}
func Fn4742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, b, r, s, R, g, t, S, l, n, u, v, d, o, w, x int32
	var c, T, h, y, z, U, A, V, W, X, Y, Z, aa, B, ab, f int32
	var C, ac, D, i, E, F, ad, ae, G, j, H, I, af, J, K, ag int32
	var L, p, ah, k, N, ai, q, aj, O, P, e int32
	_, _, _ = Y, ah, aj
	Q = m.G0
	b = Q - 48
	m.G0 = b
	r = Fn2340(m, l1, 19703684, b+36)
	a = m.M
	if r < 1 {
		c = r
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	R = m.G0
	g = R - 16
	m.G0 = g
	if s != 0 {
		goto g
	}
	d = 0
b:
	m.G0 = g + 16
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		c = d
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	if x != 0 {
		c = d
		goto e
	}
	Fn2323(m, o)
	a = m.M
	c = d
e:
	if c == 0 {
		goto c
	}
	if c < 0 {
		e = c
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+3856)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	h = Fn920(m, 19705344, b+40, -2147483646, 0)
	a = m.M
	if h != 0 {
		goto h
	}
	e = -1
a:
	m.G0 = b + 48
	return e
g:
	t = Fn2340(m, s, 19705108, g+12)
	a = m.M
	if t < 1 {
		d = t
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = Fn2345(m, S)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		d = l
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	if v != 0 {
		d = l
		goto b
	}
	Fn2323(m, n)
	a = m.M
	d = l
	goto b
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	if U != 2 {
		e = c
		goto a
	}
	A = l0 + 3944
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if V == 0 {
		goto i
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	Y = Fn9501(m, 17034859, 55, 1, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = W
i:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aa + 88
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Z
	f = Fn3357(m, l2, 16980459, 16913536)
	a = m.M
	if f != 0 {
		goto d
	}
	C = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	D = ac + 88
	i = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	if i == C {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	G = ae + 88
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ab
	if j == ad {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto f
	}
	Fn2323(m, j)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(l0+3928)))
	J = af << 1
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	if f != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	ag = m.G0
	L = 16
	p = ag - L
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	ah = Fn9572(m, K, 17033404, b)
	a = m.M
	m.G0 = p + L
	e = c
	goto a
h:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	k = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f + k
	N = b + k
	ai = m.G0
	q = ai - k
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = N
	aj = Fn9572(m, K, 17033404, N)
	a = m.M
	m.G0 = q + k
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		e = c
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		e = c
		goto a
	}
	Fn2323(m, f)
	a = m.M
	e = c
	goto a
}
func Fn4764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, d, C, ap, aq, j, D, ar, as, at, E, b, au, q, av, aw int32
	var F, g, ax, ay, az, aA, r, G, aB, s, H, aC, t, aD, k, aE int32
	var I, J, K, h, f, aF, L, u, N, aG, O, P, Q, v, aH, w int32
	var aI, R, S, l, n, aJ, aK, T, e, U, V, W, X, x, Y, aL int32
	var Z, aM, y, c, aN, aa, aO, aP, ab, aQ, ac, z, aR, aS, A, ad int32
	var ae, aT, aU, af, ag, aV, ah, ai, aW, aX, aj, o, ak, al, B, aY int32
	var i, am, an, p int32
	_, _, _, _, _, _, _ = av, az, aA, aB, aD, aE, aF
	ao = m.G0
	d = ao - 32
	m.G0 = d
	C = Fn9540(m, l2)
	a = m.M
	if -1 < C {
		goto l
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aq, 16876201)
	a = m.M
	b = ap
m:
	if b != 0 {
		goto n
	}
	p = -1
b:
	m.G0 = d + 32
	return p
n:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1+24))))
	if au != 1 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if q != 0 {
		goto p
	}
o:
	av = 0
	aw = m.G0
	F = 16
	g = aw - F
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = 16937349
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 2426
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, _consts[3]))
	az = Fn4459(m, ax, ay, 16855515, g)
	a = m.M
	m.G0 = g + F
a:
	i = -1
f:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		p = i
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		p = i
		goto b
	}
	Fn2323(m, b)
	a = m.M
	p = i
	goto b
l:
	j = 0
	D = Fn3308(m, l2, C, 1, j, j)
	a = m.M
	if D == j {
		E = j
		goto q
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[16]))
	at = Fn3312(m, as, D, ar)
	a = m.M
	E = at
q:
	b = E
	goto m
p:
	aA = 1924
	r = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if r != 0 {
		goto r
	}
	G = 1
s:
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(G)
	if r != 0 {
		aB = Fn5057(m, 19667092, -1, 1)
		a = m.M
	}
	s = 0
	H = Fn4761(m, b, b, s)
	a = m.M
	if H == s {
		t = s
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(H+12)))
	t = aC
t:
	aD = 1924
	k = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	aE = base.B2i32(k == 1)
	if k == 1 {
		goto u
	}
	I = k
v:
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(I)
	if k == 1 {
		goto g
	}
	J = 19667092
	K = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if K&1 == 0 {
		goto h
	}
	h = K
w:
	if h&2 == 0 {
		goto x
	}
	Fn5157(m, J, 1905, J)
	a = m.M
g:
	if t != 0 {
		P = t
		goto y
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 4294967296
	N = 12
	aG = *(*int32)(unsafe.Add(a, uint32(q+N)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aG
	O = Fn4765(m, l0, b, b, q, d+N)
	a = m.M
	if O == u {
		goto a
	}
	P = O
y:
	Q = 8
	v = *(*int32)(unsafe.Add(a, uint32(P+Q)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	w = aH + 3852
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if aI != 0 {
		goto i
	}
	R = 0
	S = 0
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45])))
	if n == S {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45]))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[46]))) = aK + -1
	Fn2386(m, n)
	a = m.M
	e = n
A:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	U = *(*int32)(unsafe.Add(a, _consts[16]))
	V = *(*int32)(unsafe.Add(a, uint32(U+3836)))
	W = V + 4
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	x = e + -8
	*(*int32)(unsafe.Add(a, uint32(X))) = x
	Y = e + -4
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X | aL&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = R
	*(*int32)(unsafe.Add(a, uint32(e+8))) = R
	Z = U + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = V
	*(*int32)(unsafe.Add(a, uint32(W))) = x
	y = e
B:
	*(*int32)(unsafe.Add(a, uint32(w))) = y
	if y == 0 {
		goto a
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	aN = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if v < aN {
		goto C
	}
	aa = 19619644
	aO = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+84)))
	if aP&33554432 == 0 {
		goto D
	}
	ab = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < ab {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = ab + 1
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ac = c + 8
	z = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aQ <= z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = z + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aR+z<<2))) = aa
	A = 0
j:
	if 0 <= A {
		goto i
	}
	goto a
r:
	G = r
	goto s
u:
	I = 0
	goto v
h:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	goto h
x:
	f = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	aF = base.B2i32(f == h&255)
	if f == h&255 {
		goto H
	}
	L = f
I:
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(L)
	if f == h&255 {
		goto g
	}
	if f&1 != 0 {
		h = f
		goto w
	}
	goto G
H:
	L = 0
	goto I
J:
	y = S
	goto B
z:
	T = Fn4588(m, 19608672)
	a = m.M
	if T == 0 {
		goto J
	}
	e = T
	goto A
C:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ad {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad + 1
K:
	ae = 0
	aT = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+87))))
	if aU&2 != 0 {
		goto L
	}
	if l1 == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	if ag != 0 {
		goto c
	}
	Fn2323(m, l1)
	a = m.M
c:
	Fn4503(m, 16937432, 480)
	a = m.M
	B = -1
k:
	if B < 0 {
		goto a
	}
	if l3 == 0 {
		i = ae
		goto f
	}
	aY = Fn512(m, l3, b, l1)
	a = m.M
	if -1 < aY {
		i = ae
		goto f
	}
	goto a
D:
	Fn4503(m, 16937432, 569)
	a = m.M
	A = -1
	goto j
F:
	aS = Fn1700(m, c, aa)
	a = m.M
	A = aS
	goto j
L:
	aV = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if uint32(v) < uint32(aV) {
		goto M
	}
	if l1 == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	if ai != 0 {
		goto d
	}
	Fn2323(m, l1)
	a = m.M
d:
	aW = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4467(m, aW, 16906114)
	a = m.M
	B = -1
	goto k
M:
	aX = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aj = aX + v<<2
	o = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = l1
	if o == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto e
	}
	Fn2323(m, o)
	a = m.M
e:
	B = 0
	goto k
}
func Fn4818(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q, d, r, s, t, e, u, v int32
	var w, f, x, y, z, g, A, B, C, h, D, E, F, i, G, H int32
	j = l0 + 3848
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	n = l0 + 3852
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(n))) = 0
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	q = l0 + 3856
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = s
			if s != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	t = l0 + 3872
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	w = l0 + 3876
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(w))) = 0
		x = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = y
			if y != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	z = l0 + 3892
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(z))) = 0
		A = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = B
			if B != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	C = l0 + 3888
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(C))) = 0
		D = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = E
			if E != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	F = l0 + 3884
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(F))) = 0
		G = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = H
			if H != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	return
}
func Fn5057(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var ac, b, E, f, h, ad, F, G, H, ae, i, af, t, j, k, I int32
	var c, ag, J, d, ah, ai, aj, l, K, ak, L, p, al, u, g, am int32
	var an, ao, ap, N, aq, ar, O, as, at, au, av, aw, P, ax, ay, v int32
	var Q, az, n, aA, w, aB, e int32
	var R, x, q, y, S, z, A, T, U, B, V, aC, o, W, C, r int64
	var D, X, s, Y, Z, aa, ab int64
	_, _, _ = ad, ag, ak
	ac = m.G0
	b = ac - 32
	m.G0 = b
	E = 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f&E == 0 {
		goto p
	}
	G = f
q:
	if l1 == 0 {
		goto c
	}
	H = b + 24
	ae = m.G0
	i = ae - 16
	m.G0 = i
	af = Fn9177(m, 19551284, i)
	a = m.M
	if af != 0 {
		goto r
	}
	R = 9223372036854775807
	x = *(*int64)(unsafe.Add(a, uint32(i)))
	if uint64(x+9223372036) < 18446744073 {
		goto s
	}
	q = x>>63 ^ R
t:
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	y = base.I64_extend_i32_s(t)
	if t < 1 {
		goto u
	}
	if q <= y^9223372036854775807 {
		goto d
	}
	z = R
j:
	*(*int64)(unsafe.Add(a, uint32(H))) = z
v:
	m.G0 = i + 16
	if l1 < 1 {
		V = 0
		goto w
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if l1 < 1 {
		goto x
	}
	T = 9223372036854775807
	if A <= l1^T {
		goto e
	}
	B = T
k:
	V = B
w:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	aC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC + 1000000
	o = l1
	j = G
l:
	if j&1 != 0 {
		d = j
		goto y
	}
	k = j
z:
	I = 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ag = base.B2i32(c == k&255)
	if c == k&255 {
		goto A
	}
	J = c
B:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(J)
	if c == k&255 {
		e = I
		goto a
	}
	if c&1 == 0 {
		k = c
		goto z
	}
	d = c
y:
	if o == 0 {
		goto c
	}
	if l2&8 == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, _consts[96]))
	if base.B2i32(ah != 0) == 0 {
		goto m
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn4467(m, aj, 16856156)
	a = m.M
	e = ai
a:
	m.G0 = b + 32
	return e
p:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ad = base.B2i32(h == f)
	if h == f {
		goto C
	}
	F = h
D:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
	if h == f {
		e = E
		goto a
	}
	G = h
	goto q
C:
	F = f | 1
	goto D
c:
	e = 0
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(H))) = 0
	goto v
s:
	q = x * 1000000000
	goto t
d:
	z = q + y
	goto j
u:
	if t == 0 {
		goto d
	}
	S = int64(-9223372036854775807 - 1)
	if q < S-y {
		z = S
		goto j
	}
	goto d
e:
	B = l1 + A
	goto k
x:
	if l1 == 0 {
		goto e
	}
	U = int64(-9223372036854775807 - 1)
	if A < U-l1 {
		B = U
		goto k
	}
	goto e
A:
	J = k | I
	goto B
m:
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(d)
	if d&2 != 0 {
		goto E
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	K = d | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(K)
	ak = base.B2i32(l == d&255)
	if l == d&255 {
		goto F
	}
	L = l
G:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	if l != d&255 {
		j = l
		goto l
	}
E:
	p = Fn5156(m, l0, b+7, 1, o, b+8, l2&1)
	a = m.M
	if p != 0 {
		goto H
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if al == 0 {
		goto f
	}
	e = 1
	goto a
F:
	L = K
	goto G
f:
	if o < 1 {
		ab = o
		goto I
	}
	az = m.G0
	n = az - 16
	m.G0 = n
	aA = Fn9177(m, 19551284, n)
	a = m.M
	if aA != 0 {
		s = 0
		goto g
	}
	W = 9223372036854775807
	C = *(*int64)(unsafe.Add(a, uint32(n)))
	if uint64(C+9223372036) < 18446744073 {
		goto J
	}
	r = C>>63 ^ W
K:
	w = *(*int32)(unsafe.Add(a, uint32(n)+8))
	D = base.I64_extend_i32_s(w)
	if w < 1 {
		goto L
	}
	if r <= D^9223372036854775807 {
		goto h
	}
	s = W
g:
	m.G0 = n + 16
	Y = V - s
	Z = 0
	if Z < Y {
		goto M
	}
	aa = Z
N:
	ab = aa
I:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	o = ab
	j = aB
	goto l
H:
	if l2&2 == 0 {
		goto n
	}
	if p != -3 {
		goto n
	}
	u = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	am = Fn5362(m)
	a = m.M
	if am == u {
		v = u
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ao = Fn5336(m)
	a = m.M
	if an != ao {
		v = u
		goto i
	}
	ap = Fn5362(m)
	a = m.M
	if ap == 0 {
		goto b
	}
	N = g + 8
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	ar = Fn5336(m)
	a = m.M
	if aq != ar {
		goto b
	}
	O = g + 12
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = as & -3
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	au = Fn5362(m)
	a = m.M
	if au == 0 {
		goto b
	}
	av = Fn5336(m)
	a = m.M
	if at != av {
		goto b
	}
	aw = Fn7546(m, g)
	a = m.M
	if -1 < aw {
		goto b
	}
	P = g + 12
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ax | 2
	Q = -1
O:
	if 0 <= Q {
		goto f
	}
	e = 2
	goto a
n:
	if l2&4 == 0 {
		goto o
	}
	if p != -3 {
		goto o
	}
	e = 2
	goto a
i:
	Q = v
	goto O
b:
	ay = Fn4663(m, g)
	a = m.M
	v = ay
	goto i
o:
	if p == -2 {
		goto c
	}
	goto f
J:
	r = C * 1000000000
	goto K
h:
	s = r + D
	goto g
L:
	if w == 0 {
		goto h
	}
	X = int64(-9223372036854775807 - 1)
	if r < X-D {
		s = X
		goto g
	}
	goto h
M:
	aa = Y
	goto N
}
func Fn5162(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, aa, b, i, j, ab, k, ac, c, ad, B, C, ae, af, ag, l int32
	var n, ah, o, ai, d, aj, D, E, ak, al, am, p, q, an, r, ao int32
	var e, ap, F, G, aq, ar, as, s, t, at, u, au, f, av, H, I int32
	var aw, ax, ay, v, w, az, x, aA, g, aB, J, K, aC, aD, aE, y int32
	var z, aF, A, aG, h, aH, L, N, aI, aJ, O, aK, P, Q, R, aL int32
	var S, aM, aN, T, aO, aP, U, aQ, aR, aS, aT, V, aU, aV, aW, aX int64
	var W, aY, aZ, a0, a1, X, a2, a3, a4, a5, Y, a6, a7 int64
	Z = 0
	aa = m.G0
	b = aa - 16
	m.G0 = b
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	i = *(*int32)(unsafe.Add(a, _consts[98]))
	if i == Z {
		goto b
	}
	j = l1 + 256
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if ab != 0 {
		goto b
	}
	k = 0
	ac = m.G0
	c = ac - 16
	m.G0 = c
	Fn5221(m, c, l1, k)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad == k {
		goto u
	}
	aM = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
c:
	m.G0 = c + 16
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af != 0 {
		goto a
	}
b:
	ag = 0
	l = *(*int32)(unsafe.Add(a, _consts[99]))
	if l == ag {
		goto d
	}
	n = l1 + 264
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if ah != 0 {
		goto d
	}
	o = 0
	ai = m.G0
	d = ai - 16
	m.G0 = d
	Fn5221(m, d, l1, o)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj == o {
		goto v
	}
	aO = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
e:
	m.G0 = d + 16
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al != 0 {
		goto a
	}
d:
	am = 0
	p = *(*int32)(unsafe.Add(a, _consts[100]))
	if p == am {
		goto f
	}
	q = l1 + 244
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if an != 0 {
		goto f
	}
	r = 0
	ao = m.G0
	e = ao - 16
	m.G0 = e
	Fn5221(m, e, l1, r)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap == r {
		goto w
	}
	aS = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
g:
	m.G0 = e + 16
	aU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ar != 0 {
		goto a
	}
f:
	as = 0
	s = *(*int32)(unsafe.Add(a, _consts[101]))
	if s == as {
		goto h
	}
	t = l1 + 216
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if at != 0 {
		goto h
	}
	u = 0
	au = m.G0
	f = au - 16
	m.G0 = f
	Fn5221(m, f, l1, u)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == u {
		goto x
	}
	aW = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
i:
	m.G0 = f + 16
	aY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ax != 0 {
		goto a
	}
h:
	ay = 0
	v = *(*int32)(unsafe.Add(a, _consts[102]))
	if v == ay {
		goto j
	}
	w = l1 + 224
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if az != 0 {
		goto j
	}
	x = 0
	aA = m.G0
	g = aA - 16
	m.G0 = g
	Fn5221(m, g, l1, x)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if aB == x {
		goto y
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
k:
	m.G0 = g + 16
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aD != 0 {
		goto a
	}
j:
	aE = 0
	y = *(*int32)(unsafe.Add(a, _consts[103]))
	if y == aE {
		goto l
	}
	z = l1 + 248
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if aF != 0 {
		goto l
	}
	A = 0
	aG = m.G0
	h = aG - 16
	m.G0 = h
	Fn5221(m, h, l1, A)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if aH == A {
		goto z
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
m:
	m.G0 = h + 16
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aJ != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[104]))
	if -1 < O {
		Q = O
		goto n
	}
a:
	m.G0 = b + 16
	return
u:
	if i == 0 {
		C = k
		goto o
	}
	B = Fn2583(m, i)
	a = m.M
	if B != 0 {
		C = B
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16878784
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
o:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn2578(m, ae)
	a = m.M
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	goto c
v:
	if l == 0 {
		E = o
		goto p
	}
	D = Fn2583(m, l)
	a = m.M
	if D != 0 {
		E = D
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16878784
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto e
p:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn2578(m, ak)
	a = m.M
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	goto e
w:
	if p == 0 {
		G = r
		goto q
	}
	F = Fn2583(m, p)
	a = m.M
	if F != 0 {
		G = F
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16878784
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto g
q:
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn2578(m, aq)
	a = m.M
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	*(*int32)(unsafe.Add(a, uint32(q))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	goto g
x:
	if s == 0 {
		I = u
		goto r
	}
	H = Fn2583(m, s)
	a = m.M
	if H != 0 {
		I = H
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16878784
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto i
r:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn2578(m, aw)
	a = m.M
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	*(*int32)(unsafe.Add(a, uint32(t))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	goto i
y:
	if v == 0 {
		K = x
		goto s
	}
	J = Fn2583(m, v)
	a = m.M
	if J != 0 {
		K = J
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16878784
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto k
s:
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn2578(m, aC)
	a = m.M
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	goto k
n:
	R = l1 + 300
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 0 < aL {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	goto a
l:
	aK = 0
	P = *(*int32)(unsafe.Add(a, _consts[104]))
	if P < aK {
		goto a
	}
	Q = P
	goto n
z:
	if y == 0 {
		N = A
		goto t
	}
	L = Fn2583(m, y)
	a = m.M
	if L != 0 {
		N = L
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16878784
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto m
t:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn2578(m, aI)
	a = m.M
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	*(*int32)(unsafe.Add(a, uint32(z))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	goto m
}
func Fn5235(m *base.Module) int32 {
	a := m.M
	var H, aq, x, b, I, y, ar, k, as, at, au, av, aw, ax, ay, az int32
	var J, aA, z, f, g, K, L, N, O, P, aB, Q, l, R, S, h int32
	var aC, aD, n, o, T, U, p, A, aE, V, B, C, aF, c, d, W int32
	var X, Y, D, aG, Z, q, aH, aI, aJ, aK, aL, aM, aN, aO, aa, aP int32
	var E, i, j, ab, ac, ad, ae, aQ, af, r, ag, ah, aR, s, aS, t int32
	var u, ai, aj, v, ak, aT, al, w, am, an, F, aU, G, e, ao, ap int32
	_, _ = aw, aL
	H = 0
	aq = m.G0
	x = 16
	b = aq - x
	m.G0 = b
	I = 19721980
	y = b + 12
	ar = m.G0
	k = ar - x
	m.G0 = k
	as = *(*int32)(unsafe.Add(a, _consts[105]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&x != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[13]))
	aw = Fn4454(m, av, 17030080, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = au
	z = -1
h:
	m.G0 = k + 16
	if z < 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		c = H
		d = f
		goto j
	}
	if f == 19619644 {
		c = H
		d = f
		goto j
	}
	g = Fn2348(m, f, 16927578)
	a = m.M
	if g == 0 {
		goto k
	}
	K = Fn2345(m, g)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto l
	}
	Fn2323(m, g)
	a = m.M
l:
	O = 0
	if K < O {
		goto k
	}
	if K == 0 {
		goto m
	}
	C = O
n:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = C
	d = aF
j:
	if d == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	Y = 19721924
	D = b + 12
	aG = m.G0
	Z = 16
	q = aG - Z
	m.G0 = q
	aH = *(*int32)(unsafe.Add(a, _consts[106]))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if aI&Z != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[13]))
	aL = Fn4454(m, aK, 17030080, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ
	E = -1
o:
	m.G0 = q + 16
	if E < 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		G = c
		e = i
		goto q
	}
	if i == 19619644 {
		G = c
		e = i
		goto q
	}
	j = Fn2348(m, i, 16927578)
	a = m.M
	if j == 0 {
		goto r
	}
	ab = Fn2345(m, j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto s
	}
	Fn2323(m, j)
	a = m.M
s:
	if ab < 0 {
		goto r
	}
	if ab == 0 {
		goto t
	}
	F = c
u:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = F
	e = aU
q:
	if e == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	m.G0 = b + 16
	return G
i:
	A = 0
	aE = m.G0
	V = 16
	B = aE - V
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = A
	Fn4472(m, 16784421, A, A)
	a = m.M
	m.G0 = B + V
	C = -1
	goto n
v:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	J = *(*int32)(unsafe.Add(a, uint32(az+3840)))
	if J == 0 {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		z = ax
		goto h
	}
	aA = Fn1954(m, J, I, y)
	a = m.M
	z = aA
	goto h
m:
	h = 0
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aD = m.G0
	n = aD - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aC
	o = Fn920(m, 19712252, n+12, -2147483647, h)
	a = m.M
	if o != 0 {
		goto x
	}
	p = -1
c:
	m.G0 = n + 16
	if -1 < p {
		C = h
		goto n
	}
	goto i
k:
	P = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = aB + 88
	l = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	if l == P {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto d
	}
	Fn2323(m, l)
	a = m.M
d:
	goto m
x:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		p = h
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		p = h
		goto c
	}
	Fn2323(m, o)
	a = m.M
	p = h
	goto c
p:
	ak = 0
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	al = aT + 88
	w = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	if w == ak {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	if an != 0 {
		goto e
	}
	Fn2323(m, w)
	a = m.M
e:
	F = -1
	goto u
w:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(aO+3840)))
	if aa == 0 {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = aM
		goto o
	}
	aP = Fn1954(m, aa, Y, D)
	a = m.M
	E = aP
	goto o
t:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = 0
	aS = m.G0
	t = aS - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aR
	u = Fn920(m, 19712252, t+12, -2147483647, s)
	a = m.M
	if u != 0 {
		goto y
	}
	v = -1
f:
	m.G0 = t + 16
	if -1 < v {
		F = c
		goto u
	}
	goto p
r:
	ae = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	af = aQ + 88
	r = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	if r == ae {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto g
	}
	Fn2323(m, r)
	a = m.M
g:
	goto t
y:
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		v = s
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		v = s
		goto f
	}
	Fn2323(m, u)
	a = m.M
	v = s
	goto f
}
func Fn5323(m *base.Module, l0 int32) {
	a := m.M
	var F, j, o, G, H, p, I, q, f, J, g, K, r, s, t, d int32
	var b, L, u, v, w, N, h, O, x, P, k, Q, R, l, y, S int32
	var z, T, A, n, U, V, W, i, X, B, C, D, e, c, Y, E int32
	_, _, _, _, _, _, _, _, _, _ = F, G, J, K, L, R, S, W, X, Y
	F = 920
	j = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if j != 0 {
		goto f
	}
	o = 1
g:
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(o)
	if j == 0 {
		goto h
	}
	G = Fn5057(m, 19666088, -1, 0)
	a = m.M
h:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if H == 0 {
		goto i
	}
	f = 19670968
j:
	J = 920
	g = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	K = base.B2i32(g == 1)
	if g == 1 {
		goto k
	}
	r = g
l:
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(r)
	if g == 1 {
		goto a
	}
	s = 19666088
	t = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if t&1 == 0 {
		goto b
	}
	d = t
m:
	if d&2 == 0 {
		goto n
	}
	Fn5157(m, s, 1905, s)
	a = m.M
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if f != 0 {
		goto o
	}
	if v != 0 {
	}
	w = l0 + 16
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = N & -17
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = h
	*(*int32)(unsafe.Add(a, _consts[16])) = h
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4651(m, O, l0, h)
	a = m.M
	return
f:
	o = j
	goto g
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[109]))))
	if I != 0 {
		goto p
	}
	q = 0
q:
	f = q
	goto j
p:
	q = p + 5616
	goto q
k:
	r = 0
	goto l
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	goto b
n:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	L = base.B2i32(b == d&255)
	if b == d&255 {
		goto s
	}
	u = b
t:
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(u)
	if b == d&255 {
		goto a
	}
	if b&1 != 0 {
		d = b
		goto m
	}
	goto r
s:
	u = 0
	goto t
o:
	if v != 0 {
	}
	x = l0 + 16
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = P & -17
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 2
	k = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = k
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4651(m, Q, l0, k)
	a = m.M
	R = 920
	l = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if l != 0 {
		goto u
	}
	y = 1
v:
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(y)
	if l == 0 {
		goto w
	}
	S = Fn5057(m, 19666088, -1, 0)
	a = m.M
w:
	z = f + 8
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	A = T + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto c
	}
	n = f + 4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(V)
	if uint32(U) < 2 {
		goto c
	}
	Fn5158(m, n)
	a = m.M
c:
	W = 920
	i = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	X = base.B2i32(i == 1)
	if i == 1 {
		goto x
	}
	B = i
y:
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(B)
	if i == 1 {
		goto d
	}
	C = 19666088
	D = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if D&1 == 0 {
		goto e
	}
	e = D
z:
	if e&2 == 0 {
		goto A
	}
	Fn5157(m, C, 1905, C)
	a = m.M
d:
	return
u:
	y = l
	goto v
x:
	B = 0
	goto y
e:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto e
A:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	Y = base.B2i32(c == e&255)
	if c == e&255 {
		goto C
	}
	E = c
D:
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(E)
	if c == e&255 {
		goto d
	}
	if c&1 != 0 {
		e = c
		goto z
	}
	goto B
C:
	E = 0
	goto D
}
func Fn5340(m *base.Module) int32 {
	a := m.M
	var h, G, ar, H, y, as, at, p, q, au, av, I, d, J, K, L int32
	var N, O, z, P, aw, Q, ax, e, ay, az, A, R, aA, S, r, T int32
	var c, U, aB, aC, V, aD, W, i, aE, s, t, aF, aG, j, aH, X int32
	var u, Y, f, aI, Z, B, C, aa, b, ab, k, aJ, l, ac, ad, ae int32
	var af, v, D, aK, aL, aM, ag, ah, aN, E, ai, aj, ak, F, al, am int32
	var n, aO, w, aP, an, ao, ap, o, g, aQ, aq, x int32
	_, _, _, _, _, _, _ = az, aA, aH, aI, aO, aP, aQ
	h = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = m.G0
	H = 16
	y = ar - H
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = h
	as = Fn5582(m, G, 16819834, h, h)
	a = m.M
	m.G0 = y + H
	if as < 0 {
		x = h
		goto d
	}
	at = 0
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	if q == at {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110]))) = au
	av = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111]))) = av + -1
	Fn2386(m, q)
	a = m.M
	d = q
m:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[16]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	z = d + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = z
	P = d + -4
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | aw&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = J
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = J
	Q = K + 3824
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = z
	e = d
n:
	if e == 0 {
		x = h
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(G+8)))
	az = 920
	A = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if A != 0 {
		goto o
	}
	R = 1
p:
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(R)
	if A == 0 {
		goto q
	}
	aA = Fn5057(m, 19666088, -1, 0)
	a = m.M
q:
	S = *(*int32)(unsafe.Add(a, uint32(ay+3696)))
	if S == 0 {
		goto r
	}
	r = S
s:
	T = *(*int32)(unsafe.Add(a, uint32(r+56)))
	if T == 0 {
		goto f
	}
	c = T
t:
	U = int32(*(*int8)(unsafe.Add(a, uint32(c+38))))
	if 2 < U {
		goto u
	}
	if U == 1 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	V = aC & -2
	aD = *(*int32)(unsafe.Add(a, uint32(V+120)))
	if uint32(V+aD<<1+128) <= uint32(aB) {
		goto g
	}
u:
	W = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if W != 0 {
		c = W
		goto t
	}
f:
	ak = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ak != 0 {
		r = ak
		goto s
	}
r:
	n = e
e:
	aO = 920
	w = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	aP = base.B2i32(w == 1)
	if w == 1 {
		goto v
	}
	an = w
w:
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(an)
	if w == 1 {
		x = n
		goto d
	}
	ao = 19666088
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if ap&1 == 0 {
		goto h
	}
	o = ap
x:
	if o&2 == 0 {
		goto y
	}
	Fn5157(m, ao, 1905, ao)
	a = m.M
z:
	x = n
d:
	return x
l:
	I = Fn4588(m, 19611248)
	a = m.M
	if I != 0 {
		d = I
		goto m
	}
	Fn1928(m, 19614452)
	a = m.M
	e = 0
	goto n
o:
	R = A
	goto p
a:
	F = 0
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		n = F
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		n = F
		goto e
	}
	Fn2323(m, e)
	a = m.M
	n = F
	goto e
g:
	i = *(*int32)(unsafe.Add(a, uint32(r+108)))
	if 1024 < uint32(i) {
		goto A
	}
	b = i<<4 + 19674560
b:
	if b == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if ab != 0 {
		v = ab
		goto i
	}
	k = Fn4477(m)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	l = Fn1510(m, aJ&-2)
	a = m.M
	if l != 0 {
		goto B
	}
	if k == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto c
	}
	Fn2323(m, k)
	a = m.M
C:
	if l != 0 {
		v = l
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
A:
	if 1073741823 < uint32(i) {
		goto D
	}
	aE = 0
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	if t == aE {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28]))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29]))) = aG + -1
	Fn2386(m, t)
	a = m.M
	u = t
F:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = i
	Y = 8
	*(*int32)(unsafe.Add(a, uint32(u+Y))) = Y
	b = u
	goto b
D:
	f = Fn2589(m, 20)
	a = m.M
	if f != 0 {
		goto G
	}
	aI = Fn4493(m)
	a = m.M
	b = 0
	goto b
E:
	j = Fn2589(m, 16)
	a = m.M
	if j == 0 {
		aH = Fn4493(m)
		a = m.M
		b = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	X = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = X + 1
H:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	u = j
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	Z = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = Z + 1
I:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 16
	B = i
	C = f + 12
J:
	*(*int32)(unsafe.Add(a, uint32(C))) = B & 1073741823
	aa = int32(uint32(B) >> 30)
	if aa != 0 {
		B = aa
		C = C + 4
		goto J
	}
	b = f
	goto b
i:
	D = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if aK&32 != 0 {
		goto K
	}
	if D == 19614240 {
		goto L
	}
	aL = Fn2866(m, D, 19614240)
	a = m.M
	if aL == 0 {
		goto M
	}
L:
	aM = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, aM, 16789825)
	a = m.M
	E = -1
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	if E < 0 {
		goto a
	}
	goto f
c:
	goto C
B:
	Fn4456(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l
	*(*int32)(unsafe.Add(a, uint32(l+12))) = c
	goto c
K:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 1
N:
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ah + 1
O:
	aN = Fn1946(m, e, b, v)
	a = m.M
	E = aN
	goto j
M:
	Fn4503(m, 16937485, 2799)
	a = m.M
	E = -1
	goto j
v:
	an = 0
	goto w
h:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	goto h
y:
	g = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	aQ = base.B2i32(g == o&255)
	if g == o&255 {
		goto Q
	}
	aq = g
R:
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(aq)
	if g == o&255 {
		goto z
	}
	if g&1 != 0 {
		o = g
		goto x
	}
	goto P
Q:
	aq = 0
	goto R
}
func Fn5522(m *base.Module, l0 int32) {
	a := m.M
	var k, b, l, n, c, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = k
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == k {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if f == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if g == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if h == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if i == 0 {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if j == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				Fn2323(m, j)
				a = m.M
			}
		}
	}
	Fn2592(m, l0)
	a = m.M
	return
}
func Fn5810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, z, A, b, c, B, k, C, l, n, ae, D, h, i, o int32
	var E, F, af, ag, G, p, q, ah, H, I, d, e, f, J, K, L int32
	var r, s, N, O, j, t, P, Q, R, S, ai, T, u, v, aj, U int32
	var V, w, g int32
	var W, X, Y, ak, al, Z, aa, ab, ac, am, an, ad int64
	x = 16
	y = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	z = *(*int32)(unsafe.Add(a, uint32(l1+x)))
	if y < z {
		g = 0
		goto a
	}
	A = 20
	b = l0 + A
	c = z + -1
	B = c << 2
	k = b + B
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	l = l1 + A
	n = l + B
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	D = ae + 1
	h = base.I32_div_u_s(C, D)
	if uint32(C) < uint32(D) {
		e = y
		f = c
		goto c
	}
	W = 0
	i = b
	o = l
	X = W
	Y = W
f:
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	al = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	Z = al*base.I64_extend_i32_u(h) + Y
	aa = ak - (X + Z&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(i))) = uint32(aa)
	E = 4
	ab = 32
	F = o + E
	if uint32(F) <= uint32(n) {
		i = i + E
		o = F
		X = int64(uint64(aa)>>(uint(ab)%64)) & 1
		Y = int64(uint64(Z) >> (uint(ab) % 64))
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if af == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	e = ag
	f = c
c:
	J = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if e != J {
		goto h
	}
	K = e << 2
	L = b + K
	r = K + l1 + 16
i:
	s = L + -4
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if N == O {
		goto j
	}
	if uint32(O) <= uint32(N) {
		goto b
	}
	g = h
a:
	return g
g:
	G = k + -4
	if uint32(b) < uint32(G) {
		goto k
	}
	d = c
d:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = d
	e = d
	f = d
	goto c
k:
	p = c
	q = G
l:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if ah != 0 {
		d = p
		goto d
	}
	H = p + -1
	I = q + -4
	if uint32(b) < uint32(I) {
		p = H
		q = I
		goto l
	}
	d = H
	goto d
b:
	j = b
	t = l
	ac = 0
m:
	am = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	an = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	ad = am - (ac + an)
	*(*uint32)(unsafe.Add(a, uint32(j))) = uint32(ad)
	P = 4
	Q = t + P
	if uint32(Q) <= uint32(n) {
		j = j + P
		t = Q
		ac = int64(uint64(ad)>>32) & 1
		goto m
	}
	R = h + 1
	S = b + f<<2
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if ai != 0 {
		g = R
		goto a
	}
	T = S + -4
	if uint32(T) <= uint32(b) {
		w = f
		goto e
	}
	u = T
	v = f
n:
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if aj != 0 {
		w = v
		goto e
	}
	U = v + -1
	V = u + -4
	if uint32(b) < uint32(V) {
		u = V
		v = U
		goto n
	}
	w = U
e:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = w
	g = R
	goto a
h:
	if e-J < 0 {
		g = h
		goto a
	}
	goto b
j:
	if uint32(b) < uint32(s) {
		L = s
		r = r + -4
		goto i
	}
	goto b
	goto b
}
func Fn5875(m *base.Module, l0 int32) int32 {
	a := m.M
	var aE, c, o, aF, aG, aH, K, t, L, aI, p, N, O, aJ, aK, z int32
	var aL, P, aM, Q, h, aN, R, S, aO, aP, T, U, aQ, aR, V, W int32
	var A, aS, f, aT, B, k, aU, aV, aW, aX, X, aY, aZ, a0, a1, a2 int32
	var a3, b, a4, Y, C, a5, a6, Z, D, a7, d, a8, a9, ba, bb, q int32
	var bc, aa, ab, ac, bd, be, bf, ad, ae, E, af, ag, bg, bh, bi, F int32
	var ah, G, ai, bj, bk, bl, bm, e, aj, i, bn, ak, u, al, am, an int32
	var bo, ao, H, bp, bq, br, bs, g, bt, bu, bv, bw, j, bx, by, l int32
	var ap, aq, n, ar, as, bz, at, au, av, v, bA, aw, ax, ay, I, w int32
	var bB, az, bC, r, s, aA, aB, aC, aD, x, y, bD, bE, bF, J int32
	_, _, _, _, _, _ = aP, aR, bi, bl, bm, bA
	aE = m.G0
	c = aE - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[113]))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if -1 < aF {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+56))
	t = aG
i:
	if -1 < t {
		L = t
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8
	L = -1
u:
	aI = m.G0
	p = aI - 32
	m.G0 = p
	N = Fn9199(m, L, p+8)
	a = m.M
	if N != 0 {
		z = N
		goto e
	}
	O = 59
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aJ != 2 {
		z = O
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if aK&36 != 0 {
		z = O
		goto e
	}
	P = 1
v:
	m.G0 = p + 32
	if P != 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	if aM == 0 {
		goto j
	}
w:
	Q = 0
	h = Fn1784(m, Q)
	a = m.M
	if h == Q {
		goto x
	}
	aN = Fn4925(m, 16795742, h)
	a = m.M
	if aN < 0 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if V == 0 {
		goto d
	}
	W = 0
	if V == W {
		f = W
		goto l
	}
	A = Fn9306(m, 16962475)
	a = m.M
	if A == 0 {
		goto z
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aS != 0 {
		f = A
		goto l
	}
z:
	f = 0
l:
	if f == 0 {
		goto d
	}
	aT = 0
	B = Fn9540(m, f)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	if aU == aT {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	aX = Fn3308(m, f, B, aV, aW, 0)
	a = m.M
	b = aX
m:
	if b == 0 {
		w = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	a4 = m.G0
	Y = 16
	C = a4 - Y
	m.G0 = C
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	a6 = Fn5582(m, a5, 16848963, 16963679, c)
	a = m.M
	m.G0 = C + Y
	if a6 < 0 {
		w = f
		goto f
	}
	Z = 16848548
	D = 0
	a7 = m.G0
	d = a7 - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	a8 = Fn5583(m, 16865454, 16873410, d+16)
	a = m.M
	if a8 < D {
		e = D
		goto a
	}
	a9 = Fn3376(m, b, d+28)
	a = m.M
	if a9 != 0 {
		goto B
	}
	e = 0
a:
	m.G0 = d + 32
	if e != 0 {
		goto C
	}
	aj = 0
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = bn + 88
	u = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	if u == aj {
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
	Fn2323(m, u)
	a = m.M
g:
	an = 0
	bo = m.G0
	ao = 16
	H = bo - ao
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = an
	bp = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn5580(m, 19721924, bp, 17035710, an)
	a = m.M
	m.G0 = H + ao
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = i
	br = *(*int32)(unsafe.Add(a, _consts[117]))
	bs = m.G0
	g = bs - 64
	m.G0 = g
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	if i == bq {
		goto D
	}
	if i != 27 {
		goto E
	}
	bu = Fn7545(m)
	a = m.M
	if bu != 0 {
		goto b
	}
E:
	bv = Fn5862(m, i)
	a = m.M
	j = bv
F:
	if j == 0 {
		goto b
	}
	if b == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	bx = Fn5125(m, 17017972, g+16)
	a = m.M
	l = bx
H:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto n
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto n
	}
	Fn2323(m, j)
	a = m.M
n:
	if l == 0 {
		goto b
	}
	n = Fn901(m, br, l, 0)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto o
	}
	Fn2323(m, l)
	a = m.M
o:
	if n == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n+4)))
	Fn4458(m, bt, bz, n)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto b
	}
	Fn2323(m, n)
	a = m.M
b:
	m.G0 = g + 64
	w = i
f:
	bB = Fn5392(m, c+28)
	a = m.M
	if bB == 0 {
		goto I
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	r = az
	s = 1
J:
	if b == 0 {
		x = r
		y = s
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aA {
		x = r
		y = s
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	if aB != 0 {
		x = r
		y = s
		goto h
	}
	aC = r
	aD = s
K:
	Fn2323(m, b)
	a = m.M
	x = aC
	y = aD
h:
	if y != 0 {
		J = x
		goto p
	}
d:
	bD = Fn5877(m, c+12)
	a = m.M
	if bD == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = bE
p:
	m.G0 = c + 32
	return J
j:
	bF = Fn5878(m, l0, 0)
	a = m.M
	J = bF
	goto p
t:
	aH = Fn9469(m, o)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if aH == 0 {
		t = K
		goto i
	}
	Fn9470(m, o)
	a = m.M
	t = K
	goto i
e:
	aL = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = z
	P = aL
	goto v
c:
	goto k
x:
	aQ = *(*int32)(unsafe.Add(a, _consts[7]))
	aR = Fn9501(m, 17034648, 31, 1, aQ)
	a = m.M
	Fn5384(m)
	a = m.M
	goto c
y:
	aO = *(*int32)(unsafe.Add(a, _consts[7]))
	aP = Fn9501(m, 17034648, 31, 1, aO)
	a = m.M
	Fn5384(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
	goto k
A:
	X = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	if X != 0 {
		aY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
		aZ = Fn3339(m, f, B, X, aY)
		a = m.M
		b = aZ
		goto m
	}
	a0 = Fn5310(m, k)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+76)))
	a2 = Fn3358(m, a1)
	a = m.M
	a3 = Fn3371(m, f, B, a2, 0)
	a = m.M
	b = a3
	goto m
C:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509440
	av = 0
	v = Fn5376(m, e, b, av, c+16)
	a = m.M
	bA = Fn9472(m, e)
	a = m.M
	if v == av {
		w = e
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto q
	}
	Fn2323(m, v)
	a = m.M
q:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		goto d
	}
	I = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto d
	}
	aC = I
	aD = 0
	goto K
B:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+28))
L:
	bb = Fn4657(m)
	a = m.M
	q = Fn9483(m, ba+16, Z)
	a = m.M
	Fn4658(m, bb)
	a = m.M
	bc = 0
	aa = base.B2i32(q != bc)
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	ac = aa | base.B2i32(ab != 27)
	if ac != 0 {
		ad = aa
		ae = ab
		goto M
	}
	bd = Fn7545(m)
	a = m.M
	if bd == 0 {
		goto L
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[10]))
	ad = be
	ae = bf
M:
	E = *(*int32)(unsafe.Add(a, uint32(d)+28))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ag
	if ag != 0 {
		goto r
	}
	Fn2323(m, E)
	a = m.M
r:
	if ac == 0 {
		e = 0
		goto a
	}
	if ad == 0 {
		bg = 0
		*(*int32)(unsafe.Add(a, _consts[10])) = ae
		bh = *(*int32)(unsafe.Add(a, _consts[117]))
		bi = Fn4494(m, bh, b)
		a = m.M
		e = bg
		goto a
	}
	F = 0
	ah = Fn9480(m, q)
	a = m.M
	G = Fn9165(m, ah, 1, F)
	a = m.M
	if G < F {
		goto s
	}
	ai = G | 1
	if ai != G {
		goto N
	}
	e = q
	goto a
s:
	bk = *(*int32)(unsafe.Add(a, _consts[117]))
	bl = Fn4497(m, bk)
	a = m.M
	bm = Fn9472(m, q)
	a = m.M
	e = F
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	bj = Fn9165(m, ah, 2, d)
	a = m.M
	if bj <= -1 {
		goto s
	}
	e = q
	goto a
D:
	bw = Fn3310(m, 16839811)
	a = m.M
	j = bw
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	by = Fn5125(m, 17017967, g)
	a = m.M
	l = by
	goto H
I:
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5378(m, bC, 1)
	a = m.M
	r = w
	s = 0
	goto J
}
func Fn5957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, c, ab, u, k, z, l, v, n, i, A, j, ac, ad, ae, f int32
	var af, ag, ah, B, ai, C, aj, D, w, x, g, q, ak, b, al, E int32
	var o, am, an, F, G, ao, H, I, ap, aq, ar, d, J, as, at, h int32
	var au, av, aw, K, ax, L, ay, N, O, az, P, aA, p, r, Q, R int32
	var s, S, T, U, t, V, W, X, Y, aB, aC, aD, Z, e int32
	var y int64
	_, _, _, _, _, _, _ = ai, ao, ap, aq, ar, ax, aC
	aa = m.G0
	c = aa - 48
	m.G0 = c
	if l3 == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	u = ab + l2
f:
	k = 0
	z = Fn4625(m, l1, l2, k, l3, 19855476, 2, 3, k, k, c)
	a = m.M
	if z == k {
		e = k
		goto a
	}
	l = z
	v = u
i:
	n = *(*int32)(unsafe.Add(a, uint32(l+4)))
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	A = 0
	if v == 2 {
		w = A
		x = A
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if j == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if ad&32 != 0 {
		goto j
	}
	ae = m.G0
	f = ae - 16
	m.G0 = f
	af = *(*int32)(unsafe.Add(a, _consts[13]))
	if j != 19619644 {
		goto k
	}
	B = 16896318
l:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16795654
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17028745
	*(*int32)(unsafe.Add(a, uint32(f))) = 16936025
	ai = Fn4454(m, af, 16823403, f)
	a = m.M
	m.G0 = f + 16
	e = 0
a:
	m.G0 = c + 48
	return e
h:
	if l1 == 0 {
		u = l2
		goto f
	}
	if l2&-2 != 2 {
		u = l2
		goto f
	}
	l = l1
	v = l2
	goto i
c:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	q = 16864252
	ak = m.G0
	b = ak - 64
	m.G0 = b
	if i != 0 {
		goto m
	}
	al = Fn5303(m)
	a = m.M
	o = al
n:
	am = Fn5287(m, o)
	a = m.M
	if am == 0 {
		goto o
	}
	if x == 0 {
		d = o
		goto b
	}
	an = Fn5288(m, o)
	a = m.M
	if an == 5 {
		d = o
		goto b
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[119]))
	if i != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	ao = Fn4454(m, G, 16841643, b)
	a = m.M
	d = F
b:
	m.G0 = b + 64
	if d != 0 {
		goto q
	}
	e = 0
	goto a
g:
	C = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l+12)))
	D = Fn2345(m, aj)
	a = m.M
	if D < C {
		e = C
		goto a
	}
	w = j
	x = D
	goto c
j:
	if v != 3 {
		goto g
	}
	w = j
	x = 0
	goto c
k:
	ag = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	B = ah
	goto l
q:
	J = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if J != 19605664 {
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(n+24)))
	L = as
s:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	ay = Fn4391(m, g, L, 0, c+24)
	a = m.M
	if -1 < ay {
		goto t
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if O != -5524 {
		goto u
	}
	Fn4479(m)
	a = m.M
	P = 0
v:
	aA = Fn4473(m, g, P)
	a = m.M
	if aA == 0 {
		S = -1
		goto w
	}
	p = Fn4461(m, g)
	a = m.M
	r = Fn1184(m, p)
	a = m.M
	if r != 0 {
		goto x
	}
	s = p
d:
	Fn4451(m, g, s)
	a = m.M
	S = 0
w:
	if -1 < S {
		e = N
		goto a
	}
	T = 0
	U = g + 88
	t = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	if t == T {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = W
	if W != 0 {
		goto e
	}
	Fn2323(m, t)
	a = m.M
e:
	e = N
	goto a
m:
	E = Fn5305(m, i)
	a = m.M
	if E != 0 {
		o = E
		goto n
	}
	d = 0
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	ar = Fn4454(m, G, 16960397, b+16)
	a = m.M
	d = F
	goto b
o:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[119]))
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
		ap = Fn4454(m, I, 17003731, b+32)
		a = m.M
		d = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	aq = Fn4454(m, I, 17003773, b+48)
	a = m.M
	d = H
	goto b
r:
	if J == 19578504 {
		L = n
		goto s
	}
	at = m.G0
	h = at - 16
	m.G0 = h
	au = *(*int32)(unsafe.Add(a, _consts[13]))
	if n != 19619644 {
		goto y
	}
	K = 16896318
z:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16855970
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(h))) = 16936011
	ax = Fn4454(m, au, 16823403, h)
	a = m.M
	m.G0 = h + 16
	e = 0
	goto a
y:
	av = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+12)))
	K = aw
	goto z
t:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	X = c + 24
	Y = 0
	aB = Fn5954(m, g, d, X, Y, w, c+16)
	a = m.M
	aC = Fn4383(m, X, Y)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aB < 0 {
		goto A
	}
	Z = 19619644
B:
	e = Z
	goto a
u:
	az = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[120])))
	P = az
	goto v
x:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		s = r
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		s = r
		goto d
	}
	Fn2323(m, p)
	a = m.M
	s = r
	goto d
A:
	Z = aD
	goto B
}
func Fn5962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, k, ad, n, r, h, w, x, y, z, c, s, ae, af, A, B int32
	var ag, ah, d, C, b, i, e, l, D, E, ai, F, G, H, I, f int32
	var J, K, L, N, O, o, P, aj, Q, ak, R, al, am, S, p, T int32
	var U, t, V, g, an, u, W, q, X, Y, Z, aa, ao, ap, aq, j int32
	var ab, v int64
	_ = aq
	ac = m.G0
	k = ac - 16
	m.G0 = k
	if l3 == 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	r = ad
e:
	h = 0
	w = Fn4625(m, l1, l2, h, l3, 19855856, h, 1, h, h, k+12)
	a = m.M
	if w == h {
		j = h
		goto c
	}
	x = w
	y = r
l:
	z = 19619644
	if l2 == 0-y {
		s = z
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	if c == 0 {
		s = c
		goto f
	}
	if c != 19619644 {
		goto m
	}
	s = c
f:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	A = af + 88
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	if B != 0 {
		d = B
		C = s
		goto g
	}
	j = z
c:
	m.G0 = k + 16
	return j
k:
	n = 0
	if l1 == n {
		r = n
		goto e
	}
	if uint32(l2) < 2 {
		x = l1
		y = n
		goto l
	}
	r = n
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[13]))
	aq = Fn4454(m, ap, 16959441, k)
	a = m.M
	j = ao
	goto c
g:
	b = Fn4398(m, d)
	a = m.M
	if b != 0 {
		goto o
	}
	o = 0
p:
	if d == C {
		j = o
		goto c
	}
	P = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if Q == P {
		R = P
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = ak
q:
	if R == 0 {
		goto r
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	S = am + 88
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	if p == al {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto d
	}
	Fn2323(m, p)
	a = m.M
d:
	j = o
	goto c
m:
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+87))))
	if ah&64 == 0 {
		goto n
	}
	d = c
	C = c
	goto g
o:
	i = 0
	e = Fn4403(m, b)
	a = m.M
	if e == 0 {
		f = i
		goto b
	}
	l = Fn4397(m, b)
	a = m.M
	if l != 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		f = i
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E == 0 {
		goto h
	}
	f = i
b:
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if J == 0 {
		goto t
	}
	Fn2578(m, J)
	a = m.M
t:
	K = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if K == 0 {
		goto u
	}
	Fn2578(m, K)
	a = m.M
u:
	L = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if L == 0 {
		goto v
	}
	Fn2578(m, L)
	a = m.M
v:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	N = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if N == 0 {
		goto w
	}
	Fn2578(m, N)
	a = m.M
w:
	O = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if O == 0 {
		goto x
	}
	Fn2578(m, O)
	a = m.M
x:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn2578(m, b)
	a = m.M
	o = f
	goto p
h:
	Fn2323(m, e)
	a = m.M
	f = i
	goto b
s:
	ai = Fn2354(m, e, 16924665, l)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	if G != 0 {
		goto i
	}
	Fn2323(m, l)
	a = m.M
i:
	if !(ai <= -1) {
		f = e
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		f = i
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		f = i
		goto b
	}
	goto h
r:
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	V = t + 88
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	if g != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = d
j:
	j = o
	goto c
a:
	goto j
y:
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if an == 0 {
		goto z
	}
	u = t + 88
	W = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	Fn1187(m, g, d)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	if q == W {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto a
	}
	Fn2323(m, q)
	a = m.M
	goto j
z:
	*(*int32)(unsafe.Add(a, uint32(t+88))) = d
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto a
	}
	Fn2323(m, g)
	a = m.M
	goto a
}
func Fn5997(m *base.Module, l0 int32) int32 {
	a := m.M
	var ag, s, B, ah, ai, C, aj, ak, al, t, am, an, k, ao, ap, aq int32
	var u, ar, D, E, as, v, l, at, F, G, H, I, g, e, au, J int32
	var w, av, K, aw, ax, ay, n, az, d, h, aA, L, N, O, aB, x int32
	var P, Q, b, aC, aD, aE, aF, R, S, T, f, aG, U, V, c, aH int32
	var aI, aJ, aK, W, X, Y, Z, aL, y, aa, aM, aN, ab, aO, z, aP int32
	var aQ, ac, o, i, ad, p, aR, ae, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, q, a1, af, r, a2, a3, j, a4, a5 int32
	var a6, A int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ag, ah, ai, am, at, au, ax, aL, aM, aO, aP, aS, aW, aZ, a1, a4
	ag = 0
	s = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if s != 0 {
		goto q
	}
	B = 1
r:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(B)
	if s != 0 {
		ah = Fn5057(m, 19949440, -1, 1)
		a = m.M
	}
	ai = 0
	C = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = C + 1
	if C != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, _consts[123]))
	if aj != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = 1
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if ak != 0 {
		goto s
	}
	al = 1
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(al)
s:
	t = 19666336
	am = Fn9331(m, t)
	a = m.M
	an = Fn9332(m, t, 19551284)
	a = m.M
	if an != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = t
e:
	k = Fn2575(m, 1)
	a = m.M
	if k == 0 {
		goto t
	}
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ao)
t:
	if k != 0 {
		goto u
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = aq + -1
	u = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	ar = base.B2i32(u == 1)
	if u == 1 {
		goto v
	}
	D = u
w:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(D)
	E = -11
	if ar == 0 {
		G = E
		goto f
	}
	w = E
g:
	av = Fn5977(m, w, l0, -1)
	a = m.M
	if av != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if K == 19619052 {
		goto i
	}
	aw = Fn2866(m, K, 19619052)
	a = m.M
	if aw != 0 {
		goto i
	}
	ax = Fn4492(m)
	a = m.M
	n = 0
x:
	az = *(*int32)(unsafe.Add(a, _consts[126]))
	d = Fn1927(m)
	a = m.M
	if d != 0 {
		goto y
	}
	b = 0
z:
	if b == 0 {
		goto a
	}
	aC = Fn2836(m, b)
	a = m.M
	if aC != 0 {
		goto j
	}
	aD = Fn2928(m, b)
	a = m.M
	if 0 <= aD {
		goto j
	}
	R = -1
A:
	if -1 < R {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T == 0 {
		Z = b
		goto k
	}
a:
	aL = 0
	y = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if y != 0 {
		goto C
	}
	aa = 1
D:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(aa)
	if y == 0 {
		goto E
	}
	Fn5082(m, 19949440)
	a = m.M
E:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[122]))
	ab = aN + -1
	*(*int32)(unsafe.Add(a, _consts[122])) = ab
	if ab != 0 {
		goto F
	}
	aO = 0
	z = *(*int32)(unsafe.Add(a, _consts[127]))
	aP = Fn5715(m, z, 1)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, _consts[128]))
	if a6 < 1 {
		goto l
	}
	aQ = 0
	ac = *(*int32)(unsafe.Add(a, _consts[129]))
	if ac == aQ {
		goto l
	}
	o = ac
G:
	i = *(*int32)(unsafe.Add(a, uint32(o+20)))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn2578(m, o)
	a = m.M
	p = i + 4
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	ae = 1
	aS = Fn5715(m, aR, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn5714(m, aT)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if aU < ae {
		goto H
	}
I:
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = Fn5715(m, aV, 1)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn5714(m, aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < aY {
		goto I
	}
H:
	Fn5994(m, i)
	a = m.M
	if ad != 0 {
		o = ad
		goto G
	}
l:
	aZ = 0
	A = 0
	*(*int64)(unsafe.Add(a, _consts[130])) = A
	*(*int64)(unsafe.Add(a, _consts[128])) = A
	*(*int64)(unsafe.Add(a, _consts[127])) = A
	Fn5714(m, z)
	a = m.M
	Fn5712(m, z)
	a = m.M
F:
	a0 = 0
	q = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	a1 = base.B2i32(q == 1)
	if q == 1 {
		goto J
	}
	af = q
K:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(af)
	if q == 1 {
		goto h
	}
	Fn5083(m, 19949440)
	a = m.M
h:
	return -1
q:
	B = s
	goto r
f:
	H = 19949440
	I = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if I&1 == 0 {
		goto m
	}
	g = I
L:
	if g&2 == 0 {
		goto M
	}
	Fn5157(m, H, 1905, H)
	a = m.M
N:
	w = G
	goto g
d:
	v = 0
	l = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	at = base.B2i32(l == 1)
	if l == 1 {
		goto O
	}
	F = l
P:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(F)
	if l == 1 {
		w = v
		goto g
	}
	G = v
	goto f
u:
	as = 0
	*(*int64)(unsafe.Add(a, _consts[130])) = 1
	*(*int64)(unsafe.Add(a, _consts[128])) = 0
	*(*int32)(unsafe.Add(a, _consts[127])) = k
	*(*int32)(unsafe.Add(a, _consts[129])) = as
	goto d
v:
	D = ap
	goto w
O:
	F = v
	goto P
m:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	goto m
M:
	e = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	au = base.B2i32(e == g&255)
	if e == g&255 {
		goto R
	}
	J = e
S:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(J)
	if e == g&255 {
		goto N
	}
	if e&1 != 0 {
		g = e
		goto L
	}
	goto Q
R:
	J = 0
	goto S
T:
	*(*int64)(unsafe.Add(a, uint32(n+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(n+8))) = c
	r = *(*int32)(unsafe.Add(a, _consts[16]))
	if r != 0 {
		goto U
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	n = ay
	goto x
y:
	h = Fn3310(m, 16998694)
	a = m.M
	if h != 0 {
		goto V
	}
	x = 0
n:
	if d == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	b = x
	goto z
W:
	aB = Fn4508(m, 16839166, az, d)
	a = m.M
	x = aB
	goto n
V:
	aA = Fn2031(m, d, 16943370, h)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto o
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto o
	}
	Fn2323(m, h)
	a = m.M
o:
	O = 0
	if aA < O {
		x = O
		goto n
	}
	goto W
k:
	Fn2323(m, Z)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(n+4))) = b
	f = Fn1927(m)
	a = m.M
	if f != 0 {
		goto X
	}
	c = 0
Y:
	if c == 0 {
		goto a
	}
	aH = Fn2836(m, c)
	a = m.M
	if aH != 0 {
		goto p
	}
	aI = Fn2928(m, c)
	a = m.M
	if 0 <= aI {
		goto p
	}
	W = -1
Z:
	if -1 < W {
		goto T
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto a
	}
	Z = c
	goto k
j:
	aE = Fn2857(m, b)
	a = m.M
	aF = Fn5134(m, l0, aE, b)
	a = m.M
	R = aF
	goto A
X:
	aG = Fn4508(m, 16839541, b, f)
	a = m.M
	if f == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	c = aG
	goto Y
p:
	aJ = Fn2857(m, c)
	a = m.M
	aK = Fn5134(m, l0, aJ, c)
	a = m.M
	W = aK
	goto Z
C:
	aa = y
	goto D
J:
	af = a0
	goto K
U:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if a3 == a2 {
		goto aa
	}
	j = Fn2579(m, 12)
	a = m.M
	if j != 0 {
		goto ab
	}
	a4 = Fn4493(m)
	a = m.M
ac:
	return 0
aa:
	Fn5245(m, 16792232, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = a5
	*(*int32)(unsafe.Add(a, uint32(j))) = 2188
	*(*int32)(unsafe.Add(a, uint32(j+4))) = r
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[131]))) = j
	goto ac
}
func Fn6148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, aA, c, E, aB, aC, aD, q, e, F, r, G, H, aE, aF, I int32
	var J, b, K, aG, f, L, N, l, n, aH, aI, O, g, P, Q, R int32
	var S, s, T, aJ, U, aK, t, V, W, u, X, aL, v, Y, aM, aN int32
	var aO, aP, j, aQ, o, Z, aa, h, i, aR, aS, ab, aT, aU, aV, aW int32
	var aX, aY, ac, ad, w, ae, af, ag, x, y, aZ, a0, ah, ai, k, z int32
	var aj, ak, a1, al, A, am, an, ao, ap, a2, a3, aq, a4, a5, B, C int32
	var ar, as, p, a6, at, au, av, aw, ax, a7, ay, a8, d int32
	var az int64
	_ = aC
	D = 0
	aA = m.G0
	c = aA - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 19619052 {
		goto c
	}
	aB = Fn2866(m, E, 19619052)
	a = m.M
	if aB != 0 {
		goto c
	}
	aC = Fn4492(m)
	a = m.M
	q = 0
e:
	e = *(*int32)(unsafe.Add(a, uint32(q+12)))
	F = 0
	r = *(*int32)(unsafe.Add(a, uint32(e+84)))
	G = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if r&4 == F {
		J = G
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(e+444)))
	aE = *(*int32)(unsafe.Add(a, uint32(H+16)))
	aF = *(*int32)(unsafe.Add(a, uint32(H+12)))
	I = aE + aF
	J = G + I<<2 + (I+3)&-4 + 4
f:
	b = Fn4589(m, J, (int32(uint32(r)>>14)&1+base.B2i32(r&24 != F))<<3)
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
g:
	Fn2386(m, b)
	a = m.M
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if aG&4 == 0 {
		goto d
	}
	Fn2054(m, b, e)
	a = m.M
d:
	if b == 0 {
		d = D
		goto a
	}
	f = 0
	L = b + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = f
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b+8))) = az
	*(*int32)(unsafe.Add(a, uint32(b+40))) = f
	*(*int64)(unsafe.Add(a, uint32(b+24))) = az
	N = 0
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45])))
	if n == N {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45]))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[46]))) = aI + -1
	Fn2386(m, n)
	a = m.M
	g = n
i:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
	P = *(*int32)(unsafe.Add(a, _consts[16]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	s = g + -8
	*(*int32)(unsafe.Add(a, uint32(S))) = s
	T = g + -4
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | aJ&3
	*(*int32)(unsafe.Add(a, uint32(g+16))) = f
	*(*int32)(unsafe.Add(a, uint32(g+8))) = f
	U = P + 3824
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = s
	t = g
j:
	*(*int32)(unsafe.Add(a, uint32(L))) = t
	if t != 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		d = f
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		d = f
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = f
a:
	m.G0 = c + 32
	return d
c:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	q = aD
	goto e
l:
	t = N
	goto j
h:
	O = Fn4588(m, 19608672)
	a = m.M
	if O == 0 {
		goto l
	}
	g = O
	goto i
k:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b+36))) = uint8(u)
	X = 20
	*(*int32)(unsafe.Add(a, uint32(b+X))) = u
	*(*int32)(unsafe.Add(a, uint32(b+32))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + X
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	aL = m.G0
	v = aL - 16
	m.G0 = v
	Y = 4
	aM = *(*int32)(unsafe.Add(a, uint32(l1+Y)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM+87))))
	if aN&Y != 0 {
		goto m
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aP, 16900653)
	a = m.M
	k = aO
b:
	m.G0 = v + 16
	if k != 0 {
		goto n
	}
	z = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		d = z
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		d = z
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = z
	goto a
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = Fn591(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = al
	if al != 0 {
		goto o
	}
	A = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		d = A
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		d = A
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = A
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aQ = Fn4626(m, 16847471, j, 1, 2)
	a = m.M
	if aQ == 0 {
		k = 0
		goto b
	}
	o = 1
	if j < o {
		k = o
		goto b
	}
	Z = j & 3
	if uint32(j) < 4 {
		ae = 0
		af = c
		goto p
	}
	aa = 0
	h = l1 + 28
	i = c
q:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = *(*int32)(unsafe.Add(a, uint32(h+-12)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	ab = 4
	aT = *(*int32)(unsafe.Add(a, uint32(i+ab)))
	aU = *(*int32)(unsafe.Add(a, uint32(h+-8)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	ac = 16
	ad = i + ac
	w = aa + ab
	if j&2147483644 != w {
		aa = w
		h = h + ac
		i = ad
		goto q
	}
	if Z == 0 {
		k = o
		goto b
	}
	ae = w
	af = ad
p:
	ag = Z
	x = ae<<2 + l1 + 16
	y = af
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	ah = 4
	ai = ag + -1
	if ai != 0 {
		ag = ai
		x = x + ah
		y = y + ah
		goto r
	}
	k = o
	goto b
o:
	ao = *(*int32)(unsafe.Add(a, uint32(q+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ap
	if ap == 0 {
		goto s
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = Fn890(m, a2, ao, c+28, 1, l2)
	a = m.M
	B = a3
t:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = B
	if B != 0 {
		goto u
	}
	C = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		d = C
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		d = C
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = C
	goto a
s:
	aq = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = Fn890(m, a4, ao, aq, aq, l2)
	a = m.M
	B = a5
	goto t
u:
	p = b + -8
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		goto v
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	d = b
	goto a
v:
	at = *(*int32)(unsafe.Add(a, _consts[16]))
	au = *(*int32)(unsafe.Add(a, uint32(at+3836)))
	av = au + 4
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = p
	ax = b + -4
	a7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw | a7&3
	ay = at + 3824
	a8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	*(*int32)(unsafe.Add(a, uint32(av))) = p
	goto w
}
func Fn6198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aG, c, K, aH, o, L, aI, aJ, aK, aL, aM, aN, N, aO, p, D int32
	var aP, aQ, O, aR, g, aS, b, aT, P, Q, aU, i, R, S, aV, T int32
	var E, U, q, r, aW, aX, V, e, W, X, Y, aY, Z, aa, ab, ac int32
	var ad, F, ae, aZ, af, a0, s, t, ag, ah, u, ai, aj, v, a1, a2 int32
	var a3, f, G, a4, a5, w, ak, al, x, a6, a7, j, am, an, ao, ap int32
	var k, y, a8, a9, aq, ba, l, bb, z, A, bc, bd, ar, h, as, H int32
	var at, au, av, B, be, bf, I, aw, ax, ay, az, aA, aB, J, aC, bg int32
	var aD, bh, n, aE, aF, d int32
	var C int64
	aG = m.G0
	c = aG - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 36
	K = 16
	aH = m.G0
	o = aH - K
	m.G0 = o
	if l1 == 0 {
		goto b
	}
	L = 4
	aI = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+87))))
	if aJ&L == 0 {
		goto b
	}
	if l2 == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+84)))
	if aL&536870912 == 0 {
		goto b
	}
n:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c + K
	aM = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aN = Fn4610(m, l1+16, aM, l2, 0, 16910742, 19861060, o+12)
	a = m.M
	N = aN
o:
	m.G0 = o + 16
	if N != 0 {
		goto p
	}
	d = 0
a:
	m.G0 = c + 48
	return d
p:
	aO = 0
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	D = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
	if D == aO {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87]))) = aQ + -1
	g = D
r:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g+28))) = 127
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(g+32))) = uint8(aS)
	b = g
s:
	if b == 0 {
		d = 0
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aT == 19619644 {
		f = 0
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = 19724644
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Q
	if P == 0 {
		T = Q
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn584(m, aU, P)
	a = m.M
	Fn3451(m, c+44, i)
	a = m.M
	if i == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	T = aV
t:
	if T == 0 {
		goto d
	}
	E = 1
	U = 0
	q = *(*int32)(unsafe.Add(a, _consts[16]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[45])))
	if r == U {
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[45]))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[46]))) = aX + -1
	Fn2386(m, r)
	a = m.M
	e = r
v:
	W = Fn2580(m, E, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = W
	if W != 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto i
	}
	Fn2323(m, e)
	a = m.M
i:
	aY = Fn4493(m)
	a = m.M
	Z = aY
x:
	s = Z
y:
	t = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if s != 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto d
	}
	Fn2323(m, t)
	a = m.M
d:
	if b == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto e
	}
	Fn2323(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, _consts[16]))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[87])))
	if a1 != 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[87]))) = 1
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[86]))) = b
B:
	d = 0
	goto a
b:
	Fn4503(m, 16938006, 1435)
	a = m.M
	N = 0
	goto o
q:
	O = Fn2579(m, 36)
	a = m.M
	if O != 0 {
		g = O
		goto r
	}
	aR = Fn4493(m)
	a = m.M
	b = aR
	goto s
h:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a5 = Fn6199(m, l0, b, a4, G, f)
	a = m.M
	if a5 == G {
		goto C
	}
	if b == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto f
	}
	Fn2323(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, _consts[16]))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[87])))
	if a6 != 0 {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[87]))) = 1
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[86]))) = b
E:
	j = 0
	if f == j {
		d = j
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		d = j
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		d = j
		goto a
	}
	Fn2323(m, f)
	a = m.M
	d = j
	goto a
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = t
	f = s
	goto h
w:
	aa = *(*int32)(unsafe.Add(a, _consts[16]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+3836)))
	ac = ab + 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	F = e + -8
	*(*int32)(unsafe.Add(a, uint32(ad))) = F
	ae = e + -4
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad | aZ&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = E
	*(*int32)(unsafe.Add(a, uint32(e+8))) = E
	af = aa + 3824
	a0 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = F
	s = e
	goto y
u:
	V = Fn4588(m, 19608672)
	a = m.M
	if V == 0 {
		Z = U
		goto x
	}
	e = V
	goto v
j:
	goto B
A:
	Fn2582(m, b)
	a = m.M
	goto j
C:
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
	Fn2323(m, f)
	a = m.M
g:
	k = Fn3264(m, b)
	a = m.M
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[87])))
	if a8 != 0 {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[87]))) = 1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[86]))) = b
G:
	if k != 0 {
		goto H
	}
	d = 0
	goto a
k:
	goto E
D:
	Fn2582(m, b)
	a = m.M
	goto k
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	aq = 1
	ba = m.G0
	l = ba - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	bb = 0
	z = *(*int32)(unsafe.Add(a, _consts[16]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[132])))
	if A == bb {
		goto I
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[132]))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[133]))) = bd + -1
	Fn2386(m, A)
	a = m.M
	h = A
J:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	as = aq
	H = h + 16
	at = 0
K:
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = au + 4
	av = 1
	B = *(*int32)(unsafe.Add(a, uint32(au)))
	if at&av != 0 {
		I = av
		goto L
	}
	be = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+85))))
	I = int32(uint32(bf&64) >> 6)
L:
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aw + 1
M:
	*(*int32)(unsafe.Add(a, uint32(H))) = B
	ax = as + -1
	if ax != 0 {
		as = ax
		H = H + 4
		at = I
		goto K
	}
	if I == 0 {
		n = h
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, _consts[16]))
	az = *(*int32)(unsafe.Add(a, uint32(ay+3836)))
	aA = az + 4
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	J = h + -8
	*(*int32)(unsafe.Add(a, uint32(aB))) = J
	aC = h + -4
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB | bg&3
	aD = ay + 3824
	bh = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bh + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = az
	*(*int32)(unsafe.Add(a, uint32(aA))) = J
	n = h
l:
	m.G0 = l + 16
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		d = n
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		d = n
		goto a
	}
	Fn2323(m, k)
	a = m.M
	d = n
	goto a
F:
	Fn2582(m, b)
	a = m.M
	goto G
m:
	n = 0
	goto l
I:
	ar = Fn4590(m, 19637168, aq)
	a = m.M
	if ar != 0 {
		h = ar
		goto J
	}
	goto m
	goto m
}
func Fn6240(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var Z, v, e, aa, n, o, ab, ac, k, ad, w, p, x, y, s, t int32
	var b, ae, f, z, af, A, B, C, ag, D, ah, ai, aj, ak, al, g int32
	var E, F, l, G, H, c, I, J, K, L, h, i, N, O, am, j int32
	var P, an, Q, R, S, ao, T, ap, aq, ar, as, at, q, U, V, W int32
	var X, r int32
	var d, u, Y int64
	_, _, _ = ad, al, at
	if 1 < uint64(l1) {
		goto l
	}
	switch base.I32_wrap_i64(l1) {
	default:
	case 1:
		goto m
	}
	Z = Fn1784(m, 1)
	a = m.M
	return Z
a:
	return r
l:
	d = int64(uint64(l1) >> 1)
	e = Fn6240(m, l0, d, l2)
	a = m.M
	if e == 0 {
		goto b
	}
	if 1024 < uint64(d) {
		goto n
	}
	b = base.I32_wrap_i64(d)<<4 + 19674560
c:
	if b == 0 {
		i = e
		goto d
	}
	ae = m.G0
	f = ae - 16
	m.G0 = f
	z = Fn540(m, l0, b, 4)
	a = m.M
	if z != 19620436 {
		g = z
		goto o
	}
	af = 0
	A = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, _consts[14])) = B
	if B != 0 {
		goto e
	}
	Fn2323(m, 19620436)
	a = m.M
e:
	C = 4
	ag = *(*int32)(unsafe.Add(a, uint32(b+C)))
	D = 12
	ah = *(*int32)(unsafe.Add(a, uint32(ag+D)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+D)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 17003085
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ah
	ak = *(*int32)(unsafe.Add(a, _consts[13]))
	al = Fn4454(m, ak, 17025835, f)
	a = m.M
	g = af
o:
	m.G0 = f + 16
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	if g == 0 {
		i = e
		goto d
	}
	l = Fn6240(m, g, l1-d, l2)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto g
	}
	Fn2323(m, g)
	a = m.M
g:
	if l == 0 {
		i = e
		goto d
	}
	c = Fn548(m, e, l)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto h
	}
	Fn2323(m, e)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		goto i
	}
	Fn2323(m, l)
	a = m.M
i:
	if l2 != 0 {
		goto p
	}
	return c
m:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < v {
		r = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	return l0
q:
	am = m.G0
	j = am - 16
	m.G0 = j
	P = Fn540(m, c, h, 116)
	a = m.M
	if P != 19620436 {
		q = P
		goto r
	}
	an = 0
	Q = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, _consts[14])) = R
	if R != 0 {
		goto j
	}
	Fn2323(m, 19620436)
	a = m.M
j:
	S = 4
	ao = *(*int32)(unsafe.Add(a, uint32(h+S)))
	T = 12
	ap = *(*int32)(unsafe.Add(a, uint32(ao+T)))
	aq = *(*int32)(unsafe.Add(a, uint32(c+S)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+T)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 16984757
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ap
	as = *(*int32)(unsafe.Add(a, _consts[13]))
	at = Fn4454(m, as, 17025835, j)
	a = m.M
	q = an
r:
	m.G0 = j + 16
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto k
	}
	Fn2323(m, c)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		r = q
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		r = q
		goto a
	}
	Fn2323(m, h)
	a = m.M
	r = q
	goto a
b:
	return 0
d:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto b
	}
	Fn2323(m, i)
	a = m.M
	goto b
n:
	if 1073741823 < uint64(d) {
		goto s
	}
	aa = 0
	n = *(*int32)(unsafe.Add(a, _consts[16]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	if o == aa {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28]))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29]))) = ac + -1
	Fn2386(m, o)
	a = m.M
	p = o
u:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = base.I32_wrap_i64(d)
	x = 8
	*(*int32)(unsafe.Add(a, uint32(p+x))) = x
	b = p
	goto c
s:
	if uint64(d) < 1152921504606846976 {
		goto v
	}
	y = 3
w:
	s = Fn1781(m, y)
	a = m.M
	if s != 0 {
		goto x
	}
	b = 0
	goto c
t:
	k = Fn2589(m, 16)
	a = m.M
	if k == 0 {
		ad = Fn4493(m)
		a = m.M
		b = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19610276
	w = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741823 < w {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = w + 1
y:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 1
	p = k
	goto u
x:
	u = d
	t = s + 12
z:
	*(*int32)(unsafe.Add(a, uint32(t))) = base.I32_wrap_i64(u) & 1073741823
	Y = int64(uint64(u) >> 30)
	if Y != 0 {
		u = Y
		t = t + 4
		goto z
	}
	b = s
	goto c
v:
	y = 2
	goto w
p:
	if c == 0 {
		return c
	}
	h = Fn6239(m, l1, d, 1)
	a = m.M
	if h != 0 {
		goto q
	}
	i = c
	goto d
}
func Fn6285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, b, aq, p, A, h, ar, as, at, B, au, C, q, D, r, E int32
	var av, aw, ax, ay, F, s, G, t, H, I, az, j, aA, J, K, aB int32
	var L, aC, N, O, aD, P, aE, aF, aG, Q, R, aH, k, aI, aJ, aK int32
	var e, aL, l, aM, n, aN, o, aO, u, f, S, T, U, V, v, W int32
	var X, Y, w, Z, aa, aP, i, ab, aQ, aR, c, ac, aS, ad, aT, ae int32
	var af, x, ag, ah, aU, aV, aW, ai, aX, aY, d, y, aj, ak, aZ, a0 int32
	var al, a1, a2, a3, a4, am, a5, a6, a7, a8, an, a9, ba, bb, bc, bd int32
	var be, bf, ao, bg, z, g int32
	_, _, _ = ax, aJ, aV
	ap = m.G0
	b = ap - 48
	m.G0 = b
	aq = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if aq != 0 {
		g = 0
		goto b
	}
	p = -1
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = *(*int32)(unsafe.Add(a, uint32(A+4)))
	ar = Fn6295(m, A, l1, h)
	a = m.M
	if ar < 0 {
		g = p
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if as < 4 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if at != 0 {
		goto k
	}
	q = 1
	D = 0
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	E = r + q
	av = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if E <= av {
		j = r
		goto f
	}
	if r < q^1073741823 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = Fn1228(m, aw)
	a = m.M
	g = p
b:
	m.G0 = b + 48
	return g
j:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aF != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	aG = 112
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aG)
	Q = 16
	R = b + Q | 1
	aH = m.G0
	k = aH - Q
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	aI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aJ = Fn9516(m, R, 29, 17035074, aI)
	a = m.M
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(R+28))) = uint8(aK)
	m.G0 = k + 16
	e = b + 16
	if e&3 == 0 {
		f = e
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aL != 0 {
		goto o
	}
	ab = e - e
p:
	c = ab
g:
	ac = b + 16
	aS = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if aS != 0 {
		goto q
	}
	af = 0
	x = c
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	ah = ag + x
	aU = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if ah <= aU {
		goto h
	}
	if ag < 1073741823-x {
		goto s
	}
	aV = Fn4493(m)
	a = m.M
	z = -1
i:
	g = z >> 31
	goto b
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	au = base.B2i32(B == -1)
	if B == -1 {
		goto t
	}
	C = 1
u:
	q = C
	D = au
	goto l
t:
	C = 10
	goto u
f:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	J = aA + 16
	if D == 0 {
		O = j
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = j
	K = J + j
	aB = -2
	*(*uint8)(unsafe.Add(a, uint32(K)+8)) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(K))) = -72340172838076674
	L = l0 + 36
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aC + 9
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	O = N
v:
	aD = 148
	*(*uint8)(unsafe.Add(a, uint32(J+O))) = uint8(aD)
	P = l0 + 36
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aE + 1
	g = 0
	goto b
m:
	ay = base.I32_div_s(E, int32(2))
	F = ay * 3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = F
	s = l0 + 32
	G = Fn816(m, s, F)
	a = m.M
	if -1 < G {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = I
	if I != 0 {
		goto e
	}
	Fn2323(m, t)
	a = m.M
e:
	if G < 0 {
		g = p
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	j = az
	goto f
n:
	if 255 < h {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(h)
	aQ = 113
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aQ)
	c = 2
	goto g
d:
	ab = i - e
	goto p
c:
	S = f + -5
	T = f + -4
x:
	U = 4
	V = S + U
	v = T + U
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = v
		goto x
	}
	Y = V
	w = v
y:
	Z = 1
	aa = Y + Z
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aP != 0 {
		Y = aa
		w = w + Z
		goto y
	}
	i = aa
	goto d
o:
	l = b + 17
	if l&3 == 0 {
		f = l
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aM == 0 {
		i = l
		goto d
	}
	n = b + 18
	if n&3 == 0 {
		f = n
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aN == 0 {
		i = n
		goto d
	}
	o = b + 19
	if o&3 == 0 {
		f = o
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aO == 0 {
		i = o
		goto d
	}
	u = b + 20
	if u&3 != 0 {
		i = u
		goto d
	}
	f = u
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b)+17)) = h
	aR = 114
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aR)
	c = 5
	goto g
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	aT = base.B2i32(ad == -1)
	if ad == -1 {
		goto z
	}
	ae = c
A:
	af = aT
	x = ae
	goto r
z:
	ae = c + 9
	goto A
h:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	d = aY + 16
	if af == 0 {
		goto B
	}
	y = l0 + 36
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = aj
	ak = d + aj
	aZ = -2
	*(*uint8)(unsafe.Add(a, uint32(ak)+8)) = uint8(aZ)
	*(*int64)(unsafe.Add(a, uint32(ak))) = -72340172838076674
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a0 + 9
B:
	if 7 < c {
		goto C
	}
	if c < 1 {
		goto a
	}
	al = l0 + 36
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(d+a1))) = uint8(a2)
	if c == 1 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+17))))
	*(*uint8)(unsafe.Add(a, uint32(d+a3+1))) = uint8(a4)
	if c == 2 {
		goto a
	}
	am = l0 + 36
	a5 = *(*int32)(unsafe.Add(a, uint32(am)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+18))))
	*(*uint8)(unsafe.Add(a, uint32(d+a5+2))) = uint8(a6)
	if c == 3 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+19))))
	*(*uint8)(unsafe.Add(a, uint32(d+a7+3))) = uint8(a8)
	if c == 4 {
		goto a
	}
	an = l0 + 36
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	*(*uint8)(unsafe.Add(a, uint32(d+a9+4))) = uint8(ba)
	if c == 5 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(an)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b+21))))
	*(*uint8)(unsafe.Add(a, uint32(d+bb+5))) = uint8(bc)
	if c == 6 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+22))))
	*(*uint8)(unsafe.Add(a, uint32(d+bd+6))) = uint8(be)
a:
	ao = l0 + 36
	bg = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bg + c
	z = c
	goto i
s:
	aW = base.I32_div_s(ah, int32(2))
	ai = aW * 3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = ai
	aX = Fn817(m, l0+32, ai)
	a = m.M
	if 0 <= aX {
		goto h
	}
	z = -1
	goto i
C:
	if c == 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	base.MemoryCopy(m, d+bf, ac, c)
	goto a
}
func Fn6300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, f, C, b, k, c, D, o, E, p, q, r, F, s, l, d int32
	var G, t, H, u, v, I, g, h, i, w, J, K, L, x, N, y int32
	var n, O, j, z, A, P, Q, e int32
	B = m.G0
	f = B - 16
	m.G0 = f
	C = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	b = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	k = C - b
	if k < 1 {
		goto e
	}
	if k < l3 {
		goto f
	}
	c = l3
g:
	if c == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	base.MemoryCopy(m, l2, D+b, c)
h:
	o = l1 + 92
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	p = E + c
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	q = l3 - c
	if q != 0 {
		goto i
	}
	e = 0
a:
	m.G0 = f + 16
	return e
j:
	L = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	x = i - L
	if x < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	N = m.G0
	y = 16
	n = N - y
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	j = Fn910(m, O, w, 16866201, f)
	a = m.M
	m.G0 = n + y
	if j != 0 {
		goto k
	}
	e = -1
	goto a
l:
	e = 0
	goto a
m:
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, K, 16897631)
	a = m.M
	e = -1
	goto a
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if w != 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, J, 16927231)
	a = m.M
	e = -1
	goto a
i:
	I = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if 0 <= I {
		goto m
	}
	g = l2 + c
	h = q
	i = p
	goto b
e:
	r = l1 + 100
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if F <= -1 {
		g = l2
		h = l3
		i = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	s = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = s
	l = s - b
	if l < 1 {
		g = l2
		h = l3
		i = b
		goto b
	}
	if l < l3 {
		goto n
	}
	d = l3
o:
	if d == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	base.MemoryCopy(m, l2, G+b, d)
p:
	t = l1 + 92
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	u = H + d
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	v = l3 - d
	if v == 0 {
		goto l
	}
	g = l2 + d
	h = v
	i = u
	goto b
f:
	c = k
	goto g
n:
	d = l
	goto o
c:
	Q = Fn6313(m, l0, l1, g, h)
	a = m.M
	e = Q
	goto a
k:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	if A != 0 {
		goto d
	}
	Fn2323(m, j)
	a = m.M
d:
	P = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	*(*int32)(unsafe.Add(a, uint32(l1+96))) = P
	goto c
}
func Fn6368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, k, E, F, c, l, n, o, d, f, g, G, p, q, e int32
	var r, H, I, s, t, u, J, v, K, w, h, i, x, L, N, y int32
	var z, A, O, B, C, P, Q, R, j int32
	_ = R
	D = m.G0
	b = D - 16
	m.G0 = b
	k = l0 + 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if E != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn5157(m, k, 2443, b+4)
	a = m.M
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if F != 0 {
		j = 19619644
		goto a
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c != l {
		h = c
		i = l
		goto b
	}
	n = c << 1
	o = 8
	if o < n {
		goto e
	}
	d = o
f:
	if d == c {
		h = c
		i = c
		goto b
	}
	f = Fn2580(m, d, 4)
	a = m.M
	if f == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	G = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	q = G - p
	if g < q {
		goto h
	}
	e = q
i:
	if e < 1 {
		s = g
		goto j
	}
	r = e << 2
	if r == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	base.MemoryCopy(m, f, H+p<<2, r)
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	s = I
j:
	t = s - e
	if t < 1 {
		goto c
	}
	u = t << 2
	if u == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	base.MemoryCopy(m, f+e<<2, J, u)
c:
	v = l0 + 20
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn2582(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = d
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = w
	h = w
	i = d
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < x {
		y = h
		z = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	N = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	y = L
	z = N
l:
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = y + A
	O = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	B = l0 + 12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(O+C<<2))) = l1
	P = base.I32_rem_s(C+A, z)
	*(*int32)(unsafe.Add(a, uint32(B))) = P
	j = 19619644
a:
	m.G0 = b + 16
	return j
g:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = Fn1228(m, Q)
	a = m.M
	j = 0
	goto a
e:
	d = n
	goto f
h:
	e = g
	goto i
}
func Fn6410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, i, S, T, U, V, W, s, j, k, t, u, v, b, c, X int32
	var w, x, Y, y, f, Z, z, A, aa, ab, ac, l, n, o, p, B int32
	var C, D, E, F, q, G, H, ad, I, d, r, ae, J, K, g, L int32
	var N, h, O, P, Q, af, ag, e int32
	R = m.G0
	i = R - 16
	m.G0 = i
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+28))))
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+148)))
	if U != 2470 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if V == 0 {
		goto b
	}
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+28))) = uint8(W)
l:
	e = 0
a:
	m.G0 = i + 16
	return e
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	j = l1 + 16
	if j == 0 {
		goto e
	}
	if l2 != 0 {
		goto e
	}
	if s == 1 {
		v = j
		goto f
	}
e:
	k = 0
	t = 1
	u = Fn4625(m, j, s, l2, k, 19865400, t, t, k, k, i+12)
	a = m.M
	if u != 0 {
		v = u
		goto f
	}
	e = -1
	goto a
f:
	b = *(*int32)(unsafe.Add(a, uint32(v)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c != 0 {
		goto m
	}
	X = Fn6411(m, l0, b)
	a = m.M
	if !(0 <= X) {
		e = -1
		goto a
	}
g:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+28))) = uint8(ag)
	goto l
m:
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if w&32 == 0 {
		goto n
	}
	if w&64 != 0 {
		goto o
	}
	x = 28
p:
	y = c + x
q:
	f = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	z = *(*int32)(unsafe.Add(a, uint32(Z+84)))
	if z&268435456 == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if A&64 == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aa != f {
		goto c
	}
	if A&32 == 0 {
		goto r
	}
	l = b + 20
i:
	n = 0
	if f == n {
		q = n
		goto j
	}
	o = l
	p = y
	B = f
s:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if C != D {
		goto t
	}
	E = 1
	F = B + -1
	if F != 0 {
		o = o + E
		p = p + E
		B = F
		goto s
	}
	q = n
j:
	if q == 0 {
		goto g
	}
c:
	G = -1
	H = *(*int32)(unsafe.Add(a, _consts[134]))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+28))))
	if ad != 0 {
		goto u
	}
	I = 16794942
v:
	d = Fn3310(m, I)
	a = m.M
	if d != 0 {
		goto w
	}
	Q = -1
x:
	if Q != 0 {
		e = G
		goto a
	}
	af = Fn6411(m, l0, b)
	a = m.M
	if af < 0 {
		e = G
		goto a
	}
	goto g
n:
	Y = *(*int32)(unsafe.Add(a, uint32(c+28)))
	y = Y
	goto q
o:
	x = 20
	goto p
h:
	if z&134217728 == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ac != f {
		goto c
	}
	l = b + 16
	goto i
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b+28)))
	l = ab
	goto i
t:
	q = C - D
	goto j
u:
	I = 16810784
	goto v
w:
	r = 0
	ae = *(*int32)(unsafe.Add(a, _consts[135]))
	if H != 0 {
		goto y
	}
	J = ae
z:
	K = 0
	g = Fn3700(m, d, J, 1, K, K)
	a = m.M
	if g != 0 {
		goto A
	}
	h = -1
d:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	Fn2323(m, d)
	a = m.M
k:
	Q = h
	goto x
A:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		h = r
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		h = r
		goto d
	}
	Fn2323(m, g)
	a = m.M
	h = r
	goto d
y:
	J = H
	goto z
}
func Fn6541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, l, n, f, c, o, e, G, H, I, h, p, J, K, q, L int32
	var i, r, s, N, O, t, P, j, b, Q, u, v, R, S, T, w int32
	var x, U, V, y, W, z, X, A, B, C, Y, Z, aa, D, E, ab int32
	var ac, F, ad, k, d int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch l + -43 {
	case 0, 2:
		goto d
	default:
		f = 1
		c = g
	}
e:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	e = -1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[136]))))
	if H&4 == o {
		d = e
		goto a
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	h = I + -48
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	p = c + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[136]))))
	if K&4 == 0 {
		j = h
		b = p
		goto b
	}
	q = h * 10
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	L = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	i = q + L + -48
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	r = 2
	s = c + r
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N<<(uint(r)%32))+uint32(_consts[136]))))
	if O&4 == 0 {
		j = i
		b = s
		goto b
	}
	t = i * 10
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	P = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	j = t + P + -48
	b = c + 3
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j * f
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Q == 58 {
		goto f
	}
	k = b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	d = 0
a:
	return d
d:
	if l == 45 {
		goto g
	}
	n = 1
h:
	f = n
	c = g + 1
	goto e
g:
	n = -1
	goto h
f:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	v = b + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[136]))))
	if S&4 == u {
		d = e
		goto a
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	w = T + -48
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	x = 2
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b+x))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U<<(uint(x)%32))+uint32(_consts[136]))))
	if V&4 == 0 {
		d = e
		goto a
	}
	y = w * 10
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	W = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (y + W + -48) * f
	z = b + 3
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if X != 58 {
		k = z
		goto c
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	B = 4
	C = b + B
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[136]))))
	if Z&B == A {
		d = e
		goto a
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	D = aa + -48
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	E = b + 5
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[136]))))
	if ac&4 == 0 {
		d = e
		goto a
	}
	F = D * 10
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	ad = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	*(*int32)(unsafe.Add(a, uint32(l3))) = (F + ad + -48) * f
	k = b + 6
	goto c
}
func Fn6586(m *base.Module, l0 float64) float64 {
	b := m.M
	var Q, R, a, af, S, ag, T, U, V, W, ah, X, Y, c, u, v float64
	var w, Z, x, aa, ab, ac, i, ai, y, z, aj, ak, al, am, d, l float64
	var an, A, B, ao, ap, aq, ar, e, j, as, C, D, at, au, av, aw float64
	var f, n, ax, E, F, ay, az, aA, aB, g, k, aC, G, H, aD, aE float64
	var aF, aG, h, o, aH, aI, I, J float64
	var ad int64
	var ae, aJ, p, K, aK, aL, q, L, aM, aN, r, N, aO, aP, s, O int32
	var aQ, aR, t, P, aS int32
	if uint64(base.I64_reinterpret_f64(l0)<<1) < 18437736874454810624 {
		goto k
	}
	if base.F64_ne(l0, l0) != 0 {
		goto l
	}
	Q = math.Float64frombits(uint64(0x7ff0000000000000))
m:
	return Q
k:
	if base.F64_le(l0, float64(2)) == 0 {
		goto h
	}
	if base.F64_ne(base.F64_trunc(l0), l0) != 0 {
		goto h
	}
	R = float64(0)
	if base.F64_le(l0, R) == 0 {
		J = R
		goto g
	}
	*(*int32)(unsafe.Add(b, _consts[10])) = 18
	return math.Float64frombits(uint64(0x7ff0000000000000))
l:
	Q = l0
	goto m
g:
	return J
h:
	a = base.F64_abs(l0)
	if base.F64_lt(a, float64(1e-20)) != 0 {
		af = Fn9440(m, a)
		b = m.M
		return base.F64_neg(af)
	}
	S = float64(-0.5)
	ag = Fn9440(m, base.F64_add(base.F64_add(a, float64(6.02468004077673)), S))
	b = m.M
	if base.F64_lt(a, float64(5)) != 0 {
		goto n
	}
	T = base.F64_div(float64(0), a)
	W = base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(T, float64(2.353137688041076e+10)), a), float64(4.29198036426491e+10)), a), float64(3.571195923735567e+10)), a), float64(1.792103442603721e+10)), a), float64(6.039542586352028e+09)), a), float64(1.4397204073117216e+09)), a), float64(2.4887455786205417e+08)), a), float64(3.1426415585400194e+07)), a), float64(2.8763706289353725e+06)), a), float64(186056.26539522348)), a), float64(8071.672002365816)), a), float64(210.82427775157936)), a), float64(2.5066282746310002)), base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(T, a), float64(3.99168e+07)), a), float64(1.2054384e+08)), a), float64(1.50917976e+08)), a), float64(1.05258076e+08)), a), float64(4.599573e+07)), a), float64(1.3339535e+07)), a), float64(2.637558e+06)), a), float64(357423)), a), float64(32670)), a), float64(1925)), a), float64(66)), a), float64(1)))
o:
	ah = Fn9440(m, W)
	b = m.M
	X = base.F64_add(base.F64_mul(base.F64_add(a, S), base.F64_add(ag, float64(-1))), base.F64_add(ah, float64(-6.02468004077673)))
	if base.F64_lt(l0, float64(0)) == 0 {
		I = X
		goto p
	}
	Y = base.F64_trunc(base.F64_mul(a, float64(0.5)))
	c = base.F64_copysign(base.F64_sub(a, base.F64_add(Y, Y)), a)
	u = base.F64_add(c, c)
	ad = base.I64_reinterpret_f64(u)
	ae = base.I32_wrap_i64(int64(uint64(ad)>>52)) & 2047
	if 1074 < uint32(ae) {
		ab = u
		goto i
	}
	if 1021 < uint32(ae) {
		goto q
	}
	ac = base.F64_mul(u, float64(0))
r:
	switch base.I32_trunc_sat_f64_s(ac) {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	}
	i = base.F64_mul(c, float64(3.141592653589793))
	aJ = m.G0
	p = aJ - 16
	m.G0 = p
	K = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32)) & 2147483647
	if 1072243195 < uint32(K) {
		goto w
	}
	if uint32(K) < 1045430272 {
		d = i
		goto a
	}
	ai = Fn9418(m, i, float64(0), 0)
	b = m.M
	d = ai
a:
	m.G0 = p + 16
	o = d
f:
	aH = Fn9440(m, base.F64_abs(o))
	b = m.M
	aI = Fn9440(m, a)
	b = m.M
	I = base.F64_sub(base.F64_sub(base.F64_sub(float64(1.1447298858494002), aH), aI), X)
p:
	if base.F64_ne(base.F64_abs(I), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		J = I
		goto g
	}
	*(*int32)(unsafe.Add(b, _consts[10])) = 68
	J = I
	goto g
n:
	U = float64(0)
	V = base.F64_mul(a, U)
	W = base.F64_div(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(V, float64(2.5066282746310002)), a), float64(210.82427775157936)), a), float64(8071.672002365816)), a), float64(186056.26539522348)), a), float64(2.8763706289353725e+06)), a), float64(3.1426415585400194e+07)), a), float64(2.4887455786205417e+08)), a), float64(1.4397204073117216e+09)), a), float64(6.039542586352028e+09)), a), float64(1.792103442603721e+10)), a), float64(3.571195923735567e+10)), a), float64(4.29198036426491e+10)), a), float64(2.353137688041076e+10)), base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(V, float64(1)), a), float64(66)), a), float64(1925)), a), float64(32670)), a), float64(357423)), a), float64(2.637558e+06)), a), float64(1.3339535e+07)), a), float64(4.599573e+07)), a), float64(1.05258076e+08)), a), float64(1.50917976e+08)), a), float64(1.2054384e+08)), a), float64(3.99168e+07)), a), U))
	goto o
v:
	k = base.F64_mul(base.F64_add(c, float64(-2)), float64(3.141592653589793))
	aR = m.G0
	t = aR - 16
	m.G0 = t
	P = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < uint32(P) {
		goto x
	}
	if uint32(P) < 1045430272 {
		h = k
		goto b
	}
	aC = Fn9418(m, k, float64(0), 0)
	b = m.M
	h = aC
b:
	m.G0 = t + 16
	o = h
	goto f
u:
	n = base.F64_mul(base.F64_add(c, float64(-1.5)), float64(3.141592653589793))
	aP = m.G0
	s = aP - 16
	m.G0 = s
	O = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < uint32(O) {
		goto y
	}
	if uint32(O) < 1044816030 {
		g = float64(1)
		goto c
	}
	ax = Fn9415(m, n, float64(0))
	b = m.M
	g = ax
c:
	m.G0 = s + 16
	o = base.F64_neg(g)
	goto f
t:
	j = base.F64_mul(base.F64_sub(float64(1), c), float64(3.141592653589793))
	aN = m.G0
	r = aN - 16
	m.G0 = r
	N = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(j))>>32)) & 2147483647
	if 1072243195 < uint32(N) {
		goto z
	}
	if uint32(N) < 1045430272 {
		f = j
		goto d
	}
	as = Fn9418(m, j, float64(0), 0)
	b = m.M
	f = as
d:
	m.G0 = r + 16
	o = f
	goto f
s:
	l = base.F64_mul(base.F64_add(c, float64(-0.5)), float64(3.141592653589793))
	aL = m.G0
	q = aL - 16
	m.G0 = q
	L = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < uint32(L) {
		goto A
	}
	if uint32(L) < 1044816030 {
		e = float64(1)
		goto e
	}
	an = Fn9415(m, l, float64(0))
	b = m.M
	e = an
e:
	m.G0 = q + 16
	o = e
	goto f
i:
	ac = ab
	goto r
q:
	v = base.F64_abs(u)
	w = base.F64_sub(base.F64_add(base.F64_add(v, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), v)
	if base.F64_gt(w, float64(0.5)) == 0 {
		goto B
	}
	x = base.F64_add(base.F64_add(v, w), float64(-1))
j:
	if ad < 0 {
		goto C
	}
	aa = x
D:
	ab = aa
	goto i
B:
	Z = base.F64_add(v, w)
	if base.F64_le(w, float64(-0.5)) == 0 {
		x = Z
		goto j
	}
	x = base.F64_add(Z, float64(1))
	goto j
C:
	aa = base.F64_neg(x)
	goto D
w:
	if !(uint32(K) < 2146435072) {
		d = base.F64_sub(i, i)
		goto a
	}
	aK = Fn9417(m, i, p)
	b = m.M
	y = *(*float64)(unsafe.Add(b, uint32(p)+8))
	z = *(*float64)(unsafe.Add(b, uint32(p)))
	switch aK & 3 {
	default:
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	}
	aj = Fn9418(m, z, y, 1)
	b = m.M
	d = aj
	goto a
G:
	am = Fn9415(m, z, y)
	b = m.M
	d = base.F64_neg(am)
	goto a
F:
	al = Fn9418(m, z, y, 1)
	b = m.M
	d = base.F64_neg(al)
	goto a
E:
	ak = Fn9415(m, z, y)
	b = m.M
	d = ak
	goto a
A:
	if !(uint32(L) < 2146435072) {
		e = base.F64_sub(l, l)
		goto e
	}
	aM = Fn9417(m, l, q)
	b = m.M
	A = *(*float64)(unsafe.Add(b, uint32(q)+8))
	B = *(*float64)(unsafe.Add(b, uint32(q)))
	switch aM & 3 {
	default:
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	}
	ao = Fn9415(m, B, A)
	b = m.M
	e = ao
	goto e
J:
	ar = Fn9418(m, B, A, 1)
	b = m.M
	e = ar
	goto e
I:
	aq = Fn9415(m, B, A)
	b = m.M
	e = base.F64_neg(aq)
	goto e
H:
	ap = Fn9418(m, B, A, 1)
	b = m.M
	e = base.F64_neg(ap)
	goto e
z:
	if !(uint32(N) < 2146435072) {
		f = base.F64_sub(j, j)
		goto d
	}
	aO = Fn9417(m, j, r)
	b = m.M
	C = *(*float64)(unsafe.Add(b, uint32(r)+8))
	D = *(*float64)(unsafe.Add(b, uint32(r)))
	switch aO & 3 {
	default:
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	}
	at = Fn9418(m, D, C, 1)
	b = m.M
	f = at
	goto d
M:
	aw = Fn9415(m, D, C)
	b = m.M
	f = base.F64_neg(aw)
	goto d
L:
	av = Fn9418(m, D, C, 1)
	b = m.M
	f = base.F64_neg(av)
	goto d
K:
	au = Fn9415(m, D, C)
	b = m.M
	f = au
	goto d
y:
	if !(uint32(O) < 2146435072) {
		g = base.F64_sub(n, n)
		goto c
	}
	aQ = Fn9417(m, n, s)
	b = m.M
	E = *(*float64)(unsafe.Add(b, uint32(s)+8))
	F = *(*float64)(unsafe.Add(b, uint32(s)))
	switch aQ & 3 {
	default:
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	}
	ay = Fn9415(m, F, E)
	b = m.M
	g = ay
	goto c
P:
	aB = Fn9418(m, F, E, 1)
	b = m.M
	g = aB
	goto c
O:
	aA = Fn9415(m, F, E)
	b = m.M
	g = base.F64_neg(aA)
	goto c
N:
	az = Fn9418(m, F, E, 1)
	b = m.M
	g = base.F64_neg(az)
	goto c
x:
	if !(uint32(P) < 2146435072) {
		h = base.F64_sub(k, k)
		goto b
	}
	aS = Fn9417(m, k, t)
	b = m.M
	G = *(*float64)(unsafe.Add(b, uint32(t)+8))
	H = *(*float64)(unsafe.Add(b, uint32(t)))
	switch aS & 3 {
	default:
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	}
	aD = Fn9418(m, H, G, 1)
	b = m.M
	h = aD
	goto b
S:
	aG = Fn9415(m, H, G)
	b = m.M
	h = base.F64_neg(aG)
	goto b
R:
	aF = Fn9418(m, H, G, 1)
	b = m.M
	h = base.F64_neg(aF)
	goto b
Q:
	aE = Fn9415(m, H, G)
	b = m.M
	h = aE
	goto b
}
func Fn6882(m *base.Module, l0 int32) {
	a := m.M
	var k, g, l, h, R, n, o, S, T, U, p, V, W, X, Y, Z int32
	var b, i, aa, q, c, r, s, ab, ac, ad, t, d, u, v, w, x int32
	var y, z, e, A, B, C, D, E, F, f, G, H, j, I, ae, J int32
	var af, K, ag, ah, L, ai, aj, N, O, P, Q int32
	k = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if g == 0 {
	} else {
		l = -4
		h = l0 + l
		R = *(*int32)(unsafe.Add(a, uint32(h)))
		n = R & l
		*(*int32)(unsafe.Add(a, uint32(n))) = g
		o = g + 4
		S = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = S&3 | n
		T = 0
		*(*int32)(unsafe.Add(a, uint32(k))) = T
		U = *(*int32)(unsafe.Add(a, _consts[16]))
		p = U + 3824
		V = *(*int32)(unsafe.Add(a, uint32(p)))
		*(*int32)(unsafe.Add(a, uint32(p))) = V + -1
		W = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = W & 1
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if X == 0 {
	} else {
		Y = 0
		Z = *(*int32)(unsafe.Add(a, _consts[137]))
		if Z == Y {
		} else {
			b = 19876064
			i = 0
			for {
				aa = *(*int32)(unsafe.Add(a, uint32(l0+52)))
				q = aa + i
				c = *(*int32)(unsafe.Add(a, uint32(q)))
				if c == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(q))) = 0
					r = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < r {
					} else {
						s = r + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = s
						if s != 0 {
						} else {
							Fn2323(m, c)
							a = m.M
						}
					}
				}
				ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
				ac = *(*int32)(unsafe.Add(a, uint32(b+-28)))
				m.T0[ac].(func(*base.Module, int32, int32))(m, ab, 0)
				a = m.M
				ad = *(*int32)(unsafe.Add(a, uint32(b)))
				if ad != 0 {
					b = b + 32
					i = i + 4
					continue
				}
				break
				break
			}
		}
	}
	t = l0 + 48
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		u = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = v
			if v != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	w = l0 + 8
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
	} else {
		Fn8872(m, x)
		a = m.M
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = y
	z = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	if e == y {
	} else {
		*(*int32)(unsafe.Add(a, uint32(z))) = 0
		A = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = B
			if B != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	C = l0 + 52
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
	} else {
		Fn2582(m, D)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(C))) = 0
	}
	E = l0 + 32
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
	} else {
		Fn2582(m, F)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(E))) = 0
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(f+84)))
	H = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(H)))
	if j == 0 {
	} else {
		I = -4
		ae = *(*int32)(unsafe.Add(a, uint32(l0+I)))
		J = ae & I
		*(*int32)(unsafe.Add(a, uint32(J))) = j
		af = 0
		*(*int32)(unsafe.Add(a, uint32(H))) = af
		K = j + 4
		ag = *(*int32)(unsafe.Add(a, uint32(K)))
		*(*int32)(unsafe.Add(a, uint32(K))) = ag&3 | J
		ah = *(*int32)(unsafe.Add(a, _consts[16]))
		L = ah + 3824
		ai = *(*int32)(unsafe.Add(a, uint32(L)))
		*(*int32)(unsafe.Add(a, uint32(L))) = ai + -1
	}
	aj = *(*int32)(unsafe.Add(a, _consts[16]))
	N = aj + 3752
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(N))) = O + -1
	}
	Fn2592(m, l0+(G<<17>>31-base.B2i32(G&24 != 0))<<3)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
	} else {
		Q = P + -1
		*(*int32)(unsafe.Add(a, uint32(f))) = Q
		if Q != 0 {
		} else {
			Fn2323(m, f)
			a = m.M
		}
	}
	return
}
func Fn6962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, e, f, c, Y, k, l, g, A, Z, h, aa, n, ab, B, C int32
	var o, D, E, ac, p, ad, F, ae, af, ag, ah, i, G, ai, aj, ak int32
	var H, q, j, r, s, I, J, K, t, L, al, N, u, v, am, an int32
	var ao, ap, O, aq, ar, P, w, x, Q, R, as, S, y, b, T, U int32
	var z, V, W, d int32
	var at, au int64
	_, _, _ = ah, aj, ap
	X = m.G0
	e = X - 16
	m.G0 = e
	if l1 < 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if f == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if l1 < c {
		goto k
	}
d:
	Y = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4467(m, Y, 16906185)
	a = m.M
	d = -1
a:
	m.G0 = e + 16
	return d
k:
	k = *(*int32)(unsafe.Add(a, uint32(f+12)))
	l = *(*int32)(unsafe.Add(a, uint32(k+l1<<2)))
	if l2 == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = 19879096
	Z = m.G0
	h = Z - 16
	m.G0 = h
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g+85))))
	if aa&2 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+448)))
	if n == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if ab == A {
		i = n
		goto f
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(g+172)))
	C = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if C < 2 {
		goto e
	}
	o = B + 20
	D = C + -1
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(E+85))))
	if ac&2 == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(E+448)))
	if p == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p+44)))
	if ad == A {
		i = p
		goto f
	}
g:
	F = D + -1
	if F != 0 {
		o = o + 4
		D = F
		goto n
	}
e:
	ae = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[13]))
	ah = Fn4454(m, ag, 16899538, h)
	a = m.M
	i = af
f:
	m.G0 = h + 16
	G = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if G == 19619052 {
		goto h
	}
	ai = Fn2866(m, G, 19619052)
	a = m.M
	if ai != 0 {
		goto h
	}
	aj = Fn4492(m)
	a = m.M
	H = 0
o:
	q = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	j = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if q == j {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if r != 0 {
		goto p
	}
	s = q
q:
	if s != j {
		goto r
	}
	v = 1
j:
	if v != 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	ao = *(*int32)(unsafe.Add(a, _consts[13]))
	ap = Fn4454(m, ao, 17031177, e)
	a = m.M
	d = -1
	goto a
b:
	z = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		d = z
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		d = z
		goto a
	}
	Fn2323(m, l)
	a = m.M
	d = z
	goto a
l:
	P = c + -1
	*(*int32)(unsafe.Add(a, uint32(f+4))) = P
	if uint32(P) <= uint32(l1) {
		goto b
	}
	w = (c + (l1 ^ -1)) & 3
	if w == 0 {
		y = l1
		goto s
	}
	x = k + l1<<2
	Q = w
t:
	R = x + 4
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	S = Q + -1
	if S != 0 {
		x = R
		Q = S
		goto t
	}
	y = l1 + w
s:
	if uint32(c-l1+-2) < 3 {
		goto b
	}
	b = k + y<<2
	T = y ^ -1 + c
u:
	at = *(*int64)(unsafe.Add(a, uint32(b+4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(b+12)))
	*(*int64)(unsafe.Add(a, uint32(b+8))) = au
	U = T + -4
	if U != 0 {
		b = b + 16
		T = U
		goto u
	}
	goto b
h:
	ak = *(*int32)(unsafe.Add(a, uint32(i+12)))
	H = ak
	goto o
i:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < O {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = O + 1
v:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	*(*int32)(unsafe.Add(a, uint32(ar+l1<<2))) = l2
	goto b
c:
	v = u
	goto j
p:
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if K < 1 {
		u = J
		goto c
	}
	t = r + 16
	L = K
w:
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if al == j {
		goto x
	}
	N = L + -1
	if N == 0 {
		u = J
		goto c
	}
	t = t + 4
	L = N
	goto w
y:
	u = base.B2i32(j == 19638760)
	goto c
r:
	I = *(*int32)(unsafe.Add(a, uint32(s+128)))
	if I != 0 {
		s = I
		goto q
	}
	goto y
x:
	v = 1
	goto j
}
func Fn6964(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aM, c, aN, P, aO, Q, aP, R, aQ, o, i, S, aR, A, T, U int32
	var aS, aT, aU, aV, V, aW, aX, aY, l, W, X, f, Y, aZ, Z, a0 int32
	var aa, a1, a2, ab, ac, ad, p, ae, a3, B, a4, C, af, ag, a5, ah int32
	var a6, a7, ai, D, aj, j, q, E, g, F, ak, al, r, G, H, k int32
	var s, a8, a9, d, am, t, u, ba, bb, an, b, ao, ap, aq, bc, ar int32
	var as, at, au, av, I, aw, bd, ax, be, n, bf, J, K, ay, bg, bh int32
	var L, az, bi, bj, aA, aB, aC, v, w, bk, bl, aD, h, aE, aF, aG int32
	var aH, N, aI, bm, aJ, bn, aK, bo, bp, O, bq, x, y, br, bs, bt int32
	var bu, z, aL, e int32
	_ = aY
	aM = m.G0
	c = aM - 16
	m.G0 = c
	aN = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aN+48)))
	if P != 0 {
		goto p
	}
	Q = 0
q:
	if Q == 0 {
		goto r
	}
	aP = 0
	R = *(*int32)(unsafe.Add(a, _consts[51]))
	aQ = m.G0
	o = aQ - 16
	m.G0 = o
	i = Fn509(m, l1)
	a = m.M
	if i != 0 {
		goto s
	}
	f = -1
c:
	m.G0 = o + 16
	if f != -1 {
		goto t
	}
	Y = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(aZ+88)))
	if Z == Y {
		aa = Y
		goto u
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = a0
u:
	if aa != 0 {
		e = aP
		goto a
	}
v:
	O = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if O == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(O+4)))
	x = bq + f
	y = O
w:
	if x < 0 {
		goto d
	}
	if y == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if x < br {
		goto x
	}
d:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4467(m, bt, 16906352)
	a = m.M
	e = bs
a:
	m.G0 = c + 16
	return e
x:
	bu = *(*int32)(unsafe.Add(a, uint32(y+12)))
	z = *(*int32)(unsafe.Add(a, uint32(bu+x<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		e = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aL + 1
	e = z
	goto a
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if a2 != 19636064 {
		goto y
	}
	ab = 0
	ac = c + 12
	ad = c + 8
	p = c + 4
	ae = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ae != 19619644 {
		goto z
	}
	C = 1
A:
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	af = C
B:
	ag = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ag != 19619644 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = af >> 31 & 2147483647
D:
	ah = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ah != 19619644 {
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = a6>>31 ^ 2147483647
F:
	D = 0
f:
	if D < 0 {
		e = ab
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aj == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	q = c + 12
	E = c + 8
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if -1 < F {
		goto G
	}
	ak = F + j
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if -1 < ak {
		goto h
	}
	al = g >> 31
H:
	*(*int32)(unsafe.Add(a, uint32(q))) = al
h:
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if -1 < r {
		goto I
	}
	G = r + j
	*(*int32)(unsafe.Add(a, uint32(E))) = G
	if -1 < G {
		k = G
		goto i
	}
	H = g >> 31
J:
	*(*int32)(unsafe.Add(a, uint32(E))) = H
	k = H
i:
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if -1 < g {
		goto K
	}
	if k < s {
		goto L
	}
	d = 0
e:
	if d < 1 {
		goto g
	}
	if -1 < d {
		goto M
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	n = 0
j:
	if n == 0 {
		e = ab
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = 0
	K = bf
	ay = d
N:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	L = *(*int32)(unsafe.Add(a, uint32(bh+K<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < az {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = az + 1
O:
	bi = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(bi+J))) = L
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = ay + -1
	if aA != 0 {
		J = J + 4
		K = bj + K
		ay = aA
		goto N
	}
	e = n
	goto a
p:
	aO = *(*int32)(unsafe.Add(a, uint32(P+132)))
	Q = base.B2i32(aO != 0)
	goto q
t:
	if f < 0 {
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	x = f
	y = a1
	goto w
s:
	S = Fn1792(m, i)
	a = m.M
	if S != -1 {
		l = S
		goto k
	}
	aR = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if T == aR {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if U == 0 {
		goto b
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[12]))
	aU = Fn4470(m, U, aT)
	a = m.M
	if aU == aS {
		goto b
	}
	Fn4460(m, A)
	a = m.M
	if R != 0 {
		goto P
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aV&3 == 2 {
		goto Q
	}
	V = 2147483647
R:
	l = V
k:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		f = l
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		f = l
		goto c
	}
	Fn2323(m, i)
	a = m.M
	f = l
	goto c
b:
	l = -1
	goto k
P:
	aW = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	aY = Fn4459(m, A, R, 16846570, o)
	a = m.M
	goto b
Q:
	V = -2147483648
	goto R
y:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bp, 16809126)
	a = m.M
	e = bo
	goto a
l:
	D = ai
	goto f
z:
	a3 = Fn4095(m, ae, p)
	a = m.M
	if a3 == 0 {
		ai = -1
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if B == -2147483648 {
		C = -2147483647
		goto A
	}
	if B != 0 {
		af = B
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, a4, 16851345)
	a = m.M
	D = -1
	goto f
m:
	ai = -1
	goto l
C:
	a5 = Fn4095(m, ag, ac)
	a = m.M
	if a5 == 0 {
		goto m
	}
	goto D
E:
	a7 = Fn4095(m, ah, ad)
	a = m.M
	if a7 != 0 {
		goto F
	}
	goto m
g:
	aB = 0
	aC = 0
	v = *(*int32)(unsafe.Add(a, _consts[16]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[45])))
	if w == aC {
		goto S
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[45]))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46]))) = bl + -1
	Fn2386(m, w)
	a = m.M
	h = w
T:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = 0
	aE = *(*int32)(unsafe.Add(a, _consts[16]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+3836)))
	aG = aF + 4
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	N = h + -8
	*(*int32)(unsafe.Add(a, uint32(aH))) = N
	aI = h + -4
	bm = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH | bm&3
	*(*int32)(unsafe.Add(a, uint32(h+16))) = aB
	*(*int32)(unsafe.Add(a, uint32(h+8))) = aB
	aJ = aE + 3824
	bn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bn + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG))) = N
	aK = h
U:
	e = aK
	goto a
G:
	if F < j {
		goto h
	}
	al = g>>31 + j
	goto H
I:
	if r < j {
		k = r
		goto i
	}
	H = g>>31 + j
	goto J
K:
	if s < k {
		goto V
	}
	d = 0
	goto e
L:
	a8 = base.I32_div_s(s+(k^-1), 0-g)
	d = a8 + 1
	goto e
V:
	a9 = base.I32_div_s(k+(s^-1), g)
	d = a9 + 1
	goto e
M:
	am = 0
	t = *(*int32)(unsafe.Add(a, _consts[16]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[45])))
	if u == am {
		goto W
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[45]))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[46]))) = bb + -1
	Fn2386(m, u)
	a = m.M
	b = u
X:
	if d != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
Z:
	as = *(*int32)(unsafe.Add(a, _consts[16]))
	at = *(*int32)(unsafe.Add(a, uint32(as+3836)))
	au = at + 4
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	I = b + -8
	*(*int32)(unsafe.Add(a, uint32(av))) = I
	aw = b + -4
	bd = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av | bd&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	ax = as + 3824
	be = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = be + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = at
	*(*int32)(unsafe.Add(a, uint32(au))) = I
	n = b
	goto j
n:
	n = ar
	goto j
W:
	an = Fn4588(m, 19608672)
	a = m.M
	if an == 0 {
		ar = am
		goto n
	}
	b = an
	goto X
Y:
	ao = Fn2580(m, d, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = ao
	if ao != 0 {
		goto Z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		goto o
	}
	Fn2323(m, b)
	a = m.M
o:
	bc = Fn4493(m)
	a = m.M
	ar = bc
	goto n
aa:
	aK = aC
	goto U
S:
	aD = Fn4588(m, 19608672)
	a = m.M
	if aD == 0 {
		goto aa
	}
	h = aD
	goto T
}
func Fn7100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var af, l, d, c, H, ag, ah, I, ai, aj, e, q, ak, al, r, J int32
	var K, L, n, am, an, N, ao, ap, f, s, aq, ar, t, O, p, as int32
	var u, P, at, v, Q, au, R, g, av, aw, S, ax, ay, h, w, az int32
	var aA, x, T, U, o, aB, aC, V, aD, aE, i, y, aF, aG, z, W int32
	var A, B, X, C, Y, aH, Z, j, aI, aJ, aa, aK, aL, k, D, aM int32
	var aN, E, ab, F, G, aO, ac, ad, ae, b int32
	if !(1 <= l3) {
		return 0
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = l3
	d = af
p:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	H = base.I32_extend8_s(c)
	if H < 0 {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(ag) < uint32(c) {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	I = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < ah-I {
		e = I
		goto d
	}
r:
	ai = Fn3247(m, l4, 1, c)
	a = m.M
	if 0 <= ai {
		goto s
	}
	J = -1
t:
	if J < 0 {
		goto b
	}
	F = 1
	G = -1
e:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = aO + F
	*(*int32)(unsafe.Add(a, uint32(l2))) = ac
	ad = 0
	ae = l + G
	if ad < ae {
		l = ae
		d = ac
		goto p
	}
	b = ad
a:
	return b
c:
	F = 2
	G = -2
	goto e
b:
	b = -4
	goto a
q:
	switch c + -142 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	if l != 1 {
		goto w
	}
	return -2
d:
	q = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch ak + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(q+e<<2))) = c
	r = e
f:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = r + 1
	J = 0
	goto t
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	e = aj
	goto d
y:
	*(*uint16)(unsafe.Add(a, uint32(q+e<<1))) = uint16(c)
	r = e
	goto f
x:
	*(*uint8)(unsafe.Add(a, uint32(q+e))) = uint8(c)
	al = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	r = al
	goto f
v:
	if 3 <= uint32(l) {
		goto z
	}
	return -2
u:
	if l == 1 {
		return -2
	}
	K = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d+K))))
	if 62 < uint32((L+95)&255) {
		b = K
		goto a
	}
	n = L + 65216
	am = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(am) < uint32(n) {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	N = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < an-N {
		f = N
		goto g
	}
A:
	ao = Fn3247(m, l4, 1, n)
	a = m.M
	if 0 <= ao {
		goto B
	}
	O = -1
C:
	if O < 0 {
		goto b
	}
	goto c
g:
	s = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aq + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(s+f<<2))) = n
	t = f
h:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = t + 1
	O = 0
	goto C
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	f = ap
	goto g
E:
	*(*uint16)(unsafe.Add(a, uint32(s+f<<1))) = uint16(n)
	t = f
	goto h
D:
	*(*uint8)(unsafe.Add(a, uint32(s+f))) = uint8(n)
	ar = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	t = ar
	goto h
z:
	p = 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d+p))))
	u = (as ^ 128) << 3
	P = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
	if P == 0 {
		b = p
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	v = at ^ 128
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[139]))))
	if uint32(v) < uint32(Q) {
		b = p
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[140]))))
	if uint32(au) < uint32(v) {
		b = p
		goto a
	}
	R = 1
	g = int32(*(*uint16)(unsafe.Add(a, uint32(P+(v-Q)<<(uint(R)%32)))))
	if g == 65534 {
		b = R
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(av) < uint32(g) {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	S = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aw-S {
		h = S
		goto i
	}
F:
	ax = Fn3247(m, l4, 1, g)
	a = m.M
	if 0 <= ax {
		goto G
	}
	T = -1
H:
	if T < 0 {
		goto b
	}
	F = 3
	G = -3
	goto e
i:
	w = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	az = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch az + -1 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(w+h<<2))) = g
	x = h
j:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = x + 1
	T = 0
	goto H
G:
	ay = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	h = ay
	goto i
J:
	*(*uint16)(unsafe.Add(a, uint32(w+h<<1))) = uint16(g)
	x = h
	goto j
I:
	*(*uint8)(unsafe.Add(a, uint32(w+h))) = uint8(g)
	aA = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	x = aA
	goto j
w:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if H != -95 {
		goto k
	}
	if U&255 != 192 {
		goto k
	}
	o = 65340
	aB = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aB) < uint32(o) {
		goto K
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	V = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aC-V {
		i = V
		goto l
	}
K:
	aD = Fn3247(m, l4, 1, o)
	a = m.M
	if 0 <= aD {
		goto L
	}
	W = -1
M:
	if 0 <= W {
		goto c
	}
	goto b
k:
	A = 1
	B = c & 127 << 3
	X = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[141])))
	if X == 0 {
		b = A
		goto a
	}
	C = (U ^ -128) & 255
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[142]))))
	if uint32(C) < uint32(Y) {
		b = A
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[143]))))
	if uint32(aH) < uint32(C) {
		b = A
		goto a
	}
	Z = 1
	j = int32(*(*uint16)(unsafe.Add(a, uint32(X+(C-Y)<<(uint(Z)%32)))))
	if j == 65534 {
		b = Z
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aI) < uint32(j) {
		goto N
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aJ-aa {
		k = aa
		goto m
	}
N:
	aK = Fn3247(m, l4, 1, j)
	a = m.M
	if 0 <= aK {
		goto O
	}
	ab = -1
P:
	if 0 <= ab {
		goto c
	}
	goto b
l:
	y = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aF + -1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(y+i<<2))) = o
	z = i
n:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = z + 1
	W = 0
	goto M
L:
	aE = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	i = aE
	goto l
R:
	*(*uint16)(unsafe.Add(a, uint32(y+i<<1))) = uint16(o)
	z = i
	goto n
Q:
	*(*uint8)(unsafe.Add(a, uint32(y+i))) = uint8(o)
	aG = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	z = aG
	goto n
m:
	D = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aM + -1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(D+k<<2))) = j
	E = k
o:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = E + 1
	ab = 0
	goto P
O:
	aL = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	k = aL
	goto m
T:
	*(*uint16)(unsafe.Add(a, uint32(D+k<<1))) = uint16(j)
	E = k
	goto o
S:
	*(*uint8)(unsafe.Add(a, uint32(D+k))) = uint8(j)
	aN = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	E = aN
	goto o
}
func Fn7191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, r, e, O, P, Q, b, R, S, T, s, U, t, V, W, X int32
	var d, h, u, Y, Z, aa, v, ab, ac, ad, w, ae, x, i, c, af int32
	var ag, y, z, f, j, A, k, l, B, C, D, n, E, ah, F, o int32
	var p, ai, aj, G, H, g, I, J, ak, al, K, am, L, q int32
	_, _ = U, X
	N = m.G0
	r = 16
	e = N - r
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&r != 0 {
		goto f
	}
	Q = m.G0
	b = Q - 16
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, _consts[13]))
	if l1 != 19619644 {
		goto g
	}
	s = 16896318
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16842761
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(b))) = 16779123
	U = Fn4454(m, R, 16823403, b)
	a = m.M
	m.G0 = b + 16
	q = 0
d:
	m.G0 = e + 16
	return q
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if t == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[13]))
	X = Fn4454(m, W, 16917359, e)
	a = m.M
	q = V
	goto d
g:
	S = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+12)))
	s = T
	goto h
i:
	d = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	h = d & 32
	switch int32(uint32(d)>>2)&7 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if h == 0 {
		goto l
	}
	if d&64 != 0 {
		goto m
	}
	w = 28
n:
	x = l1 + w
o:
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1114111 < uint32(i) {
		y = i
		z = 0
		goto p
	}
	c = i
a:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[144]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<8|c&127<<1)+uint32(_consts[145]))))
	y = c
	z = ag
p:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(z*9)+uint32(_consts[146]))))
	if l0 == 0 {
		g = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 19619052 {
		g = f
		goto b
	}
	A = 19619052
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto q
	}
	l = j
r:
	if l != A {
		goto s
	}
	p = 1
e:
	if p != 0 {
		g = f
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aj = m.T0[ai].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aj+1))))
	if G == 255 {
		goto t
	}
	H = G
u:
	g = H
b:
	I = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[147])))
	J = Fn9540(m, I)
	a = m.M
	if -1 < J {
		goto v
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, al, 16876201)
	a = m.M
	L = ak
w:
	q = L
	goto d
k:
	if h == 0 {
		goto x
	}
	if d&64 != 0 {
		goto y
	}
	v = 28
z:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l1+v))))
	c = ab
	goto a
j:
	if h == 0 {
		goto A
	}
	if d&64 != 0 {
		goto B
	}
	u = 28
C:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	c = Y
	goto a
A:
	Z = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	c = aa
	goto a
B:
	u = 20
	goto C
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	c = ad
	goto a
y:
	v = 20
	goto z
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	x = ae
	goto o
m:
	w = 20
	goto n
c:
	p = o
	goto e
q:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if D < 1 {
		o = C
		goto c
	}
	n = k + 16
	E = D
D:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if ah == A {
		goto E
	}
	F = E + -1
	if F == 0 {
		o = C
		goto c
	}
	n = n + 4
	E = F
	goto D
F:
	o = 0
	goto c
s:
	B = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if B != 0 {
		l = B
		goto r
	}
	goto F
E:
	p = 1
	goto e
t:
	H = f
	goto u
v:
	K = 0
	am = Fn3308(m, I, J, 1, K, K)
	a = m.M
	L = am
	goto w
}
func Fn7192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, r, f, P, Q, R, b, S, T, U, s, V, t, W, X, Y int32
	var d, h, u, Z, aa, ab, v, ac, ad, ae, w, af, x, i, c, ag int32
	var ah, y, z, g, j, A, k, l, B, C, D, n, E, ai, F, o int32
	var p, aj, G, ak, H, I, e, J, K, al, am, L, an, N, q int32
	_, _ = V, Y
	O = m.G0
	r = 16
	f = O - r
	m.G0 = f
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&r != 0 {
		goto f
	}
	R = m.G0
	b = R - 16
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	if l1 != 19619644 {
		goto g
	}
	s = 16896318
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16842761
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(b))) = 16870276
	V = Fn4454(m, S, 16823403, b)
	a = m.M
	m.G0 = b + 16
	q = 0
d:
	m.G0 = f + 16
	return q
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if t == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	Y = Fn4454(m, X, 16917597, f)
	a = m.M
	q = W
	goto d
g:
	T = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+12)))
	s = U
	goto h
i:
	d = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	h = d & 32
	switch int32(uint32(d)>>2)&7 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if h == 0 {
		goto l
	}
	if d&64 != 0 {
		goto m
	}
	w = 28
n:
	x = l1 + w
o:
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1114111 < uint32(i) {
		y = i
		z = 0
		goto p
	}
	c = i
a:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[144]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<8|c&127<<1)+uint32(_consts[145]))))
	y = c
	z = ah
p:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(z*9)+uint32(_consts[148]))))
	if l0 == 0 {
		e = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 19619052 {
		e = g
		goto b
	}
	A = 19619052
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto q
	}
	l = j
r:
	if l != A {
		goto s
	}
	p = 1
e:
	if p != 0 {
		e = g
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	G = m.T0[aj].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	if ak != 0 {
		goto t
	}
	e = 0
b:
	J = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[149])))
	K = Fn9540(m, J)
	a = m.M
	if -1 < K {
		goto u
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, am, 16876201)
	a = m.M
	N = al
v:
	q = N
	goto d
k:
	if h == 0 {
		goto w
	}
	if d&64 != 0 {
		goto x
	}
	v = 28
y:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1+v))))
	c = ac
	goto a
j:
	if h == 0 {
		goto z
	}
	if d&64 != 0 {
		goto A
	}
	u = 28
B:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	c = Z
	goto a
z:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	c = ab
	goto a
A:
	u = 20
	goto B
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	c = ae
	goto a
x:
	v = 20
	goto y
l:
	af = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	x = af
	goto o
m:
	w = 20
	goto n
c:
	p = o
	goto e
q:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if D < 1 {
		o = C
		goto c
	}
	n = k + 16
	E = D
C:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if ai == A {
		goto D
	}
	F = E + -1
	if F == 0 {
		o = C
		goto c
	}
	n = n + 4
	E = F
	goto C
E:
	o = 0
	goto c
s:
	B = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if B != 0 {
		l = B
		goto r
	}
	goto E
D:
	p = 1
	goto e
t:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if H == 255 {
		goto F
	}
	I = H
G:
	e = I
	goto b
F:
	I = g
	goto G
u:
	L = 0
	an = Fn3308(m, J, K, 1, L, L)
	a = m.M
	N = an
	goto v
}
func Fn7194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, r, f, K, L, N, b, O, P, Q, s, R, t, S, T, U int32
	var d, h, u, V, W, X, v, Y, Z, aa, w, ab, x, i, c, ac int32
	var ad, y, z, g, j, A, k, l, B, C, D, n, E, ae, F, o int32
	var p, af, G, ag, H, I, e, ah, q int32
	_, _ = R, U
	J = m.G0
	r = 16
	f = J - r
	m.G0 = f
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if L&r != 0 {
		goto f
	}
	N = m.G0
	b = N - 16
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, _consts[13]))
	if l1 != 19619644 {
		goto g
	}
	s = 16896318
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16842761
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(b))) = 16927934
	R = Fn4454(m, O, 16823403, b)
	a = m.M
	m.G0 = b + 16
	q = 0
d:
	m.G0 = f + 16
	return q
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if t == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[13]))
	U = Fn4454(m, T, 16918178, f)
	a = m.M
	q = S
	goto d
g:
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+12)))
	s = Q
	goto h
i:
	d = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	h = d & 32
	switch int32(uint32(d)>>2)&7 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if h == 0 {
		goto l
	}
	if d&64 != 0 {
		goto m
	}
	w = 28
n:
	x = l1 + w
o:
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1114111 < uint32(i) {
		y = i
		z = 0
		goto p
	}
	c = i
a:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[144]))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<8|c&127<<1)+uint32(_consts[145]))))
	y = c
	z = ad
p:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(z*9)+uint32(_consts[150]))))
	if l0 == 0 {
		e = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 19619052 {
		e = g
		goto b
	}
	A = 19619052
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto q
	}
	l = j
r:
	if l != A {
		goto s
	}
	p = 1
e:
	if p != 0 {
		e = g
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	G = m.T0[af].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	if ag != 0 {
		goto t
	}
	e = 0
b:
	ah = Fn1784(m, e)
	a = m.M
	q = ah
	goto d
k:
	if h == 0 {
		goto u
	}
	if d&64 != 0 {
		goto v
	}
	v = 28
w:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l1+v))))
	c = Y
	goto a
j:
	if h == 0 {
		goto x
	}
	if d&64 != 0 {
		goto y
	}
	u = 28
z:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	c = V
	goto a
x:
	W = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	c = X
	goto a
y:
	u = 20
	goto z
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	c = aa
	goto a
v:
	v = 20
	goto w
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	x = ab
	goto o
m:
	w = 20
	goto n
c:
	p = o
	goto e
q:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if D < 1 {
		o = C
		goto c
	}
	n = k + 16
	E = D
A:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if ae == A {
		goto B
	}
	F = E + -1
	if F == 0 {
		o = C
		goto c
	}
	n = n + 4
	E = F
	goto A
C:
	o = 0
	goto c
s:
	B = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if B != 0 {
		l = B
		goto r
	}
	goto C
B:
	p = 1
	goto e
t:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+3))))
	if H == 255 {
		goto D
	}
	I = H
E:
	e = I
	goto b
D:
	I = g
	goto E
}
func Fn7195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, r, f, P, Q, R, b, S, T, U, s, V, t, W, X, Y int32
	var d, h, u, Z, aa, ab, v, ac, ad, ae, w, af, x, i, c, ag int32
	var ah, y, z, g, j, A, k, l, B, C, D, n, E, ai, F, o int32
	var p, aj, G, ak, H, I, e, J, K, al, am, L, an, N, q int32
	_, _ = V, Y
	O = m.G0
	r = 16
	f = O - r
	m.G0 = f
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&r != 0 {
		goto f
	}
	R = m.G0
	b = R - 16
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	if l1 != 19619644 {
		goto g
	}
	s = 16896318
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16842761
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(b))) = 16874695
	V = Fn4454(m, S, 16823403, b)
	a = m.M
	m.G0 = b + 16
	q = 0
d:
	m.G0 = f + 16
	return q
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if t == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	Y = Fn4454(m, X, 16917933, f)
	a = m.M
	q = W
	goto d
g:
	T = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+12)))
	s = U
	goto h
i:
	d = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	h = d & 32
	switch int32(uint32(d)>>2)&7 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if h == 0 {
		goto l
	}
	if d&64 != 0 {
		goto m
	}
	w = 28
n:
	x = l1 + w
o:
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1114111 < uint32(i) {
		y = i
		z = 0
		goto p
	}
	c = i
a:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[144]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<8|c&127<<1)+uint32(_consts[145]))))
	y = c
	z = ah
p:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(z*9)+uint32(_consts[151]))))
	if l0 == 0 {
		e = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 19619052 {
		e = g
		goto b
	}
	A = 19619052
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto q
	}
	l = j
r:
	if l != A {
		goto s
	}
	p = 1
e:
	if p != 0 {
		e = g
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	G = m.T0[aj].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	if ak != 0 {
		goto t
	}
	e = 0
b:
	J = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[152])))
	K = Fn9540(m, J)
	a = m.M
	if -1 < K {
		goto u
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, am, 16876201)
	a = m.M
	N = al
v:
	q = N
	goto d
k:
	if h == 0 {
		goto w
	}
	if d&64 != 0 {
		goto x
	}
	v = 28
y:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1+v))))
	c = ac
	goto a
j:
	if h == 0 {
		goto z
	}
	if d&64 != 0 {
		goto A
	}
	u = 28
B:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	c = Z
	goto a
z:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	c = ab
	goto a
A:
	u = 20
	goto B
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	c = ae
	goto a
x:
	v = 20
	goto y
l:
	af = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	x = af
	goto o
m:
	w = 20
	goto n
c:
	p = o
	goto e
q:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if D < 1 {
		o = C
		goto c
	}
	n = k + 16
	E = D
C:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if ai == A {
		goto D
	}
	F = E + -1
	if F == 0 {
		o = C
		goto c
	}
	n = n + 4
	E = F
	goto C
E:
	o = 0
	goto c
s:
	B = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if B != 0 {
		l = B
		goto r
	}
	goto E
D:
	p = 1
	goto e
t:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+4))))
	if H == 255 {
		goto F
	}
	I = H
G:
	e = I
	goto b
F:
	I = g
	goto G
u:
	L = 0
	an = Fn3308(m, J, K, 1, L, L)
	a = m.M
	N = an
	goto v
}
func Fn7197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, x, b, y, z, A, d, B, C, D, j, E, k, F, G int32
	var H, g, i, l, I, J, K, n, L, N, O, o, P, p, Q, f int32
	var h, R, q, r, S, s, t, T, U, u, V, v, W, X, e int32
	_, _ = E, H
	w = m.G0
	c = w - 288
	m.G0 = c
	if uint32(l2+-1) < 2 {
		goto c
	}
	x = Fn4626(m, 16898845, l2, 1, 2)
	a = m.M
	if x != 0 {
		goto c
	}
	e = 0
a:
	m.G0 = c + 288
	return e
c:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 != 0 {
		goto f
	}
	A = m.G0
	d = A - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, _consts[13]))
	if b != 19619644 {
		goto g
	}
	j = 16896318
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16842761
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(d))) = 16898845
	E = Fn4454(m, B, 16823403, d)
	a = m.M
	m.G0 = d + 16
	e = 0
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if k == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[13]))
	H = Fn4454(m, G, 16918566, c)
	a = m.M
	e = F
	goto a
g:
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+12)))
	j = D
	goto h
i:
	g = *(*int32)(unsafe.Add(a, uint32(b+16)))
	i = g & 32
	switch int32(uint32(g)>>2)&7 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if i == 0 {
		goto l
	}
	if g&64 != 0 {
		goto m
	}
	o = 28
n:
	p = b + o
o:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	f = Q
b:
	if l2 < 2 {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	R = Fn7198(m, l0, f, c+16, 256, 0)
	a = m.M
	if R != 0 {
		goto d
	}
	if h == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	e = h
	goto a
k:
	if i == 0 {
		goto q
	}
	if g&64 != 0 {
		goto r
	}
	n = 28
s:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b+n))))
	f = L
	goto b
j:
	if i == 0 {
		goto t
	}
	if g&64 != 0 {
		goto u
	}
	l = 28
v:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b+l))))
	f = I
	goto b
t:
	J = *(*int32)(unsafe.Add(a, uint32(b+28)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	f = K
	goto b
u:
	l = 20
	goto v
q:
	N = *(*int32)(unsafe.Add(a, uint32(b+28)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	f = O
	goto b
r:
	n = 20
	goto s
l:
	P = *(*int32)(unsafe.Add(a, uint32(b+28)))
	p = P
	goto o
m:
	o = 20
	goto n
e:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, X, 16898442)
	a = m.M
	e = W
	goto a
d:
	s = c + 16
	t = Fn9540(m, s)
	a = m.M
	if -1 < t {
		goto w
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, U, 16876201)
	a = m.M
	v = T
x:
	e = v
	goto a
p:
	r = 0
	S = Fn7198(m, l0, f, c+16, 256, r)
	a = m.M
	if S == r {
		goto e
	}
	goto d
w:
	u = 0
	V = Fn3308(m, s, t, 1, u, u)
	a = m.M
	v = V
	goto x
}
func Fn7444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, K, b, L, s, N, O, e, t, u, o, p, P, Q, v, f int32
	var R, w, S, x, T, U, V, y, z, A, W, B, X, k, Y, Z int32
	var aa, ab, g, ac, C, D, E, ad, ae, af, ag, h, ah, d, ai, c int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, F, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, q, aG, aH, aI, aJ, aK, i, j int32
	var aL, l, G, H, n, I, J int32
	var aM, aN, aO, aP, aQ, aR, aS int64
	_, _, _, _, _, _ = W, aj, ao, as, aw, aB
	r = 0
	K = m.G0
	b = K - 80
	m.G0 = b
	if l3 == r {
		s = r
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	s = L
k:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	aM = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -2
	if l1 == N {
		goto h
	}
	if l2 != 1 {
		goto h
	}
	if l3 == 0 {
		o = l1
		goto l
	}
h:
	e = 0
	t = 1
	u = Fn4625(m, l1, l2, e, l3, 19891932, t, t, e, e, b+72)
	a = m.M
	if u == e {
		j = e
		goto a
	}
	o = u
l:
	p = 0
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = Fn7433(m, P, b+8)
	a = m.M
	if Q == p {
		j = p
		goto a
	}
	v = -2
	if s+l2 == 1 {
		d = v
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if f == 19619644 {
		d = v
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(f+4)))
	w = *(*int32)(unsafe.Add(a, uint32(R+48)))
	if w != 0 {
		goto m
	}
	x = 0
n:
	if x != 0 {
		goto o
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[13]))
	V = *(*int32)(unsafe.Add(a, uint32(f+4)))
	y = *(*int32)(unsafe.Add(a, uint32(V+12)))
	z = Fn9547(m, y, 46)
	a = m.M
	if z != 0 {
		goto p
	}
	A = y
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	W = Fn4454(m, U, 16826114, b)
	a = m.M
	j = T
a:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2582(m, aL)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if l == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto e
	}
	Fn2323(m, l)
	a = m.M
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto f
	}
	Fn2323(m, n)
	a = m.M
f:
	m.G0 = b + 80
	return j
d:
	ai = m.G0
	c = ai - 192
	m.G0 = c
	aj = base.B2i32(d == -2)
	if d == -2 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if ak != 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if al != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16799446
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = Fn4454(m, an, 16875144, c)
	a = m.M
	i = am
b:
	m.G0 = c + 192
	j = i
	goto a
o:
	B = 4
	X = m.G0
	k = X - 16
	m.G0 = k
	Y = *(*int32)(unsafe.Add(a, uint32(f+B)))
	if Y != 19571784 {
		goto r
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[135]))
	ab = Fn3702(m, aa, 16836346, 1)
	a = m.M
	if ab != 0 {
		h = Z
		goto c
	}
r:
	g = Fn509(m, f)
	a = m.M
	if g != 0 {
		goto s
	}
	h = 0
c:
	m.G0 = k + 16
	if h == 0 {
		j = p
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = ah
	goto d
m:
	S = *(*int32)(unsafe.Add(a, uint32(w+132)))
	x = base.B2i32(S != 0)
	goto n
p:
	A = z + 1
	goto q
s:
	ac = Fn1789(m, g, k+12)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto i
	}
	Fn2323(m, g)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if !(E < 1) {
		ad = 0
		ae = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, ae, 16866506)
		a = m.M
		h = ad
		goto c
	}
	if !(-1 < E) {
		af = 0
		ag = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, ag, 16866737)
		a = m.M
		h = af
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+B))) = ac
	h = 1
	goto c
g:
	if d == -2 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if ap != -1 {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16799446
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[5]))
		as = Fn4454(m, ar, 16923435, c+16)
		a = m.M
		i = aq
		goto b
	}
t:
	F = b + 48
	at = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if at&255 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16799446
		au = 0
		av = *(*int32)(unsafe.Add(a, _consts[5]))
		aw = Fn4454(m, av, 16845422, c+32)
		a = m.M
		i = au
		goto b
	}
	ax = Fn4657(m)
	a = m.M
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ay != 1 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(b+44)))
	aA = Fn9173(m, az, c+48)
	a = m.M
	q = aA
j:
	Fn4658(m, ax)
	a = m.M
	if q == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, _consts[117]))
	aH = *(*int32)(unsafe.Add(a, uint32(b+60)))
	aI = Fn4494(m, aG, aH)
	a = m.M
	i = aI
	goto b
u:
	aB = base.B2i32(d != -2)
	if d == -2 {
		aC = *(*int32)(unsafe.Add(a, uint32(b+40)))
		aD = Fn9278(m, aC, c+48)
		a = m.M
		q = aD
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if d == -2 {
	}
	aF = Fn9252(m, d, aE, c+48, 1)
	a = m.M
	q = aF
	goto j
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aK = Fn7477(m, aJ, c+48)
	a = m.M
	i = aK
	goto b
}
func Fn7452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, e, A, d, am, an, ao, N, O, P, Q, ap, aq, o, ar, R int32
	var l, as, f, at, S, au, av, aw, ax, ay, B, p, az, T, aA, aB int32
	var aC, aD, aE, C, U, n, V, b, q, aF, D, g, aG, aH, aI, aJ int32
	var W, aK, aL, aM, aN, aO, aP, r, X, Y, E, s, aQ, F, h, aR int32
	var aS, aT, aU, Z, aV, aW, aX, aY, aZ, a0, t, aa, ab, u, a1, G int32
	var i, a2, a3, a4, a5, ac, a6, a7, a8, a9, ba, bb, v, H, ad, ae int32
	var w, bc, I, j, bd, be, bf, bg, af, bh, bi, bj, bk, bl, bm, x int32
	var J, ag, ah, y, bn, K, k, bo, bp, bq, br, ai, bs, bt, bu, bv int32
	var bw, bx, z, L, aj, ak, c int32
	_, _, _ = am, ay, aE
	al = m.G0
	e = al - 400
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, A)
	a = m.M
	d = e + 10
	am = 0
	an = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	N = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, uint32(d)+65)) = N
	O = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = O
	P = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(d)+130)) = P
	Q = int32(*(*uint16)(unsafe.Add(a, _consts[166])))
	*(*uint16)(unsafe.Add(a, uint32(d)+134)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(d)+195)) = P
	*(*uint16)(unsafe.Add(a, uint32(d)+199)) = uint16(Q)
	ap = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, uint32(d)+263)) = ap
	aq = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+325)) = N
	if A != 0 {
		Fn5299(m, A)
		a = m.M
		o = 0
		ar = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		R = 32
		l = *(*int32)(unsafe.Add(a, uint32(ar+R)))
		as = m.G0
		f = as - R
		m.G0 = f
		at = Fn2836(m, l)
		a = m.M
		S = Fn1956(m, at, 19716948)
		a = m.M
		if S != 0 {
			B = 0
			p = Fn1792(m, S)
			a = m.M
			if p < B {
				b = B
			} else {
				az = Fn2836(m, l)
				a = m.M
				T = Fn1956(m, az, 19716980)
				a = m.M
				if T != 0 {
					C = 0
					U = Fn1792(m, T)
					a = m.M
					if U < C {
						b = C
					} else {
						n = Fn4590(m, l, p)
						a = m.M
						if n == 0 {
							b = C
						} else {
							*(*int32)(unsafe.Add(a, uint32(n+8))) = U
							*(*int32)(unsafe.Add(a, uint32(n+12))) = -1
							if p == 0 {
							} else {
								V = p << 2
								if V == 0 {
								} else {
									base.MemoryFill(m, n+16, int32(0), V)
								}
							}
							b = n
						}
					}
				} else {
					aA = Fn4469(m)
					a = m.M
					if aA != 0 {
						b = B
					} else {
						aB = *(*int32)(unsafe.Add(a, uint32(l+12)))
						*(*int32)(unsafe.Add(a, uint32(f)+16)) = 19716980
						*(*int32)(unsafe.Add(a, uint32(f)+20)) = aB
						aC = 0
						aD = *(*int32)(unsafe.Add(a, _consts[13]))
						aE = Fn4454(m, aD, 16834592, f+16)
						a = m.M
						b = aC
					}
				}
			}
		} else {
			au = Fn4469(m)
			a = m.M
			if au != 0 {
				b = 0
			} else {
				av = *(*int32)(unsafe.Add(a, uint32(l+12)))
				*(*int32)(unsafe.Add(a, uint32(f))) = 19716948
				*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
				aw = 0
				ax = *(*int32)(unsafe.Add(a, _consts[13]))
				ay = Fn4454(m, ax, 16834592, f)
				a = m.M
				b = aw
			}
		}
		m.G0 = f + 32
		if b == 0 {
			c = o
		} else {
			q = e + 10
			aF = 0
			D = Fn9540(m, q)
			a = m.M
			g = *(*int32)(unsafe.Add(a, _consts[16]))
			aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
			if aG == aF {
				W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
				if W == 0 {
					aM = Fn5310(m, g)
					a = m.M
					aN = *(*int32)(unsafe.Add(a, uint32(aM+76)))
					aO = Fn3358(m, aN)
					a = m.M
					aP = Fn3371(m, q, D, aO, 0)
					a = m.M
					r = aP
				} else {
					aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
					aL = Fn3339(m, q, D, W, aK)
					a = m.M
					r = aL
				}
			} else {
				aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
				aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
				aJ = Fn3308(m, q, D, aH, aI, 0)
				a = m.M
				r = aJ
			}
			if r != 0 {
				E = 0
				*(*int32)(unsafe.Add(a, uint32(b+16))) = r
				s = e + 75
				aQ = 0
				F = Fn9540(m, s)
				a = m.M
				h = *(*int32)(unsafe.Add(a, _consts[16]))
				aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
				if aR == aQ {
					Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
					if Z == 0 {
						aX = Fn5310(m, h)
						a = m.M
						aY = *(*int32)(unsafe.Add(a, uint32(aX+76)))
						aZ = Fn3358(m, aY)
						a = m.M
						a0 = Fn3371(m, s, F, aZ, 0)
						a = m.M
						t = a0
					} else {
						aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
						aW = Fn3339(m, s, F, Z, aV)
						a = m.M
						t = aW
					}
				} else {
					aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
					aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
					aU = Fn3308(m, s, F, aS, aT, 0)
					a = m.M
					t = aU
				}
				if t != 0 {
					*(*int32)(unsafe.Add(a, uint32(b+20))) = t
					u = e + 140
					a1 = 0
					G = Fn9540(m, u)
					a = m.M
					i = *(*int32)(unsafe.Add(a, _consts[16]))
					a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
					if a2 == a1 {
						ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
						if ac == 0 {
							a8 = Fn5310(m, i)
							a = m.M
							a9 = *(*int32)(unsafe.Add(a, uint32(a8+76)))
							ba = Fn3358(m, a9)
							a = m.M
							bb = Fn3371(m, u, G, ba, 0)
							a = m.M
							v = bb
						} else {
							a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
							a7 = Fn3339(m, u, G, ac, a6)
							a = m.M
							v = a7
						}
					} else {
						a3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
						a4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
						a5 = Fn3308(m, u, G, a3, a4, 0)
						a = m.M
						v = a5
					}
					if v != 0 {
						*(*int32)(unsafe.Add(a, uint32(b+24))) = v
						w = e + 205
						bc = 0
						I = Fn9540(m, w)
						a = m.M
						j = *(*int32)(unsafe.Add(a, _consts[16]))
						bd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
						if bd == bc {
							af = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
							if af == 0 {
								bj = Fn5310(m, j)
								a = m.M
								bk = *(*int32)(unsafe.Add(a, uint32(bj+76)))
								bl = Fn3358(m, bk)
								a = m.M
								bm = Fn3371(m, w, I, bl, 0)
								a = m.M
								x = bm
							} else {
								bh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
								bi = Fn3339(m, w, I, af, bh)
								a = m.M
								x = bi
							}
						} else {
							be = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
							bf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
							bg = Fn3308(m, w, I, be, bf, 0)
							a = m.M
							x = bg
						}
						if x != 0 {
							*(*int32)(unsafe.Add(a, uint32(b+28))) = x
							y = e + 270
							bn = 0
							K = Fn9540(m, y)
							a = m.M
							k = *(*int32)(unsafe.Add(a, _consts[16]))
							bo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
							if bo == bn {
								ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
								if ai == 0 {
									bu = Fn5310(m, k)
									a = m.M
									bv = *(*int32)(unsafe.Add(a, uint32(bu+76)))
									bw = Fn3358(m, bv)
									a = m.M
									bx = Fn3371(m, y, K, bw, 0)
									a = m.M
									z = bx
								} else {
									bs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
									bt = Fn3339(m, y, K, ai, bs)
									a = m.M
									z = bt
								}
							} else {
								bp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
								bq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
								br = Fn3308(m, y, K, bp, bq, 0)
								a = m.M
								z = br
							}
							if z != 0 {
								*(*int32)(unsafe.Add(a, uint32(b+32))) = z
								c = b
							} else {
								L = 0
								aj = *(*int32)(unsafe.Add(a, uint32(b)))
								if 1073741823 < aj {
									c = L
								} else {
									ak = aj + -1
									*(*int32)(unsafe.Add(a, uint32(b))) = ak
									if ak != 0 {
										c = L
									} else {
										Fn2323(m, b)
										a = m.M
										c = L
									}
								}
							}
						} else {
							J = 0
							ag = *(*int32)(unsafe.Add(a, uint32(b)))
							if 1073741823 < ag {
								c = J
							} else {
								ah = ag + -1
								*(*int32)(unsafe.Add(a, uint32(b))) = ah
								if ah != 0 {
									c = J
								} else {
									Fn2323(m, b)
									a = m.M
									c = J
								}
							}
						}
					} else {
						H = 0
						ad = *(*int32)(unsafe.Add(a, uint32(b)))
						if 1073741823 < ad {
							c = H
						} else {
							ae = ad + -1
							*(*int32)(unsafe.Add(a, uint32(b))) = ae
							if ae != 0 {
								c = H
							} else {
								Fn2323(m, b)
								a = m.M
								c = H
							}
						}
					}
				} else {
					aa = *(*int32)(unsafe.Add(a, uint32(b)))
					if 1073741823 < aa {
						c = E
					} else {
						ab = aa + -1
						*(*int32)(unsafe.Add(a, uint32(b))) = ab
						if ab != 0 {
							c = E
						} else {
							Fn2323(m, b)
							a = m.M
							c = E
						}
					}
				}
			} else {
				X = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < X {
					c = o
				} else {
					Y = X + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = Y
					if Y != 0 {
						c = o
					} else {
						Fn2323(m, b)
						a = m.M
						c = o
					}
				}
			}
		}
		m.G0 = e + 400
		return c
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, g, H, h, c, n, d, o, I, J, e, K, L, N, p, q int32
	var O, r, P, s, Q, R, f, S, T, U, t, u, V, v, W, w int32
	var x, X, i, j, k, Y, y, z, A, Z, aa, l, B, ab, ac, C int32
	var ad, D, ae, E, F, af, b int32
	_, _, _ = Y, aa, ac
	G = m.G0
	g = G - 16
	m.G0 = g
	if l3 == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	h = H + l2
c:
	c = 0
	n = Fn4625(m, l1, l2, c, l3, 19893036, 2, 3, c, c, g+4)
	a = m.M
	if n == c {
		b = c
		goto a
	}
	d = n
	o = h
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = m.G0
	e = J - 16
	m.G0 = e
	K = Fn1789(m, I, e+12)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L == 0 {
		p = K
		goto j
	}
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, N, 16788227)
	a = m.M
	p = -1
j:
	m.G0 = e + 16
	if p != -1 {
		goto d
	}
	q = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if r == q {
		s = q
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = P
k:
	if s == 0 {
		goto d
	}
	b = 0
a:
	m.G0 = g + 16
	return b
h:
	if l1 == 0 {
		h = l2
		goto c
	}
	if l2&-2 != 2 {
		h = l2
		goto c
	}
	d = l1
	o = l2
	goto i
d:
	Q = *(*int32)(unsafe.Add(a, uint32(d+4)))
	R = m.G0
	f = R - 16
	m.G0 = f
	S = Fn1789(m, Q, f+12)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if T == 0 {
		t = S
		goto l
	}
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, U, 16788227)
	a = m.M
	t = -1
l:
	m.G0 = f + 16
	if t != -1 {
		goto m
	}
	u = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, uint32(V+88)))
	if v == u {
		w = u
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = W
n:
	if w != 0 {
		b = 0
		goto a
	}
m:
	if o == 2 {
		goto b
	}
	x = 0
	X = *(*int32)(unsafe.Add(a, uint32(d+8)))
	i = Fn2345(m, X)
	a = m.M
	if i < x {
		b = x
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[169]))
	if i != 0 {
		goto e
	}
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[10])) = 58
	if k != 0 {
		goto o
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = Fn1784(m, F)
	a = m.M
	b = af
	goto a
g:
	C = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if D == C {
		E = C
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = ae
p:
	if E == 0 {
		goto q
	}
	b = 0
	goto a
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[10])) = 58
	if l != 0 {
		goto r
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if i != 0 {
		goto b
	}
	if j != 0 {
		F = 0
		goto f
	}
	goto b
e:
	goto s
t:
	if j != -1 {
		goto u
	}
	Y = 0
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = 52
	*(*int32)(unsafe.Add(a, _consts[169])) = base.B2i32(y != z)
	if y == z {
		goto b
	}
u:
	A = 0
	Z = *(*int32)(unsafe.Add(a, _consts[117]))
	aa = Fn4495(m, Z, A, A)
	a = m.M
	goto g
o:
	Fn5299(m, k)
	a = m.M
	goto t
v:
	B = 0
	ab = *(*int32)(unsafe.Add(a, _consts[117]))
	ac = Fn4495(m, ab, B, B)
	a = m.M
	goto g
r:
	Fn5299(m, l)
	a = m.M
	goto v
q:
	F = -1
	goto f
}
func Fn7477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, bJ, c, bK, aI, bL, bM, bN, bO, bP, ac, O, bQ, aJ, bR, bS int32
	var bT, bU, bV, ad, aK, w, aL, b, bW, aM, bX, P, Q, bY, bZ, x int32
	var b0, aN, R, aO, aP, ae, af, h, b1, S, T, b2, b3, y, b4, aQ int32
	var U, aR, aS, ag, ah, i, b5, aT, aU, b6, b7, ai, aV, b8, b9, aj int32
	var ca, V, W, cb, cc, z, cd, aW, X, ak, aX, aY, al, Y, am, j int32
	var an, ao, ap, aZ, a0, a1, ce, k, l, cf, aq, a2, cg, A, ar, as int32
	var a3, a4, B, C, a5, a6, a7, a8, d, a9, at, ba, bb, bc, ch, n int32
	var o, ci, au, bd, cj, D, av, aw, be, bf, E, F, bg, bh, bi, bj int32
	var e, bk, ax, bl, bm, bn, ck, p, q, cl, ay, bo, cm, G, az, aA int32
	var bp, bq, H, I, br, bs, bt, bu, f, bv, aB, cn, bw, co, bx, cp int32
	var Z, aa, cq, cr, J, cs, by, ab, bz, bA, aC, aD, r, bB, bC int32
	var s, aE, bD, t, aF, bE, g, bF, bG, aG, bH, K, L, N, u, aH int64
	var bI int64
	_, _, _, _, _, _ = bP, bV, b0, b4, cd, cs
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bJ = m.G0
	c = bJ - 32
	m.G0 = c
	bK = Fn2836(m, v)
	a = m.M
	aI = Fn1956(m, bK, 19716948)
	a = m.M
	if aI != 0 {
		goto A
	}
	bL = Fn4469(m)
	a = m.M
	if bL != 0 {
		b = 0
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 19716948
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bM
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[13]))
	bP = Fn4454(m, bO, 16834592, c)
	a = m.M
	b = bN
b:
	m.G0 = c + 32
	if b == 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aM = Fn1784(m, bW)
	a = m.M
	if aM == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aM
	s = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	if 1024 < uint64(s) {
		goto B
	}
	h = base.I32_wrap_i64(s)<<4 + 19674560
d:
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = h
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 1024 < uint64(t) {
		goto C
	}
	i = base.I32_wrap_i64(t)<<4 + 19674560
e:
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	b5 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aT = Fn1784(m, b5)
	a = m.M
	if aT == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if aU != -1 {
		goto D
	}
	b6 = Fn1784(m, -1)
	a = m.M
	ai = b6
E:
	if ai == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ai
	aV = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if aV != -1 {
		goto F
	}
	b8 = Fn1784(m, -1)
	a = m.M
	aj = b8
G:
	if aj == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+36))) = aj
	g = *(*int64)(unsafe.Add(a, uint32(l1+48)))
	if 1029 < uint64(g+5) {
		goto H
	}
	j = base.I32_wrap_i64(g)<<4 + 19674560
f:
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+40))) = j
	an = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	K = *(*int64)(unsafe.Add(a, uint32(l1+72)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	aZ = -1
	a0 = Fn5427(m, K)
	a = m.M
	if a0 == 0 {
		at = aZ
		goto n
	}
	Fn2763(m, b, 7, a0)
	a = m.M
	a1 = Fn1445(m, base.F64_add(base.F64_mul(base.F64_convert_i32_u(ap), float64(1e-09)), base.F64_convert_i64_s(K)))
	a = m.M
	if a1 == 0 {
		at = aZ
		goto n
	}
	Fn2763(m, b, 10, a1)
	a = m.M
	if 18446744071 < uint64(K+9223372036) {
		goto I
	}
	ce = Fn1811(m, K*1000000000+base.I64_extend_i32_u(ap))
	a = m.M
	d = ce
g:
	if d == 0 {
		goto J
	}
	Fn2763(m, b, 13, d)
	a = m.M
J:
	if d != 0 {
		goto K
	}
	a9 = -1
L:
	at = a9
n:
	if at < 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1+88)))
	ba = -1
	bb = Fn5427(m, L)
	a = m.M
	if bb == 0 {
		ax = ba
		goto o
	}
	Fn2763(m, b, 8, bb)
	a = m.M
	bc = Fn1445(m, base.F64_add(base.F64_mul(base.F64_convert_i32_u(ao), float64(1e-09)), base.F64_convert_i64_s(L)))
	a = m.M
	if bc == 0 {
		ax = ba
		goto o
	}
	Fn2763(m, b, 11, bc)
	a = m.M
	if 18446744071 < uint64(L+9223372036) {
		goto M
	}
	ch = Fn1811(m, L*1000000000+base.I64_extend_i32_u(ao))
	a = m.M
	e = ch
h:
	if e == 0 {
		goto N
	}
	Fn2763(m, b, 14, e)
	a = m.M
N:
	if e != 0 {
		goto O
	}
	bk = -1
P:
	ax = bk
o:
	if ax < 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1+104)))
	bl = -1
	bm = Fn5427(m, N)
	a = m.M
	if bm == 0 {
		aB = bl
		goto p
	}
	Fn2763(m, b, 9, bm)
	a = m.M
	bn = Fn1445(m, base.F64_add(base.F64_mul(base.F64_convert_i32_u(an), float64(1e-09)), base.F64_convert_i64_s(N)))
	a = m.M
	if bn == 0 {
		aB = bl
		goto p
	}
	Fn2763(m, b, 12, bn)
	a = m.M
	if 18446744071 < uint64(N+9223372036) {
		goto Q
	}
	ck = Fn1811(m, N*1000000000+base.I64_extend_i32_u(an))
	a = m.M
	f = ck
i:
	if f == 0 {
		goto R
	}
	Fn2763(m, b, 15, f)
	a = m.M
R:
	if f != 0 {
		goto S
	}
	bv = -1
T:
	aB = bv
p:
	if aB < 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	bw = Fn1784(m, cn)
	a = m.M
	if bw == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bw
	co = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	bx = Fn1784(m, co)
	a = m.M
	if bx == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+84))) = bx
	u = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if 1024 < uint64(u) {
		goto U
	}
	r = base.I32_wrap_i64(u)<<4 + 19674560
j:
	if r == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+88))) = r
	return b
c:
	return 0
A:
	ac = 0
	O = Fn1792(m, aI)
	a = m.M
	if O < ac {
		b = ac
		goto b
	}
	bQ = Fn2836(m, v)
	a = m.M
	aJ = Fn1956(m, bQ, 19716980)
	a = m.M
	if aJ != 0 {
		goto V
	}
	bR = Fn4469(m)
	a = m.M
	if bR != 0 {
		b = ac
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 19716980
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bS
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[13]))
	bV = Fn4454(m, bU, 16834592, c+16)
	a = m.M
	b = bT
	goto b
V:
	ad = 0
	aK = Fn1792(m, aJ)
	a = m.M
	if aK < ad {
		b = ad
		goto b
	}
	w = Fn4590(m, v, O)
	a = m.M
	if w == 0 {
		b = ad
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w+8))) = aK
	*(*int32)(unsafe.Add(a, uint32(w+12))) = -1
	if O == 0 {
		goto q
	}
	aL = O << 2
	if aL == 0 {
		goto q
	}
	base.MemoryFill(m, w+16, int32(0), aL)
q:
	b = w
	goto b
a:
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bB {
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	if bC != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
	goto c
B:
	if 1073741823 < uint64(s) {
		goto W
	}
	bX = 0
	P = *(*int32)(unsafe.Add(a, _consts[16]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[28])))
	if Q == bX {
		goto X
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[28]))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[29]))) = bZ + -1
	Fn2386(m, Q)
	a = m.M
	R = Q
Y:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = base.I32_wrap_i64(s)
	aO = 8
	*(*int32)(unsafe.Add(a, uint32(R+aO))) = aO
	h = R
	goto d
W:
	if uint64(s) < 1152921504606846976 {
		goto Z
	}
	aP = 3
aa:
	ae = Fn1781(m, aP)
	a = m.M
	if ae != 0 {
		goto ab
	}
	h = 0
	goto d
X:
	x = Fn2589(m, 16)
	a = m.M
	if x == 0 {
		b0 = Fn4493(m)
		a = m.M
		h = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x+4))) = 19610276
	aN = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741823 < aN {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = aN + 1
ac:
	Fn2386(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x+8))) = 1
	R = x
	goto Y
ab:
	aE = s
	af = ae + 12
ad:
	*(*int32)(unsafe.Add(a, uint32(af))) = base.I32_wrap_i64(aE) & 1073741823
	bD = int64(uint64(aE) >> 30)
	if bD != 0 {
		aE = bD
		af = af + 4
		goto ad
	}
	h = ae
	goto d
Z:
	aP = 2
	goto aa
C:
	if 1073741823 < uint64(t) {
		goto ae
	}
	b1 = 0
	S = *(*int32)(unsafe.Add(a, _consts[16]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[28])))
	if T == b1 {
		goto af
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[28]))) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[29]))) = b3 + -1
	Fn2386(m, T)
	a = m.M
	U = T
ag:
	*(*int32)(unsafe.Add(a, uint32(U+12))) = base.I32_wrap_i64(t)
	aR = 8
	*(*int32)(unsafe.Add(a, uint32(U+aR))) = aR
	i = U
	goto e
ae:
	if uint64(t) < 1152921504606846976 {
		goto ah
	}
	aS = 3
ai:
	ag = Fn1781(m, aS)
	a = m.M
	if ag != 0 {
		goto aj
	}
	i = 0
	goto e
af:
	y = Fn2589(m, 16)
	a = m.M
	if y == 0 {
		b4 = Fn4493(m)
		a = m.M
		i = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 19610276
	aQ = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741823 < aQ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = aQ + 1
ak:
	Fn2386(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y+8))) = 1
	U = y
	goto ag
aj:
	aF = t
	ah = ag + 12
al:
	*(*int32)(unsafe.Add(a, uint32(ah))) = base.I32_wrap_i64(aF) & 1073741823
	bE = int64(uint64(aF) >> 30)
	if bE != 0 {
		aF = bE
		ah = ah + 4
		goto al
	}
	i = ag
	goto e
ah:
	aS = 2
	goto ai
D:
	b7 = Fn1785(m, aU)
	a = m.M
	ai = b7
	goto E
F:
	b9 = Fn1785(m, aV)
	a = m.M
	aj = b9
	goto G
H:
	if 2147483646 < uint64(g+1073741823) {
		goto am
	}
	ca = 0
	V = *(*int32)(unsafe.Add(a, _consts[16]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[28])))
	if W == ca {
		goto an
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[28]))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[29]))) = cc + -1
	Fn2386(m, W)
	a = m.M
	X = W
ao:
	ak = base.I32_wrap_i64(g)
	aX = ak >> 31
	*(*int32)(unsafe.Add(a, uint32(X+12))) = ak ^ aX - aX
	aY = 8
	*(*int32)(unsafe.Add(a, uint32(X+aY))) = int32(uint32(ak)>>30)&2 | aY
	j = X
	goto f
am:
	bF = g >> 63
	bG = g ^ bF - bF
	if uint64(bG) < 1152921504606846976 {
		goto ap
	}
	al = 3
aq:
	Y = Fn1781(m, al)
	a = m.M
	if Y != 0 {
		goto ar
	}
	j = 0
	goto f
an:
	z = Fn2589(m, 16)
	a = m.M
	if z == 0 {
		cd = Fn4493(m)
		a = m.M
		j = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 19610276
	aW = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = aW + 1
as:
	Fn2386(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z+8))) = 1
	X = z
	goto ao
ar:
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = al<<3 | base.I32_wrap_i64(int64(uint64(g)>>62))&2
	am = Y + 12
	aG = bG
at:
	*(*int32)(unsafe.Add(a, uint32(am))) = base.I32_wrap_i64(aG) & 1073741823
	bH = int64(uint64(aG) >> 30)
	if bH != 0 {
		am = am + 4
		aG = bH
		goto at
	}
	j = Y
	goto f
ap:
	al = 2
	goto aq
I:
	k = Fn5427(m, K)
	a = m.M
	l = Fn1785(m, ap)
	a = m.M
	if k == 0 {
		goto r
	}
	if l == 0 {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = Fn548(m, k, cf)
	a = m.M
	if aq != 0 {
		goto au
	}
	a2 = 0
	ar = a2
	as = a2
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto t
	}
	Fn2323(m, k)
	a = m.M
t:
	B = as
	C = ar
av:
	if l == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto k
	}
	Fn2323(m, l)
	a = m.M
k:
	if C == 0 {
		d = B
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		d = B
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		d = B
		goto g
	}
	Fn2323(m, C)
	a = m.M
	d = B
	goto g
r:
	A = 0
	if k == A {
		B = A
		C = A
		goto av
	}
	ar = A
	as = A
	goto s
au:
	cg = Fn547(m, aq, l)
	a = m.M
	ar = aq
	as = cg
	goto s
K:
	a9 = 0
	goto L
M:
	n = Fn5427(m, L)
	a = m.M
	o = Fn1785(m, ao)
	a = m.M
	if n == 0 {
		goto u
	}
	if o == 0 {
		goto u
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = Fn548(m, n, ci)
	a = m.M
	if au != 0 {
		goto aw
	}
	bd = 0
	av = bd
	aw = bd
v:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto w
	}
	Fn2323(m, n)
	a = m.M
w:
	E = aw
	F = av
ax:
	if o == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto l
	}
	Fn2323(m, o)
	a = m.M
l:
	if F == 0 {
		e = E
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		e = E
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		e = E
		goto h
	}
	Fn2323(m, F)
	a = m.M
	e = E
	goto h
u:
	D = 0
	if n == D {
		E = D
		F = D
		goto ax
	}
	av = D
	aw = D
	goto v
aw:
	cj = Fn547(m, au, o)
	a = m.M
	av = au
	aw = cj
	goto v
O:
	bk = 0
	goto P
Q:
	p = Fn5427(m, N)
	a = m.M
	q = Fn1785(m, an)
	a = m.M
	if p == 0 {
		goto x
	}
	if q == 0 {
		goto x
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = Fn548(m, p, cl)
	a = m.M
	if ay != 0 {
		goto ay
	}
	bo = 0
	az = bo
	aA = bo
y:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto z
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto z
	}
	Fn2323(m, p)
	a = m.M
z:
	H = aA
	I = az
az:
	if q == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto m
	}
	Fn2323(m, q)
	a = m.M
m:
	if I == 0 {
		f = H
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bt {
		f = H
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bu
	if bu != 0 {
		f = H
		goto i
	}
	Fn2323(m, I)
	a = m.M
	f = H
	goto i
x:
	G = 0
	if p == G {
		H = G
		I = G
		goto az
	}
	az = G
	aA = G
	goto y
ay:
	cm = Fn547(m, ay, q)
	a = m.M
	az = ay
	aA = cm
	goto y
S:
	bv = 0
	goto T
U:
	if 1073741823 < uint64(u) {
		goto aA
	}
	cp = 0
	Z = *(*int32)(unsafe.Add(a, _consts[16]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[28])))
	if aa == cp {
		goto aB
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[28]))) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[29]))) = cr + -1
	Fn2386(m, aa)
	a = m.M
	ab = aa
aC:
	*(*int32)(unsafe.Add(a, uint32(ab+12))) = base.I32_wrap_i64(u)
	bz = 8
	*(*int32)(unsafe.Add(a, uint32(ab+bz))) = bz
	r = ab
	goto j
aA:
	if uint64(u) < 1152921504606846976 {
		goto aD
	}
	bA = 3
aE:
	aC = Fn1781(m, bA)
	a = m.M
	if aC != 0 {
		goto aF
	}
	r = 0
	goto j
aB:
	J = Fn2589(m, 16)
	a = m.M
	if J == 0 {
		cs = Fn4493(m)
		a = m.M
		r = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 19610276
	by = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741823 < by {
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = by + 1
aG:
	Fn2386(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J+8))) = 1
	ab = J
	goto aC
aF:
	aH = u
	aD = aC + 12
aH:
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.I32_wrap_i64(aH) & 1073741823
	bI = int64(uint64(aH) >> 30)
	if bI != 0 {
		aH = bI
		aD = aD + 4
		goto aH
	}
	r = aC
	goto j
aD:
	bA = 2
	goto aE
}
func Fn7496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aB, b, aC, D, Q, R, S, aD, aE, aF, c, E, T, t, U int32
	var V, aG, F, W, aH, X, aI, Y, G, H, I, aJ, Z, aK, J, g int32
	var f, o, i, aa, K, ab, L, aL, u, v, e, p, d, aM, ac, ad int32
	var q, aN, ae, w, r, N, af, x, ag, ah, ai, aj, O, P, aO, ak int32
	var j, al, aP, am, aQ, aR, an, ao, ap, y, z, aq, ar, as, at, aS int32
	var h, aT, aU, aV, aW, n, aX, aY, aZ, a0, au, a1, a2, a3, a4, a5 int32
	var a6, s, av, aw, k, l, A, ax, ay, B, az, aA int32
	var a7, a8, a9, ba, bb, bc, bd int64
	C = 0
	aB = m.G0
	b = aB - 80
	m.G0 = b
	aC = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	a7 = *(*int64)(unsafe.Add(a, _consts[171]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	ba = *(*int64)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, _consts[176]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	if l1 == C {
		goto j
	}
	if l2 != 1 {
		goto j
	}
	if l3 == 0 {
		S = l1
		goto k
	}
j:
	D = 0
	Q = 1
	R = Fn4625(m, l1, l2, D, l3, 19893480, Q, Q, D, D, b+72)
	a = m.M
	if R != 0 {
		S = R
		goto k
	}
	k = 0
	l = C
a:
	Fn2582(m, k)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto c
	}
	Fn2323(m, A)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aA
	if aA != 0 {
		goto d
	}
	Fn2323(m, B)
	a = m.M
d:
	m.G0 = b + 80
	return l
k:
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	aE = Fn7433(m, aD, b+8)
	a = m.M
	if aE == 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(b)+36))
		k = aF
		l = C
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T = b + 76
	if -1 < E {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == 0 {
		as = t
		goto l
	}
	U = 0
	if t != 47 {
		J = t
		g = U
		f = c
		o = U
		i = c
		goto m
	}
	V = 0
	aG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aG == 47 {
		X = V
		goto n
	}
	G = 1
	H = V
o:
	I = c + G<<2
	aJ = *(*int32)(unsafe.Add(a, uint32(I)))
	Z = I + -4
	aK = *(*int32)(unsafe.Add(a, uint32(Z)))
	J = aJ
	g = H
	f = Z
	o = aK
	i = I
m:
	if J == 46 {
		goto v
	}
	u = i
	v = o
e:
	e = u
	p = v
	d = i
b:
	if g == 0 {
		goto w
	}
	if e == g {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	r = aM
x:
	if p != 47 {
		goto y
	}
	switch r + -46 {
	case 0:
		goto z
	case 1:
		y = r
		z = d
		goto f
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	y = r
	z = d + 4
f:
	e = e + 4
	p = y
	d = z
	goto b
q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at != 0 {
		goto A
	}
	h = 19725508
B:
	if h != 0 {
		goto C
	}
	k = c
	l = 0
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(T))) = as
	goto q
n:
	aI = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aI == 47 {
		goto D
	}
	Y = 2
E:
	G = Y
	H = X
	goto o
u:
	if E == 0 {
		*(*int32)(unsafe.Add(a, uint32(T))) = 0
		goto q
	}
	F = c + E<<2
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != 47 {
		J = W
		g = F
		f = c
		o = 0
		i = c
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aH == 47 {
		X = F
		goto n
	}
	G = 1
	H = F
	goto o
D:
	Y = 1
	goto E
v:
	aa = i + 4
	K = *(*int32)(unsafe.Add(a, uint32(aa)))
	if K == 47 {
		goto r
	}
	if g == 0 {
		goto F
	}
	if aa != g {
		u = i
		v = o
		goto e
	}
r:
	ab = i
G:
	L = ab + 4
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	if aL == 47 {
		ab = L
		goto G
	}
	u = L
	v = K
	goto e
F:
	if K != 0 {
		u = i
		v = o
		goto e
	}
	goto r
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	if d == f {
		goto H
	}
	ad = d + -4
	if ad == f {
		w = f
		goto g
	}
	q = ad
I:
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if aN == 47 {
		goto J
	}
	w = q
g:
	as = (w-c)>>2 + 1
	goto l
w:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac != 0 {
		r = ac
		goto x
	}
	goto p
H:
	w = f + -4
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	ae = q + -4
	if ae != f {
		q = ae
		goto I
	}
	w = f
	goto g
h:
	aq = 46
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	ar = 4
	e = e + ar
	p = aq
	d = d + ar
	goto b
z:
	N = 47
	af = e + 4
	x = *(*int32)(unsafe.Add(a, uint32(af)))
	if x == N {
		y = N
		z = d
		goto f
	}
	if g != 0 {
		goto K
	}
	ag = base.B2i32(x == 0)
L:
	if ag != 0 {
		y = N
		z = d
		goto f
	}
	ah = e + 8
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai == 47 {
		goto M
	}
	if x != 46 {
		goto h
	}
	if g != 0 {
		goto N
	}
	aj = base.B2i32(ai == 0)
O:
	if aj != 0 {
		goto s
	}
	goto h
K:
	ag = base.B2i32(af == g)
	goto L
s:
	O = d
P:
	if O != f {
		goto Q
	}
	ak = f
R:
	j = ak
S:
	if j == f {
		goto T
	}
	al = j + -4
	aP = *(*int32)(unsafe.Add(a, uint32(al)))
	if aP != 47 {
		j = al
		goto S
	}
T:
	if d == f {
		goto U
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if am != 46 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aQ != 46 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aR != 47 {
		goto i
	}
U:
	*(*int64)(unsafe.Add(a, uint32(d))) = 197568495662
	an = 8
	e = e + an
	p = 46
	d = d + an
	goto b
M:
	if x != 46 {
		goto h
	}
	goto s
N:
	aj = base.B2i32(ah == g)
	goto O
V:
	ak = P
	goto R
Q:
	P = O + -4
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if aO == 47 {
		O = P
		goto P
	}
	goto V
i:
	ao = 47
	if am == ao {
		goto W
	}
	ap = 0
X:
	e = e + 8
	p = ao
	d = j + ap
	goto b
W:
	ap = 4
	goto X
A:
	aS = Fn3305(m, c, at)
	a = m.M
	h = aS
	goto B
C:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+87))))
	if aV&8 == 0 {
		k = c
		l = h
		goto a
	}
	aW = 0
	n = *(*int32)(unsafe.Add(a, _consts[16]))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114])))
	if aX == aW {
		goto Y
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	a0 = Fn3356(m, h, aY, aZ)
	a = m.M
	s = a0
t:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		k = c
		l = s
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		k = c
		l = s
		goto a
	}
	Fn2323(m, h)
	a = m.M
	k = c
	l = s
	goto a
Y:
	au = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[118])))
	if au != 0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
		a2 = Fn3357(m, h, au, a1)
		a = m.M
		s = a2
		goto t
	}
	a3 = Fn5310(m, n)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+76)))
	a5 = Fn3358(m, a4)
	a = m.M
	a6 = Fn3354(m, h, a5, 0)
	a = m.M
	s = a6
	goto t
}
func Fn7508(m *base.Module) int32 {
	a := m.M
	var az, s, t, aA, aB, F, h, G, H, I, J, K, x, L, aC, N int32
	var aD, d, aE, y, O, j, z, P, Q, aF, i, g, aG, aH, aI, aJ int32
	var aK, k, R, aL, S, p, A, b, T, U, V, e, aM, u, aN, v int32
	var aO, w, aP, B, o, W, X, Y, Z, C, aa, ab, ac, D, ad, ae int32
	var aQ, q, f, aR, aS, aT, aU, aV, l, af, aW, ag, r, E, c, ah int32
	var ai, aj, ak, al, aX, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, n, ay int32
	az = 0
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110])))
	if t == az {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111]))) = aB + -1
	Fn2386(m, t)
	a = m.M
	h = t
q:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[16]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	x = h + -8
	*(*int32)(unsafe.Add(a, uint32(K))) = x
	L = h + -4
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | aC&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = G
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = G
	N = H + 3824
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = x
	d = h
r:
	if d == 0 {
		goto k
	}
	aE = 0
	y = *(*int32)(unsafe.Add(a, _consts[178]))
	if y == aE {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if O == 0 {
		goto g
	}
	j = O
	z = y + 4
s:
	P = 61
	Q = Fn9533(m, j, P)
	a = m.M
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aF == P {
		goto t
	}
	i = 0
u:
	if i == 0 {
		goto f
	}
	g = i - j
	if -1 < g {
		goto v
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aH, 16883995)
	a = m.M
	b = aG
b:
	if b != 0 {
		goto w
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		n = T
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V == 0 {
		goto h
	}
	n = T
a:
	return n
k:
	return 0
p:
	F = Fn4588(m, 19611248)
	a = m.M
	if F != 0 {
		h = F
		goto q
	}
	Fn1928(m, 19614452)
	a = m.M
	d = 0
	goto r
g:
	n = d
	goto a
f:
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if ax != 0 {
		j = ax
		z = z + 4
		goto s
	}
	goto g
t:
	i = Q
	goto u
x:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		goto l
	}
	Fn2323(m, b)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
	goto f
h:
	Fn2323(m, d)
	a = m.M
	goto k
w:
	e = i + 1
	if e&3 == 0 {
		o = e
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aM != 0 {
		goto y
	}
	f = e - e
z:
	if -1 < f {
		goto A
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aS, 16883995)
	a = m.M
	c = aR
d:
	if c != 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		goto m
	}
	Fn2323(m, b)
	a = m.M
m:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		n = aj
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al == 0 {
		goto h
	}
	n = aj
	goto a
v:
	if j == 0 {
		goto C
	}
	if g == 1 {
		aI = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
		b = aI*24 + 19690980
		goto b
	}
C:
	if g == 0 {
		b = 19690960
		goto b
	}
	if !(uint32(g) < 2147483631) {
		aJ = 0
		aK = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, aK, 16905618)
		a = m.M
		b = aJ
		goto b
	}
	k = Fn2589(m, g+17)
	a = m.M
	if k == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19575216
	R = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = R + 1
E:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = g
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(k+g+16))) = uint8(aL)
	p = k
F:
	if j == 0 {
		A = p
		goto i
	}
	if g == 0 {
		A = p
		goto i
	}
	base.MemoryCopy(m, p+16, j, g)
	b = p
	goto b
i:
	b = A
	goto b
D:
	S = Fn4493(m)
	a = m.M
	if S != 0 {
		p = S
		goto F
	}
	A = 0
	goto i
B:
	aX = Fn1998(m, d, b, c, 0, 1)
	a = m.M
	if -1 < aX {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto n
	}
	Fn2323(m, c)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto o
	}
	Fn2323(m, b)
	a = m.M
o:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		n = aq
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		n = aq
		goto a
	}
	goto h
e:
	f = q - e
	goto z
c:
	W = o + -5
	X = o + -4
G:
	Y = 4
	Z = W + Y
	C = X + Y
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	ab = -2139062144
	if (16843008-aa|aa)&ab == ab {
		W = Z
		X = C
		goto G
	}
	ac = Z
	D = C
H:
	ad = 1
	ae = ac + ad
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aQ != 0 {
		ac = ae
		D = D + ad
		goto H
	}
	q = ae
	goto e
y:
	u = i + 2
	if u&3 == 0 {
		o = u
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aN == 0 {
		q = u
		goto e
	}
	ay = 3
	v = i + ay
	if v&ay == 0 {
		o = v
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aO == 0 {
		q = v
		goto e
	}
	w = i + 4
	if w&3 == 0 {
		o = w
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aP == 0 {
		q = w
		goto e
	}
	B = i + 5
	if B&3 != 0 {
		q = B
		goto e
	}
	o = B
	goto c
A:
	if e == 0 {
		goto I
	}
	if f == 1 {
		aT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		c = aT*24 + 19690980
		goto d
	}
I:
	if f == 0 {
		c = 19690960
		goto d
	}
	if !(uint32(f) < 2147483631) {
		aU = 0
		aV = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, aV, 16905618)
		a = m.M
		c = aU
		goto d
	}
	l = Fn2589(m, f+17)
	a = m.M
	if l == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 19575216
	af = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = af + 1
K:
	Fn2386(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(l+8))) = f
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(l+f+16))) = uint8(aW)
	r = l
L:
	if e == 0 {
		E = r
		goto j
	}
	if f == 0 {
		E = r
		goto j
	}
	base.MemoryCopy(m, r+16, e, f)
	c = r
	goto d
j:
	c = E
	goto d
J:
	ag = Fn4493(m)
	a = m.M
	if ag != 0 {
		r = ag
		goto L
	}
	E = 0
	goto j
}
func Fn7590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, d, h, x, i, j, y, z, A, k, B, aa, C, l, n, o int32
	var D, p, q, E, F, G, r, H, ab, I, s, t, J, ac, ad, K int32
	var L, ae, af, N, ag, ah, g, O, P, Q, R, e, u, S, T, U int32
	var V, W, f, v, ai, aj, ak, al, w, am, b, X, Y, c int32
	_ = ak
	Z = m.G0
	d = Z - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h == 19897088 {
		goto g
	}
	x = 19897088
	i = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if i != 0 {
		goto h
	}
	j = h
i:
	if j != x {
		goto j
	}
	n = 1
e:
	if n == 0 {
		goto b
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o == 19897088 {
		goto k
	}
	D = 19897088
	p = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if p != 0 {
		goto l
	}
	q = o
m:
	if q != D {
		goto n
	}
	t = 1
f:
	if t == 0 {
		goto b
	}
k:
	J = 16
	ac = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	K = ac - ad
	L = 12
	ae = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	af = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	N = 20
	ag = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	g = ag - ah
	if uint32(g) < 1000000 {
		e = K
		u = g
		goto o
	}
	O = 1000000
	P = base.I32_div_s(g, O)
	Q = P*-1000000 + g
	R = Q >> 31
	e = P + K + R
	u = R&O + Q
o:
	S = af - ae
	if uint32(e) < 86400 {
		f = S
		v = e
		goto p
	}
	T = 86400
	U = base.I32_div_s(e, T)
	V = U*-86400 + e
	W = V >> 31
	f = U + S + W
	v = W&T + V
p:
	if uint32(f+999999999) < 1999999999 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 999999999
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[12]))
	ak = Fn4454(m, aj, 16935353, d)
	a = m.M
	c = ai
a:
	m.G0 = d + 16
	return c
b:
	X = 19620436
	Y = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < Y {
		c = X
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = Y + 1
	c = X
	goto a
c:
	n = l
	goto e
h:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if A < 1 {
		l = z
		goto c
	}
	k = i + 16
	B = A
r:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if aa == x {
		goto s
	}
	C = B + -1
	if C == 0 {
		l = z
		goto c
	}
	k = k + 4
	B = C
	goto r
t:
	l = 0
	goto c
j:
	y = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if y != 0 {
		j = y
		goto i
	}
	goto t
s:
	n = 1
	goto e
d:
	t = s
	goto f
l:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if G < 1 {
		s = F
		goto d
	}
	r = p + 16
	H = G
u:
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if ab == D {
		goto v
	}
	I = H + -1
	if I == 0 {
		s = F
		goto d
	}
	r = r + 4
	H = I
	goto u
w:
	s = 0
	goto d
n:
	E = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if E != 0 {
		q = E
		goto m
	}
	goto w
v:
	t = 1
	goto f
q:
	if f|u|v != 0 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, _consts[179]))
	if al == 19897088 {
		c = 19897396
		goto a
	}
x:
	w = 0
	am = *(*int32)(unsafe.Add(a, _consts[180]))
	b = m.T0[am].(func(*base.Module, int32, int32) int32)(m, 19897088, w)
	a = m.M
	if b == w {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u
	*(*int32)(unsafe.Add(a, uint32(b+16))) = v
	*(*int32)(unsafe.Add(a, uint32(b+12))) = f
	*(*int32)(unsafe.Add(a, uint32(b+8))) = -1
	if b != 19620436 {
		c = b
		goto a
	}
	goto b
	goto b
}
func Fn7607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, d, h, x, i, j, y, z, A, k, B, aa, C, l, n, o int32
	var D, p, q, E, F, G, r, H, ab, I, s, t, J, ac, ad, K int32
	var L, ae, af, N, ag, ah, g, O, P, Q, R, e, u, S, T, U int32
	var V, W, f, v, ai, aj, ak, al, w, am, b, X, Y, c int32
	_ = ak
	Z = m.G0
	d = Z - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h == 19897088 {
		goto g
	}
	x = 19897088
	i = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if i != 0 {
		goto h
	}
	j = h
i:
	if j != x {
		goto j
	}
	n = 1
e:
	if n == 0 {
		goto b
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o == 19897088 {
		goto k
	}
	D = 19897088
	p = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if p != 0 {
		goto l
	}
	q = o
m:
	if q != D {
		goto n
	}
	t = 1
f:
	if t == 0 {
		goto b
	}
k:
	J = 16
	ac = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	K = ac + ad
	L = 12
	ae = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	af = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	N = 20
	ag = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	g = ag + ah
	if uint32(g) < 1000000 {
		e = K
		u = g
		goto o
	}
	O = 1000000
	P = base.I32_div_s(g, O)
	Q = P*-1000000 + g
	R = Q >> 31
	e = P + K + R
	u = R&O + Q
o:
	S = af + ae
	if uint32(e) < 86400 {
		f = S
		v = e
		goto p
	}
	T = 86400
	U = base.I32_div_s(e, T)
	V = U*-86400 + e
	W = V >> 31
	f = U + S + W
	v = W&T + V
p:
	if uint32(f+999999999) < 1999999999 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 999999999
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[12]))
	ak = Fn4454(m, aj, 16935353, d)
	a = m.M
	c = ai
a:
	m.G0 = d + 16
	return c
b:
	X = 19620436
	Y = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < Y {
		c = X
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = Y + 1
	c = X
	goto a
c:
	n = l
	goto e
h:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if A < 1 {
		l = z
		goto c
	}
	k = i + 16
	B = A
r:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if aa == x {
		goto s
	}
	C = B + -1
	if C == 0 {
		l = z
		goto c
	}
	k = k + 4
	B = C
	goto r
t:
	l = 0
	goto c
j:
	y = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if y != 0 {
		j = y
		goto i
	}
	goto t
s:
	n = 1
	goto e
d:
	t = s
	goto f
l:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if G < 1 {
		s = F
		goto d
	}
	r = p + 16
	H = G
u:
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if ab == D {
		goto v
	}
	I = H + -1
	if I == 0 {
		s = F
		goto d
	}
	r = r + 4
	H = I
	goto u
w:
	s = 0
	goto d
n:
	E = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if E != 0 {
		q = E
		goto m
	}
	goto w
v:
	t = 1
	goto f
q:
	if f|u|v != 0 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, _consts[179]))
	if al == 19897088 {
		c = 19897396
		goto a
	}
x:
	w = 0
	am = *(*int32)(unsafe.Add(a, _consts[180]))
	b = m.T0[am].(func(*base.Module, int32, int32) int32)(m, 19897088, w)
	a = m.M
	if b == w {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u
	*(*int32)(unsafe.Add(a, uint32(b+16))) = v
	*(*int32)(unsafe.Add(a, uint32(b+12))) = f
	*(*int32)(unsafe.Add(a, uint32(b+8))) = -1
	if b != 19620436 {
		c = b
		goto a
	}
	goto b
	goto b
}
func Fn7608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, E, k, l, F, G, H, n, I, ah, J, o, p, h, ai, q int32
	var d, e, K, L, r, N, O, P, s, t, Q, R, S, u, T, aj int32
	var U, v, w, ak, i, al, x, f, g, V, W, y, X, Y, Z, z int32
	var A, aa, ab, ac, B, ad, am, ae, C, D, an, b, af, ag, c int32
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 19897088 {
		goto l
	}
	E = 19897088
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto m
	}
	l = j
n:
	if l != E {
		goto o
	}
	p = 1
f:
	if p == 0 {
		goto p
	}
l:
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if ai&1 == 0 {
		goto q
	}
	q = 0
	d = Fn7609(m, l0)
	a = m.M
	if d == q {
		c = q
		goto b
	}
	e = Fn548(m, l1, d)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto g
	}
	Fn2323(m, d)
	a = m.M
g:
	if e == 0 {
		c = q
		goto b
	}
	r = Fn7606(m, e, 19897088)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		b = r
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		b = r
		goto a
	}
	Fn2323(m, e)
	a = m.M
	b = r
a:
	if b != 19620436 {
		c = b
		goto b
	}
h:
	af = 19620436
	ag = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < ag {
		c = af
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = ag + 1
	c = af
b:
	return c
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if al&1 == 0 {
		goto r
	}
	x = 0
	f = Fn7609(m, l1)
	a = m.M
	if f == x {
		c = x
		goto b
	}
	g = Fn548(m, l0, f)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto i
	}
	Fn2323(m, f)
	a = m.M
i:
	if g == 0 {
		c = x
		goto b
	}
	y = Fn7606(m, g, 19897088)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		b = y
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		b = y
		goto a
	}
	Fn2323(m, g)
	a = m.M
	b = y
	goto a
c:
	p = o
	goto f
m:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if H < 1 {
		o = G
		goto c
	}
	n = k + 16
	I = H
s:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if ah == E {
		goto t
	}
	J = I + -1
	if J == 0 {
		o = G
		goto c
	}
	n = n + 4
	I = J
	goto s
u:
	o = 0
	goto c
o:
	F = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if F != 0 {
		l = F
		goto n
	}
	goto u
t:
	p = 1
	goto f
q:
	if h == 19603868 {
		goto v
	}
	P = 19603868
	s = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if s != 0 {
		goto w
	}
	t = h
x:
	if t != P {
		goto y
	}
	w = 1
j:
	if w == 0 {
		goto h
	}
v:
	ak = Fn7610(m, l0, l1, 0)
	a = m.M
	b = ak
	goto a
d:
	w = v
	goto j
w:
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if S < 1 {
		v = R
		goto d
	}
	u = s + 16
	T = S
z:
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if aj == P {
		goto A
	}
	U = T + -1
	if U == 0 {
		v = R
		goto d
	}
	u = u + 4
	T = U
	goto z
B:
	v = 0
	goto d
y:
	Q = *(*int32)(unsafe.Add(a, uint32(t+128)))
	if Q != 0 {
		t = Q
		goto x
	}
	goto B
A:
	w = 1
	goto j
r:
	if i == 19603868 {
		goto C
	}
	Z = 19603868
	z = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if z != 0 {
		goto D
	}
	A = i
E:
	if A != Z {
		goto F
	}
	D = 1
k:
	if D == 0 {
		goto h
	}
C:
	an = Fn7610(m, l1, l0, 0)
	a = m.M
	b = an
	goto a
e:
	D = C
	goto k
D:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if ac < 1 {
		C = ab
		goto e
	}
	B = z + 16
	ad = ac
G:
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	if am == Z {
		goto H
	}
	ae = ad + -1
	if ae == 0 {
		C = ab
		goto e
	}
	B = B + 4
	ad = ae
	goto G
I:
	C = 0
	goto e
F:
	aa = *(*int32)(unsafe.Add(a, uint32(A+128)))
	if aa != 0 {
		A = aa
		goto E
	}
	goto I
H:
	D = 1
	goto k
}
func Fn7634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, J, b, K, t, u, v, d, w, x, k, y, z, A, l, B int32
	var C, D, e, E, f, n, L, o, p, N, F, O, P, q, G, H int32
	var g, h, i, Q, c, R, S, I, r, T, U, j int32
	s = 0
	J = m.G0
	b = J - 16
	m.G0 = b
	if s < l1 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, K, 16983522)
	a = m.M
	j = s
a:
	m.G0 = b + 16
	return j
d:
	t = l1 + -1
	u = 146097
	v = base.I32_div_u_s(t, u)
	d = t - v*u
	w = 36524
	x = base.I32_div_u_s(d, w)
	k = d - x*w
	y = 65535
	z = 1461
	A = base.I32_div_u_s(k&y, z)
	l = k - A*z
	B = l & y
	C = base.I32_div_u_s(B, int32(365))
	D = C + (A<<2 + (x*100 + v*400))
	e = D + 1
	if d == 146096 {
		goto e
	}
	if B != 1460 {
		goto f
	}
e:
	g = 31
	h = D + 0
	i = 12
g:
	if l0 != 19897952 {
		goto h
	}
	Q = Fn7579(m, h, i, g, 19897952)
	a = m.M
	j = Q
	goto a
f:
	E = 65535
	f = (l - C*365) & E
	n = int32(uint32(f+50) >> 5)
	L = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[181])))
	o = L + base.B2i32(45 < uint32(f))&base.B2i32(1094 < uint32(l&E))&(base.B2i32(uint32(k) < 35064)|base.B2i32(109571 < uint32(d)))
	if o <= f {
		G = o
		H = n
		goto i
	}
	p = n + -1
	if p != 2 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	N = base.I32_rem_u_s(e, int32(400))
	F = 29
	O = base.I32_rem_u_s(e, int32(100))
	if O != 0 {
		q = F
		goto c
	}
	if N == 0 {
		q = F
		goto c
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[182])))
	q = P
c:
	G = o - q
	H = p
i:
	g = f - G + 1
	h = e
	i = H
	goto g
h:
	if l0 == 19900044 {
		c = 0
		R = Fn7580(m, h, i, g, c, c, c, c, 19619644, c, 19900044)
		a = m.M
		j = R
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	S = m.G0
	I = 16
	r = S - I
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	U = Fn910(m, T, l0, 16873617, b)
	a = m.M
	m.G0 = r + I
	j = U
	goto a
}
func Fn7636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, Y, u, Z, v, aa, w, x, ab, y, z, ac, A, d, l, f int32
	var ad, e, B, C, D, ae, E, af, F, n, ag, h, ah, G, ai, H int32
	var aj, I, J, o, ak, K, al, L, i, am, p, N, an, O, q, r int32
	var P, j, Q, R, ao, ap, aq, S, ar, as, s, t, T, at, au, U int32
	var V, W, k, g, X, b int32
	_ = ad
	c = -1
	Y = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	u = Y + -48
	if 9 < uint32(u) {
		b = c
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = Z*10 + u
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l0+1))))
	w = aa + -48
	if 9 < uint32(w) {
		b = c
		goto a
	}
	x = v*10 + w
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	ab = int32(*(*int8)(unsafe.Add(a, uint32(l0+2))))
	y = ab + -48
	if 9 < uint32(y) {
		b = c
		goto a
	}
	z = x*10 + y
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l0+3))))
	A = ac + -48
	if 9 < uint32(A) {
		b = c
		goto a
	}
	d = z*10 + A
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	l = l0 + 4
	if l == 0 {
		b = c
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ad = base.B2i32(f == 45)
	if f == 45 {
		goto f
	}
	e = l
g:
	if f == 45 {
		goto h
	}
	B = 4
i:
	C = int32(*(*int8)(unsafe.Add(a, uint32(l0+B))))
	if C == 87 {
		goto j
	}
	D = C + -48
	if 10 <= uint32(D) {
		b = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	E = ae*10 + D
	*(*int32)(unsafe.Add(a, uint32(l3))) = E
	af = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	F = af + -48
	if 9 < uint32(F) {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = E*10 + F
	n = e + 2
	if n == 0 {
		b = c
		goto a
	}
	if f != 45 {
		h = n
		goto k
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ag != 45 {
		goto e
	}
	h = l0 + 8
k:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	G = ah + -48
	if 9 < uint32(G) {
		b = c
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l4)))
	H = ai*10 + G
	*(*int32)(unsafe.Add(a, uint32(l4))) = H
	aj = int32(*(*int8)(unsafe.Add(a, uint32(h+1))))
	I = aj + -48
	if 9 < uint32(I) {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = H*10 + I
	if h == -2 {
		goto l
	}
	J = 0
m:
	return J
a:
	return b
f:
	e = l0 + 5
	goto g
e:
	b = -2
	goto a
j:
	o = -3
	ak = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	K = ak + -48
	if 9 < uint32(K) {
		b = o
		goto a
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	L = al + -48
	if 9 < uint32(L) {
		b = o
		goto a
	}
	i = e + 3
	if i == 0 {
		b = o
		goto a
	}
	if uint32(l1) <= uint32(i-l0) {
		q = 1
		goto n
	}
	if f != 45 {
		p = i
		goto o
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if am != 45 {
		goto e
	}
	p = l0 + 9
o:
	N = -4
	an = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	O = an + -48
	if 9 < uint32(O) {
		b = N
		goto a
	}
	if p+1 == 0 {
		b = N
		goto a
	}
	q = O
n:
	r = L + K*10
	if 4294957297 <= uint32(d+-10000) {
		goto p
	}
	g = -4
d:
	if g != 0 {
		goto q
	}
	X = 0
r:
	return X
h:
	B = 5
	goto i
l:
	J = -1
	goto m
p:
	P = -53
	if uint32(P) < uint32(r+P) {
		goto b
	}
	if r == 53 {
		goto s
	}
	g = -2
	goto d
c:
	g = k
	goto d
b:
	if 4294967289 <= uint32(q+-8) {
		goto t
	}
	g = -3
	goto d
s:
	j = -2
	Q = d + -1
	R = Q & 65535
	ao = base.I32_div_u_s(R, int32(100))
	ap = base.I32_div_u_s(R, int32(400))
	aq = base.I32_rem_s(d*365+int32(uint32(Q)>>2)-ao+ap+-358, int32(7))
	switch aq + j {
	case 0:
	case 1:
		goto b
	default:
		k = j
		goto c
	}
	if d&3 != 0 {
		k = j
		goto c
	}
	S = d & 65535
	ar = base.I32_rem_u_s(S, int32(400))
	as = base.I32_rem_u_s(S, int32(100))
	if as != 0 {
		goto b
	}
	if ar != 0 {
		k = j
		goto c
	}
	goto b
t:
	s = 7
	t = d + -1
	T = t & 65535
	at = base.I32_div_u_s(T, int32(100))
	au = base.I32_div_u_s(T, int32(400))
	U = int32(uint32(t)>>2) + t*365 - at + au
	V = base.I32_rem_s(U+s, s)
	if 3 < V {
		goto u
	}
	W = 1
v:
	Fn7598(m, r*s+q+(U-V+W)+-8, l2, l3, l4)
	a = m.M
	k = 0
	goto c
u:
	W = 8
	goto v
q:
	X = g + -3
	goto r
}
func Fn7671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var bp, d, h, v, X, F, e, A, bq, G, br, Y, i, Z, bs, aa int32
	var ab, ac, bt, ad, H, bu, ae, B, w, af, r, bv, ag, bw, ah, s int32
	var bx, ai, by, aj, bz, ak, al, I, am, J, f, j, bA, an, bB, ao int32
	var ap, bC, aq, bD, ar, as, bE, at, bF, au, av, bG, aw, bH, ax, ay int32
	var bI, az, bJ, aA, aB, bK, aC, bL, k, aD, bM, aE, aF, bN, aG, K int32
	var aH, x, b, aI, aJ, aK, aL, bO, aM, q, L, N, C, D, bP, O int32
	var bQ, aN, l, aO, bR, aP, aQ, aR, bS, aS, P, bT, aT, E, y, aU int32
	var t, bU, aV, bV, aW, u, bW, aX, bX, aY, bY, aZ, a0, Q, a1, R int32
	var g, n, bZ, a2, b0, a3, a4, b1, a5, b2, a6, a7, b3, a8, b4, a9 int32
	var ba, b5, bb, b6, bc, bd, b7, be, b8, bf, bg, b9, bh, ca, o, bi int32
	var cb, bj, bk, cc, bl, S, bm, z, c, T, cd, ce, U, cf, cg, V int32
	var ch, ci, bn, cj, ck, W, cl, bo, p int32
	_, _, _, _, _, _, _, _ = bv, bw, bU, bV, ce, cg, ci, ck
	bp = m.G0
	d = bp - 64
	m.G0 = d
	h = l0 + l1
	v = l0
q:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch X + -43 {
	case 0, 2:
		e = v
		goto h
	case 1:
		goto r
	default:
	}
	if X == 90 {
		e = v
		goto h
	}
r:
	F = v + 1
	if uint32(F) < uint32(h) {
		v = F
		goto q
	}
	e = F
h:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = A
	*(*int32)(unsafe.Add(a, uint32(l4))) = A
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	bq = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	G = bq + -48
	if uint32(G) <= 9 {
		goto s
	}
	b = -3
a:
	if b < 0 {
		p = b
		goto c
	}
	if e != h {
		goto t
	}
	if b == 1 {
		goto u
	}
	aI = 0
v:
	p = aI
c:
	m.G0 = d + 64
	return p
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	br = int32(*(*int8)(unsafe.Add(a, uint32(l0+1))))
	Y = br + -48
	if !(uint32(Y) <= 9) {
		b = -3
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = G*10 + Y
	if l0 == -2 {
		b = -3
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	if i&253 == 44 {
		b = -3
		goto a
	}
	Z = l0 + 3
	if uint32(Z) < uint32(e) {
		goto w
	}
	J = i
i:
	b = base.B2i32(J != 0)
	goto a
d:
	b = x
	goto a
j:
	j = e - f
	if e == f {
		goto x
	}
	bA = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	an = bA + -48
	if uint32(an) <= 9 {
		goto y
	}
	b = -3
	goto a
z:
	if uint32(I) < uint32(e) {
		f = I
		goto j
	}
	b = -3
	goto a
w:
	if i != 58 {
		aa = i
		ab = 2
		goto A
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aa = bs
	ab = 3
A:
	ac = base.I32_extend8_s(aa) + -48
	if !(uint32(ac) <= 9) {
		b = -3
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	ad = bt*10 + ac
	*(*int32)(unsafe.Add(a, uint32(l3))) = ad
	H = l0 + ab
	bu = int32(*(*int8)(unsafe.Add(a, uint32(H+1))))
	ae = bu + -48
	if !(uint32(ae) <= 9) {
		b = -3
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ad*10 + ae
	B = H + 2
	if B == 0 {
		b = -3
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if w&253 == 44 {
		b = -3
		goto a
	}
	af = H + 3
	if uint32(e) <= uint32(af) {
		J = w
		goto i
	}
	r = 58
	bv = base.B2i32(i == r)
	ag = -4
	bw = base.B2i32(w == r)
	if w == r {
		goto B
	}
	if i == r {
		x = ag
		goto d
	}
B:
	if i == r {
		goto C
	}
	ah = B
D:
	if w == r {
		goto E
	}
	s = B
F:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	ai = bx + -48
	if !(uint32(ai) <= 9) {
		b = -3
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l4)))
	aj = by*10 + ai
	*(*int32)(unsafe.Add(a, uint32(l4))) = aj
	bz = int32(*(*int8)(unsafe.Add(a, uint32(s+1))))
	ak = bz + -48
	if uint32(ak) <= 9 {
		goto G
	}
	b = -3
	goto a
C:
	ah = af
	goto D
E:
	s = ah
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aj*10 + ak
	al = s + 2
	if al == 0 {
		b = -3
		goto a
	}
	I = s + 3
	am = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	if am&253 == 44 {
		goto z
	}
	if uint32(e) <= uint32(I) {
		J = am
		goto i
	}
	if i == 58 {
		x = ag
		goto d
	}
	f = al
	goto j
k:
	K = aG
H:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if 4294967285 < uint32(aH+-58) {
		K = K + 1
		goto H
	}
	x = base.B2i32(aH != 0)
	goto d
l:
	bM = *(*int32)(unsafe.Add(a, uint32(l5)))
	aE = 6
	if uint32(j) < uint32(aE) {
		goto I
	}
	aF = aE
J:
	bN = *(*int32)(unsafe.Add(a, uint32(aF<<2)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bM * bN
	aG = aD
	goto k
x:
	if f == 0 {
		x = -3
		goto d
	}
	aD = f
	goto l
y:
	bB = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bB*10 + an
	ao = 1
	ap = f + ao
	if j != ao {
		goto K
	}
	k = ap
e:
	if k == 0 {
		x = -3
		goto d
	}
	if 5 < uint32(j) {
		aG = k
		goto k
	}
	aD = k
	goto l
K:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	aq = bC + -48
	if !(uint32(aq) <= 9) {
		b = -3
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bD*10 + aq
	ar = 2
	as = f + ar
	if j == ar {
		k = as
		goto e
	}
	bE = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	at = bE + -48
	if !(uint32(at) <= 9) {
		b = -3
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bF*10 + at
	au = 3
	av = f + au
	if j == au {
		k = av
		goto e
	}
	bG = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	aw = bG + -48
	if !(uint32(aw) <= 9) {
		b = -3
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bH*10 + aw
	ax = 4
	ay = f + ax
	if j == ax {
		k = ay
		goto e
	}
	bI = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	az = bI + -48
	if !(uint32(az) <= 9) {
		b = -3
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bJ*10 + az
	aA = 5
	aB = f + aA
	if j == aA {
		k = aB
		goto e
	}
	bK = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	aC = bK + -48
	if !(uint32(aC) <= 9) {
		b = -3
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bL*10 + aC
	k = f + 6
	goto e
I:
	aF = j
	goto J
t:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aJ != 90 {
		goto L
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = aK
	*(*int32)(unsafe.Add(a, uint32(l7))) = aK
	aL = 1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e+aL))))
	if bO != 0 {
		goto M
	}
	aM = aL
N:
	p = aM
	goto c
u:
	aI = -5
	goto v
L:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = q
	L = e + 1
	N = d + 60
	C = d + 56
	D = d + 52
	*(*int32)(unsafe.Add(a, uint32(l7))) = q
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	*(*int32)(unsafe.Add(a, uint32(C))) = q
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	bP = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	O = bP + -48
	if uint32(O) <= 9 {
		goto O
	}
	c = -3
b:
	T = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(T) < 24 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	cd = *(*int32)(unsafe.Add(a, _consts[5]))
	ce = Fn4454(m, cd, 16873966, d)
	a = m.M
	p = -6
	goto c
M:
	aM = -5
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	aN = bQ + -48
	if !(uint32(aN) <= 9) {
		c = -3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O*10 + aN
	if L == -2 {
		c = -3
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	if l&253 == 44 {
		c = -3
		goto b
	}
	aO = e + 4
	if uint32(aO) < uint32(h) {
		goto Q
	}
	R = l
m:
	c = base.B2i32(R != 0)
	goto b
f:
	c = z
	goto b
n:
	n = h - g
	if h == g {
		goto R
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	a2 = bZ + -48
	if uint32(a2) <= 9 {
		goto S
	}
	c = -3
	goto b
T:
	if uint32(Q) < uint32(h) {
		g = Q
		goto n
	}
	c = -3
	goto b
Q:
	if l != 58 {
		aP = l
		aQ = 2
		goto U
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aP = bR
	aQ = 3
U:
	aR = base.I32_extend8_s(aP) + -48
	if !(uint32(aR) <= 9) {
		c = -3
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(C)))
	aS = bS*10 + aR
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	P = L + aQ
	bT = int32(*(*int8)(unsafe.Add(a, uint32(P+1))))
	aT = bT + -48
	if !(uint32(aT) <= 9) {
		c = -3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aS*10 + aT
	E = P + 2
	if E == 0 {
		c = -3
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if y&253 == 44 {
		c = -3
		goto b
	}
	aU = P + 3
	if uint32(h) <= uint32(aU) {
		R = y
		goto m
	}
	t = 58
	bU = base.B2i32(l == t)
	aV = -4
	bV = base.B2i32(y == t)
	if y == t {
		goto V
	}
	if l == t {
		z = aV
		goto f
	}
V:
	if l == t {
		goto W
	}
	aW = E
X:
	if y == t {
		goto Y
	}
	u = E
Z:
	bW = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	aX = bW + -48
	if !(uint32(aX) <= 9) {
		c = -3
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(D)))
	aY = bX*10 + aX
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	bY = int32(*(*int8)(unsafe.Add(a, uint32(u+1))))
	aZ = bY + -48
	if uint32(aZ) <= 9 {
		goto aa
	}
	c = -3
	goto b
W:
	aW = aU
	goto X
Y:
	u = aW
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(D))) = aY*10 + aZ
	a0 = u + 2
	if a0 == 0 {
		c = -3
		goto b
	}
	Q = u + 3
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	if a1&253 == 44 {
		goto T
	}
	if uint32(h) <= uint32(Q) {
		R = a1
		goto m
	}
	if l == 58 {
		z = aV
		goto f
	}
	g = a0
	goto n
o:
	S = bl
ab:
	bm = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if 4294967285 < uint32(bm+-58) {
		S = S + 1
		goto ab
	}
	z = base.B2i32(bm != 0)
	goto f
p:
	cb = *(*int32)(unsafe.Add(a, uint32(l7)))
	bj = 6
	if uint32(n) < uint32(bj) {
		goto ac
	}
	bk = bj
ad:
	cc = *(*int32)(unsafe.Add(a, uint32(bk<<2)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(l7))) = cb * cc
	bl = bi
	goto o
R:
	if g == 0 {
		z = -3
		goto f
	}
	bi = g
	goto p
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = b0*10 + a2
	a3 = 1
	a4 = g + a3
	if n != a3 {
		goto ae
	}
	o = a4
g:
	if o == 0 {
		z = -3
		goto f
	}
	if 5 < uint32(n) {
		bl = o
		goto o
	}
	bi = o
	goto p
ae:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	a5 = b1 + -48
	if !(uint32(a5) <= 9) {
		c = -3
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = b2*10 + a5
	a6 = 2
	a7 = g + a6
	if n == a6 {
		o = a7
		goto g
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	a8 = b3 + -48
	if !(uint32(a8) <= 9) {
		c = -3
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = b4*10 + a8
	a9 = 3
	ba = g + a9
	if n == a9 {
		o = ba
		goto g
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(ba))))
	bb = b5 + -48
	if !(uint32(bb) <= 9) {
		c = -3
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = b6*10 + bb
	bc = 4
	bd = g + bc
	if n == bc {
		o = bd
		goto g
	}
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	be = b7 + -48
	if !(uint32(be) <= 9) {
		c = -3
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = b8*10 + be
	bf = 5
	bg = g + bf
	if n == bf {
		o = bg
		goto g
	}
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	bh = b9 + -48
	if !(uint32(bh) <= 9) {
		c = -3
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = ca*10 + bh
	o = g + 6
	goto g
ac:
	bk = n
	goto ad
P:
	U = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if !(uint32(U) < 60) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
		cf = *(*int32)(unsafe.Add(a, _consts[5]))
		cg = Fn4454(m, cf, 16873902, d+16)
		a = m.M
		p = -6
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if !(uint32(V) < 60) {
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = V
		ch = *(*int32)(unsafe.Add(a, _consts[5]))
		ci = Fn4454(m, ch, 16873934, d+32)
		a = m.M
		p = -6
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l7)))
	if !(uint32(bn) < 1000000) {
		*(*int32)(unsafe.Add(a, uint32(d)+48)) = bn
		cj = *(*int32)(unsafe.Add(a, _consts[5]))
		ck = Fn4454(m, cj, 16873861, d+48)
		a = m.M
		p = -6
		goto c
	}
	if aJ == 45 {
		goto af
	}
	W = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(l6))) = (U*60 + T*3600 + V) * W
	cl = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = cl * W
	if c != 0 {
		goto ah
	}
	bo = 1
ai:
	p = bo
	goto c
af:
	W = -1
	goto ag
ah:
	bo = -5
	goto ai
}
func Fn7779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, X, b, Y, w, Z, aa, h, ab, ac, c, ad, k, ae, l, af int32
	var x, n, ag, q, g, y, z, A, B, r, C, D, E, s, F, G int32
	var ah, i, H, ai, aj, ak, e, al, am, an, I, ao, t, J, ap, K int32
	var aq, L, N, O, P, ar, Q, R, S, T, U, V, as, W, u, at int32
	var d, o, au, av, aw, p, f, ax int32
	var j int64
	_ = ao
	v = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	if uint32(l2+-1) < 3 {
		goto f
	}
	Y = Fn4626(m, 16911267, l2, 1, 3)
	a = m.M
	if Y == 0 {
		f = v
		goto a
	}
f:
	w = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = Fn524(m, Z, b+8, w)
	a = m.M
	if aa != 0 {
		f = w
		goto a
	}
	if l2 < 2 {
		P = 0
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h != 19619644 {
		goto g
	}
	t = 0
h:
	if l2 == 2 {
		P = t
		goto e
	}
	J = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = Fn2345(m, ap)
	a = m.M
	if K < J {
		f = J
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	if K != 0 {
		goto i
	}
	O = b + 56
j:
	R = O
	S = aq
	T = L
	U = t
k:
	V = Fn3340(m, S, T, U, b+60, R)
	a = m.M
	if V != 0 {
		goto l
	}
	f = 0
a:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ax == 0 {
		goto m
	}
	Fn519(m, b+8)
	a = m.M
m:
	m.G0 = b + 64
	return f
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = b + 56
	S = ar
	T = Q
	U = P
	goto k
g:
	ab = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if ac&16 == 0 {
		goto n
	}
	c = Fn3380(m, h, b+60)
	a = m.M
	if c == 0 {
		goto o
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ad != 0 {
		goto p
	}
	H = c - c
q:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == ai {
		t = c
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aj, 16842662)
	a = m.M
o:
	f = 0
	goto a
n:
	ak = m.G0
	e = ak - 16
	m.G0 = e
	al = *(*int32)(unsafe.Add(a, _consts[13]))
	if h != 19619644 {
		goto r
	}
	I = 16896318
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(e))) = 16911267
	ao = Fn4454(m, al, 16823403, e)
	a = m.M
	m.G0 = e + 16
	f = 0
	goto a
c:
	H = i - c
	goto q
b:
	y = g + -5
	z = g + -4
t:
	A = 4
	B = y + A
	r = z + A
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = r
		goto t
	}
	E = B
	s = r
u:
	F = 1
	G = E + F
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ah != 0 {
		E = G
		s = s + F
		goto u
	}
	i = G
	goto c
p:
	k = c + 1
	if k&3 == 0 {
		g = k
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ae == 0 {
		i = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		g = l
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if af == 0 {
		i = l
		goto c
	}
	x = 3
	n = c + x
	if n&x == 0 {
		g = n
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ag == 0 {
		i = n
		goto c
	}
	q = c + 4
	if q&3 != 0 {
		i = q
		goto c
	}
	g = q
	goto b
r:
	am = *(*int32)(unsafe.Add(a, uint32(h+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	I = an
	goto s
i:
	O = N
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	as = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	W = 16866112
	u = 0
	at = m.G0
	d = at - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	o = Fn5126(m, W, u)
	a = m.M
	if o < u {
		p = u
		goto d
	}
	if o != 0 {
		goto v
	}
	p = 19619644
d:
	m.G0 = d + 16
	f = p
	goto a
v:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
	if o == 1 {
		av = Fn5127(m, d+8, d+4)
		a = m.M
		p = av
		goto d
	}
	aw = Fn5128(m, d+8, d+4, 0, o)
	a = m.M
	p = aw
	goto d
}
func Fn7780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, W, b, X, w, Y, Z, h, aa, ab, c, ac, k, ad, l, ae int32
	var x, n, af, q, g, y, z, A, B, r, C, D, E, s, F, G int32
	var ag, i, H, ah, ai, aj, e, ak, al, am, I, an, t, J, ao, K int32
	var ap, L, N, O, aq, P, Q, R, S, T, U, ar, V, u, as, d int32
	var o, at, au, av, p, f, aw int32
	var j int64
	_ = an
	v = 0
	W = m.G0
	b = W - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	if uint32(l2+-1) < 3 {
		goto f
	}
	X = Fn4626(m, 16911173, l2, 1, 3)
	a = m.M
	if X == 0 {
		f = v
		goto a
	}
f:
	w = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Fn524(m, Y, b+8, w)
	a = m.M
	if Z != 0 {
		f = w
		goto a
	}
	if l2 < 2 {
		O = 0
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h != 19619644 {
		goto g
	}
	t = 0
h:
	if l2 == 2 {
		O = t
		goto e
	}
	J = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = Fn2345(m, ao)
	a = m.M
	if K < J {
		f = J
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	if K != 0 {
		goto i
	}
	N = b + 56
j:
	Q = N
	R = ap
	S = L
	T = t
k:
	U = Fn3340(m, R, S, T, b+60, Q)
	a = m.M
	if U != 0 {
		goto l
	}
	f = 0
a:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aw == 0 {
		goto m
	}
	Fn519(m, b+8)
	a = m.M
m:
	m.G0 = b + 64
	return f
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = b + 56
	R = aq
	S = P
	T = O
	goto k
g:
	aa = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&16 == 0 {
		goto n
	}
	c = Fn3380(m, h, b+60)
	a = m.M
	if c == 0 {
		goto o
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac != 0 {
		goto p
	}
	H = c - c
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == ah {
		t = c
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ai, 16842662)
	a = m.M
o:
	f = 0
	goto a
n:
	aj = m.G0
	e = aj - 16
	m.G0 = e
	ak = *(*int32)(unsafe.Add(a, _consts[13]))
	if h != 19619644 {
		goto r
	}
	I = 16896318
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(e))) = 16911173
	an = Fn4454(m, ak, 16823403, e)
	a = m.M
	m.G0 = e + 16
	f = 0
	goto a
c:
	H = i - c
	goto q
b:
	y = g + -5
	z = g + -4
t:
	A = 4
	B = y + A
	r = z + A
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = r
		goto t
	}
	E = B
	s = r
u:
	F = 1
	G = E + F
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ag != 0 {
		E = G
		s = s + F
		goto u
	}
	i = G
	goto c
p:
	k = c + 1
	if k&3 == 0 {
		g = k
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ad == 0 {
		i = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		g = l
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ae == 0 {
		i = l
		goto c
	}
	x = 3
	n = c + x
	if n&x == 0 {
		g = n
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if af == 0 {
		i = n
		goto c
	}
	q = c + 4
	if q&3 != 0 {
		i = q
		goto c
	}
	g = q
	goto b
r:
	al = *(*int32)(unsafe.Add(a, uint32(h+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	I = am
	goto s
i:
	N = 0
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	V = 16866112
	u = 0
	as = m.G0
	d = as - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	o = Fn5126(m, V, u)
	a = m.M
	if o < u {
		p = u
		goto d
	}
	if o != 0 {
		goto v
	}
	p = 19619644
d:
	m.G0 = d + 16
	f = p
	goto a
v:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	if o == 1 {
		au = Fn5127(m, d+8, d+4)
		a = m.M
		p = au
		goto d
	}
	av = Fn5128(m, d+8, d+4, 0, o)
	a = m.M
	p = av
	goto d
}
func Fn7781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, W, b, X, w, Y, Z, h, aa, ab, c, ac, k, ad, l, ae int32
	var x, n, af, q, g, y, z, A, B, r, C, D, E, s, F, G int32
	var ag, i, H, ah, ai, aj, e, ak, al, am, I, an, t, J, ao, K int32
	var ap, L, N, O, aq, P, Q, R, S, T, U, ar, V, u, as, d int32
	var o, at, au, av, p, f, aw int32
	var j int64
	_ = an
	v = 0
	W = m.G0
	b = W - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	if uint32(l2+-1) < 3 {
		goto f
	}
	X = Fn4626(m, 16911207, l2, 1, 3)
	a = m.M
	if X == 0 {
		f = v
		goto a
	}
f:
	w = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Fn524(m, Y, b+8, w)
	a = m.M
	if Z != 0 {
		f = w
		goto a
	}
	if l2 < 2 {
		O = 0
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h != 19619644 {
		goto g
	}
	t = 0
h:
	if l2 == 2 {
		O = t
		goto e
	}
	J = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = Fn2345(m, ao)
	a = m.M
	if K < J {
		f = J
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	if K != 0 {
		goto i
	}
	N = b + 56
j:
	Q = N
	R = ap
	S = L
	T = t
k:
	U = Fn3340(m, R, S, T, b+60, Q)
	a = m.M
	if U != 0 {
		goto l
	}
	f = 0
a:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aw == 0 {
		goto m
	}
	Fn519(m, b+8)
	a = m.M
m:
	m.G0 = b + 64
	return f
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = b + 56
	R = aq
	S = P
	T = O
	goto k
g:
	aa = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&16 == 0 {
		goto n
	}
	c = Fn3380(m, h, b+60)
	a = m.M
	if c == 0 {
		goto o
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac != 0 {
		goto p
	}
	H = c - c
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == ah {
		t = c
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ai, 16842662)
	a = m.M
o:
	f = 0
	goto a
n:
	aj = m.G0
	e = aj - 16
	m.G0 = e
	ak = *(*int32)(unsafe.Add(a, _consts[13]))
	if h != 19619644 {
		goto r
	}
	I = 16896318
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(e))) = 16911207
	an = Fn4454(m, ak, 16823403, e)
	a = m.M
	m.G0 = e + 16
	f = 0
	goto a
c:
	H = i - c
	goto q
b:
	y = g + -5
	z = g + -4
t:
	A = 4
	B = y + A
	r = z + A
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = r
		goto t
	}
	E = B
	s = r
u:
	F = 1
	G = E + F
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ag != 0 {
		E = G
		s = s + F
		goto u
	}
	i = G
	goto c
p:
	k = c + 1
	if k&3 == 0 {
		g = k
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ad == 0 {
		i = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		g = l
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ae == 0 {
		i = l
		goto c
	}
	x = 3
	n = c + x
	if n&x == 0 {
		g = n
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if af == 0 {
		i = n
		goto c
	}
	q = c + 4
	if q&3 != 0 {
		i = q
		goto c
	}
	g = q
	goto b
r:
	al = *(*int32)(unsafe.Add(a, uint32(h+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	I = am
	goto s
i:
	N = 0
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	V = 16866112
	u = 0
	as = m.G0
	d = as - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	o = Fn5126(m, V, u)
	a = m.M
	if o < u {
		p = u
		goto d
	}
	if o != 0 {
		goto v
	}
	p = 19619644
d:
	m.G0 = d + 16
	f = p
	goto a
v:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	if o == 1 {
		au = Fn5127(m, d+8, d+4)
		a = m.M
		p = au
		goto d
	}
	av = Fn5128(m, d+8, d+4, 0, o)
	a = m.M
	p = av
	goto d
}
func Fn7786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, X, b, Y, w, Z, aa, h, ab, ac, c, ad, k, ae, l, af int32
	var x, n, ag, q, g, y, z, A, B, r, C, D, E, s, F, G int32
	var ah, i, H, ai, aj, ak, e, al, am, an, I, ao, t, J, ap, K int32
	var aq, L, N, O, P, ar, Q, R, S, T, U, V, as, W, u, at int32
	var d, o, au, av, aw, p, f, ax int32
	var j int64
	_ = ao
	v = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	if uint32(l2+-1) < 3 {
		goto f
	}
	Y = Fn4626(m, 16911281, l2, 1, 3)
	a = m.M
	if Y == 0 {
		f = v
		goto a
	}
f:
	w = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = Fn524(m, Z, b+8, w)
	a = m.M
	if aa != 0 {
		f = w
		goto a
	}
	if l2 < 2 {
		P = 0
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h != 19619644 {
		goto g
	}
	t = 0
h:
	if l2 == 2 {
		P = t
		goto e
	}
	J = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = Fn2345(m, ap)
	a = m.M
	if K < J {
		f = J
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	if K != 0 {
		goto i
	}
	O = b + 56
j:
	R = O
	S = aq
	T = L
	U = t
k:
	V = Fn3341(m, S, T, U, b+60, R)
	a = m.M
	if V != 0 {
		goto l
	}
	f = 0
a:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ax == 0 {
		goto m
	}
	Fn519(m, b+8)
	a = m.M
m:
	m.G0 = b + 64
	return f
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = b + 56
	S = ar
	T = Q
	U = P
	goto k
g:
	ab = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if ac&16 == 0 {
		goto n
	}
	c = Fn3380(m, h, b+60)
	a = m.M
	if c == 0 {
		goto o
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ad != 0 {
		goto p
	}
	H = c - c
q:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == ai {
		t = c
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aj, 16842662)
	a = m.M
o:
	f = 0
	goto a
n:
	ak = m.G0
	e = ak - 16
	m.G0 = e
	al = *(*int32)(unsafe.Add(a, _consts[13]))
	if h != 19619644 {
		goto r
	}
	I = 16896318
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(e))) = 16911281
	ao = Fn4454(m, al, 16823403, e)
	a = m.M
	m.G0 = e + 16
	f = 0
	goto a
c:
	H = i - c
	goto q
b:
	y = g + -5
	z = g + -4
t:
	A = 4
	B = y + A
	r = z + A
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = r
		goto t
	}
	E = B
	s = r
u:
	F = 1
	G = E + F
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ah != 0 {
		E = G
		s = s + F
		goto u
	}
	i = G
	goto c
p:
	k = c + 1
	if k&3 == 0 {
		g = k
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ae == 0 {
		i = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		g = l
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if af == 0 {
		i = l
		goto c
	}
	x = 3
	n = c + x
	if n&x == 0 {
		g = n
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ag == 0 {
		i = n
		goto c
	}
	q = c + 4
	if q&3 != 0 {
		i = q
		goto c
	}
	g = q
	goto b
r:
	am = *(*int32)(unsafe.Add(a, uint32(h+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	I = an
	goto s
i:
	O = N
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	as = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	W = 16866112
	u = 0
	at = m.G0
	d = at - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	o = Fn5126(m, W, u)
	a = m.M
	if o < u {
		p = u
		goto d
	}
	if o != 0 {
		goto v
	}
	p = 19619644
d:
	m.G0 = d + 16
	f = p
	goto a
v:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
	if o == 1 {
		av = Fn5127(m, d+8, d+4)
		a = m.M
		p = av
		goto d
	}
	aw = Fn5128(m, d+8, d+4, 0, o)
	a = m.M
	p = aw
	goto d
}
func Fn7787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, W, b, X, w, Y, Z, h, aa, ab, c, ac, k, ad, l, ae int32
	var x, n, af, q, g, y, z, A, B, r, C, D, E, s, F, G int32
	var ag, i, H, ah, ai, aj, e, ak, al, am, I, an, t, J, ao, K int32
	var ap, L, N, O, aq, P, Q, R, S, T, U, ar, V, u, as, d int32
	var o, at, au, av, p, f, aw int32
	var j int64
	_ = an
	v = 0
	W = m.G0
	b = W - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	if uint32(l2+-1) < 3 {
		goto f
	}
	X = Fn4626(m, 16911190, l2, 1, 3)
	a = m.M
	if X == 0 {
		f = v
		goto a
	}
f:
	w = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Fn524(m, Y, b+8, w)
	a = m.M
	if Z != 0 {
		f = w
		goto a
	}
	if l2 < 2 {
		O = 0
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h != 19619644 {
		goto g
	}
	t = 0
h:
	if l2 == 2 {
		O = t
		goto e
	}
	J = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = Fn2345(m, ao)
	a = m.M
	if K < J {
		f = J
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	if K != 0 {
		goto i
	}
	N = b + 56
j:
	Q = N
	R = ap
	S = L
	T = t
k:
	U = Fn3341(m, R, S, T, b+60, Q)
	a = m.M
	if U != 0 {
		goto l
	}
	f = 0
a:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aw == 0 {
		goto m
	}
	Fn519(m, b+8)
	a = m.M
m:
	m.G0 = b + 64
	return f
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = b + 56
	R = aq
	S = P
	T = O
	goto k
g:
	aa = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&16 == 0 {
		goto n
	}
	c = Fn3380(m, h, b+60)
	a = m.M
	if c == 0 {
		goto o
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac != 0 {
		goto p
	}
	H = c - c
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == ah {
		t = c
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ai, 16842662)
	a = m.M
o:
	f = 0
	goto a
n:
	aj = m.G0
	e = aj - 16
	m.G0 = e
	ak = *(*int32)(unsafe.Add(a, _consts[13]))
	if h != 19619644 {
		goto r
	}
	I = 16896318
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(e))) = 16911190
	an = Fn4454(m, ak, 16823403, e)
	a = m.M
	m.G0 = e + 16
	f = 0
	goto a
c:
	H = i - c
	goto q
b:
	y = g + -5
	z = g + -4
t:
	A = 4
	B = y + A
	r = z + A
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = r
		goto t
	}
	E = B
	s = r
u:
	F = 1
	G = E + F
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ag != 0 {
		E = G
		s = s + F
		goto u
	}
	i = G
	goto c
p:
	k = c + 1
	if k&3 == 0 {
		g = k
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ad == 0 {
		i = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		g = l
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ae == 0 {
		i = l
		goto c
	}
	x = 3
	n = c + x
	if n&x == 0 {
		g = n
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if af == 0 {
		i = n
		goto c
	}
	q = c + 4
	if q&3 != 0 {
		i = q
		goto c
	}
	g = q
	goto b
r:
	al = *(*int32)(unsafe.Add(a, uint32(h+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	I = am
	goto s
i:
	N = 0
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	V = 16866112
	u = 0
	as = m.G0
	d = as - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	o = Fn5126(m, V, u)
	a = m.M
	if o < u {
		p = u
		goto d
	}
	if o != 0 {
		goto v
	}
	p = 19619644
d:
	m.G0 = d + 16
	f = p
	goto a
v:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	if o == 1 {
		au = Fn5127(m, d+8, d+4)
		a = m.M
		p = au
		goto d
	}
	av = Fn5128(m, d+8, d+4, 0, o)
	a = m.M
	p = av
	goto d
}
func Fn7788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, W, b, X, w, Y, Z, h, aa, ab, c, ac, k, ad, l, ae int32
	var x, n, af, q, g, y, z, A, B, r, C, D, E, s, F, G int32
	var ag, i, H, ah, ai, aj, e, ak, al, am, I, an, t, J, ao, K int32
	var ap, L, N, O, aq, P, Q, R, S, T, U, ar, V, u, as, d int32
	var o, at, au, av, p, f, aw int32
	var j int64
	_ = an
	v = 0
	W = m.G0
	b = W - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	if uint32(l2+-1) < 3 {
		goto f
	}
	X = Fn4626(m, 16911224, l2, 1, 3)
	a = m.M
	if X == 0 {
		f = v
		goto a
	}
f:
	w = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Fn524(m, Y, b+8, w)
	a = m.M
	if Z != 0 {
		f = w
		goto a
	}
	if l2 < 2 {
		O = 0
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h != 19619644 {
		goto g
	}
	t = 0
h:
	if l2 == 2 {
		O = t
		goto e
	}
	J = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = Fn2345(m, ao)
	a = m.M
	if K < J {
		f = J
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	if K != 0 {
		goto i
	}
	N = b + 56
j:
	Q = N
	R = ap
	S = L
	T = t
k:
	U = Fn3341(m, R, S, T, b+60, Q)
	a = m.M
	if U != 0 {
		goto l
	}
	f = 0
a:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aw == 0 {
		goto m
	}
	Fn519(m, b+8)
	a = m.M
m:
	m.G0 = b + 64
	return f
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = b + 56
	R = aq
	S = P
	T = O
	goto k
g:
	aa = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&16 == 0 {
		goto n
	}
	c = Fn3380(m, h, b+60)
	a = m.M
	if c == 0 {
		goto o
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac != 0 {
		goto p
	}
	H = c - c
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == ah {
		t = c
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ai, 16842662)
	a = m.M
o:
	f = 0
	goto a
n:
	aj = m.G0
	e = aj - 16
	m.G0 = e
	ak = *(*int32)(unsafe.Add(a, _consts[13]))
	if h != 19619644 {
		goto r
	}
	I = 16896318
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(e))) = 16911224
	an = Fn4454(m, ak, 16823403, e)
	a = m.M
	m.G0 = e + 16
	f = 0
	goto a
c:
	H = i - c
	goto q
b:
	y = g + -5
	z = g + -4
t:
	A = 4
	B = y + A
	r = z + A
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = r
		goto t
	}
	E = B
	s = r
u:
	F = 1
	G = E + F
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ag != 0 {
		E = G
		s = s + F
		goto u
	}
	i = G
	goto c
p:
	k = c + 1
	if k&3 == 0 {
		g = k
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ad == 0 {
		i = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		g = l
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ae == 0 {
		i = l
		goto c
	}
	x = 3
	n = c + x
	if n&x == 0 {
		g = n
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if af == 0 {
		i = n
		goto c
	}
	q = c + 4
	if q&3 != 0 {
		i = q
		goto c
	}
	g = q
	goto b
r:
	al = *(*int32)(unsafe.Add(a, uint32(h+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	I = am
	goto s
i:
	N = 0
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	V = 16866112
	u = 0
	as = m.G0
	d = as - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	o = Fn5126(m, V, u)
	a = m.M
	if o < u {
		p = u
		goto d
	}
	if o != 0 {
		goto v
	}
	p = 19619644
d:
	m.G0 = d + 16
	f = p
	goto a
v:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	if o == 1 {
		au = Fn5127(m, d+8, d+4)
		a = m.M
		p = au
		goto d
	}
	av = Fn5128(m, d+8, d+4, 0, o)
	a = m.M
	p = av
	goto d
}
func Fn7838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, I, k, l, n, J, K, o, p, q, r, s, b, t, u, e int32
	var v, f, g, w, x, y, z, A, B, L, d, h, N, C, i, D int32
	var E, F, G, H, O, c int32
	_ = K
	j = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if j == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = j
	v = I
d:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = e + -1
	*(*int32)(unsafe.Add(a, uint32(v+e<<2))) = l1
	f = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = g + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if uint32(w) <= uint32(l2) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	x = l0 + 24
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = -1
	A = y + z
	*(*int32)(unsafe.Add(a, uint32(x))) = A
	B = l0 + 28
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	h = *(*int32)(unsafe.Add(a, uint32(d+y<<2+4)))
	if z < A {
		goto f
	}
	if g == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	C = l0 + 36
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	if 15 < i {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0+i<<2+40))) = d
i:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = N
	D = 63
j:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = D
f:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		c = E
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		c = E
		goto a
	}
	Fn2323(m, h)
	a = m.M
	return 0
a:
	return c
c:
	k = l0 + 36
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		goto k
	}
	n = Fn2579(m, 264)
	a = m.M
	if n != 0 {
		b = n
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = Fn1228(m, J)
	a = m.M
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		c = -1
		goto a
	}
	r = -1
	s = q + r
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	if s != 0 {
		c = r
		goto a
	}
	Fn2323(m, l1)
	a = m.M
	return -1
b:
	t = l0 + 12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b+260))) = u
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	*(*int32)(unsafe.Add(a, uint32(t))) = b
	e = 64
	v = b
	goto d
k:
	o = l + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0+o<<2+40)))
	if p != 0 {
		b = p
		goto b
	}
	goto l
e:
	H = l0 + 28
	O = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = O + 1
	c = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 32
	D = 31
	goto j
h:
	Fn2582(m, d)
	a = m.M
	goto i
}
func Fn7865(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var av, b, s, D, aw, h, ax, l, n, ay, az, E, f, F, t, G int32
	var H, I, o, aA, aB, u, J, K, L, N, O, P, v, Q, aC, R int32
	var aD, w, c, S, d, T, U, x, i, V, W, X, Y, y, aE, Z int32
	var aa, ab, aF, j, aG, p, q, aH, aI, ac, g, ad, z, ae, af, ag int32
	var r, aJ, aK, A, ah, ai, aj, ak, al, am, B, an, aL, ao, aM, k int32
	var ap, aq, ar, as, at, au, C, e int32
	av = m.G0
	b = av - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if s == 0 {
		goto i
	}
	if s != 19619644 {
		goto j
	}
i:
	c = 19731580
k:
	if c != 0 {
		goto l
	}
	e = 0
a:
	m.G0 = b + 48
	return e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	D = 1
	aw = m.G0
	h = aw - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + 32
	ax = 0
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[132])))
	if n == ax {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[132]))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133]))) = az + -1
	Fn2386(m, n)
	a = m.M
	f = n
n:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	F = D
	t = f + 16
	G = 0
o:
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H + 4
	I = 1
	o = *(*int32)(unsafe.Add(a, uint32(H)))
	if G&I != 0 {
		u = I
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+85))))
	u = int32(uint32(aB&64) >> 6)
p:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
q:
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	K = F + -1
	if K != 0 {
		F = K
		t = t + 4
		G = u
		goto o
	}
	if u == 0 {
		w = f
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[16]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	v = f + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = v
	Q = f + -4
	aC = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | aC&3
	R = L + 3824
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	w = f
c:
	m.G0 = h + 16
	c = w
	goto k
r:
	w = 0
	goto c
m:
	E = Fn4590(m, 19637168, D)
	a = m.M
	if E != 0 {
		f = E
		goto n
	}
	goto r
l:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	S = 0
	d = Fn920(m, 19714744, b+44, -2147483647, S)
	a = m.M
	if d != 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		e = S
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	x = 0
	if U == x {
		C = x
		goto b
	}
	e = x
	goto a
b:
	Fn2323(m, c)
	a = m.M
	e = C
	goto a
s:
	i = Fn591(m, d)
	a = m.M
	if i != 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X <= 1073741823 {
		goto u
	}
	e = 0
	goto a
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Z = 16
	*(*int32)(unsafe.Add(a, uint32(b+Z))) = i
	aa = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	ab = 5
	aF = m.G0
	j = aF - Z
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	aG = 0
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184])))
	if q == aG {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184]))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[185]))) = aI + -1
	Fn2386(m, q)
	a = m.M
	g = q
w:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	ad = ab
	z = g + 16
	ae = 0
x:
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = af + 4
	ag = 1
	r = *(*int32)(unsafe.Add(a, uint32(af)))
	if ae&ag != 0 {
		A = ag
		goto y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+85))))
	A = int32(uint32(aK&64) >> 6)
y:
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(z))) = r
	ai = ad + -1
	if ai != 0 {
		ad = ai
		z = z + 4
		ae = A
		goto x
	}
	if A == 0 {
		k = g
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[16]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+3836)))
	al = ak + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	B = g + -8
	*(*int32)(unsafe.Add(a, uint32(am))) = B
	an = g + -4
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am | aL&3
	ao = aj + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ak
	*(*int32)(unsafe.Add(a, uint32(al))) = B
	k = g
e:
	m.G0 = j + 16
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto f
	}
	Fn2323(m, i)
	a = m.M
f:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto g
	}
	Fn2323(m, d)
	a = m.M
g:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		e = k
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		e = k
		goto a
	}
	C = k
	goto b
u:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	y = 0
	if Y == y {
		C = y
		goto b
	}
	e = y
	goto a
h:
	k = 0
	goto e
v:
	ac = Fn4590(m, 19637168, ab)
	a = m.M
	if ac != 0 {
		g = ac
		goto w
	}
	goto h
	goto h
}
func Fn7982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, f, Z, aa, c, ab, ac, ad, k, ae, y, z, A, B, af, t int32
	var u, C, ag, l, D, E, ah, F, n, G, H, I, ai, J, aj, K int32
	var e, ak, al, o, am, an, ao, v, L, ap, N, aq, O, h, ar, as int32
	var at, au, av, aw, P, ax, ay, Q, az, aA, aB, aC, aD, p, R, b int32
	var aE, q, r, aF, aG, i, aH, S, s, T, U, g, aI, V, W, w int32
	var x, X, j, d int32
	_, _, _, _ = aw, aD, aH, aI
	Y = m.G0
	f = Y - 32
	m.G0 = f
	if uint32(l2+-1) < 2 {
		goto f
	}
	Z = Fn4626(m, 16871537, l2, 1, 2)
	a = m.M
	if Z != 0 {
		goto f
	}
	d = 0
a:
	m.G0 = f + 32
	return d
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn509(m, aa)
	a = m.M
	if c == 0 {
		goto k
	}
	if c != 0 {
		goto l
	}
	Fn4503(m, 16937622, 714)
	a = m.M
g:
	F = -1
m:
	n = F
h:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto i
	}
	Fn2323(m, c)
	a = m.M
i:
	if n != -1 {
		e = n
		goto j
	}
k:
	I = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(ai+88)))
	if J == I {
		K = I
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = aj
n:
	if K == 0 {
		goto o
	}
	d = 0
	goto a
j:
	if l2 < 2 {
		h = 0
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	al = m.G0
	o = al - 16
	m.G0 = o
	am = Fn1789(m, ak, o+12)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if an == 0 {
		v = am
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ao, 16788227)
	a = m.M
	v = -1
p:
	m.G0 = o + 16
	if v != -1 {
		h = v
		goto c
	}
	L = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*int32)(unsafe.Add(a, uint32(ap+88)))
	if N == L {
		O = L
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(N+4)))
	O = aq
q:
	if O == 0 {
		h = -1
		goto c
	}
	d = 0
	goto a
l:
	ab = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if ac&1 == 0 {
		ad = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, ad, 16928100)
		a = m.M
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(k)) {
		ae = *(*int32)(unsafe.Add(a, uint32(c+12)))
		n = ae * (1 - k&3)
		goto h
	}
	y = 3
	z = int32(uint32(k) >> (uint(y) % 32))
	A = k & y
	B = z<<2 + c
	af = *(*int32)(unsafe.Add(a, uint32(B+8)))
	t = af
	u = B + 4
	C = z + -1
r:
	if 3 < uint32(t) {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	l = ag | t<<30
	D = C + -1
	if 0 < D {
		t = l
		u = u + -4
		C = D
		goto r
	}
	if l < 0 {
		goto s
	}
	n = l * (1 - A)
	goto h
d:
	ah = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ah, 16800745)
	a = m.M
	goto g
s:
	if uint32(A) < 2 {
		goto d
	}
	E = -2147483648
	if l == E {
		F = E
		goto m
	}
	goto d
o:
	e = -1
	goto j
c:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ar == 0 {
		as = 0
		at = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, at, 16996673)
		a = m.M
		d = as
		goto a
	}
	if -1 < e {
		goto t
	}
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = e
		au = 0
		av = *(*int32)(unsafe.Add(a, _consts[5]))
		aw = Fn4454(m, av, 16919337, f)
		a = m.M
		d = au
		goto a
	}
t:
	switch h {
	case 0:
		p = e
		goto e
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	aD = Fn4454(m, aC, 17018754, f+16)
	a = m.M
	d = aB
	goto a
e:
	R = 0
	if R < p {
		goto w
	}
	b = R
x:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
	if 1029 < uint32(b+5) {
		goto y
	}
	j = b<<4 + 19674560
b:
	d = j
	goto a
z:
	p = P + e
	goto e
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e <= Q^2147483647 {
		goto A
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aA, 16905750)
	a = m.M
	d = az
	goto a
u:
	P = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e <= P^2147483647 {
		goto z
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ay, 16905750)
	a = m.M
	d = ax
	goto a
A:
	p = Q + e
	goto e
w:
	b = p
	goto x
y:
	if 2147483646 < uint32(b+1073741823) {
		goto B
	}
	aE = 0
	q = *(*int32)(unsafe.Add(a, _consts[16]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	if r == aE {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28]))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29]))) = aG + -1
	Fn2386(m, r)
	a = m.M
	s = r
D:
	T = b >> 31
	*(*int32)(unsafe.Add(a, uint32(s+12))) = b ^ T - T
	U = 8
	*(*int32)(unsafe.Add(a, uint32(s+U))) = int32(uint32(b)>>30)&2 | U
	j = s
	goto b
B:
	g = Fn2589(m, 20)
	a = m.M
	if g != 0 {
		goto E
	}
	aI = Fn4493(m)
	a = m.M
	j = 0
	goto b
C:
	i = Fn2589(m, 16)
	a = m.M
	if i == 0 {
		aH = Fn4493(m)
		a = m.M
		j = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19610276
	S = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = S + 1
F:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	s = i
	goto D
E:
	V = b >> 31
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	W = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = W + 1
G:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = int32(uint32(b)>>30)&2 | 16
	w = g + 12
	x = b ^ V - V
H:
	*(*int32)(unsafe.Add(a, uint32(w))) = x & 1073741823
	X = int32(uint32(x) >> 30)
	if X != 0 {
		w = w + 4
		x = X
		goto H
	}
	j = g
	goto b
}
func Fn8151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, f, W, X, c, Y, Z, aa, k, ab, x, y, z, A, ac, s int32
	var t, B, ad, l, C, D, ae, E, n, F, G, H, af, I, ag, J int32
	var h, ah, ai, o, aj, ak, al, u, K, am, L, an, N, e, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, O, aC, b, aD int32
	var p, q, aE, aF, i, aG, P, r, Q, R, g, aH, S, T, v, w int32
	var U, j, d int32
	_, _, _, _ = aw, az, aG, aH
	V = m.G0
	f = V - 32
	m.G0 = f
	if uint32(l2+-1) < 2 {
		goto e
	}
	W = Fn4626(m, 16871537, l2, 1, 2)
	a = m.M
	if W != 0 {
		goto e
	}
	d = 0
a:
	m.G0 = f + 32
	return d
e:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn509(m, X)
	a = m.M
	if c == 0 {
		goto k
	}
	if c != 0 {
		goto l
	}
	Fn4503(m, 16937622, 714)
	a = m.M
f:
	E = -1
m:
	n = E
g:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	if n != -1 {
		h = n
		goto i
	}
k:
	H = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(af+88)))
	if I == H {
		J = H
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = ag
n:
	if J == 0 {
		goto o
	}
	d = 0
	goto a
i:
	if l2 < 2 {
		e = 0
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ai = m.G0
	o = ai - 16
	m.G0 = o
	aj = Fn1789(m, ah, o+12)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ak == 0 {
		u = aj
		goto p
	}
	al = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, al, 16788227)
	a = m.M
	u = -1
p:
	m.G0 = o + 16
	if u != -1 {
		e = u
		goto c
	}
	K = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(am+88)))
	if L == K {
		N = K
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = an
q:
	if N == 0 {
		e = -1
		goto c
	}
	d = 0
	goto a
l:
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+87))))
	if Z&1 == 0 {
		aa = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, aa, 16928100)
		a = m.M
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(k)) {
		ab = *(*int32)(unsafe.Add(a, uint32(c+12)))
		n = ab * (1 - k&3)
		goto g
	}
	x = 3
	y = int32(uint32(k) >> (uint(x) % 32))
	z = k & x
	A = y<<2 + c
	ac = *(*int32)(unsafe.Add(a, uint32(A+8)))
	s = ac
	t = A + 4
	B = y + -1
r:
	if 3 < uint32(s) {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	l = ad | s<<30
	C = B + -1
	if 0 < C {
		s = l
		t = t + -4
		B = C
		goto r
	}
	if l < 0 {
		goto s
	}
	n = l * (1 - z)
	goto g
d:
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ae, 16800745)
	a = m.M
	goto f
s:
	if uint32(z) < 2 {
		goto d
	}
	D = -2147483648
	if l == D {
		E = D
		goto m
	}
	goto d
o:
	h = -1
	goto i
c:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if !(0 < ao) {
		ap = 0
		aq = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, aq, 16798682)
		a = m.M
		d = ap
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if ar != 0 {
		as = 0
		at = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, at, 16902160)
		a = m.M
		d = as
		goto a
	}
	if !(uint32(e) < 3) {
		*(*int32)(unsafe.Add(a, uint32(f))) = e
		au = 0
		av = *(*int32)(unsafe.Add(a, _consts[5]))
		aw = Fn4454(m, av, 17018795, f)
		a = m.M
		d = au
		goto a
	}
	if -1 < h {
		goto t
	}
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
		ax = 0
		ay = *(*int32)(unsafe.Add(a, _consts[5]))
		az = Fn4454(m, ay, 16915699, f+16)
		a = m.M
		d = ax
		goto a
	}
t:
	if h == 0 {
		goto u
	}
	if e != 0 {
		aA = 0
		aB = *(*int32)(unsafe.Add(a, _consts[117]))
		Fn4467(m, aB, 16813245)
		a = m.M
		d = aA
		goto a
	}
u:
	switch e + -1 {
	case 0:
		O = 12
		goto j
	case 1:
		goto v
	default:
		b = h
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
	if 1029 < uint32(b+5) {
		goto x
	}
	j = b<<4 + 19674560
b:
	d = j
	goto a
j:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	b = aC
	goto w
v:
	O = 16
	goto j
x:
	if 2147483646 < uint32(b+1073741823) {
		goto y
	}
	aD = 0
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	if q == aD {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28]))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29]))) = aF + -1
	Fn2386(m, q)
	a = m.M
	r = q
A:
	Q = b >> 31
	*(*int32)(unsafe.Add(a, uint32(r+12))) = b ^ Q - Q
	R = 8
	*(*int32)(unsafe.Add(a, uint32(r+R))) = int32(uint32(b)>>30)&2 | R
	j = r
	goto b
y:
	g = Fn2589(m, 20)
	a = m.M
	if g != 0 {
		goto B
	}
	aH = Fn4493(m)
	a = m.M
	j = 0
	goto b
z:
	i = Fn2589(m, 16)
	a = m.M
	if i == 0 {
		aG = Fn4493(m)
		a = m.M
		j = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19610276
	P = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = P + 1
C:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	r = i
	goto A
B:
	S = b >> 31
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	T = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741823 < T {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = T + 1
D:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = int32(uint32(b)>>30)&2 | 16
	v = g + 12
	w = b ^ S - S
E:
	*(*int32)(unsafe.Add(a, uint32(v))) = w & 1073741823
	U = int32(uint32(w) >> 30)
	if U != 0 {
		v = v + 4
		w = U
		goto E
	}
	j = g
	goto b
}
func Fn8172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, l, c, L, i, n, o, g, w, j, p, N, x, y, q, r int32
	var O, d, e, h, P, b, z, A, B, C, D, E, Q, k, R, s int32
	var S, F, G, t, H, I, T, u, U, J, V, W, X, Y, v, Z int32
	var f int32
	_ = Y
	K = m.G0
	l = K - 16
	m.G0 = l
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	n = l1 + 16
	o = L + c
b:
	g = 0
	w = Fn4625(m, n, c, l2, g, 19912652, 1, 2, g, g, l+4)
	a = m.M
	if w == g {
		f = g
		goto a
	}
	j = w
	p = o
i:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	x = 19619644
	if p == 1 {
		d = x
		e = x
		goto c
	}
	y = 19619644
	q = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if q != 0 {
		goto j
	}
	r = y
k:
	if p != 2 {
		goto l
	}
	if q != 0 {
		d = y
		e = r
		goto c
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(j+8)))
	d = O
	e = r
c:
	h = Fn591(m, N)
	a = m.M
	if h != 0 {
		goto m
	}
	f = 0
a:
	m.G0 = l + 16
	return f
h:
	i = l1 + 16
	if i == 0 {
		n = i
		o = c
		goto b
	}
	if 2 <= uint32(c+-1) {
		n = i
		o = c
		goto b
	}
	j = i
	p = c
	goto i
j:
	r = q
	goto k
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[P].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if b != 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z <= 1073741823 {
		goto o
	}
	f = 0
	goto a
n:
	if e == 19619644 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
p:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = C
	if d == C {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = d
	E = 19911964
	Q = m.G0
	k = Q - 16
	m.G0 = k
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if R&2 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if s == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(s+44)))
	if S == E {
		v = s
		goto f
	}
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	G = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if G < 2 {
		goto e
	}
	t = F + 20
	H = G + -1
s:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(I+85))))
	if T&2 == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(I+448)))
	if u == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(u+44)))
	if U == E {
		v = u
		goto f
	}
g:
	J = H + -1
	if J != 0 {
		t = t + 4
		H = J
		goto s
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	Y = Fn4454(m, X, 16899538, k)
	a = m.M
	v = W
f:
	m.G0 = k + 16
	Z = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = Z
	f = b
	goto a
o:
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		f = 0
		goto a
	}
	Fn2323(m, h)
	a = m.M
	f = 0
	goto a
}
func Fn8317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var av, x, d, y, r, e, j, z, A, s, k, t, B, C, f, D int32
	var E, F, G, H, b, I, o, J, K, g, l, L, N, aw, ax, O int32
	var ay, P, az, Q, aA, R, aB, S, p, T, U, aC, aD, V, W, X int32
	var Y, Z, aa, ab, n, ac, ad, aE, ae, u, af, aF, ag, ah, v, aG int32
	var ai, aH, aj, aI, ak, aJ, al, q, am, an, aK, h, ao, ap, aq, ar int32
	var i, as, aL, aM, w, aN, aO, at, au, c int32
	_ = aO
	av = m.G0
	x = 16
	d = av - x
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	if y != 0 {
		g = y
		goto b
	}
	r = 0
	e = Fn3310(m, 16893288)
	a = m.M
	if e == r {
		b = r
		goto c
	}
	j = Fn3310(m, 16890891)
	a = m.M
	if j != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		b = r
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	s = 0
	if A == s {
		H = s
		goto g
	}
	b = s
c:
	if b != 0 {
		goto m
	}
	c = 0
a:
	m.G0 = d + 16
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	l = 0
	L = Fn899(m, g, d+8, 2, l)
	a = m.M
	if L != 0 {
		i = L
		goto n
	}
	N = 0
	aw = *(*int32)(unsafe.Add(a, _consts[13]))
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(ax+88)))
	if O == N {
		P = N
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = ay
o:
	az = Fn4470(m, P, aw)
	a = m.M
	if az == 0 {
		c = l
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if Q == 19646544 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Q+84)))
	if aA&268435456 == 0 {
		goto h
	}
	R = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	S = aB + 88
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	if p == R {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto d
	}
	Fn2323(m, p)
	a = m.M
d:
	aC = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+87))))
	if aD&16 != 0 {
		goto p
	}
	Fn4503(m, 16937790, 2441)
	a = m.M
	v = 0
i:
	h = v
q:
	if h == 0 {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	ao = 0
	ap = Fn899(m, g, d+8, 2, ao)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto j
	}
	Fn2323(m, h)
	a = m.M
j:
	if ap == 0 {
		c = ao
		goto a
	}
	i = ap
n:
	as = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if as != aL {
		goto r
	}
	c = i
	goto a
m:
	I = l0 + 16
	o = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = b
	if o == 0 {
		g = b
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		g = b
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	if K != 0 {
		g = b
		goto b
	}
	Fn2323(m, o)
	a = m.M
	g = b
	goto b
g:
	Fn2323(m, e)
	a = m.M
	b = H
	goto c
l:
	k = Fn4799(m, e)
	a = m.M
	if k != 0 {
		goto s
	}
	f = 0
e:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto k
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto k
	}
	Fn2323(m, j)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		b = f
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		b = f
		goto c
	}
	H = f
	goto g
s:
	t = Fn2349(m, k, j)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		f = t
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		f = t
		goto e
	}
	Fn2323(m, k)
	a = m.M
	f = t
	goto e
h:
	aG = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(aG+80)))
	if ai != 0 {
		goto t
	}
	aj = 0
u:
	if aj == 0 {
		c = l
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aI == 19575216 {
		c = l
		goto a
	}
	ak = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	al = aJ + 88
	q = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	if q == ak {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto f
	}
	Fn2323(m, q)
	a = m.M
f:
	aK = Fn804(m, l2)
	a = m.M
	h = aK
	goto q
p:
	V = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	W = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if W&64 != 0 {
		ab = 127
		goto v
	}
	X = 2
	Y = int32(uint32(W)>>(uint(X)%32)) & 7
	if Y == X {
		goto w
	}
	Z = 1114111
x:
	if Y == 1 {
		goto y
	}
	aa = Z
z:
	ab = aa
v:
	n = Fn3297(m, V, ab)
	a = m.M
	if n != 0 {
		goto A
	}
	v = 0
	goto i
w:
	Z = 65535
	goto x
y:
	aa = 255
	goto z
A:
	ac = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if ac&32 == 0 {
		goto B
	}
	if ac&64 != 0 {
		goto C
	}
	ad = 28
D:
	ae = n + ad
E:
	u = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if u&32 == 0 {
		goto F
	}
	if u&64 != 0 {
		goto G
	}
	af = 28
H:
	ag = l2 + af
I:
	ah = int32(uint32(u)>>2) & 7 * V
	if ah == 0 {
		goto J
	}
	base.MemoryCopy(m, ae, ag, ah)
J:
	v = n
	goto i
B:
	aE = *(*int32)(unsafe.Add(a, uint32(n+28)))
	ae = aE
	goto E
C:
	ad = 20
	goto D
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	ag = aF
	goto I
G:
	af = 20
	goto H
t:
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = base.B2i32(aH != 0)
	goto u
r:
	aM = *(*int32)(unsafe.Add(a, uint32(as+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	w = 0
	aN = *(*int32)(unsafe.Add(a, _consts[126]))
	aO = Fn4454(m, aN, 16826765, d)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		c = w
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		c = w
		goto a
	}
	Fn2323(m, i)
	a = m.M
	c = w
	goto a
}
func Fn8373(m *base.Module, l0 int32) {
	a := m.M
	var aC, E, f, b, g, aD, i, aE, r, F, aF, s, aG, aH, G, c int32
	var H, aI, aJ, d, I, J, aK, t, K, aL, u, L, N, O, P, aM int32
	var j, aN, Q, aO, aP, aQ, aR, aS, aT, aU, k, aV, aW, aX, R, aY int32
	var S, aZ, a0, a1, a2, a3, l, T, a4, a5, U, a6, V, a7, W, a8 int32
	var X, n, Y, Z, a9, ba, aa, v, ab, ac, w, ad, ae, x, af, ag int32
	var o, ah, ai, bb, bc, aj, bd, y, ak, be, z, al, bf, am, A, an int32
	var ao, ap, bg, p, bh, aq, ar, as, h, e, bi, at, B, bj, bk, au int32
	var av, bl, C, aw, bm, D, ax, ay, az, aA, bn, q, bo, aB, bp, bq int32
	var br, bs, bt, bu int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aG, aK, aL, aM, aN, aT, be, bf, bg, bh, bi, bl, bm, bn, bo, bu
	aC = m.G0
	E = 16
	f = aC - E
	m.G0 = f
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = l0 + 20
	aD = m.G0
	i = aD - E
	m.G0 = i
c:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch aE {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
n:
	aF = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(aF)
	s = 1
	aG = Fn5156(m, g, i+15, s, -1, 0, s)
	a = m.M
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aH != s {
		goto c
	}
m:
	m.G0 = i + 16
	G = l0 + 16
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	H = c + 40
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aI + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if base.B2i32(aJ == 3) == 0 {
		goto o
	}
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	I = d + 40
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J + -1
	if 1 < J {
		goto p
	}
	aK = 920
	t = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if t != 0 {
		goto q
	}
	K = 1
r:
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(K)
	if t == 0 {
		goto s
	}
	aL = Fn5057(m, 19666088, -1, 0)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u == 0 {
		goto t
	}
	L = 4
	N = d + L
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	*(*int32)(unsafe.Add(a, uint32(u+L))) = O
	P = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	*(*int32)(unsafe.Add(a, uint32(N))) = P
t:
	aM = 920
	j = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	aN = base.B2i32(j == 1)
	if j == 1 {
		goto u
	}
	Q = j
v:
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(Q)
	if j == 1 {
		goto w
	}
	Fn5083(m, 19666088)
	a = m.M
w:
	aO = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if aO != 3 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aP == 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aR = Fn5696(m, aQ)
	a = m.M
	if aR == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	aT = Fn9501(m, 17035191, 39, 1, aS)
	a = m.M
d:
	Fn2578(m, d)
	a = m.M
p:
	Fn2578(m, l0)
	a = m.M
x:
	be = 920
	z = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if z != 0 {
		goto y
	}
	al = 1
z:
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(al)
	if z == 0 {
		goto A
	}
	bf = Fn5057(m, 19666088, -1, 0)
	a = m.M
A:
	am = c + 8
	A = *(*int32)(unsafe.Add(a, uint32(am)))
	if A == 0 {
		goto B
	}
	an = c + 12
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = A
	*(*int32)(unsafe.Add(a, uint32(A+4))) = ao
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = ap
	*(*int32)(unsafe.Add(a, uint32(an))) = ap
B:
	bg = 920
	p = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	bh = base.B2i32(p == 1)
	if p == 1 {
		goto C
	}
	aq = p
D:
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(aq)
	if p == 1 {
		goto f
	}
	ar = 19666088
	as = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if as&1 == 0 {
		goto g
	}
	h = as
E:
	if h&2 == 0 {
		goto F
	}
	Fn5157(m, ar, 1905, ar)
	a = m.M
f:
	B = c + 37
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bk)
	if uint32(bj) < 2 {
		goto G
	}
	Fn5158(m, B)
	a = m.M
G:
	au = c + 40
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = av + -1
	if 1 < av {
		goto H
	}
	bl = 920
	C = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if C != 0 {
		goto I
	}
	aw = 1
J:
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(aw)
	if C == 0 {
		goto K
	}
	bm = Fn5057(m, 19666088, -1, 0)
	a = m.M
K:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D == 0 {
		goto L
	}
	ax = 4
	ay = c + ax
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = D
	*(*int32)(unsafe.Add(a, uint32(D+ax))) = az
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA
L:
	bn = 920
	q = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	bo = base.B2i32(q == 1)
	if q == 1 {
		goto M
	}
	aB = q
N:
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(aB)
	if q == 1 {
		goto O
	}
	Fn5083(m, 19666088)
	a = m.M
O:
	bp = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if bp != 3 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bq == 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bs = Fn5696(m, br)
	a = m.M
	if bs == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, _consts[7]))
	bu = Fn9501(m, 17035191, 39, 1, bt)
	a = m.M
h:
	Fn2578(m, c)
	a = m.M
H:
	m.G0 = f + 16
	return
l:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r != 0 {
		goto P
	}
	F = 2
Q:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(F)
	if r != 0 {
		goto c
	}
	goto n
P:
	F = r
	goto Q
o:
	aU = Fn5698(m)
	a = m.M
	k = b + 16
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aV | 2
	*(*int32)(unsafe.Add(a, uint32(b+108))) = aU
	aW = *(*int32)(unsafe.Add(a, _consts[186]))
	if aW != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[186])) = b
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aX | 8
R:
	if b != 0 {
		goto S
	}
	Fn5245(m, 16932656, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	K = t
	goto r
u:
	Q = 0
	goto v
e:
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 4
	goto d
T:
	R = 8
	aY = *(*int32)(unsafe.Add(a, uint32(b+R)))
	S = aY + 3708
	aZ = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+R)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	l = Fn900(m, a3, a0, a1, a2)
	a = m.M
	if l != 0 {
		goto U
	}
	T = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[187]))
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if U == T {
		V = T
		goto V
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = a6
V:
	a7 = Fn4470(m, V, a4)
	a = m.M
	if a7 == 0 {
		goto W
	}
	W = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	X = a8 + 88
	n = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	if n == W {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto a
	}
	Fn2323(m, n)
	a = m.M
a:
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ae
	if ae != 0 {
		goto j
	}
	Fn2323(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	if ag != 0 {
		goto k
	}
	Fn2323(m, x)
	a = m.M
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if o == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto b
	}
	Fn2323(m, o)
	a = m.M
b:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Fn8355(m, bb)
	a = m.M
	Fn2578(m, l0)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aj = bc + 3708
	bd = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bd + -1
	Fn5277(m, b)
	a = m.M
	if b == 0 {
		goto X
	}
	y = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = y
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	Fn5280(m, b, 1, y)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if b != ak+114856 {
		goto Y
	}
	base.MemoryCopy(m, b, int32(17459824), int32(840))
	*(*int32)(unsafe.Add(a, uint32(ak+3700))) = b
Z:
	goto x
S:
	Fn5299(m, b)
	a = m.M
	goto T
U:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto a
	}
	Fn2323(m, l)
	a = m.M
	goto a
W:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	ba = m.G0
	aa = 16
	v = ba - aa
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	Fn4472(m, 16958484, f, 0)
	a = m.M
	m.G0 = v + aa
	goto a
X:
	Fn5245(m, 16788538, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn2578(m, b)
	a = m.M
	goto Z
y:
	al = z
	goto z
C:
	aq = 0
	goto D
g:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	goto g
F:
	e = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	bi = base.B2i32(e == h&255)
	if e == h&255 {
		goto ab
	}
	at = e
ac:
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(at)
	if e == h&255 {
		goto f
	}
	if e&1 != 0 {
		h = e
		goto E
	}
	goto aa
ab:
	at = 0
	goto ac
I:
	aw = C
	goto J
M:
	aB = 0
	goto N
i:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 4
	goto h
}
func Fn8504(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, l, I, i, n, c, o, p, q, d, r, s, t, e, u int32
	var v, w, f, x, y, z, g, A, B, C, h, D, E, b, F, G int32
	var H int32
	j = l0 + 12
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != l0 {
		l = l0 + 8
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(I+12))) = 0
		*(*int32)(unsafe.Add(a, uint32(l))) = l0
		*(*int32)(unsafe.Add(a, uint32(j))) = l0
		i = k
	} else {
		i = 0
	}
	n = l0 + 36
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(n))) = 0
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	q = l0 + 44
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = s
			if s != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	t = l0 + 56
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	w = l0 + 60
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(w))) = 0
		x = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = y
			if y != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	z = l0 + 64
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(z))) = 0
		A = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = B
			if B != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	C = l0 + 68
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(C))) = 0
		D = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = E
			if E != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	if i == 0 {
	} else {
		b = i
		for {
			F = *(*int32)(unsafe.Add(a, uint32(b+12)))
			G = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < G {
			} else {
				H = G + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = H
				if H != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
			if F != 0 {
				b = F
				continue
			}
			break
			break
		}
	}
	return 0
}
func Fn8780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, p, q, r, h, s, t, i int64
	var u, v, w, d, c, x, P, j, k, y, z, A, B, C, l, D int32
	var E, e, g, F, n, G, H, I, J, K, o, L, N, O int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	f = base.I64_extend_i32_u(l2)
	if uint64(2305843009213693951-b) < uint64(f) {
		O = 3
	} else {
		u = 64
		p = b & 63
		q = 0
		v = base.B2i32(p == q)
		w = base.B2i32(b != q) & v
		if w != 0 {
			d = u
		} else {
			d = base.I32_wrap_i64(p)
		}
		c = u - d
		if uint32(c) < uint32(l2) {
			if d != 0 {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				g = *(*int32)(unsafe.Add(a, uint32(l0)))
				if c == 0 {
				} else {
					base.MemoryCopy(m, e+d, l1, c)
				}
				h = b + base.I64_extend_i32_u(c)
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
				*(*int32)(unsafe.Add(a, uint32(l0))) = g
				if h == 0 {
				} else {
					Fn8761(m, e, g)
					a = m.M
				}
				F = l1 + c
				n = l2 - c
				s = base.I64_extend_i32_u(n)
				t = s & 63
				if t == 0 {
					G = 64
				} else {
					G = base.I32_wrap_i64(t)
				}
				H = n - G
				I = H & -64
				J = n - I
				K = int32(uint32(H) >> 6)
				if K == 0 {
				} else {
					o = F
					L = K
					for {
						Fn8761(m, o, g)
						a = m.M
						N = L + -1
						if N != 0 {
							o = o + 64
							L = N
							continue
						}
						break
						break
					}
				}
				if J == 0 {
				} else {
					base.MemoryCopy(m, e, F+I, J)
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
				*(*int32)(unsafe.Add(a, uint32(l0))) = g
				i = h + s
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				k = *(*int32)(unsafe.Add(a, uint32(l0)))
				if v^w != 0 {
				} else {
					Fn8761(m, j, k)
					a = m.M
				}
				r = f & 63
				if r == 0 {
					y = 64
				} else {
					y = base.I32_wrap_i64(r)
				}
				z = l2 - y
				A = z & -64
				B = l2 - A
				C = int32(uint32(z) >> 6)
				if C == 0 {
				} else {
					l = l1
					D = C
					for {
						Fn8761(m, l, k)
						a = m.M
						E = D + -1
						if E != 0 {
							l = l + 64
							D = E
							continue
						}
						break
						break
					}
				}
				if B == 0 {
				} else {
					base.MemoryCopy(m, j, l1+A, B)
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
				*(*int32)(unsafe.Add(a, uint32(l0))) = k
				i = b + f
			}
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			P = *(*int32)(unsafe.Add(a, uint32(l0)))
			if l2 == 0 {
			} else {
				base.MemoryCopy(m, x+d, l1, l2)
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
			*(*int32)(unsafe.Add(a, uint32(l0))) = P
			i = b + f
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		O = 0
	}
	return O
}
func Fn8789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, p, q, r, h, s, t, i int64
	var u, v, w, d, c, x, P, j, k, y, z, A, B, C, l, D int32
	var E, e, g, F, n, G, H, I, J, K, o, L, N, O int32
	f = base.I64_extend_i32_u(l2)
	b = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(b^-1) < uint64(f) {
		O = 3
	} else {
		u = 128
		p = b & 127
		q = 0
		v = base.B2i32(p == q)
		w = base.B2i32(b != q) & v
		if w != 0 {
			d = u
		} else {
			d = base.I32_wrap_i64(p)
		}
		c = u - d
		if uint32(c) < uint32(l2) {
			if d != 0 {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				g = *(*int32)(unsafe.Add(a, uint32(l0)))
				if c == 0 {
				} else {
					base.MemoryCopy(m, e+d, l1, c)
				}
				h = b + base.I64_extend_i32_u(c)
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
				*(*int32)(unsafe.Add(a, uint32(l0))) = g
				if h == 0 {
				} else {
					Fn8770(m, e, g)
					a = m.M
				}
				F = l1 + c
				n = l2 - c
				s = base.I64_extend_i32_u(n)
				t = s & 127
				if t == 0 {
					G = 128
				} else {
					G = base.I32_wrap_i64(t)
				}
				H = n - G
				I = H & -128
				J = n - I
				K = int32(uint32(H) >> 7)
				if K == 0 {
				} else {
					o = F
					L = K
					for {
						Fn8770(m, o, g)
						a = m.M
						N = L + -1
						if N != 0 {
							o = o + 128
							L = N
							continue
						}
						break
						break
					}
				}
				if J == 0 {
				} else {
					base.MemoryCopy(m, e, F+I, J)
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
				*(*int32)(unsafe.Add(a, uint32(l0))) = g
				i = h + s
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				k = *(*int32)(unsafe.Add(a, uint32(l0)))
				if v^w != 0 {
				} else {
					Fn8770(m, j, k)
					a = m.M
				}
				r = f & 127
				if r == 0 {
					y = 128
				} else {
					y = base.I32_wrap_i64(r)
				}
				z = l2 - y
				A = z & -128
				B = l2 - A
				C = int32(uint32(z) >> 7)
				if C == 0 {
				} else {
					l = l1
					D = C
					for {
						Fn8770(m, l, k)
						a = m.M
						E = D + -1
						if E != 0 {
							l = l + 128
							D = E
							continue
						}
						break
						break
					}
				}
				if B == 0 {
				} else {
					base.MemoryCopy(m, j, l1+A, B)
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
				*(*int32)(unsafe.Add(a, uint32(l0))) = k
				i = b + f
			}
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			P = *(*int32)(unsafe.Add(a, uint32(l0)))
			if l2 == 0 {
			} else {
				base.MemoryCopy(m, x+d, l1, l2)
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
			*(*int32)(unsafe.Add(a, uint32(l0))) = P
			i = b + f
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		O = 0
	}
	return O
}
func Fn8965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, b, o, p, f, i, q, r, k, j, N, O, s, c, P, Q int32
	var g, t, u, R, v, S, w, l, T, U, V, x, d, W, X, Y int32
	var Z, n, y, aa, z, ab, A, h, ac, B, C, D, E, F, ad, G int32
	var e, ae, af, H int32
	var ag, ah, I, J, K int64
	var ai float32
	_, _, _, _ = Q, X, ab, af
	if l1 == 0 {
		L = Fn8870(m, l0, l2, l3)
		a = m.M
		return L
	}
	if l2 == 0 {
		goto d
	}
	b = l0
e:
	o = *(*int32)(unsafe.Add(a, uint32(b+516)))
	if o != 0 {
		b = o
		goto e
	}
	p = l1 + -8
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	i = l2 - f
	if uint32(l2) <= uint32(f) {
		goto f
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(b+592)))
	if uint32(r^-1) < uint32(i) {
		j = q
		goto g
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b+608)))
	k = r + i
	if uint64(base.I64_extend_i32_u(k)) < uint64(ag) {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b+560)))
	ai = *(*float32)(unsafe.Add(a, uint32(b+604)))
	if base.F32_gt(base.F32_div(base.F32_convert_i32_u(k), base.F32_convert_i64_u(ah)), ai) == 0 {
		goto a
	}
	j = k
g:
	N = *(*int32)(unsafe.Add(a, uint32(b+600)))
	if N == 0 {
		H = q
		goto b
	}
	O = m.G0
	s = 48
	c = O - s
	m.G0 = c
	I = *(*int64)(unsafe.Add(a, uint32(b+560)))
	*(*int32)(unsafe.Add(a, uint32(c+40))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = j
	*(*int32)(unsafe.Add(a, uint32(c+24))) = j
	*(*int32)(unsafe.Add(a, uint32(c+20))) = i
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 43
	*(*float64)(unsafe.Add(a, uint32(c+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(j), base.F32_convert_i64_u(I)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = Fn9489(m, P, 17037889, c)
	a = m.M
	m.G0 = c + s
	return 0
b:
	return H
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	n = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, p, l2+8)
	a = m.M
	if n != 0 {
		goto h
	}
	return 0
f:
	if uint32(l2) <= 4294967287 {
		goto c
	}
	return 0
a:
	if uint32(l2) <= 4294967287 {
		goto c
	}
	return 0
d:
	g = l0
i:
	t = *(*int32)(unsafe.Add(a, uint32(g+516)))
	if t != 0 {
		g = t
		goto i
	}
	u = g + 592
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	v = l1 + -8
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	w = S + 8
	l = R - w
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	T = *(*int32)(unsafe.Add(a, uint32(g+600)))
	if !(uint32(T) < 2) {
		U = *(*int32)(unsafe.Add(a, uint32(g+596)))
		V = m.G0
		x = 48
		d = V - x
		m.G0 = d
		J = *(*int64)(unsafe.Add(a, uint32(g+560)))
		*(*int32)(unsafe.Add(a, uint32(d+40))) = l3
		*(*int32)(unsafe.Add(a, uint32(d+28))) = U
		*(*int32)(unsafe.Add(a, uint32(d+24))) = l
		*(*int32)(unsafe.Add(a, uint32(d+20))) = w
		*(*int32)(unsafe.Add(a, uint32(d+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(d+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(l), base.F32_convert_i64_u(J)))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
		*(*int32)(unsafe.Add(a, uint32(d))) = g
		W = *(*int32)(unsafe.Add(a, _consts[7]))
		X = Fn9489(m, W, 17037889, d)
		a = m.M
		m.G0 = d + x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[Y].(func(*base.Module, int32))(m, v)
	a = m.M
	return 0
h:
	y = b + 592
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	z = f - l2
	ab = base.B2i32(uint32(f) < uint32(l2))
	if uint32(f) < uint32(l2) {
		goto j
	}
	A = 0 - z
k:
	h = aa + A
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	ac = *(*int32)(unsafe.Add(a, uint32(b+600)))
	if uint32(ac) < 2 {
		goto l
	}
	if uint32(f) < uint32(l2) {
		goto m
	}
	B = z
n:
	C = b + 596
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(h) <= uint32(D) {
		E = D
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	E = h
o:
	if uint32(f) < uint32(l2) {
		goto p
	}
	F = 45
q:
	ad = m.G0
	G = 48
	e = ad - G
	m.G0 = e
	K = *(*int64)(unsafe.Add(a, uint32(b+560)))
	*(*int32)(unsafe.Add(a, uint32(e+40))) = l3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = E
	*(*int32)(unsafe.Add(a, uint32(e+24))) = h
	*(*int32)(unsafe.Add(a, uint32(e+20))) = B
	*(*int32)(unsafe.Add(a, uint32(e+16))) = F
	*(*float64)(unsafe.Add(a, uint32(e+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(h), base.F32_convert_i64_u(K)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	af = Fn9489(m, ae, 17037889, e)
	a = m.M
	m.G0 = e + G
l:
	*(*int32)(unsafe.Add(a, uint32(n))) = l2
	H = n + 8
	goto b
j:
	A = i
	goto k
m:
	B = i
	goto n
p:
	F = 43
	goto q
}
func Fn9112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, e, h, q, r, s, t, j, u, k, l, n, b, f, i, v int32
	var w, x, y, o, z, p, c, d int32
	g = l2 - l1
	if !(2 <= g) {
		return -1
	}
	e = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	switch h + -216 {
	case 0, 1, 2, 3:
		goto d
	case 4, 5, 6, 7:
		c = l1
		d = e
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto b
	case 39:
		goto h
	default:
	}
	if h != 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+r+72))))
	switch s + -6 {
	case 0:
		goto i
	case 1:
		goto d
	default:
		c = l1
		d = e
	case 16, 18:
		goto e
	case 23:
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	return d
j:
	b = l
	f = n
k:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	switch i + -216 {
	case 0, 1, 2, 3:
		goto f
	case 4, 5, 6, 7:
		c = b
		d = e
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto c
	case 39:
		goto l
	default:
	}
	if i != 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+w))))
	switch x + -6 {
	case 0:
		goto m
	case 1:
		goto f
	default:
		c = b
		d = e
		goto a
	case 3, 4, 5, 15, 24, 26, 30:
		goto n
	case 16, 18, 19, 20, 21:
		goto g
	case 23:
		goto c
	}
d:
	if 4 <= uint32(g) {
		c = l1
		d = e
		goto a
	}
	return -2
i:
	if g != 2 {
		c = l1
		d = e
		goto a
	}
	return -2
e:
	k = 2
	l = l1 + k
	n = l2 - l
	if k <= n {
		goto j
	}
	return -20
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[188]))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	u = *(*int32)(unsafe.Add(a, uint32(t<<5|int32(uint32(j)>>3)&28)+uint32(_consts[189])))
	if int32(uint32(u)>>(uint(j)%32))&1 == 0 {
		c = l1
		d = e
		goto a
	}
	goto e
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(q) <= 253 {
		goto b
	}
	c = l1
	d = e
	goto a
n:
	c = b
	d = 20
	goto a
f:
	if 4 <= uint32(f) {
		c = b
		d = e
		goto a
	}
	return -2
m:
	if f != 2 {
		c = b
		d = e
		goto a
	}
	return -2
o:
	return -20
g:
	p = f + -2
	if 1 < p {
		b = b + 2
		f = p
		goto k
	}
	goto o
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[190]))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	z = *(*int32)(unsafe.Add(a, uint32(y<<5|int32(uint32(o)>>3)&28)+uint32(_consts[189])))
	if int32(uint32(z)>>(uint(o)%32))&1 == 0 {
		c = b
		d = e
		goto a
	}
	goto g
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(v) <= 253 {
		goto c
	}
	c = b
	d = e
	goto a
}
func Fn9140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, e, h, s, t, u, v, j, k, w, l, n, o, b, f, i int32
	var x, y, z, A, p, q, B, r, c, d int32
	g = l2 - l1
	if !(2 <= g) {
		return -1
	}
	e = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch h + -216 {
	case 0, 1, 2, 3:
		goto d
	case 4, 5, 6, 7:
		c = l1
		d = e
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto b
	case 39:
		goto h
	default:
	}
	if h != 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+t+72))))
	switch u + -6 {
	case 0:
		goto i
	case 1:
		goto d
	default:
		c = l1
		d = e
	case 16, 18:
		goto e
	case 23:
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	return d
j:
	b = n
	f = o
k:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch i + -216 {
	case 0, 1, 2, 3:
		goto f
	case 4, 5, 6, 7:
		c = b
		d = e
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto c
	case 39:
		goto l
	default:
	}
	if i != 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+y))))
	switch z + -6 {
	case 0:
		goto m
	case 1:
		goto f
	default:
		c = b
		d = e
		goto a
	case 3, 4, 5, 15, 24, 26, 30:
		goto n
	case 16, 18, 19, 20, 21:
		goto g
	case 23:
		goto c
	}
d:
	if 4 <= uint32(g) {
		c = l1
		d = e
		goto a
	}
	return -2
i:
	if g != 2 {
		c = l1
		d = e
		goto a
	}
	return -2
e:
	l = 2
	n = l1 + l
	o = l2 - n
	if l <= o {
		goto j
	}
	return -20
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[188]))))
	j = 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	w = *(*int32)(unsafe.Add(a, uint32(v<<5|int32(uint32(k)>>3)&28)+uint32(_consts[189])))
	if int32(uint32(w)>>(uint(k)%32))&j == 0 {
		c = l1
		d = e
		goto a
	}
	goto e
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if uint32(s) <= 253 {
		goto b
	}
	c = l1
	d = e
	goto a
n:
	c = b
	d = 20
	goto a
f:
	if 4 <= uint32(f) {
		c = b
		d = e
		goto a
	}
	return -2
m:
	if f != 2 {
		c = b
		d = e
		goto a
	}
	return -2
o:
	return -20
g:
	r = f + -2
	if 1 < r {
		b = b + 2
		f = r
		goto k
	}
	goto o
c:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[190]))))
	p = 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b+p))))
	B = *(*int32)(unsafe.Add(a, uint32(A<<5|int32(uint32(q)>>3)&28)+uint32(_consts[189])))
	if int32(uint32(B)>>(uint(q)%32))&p == 0 {
		c = b
		d = e
		goto a
	}
	goto g
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if uint32(x) <= 253 {
		goto c
	}
	c = b
	d = e
	goto a
}
func Fn9291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L int64
	var N, p, q, u, i, j, d, O, v, w, x, e, f, P, y, z int32
	var A, g, h, r, B, k, l, C, Q, D, E, F, n, o, G, H int32
	var b, c, s, I, J, t, R, K, S int32
	if l2 == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	if L < 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(N) < 1000000000 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, _consts[10])) = 28
	return -1
b:
	if l1 == 0 {
		goto c
	}
	p = 0
	if l1 == 1 {
		B = p
		k = p
		l = p
		goto g
	}
	q = 0
	u = q
	i = q
	j = q
	d = l0
h:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O < 0 {
		e = i
		f = j
		goto d
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+4))))
	if v == 0 {
		e = i
		f = j
		goto d
	}
	w = v & 65023
	x = 0
	e = base.B2i32(w != x) | i
	f = base.B2i32(w == x) | j
d:
	P = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if P < 0 {
		g = e
		h = f
		goto e
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(d+12))))
	if y == 0 {
		g = e
		h = f
		goto e
	}
	z = y & 65023
	A = 0
	g = base.B2i32(z != A) | e
	h = base.B2i32(z == A) | f
e:
	r = u + 2
	if l1&-2 != r {
		u = r
		i = g
		j = h
		d = d + 16
		goto h
	}
	if l1&1 == 0 {
		n = g
		o = h
		goto a
	}
	B = r
	k = g
	l = h
g:
	C = l0 + B<<3
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if Q < 0 {
		n = k
		o = l
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if D == 0 {
		n = k
		o = l
		goto a
	}
	E = D & 65023
	F = 0
	n = base.B2i32(E != F) | k
	o = base.B2i32(E == F) | l
a:
	if o&1 == 0 {
		goto i
	}
	if n&1 == 0 {
		goto j
	}
i:
	G = l1 & 7
	if uint32(l1) < 8 {
		I = 0
		goto k
	}
	H = 0
	b = l0
l:
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(b+62))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+54))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+46))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+38))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+30))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+22))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(c)
	s = H + 8
	if l1&-8 != s {
		H = s
		b = b + 64
		goto l
	}
	if G == 0 {
		goto c
	}
	I = s
k:
	J = G
	t = I<<3 + l0 + 6
m:
	R = 0
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(R)
	K = J + -1
	if K != 0 {
		J = K
		t = t + 8
		goto m
	}
c:
	S = Fn9292(m, l0, l1, l2)
	a = m.M
	return S
j:
	*(*int32)(unsafe.Add(a, _consts[10])) = 52
	return -1
}
func Fn9320(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, R, c, E, S, d, T, U, V, i, p, q, W, j, F, k int32
	var G, X, e, Y, Z, aa, r, s, t, ab, l, H, n, I, ac, f int32
	var ad, ae, af, J, u, v, ag, h, K, o, L, ah, g, ai, aj, ak int32
	var N, w, al, x, O, y, P, Q, z, A, B, C, b int32
	var am, an, ao, ap int64
	D = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	E = c + 12
	S = m.G0
	d = S - 128
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	Fn9520(m, d, 0)
	a = m.M
	am = Fn9522(m, d, D, 1, 4294967295)
	a = m.M
	if E == D {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(d)+40))
	V = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(E))) = l0 + (T - U) + V
b:
	m.G0 = d + 128
	i = base.I32_wrap_i64(am)
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != l0 {
		goto c
	}
	b = 0
a:
	m.G0 = c + 16
	return b
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if q == 46 {
		goto d
	}
	if q != 0 {
		b = 0
		goto a
	}
d:
	W = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if !(uint32(W+-48) <= 9) {
		b = 0
		goto a
	}
	if q == 0 {
		goto e
	}
	j = 0
	F = 1
	k = p + F
	G = c + 12
	X = m.G0
	e = X - 128
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	Fn9520(m, e, 0)
	a = m.M
	an = Fn9522(m, e, j, F, 4294967295)
	a = m.M
	if G == j {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(G))) = k + (Y - Z) + aa
f:
	m.G0 = e + 128
	r = base.I32_wrap_i64(an)
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == k {
		b = j
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t == 46 {
		goto g
	}
	if t != 0 {
		b = j
		goto a
	}
g:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if 9 < uint32(ab+-48) {
		b = j
		goto a
	}
	if t != 0 {
		goto h
	}
	x = r
	O = i
i:
	y = x & 65535
	P = O
	Q = int32(uint32(x) >> 16)
j:
	z = P
	A = int32(uint32(y) >> 8)
	B = Q
	C = y & 255
k:
	if uint32(z) <= 255 {
		goto l
	}
	b = 0
	goto a
e:
	x = i & 16777215
	O = int32(uint32(i) >> 24)
	goto i
h:
	l = 0
	H = 1
	n = s + H
	I = c + 12
	ac = m.G0
	f = ac - 128
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = -1
	Fn9520(m, f, 0)
	a = m.M
	ao = Fn9522(m, f, l, H, 4294967295)
	a = m.M
	if I == l {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+40))
	af = *(*int32)(unsafe.Add(a, uint32(f)+104))
	*(*int32)(unsafe.Add(a, uint32(I))) = n + (ad - ae) + af
m:
	m.G0 = f + 128
	J = base.I32_wrap_i64(ao)
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == n {
		b = l
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if v == 46 {
		goto n
	}
	if v != 0 {
		b = l
		goto a
	}
n:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if 9 < uint32(ag+-48) {
		b = l
		goto a
	}
	if v == 0 {
		y = J
		P = i
		Q = r
		goto j
	}
	h = 0
	K = 1
	o = u + K
	L = c + 12
	ah = m.G0
	g = ah - 128
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = -1
	Fn9520(m, g, 0)
	a = m.M
	ap = Fn9522(m, g, h, K, 4294967295)
	a = m.M
	if L == h {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+104))
	*(*int32)(unsafe.Add(a, uint32(L))) = o + (ai - aj) + ak
o:
	m.G0 = g + 128
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N == o {
		b = h
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if w == 46 {
		goto p
	}
	if w != 0 {
		b = h
		goto a
	}
p:
	al = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 9 < uint32(al+-48) {
		b = h
		goto a
	}
	if w == 0 {
		z = i
		A = J
		B = r
		C = base.I32_wrap_i64(ap)
		goto k
	}
	b = h
	goto a
l:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(z)
	if !(uint32(B) <= 255) {
		b = 0
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(B)
	if !(uint32(A) <= 255) {
		b = 0
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(A)
	if 255 < uint32(C) {
		b = 0
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(C)
	b = 1
	goto a
}
func Fn9373(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var t, u, v, W, c, w, X, d, j, x, Y, e, k, y, Z, f int32
	var b, z, l, A, n, B, C, D, o, E, g, F, aa, G, H, I int32
	var J, h, ab, K, L, ac, N, p int32
	var O, P, Q, q, r, R, s, i, S, T, U, V int64
	_ = W
	t = -1
	if uint64(l0+-67908586878892801) < 18310926899920143615 {
		p = t
	} else {
		u = 3
		O = l0 + -951868800
		P = 86400
		Q = base.I64_div_s(O, P)
		q = O - Q*P
		r = q>>63 + Q
		R = 146097
		s = base.I64_div_s(r, R)
		i = r - s*R
		v = base.I32_wrap_i64(i)
		W = base.B2i32(i < 0)
		if i < 0 {
			c = v + 146097
		} else {
			c = v
		}
		w = 36524
		X = base.I32_div_u_s(c, w)
		if uint32(c+-146096) < uint32(w) {
			d = u
		} else {
			d = X
		}
		j = d*-36524 + c
		x = 1461
		Y = base.I32_div_s(j, x)
		if uint32(j+-36525) < uint32(x) {
			e = 24
		} else {
			e = Y
		}
		k = e*-1461 + j
		y = 365
		Z = base.I32_div_s(k, y)
		if uint32(k+-1460) < uint32(y) {
			f = u
		} else {
			f = Z
		}
		b = f*-365 + k
		S = base.I64_rem_s(r+3, int64(7))
		T = 32
		if i < 0 {
			U = (s<<(uint(T)%64) + -4294967296) >> (uint(T) % 64)
		} else {
			U = s
		}
		z = 0
		if f != 0 {
			l = z
		} else {
			if e != 0 {
				l = 1
			} else {
				l = base.B2i32(d == 0)
			}
		}
		A = 31
		if b < A {
			g = z
			F = b
		} else {
			n = 0
			B = A
			C = b
			for {
				D = n + 1
				o = C - B
				E = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[191]))))
				if E <= o {
					n = D
					B = E
					C = o
					continue
				}
				break
				break
			}
			g = D
			F = o
		}
		aa = base.B2i32(9 < uint32(g))
		V = U*400 + base.I64_extend_i32_s(e<<2+d*100+f) + base.I64_extend_i32_u(aa)
		if uint64(V+-2147483548) < 18446744069414584320 {
			p = t
		} else {
			if b < 306 {
				G = b + l + 59
			} else {
				G = b + -306
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+28)) = G
			H = base.I32_wrap_i64(S)
			if S < 0 {
				I = H + 7
			} else {
				I = H
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = I
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = F + 1
			J = base.I32_wrap_i64(q)
			if q < 0 {
				h = J + 86400
			} else {
				h = J
			}
			ab = base.I32_div_u_s(h, int32(3600))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(V) + 100
			K = 60
			L = base.I32_div_u_s(h, K)
			ac = base.I32_rem_u_s(L, K)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ac
			if 9 < uint32(g) {
				N = -10
			} else {
				N = 2
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = N + g
			*(*int32)(unsafe.Add(a, uint32(l1))) = h - L*60
			p = 0
		}
	}
	return p
}
func Fn9434(m *base.Module, l0 float64, l1 float64) float64 {
	var b, g, a, u, v, w, x, h, y, z, A, i, j, k, B, C int64
	var l, n, c, o, D, p, E int64
	var F, q, G, H, I, J, r, d, K, L, M, s, e, N, O, t int32
	var P, Q, f int32
	var R, S float64
	b = base.I64_reinterpret_f64(l1)
	g = b << 1
	if g == 0 {
		goto a
	}
	if base.F64_ne(l1, l1) != 0 {
		goto a
	}
	a = base.I64_reinterpret_f64(l0)
	F = 2047
	q = base.I32_wrap_i64(int64(uint64(a)>>52)) & F
	if q != F {
		goto e
	}
a:
	R = base.F64_mul(l0, l1)
	return base.F64_div(R, R)
e:
	u = a << 1
	if uint64(g) < uint64(u) {
		goto f
	}
	if u == g {
		goto g
	}
	S = l0
h:
	return S
f:
	G = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if q != 0 {
		goto i
	}
	H = 0
	v = a << 12
	if v < 0 {
		r = H
		goto j
	}
	w = v
	I = H
k:
	J = I + -1
	x = w << 1
	if -1 < x {
		w = x
		I = J
		goto k
	}
	r = J
j:
	h = a << (uint(base.I64_extend_i32_u(1-r)) % 64)
	d = r
l:
	if G != 0 {
		goto m
	}
	K = 0
	y = b << 12
	if y < 0 {
		s = K
		goto n
	}
	z = y
	L = K
o:
	M = L + -1
	A = z << 1
	if -1 < A {
		z = A
		L = M
		goto o
	}
	s = M
n:
	i = b << (uint(base.I64_extend_i32_u(1-s)) % 64)
	e = s
p:
	if d <= e {
		l = h
		t = d
		goto b
	}
	j = h
	N = d
q:
	k = j - i
	if k < 0 {
		B = j
		goto c
	}
	if k != 0 {
		B = k
		goto c
	}
	return base.F64_mul(l0, float64(0))
g:
	S = base.F64_mul(l0, float64(0))
	goto h
i:
	h = a&4503599627370495 | 4503599627370496
	d = q
	goto l
m:
	i = b&4503599627370495 | 4503599627370496
	e = G
	goto p
b:
	n = l - i
	if n < 0 {
		c = l
		goto d
	}
	if n != 0 {
		c = n
		goto d
	}
	return base.F64_mul(l0, float64(0))
r:
	l = C
	t = e
	goto b
c:
	C = B << 1
	O = N + -1
	if e < O {
		j = C
		N = O
		goto q
	}
	goto r
d:
	if 4503599627370495 < uint64(c) {
		p = c
		f = t
		goto s
	}
	o = c
	P = t
t:
	Q = P + -1
	D = o << 1
	if uint64(o) < 2251799813685248 {
		o = D
		P = Q
		goto t
	}
	p = D
	f = Q
s:
	if f < 1 {
		goto u
	}
	E = p + -4503599627370496 | base.I64_extend_i32_u(f)<<52
v:
	return base.F64_reinterpret_i64(E | a&int64(-9223372036854775807-1))
u:
	E = int64(uint64(p) >> (uint(base.I64_extend_i32_u(1-f)) % 64))
	goto v
}
func Fn9442(m *base.Module, l0 float64) float64 {
	var c, h int64
	var d, i, j, k, a, l, n, f, o, g, b, p float64
	var e int32
	c = base.I64_reinterpret_f64(l0)
	if 4601133429810003967 < c {
		goto d
	}
	if uint64(c) < 13830554455654793216 {
		goto e
	}
	if base.F64_eq(l0, float64(-1)) != 0 {
		p = math.Float64frombits(uint64(0xfff0000000000000))
		goto a
	}
	return base.F64_div(base.F64_sub(l0, l0), float64(0))
a:
	return p
b:
	f = base.F64_div(a, base.F64_add(a, float64(2)))
	o = base.F64_mul(a, base.F64_mul(a, float64(0.5)))
	g = base.F64_mul(f, f)
	b = base.F64_mul(g, g)
	p = base.F64_add(base.F64_mul(l, float64(0.6931471803691238)), base.F64_add(a, base.F64_sub(base.F64_add(base.F64_mul(f, base.F64_add(o, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(g, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), n), o)))
	goto a
c:
	d = base.F64_add(l0, float64(1))
	h = base.I64_reinterpret_f64(d)
	e = base.I32_wrap_i64(int64(uint64(h)>>32)) + 614242
	if 1129316351 < uint32(e) {
		j = float64(0)
		goto f
	}
	if 1074790399 < uint32(e) {
		goto g
	}
	i = base.F64_sub(l0, base.F64_add(d, float64(-1)))
h:
	j = base.F64_div(i, d)
f:
	k = base.F64_convert_i32_s(int32(uint32(e)>>20) + -1023)
	a = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(e&1048575+1072079006)<<32|h&4294967295), float64(-1))
	l = k
	n = base.F64_add(base.F64_mul(k, float64(1.9082149292705877e-10)), j)
	goto b
d:
	if uint64(c) <= 9218868437227405311 {
		goto c
	}
	return l0
e:
	if !(2034237440 <= uint32(base.I32_wrap_i64(int64(uint64(c)>>31)))) {
		return l0
	}
	if 13822319959671308288 <= uint64(c) {
		goto c
	}
	a = l0
	l = float64(0)
	n = float64(0)
	goto b
g:
	i = base.F64_add(base.F64_sub(l0, d), float64(1))
	goto h
}
func Fn9460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, p, F, G, s, d, H, h, I, J, K, at, au, av, L, N int32
	var aw, ax, ay, t, u, az, aA, aB, aC, O, n, P, Q, R, aD, e int32
	var q, S, b, T, U, V, W, X, aE, aF, aG, Y, Z, aH, aI, aJ int32
	var v, w, aK, aL, aM, aN, aa, l, x, r, aO, ab, ac, y, aP, f int32
	var o, z, c, ad, ae, i, af, ag, ah, aQ, aR, aS, ai, aj, aT, aU int32
	var aV, A, B, aW, aX, aY, aZ, ak, j, g, al, am, an, a0, a1, a2 int32
	var ao, ap, a3, a4, a5, C, D, a6, a7, a8, a9, aq, E, ba, ar, k int32
	as = m.G0
	p = as - 16
	m.G0 = p
	if l0 == 0 {
		goto m
	}
	if 4 <= uint32(l2) {
		goto n
	}
	ac = l0
	y = l2
o:
	if y == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = ac
	o = y
	z = aP
p:
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	ad = -128
	if uint32(ad) < uint32(c+ad) {
		goto q
	}
	if c != 0 {
		goto r
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	k = l2 - o
a:
	m.G0 = p + 16
	return k
n:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = l0
	q = l2
	S = aD
s:
	b = *(*int32)(unsafe.Add(a, uint32(S)))
	T = -128
	if uint32(T) < uint32(b+T) {
		goto t
	}
	if b != 0 {
		goto u
	}
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	k = l2 - q
	goto a
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		k = 0
		goto a
	}
	s = F + 4
	d = G
	H = 0
v:
	if uint32(d) < 128 {
		P = 1
		goto w
	}
	h = p + 12
	if h == 0 {
		O = 1
		goto g
	}
	if 127 < uint32(d) {
		goto x
	}
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(d)
	n = 1
b:
	if n == -1 {
		k = -1
		goto a
	}
	P = n
w:
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	R = P + H
	if Q != 0 {
		s = s + 4
		d = Q
		H = R
		goto v
	}
	k = R
	goto a
g:
	n = O
	goto b
x:
	I = *(*int32)(unsafe.Add(a, _consts[192]))
	if I != 0 {
		K = I
		goto y
	}
	J = 19950300
	*(*int32)(unsafe.Add(a, _consts[192])) = J
	K = J
y:
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	if at != 0 {
		goto z
	}
	if d&-128 == 57216 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 25
B:
	O = -1
	goto g
z:
	if 2047 < uint32(d) {
		goto C
	}
	au = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(au)
	av = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(av)
	n = 2
	goto b
A:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(d)
	n = 1
	goto b
C:
	if uint32(d) < 55296 {
		goto D
	}
	if d&-8192 != 57344 {
		goto E
	}
D:
	L = 63
	N = 128
	aw = d&L | N
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(aw)
	ax = int32(uint32(d)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ax)
	ay = int32(uint32(d)>>6)&L | N
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(ay)
	n = 3
	goto b
E:
	if !(1048575 < uint32(d+-65536)) {
		t = 63
		u = 128
		az = d&t | u
		*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(az)
		aA = int32(uint32(d)>>18) | 240
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aA)
		aB = int32(uint32(d)>>6)&t | u
		*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(aB)
		aC = int32(uint32(d)>>12)&t | u
		*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(aC)
		n = 4
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 25
	goto B
F:
	ac = x
	y = r
	goto o
h:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = aO + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	if 3 < uint32(r) {
		e = x
		q = r
		S = ab
		goto s
	}
	goto F
t:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(b)
	x = e + 1
	r = q + -1
	goto h
u:
	if e == 0 {
		aa = 1
		goto i
	}
	if 127 < uint32(b) {
		goto G
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(b)
	l = 1
c:
	if l == -1 {
		k = -1
		goto a
	}
	x = e + l
	r = q - l
	goto h
i:
	l = aa
	goto c
G:
	V = *(*int32)(unsafe.Add(a, _consts[192]))
	if V != 0 {
		X = V
		goto H
	}
	W = 19950300
	*(*int32)(unsafe.Add(a, _consts[192])) = W
	X = W
H:
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if aE != 0 {
		goto I
	}
	if b&-128 == 57216 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 25
K:
	aa = -1
	goto i
I:
	if 2047 < uint32(b) {
		goto L
	}
	aF = b&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aF)
	aG = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aG)
	l = 2
	goto c
J:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(b)
	l = 1
	goto c
L:
	if uint32(b) < 55296 {
		goto M
	}
	if b&-8192 != 57344 {
		goto N
	}
M:
	Y = 63
	Z = 128
	aH = b&Y | Z
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aH)
	aI = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aI)
	aJ = int32(uint32(b)>>6)&Y | Z
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aJ)
	l = 3
	goto c
N:
	if !(1048575 < uint32(b+-65536)) {
		v = 63
		w = 128
		aK = b&v | w
		*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(aK)
		aL = int32(uint32(b)>>18) | 240
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aL)
		aM = int32(uint32(b)>>6)&v | w
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aM)
		aN = int32(uint32(b)>>12)&v | w
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aN)
		l = 4
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 25
	goto K
f:
	k = l2
	goto a
j:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = ba + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	if E != 0 {
		f = aq
		o = E
		z = ar
		goto p
	}
	goto f
q:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(c)
	aq = f + 1
	E = o + -1
	goto j
r:
	i = p + 12
	if i == 0 {
		ak = 1
		goto k
	}
	if 127 < uint32(c) {
		goto O
	}
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(c)
	j = 1
d:
	if j == -1 {
		k = -1
		goto a
	}
	if uint32(j) <= uint32(o) {
		goto P
	}
	k = l2 - o
	goto a
k:
	j = ak
	goto d
O:
	af = *(*int32)(unsafe.Add(a, _consts[192]))
	if af != 0 {
		ah = af
		goto Q
	}
	ag = 19950300
	*(*int32)(unsafe.Add(a, _consts[192])) = ag
	ah = ag
Q:
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aQ != 0 {
		goto R
	}
	if c&-128 == 57216 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 25
T:
	ak = -1
	goto k
R:
	if 2047 < uint32(c) {
		goto U
	}
	aR = c&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(aR)
	aS = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aS)
	j = 2
	goto d
S:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(c)
	j = 1
	goto d
U:
	if uint32(c) < 55296 {
		goto V
	}
	if c&-8192 != 57344 {
		goto W
	}
V:
	ai = 63
	aj = 128
	aT = c&ai | aj
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(aT)
	aU = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aU)
	aV = int32(uint32(c)>>6)&ai | aj
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(aV)
	j = 3
	goto d
W:
	if !(1048575 < uint32(c+-65536)) {
		A = 63
		B = 128
		aW = c&A | B
		*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(aW)
		aX = int32(uint32(c)>>18) | 240
		*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aX)
		aY = int32(uint32(c)>>6)&A | B
		*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(aY)
		aZ = int32(uint32(c)>>12)&A | B
		*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(aZ)
		j = 4
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 25
	goto T
P:
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	if f == 0 {
		goto l
	}
	if 127 < uint32(g) {
		goto X
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(g)
e:
	aq = f + j
	E = o - j
	goto j
l:
	goto e
X:
	al = *(*int32)(unsafe.Add(a, _consts[192]))
	if al != 0 {
		an = al
		goto Y
	}
	am = 19950300
	*(*int32)(unsafe.Add(a, _consts[192])) = am
	an = am
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if a0 != 0 {
		goto Z
	}
	if g&-128 == 57216 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 25
ab:
	goto l
Z:
	if 2047 < uint32(g) {
		goto ac
	}
	a1 = g&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(a1)
	a2 = int32(uint32(g)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(a2)
	goto e
aa:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(g)
	goto e
ac:
	if uint32(g) < 55296 {
		goto ad
	}
	if g&-8192 != 57344 {
		goto ae
	}
ad:
	ao = 63
	ap = 128
	a3 = g&ao | ap
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(a3)
	a4 = int32(uint32(g)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(a4)
	a5 = int32(uint32(g)>>6)&ao | ap
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(a5)
	goto e
ae:
	if !(1048575 < uint32(g+-65536)) {
		C = 63
		D = 128
		a6 = g&C | D
		*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(a6)
		a7 = int32(uint32(g)>>18) | 240
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(a7)
		a8 = int32(uint32(g)>>6)&C | D
		*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(a8)
		a9 = int32(uint32(g)>>12)&C | D
		*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(a9)
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 25
	goto ab
}
func Fn9476(m *base.Module) {
	a := m.M
	var I, b, az, aA, aB, aC, w, f, x, J, o, K, L, j, N, y int32
	var O, P, p, Q, aD, aE, R, aF, aG, S, T, aH, U, aI, c, aJ int32
	var aK, aL, aM, z, g, A, V, q, W, X, k, Y, B, Z, aa, r int32
	var ab, aN, aO, ac, aP, aQ, ad, ae, aR, aS, d, aT, aU, aV, aW, C int32
	var h, D, af, s, ag, ah, l, ai, E, aj, ak, t, al, aX, aY, am int32
	var aZ, a0, an, ao, a1, a2, e, a3, a4, a5, a6, F, i, G, ap, u int32
	var aq, ar, n, as, H, at, au, v, av, a7, a8, aw, a9, ba, ax, ay int32
	var bb int32
	var bc, bd, be, bf int64
	_, _, _, _, _, _, _, _, _, _, _, _ = aC, aG, aM, aQ, aW, a0, a6, ba, bc, bd, be, bf
	I = *(*int32)(unsafe.Add(a, _consts[193]))
	if I == 0 {
		goto h
	}
	b = I
i:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az < 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[194]))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aA == 19951440 {
		goto j
	}
	aC = Fn9334(m, 19951440)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, _consts[195]))
	if aB&-1073741825 == w {
		goto a
	}
	f = b + 68
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x != 0 {
		goto k
	}
	J = w
l:
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if x == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	K = w | 1073741824
	if o != 0 {
		goto m
	}
	L = K
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if o == 0 {
		goto a
	}
	j = o
o:
	if j&1073741824 != 0 {
		P = j
		goto p
	}
	N = j | 1073741824
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y == j {
		goto q
	}
	O = y
r:
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if y != j {
		goto s
	}
	P = N
p:
	Fn9346(m, f, P, 1)
	a = m.M
s:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p != 0 {
		goto t
	}
	Q = K
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if p != 0 {
		j = p
		goto o
	}
a:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aD == aE {
		goto v
	}
	R = 0
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, b, R, R)
	a = m.M
v:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S == T {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bc = m.T0[aH].(func(*base.Module, int32, int64, int32) int64)(m, b, base.I64_extend_i32_s(S-T), 1)
	a = m.M
w:
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U != 0 {
		b = U
		goto i
	}
h:
	aI = 0
	c = *(*int32)(unsafe.Add(a, _consts[196]))
	if c == aI {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if aJ < 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, _consts[194]))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if aK == 19951440 {
		goto x
	}
	aM = Fn9334(m, 19951440)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, _consts[195]))
	if aL&-1073741825 == z {
		goto b
	}
	g = c + 68
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A != 0 {
		goto y
	}
	V = z
z:
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if A == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	W = z | 1073741824
	if q != 0 {
		goto A
	}
	X = W
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if q == 0 {
		goto b
	}
	k = q
C:
	if k&1073741824 != 0 {
		aa = k
		goto D
	}
	Y = k | 1073741824
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B == k {
		goto E
	}
	Z = B
F:
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if B != k {
		goto G
	}
	aa = Y
D:
	Fn9346(m, g, aa, 1)
	a = m.M
G:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r != 0 {
		goto H
	}
	ab = W
I:
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if r != 0 {
		k = r
		goto C
	}
b:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aN == aO {
		goto J
	}
	ac = 0
	aP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, ac)
	a = m.M
J:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad == ae {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bd = m.T0[aR].(func(*base.Module, int32, int64, int32) int64)(m, c, base.I64_extend_i32_s(ad-ae), 1)
	a = m.M
e:
	aS = 0
	d = *(*int32)(unsafe.Add(a, _consts[197]))
	if d == aS {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if aT < 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, _consts[194]))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if aU == 19951440 {
		goto K
	}
	aW = Fn9334(m, 19951440)
	a = m.M
K:
	C = *(*int32)(unsafe.Add(a, _consts[195]))
	if aV&-1073741825 == C {
		goto c
	}
	h = d + 68
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if D != 0 {
		goto L
	}
	af = C
M:
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if D == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = C | 1073741824
	if s != 0 {
		goto N
	}
	ah = ag
O:
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if s == 0 {
		goto c
	}
	l = s
P:
	if l&1073741824 != 0 {
		ak = l
		goto Q
	}
	ai = l | 1073741824
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E == l {
		goto R
	}
	aj = E
S:
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if E != l {
		goto T
	}
	ak = ai
Q:
	Fn9346(m, h, ak, 1)
	a = m.M
T:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t != 0 {
		goto U
	}
	al = ag
V:
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if t != 0 {
		l = t
		goto P
	}
c:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aX == aY {
		goto W
	}
	am = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, d, am, am)
	a = m.M
W:
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if an == ao {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	be = m.T0[a1].(func(*base.Module, int32, int64, int32) int64)(m, d, base.I64_extend_i32_s(an-ao), 1)
	a = m.M
f:
	a2 = 0
	e = *(*int32)(unsafe.Add(a, _consts[198]))
	if e == a2 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if a3 < 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[194]))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if a4 == 19951440 {
		goto X
	}
	a6 = Fn9334(m, 19951440)
	a = m.M
X:
	F = *(*int32)(unsafe.Add(a, _consts[195]))
	if a5&-1073741825 == F {
		goto d
	}
	i = e + 68
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G != 0 {
		goto Y
	}
	ap = F
Z:
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if G == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = F | 1073741824
	if u != 0 {
		goto aa
	}
	ar = aq
ab:
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if u == 0 {
		goto d
	}
	n = u
ac:
	if n&1073741824 != 0 {
		au = n
		goto ad
	}
	as = n | 1073741824
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if H == n {
		goto ae
	}
	at = H
af:
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if H != n {
		goto ag
	}
	au = as
ad:
	Fn9346(m, i, au, 1)
	a = m.M
ag:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v != 0 {
		goto ah
	}
	av = aq
ai:
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if v != 0 {
		n = v
		goto ac
	}
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a7 == a8 {
		goto aj
	}
	aw = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, e, aw, aw)
	a = m.M
aj:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ax == ay {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bf = m.T0[bb].(func(*base.Module, int32, int64, int32) int64)(m, e, base.I64_extend_i32_s(ax-ay), 1)
	a = m.M
g:
	return
k:
	J = x
	goto l
m:
	L = o
	goto n
q:
	O = N
	goto r
t:
	Q = p
	goto u
y:
	V = A
	goto z
A:
	X = q
	goto B
E:
	Z = Y
	goto F
H:
	ab = r
	goto I
L:
	af = D
	goto M
N:
	ah = s
	goto O
R:
	aj = ai
	goto S
U:
	al = t
	goto V
Y:
	ap = G
	goto Z
aa:
	ar = u
	goto ab
ae:
	at = as
	goto af
ah:
	av = v
	goto ai
}
