//go:build !arm64 && !amd64

package p52

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p51"
	"unsafe"
)

func Fn384(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, k, l, d, e, f, g, x, y, z, A, B, C, n, D int32
	var o, h, p, i, q, r, j, E, c, s, t, F, G, H, I int32
	var J, K, L, u int64
	var v float64
	w = m.G0
	b = w - 80
	m.G0 = b
	Fn477(m, b+24, l2)
	a = m.M
	k = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x != k {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = K
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	r = k
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 80
	return
d:
	I = m.G1
	Fn167(m, I+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	H = m.G1
	Fn167(m, H+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	G = m.G1
	Fn167(m, G+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	j = m.G1
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 495508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 79
	s = m.G2
	u = 32
	t = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(s+28)<<(uint(u)%64) | base.I64_extend_i32_u(c+t)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(s+t)<<(uint(u)%64) | base.I64_extend_i32_u(c)
	F = m.G1
	Fn217(m, F+3518, c+16, j+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	L = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	switch l1 & 255 {
	default:
	case 1:
		goto h
	case 2:
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 64
	B = Fn474(m, b+8, b+24)
	a = m.M
	if B != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o = m.Env.PyUnicode_FromStringAndSize(m, n, D)
	a = m.M
	if o == 0 {
		goto f
	}
	if C == 0 {
		goto j
	}
	m.Env.Free(m, n)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
a:
	r = 0
	goto c
i:
	v = float64(1000)
	i = 255
	q = m.Env.PyFloat_FromDouble(m, base.F64_add(base.F64_div(base.F64_convert_i32_u(g), v), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(f&i), float64(3.6e+06)), base.F64_mul(base.F64_convert_i32_u(e&i), float64(60000))), base.F64_mul(base.F64_convert_i32_u(d&i), v))))
	a = m.M
	if q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	goto a
h:
	h = 255
	p = m.Env.PyFloat_FromDouble(m, base.F64_add(base.F64_div(base.F64_convert_i32_u(g), float64(1e+06)), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(f&h), float64(3600)), base.F64_mul(base.F64_convert_i32_u(e&h), float64(60))), base.F64_convert_i32_u(d&h))))
	a = m.M
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto a
}
func Fn439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, y, X, Y, j, z, A, B, Z, aa, ab, C, k, a2, l, a3 int32
	var a4, a5, ac, D, ad, ae, af, ag, E, a6, ah, ai, aj, ak, F, a7 int32
	var al, a8, am, a9, n, f, G, g, an, h, H, ao, ap, c, aq, ar int32
	var o, p, q, r, as, at, au, av, aw, I, ax, ay, J, az, aA, aB int32
	var aC, aD, s, aE, aF, aG, aH, aI, K, t, ba, u, bb, bc, bd, L int32
	var N, aJ, aK, aL, aM, O, be, aN, aO, P, Q, b, R, aP, v, aQ int32
	var aR, aS, aT, aU, d, e, aV, S, aW, w, aX, T, U, V, aY, aZ int32
	var bf, bg, bh, bi, W, a0, bj, bk, a1, bl, bm, bn, bo, x int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i&402653184 == 0 {
		a1 = l2
		goto d
	}
	if i&268435456 == 0 {
		goto h
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if y != 0 {
		goto i
	}
	aS = 0
j:
	aT = aS
	aU = 0
k:
	d = aT
	e = y - aU
a:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if uint32(aV) <= uint32(e) {
		a1 = d
		goto d
	}
	S = aV - e
	aW = 0
	switch int32(uint32(i)>>29) & 3 {
	default:
		w = aW
	case 1:
		goto l
	case 2:
		goto m
	}
e:
	aX = i & 2097151
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = aW
n:
	aY = 65535
	if uint32(w&aY) <= uint32(V&aY) {
		goto o
	}
	aZ = 1
	bf = *(*int32)(unsafe.Add(a, uint32(T)+16))
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, U, aX)
	a = m.M
	if bg != 0 {
		x = aZ
		goto b
	}
	V = V + aZ
	goto n
b:
	return x
d:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, bl, l1, a1)
	a = m.M
	x = bo
	goto b
i:
	P = 0
	Q = y
	b = l1
p:
	if b == l1+l2 {
		aT = P
		aU = Q
		goto k
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if R <= -1 {
		goto q
	}
	v = b + 1
f:
	aQ = v - b + P
	aR = Q + -1
	if aR != 0 {
		P = aQ
		Q = aR
		b = v
		goto p
	}
	aS = aQ
	goto j
h:
	if uint32(l2) < 16 {
		goto r
	}
	X = 0
	Y = 3
	j = (l1 + Y) & -4
	z = l1 - j
	A = l2 + z
	B = A & Y
	if l1 == j {
		ak = X
		goto s
	}
	Z = 0
	if 4294967292 < uint32(z) {
		ad = Z
		ae = Z
		goto t
	}
	aa = 0
	ab = aa
	C = aa
u:
	k = l1 + C
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = -65
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(k+1))))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(k+2))))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(k+3))))
	ac = ab + base.B2i32(l < a2) + base.B2i32(l < a3) + base.B2i32(l < a4) + base.B2i32(l < a5)
	D = C + 4
	if D != 0 {
		ab = ac
		C = D
		goto u
	}
	ad = ac
	ae = D
t:
	af = ad
	ag = z
	E = l1 + ae
v:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	ah = af + base.B2i32(-65 < a6)
	ai = 1
	aj = ag + ai
	if aj != 0 {
		af = ah
		ag = aj
		E = E + ai
		goto v
	}
	ak = ah
s:
	if B == 0 {
		n = X
		goto c
	}
	F = j + A&2147483644
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	al = base.B2i32(-65 < a7)
	if B == 1 {
		n = al
		goto c
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(F)+1)))
	am = al + base.B2i32(-65 < a8)
	if B == 2 {
		n = am
		goto c
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(F)+2)))
	n = am + base.B2i32(-65 < a9)
c:
	f = j
	G = n + ak
	g = int32(uint32(A) >> 2)
w:
	if g == 0 {
		aE = G
		goto x
	}
	an = 192
	if uint32(g) < uint32(an) {
		goto y
	}
	h = an
z:
	H = h & 3
	ao = h << 2
	ap = ao & 1008
	if ap != 0 {
		goto A
	}
	I = 0
B:
	ax = 16711935
	ay = int32(uint32((int32(uint32(I)>>8)&ax+I&ax)*65537)>>16) + G
	if H == 0 {
		f = f + ao
		G = ay
		g = g - h
		goto w
	}
	J = f + h&252<<2
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	aA = (int32(uint32(az^-1)>>7) | int32(uint32(az)>>6)) & 16843009
	if H == 1 {
		s = aA
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aC = (int32(uint32(aB^-1)>>7)|int32(uint32(aB)>>6))&16843009 + aA
	if H == 2 {
		s = aC
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(J)+8))
	s = (int32(uint32(aD^-1)>>7)|int32(uint32(aD)>>6))&16843009 + aC
g:
	aE = int32(uint32((int32(uint32(s)>>8)&459007+s&16711935)*65537)>>16) + ay
x:
	d = l2
	e = aE
	goto a
r:
	if l2 != 0 {
		goto C
	}
	d = l2
	e = 0
	goto a
y:
	h = g
	goto z
A:
	c = f
	aq = 0
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c+12)))
	o = -1
	p = 7
	q = 6
	r = 16843009
	as = *(*int32)(unsafe.Add(a, uint32(c+8)))
	at = *(*int32)(unsafe.Add(a, uint32(c+4)))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = (int32(uint32(ar^o)>>(uint(p)%32))|int32(uint32(ar)>>(uint(q)%32)))&r + ((int32(uint32(as^o)>>(uint(p)%32))|int32(uint32(as)>>(uint(q)%32)))&r + ((int32(uint32(at^o)>>(uint(p)%32))|int32(uint32(at)>>(uint(q)%32)))&r + ((int32(uint32(au^o)>>(uint(p)%32))|int32(uint32(au)>>(uint(q)%32)))&r + aq)))
	aw = c + 16
	if aw != f+ap {
		c = aw
		aq = av
		goto D
	}
	I = av
	goto B
C:
	aF = l2 & 3
	aG = 0
	if uint32(l2) < 4 {
		aJ = aG
		aK = aG
		goto E
	}
	aH = 0
	aI = aH
	K = aH
F:
	t = l1 + K
	ba = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	u = -65
	bb = int32(*(*int8)(unsafe.Add(a, uint32(t+1))))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	bd = int32(*(*int8)(unsafe.Add(a, uint32(t+3))))
	L = aI + base.B2i32(u < ba) + base.B2i32(u < bb) + base.B2i32(u < bc) + base.B2i32(u < bd)
	N = K + 4
	if l2&12 != N {
		aI = L
		K = N
		goto F
	}
	if aF == 0 {
		d = l2
		e = L
		goto a
	}
	aJ = L
	aK = N
E:
	aL = aJ
	aM = aF
	O = l1 + aK
G:
	be = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	aN = aL + base.B2i32(-65 < be)
	aO = aM + -1
	if aO != 0 {
		aL = aN
		aM = aO
		O = O + 1
		goto G
	}
	d = l2
	e = aN
	goto a
q:
	if !(4294967264 <= uint32(R)) {
		v = b + 2
		goto f
	}
	if 4294967279 < uint32(R) {
		goto H
	}
	aP = 3
I:
	v = b + aP
	goto f
H:
	aP = 4
	goto I
m:
	w = int32(uint32(S&65534) >> 1)
	goto e
l:
	w = S
	goto e
o:
	bh = *(*int32)(unsafe.Add(a, uint32(T)+12))
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, U, l1, d)
	a = m.M
	if bi != 0 {
		x = 1
		goto b
	}
	W = 0
J:
	if !(uint32(W&65535) < uint32((S-w)&65535)) {
		return 0
	}
	a0 = 1
	bj = *(*int32)(unsafe.Add(a, uint32(T)+16))
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, U, aX)
	a = m.M
	if bk != 0 {
		x = a0
		goto b
	}
	W = W + a0
	goto J
}
func Fn462(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var t, l, c, g, h, i, u, z, A, n, B, C, o, v, w, D int32
	var j, p, x, E, q, F, r, G, s, e, k, H, y, f int32
	var d, a int64
	if l2 == 0 {
		goto f
	}
	t = l2 + -7
	if uint32(l2) < uint32(t) {
		goto h
	}
	l = t
i:
	c = 0
j:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1+c))))
	h = base.I32_extend8_s(g)
	if h < 0 {
		goto k
	}
	if ((l1+3)&-4-l1-c)&3 != 0 {
		goto l
	}
	if uint32(l) <= uint32(c) {
		e = c
		goto g
	}
	i = c
m:
	u = l1 + i
	z = *(*int32)(unsafe.Add(b, uint32(u+4)))
	A = *(*int32)(unsafe.Add(b, uint32(u)))
	if (z|A)&-2139062144 != 0 {
		e = i
		goto g
	}
	n = i + 8
	if uint32(n) < uint32(l) {
		i = n
		goto m
	}
	e = n
g:
	if uint32(l2) <= uint32(e) {
		f = e
		goto b
	}
	k = e
n:
	H = int32(*(*int8)(unsafe.Add(b, uint32(l1+k))))
	if H < 0 {
		f = k
		goto b
	}
	y = k + 1
	if l2 != y {
		k = y
		goto n
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	return
h:
	l = 0
	goto i
b:
	if uint32(f) < uint32(l2) {
		c = f
		goto j
	}
	goto f
l:
	f = c + 1
	goto b
k:
	d = 1103806595072
	B = m.G1
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B+76402+g))))
	switch C + -2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
		a = d
	}
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = a | base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 1
	return
d:
	f = s + 1
	goto b
c:
	r = c + 2
	if uint32(l2) <= uint32(r) {
		a = 0
		goto a
	}
	G = int32(*(*int8)(unsafe.Add(b, uint32(l1+r))))
	if G <= -65 {
		s = r
		goto d
	}
	a = 2203318222848
	goto a
r:
	p = int32(*(*int8)(unsafe.Add(b, uint32(l1+w))))
	switch g + -240 {
	case 0:
		goto s
	default:
	case 4:
		goto t
	}
	if 2 < uint32((h+15)&255) {
		a = d
		goto a
	}
	if p < -64 {
		goto e
	}
	a = d
	goto a
u:
	j = int32(*(*int8)(unsafe.Add(b, uint32(l1+v))))
	switch g + -224 {
	case 0:
		goto v
	default:
	case 13:
		goto w
	}
	if uint32((h+31)&255) < 12 {
		goto x
	}
	if h&-2 != -18 {
		a = d
		goto a
	}
	if j < -64 {
		goto c
	}
	a = d
	goto a
y:
	D = int32(*(*int8)(unsafe.Add(b, uint32(l1+o))))
	if -65 < D {
		a = d
		goto a
	}
	s = o
	goto d
q:
	w = c + 1
	if uint32(w) < uint32(l2) {
		goto r
	}
	a = 0
	goto a
p:
	v = c + 1
	if uint32(v) < uint32(l2) {
		goto u
	}
	a = 0
	goto a
o:
	o = c + 1
	if uint32(o) < uint32(l2) {
		goto y
	}
	a = 0
	goto a
w:
	if -97 < j {
		a = d
		goto a
	}
	goto c
v:
	if j&-32 == -96 {
		goto c
	}
	a = d
	goto a
x:
	if j < -64 {
		goto c
	}
	a = d
	goto a
e:
	x = c + 2
	if uint32(x) < uint32(l2) {
		goto z
	}
	a = 0
	goto a
t:
	if -113 < p {
		a = d
		goto a
	}
	goto e
s:
	if uint32((p+112)&255) < 48 {
		goto e
	}
	a = d
	goto a
z:
	E = int32(*(*int8)(unsafe.Add(b, uint32(l1+x))))
	if !(E <= -65) {
		a = 2203318222848
		goto a
	}
	q = c + 3
	if uint32(l2) <= uint32(q) {
		a = 0
		goto a
	}
	F = int32(*(*int8)(unsafe.Add(b, uint32(l1+q))))
	if F < -64 {
		s = q
		goto d
	}
	a = 3302829850624
	goto a
}
func Fn490(m *base.Module, l0 int32) {
	a := m.M
	var B, C, j, k, l, h, n, D, E, i, o, F, b, G, H, p int32
	var q, c, I, J, r, s, d, K, L, t, u, e, N, O, v, w int32
	var f, P, Q, x, y, g, R, S, z, A int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if B < 1 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	m.Env.Free(m, C)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if k == 0 {
		goto i
	}
	l = k
	h = j
j:
	Fn422(m, h)
	a = m.M
	n = l + -1
	if n != 0 {
		l = n
		h = h + 36
		goto j
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if D == 0 {
		goto k
	}
	m.Env.Free(m, j)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto g
	}
	o = i << 3
	if o+i == -17 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, F-o+-8)
	a = m.M
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if b == 0 {
		goto a
	}
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[0])))
	if 0 < H {
		goto l
	}
	Fn224(m, b)
	a = m.M
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if c == 0 {
		goto b
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	if 0 < J {
		goto m
	}
	Fn224(m, c)
	a = m.M
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if d == 0 {
		goto c
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	if 0 < L {
		goto n
	}
	Fn224(m, d)
	a = m.M
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if e == 0 {
		goto d
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[0])))
	if 0 < O {
		goto o
	}
	Fn224(m, e)
	a = m.M
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if f == 0 {
		goto e
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	if 0 < Q {
		goto p
	}
	Fn224(m, f)
	a = m.M
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if g == 0 {
		goto f
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[0])))
	if 0 < S {
		goto q
	}
	Fn224(m, g)
	a = m.M
	return
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
n:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
o:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
p:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto e
f:
	return
q:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto f
}
func Fn528(m *base.Module, l0 int32, l1 int32) int32 {
	l := m.M
	var s, A, t, v, q, w, B, x, r int32
	var n, o, a, b, c, d, e, f, g, j, h, i, k, y, u, z int64
	var p int64
	s = 0
	if l0 == s {
		r = s
		goto a
	}
	A = *(*int32)(unsafe.Add(l, uint32(l0)+12))
	if A == 0 {
		r = s
		goto a
	}
	t = *(*int32)(unsafe.Add(l, uint32(l0)+4))
	n = *(*int64)(unsafe.Add(l, uint32(l0)+24))
	o = n ^ base.I64_extend_i32_u(l1)
	a = 56
	b = 65280
	c = 40
	d = 16711680
	e = 24
	f = 4278190080
	g = 8
	j = (o<<(uint(a)%64) | o&b<<(uint(c)%64) | (o&d<<(uint(e)%64) | o&f<<(uint(g)%64)) | (int64(uint64(n)>>(uint(g)%64))&f | int64(uint64(n)>>(uint(e)%64))&d | (int64(uint64(n)>>(uint(c)%64))&b | int64(uint64(n)>>(uint(a)%64))))) * -6364136223846793006
	h = j<<(uint(a)%64) | j&b<<(uint(c)%64) | (j&d<<(uint(e)%64) | j&f<<(uint(g)%64)) | (int64(uint64(j)>>(uint(g)%64))&f | int64(uint64(j)>>(uint(e)%64))&d | (int64(uint64(j)>>(uint(c)%64))&b | int64(uint64(j)>>(uint(a)%64)))) ^ o*3278503208170049880
	i = *(*int64)(unsafe.Add(l, uint32(l0)+16))
	k = (h<<(uint(a)%64) | h&b<<(uint(c)%64) | (h&d<<(uint(e)%64) | h&f<<(uint(g)%64)) | (int64(uint64(h)>>(uint(g)%64))&f | int64(uint64(h)>>(uint(e)%64))&d | (int64(uint64(h)>>(uint(c)%64))&b | int64(uint64(h)>>(uint(a)%64))))) * (i ^ -1)
	y = base.I64_rotl(k<<(uint(a)%64)|k&b<<(uint(c)%64)|(k&d<<(uint(e)%64)|k&f<<(uint(g)%64))|(int64(uint64(k)>>(uint(g)%64))&f|int64(uint64(k)>>(uint(e)%64))&d|(int64(uint64(k)>>(uint(c)%64))&b|int64(uint64(k)>>(uint(a)%64))))^h*(i<<(uint(a)%64)|i&b<<(uint(c)%64)|(i&d<<(uint(e)%64)|i&f<<(uint(g)%64))|(int64(uint64(i)>>(uint(g)%64))&f|int64(uint64(i)>>(uint(e)%64))&d|(int64(uint64(i)>>(uint(c)%64))&b|int64(uint64(i)>>(uint(a)%64))))), h)
	v = *(*int32)(unsafe.Add(l, uint32(l0)))
	q = t & base.I32_wrap_i64(y)
	w = 0
b:
	u = *(*int64)(unsafe.Add(l, uint32(v+q)))
	z = u ^ int64(uint64(y)>>25)&127*72340172838076673
	p = (z ^ -1) & (z + -72340172838076673) & -9187201950435737472
c:
	if p == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(l, uint32(v-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(p)))>>3)+q)&t<<2+-4)))
	if l1 != B {
		p = (p + -1) & p
		goto c
	}
	r = 1
a:
	return r
d:
	if u&(u<<1)&-9187201950435737472 != 0 {
		r = 0
		goto a
	}
	x = w + 8
	q = (q + x) & t
	w = x
	goto b
}
func Fn558(m *base.Module, l0 int32) {
	a := m.M
	var J, b, n, g, o, K, d, f, k, h, v, p, e, q, w, x int32
	var L, N, O, j, y, z, P, r, s, A, l, B, Q, i, R, C int32
	var S, D, E, F, G, t, u, T, c, H, U int32
	var I int64
	J = m.G0
	b = J - 16
	m.G0 = b
	n = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if uint32(g) < 5 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o < 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	d = o
	f = K
	k = base.I32_clz(o)
	h = g
h:
	v = 32 - k
	p = int32(1) << (uint(v) % 32)
	if uint32(p) < uint32(d) {
		goto i
	}
	if uint32(d) < 4 {
		goto j
	}
	if p == h {
		goto b
	}
	if 67108863 < uint32(d) {
		goto d
	}
	e = int32(32) << (uint(v) % 32)
	if 2147483640 < uint32(e) {
		goto d
	}
	if uint32(g) < 5 {
		goto k
	}
	if 134217727 < uint32(h) {
		goto d
	}
	q = h << 5
	if uint32(q) < 2147483641 {
		goto l
	}
d:
	w = m.G1
	Fn217(m, w+202154, 35, w+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	t = m.G1
	u = 8
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t + 492704
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + u
	H = m.G2
	I = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(H+28)<<(uint(I)%64) | base.I64_extend_i32_u(c+u)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(H+u)<<(uint(I)%64) | base.I64_extend_i32_u(c)
	U = m.G1
	Fn217(m, U+3518, c+16, t+523712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
m:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	F = d << 5
	if F == E {
		goto n
	}
	base.MemoryCopy(m, n, f, F)
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = d
	G = h << 5
	if 134217727 < uint32(h) {
		goto e
	}
	if 2147483641 <= uint32(G) {
		goto e
	}
	m.Env.Free(m, f)
	a = m.M
	goto b
i:
	D = m.G1
	Fn217(m, D+202760, 65, D+524004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	B = m.G1
	Q = m.G0
	i = Q - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 202154
	R = m.G2
	C = 8
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(R+C)<<32 | base.I64_extend_i32_u(i)
	S = m.G1
	Fn217(m, S+3861, i+C, B+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = g
	f = n
	k = base.I32_clz(g)
	h = 4
	goto h
j:
	if 5 <= uint32(g) {
		goto m
	}
	goto b
a:
	Fn2748(m, e, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
l:
	if 5 < uint32(k) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	z = 8
	P = m.Env.Posix_memalign(m, b+z, z, e)
	a = m.M
	if P != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == 0 {
		goto a
	}
	if uint32(q) < uint32(e) {
		goto p
	}
	s = e
q:
	if s == 0 {
		goto r
	}
	base.MemoryCopy(m, r, f, s)
r:
	m.Env.Free(m, f)
	a = m.M
	l = r
	goto c
k:
	if 5 < uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	x = 8
	L = m.Env.Posix_memalign(m, b+x, x, e)
	a = m.M
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = N
t:
	if j == 0 {
		goto a
	}
	y = d << 5
	if y == 0 {
		l = j
		goto c
	}
	base.MemoryCopy(m, j, f, y)
	l = j
	goto c
s:
	O = m.Env.Malloc(m, e)
	a = m.M
	j = O
	goto t
o:
	A = m.Env.Realloc(m, f, e)
	a = m.M
	if A == 0 {
		goto a
	}
	l = A
	goto c
p:
	s = q
	goto q
}
func Fn571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, n, w, x, y, o, z, A, g, B, C, D, E, F, G int32
	var H, h, p, I, q, c, J, K, i, e, f, L, r, j, N, O int32
	var P, Q, R, k, s, S, t, d, T, l, u, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al int64
	v = m.G0
	b = v - 112
	m.G0 = b
	switch l3 & 255 {
	default:
	case 1:
		goto c
	case 2:
		goto d
	}
	n = m.G1
	V = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	w = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 111
	if w != 2 {
		goto e
	}
	o = n + 501628
f:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = m.Env.PyObject_HasAttrWithError(m, l2, z)
	a = m.M
	switch A {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto i
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	if D == 2 {
		goto j
	}
	Fn187(m, b+111)
	a = m.M
j:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	if C != F {
		goto k
	}
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 112
	return
l:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(e == l1))
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	if f == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	r = m.Env.PyObject_IsInstance(m, l2, l1)
	a = m.M
	if -1 < r {
		goto n
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto o
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	if P == 2 {
		goto p
	}
	Fn187(m, b+111)
	a = m.M
p:
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	if O == R {
		goto l
	}
	k = b + 72
	s = 0
	S = m.G0
	t = 48
	d = S - t
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(s)
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(T)
	Fn3039(m, d+36, d+47)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = ah
	m.G0 = d + t
q:
	l = b + 72
	ai = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	u = 1
r:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f < 1073741824 {
		goto m
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(e == l1))
	goto a
e:
	x = m.G1
	y = Fn272(m, x+501624, b+12)
	a = m.M
	o = y
	goto f
b:
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	i = b + 32
	aa = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	goto a
i:
	Fn189(m, b+32)
	a = m.M
	goto b
k:
	h = b + 32
	p = 0
	I = m.G0
	q = 48
	c = I - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(p)
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(J)
	Fn3039(m, c+36, c+47)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = Z
	m.G0 = c + q
	goto b
g:
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(H)
	goto a
h:
	G = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(G)
	goto a
n:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(r == 1))
	u = 0
	goto r
o:
	Fn189(m, b+72)
	a = m.M
	goto q
}
func Fn583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, n, w, x, y, o, z, A, g, B, C, D, E, F, G int32
	var H, h, p, I, q, c, J, K, i, e, f, L, r, j, N, O int32
	var P, Q, R, k, s, S, t, d, T, l, u, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al int64
	v = m.G0
	b = v - 112
	m.G0 = b
	switch l3 & 255 {
	default:
	case 1:
		goto c
	case 2:
		goto d
	}
	n = m.G1
	V = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	w = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 111
	if w != 2 {
		goto e
	}
	o = n + 501548
f:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = m.Env.PyObject_HasAttrWithError(m, l2, z)
	a = m.M
	switch A {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto i
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	if D == 2 {
		goto j
	}
	Fn187(m, b+111)
	a = m.M
j:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	if C != F {
		goto k
	}
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 112
	return
l:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(e == l1))
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	if f == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	r = m.Env.PyObject_IsInstance(m, l2, l1)
	a = m.M
	if -1 < r {
		goto n
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto o
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	if P == 2 {
		goto p
	}
	Fn187(m, b+111)
	a = m.M
p:
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	if O == R {
		goto l
	}
	k = b + 72
	s = 0
	S = m.G0
	t = 48
	d = S - t
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(s)
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(T)
	Fn3039(m, d+36, d+47)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = ah
	m.G0 = d + t
q:
	l = b + 72
	ai = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	u = 1
r:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f < 1073741824 {
		goto m
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(e == l1))
	goto a
e:
	x = m.G1
	y = Fn272(m, x+501544, b+12)
	a = m.M
	o = y
	goto f
b:
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	i = b + 32
	aa = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	goto a
i:
	Fn189(m, b+32)
	a = m.M
	goto b
k:
	h = b + 32
	p = 0
	I = m.G0
	q = 48
	c = I - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(p)
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(J)
	Fn3039(m, c+36, c+47)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = Z
	m.G0 = c + q
	goto b
g:
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(H)
	goto a
h:
	G = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(G)
	goto a
n:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(r == 1))
	u = 0
	goto r
o:
	Fn189(m, b+72)
	a = m.M
	goto q
}
func Fn587(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, j, v, w, x, y, z, k, d, A, l, e, B, C, D int32
	var E, F, f, n, G, o, c, H, g, p, I, J, K, q, L, r int32
	var h, N, s, t, O, i int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	u = m.G0
	b = u - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 11
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j + 43813
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 42229
	v = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 127
	if v != 2 {
		goto b
	}
	w = m.G1
	k = w + 604616
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyObject_IsInstance(m, d, A)
	a = m.M
	if -1 < l {
		goto d
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto e
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	if D == 2 {
		goto f
	}
	Fn187(m, b+127)
	a = m.M
f:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	if C == F {
		goto g
	}
	f = b + 88
	n = 0
	G = m.G0
	o = 48
	c = G - o
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(n)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(H)
	Fn3039(m, c+36, c+47)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = S
	m.G0 = c + o
h:
	g = b + 88
	T = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
i:
	i = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 128
	return
j:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	i = 0
	goto a
l:
	X = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	goto i
b:
	x = m.G1
	Fn449(m, b+24, x+604612, b+68)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = z
	goto c
d:
	if l == 1 {
		goto m
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	i = p
	goto a
e:
	Fn189(m, b+88)
	a = m.M
	goto h
m:
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if J&32 != 0 {
		goto k
	}
	K = m.G14
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < q {
		goto n
	}
	L = m.G14
	*(*int32)(unsafe.Add(a, uint32(L))) = q + 1
n:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
o:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto j
	}
	N = m.G14
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O + 526564
	i = t
	goto a
}
func Fn707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var E, b, F, G, H, I, e, f, J, K, o, L, N, O, P, Q int32
	var R, S, T, c, U, i, p, q, V, d, j, r, s, W, t, u int32
	var k, l, X, Y, Z, aa, ab, n, ac, ad, ae, af, ag, g, h, v int32
	var w, x, y, z, A, B, C, D int32
	var ah, ai, aj, ak, al int64
	E = m.G0
	b = E - 80
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn545(m, b+8, F, G, l2, l4)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H != 1 {
		goto i
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn626(m, l0, b+48)
	a = m.M
a:
	m.G0 = b + 80
	return
j:
	D = m.G1
	Fn217(m, D+211340, 81, D+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I != 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = m.G15
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+194)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K&base.B2i32(J == o) != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l5)))
	if o == L {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = e
	O = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = f
	P = *(*int32)(unsafe.Add(a, uint32(l6)))
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn708(m, b+8, l7, Q, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S != -1 {
		goto f
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	if T == 1 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(U-i) {
		n = i
		goto g
	}
	p = 2
	q = 1
	V = m.G0
	d = V - 16
	m.G0 = d
	j = p + i
	if uint32(p) <= uint32(j) {
		goto k
	}
	r = 0
	Fn257(m, r, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	if f == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if e == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = N
	h = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = O
	if h == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if g == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ag)
	goto h
f:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 2
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = 8250
	*(*uint16)(unsafe.Add(a, uint32(ac+n))) = uint16(ad)
	Fn621(m, b+8, P+8, l3, c, l4)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae == -1 {
		goto l
	}
	goto f
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = ab
	goto g
k:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = 8
	u = s << 1
	if uint32(j) < uint32(u) {
		goto n
	}
	k = j
o:
	if uint32(k) < uint32(t) {
		goto p
	}
	l = k
q:
	Fn259(m, d+4, s, W, l, q, q)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X != 1 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, Y, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = u
	goto o
p:
	l = t
	goto q
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	m.G0 = d + 16
	goto m
}
func Fn735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var E, b, F, G, H, I, e, f, J, K, o, L, N, O, P, Q int32
	var R, S, T, c, U, i, p, q, V, d, j, r, s, W, t, u int32
	var k, l, X, Y, Z, aa, ab, n, ac, ad, ae, af, ag, g, h, v int32
	var w, x, y, z, A, B, C, D int32
	var ah, ai, aj, ak, al int64
	E = m.G0
	b = E - 80
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn545(m, b+8, F, G, l2, l4)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H != 1 {
		goto i
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn626(m, l0, b+48)
	a = m.M
a:
	m.G0 = b + 80
	return
j:
	D = m.G1
	Fn217(m, D+211340, 81, D+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I != 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = m.G15
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+194)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K&base.B2i32(J == o) != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l5)))
	if o == L {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = e
	O = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = f
	P = *(*int32)(unsafe.Add(a, uint32(l6)))
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn736(m, b+8, l7, Q, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S != -1 {
		goto f
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	if T == 1 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(U-i) {
		n = i
		goto g
	}
	p = 2
	q = 1
	V = m.G0
	d = V - 16
	m.G0 = d
	j = p + i
	if uint32(p) <= uint32(j) {
		goto k
	}
	r = 0
	Fn257(m, r, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	if f == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if e == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = N
	h = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = O
	if h == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if g == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ag)
	goto h
f:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 2
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = 8250
	*(*uint16)(unsafe.Add(a, uint32(ac+n))) = uint16(ad)
	Fn622(m, b+8, P+8, l3, c, l4)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae == -1 {
		goto l
	}
	goto f
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = ab
	goto g
k:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = 8
	u = s << 1
	if uint32(j) < uint32(u) {
		goto n
	}
	k = j
o:
	if uint32(k) < uint32(t) {
		goto p
	}
	l = k
q:
	Fn259(m, d+4, s, W, l, q, q)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X != 1 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, Y, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = u
	goto o
p:
	l = t
	goto q
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	m.G0 = d + 16
	goto m
}
func Fn796(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, A, f, B, C, D, E, g, F, G, H, h int32
	var I, c, k, l, J, i, K, d, n, o, L, j, N, e, p, q int32
	var O int32
	var P, Q, R, S, T, r, s, t, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad int64
	var u, v float64
	w = m.G0
	b = w - 96
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto b
	case 2:
		goto c
	}
	Fn478(m, b+40, l2)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if x != 0 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	y = Fn479(m, b, b+80)
	a = m.M
	if y != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	R = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = b + 96
	return
d:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
f:
	X = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = u
	goto a
g:
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = v
	goto a
h:
	j = m.G1
	N = m.G0
	e = N - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = j + 461977
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j + 495508
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 95
	p = m.G2
	t = 32
	q = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(p+28)<<(uint(t)%64) | base.I64_extend_i32_u(e+q)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(p+q)<<(uint(t)%64) | base.I64_extend_i32_u(e)
	O = m.G1
	Fn217(m, O+3518, e+16, j+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	i = m.G1
	K = m.G0
	d = K - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i + 495508
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 95
	n = m.G2
	s = 32
	o = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(n+28)<<(uint(s)%64) | base.I64_extend_i32_u(d+o)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(n+o)<<(uint(s)%64) | base.I64_extend_i32_u(d)
	L = m.G1
	Fn217(m, L+3518, d+16, i+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = m.G1
	I = m.G0
	c = I - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + 495508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	k = m.G2
	r = 32
	l = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(k+28)<<(uint(r)%64) | base.I64_extend_i32_u(c+l)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(k+l)<<(uint(r)%64) | base.I64_extend_i32_u(c)
	J = m.G1
	Fn217(m, J+3518, c+16, h+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn481(m, b, l2)
	a = m.M
	v = *(*float64)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E != 0 {
		goto g
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 80
	G = Fn809(m, b, v, g, g)
	a = m.M
	if G != 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	T = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
b:
	Fn480(m, b, l2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A != 0 {
		goto f
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 80
	C = Fn809(m, b, u, f, f)
	a = m.M
	if C != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	S = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bc, b, bd, p, al, be, bf, bg, am, bh, bi, an, ao, ap, bj, bk int32
	var aq, bl, ar, n, bm, c, q, as, i, at, bn, au, av, bo, r, s int32
	var aw, bp, bq, t, ax, br, bs, u, v, bt, ay, bu, w, az, bv, bw int32
	var bx, x, y, by, aA, bz, z, aB, bA, bB, A, bC, bD, bE, bF, bG int32
	var bH, d, B, aC, j, aD, bI, aE, aF, bJ, C, D, aG, bK, bL, E int32
	var aH, bM, bN, F, G, bO, aI, bP, H, aJ, bQ, bR, bS, I, J, bT int32
	var aK, bU, K, aL, bV, bW, L, g, N, aM, aN, aO, bX, bY, bZ, aP int32
	var o, b0, e, O, aQ, k, aR, b1, aS, aT, b2, P, Q, aU, b3, b4 int32
	var R, aV, b5, b6, S, T, b7, aW, b8, U, aX, b9, ca, cb, V, W int32
	var cc, aY, cd, X, aZ, ce, cf, Y, cg, ch, ci, cj, ck, cl, f, Z int32
	var a0, l, a1, cm, a2, a3, cn, aa, ab, a4, co, cp, ac, a5, cq, cr int32
	var ad, ae, cs, a6, ct, af, a7, cu, cv, cw, ag, ah, cx, a8, cy, ai int32
	var a9, cz, cA, aj, cB, cC, cD, cE, cF, h, ba, ak, cG, cH, cI, cJ int32
	var cK, bb int32
	var cL, cM, cN int64
	bc = m.G0
	b = bc - 48
	m.G0 = b
	bd = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	am = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, be, bd+476492, 1)
	a = m.M
	if p != 0 {
		goto h
	}
	ak = am
c:
	if ak != 0 {
		bb = 1
		goto i
	}
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cK = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, cH, cG+476493, 1)
	a = m.M
	bb = cK
i:
	m.G0 = b + 48
	return bb
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	if am != 0 {
		g = 1
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bh&128 == 0 {
		goto j
	}
	bi = m.G1
	an = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, ao, bi+209068, an)
	a = m.M
	if bk != 0 {
		g = an
		goto a
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bl + 521948
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	ar = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + ar
	n = b + 32
	bm = m.G0
	c = bm - ar
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	as = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if as&33554432 != 0 {
		goto k
	}
	if as&67108864 != 0 {
		goto l
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(i) < 10 {
		r = 3
		s = i
		goto m
	}
	at = 1
	bn = m.G1
	au = 100
	av = base.I32_div_u_s(i, au)
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn+489912+(i-av*au)&255<<(uint(at)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bo)
	r = at
	s = av
m:
	if i == 0 {
		goto n
	}
	if s == 0 {
		t = r
		goto o
	}
n:
	aw = r + -1
	bp = m.G1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+489912+s<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+11+aw))) = uint8(bq)
	t = aw
o:
	ax = 1
	br = Fn789(m, n, ax, ax, 0, c+11+t, t^3)
	a = m.M
	A = br
d:
	m.G0 = c + 16
	if A != 0 {
		g = aq
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bG = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, bD, bC+75299, 2)
	a = m.M
	g = bG
a:
	if p == 1 {
		ak = g
		goto c
	}
	N = al + 1
	aM = g
	aN = p + -1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	aO = 1
	if aM&aO != 0 {
		h = aO
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bX&128 == 0 {
		goto q
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bY)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cM
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bZ + 521948
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	aP = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + aP
	o = b + 32
	b0 = m.G0
	e = b0 - aP
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aQ&33554432 != 0 {
		goto r
	}
	if aQ&67108864 != 0 {
		goto s
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32(k) < 10 {
		P = 3
		Q = k
		goto t
	}
	aR = 1
	b1 = m.G1
	aS = 100
	aT = base.I32_div_u_s(k, aS)
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b1+489912+(k-aT*aS)&255<<(uint(aR)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(b2)
	P = aR
	Q = aT
t:
	if k == 0 {
		goto u
	}
	if Q == 0 {
		R = P
		goto v
	}
u:
	aU = P + -1
	b3 = m.G1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+489912+Q<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e+11+aU))) = uint8(b4)
	R = aU
v:
	aV = 1
	b5 = Fn789(m, o, aV, aV, 0, e+11+R, R^3)
	a = m.M
	Y = b5
e:
	m.G0 = e + 16
	if Y == 0 {
		goto w
	}
	h = 1
b:
	ba = aN + -1
	if ba != 0 {
		N = N + 1
		aM = h
		aN = ba
		goto p
	}
	ak = h
	goto c
j:
	bH = m.G0
	d = bH - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC&33554432 != 0 {
		goto x
	}
	if aC&67108864 != 0 {
		goto y
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if uint32(j) < 10 {
		C = 3
		D = j
		goto z
	}
	aD = 1
	bI = m.G1
	aE = 100
	aF = base.I32_div_u_s(j, aE)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bI+489912+(j-aF*aE)&255<<(uint(aD)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(bJ)
	C = aD
	D = aF
z:
	if j == 0 {
		goto A
	}
	if D == 0 {
		E = C
		goto B
	}
A:
	aG = C + -1
	bK = m.G1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+489912+D<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d+11+aG))) = uint8(bL)
	E = aG
B:
	aH = 1
	bM = Fn789(m, l1, aH, aH, 0, d+11+E, E^3)
	a = m.M
	L = bM
f:
	m.G0 = d + 16
	g = L
	goto a
l:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	x = 3
	y = bx
C:
	by = m.G1
	aA = 15
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by+86023+y&aA))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+x+-2))) = uint8(bz)
	z = x + -1
	aB = int32(uint32(y)>>4) & aA
	if aB != 0 {
		x = z
		y = aB
		goto C
	}
	bA = m.G1
	bB = Fn789(m, n, 1, bA+476457, 2, c+14+z+-1, 3-z)
	a = m.M
	A = bB
	goto d
k:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	u = 3
	v = bs
D:
	bt = m.G1
	ay = 15
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt+477204+v&ay))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+u+-2))) = uint8(bu)
	w = u + -1
	az = int32(uint32(v)>>4) & ay
	if az != 0 {
		u = w
		v = az
		goto D
	}
	bv = m.G1
	bw = Fn789(m, n, 1, bv+476457, 2, c+9+w+-1, 3-w)
	a = m.M
	A = bw
	goto d
y:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	I = 3
	J = bS
E:
	bT = m.G1
	aK = 15
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+86023+J&aK))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+I+-2))) = uint8(bU)
	K = I + -1
	aL = int32(uint32(J)>>4) & aK
	if aL != 0 {
		I = K
		J = aL
		goto E
	}
	bV = m.G1
	bW = Fn789(m, l1, 1, bV+476457, 2, d+14+K+-1, 3-K)
	a = m.M
	L = bW
	goto f
x:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	F = 3
	G = bN
F:
	bO = m.G1
	aI = 15
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO+477204+G&aI))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+F+-2))) = uint8(bP)
	H = F + -1
	aJ = int32(uint32(G)>>4) & aI
	if aJ != 0 {
		F = H
		G = aJ
		goto F
	}
	bQ = m.G1
	bR = Fn789(m, l1, 1, bQ+476457, 2, d+9+H+-1, 3-H)
	a = m.M
	L = bR
	goto f
w:
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, cC, cB+75299, 2)
	a = m.M
	h = cF
	goto b
q:
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, ch, cg+208740, 2)
	a = m.M
	if ck != 0 {
		h = 1
		goto b
	}
	cl = m.G0
	f = cl - 16
	m.G0 = f
	Z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a0&33554432 != 0 {
		goto G
	}
	if a0&67108864 != 0 {
		goto H
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32(l) < 10 {
		aa = 3
		ab = l
		goto I
	}
	a1 = 1
	cm = m.G1
	a2 = 100
	a3 = base.I32_div_u_s(l, a2)
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(cm+489912+(l-a3*a2)&255<<(uint(a1)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(cn)
	aa = a1
	ab = a3
I:
	if l == 0 {
		goto J
	}
	if ab == 0 {
		ac = aa
		goto K
	}
J:
	a4 = aa + -1
	co = m.G1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co+489912+ab<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f+11+a4))) = uint8(cp)
	ac = a4
K:
	a5 = 1
	cq = Fn789(m, l1, a5, a5, 0, f+11+ac, ac^3)
	a = m.M
	aj = cq
g:
	m.G0 = f + 16
	h = aj
	goto b
s:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	V = 3
	W = cb
L:
	cc = m.G1
	aY = 15
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc+86023+W&aY))))
	*(*uint8)(unsafe.Add(a, uint32(e+14+V+-2))) = uint8(cd)
	X = V + -1
	aZ = int32(uint32(W)>>4) & aY
	if aZ != 0 {
		V = X
		W = aZ
		goto L
	}
	ce = m.G1
	cf = Fn789(m, o, 1, ce+476457, 2, e+14+X+-1, 3-X)
	a = m.M
	Y = cf
	goto e
r:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	S = 3
	T = b6
M:
	b7 = m.G1
	aW = 15
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+477204+T&aW))))
	*(*uint8)(unsafe.Add(a, uint32(e+9+S+-2))) = uint8(b8)
	U = S + -1
	aX = int32(uint32(T)>>4) & aW
	if aX != 0 {
		S = U
		T = aX
		goto M
	}
	b9 = m.G1
	ca = Fn789(m, o, 1, b9+476457, 2, e+9+U+-1, 3-U)
	a = m.M
	Y = ca
	goto e
H:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ag = 3
	ah = cw
N:
	cx = m.G1
	a8 = 15
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx+86023+ah&a8))))
	*(*uint8)(unsafe.Add(a, uint32(f+14+ag+-2))) = uint8(cy)
	ai = ag + -1
	a9 = int32(uint32(ah)>>4) & a8
	if a9 != 0 {
		ag = ai
		ah = a9
		goto N
	}
	cz = m.G1
	cA = Fn789(m, l1, 1, cz+476457, 2, f+14+ai+-1, 3-ai)
	a = m.M
	aj = cA
	goto g
G:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ad = 3
	ae = cr
O:
	cs = m.G1
	a6 = 15
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs+477204+ae&a6))))
	*(*uint8)(unsafe.Add(a, uint32(f+9+ad+-2))) = uint8(ct)
	af = ad + -1
	a7 = int32(uint32(ae)>>4) & a6
	if a7 != 0 {
		ad = af
		ae = a7
		goto O
	}
	cu = m.G1
	cv = Fn789(m, l1, 1, cu+476457, 2, f+9+af+-1, 3-af)
	a = m.M
	aj = cv
	goto g
}
func Fn874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, p, c, h, q, r, s, t, u, v, w, i, b, x, e, j int32
	var y, k, l, n, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, o, S, T, U, V, W, f, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, d int32
	var as int64
	g = 0
	p = m.G0
	c = p - 32
	m.G0 = c
	h = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, h+63179, 13)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	u = m.G2
	v = Fn302(m, c+8, h+63192, 15, l0+12, u+83)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if w == g {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(v)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if x&128 != 0 {
		goto c
	}
	e = 1
	j = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	k = i & e
	if k != 0 {
		goto d
	}
	l = j + 75293
e:
	if k != 0 {
		goto f
	}
	n = 3
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, l, n)
	a = m.M
	if B != 0 {
		d = e
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+480022, 4)
	a = m.M
	if G != 0 {
		d = e
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, H+209496, 2)
	a = m.M
	if L != 0 {
		d = e
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = Fn786(m, N, O, P, Q)
	a = m.M
	if R != 0 {
		d = e
		goto a
	}
h:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ah&128 != 0 {
		goto i
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, ai+75474, 2)
	a = m.M
	d = am
	goto a
c:
	o = 1
	if i&o != 0 {
		goto j
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, S+75296, 3)
	a = m.M
	if W != 0 {
		d = o
		goto a
	}
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(f)
	as = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = as
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	Y = Fn840(m, c+16, X+480022, 4)
	a = m.M
	if Y != 0 {
		d = f
		goto a
	}
	Z = m.G1
	aa = Fn840(m, c+16, Z+209496, 2)
	a = m.M
	if aa != 0 {
		d = f
		goto a
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = Fn786(m, ac, ad, c+16, ab+521948)
	a = m.M
	if ae != 0 {
		d = f
		goto a
	}
	af = m.G1
	ag = Fn840(m, c+16, af+75299, 2)
	a = m.M
	if ag == 0 {
		goto h
	}
	d = 1
	goto a
d:
	l = j + 208740
	goto e
f:
	n = 2
	goto g
i:
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ao, an+208778, 1)
	a = m.M
	d = ar
	goto a
}
func Fn875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, p, c, h, q, r, s, t, u, v, w, i, b, x, e, j int32
	var y, k, l, n, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, o, S, T, U, V, W, f, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, d int32
	var as int64
	g = 0
	p = m.G0
	c = p - 32
	m.G0 = c
	h = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, h+64913, 19)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	u = m.G2
	v = Fn302(m, c+8, h+63192, 15, l0+12, u+83)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if w == g {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(v)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if x&128 != 0 {
		goto c
	}
	e = 1
	j = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	k = i & e
	if k != 0 {
		goto d
	}
	l = j + 75293
e:
	if k != 0 {
		goto f
	}
	n = 3
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, l, n)
	a = m.M
	if B != 0 {
		d = e
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+480022, 4)
	a = m.M
	if G != 0 {
		d = e
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, H+209496, 2)
	a = m.M
	if L != 0 {
		d = e
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = Fn786(m, N, O, P, Q)
	a = m.M
	if R != 0 {
		d = e
		goto a
	}
h:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ah&128 != 0 {
		goto i
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, ai+75474, 2)
	a = m.M
	d = am
	goto a
c:
	o = 1
	if i&o != 0 {
		goto j
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, S+75296, 3)
	a = m.M
	if W != 0 {
		d = o
		goto a
	}
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(f)
	as = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = as
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	Y = Fn840(m, c+16, X+480022, 4)
	a = m.M
	if Y != 0 {
		d = f
		goto a
	}
	Z = m.G1
	aa = Fn840(m, c+16, Z+209496, 2)
	a = m.M
	if aa != 0 {
		d = f
		goto a
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = Fn786(m, ac, ad, c+16, ab+521948)
	a = m.M
	if ae != 0 {
		d = f
		goto a
	}
	af = m.G1
	ag = Fn840(m, c+16, af+75299, 2)
	a = m.M
	if ag == 0 {
		goto h
	}
	d = 1
	goto a
d:
	l = j + 208740
	goto e
f:
	n = 2
	goto g
i:
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ao, an+208778, 1)
	a = m.M
	d = ar
	goto a
}
func Fn918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, i, f, t, g, j, u, v, w, k, x, y, l, z, A int32
	var B, C, n, D, E, F, G, H, I, J, K, c, e, o, p, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, d, q int32
	var h, ab, ac, ad, ae, af, r int32
	var ag, ah, ai, aj int64
	s = m.G0
	b = s - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	t = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	k = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, t+476492, j)
	a = m.M
	if f != 0 {
		if k != 0 {
			c = j
		} else {
			x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if x&128 == 0 {
				K = Fn858(m, g, l1)
				a = m.M
				c = K
			} else {
				y = m.G1
				l = 1
				z = *(*int32)(unsafe.Add(a, uint32(l1)))
				A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, y+209068, l)
				a = m.M
				if C != 0 {
					c = l
				} else {
					ag = *(*int64)(unsafe.Add(a, uint32(l1)))
					n = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(n)
					*(*int64)(unsafe.Add(a, uint32(b))) = ag
					D = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + 521948
					ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					E = Fn858(m, g, b+16)
					a = m.M
					if E != 0 {
						c = n
					} else {
						F = m.G1
						G = *(*int32)(unsafe.Add(a, uint32(b)+16))
						H = *(*int32)(unsafe.Add(a, uint32(b)+20))
						I = *(*int32)(unsafe.Add(a, uint32(H)+12))
						J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, F+75299, 2)
						a = m.M
						c = J
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 4
			o = f<<2 + -4
			p = c
			for {
				if p&1 == 0 {
					L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if L&128 == 0 {
						Q = m.G1
						R = *(*int32)(unsafe.Add(a, uint32(l1)))
						S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						T = *(*int32)(unsafe.Add(a, uint32(S)+12))
						U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, Q+208740, 2)
						a = m.M
						if U != 0 {
							d = 1
						} else {
							V = Fn858(m, e, l1)
							a = m.M
							d = V
						}
					} else {
						ai = *(*int64)(unsafe.Add(a, uint32(l1)))
						N = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(N)
						*(*int64)(unsafe.Add(a, uint32(b))) = ai
						O = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = O + 521948
						aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						P = Fn858(m, e, b+16)
						a = m.M
						if P == 0 {
							W = m.G1
							X = *(*int32)(unsafe.Add(a, uint32(b)+16))
							Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
							Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
							aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, W+75299, 2)
							a = m.M
							d = aa
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				q = o + -4
				if q != 0 {
					e = e + 4
					o = q
					p = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = k
	}
	if h != 0 {
		r = 1
	} else {
		ab = m.G1
		ac = *(*int32)(unsafe.Add(a, uint32(l1)))
		ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
		af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, ab+476493, 1)
		a = m.M
		r = af
	}
	m.G0 = b + 32
	return r
}
func Fn925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, v, e, w, x, y, j, k, z, A, f, g, B, C, l int32
	var D, E, F, G, n, H, I, J, K, L, N, O, P, c, o, p int32
	var h, q, r, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, d, s, i, af, ag, ah, ai, aj, t int32
	var ak, al, am, an int64
	u = m.G0
	b = u - 32
	m.G0 = b
	v = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+476492, 1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(k) < 2 {
		f = k
		g = e + 4
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(e)+4))
		A = *(*int32)(unsafe.Add(a, uint32(e)+8))
		f = z
		g = A
	}
	if f != 0 {
		if j != 0 {
			c = 1
		} else {
			B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if B&128 == 0 {
				P = Fn926(m, g, l1)
				a = m.M
				c = P
			} else {
				C = m.G1
				l = 1
				D = *(*int32)(unsafe.Add(a, uint32(l1)))
				E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				F = *(*int32)(unsafe.Add(a, uint32(E)+12))
				G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+209068, l)
				a = m.M
				if G != 0 {
					c = l
				} else {
					ak = *(*int64)(unsafe.Add(a, uint32(l1)))
					n = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(n)
					*(*int64)(unsafe.Add(a, uint32(b))) = ak
					H = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 521948
					al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					I = Fn926(m, g, b+16)
					a = m.M
					if I != 0 {
						c = n
					} else {
						J = m.G1
						K = *(*int32)(unsafe.Add(a, uint32(b)+16))
						L = *(*int32)(unsafe.Add(a, uint32(b)+20))
						N = *(*int32)(unsafe.Add(a, uint32(L)+12))
						O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+75299, 2)
						a = m.M
						c = O
					}
				}
			}
		}
		if f == 1 {
			i = c
		} else {
			o = 24
			p = c
			h = g + o
			q = f*o + -24
			for {
				r = 1
				if p&r != 0 {
					d = r
				} else {
					Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if Q&128 == 0 {
						U = m.G1
						V = *(*int32)(unsafe.Add(a, uint32(l1)))
						W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						X = *(*int32)(unsafe.Add(a, uint32(W)+12))
						Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, U+208740, 2)
						a = m.M
						if Y != 0 {
							d = 1
						} else {
							Z = Fn926(m, h, l1)
							a = m.M
							d = Z
						}
					} else {
						am = *(*int64)(unsafe.Add(a, uint32(l1)))
						R = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(R)
						*(*int64)(unsafe.Add(a, uint32(b))) = am
						S = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = S + 521948
						an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						T = Fn926(m, h, b+16)
						a = m.M
						if T == 0 {
							aa = m.G1
							ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
							ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
							ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
							ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+75299, 2)
							a = m.M
							d = ae
						} else {
							d = 1
						}
					}
				}
				s = q + -24
				if s != 0 {
					p = d
					h = h + 24
					q = s
					continue
				}
				break
				break
			}
			i = d
		}
	} else {
		i = j
	}
	if i != 0 {
		t = 1
	} else {
		af = m.G1
		ag = *(*int32)(unsafe.Add(a, uint32(l1)))
		ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
		aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, af+476493, 1)
		a = m.M
		t = aj
	}
	m.G0 = b + 32
	return t
}
func Fn928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, i, f, g, v, j, w, x, y, k, z, A, l, n, o int32
	var B, C, p, D, E, F, G, H, I, J, K, c, e, q, r, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, d, s int32
	var h, ab, ac, ad, ae, af, t int32
	var ag, ah, ai int64
	u = m.G0
	b = u - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(i+8)))
	g = *(*int32)(unsafe.Add(a, uint32(i+4)))
	v = m.G1
	j = 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+476492, j)
	a = m.M
	if f != 0 {
		if k != 0 {
			c = j
		} else {
			z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if z&128 == 0 {
				K = Fn929(m, g, l1)
				a = m.M
				c = K
			} else {
				A = m.G1
				l = 1
				n = *(*int32)(unsafe.Add(a, uint32(l1)))
				o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				B = *(*int32)(unsafe.Add(a, uint32(o)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, n, A+209068, l)
				a = m.M
				if C != 0 {
					c = l
				} else {
					p = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(p)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
					*(*int32)(unsafe.Add(a, uint32(b))) = n
					D = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + 521948
					ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					E = Fn929(m, g, b+16)
					a = m.M
					if E != 0 {
						c = p
					} else {
						F = m.G1
						G = *(*int32)(unsafe.Add(a, uint32(b)+16))
						H = *(*int32)(unsafe.Add(a, uint32(b)+20))
						I = *(*int32)(unsafe.Add(a, uint32(H)+12))
						J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, F+75299, 2)
						a = m.M
						c = J
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 16
			q = f<<4 + -16
			r = c
			for {
				if r&1 == 0 {
					L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if L&128 == 0 {
						Q = m.G1
						R = *(*int32)(unsafe.Add(a, uint32(l1)))
						S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						T = *(*int32)(unsafe.Add(a, uint32(S)+12))
						U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, Q+208740, 2)
						a = m.M
						if U != 0 {
							d = 1
						} else {
							V = Fn929(m, e, l1)
							a = m.M
							d = V
						}
					} else {
						ah = *(*int64)(unsafe.Add(a, uint32(l1)))
						N = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(N)
						*(*int64)(unsafe.Add(a, uint32(b))) = ah
						O = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = O + 521948
						ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						P = Fn929(m, e, b+16)
						a = m.M
						if P == 0 {
							W = m.G1
							X = *(*int32)(unsafe.Add(a, uint32(b)+16))
							Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
							Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
							aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, W+75299, 2)
							a = m.M
							d = aa
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				s = q + -16
				if s != 0 {
					e = e + 16
					q = s
					r = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = k
	}
	if h != 0 {
		t = 1
	} else {
		ab = m.G1
		ac = *(*int32)(unsafe.Add(a, uint32(l1)))
		ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
		af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, ab+476493, 1)
		a = m.M
		t = af
	}
	m.G0 = b + 32
	return t
}
func Fn935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, f, u, g, i, v, w, x, j, y, z, k, l, n, A int32
	var B, o, C, D, E, F, G, H, I, J, c, e, p, q, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, d, r, h int32
	var aa, ab, ac, ad, ae, s int32
	var af, ag, ah int64
	t = m.G0
	b = t - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+476492, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if y&128 == 0 {
				J = Fn937(m, g, l1)
				a = m.M
				c = J
			} else {
				z = m.G1
				k = 1
				l = *(*int32)(unsafe.Add(a, uint32(l1)))
				n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				A = *(*int32)(unsafe.Add(a, uint32(n)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l, z+209068, k)
				a = m.M
				if B != 0 {
					c = k
				} else {
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					C = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 521948
					af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					D = Fn937(m, g, b+16)
					a = m.M
					if D != 0 {
						c = o
					} else {
						E = m.G1
						F = *(*int32)(unsafe.Add(a, uint32(b)+16))
						G = *(*int32)(unsafe.Add(a, uint32(b)+20))
						H = *(*int32)(unsafe.Add(a, uint32(G)+12))
						I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+75299, 2)
						a = m.M
						c = I
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 4
			p = f<<2 + -4
			q = c
			for {
				if q&1 == 0 {
					K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if K&128 == 0 {
						P = m.G1
						Q = *(*int32)(unsafe.Add(a, uint32(l1)))
						R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						S = *(*int32)(unsafe.Add(a, uint32(R)+12))
						T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, P+208740, 2)
						a = m.M
						if T != 0 {
							d = 1
						} else {
							U = Fn937(m, e, l1)
							a = m.M
							d = U
						}
					} else {
						ag = *(*int64)(unsafe.Add(a, uint32(l1)))
						L = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(L)
						*(*int64)(unsafe.Add(a, uint32(b))) = ag
						N = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = N + 521948
						ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						O = Fn937(m, e, b+16)
						a = m.M
						if O == 0 {
							V = m.G1
							W = *(*int32)(unsafe.Add(a, uint32(b)+16))
							X = *(*int32)(unsafe.Add(a, uint32(b)+20))
							Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
							Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, W, V+75299, 2)
							a = m.M
							d = Z
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				r = p + -4
				if r != 0 {
					e = e + 4
					p = r
					q = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		s = 1
	} else {
		aa = m.G1
		ab = *(*int32)(unsafe.Add(a, uint32(l1)))
		ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
		ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+476493, 1)
		a = m.M
		s = ae
	}
	m.G0 = b + 32
	return s
}
func Fn970(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, o, I, J, i, c, f, K, L, N, p, q, r, O, s int32
	var P, Q, j, d, g, R, S, T, t, k, u, v, h, w, U, V int32
	var l, x, e, y, z, W, X, A, Y, B, Z, aa, ab, n, C, D int32
	var E, F, ac, G, ad int32
	H = m.G0
	b = H - 48
	m.G0 = b
	o = m.G1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[8]))))
	if I != 3 {
		goto e
	}
	p = o + 509260
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == r {
		goto b
	}
	O = m.Env.PyType_IsSubtype(m, q, r)
	a = m.M
	if O != 0 {
		goto b
	}
	s = m.G1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[8]))))
	if P != 3 {
		goto g
	}
	t = s + 509260
h:
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < v {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
j:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(w)
	U = 254
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(U)
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V + 526564
c:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < C {
		goto a
	}
	D = C
l:
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	if E == 0 {
		goto d
	}
a:
	m.G0 = b + 48
	return
d:
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	goto a
k:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	G = 16
	ad = m.G1
	Fn225(m, b+G, ad+41670, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	F = 16
	ac = m.G1
	Fn225(m, b+F, ac+41670, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = m.G0
	i = 16
	c = J - i
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f + 510024
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f + 68004
	K = m.G2
	Fn196(m, b+8, f+509220, K+24, f+41670, i, c+4)
	a = m.M
	m.G0 = c + i
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L != 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = N
	goto f
b:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < l {
		e = l
		goto o
	}
	x = l + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	e = x
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if z != 4 {
		A = z
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(y)+16))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	A = X
p:
	if A&255 == 1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	Y = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Y)
	if 1073741823 < e {
		goto a
	}
	B = e + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	if B != 0 {
		goto a
	}
	goto d
g:
	Q = m.G0
	j = 16
	d = Q - j
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g + 510024
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g + 68004
	R = m.G2
	Fn196(m, b+8, g+509220, R+24, g+41670, j, d+4)
	a = m.M
	m.G0 = d + j
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S != 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = T
	goto h
q:
	Z = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Z)
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[0])))
	if !(0 < ab) {
		Fn224(m, l1)
		a = m.M
		goto c
	}
	if 1073741823 < e {
		goto a
	}
	n = e + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	if n != 0 {
		D = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	goto c
}
func Fn1052(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, b, e, q, r, s, f, t, u, v, w, d, x, g, c int32
	var h, y, z, A, B, C, D, E, F, G, i, H, j, k, I, J int32
	var K, l, n int32
	var L, N, O, P, Q, R, S, T, U, V, W, X int64
	o = l2
	p = m.G0
	b = p - 96
	m.G0 = b
	e = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = L
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 95
	if q != 2 {
		goto d
	}
	f = e + 501260
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn963(m, b, t, u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v != 1 {
		goto f
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
a:
	m.G0 = b + 96
	return
d:
	r = m.G1
	s = Fn272(m, r+501256, b+80)
	a = m.M
	f = s
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d == 0 {
		x = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(o)
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = m.Env.PyUnicode_AsUTF8AndSize(m, d, b)
	a = m.M
	if c == g {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	switch h + -4 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 7:
		goto j
	case 12:
		goto k
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	I = m.G2
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(I+132)<<32 | base.I64_extend_i32_u(b+80)
	J = m.G1
	Fn975(m, l0+8, J+3295, b)
	a = m.M
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto a
	}
l:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
g:
	Fn239(m, b+48)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+48))
	V = *(*int64)(unsafe.Add(a, uint32(b)+64))
	W = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(G)
	i = b + 52
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H
	X = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = X
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	goto l
k:
	T = *(*int64)(unsafe.Add(a, uint32(c)))
	U = *(*int64)(unsafe.Add(a, uint32(c+8)))
	if T^7813311241521165162|(U^7308901764268520293) != 0 {
		goto b
	}
	E = 768
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(E)
	goto c
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C != 1852797802 {
		goto b
	}
	D = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(D)
	goto c
j:
	R = *(*int64)(unsafe.Add(a, uint32(c)))
	S = *(*int64)(unsafe.Add(a, uint32(c+3)))
	if R^7939128657584090741|(S^7308901764268520293) != 0 {
		goto b
	}
	B = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(B)
	goto c
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if y^1635216481|(z^29561) != 0 {
		goto b
	}
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(A)
	goto c
}
func Fn1069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, f, t, u, v, i, w, x, y, c, z, j, k, A, B int32
	var C, l, n, D, E, g, o, p, e, h, F, q, G, d, H int32
	var I, J, K, L, N, O, P, Q, R, S, r, T, U, V int64
	s = m.G0
	b = s - 96
	m.G0 = b
	f = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = I
	t = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 95
	if t != 2 {
		goto c
	}
	i = f + 507484
d:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn962(m, b+16, w, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if y != 1 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 96
	return
c:
	u = m.G1
	v = Fn272(m, u+507480, b+80)
	a = m.M
	i = v
	goto d
f:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Fn850(m, b+16, b+80, l2, l3)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if z == 0 {
		goto h
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	h = 8
	Fn1055(m, b+h, e+h)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	F = m.G2
	r = base.I64_extend_i32_u(F+h) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+56)
	q = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(q+515092)
	Fn214(m, b+80, q+30594, b+16)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = T
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	d = m.Env.Malloc(m, int32(112))
	a = m.M
	if d == 0 {
		goto f
	}
	H = 20
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	U = *(*int64)(unsafe.Add(a, uint32(b)+65))
	*(*int64)(unsafe.Add(a, uint32(d)+9)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		e = g
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		e = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = g
	goto b
g:
	A = m.G1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[13]))))
	if B == 3 {
		goto j
	}
	Fn406(m)
	a = m.M
j:
	C = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14])))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n <= -1 {
		goto i
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	e = E
	goto b
}
func Fn1070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, f, t, u, v, i, w, x, y, c, z, j, k, A, B int32
	var C, l, n, D, E, g, o, p, e, h, F, q, G, d, H int32
	var I, J, K, L, N, O, P, Q, R, S, r, T, U, V int64
	s = m.G0
	b = s - 96
	m.G0 = b
	f = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = I
	t = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 95
	if t != 2 {
		goto c
	}
	i = f + 509208
d:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn962(m, b+16, w, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if y != 1 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 96
	return
c:
	u = m.G1
	v = Fn272(m, u+509204, b+80)
	a = m.M
	i = v
	goto d
f:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Fn850(m, b+16, b+80, l2, l3)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if z == 0 {
		goto h
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	h = 8
	Fn1055(m, b+h, e+h)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	F = m.G2
	r = base.I64_extend_i32_u(F+h) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+56)
	q = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(q+515164)
	Fn214(m, b+80, q+30594, b+16)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = T
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	d = m.Env.Malloc(m, int32(112))
	a = m.M
	if d == 0 {
		goto f
	}
	H = 21
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	U = *(*int64)(unsafe.Add(a, uint32(b)+65))
	*(*int64)(unsafe.Add(a, uint32(d)+9)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		e = g
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		e = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = g
	goto b
g:
	A = m.G1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[13]))))
	if B == 3 {
		goto j
	}
	Fn406(m)
	a = m.M
j:
	C = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14])))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n <= -1 {
		goto i
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	e = E
	goto b
}
func Fn1071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, f, s, t, u, h, v, w, x, c, y, i, j, z, A int32
	var B, k, l, C, D, g, n, o, d, E, F, G, p, q, H, I int32
	var e, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W int64
	r = m.G0
	b = r - 64
	m.G0 = b
	f = m.G1
	K = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = K
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if s != 2 {
		goto c
	}
	h = f + 508148
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn962(m, b+8, v, w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 1 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 64
	return
c:
	t = m.G1
	u = Fn272(m, t+508144, b+48)
	a = m.M
	h = u
	goto d
f:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	Fn850(m, b+8, b+48, l2, l3)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y == 0 {
		goto h
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	Fn1104(m, b+8, l1)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == 0 {
		goto i
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = W
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + -1
	if q != p {
		goto a
	}
	Fn489(m, b+48)
	a = m.M
	goto a
j:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		d = g
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		d = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = g
	goto b
g:
	z = m.G1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[13]))))
	if A == 3 {
		goto k
	}
	Fn406(m)
	a = m.M
k:
	B = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l + 1
	if l <= -1 {
		goto j
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14])))
	d = D
	goto b
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = m.Env.Malloc(m, int32(112))
	a = m.M
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	J = 22
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn1123(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aV, b, e, c, aA, aB, aj, aC, aD, aE, av, aF, ak, aG, aH, aw int32
	var aW, aX, aY, aI, aJ, aZ, a0 int32
	var a1, aK, a2, a3, ax, aL, aM, a4, a5, a6, a7, al, am, ae, af, u int64
	var v, w, x, y, z, A, ag, ah, n, a8, a9, ba, f, B, C, D int64
	var E, F, G, H, bb, bc, g, o, bd, aN, be, h, I, J, K, L int64
	var N, O, P, aO, bf, i, p, aP, aQ, bg, j, Q, R, S, T, U int64
	var V, W, bh, k, q, aR, t, ai, an, ao, ap, aq, ar, as, at, r int64
	var l, X, Y, Z, aa, ab, ac, ad, d, s, ay, az, aS, aT, au, aU int64
	_ = a0
	aV = m.G0
	b = aV - 32
	m.G0 = b
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	e = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	c = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	ax = (aK + base.I64_extend_i32_u(c)) * 6364136223846793005
	if 8 < uint32(c) {
		goto e
	}
	if 1 < uint32(c) {
		goto f
	}
	aL = 0
	if c != 1 {
		al = aL
		am = aL
		goto a
	}
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	al = aM
	am = aM
a:
	ae = *(*int64)(unsafe.Add(a, uint32(b)))
	af = ae ^ al
	u = 56
	v = 65280
	w = 40
	x = 16711680
	y = 24
	z = 4278190080
	A = 8
	ag = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ah = ag ^ am
	n = (af<<(uint(u)%64) | af&v<<(uint(w)%64) | (af&x<<(uint(y)%64) | af&z<<(uint(A)%64)) | (int64(uint64(ae)>>(uint(A)%64))&z | int64(uint64(ae)>>(uint(y)%64))&x | (int64(uint64(ae)>>(uint(w)%64))&v | int64(uint64(ae)>>(uint(u)%64))))) * (ah ^ -1)
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	t = base.I64_rotl(n<<(uint(u)%64)|n&v<<(uint(w)%64)|(n&x<<(uint(y)%64)|n&z<<(uint(A)%64))|(int64(uint64(n)>>(uint(A)%64))&z|int64(uint64(n)>>(uint(y)%64))&x|(int64(uint64(n)>>(uint(w)%64))&v|int64(uint64(n)>>(uint(u)%64))))^(a8+ax)^(ah<<(uint(u)%64)|ah&v<<(uint(w)%64)|(ah&x<<(uint(y)%64)|ah&z<<(uint(A)%64))|(int64(uint64(ag)>>(uint(A)%64))&z|int64(uint64(ag)>>(uint(y)%64))&x|(int64(uint64(ag)>>(uint(w)%64))&v|int64(uint64(ag)>>(uint(u)%64)))))*af, int64(23))
c:
	ai = t ^ 255
	an = 56
	ao = 65280
	ap = 40
	aq = 16711680
	ar = 24
	as = 4278190080
	at = 8
	r = (ai<<(uint(an)%64) | ai&ao<<(uint(ap)%64) | (ai&aq<<(uint(ar)%64) | ai&as<<(uint(at)%64)) | (int64(uint64(t)>>(uint(at)%64))&as | int64(uint64(t)>>(uint(ar)%64))&aq | (int64(uint64(t)>>(uint(ap)%64))&ao | int64(uint64(t)>>(uint(an)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r<<(uint(an)%64) | r&ao<<(uint(ap)%64) | (r&aq<<(uint(ar)%64) | r&as<<(uint(at)%64)) | (int64(uint64(r)>>(uint(at)%64))&as | int64(uint64(r)>>(uint(ar)%64))&aq | (int64(uint64(r)>>(uint(ap)%64))&ao | int64(uint64(r)>>(uint(an)%64)))) ^ ai*3278503208170049880
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	X = 56
	Y = 65280
	Z = 40
	aa = 16711680
	ab = 24
	ac = 4278190080
	ad = 8
	d = *(*int64)(unsafe.Add(a, uint32(b)+16))
	s = (d<<(uint(X)%64) | d&Y<<(uint(Z)%64) | (d&aa<<(uint(ab)%64) | d&ac<<(uint(ad)%64)) | (int64(uint64(d)>>(uint(ad)%64))&ac | int64(uint64(d)>>(uint(ab)%64))&aa | (int64(uint64(d)>>(uint(Z)%64))&Y | int64(uint64(d)>>(uint(X)%64))))) * (l ^ -1)
	ay = base.I64_rotl((l<<(uint(X)%64)|l&Y<<(uint(Z)%64)|(l&aa<<(uint(ab)%64)|l&ac<<(uint(ad)%64))|(int64(uint64(l)>>(uint(ad)%64))&ac|int64(uint64(l)>>(uint(ab)%64))&aa|(int64(uint64(l)>>(uint(Z)%64))&Y|int64(uint64(l)>>(uint(X)%64)))))*d^(s<<(uint(X)%64)|s&Y<<(uint(Z)%64)|(s&aa<<(uint(ab)%64)|s&ac<<(uint(ad)%64))|(int64(uint64(s)>>(uint(ad)%64))&ac|int64(uint64(s)>>(uint(ab)%64))&aa|(int64(uint64(s)>>(uint(Z)%64))&Y|int64(uint64(s)>>(uint(X)%64))))), d)
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = av & base.I32_wrap_i64(ay)
	aG = 0
g:
	az = *(*int64)(unsafe.Add(a, uint32(aF+ak)))
	aS = az ^ int64(uint64(ay)>>25)&127*72340172838076673
	aT = (aS ^ -1) & (aS + -72340172838076673) & -9187201950435737472
	if aT == 0 {
		goto h
	}
	au = aT
i:
	aH = aF + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(au)))>>3)+ak)&av)*12
	aw = *(*int32)(unsafe.Add(a, uint32(aH+-12)))
	if aw == l2 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aw+16)))
	if aW != c {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	aY = m.Env.Memcmp(m, aX, e, c)
	a = m.M
	if aY == 0 {
		goto d
	}
j:
	aU = (au + -1) & au
	if aU != 0 {
		au = aU
		goto i
	}
h:
	if az&(az<<1)&-9187201950435737472 != 0 {
		goto k
	}
	aI = aG + 8
	ak = (ak + aI) & av
	aG = aI
	goto g
e:
	if 16 < uint32(c) {
		goto l
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)))
	ba = *(*int64)(unsafe.Add(a, uint32(e)))
	f = a9 ^ ba
	B = 56
	C = 65280
	D = 40
	E = 16711680
	F = 24
	G = 4278190080
	H = 8
	bb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(e+c+-8)))
	g = bb ^ bc
	o = (f<<(uint(B)%64) | f&C<<(uint(D)%64) | (f&E<<(uint(F)%64) | f&G<<(uint(H)%64)) | (int64(uint64(f)>>(uint(H)%64))&G | int64(uint64(f)>>(uint(F)%64))&E | (int64(uint64(f)>>(uint(D)%64))&C | int64(uint64(f)>>(uint(B)%64))))) * (g ^ -1)
	bd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	t = base.I64_rotl(o<<(uint(B)%64)|o&C<<(uint(D)%64)|(o&E<<(uint(F)%64)|o&G<<(uint(H)%64))|(int64(uint64(o)>>(uint(H)%64))&G|int64(uint64(o)>>(uint(F)%64))&E|(int64(uint64(o)>>(uint(D)%64))&C|int64(uint64(o)>>(uint(B)%64))))^(bd+ax)^(g<<(uint(B)%64)|g&C<<(uint(D)%64)|(g&E<<(uint(F)%64)|g&G<<(uint(H)%64))|(int64(uint64(g)>>(uint(H)%64))&G|int64(uint64(g)>>(uint(F)%64))&E|(int64(uint64(g)>>(uint(D)%64))&C|int64(uint64(g)>>(uint(B)%64)))))*f, int64(23))
	goto c
f:
	aA = e + c
	if !(3 < uint32(c)) {
		a4 = int64(*(*uint8)(unsafe.Add(a, uint32(aA+-1))))
		a5 = int64(*(*uint16)(unsafe.Add(a, uint32(e))))
		al = a5
		am = a4
		goto a
	}
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(aA+-4))))
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	al = a7
	am = a6
	goto a
l:
	aN = *(*int64)(unsafe.Add(a, uint32(b)))
	aB = e + c + -16
	be = *(*int64)(unsafe.Add(a, uint32(aB)))
	h = aN ^ be
	I = 56
	J = 65280
	K = 40
	L = 16711680
	N = 24
	O = 4278190080
	P = 8
	aO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	i = aO ^ bf
	p = (h<<(uint(I)%64) | h&J<<(uint(K)%64) | (h&L<<(uint(N)%64) | h&O<<(uint(P)%64)) | (int64(uint64(h)>>(uint(P)%64))&O | int64(uint64(h)>>(uint(N)%64))&L | (int64(uint64(h)>>(uint(K)%64))&J | int64(uint64(h)>>(uint(I)%64))))) * (i ^ -1)
	aP = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aj = e
	aC = c
	aQ = base.I64_rotl(p<<(uint(I)%64)|p&J<<(uint(K)%64)|(p&L<<(uint(N)%64)|p&O<<(uint(P)%64))|(int64(uint64(p)>>(uint(P)%64))&O|int64(uint64(p)>>(uint(N)%64))&L|(int64(uint64(p)>>(uint(K)%64))&J|int64(uint64(p)>>(uint(I)%64))))^(aP+ax)^(i<<(uint(I)%64)|i&J<<(uint(K)%64)|(i&L<<(uint(N)%64)|i&O<<(uint(P)%64))|(int64(uint64(i)>>(uint(P)%64))&O|int64(uint64(i)>>(uint(N)%64))&L|(int64(uint64(i)>>(uint(K)%64))&J|int64(uint64(i)>>(uint(I)%64)))))*h, int64(23))
m:
	bg = *(*int64)(unsafe.Add(a, uint32(aj)))
	j = aN ^ bg
	Q = 56
	R = 65280
	S = 40
	T = 16711680
	U = 24
	V = 4278190080
	W = 8
	bh = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	k = aO ^ bh
	q = (j<<(uint(Q)%64) | j&R<<(uint(S)%64) | (j&T<<(uint(U)%64) | j&V<<(uint(W)%64)) | (int64(uint64(j)>>(uint(W)%64))&V | int64(uint64(j)>>(uint(U)%64))&T | (int64(uint64(j)>>(uint(S)%64))&R | int64(uint64(j)>>(uint(Q)%64))))) * (k ^ -1)
	aR = base.I64_rotl(q<<(uint(Q)%64)|q&R<<(uint(S)%64)|(q&T<<(uint(U)%64)|q&V<<(uint(W)%64))|(int64(uint64(q)>>(uint(W)%64))&V|int64(uint64(q)>>(uint(U)%64))&T|(int64(uint64(q)>>(uint(S)%64))&R|int64(uint64(q)>>(uint(Q)%64))))^(aQ+aP)^(k<<(uint(Q)%64)|k&R<<(uint(S)%64)|(k&T<<(uint(U)%64)|k&V<<(uint(W)%64))|(int64(uint64(k)>>(uint(W)%64))&V|int64(uint64(k)>>(uint(U)%64))&T|(int64(uint64(k)>>(uint(S)%64))&R|int64(uint64(k)>>(uint(Q)%64)))))*j, int64(23))
	aD = 16
	aE = aC + -16
	if uint32(aD) < uint32(aE) {
		aj = aj + aD
		aC = aE
		aQ = aR
		goto m
	}
	t = aR
	goto c
b:
	m.G0 = b + 32
	return
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aZ != 0 {
		goto n
	}
	a0 = Fn1762(m, l1, l1+16)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ + -1
	if aJ != 1 {
		goto b
	}
	Fn501(m, l2)
	a = m.M
	goto b
}
func Fn1175(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, d, x, y, z, A, B, c, h, i, C, D int32
	var E, F, G, j, k, e, l, n, o, f, H, I, p, J, K, L int32
	var N, O, g, q, r, s, P, Q int32
	t = m.G0
	b = t - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = m.G18
	if u == v {
		goto e
	}
	w = m.G18
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d {
		goto c
	}
	x = m.G18
	*(*int32)(unsafe.Add(a, uint32(x))) = d + 1
	if d == 1073741823 {
		goto c
	}
	y = m.G18
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	if d != 0 {
		goto c
	}
	z = m.G18
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
c:
	Fn315(m, b+8, l1)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if B == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if h == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto h
	}
	m.T0[i].(func(*base.Module, int32))(m, h)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C == 0 {
		goto a
	}
	m.Env.Free(m, h)
	a = m.M
a:
	e = m.Env.Malloc(m, int32(8))
	a = m.M
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 79
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 65789
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o + 493664
b:
	m.G0 = b + 48
	return
j:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch H + -4 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
d:
	g = m.Env.Malloc(m, int32(8))
	a = m.M
	if g == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 79
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(q)
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 65789
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = s + 493680
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
	goto b
g:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	if 0 < G {
		goto m
	}
	Fn224(m, c)
	a = m.M
	goto a
e:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(D)
	E = m.G19
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(l1 == E))
	goto b
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
n:
	P = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(P)
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Q)
	goto b
l:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if N^1869771365|(O^114) == 0 {
		goto n
	}
	goto d
k:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I == 1701736302 {
		p = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(p)
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J != 1852989815 {
		goto d
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(K)
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	goto b
}
func Fn1258(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, d, z, A, B, C, D, c, h, i, E, j int32
	var F, k, G, H, l, n, e, o, p, q, f, I, J, K, r, L int32
	var N, O, P, g, s, t, u, Q, R int32
	v = m.G0
	b = v - 48
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G18
	if w == x {
		goto e
	}
	y = m.G18
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d {
		goto c
	}
	z = m.G18
	*(*int32)(unsafe.Add(a, uint32(z))) = d + 1
	if d == 1073741823 {
		goto c
	}
	A = m.G18
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	if d != 0 {
		goto c
	}
	B = m.G18
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
c:
	Fn315(m, b+8, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if D == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if h == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto h
	}
	m.T0[i].(func(*base.Module, int32))(m, h)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if E == 0 {
		goto a
	}
	m.Env.Free(m, h)
	a = m.M
a:
	e = m.Env.Malloc(m, int32(8))
	a = m.M
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 76
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 203216
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q + 524396
b:
	m.G0 = b + 48
	return
j:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch I + -3 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
d:
	g = m.Env.Malloc(m, int32(8))
	a = m.M
	if g == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 76
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 203216
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = u + 524020
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(t)
	goto b
g:
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[0])))
	if 0 < H {
		goto m
	}
	Fn224(m, c)
	a = m.M
	goto a
e:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	F = m.G19
	if l1 == F {
		goto n
	}
	k = 2
o:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(k)
	goto b
n:
	k = j
	goto o
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
p:
	Q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(Q)
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
	goto b
l:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if L != 1937335659 {
		goto q
	}
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(N)
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(O)
	goto b
k:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if (J^27745|(K^108))&65535 != 0 {
		goto d
	}
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
	goto b
q:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if P == 1701736302 {
		goto p
	}
	goto d
	goto d
}
func Fn1409(m *base.Module, l0 int32) {
	a := m.M
	var W, b, X, Y, h, x, i, j, y, k, z, l, A, B, n, C int32
	var Z, c, aa, D, E, F, G, ab, o, H, p, q, r, I, J, s int32
	var K, L, t, N, ac, u, d, ad, O, P, ae, af, Q, R, ag, e int32
	var ah, v, ai, S, T, f, aj, w, ak, U, V, g int64
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch W {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn1422(m, b)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X == 0 {
		e = b
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.Env.Free(m, Y)
	a = m.M
	e = b
b:
	m.Env.Free(m, e)
	a = m.M
a:
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if H == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(p)))
	q = p
	r = p + 8
	w = (aj ^ -1) & -9187201950435737472
	I = H
h:
	if w != 0 {
		t = q
		N = r
		g = w
		goto i
	}
	J = q
	s = r
j:
	K = s + 8
	L = J + -256
	ak = *(*int64)(unsafe.Add(a, uint32(s)))
	U = -9187201950435737472
	V = ak & U
	if V == U {
		J = L
		s = K
		goto j
	}
	t = L
	N = K
	g = V ^ -9187201950435737472
i:
	ac = m.G1
	u = t - base.I32_wrap_i64(base.I64_ctz(g))<<2&480
	d = *(*int32)(unsafe.Add(a, uint32(u+-32)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[0])))
	if 0 < ad {
		goto k
	}
	Fn224(m, d)
	a = m.M
c:
	ae = *(*int32)(unsafe.Add(a, uint32(u+-4)))
	if uint32(ae) < 2 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(u+-12)))
	m.Env.Free(m, af)
	a = m.M
l:
	Q = I + -1
	if Q != 0 {
		q = t
		r = N
		w = (g + -1) & g
		I = Q
		goto h
	}
g:
	R = o << 5
	if R+o == -41 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = ag - R + -32
	goto b
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x == 0 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(i)))
	j = i
	y = x
	k = i + 8
	v = (ah ^ -1) & -9187201950435737472
n:
	if v != 0 {
		n = j
		C = k
		f = v
		goto o
	}
	z = j
	l = k
p:
	A = l + 8
	B = z + -128
	ai = *(*int64)(unsafe.Add(a, uint32(l)))
	S = -9187201950435737472
	T = ai & S
	if T == S {
		z = B
		l = A
		goto p
	}
	n = B
	C = A
	f = T ^ -9187201950435737472
o:
	Z = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(n-base.I32_wrap_i64(base.I64_ctz(f))<<1&240+-16)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[0])))
	if 0 < aa {
		goto q
	}
	Fn224(m, c)
	a = m.M
d:
	F = y + -1
	if F != 0 {
		j = n
		y = F
		k = C
		v = (f + -1) & f
		goto n
	}
m:
	G = h << 4
	if G+h == -25 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = ab - G + -16
	goto b
q:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
k:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
}
func Fn1436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, q, c, i, e, r, s, t, u, v, w, x, j, b, y, f int32
	var k, z, l, n, o, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, p, T, U, V, W, X, g, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, d int32
	var at int64
	h = 0
	q = m.G0
	c = q - 32
	m.G0 = c
	i = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, i+62782, 17)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	v = m.G2
	w = Fn302(m, c+8, i+62267, 9, e+12, v+168)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if x == h {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(w)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if y&128 != 0 {
		goto c
	}
	f = 1
	k = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	l = j & f
	if l != 0 {
		goto d
	}
	n = k + 75293
e:
	if l != 0 {
		goto f
	}
	o = 3
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, n, o)
	a = m.M
	if C != 0 {
		d = f
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, D+480022, 4)
	a = m.M
	if H != 0 {
		d = f
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+209496, 2)
	a = m.M
	if N != 0 {
		d = f
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = Fn786(m, O, P, Q, R)
	a = m.M
	if S != 0 {
		d = f
		goto a
	}
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ai&128 != 0 {
		goto i
	}
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, ak, aj+75474, 2)
	a = m.M
	d = an
	goto a
c:
	p = 1
	if j&p != 0 {
		goto j
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, T+75296, 3)
	a = m.M
	if X != 0 {
		d = p
		goto a
	}
j:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(g)
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = at
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	Z = Fn840(m, c+16, Y+480022, 4)
	a = m.M
	if Z != 0 {
		d = g
		goto a
	}
	aa = m.G1
	ab = Fn840(m, c+16, aa+209496, 2)
	a = m.M
	if ab != 0 {
		d = g
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = Fn786(m, ad, ae, c+16, ac+521948)
	a = m.M
	if af != 0 {
		d = g
		goto a
	}
	ag = m.G1
	ah = Fn840(m, c+16, ag+75299, 2)
	a = m.M
	if ah == 0 {
		goto h
	}
	d = 1
	goto a
d:
	n = k + 208740
	goto e
f:
	o = 2
	goto g
i:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, ap, ao+208778, 1)
	a = m.M
	d = as
	goto a
}
func Fn1486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, q, c, i, e, r, s, t, u, v, w, x, j, b, y, f int32
	var k, z, l, n, o, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, p, T, U, V, W, X, g, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, d int32
	var at int64
	h = 0
	q = m.G0
	c = q - 32
	m.G0 = c
	i = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, i+62587, 14)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	v = m.G2
	w = Fn302(m, c+8, i+56203, 5, e, v+251)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if x == h {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(w)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if y&128 != 0 {
		goto c
	}
	f = 1
	k = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	l = j & f
	if l != 0 {
		goto d
	}
	n = k + 75293
e:
	if l != 0 {
		goto f
	}
	o = 3
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, n, o)
	a = m.M
	if C != 0 {
		d = f
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, D+480022, 4)
	a = m.M
	if H != 0 {
		d = f
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+209496, 2)
	a = m.M
	if N != 0 {
		d = f
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = Fn786(m, O, P, Q, R)
	a = m.M
	if S != 0 {
		d = f
		goto a
	}
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ai&128 != 0 {
		goto i
	}
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, ak, aj+75474, 2)
	a = m.M
	d = an
	goto a
c:
	p = 1
	if j&p != 0 {
		goto j
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, T+75296, 3)
	a = m.M
	if X != 0 {
		d = p
		goto a
	}
j:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(g)
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = at
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	Z = Fn840(m, c+16, Y+480022, 4)
	a = m.M
	if Z != 0 {
		d = g
		goto a
	}
	aa = m.G1
	ab = Fn840(m, c+16, aa+209496, 2)
	a = m.M
	if ab != 0 {
		d = g
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	af = Fn786(m, ad, ae, c+16, ac+521948)
	a = m.M
	if af != 0 {
		d = g
		goto a
	}
	ag = m.G1
	ah = Fn840(m, c+16, ag+75299, 2)
	a = m.M
	if ah == 0 {
		goto h
	}
	d = 1
	goto a
d:
	n = k + 208740
	goto e
f:
	o = 2
	goto g
i:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, ap, ao+208778, 1)
	a = m.M
	d = as
	goto a
}
func Fn1537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, v, w, o, f, p, g, x, y, l, z, A, q, e, h int32
	var i, B, C, D, E, F, G, n, d, r, j, k, H, I, J, K int32
	var L, N, s, t, O, P, Q, R, S, T, U, c int32
	var V int64
	u = m.G0
	b = u - 48
	m.G0 = b
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if v == 255 {
		goto b
	}
	w = m.G1
	o = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(p)+12))
	x = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, w+474120, 4)
	a = m.M
	if x != 0 {
		c = o
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if y&128 != 0 {
		goto c
	}
	l = 1
	z = m.G1
	A = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, z+75301, l)
	a = m.M
	if A != 0 {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 64
	q = m.G2
	e = m.G1
	h = q + 265
	i = 2
	B = Fn938(m, l1, e+64105, 20, e+42581, 11, l0, h, e+330945, i, l0+16, h, e+326718, i, l0+32, h, e+42592, i, l0+48, h, e+42594, i, b+28, q+266)
	a = m.M
	if B != 0 {
		c = l
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	s = E
	t = C
d:
	O = m.G1
	P = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, t, O+209296, 1)
	a = m.M
	c = P
a:
	m.G0 = b + 48
	return c
b:
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, Q+474116, 4)
	a = m.M
	c = U
	goto a
c:
	F = m.G1
	G = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, F+75302, 2)
	a = m.M
	if G != 0 {
		c = o
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 521948
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 64
	r = m.G2
	j = r + 265
	k = 2
	H = Fn938(m, b+28, d+64105, 20, d+42581, 11, l0, j, d+330945, k, l0+16, j, d+326718, k, l0+32, j, d+42592, k, l0+48, j, d+42594, k, b+44, r+266)
	a = m.M
	if H != 0 {
		c = n
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+75299, 2)
	a = m.M
	if N != 0 {
		c = n
		goto a
	}
	s = g
	t = f
	goto d
}
func Fn1538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, w, x, o, e, p, g, y, q, z, h, A, B, i, j int32
	var f, r, C, D, E, F, G, H, k, d, l, n, s, I, J, K int32
	var L, N, O, t, u, P, Q, R, S, T, U, V, c int32
	var W int64
	v = m.G0
	b = v - 48
	m.G0 = b
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if w == 2 {
		goto b
	}
	x = m.G1
	o = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(p)+12))
	y = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, x+474120, 4)
	a = m.M
	if y != 0 {
		c = o
		goto a
	}
	q = l0 + 12
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if z&128 != 0 {
		goto c
	}
	h = 1
	A = m.G1
	B = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, A+75301, h)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	i = 8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + i
	j = m.G2
	f = m.G1
	r = j + 39
	C = Fn900(m, l1, f+64276, i, f+64284, i, q, j+95, f+56550, 3, l0, r, f+56570, 6, l0+4, r, f+56576, 11, b+28, j+113)
	a = m.M
	if C != 0 {
		c = h
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	t = F
	u = D
d:
	P = m.G1
	Q = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, u, P+209296, 1)
	a = m.M
	c = Q
a:
	m.G0 = b + 48
	return c
b:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, R+474116, 4)
	a = m.M
	c = V
	goto a
c:
	G = m.G1
	H = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, G+75302, 2)
	a = m.M
	if H != 0 {
		c = o
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 521948
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	l = 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + l
	n = m.G2
	s = n + 39
	I = Fn900(m, b+28, d+64276, l, d+64284, l, q, n+95, d+56550, 3, l0, s, d+56570, 6, l0+4, s, d+56576, 11, b+44, n+113)
	a = m.M
	if I != 0 {
		c = k
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+75299, 2)
	a = m.M
	if O != 0 {
		c = k
		goto a
	}
	t = g
	u = e
	goto d
}
func Fn1539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, c, x, y, p, f, q, h, z, r, A, i, B, C, j int32
	var k, g, s, D, E, F, G, H, I, l, e, n, o, t, J, K int32
	var L, N, O, P, u, v, Q, R, S, T, U, V, W, d int32
	var X int64
	w = m.G0
	b = w - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if x == 2 {
		goto b
	}
	y = m.G1
	p = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(q)+12))
	z = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, y+474120, 4)
	a = m.M
	if z != 0 {
		d = p
		goto a
	}
	r = c + 12
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if A&128 != 0 {
		goto c
	}
	i = 1
	B = m.G1
	C = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, B+75301, i)
	a = m.M
	if C != 0 {
		d = i
		goto a
	}
	j = 8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + j
	k = m.G2
	g = m.G1
	s = k + 39
	D = Fn900(m, l1, g+64276, j, g+64284, j, r, k+95, g+56550, 3, c, s, g+56570, 6, c+4, s, g+56576, 11, b+28, k+113)
	a = m.M
	if D != 0 {
		d = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	u = G
	v = E
d:
	Q = m.G1
	R = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, v, Q+209296, 1)
	a = m.M
	d = R
a:
	m.G0 = b + 48
	return d
b:
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, S+474116, 4)
	a = m.M
	d = W
	goto a
c:
	H = m.G1
	I = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, H+75302, 2)
	a = m.M
	if I != 0 {
		d = p
		goto a
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 521948
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	n = 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + n
	o = m.G2
	t = o + 39
	J = Fn900(m, b+28, e+64276, n, e+64284, n, r, o+95, e+56550, 3, c, t, e+56570, 6, c+4, t, e+56576, 11, b+44, o+113)
	a = m.M
	if J != 0 {
		d = l
		goto a
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, K+75299, 2)
	a = m.M
	if P != 0 {
		d = l
		goto a
	}
	u = h
	v = f
	goto d
}
func Fn1554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, v, w, o, f, p, i, x, y, l, z, A, q, e, g int32
	var j, B, C, D, E, F, G, n, d, h, r, k, H, I, J, K int32
	var L, N, s, t, O, P, Q, R, S, T, U, c int32
	var V int64
	u = m.G0
	b = u - 48
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == -1 {
		goto b
	}
	w = m.G1
	o = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(p)+12))
	x = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, w+474120, 4)
	a = m.M
	if x != 0 {
		c = o
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if y&128 != 0 {
		goto c
	}
	l = 1
	z = m.G1
	A = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, z+75301, l)
	a = m.M
	if A != 0 {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 64
	q = m.G2
	e = m.G1
	g = 2
	j = q + 273
	B = Fn938(m, l1, e+64665, 15, e+330945, g, l0, j, e+326718, g, l0+16, j, e+42592, g, l0+32, j, e+42594, g, l0+48, j, e+64680, g, b+28, q+274)
	a = m.M
	if B != 0 {
		c = l
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	s = E
	t = C
d:
	O = m.G1
	P = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, t, O+209296, 1)
	a = m.M
	c = P
a:
	m.G0 = b + 48
	return c
b:
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, Q+474116, 4)
	a = m.M
	c = U
	goto a
c:
	F = m.G1
	G = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, F+75302, 2)
	a = m.M
	if G != 0 {
		c = o
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 521948
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 64
	h = 2
	r = m.G2
	k = r + 273
	H = Fn938(m, b+28, d+64665, 15, d+330945, h, l0, k, d+326718, h, l0+16, k, d+42592, h, l0+32, k, d+42594, h, l0+48, k, d+64680, h, b+44, r+274)
	a = m.M
	if H != 0 {
		c = n
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+75299, 2)
	a = m.M
	if N != 0 {
		c = n
		goto a
	}
	s = i
	t = f
	goto d
}
func Fn1555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, z, o, f, p, g, A, B, h, C, D, i, e, q int32
	var j, r, E, F, G, H, I, J, k, d, l, s, t, n, u, K int32
	var L, N, O, P, Q, v, w, R, S, T, U, V, W, X, c int32
	var Y int64
	x = m.G0
	b = x - 48
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 2 {
		goto b
	}
	z = m.G1
	o = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(p)+12))
	A = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, z+474120, 4)
	a = m.M
	if A != 0 {
		c = o
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if B&128 != 0 {
		goto c
	}
	h = 1
	C = m.G1
	D = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, C+75301, h)
	a = m.M
	if D != 0 {
		c = h
		goto a
	}
	i = m.G2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	q = 4
	j = i + 271
	r = 6
	E = Fn938(m, l1, e+64537, q, e+56587, q, l0+12, j, e+56564, r, l0+13, j, e+56570, r, l0+14, j, e+56576, 11, l0+8, i+39, e+64541, 9, b+28, i+267)
	a = m.M
	if E != 0 {
		c = h
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	v = H
	w = F
d:
	R = m.G1
	S = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, w, R+209296, 1)
	a = m.M
	c = S
a:
	m.G0 = b + 48
	return c
b:
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, T+474116, 4)
	a = m.M
	c = X
	goto a
c:
	I = m.G1
	J = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, I+75302, 2)
	a = m.M
	if J != 0 {
		c = o
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 521948
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = Y
	l = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	s = 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	t = 4
	n = l + 271
	u = 6
	K = Fn938(m, b+28, d+64537, t, d+56587, t, l0+s, n, d+56564, u, l0+13, n, d+56570, u, l0+14, n, d+56576, 11, l0+8, l+39, d+64541, 9, b+44, l+267)
	a = m.M
	if K != 0 {
		c = k
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, L+75299, 2)
	a = m.M
	if Q != 0 {
		c = k
		goto a
	}
	v = g
	w = f
	goto d
}
func Fn1556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, w, x, o, f, p, g, y, z, l, A, B, q, e, h int32
	var i, C, D, E, F, G, H, n, d, r, s, j, k, I, J, K int32
	var L, N, O, t, u, P, Q, R, S, T, U, V, c int32
	var W int64
	v = m.G0
	b = v - 48
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == -1 {
		goto b
	}
	x = m.G1
	o = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(p)+12))
	y = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, x+474120, 4)
	a = m.M
	if y != 0 {
		c = o
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if z&128 != 0 {
		goto c
	}
	l = 1
	A = m.G1
	B = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, A+75301, l)
	a = m.M
	if B != 0 {
		c = l
		goto a
	}
	q = m.G2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	h = 2
	i = q + 275
	C = Fn938(m, l1, e+64645, 15, e+330945, h, l0+12, i, e+326718, h, l0+18, i, e+42592, h, l0+24, i, e+42594, h, l0+30, i, e+64660, 5, b+28, q+276)
	a = m.M
	if C != 0 {
		c = l
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	t = F
	u = D
d:
	P = m.G1
	Q = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, u, P+209296, 1)
	a = m.M
	c = Q
a:
	m.G0 = b + 48
	return c
b:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, R+474116, 4)
	a = m.M
	c = V
	goto a
c:
	G = m.G1
	H = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, G+75302, 2)
	a = m.M
	if H != 0 {
		c = o
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 521948
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = W
	r = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	s = 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	j = 2
	k = r + 275
	I = Fn938(m, b+28, d+64645, 15, d+330945, j, l0+s, k, d+326718, j, l0+18, k, d+42592, j, l0+24, k, d+42594, j, l0+30, k, d+64660, 5, b+44, r+276)
	a = m.M
	if I != 0 {
		c = n
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+75299, 2)
	a = m.M
	if O != 0 {
		c = n
		goto a
	}
	t = g
	u = f
	goto d
}
func Fn1563(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, h, e, i, v, j, w, x, y, k, z, A, l, n, o int32
	var B, C, p, D, E, F, G, H, I, J, K, c, f, q, r, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, d, s int32
	var g, ab, ac, ad, ae, af, t int32
	var ag, ah, ai int64
	u = m.G0
	b = u - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(h+8)))
	i = *(*int32)(unsafe.Add(a, uint32(h+4)))
	v = m.G1
	j = 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+476492, j)
	a = m.M
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
		if k != 0 {
			c = j
		} else {
			z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if z&128 == 0 {
				K = Fn924(m, b+12, l1)
				a = m.M
				c = K
			} else {
				A = m.G1
				l = 1
				n = *(*int32)(unsafe.Add(a, uint32(l1)))
				o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				B = *(*int32)(unsafe.Add(a, uint32(o)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, n, A+209068, l)
				a = m.M
				if C != 0 {
					c = l
				} else {
					p = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(p)
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
					D = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 521948
					ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
					*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
					E = Fn924(m, b+12, b+32)
					a = m.M
					if E != 0 {
						c = p
					} else {
						F = m.G1
						G = *(*int32)(unsafe.Add(a, uint32(b)+32))
						H = *(*int32)(unsafe.Add(a, uint32(b)+36))
						I = *(*int32)(unsafe.Add(a, uint32(H)+12))
						J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, F+75299, 2)
						a = m.M
						c = J
					}
				}
			}
		}
		if e == 1 {
			g = c
		} else {
			f = i + 4
			q = e<<2 + -4
			r = c
			for {
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
				if r&1 == 0 {
					L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if L&128 == 0 {
						Q = m.G1
						R = *(*int32)(unsafe.Add(a, uint32(l1)))
						S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						T = *(*int32)(unsafe.Add(a, uint32(S)+12))
						U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, Q+208740, 2)
						a = m.M
						if U != 0 {
							d = 1
						} else {
							V = Fn924(m, b+12, l1)
							a = m.M
							d = V
						}
					} else {
						ah = *(*int64)(unsafe.Add(a, uint32(l1)))
						N = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(N)
						*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
						O = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 521948
						ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
						*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
						P = Fn924(m, b+12, b+32)
						a = m.M
						if P == 0 {
							W = m.G1
							X = *(*int32)(unsafe.Add(a, uint32(b)+32))
							Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
							Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
							aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, W+75299, 2)
							a = m.M
							d = aa
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				s = q + -4
				if s != 0 {
					f = f + 4
					q = s
					r = d
					continue
				}
				break
				break
			}
			g = d
		}
	} else {
		g = k
	}
	if g != 0 {
		t = 1
	} else {
		ab = m.G1
		ac = *(*int32)(unsafe.Add(a, uint32(l1)))
		ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
		af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, ab+476493, 1)
		a = m.M
		t = af
	}
	m.G0 = b + 48
	return t
}
func Fn1566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, f, g, u, i, v, w, x, j, y, z, k, l, n, A int32
	var B, o, C, D, E, F, G, H, I, J, c, e, p, q, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, d, r, h int32
	var aa, ab, ac, ad, ae, s int32
	var af, ag, ah int64
	t = m.G0
	b = t - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = m.G1
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+476492, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if y&128 == 0 {
				J = Fn1567(m, g, l1)
				a = m.M
				c = J
			} else {
				z = m.G1
				k = 1
				l = *(*int32)(unsafe.Add(a, uint32(l1)))
				n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				A = *(*int32)(unsafe.Add(a, uint32(n)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l, z+209068, k)
				a = m.M
				if B != 0 {
					c = k
				} else {
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					C = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 521948
					af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					D = Fn1567(m, g, b+16)
					a = m.M
					if D != 0 {
						c = o
					} else {
						E = m.G1
						F = *(*int32)(unsafe.Add(a, uint32(b)+16))
						G = *(*int32)(unsafe.Add(a, uint32(b)+20))
						H = *(*int32)(unsafe.Add(a, uint32(G)+12))
						I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+75299, 2)
						a = m.M
						c = I
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 8
			p = f<<3 + -8
			q = c
			for {
				if q&1 == 0 {
					K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if K&128 == 0 {
						P = m.G1
						Q = *(*int32)(unsafe.Add(a, uint32(l1)))
						R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						S = *(*int32)(unsafe.Add(a, uint32(R)+12))
						T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, P+208740, 2)
						a = m.M
						if T != 0 {
							d = 1
						} else {
							U = Fn1567(m, e, l1)
							a = m.M
							d = U
						}
					} else {
						ag = *(*int64)(unsafe.Add(a, uint32(l1)))
						L = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(L)
						*(*int64)(unsafe.Add(a, uint32(b))) = ag
						N = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = N + 521948
						ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						O = Fn1567(m, e, b+16)
						a = m.M
						if O == 0 {
							V = m.G1
							W = *(*int32)(unsafe.Add(a, uint32(b)+16))
							X = *(*int32)(unsafe.Add(a, uint32(b)+20))
							Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
							Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, W, V+75299, 2)
							a = m.M
							d = Z
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				r = p + -8
				if r != 0 {
					e = e + 8
					p = r
					q = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		s = 1
	} else {
		aa = m.G1
		ab = *(*int32)(unsafe.Add(a, uint32(l1)))
		ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
		ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+476493, 1)
		a = m.M
		s = ae
	}
	m.G0 = b + 32
	return s
}
func Fn1592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, p, g, q, h, r, s, i, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, e, N, O, P int32
	var Q, R, S, T, U, V, W, c, X, Y, j, Z, k, l, n, d int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, f int32
	var al int64
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	p = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, p+209900, 7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if r != 0 {
		c = 1
	} else {
		s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if s&128 != 0 {
			K = m.G1
			L = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, K+75296, 3)
			a = m.M
			if L != 0 {
				c = 1
			} else {
				al = *(*int64)(unsafe.Add(a, uint32(l1)))
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
				e = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(e)
				N = m.G1
				*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
				O = Fn840(m, b+16, N+210784, 7)
				a = m.M
				if O != 0 {
					c = e
				} else {
					P = m.G1
					Q = Fn840(m, b+16, P+209496, 2)
					a = m.M
					if Q != 0 {
						c = e
					} else {
						R = m.G1
						S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						U = Fn786(m, S, T, b+16, R+521948)
						a = m.M
						if U != 0 {
							c = e
						} else {
							V = m.G1
							W = Fn840(m, b+16, V+75299, 2)
							a = m.M
							c = W
						}
					}
				}
			}
		} else {
			i = 1
			t = m.G1
			u = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, t+75293, 3)
			a = m.M
			if u != 0 {
				c = i
			} else {
				v = m.G1
				w = *(*int32)(unsafe.Add(a, uint32(l1)))
				x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+210784, 7)
				a = m.M
				if z != 0 {
					c = i
				} else {
					A = m.G1
					B = *(*int32)(unsafe.Add(a, uint32(l1)))
					C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
					D = *(*int32)(unsafe.Add(a, uint32(C)+12))
					E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+209496, 2)
					a = m.M
					if E != 0 {
						c = i
					} else {
						F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						H = *(*int32)(unsafe.Add(a, uint32(l1)))
						I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						J = Fn786(m, F, G, H, I)
						a = m.M
						c = J
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	X = m.G2
	Y = m.G1
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	Z = Fn302(m, b+8, Y+67098, 6, b+4, X+278)
	a = m.M
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	n = k | l
	if k != j {
		f = n
	} else {
		if l&1 != 0 {
			f = n
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(Z)))
			aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
			if aa&128 != 0 {
				ag = m.G1
				ah = *(*int32)(unsafe.Add(a, uint32(d)))
				ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
				aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
				ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, ag+208778, 1)
				a = m.M
				f = ak
			} else {
				ab = m.G1
				ac = *(*int32)(unsafe.Add(a, uint32(d)))
				ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
				ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
				af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, ab+75474, 2)
				a = m.M
				f = af
			}
		}
	}
	m.G0 = b + 32
	return f & 1
}
func Fn1593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, f, u, v, n, d, o, g, w, x, i, y, z, A, B int32
	var C, D, E, F, j, G, H, I, J, K, L, N, p, q, O, P int32
	var Q, r, e, s, h, R, S, k, T, U, V, W, X, l, Y, Z int32
	var aa, ab, ac, ad, c int32
	var ae, af int64
	t = m.G0
	b = t - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 4
	v = m.G1
	n = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(o)+12))
	w = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, v+67576, 8)
	a = m.M
	if w != 0 {
		c = n
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if x&128 != 0 {
		goto d
	}
	i = 1
	y = m.G1
	z = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, y+75301, i)
	a = m.M
	if z != 0 {
		c = i
		goto a
	}
	A = Fn924(m, b+12, l1)
	a = m.M
	if A != 0 {
		c = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = D
	q = B
e:
	O = m.G1
	P = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, q, O+209296, 1)
	a = m.M
	c = P
a:
	m.G0 = b + 48
	return c
c:
	Q = m.G1
	r = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(s)+12))
	R = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, Q+67567, 9)
	a = m.M
	if R != 0 {
		c = r
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if S&128 != 0 {
		goto f
	}
	k = 1
	T = m.G1
	U = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, T+75301, k)
	a = m.M
	if U != 0 {
		c = k
		goto a
	}
	V = Fn1594(m, f, l1)
	a = m.M
	if V == 0 {
		goto b
	}
	c = k
	goto a
d:
	E = m.G1
	F = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, E+75302, 2)
	a = m.M
	if F != 0 {
		c = n
		goto a
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 521948
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 19
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 20
	H = Fn924(m, b+12, b+32)
	a = m.M
	if H != 0 {
		c = j
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+75299, 2)
	a = m.M
	if N != 0 {
		c = j
		goto a
	}
	p = g
	q = d
	goto e
b:
	ac = m.G1
	ad = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, ac+209296, 1)
	a = m.M
	c = ad
	goto a
f:
	W = m.G1
	X = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, W+75302, 2)
	a = m.M
	if X != 0 {
		c = r
		goto a
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 521948
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 20
	Z = Fn1594(m, f, b+32)
	a = m.M
	if Z != 0 {
		c = l
		goto a
	}
	aa = m.G1
	ab = Fn840(m, b+20, aa+75299, 2)
	a = m.M
	if ab != 0 {
		c = l
		goto a
	}
	goto b
	goto b
}
func Fn1609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, v, e, w, x, y, j, k, z, A, f, g, B, C, l int32
	var D, E, F, G, n, H, I, J, K, L, N, O, P, c, o, p int32
	var h, q, r, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, d, s, i, af, ag, ah, ai, aj, t int32
	var ak, al, am, an int64
	u = m.G0
	b = u - 32
	m.G0 = b
	v = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+476492, 1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(k) < 2 {
		f = k
		g = e + 4
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(e)+4))
		A = *(*int32)(unsafe.Add(a, uint32(e)+8))
		f = z
		g = A
	}
	if f != 0 {
		if j != 0 {
			c = 1
		} else {
			B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if B&128 == 0 {
				P = Fn1604(m, g, l1)
				a = m.M
				c = P
			} else {
				C = m.G1
				l = 1
				D = *(*int32)(unsafe.Add(a, uint32(l1)))
				E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				F = *(*int32)(unsafe.Add(a, uint32(E)+12))
				G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+209068, l)
				a = m.M
				if G != 0 {
					c = l
				} else {
					ak = *(*int64)(unsafe.Add(a, uint32(l1)))
					n = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(n)
					*(*int64)(unsafe.Add(a, uint32(b))) = ak
					H = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 521948
					al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					I = Fn1604(m, g, b+16)
					a = m.M
					if I != 0 {
						c = n
					} else {
						J = m.G1
						K = *(*int32)(unsafe.Add(a, uint32(b)+16))
						L = *(*int32)(unsafe.Add(a, uint32(b)+20))
						N = *(*int32)(unsafe.Add(a, uint32(L)+12))
						O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+75299, 2)
						a = m.M
						c = O
					}
				}
			}
		}
		if f == 1 {
			i = c
		} else {
			o = 12
			p = c
			h = g + o
			q = f*o + -12
			for {
				r = 1
				if p&r != 0 {
					d = r
				} else {
					Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if Q&128 == 0 {
						U = m.G1
						V = *(*int32)(unsafe.Add(a, uint32(l1)))
						W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						X = *(*int32)(unsafe.Add(a, uint32(W)+12))
						Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, U+208740, 2)
						a = m.M
						if Y != 0 {
							d = 1
						} else {
							Z = Fn1604(m, h, l1)
							a = m.M
							d = Z
						}
					} else {
						am = *(*int64)(unsafe.Add(a, uint32(l1)))
						R = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(R)
						*(*int64)(unsafe.Add(a, uint32(b))) = am
						S = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = S + 521948
						an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						T = Fn1604(m, h, b+16)
						a = m.M
						if T == 0 {
							aa = m.G1
							ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
							ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
							ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
							ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+75299, 2)
							a = m.M
							d = ae
						} else {
							d = 1
						}
					}
				}
				s = q + -12
				if s != 0 {
					p = d
					h = h + 12
					q = s
					continue
				}
				break
				break
			}
			i = d
		}
	} else {
		i = j
	}
	if i != 0 {
		t = 1
	} else {
		af = m.G1
		ag = *(*int32)(unsafe.Add(a, uint32(l1)))
		ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
		aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, af+476493, 1)
		a = m.M
		t = aj
	}
	m.G0 = b + 32
	return t
}
func Fn1615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, i, f, t, g, j, u, v, w, k, x, y, l, z, A int32
	var B, C, n, D, E, F, G, H, I, J, K, c, e, o, p, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, d, q int32
	var h, ab, ac, ad, ae, af, r int32
	var ag, ah, ai, aj int64
	s = m.G0
	b = s - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	t = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	k = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, t+476492, j)
	a = m.M
	if f != 0 {
		if k != 0 {
			c = j
		} else {
			x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if x&128 == 0 {
				K = Fn1432(m, g, l1)
				a = m.M
				c = K
			} else {
				y = m.G1
				l = 1
				z = *(*int32)(unsafe.Add(a, uint32(l1)))
				A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, y+209068, l)
				a = m.M
				if C != 0 {
					c = l
				} else {
					ag = *(*int64)(unsafe.Add(a, uint32(l1)))
					n = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(n)
					*(*int64)(unsafe.Add(a, uint32(b))) = ag
					D = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + 521948
					ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					E = Fn1432(m, g, b+16)
					a = m.M
					if E != 0 {
						c = n
					} else {
						F = m.G1
						G = *(*int32)(unsafe.Add(a, uint32(b)+16))
						H = *(*int32)(unsafe.Add(a, uint32(b)+20))
						I = *(*int32)(unsafe.Add(a, uint32(H)+12))
						J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, F+75299, 2)
						a = m.M
						c = J
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 4
			o = f<<2 + -4
			p = c
			for {
				if p&1 == 0 {
					L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if L&128 == 0 {
						Q = m.G1
						R = *(*int32)(unsafe.Add(a, uint32(l1)))
						S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						T = *(*int32)(unsafe.Add(a, uint32(S)+12))
						U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, Q+208740, 2)
						a = m.M
						if U != 0 {
							d = 1
						} else {
							V = Fn1432(m, e, l1)
							a = m.M
							d = V
						}
					} else {
						ai = *(*int64)(unsafe.Add(a, uint32(l1)))
						N = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(N)
						*(*int64)(unsafe.Add(a, uint32(b))) = ai
						O = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = O + 521948
						aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						P = Fn1432(m, e, b+16)
						a = m.M
						if P == 0 {
							W = m.G1
							X = *(*int32)(unsafe.Add(a, uint32(b)+16))
							Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
							Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
							aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, W+75299, 2)
							a = m.M
							d = aa
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				q = o + -4
				if q != 0 {
					e = e + 4
					o = q
					p = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = k
	}
	if h != 0 {
		r = 1
	} else {
		ab = m.G1
		ac = *(*int32)(unsafe.Add(a, uint32(l1)))
		ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
		af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, ab+476493, 1)
		a = m.M
		r = af
	}
	m.G0 = b + 32
	return r
}
func Fn1652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, h, u, v, w, j, x, y, z, c, A, k, l, e, n int32
	var o, i, f, B, p, q, r, g, d, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P, s, Q int64
	t = m.G0
	b = t - 96
	m.G0 = b
	h = m.G1
	D = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = D
	u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 95
	if u != 2 {
		goto c
	}
	j = h + 505356
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn962(m, b+24, x, y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z != 1 {
		goto e
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 96
	return
c:
	v = m.G1
	w = Fn272(m, v+505352, b+80)
	a = m.M
	j = w
	goto d
f:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1428(m, b+24, b+20, l2, l3)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A == 0 {
		goto h
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	d = m.Env.Malloc(m, int32(112))
	a = m.M
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 36
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	Q = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = Q
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	Fn194(m, 1, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	i = 8
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1429(m, b+i, f+i)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	B = m.G2
	s = base.I64_extend_i32_u(B+i) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s | base.I64_extend_i32_u(b+80)
	p = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(p+515084)
	Fn214(m, b+68, p+30594, b+24)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		g = f
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
	goto b
g:
	e = m.Env.Malloc(m, int32(16))
	a = m.M
	if e == 0 {
		goto i
	}
	n = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(e))) = O
	o = 16
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	g = 0
	goto b
}
func Fn1716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cL, cM, cN, k, c, R, S, G, T, U, g, V, W, H, h, t int32
	var l, cO, I, J, X, x, Y, Z, aa, ab, cP, cQ, cR, ac, i, cS int32
	var ad, cT, cU, K, cV, cW int32
	var cX, d, cY, L, cZ, c0, ae, c1, af, c2, c3, o, ag, ah, ai, aj int64
	var ak, al, c4, am, b, an, c5, ao, ap, e, aq, ar, as, c6, at, au int64
	var c7, av, aw, ax, ay, az, c8, aA, aB, c9, aC, aD, aE, aF, aG, da int64
	var aH, aI, db, aJ, aK, aL, aM, aN, dc, aO, aP, dd, aQ, aR, aS, aT int64
	var aU, de, aV, aW, df, aX, aY, aZ, a0, a1, a2, a3, a4, a5, u, a6 int64
	var a7, a8, a9, dg, ba, f, bb, dh, bc, bd, n, be, bf, bg, di, bh int64
	var bi, dj, bj, bk, bl, bm, bn, dk, bo, bp, dl, bq, br, bs, bt, bu int64
	var dm, bv, bw, dn, bx, by, bz, bA, bB, bC, bD, j, do, bE, p, bF int64
	var dp, bG, bH, y, bI, bJ, bK, dq, bL, bM, dr, bN, bO, bP, bQ, bR int64
	var ds, bS, q, bT, dt, bU, bV, z, bW, bX, bY, du, bZ, b0, dv, b1 int64
	var b2, b3, b4, b5, dw, b6, r, b7, dx, b8, b9, A, ca, cb, cc, dy int64
	var cd, ce, dz, cf, cg, ch, ci, cj, dA, ck, s, cl, dB, cm, cn, B int64
	var co, cp, dC, cq, cr, dD, cs, ct, cu, cv, C, D, E, dE, dF, dG int64
	var dH, dI, dJ, dK, v, w, N, cw, cx, cy, cz, cA, O, cB, P, cC int64
	var cD, cE, cF, cG, cH, Q, cI, cJ, F, cK int64
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[23])))
	if cM == 0 {
		return 0
	}
	cN = m.G1
	cX = *(*int64)(unsafe.Add(a, uint32(cN)+uint32(_consts[24])))
	d = base.I64_rotr(cX, base.I64_extend_i32_u(l1))
	if uint32(l1) < 17 {
		goto c
	}
	k = m.G1
	cY = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	L = cY + d
	if 128 < uint32(l1) {
		goto d
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	h = l0
	t = l1
	bC = d
	bD = L
	j = cZ
e:
	l = h + t
	do = *(*int64)(unsafe.Add(a, uint32(l+-8)))
	bE = do ^ j
	p = 32
	bF = int64(uint64(bE) >> (uint(p) % 64))
	dp = *(*int64)(unsafe.Add(a, uint32(h)+8))
	bG = dp ^ bD
	bH = int64(uint64(bG) >> (uint(p) % 64))
	y = 4294967295
	bI = bE & y
	bJ = bG & y
	bK = bF*bH ^ bI*bJ ^ base.I64_rotl(bI*bH^bF*bJ, p)
	dq = *(*int64)(unsafe.Add(a, uint32(l+-16)))
	bL = j ^ dq
	bM = int64(uint64(bL) >> (uint(p) % 64))
	dr = *(*int64)(unsafe.Add(a, uint32(h)))
	bN = dr ^ bC
	bO = int64(uint64(bN) >> (uint(p) % 64))
	bP = bL & y
	bQ = bN & y
	bR = bM*bO ^ bP*bQ ^ base.I64_rotl(bP*bO^bM*bQ, p)
	if uint32(t) <= 31 {
		C = bR
		D = bK
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l+-24)))
	bS = ds ^ j
	q = 32
	bT = int64(uint64(bS) >> (uint(q) % 64))
	dt = *(*int64)(unsafe.Add(a, uint32(h)+24))
	bU = dt ^ bK
	bV = int64(uint64(bU) >> (uint(q) % 64))
	z = 4294967295
	bW = bS & z
	bX = bU & z
	bY = bT*bV ^ bW*bX ^ base.I64_rotl(bW*bV^bT*bX, q)
	du = *(*int64)(unsafe.Add(a, uint32(l+-32)))
	bZ = du ^ j
	b0 = int64(uint64(bZ) >> (uint(q) % 64))
	dv = *(*int64)(unsafe.Add(a, uint32(h)+16))
	b1 = dv ^ bR
	b2 = int64(uint64(b1) >> (uint(q) % 64))
	b3 = bZ & z
	b4 = b1 & z
	b5 = b0*b2 ^ b3*b4 ^ base.I64_rotl(b3*b2^b0*b4, q)
	if uint32(t) < 64 {
		C = b5
		D = bY
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l+-40)))
	b6 = dw ^ j
	r = 32
	b7 = int64(uint64(b6) >> (uint(r) % 64))
	dx = *(*int64)(unsafe.Add(a, uint32(h)+40))
	b8 = dx ^ bY
	b9 = int64(uint64(b8) >> (uint(r) % 64))
	A = 4294967295
	ca = b6 & A
	cb = b8 & A
	cc = b7*b9 ^ ca*cb ^ base.I64_rotl(ca*b9^b7*cb, r)
	dy = *(*int64)(unsafe.Add(a, uint32(l+-48)))
	cd = dy ^ j
	ce = int64(uint64(cd) >> (uint(r) % 64))
	dz = *(*int64)(unsafe.Add(a, uint32(h)+32))
	cf = dz ^ b5
	cg = int64(uint64(cf) >> (uint(r) % 64))
	ch = cd & A
	ci = cf & A
	cj = ce*cg ^ ch*ci ^ base.I64_rotl(ch*cg^ce*ci, r)
	if uint32(t) < 96 {
		C = cj
		D = cc
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(l+-56)))
	ck = dA ^ j
	s = 32
	cl = int64(uint64(ck) >> (uint(s) % 64))
	dB = *(*int64)(unsafe.Add(a, uint32(h)+56))
	cm = dB ^ cc
	cn = int64(uint64(cm) >> (uint(s) % 64))
	B = 4294967295
	co = ck & B
	cp = cm & B
	dC = *(*int64)(unsafe.Add(a, uint32(l+-64)))
	cq = dC ^ j
	cr = int64(uint64(cq) >> (uint(s) % 64))
	dD = *(*int64)(unsafe.Add(a, uint32(h)+48))
	cs = dD ^ cj
	ct = int64(uint64(cs) >> (uint(s) % 64))
	cu = cq & B
	cv = cs & B
	C = cr*ct ^ cu*cv ^ base.I64_rotl(cu*ct^cr*cv, s)
	D = cl*cn ^ co*cp ^ base.I64_rotl(co*cn^cl*cp, s)
a:
	O = C ^ D
f:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[27])))
	cB = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[26])))
	P = 32
	cC = int64(uint64(cB) >> (uint(P) % 64))
	cD = int64(uint64(O) >> (uint(P) % 64))
	cE = 4294967295
	cF = cB & cE
	cG = O&cE ^ 255
	cH = cC*cD ^ cF*cG ^ int64(uint64(cF*cD^cC*cG)>>(uint(P)%64))
	X = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[28])))
	x = J & base.I32_wrap_i64(cH)
	Y = 0
g:
	Q = *(*int64)(unsafe.Add(a, uint32(X+x)))
	cI = Q ^ int64(uint64(cH)>>25)&127*72340172838076673
	cJ = (cI ^ -1) & (cI + -72340172838076673) & -9187201950435737472
	if cJ == 0 {
		goto h
	}
	F = cJ
i:
	Z = 3
	aa = X - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(F)))>>(uint(Z)%32))+x)&J<<(uint(Z)%32)
	ab = *(*int32)(unsafe.Add(a, uint32(aa+-8)))
	cP = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if l1 != cP {
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	cR = m.Env.Memcmp(m, l0, cQ, l1)
	a = m.M
	if cR == 0 {
		goto k
	}
j:
	cK = (F + -1) & F
	if base.B2i32(cK == 0) == 0 {
		F = cK
		goto i
	}
h:
	if Q&(Q<<1)&-9187201950435737472 == 0 {
		goto l
	}
	return 0
c:
	cO = m.G1
	E = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[25])))
	if 7 < uint32(l1) {
		goto m
	}
	if 3 < uint32(l1) {
		goto n
	}
	if l1 == 0 {
		v = d
		w = E
		goto b
	}
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(l0+l1+-1))))
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(l0+int32(uint32(l1)>>1)))))
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(l0))))
	v = d ^ dG
	w = dE<<8 | dF ^ E
b:
	N = 32
	cw = int64(uint64(v) >> (uint(N) % 64))
	cx = int64(uint64(w) >> (uint(N) % 64))
	cy = 4294967295
	cz = v & cy
	cA = w & cy
	O = cw*cx ^ cz*cA ^ base.I64_rotl(cw*cA^cz*cx, N)
	goto f
d:
	c0 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	ae = c0 + d
	c1 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	af = c1 + d
	if uint32(l1) <= 256 {
		T = l0
		U = l1
		a2 = d
		a3 = L
		a4 = ae
		a5 = af
		goto o
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	c3 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	o = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	c = l0
	R = l1
	ag = d
	ah = L
	ai = ae
	aj = af
	ak = c2 + d
	al = c3 + d
p:
	c4 = *(*int64)(unsafe.Add(a, uint32(c+88)))
	am = c4 ^ o
	b = 32
	an = int64(uint64(am) >> (uint(b) % 64))
	c5 = *(*int64)(unsafe.Add(a, uint32(c+40)))
	ao = c5 ^ ak
	ap = int64(uint64(ao) >> (uint(b) % 64))
	e = 4294967295
	aq = am & e
	ar = ao & e
	as = an*ap ^ aq*ar ^ base.I64_rotl(aq*ap^an*ar, b)
	c6 = *(*int64)(unsafe.Add(a, uint32(c+80)))
	at = c6 ^ o
	au = int64(uint64(at) >> (uint(b) % 64))
	c7 = *(*int64)(unsafe.Add(a, uint32(c+32)))
	av = c7 ^ al
	aw = int64(uint64(av) >> (uint(b) % 64))
	ax = at & e
	ay = av & e
	az = au*aw ^ ax*ay ^ base.I64_rotl(ax*aw^au*ay, b)
	c8 = *(*int64)(unsafe.Add(a, uint32(c+72)))
	aA = c8 ^ o
	aB = int64(uint64(aA) >> (uint(b) % 64))
	c9 = *(*int64)(unsafe.Add(a, uint32(c+24)))
	aC = c9 ^ ai
	aD = int64(uint64(aC) >> (uint(b) % 64))
	aE = aA & e
	aF = aC & e
	aG = aB*aD ^ aE*aF ^ base.I64_rotl(aE*aD^aB*aF, b)
	da = *(*int64)(unsafe.Add(a, uint32(c+64)))
	aH = da ^ o
	aI = int64(uint64(aH) >> (uint(b) % 64))
	db = *(*int64)(unsafe.Add(a, uint32(c+16)))
	aJ = db ^ aj
	aK = int64(uint64(aJ) >> (uint(b) % 64))
	aL = aH & e
	aM = aJ & e
	aN = aI*aK ^ aL*aM ^ base.I64_rotl(aL*aK^aI*aM, b)
	dc = *(*int64)(unsafe.Add(a, uint32(c+56)))
	aO = dc ^ o
	aP = int64(uint64(aO) >> (uint(b) % 64))
	dd = *(*int64)(unsafe.Add(a, uint32(c+8)))
	aQ = dd ^ ah
	aR = int64(uint64(aQ) >> (uint(b) % 64))
	aS = aO & e
	aT = aQ & e
	aU = aP*aR ^ aS*aT ^ base.I64_rotl(aS*aR^aP*aT, b)
	de = *(*int64)(unsafe.Add(a, uint32(c+48)))
	aV = o ^ de
	aW = int64(uint64(aV) >> (uint(b) % 64))
	df = *(*int64)(unsafe.Add(a, uint32(c)))
	aX = df ^ ag
	aY = int64(uint64(aX) >> (uint(b) % 64))
	aZ = aV & e
	a0 = aX & e
	a1 = aW*aY ^ aZ*a0 ^ base.I64_rotl(aZ*aY^aW*a0, b)
	S = c + 96
	G = R + -96
	if 256 < uint32(G) {
		c = S
		R = G
		ag = a1
		ah = aU
		ai = aG
		aj = aN
		ak = as
		al = az
		goto p
	}
	T = S
	U = G
	a2 = az ^ a1
	a3 = as ^ aU
	a4 = aG
	a5 = aN
o:
	u = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	g = T
	V = U
	a6 = a2
	a7 = a3
	a8 = a4
	a9 = a5
q:
	dg = *(*int64)(unsafe.Add(a, uint32(g+56)))
	ba = dg ^ u
	f = 32
	bb = int64(uint64(ba) >> (uint(f) % 64))
	dh = *(*int64)(unsafe.Add(a, uint32(g+24)))
	bc = dh ^ a8
	bd = int64(uint64(bc) >> (uint(f) % 64))
	n = 4294967295
	be = ba & n
	bf = bc & n
	bg = bb*bd ^ be*bf ^ base.I64_rotl(be*bd^bb*bf, f)
	di = *(*int64)(unsafe.Add(a, uint32(g+48)))
	bh = di ^ u
	bi = int64(uint64(bh) >> (uint(f) % 64))
	dj = *(*int64)(unsafe.Add(a, uint32(g+16)))
	bj = dj ^ a9
	bk = int64(uint64(bj) >> (uint(f) % 64))
	bl = bh & n
	bm = bj & n
	bn = bi*bk ^ bl*bm ^ base.I64_rotl(bl*bk^bi*bm, f)
	dk = *(*int64)(unsafe.Add(a, uint32(g+40)))
	bo = dk ^ u
	bp = int64(uint64(bo) >> (uint(f) % 64))
	dl = *(*int64)(unsafe.Add(a, uint32(g+8)))
	bq = dl ^ a7
	br = int64(uint64(bq) >> (uint(f) % 64))
	bs = bo & n
	bt = bq & n
	bu = bp*br ^ bs*bt ^ base.I64_rotl(bs*br^bp*bt, f)
	dm = *(*int64)(unsafe.Add(a, uint32(g+32)))
	bv = u ^ dm
	bw = int64(uint64(bv) >> (uint(f) % 64))
	dn = *(*int64)(unsafe.Add(a, uint32(g)))
	bx = dn ^ a6
	by = int64(uint64(bx) >> (uint(f) % 64))
	bz = bv & n
	bA = bx & n
	bB = bw*by ^ bz*bA ^ base.I64_rotl(bz*by^bw*bA, f)
	W = g + 64
	H = V + -64
	if 128 < uint32(H) {
		g = W
		V = H
		a6 = bB
		a7 = bu
		a8 = bg
		a9 = bn
		goto q
	}
	h = W
	t = H
	bC = bn ^ bB
	bD = bg ^ bu
	j = u
	goto e
n:
	dJ = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
	dK = int64(*(*uint32)(unsafe.Add(a, uint32(l0+l1+-4))))
	v = d ^ dJ
	w = E ^ dK
	goto b
m:
	dH = *(*int64)(unsafe.Add(a, uint32(l0)))
	dI = *(*int64)(unsafe.Add(a, uint32(l0+l1+-8)))
	v = dH ^ d
	w = dI ^ E
	goto b
k:
	i = *(*int32)(unsafe.Add(a, uint32(aa+-4)))
	cS = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(cS)+32)) = ad
	cT = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = cT
	cU = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[33])))
	cV = *(*int32)(unsafe.Add(a, uint32(K)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = cV
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = i
	cW = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(cW)+28)) = i
	return i
l:
	ac = Y + 8
	x = (x + ac) & J
	Y = ac
	goto g
}
func Fn1957(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, n, o, f, d, c, e, g, h, u, v, w, x, y, p int32
	var z, A, B, C, q, r, i, j, k, l int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int64
	var s, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	t = m.G0
	b = t - 224
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if n == o {
		goto a
	}
	f = 4
	d = b + 40
	c = b + 32 | f
	e = n
e:
	g = e + 24
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch u {
	default:
	case 1:
		goto f
	case 2:
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn613(m, b+104, e, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y != 0 {
		goto h
	}
	p = b + 104 | f
i:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	j = z
j:
	if j == 0 {
		goto b
	}
	k = j
	l = -1
c:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(e)
k:
	m.G0 = b + 224
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2
	goto k
b:
	if g != o {
		e = g
		goto e
	}
	goto a
l:
	X = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	if i != -2 {
		k = r
		l = i
		goto c
	}
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 0 {
		goto m
	}
	q = 0
n:
	Fn1959(m, b+32, e, C, q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if i != -1 {
		goto l
	}
	j = r
	goto j
d:
	s = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	U = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	W = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k = B
	l = 1
	goto c
h:
	L = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T
	A = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	goto d
f:
	Fn1958(m, b+144, e, h)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if v == 0 {
		p = b + 144 | f
		goto i
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(c))) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	w = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	goto d
m:
	q = l1 + f
	goto n
}
func Fn1958(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, j, D, E, F, o, e, p, G, H, I, J, d int32
	var g, K, L, N, O, P, h, q, Q, r, c, R, s, t, S, T int32
	var u, v, i, U, V, k, l, f, w, x, y, z, n int32
	var W, X, Y, Z, aa, ab, ac, ad, ae int64
	A = m.G0
	b = A - 64
	m.G0 = b
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[34])))
	if C == 2 {
		goto f
	}
	Fn215(m, b+63)
	a = m.M
f:
	j = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	D = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 63
	if D != 2 {
		goto g
	}
	o = j + 503228
h:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[37])))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < p {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	d = m.Env.PyObject_VectorcallMethod(m, I, b+4, int32(-2147483645), int32(0))
	a = m.M
	if d != 0 {
		goto b
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto j
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	N = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
	if N == 2 {
		goto k
	}
	Fn187(m, b+63)
	a = m.M
k:
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4])))
	if L == P {
		goto l
	}
	h = b + 24
	q = 0
	Q = m.G0
	r = 48
	c = Q - r
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(q)
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(R)
	Fn3039(m, c+36, c+47)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = aa
	m.G0 = c + r
b:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	if d == 0 {
		goto m
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[37])))
	if d != T {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	n = z
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 64
	return
g:
	E = m.G1
	F = Fn272(m, E+503224, b+4)
	a = m.M
	o = F
	goto h
l:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn189(m, b+24)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	n = 0
	goto d
n:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = V
	l = U << 4
	f = d
p:
	if l == 0 {
		goto o
	}
	w = Fn617(m, k, f)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	if w != 0 {
		k = k + 16
		l = l + -16
		f = w
		goto p
	}
	goto a
m:
	i = b + 24
	ab = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	n = 1
	goto d
}
func Fn2002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, f, p, q, r, C, D, E, s, g, aj, h, ak, al, am int32
	var F, t, G, H, I, J, u, an, K, L, N, O, v, ao, P, ap int32
	var Q, aq, i, c, w, d, R, e, x, S, T, b, U, V, j, k int32
	var l, n, W, X, Y, Z, aa, y, ab, ac, z, ad, ae, af, ag, ah int32
	var o, ai int32
	A = 0
	B = 3
	f = (l0 + B) & -4
	p = l0 - f
	q = l1 + p
	r = q & B
	if l0 == f {
		O = A
		goto c
	}
	C = 0
	if 4294967292 < uint32(p) {
		G = C
		H = C
		goto d
	}
	D = 0
	E = D
	s = D
e:
	g = l0 + s
	aj = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	h = -65
	ak = int32(*(*int8)(unsafe.Add(a, uint32(g+1))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(g+2))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(g+3))))
	F = E + base.B2i32(h < aj) + base.B2i32(h < ak) + base.B2i32(h < al) + base.B2i32(h < am)
	t = s + 4
	if t != 0 {
		E = F
		s = t
		goto e
	}
	G = F
	H = t
d:
	I = G
	J = p
	u = l0 + H
f:
	an = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	K = I + base.B2i32(-65 < an)
	L = 1
	N = J + L
	if N != 0 {
		I = K
		J = N
		u = u + L
		goto f
	}
	O = K
c:
	if r == 0 {
		i = A
		goto a
	}
	v = f + q&2147483644
	ao = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	P = base.B2i32(-65 < ao)
	if r == 1 {
		i = P
		goto a
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	Q = P + base.B2i32(-65 < ap)
	if r == 2 {
		i = Q
		goto a
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	i = Q + base.B2i32(-65 < aq)
a:
	c = f
	w = i + O
	d = int32(uint32(q) >> 2)
g:
	if d == 0 {
		ai = w
		goto h
	}
	R = 192
	if uint32(d) < uint32(R) {
		goto i
	}
	e = R
j:
	x = e & 3
	S = e << 2
	T = S & 1008
	if T != 0 {
		goto k
	}
	y = 0
l:
	ab = 16711935
	ac = int32(uint32((int32(uint32(y)>>8)&ab+y&ab)*65537)>>16) + w
	if x == 0 {
		c = c + S
		w = ac
		d = d - e
		goto g
	}
	z = c + e&252<<2
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	ae = (int32(uint32(ad^-1)>>7) | int32(uint32(ad)>>6)) & 16843009
	if x == 1 {
		o = ae
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ag = (int32(uint32(af^-1)>>7)|int32(uint32(af)>>6))&16843009 + ae
	if x == 2 {
		o = ag
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(z)+8))
	o = (int32(uint32(ah^-1)>>7)|int32(uint32(ah)>>6))&16843009 + ag
b:
	ai = int32(uint32((int32(uint32(o)>>8)&459007+o&16711935)*65537)>>16) + ac
h:
	return ai
i:
	e = d
	goto j
k:
	b = c
	U = 0
m:
	V = *(*int32)(unsafe.Add(a, uint32(b+12)))
	j = -1
	k = 7
	l = 6
	n = 16843009
	W = *(*int32)(unsafe.Add(a, uint32(b+8)))
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = (int32(uint32(V^j)>>(uint(k)%32))|int32(uint32(V)>>(uint(l)%32)))&n + ((int32(uint32(W^j)>>(uint(k)%32))|int32(uint32(W)>>(uint(l)%32)))&n + ((int32(uint32(X^j)>>(uint(k)%32))|int32(uint32(X)>>(uint(l)%32)))&n + ((int32(uint32(Y^j)>>(uint(k)%32))|int32(uint32(Y)>>(uint(l)%32)))&n + U)))
	aa = b + 16
	if aa != c+T {
		b = aa
		U = Z
		goto m
	}
	y = Z
	goto l
}
func Fn2059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, b, c, h, i, f, d, j, k, g, e, l, n int32
	var z, o, p, q, r, s, A, t, u, v, w, x int64
	y = m.G0
	b = y - 48
	m.G0 = b
	if l1 == 2 {
		goto c
	}
	if l3&1 == 0 {
		goto d
	}
	if l1 != 1 {
		goto b
	}
	if l2 != l4 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
a:
	m.G0 = b + 48
	return
f:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < l {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = l + 1
i:
	n = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l2
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 2147483728
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
d:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
j:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l5
	k = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = A
	g = m.G1
	t = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
c:
	if l3 != 1 {
		goto b
	}
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < h {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = h + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l5
	i = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	z = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	f = m.G1
	o = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
}
func Fn2074(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, n, o, d, c, e, h, f, s, t, u, v, w, x, y int32
	var z, A, B, C, p, q, i, g, D, E, F, G, H, I, j, k int32
	var l, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj int64
	r = m.G0
	b = r - 192
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if n == o {
		goto a
	}
	d = b + 44
	c = b + 32 | 4
	e = n
f:
	h = e + 24
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	switch s {
	default:
	case 1:
		goto g
	case 2:
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn613(m, b+72, e, u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v != 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = w
b:
	if g == 0 {
		goto c
	}
	j = e
	k = g
	l = -1
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = J
	ah = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
j:
	m.G0 = b + 192
	return
e:
	ae = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	G = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = H
	k = I
	l = 1
	goto d
k:
	W = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	F = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto j
c:
	if h != o {
		e = h
		goto f
	}
	goto a
l:
	T = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	D = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	if i == -2 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = q
	k = E
	l = i
	goto d
h:
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C != 0 {
		goto m
	}
	p = 0
n:
	Fn1959(m, b+32, e, B, p)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if i != -1 {
		goto l
	}
	g = q
	goto b
i:
	K = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(c))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = S
	A = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	goto e
g:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn1958(m, b+112, e, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y != 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	g = z
	goto b
m:
	p = f + 4
	goto n
}
func Fn2119(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, u, c, v, w, b, e, x, i, n, y, j, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, f, N, k, g, h, l, O int32
	var p, q, P, r, s, t, Q, d, R, S, T, U int32
	var V, W, X, Y, Z, aa int64
	o = 0
	u = m.G0
	c = u - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == 2 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	r = w
f:
	s = r & 255
	if uint32(s) < 2 {
		goto a
	}
	switch s + -2 {
	default:
	case 1:
		goto g
	}
	t = m.G1
	Q = m.G0
	d = Q - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t + 474617
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t + 595524
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if e != 0 {
		goto h
	}
	n = 1
c:
	V = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = W
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(y)
	j = 3
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F = *(*int32)(unsafe.Add(a, uint32(b)+48))
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if L == j {
		goto i
	}
	g = 0
	h = o
	l = o
b:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(O)
	X = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = Y
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = H
	*(*uint16)(unsafe.Add(a, uint32(l0)+30)) = uint16(K)
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	Z = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = aa
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(l0)+88)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h
	r = g
	goto f
j:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(b+28)))
	i = m.Env.Malloc(m, e)
	a = m.M
	if i == 0 {
		goto k
	}
	if e == 0 {
		n = i
		goto c
	}
	base.MemoryCopy(m, i, x, e)
	n = i
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if f == 0 {
		g = j
		h = 0
		l = 1
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+84)))
	k = m.Env.Malloc(m, f)
	a = m.M
	if k == 0 {
		goto j
	}
	if f == 0 {
		g = j
		h = f
		l = k
		goto b
	}
	base.MemoryCopy(m, k, N, f)
	g = j
	h = f
	l = k
	goto b
a:
	m.G0 = c + 48
	return l0
g:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 4294967293 < uint32(T+-1) {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.Env.Free(m, U)
	a = m.M
	goto a
}
func Fn2218(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, o, f, B, C, D, E, p, g, h, F, G, H, q, i int32
	var d, I, J, K, r, s, e, l, L, n, j, N, O, P, Q, R int32
	var k, t, S, u, c, T, U, v, w, x, y, z int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	A = m.G0
	b = A - 96
	m.G0 = b
	o = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[48]))))
	if D != 3 {
		goto e
	}
	q = o + 510728
f:
	i = l2 + 8
	d = b + 16
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = m.G8
	Fn222(m, b+48, J, I)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if K != 1 {
		goto g
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d))) = Y
	Fn2217(m, i)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	af = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	z = 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 96
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	z = 0
	goto h
a:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	if n != 0 {
		goto i
	}
	goto b
j:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn189(m, b+16)
	a = m.M
	goto a
l:
	U = m.G1
	Fn225(m, b+56, U+41797, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = m.G0
	p = 16
	g = E - p
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h + 510752
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h + 510672
	F = m.G2
	Fn196(m, b+48, h+510688, F+309, h+41797, 14, g+4)
	a = m.M
	m.G0 = g + p
	G = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if G != 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q = H
	goto f
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	L = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = L
	Z = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	n = m.Env.PyObject_Vectorcall(m, l1, b+52, int32(-2147483645), l)
	a = m.M
	if n != 0 {
		goto a
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto k
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	if P == 2 {
		goto m
	}
	Fn187(m, b+95)
	a = m.M
m:
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	if O == R {
		goto j
	}
	k = b + 16
	t = 0
	S = m.G0
	u = 48
	c = S - u
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(t)
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(T)
	Fn3039(m, c+36, c+47)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = ae
	m.G0 = c + u
	goto a
	goto a
}
func Fn2287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, s, e, b, h, l, f, c, r, i, n, g, j, o, d, k int32
	var p int32
	var t, u, v, w, x, y, z, A, B, C int64
	q = 0
	s = m.G0
	e = s - 80
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(l5)+37)) = uint8(q)
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == q {
		goto e
	}
	if l4 == 0 {
		l = 1
		goto a
	}
	h = m.Env.Malloc(m, l4)
	a = m.M
	if h == 0 {
		goto f
	}
	if l4 == 0 {
		l = h
		goto a
	}
	base.MemoryCopy(m, h, l3, l4)
	l = h
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	f = m.G1
	t = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967296
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto g
	}
	r = 1
	if l4 == 0 {
		n = r
		goto b
	}
	i = m.Env.Malloc(m, l4)
	a = m.M
	if i == 0 {
		goto h
	}
	if l4 == 0 {
		n = i
		goto b
	}
	base.MemoryCopy(m, i, l3, l4)
	n = i
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	g = m.G1
	y = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4294967296
	if l2 == 0 {
		o = r
		goto c
	}
	j = m.Env.Malloc(m, l2)
	a = m.M
	if j == 0 {
		goto i
	}
	if l2 == 0 {
		o = j
		goto c
	}
	base.MemoryCopy(m, j, l1, l2)
	o = j
c:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto j
	}
	if l4 == 0 {
		p = 1
		goto d
	}
	k = m.Env.Malloc(m, l4)
	a = m.M
	if k == 0 {
		goto k
	}
	if l4 == 0 {
		p = k
		goto d
	}
	base.MemoryCopy(m, k, l3, l4)
	p = k
d:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483632
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	Fn1261(m, e+40)
	a = m.M
	Fn1261(m, e)
	a = m.M
	m.G0 = e + 80
	return
k:
	Fn194(m, 1, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn194(m, 1, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn194(m, 1, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var s, b, f, h, i, t, u, v, g, j, w, x, k, l, y, z int32
	var n, c, e, A, B, C, o, D, E, F, G, d, p, q, r, H int32
	var I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W int64
	s = m.G0
	b = s - 448
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h + 1
	if h < 0 {
		goto b
	}
	i = m.G1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	Fn2042(m, b+216, i+41828, 27, f, l5, t, u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	if v <= 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = j + 1
d:
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741824 <= k {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = k + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	base.MemoryCopy(m, b, b+216, int32(200))
	l = m.G1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[59]))))
	if y != 3 {
		goto f
	}
	o = l + 514928
g:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = m.G8
	Fn222(m, b+216, E, D)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if F != 1 {
		goto h
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = O
	Fn2453(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	P = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = W
	G = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = G
a:
	m.G0 = b + 448
	return
i:
	J = m.G1
	Fn225(m, b+224, J+41828, 27)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G1
	I = m.G1
	Fn217(m, I+206209, 145, H+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	z = m.G0
	n = 16
	c = z - n
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + 510348
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + 68004
	A = m.G2
	Fn196(m, b+216, e+514888, A+314, e+41828, 27, c+4)
	a = m.M
	m.G0 = c + n
	B = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if B != 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+220))
	o = C
	goto g
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+220))
	p = 216
	base.MemoryCopy(m, d+8, b, p)
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	Fn2045(m, l0, l1, b+p, l2, l5)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn2522(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, i, A, B, j, C, k, l, D, n, E, F, G, H, o int32
	var I, d, e, g, p, q, J, r, K, f, s, t, u, v, h, L int32
	var c, w, x, N int32
	var O, P, y int64
	z = m.G0
	b = z - 64
	m.G0 = b
	i = 1
	if l1 != i {
		goto f
	}
	Fn349(m, b+8, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A == -1 {
		goto g
	}
	B = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 8
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(B+46)<<32 | base.I64_extend_i32_u(b+48)
	j = m.G1
	C = Fn306(m, b+20, j+518148, j+3861, b+32)
	a = m.M
	if C == 0 {
		goto h
	}
i:
	h = m.G1
	L = m.G0
	c = L - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + 495508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	w = m.G2
	y = 32
	x = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(w+28)<<(uint(y)%64) | base.I64_extend_i32_u(c+x)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(w+x)<<(uint(y)%64) | base.I64_extend_i32_u(c)
	N = m.G1
	Fn217(m, N+3518, c+16, h+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 64
	return
c:
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	if v != 0 {
		goto a
	}
	goto c
d:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
j:
	m.Env.Free(m, r)
	a = m.M
	goto b
k:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	P = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = P
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	switch K + 1 {
	case 0:
		f = r
		goto d
	case 1:
		goto b
	default:
		goto j
	}
f:
	Fn426(m, b+32, l2)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d == 0 {
		g = i
		goto e
	}
	e = m.Env.Malloc(m, d)
	a = m.M
	if e == 0 {
		goto k
	}
	if d == 0 {
		g = e
		goto e
	}
	base.MemoryCopy(m, e, o, d)
	g = e
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if I < 1 {
		goto l
	}
	m.Env.Free(m, o)
	a = m.M
l:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	if q != 0 {
		goto a
	}
	goto c
g:
	k = b + 32
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn426(m, k, l)
	a = m.M
	D = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(D+47)<<32 | base.I64_extend_i32_u(k)
	n = m.G1
	E = Fn306(m, b+20, n+518148, n+3861, b+48)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if F < 1 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.Env.Free(m, G)
	a = m.M
m:
	if E != 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	O = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = l
	goto d
}
func Fn2531(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, b, L, A, N, O, w, P, Q, x, B, e, C, o, D, r int32
	var R, y, z, E, F, f, g, h, S, p, q, s, G, H, t, u int32
	var v, i, j, k, l, n, T, I, U, c, V, J, W, d, X int32
	var Y, Z, aa, ab, ac, ad int64
	K = m.G0
	b = K - 64
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if L != N {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if O == -1 {
		goto e
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	P = m.Env.PyDict_Next(m, A, l1+4, b, b+24)
	a = m.M
	if P == w {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = Q + -1
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < B {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = B + 1
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
h:
	Fn2521(m, b+24, x)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r == -1 {
		goto i
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		t = r
		u = y
		v = z
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		t = r
		u = y
		v = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	t = r
	u = y
	v = z
b:
	i = o
	j = t
	k = D
	l = u
	n = v
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	ac = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ad
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = T
j:
	m.G0 = b + 64
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	J = m.G1
	W = m.G0
	d = W - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J + 50868
	X = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J + 495604
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	I = m.G1
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I + 50908
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I + 495620
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto j
i:
	Fn1875(m, b+24, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if h == -1 {
		goto k
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if D != 0 {
		goto l
	}
	if 1073741823 < s {
		i = f
		j = h
		k = g
		l = p
		n = q
		goto a
	}
	G = s + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	if G == 0 {
		goto c
	}
	i = f
	j = h
	k = g
	l = p
	n = q
	goto a
k:
	t = -1
	u = f
	v = g
	goto b
c:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = f
	j = h
	k = g
	l = p
	n = q
	goto a
l:
	if 1073741823 < s {
		i = f
		j = h
		k = g
		l = p
		n = q
		goto a
	}
	H = s + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		i = f
		j = h
		k = g
		l = p
		n = q
		goto a
	}
	goto c
	goto c
}
func Fn2536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, w, x, b, c, f, g, e, h, i, j, y, k, l, n, z int32
	var A, d, o, p, B int32
	var C, q, r, s, t, u, D, E, F, G, H int64
	v = l3
	w = l4
	x = m.G0
	b = x - 64
	m.G0 = b
	if l1 != 1 {
		goto b
	}
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	g = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	e = m.G1
	q = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
a:
	m.G0 = b + 64
	return
e:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1265(m, b, l2)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != -1 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
		D = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = F
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
		*(*int32)(unsafe.Add(a, uint32(l0))) = j
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(w)
	Fn1784(m, b, i, h, b+48)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 2 {
		goto f
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	n = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(n+601552+l<<2)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l+(n+491276)))))
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = o + 1
g:
	p = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -2147483575
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
f:
	G = *(*int64)(unsafe.Add(a, uint32(b)+4))
	H = *(*int64)(unsafe.Add(a, uint32(b)+12))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
}
func Fn2593(m *base.Module, l0 int32) {
	a := m.M
	var I, b, g, n, J, u, d, v, f, k, h, w, o, e, p, x int32
	var K, L, N, j, y, O, q, r, z, l, A, P, i, Q, B, R int32
	var C, D, E, F, s, t, S, c, G, T int32
	var H int64
	I = m.G0
	b = I - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if uint32(g) < 60 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = n
	v = l0 + 4
	f = J
	k = base.I32_clz(n)
	h = g
h:
	w = 32 - k
	o = int32(1) << (uint(w) % 32)
	if uint32(o) < uint32(d) {
		goto i
	}
	if uint32(d) < 32 {
		goto j
	}
	if o == h {
		goto b
	}
	if 268435455 < uint32(d) {
		goto d
	}
	e = int32(8) << (uint(w) % 32)
	if 2147483644 < uint32(e) {
		goto d
	}
	if uint32(g) < 60 {
		goto k
	}
	if 536870911 < uint32(h) {
		goto d
	}
	p = h << 3
	if uint32(p) < 2147483645 {
		goto l
	}
d:
	x = m.G1
	Fn217(m, x+202154, 35, x+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	s = m.G1
	t = 8
	S = m.G0
	c = S - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s + 492704
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + t
	G = m.G2
	H = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(G+28)<<(uint(H)%64) | base.I64_extend_i32_u(c+t)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(G+t)<<(uint(H)%64) | base.I64_extend_i32_u(c)
	T = m.G1
	Fn217(m, T+3518, c+16, s+523712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
m:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	E = d << 3
	if E == D {
		goto n
	}
	base.MemoryCopy(m, v, f, E)
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = d
	F = h << 3
	if 536870911 < uint32(h) {
		goto e
	}
	if 2147483645 <= uint32(F) {
		goto e
	}
	m.Env.Free(m, f)
	a = m.M
	goto b
i:
	C = m.G1
	Fn217(m, C+202760, 65, C+524004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = m.G1
	P = m.G0
	i = P - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 202154
	Q = m.G2
	B = 8
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(Q+B)<<32 | base.I64_extend_i32_u(i)
	R = m.G1
	Fn217(m, R+3861, i+B, A+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = l0 + 4
	d = g
	v = u
	f = u
	k = base.I32_clz(g)
	h = 59
	goto h
j:
	if 60 <= uint32(g) {
		goto m
	}
	goto b
a:
	Fn2748(m, e, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
l:
	if 3 < uint32(k) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	O = m.Env.Posix_memalign(m, b+8, int32(4), e)
	a = m.M
	if O != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		goto a
	}
	if uint32(p) < uint32(e) {
		goto p
	}
	r = e
q:
	if r == 0 {
		goto r
	}
	base.MemoryCopy(m, q, f, r)
r:
	m.Env.Free(m, f)
	a = m.M
	l = q
	goto c
k:
	if 3 < uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	K = m.Env.Posix_memalign(m, b+8, int32(4), e)
	a = m.M
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = L
t:
	if j == 0 {
		goto a
	}
	y = d << 3
	if y == 0 {
		l = j
		goto c
	}
	base.MemoryCopy(m, j, f, y)
	l = j
	goto c
s:
	N = m.Env.Malloc(m, e)
	a = m.M
	j = N
	goto t
o:
	z = m.Env.Realloc(m, f, e)
	a = m.M
	if z == 0 {
		goto a
	}
	l = z
	goto c
p:
	r = p
	goto q
}
func Fn2694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, f, v, g, i, w, x, y, j, z, A, k, l, n, B int32
	var C, o, D, E, F, G, H, I, J, K, c, p, e, q, r, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, d, s int32
	var h, ab, ac, ad, ae, af, t int32
	var ag, ah, ai int64
	u = m.G0
	b = u - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+476492, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if z&128 == 0 {
				K = Fn2695(m, g, l1)
				a = m.M
				c = K
			} else {
				A = m.G1
				k = 1
				l = *(*int32)(unsafe.Add(a, uint32(l1)))
				n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				B = *(*int32)(unsafe.Add(a, uint32(n)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l, A+209068, k)
				a = m.M
				if C != 0 {
					c = k
				} else {
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					D = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + 521948
					ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					E = Fn2695(m, g, b+16)
					a = m.M
					if E != 0 {
						c = o
					} else {
						F = m.G1
						G = *(*int32)(unsafe.Add(a, uint32(b)+16))
						H = *(*int32)(unsafe.Add(a, uint32(b)+20))
						I = *(*int32)(unsafe.Add(a, uint32(H)+12))
						J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, F+75299, 2)
						a = m.M
						c = J
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			p = 12
			e = g + p
			q = f*p + -12
			r = c
			for {
				if r&1 == 0 {
					L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if L&128 == 0 {
						Q = m.G1
						R = *(*int32)(unsafe.Add(a, uint32(l1)))
						S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						T = *(*int32)(unsafe.Add(a, uint32(S)+12))
						U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, Q+208740, 2)
						a = m.M
						if U != 0 {
							d = 1
						} else {
							V = Fn2695(m, e, l1)
							a = m.M
							d = V
						}
					} else {
						ah = *(*int64)(unsafe.Add(a, uint32(l1)))
						N = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(N)
						*(*int64)(unsafe.Add(a, uint32(b))) = ah
						O = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = O + 521948
						ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						P = Fn2695(m, e, b+16)
						a = m.M
						if P == 0 {
							W = m.G1
							X = *(*int32)(unsafe.Add(a, uint32(b)+16))
							Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
							Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
							aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, W+75299, 2)
							a = m.M
							d = aa
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				s = q + -12
				if s != 0 {
					e = e + 12
					q = s
					r = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		t = 1
	} else {
		ab = m.G1
		ac = *(*int32)(unsafe.Add(a, uint32(l1)))
		ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
		af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, ab+476493, 1)
		a = m.M
		t = af
	}
	m.G0 = b + 32
	return t
}
func Fn2695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, f, g, u, i, v, w, x, j, y, z, k, l, n, A int32
	var B, o, C, D, E, F, G, H, I, J, c, e, p, q, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, d, r, h int32
	var aa, ab, ac, ad, ae, s int32
	var af, ag, ah int64
	t = m.G0
	b = t - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = m.G1
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+476492, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if y&128 == 0 {
				J = Fn2696(m, g, l1)
				a = m.M
				c = J
			} else {
				z = m.G1
				k = 1
				l = *(*int32)(unsafe.Add(a, uint32(l1)))
				n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				A = *(*int32)(unsafe.Add(a, uint32(n)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l, z+209068, k)
				a = m.M
				if B != 0 {
					c = k
				} else {
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					C = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 521948
					af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					D = Fn2696(m, g, b+16)
					a = m.M
					if D != 0 {
						c = o
					} else {
						E = m.G1
						F = *(*int32)(unsafe.Add(a, uint32(b)+16))
						G = *(*int32)(unsafe.Add(a, uint32(b)+20))
						H = *(*int32)(unsafe.Add(a, uint32(G)+12))
						I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+75299, 2)
						a = m.M
						c = I
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 8
			p = f<<3 + -8
			q = c
			for {
				if q&1 == 0 {
					K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if K&128 == 0 {
						P = m.G1
						Q = *(*int32)(unsafe.Add(a, uint32(l1)))
						R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						S = *(*int32)(unsafe.Add(a, uint32(R)+12))
						T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, P+208740, 2)
						a = m.M
						if T != 0 {
							d = 1
						} else {
							U = Fn2696(m, e, l1)
							a = m.M
							d = U
						}
					} else {
						ag = *(*int64)(unsafe.Add(a, uint32(l1)))
						L = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(L)
						*(*int64)(unsafe.Add(a, uint32(b))) = ag
						N = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = N + 521948
						ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						O = Fn2696(m, e, b+16)
						a = m.M
						if O == 0 {
							V = m.G1
							W = *(*int32)(unsafe.Add(a, uint32(b)+16))
							X = *(*int32)(unsafe.Add(a, uint32(b)+20))
							Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
							Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, W, V+75299, 2)
							a = m.M
							d = Z
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				r = p + -8
				if r != 0 {
					e = e + 8
					p = r
					q = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		s = 1
	} else {
		aa = m.G1
		ab = *(*int32)(unsafe.Add(a, uint32(l1)))
		ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
		ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+476493, 1)
		a = m.M
		s = ae
	}
	m.G0 = b + 32
	return s
}
func Fn2699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, f, v, g, i, w, x, y, j, z, A, k, l, n, B int32
	var C, o, D, E, F, G, H, I, J, K, c, p, e, q, r, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, d, s int32
	var h, ab, ac, ad, ae, af, t int32
	var ag, ah, ai int64
	u = m.G0
	b = u - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+476492, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if z&128 == 0 {
				K = Fn3484(m, g, l1)
				a = m.M
				c = K
			} else {
				A = m.G1
				k = 1
				l = *(*int32)(unsafe.Add(a, uint32(l1)))
				n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				B = *(*int32)(unsafe.Add(a, uint32(n)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l, A+209068, k)
				a = m.M
				if C != 0 {
					c = k
				} else {
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					D = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + 521948
					ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					E = Fn3484(m, g, b+16)
					a = m.M
					if E != 0 {
						c = o
					} else {
						F = m.G1
						G = *(*int32)(unsafe.Add(a, uint32(b)+16))
						H = *(*int32)(unsafe.Add(a, uint32(b)+20))
						I = *(*int32)(unsafe.Add(a, uint32(H)+12))
						J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, F+75299, 2)
						a = m.M
						c = J
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			p = 12
			e = g + p
			q = f*p + -12
			r = c
			for {
				if r&1 == 0 {
					L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if L&128 == 0 {
						Q = m.G1
						R = *(*int32)(unsafe.Add(a, uint32(l1)))
						S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						T = *(*int32)(unsafe.Add(a, uint32(S)+12))
						U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, Q+208740, 2)
						a = m.M
						if U != 0 {
							d = 1
						} else {
							V = Fn3484(m, e, l1)
							a = m.M
							d = V
						}
					} else {
						ah = *(*int64)(unsafe.Add(a, uint32(l1)))
						N = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(N)
						*(*int64)(unsafe.Add(a, uint32(b))) = ah
						O = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = O + 521948
						ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						P = Fn3484(m, e, b+16)
						a = m.M
						if P == 0 {
							W = m.G1
							X = *(*int32)(unsafe.Add(a, uint32(b)+16))
							Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
							Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
							aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, W+75299, 2)
							a = m.M
							d = aa
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				s = q + -12
				if s != 0 {
					e = e + 12
					q = s
					r = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		t = 1
	} else {
		ab = m.G1
		ac = *(*int32)(unsafe.Add(a, uint32(l1)))
		ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
		af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, ab+476493, 1)
		a = m.M
		t = af
	}
	m.G0 = b + 32
	return t
}
func Fn2700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, f, u, g, i, v, w, x, j, y, z, k, l, n, A int32
	var B, o, C, D, E, F, G, H, I, J, c, e, p, q, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, d, r, h int32
	var aa, ab, ac, ad, ae, s int32
	var af, ag, ah int64
	t = m.G0
	b = t - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+476492, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if y&128 == 0 {
				J = Fn2697(m, g, l1)
				a = m.M
				c = J
			} else {
				z = m.G1
				k = 1
				l = *(*int32)(unsafe.Add(a, uint32(l1)))
				n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				A = *(*int32)(unsafe.Add(a, uint32(n)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l, z+209068, k)
				a = m.M
				if B != 0 {
					c = k
				} else {
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					C = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 521948
					af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					D = Fn2697(m, g, b+16)
					a = m.M
					if D != 0 {
						c = o
					} else {
						E = m.G1
						F = *(*int32)(unsafe.Add(a, uint32(b)+16))
						G = *(*int32)(unsafe.Add(a, uint32(b)+20))
						H = *(*int32)(unsafe.Add(a, uint32(G)+12))
						I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+75299, 2)
						a = m.M
						c = I
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 4
			p = f<<2 + -4
			q = c
			for {
				if q&1 == 0 {
					K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if K&128 == 0 {
						P = m.G1
						Q = *(*int32)(unsafe.Add(a, uint32(l1)))
						R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						S = *(*int32)(unsafe.Add(a, uint32(R)+12))
						T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, P+208740, 2)
						a = m.M
						if T != 0 {
							d = 1
						} else {
							U = Fn2697(m, e, l1)
							a = m.M
							d = U
						}
					} else {
						ag = *(*int64)(unsafe.Add(a, uint32(l1)))
						L = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(L)
						*(*int64)(unsafe.Add(a, uint32(b))) = ag
						N = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = N + 521948
						ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						O = Fn2697(m, e, b+16)
						a = m.M
						if O == 0 {
							V = m.G1
							W = *(*int32)(unsafe.Add(a, uint32(b)+16))
							X = *(*int32)(unsafe.Add(a, uint32(b)+20))
							Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
							Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, W, V+75299, 2)
							a = m.M
							d = Z
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				r = p + -4
				if r != 0 {
					e = e + 4
					p = r
					q = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		s = 1
	} else {
		aa = m.G1
		ab = *(*int32)(unsafe.Add(a, uint32(l1)))
		ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
		ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+476493, 1)
		a = m.M
		s = ae
	}
	m.G0 = b + 32
	return s
}
func Fn2703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, s, b, h, t, i, u, v, w, x, y, z, j, c, A, e int32
	var k, B, l, n, o, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, p, R, S, T, U, V, f, q, r, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var d int32
	var aq, ar int64
	g = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	h = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 6
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, h+209980, i)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	x = m.G2
	y = Fn302(m, b+8, h+209986, i, l0+56, x+334)
	a = m.M
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if z == g {
		goto b
	}
	d = 1
a:
	m.G0 = b + 48
	return d
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if A&128 != 0 {
		goto c
	}
	e = 1
	k = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	l = j & e
	if l != 0 {
		goto d
	}
	n = k + 75293
e:
	if l != 0 {
		goto f
	}
	o = 3
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, n, o)
	a = m.M
	if E != 0 {
		d = e
		goto a
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, F+209126, 8)
	a = m.M
	if J != 0 {
		d = e
		goto a
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, K+209496, 2)
	a = m.M
	if P != 0 {
		d = e
		goto a
	}
	Q = Fn2706(m, l0, c)
	a = m.M
	if Q != 0 {
		d = e
		goto a
	}
h:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if af&128 != 0 {
		goto i
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, ag+75474, 2)
	a = m.M
	d = ak
	goto a
c:
	p = 1
	if j&p != 0 {
		goto j
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, R+75296, 3)
	a = m.M
	if V != 0 {
		d = p
		goto a
	}
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(f)
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 521948
	aq = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	r = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	W = Fn840(m, r, q+209126, 8)
	a = m.M
	if W != 0 {
		d = f
		goto a
	}
	X = m.G1
	Y = Fn840(m, b+16, X+209496, 2)
	a = m.M
	if Y != 0 {
		d = f
		goto a
	}
	Z = Fn2706(m, l0, b+32)
	a = m.M
	if Z != 0 {
		d = f
		goto a
	}
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+75299, 2)
	a = m.M
	if ae == 0 {
		goto h
	}
	d = 1
	goto a
d:
	n = k + 208740
	goto e
f:
	o = 2
	goto g
i:
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, al+208778, 1)
	a = m.M
	d = ap
	goto a
}
func Fn2707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, g, d, v, w, e, o, h, x, y, j, z, A, B, C int32
	var D, E, F, G, k, H, I, J, K, L, N, O, p, q, P, Q int32
	var R, f, r, i, S, T, l, U, V, W, X, Y, Z, aa, ab, n int32
	var ac, ad, ae, af, ag, ah, ai, s, t, aj, ak, c int32
	var al, am int64
	u = m.G0
	b = u - 32
	m.G0 = b
	g = l0 + 4
	d = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v != d {
		goto b
	}
	w = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(o)+12))
	x = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, w+209417, 5)
	a = m.M
	if x != 0 {
		c = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if y&128 != 0 {
		goto c
	}
	j = 1
	z = m.G1
	A = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, z+75301, j)
	a = m.M
	if A != 0 {
		c = j
		goto a
	}
	B = Fn2708(m, g, l1)
	a = m.M
	if B != 0 {
		c = j
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	p = E
	q = C
d:
	P = m.G1
	Q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, q, P+209296, 1)
	a = m.M
	c = Q
a:
	m.G0 = b + 32
	return c
b:
	R = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	S = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, R+209409, 8)
	a = m.M
	if S != 0 {
		c = d
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if T&128 != 0 {
		goto e
	}
	l = 1
	U = m.G1
	V = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, U+75301, l)
	a = m.M
	if V != 0 {
		c = l
		goto a
	}
	W = Fn2709(m, g, l1)
	a = m.M
	if W != 0 {
		c = l
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	s = Z
	t = X
f:
	aj = m.G1
	ak = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, t, aj+209296, 1)
	a = m.M
	c = ak
	goto a
c:
	F = m.G1
	G = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, F+75302, 2)
	a = m.M
	if G != 0 {
		c = d
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 521948
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	I = Fn2708(m, g, b+16)
	a = m.M
	if I != 0 {
		c = k
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+75299, 2)
	a = m.M
	if O != 0 {
		c = k
		goto a
	}
	p = h
	q = e
	goto d
e:
	aa = m.G1
	ab = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, aa+75302, 2)
	a = m.M
	if ab != 0 {
		c = d
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac + 521948
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	ad = Fn2709(m, g, b+16)
	a = m.M
	if ad != 0 {
		c = n
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, ae+75299, 2)
	a = m.M
	if ai != 0 {
		c = n
		goto a
	}
	s = i
	t = f
	goto f
}
func Fn2708(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bc, b, p, bd, al, be, bf, bg, am, bh, bi, an, ao, ap, bj, bk int32
	var aq, bl, ar, n, bm, c, q, as, i, at, bn, au, av, bo, r, s int32
	var aw, bp, bq, t, ax, br, bs, u, v, bt, ay, bu, w, az, bv, bw int32
	var bx, x, y, by, aA, bz, z, aB, bA, bB, A, bC, bD, bE, bF, bG int32
	var bH, d, B, aC, j, aD, bI, aE, aF, bJ, C, D, aG, bK, bL, E int32
	var aH, bM, bN, F, G, bO, aI, bP, H, aJ, bQ, bR, bS, I, J, bT int32
	var aK, bU, K, aL, bV, bW, L, g, N, aM, aN, aO, bX, bY, bZ, aP int32
	var o, b0, e, O, aQ, k, aR, b1, aS, aT, b2, P, Q, aU, b3, b4 int32
	var R, aV, b5, b6, S, T, b7, aW, b8, U, aX, b9, ca, cb, V, W int32
	var cc, aY, cd, X, aZ, ce, cf, Y, cg, ch, ci, cj, ck, cl, f, Z int32
	var a0, l, a1, cm, a2, a3, cn, aa, ab, a4, co, cp, ac, a5, cq, cr int32
	var ad, ae, cs, a6, ct, af, a7, cu, cv, cw, ag, ah, cx, a8, cy, ai int32
	var a9, cz, cA, aj, cB, cC, cD, cE, cF, h, ba, ak, cG, cH, cI, cJ int32
	var cK, bb int32
	var cL, cM, cN int64
	bc = m.G0
	b = bc - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bd = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	am = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, be, bd+476492, 1)
	a = m.M
	if p != 0 {
		goto h
	}
	ak = am
c:
	if ak != 0 {
		bb = 1
		goto i
	}
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cK = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, cH, cG+476493, 1)
	a = m.M
	bb = cK
i:
	m.G0 = b + 48
	return bb
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	if am != 0 {
		g = 1
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bh&128 == 0 {
		goto j
	}
	bi = m.G1
	an = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, ao, bi+209068, an)
	a = m.M
	if bk != 0 {
		g = an
		goto a
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bl + 521948
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	ar = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + ar
	n = b + 32
	bm = m.G0
	c = bm - ar
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	as = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if as&33554432 != 0 {
		goto k
	}
	if as&67108864 != 0 {
		goto l
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(i) < 10 {
		r = 3
		s = i
		goto m
	}
	at = 1
	bn = m.G1
	au = 100
	av = base.I32_div_u_s(i, au)
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn+489912+(i-av*au)&255<<(uint(at)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bo)
	r = at
	s = av
m:
	if i == 0 {
		goto n
	}
	if s == 0 {
		t = r
		goto o
	}
n:
	aw = r + -1
	bp = m.G1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+489912+s<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+11+aw))) = uint8(bq)
	t = aw
o:
	ax = 1
	br = Fn789(m, n, ax, ax, 0, c+11+t, t^3)
	a = m.M
	A = br
d:
	m.G0 = c + 16
	if A != 0 {
		g = aq
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bG = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, bD, bC+75299, 2)
	a = m.M
	g = bG
a:
	if p == 1 {
		ak = g
		goto c
	}
	N = al + 1
	aM = p + -1
	aN = g
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	aO = 1
	if aN&aO != 0 {
		h = aO
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bX&128 == 0 {
		goto q
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bY)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cM
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bZ + 521948
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	aP = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + aP
	o = b + 32
	b0 = m.G0
	e = b0 - aP
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aQ&33554432 != 0 {
		goto r
	}
	if aQ&67108864 != 0 {
		goto s
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32(k) < 10 {
		P = 3
		Q = k
		goto t
	}
	aR = 1
	b1 = m.G1
	aS = 100
	aT = base.I32_div_u_s(k, aS)
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b1+489912+(k-aT*aS)&255<<(uint(aR)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(b2)
	P = aR
	Q = aT
t:
	if k == 0 {
		goto u
	}
	if Q == 0 {
		R = P
		goto v
	}
u:
	aU = P + -1
	b3 = m.G1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+489912+Q<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e+11+aU))) = uint8(b4)
	R = aU
v:
	aV = 1
	b5 = Fn789(m, o, aV, aV, 0, e+11+R, R^3)
	a = m.M
	Y = b5
e:
	m.G0 = e + 16
	if Y == 0 {
		goto w
	}
	h = 1
b:
	ba = aM + -1
	if ba != 0 {
		N = N + 1
		aM = ba
		aN = h
		goto p
	}
	ak = h
	goto c
j:
	bH = m.G0
	d = bH - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC&33554432 != 0 {
		goto x
	}
	if aC&67108864 != 0 {
		goto y
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if uint32(j) < 10 {
		C = 3
		D = j
		goto z
	}
	aD = 1
	bI = m.G1
	aE = 100
	aF = base.I32_div_u_s(j, aE)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bI+489912+(j-aF*aE)&255<<(uint(aD)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(bJ)
	C = aD
	D = aF
z:
	if j == 0 {
		goto A
	}
	if D == 0 {
		E = C
		goto B
	}
A:
	aG = C + -1
	bK = m.G1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+489912+D<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d+11+aG))) = uint8(bL)
	E = aG
B:
	aH = 1
	bM = Fn789(m, l1, aH, aH, 0, d+11+E, E^3)
	a = m.M
	L = bM
f:
	m.G0 = d + 16
	g = L
	goto a
l:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	x = 3
	y = bx
C:
	by = m.G1
	aA = 15
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by+86023+y&aA))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+x+-2))) = uint8(bz)
	z = x + -1
	aB = int32(uint32(y)>>4) & aA
	if aB != 0 {
		x = z
		y = aB
		goto C
	}
	bA = m.G1
	bB = Fn789(m, n, 1, bA+476457, 2, c+14+z+-1, 3-z)
	a = m.M
	A = bB
	goto d
k:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	u = 3
	v = bs
D:
	bt = m.G1
	ay = 15
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt+477204+v&ay))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+u+-2))) = uint8(bu)
	w = u + -1
	az = int32(uint32(v)>>4) & ay
	if az != 0 {
		u = w
		v = az
		goto D
	}
	bv = m.G1
	bw = Fn789(m, n, 1, bv+476457, 2, c+9+w+-1, 3-w)
	a = m.M
	A = bw
	goto d
y:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	I = 3
	J = bS
E:
	bT = m.G1
	aK = 15
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+86023+J&aK))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+I+-2))) = uint8(bU)
	K = I + -1
	aL = int32(uint32(J)>>4) & aK
	if aL != 0 {
		I = K
		J = aL
		goto E
	}
	bV = m.G1
	bW = Fn789(m, l1, 1, bV+476457, 2, d+14+K+-1, 3-K)
	a = m.M
	L = bW
	goto f
x:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	F = 3
	G = bN
F:
	bO = m.G1
	aI = 15
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO+477204+G&aI))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+F+-2))) = uint8(bP)
	H = F + -1
	aJ = int32(uint32(G)>>4) & aI
	if aJ != 0 {
		F = H
		G = aJ
		goto F
	}
	bQ = m.G1
	bR = Fn789(m, l1, 1, bQ+476457, 2, d+9+H+-1, 3-H)
	a = m.M
	L = bR
	goto f
w:
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, cC, cB+75299, 2)
	a = m.M
	h = cF
	goto b
q:
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, ch, cg+208740, 2)
	a = m.M
	if ck != 0 {
		h = 1
		goto b
	}
	cl = m.G0
	f = cl - 16
	m.G0 = f
	Z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a0&33554432 != 0 {
		goto G
	}
	if a0&67108864 != 0 {
		goto H
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32(l) < 10 {
		aa = 3
		ab = l
		goto I
	}
	a1 = 1
	cm = m.G1
	a2 = 100
	a3 = base.I32_div_u_s(l, a2)
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(cm+489912+(l-a3*a2)&255<<(uint(a1)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(cn)
	aa = a1
	ab = a3
I:
	if l == 0 {
		goto J
	}
	if ab == 0 {
		ac = aa
		goto K
	}
J:
	a4 = aa + -1
	co = m.G1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co+489912+ab<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f+11+a4))) = uint8(cp)
	ac = a4
K:
	a5 = 1
	cq = Fn789(m, l1, a5, a5, 0, f+11+ac, ac^3)
	a = m.M
	aj = cq
g:
	m.G0 = f + 16
	h = aj
	goto b
s:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	V = 3
	W = cb
L:
	cc = m.G1
	aY = 15
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc+86023+W&aY))))
	*(*uint8)(unsafe.Add(a, uint32(e+14+V+-2))) = uint8(cd)
	X = V + -1
	aZ = int32(uint32(W)>>4) & aY
	if aZ != 0 {
		V = X
		W = aZ
		goto L
	}
	ce = m.G1
	cf = Fn789(m, o, 1, ce+476457, 2, e+14+X+-1, 3-X)
	a = m.M
	Y = cf
	goto e
r:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	S = 3
	T = b6
M:
	b7 = m.G1
	aW = 15
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+477204+T&aW))))
	*(*uint8)(unsafe.Add(a, uint32(e+9+S+-2))) = uint8(b8)
	U = S + -1
	aX = int32(uint32(T)>>4) & aW
	if aX != 0 {
		S = U
		T = aX
		goto M
	}
	b9 = m.G1
	ca = Fn789(m, o, 1, b9+476457, 2, e+9+U+-1, 3-U)
	a = m.M
	Y = ca
	goto e
H:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ag = 3
	ah = cw
N:
	cx = m.G1
	a8 = 15
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx+86023+ah&a8))))
	*(*uint8)(unsafe.Add(a, uint32(f+14+ag+-2))) = uint8(cy)
	ai = ag + -1
	a9 = int32(uint32(ah)>>4) & a8
	if a9 != 0 {
		ag = ai
		ah = a9
		goto N
	}
	cz = m.G1
	cA = Fn789(m, l1, 1, cz+476457, 2, f+14+ai+-1, 3-ai)
	a = m.M
	aj = cA
	goto g
G:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ad = 3
	ae = cr
O:
	cs = m.G1
	a6 = 15
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs+477204+ae&a6))))
	*(*uint8)(unsafe.Add(a, uint32(f+9+ad+-2))) = uint8(ct)
	af = ad + -1
	a7 = int32(uint32(ae)>>4) & a6
	if a7 != 0 {
		ad = af
		ae = a7
		goto O
	}
	cu = m.G1
	cv = Fn789(m, l1, 1, cu+476457, 2, f+9+af+-1, 3-af)
	a = m.M
	aj = cv
	goto g
}
func Fn2709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bc, b, bd, p, al, be, bf, bg, am, bh, bi, an, ao, ap, bj, bk int32
	var aq, bl, ar, n, bm, c, q, as, i, at, bn, au, av, bo, r, s int32
	var aw, bp, bq, t, ax, br, bs, u, v, bt, ay, bu, w, az, bv, bw int32
	var bx, x, y, by, aA, bz, z, aB, bA, bB, A, bC, bD, bE, bF, bG int32
	var bH, d, B, aC, j, aD, bI, aE, aF, bJ, C, D, aG, bK, bL, E int32
	var aH, bM, bN, F, G, bO, aI, bP, H, aJ, bQ, bR, bS, I, J, bT int32
	var aK, bU, K, aL, bV, bW, L, g, N, aM, aN, aO, bX, bY, bZ, aP int32
	var o, b0, e, O, aQ, k, aR, b1, aS, aT, b2, P, Q, aU, b3, b4 int32
	var R, aV, b5, b6, S, T, b7, aW, b8, U, aX, b9, ca, cb, V, W int32
	var cc, aY, cd, X, aZ, ce, cf, Y, cg, ch, ci, cj, ck, cl, f, Z int32
	var a0, l, a1, cm, a2, a3, cn, aa, ab, a4, co, cp, ac, a5, cq, cr int32
	var ad, ae, cs, a6, ct, af, a7, cu, cv, cw, ag, ah, cx, a8, cy, ai int32
	var a9, cz, cA, aj, cB, cC, cD, cE, cF, h, ba, ak, cG, cH, cI, cJ int32
	var cK, bb int32
	var cL, cM, cN int64
	bc = m.G0
	b = bc - 48
	m.G0 = b
	bd = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	am = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, be, bd+476492, 1)
	a = m.M
	if p != 0 {
		goto h
	}
	ak = am
c:
	if ak != 0 {
		bb = 1
		goto i
	}
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cK = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, cH, cG+476493, 1)
	a = m.M
	bb = cK
i:
	m.G0 = b + 48
	return bb
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	if am != 0 {
		g = 1
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bh&128 == 0 {
		goto j
	}
	bi = m.G1
	an = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, ao, bi+209068, an)
	a = m.M
	if bk != 0 {
		g = an
		goto a
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bl + 521948
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	ar = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + ar
	n = b + 32
	bm = m.G0
	c = bm - ar
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	as = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if as&33554432 != 0 {
		goto k
	}
	if as&67108864 != 0 {
		goto l
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(i) < 10 {
		r = 3
		s = i
		goto m
	}
	at = 1
	bn = m.G1
	au = 100
	av = base.I32_div_u_s(i, au)
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn+489912+(i-av*au)&255<<(uint(at)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bo)
	r = at
	s = av
m:
	if i == 0 {
		goto n
	}
	if s == 0 {
		t = r
		goto o
	}
n:
	aw = r + -1
	bp = m.G1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+489912+s<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+11+aw))) = uint8(bq)
	t = aw
o:
	ax = 1
	br = Fn789(m, n, ax, ax, 0, c+11+t, t^3)
	a = m.M
	A = br
d:
	m.G0 = c + 16
	if A != 0 {
		g = aq
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bG = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, bD, bC+75299, 2)
	a = m.M
	g = bG
a:
	if p == 1 {
		ak = g
		goto c
	}
	N = al + 1
	aM = g
	aN = p + -1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	aO = 1
	if aM&aO != 0 {
		h = aO
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bX&128 == 0 {
		goto q
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bY)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cM
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bZ + 521948
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	aP = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + aP
	o = b + 32
	b0 = m.G0
	e = b0 - aP
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aQ&33554432 != 0 {
		goto r
	}
	if aQ&67108864 != 0 {
		goto s
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32(k) < 10 {
		P = 3
		Q = k
		goto t
	}
	aR = 1
	b1 = m.G1
	aS = 100
	aT = base.I32_div_u_s(k, aS)
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b1+489912+(k-aT*aS)&255<<(uint(aR)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(b2)
	P = aR
	Q = aT
t:
	if k == 0 {
		goto u
	}
	if Q == 0 {
		R = P
		goto v
	}
u:
	aU = P + -1
	b3 = m.G1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+489912+Q<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e+11+aU))) = uint8(b4)
	R = aU
v:
	aV = 1
	b5 = Fn789(m, o, aV, aV, 0, e+11+R, R^3)
	a = m.M
	Y = b5
e:
	m.G0 = e + 16
	if Y == 0 {
		goto w
	}
	h = 1
b:
	ba = aN + -1
	if ba != 0 {
		N = N + 1
		aM = h
		aN = ba
		goto p
	}
	ak = h
	goto c
j:
	bH = m.G0
	d = bH - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC&33554432 != 0 {
		goto x
	}
	if aC&67108864 != 0 {
		goto y
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if uint32(j) < 10 {
		C = 3
		D = j
		goto z
	}
	aD = 1
	bI = m.G1
	aE = 100
	aF = base.I32_div_u_s(j, aE)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bI+489912+(j-aF*aE)&255<<(uint(aD)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(bJ)
	C = aD
	D = aF
z:
	if j == 0 {
		goto A
	}
	if D == 0 {
		E = C
		goto B
	}
A:
	aG = C + -1
	bK = m.G1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+489912+D<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d+11+aG))) = uint8(bL)
	E = aG
B:
	aH = 1
	bM = Fn789(m, l1, aH, aH, 0, d+11+E, E^3)
	a = m.M
	L = bM
f:
	m.G0 = d + 16
	g = L
	goto a
l:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	x = 3
	y = bx
C:
	by = m.G1
	aA = 15
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by+86023+y&aA))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+x+-2))) = uint8(bz)
	z = x + -1
	aB = int32(uint32(y)>>4) & aA
	if aB != 0 {
		x = z
		y = aB
		goto C
	}
	bA = m.G1
	bB = Fn789(m, n, 1, bA+476457, 2, c+14+z+-1, 3-z)
	a = m.M
	A = bB
	goto d
k:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	u = 3
	v = bs
D:
	bt = m.G1
	ay = 15
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt+477204+v&ay))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+u+-2))) = uint8(bu)
	w = u + -1
	az = int32(uint32(v)>>4) & ay
	if az != 0 {
		u = w
		v = az
		goto D
	}
	bv = m.G1
	bw = Fn789(m, n, 1, bv+476457, 2, c+9+w+-1, 3-w)
	a = m.M
	A = bw
	goto d
y:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	I = 3
	J = bS
E:
	bT = m.G1
	aK = 15
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+86023+J&aK))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+I+-2))) = uint8(bU)
	K = I + -1
	aL = int32(uint32(J)>>4) & aK
	if aL != 0 {
		I = K
		J = aL
		goto E
	}
	bV = m.G1
	bW = Fn789(m, l1, 1, bV+476457, 2, d+14+K+-1, 3-K)
	a = m.M
	L = bW
	goto f
x:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	F = 3
	G = bN
F:
	bO = m.G1
	aI = 15
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO+477204+G&aI))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+F+-2))) = uint8(bP)
	H = F + -1
	aJ = int32(uint32(G)>>4) & aI
	if aJ != 0 {
		F = H
		G = aJ
		goto F
	}
	bQ = m.G1
	bR = Fn789(m, l1, 1, bQ+476457, 2, d+9+H+-1, 3-H)
	a = m.M
	L = bR
	goto f
w:
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, cC, cB+75299, 2)
	a = m.M
	h = cF
	goto b
q:
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, ch, cg+208740, 2)
	a = m.M
	if ck != 0 {
		h = 1
		goto b
	}
	cl = m.G0
	f = cl - 16
	m.G0 = f
	Z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a0&33554432 != 0 {
		goto G
	}
	if a0&67108864 != 0 {
		goto H
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32(l) < 10 {
		aa = 3
		ab = l
		goto I
	}
	a1 = 1
	cm = m.G1
	a2 = 100
	a3 = base.I32_div_u_s(l, a2)
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(cm+489912+(l-a3*a2)&255<<(uint(a1)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(cn)
	aa = a1
	ab = a3
I:
	if l == 0 {
		goto J
	}
	if ab == 0 {
		ac = aa
		goto K
	}
J:
	a4 = aa + -1
	co = m.G1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co+489912+ab<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f+11+a4))) = uint8(cp)
	ac = a4
K:
	a5 = 1
	cq = Fn789(m, l1, a5, a5, 0, f+11+ac, ac^3)
	a = m.M
	aj = cq
g:
	m.G0 = f + 16
	h = aj
	goto b
s:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	V = 3
	W = cb
L:
	cc = m.G1
	aY = 15
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc+86023+W&aY))))
	*(*uint8)(unsafe.Add(a, uint32(e+14+V+-2))) = uint8(cd)
	X = V + -1
	aZ = int32(uint32(W)>>4) & aY
	if aZ != 0 {
		V = X
		W = aZ
		goto L
	}
	ce = m.G1
	cf = Fn789(m, o, 1, ce+476457, 2, e+14+X+-1, 3-X)
	a = m.M
	Y = cf
	goto e
r:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	S = 3
	T = b6
M:
	b7 = m.G1
	aW = 15
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+477204+T&aW))))
	*(*uint8)(unsafe.Add(a, uint32(e+9+S+-2))) = uint8(b8)
	U = S + -1
	aX = int32(uint32(T)>>4) & aW
	if aX != 0 {
		S = U
		T = aX
		goto M
	}
	b9 = m.G1
	ca = Fn789(m, o, 1, b9+476457, 2, e+9+U+-1, 3-U)
	a = m.M
	Y = ca
	goto e
H:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ag = 3
	ah = cw
N:
	cx = m.G1
	a8 = 15
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx+86023+ah&a8))))
	*(*uint8)(unsafe.Add(a, uint32(f+14+ag+-2))) = uint8(cy)
	ai = ag + -1
	a9 = int32(uint32(ah)>>4) & a8
	if a9 != 0 {
		ag = ai
		ah = a9
		goto N
	}
	cz = m.G1
	cA = Fn789(m, l1, 1, cz+476457, 2, f+14+ai+-1, 3-ai)
	a = m.M
	aj = cA
	goto g
G:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ad = 3
	ae = cr
O:
	cs = m.G1
	a6 = 15
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs+477204+ae&a6))))
	*(*uint8)(unsafe.Add(a, uint32(f+9+ad+-2))) = uint8(ct)
	af = ad + -1
	a7 = int32(uint32(ae)>>4) & a6
	if a7 != 0 {
		ad = af
		ae = a7
		goto O
	}
	cu = m.G1
	cv = Fn789(m, l1, 1, cu+476457, 2, f+9+af+-1, 3-af)
	a = m.M
	aj = cv
	goto g
}
func Fn2724(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, H, b, c, k, h, v, I, J, K, L, N, i, w, x, O int32
	var P, Q, R, q, S, l, n, d, j, f, e, r, y, s, g, o int32
	var T, z, A, B, C, D, E, F, U, V, W, X, Y, Z, aa, ab int32
	var p int32
	var t, G int64
	u = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(k)+12))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+255)))
	if v != 255 {
		goto f
	}
	I = m.G1
	J = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, I+69335, 33)
	a = m.M
	p = J
b:
	m.G0 = b + 32
	return p
f:
	K = m.G1
	L = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, K+209284, 12)
	a = m.M
	if L != 0 {
		p = 1
		goto b
	}
	N = m.G2
	t = base.I64_extend_i32_u(N+271) << 32
	G = t | base.I64_extend_i32_u(b+14)
	i = 0
	w = u
	x = u
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	if i == 0 {
		goto h
	}
	O = m.G1
	P = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, O+208740, 2)
	a = m.M
	if P != 0 {
		goto a
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+13)
	Q = m.G1
	R = Fn306(m, c, k, Q+30910, b+16)
	a = m.M
	if R != 0 {
		goto a
	}
	q = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	l = q
	n = q
	d = w
	j = q
	f = x
c:
	e = l
	r = n
i:
	if r&1 != 0 {
		goto j
	}
	y = 255
	s = e & y
	g = s + 1
	o = base.B2i32(g&y != g)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0+s))))
	if S&255 != T {
		e = g
		r = o
		goto i
	}
	if j&1 != 0 {
		goto k
	}
	l = g
	n = o
	d = e
	j = 1
	f = e
	goto c
a:
	p = 1
	goto b
d:
	l = B
	n = C
	d = D
	j = r ^ 1
	f = E
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	aa = m.G1
	ab = Fn306(m, c, k, aa+3861, b+16)
	a = m.M
	if ab != 0 {
		goto a
	}
	goto d
m:
	W = m.G1
	X = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, W+476493, 1)
	a = m.M
	if X != 0 {
		goto a
	}
	if base.B2i32(i == v) == 0 {
		i = i + 1
		w = d
		x = f
		goto g
	}
	Y = m.G1
	Z = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, Y+209296, 1)
	a = m.M
	p = Z
	goto b
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	F = 255
	if f&F == d&F {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+15)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	U = m.G1
	V = Fn306(m, c, k, U+485, b+16)
	a = m.M
	if V != 0 {
		goto a
	}
	goto d
j:
	A = 1
	if j&A == 0 {
		goto m
	}
	B = e
	C = A
	D = d
	E = f
	goto e
k:
	z = 1
	if d&255+z == s {
		l = g
		n = o
		d = e
		j = z
		goto c
	}
	B = g
	C = o
	D = e
	E = e
	goto e
}
func Fn2787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, X, Y, aW, aX, aY, aZ, d, Z, a0, c, o, aa, a1, p int32
	var ab, a2, q, ac, ad, a3, r, ae, a4, s, af, a5, t, ag, a6, ah int32
	var ai, aj, u, v, a7, w, a8, ak, al, a9, am, x, an, k, ba, bb int32
	var ao, y, z, bc, bd, be, bf, bg, bh, ap, bi, g, A, aq, bj, B int32
	var ar, bk, C, as, bl, D, at, bm, au, av, aw, E, F, bn, G, bo int32
	var ax, ay, bp, az, H, aA, l, bq, br, aB, I, J, aC, bs, h, K int32
	var aD, bt, L, aE, bu, N, aF, bv, O, aG, bw, aH, aI, aJ, P, Q int32
	var bx, R, by, aK, aL, bz, aM, S, aN, n, bA, bB, aO, T, U, i int32
	var e, bC, aP, aQ, bD, f, bE, j, bF, bG, bH, bI, aR, aS, aT, bJ int32
	var bK, aU, bL, bM, bN, bO, bP, V, W int32
	var bQ int64
	aV = m.G0
	b = aV - 16
	m.G0 = b
	switch l1 {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	case 13:
		goto p
	case 34:
		goto q
	case 39:
		goto r
	default:
	}
	if l1 == 92 {
		goto s
	}
m:
	if uint32(l1+-32) < 95 {
		goto c
	}
	if l1&2097150 == 65438 {
		goto c
	}
	if uint32(l1) < 32 {
		goto a
	}
	if uint32(l1+-127) < 33 {
		goto a
	}
	if uint32(l1+-57344) < 6400 {
		goto a
	}
	if uint32(l1+-983040) < 65534 {
		goto a
	}
	if l1 == 32 {
		goto a
	}
	if uint32(l1+-1048576) < 65534 {
		goto a
	}
	if uint32(l1) < 133 {
		goto f
	}
	X = 0
	Y = int32(uint32(l1) >> 8)
	switch Y + -22 {
	case 0:
		goto t
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		d = X
		goto d
	case 10:
		goto u
	case 26:
		goto v
	default:
	}
	if Y != 0 {
		d = X
		goto d
	}
	aW = m.G1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+462338+l1&255))))
	d = aX
d:
	if d&1 != 0 {
		goto a
	}
	if uint32(l1) < 768 {
		goto w
	}
	Z = 0
	a0 = m.G1
	c = a0 + 80668
	if uint32(l1) < 69291 {
		goto x
	}
	o = 16
y:
	aa = o | 8
	a1 = *(*int32)(unsafe.Add(a, uint32(c+aa<<2)))
	if uint32(l1) < uint32(a1&2097151) {
		goto z
	}
	p = aa
A:
	ab = p | 4
	a2 = *(*int32)(unsafe.Add(a, uint32(c+ab<<2)))
	if uint32(l1) < uint32(a2&2097151) {
		goto B
	}
	q = ab
C:
	ac = 2
	ad = q | ac
	a3 = *(*int32)(unsafe.Add(a, uint32(c+ad<<(uint(ac)%32))))
	if uint32(l1) < uint32(a3&2097151) {
		goto D
	}
	r = ad
E:
	ae = r + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(c+ae<<2)))
	if uint32(l1) < uint32(a4&2097151) {
		goto F
	}
	s = ae
G:
	af = s + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(c+af<<2)))
	if uint32(l1) < uint32(a5&2097151) {
		goto H
	}
	t = af
I:
	ag = 2
	a6 = *(*int32)(unsafe.Add(a, uint32(c+t<<(uint(ag)%32))))
	ah = 11
	ai = a6 << (uint(ah) % 32)
	aj = l1 << (uint(ah) % 32)
	u = base.B2i32(ai == aj) + base.B2i32(uint32(ai) < uint32(aj)) + t
	v = c + u<<(uint(ag)%32)
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	w = int32(uint32(a7) >> 21)
	if 31 < uint32(u) {
		al = 779
		goto J
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ak = int32(uint32(a8) >> 21)
	if u == 0 {
		am = Z
		x = ak
		goto K
	}
	al = ak
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(v+-4)))
	am = a9 & 2097151
	x = al
K:
	if x+(w^-1) == 0 {
		z = w
		goto g
	}
	an = 0
	k = w
L:
	ba = m.G1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba+73416+k))))
	ao = an + bb
	if uint32(l1-am) < uint32(ao) {
		z = k
		goto g
	}
	y = k + 1
	if x+-1 != y {
		an = ao
		k = y
		goto L
	}
	z = y
g:
	if z&1 == 0 {
		goto h
	}
a:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aQ)
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(aQ)
	bD = m.G1
	f = bD + 477204
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(l1)>>20)))))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(bE)
	j = 15
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(l1)>>4)&j))))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bF)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(l1)>>8)&j))))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(l1)>>12)&j))))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bH)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(l1)>>16)&j))))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bI)
	aR = b + 6
	aS = int32(uint32(base.I32_clz(l1|1)) >> 2)
	aT = aR + aS
	bJ = 123
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(bJ)
	bK = 117
	*(*uint8)(unsafe.Add(a, uint32(aT+-1))) = uint8(bK)
	aU = aS + -2
	bL = 92
	*(*uint8)(unsafe.Add(a, uint32(aR+aU))) = uint8(bL)
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+6))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	bM = 125
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f+l1&j))))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(bN)
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bO)
	V = 10
	W = aU
i:
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(W)
	m.G0 = b + 16
	return
b:
	V = 2
	W = 0
	goto i
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	bP = 8796
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bP)
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	V = 129
	W = 128
	goto i
f:
	i = 1
	if uint32(l1) < 888 {
		e = i
		goto e
	}
	if uint32(l1) < 262142 {
		goto N
	}
	if l1 == 917505 {
		e = i
		goto e
	}
	if uint32(l1+-917536) < 96 {
		e = i
		goto e
	}
	if uint32(l1+-917760) < 240 {
		e = i
		goto e
	}
	if uint32(l1+-983040) < 65534 {
		e = i
		goto e
	}
	e = base.B2i32(uint32(l1+-1048576) < 65534)
e:
	aP = e
O:
	if aP != 0 {
		goto c
	}
	goto a
h:
	ap = 0
	bi = m.G1
	g = bi + 80976
	if uint32(l1) < 65024 {
		goto P
	}
	A = 6
Q:
	aq = A + 3
	bj = *(*int32)(unsafe.Add(a, uint32(g+aq<<2)))
	if uint32(l1) < uint32(bj&2097151) {
		goto R
	}
	B = aq
S:
	ar = B + 1
	bk = *(*int32)(unsafe.Add(a, uint32(g+ar<<2)))
	if uint32(l1) < uint32(bk&2097151) {
		goto T
	}
	C = ar
U:
	as = C + 1
	bl = *(*int32)(unsafe.Add(a, uint32(g+as<<2)))
	if uint32(l1) < uint32(bl&2097151) {
		goto V
	}
	D = as
W:
	at = 2
	bm = *(*int32)(unsafe.Add(a, uint32(g+D<<(uint(at)%32))))
	au = 11
	av = bm << (uint(au) % 32)
	aw = l1 << (uint(au) % 32)
	E = base.B2i32(av == aw) + base.B2i32(uint32(av) < uint32(aw)) + D
	F = g + E<<(uint(at)%32)
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	G = int32(uint32(bn) >> 21)
	if 10 < uint32(E) {
		ay = 35
		goto X
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ax = int32(uint32(bo) >> 21)
	if E == 0 {
		az = ap
		H = ax
		goto Y
	}
	ay = ax
X:
	bp = *(*int32)(unsafe.Add(a, uint32(F+-4)))
	az = bp & 2097151
	H = ay
Y:
	if H+(G^-1) == 0 {
		J = G
		goto j
	}
	aA = 0
	l = G
Z:
	bq = m.G1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+74490+l))))
	aB = aA + br
	if uint32(l1-az) < uint32(aB) {
		J = l
		goto j
	}
	I = l + 1
	if H+-1 != I {
		aA = aB
		l = I
		goto Z
	}
	J = I
j:
	if J&1 != 0 {
		goto a
	}
	aC = 0
	bs = m.G1
	h = bs + 81024
	if uint32(l1) < 69821 {
		goto aa
	}
	K = 5
ab:
	aD = K + 3
	bt = *(*int32)(unsafe.Add(a, uint32(h+aD<<2)))
	if uint32(l1) < uint32(bt&2097151) {
		goto ac
	}
	L = aD
ad:
	aE = L + 1
	bu = *(*int32)(unsafe.Add(a, uint32(h+aE<<2)))
	if uint32(l1) < uint32(bu&2097151) {
		goto ae
	}
	N = aE
af:
	aF = N + 1
	bv = *(*int32)(unsafe.Add(a, uint32(h+aF<<2)))
	if uint32(l1) < uint32(bv&2097151) {
		goto ag
	}
	O = aF
ah:
	aG = 2
	bw = *(*int32)(unsafe.Add(a, uint32(h+O<<(uint(aG)%32))))
	aH = 11
	aI = bw << (uint(aH) % 32)
	aJ = l1 << (uint(aH) % 32)
	P = base.B2i32(aI == aJ) + base.B2i32(uint32(aI) < uint32(aJ)) + O
	Q = h + P<<(uint(aG)%32)
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = int32(uint32(bx) >> 21)
	if 9 < uint32(P) {
		aL = 43
		goto ai
	}
	by = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aK = int32(uint32(by) >> 21)
	if P == 0 {
		aM = aC
		S = aK
		goto aj
	}
	aL = aK
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(Q+-4)))
	aM = bz & 2097151
	S = aL
aj:
	if S+(R^-1) == 0 {
		U = R
		goto k
	}
	aN = 0
	n = R
ak:
	bA = m.G1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA+74525+n))))
	aO = aN + bB
	if uint32(l1-aM) < uint32(aO) {
		U = n
		goto k
	}
	T = n + 1
	if S+-1 != T {
		aN = aO
		n = T
		goto ak
	}
	U = T
k:
	if U&1 != 0 {
		goto a
	}
	goto f
w:
	if uint32(l1) < 173 {
		goto f
	}
	goto h
q:
	if l3 != 0 {
		goto M
	}
	goto c
r:
	if l2 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	bh = 10076
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bh)
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	bg = 12380
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bg)
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	bf = 29276
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bf)
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	be = 29788
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(be)
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	bd = 28252
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bd)
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	bc = 23644
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bc)
	goto b
u:
	aY = m.G1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+462338+l1&255))))
	d = int32(uint32(aZ&2) >> 1)
	goto d
v:
	d = base.B2i32(l1 == 12288)
	goto d
t:
	d = base.B2i32(l1 == 5760)
	goto d
x:
	o = Z
	goto y
z:
	p = o
	goto A
B:
	q = p
	goto C
D:
	r = q
	goto E
F:
	s = r
	goto G
H:
	t = s
	goto I
P:
	A = ap
	goto Q
R:
	B = A
	goto S
T:
	C = B
	goto U
V:
	D = C
	goto W
aa:
	K = aC
	goto ab
ac:
	L = K
	goto ad
ae:
	N = L
	goto af
ag:
	O = N
	goto ah
N:
	bC = Fn2793(m, l1)
	a = m.M
	aP = bC ^ 1
	goto O
}
func Fn2852(m *base.Module, l0 int32) {
	a := m.M
	var I, b, g, n, J, u, d, v, f, k, h, w, o, e, p, x int32
	var K, L, N, j, y, O, q, r, z, l, A, P, i, Q, B, R int32
	var C, D, E, F, s, t, S, c, G, T int32
	var H int64
	I = m.G0
	b = I - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if uint32(g) < 60 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = n
	v = l0 + 4
	f = J
	k = base.I32_clz(n)
	h = g
h:
	w = 32 - k
	o = int32(1) << (uint(w) % 32)
	if uint32(o) < uint32(d) {
		goto i
	}
	if uint32(d) < 32 {
		goto j
	}
	if o == h {
		goto b
	}
	if 268435455 < uint32(d) {
		goto d
	}
	e = int32(8) << (uint(w) % 32)
	if 2147483644 < uint32(e) {
		goto d
	}
	if uint32(g) < 60 {
		goto k
	}
	if 536870911 < uint32(h) {
		goto d
	}
	p = h << 3
	if uint32(p) < 2147483645 {
		goto l
	}
d:
	x = m.G1
	Fn217(m, x+202154, 35, x+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	s = m.G1
	t = 8
	S = m.G0
	c = S - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s + 523144
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + t
	G = m.G2
	H = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(G+28)<<(uint(H)%64) | base.I64_extend_i32_u(c+t)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(G+t)<<(uint(H)%64) | base.I64_extend_i32_u(c)
	T = m.G1
	Fn217(m, T+3518, c+16, s+523712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
m:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	E = d << 3
	if E == D {
		goto n
	}
	base.MemoryCopy(m, v, f, E)
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = d
	F = h << 3
	if 536870911 < uint32(h) {
		goto e
	}
	if 2147483645 <= uint32(F) {
		goto e
	}
	m.Env.Free(m, f)
	a = m.M
	goto b
i:
	C = m.G1
	Fn217(m, C+202760, 65, C+524004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = m.G1
	P = m.G0
	i = P - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 202154
	Q = m.G2
	B = 8
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(Q+B)<<32 | base.I64_extend_i32_u(i)
	R = m.G1
	Fn217(m, R+3861, i+B, A+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = l0 + 4
	d = g
	v = u
	f = u
	k = base.I32_clz(g)
	h = 59
	goto h
j:
	if 60 <= uint32(g) {
		goto m
	}
	goto b
a:
	Fn2748(m, e, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
l:
	if 3 < uint32(k) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	O = m.Env.Posix_memalign(m, b+8, int32(4), e)
	a = m.M
	if O != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		goto a
	}
	if uint32(p) < uint32(e) {
		goto p
	}
	r = e
q:
	if r == 0 {
		goto r
	}
	base.MemoryCopy(m, q, f, r)
r:
	m.Env.Free(m, f)
	a = m.M
	l = q
	goto c
k:
	if 3 < uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	K = m.Env.Posix_memalign(m, b+8, int32(4), e)
	a = m.M
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = L
t:
	if j == 0 {
		goto a
	}
	y = d << 3
	if y == 0 {
		l = j
		goto c
	}
	base.MemoryCopy(m, j, f, y)
	l = j
	goto c
s:
	N = m.Env.Malloc(m, e)
	a = m.M
	j = N
	goto t
o:
	z = m.Env.Realloc(m, f, e)
	a = m.M
	if z == 0 {
		goto a
	}
	l = z
	goto c
p:
	r = p
	goto q
}
func Fn2858(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, l, h, n, o, p, B, u, al, C, am, an, ao, D, E, F int32
	var ap, aq, G, f, j, i, w, H, I, J, ar, as, x, K, L, v int32
	var N, O, g, b, at, e, au, P, av, Q, aw, ax, R, ay, az, aA int32
	var aB, aC, q, aD, aE, S, T, aF, aG, U, aH, aI, V, W, c, aJ int32
	var X, Y, aK, aL, aM, aN, aO, aP, aQ, Z, aa, r, aR, s, aS, ab int32
	var aT, y, ac, ad, ae, af, aU, aV, z, aW, ag, ah, aX, ai, A, aY int32
	var aZ, aj, k, a0, t, a1, a2, a3, ak, a4, a5 int32
	d = l1 + 88
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if uint32(l) < 4 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	n = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	o = n & 255
	if -1 < n {
		goto l
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if 29 < uint32((n+62)&255) {
		goto m
	}
	B = base.I32_extend8_s(p)
	if -64 <= B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = l + -2
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = h + 2
	b = n&31<<6 | B&63
d:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if uint32(b) < uint32(at) {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if e == 0 {
		goto g
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+144)))
	P = b + -65438
	if 1 < uint32(P) {
		goto o
	}
	if au&1 != 0 {
		goto p
	}
o:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if av != 0 {
		goto q
	}
	Q = 65535
r:
	if uint32(b) <= uint32(Q) {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(aw) <= uint32(b) {
		goto t
	}
	ax = Fn2837(m, e, b)
	a = m.M
	q = ax
e:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(q) < uint32(aE) {
		goto u
	}
	S = e
v:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
h:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aH == -1 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aI != -1 {
		goto i
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+145)))
	if V == 1 {
		goto k
	}
	switch V {
	default:
	case 1:
		goto x
	case 2:
		goto y
	}
i:
	return
y:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 65533
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
x:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if aJ != 0 {
		goto z
	}
	X = 65535
A:
	if uint32(X) < uint32(b) {
		goto B
	}
	Y = int32(uint32(b) >> 6)
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(Y) < uint32(aK) {
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = aL + -1
f:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(t) < uint32(a3) {
		goto D
	}
	ak = c
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a4
	return
n:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto i
c:
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f != 0 {
		goto G
	}
	g = -1
a:
	if g == -1 {
		goto F
	}
	b = g
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = l + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = h + 1
	b = o
	goto d
m:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if 4294967279 < uint32(n) {
		goto H
	}
	al = m.G1
	C = al + 476800
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C+o)+128)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(C+p))))
	if am&an|int32(uint32(u&192)>>6) != 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = l + -3
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = h + 3
	b = p<<6&4032 | o<<12&61440 | u&63
	goto d
H:
	ao = m.G1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	E = 192
	F = ao + 476800
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(F+o)+128)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(F+p))))
	if D&E<<2|(ap&aq|int32(uint32(u&E)>>6)) != 514 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = l + -4
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = h + 4
	G = 63
	b = u&G<<6 | D&G | (p<<12&258048 | o<<18&1835008)
	goto d
G:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	i = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if -1 < i {
		goto I
	}
	if f == 1 {
		goto J
	}
	if 204 < uint32((i+11)&255) {
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	g = 65533
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f + -1
	g = 65533
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	g = i & 255
	goto a
K:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	H = i + 32
	if uint32(H&255) <= 20 {
		goto M
	}
	x = 128
	K = 191
N:
	L = 255
	if uint32((K-x)&L) < uint32((w-x)&L) {
		goto L
	}
	v = j + 2
	if uint32(i) < 4294967264 {
		goto O
	}
	if f != 2 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	g = 65533
	goto a
M:
	I = m.G1
	J = H & 255
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(I+492520+J))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(I+492499+J))))
	x = ar
	K = as
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f + -2
	g = i&31<<6 | w&63
	goto a
P:
	N = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if -65 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f + -3
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 3
	if !(4294967280 <= uint32(i)) {
		O = 63
		g = w&O<<6 | i&15<<12 | N&O
		goto a
	}
R:
	g = 65533
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f + -2
	goto R
p:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 55304
	if P != 0 {
		goto S
	}
	U = 12441
T:
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	goto h
t:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = aC + -2
	goto e
s:
	R = int32(uint32(b) >> 6)
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(R) < uint32(ay) {
		goto U
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = az + -1
	goto e
q:
	Q = 4095
	goto r
U:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA+R<<1))))
	q = b&63 + aB
	goto e
w:
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	goto h
u:
	S = aD + q<<2
	goto v
S:
	U = 12442
	goto T
B:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(aO) <= uint32(b) {
		goto V
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if aP != 0 {
		goto W
	}
	Z = 1020
X:
	aa = int32(uint32(b)>>14) + Z
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aa) < uint32(r) {
		goto Y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = aR + -1
b:
	t = k
	goto f
z:
	X = 4095
	goto A
C:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aM+Y<<1))))
	t = b&63 + aN
	goto f
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = a0 + -2
	goto f
j:
	k = aj + b&15
	goto b
Z:
	A = 1
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(s+z<<(uint(A)%32)))))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(s+ah<<(uint(A)%32)))))
	aj = aY<<(uint(ag<<(uint(A)%32)+2)%32)&196608 | aZ
	goto j
aa:
	ai = m.G1
	Fn296(m, ai+201183, 93, ai+523624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(aQ) <= uint32(b) {
		goto aa
	}
	Z = 64
	goto X
Y:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(s+aa<<1))))
	ab = int32(uint32(b)>>9)&31 + aS
	if !(uint32(ab) < uint32(r)) {
		aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
		k = aT + -1
		goto b
	}
	y = int32(uint32(b) >> 4)
	ac = y & 31
	ad = int32(*(*int16)(unsafe.Add(a, uint32(s+ab<<1))))
	ae = ad & 65535
	if ad < 0 {
		goto ab
	}
	af = ac + ae
	if uint32(af) < uint32(r) {
		goto ac
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = aU + -1
	goto b
ab:
	z = int32(uint32(ac)>>3) | y&24 + ae&32767
	if uint32(z) < uint32(r) {
		goto ad
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = aW + -1
	goto b
ac:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(s+af<<1))))
	aj = aV
	goto j
ad:
	ag = y & 7
	ah = ag + z + 1
	if uint32(ah) < uint32(r) {
		goto Z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = aX + -1
	goto b
D:
	ak = a2 + t<<2
	goto E
}
func Fn2935(m *base.Module, l0 int32) {
	a := m.M
	var I, b, g, n, J, u, d, v, f, k, h, w, o, e, p, x int32
	var K, L, N, j, y, O, q, r, z, l, A, P, i, Q, B, R int32
	var C, D, E, F, s, t, S, c, G, T int32
	var H int64
	I = m.G0
	b = I - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(g) < 9 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = n
	v = l0 + 4
	f = J
	k = base.I32_clz(n)
	h = g
h:
	w = 32 - k
	o = int32(1) << (uint(w) % 32)
	if uint32(o) < uint32(d) {
		goto i
	}
	if uint32(d) < 8 {
		goto j
	}
	if o == h {
		goto b
	}
	if 536870911 < uint32(d) {
		goto d
	}
	e = int32(4) << (uint(w) % 32)
	if 2147483644 < uint32(e) {
		goto d
	}
	if uint32(g) < 9 {
		goto k
	}
	if 1073741823 < uint32(h) {
		goto d
	}
	p = h << 2
	if uint32(p) < 2147483645 {
		goto l
	}
d:
	x = m.G1
	Fn217(m, x+202154, 35, x+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	s = m.G1
	t = 8
	S = m.G0
	c = S - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s + 523696
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + t
	G = m.G2
	H = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(G+28)<<(uint(H)%64) | base.I64_extend_i32_u(c+t)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(G+t)<<(uint(H)%64) | base.I64_extend_i32_u(c)
	T = m.G1
	Fn217(m, T+3518, c+16, s+523712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
m:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	E = d << 2
	if E == D {
		goto n
	}
	base.MemoryCopy(m, v, f, E)
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	F = h << 2
	if 1073741823 < uint32(h) {
		goto e
	}
	if 2147483645 <= uint32(F) {
		goto e
	}
	m.Env.Free(m, f)
	a = m.M
	goto b
i:
	C = m.G1
	Fn217(m, C+202760, 65, C+524004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = m.G1
	P = m.G0
	i = P - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 202154
	Q = m.G2
	B = 8
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(Q+B)<<32 | base.I64_extend_i32_u(i)
	R = m.G1
	Fn217(m, R+3861, i+B, A+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = l0 + 4
	d = g
	v = u
	f = u
	k = base.I32_clz(g)
	h = 8
	goto h
j:
	if 9 <= uint32(g) {
		goto m
	}
	goto b
a:
	Fn2748(m, e, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
l:
	if 2 < uint32(k) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	O = m.Env.Posix_memalign(m, b+8, int32(4), e)
	a = m.M
	if O != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		goto a
	}
	if uint32(p) < uint32(e) {
		goto p
	}
	r = e
q:
	if r == 0 {
		goto r
	}
	base.MemoryCopy(m, q, f, r)
r:
	m.Env.Free(m, f)
	a = m.M
	l = q
	goto c
k:
	if 2 < uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	K = m.Env.Posix_memalign(m, b+8, int32(4), e)
	a = m.M
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = L
t:
	if j == 0 {
		goto a
	}
	y = d << 2
	if y == 0 {
		l = j
		goto c
	}
	base.MemoryCopy(m, j, f, y)
	l = j
	goto c
s:
	N = m.Env.Malloc(m, e)
	a = m.M
	j = N
	goto t
o:
	z = m.Env.Realloc(m, f, e)
	a = m.M
	if z == 0 {
		goto a
	}
	l = z
	goto c
p:
	r = p
	goto q
}
func Fn2985(m *base.Module, l0 int32) {
	a := m.M
	var I, b, g, n, J, u, d, v, f, k, h, w, o, e, p, x int32
	var K, L, N, j, y, O, q, r, z, l, A, P, i, Q, B, R int32
	var C, D, E, F, s, t, S, c, G, T int32
	var H int64
	I = m.G0
	b = I - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if uint32(g) < 9 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = n
	v = l0 + 4
	f = J
	k = base.I32_clz(n)
	h = g
h:
	w = 32 - k
	o = int32(1) << (uint(w) % 32)
	if uint32(o) < uint32(d) {
		goto i
	}
	if uint32(d) < 8 {
		goto j
	}
	if o == h {
		goto b
	}
	if 134217727 < uint32(d) {
		goto d
	}
	e = int32(16) << (uint(w) % 32)
	if 2147483644 < uint32(e) {
		goto d
	}
	if uint32(g) < 9 {
		goto k
	}
	if 268435455 < uint32(h) {
		goto d
	}
	p = h << 4
	if uint32(p) < 2147483645 {
		goto l
	}
d:
	x = m.G1
	Fn217(m, x+202154, 35, x+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	s = m.G1
	t = 8
	S = m.G0
	c = S - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s + 523696
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + t
	G = m.G2
	H = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(G+28)<<(uint(H)%64) | base.I64_extend_i32_u(c+t)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(G+t)<<(uint(H)%64) | base.I64_extend_i32_u(c)
	T = m.G1
	Fn217(m, T+3518, c+16, s+523712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
m:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	E = d << 4
	if E == D {
		goto n
	}
	base.MemoryCopy(m, v, f, E)
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = d
	F = h << 4
	if 268435455 < uint32(h) {
		goto e
	}
	if 2147483645 <= uint32(F) {
		goto e
	}
	m.Env.Free(m, f)
	a = m.M
	goto b
i:
	C = m.G1
	Fn217(m, C+202760, 65, C+524004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = m.G1
	P = m.G0
	i = P - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 202154
	Q = m.G2
	B = 8
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(Q+B)<<32 | base.I64_extend_i32_u(i)
	R = m.G1
	Fn217(m, R+3861, i+B, A+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = l0 + 4
	d = g
	v = u
	f = u
	k = base.I32_clz(g)
	h = 8
	goto h
j:
	if 9 <= uint32(g) {
		goto m
	}
	goto b
a:
	Fn2748(m, e, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
l:
	if 4 < uint32(k) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	O = m.Env.Posix_memalign(m, b+8, int32(4), e)
	a = m.M
	if O != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		goto a
	}
	if uint32(p) < uint32(e) {
		goto p
	}
	r = e
q:
	if r == 0 {
		goto r
	}
	base.MemoryCopy(m, q, f, r)
r:
	m.Env.Free(m, f)
	a = m.M
	l = q
	goto c
k:
	if 4 < uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	K = m.Env.Posix_memalign(m, b+8, int32(4), e)
	a = m.M
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = L
t:
	if j == 0 {
		goto a
	}
	y = d << 4
	if y == 0 {
		l = j
		goto c
	}
	base.MemoryCopy(m, j, f, y)
	l = j
	goto c
s:
	N = m.Env.Malloc(m, e)
	a = m.M
	j = N
	goto t
o:
	z = m.Env.Realloc(m, f, e)
	a = m.M
	if z == 0 {
		goto a
	}
	l = z
	goto c
p:
	r = p
	goto q
}
func Fn3004(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, r, s, t, x, y, z, j, A, B, C, D, E, F, G int32
	var h, H, I, J, K, k, u, L, ad, l, n, ae, N, O, af, e int32
	var ag, ah, P, g, d, o, v, Q, R, p, q, S, ai, f, aj int32
	var i, T, U, ak, V, W, al, X, Y, w, Z, am, aa, ab, ac int64
	if l2 == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(l2) < 65536 {
		goto e
	}
	if b == 0 {
		goto c
	}
	i = base.I64_extend_i32_u(l2)
	r = b << 2
	s = r + -4
	if s != 0 {
		goto f
	}
	J = c + r
	Z = 0
g:
	K = J + -4
	am = int64(*(*uint32)(unsafe.Add(a, uint32(K))))
	aa = Z<<32 | am
	ab = base.I64_div_u_s(aa, i)
	*(*uint32)(unsafe.Add(a, uint32(K))) = uint32(ab)
	ac = aa - ab*i
h:
	k = base.I32_wrap_i64(ac)
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = b << 2
	ad = *(*int32)(unsafe.Add(a, uint32(c+L+-4)))
	if ad != 0 {
		g = u
		d = b
		o = k
		goto a
	}
	l = L
	n = b & 1073741823
j:
	if l != 0 {
		goto k
	}
	g = u
	d = 0
	o = k
a:
	if uint32(d) < uint32(int32(uint32(g)>>2)) {
		goto l
	}
	p = g
	q = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	return
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = 0
	g = ah
	d = P
	o = P
	goto a
d:
	O = m.G1
	af = m.G0
	e = af - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 51
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O + 203691
	ag = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = O + 525276
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = 0
	G = (int32(uint32(s)>>2) + 1) & 2147483646
	h = c + r + -8
m:
	H = h + 4
	U = 32
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	V = T<<(uint(U)%64) | ak
	W = base.I64_div_u_s(V, i)
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(W)
	al = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	X = (V-W*i)<<(uint(U)%64) | al
	Y = base.I64_div_u_s(X, i)
	*(*uint32)(unsafe.Add(a, uint32(h))) = uint32(Y)
	w = X - Y*i
	I = G + -2
	if I != 0 {
		T = w
		G = I
		h = h + -8
		goto m
	}
	if s&4 != 0 {
		ac = w
		goto h
	}
	J = h
	Z = w
	goto g
e:
	if b == 0 {
		goto c
	}
	t = b << 2
	x = 0
n:
	y = c + -4 + t
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	j = 16
	A = int32(uint32(z) >> (uint(j) % 32))
	B = base.I32_div_u_s(A|x<<(uint(j)%32), l2)
	C = (A-B*l2)<<(uint(j)%32) | z&65535
	D = base.I32_div_u_s(C, l2)
	*(*int32)(unsafe.Add(a, uint32(y))) = D | B<<(uint(j)%32)
	E = C - D*l2
	F = t + -4
	if F != 0 {
		t = F
		x = E
		goto n
	}
	k = E
	goto i
o:
	if uint32(n) < uint32(b) {
		goto p
	}
	N = b
q:
	g = u
	d = N
	o = k
	goto a
k:
	ae = *(*int32)(unsafe.Add(a, uint32(c+-4+l)))
	if ae == 0 {
		l = l + -4
		n = n + -1
		goto j
	}
	goto o
p:
	N = n
	goto q
r:
	Fn194(m, 4, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	S = m.G1
	ai = m.G0
	f = ai - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S + 208000
	aj = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = S + 530776
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2772(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if uint32(g) < uint32(d) {
		goto s
	}
	v = 0
	if g == v {
		p = v
		q = c
		goto b
	}
	if d == 0 {
		m.Env.Free(m, c)
		a = m.M
		p = v
		q = 4
		goto b
	}
	Q = d << 2
	R = m.Env.Realloc(m, c, Q)
	a = m.M
	if R == 0 {
		goto r
	}
	p = d
	q = R
	goto b
}
func Fn3007(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, n, g, w, x, o, y, i, h, z, A, B, C, D, E int32
	var F, G, H, p, I, q, r, J, K, L, N, O, P, Q, R, j int32
	var S, T, s, t, aa, U, ab, c, ac, V, ad, k, l, ae, u, d int32
	var v, W, X, Y, af, e, ag, Z int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) < uint32(l2) {
		goto f
	}
	f = l2
g:
	n = f << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto a
	}
	w = 0
	if f == 1 {
		r = w
		J = w
		goto h
	}
	x = 0
	o = x
	y = x
	i = l1
	h = g
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = z - A
	*(*int32)(unsafe.Add(a, uint32(h))) = B - o
	C = 4
	D = h + C
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(i+C)))
	G = E - F
	H = base.B2i32(uint32(z) < uint32(A)) | base.B2i32(uint32(B) < uint32(o))
	*(*int32)(unsafe.Add(a, uint32(D))) = G - H
	p = base.B2i32(uint32(E) < uint32(F)) | base.B2i32(uint32(G) < uint32(H))
	I = 8
	q = y + 2
	if f&-2 != q {
		o = p
		y = q
		i = i + I
		h = h + I
		goto i
	}
	if f&1 == 0 {
		goto j
	}
	r = p
	J = q
h:
	K = J << 2
	L = g + K
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	P = N - O
	*(*int32)(unsafe.Add(a, uint32(L))) = P - r
	if uint32(N) < uint32(O) {
		goto b
	}
	if uint32(P) < uint32(r) {
		goto b
	}
a:
	s = l1 + n
	t = l2<<2 - n
k:
	if t == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if aa == 0 {
		s = s + 4
		t = t + -4
		goto k
	}
d:
	U = m.G1
	ab = m.G0
	c = ab - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U + 203602
	ac = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U + 524844
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = b
	goto g
l:
	if b != 0 {
		goto m
	}
	d = 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(int32(uint32(v)>>2)) <= uint32(d) {
		goto e
	}
	if uint32(v) < uint32(d) {
		goto n
	}
	if v == 0 {
		goto e
	}
	if d != 0 {
		goto o
	}
	m.Env.Free(m, g)
	a = m.M
	Z = 4
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	return
b:
	if uint32(b) <= uint32(l2) {
		goto d
	}
	Q = 2
	R = b<<(uint(Q)%32) - f<<(uint(Q)%32)
	j = g + n
q:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = S + -1
	if S != 0 {
		goto a
	}
	T = R + -4
	if T == 0 {
		goto d
	}
	R = T
	j = j + 4
	goto q
j:
	if p == 0 {
		goto a
	}
	goto b
m:
	V = b << 2
	ad = *(*int32)(unsafe.Add(a, uint32(g+V+-4)))
	if ad != 0 {
		d = b
		goto c
	}
	k = b & 1073741823
	l = V
r:
	if l != 0 {
		goto s
	}
	u = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	d = u
	goto c
u:
	if uint32(b) < uint32(k) {
		d = b
		goto c
	}
	u = k
	goto t
s:
	ae = *(*int32)(unsafe.Add(a, uint32(g+-4+l)))
	if ae == 0 {
		k = k + -1
		l = l + -4
		goto r
	}
	goto u
e:
	return
n:
	Y = m.G1
	af = m.G0
	e = af - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Y + 208000
	ag = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Y + 530776
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	W = d << 2
	X = m.Env.Realloc(m, g, W)
	a = m.M
	if X != 0 {
		Z = X
		goto p
	}
	Fn194(m, 4, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3084(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, n, c, d, e, o, f, g, p, h, b, q, i int32
	var r, s, t, u int64
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if j == 3 {
		goto b
	}
	k = Fn615(m, l1)
	a = m.M
	c = k
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = o
d:
	g = 0
	p = m.G0
	h = 48
	b = p - h
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(g)
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(q)
	Fn3039(m, b+36, b+47)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + h
	return
a:
	i = m.G1
	Fn217(m, i+211340, 81, i+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l != 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if n != 0 {
		goto a
	}
	c = l1 + 24
	goto c
}
func Fn3158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var B, b, C, q, D, E, d, j, F, G, e, f, H, I, J, K int32
	var r, s, L, k, l, n, g, o, N, p, t, u, v, w, O, P int32
	var h, i, x, y, z, Q, c, R int32
	var A int64
	B = m.G0
	b = B - 64
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(q) <= uint32(l4) {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = int32(*(*int8)(unsafe.Add(a, uint32(D+l4))))
	if E <= -65 {
		goto c
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 64
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	x = m.G2
	y = 32
	A = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(x+y)<<(uint(A)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(x+358)<<(uint(A)%64) | base.I64_extend_i32_u(b+36)
	z = m.G1
	Q = m.G0
	c = Q - y
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z + 1606
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z + 526796
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
e:
	O = m.G1
	P = m.G1
	Fn296(m, P+76355, 43, O+527624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k = e + 1
	l = l2
	n = l3
	g = l4
	o = e
m:
	if uint32(d) <= uint32(g) {
		goto n
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(j+g))))
	if -65 < N {
		h = l
		i = n
		goto a
	}
o:
	if k == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	p = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	if o == s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	Fn3159(m, b+48, K, J, b+8, I, H)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if u == 2 {
		goto p
	}
	if u != 1 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = k + 1
	l = t
	n = v
	g = v
	o = p
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
j:
	if l4 == q {
		goto k
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(d) < uint32(f) {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l5)))
	r = f + 1
	if uint32(r) < uint32(e) {
		goto r
	}
	s = r
s:
	goto l
q:
	if uint32(l4) < uint32(d) {
		goto t
	}
	if l4 != d {
		goto g
	}
	h = l2
	i = l3
	goto a
r:
	s = e
	goto s
g:
	if e == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 1
	goto d
t:
	L = int32(*(*int8)(unsafe.Add(a, uint32(j+l4))))
	if -65 < L {
		h = l2
		i = l3
		goto a
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	w = 2
	goto h
f:
	w = 0
	goto h
n:
	if g == d {
		h = l
		i = n
		goto a
	}
	goto o
	goto f
}
func Fn3175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bP, d, bQ, b, e, f, bR, q, l, bS, r, h, s, n, af, t int32
	var ag, I, J, u, ah, i, v, c, bT, w, o, bU, x, j, y, p int32
	var ai, z, aj, K, L, A, ak, k, B, N, al, C, am, O, bV, bW int32
	var bX, an, P int32
	var Q, R, ao, bY, S, bZ, T, b0, ap, b1, U, b2, b3, aq, ar, as int64
	var b4, at, au, av, aw, ax, ay, b5, b6, b7, b8, V, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, b9, W, ca, X int64
	var cb, aP, cc, Y, cd, Z, ce, aQ, cf, aa, cg, ch, aR, aS, aT, ci int64
	var aU, aV, aW, aX, aY, aZ, cj, ck, cl, cm, ab, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, cn, ac, co, ad, cp int64
	var bg, cq, cr, bh, cs, bi, D, ct, bj, bk, E, bl, cu, bm, g, bn int64
	var bo, F, bp, bq, br, bs, G, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, ae, bM, bN, H, bO int64
	_, _ = bS, bU
	bP = m.G0
	d = bP - 80
	m.G0 = d
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bQ != 0 {
		goto b
	}
	P = 0
a:
	m.G0 = d + 80
	return P
b:
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ao
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = R
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = R ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = R ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Q ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Q ^ 8317987319222330741
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l2
	b = d + 8
	e = d + 76
	f = 4
	bR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bR + f
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q != 0 {
		goto c
	}
	n = 0
d:
	af = f - n
	t = af & 7
	ag = af & -8
	if uint32(ag) <= uint32(n) {
		u = n
		goto e
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)))
	I = n
	V = b6
	az = b5
	aA = b7
	aB = b8
f:
	aC = *(*int64)(unsafe.Add(a, uint32(e+I)))
	aD = aA ^ aC
	aE = az + aD
	aF = V + aB
	aG = base.I64_rotl(V, int64(13)) ^ aF
	aH = aE + aG
	aI = aH ^ base.I64_rotl(aG, int64(17))
	aJ = aE ^ base.I64_rotl(aD, int64(16))
	aK = 32
	aL = aJ + base.I64_rotl(aF, aK)
	aM = base.I64_rotl(aJ, int64(21)) ^ aL
	aN = base.I64_rotl(aH, aK)
	aO = aL ^ aC
	J = I + 8
	if uint32(J) < uint32(ag) {
		I = J
		V = aI
		az = aN
		aA = aM
		aB = aO
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	u = J
e:
	ah = 4
	if uint32(ah) <= uint32(t) {
		goto g
	}
	i = 0
	W = 0
h:
	if uint32(t) <= uint32(i|1) {
		v = i
		X = W
		goto i
	}
	ca = int64(*(*uint16)(unsafe.Add(a, uint32(e+u+i))))
	v = i | 2
	X = ca<<(uint(base.I64_extend_i32_u(i<<3))%64) | W
i:
	if uint32(t) <= uint32(v) {
		aP = X
		goto j
	}
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(e+(v+u)))))
	aP = cb<<(uint(base.I64_extend_i32_u(v<<3))%64) | X
j:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
k:
	c = d + 8
	bT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bT + l2
	w = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if w != 0 {
		goto l
	}
	p = 0
m:
	ai = l2 - p
	z = ai & 7
	aj = ai & -8
	if uint32(aj) <= uint32(p) {
		A = p
		goto n
	}
	cj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ck = *(*int64)(unsafe.Add(a, uint32(c)+16))
	cl = *(*int64)(unsafe.Add(a, uint32(c)+24))
	cm = *(*int64)(unsafe.Add(a, uint32(c)))
	K = p
	ab = ck
	a0 = cj
	a1 = cl
	a2 = cm
o:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1+K)))
	a4 = a1 ^ a3
	a5 = a0 + a4
	a6 = ab + a2
	a7 = base.I64_rotl(ab, int64(13)) ^ a6
	a8 = a5 + a7
	a9 = a8 ^ base.I64_rotl(a7, int64(17))
	ba = a5 ^ base.I64_rotl(a4, int64(16))
	bb = 32
	bc = ba + base.I64_rotl(a6, bb)
	bd = base.I64_rotl(ba, int64(21)) ^ bc
	be = base.I64_rotl(a8, bb)
	bf = bc ^ a3
	L = K + 8
	if uint32(L) < uint32(aj) {
		K = L
		ab = a9
		a0 = be
		a1 = bd
		a2 = bf
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a9
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bd
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(c))) = bf
	A = L
n:
	ak = 4
	if uint32(ak) <= uint32(z) {
		goto p
	}
	k = 0
	ac = 0
q:
	if uint32(z) <= uint32(k|1) {
		B = k
		ad = ac
		goto r
	}
	co = int64(*(*uint16)(unsafe.Add(a, uint32(l1+A+k))))
	B = k | 2
	ad = co<<(uint(base.I64_extend_i32_u(k<<3))%64) | ac
r:
	if uint32(z) <= uint32(B) {
		bg = ad
		goto s
	}
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(l1+(B+A)))))
	bg = cp<<(uint(base.I64_extend_i32_u(B<<3))%64) | ad
s:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z
t:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(d)+64)))
	cr = *(*int64)(unsafe.Add(a, uint32(d)+56))
	bh = cq<<56 | cr
	cs = *(*int64)(unsafe.Add(a, uint32(d)+32))
	bi = bh ^ cs
	D = 16
	ct = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bj = bi + ct
	bk = base.I64_rotl(bi, D) ^ bj
	E = 21
	bl = *(*int64)(unsafe.Add(a, uint32(d)+24))
	cu = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bm = bl + cu
	g = 32
	bn = bk + base.I64_rotl(bm, g)
	bo = base.I64_rotl(bk, E) ^ bn
	F = 13
	bp = base.I64_rotl(bl, F) ^ bm
	bq = bj + bp
	br = bo + (base.I64_rotl(bq, g) ^ 255)
	bs = base.I64_rotl(bo, D) ^ br
	G = 17
	bt = bq ^ base.I64_rotl(bp, G)
	bu = bn ^ bh + bt
	bv = bs + base.I64_rotl(bu, g)
	bw = base.I64_rotl(bs, E) ^ bv
	bx = bu ^ base.I64_rotl(bt, F)
	by = bx + br
	bz = bw + base.I64_rotl(by, g)
	bA = base.I64_rotl(bw, D) ^ bz
	bB = by ^ base.I64_rotl(bx, G)
	bC = bB + bv
	bD = bA + base.I64_rotl(bC, g)
	bE = base.I64_rotl(bA, E) ^ bD
	bF = base.I64_rotl(bB, F) ^ bC
	bG = bF + bz
	bH = bE + base.I64_rotl(bG, g)
	bI = base.I64_rotl(bF, G) ^ bG
	bJ = base.I64_rotl(bI, F) ^ (bI + bD)
	bK = bJ + bH
	bL = base.I64_rotl(base.I64_rotl(bE, D)^bH, E) ^ base.I64_rotl(bJ, G) ^ int64(uint64(bK)>>(uint(g)%64)) ^ bK
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = N & base.I32_wrap_i64(bL)
	am = 0
u:
	ae = *(*int64)(unsafe.Add(a, uint32(al+C)))
	bM = ae ^ int64(uint64(bL)>>25)&127*72340172838076673
	bN = (bM ^ -1) & (bM + -72340172838076673) & -9187201950435737472
	if bN == 0 {
		goto v
	}
	H = bN
w:
	O = al + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(H)))>>3)+C)&N)*12
	bV = *(*int32)(unsafe.Add(a, uint32(O+-8)))
	if l2 != bV {
		goto x
	}
	bW = *(*int32)(unsafe.Add(a, uint32(O+-12)))
	bX = m.Env.Memcmp(m, l1, bW+8, l2)
	a = m.M
	if bX == 0 {
		goto y
	}
x:
	bO = (H + -1) & H
	if bO != 0 {
		H = bO
		goto w
	}
v:
	if ae&(ae<<1)&-9187201950435737472 == 0 {
		goto z
	}
	P = 0
	goto a
c:
	l = 8 - q
	bS = base.B2i32(uint32(f) < uint32(l))
	if uint32(f) < uint32(l) {
		goto A
	}
	r = l
B:
	if 4 <= uint32(r) {
		goto C
	}
	h = 0
	S = 0
D:
	if uint32(r) <= uint32(h|1) {
		s = h
		T = S
		goto E
	}
	bZ = int64(*(*uint16)(unsafe.Add(a, uint32(e+h))))
	s = h | 2
	T = bZ<<(uint(base.I64_extend_i32_u(h<<3))%64) | S
E:
	if uint32(r) <= uint32(s) {
		ap = T
		goto F
	}
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(e+s))))
	ap = b0<<(uint(base.I64_extend_i32_u(s<<3))%64) | T
F:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	U = b1 | ap<<(uint(base.I64_extend_i32_u(q<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	if uint32(f) < uint32(l) {
		goto G
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aq = b3 ^ U
	ar = b2 + aq
	as = *(*int64)(unsafe.Add(a, uint32(b)+16))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)))
	at = as + b4
	au = base.I64_rotl(as, int64(13)) ^ at
	av = ar + au
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av ^ base.I64_rotl(au, int64(17))
	aw = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(av, aw)
	ax = ar ^ base.I64_rotl(aq, int64(16))
	ay = ax + base.I64_rotl(at, aw)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(ax, int64(21)) ^ ay
	*(*int64)(unsafe.Add(a, uint32(b))) = ay ^ U
	n = l
	goto d
C:
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	h = 4
	S = bY
	goto D
A:
	r = f
	goto B
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + f
	goto k
g:
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(e+u))))
	i = ah
	W = b9
	goto h
l:
	o = 8 - w
	bU = base.B2i32(uint32(l2) < uint32(o))
	if uint32(l2) < uint32(o) {
		goto H
	}
	x = o
I:
	if 4 <= uint32(x) {
		goto J
	}
	j = 0
	Y = 0
K:
	if uint32(x) <= uint32(j|1) {
		y = j
		Z = Y
		goto L
	}
	cd = int64(*(*uint16)(unsafe.Add(a, uint32(l1+j))))
	y = j | 2
	Z = cd<<(uint(base.I64_extend_i32_u(j<<3))%64) | Y
L:
	if uint32(x) <= uint32(y) {
		aQ = Z
		goto M
	}
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(l1+y))))
	aQ = ce<<(uint(base.I64_extend_i32_u(y<<3))%64) | Z
M:
	cf = *(*int64)(unsafe.Add(a, uint32(c)+48))
	aa = cf | aQ<<(uint(base.I64_extend_i32_u(w<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aa
	if uint32(l2) < uint32(o) {
		goto N
	}
	cg = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ch = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aR = ch ^ aa
	aS = cg + aR
	aT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ci = *(*int64)(unsafe.Add(a, uint32(c)))
	aU = aT + ci
	aV = base.I64_rotl(aT, int64(13)) ^ aU
	aW = aS + aV
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aW ^ base.I64_rotl(aV, int64(17))
	aX = 32
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(aW, aX)
	aY = aS ^ base.I64_rotl(aR, int64(16))
	aZ = aY + base.I64_rotl(aU, aX)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(aY, int64(21)) ^ aZ
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ ^ aa
	p = o
	goto m
J:
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	j = 4
	Y = cc
	goto K
H:
	x = l2
	goto I
N:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = w + l2
	goto t
p:
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(l1+A))))
	k = ak
	ac = cn
	goto q
y:
	P = O + -4
	goto a
z:
	an = am + 8
	C = (C + an) & N
	am = an
	goto u
}
func Fn3209(m *base.Module, l0 int32) {
	a := m.M
	var n, o, p, d, T, U, q, V, r, s, f, b, t, u, v, w int32
	var g, x, h, y, W, z, X, A, B, C, D, i, E, Y, F, G int32
	var Z, H, I, j, c, aa, J, K, L, k, N, ab, l, O, ac, P int32
	var Q, R, e, ad, ae, S, af, ag, ah int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto c
	}
	p = o
	d = n
d:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.Env.Free(m, U)
	a = m.M
e:
	q = p + -1
	if q != 0 {
		p = q
		d = d + 36
		goto d
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if V == 0 {
		goto f
	}
	m.Env.Free(m, n)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == 0 {
		goto g
	}
	f = 0
h:
	b = r + f*112
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == -1 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v == 0 {
		goto j
	}
	w = v
	g = u
k:
	Fn3229(m, g)
	a = m.M
	x = w + -1
	if x != 0 {
		w = x
		g = g + 8
		goto k
	}
j:
	if t == 0 {
		goto l
	}
	m.Env.Free(m, u)
	a = m.M
l:
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if h < 0 {
		goto m
	}
	y = 1
n:
	switch y {
	case 0:
		goto a
	case 1:
		goto o
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if W == 0 {
		goto a
	}
	z = 44
p:
	X = *(*int32)(unsafe.Add(a, uint32(b+z)))
	m.Env.Free(m, X)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn3229(m, A)
	a = m.M
	F = A
q:
	m.Env.Free(m, F)
	a = m.M
r:
	G = f + 1
	if G != s {
		f = G
		goto h
	}
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Z == 0 {
		goto s
	}
	m.Env.Free(m, r)
	a = m.M
s:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if I == 0 {
		goto t
	}
	j = 0
u:
	c = H + j*152
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa == -2 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+120))
	K = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if K == 0 {
		goto w
	}
	L = K
	k = J
x:
	Fn3283(m, k)
	a = m.M
	N = L + -1
	if N != 0 {
		L = N
		k = k + 88
		goto x
	}
w:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if ab == 0 {
		l = c
		goto b
	}
	m.Env.Free(m, J)
	a = m.M
	l = c
b:
	Fn3284(m, l)
	a = m.M
	O = j + 1
	if O != I {
		j = O
		goto u
	}
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ac == 0 {
		goto y
	}
	m.Env.Free(m, H)
	a = m.M
y:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if Q == 0 {
		goto z
	}
	R = Q
	e = P
A:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if ad == 0 {
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.Env.Free(m, ae)
	a = m.M
B:
	S = R + -1
	if S != 0 {
		R = S
		e = e + 40
		goto A
	}
z:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if af == 0 {
		goto C
	}
	m.Env.Free(m, P)
	a = m.M
C:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if ag == 0 {
		goto D
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.Env.Free(m, ah)
	a = m.M
D:
	return
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C == 0 {
		goto E
	}
	D = C
	i = B
F:
	Fn3229(m, i)
	a = m.M
	E = D + -1
	if E != 0 {
		D = E
		i = i + 8
		goto F
	}
E:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Y == 0 {
		goto r
	}
	F = B
	goto q
o:
	if h == 0 {
		goto a
	}
	z = 40
	goto p
m:
	y = h ^ -2147483648
	goto n
v:
	l = c + 4
	goto b
}
func Fn3295(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ac, b, z, A, B, ad, ae, l, af, ag, c, n, C, ah, D, o int32
	var ai, aj, ak, al, am, E, F, an, ao, G, H, ap, aq, p, ar, i int32
	var as, d, q, I, at, J, r, au, av, aw, ax, ay, j, K, s, t int32
	var az, k, aA, e, u, L, aB, N, v, aC, aD, aE, aF, w, aG, x int32
	var aH, O, P, Q, aI, aJ, f, aK, R, S, T, U, aL, aM, g, aN int32
	var V, W, X, Y, aO, aP, h, aQ, Z int32
	var aR, aS, aa, aT, ab, y, aU, aV int64
	ac = m.G0
	b = ac - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	if l1 != z {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	if l1 != A {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	if l1 != B {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	l = 0
h:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != af {
		goto a
	}
	ag = m.G0
	c = ag - 16
	m.G0 = c
	n = 4
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = C << 1
	if uint32(n) < uint32(D) {
		goto i
	}
	o = n
j:
	Fn3157(m, c+n, C, ah, o, 4, 8)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ai != 1 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, aj, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	W = 0
	X = 12
	Y = 16
	aO = m.G1
	aP = m.G0
	h = aP - Y
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + X
	aQ = m.G1
	Z = aQ + 521820
	Fn784(m, W, h+8, Z, h+X, Z, W, l0, aO+530968)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = 0
	T = 12
	U = 16
	aL = m.G1
	aM = m.G0
	g = aM - U
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b + U
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + T
	aN = m.G1
	V = aN + 521820
	Fn784(m, S, g+8, V, g+T, V, S, l0, aL+530952)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = 0
	P = 8
	Q = 16
	aI = m.G1
	aJ = m.G0
	f = aJ - Q
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b + Q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + P
	aK = m.G1
	R = aK + 521820
	Fn784(m, O, f+P, R, f+12, R, O, l0, aI+530936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+l1<<3+-4)))
	l = ae
	goto h
a:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = am + l1<<3
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	F = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1 + F
	an = m.G1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[65]))))
	if ao != F {
		goto m
	}
	G = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[66])))
	aS = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[67])))
	ab = aR
	y = aS
n:
	aq = m.G1
	*(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[67]))) = y + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != ar {
		goto b
	}
	i = l0 + 12
	as = m.G0
	d = as - 16
	m.G0 = d
	q = 4
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = I << 1
	if uint32(q) < uint32(J) {
		goto o
	}
	r = q
p:
	Fn3157(m, d+q, I, at, r, 8, 32)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if au != 1 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, av, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	goto a
i:
	o = D
	goto j
k:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al
	m.G0 = c + 16
	goto r
m:
	H = m.G1
	Fn2248(m, b+16)
	a = m.M
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[65]))) = uint8(ap)
	aa = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[66]))) = aa
	aT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ab = aa
	y = aT
	goto n
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = ay + p<<5
	K = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(j))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = y
	s = m.Env.Malloc(m, int32(8))
	a = m.M
	if s == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t != az {
		goto c
	}
	k = l0 + 24
	aA = m.G0
	e = aA - 16
	m.G0 = e
	u = 4
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	N = L << 1
	if uint32(u) < uint32(N) {
		goto s
	}
	v = u
t:
	Fn3157(m, e+u, L, aB, v, 4, 12)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aC != 1 {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, aD, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	goto b
o:
	r = J
	goto p
q:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ax
	m.G0 = d + 16
	goto v
c:
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t + w
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = aG + t*12
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aH + 8
	m.G0 = b + 32
	return
s:
	v = N
	goto t
u:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aF
	m.G0 = e + 16
	goto c
}
func Fn3323(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a2, l, c, x, a3, b, a4, a5, a6, a7, T, U, a8, V, H, a9 int32
	var ba, I, W, n, o, j, y, X, bb, i, J, Y, K, Z, bc, aa int32
	var L, N, bd, be, bf, bg, bh, z, ab, ac, ad, ae, af, ag, ah, ai int32
	var bi, d, bj, h, bk, aj, ak, bl, bm, O, bn, al, bo, am, an, bp int32
	var bq, P, br, ao, bs, bt, ap, aq, bu, bv, f, bw, e, bx, A, p int32
	var q, by, ar, bz, B, as, at, au, av, aw, ax, ay, az, r, s, bA int32
	var aA, bB, C, aB, aC, aD, aE, aF, aG, aH, aI, bC, Q, g, bD, D int32
	var t, u, bE, aJ, bF, E, aK, aL, aM, aN, aO, aP, aQ, aR, v, w int32
	var bG, aS, bH, F, aT, aU, aV, aW, aX, aY, aZ, a0, bI, R, a1, bJ int32
	var bK, bL, bM, bN, bO int32
	var k, G, S, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4 int64
	a2 = m.G0
	l = a2 - 16
	m.G0 = l
	c = l1 + 616
	x = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 != -1 {
		goto g
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	G = 4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	S = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	Fn3343(m, b, x)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	Fn3343(m, b+48, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = S
	bP = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = b0
g:
	Fn3343(m, l1+628, x)
	a = m.M
	Fn3343(m, l1+676, x)
	a = m.M
	m.G0 = b + 96
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+1352))
	if a5 == 2 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+724))
	if a6 != -1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+748)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+740)) = 4
	*(*int64)(unsafe.Add(a, uint32(l1)+732)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+724)) = 17179869184
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+744)) = 0
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	if a7 == -1 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+600))
	if T == -1 {
		goto j
	}
	U = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+1416))
	V = *(*int32)(unsafe.Add(a, uint32(a8)+324))
	H = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if H == U {
		I = U
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+H<<3+-4)))
	I = ba
k:
	W = I - H<<1
	if uint32(I) < uint32(W) {
		goto l
	}
	n = W
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+608))
	if uint32(n) <= uint32(o) {
		ai = n
		goto b
	}
	j = n - o
	if uint32(j) <= uint32(T-o) {
		z = o
		goto c
	}
	y = l1 + 600
	X = 4
	bb = m.G0
	i = bb - 16
	m.G0 = i
	J = j + o
	if uint32(j) <= uint32(J) {
		goto n
	}
	Y = 0
	Fn257(m, Y, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bN = m.G1
	bO = m.G1
	Fn296(m, bO+76355, 43, bN+532216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bL = m.G1
	bM = m.G1
	Fn296(m, bM+76355, 43, bL+531448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bJ = m.G1
	bK = m.G1
	Fn296(m, bK+76355, 43, bJ+530920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if b1^2|b2 == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if bi == 2 {
		goto p
	}
	d = l1 + 216
	bj = m.G0
	h = bj - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l0
	bk = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bk != 1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak + -1
	if ak != 1 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn1416(m, bl, bm)
	a = m.M
d:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = O
	Fn3176(m, h+8)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+336))
	Fn3256(m, l1+264, al)
	a = m.M
	Fn3256(m, l1+292, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l1 + 408
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l0 + 656
	bo = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if bo != 1 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+232))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = an + -1
	if an != 1 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+232))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+236))
	Fn1416(m, bp, bq)
	a = m.M
e:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = P
	Fn3176(m, h+8)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	ao = *(*int32)(unsafe.Add(a, uint32(br)+336))
	Fn3256(m, l1+456, ao)
	a = m.M
	Fn3256(m, l1+484, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = P
	m.G0 = h + 16
q:
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)+1712))
	b4 = *(*int64)(unsafe.Add(a, uint32(l0)+1720))
	if b3^2|b4 == 0 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if bs == 2 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l1 + 24
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l0 + 1712
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if bt != 1 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq + -1
	if aq != 1 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	Fn1416(m, bu, bv)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 0
	Fn3176(m, l+8)
	a = m.M
	f = l1 + 72
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+2352))
	e = *(*int32)(unsafe.Add(a, uint32(bw)+336))
	bx = m.G0
	A = bx - 16
	m.G0 = A
	if e <= -1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(e) <= uint32(p) {
		az = e
		goto t
	}
	q = e - p
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(q) <= uint32(by-p) {
		B = p
		goto u
	}
	ar = 4
	Fn3153(m, f, p, q, ar, ar)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = bz
u:
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = 2
	au = as + B<<(uint(at)%32)
	if uint32(q) < uint32(at) {
		ax = B
		ay = au
		goto v
	}
	av = q<<2 + -4
	if av == 0 {
		goto w
	}
	base.MemoryFill(m, au, int32(0), av)
w:
	aw = B + q
	ax = aw + -1
	ay = as + aw<<2 + -4
v:
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = ax + 1
t:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(e) <= uint32(r) {
		aI = e
		goto x
	}
	s = e - r
	bA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(s) <= uint32(bA-r) {
		C = r
		goto y
	}
	aA = 4
	Fn3153(m, l1+84, r, s, aA, aA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	C = bB
y:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = 2
	aD = aB + C<<(uint(aC)%32)
	if uint32(s) < uint32(aC) {
		aG = aD
		aH = C
		goto z
	}
	aE = s<<2 + -4
	if aE == 0 {
		goto A
	}
	base.MemoryFill(m, aD, int32(0), aE)
A:
	aF = C + s
	aG = aB + aF<<2 + -4
	aH = aF + -1
z:
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aI = aH + 1
x:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aI
	m.G0 = A + 16
	g = l1 + 100
	bD = m.G0
	D = bD - 16
	m.G0 = D
	if e <= -1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(e) <= uint32(t) {
		aR = e
		goto C
	}
	u = e - t
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(u) <= uint32(bE-t) {
		E = t
		goto D
	}
	aJ = 4
	Fn3153(m, g, t, u, aJ, aJ)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = bF
D:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = 2
	aM = aK + E<<(uint(aL)%32)
	if uint32(u) < uint32(aL) {
		aP = E
		aQ = aM
		goto E
	}
	aN = u<<2 + -4
	if aN == 0 {
		goto F
	}
	base.MemoryFill(m, aM, int32(0), aN)
F:
	aO = E + u
	aP = aO + -1
	aQ = aK + aO<<2 + -4
E:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = aP + 1
C:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aR
	v = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(e) <= uint32(v) {
		a0 = e
		goto G
	}
	w = e - v
	bG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(w) <= uint32(bG-v) {
		F = v
		goto H
	}
	aS = 4
	Fn3153(m, l1+112, v, w, aS, aS)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	F = bH
H:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aU = 2
	aV = aT + F<<(uint(aU)%32)
	if uint32(w) < uint32(aU) {
		aY = aV
		aZ = F
		goto I
	}
	aW = w<<2 + -4
	if aW == 0 {
		goto J
	}
	base.MemoryFill(m, aV, int32(0), aW)
J:
	aX = F + w
	aY = aT + aX<<2 + -4
	aZ = aX + -1
I:
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	a0 = aZ + 1
G:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = a0
	m.G0 = D + 16
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = a1
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = a1
r:
	m.G0 = l + 16
	return
l:
	n = 0
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+612)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+608)) = ai
	goto a
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+604))
	ac = 2
	ad = ab + z<<(uint(ac)%32)
	if uint32(j) < uint32(ac) {
		ag = ad
		ah = z
		goto K
	}
	ae = j<<2 + -4
	if ae == 0 {
		goto L
	}
	base.MemoryFill(m, ad, int32(0), ae)
L:
	af = z + j
	ag = ab + af<<2 + -4
	ah = af + -1
K:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ai = ah + 1
	goto b
M:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+608))
	z = bh
	goto c
n:
	K = 4
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	bc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = Z << 1
	if uint32(J) < uint32(aa) {
		goto N
	}
	L = J
O:
	if uint32(L) < uint32(K) {
		goto P
	}
	N = L
Q:
	Fn3157(m, i+K, Z, bc, N, X, X)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bd != 1 {
		goto R
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, be, bf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	L = aa
	goto O
P:
	N = K
	goto Q
R:
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = N
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bg
	m.G0 = i + 16
	goto M
s:
	bC = m.G2
	Q = m.G1
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(bC+39)<<32 | base.I64_extend_i32_u(Q+207164)
	Fn217(m, Q+2171, A+8, Q+531512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bI = m.G2
	R = m.G1
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(bI+39)<<32 | base.I64_extend_i32_u(R+207164)
	Fn217(m, R+2171, D+8, R+531512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, b, v, e, w, f, x, g, y, z, d, l, h, n, o, A int32
	var B, p, q, r, C, D, E, F, i, j, G, H, I, s, J, K int32
	var L, N, O, P, Q, R, S, c int32
	var k, t int64
	u = m.G0
	b = u - 48
	m.G0 = b
	v = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l1, v+209053, 15)
	a = m.M
	if w == 0 {
		goto d
	}
	c = 1
a:
	m.G0 = b + 48
	return c
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if f == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	g = m.G2
	k = 32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	d = 0
	l = f * 20
	h = x
e:
	if f == d {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if y == d {
		goto g
	}
	n = 32
h:
	if z == d {
		goto i
	}
	o = n
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(g+375)<<(uint(k)%64) | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(g+39)<<(uint(k)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(g+150)<<(uint(k)%64) | base.I64_extend_i32_u(b+40)
	A = m.G1
	B = Fn306(m, l1, l2, A+209093, b+16)
	a = m.M
	if B == 0 {
		goto k
	}
	c = 1
	goto a
c:
	L = m.G1
	N = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l1, L+209068, 1)
	a = m.M
	if N == 0 {
		goto l
	}
	c = 1
	goto a
f:
	J = m.G1
	K = m.G1
	Fn296(m, K+76355, 43, J+528632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if uint32(q) <= 1 {
		goto c
	}
	r = 1
	C = m.G1
	D = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l1, C+209068, r)
	a = m.M
	if D != 0 {
		c = r
		goto a
	}
	E = m.G2
	t = base.I64_extend_i32_u(E+39) << 32
	F = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	i = F
	j = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+40)
	H = m.G1
	I = Fn306(m, l1, l2, H+209071, b+16)
	a = m.M
	if I != 0 {
		goto n
	}
	s = j + 1
	if q == s {
		goto c
	}
	i = i + 4
	j = s
	goto m
g:
	n = 62
	goto h
i:
	o = 94
	goto j
k:
	p = l + -20
	if p != 0 {
		d = d + 1
		l = p
		h = h + 20
		goto e
	}
	goto b
n:
	c = 1
	goto a
l:
	O = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(O+376)<<32 | base.I64_extend_i32_u(l0)
	P = m.G1
	Q = Fn306(m, l1, l2, P+38754, b+16)
	a = m.M
	if Q != 0 {
		c = 1
		goto a
	}
	R = m.G1
	S = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l1, R+209069, 2)
	a = m.M
	c = S
	goto a
}
func Fn3410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, q, c, h, r, s, t, u, v, w, x, i, b, y, e, j int32
	var z, k, l, n, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, o, S, T, U, V, W, f, X, Y, Z, aa int32
	var ab, ac, p, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, d int32
	var ar int64
	g = 0
	q = m.G0
	c = q - 32
	m.G0 = c
	h = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, h+210155, 18)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	v = m.G2
	w = Fn302(m, c+8, h+210005, 6, l0, v+385)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if x == g {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(w)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if y&128 != 0 {
		goto c
	}
	e = 1
	j = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	k = i & e
	if k != 0 {
		goto d
	}
	l = j + 75293
e:
	if k != 0 {
		goto f
	}
	n = 3
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, l, n)
	a = m.M
	if C != 0 {
		d = e
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, D+210011, 3)
	a = m.M
	if H != 0 {
		d = e
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+209496, 2)
	a = m.M
	if N != 0 {
		d = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = Fn3383(m, O+16, P, Q)
	a = m.M
	if R != 0 {
		d = e
		goto a
	}
h:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ag&128 != 0 {
		goto i
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, ah+75474, 2)
	a = m.M
	d = al
	goto a
c:
	o = 1
	if i&o != 0 {
		goto j
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, S+75296, 3)
	a = m.M
	if W != 0 {
		d = o
		goto a
	}
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(f)
	ar = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	Y = Fn840(m, c+16, X+210011, 3)
	a = m.M
	if Y != 0 {
		d = f
		goto a
	}
	Z = m.G1
	aa = Fn840(m, c+16, Z+209496, 2)
	a = m.M
	if aa != 0 {
		d = f
		goto a
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = 16
	ad = Fn3383(m, ac+p, c+p, ab+521948)
	a = m.M
	if ad != 0 {
		d = f
		goto a
	}
	ae = m.G1
	af = Fn840(m, c+16, ae+75299, 2)
	a = m.M
	if af == 0 {
		goto h
	}
	d = 1
	goto a
d:
	l = j + 208740
	goto e
f:
	n = 2
	goto g
i:
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, an, am+208778, 1)
	a = m.M
	d = aq
	goto a
}
func Fn3415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, r, c, h, s, i, t, u, v, w, x, y, j, b, z, e int32
	var k, A, l, n, o, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, p, T, U, V, W, X, f, Y, Z, aa int32
	var ab, ac, ad, q, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, d int32
	var as int64
	g = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	h = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 6
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, h+210319, i)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	w = m.G2
	x = Fn302(m, c+8, h+210005, i, l0+4, w+387)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if y == g {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(x)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if z&128 != 0 {
		goto c
	}
	e = 1
	k = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	l = j & e
	if l != 0 {
		goto d
	}
	n = k + 75293
e:
	if l != 0 {
		goto f
	}
	o = 3
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, n, o)
	a = m.M
	if D != 0 {
		d = e
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+210011, 3)
	a = m.M
	if I != 0 {
		d = e
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+209496, 2)
	a = m.M
	if O != 0 {
		d = e
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = Fn3383(m, P+16, Q, R)
	a = m.M
	if S != 0 {
		d = e
		goto a
	}
h:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ah&128 != 0 {
		goto i
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, ai+75474, 2)
	a = m.M
	d = am
	goto a
c:
	p = 1
	if j&p != 0 {
		goto j
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, T+75296, 3)
	a = m.M
	if X != 0 {
		d = p
		goto a
	}
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(f)
	as = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = as
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	Z = Fn840(m, c+16, Y+210011, 3)
	a = m.M
	if Z != 0 {
		d = f
		goto a
	}
	aa = m.G1
	ab = Fn840(m, c+16, aa+209496, 2)
	a = m.M
	if ab != 0 {
		d = f
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 16
	ae = Fn3383(m, ad+q, c+q, ac+521948)
	a = m.M
	if ae != 0 {
		d = f
		goto a
	}
	af = m.G1
	ag = Fn840(m, c+16, af+75299, 2)
	a = m.M
	if ag == 0 {
		goto h
	}
	d = 1
	goto a
d:
	n = k + 208740
	goto e
f:
	o = 2
	goto g
i:
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ao, an+208778, 1)
	a = m.M
	d = ar
	goto a
}
func Fn3425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, e, s, h, i, t, u, v, j, w, x, k, y, z, A int32
	var B, l, C, D, E, F, G, H, I, J, c, f, n, o, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, d, p, g int32
	var aa, ab, ac, ad, ae, q int32
	var af, ag, ah, ai int64
	r = m.G0
	b = r - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, s+476492, i)
	a = m.M
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
		if j != 0 {
			c = i
		} else {
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if w&128 == 0 {
				J = Fn3426(m, b+12, l1)
				a = m.M
				c = J
			} else {
				x = m.G1
				k = 1
				y = *(*int32)(unsafe.Add(a, uint32(l1)))
				z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, x+209068, k)
				a = m.M
				if B != 0 {
					c = k
				} else {
					af = *(*int64)(unsafe.Add(a, uint32(l1)))
					l = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(l)
					*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
					C = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 521948
					ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
					*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
					D = Fn3426(m, b+12, b+32)
					a = m.M
					if D != 0 {
						c = l
					} else {
						E = m.G1
						F = *(*int32)(unsafe.Add(a, uint32(b)+32))
						G = *(*int32)(unsafe.Add(a, uint32(b)+36))
						H = *(*int32)(unsafe.Add(a, uint32(G)+12))
						I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+75299, 2)
						a = m.M
						c = I
					}
				}
			}
		}
		if e == 1 {
			g = c
		} else {
			f = h + 4
			n = e<<2 + -4
			o = c
			for {
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
				if o&1 == 0 {
					K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if K&128 == 0 {
						P = m.G1
						Q = *(*int32)(unsafe.Add(a, uint32(l1)))
						R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						S = *(*int32)(unsafe.Add(a, uint32(R)+12))
						T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, P+208740, 2)
						a = m.M
						if T != 0 {
							d = 1
						} else {
							U = Fn3426(m, b+12, l1)
							a = m.M
							d = U
						}
					} else {
						ah = *(*int64)(unsafe.Add(a, uint32(l1)))
						L = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(L)
						*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
						N = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 521948
						ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
						*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
						O = Fn3426(m, b+12, b+32)
						a = m.M
						if O == 0 {
							V = m.G1
							W = *(*int32)(unsafe.Add(a, uint32(b)+32))
							X = *(*int32)(unsafe.Add(a, uint32(b)+36))
							Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
							Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, W, V+75299, 2)
							a = m.M
							d = Z
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				p = n + -4
				if p != 0 {
					f = f + 4
					n = p
					o = d
					continue
				}
				break
				break
			}
			g = d
		}
	} else {
		g = j
	}
	if g != 0 {
		q = 1
	} else {
		aa = m.G1
		ab = *(*int32)(unsafe.Add(a, uint32(l1)))
		ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
		ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+476493, 1)
		a = m.M
		q = ae
	}
	m.G0 = b + 48
	return q
}
func Fn3480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, f, g, u, i, v, w, x, j, y, z, k, l, n, A int32
	var B, o, C, D, E, F, G, H, I, J, c, e, p, q, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, d, r, h int32
	var aa, ab, ac, ad, ae, s int32
	var af, ag, ah int64
	t = m.G0
	b = t - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = m.G1
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+476492, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if y&128 == 0 {
				J = Fn3481(m, g, l1)
				a = m.M
				c = J
			} else {
				z = m.G1
				k = 1
				l = *(*int32)(unsafe.Add(a, uint32(l1)))
				n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				A = *(*int32)(unsafe.Add(a, uint32(n)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l, z+209068, k)
				a = m.M
				if B != 0 {
					c = k
				} else {
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					C = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 521948
					af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					D = Fn3481(m, g, b+16)
					a = m.M
					if D != 0 {
						c = o
					} else {
						E = m.G1
						F = *(*int32)(unsafe.Add(a, uint32(b)+16))
						G = *(*int32)(unsafe.Add(a, uint32(b)+20))
						H = *(*int32)(unsafe.Add(a, uint32(G)+12))
						I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+75299, 2)
						a = m.M
						c = I
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 8
			p = f<<3 + -8
			q = c
			for {
				if q&1 == 0 {
					K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if K&128 == 0 {
						P = m.G1
						Q = *(*int32)(unsafe.Add(a, uint32(l1)))
						R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						S = *(*int32)(unsafe.Add(a, uint32(R)+12))
						T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, P+208740, 2)
						a = m.M
						if T != 0 {
							d = 1
						} else {
							U = Fn3481(m, e, l1)
							a = m.M
							d = U
						}
					} else {
						ag = *(*int64)(unsafe.Add(a, uint32(l1)))
						L = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(L)
						*(*int64)(unsafe.Add(a, uint32(b))) = ag
						N = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = N + 521948
						ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						O = Fn3481(m, e, b+16)
						a = m.M
						if O == 0 {
							V = m.G1
							W = *(*int32)(unsafe.Add(a, uint32(b)+16))
							X = *(*int32)(unsafe.Add(a, uint32(b)+20))
							Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
							Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, W, V+75299, 2)
							a = m.M
							d = Z
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				r = p + -8
				if r != 0 {
					e = e + 8
					p = r
					q = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		s = 1
	} else {
		aa = m.G1
		ab = *(*int32)(unsafe.Add(a, uint32(l1)))
		ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
		ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+476493, 1)
		a = m.M
		s = ae
	}
	m.G0 = b + 32
	return s
}
func Fn3484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bc, b, p, al, bd, be, bf, bg, am, bh, bi, an, ao, ap, bj, bk int32
	var aq, bl, ar, n, bm, c, q, as, i, at, bn, au, av, bo, r, s int32
	var aw, bp, bq, t, ax, br, bs, u, v, bt, ay, bu, w, az, bv, bw int32
	var bx, x, y, by, aA, bz, z, aB, bA, bB, A, bC, bD, bE, bF, bG int32
	var bH, d, B, aC, j, aD, bI, aE, aF, bJ, C, D, aG, bK, bL, E int32
	var aH, bM, bN, F, G, bO, aI, bP, H, aJ, bQ, bR, bS, I, J, bT int32
	var aK, bU, K, aL, bV, bW, L, g, N, aM, aN, aO, bX, bY, bZ, aP int32
	var o, b0, e, O, aQ, k, aR, b1, aS, aT, b2, P, Q, aU, b3, b4 int32
	var R, aV, b5, b6, S, T, b7, aW, b8, U, aX, b9, ca, cb, V, W int32
	var cc, aY, cd, X, aZ, ce, cf, Y, cg, ch, ci, cj, ck, cl, f, Z int32
	var a0, l, a1, cm, a2, a3, cn, aa, ab, a4, co, cp, ac, a5, cq, cr int32
	var ad, ae, cs, a6, ct, af, a7, cu, cv, cw, ag, ah, cx, a8, cy, ai int32
	var a9, cz, cA, aj, cB, cC, cD, cE, cF, h, ba, ak, cG, cH, cI, cJ int32
	var cK, bb int32
	var cL, cM, cN int64
	bc = m.G0
	b = bc - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	am = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, be, bd+476492, 1)
	a = m.M
	if p != 0 {
		goto h
	}
	ak = am
c:
	if ak != 0 {
		bb = 1
		goto i
	}
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cK = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, cH, cG+476493, 1)
	a = m.M
	bb = cK
i:
	m.G0 = b + 48
	return bb
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	if am != 0 {
		g = 1
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bh&128 == 0 {
		goto j
	}
	bi = m.G1
	an = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, ao, bi+209068, an)
	a = m.M
	if bk != 0 {
		g = an
		goto a
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bl + 521948
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	ar = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + ar
	n = b + 32
	bm = m.G0
	c = bm - ar
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	as = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if as&33554432 != 0 {
		goto k
	}
	if as&67108864 != 0 {
		goto l
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(i) < 10 {
		r = 3
		s = i
		goto m
	}
	at = 1
	bn = m.G1
	au = 100
	av = base.I32_div_u_s(i, au)
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn+489912+(i-av*au)&255<<(uint(at)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bo)
	r = at
	s = av
m:
	if i == 0 {
		goto n
	}
	if s == 0 {
		t = r
		goto o
	}
n:
	aw = r + -1
	bp = m.G1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+489912+s<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+11+aw))) = uint8(bq)
	t = aw
o:
	ax = 1
	br = Fn789(m, n, ax, ax, 0, c+11+t, t^3)
	a = m.M
	A = br
d:
	m.G0 = c + 16
	if A != 0 {
		g = aq
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bG = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, bD, bC+75299, 2)
	a = m.M
	g = bG
a:
	if p == 1 {
		ak = g
		goto c
	}
	N = al + 1
	aM = p + -1
	aN = g
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	aO = 1
	if aN&aO != 0 {
		h = aO
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bX&128 == 0 {
		goto q
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bY)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cM
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bZ + 521948
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	aP = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + aP
	o = b + 32
	b0 = m.G0
	e = b0 - aP
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aQ&33554432 != 0 {
		goto r
	}
	if aQ&67108864 != 0 {
		goto s
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32(k) < 10 {
		P = 3
		Q = k
		goto t
	}
	aR = 1
	b1 = m.G1
	aS = 100
	aT = base.I32_div_u_s(k, aS)
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b1+489912+(k-aT*aS)&255<<(uint(aR)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(b2)
	P = aR
	Q = aT
t:
	if k == 0 {
		goto u
	}
	if Q == 0 {
		R = P
		goto v
	}
u:
	aU = P + -1
	b3 = m.G1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+489912+Q<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e+11+aU))) = uint8(b4)
	R = aU
v:
	aV = 1
	b5 = Fn789(m, o, aV, aV, 0, e+11+R, R^3)
	a = m.M
	Y = b5
e:
	m.G0 = e + 16
	if Y == 0 {
		goto w
	}
	h = 1
b:
	ba = aM + -1
	if ba != 0 {
		N = N + 1
		aM = ba
		aN = h
		goto p
	}
	ak = h
	goto c
j:
	bH = m.G0
	d = bH - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC&33554432 != 0 {
		goto x
	}
	if aC&67108864 != 0 {
		goto y
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if uint32(j) < 10 {
		C = 3
		D = j
		goto z
	}
	aD = 1
	bI = m.G1
	aE = 100
	aF = base.I32_div_u_s(j, aE)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bI+489912+(j-aF*aE)&255<<(uint(aD)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(bJ)
	C = aD
	D = aF
z:
	if j == 0 {
		goto A
	}
	if D == 0 {
		E = C
		goto B
	}
A:
	aG = C + -1
	bK = m.G1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+489912+D<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d+11+aG))) = uint8(bL)
	E = aG
B:
	aH = 1
	bM = Fn789(m, l1, aH, aH, 0, d+11+E, E^3)
	a = m.M
	L = bM
f:
	m.G0 = d + 16
	g = L
	goto a
l:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	x = 3
	y = bx
C:
	by = m.G1
	aA = 15
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by+86023+y&aA))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+x+-2))) = uint8(bz)
	z = x + -1
	aB = int32(uint32(y)>>4) & aA
	if aB != 0 {
		x = z
		y = aB
		goto C
	}
	bA = m.G1
	bB = Fn789(m, n, 1, bA+476457, 2, c+14+z+-1, 3-z)
	a = m.M
	A = bB
	goto d
k:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	u = 3
	v = bs
D:
	bt = m.G1
	ay = 15
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt+477204+v&ay))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+u+-2))) = uint8(bu)
	w = u + -1
	az = int32(uint32(v)>>4) & ay
	if az != 0 {
		u = w
		v = az
		goto D
	}
	bv = m.G1
	bw = Fn789(m, n, 1, bv+476457, 2, c+9+w+-1, 3-w)
	a = m.M
	A = bw
	goto d
y:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	I = 3
	J = bS
E:
	bT = m.G1
	aK = 15
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+86023+J&aK))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+I+-2))) = uint8(bU)
	K = I + -1
	aL = int32(uint32(J)>>4) & aK
	if aL != 0 {
		I = K
		J = aL
		goto E
	}
	bV = m.G1
	bW = Fn789(m, l1, 1, bV+476457, 2, d+14+K+-1, 3-K)
	a = m.M
	L = bW
	goto f
x:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	F = 3
	G = bN
F:
	bO = m.G1
	aI = 15
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO+477204+G&aI))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+F+-2))) = uint8(bP)
	H = F + -1
	aJ = int32(uint32(G)>>4) & aI
	if aJ != 0 {
		F = H
		G = aJ
		goto F
	}
	bQ = m.G1
	bR = Fn789(m, l1, 1, bQ+476457, 2, d+9+H+-1, 3-H)
	a = m.M
	L = bR
	goto f
w:
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, cC, cB+75299, 2)
	a = m.M
	h = cF
	goto b
q:
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, ch, cg+208740, 2)
	a = m.M
	if ck != 0 {
		h = 1
		goto b
	}
	cl = m.G0
	f = cl - 16
	m.G0 = f
	Z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a0&33554432 != 0 {
		goto G
	}
	if a0&67108864 != 0 {
		goto H
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32(l) < 10 {
		aa = 3
		ab = l
		goto I
	}
	a1 = 1
	cm = m.G1
	a2 = 100
	a3 = base.I32_div_u_s(l, a2)
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(cm+489912+(l-a3*a2)&255<<(uint(a1)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(cn)
	aa = a1
	ab = a3
I:
	if l == 0 {
		goto J
	}
	if ab == 0 {
		ac = aa
		goto K
	}
J:
	a4 = aa + -1
	co = m.G1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co+489912+ab<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f+11+a4))) = uint8(cp)
	ac = a4
K:
	a5 = 1
	cq = Fn789(m, l1, a5, a5, 0, f+11+ac, ac^3)
	a = m.M
	aj = cq
g:
	m.G0 = f + 16
	h = aj
	goto b
s:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	V = 3
	W = cb
L:
	cc = m.G1
	aY = 15
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc+86023+W&aY))))
	*(*uint8)(unsafe.Add(a, uint32(e+14+V+-2))) = uint8(cd)
	X = V + -1
	aZ = int32(uint32(W)>>4) & aY
	if aZ != 0 {
		V = X
		W = aZ
		goto L
	}
	ce = m.G1
	cf = Fn789(m, o, 1, ce+476457, 2, e+14+X+-1, 3-X)
	a = m.M
	Y = cf
	goto e
r:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	S = 3
	T = b6
M:
	b7 = m.G1
	aW = 15
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+477204+T&aW))))
	*(*uint8)(unsafe.Add(a, uint32(e+9+S+-2))) = uint8(b8)
	U = S + -1
	aX = int32(uint32(T)>>4) & aW
	if aX != 0 {
		S = U
		T = aX
		goto M
	}
	b9 = m.G1
	ca = Fn789(m, o, 1, b9+476457, 2, e+9+U+-1, 3-U)
	a = m.M
	Y = ca
	goto e
H:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ag = 3
	ah = cw
N:
	cx = m.G1
	a8 = 15
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx+86023+ah&a8))))
	*(*uint8)(unsafe.Add(a, uint32(f+14+ag+-2))) = uint8(cy)
	ai = ag + -1
	a9 = int32(uint32(ah)>>4) & a8
	if a9 != 0 {
		ag = ai
		ah = a9
		goto N
	}
	cz = m.G1
	cA = Fn789(m, l1, 1, cz+476457, 2, f+14+ai+-1, 3-ai)
	a = m.M
	aj = cA
	goto g
G:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ad = 3
	ae = cr
O:
	cs = m.G1
	a6 = 15
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs+477204+ae&a6))))
	*(*uint8)(unsafe.Add(a, uint32(f+9+ad+-2))) = uint8(ct)
	af = ad + -1
	a7 = int32(uint32(ae)>>4) & a6
	if a7 != 0 {
		ad = af
		ae = a7
		goto O
	}
	cu = m.G1
	cv = Fn789(m, l1, 1, cu+476457, 2, f+9+af+-1, 3-af)
	a = m.M
	aj = cv
	goto g
}
func Fn3486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, t, b, i, g, u, j, v, w, x, y, z, A, k, c, B int32
	var e, l, C, n, o, p, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, q, S, T, U, V, W, f, r, s, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, d int32
	var ar, as int64
	h = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	i = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = 6
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, i+209980, j)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	y = m.G2
	z = Fn302(m, b+8, i+209986, j, g+56, y+400)
	a = m.M
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if A == h {
		goto b
	}
	d = 1
a:
	m.G0 = b + 48
	return d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if B&128 != 0 {
		goto c
	}
	e = 1
	l = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	n = k & e
	if n != 0 {
		goto d
	}
	o = l + 75293
e:
	if n != 0 {
		goto f
	}
	p = 3
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, o, p)
	a = m.M
	if F != 0 {
		d = e
		goto a
	}
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, G+209126, 8)
	a = m.M
	if K != 0 {
		d = e
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, L+209496, 2)
	a = m.M
	if Q != 0 {
		d = e
		goto a
	}
	R = Fn2706(m, g, c)
	a = m.M
	if R != 0 {
		d = e
		goto a
	}
h:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if ag&128 != 0 {
		goto i
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, ah+75474, 2)
	a = m.M
	d = al
	goto a
c:
	q = 1
	if k&q != 0 {
		goto j
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, S+75296, 3)
	a = m.M
	if W != 0 {
		d = q
		goto a
	}
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(f)
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 521948
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	s = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	X = Fn840(m, s, r+209126, 8)
	a = m.M
	if X != 0 {
		d = f
		goto a
	}
	Y = m.G1
	Z = Fn840(m, b+16, Y+209496, 2)
	a = m.M
	if Z != 0 {
		d = f
		goto a
	}
	aa = Fn2706(m, g, b+32)
	a = m.M
	if aa != 0 {
		d = f
		goto a
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, ab+75299, 2)
	a = m.M
	if af == 0 {
		goto h
	}
	d = 1
	goto a
d:
	o = l + 208740
	goto e
f:
	p = 2
	goto g
i:
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, an, am+208778, 1)
	a = m.M
	d = aq
	goto a
}
func Fn3492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, g, d, v, w, e, o, h, x, y, j, z, A, B, C int32
	var D, E, F, G, k, H, I, J, K, L, N, O, p, q, P, Q int32
	var R, f, r, i, S, T, l, U, V, W, X, Y, Z, aa, ab, n int32
	var ac, ad, ae, af, ag, ah, ai, s, t, aj, ak, c int32
	var al, am int64
	u = m.G0
	b = u - 32
	m.G0 = b
	g = l0 + 4
	d = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v != d {
		goto b
	}
	w = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(o)+12))
	x = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, w+209417, 5)
	a = m.M
	if x != 0 {
		c = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if y&128 != 0 {
		goto c
	}
	j = 1
	z = m.G1
	A = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, z+75301, j)
	a = m.M
	if A != 0 {
		c = j
		goto a
	}
	B = Fn2708(m, g, l1)
	a = m.M
	if B != 0 {
		c = j
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	p = E
	q = C
d:
	P = m.G1
	Q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, q, P+209296, 1)
	a = m.M
	c = Q
a:
	m.G0 = b + 32
	return c
b:
	R = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	S = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, R+209409, 8)
	a = m.M
	if S != 0 {
		c = d
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if T&128 != 0 {
		goto e
	}
	l = 1
	U = m.G1
	V = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, U+75301, l)
	a = m.M
	if V != 0 {
		c = l
		goto a
	}
	W = Fn2708(m, g, l1)
	a = m.M
	if W != 0 {
		c = l
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	s = Z
	t = X
f:
	aj = m.G1
	ak = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, t, aj+209296, 1)
	a = m.M
	c = ak
	goto a
c:
	F = m.G1
	G = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, F+75302, 2)
	a = m.M
	if G != 0 {
		c = d
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 521948
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	I = Fn2708(m, g, b+16)
	a = m.M
	if I != 0 {
		c = k
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+75299, 2)
	a = m.M
	if O != 0 {
		c = k
		goto a
	}
	p = h
	q = e
	goto d
e:
	aa = m.G1
	ab = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, aa+75302, 2)
	a = m.M
	if ab != 0 {
		c = d
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac + 521948
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	ad = Fn2708(m, g, b+16)
	a = m.M
	if ad != 0 {
		c = n
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, ae+75299, 2)
	a = m.M
	if ai != 0 {
		c = n
		goto a
	}
	s = i
	t = f
	goto f
}
func Fn3558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, p, q, r, u, C, D, O, an, ao, P, g, ap, aq, E, ar int32
	var as, at, Q, h, au, av, e, f, s, R, F, G, S, t, v, H int32
	var aw, ax, T, i, ay, az, I, aA, aB, U, j, aC, aD, J, aE, aF int32
	var V, k, aG, aH, W, K, w, aI, aJ, aK, X, l, aL, aM, aN, x int32
	var aO, c, aP, aQ, aR, aS, aT, aU, aV, y, aW, z, aX, d, aY, aZ int32
	var a0, a1, a2, a3, a4, L, N, Y, a5, a6, Z, n, a7, a8, a9, ba int32
	var aa, o, bb, bc int32
	var ab, ac, ad, ae, af, ag, A, ah, ai, B, aj, ak, al, am int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(l2) {
		Y = l2
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l3&255)+44)))
	r = l2
e:
	u = *(*int32)(unsafe.Add(a, uint32(p+r<<2)))
	switch u&255 + -254 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	e = r + 2
	if uint32(b) < uint32(e) {
		goto h
	}
	f = int32(uint32(u)>>2)&63 + base.B2i32(u&3 != 0)
	s = b - e
	if uint32(s) < uint32(f) {
		goto i
	}
	R = 2
	F = f << (uint(R) % 32)
	G = p + e<<(uint(R)%32)
	S = -1
j:
	if F == 0 {
		goto c
	}
	t = S + 1
	v = *(*int32)(unsafe.Add(a, uint32(G)))
	if q == v&255 {
		goto k
	}
	if q == int32(uint32(v)>>8)&255 {
		goto l
	}
	if q == int32(uint32(v)>>16)&255 {
		goto m
	}
	if q != int32(uint32(v)>>24) {
		F = F + -4
		G = G + 4
		S = t
		goto j
	}
	H = f + e + t<<2 + 3
	if uint32(H) < uint32(b) {
		w = H
		goto a
	}
	aw = m.G1
	ax = m.G0
	T = 32
	i = ax - T
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	ay = m.G2
	ad = base.I64_extend_i32_u(ay+T) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ad | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ad | base.I64_extend_i32_u(i+12)
	az = m.G1
	Fn217(m, az+1375, i+16, aw+533140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a9 = m.G1
	ba = m.G0
	aa = 32
	o = ba - aa
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = L
	bb = m.G2
	am = base.I64_extend_i32_u(bb+aa) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = am | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = am | base.I64_extend_i32_u(o+12)
	bc = m.G1
	Fn217(m, bc+1375, o+16, a9+533204)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a5 = m.G1
	a6 = m.G0
	Z = 32
	n = a6 - Z
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Y
	a7 = m.G2
	al = base.I64_extend_i32_u(a7+Z) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = al | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = al | base.I64_extend_i32_u(n+12)
	a8 = m.G1
	Fn217(m, a8+1375, n+16, a5+533092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Y = N
	goto b
d:
	L = r + 1
	if uint32(b) <= uint32(L) {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(p+L<<2)))
	if uint32(N) < uint32(b) {
		r = N
		goto e
	}
	goto o
c:
	if l1 == 0 {
		goto d
	}
	return 0
f:
	if q != int32(uint32(u)>>8)&255 {
		goto c
	}
	E = r + 2
	if uint32(b) <= uint32(E) {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p+E<<2)))
	return ar
g:
	C = q + 2 + r
	if uint32(b) <= uint32(C) {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(p+C<<2)))
	if l1 != 0 {
		goto r
	}
	if D == 1 {
		goto d
	}
r:
	if D != 1 {
		goto s
	}
	O = 0
t:
	return O
q:
	an = m.G1
	ao = m.G0
	P = 32
	g = ao - P
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	ap = m.G2
	ab = base.I64_extend_i32_u(ap+P) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ab | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ab | base.I64_extend_i32_u(g+12)
	aq = m.G1
	Fn217(m, aq+1375, g+16, an+533108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	O = D
	goto t
p:
	as = m.G1
	at = m.G0
	Q = 32
	h = at - Q
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	au = m.G2
	ac = base.I64_extend_i32_u(au+Q) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ac | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ac | base.I64_extend_i32_u(h+12)
	av = m.G1
	Fn217(m, av+1375, h+16, as+533124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	y = 0
	aW = m.G1
	z = aW + 533220
	aX = m.G0
	d = aX - 32
	m.G0 = d
	if uint32(s) < uint32(y) {
		goto u
	}
	if uint32(s) < uint32(f) {
		goto v
	}
	aY = m.G2
	B = base.I64_extend_i32_u(aY+32) << 32
	if uint32(y) <= uint32(f) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = B | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = B | base.I64_extend_i32_u(d+8)
	aZ = m.G1
	Fn217(m, aZ+1206, d+16, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aN = m.G1
	x = aN + 533236
	aO = m.G0
	c = aO - 32
	m.G0 = c
	if uint32(b) < uint32(e) {
		goto x
	}
	if uint32(b) < uint32(b) {
		goto y
	}
	aP = m.G2
	A = base.I64_extend_i32_u(aP+32) << 32
	if uint32(e) <= uint32(b) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A | base.I64_extend_i32_u(c+8)
	aQ = m.G1
	Fn217(m, aQ+1206, c+16, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aJ = m.G1
	aK = m.G0
	X = 32
	l = aK - X
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = K
	aL = m.G2
	ag = base.I64_extend_i32_u(aL+X) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ag | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ag | base.I64_extend_i32_u(l+12)
	aM = m.G1
	Fn217(m, aM+1375, l+16, aJ+533156)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aI = *(*int32)(unsafe.Add(a, uint32(p+w<<2)))
	return aI
m:
	W = 2
	K = f + e + t<<(uint(W)%32) + W
	if uint32(b) <= uint32(K) {
		goto A
	}
	w = K
	goto a
l:
	J = f + e + t<<2 + 1
	if uint32(J) < uint32(b) {
		w = J
		goto a
	}
	aE = m.G1
	aF = m.G0
	V = 32
	k = aF - V
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J
	aG = m.G2
	af = base.I64_extend_i32_u(aG+V) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = af | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = af | base.I64_extend_i32_u(k+12)
	aH = m.G1
	Fn217(m, aH+1375, k+16, aE+533172)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	I = t<<2 + (f + e)
	if uint32(I) < uint32(b) {
		w = I
		goto a
	}
	aA = m.G1
	aB = m.G0
	U = 32
	j = aB - U
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = I
	aC = m.G2
	ae = base.I64_extend_i32_u(aC+U) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ae | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ae | base.I64_extend_i32_u(j+12)
	aD = m.G1
	Fn217(m, aD+1375, j+16, aA+533188)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A | base.I64_extend_i32_u(c+8)
	aV = m.G1
	Fn217(m, aV+1881, c+16, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	aT = m.G2
	ai = base.I64_extend_i32_u(aT+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ai | base.I64_extend_i32_u(c+8)
	aU = m.G1
	Fn217(m, aU+1881, c+16, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	aR = m.G2
	ah = base.I64_extend_i32_u(aR+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ah | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah | base.I64_extend_i32_u(c+8)
	aS = m.G1
	Fn217(m, aS+1824, c+16, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = B | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = B | base.I64_extend_i32_u(d+8)
	a4 = m.G1
	Fn217(m, a4+1881, d+16, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	a2 = m.G2
	ak = base.I64_extend_i32_u(a2+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ak | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ak | base.I64_extend_i32_u(d+8)
	a3 = m.G1
	Fn217(m, a3+1881, d+16, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	a0 = m.G2
	aj = base.I64_extend_i32_u(a0+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aj | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aj | base.I64_extend_i32_u(d+8)
	a1 = m.G1
	Fn217(m, a1+1824, d+16, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ap, b, z, A, B, C, D, r, E, c, F, G, aq, s, H, I int32
	var J, t, K, L, N, ar, u, O, P, Q, v, R, S, T, as, w int32
	var U, V, W, d, X, e, at, x, Y, au, Z, f, aa, g, ab, h int32
	var ac, i, ad, j, k, l, ae, af, ag, n, o, ah, ai, y, aj, ak int32
	var al, am, p, q, an, ao, av, aw int32
	var ax, ay int64
	ap = m.G0
	b = ap - 16
	m.G0 = b
	z = m.G1
	A = 3
	if uint32(l2) < uint32(A) {
		goto b
	}
	B = A
c:
	C = m.Env.Memcmp(m, z+327329, l1, B)
	a = m.M
	if C != 0 {
		goto d
	}
	D = 3 - l2
e:
	if 0 < D {
		goto f
	}
	r = 6
g:
	E = r + 3
	c = z + 590084
	F = 4
	G = c + E<<(uint(F)%32)
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	s = *(*int32)(unsafe.Add(a, uint32(G+F)))
	if uint32(s) < uint32(l2) {
		goto h
	}
	H = l2
i:
	I = m.Env.Memcmp(m, aq, l1, H)
	a = m.M
	if I != 0 {
		goto j
	}
	J = s - l2
k:
	if 0 < J {
		goto l
	}
	t = E
m:
	K = t + 2
	L = 4
	N = c + K<<(uint(L)%32)
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	u = *(*int32)(unsafe.Add(a, uint32(N+L)))
	if uint32(u) < uint32(l2) {
		goto n
	}
	O = l2
o:
	P = m.Env.Memcmp(m, ar, l1, O)
	a = m.M
	if P != 0 {
		goto p
	}
	Q = u - l2
q:
	if 0 < Q {
		goto r
	}
	v = K
s:
	R = v + 1
	S = 4
	T = c + R<<(uint(S)%32)
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	w = *(*int32)(unsafe.Add(a, uint32(T+S)))
	if uint32(w) < uint32(l2) {
		goto t
	}
	U = l2
u:
	V = m.Env.Memcmp(m, as, l1, U)
	a = m.M
	if V != 0 {
		goto v
	}
	W = w - l2
w:
	if 0 < W {
		goto x
	}
	d = R
y:
	X = 4
	e = c + d<<(uint(X)%32)
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e+X)))
	if uint32(x) < uint32(l2) {
		goto z
	}
	Y = l2
A:
	au = m.Env.Memcmp(m, at, l1, Y)
	a = m.M
	if x != l2 {
		goto a
	}
	if au != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = f << 3
	g = m.Env.Malloc(m, aa)
	a = m.M
	if g == 0 {
		goto B
	}
	if int32(1)<<(uint(d)%32)&4369 != 0 {
		aj = 0
		goto C
	}
	ab = 0
	h = ab
	ac = ab
D:
	i = g + h
	ad = 4
	j = Z + h
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(j+ad)))
	if uint32(l) < uint32(k) {
		goto E
	}
	ae = l
F:
	*(*int32)(unsafe.Add(a, uint32(i+ad))) = ae
	if uint32(k) < uint32(l) {
		goto G
	}
	af = l
H:
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 12
	n = *(*int32)(unsafe.Add(a, uint32(j+8)))
	o = *(*int32)(unsafe.Add(a, uint32(j+ag)))
	if uint32(o) < uint32(n) {
		goto I
	}
	ah = o
J:
	*(*int32)(unsafe.Add(a, uint32(i+ag))) = ah
	if uint32(n) < uint32(o) {
		goto K
	}
	ai = o
L:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = ai
	y = ac + 2
	if f&-2 != y {
		h = h + 16
		ac = y
		goto D
	}
	if int32(1)<<(uint(d)%32)&3212 != 0 {
		goto M
	}
	aj = y
C:
	ak = aj << 3
	al = g + ak
	am = Z + ak
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	q = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if uint32(q) < uint32(p) {
		goto N
	}
	an = q
O:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = an
	if uint32(p) < uint32(q) {
		goto P
	}
	ao = q
Q:
	*(*int32)(unsafe.Add(a, uint32(al))) = ao
M:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn3211(m, b)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
R:
	m.G0 = b + 16
	return
b:
	B = l2
	goto c
d:
	D = C
	goto e
f:
	r = 0
	goto g
h:
	H = s
	goto i
j:
	J = I
	goto k
l:
	t = r
	goto m
n:
	O = u
	goto o
p:
	Q = P
	goto q
r:
	v = t
	goto s
t:
	U = w
	goto u
v:
	W = V
	goto w
x:
	d = v
	goto y
z:
	Y = x
	goto A
B:
	Fn194(m, 4, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aw)
	goto R
E:
	ae = k
	goto F
G:
	af = k
	goto H
I:
	ah = n
	goto J
K:
	ai = n
	goto L
N:
	an = p
	goto O
P:
	ao = p
	goto Q
}
func Fn3756(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ap, b, r, A, B, C, D, s, E, c, F, G, aq, t, H, I int32
	var J, u, K, L, N, ar, v, O, P, Q, w, R, S, T, as, x int32
	var U, V, W, d, X, e, at, y, Y, au, Z, f, aa, g, ab, h int32
	var ac, i, ad, j, k, l, ae, af, ag, n, o, ah, ai, z, aj, ak int32
	var al, am, p, q, an, ao, av, aw int32
	var ax, ay int64
	ap = m.G0
	b = ap - 16
	m.G0 = b
	r = 7
	A = m.G1
	if uint32(l2) < uint32(r) {
		goto b
	}
	B = r
c:
	C = m.Env.Memcmp(m, A+330961, l1, B)
	a = m.M
	if C != 0 {
		goto d
	}
	D = 7 - l2
e:
	if 0 < D {
		goto f
	}
	s = r
g:
	E = s + 3
	c = A + 589572
	F = 4
	G = c + E<<(uint(F)%32)
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	t = *(*int32)(unsafe.Add(a, uint32(G+F)))
	if uint32(t) < uint32(l2) {
		goto h
	}
	H = l2
i:
	I = m.Env.Memcmp(m, aq, l1, H)
	a = m.M
	if I != 0 {
		goto j
	}
	J = t - l2
k:
	if 0 < J {
		goto l
	}
	u = E
m:
	K = u + 2
	L = 4
	N = c + K<<(uint(L)%32)
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	v = *(*int32)(unsafe.Add(a, uint32(N+L)))
	if uint32(v) < uint32(l2) {
		goto n
	}
	O = l2
o:
	P = m.Env.Memcmp(m, ar, l1, O)
	a = m.M
	if P != 0 {
		goto p
	}
	Q = v - l2
q:
	if 0 < Q {
		goto r
	}
	w = K
s:
	R = w + 1
	S = 4
	T = c + R<<(uint(S)%32)
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	x = *(*int32)(unsafe.Add(a, uint32(T+S)))
	if uint32(x) < uint32(l2) {
		goto t
	}
	U = l2
u:
	V = m.Env.Memcmp(m, as, l1, U)
	a = m.M
	if V != 0 {
		goto v
	}
	W = x - l2
w:
	if 0 < W {
		goto x
	}
	d = R
y:
	X = 4
	e = c + d<<(uint(X)%32)
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(e+X)))
	if uint32(y) < uint32(l2) {
		goto z
	}
	Y = l2
A:
	au = m.Env.Memcmp(m, at, l1, Y)
	a = m.M
	if y != l2 {
		goto a
	}
	if au != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = f << 3
	g = m.Env.Malloc(m, aa)
	a = m.M
	if g == 0 {
		goto B
	}
	if d&-5 == 1 {
		aj = 0
		goto C
	}
	ab = 0
	h = ab
	ac = ab
D:
	i = g + h
	ad = 4
	j = Z + h
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(j+ad)))
	if uint32(l) < uint32(k) {
		goto E
	}
	ae = l
F:
	*(*int32)(unsafe.Add(a, uint32(i+ad))) = ae
	if uint32(k) < uint32(l) {
		goto G
	}
	af = l
H:
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 12
	n = *(*int32)(unsafe.Add(a, uint32(j+8)))
	o = *(*int32)(unsafe.Add(a, uint32(j+ag)))
	if uint32(o) < uint32(n) {
		goto I
	}
	ah = o
J:
	*(*int32)(unsafe.Add(a, uint32(i+ag))) = ah
	if uint32(n) < uint32(o) {
		goto K
	}
	ai = o
L:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = ai
	z = ac + 2
	if f&-2 != z {
		h = h + 16
		ac = z
		goto D
	}
	if int32(1)<<(uint(d)%32)&3721 != 0 {
		goto M
	}
	aj = z
C:
	ak = aj << 3
	al = g + ak
	am = Z + ak
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	q = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if uint32(q) < uint32(p) {
		goto N
	}
	an = q
O:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = an
	if uint32(p) < uint32(q) {
		goto P
	}
	ao = q
Q:
	*(*int32)(unsafe.Add(a, uint32(al))) = ao
M:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn3211(m, b)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
R:
	m.G0 = b + 16
	return
b:
	B = l2
	goto c
d:
	D = C
	goto e
f:
	s = 0
	goto g
h:
	H = t
	goto i
j:
	J = I
	goto k
l:
	u = s
	goto m
n:
	O = v
	goto o
p:
	Q = P
	goto q
r:
	w = u
	goto s
t:
	U = x
	goto u
v:
	W = V
	goto w
x:
	d = w
	goto y
z:
	Y = y
	goto A
B:
	Fn194(m, 4, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aw)
	goto R
E:
	ae = k
	goto F
G:
	af = k
	goto H
I:
	ah = n
	goto J
K:
	ai = n
	goto L
N:
	an = p
	goto O
P:
	ao = p
	goto Q
}
func Fn3760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, O, c, k, l, P, Q, R, S, T, U, V, W, n, X int32
	var Y, Z, aa, o, p, ab, ac, ad, ae, af, ag, ah, f, g, q, h int32
	var i, ai, aj, ak, d, al, aM, r, am, an, aN, ao, ap, s, aO, aq int32
	var aP, t, ar, as, at, au, av, aw, ax, u, v, ay, aQ, aR, aS, aT int32
	var aU, az, aA, aB, aC, aD, aE, w, x, aF, aG, aH, aI, aJ, aK, y int32
	var aL, z, A, B, C, D, E, F, G, H, I, J, K, L, N, b int32
	var aV int32
	j = 0
	if l1 != 0 {
		goto b
	}
	e = 0
	O = 1
	z = e
	A = O
	B = O
	C = e
	D = e
	E = e
	F = e
	G = e
	H = e
	I = e
	J = e
	K = j
	L = j
	N = j
a:
	b = m.Env.Malloc(m, int32(52))
	a = m.M
	if b != 0 {
		goto c
	}
	Fn2748(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+40))
	T = *(*int32)(unsafe.Add(a, uint32(c)+36))
	U = *(*int32)(unsafe.Add(a, uint32(c)+32))
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l1 == 1 {
		z = Q
		A = P
		B = R
		C = S
		D = T
		E = U
		F = V
		G = W
		H = X
		I = k
		J = l
		K = n
		L = Y
		N = Z
		goto a
	}
	aa = 1
	o = l0 + 52
	p = Q
	ab = P
	ac = R
	ad = S
	ae = T
	af = U
	ag = V
	ah = W
	f = k
	g = l
	q = X
	h = Y
	i = Z
	ai = l1*28 + -28
	aj = l ^ aa
	ak = k ^ aa
d:
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	al = 0
	if ac&1 == al {
		r = al
		goto e
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	r = aM
e:
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if q != 1 {
		ao = am
		goto f
	}
	an = 0
	if am == an {
		s = an
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = base.B2i32(n != aN)
f:
	if ao != 0 {
		goto h
	}
	ap = q
i:
	s = ap
g:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aq = 0
	if ab&1 == aq {
		t = aq
		goto j
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	t = aP
j:
	ar = p + aO
	if aj&1 == 0 {
		goto k
	}
	u = g
	v = i
	ay = 1
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ak&1 == 0 {
		goto m
	}
	w = f
	x = h
	aF = 1
n:
	aG = aQ | ad
	aH = aR | ae
	aI = aS & af
	aJ = aT & ag
	aK = aU | ah
	if uint32(ar) < uint32(p) {
		goto o
	}
	y = ar
p:
	aL = ai + -28
	if aL != 0 {
		o = o + 28
		p = y
		ab = t
		ac = r
		ad = aG
		ae = aH
		af = aI
		ag = aJ
		ah = aK
		f = w
		g = u
		q = s
		h = x
		i = v
		ai = aL
		aj = ay
		ak = aF
		goto d
	}
	z = y
	A = t
	B = r
	C = aG
	D = aH
	E = aI
	F = aJ
	G = aK
	H = s
	I = w
	J = u
	K = n
	L = x
	N = v
	goto a
h:
	ap = 0
	goto i
k:
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = g & base.B2i32(uint32(i) <= uint32(as))
	if at != 0 {
		goto q
	}
	au = as
r:
	if at != 0 {
		goto s
	}
	av = 1
t:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw != 0 {
		goto u
	}
	ax = 0
v:
	u = ax
	v = au
	ay = aw ^ 1
	goto l
q:
	au = i
	goto r
s:
	av = g
	goto t
u:
	ax = av
	goto v
m:
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = f & base.B2i32(uint32(az) <= uint32(h))
	if aA != 0 {
		goto w
	}
	aB = az
x:
	if aA != 0 {
		goto y
	}
	aC = 1
z:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aD != 0 {
		goto A
	}
	aE = 0
B:
	w = aE
	x = aB
	aF = aD ^ 1
	goto n
w:
	aB = h
	goto x
y:
	aC = f
	goto z
A:
	aE = aC
	goto B
o:
	y = -1
	goto p
c:
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(A)
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	return b
}
func Fn3788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, t, b, u, l, v, w, c, x, y, z, e, A, B, h, C int32
	var f, D, d, i, n, E, o, j, F, G, H, I, J, k, p, K int32
	var q, L, N, g, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, r, ar, as int64
	s = l2
	t = m.G0
	b = t - 272
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	switch u {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = z
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	e = 1114119
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	ah = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ak
	A = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	al = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	Fn3800(m, b+184, l1, b+8)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if B != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if h != C {
		goto b
	}
	f = l1 + 36
	D = m.G0
	d = D - 16
	m.G0 = d
	i = 4
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = n << 1
	if uint32(i) < uint32(o) {
		goto f
	}
	j = i
g:
	Fn3691(m, d+i, n, E, j, 4, 152)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, G, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	T = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = x
	X = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.Free(m, c)
	a = m.M
	e = y
	goto a
c:
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	l = 1114112
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v == 0 {
		e = l
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	m.Env.Free(m, w)
	a = m.M
	e = l
	goto a
e:
	L = m.G1
	N = m.G0
	g = N - 16
	m.G0 = g
	O = m.G2
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(O+69)<<32 | base.I64_extend_i32_u(g+15)
	P = m.G1
	Fn217(m, P+3861, g, L+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	k = J + h*152
	*(*int32)(unsafe.Add(a, uint32(k))) = -2
	base.MemoryCopy(m, k+4, b+184, int32(88))
	*(*uint8)(unsafe.Add(a, uint32(k)+92)) = uint8(s)
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = h + p
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = K + p
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869184
	r = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = r
	q = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = r
	ar = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	as = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = as
	m.G0 = b + 272
	return
f:
	j = o
	goto g
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	m.G0 = d + 16
	goto b
}
func Fn3792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, e, c, f, g, h, i, j, k, d, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q int32
	var R, l, n, o, p, q, r, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae, af int64
	s = m.G0
	b = s - 64
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == -1 {
		goto c
	}
	c = l1 + 40
	f = l1 + 28
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e != t {
		goto a
	}
	switch e + -13 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	case 4:
		goto f
	case 10:
		goto g
	}
b:
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	R = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = R
	l = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	P = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	S = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = T
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	ac = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ac
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Q
	ad = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = af
	return
c:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	return
g:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d != N {
		goto a
	}
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d != G {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k != H {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if j != I {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if i != J {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if h != K {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if g == L {
		goto b
	}
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d != A {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k != B {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if j != C {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if i != D {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if h != E {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if g != F {
		goto a
	}
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d != u {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k != v {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if j != w {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if i != x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if h != y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if g != z {
		goto a
	}
	goto b
	goto b
}
func Fn3800(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, i, n, v, e, w, o, x, g, j, p, q, r, d int32
	var k, s, y, c, z, A, f, l, B, C, h, D, E, F int32
	var G, H, I, J, K int64
	t = m.G0
	b = t - 112
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if u != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if i == 0 {
		goto c
	}
	n = i + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = n
	v = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	e = v + n*152
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	switch w + 3 {
	case 0:
		goto c
	case 1:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = i
	base.MemoryCopy(m, l0, l2, int32(88))
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = F + 1
	m.G0 = b + 112
	return
g:
	Fn2748(m, 88, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2748(m, 88, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	B = m.G1
	C = m.G0
	h = C - 16
	m.G0 = h
	D = m.G2
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(D+69)<<32 | base.I64_extend_i32_u(h+15)
	E = m.G1
	Fn217(m, E+3861, h, B+535068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	p = b + 8
	q = e + 12
	base.MemoryCopy(m, p, q, int32(80))
	if g != -1 {
		goto i
	}
	d = b + 12
b:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k != -1 {
		goto j
	}
	c = l2 + 12
a:
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	G = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	f = m.Env.Malloc(m, int32(88))
	a = m.M
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	base.MemoryCopy(m, f+8, q, int32(80))
	l = m.Env.Malloc(m, int32(88))
	a = m.M
	if l == 0 {
		goto g
	}
	base.MemoryCopy(m, l, l2, int32(88))
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	I = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = K
	goto f
c:
	o = m.G1
	Fn217(m, o+211340, 81, o+535052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if 1114111 < uint32(g) {
		goto k
	}
	r = 2
l:
	switch r {
	default:
		d = b + 4
		goto b
	case 1:
		goto m
	case 2:
		goto n
	case 4:
		goto o
	case 6:
		goto p
	case 7:
	}
	d = b + 16
	goto b
p:
	d = j + 88
	goto b
o:
	d = b + 32
	goto b
n:
	d = b + 64
	goto b
m:
	d = p
	goto b
k:
	r = g + -1114112
	goto l
j:
	if 1114111 < uint32(k) {
		goto q
	}
	s = 2
r:
	switch s {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	}
	c = l2 + 4
	goto a
y:
	c = l2 + 16
	goto a
x:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = y + 88
	goto a
w:
	c = l2 + 4
	goto a
v:
	c = l2 + 32
	goto a
u:
	c = l2 + 4
	goto a
t:
	c = l2 + 64
	goto a
s:
	c = l2 + 8
	goto a
q:
	s = k + -1114112
	goto r
}
func Fn3871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, e, A, B, u, C, v, ab, D, f, d, k, E, F, n, G int32
	var ac, ad, H, I, w, ae, af, ag, ah, ai, aj, J, K, L, o, x int32
	var y, N, O, P, l, g, j, Q, R, ak, h, al, S, am, i, an int32
	var T, ao, ap, U, aq, p, z, ar, q, as, b, at, au, av, aw, ax int32
	var ay, az, aA, r, aB, c, aC, aD, aE, aF, aG, aH, aI, aJ, V int32
	var s, W, X, t, Y, Z, aK int64
	aa = m.G0
	e = aa - 16
	m.G0 = e
	if l3 == 0 {
		goto a
	}
	A = 3
	B = l3 << (uint(A) % 32)
	u = l2 + 4
	C = B
	v = 0
c:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if ab != 0 {
		f = v
		goto d
	}
	D = C + -8
	if D != 0 {
		u = u + 8
		C = D
		v = v + 1
		goto c
	}
	f = int32(uint32(B+-8)>>(uint(A)%32)) + 1
d:
	if uint32(l3) < uint32(f) {
		goto e
	}
	if l3 == f {
		goto a
	}
	d = l3 - f
	k = l2 + f<<3
f:
	E = 16
	if uint32(d) < uint32(E) {
		goto g
	}
	F = E
h:
	n = m.Env.Writev(m, int32(2), k, F)
	a = m.M
	if n != -1 {
		goto i
	}
	G = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[70])))
	ad = m.G45
	H = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ac == G+595508 {
		goto j
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[70]))) = I + 595508
j:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(w)
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(w)
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[70])))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if ah != 0 {
		p = d
		z = k
		goto b
	}
	V = e + 8
k:
	aK = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
l:
	m.G0 = e + 16
	return
a:
	aJ = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aJ)
	goto l
m:
	aA = m.G1
	r = aA + 595704
	aB = m.G0
	c = aB - 32
	m.G0 = c
	if uint32(d) < uint32(g) {
		goto n
	}
	if uint32(d) < uint32(d) {
		goto o
	}
	aC = m.G2
	t = base.I64_extend_i32_u(aC+32) << 32
	if uint32(g) <= uint32(d) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t | base.I64_extend_i32_u(c+8)
	aD = m.G1
	Fn217(m, aD+1206, c+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = m.G1
	q = ar + 595704
	as = m.G0
	b = as - 32
	m.G0 = b
	if uint32(l3) < uint32(f) {
		goto q
	}
	if uint32(l3) < uint32(l3) {
		goto r
	}
	at = m.G2
	s = base.I64_extend_i32_u(at+32) << 32
	if uint32(f) <= uint32(l3) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	au = m.G1
	Fn217(m, au+1206, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if p != 0 {
		d = p
		k = z
		goto f
	}
	goto a
i:
	ai = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	aj = m.G1
	if n != 0 {
		goto t
	}
	V = aj + 595808
	goto k
g:
	F = d
	goto h
t:
	J = 3
	K = d << (uint(J) % 32)
	L = K
	o = n
	x = 0
	y = k + 4
u:
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(o) < uint32(N) {
		l = o
		g = x
		goto v
	}
	O = o - N
	P = L + -8
	if P != 0 {
		L = P
		o = O
		x = x + 1
		y = y + 8
		goto u
	}
	l = O
	g = int32(uint32(K+-8)>>(uint(J)%32)) + 1
v:
	if uint32(d) < uint32(g) {
		goto m
	}
	if d != g {
		goto w
	}
	if l != 0 {
		goto x
	}
	goto a
y:
	T = d - g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Q - l
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + l
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ap != 3 {
		p = T
		z = j
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.T0[aq].(func(*base.Module, int32))(m, U)
	a = m.M
	p = T
	z = j
	goto b
x:
	S = m.G1
	am = m.G0
	i = am - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 79
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = S + 474975
	an = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = S + 595688
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2772(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	j = k + g<<3
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(l) <= uint32(Q) {
		goto y
	}
	R = m.G1
	ak = m.G0
	h = ak - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 71
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = R + 474940
	al = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = R + 595672
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2772(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	az = m.G1
	Fn217(m, az+1881, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	ax = m.G2
	X = base.I64_extend_i32_u(ax+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X | base.I64_extend_i32_u(b+8)
	ay = m.G1
	Fn217(m, ay+1881, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	av = m.G2
	W = base.I64_extend_i32_u(av+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W | base.I64_extend_i32_u(b+8)
	aw = m.G1
	Fn217(m, aw+1824, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t | base.I64_extend_i32_u(c+8)
	aI = m.G1
	Fn217(m, aI+1881, c+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aG = m.G2
	Z = base.I64_extend_i32_u(aG+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z | base.I64_extend_i32_u(c+8)
	aH = m.G1
	Fn217(m, aH+1881, c+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aE = m.G2
	Y = base.I64_extend_i32_u(aE+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y | base.I64_extend_i32_u(c+8)
	aF = m.G1
	Fn217(m, aF+1824, c+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
