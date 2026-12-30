//go:build !arm64 && !amd64

package p94

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93"
	"math"
	"unsafe"
)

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
	R = Fn4137(m)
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
		S = Fn4137(m)
		a = m.M
		c = 0
		goto a
	}
	r = q + 12
	f = Fn4698(m, Q, r)
	a = m.M
	if f != 0 {
		goto l
	}
	T = Fn4137(m)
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
		a = 16887225
	case 1:
		a = 16887181
	case 4:
		a = 16962840
	case 5:
		a = 16886934
	case 6:
		a = 16894430
	case 7:
		a = 16784759
	case 8:
		a = 16887670
	case 9:
		a = 16887704
	case 10:
		a = 16887737
	case 11:
		a = 16886793
	case 12:
		a = 16886711
	case 13, 14:
		a = 16887142
	case 15:
		a = 16877875
	case 16:
		a = 16893180
	case 17, 19:
		a = 16886977
	case 18, 20:
		a = 16886957
	case 21:
		d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
		if d != 20198636 {
			if d != 20150632 {
				if d != 20150616 {
					if d == 20214836 {
						f = 16838183
					} else {
						f = 16894564
					}
					a = f
				} else {
					a = 16909273
				}
			} else {
				a = 16915469
			}
		} else {
			a = 16920033
		}
	case 22:
		a = 16913313
	case 23:
		a = 16789945
	case 24:
		a = 16950964
	case 25:
		a = 16922543
	case 26:
		a = 16788568
	case 27:
		a = 16924954
	default:
		h = *(*int32)(unsafe.Add(b, uint32(l0+20)))
		*(*int32)(unsafe.Add(b, uint32(c))) = e
		*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
		i = 0
		j = *(*int32)(unsafe.Add(b, _consts[0]))
		k = Fn4103(m, j, 17035891, c)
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto n
	}
	Fn4734(m, 16797950, 17037819)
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
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ap, 16915269)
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
	Fn3722(m, g)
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
	N = Fn759(m, aC)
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
	aT = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aT, 16860104)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aI = Fn3510(m, O, 1, aD, aE, aF, aG, aH)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 16916912
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = 16867267
	aX = m.G0
	o = aX - 16
	m.G0 = o
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aY == aa {
		goto G
	}
	aZ = Fn4117(m)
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
		aV = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, aV, 16860145)
		a = m.M
		f = aU
		goto c
	}
	b = Fn4698(m, aR, 36)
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
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	ax = Fn12620(m, l1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	if l2 != aw {
		ay = Fn12685(m, l2)
		a = m.M
		az = Fn12646(m, l2, 1, ay, P)
		a = m.M
	}
	aA = Fn12620(m, P)
	a = m.M
	Q = 0
	e = 100
	z = Q
	h = Q
t:
	d = Fn2360(m, z, e+h)
	a = m.M
	if d != 0 {
		goto u
	}
	Fn2361(m, z)
	a = m.M
	if c != 0 {
		goto v
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	return av
h:
	au = Fn2360(m, d, at+1)
	a = m.M
	if au != 0 {
		av = au
		goto g
	}
	Fn2361(m, d)
	a = m.M
	if c != 0 {
		goto w
	}
	Fn4734(m, 16956018, 17037819)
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
	Fn2361(m, d)
	a = m.M
	if c != 0 {
		goto y
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	b = d + h
z:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[7]))
	if aF == aE {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	if aG != aH {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	aJ = m.T0[aI].(func(*base.Module) int32)(m)
	a = m.M
j:
	R = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = R
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aK < R {
		goto A
	}
	aL = Fn12614(m, l0)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aM & -49
	if aL == 0 {
		goto k
	}
	Fn12615(m, l0)
	a = m.M
B:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aO < 0 {
		goto C
	}
	S = Fn12614(m, l0)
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
	A = Fn12674(m, j, 10, Y)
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
	Fn12615(m, l0)
	a = m.M
	G = l
m:
	ae = G
N:
	if ae != 0 {
		goto O
	}
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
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
	a0 = Fn12614(m, l0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a1 & -49
	if a0 == 0 {
		goto o
	}
	Fn12615(m, l0)
	a = m.M
S:
	goto i
T:
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = Fn1132(m, aB)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, aD)
	a = m.M
	return 0
v:
	Fn4781(m, c)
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
	Fn2361(m, d)
	a = m.M
	return 0
Y:
	if c == 0 {
		goto Z
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+8)))
	u = 0
	bc = Fn4829(m)
	a = m.M
	if bc == u {
		v = u
		goto e
	}
	bd = Fn4809(m)
	a = m.M
	if bb != bd {
		v = u
		goto e
	}
	be = *(*int32)(unsafe.Add(a, _consts[10]))
	if be == 0 {
		v = u
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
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
	Fn12615(m, l0)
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
	aa = Fn12623(m, l0)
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
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aY = Fn12614(m, l0)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aY == 0 {
		H = af
		goto n
	}
	Fn12615(m, l0)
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
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	I = n + 12
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if ag&16 == a3 {
		goto ac
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = a4 & -17
	Fn4219(m, n)
	a = m.M
ac:
	if ag&8 == 0 {
		goto q
	}
	a5 = Fn4282(m, n)
	a = m.M
	if 0 <= a5 {
		goto q
	}
	J = -1
r:
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, ba)
	a = m.M
	if 0 <= J {
		goto z
	}
	goto p
aa:
	Fn4781(m, c)
	a = m.M
	goto ab
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	a7 = Fn4829(m)
	a = m.M
	if a7 == 0 {
		goto s
	}
	a8 = Fn4809(m)
	a = m.M
	if a6 != a8 {
		goto s
	}
	a9 = Fn6924(m, n)
	a = m.M
	if !(0 <= a9) {
		J = -1
		goto r
	}
s:
	J = 0
	goto r
Z:
	Fn4734(m, 16950940, 17037819)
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
	bm = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, bm, 16900657)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, bn)
	a = m.M
	av = bl
	goto g
y:
	Fn4781(m, c)
	a = m.M
	goto af
ag:
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = Fn1132(m, bp)
	a = m.M
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, br)
	a = m.M
	return 0
w:
	Fn4781(m, c)
	a = m.M
	goto ag
}
func Fn568(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn3052(m, 16920368)
	a = m.M
	if c == j {
		goto d
	}
	Fn4107(m, h, C, c)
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
	Fn2144(m, c)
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
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	O = Fn4103(m, N, 16950226, d)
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
	if u != 20199428 {
		b = u
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, _consts[13])) = w
	if w != 0 {
		goto c
	}
	Fn2144(m, 20199428)
	a = m.M
c:
	x = Fn524(m, l0, l1, 0)
	a = m.M
	if x != 20199428 {
		b = x
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, _consts[13])) = z
	if z != 0 {
		goto a
	}
	Fn2144(m, 20199428)
	a = m.M
	goto a
}
func Fn645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, A, b, j, B, k, C, l, D, n, E, F, G, H, I, o int32
	var p, J, K, e, L, N, c, O, P, Q, R, f, q, S, r, s int32
	var t, g, u, v, w, h, x, T, y, U, z, V, W, X, d, Y int32
	var Z int32
	_, _ = I, K
	i = 0
	A = m.G0
	b = A - 96
	m.G0 = b
	j = -1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	B = Fn516(m, l0, b+52, i)
	a = m.M
	if B != 0 {
		goto c
	}
	k = 0
	C = Fn516(m, l1, b+8, k)
	a = m.M
	if C == k {
		goto d
	}
c:
	l = 4
	D = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	n = 12
	E = *(*int32)(unsafe.Add(a, uint32(D+n)))
	F = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	G = *(*int32)(unsafe.Add(a, uint32(F+n)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	H = *(*int32)(unsafe.Add(a, _consts[12]))
	I = Fn4103(m, H, 16856033, b)
	a = m.M
	d = i
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == -1 {
		goto e
	}
	Fn515(m, b+52)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Z == -1 {
		goto f
	}
	Fn515(m, b+8)
	a = m.M
f:
	m.G0 = b + 96
	return d
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if !(o <= 2147483630-p) {
		J = *(*int32)(unsafe.Add(a, _consts[1]))
		K = Fn1132(m, J)
		a = m.M
		d = 0
		goto a
	}
	e = p + o
	if !(-1 < e) {
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, N, 16907705)
		a = m.M
		d = L
		goto a
	}
	c = Fn2147(m, 20152128)
	a = m.M
	if c == 0 {
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 0
	if -1 < e {
		goto g
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, P, 16907759)
	a = m.M
	g = O
b:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = g
	if g != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u <= 1073741823 {
		goto i
	}
	d = 0
	goto a
g:
	if e == 0 {
		g = 20268832
		goto b
	}
	if !(uint32(e) < 2147483631) {
		Q = 0
		R = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, R, 16928966)
		a = m.M
		g = Q
		goto b
	}
	f = Fn2372(m, e+17)
	a = m.M
	if f == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20154224
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = q + 1
k:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = e
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(f+e+16))) = uint8(S)
	s = f
l:
	t = s
m:
	g = t
	goto b
j:
	r = Fn4137(m)
	a = m.M
	if r != 0 {
		s = r
		goto l
	}
	t = 0
	goto m
h:
	w = 16
	h = g + w
	*(*int32)(unsafe.Add(a, uint32(c+20))) = h
	*(*int32)(unsafe.Add(a, uint32(c+w))) = h
	x = 8
	T = *(*int32)(unsafe.Add(a, uint32(g+x)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = T
	*(*int32)(unsafe.Add(a, uint32(c+x))) = e
	if h == 0 {
		d = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	base.MemoryCopy(m, h, U, y)
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if z == 0 {
		d = c
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+16)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, V+W, X, z)
	d = c
	goto a
i:
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		d = 0
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = 0
	goto a
}
func Fn662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, e, c, V, v, w, b, W, X, Y, Z, i, x, aa, y, z int32
	var A, j, B, q, C, D, r, E, ab, s, F, G, H, I, ac, ad int32
	var ae, af, ag, ah, ai, J, g, n, K, f, t, l, o, h, aj, ak int32
	var al, L, am, an, N, ao, O, ap, P, aq, Q, ar, as, p, at, R int32
	var u, S, T, k, au, d int32
	_, _ = ag, ar
	U = m.G0
	e = U - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
	if l3 != l0 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if -1 < c {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, V, 16907705)
	a = m.M
	d = -1
a:
	m.G0 = e + 48
	return d
j:
	if l3 != 0 {
		goto l
	}
	H = 0
	J = H
	g = H
m:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < n {
		goto n
	}
	K = n
o:
	if l1 < 0 {
		goto p
	}
	f = K
q:
	if f < l2 {
		goto r
	}
	t = f
s:
	if t < n {
		goto t
	}
	l = n
u:
	o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = g + (f - l)
	if -1 < h {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aj < 1 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, ak, 16946906)
	a = m.M
	k = -1
b:
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if au == -1 {
		d = k
		goto a
	}
	Fn515(m, e+4)
	a = m.M
	d = k
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(l3+20)))
	w = -1
	b = Fn2147(m, 20152128)
	a = m.M
	if b == 0 {
		d = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	if -1 < c {
		goto x
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, X, 16907759)
	a = m.M
	j = W
c:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	if j != 0 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		d = w
		goto a
	}
	q = -1
	C = B + q
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		d = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = q
	goto a
x:
	if c == 0 {
		j = 20268832
		goto c
	}
	if !(uint32(c) < 2147483631) {
		Y = 0
		Z = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, Z, 16928966)
		a = m.M
		j = Y
		goto c
	}
	i = Fn2372(m, c+17)
	a = m.M
	if i == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20154224
	x = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < x {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = x + 1
A:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = c
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(i+c+16))) = uint8(aa)
	z = i
B:
	A = z
C:
	j = A
	goto c
z:
	y = Fn4137(m)
	a = m.M
	if y != 0 {
		z = y
		goto B
	}
	A = 0
	goto C
y:
	D = 16
	r = j + D
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	*(*int32)(unsafe.Add(a, uint32(b+D))) = r
	E = 8
	ab = *(*int32)(unsafe.Add(a, uint32(j+E)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+E))) = c
	if v == 0 {
		goto d
	}
	if c == 0 {
		goto d
	}
	if c == 0 {
		goto d
	}
	base.MemoryCopy(m, r, v, c)
d:
	s = Fn662(m, l0, l1, l2, b)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		d = s
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		d = s
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = s
	goto a
l:
	I = 0
	ac = Fn516(m, l3, e+4, I)
	a = m.M
	if ac != I {
		ad = *(*int32)(unsafe.Add(a, uint32(l3+4)))
		ae = *(*int32)(unsafe.Add(a, uint32(ad+12)))
		*(*int32)(unsafe.Add(a, uint32(e))) = ae
		af = *(*int32)(unsafe.Add(a, _consts[12]))
		ag = Fn4103(m, af, 16856063, e)
		a = m.M
		d = -1
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = ah
	g = ai
	goto m
n:
	K = l1
	goto o
p:
	f = 0
	goto q
r:
	t = l2
	goto s
t:
	l = t
	goto u
f:
	if g < 1 {
		goto g
	}
	if g == 0 {
		goto g
	}
	base.MemoryCopy(m, T+f, J, g)
g:
	k = S
	goto b
v:
	if h == 0 {
		u = o
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Q <= 2147483630-h {
		goto D
	}
	ar = Fn4137(m)
	a = m.M
	k = -1
	goto b
w:
	if f != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = o - h
h:
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	an = Fn644(m, l0, am+h)
	a = m.M
	if -1 < an {
		P = 0
		goto i
	}
	if f != 0 {
		goto F
	}
	N = l0 + 20
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + h
	k = -1
	goto b
E:
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = al - l
	if L == 0 {
		goto h
	}
	base.MemoryCopy(m, o+f+g, o+l, L)
	goto h
i:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	S = P
	T = aq
	goto f
F:
	O = l0 + 8
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + h
	P = -1
	goto i
e:
	S = 0
	T = u
	goto f
D:
	as = Fn644(m, l0, Q+h)
	a = m.M
	if !(0 <= as) {
		k = -1
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = at - (g + f)
	if R == 0 {
		u = p
		goto e
	}
	base.MemoryCopy(m, p+f+g, p+l, R)
	u = p
	goto e
}
func Fn704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if l1 != 20198636 {
		goto o
	}
	b = 17053423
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
	if l1 == 20198636 {
		goto w
	}
	Fn515(m, s+4)
	a = m.M
w:
	i = T - o
	if -1 < i {
		goto x
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bc, 16907705)
	a = m.M
	j = bb
a:
	m.G0 = s + 48
	return j
o:
	ac = 0
	aU = Fn516(m, l1, s+4, ac)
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
	d = Fn2147(m, 20152128)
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
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, be, 16907759)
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
		r = 20268832
		goto i
	}
	if !(uint32(i) < 2147483631) {
		bf = 0
		bg = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, bg, 16928966)
		a = m.M
		r = bf
		goto i
	}
	q = Fn2372(m, i+17)
	a = m.M
	if q == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20154224
	aK = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aK {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aK + 1
J:
	Fn2197(m, q)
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
	aL = Fn4137(m)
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
	Fn2144(m, d)
	a = m.M
	j = 0
	goto a
}
func Fn826(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = Fn516(m, l1, b, y)
	a = m.M
	if Y != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 0 {
		goto g
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aa, 16862115)
	a = m.M
	s = Z
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if av == 0 {
		goto h
	}
	Fn515(m, b)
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
	Fn2197(m, q)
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
	d = Fn761(m, i, z, ab, t, H, 1)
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
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 20268832
	K = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < K {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = K + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20268832
	s = c
	goto d
p:
	c = 0
	goto k
i:
	A = Fn4222(m, 20216096, 3)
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
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ai, 16907759)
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
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ao, 16907759)
	a = m.M
	k = an
c:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = k
	S = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2144(m, c)
	a = m.M
	goto a
q:
	if i == 0 {
		goto u
	}
	if d == 1 {
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		j = aj*24 + 20268852
		goto b
	}
u:
	if d == 0 {
		j = 20268832
		goto b
	}
	if !(uint32(d) < 2147483631) {
		ak = 0
		al = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, al, 16928966)
		a = m.M
		j = ak
		goto b
	}
	f = Fn2372(m, d+17)
	a = m.M
	if f == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20154224
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = L + 1
w:
	Fn2197(m, f)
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
	N = Fn4137(m)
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
		k = ap*24 + 20268852
		goto c
	}
y:
	if e == 0 {
		k = 20268832
		goto c
	}
	if !(uint32(e) < 2147483631) {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, ar, 16928966)
		a = m.M
		k = aq
		goto c
	}
	g = Fn2372(m, e+17)
	a = m.M
	if g == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20154224
	Q = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < Q {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = Q + 1
A:
	Fn2197(m, g)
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
	R = Fn4137(m)
	a = m.M
	if R != 0 {
		n = R
		goto B
	}
	x = 0
	goto f
}
func Fn833(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = Fn516(m, l1, b, y)
	a = m.M
	if Y != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 0 {
		goto g
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aa, 16862115)
	a = m.M
	s = Z
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if av == 0 {
		goto h
	}
	Fn515(m, b)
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
	Fn2197(m, q)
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
	d = Fn761(m, i, z, ab, t, H, 2)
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 20268832
	J = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = J + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 20268832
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
	A = Fn4222(m, 20216096, 3)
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
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ai, 16907759)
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
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ao, 16907759)
	a = m.M
	k = an
c:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = k
	S = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2144(m, c)
	a = m.M
	goto a
q:
	if i == 0 {
		goto u
	}
	if d == 1 {
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		j = aj*24 + 20268852
		goto b
	}
u:
	if d == 0 {
		j = 20268832
		goto b
	}
	if !(uint32(d) < 2147483631) {
		ak = 0
		al = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, al, 16928966)
		a = m.M
		j = ak
		goto b
	}
	f = Fn2372(m, d+17)
	a = m.M
	if f == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20154224
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = L + 1
w:
	Fn2197(m, f)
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
	N = Fn4137(m)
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
		k = ap*24 + 20268852
		goto c
	}
y:
	if e == 0 {
		k = 20268832
		goto c
	}
	if !(uint32(e) < 2147483631) {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, ar, 16928966)
		a = m.M
		k = aq
		goto c
	}
	g = Fn2372(m, e+17)
	a = m.M
	if g == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20154224
	Q = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < Q {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = Q + 1
A:
	Fn2197(m, g)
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
	R = Fn4137(m)
	a = m.M
	if R != 0 {
		n = R
		goto B
	}
	x = 0
	goto f
}
func Fn1092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, f, b, L, t, u, N, O, P, Q, R, g, v, S, T, w int32
	var o, U, i, h, V, c, j, W, p, x, X, Y, Z, y, z, q int32
	var A, aa, ab, e, k, B, C, l, ac, D, ad, E, F, G, ae, H int32
	var af, r, ag, ah, ai, aj, ak, I, s, al, n, J, d int32
	_, _, _, _, _, _ = Q, X, Y, aa, ab, ak
	K = m.G0
	f = K - 32
	m.G0 = f
	b = Fn2628(m, l1, 20280836)
	a = m.M
	if b != 20198636 {
		goto f
	}
	L = 0
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, _consts[20])) = u
	if u != 0 {
		goto c
	}
	Fn2144(m, 20198636)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = Fn4103(m, P, 16926650, f)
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	U = Fn850(m, g, b, o, o, o)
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
	Fn2144(m, b)
	a = m.M
	d = k
	goto a
g:
	l = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aj = *(*int32)(unsafe.Add(a, _consts[12]))
	ak = Fn4103(m, aj, 16926650, f+16)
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
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if b == p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	X = Fn4108(m, g, x, 16878702, c+16)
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
	Fn2144(m, h)
	a = m.M
e:
	q = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if b == q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	aa = Fn4133(m, g, A, 16797469, c+48)
	a = m.M
	e = q
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	Y = Fn4108(m, g, x, 16878656, c)
	a = m.M
	e = p
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	ab = Fn4133(m, g, A, 16797426, c+32)
	a = m.M
	e = q
	goto b
l:
	I = Fn565(m, l1)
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
func Fn1214(m *base.Module, l0 int32) int32 {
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
	B = *(*int32)(unsafe.Add(a, _consts[21]))
	i = B
a:
	m.G0 = b + 64
	return i
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	e = Fn2152(m, C)
	a = m.M
	if e == 0 {
		i = 0
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	d = Fn2152(m, D)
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
	Fn2144(m, e)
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
	Fn2144(m, d)
	a = m.M
	i = c
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 16801820
		E = 0
		F = *(*int32)(unsafe.Add(a, _consts[12]))
		G = Fn4103(m, F, 16797031, b)
		a = m.M
		c = E
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(j+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if I&8 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16801820
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16841824
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[12]))
		L = Fn4103(m, K, 16859100, b+16)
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
	Fn2994(m, o)
	a = m.M
	P = Fn3065(m, o, 16970608, n)
	a = m.M
	if -1 < P {
		goto g
	}
	Fn2998(m, g+12)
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
	Fn2994(m, t)
	a = m.M
	S = Fn3065(m, t, 16970554, s)
	a = m.M
	if q < S {
		goto i
	}
	Fn2998(m, h+12)
	a = m.M
	u = 0
j:
	m.G0 = h + 48
	c = u
	goto c
g:
	Q = Fn3011(m, g+12)
	a = m.M
	p = Q
	goto h
i:
	T = Fn3011(m, h+12)
	a = m.M
	u = T
	goto j
}
func Fn1451(m *base.Module, l0 int32) {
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
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[22]))))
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
					*(*int32)(unsafe.Add(a, uint32(b))) = 16968605
					V = m.G0
					r = 16
					e = V - r
					m.G0 = e
					*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
					Fn4120(m, 16875422, b, 0)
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
				Fn3367(m, l0)
				a = m.M
			}
			ad = Fn1452(m, l0)
			a = m.M
			h = *(*int32)(unsafe.Add(a, uint32(l0+24)))
			B = *(*int32)(unsafe.Add(a, uint32(h)))
			if 1073741823 < B {
			} else {
				C = B + -1
				*(*int32)(unsafe.Add(a, uint32(h))) = C
				if C != 0 {
				} else {
					Fn2144(m, h)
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
					Fn2144(m, i)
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
					Fn2144(m, j)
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
			Fn2375(m, l0+(H<<17>>31-base.B2i32(H&24 != 0))<<3)
			a = m.M
		}
	}
	m.G0 = b + 16
	return
}
func Fn1454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1526(m *base.Module, l0 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ab = Fn850(m, f, c, q, q, q)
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
	C = Fn2162(m, B, d, 2)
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
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	ae = Fn4108(m, f, x, 16878702, b+16)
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
	Fn2144(m, g)
	a = m.M
i:
	s = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == s {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	ah = Fn4133(m, f, A, 16797469, b+48)
	a = m.M
	e = s
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	af = Fn4108(m, f, x, 16878656, b)
	a = m.M
	e = r
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	ai = Fn4133(m, f, A, 16797426, b+32)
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
	Fn2144(m, d)
	a = m.M
	p = u
	goto c
h:
	t = 0
	aj = *(*int32)(unsafe.Add(a, _consts[23]))
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if J == t {
		K = t
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = al
r:
	am = Fn4118(m, K, aj)
	a = m.M
	if am == 0 {
		goto d
	}
	L = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2144(m, l)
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
	Fn2144(m, n)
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
	Fn2144(m, o)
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
	Fn2144(m, j)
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
	Fn2144(m, k)
	a = m.M
	goto b
}
func Fn1621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, z, e, h, b, i, j, l, n, A, o, k, d, p, q, f int32
	var r, s, t, g, u, B, C, v, D, w, x, y int32
	var E, F int64
	_ = C
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(uint32(l1) < uint32(c)) {
		z = *(*int32)(unsafe.Add(a, _consts[24]))
		Fn4116(m, z, 16929323)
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
	Fn2144(m, h)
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
	u = Fn2364(m, e, g<<2)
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
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = Fn1132(m, B)
	a = m.M
	goto a
	goto a
}
func Fn1837(m *base.Module, l0 int32) int32 {
	a := m.M
	var bD, b, r, bE, aq, H, I, ar, as, at, J, au, bF, av, K, L int32
	var bG, bH, aw, o, bI, bJ, bK, ax, N, k, ay, s, t, bL, bM, az int32
	var c, aA, aB, aC, bN, aD, aE, aF, aG, aH, O, aI, bO, aJ, bP, u int32
	var v, e, P, aK, bQ, w, x, bR, bS, aL, l, aM, aN, aO, aP, Q int32
	var aQ, bT, aR, bU, R, S, aS, aT, bV, aU, bW, aV, aW, n, aX, y int32
	var z, bX, bY, aY, d, aZ, a0, a1, bZ, a2, a3, a4, a5, a6, T, a7 int32
	var b0, a8, b1, A, a9, ba, bb, bc, U, b2, b3, f, V, W, b4, bd int32
	var b5, be, b6, bf, bg, b7, b8, p, B, X, b9, bh, ca, C, Y, bi int32
	var bj, cb, D, Z, bk, bl, cc, aa, ab, ac, h, bm, ad, cd, bn, ae int32
	var bo, af, bp, ag, bq, br, bs, ah, ce, cf, g, ai, aj, cg, bt, ch int32
	var bu, ci, bv, bw, cj, ck, q, E, ak, cl, bx, cm, F, al, by, bz int32
	var cn, G, am, bA, bB, co, an, ao, ap, i, bC, j int32
	_, _ = bG, bK
	bD = m.G0
	b = bD - 16
	m.G0 = b
	if l0 == 0 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r == 20193232 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r+84)))
	if bE&536870912 != 0 {
		goto d
	}
	aq = 20193232
	H = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if H != 0 {
		goto t
	}
	I = r
u:
	if I != aq {
		goto v
	}
	L = 1
h:
	if L != 0 {
		goto d
	}
s:
	bG = 0
	bH = m.G0
	aw = 16
	o = bH - aw
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o))) = 16960634
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 3914
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = Fn4108(m, bI, bJ, 16879944, o)
	a = m.M
	m.G0 = o + aw
	j = 0
a:
	m.G0 = b + 16
	return j
d:
	ax = 0
	N = l0 + 8
	k = *(*int32)(unsafe.Add(a, uint32(N)))
	if -1 < k {
		goto w
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	u = 0
i:
	if u == 0 {
		j = ax
		goto a
	}
	v = k
	e = u
x:
	if v < 1 {
		goto j
	}
	P = 0
	aK = v
y:
	bQ = 0
	w = *(*int32)(unsafe.Add(a, _consts[16]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[25])))
	if x == bQ {
		goto z
	}
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[25]))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[26]))) = bS + -1
	Fn2197(m, x)
	a = m.M
	l = x
A:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	base.MemoryFill(m, l+16, int32(0), int32(8))
	aM = *(*int32)(unsafe.Add(a, _consts[16]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+3836)))
	aO = aN + 4
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	Q = l + -8
	*(*int32)(unsafe.Add(a, uint32(aP))) = Q
	aQ = l + -4
	bT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP | bT&3
	aR = aM + 3824
	bU = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bU + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN
	*(*int32)(unsafe.Add(a, uint32(aO))) = Q
	R = l
B:
	if R != 0 {
		goto C
	}
	S = 0
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		j = S
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		j = S
		goto a
	}
	Fn2144(m, e)
	a = m.M
	j = S
	goto a
e:
	L = K
	goto h
t:
	as = 0
	at = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if at < 1 {
		K = as
		goto e
	}
	J = H + 16
	au = at
D:
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if bF == aq {
		goto E
	}
	av = au + -1
	if av == 0 {
		K = as
		goto e
	}
	J = J + 4
	au = av
	goto D
F:
	K = 0
	goto e
v:
	ar = *(*int32)(unsafe.Add(a, uint32(I+128)))
	if ar != 0 {
		I = ar
		goto u
	}
	goto F
E:
	L = 1
	goto h
w:
	ay = 0
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27])))
	if t == ay {
		goto G
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27]))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28]))) = bM + -1
	Fn2197(m, t)
	a = m.M
	c = t
H:
	if k != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
J:
	aE = *(*int32)(unsafe.Add(a, _consts[16]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+3836)))
	aG = aF + 4
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	O = c + -8
	*(*int32)(unsafe.Add(a, uint32(aH))) = O
	aI = c + -4
	bO = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH | bO&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = k
	*(*int32)(unsafe.Add(a, uint32(c+8))) = k
	aJ = aE + 3824
	bP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bP + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG))) = O
	u = c
	goto i
k:
	u = aD
	goto i
G:
	az = Fn4220(m, 20187664)
	a = m.M
	if az == 0 {
		aD = ay
		goto k
	}
	c = az
	goto H
I:
	aA = Fn2363(m, k, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aA
	if aA != 0 {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto l
	}
	Fn2144(m, c)
	a = m.M
l:
	bN = Fn4137(m)
	a = m.M
	aD = bN
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	a9 = b + 12
	ba = b + 8
	bb = 4
	bc = b + bb
	U = *(*int32)(unsafe.Add(a, uint32(l0+bb)))
	if U == 20193232 {
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(U+84)))
	if b2&536870912 != 0 {
		goto f
	}
	b3 = Fn2627(m, U, 20193232)
	a = m.M
	if b3 != 0 {
		goto f
	}
	bm = 0
L:
	if bm == 0 {
		goto M
	}
	ad = 0
N:
	cd = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bn = *(*int32)(unsafe.Add(a, uint32(cd+ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bo {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bo + 1
O:
	*(*int32)(unsafe.Add(a, uint32(bn+16))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bp {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bp + 1
P:
	*(*int32)(unsafe.Add(a, uint32(bn+20))) = af
	ag = 4
	bq = b + 12
	br = b + 8
	bs = b + ag
	ah = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	if ah == 20193232 {
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ah+84)))
	if ce&536870912 != 0 {
		goto g
	}
	cf = Fn2627(m, ah, 20193232)
	a = m.M
	if cf != 0 {
		goto g
	}
	bC = 0
Q:
	if bC != 0 {
		ad = ad + ag
		goto N
	}
M:
	j = e
	goto a
j:
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	if v == bW {
		goto K
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto m
	}
	Fn2144(m, e)
	a = m.M
m:
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	if -1 < n {
		goto R
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	A = 0
n:
	if A != 0 {
		v = n
		e = A
		goto x
	}
	j = ax
	goto a
C:
	bV = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(bV+P))) = R
	aU = aK + -1
	if aU != 0 {
		P = P + 4
		aK = aU
		goto y
	}
	goto j
S:
	R = 0
	goto B
z:
	aL = Fn4222(m, 20216096, 2)
	a = m.M
	if aL != 0 {
		l = aL
		goto A
	}
	goto S
R:
	aX = 0
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27])))
	if z == aX {
		goto T
	}
	bX = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27]))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[28]))) = bY + -1
	Fn2197(m, z)
	a = m.M
	d = z
U:
	if n != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
W:
	a3 = *(*int32)(unsafe.Add(a, _consts[16]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+3836)))
	a5 = a4 + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	T = d + -8
	*(*int32)(unsafe.Add(a, uint32(a6))) = T
	a7 = d + -4
	b0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 | b0&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = n
	*(*int32)(unsafe.Add(a, uint32(d+8))) = n
	a8 = a3 + 3824
	b1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = a4
	*(*int32)(unsafe.Add(a, uint32(a5))) = T
	A = d
	goto n
o:
	A = a2
	goto n
T:
	aY = Fn4220(m, 20187664)
	a = m.M
	if aY == 0 {
		a2 = aX
		goto o
	}
	d = aY
	goto U
V:
	aZ = Fn2363(m, n, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aZ
	if aZ != 0 {
		goto W
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto p
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto p
	}
	Fn2144(m, d)
	a = m.M
p:
	bZ = Fn4137(m)
	a = m.M
	a2 = bZ
	goto o
f:
	f = *(*int32)(unsafe.Add(a, uint32(a9)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if V == 0 {
		goto X
	}
	W = 0
	if f < W {
		h = W
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b4 <= f {
		h = W
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(bd+5))))
	be = V + 4
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bf = 2
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(be+b6<<(uint(bf)%32)+f))))
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(int64(bd)+int64(int32(1)<<(uint(b5)%32)))+bg<<3+20)))
	b8 = *(*int32)(unsafe.Add(a, uint32(be+bg<<(uint(bf)%32))))
	aa = f
	ab = b8
	ac = b7
q:
	*(*int32)(unsafe.Add(a, uint32(a9))) = aa + 1
	if ba == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ac
Y:
	if bc == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ab
Z:
	h = 1
b:
	bm = h
	goto L
X:
	p = 0
	if f < p {
		h = p
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	X = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if X <= f {
		h = p
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(B+5))))
	bh = int32(int64(B)+int64(int32(1)<<(uint(b9)%32))) + 20
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(B+6))))
	if ca == 0 {
		goto aa
	}
	C = bh + f<<3
	Y = f
ab:
	bi = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if bi != 0 {
		goto ac
	}
	bj = Y + 1
	if X != bj {
		C = C + 8
		Y = bj
		goto ab
	}
	h = p
	goto b
aa:
	D = bh + f*12
	Z = f
ad:
	bk = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if bk != 0 {
		goto ae
	}
	bl = Z + 1
	if X != bl {
		D = D + 12
		Z = bl
		goto ad
	}
	h = p
	goto b
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	aa = Y
	ab = bi
	ac = cb
	goto q
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aa = Z
	ab = bk
	ac = cc
	goto q
g:
	g = *(*int32)(unsafe.Add(a, uint32(bq)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ai == 0 {
		goto af
	}
	aj = 0
	if g < aj {
		i = aj
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cg <= g {
		i = aj
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(bt+5))))
	bu = ai + 4
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bv = 2
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bu+ci<<(uint(bv)%32)+g))))
	cj = *(*int32)(unsafe.Add(a, uint32(int32(int64(bt)+int64(int32(1)<<(uint(ch)%32)))+bw<<3+20)))
	ck = *(*int32)(unsafe.Add(a, uint32(bu+bw<<(uint(bv)%32))))
	an = g
	ao = ck
	ap = cj
r:
	*(*int32)(unsafe.Add(a, uint32(bq))) = an + 1
	if br == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ap
ag:
	if bs == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ao
ah:
	i = 1
c:
	bC = i
	goto Q
af:
	q = 0
	if g < q {
		i = q
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	ak = *(*int32)(unsafe.Add(a, uint32(E+16)))
	if ak <= g {
		i = q
		goto c
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(E+5))))
	bx = int32(int64(E)+int64(int32(1)<<(uint(cl)%32))) + 20
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(E+6))))
	if cm == 0 {
		goto ai
	}
	F = bx + g<<3
	al = g
aj:
	by = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if by != 0 {
		goto ak
	}
	bz = al + 1
	if ak != bz {
		F = F + 8
		al = bz
		goto aj
	}
	i = q
	goto c
ai:
	G = bx + g*12
	am = g
al:
	bA = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if bA != 0 {
		goto am
	}
	bB = am + 1
	if ak != bB {
		G = G + 12
		am = bB
		goto al
	}
	i = q
	goto c
ak:
	cn = *(*int32)(unsafe.Add(a, uint32(F)))
	an = al
	ao = by
	ap = cn
	goto r
am:
	co = *(*int32)(unsafe.Add(a, uint32(G+4)))
	an = am
	ao = bA
	ap = co
	goto r
}
func Fn1897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if j == 20193232 {
		goto n
	}
	E = 20193232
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
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	if l2 != 0 {
		goto s
	}
	Fn4116(m, K, 16879578)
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
	if aF != 20225472 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if N != -1 {
		z = N
		goto i
	}
u:
	O = Fn2165(m, l1)
	a = m.M
	if O != -1 {
		z = O
		goto i
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	P = aH + 88
	c = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aG
	aI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	if aI == Q {
		goto v
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2144(m, k)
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 16960634
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 7373
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = Fn4108(m, aC, aD, 16879944, f)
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
	Fn4116(m, K, 16792923)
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
	if aT != 20225472 {
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ak != -1 {
		D = ak
		goto j
	}
B:
	al = Fn2165(m, l1)
	a = m.M
	if al != -1 {
		D = al
		goto j
	}
	d = Fn4125(m)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	if aU == am {
		goto C
	}
	Fn4105(m, d)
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
	Fn2144(m, l1)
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
	Fn2144(m, l2)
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
	if A == 20193232 {
		goto E
	}
	aQ = Fn2627(m, A, 20193232)
	a = m.M
	if aQ == 0 {
		goto F
	}
E:
	aR = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aR, 16879578)
	a = m.M
	g = -1
c:
	m.G0 = l + 16
	b = g
	goto a
v:
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if s != 20193232 {
		goto G
	}
	ab = 17036955
	ac = Q
H:
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	aN = Fn4103(m, ac, ab, e)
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
	Fn2144(m, c)
	a = m.M
	b = y
	goto a
G:
	U = 20193232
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
	aa = 17036996
M:
	aM = *(*int32)(unsafe.Add(a, _consts[12]))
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
	aa = 17036955
	goto M
D:
	B = Fn1781(m, l0, l1, z, l+12)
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
	Fn4112(m, l1)
	a = m.M
	g = af
	goto c
F:
	Fn4147(m, 16960634, 2946)
	a = m.M
	g = -1
	goto c
R:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if ah == 0 {
		goto S
	}
	Fn1789(m, ah, 2, l0, l1, 0)
	a = m.M
S:
	Fn1815(m, l0, z, B, ag)
	a = m.M
	g = 0
	goto c
j:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aY != 20193444 {
		goto T
	}
	aZ = Fn1805(m, l0, l1, D, l2)
	a = m.M
	i = aZ
	goto b
C:
	an = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if an != 20193232 {
		goto U
	}
	ap = 17036955
	aq = am
V:
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	aX = Fn4103(m, aq, ap, h)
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
	Fn2144(m, d)
	a = m.M
	goto f
U:
	aV = Fn2627(m, an, 20193232)
	a = m.M
	if aV != 0 {
		goto W
	}
	ao = 17036996
X:
	aW = *(*int32)(unsafe.Add(a, _consts[12]))
	ap = ao
	aq = aW
	goto V
W:
	ao = 17036955
	goto X
T:
	a0 = Fn1806(m, l0, l1, D, l2)
	a = m.M
	i = a0
	goto b
}
func Fn2042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	A = Fn4244(m, l1, l2, g, l3, 20196708, g, 1, g, g, i+12)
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
	if j == 20198636 {
		f = u
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+87))))
	if Z&16 == 0 {
		goto m
	}
	b = Fn3114(m, j, i+8)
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
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ag, 16867040)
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
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aq, 16798968)
	a = m.M
	d = ap
	goto a
m:
	ah = m.G0
	e = ah - 16
	m.G0 = e
	ai = *(*int32)(unsafe.Add(a, _consts[12]))
	if j != 20198636 {
		goto s
	}
	P = 16920033
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17047653
	*(*int32)(unsafe.Add(a, uint32(e))) = 16840964
	al = Fn4103(m, ai, 16847981, e)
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
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aw, 17050383)
	a = m.M
	d = av
	goto a
d:
	y = 0
	R = l0 + 36
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	c = Fn743(m, ax, y)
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
	aB = Fn2004(m, T, l0+28, aA, q)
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
	Fn2144(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	aC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29])))
	if aC != 0 {
		goto C
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29]))) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30]))) = c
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
	aF = Fn744(m, c, aE)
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
	Fn2365(m, c)
	a = m.M
	goto j
}
func Fn2158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, q, c, r, O, P, Q, R, S, h, d, s, t, i, T, u int32
	var U, v, w, j, e, f, x, k, l, V, y, z, n, W, A, X int32
	var B, C, Y, Z, D, aa, ab, o, E, p, ac, ad, F, ae, G, af int32
	var H, ag, I, g, J, K, L, b int32
	_ = S
	N = m.G0
	q = 16
	c = N - q
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if O&q != 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	S = Fn4103(m, R, 17044123, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
d:
	b = -1
a:
	m.G0 = c + 16
	return b
g:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	b = L
	goto a
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(h+72)))
	if d != 131 {
		goto h
	}
	s = 1
	t = Fn2161(m, l0, l1, 0, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	if t != 0 {
		b = s
		goto a
	}
	i = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if u == i {
		v = i
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = U
i:
	if v != 0 {
		goto j
	}
	w = i
k:
	b = w
	goto a
h:
	if d != 977 {
		goto l
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	e = Fn2676(m, l0, l1, c+12)
	a = m.M
	if e == 1 {
		k = j
		goto b
	}
	if e&1 != 0 {
		goto m
	}
	l = e
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V == 0 {
		E = l
		goto e
	}
	b = j
	goto a
j:
	w = -1
	goto k
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto d
e:
	if E == 0 {
		goto p
	}
	b = 1
	goto a
l:
	if d != 963 {
		goto q
	}
	y = 1
	z = Fn2117(m, l0, l1, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	if z != 0 {
		b = y
		goto a
	}
	n = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if A == n {
		B = n
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(A+4)))
	B = X
r:
	if B != 0 {
		goto s
	}
	C = n
t:
	b = C
	goto a
b:
	l = k
	goto n
m:
	f = e & -2
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		k = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
	k = f
	goto b
q:
	if d == 0 {
		goto u
	}
	Y = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	o = Y
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	E = o
	goto e
s:
	C = -1
	goto t
u:
	Z = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if Z == 0 {
		goto g
	}
	D = Fn3114(m, l1, 0)
	a = m.M
	if D == 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h+32)))
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, l0, D)
	a = m.M
	o = ab
	goto v
p:
	p = 0
	ac = *(*int32)(unsafe.Add(a, _consts[31]))
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if F == p {
		G = p
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = ae
w:
	af = Fn4118(m, G, ac)
	a = m.M
	if af == 0 {
		goto d
	}
	H = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	I = ag + 88
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	if g == H {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	b = p
	goto a
}
func Fn2240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, N, d, w, x, O, n, o, P, y, z, Q, p, A, R, B int32
	var f, q, C, c, D, S, b, T, E, r, F, U, s, V, W, X int32
	var Y, Z, aa, e, G, ab, g int32
	var H, I, J, ac, ad, h, t, ae, i, j, K, af, ag, u, ah, k int64
	var l, L, ai, aj int64
	_, _, _, _, _, _, _, _ = O, P, V, W, X, Y, Z, aa
	v = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = v
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l1))) = H
	if uint32(l0+-2049) < 4294965248 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[32]))
	if 2048 < uint32(w+l0) {
		goto b
	}
	x = l0 + 15
	if 2048 < uint32(w+x) {
		goto b
	}
	O = 0
	n = *(*int32)(unsafe.Add(a, _consts[32]))
	o = n + x
	*(*int32)(unsafe.Add(a, _consts[32])) = o
	if uint32(o) < 2049 {
		goto f
	}
	P = 0
	y = *(*int32)(unsafe.Add(a, _consts[32]))
	if y == o {
		goto g
	}
	z = y
h:
	*(*int32)(unsafe.Add(a, _consts[32])) = z
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l1))) = J
i:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if R != 0 {
		goto j
	}
	B = 4096
k:
	f = B
c:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(q)
	C = -1
	if uint32(l0) < uint32(f^C) {
		goto l
	}
	c = l0
m:
	D = d + 14
	S = m.G0
	b = S - 32
	m.G0 = b
	if c != 0 {
		goto n
	}
	e = 0
d:
	m.G0 = b + 32
	if e != 0 {
		goto o
	}
	g = 0
a:
	m.G0 = d + 16
	return g
e:
	if l0 == 0 {
		g = v
		goto a
	}
	if uint32(l0) < 524288 {
		goto i
	}
	if 2097152 <= uint32(l0) {
		goto p
	}
	f = 65536
	goto c
f:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l1))) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l1+14))) = uint8(Q)
	p = (n+15)&-16 + 20517248
	if l0 == 0 {
		goto q
	}
	base.MemoryFill(m, p, int32(0), l0)
q:
	if p == 0 {
		goto b
	}
	g = p
	goto a
g:
	z = n
	goto h
p:
	if !(8388608 <= uint32(l0)) {
		f = 262144
		goto c
	}
	if uint32(l0) < 33554432 {
		goto r
	}
	A = 4194304
s:
	f = A
	goto c
r:
	A = 1048576
	goto s
j:
	B = 65536
	goto k
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 3
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_extend_i32_u(G)<<48 | aj<<32 | 1099511627776
	if G != 0 {
		g = e
		goto a
	}
	if l0 == 0 {
		goto t
	}
	base.MemoryFill(m, e, int32(0), l0)
t:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l1+14))) = uint8(ab)
	g = e
	goto a
l:
	c = (l0 + f + C) & (q - f)
	goto m
n:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(T)
	E = 1
	r = Fn2253(m, c, c, E, c, c, d+15, D, b+28)
	a = m.M
	if r == 0 {
		goto u
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = F
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	Fn2254(m, 17059022, b)
	a = m.M
u:
	U = 0
	ac = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, _consts[34])) = ac + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s == U {
		e = s
		goto d
	}
	V = 0
	ad = *(*int64)(unsafe.Add(a, _consts[35]))
	h = base.I64_extend_i32_u(c)
	t = ad + h
	*(*int64)(unsafe.Add(a, _consts[35])) = t
	ae = *(*int64)(unsafe.Add(a, _consts[36]))
	i = ae
v:
	if t <= i {
		goto w
	}
	W = 0
	j = *(*int64)(unsafe.Add(a, _consts[36]))
	if j == i {
		goto x
	}
	K = j
y:
	*(*int64)(unsafe.Add(a, _consts[36])) = K
	if j != i {
		i = j
		goto v
	}
w:
	X = 0
	af = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, _consts[37])) = af + h
	Y = 0
	ag = *(*int64)(unsafe.Add(a, _consts[38]))
	u = ag + h
	*(*int64)(unsafe.Add(a, _consts[38])) = u
	ah = *(*int64)(unsafe.Add(a, _consts[39]))
	k = ah
z:
	if u <= k {
		goto A
	}
	Z = 0
	l = *(*int64)(unsafe.Add(a, _consts[39]))
	if l == k {
		goto B
	}
	L = l
C:
	*(*int64)(unsafe.Add(a, _consts[39])) = L
	if l != k {
		k = l
		goto z
	}
A:
	aa = 0
	ai = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, _consts[40])) = ai + h
	e = s
	goto d
x:
	K = t
	goto y
B:
	L = u
	goto C
}
func Fn2447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if t == 20213584 {
		goto m
	}
	if t == 20214160 {
		goto m
	}
	av = 20213584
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
	aC = 20214160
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
		return 20199428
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
		s = 20199428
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
	bY = Fn2163(m, h)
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
	Fn2144(m, h)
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
	b2 = 20150632
ad:
	return b2
v:
	au = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if au == 20213584 {
		goto p
	}
	if au == 20214160 {
		goto p
	}
	cX = Fn2627(m, au, 20213584)
	a = m.M
	if cX != 0 {
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cZ = Fn2627(m, cY, 20214160)
	a = m.M
	if cZ == 0 {
		goto ae
	}
p:
	c0 = Fn2448(m, l1, l0)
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
	return 20150632
R:
	bA = 12
	cI = *(*int32)(unsafe.Add(a, uint32(l0+bA)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l1+bA)))
	if cI < cJ {
		goto af
	}
	return 20150632
S:
	cx = m.G0
	ak = cx - 16
	m.G0 = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if al == 20213584 {
		goto h
	}
	if al == 20214160 {
		goto h
	}
	cy = Fn2627(m, al, 20213584)
	a = m.M
	if cy != 0 {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cA = Fn2627(m, cz, 20214160)
	a = m.M
	if cA != 0 {
		goto h
	}
	p = Fn2484(m, l0, l1)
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
	if w == 20213584 {
		goto i
	}
	if w == 20214160 {
		goto i
	}
	aX = 20213584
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
	a4 = 20214160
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
	h = 20199428
	goto g
T:
	aI = 20150632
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
	if R == 20213584 {
		goto j
	}
	if R == 20214160 {
		goto j
	}
	b8 = Fn2627(m, R, 20213584)
	a = m.M
	if b8 != 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ca = Fn2627(m, b9, 20214160)
	a = m.M
	if ca != 0 {
		goto j
	}
	n = Fn2484(m, l0, l1)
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
	i = 20150632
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
	Fn2144(m, n)
	a = m.M
A:
	cd = Fn600(m, base.B2i32(cb == cc))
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
	i = 20150616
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
	if c != 20214372 {
		goto au
	}
at:
	aS = S + 1
	if aS <= aR {
		v = v + 8
		S = aS
		goto as
	}
	i = 20150616
	goto c
au:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
av:
	ch = *(*int32)(unsafe.Add(a, uint32(v+4)))
	T = Fn2442(m, l1, c, ch, Q+12)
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
	Fn2144(m, c)
	a = m.M
B:
	if T != 0 {
		goto aw
	}
	aW = 20150632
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
	ba = 20150632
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
	if ag == 20213584 {
		goto k
	}
	if ag == 20214160 {
		goto k
	}
	cn = Fn2627(m, ag, 20213584)
	a = m.M
	if cn != 0 {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cp = Fn2627(m, co, 20214160)
	a = m.M
	if cp != 0 {
		goto k
	}
	o = Fn2484(m, l0, l1)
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
	g = 20150632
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
	Fn2144(m, o)
	a = m.M
D:
	cs = Fn600(m, base.B2i32(cq == cr))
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
	g = 20150616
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
	if d != 20214372 {
		goto aN
	}
aM:
	bk = ah + 1
	if bk <= bj {
		y = y + 8
		ah = bk
		goto aL
	}
	g = 20150616
	goto d
aN:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bl + 1
aO:
	cw = *(*int32)(unsafe.Add(a, uint32(y+4)))
	ai = Fn2442(m, l1, d, cw, af+12)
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
	Fn2144(m, d)
	a = m.M
E:
	if ai != 0 {
		goto aP
	}
	bo = 20150632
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
	j = 20150632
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
	Fn2144(m, p)
	a = m.M
F:
	cD = Fn600(m, base.B2i32(cB == cC))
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
	j = 20150616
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
	if e != 20214372 {
		goto aZ
	}
aY:
	bv = am + 1
	if bv <= bu {
		A = A + 8
		am = bv
		goto aX
	}
	j = 20150616
	goto b
aZ:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bw + 1
a0:
	cH = *(*int32)(unsafe.Add(a, uint32(A+4)))
	an = Fn2442(m, l1, e, cH, ak+12)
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
	Fn2144(m, e)
	a = m.M
G:
	if an != 0 {
		goto a1
	}
	bz = 20150632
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
	if aq == 20213584 {
		goto l
	}
	if aq == 20214160 {
		goto l
	}
	cL = Fn2627(m, aq, 20213584)
	a = m.M
	if cL != 0 {
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cN = Fn2627(m, cM, 20214160)
	a = m.M
	if cN != 0 {
		goto l
	}
	q = Fn2484(m, l0, l1)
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
	k = 20150632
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
	Fn2144(m, q)
	a = m.M
H:
	cQ = Fn600(m, base.B2i32(cO == cP))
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
	k = 20150616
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
	if f != 20214372 {
		goto bc
	}
bb:
	bH = ar + 1
	if bH <= bG {
		C = C + 8
		ar = bH
		goto ba
	}
	k = 20150616
	goto e
bc:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bI + 1
bd:
	cU = *(*int32)(unsafe.Add(a, uint32(C+4)))
	as = Fn2442(m, l1, f, cU, ap+12)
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
	Fn2144(m, f)
	a = m.M
I:
	if as != 0 {
		goto be
	}
	bL = 20150632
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
	b = Fn571(m, l1)
	a = m.M
	if b == D {
		l = D
		goto a
	}
bi:
	r = Fn572(m, b)
	a = m.M
	if r == 0 {
		goto bj
	}
	bN = Fn2502(m, l0, r)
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
	Fn2144(m, r)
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
	Fn2144(m, b)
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
	Fn2144(m, b)
	a = m.M
K:
	c1 = Fn4117(m)
	a = m.M
	if c1 != 0 {
		goto bl
	}
	bX = 20150616
bm:
	l = bX
	goto a
bn:
	bS = 20150632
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
	Fn2144(m, b)
	a = m.M
	E = 20150632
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
	b2 = 20150616
	goto ad
}
func Fn2461(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, s, k, t, u, v, w, Z, aa, x, y, ab, ac, z, l, n int32
	var ad, c, ae, A, h, af, ag, b, B, o, ah, C, ai, aj, ak, D int32
	var al, am, an, i, E, F, G, H, I, J, K, L, d, e, ao, N int32
	var ap, aq, O, P, Q, p, R, ar, q, r, f, S, as, at, au, T int32
	var U, av, V, W, X, aw, ax, ay, Y, az, aA, j int32
	g = 0
	s = 20214160
	k = *(*int32)(unsafe.Add(a, _consts[41]))
	t = 1
	u = int32(uint32(k)>>14)&t + base.B2i32(k&24 != g)
	v = 3
	w = u << (uint(v) % 32)
	Z = *(*int32)(unsafe.Add(a, _consts[42]))
	aa = *(*int32)(unsafe.Add(a, _consts[43]))
	x = (Z + aa*t + v) & -4
	if k&4 == g {
		l = x
		goto g
	}
	y = *(*int32)(unsafe.Add(a, _consts[44]))
	ab = *(*int32)(unsafe.Add(a, uint32(y+16)))
	ac = *(*int32)(unsafe.Add(a, uint32(y+12)))
	z = ab + ac
	l = x + z<<2 + (z+3)&-4 + 4
g:
	n = Fn2372(m, l+w)
	a = m.M
	if n != 0 {
		goto h
	}
	ad = Fn4137(m)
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
	if o == 20213584 {
		goto b
	}
	if o == 20214160 {
		goto b
	}
	ah = Fn2627(m, o, 20213584)
	a = m.M
	if ah != 0 {
		goto b
	}
	C = l0 + 4
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	aj = Fn2627(m, ai, 20214160)
	a = m.M
	if aj == 0 {
		goto j
	}
b:
	ak = Fn2476(m, b, l0)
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
	Fn2144(m, b)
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
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if ae&64 == 0 {
		goto l
	}
	Fn4218(m, c)
	a = m.M
l:
	A = l + -8
	if A == 0 {
		goto m
	}
	base.MemoryFill(m, c+8, int32(0), A)
m:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = s
	h = *(*int32)(unsafe.Add(a, _consts[46]))
	af = *(*int32)(unsafe.Add(a, _consts[43]))
	if af != 0 {
		goto n
	}
	if 1073741823 < h {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = h + 1
o:
	Fn2197(m, c)
	a = m.M
p:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if ag&4 == 0 {
		goto q
	}
	Fn1893(m, c, s)
	a = m.M
q:
	b = c
	goto i
n:
	if 1073741823 < h {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = h + 1
r:
	Fn2197(m, c)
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
	if aq != 20214160 {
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
	if f != 20214372 {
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
	if D == 20190240 {
		al = Fn2477(m, b, l0)
		a = m.M
		i = al
		goto c
	}
	if D == 20193232 {
		am = Fn2477(m, b, l0)
		a = m.M
		i = am
		goto c
	}
	an = Fn2478(m, b, l0)
	a = m.M
	i = an
	goto c
v:
	as = Fn4217(m, f)
	a = m.M
	if as == 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if at != 20216096 {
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
func Fn2618(m *base.Module, l0 int32) {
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
			H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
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
			I = Fn1785(m, e, b+12, f, b+8, f)
			a = m.M
			if I == 0 {
			} else {
				for {
					J = *(*int32)(unsafe.Add(a, uint32(b)+8))
					c = *(*int32)(unsafe.Add(a, uint32(J+8)))
					if c == 20198636 {
					} else {
						g = *(*int32)(unsafe.Add(a, uint32(c)))
						if g < 1 {
						} else {
							if 1073741823 < uint32(g) {
							} else {
								*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
							}
							Fn2618(m, c)
							a = m.M
							r = *(*int32)(unsafe.Add(a, uint32(c)))
							if 1073741823 < r {
							} else {
								s = r + -1
								*(*int32)(unsafe.Add(a, uint32(c))) = s
								if s != 0 {
								} else {
									Fn2144(m, c)
									a = m.M
								}
							}
						}
					}
					t = 0
					K = Fn1785(m, e, b+12, t, b+8, t)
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
							Fn4120(m, 16981885, b, 0)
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
			*(*int32)(unsafe.Add(a, uint32(R+A&4095<<2)+uint32(_consts[48]))) = Q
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
func Fn2820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, d, e, b, K, L, N, O, j, k, g, l, n, P, Q, o int32
	var p, c, q, R, r, S, s, t, u, v, w, h, x, T, y, U int32
	var z, A, B, C, D, E, F, G, i, H, I, f int32
	_ = N
	J = m.G0
	d = J - 16
	m.G0 = d
	e = Fn1648(m, l2)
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
	b = Fn2720(m, 20277196, d+8, 2)
	a = m.M
	if b == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if K == 20196468 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	N = Fn4103(m, L, 16972855, d)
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
	Fn2144(m, b)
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
	Fn2144(m, e)
	a = m.M
	f = I
	goto a
g:
	O = Fn516(m, b, l1, l2)
	a = m.M
	if O < 0 {
		goto c
	}
	j = 20217908
	k = 0
	g = *(*int32)(unsafe.Add(a, _consts[49]))
	l = *(*int32)(unsafe.Add(a, _consts[50]))
	if g&4 == k {
		p = l
		goto i
	}
	n = *(*int32)(unsafe.Add(a, _consts[51]))
	P = *(*int32)(unsafe.Add(a, uint32(n+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(n+12)))
	o = P + Q
	p = l + o<<2 + (o+3)&-4 + 4
i:
	c = Fn4221(m, p, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != k))<<3)
	a = m.M
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = j
	q = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = q + 1
j:
	Fn2197(m, c)
	a = m.M
	R = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if R&4 == 0 {
		goto d
	}
	Fn1893(m, c, j)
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
	Fn2144(m, b)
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
func Fn2889(m *base.Module, l0 int32) {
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
				Fn2144(m, b)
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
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
				Fn2144(m, f)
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
				Fn2144(m, g)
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
			Fn2144(m, i)
			a = m.M
		}
	}
	return
}
func Fn3169(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, H, I, J, ar, K, f, as, i, at, j, au, L, k, av, p int32
	var d, N, O, P, Q, q, R, S, T, r, U, V, aw, g, e, ax int32
	var s, t, u, v, W, X, Y, Z, aa, l, ab, ac, ay, b, ad, ae int32
	var n, w, x, af, ag, ah, y, ai, z, A, aj, ak, al, am, B, C int32
	var D, E, an, ao, F, G, ap, c, az, aA, aq, o int32
	_ = ax
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	H = h & 32
	I = int32(uint32(h)>>2) & 7
	if I != 1 {
		goto g
	}
	if H == 0 {
		goto h
	}
	if h&64 != 0 {
		goto i
	}
	J = 28
j:
	K = l0 + J
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1&3 == 0 {
		d = l1
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if as != 0 {
		goto l
	}
	e = l1 - l1
m:
	ax = base.B2i32(uint32(f) < uint32(e))
	if uint32(f) < uint32(e) {
		goto n
	}
	s = e
o:
	t = 0
	if s == t {
		l = t
		goto f
	}
	u = K
	v = l1
	W = s
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if X != Y {
		goto q
	}
	Z = 1
	aa = W + -1
	if aa != 0 {
		u = u + Z
		v = v + Z
		W = aa
		goto p
	}
	l = t
f:
	if l == 0 {
		goto r
	}
	return l>>31 | 1
g:
	if H == 0 {
		goto s
	}
	if h&64 != 0 {
		goto t
	}
	ac = 28
u:
	b = l0 + ac
v:
	switch I + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am != 0 {
		goto y
	}
	c = 0
b:
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if az == c {
		goto z
	}
	return 1
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	K = ar
	goto k
i:
	J = 20
	goto j
r:
	if uint32(f) <= uint32(e) {
		goto A
	}
	return 1
c:
	e = g - l1
	goto m
a:
	N = d + -5
	O = d + -4
B:
	P = 4
	Q = N + P
	q = O + P
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = q
		goto B
	}
	T = Q
	r = q
C:
	U = 1
	V = T + U
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aw != 0 {
		T = V
		r = r + U
		goto C
	}
	g = V
	goto c
l:
	i = l1 + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if at == 0 {
		g = i
		goto c
	}
	j = l1 + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if au == 0 {
		g = j
		goto c
	}
	L = 3
	k = l1 + L
	if k&L == 0 {
		d = k
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if av == 0 {
		g = k
		goto c
	}
	p = l1 + 4
	if p&3 != 0 {
		g = p
		goto c
	}
	d = p
	goto a
n:
	s = f
	goto o
q:
	l = X - Y
	goto f
A:
	if uint32(f) < uint32(e) {
		goto D
	}
	ab = 0
E:
	return ab
D:
	ab = -1
	goto E
s:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = ay
	goto v
t:
	ac = 20
	goto u
d:
	return o
e:
	if uint32(G) < uint32(F) {
		goto F
	}
	ap = 1
G:
	return ap
H:
	F = x
	G = w & 255
	goto e
x:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if ah != 0 {
		goto I
	}
	c = 0
	goto b
w:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ad == 0 {
		c = 0
		goto b
	}
	ae = 1
	n = 0
	w = ad
J:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n))))
	if x == 0 {
		o = ae
		goto d
	}
	if w&255 != x {
		goto H
	}
	af = n + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b+ae+n))))
	if ag != 0 {
		n = af
		w = ag
		goto J
	}
	c = af
	goto b
I:
	y = 0
	ai = ah
	z = b + 2
K:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+y))))
	if A == 0 {
		o = 1
		goto d
	}
	aj = ai & 65535
	if aj != A {
		F = A
		G = aj
		goto e
	}
	ak = y + 1
	al = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if al != 0 {
		y = ak
		ai = al
		z = z + 2
		goto K
	}
	c = ak
	goto b
y:
	B = 0
	C = am
	D = b + 4
L:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1+B))))
	if E == 0 {
		o = 1
		goto d
	}
	if C != E {
		F = E
		G = C
		goto e
	}
	an = B + 1
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if ao == 0 {
		c = an
		goto b
	}
	B = an
	C = ao
	D = D + 4
	goto L
F:
	ap = -1
	goto G
z:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	if aA != 0 {
		goto M
	}
	aq = 0
N:
	o = aq
	goto d
M:
	aq = -1
	goto N
}
func Fn3421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	v = 20301676
	w = b + 8
	ay = m.G0
	d = ay - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x == 20193232 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if az&536870912 != 0 {
		goto d
	}
	aA = Fn2627(m, x, 20193232)
	a = m.M
	if aA != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2568)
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
	if aH != 20189268 {
		goto s
	}
	aI = m.G0
	p = aI - 16
	m.G0 = p
	aJ = Fn1653(m, g, p+12)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aK == 0 {
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, aL, 16900847)
	a = m.M
t:
	m.G0 = p + 16
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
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
	Fn2144(m, q)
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
	if A == 20193232 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A+84)))
	if aO&536870912 != 0 {
		goto f
	}
	aP = Fn2627(m, A, 20193232)
	a = m.M
	if aP != 0 {
		goto f
	}
	Fn4147(m, 16960634, 2568)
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
	am = Fn2163(m, al)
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
	Fn2144(m, C)
	a = m.M
m:
	if am == 0 {
		goto c
	}
	c = am
	goto a
d:
	aB = *(*int32)(unsafe.Add(a, _consts[53]))
	if aB != 20225472 {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, _consts[54]))
	if I != -1 {
		S = I
		goto n
	}
u:
	J = Fn2165(m, v)
	a = m.M
	if J != -1 {
		S = J
		goto n
	}
	f = Fn4125(m)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f+4)))
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	if aC == K {
		goto v
	}
	Fn4105(m, f)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	y = -1
	goto k
n:
	aG = Fn1781(m, l1, v, S, d+12)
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
	if L != 20193232 {
		goto x
	}
	O = 17036955
	P = K
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	aF = Fn4103(m, P, O, d)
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
	Fn2144(m, f)
	a = m.M
	goto g
x:
	aD = Fn2627(m, L, 20193232)
	a = m.M
	if aD != 0 {
		goto z
	}
	N = 17036996
A:
	aE = *(*int32)(unsafe.Add(a, _consts[12]))
	O = N
	P = aE
	goto y
z:
	N = 17036955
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
	Fn1819(m, l1)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
	k = Fn1648(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if k == 0 {
		c = u
		goto a
	}
	aX = 20301676
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if aY&32 != 0 {
		goto C
	}
	if D == 20193232 {
		goto D
	}
	aZ = Fn2627(m, D, 20193232)
	a = m.M
	if aZ == 0 {
		goto E
	}
D:
	a0 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, a0, 16792923)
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
	Fn2144(m, l)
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
	Fn2144(m, g)
	a = m.M
	goto b
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aQ != 20225472 {
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if Y != -1 {
		ah = Y
		goto p
	}
G:
	Z = Fn2165(m, l2)
	a = m.M
	if Z != -1 {
		ah = Z
		goto p
	}
	h = Fn4125(m)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	if aR == aa {
		goto H
	}
	Fn4105(m, h)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	B = -1
	goto l
p:
	aV = Fn1781(m, l1, l2, ah, e+12)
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
	if ab != 20193232 {
		goto J
	}
	ad = 17036955
	ae = aa
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	aU = Fn4103(m, ae, ad, e)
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
	Fn2144(m, h)
	a = m.M
	goto i
J:
	aS = Fn2627(m, ab, 20193232)
	a = m.M
	if aS != 0 {
		goto L
	}
	ac = 17036996
M:
	aT = *(*int32)(unsafe.Add(a, _consts[12]))
	ad = ac
	ae = aT
	goto K
L:
	ac = 17036955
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
	ar = *(*int32)(unsafe.Add(a, _consts[56]))
	if 1073741823 < ar {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = ar + 1
N:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = as + 1
O:
	a1 = Fn1792(m, l1, aX, k)
	a = m.M
	E = a1
	goto o
E:
	Fn4147(m, 16960634, 2799)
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
	Fn2144(m, l)
	a = m.M
	goto c
B:
	a2 = 20150616
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if a3&32 != 0 {
		goto P
	}
	if G == 20193232 {
		goto Q
	}
	a4 = Fn2627(m, G, 20193232)
	a = m.M
	if a4 == 0 {
		goto R
	}
Q:
	a5 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, a5, 16792923)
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
	aw = *(*int32)(unsafe.Add(a, _consts[57]))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = aw + 1
T:
	a6 = Fn1792(m, l1, l2, a2)
	a = m.M
	H = a6
	goto q
R:
	Fn4147(m, 16960634, 2799)
	a = m.M
	H = -1
	goto q
}
func Fn3559(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn565(m, l1)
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
	x = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	if x == aw {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58]))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59]))) = ay + -1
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
	c = Fn506(m, l1, y)
	a = m.M
	if c == 0 {
		goto a
	}
	aB = m.G0
	g = aB - 16
	m.G0 = g
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if z == 20213584 {
		goto d
	}
	if z == 20214160 {
		goto d
	}
	aC = Fn2627(m, z, 20213584)
	a = m.M
	if aC != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aE = Fn2627(m, aD, 20214160)
	a = m.M
	if aE != 0 {
		goto d
	}
	Fn4147(m, 16960608, 3069)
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
	Fn2144(m, c)
	a = m.M
j:
	aa = y + 1
	if o != aa {
		n = X
		y = aa
		goto v
	}
h:
	aV = Fn3011(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[59])))
	if aW != 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[59]))) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58]))) = b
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
	Fn2144(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, _consts[16]))
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[59])))
	if aY != 0 {
		goto A
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[59]))) = 1
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58]))) = b
B:
	G = 0
	goto g
r:
	I = Fn2362(m, 36)
	a = m.M
	if I != 0 {
		e = I
		goto s
	}
	az = Fn4137(m)
	a = m.M
	b = az
	goto t
l:
	Fn2144(m, as)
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
	d = Fn506(m, l1, C)
	a = m.M
	if d == 0 {
		goto a
	}
	aL = m.G0
	j = aL - 16
	m.G0 = j
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if D == 20213584 {
		goto e
	}
	if D == 20214160 {
		goto e
	}
	aM = Fn2627(m, D, 20213584)
	a = m.M
	if aM != 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aO = Fn2627(m, aN, 20214160)
	a = m.M
	if aO != 0 {
		goto e
	}
	Fn4147(m, 16960608, 3069)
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
	Fn2144(m, d)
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
	R = 17053327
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
	W = Fn3065(m, b, S, U)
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
	if aF != 20225472 {
		goto K
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if K != -1 {
		Q = K
		goto o
	}
K:
	L = Fn2165(m, c)
	a = m.M
	if L != -1 {
		Q = L
		goto o
	}
	h = Fn4125(m)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(h+4)))
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	if aG == N {
		goto L
	}
	Fn4105(m, h)
	a = m.M
	i = -1
	goto b
o:
	aI = Fn2442(m, l0, c, Q, g+12)
	a = m.M
	i = aI
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	aH = Fn4103(m, N, 17037031, g)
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
	Fn2144(m, h)
	a = m.M
	i = A
	goto b
F:
	R = 17052412
	goto G
H:
	S = 17049993
	goto I
D:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	if q == 1 {
		goto M
	}
	ah = 17052423
N:
	aT = m.G0
	F = aT - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = f
	ai = b + 20
	aU = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = Fn3065(m, b, ah, f)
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
	if aP != 20225472 {
		goto P
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ab != -1 {
		ag = ab
		goto p
	}
P:
	ac = Fn2165(m, d)
	a = m.M
	if ac != -1 {
		ag = ac
		goto p
	}
	k = Fn4125(m)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	if aQ == ad {
		goto Q
	}
	Fn4105(m, k)
	a = m.M
	l = -1
	goto c
p:
	aS = Fn2442(m, l0, d, ag, j+12)
	a = m.M
	l = aS
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	aR = Fn4103(m, ad, 17037031, j)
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
	Fn2144(m, k)
	a = m.M
	l = E
	goto c
M:
	ah = 17049993
	goto N
y:
	Fn2365(m, b)
	a = m.M
	goto z
k:
	goto B
A:
	Fn2365(m, b)
	a = m.M
	goto k
}
func Fn3591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, p, q, d, r, s, e, t, u, f, v, w, g, x, y int32
	var h, z, A, i, B, C, j, D, E, k, F, G, l, H, I, n int32
	var J, K, b int32
	_ = K
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn586(m, q, l1, p)
	a = m.M
	switch d + 1 {
	case 0:
		b = d
	case 1:
		r = *(*int32)(unsafe.Add(a, uint32(l0+400)))
		s = *(*int32)(unsafe.Add(a, _consts[1]))
		e = Fn586(m, s, l1, r)
		a = m.M
		switch e + 1 {
		case 0:
			b = e
		case 1:
			t = *(*int32)(unsafe.Add(a, uint32(l0+316)))
			u = *(*int32)(unsafe.Add(a, _consts[1]))
			f = Fn586(m, u, l1, t)
			a = m.M
			switch f + 1 {
			case 0:
				b = f
			case 1:
				v = *(*int32)(unsafe.Add(a, uint32(l0+308)))
				w = *(*int32)(unsafe.Add(a, _consts[1]))
				g = Fn586(m, w, l1, v)
				a = m.M
				switch g + 1 {
				case 0:
					b = g
				case 1:
					x = *(*int32)(unsafe.Add(a, uint32(l0+212)))
					y = *(*int32)(unsafe.Add(a, _consts[1]))
					h = Fn586(m, y, l1, x)
					a = m.M
					switch h + 1 {
					case 0:
						b = h
					case 1:
						z = *(*int32)(unsafe.Add(a, uint32(l0+204)))
						A = *(*int32)(unsafe.Add(a, _consts[1]))
						i = Fn586(m, A, l1, z)
						a = m.M
						switch i + 1 {
						case 0:
							b = i
						case 1:
							B = *(*int32)(unsafe.Add(a, uint32(l0+268)))
							C = *(*int32)(unsafe.Add(a, _consts[1]))
							j = Fn586(m, C, l1, B)
							a = m.M
							switch j + 1 {
							case 0:
								b = j
							case 1:
								D = *(*int32)(unsafe.Add(a, uint32(l0+260)))
								E = *(*int32)(unsafe.Add(a, _consts[1]))
								k = Fn586(m, E, l1, D)
								a = m.M
								switch k + 1 {
								case 0:
									b = k
								case 1:
									F = *(*int32)(unsafe.Add(a, uint32(l0+236)))
									G = *(*int32)(unsafe.Add(a, _consts[1]))
									l = Fn586(m, G, l1, F)
									a = m.M
									switch l + 1 {
									case 0:
										b = l
									case 1:
										H = *(*int32)(unsafe.Add(a, uint32(l0+408)))
										I = *(*int32)(unsafe.Add(a, _consts[1]))
										n = Fn586(m, I, l1, H)
										a = m.M
										switch n + 1 {
										case 0:
											b = n
										case 1:
											*(*int32)(unsafe.Add(a, uint32(c))) = l1
											J = *(*int32)(unsafe.Add(a, _consts[12]))
											K = Fn4103(m, J, 16980620, c)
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
func Fn3624(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, v, c, w, j, x, k, y, e, z, l, A, g, n, B, h int32
	var C, o, f, D, p, E, q, F, r, G, s, H, t, I, u, J int32
	var K, b, L, N, d int32
	i = 1
	v = Fn3611(m, l0, i)
	a = m.M
	if v == 0 {
		return 0
	}
	c = 16834439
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
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, N, b)
	a = m.M
	d = L
b:
	return d
g:
	if e == 20182860 {
		d = 1
		goto b
	}
	b = 16877226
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
	if h == 20182860 {
		d = g
		goto b
	}
	if h == 20189268 {
		d = g
		goto b
	}
	if h != 20158236 {
		b = c
		goto a
	}
	d = g
	goto b
f:
	j = 0
	x = Fn3611(m, l0, 1)
	a = m.M
	if x == j {
		d = j
		goto b
	}
	k = 4
	y = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	e = *(*int32)(unsafe.Add(a, uint32(y+k)))
	if e == 20225472 {
		return 1
	}
	if e == 20158236 {
		return 1
	}
	if e == 20154224 {
		return 1
	}
	if e != 20189268 {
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
	if K != 20158236 {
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
	if t == 20182860 {
		goto c
	}
	if t != 20189268 {
		b = c
		goto a
	}
	goto c
i:
	p = 4
	E = *(*int32)(unsafe.Add(a, uint32(f+p)))
	q = *(*int32)(unsafe.Add(a, uint32(E+p)))
	if q == 20182860 {
		goto c
	}
	if q == 20189268 {
		goto c
	}
	b = c
	goto a
}
func Fn3747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, _consts[23]))
	t = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if t != 0 {
		goto k
	}
	X = Fn4118(m, 0, s)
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
	af = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ah = Fn4500(m, y, l0, 11, l1, y, 3, d)
	a = m.M
	m.G0 = d + A
	if ah != 0 {
		goto p
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2144(m, h)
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
	Fn2144(m, i)
	a = m.M
d:
	b = g
	goto a
k:
	Y = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Z = Fn4118(m, Y, s)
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
	Fn2144(m, j)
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
	K = *(*int32)(unsafe.Add(a, _consts[60]))
	if K == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, _consts[61]))
	al = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, ak)
	a = m.M
q:
	am = *(*int32)(unsafe.Add(a, uint32(c+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am+24)))
	m.T0[an].(func(*base.Module, int32))(m, c)
	a = m.M
	goto b
}
func Fn3954(m *base.Module, l0 int32, l1 int32) int32 {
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
	G = Fn3915(m, l0, 20198636)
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
	e = Fn1558(m, aw)
	a = m.M
	if e == L {
		goto g
	}
	ax = Fn1786(m, x, c+4, c+12, c+8)
	a = m.M
	if ax == 0 {
		goto g
	}
l:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = Fn1654(m, ay)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if aA != 20216096 {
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
	aC = Fn1786(m, x, c+4, c+12, c+8)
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
	Fn2144(m, o)
	a = m.M
c:
	Z = b + 32
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	Fn2365(m, aP)
	a = m.M
	z = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = z
	aa = b + 16
	aQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	Fn2365(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa))) = z
	ab = b + 44
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == z {
		goto a
	}
	Fn4547(m, ac)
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
	Fn2144(m, p)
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
	Fn2365(m, ag)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn2365(m, q)
	a = m.M
	if ah != 0 {
		q = ah
		goto r
	}
q:
	Fn2365(m, i)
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
	at = Fn3941(m, l0)
	a = m.M
	I = 0
	aT = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(d))) = aU
	J = -1
	au = Fn4542(m, at, 33, I, d)
	a = m.M
	if au == J {
		goto z
	}
	K = I
A:
	w = K
	goto f
j:
	aq = Fn3941(m, l0)
	a = m.M
	ar = 0
	aR = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aS
	H = -1
	as = Fn4542(m, aq, 81, G, d+16)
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
	g = Fn4179(m, aD)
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
	Fn2144(m, e)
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
	aK = Fn4165(m, g, e, B, aF, aI, aJ)
	a = m.M
	if aK < Q {
		h = Q
		goto d
	}
	S = 0
	T = f + 720
	aL = Fn4181(m, g, T, b+4, b, b+8)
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
	aO = Fn3606(m, T, B, e, aM, b+8, aN, U|ao&33423360, ak)
	a = m.M
	h = aO
	goto d
C:
	U = v | 128
	goto D
}
func Fn4060(m *base.Module, l0 int32) int32 {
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
	if ag != 20190240 {
		goto i
	}
	if l0 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q == 20193232 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if ah&536870912 != 0 {
		goto c
	}
	ai = Fn2627(m, q, 20193232)
	a = m.M
	if ai != 0 {
		goto c
	}
j:
	Fn4147(m, 16960634, 4611)
	a = m.M
	x = -1
k:
	d = x
l:
	if -1 < d {
		goto m
	}
	o = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 16961207
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2304
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = Fn4108(m, ap, aq, 16879944, f)
	a = m.M
	m.G0 = f + A
	e = o
a:
	m.G0 = c + 16
	return e
i:
	ak = Fn565(m, l0)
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
		at = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, at, 16947603)
		a = m.M
		e = as
		goto a
	}
	if uint32(d) < 268435455 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	av = Fn1132(m, au)
	a = m.M
d:
	e = 0
	goto a
o:
	b = Fn2359(m, d<<3+12, 1)
	a = m.M
	if b == 0 {
		aw = *(*int32)(unsafe.Add(a, _consts[1]))
		ax = Fn1132(m, aw)
		a = m.M
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	B = b + 12
	ay = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ay != 20190240 {
		goto p
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	az = Fn1785(m, l0, c+12, c+8, r, r)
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
	s = Fn3114(m, aA, h+12)
	a = m.M
	if s == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = Fn12685(m, s)
	a = m.M
	if E == aC {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aD, 16867209)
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
	aH = Fn1785(m, l0, c+12, c+I, J, J)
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
	Fn2361(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
x:
	Fn4071(m, n)
	a = m.M
	ae = ac + 1
	aU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ae < aU {
		ac = ae
		n = n + 8
		goto w
	}
v:
	Fn2361(m, b)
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
	j = Fn506(m, l0, u)
	a = m.M
	if j == 0 {
		goto b
	}
	aK = m.G0
	k = aK - 16
	m.G0 = k
	P = -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = P
	v = Fn3114(m, j, k+12)
	a = m.M
	if v == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aL = Fn12685(m, v)
	a = m.M
	if Q == aL {
		goto A
	}
	aM = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aM, 16867209)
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
	Fn2144(m, j)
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
	aF = Fn12681(m, F, s)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, uint32(g+4))) = G
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	H = G
	goto s
r:
	F = Fn2358(m, E+1)
	a = m.M
	if F != 0 {
		goto C
	}
	aE = Fn4137(m)
	a = m.M
	goto e
y:
	aQ = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4116(m, aQ, 16948455)
	a = m.M
	goto b
D:
	aO = Fn12681(m, R, v)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(i+4))) = S
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	T = S
	goto B
A:
	R = Fn2358(m, Q+1)
	a = m.M
	if R != 0 {
		goto D
	}
	aN = Fn4137(m)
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
	Fn2361(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
F:
	Fn4071(m, l)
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
func Fn4171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn3916(m, l2, ad, 0)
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
	Fn2144(m, j)
	a = m.M
	b = p
a:
	m.G0 = c + 16
	return b
k:
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ae != 20216096 {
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
	Fn2144(m, l)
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
	Fn2144(m, H)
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
	Fn2144(m, q)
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
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, ah, 16807547)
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
	Fn2144(m, s)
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
	Fn2144(m, k)
	a = m.M
	b = v
	goto a
g:
	Fn4147(m, 16960581, 569)
	a = m.M
	u = -1
	goto h
s:
	am = Fn1566(m, l1, h)
	a = m.M
	u = am
	goto h
t:
	an = Fn4336(m, l3, k, d)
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
	Fn4147(m, 16960581, 1095)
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
	Fn2144(m, w)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	au = Fn1132(m, at)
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
	Fn2144(m, x)
	a = m.M
	b = d
	goto a
v:
	if l1 != 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	i = Fn1569(m, l1, 0, aq)
	a = m.M
	if i != 0 {
		goto x
	}
	goto c
j:
	goto c
w:
	as = Fn1574(m, l1, d, V, 0)
	a = m.M
	goto c
x:
	ar = Fn1574(m, l1, d, V, i)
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
	Fn2144(m, i)
	a = m.M
	goto c
}
func Fn4335(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4412(m *base.Module, l0 int32) {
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
				Fn2144(m, b)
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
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
				Fn2144(m, f)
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
				Fn2144(m, g)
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
				Fn2144(m, h)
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
				Fn2144(m, i)
				a = m.M
			}
		}
	}
	return
}
func Fn4595(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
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
	af = Fn12324(m, 20130272, i)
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
	ah = *(*int32)(unsafe.Add(a, _consts[65]))
	if base.B2i32(ah != 0) == 0 {
		goto m
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn4116(m, aj, 16880585)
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
	p = Fn4673(m, l0, b+7, 1, o, b+8, l2&1)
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
	aA = Fn12324(m, 20130272, n)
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	am = Fn4829(m)
	a = m.M
	if am == u {
		v = u
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ao = Fn4809(m)
	a = m.M
	if an != ao {
		v = u
		goto i
	}
	ap = Fn4829(m)
	a = m.M
	if ap == 0 {
		goto b
	}
	N = g + 8
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	ar = Fn4809(m)
	a = m.M
	if aq != ar {
		goto b
	}
	O = g + 12
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = as & -3
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	au = Fn4829(m)
	a = m.M
	if au == 0 {
		goto b
	}
	av = Fn4809(m)
	a = m.M
	if at != av {
		goto b
	}
	aw = Fn6924(m, g)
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
	ay = Fn4277(m, g)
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
func Fn4726(m *base.Module) int32 {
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
	I = 20299852
	y = b + 12
	ar = m.G0
	k = ar - x
	m.G0 = k
	as = *(*int32)(unsafe.Add(a, _consts[67]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&x != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	aw = Fn4103(m, av, 17050044, k)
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
	if f == 20198636 {
		c = H
		d = f
		goto j
	}
	g = Fn2166(m, f, 16950776)
	a = m.M
	if g == 0 {
		goto k
	}
	K = Fn2163(m, g)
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
	Fn2144(m, g)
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
	Fn2144(m, d)
	a = m.M
a:
	Y = 20299796
	D = b + 12
	aG = m.G0
	Z = 16
	q = aG - Z
	m.G0 = q
	aH = *(*int32)(unsafe.Add(a, _consts[68]))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if aI&Z != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[12]))
	aL = Fn4103(m, aK, 17050044, q)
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
	if i == 20198636 {
		G = c
		e = i
		goto q
	}
	j = Fn2166(m, i, 16950776)
	a = m.M
	if j == 0 {
		goto r
	}
	ab = Fn2163(m, j)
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
	Fn2144(m, j)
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
	Fn2144(m, e)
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
	Fn4120(m, 16787802, A, A)
	a = m.M
	m.G0 = B + V
	C = -1
	goto n
v:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	az = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	J = *(*int32)(unsafe.Add(a, uint32(az+3840)))
	if J == 0 {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		z = ax
		goto h
	}
	aA = Fn1799(m, J, I, y)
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
	o = Fn873(m, 20290124, n+12, -2147483647, h)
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
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2144(m, l)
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
	Fn2144(m, o)
	a = m.M
	p = h
	goto c
p:
	ak = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2144(m, w)
	a = m.M
e:
	F = -1
	goto u
w:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(aO+3840)))
	if aa == 0 {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = aM
		goto o
	}
	aP = Fn1799(m, aa, Y, D)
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
	u = Fn873(m, 20290124, t+12, -2147483647, s)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2144(m, r)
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
	Fn2144(m, u)
	a = m.M
	v = s
	goto f
}
func Fn4959(m *base.Module, l0 int32) {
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
				Fn2144(m, b)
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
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
				Fn2144(m, f)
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
				Fn2144(m, g)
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
				Fn2144(m, h)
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
				Fn2144(m, i)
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
				Fn2144(m, j)
				a = m.M
			}
		}
	}
	Fn2375(m, l0)
	a = m.M
	return
}
func Fn5174(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, i, ak, u, H, al, am, an, ao, ap, I, J, j, aq, ar, as int32
	var at, v, au, av, aw, K, L, b, ax, k, ay, l, az, N, n, aA int32
	var w, c, O, P, Q, R, x, S, T, U, y, V, W, aB, e, f int32
	var aC, z, X, A, B, aD, aE, aF, aG, aH, aI, Y, aJ, o, aK, p int32
	var C, D, q, aL, r, E, aM, Z, aN, aO, aP, aQ, aR, aS, aT, aa int32
	var aU, g, s, F, ab, ac, ad, aV, G, aW, aX, aY, aZ, ae, a0, a1 int32
	var a2, a3, a4, t, a5, af, ag, ah, h, d, a6, ai int32
	_, _, _, _, _, _, _, _ = ak, al, aC, aM, aW, a4, a5, a6
	aj = m.G0
	i = aj - 16
	m.G0 = i
	ak = 5744
	u = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if u != 0 {
		goto l
	}
	H = 1
m:
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(H)
	if u == 0 {
		goto n
	}
	al = Fn4595(m, 20248784, -1, 0)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, _consts[70]))
	if am != 0 {
		goto o
	}
p:
	an = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = an
	ao = Fn12336(m, l0, 17059329, 65)
	a = m.M
	if -1 < ao {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	if ap == 27 {
		goto p
	}
a:
	a4 = 5744
	t = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	a5 = base.B2i32(t == 1)
	if t == 1 {
		goto q
	}
	af = t
r:
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(af)
	if t == 1 {
		goto e
	}
	ag = 20248784
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if ah&1 == 0 {
		goto f
	}
	h = ah
s:
	if h&2 == 0 {
		goto t
	}
	Fn4674(m, ag, 1904, ag)
	a = m.M
e:
	m.G0 = i + 16
	return
l:
	H = u
	goto m
o:
	I = *(*int32)(unsafe.Add(a, _consts[71]))
	if I == 0 {
		goto a
	}
	J = Fn4337(m, I, l1)
	a = m.M
	if J == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if j == 0 {
		goto a
	}
u:
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = aq
	ar = Fn12336(m, l0, 17056616, 52)
	a = m.M
	if -1 < ar {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, _consts[9]))
	if as == 27 {
		goto u
	}
v:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(j+4))))
	if at == 0 {
		goto g
	}
	v = 0
h:
	au = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = au
	av = Fn12336(m, l0, 17051783, 8)
	a = m.M
	if -1 < av {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, _consts[9]))
	if aw == 27 {
		goto h
	}
w:
	K = 3
	L = j + 8 + v<<(uint(K)%32)
	b = *(*int32)(unsafe.Add(a, uint32(L)))
	if b&K == 0 {
		c = b
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ax != 0 {
		goto x
	}
	f = b - b
y:
	aC = base.B2i32(uint32(f) < 501)
	if uint32(f) < 501 {
		goto z
	}
	z = 500
A:
	if z == 0 {
		goto B
	}
	X = z
	A = b
C:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if 94 < uint32((B+-32)&255) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(B)
D:
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = aD
	aE = Fn12336(m, l0, i+15, 1)
	a = m.M
	if -1 < aE {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, _consts[9]))
	if aF == 27 {
		goto D
	}
j:
	Z = X + -1
	if Z != 0 {
		X = Z
		A = A + 1
		goto C
	}
B:
	if uint32(f) < 501 {
		goto d
	}
E:
	aN = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = aN
	aO = Fn12336(m, l0, 17019357, 3)
	a = m.M
	if -1 < aO {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, _consts[9]))
	if aP == 27 {
		goto E
	}
d:
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = aQ
	aR = Fn12336(m, l0, 17052376, 8)
	a = m.M
	if -1 < aR {
		goto F
	}
	aS = *(*int32)(unsafe.Add(a, _consts[9]))
	if aS == 27 {
		goto d
	}
F:
	aT = *(*int32)(unsafe.Add(a, uint32(L+4)))
	aa = 0
	aU = m.G0
	g = aU - 16
	m.G0 = g
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(aa)
	s = aT
	F = aa
G:
	ab = 9
	ac = 10
	ad = base.I32_div_u_s(s, ac)
	aV = s - ad*ac | 48
	*(*uint8)(unsafe.Add(a, uint32(g+5+F+ab))) = uint8(aV)
	G = F + -1
	if uint32(ab) < uint32(s) {
		s = ad
		F = G
		goto G
	}
	aW = Fn5242(m, l0, g+5+G+10, 0-G)
	a = m.M
	m.G0 = g + 16
H:
	aX = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = aX
	aY = Fn12336(m, l0, 17063705, 1)
	a = m.M
	if -1 < aY {
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[9]))
	if aZ == 27 {
		goto H
	}
I:
	ae = v + 1
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(j+4))))
	if uint32(ae) < uint32(a0) {
		v = ae
		goto h
	}
g:
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = a1
	a2 = Fn12336(m, l0, 17063705, 1)
	a = m.M
	if -1 < a2 {
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[9]))
	if a3 == 27 {
		goto g
	}
J:
	goto a
c:
	f = e - b
	goto y
b:
	O = c + -5
	P = c + -4
K:
	Q = 4
	R = O + Q
	x = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = x
		goto K
	}
	U = R
	y = x
L:
	V = 1
	W = U + V
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aB != 0 {
		U = W
		y = y + V
		goto L
	}
	e = W
	goto c
x:
	k = b + 1
	if k&3 == 0 {
		c = k
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ay == 0 {
		e = k
		goto c
	}
	l = b + 2
	if l&3 == 0 {
		c = l
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if az == 0 {
		e = l
		goto c
	}
	N = 3
	n = b + N
	if n&N == 0 {
		c = n
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aA == 0 {
		e = n
		goto c
	}
	w = b + 4
	if w&3 != 0 {
		e = w
		goto c
	}
	c = w
	goto b
z:
	z = f
	goto A
i:
	aG = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = aG
	aH = Fn12336(m, l0, 16785500, 2)
	a = m.M
	if -1 < aH {
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, _consts[9]))
	if aI == 27 {
		goto i
	}
M:
	Y = 0
	aJ = m.G0
	o = aJ - 16
	m.G0 = o
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(Y)
	aK = *(*int32)(unsafe.Add(a, _consts[72]))
	p = B
	C = o + 15
	D = Y
k:
	q = C + -1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+p&15))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aL)
	r = D + 1
	E = int32(uint32(p) >> 4)
	if E != 0 {
		p = E
		C = q
		D = r
		goto k
	}
	if r < 2 {
		p = E
		C = q
		D = r
		goto k
	}
	aM = Fn5242(m, l0, q, r)
	a = m.M
	m.G0 = o + 16
	goto j
q:
	af = 0
	goto r
f:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	goto f
t:
	d = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	a6 = base.B2i32(d == h&255)
	if d == h&255 {
		goto O
	}
	ai = d
P:
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(ai)
	if d == h&255 {
		goto e
	}
	if d&1 != 0 {
		h = d
		goto s
	}
	goto N
O:
	ai = 0
	goto P
}
func Fn5212(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = Fn4244(m, l1, l2, k, l3, 20433348, 2, 3, k, k, c)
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
	af = *(*int32)(unsafe.Add(a, _consts[12]))
	if j != 20198636 {
		goto k
	}
	B = 16920033
l:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16798665
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17048709
	*(*int32)(unsafe.Add(a, uint32(f))) = 16959174
	ai = Fn4103(m, af, 16847981, f)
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	q = 16888696
	ak = m.G0
	b = ak - 64
	m.G0 = b
	if i != 0 {
		goto m
	}
	al = Fn4784(m)
	a = m.M
	o = al
n:
	am = Fn4770(m, o)
	a = m.M
	if am == 0 {
		goto o
	}
	if x == 0 {
		d = o
		goto b
	}
	an = Fn4771(m, o)
	a = m.M
	if an == 5 {
		d = o
		goto b
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[73]))
	if i != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	ao = Fn4103(m, G, 16865946, b)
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
	D = Fn2163(m, aj)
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
	if J != 20184656 {
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(n+24)))
	L = as
s:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	ay = Fn4043(m, g, L, 0, c+24)
	a = m.M
	if -1 < ay {
		goto t
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if O != -5524 {
		goto u
	}
	Fn4127(m)
	a = m.M
	P = 0
v:
	aA = Fn4121(m, g, P)
	a = m.M
	if aA == 0 {
		S = -1
		goto w
	}
	p = Fn4110(m, g)
	a = m.M
	r = Fn1101(m, p)
	a = m.M
	if r != 0 {
		goto x
	}
	s = p
d:
	Fn4100(m, g, s)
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
	Fn2144(m, t)
	a = m.M
e:
	e = N
	goto a
m:
	E = Fn4786(m, i)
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
	ar = Fn4103(m, G, 16981939, b+16)
	a = m.M
	d = F
	goto b
o:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[73]))
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
		ap = Fn4103(m, I, 17023206, b+32)
		a = m.M
		d = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	aq = Fn4103(m, I, 17023248, b+48)
	a = m.M
	d = H
	goto b
r:
	if J == 20157512 {
		L = n
		goto s
	}
	at = m.G0
	h = at - 16
	m.G0 = h
	au = *(*int32)(unsafe.Add(a, _consts[12]))
	if n != 20198636 {
		goto y
	}
	K = 16920033
z:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16880399
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(h))) = 16959160
	ax = Fn4103(m, au, 16847981, h)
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
	aB = Fn5336(m, g, d, X, Y, w, c+16)
	a = m.M
	aC = Fn4035(m, X, Y)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aB < 0 {
		goto A
	}
	Z = 20198636
B:
	e = Z
	goto a
u:
	az = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[74])))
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
	Fn2144(m, p)
	a = m.M
	s = r
	goto d
A:
	Z = aD
	goto B
}
func Fn5379(m *base.Module, l0 int32) int32 {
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if s != 0 {
		goto q
	}
	B = 1
r:
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(B)
	if s != 0 {
		ah = Fn4595(m, 20538680, -1, 1)
		a = m.M
	}
	ai = 0
	C = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = C + 1
	if C != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, _consts[77]))
	if aj != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 1
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if ak != 0 {
		goto s
	}
	al = 1
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(al)
s:
	t = 20244208
	am = Fn12477(m, t)
	a = m.M
	an = Fn12478(m, t, 20130272)
	a = m.M
	if an != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = t
e:
	k = Fn2358(m, 1)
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
	aq = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = aq + -1
	u = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	ar = base.B2i32(u == 1)
	if u == 1 {
		goto v
	}
	D = u
w:
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(D)
	E = -11
	if ar == 0 {
		G = E
		goto f
	}
	w = E
g:
	av = Fn5359(m, w, l0, -1)
	a = m.M
	if av != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if K == 20198044 {
		goto i
	}
	aw = Fn2627(m, K, 20198044)
	a = m.M
	if aw != 0 {
		goto i
	}
	ax = Fn4136(m)
	a = m.M
	n = 0
x:
	az = *(*int32)(unsafe.Add(a, _consts[80]))
	d = Fn1776(m)
	a = m.M
	if d != 0 {
		goto y
	}
	b = 0
z:
	if b == 0 {
		goto a
	}
	aC = Fn2608(m, b)
	a = m.M
	if aC != 0 {
		goto j
	}
	aD = Fn2678(m, b)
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
	y = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if y != 0 {
		goto C
	}
	aa = 1
D:
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(aa)
	if y == 0 {
		goto E
	}
	Fn4610(m, 20538680)
	a = m.M
E:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[76]))
	ab = aN + -1
	*(*int32)(unsafe.Add(a, _consts[76])) = ab
	if ab != 0 {
		goto F
	}
	aO = 0
	z = *(*int32)(unsafe.Add(a, _consts[81]))
	aP = Fn5125(m, z, 1)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, _consts[82]))
	if a6 < 1 {
		goto l
	}
	aQ = 0
	ac = *(*int32)(unsafe.Add(a, _consts[83]))
	if ac == aQ {
		goto l
	}
	o = ac
G:
	i = *(*int32)(unsafe.Add(a, uint32(o+20)))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn2361(m, o)
	a = m.M
	p = i + 4
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	ae = 1
	aS = Fn5125(m, aR, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn5124(m, aT)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if aU < ae {
		goto H
	}
I:
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = Fn5125(m, aV, 1)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn5124(m, aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < aY {
		goto I
	}
H:
	Fn5376(m, i)
	a = m.M
	if ad != 0 {
		o = ad
		goto G
	}
l:
	aZ = 0
	A = 0
	*(*int64)(unsafe.Add(a, _consts[84])) = A
	*(*int64)(unsafe.Add(a, _consts[82])) = A
	*(*int64)(unsafe.Add(a, _consts[81])) = A
	Fn5124(m, z)
	a = m.M
	Fn5122(m, z)
	a = m.M
F:
	a0 = 0
	q = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	a1 = base.B2i32(q == 1)
	if q == 1 {
		goto J
	}
	af = q
K:
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(af)
	if q == 1 {
		goto h
	}
	Fn4611(m, 20538680)
	a = m.M
h:
	return -1
q:
	B = s
	goto r
f:
	H = 20538680
	I = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if I&1 == 0 {
		goto m
	}
	g = I
L:
	if g&2 == 0 {
		goto M
	}
	Fn4674(m, H, 1904, H)
	a = m.M
N:
	w = G
	goto g
d:
	v = 0
	l = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	at = base.B2i32(l == 1)
	if l == 1 {
		goto O
	}
	F = l
P:
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(F)
	if l == 1 {
		w = v
		goto g
	}
	G = v
	goto f
u:
	as = 0
	*(*int64)(unsafe.Add(a, _consts[84])) = 1
	*(*int64)(unsafe.Add(a, _consts[82])) = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = k
	*(*int32)(unsafe.Add(a, _consts[83])) = as
	goto d
v:
	D = ap
	goto w
O:
	F = v
	goto P
m:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	goto m
M:
	e = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	au = base.B2i32(e == g&255)
	if e == g&255 {
		goto R
	}
	J = e
S:
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(J)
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
	Fn4734(m, 16797927, 16865884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	n = ay
	goto x
y:
	h = Fn3052(m, 17017342)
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
	Fn2144(m, d)
	a = m.M
b:
	b = x
	goto z
W:
	aB = Fn4149(m, 16863515, az, d)
	a = m.M
	x = aB
	goto n
V:
	aA = Fn1870(m, d, 16966913, h)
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
	Fn2144(m, h)
	a = m.M
o:
	O = 0
	if aA < O {
		x = O
		goto n
	}
	goto W
k:
	Fn2144(m, Z)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(n+4))) = b
	f = Fn1776(m)
	a = m.M
	if f != 0 {
		goto X
	}
	c = 0
Y:
	if c == 0 {
		goto a
	}
	aH = Fn2608(m, c)
	a = m.M
	if aH != 0 {
		goto p
	}
	aI = Fn2678(m, c)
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
	aE = Fn2619(m, b)
	a = m.M
	aF = Fn4654(m, l0, aE, b)
	a = m.M
	R = aF
	goto A
X:
	aG = Fn4149(m, 16863890, b, f)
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
	Fn2144(m, f)
	a = m.M
c:
	c = aG
	goto Y
p:
	aJ = Fn2619(m, c)
	a = m.M
	aK = Fn4654(m, l0, aJ, c)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	if a3 == a2 {
		goto aa
	}
	j = Fn2362(m, 12)
	a = m.M
	if j != 0 {
		goto ab
	}
	a4 = Fn4137(m)
	a = m.M
ac:
	return 0
aa:
	Fn4734(m, 16795346, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = a5
	*(*int32)(unsafe.Add(a, uint32(j))) = 2186
	*(*int32)(unsafe.Add(a, uint32(j+4))) = r
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85]))) = j
	goto ac
}
func Fn5444(m *base.Module, l0 int32) int32 {
	a := m.M
	var ab, b, g, e, ac, u, v, w, ad, h, x, ae, af, y, ag, ah int32
	var ai, aj, z, k, l, ak, al, A, c, B, C, D, am, E, F, G int32
	var H, I, o, J, an, K, ao, d, L, ap, N, p, q, aq, ar, O int32
	var as, P, at, r, Q, R, s, au, av, aw, ax, ay, t, i, az, S int32
	var T, U, V, aA, j, W, aB, aC, n, X, Y, Z, aa, aD, aE, f int32
	ab = m.G0
	b = ab - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e != 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	v = Fn12692(m, u, 46)
	a = m.M
	if v != 0 {
		goto k
	}
	w = u
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	ad = m.G0
	h = ad - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	x = h + 12
	Fn2994(m, x)
	a = m.M
	ae = Fn3065(m, x, 17040435, b)
	a = m.M
	if -1 < ae {
		goto m
	}
	Fn2998(m, h+12)
	a = m.M
	y = 0
n:
	m.G0 = h + 48
	f = y
a:
	m.G0 = b + 32
	return f
j:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch ag + -117 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
b:
	if -1 < e {
		goto q
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	d = 0
c:
	if d == 0 {
		goto d
	}
	L = l0 + 8
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if ap < 1 {
		i = d
		goto e
	}
	N = 0
	p = N
	q = N
r:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	O = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, l0, p)
	a = m.M
	if O == 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(as+q))) = O
	P = p + 1
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if P < at {
		p = P
		q = q + 4
		goto r
	}
	i = d
e:
	az = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = *(*int32)(unsafe.Add(a, uint32(az+12)))
	T = Fn12692(m, S, 46)
	a = m.M
	if T != 0 {
		goto t
	}
	U = S
u:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	V = b + 16
	aA = m.G0
	j = aA - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = V
	W = j + 12
	Fn2994(m, W)
	a = m.M
	aB = Fn3065(m, W, 17037576, V)
	a = m.M
	if -1 < aB {
		goto v
	}
	Fn2998(m, j+12)
	a = m.M
	n = 0
w:
	m.G0 = j + 48
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		f = n
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		f = n
		goto a
	}
	Z = n
	aa = i
x:
	Fn2144(m, aa)
	a = m.M
	f = Z
	goto a
k:
	w = v + 1
	goto l
m:
	af = Fn3011(m, h+12)
	a = m.M
	y = af
	goto n
f:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aE, 17040224)
	a = m.M
	f = aD
	goto a
d:
	f = 0
	goto a
g:
	if t != 0 {
		i = t
		goto e
	}
	goto d
y:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aw != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ay = Fn3047(m, ax, e)
	a = m.M
	t = ay
	goto g
z:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	au = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	av = Fn3081(m, au, e<<2, s, b+28, s)
	a = m.M
	t = av
	goto g
o:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aj == 0 {
		goto y
	}
	goto b
p:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ah != 0 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ai == 0 {
		goto z
	}
	goto f
q:
	z = 0
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	if l == z {
		goto A
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27]))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28]))) = al + -1
	Fn2197(m, l)
	a = m.M
	c = l
B:
	if e != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
D:
	F = *(*int32)(unsafe.Add(a, _consts[16]))
	G = *(*int32)(unsafe.Add(a, uint32(F+3836)))
	H = G + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	o = c + -8
	*(*int32)(unsafe.Add(a, uint32(I))) = o
	J = c + -4
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I | an&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	K = F + 3824
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	d = c
	goto c
h:
	d = E
	goto c
A:
	A = Fn4220(m, 20187664)
	a = m.M
	if A == 0 {
		E = z
		goto h
	}
	c = A
	goto B
C:
	B = Fn2363(m, e, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = B
	if B != 0 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto i
	}
	Fn2144(m, c)
	a = m.M
i:
	am = Fn4137(m)
	a = m.M
	E = am
	goto h
s:
	r = 0
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		f = r
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R == 0 {
		Z = r
		aa = d
		goto x
	}
	f = r
	goto a
t:
	U = T + 1
	goto u
v:
	aC = Fn3011(m, j+12)
	a = m.M
	n = aC
	goto w
}
func Fn5530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if E == 20198044 {
		goto c
	}
	aB = Fn2627(m, E, 20198044)
	a = m.M
	if aB != 0 {
		goto c
	}
	aC = Fn4136(m)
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
	b = Fn4221(m, J, (int32(uint32(r)>>14)&1+base.B2i32(r&24 != F))<<3)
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
	Fn2197(m, b)
	a = m.M
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if aG&4 == 0 {
		goto d
	}
	Fn1893(m, b, e)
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
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	if n == N {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28]))) = aI + -1
	Fn2197(m, n)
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
	Fn2144(m, b)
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
	O = Fn4220(m, 20187664)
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
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aP, 16924280)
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
	Fn2144(m, b)
	a = m.M
	d = z
	goto a
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = Fn571(m, a1)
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
	Fn2144(m, b)
	a = m.M
	d = A
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aQ = Fn4245(m, 16872011, j, 1, 2)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = Fn851(m, a2, ao, c+28, 1, l2)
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
	Fn2144(m, b)
	a = m.M
	d = C
	goto a
s:
	aq = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = Fn851(m, a4, ao, aq, aq, l2)
	a = m.M
	B = a5
	goto t
u:
	p = b + -8
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		goto v
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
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
func Fn5580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aN = Fn4235(m, l1+16, aM, l2, 0, 16933931, 20438932, o+12)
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
	D = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	if D == aO {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59]))) = aQ + -1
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
	if aT == 20198636 {
		f = 0
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = 20302516
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Q
	if P == 0 {
		T = Q
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn567(m, aU, P)
	a = m.M
	Fn3176(m, c+44, i)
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
	Fn2144(m, i)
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
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	if r == U {
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27]))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28]))) = aX + -1
	Fn2197(m, r)
	a = m.M
	e = r
v:
	W = Fn2363(m, E, 4)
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
	Fn2144(m, e)
	a = m.M
i:
	aY = Fn4137(m)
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
	Fn2144(m, t)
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
	Fn2144(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, _consts[16]))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[59])))
	if a1 != 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[59]))) = 1
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58]))) = b
B:
	d = 0
	goto a
b:
	Fn4147(m, 16961155, 1435)
	a = m.M
	N = 0
	goto o
q:
	O = Fn2362(m, 36)
	a = m.M
	if O != 0 {
		g = O
		goto r
	}
	aR = Fn4137(m)
	a = m.M
	b = aR
	goto s
h:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a5 = Fn5581(m, l0, b, a4, G, f)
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
	Fn2144(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, _consts[16]))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[59])))
	if a6 != 0 {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[59]))) = 1
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[58]))) = b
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
	Fn2144(m, f)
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
	V = Fn4220(m, 20187664)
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
	Fn2365(m, b)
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
	Fn2144(m, f)
	a = m.M
g:
	k = Fn3011(m, b)
	a = m.M
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[59])))
	if a8 != 0 {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[59]))) = 1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[58]))) = b
G:
	if k != 0 {
		goto H
	}
	d = 0
	goto a
k:
	goto E
D:
	Fn2365(m, b)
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
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[86])))
	if A == bb {
		goto I
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[86]))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[87]))) = bd + -1
	Fn2197(m, A)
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
	Fn2144(m, k)
	a = m.M
	d = n
	goto a
F:
	Fn2365(m, b)
	a = m.M
	goto G
m:
	n = 0
	goto l
I:
	ar = Fn4222(m, 20216096, aq)
	a = m.M
	if ar != 0 {
		h = ar
		goto J
	}
	goto m
	goto m
}
func Fn5622(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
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
	Z = Fn1648(m, 1)
	a = m.M
	return Z
a:
	return r
l:
	d = int64(uint64(l1) >> 1)
	e = Fn5622(m, l0, d, l2)
	a = m.M
	if e == 0 {
		goto b
	}
	if 1024 < uint64(d) {
		goto n
	}
	b = base.I32_wrap_i64(d)<<4 + 20252432
c:
	if b == 0 {
		i = e
		goto d
	}
	ae = m.G0
	f = ae - 16
	m.G0 = f
	z = Fn524(m, l0, b, 4)
	a = m.M
	if z != 20199428 {
		g = z
		goto o
	}
	af = 0
	A = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, _consts[13])) = B
	if B != 0 {
		goto e
	}
	Fn2144(m, 20199428)
	a = m.M
e:
	C = 4
	ag = *(*int32)(unsafe.Add(a, uint32(b+C)))
	D = 12
	ah = *(*int32)(unsafe.Add(a, uint32(ag+D)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+D)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 17022560
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ah
	ak = *(*int32)(unsafe.Add(a, _consts[12]))
	al = Fn4103(m, ak, 17045799, f)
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
	Fn2144(m, b)
	a = m.M
f:
	if g == 0 {
		i = e
		goto d
	}
	l = Fn5622(m, g, l1-d, l2)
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
	Fn2144(m, g)
	a = m.M
g:
	if l == 0 {
		i = e
		goto d
	}
	c = Fn532(m, e, l)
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
	Fn2144(m, e)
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
	Fn2144(m, l)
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
	P = Fn524(m, c, h, 116)
	a = m.M
	if P != 20199428 {
		q = P
		goto r
	}
	an = 0
	Q = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, _consts[13])) = R
	if R != 0 {
		goto j
	}
	Fn2144(m, 20199428)
	a = m.M
j:
	S = 4
	ao = *(*int32)(unsafe.Add(a, uint32(h+S)))
	T = 12
	ap = *(*int32)(unsafe.Add(a, uint32(ao+T)))
	aq = *(*int32)(unsafe.Add(a, uint32(c+S)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+T)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 17003599
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ap
	as = *(*int32)(unsafe.Add(a, _consts[12]))
	at = Fn4103(m, as, 17045799, j)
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
	Fn2144(m, c)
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
	Fn2144(m, h)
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
	Fn2144(m, i)
	a = m.M
	goto b
n:
	if 1073741823 < uint64(d) {
		goto s
	}
	aa = 0
	n = *(*int32)(unsafe.Add(a, _consts[16]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88])))
	if o == aa {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88]))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[90]))) = ac + -1
	Fn2197(m, o)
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
	s = Fn1646(m, y)
	a = m.M
	if s != 0 {
		goto x
	}
	b = 0
	goto c
t:
	k = Fn2372(m, 16)
	a = m.M
	if k == 0 {
		ad = Fn4137(m)
		a = m.M
		b = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20189268
	w = *(*int32)(unsafe.Add(a, _consts[89]))
	if 1073741823 < w {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = w + 1
y:
	Fn2197(m, k)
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
	h = Fn5621(m, l1, d, 1)
	a = m.M
	if h != 0 {
		goto q
	}
	i = c
	goto d
}
func Fn5923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[91]))))
	if H&4 == o {
		d = e
		goto a
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	h = I + -48
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	p = c + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[91]))))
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N<<(uint(r)%32))+uint32(_consts[91]))))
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
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[91]))))
	if S&4 == u {
		d = e
		goto a
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	w = T + -48
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	x = 2
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b+x))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U<<(uint(x)%32))+uint32(_consts[91]))))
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
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[91]))))
	if Z&B == A {
		d = e
		goto a
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	D = aa + -48
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	E = b + 5
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[91]))))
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
func Fn5968(m *base.Module, l0 float64) float64 {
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
	*(*int32)(unsafe.Add(b, _consts[9])) = 18
	return math.Float64frombits(uint64(0x7ff0000000000000))
l:
	Q = l0
	goto m
g:
	return J
h:
	a = base.F64_abs(l0)
	if base.F64_lt(a, float64(1e-20)) != 0 {
		af = Fn12586(m, a)
		b = m.M
		return base.F64_neg(af)
	}
	S = float64(-0.5)
	ag = Fn12586(m, base.F64_add(base.F64_add(a, float64(6.02468004077673)), S))
	b = m.M
	if base.F64_lt(a, float64(5)) != 0 {
		goto n
	}
	T = base.F64_div(float64(0), a)
	W = base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(T, float64(2.353137688041076e+10)), a), float64(4.29198036426491e+10)), a), float64(3.571195923735567e+10)), a), float64(1.792103442603721e+10)), a), float64(6.039542586352028e+09)), a), float64(1.4397204073117216e+09)), a), float64(2.4887455786205417e+08)), a), float64(3.1426415585400194e+07)), a), float64(2.8763706289353725e+06)), a), float64(186056.26539522348)), a), float64(8071.672002365816)), a), float64(210.82427775157936)), a), float64(2.5066282746310002)), base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(T, a), float64(3.99168e+07)), a), float64(1.2054384e+08)), a), float64(1.50917976e+08)), a), float64(1.05258076e+08)), a), float64(4.599573e+07)), a), float64(1.3339535e+07)), a), float64(2.637558e+06)), a), float64(357423)), a), float64(32670)), a), float64(1925)), a), float64(66)), a), float64(1)))
o:
	ah = Fn12586(m, W)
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
	ai = Fn12564(m, i, float64(0), 0)
	b = m.M
	d = ai
a:
	m.G0 = p + 16
	o = d
f:
	aH = Fn12586(m, base.F64_abs(o))
	b = m.M
	aI = Fn12586(m, a)
	b = m.M
	I = base.F64_sub(base.F64_sub(base.F64_sub(float64(1.1447298858494002), aH), aI), X)
p:
	if base.F64_ne(base.F64_abs(I), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		J = I
		goto g
	}
	*(*int32)(unsafe.Add(b, _consts[9])) = 68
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
	aC = Fn12564(m, k, float64(0), 0)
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
	ax = Fn12561(m, n, float64(0))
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
	as = Fn12564(m, j, float64(0), 0)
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
	an = Fn12561(m, l, float64(0))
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
	aK = Fn12563(m, i, p)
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
	aj = Fn12564(m, z, y, 1)
	b = m.M
	d = aj
	goto a
G:
	am = Fn12561(m, z, y)
	b = m.M
	d = base.F64_neg(am)
	goto a
F:
	al = Fn12564(m, z, y, 1)
	b = m.M
	d = base.F64_neg(al)
	goto a
E:
	ak = Fn12561(m, z, y)
	b = m.M
	d = ak
	goto a
A:
	if !(uint32(L) < 2146435072) {
		e = base.F64_sub(l, l)
		goto e
	}
	aM = Fn12563(m, l, q)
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
	ao = Fn12561(m, B, A)
	b = m.M
	e = ao
	goto e
J:
	ar = Fn12564(m, B, A, 1)
	b = m.M
	e = ar
	goto e
I:
	aq = Fn12561(m, B, A)
	b = m.M
	e = base.F64_neg(aq)
	goto e
H:
	ap = Fn12564(m, B, A, 1)
	b = m.M
	e = base.F64_neg(ap)
	goto e
z:
	if !(uint32(N) < 2146435072) {
		f = base.F64_sub(j, j)
		goto d
	}
	aO = Fn12563(m, j, r)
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
	at = Fn12564(m, D, C, 1)
	b = m.M
	f = at
	goto d
M:
	aw = Fn12561(m, D, C)
	b = m.M
	f = base.F64_neg(aw)
	goto d
L:
	av = Fn12564(m, D, C, 1)
	b = m.M
	f = base.F64_neg(av)
	goto d
K:
	au = Fn12561(m, D, C)
	b = m.M
	f = au
	goto d
y:
	if !(uint32(O) < 2146435072) {
		g = base.F64_sub(n, n)
		goto c
	}
	aQ = Fn12563(m, n, s)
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
	ay = Fn12561(m, F, E)
	b = m.M
	g = ay
	goto c
P:
	aB = Fn12564(m, F, E, 1)
	b = m.M
	g = aB
	goto c
O:
	aA = Fn12561(m, F, E)
	b = m.M
	g = base.F64_neg(aA)
	goto c
N:
	az = Fn12564(m, F, E, 1)
	b = m.M
	g = base.F64_neg(az)
	goto c
x:
	if !(uint32(P) < 2146435072) {
		h = base.F64_sub(k, k)
		goto b
	}
	aS = Fn12563(m, k, t)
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
	aD = Fn12564(m, H, G, 1)
	b = m.M
	h = aD
	goto b
S:
	aG = Fn12561(m, H, G)
	b = m.M
	h = base.F64_neg(aG)
	goto b
R:
	aF = Fn12564(m, H, G, 1)
	b = m.M
	h = base.F64_neg(aF)
	goto b
Q:
	aE = Fn12561(m, H, G)
	b = m.M
	h = aE
	goto b
}
func Fn6344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Y = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, Y, 16929358)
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
	A = 20456968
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
	ag = *(*int32)(unsafe.Add(a, _consts[12]))
	ah = Fn4103(m, ag, 16923199, h)
	a = m.M
	i = af
f:
	m.G0 = h + 16
	G = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if G == 20198044 {
		goto h
	}
	ai = Fn2627(m, G, 20198044)
	a = m.M
	if ai != 0 {
		goto h
	}
	aj = Fn4136(m)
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
	ao = *(*int32)(unsafe.Add(a, _consts[12]))
	ap = Fn4103(m, ao, 17051574, e)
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
	Fn2144(m, l)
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
	u = base.B2i32(j == 20217688)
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
func Fn6346(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, _consts[24]))
	aQ = m.G0
	o = aQ - 16
	m.G0 = o
	i = Fn507(m, l1)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bt = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, bt, 16929525)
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
	if a2 != 20214992 {
		goto y
	}
	ab = 0
	ac = c + 12
	ad = c + 8
	p = c + 4
	ae = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ae != 20198636 {
		goto z
	}
	C = 1
A:
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	af = C
B:
	ag = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ag != 20198636 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = af >> 31 & 2147483647
D:
	ah = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ah != 20198636 {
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
	Fn4147(m, 16960581, 265)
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
	S = Fn1656(m, i)
	a = m.M
	if S != -1 {
		l = S
		goto k
	}
	aR = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if T == aR {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if U == 0 {
		goto b
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[11]))
	aU = Fn4118(m, U, aT)
	a = m.M
	if aU == aS {
		goto b
	}
	Fn4109(m, A)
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
	Fn2144(m, i)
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
	aY = Fn4108(m, A, R, 16871016, o)
	a = m.M
	goto b
Q:
	V = -2147483648
	goto R
y:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bp, 16811455)
	a = m.M
	e = bo
	goto a
l:
	D = ai
	goto f
z:
	a3 = Fn3784(m, ae, p)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a4, 16875844)
	a = m.M
	D = -1
	goto f
m:
	ai = -1
	goto l
C:
	a5 = Fn3784(m, ag, ac)
	a = m.M
	if a5 == 0 {
		goto m
	}
	goto D
E:
	a7 = Fn3784(m, ah, ad)
	a = m.M
	if a7 != 0 {
		goto F
	}
	goto m
g:
	aB = 0
	aC = 0
	v = *(*int32)(unsafe.Add(a, _consts[16]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[27])))
	if w == aC {
		goto S
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[27]))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[28]))) = bl + -1
	Fn2197(m, w)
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
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27])))
	if u == am {
		goto W
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27]))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28]))) = bb + -1
	Fn2197(m, u)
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
	an = Fn4220(m, 20187664)
	a = m.M
	if an == 0 {
		ar = am
		goto n
	}
	b = an
	goto X
Y:
	ao = Fn2363(m, d, 4)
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
	Fn2144(m, b)
	a = m.M
o:
	bc = Fn4137(m)
	a = m.M
	ar = bc
	goto n
aa:
	aK = aC
	goto U
S:
	aD = Fn4220(m, 20187664)
	a = m.M
	if aD == 0 {
		goto aa
	}
	h = aD
	goto T
}
func Fn6482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	ai = Fn2996(m, l4, 1, c)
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
	ao = Fn2996(m, l4, 1, n)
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
	P = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92])))
	if P == 0 {
		b = p
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	v = at ^ 128
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[93]))))
	if uint32(v) < uint32(Q) {
		b = p
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[94]))))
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
	ax = Fn2996(m, l4, 1, g)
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
	aD = Fn2996(m, l4, 1, o)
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
	X = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[95])))
	if X == 0 {
		b = A
		goto a
	}
	C = (U ^ -128) & 255
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[96]))))
	if uint32(C) < uint32(Y) {
		b = A
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[97]))))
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
	aK = Fn2996(m, l4, 1, j)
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
func Fn6574(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	if l1 != 20198636 {
		goto g
	}
	s = 16920033
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16867139
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16894689
	V = Fn4103(m, S, 16847981, b)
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
	X = *(*int32)(unsafe.Add(a, _consts[12]))
	Y = Fn4103(m, X, 16940880, f)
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
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[98]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<8|c&127<<1)+uint32(_consts[99]))))
	y = c
	z = ah
p:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(z*9)+uint32(_consts[100]))))
	if l0 == 0 {
		e = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 20198044 {
		e = g
		goto b
	}
	A = 20198044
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
	J = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[101])))
	K = Fn12685(m, J)
	a = m.M
	if -1 < K {
		goto u
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, am, 16900328)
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
	an = Fn3050(m, J, K, 1, L, L)
	a = m.M
	N = an
	goto v
}
func Fn6577(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	if l1 != 20198636 {
		goto g
	}
	s = 16920033
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16867139
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16898965
	V = Fn4103(m, S, 16847981, b)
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
	X = *(*int32)(unsafe.Add(a, _consts[12]))
	Y = Fn4103(m, X, 16941216, f)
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
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[98]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<8|c&127<<1)+uint32(_consts[99]))))
	y = c
	z = ah
p:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(z*9)+uint32(_consts[102]))))
	if l0 == 0 {
		e = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 20198044 {
		e = g
		goto b
	}
	A = 20198044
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
	J = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[103])))
	K = Fn12685(m, J)
	a = m.M
	if -1 < K {
		goto u
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, am, 16900328)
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
	an = Fn3050(m, J, K, 1, L, L)
	a = m.M
	N = an
	goto v
}
func Fn6823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	O = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	aM = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[111]))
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
	u = Fn4244(m, l1, l2, e, l3, 20469804, t, t, e, e, b+72)
	a = m.M
	if u == e {
		j = e
		goto a
	}
	o = u
l:
	p = 0
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = Fn6812(m, P, b+8)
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
	if f == 20198636 {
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
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	V = *(*int32)(unsafe.Add(a, uint32(f+4)))
	y = *(*int32)(unsafe.Add(a, uint32(V+12)))
	z = Fn12692(m, y, 46)
	a = m.M
	if z != 0 {
		goto p
	}
	A = y
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	W = Fn4103(m, U, 16850624, b)
	a = m.M
	j = T
a:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2365(m, aL)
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
	Fn2144(m, l)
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
	Fn2144(m, n)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 16802013
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = Fn4103(m, an, 16899296, c)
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
	if Y != 20150792 {
		goto r
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[113]))
	ab = Fn3418(m, aa, 16860708, 1)
	a = m.M
	if ab != 0 {
		h = Z
		goto c
	}
r:
	g = Fn507(m, f)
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
	ac = Fn1653(m, g, k+12)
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
	Fn2144(m, g)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if !(E < 1) {
		ad = 0
		ae = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, ae, 16890969)
		a = m.M
		h = ad
		goto c
	}
	if !(-1 < E) {
		af = 0
		ag = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, ag, 16891150)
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
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16802013
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[3]))
		as = Fn4103(m, ar, 16946683, c+16)
		a = m.M
		i = aq
		goto b
	}
t:
	F = b + 48
	at = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if at&255 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16802013
		au = 0
		av = *(*int32)(unsafe.Add(a, _consts[3]))
		aw = Fn4103(m, av, 16869800, c+32)
		a = m.M
		i = au
		goto b
	}
	ax = Fn4272(m)
	a = m.M
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ay != 1 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(b+44)))
	aA = Fn12319(m, az, c+48)
	a = m.M
	q = aA
j:
	Fn4273(m, ax)
	a = m.M
	if q == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, _consts[112]))
	aH = *(*int32)(unsafe.Add(a, uint32(b+60)))
	aI = Fn4138(m, aG, aH)
	a = m.M
	i = aI
	goto b
u:
	aB = base.B2i32(d != -2)
	if d == -2 {
		aC = *(*int32)(unsafe.Add(a, uint32(b+40)))
		aD = Fn12425(m, aC, c+48)
		a = m.M
		q = aD
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if d == -2 {
	}
	aF = Fn12399(m, d, aE, c+48, 1)
	a = m.M
	q = aF
	goto j
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aK = Fn6856(m, aJ, c+48)
	a = m.M
	i = aK
	goto b
}
func Fn6848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn4244(m, l1, l2, c, l3, 20470908, 2, 3, c, c, g+4)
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
	K = Fn1653(m, I, e+12)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L == 0 {
		p = K
		goto j
	}
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, N, 16791302)
	a = m.M
	p = -1
j:
	m.G0 = e + 16
	if p != -1 {
		goto d
	}
	q = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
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
	S = Fn1653(m, Q, f+12)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if T == 0 {
		t = S
		goto l
	}
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, U, 16791302)
	a = m.M
	t = -1
l:
	m.G0 = f + 16
	if t != -1 {
		goto m
	}
	u = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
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
	i = Fn2163(m, X)
	a = m.M
	if i < x {
		b = x
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[114]))
	if i != 0 {
		goto e
	}
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = 58
	if k != 0 {
		goto o
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = Fn1648(m, F)
	a = m.M
	b = af
	goto a
g:
	C = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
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
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = 58
	if l != 0 {
		goto r
	}
	Fn4734(m, 16956018, 17037819)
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
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = 52
	*(*int32)(unsafe.Add(a, _consts[114])) = base.B2i32(y != z)
	if y == z {
		goto b
	}
u:
	A = 0
	Z = *(*int32)(unsafe.Add(a, _consts[112]))
	aa = Fn4139(m, Z, A, A)
	a = m.M
	goto g
o:
	Fn4781(m, k)
	a = m.M
	goto t
v:
	B = 0
	ab = *(*int32)(unsafe.Add(a, _consts[112]))
	ac = Fn4139(m, ab, B, B)
	a = m.M
	goto g
r:
	Fn4781(m, l)
	a = m.M
	goto v
q:
	F = -1
	goto f
}
func Fn6875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	a7 = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	ba = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, _consts[122]))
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
	R = Fn4244(m, l1, l2, D, l3, 20471352, Q, Q, D, D, b+72)
	a = m.M
	if R != 0 {
		S = R
		goto k
	}
	k = 0
	l = C
a:
	Fn2365(m, k)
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
	Fn2144(m, A)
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
	Fn2144(m, B)
	a = m.M
d:
	m.G0 = b + 80
	return l
k:
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	aE = Fn6812(m, aD, b+8)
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
	h = 20303380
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
	aS = Fn3047(m, c, at)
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
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	if aX == aW {
		goto Y
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	a0 = Fn3092(m, h, aY, aZ)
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
	Fn2144(m, h)
	a = m.M
	k = c
	l = s
	goto a
Y:
	au = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	if au != 0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
		a2 = Fn3093(m, h, au, a1)
		a = m.M
		s = a2
		goto t
	}
	a3 = Fn4789(m, n)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+76)))
	a5 = Fn3094(m, a4)
	a = m.M
	a6 = Fn3090(m, h, a5, 0)
	a = m.M
	s = a6
	goto t
}
func Fn6964(m *base.Module, l0 int32, l1 int32) int32 {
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
	if h == 20474960 {
		goto g
	}
	x = 20474960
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
	if o == 20474960 {
		goto k
	}
	D = 20474960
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
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	ak = Fn4103(m, aj, 16958502, d)
	a = m.M
	c = ai
a:
	m.G0 = d + 16
	return c
b:
	X = 20199428
	Y = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < Y {
		c = X
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = Y + 1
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
	al = *(*int32)(unsafe.Add(a, _consts[127]))
	if al == 20474960 {
		c = 20475268
		goto a
	}
x:
	w = 0
	am = *(*int32)(unsafe.Add(a, _consts[128]))
	b = m.T0[am].(func(*base.Module, int32, int32) int32)(m, 20474960, w)
	a = m.M
	if b == w {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u
	*(*int32)(unsafe.Add(a, uint32(b+16))) = v
	*(*int32)(unsafe.Add(a, uint32(b+12))) = f
	*(*int32)(unsafe.Add(a, uint32(b+8))) = -1
	if b != 20199428 {
		c = b
		goto a
	}
	goto b
	goto b
}
func Fn6981(m *base.Module, l0 int32, l1 int32) int32 {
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
	if h == 20474960 {
		goto g
	}
	x = 20474960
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
	if o == 20474960 {
		goto k
	}
	D = 20474960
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
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	ak = Fn4103(m, aj, 16958502, d)
	a = m.M
	c = ai
a:
	m.G0 = d + 16
	return c
b:
	X = 20199428
	Y = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < Y {
		c = X
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = Y + 1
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
	al = *(*int32)(unsafe.Add(a, _consts[127]))
	if al == 20474960 {
		c = 20475268
		goto a
	}
x:
	w = 0
	am = *(*int32)(unsafe.Add(a, _consts[128]))
	b = m.T0[am].(func(*base.Module, int32, int32) int32)(m, 20474960, w)
	a = m.M
	if b == w {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u
	*(*int32)(unsafe.Add(a, uint32(b+16))) = v
	*(*int32)(unsafe.Add(a, uint32(b+12))) = f
	*(*int32)(unsafe.Add(a, uint32(b+8))) = -1
	if b != 20199428 {
		c = b
		goto a
	}
	goto b
	goto b
}
func Fn6982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, E, k, l, F, G, H, n, I, ah, J, o, p, h, ai, q int32
	var d, e, K, L, r, N, O, P, s, t, Q, R, S, u, T, aj int32
	var U, v, w, ak, i, al, x, f, g, V, W, y, X, Y, Z, z int32
	var A, aa, ab, ac, B, ad, am, ae, C, D, an, b, af, ag, c int32
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 20474960 {
		goto l
	}
	E = 20474960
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
	d = Fn6983(m, l0)
	a = m.M
	if d == q {
		c = q
		goto b
	}
	e = Fn532(m, l1, d)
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
	Fn2144(m, d)
	a = m.M
g:
	if e == 0 {
		c = q
		goto b
	}
	r = Fn6980(m, e, 20474960)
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
	Fn2144(m, e)
	a = m.M
	b = r
a:
	if b != 20199428 {
		c = b
		goto b
	}
h:
	af = 20199428
	ag = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < ag {
		c = af
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = ag + 1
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
	f = Fn6983(m, l1)
	a = m.M
	if f == x {
		c = x
		goto b
	}
	g = Fn532(m, l0, f)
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
	Fn2144(m, f)
	a = m.M
i:
	if g == 0 {
		c = x
		goto b
	}
	y = Fn6980(m, g, 20474960)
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
	Fn2144(m, g)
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
	if h == 20182860 {
		goto v
	}
	P = 20182860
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
	ak = Fn6984(m, l0, l1, 0)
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
	if i == 20182860 {
		goto C
	}
	Z = 20182860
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
	an = Fn6984(m, l1, l0, 0)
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
func Fn7010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn6972(m, r*s+q+(U-V+W)+-8, l2, l3, l4)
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
func Fn7045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	bN = *(*int32)(unsafe.Add(a, uint32(aF<<2)+uint32(_consts[129])))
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
	cd = *(*int32)(unsafe.Add(a, _consts[3]))
	ce = Fn4103(m, cd, 16898287, d)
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
	cc = *(*int32)(unsafe.Add(a, uint32(bk<<2)+uint32(_consts[129])))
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
		cf = *(*int32)(unsafe.Add(a, _consts[3]))
		cg = Fn4103(m, cf, 16898223, d+16)
		a = m.M
		p = -6
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if !(uint32(V) < 60) {
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = V
		ch = *(*int32)(unsafe.Add(a, _consts[3]))
		ci = Fn4103(m, ch, 16898255, d+32)
		a = m.M
		p = -6
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l7)))
	if !(uint32(bn) < 1000000) {
		*(*int32)(unsafe.Add(a, uint32(d)+48)) = bn
		cj = *(*int32)(unsafe.Add(a, _consts[3]))
		ck = Fn4103(m, cj, 16898182, d+48)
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
func Fn7208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, H, k, l, n, I, J, o, p, q, r, s, b, t, u, v int32
	var e, f, g, w, x, y, z, A, B, K, d, h, L, C, i, D int32
	var E, F, G, N, c int32
	_ = J
	j = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if j == 63 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	v = H
	e = j + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = e
	f = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = g + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(v+e<<2+4))) = l1
	if uint32(w) <= uint32(l2) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	x = l0 + 20
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = 1
	A = y + z
	*(*int32)(unsafe.Add(a, uint32(x))) = A
	B = l0 + 28
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = K + z
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = *(*int32)(unsafe.Add(a, uint32(d+y<<2+4)))
	if A != 64 {
		goto b
	}
	if g == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+260)))
	C = l0 + 36
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	if 15 < i {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0+i<<2+40))) = d
i:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = L
b:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		c = D
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		c = D
		goto a
	}
	Fn2144(m, h)
	a = m.M
	return 0
a:
	return c
d:
	k = l0 + 36
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		goto j
	}
	n = Fn2362(m, 264)
	a = m.M
	if n != 0 {
		b = n
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = Fn1132(m, I)
	a = m.M
k:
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
	Fn2144(m, l1)
	a = m.M
	return -1
c:
	t = l0 + 16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(t))) = b
	*(*int32)(unsafe.Add(a, uint32(u+260))) = b
	v = b
	e = 0
	goto e
j:
	o = l + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0+o<<2+40)))
	if p != 0 {
		b = p
		goto c
	}
	goto k
f:
	G = l0 + 28
	N = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = N + 1
	c = 0
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 133143986208
	goto b
h:
	Fn2365(m, d)
	a = m.M
	goto i
}
func Fn7212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2144(m, h)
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
	n = Fn2362(m, 264)
	a = m.M
	if n != 0 {
		b = n
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = Fn1132(m, J)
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
	Fn2144(m, l1)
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
	Fn2365(m, d)
	a = m.M
	goto i
}
func Fn7298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, e, z, ag, A, q, B, C, ah, ai, D, h, f, E, g, F int32
	var aj, b, k, G, ak, al, am, H, an, i, ao, I, r, l, ap, J int32
	var aq, K, s, n, ar, L, o, as, N, c, t, at, u, au, av, j int32
	var O, aw, P, Q, v, R, S, w, T, U, V, W, X, Y, Z, aa int32
	var ax, ab, ay, ac, p, ad, x, ae, y, d int32
	af = m.G0
	e = af - 16
	m.G0 = e
	z = Fn2158(m, l0, 20286236, e+12)
	a = m.M
	if z < 1 {
		D = z
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = Fn2163(m, ag)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = C
	if C != 0 {
		goto e
	}
	Fn2144(m, q)
	a = m.M
e:
	if A < 1 {
		D = A
		goto d
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ai, 17015398)
	a = m.M
	d = ah
a:
	m.G0 = e + 16
	return d
d:
	h = 0
	if D != 0 {
		d = h
		goto a
	}
	f = Fn571(m, l1)
	a = m.M
	if f == 0 {
		d = h
		goto a
	}
	E = Fn572(m, f)
	a = m.M
	if E == 0 {
		goto f
	}
	g = E
g:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	aj = m.G0
	b = aj - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if l0 == F {
		goto p
	}
	H = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 | H
	an = Fn2179(m, k, b+12, 20302124, b+8)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if -1 < an {
		goto q
	}
	if i&1 != 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	I = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto h
	}
	Fn2144(m, i)
	a = m.M
h:
	r = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l&1 != 0 {
		c = r
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	J = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		c = r
		goto b
	}
	Fn2144(m, l)
	a = m.M
	c = r
b:
	m.G0 = b + 16
	if c != 0 {
		goto r
	}
	t = 0
	at = m.G0
	u = at - 16
	m.G0 = u
	au = *(*int32)(unsafe.Add(a, _consts[112]))
	av = Fn4122(m, au)
	a = m.M
	if av == t {
		v = t
		goto i
	}
	j = Fn4125(m)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(j+36)))
	if O == 0 {
		goto j
	}
	aw = Fn1653(m, O, u+12)
	a = m.M
	Fn4127(m)
	a = m.M
	if aw != 27 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto k
	}
	Fn2144(m, j)
	a = m.M
k:
	v = 1
i:
	m.G0 = u + 16
	if v != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto l
	}
	Fn2144(m, g)
	a = m.M
l:
	w = 0
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		d = w
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U == 0 {
		y = w
		goto c
	}
	d = w
	goto a
c:
	Fn2144(m, f)
	a = m.M
	d = y
	goto a
f:
	aa = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(ax+88)))
	if ab == aa {
		ac = aa
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = ay
s:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if ac == 0 {
		goto t
	}
	if 1073741823 < p {
		d = h
		goto a
	}
	ad = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad == 0 {
		y = h
		goto c
	}
	d = h
	goto a
r:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto m
	}
	Fn2144(m, g)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	Fn2144(m, c)
	a = m.M
n:
	Z = Fn572(m, f)
	a = m.M
	if Z != 0 {
		g = Z
		goto g
	}
	goto f
p:
	G = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if G == 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if ak != 0 {
		c = 0
		goto b
	}
u:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, k, am, 16920368)
	a = m.M
	c = al
	goto b
q:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	K = -2
	s = Fn875(m, k, aq&K, i&K, e)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n&1 != 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	L = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		goto o
	}
	Fn2144(m, n)
	a = m.M
o:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o&1 != 0 {
		c = s
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	N = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		c = s
		goto b
	}
	Fn2144(m, o)
	a = m.M
	c = s
	goto b
j:
	Fn4105(m, j)
	a = m.M
	v = t
	goto i
t:
	x = 20198636
	if 1073741823 < p {
		d = x
		goto a
	}
	ae = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		d = x
		goto a
	}
	y = x
	goto c
}
func Fn7356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Z = Fn4245(m, 16895867, l2, 1, 2)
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
	c = Fn507(m, aa)
	a = m.M
	if c == 0 {
		goto k
	}
	if c != 0 {
		goto l
	}
	Fn4147(m, 16960771, 714)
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
	Fn2144(m, c)
	a = m.M
i:
	if n != -1 {
		e = n
		goto j
	}
k:
	I = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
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
	am = Fn1653(m, ak, o+12)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if an == 0 {
		v = am
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, ao, 16791302)
	a = m.M
	v = -1
p:
	m.G0 = o + 16
	if v != -1 {
		h = v
		goto c
	}
	L = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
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
		ad = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, ad, 16951298)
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
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, ah, 16803312)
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
		at = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, at, 17015398)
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
		av = *(*int32)(unsafe.Add(a, _consts[3]))
		aw = Fn4103(m, av, 16942620, f)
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
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	aD = Fn4103(m, aC, 17038391, f+16)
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
	j = b<<4 + 20252432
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
	aA = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, aA, 16929098)
	a = m.M
	d = az
	goto a
u:
	P = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e <= P^2147483647 {
		goto z
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, ay, 16929098)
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
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[88])))
	if r == aE {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[88]))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[90]))) = aG + -1
	Fn2197(m, r)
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
	g = Fn2372(m, 20)
	a = m.M
	if g != 0 {
		goto E
	}
	aI = Fn4137(m)
	a = m.M
	j = 0
	goto b
C:
	i = Fn2372(m, 16)
	a = m.M
	if i == 0 {
		aH = Fn4137(m)
		a = m.M
		j = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20189268
	S = *(*int32)(unsafe.Add(a, _consts[89]))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = S + 1
F:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	s = i
	goto D
E:
	V = b >> 31
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	W = *(*int32)(unsafe.Add(a, _consts[89]))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = W + 1
G:
	Fn2197(m, g)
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
func Fn7482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, as, at, au, av, aw, d, ax, ay, F, j, G, H, I, J, K int32
	var L, N, az, aA, aB, k, e, x, O, aC, P, y, Q, R, c, S int32
	var T, U, aD, V, p, W, X, q, aE, r, s, Y, Z, t, aF, u int32
	var f, z, aa, aG, ab, A, ac, ad, l, aH, aI, ae, n, aJ, v, g int32
	var B, af, aK, ag, C, ah, ai, b, D, aj, h, aL, E, ak, w, al int32
	var am, an, ao, o, ap, aq, i int32
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(0 < ar) {
		as = 0
		at = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, at, 16801249)
		a = m.M
		return as
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if au != 0 {
		av = 0
		aw = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, aw, 16954031)
		a = m.M
		return av
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d == 0 {
		ax = 0
		ay = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, ay, 16954031)
		a = m.M
		return ax
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
l:
	j = Fn2167(m, d, 20286236)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
i:
	if j == 0 {
		return 0
	}
	I = Fn2163(m, j)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto j
	}
	Fn2144(m, j)
	a = m.M
j:
	L = 0
	if I < L {
		i = L
		goto a
	}
	N = 20198636
	if I != 0 {
		i = N
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if az != 0 {
		i = N
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if aA == 0 {
		goto c
	}
	aB = m.G0
	k = aB - 16
	m.G0 = k
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e != 0 {
		goto m
	}
	x = 0
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if x < aC {
		goto n
	}
	Fn4116(m, O, 16801249)
	a = m.M
	c = x
d:
	m.G0 = k + 16
	if c == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	q = 0
	aE = m.G0
	r = aE - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l0
	s = Fn873(m, 20290124, r+12, -2147483647, q)
	a = m.M
	if s != 0 {
		goto p
	}
	t = -1
g:
	m.G0 = r + 16
	if t < 0 {
		goto q
	}
	aF = m.G0
	u = aF - 16
	m.G0 = u
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if f != 0 {
		goto r
	}
	z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if z < aG {
		goto s
	}
	Fn4116(m, aa, 16801249)
	a = m.M
	l = z
e:
	m.G0 = u + 16
	return l
a:
	return i
o:
	U = 0
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	V = aD + 88
	p = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	if p == U {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto h
	}
	Fn2144(m, p)
	a = m.M
h:
	goto c
m:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
t:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e
	y = Fn873(m, 20282544, k+8, -2147483646, 0)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		c = y
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		c = y
		goto d
	}
	Fn2144(m, e)
	a = m.M
	c = y
	goto d
n:
	Fn4116(m, O, 16954031)
	a = m.M
	c = x
	goto d
q:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = aI + 88
	n = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH
	aJ = m.G0
	v = aJ - 16
	m.G0 = v
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if g != 0 {
		goto u
	}
	B = 0
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if B < aK {
		goto v
	}
	Fn4116(m, af, 16801249)
	a = m.M
	b = B
f:
	m.G0 = v + 16
	if n != 0 {
		goto w
	}
	return b
p:
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Y {
		t = q
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Z
	if Z != 0 {
		t = q
		goto g
	}
	Fn2144(m, s)
	a = m.M
	t = q
	goto g
r:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
x:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = f
	A = Fn873(m, 20286208, u+12, -2147483647, 0)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		l = A
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		l = A
		goto e
	}
	Fn2144(m, f)
	a = m.M
	l = A
	goto e
s:
	Fn4116(m, aa, 16954031)
	a = m.M
	l = z
	goto e
u:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = g
	C = Fn873(m, 20286208, v+12, -2147483647, 0)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		b = C
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		b = C
		goto f
	}
	Fn2144(m, g)
	a = m.M
	b = C
	goto f
v:
	Fn4116(m, af, 16954031)
	a = m.M
	b = B
	goto f
w:
	if n == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = D + 88
	h = *(*int32)(unsafe.Add(a, uint32(aj)))
	if h != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = n
k:
	o = 0
	if b == o {
		i = o
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		i = o
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		i = o
		goto a
	}
	Fn2144(m, b)
	a = m.M
	i = o
	goto a
b:
	goto k
z:
	aL = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aL == 0 {
		goto A
	}
	E = D + 88
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = ak
	Fn1104(m, h, n)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	if w == ak {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	if am != 0 {
		goto b
	}
	Fn2144(m, w)
	a = m.M
	goto k
A:
	*(*int32)(unsafe.Add(a, uint32(D+88))) = n
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
	goto b
}
func Fn7747(m *base.Module, l0 int32) {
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
	aG = Fn4673(m, g, i+15, s, -1, 0, s)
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if t != 0 {
		goto q
	}
	K = 1
r:
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(K)
	if t == 0 {
		goto s
	}
	aL = Fn4595(m, 20243960, -1, 0)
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
	j = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	aN = base.B2i32(j == 1)
	if j == 1 {
		goto u
	}
	Q = j
v:
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(Q)
	if j == 1 {
		goto w
	}
	Fn4611(m, 20243960)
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
	aR = Fn5113(m, aQ)
	a = m.M
	if aR == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, _consts[6]))
	aT = Fn12646(m, 17055761, 39, 1, aS)
	a = m.M
d:
	Fn2361(m, d)
	a = m.M
p:
	Fn2361(m, l0)
	a = m.M
x:
	be = 920
	z = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if z != 0 {
		goto y
	}
	al = 1
z:
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(al)
	if z == 0 {
		goto A
	}
	bf = Fn4595(m, 20243960, -1, 0)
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
	p = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	bh = base.B2i32(p == 1)
	if p == 1 {
		goto C
	}
	aq = p
D:
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(aq)
	if p == 1 {
		goto f
	}
	ar = 20243960
	as = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if as&1 == 0 {
		goto g
	}
	h = as
E:
	if h&2 == 0 {
		goto F
	}
	Fn4674(m, ar, 1904, ar)
	a = m.M
f:
	B = c + 37
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bk)
	if uint32(bj) < 2 {
		goto G
	}
	Fn4675(m, B)
	a = m.M
G:
	au = c + 40
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = av + -1
	if 1 < av {
		goto H
	}
	bl = 920
	C = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if C != 0 {
		goto I
	}
	aw = 1
J:
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(aw)
	if C == 0 {
		goto K
	}
	bm = Fn4595(m, 20243960, -1, 0)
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
	q = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	bo = base.B2i32(q == 1)
	if q == 1 {
		goto M
	}
	aB = q
N:
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(aB)
	if q == 1 {
		goto O
	}
	Fn4611(m, 20243960)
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
	bs = Fn5113(m, br)
	a = m.M
	if bs == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, _consts[6]))
	bu = Fn12646(m, 17055761, 39, 1, bt)
	a = m.M
h:
	Fn2361(m, c)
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
	aU = Fn5115(m)
	a = m.M
	k = b + 16
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aV | 2
	*(*int32)(unsafe.Add(a, uint32(b+108))) = aU
	aW = *(*int32)(unsafe.Add(a, _consts[131]))
	if aW != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = b
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aX | 8
R:
	if b != 0 {
		goto S
	}
	Fn4734(m, 16956039, 17037819)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	l = Fn860(m, a3, a0, a1, a2)
	a = m.M
	if l != 0 {
		goto U
	}
	T = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[132]))
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if U == T {
		V = T
		goto V
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = a6
V:
	a7 = Fn4118(m, V, a4)
	a = m.M
	if a7 == 0 {
		goto W
	}
	W = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2144(m, n)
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
	Fn2144(m, w)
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
	Fn2144(m, x)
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
	Fn2144(m, o)
	a = m.M
b:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Fn7729(m, bb)
	a = m.M
	Fn2361(m, l0)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aj = bc + 3708
	bd = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bd + -1
	Fn4760(m, b)
	a = m.M
	if b == 0 {
		goto X
	}
	y = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = y
	*(*int32)(unsafe.Add(a, _consts[1])) = y
	Fn4763(m, b, 1, y)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if b != ak+114856 {
		goto Y
	}
	base.MemoryCopy(m, b, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(ak+3700))) = b
Z:
	goto x
S:
	Fn4781(m, b)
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
	Fn2144(m, l)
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
	Fn4120(m, 16980026, f, 0)
	a = m.M
	m.G0 = v + aa
	goto a
X:
	Fn4734(m, 16791564, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn2361(m, b)
	a = m.M
	goto Z
y:
	al = z
	goto z
C:
	aq = 0
	goto D
g:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	goto g
F:
	e = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	bi = base.B2i32(e == h&255)
	if e == h&255 {
		goto ab
	}
	at = e
ac:
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(at)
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
func Fn7878(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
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
				Fn2144(m, f)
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
				Fn2144(m, g)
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
				Fn2144(m, h)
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
					Fn2144(m, b)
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
func Fn7883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, O, f, P, Q, b, i, r, s, R, t, S, j, T, g, u int32
	var v, w, h, k, x, U, y, z, A, B, C, V, W, X, e, D int32
	var E, l, p, Y, Z, aa, n, ab, F, ac, G, ad, o, q, H, I int32
	var J, K, L, N, ae, d int32
	c = 0
	O = m.G0
	f = O - 16
	m.G0 = f
	P = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	b = Fn7891(m, P, l1, l2, Q)
	a = m.M
	if b == c {
		d = c
		goto a
	}
	i = Fn2165(m, b)
	a = m.M
	if i != -1 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		d = c
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = c
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = c
a:
	m.G0 = f + 16
	return d
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	t = 12
	S = m.G0
	j = S - 16
	m.G0 = j
	T = Fn1781(m, R, b, i, j+t)
	a = m.M
	if T != -3 {
		goto h
	}
	h = -1
	k = 0
c:
	*(*int32)(unsafe.Add(a, uint32(f+t))) = k
	m.G0 = j + 16
	if h < 1 {
		goto i
	}
	x = l0 + 40
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z == 0 {
		goto e
	}
b:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = ae
	goto a
e:
	Fn2144(m, b)
	a = m.M
	goto b
i:
	if -1 < h {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		d = c
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		d = c
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = c
	goto a
h:
	g = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if g == 0 {
		u = 0
		h = u
		k = u
		goto c
	}
	v = 1
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		h = v
		k = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
	h = v
	k = g
	goto c
j:
	C = l0 + 52
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn860(m, X, W, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	if e != 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		d = c
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		d = c
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = c
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	p = *(*int32)(unsafe.Add(a, uint32(l+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if Y&32 != 0 {
		goto l
	}
	if p == 20193232 {
		goto m
	}
	Z = Fn2627(m, p, 20193232)
	a = m.M
	if Z == 0 {
		goto n
	}
m:
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aa, 16792923)
	a = m.M
	o = -1
d:
	if -1 < o {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	if I != 0 {
		goto f
	}
	Fn2144(m, q)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = c
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = c
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = c
	goto a
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto b
	}
	goto e
l:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if ab != 20193444 {
		goto p
	}
	if 1073741823 < n {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
q:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
r:
	ac = Fn1805(m, l, b, i, e)
	a = m.M
	o = ac
	goto d
n:
	Fn4147(m, 16960634, 2852)
	a = m.M
	o = -1
	goto d
p:
	if 1073741823 < n {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
s:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
t:
	ad = Fn1806(m, l, b, i, e)
	a = m.M
	o = ad
	goto d
}
func Fn8153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
					Fn8134(m, e, g)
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
						Fn8134(m, o, g)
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
					Fn8134(m, j, k)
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
						Fn8134(m, l, k)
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
func Fn8162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
					Fn8143(m, e, g)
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
						Fn8143(m, o, g)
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
					Fn8143(m, j, k)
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
						Fn8143(m, l, k)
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
func Fn8227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, b, h, o, p, q, f, c, y, d, g, e, z, A, B, C int32
	var r, D, E, i, F, s, G, t, j, H, I, k, u, J, l, K int32
	var L, N, v, n, O int32
	var w, P, Q, R int64
	_, _, _ = H, K, O
	x = m.G0
	b = x - 80
	m.G0 = b
	switch l0 + -11 {
	case 0, 2:
		i = 1
		goto b
	default:
	}
	if 13 <= uint32(l0) {
		goto c
	}
	if int32(base.Ui32(int32(6143))>>(uint(l0)%32))&1 == 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))))
	o = 1
	if h != 0 {
		goto e
	}
	f = 0
d:
	c = Fn12723(m, f)
	a = m.M
	if c == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if y&3 == 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), f)
a:
	if c == 0 {
		goto f
	}
	d = Fn8228(m, l0)
	a = m.M
	if d == 0 {
		goto g
	}
	g = Fn8228(m, l0)
	a = m.M
	if g != 0 {
		goto h
	}
	r = d
i:
	Fn12726(m, r)
	a = m.M
g:
	Fn12726(m, c)
	a = m.M
f:
	i = 4
b:
	m.G0 = b + 80
	return i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1152
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961410
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	N = m.G0
	v = 16
	n = N - v
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	O = Fn12717(m, L, 17054609, b)
	a = m.M
	m.G0 = n + v
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1152
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16961410
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	k = 16
	u = b + k
	J = m.G0
	l = J - k
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	K = Fn12717(m, I, 17054609, u)
	a = m.M
	m.G0 = l + k
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 109
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16961410
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	s = b + 48
	G = m.G0
	t = 16
	j = G - t
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	H = Fn12717(m, F, 17055801, s)
	a = m.M
	m.G0 = j + t
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	Q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	R = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	Fn8229(m, l1, c, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	i = 0
	goto b
e:
	w = base.I64_extend_i32_u(h) * base.I64_extend_i32_u(o)
	p = base.I32_wrap_i64(w)
	if uint32(o|h) < 65536 {
		f = p
		goto d
	}
	if base.I32_wrap_i64(int64(uint64(w)>>32)) != 0 {
		goto m
	}
	q = p
n:
	f = q
	goto d
m:
	q = -1
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	P = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[134]))))
	e = Fn12723(m, 24)
	a = m.M
	if e != 0 {
		goto l
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 14 <= uint32(z) {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn12726(m, A)
	a = m.M
	Fn12726(m, d)
	a = m.M
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 14 <= uint32(B) {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn12726(m, C)
	a = m.M
	r = g
	goto i
}
func Fn8260(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, i, j, c, z, k, A, B, l, C, D, g, n, o, p int32
	var d, E, q, F, r, G, s, t, u, v, H, w, x, I, h, e int32
	var J, K, L, f int32
	y = m.G0
	b = y - 1040
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0+144)))
	if i == 0 {
		goto b
	}
	j = b + 4
	base.MemoryFill(m, j, int32(255), int32(1024))
	c = l0 + 636
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1028)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	B = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, A, l1, j)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	*(*int32)(unsafe.Add(a, uint32(l0+272))) = l
	C = *(*int32)(unsafe.Add(a, uint32(b)+1028))
	*(*int32)(unsafe.Add(a, uint32(l0+260))) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D + -1
	if B == k {
		h = l
		goto c
	}
	g = Fn8243(m, l0, 1908, 5238)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+256))) = g
	if g != 0 {
		goto d
	}
	n = l0 + 272
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto e
	}
	p = 1
	d = l0 + 636
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = E + p
	q = l0 + 260
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	m.T0[o].(func(*base.Module, int32))(m, F)
	a = m.M
	r = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = G + -1
	f = p
a:
	m.G0 = b + 1040
	return f
b:
	f = 18
	goto a
c:
	if h == 0 {
		goto f
	}
	e = l0 + 636
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	m.T0[h].(func(*base.Module, int32))(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+272))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L + -1
f:
	*(*int32)(unsafe.Add(a, uint32(l0+260))) = 0
	goto b
d:
	s = l0 + 268
	t = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	u = 0
	if t != 0 {
		goto g
	}
	v = u
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	if H != 0 {
		goto i
	}
	w = 4464
j:
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, b+4, v, l0)
	a = m.M
	if x == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+164))) = x
	f = u
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0+260))) = 0
	f = 1
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0+272)))
	h = I
	goto c
g:
	v = 4462
	goto h
i:
	w = 4463
	goto j
}
func Fn8513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[135]))))
	j = 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	w = *(*int32)(unsafe.Add(a, uint32(v<<5|int32(uint32(k)>>3)&28)+uint32(_consts[136])))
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[137]))))
	p = 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b+p))))
	B = *(*int32)(unsafe.Add(a, uint32(A<<5|int32(uint32(q)>>3)&28)+uint32(_consts[136])))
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
func Fn8591(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, w, x, y, d, h, z, j, k, A, B, p, C, i, l int32
	var n, D, E, e, F, q, G, f, P, g, r, H, I, Q, J, s int32
	var K, t, R, S, T, U, V, W, u, o, L, v, X, Y, Z, c int32
	var aa, N int64
	O = m.G0
	b = O - 16
	m.G0 = b
	w = l2 & 1
	if w == 0 {
		goto g
	}
	e = int32(uint32(l2) >> 1)
b:
	if e != 0 {
		goto h
	}
	q = 1
i:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if w == G {
		goto c
	}
	f = int32(uint32(l2) >> 1)
	if uint32(f) <= uint32(e) {
		goto j
	}
	P = m.G0
	g = P - 16
	m.G0 = g
	r = f + 0
	if uint32(f) <= uint32(r) {
		goto k
	}
	H = 0
	Fn8633(m, H, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Z = m.G0
	c = Z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 86
	*(*int32)(unsafe.Add(a, uint32(c))) = 20102920
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19624040
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 15
	N = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(N)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(N)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19624056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y
	aa = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.G0 = b + 16
	return
c:
	X = Fn8682(m, b, 19624072, l1, l2)
	a = m.M
	if X != 0 {
		goto l
	}
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	goto c
n:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x == 0 {
		goto m
	}
	y = 0
	d = x
	h = y
	z = l1
	j = y
p:
	k = z + 1
	if -1 < base.I32_extend8_s(d) {
		goto q
	}
	if d&255 != 128 {
		goto r
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	i = h + A
	l = k + A + 2
	n = j
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if D != 0 {
		d = D
		h = i
		z = l
		j = n
		goto p
	}
	if n&base.B2i32(uint32(i) < 16) != 0 {
		e = 0
		goto b
	}
	E = i << 1
	if E <= -1 {
		goto o
	}
	e = E
	goto b
q:
	C = d & 255
	i = h + C
	l = k + C
	n = j
	goto e
r:
	B = base.I32_rotr(d&3, int32(8))
	p = 2
	i = h
	l = k + int32(uint32(B<<5&1073741824|B<<7)>>29) + int32(uint32(d)>>1)&p + int32(uint32(d)>>(uint(p)%32))&p
	n = base.B2i32(h == 0) | j
	goto e
h:
	F = Fn12723(m, e)
	a = m.M
	if F == 0 {
		goto n
	}
	q = F
	goto i
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v + f
	goto d
f:
	if f == 0 {
		v = o
		goto a
	}
	base.MemoryCopy(m, L+o, l1, f)
	v = o
	goto a
j:
	u = 0
	if f == u {
		v = u
		goto a
	}
	o = u
	L = q
	goto f
s:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = W
	L = V
	goto f
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = I << 1
	if uint32(r) < uint32(J) {
		goto t
	}
	s = r
u:
	K = 8
	if uint32(K) < uint32(s) {
		goto v
	}
	t = K
w:
	Fn11123(m, g+4, I, Q, t)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if R != 1 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, S, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	s = J
	goto u
v:
	t = s
	goto w
x:
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	m.G0 = g + 16
	goto s
}
func Fn8593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Q, am, b, R, an, j, ao, ap, S, aq, x, y, l, T, d, c int32
	var n, ar, as, U, h, z, o, V, at, e, A, W, X, au, Y, Z int32
	var B, C, av, aw, ax, ay, az, aA, aB, p, D, q, E, F, r, k int32
	var s, aa, aC, f, G, ab, ac, aD, ad, ae, H, I, aE, aF, aG, aH int32
	var aI, aJ, t, u, J, K, af, i, aK, v, ag, aL, g, L, ah, ai int32
	var aM, aj, ak, N, O, aN, aO, aP, aQ, aR, aS, w, al, P int32
	var aT int64
	Q = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	if uint32(l6) < uint32(l4) {
		y = Q
		l = 1
		goto d
	}
	if l2 <= -1 {
		goto h
	}
	R = 0
	if l2 == R {
		y = R
		l = 1
		goto d
	}
	an = m.G0
	j = an - 16
	m.G0 = j
	if 1 <= uint32(l2) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	ao = Fn12730(m, j+12, 4, l2)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ao != 0 {
		goto j
	}
	S = ap
k:
	x = S
l:
	m.G0 = j + 16
	if x == 0 {
		goto m
	}
	y = l2
	l = x
d:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	Fn8629(m, b+16, l1, l2, l3, l4)
	a = m.M
	d = T
	c = Q
	n = l
n:
	Fn8630(m, b+84, b+16)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar != 1 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h = U - d
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(h) <= uint32(z-c) {
		goto p
	}
	o = b + 4
	V = 1
	at = m.G0
	e = at - 16
	m.G0 = e
	A = h + c
	if uint32(h) <= uint32(A) {
		goto q
	}
	W = 0
	Fn8633(m, W, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aq = Fn12722(m, l2)
	a = m.M
	x = aq
	goto l
j:
	S = 0
	goto k
o:
	i = l2 - d
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(i) <= uint32(aK-c) {
		goto r
	}
	v = b + 4
	ag = 1
	aL = m.G0
	g = aL - 16
	m.G0 = g
	L = i + c
	if uint32(i) <= uint32(L) {
		goto s
	}
	ah = 0
	Fn8633(m, ah, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = E + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if uint32(l6) <= uint32(F-k) {
		goto t
	}
	s = b + 4
	aa = 1
	aC = m.G0
	f = aC - 16
	m.G0 = f
	G = l6 + k
	if uint32(l6) <= uint32(G) {
		goto u
	}
	ab = 0
	Fn8633(m, ab, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if h == 0 {
		E = p
		F = D
		r = q
		goto a
	}
	base.MemoryCopy(m, q+p, l1+d, h)
	E = p
	F = D
	r = q
	goto a
p:
	if U == d {
		E = c
		F = z
		r = n
		goto a
	}
	p = c
	D = z
	q = n
	goto e
v:
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = aB
	D = az
	q = aA
	goto e
q:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	au = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Y = 8
	Z = X << 1
	if uint32(A) < uint32(Z) {
		goto w
	}
	B = A
x:
	if uint32(B) < uint32(Y) {
		goto y
	}
	C = B
z:
	Fn8635(m, e+4, X, au, C, V, V)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if av != 1 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, aw, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	B = Z
	goto x
y:
	C = Y
	goto z
A:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ay
	m.G0 = e + 16
	goto v
b:
	af = J + l6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	d = as
	c = af
	n = K
	goto n
f:
	if l6 == 0 {
		J = t
		K = u
		goto b
	}
	base.MemoryCopy(m, u+t, l5, l6)
	J = t
	K = u
	goto b
t:
	if l6 == 0 {
		J = k
		K = r
		goto b
	}
	t = k
	u = r
	goto f
B:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = aJ
	u = aI
	goto f
u:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ad = 8
	ae = ac << 1
	if uint32(G) < uint32(ae) {
		goto C
	}
	H = G
D:
	if uint32(H) < uint32(ad) {
		goto E
	}
	I = H
F:
	Fn8635(m, f+4, ac, aD, I, aa, aa)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aE != 1 {
		goto G
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, aF, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	H = ae
	goto D
E:
	I = ad
	goto F
G:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aH
	m.G0 = f + 16
	goto B
c:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P + i
	m.G0 = b + 96
	return
g:
	if i == 0 {
		P = w
		goto c
	}
	base.MemoryCopy(m, al+w, l1+d, i)
	P = w
	goto c
r:
	if l2 == d {
		P = c
		goto c
	}
	w = c
	al = n
	goto g
H:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = aS
	al = aR
	goto g
s:
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	aM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aj = 8
	ak = ai << 1
	if uint32(L) < uint32(ak) {
		goto I
	}
	N = L
J:
	if uint32(N) < uint32(aj) {
		goto K
	}
	O = N
L:
	Fn8635(m, g+4, ai, aM, O, ag, ag)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aN != 1 {
		goto M
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, aO, aP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	N = ak
	goto J
K:
	O = aj
	goto L
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = O
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aQ
	m.G0 = g + 16
	goto H
}
func Fn8935(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, b, z, r, c, s, ad, ae, e, af, A, ag, ah, ai, B, C int32
	var aj, ak, t, al, u, D, j, E, F, am, an, ao, ap, aq, ar, as int32
	var at, au, v, w, G, av, H, I, J, aw, ax, K, h, ay, az, L int32
	var aA, aB, aC, f, N, aD, aE, O, P, x, Q, o, aF, aG, R, S int32
	var T, aH, U, k, aI, aJ, V, W, aK, aL, l, aM, aN, X, Y, g int32
	var aO, aP, d, aQ, aR, p, n, Z, q, aa, aS, i int32
	var y, ab, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	ac = m.G0
	b = ac - 80
	m.G0 = b
	if l2 != 0 {
		goto k
	}
	J = 4
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if aw == 3 {
		L = 20514912
		goto m
	}
	ax = m.G0
	K = 16
	h = ax - K
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 19606848
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	Fn8573(m, b+40, 20514872, 4618, 19579947, 36, h+4)
	a = m.M
	m.G0 = h + K
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ay != 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+44))
	L = az
m:
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn8599(m, b+40, aA, aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aC != 1 {
		goto o
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	f = b + 4
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if N == 2 {
		goto c
	}
	if N != 0 {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aD == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = aE
q:
	Fn12725(m, U)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if k == 0 {
		goto a
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[139]))
	if aI < aJ {
		goto r
	}
	Fn8601(m, k)
	a = m.M
a:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aK < 1 {
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Fn12725(m, aL)
	a = m.M
s:
	l = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if l == 0 {
		goto b
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[139]))
	if aM < aN {
		goto t
	}
	Fn8601(m, l)
	a = m.M
f:
	m.G0 = b + 80
	return
n:
	aS = m.G0
	i = aS - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 36
	*(*int32)(unsafe.Add(a, uint32(i))) = 19579947
	Fn11408(m, b+48)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8594(m, 16963262, i+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8571(m, 4, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	z = l2 << 2
	r = Fn12723(m, z)
	a = m.M
	if r == 0 {
		goto u
	}
	c = l1
	s = 0
v:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c+28))))
	if ad == 3 {
		goto w
	}
	ae = m.G0
	e = ae - 16
	m.G0 = e
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(A)
	if af != A {
		goto h
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = ag
	ai = Fn4272(m)
	a = m.M
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(B)
	if B == C {
		goto x
	}
	Fn4273(m, ai)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = ah
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if ak == aj {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	t = *(*int32)(unsafe.Add(a, _consts[141]))
	if 2 < uint32(t) {
		goto z
	}
	al = Fn11390(m, t)
	a = m.M
	j = al
A:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = E + -1
	ab = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if E != 1 {
		goto B
	}
	Fn11391(m, j)
	a = m.M
B:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ab
	if y == ab {
		goto C
	}
y:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	am = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = F
	an = Fn4272(m)
	a = m.M
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if ao == 3 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	Fn11404(m, c+28, e+8)
	a = m.M
D:
	Fn4273(m, an)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = am
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if aq == ap {
		goto E
	}
	Fn8563(m)
	a = m.M
E:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ar != 1 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if as != 0 {
		goto i
	}
	m.G0 = e + 16
	v = c + 24
F:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		H = w
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	H = av
G:
	*(*int32)(unsafe.Add(a, uint32(r+s))) = H
	I = s + 4
	if l2<<2 != I {
		c = c + 32
		s = I
		goto v
	}
	J = r
	goto l
w:
	at = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if at != 1 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if au != 0 {
		goto g
	}
	v = c + 24
	goto F
i:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn11405(m, e, e+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10203(m, e+8, 17063712, 20103702, 20103736)
	a = m.M
	goto j
z:
	u = t + -8
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
	if D <= -1 {
		goto j
	}
	j = u
	goto A
o:
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = aO
	aX = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(g)+60)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = a0
	aP = m.G0
	d = aP - 32
	m.G0 = d
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+87)))
	if aR&64 != 0 {
		goto H
	}
	p = *(*int32)(unsafe.Add(a, _consts[142]))
	n = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = n + 1
	if n == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	if n != 0 {
		goto d
	}
	Fn2144(m, p)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = Z + 1
I:
	q = Fn12722(m, 8)
	a = m.M
	if q == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19764944
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aa)
K:
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	m.G0 = d + 32
	goto f
p:
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if P == 0 {
		goto L
	}
	x = O
	Q = P
M:
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[139]))
	if aF < aG {
		goto N
	}
	Fn8601(m, o)
	a = m.M
e:
	T = Q + -1
	if T != 0 {
		x = x + 4
		Q = T
		goto M
	}
L:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aH == 0 {
		goto c
	}
	U = O
	goto q
N:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto e
	}
	Fn2144(m, o)
	a = m.M
	goto e
r:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
	goto a
b:
	goto f
t:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
	goto b
J:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8565(m, d, g)
	a = m.M
	goto K
}
func Fn9024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, b, ad, ae, af, q, r, s, t, ag, ah, G, ai, u, aj, f int32
	var ak, d, al, v, H, am, w, an, I, J, K, g, ao, l, L, ap int32
	var n, aq, x, ar, y, N, as, z, at, O, au, av, aw, A, ax, h int32
	var ay, e, az, B, P, aA, C, aB, Q, R, S, i, aC, o, T, aD int32
	var p, aE, D, aF, E, U, aG, F, aH, V, aI, aJ, aK, aL, c int32
	var aM, aN, aO, aP, aQ, aR, j, W, k, X, Y int64
	var Z, aa, ab float64
	_, _, _, _ = ak, au, ay, aI
	ac = m.G0
	b = ac - 96
	m.G0 = b
	Fn8853(m, b+8, l2)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad != 1 {
		goto h
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	Fn8999(m, b+80, b+48)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
a:
	m.G0 = b + 96
	return
i:
	aL = m.G0
	c = aL - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	Y = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(Y)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(Y)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(af)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	aR = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	switch l1 & 255 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 80
	ag = Fn8850(m, b+48, b+8)
	a = m.M
	if ag != 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9023(m, l0, l3, G, ai)
	a = m.M
	if ah == 0 {
		goto a
	}
	Fn12726(m, G)
	a = m.M
	goto a
k:
	aa = float64(1000)
	A = 255
	ab = base.F64_add(base.F64_div(base.F64_convert_i32_u(t), aa), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(s&A), float64(3.6e+06)), base.F64_mul(base.F64_convert_i32_u(r&A), float64(60000))), base.F64_mul(base.F64_convert_i32_u(q&A), aa)))
	ax = m.G0
	h = ax - 32
	m.G0 = h
	k = base.I64_reinterpret_f64(ab)
	X = k & 9218868437227405312
	if k&4503599627370495 != 0 {
		goto l
	}
	if X != 9218868437227405312 {
		goto b
	}
	ay = base.B2i32(-1 < k)
	if -1 < k {
		goto m
	}
	e = 9
n:
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(e) <= uint32(az-B) {
		C = B
		goto o
	}
	P = 1
	Fn8631(m, l3, B, e, P, P)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = aA
o:
	if e == 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < k {
		goto q
	}
	Q = 19580168
r:
	base.MemoryCopy(m, aB+C, Q, e)
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = C + e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = h + 32
	goto a
j:
	u = 255
	Z = base.F64_add(base.F64_div(base.F64_convert_i32_u(t), float64(1e+06)), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(s&u), float64(3600)), base.F64_mul(base.F64_convert_i32_u(r&u), float64(60))), base.F64_convert_i32_u(q&u)))
	aj = m.G0
	f = aj - 32
	m.G0 = f
	j = base.I64_reinterpret_f64(Z)
	W = j & 9218868437227405312
	if j&4503599627370495 != 0 {
		goto s
	}
	if W != 9218868437227405312 {
		goto d
	}
	ak = base.B2i32(-1 < j)
	if -1 < j {
		goto t
	}
	d = 9
u:
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(d) <= uint32(al-v) {
		w = v
		goto v
	}
	H = 1
	Fn8631(m, l3, v, d, H, H)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = am
v:
	if d == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < j {
		goto x
	}
	I = 19580168
y:
	base.MemoryCopy(m, an+w, I, d)
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = w + d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = f + 32
	goto a
z:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(ar-y) {
		z = y
		goto A
	}
	N = 1
	Fn8631(m, l3, y, 3, N, N)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = as
A:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z + 3
	at = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	O = at + z
	au = 0
	av = int32(*(*uint16)(unsafe.Add(a, _consts[143])))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(av)
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	*(*uint8)(unsafe.Add(a, uint32(O)+2)) = uint8(aw)
	goto e
d:
	J = f + 8
	K = Fn9199(m, Z, J)
	a = m.M
	g = K - J
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(g) <= uint32(ao-l) {
		goto B
	}
	L = 1
	Fn8631(m, l3, l, g, L, L)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = ap
C:
	if g == 0 {
		x = n
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aq+n, f+8, g)
	x = n
f:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + g
	goto e
s:
	if W == 9218868437227405312 {
		goto z
	}
	goto d
t:
	d = 8
	goto u
x:
	I = 19580177
	goto y
B:
	if K == f+8 {
		x = l
		goto f
	}
	n = l
	goto C
D:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aF-E) {
		F = E
		goto E
	}
	U = 1
	Fn8631(m, l3, E, 3, U, U)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	F = aG
E:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = F + 3
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	V = aH + F
	aI = 0
	aJ = int32(*(*uint16)(unsafe.Add(a, _consts[143])))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	*(*uint8)(unsafe.Add(a, uint32(V)+2)) = uint8(aK)
	goto c
b:
	R = h + 8
	S = Fn9199(m, ab, R)
	a = m.M
	i = S - R
	aC = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(i) <= uint32(aC-o) {
		goto F
	}
	T = 1
	Fn8631(m, l3, o, i, T, T)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = aD
G:
	if i == 0 {
		D = p
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aE+p, h+8, i)
	D = p
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = D + i
	goto c
l:
	if X == 9218868437227405312 {
		goto D
	}
	goto b
m:
	e = 8
	goto n
q:
	Q = 19580177
	goto r
F:
	if S == h+8 {
		D = o
		goto g
	}
	p = o
	goto G
}
func Fn9054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, b, ad, ae, af, q, r, s, t, ag, ah, G, ai, u, aj, f int32
	var ak, d, al, v, H, am, w, an, I, J, K, g, ao, l, L, ap int32
	var n, aq, x, ar, y, N, as, z, at, O, au, av, aw, A, ax, h int32
	var ay, e, az, B, P, aA, C, aB, Q, R, S, i, aC, o, T, aD int32
	var p, aE, D, aF, E, U, aG, F, aH, V, aI, aJ, aK, aL, c int32
	var aM, aN, aO, aP, aQ, aR, j, W, k, X, Y int64
	var Z, aa, ab float64
	_, _, _, _ = ak, au, ay, aI
	ac = m.G0
	b = ac - 96
	m.G0 = b
	Fn8853(m, b+8, l2)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad != 1 {
		goto h
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	Fn8999(m, b+80, b+48)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
a:
	m.G0 = b + 96
	return
i:
	aL = m.G0
	c = aL - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	Y = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(Y)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(Y)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(af)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	aR = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	switch l1 & 255 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 80
	ag = Fn8850(m, b+48, b+8)
	a = m.M
	if ag != 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9052(m, l0, l3, G, ai)
	a = m.M
	if ah == 0 {
		goto a
	}
	Fn12726(m, G)
	a = m.M
	goto a
k:
	aa = float64(1000)
	A = 255
	ab = base.F64_add(base.F64_div(base.F64_convert_i32_u(t), aa), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(s&A), float64(3.6e+06)), base.F64_mul(base.F64_convert_i32_u(r&A), float64(60000))), base.F64_mul(base.F64_convert_i32_u(q&A), aa)))
	ax = m.G0
	h = ax - 32
	m.G0 = h
	k = base.I64_reinterpret_f64(ab)
	X = k & 9218868437227405312
	if k&4503599627370495 != 0 {
		goto l
	}
	if X != 9218868437227405312 {
		goto b
	}
	ay = base.B2i32(-1 < k)
	if -1 < k {
		goto m
	}
	e = 9
n:
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(e) <= uint32(az-B) {
		C = B
		goto o
	}
	P = 1
	Fn8631(m, l3, B, e, P, P)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = aA
o:
	if e == 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < k {
		goto q
	}
	Q = 19580168
r:
	base.MemoryCopy(m, aB+C, Q, e)
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = C + e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = h + 32
	goto a
j:
	u = 255
	Z = base.F64_add(base.F64_div(base.F64_convert_i32_u(t), float64(1e+06)), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(s&u), float64(3600)), base.F64_mul(base.F64_convert_i32_u(r&u), float64(60))), base.F64_convert_i32_u(q&u)))
	aj = m.G0
	f = aj - 32
	m.G0 = f
	j = base.I64_reinterpret_f64(Z)
	W = j & 9218868437227405312
	if j&4503599627370495 != 0 {
		goto s
	}
	if W != 9218868437227405312 {
		goto d
	}
	ak = base.B2i32(-1 < j)
	if -1 < j {
		goto t
	}
	d = 9
u:
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(d) <= uint32(al-v) {
		w = v
		goto v
	}
	H = 1
	Fn8631(m, l3, v, d, H, H)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = am
v:
	if d == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < j {
		goto x
	}
	I = 19580168
y:
	base.MemoryCopy(m, an+w, I, d)
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = w + d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = f + 32
	goto a
z:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(ar-y) {
		z = y
		goto A
	}
	N = 1
	Fn8631(m, l3, y, 3, N, N)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = as
A:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z + 3
	at = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	O = at + z
	au = 0
	av = int32(*(*uint16)(unsafe.Add(a, _consts[143])))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(av)
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	*(*uint8)(unsafe.Add(a, uint32(O)+2)) = uint8(aw)
	goto e
d:
	J = f + 8
	K = Fn9199(m, Z, J)
	a = m.M
	g = K - J
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(g) <= uint32(ao-l) {
		goto B
	}
	L = 1
	Fn8631(m, l3, l, g, L, L)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = ap
C:
	if g == 0 {
		x = n
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aq+n, f+8, g)
	x = n
f:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + g
	goto e
s:
	if W == 9218868437227405312 {
		goto z
	}
	goto d
t:
	d = 8
	goto u
x:
	I = 19580177
	goto y
B:
	if K == f+8 {
		x = l
		goto f
	}
	n = l
	goto C
D:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aF-E) {
		F = E
		goto E
	}
	U = 1
	Fn8631(m, l3, E, 3, U, U)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	F = aG
E:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = F + 3
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	V = aH + F
	aI = 0
	aJ = int32(*(*uint16)(unsafe.Add(a, _consts[143])))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	*(*uint8)(unsafe.Add(a, uint32(V)+2)) = uint8(aK)
	goto c
b:
	R = h + 8
	S = Fn9199(m, ab, R)
	a = m.M
	i = S - R
	aC = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(i) <= uint32(aC-o) {
		goto F
	}
	T = 1
	Fn8631(m, l3, o, i, T, T)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = aD
G:
	if i == 0 {
		D = p
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aE+p, h+8, i)
	D = p
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = D + i
	goto c
l:
	if X == 9218868437227405312 {
		goto D
	}
	goto b
m:
	e = 8
	goto n
q:
	Q = 19580177
	goto r
F:
	if S == h+8 {
		D = o
		goto g
	}
	p = o
	goto G
}
func Fn9086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, b, ad, ae, af, q, r, s, t, ag, ah, G, ai, u, aj, f int32
	var ak, d, al, v, H, am, w, an, I, J, K, g, ao, l, L, ap int32
	var n, aq, x, ar, y, N, as, z, at, O, au, av, aw, A, ax, h int32
	var ay, e, az, B, P, aA, C, aB, Q, R, S, i, aC, o, T, aD int32
	var p, aE, D, aF, E, U, aG, F, aH, V, aI, aJ, aK, aL, c int32
	var aM, aN, aO, aP, aQ, aR, j, W, k, X, Y int64
	var Z, aa, ab float64
	_, _, _, _ = ak, au, ay, aI
	ac = m.G0
	b = ac - 96
	m.G0 = b
	Fn8853(m, b+8, l2)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad != 1 {
		goto h
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	Fn8999(m, b+80, b+48)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
a:
	m.G0 = b + 96
	return
i:
	aL = m.G0
	c = aL - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	Y = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(Y)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(Y)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(af)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	aR = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	switch l1 & 255 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 80
	ag = Fn8850(m, b+48, b+8)
	a = m.M
	if ag != 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9094(m, l0, l3, G, ai)
	a = m.M
	if ah == 0 {
		goto a
	}
	Fn12726(m, G)
	a = m.M
	goto a
k:
	aa = float64(1000)
	A = 255
	ab = base.F64_add(base.F64_div(base.F64_convert_i32_u(t), aa), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(s&A), float64(3.6e+06)), base.F64_mul(base.F64_convert_i32_u(r&A), float64(60000))), base.F64_mul(base.F64_convert_i32_u(q&A), aa)))
	ax = m.G0
	h = ax - 32
	m.G0 = h
	k = base.I64_reinterpret_f64(ab)
	X = k & 9218868437227405312
	if k&4503599627370495 != 0 {
		goto l
	}
	if X != 9218868437227405312 {
		goto b
	}
	ay = base.B2i32(-1 < k)
	if -1 < k {
		goto m
	}
	e = 9
n:
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(e) <= uint32(az-B) {
		C = B
		goto o
	}
	P = 1
	Fn8631(m, l3, B, e, P, P)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = aA
o:
	if e == 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < k {
		goto q
	}
	Q = 19580168
r:
	base.MemoryCopy(m, aB+C, Q, e)
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = C + e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = h + 32
	goto a
j:
	u = 255
	Z = base.F64_add(base.F64_div(base.F64_convert_i32_u(t), float64(1e+06)), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(s&u), float64(3600)), base.F64_mul(base.F64_convert_i32_u(r&u), float64(60))), base.F64_convert_i32_u(q&u)))
	aj = m.G0
	f = aj - 32
	m.G0 = f
	j = base.I64_reinterpret_f64(Z)
	W = j & 9218868437227405312
	if j&4503599627370495 != 0 {
		goto s
	}
	if W != 9218868437227405312 {
		goto d
	}
	ak = base.B2i32(-1 < j)
	if -1 < j {
		goto t
	}
	d = 9
u:
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(d) <= uint32(al-v) {
		w = v
		goto v
	}
	H = 1
	Fn8631(m, l3, v, d, H, H)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = am
v:
	if d == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < j {
		goto x
	}
	I = 19580168
y:
	base.MemoryCopy(m, an+w, I, d)
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = w + d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = f + 32
	goto a
z:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(ar-y) {
		z = y
		goto A
	}
	N = 1
	Fn8631(m, l3, y, 3, N, N)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = as
A:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z + 3
	at = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	O = at + z
	au = 0
	av = int32(*(*uint16)(unsafe.Add(a, _consts[143])))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(av)
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	*(*uint8)(unsafe.Add(a, uint32(O)+2)) = uint8(aw)
	goto e
d:
	J = f + 8
	K = Fn9199(m, Z, J)
	a = m.M
	g = K - J
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(g) <= uint32(ao-l) {
		goto B
	}
	L = 1
	Fn8631(m, l3, l, g, L, L)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = ap
C:
	if g == 0 {
		x = n
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aq+n, f+8, g)
	x = n
f:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + g
	goto e
s:
	if W == 9218868437227405312 {
		goto z
	}
	goto d
t:
	d = 8
	goto u
x:
	I = 19580177
	goto y
B:
	if K == f+8 {
		x = l
		goto f
	}
	n = l
	goto C
D:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aF-E) {
		F = E
		goto E
	}
	U = 1
	Fn8631(m, l3, E, 3, U, U)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	F = aG
E:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = F + 3
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	V = aH + F
	aI = 0
	aJ = int32(*(*uint16)(unsafe.Add(a, _consts[143])))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	*(*uint8)(unsafe.Add(a, uint32(V)+2)) = uint8(aK)
	goto c
b:
	R = h + 8
	S = Fn9199(m, ab, R)
	a = m.M
	i = S - R
	aC = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(i) <= uint32(aC-o) {
		goto F
	}
	T = 1
	Fn8631(m, l3, o, i, T, T)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = aD
G:
	if i == 0 {
		D = p
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aE+p, h+8, i)
	D = p
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = D + i
	goto c
l:
	if X == 9218868437227405312 {
		goto D
	}
	goto b
m:
	e = 8
	goto n
q:
	Q = 19580177
	goto r
F:
	if S == h+8 {
		D = o
		goto g
	}
	p = o
	goto G
}
func Fn9114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, b, ad, ae, af, q, r, s, t, ag, ah, G, ai, u, aj, f int32
	var ak, d, al, v, H, am, w, an, I, J, K, g, ao, l, L, ap int32
	var n, aq, x, ar, y, N, as, z, at, O, au, av, aw, A, ax, h int32
	var ay, e, az, B, P, aA, C, aB, Q, R, S, i, aC, o, T, aD int32
	var p, aE, D, aF, E, U, aG, F, aH, V, aI, aJ, aK, aL, c int32
	var aM, aN, aO, aP, aQ, aR, j, W, k, X, Y int64
	var Z, aa, ab float64
	_, _, _, _ = ak, au, ay, aI
	ac = m.G0
	b = ac - 96
	m.G0 = b
	Fn8853(m, b+8, l2)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad != 1 {
		goto h
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	Fn8999(m, b+80, b+48)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
a:
	m.G0 = b + 96
	return
i:
	aL = m.G0
	c = aL - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	Y = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(Y)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(Y)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(af)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	aR = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	switch l1 & 255 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 80
	ag = Fn8850(m, b+48, b+8)
	a = m.M
	if ag != 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9121(m, l0, l3, G, ai)
	a = m.M
	if ah == 0 {
		goto a
	}
	Fn12726(m, G)
	a = m.M
	goto a
k:
	aa = float64(1000)
	A = 255
	ab = base.F64_add(base.F64_div(base.F64_convert_i32_u(t), aa), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(s&A), float64(3.6e+06)), base.F64_mul(base.F64_convert_i32_u(r&A), float64(60000))), base.F64_mul(base.F64_convert_i32_u(q&A), aa)))
	ax = m.G0
	h = ax - 32
	m.G0 = h
	k = base.I64_reinterpret_f64(ab)
	X = k & 9218868437227405312
	if k&4503599627370495 != 0 {
		goto l
	}
	if X != 9218868437227405312 {
		goto b
	}
	ay = base.B2i32(-1 < k)
	if -1 < k {
		goto m
	}
	e = 9
n:
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(e) <= uint32(az-B) {
		C = B
		goto o
	}
	P = 1
	Fn8631(m, l3, B, e, P, P)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = aA
o:
	if e == 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < k {
		goto q
	}
	Q = 19580168
r:
	base.MemoryCopy(m, aB+C, Q, e)
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = C + e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = h + 32
	goto a
j:
	u = 255
	Z = base.F64_add(base.F64_div(base.F64_convert_i32_u(t), float64(1e+06)), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(s&u), float64(3600)), base.F64_mul(base.F64_convert_i32_u(r&u), float64(60))), base.F64_convert_i32_u(q&u)))
	aj = m.G0
	f = aj - 32
	m.G0 = f
	j = base.I64_reinterpret_f64(Z)
	W = j & 9218868437227405312
	if j&4503599627370495 != 0 {
		goto s
	}
	if W != 9218868437227405312 {
		goto d
	}
	ak = base.B2i32(-1 < j)
	if -1 < j {
		goto t
	}
	d = 9
u:
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(d) <= uint32(al-v) {
		w = v
		goto v
	}
	H = 1
	Fn8631(m, l3, v, d, H, H)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = am
v:
	if d == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < j {
		goto x
	}
	I = 19580168
y:
	base.MemoryCopy(m, an+w, I, d)
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = w + d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = f + 32
	goto a
z:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(ar-y) {
		z = y
		goto A
	}
	N = 1
	Fn8631(m, l3, y, 3, N, N)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = as
A:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z + 3
	at = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	O = at + z
	au = 0
	av = int32(*(*uint16)(unsafe.Add(a, _consts[143])))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(av)
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	*(*uint8)(unsafe.Add(a, uint32(O)+2)) = uint8(aw)
	goto e
d:
	J = f + 8
	K = Fn9199(m, Z, J)
	a = m.M
	g = K - J
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(g) <= uint32(ao-l) {
		goto B
	}
	L = 1
	Fn8631(m, l3, l, g, L, L)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = ap
C:
	if g == 0 {
		x = n
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aq+n, f+8, g)
	x = n
f:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + g
	goto e
s:
	if W == 9218868437227405312 {
		goto z
	}
	goto d
t:
	d = 8
	goto u
x:
	I = 19580177
	goto y
B:
	if K == f+8 {
		x = l
		goto f
	}
	n = l
	goto C
D:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aF-E) {
		F = E
		goto E
	}
	U = 1
	Fn8631(m, l3, E, 3, U, U)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	F = aG
E:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = F + 3
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	V = aH + F
	aI = 0
	aJ = int32(*(*uint16)(unsafe.Add(a, _consts[143])))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	*(*uint8)(unsafe.Add(a, uint32(V)+2)) = uint8(aK)
	goto c
b:
	R = h + 8
	S = Fn9199(m, ab, R)
	a = m.M
	i = S - R
	aC = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(i) <= uint32(aC-o) {
		goto F
	}
	T = 1
	Fn8631(m, l3, o, i, T, T)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = aD
G:
	if i == 0 {
		D = p
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aE+p, h+8, i)
	D = p
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = D + i
	goto c
l:
	if X == 9218868437227405312 {
		goto D
	}
	goto b
m:
	e = 8
	goto n
q:
	Q = 19580177
	goto r
F:
	if S == h+8 {
		D = o
		goto g
	}
	p = o
	goto G
}
func Fn9309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var i, b, d, j, e, k, l, f, n, o, p, g, q, r, s, t int32
	var u, v, w, x, y, z, h, A, B, C, D, E, F, G, H, I int32
	var J, c int32
	var K, L, N, O int64
	i = m.G0
	b = i - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l1, l2)
	a = m.M
	if k == 0 {
		goto c
	}
	c = 1
a:
	m.G0 = b + 32
	return c
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if l&128 != 0 {
		goto d
	}
	f = 1
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if n != 0 {
		c = f
		goto a
	}
	o = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l3, l0)
	a = m.M
	if o != 0 {
		c = f
		goto a
	}
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if v&128 != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19774836, 2)
	a = m.M
	if z == 0 {
		goto g
	}
	c = 1
	goto a
d:
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if p != 0 {
		c = 1
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	q = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l3, b+16)
	a = m.M
	if q != 0 {
		c = g
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, 19630309, 2)
	a = m.M
	if u != 0 {
		c = g
		goto a
	}
	goto e
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, 19775928, 1)
	a = m.M
	c = J
	goto a
g:
	F = m.T0[l6].(func(*base.Module, int32, int32) int32)(m, l5, l0)
	a = m.M
	if F != 0 {
		c = 1
		goto a
	}
	goto b
f:
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	A = m.T0[l6].(func(*base.Module, int32, int32) int32)(m, l5, b+16)
	a = m.M
	if A != 0 {
		c = h
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19630309, 2)
	a = m.M
	if E == 0 {
		goto b
	}
	c = h
	goto a
}
func Fn9338(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, d, s, Y, e, t, Z, aa, ab, w, x, f, ac, y, z, ad int32
	var A, ae, B, C, af, D, E, F, ag, i, G, H, I, j, k, l int32
	var ah, ai, J, n, aj, ak, al, am, g, K, L, an, ao, ap, aq, o int32
	var N, ar, O, b, as, h, p, P, q, c, at, au, Q, R, r, S int32
	var T, av, u, U, V, v, W int32
	var aw, ax, ay, az, aA, aB, aC, aD int64
	_ = af
	X = m.G0
	d = X - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	s = d + 12
	Y = m.G0
	e = Y - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if t == 20193232 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if Z&536870912 != 0 {
		goto b
	}
	aa = Fn2627(m, t, 20193232)
	a = m.M
	if aa != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	l = -1
e:
	m.G0 = e + 16
	if l < 0 {
		goto h
	}
	if l != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = d + 64
	return
j:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if au&32 != 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, _consts[145]))
	if 1073741823 < Q {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = Q + 1
m:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
n:
	r = Fn12723(m, 8)
	a = m.M
	if r == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	v = av
o:
	if 1073741823 < v {
		goto a
	}
	W = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
h:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	J = ai + 88
	n = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ah
	if n == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ak = *(*int32)(unsafe.Add(a, _consts[146]))
	if ak == 2 {
		goto q
	}
	al = 0
	am = m.G0
	g = am - 16
	m.G0 = g
	K = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = al
	L = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d + 63
	an = *(*int32)(unsafe.Add(a, _consts[146]))
	if an != 2 {
		goto r
	}
	Fn4273(m, L)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = K
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if ap == ao {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = g + 16
q:
	aq = *(*int32)(unsafe.Add(a, _consts[147]))
	if aj == aq {
		goto k
	}
	o = d + 24
	N = 0
	ar = m.G0
	O = 48
	b = ar - O
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(N)
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(as)
	Fn11411(m, b+36, b+47)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = az
	m.G0 = b + O
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	q = d + 24
	aA = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	goto a
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ab != 20225472 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if w != -1 {
		F = w
		goto g
	}
t:
	x = Fn2165(m, l2)
	a = m.M
	if x != -1 {
		F = x
		goto g
	}
	f = Fn4125(m)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(f+4)))
	y = *(*int32)(unsafe.Add(a, _consts[12]))
	if ac == y {
		goto u
	}
	Fn4105(m, f)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	l = -1
	goto e
g:
	ag = Fn1781(m, l1, l2, F, e+12)
	a = m.M
	if ag != -3 {
		goto v
	}
	j = 0
	k = -1
d:
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	l = k
	goto e
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z != 20193232 {
		goto w
	}
	B = 17036955
	C = y
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	af = Fn4103(m, C, B, e)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
w:
	ad = Fn2627(m, z, 20193232)
	a = m.M
	if ad != 0 {
		goto y
	}
	A = 17036996
z:
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	B = A
	C = ae
	goto x
y:
	A = 17036955
	goto z
v:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		G = 0
		j = G
		k = G
		goto d
	}
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		j = i
		k = H
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	j = i
	k = H
	goto d
p:
	h = d + 24
	p = Fn12722(m, 8)
	a = m.M
	if p != 0 {
		goto A
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn11406(m, g+4)
	a = m.M
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19765396
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(P)
	goto s
l:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		V = u
		goto B
	}
	U = u + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	V = U
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	v = V
	goto o
}
func Fn9339(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, d, s, Y, e, t, Z, aa, ab, w, x, f, ac, y, z, ad int32
	var A, ae, B, C, af, D, E, F, ag, i, G, H, I, j, k, l int32
	var ah, ai, J, n, aj, ak, al, am, g, K, L, an, ao, ap, aq, o int32
	var N, ar, O, b, as, h, p, P, q, c, at, au, Q, R, r, S int32
	var T, av, u, U, V, v, W int32
	var aw, ax, ay, az, aA, aB, aC, aD int64
	_ = af
	X = m.G0
	d = X - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	s = d + 12
	Y = m.G0
	e = Y - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if t == 20193232 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if Z&536870912 != 0 {
		goto b
	}
	aa = Fn2627(m, t, 20193232)
	a = m.M
	if aa != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	l = -1
e:
	m.G0 = e + 16
	if l < 0 {
		goto h
	}
	if l != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = d + 64
	return
j:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if au&16 != 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, _consts[148]))
	if 1073741823 < Q {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = Q + 1
m:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
n:
	r = Fn12723(m, 8)
	a = m.M
	if r == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	v = av
o:
	if 1073741823 < v {
		goto a
	}
	W = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
h:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	J = ai + 88
	n = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ah
	if n == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ak = *(*int32)(unsafe.Add(a, _consts[146]))
	if ak == 2 {
		goto q
	}
	al = 0
	am = m.G0
	g = am - 16
	m.G0 = g
	K = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = al
	L = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d + 63
	an = *(*int32)(unsafe.Add(a, _consts[146]))
	if an != 2 {
		goto r
	}
	Fn4273(m, L)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = K
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if ap == ao {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = g + 16
q:
	aq = *(*int32)(unsafe.Add(a, _consts[147]))
	if aj == aq {
		goto k
	}
	o = d + 24
	N = 0
	ar = m.G0
	O = 48
	b = ar - O
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(N)
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(as)
	Fn11411(m, b+36, b+47)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = az
	m.G0 = b + O
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	q = d + 24
	aA = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	goto a
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ab != 20225472 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if w != -1 {
		F = w
		goto g
	}
t:
	x = Fn2165(m, l2)
	a = m.M
	if x != -1 {
		F = x
		goto g
	}
	f = Fn4125(m)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(f+4)))
	y = *(*int32)(unsafe.Add(a, _consts[12]))
	if ac == y {
		goto u
	}
	Fn4105(m, f)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	l = -1
	goto e
g:
	ag = Fn1781(m, l1, l2, F, e+12)
	a = m.M
	if ag != -3 {
		goto v
	}
	j = 0
	k = -1
d:
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	l = k
	goto e
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z != 20193232 {
		goto w
	}
	B = 17036955
	C = y
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	af = Fn4103(m, C, B, e)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
w:
	ad = Fn2627(m, z, 20193232)
	a = m.M
	if ad != 0 {
		goto y
	}
	A = 17036996
z:
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	B = A
	C = ae
	goto x
y:
	A = 17036955
	goto z
v:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		G = 0
		j = G
		k = G
		goto d
	}
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		j = i
		k = H
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	j = i
	k = H
	goto d
p:
	h = d + 24
	p = Fn12722(m, 8)
	a = m.M
	if p != 0 {
		goto A
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn11406(m, g+4)
	a = m.M
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19765396
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(P)
	goto s
l:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		V = u
		goto B
	}
	U = u + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	V = U
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	v = V
	goto o
}
func Fn9386(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, x, n, y, z, g, aa, A, d, B, C, e, o, h, D int32
	var E, F, p, G, H, I, J, K, ab, ac, L, q, f, N, O, P int32
	var Q, ad, r, s, R, ae, i, j, k, S, T, af, c, t, U, V int32
	var ag, W, X, u, v, ah, ai, aj, ak, al, am, Y, l, w int32
	var an int64
	Z = m.G0
	b = Z - 32
	m.G0 = b
	if l1 < 0 {
		goto c
	}
	x = 10
	n = Fn12723(m, x)
	a = m.M
	if n == 0 {
		goto d
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10
	d = l1
	B = x
	C = n
	e = y
e:
	if uint32(d) < 1000 {
		q = 10
		f = d
		goto f
	}
	o = 10
	h = d
g:
	D = b + 10 + o
	E = -4
	F = 10000
	p = base.I32_div_u_s(h, F)
	G = h - p*F
	H = 65535
	I = 100
	J = base.I32_div_u_s(G&H, I)
	K = 1
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(J<<(uint(K)%32))+uint32(_consts[149]))))
	*(*uint16)(unsafe.Add(a, uint32(D+E))) = uint16(ab)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32((G-J*I)&H<<(uint(K)%32))+uint32(_consts[149]))))
	*(*uint16)(unsafe.Add(a, uint32(D+-2))) = uint16(ac)
	L = o + E
	if 9999999 < uint32(h) {
		o = L
		h = p
		goto g
	}
	q = L
	f = p
f:
	if 9 < uint32(f) {
		goto h
	}
	r = q
	s = f
i:
	if d == 0 {
		goto j
	}
	if s == 0 {
		i = r
		goto k
	}
j:
	R = r + -1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[150]))))
	*(*uint8)(unsafe.Add(a, uint32(b+10+R))) = uint8(ae)
	i = R
k:
	j = 10 - i
	if uint32(j) <= uint32(B-e) {
		goto l
	}
	k = b + 20
	S = 10
	T = 1
	af = m.G0
	c = af - 16
	m.G0 = c
	t = S + e
	if uint32(S) <= uint32(t) {
		goto m
	}
	U = 0
	Fn8633(m, U, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8571(m, 1, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8571(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = 11
	g = Fn12723(m, z)
	a = m.M
	if g == 0 {
		goto n
	}
	aa = 45
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	d = 0 - l1
	B = z
	C = g
	e = A
	goto e
h:
	N = q + -2
	O = 65535
	P = 100
	Q = base.I32_div_u_s(f&O, P)
	ad = int32(*(*uint16)(unsafe.Add(a, uint32((f-Q*P)&O<<1)+uint32(_consts[149]))))
	*(*uint16)(unsafe.Add(a, uint32(b+10+N))) = uint16(ad)
	r = N
	s = Q
	goto i
a:
	an = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w + j
	m.G0 = b + 32
	return
b:
	if j == 0 {
		w = l
		goto a
	}
	base.MemoryCopy(m, Y+l, b+10+i, j)
	w = l
	goto a
l:
	if i == 10 {
		w = e
		goto a
	}
	Y = C
	l = e
	goto b
o:
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Y = al
	l = am
	goto b
m:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	W = 8
	X = V << 1
	if uint32(t) < uint32(X) {
		goto p
	}
	u = t
q:
	if uint32(u) < uint32(W) {
		goto r
	}
	v = u
s:
	Fn8635(m, c+4, V, ag, v, T, T)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ah != 1 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, ai, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	u = X
	goto q
r:
	v = W
	goto s
t:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ak
	m.G0 = c + 16
	goto o
}
func Fn9456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, u, b, v, w, i, x, y, d, j, k, z, A, B, C, l int32
	var D, E, F, c, G, n, o, H, I, J, K, f, L, N, O, p int32
	var q, P, h, r, s, g, e, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa int64
	_, _ = t, N
	t = 0
	u = m.G0
	b = u - 64
	m.G0 = b
	R = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = R
	v = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if v == 2 {
		l = 20511340
		goto e
	}
	w = 20511336
	i = b + 48
	x = 0
	y = m.G0
	d = y - 32
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = x
	k = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	S = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
	A = *(*int32)(unsafe.Add(a, _consts[152]))
	if A != 2 {
		goto f
	}
	Fn4273(m, k)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = j
	C = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if C == B {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = d + 32
	l = 20511340
e:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn9338(m, b+8, D, E)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F != 1 {
		goto g
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 64
	return
f:
	Fn8670(m, w, d+8)
	a = m.M
	goto c
h:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	Fn9226(m, b+8, b+48, l2, l3)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G == 0 {
		goto j
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
b:
	e = Fn12723(m, 112)
	a = m.M
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	Q = 36
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
k:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		g = h
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		g = h
		goto b
	}
	Fn2144(m, c)
	a = m.M
	g = h
	goto b
i:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if H == 3 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	switch I {
	default:
	case 2:
		goto l
	case 3:
		goto d
	}
	J = 0
	K = 2
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(K)
	f = Fn12722(m, 112)
	a = m.M
	if f == J {
		goto m
	}
	L = 32
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	N = 0
	O = 3
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(O)
	*(*int32)(unsafe.Add(a, _consts[154])) = f
d:
	p = *(*int32)(unsafe.Add(a, _consts[154]))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	if q <= -1 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, _consts[154]))
	g = P
	goto b
l:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9513(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, d, s, Y, e, t, Z, aa, ab, w, x, f, ac, y, z, ad int32
	var A, ae, B, C, af, D, E, F, ag, i, G, H, I, j, k, l int32
	var ah, ai, J, n, aj, ak, al, am, g, K, L, an, ao, ap, aq, o int32
	var N, ar, O, b, as, h, p, P, q, c, at, au, Q, R, r, S int32
	var T, av, u, U, V, v, W int32
	var aw, ax, ay, az, aA, aB, aC, aD int64
	_ = af
	X = m.G0
	d = X - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	s = d + 12
	Y = m.G0
	e = Y - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if t == 20193232 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if Z&536870912 != 0 {
		goto b
	}
	aa = Fn2627(m, t, 20193232)
	a = m.M
	if aa != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	l = -1
e:
	m.G0 = e + 16
	if l < 0 {
		goto h
	}
	if l != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = d + 64
	return
j:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if au&2 != 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, _consts[155]))
	if 1073741823 < Q {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = Q + 1
m:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
n:
	r = Fn12723(m, 8)
	a = m.M
	if r == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 20187664
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	v = av
o:
	if 1073741823 < v {
		goto a
	}
	W = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
h:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	J = ai + 88
	n = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ah
	if n == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ak = *(*int32)(unsafe.Add(a, _consts[146]))
	if ak == 2 {
		goto q
	}
	al = 0
	am = m.G0
	g = am - 16
	m.G0 = g
	K = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = al
	L = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d + 63
	an = *(*int32)(unsafe.Add(a, _consts[146]))
	if an != 2 {
		goto r
	}
	Fn4273(m, L)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = K
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if ap == ao {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = g + 16
q:
	aq = *(*int32)(unsafe.Add(a, _consts[147]))
	if aj == aq {
		goto k
	}
	o = d + 24
	N = 0
	ar = m.G0
	O = 48
	b = ar - O
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(N)
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(as)
	Fn11411(m, b+36, b+47)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = az
	m.G0 = b + O
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	q = d + 24
	aA = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	goto a
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ab != 20225472 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if w != -1 {
		F = w
		goto g
	}
t:
	x = Fn2165(m, l2)
	a = m.M
	if x != -1 {
		F = x
		goto g
	}
	f = Fn4125(m)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(f+4)))
	y = *(*int32)(unsafe.Add(a, _consts[12]))
	if ac == y {
		goto u
	}
	Fn4105(m, f)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	l = -1
	goto e
g:
	ag = Fn1781(m, l1, l2, F, e+12)
	a = m.M
	if ag != -3 {
		goto v
	}
	j = 0
	k = -1
d:
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	l = k
	goto e
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z != 20193232 {
		goto w
	}
	B = 17036955
	C = y
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	af = Fn4103(m, C, B, e)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
w:
	ad = Fn2627(m, z, 20193232)
	a = m.M
	if ad != 0 {
		goto y
	}
	A = 17036996
z:
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	B = A
	C = ae
	goto x
y:
	A = 17036955
	goto z
v:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		G = 0
		j = G
		k = G
		goto d
	}
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		j = i
		k = H
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	j = i
	k = H
	goto d
p:
	h = d + 24
	p = Fn12722(m, 8)
	a = m.M
	if p != 0 {
		goto A
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn11406(m, g+4)
	a = m.M
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19765396
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(P)
	goto s
l:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		V = u
		goto B
	}
	U = u + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	V = U
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	v = V
	goto o
}
func Fn9587(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, b, i, G, H, I, J, f, j, q, K, r, s, t, u, v int32
	var w, L, k, l, x, y, z, N, O, d, g, A, P, B, Q, n int32
	var o, R, S, C, T, U, V, e, W, X, Y, h, Z, D, aa, ab int32
	var ac, p, ad, c int32
	var ae, af, ag, E int64
	_, _ = K, aa
	F = m.G0
	b = F - 96
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[139]))
	if i <= -1 {
		goto d
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = i + 1
	H = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if H == G {
		goto e
	}
	I = 0
	J = m.G0
	f = J - 16
	m.G0 = f
	j = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if j == 1 {
		goto f
	}
	q = j
g:
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(q)
	if j != 1 {
		goto a
	}
	K = 0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[156])) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(r)
	if r == s {
		goto h
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[157]))
	if u == t {
		goto i
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[158]))
	L = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, _consts[159])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[157])) = v
	*(*uint8)(unsafe.Add(a, _consts[156])) = uint8(v)
	k = t
j:
	l = *(*int32)(unsafe.Add(a, uint32(w+k)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	if y != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
c:
	z = k + 4
	if u<<2 != z {
		k = z
		goto j
	}
	if L == 0 {
		goto a
	}
	Fn12725(m, w)
	a = m.M
a:
	m.G0 = f + 16
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	d = O
k:
	if d == -1 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if g == d {
		goto m
	}
	A = g
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = A
	if g != d {
		d = g
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+224)))
	B = 8
	Fn9431(m, b, P+B)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+60)
	Fn8591(m, b+B|4, 17041044, b+72)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if -1 < o {
		goto o
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, S, 16907809)
	a = m.M
	e = R
b:
	if e == 0 {
		goto p
	}
	if Q != 0 {
		Fn12726(m, n)
		a = m.M
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = W + -1
	D = e
q:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = ab + -1
	m.G0 = b + 96
	return D
r:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ad = m.G0
	c = ad - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	E = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(E)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(E)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G0
	p = ac - 16
	m.G0 = p
	if i != -1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, p+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = I
	goto g
i:
	N = 0
	*(*uint8)(unsafe.Add(a, _consts[156])) = uint8(N)
	goto a
h:
	Fn10203(m, f+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 60
	X = Fn8815(m, b+72, 19766285, 24)
	a = m.M
	if X != 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	af = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	h = Fn12723(m, 12)
	a = m.M
	if h == 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	ag = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(h))) = ag
	Fn8567(m, h, 12, 4657)
	a = m.M
	D = 0
	goto q
m:
	A = d + 1
	goto n
o:
	if n != 0 {
		C = 0
		T = Fn3050(m, n, o, 1, C, C)
		a = m.M
		e = T
		goto b
	}
	if o == 0 {
		e = 20275416
		goto b
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, V, 16907861)
	a = m.M
	e = U
	goto b
t:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10080(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, d, s, Y, e, t, Z, aa, ab, w, x, f, ac, y, z, ad int32
	var A, ae, B, C, af, D, E, F, ag, i, G, H, I, j, k, l int32
	var ah, ai, J, n, aj, ak, al, am, g, K, L, an, ao, ap, aq, o int32
	var N, ar, O, b, as, h, p, P, q, c, at, au, Q, R, r, S int32
	var T, av, u, U, V, v, W int32
	var aw, ax, ay, az, aA, aB, aC, aD int64
	_ = af
	X = m.G0
	d = X - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	s = d + 12
	Y = m.G0
	e = Y - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if t == 20193232 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if Z&536870912 != 0 {
		goto b
	}
	aa = Fn2627(m, t, 20193232)
	a = m.M
	if aa != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	l = -1
e:
	m.G0 = e + 16
	if l < 0 {
		goto h
	}
	if l != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = d + 64
	return
j:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if au < 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, _consts[160]))
	if 1073741823 < Q {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = Q + 1
m:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
n:
	r = Fn12723(m, 8)
	a = m.M
	if r == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 20217284
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	v = av
o:
	if 1073741823 < v {
		goto a
	}
	W = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
h:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	J = ai + 88
	n = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ah
	if n == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ak = *(*int32)(unsafe.Add(a, _consts[146]))
	if ak == 2 {
		goto q
	}
	al = 0
	am = m.G0
	g = am - 16
	m.G0 = g
	K = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = al
	L = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d + 63
	an = *(*int32)(unsafe.Add(a, _consts[146]))
	if an != 2 {
		goto r
	}
	Fn4273(m, L)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = K
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if ap == ao {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = g + 16
q:
	aq = *(*int32)(unsafe.Add(a, _consts[147]))
	if aj == aq {
		goto k
	}
	o = d + 24
	N = 0
	ar = m.G0
	O = 48
	b = ar - O
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(N)
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(as)
	Fn11411(m, b+36, b+47)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = az
	m.G0 = b + O
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	q = d + 24
	aA = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	goto a
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ab != 20225472 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if w != -1 {
		F = w
		goto g
	}
t:
	x = Fn2165(m, l2)
	a = m.M
	if x != -1 {
		F = x
		goto g
	}
	f = Fn4125(m)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(f+4)))
	y = *(*int32)(unsafe.Add(a, _consts[12]))
	if ac == y {
		goto u
	}
	Fn4105(m, f)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	l = -1
	goto e
g:
	ag = Fn1781(m, l1, l2, F, e+12)
	a = m.M
	if ag != -3 {
		goto v
	}
	j = 0
	k = -1
d:
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	l = k
	goto e
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z != 20193232 {
		goto w
	}
	B = 17036955
	C = y
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	af = Fn4103(m, C, B, e)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
w:
	ad = Fn2627(m, z, 20193232)
	a = m.M
	if ad != 0 {
		goto y
	}
	A = 17036996
z:
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	B = A
	C = ae
	goto x
y:
	A = 17036955
	goto z
v:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		G = 0
		j = G
		k = G
		goto d
	}
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		j = i
		k = H
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	j = i
	k = H
	goto d
p:
	h = d + 24
	p = Fn12722(m, 8)
	a = m.M
	if p != 0 {
		goto A
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn11406(m, g+4)
	a = m.M
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19765396
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(P)
	goto s
l:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		V = u
		goto B
	}
	U = u + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	V = U
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	v = V
	goto o
}
func Fn10083(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, d, s, Y, e, t, Z, aa, ab, w, x, f, ac, y, z, ad int32
	var A, ae, B, C, af, D, E, F, ag, i, G, H, I, j, k, l int32
	var ah, ai, J, n, aj, ak, al, am, g, K, L, an, ao, ap, aq, o int32
	var N, ar, O, b, as, h, p, P, q, c, at, au, Q, R, r, S int32
	var T, av, u, U, V, v, W int32
	var aw, ax, ay, az, aA, aB, aC, aD int64
	_ = af
	X = m.G0
	d = X - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	s = d + 12
	Y = m.G0
	e = Y - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if t == 20193232 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if Z&536870912 != 0 {
		goto b
	}
	aa = Fn2627(m, t, 20193232)
	a = m.M
	if aa != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	l = -1
e:
	m.G0 = e + 16
	if l < 0 {
		goto h
	}
	if l != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = d + 64
	return
j:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if au&16 != 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, _consts[148]))
	if 1073741823 < Q {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = Q + 1
m:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
n:
	r = Fn12723(m, 8)
	a = m.M
	if r == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	v = av
o:
	if 1073741823 < v {
		goto a
	}
	W = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
h:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	J = ai + 88
	n = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ah
	if n == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ak = *(*int32)(unsafe.Add(a, _consts[146]))
	if ak == 2 {
		goto q
	}
	al = 0
	am = m.G0
	g = am - 16
	m.G0 = g
	K = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = al
	L = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d + 63
	an = *(*int32)(unsafe.Add(a, _consts[146]))
	if an != 2 {
		goto r
	}
	Fn4273(m, L)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = K
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if ap == ao {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = g + 16
q:
	aq = *(*int32)(unsafe.Add(a, _consts[147]))
	if aj == aq {
		goto k
	}
	o = d + 24
	N = 0
	ar = m.G0
	O = 48
	b = ar - O
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(N)
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(as)
	Fn11411(m, b+36, b+47)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = az
	m.G0 = b + O
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	q = d + 24
	aA = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	goto a
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ab != 20225472 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if w != -1 {
		F = w
		goto g
	}
t:
	x = Fn2165(m, l2)
	a = m.M
	if x != -1 {
		F = x
		goto g
	}
	f = Fn4125(m)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(f+4)))
	y = *(*int32)(unsafe.Add(a, _consts[12]))
	if ac == y {
		goto u
	}
	Fn4105(m, f)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	l = -1
	goto e
g:
	ag = Fn1781(m, l1, l2, F, e+12)
	a = m.M
	if ag != -3 {
		goto v
	}
	j = 0
	k = -1
d:
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	l = k
	goto e
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z != 20193232 {
		goto w
	}
	B = 17036955
	C = y
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	af = Fn4103(m, C, B, e)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
w:
	ad = Fn2627(m, z, 20193232)
	a = m.M
	if ad != 0 {
		goto y
	}
	A = 17036996
z:
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	B = A
	C = ae
	goto x
y:
	A = 17036955
	goto z
v:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		G = 0
		j = G
		k = G
		goto d
	}
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		j = i
		k = H
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	j = i
	k = H
	goto d
p:
	h = d + 24
	p = Fn12722(m, 8)
	a = m.M
	if p != 0 {
		goto A
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn11406(m, g+4)
	a = m.M
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19765396
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(P)
	goto s
l:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		V = u
		goto B
	}
	U = u + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	V = U
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	v = V
	goto o
}
func Fn10101(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, b, h, v, t, V, d, u, W, X, Y, w, x, e, Z, y int32
	var z, aa, A, ab, B, C, ac, D, E, F, ad, i, G, H, I, j int32
	var k, l, n, ae, af, ag, ah, J, o, ai, aj, ak, al, f, K, L int32
	var am, an, ao, ap, p, N, aq, O, c, ar, g, q, P, r, s, as int32
	var Q, R, S, T int32
	var at, au, av, aw, ax, ay, az, aA, aB int64
	_ = ac
	U = m.G0
	b = U - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	v = 16
	t = b + v
	V = m.G0
	d = V - v
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if u == 20193232 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(u+84)))
	if W&536870912 != 0 {
		goto b
	}
	X = Fn2627(m, u, 20193232)
	a = m.M
	if X != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	l = -1
e:
	m.G0 = d + 16
	if l < 0 {
		goto h
	}
	if l == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	Fn10185(m, b+16, b+12, 0)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ae != -1 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
k:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
a:
	m.G0 = b + 128
	return
l:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(b+8)
	Fn8591(m, b+68, 16935997, b+56)
	a = m.M
	s = Fn12723(m, 12)
	a = m.M
	if s == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = as
	aB = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(s))) = aB
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578104
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	Fn9637(m, b+16)
	a = m.M
	goto k
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
h:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	J = ah + 88
	o = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ag
	if o == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aj = *(*int32)(unsafe.Add(a, _consts[146]))
	if aj == 2 {
		goto o
	}
	ak = 0
	al = m.G0
	f = al - 16
	m.G0 = f
	K = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = ak
	L = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b + 127
	am = *(*int32)(unsafe.Add(a, _consts[146]))
	if am != 2 {
		goto p
	}
	Fn4273(m, L)
	a = m.M
	an = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = K
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if ao == an {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = f + 16
o:
	ap = *(*int32)(unsafe.Add(a, _consts[147]))
	if ai == ap {
		goto m
	}
	p = b + 88
	N = 0
	aq = m.G0
	O = 48
	c = aq - O
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(N)
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ar)
	Fn11411(m, c+36, c+47)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = aw
	m.G0 = c + O
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	r = b + 88
	ax = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	goto a
b:
	Y = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if Y != 20225472 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if w != -1 {
		F = w
		goto g
	}
r:
	x = Fn2165(m, h)
	a = m.M
	if x != -1 {
		F = x
		goto g
	}
	e = Fn4125(m)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	y = *(*int32)(unsafe.Add(a, _consts[12]))
	if Z == y {
		goto s
	}
	Fn4105(m, e)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	l = -1
	goto e
g:
	ad = Fn1781(m, l1, h, F, d+12)
	a = m.M
	if ad != -3 {
		goto t
	}
	j = 0
	k = -1
d:
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	l = k
	goto e
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z != 20193232 {
		goto u
	}
	B = 17036955
	C = y
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ac = Fn4103(m, C, B, d)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
	goto c
u:
	aa = Fn2627(m, z, 20193232)
	a = m.M
	if aa != 0 {
		goto w
	}
	A = 17036996
x:
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	B = A
	C = ab
	goto v
w:
	A = 17036955
	goto x
t:
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i == 0 {
		G = 0
		j = G
		k = G
		goto d
	}
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		j = i
		k = H
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	j = i
	k = H
	goto d
n:
	g = b + 88
	q = Fn12722(m, 8)
	a = m.M
	if q != 0 {
		goto y
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn11406(m, f+4)
	a = m.M
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(q))) = 19765396
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(P)
	goto q
}
func Fn10104(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, b, h, v, t, V, d, u, W, X, Y, w, x, e, Z, y int32
	var z, aa, A, ab, B, C, ac, D, E, F, ad, i, G, H, I, j int32
	var k, l, n, ae, af, ag, ah, J, o, ai, aj, ak, al, f, K, L int32
	var am, an, ao, ap, p, N, aq, O, c, ar, g, q, P, r, s, as int32
	var Q, R, S, T int32
	var at, au, av, aw, ax, ay, az, aA, aB int64
	_ = ac
	U = m.G0
	b = U - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	v = 16
	t = b + v
	V = m.G0
	d = V - v
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if u == 20193232 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(u+84)))
	if W&536870912 != 0 {
		goto b
	}
	X = Fn2627(m, u, 20193232)
	a = m.M
	if X != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	l = -1
e:
	m.G0 = d + 16
	if l < 0 {
		goto h
	}
	if l == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	Fn10182(m, b+16, b+12, 0)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ae != -1 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
k:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
a:
	m.G0 = b + 128
	return
l:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(b+8)
	Fn8591(m, b+68, 16935950, b+56)
	a = m.M
	s = Fn12723(m, 12)
	a = m.M
	if s == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = as
	aB = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(s))) = aB
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578104
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	Fn9637(m, b+16)
	a = m.M
	goto k
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
h:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	J = ah + 88
	o = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ag
	if o == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aj = *(*int32)(unsafe.Add(a, _consts[146]))
	if aj == 2 {
		goto o
	}
	ak = 0
	al = m.G0
	f = al - 16
	m.G0 = f
	K = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = ak
	L = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b + 127
	am = *(*int32)(unsafe.Add(a, _consts[146]))
	if am != 2 {
		goto p
	}
	Fn4273(m, L)
	a = m.M
	an = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = K
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if ao == an {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = f + 16
o:
	ap = *(*int32)(unsafe.Add(a, _consts[147]))
	if ai == ap {
		goto m
	}
	p = b + 88
	N = 0
	aq = m.G0
	O = 48
	c = aq - O
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(N)
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ar)
	Fn11411(m, c+36, c+47)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = aw
	m.G0 = c + O
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	r = b + 88
	ax = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	goto a
b:
	Y = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if Y != 20225472 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if w != -1 {
		F = w
		goto g
	}
r:
	x = Fn2165(m, h)
	a = m.M
	if x != -1 {
		F = x
		goto g
	}
	e = Fn4125(m)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	y = *(*int32)(unsafe.Add(a, _consts[12]))
	if Z == y {
		goto s
	}
	Fn4105(m, e)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	l = -1
	goto e
g:
	ad = Fn1781(m, l1, h, F, d+12)
	a = m.M
	if ad != -3 {
		goto t
	}
	j = 0
	k = -1
d:
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	l = k
	goto e
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z != 20193232 {
		goto u
	}
	B = 17036955
	C = y
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ac = Fn4103(m, C, B, d)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
	goto c
u:
	aa = Fn2627(m, z, 20193232)
	a = m.M
	if aa != 0 {
		goto w
	}
	A = 17036996
x:
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	B = A
	C = ab
	goto v
w:
	A = 17036955
	goto x
t:
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i == 0 {
		G = 0
		j = G
		k = G
		goto d
	}
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		j = i
		k = H
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	j = i
	k = H
	goto d
n:
	g = b + 88
	q = Fn12722(m, 8)
	a = m.M
	if q != 0 {
		goto y
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn11406(m, f+4)
	a = m.M
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(q))) = 19765396
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(P)
	goto q
}
func Fn10151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aP, c, aQ, aR, h, aS, aa, aT, aU, A, aV, ab, ac, aW, ad, ae int32
	var B, g, C, af, b, r, D, f, ag, aX, aY, ah, aZ, a0, a1, ai int32
	var a2, a3, aj, a4, a5, ak, al, s, am, a6, a7, an, a8, ao, ap, a9 int32
	var ba, aq, ar, bb, bc, as, E, at, t, bd, F, au, av, be, u, G int32
	var j, bf, aw, H, I, bg, ax, J, K, bh, ay, L, N, bi, az, O int32
	var P, bj, aA, aB, Q, bk, aC, bl, v, i, bm, aD, R, bn, aE, S int32
	var bo, aF, T, bp, aG, U, bq, aH, V, w, br, aI, x, d, e, y int32
	var z, W, aJ, aK, k, l, n, o, p, aL, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, q, bD, aM, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, X, bT int32
	var aN, aO, Y, Z, bU, bV, bW int64
	aP = m.G0
	c = aP - 32
	m.G0 = c
	if 4 < uint32(l2) {
		goto i
	}
	aQ = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aQ)
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aR)
c:
	m.G0 = c + 32
	return
i:
	h = 0
j:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	if aS == 58 {
		goto k
	}
	aa = h + 1
	if l2 != aa {
		h = aa
		goto j
	}
	aT = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aT)
	aU = 9
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aU)
	goto c
k:
	if 10 < uint32(h) {
		goto l
	}
	aN = 0
	if h == 0 {
		Z = aN
		goto m
	}
	aO = aN
	A = 0
n:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+A))))
	ab = aV + -48
	if 9 < uint32(ab&255) {
		goto o
	}
	Y = aO*10 + base.I64_extend_i32_u(ab)&255
	ac = A + 1
	if h != ac {
		aO = Y
		A = ac
		goto n
	}
	if 2400000000 < Y {
		goto p
	}
	Z = Y
m:
	aW = 0
	bU = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(c)+7)) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(c))) = bV
	ad = 12
	ae = h + 1
	B = l2 - ae
	if uint32(B) <= uint32(ad) {
		goto q
	}
	if l3&1 == 0 {
		g = 15
		C = ad
		af = aW
		goto g
	}
	X = 25
h:
	bT = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bT)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(X)
	goto c
l:
	bR = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bR)
	bS = 35
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bS)
	goto c
p:
	bP = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bP)
	bQ = 35
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bQ)
	goto c
o:
	bN = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bN)
	bO = 9
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bO)
	goto c
g:
	if C == 0 {
		goto r
	}
	base.MemoryCopy(m, c|3, l1+ae, C)
r:
	b = c + 16
	r = 0
	D = g - r
	if uint32(D) < 5 {
		goto s
	}
	f = c + r
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((ag+-48)&255) < 10 {
		goto t
	}
	aX = 9
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aX)
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aY)
b:
	aM = 1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bE != aM {
		goto u
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	X = bF
	goto h
q:
	g = B + 3
	C = B
	af = l3
	goto g
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(q)
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bD)
	goto b
v:
	bB = 24
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bB)
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bC)
	goto b
w:
	bz = 22
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bz)
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bA)
	goto b
x:
	bx = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bx)
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(by)
	goto b
s:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bv)
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bw)
	goto b
t:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if !(uint32((ah+-48)&255) < 10) {
		aZ = 9
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aZ)
		a0 = 1
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a0)
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if a1 != 58 {
		goto x
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if !(uint32((ai+-48)&255) < 10) {
		a2 = 10
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a2)
		a3 = 1
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a3)
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if !(uint32((aj+-48)&255) < 10) {
		a4 = 10
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a4)
		a5 = 1
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a5)
		goto b
	}
	ak = ah + ag*10
	if 39 < uint32(ak&255) {
		goto w
	}
	al = aj + ai*10
	if 75 < uint32(al&255) {
		goto y
	}
	s = 5
	if uint32(s) < uint32(g) {
		goto z
	}
	am = 0
	n = s
	o = am
	p = am
f:
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(p)
	aL = -16
	bs = al + aL
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bs)
	bt = ak + aL
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bu)
	goto b
z:
	an = 0
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+s))))
	if a8 != 58 {
		n = s
		o = an
		p = an
		goto f
	}
	ao = 6
	if uint32(g) <= uint32(ao) {
		goto A
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+ao))))
	if uint32((ap+-48)&255) < 10 {
		goto B
	}
A:
	a9 = 11
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a9)
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ba)
	goto b
y:
	a6 = 23
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a6)
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a7)
	goto b
B:
	aq = 7
	if uint32(g) <= uint32(aq) {
		goto C
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c+aq))))
	if uint32((ar+-48)&255) < 10 {
		goto D
	}
C:
	bb = 11
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bb)
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bc)
	goto b
D:
	as = ar + ap*10
	if 75 < uint32(as&255) {
		goto v
	}
	E = as + -16
	at = 0
	t = 8
	if uint32(g) <= uint32(t) {
		n = t
		o = at
		p = E
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c+t))))
	if bd&253 != 44 {
		n = t
		o = at
		p = E
		goto f
	}
	F = 9
	if af&1 == 0 {
		goto E
	}
	au = 26
	av = g + -9
	if av == r {
		q = au
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c+F))))
	u = (be + -48) & 255
	if 9 < uint32(u) {
		q = au
		goto d
	}
	G = 1
	j = av - r
	if j == G {
		d = G
		e = u
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	aw = (bf + -48) & 255
	if 9 < uint32(aw) {
		d = G
		e = u
		goto a
	}
	H = u*10 + aw
	I = 2
	if j == I {
		d = I
		e = H
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	ax = (bg + -48) & 255
	if 9 < uint32(ax) {
		d = I
		e = H
		goto a
	}
	J = H*10 + ax
	K = 3
	if j == K {
		d = K
		e = J
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	ay = (bh + -48) & 255
	if 9 < uint32(ay) {
		d = K
		e = J
		goto a
	}
	L = J*10 + ay
	N = 4
	if j == N {
		d = N
		e = L
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	az = (bi + -48) & 255
	if 9 < uint32(az) {
		d = N
		e = L
		goto a
	}
	O = L*10 + az
	P = 5
	if j == P {
		d = P
		e = O
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	aA = (bj + -48) & 255
	if 9 < uint32(aA) {
		d = P
		e = O
		goto a
	}
	aB = O*10 + aA
	Q = 6
	if j == Q {
		k = Q
		l = aB
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	if 10 <= uint32((bk+-48)&255) {
		k = Q
		l = aB
		goto e
	}
	q = 25
	goto d
e:
	n = k + 9
	o = l
	p = E
	goto f
a:
	y = 10
	z = 6 - d
	W = 1
F:
	if z&1 == 0 {
		aK = W
		goto G
	}
	aJ = W * y
	if z == 1 {
		goto H
	}
	aK = aJ
G:
	y = y * y
	z = int32(uint32(z) >> 1)
	W = aK
	goto F
E:
	aC = 26
	if uint32(g) <= uint32(F) {
		q = aC
		goto d
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c+F))))
	v = (bl + -48) & 255
	if 9 < uint32(v) {
		q = aC
		goto d
	}
	i = D + -9
	if i == 1 {
		d = 1
		e = v
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	aD = (bm + -48) & 255
	if !(uint32(aD) <= 9) {
		d = 1
		e = v
		goto a
	}
	R = v*10 + aD
	if i == 2 {
		d = 2
		e = R
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	aE = (bn + -48) & 255
	if !(uint32(aE) <= 9) {
		d = 2
		e = R
		goto a
	}
	S = R*10 + aE
	if i == 3 {
		d = 3
		e = S
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	aF = (bo + -48) & 255
	if !(uint32(aF) <= 9) {
		d = 3
		e = S
		goto a
	}
	T = S*10 + aF
	if i == 4 {
		d = 4
		e = T
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	aG = (bp + -48) & 255
	if !(uint32(aG) <= 9) {
		d = 4
		e = T
		goto a
	}
	U = T*10 + aG
	if i == 5 {
		d = 5
		e = U
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	aH = (bq + -48) & 255
	if !(uint32(aH) <= 9) {
		d = 5
		e = U
		goto a
	}
	V = U*10 + aH
	if i == 6 {
		k = 6
		l = V
		goto e
	}
	w = 15
I:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(f+w))))
	if 9 < uint32((br+-48)&255) {
		goto J
	}
	aI = w + 1
	if D != aI {
		w = aI
		goto I
	}
	x = i
K:
	if 6 <= uint32(x) {
		k = x
		l = V
		goto e
	}
	d = x
	e = V
	goto a
J:
	x = w + -9
	goto K
H:
	k = d
	l = aJ * e
	goto e
u:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(bG) < uint32(g) {
		X = aM
		goto h
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bK
	bM = base.I32_div_u_s(base.I32_wrap_i64(Z), int32(24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bM
	bW = base.I64_rem_s(Z, int64(24))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bH + bI*60 + (bJ+base.I32_wrap_i64(bW))*3600
	goto c
}
func Fn10301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, d, y, z, A, c, g, h, B, i, C, j, D, k int32
	var E, l, F, G, n, e, H, o, p, f, q, r, I int32
	var J, K, L, N, O, P, s, t, u, v, Q, R, S, T int64
	w = m.G0
	b = w - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19599473
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19599460
	x = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 95
	if x != 2 {
		goto c
	}
	n = 20539400
d:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if e == H {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o == 0 {
		goto f
	}
	Fn10267(m, l0, o+8, l2, l3)
	a = m.M
a:
	m.G0 = b + 96
	return
g:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = v
	Q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = u
	R = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = s
	T = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = T
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = I
	goto a
c:
	d = b + 48
	y = 20539396
	z = 0
	A = m.G0
	c = A - 64
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = z
	h = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	J = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = J
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	i = 20539400
	C = *(*int32)(unsafe.Add(a, _consts[163]))
	if C != 2 {
		goto i
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	Fn4273(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[139])) = g
	D = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if D == j {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = c + 64
	F = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if F != 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	n = G
	goto d
i:
	Fn8982(m, c+24, y, c)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if K == 1 {
		L = *(*int64)(unsafe.Add(a, uint32(c)+56))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = L
		N = *(*int64)(unsafe.Add(a, uint32(c)+48))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = N
		O = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = O
		P = *(*int64)(unsafe.Add(a, uint32(c)+32))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = P
		*(*int32)(unsafe.Add(a, uint32(d))) = 1
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	E = *(*int32)(unsafe.Add(a, _consts[164]))
	if E != 0 {
		goto j
	}
	l = k
k:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	goto b
j:
	l = i
	goto k
f:
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
l:
	r = -1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 2147483710
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
e:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto a
}
func Fn10314(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, o, C, D, p, h, E, F, G, H, f, q, r int32
	var I, J, K, L, i, s, N, t, c, O, g, j, u, k, P, v int32
	var e, Q, l, n, d, w, x, y int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	z = m.G0
	b = z - 96
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	o = Fn586(m, B, l2, A)
	a = m.M
	if -1 < o {
		goto d
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	p = D + 88
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	if h == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, _consts[146]))
	if F == 2 {
		goto f
	}
	G = 0
	H = m.G0
	f = H - 16
	m.G0 = f
	q = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = G
	r = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b + 95
	I = *(*int32)(unsafe.Add(a, _consts[146]))
	if I != 2 {
		goto g
	}
	Fn4273(m, r)
	a = m.M
	J = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = q
	K = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if K == J {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = f + 16
f:
	L = *(*int32)(unsafe.Add(a, _consts[147]))
	if E == L {
		goto h
	}
	i = b + 56
	s = 0
	N = m.G0
	t = 48
	c = N - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(s)
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(O)
	Fn11411(m, c+36, c+47)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = U
	m.G0 = c + t
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	k = b + 56
	V = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = W
	X = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ac
	P = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
b:
	m.G0 = b + 96
	return
j:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = 1
	if o == v {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		n = v
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = Fn12723(m, e)
	a = m.M
	if l == 0 {
		goto k
	}
	if e == 0 {
		n = l
		goto c
	}
	base.MemoryCopy(m, l, Q, e)
	n = l
c:
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < w {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w + 1
m:
	x = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
e:
	g = b + 56
	j = Fn12722(m, 8)
	a = m.M
	if j != 0 {
		goto n
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11406(m, f+4)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765396
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(u)
	goto i
l:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = y + 1
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	goto b
}
func Fn10618(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, b, i, G, H, I, J, f, j, q, K, r, s, t, u, v int32
	var w, L, k, l, x, y, z, N, O, d, g, A, P, n, o, Q int32
	var R, B, S, T, U, e, V, W, X, Y, h, Z, C, aa, ab, ac int32
	var p, ad, c int32
	var D, ae, af, E int64
	_, _ = K, aa
	F = m.G0
	b = F - 64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[139]))
	if i <= -1 {
		goto d
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = i + 1
	H = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if H == G {
		goto e
	}
	I = 0
	J = m.G0
	f = J - 16
	m.G0 = f
	j = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if j == 1 {
		goto f
	}
	q = j
g:
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(q)
	if j != 1 {
		goto a
	}
	K = 0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[156])) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(r)
	if r == s {
		goto h
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[157]))
	if u == t {
		goto i
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[158]))
	L = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, _consts[159])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[157])) = v
	*(*uint8)(unsafe.Add(a, _consts[156])) = uint8(v)
	k = t
j:
	l = *(*int32)(unsafe.Add(a, uint32(w+k)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	if y != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
c:
	z = k + 4
	if u<<2 != z {
		k = z
		goto j
	}
	if L == 0 {
		goto a
	}
	Fn12725(m, w)
	a = m.M
a:
	m.G0 = f + 16
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	d = O
k:
	if d == -1 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if g == d {
		goto m
	}
	A = g
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = A
	if g != d {
		d = g
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	D = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4903))<<(uint(D)%64) | base.I64_extend_i32_u(l0+24)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4630))<<(uint(D)%64) | base.I64_extend_i32_u(b+28)
	Fn8591(m, b+4, 17041145, b+40)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -1 < o {
		goto o
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, R, 16907809)
	a = m.M
	e = Q
b:
	if e == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if V != 0 {
		Fn12726(m, n)
		a = m.M
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = W + -1
	C = e
q:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = ab + -1
	m.G0 = b + 64
	return C
r:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ad = m.G0
	c = ad - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	E = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(E)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(E)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G0
	p = ac - 16
	m.G0 = p
	if i != -1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, p+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = I
	goto g
i:
	N = 0
	*(*uint8)(unsafe.Add(a, _consts[156])) = uint8(N)
	goto a
h:
	Fn10203(m, f+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
	X = Fn8815(m, b+40, 19766285, 24)
	a = m.M
	if X != 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	ae = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	h = Fn12723(m, 12)
	a = m.M
	if h == 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = af
	Fn8567(m, h, 12, 4657)
	a = m.M
	C = 0
	goto q
m:
	A = d + 1
	goto n
o:
	if n != 0 {
		B = 0
		S = Fn3050(m, n, o, 1, B, B)
		a = m.M
		e = S
		goto b
	}
	if o == 0 {
		e = 20275416
		goto b
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, U, 16907861)
	a = m.M
	e = T
	goto b
t:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10620(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, b, i, G, H, I, J, f, j, q, K, r, s, t, u, v int32
	var w, L, k, l, x, y, z, N, O, d, g, A, P, n, o, Q int32
	var R, B, S, T, U, e, V, W, X, Y, h, Z, C, aa, ab, ac int32
	var p, ad, c int32
	var D, ae, af, E int64
	_, _ = K, aa
	F = m.G0
	b = F - 64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[139]))
	if i <= -1 {
		goto d
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = i + 1
	H = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if H == G {
		goto e
	}
	I = 0
	J = m.G0
	f = J - 16
	m.G0 = f
	j = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if j == 1 {
		goto f
	}
	q = j
g:
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(q)
	if j != 1 {
		goto a
	}
	K = 0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[156])) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(r)
	if r == s {
		goto h
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[157]))
	if u == t {
		goto i
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[158]))
	L = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, _consts[159])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[157])) = v
	*(*uint8)(unsafe.Add(a, _consts[156])) = uint8(v)
	k = t
j:
	l = *(*int32)(unsafe.Add(a, uint32(w+k)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	if y != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
c:
	z = k + 4
	if u<<2 != z {
		k = z
		goto j
	}
	if L == 0 {
		goto a
	}
	Fn12725(m, w)
	a = m.M
a:
	m.G0 = f + 16
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	d = O
k:
	if d == -1 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if g == d {
		goto m
	}
	A = g
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = A
	if g != d {
		d = g
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	D = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4903))<<(uint(D)%64) | base.I64_extend_i32_u(l0+24)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4630))<<(uint(D)%64) | base.I64_extend_i32_u(b+28)
	Fn8591(m, b+4, 17041145, b+40)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -1 < o {
		goto o
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, R, 16907809)
	a = m.M
	e = Q
b:
	if e == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if V != 0 {
		Fn12726(m, n)
		a = m.M
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = W + -1
	C = e
q:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = ab + -1
	m.G0 = b + 64
	return C
r:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ad = m.G0
	c = ad - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	E = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(E)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(E)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G0
	p = ac - 16
	m.G0 = p
	if i != -1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, p+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = I
	goto g
i:
	N = 0
	*(*uint8)(unsafe.Add(a, _consts[156])) = uint8(N)
	goto a
h:
	Fn10203(m, f+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
	X = Fn8815(m, b+40, 19766285, 24)
	a = m.M
	if X != 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	ae = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	h = Fn12723(m, 12)
	a = m.M
	if h == 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = af
	Fn8567(m, h, 12, 4657)
	a = m.M
	C = 0
	goto q
m:
	A = d + 1
	goto n
o:
	if n != 0 {
		B = 0
		S = Fn3050(m, n, o, 1, B, B)
		a = m.M
		e = S
		goto b
	}
	if o == 0 {
		e = 20275416
		goto b
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, U, 16907861)
	a = m.M
	e = T
	goto b
t:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10746(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, c, E, h, F, G, o, H, I, d, J, i, t, j int32
	var p, k, K, e, q, u, L, v, r, N, O, P, Q, R, l, g int32
	var S, w, s, T, f, x, y, U, V, n, W, X, z, A, B, Y int32
	var Z int32
	var aa, ab, ac, ad, ae, af, ag, ah int64
	C = m.G0
	b = C - 80
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == 0 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == E {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c + 72
	h = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if h == -2 {
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ah
	F = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn9805(m, b, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o != 0 {
		goto i
	}
	d = I
j:
	if d != 0 {
		goto k
	}
	j = 1
d:
	if h == -1 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p != h {
		goto e
	}
	k = b + 64
	K = m.G0
	e = K - 16
	m.G0 = e
	q = 4
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	v = u << 1
	if uint32(q) < uint32(v) {
		goto m
	}
	r = q
n:
	Fn8635(m, e+q, u, L, r, 8, 16)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if N != 1 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, O, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 80
	return
p:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8571(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = base.I32_div_u_s(w-s, int32(72))
	if w == s {
		goto r
	}
	f = s
	x = T
s:
	Fn9357(m, f+16)
	a = m.M
	y = f + 56
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if U == -1 {
		goto t
	}
	Fn9358(m, y)
	a = m.M
t:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if V != -1 {
		goto u
	}
	n = *(*int32)(unsafe.Add(a, uint32(f+4)))
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[139]))
	if W < X {
		goto v
	}
	Fn8601(m, n)
	a = m.M
a:
	B = x + -1
	if B != 0 {
		f = f + 72
		x = B
		goto s
	}
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == 0 {
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn12725(m, Z)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -2
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -2
	goto b
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	i = Fn12723(m, d)
	a = m.M
	if i == 0 {
		goto q
	}
	if d == 0 {
		j = i
		goto d
	}
	if o != 0 {
		goto x
	}
	t = J
y:
	base.MemoryCopy(m, i, t, d)
	j = i
	goto d
i:
	d = G
	goto j
x:
	t = o
	goto y
g:
	base.MemoryCopy(m, l0, b+8, int32(72))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if S != -2 {
		goto b
	}
	goto f
l:
	g = Fn12723(m, 48)
	a = m.M
	if g == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	goto g
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l = R + p<<4
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p + 1
	goto g
m:
	r = v
	goto n
o:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = Q
	m.G0 = e + 16
	goto e
u:
	Fn9645(m, f)
	a = m.M
	goto a
v:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	if A != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
	goto a
}
func Fn10767(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, k, e, y, z, l, A, n, B, c, o, f, C, D, E int32
	var F, g, G, H, p, I, j, d, q, h, r, J, K, i int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, s, t, u int64
	var v, w int64
	x = m.G0
	b = x - 160
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = k + 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y != -1 {
		i = 0
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = z + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = 0
	B = m.G0
	c = B - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	o = Fn597(m, A, c+8)
	a = m.M
	if o < n {
		goto d
	}
	if o != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
b:
	m.G0 = c + 96
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	switch H {
	case 0:
		goto f
	default:
	case 2:
		i = 0
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	p = 72
	Fn10400(m, b+p|4, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483620
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	d = Fn12723(m, p)
	a = m.M
	if d == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
h:
	h = Fn12723(m, 48)
	a = m.M
	if h == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	r = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	Y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Y
	s = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(l)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 3
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if J == r {
		goto j
	}
	Fn9637(m, e)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967296
	i = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 160
	return
i:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	g = c + 56
	L = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = N
	O = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = T
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	goto b
k:
	Fn8566(m, c+56)
	a = m.M
	goto c
l:
	Fn8565(m, c+56, f)
	a = m.M
	goto c
e:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto b
d:
	f = Fn4125(m)
	a = m.M
	if f == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, _consts[146]))
	if D == 2 {
		goto m
	}
	Fn8564(m, c+95)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, _consts[147]))
	if C != E {
		goto l
	}
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = K
	goto a
}
func Fn11125(m *base.Module, l0 int32, l1 int32) {
	e := m.M
	var g, f, a, b, i, j, w, q, x, r, k, s, l, n, t, y int32
	var o, u, z, p, v, A, h, c, d int32
	g = *(*int32)(unsafe.Add(e, uint32(l1)+4))
	if g == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(e, uint32(l1)))
	a = 0
f:
	b = a + 1
	i = int32(*(*uint8)(unsafe.Add(e, uint32(f+a))))
	j = base.I32_extend8_s(i)
	if j <= -1 {
		goto g
	}
	h = b
c:
	if uint32(h) < uint32(g) {
		a = h
		goto f
	}
	c = h
	d = h
a:
	*(*int32)(unsafe.Add(e, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(e, uint32(l0))) = f
	*(*int32)(unsafe.Add(e, uint32(l1)+4)) = g - d
	*(*int32)(unsafe.Add(e, uint32(l1))) = f + d
	*(*int32)(unsafe.Add(e, uint32(l0)+12)) = d - c
	*(*int32)(unsafe.Add(e, uint32(l0)+8)) = f + c
	return
e:
	*(*int32)(unsafe.Add(e, uint32(l0))) = 0
	return
g:
	w = int32(*(*uint8)(unsafe.Add(e, uint32(i)+uint32(_consts[165]))))
	switch w + -2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		c = a
		d = b
		goto a
	}
b:
	p = a + 2
	if uint32(p) < uint32(g) {
		goto k
	}
	v = 17063712
l:
	A = int32(*(*int8)(unsafe.Add(e, uint32(v))))
	if -64 <= A {
		c = a
		d = p
		goto a
	}
	h = a + 3
	goto c
d:
	n = a + 2
	if uint32(n) < uint32(g) {
		goto m
	}
	t = 17063712
n:
	y = int32(*(*int8)(unsafe.Add(e, uint32(t))))
	if -65 < y {
		c = a
		d = n
		goto a
	}
	o = a + 3
	if uint32(o) < uint32(g) {
		goto o
	}
	u = 17063712
p:
	z = int32(*(*int8)(unsafe.Add(e, uint32(u))))
	if -65 < z {
		c = a
		d = o
		goto a
	}
	h = a + 4
	goto c
q:
	if -113 < l {
		c = a
		d = b
		goto a
	}
	goto d
r:
	if 48 <= uint32((l+112)&255) {
		c = a
		d = b
		goto a
	}
	goto d
s:
	if 2 < uint32((j+15)&255) {
		c = a
		d = b
		goto a
	}
	if -64 <= l {
		c = a
		d = b
		goto a
	}
	goto d
t:
	if uint32((j+31)&255) < 12 {
		goto u
	}
	if j&-2 != -18 {
		c = a
		d = b
		goto a
	}
	if -64 <= k {
		c = a
		d = b
		goto a
	}
	goto b
v:
	if -97 < k {
		c = a
		d = b
		goto a
	}
	goto b
w:
	if k&-32 != -96 {
		c = a
		d = b
		goto a
	}
	goto b
j:
	if uint32(b) < uint32(g) {
		goto x
	}
	s = 17063712
y:
	l = int32(*(*int8)(unsafe.Add(e, uint32(s))))
	switch i + -240 {
	case 0:
		goto r
	default:
		goto s
	case 4:
		goto q
	}
i:
	if uint32(b) < uint32(g) {
		goto z
	}
	r = 17063712
A:
	k = int32(*(*int8)(unsafe.Add(e, uint32(r))))
	switch i + -224 {
	case 0:
		goto w
	default:
		goto t
	case 13:
		goto v
	}
h:
	if uint32(b) < uint32(g) {
		goto B
	}
	q = 17063712
C:
	x = int32(*(*int8)(unsafe.Add(e, uint32(q))))
	if -64 <= x {
		c = a
		d = b
		goto a
	}
	h = a + 2
	goto c
B:
	q = f + b
	goto C
z:
	r = f + b
	goto A
x:
	s = f + b
	goto y
u:
	if -64 <= k {
		c = a
		d = b
		goto a
	}
	goto b
m:
	t = f + n
	goto n
o:
	u = f + o
	goto p
k:
	v = f + p
	goto l
}
func Fn11222(m *base.Module, l0 int32) {
	a := m.M
	var y, f, b, o, h, p, l, z, A, d, B, q, g, i, j, r int32
	var k, C, e, s, t, u, v, D, c, w, n int32
	var x int64
	_ = A
	y = m.G0
	f = y - 16
	m.G0 = f
	b = *(*int32)(unsafe.Add(a, uint32(l0)+1016))
	if uint32(b) < 254 {
		h = b
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o < 0 {
		goto g
	}
	h = o
f:
	p = 32 - base.I32_clz(h)
	l = int32(1) << (uint(p) % 32)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = base.B2i32(253 < uint32(b))
	if 253 < uint32(b) {
		goto h
	}
	d = b
i:
	if uint32(l) < uint32(d) {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = l0 + 4
	if 253 < uint32(b) {
		goto k
	}
	g = q
l:
	if 253 < uint32(b) {
		goto m
	}
	i = 253
n:
	if uint32(h) < 128 {
		goto o
	}
	if l == i {
		goto b
	}
	if 536870911 < uint32(h) {
		goto a
	}
	j = int32(4) << (uint(p) % 32)
	if 2147483644 < uint32(j) {
		goto a
	}
	if uint32(b) < 254 {
		goto p
	}
	if 1073741823 < uint32(b) {
		goto a
	}
	if 2147483645 <= uint32(i<<2) {
		goto a
	}
	r = Fn12728(m, g, j)
	a = m.M
	if r == 0 {
		goto c
	}
	n = r
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+1016)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = f + 16
	return
q:
	w = d << 2
	if w == 0 {
		n = k
		goto d
	}
	base.MemoryCopy(m, k, g, w)
	n = k
	goto d
r:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	t = d << 2
	if t == s {
		goto s
	}
	base.MemoryCopy(m, q, g, t)
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+1016)) = d
	u = i << 2
	if 1073741823 < uint32(b) {
		goto e
	}
	if 2147483645 <= uint32(u) {
		goto e
	}
	Fn12726(m, g)
	a = m.M
	goto b
j:
	Fn8594(m, 19759952, 65, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	C = m.G0
	e = C - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(e))) = 19759052
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(e)
	Fn8594(m, 16780778, e+8, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d = z
	goto i
k:
	g = B
	goto l
m:
	i = b
	goto n
o:
	if 254 <= uint32(b) {
		goto r
	}
	goto b
a:
	Fn8594(m, 19759052, 35, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn11121(m, j, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	k = Fn12723(m, j)
	a = m.M
	if k != 0 {
		goto q
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	v = 8
	D = m.G0
	c = D - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19697296
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f + v
	x = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(x)%64) | base.I64_extend_i32_u(c+v)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(x)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11470(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, H, I, J, w, l, n, x, y, o, e, g, h, K, b, i int32
	var f, L, c, N, z, j, p, q, r, O, s, P, Q, d, t, A int32
	var R, B, u, S, T, U, V, W, C, D int32
	var E, X, F, G, k int64
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if v == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		return
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	if E == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = E
	y = H
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = v + -1
	*(*int64)(unsafe.Add(a, uint32(l1))) = (k + -1) & k
	o = 0
	e = y + (o-int32(uint32(base.I32_wrap_i64(base.I64_ctz(k)))>>3))*28
	g = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	h = *(*int32)(unsafe.Add(a, uint32(e+-8)))
	K = *(*int32)(unsafe.Add(a, uint32(e+-28)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = *(*int32)(unsafe.Add(a, uint32(e+-12)))
	if i == o {
		goto f
	}
	if h|g != 0 {
		goto a
	}
	j = i
	p = o
	q = 4951
	r = 0
b:
	O = *(*int32)(unsafe.Add(a, uint32(e+-20)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != P {
		goto c
	}
	Q = m.G0
	d = Q - 16
	m.G0 = d
	t = 4
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = A << 1
	if uint32(t) < uint32(B) {
		goto g
	}
	u = t
h:
	Fn11412(m, d+t, A, R, u, 4, 8)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if S != 1 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, T, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = I
	l = J
j:
	n = w + -224
	X = *(*int64)(unsafe.Add(a, uint32(l)))
	x = l + 8
	F = -9187201950435737472
	G = X & F
	if G == F {
		w = n
		l = x
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	k = G ^ -9187201950435737472
	y = n
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if i != 0 {
		goto l
	}
	z = 0
m:
	j = f
	p = 2
	q = z
	r = 4954
	goto b
n:
	L = m.G0
	c = L - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 213
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765256
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19765364
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = Fn12723(m, 12)
	a = m.M
	if f != 0 {
		goto k
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if h == 0 {
		goto o
	}
	if g != 0 {
		goto a
	}
	j = h
	p = 1
	q = 0
	r = 4952
	goto b
o:
	if g == 0 {
		goto n
	}
	goto a
l:
	z = 4953
	goto m
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = W + s<<3
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	D = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s + D
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	return
g:
	u = B
	goto h
i:
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	m.G0 = d + 16
	goto c
}
func Fn11476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, b, i, N, O, P, Q, d, j, q, R, r, s, t, u, v int32
	var w, S, k, l, x, y, z, T, A, e, B, U, C, f, D, V int32
	var E, W, X, n, F, Y, Z, G, g, H, I, aa, ab, ac, c, h int32
	var ad, ae, o, J, af, ag, K, ah, ai, aj, p int32
	_, _ = R, ah
	L = m.G0
	b = L - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[139]))
	if i <= -1 {
		goto e
	}
	N = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = i + 1
	O = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if O == N {
		goto f
	}
	P = 0
	Q = m.G0
	d = Q - 16
	m.G0 = d
	j = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if j == 1 {
		goto g
	}
	q = j
h:
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(q)
	if j != 1 {
		goto b
	}
	R = 0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[156])) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(r)
	if r == s {
		goto i
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[157]))
	if u == t {
		goto j
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[158]))
	S = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, _consts[159])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[157])) = v
	*(*uint8)(unsafe.Add(a, _consts[156])) = uint8(v)
	k = t
k:
	l = *(*int32)(unsafe.Add(a, uint32(w+k)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	if y != 0 {
		goto d
	}
	Fn2144(m, l)
	a = m.M
d:
	z = k + 4
	if u<<2 != z {
		k = z
		goto k
	}
	if S == 0 {
		goto b
	}
	Fn12725(m, w)
	a = m.M
b:
	m.G0 = d + 16
f:
	if l1 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if A == 0 {
		goto m
	}
	m.T0[A].(func(*base.Module, int32, int32, int32))(m, b+8, l0, l1)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch W {
	case 0:
		K = E
		goto n
	default:
	case 2:
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if X != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if F != 0 {
		goto q
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	G = Z + 88
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	if g == Y {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
a:
	K = -1
n:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = ai + -1
	m.G0 = b + 48
	return K
r:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aj = m.G0
	p = aj - 16
	m.G0 = p
	if i != -1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, p+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = P
	goto h
j:
	T = 0
	*(*uint8)(unsafe.Add(a, _consts[156])) = uint8(T)
	goto b
i:
	Fn10203(m, d+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto u
	}
	m.T0[C].(func(*base.Module, int32, int32))(m, b+8, l0)
	a = m.M
	goto c
m:
	e = Fn12723(m, 8)
	a = m.M
	if e == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(e))) = 19763772
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19763796
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	B = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	goto c
u:
	f = Fn12723(m, 8)
	a = m.M
	if f == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 23
	*(*int32)(unsafe.Add(a, uint32(f))) = 19763812
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19763796
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	D = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	goto c
o:
	h = b + 8
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11430(m, h, E, ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ae != 1 {
		goto v
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+24))
	J = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if J != 0 {
		goto w
	}
	Fn4105(m, o)
	a = m.M
x:
	goto a
p:
	ac = m.G0
	c = ac - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8594(m, 16780778, c+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aa = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Fn8567(m, F, aa, ab)
	a = m.M
	goto a
v:
	Fn8568(m, 19764452, 60, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	af = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(o+12)))
	Fn8567(m, J, af, ag)
	a = m.M
	goto x
t:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11501(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, c, d, z, A, B, V, C, W, p, b, q, D, E, X, h int32
	var F, j, r, k, G, Y, g, s, H, I, Z, J, K, t, u, aa int32
	var ab, ac, ad, ae, af, l, n, v, w, L, N, x, O, o, y, ag int32
	var i, ah, P, Q, R, S, T, ai, e, aj, ak, f, al int32
	var am int64
	U = m.G0
	c = U - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	z = 12
	A = l2 * z
	B = A + -12
	V = base.I32_div_u_s(B, z)
	C = d + V
	if uint32(C) < uint32(d) {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = B
	b = C
	q = l1 + 12
d:
	if p == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(q+8)))
	E = D + b
	if uint32(D) <= uint32(E) {
		p = p + -12
		b = E
		q = q + 12
		goto d
	}
c:
	X = m.G0
	h = X - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 53
	*(*int32)(unsafe.Add(a, uint32(h))) = 19778660
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(h)
	Fn8594(m, 16780778, h+8, 19778716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if b <= -1 {
		goto f
	}
	if b != 0 {
		goto g
	}
	j = 1
h:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	if uint32(d) <= uint32(b) {
		goto i
	}
	k = c + 4
	G = 1
	Y = m.G0
	g = Y - 16
	m.G0 = g
	s = d + 0
	if uint32(d) <= uint32(s) {
		goto j
	}
	H = 0
	Fn8633(m, H, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ak = m.G0
	f = ak - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19778828
	al = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19778644
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ai = m.G0
	e = ai - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19778828
	aj = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19778644
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8571(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	F = Fn12723(m, b)
	a = m.M
	if F == 0 {
		goto m
	}
	j = F
	goto h
a:
	L = w + d
	N = b - L
	if l2 == 1 {
		T = N
		goto n
	}
	x = v + L
	O = A + -12
	o = l1 + 20
	y = N
o:
	if y == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o+-4)))
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = 10
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ah)
	P = y + -1
	if uint32(P) < uint32(i) {
		goto k
	}
	Q = x + 1
	if i == 0 {
		goto p
	}
	base.MemoryCopy(m, Q, ag, i)
p:
	R = P - i
	S = O + -12
	if S != 0 {
		x = Q + i
		O = S
		o = o + 12
		y = R
		goto o
	}
	T = R
n:
	am = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b - T
	m.G0 = c + 16
	return
b:
	if d == 0 {
		v = l
		w = n
		goto a
	}
	base.MemoryCopy(m, l+n, W, d)
	v = l
	w = n
	goto a
i:
	if d == 0 {
		v = j
		w = r
		goto a
	}
	l = j
	n = r
	goto b
q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = ae
	n = af
	goto b
j:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = 8
	K = I << 1
	if uint32(s) < uint32(K) {
		goto r
	}
	t = s
s:
	if uint32(t) < uint32(J) {
		goto t
	}
	u = t
u:
	Fn12063(m, g+4, I, Z, u, G, G)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aa != 1 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, ab, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	t = K
	goto s
t:
	u = J
	goto u
v:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ad
	m.G0 = g + 16
	goto q
}
func Fn11588(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, h, c, l, ag, B, C, i, j, n, o, k, r, D, E, F int32
	var G, H, I, s, J, K, L, N, t, ah, ai, g, u, O, aj, P int32
	var v, ak, al, am, an, ao, w, Q, R, b, p, x, y, ap, z, S int32
	var T, U, aq, ar, V, W, q, X, Y, Z, as, d, at, au, e, av int32
	var f, A, aa, ab, aw, ax int32
	var ac, ad, ae int64
	af = m.G0
	h = af - 16
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = 0
	C = 1
	i = B
	j = c
	n = C
	o = C
	k = B
e:
	if uint32(l) <= uint32(k) {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = 3
	E = i << (uint(D) % 32)
	F = r + E
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = ag + k<<(uint(D)%32)
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(I) < uint32(G) {
		goto g
	}
	s = I
h:
	J = 4
	K = *(*int32)(unsafe.Add(a, uint32(F+J)))
	L = H + J
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(K) < uint32(N) {
		goto i
	}
	t = N
j:
	if uint32(t) < uint32(s) {
		b = j
		p = r
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != ah {
		w = r
		goto c
	}
	ai = m.G0
	g = ai - 16
	m.G0 = g
	u = 4
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = O << 1
	if uint32(u) < uint32(P) {
		goto k
	}
	v = u
l:
	Fn12063(m, g+u, O, aj, v, 4, 8)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ak != 1 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, al, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	A = h + 4
	aa = 19778612
	ab = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if aw != 1 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)+8))
	Fn8618(m, ab, ax, b, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	av = m.G0
	f = av - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	ae = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ae | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ae | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19779236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = m.G0
	e = au - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	ad = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ad | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ad | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19779220)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = h + 16
	return
d:
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto a
q:
	as = m.G0
	d = as - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	ac = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ac | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ac | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19779204)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if uint32(b) <= uint32(i) {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(p+E+4)))
	y = *(*int32)(unsafe.Add(a, uint32(L)))
	ap = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto r
	}
	z = o
s:
	if uint32(x) < uint32(y) {
		goto t
	}
	S = l
u:
	if uint32(z) < uint32(S) {
		goto v
	}
	if uint32(b) < uint32(c) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if b == c {
		goto w
	}
	T = b - c
	U = T << 3
	if U == 0 {
		goto x
	}
	base.MemoryCopy(m, p, p+c<<3, U)
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
w:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if ar != 0 {
		goto y
	}
	V = 0
z:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(V)
	goto a
g:
	s = G
	goto h
i:
	t = K
	goto j
c:
	Q = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = w + j<<3
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(R))) = s
	b = Q
	p = w
	goto b
A:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = ao
	goto c
k:
	v = P
	goto l
m:
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	m.G0 = g + 16
	goto A
v:
	W = z + 1
	if ap == 0 {
		goto B
	}
	q = n
	X = W
	Y = o
	Z = k
C:
	if uint32(q) < uint32(b) {
		i = q
		j = b
		n = X
		o = Y
		k = Z
		goto e
	}
	goto q
r:
	z = n
	goto s
t:
	S = c
	goto u
y:
	V = aq
	goto z
B:
	q = i
	X = n
	Y = W
	Z = o
	goto C
o:
	Fn8618(m, 0, ab, b, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11591(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ah, h, c, l, ai, B, C, i, j, n, o, k, r, D, E, F int32
	var G, H, I, s, J, K, L, N, t, aj, ak, g, u, O, al, P int32
	var v, Q, am, an, ao, ap, aq, w, R, S, T, b, p, x, y, ar int32
	var z, U, V, W, as, at, X, Y, q, Z, aa, ab, au, d, av, aw int32
	var e, ax, f, A, ac, ad, ay, az int32
	var ae, af, ag int64
	ah = m.G0
	h = ah - 16
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = 0
	C = 1
	i = B
	j = c
	n = C
	o = C
	k = B
e:
	if uint32(l) <= uint32(k) {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = 1
	E = i << (uint(D) % 32)
	F = r + E
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	H = ai + k<<(uint(D)%32)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if uint32(I) < uint32(G) {
		goto g
	}
	s = I
h:
	J = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(F+J))))
	L = H + J
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32(K) < uint32(N) {
		goto i
	}
	t = N
j:
	if uint32(t) < uint32(s) {
		b = j
		p = r
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != aj {
		w = r
		goto c
	}
	ak = m.G0
	g = ak - 16
	m.G0 = g
	u = 4
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = O << 1
	if uint32(u) < uint32(P) {
		goto k
	}
	v = u
l:
	Q = 1
	Fn12063(m, g+u, O, al, v, Q, 2)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if am != Q {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, an, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	A = h + 4
	ac = 19778612
	ad = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	if ay != 1 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(A)+8))
	Fn8618(m, ad, az, b, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ax = m.G0
	f = ax - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	ag = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ag | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ag | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19779236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G0
	e = aw - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	af = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = af | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = af | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19779220)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = h + 16
	return
d:
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto a
q:
	au = m.G0
	d = au - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	ae = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ae | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ae | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19779204)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if uint32(b) <= uint32(i) {
		goto p
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(p+E+1))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ar = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto r
	}
	z = o
s:
	if uint32(x) < uint32(y) {
		goto t
	}
	U = l
u:
	if uint32(z) < uint32(U) {
		goto v
	}
	if uint32(b) < uint32(c) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if b == c {
		goto w
	}
	V = b - c
	W = V << 1
	if W == 0 {
		goto x
	}
	base.MemoryCopy(m, p, p+c<<1, W)
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
w:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if at != 0 {
		goto y
	}
	X = 0
z:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(X)
	goto a
g:
	s = G
	goto h
i:
	t = K
	goto j
c:
	R = 1
	S = j + R
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	T = w + j<<(uint(R)%32)
	*(*uint8)(unsafe.Add(a, uint32(T)+1)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(s)
	b = S
	p = w
	goto b
A:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = aq
	goto c
k:
	v = P
	goto l
m:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap
	m.G0 = g + 16
	goto A
v:
	Y = z + 1
	if ar == 0 {
		goto B
	}
	q = n
	Z = Y
	aa = o
	ab = k
C:
	if uint32(q) < uint32(b) {
		i = q
		j = b
		n = Z
		o = aa
		k = ab
		goto e
	}
	goto q
r:
	z = n
	goto s
t:
	U = c
	goto u
y:
	X = as
	goto z
B:
	q = i
	Z = n
	aa = Y
	ab = o
	goto C
o:
	Fn8618(m, 0, ad, b, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11606(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, B, aq, d, r, C, k, D, ar, as, E, F, G, H, l, I int32
	var at, au, J, n, K, av, e, s, L, t, N, aw, O, u, v, ax int32
	var ay, az, aA, aB, w, P, x, aC, f, y, g, Q, R, aD, S, z int32
	var T, U, V, o, W, aE, aF, X, aG, Y, p, Z, h, A, b, aa int32
	var aH, ab, aI, aJ, ac, aK, ad, aL, ae, af, aM, ag, c, i, ah, j int32
	var aN, ai, aO, aP, aj, aQ, ak, aR, al, aS, q, am, an, ao int32
	var aT, aU, aV int64
	ap = m.G0
	B = ap - 16
	m.G0 = B
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq == -1 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != -1 {
		goto j
	}
	if d == 0 {
		goto a
	}
	k = r
	D = d
k:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if ar != 0 {
		as = *(*int32)(unsafe.Add(a, uint32(k+4)))
		Fn12726(m, as)
		a = m.M
	}
	E = D + -1
	if E != 0 {
		k = k + 16
		D = E
		goto k
	}
a:
	m.G0 = B + 16
	return
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(d) <= uint32(C-n) {
		goto l
	}
	K = 16
	av = m.G0
	e = av - K
	m.G0 = e
	s = d + n
	if uint32(d) <= uint32(s) {
		goto m
	}
	L = 0
	Fn8633(m, L, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F == -1 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H == 0 {
		goto o
	}
	l = G
	I = H
p:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if at != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(l+4)))
		Fn12726(m, au)
		a = m.M
	}
	J = I + -1
	if J != 0 {
		l = l + 16
		I = J
		goto p
	}
o:
	if F != 0 {
		Fn12726(m, G)
		a = m.M
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aG == -1 {
		goto a
	}
	Y = 2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(p) < uint32(Y) {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = Y
	A = 0
q:
	b = Z + A
	aa = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aH = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aa != aH {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aJ = Fn12675(m, ab, aI, aa)
	a = m.M
	if aJ != 0 {
		goto d
	}
	ac = b + 28
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ad = b + 12
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aK == aL {
		goto r
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(ae)
r:
	af = h + -1
	aM = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aM == 0 {
		goto s
	}
	Fn12725(m, ab)
	a = m.M
s:
	if uint32(p) <= uint32(h+0) {
		ao = af
		goto t
	}
	ag = p - h
	c = b + 32
	i = af
u:
	ah = *(*int32)(unsafe.Add(a, uint32(c+8)))
	j = Z + i<<4
	aN = *(*int32)(unsafe.Add(a, uint32(j+-8)))
	if ah != aN {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(j+-12)))
	aP = Fn12675(m, ai, aO, ah)
	a = m.M
	if aP != 0 {
		goto e
	}
	aj = c + 12
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ak = j + -4
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if aQ == aR {
		goto v
	}
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(al)
v:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if aS == 0 {
		q = i
		goto f
	}
	Fn12725(m, ai)
	a = m.M
	q = i
f:
	am = ag + -1
	if am != 0 {
		ag = am
		c = c + 16
		i = q
		goto u
	}
	ao = q
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ao
c:
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	if r+x == g+16 {
		goto b
	}
	o = g + 20
	W = int32(uint32(x-f+-16) >> 4)
x:
	aE = *(*int32)(unsafe.Add(a, uint32(o+-4)))
	if aE != 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(o)))
		Fn12726(m, aF)
		a = m.M
	}
	X = W + -1
	if X != 0 {
		o = o + 16
		W = X
		goto x
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	goto b
h:
	P = 4
	x = d << (uint(P) % 32)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = 0
	y = w
y:
	g = r + f
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q == -1 {
		goto w
	}
	R = 12
	aD = *(*int32)(unsafe.Add(a, uint32(g+R)))
	S = 4
	aT = *(*int64)(unsafe.Add(a, uint32(g+S)))
	z = aC + w<<(uint(P)%32) + f
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	*(*int64)(unsafe.Add(a, uint32(z+S))) = aT
	*(*int32)(unsafe.Add(a, uint32(z+R))) = aD
	T = y + 1
	U = f + 16
	if x != U {
		f = U
		y = T
		goto y
	}
	V = T
	goto g
l:
	if d == 0 {
		V = n
		goto g
	}
	w = n
	goto h
z:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = aB
	goto h
m:
	t = 4
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = N << 1
	if uint32(s) < uint32(O) {
		goto A
	}
	u = s
B:
	if uint32(u) < uint32(t) {
		goto C
	}
	v = u
D:
	Fn11529(m, e+t, N, aw, v, 4, K)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ax != 1 {
		goto E
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, ay, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	u = O
	goto B
C:
	v = t
	goto D
E:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA
	m.G0 = e + 16
	goto z
d:
	an = A + 16
	if p<<4+-16 != an {
		h = h + 1
		A = an
		goto q
	}
	goto c
e:
	aU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aV
	q = i + 1
	goto f
}
func Fn11639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, av, b, aw, ax, ay, az, c, aA, K, L, N, k, aB, O, aC int32
	var aD, aE, aF, aG, t, aH, P, aI, u, aJ, Q, R, S, l, aK, T int32
	var aL, g, aM, U, v, aN, aO, aP, aQ, w, aR, V, W, f, X, n int32
	var D, Y, Z, E, x, aa, aS, aT, ab, F, y, G, ac, aU, aV, aW int32
	var aX, aY, aZ, a0, H, I, J, a1, a2, d, a3, ad, ae, af, o, a4 int32
	var ag, a5, a6, a7, a8, a9, z, ba, ah, bb, A, bc, ai, aj, ak, p int32
	var bd, al, be, h, bf, e, bg, am, an, ao, q, bh, ap, bi, bj, bk int32
	var bl, bm, B, bn, aq, bo, C, bp, ar, as, at, r, bq, au, br, i int32
	var bs, j int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB int64
	s = 0
	av = m.G0
	b = av - 96
	m.G0 = b
	if l1 != 1 {
		j = s
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11679(m, b+64, aw, l2, l3, l3)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ax == -1 {
		j = s
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	bt = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if az == 0 {
		goto p
	}
	c = b + 32
	Fn11599(m, c)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aA {
	default:
	case 1:
		goto q
	case 2:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	}
e:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn12726(m, aM)
	a = m.M
	j = s
d:
	m.G0 = b + 96
	return j
w:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if U == -1 {
		j = s
		goto d
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	bA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bB
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if aN == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aO != 1 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aP == aQ {
		goto j
	}
i:
	w = Fn12723(m, l3)
	a = m.M
	if w == 0 {
		goto w
	}
	if l3 == 0 {
		goto x
	}
	base.MemoryCopy(m, w, l2, l3)
x:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	V = b + 32
	W = 1
	f = b + 64
y:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if X == 5 {
		goto z
	}
	if X != 6 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(n) < 2 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = n * 28
	Z = 0
	E = Z
	x = Z
A:
	aa = *(*int32)(unsafe.Add(a, uint32(D+E+24)))
	aS = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if aS != 1 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if aT != 0 {
		goto k
	}
	ab = E + 28
	if Y != ab {
		E = ab
		x = x + 1
		goto A
	}
h:
	H = 0
l:
	Fn12726(m, w)
	a = m.M
	if H != 0 {
		goto j
	}
	I = l2
	J = l3
B:
	if J == 0 {
		goto C
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	a2 = Fn11645(m, b+64, a1)
	a = m.M
	if a2 != 0 {
		I = I + 1
		J = J + -1
		goto B
	}
j:
	d = b + 64
	Fn11599(m, d)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	switch a3 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	}
f:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn12726(m, bf)
	a = m.M
	j = 1
	goto d
a:
	Fn12725(m, g)
	a = m.M
	goto e
u:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R == 0 {
		goto J
	}
	S = R
	l = Q
K:
	Fn11599(m, l)
	a = m.M
	Fn11600(m, l)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l+24)))
	Fn12725(m, aK)
	a = m.M
	T = S + -1
	if T != 0 {
		S = T
		l = l + 28
		goto K
	}
J:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aL == 0 {
		goto e
	}
	g = Q
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aI == 0 {
		goto m
	}
	Fn12725(m, P)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn11599(m, u)
	a = m.M
	Fn11600(m, u)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+24))
	Fn12725(m, aJ)
	a = m.M
	g = u
	goto a
s:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn11599(m, t)
	a = m.M
	Fn11600(m, t)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(t)+24))
	Fn12725(m, aH)
	a = m.M
	g = t
	goto a
r:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = aG
	goto a
q:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aE
	goto a
v:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L == 0 {
		goto L
	}
	N = L
	k = K
M:
	Fn11599(m, k)
	a = m.M
	Fn11600(m, k)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(k+24)))
	Fn12725(m, aB)
	a = m.M
	O = N + -1
	if O != 0 {
		N = O
		k = k + 28
		goto M
	}
L:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aC == 0 {
		goto e
	}
	g = K
	goto a
C:
	e = b + 64
	Fn11599(m, e)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	switch bg {
	default:
	case 1:
		goto N
	case 2:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	case 6:
		goto R
	case 7:
		goto S
	}
g:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn12726(m, bs)
	a = m.M
	j = 0
	goto d
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f = a0
	goto y
k:
	F = D + Y
	y = n + -1
	G = n * -28
T:
	if G == 0 {
		goto U
	}
	ac = *(*int32)(unsafe.Add(a, uint32(F+-4)))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if aU != 1 {
		goto V
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if aV == 0 {
		F = F + -28
		y = y + -1
		G = G + 28
		goto T
	}
V:
	aW = Fn11682(m, D, n, y, V, W)
	a = m.M
	if aW != 0 {
		H = 1
		goto l
	}
	if x == y {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aZ = Fn11682(m, aX, aY, x, V, W)
	a = m.M
	H = aZ
	goto l
U:
	Fn8624(m, 19773960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn12725(m, h)
	a = m.M
	goto f
H:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj == 0 {
		goto W
	}
	ak = aj
	p = ai
X:
	Fn11599(m, p)
	a = m.M
	Fn11600(m, p)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(p+24)))
	Fn12725(m, bd)
	a = m.M
	al = ak + -1
	if al != 0 {
		ak = al
		p = p + 28
		goto X
	}
W:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if be == 0 {
		goto f
	}
	h = ai
	goto b
G:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ah == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bb == 0 {
		goto n
	}
	Fn12725(m, ah)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn11599(m, A)
	a = m.M
	Fn11600(m, A)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(A)+24))
	Fn12725(m, bc)
	a = m.M
	h = A
	goto b
F:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn11599(m, z)
	a = m.M
	Fn11600(m, z)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(z)+24))
	Fn12725(m, ba)
	a = m.M
	h = z
	goto b
E:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a8 == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = a9
	goto b
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a6 == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = a7
	goto b
I:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae == 0 {
		goto Y
	}
	af = ae
	o = ad
Z:
	Fn11599(m, o)
	a = m.M
	Fn11600(m, o)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(o+24)))
	Fn12725(m, a4)
	a = m.M
	ag = af + -1
	if ag != 0 {
		af = ag
		o = o + 28
		goto Z
	}
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a5 == 0 {
		goto f
	}
	h = ad
	goto b
c:
	Fn12725(m, i)
	a = m.M
	goto g
R:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if as == 0 {
		goto aa
	}
	at = as
	r = ar
ab:
	Fn11599(m, r)
	a = m.M
	Fn11600(m, r)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(r+24)))
	Fn12725(m, bq)
	a = m.M
	au = at + -1
	if au != 0 {
		at = au
		r = r + 28
		goto ab
	}
aa:
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if br == 0 {
		goto g
	}
	i = ar
	goto c
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aq == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bo == 0 {
		goto o
	}
	Fn12725(m, aq)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn11599(m, C)
	a = m.M
	Fn11600(m, C)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(C)+24))
	Fn12725(m, bp)
	a = m.M
	i = C
	goto c
P:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn11599(m, B)
	a = m.M
	Fn11600(m, B)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(B)+24))
	Fn12725(m, bn)
	a = m.M
	i = B
	goto c
O:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bl == 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = bm
	goto c
N:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bj == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = bk
	goto c
S:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if an == 0 {
		goto ac
	}
	ao = an
	q = am
ad:
	Fn11599(m, q)
	a = m.M
	Fn11600(m, q)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(q+24)))
	Fn12725(m, bh)
	a = m.M
	ap = ao + -1
	if ap != 0 {
		ao = ap
		q = q + 28
		goto ad
	}
ac:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bi == 0 {
		goto g
	}
	i = am
	goto c
}
func Fn11714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, W, d, v, w, r, h, X, Y, Z, x, y, z, e, aa int32
	var i, ab, ac, A, B, ad, ae, C, j, af, D, ag, ah, k, s, ai int32
	var E, F, G, aj, H, l, ak, al, I, J, K, f, am, n, an, ao int32
	var L, N, ap, aq, O, o, ar, P, as, at, p, t, au, Q, R, S int32
	var av, T, U, q, g, aw, u, ax, c, ay int32
	V = m.G0
	b = V - 48
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if W == 2 {
		goto k
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if X&1 == d {
		goto l
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+354)))
	if Y != 1 {
		x = d
		goto m
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+355)))
	x = Z
m:
	y = Fn11560(m, l0, l1, l2, b+8)
	a = m.M
	if y != 0 {
		g = y
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z&x&1 == 0 {
		E = z
		goto n
	}
	e = b + 8
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if aa != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ab != 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	j = i
p:
	if uint32(A) <= uint32(j) {
		goto q
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(ac+j))))
	if af <= -65 {
		goto h
	}
c:
	k = 0
d:
	s = k
r:
	if s != 0 {
		g = s
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = ai
n:
	if E != 1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(r) <= uint32(F) {
		goto a
	}
	G = w + F
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aj != 0 {
		goto a
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = v + H
	u = 0
i:
	m.G0 = b + 48
	return u
s:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+44)
	ax = m.G0
	c = ax - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16779917
	ay = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 2 <= uint32(aw) {
		goto s
	}
	Fn12726(m, g)
	a = m.M
	u = 1
	goto i
k:
	Fn8672(m, 19631636, 43, 19772776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = 0
	goto i
l:
	l = v
t:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h)+354)))
	if ak != 1 {
		I = 0
		goto u
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+355)))
	I = al
u:
	J = Fn11560(m, l0, l1, l2, b+8)
	a = m.M
	if J != 0 {
		g = J
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if K&I&1 == 0 {
		Q = K
		goto v
	}
	f = b + 8
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if am != 1 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if an != 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	o = n
x:
	if uint32(L) <= uint32(o) {
		goto y
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(ao+o))))
	if ar <= -65 {
		goto f
	}
e:
	p = 0
g:
	t = p
z:
	if t != 0 {
		g = t
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = au
v:
	if Q != 1 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(r) <= uint32(R) {
		q = l
		goto j
	}
	S = w + R
	av = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if av != 0 {
		q = l
		goto j
	}
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(T)
	U = l + T
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = U
	q = U
j:
	if q != r {
		l = q
		goto t
	}
	goto a
o:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(B) <= uint32(i) {
		goto A
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(ad+i))))
	if !(ae <= -65) {
		k = 0
		goto d
	}
B:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	s = C
	goto r
A:
	if i == B {
		k = 0
		goto d
	}
	goto B
h:
	D = Fn11560(m, l0, l1, l2, e)
	a = m.M
	if D != 0 {
		k = D
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag != 1 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = ah
	goto p
q:
	if j == A {
		goto c
	}
	goto h
w:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(N) <= uint32(n) {
		goto C
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(ap+n))))
	if !(aq <= -65) {
		p = 0
		goto g
	}
D:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	t = O
	goto z
C:
	if n == N {
		p = 0
		goto g
	}
	goto D
f:
	P = Fn11560(m, l0, l1, l2, f)
	a = m.M
	if P != 0 {
		p = P
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if as != 1 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = at
	goto x
y:
	if o == L {
		goto e
	}
	goto f
	goto f
}
func Fn11964(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, j, k, d, l, e, u, v, h, w, f, n, x, y, z int32
	var A, B, i, o, g, p, q, C, D, E, F, G, r, s, H, c int32
	var I int64
	t = m.G0
	b = t - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l)+12))
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19777594, 9)
	a = m.M
	if u != 0 {
		c = k
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if v&128 != 0 {
		goto b
	}
	h = 1
	w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, h)
	a = m.M
	if w != 0 {
		c = h
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f + 44
	n = 13
	x = Fn9276(m, l1, 19778022, 14, 19778036, 11, f+8, 5005, 19778047, n, f+20, 5006, 19778060, n, f+32, 5007, 19778073, 12, b+28, 4711)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	r = y
	s = A
c:
	H = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, r, 19775928, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 48
	return c
b:
	B = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if B != 0 {
		c = k
		goto a
	}
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	o = 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + o
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	p = 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + p
	q = 13
	C = Fn9276(m, b+28, 19778022, 14, 19778036, 11, g+8, 5005, 19778047, q, g+20, 5006, 19778060, q, g+32, 5007, 19778073, o, b+p, 4711)
	a = m.M
	if C != 0 {
		c = i
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, 19630309, 2)
	a = m.M
	if G != 0 {
		c = i
		goto a
	}
	r = d
	s = e
	goto c
}
func Fn11979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, h, i, l, c, j, f, n, y, o, p, z, q, A, B int32
	var C, d, r, g, s, t, D, E, F, G, H, e, u, k, I, v int32
	var w int64
	x = m.G0
	b = x - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 20106744, l)
	a = m.M
	if h != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		o = y & 8388608
		w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		if n != 0 {
			d = l
		} else {
			if o == 0 {
				C = Fn11980(m, i, l1)
				a = m.M
				d = C
			} else {
				p = 1
				z = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 19775650, p)
				a = m.M
				if z != 0 {
					d = p
				} else {
					q = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(q)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
					*(*int32)(unsafe.Add(a, uint32(b))) = c
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					A = Fn11980(m, i, b+16)
					a = m.M
					if A != 0 {
						d = q
					} else {
						B = Fn9216(m, b, 19630309, 2)
						a = m.M
						d = B
					}
				}
			}
		}
		if h == 1 {
			k = d
		} else {
			r = 12
			g = i + r
			s = h*r + -12
			t = d
			for {
				if t&1 == 0 {
					if o == 0 {
						G = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 19774836, 2)
						a = m.M
						if G != 0 {
							e = 1
						} else {
							H = Fn11980(m, g, l1)
							a = m.M
							e = H
						}
					} else {
						D = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(D)
						*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
						*(*int32)(unsafe.Add(a, uint32(b))) = c
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						E = Fn11980(m, g, b+16)
						a = m.M
						if E == 0 {
							F = Fn9216(m, b, 19630309, 2)
							a = m.M
							e = F
						} else {
							e = 1
						}
					}
				} else {
					e = 1
				}
				u = s + -12
				if u != 0 {
					g = g + 12
					s = u
					t = e
					continue
				}
				break
				break
			}
			k = e
		}
	} else {
		k = n
	}
	if k != 0 {
		v = 1
	} else {
		I = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 20106745, 1)
		a = m.M
		v = I
	}
	m.G0 = b + 32
	return v
}
func Fn11980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, h, i, l, c, j, f, n, x, o, p, y, q, z, A int32
	var B, d, g, r, s, C, D, E, F, G, e, t, k, H, u int32
	var v int64
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 20106744, l)
	a = m.M
	if h != 0 {
		x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		o = x & 8388608
		v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		if n != 0 {
			d = l
		} else {
			if o == 0 {
				B = Fn11981(m, i, l1)
				a = m.M
				d = B
			} else {
				p = 1
				y = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 19775650, p)
				a = m.M
				if y != 0 {
					d = p
				} else {
					q = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(q)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
					*(*int32)(unsafe.Add(a, uint32(b))) = c
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					z = Fn11981(m, i, b+16)
					a = m.M
					if z != 0 {
						d = q
					} else {
						A = Fn9216(m, b, 19630309, 2)
						a = m.M
						d = A
					}
				}
			}
		}
		if h == 1 {
			k = d
		} else {
			g = i + 8
			r = h<<3 + -8
			s = d
			for {
				if s&1 == 0 {
					if o == 0 {
						F = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 19774836, 2)
						a = m.M
						if F != 0 {
							e = 1
						} else {
							G = Fn11981(m, g, l1)
							a = m.M
							e = G
						}
					} else {
						C = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(C)
						*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
						*(*int32)(unsafe.Add(a, uint32(b))) = c
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						D = Fn11981(m, g, b+16)
						a = m.M
						if D == 0 {
							E = Fn9216(m, b, 19630309, 2)
							a = m.M
							e = E
						} else {
							e = 1
						}
					}
				} else {
					e = 1
				}
				t = r + -8
				if t != 0 {
					g = g + 8
					r = t
					s = e
					continue
				}
				break
				break
			}
			k = e
		}
	} else {
		k = n
	}
	if k != 0 {
		u = 1
	} else {
		H = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 20106745, 1)
		a = m.M
		u = H
	}
	m.G0 = b + 32
	return u
}
func Fn12072(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, l, v, w, d, x, y, z, f, c, n, A, h, o, p int32
	var q, r, B, s, g, e, C, i, j, D, k, t int32
	var E, F, G, H, I, J, K, L, N, O, P, Q int64
	u = m.G0
	b = u - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if v == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = w
a:
	if uint32(g) < 128 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 0 {
		goto h
	}
	j = 1
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	k = l2 + 4
	O = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = O
	P = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Q
c:
	m.G0 = b + 32
	return
i:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(t)
	goto c
f:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	if x != 4 {
		g = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+29)))
	if y&255 != 0 {
		g = d
		goto a
	}
	if 255 < uint32(d) {
		g = d
		goto a
	}
	if uint32(d) < 128 {
		g = d
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+23)))
	if z == 0 {
		s = d
		goto e
	}
	f = l2 + 4
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != 0 {
		goto j
	}
	E = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	n = 0
	p = 1
	q = n
	r = n
k:
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = N
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r<<8&65280 | q | p&255
	goto c
l:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	t = s
	goto d
j:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = Fn12723(m, c)
	a = m.M
	if h == 0 {
		goto l
	}
	if c == 0 {
		goto m
	}
	base.MemoryCopy(m, h, A, c)
m:
	H = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	o = int32(uint32(h) >> 8)
	if c == -1 {
		s = o
		goto e
	}
	p = h
	q = h & -65536
	r = o
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	t = g
	goto d
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = Fn12723(m, e)
	a = m.M
	if i == 0 {
		goto i
	}
	if e == 0 {
		j = i
		goto b
	}
	base.MemoryCopy(m, i, C, e)
	j = i
	goto b
}
func Fn12087(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, I, b, n, x, J, y, z, K, L, N, c, O, A, P, h int32
	var Q, o, p, R, i, j, S, e, B, T, C, q, U, V, W, X int32
	var Y, k, g, Z, r, s, D, aa, f, t, E, F, ab, G, H, u int32
	var v, ac, ad, ae, af, ag, w, ah, ai, aj, l int32
	d = l1
	I = m.G0
	b = I - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(d) < 128 {
		goto e
	}
	n = d&63 | -128
	x = int32(uint32(d) >> 6)
	if 2048 <= uint32(d) {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(n)
	J = x | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(J)
	c = 2
a:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = P + A*28
	Q = *(*int32)(unsafe.Add(a, uint32(h+-28)))
	if Q == 8 {
		goto i
	}
h:
	o = Fn12723(m, c)
	a = m.M
	if o == 0 {
		goto j
	}
	if c == 0 {
		goto k
	}
	base.MemoryCopy(m, o, b+12, c)
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p != R {
		goto b
	}
	i = 4
	j = l0 + i
	S = m.G0
	e = S - 16
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	C = B << 1
	if uint32(i) < uint32(C) {
		goto l
	}
	q = i
m:
	Fn12063(m, e+i, B, T, q, 4, 28)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if U != 1 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, V, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	c = 1
	goto a
f:
	y = int32(uint32(d) >> 12)
	z = x&63 | -128
	if !(65535 < uint32(d)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(n)
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(z)
		K = y | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(K)
		c = 3
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(z)
	L = y&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(L)
	N = int32(uint32(d)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(N)
	c = 4
	goto a
j:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aj = m.G0
	l = aj - 16
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(l+15)
	Fn8594(m, 16780778, l, 19830484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai + 1
	m.G0 = b + 16
	return
i:
	g = h + -24
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	r = h + -16
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(c) <= uint32(Z-s) {
		w = s
		goto d
	}
	D = 1
	aa = m.G0
	f = aa - 16
	m.G0 = f
	t = c + s
	if uint32(c) <= uint32(t) {
		goto o
	}
	E = 0
	Fn8633(m, E, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = Y + p*28
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + 1
	goto c
l:
	q = C
	goto m
n:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = X
	m.G0 = e + 16
	goto b
d:
	if c == 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h+-20)))
	base.MemoryCopy(m, ah+w, b+12, c)
p:
	*(*int32)(unsafe.Add(a, uint32(r))) = w + c
	goto c
q:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	w = ag
	goto d
o:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = 8
	H = F << 1
	if uint32(t) < uint32(H) {
		goto r
	}
	u = t
s:
	if uint32(u) < uint32(G) {
		goto t
	}
	v = u
u:
	Fn12063(m, f+4, F, ab, v, D, D)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ac != 1 {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, ad, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	u = H
	goto s
t:
	v = G
	goto u
v:
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = af
	m.G0 = f + 16
	goto q
}
func Fn12101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, h, i, l, c, j, f, n, x, o, p, y, q, z, A int32
	var B, d, g, r, s, C, D, E, F, G, e, t, k, H, u int32
	var v int64
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 20106744, l)
	a = m.M
	if h != 0 {
		x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		o = x & 8388608
		v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		if n != 0 {
			d = l
		} else {
			if o == 0 {
				B = Fn12102(m, i, l1)
				a = m.M
				d = B
			} else {
				p = 1
				y = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 19775650, p)
				a = m.M
				if y != 0 {
					d = p
				} else {
					q = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(q)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
					*(*int32)(unsafe.Add(a, uint32(b))) = c
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					z = Fn12102(m, i, b+16)
					a = m.M
					if z != 0 {
						d = q
					} else {
						A = Fn9216(m, b, 19630309, 2)
						a = m.M
						d = A
					}
				}
			}
		}
		if h == 1 {
			k = d
		} else {
			g = i + 8
			r = h<<3 + -8
			s = d
			for {
				if s&1 == 0 {
					if o == 0 {
						F = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 19774836, 2)
						a = m.M
						if F != 0 {
							e = 1
						} else {
							G = Fn12102(m, g, l1)
							a = m.M
							e = G
						}
					} else {
						C = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(C)
						*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
						*(*int32)(unsafe.Add(a, uint32(b))) = c
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						D = Fn12102(m, g, b+16)
						a = m.M
						if D == 0 {
							E = Fn9216(m, b, 19630309, 2)
							a = m.M
							e = E
						} else {
							e = 1
						}
					}
				} else {
					e = 1
				}
				t = r + -8
				if t != 0 {
					g = g + 8
					r = t
					s = e
					continue
				}
				break
				break
			}
			k = e
		}
	} else {
		k = n
	}
	if k != 0 {
		u = 1
	} else {
		H = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 20106745, 1)
		a = m.M
		u = H
	}
	m.G0 = b + 32
	return u
}
func Fn12244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, D, c, l, r, E, s, t, F, G, H, h, d, i, I, g int32
	var n, u, J, e, K, o, v, L, N, O, P, p, w, j, Q, b int32
	var x, R, y, S, q int32
	var k, z, A, B, C int64
	f = l1
	D = m.G0
	c = D - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if uint32(f) < 128 {
		goto d
	}
	l = f&63 | -128
	r = int32(uint32(f) >> 6)
	if 2048 <= uint32(f) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(l)
	E = r | 192
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(E)
	h = 2
a:
	d = h
	i = c + 4
f:
	I = m.G0
	g = I - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	n = Fn12360(m, 2, g+8, 1, g+4)
	a = m.M
	if n == 0 {
		goto g
	}
	if n == 76 {
		goto h
	}
	u = n
i:
	*(*int32)(unsafe.Add(a, _consts[9])) = u
	e = -1
j:
	m.G0 = g + 16
	if e != -1 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, _consts[166]))
	if K == 20103312 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = 20103312
l:
	o = 0
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(o)
	*(*uint16)(unsafe.Add(a, uint32(c)+9)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(o)
	L = *(*int32)(unsafe.Add(a, _consts[166]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if O != 0 {
		p = d
		w = i
		goto b
	}
	x = c + 8
m:
	B = *(*int64)(unsafe.Add(a, uint32(x)))
	C = 255
	if B&C != C {
		goto n
	}
	q = 0
c:
	m.G0 = c + 16
	return q
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(f)
	h = 1
	goto a
e:
	s = int32(uint32(f) >> 12)
	t = r&63 | -128
	if !(65535 < uint32(f)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(l)
		*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(t)
		F = s | 224
		*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(F)
		h = 3
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(t)
	G = s&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(G)
	H = int32(uint32(f)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(H)
	h = 4
	goto a
o:
	j = 20105040
	Q = m.G0
	b = Q - 32
	m.G0 = b
	if uint32(d) < uint32(e) {
		goto p
	}
	if uint32(d) < uint32(d) {
		goto q
	}
	k = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(e) <= uint32(d) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	q = 0
	goto c
b:
	if p != 0 {
		d = p
		i = w
		goto f
	}
	goto s
k:
	P = 255
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if e != 0 {
		goto t
	}
	x = 20104552
	goto m
g:
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = J
	goto j
h:
	u = 8
	goto i
t:
	if uint32(d) < uint32(e) {
		goto o
	}
	p = d - e
	w = i + e
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	A = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	z = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if R != 3 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.T0[S].(func(*base.Module, int32))(m, y)
	a = m.M
u:
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	q = 1
	goto c
}
func Fn12271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, e, I, g, J, p, h, c, K, f, q, x, L, d, N, r int32
	var y, O, P, Q, R, z, i, S, j, T, k, U, b, A, s, t int32
	var V, B, l, u, W, C, X, D, Y, n int32
	var o, E, F, v, G, w int64
	H = m.G0
	e = H - 16
	m.G0 = e
	if l2&1 == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if J != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	p = int32(uint32(l2) >> 1)
	if p == 0 {
		B = p
		goto c
	}
	h = l1
	c = p
g:
	K = m.G0
	f = K - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	q = Fn12360(m, 2, f+8, 1, f+4)
	a = m.M
	if q == 0 {
		goto h
	}
	if q == 76 {
		goto i
	}
	x = q
j:
	*(*int32)(unsafe.Add(a, _consts[9])) = x
	d = -1
k:
	m.G0 = f + 16
	if d != -1 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, _consts[166]))
	if N == 20103312 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = 20103312
m:
	r = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(r)
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(r)
	O = *(*int32)(unsafe.Add(a, _consts[166]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if Q != 0 {
		z = h
		i = c
		goto d
	}
	A = e + 8
n:
	v = *(*int64)(unsafe.Add(a, uint32(A)))
	G = v & 4294967040
	s = base.I32_wrap_i64(int64(uint64(v) >> 32))
	t = base.I32_wrap_i64(v)
	if t&255 != 0 {
		l = t
		w = G
		u = s
		goto a
	}
	if s != 8 {
		l = t
		w = G
		u = s
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = V + 1
	n = 0
b:
	m.G0 = e + 16
	return n
a:
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = W + 1
	C = 255
	if l&C != C {
		goto o
	}
	n = 0
	goto b
c:
	l = 255
	w = 0
	u = B
	goto a
p:
	k = 20105040
	U = m.G0
	b = U - 32
	m.G0 = b
	if uint32(c) < uint32(d) {
		goto q
	}
	if uint32(c) < uint32(c) {
		goto r
	}
	o = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(d) <= uint32(c) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = Fn8682(m, l0, 20103024, l1, l2)
	a = m.M
	n = T
	goto b
f:
	S = m.G0
	j = S - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(j+15)
	Fn8594(m, 16780778, j, 20105024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if i == 0 {
		B = i
		goto c
	}
	h = z
	c = i
	goto g
l:
	R = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	if d != 0 {
		goto t
	}
	A = 20104552
	goto n
h:
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = L
	goto k
i:
	x = 8
	goto j
t:
	if uint32(c) < uint32(d) {
		goto p
	}
	z = h + d
	i = c - d
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	F = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	E = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if X != 3 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.T0[Y].(func(*base.Module, int32))(m, D)
	a = m.M
u:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(u)<<32 | w | base.I64_extend_i32_u(l)&255
	n = 1
	goto b
}
func Fn12285(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, q, r, j, s, d, h, F, t, k, G, u, H, e, b, I int32
	var v, g, J, i, w, K, f, l, x, y, L, z, A, n, o, N int32
	var O, P, Q, R, c, p, B, S, C, D, T, U, V int32
	if l2 == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l2
	j = E
g:
	if j == q {
		goto a
	}
	s = r + -1
	d = j
h:
	h = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if h <= -1 {
		goto i
	}
	e = d + 1
	b = h & 255
b:
	if 13 < uint32(b) {
		goto d
	}
	if int32(1)<<(uint(b)%32)&9728 == 0 {
		goto d
	}
	if e != q {
		d = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	I = base.B2i32(uint32(b) < 128)
	if I == 0 {
		goto j
	}
	g = 1
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(g) <= uint32(J-i) {
		goto f
	}
	w = 1
	K = m.G0
	f = K - 16
	m.G0 = f
	l = g + i
	if uint32(g) <= uint32(l) {
		goto k
	}
	x = 0
	Fn8633(m, x, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	t = F & 63
	k = h & 31
	if !(4294967263 < uint32(h)) {
		e = d + 2
		b = k<<6 | t
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	u = t<<6 | G&63
	if !(4294967280 <= uint32(h)) {
		e = d + 3
		b = u | k<<12
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	e = d + 4
	b = u<<6 | H&63 | k<<18&1835008
	goto b
j:
	if !(2048 <= uint32(b)) {
		g = 2
		goto e
	}
	if uint32(b) < 65536 {
		goto l
	}
	v = 4
m:
	g = v
	goto e
l:
	v = 3
	goto m
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = R + i
	if uint32(b) < 128 {
		goto n
	}
	p = b&63 | -128
	B = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(p)
	S = B | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(S)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + i
	if s != 0 {
		r = s
		j = e
		goto g
	}
	goto a
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = 8
	A = y << 1
	if uint32(l) < uint32(A) {
		goto p
	}
	n = l
q:
	if uint32(n) < uint32(z) {
		goto r
	}
	o = n
s:
	Fn12274(m, f+4, y, L, o, w, w)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if N != 1 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, O, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	n = A
	goto q
r:
	o = z
	goto s
t:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	m.G0 = f + 16
	goto f
n:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto c
o:
	C = int32(uint32(b) >> 12)
	D = B&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(p)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(D)
		T = C | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(T)
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(D)
	U = C&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(U)
	V = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(V)
	goto c
}
func Fn12438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[9])) = 28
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
	S = Fn12439(m, l0, l1, l2)
	a = m.M
	return S
j:
	*(*int32)(unsafe.Add(a, _consts[9])) = 52
	return -1
}
func Fn12466(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn12665(m, d, 0)
	a = m.M
	am = Fn12667(m, d, D, 1, 4294967295)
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
	Fn12665(m, e, 0)
	a = m.M
	an = Fn12667(m, e, j, F, 4294967295)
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
	Fn12665(m, f, 0)
	a = m.M
	ao = Fn12667(m, f, l, H, 4294967295)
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
	Fn12665(m, g, 0)
	a = m.M
	ap = Fn12667(m, g, h, K, 4294967295)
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
func Fn12519(m *base.Module, l0 int64, l1 int32) int32 {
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
				E = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[167]))))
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
func Fn12580(m *base.Module, l0 float64, l1 float64) float64 {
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
