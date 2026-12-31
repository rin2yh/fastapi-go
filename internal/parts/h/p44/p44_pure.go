//go:build !arm64 && !amd64

package p44

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43"
	"math"
	"unsafe"
)

func Fn128(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, h, y, z, A, B, C, b, D, E, X, c, Y, i, Z, aa int32
	var ab, ac, ad, ae, p, q, F, G, r, H, I, af, J, ag, K, L int32
	var d, s, ah, ai, t, aj, u, e, ak, f, j, v, N, O, P, k int32
	var Q, l, R, al, am, n, S, T, an, ao, w, x, U, V, W, ap int32
	var aq, g int32
	_, _, _ = ai, aj, ak
	o = 0
	if l1 == o {
		g = o
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h < 1 {
		g = o
		goto a
	}
	y = h & 3
	z = 4
	A = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	B = 0
	if uint32(h) < uint32(z) {
		F = B
		G = B
		goto d
	}
	C = 0
	b = A
	D = C
	E = C
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	c = 4
	Y = *(*int32)(unsafe.Add(a, uint32(X+c)))
	i = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b+c)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+c)))
	ab = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+c)))
	ad = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+c)))
	p = D + base.B2i32(Y == i) + base.B2i32(aa == i) + base.B2i32(ac == i) + base.B2i32(ae == i)
	q = E + c
	if h&2147483644 != q {
		b = b + 16
		D = p
		E = q
		goto e
	}
	if y == 0 {
		d = p
		goto f
	}
	F = p
	G = q
d:
	r = A + G<<2
	H = y
	I = F
g:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	J = 4
	ag = *(*int32)(unsafe.Add(a, uint32(af+J)))
	K = I + base.B2i32(ag == 0)
	L = H + -1
	if L != 0 {
		r = r + J
		H = L
		I = K
		goto g
	}
	d = K
f:
	s = 0
	if d == s {
		g = s
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(d) < 1073741825 {
		goto h
	}
	ai = Fn4493(m)
	a = m.M
	f = 0
b:
	if f == 0 {
		g = s
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < 1 {
		goto c
	}
	v = f + 8
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = 0
	if j == 1 {
		U = O
		V = O
		goto i
	}
	P = 0
	k = N
	Q = P
	l = P
j:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	al = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if al != 0 {
		n = l
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(v+l<<2))) = am
	n = l + 1
k:
	S = 4
	T = *(*int32)(unsafe.Add(a, uint32(k+S)))
	an = *(*int32)(unsafe.Add(a, uint32(T+S)))
	if an != 0 {
		w = n
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(v+n<<2))) = ao
	w = n + 1
l:
	x = Q + 2
	if j&2147483646 != x {
		k = k + 8
		Q = x
		l = w
		goto j
	}
	if j&1 == 0 {
		goto c
	}
	U = x
	V = w
i:
	W = *(*int32)(unsafe.Add(a, uint32(N+U<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if ap != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(v+V<<2))) = aq
c:
	g = f
a:
	return g
h:
	if d != 0 {
		goto m
	}
	t = 0
n:
	if !(uint32(t) < 4294967284) {
		aj = Fn4493(m)
		a = m.M
		f = 0
		goto b
	}
	u = t + 12
	e = Fn5197(m, ah, u)
	a = m.M
	if e != 0 {
		goto o
	}
	ak = Fn4493(m)
	a = m.M
	f = 0
	goto b
m:
	t = d<<2 + -4
	goto n
o:
	if u == 0 {
		goto p
	}
	base.MemoryFill(m, e, int32(0), u)
p:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	f = e
	goto b
}
func Fn129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, y, z, A, B, C, D, d, W, e, X, h, Y, Z int32
	var aa, ab, ac, ad, o, p, E, F, G, H, q, ae, I, af, J, K int32
	var i, j, ag, ah, r, ai, s, f, aj, c, t, L, N, O, k, P int32
	var l, Q, ak, al, n, R, S, am, an, u, v, T, U, V, ao, ap int32
	var g int32
	_, _, _ = ah, ai, aj
	if l1 == 0 {
		return 0
	}
	w = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b < 1 {
		i = w
		goto c
	}
	x = b & 3
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	A = 0
	if uint32(b) < uint32(y) {
		E = A
		F = A
		goto d
	}
	B = 0
	C = B
	D = B
	d = z
e:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	e = 4
	X = *(*int32)(unsafe.Add(a, uint32(W+e)))
	h = 0
	Y = *(*int32)(unsafe.Add(a, uint32(d+e)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+e)))
	aa = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+e)))
	ac = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+e)))
	o = C + base.B2i32(X == h) + base.B2i32(Z == h) + base.B2i32(ab == h) + base.B2i32(ad == h)
	p = D + e
	if b&2147483644 != p {
		C = o
		D = p
		d = d + 16
		goto e
	}
	if x == 0 {
		i = o
		goto c
	}
	E = o
	F = p
d:
	G = E
	H = x
	q = z + F<<2
f:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	I = 4
	af = *(*int32)(unsafe.Add(a, uint32(ae+I)))
	J = G + base.B2i32(af == 0)
	K = H + -1
	if K != 0 {
		G = J
		H = K
		q = q + I
		goto f
	}
	i = J
c:
	if b == i {
		g = w
		goto a
	}
	j = b - i
	ag = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(j) < 1073741825 {
		goto g
	}
	ah = Fn4493(m)
	a = m.M
	c = 0
b:
	if c == 0 {
		g = c
		goto a
	}
	if b < 1 {
		g = c
		goto a
	}
	t = c + 8
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	N = 0
	if b == 1 {
		T = N
		U = N
		goto h
	}
	O = 0
	k = O
	P = O
	l = L
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if ak == 0 {
		n = k
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(t+k<<2))) = al
	n = k + 1
j:
	R = 4
	S = *(*int32)(unsafe.Add(a, uint32(l+R)))
	am = *(*int32)(unsafe.Add(a, uint32(S+R)))
	if am == 0 {
		u = n
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(t+n<<2))) = an
	u = n + 1
k:
	v = P + 2
	if b&2147483646 != v {
		k = u
		P = v
		l = l + 8
		goto i
	}
	if b&1 == 0 {
		g = c
		goto a
	}
	T = u
	U = v
h:
	V = *(*int32)(unsafe.Add(a, uint32(L+U<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if ao == 0 {
		g = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(t+T<<2))) = ap
	g = c
a:
	return g
g:
	if j != 0 {
		goto l
	}
	r = 0
m:
	if !(uint32(r) < 4294967284) {
		ai = Fn4493(m)
		a = m.M
		c = 0
		goto b
	}
	s = r + 12
	f = Fn5197(m, ag, s)
	a = m.M
	if f != 0 {
		goto n
	}
	aj = Fn4493(m)
	a = m.M
	c = 0
	goto b
l:
	r = j<<2 + -4
	goto m
n:
	if s == 0 {
		goto o
	}
	base.MemoryFill(m, f, int32(0), s)
o:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	c = f
	goto b
}
func Fn155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var D, e, i, o, s, E, F, G, t, H, I, J, u, K, L, N int32
	var v, w, f, O, x, P, Q, b, g, y, R, S, z, T, U, p int32
	var k, l, q, A, V, W, X, c, n, B, h, Y, j, Z, d, C int32
	var r int32
	_ = Y
	if l3 == 0 {
		if l4 != 0 {
			v = -1
		} else {
			v = 114
		}
		if l2 != 0 {
			w = v
		} else {
			w = -1
		}
		f = w
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(l3)))
		e = *(*int32)(unsafe.Add(a, uint32(D+4)))
		i = *(*int32)(unsafe.Add(a, uint32(e+16)))
		o = i & 32
		switch int32(uint32(i)>>2)&7 + -1 {
		case 0:
			if o == 0 {
				F = *(*int32)(unsafe.Add(a, uint32(e+28)))
				G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
				f = G
			} else {
				if i&64 != 0 {
					s = 20
				} else {
					s = 28
				}
				E = int32(*(*uint8)(unsafe.Add(a, uint32(e+s))))
				f = E
			}
		case 1:
			if o == 0 {
				I = *(*int32)(unsafe.Add(a, uint32(e+28)))
				J = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
				f = J
			} else {
				if i&64 != 0 {
					t = 20
				} else {
					t = 28
				}
				H = int32(*(*uint16)(unsafe.Add(a, uint32(e+t))))
				f = H
			}
		default:
			if o == 0 {
				L = *(*int32)(unsafe.Add(a, uint32(e+28)))
				N = *(*int32)(unsafe.Add(a, uint32(L)))
				f = N
			} else {
				if i&64 != 0 {
					u = 20
				} else {
					u = 28
				}
				K = *(*int32)(unsafe.Add(a, uint32(e+u)))
				f = K
			}
		}
	}
	if l4 != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(l4)))
		x = O
	} else {
		x = 0
	}
	if l1 != 0 {
		b = Fn5197(m, l10, 36)
		a = m.M
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(b))) = 18
			*(*int32)(unsafe.Add(a, uint32(b+32))) = l9
			*(*int32)(unsafe.Add(a, uint32(b+28))) = l8
			*(*int32)(unsafe.Add(a, uint32(b+24))) = l7
			*(*int32)(unsafe.Add(a, uint32(b+20))) = l6
			*(*int32)(unsafe.Add(a, uint32(b+12))) = x
			*(*int32)(unsafe.Add(a, uint32(b+8))) = f
			*(*int32)(unsafe.Add(a, uint32(b+4))) = l1
			g = b
		} else {
			g = 0
		}
	} else {
		P = 0
		Q = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, Q, 16888540)
		a = m.M
		g = P
	}
	if l2 != 0 {
		if g != 0 {
			if l3 == 0 {
				if l4 == 0 {
					p = l5 + 32
					k = l8
					l = l9
				} else {
					z = *(*int32)(unsafe.Add(a, uint32(l4)))
					T = *(*int32)(unsafe.Add(a, uint32(z+24)))
					U = *(*int32)(unsafe.Add(a, uint32(z+20)))
					p = l4 + 4
					k = U
					l = T + 1
				}
			} else {
				y = *(*int32)(unsafe.Add(a, uint32(l3)))
				R = *(*int32)(unsafe.Add(a, uint32(y+24)))
				S = *(*int32)(unsafe.Add(a, uint32(y+20)))
				p = l3 + 4
				k = S
				l = R
			}
			q = 0
			A = *(*int32)(unsafe.Add(a, uint32(p)))
			V = *(*int32)(unsafe.Add(a, uint32(l0+20)))
			if A != 0 {
				c = Fn5197(m, V, 36)
				a = m.M
				if c != 0 {
					*(*int32)(unsafe.Add(a, uint32(c))) = 22
					*(*int32)(unsafe.Add(a, uint32(c+32))) = l + -1
					*(*int32)(unsafe.Add(a, uint32(c+28))) = k
					*(*int32)(unsafe.Add(a, uint32(c+24))) = l7 + 1
					*(*int32)(unsafe.Add(a, uint32(c+20))) = l6
					*(*int32)(unsafe.Add(a, uint32(c+8))) = q
					*(*int32)(unsafe.Add(a, uint32(c+4))) = A
					n = c
				} else {
					n = 0
				}
			} else {
				W = 0
				X = *(*int32)(unsafe.Add(a, _consts[0]))
				Fn4467(m, X, 16791637)
				a = m.M
				n = W
			}
			if n == 0 {
				r = q
			} else {
				B = 16
				h = Fn5197(m, l10, B)
				a = m.M
				if h != 0 {
					base.MemoryFill(m, h, int32(0), B)
					*(*int32)(unsafe.Add(a, uint32(h+4))) = h + 8
					*(*int32)(unsafe.Add(a, uint32(h))) = 2
					j = h
				} else {
					Y = Fn4493(m)
					a = m.M
					j = 0
				}
				if j == 0 {
					r = q
				} else {
					*(*int32)(unsafe.Add(a, uint32(j+12))) = g
					*(*int32)(unsafe.Add(a, uint32(j+8))) = n
					Z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
					d = Fn5197(m, Z, 36)
					a = m.M
					if d == 0 {
					} else {
						C = 20
						*(*int32)(unsafe.Add(a, uint32(d))) = C
						*(*int32)(unsafe.Add(a, uint32(d+32))) = l
						*(*int32)(unsafe.Add(a, uint32(d+28))) = k
						*(*int32)(unsafe.Add(a, uint32(d+24))) = l7
						*(*int32)(unsafe.Add(a, uint32(d+C))) = l6
						*(*int32)(unsafe.Add(a, uint32(d+4))) = j
					}
					r = d
				}
			}
			return r
		}
		return g
	}
	return g
}
func Fn297(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, e, j, y, z, am, A, B, C, D, an, f, ao, k, ap int32
	var aq, ar, as, E, F, G, H, I, at, au, av, l, aw, J, ax, K int32
	var L, N, ay, az, aA, n, aB, O, aC, P, Q, o, R, p, aD, q int32
	var S, r, T, U, g, V, aE, aF, aG, aH, aI, d, h, aJ, W, aK int32
	var X, aL, Y, aM, Z, aN, aO, aP, s, aQ, aa, aR, ab, ac, aS, aT int32
	var ad, t, aU, u, ae, v, af, ag, i, ah, aV, aW, aX, b, aY, ai int32
	var aZ, aj, a0, ak, c, al, a1 int32
	w = l0 + 88
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	if x == 4000 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto k
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao != 0 {
		c = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k != ap {
		goto f
	}
	aq = Fn64(m, l0)
	a = m.M
	if -1 < aq {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	c = 0
a:
	al = l0 + 88
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a1 + -1
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, an, 16891482)
	a = m.M
	goto e
k:
	j = m.G0
	y = *(*int32)(unsafe.Add(a, uint32(e+788)))
	z = 8192
	if uint32(y+z) < uint32(j) {
		D = 0
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if am != 0 {
		B = 1
		C = y
		goto n
	}
	Fn4007(m, e)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e+788)))
	B = base.B2i32(uint32(j) <= uint32(A+z))
	C = A
n:
	D = B & base.B2i32(uint32(C+-16384) <= uint32(j))
m:
	m.G0 = j
	if D == 0 {
		goto e
	}
	goto d
f:
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = *(*int32)(unsafe.Add(a, uint32(as+k<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(E+16)))
	G = 12
	H = *(*int32)(unsafe.Add(a, uint32(E+G)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	at = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	if I != at {
		l = I
		goto o
	}
	au = Fn64(m, l0)
	a = m.M
	if au < 0 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = av
o:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = *(*int32)(unsafe.Add(a, uint32(aw+l<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	if ax != 588 {
		K = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	K = J
q:
	L = K
r:
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if N != ay {
		n = N
		goto s
	}
	az = Fn64(m, l0)
	a = m.M
	if az < 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = aA
s:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = *(*int32)(unsafe.Add(a, uint32(aB+n<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if aC != 650 {
		P = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	P = O
u:
	Q = P
v:
	if Q == 0 {
		goto c
	}
	o = Fn165(m, l0)
	a = m.M
	if o == 0 {
		goto c
	}
	R = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p+-1 < R {
		g = R
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = p<<2 + aD + -4
	S = p
w:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(T+-4) < 3 {
		goto x
	}
	if T != 0 {
		g = r
		goto g
	}
x:
	U = S + -1
	if 0 < U {
		q = q + -4
		S = U
		goto w
	}
	g = r
g:
	if g == 0 {
		c = f
		goto a
	}
	V = 20
	aE = *(*int32)(unsafe.Add(a, uint32(g+V)))
	aF = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	if o != 0 {
		goto y
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aI, 16866965)
	a = m.M
	h = aH
h:
	if h == 0 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ == 0 {
		c = h
		goto a
	}
z:
	W = 0
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, uint32(aK+88)))
	if X == W {
		Y = W
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = aL
A:
	if Y == 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
l:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar != 0 {
		c = f
		goto a
	}
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	aM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aM != 0 {
		c = f
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Z != aN {
		s = Z
		goto B
	}
	aO = Fn64(m, l0)
	a = m.M
	if aO < 0 {
		goto C
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = aP
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(aQ+s<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aR != 588 {
		ab = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s + 1
	ab = aa
D:
	ac = ab
E:
	if ac == 0 {
		goto i
	}
	aS = Fn192(m, l0)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT != 0 {
		goto i
	}
	ad = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if t+-1 < ad {
		i = ad
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = t<<2 + aU + -4
	ae = t
F:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(af+-4) < 3 {
		goto G
	}
	if af != 0 {
		i = v
		goto j
	}
G:
	ag = ae + -1
	if 0 < ag {
		u = u + -4
		ae = ag
		goto F
	}
	i = v
j:
	if i == 0 {
		c = f
		goto a
	}
	ah = 20
	aV = *(*int32)(unsafe.Add(a, uint32(i+ah)))
	aW = *(*int32)(unsafe.Add(a, uint32(i+24)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0+ah)))
	b = Fn5197(m, aX, 36)
	a = m.M
	if b == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 14
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aW
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aV
	*(*int32)(unsafe.Add(a, uint32(b+24))) = F
	*(*int32)(unsafe.Add(a, uint32(b+20))) = H
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aS
H:
	if b == 0 {
		goto I
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY == 0 {
		c = b
		goto a
	}
I:
	ai = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, uint32(aZ+88)))
	if aj == ai {
		ak = ai
		goto J
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = a0
J:
	if ak == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	L = 0
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Q = 0
	goto v
y:
	d = Fn5197(m, aG, 36)
	a = m.M
	if d == 0 {
		h = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 15
	*(*int32)(unsafe.Add(a, uint32(d+32))) = aF
	*(*int32)(unsafe.Add(a, uint32(d+28))) = aE
	*(*int32)(unsafe.Add(a, uint32(d+24))) = F
	*(*int32)(unsafe.Add(a, uint32(d+20))) = H
	*(*int32)(unsafe.Add(a, uint32(d+4))) = o
	h = d
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ac = 0
	goto E
}
func Fn400(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, e, k, v, w, am, x, y, z, A, an, f, ao, n, ap int32
	var aq, ar, as, B, at, C, au, D, av, aw, ax, o, ay, d, az, aA int32
	var E, F, aB, aC, G, aD, aE, aF, aG, H, g, I, J, h, l, K int32
	var L, aH, N, O, P, Q, aI, aJ, R, aK, aL, aM, p, aN, S, aO int32
	var T, U, V, aP, W, aQ, X, aR, Y, Z, aS, aa, aT, ab, ac, q int32
	var aU, r, ad, s, ae, af, i, ag, ah, aV, aW, aX, aY, aZ, b, j int32
	var a0, ai, a1, aj, a2, ak, c, al, a3 int32
	t = l0 + 88
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	if u == 4000 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto n
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao != 0 {
		c = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != ap {
		goto f
	}
	aq = Fn64(m, l0)
	a = m.M
	if -1 < aq {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = f
a:
	al = l0 + 88
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a3 + -1
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, an, 16891482)
	a = m.M
	goto e
n:
	k = m.G0
	v = *(*int32)(unsafe.Add(a, uint32(e+788)))
	w = 8192
	if uint32(v+w) < uint32(k) {
		A = 0
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if am != 0 {
		y = 1
		z = v
		goto q
	}
	Fn4007(m, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e+788)))
	y = base.B2i32(uint32(k) <= uint32(x+w))
	z = x
q:
	A = y & base.B2i32(uint32(z+-16384) <= uint32(k))
p:
	m.G0 = k
	if A == 0 {
		goto e
	}
	goto d
f:
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(as+n<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(B+16)))
	C = 12
	au = *(*int32)(unsafe.Add(a, uint32(B+C)))
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	av = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	if D != av {
		o = D
		goto r
	}
	aw = Fn64(m, l0)
	a = m.M
	if aw < 0 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = ax
r:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(ay+o<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az != 1 {
		H = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o + 1
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	E = Fn793(m, aA)
	a = m.M
	if E != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
b:
	if g == 0 {
		goto h
	}
	I = l0 + 88
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	if J == 4000 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto u
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar != 0 {
		c = f
		goto a
	}
	goto f
j:
	aa = l0 + 88
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aT + ab
	ac = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q+ab < ac {
		i = ac
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = q<<2 + aU + -4
	ad = q
v:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(ae+-4) < 3 {
		goto w
	}
	if ae != 0 {
		i = s
		goto k
	}
w:
	af = ad + -1
	if 0 < af {
		r = r + -4
		ad = af
		goto v
	}
	i = s
k:
	if i == 0 {
		c = f
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ah = 20
	aV = *(*int32)(unsafe.Add(a, uint32(i+ah)))
	aW = *(*int32)(unsafe.Add(a, uint32(i+24)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0+ah)))
	if ag != 0 {
		goto x
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aZ, 16875858)
	a = m.M
	j = aY
l:
	if j == 0 {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 == 0 {
		c = j
		goto a
	}
y:
	ai = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, uint32(a1+88)))
	if aj == ai {
		ak = ai
		goto z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = a2
z:
	if ak == 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	c = f
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto b
g:
	g = H
	goto b
t:
	F = Fn75(m, l0, E)
	a = m.M
	if F == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		g = 0
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aC = *(*int32)(unsafe.Add(a, uint32(d+16)))
	G = 20
	aD = *(*int32)(unsafe.Add(a, uint32(d+G)))
	aE = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	aG = Fn3795(m, F, 1, aB, aC, aD, aE, aF)
	a = m.M
	H = aG
	goto g
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if R != aK {
		p = R
		goto A
	}
	aL = Fn64(m, l0)
	a = m.M
	if aL < 0 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = aM
A:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = *(*int32)(unsafe.Add(a, uint32(aN+p<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(S)))
	if aO != 11 {
		T = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	T = S
C:
	U = T
D:
	if U == 0 {
		goto c
	}
	V = Fn269(m, l0)
	a = m.M
	if V == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP == 0 {
		goto j
	}
	W = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, uint32(aQ+88)))
	if X == W {
		Y = W
		goto E
	}
	aR = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = aR
E:
	if Y == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
c:
	Z = l0 + 88
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aS + -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aI, 16891482)
	a = m.M
	goto m
u:
	l = m.G0
	K = *(*int32)(unsafe.Add(a, uint32(h+788)))
	L = 8192
	if uint32(K+L) < uint32(l) {
		Q = 0
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if aH != 0 {
		O = 1
		P = K
		goto G
	}
	Fn4007(m, h)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(h+788)))
	O = base.B2i32(uint32(l) <= uint32(N+L))
	P = N
G:
	Q = O & base.B2i32(uint32(P+-16384) <= uint32(l))
F:
	m.G0 = l
	if Q == 0 {
		goto m
	}
	goto i
B:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	U = 0
	goto D
x:
	b = Fn5197(m, aX, 28)
	a = m.M
	if b == 0 {
		j = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aW
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aV
	*(*int32)(unsafe.Add(a, uint32(b+16))) = at
	*(*int32)(unsafe.Add(a, uint32(b+12))) = au
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+4))) = V
	j = b
	goto l
}
func Fn417(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, e, k, y, z, ak, A, B, C, D, al, am, f, an, ao int32
	var ap, aq, E, F, G, H, ar, I, as, at, au, l, av, J, aw, K int32
	var L, n, N, o, ax, p, O, q, P, Q, g, R, ay, az, aA, aB int32
	var aC, b, S, h, aD, T, aE, U, aF, V, aG, W, aH, aI, aJ, r int32
	var aK, X, aL, Y, Z, s, aa, t, aM, u, ab, v, ac, ad, i, ae int32
	var aN, aO, aP, aQ, aR, c, af, j, aS, ag, aT, ah, aU, ai, d, aj int32
	var aV int32
	w = l0 + 88
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	if x == 4000 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto l
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if am != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	an = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != an {
		goto e
	}
	ao = Fn64(m, l0)
	a = m.M
	if -1 < ao {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	d = 0
b:
	aj = l0 + 88
	aV = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aV + -1
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, al, 16891482)
	a = m.M
	goto d
l:
	k = m.G0
	y = *(*int32)(unsafe.Add(a, uint32(e+788)))
	z = 8192
	if uint32(y+z) < uint32(k) {
		D = 0
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if ak != 0 {
		B = 1
		C = y
		goto o
	}
	Fn4007(m, e)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e+788)))
	B = base.B2i32(uint32(k) <= uint32(A+z))
	C = A
o:
	D = B & base.B2i32(uint32(C+-16384) <= uint32(k))
n:
	m.G0 = k
	if D == 0 {
		goto d
	}
	goto c
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = *(*int32)(unsafe.Add(a, uint32(aq+f<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(E+16)))
	G = *(*int32)(unsafe.Add(a, uint32(E+12)))
	H = Fn79(m, l0)
	a = m.M
	if H != 0 {
		d = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if I != as {
		l = I
		goto p
	}
	at = Fn64(m, l0)
	a = m.M
	if at < 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = au
p:
	av = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = *(*int32)(unsafe.Add(a, uint32(av+l<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	if aw != 14 {
		K = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	K = J
r:
	L = K
s:
	if L == 0 {
		goto f
	}
	n = Fn79(m, l0)
	a = m.M
	if n == 0 {
		goto f
	}
	N = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o+-1 < N {
		g = N
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = o<<2 + ax + -4
	O = o
t:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(P+-4) < 3 {
		goto u
	}
	if P != 0 {
		g = q
		goto g
	}
u:
	Q = O + -1
	if 0 < Q {
		p = p + -4
		O = Q
		goto t
	}
	g = q
g:
	if g == 0 {
		goto a
	}
	R = 20
	ay = *(*int32)(unsafe.Add(a, uint32(g+R)))
	az = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0+R)))
	if n != 0 {
		goto v
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aC, 16850416)
	a = m.M
	h = aB
h:
	if h == 0 {
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aD == 0 {
		d = h
		goto b
	}
w:
	T = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(aE+88)))
	if U == T {
		V = T
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = aF
x:
	if V == 0 {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
m:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ap != 0 {
		goto a
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if W != aH {
		r = W
		goto y
	}
	aI = Fn64(m, l0)
	a = m.M
	if aI < 0 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = aJ
y:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	X = *(*int32)(unsafe.Add(a, uint32(aK+r<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(X)))
	if aL != 15 {
		Y = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	Y = X
A:
	Z = Y
B:
	if Z == 0 {
		goto i
	}
	s = Fn79(m, l0)
	a = m.M
	if s == 0 {
		goto i
	}
	aa = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if t+-1 < aa {
		i = aa
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = t<<2 + aM + -4
	ab = t
C:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(ac+-4) < 3 {
		goto D
	}
	if ac != 0 {
		i = v
		goto j
	}
D:
	ad = ab + -1
	if 0 < ad {
		u = u + -4
		ab = ad
		goto C
	}
	i = v
j:
	if i == 0 {
		goto a
	}
	ae = 20
	aN = *(*int32)(unsafe.Add(a, uint32(i+ae)))
	aO = *(*int32)(unsafe.Add(a, uint32(i+24)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	if s != 0 {
		goto E
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aR, 16850416)
	a = m.M
	j = aQ
k:
	if j == 0 {
		goto F
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS == 0 {
		d = j
		goto b
	}
F:
	ag = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(aT+88)))
	if ah == ag {
		ai = ag
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = aU
G:
	if ai == 0 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	L = 0
	goto s
v:
	b = Fn5197(m, aA, 36)
	a = m.M
	if b == 0 {
		h = 0
		goto h
	}
	S = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	*(*int32)(unsafe.Add(a, uint32(b+32))) = az
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ay
	*(*int32)(unsafe.Add(a, uint32(b+24))) = F
	*(*int32)(unsafe.Add(a, uint32(b+20))) = G
	*(*int32)(unsafe.Add(a, uint32(b+8))) = n
	*(*int32)(unsafe.Add(a, uint32(b+S))) = 3
	h = b
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Z = 0
	goto B
E:
	c = Fn5197(m, aP, 36)
	a = m.M
	if c == 0 {
		j = 0
		goto k
	}
	af = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	*(*int32)(unsafe.Add(a, uint32(c+32))) = aO
	*(*int32)(unsafe.Add(a, uint32(c+28))) = aN
	*(*int32)(unsafe.Add(a, uint32(c+24))) = F
	*(*int32)(unsafe.Add(a, uint32(c+20))) = G
	*(*int32)(unsafe.Add(a, uint32(c+8))) = s
	*(*int32)(unsafe.Add(a, uint32(c+af))) = 4
	j = c
	goto k
}
func Fn434(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, B, h, o, C, D, aF, E, F, G, H, aG, aH, i, aI, aJ int32
	var aK, aL, I, J, K, L, N, aM, aN, O, aO, P, aP, Q, p, aQ int32
	var aR, f, R, aS, aT, S, aU, aV, aW, q, aX, T, aY, U, V, W int32
	var X, aZ, a0, Y, a1, Z, a2, aa, r, a3, a4, d, ab, a5, ac, s int32
	var a6, t, ad, u, ae, af, j, ag, a7, a8, a9, ba, bb, b, ah, k int32
	var bc, ai, bd, aj, be, ak, bf, al, bg, bh, bi, v, bj, am, bk, an int32
	var ao, ap, aq, bl, bm, ar, bn, as, bo, at, w, bp, bq, e, au, br int32
	var av, x, bs, y, aw, z, ax, ay, l, az, bt, bu, bv, bw, bx, c int32
	var aA, n, by, aB, bz, aC, bA, aD, g, aE, bB int32
	A = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + 1
	if B == 4000 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto o
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aH != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != aI {
		goto h
	}
	aJ = Fn64(m, l0)
	a = m.M
	if -1 < aJ {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	g = 0
b:
	aE = l0 + 88
	bB = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bB + -1
	return g
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aG, 16891482)
	a = m.M
	goto g
o:
	o = m.G0
	C = *(*int32)(unsafe.Add(a, uint32(h+788)))
	D = 8192
	if uint32(C+D) < uint32(o) {
		H = 0
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if aF != 0 {
		F = 1
		G = C
		goto r
	}
	Fn4007(m, h)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(h+788)))
	F = base.B2i32(uint32(o) <= uint32(E+D))
	G = E
r:
	H = F & base.B2i32(uint32(G+-16384) <= uint32(o))
q:
	m.G0 = o
	if H == 0 {
		goto g
	}
	goto f
h:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = *(*int32)(unsafe.Add(a, uint32(aL+i<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(I+16)))
	K = *(*int32)(unsafe.Add(a, uint32(I+12)))
	L = l0 + 88
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N + 1
	if N == 4000 {
		goto s
	}
	aM = Fn5331(m)
	a = m.M
	aN = Fn4006(m, aM, 1)
	a = m.M
	if aN == 0 {
		goto t
	}
s:
	Fn95(m, l0)
	a = m.M
t:
	O = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO != 0 {
		f = O
		goto c
	}
	P = l0 + 8
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = Fn79(m, l0)
	a = m.M
	if Q == 0 {
		goto u
	}
	p = Fn132(m, l0, Q)
	a = m.M
	if p == 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ == 0 {
		f = p
		goto c
	}
v:
	aR = Fn4469(m)
	a = m.M
	if aR == 0 {
		f = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
c:
	R = l0 + 88
	aS = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aS + -1
	if f != 0 {
		g = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if S != aU {
		q = S
		goto w
	}
	aV = Fn64(m, l0)
	a = m.M
	if aV < 0 {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = aW
w:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(aX+q<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	if aY != 14 {
		U = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	U = T
y:
	V = U
z:
	if V == 0 {
		goto i
	}
	W = l0 + 88
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = X + 1
	if X == 4000 {
		goto A
	}
	aZ = Fn5331(m)
	a = m.M
	a0 = Fn4006(m, aZ, 1)
	a = m.M
	if a0 == 0 {
		goto B
	}
A:
	Fn95(m, l0)
	a = m.M
B:
	Y = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 != 0 {
		d = Y
		goto d
	}
	Z = l0 + 8
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = Fn79(m, l0)
	a = m.M
	if aa == 0 {
		goto C
	}
	r = Fn132(m, l0, aa)
	a = m.M
	if r == 0 {
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 == 0 {
		d = r
		goto d
	}
D:
	a4 = Fn4469(m)
	a = m.M
	if a4 == 0 {
		d = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
d:
	ab = l0 + 88
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a5 + -1
	if d == 0 {
		goto i
	}
	ac = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if s+-1 < ac {
		j = ac
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = s<<2 + a6 + -4
	ad = s
E:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ae+-4) < 3 {
		goto F
	}
	if ae != 0 {
		j = u
		goto j
	}
F:
	af = ad + -1
	if 0 < af {
		t = t + -4
		ad = af
		goto E
	}
	j = u
j:
	if j == 0 {
		goto a
	}
	ag = 20
	a7 = *(*int32)(unsafe.Add(a, uint32(j+ag)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	if d != 0 {
		goto G
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bb, 16850416)
	a = m.M
	k = ba
k:
	if k == 0 {
		goto H
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bc == 0 {
		g = k
		goto b
	}
H:
	ai = 0
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, uint32(bd+88)))
	if aj == ai {
		ak = ai
		goto I
	}
	be = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = be
I:
	if ak == 0 {
		g = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
p:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK != 0 {
		goto a
	}
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(P))) = aP
	f = O
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if al != bg {
		v = al
		goto J
	}
	bh = Fn64(m, l0)
	a = m.M
	if bh < 0 {
		goto K
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = bi
J:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	am = *(*int32)(unsafe.Add(a, uint32(bj+v<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(am)))
	if bk != 15 {
		an = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v + 1
	an = am
L:
	ao = an
M:
	if ao == 0 {
		goto l
	}
	ap = l0 + 88
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq + 1
	if aq == 4000 {
		goto N
	}
	bl = Fn5331(m)
	a = m.M
	bm = Fn4006(m, bl, 1)
	a = m.M
	if bm == 0 {
		goto O
	}
N:
	Fn95(m, l0)
	a = m.M
O:
	ar = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bn != 0 {
		e = ar
		goto e
	}
	as = l0 + 8
	bo = *(*int32)(unsafe.Add(a, uint32(as)))
	at = Fn79(m, l0)
	a = m.M
	if at == 0 {
		goto P
	}
	w = Fn132(m, l0, at)
	a = m.M
	if w == 0 {
		goto Q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bp == 0 {
		e = w
		goto e
	}
Q:
	bq = Fn4469(m)
	a = m.M
	if bq == 0 {
		e = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
e:
	au = l0 + 88
	br = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = br + -1
	if e == 0 {
		goto l
	}
	av = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if x+-1 < av {
		l = av
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = x<<2 + bs + -4
	aw = x
R:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(ax+-4) < 3 {
		goto S
	}
	if ax != 0 {
		l = z
		goto m
	}
S:
	ay = aw + -1
	if 0 < ay {
		y = y + -4
		aw = ay
		goto R
	}
	l = z
m:
	if l == 0 {
		goto a
	}
	az = 20
	bt = *(*int32)(unsafe.Add(a, uint32(l+az)))
	bu = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bv = *(*int32)(unsafe.Add(a, uint32(l0+az)))
	if e != 0 {
		goto T
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bx, 16850416)
	a = m.M
	n = bw
n:
	if n == 0 {
		goto U
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if by == 0 {
		g = n
		goto b
	}
U:
	aB = 0
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = *(*int32)(unsafe.Add(a, uint32(bz+88)))
	if aC == aB {
		aD = aB
		goto V
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = bA
V:
	if aD == 0 {
		g = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	V = 0
	goto z
C:
	*(*int32)(unsafe.Add(a, uint32(Z))) = a2
	d = Y
	goto d
G:
	b = Fn5197(m, a9, 36)
	a = m.M
	if b == 0 {
		k = 0
		goto k
	}
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	*(*int32)(unsafe.Add(a, uint32(b+32))) = a8
	*(*int32)(unsafe.Add(a, uint32(b+28))) = a7
	*(*int32)(unsafe.Add(a, uint32(b+24))) = J
	*(*int32)(unsafe.Add(a, uint32(b+20))) = K
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	*(*int32)(unsafe.Add(a, uint32(b+ah))) = 3
	k = b
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ao = 0
	goto M
P:
	*(*int32)(unsafe.Add(a, uint32(as))) = bo
	e = ar
	goto e
T:
	c = Fn5197(m, bv, 36)
	a = m.M
	if c == 0 {
		n = 0
		goto n
	}
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bu
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bt
	*(*int32)(unsafe.Add(a, uint32(c+24))) = J
	*(*int32)(unsafe.Add(a, uint32(c+20))) = K
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	*(*int32)(unsafe.Add(a, uint32(c+aA))) = 4
	n = c
	goto n
}
func Fn473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, aI, f, aJ, aK, aL, aM, d, aN, aO, J, K, aP, h, b, aQ int32
	var g, L, j, N, l, O, P, n, Q, R, o, S, T, p, U, V int32
	var q, W, X, aR, aS, Y, Z, aa, aT, aU, aV, ab, ac, ad, ae, aW int32
	var aX, af, aY, C, aZ, D, ag, a0, a1, a2, r, ah, ai, a3, a4, e int32
	var a5, s, a6, t, a7, aj, u, a8, E, i, ak, al, am, an, F, ao int32
	var ap, aq, G, ar, as, a9, k, at, H, ba, bb, v, au, w, av, aw int32
	var x, ax, ay, y, az, aA, z, aB, aC, A, aD, aE, bc, bd, aF, aG int32
	var aH, I int32
	var be, bf, bg, bh, c int64
	_, _, _, _, _, _, _ = aQ, aU, aV, aZ, a2, a4, bb
	B = 0
	aI = m.G0
	f = aI - 48
	m.G0 = f
	be = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = be
	bf = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(f))) = bf
	aJ = 16848548
	aK = int32(*(*int8)(unsafe.Add(a, _consts[5])))
	aL = Fn9529(m, 16938844, aK, 4)
	a = m.M
	if aL != 0 {
		goto t
	}
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = 28
	h = aM
o:
	if h == 0 {
		I = B
		goto p
	}
	b = Fn2580(m, 1, 12376)
	a = m.M
	if b != 0 {
		goto u
	}
	aQ = Fn4493(m)
	a = m.M
v:
	if b == 0 {
		goto w
	}
	j = Fn2579(m, 1024)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	if N == 0 {
		goto y
	}
	Fn2582(m, N)
	a = m.M
y:
	l = *(*int32)(unsafe.Add(a, uint32(b+2716)))
	if l == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto c
	}
	Fn2323(m, l)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b+2720)))
	if n == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	Fn2323(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if o == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto e
	}
	Fn2323(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b+2284)))
	if p == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto f
	}
	Fn2323(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b+2288)))
	if q == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto g
	}
	Fn2323(m, q)
	a = m.M
g:
	aR = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if aR != 0 {
		goto z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if aS == 0 {
		goto q
	}
z:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y == 0 {
		goto q
	}
	Fn2582(m, Y)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if Z == 0 {
		goto A
	}
	Fn2582(m, Z)
	a = m.M
A:
	aa = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aa == 0 {
		goto B
	}
	Fn2582(m, aa)
	a = m.M
B:
	Fn2582(m, b)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = Fn1228(m, aT)
	a = m.M
w:
	aV = Fn9472(m, h)
	a = m.M
	I = B
p:
	m.G0 = f + 48
	return I
t:
	d = Fn9577(m, 1184)
	a = m.M
	if d == 0 {
		h = 0
		goto o
	}
	base.MemoryFill(m, d, int32(0), int32(128))
	aN = Fn9532(m, aJ, 43)
	a = m.M
	if aN != 0 {
		goto C
	}
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if aO == 114 {
		goto D
	}
	J = 4
E:
	*(*int32)(unsafe.Add(a, uint32(d))) = J
C:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = l0
	K = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 4606
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 4607
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 4608
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4609
	bg = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+132)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+140)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = d + 128
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d + 156
	aP = Fn9506(m, d)
	a = m.M
	h = aP
	goto o
D:
	J = 8
	goto E
x:
	ab = 36
	*(*int32)(unsafe.Add(a, uint32(b+2748))) = ab
	*(*int64)(unsafe.Add(a, uint32(b+456))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+ab))) = h
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j + 1024
	*(*int32)(unsafe.Add(a, uint32(b+4))) = j
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	if l1 == 0 {
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b+2284))) = l1
H:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b+2752))) = D
	ag = b + 464
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1 < a0 {
		goto r
	}
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if a1 != 10 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f+44))) = 0
	a2 = Fn451(m, b, f+16)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if r == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto h
	}
	Fn2323(m, r)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a3 < 2 {
		goto I
	}
r:
	a4 = Fn9472(m, h)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	if e == 0 {
		v = D
		goto i
	}
	if e&3 == 0 {
		i = e
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a5 != 0 {
		goto J
	}
	at = e - e
K:
	H = Fn2579(m, at+1)
	a = m.M
	if H == 0 {
		v = D
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	bb = Fn9535(m, H, ba)
	a = m.M
	v = H
i:
	au = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	if au == 0 {
		goto L
	}
	Fn2582(m, au)
	a = m.M
L:
	w = *(*int32)(unsafe.Add(a, uint32(b+2716)))
	if w == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto j
	}
	Fn2323(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b+2720)))
	if x == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto k
	}
	Fn2323(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if y == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto l
	}
	Fn2323(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b+2284)))
	if z == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto m
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		goto m
	}
	Fn2323(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b+2288)))
	if A == 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto n
	}
	Fn2323(m, A)
	a = m.M
n:
	bc = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if bc != 0 {
		goto M
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if bd == 0 {
		goto s
	}
M:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if aF == 0 {
		goto s
	}
	Fn2582(m, aF)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if aG == 0 {
		goto N
	}
	Fn2582(m, aG)
	a = m.M
N:
	aH = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aH == 0 {
		goto O
	}
	Fn2582(m, aH)
	a = m.M
O:
	Fn2582(m, b)
	a = m.M
	I = v
	goto p
u:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b+2736))) = g
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 10
	*(*int64)(unsafe.Add(a, uint32(b+452))) = c
	L = 1
	*(*int32)(unsafe.Add(a, uint32(b+448))) = L
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int64)(unsafe.Add(a, uint32(b+40))) = 8
	*(*int64)(unsafe.Add(a, uint32(b+460))) = c
	*(*int32)(unsafe.Add(a, uint32(b+2292))) = g
	*(*int32)(unsafe.Add(a, uint32(b+480))) = g
	*(*int64)(unsafe.Add(a, uint32(b+472))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+2748))) = g
	*(*int64)(unsafe.Add(a, uint32(b+2284))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2740))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2700))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2692))) = c
	*(*int32)(unsafe.Add(a, uint32(b+2732))) = g
	*(*int64)(unsafe.Add(a, uint32(b+2724))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2716))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g
	*(*int32)(unsafe.Add(a, uint32(b+2752))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = g
	*(*int64)(unsafe.Add(a, uint32(b+2812))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2804))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2796))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2788))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2780))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2772))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2764))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2756))) = c
	goto v
F:
	ad = 16979106
	ae = Fn9540(m, ad)
	a = m.M
	if -1 < ae {
		goto P
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aX, 16876201)
	a = m.M
	C = aW
Q:
	*(*int32)(unsafe.Add(a, uint32(b+2284))) = C
	if C != 0 {
		goto H
	}
	aZ = Fn9472(m, h)
	a = m.M
	v = B
	goto i
P:
	af = 0
	aY = Fn3308(m, ad, ae, 1, af, af)
	a = m.M
	C = aY
	goto Q
b:
	at = k - e
	goto K
a:
	ak = i + -5
	al = i + -4
R:
	am = 4
	an = ak + am
	F = al + am
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	ap = -2139062144
	if (16843008-ao|ao)&ap == ap {
		ak = an
		al = F
		goto R
	}
	aq = an
	G = F
S:
	ar = 1
	as = aq + ar
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a9 != 0 {
		aq = as
		G = G + ar
		goto S
	}
	k = as
	goto b
J:
	s = e + 1
	if s&3 == 0 {
		i = s
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a6 == 0 {
		k = s
		goto b
	}
	t = e + 2
	if t&3 == 0 {
		i = t
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a7 == 0 {
		k = t
		goto b
	}
	aj = 3
	u = e + aj
	if u&aj == 0 {
		i = u
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a8 == 0 {
		k = u
		goto b
	}
	E = e + 4
	if E&3 != 0 {
		k = E
		goto b
	}
	i = E
	goto a
}
func Fn497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, c, o, h, i, f, b, d, k, B, p, C, q, D, e, g int32
	var E, F, G, j, r, H, s, t, u, v, I, w, x, y, J, z int32
	var l, n int32
	A = m.G0
	c = A - 32
	m.G0 = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o != 0 {
		goto f
	}
	n = 1
d:
	m.G0 = c + 32
	return n
f:
	h = l0
	i = l2
	f = o
	b = l0
g:
	if -1 < base.I32_extend8_s(f) {
		j = 1
		goto c
	}
	d = f & 255
	if 223 < uint32(d) {
		goto h
	}
	if uint32(d) < 194 {
		goto a
	}
	e = 2
	g = 0
b:
	E = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < E {
		goto a
	}
	if uint32(d) < 224 {
		j = e
		goto c
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -65 < F {
		goto a
	}
	if g != 0 {
		j = e
		goto c
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	if -65 < G {
		goto a
	}
	j = e
c:
	r = 1
	H = base.B2i32(f&255 == 10)
	if f&255 == 10 {
		goto i
	}
	s = h
j:
	t = b + j
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u != 0 {
		h = s
		i = i + H
		f = u
		b = t
		goto g
	}
	n = r
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l1+2708))) = h
	*(*int32)(unsafe.Add(a, uint32(l1+464))) = i
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = b
	v = *(*int32)(unsafe.Add(a, uint32(l1+2284)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	w = 17038680
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	if v != 0 {
		goto k
	}
	x = w
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	y = b - h + 1
	J = m.G0
	z = 16
	l = J - z
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	Fn485(m, l1, 16812433, y, y, c)
	a = m.M
	m.G0 = l + z
	n = 0
	goto d
h:
	if 239 < uint32(d) {
		goto m
	}
	k = 3
	switch d + -224 {
	case 0:
		goto n
	default:
		e = k
		g = 1
		goto b
	case 13:
		goto o
	}
e:
	e = 4
	g = 0
	goto b
n:
	q = 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+q))))
	if 160 <= uint32(D) {
		e = k
		g = q
		goto b
	}
	goto a
o:
	p = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+p))))
	if 159 < uint32(C) {
		goto a
	}
	e = k
	g = p
	goto b
m:
	if 244 < uint32(d) {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if 143 < uint32(B) {
		goto p
	}
	if d == 240 {
		goto a
	}
	goto e
p:
	if d != 244 {
		goto e
	}
	goto a
i:
	s = b + r
	goto j
k:
	x = 17031617
	goto l
}
func Fn509(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, d, p, q, r, O, s, P, f, t, u, j, Q, v, w, x int32
	var R, S, T, U, c, y, V, k, W, X, z, A, l, B, C, Y int32
	var n, g, o, Z, D, E, h, F, G, e, H, I, i, J, K, L int32
	var b int32
	_, _ = U, X
	N = m.G0
	d = N - 48
	m.G0 = d
	if l0 != 0 {
		goto f
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if r == p {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if O != 0 {
		b = p
		goto a
	}
g:
	s = 0
	P = *(*int32)(unsafe.Add(a, _consts[14]))
	f = Fn3310(m, 16896653)
	a = m.M
	if f == s {
		goto b
	}
	Fn4458(m, q, P, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	b = s
a:
	m.G0 = d + 48
	return b
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if Q&1 == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < v {
		b = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	b = l0
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if w == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(w+132)))
	if x != 0 {
		goto j
	}
i:
	R = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[11]))
	U = Fn4454(m, T, 16845767, d)
	a = m.M
	b = S
	goto a
j:
	c = m.T0[x].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c == 0 {
		b = 0
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if y == 19610276 {
		b = c
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if V&1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	k = 0
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = Fn4454(m, W, 16950338, d+16)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A == 0 {
		L = k
		goto e
	}
	b = k
	goto a
e:
	Fn2323(m, c)
	a = m.M
	b = L
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c
	l = 0
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	C = d + 32
	Y = m.G0
	n = Y - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = C
	g = Fn3324(m, 16991593, C)
	a = m.M
	if g != 0 {
		goto l
	}
	i = -1
c:
	m.G0 = n + 16
	if i == 0 {
		b = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		b = l
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		b = l
		goto a
	}
	L = l
	goto e
l:
	o = 0
	Z = *(*int32)(unsafe.Add(a, _consts[13]))
	if B != 0 {
		goto m
	}
	D = Z
n:
	E = 0
	h = Fn3700(m, g, D, 1, E, E)
	a = m.M
	if h != 0 {
		goto o
	}
	e = -1
d:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		i = e
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		i = e
		goto c
	}
	Fn2323(m, g)
	a = m.M
	i = e
	goto c
o:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		e = o
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		e = o
		goto d
	}
	Fn2323(m, h)
	a = m.M
	e = o
	goto d
m:
	D = B
	goto n
}
func Fn526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, n, x, y, f, z, A, g, X, h, Y, o, Z, aa int32
	var B, ab, ac, C, ad, ae, p, q, D, E, F, r, G, s, H, af int32
	var ag, I, J, K, i, L, j, N, k, ah, ai, O, P, aj, Q, t int32
	var ak, al, R, S, am, l, u, v, T, U, w, an, ao, V, W, ap int32
	var c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b < 1 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if n == 0 {
		goto b
	}
	if b != 1 {
		goto c
	}
	T = d
	U = 0
d:
	w = U << 2
	an = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	ao = *(*int32)(unsafe.Add(a, uint32(e+w)))
	V = T + an*ao
	W = *(*int32)(unsafe.Add(a, uint32(n+w)))
	if W < 0 {
		c = V
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	c = ap + W
a:
	return c
c:
	i = n
	L = d
	j = l1
	N = 0
	k = e
e:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	O = L + ah*ai
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P < 0 {
		Q = O
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = aj + P
f:
	t = 4
	ak = *(*int32)(unsafe.Add(a, uint32(j+t)))
	al = *(*int32)(unsafe.Add(a, uint32(k+t)))
	R = Q + ak*al
	S = *(*int32)(unsafe.Add(a, uint32(i+t)))
	if S < 0 {
		l = R
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	l = am + S
g:
	u = 8
	v = N + 2
	if b&2147483646 != v {
		i = i + u
		L = l
		j = j + u
		N = v
		k = k + u
		goto e
	}
	if b&1 == 0 {
		c = l
		goto a
	}
	T = l
	U = v
	goto d
b:
	x = b & 3
	if uint32(b) < 4 {
		D = d
		E = 0
		goto h
	}
	y = 0
	f = y
	z = d
	A = y
i:
	g = l1 + f
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	h = e + f
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	o = 4
	Z = *(*int32)(unsafe.Add(a, uint32(g+o)))
	aa = *(*int32)(unsafe.Add(a, uint32(h+o)))
	B = 8
	ab = *(*int32)(unsafe.Add(a, uint32(g+B)))
	ac = *(*int32)(unsafe.Add(a, uint32(h+B)))
	C = 12
	ad = *(*int32)(unsafe.Add(a, uint32(g+C)))
	ae = *(*int32)(unsafe.Add(a, uint32(h+C)))
	p = z + X*Y + Z*aa + ab*ac + ad*ae
	q = A + o
	if b&2147483644 != q {
		f = f + 16
		z = p
		A = q
		goto i
	}
	if x == 0 {
		c = p
		goto a
	}
	D = p
	E = q
h:
	F = E << 2
	r = e + F
	G = D
	s = l1 + F
	H = x
j:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	I = G + af*ag
	J = 4
	K = H + -1
	if K != 0 {
		r = r + J
		G = I
		s = s + J
		H = K
		goto j
	}
	c = I
	goto a
}
func Fn532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, t, u, h, i, j, v, w, x, y, z, ad, A, B, C, k int32
	var D, b, l, c, E, F, G, ae, H, I, af, J, ag, K, ah, L int32
	var N, O, P, e, n, Q, f, o, g, ai, R, S, aj, T, U, ak int32
	var V, al, W, p, X, Y, Z, q, r, s, aa, ab, am, ac int32
	if l4 == 70 {
		goto b
	}
	d = l0 + -1
	if d < 0 {
		goto a
	}
	t = l0 & 3
	if t != 0 {
		goto c
	}
	C = l3
	k = d
d:
	if uint32(d) < 3 {
		goto a
	}
	D = k<<2 + -12
	b = l2 + D
	l = C
	c = l1 + D
	E = k + 1
e:
	F = 12
	*(*int32)(unsafe.Add(a, uint32(b+F))) = l
	G = 8
	ae = *(*int32)(unsafe.Add(a, uint32(c+F)))
	H = ae * l
	*(*int32)(unsafe.Add(a, uint32(b+G))) = H
	I = 4
	af = *(*int32)(unsafe.Add(a, uint32(c+G)))
	J = af * H
	*(*int32)(unsafe.Add(a, uint32(b+I))) = J
	ag = *(*int32)(unsafe.Add(a, uint32(c+I)))
	K = ag * J
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	L = -16
	N = E + -4
	if N != 0 {
		b = b + L
		l = ah * K
		c = c + L
		E = N
		goto e
	}
a:
	return
b:
	if l0 < 1 {
		goto a
	}
	O = l0 & 3
	if uint32(l0) < 4 {
		X = l3
		Y = 0
		goto f
	}
	P = 0
	e = P
	n = l3
	Q = P
g:
	f = l2 + e
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	o = 4
	g = l1 + e
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	R = ai * n
	*(*int32)(unsafe.Add(a, uint32(f+o))) = R
	S = 8
	aj = *(*int32)(unsafe.Add(a, uint32(g+o)))
	T = aj * R
	*(*int32)(unsafe.Add(a, uint32(f+S))) = T
	U = 12
	ak = *(*int32)(unsafe.Add(a, uint32(g+S)))
	V = ak * T
	*(*int32)(unsafe.Add(a, uint32(f+U))) = V
	al = *(*int32)(unsafe.Add(a, uint32(g+U)))
	W = al * V
	p = Q + o
	if l0&2147483644 != p {
		e = e + 16
		n = W
		Q = p
		goto g
	}
	if O == 0 {
		goto a
	}
	X = W
	Y = p
f:
	Z = Y << 2
	q = l2 + Z
	r = X
	s = l1 + Z
	aa = O
h:
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	ab = 4
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	ac = aa + -1
	if ac != 0 {
		q = q + ab
		r = am * r
		s = s + ab
		aa = ac
		goto h
	}
	goto a
c:
	u = l0<<2 + -4
	h = l2 + u
	i = l3
	j = l1 + u
	v = t
	w = d
i:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	x = -4
	y = -1
	z = w + y
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	A = ad * i
	B = v + y
	if B != 0 {
		h = h + x
		i = A
		j = j + x
		v = B
		w = z
		goto i
	}
	C = A
	k = z
	goto d
}
func Fn657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ag, b, ah, y, ai, z, A, B, aj, ak, al, am, an, ao, C, d int32
	var D, ap, E, F, G, aq, ar, as, at, H, i, I, J, e, K, au int32
	var L, av, N, aw, ax, O, P, Q, ay, az, aA, k, q, r, R, S int32
	var T, s, t, U, V, u, l, W, X, v, Y, Z, c, aB, n, o int32
	var aC, aD, j, aE, aa, p, ab, ac, f, aF, ad, ae, w, x, af, g int32
	var h int32
	_, _, _ = an, aE, aF
	ag = m.G0
	b = ag - 64
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	y = *(*int32)(unsafe.Add(a, uint32(ah+80)))
	if y != 0 {
		goto j
	}
	z = 0
k:
	if z != 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	B = *(*int32)(unsafe.Add(a, uint32(A+48)))
	if B == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(B+132)))
	if aj != 0 {
		goto n
	}
m:
	ak = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	an = Fn4454(m, am, 17023699, b)
	a = m.M
	h = al
a:
	m.G0 = b + 64
	return h
c:
	if l1 < l4 {
		s = l1
		goto f
	}
	if l4 <= -1 {
		goto o
	}
	s = l4
f:
	t = 0
	U = l3 + l1
	if t < U {
		goto p
	}
	V = t
q:
	if l3 < 0 {
		goto r
	}
	u = l3
s:
	l = s - u
	if l < 0 {
		c = t
		goto g
	}
	if k != 0 {
		goto t
	}
	W = l + 1
	if W < l {
		goto u
	}
	X = W
v:
	c = X
g:
	if 1029 < uint32(c+5) {
		goto w
	}
	g = c<<4 + 19674560
b:
	if q != 0 {
		h = g
		goto a
	}
	Fn519(m, b+16)
	a = m.M
	h = g
	goto a
l:
	if l2 != 0 {
		goto x
	}
	P = 1
	k = P
	q = P
	r = b + 63
	goto c
j:
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	z = base.B2i32(ai != 0)
	goto k
n:
	ao = m.G0
	C = ao - 16
	m.G0 = C
	d = Fn509(m, l2)
	a = m.M
	if d != 0 {
		goto y
	}
	e = -1
d:
	m.G0 = C + 16
	if e != -1 {
		goto z
	}
	K = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if L == K {
		N = K
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = av
A:
	if N == 0 {
		goto h
	}
	h = 0
	goto a
B:
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(e)
	O = 1
	k = O
	q = O
	r = b + 63
	goto c
h:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, ax, 17018645)
	a = m.M
	h = aw
	goto a
z:
	if uint32(e) < 256 {
		goto B
	}
	goto h
y:
	D = Fn1792(m, d)
	a = m.M
	if D != -1 {
		i = D
		goto i
	}
	ap = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(E+88)))
	if F == ap {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if G == 0 {
		goto e
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	as = Fn4470(m, G, ar)
	a = m.M
	if as == aq {
		goto e
	}
	Fn4460(m, E)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if at&3 == 2 {
		goto C
	}
	H = 2147483647
D:
	i = H
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		e = i
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		e = i
		goto d
	}
	Fn2323(m, d)
	a = m.M
	e = i
	goto d
e:
	i = -1
	goto i
C:
	H = -2147483648
	goto D
x:
	Q = 0
	ay = Fn524(m, l2, b+16, Q)
	a = m.M
	if ay != 0 {
		h = Q
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = az
	q = 0
	r = aA
	goto c
o:
	R = l4 + l1
	S = 0
	if S < R {
		goto E
	}
	T = S
F:
	s = T
	goto f
E:
	T = R
	goto F
p:
	V = U
	goto q
r:
	u = V
	goto s
t:
	v = 0
	Y = Fn653(m, l0+u, l, r, k, 2147483647, v)
	a = m.M
	if v < Y {
		goto G
	}
	Z = v
H:
	c = Z
	goto g
u:
	X = 2147483647
	goto v
G:
	Z = Y
	goto H
w:
	if 2147483646 < uint32(c+1073741823) {
		goto I
	}
	aB = 0
	n = *(*int32)(unsafe.Add(a, _consts[16]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	if o == aB {
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17]))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18]))) = aD + -1
	Fn2386(m, o)
	a = m.M
	p = o
K:
	ab = c >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = c ^ ab - ab
	ac = 8
	*(*int32)(unsafe.Add(a, uint32(p+ac))) = int32(uint32(c)>>30)&2 | ac
	g = p
	goto b
I:
	f = Fn2589(m, 20)
	a = m.M
	if f != 0 {
		goto L
	}
	aF = Fn4493(m)
	a = m.M
	g = 0
	goto b
J:
	j = Fn2589(m, 16)
	a = m.M
	if j == 0 {
		aE = Fn4493(m)
		a = m.M
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	aa = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = aa + 1
M:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	p = j
	goto K
L:
	ad = c >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	ae = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = ae + 1
N:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(c)>>30)&2 | 16
	w = f + 12
	x = c ^ ad - ad
O:
	*(*int32)(unsafe.Add(a, uint32(w))) = x & 1073741823
	af = int32(uint32(x) >> 30)
	if af != 0 {
		w = w + 4
		x = af
		goto O
	}
	g = f
	goto b
}
func Fn800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, x, b, j, y, k, z, l, A, n, B, C, D, E, F, g int32
	var G, o, h, H, p, I, J, e, K, L, N, O, d, q, P, r int32
	var s, t, f, u, v, Q, w, R, S, c, T, U int32
	_, _ = F, J
	i = 0
	x = m.G0
	b = x - 96
	m.G0 = b
	j = -1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	y = Fn524(m, l0, b+52, i)
	a = m.M
	if y != 0 {
		goto e
	}
	k = 0
	z = Fn524(m, l1, b+8, k)
	a = m.M
	if z == k {
		goto f
	}
e:
	l = 4
	A = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	n = 12
	B = *(*int32)(unsafe.Add(a, uint32(A+n)))
	C = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	D = *(*int32)(unsafe.Add(a, uint32(C+n)))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = Fn4454(m, E, 16831523, b)
	a = m.M
	c = i
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == -1 {
		goto g
	}
	Fn519(m, b+52)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if U == -1 {
		goto h
	}
	Fn519(m, b+8)
	a = m.M
h:
	m.G0 = b + 96
	return c
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if g != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if G != 19575216 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o <= 1073741823 {
		goto i
	}
	c = l1
	goto a
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if h != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if H != 19575216 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p <= 1073741823 {
		goto j
	}
	c = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
	c = l1
	goto a
d:
	if g <= h^2147483647 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = Fn1228(m, I)
	a = m.M
	c = 0
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
	c = l0
	goto a
k:
	e = h + g
	if -1 < e {
		goto l
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, L, 16883995)
	a = m.M
	f = K
b:
	if f == 0 {
		c = 0
		goto a
	}
	u = f + 16
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	base.MemoryCopy(m, u, Q, v)
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if w == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, u+R, S, w)
n:
	c = f
	goto a
l:
	if e == 0 {
		f = 19690960
		goto b
	}
	if !(uint32(e) < 2147483631) {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, O, 16905618)
		a = m.M
		f = N
		goto b
	}
	d = Fn2589(m, e+17)
	a = m.M
	if d == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19575216
	q = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = q + 1
p:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = e
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(d+e+16))) = uint8(P)
	s = d
q:
	t = s
r:
	f = t
	goto b
o:
	r = Fn4493(m)
	a = m.M
	if r != 0 {
		s = r
		goto q
	}
	t = 0
	goto r
}
func Fn937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, c, ae, i, af, j, ag, E, k, ah, t, d, F, G, H, I int32
	var u, J, K, L, v, N, O, ai, g, P, w, l, aj, ak, b, e int32
	var Q, R, al, n, am, S, h, an, T, U, x, ao, ap, aq, ar, V int32
	var W, y, as, X, z, A, o, Y, B, C, D, p, Z, q, r, at int32
	var au, av, s, aa, ab, aw, ax, ay, f, ac int32
	_, _, _ = aq, av, ay
	ad = m.G0
	c = ad - 48
	m.G0 = c
	if l0&3 == 0 {
		d = l0
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ae != 0 {
		goto i
	}
	P = l0 - l0
j:
	w = P + 1
	l = Fn2579(m, w)
	a = m.M
	if l != 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = Fn1228(m, aj)
	a = m.M
	ac = ak
l:
	m.G0 = c + 48
	return ac
k:
	if w == 0 {
		goto m
	}
	base.MemoryCopy(m, l, l0, w)
m:
	b = 0
	e = l
n:
	if e == 0 {
		goto o
	}
	Q = 46
	R = Fn9533(m, e, Q)
	a = m.M
	al = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if al == Q {
		goto p
	}
	n = 0
q:
	if n != 0 {
		goto r
	}
	S = 0
s:
	if b != 0 {
		goto t
	}
	h = Fn3310(m, e)
	a = m.M
	if h != 0 {
		goto u
	}
	x = 0
v:
	if x != 0 {
		y = x
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[20]))
	aq = Fn4454(m, ap, 17031252, c+32)
	a = m.M
	f = ao
b:
	Fn2582(m, l)
	a = m.M
	ac = f
	goto l
c:
	P = g - l0
	goto j
a:
	F = d + -5
	G = d + -4
w:
	H = 4
	I = F + H
	u = G + H
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	K = -2139062144
	if (16843008-J|J)&K == K {
		F = I
		G = u
		goto w
	}
	L = I
	v = u
x:
	N = 1
	O = L + N
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ai != 0 {
		L = O
		v = v + N
		goto x
	}
	g = O
	goto c
i:
	i = l0 + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if af == 0 {
		g = i
		goto c
	}
	j = l0 + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ag == 0 {
		g = j
		goto c
	}
	E = 3
	k = l0 + E
	if k&E == 0 {
		d = k
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ah == 0 {
		g = k
		goto c
	}
	t = l0 + 4
	if t&3 != 0 {
		g = t
		goto c
	}
	d = t
	goto a
o:
	if b == 0 {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if as != 19576388 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if X == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if z == 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if o == 0 {
		q = A
		r = o
		goto e
	}
	if o != A&255 {
		q = A
		r = o
		goto e
	}
	Y = 1
	B = z + Y
	C = l0 + Y
z:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if p == 0 {
		q = D
		r = p
		goto e
	}
	Z = 1
	if p == D&255 {
		B = B + Z
		C = C + Z
		goto z
	}
	q = D
	r = p
e:
	if r-q&255 == 0 {
		s = X
		goto A
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[21]))
	av = Fn4454(m, au, 16923141, c+16)
	a = m.M
	s = at
A:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		f = s
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		f = s
		goto b
	}
	Fn2323(m, b)
	a = m.M
	f = s
	goto b
B:
	f = 0
	goto b
r:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(am)
	S = n + 1
	goto s
p:
	n = R
	goto q
f:
	if y != 0 {
		b = y
		e = S
		goto n
	}
	goto B
t:
	ar = Fn2348(m, b, e)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	y = ar
	goto f
u:
	an = Fn4799(m, h)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto h
	}
	Fn2323(m, h)
	a = m.M
h:
	x = an
	goto v
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[21]))
	ay = Fn4454(m, ax, 16923141, c)
	a = m.M
	f = aw
	goto b
}
func Fn1084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, q, e, d, f, g, r, s, t, h, u, C, v, i, j int32
	var k, D, l, E, F, w, G, x, H, I, J, K, n, L, y, N int32
	var O, P, o, Q, p, R, S, z, T, U, A, V, c int32
	_, _ = K, U
	B = m.G0
	b = B - 32
	m.G0 = b
	if l1 != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q <= 1073741823 {
		goto f
	}
	c = l0
a:
	m.G0 = b + 32
	return c
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == d {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto g
	}
	g = e
h:
	if g != d {
		goto i
	}
	j = 1
d:
	if j != 0 {
		goto c
	}
	k = 0
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l == k {
		w = k
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+84)))
	w = F << 3 >> 31 & l
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = 12
	H = *(*int32)(unsafe.Add(a, uint32(G+x)))
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I+x)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	K = Fn4454(m, D, 16798936, b+16)
	a = m.M
	c = k
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	c = l0
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n+9))))
	if L&2 == 0 {
		goto k
	}
	if l2 == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	N = *(*int32)(unsafe.Add(a, uint32(y+84)))
	if -1 < N {
		goto m
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = Fn2236(m, n, l1, 0, O)
	a = m.M
	c = P
	goto a
b:
	j = i
	goto d
g:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if t < 1 {
		i = s
		goto b
	}
	h = f + 16
	u = t
n:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C == d {
		goto o
	}
	v = u + -1
	if v == 0 {
		i = s
		goto b
	}
	h = h + 4
	u = v
	goto n
p:
	i = base.B2i32(d == 19638760)
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if r != 0 {
		g = r
		goto h
	}
	goto p
o:
	j = 1
	goto d
k:
	A = 0
	V = Fn2236(m, n, l1, A, A)
	a = m.M
	c = V
	goto a
m:
	o = 0
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p == o {
		z = o
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(p+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+84)))
	z = S << 3 >> 31 & p
q:
	T = *(*int32)(unsafe.Add(a, uint32(y+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	U = Fn4454(m, Q, 16982864, b)
	a = m.M
	c = o
	goto a
}
func Fn1158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, u, v, w, Z, aa, ab, d, x, h, c, y, z, i, A int32
	var B, C, D, E, F, G, ac, H, I, J, j, k, ad, l, ae, e int32
	var K, L, n, N, o, p, O, P, Q, q, R, af, S, r, s, T int32
	var U, f, g, V, W, X, t int32
	Y = m.G0
	b = Y - 32
	m.G0 = b
	if l0 != 0 {
		goto h
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if w == u {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if Z != 0 {
		h = u
		goto b
	}
i:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4466(m, v, ab, 16896653)
	a = m.M
	c = aa
j:
	if c != 0 {
		goto k
	}
	t = 0
d:
	m.G0 = b + 32
	return t
k:
	if l1 == 0 {
		goto l
	}
	if l1 != 19619644 {
		i = l1
		goto m
	}
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if y != 0 {
		goto n
	}
	z = 19619644
o:
	i = z
m:
	if l2 == 0 {
		goto p
	}
	if l2 != 19619644 {
		C = l2
		goto q
	}
p:
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != 0 {
		goto r
	}
	B = 19619644
s:
	C = B
q:
	if l3 == 0 {
		goto t
	}
	if l3 != 19619644 {
		F = l3
		goto u
	}
t:
	D = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if D != 0 {
		goto v
	}
	E = 19619644
w:
	F = E
u:
	G = 19619644
	if i == G {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ac != 0 {
		J = G
		goto y
	}
x:
	H = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if H != 0 {
		goto z
	}
	I = 19619644
A:
	J = I
y:
	j = 0
	k = 16
	*(*int32)(unsafe.Add(a, uint32(b+k))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ad = m.G0
	l = ad - k
	m.G0 = l
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	e = Fn922(m, ae, j, c, b)
	a = m.M
	m.G0 = l + k
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	if e == 0 {
		t = j
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if n == 19582204 {
		goto B
	}
	N = 19582204
	o = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if o != 0 {
		goto C
	}
	p = n
D:
	if p != N {
		goto E
	}
	s = 1
f:
	if s == 0 {
		goto a
	}
B:
	T = 24
	U = e + T
	f = *(*int32)(unsafe.Add(a, uint32(U)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	if g == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = V + 1
g:
	*(*int32)(unsafe.Add(a, uint32(U))) = g
	if f == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto a
	}
	Fn2323(m, f)
	a = m.M
a:
	t = e
	goto d
b:
	c = h
	goto j
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	h = d
	goto b
n:
	z = y
	goto o
r:
	B = A
	goto s
v:
	E = D
	goto w
z:
	I = H
	goto A
c:
	s = r
	goto f
C:
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if Q < 1 {
		r = P
		goto c
	}
	q = o + 16
	R = Q
F:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if af == N {
		goto G
	}
	S = R + -1
	if S == 0 {
		r = P
		goto c
	}
	q = q + 4
	R = S
	goto F
H:
	r = 0
	goto c
E:
	O = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if O != 0 {
		p = O
		goto D
	}
	goto H
G:
	s = 1
	goto f
}
func Fn1202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var y, c, b, z, A, B, l, n, C, D, o, d, p, q, g, f int32
	var h, r, s, i, j, t, u, v, k, w, x, e int32
	_, _ = A, D
	y = m.G0
	c = y - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if b != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16799253
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = Fn4454(m, z, 16793923, c)
	a = m.M
	e = -1
a:
	m.G0 = c + 32
	return e
e:
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	l = *(*int32)(unsafe.Add(a, uint32(B+84)))
	if l6 == 0 {
		goto f
	}
	if l&134217728 != 0 {
		goto b
	}
	n = 16817289
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16799253
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = Fn4454(m, C, 16834694, c+16)
	a = m.M
	e = -1
	goto a
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
h:
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if l2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
i:
	if l3|l5 == 0 {
		h = -1
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	q = 0
	if q < p {
		goto j
	}
	g = q
k:
	if g < d {
		goto l
	}
	f = d - base.B2i32(d != 0)
m:
	if l3 == 0 {
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	h = f
c:
	if l4|l5 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	s = 1
	if s < r {
		goto n
	}
	i = s
o:
	if i < d {
		goto p
	}
	j = d
q:
	if l4 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
r:
	if l5 == 0 {
		goto d
	}
	t = j - h
	u = 0
	if u < t {
		goto s
	}
	v = u
t:
	*(*int32)(unsafe.Add(a, uint32(l5))) = v
d:
	if l1 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	e = 0
	goto a
f:
	if l&268435456 != 0 {
		goto b
	}
	n = 16878777
	goto g
j:
	g = p
	goto k
l:
	f = g
	goto m
n:
	i = r
	goto o
p:
	j = i
	goto q
s:
	v = t
	goto t
u:
	k = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		e = k
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		e = k
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = k
	goto a
}
func Fn1242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, t, c, N, O, P, d, Q, R, S, u, T, U, f, g, v int32
	var j, k, V, W, w, e, x, y, z, A, p, B, X, C, Y, l int32
	var Z, n, D, E, aa, ab, F, G, ac, ad, h, ae, af, H, ag, I int32
	var q, ah, ai, r, i, o, J, s, K, b int32
	_ = T
	L = m.G0
	t = 16
	c = L - t
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&t != 0 {
		goto f
	}
	P = m.G0
	d = P - 16
	m.G0 = d
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	if l1 != 19619644 {
		goto g
	}
	u = 16896318
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(d))) = 16889817
	T = Fn4454(m, Q, 16823403, d)
	a = m.M
	m.G0 = d + 16
	b = 0
a:
	m.G0 = c + 16
	return b
f:
	U = Fn2340(m, l0, 19702376, c+12)
	a = m.M
	if 0 <= U {
		goto i
	}
	b = 0
	goto a
g:
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+12)))
	u = S
	goto h
i:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		goto j
	}
	g = 0
	v = 0
	j = *(*int32)(unsafe.Add(a, _consts[16]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	if k == v {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23]))) = W + -1
	Fn2386(m, k)
	a = m.M
	e = k
l:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	x = *(*int32)(unsafe.Add(a, _consts[16]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	p = e + -8
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	B = e + -4
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | X&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = g
	*(*int32)(unsafe.Add(a, uint32(e+8))) = g
	C = x + 3824
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	l = e
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	if l == 0 {
		b = g
		goto a
	}
	Z = Fn2355(m, l0, 19702376, l)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < Z {
		h = n
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		b = g
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	if E != 0 {
		b = g
		goto a
	}
	Fn2323(m, n)
	a = m.M
	b = g
	goto a
b:
	if l1 == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h+4)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+84)))
	if af&33554432 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < H {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = H + 1
n:
	ag = *(*int32)(unsafe.Add(a, uint32(h+16)))
	I = h + 8
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	if ag <= q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = q + 1
	ah = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(ah+q<<2))) = l1
	r = 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if -1 < r {
		goto p
	}
	if o <= 1073741823 {
		goto q
	}
	b = 0
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&2 != 0 {
		h = f
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, ad, 16785104)
	a = m.M
	b = ac
	goto a
r:
	l = v
	goto m
k:
	w = Fn4588(m, 19608672)
	a = m.M
	if w == 0 {
		goto r
	}
	e = w
	goto l
c:
	Fn4503(m, 16937432, 569)
	a = m.M
	r = -1
	goto d
o:
	ai = Fn1700(m, h, l1)
	a = m.M
	r = ai
	goto d
p:
	s = 19619644
	if 1073741823 < o {
		b = s
		goto a
	}
	K = o + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		b = s
		goto a
	}
	Fn2323(m, i)
	a = m.M
	b = s
	goto a
q:
	J = o + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		b = 0
		goto a
	}
	Fn2323(m, i)
	a = m.M
	b = 0
	goto a
}
func Fn1313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, b, G, H, I, e, o, J, K, L, N, O, f, p, g, q int32
	var r, s, t, k, u, P, h, v, Q, R, S, T, U, V, w, x int32
	var i, l, y, z, A, W, X, B, j, n, C, d, D, E, c int32
	_ = O
	F = m.G0
	b = F - 32
	m.G0 = b
	if l2 == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+12)))
	I = m.G0
	e = I - 16
	m.G0 = e
	o = 1
	if l2 == 0 {
		f = o
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if J == 19611248 {
		goto f
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	f = 0
b:
	m.G0 = e + 16
	if f != 0 {
		goto e
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	p = l0 + 12
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
g:
	*(*int32)(unsafe.Add(a, uint32(p))) = l1
	if g == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	k = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	u = 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	P = m.G0
	h = P - u
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	v = 4
	Q = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&v != 0 {
		goto h
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, T, 16900702)
	a = m.M
	w = S
i:
	m.G0 = h + 16
	if w == 0 {
		c = k
		goto a
	}
	x = l0 + 40
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
j:
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	if i == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = X
	B = l0 + 52
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
k:
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	d = 0
	if j == d {
		c = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		c = d
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		c = d
		goto a
	}
	Fn2323(m, j)
	a = m.M
	c = d
	goto a
f:
	K = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if K == 0 {
		f = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	O = Fn4454(m, N, 16804505, e)
	a = m.M
	f = L
	goto b
h:
	U = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	V = Fn4600(m, l1, l1+16, U, 16946328, h+12, 0)
	a = m.M
	w = V
	goto i
}
func Fn1355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, e, q, y, z, g, A, Z, aa, B, ab, C, r, c, ac, ad int32
	var k, l, ae, af, D, E, s, i, F, G, H, I, J, t, K, ag int32
	var L, ah, d, u, n, N, O, ai, aj, P, ak, al, Q, v, am, b int32
	var o, an, ao, ap, j, w, R, S, x, T, f, U, aq, ar, V, as int32
	var W, p, X, h int32
	Y = m.G0
	e = Y - 16
	m.G0 = e
	if l1 == 0 {
		goto e
	}
	if l0 < 1 {
		goto e
	}
	q = 0
	y = l1
j:
	z = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if z == 0 {
		goto k
	}
	g = z
l:
	A = int32(*(*int8)(unsafe.Add(a, uint32(g+38))))
	if 2 < A {
		goto m
	}
	if A == 1 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g+28)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	B = aa & -2
	ab = *(*int32)(unsafe.Add(a, uint32(B+120)))
	if uint32(B+ab<<1+128) <= uint32(Z) {
		goto f
	}
m:
	C = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if C != 0 {
		g = C
		goto l
	}
k:
	c = q + 1
n:
	if c != 0 {
		goto o
	}
	d = 19731580
b:
	if d != 0 {
		goto p
	}
	h = 0
a:
	m.G0 = e + 16
	return h
p:
	u = 0
	n = l1
q:
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	O = N & -2
	ai = *(*int32)(unsafe.Add(a, uint32(n+28)))
	aj = Fn989(m, O, ai-O+-128)
	a = m.M
	P = N & -2
	ak = *(*int32)(unsafe.Add(a, uint32(P+80)))
	al = *(*int32)(unsafe.Add(a, uint32(P+84)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	Q = 16963174
	v = 0
	am = m.G0
	b = am - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	o = Fn5126(m, Q, v)
	a = m.M
	if o < v {
		j = v
		goto c
	}
	if o != 0 {
		goto r
	}
	j = 19619644
c:
	m.G0 = b + 16
	if j != 0 {
		goto s
	}
	w = 0
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		h = w
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		h = w
		goto a
	}
	Fn2323(m, d)
	a = m.M
	h = w
	goto a
e:
	h = 19731580
	goto a
t:
	c = r
	goto n
f:
	r = q + 1
	if r < l0 {
		q = r
		y = g
		goto j
	}
	goto t
o:
	if !(-1 < c) {
		Fn4503(m, 16937735, 40)
		a = m.M
		d = 0
		goto b
	}
	if 20 < uint32(c) {
		goto u
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[16]))
	k = ad + c<<3
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
	if l == ac {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18]))) = af + -1
	Fn2386(m, l)
	a = m.M
	s = l
v:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = -1
	i = s
w:
	F = c << 2
	if F == 0 {
		goto x
	}
	base.MemoryFill(m, i+16, int32(0), F)
x:
	G = *(*int32)(unsafe.Add(a, _consts[16]))
	H = *(*int32)(unsafe.Add(a, uint32(G+3836)))
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	t = i + -8
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	K = i + -4
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J | ag&3
	L = G + 3824
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	d = i
	goto b
h:
	d = 0
	goto b
y:
	E = Fn4493(m)
	a = m.M
	if E != 0 {
		i = E
		goto w
	}
	goto h
g:
	D = Fn4590(m, 19637168, c)
	a = m.M
	if D != 0 {
		s = D
		goto v
	}
	goto h
u:
	if 536870907 < uint32(c) {
		goto y
	}
	goto g
z:
	h = d
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(d+16+u<<2))) = j
	x = 0
	T = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if T == x {
		p = x
		goto d
	}
	f = T
A:
	U = int32(*(*int8)(unsafe.Add(a, uint32(f+38))))
	if 2 < U {
		goto i
	}
	if U != 1 {
		goto B
	}
	p = f
d:
	X = u + 1
	if X != c {
		u = X
		n = p
		goto q
	}
	goto z
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	if o == 1 {
		ao = Fn5127(m, b+8, b+4)
		a = m.M
		j = ao
		goto c
	}
	ap = Fn5128(m, b+8, b+4, 0, o)
	a = m.M
	j = ap
	goto c
C:
	p = x
	goto d
i:
	W = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if W != 0 {
		f = W
		goto A
	}
	goto C
B:
	aq = *(*int32)(unsafe.Add(a, uint32(f+28)))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	V = ar & -2
	as = *(*int32)(unsafe.Add(a, uint32(V+120)))
	if uint32(aq) < uint32(V+as<<1+128) {
		goto i
	}
	p = f
	goto d
}
func Fn1775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, b, C, as, at, l, D, E, f, F, au, av, G, aw, H, ax int32
	var I, ay, az, aA, J, K, aB, L, N, x, aC, c, n, aD, aE, aF int32
	var o, O, aG, aH, p, P, Q, g, R, aI, aJ, S, aK, T, aL, U int32
	var aM, aN, aO, V, W, aP, X, Y, Z, y, aQ, d, q, aR, aS, aT int32
	var r, k, aU, s, t, aV, aW, aa, ab, z, ac, ad, aX, aY, ae, af int32
	var h, ag, aZ, A, ah, ai, i, u, aj, ak, al, am, B, an, a0, ao int32
	var ap, a1, aq, a2, e, v, a3, a4, a5, w, j int32
	ar = m.G0
	b = ar - 48
	m.G0 = b
	if l1 == 0 {
		goto i
	}
	C = 19714772
	as = 0
	at = m.G0
	l = at - 16
	m.G0 = l
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(D+56)))
	if E == as {
		goto j
	}
	f = E
k:
	F = int32(*(*int8)(unsafe.Add(a, uint32(f+38))))
	if 2 < F {
		goto l
	}
	if F == 1 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+28)))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	G = av & -2
	aw = *(*int32)(unsafe.Add(a, uint32(G+120)))
	if uint32(G+aw<<1+128) <= uint32(au) {
		goto e
	}
l:
	H = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if H != 0 {
		f = H
		goto k
	}
j:
	ax = *(*int32)(unsafe.Add(a, uint32(D+8)))
	I = ax + 3844
m:
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	az = Fn510(m, ay, C, l+12)
	a = m.M
	if az != 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4462(m, aA, C)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.G0 = l + 16
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if K < 0 {
		k = J
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	L = 16866197
	N = b + 32
	x = 0
	aC = m.G0
	c = aC - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	n = Fn5126(m, L, x)
	a = m.M
	if n < x {
		o = x
		goto b
	}
	if n != 0 {
		goto o
	}
	o = 19619644
b:
	m.G0 = c + 16
	j = o
a:
	m.G0 = b + 48
	return j
f:
	aU = 0
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22])))
	if t == aU {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22]))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23]))) = aW + -1
	Fn2386(m, t)
	a = m.M
	i = t
q:
	u = 0
	aj = *(*int32)(unsafe.Add(a, _consts[16]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+3836)))
	al = ak + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	B = i + -8
	*(*int32)(unsafe.Add(a, uint32(am))) = B
	an = i + -4
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am | a0&3
	ao = 16
	*(*int32)(unsafe.Add(a, uint32(i+ao))) = u
	*(*int64)(unsafe.Add(a, uint32(i+8))) = 0
	ap = aj + 3824
	a1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ak
	*(*int32)(unsafe.Add(a, uint32(al))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	aq = 17018131
	a2 = m.G0
	e = a2 - ao
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	v = Fn5126(m, aq, u)
	a = m.M
	if v < u {
		w = u
		goto c
	}
	if v != 0 {
		goto r
	}
	w = 19619644
c:
	m.G0 = e + 16
	j = w
	goto a
i:
	O = 19720336
	aG = 0
	aH = m.G0
	p = aH - 16
	m.G0 = p
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+56)))
	if Q == aG {
		goto s
	}
	g = Q
t:
	R = int32(*(*int8)(unsafe.Add(a, uint32(g+38))))
	if 2 < R {
		goto u
	}
	if R == 1 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+28)))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	S = aJ & -2
	aK = *(*int32)(unsafe.Add(a, uint32(S+120)))
	if uint32(S+aK<<1+128) <= uint32(aI) {
		goto g
	}
u:
	T = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if T != 0 {
		g = T
		goto t
	}
s:
	aL = *(*int32)(unsafe.Add(a, uint32(P+8)))
	U = aL + 3844
v:
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	aN = Fn510(m, aM, O, p+12)
	a = m.M
	if aN != 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4462(m, aO, O)
	a = m.M
w:
	V = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.G0 = p + 16
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if W < 0 {
		k = V
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	X = 16866197
	Y = 16
	Z = b + Y
	y = 0
	aQ = m.G0
	d = aQ - Y
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	q = Fn5126(m, X, y)
	a = m.M
	if q < y {
		r = y
		goto d
	}
	if q != 0 {
		goto x
	}
	r = 19619644
d:
	m.G0 = d + 16
	j = r
	goto a
e:
	I = f + 16
	goto m
o:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD
	if n == 1 {
		aE = Fn5127(m, c+8, c+4)
		a = m.M
		o = aE
		goto b
	}
	aF = Fn5128(m, c+8, c+4, 0, n)
	a = m.M
	o = aF
	goto b
g:
	U = g + 16
	goto v
x:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aR
	if q == 1 {
		aS = Fn5127(m, d+8, d+4)
		a = m.M
		r = aS
		goto d
	}
	aT = Fn5128(m, d+8, d+4, 0, q)
	a = m.M
	r = aT
	goto d
p:
	aa = 19608672
	ab = 0
	z = *(*int32)(unsafe.Add(a, _consts[24]))
	ac = *(*int32)(unsafe.Add(a, _consts[25]))
	if z&4 == ab {
		af = ac
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, _consts[26]))
	aX = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	ae = aX + aY
	af = ac + ae<<2 + (ae+3)&-4 + 4
y:
	h = Fn4589(m, af, (int32(uint32(z)>>14)&1+base.B2i32(z&24 != ab))<<3)
	a = m.M
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = aa
	ag = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = ag + 1
z:
	Fn2386(m, h)
	a = m.M
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if aZ&4 == 0 {
		goto h
	}
	Fn2054(m, h, aa)
	a = m.M
h:
	if h != 0 {
		i = h
		goto q
	}
	A = 0
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		j = A
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		j = A
		goto a
	}
	Fn2323(m, k)
	a = m.M
	j = A
	goto a
r:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a3
	if v == 1 {
		a4 = Fn5127(m, e+8, e+4)
		a = m.M
		w = a4
		goto c
	}
	a5 = Fn5128(m, e+8, e+4, 0, v)
	a = m.M
	w = a5
	goto c
}
func Fn2014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, ah, B, i, j, C, D, E, k, F, ai, G, l, n, d, aj int32
	var H, o, p, I, J, K, q, L, ak, N, r, s, t, O, u, v int32
	var P, Q, R, w, S, al, T, x, y, U, e, b, V, am, an, f int32
	var W, g, X, Y, ao, ap, z, Z, aa, ab, ac, ad, ae, A, af, aq int32
	var ag, ar, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 19614240 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if ah&536870912 != 0 {
		goto g
	}
	B = 19614240
	i = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if i != 0 {
		goto l
	}
	j = c
m:
	if j != B {
		goto n
	}
	n = 1
h:
	if n == 0 {
		return 19620436
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if d == 19614240 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if aj&536870912 != 0 {
		goto b
	}
	H = 19614240
	o = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if o != 0 {
		goto o
	}
	p = d
p:
	if p != H {
		goto q
	}
	s = 1
i:
	if s != 0 {
		goto b
	}
	return 19620436
c:
	n = l
	goto h
l:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if E < 1 {
		l = D
		goto c
	}
	k = i + 16
	F = E
r:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if ai == B {
		goto s
	}
	G = F + -1
	if G == 0 {
		l = D
		goto c
	}
	k = k + 4
	F = G
	goto r
t:
	l = 0
	goto c
n:
	C = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if C != 0 {
		j = C
		goto m
	}
	goto t
s:
	n = 1
	goto h
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t != 19614240 {
		goto u
	}
	U = 1
v:
	e = 0
	b = Fn2003(m, l0, U)
	a = m.M
	if b == e {
		h = e
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if V == 19611248 {
		goto w
	}
	if V != 19614240 {
		goto x
	}
w:
	am = Fn1983(m, b, l1, 1, 0)
	a = m.M
	z = am
j:
	if z == 0 {
		goto y
	}
z:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		h = e
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		h = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
d:
	s = r
	goto i
o:
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if K < 1 {
		r = J
		goto d
	}
	q = o + 16
	L = K
A:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if ak == H {
		goto B
	}
	N = L + -1
	if N == 0 {
		r = J
		goto d
	}
	q = q + 4
	L = N
	goto A
C:
	r = 0
	goto d
q:
	I = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if I != 0 {
		p = I
		goto p
	}
	goto C
B:
	s = 1
	goto i
u:
	O = 19614240
	u = *(*int32)(unsafe.Add(a, uint32(t+172)))
	if u != 0 {
		goto D
	}
	v = t
E:
	if v != O {
		goto F
	}
	y = 1
k:
	U = base.B2i32(y != 0)
	goto v
e:
	y = x
	goto k
D:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if R < 1 {
		x = Q
		goto e
	}
	w = u + 16
	S = R
G:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == O {
		goto H
	}
	T = S + -1
	if T == 0 {
		x = Q
		goto e
	}
	w = w + 4
	S = T
	goto G
I:
	x = 0
	goto e
F:
	P = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if P != 0 {
		v = P
		goto E
	}
	goto I
H:
	y = 1
	goto k
a:
	return h
y:
	ab = *(*int32)(unsafe.Add(a, _consts[16]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	A = b + -8
	*(*int32)(unsafe.Add(a, uint32(ae))) = A
	af = b + -4
	aq = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | aq&3
	ag = ab + 3824
	ar = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = A
	h = b
	goto a
x:
	an = m.G0
	f = an - 16
	m.G0 = f
	W = Fn2340(m, l1, 19715004, f+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
f:
	m.G0 = f + 16
	if W < 0 {
		goto z
	}
	if W != 0 {
		ao = Fn1983(m, b, l1, 1, 0)
		a = m.M
		z = ao
		goto j
	}
	ap = Fn1997(m, b, l1, 1)
	a = m.M
	z = ap
	goto j
}
func Fn2035(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, q, r, z, A, B, c, b, j, C, D, E, e, F, G, f int32
	var k, H, s, I, g, l, J, t, n, o, u, v, K, p, w, x int32
	var h, y, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == 0 {
		return 0
	}
	q = l0 + 12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if r != z {
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[28]))
		Fn4467(m, B, 16856977)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(q))) = -1
		return A
	}
	c = *(*int32)(unsafe.Add(a, uint32(d+24)))
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	j = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if j == 0 {
		goto d
	}
	if r <= b {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j+D<<2+b+4))))
	n = int32(int64(c)+int64(int32(1)<<(uint(C)%32))) + E<<3 + 20
	o = b
c:
	u = l0 + 24
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4467(m, K, 16861023)
	a = m.M
a:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		i = p
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		i = p
		goto b
	}
	Fn2323(m, d)
	a = m.M
	return 0
b:
	return i
e:
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = o + 1
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		i = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y + 1
	i = h
	goto b
d:
	e = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	if F == 0 {
		goto f
	}
	if e <= b {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	f = int32(int64(c)+int64(int32(1)<<(uint(G)%32))) + b<<3 + 20
	k = b
g:
	H = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if H != 0 {
		n = f
		o = k
		goto c
	}
	s = k + 1
	if e != s {
		f = f + 8
		k = s
		goto g
	}
	goto a
f:
	if e <= b {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	g = int32(int64(int32(1)<<(uint(I)%32))+int64(b*12)) + c + 24
	l = b
h:
	J = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if J != 0 {
		n = g
		o = l
		goto c
	}
	t = l + 1
	if e == t {
		goto a
	}
	g = g + 12
	l = t
	goto h
}
func Fn2087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, b, O, e, P, h, Q, q, r, f, R, s, d, S, t, T int32
	var U, u, i, v, w, j, x, k, l, y, z, A, n, B, V, C int32
	var o, p, D, W, E, F, X, G, H, I, J, g, K, L, c int32
	_ = X
	N = m.G0
	b = N - 16
	m.G0 = b
	if uint32(l2+-1) < 2 {
		goto d
	}
	O = Fn4626(m, 16794836, l2, 1, 2)
	a = m.M
	if O != 0 {
		goto d
	}
	c = 0
a:
	m.G0 = b + 16
	return c
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		h = 19619644
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = P
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if Q != 19646544 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if q != -1 {
		I = q
		goto e
	}
i:
	r = Fn2347(m, e)
	a = m.M
	if r != -1 {
		I = r
		goto e
	}
	f = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	s = R + 88
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	S = *(*int32)(unsafe.Add(a, uint32(d+4)))
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	if S == t {
		goto j
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	u = U + 88
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	if i == T {
		goto b
	}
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
	c = f
	goto a
e:
	J = Fn1934(m, l0, e, I, b+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
f:
	if J == -3 {
		c = 0
		goto a
	}
	if J == -1 {
		goto k
	}
	if g != 0 {
		c = g
		goto a
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
l:
	c = h
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j != 19614240 {
		goto m
	}
	E = 17017318
	F = t
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	X = Fn4454(m, F, E, b)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		c = f
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		c = f
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = f
	goto a
m:
	x = 19614240
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto o
	}
	l = j
p:
	if l != x {
		goto q
	}
	p = 1
g:
	if p != 0 {
		goto r
	}
	D = 17017359
s:
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	E = D
	F = W
	goto n
c:
	p = o
	goto g
o:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if A < 1 {
		o = z
		goto c
	}
	n = k + 16
	B = A
t:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if V == x {
		goto u
	}
	C = B + -1
	if C == 0 {
		o = z
		goto c
	}
	n = n + 4
	B = C
	goto t
v:
	o = 0
	goto c
q:
	y = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if y != 0 {
		l = y
		goto p
	}
	goto v
u:
	p = 1
	goto g
r:
	D = 17017318
	goto s
}
func Fn2170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, S, u, v, w, T, x, i, d, y, j, k, l, e, z int32
	var f, g, A, c, U, B, b, V, C, W, X, n, o, p, D, Y int32
	var E, q, Z, r, aa, F, G, ab, H, ac, ad, ae, I, J, af, K int32
	var ag, ah, ai, aj, ak, L, N, O, P, h, Q, R, al, am, an, ao int32
	var ap, aq int32
	_ = aq
	s = 24
	t = *(*int32)(unsafe.Add(a, uint32(l0+s)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = 64
	v = t + base.B2i32(S == u)
	w = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	x = w + base.B2i32(T == u)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if d == 0 {
		f = i
		g = d
		goto b
	}
	if d != i&255 {
		f = i
		g = d
		goto b
	}
	y = 1
	j = v + y
	k = x + y
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if e == 0 {
		f = l
		g = e
		goto b
	}
	z = 1
	if e == l&255 {
		j = j + z
		k = k + z
		goto e
	}
	f = l
	g = e
b:
	if g-f&255 != 0 {
		goto a
	}
	A = 12
	c = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	U = *(*int32)(unsafe.Add(a, uint32(l1+A)))
	if c != U {
		goto a
	}
	B = 20
	b = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	V = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	if b != V {
		goto a
	}
	if b < 1 {
		goto d
	}
	C = 28
	W = *(*int32)(unsafe.Add(a, uint32(l1+C)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	n = W
	o = b + -1
	p = X
f:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if D != Y {
		goto a
	}
	if D == 0 {
		goto d
	}
	E = 4
	if o != 0 {
		n = n + E
		o = o + -1
		p = p + E
		goto f
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if q == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q+b<<2+-4)))
	if -1 < Z {
		goto c
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if r == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r+b<<2+-4)))
	if -1 < aa {
		goto c
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	G = b << 2
	ab = *(*int32)(unsafe.Add(a, uint32(F+G+-4)))
	if ab != c {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	ac = *(*int32)(unsafe.Add(a, uint32(H+G+-4)))
	if ac == c {
		L = q
		N = c
		O = b
		P = F
		h = 0
		Q = r
		R = H
		goto i
	}
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+b<<2+-4)))
	I = Fn2579(m, c*ae)
	a = m.M
	if I == 0 {
		goto j
	}
	J = 36
	af = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	K = 32
	ag = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+K)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	L = ah
	N = aj
	O = ak
	P = ai
	h = I
	Q = af
	R = ag
i:
	al = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn2192(m, al, O, N, am, P, L, an, R, Q, h)
	a = m.M
	if h == 0 {
		goto k
	}
	Fn2582(m, h)
	a = m.M
k:
	return 0
j:
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = Fn1228(m, ap)
	a = m.M
	return -1
a:
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, ao, 16818274)
	a = m.M
	return -1
}
func Fn2179(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, o, e, p, z, A, B, C, D, E, q, F, r, k, G, c int32
	var H, I, l, J, d, K, s, f, g, t, L, N, O, u, h, P int32
	var Q, n, R, S, T, i, U, V, v, W, j, w, X, x, Y, Z int32
	var aa, b int32
	_ = V
	y = m.G0
	o = 16
	e = y - o
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	if p != -1 {
		b = p
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if z&1 != 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+8))))
	if B&1 == 0 {
		goto j
	}
i:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, C, 16795957)
	a = m.M
	b = -1
a:
	m.G0 = e + 16
	return b
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, E, 16795918)
		a = m.M
		b = -1
		goto a
	}
	q = l0 + 28
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	k = -1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	c = r + base.B2i32(G == 64)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch H + -63 {
	case 0, 3, 35, 36:
		d = 1
		goto b
	default:
		f = k
	case 9, 38, 41:
		goto k
	case 10, 13, 15, 17, 39, 42, 45, 47:
		goto l
	case 18, 37, 50:
		goto m
	case 27:
		goto n
	}
d:
	if f < 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch t + -98 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	if t != 66 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if L != 0 {
		goto c
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if u == 0 {
		goto q
	}
	h = l0 + 24
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	Q = Fn2347(m, u)
	a = m.M
	n = -1
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R + n
	if Q == n {
		b = n
		goto a
	}
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if S&10 != 0 {
		j = F
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	i = Fn2579(m, T)
	a = m.M
	if i != 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	V = Fn1228(m, U)
	a = m.M
	b = -1
	goto a
c:
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aa, 17028806)
	a = m.M
	b = -1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c
	f = s
	goto d
b:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if K != 0 {
		f = k
		goto d
	}
	s = d
	goto g
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	switch I + -100 {
	case 0:
		goto s
	default:
		f = k
		goto d
	case 2:
		l = 8
		goto h
	}
m:
	d = 8
	goto b
l:
	d = 4
	goto b
k:
	d = 2
	goto b
h:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if J == 0 {
		s = l
		goto g
	}
	d = l
	goto b
s:
	l = 16
	goto h
o:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if O != 0 {
		goto c
	}
	goto e
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if N == 0 {
		goto e
	}
	goto c
f:
	w = l0 + 16
	X = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	x = Fn5202(m, j, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	Y = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if j == Y {
		b = x
		goto a
	}
	Fn2582(m, j)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	b = Z
	goto a
r:
	v = -1
	W = Fn2172(m, i, q, 67)
	a = m.M
	if v < W {
		j = i
		goto f
	}
	Fn2582(m, i)
	a = m.M
	b = v
	goto a
}
func Fn2282(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, g, n, w, o, p, x, y, z, q, A, V, B, r, s, W int32
	var X, Y, e, C, D, h, t, u, Z, b, v, aa, ab, ac, E, F int32
	var c, ad, G, H, ae, I, af, J, K, ag, L, N, O, ah, f, P int32
	var Q, R, i, j, k, d, ai, aj, S, T, ak, al, l int32
	_ = ag
	U = m.G0
	g = U - 16
	m.G0 = g
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 19619052 {
		goto h
	}
	w = 19619052
	o = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if o != 0 {
		goto l
	}
	p = n
m:
	if p != w {
		goto n
	}
	s = 1
i:
	if s != 0 {
		goto h
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn3310(m, 16861263)
	a = m.M
	if e == W {
		goto b
	}
	Fn4458(m, Y, X, e)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	l = 0
c:
	m.G0 = g + 16
	return l
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h == 0 {
		goto a
	}
	t = 19700280
	u = g + 12
	Z = m.G0
	b = Z - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if v == 19614240 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if aa&536870912 != 0 {
		goto d
	}
	ab = Fn2866(m, v, 19614240)
	a = m.M
	if ab != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	k = -1
j:
	m.G0 = b + 16
	if k < 0 {
		l = 0
		goto c
	}
	if k == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aj&16 != 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, al, 16877114)
	a = m.M
	l = ak
	goto c
e:
	s = r
	goto i
l:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if z < 1 {
		r = y
		goto e
	}
	q = o + 16
	A = z
p:
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if V == w {
		goto q
	}
	B = A + -1
	if B == 0 {
		r = y
		goto e
	}
	q = q + 4
	A = B
	goto p
r:
	r = 0
	goto e
n:
	x = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if x != 0 {
		p = x
		goto m
	}
	goto r
q:
	s = 1
	goto i
d:
	ac = *(*int32)(unsafe.Add(a, _consts[29]))
	if ac != 19646544 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, _consts[30]))
	if E != -1 {
		O = E
		goto k
	}
s:
	F = Fn2347(m, t)
	a = m.M
	if F != -1 {
		O = F
		goto k
	}
	c = Fn4477(m)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c+4)))
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	if ad == G {
		goto t
	}
	Fn4456(m, c)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	k = -1
	goto j
k:
	ah = Fn1934(m, h, t, O, b+12)
	a = m.M
	if ah != -3 {
		goto u
	}
	i = 0
	j = -1
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	k = j
	goto j
t:
	H = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if H != 19614240 {
		goto v
	}
	J = 17017318
	K = G
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	ag = Fn4454(m, K, J, b)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
	goto f
v:
	ae = Fn2866(m, H, 19614240)
	a = m.M
	if ae != 0 {
		goto x
	}
	I = 17017359
y:
	af = *(*int32)(unsafe.Add(a, _consts[11]))
	J = I
	K = af
	goto w
x:
	I = 17017318
	goto y
u:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		P = 0
		i = P
		j = P
		goto g
	}
	Q = 1
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		i = f
		j = Q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
	i = f
	j = Q
	goto g
o:
	if d != 19619644 {
		l = d
		goto c
	}
	goto a
	goto a
}
func Fn2284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, c, n, x, o, p, y, z, A, q, B, af, C, r, s, ag int32
	var ah, ai, g, D, E, i, t, u, aj, d, v, ak, al, am, F, G int32
	var e, an, H, I, ao, J, ap, K, L, aq, N, O, P, ar, h, Q int32
	var R, S, j, k, l, b, as, at, T, U, V, W, X, Y, Z, w int32
	var aa, au, av, aw, ab, ac, ad, ax, f int32
	_, _ = aq, aw
	ae = m.G0
	c = ae - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 19619052 {
		goto i
	}
	x = 19619052
	o = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if o != 0 {
		goto n
	}
	p = n
o:
	if p != x {
		goto p
	}
	s = 1
j:
	if s != 0 {
		goto i
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn3310(m, 16861263)
	a = m.M
	if g == ag {
		goto d
	}
	Fn4458(m, ai, ah, g)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	f = -1
a:
	m.G0 = c + 16
	return f
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i == 0 {
		goto b
	}
	t = 19700280
	u = c + 12
	aj = m.G0
	d = aj - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if v == 19614240 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if ak&536870912 != 0 {
		goto e
	}
	al = Fn2866(m, v, 19614240)
	a = m.M
	if al != 0 {
		goto e
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	l = -1
k:
	m.G0 = d + 16
	if l < 0 {
		goto q
	}
	if l == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(b+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&16 != 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	W = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, _consts[31])) = X
	if X != 0 {
		goto c
	}
	ad = 19619644
s:
	Fn2323(m, ad)
	a = m.M
c:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = ax
	goto a
f:
	s = r
	goto j
n:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if A < 1 {
		r = z
		goto f
	}
	q = o + 16
	B = A
t:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if af == x {
		goto u
	}
	C = B + -1
	if C == 0 {
		r = z
		goto f
	}
	q = q + 4
	B = C
	goto t
v:
	r = 0
	goto f
p:
	y = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if y != 0 {
		p = y
		goto o
	}
	goto v
u:
	s = 1
	goto j
q:
	f = -1
	goto a
w:
	Y = Fn3380(m, b, c+8)
	a = m.M
	if Y != 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		f = -1
		goto a
	}
	w = -1
	aa = Z + w
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		f = w
		goto a
	}
	Fn2323(m, b)
	a = m.M
	f = w
	goto a
e:
	am = *(*int32)(unsafe.Add(a, _consts[29]))
	if am != 19646544 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, _consts[30]))
	if F != -1 {
		P = F
		goto l
	}
y:
	G = Fn2347(m, t)
	a = m.M
	if G != -1 {
		P = G
		goto l
	}
	e = Fn4477(m)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	if an == H {
		goto z
	}
	Fn4456(m, e)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	l = -1
	goto k
l:
	ar = Fn1934(m, i, t, P, d+12)
	a = m.M
	if ar != -3 {
		goto A
	}
	j = 0
	k = -1
h:
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	l = k
	goto k
z:
	I = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if I != 19614240 {
		goto B
	}
	K = 17017318
	L = H
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	aq = Fn4454(m, L, K, d)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto g
	}
	Fn2323(m, e)
	a = m.M
	goto g
B:
	ao = Fn2866(m, I, 19614240)
	a = m.M
	if ao != 0 {
		goto D
	}
	J = 17017359
E:
	ap = *(*int32)(unsafe.Add(a, _consts[11]))
	K = J
	L = ap
	goto C
D:
	J = 17017318
	goto E
A:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		Q = 0
		j = Q
		k = Q
		goto h
	}
	R = 1
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		j = h
		k = R
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
	j = h
	k = R
	goto h
r:
	if b != 19619644 {
		goto w
	}
	goto b
x:
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au <= l2 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, av, 16876529)
	a = m.M
m:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		goto c
	}
	ad = b
	goto s
F:
	aw = Fn9535(m, l1, Y)
	a = m.M
	goto m
	goto m
}
func Fn2602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var N, b, O, P, k, g, r, l, Q, n, s, c, t, u, e, v int32
	var h, w, d, i, x, R, o, S, T, U, V, W, X, Y, Z, y int32
	var aa, z, A, B, j, C, D, p, f, E, F, q, G, H int32
	var I, J, K, L int64
	_ = Z
	N = m.G0
	b = N - 32
	m.G0 = b
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l6))) = I
	if uint32(l3+-4194305) < 4290772992 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if O == 1 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	k = P << 15
	if uint32(l0+k) <= uint32(l2) {
		goto a
	}
	g = l2 - l0
	if l1 != 0 {
		goto d
	}
	r = g
e:
	l = r & -32768
	Q = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	n = Q << 15
	if uint32(n) < uint32(l) {
		goto f
	}
	s = n
g:
	if uint32(g) < uint32(n) {
		goto h
	}
	c = s
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l0 + c
	if l1 != 0 {
		goto j
	}
	t = l3 + 32767
k:
	u = (g + t) & -32768
	if uint32(u) < uint32(k) {
		goto l
	}
	e = k
m:
	v = e - c
	if uint32(e) < uint32(v) {
		goto n
	}
	h = v
o:
	*(*int32)(unsafe.Add(a, uint32(l5))) = h
	if uint32(e) <= uint32(c) {
		goto a
	}
	w = 15
	d = int32(uint32(h) >> (uint(w) % 32))
	i = int32(uint32(c) >> (uint(w) % 32))
	if uint32(d+i) < 129 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = h
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l3
	x = 16
	*(*int32)(unsafe.Add(a, uint32(b+x))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	R = m.G0
	o = R - x
	m.G0 = o
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	if S != 0 {
		goto q
	}
	Fn2428(m, 19626440)
	a = m.M
q:
	T = *(*int32)(unsafe.Add(a, _consts[33]))
	if T != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[34]))
	if U != 0 {
		goto r
	}
	Fn2428(m, 19626400)
	a = m.M
r:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[35]))
	if W == V {
		goto c
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[36]))
	if Y < X {
		goto b
	}
	Z = 0
	y = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = y + 1
	aa = *(*int32)(unsafe.Add(a, _consts[36]))
	if aa < y {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	Fn2429(m, 17032128, 17032831, b)
	a = m.M
c:
	m.G0 = o + 16
p:
	if d == 0 {
		goto s
	}
	if d != 128 {
		goto t
	}
	J = -1
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l6))) = J
a:
	m.G0 = b + 32
	return
d:
	r = g + 32767
	goto e
f:
	s = l
	goto g
h:
	c = l
	goto i
j:
	t = l3
	goto k
l:
	e = u
	goto m
n:
	h = 0
	goto o
t:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l6))) = L
	z = l6 + int32(uint32(c)>>20)<<2
	A = -1
	B = 32 - i&31
	if uint32(d) < uint32(B) {
		goto u
	}
	j = B
v:
	if 31 < uint32(j) {
		goto w
	}
	C = int32(int64(A<<(uint(j)%32))^int64(int32(-1))) << (uint(i) % 32)
x:
	*(*int32)(unsafe.Add(a, uint32(z))) = C
	D = d - j
	if D == 0 {
		goto a
	}
	p = z + 4
	f = D
y:
	E = -1
	F = 32
	if uint32(f) < uint32(F) {
		goto z
	}
	q = F
A:
	if 31 < uint32(f) {
		goto B
	}
	G = int32(int64(E<<(uint(q)%32)) ^ int64(int32(-1)))
C:
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	H = f - q
	if H != 0 {
		p = p + 4
		f = H
		goto y
	}
	goto a
s:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l6))) = K
	goto a
u:
	j = d
	goto v
w:
	C = A
	goto x
z:
	q = f
	goto A
B:
	G = E
	goto C
}
func Fn2646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, g, J, K, L, N, o, p, q, h, O, r, P, d, Q, e int32
	var R, f, s, t, u, i, v, S, c, w, T, x, y, z, U, A int32
	var V, W, X, Y, Z, j, B, C, D, k, l, E, F, n, G, H int32
	var b int32
	_, _ = N, Z
	I = m.G0
	g = I - 16
	m.G0 = g
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if J == 19610276 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	N = Fn4454(m, L, 16950468, g)
	a = m.M
	b = K
a:
	m.G0 = g + 16
	return b
f:
	o = 19674560
	p = 0
	q = Fn2344(m, l1, o, p)
	a = m.M
	if !(p <= q) {
		b = 0
		goto a
	}
	if q != 0 {
		d = o
		goto b
	}
	h = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	r = Fn2344(m, O, l1, h)
	a = m.M
	if r < h {
		b = h
		goto a
	}
	if r == 0 {
		d = l1
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	d = P
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = Fn548(m, d, Q)
	a = m.M
	if e == 0 {
		b = 0
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = Fn547(m, R, e)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	if f == 0 {
		b = 0
		goto a
	}
	u = 16
	i = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	S = m.G0
	c = S - u
	m.G0 = c
	w = Fn540(m, v, d, 4)
	a = m.M
	if w != 19620436 {
		j = w
		goto g
	}
	T = 0
	x = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[38])) = y
	if y != 0 {
		goto d
	}
	Fn2323(m, 19620436)
	a = m.M
d:
	z = 4
	U = *(*int32)(unsafe.Add(a, uint32(d+z)))
	A = 12
	V = *(*int32)(unsafe.Add(a, uint32(U+A)))
	W = *(*int32)(unsafe.Add(a, uint32(v+z)))
	X = *(*int32)(unsafe.Add(a, uint32(W+A)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 17003085
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = Fn4454(m, Y, 17025835, c)
	a = m.M
	j = T
g:
	m.G0 = c + 16
	if j != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B <= 1073741823 {
		goto i
	}
	b = 0
	goto a
h:
	D = l0 + 8
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	if F != 0 {
		goto e
	}
	Fn2323(m, l)
	a = m.M
e:
	n = 19619644
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		b = n
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		b = n
		goto a
	}
	Fn2323(m, k)
	a = m.M
	b = n
	goto a
i:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		b = 0
		goto a
	}
	Fn2323(m, f)
	a = m.M
	b = 0
	goto a
}
func Fn2669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, h, e, w, i, j, x, y, z, k, A, X, B, l, n, C int32
	var D, o, p, E, F, G, q, H, Y, I, r, s, d, J, Z, aa int32
	var K, L, N, O, ab, ac, f, P, Q, ad, g, t, b, R, S, ae int32
	var u, T, U, V, v, c int32
	W = m.G0
	h = W - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if e == 19634640 {
		goto b
	}
	if e == 19635216 {
		goto b
	}
	w = 19634640
	i = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if i != 0 {
		goto i
	}
	j = e
j:
	if j != w {
		goto k
	}
	n = 1
e:
	if n != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	D = 19635216
	o = *(*int32)(unsafe.Add(a, uint32(C+172)))
	if o != 0 {
		goto l
	}
	p = C
m:
	if p != D {
		goto n
	}
	s = 1
f:
	if s != 0 {
		goto b
	}
	d = Fn2705(m, l0, l1)
	a = m.M
	if d != 0 {
		goto o
	}
	c = 0
a:
	m.G0 = h + 16
	return c
b:
	O = 12
	ab = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1+O)))
	if ab <= ac {
		goto p
	}
	c = 19571624
	goto a
c:
	n = l
	goto e
i:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if z < 1 {
		l = y
		goto c
	}
	k = i + 16
	A = z
q:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X == w {
		goto r
	}
	B = A + -1
	if B == 0 {
		l = y
		goto c
	}
	k = k + 4
	A = B
	goto q
s:
	l = 0
	goto c
k:
	x = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if x != 0 {
		j = x
		goto j
	}
	goto s
r:
	n = 1
	goto e
d:
	s = r
	goto f
l:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if G < 1 {
		r = F
		goto d
	}
	q = o + 16
	H = G
t:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if Y == D {
		goto u
	}
	I = H + -1
	if I == 0 {
		r = F
		goto d
	}
	q = q + 4
	H = I
	goto t
v:
	r = 0
	goto d
n:
	E = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if E != 0 {
		p = E
		goto m
	}
	goto v
u:
	s = 1
	goto f
o:
	J = 12
	Z = *(*int32)(unsafe.Add(a, uint32(d+J)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0+J)))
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
	if Z == aa {
		goto w
	}
	N = 19571624
x:
	c = N
	goto a
w:
	N = 19571608
	goto x
p:
	f = 0
	P = 0
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if f <= Q {
		goto z
	}
	c = 19571608
	goto a
A:
	c = v
	goto a
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = ad + f<<3
	t = f
B:
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if b == 0 {
		goto C
	}
	if b != 19635428 {
		goto D
	}
C:
	R = t + 1
	if R <= Q {
		g = g + 8
		t = R
		goto B
	}
	c = 19571608
	goto a
D:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 1
E:
	ae = *(*int32)(unsafe.Add(a, uint32(g+4)))
	u = Fn2663(m, l1, b, ae, h+12)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	if u != 0 {
		goto F
	}
	V = 19571624
G:
	if -1 < u {
		goto H
	}
	v = 0
I:
	if 0 < u {
		f = t + 1
		P = v
		goto y
	}
	goto A
F:
	V = P
	goto G
H:
	v = V
	goto I
}
func Fn2720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, aS, b, T, U, V, W, q, aT, aU, c, r, s, aV, X, aW int32
	var Y, aX, Z, aa, ab, aY, g, l, t, aZ, ac, a0, n, u, ad, ae int32
	var af, h, v, ag, ah, a1, w, x, y, z, a2, ai, e, aj, ak, A int32
	var al, a3, am, a4, an, B, ao, C, a5, ap, aq, D, ar, as, at, a6 int32
	var E, au, a7, F, av, aw, ax, ay, G, az, aA, aB, aC, aD, aE, H int32
	var a8, a9, d, I, J, ba, aF, bb, aG, bc, aH, aI, aJ, bd, i, o int32
	var K, be, aK, bf, p, L, aL, aM, aN, j, N, aO, aP, bg, O, P int32
	var Q, R, bh, aQ, f, aR, k int32
	S = 0
	aS = m.G0
	b = aS - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	T = b + 24
	U = b + 20
	V = b + 16
	W = b + 12
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 19614240 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if aT&536870912 != 0 {
		goto d
	}
	aU = Fn2866(m, q, 19614240)
	a = m.M
	if aU != 0 {
		goto d
	}
	aj = 0
l:
	if aj == 0 {
		k = S
		goto c
	}
	ak = l0 + 12
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < al {
		am = A
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = al + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = a3
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = Fn2663(m, l0, am, a4, b+28)
	a = m.M
	if an < 0 {
		goto o
	}
	if an == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ao = -1
	*(*int32)(unsafe.Add(a, uint32(B+4))) = ao
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 19635428
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5 + ao
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aq
	if aq != 0 {
		goto e
	}
	Fn2323(m, C)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aA
	if aA != 0 {
		goto h
	}
	Fn2323(m, G)
	a = m.M
h:
	aB = b + 24
	aC = b + 20
	aD = b + 16
	aE = b + 12
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if H == 19614240 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H+84)))
	if a8&536870912 != 0 {
		goto f
	}
	a9 = Fn2866(m, H, 19614240)
	a = m.M
	if a9 != 0 {
		goto f
	}
	aR = 0
q:
	if aR != 0 {
		goto m
	}
	k = 0
c:
	m.G0 = b + 32
	return k
d:
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	r = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if r == 0 {
		goto r
	}
	s = 0
	if c < s {
		e = s
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aV <= c {
		e = s
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(X+5))))
	Y = r + 4
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Z = 2
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Y+aX<<(uint(Z)%32)+c))))
	ab = *(*int32)(unsafe.Add(a, uint32(int32(int64(X)+int64(int32(1)<<(uint(aW)%32)))+aa<<3+20)))
	aY = *(*int32)(unsafe.Add(a, uint32(Y+aa<<(uint(Z)%32))))
	w = ab + 12
	x = c
	y = aY
	z = ab
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(T))) = x + 1
	if U == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = z
s:
	if V == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = y
t:
	ai = 1
	if W == 0 {
		e = ai
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a2
	e = ai
a:
	aj = e
	goto l
r:
	g = 0
	if c < g {
		e = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	t = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if t <= c {
		e = g
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	ac = int32(int64(l)+int64(int32(1)<<(uint(aZ)%32))) + 20
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	if a0 == 0 {
		goto u
	}
	n = ac + c<<3
	u = c
v:
	ad = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ad != 0 {
		goto w
	}
	ae = u + 1
	if t != ae {
		n = n + 8
		u = ae
		goto v
	}
	e = g
	goto a
u:
	h = ac + c*12
	v = c
x:
	ag = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if ag != 0 {
		goto y
	}
	ah = v + 1
	if t != ah {
		h = h + 12
		v = ah
		goto x
	}
	e = g
	goto a
w:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	w = af + 12
	x = u
	y = ad
	z = af
	goto i
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	w = h
	x = v
	y = ag
	z = a1
	goto i
g:
	k = -1
	goto c
j:
	Fn2323(m, ay)
	a = m.M
	goto g
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = au + 1
z:
	a7 = Fn2657(m, l0, E, a6)
	a = m.M
	if a7 == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < av {
		goto g
	}
	aw = -1
	ax = av + aw
	*(*int32)(unsafe.Add(a, uint32(F))) = ax
	if ax != 0 {
		k = aw
		goto c
	}
	ay = F
	goto j
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ar {
		goto g
	}
	as = -1
	at = ar + as
	*(*int32)(unsafe.Add(a, uint32(D))) = at
	if at == 0 {
		ay = D
		goto j
	}
	k = as
	goto c
f:
	d = *(*int32)(unsafe.Add(a, uint32(aB)))
	I = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if I == 0 {
		goto A
	}
	J = 0
	if d < J {
		f = J
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ba <= d {
		f = J
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aF+5))))
	aG = I + 4
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aH = 2
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aG+bc<<(uint(aH)%32)+d))))
	aJ = *(*int32)(unsafe.Add(a, uint32(int32(int64(aF)+int64(int32(1)<<(uint(bb)%32)))+aI<<3+20)))
	bd = *(*int32)(unsafe.Add(a, uint32(aG+aI<<(uint(aH)%32))))
	O = aJ + 12
	P = d
	Q = bd
	R = aJ
k:
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = P + 1
	if aC == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = R
B:
	if aD == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = Q
C:
	aQ = 1
	if aE == 0 {
		f = aQ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bh
	f = aQ
b:
	aR = f
	goto q
A:
	i = 0
	if d < i {
		f = i
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	K = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if K <= d {
		f = i
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	aK = int32(int64(o)+int64(int32(1)<<(uint(be)%32))) + 20
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(o+6))))
	if bf == 0 {
		goto D
	}
	p = aK + d<<3
	L = d
E:
	aL = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if aL != 0 {
		goto F
	}
	aM = L + 1
	if K != aM {
		p = p + 8
		L = aM
		goto E
	}
	f = i
	goto b
D:
	j = aK + d*12
	N = d
G:
	aO = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aO != 0 {
		goto H
	}
	aP = N + 1
	if K != aP {
		j = j + 12
		N = aP
		goto G
	}
	f = i
	goto b
F:
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	O = aN + 12
	P = L
	Q = aL
	R = aN
	goto k
H:
	bg = *(*int32)(unsafe.Add(a, uint32(j+4)))
	O = j
	P = N
	Q = aO
	R = bg
	goto k
}
func Fn2733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aC, E, g, aD, c, aE, F, G, d, aF, H, aG, I, j, J, K int32
	var L, N, k, O, l, P, aH, n, Q, R, b, o, S, p, q, T int32
	var U, V, r, W, aI, X, s, t, u, aJ, aK, Y, aL, Z, aM, aa int32
	var aN, ab, h, ac, ad, v, ae, af, w, ag, ah, ai, aj, x, ak, y int32
	var al, am, an, z, ao, ap, aq, A, ar, B, as, aO, C, at, au, f int32
	var av, aw, ax, i, ay, az, aP, aQ, e, aR, aA, aB, D int32
	_ = aG
	aC = m.G0
	E = 16
	g = aC - E
	m.G0 = g
	aD = m.G0
	c = aD - E
	m.G0 = c
	aE = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aE != 19646544 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if F != -1 {
		K = F
		goto h
	}
k:
	G = Fn2347(m, l1)
	a = m.M
	if G != -1 {
		K = G
		goto h
	}
	d = Fn4477(m)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d+4)))
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	if aF == H {
		goto l
	}
	Fn4456(m, d)
	a = m.M
	b = -1
a:
	m.G0 = c + 16
	if -1 < b {
		f = b
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o == 19634640 {
		goto m
	}
	S = 19634640
	p = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if p != 0 {
		goto n
	}
	q = o
o:
	if q != S {
		goto p
	}
	t = 1
i:
	if t == 0 {
		goto c
	}
m:
	u = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[11]))
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, uint32(aK+88)))
	if Y == u {
		Z = u
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = aL
q:
	aM = Fn4470(m, Z, aJ)
	a = m.M
	if aM == 0 {
		D = u
		goto j
	}
	aa = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = aN + 88
	h = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	if h == aa {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	af = v + ae<<3
	if uint32(af) < uint32(v) {
		x = 0
		goto r
	}
	w = v
	ag = 0
s:
	ah = *(*int32)(unsafe.Add(a, uint32(w+4)))
	ai = (ah^ah<<16^89869747)*-650169129 ^ ag
	aj = w + 8
	if uint32(aj) <= uint32(af) {
		w = aj
		ag = ai
		goto s
	}
	x = ai
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if (ak+ae)&1 != 0 {
		goto t
	}
	y = x ^ -444359339
u:
	al = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if (ak-al)&1 != 0 {
		goto v
	}
	am = y
w:
	an = 1927868237
	z = am ^ (al*an + an)
	ao = (int32(uint32(z)>>25)^int32(uint32(z)>>11)^z)*69069 + 907133923
	if ao == -1 {
		goto x
	}
	ap = ao
y:
	aq = Fn2663(m, l0, l1, ap, g+12)
	a = m.M
	if aq < 0 {
		goto c
	}
	if aq != 0 {
		goto z
	}
	f = 0
b:
	if f == 0 {
		goto A
	}
	D = 19619644
j:
	m.G0 = g + 16
	return D
c:
	D = 0
	goto j
h:
	L = 0
	N = Fn2663(m, l0, l1, K, c+12)
	a = m.M
	if L <= N {
		goto B
	}
	b = -1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	aG = Fn4454(m, H, 17017394, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		b = -1
		goto a
	}
	j = -1
	J = I + j
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		b = j
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = j
	goto a
B:
	if N == 0 {
		b = L
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = -1
	*(*int32)(unsafe.Add(a, uint32(k+4))) = O
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 19635428
	P = l0 + 12
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aH + O
	n = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		b = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		b = n
		goto a
	}
	Fn2323(m, l)
	a = m.M
	b = n
	goto a
e:
	t = s
	goto i
n:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if V < 1 {
		s = U
		goto e
	}
	r = p + 16
	W = V
C:
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if aI == S {
		goto D
	}
	X = W + -1
	if X == 0 {
		s = U
		goto e
	}
	r = r + 4
	W = X
	goto C
E:
	s = 0
	goto e
p:
	T = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if T != 0 {
		q = T
		goto o
	}
	goto E
D:
	t = 1
	goto i
t:
	y = x
	goto u
v:
	am = y ^ 1827548628
	goto w
x:
	ap = 590923713
	goto y
z:
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = -1
	*(*int32)(unsafe.Add(a, uint32(A+4))) = ar
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 19635428
	as = l0 + 12
	aO = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aO + ar
	C = 1
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < at {
		f = C
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = au
	if au != 0 {
		f = C
		goto b
	}
	Fn2323(m, B)
	a = m.M
	f = C
	goto b
A:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = aw + 88
	i = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = av
	if i == av {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto f
	}
	Fn2323(m, i)
	a = m.M
f:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[39]))
	e = Fn903(m, aQ, l1)
	a = m.M
	if e == aP {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Fn4458(m, aw, aR, e)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto g
	}
	Fn2323(m, e)
	a = m.M
g:
	goto c
	goto c
}
func Fn2766(m *base.Module, l0 int32) int32 {
	a := m.M
	var a7, l, w, ak, d, a8, x, a9, y, ba, al, z, bb, N, e, am int32
	var an, ao, ap, O, aq, ar, as, P, at, au, bc, n, A, bd, Q, be int32
	var bf, bg, B, R, bh, bi, av, bj, c, aw, bk, C, ax, ay, D, bl int32
	var bm, bn, b, az, bo, aA, aB, bp, aC, aD, o, bq, br, aE, bs, bt int32
	var f, S, bu, bv, T, aF, bw, aG, bx, U, by, aH, bz, aI, aJ, p int32
	var bA, bB, aK, bC, bD, g, V, bE, bF, W, aL, E, bG, bH, bI, q int32
	var bJ, aM, aN, F, aO, bK, aP, X, Y, Z, r, bL, bM, aQ, bN, bO int32
	var h, aa, bP, bQ, ab, aR, s, bR, bS, aS, bT, bU, i, ac, bV, bW int32
	var ad, aT, bX, ae, bY, aU, bZ, aV, aW, t, b0, b1, aX, b2, b3, j int32
	var af, b4, b5, ag, aY, G, b6, b7, b8, u, b9, aZ, a0, H, a1, ca int32
	var v, cb, cc, a2, cd, ce, k, ah, cf, cg, ai, a3, ch, I, ci, cj int32
	var a4, ck, cl, cm, J, a5, a6, K, cn, co, aj int32
	var L int64
	_ = cm
	a7 = m.G0
	l = a7 - 16
	m.G0 = l
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ak = w + 12
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if d&3 == 0 {
		e = d
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a8 != 0 {
		goto B
	}
	A = d - d
C:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q = A + bd*5 + 2
	if -1 < Q {
		goto D
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bf, 16884362)
	a = m.M
	b = be
d:
	if b != 0 {
		goto E
	}
	aj = 0
i:
	m.G0 = l + 16
	return aj
E:
	az = *(*int32)(unsafe.Add(a, uint32(ak)))
	if -1 < A {
		aA = A
		goto F
	}
	bo = Fn9540(m, az)
	a = m.M
	aA = bo
F:
	aB = b + 20
	bp = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = 0
	aD = Fn3392(m, b, az, aA, 1, aC, aC)
	a = m.M
	if -1 < aD {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bp
G:
	if aD < 0 {
		goto a
	}
	o = 40
	bq = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bq) < uint32(o) {
		goto H
	}
	br = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < br-aE {
		f = aE
		goto j
	}
H:
	bs = Fn3247(m, b, 1, o)
	a = m.M
	if 0 <= bs {
		goto I
	}
	aF = -1
J:
	if aF < 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bw < 1 {
		goto k
	}
	aG = 0
	bx = *(*int32)(unsafe.Add(a, uint32(w+120)))
	U = *(*int32)(unsafe.Add(a, uint32(bx)))
	if U == aG {
		a4 = aG
		goto l
	}
	by = Fn9540(m, U)
	a = m.M
	aH = b + 20
	bz = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = 0
	aJ = Fn3392(m, b, U, by, 1, aI, aI)
	a = m.M
	if -1 < aJ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bz
K:
	if aJ < 0 {
		goto a
	}
	p = 61
	bA = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bA) < uint32(p) {
		goto L
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aK = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bB-aK {
		g = aK
		goto m
	}
L:
	bC = Fn3247(m, b, 1, p)
	a = m.M
	if 0 <= bC {
		goto M
	}
	aL = -1
N:
	if aL < 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if E != 0 {
		goto O
	}
	bG = Fn3257(m, b, 16979853, 6)
	a = m.M
	F = bG
e:
	if F < 0 {
		goto a
	}
	aO = l0 + 8
	bK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if bK < 2 {
		goto k
	}
	aP = 20
	X = aP
	Y = 1
	Z = l0 + aP
P:
	r = 44
	bL = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bL) < uint32(r) {
		goto Q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bM-aQ {
		h = aQ
		goto n
	}
Q:
	bN = Fn3247(m, b, 1, r)
	a = m.M
	if 0 <= bN {
		goto R
	}
	aR = -1
S:
	if aR < 0 {
		goto a
	}
	s = 32
	bR = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bR) < uint32(s) {
		goto T
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aS = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bS-aS {
		i = aS
		goto o
	}
T:
	bT = Fn3247(m, b, 1, s)
	a = m.M
	if 0 <= bT {
		goto U
	}
	aT = -1
V:
	if aT < 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(w+120)))
	ae = *(*int32)(unsafe.Add(a, uint32(bX+X)))
	if ae == 0 {
		a4 = Y
		goto l
	}
	bY = Fn9540(m, ae)
	a = m.M
	aU = b + 20
	bZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = 0
	aW = Fn3392(m, b, ae, bY, 1, aV, aV)
	a = m.M
	if -1 < aW {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bZ
W:
	if aW < 0 {
		goto a
	}
	t = 61
	b0 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(b0) < uint32(t) {
		goto X
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aX = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < b1-aX {
		j = aX
		goto p
	}
X:
	b2 = Fn3247(m, b, 1, t)
	a = m.M
	if 0 <= b2 {
		goto Y
	}
	aY = -1
Z:
	if aY < 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(Z)))
	if G != 0 {
		goto aa
	}
	b6 = Fn3257(m, b, 16979853, 6)
	a = m.M
	H = b6
f:
	if H < 0 {
		goto a
	}
	a1 = Y + 1
	ca = *(*int32)(unsafe.Add(a, uint32(aO)))
	if a1 < ca {
		X = X + 20
		Y = a1
		Z = Z + 4
		goto P
	}
k:
	v = 41
	cb = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(cb) < uint32(v) {
		goto ab
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b+16)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < cc-a2 {
		k = a2
		goto q
	}
ab:
	cd = Fn3247(m, b, 1, v)
	a = m.M
	if 0 <= cd {
		goto ac
	}
	a3 = -1
ad:
	if a3 < 0 {
		goto a
	}
	ch = Fn3264(m, b)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	ci = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[40])))
	if ci != 0 {
		goto ae
	}
	cj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[40]))) = 1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[41]))) = b
af:
	aj = ch
	goto i
c:
	A = n - d
	goto C
b:
	am = e + -5
	an = e + -4
ag:
	ao = 4
	ap = am + ao
	O = an + ao
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	ar = -2139062144
	if (16843008-aq|aq)&ar == ar {
		am = ap
		an = O
		goto ag
	}
	as = ap
	P = O
ah:
	at = 1
	au = as + at
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bc != 0 {
		as = au
		P = P + at
		goto ah
	}
	n = au
	goto c
B:
	x = d + 1
	if x&3 == 0 {
		e = x
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a9 == 0 {
		n = x
		goto c
	}
	y = d + 2
	if y&3 == 0 {
		e = y
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ba == 0 {
		n = y
		goto c
	}
	al = 3
	z = d + al
	if z&al == 0 {
		e = z
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bb == 0 {
		n = z
		goto c
	}
	N = d + 4
	if N&3 != 0 {
		n = N
		goto c
	}
	e = N
	goto b
D:
	bg = 0
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	R = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[41])))
	if R == bg {
		goto ai
	}
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[41]))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[40]))) = bi + -1
	c = R
aj:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	if Q == aw {
		goto r
	}
	bk = Fn3247(m, c, Q, 127)
	a = m.M
	if -1 < bk {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ay
	if ay != 0 {
		goto g
	}
	Fn2323(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, _consts[16]))
	bl = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[40])))
	if bl != 0 {
		goto ak
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[40]))) = 1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[41]))) = c
	b = 0
	goto d
ai:
	av = Fn2579(m, 36)
	a = m.M
	if av != 0 {
		c = av
		goto aj
	}
	bj = Fn4493(m)
	a = m.M
	b = bj
	goto d
r:
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(bn)
	b = c
	goto d
ak:
	Fn2582(m, c)
	a = m.M
	b = 0
	goto d
a:
	if b == 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		goto h
	}
	Fn2323(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, _consts[16]))
	cn = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[40])))
	if cn != 0 {
		goto al
	}
	co = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[40]))) = 1
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[41]))) = b
am:
	aj = 0
	goto i
j:
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bu + -1 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(S+f<<2))) = o
	T = f
t:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = T + 1
	aF = 0
	goto J
I:
	bt = *(*int32)(unsafe.Add(a, uint32(b+20)))
	f = bt
	goto j
ao:
	*(*uint16)(unsafe.Add(a, uint32(S+f<<1))) = uint16(o)
	T = f
	goto t
an:
	*(*uint8)(unsafe.Add(a, uint32(S+f))) = uint8(o)
	bv = *(*int32)(unsafe.Add(a, uint32(b+20)))
	T = bv
	goto t
l:
	ck = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ck
	cl = *(*int32)(unsafe.Add(a, _consts[14]))
	cm = Fn4454(m, cl, 16823651, l)
	a = m.M
	goto a
m:
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bE + -1 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(V+g<<2))) = p
	W = g
u:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = W + 1
	aL = 0
	goto N
M:
	bD = *(*int32)(unsafe.Add(a, uint32(b+20)))
	g = bD
	goto m
aq:
	*(*uint16)(unsafe.Add(a, uint32(V+g<<1))) = uint16(p)
	W = g
	goto u
ap:
	*(*uint8)(unsafe.Add(a, uint32(V+g))) = uint8(p)
	bF = *(*int32)(unsafe.Add(a, uint32(b+20)))
	W = bF
	goto u
O:
	bH = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if bH == 19610276 {
		bI = Fn1829(m, b, E, 10, 0)
		a = m.M
		F = bI
		goto e
	}
	q = Fn2334(m, E)
	a = m.M
	if q == 0 {
		F = -1
		goto e
	}
	bJ = Fn3254(m, b, q)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN != 0 {
		goto v
	}
	Fn2323(m, q)
	a = m.M
v:
	F = bJ
	goto e
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bP + -1 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aa+h<<2))) = r
	ab = h
w:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ab + 1
	aR = 0
	goto S
R:
	bO = *(*int32)(unsafe.Add(a, uint32(b+20)))
	h = bO
	goto n
as:
	*(*uint16)(unsafe.Add(a, uint32(aa+h<<1))) = uint16(r)
	ab = h
	goto w
ar:
	*(*uint8)(unsafe.Add(a, uint32(aa+h))) = uint8(r)
	bQ = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ab = bQ
	goto w
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bV = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bV + -1 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ac+i<<2))) = s
	ad = i
x:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ad + 1
	aT = 0
	goto V
U:
	bU = *(*int32)(unsafe.Add(a, uint32(b+20)))
	i = bU
	goto o
au:
	*(*uint16)(unsafe.Add(a, uint32(ac+i<<1))) = uint16(s)
	ad = i
	goto x
at:
	*(*uint8)(unsafe.Add(a, uint32(ac+i))) = uint8(s)
	bW = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ad = bW
	goto x
p:
	af = *(*int32)(unsafe.Add(a, uint32(b+4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch b4 + -1 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(af+j<<2))) = t
	ag = j
y:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ag + 1
	aY = 0
	goto Z
Y:
	b3 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	j = b3
	goto p
aw:
	*(*uint16)(unsafe.Add(a, uint32(af+j<<1))) = uint16(t)
	ag = j
	goto y
av:
	*(*uint8)(unsafe.Add(a, uint32(af+j))) = uint8(t)
	b5 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ag = b5
	goto y
aa:
	b7 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if b7 == 19610276 {
		b8 = Fn1829(m, b, G, 10, 0)
		a = m.M
		H = b8
		goto f
	}
	u = Fn2334(m, G)
	a = m.M
	if u == 0 {
		H = -1
		goto f
	}
	b9 = Fn3254(m, b, u)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto z
	}
	Fn2323(m, u)
	a = m.M
z:
	H = b9
	goto f
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch cf + -1 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ah+k<<2))) = v
	ai = k
A:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ai + 1
	a3 = 0
	goto ad
ac:
	ce = *(*int32)(unsafe.Add(a, uint32(b+20)))
	k = ce
	goto q
ay:
	*(*uint16)(unsafe.Add(a, uint32(ah+k<<1))) = uint16(v)
	ai = k
	goto A
ax:
	*(*uint8)(unsafe.Add(a, uint32(ah+k))) = uint8(v)
	cg = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ai = cg
	goto A
ae:
	Fn2582(m, b)
	a = m.M
	goto af
s:
	goto am
al:
	Fn2582(m, b)
	a = m.M
	goto s
}
func Fn2803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, I, q, c, J, K, L, N, O, g, h, P, Q, R, k, S int32
	var T, r, s, d, t, u, l, U, v, n, b, w, e, i, x, o int32
	var j, y, f, V, W, z, A, B, C, D, p, E, X, F, Y, G int32
	_, _ = H, L
	if l1 == 0 {
		return 19731580
	}
	if !(-1 < l1) {
		H = 0
		I = m.G0
		q = 16
		c = I - q
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c))) = 16937735
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
		J = *(*int32)(unsafe.Add(a, _consts[1]))
		K = *(*int32)(unsafe.Add(a, _consts[14]))
		L = Fn4459(m, J, K, 16855515, c)
		a = m.M
		m.G0 = c + q
		return 0
	}
	if 20 < uint32(l1) {
		goto e
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[16]))
	g = O + l1<<3
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	if h == N {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = Q + -1
	Fn2386(m, h)
	a = m.M
	n = h
f:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = -1
	b = n
g:
	w = 0
	e = w
	i = l1 + -1
	x = w
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if o&1 == 0 {
		f = o
		goto c
	}
	j = o & -2
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		f = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
	f = j
c:
	if x&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+e+16))) = f
	V = *(*int32)(unsafe.Add(a, uint32(f+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+84)))
	z = W & 16384
	if i == 0 {
		goto j
	}
	G = int32(uint32(z) >> 14)
k:
	e = e + 4
	i = i + -1
	x = G
	goto h
l:
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	v = Fn1228(m, U)
	a = m.M
	if v != 0 {
		b = v
		goto g
	}
	return 0
b:
	R = 19637168
	if -1 < l1 {
		goto m
	}
	Fn4503(m, 16938269, 2056)
	a = m.M
	l = 0
n:
	if l != 0 {
		n = l
		goto f
	}
	return 0
e:
	if 536870907 < uint32(l1) {
		goto l
	}
	goto b
m:
	k = 0
	S = *(*int32)(unsafe.Add(a, _consts[42]))
	T = *(*int32)(unsafe.Add(a, _consts[43]))
	r = 3
	s = *(*int32)(unsafe.Add(a, _consts[44]))
	d = Fn4589(m, (S+T*l1+r)&-4, (int32(uint32(s)>>14)&1+base.B2i32(s&24 != k))<<(uint(r)%32))
	a = m.M
	if d == k {
		u = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = R
	t = *(*int32)(unsafe.Add(a, _consts[45]))
	if 1073741823 < t {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = t + 1
p:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l1
	u = d
o:
	l = u
	goto n
d:
	return b
a:
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	B = *(*int32)(unsafe.Add(a, uint32(A+3836)))
	C = B + 4
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	p = b + -8
	*(*int32)(unsafe.Add(a, uint32(D))) = p
	E = b + -4
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D | X&3
	F = A + 3824
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	*(*int32)(unsafe.Add(a, uint32(C))) = p
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b+e+16))) = f
	if i == 0 {
		goto a
	}
	G = 1
	goto k
j:
	if z == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn2943(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, e, d, q, b, j, r, H, I, J, K, L, s, c, t, N int32
	var O, P, u, Q, R, S, T, k, f, v, w, x, l, y, n, o int32
	var U, V, z, W, X, p, g, Y, Z, A, B, C, h, i, D, E int32
	var aa, F int32
	_ = K
	G = m.G0
	e = G - 16
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if q != 1170 {
		n = d
		o = q
	} else {
		b = d
		for {
			j = *(*int32)(unsafe.Add(a, uint32(b+8)))
			if j == 0 {
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(b+4)))
				H = int32(*(*uint8)(unsafe.Add(a, uint32(r+86))))
				if H&128 != 0 {
					L = *(*int32)(unsafe.Add(a, uint32(r+16)))
					s = b + L
				} else {
					*(*int32)(unsafe.Add(a, uint32(e))) = b
					I = 0
					J = *(*int32)(unsafe.Add(a, _consts[11]))
					K = Fn4454(m, J, 16972574, e)
					a = m.M
					s = I
				}
				if j < 1 {
				} else {
					c = s
					t = j
					for {
						N = *(*int32)(unsafe.Add(a, uint32(c+4)))
						if N != 16 {
						} else {
							O = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
							if O&1 != 0 {
							} else {
								P = *(*int32)(unsafe.Add(a, uint32(c+8)))
								u = l0 + P
								Q = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
								if Q&16 == 0 {
									k = u
								} else {
									R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
									S = *(*int32)(unsafe.Add(a, uint32(R+20)))
									T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
									k = u + (S*T+3)&-4
								}
								f = *(*int32)(unsafe.Add(a, uint32(k)))
								if f == 0 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(k))) = 0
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
							}
						}
						x = t + -1
						if x != 0 {
							c = c + 20
							t = x
							continue
						}
						break
						break
					}
				}
			}
			l = *(*int32)(unsafe.Add(a, uint32(b+128)))
			y = *(*int32)(unsafe.Add(a, uint32(l+96)))
			if y == 1170 {
				b = l
				continue
			}
			break
			break
		}
		n = l
		o = y
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d+84))))
	if U&16 == 0 {
		z = 144
		W = *(*int32)(unsafe.Add(a, uint32(d+z)))
		X = *(*int32)(unsafe.Add(a, uint32(n+z)))
		if W == X {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			g = *(*int32)(unsafe.Add(a, uint32(p+144)))
			if g != 0 {
				if -1 < g {
					C = g
				} else {
					Y = *(*int32)(unsafe.Add(a, uint32(p+16)))
					Z = *(*int32)(unsafe.Add(a, uint32(p+20)))
					A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
					B = A >> 31
					C = (Y+Z*(A^B-B)+3)&-4 + g
				}
				h = l0 + C
			} else {
				h = 0
			}
			if h == 0 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(h)))
				if i == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(h))) = 0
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
				}
			}
		}
	} else {
		V = int32(*(*uint8)(unsafe.Add(a, uint32(n+84))))
		if V&16 != 0 {
		} else {
			Fn2068(m, l0)
			a = m.M
		}
	}
	if o != 0 {
		aa = m.T0[o].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		F = aa
	} else {
		F = 0
	}
	m.G0 = e + 16
	return F
}
func Fn2944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, f, b, o, c, i, p, H, I, J, K, L, q, e, r, N int32
	var O, s, P, Q, R, S, t, u, v, w, j, x, k, g, y, T int32
	var U, V, z, l, h, W, X, A, B, C, n, D, E, Y, Z, F int32
	var aa, d int32
	_ = K
	G = m.G0
	f = G - 16
	m.G0 = f
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if o != 1171 {
		k = b
		g = o
		goto f
	}
	c = b
g:
	i = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if i == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p+86))))
	if H&128 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	K = Fn4454(m, J, 16972574, f)
	a = m.M
	q = I
i:
	if i < 1 {
		goto c
	}
	e = q
	r = i
j:
	N = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if N != 16 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+8)))
	s = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	if P&16 == 0 {
		t = s
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = s + (R*S+3)&-4
k:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto d
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		d = v
		goto a
	}
d:
	w = r + -1
	if w != 0 {
		e = e + 20
		r = w
		goto j
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(c+128)))
	x = *(*int32)(unsafe.Add(a, uint32(j+92)))
	if x == 1171 {
		c = j
		goto g
	}
	k = j
	g = x
f:
	y = 144
	T = *(*int32)(unsafe.Add(a, uint32(b+y)))
	U = *(*int32)(unsafe.Add(a, uint32(k+y)))
	if T == U {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	if V&16 == 0 {
		goto l
	}
	z = Fn2065(m, l0, l1, l2)
	a = m.M
	if z == 0 {
		goto b
	}
	d = z
a:
	m.G0 = f + 16
	return d
h:
	L = *(*int32)(unsafe.Add(a, uint32(p+16)))
	q = c + L
	goto i
b:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if Y&2 == 0 {
		goto m
	}
	if g == 0 {
		goto n
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k+85))))
	if Z&2 != 0 {
		goto e
	}
n:
	F = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, b, l2)
	a = m.M
	if F != 0 {
		d = F
		goto a
	}
m:
	if g != 0 {
		goto e
	}
	d = 0
	goto a
l:
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(l+144)))
	if h != 0 {
		goto o
	}
	n = 0
p:
	if n == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D == 0 {
		goto b
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		d = E
		goto a
	}
	goto b
o:
	if -1 < h {
		C = h
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(l+16)))
	X = *(*int32)(unsafe.Add(a, uint32(l+20)))
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = A >> 31
	C = (W+X*(A^B-B)+3)&-4 + h
q:
	n = l0 + C
	goto p
e:
	aa = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	d = aa
	goto a
}
func Fn2947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, c, u, l, v, Z, aa, ab, w, n, x, y, ac, z, A int32
	var B, ad, h, i, ae, af, C, d, D, E, F, G, H, o, I, ag int32
	var J, ah, f, ai, aj, ak, K, p, L, N, al, O, P, Q, R, q int32
	var S, j, r, am, an, ao, T, U, ap, g, V, W, X, Y, s, t int32
	var e int32
	k = -1
	b = Fn1785(m, l1)
	a = m.M
	if b == 0 {
		e = k
		goto a
	}
	c = Fn3633(m, 19649256, l1, 0)
	a = m.M
	if c != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		e = k
		goto a
	}
	l = -1
	v = u + l
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v == 0 {
		s = l
		t = b
		goto b
	}
	e = l
a:
	return e
b:
	Fn2323(m, t)
	a = m.M
	e = s
	goto a
g:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if Z&2 == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, _consts[16]))
	ab = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	w = ab + -1
	n = aa + w*28
	x = n + 91548
	if 10 < uint32(w) {
		goto i
	}
	y = n + 97240
j:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	if ac == l0 {
		goto k
	}
	z = y
l:
	A = z + 20
m:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		j = B
		goto c
	}
	ad = 0
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	if i == ad {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48]))) = af + -1
	Fn2386(m, i)
	a = m.M
	d = i
o:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[16]))
	F = *(*int32)(unsafe.Add(a, uint32(E+3836)))
	G = F + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	o = d + -8
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	I = d + -4
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H | ag&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = D
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = D
	J = E + 3824
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	f = d
p:
	if f == 0 {
		goto q
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if ai&2 == 0 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, _consts[16]))
	ak = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	K = ak + -1
	p = aj + K*28
	L = p + 91548
	if 10 < uint32(K) {
		goto s
	}
	N = p + 97240
t:
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	if al == l0 {
		goto u
	}
	O = N
v:
	*(*int32)(unsafe.Add(a, uint32(O+20))) = f
	j = f
c:
	r = *(*int32)(unsafe.Add(a, uint32(j+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if am&32 != 0 {
		goto w
	}
	if r == 19614240 {
		goto x
	}
	an = Fn2866(m, r, 19614240)
	a = m.M
	if an == 0 {
		goto y
	}
x:
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, ao, 16789825)
	a = m.M
	g = -1
d:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		e = g
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		e = g
		goto a
	}
	s = g
	t = b
	goto b
h:
	A = l0 + 180
	goto m
i:
	y = x
	goto j
k:
	z = x
	goto l
r:
	*(*int32)(unsafe.Add(a, uint32(l0+180))) = f
	j = f
	goto c
q:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		e = k
		goto a
	}
	q = -1
	S = R + q
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S == 0 {
		s = q
		t = c
		goto b
	}
	e = q
	goto a
n:
	C = Fn4588(m, 19611248)
	a = m.M
	if C != 0 {
		d = C
		goto o
	}
	Fn1928(m, 19614452)
	a = m.M
	f = 0
	goto p
s:
	N = L
	goto t
u:
	O = L
	goto v
w:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 1
z:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
A:
	ap = Fn1946(m, j, b, c)
	a = m.M
	g = ap
	goto d
y:
	Fn4503(m, 16937485, 2799)
	a = m.M
	g = -1
	goto d
}
func Fn3042(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, U, c, V, q, W, r, s, t, e, u, X, Y, Z, b, j int32
	var v, w, x, y, k, z, aa, A, B, ab, ac, ad, C, D, f, ae int32
	var af, E, ag, F, l, G, ah, d, g, ai, aj, n, H, ak, o, I int32
	var J, h, al, am, an, K, p, L, N, O, P, ao, ap, Q, i, R int32
	var S int32
	var aq, ar, as, at, au int64
	T = 0
	U = m.G0
	c = U - 48
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	q = V + 88
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	r = 4
	s = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	t = *(*int32)(unsafe.Add(a, uint32(s+r)))
	if t != 19638980 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		d = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	d = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	g = Fn2970(m, 19702892, c+36, 2)
	a = m.M
	if g != 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	n = 16
	H = c + n
	ak = m.G0
	o = ak - n
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = H
	Fn4472(m, 16834496, H, 0)
	a = m.M
	m.G0 = o + n
c:
	if t == 19638980 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	h = Fn920(m, 19719924, c+44, -2147483647, 0)
	a = m.M
	if h != 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	an = m.G0
	K = 16
	p = an - K
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	Fn4472(m, 16834374, c, 0)
	a = m.M
	m.G0 = p + K
b:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = ap + 88
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = W
	if i == ao {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	m.G0 = c + 48
	return
h:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if X != 0 {
		goto k
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, Z, 16965505)
	a = m.M
	f = Y
f:
	if f == 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		af = *(*int32)(unsafe.Add(a, uint32(ae+12)))
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
		E = c + 32
		ag = m.G0
		F = 16
		l = ag - F
		m.G0 = l
		*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
		Fn4472(m, 16834374, E, 0)
		a = m.M
		m.G0 = l + F
		goto a
	}
	G = f + 20
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ah | 32
	d = f
	goto e
k:
	b = Fn4588(m, 19616524)
	a = m.M
	if b == 0 {
		f = 0
		goto f
	}
	j = 0
	v = *(*int32)(unsafe.Add(a, _consts[16]))
	w = *(*int32)(unsafe.Add(a, uint32(v+3836)))
	x = w + 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	z = b + -4
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y | aa&3
	A = b + 20
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	B = v + 3824
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = au
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b+56))) = ac
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	ad = Fn2162(m, b, j)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto g
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	f = ad
	goto f
i:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
	goto c
j:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto b
	}
	Fn2323(m, h)
	a = m.M
	goto b
}
func Fn3254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, c, E, F, j, G, H, I, k, l, n int32
	var o, p, q, r, s, t, u, J, v, w, K, L, x, y, z, N int32
	var A, O, P, B, d, Q, R, C, S, D int32
	_ = R
	b = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if b == 0 {
		return 0
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if e&64 != 0 {
		c = 127
		goto d
	}
	f = 2
	g = int32(uint32(e)>>(uint(f)%32)) & 7
	if g == f {
		goto e
	}
	h = 1114111
f:
	if g == 1 {
		goto g
	}
	i = h
h:
	c = i
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(E) < uint32(c) {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b <= F-j {
		B = j
		goto a
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if H != 0 {
		goto b
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+33))) = uint8(I)
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < k {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = l1 + 16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n&64 != 0 {
		s = 127
		goto k
	}
	o = 2
	p = int32(uint32(n)>>(uint(o)%32)) & 7
	if p == o {
		goto l
	}
	q = 1114111
m:
	if p == 1 {
		goto n
	}
	r = q
o:
	s = r
k:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = s
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t&32 == 0 {
		goto p
	}
	if t&64 != 0 {
		goto q
	}
	u = 28
r:
	v = l1 + u
s:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = v
	w = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if K != 0 {
		x = w
		y = w
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	x = int32(uint32(L)>>2) & 7
	y = b
t:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = y
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	z = l0 + 20
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = N + b
	return 0
e:
	h = 65535
	goto f
g:
	i = 255
	goto h
c:
	return D
a:
	d = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = Fn3298(m, Q, B, l1, d, b, d)
	a = m.M
	C = l0 + 20
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = S + b
	D = d
	goto c
b:
	A = -1
	O = Fn3247(m, l0, b, c)
	a = m.M
	if O == A {
		D = A
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	B = P
	goto a
l:
	q = 65535
	goto m
n:
	r = 255
	goto o
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	v = J
	goto s
q:
	u = 20
	goto r
}
func Fn3297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, h, l, n, o, i, d, e, f, g, c, r, s, t, u, b int32
	var v, w, p, q, x, y, j, z, A, B, C int32
	if l0 == 0 {
		return 19697544
	}
	if 128 <= uint32(l1) {
		goto b
	}
	k = 1
	d = 20
	e = k
	f = 0
	g = 64
	c = k
a:
	if -1 < l0 {
		goto c
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, s, 16782917)
	a = m.M
	return r
d:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, C, 16782867)
	a = m.M
	return B
b:
	h = 28
	if !(256 <= uint32(l1)) {
		l = 1
		n = 0
		d = h
		e = l
		f = n
		g = n
		c = l
		goto a
	}
	if !(65536 <= uint32(l1)) {
		o = 0
		d = h
		e = o
		f = 1
		g = o
		c = 2
		goto a
	}
	if 1114112 <= uint32(l1) {
		goto d
	}
	i = 0
	d = h
	e = i
	f = i
	g = i
	c = 4
	goto a
c:
	if !(uint32(l0) < uint32(int32(uint32(d^2147483647)>>(uint(base.I32_ctz(c))%32)))) {
		t = *(*int32)(unsafe.Add(a, _consts[1]))
		u = Fn1228(m, t)
		a = m.M
		return u
	}
	b = Fn2589(m, d+c*(l0+1))
	a = m.M
	if b == 0 {
		v = *(*int32)(unsafe.Add(a, _consts[1]))
		w = Fn1228(m, v)
		a = m.M
		return w
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19646544
	p = *(*int32)(unsafe.Add(a, _consts[49]))
	if 1073741823 < p {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = p + 1
e:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	q = b + 16
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = x&-256 | c<<2 | g | 32
	if !(127 < uint32(l1)) {
		y = 0
		*(*uint8)(unsafe.Add(a, uint32(b+20+l0))) = uint8(y)
		return b
	}
	j = b + 28
	if e != 0 {
		z = 0
		*(*uint8)(unsafe.Add(a, uint32(j+l0))) = uint8(z)
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		return b
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	if f != 0 {
		A = 0
		*(*uint16)(unsafe.Add(a, uint32(j+l0<<1))) = uint16(A)
		return b
	}
	*(*int32)(unsafe.Add(a, uint32(j+l0<<2))) = 0
	return b
}
func Fn3311(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, v, E, ak, d, F, e, w, x, G, al, H, I, y, z, n int32
	var am, J, K, j, g, an, L, f, ao, ap, N, b, O, aq, o, ar int32
	var p, as, P, q, at, A, h, Q, R, S, T, B, U, V, W, C int32
	var X, Y, au, k, Z, D, aa, ab, av, aw, ax, ac, ad, r, s, ae int32
	var af, ag, ay, az, t, u, aA, ah, ai, l, i, aB, aj int32
	_, _, _, _, _, _, _ = ak, al, am, an, az, aA, aB
	c = l0 + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if v != 0 {
		goto h
	}
	E = 1
i:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(E)
	if v != 0 {
		ak = Fn5057(m, c, -1, 1)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, _consts[16]))
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if -1 < F {
		f = F
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+3720)))
	w = e + 5876
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))))
	if x != 0 {
		goto j
	}
	G = 1
k:
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))) = uint8(G)
	if x != 0 {
		al = Fn5057(m, w, -1, 1)
		a = m.M
	}
	H = l0 + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if -1 < I {
		z = I
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51]))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = y
	z = y
l:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))))
	am = base.B2i32(n == 1)
	if n == 1 {
		goto m
	}
	J = n
n:
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))) = uint8(J)
	if n == 1 {
		f = z
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))))
	if K&1 == 0 {
		goto e
	}
	j = K
o:
	if j&2 == 0 {
		goto p
	}
	Fn5157(m, w, 1905, w)
	a = m.M
q:
	f = z
d:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if ao <= f {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	N = *(*int32)(unsafe.Add(a, uint32(ap+f<<2)))
	if N != 0 {
		t = N
		goto c
	}
r:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = 0
	if b&3 == O {
		h = b
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aq != 0 {
		goto s
	}
	Z = b - b
t:
	D = 0
	aa = Fn3308(m, b, Z, 1, D, D)
	a = m.M
	if aa == D {
		t = O
		goto c
	}
	ab = Fn3312(m, d, aa, 1)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if av <= f {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	ag = aw
v:
	*(*int32)(unsafe.Add(a, uint32(ag+f<<2))) = ab
	t = ab
c:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aA = base.B2i32(u == 1)
	if u == 1 {
		goto w
	}
	ah = u
x:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ah)
	if u == 1 {
		goto f
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ai&1 == 0 {
		goto g
	}
	l = ai
y:
	if l&2 == 0 {
		goto z
	}
	Fn5157(m, c, 1905, c)
	a = m.M
f:
	return t
h:
	E = v
	goto i
j:
	G = x
	goto k
m:
	J = 0
	goto n
e:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto e
p:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))))
	an = base.B2i32(g == j&255)
	if g == j&255 {
		goto B
	}
	L = g
C:
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))) = uint8(L)
	if g == j&255 {
		goto q
	}
	if g&1 != 0 {
		j = g
		goto o
	}
	goto A
B:
	L = 0
	goto C
b:
	Z = k - b
	goto t
a:
	Q = h + -5
	R = h + -4
D:
	S = 4
	T = Q + S
	B = R + S
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	V = -2139062144
	if (16843008-U|U)&V == V {
		Q = T
		R = B
		goto D
	}
	W = T
	C = B
E:
	X = 1
	Y = W + X
	au = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if au != 0 {
		W = Y
		C = C + X
		goto E
	}
	k = Y
	goto b
s:
	o = b + 1
	if o&3 == 0 {
		h = o
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ar == 0 {
		k = o
		goto b
	}
	p = b + 2
	if p&3 == 0 {
		h = p
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if as == 0 {
		k = p
		goto b
	}
	P = 3
	q = b + P
	if q&P == 0 {
		h = q
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if at == 0 {
		k = q
		goto b
	}
	A = b + 4
	if A&3 != 0 {
		k = A
		goto b
	}
	h = A
	goto a
F:
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	az = Fn1228(m, ay)
	a = m.M
	t = 0
	goto c
u:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	ac = f << 1
	ad = 16
	if ad < ac {
		goto G
	}
	r = ad
H:
	s = Fn2581(m, ax, r<<2)
	a = m.M
	if s == 0 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	af = (r - ae) << 2
	if af == 0 {
		goto I
	}
	base.MemoryFill(m, s+ae<<2, int32(0), af)
I:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))) = s
	ag = s
	goto v
G:
	r = ac
	goto H
w:
	ah = 0
	goto x
g:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	goto g
z:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aB = base.B2i32(i == l&255)
	if i == l&255 {
		goto K
	}
	aj = i
L:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aj)
	if i == l&255 {
		goto f
	}
	if i&1 != 0 {
		l = i
		goto y
	}
	goto J
K:
	aj = 0
	goto L
}
func Fn3351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, o, e, G, H, I, J, K, f, p, q, h, g, i, r, s int32
	var t, L, b, N, O, P, Q, j, R, S, u, v, T, k, w, x int32
	var y, l, z, U, A, B, C, d, D, E, n, c int32
	_ = S
	F = m.G0
	o = 16
	e = F - o
	m.G0 = e
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&o != 0 {
		goto e
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	f = Fn3310(m, 16861263)
	a = m.M
	if f == I {
		goto b
	}
	Fn4458(m, K, J, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	c = 0
a:
	m.G0 = e + 16
	return c
e:
	if l1 != 0 {
		goto f
	}
	h = 16980459
g:
	g = Fn4105(m, h)
	a = m.M
	if g != 0 {
		goto h
	}
	b = 0
i:
	if b == 0 {
		c = 0
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&16 != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	j = 0
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	S = Fn4454(m, R, 16818839, e)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		c = j
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v == 0 {
		n = j
		goto c
	}
	c = j
	goto a
f:
	h = l1
	goto g
h:
	i = *(*int32)(unsafe.Add(a, uint32(g+20)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
k:
	L = Fn4119(m, l0, i, h, l2)
	a = m.M
	b = L
	goto i
c:
	Fn2323(m, b)
	a = m.M
	c = n
	goto a
j:
	T = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch T {
	case 0:
		goto l
	case 1:
	default:
		c = b
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if l&28 == 4 {
		goto m
	}
	c = b
	goto a
l:
	k = 19697544
	if b == k {
		c = k
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = k
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = 19697544
	if x == 0 {
		n = y
		goto c
	}
	c = y
	goto a
m:
	if l&32 == 0 {
		goto n
	}
	if l&64 != 0 {
		goto o
	}
	z = 28
p:
	A = b + z
q:
	B = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	C = B & 255
	if B < 0 {
		goto r
	}
	d = C*24 + 19724404
s:
	if b == d {
		c = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		c = d
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		c = d
		goto a
	}
	n = d
	goto c
n:
	U = *(*int32)(unsafe.Add(a, uint32(b+28)))
	A = U
	goto q
o:
	z = 20
	goto p
r:
	d = C<<5 + 19723380
	goto s
}
func Fn3505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var r, s, e, c, f, t, j, g, u, v, w, x, y, z, h, A int32
	var k, B, l, C, D, E, F, G, H, I, i, a, n, V, J, W int32
	var K, L, d, X, Y, N, O, Z, P, Q, R, S, T, o, p, q int32
	var U int32
	r = 0
	s = -2
	e = l1 - l3
	c = l3 + -1
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l2+c))))
	t = f & 255
	j = l3 + s
	g = r
	u = r
	v = c
c:
	w = l2 + g
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if x == t {
		goto d
	}
	y = v
e:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(w+1))))
	if z == t {
		goto f
	}
	h = y
g:
	A = 1
	k = int32(int64(A<<(uint(z)%32)) | int64(int32(int64(A<<(uint(x)%32))|int64(u))))
	B = j + -2
	l = g + 2
	if c&s != l {
		j = B
		g = l
		u = k
		v = h
		goto c
	}
	if c&1 == 0 {
		E = k
		F = h
		goto h
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l2+l))))
	if C == f&255 {
		goto i
	}
	D = h
j:
	E = int32(int64(int32(1)<<(uint(C)%32)) | int64(k))
	F = D
h:
	if 0 <= e {
		goto k
	}
	return -1
d:
	y = j
	goto e
f:
	h = c + (g ^ -2)
	goto g
i:
	D = B
	goto j
k:
	G = int32(int64(E) | int64(int32(1)<<(uint(f)%32)))
	H = l3 + -1
	I = 0
	i = I
	a = I
l:
	n = l0 + c + a
	V = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if V == f&255 {
		goto m
	}
	if e <= a {
		p = i
		q = a
		goto b
	}
	J = 1
	W = int32(*(*uint8)(unsafe.Add(b, uint32(n+J))))
	if int32(uint32(G)>>(uint(W)%32))&J != 0 {
		goto n
	}
	K = l3
o:
	p = i
	q = K + a
b:
	U = q + 1
	if U <= e {
		i = p
		a = U
		goto l
	}
	return -1
m:
	L = l0 + a
	d = 0
p:
	X = int32(*(*uint8)(unsafe.Add(b, uint32(L+d))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l2+d))))
	if X == Y {
		goto q
	}
	if H == d {
		o = a
		goto a
	}
	N = i + d + 1
	if N <= int32(uint32(l3)>>2) {
		goto r
	}
	if 2000 < e-a {
		goto s
	}
r:
	if e <= a {
		goto t
	}
	O = 1
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(n+O))))
	if int32(uint32(G)>>(uint(Z)%32))&O == 0 {
		P = l3
		goto u
	}
t:
	P = F
u:
	p = N
	q = P + a
	goto b
n:
	K = 0
	goto o
a:
	return o
s:
	R = -1
	S = Fn3504(m, L, l1-a, l2, l3)
	b = m.M
	if S == R {
		goto v
	}
	T = S + a
w:
	o = T
	goto a
q:
	Q = d + 1
	if H != Q {
		d = Q
		goto p
	}
	o = a
	goto a
v:
	T = R
	goto w
}
func Fn3587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, q, r, g, ak, al, D, am, E, s, F, h, an, ao, G, ap int32
	var H, t, I, i, aq, ar, J, as, K, b, at, au, L, av, e, j int32
	var k, aw, ax, N, ay, O, u, v, l, az, aA, P, aB, Q, w, x int32
	var n, aC, aD, R, aE, S, c, o, T, aF, aG, U, aH, d, aI, aJ int32
	var V, W, y, aK, f, X, Y, Z, p, aa, ab, ac, ad, z, ae, af int32
	var A, B, ag, aL, ah, ai, aj int32
	var aM, aN int64
	if l4 != 931 {
		goto f
	}
	C = -1
	q = l3 + C
	switch l0 + C {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if q < 0 {
		goto a
	}
	t = l3<<2 + l1 + -4
	I = l3
i:
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1114111 < uint32(i) {
		J = 0
		goto j
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&67108862)+uint32(_consts[54]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<8|i&127<<1)+uint32(_consts[55]))))
	J = ar
j:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(J<<4)+uint32(_consts[56]))))
	if int32(uint32(as)>>12)&1 == 0 {
		b = i
		goto d
	}
	K = I + -1
	if K < 1 {
		goto a
	}
	t = t + -4
	I = K
	goto i
f:
	if 1114111 < uint32(l4) {
		V = 0
		goto k
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l4)>>6)&67108862)+uint32(_consts[54]))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<8|l4&127<<1)+uint32(_consts[55]))))
	V = aJ
k:
	W = V << 4
	y = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[57])))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[58]))))
	if aK&64 == 0 {
		goto l
	}
	f = y >> 24
	if f < 1 {
		goto e
	}
	X = f & 3
	Y = y & 65535 << 2
	if uint32(f) < 4 {
		ae = 0
		goto m
	}
	Z = 0
	p = Z
	aa = Z
n:
	ab = l5 + p
	ac = Y + 17119552 + p
	aM = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = aM
	ad = 8
	aN = *(*int64)(unsafe.Add(a, uint32(ac+ad)))
	*(*int64)(unsafe.Add(a, uint32(ab+ad))) = aN
	z = aa + 4
	if f&2147483644 != z {
		p = p + 16
		aa = z
		goto n
	}
	if X == 0 {
		goto e
	}
	ae = z
m:
	af = ae << 2
	A = af + Y + 17119552
	B = l5 + af
	ag = X
o:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	ah = 4
	ai = ag + -1
	if ai != 0 {
		A = A + ah
		B = B + ah
		ag = ai
		goto o
	}
e:
	aj = f
p:
	return aj
b:
	*(*int32)(unsafe.Add(a, uint32(l5))) = d
	return 1
a:
	d = 963
	goto b
d:
	if 1114111 < uint32(b) {
		L = 0
		goto q
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[54]))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at<<8|b&127<<1)+uint32(_consts[55]))))
	L = au
q:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(L<<4)+uint32(_consts[56]))))
	if int32(uint32(av)>>13)&1 == 0 {
		goto a
	}
	e = l3 + 1
	if l2 <= e {
		c = b
		o = e
		goto c
	}
	switch l0 + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	w = l3<<2 + l1 + 4
	x = e
t:
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1114111 < uint32(n) {
		R = 0
		goto u
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>6)&67108862)+uint32(_consts[54]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<8|n&127<<1)+uint32(_consts[55]))))
	R = aD
u:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(R<<4)+uint32(_consts[56]))))
	if int32(uint32(aE)>>12)&1 == 0 {
		c = n
		o = x
		goto c
	}
	S = x + 1
	if l2 == S {
		d = 962
		goto b
	}
	w = w + 4
	x = S
	goto t
v:
	s = l3<<1 + l1 + -2
	F = l3
w:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if 1114111 < uint32(h) {
		G = 0
		goto x
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&67108862)+uint32(_consts[54]))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an<<8|h&127<<1)+uint32(_consts[55]))))
	G = ao
x:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(G<<4)+uint32(_consts[56]))))
	if int32(uint32(ap)>>12)&1 == 0 {
		b = h
		goto d
	}
	H = F + -1
	if H < 1 {
		goto a
	}
	s = s + -2
	F = H
	goto w
y:
	r = l3
z:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+r))))
	if 1114111 < uint32(g) {
		D = 0
		goto A
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&67108862)+uint32(_consts[54]))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<8|g&127<<1)+uint32(_consts[55]))))
	D = al
A:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[56]))))
	if int32(uint32(am)>>12)&1 == 0 {
		b = g
		goto d
	}
	E = r + -1
	if E < 1 {
		goto a
	}
	r = E
	goto z
g:
	if q < 0 {
		goto a
	}
	goto y
h:
	if q < 0 {
		goto a
	}
	goto v
c:
	T = 962
	if o == l2 {
		d = T
		goto b
	}
	if 1114111 < uint32(c) {
		U = 0
		goto B
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[54]))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<8|c&127<<1)+uint32(_consts[55]))))
	U = aG
B:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(U<<4)+uint32(_consts[56]))))
	if int32(uint32(aH)>>13)&1 == 0 {
		d = T
		goto b
	}
	goto a
s:
	u = l3<<1 + l1 + 2
	v = e
C:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if 1114111 < uint32(l) {
		P = 0
		goto D
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&67108862)+uint32(_consts[54]))))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az<<8|l&127<<1)+uint32(_consts[55]))))
	P = aA
D:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(P<<4)+uint32(_consts[56]))))
	if int32(uint32(aB)>>12)&1 == 0 {
		c = l
		o = v
		goto c
	}
	Q = v + 1
	if l2 != Q {
		u = u + 2
		v = Q
		goto C
	}
	d = 962
	goto b
r:
	j = e
E:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	if 1114111 < uint32(k) {
		N = 0
		goto F
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&67108862)+uint32(_consts[54]))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<8|k&127<<1)+uint32(_consts[55]))))
	N = ax
F:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(N<<4)+uint32(_consts[56]))))
	if int32(uint32(ay)>>12)&1 == 0 {
		c = k
		o = j
		goto c
	}
	O = j + 1
	if l2 != O {
		j = O
		goto E
	}
	d = 962
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l5))) = y + l4
	aj = 1
	goto p
}
func Fn3626(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, c, b, k, e, n, I, o, J, p, l, q, r, K, L, s int32
	var N, f, t, O, P, i, u, v, w, x, y, Q, g, z, R, S int32
	var j, A, B, C, D, E, T, h, F, U, V, G, d int32
	H = m.G0
	c = H - 48
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 19619644 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k < 1 {
		goto b
	}
	if 1073741823 < uint32(k) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
g:
	e = Fn2867(m, b, 19702160)
	a = m.M
	if e != 0 {
		goto h
	}
	n = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if o == n {
		p = n
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = J
i:
	if p == 0 {
		goto c
	}
	l = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		d = l
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		d = l
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = l
a:
	m.G0 = c + 48
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	T = m.G0
	h = T - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	F = h + 12
	Fn3245(m, F)
	a = m.M
	U = Fn3325(m, F, 16979398, c)
	a = m.M
	if -1 < U {
		goto j
	}
	Fn3249(m, h+12)
	a = m.M
	G = 0
k:
	m.G0 = h + 48
	d = G
	goto a
d:
	Fn2323(m, e)
	a = m.M
	d = E
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	y = c + 32
	Q = m.G0
	g = Q - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	z = g + 12
	Fn3245(m, z)
	a = m.M
	R = Fn3325(m, z, 16979950, y)
	a = m.M
	if -1 < R {
		goto m
	}
	Fn3249(m, g+12)
	a = m.M
	j = 0
n:
	m.G0 = g + 48
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		d = j
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		d = j
		goto a
	}
	E = j
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	s = c + 16
	N = m.G0
	f = N - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	t = f + 12
	Fn3245(m, t)
	a = m.M
	O = Fn3325(m, t, 16978923, s)
	a = m.M
	if -1 < O {
		goto o
	}
	Fn3249(m, f+12)
	a = m.M
	i = 0
p:
	m.G0 = f + 48
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto f
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	if e == 0 {
		d = i
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		d = i
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x == 0 {
		E = i
		goto d
	}
	d = i
	goto a
h:
	K = *(*int32)(unsafe.Add(a, uint32(e+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if L&16 != 0 {
		goto l
	}
	goto c
o:
	P = Fn3264(m, f+12)
	a = m.M
	i = P
	goto p
m:
	S = Fn3264(m, g+12)
	a = m.M
	j = S
	goto n
j:
	V = Fn3264(m, h+12)
	a = m.M
	G = V
	goto k
}
func Fn3630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, x, i, j, y, z, A, k, B, V, C, l, n, D, o int32
	var E, p, q, F, G, H, r, I, W, J, s, t, K, L, e, u int32
	var b, c, f, N, v, O, P, Q, w, R, S, T, U, d int32
	g = 19620436
	if uint32(l2+-4) < 4294967294 {
		d = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h == 19649256 {
		goto c
	}
	x = 19649256
	i = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if i != 0 {
		goto l
	}
	j = h
m:
	if j != x {
		goto n
	}
	n = 1
g:
	if n != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if D == 19649712 {
		goto c
	}
	if D != 19649924 {
		d = g
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o == 19649256 {
		goto d
	}
	E = 19649256
	p = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if p != 0 {
		goto o
	}
	q = o
p:
	if q != E {
		goto q
	}
	t = 1
h:
	if t != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if K == 19649712 {
		goto d
	}
	if K != 19649924 {
		d = g
		goto a
	}
d:
	L = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 19619644 {
		b = L
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u < 1 {
		b = L
		goto i
	}
	if 1073741823 < uint32(u) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
r:
	b = e
i:
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if c == 19619644 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f < 1 {
		goto j
	}
	if 1073741823 < uint32(f) {
		v = f
		goto s
	}
	N = f + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	v = N
s:
	if b != 0 {
		goto t
	}
	if 1073741823 < uint32(v) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + -1
b:
	if base.B2i32(l0 == l1)^base.B2i32(l2 == 3) != 0 {
		goto u
	}
	Q = 19571624
v:
	return Q
a:
	return d
e:
	n = l
	goto g
l:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if A < 1 {
		l = z
		goto e
	}
	k = i + 16
	B = A
w:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if V == x {
		goto x
	}
	C = B + -1
	if C == 0 {
		l = z
		goto e
	}
	k = k + 4
	B = C
	goto w
y:
	l = 0
	goto e
n:
	y = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if y != 0 {
		j = y
		goto m
	}
	goto y
x:
	n = 1
	goto g
f:
	t = s
	goto h
o:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if H < 1 {
		s = G
		goto f
	}
	r = p + 16
	I = H
z:
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if W == E {
		goto A
	}
	J = I + -1
	if J == 0 {
		s = G
		goto f
	}
	r = r + 4
	I = J
	goto z
B:
	s = 0
	goto f
q:
	F = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if F != 0 {
		q = F
		goto p
	}
	goto B
A:
	t = 1
	goto h
t:
	w = Fn2341(m, b, c, l2)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		d = w
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		d = w
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = w
	goto a
j:
	if b == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
	goto b
u:
	Q = 19571608
	goto v
}
func Fn3945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, N, f, O, P, i, Q, R, S, T, U, V, r, s, t, u int32
	var W, X, Y, n, Z, aa, d, ab, ac, j, k, ad, ae, v, w, o int32
	var g, x, y, z, A, B, p, C, af, D, ag, b, l, E, ah, F int32
	var G, H, I, ai, h, J, K, q, L, aj, c int32
	e = 0
	N = m.G0
	f = N - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	if l2 == e {
		goto g
	}
	O = 19731580
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	P = m.G0
	i = P - 16
	m.G0 = i
	Q = *(*int32)(unsafe.Add(a, _consts[59]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&4 == 0 {
		goto c
	}
	if l2 == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+84)))
	if T&536870912 == 0 {
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	U = *(*int32)(unsafe.Add(a, _consts[60]))
	V = Fn4610(m, 19731596, U, l2, 0, 16850321, 19652200, i+12)
	a = m.M
	r = V
i:
	m.G0 = i + 16
	s = *(*int32)(unsafe.Add(a, _consts[61]))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, _consts[61])) = t
	if t != 0 {
		goto d
	}
	Fn2323(m, O)
	a = m.M
d:
	if r == 0 {
		c = e
		goto a
	}
g:
	u = 4
	W = *(*int32)(unsafe.Add(a, uint32(l1+u)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&u != 0 {
		goto j
	}
	Fn4503(m, 16937735, 96)
	a = m.M
	n = -1
k:
	if 1 < n {
		goto l
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aa, 16986635)
	a = m.M
	c = Z
a:
	m.G0 = f + 16
	return c
c:
	Fn4503(m, 16938006, 1435)
	a = m.M
	r = 0
	goto i
l:
	d = n + -1
	if d != 0 {
		goto m
	}
	b = 19731580
b:
	if b == 0 {
		c = e
		goto a
	}
	l = 16
	E = d
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l1+l+4)))
	F = Fn591(m, ah)
	a = m.M
	if F != 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		c = e
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		c = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = e
	goto a
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	n = Y
	goto k
m:
	if !(-1 < d) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto b
	}
	if 20 < uint32(d) {
		goto p
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[16]))
	j = ac + d<<3
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	if k == ab {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18]))) = ae + -1
	Fn2386(m, k)
	a = m.M
	o = k
q:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	g = o
r:
	x = d << 2
	if x == 0 {
		goto s
	}
	base.MemoryFill(m, g+16, int32(0), x)
s:
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	z = *(*int32)(unsafe.Add(a, uint32(y+3836)))
	A = z + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	p = g + -8
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	C = g + -4
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B | af&3
	D = y + 3824
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	b = g
	goto b
f:
	b = 0
	goto b
t:
	w = Fn4493(m)
	a = m.M
	if w != 0 {
		g = w
		goto r
	}
	goto f
e:
	v = Fn4590(m, 19637168, d)
	a = m.M
	if v != 0 {
		o = v
		goto q
	}
	goto f
p:
	if 536870907 < uint32(d) {
		goto t
	}
	goto e
u:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	h = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if h != 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J <= 1073741823 {
		goto w
	}
	c = 0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b+l))) = F
	I = E + -1
	if I != 0 {
		l = l + 4
		E = I
		goto n
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = b
	q = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
x:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = q
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = aj
	c = h
	goto a
w:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = 0
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = 0
	goto a
}
func Fn3954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, d, A, ad, g, f, ae, af, j, k, ag, ah, B, C, q, h int32
	var D, E, F, G, H, r, I, ai, J, aj, e, s, K, L, N, i int32
	var O, ak, t, P, Q, R, al, u, S, T, v, U, am, V, w, W int32
	var X, an, Y, Z, aa, x, ao, b, l, ap, aq, ar, n, ab, y, as int32
	var c, o, at, au, av, p, z int32
	ac = m.G0
	d = ac - 32
	m.G0 = d
	A = 8
	ad = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	g = *(*int32)(unsafe.Add(a, uint32(ad+A)))
	f = g + 1
	if f != 0 {
		goto h
	}
	e = 19731580
a:
	if e != 0 {
		goto i
	}
	z = 0
d:
	m.G0 = d + 32
	return z
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
j:
	L = e + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = s
	if g < 1 {
		goto e
	}
	if g == 1 {
		U = 0
		goto k
	}
	N = l0 + 8
	i = 16
	O = 0
l:
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	t = *(*int32)(unsafe.Add(a, uint32(ak+i)))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
m:
	Q = e + i
	R = 4
	*(*int32)(unsafe.Add(a, uint32(Q+R))) = t
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	u = *(*int32)(unsafe.Add(a, uint32(al+i+R)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
n:
	T = 8
	*(*int32)(unsafe.Add(a, uint32(Q+T))) = u
	v = O + 2
	if g&2147483646 != v {
		i = i + T
		O = v
		goto l
	}
	if g&1 == 0 {
		goto e
	}
	U = v
k:
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	V = U << 2
	w = *(*int32)(unsafe.Add(a, uint32(am+V+16)))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < W {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = W + 1
o:
	*(*int32)(unsafe.Add(a, uint32(L+V+4))) = w
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	an = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if an == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19571608
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	Y = 16963341
	Z = 16
	aa = d + Z
	x = 0
	ao = m.G0
	b = ao - Z
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	l = Fn5126(m, Y, x)
	a = m.M
	if l < x {
		n = x
		goto b
	}
	if l != 0 {
		goto q
	}
	n = 19619644
b:
	m.G0 = b + 16
	z = n
	goto d
h:
	if !(-1 < f) {
		Fn4503(m, 16937735, 40)
		a = m.M
		e = 0
		goto a
	}
	if 20 < uint32(f) {
		goto r
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[16]))
	j = af + f<<3
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	if k == ae {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18]))) = ah + -1
	Fn2386(m, k)
	a = m.M
	q = k
s:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = -1
	h = q
t:
	D = f << 2
	if D == 0 {
		goto u
	}
	base.MemoryFill(m, h+16, int32(0), D)
u:
	E = *(*int32)(unsafe.Add(a, _consts[16]))
	F = *(*int32)(unsafe.Add(a, uint32(E+3836)))
	G = F + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	r = h + -8
	*(*int32)(unsafe.Add(a, uint32(H))) = r
	I = h + -4
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H | ai&3
	J = E + 3824
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = r
	e = h
	goto a
g:
	e = 0
	goto a
v:
	C = Fn4493(m)
	a = m.M
	if C != 0 {
		h = C
		goto t
	}
	goto g
f:
	B = Fn4590(m, 19637168, f)
	a = m.M
	if B != 0 {
		q = B
		goto s
	}
	goto g
r:
	if 536870907 < uint32(f) {
		goto v
	}
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	ab = 16964219
	y = 0
	as = m.G0
	c = as - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	o = Fn5126(m, ab, y)
	a = m.M
	if o < y {
		p = y
		goto c
	}
	if o != 0 {
		goto w
	}
	p = 19619644
c:
	m.G0 = c + 16
	z = p
	goto d
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	if l == 1 {
		aq = Fn5127(m, b+8, b+4)
		a = m.M
		n = aq
		goto b
	}
	ar = Fn5128(m, b+8, b+4, 0, l)
	a = m.M
	n = ar
	goto b
w:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	if o == 1 {
		au = Fn5127(m, c+8, c+4)
		a = m.M
		p = au
		goto c
	}
	av = Fn5128(m, c+8, c+4, 0, o)
	a = m.M
	p = av
	goto c
}
func Fn3995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, c, e, n, o, C, D, p, d, f, q, E, F, G, H, I int32
	var r, J, K, L, N, O, s, P, t, Q, R, u, g, h, v, w int32
	var x, i, y, S, z, j, k, A, T, U, V, W, X, Y, Z, aa int32
	var l, ab, ac, ad, b int32
	_, _ = aa, ad
	B = m.G0
	c = B - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = *(*int32)(unsafe.Add(a, uint32(e+84)))
	if n&134217728 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if o != 1 {
		l = o
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	D = Fn1784(m, C)
	a = m.M
	b = D
a:
	m.G0 = c + 32
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	ad = Fn4454(m, ac, 16921089, c)
	a = m.M
	b = ab
	goto a
e:
	if n&268435456 == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if p != 1 {
		l = p
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	f = d & 32
	switch int32(uint32(d)>>2)&7 + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if f == 0 {
		goto i
	}
	if d&64 != 0 {
		goto j
	}
	s = 28
k:
	t = l1 + s
l:
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	R = Fn1784(m, Q)
	a = m.M
	b = R
	goto a
f:
	if e == 19573120 {
		goto m
	}
	u = 19573120
	g = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if g != 0 {
		goto n
	}
	h = e
o:
	if h != u {
		goto p
	}
	k = 1
d:
	if k == 0 {
		goto q
	}
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if A != 1 {
		l = A
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	V = Fn1784(m, U)
	a = m.M
	b = V
	goto a
h:
	if f == 0 {
		goto r
	}
	if d&64 != 0 {
		goto s
	}
	r = 28
t:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1+r))))
	K = Fn1784(m, J)
	a = m.M
	b = K
	goto a
g:
	if f == 0 {
		goto u
	}
	if d&64 != 0 {
		goto v
	}
	q = 28
w:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1+q))))
	F = Fn1784(m, E)
	a = m.M
	b = F
	goto a
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	I = Fn1784(m, H)
	a = m.M
	b = I
	goto a
v:
	q = 20
	goto w
r:
	L = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	O = Fn1784(m, N)
	a = m.M
	b = O
	goto a
s:
	r = 20
	goto t
i:
	P = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	t = P
	goto l
j:
	s = 20
	goto k
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	aa = Fn4454(m, Z, 16920941, c+16)
	a = m.M
	b = Y
	goto a
c:
	k = j
	goto d
n:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if x < 1 {
		j = w
		goto c
	}
	i = g + 16
	y = x
x:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S == u {
		goto y
	}
	z = y + -1
	if z == 0 {
		j = w
		goto c
	}
	i = i + 4
	y = z
	goto x
z:
	j = 0
	goto c
p:
	v = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if v != 0 {
		h = v
		goto o
	}
	goto z
y:
	k = 1
	goto d
}
func Fn4145(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g, h, i, j, k, l, n int32
	switch l0 {
	case 0, 8, 9, 11, 17, 18, 25, 26, 27, 28, 29, 34, 35, 36, 58, 59, 60, 61, 62, 63, 66, 67, 74, 75, 76, 96, 99, 100, 101, 102, 103, 109, 110, 111, 113, 114, 115, 128, 136, 144, 145, 146, 152, 154, 156, 164, 165, 181, 182, 185, 193, 200, 201, 205, 206, 207, 208, 209, 234, 237, 238, 239, 240, 241, 242, 243, 244, 247, 252, 253, 254, 255, 256, 257, 260, 262, 266:
		n = 0
		goto a
	case 1, 2, 3, 4, 10, 12, 13, 14, 19, 20, 21, 31, 32, 33, 37, 38, 39, 40, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 69, 72, 73, 80, 81, 82, 83, 84, 85, 87, 89, 90, 92, 93, 98, 107, 112, 119, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 142, 143, 147, 148, 149, 150, 151, 153, 155, 157, 158, 159, 160, 161, 162, 163, 166, 167, 168, 169, 170, 171, 172, 173, 191, 192, 198, 210, 211, 212, 213, 214, 215, 235, 245, 246, 249, 250, 251, 258, 259, 261, 264, 265:
		goto b
	case 5, 6, 15, 16, 23, 24, 30, 70, 71, 86, 88, 94, 174, 179, 180, 187, 188, 189, 199, 203, 218, 233, 263:
		goto c
	case 7, 22, 68, 105, 175, 176, 177, 178, 202, 204, 236:
		goto d
	case 41:
		goto e
	case 57:
		goto f
	case 64:
		goto g
	case 65, 77, 78, 97, 104, 106, 108, 116, 118, 216, 217:
		goto h
	case 79:
		goto i
	case 91:
		goto j
	case 95:
		goto k
	case 117:
		goto l
	default:
	case 183:
		goto m
	case 184:
		goto n
	case 186:
		goto o
	case 190:
		goto p
	case 194:
		goto q
	case 195:
		goto r
	case 196:
		goto s
	case 197:
		goto t
	case 248:
		goto u
	}
	n = -1
a:
	return n
e:
	return 6
l:
	return l1&255 + l1>>8 + 1
k:
	l = 1
	return l1&l + l
t:
	k = 1
	return l1&k + k
s:
	j = 1
	return l1&j + j
j:
	i = 1
	return l1&i + i
r:
	h = 1
	return l1&h + h
q:
	g = 1
	return l1&g + g
p:
	f = 1
	return l1&f + f
o:
	e = 1
	return l1&e + e
n:
	d = 1
	return l1&d + d
m:
	c = 1
	return l1&c + c
i:
	b = 1
	return l1&b + b
u:
	a = 1
	return l1&a + a
h:
	return l1
g:
	return l1 + 3
f:
	return l1 + 1
d:
	return 3
c:
	return 2
b:
	return 1
}
func Fn4211(m *base.Module, l0 int32) int32 {
	a := m.M
	var a0, b, a1, a2, ac, a3, p, a4, c, F, l, a5, n, a6, q, a7 int32
	var a8, r, ad, a9, ae, f, af, G, ba, bb, ag, bc, H, ah, ai, I int32
	var aj, bd, g, ak, o, be, al, bf, am, t, an, ao, bg, ap, u, aq int32
	var ar, bh, J, as, K, bi, s, bj, bk, bl, at, au, L, bm, N, bn int32
	var v, av, bo, aw, h, ax, O, bp, bq, ay, br, az, aA, w, P, bs int32
	var Q, bt, x, aB, bu, aC, i, aD, R, bv, bw, aE, bx, aF, aG, y int32
	var S, by, z, bz, d, aH, A, aI, bA, aJ, bB, T, aK, aL, U, aM int32
	var bC, bD, aN, bE, V, bF, B, W, aO, bG, j, aP, X, bH, bI, aQ int32
	var bJ, aR, aS, C, Y, bK, Z, bL, D, aT, bM, aU, k, aV, aa, bN int32
	var bO, aW, bP, aX, aY, E, ab, aZ, e int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co int64
	_, _, _ = a8, bn, bF
	a0 = m.G0
	b = a0 - 128
	m.G0 = b
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	ac = a2 + 20
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	p = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = p
	if p == -1 {
		e = -1
	} else {
		a4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		c = *(*int32)(unsafe.Add(a, uint32(a4+28)))
		F = 1
		for {
			l = b + 84
			a5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
			n = a5 + (F+-1)*44
			bQ = *(*int64)(unsafe.Add(a, uint32(n)))
			*(*int64)(unsafe.Add(a, uint32(l))) = bQ
			bR = *(*int64)(unsafe.Add(a, uint32(n)+8))
			*(*int64)(unsafe.Add(a, uint32(l)+8)) = bR
			bS = *(*int64)(unsafe.Add(a, uint32(n)+16))
			*(*int64)(unsafe.Add(a, uint32(l)+16)) = bS
			bT = *(*int64)(unsafe.Add(a, uint32(n)+24))
			*(*int64)(unsafe.Add(a, uint32(l)+24)) = bT
			bU = *(*int64)(unsafe.Add(a, uint32(n)+32))
			*(*int64)(unsafe.Add(a, uint32(l)+32)) = bU
			a6 = *(*int32)(unsafe.Add(a, uint32(n)+40))
			*(*int32)(unsafe.Add(a, uint32(l)+40)) = a6
			q = F + 1
			a7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
			if a7 != 32 {
				F = q
				continue
			}
			break
			break
		}
		a8 = 0
		bV = *(*int64)(unsafe.Add(a, _consts[62]))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
		bW = *(*int64)(unsafe.Add(a, _consts[63]))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
		r = -1
		ad = b + 64
		a9 = m.G0
		ae = 16
		f = a9 - ae
		m.G0 = f
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 429496729644
		af = c + 8
		bX = *(*int64)(unsafe.Add(a, uint32(af)))
		*(*int64)(unsafe.Add(a, uint32(f))) = bX
		G = c + ae
		ba = *(*int32)(unsafe.Add(a, uint32(G)))
		bb = Fn4148(m, f, ba+1)
		a = m.M
		if bb == r {
			K = r
		} else {
			ag = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(af))) = ag
			bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
			*(*int32)(unsafe.Add(a, uint32(c+12))) = bc
			H = *(*int32)(unsafe.Add(a, uint32(G)))
			ah = H + 1
			*(*int32)(unsafe.Add(a, uint32(G))) = ah
			if ah == 0 {
				K = r
			} else {
				ai = H + -1
				if ai < q {
					am = ag
				} else {
					I = H * 44
					aj = ai
					for {
						bd = *(*int32)(unsafe.Add(a, uint32(c+8)))
						g = bd + I
						ak = -44
						o = g + ak
						be = *(*int32)(unsafe.Add(a, uint32(o)+40))
						*(*int32)(unsafe.Add(a, uint32(g)+40)) = be
						bY = *(*int64)(unsafe.Add(a, uint32(o)+32))
						*(*int64)(unsafe.Add(a, uint32(g)+32)) = bY
						bZ = *(*int64)(unsafe.Add(a, uint32(o)+24))
						*(*int64)(unsafe.Add(a, uint32(g)+24)) = bZ
						b0 = *(*int64)(unsafe.Add(a, uint32(o)+16))
						*(*int64)(unsafe.Add(a, uint32(g)+16)) = b0
						b1 = *(*int64)(unsafe.Add(a, uint32(o)+8))
						*(*int64)(unsafe.Add(a, uint32(g)+8)) = b1
						b2 = *(*int64)(unsafe.Add(a, uint32(o)))
						*(*int64)(unsafe.Add(a, uint32(g))) = b2
						al = aj + -1
						if q <= al {
							I = I + ak
							aj = al
							continue
						}
						break
						break
					}
					bf = *(*int32)(unsafe.Add(a, uint32(c+8)))
					am = bf
				}
				t = am + q*44
				b3 = *(*int64)(unsafe.Add(a, uint32(ad)+8))
				*(*int64)(unsafe.Add(a, uint32(t+16))) = b3
				b4 = *(*int64)(unsafe.Add(a, uint32(ad)))
				*(*int64)(unsafe.Add(a, uint32(t+8))) = b4
				*(*int32)(unsafe.Add(a, uint32(t))) = 263
				*(*int32)(unsafe.Add(a, uint32(t+4))) = p
				an = c + 28
				ao = *(*int32)(unsafe.Add(a, uint32(an)))
				if ao < 1 {
				} else {
					bg = *(*int32)(unsafe.Add(a, uint32(c+24)))
					ap = ao
					u = bg
					aq = 0
					for {
						ar = *(*int32)(unsafe.Add(a, uint32(u)))
						if ar < q {
							J = ap
						} else {
							*(*int32)(unsafe.Add(a, uint32(u))) = ar + 1
							bh = *(*int32)(unsafe.Add(a, uint32(an)))
							J = bh
						}
						as = aq + 1
						if as < J {
							ap = J
							u = u + 4
							aq = as
							continue
						}
						break
						break
					}
				}
				K = 0
			}
		}
		m.G0 = f + 16
		if K == -1 {
			e = r
		} else {
			bi = *(*int32)(unsafe.Add(a, uint32(l0+44)))
			s = Fn4236(m, bi, 19619644, 1)
			a = m.M
			if s != 0 {
				bj = *(*int32)(unsafe.Add(a, uint32(l0+48)))
				bk = *(*int32)(unsafe.Add(a, uint32(bj+728)))
				bl = Fn4234(m, bk, s)
				a = m.M
				at = *(*int32)(unsafe.Add(a, uint32(s)))
				if 1073741823 < at {
				} else {
					au = at + -1
					*(*int32)(unsafe.Add(a, uint32(s))) = au
					if au != 0 {
					} else {
						Fn2323(m, s)
						a = m.M
					}
				}
				L = bl
			} else {
				L = -1
			}
			if L < 0 {
				e = r
			} else {
				bm = *(*int32)(unsafe.Add(a, uint32(l0+48)))
				N = *(*int32)(unsafe.Add(a, uint32(bm+28)))
				bn = 0
				b5 = *(*int64)(unsafe.Add(a, _consts[62]))
				*(*int64)(unsafe.Add(a, uint32(b)+56)) = b5
				b6 = *(*int64)(unsafe.Add(a, _consts[63]))
				*(*int64)(unsafe.Add(a, uint32(b)+48)) = b6
				v = -1
				av = b + 48
				bo = m.G0
				aw = 16
				h = bo - aw
				m.G0 = h
				*(*int64)(unsafe.Add(a, uint32(h)+8)) = 429496729644
				ax = N + 8
				b7 = *(*int64)(unsafe.Add(a, uint32(ax)))
				*(*int64)(unsafe.Add(a, uint32(h))) = b7
				O = N + aw
				bp = *(*int32)(unsafe.Add(a, uint32(O)))
				bq = Fn4148(m, h, bp+1)
				a = m.M
				if bq == v {
					P = v
				} else {
					ay = *(*int32)(unsafe.Add(a, uint32(h)))
					*(*int32)(unsafe.Add(a, uint32(ax))) = ay
					br = *(*int32)(unsafe.Add(a, uint32(h)+4))
					*(*int32)(unsafe.Add(a, uint32(N+12))) = br
					az = *(*int32)(unsafe.Add(a, uint32(O)))
					aA = az + 1
					*(*int32)(unsafe.Add(a, uint32(O))) = aA
					if aA == 0 {
						P = v
					} else {
						w = ay + az*44
						*(*int32)(unsafe.Add(a, uint32(w))) = 81
						*(*int32)(unsafe.Add(a, uint32(w+4))) = L
						b8 = *(*int64)(unsafe.Add(a, uint32(av)))
						*(*int64)(unsafe.Add(a, uint32(w+8))) = b8
						b9 = *(*int64)(unsafe.Add(a, uint32(av)+8))
						*(*int64)(unsafe.Add(a, uint32(w+16))) = b9
						P = 0
					}
				}
				m.G0 = h + 16
				if P == -1 {
					e = v
				} else {
					bs = *(*int32)(unsafe.Add(a, uint32(l0+48)))
					Q = *(*int32)(unsafe.Add(a, uint32(bs+28)))
					bt = 0
					ca = *(*int64)(unsafe.Add(a, _consts[62]))
					*(*int64)(unsafe.Add(a, uint32(b)+40)) = ca
					cb = *(*int64)(unsafe.Add(a, _consts[63]))
					*(*int64)(unsafe.Add(a, uint32(b)+32)) = cb
					x = -1
					aB = b + 32
					bu = m.G0
					aC = 16
					i = bu - aC
					m.G0 = i
					*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
					aD = Q + 8
					cc = *(*int64)(unsafe.Add(a, uint32(aD)))
					*(*int64)(unsafe.Add(a, uint32(i))) = cc
					R = Q + aC
					bv = *(*int32)(unsafe.Add(a, uint32(R)))
					bw = Fn4148(m, i, bv+1)
					a = m.M
					if bw == x {
						S = x
					} else {
						aE = *(*int32)(unsafe.Add(a, uint32(i)))
						*(*int32)(unsafe.Add(a, uint32(aD))) = aE
						bx = *(*int32)(unsafe.Add(a, uint32(i)+4))
						*(*int32)(unsafe.Add(a, uint32(Q+12))) = bx
						aF = *(*int32)(unsafe.Add(a, uint32(R)))
						aG = aF + 1
						*(*int32)(unsafe.Add(a, uint32(R))) = aG
						if aG == 0 {
							S = x
						} else {
							y = aE + aF*44
							*(*int32)(unsafe.Add(a, uint32(y))) = 33
							*(*int32)(unsafe.Add(a, uint32(y+4))) = bt
							cd = *(*int64)(unsafe.Add(a, uint32(aB)))
							*(*int64)(unsafe.Add(a, uint32(y+8))) = cd
							ce = *(*int64)(unsafe.Add(a, uint32(aB)+8))
							*(*int64)(unsafe.Add(a, uint32(y+16))) = ce
							S = 0
						}
					}
					m.G0 = i + 16
					if S == -1 {
						e = x
					} else {
						by = *(*int32)(unsafe.Add(a, uint32(l0+48)))
						z = *(*int32)(unsafe.Add(a, uint32(by+28)))
						bz = m.G0
						d = bz - 16
						m.G0 = d
						aH = z + 28
						A = *(*int32)(unsafe.Add(a, uint32(aH)))
						*(*int64)(unsafe.Add(a, uint32(d)+8)) = 42949672964
						*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
						aI = z + 24
						bA = *(*int32)(unsafe.Add(a, uint32(aI)))
						*(*int32)(unsafe.Add(a, uint32(d))) = bA
						aJ = -1
						bB = Fn4148(m, d, p)
						a = m.M
						if bB == aJ {
							aN = aJ
						} else {
							T = *(*int32)(unsafe.Add(a, uint32(d)))
							*(*int32)(unsafe.Add(a, uint32(aI))) = T
							aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
							*(*int32)(unsafe.Add(a, uint32(aH))) = aK
							if aK <= A {
							} else {
								aL = A
								U = T + A<<2
								for {
									*(*int32)(unsafe.Add(a, uint32(U))) = -111
									aM = aL + 1
									bC = *(*int32)(unsafe.Add(a, uint32(z+28)))
									if aM < bC {
										aL = aM
										U = U + 4
										continue
									}
									break
									break
								}
							}
							bD = *(*int32)(unsafe.Add(a, uint32(z+16)))
							*(*int32)(unsafe.Add(a, uint32(T+p<<2))) = bD
							aN = 0
						}
						m.G0 = d + 16
						if aN == -1 {
							e = -1
						} else {
							bE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
							V = *(*int32)(unsafe.Add(a, uint32(bE+28)))
							bF = 0
							cf = *(*int64)(unsafe.Add(a, _consts[62]))
							*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
							cg = *(*int64)(unsafe.Add(a, _consts[63]))
							*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
							B = -1
							W = 16
							aO = b + W
							bG = m.G0
							j = bG - W
							m.G0 = j
							*(*int64)(unsafe.Add(a, uint32(j)+8)) = 429496729644
							aP = V + 8
							ch = *(*int64)(unsafe.Add(a, uint32(aP)))
							*(*int64)(unsafe.Add(a, uint32(j))) = ch
							X = V + W
							bH = *(*int32)(unsafe.Add(a, uint32(X)))
							bI = Fn4148(m, j, bH+1)
							a = m.M
							if bI == B {
								Y = B
							} else {
								aQ = *(*int32)(unsafe.Add(a, uint32(j)))
								*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
								bJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
								*(*int32)(unsafe.Add(a, uint32(V+12))) = bJ
								aR = *(*int32)(unsafe.Add(a, uint32(X)))
								aS = aR + 1
								*(*int32)(unsafe.Add(a, uint32(X))) = aS
								if aS == 0 {
									Y = B
								} else {
									C = aQ + aR*44
									*(*int32)(unsafe.Add(a, uint32(C))) = 51
									*(*int32)(unsafe.Add(a, uint32(C+4))) = 3
									ci = *(*int64)(unsafe.Add(a, uint32(aO)))
									*(*int64)(unsafe.Add(a, uint32(C+8))) = ci
									cj = *(*int64)(unsafe.Add(a, uint32(aO)+8))
									*(*int64)(unsafe.Add(a, uint32(C+16))) = cj
									Y = 0
								}
							}
							m.G0 = j + 16
							if Y == -1 {
								e = B
							} else {
								bK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
								Z = *(*int32)(unsafe.Add(a, uint32(bK+28)))
								bL = 0
								ck = *(*int64)(unsafe.Add(a, _consts[62]))
								*(*int64)(unsafe.Add(a, uint32(b)+8)) = ck
								cl = *(*int64)(unsafe.Add(a, _consts[63]))
								*(*int64)(unsafe.Add(a, uint32(b))) = cl
								D = -1
								aT = 1
								bM = m.G0
								aU = 16
								k = bM - aU
								m.G0 = k
								*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729644
								aV = Z + 8
								cm = *(*int64)(unsafe.Add(a, uint32(aV)))
								*(*int64)(unsafe.Add(a, uint32(k))) = cm
								aa = Z + aU
								bN = *(*int32)(unsafe.Add(a, uint32(aa)))
								bO = Fn4148(m, k, bN+aT)
								a = m.M
								if bO == D {
									ab = D
								} else {
									aW = *(*int32)(unsafe.Add(a, uint32(k)))
									*(*int32)(unsafe.Add(a, uint32(aV))) = aW
									bP = *(*int32)(unsafe.Add(a, uint32(k)+4))
									*(*int32)(unsafe.Add(a, uint32(Z+12))) = bP
									aX = *(*int32)(unsafe.Add(a, uint32(aa)))
									aY = aX + 1
									*(*int32)(unsafe.Add(a, uint32(aa))) = aY
									if aY == 0 {
										ab = D
									} else {
										E = aW + aX*44
										*(*int32)(unsafe.Add(a, uint32(E))) = 104
										*(*int32)(unsafe.Add(a, uint32(E+4))) = aT
										cn = *(*int64)(unsafe.Add(a, uint32(b)))
										*(*int64)(unsafe.Add(a, uint32(E+8))) = cn
										co = *(*int64)(unsafe.Add(a, uint32(b)+8))
										*(*int64)(unsafe.Add(a, uint32(E+16))) = co
										ab = 0
									}
								}
								m.G0 = k + 16
								if ab == -1 {
									aZ = D
								} else {
									aZ = bL
								}
								e = aZ
							}
						}
					}
				}
			}
		}
	}
	m.G0 = b + 128
	return e
}
func Fn4257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, z, am, A, B, i, j, an, ao, C, d, D, E, F, G, p int32
	var H, ap, I, aq, q, J, K, ar, L, N, k, l, as, at, O, e int32
	var P, Q, R, S, r, T, au, U, av, s, aw, b, ax, f, ay, az int32
	var V, aA, W, t, aB, aC, u, n, X, Y, Z, v, aD, aE, aF, g int32
	var aa, ab, ac, aG, ad, ae, aH, af, c, h, aI, aJ, ag, aK, ah, w int32
	var aL, aM, x, ai, aj, ak, al, o int32
	y = l0 + 48
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	am = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if am != 0 {
		K = z
		goto b
	}
	A = 0
	B = 0
	i = *(*int32)(unsafe.Add(a, _consts[16]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	if j == B {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22]))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23]))) = ao + -1
	Fn2386(m, j)
	a = m.M
	d = j
l:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	D = *(*int32)(unsafe.Add(a, _consts[16]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	p = d + -8
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	H = d + -4
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | ap&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = A
	*(*int32)(unsafe.Add(a, uint32(d+8))) = A
	I = D + 3824
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aq + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	q = d
m:
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(J+16))) = q
	if q != 0 {
		K = J
		goto b
	}
	return -1
b:
	ar = *(*int32)(unsafe.Add(a, uint32(K+20)))
	if ar != 0 {
		goto c
	}
	L = 0
	N = 0
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	if l == N {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22]))) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23]))) = at + -1
	Fn2386(m, l)
	a = m.M
	e = l
o:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	P = *(*int32)(unsafe.Add(a, _consts[16]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	r = e + -8
	*(*int32)(unsafe.Add(a, uint32(S))) = r
	T = e + -4
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | au&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = L
	*(*int32)(unsafe.Add(a, uint32(e+8))) = L
	U = P + 3824
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = r
	s = e
p:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	*(*int32)(unsafe.Add(a, uint32(aw+20))) = s
	if s != 0 {
		goto c
	}
	return -1
q:
	q = B
	goto m
k:
	C = Fn4588(m, 19608672)
	a = m.M
	if C == 0 {
		goto q
	}
	d = C
	goto l
c:
	b = Fn1785(m, l1)
	a = m.M
	if b != 0 {
		goto r
	}
	return -1
s:
	s = N
	goto p
n:
	O = Fn4588(m, 19608672)
	a = m.M
	if O == 0 {
		goto s
	}
	e = O
	goto o
r:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	f = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	if b == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+84)))
	if az&33554432 == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 1
t:
	aA = *(*int32)(unsafe.Add(a, uint32(f+16)))
	W = f + 8
	t = *(*int32)(unsafe.Add(a, uint32(W)))
	if aA <= t {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = t + 1
	aB = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(aB+t<<2))) = b
	u = 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if -1 < u {
		goto v
	}
	if 1073741823 < n {
		o = -1
		goto a
	}
	X = -1
	Y = n + X
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		o = X
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return -1
d:
	Fn4503(m, 16937432, 569)
	a = m.M
	u = -1
	goto e
u:
	aC = Fn1700(m, f, b)
	a = m.M
	u = aC
	goto e
a:
	return o
v:
	if 1073741823 < n {
		goto f
	}
	Z = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aD = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if aD == 0 {
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if aE == 0 {
		goto x
	}
w:
	aF = *(*int32)(unsafe.Add(a, uint32(v+24)))
	g = Fn1784(m, aF)
	a = m.M
	if g != 0 {
		goto y
	}
	return -1
g:
	h = *(*int32)(unsafe.Add(a, uint32(af+20)))
	if c == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+84)))
	if aJ&33554432 == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
z:
	aK = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ah = h + 8
	w = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aK <= w {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = w + 1
	aL = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(aL+w<<2))) = c
	x = 0
i:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	ak = -1
	if x == ak {
		goto B
	}
	al = 0
C:
	o = al
	goto a
x:
	ad = -1
	ae = Fn1784(m, ad)
	a = m.M
	if ae == 0 {
		o = ad
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	af = aH
	c = ae
	goto g
y:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
D:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	ab = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ac = ab + 24
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aG + 1
	af = ab
	c = g
	goto g
h:
	Fn4503(m, 16937432, 569)
	a = m.M
	x = -1
	goto i
A:
	aM = Fn1700(m, h, c)
	a = m.M
	x = aM
	goto i
B:
	al = ak
	goto C
}
func Fn4278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, I, b, n, J, r, o, s, i, K, j, L, N, O, P, e int32
	var t, Q, c, R, S, T, u, v, U, V, W, w, X, Y, x, y int32
	var z, Z, p, k, aa, l, ab, ac, ad, ae, f, af, d, ag, ah, ai int32
	var A, B, aj, ak, al, C, am, an, D, E, F, ao, q, ap, aq, ar int32
	var G, as, H, g int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	_ = aq
	h = 0
	I = m.G0
	b = I - 80
	m.G0 = b
	n = -1
	J = Fn4183(m, l0, 19697252, h, l1, 1, h, h)
	a = m.M
	if J == n {
		goto i
	}
	r = h
j:
	if r == -1 {
		g = n
		goto a
	}
	o = -1
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch s + o {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	ap = *(*int32)(unsafe.Add(a, _consts[14]))
	aq = Fn4454(m, ap, 16903061, b)
	a = m.M
	g = o
a:
	m.G0 = b + 80
	return g
i:
	r = n
	goto j
b:
	g = 0
	goto a
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	G = -1
	as = Fn4150(m, l0, ar)
	a = m.M
	if as == G {
		goto n
	}
	H = 0
o:
	if H == -1 {
		g = o
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = 1
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if aa < 1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(l+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
p:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	f = b + 32
	af = m.G0
	d = af - 48
	m.G0 = d
	ag = Fn4266(m, l0)
	a = m.M
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+61))))
	if ah&4 == 0 {
		goto q
	}
	ai = Fn4261(m, l0)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aE
	A = -1
	B = 0
	aj = Fn5004(m, ai, 46, B, d+32)
	a = m.M
	if aj == A {
		q = A
		goto d
	}
	ak = Fn4272(m, l0)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	C = Fn4234(m, al, 19699776)
	a = m.M
	if C == -1 {
		D = B
		goto r
	}
	am = Fn4261(m, l0)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aG
	an = Fn5004(m, am, 115, C, d+16)
	a = m.M
	D = base.B2i32(an != -1)
r:
	E = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, _consts[64])) = F
	if F != 0 {
		goto e
	}
	Fn2323(m, 19699776)
	a = m.M
e:
	if D == 0 {
		q = -1
		goto d
	}
q:
	aH = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aI
	ao = Fn4177(m, l0, d, k, 1)
	a = m.M
	q = ao
d:
	m.G0 = d + 48
	if q != -1 {
		goto b
	}
	g = -1
	goto a
k:
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if K < 1 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(i+8)))
	L = *(*int32)(unsafe.Add(a, uint32(j+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int32)(unsafe.Add(a, uint32(j+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	O = *(*int32)(unsafe.Add(a, uint32(j+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int32)(unsafe.Add(a, uint32(j+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
s:
	at = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	e = b + 16
	t = 0
	Q = m.G0
	c = Q - 48
	m.G0 = c
	R = Fn4266(m, l0)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+61))))
	if S&4 == t {
		goto t
	}
	T = Fn4261(m, l0)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aw
	u = -1
	v = 0
	U = Fn5004(m, T, 46, v, c+32)
	a = m.M
	if U == u {
		p = u
		goto g
	}
	V = Fn4272(m, l0)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	w = Fn4234(m, W, 19699776)
	a = m.M
	if w == -1 {
		x = v
		goto u
	}
	X = Fn4261(m, l0)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ay
	Y = Fn5004(m, X, 115, w, c+16)
	a = m.M
	x = base.B2i32(Y != -1)
u:
	y = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < y {
		goto h
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, _consts[64])) = z
	if z != 0 {
		goto h
	}
	Fn2323(m, 19699776)
	a = m.M
h:
	if x == 0 {
		p = -1
		goto g
	}
t:
	az = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aA
	Z = Fn4177(m, l0, c, i, t)
	a = m.M
	p = Z
g:
	m.G0 = c + 48
	if p != -1 {
		goto b
	}
	g = -1
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967297
	goto s
c:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967297
	goto p
n:
	H = G
	goto o
}
func Fn4541(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, f, w, o, p, x, h, y, b, c, z, d, q, i, O, r int32
	var A, B, j, s, P, k, C, D, Q, E, F, l, e, g, G, t int32
	var H, n, u, I, R, J, K, L, N int32
	var S, T, U, V, W, X int64
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == 0 {
		return 0
	}
	f = v
	w = 0
d:
	o = f + 20
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1 <= p {
		goto e
	}
	H = p
	n = 0
f:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	u = H - n
	I = u << 5
	if I == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(f+12)))
	base.MemoryFill(m, R+n<<5, int32(0), I)
g:
	J = -1
	if u == J {
		N = J
		goto h
	}
	K = u + w
	L = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if L != 0 {
		f = L
		w = K
		goto d
	}
	N = K
h:
	return N
e:
	x = 0
	h = x
	y = p
	b = x
	c = -1
i:
	z = *(*int32)(unsafe.Add(a, uint32(f+12)))
	d = z + h<<5
	q = d + 8
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O != 25 {
		goto a
	}
	if i < 0 {
		e = b
		g = c
		goto b
	}
	if c == i {
		e = b
		g = c
		goto b
	}
	if y+-1 <= h {
		goto j
	}
	r = d + 40
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if A == i {
		e = b
		g = c
		goto b
	}
	if -1 < A {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(r))) = T
	e = b
	g = c
b:
	G = h + 1
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if G < t {
		h = G
		y = t
		b = e
		c = g
		goto i
	}
	H = t
	n = e
	goto f
a:
	if b == h {
		goto k
	}
	l = z + b<<5
	U = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l))) = X
k:
	e = b + 1
	g = i
	goto b
j:
	B = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if B == 0 {
		goto a
	}
	j = B
l:
	s = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if s == 0 {
		goto m
	}
	if s < 1 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(j+12)))
	k = P
	C = s
n:
	D = *(*int32)(unsafe.Add(a, uint32(k+8)))
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if Q != 25 {
		goto c
	}
	if 0 <= D {
		goto c
	}
	E = C + -1
	if E == 0 {
		goto a
	}
	k = k + 32
	C = E
	goto n
m:
	F = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if F != 0 {
		j = F
		goto l
	}
	goto a
c:
	if i != D {
		goto a
	}
	e = b
	g = c
	goto b
}
func Fn4651(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, aI, d, aJ, o, R, S, aK, T, U, p, aL, aM, aN, q int32
	var f, V, W, r, k, s, aO, X, aP, aQ, Y, aR, Z, aS, aa, ab int32
	var t, ac, u, v, w, g, ad, ae, x, af, aT, c, aU, y, ag, ah int32
	var aV, ai, aW, aj, aX, aY, l, z, aZ, ak, a0, a1, al, a2, am, an int32
	var ao, A, ap, B, C, D, h, aq, ar, E, as, a3, a4, e, a5, F int32
	var at, au, a6, av, aw, G, a7, a8, a9, H, i, ax, ay, I, n, J int32
	var ba, az, bb, bc, aA, bd, aB, be, aC, aD, K, aE, L, N, O, j int32
	var aF, aG, P, aH, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw int32
	_, _, _ = aQ, a1, bc
	Q = 8
	b = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+Q)))
	if aI == 0 {
		goto m
	}
	if l2 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l1
	d = b + 64
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aJ&15 != 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o != 0 {
		goto p
	}
	R = 10
q:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	S = 0
	if o == S {
		T = S
		goto r
	}
o:
	aK = Fn9359(m, d, 0)
	a = m.M
	T = aK
r:
	if T != 0 {
		goto s
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = U
	if l1 == U {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l1+20))) = 0
t:
	p = b + 16
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if aL != 0 {
		goto u
	}
	aM = Fn9356(m, p, 1)
	a = m.M
	r = aM
b:
	if r != 0 {
		goto v
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	s = k & 128
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = k & 15
	if X != 0 {
		goto w
	}
	u = 0
	v = 0
c:
	w = b + 68
x:
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	if g == g {
		goto y
	}
	ad = g
z:
	*(*int32)(unsafe.Add(a, uint32(w))) = ad
	if g != g {
		goto x
	}
	if X == 0 {
		goto d
	}
	if s == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = 0
d:
	ae = 0
	if aO != 0 {
		goto A
	}
	if -1 < g {
		x = ae
		goto e
	}
A:
	Fn9345(m, w, 1, s^128)
	a = m.M
	x = ae
e:
	af = x
B:
	if af != 0 {
		goto C
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if aT&1 == 0 {
		goto a
	}
	c = b + 136
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aU&15 != 0 {
		goto D
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y != 0 {
		goto E
	}
	ag = 10
F:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	ah = 0
	if y == ah {
		ai = ah
		goto G
	}
D:
	aV = Fn9359(m, c, 0)
	a = m.M
	ai = aV
G:
	if ai != 0 {
		goto H
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aW != l1 {
		goto I
	}
	aj = l1 + 12
	aX = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aX & -2
	aY = Fn9355(m, b+88, c, 0)
	a = m.M
	if aY != 0 {
		goto J
	}
I:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	z = l & 128
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = l & 15
	if ak != 0 {
		goto K
	}
	B = 0
	C = 0
f:
	D = b + 140
L:
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	if h == h {
		goto M
	}
	aq = h
N:
	*(*int32)(unsafe.Add(a, uint32(D))) = aq
	if h != h {
		goto L
	}
	if ak == 0 {
		goto g
	}
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C)+80)) = 0
g:
	ar = 0
	if aZ != 0 {
		goto O
	}
	if -1 < h {
		E = ar
		goto h
	}
O:
	Fn9345(m, D, 1, z^128)
	a = m.M
	E = ar
h:
	as = E
P:
	if as == 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[65]))
	a4 = Fn9480(m, a3)
	a = m.M
	Fn5228(m, a4, 1, 16869049, 16929755, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bv = *(*int32)(unsafe.Add(a, _consts[65]))
	bw = Fn9480(m, bv)
	a = m.M
	Fn5228(m, bw, 1, 16868160, 16929899, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bt = *(*int32)(unsafe.Add(a, _consts[65]))
	bu = Fn9480(m, bt)
	a = m.M
	Fn5228(m, bu, 1, 16868160, 16930175, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	br = *(*int32)(unsafe.Add(a, _consts[65]))
	bs = Fn9480(m, br)
	a = m.M
	Fn5228(m, bs, 1, 16868160, 16929867, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bp = *(*int32)(unsafe.Add(a, _consts[65]))
	bq = Fn9480(m, bp)
	a = m.M
	Fn5228(m, bq, 1, 16869049, 16930002, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bn = *(*int32)(unsafe.Add(a, _consts[65]))
	bo = Fn9480(m, bn)
	a = m.M
	Fn5228(m, bo, 1, 16869049, 16929716, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bl = *(*int32)(unsafe.Add(a, _consts[65]))
	bm = Fn9480(m, bl)
	a = m.M
	Fn5228(m, bm, 1, 16868160, 16929899, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bj = *(*int32)(unsafe.Add(a, _consts[65]))
	bk = Fn9480(m, bj)
	a = m.M
	Fn5228(m, bk, 1, 16868160, 16930175, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bh = *(*int32)(unsafe.Add(a, _consts[65]))
	bi = Fn9480(m, bh)
	a = m.M
	Fn5228(m, bi, 1, 16868160, 16929867, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bf = *(*int32)(unsafe.Add(a, _consts[65]))
	bg = Fn9480(m, bf)
	a = m.M
	Fn5228(m, bg, 1, 16869049, 16930582, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	e = b + 64
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a5&15 != 0 {
		goto T
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if F != 0 {
		goto U
	}
	at = 10
V:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = at
	au = 0
	if F == au {
		av = au
		goto W
	}
T:
	a6 = Fn9359(m, e, 0)
	a = m.M
	av = a6
W:
	if av != 0 {
		goto S
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aw
	if l1 == aw {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(l1+20))) = 0
X:
	G = b + 16
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a7 != 0 {
		goto Y
	}
	a8 = Fn9356(m, G, 1)
	a = m.M
	I = a8
i:
	if I != 0 {
		goto R
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	J = n & 128
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	az = n & 15
	if az != 0 {
		goto Z
	}
	L = 0
	N = 0
j:
	O = b + 68
aa:
	j = *(*int32)(unsafe.Add(a, uint32(O)))
	if j == j {
		goto ab
	}
	aF = j
ac:
	*(*int32)(unsafe.Add(a, uint32(O))) = aF
	if j != j {
		goto aa
	}
	if az == 0 {
		goto k
	}
	if J == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(N)+80)) = 0
k:
	aG = 0
	if ba != 0 {
		goto ad
	}
	if -1 < j {
		P = aG
		goto l
	}
ad:
	Fn9345(m, O, 1, J^128)
	a = m.M
	P = aG
l:
	aH = P
ae:
	if aH != 0 {
		goto Q
	}
	goto a
p:
	R = o
	goto q
u:
	aN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aN == 0 {
		r = 0
		goto b
	}
	q = b + 24
af:
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	if f == f {
		goto ag
	}
	V = f
ah:
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if f != f {
		goto af
	}
	W = 0
	Fn9345(m, q, 1, W)
	a = m.M
	r = W
	goto b
ag:
	V = f + 1
	goto ah
w:
	aP = *(*int32)(unsafe.Add(a, _consts[66]))
	if aP == 19951440 {
		goto ai
	}
	aQ = Fn9334(m, 19951440)
	a = m.M
ai:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, _consts[67]))
	if Y&1073741823 != aR {
		x = 63
		goto e
	}
	if k&3 != 1 {
		goto aj
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if Z != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = Z + -1
		af = 0
		goto B
	}
aj:
	if s == 0 {
		goto ak
	}
	aS = 80
	*(*int32)(unsafe.Add(a, _consts[68])) = b + aS
ak:
	aa = Y << 1 & (k << 29) >> 31 & 2147483647
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(ab))) = t
	ac = 19951440
	if t == 19951512 {
		u = aa
		v = ac
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t+-4))) = ab
	u = aa
	v = ac
	goto c
y:
	ad = u
	goto z
E:
	ag = y
	goto F
K:
	a0 = *(*int32)(unsafe.Add(a, _consts[66]))
	if a0 == 19951440 {
		goto al
	}
	a1 = Fn9334(m, 19951440)
	a = m.M
al:
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, _consts[67]))
	if al&1073741823 != a2 {
		E = 63
		goto h
	}
	if l&3 != 1 {
		goto am
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if am != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = am + -1
		as = 0
		goto P
	}
am:
	if z == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = b + 152
an:
	an = al << 1 & (l << 29) >> 31 & 2147483647
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ao))) = A
	ap = 19951440
	if A == 19951512 {
		B = an
		C = ap
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A+-4))) = ao
	B = an
	C = ap
	goto f
M:
	aq = B
	goto N
U:
	at = F
	goto V
Y:
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if a9 == 0 {
		I = 0
		goto i
	}
	H = b + 24
ao:
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	if i == i {
		goto ap
	}
	ax = i
aq:
	*(*int32)(unsafe.Add(a, uint32(H))) = ax
	if i != i {
		goto ao
	}
	ay = 0
	Fn9345(m, H, 1, ay)
	a = m.M
	I = ay
	goto i
ap:
	ax = i + 1
	goto aq
Z:
	bb = *(*int32)(unsafe.Add(a, _consts[66]))
	if bb == 19951440 {
		goto ar
	}
	bc = Fn9334(m, 19951440)
	a = m.M
ar:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bd = *(*int32)(unsafe.Add(a, _consts[67]))
	if aA&1073741823 != bd {
		P = 63
		goto l
	}
	if n&3 != 1 {
		goto as
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aB != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = aB + -1
		aH = 0
		goto ae
	}
as:
	if J == 0 {
		goto at
	}
	be = 80
	*(*int32)(unsafe.Add(a, _consts[68])) = b + be
at:
	aC = aA << 1 & (n << 29) >> 31 & 2147483647
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(aD))) = K
	aE = 19951440
	if K == 19951512 {
		L = aC
		N = aE
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(K+-4))) = aD
	L = aC
	N = aE
	goto j
ab:
	aF = L
	goto ac
}
func Fn4723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, D, h, o, E, i, e, p, q, f, c, j, F, g, r int32
	var s, t, u, k, v, d, w, G, x, H, y, I, J, l, n, K int32
	var z, L, N, A, O int32
	var B float64
	C = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	b = m.T0[C].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	if b == 0 {
		return -1
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	h = m.T0[D].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	o = 4
	*(*int32)(unsafe.Add(a, uint32(b+o))) = h
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = E + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	if base.F32_gt(base.F32_div(base.F32_convert_i32_u(i), base.F32_convert_i32_u(e)), float32(0.5)) == 0 {
		l = h
		n = e
		goto a
	}
	p = 16
	B = base.F64_convert_i32_u(i)
	q = base.I32_trunc_sat_f64_u(base.F64_div(base.F64_add(B, B), float64(0.6)))
	if uint32(q) < uint32(p) {
		c = p
		goto b
	}
	f = 1
c:
	if uint32(f) < uint32(q) {
		f = f << 1
		goto c
	}
	c = f
b:
	if c == e {
		l = h
		n = e
		goto a
	}
	j = c << 2
	F = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	g = m.T0[F].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if g == 0 {
		goto d
	}
	if j == 0 {
		goto e
	}
	base.MemoryFill(m, g, int32(0), j)
e:
	r = l0 + 8
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = l0 + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto f
	}
	k = 0
g:
	v = *(*int32)(unsafe.Add(a, uint32(s+k<<2)))
	if v == 0 {
		goto h
	}
	d = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	x = g + G&(c+-1)<<2
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	if w != 0 {
		d = w
		goto i
	}
h:
	y = k + 1
	if y != u {
		k = y
		goto g
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	m.T0[I].(func(*base.Module, int32))(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	l = J
	n = c
a:
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = K + (n+-1)&l<<2
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	*(*int32)(unsafe.Add(a, uint32(z))) = b
	return 0
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = N + A
	O = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	m.T0[O].(func(*base.Module, int32))(m, b)
	a = m.M
	return A
}
func Fn4729(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, D, o, g, h, p, q, d, r, s, E, t, F, G int32
	var H, I, f, i, u, J, b, v, w, x, y, j, z, e, A, K int32
	var B, L, C, N int32
	var c int64
	k = l0 + 4
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
a:
	J = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	b = m.T0[J].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	if b == 0 {
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	v = l0 + 8
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = l0 + 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto d
	}
	j = 0
e:
	z = *(*int32)(unsafe.Add(a, uint32(w+j<<2)))
	if z == 0 {
		goto f
	}
	e = z
g:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(e+4)))
	B = b + K&15<<2
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	if A != 0 {
		e = A
		goto g
	}
f:
	C = j + 1
	if C != y {
		j = C
		goto e
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	m.T0[N].(func(*base.Module, int32))(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	*(*int32)(unsafe.Add(a, uint32(x))) = 16
b:
	return
c:
	n = l0 + 8
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	o = l
	g = D
	h = 0
h:
	p = h << 2
	q = *(*int32)(unsafe.Add(a, uint32(g+p)))
	if q == 0 {
		f = o
		i = g
		goto i
	}
	d = q
j:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if s == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.T0[s].(func(*base.Module, int32))(m, E)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if t == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.T0[t].(func(*base.Module, int32))(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	m.T0[G].(func(*base.Module, int32))(m, d)
	a = m.M
	if r != 0 {
		d = r
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	f = H
	i = I
i:
	*(*int32)(unsafe.Add(a, uint32(i+p))) = 0
	u = h + 1
	if uint32(u) < uint32(f) {
		o = f
		g = i
		h = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if f == 16 {
		goto b
	}
	goto a
	goto a
}
func Fn4820(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, ag, p, ah, x, q, ai, i, l, y, aj, ak, al, e, am, an int32
	var ao, ap, aq, ar, as, n, z, A, d, B, C, D, at, au, g, av int32
	var aw, E, ax, ay, az, aA, aB, b, F, aC, G, r, aD, s, f, j int32
	var H, I, t, k, u, J, K, h, L, N, O, P, Q, c, R, S int32
	var o, T, U, aE, aF, aG, V, W, X, Y, Z, aH, aa, ab, aI, ac int32
	var v, aJ, ad, ae int32
	var af int64
	_, _ = ar, aA
	w = l1 + 8
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	p = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[69])))
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(ah+3856)))
	q = 0
	ai = m.G0
	i = ai - 16
	m.G0 = i
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if x == q {
		goto l
	}
	e = Fn2348(m, x, 16807827)
	a = m.M
	if e != 0 {
		goto m
	}
	d = 0
a:
	m.G0 = i + 16
	if d == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	D = 16813124
	at = 0
	au = m.G0
	g = au - 16
	m.G0 = g
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+8)))
	E = *(*int32)(unsafe.Add(a, uint32(aw+3840)))
	if E != 0 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4467(m, ax, 16899179)
	a = m.M
	b = at
p:
	m.G0 = g + 16
	if b == 0 {
		goto c
	}
	if p != 0 {
		F = 0
		aC = m.G0
		G = 16
		r = aC - G
		m.G0 = r
		*(*int32)(unsafe.Add(a, uint32(r)+12)) = F
		aD = *(*int32)(unsafe.Add(a, _consts[65]))
		Fn5580(m, 19721924, aD, 17034385, F)
		a = m.M
		m.G0 = r + G
	}
	s = 0
	f = Fn3310(m, 16785951)
	a = m.M
	if f == s {
		c = s
		goto b
	}
	j = Fn3310(m, 16840910)
	a = m.M
	if j != 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		c = s
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	t = 0
	if I == t {
		Q = t
		goto g
	}
	c = t
b:
	if c != 0 {
		goto r
	}
	R = 0
	S = l1 + 88
	o = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	if o == R {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto d
	}
	Fn2323(m, o)
	a = m.M
d:
	if p == 0 {
		goto h
	}
	aa = 17034000
s:
	ab = 0
	aI = m.G0
	ac = 16
	v = aI - ac
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ab
	aJ = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn5580(m, 19721924, aJ, aa, ab)
	a = m.M
	m.G0 = v + ac
h:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		goto i
	}
	Fn2323(m, b)
	a = m.M
i:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	return
n:
	Fn5378(m, l1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929454
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16870216
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
l:
	y = *(*int32)(unsafe.Add(a, uint32(l+88)))
	if y == 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if aj != 0 {
		d = 0
		goto a
	}
t:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4466(m, l, al, 16896653)
	a = m.M
	d = ak
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	am = Fn2373(m, e)
	a = m.M
	if am != 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	ar = Fn4459(m, l, aq, 16904163, i)
	a = m.M
	n = ap
v:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		d = n
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		d = n
		goto a
	}
	Fn2323(m, e)
	a = m.M
	d = n
	goto a
u:
	as = Fn910(m, l, e, 17038680, q)
	a = m.M
	n = as
	goto v
w:
	if p == 0 {
		goto h
	}
	aa = 17034414
	goto s
c:
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5378(m, aH, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929330
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16870216
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
o:
	ay = Fn2030(m, E, D, g+12)
	a = m.M
	if ay != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	az = *(*int32)(unsafe.Add(a, _consts[28]))
	aA = Fn4454(m, az, 16832533, g)
	a = m.M
x:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b = aB
	goto p
r:
	aE = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+87))))
	if aF&2 != 0 {
		goto y
	}
	Fn4503(m, 16937432, 534)
	a = m.M
	V = -1
z:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	if -1 < V {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
	goto c
g:
	Fn2323(m, f)
	a = m.M
	c = Q
	goto b
q:
	k = Fn4799(m, f)
	a = m.M
	if k != 0 {
		goto A
	}
	h = 0
e:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto k
	}
	Fn2323(m, j)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		c = h
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		c = h
		goto b
	}
	Q = h
	goto g
A:
	u = Fn2349(m, k, j)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		h = u
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		h = u
		goto e
	}
	Fn2323(m, k)
	a = m.M
	h = u
	goto e
y:
	aG = Fn1699(m, b, 0, c)
	a = m.M
	V = aG
	goto z
}
func Fn4995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, h, q, D, E, r, F, s, G, H, i, j, t int32
	var I, u, v, k, w, f, J, K, L, x, N, O, y, z, l, P int32
	var c, g, Q, A, B, e, d, R, C int32
	_, _, _, _ = E, I, Q, R
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = n + 8
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	h = p + 512
	if !(256 < uint32(h)) {
		q = 0
		D = *(*int32)(unsafe.Add(a, _consts[10]))
		E = Fn4454(m, D, 16819743, q)
		a = m.M
		return q
	}
	*(*int32)(unsafe.Add(a, uint32(b+3680))) = p + 256
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = F&255 | h
	s = n + 12
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = G&255 | h
	H = *(*int32)(unsafe.Add(a, uint32(b+3720)))
	i = H + 920
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if j != 0 {
		goto f
	}
	t = 1
g:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(t)
	if j == 0 {
		goto h
	}
	I = Fn5057(m, i, -1, 0)
	a = m.M
h:
	u = 19619644
	v = *(*int32)(unsafe.Add(a, uint32(b+3696)))
	if v == 0 {
		l = u
		goto b
	}
	k = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(k+56)))
	if w == 0 {
		goto c
	}
	f = w
j:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f+38))))
	if 2 < J {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	x = L & -2
	N = *(*int32)(unsafe.Add(a, uint32(x+108)))
	if K == N {
		goto a
	}
	O = Fn4951(m, x, b)
	a = m.M
	if O == 0 {
		goto a
	}
	l = 0
b:
	P = *(*int32)(unsafe.Add(a, uint32(b+3720)))
	c = P + 920
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Q = base.B2i32(g == 1)
	if g == 1 {
		goto k
	}
	A = g
l:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(A)
	if g == 1 {
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if B&1 == 0 {
		goto e
	}
	e = B
m:
	if e&2 == 0 {
		goto n
	}
	Fn5157(m, c, 1905, c)
	a = m.M
d:
	return l
f:
	t = j
	goto g
o:
	l = u
	goto b
c:
	z = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if z != 0 {
		k = z
		goto i
	}
	goto o
a:
	y = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if y != 0 {
		f = y
		goto j
	}
	goto c
k:
	A = 0
	goto l
e:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto e
n:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	R = base.B2i32(d == e&255)
	if d == e&255 {
		goto q
	}
	C = d
r:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	if d == e&255 {
		goto d
	}
	if d&1 != 0 {
		e = d
		goto m
	}
	goto p
q:
	C = 0
	goto r
}
func Fn5017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, d, F, G, H, ao, ap, g, aq, ar, as, c, I, h, J int32
	var at, K, w, L, N, O, au, P, av, i, Q, x, R, aw, j, ax int32
	var S, k, T, l, n, ay, o, y, U, z, V, W, az, aA, A, aB int32
	var X, aC, Y, Z, p, aa, aD, ab, e, B, ac, ad, ae, aE, af, aF int32
	var q, ag, C, ah, aG, r, aH, ai, s, aj, t, u, aI, v, D, ak int32
	var E, al, am, aJ, aK, f int32
	_, _, _, _, _, _ = av, ax, ay, aF, aH, aI
	an = m.G0
	b = an - 32
	m.G0 = b
	if l1 == 0 {
		goto f
	}
	if l2 != 1 {
		goto f
	}
	if l3 == 0 {
		H = l1
		goto h
	}
f:
	d = 0
	F = 1
	G = Fn4625(m, l1, l2, d, l3, 19660220, F, F, d, d, b+12)
	a = m.M
	if G == d {
		f = d
		goto a
	}
	H = G
h:
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	ap = m.G0
	g = ap - 16
	m.G0 = g
	aq = Fn1789(m, ao, g+12)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ar == 0 {
		c = aq
		goto i
	}
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, as, 16788227)
	a = m.M
	c = -1
i:
	m.G0 = g + 16
	if c == -1 {
		goto j
	}
	I = l0 + 28
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	J = l0 + 24
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	K = b + 16
	w = *(*int32)(unsafe.Add(a, uint32(K)))
	if w != 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if c < L {
		goto l
	}
	N = c
m:
	O = N + L
	au = *(*int32)(unsafe.Add(a, uint32(b+24)))
	P = Fn2580(m, O, au)
	a = m.M
	if P != 0 {
		l = P
		n = O
		goto b
	}
	av = Fn4493(m)
	a = m.M
	o = -1
d:
	if o != -1 {
		goto n
	}
	f = 0
a:
	m.G0 = b + 32
	return f
g:
	f = 19619644
	goto a
j:
	A = 0
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, uint32(aB+88)))
	if X == A {
		Y = A
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = aC
o:
	if Y != 0 {
		f = A
		goto a
	}
	Z = l0 + 28
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	aa = l0 + 24
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	ab = b + 16
	e = -1
	B = *(*int32)(unsafe.Add(a, uint32(ab)))
	if B != 0 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if e < ac {
		goto q
	}
	ad = e
r:
	ae = ad + ac
	aE = *(*int32)(unsafe.Add(a, uint32(b+24)))
	af = Fn2580(m, ae, aE)
	a = m.M
	if af != 0 {
		t = af
		u = ae
		goto c
	}
	aF = Fn4493(m)
	a = m.M
	v = -1
e:
	if v != -1 {
		goto s
	}
	f = 0
	goto a
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(J))) = y
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(I))) = U
	if U <= h {
		goto t
	}
	z = y + h<<2
	V = h
u:
	*(*int32)(unsafe.Add(a, uint32(z))) = -111
	W = V + 1
	az = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if W < az {
		z = z + 4
		V = W
		goto u
	}
t:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(y+c<<2))) = aA
	goto g
v:
	ay = Fn4493(m)
	a = m.M
	o = -1
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(K))) = l
	*(*int32)(unsafe.Add(a, uint32(b+20))) = n
	o = 0
	goto d
k:
	i = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if c < i {
		l = w
		n = i
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+24)))
	x = Q * i
	R = i << 1
	if c < R {
		j = R
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+28)))
	j = aw + c
w:
	if -1 < x {
		goto x
	}
	ax = Fn4493(m)
	a = m.M
	o = -1
	goto d
l:
	N = 0
	goto m
x:
	S = j * Q
	k = Fn2581(m, w, S)
	a = m.M
	if k == 0 {
		goto v
	}
	T = S - x
	if T == 0 {
		l = k
		n = j
		goto b
	}
	base.MemoryFill(m, k+x, int32(0), T)
	l = k
	n = j
	goto b
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aa))) = D
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ak
	if ak <= p {
		goto y
	}
	E = D + p<<2
	al = p
z:
	*(*int32)(unsafe.Add(a, uint32(E))) = -111
	am = al + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if am < aJ {
		E = E + 4
		al = am
		goto z
	}
y:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(D+-4))) = aK
	goto g
A:
	aI = Fn4493(m)
	a = m.M
	v = -1
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(ab))) = t
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u
	v = 0
	goto e
p:
	q = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if e < q {
		t = B
		u = q
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+24)))
	C = ag * q
	ah = q << 1
	if e < ah {
		r = ah
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+28)))
	r = aG + e
B:
	if -1 < C {
		goto C
	}
	aH = Fn4493(m)
	a = m.M
	v = -1
	goto e
q:
	ad = 0
	goto r
C:
	ai = r * ag
	s = Fn2581(m, B, ai)
	a = m.M
	if s == 0 {
		goto A
	}
	aj = ai - C
	if aj == 0 {
		t = s
		u = r
		goto c
	}
	base.MemoryFill(m, s+C, int32(0), aj)
	t = s
	u = r
	goto c
}
func Fn5044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, Z, j, e, o, aa, ab, k, ac, g, ad, p, ae, q, af, r int32
	var h, s, t, l, ag, ah, u, v, ai, n, w, x, aj, ak, y, z int32
	var A, al, B, b, C, D, c, am, E, an, ao, F, ap, G, aq, H int32
	var ar, I, as, J, at, K, au, L, av, N, aw, O, ax, P, ay, Q int32
	var az, R, aA, S, aB, T, U, V, W, aC, d, X, Y, f int32
	i = 0
	Z = m.G0
	j = 16
	e = Z - j
	m.G0 = e
	o = -1
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = m.G0
	k = ab - j
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	ac = Fn5582(m, aa, 16913276, i, i)
	a = m.M
	m.G0 = k + j
	if ac < 0 {
		f = o
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[70]))))
	if ad == 4 {
		goto d
	}
	p = 0
	ae = Fn5066(m, g+114053, 1895, p)
	a = m.M
	if ae < p {
		f = o
		goto b
	}
d:
	q = l0 + 76
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l1
	r = l0 + 84
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if l2 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < s {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = s + 1
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = 0
	ag = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[71]))) = base.B2i32(l1 != l) - base.B2i32(af != l) + ag
	*(*int32)(unsafe.Add(a, uint32(r))) = l2
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	if ah != 0 {
		goto e
	}
	u = l
f:
	v = Fn4952(m, 7, u)
	a = m.M
	if v != 0 {
		d = v
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	if ai != 0 {
		goto g
	}
	d = 0
a:
	if h == 0 {
		f = d
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		f = d
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		f = d
		goto b
	}
	Fn2323(m, h)
	a = m.M
	f = d
b:
	m.G0 = e + 16
	return f
e:
	u = 27823
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if n == 0 {
		d = 0
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if w == 0 {
		d = 0
		goto a
	}
	x = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(w+25))))
	if aj == x {
		d = x
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	z = ak & -2
	A = e + 12
	al = m.G0
	B = al - 16
	m.G0 = B
	b = *(*int32)(unsafe.Add(a, uint32(z+112)))
	if b != 0 {
		goto h
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	U = C
i:
	m.G0 = B + 16
	if !(0 <= U) {
		d = -1
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if V&64 != 0 {
		d = y
		goto a
	}
	W = V | 64
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = W
	aC = Fn4953(m, z, 7, W)
	a = m.M
	d = aC
	goto a
h:
	D = 0
	c = 128
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if c&am != 0 {
		goto j
	}
	E = D
k:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if c&ao != 0 {
		goto l
	}
	F = 0
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if c&ap != 0 {
		goto n
	}
	G = 0
o:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if c&aq != 0 {
		goto p
	}
	H = 0
q:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	if c&ar != 0 {
		goto r
	}
	I = 0
s:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if c&as != 0 {
		goto t
	}
	J = 0
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	if c&at != 0 {
		goto v
	}
	K = 0
w:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if c&au != 0 {
		goto x
	}
	L = 0
y:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	if c&av != 0 {
		goto z
	}
	N = 0
A:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if c&aw != 0 {
		goto B
	}
	O = 0
C:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	if c&ax != 0 {
		goto D
	}
	P = 0
E:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if c&ay != 0 {
		goto F
	}
	Q = 0
G:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	if c&az != 0 {
		goto H
	}
	R = 0
I:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if c&aA != 0 {
		goto J
	}
	S = 0
K:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	if c&aB != 0 {
		goto L
	}
	T = 0
M:
	*(*int32)(unsafe.Add(a, uint32(A))) = E | int32(uint32(an)>>7)&1 | F | G | H | I | J | K | L | N | O | P | Q | R | S | T
	U = D
	goto i
j:
	E = 2
	goto k
l:
	F = 4
	goto m
n:
	G = 8
	goto o
p:
	H = 16
	goto q
r:
	I = 32
	goto s
t:
	J = 64
	goto u
v:
	K = 128
	goto w
x:
	L = 256
	goto y
z:
	N = 512
	goto A
B:
	O = 1024
	goto C
D:
	P = 2048
	goto E
F:
	Q = 4096
	goto G
H:
	R = 8192
	goto I
J:
	S = 16384
	goto K
L:
	T = 32768
	goto M
}
func Fn5119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, ag, C, ah, t, i, u, v, D, E, ai, F, j, w, x int32
	var G, H, aj, k, n, I, ak, al, am, d, an, ao, ap, aq, ar, as int32
	var at, o, J, K, c, L, au, av, aw, ax, ay, p, N, q, r, az int32
	var aA, O, e, P, Q, R, S, y, T, aB, U, aC, z, V, aD, l int32
	var aE, aF, aG, aH, A, W, X, aI, aJ, aK, s, aL, Y, aM, aN, aO int32
	var f, B, Z, aa, ab, g, ac, ad, h int32
	var ae int64
	_, _, _ = as, ay, aH
	af = m.G0
	b = af - 64
	m.G0 = b
	if l3 == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	t = ag + l2
f:
	i = 0
	u = 1
	v = Fn4625(m, l1, l2, i, l3, 19660828, u, u, i, i, b+20)
	a = m.M
	if v == i {
		h = i
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if t == 1 {
		j = D
		w = u
		goto g
	}
	E = 0
	ai = *(*int32)(unsafe.Add(a, uint32(v+4)))
	F = Fn2345(m, ai)
	a = m.M
	if F < E {
		h = E
		goto a
	}
	j = D
	w = F
g:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	G = 16
	H = b + G
	aj = m.G0
	k = aj - G
	m.G0 = k
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if j == x {
		goto k
	}
	d = Fn2349(m, j, 19719520)
	a = m.M
	if d != 0 {
		goto l
	}
	c = 0
b:
	m.G0 = k + 16
	if c == 0 {
		h = x
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if au&8 != 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(L+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	ay = Fn4454(m, ax, 16830630, b)
	a = m.M
	g = aw
d:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		h = g
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		h = g
		goto a
	}
	Fn2323(m, c)
	a = m.M
	h = g
a:
	m.G0 = b + 64
	return h
j:
	if l1 == 0 {
		t = l2
		goto f
	}
	C = 1
	if l2 != C {
		t = l2
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = ah
	w = C
	goto g
k:
	I = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if I == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if ak != 0 {
		c = 0
		goto b
	}
n:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4466(m, n, am, 16896653)
	a = m.M
	c = al
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = H
	an = Fn2373(m, d)
	a = m.M
	if an != 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	as = Fn4459(m, n, ar, 16904163, k)
	a = m.M
	o = aq
p:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		c = o
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		c = o
		goto b
	}
	Fn2323(m, d)
	a = m.M
	c = o
	goto b
o:
	at = Fn910(m, n, d, 16874214, H)
	a = m.M
	o = at
	goto p
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ae
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	N = 0
	q = *(*int32)(unsafe.Add(a, _consts[16]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	if r == N {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22]))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[23]))) = aA + -1
	Fn2386(m, r)
	a = m.M
	e = r
r:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	P = *(*int32)(unsafe.Add(a, _consts[16]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	y = e + -8
	*(*int32)(unsafe.Add(a, uint32(S))) = y
	T = e + -4
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | aB&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = p
	*(*int32)(unsafe.Add(a, uint32(e+8))) = p
	U = P + 3824
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aC + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = y
	z = e
s:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	if z == 0 {
		g = p
		goto d
	}
	V = b + 28
	aD = m.G0
	l = aD - 16
	m.G0 = l
	aE = Fn4469(m)
	a = m.M
	if aE == 0 {
		goto t
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[65]))
	aH = Fn9501(m, 17033078, 41, 1, aG)
	a = m.M
	f = aF
c:
	m.G0 = l + 16
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aa
	if aa != 0 {
		goto h
	}
	Fn2323(m, B)
	a = m.M
h:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ab == 0 {
		g = f
		goto d
	}
	Fn2582(m, ab)
	a = m.M
	g = f
	goto d
u:
	z = N
	goto s
q:
	O = Fn4588(m, 19608672)
	a = m.M
	if O == 0 {
		goto u
	}
	e = O
	goto r
t:
	A = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if A == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if W == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = W - A
	X = 0
	aI = Fn5583(m, 16821989, 17031088, l)
	a = m.M
	if !(X <= aI) {
		f = X
		goto c
	}
e:
	Y = Fn5100(m, V)
	a = m.M
	if Y != 0 {
		f = Y
		goto c
	}
	aM = Fn4469(m)
	a = m.M
	if aM != 0 {
		f = 0
		goto c
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aO, 16796485)
	a = m.M
	f = aN
	goto c
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if aJ != 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if aK == 0 {
		goto e
	}
v:
	s = 0
	aL = Fn5583(m, 16931719, s, s)
	a = m.M
	if aL < s {
		f = s
		goto c
	}
	goto e
	goto e
}
func Fn5215(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, W, c, X, j, g, v, h, k, Y, Z, l, w, n, o, aa int32
	var x, ab, y, d, p, ac, z, ad, A, B, C, D, ae, af, E, ag int32
	var F, G, H, I, ah, ai, J, aj, K, L, N, O, ak, al, P, am int32
	var q, an, r, i, Q, b, ao, R, e, S, ap, T, aq, s, ar, as int32
	var at, au, av, U, t, aw, ax, u, V int32
	_, _, _, _, _, _, _, _ = af, ai, al, am, an, at, aw, ax
	f = 0
	W = m.G0
	c = W - 16
	m.G0 = c
	X = Fn9404(m, f, f)
	a = m.M
	j = Fn2584(m, X)
	a = m.M
	if j == f {
		V = f
		goto k
	}
	g = 16965623
	Fn9261(m)
	a = m.M
	v = Fn9533(m, g, 61)
	a = m.M
	if v != g {
		goto l
	}
	p = 0
m:
	if p == 0 {
		goto n
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ac != 0 {
		goto b
	}
n:
	z = 0
	ad = Fn9404(m, z, 16980465)
	a = m.M
	if ad == z {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[72]))
	if A != 0 {
		C = A
		goto o
	}
	B = 19950300
	*(*int32)(unsafe.Add(a, _consts[72])) = B
	C = B
o:
	D = Fn9398(m, 14, C)
	a = m.M
	if D == 0 {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ae == 0 {
		goto d
	}
	q = 17278240
e:
	an = Fn9404(m, 6, 17038680)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, _consts[73])) = -1
	i = 16970470
	Q = Fn9533(m, i, 61)
	a = m.M
	if Q == i {
		goto p
	}
	b = Q - i
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))))
	if ao == 0 {
		goto q
	}
p:
	*(*int32)(unsafe.Add(a, _consts[6])) = 28
	s = -1
f:
	if s == 0 {
		goto r
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[65]))
	at = Fn9501(m, 17034142, 51, 1, as)
	a = m.M
	u = ar
g:
	Fn2578(m, j)
	a = m.M
	V = u
k:
	m.G0 = c + 16
	return V
b:
	P = 0
	am = Fn9404(m, P, j)
	a = m.M
	u = P
	goto g
l:
	h = 0
	k = v - g
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[75]))))
	if Y != 0 {
		d = h
		goto a
	}
	Z = 0
	l = *(*int32)(unsafe.Add(a, _consts[76]))
	if l == Z {
		d = h
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if w == 0 {
		d = h
		goto a
	}
	n = w
	o = l + 4
s:
	aa = Fn9542(m, g, n, k)
	a = m.M
	if aa != 0 {
		goto t
	}
	x = n + k
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ab == 61 {
		goto u
	}
t:
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if y != 0 {
		n = y
		o = o + 4
		goto s
	}
	d = h
a:
	p = d
	goto m
u:
	d = x + 1
	goto a
c:
	E = 0
	ag = Fn9404(m, E, 16980308)
	a = m.M
	if ag == E {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[72]))
	if F != 0 {
		H = F
		goto v
	}
	G = 19950300
	*(*int32)(unsafe.Add(a, _consts[72])) = G
	H = G
v:
	I = Fn9398(m, 14, H)
	a = m.M
	if I == 0 {
		goto i
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ah == 0 {
		goto i
	}
	q = 17278244
	goto e
d:
	af = Fn9404(m, 0, 17038680)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[73])) = -1
	goto c
h:
	J = 0
	aj = Fn9404(m, J, 16980467)
	a = m.M
	if aj == J {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[72]))
	if K != 0 {
		N = K
		goto w
	}
	L = 19950300
	*(*int32)(unsafe.Add(a, _consts[72])) = L
	N = L
w:
	O = Fn9398(m, 14, N)
	a = m.M
	if O == 0 {
		goto j
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ak == 0 {
		goto j
	}
	q = 17278248
	goto e
i:
	ai = Fn9404(m, 0, 17038680)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[73])) = -1
	goto h
j:
	al = Fn9404(m, 0, 17038680)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[73])) = -1
	goto b
r:
	if l0 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = r
		au = *(*int32)(unsafe.Add(a, _consts[65]))
		av = m.G0
		U = 16
		t = av - U
		m.G0 = t
		*(*int32)(unsafe.Add(a, uint32(t)+12)) = c
		aw = Fn9572(m, au, 17278256, c)
		a = m.M
		m.G0 = t + U
	}
	ax = Fn9404(m, 6, 17038680)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[73])) = -1
	u = 1
	goto g
q:
	R = Fn9540(m, r)
	a = m.M
	e = Fn9577(m, b+R+2)
	a = m.M
	if e == 0 {
		s = -1
		goto f
	}
	if b == 0 {
		goto x
	}
	base.MemoryCopy(m, e, i, b)
x:
	S = e + b
	ap = 61
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(ap)
	T = R + 1
	if T == 0 {
		goto y
	}
	base.MemoryCopy(m, S+1, r, T)
y:
	aq = Fn9307(m, e, b, e)
	a = m.M
	s = aq
	goto f
}
func Fn5217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, N, O, P, e, Q, R, d, S, T, U, V, W, X, Y int32
	var Z, k, aa, ab, l, n, o, p, q, r, s, t, u, ac, ad, ae int32
	var af, ag, v, ah, ai, w, aj, c, f, g, x, h, ak, y, i, j int32
	var al, am, an, ao, ap, z, aq, A, B, ar, C, as, D, at, E int32
	var au, av, F, aw, ax, G, ay, az, aA, H, aB, aC, aD, aE, I, J int64
	var aF, aG, K int64
	_ = ar
	L = m.G0
	b = L - 80
	m.G0 = b
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16965301
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16783280
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 80
	return
c:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if N != 0 {
		goto d
	}
	O = 0
	P = 1
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(P)
	e = b + 24
	Q = 19665168
	R = m.G0
	d = R - 16
	m.G0 = d
	S = *(*int32)(unsafe.Add(a, _consts[93]))
	T = *(*int32)(unsafe.Add(a, _consts[94]))
	U = *(*int32)(unsafe.Add(a, _consts[95]))
	V = *(*int32)(unsafe.Add(a, _consts[96]))
	W = *(*int32)(unsafe.Add(a, _consts[97]))
	if W == O {
		goto e
	}
	base.MemoryCopy(m, Q, int32(17278496), int32(182168))
	*(*int64)(unsafe.Add(a, _consts[98])) = 8750607829840520312
e:
	Fn5450(m, d, 19674472)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X == 0 {
		goto f
	}
	au = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e))) = av
g:
	m.G0 = d + 16
	aw = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = k
		ax = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ax
		aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa
		goto a
	}
d:
	ab = *(*int32)(unsafe.Add(a, _consts[78]))
	if ab == 0 {
		goto h
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[94])) = T
	*(*int32)(unsafe.Add(a, _consts[95])) = U
	*(*int32)(unsafe.Add(a, _consts[96])) = V
	Fn5185(m, 19670984)
	a = m.M
	Y = Fn5698(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[93])) = S
	*(*int32)(unsafe.Add(a, _consts[99])) = Y
	*(*int32)(unsafe.Add(a, _consts[97])) = 1
	F = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = F
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = F
	goto g
h:
	l = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = l
	n = b + 8
	o = 24
	p = b + o
	q = b + 40
	*(*int64)(unsafe.Add(a, uint32(q))) = -4294967295
	r = b + 48
	*(*int64)(unsafe.Add(a, uint32(r))) = -1
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
	s = b + 56
	*(*int64)(unsafe.Add(a, uint32(s))) = 4294967295
	t = b + 28
	*(*int64)(unsafe.Add(a, uint32(t))) = 1
	E = 36
	u = b + E
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	ay = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(q))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1+o)))
	*(*int64)(unsafe.Add(a, uint32(r))) = az
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	aA = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(t))) = aA
	ae = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	*(*int32)(unsafe.Add(a, uint32(b+60))) = af
	H = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(n))) = H
	aB = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = v
		aC = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aC
		ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah
		goto a
	}
	Fn5193(m, b+8, b+24, l2)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = w
		aE = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aE
		aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aj
		goto a
	}
	c = b + 8
	f = *(*int32)(unsafe.Add(a, uint32(b+60)))
	g = *(*int32)(unsafe.Add(a, uint32(b+52)))
	x = *(*int32)(unsafe.Add(a, uint32(b+48)))
	h = *(*int32)(unsafe.Add(a, uint32(b+44)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+56)))
	y = *(*int32)(unsafe.Add(a, uint32(b+40)))
	i = *(*int32)(unsafe.Add(a, uint32(b+36)))
	j = *(*int32)(unsafe.Add(a, uint32(b+32)))
	al = *(*int32)(unsafe.Add(a, uint32(b+28)))
	am = *(*int32)(unsafe.Add(a, uint32(b+24)))
	an = Fn5211(m)
	a = m.M
	if an == 0 {
		goto i
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(c))) = I
b:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	aG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aG
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at
	goto a
i:
	if f == 0 {
		goto k
	}
	ao = Fn2558(m, f)
	a = m.M
	if !(-1 < ao) {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16837853
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16889887
		*(*int32)(unsafe.Add(a, uint32(c))) = 1
		goto b
	}
k:
	if j < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = j
l:
	if i < 0 {
		goto m
	}
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = base.B2i32(i == ap)
m:
	if g < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = g
n:
	if y != 0 {
		goto o
	}
	C = h
p:
	*(*int32)(unsafe.Add(a, _consts[83])) = ak
	*(*int32)(unsafe.Add(a, _consts[84])) = y
	*(*int32)(unsafe.Add(a, _consts[85])) = i
	*(*int32)(unsafe.Add(a, _consts[86])) = j
	*(*int32)(unsafe.Add(a, _consts[87])) = al
	*(*int32)(unsafe.Add(a, _consts[88])) = am
	*(*int32)(unsafe.Add(a, _consts[89])) = f
	*(*int32)(unsafe.Add(a, _consts[90])) = g
	*(*int32)(unsafe.Add(a, _consts[91])) = x
	*(*int32)(unsafe.Add(a, _consts[92])) = C
	J = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = J
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = J
	goto b
o:
	z = 0
	if h == z {
		B = z
		goto q
	}
	aq = Fn5215(m, x)
	a = m.M
	if aq != 0 {
		goto r
	}
	A = 0
s:
	B = A
q:
	ar = Fn5216(m, 0)
	a = m.M
	C = B
	goto p
r:
	A = h
	goto s
j:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	*(*int64)(unsafe.Add(a, _consts[79])) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	goto a
}
func Fn5396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aA, j, aB, aC, aD, f, D, aE, E, F, x, g, k, G, H, y int32
	var l, z, I, J, i, K, L, N, O, P, b, aF, aG, Q, R, S int32
	var o, T, U, V, W, X, aH, Y, p, Z, aa, A, e, ab, ac, ad int32
	var ae, B, af, aI, ag, aJ, h, ah, aK, ai, q, aj, ak, aL, al, aM int32
	var am, r, an, ao, aN, c, n, ap, aO, aP, d, aQ, aR, aS, aT, C int32
	var aU, aV, aq, aW, aX, aY, aZ, a0, a1, a2, a3, ar, a4, a5, a6, as int32
	var at, s, a7, t, u, au, av, v, aw, a8, ax, w, ay, az int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aE, aO, aQ, aS, aT, aU, aW, aX, aY, a1, a2, a3, a4, a6
	aA = m.G0
	j = aA - 16
	m.G0 = j
	if l3 == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+84)))
	if aC&1073741824 == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if aD != 19851308 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if f == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 1
l:
	if f != 0 {
		goto p
	}
	aE = Fn1183(m, l2, l3)
	a = m.M
c:
	x = 0
	g = Fn3310(m, 16873147)
	a = m.M
	if g == x {
		b = x
		goto d
	}
	k = Fn3310(m, 16863940)
	a = m.M
	if k != 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		b = x
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	y = 0
	if H == y {
		P = y
		goto m
	}
	b = y
d:
	if b == 0 {
		goto e
	}
	if b != 0 {
		goto r
	}
	Q = 0
s:
	if Q != 0 {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	X = 0
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = aH + 88
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	if p == X {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto g
	}
	Fn2323(m, p)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l0
	A = 0
	e = Fn2863(m, 19634640, A)
	a = m.M
	if e == A {
		h = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(e+20))) = e + 32
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 0
	ab = *(*int32)(unsafe.Add(a, _consts[16]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	B = e + -8
	*(*int32)(unsafe.Add(a, uint32(ae))) = B
	af = e + -4
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | aI&3
	ag = ab + 3824
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = B
	h = e
u:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	if h != 0 {
		goto f
	}
	ah = 0
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = aK + 88
	q = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	if q == ah {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto f
	}
	Fn2323(m, q)
	a = m.M
f:
	aL = Fn5397(m, j+8, l2)
	a = m.M
	if -1 < aL {
		goto v
	}
	al = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	am = aM + 88
	r = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al
	if r == al {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto h
	}
	Fn2323(m, r)
	a = m.M
h:
	aN = m.G0
	c = aN - 80
	m.G0 = c
	if uint32(l2) < 256 {
		goto a
	}
	if l2 == -842150451 {
		goto a
	}
	if l2 == -572662307 {
		goto a
	}
	if l2 == -33686019 {
		goto a
	}
	if 4294967039 < uint32(l2) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if uint32(n) < 256 {
		goto a
	}
	if n == -842150451 {
		goto a
	}
	if n == -572662307 {
		goto a
	}
	if n == -33686019 {
		goto a
	}
	if uint32(n) < 4294967040 {
		goto w
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	ap = *(*int32)(unsafe.Add(a, _consts[65]))
	aO = Fn9489(m, ap, 17035940, c)
	a = m.M
	ar = ap
x:
	a4 = Fn9475(m, ar)
	a = m.M
	m.G0 = c + 80
	a5 = *(*int32)(unsafe.Add(a, _consts[65]))
	a6 = Fn9501(m, 17033923, 16, 1, a5)
	a = m.M
v:
	if h == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto i
	}
	Fn2323(m, h)
	a = m.M
i:
	s = 0
	a7 = m.G0
	t = a7 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l0
	u = Fn920(m, 19712252, t+12, -2147483647, s)
	a = m.M
	if u != 0 {
		goto y
	}
	v = -1
j:
	m.G0 = t + 16
	if -1 < v {
		goto b
	}
	aw = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = a8 + 88
	w = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	if w == aw {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto b
	}
	Fn2323(m, w)
	a = m.M
b:
	m.G0 = j + 16
	return
p:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
	goto c
m:
	Fn2323(m, g)
	a = m.M
	b = P
	goto d
q:
	l = Fn4799(m, g)
	a = m.M
	if l != 0 {
		goto z
	}
	i = 0
k:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto n
	}
	Fn2323(m, k)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		b = i
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		b = i
		goto d
	}
	P = i
	goto m
z:
	z = Fn2349(m, l, k)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		i = z
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		i = z
		goto k
	}
	Fn2323(m, l)
	a = m.M
	i = z
	goto k
t:
	o = Fn903(m, b, l2)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto o
	}
	Fn2323(m, b)
	a = m.M
o:
	if o == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto b
	}
	Fn2323(m, o)
	a = m.M
	goto b
r:
	aF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+64)))
	Q = base.B2i32(aG != 0)
	goto s
w:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	aP = 0
	d = *(*int32)(unsafe.Add(a, _consts[65]))
	aQ = Fn9489(m, d, 17034038, c+64)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aR
	aS = Fn9489(m, d, 17035056, c+48)
	a = m.M
	aT = Fn9475(m, d)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	aU = Fn9489(m, d, 17034060, c+32)
	a = m.M
	if C == aP {
		aq = 16965554
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C+12)))
	aq = aV
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
	aW = Fn9489(m, d, 17033830, c+16)
	a = m.M
	aX = Fn9501(m, 17032190, 18, 1, d)
	a = m.M
	aY = Fn9475(m, d)
	a = m.M
	aZ = Fn5348(m)
	a = m.M
	a0 = Fn4477(m)
	a = m.M
	a1 = Fn2332(m, l2, d, 0)
	a = m.M
	a2 = Fn9475(m, d)
	a = m.M
	Fn4456(m, a0)
	a = m.M
	Fn5351(m, aZ)
	a = m.M
	a3 = Fn9492(m, 10, d)
	a = m.M
	ar = d
	goto x
y:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		v = s
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		v = s
		goto j
	}
	Fn2323(m, u)
	a = m.M
	v = s
	goto j
}
func Fn5428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, b, al, x, am, y, an, f, ao, ap, z, A, e, B, aq, C int32
	var s, ar, D, E, F, G, as, H, at, I, J, au, av, K, aw, L int32
	var ax, ay, N, az, O, aA, P, Q, aB, R, aC, S, aD, T, U, i int32
	var t, V, aE, g int32
	var aF, W, j, X, Y, h, Z int64
	var aa, ab, c, k, l, ac, n, ad, ae, u, o, p, q, af, r, ag float64
	var ah, v, ai, aj, d, w float64
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(al+48)))
	if x != 0 {
		goto n
	}
	y = 0
o:
	if y == 0 {
		goto p
	}
	an = m.G0
	f = an - 16
	m.G0 = f
	if l0 != 0 {
		goto q
	}
	Fn4503(m, 16937622, 1591)
	a = m.M
	j = -1
f:
	m.G0 = f + 16
	if j != -1 {
		goto r
	}
	G = 0
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(as+88)))
	if H == G {
		I = G
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = at
s:
	if I == 0 {
		goto g
	}
	J = 0
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(av+88)))
	if K == J {
		L = J
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = aw
t:
	ax = Fn4470(m, L, au)
	a = m.M
	if ax == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ay, 16800907)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(l1))) = -1
	N = 0
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(az+88)))
	if O == N {
		P = N
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = aA
u:
	if P == 0 {
		goto d
	}
	g = -1
a:
	m.G0 = b + 32
	return g
d:
	g = 0
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l1))) = j
	goto d
p:
	aa = Fn1450(m, l0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = aa
	if base.F64_ne(aa, float64(-1)) != 0 {
		goto v
	}
	Q = 0
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, uint32(aB+88)))
	if R == Q {
		S = Q
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = aC
w:
	if S != 0 {
		g = -1
		goto a
	}
v:
	ab = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_eq(ab, ab) != 0 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aD, 17008344)
	a = m.M
	g = -1
	goto a
n:
	am = *(*int32)(unsafe.Add(a, uint32(x+132)))
	y = base.B2i32(am != 0)
	goto o
q:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+84)))
	z = ap & 16777216
	if z != 0 {
		e = l0
		goto h
	}
	A = Fn509(m, l0)
	a = m.M
	if A != 0 {
		e = A
		goto h
	}
	j = -1
	goto f
h:
	B = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 15 < uint32(B) {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_s(aq * (1 - B&3))
	D = 0
z:
	if z != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	aF = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if D != 0 {
		goto A
	}
	W = aF
B:
	j = W
	goto f
y:
	C = 8
	s = 1
	ar = Fn1805(m, e, f+C, C, s, s, s)
	a = m.M
	D = int32(uint32(ar) >> 31)
	goto z
A:
	W = -1
	goto B
x:
	c = *(*float64)(unsafe.Add(a, uint32(b)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = c
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+24))
	if base.F64_ge(c, float64(0)) != 0 {
		goto F
	}
	aj = base.F64_floor(ai)
G:
	d = aj
b:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = d
	i = b + 8
	h = base.I64_reinterpret_f64(d)
	t = base.I32_wrap_i64(int64(uint64(h)>>52)) & 2047
	V = t + -1023
	if uint32(t) < 1075 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(i))) = d
	if h&4503599627370495 == 0 {
		goto c
	}
	if V == 1024 {
		goto i
	}
c:
	w = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_ge(w, float64(-9.223372036854776e+18)) == 0 {
		goto I
	}
	if base.F64_lt(w, float64(9.223372036854776e+18)) != 0 {
		goto J
	}
I:
	aE = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aE, 16800907)
	a = m.M
	g = -1
	goto a
C:
	d = base.F64_floor(c)
	goto b
D:
	d = base.F64_ceil(c)
	goto b
E:
	X = base.I64_reinterpret_f64(c)
	T = base.I32_wrap_i64(int64(uint64(X)>>52)) & 2047
	if 1074 < uint32(T) {
		ae = c
		goto j
	}
	if 1021 < uint32(T) {
		goto K
	}
	u = base.F64_mul(c, float64(0))
L:
	if base.F64_ne(base.F64_abs(base.F64_sub(c, u)), float64(0.5)) != 0 {
		d = u
		goto b
	}
	o = base.F64_mul(c, float64(0.5))
	Y = base.I64_reinterpret_f64(o)
	U = base.I32_wrap_i64(int64(uint64(Y)>>52)) & 2047
	if 1074 < uint32(U) {
		ah = o
		goto k
	}
	if 1021 < uint32(U) {
		goto M
	}
	v = base.F64_mul(o, float64(0))
N:
	d = base.F64_add(v, v)
	goto b
j:
	u = ae
	goto L
K:
	k = base.F64_abs(c)
	l = base.F64_sub(base.F64_add(base.F64_add(k, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), k)
	if base.F64_gt(l, float64(0.5)) == 0 {
		goto O
	}
	n = base.F64_add(base.F64_add(k, l), float64(-1))
l:
	if X < 0 {
		goto P
	}
	ad = n
Q:
	ae = ad
	goto j
O:
	ac = base.F64_add(k, l)
	if base.F64_le(l, float64(-0.5)) == 0 {
		n = ac
		goto l
	}
	n = base.F64_add(ac, float64(1))
	goto l
P:
	ad = base.F64_neg(n)
	goto Q
k:
	v = ah
	goto N
M:
	p = base.F64_abs(o)
	q = base.F64_sub(base.F64_add(base.F64_add(p, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), p)
	if base.F64_gt(q, float64(0.5)) == 0 {
		goto R
	}
	r = base.F64_add(base.F64_add(p, q), float64(-1))
m:
	if Y < 0 {
		goto S
	}
	ag = r
T:
	ah = ag
	goto k
R:
	af = base.F64_add(p, q)
	if base.F64_le(q, float64(-0.5)) == 0 {
		r = af
		goto m
	}
	r = base.F64_add(af, float64(1))
	goto m
S:
	ag = base.F64_neg(r)
	goto T
F:
	aj = base.F64_ceil(ai)
	goto G
i:
	goto c
H:
	if !(1022 < uint32(t)) {
		*(*int64)(unsafe.Add(a, uint32(i))) = h & int64(-9223372036854775807-1)
		goto c
	}
	Z = base.I64_extend_i32_u(V)
	if h<<(uint(Z)%64)&4503599627370495 == 0 {
		*(*float64)(unsafe.Add(a, uint32(i))) = d
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = int64(-4503599627370496) >> (uint(Z) % 64) & h
	goto i
J:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_trunc_sat_f64_s(w)
	goto d
}
func Fn5474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, d, ag, ah, ai, aj, h, ak, v, w, e, al, x, y, am, z int32
	var an, A, B, ao, C, r, D, E, ap, b, F, aq, f, G, H, j int32
	var s, I, ar, k, as, at, au, av, aw, ax, ay, J, az, aA, aB, aC int32
	var aD, aE, i, aF, K, L, g, aG, N, O, aH, P, aI, Q, R, aJ int32
	var S, t, T, U, aK, c, V, aL, W, X, l, n, Y, aM, o, aN int32
	var aO, aP, aQ, aR, aS, aT, Z, aa, ab, p, u, ac, aU, q, aV, aW int32
	var aX, aY, aZ, a0, a1, ad, a2, a3, a4, a5, ae, a6, a7 int32
	var a8, a9, ba int64
	_, _, _, _, _ = ao, ay, aJ, aT, a1
	af = m.G0
	d = af - 16
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ag != 19611248 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+6))))
	if ai != 1 {
		goto a
	}
	aj = m.G0
	h = aj - 16
	m.G0 = h
	ak = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if ak != 19646544 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	if v != -1 {
		E = v
		goto d
	}
j:
	w = Fn2347(m, l3)
	a = m.M
	if w != -1 {
		E = w
		goto d
	}
	e = Fn4477(m)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e+4)))
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	if al == x {
		goto k
	}
	Fn4456(m, e)
	a = m.M
	b = -1
b:
	m.G0 = h + 16
	if b == -3 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if aq == 19608144 {
		goto a
	}
l:
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	if b == -1 {
		goto m
	}
	if 65535 < uint32(b) {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	H = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if H != 0 {
		s = H
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	if j == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102]))) = j + 1
o:
	*(*int32)(unsafe.Add(a, uint32(G+8))) = j
	s = j
n:
	if 65534 < uint32(s+-1) {
		goto a
	}
	I = 2
	ar = m.G0
	k = ar - 16
	m.G0 = k
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&32 != 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, au, 16779191)
	a = m.M
e:
	m.G0 = k + 16
	*(*uint16)(unsafe.Add(a, uint32(l2+4))) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(l2+8))) = uint16(b)
	az = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(az)
	aA = 197
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aA)
f:
	m.G0 = d + 16
	return
a:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a5)
	ae = l2 + 2
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6&7<<1)+uint32(_consts[101]))))
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(a7)
	goto f
d:
	ap = Fn1934(m, l0, l3, E, d+12)
	a = m.M
	b = ap
	goto b
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if y != 19614240 {
		goto q
	}
	A = 17017318
	B = x
r:
	*(*int32)(unsafe.Add(a, uint32(h))) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	ao = Fn4454(m, B, A, h)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		b = -1
		goto b
	}
	r = -1
	D = C + r
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		b = r
		goto b
	}
	Fn2323(m, e)
	a = m.M
	b = r
	goto b
q:
	am = Fn2866(m, y, 19614240)
	a = m.M
	if am != 0 {
		goto s
	}
	z = 17017359
t:
	an = *(*int32)(unsafe.Add(a, _consts[11]))
	A = z
	B = an
	goto r
s:
	z = 17017318
	goto t
m:
	aB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aB != 19611248 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+6))))
	if aD != 1 {
		goto a
	}
	aE = m.G0
	i = aE - 16
	m.G0 = i
	aF = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if aF != 19646544 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	if K != -1 {
		U = K
		goto g
	}
u:
	L = Fn2347(m, l3)
	a = m.M
	if L != -1 {
		U = L
		goto g
	}
	g = Fn4477(m)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(g+4)))
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	if aG == N {
		goto v
	}
	Fn4456(m, g)
	a = m.M
	c = -1
c:
	m.G0 = i + 16
	if c == -3 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if aL == 19608144 {
		goto a
	}
w:
	if 65535 < uint32(c) {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	X = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if X != 0 {
		n = X
		goto x
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	if l == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102]))) = l + 1
y:
	*(*int32)(unsafe.Add(a, uint32(W+8))) = l
	n = l
x:
	if n == 0 {
		goto a
	}
	if 65535 < uint32(n) {
		goto a
	}
	Y = 2
	aM = m.G0
	o = aM - 16
	m.G0 = o
	aN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+87))))
	if aO&32 != 0 {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aP, 16779191)
	a = m.M
h:
	m.G0 = o + 16
	aa = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if ab != 0 {
		u = ab
		goto A
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	if p == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102]))) = p + 1
B:
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = p
	u = p
A:
	if uint32(u+-65536) < 4294901761 {
		goto a
	}
	ac = 2
	aU = m.G0
	q = aU - 16
	m.G0 = q
	aV = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+87))))
	if aW&32 != 0 {
		goto C
	}
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aX, 16779191)
	a = m.M
i:
	m.G0 = q + 16
	*(*uint16)(unsafe.Add(a, uint32(l2+6))) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(l2+4))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(l2+8))) = uint16(c)
	a2 = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(a2)
	a3 = 196
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a3)
	goto f
p:
	av = *(*int32)(unsafe.Add(a, _consts[16]))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[103])))
	if aw == 0 {
		*(*int32)(unsafe.Add(a, uint32(k))) = I
		ax = *(*int32)(unsafe.Add(a, _consts[0]))
		ay = Fn4454(m, ax, 16935095, k)
		a = m.M
		goto e
	}
	J = l0 + 16
	a8 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(J))) = a8 | int64(1)<<(uint(base.I64_extend_i32_u(I))%64)
	goto e
g:
	aK = Fn1934(m, l1, l3, U, d+12)
	a = m.M
	c = aK
	goto c
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if O != 19614240 {
		goto D
	}
	Q = 17017318
	R = N
E:
	*(*int32)(unsafe.Add(a, uint32(i))) = l3
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	aJ = Fn4454(m, R, Q, i)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		c = -1
		goto c
	}
	t = -1
	T = S + t
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		c = t
		goto c
	}
	Fn2323(m, g)
	a = m.M
	c = t
	goto c
D:
	aH = Fn2866(m, O, 19614240)
	a = m.M
	if aH != 0 {
		goto F
	}
	P = 17017359
G:
	aI = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = P
	R = aI
	goto E
F:
	P = 17017318
	goto G
z:
	aQ = *(*int32)(unsafe.Add(a, _consts[16]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[103])))
	if aR == 0 {
		*(*int32)(unsafe.Add(a, uint32(o))) = Y
		aS = *(*int32)(unsafe.Add(a, _consts[0]))
		aT = Fn4454(m, aS, 16935095, o)
		a = m.M
		goto h
	}
	Z = l0 + 16
	a9 = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = a9 | int64(1)<<(uint(base.I64_extend_i32_u(Y))%64)
	goto h
C:
	aY = *(*int32)(unsafe.Add(a, _consts[16]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[103])))
	if aZ == 0 {
		*(*int32)(unsafe.Add(a, uint32(q))) = ac
		a0 = *(*int32)(unsafe.Add(a, _consts[0]))
		a1 = Fn4454(m, a0, 16935095, q)
		a = m.M
		goto i
	}
	ad = l1 + 16
	ba = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = ba | int64(1)<<(uint(base.I64_extend_i32_u(ac))%64)
	goto i
}
func Fn5595(m *base.Module, l0 int32) {
	a := m.M
	var ao, ap, b, j, aq, ar, as, at, au, k, r, s, av, d, t, aw int32
	var ax, ay, C, D, f, az, E, F, aA, G, aB, H, I, aC, J, K int32
	var L, aD, i, N, O, P, l, n, u, g, aE, aF, Q, R, S, T int32
	var o, p, aG, aH, U, e, V, W, X, Y, v, Z, aI, aa, aJ, h int32
	var aK, w, aL, aM, x, aN, aO, aP, ab, ac, aQ, y, z, ad, ae, af int32
	var c, aR, aS, ag, aT, ah, A, aU, aV, B, ai, aj, ak, al, q, am int32
	var an, aW, aX int32
	_, _ = at, aC
	ao = 0
	ap = m.G0
	b = ap - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j == ao {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, _consts[104]))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+87))))
	if ar&16 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 19723964
	as = *(*int32)(unsafe.Add(a, _consts[11]))
	at = Fn4454(m, as, 17030080, b)
	a = m.M
a:
	ak = 0
	al = j + 88
	q = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	if q == ak {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto b
	}
	Fn2323(m, q)
	a = m.M
b:
	m.G0 = b + 16
	return
n:
	aW = *(*int32)(unsafe.Add(a, _consts[65]))
	aX = Fn9480(m, aW)
	a = m.M
	Fn5228(m, aX, 1, 16911029, 17018182, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	au = *(*int32)(unsafe.Add(a, uint32(j+8)))
	k = *(*int32)(unsafe.Add(a, uint32(au+3840)))
	if k != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
c:
	S = 0
	T = 0
	o = *(*int32)(unsafe.Add(a, _consts[16]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	if p == T {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22]))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[23]))) = aH + -1
	Fn2386(m, p)
	a = m.M
	e = p
r:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	V = *(*int32)(unsafe.Add(a, _consts[16]))
	W = *(*int32)(unsafe.Add(a, uint32(V+3836)))
	X = W + 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	v = e + -8
	*(*int32)(unsafe.Add(a, uint32(Y))) = v
	Z = e + -4
	aI = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y | aI&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = S
	*(*int32)(unsafe.Add(a, uint32(e+8))) = S
	aa = V + 3824
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	*(*int32)(unsafe.Add(a, uint32(X))) = v
	h = e
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if h == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j+8)))
	w = *(*int32)(unsafe.Add(a, uint32(aK+3840)))
	if w != 0 {
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4467(m, aL, 16899179)
	a = m.M
u:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ae
	if ae != 0 {
		goto a
	}
	Fn2323(m, z)
	a = m.M
	goto a
g:
	if l0 == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+84)))
	if aS&33554432 == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ag {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag + 1
v:
	aT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ah = c + 8
	A = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aT <= A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = A + 1
	aU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aU+A<<2))) = l0
	B = 0
i:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	if B == 0 {
		goto b
	}
	goto a
p:
	r = 19723964
	s = b + 12
	av = m.G0
	d = av - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if t == 19614240 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if aw&536870912 != 0 {
		goto d
	}
	ax = Fn2866(m, t, 19614240)
	a = m.M
	if ax != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
k:
	m.G0 = d + 16
	if u < 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+87))))
	if aF&2 != 0 {
		c = g
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
	goto c
d:
	ay = *(*int32)(unsafe.Add(a, _consts[104]))
	if ay != 19646544 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, _consts[105]))
	if C != -1 {
		L = C
		goto l
	}
x:
	D = Fn2347(m, r)
	a = m.M
	if D != -1 {
		L = D
		goto l
	}
	f = Fn4477(m)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(f+4)))
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	if az == E {
		goto y
	}
	Fn4456(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
	goto k
l:
	aD = Fn1934(m, k, r, L, d+12)
	a = m.M
	if aD != -3 {
		goto z
	}
	l = 0
	n = -1
f:
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	u = n
	goto k
y:
	F = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if F != 19614240 {
		goto A
	}
	H = 17017318
	I = E
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	aC = Fn4454(m, I, H, d)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
	goto e
A:
	aA = Fn2866(m, F, 19614240)
	a = m.M
	if aA != 0 {
		goto C
	}
	G = 17017359
D:
	aB = *(*int32)(unsafe.Add(a, _consts[11]))
	H = G
	I = aB
	goto B
C:
	G = 17017318
	goto D
z:
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i == 0 {
		N = 0
		l = N
		n = N
		goto f
	}
	O = 1
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		l = i
		n = O
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 1
	l = i
	n = O
	goto f
E:
	h = T
	goto s
q:
	U = Fn4588(m, 19608672)
	a = m.M
	if U == 0 {
		goto E
	}
	e = U
	goto r
F:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if af == 0 {
		goto a
	}
	c = af
	goto g
t:
	aM = 19723964
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x+87))))
	if aN&32 != 0 {
		goto G
	}
	if x == 19614240 {
		goto H
	}
	aO = Fn2866(m, x, 19614240)
	a = m.M
	if aO == 0 {
		goto I
	}
H:
	aP = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aP, 16789825)
	a = m.M
	y = -1
m:
	if y == 0 {
		goto F
	}
	goto u
G:
	ab = *(*int32)(unsafe.Add(a, _consts[106]))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = ab + 1
J:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ac + 1
K:
	aQ = Fn1946(m, w, aM, h)
	a = m.M
	y = aQ
	goto m
I:
	Fn4503(m, 16937485, 2799)
	a = m.M
	y = -1
	goto m
h:
	Fn4503(m, 16937432, 569)
	a = m.M
	B = -1
	goto i
w:
	aV = Fn1700(m, c, l0)
	a = m.M
	B = aV
	goto i
}
func Fn5620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, ad, b, q, x, ae, af, h, y, ag, ah, c, ai, aj, ak, al int32
	var am, an, ao, ap, j, aq, r, ar, d, s, as, at, au, z, A, e int32
	var av, B, C, aw, D, ax, E, F, ay, G, H, I, az, i, J, K int32
	var L, k, l, t, aA, aB, f, u, n, N, O, v, P, Q, R, S int32
	var o, T, U, w, aC, aD, g, V, W, X, Y, Z, p, aa, ab int32
	_, _, _, _ = am, ay, aB, aD
	ac = 0
	ad = m.G0
	b = ad - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	x = q + 88
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ac
	af = m.G0
	h = af - 48
	m.G0 = h
	y = h + 12
	Fn3245(m, y)
	a = m.M
	ag = Fn3325(m, y, l2, l3)
	a = m.M
	if -1 < ag {
		goto l
	}
	Fn3249(m, h+12)
	a = m.M
	c = 0
m:
	m.G0 = h + 48
	if c == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aj&16 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	am = Fn4454(m, al, 17030080, b)
	a = m.M
	v = ak
i:
	P = 1
	Q = v
o:
	R = 0
	S = q + 88
	o = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	if o == R {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto b
	}
	Fn2323(m, o)
	a = m.M
b:
	w = Fn3380(m, c, 0)
	a = m.M
	if w != 0 {
		aC = Fn9540(m, w)
		a = m.M
		aD = Fn9501(m, w, 1, aC, l1)
		a = m.M
	}
	if P != 0 {
		goto c
	}
	g = Q
d:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	Z = q + 88
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ae
	if p == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto e
	}
	Fn2323(m, p)
	a = m.M
e:
	m.G0 = b + 32
	return
l:
	ah = Fn3264(m, h+12)
	a = m.M
	c = ah
	goto m
n:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	j = *(*int32)(unsafe.Add(a, uint32(ap+3840)))
	if j == 0 {
		aq = *(*int32)(unsafe.Add(a, _consts[28]))
		Fn4467(m, aq, 16899179)
		a = m.M
		v = an
		goto i
	}
	r = b + 24
	ar = m.G0
	d = ar - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if s == 19614240 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if as&536870912 != 0 {
		goto f
	}
	at = Fn2866(m, s, 19614240)
	a = m.M
	if at != 0 {
		goto f
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	t = -1
j:
	m.G0 = d + 16
	if t != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	aA = *(*int32)(unsafe.Add(a, _consts[28]))
	aB = Fn4454(m, aA, 16946412, b+16)
	a = m.M
p:
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f != 0 {
		goto q
	}
	v = 0
	goto i
f:
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if au != 19646544 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if z != -1 {
		I = z
		goto k
	}
r:
	A = Fn2347(m, l0)
	a = m.M
	if A != -1 {
		I = A
		goto k
	}
	e = Fn4477(m)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e+4)))
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	if av == B {
		goto s
	}
	Fn4456(m, e)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	t = -1
	goto j
k:
	az = Fn1934(m, j, l0, I, d+12)
	a = m.M
	if az != -3 {
		goto t
	}
	k = 0
	l = -1
h:
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	t = l
	goto j
s:
	C = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if C != 19614240 {
		goto u
	}
	E = 17017318
	F = B
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ay = Fn4454(m, F, E, d)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto g
	}
	Fn2323(m, e)
	a = m.M
	goto g
u:
	aw = Fn2866(m, C, 19614240)
	a = m.M
	if aw != 0 {
		goto w
	}
	D = 17017359
x:
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	E = D
	F = ax
	goto v
w:
	D = 17017318
	goto x
t:
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i == 0 {
		J = 0
		k = J
		l = J
		goto h
	}
	K = 1
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		k = i
		l = K
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	k = i
	l = K
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = 0
	n = Fn920(m, 19724252, b+24, -2147483646, u)
	a = m.M
	if n == u {
		P = u
		Q = f
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		g = f
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		g = f
		goto d
	}
	Fn2323(m, n)
	a = m.M
	g = f
	goto d
}
func Fn5644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, f, q, R, S, T, k, U, V, W, l, v, X, w, Y, x int32
	var e, n, r, y, z, d, A, Z, aa, B, ab, C, D, ac, o, p int32
	var s, E, ad, g, F, G, h, H, I, i, ae, j, J, K, b, L int32
	var af, N, t, ag, u, O, P, c int32
	Q = m.G0
	f = Q - 16
	m.G0 = f
	if uint32(l2) < 2 {
		goto j
	}
	q = 0
	R = Fn4626(m, 16897420, l2, q, 1)
	a = m.M
	if R == q {
		c = q
		goto a
	}
j:
	if l2 < 1 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = m.G0
	k = T - 16
	m.G0 = k
	U = Fn1789(m, S, k+12)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if V == 0 {
		l = U
		goto k
	}
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, W, 16788227)
	a = m.M
	l = -1
k:
	m.G0 = k + 16
	if l != -1 {
		goto l
	}
	v = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(X+88)))
	if w == v {
		x = v
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = Y
m:
	if x == 0 {
		goto f
	}
	c = 0
a:
	m.G0 = f + 16
	return c
g:
	I = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if I != 0 {
		b = I
		goto h
	}
	i = Fn4477(m)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	j = Fn1510(m, ae&-2)
	a = m.M
	if j != 0 {
		goto n
	}
	if i == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto b
	}
	Fn2323(m, i)
	a = m.M
o:
	if j != 0 {
		b = j
		goto h
	}
	c = 0
	goto a
c:
	E = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn3310(m, 16875326)
	a = m.M
	if g == E {
		goto d
	}
	Fn4458(m, s, ad, g)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	c = E
	goto a
e:
	if o != 0 {
		h = o
		H = p
		goto g
	}
	s = p
	goto c
f:
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, uint32(D+56)))
	o = ac
	p = D
	goto e
l:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if l < 1 {
		o = n
		p = e
		goto e
	}
	if n == 0 {
		o = n
		p = e
		goto e
	}
	r = l
	y = n
p:
	z = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if z == 0 {
		s = e
		goto c
	}
	d = z
q:
	A = int32(*(*int8)(unsafe.Add(a, uint32(d+38))))
	if 2 < A {
		goto r
	}
	if A == 1 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	B = aa & -2
	ab = *(*int32)(unsafe.Add(a, uint32(B+120)))
	if uint32(B+ab<<1+128) <= uint32(Z) {
		goto i
	}
r:
	C = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if C != 0 {
		d = C
		goto q
	}
	s = e
	goto c
i:
	if 1 < r {
		r = r + -1
		y = d
		goto p
	}
	h = d
	H = e
	goto g
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 1
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	af = m.G0
	N = 16
	t = af - N
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f
	ag = Fn5582(m, H, 16897416, 17018037, f)
	a = m.M
	m.G0 = t + N
	if ag <= -1 {
		goto t
	}
	c = b
	goto a
b:
	goto o
n:
	Fn4456(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+24))) = j
	*(*int32)(unsafe.Add(a, uint32(j+12))) = h
	goto b
t:
	u = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		c = u
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		c = u
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = u
	goto a
}
func Fn5748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, f, B, C, D, n, E, o, F, G, H, p, b, I, J, K int32
	var q, i, r, s, g, t, L, h, u, v, j, w, x, k, l, d int32
	var e, y, z, c int32
	_, _, _ = D, H, K
	A = m.G0
	f = A - 16
	m.G0 = f
	if l1 != 0 {
		goto e
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = Fn4454(m, C, 16888931, B)
	a = m.M
	c = -1
a:
	m.G0 = f + 16
	return c
e:
	if l1 != 19619644 {
		goto f
	}
	n = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	k = 0
	l = n
	d = E
b:
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	e = 0
	if d == e {
		c = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		c = e
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		c = e
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = e
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o != 19851308 {
		F = *(*int32)(unsafe.Add(a, uint32(o+12)))
		*(*int32)(unsafe.Add(a, uint32(f))) = F
		G = *(*int32)(unsafe.Add(a, _consts[11]))
		H = Fn4454(m, G, 17026380, f)
		a = m.M
		c = -1
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
g:
	b = l1
h:
	if b != l0 {
		goto i
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = Fn4454(m, J, 16926614, I)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		c = -1
		goto a
	}
	i = -1
	r = q + i
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		c = i
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = i
	goto a
j:
	j = l0 + 8
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < x {
		k = l1
		l = j
		d = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
	k = l1
	l = j
	d = w
	goto b
i:
	s = b + 8
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	if g != 0 {
		goto k
	}
	h = 0
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	if h != 0 {
		b = h
		goto h
	}
	goto j
k:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		h = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t + 1
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	h = L
	goto c
}
func Fn5990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, d, e, z, A, B, f, R, S, b, C, h, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, i, ag, ah, ai, D, j, E int32
	var aj, s, k, ak, F, c, al, l, am, t, n, an, G, H, ao, ap int32
	var I, aq, J, ar, K, o, p, u, q, as, L, at, g, au, av, r int32
	var aw, N, ax, v, w, ay, O, x int32
	var az, aA, y, P, aB int64
	_, _, _, _, _, _, _, _, _, _ = Y, aa, af, ah, ak, an, ap, as, au, aw
	Q = m.G0
	d = Q - 32
	m.G0 = d
	if l1 == 0 {
		goto b
	}
	if l2 != 1 {
		goto b
	}
	if l3 == 0 {
		B = l1
		goto h
	}
b:
	e = 0
	z = 1
	A = Fn4625(m, l1, l2, e, l3, 19856888, z, z, e, e, d+12)
	a = m.M
	if A == e {
		x = e
		goto c
	}
	B = A
h:
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	R = 0
	az = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aA
	S = m.G0
	b = S - 64
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if C != 0 {
		goto i
	}
	h = 16972970
j:
	T = Fn575(m, f)
	a = m.M
	if T == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	y = Fn1816(m, f, b+60)
	a = m.M
	if y != -1 {
		goto l
	}
	U = Fn4469(m)
	a = m.M
	if U != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9223372036854775807
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = Fn4454(m, X, 16959614, b+16)
	a = m.M
	i = W
a:
	m.G0 = b + 64
	if i == 0 {
		x = R
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(d)+24))
	ag = *(*int32)(unsafe.Add(a, _consts[109]))
	ah = Fn5057(m, ag, -1, 0)
	a = m.M
	ai = 0
	D = *(*int32)(unsafe.Add(a, _consts[110]))
	if D == ai {
		goto m
	}
	j = D
n:
	aB = *(*int64)(unsafe.Add(a, uint32(j+8)))
	if aB == P {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if E != 0 {
		j = E
		goto n
	}
m:
	aj = 0
	s = *(*int32)(unsafe.Add(a, _consts[109]))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ak = base.B2i32(k == 1)
	if k == 1 {
		goto p
	}
	F = k
q:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(F)
	if k == 1 {
		goto r
	}
	Fn5083(m, s)
	a = m.M
r:
	v = -14
	w = 19571624
f:
	ay = Fn5977(m, v, l0, P)
	a = m.M
	if ay != 0 {
		goto s
	}
	O = w
t:
	x = O
c:
	m.G0 = d + 32
	return x
i:
	h = C
	goto j
k:
	ab = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	af = Fn4454(m, ae, 16831319, b)
	a = m.M
	i = ad
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = y
	i = 1
	goto a
d:
	i = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = Fn4454(m, Z, 16959330, b+48)
	a = m.M
	goto d
l:
	if -1 < y {
		goto u
	}
	goto e
o:
	c = *(*int32)(unsafe.Add(a, uint32(j+20)))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = al + l
	am = 0
	t = *(*int32)(unsafe.Add(a, _consts[109]))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	an = base.B2i32(n == l)
	if n == l {
		goto v
	}
	G = n
w:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(G)
	if n == l {
		goto x
	}
	Fn5083(m, t)
	a = m.M
x:
	H = c + 4
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	ap = Fn5057(m, ao, -1, 0)
	a = m.M
	I = 19571624
	aq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aq != 0 {
		goto y
	}
	o = -14
	p = I
g:
	u = *(*int32)(unsafe.Add(a, uint32(H)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	as = base.B2i32(q == 1)
	if q == 1 {
		goto z
	}
	L = q
A:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(L)
	if q == 1 {
		goto B
	}
	Fn5083(m, u)
	a = m.M
B:
	at = 0
	g = *(*int32)(unsafe.Add(a, _consts[109]))
	if g == at {
		goto C
	}
	au = Fn5057(m, g, -1, 0)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = av + -1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aw = base.B2i32(r == 1)
	if r == 1 {
		goto D
	}
	N = r
E:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(N)
	if r == 1 {
		goto F
	}
	Fn5083(m, g)
	a = m.M
F:
	v = o
	w = p
	goto f
p:
	F = aj
	goto q
v:
	G = am
	goto w
y:
	J = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if J < 1 {
		o = 0
		p = I
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ar != J {
		goto G
	}
	K = 19571608
H:
	o = 0
	p = K
	goto g
G:
	K = 19571624
	goto H
z:
	L = 0
	goto A
C:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + -1
	v = o
	w = p
	goto f
D:
	N = 0
	goto E
s:
	O = 0
	goto t
}
func Fn6066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, y, g, h, z, al, i, am, k, an, A, B, l, C, D, ao int32
	var n, ap, E, aq, ar, as, at, o, p, F, j, q, r, G, H, I int32
	var s, J, au, K, t, u, av, aw, ax, ay, az, L, v, aA, aB, aC int32
	var aD, e, N, O, P, Q, R, aE, aF, aG, d, S, aH, w, b, T int32
	var U, V, W, aI, X, c, Y, aJ, aK, Z, aa, aL, aM, ab, aN, aO int32
	var ac, ad, aP, aQ, aR, aS, aT, ae, af, ag, ah, x, ai, aU, aj, aV int32
	var f int32
	_, _ = at, az
	ak = m.G0
	y = 16
	g = ak - y
	m.G0 = g
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = 19857096
	al = m.G0
	i = al - y
	m.G0 = i
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h+85))))
	if am&2 == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(h+448)))
	if k == 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if an == z {
		o = k
		goto f
	}
o:
	A = *(*int32)(unsafe.Add(a, uint32(h+172)))
	B = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if B < 2 {
		goto e
	}
	l = A + 20
	C = B + -1
p:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D+85))))
	if ao&2 == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(D+448)))
	if n == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if ap == z {
		o = n
		goto f
	}
g:
	E = C + -1
	if E != 0 {
		l = l + 4
		C = E
		goto p
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[11]))
	at = Fn4454(m, as, 16899538, i)
	a = m.M
	o = ar
f:
	m.G0 = i + 16
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	F = *(*int32)(unsafe.Add(a, uint32(o+12)))
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	if p == j {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if q != 0 {
		goto q
	}
	r = p
r:
	if r != j {
		goto s
	}
	u = 1
i:
	if u != 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	az = Fn4454(m, ay, 16781051, g)
	a = m.M
	f = ax
a:
	m.G0 = g + 16
	return f
h:
	L = 20
	v = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	if v == aA {
		goto t
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[11]))
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn3310(m, 16861263)
	a = m.M
	if e == aB {
		goto c
	}
	Fn4458(m, aD, aC, e)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	f = 0
	goto a
d:
	u = t
	goto i
q:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if I < 1 {
		t = H
		goto d
	}
	s = q + 16
	J = I
u:
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if au == j {
		goto v
	}
	K = J + -1
	if K == 0 {
		t = H
		goto d
	}
	s = s + 4
	J = K
	goto u
w:
	t = base.B2i32(j == 19638760)
	goto d
s:
	G = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if G != 0 {
		r = G
		goto r
	}
	goto w
v:
	u = 1
	goto i
t:
	P = 8
	Q = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	R = *(*int32)(unsafe.Add(a, uint32(l1+P)))
	if !(Q <= R^2147483647) {
		aE = *(*int32)(unsafe.Add(a, _consts[1]))
		aF = Fn1228(m, aE)
		a = m.M
		f = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	d = R + Q
	if -1 < d {
		goto x
	}
	Fn4503(m, 16938161, 807)
	a = m.M
	c = 0
j:
	if c == 0 {
		f = 0
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Y < 1 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	Z = aK * Y
	if Z == 0 {
		goto k
	}
	aa = 12
	aL = *(*int32)(unsafe.Add(a, uint32(c+aa)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	base.MemoryCopy(m, aL, aM, Z)
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ab < 1 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	ac = aO * ab
	if ac == 0 {
		goto l
	}
	ad = 12
	aP = *(*int32)(unsafe.Add(a, uint32(c+ad)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1+ad)))
	base.MemoryCopy(m, aP+aR*aS, aT, ac)
l:
	ae = *(*int32)(unsafe.Add(a, _consts[16]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+3836)))
	ag = af + 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	x = c + -8
	*(*int32)(unsafe.Add(a, uint32(ah))) = x
	ai = c + -4
	aU = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah | aU&3
	aj = ae + 3824
	aV = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aV + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = x
	f = c
	goto a
x:
	S = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aH = base.I32_div_s(int32(2147483647), S)
	if aH < d {
		goto b
	}
	w = 0
	b = Fn2863(m, aG, w)
	a = m.M
	if b == w {
		X = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b+20))) = v
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	if d != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
z:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	c = b
	goto j
m:
	c = X
	goto j
b:
	aI = Fn4493(m)
	a = m.M
	X = aI
	goto m
y:
	T = S * d
	if -1 < T {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
n:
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
	goto b
A:
	U = Fn2579(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = U
	if U != 0 {
		goto z
	}
	goto n
	goto n
}
func Fn6215(m *base.Module, l0 int32) {
	a := m.M
	var z, r, A, s, ar, B, C, as, at, au, D, av, aw, ax, f, g int32
	var E, ay, h, az, F, aA, G, aB, H, j, I, J, aC, aD, K, k int32
	var L, N, d, t, aE, O, u, P, l, Q, R, n, S, b, c, i int32
	var T, U, aF, V, W, X, aG, Y, Z, aH, aI, aJ, e, aa, aK, ab int32
	var ac, ad, aL, ae, af, aM, aN, ag, ah, aO, v, aP, ai, aj, w, aQ int32
	var ak, x, y, aR, al, o, am, an, p, aS, ao, ap int32
	var aT, aU, q, aV, aW, aq, aX, aY, aZ, a0 int64
	_ = aP
	z = l0 + -8
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	if r == 0 {
		goto f
	}
	A = -4
	s = l0 + A
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	B = ar & A
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	C = r + 4
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = as&3 | B
	at = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = at
	au = *(*int32)(unsafe.Add(a, _consts[16]))
	D = au + 3824
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = av + -1
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aw & 1
f:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if ax&1 == 0 {
		goto g
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	E = -1
	ay = Fn5581(m, g, 16901921, f, f)
	a = m.M
	if ay < f {
		d = E
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+8)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[111]))))
	if az == 4 {
		goto h
	}
	F = 0
	aA = Fn5066(m, h+114052, 1889, F)
	a = m.M
	if aA < F {
		d = E
		goto a
	}
h:
	Fn5327(m, h)
	a = m.M
	G = g + 72
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	H = g + 80
	j = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(g+8)))
	J = 0
	aC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[112]))) = 0 - base.B2i32(aB != J) + aC
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	if aD != 0 {
		goto i
	}
	K = J
j:
	k = Fn4952(m, 6, K)
	a = m.M
	Fn5328(m, h)
	a = m.M
	if j == 0 {
		d = k
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		d = k
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		d = k
		goto a
	}
	Fn2323(m, j)
	a = m.M
	d = k
a:
	if !(-1 < d) {
		t = 0
		aE = m.G0
		O = 16
		u = aE - O
		m.G0 = u
		*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
		Fn4472(m, 16843766, t, t)
		a = m.M
		m.G0 = u + O
	}
g:
	P = l0 + 28
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto c
	}
	Fn2323(m, l)
	a = m.M
c:
	n = l0 + 12
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		goto k
	}
	b = S
l:
	c = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if c == 0 {
		goto m
	}
	aT = Fn6232(m, l0)
	a = m.M
	aU = *(*int64)(unsafe.Add(a, uint32(b)))
	q = aT - aU
	aV = *(*int64)(unsafe.Add(a, uint32(b+8)))
	i = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if i == 0 {
		goto n
	}
	T = i + 8
	aW = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(T))) = aW + q
n:
	aq = q - aV
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = i
	U = c + 40
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto o
	}
	W = c + 16
	aX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W))) = aX + q
p:
	Y = c + 24
	aY = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = aY + aq
	Z = c + 32
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aH + 1
	if i == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aI&2 == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i+20)))
	e = Fn6235(m, aJ+44, c)
	a = m.M
	if e == 0 {
		goto b
	}
	aa = e + 40
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto q
	}
	ac = e + 16
	aZ = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = aZ + q
r:
	ae = e + 24
	a0 = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = a0 + aq
	af = e + 32
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aM + 1
b:
	Fn2582(m, b)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if ag != 0 {
		b = ag
		goto l
	}
k:
	ah = l0 + 8
	aO = *(*int32)(unsafe.Add(a, uint32(ah)))
	v = 0
	aP = Fn6236(m, aO, 2369, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah))) = v
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if ai == v {
		goto s
	}
	aj = l0 + 12
	w = ai
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aQ
	Fn2582(m, w)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak != 0 {
		w = ak
		goto t
	}
s:
	x = l0 + 16
u:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	Fn2582(m, y)
	a = m.M
	goto u
i:
	K = 24607
	goto j
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	goto b
o:
	X = c + 36
	aG = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aG + 1
	goto p
q:
	ad = e + 36
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL + 1
	goto r
v:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = al
	o = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if o == al {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto d
	}
	Fn2323(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(p+160)))
	m.T0[aS].(func(*base.Module, int32))(m, l0)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto e
	}
	Fn2323(m, p)
	a = m.M
e:
	return
}
func Fn6221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, b, V, W, s, t, u, i, j, X, Y, v, e, w, x, y int32
	var z, l, A, Z, B, aa, n, C, ab, ac, k, D, o, E, F, G int32
	var H, f, ad, ae, af, I, J, ag, p, ah, c, q, K, L, g, ai int32
	var aj, N, ak, O, r, al, am, h, P, Q, R, S, d int32
	var an, ao, ap int64
	var T float64
	U = m.G0
	b = U - 48
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if V != 0 {
		goto g
	}
	d = 0
a:
	m.G0 = b + 48
	return d
g:
	W = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if W == 0 {
		goto h
	}
	s = l1 + 4
	t = 0
	u = 0
	i = *(*int32)(unsafe.Add(a, _consts[16]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	if j == u {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23]))) = Y + -1
	Fn2386(m, j)
	a = m.M
	e = j
j:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	w = *(*int32)(unsafe.Add(a, _consts[16]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	l = e + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	A = e + -4
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | Z&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = t
	*(*int32)(unsafe.Add(a, uint32(e+8))) = t
	B = w + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	n = e
k:
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	C = -1
	if n == 0 {
		d = C
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	ac = Fn6236(m, ab, 2372, l1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == 0 {
		H = k
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		d = C
		goto a
	}
	o = -1
	E = D + o
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E == 0 {
		R = o
		S = k
		goto c
	}
	d = o
	goto a
c:
	Fn2323(m, S)
	a = m.M
	d = R
	goto a
b:
	f = 16
	ad = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	I = 32
	an = *(*int64)(unsafe.Add(a, uint32(l0+I)))
	ao = *(*int64)(unsafe.Add(a, uint32(l0+f)))
	T = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	J = 24
	ap = *(*int64)(unsafe.Add(a, uint32(l0+J)))
	*(*int32)(unsafe.Add(a, uint32(b+I))) = H
	*(*float64)(unsafe.Add(a, uint32(b+J))) = base.F64_mul(T, base.F64_convert_i64_s(ap))
	*(*float64)(unsafe.Add(a, uint32(b+f))) = base.F64_mul(T, base.F64_convert_i64_s(ao))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = m.G0
	p = ag - f
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn910(m, ah, ae, 17019370, b)
	a = m.M
	m.G0 = p + f
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = L
	if L != 0 {
		goto d
	}
	Fn2323(m, q)
	a = m.M
d:
	if c != 0 {
		goto l
	}
	d = -1
	goto a
h:
	F = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < F {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = F + 1
m:
	G = 19619644
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = G
	H = G
	goto b
n:
	n = u
	goto k
i:
	v = Fn4588(m, 19608672)
	a = m.M
	if v == 0 {
		goto n
	}
	e = v
	goto j
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+84)))
	if aj&33554432 == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
o:
	ak = *(*int32)(unsafe.Add(a, uint32(g+16)))
	O = g + 8
	r = *(*int32)(unsafe.Add(a, uint32(O)))
	if ak <= r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = r + 1
	al = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(al+r<<2))) = c
	h = 0
f:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		d = h
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		d = h
		goto a
	}
	R = h
	S = c
	goto c
e:
	Fn4503(m, 16937432, 569)
	a = m.M
	h = -1
	goto f
p:
	am = Fn1700(m, g, c)
	a = m.M
	h = am
	goto f
}
func Fn6243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, E, n, o, F, G, H, I, i, e, J, K, p, q, b, h int32
	var c, j, r, L, d, s, t, u, v, w, x, y, z, A, f, B int32
	var k, l, C, D int32
	switch l2 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = I
c:
	e = Fn509(m, i)
	a = m.M
	if e != 0 {
		goto k
	}
	b = 0
d:
	if b == 0 {
		goto a
	}
	if l2 == 1 {
		goto l
	}
	if l2 < 2 {
		k = b
		goto e
	}
	h = 19674576
	c = b
	j = l1 + 4
	r = l2 + -1
m:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	d = Fn509(m, L)
	a = m.M
	if d != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	k = 0
e:
	return k
i:
	H = Fn1784(m, 0)
	a = m.M
	return H
j:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if E != 19610276 {
		i = g
		goto c
	}
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	F = *(*int32)(unsafe.Add(a, uint32(o+n)))
	if F != 19610276 {
		i = g
		goto c
	}
	G = Fn1849(m, g, o)
	a = m.M
	return G
l:
	l = Fn574(m, b)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C <= 1073741823 {
		goto o
	}
	return l
k:
	J = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if J == 19610276 {
		b = e
		goto d
	}
	K = Fn1783(m, e)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto f
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto f
	}
	Fn2323(m, e)
	a = m.M
f:
	b = K
	goto d
n:
	if c != h {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		f = h
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		f = h
		goto b
	}
	Fn2323(m, d)
	a = m.M
	f = h
b:
	B = r + -1
	if B != 0 {
		c = f
		j = j + 4
		r = B
		goto m
	}
	k = f
	goto e
p:
	w = Fn1849(m, c, d)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto h
	}
	Fn2323(m, d)
	a = m.M
h:
	if w == 0 {
		goto a
	}
	f = w
	goto b
o:
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		return l
	}
	Fn2323(m, b)
	a = m.M
	return l
}
func Fn6267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, g, D, h, i, c, j, k, E, F, G, H, l, d, n, e int32
	var o, p, I, b, f, q, r, J, K, s, L, N, O, t, P, u int32
	var Q, v, R, S, w, T, x, U, y, V, W, z, X, Y, A, Z int32
	var aa, B, ab int32
	_ = G
	C = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if C != 0 {
		goto d
	}
	i = 0
	c = l2
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	k = j + c
	E = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if k <= E {
		goto c
	}
	if j < 1073741823-c {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = Fn1228(m, F)
	a = m.M
	return -1
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	D = base.B2i32(g == -1)
	if g == -1 {
		goto g
	}
	h = l2
h:
	i = D
	c = h
	goto e
g:
	h = l2 + 9
	goto h
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	b = I + 16
	if i == 0 {
		goto i
	}
	f = l0 + 36
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = q
	r = b + q
	J = -2
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(r))) = -72340172838076674
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 9
i:
	if 7 < l2 {
		goto j
	}
	if l2 < 1 {
		goto a
	}
	s = l0 + 36
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(b+L))) = uint8(N)
	if l2 == 1 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	t = 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t))))
	*(*uint8)(unsafe.Add(a, uint32(b+O+t))) = uint8(P)
	if l2 == 2 {
		goto a
	}
	u = l0 + 36
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 2
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1+v))))
	*(*uint8)(unsafe.Add(a, uint32(b+Q+v))) = uint8(R)
	if l2 == 3 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	w = 3
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1+w))))
	*(*uint8)(unsafe.Add(a, uint32(b+S+w))) = uint8(T)
	if l2 == 4 {
		goto a
	}
	x = l0 + 36
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 4
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1+y))))
	*(*uint8)(unsafe.Add(a, uint32(b+U+y))) = uint8(V)
	if l2 == 5 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	z = 5
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1+z))))
	*(*uint8)(unsafe.Add(a, uint32(b+W+z))) = uint8(X)
	if l2 == 6 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	A = 6
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+A))))
	*(*uint8)(unsafe.Add(a, uint32(b+Y+A))) = uint8(Z)
a:
	B = l0 + 36
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + l2
	return l2
f:
	H = base.I32_div_s(k, int32(2))
	l = H * 3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = l
	d = l0 + 32
	n = Fn816(m, d, l)
	a = m.M
	if -1 < n {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	if 0 <= n {
		goto c
	}
	return -1
j:
	if l2 == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	base.MemoryCopy(m, b+aa, l1, l2)
	goto a
}
func Fn6346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, c, d, B, C, D, E, F, b int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 0 {
		goto b
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	if g == 0 {
		goto c
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if i == 0 {
		goto d
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if k == 0 {
		goto e
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if n == 0 {
		goto f
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p == 0 {
		goto g
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if r == 0 {
		goto h
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if t == 0 {
		goto i
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0+124)))
	if v == 0 {
		goto j
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if x == 0 {
		goto k
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if z != 0 {
		goto l
	}
	return 0
a:
	return b
l:
	A = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c+-1 < A {
		b = A
		goto a
	}
	d = c<<2 + z + -4
	B = c
m:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == 0 {
		goto n
	}
	D = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, C, l2)
	a = m.M
	if D != 0 {
		b = D
		goto a
	}
n:
	E = 0
	F = B + -1
	if E < F {
		d = d + -4
		B = F
		goto m
	}
	b = E
	goto a
}
func Fn6634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, b, ax, f, o, D, ay, k, E, F, az, G, aA, H, aB, I int32
	var aC, i, J, g, K, aD, l, L, N, aE, u, aF, O, aG, P, d int32
	var h, Q, aH, R, aI, v, aJ, aK, aL, q, w, aM, aN, r, aO, S int32
	var n, T, aP, aQ, j int32
	var aR, aS, U, V, aT, aU, aV, aW, aX, aY, W, X, aZ, a0, a1, a2 int64
	var a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, c, x, e, Y, y, Z, z, aa float64
	var ab, ac, ad, A, ae, af, ag, s, B, p, ah, ai, bd, t, aj, ak float64
	var C, al, am, an, ao, ap, aq, ar, as, at, au, av float64
	_ = aK
	aw = m.G0
	b = aw - 112
	m.G0 = b
	if uint32(l2+-1) < 2 {
		goto e
	}
	ax = Fn4626(m, 16876046, l2, 1, 2)
	a = m.M
	if ax != 0 {
		goto e
	}
	j = 0
a:
	m.G0 = b + 112
	return j
e:
	f = b + 48
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if D == 19579228 {
		goto o
	}
	ay = Fn2866(m, D, 19579228)
	a = m.M
	if ay == 0 {
		goto p
	}
o:
	aR = *(*int64)(unsafe.Add(a, uint32(o+16)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(o+8)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aS
c:
	G = 0
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(aA+88)))
	if H == G {
		I = G
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = aB
q:
	if I == 0 {
		goto r
	}
	j = 0
	goto a
p:
	k = Fn1056(m, o)
	a = m.M
	if k == 0 {
		goto s
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(k+16)))
	a6 = *(*float64)(unsafe.Add(a, uint32(k+8)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto f
	}
	Fn2323(m, k)
	a = m.M
f:
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = a5
	*(*float64)(unsafe.Add(a, uint32(f))) = a6
	goto c
s:
	az = Fn4469(m)
	a = m.M
	if az != 0 {
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(f))) = -4616189618054758400
		goto c
	}
	a7 = Fn1450(m, o)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(f))) = a7
	goto c
r:
	if l2 < 2 {
		i = 0
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	i = aC
t:
	U = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	J = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = J
	Fn6635(m, b+64, base.F64_reinterpret_i64(V), base.F64_reinterpret_i64(U))
	a = m.M
	if i == J {
		goto u
	}
	g = b + 96
	K = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if K == 19579228 {
		goto v
	}
	aD = Fn2866(m, K, 19579228)
	a = m.M
	if aD == 0 {
		goto w
	}
v:
	aT = *(*int64)(unsafe.Add(a, uint32(i+16)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(i+8)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aU
d:
	u = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(aF+88)))
	if O == u {
		P = u
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = aG
x:
	if P != 0 {
		j = u
		goto a
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+96))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+104))
	Fn6635(m, b+96, bb, bc)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	d = b + 80
	h = b + 32
	Q = b + 16
	c = *(*float64)(unsafe.Add(a, uint32(Q)))
	if base.F64_lt(c, float64(0)) != 0 {
		goto y
	}
	x = c
z:
	e = *(*float64)(unsafe.Add(a, uint32(Q)+8))
	Y = base.F64_neg(e)
	if base.F64_lt(e, float64(0)) != 0 {
		goto A
	}
	y = e
B:
	if base.F64_ge(x, y) == 0 {
		goto C
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto D
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = W
	*(*int32)(unsafe.Add(a, _consts[6])) = 18
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = W
g:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
u:
	aH = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	switch R {
	case 0:
		goto E
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		goto F
	case 18:
		goto G
	default:
	}
	if R == 68 {
		goto H
	}
F:
	v = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = Fn4495(m, aJ, v, v)
	a = m.M
	j = v
	goto a
w:
	l = Fn1056(m, i)
	a = m.M
	if l == 0 {
		goto I
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l+16)))
	a9 = *(*float64)(unsafe.Add(a, uint32(l+8)))
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto h
	}
	Fn2323(m, l)
	a = m.M
h:
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = a8
	*(*float64)(unsafe.Add(a, uint32(g))) = a9
	goto d
I:
	aE = Fn4469(m)
	a = m.M
	if aE != 0 {
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(g))) = -4616189618054758400
		goto d
	}
	ba = Fn1450(m, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(g))) = ba
	goto d
J:
	aq = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if base.F64_eq(base.F64_abs(aq), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto K
	}
	ar = float64(0)
L:
	as = base.F64_copysign(ar, aq)
	if base.F64_eq(ah, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto M
	}
	at = float64(0)
N:
	au = base.F64_copysign(at, p)
	av = math.Float64frombits(uint64(0x7ff0000000000000))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_mul(base.F64_add(base.F64_mul(as, c), base.F64_mul(au, Y)), av)
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_mul(base.F64_add(base.F64_mul(au, c), base.F64_mul(e, as)), av)
	goto g
b:
	goto g
i:
	p = *(*float64)(unsafe.Add(a, uint32(h)))
	ah = base.F64_abs(p)
	if base.F64_eq(ah, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto O
	}
	ai = base.F64_abs(c)
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		t = ai
		goto j
	}
	bd = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if base.F64_eq(base.F64_abs(bd), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto k
	}
	t = ai
j:
	aj = math.Float64frombits(uint64(0x7ff0000000000000))
	ak = base.F64_abs(e)
	if base.F64_ne(t, aj)&base.F64_ne(ak, aj) != 0 {
		goto b
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(p)<<1) {
		goto b
	}
	C = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(C)<<1) {
		goto b
	}
	if base.F64_ne(t, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto P
	}
	al = float64(1)
Q:
	am = base.F64_copysign(al, c)
	if base.F64_ne(ak, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto R
	}
	an = float64(1)
S:
	ao = base.F64_copysign(an, e)
	ap = float64(0)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_mul(base.F64_sub(base.F64_mul(C, am), base.F64_mul(p, ao)), ap)
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_mul(base.F64_add(base.F64_mul(p, am), base.F64_mul(ao, C)), ap)
	goto b
l:
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = s
	if base.F64_eq(B, B) != 0 {
		goto b
	}
	if base.F64_eq(s, s) != 0 {
		goto b
	}
	goto i
D:
	ad = *(*float64)(unsafe.Add(a, uint32(h)+8))
	A = base.F64_div(e, c)
	ae = *(*float64)(unsafe.Add(a, uint32(h)))
	af = base.F64_add(base.F64_mul(e, A), c)
	ag = base.F64_div(base.F64_add(base.F64_mul(ad, A), ae), af)
	*(*float64)(unsafe.Add(a, uint32(d))) = ag
	s = base.F64_div(base.F64_sub(ad, base.F64_mul(ae, A)), af)
	B = ag
	goto l
C:
	if base.F64_ge(y, x) == 0 {
		goto T
	}
	Z = *(*float64)(unsafe.Add(a, uint32(h)))
	z = base.F64_div(c, e)
	aa = *(*float64)(unsafe.Add(a, uint32(h)+8))
	ab = base.F64_add(base.F64_mul(c, z), e)
	ac = base.F64_div(base.F64_add(base.F64_mul(Z, z), aa), ab)
	*(*float64)(unsafe.Add(a, uint32(d))) = ac
	s = base.F64_div(base.F64_sub(base.F64_mul(aa, z), Z), ab)
	B = ac
	goto l
y:
	x = base.F64_neg(c)
	goto z
A:
	y = Y
	goto B
T:
	X = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(d))) = X
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = X
	goto i
m:
	t = base.F64_abs(c)
	goto j
k:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto J
	}
	goto m
O:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto m
	}
	goto k
P:
	al = float64(0)
	goto Q
R:
	an = float64(0)
	goto S
K:
	ar = float64(1)
	goto L
M:
	at = float64(1)
	goto N
H:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aQ, 16838435)
	a = m.M
	j = aP
	goto a
E:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	aL = 0
	q = *(*int32)(unsafe.Add(a, _consts[16]))
	w = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[113])))
	if w == aL {
		goto U
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[113]))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[114]))) = aN + -1
	n = w
n:
	Fn2386(m, n)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(n+16))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(n+8))) = a4
	T = n
V:
	j = T
	goto a
G:
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aI, 16838176)
	a = m.M
	j = aH
	goto a
U:
	r = Fn2589(m, 24)
	a = m.M
	if r == 0 {
		aO = Fn4493(m)
		a = m.M
		T = aO
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 19579228
	S = *(*int32)(unsafe.Add(a, _consts[115]))
	if 1073741823 < S {
		n = r
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = S + 1
	n = r
	goto n
}
func Fn6668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, i, Y, G, b, H, aK, aL, Z, w, aa, I, ab, j, n, x int32
	var e, J, ac, ad, ae, f, g, af, aM, o, ag, ah, p, aN, q, ai int32
	var aj, r, aO, s, ak, al, am, t, aP, an, h, c, d, aQ, y, K int32
	var aR, ao, ap, aq, L, N, z, k, l, A, ar, aS, as, at, aT, aU int32
	var u, B, v, au, av, O, aw, C, ax, P, aV, Q, aW, R, S, ay int32
	var az, aA, aX, aY, aZ, T, aB, aC, aD, a0, a1, a2, U, aE, aF, a3 int32
	var D, aG, aH, E, a4, a5, aI, V, a6, a7, W, a8, X int32
	var F int64
	_, _ = aY, a1
	aJ = m.G0
	i = aJ - 32
	m.G0 = i
	Y = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if Y == 0 {
		goto q
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(i))) = F
q:
	G = 0
	b = Fn774(m, int32(uint32(l2)>>1), G)
	a = m.M
	if b == 0 {
		X = G
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if H == 0 {
		Z = b
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if aK == 0 {
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(H+20)))
	w = aL
s:
	if l2 == 0 {
		aI = w
		goto h
	}
	if Y == 0 {
		goto t
	}
	aa = 0
	I = l1
	ab = l2
	j = w
	n = aa
	x = aa
u:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[116]))))
	if uint32(J) < 16 {
		goto v
	}
	ac = int32(1) << (uint(e&7) % 32)
	ad = i + int32(uint32(e)>>3)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ac&ae != 0 {
		u = j
		B = n
		v = x
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	af = 0
	if f&3 == af {
		goto i
	}
	if g == 0 {
		goto i
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aM != e&255 {
		goto w
	}
	k = f
	l = g
b:
	A = k
	ar = l
x:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aS != e&255 {
		goto y
	}
	at = A
z:
	if at == 0 {
		goto j
	}
	aT = int32(int64(ae) | int64(ac))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aT)
	u = j
	B = n
	v = x
c:
	au = ab + -1
	if au != 0 {
		I = I + 1
		ab = au
		j = u
		n = B
		x = v
		goto u
	}
	aB = u
	aC = v
A:
	if aC == 0 {
		aI = aB
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aD == 19619052 {
		goto k
	}
	a0 = Fn2866(m, aD, 19619052)
	a = m.M
	if a0 != 0 {
		goto k
	}
	a1 = Fn4492(m)
	a = m.M
	U = 0
B:
	if U == 0 {
		goto l
	}
	aE = U
	aF = 16805636
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	Fn4467(m, a3, aF)
	a = m.M
l:
	if b == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if D == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aH
	if aH != 0 {
		goto d
	}
	Fn2323(m, D)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, _consts[16]))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[117])))
	if a4 != 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[117]))) = 1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[118]))) = b
E:
	X = G
f:
	m.G0 = i + 32
	return X
g:
	w = Z
	goto s
r:
	Z = H + 16
	goto g
h:
	V = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if V == 0 {
		W = b
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if a6 == 0 {
		goto F
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(V+20)))
	W = a7
n:
	a8 = Fn776(m, b, aI-W)
	a = m.M
	X = a8
	goto f
j:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aA == 19619052 {
		goto o
	}
	aX = Fn2866(m, aA, 19619052)
	a = m.M
	if aX != 0 {
		goto o
	}
	aY = Fn4492(m)
	a = m.M
	T = 0
G:
	if T == 0 {
		goto l
	}
	aE = T
	aF = 16920681
	goto C
t:
	av = 0
	O = l1
	aw = l2
	C = w
	ax = av
	P = av
H:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[116]))))
	if 15 < uint32(Q) {
		goto j
	}
	if ax != 0 {
		goto I
	}
	R = C
	S = 1
	ay = Q
J:
	az = aw + -1
	if az != 0 {
		O = O + 1
		aw = az
		C = R
		ax = S
		P = ay
		goto H
	}
	aB = R
	aC = S
	goto A
v:
	if x != 0 {
		goto K
	}
	u = j
	B = J
	v = 1
	goto c
e:
	at = 0
	goto z
a:
	if h == 0 {
		goto e
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aQ == e&255 {
		N = c
		z = d
		goto p
	}
	if uint32(d) < 4 {
		N = c
		z = d
		goto p
	}
	y = c
	K = d
L:
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	ao = aR ^ e&255*16843009
	ap = -2139062144
	if (16843008-ao|ao)&ap != ap {
		k = y
		l = K
		goto b
	}
	aq = y + 4
	L = K + -4
	if 3 < uint32(L) {
		y = aq
		K = L
		goto L
	}
	N = aq
	z = L
p:
	if z == 0 {
		goto e
	}
	k = N
	l = z
	goto b
i:
	h = base.B2i32(g != af)
	c = f
	d = g
	goto a
w:
	o = g + -1
	ag = 0
	ah = base.B2i32(o != ag)
	p = f + 1
	if p&3 == ag {
		h = ah
		c = p
		d = o
		goto a
	}
	if o == 0 {
		h = ah
		c = p
		d = o
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aN == e&255 {
		k = p
		l = o
		goto b
	}
	q = g + -2
	ai = 0
	aj = base.B2i32(q != ai)
	r = f + 2
	if r&3 == ai {
		h = aj
		c = r
		d = q
		goto a
	}
	if q == 0 {
		h = aj
		c = r
		d = q
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aO == e&255 {
		k = r
		l = q
		goto b
	}
	s = g + -3
	ak = 0
	al = base.B2i32(s != ak)
	am = 3
	t = f + am
	if t&am == ak {
		h = al
		c = t
		d = s
		goto a
	}
	if s == 0 {
		h = al
		c = t
		d = s
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aP == e&255 {
		k = t
		l = s
		goto b
	}
	an = g + -4
	h = base.B2i32(an != 0)
	c = f + 4
	d = an
	goto a
y:
	as = ar + -1
	if as != 0 {
		A = A + 1
		ar = as
		goto x
	}
	goto e
K:
	aU = J | n<<4
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aU)
	u = j + 1
	B = n
	v = 0
	goto c
I:
	aW = Q | P<<4
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aW)
	R = C + 1
	S = 0
	ay = P
	goto J
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	T = aZ
	goto G
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	U = a2
	goto B
m:
	goto E
D:
	Fn2582(m, b)
	a = m.M
	goto m
F:
	W = V + 16
	goto n
}
func Fn6885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, b, i, B, l, n, C, ab, D, E, ac, ad, ae, af, j, ag int32
	var F, G, ah, ai, aj, ak, al, H, am, an, o, I, ao, ap, aq, p int32
	var ar, J, as, q, r, k, s, c, t, K, at, L, au, av, aw, N int32
	var ax, u, f, ay, v, O, P, w, e, d, Q, az, R, aA, aB, aC int32
	var S, aD, x, g, y, aE, aF, T, aG, aH, U, V, W, X, Y, z int32
	var aI, aJ, A, Z, h int32
	var aK, aL int64
	_, _ = ak, ap
	aa = m.G0
	b = aa - 64
	m.G0 = b
	if l2 == 0 {
		goto e
	}
	if l4 != 0 {
		goto e
	}
	if uint32(l3+-1) < 2 {
		l = l2
		goto n
	}
e:
	i = 0
	B = Fn4625(m, l2, l3, i, l4, 19878744, 1, 2, i, i, b+8)
	a = m.M
	if B == i {
		h = i
		goto a
	}
	l = B
n:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if l3 < 2 {
		E = 0
		goto o
	}
	C = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l+4)))
	D = Fn2345(m, ab)
	a = m.M
	if D < C {
		h = C
		goto a
	}
	E = D
o:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ac == 0 {
		goto p
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4467(m, ae, 16844140)
	a = m.M
	h = ad
a:
	m.G0 = b + 64
	return h
p:
	af = m.G0
	j = af - 16
	m.G0 = j
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if ag&2 != 0 {
		goto q
	}
	G = 16893528
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	ak = Fn4454(m, aj, G, j)
	a = m.M
	H = ai
s:
	m.G0 = j + 16
	am = *(*int32)(unsafe.Add(a, uint32(n+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&16 == 0 {
		goto t
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	I = Fn3380(m, n, b+60)
	a = m.M
	if I == o {
		h = o
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = Fn8876(m, ao, 16980459)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = I
	r = aq
u:
	if r < 1048577 {
		w = q
		e = r
		goto v
	}
	k = q
w:
	s = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = 1048576
	if c == s {
		goto x
	}
	if k != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c+304))) = 41
	f = 0
b:
	if f == 0 {
		y = s
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v = ay + -1048576
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	O = 1048576
	P = k + O
	if O < v {
		k = P
		goto w
	}
	w = P
	e = v
v:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == 0 {
		goto f
	}
	if e < 0 {
		goto f
	}
	if w != 0 {
		goto g
	}
	if e == 0 {
		goto g
	}
B:
	*(*int32)(unsafe.Add(a, uint32(d+304))) = 41
	g = 0
c:
	y = g
A:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aE == 0 {
		goto C
	}
	Fn519(m, b+16)
	a = m.M
C:
	aF = Fn4469(m)
	a = m.M
	if aF != 0 {
		A = 0
		goto d
	}
	if y != 0 {
		goto D
	}
	T = l0 + 8
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	aH = Fn8933(m, aG)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	aK = Fn8936(m, U)
	a = m.M
	aL = Fn8938(m, U)
	a = m.M
	V = 0
	Fn6888(m, H, aH, aK, aL, V)
	a = m.M
	Z = V
E:
	h = Z
	goto a
F:
	al = *(*int32)(unsafe.Add(a, uint32(F+12)))
	H = al
	goto s
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if F != 0 {
		goto F
	}
	G = 16899772
	goto r
t:
	p = 0
	ar = Fn524(m, n, b+16, p)
	a = m.M
	if ar < p {
		h = p
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = as
	r = J
	goto u
y:
	K = 0
	at = *(*int32)(unsafe.Add(a, uint32(c+636)))
	if at != 0 {
		u = K
		goto h
	}
	L = c + 520
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	switch au {
	case 0:
		goto G
	default:
	case 2:
		goto H
	case 3:
		goto I
	}
i:
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	N = Fn8927(m, c, t)
	a = m.M
	if N == 0 {
		u = K
		goto h
	}
	base.MemoryCopy(m, N, k, t)
	ax = Fn8928(m, c, t, s)
	a = m.M
	u = ax
h:
	f = u
	goto b
x:
	if c != 0 {
		goto z
	}
	f = 0
	goto b
G:
	av = *(*int32)(unsafe.Add(a, uint32(c+516)))
	if av != 0 {
		goto i
	}
	aw = Fn8926(m, c)
	a = m.M
	if aw != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+304))) = 1
	f = 0
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(c+304))) = 36
	f = 0
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(c+304))) = 33
	f = 0
	goto b
g:
	Q = 0
	az = *(*int32)(unsafe.Add(a, uint32(d+636)))
	if az != 0 {
		x = Q
		goto j
	}
	R = d + 520
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	switch aA {
	case 0:
		goto J
	default:
	case 2:
		goto K
	case 3:
		goto L
	}
k:
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	S = Fn8927(m, d, e)
	a = m.M
	if S == 0 {
		x = Q
		goto j
	}
	if e == 0 {
		goto l
	}
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, S, w, e)
l:
	aD = Fn8928(m, d, e, E)
	a = m.M
	x = aD
j:
	g = x
	goto c
f:
	if d != 0 {
		goto B
	}
	g = 0
	goto c
J:
	aB = *(*int32)(unsafe.Add(a, uint32(d+516)))
	if aB != 0 {
		goto k
	}
	aC = Fn8926(m, d)
	a = m.M
	if aC != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d+304))) = 1
	g = 0
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(d+304))) = 36
	g = 0
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(d+304))) = 33
	g = 0
	goto c
d:
	Z = A
	goto E
D:
	W = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if W == 0 {
		goto m
	}
	X = l0 + 40
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == 0 {
		goto m
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = z
	aI = Fn6824(m, l0, W, Y)
	a = m.M
	if aI < z {
		A = z
		goto d
	}
m:
	aJ = Fn1784(m, y)
	a = m.M
	A = aJ
	goto d
}
func Fn6888(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) {
	a := m.M
	var ap, e, H, aq, I, ar, f, J, as, at, K, au, n, av, o, aw int32
	var L, p, ax, y, g, N, O, P, Q, z, R, S, T, A, U, V int32
	var ay, i, q, az, aA, W, aB, aC, aD, r, h, aE, d, X, Y, j int32
	var aF, Z, aa, aG, s, t, aH, aI, k, aJ, ab, u, ac, ad, B, C int32
	var b, aK, ae, af, aL, v, w, aM, aN, l, aO, ag, x, ah, ai, D int32
	var E, c, aP, aj, ak, aQ, aR, al, am int32
	var F, an, G, ao int64
	_, _ = aJ, aO
	ap = m.G0
	e = ap - 32
	m.G0 = e
	if l4 != 0 {
		goto l
	}
	H = l1 + -1
	if 43 < uint32(H) {
		I = 0
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[119])))
	I = aq
m:
	*(*int64)(unsafe.Add(a, uint32(e+16))) = l3
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	ar = m.G0
	f = ar - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	J = f + 12
	Fn3245(m, J)
	a = m.M
	as = Fn3325(m, J, 16783537, e)
	a = m.M
	if -1 < as {
		goto n
	}
	Fn3249(m, f+12)
	a = m.M
	K = 0
o:
	m.G0 = f + 48
	h = K
p:
	if h == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = Fn903(m, aE, h)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto h
	}
	Fn2323(m, h)
	a = m.M
h:
	if d == 0 {
		goto d
	}
	j = Fn1784(m, l1)
	a = m.M
	if j == 0 {
		goto a
	}
	aF = Fn2355(m, d, 19709052, j)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto i
	}
	Fn2323(m, j)
	a = m.M
i:
	if aF == -1 {
		goto a
	}
	if 1024 < uint64(l2) {
		goto q
	}
	b = base.I32_wrap_i64(l2)<<4 + 19674560
e:
	if b == 0 {
		goto a
	}
	aK = Fn2354(m, d, 16851509, b)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		goto j
	}
	Fn2323(m, b)
	a = m.M
j:
	if aK == -1 {
		goto a
	}
	if 1024 < uint64(l3) {
		goto r
	}
	c = base.I32_wrap_i64(l3)<<4 + 19674560
f:
	if c == 0 {
		goto a
	}
	aP = Fn2354(m, d, 16793765, c)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto k
	}
	Fn2323(m, c)
	a = m.M
k:
	if aP != -1 {
		aQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		aR = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4458(m, aR, aQ, d)
		a = m.M
	}
a:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	m.G0 = e + 32
	return
l:
	if l4&3 == 0 {
		g = l4
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if au != 0 {
		goto s
	}
	q = l4 - l4
t:
	if -1 < q {
		goto u
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, aA, 16884045)
	a = m.M
	r = az
g:
	h = r
	goto p
n:
	at = Fn3264(m, f+12)
	a = m.M
	K = at
	goto o
c:
	q = i - l4
	goto t
b:
	N = g + -5
	O = g + -4
v:
	P = 4
	Q = N + P
	z = O + P
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = z
		goto v
	}
	T = Q
	A = z
w:
	U = 1
	V = T + U
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ay != 0 {
		T = V
		A = A + U
		goto w
	}
	i = V
	goto c
s:
	n = l4 + 1
	if n&3 == 0 {
		g = n
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if av == 0 {
		i = n
		goto c
	}
	o = l4 + 2
	if o&3 == 0 {
		g = o
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aw == 0 {
		i = o
		goto c
	}
	L = 3
	p = l4 + L
	if p&L == 0 {
		g = p
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ax == 0 {
		i = p
		goto c
	}
	y = l4 + 4
	if y&3 != 0 {
		i = y
		goto c
	}
	g = y
	goto b
u:
	if l4 != 0 {
		W = 0
		aB = Fn3308(m, l4, q, 1, W, W)
		a = m.M
		r = aB
		goto g
	}
	if q == 0 {
		r = 19697544
		goto g
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, aD, 16884097)
	a = m.M
	r = aC
	goto g
q:
	if 1073741823 < uint64(l2) {
		goto x
	}
	aG = 0
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17])))
	if t == aG {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17]))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18]))) = aI + -1
	Fn2386(m, t)
	a = m.M
	u = t
z:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = base.I32_wrap_i64(l2)
	ac = 8
	*(*int32)(unsafe.Add(a, uint32(u+ac))) = ac
	b = u
	goto e
x:
	if uint64(l2) < 1152921504606846976 {
		goto A
	}
	ad = 3
B:
	B = Fn1781(m, ad)
	a = m.M
	if B != 0 {
		goto C
	}
	b = 0
	goto e
y:
	k = Fn2589(m, 16)
	a = m.M
	if k == 0 {
		aJ = Fn4493(m)
		a = m.M
		b = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19610276
	ab = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = ab + 1
D:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 1
	u = k
	goto z
C:
	F = l2
	C = B + 12
E:
	*(*int32)(unsafe.Add(a, uint32(C))) = base.I32_wrap_i64(F) & 1073741823
	an = int64(uint64(F) >> 30)
	if an != 0 {
		F = an
		C = C + 4
		goto E
	}
	b = B
	goto e
A:
	ad = 2
	goto B
r:
	if 1073741823 < uint64(l3) {
		goto F
	}
	aL = 0
	v = *(*int32)(unsafe.Add(a, _consts[16]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	if w == aL {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17]))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18]))) = aN + -1
	Fn2386(m, w)
	a = m.M
	x = w
H:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = base.I32_wrap_i64(l3)
	ah = 8
	*(*int32)(unsafe.Add(a, uint32(x+ah))) = ah
	c = x
	goto f
F:
	if uint64(l3) < 1152921504606846976 {
		goto I
	}
	ai = 3
J:
	D = Fn1781(m, ai)
	a = m.M
	if D != 0 {
		goto K
	}
	c = 0
	goto f
G:
	l = Fn2589(m, 16)
	a = m.M
	if l == 0 {
		aO = Fn4493(m)
		a = m.M
		c = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 19610276
	ag = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = ag + 1
L:
	Fn2386(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 1
	x = l
	goto H
K:
	G = l3
	E = D + 12
M:
	*(*int32)(unsafe.Add(a, uint32(E))) = base.I32_wrap_i64(G) & 1073741823
	ao = int64(uint64(G) >> 30)
	if ao != 0 {
		G = ao
		E = E + 4
		goto M
	}
	c = D
	goto f
I:
	ai = 2
	goto J
}
func Fn6988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, aj, b, A, ak, h, B, k, l, al, am, C, c, D, E, F int32
	var an, G, H, I, J, K, s, L, ao, N, ap, e, O, P, Q, n int32
	var R, S, aq, ar, t, T, as, u, at, U, V, i, W, au, o, p int32
	var av, aw, X, f, Y, Z, aa, ab, ac, v, ad, ax, ae, ay, w, af int32
	var ag, x, az, aA, y, aB, ah, ai, z, aC, d, q, aD, aE, aF, r int32
	var j int32
	g = 0
	aj = m.G0
	b = aj - 48
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if A == g {
		h = g
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A+4)))
	h = ak
h:
	if -1 < h {
		goto i
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	e = 0
c:
	if e == 0 {
		j = g
		goto a
	}
	O = e + 8
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P < 1 {
		goto j
	}
	Q = 0
	n = Q
	R = P
	S = Q
k:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	t = *(*int32)(unsafe.Add(a, uint32(ar+n)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		u = R
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 1
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	u = as
l:
	at = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(at+n))) = t
	U = S + 1
	if U < u {
		n = n + 4
		R = u
		S = U
		goto k
	}
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if V == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	if i == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		x = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	x = i
e:
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	y = 16
	aB = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 16869159
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 16784084
	*(*int32)(unsafe.Add(a, uint32(b+20))) = x
	*(*int32)(unsafe.Add(a, uint32(b+y))) = 16938492
	ah = -2
	*(*int32)(unsafe.Add(a, uint32(b+36))) = aB & ah
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aA & ah
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16865355
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(b))) = 16881397
	ai = 16777661
	z = 0
	aC = m.G0
	d = aC - y
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	q = Fn5126(m, ai, z)
	a = m.M
	if q < z {
		r = z
		goto b
	}
	if q != 0 {
		goto m
	}
	r = 19619644
b:
	m.G0 = d + 16
	j = r
a:
	m.G0 = b + 48
	return j
i:
	B = 0
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	if l == B {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22]))) = al
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23]))) = am + -1
	Fn2386(m, l)
	a = m.M
	c = l
o:
	if h != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
q:
	H = *(*int32)(unsafe.Add(a, _consts[16]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	s = c + -8
	*(*int32)(unsafe.Add(a, uint32(K))) = s
	L = c + -4
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | ao&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = h
	*(*int32)(unsafe.Add(a, uint32(c+8))) = h
	N = H + 3824
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = s
	e = c
	goto c
f:
	e = G
	goto c
n:
	C = Fn4588(m, 19608672)
	a = m.M
	if C == 0 {
		G = B
		goto f
	}
	c = C
	goto o
p:
	D = Fn2580(m, h, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = D
	if D != 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto g
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	an = Fn4493(m)
	a = m.M
	G = an
	goto f
d:
	au = 0
	o = *(*int32)(unsafe.Add(a, _consts[16]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	if p == au {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47]))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[48]))) = aw + -1
	Fn2386(m, p)
	a = m.M
	f = p
s:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[16]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+3836)))
	ab = aa + 4
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	v = f + -8
	*(*int32)(unsafe.Add(a, uint32(ac))) = v
	ad = f + -4
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac | ax&3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = Y
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = Y
	ae = Z + 3824
	ay = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ay + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab))) = v
	w = f
t:
	if w != 0 {
		x = w
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		j = g
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		j = g
		goto a
	}
	Fn2323(m, e)
	a = m.M
	j = g
	goto a
r:
	X = Fn4588(m, 19611248)
	a = m.M
	if X != 0 {
		f = X
		goto s
	}
	Fn1928(m, 19614452)
	a = m.M
	w = 0
	goto t
m:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aD
	if q == 1 {
		aE = Fn5127(m, d+8, d+4)
		a = m.M
		r = aE
		goto b
	}
	aF = Fn5128(m, d+8, d+4, 0, q)
	a = m.M
	r = aF
	goto b
}
func Fn7001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+56)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+48)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+44)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+40)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+36)))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+32)))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0+52)))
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
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	B = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	b = 0
a:
	return b
}
func Fn7025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, ag, ah, i, r, E, ai, aj, ak, s, F, al, l, G, H int32
	var t, n, I, u, v, w, o, J, p, q, K, x, d, j, L, N int32
	var y, k, z, O, P, g, Q, R, S, T, U, b, h, V, am, an int32
	var e, f, W, X, A, ao, ap, Y, Z, B, C, aa, ab, ac, ad, D int32
	var aq, ar, c int32
	_, _ = aj, ap
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&16 == 0 {
		ag = 0
		ah = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, ah, 16992499)
		a = m.M
		return ag
	}
	i = 0
	r = Fn3380(m, l1, i)
	a = m.M
	if r == 0 {
		c = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 19619052 {
		goto f
	}
	ai = Fn2866(m, E, 19619052)
	a = m.M
	if ai != 0 {
		goto f
	}
	aj = Fn4492(m)
	a = m.M
	s = 0
l:
	F = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if F < 1 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(s+12)))
	l = al
	G = F
m:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if n == 0 {
		p = t
		q = n
		goto c
	}
	if n != t&255 {
		p = t
		q = n
		goto c
	}
	I = 1
	u = H + I
	v = r + I
n:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if o == 0 {
		p = w
		q = o
		goto c
	}
	J = 1
	if o == w&255 {
		u = u + J
		v = v + J
		goto n
	}
	p = w
	q = o
c:
	if q-p&255 == 0 {
		goto o
	}
	K = G + -1
	if K == 0 {
		goto g
	}
	l = l + 40
	G = K
	goto m
a:
	return c
g:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn4467(m, ar, 16998256)
	a = m.M
	c = aq
	goto a
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = ak
	goto l
o:
	x = 0
	d = Fn3310(m, 16937149)
	a = m.M
	if d == x {
		b = x
		goto b
	}
	j = Fn3310(m, 16937165)
	a = m.M
	if j != 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		b = x
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	y = 0
	if N == y {
		U = y
		goto h
	}
	b = y
b:
	if b == 0 {
		c = i
		goto a
	}
	h = Fn2579(m, 8)
	a = m.M
	if h == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < V {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = V + 1
r:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = l0
	if h != 0 {
		goto s
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, an, 16840984)
	a = m.M
	f = am
i:
	if f != 0 {
		goto t
	}
	Fn2582(m, h)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		c = i
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	A = 0
	if X == A {
		D = A
		goto d
	}
	c = A
	goto a
h:
	Fn2323(m, d)
	a = m.M
	b = U
	goto b
p:
	k = Fn4799(m, d)
	a = m.M
	if k != 0 {
		goto u
	}
	g = 0
e:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto j
	}
	Fn2323(m, j)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		b = g
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		b = g
		goto b
	}
	U = g
	goto h
u:
	z = Fn2349(m, k, j)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		g = z
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		g = z
		goto e
	}
	Fn2323(m, k)
	a = m.M
	g = z
	goto e
d:
	Fn2323(m, b)
	a = m.M
	return D
t:
	C = Fn903(m, b, f)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto k
	}
	Fn2323(m, f)
	a = m.M
k:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		c = C
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		c = C
		goto a
	}
	D = C
	goto d
q:
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = Fn1228(m, ao)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		c = i
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	B = 0
	if Z == B {
		D = B
		goto d
	}
	c = B
	goto a
s:
	e = Fn4588(m, 19576388)
	a = m.M
	if e == 0 {
		f = 0
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 3062
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 16937180
	*(*int32)(unsafe.Add(a, uint32(e+8))) = h
	f = e
	goto i
}
func Fn7030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ag, q, c, I, b, ah, ai, J, aj, ak, d, r, al, am, s, K int32
	var an, l, ao, ap, L, aq, ar, e, t, as, at, u, N, au, n, av int32
	var aw, O, ax, ay, f, v, az, aA, w, P, o, aB, aC, Q, aD, aE int32
	var g, x, aF, aG, y, R, z, S, aH, A, T, aI, h, aJ, aK, U int32
	var aL, aM, i, B, aN, aO, C, V, D, W, E, F, X, aP, Y, j int32
	var aQ, aR, Z, aS, aT, k, G, aU, aV, H, aa, ab, ac, aW, ad, ae int32
	var af, p int32
	if !(1 <= l3) {
		return 0
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = l3
	c = ag
r:
	I = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	b = I & 255
	if I < 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(ah) < uint32(b) {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	J = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < ai-J {
		d = J
		goto e
	}
t:
	aj = Fn3247(m, l4, 1, b)
	a = m.M
	if 0 <= aj {
		goto u
	}
	K = -1
v:
	if K < 0 {
		goto a
	}
	ab = 1
	ac = -1
w:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	ad = aW + ab
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad
	ae = 0
	af = q + ac
	if ae < af {
		q = af
		c = ad
		goto r
	}
	p = ae
c:
	return p
b:
	ab = 2
	ac = -2
	goto w
a:
	p = -4
	goto c
s:
	if q != 1 {
		goto x
	}
	return -2
e:
	r = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	al = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch al + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(r+d<<2))) = b
	s = d
f:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = s + 1
	K = 0
	goto v
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	d = ak
	goto e
z:
	*(*uint16)(unsafe.Add(a, uint32(r+d<<1))) = uint16(b)
	s = d
	goto f
y:
	*(*uint8)(unsafe.Add(a, uint32(r+d))) = uint8(b)
	am = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	s = am
	goto f
x:
	switch b + -161 {
	case 0:
		goto A
	default:
	case 7:
		goto B
	}
g:
	z = b & 127 << 3
	S = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[121])))
	if S == 0 {
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	A = aH ^ 128
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[122]))))
	if uint32(A) < uint32(T) {
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[123]))))
	if uint32(aI) < uint32(A) {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(S+(A-T)<<1))))
	if h == 65534 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aJ) < uint32(h) {
		goto C
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	U = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aK-U {
		i = U
		goto h
	}
C:
	aL = Fn3247(m, l4, 1, h)
	a = m.M
	if 0 <= aL {
		goto D
	}
	V = -1
E:
	if 0 <= V {
		goto b
	}
	goto a
F:
	o = 183
	aB = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aB) < uint32(o) {
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aC-Q {
		g = Q
		goto i
	}
G:
	aD = Fn3247(m, l4, 1, o)
	a = m.M
	if 0 <= aD {
		goto H
	}
	R = -1
I:
	if 0 <= R {
		goto b
	}
	goto a
B:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if au != 68 {
		goto g
	}
	n = 8213
	av = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(av) < uint32(n) {
		goto J
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	O = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aw-O {
		f = O
		goto j
	}
J:
	ax = Fn3247(m, l4, 1, n)
	a = m.M
	if 0 <= ax {
		goto K
	}
	P = -1
L:
	if 0 <= P {
		goto b
	}
	goto a
A:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	switch an + -164 {
	case 0:
		goto F
	default:
		goto g
	case 6:
	}
	l = 8212
	ao = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(ao) < uint32(l) {
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	L = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < ap-L {
		e = L
		goto k
	}
M:
	aq = Fn3247(m, l4, 1, l)
	a = m.M
	if 0 <= aq {
		goto N
	}
	N = -1
O:
	if N < 0 {
		goto a
	}
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	as = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch as + -1 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(t+e<<2))) = l
	u = e
l:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = u + 1
	N = 0
	goto O
N:
	ar = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	e = ar
	goto k
Q:
	*(*uint16)(unsafe.Add(a, uint32(t+e<<1))) = uint16(l)
	u = e
	goto l
P:
	*(*uint8)(unsafe.Add(a, uint32(t+e))) = uint8(l)
	at = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	u = at
	goto l
j:
	v = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	az = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch az + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(v+f<<2))) = n
	w = f
m:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = w + 1
	P = 0
	goto L
K:
	ay = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	f = ay
	goto j
S:
	*(*uint16)(unsafe.Add(a, uint32(v+f<<1))) = uint16(n)
	w = f
	goto m
R:
	*(*uint8)(unsafe.Add(a, uint32(v+f))) = uint8(n)
	aA = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	w = aA
	goto m
i:
	x = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aF + -1 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(x+g<<2))) = o
	y = g
n:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = y + 1
	R = 0
	goto I
H:
	aE = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	g = aE
	goto i
U:
	*(*uint16)(unsafe.Add(a, uint32(x+g<<1))) = uint16(o)
	y = g
	goto n
T:
	*(*uint8)(unsafe.Add(a, uint32(x+g))) = uint8(o)
	aG = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	y = aG
	goto n
d:
	D = b << 3
	W = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[124])))
	if W != 0 {
		goto V
	}
	return 1
h:
	B = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aN + -1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(B+i<<2))) = h
	C = i
o:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = C + 1
	V = 0
	goto E
D:
	aM = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	i = aM
	goto h
X:
	*(*uint16)(unsafe.Add(a, uint32(B+i<<1))) = uint16(h)
	C = i
	goto o
W:
	*(*uint8)(unsafe.Add(a, uint32(B+i))) = uint8(h)
	aO = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	C = aO
	goto o
V:
	E = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+E))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[125]))))
	if uint32(F) < uint32(X) {
		p = E
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[126]))))
	if uint32(aP) < uint32(F) {
		p = E
		goto c
	}
	Y = 1
	j = int32(*(*uint16)(unsafe.Add(a, uint32(W+(F-X)<<(uint(Y)%32)))))
	if j == 65534 {
		p = Y
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aQ) < uint32(j) {
		goto Y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	Z = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aR-Z {
		k = Z
		goto p
	}
Y:
	aS = Fn3247(m, l4, 1, j)
	a = m.M
	if 0 <= aS {
		goto Z
	}
	aa = -1
aa:
	if 0 <= aa {
		goto b
	}
	goto a
p:
	G = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aU + -1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(G+k<<2))) = j
	H = k
q:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = H + 1
	aa = 0
	goto aa
Z:
	aT = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	k = aT
	goto p
ac:
	*(*uint16)(unsafe.Add(a, uint32(G+k<<1))) = uint16(j)
	H = k
	goto q
ab:
	*(*uint8)(unsafe.Add(a, uint32(G+k))) = uint8(j)
	aV = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	H = aV
	goto q
}
func Fn7042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, ag, ah, i, r, E, ai, aj, ak, s, F, al, l, G, H int32
	var t, n, I, u, v, w, o, J, p, q, K, x, d, j, L, N int32
	var y, k, z, O, P, g, Q, R, S, T, U, b, h, V, am, an int32
	var e, f, W, X, A, ao, ap, Y, Z, B, C, aa, ab, ac, ad, D int32
	var aq, ar, c int32
	_, _ = aj, ap
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&16 == 0 {
		ag = 0
		ah = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, ah, 16992499)
		a = m.M
		return ag
	}
	i = 0
	r = Fn3380(m, l1, i)
	a = m.M
	if r == 0 {
		c = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 19619052 {
		goto f
	}
	ai = Fn2866(m, E, 19619052)
	a = m.M
	if ai != 0 {
		goto f
	}
	aj = Fn4492(m)
	a = m.M
	s = 0
l:
	F = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if F < 1 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(s+12)))
	l = al
	G = F
m:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if n == 0 {
		p = t
		q = n
		goto c
	}
	if n != t&255 {
		p = t
		q = n
		goto c
	}
	I = 1
	u = H + I
	v = r + I
n:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if o == 0 {
		p = w
		q = o
		goto c
	}
	J = 1
	if o == w&255 {
		u = u + J
		v = v + J
		goto n
	}
	p = w
	q = o
c:
	if q-p&255 == 0 {
		goto o
	}
	K = G + -1
	if K == 0 {
		goto g
	}
	l = l + 40
	G = K
	goto m
a:
	return c
g:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn4467(m, ar, 16998256)
	a = m.M
	c = aq
	goto a
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = ak
	goto l
o:
	x = 0
	d = Fn3310(m, 16937149)
	a = m.M
	if d == x {
		b = x
		goto b
	}
	j = Fn3310(m, 16937165)
	a = m.M
	if j != 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		b = x
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	y = 0
	if N == y {
		U = y
		goto h
	}
	b = y
b:
	if b == 0 {
		c = i
		goto a
	}
	h = Fn2579(m, 8)
	a = m.M
	if h == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < V {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = V + 1
r:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = l0
	if h != 0 {
		goto s
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, an, 16840984)
	a = m.M
	f = am
i:
	if f != 0 {
		goto t
	}
	Fn2582(m, h)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		c = i
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	A = 0
	if X == A {
		D = A
		goto d
	}
	c = A
	goto a
h:
	Fn2323(m, d)
	a = m.M
	b = U
	goto b
p:
	k = Fn4799(m, d)
	a = m.M
	if k != 0 {
		goto u
	}
	g = 0
e:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto j
	}
	Fn2323(m, j)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		b = g
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		b = g
		goto b
	}
	U = g
	goto h
u:
	z = Fn2349(m, k, j)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		g = z
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		g = z
		goto e
	}
	Fn2323(m, k)
	a = m.M
	g = z
	goto e
d:
	Fn2323(m, b)
	a = m.M
	return D
t:
	C = Fn903(m, b, f)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto k
	}
	Fn2323(m, f)
	a = m.M
k:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		c = C
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		c = C
		goto a
	}
	D = C
	goto d
q:
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = Fn1228(m, ao)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		c = i
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	B = 0
	if Z == B {
		D = B
		goto d
	}
	c = B
	goto a
s:
	e = Fn4588(m, 19576388)
	a = m.M
	if e == 0 {
		f = 0
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 3078
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 16937180
	*(*int32)(unsafe.Add(a, uint32(e+8))) = h
	f = e
	goto i
}
func Fn7050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, ag, ah, i, r, E, ai, aj, ak, s, F, al, l, G, H int32
	var t, n, I, u, v, w, o, J, p, q, K, x, d, j, L, N int32
	var y, k, z, O, P, g, Q, R, S, T, U, b, h, V, am, an int32
	var e, f, W, X, A, ao, ap, Y, Z, B, C, aa, ab, ac, ad, D int32
	var aq, ar, c int32
	_, _ = aj, ap
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&16 == 0 {
		ag = 0
		ah = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, ah, 16992499)
		a = m.M
		return ag
	}
	i = 0
	r = Fn3380(m, l1, i)
	a = m.M
	if r == 0 {
		c = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 19619052 {
		goto f
	}
	ai = Fn2866(m, E, 19619052)
	a = m.M
	if ai != 0 {
		goto f
	}
	aj = Fn4492(m)
	a = m.M
	s = 0
l:
	F = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if F < 1 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(s+12)))
	l = al
	G = F
m:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if n == 0 {
		p = t
		q = n
		goto c
	}
	if n != t&255 {
		p = t
		q = n
		goto c
	}
	I = 1
	u = H + I
	v = r + I
n:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if o == 0 {
		p = w
		q = o
		goto c
	}
	J = 1
	if o == w&255 {
		u = u + J
		v = v + J
		goto n
	}
	p = w
	q = o
c:
	if q-p&255 == 0 {
		goto o
	}
	K = G + -1
	if K == 0 {
		goto g
	}
	l = l + 40
	G = K
	goto m
a:
	return c
g:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn4467(m, ar, 16998256)
	a = m.M
	c = aq
	goto a
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = ak
	goto l
o:
	x = 0
	d = Fn3310(m, 16937149)
	a = m.M
	if d == x {
		b = x
		goto b
	}
	j = Fn3310(m, 16937165)
	a = m.M
	if j != 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		b = x
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	y = 0
	if N == y {
		U = y
		goto h
	}
	b = y
b:
	if b == 0 {
		c = i
		goto a
	}
	h = Fn2579(m, 8)
	a = m.M
	if h == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < V {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = V + 1
r:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = l0
	if h != 0 {
		goto s
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, an, 16840984)
	a = m.M
	f = am
i:
	if f != 0 {
		goto t
	}
	Fn2582(m, h)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		c = i
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	A = 0
	if X == A {
		D = A
		goto d
	}
	c = A
	goto a
h:
	Fn2323(m, d)
	a = m.M
	b = U
	goto b
p:
	k = Fn4799(m, d)
	a = m.M
	if k != 0 {
		goto u
	}
	g = 0
e:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto j
	}
	Fn2323(m, j)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		b = g
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		b = g
		goto b
	}
	U = g
	goto h
u:
	z = Fn2349(m, k, j)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		g = z
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		g = z
		goto e
	}
	Fn2323(m, k)
	a = m.M
	g = z
	goto e
d:
	Fn2323(m, b)
	a = m.M
	return D
t:
	C = Fn903(m, b, f)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto k
	}
	Fn2323(m, f)
	a = m.M
k:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		c = C
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		c = C
		goto a
	}
	D = C
	goto d
q:
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = Fn1228(m, ao)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		c = i
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	B = 0
	if Z == B {
		D = B
		goto d
	}
	c = B
	goto a
s:
	e = Fn4588(m, 19576388)
	a = m.M
	if e == 0 {
		f = 0
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 3085
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 16937180
	*(*int32)(unsafe.Add(a, uint32(e+8))) = h
	f = e
	goto i
}
func Fn7093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, ag, ah, i, r, E, ai, aj, ak, s, F, al, l, G, H int32
	var t, n, I, u, v, w, o, J, p, q, K, x, d, j, L, N int32
	var y, k, z, O, P, g, Q, R, S, T, U, b, h, V, am, an int32
	var e, f, W, X, A, ao, ap, Y, Z, B, C, aa, ab, ac, ad, D int32
	var aq, ar, c int32
	_, _ = aj, ap
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&16 == 0 {
		ag = 0
		ah = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, ah, 16992499)
		a = m.M
		return ag
	}
	i = 0
	r = Fn3380(m, l1, i)
	a = m.M
	if r == 0 {
		c = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 19619052 {
		goto f
	}
	ai = Fn2866(m, E, 19619052)
	a = m.M
	if ai != 0 {
		goto f
	}
	aj = Fn4492(m)
	a = m.M
	s = 0
l:
	F = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if F < 1 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(s+12)))
	l = al
	G = F
m:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if n == 0 {
		p = t
		q = n
		goto c
	}
	if n != t&255 {
		p = t
		q = n
		goto c
	}
	I = 1
	u = H + I
	v = r + I
n:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if o == 0 {
		p = w
		q = o
		goto c
	}
	J = 1
	if o == w&255 {
		u = u + J
		v = v + J
		goto n
	}
	p = w
	q = o
c:
	if q-p&255 == 0 {
		goto o
	}
	K = G + -1
	if K == 0 {
		goto g
	}
	l = l + 40
	G = K
	goto m
a:
	return c
g:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn4467(m, ar, 16998256)
	a = m.M
	c = aq
	goto a
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = ak
	goto l
o:
	x = 0
	d = Fn3310(m, 16937149)
	a = m.M
	if d == x {
		b = x
		goto b
	}
	j = Fn3310(m, 16937165)
	a = m.M
	if j != 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		b = x
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	y = 0
	if N == y {
		U = y
		goto h
	}
	b = y
b:
	if b == 0 {
		c = i
		goto a
	}
	h = Fn2579(m, 8)
	a = m.M
	if h == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < V {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = V + 1
r:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = l0
	if h != 0 {
		goto s
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, an, 16840984)
	a = m.M
	f = am
i:
	if f != 0 {
		goto t
	}
	Fn2582(m, h)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		c = i
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	A = 0
	if X == A {
		D = A
		goto d
	}
	c = A
	goto a
h:
	Fn2323(m, d)
	a = m.M
	b = U
	goto b
p:
	k = Fn4799(m, d)
	a = m.M
	if k != 0 {
		goto u
	}
	g = 0
e:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto j
	}
	Fn2323(m, j)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		b = g
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		b = g
		goto b
	}
	U = g
	goto h
u:
	z = Fn2349(m, k, j)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		g = z
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		g = z
		goto e
	}
	Fn2323(m, k)
	a = m.M
	g = z
	goto e
d:
	Fn2323(m, b)
	a = m.M
	return D
t:
	C = Fn903(m, b, f)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto k
	}
	Fn2323(m, f)
	a = m.M
k:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		c = C
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		c = C
		goto a
	}
	D = C
	goto d
q:
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = Fn1228(m, ao)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		c = i
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	B = 0
	if Z == B {
		D = B
		goto d
	}
	c = B
	goto a
s:
	e = Fn4588(m, 19576388)
	a = m.M
	if e == 0 {
		f = 0
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 3125
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 16937180
	*(*int32)(unsafe.Add(a, uint32(e+8))) = h
	f = e
	goto i
}
func Fn7097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var p, c, d, x, y, z, b, g, e, A, h, q, i, r, B, j int32
	var k, C, l, s, n, D, E, t, u, F, v, w, G, o, H, f int32
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= p {
		goto d
	}
	c = l7
	d = p
h:
	switch l2 + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3+d<<2)))
	b = z
e:
	if uint32(b) <= 127 {
		e = b
		goto b
	}
	if b != 165 {
		goto k
	}
	e = 92
b:
	if 1 <= c {
		goto l
	}
	return -1
a:
	return f
d:
	f = 0
	goto a
j:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l3+d<<1))))
	b = y
	goto e
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l3+d))))
	b = x
	goto e
f:
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	o = G + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
	H = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = H + w
	if o < l5 {
		c = c + v
		d = o
		goto h
	}
	goto d
m:
	h = int32(uint32(b)>>5) & 134217720
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	if q == 0 {
		goto c
	}
	i = b & 255
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[128]))))
	if uint32(i) < uint32(r) {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[129]))))
	if uint32(B) < uint32(i) {
		goto c
	}
	j = int32(*(*int16)(unsafe.Add(a, uint32(q+(i-r)<<1))))
	if j != -1 {
		goto n
	}
c:
	if b == 65340 {
		k = 8512
		goto g
	}
	f = g
	goto a
k:
	if b == 8254 {
		e = 126
		goto b
	}
	if uint32(b+-65377) < 63 {
		goto o
	}
	g = 1
	if 65535 < uint32(b) {
		f = g
		goto a
	}
	if 2 <= c {
		goto m
	}
	return -1
o:
	e = b + 64
	goto b
l:
	A = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(e)
	v = -1
	w = 1
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(l6)))
	l = int32(uint32(k&65280)>>8) + -33
	if uint32(l&510) < 62 {
		goto p
	}
	s = 193
q:
	n = 1
	D = s + int32(uint32(l)>>(uint(n)%32))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(l6)))
	t = (0-l&n)&94 + (k+223)&65535
	if uint32(t&255) < 63 {
		goto r
	}
	u = 65
s:
	F = u + t
	*(*uint8)(unsafe.Add(a, uint32(E+n))) = uint8(F)
	v = -2
	w = 2
	goto f
n:
	if j < 0 {
		f = g
		goto a
	}
	k = j
	goto g
p:
	s = 129
	goto q
r:
	u = 64
	goto s
}
func Fn7109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, ag, ah, i, r, E, ai, aj, ak, s, F, al, l, G, H int32
	var t, n, I, u, v, w, o, J, p, q, K, x, d, j, L, N int32
	var y, k, z, O, P, g, Q, R, S, T, U, b, h, V, am, an int32
	var e, f, W, X, A, ao, ap, Y, Z, B, C, aa, ab, ac, ad, D int32
	var aq, ar, c int32
	_, _ = aj, ap
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&16 == 0 {
		ag = 0
		ah = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, ah, 16992499)
		a = m.M
		return ag
	}
	i = 0
	r = Fn3380(m, l1, i)
	a = m.M
	if r == 0 {
		c = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 19619052 {
		goto f
	}
	ai = Fn2866(m, E, 19619052)
	a = m.M
	if ai != 0 {
		goto f
	}
	aj = Fn4492(m)
	a = m.M
	s = 0
l:
	F = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if F < 1 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(s+12)))
	l = al
	G = F
m:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if n == 0 {
		p = t
		q = n
		goto c
	}
	if n != t&255 {
		p = t
		q = n
		goto c
	}
	I = 1
	u = H + I
	v = r + I
n:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if o == 0 {
		p = w
		q = o
		goto c
	}
	J = 1
	if o == w&255 {
		u = u + J
		v = v + J
		goto n
	}
	p = w
	q = o
c:
	if q-p&255 == 0 {
		goto o
	}
	K = G + -1
	if K == 0 {
		goto g
	}
	l = l + 40
	G = K
	goto m
a:
	return c
g:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn4467(m, ar, 16998256)
	a = m.M
	c = aq
	goto a
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = ak
	goto l
o:
	x = 0
	d = Fn3310(m, 16937149)
	a = m.M
	if d == x {
		b = x
		goto b
	}
	j = Fn3310(m, 16937165)
	a = m.M
	if j != 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		b = x
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	y = 0
	if N == y {
		U = y
		goto h
	}
	b = y
b:
	if b == 0 {
		c = i
		goto a
	}
	h = Fn2579(m, 8)
	a = m.M
	if h == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < V {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = V + 1
r:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = l0
	if h != 0 {
		goto s
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, an, 16840984)
	a = m.M
	f = am
i:
	if f != 0 {
		goto t
	}
	Fn2582(m, h)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		c = i
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	A = 0
	if X == A {
		D = A
		goto d
	}
	c = A
	goto a
h:
	Fn2323(m, d)
	a = m.M
	b = U
	goto b
p:
	k = Fn4799(m, d)
	a = m.M
	if k != 0 {
		goto u
	}
	g = 0
e:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto j
	}
	Fn2323(m, j)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		b = g
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		b = g
		goto b
	}
	U = g
	goto h
u:
	z = Fn2349(m, k, j)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		g = z
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		g = z
		goto e
	}
	Fn2323(m, k)
	a = m.M
	g = z
	goto e
d:
	Fn2323(m, b)
	a = m.M
	return D
t:
	C = Fn903(m, b, f)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto k
	}
	Fn2323(m, f)
	a = m.M
k:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		c = C
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		c = C
		goto a
	}
	D = C
	goto d
q:
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = Fn1228(m, ao)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		c = i
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	B = 0
	if Z == B {
		D = B
		goto d
	}
	c = B
	goto a
s:
	e = Fn4588(m, 19576388)
	a = m.M
	if e == 0 {
		f = 0
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 3139
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 16937180
	*(*int32)(unsafe.Add(a, uint32(e+8))) = h
	f = e
	goto i
}
func Fn7120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, ag, ah, i, r, E, ai, aj, ak, s, F, al, l, G, H int32
	var t, n, I, u, v, w, o, J, p, q, K, x, d, j, L, N int32
	var y, k, z, O, P, g, Q, R, S, T, U, b, h, V, am, an int32
	var e, f, W, X, A, ao, ap, Y, Z, B, C, aa, ab, ac, ad, D int32
	var aq, ar, c int32
	_, _ = aj, ap
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&16 == 0 {
		ag = 0
		ah = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, ah, 16992499)
		a = m.M
		return ag
	}
	i = 0
	r = Fn3380(m, l1, i)
	a = m.M
	if r == 0 {
		c = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 19619052 {
		goto f
	}
	ai = Fn2866(m, E, 19619052)
	a = m.M
	if ai != 0 {
		goto f
	}
	aj = Fn4492(m)
	a = m.M
	s = 0
l:
	F = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if F < 1 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(s+12)))
	l = al
	G = F
m:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if n == 0 {
		p = t
		q = n
		goto c
	}
	if n != t&255 {
		p = t
		q = n
		goto c
	}
	I = 1
	u = H + I
	v = r + I
n:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if o == 0 {
		p = w
		q = o
		goto c
	}
	J = 1
	if o == w&255 {
		u = u + J
		v = v + J
		goto n
	}
	p = w
	q = o
c:
	if q-p&255 == 0 {
		goto o
	}
	K = G + -1
	if K == 0 {
		goto g
	}
	l = l + 40
	G = K
	goto m
a:
	return c
g:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn4467(m, ar, 16998256)
	a = m.M
	c = aq
	goto a
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = ak
	goto l
o:
	x = 0
	d = Fn3310(m, 16937149)
	a = m.M
	if d == x {
		b = x
		goto b
	}
	j = Fn3310(m, 16937165)
	a = m.M
	if j != 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		b = x
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	y = 0
	if N == y {
		U = y
		goto h
	}
	b = y
b:
	if b == 0 {
		c = i
		goto a
	}
	h = Fn2579(m, 8)
	a = m.M
	if h == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < V {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = V + 1
r:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = l0
	if h != 0 {
		goto s
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, an, 16840984)
	a = m.M
	f = am
i:
	if f != 0 {
		goto t
	}
	Fn2582(m, h)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		c = i
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	A = 0
	if X == A {
		D = A
		goto d
	}
	c = A
	goto a
h:
	Fn2323(m, d)
	a = m.M
	b = U
	goto b
p:
	k = Fn4799(m, d)
	a = m.M
	if k != 0 {
		goto u
	}
	g = 0
e:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto j
	}
	Fn2323(m, j)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		b = g
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		b = g
		goto b
	}
	U = g
	goto h
u:
	z = Fn2349(m, k, j)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		g = z
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		g = z
		goto e
	}
	Fn2323(m, k)
	a = m.M
	g = z
	goto e
d:
	Fn2323(m, b)
	a = m.M
	return D
t:
	C = Fn903(m, b, f)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto k
	}
	Fn2323(m, f)
	a = m.M
k:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		c = C
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		c = C
		goto a
	}
	D = C
	goto d
q:
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = Fn1228(m, ao)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		c = i
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	B = 0
	if Z == B {
		D = B
		goto d
	}
	c = B
	goto a
s:
	e = Fn4588(m, 19576388)
	a = m.M
	if e == 0 {
		f = 0
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 3149
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 16937180
	*(*int32)(unsafe.Add(a, uint32(e+8))) = h
	f = e
	goto i
}
func Fn7189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, h, B, b, C, D, E, d, F, G, H, l, I, n, J, K int32
	var L, f, i, o, N, O, P, p, Q, R, S, q, T, r, U, c int32
	var g, V, W, s, t, u, X, Y, j, v, Z, aa, w, x, y, ab int32
	var ac, k, z, ad, ae, af, e int32
	_, _ = I, L
	A = m.G0
	h = A - 16
	m.G0 = h
	if uint32(l2+-1) < 2 {
		goto c
	}
	B = Fn4626(m, 16793174, l2, 1, 2)
	a = m.M
	if B != 0 {
		goto c
	}
	e = 0
a:
	m.G0 = h + 16
	return e
c:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if D&16 != 0 {
		goto f
	}
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	if b != 19619644 {
		goto g
	}
	l = 16896318
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16842761
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(d))) = 16793174
	I = Fn4454(m, F, 16823403, d)
	a = m.M
	m.G0 = d + 16
	e = 0
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if n == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	L = Fn4454(m, K, 16918412, h)
	a = m.M
	e = J
	goto a
g:
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+12)))
	l = H
	goto h
i:
	f = *(*int32)(unsafe.Add(a, uint32(b+16)))
	i = f & 32
	switch int32(uint32(f)>>2)&7 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if i == 0 {
		goto l
	}
	if f&64 != 0 {
		goto m
	}
	q = 28
n:
	r = b + q
o:
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	c = U
b:
	if l2 < 2 {
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if 1114111 < uint32(c) {
		s = 0
		goto q
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[54]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<8|c&127<<1)+uint32(_consts[55]))))
	s = W
q:
	t = 4
	u = s << (uint(t) % 32)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[56]))))
	if X&t == 0 {
		j = -1
		goto r
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[130]))))
	j = Y
r:
	if 0 <= j {
		z = j
		goto d
	}
	if g == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	e = g
	goto a
k:
	if i == 0 {
		goto s
	}
	if f&64 != 0 {
		goto t
	}
	p = 28
u:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b+p))))
	c = Q
	goto b
j:
	if i == 0 {
		goto v
	}
	if f&64 != 0 {
		goto w
	}
	o = 28
x:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b+o))))
	c = N
	goto b
v:
	O = *(*int32)(unsafe.Add(a, uint32(b+28)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	c = P
	goto b
w:
	o = 20
	goto x
s:
	R = *(*int32)(unsafe.Add(a, uint32(b+28)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	c = S
	goto b
t:
	p = 20
	goto u
l:
	T = *(*int32)(unsafe.Add(a, uint32(b+28)))
	r = T
	goto o
m:
	q = 20
	goto n
e:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, af, 16793114)
	a = m.M
	e = ae
	goto a
d:
	ad = Fn1784(m, z)
	a = m.M
	e = ad
	goto a
p:
	if 1114111 < uint32(c) {
		w = 0
		goto y
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[54]))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<8|c&127<<1)+uint32(_consts[55]))))
	w = aa
y:
	x = 4
	y = w << (uint(x) % 32)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[56]))))
	if ab&x == 0 {
		k = -1
		goto z
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[130]))))
	k = ac
z:
	if k < 0 {
		goto e
	}
	z = k
	goto d
}
func Fn7193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, r, e, I, J, K, b, L, N, O, s, P, t, Q, R, S int32
	var d, h, u, T, U, V, v, W, X, Y, w, Z, x, i, c, aa int32
	var ab, y, z, f, j, A, k, l, B, C, D, n, E, ac, F, o int32
	var p, ad, ae, af, G, g, ag, q int32
	_, _ = P, S
	H = m.G0
	r = 16
	e = H - r
	m.G0 = e
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&r != 0 {
		goto f
	}
	K = m.G0
	b = K - 16
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	if l1 != 19619644 {
		goto g
	}
	s = 16896318
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16842761
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(b))) = 16879860
	P = Fn4454(m, L, 16823403, b)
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
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	S = Fn4454(m, R, 16918018, e)
	a = m.M
	q = Q
	goto d
g:
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	s = O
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
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[131]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<8|c&127<<1)+uint32(_consts[132]))))
	y = c
	z = ab
p:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(z*9)+uint32(_consts[133]))))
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
	ad = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ae = m.T0[ad].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+1))))
	if af != 0 {
		goto t
	}
	G = 0
u:
	g = G
b:
	ag = Fn1784(m, g)
	a = m.M
	q = ag
	goto d
k:
	if h == 0 {
		goto v
	}
	if d&64 != 0 {
		goto w
	}
	v = 28
x:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l1+v))))
	c = W
	goto a
j:
	if h == 0 {
		goto y
	}
	if d&64 != 0 {
		goto z
	}
	u = 28
A:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	c = T
	goto a
y:
	U = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	c = V
	goto a
z:
	u = 20
	goto A
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	c = Y
	goto a
w:
	v = 20
	goto x
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	x = Z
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
B:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if ac == A {
		goto C
	}
	F = E + -1
	if F == 0 {
		o = C
		goto c
	}
	n = n + 4
	E = F
	goto B
D:
	o = 0
	goto c
s:
	B = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if B != 0 {
		l = B
		goto r
	}
	goto D
C:
	p = 1
	goto e
t:
	G = f
	goto u
}
func Fn7231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, g, n, H, d, I, o, J, p, q, K, L, h, N, b, r int32
	var i, O, P, Q, j, s, t, f, R, S, u, v, e, w, x, y int32
	var k, T, U, V, z, A, W, l, B, C, D, E, F, c int32
	_ = S
	G = m.G0
	g = G - 16
	m.G0 = g
	if l2 == 2 {
		goto c
	}
	n = 2
	H = Fn4626(m, 16780303, l2, n, n)
	a = m.M
	if H != 0 {
		goto c
	}
	c = 0
a:
	m.G0 = g + 16
	return c
c:
	d = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = Fn1425(m, I)
	a = m.M
	if o < d {
		c = d
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = 0
	q = Fn1806(m, J, g+14, 2, 31)
	a = m.M
	if q < p {
		h = p
		goto d
	}
	if uint32(q) < 3 {
		h = 1
		goto d
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, L, 16786276)
	a = m.M
	h = K
d:
	if h == 0 {
		c = d
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	b = Fn1784(m, o)
	a = m.M
	if b == 0 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if i == 19614240 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if O&536870912 != 0 {
		goto b
	}
	P = Fn2866(m, i, 19614240)
	a = m.M
	if P != 0 {
		goto b
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	j = -1
h:
	if -1 < j {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		c = d
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		c = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = d
	goto a
i:
	if j != 0 {
		goto j
	}
	f = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = 44
	R = *(*int32)(unsafe.Add(a, _consts[134]))
	S = Fn4495(m, R, f, f)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		c = f
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		c = f
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = f
	goto a
b:
	Q = Fn1989(m, r, b)
	a = m.M
	j = Q
	goto h
j:
	e = Fn1784(m, N)
	a = m.M
	if e != 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = d
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = d
	goto a
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = *(*int32)(unsafe.Add(a, uint32(y+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if T&32 != 0 {
		goto l
	}
	if k == 19614240 {
		goto m
	}
	U = Fn2866(m, k, 19614240)
	a = m.M
	if U == 0 {
		goto n
	}
m:
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, V, 16789825)
	a = m.M
	l = -1
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto g
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto g
	}
	Fn2323(m, e)
	a = m.M
g:
	F = 0
	if l < F {
		c = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
	c = 19619644
	goto a
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 1
o:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
p:
	W = Fn1946(m, y, b, e)
	a = m.M
	l = W
	goto e
n:
	Fn4503(m, 16937485, 2799)
	a = m.M
	l = -1
	goto e
}
func Fn7336(m *base.Module, l0 int32) {
	a := m.M
	var aj, e, y, z, ak, al, am, A, an, ao, h, i, ap, aq, B, d int32
	var C, D, E, F, G, n, H, ar, I, as, b, at, J, K, L, N int32
	var au, f, O, av, aw, c, ax, o, ay, az, aA, P, Q, aB, p, aC int32
	var q, r, aD, aE, aF, R, S, aG, s, aH, t, aI, aJ, aK, T, U int32
	var aL, u, j, aM, v, aN, aO, aP, V, W, aQ, w, aR, g, k, aS int32
	var X, x, Y, Z, aa, ab, ac, ad, ae, af, aT, aU, ag, l, ah, ai int32
	aj = m.G0
	e = aj - 32
	m.G0 = e
	y = l0 + 58
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if z&1 == 0 {
		goto b
	}
	ak = z & 254
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ak)
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	A = am + 88
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = al
	ao = 0
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	if i == ao {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48]))) = aq + -1
	Fn2386(m, i)
	a = m.M
	d = i
k:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[16]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	n = d + -8
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	H = d + -4
	ar = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | ar&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = C
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = C
	I = D + 3824
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = as + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = n
	b = d
l:
	if b == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = *(*int32)(unsafe.Add(a, uint32(at+12)))
	K = Fn9547(m, J, 46)
	a = m.M
	if K != 0 {
		goto m
	}
	L = J
n:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	N = e + 16
	au = m.G0
	f = au - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	O = f + 12
	Fn3245(m, O)
	a = m.M
	av = Fn3325(m, O, 16924622, N)
	a = m.M
	if -1 < av {
		goto o
	}
	Fn3249(m, f+12)
	a = m.M
	c = 0
p:
	m.G0 = f + 48
	if c == 0 {
		goto a
	}
	ax = 19716328
	o = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if ay&32 != 0 {
		goto q
	}
	if o == 19614240 {
		goto r
	}
	az = Fn2866(m, o, 19614240)
	a = m.M
	if az == 0 {
		goto s
	}
r:
	aA = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aA, 16789825)
	a = m.M
	p = -1
e:
	if p < 0 {
		goto a
	}
	aC = 19711360
	q = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if aD&32 != 0 {
		goto t
	}
	if r == 19614240 {
		goto u
	}
	aE = Fn2866(m, r, 19614240)
	a = m.M
	if aE == 0 {
		goto v
	}
u:
	aF = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aF, 16789825)
	a = m.M
	s = -1
f:
	if s < 0 {
		goto a
	}
	aH = 19712724
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if aI&32 != 0 {
		goto w
	}
	if t == 19614240 {
		goto x
	}
	aJ = Fn2866(m, t, 19614240)
	a = m.M
	if aJ == 0 {
		goto y
	}
x:
	aK = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aK, 16789825)
	a = m.M
	u = -1
g:
	if u < 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if j == 0 {
		goto z
	}
	aM = 19721580
	v = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if aN&32 != 0 {
		goto A
	}
	if v == 19614240 {
		goto B
	}
	aO = Fn2866(m, v, 19614240)
	a = m.M
	if aO == 0 {
		goto C
	}
B:
	aP = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aP, 16789825)
	a = m.M
	w = -1
h:
	if w < 0 {
		goto a
	}
z:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = Fn2349(m, aR, 19707820)
	a = m.M
	if g == 0 {
		goto a
	}
	k = Fn903(m, g, b)
	a = m.M
	if k != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	aS = m.G0
	X = 16
	x = aS - X
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = e
	Fn4472(m, 16960510, e, 0)
	a = m.M
	m.G0 = x + X
d:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto a
	}
	Fn2323(m, g)
	a = m.M
a:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		goto i
	}
	Fn2323(m, b)
	a = m.M
i:
	if c == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = aU + 88
	l = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = an
	if l == aT {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto b
	}
	Fn2323(m, l)
	a = m.M
b:
	m.G0 = e + 32
	return
j:
	B = Fn4588(m, 19611248)
	a = m.M
	if B != 0 {
		d = B
		goto k
	}
	Fn1928(m, 19614452)
	a = m.M
	b = 0
	goto l
m:
	L = K + 1
	goto n
o:
	aw = Fn3264(m, f+12)
	a = m.M
	c = aw
	goto p
q:
	P = *(*int32)(unsafe.Add(a, _consts[135]))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = P + 1
E:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
F:
	aB = Fn1946(m, b, ax, c)
	a = m.M
	p = aB
	goto e
s:
	Fn4503(m, 16937485, 2799)
	a = m.M
	p = -1
	goto e
t:
	R = *(*int32)(unsafe.Add(a, _consts[136]))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = R + 1
G:
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = S + 1
H:
	aG = Fn1946(m, b, aC, q)
	a = m.M
	s = aG
	goto f
v:
	Fn4503(m, 16937485, 2799)
	a = m.M
	s = -1
	goto f
w:
	T = *(*int32)(unsafe.Add(a, _consts[137]))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = T + 1
I:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = U + 1
J:
	aL = Fn1946(m, b, aH, l0)
	a = m.M
	u = aL
	goto g
y:
	Fn4503(m, 16937485, 2799)
	a = m.M
	u = -1
	goto g
A:
	V = *(*int32)(unsafe.Add(a, _consts[138]))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = V + 1
K:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
L:
	aQ = Fn1946(m, b, aM, j)
	a = m.M
	w = aQ
	goto h
C:
	Fn4503(m, 16937485, 2799)
	a = m.M
	w = -1
	goto h
D:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto d
	}
	Fn2323(m, k)
	a = m.M
	goto d
}
func Fn7370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, c, D, g, j, d, l, n, o, E, e, p, F, q, G, r int32
	var H, s, k, f, t, u, v, w, I, x, J, y, z, h, i, A int32
	var B, b int32
	C = m.G0
	c = C - 16
	m.G0 = c
	if l3 == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	j = D
b:
	d = 0
	l = Fn4625(m, l1, l2, d, l3, 19888944, d, 1, d, d, c+4)
	a = m.M
	if l == d {
		b = d
		goto a
	}
	n = l
	o = j
g:
	if l2 == 0-o {
		e = 19619644
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	e = E
h:
	p = l0 + 58
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = F & -2
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(q)
	G = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if G == 0 {
		goto i
	}
	b = 19571624
a:
	m.G0 = c + 16
	return b
f:
	g = 0
	if l1 == g {
		j = g
		goto b
	}
	if uint32(l2) < 2 {
		n = l1
		o = g
		goto g
	}
	j = g
	goto b
i:
	r = l0 + 60
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if s == 0 {
		x = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	k = 0
	f = Fn920(m, 19707960, c+8, -2147483646, k)
	a = m.M
	if f == k {
		b = k
		goto a
	}
	t = Fn2345(m, f)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	w = 0
	if t < w {
		b = w
		goto a
	}
	if t == 0 {
		goto j
	}
	b = 19571608
	goto a
c:
	J = x | 4
	*(*uint8)(unsafe.Add(a, uint32(l0+58))) = uint8(J)
	if e == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
e:
	z = l0 + 40
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	i = 19571608
	if h == 0 {
		b = i
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		b = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		b = i
		goto a
	}
	Fn2323(m, h)
	a = m.M
	b = i
	goto a
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0+58))))
	x = I
	goto c
}
func Fn7427(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, e, N, O, q, b, P, Q, r, s, t, R, S, h, u, T int32
	var U, v, l, V, j, i, W, c, k, X, n, w, Y, Z, aa, x int32
	var y, o, z, ab, ac, f, g, A, B, C, ad, ae, p, af, ag, D int32
	var E, F, ah, G, H, I, ai, J, K, d int32
	_, _, _, _, _ = Y, Z, ab, ac, ai
	L = m.G0
	e = L - 32
	m.G0 = e
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&24 == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < q {
		d = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	d = l0
a:
	m.G0 = e + 32
	return d
e:
	b = Fn2867(m, l0, 19700480)
	a = m.M
	if b == 0 {
		goto f
	}
	if b != 19619644 {
		goto g
	}
f:
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	s = Fn9547(m, r, 46)
	a = m.M
	if s != 0 {
		goto h
	}
	t = r
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	R = Fn4454(m, P, 16824598, e)
	a = m.M
	d = R
	goto a
g:
	S = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(b+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u+85))))
	if T&8 == S {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(u+28)))
	v = *(*int32)(unsafe.Add(a, uint32(b+U)))
	if v != 0 {
		goto k
	}
j:
	l = 0
	V = Fn889(m, h, b, l, l, l)
	a = m.M
	g = V
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	if g != 0 {
		goto m
	}
	d = 0
	goto a
h:
	t = s + 1
	goto i
k:
	j = 0
	i = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, j, j, j)
	a = m.M
	W = m.G0
	c = W - 64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if i != 0 {
		goto n
	}
	if k == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if X != 0 {
		f = 0
		goto b
	}
o:
	n = 0
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	if b == n {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	Y = Fn4459(m, h, w, 16854222, c+16)
	a = m.M
	f = n
b:
	m.G0 = c + 64
	g = f
	goto l
n:
	if k == 0 {
		f = i
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aa == 0 {
		f = i
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	if y != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	o = 0
	z = *(*int32)(unsafe.Add(a, _consts[14]))
	if b == o {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	ab = Fn4489(m, h, z, 16794399, c+48)
	a = m.M
	f = o
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	Z = Fn4459(m, h, w, 16854176, c)
	a = m.M
	f = n
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	ac = Fn4489(m, h, z, 16794356, c+32)
	a = m.M
	f = o
	goto b
m:
	C = g + 4
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&24 != 0 {
		d = g
		goto a
	}
	p = 0
	af = *(*int32)(unsafe.Add(a, _consts[11]))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	E = Fn9547(m, D, 46)
	a = m.M
	if E != 0 {
		goto r
	}
	F = D
s:
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	G = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	H = Fn9547(m, G, 46)
	a = m.M
	if H != 0 {
		goto t
	}
	I = G
u:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	ai = Fn4454(m, af, 16824794, e+16)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		d = p
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		d = p
		goto a
	}
	Fn2323(m, g)
	a = m.M
	d = p
	goto a
r:
	F = E + 1
	goto s
t:
	I = H + 1
	goto u
}
func Fn7512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, i, j, k, v, b, w, l, n, f, o, x, p, q, g int32
	var r, y, s, t, h, u, e int32
	d = 0
	c = Fn4741(m, 19718964)
	a = m.M
	if c == d {
		e = d
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c+12)))
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			if k != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
		if i == 0 {
			e = d
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(i+12)))
			b = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
			a = m.M
			if b == 0 {
				e = d
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(b+56)))
				if w != 19619644 {
				} else {
					l = *(*int32)(unsafe.Add(a, _consts[31]))
					if 1073741823 < l {
					} else {
						n = l + -1
						*(*int32)(unsafe.Add(a, _consts[31])) = n
						if n != 0 {
						} else {
							Fn2323(m, 19619644)
							a = m.M
						}
					}
					f = *(*int32)(unsafe.Add(a, uint32(b+44)))
					o = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < o {
					} else {
						*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
					}
					*(*int32)(unsafe.Add(a, uint32(b+56))) = f
				}
				x = *(*int32)(unsafe.Add(a, uint32(b+60)))
				if x != 19619644 {
				} else {
					p = *(*int32)(unsafe.Add(a, _consts[31]))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, _consts[31])) = q
						if q != 0 {
						} else {
							Fn2323(m, 19619644)
							a = m.M
						}
					}
					g = *(*int32)(unsafe.Add(a, uint32(b+48)))
					r = *(*int32)(unsafe.Add(a, uint32(g)))
					if 1073741823 < r {
					} else {
						*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
					}
					*(*int32)(unsafe.Add(a, uint32(b+60))) = g
				}
				y = *(*int32)(unsafe.Add(a, uint32(b+64)))
				if y != 19619644 {
				} else {
					s = *(*int32)(unsafe.Add(a, _consts[31]))
					if 1073741823 < s {
					} else {
						t = s + -1
						*(*int32)(unsafe.Add(a, _consts[31])) = t
						if t != 0 {
						} else {
							Fn2323(m, 19619644)
							a = m.M
						}
					}
					h = *(*int32)(unsafe.Add(a, uint32(b+52)))
					u = *(*int32)(unsafe.Add(a, uint32(h)))
					if 1073741823 < u {
					} else {
						*(*int32)(unsafe.Add(a, uint32(h))) = u + 1
					}
					*(*int32)(unsafe.Add(a, uint32(b+64))) = h
				}
				e = b
			}
		}
	}
	return e
}
func Fn7595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, v, c, Q, w, R, S, g, d, h, i, T, x, U, V, n int32
	var y, W, z, X, e, Y, Z, f, o, aa, ab, ac, A, B, C, D int32
	var j, E, F, p, G, H, k, I, J, K, q, l, L, ad, r, s int32
	var t, ae, N, af, ag, u, O, ah, ai, P int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = b & 3
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c != 2 {
		goto c
	}
	if v != 0 {
		goto c
	}
	Q = base.I32_rem_u_s(b, int32(400))
	w = 29
	R = base.I32_rem_u_s(b, int32(100))
	if R != 0 {
		g = w
		goto d
	}
	if Q == 0 {
		g = w
		goto d
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[139])))
	g = S
d:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d < 1 {
		goto i
	}
	if d <= g {
		goto a
	}
i:
	if d != 0 {
		goto j
	}
	h = c + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h < 1 {
		goto k
	}
	if h != 2 {
		goto e
	}
	if i&3 != 0 {
		goto e
	}
	T = base.I32_rem_u_s(i, int32(400))
	x = 29
	U = base.I32_rem_u_s(i, int32(100))
	if U != 0 {
		n = x
		goto f
	}
	if T == 0 {
		n = x
		goto f
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[139])))
	n = V
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
a:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(ah+-1) < 9999 {
		P = 0
		goto l
	}
m:
	ai = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ai, 16906739)
	a = m.M
	P = -1
l:
	return P
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	*(*int32)(unsafe.Add(a, uint32(l2))) = 31
	goto a
j:
	if d != g+1 {
		goto n
	}
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + y
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if W < 13 {
		goto a
	}
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = X + z
	goto a
n:
	e = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[140])))
	if c < 3 {
		f = e
		goto b
	}
	if v != 0 {
		f = e
		goto b
	}
	Y = base.I32_rem_u_s(b, int32(100))
	if Y == 0 {
		goto o
	}
	f = e + 1
b:
	o = b + -1
	aa = base.I32_div_s(o, int32(4))
	ab = base.I32_div_s(o, int32(-100))
	ac = base.I32_div_s(o, int32(400))
	A = b*365 + aa + ab + ac + d + f
	if uint32(A+-3652425) < 4291315237 {
		goto m
	}
	B = A + -366
	C = 146097
	D = base.I32_div_s(B, C)
	j = B - D*C
	E = 36524
	F = base.I32_div_s(j, E)
	p = j - F*E
	G = 1461
	H = base.I32_div_s(p, G)
	k = p - H*G
	I = base.I32_div_s(base.I32_extend16_s(k), int32(365))
	J = base.I32_extend16_s(I) + (H<<2 + (F*100 + D*400))
	*(*int32)(unsafe.Add(a, uint32(l0))) = J + 1
	if k == 1460 {
		goto p
	}
	if j != 146096 {
		goto q
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = J + 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	*(*int32)(unsafe.Add(a, uint32(l2))) = 31
r:
	return 0
o:
	Z = base.I32_rem_u_s(b, int32(400))
	if Z != 0 {
		f = e
		goto b
	}
	f = e + 1
	goto b
q:
	K = 365
	q = base.I32_extend16_s(k - I*K)
	l = (q + 50) >> 5
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	L = 2
	ad = *(*int32)(unsafe.Add(a, uint32(l<<(uint(L)%32))+uint32(_consts[140])))
	r = ad + base.B2i32(L < l)&base.B2i32(uint32(k+-1095) < uint32(K))&(base.B2i32(p < 35064)|base.B2i32(uint32(j+-109572) < 36524))
	if r <= q {
		O = r
		goto s
	}
	s = l + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	if s != 2 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t&3 != 0 {
		goto g
	}
	ae = base.I32_rem_u_s(t, int32(400))
	N = 29
	af = base.I32_rem_u_s(t, int32(100))
	if af != 0 {
		u = N
		goto h
	}
	if ae == 0 {
		u = N
		goto h
	}
g:
	ag = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[139])))
	u = ag
h:
	O = r - u
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q - O + 1
	goto r
}
func Fn7653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, b, Q, x, R, S, q, r, g, y, i, z, s, A, T, j int32
	var U, V, W, k, B, X, C, Y, D, E, F, l, G, Z, n, aa int32
	var ab, ac, o, H, ad, I, ae, J, t, af, ag, p, ah, ai, aj, u int32
	var K, ak, L, al, N, c, d, e, v, am, h, an, ao, O, w, ap int32
	var aq, f int32
	P = m.G0
	b = P - 32
	m.G0 = b
	if l3 != 0 {
		goto h
	}
	x = 0
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	if l1 == 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto c
	}
	if l3 == 0 {
		i = l1
		goto j
	}
c:
	g = 0
	y = Fn4625(m, l1, l2, g, l3, 19898356, g, 3, g, g, b+20)
	a = m.M
	if y == g {
		f = g
		goto a
	}
	i = y
j:
	z = R<<8 | S
	s = x + l2
	if s == 0 {
		c = z
		d = q
		e = r
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == 0 {
		F = s
		l = z
		goto d
	}
	T = m.G0
	j = T - 16
	m.G0 = j
	U = Fn1789(m, A, j+12)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if V == 0 {
		k = U
		goto k
	}
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, W, 16788227)
	a = m.M
	k = -1
k:
	m.G0 = j + 16
	if k != -1 {
		goto e
	}
	B = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(X+88)))
	if C == B {
		D = B
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = Y
l:
	if D == 0 {
		goto e
	}
	f = 0
a:
	m.G0 = b + 32
	return f
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	x = Q
	goto i
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v != 19897952 {
		goto m
	}
	am = Fn7579(m, c, e, d, 19897952)
	a = m.M
	f = am
	goto a
d:
	G = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if G == 0 {
		t = r
		goto f
	}
	Z = m.G0
	n = Z - 16
	m.G0 = n
	aa = Fn1789(m, G, n+12)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ab == 0 {
		o = aa
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ac, 16788227)
	a = m.M
	o = -1
n:
	m.G0 = n + 16
	if o != -1 {
		goto g
	}
	H = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if I == H {
		J = H
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = ae
o:
	if J == 0 {
		goto g
	}
	f = 0
	goto a
e:
	E = s + -1
	if E == 0 {
		c = k
		d = q
		e = r
		goto b
	}
	F = E
	l = k
	goto d
f:
	af = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ag = m.G0
	p = ag - 16
	m.G0 = p
	ah = Fn1789(m, af, p+12)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ai == 0 {
		u = ah
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aj, 16788227)
	a = m.M
	u = -1
p:
	m.G0 = p + 16
	if u == -1 {
		goto q
	}
	c = l
	d = u
	e = t
	goto b
g:
	if uint32(F) < 2 {
		c = l
		d = q
		e = o
		goto b
	}
	t = o
	goto f
q:
	K = 0
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if L == K {
		N = K
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = al
r:
	if N == 0 {
		c = l
		d = -1
		e = t
		goto b
	}
	f = 0
	goto a
m:
	if v == 19900044 {
		h = 0
		an = Fn7580(m, c, e, d, h, h, h, h, 19619644, h, 19900044)
		a = m.M
		f = an
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	ao = m.G0
	O = 16
	w = ao - O
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = Fn910(m, ap, v, 16873617, b)
	a = m.M
	m.G0 = w + O
	f = aq
	goto a
}
func Fn7703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, U, h, l, e, A, B, C, D, E, i, n, F, o, p int32
	var G, H, I, q, J, V, K, r, s, f, t, u, W, g, X, Y int32
	var Z, v, aa, L, w, ab, j, ac, d, x, N, O, ad, ae, af, ag int32
	var ah, c int32
	var P, y, Q, k, z, R, S, ai, aj, ak int64
	_, _ = Z, ah
	T = m.G0
	b = T - 32
	m.G0 = b
	if l3 == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	l = U
c:
	e = 0
	A = Fn4625(m, l1, l2, e, l3, 19900284, e, 1, e, e, b+8)
	a = m.M
	if A == e {
		c = e
		goto a
	}
	B = A
	C = l
j:
	D = 3519
	if l2 == 0-C {
		f = 19619644
		t = D
		goto d
	}
	E = 19619644
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	if i == E {
		f = E
		t = D
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if n == 19896592 {
		goto k
	}
	F = 19896592
	o = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if o != 0 {
		goto l
	}
	p = n
m:
	if p != F {
		goto n
	}
	s = 1
e:
	if s == 0 {
		goto o
	}
k:
	f = i
	t = 3520
d:
	u = b + 24
	W = m.G0
	g = W - 16
	m.G0 = g
	X = Fn9177(m, 19551288, g)
	a = m.M
	if X == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, _consts[134]))
	Z = Fn4497(m, Y)
	a = m.M
q:
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	L = -1
r:
	m.G0 = g + 16
	if -1 < L {
		goto s
	}
	c = 0
a:
	m.G0 = b + 32
	return c
i:
	h = 0
	if l1 == h {
		l = h
		goto c
	}
	if uint32(l2) < 2 {
		B = l1
		C = h
		goto j
	}
	l = h
	goto c
o:
	ad = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = Fn4454(m, ag, 17026917, b)
	a = m.M
	c = af
	goto a
b:
	s = r
	goto e
l:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if I < 1 {
		r = H
		goto b
	}
	q = o + 16
	J = I
t:
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if V == F {
		goto u
	}
	K = J + -1
	if K == 0 {
		r = H
		goto b
	}
	q = q + 4
	J = K
	goto t
v:
	r = 0
	goto b
n:
	G = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if G != 0 {
		p = G
		goto m
	}
	goto v
u:
	s = 1
	goto e
s:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+24))
	w = 16
	ab = m.G0
	j = ab - w
	m.G0 = j
	Fn5442(m, ai, j+8, b+12, 2)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b+w))) = aj
	m.G0 = j + w
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn7704(m, l0, t, ak, ac, f)
	a = m.M
	if f != 19619644 {
		goto w
	}
	c = d
	goto a
p:
	P = 9223372036854775807
	y = *(*int64)(unsafe.Add(a, uint32(g)))
	Q = y + 9223372036
	if uint64(Q) < 18446744073 {
		goto x
	}
	k = y>>63 ^ P
y:
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = base.I64_extend_i32_s(v)
	if v < 1 {
		goto z
	}
	if z^9223372036854775807 < k {
		S = P
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(u))) = k + z
	if 18446744073 <= uint64(Q) {
		goto h
	}
	L = 0
	goto r
x:
	k = y * 1000000000
	goto y
h:
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aa, 16800950)
	a = m.M
	goto q
f:
	*(*int64)(unsafe.Add(a, uint32(u))) = S
	goto h
z:
	if v == 0 {
		goto g
	}
	R = int64(-9223372036854775807 - 1)
	if R-z <= k {
		goto g
	}
	S = R
	goto f
w:
	if d == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	x = Fn920(m, 19712608, b+24, -2147483646, 0)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		c = x
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		c = x
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = x
	goto a
}
func Fn7725(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, al, k, y, z, A, am, b, B, C, an, n, ao, o, D, E int32
	var ap, aq, F, G, p, H, I, J, K, L, h, ar, N, O, q, i int32
	var r, P, as, e, Q, R, l, at, g, S, T, s, f, j, U, V int32
	var t, u, W, X, Y, Z, aa, ab, d, ac, ad, ae, af, v, au, av int32
	var aw, ax, ay, ag, ah, az, ai, aA, aj, aB, ak, aC, c int32
	var w int64
	x = 0
	al = m.G0
	k = al - 16
	m.G0 = k
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	if y != 0 {
		goto n
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = k + 16
	return c
n:
	z = k + 12
	A = 0
	am = m.G0
	b = am - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	B = Fn5292(m, y)
	a = m.M
	if B == A {
		goto d
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	an = Fn1954(m, B, 19707652, b+8)
	a = m.M
	if an < C {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 0 {
		goto b
	}
	if n == 19619644 {
		goto b
	}
	ao = Fn3647(m, n, b+12)
	a = m.M
	if -1 < ao {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	if E != 0 {
		goto d
	}
	Fn2323(m, o)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	K = -1
p:
	m.G0 = b + 16
	if K < 0 {
		c = x
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if L != 0 {
		i = L
		goto q
	}
	h = Fn3310(m, 16897147)
	a = m.M
	if h != 0 {
		goto r
	}
	q = 0
s:
	if q == 0 {
		c = x
		goto a
	}
	i = q
q:
	r = 0
	P = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if P == r {
		c = r
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(P+32)))
	e = Fn7696(m, l0, as)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto g
	}
	Fn2323(m, i)
	a = m.M
g:
	if e == 0 {
		c = r
		goto a
	}
	l = 0
	at = *(*int32)(unsafe.Add(a, _consts[141]))
	g = m.T0[at].(func(*base.Module, int32, int32) int32)(m, 19897088, l)
	a = m.M
	if g != 0 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		c = l
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		c = l
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = l
	goto a
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(z))) = J
	K = base.B2i32(J != 0)
	goto p
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ap != 19619644 {
		goto e
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	F = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, _consts[31])) = G
	if G != 0 {
		goto e
	}
	Fn2323(m, 19619644)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	if I != 0 {
		goto b
	}
	Fn2323(m, p)
	a = m.M
	goto b
r:
	ar = Fn4799(m, h)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto h
	}
	Fn2323(m, h)
	a = m.M
h:
	q = ar
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 1
	*(*int64)(unsafe.Add(a, uint32(g+8))) = 4294967295
	s = 0
	f = Fn7609(m, e)
	a = m.M
	if f == s {
		d = s
		goto c
	}
	j = Fn7609(m, g)
	a = m.M
	if j != 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		d = s
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	t = 0
	if V == t {
		aa = f
		ab = t
		goto i
	}
	d = t
c:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto j
	}
	Fn2323(m, g)
	a = m.M
j:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto k
	}
	Fn2323(m, e)
	a = m.M
k:
	v = 0
	if d == v {
		c = v
		goto a
	}
	w = Fn1813(m, d)
	a = m.M
	if w != -1 {
		goto f
	}
	au = Fn4469(m)
	a = m.M
	if au == 0 {
		goto f
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[10]))
	ax = Fn4474(m, aw)
	a = m.M
	if ax == av {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ay, 16800907)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto l
	}
	Fn2323(m, d)
	a = m.M
l:
	if w == -1 {
		goto v
	}
	az = Fn7724(m, w)
	a = m.M
	c = az
	goto a
i:
	Fn2323(m, aa)
	a = m.M
	d = ab
	goto c
u:
	u = Fn550(m, f, j)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto m
	}
	Fn2323(m, f)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		d = u
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		d = u
		goto c
	}
	aa = j
	ab = u
	goto i
v:
	ai = 0
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, uint32(aA+88)))
	if aj == ai {
		ak = ai
		goto w
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = aB
w:
	if ak != 0 {
		c = v
		goto a
	}
	aC = Fn7724(m, -1)
	a = m.M
	c = aC
	goto a
}
func Fn7773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, W, b, X, x, Y, Z, h, aa, ab, c, ac, k, ad, l, ae int32
	var y, n, af, q, g, z, A, B, C, r, D, E, F, s, G, H int32
	var ag, i, I, ah, ai, aj, e, ak, al, am, J, an, t, K, ao, L int32
	var ap, N, O, P, aq, Q, R, S, T, u, U, ar, V, v, as, d int32
	var o, at, au, av, p, f, aw int32
	var j int64
	_ = an
	w = 0
	W = m.G0
	b = W - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	if uint32(l2+-1) < 3 {
		goto f
	}
	X = Fn4626(m, 16911241, l2, 1, 3)
	a = m.M
	if X == 0 {
		f = w
		goto a
	}
f:
	x = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Fn524(m, Y, b+16, x)
	a = m.M
	if Z != 0 {
		f = x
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
	K = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	L = Fn2345(m, ao)
	a = m.M
	if L < K {
		f = K
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	if L != 0 {
		goto i
	}
	O = b + 60
j:
	R = O
	S = N
	T = ap
	u = t
k:
	U = Fn3308(m, T, S, base.B2i32(u == 0), u, R)
	a = m.M
	if U != 0 {
		goto l
	}
	f = 0
a:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aw == 0 {
		goto m
	}
	Fn519(m, b+16)
	a = m.M
m:
	m.G0 = b + 64
	return f
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	R = b + 60
	S = Q
	T = aq
	u = P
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
	I = c - c
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == ah {
		t = c
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, ai, 16842662)
	a = m.M
o:
	f = 0
	goto a
n:
	aj = m.G0
	e = aj - 16
	m.G0 = e
	ak = *(*int32)(unsafe.Add(a, _consts[11]))
	if h != 19619644 {
		goto r
	}
	J = 16896318
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(e))) = 16911241
	an = Fn4454(m, ak, 16823403, e)
	a = m.M
	m.G0 = e + 16
	f = 0
	goto a
c:
	I = i - c
	goto q
b:
	z = g + -5
	A = g + -4
t:
	B = 4
	C = z + B
	r = A + B
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = r
		goto t
	}
	F = C
	s = r
u:
	G = 1
	H = F + G
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ag != 0 {
		F = H
		s = s + G
		goto u
	}
	i = H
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
	y = 3
	n = c + y
	if n&y == 0 {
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
	J = am
	goto s
i:
	O = 0
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	V = 16866112
	v = 0
	as = m.G0
	d = as - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	o = Fn5126(m, V, v)
	a = m.M
	if o < v {
		p = v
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
func Fn7775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	if uint32(l2+-1) < 3 {
		goto f
	}
	X = Fn4626(m, 16911254, l2, 1, 3)
	a = m.M
	if X == 0 {
		f = v
		goto a
	}
f:
	w = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Fn524(m, Y, b+16, w)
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
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	if K != 0 {
		goto i
	}
	N = b + 60
j:
	Q = N
	R = L
	S = ap
	T = t
k:
	U = Fn3388(m, S, R, T, Q)
	a = m.M
	if U != 0 {
		goto l
	}
	f = 0
a:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aw == 0 {
		goto m
	}
	Fn519(m, b+16)
	a = m.M
m:
	m.G0 = b + 64
	return f
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	Q = b + 60
	R = P
	S = aq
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
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, ai, 16842662)
	a = m.M
o:
	f = 0
	goto a
n:
	aj = m.G0
	e = aj - 16
	m.G0 = e
	ak = *(*int32)(unsafe.Add(a, _consts[11]))
	if h != 19619644 {
		goto r
	}
	I = 16896318
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(e))) = 16911254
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
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
func Fn7927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, X, f, b, Y, Z, g, k, z, aa, ab, ac, e, ad, ae, af int32
	var ag, ah, ai, aj, l, A, B, c, t, ak, u, al, am, h, C, an int32
	var D, E, v, ao, n, F, G, o, ap, aq, H, ar, I, as, at, J int32
	var K, au, av, w, L, N, aw, ax, O, P, Q, ay, p, az, aA, x int32
	var aB, aC, y, R, S, q, T, i, r, U, V, s, aD, aE, W, aF int32
	var aG, j int32
	_, _ = ai, ay
	d = 0
	X = m.G0
	f = X - 16
	m.G0 = f
	b = Fn774(m, d, d)
	a = m.M
	if b == 0 {
		j = d
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = 131072
	Y = 0
	Z = m.G0
	g = Z - 16
	m.G0 = g
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if l0 == Y {
		goto q
	}
	e = Fn2349(m, l0, 19719520)
	a = m.M
	if e != 0 {
		goto r
	}
	c = 0
a:
	m.G0 = g + 16
	if c != 0 {
		goto s
	}
	t = 0
	ak = m.G0
	u = ak - 16
	m.G0 = u
	al = *(*int32)(unsafe.Add(a, _consts[134]))
	am = Fn4474(m, al)
	a = m.M
	if am == t {
		v = t
		goto h
	}
	h = Fn4477(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(h+36)))
	if C == 0 {
		goto i
	}
	an = Fn1789(m, C, u+12)
	a = m.M
	Fn4479(m)
	a = m.M
	if an != 27 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto j
	}
	Fn2323(m, h)
	a = m.M
j:
	v = 1
h:
	m.G0 = u + 16
	if v != 0 {
		goto c
	}
	i = d
d:
	if b == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if r == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto f
	}
	Fn2323(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	if aD != 0 {
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117]))) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[118]))) = b
u:
	j = i
b:
	m.G0 = f + 16
	return j
e:
	aF = *(*int32)(unsafe.Add(a, uint32(b+260)))
	aG = Fn776(m, b, aF)
	a = m.M
	j = aG
	goto b
v:
	if 1073741823 < q {
		goto c
	}
	W = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
	goto c
s:
	if c != 19619644 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b+260)))
	if ao != 0 {
		goto x
	}
	if b == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if n == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto g
	}
	Fn2323(m, n)
	a = m.M
g:
	o = *(*int32)(unsafe.Add(a, _consts[16]))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	if ap != 0 {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117]))) = 1
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118]))) = b
z:
	j = 19619644
	goto b
q:
	z = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if z == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if aa != 0 {
		c = 0
		goto a
	}
A:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4466(m, k, ac, 16896653)
	a = m.M
	c = ab
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	ad = Fn2373(m, e)
	a = m.M
	if ad != 0 {
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	ai = Fn4459(m, k, ah, 16904163, g)
	a = m.M
	l = ag
C:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		c = l
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		c = l
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = l
	goto a
B:
	aj = Fn910(m, k, e, 16874214, f)
	a = m.M
	l = aj
	goto C
i:
	Fn4456(m, h)
	a = m.M
	v = t
	goto h
D:
	O = c + 16
	P = -1
	if P < w {
		p = w
		goto m
	}
	Q = Fn9540(m, O)
	a = m.M
	if -1 < Q {
		p = Q
		goto m
	}
	ay = Fn4493(m)
	a = m.M
	S = -1
E:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < S {
		goto v
	}
	if 1073741823 < q {
		i = d
		goto d
	}
	T = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		i = d
		goto d
	}
	Fn2323(m, c)
	a = m.M
	i = d
	goto d
n:
	Fn2323(m, c)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b+260)))
	ax = Fn776(m, b, aw)
	a = m.M
	j = ax
	goto b
w:
	as = *(*int32)(unsafe.Add(a, uint32(c+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&8 != 0 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto o
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto o
	}
	Fn2323(m, c)
	a = m.M
o:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, av, 16816633)
	a = m.M
	i = au
	goto d
x:
	H = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < H {
		goto e
	}
	ar = 0
	I = H + -1
	*(*int32)(unsafe.Add(a, _consts[31])) = I
	if I == ar {
		goto n
	}
	goto e
l:
	goto z
y:
	Fn2582(m, b)
	a = m.M
	goto l
F:
	w = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if w != 0 {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto e
	}
	goto n
m:
	az = *(*int32)(unsafe.Add(a, uint32(b+260)))
	aA = Fn778(m, b, p)
	a = m.M
	if aA < 0 {
		R = P
		goto G
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if x == 0 {
		y = b
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if aB == 0 {
		goto H
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x+20)))
	y = aC
p:
	if p == 0 {
		goto I
	}
	base.MemoryCopy(m, y+az, O, p)
I:
	R = 0
G:
	S = R
	goto E
H:
	y = x + 16
	goto p
k:
	goto u
t:
	Fn2582(m, b)
	a = m.M
	goto k
}
func Fn8076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, E, F, G, n, f, c, o, H, I, j, J, p, q, r int32
	var K, g, s, L, N, O, P, Q, R, t, u, v, w, x, y, z int32
	var S, T, U, A, k, V, d, h, W, X, Y, i, e int32
	var Z, l, B, C int64
	D = m.G0
	b = D - 48
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if E != 0 {
		goto d
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, G, 16929108)
	a = m.M
	e = F
a:
	m.G0 = b + 48
	return e
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n == 19619644 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	f = 0
	c = Fn920(m, 19712992, b+32, -2147483647, f)
	a = m.M
	if c == f {
		e = f
		goto a
	}
	o = 4
	H = *(*int32)(unsafe.Add(a, uint32(c+o)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if I&o != 0 {
		goto f
	}
	j = 0
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, J, 16890507)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		e = j
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		e = j
		goto a
	}
	Fn2323(m, c)
	a = m.M
	e = j
	goto a
b:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	l = Z << 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if T&1 == 0 {
		C = l
		goto g
	}
	B = l | 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = B
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	A = 16966648
	k = 0
	V = m.G0
	d = V - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	h = Fn5126(m, A, k)
	a = m.M
	if h < k {
		i = k
		goto c
	}
	if h != 0 {
		goto h
	}
	i = 19619644
c:
	m.G0 = d + 16
	e = i
	goto a
e:
	S = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	r = 16
	K = m.G0
	g = K - r
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b + r
	s = 4
	L = *(*int32)(unsafe.Add(a, uint32(c+s)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&s != 0 {
		goto i
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, P, 16900702)
	a = m.M
	t = O
j:
	m.G0 = g + 16
	if t != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		e = f
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		e = f
		goto a
	}
	Fn2323(m, c)
	a = m.M
	e = f
	goto a
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
l:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	R = Fn4600(m, c, c+16, Q, 16890504, g+12, 0)
	a = m.M
	t = R
	goto j
h:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	if h == 1 {
		X = Fn5127(m, d+8, d+4)
		a = m.M
		i = X
		goto c
	}
	Y = Fn5128(m, d+8, d+4, 0, h)
	a = m.M
	i = Y
	goto c
}
func Fn8091(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, t, c, u, v, w, d, x, i, y, j, e, k, l, n, o int32
	var p, q, h, z, f, r, s, b int32
	g = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+53))))
	if u == g {
		b = g
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(l0+28)))
		if v == 0 {
			b = g
		} else {
			w = 1
			*(*uint8)(unsafe.Add(a, uint32(l0+64))) = uint8(w)
			d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
			if d != 0 {
				j = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < j {
				} else {
					*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
				}
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
				e = Fn920(m, 19722660, c+4, -2147483647, 0)
				a = m.M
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
				if e != 0 {
					n = Fn2344(m, e, 19674560, 2)
					a = m.M
					o = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < o {
					} else {
						p = o + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = p
						if p != 0 {
						} else {
							Fn2323(m, e)
							a = m.M
						}
					}
					q = 0
					if q <= n {
						if n != 0 {
							b = q
						} else {
							h = 0
							*(*uint8)(unsafe.Add(a, uint32(l0+64))) = uint8(h)
							z = *(*int32)(unsafe.Add(a, uint32(l0+28)))
							*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19674560
							*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
							f = Fn920(m, 19721116, c+8, -2147483646, h)
							a = m.M
							if f == h {
								b = -1
							} else {
								r = *(*int32)(unsafe.Add(a, uint32(f)))
								if 1073741823 < r {
								} else {
									s = r + -1
									*(*int32)(unsafe.Add(a, uint32(f))) = s
									if s != 0 {
									} else {
										Fn2323(m, f)
										a = m.M
									}
								}
								b = 0
							}
						}
					} else {
						b = -1
					}
				} else {
					b = -1
				}
			} else {
				x = 0
				i = *(*int32)(unsafe.Add(a, _consts[0]))
				y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
				if x < y {
					Fn4467(m, i, 16930704)
					a = m.M
					b = -1
				} else {
					Fn4467(m, i, 16798682)
					a = m.M
					b = -1
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn8176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, o, d, S, h, u, p, q, e, v, w, i, x, T, U, b int32
	var V, W, X, j, Y, y, z, A, B, Z, r, s, C, aa, k, D int32
	var E, ab, F, l, G, H, I, ac, J, ad, K, t, L, ae, N, O int32
	var af, ag, f, n, ah, g, P, Q, c int32
	R = m.G0
	o = R - 16
	m.G0 = o
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	p = l1 + 16
	q = S + d
c:
	e = 0
	v = 2
	w = Fn4625(m, p, d, l2, e, 19912820, v, v, e, e, o+4)
	a = m.M
	if w == e {
		c = e
		goto a
	}
	i = w
	x = q
i:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(i+4)))
	b = Fn509(m, U)
	a = m.M
	if b == 0 {
		goto j
	}
	if b != 0 {
		goto k
	}
	Fn4503(m, 16937622, 714)
	a = m.M
d:
	F = -1
l:
	l = F
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	if l != -1 {
		t = l
		goto g
	}
j:
	I = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(ac+88)))
	if J == I {
		K = I
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = ad
m:
	if K == 0 {
		goto n
	}
	c = 0
a:
	m.G0 = o + 16
	return c
h:
	h = l1 + 16
	if h == 0 {
		p = h
		q = d
		goto c
	}
	u = 2
	if d == u {
		i = h
		x = u
		goto i
	}
	p = h
	q = d
	goto c
g:
	if x == 2 {
		O = 0
		goto o
	}
	L = 0
	ae = *(*int32)(unsafe.Add(a, uint32(i+8)))
	N = Fn2345(m, ae)
	a = m.M
	if N < L {
		c = L
		goto a
	}
	O = N
o:
	if 0 < t {
		goto p
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, ag, 16896323)
	a = m.M
	c = af
	goto a
k:
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if W&1 == 0 {
		X = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, X, 16928100)
		a = m.M
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(j)) {
		Y = *(*int32)(unsafe.Add(a, uint32(b+12)))
		l = Y * (1 - j&3)
		goto e
	}
	y = 3
	z = int32(uint32(j) >> (uint(y) % 32))
	A = j & y
	B = z<<2 + b
	Z = *(*int32)(unsafe.Add(a, uint32(B+8)))
	r = Z
	s = B + 4
	C = z + -1
q:
	if 3 < uint32(r) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	k = aa | r<<30
	D = C + -1
	if 0 < D {
		r = k
		s = s + -4
		C = D
		goto q
	}
	if k < 0 {
		goto r
	}
	l = k * (1 - A)
	goto e
b:
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ab, 16800745)
	a = m.M
	goto d
r:
	if uint32(A) < 2 {
		goto b
	}
	E = -2147483648
	if k == E {
		F = E
		goto l
	}
	goto b
n:
	t = -1
	goto g
p:
	f = Fn591(m, T)
	a = m.M
	if f == 0 {
		c = 0
		goto a
	}
	n = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	g = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	if g != 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		c = n
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		c = n
		goto a
	}
	Fn2323(m, f)
	a = m.M
	c = n
	goto a
s:
	*(*uint8)(unsafe.Add(a, uint32(g+16))) = uint8(base.B2i32(O != 0))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = f
	*(*int32)(unsafe.Add(a, uint32(g+12))) = t
	c = g
	goto a
}
func Fn8199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, t, k, u, l, f, v, w, n, O, P, b, Q, R, S, h int32
	var T, x, y, z, A, U, o, p, B, V, i, C, D, W, E, c int32
	var F, G, q, X, H, Y, I, Z, aa, e, ab, r, j, J, ac, d int32
	var s, ad, ae, K, L, g int32
	_ = ae
	N = m.G0
	t = 16
	k = N - t
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	l = l1 + t
	if l == 0 {
		goto d
	}
	if l2 != 0 {
		goto d
	}
	if u == 2 {
		n = l
		goto l
	}
d:
	f = 0
	v = 2
	w = Fn4625(m, l, u, l2, f, 19913648, v, v, f, f, k+8)
	a = m.M
	if w == f {
		g = f
		goto a
	}
	n = w
l:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(n+4)))
	b = Fn509(m, P)
	a = m.M
	if b == 0 {
		goto m
	}
	if b != 0 {
		goto n
	}
	Fn4503(m, 16937622, 714)
	a = m.M
e:
	E = -1
o:
	c = E
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	if c != -1 {
		goto p
	}
m:
	q = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(X+88)))
	if H == q {
		I = q
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = Y
q:
	if I == 0 {
		goto h
	}
	g = q
a:
	m.G0 = k + 16
	return g
r:
	e = Fn590(m, O)
	a = m.M
	if e == 0 {
		goto b
	}
	if 536870911 < uint32(c) {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e+8)))
	r = c << 2
	j = Fn2579(m, r)
	a = m.M
	if j == 0 {
		goto i
	}
	if c == 0 {
		goto j
	}
	if r == 0 {
		goto j
	}
	base.MemoryFill(m, j, int32(0), r)
j:
	J = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	d = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, l0, J)
	a = m.M
	if d == J {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d+20))) = c
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d+16))) = s
	*(*int32)(unsafe.Add(a, uint32(d+12))) = j
	*(*int32)(unsafe.Add(a, uint32(d+8))) = e
	*(*int32)(unsafe.Add(a, uint32(d+24))) = base.B2i32(c != s) & base.B2i32(ab == s)
	g = d
	goto a
h:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aa, 16884927)
	a = m.M
	g = Z
	goto a
p:
	if -1 < c {
		goto r
	}
	goto h
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&1 == 0 {
		S = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, S, 16928100)
		a = m.M
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(h)) {
		T = *(*int32)(unsafe.Add(a, uint32(b+12)))
		c = T * (1 - h&3)
		goto f
	}
	x = 3
	y = int32(uint32(h) >> (uint(x) % 32))
	z = h & x
	A = y<<2 + b
	U = *(*int32)(unsafe.Add(a, uint32(A+8)))
	o = U
	p = A + 4
	B = y + -1
t:
	if 3 < uint32(o) {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	i = V | o<<30
	C = B + -1
	if 0 < C {
		o = i
		p = p + -4
		B = C
		goto t
	}
	if i < 0 {
		goto u
	}
	c = i * (1 - z)
	goto f
c:
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, W, 16800745)
	a = m.M
	goto e
u:
	if uint32(z) < 2 {
		goto c
	}
	D = -2147483648
	if i == D {
		E = D
		goto o
	}
	goto c
b:
	g = 0
	goto a
k:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
	goto b
i:
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = Fn1228(m, ad)
	a = m.M
	goto k
s:
	Fn2582(m, j)
	a = m.M
	goto k
}
func Fn8256(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, e, r, j, Q, c, s, k, t, u, R, S, v, w, b, x int32
	var T, y, f, U, z, A, B, C, D, V, E, W, g, F, G, l int32
	var H, I, J, h, d, X, Y, n, Z, aa, ab, o, ac, p, K, ad int32
	var i, L, N, ae, O, P int32
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if q < 57 {
		h = q
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if r != 0 {
		g = r
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+8)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = *(*int32)(unsafe.Add(a, uint32(Q+80)))
	s = 0
	k = *(*int32)(unsafe.Add(a, uint32(c+84)))
	t = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if k&4 == s {
		w = t
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+444)))
	R = *(*int32)(unsafe.Add(a, uint32(u+16)))
	S = *(*int32)(unsafe.Add(a, uint32(u+12)))
	v = R + S
	w = t + v<<2 + (v+3)&-4 + 4
e:
	b = Fn4589(m, w, (int32(uint32(k)>>14)&1+base.B2i32(k&24 != s))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
f:
	Fn2386(m, b)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if T&4 == 0 {
		goto c
	}
	Fn2054(m, b, c)
	a = m.M
c:
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	f = b + -8
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if U == 0 {
		goto i
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = P
	return P
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if X <= h {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+h<<2+24)))
	i = Y
k:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
l:
	N = l0 + 12
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
	O = i
m:
	return O
b:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
n:
	G = l0 + 8
	l = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto d
	}
	Fn2323(m, l)
	a = m.M
d:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = J
	h = J
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = b
	g = b
	goto b
i:
	z = *(*int32)(unsafe.Add(a, _consts[16]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	D = b + -4
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | V&3
	E = z + 3824
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	goto o
j:
	n = d + 16
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if Z != 0 {
		aa = 0
		ab = *(*int32)(unsafe.Add(a, _consts[28]))
		Fn4467(m, ab, 16837136)
		a = m.M
		return aa
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	o = 0
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	p = Fn592(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if p == o {
		O = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d+h<<2+24))) = p
	K = d + 12
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
	i = p
	goto k
}
func Fn8288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var J, b, n, o, K, L, d, p, q, r, s, t, N, u, e, O int32
	var P, Q, v, R, w, x, y, S, h, T, U, V, W, X, z, Y int32
	var A, B, Z, c, C, D, aa, ab, i, ac, f, E, j, F, k, G int32
	var H, ad, g, I, ae, l int32
	_, _ = L, X
	J = m.G0
	b = J - 16
	m.G0 = b
	base.MemoryFill(m, l0, int32(0), int32(132))
	n = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if n&1879048192 != 0 {
		goto e
	}
	o = Fn2579(m, n<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = o
	if o != 0 {
		goto f
	}
e:
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = Fn1228(m, K)
	a = m.M
b:
	H = l0 + 100
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn2582(m, ad)
	a = m.M
	g = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	I = l0 + 20
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if ae == g {
		l = g
		goto c
	}
	Fn519(m, I)
	a = m.M
	l = g
c:
	m.G0 = b + 16
	return l
f:
	d = l0 + 20
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	q = b + 12
	r = b + 8
	s = 4
	t = b + s
	N = m.G0
	u = 16
	e = N - u
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(l2+s)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&u == p {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	v = l2 + 16
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(t))) = int32(uint32(R)>>2) & 7
	w = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = w
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	if x&32 == w {
		goto h
	}
	if x&64 != 0 {
		goto i
	}
	y = 28
j:
	c = l2 + y
a:
	m.G0 = e + 16
	if c == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D == 0 {
		goto k
	}
	if C != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aa, 16798079)
	a = m.M
	goto b
g:
	h = 0
	T = Fn524(m, l2, d, h)
	a = m.M
	if T == h {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = Fn4454(m, W, 17024725, e)
	a = m.M
	c = h
	goto a
h:
	S = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	c = S
	goto a
i:
	y = 20
	goto j
l:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = z
	*(*int32)(unsafe.Add(a, uint32(r))) = z
	Y = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A != 0 {
		c = A
		goto a
	}
	B = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, Z, 16965260)
	a = m.M
	Fn519(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	c = B
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = D
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+76))) = i
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = c
	ac = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = int32(uint32(ac)>>7) & 1
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l4 < f {
		goto m
	}
	E = f
n:
	if l4 < 0 {
		goto o
	}
	j = E
p:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = c + i*j
	if l3 < f {
		goto q
	}
	F = f
r:
	if l3 < 0 {
		goto s
	}
	k = F
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c + i*k
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < G {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = G + 1
u:
	*(*int32)(unsafe.Add(a, uint32(l0+68))) = j
	*(*int32)(unsafe.Add(a, uint32(l0+64))) = k
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l2
	l = l2
	goto c
k:
	if C < 1 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, ab, 16798130)
	a = m.M
	goto b
m:
	E = l4
	goto n
o:
	j = 0
	goto p
q:
	F = l3
	goto r
s:
	k = 0
	goto t
}
func Fn8295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aX, b, aY, k, y, h, Q, l, z, i, R, S, c, aZ, a0, a1 int32
	var n, a2, T, U, V, W, a3, A, B, X, a4, o, Y, Z, a5, aa int32
	var p, ab, ac, ad, a6, ae, a7, af, C, D, a8, d, a9, ba, bb, q int32
	var bc, ag, ah, ai, aj, bd, E, F, ak, be, r, al, am, bf, an, s int32
	var ao, ap, aq, bg, ar, bh, as, f, g, bi, t, bj, at, au, bk, bl int32
	var bm, bn, av, G, bo, bp, e, aw, ax, bq, ay, az, u, aA, aB, br int32
	var bs, H, bt, v, aC, I, aD, J, aE, aF, bu, w, aG, bv, K, L int32
	var bw, bx, aH, by, aI, bz, aJ, aK, bA, x, aL, aM, aN, aO, aP, bB int32
	var N, aQ, aR, O, aS, aT, aU, aV, P, aW, j int32
	_, _ = bn, bq
	aX = m.G0
	b = aX - 144
	m.G0 = b
	if l4 == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	y = l3 + aY + -1
g:
	h = 0
	Q = Fn4625(m, l2, l3, h, l4, 19916316, 1, 3, h, h, b)
	a = m.M
	if Q == h {
		j = h
		goto a
	}
	l = Q
	z = y
q:
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	R = 2147483647
	if z != 0 {
		goto r
	}
	f = 0
	g = R
b:
	bi = m.G0
	t = bi - 16
	m.G0 = t
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if bj&2 != 0 {
		goto s
	}
	au = 16893528
t:
	bk = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[11]))
	bn = Fn4454(m, bm, au, t)
	a = m.M
	av = bl
u:
	m.G0 = t + 16
	G = 12
	bo = *(*int32)(unsafe.Add(a, uint32(av+G)))
	bp = m.G0
	e = bp - 16
	m.G0 = e
	base.MemoryFill(m, b+G, int32(0), int32(132))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	if aw&1879048192 != 0 {
		goto v
	}
	ax = Fn2579(m, aw<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+112))) = ax
	if ax != 0 {
		goto w
	}
v:
	bq = Fn4493(m)
	a = m.M
c:
	aF = b + 112
	bu = *(*int32)(unsafe.Add(a, uint32(aF)))
	Fn2582(m, bu)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(aF))) = w
	aG = b + 32
	bv = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bv == w {
		K = w
		goto h
	}
	Fn519(m, aG)
	a = m.M
	K = w
h:
	m.G0 = e + 16
	if K == 0 {
		j = 0
		goto a
	}
	L = 0
	bw = Fn8296(m, b+12, l0+44)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	if aH == L {
		aI = L
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	aI = by
x:
	if aI != 0 {
		aJ = L
		goto y
	}
	bz = Fn8292(m, bo, l0, b+12, bw)
	a = m.M
	aJ = bz
y:
	aK = b + 32
	bA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bA == 0 {
		goto z
	}
	Fn519(m, aK)
	a = m.M
z:
	x = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if x == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto d
	}
	Fn2323(m, x)
	a = m.M
d:
	aN = b + 116
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == 0 {
		goto A
	}
	Fn2582(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
A:
	*(*int64)(unsafe.Add(a, uint32(b+120))) = 0
	aP = b + 112
	bB = *(*int32)(unsafe.Add(a, uint32(aP)))
	Fn2582(m, bB)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, uint32(aP))) = N
	aQ = b + 132
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = N
	if aR == N {
		goto B
	}
	O = aR
C:
	aS = *(*int32)(unsafe.Add(a, uint32(O+20)))
	Fn2582(m, O)
	a = m.M
	if aS != 0 {
		O = aS
		goto C
	}
B:
	aT = b + 136
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV
	if aU == aV {
		goto D
	}
	P = aU
E:
	aW = *(*int32)(unsafe.Add(a, uint32(P+20)))
	Fn2582(m, P)
	a = m.M
	if aW != 0 {
		P = aW
		goto E
	}
D:
	j = aJ
a:
	m.G0 = b + 144
	return j
p:
	k = l3 + -1
	if l2 == 0 {
		y = k
		goto g
	}
	if uint32(k) < 3 {
		l = l2
		z = k
		goto q
	}
	y = k
	goto g
r:
	S = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if S != 0 {
		goto F
	}
	D = 0
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	d = Fn509(m, a8)
	a = m.M
	if d == 0 {
		goto H
	}
	if d != 0 {
		goto I
	}
	Fn4503(m, 16937622, 714)
	a = m.M
i:
	an = -1
J:
	s = an
j:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto k
	}
	Fn2323(m, d)
	a = m.M
k:
	if s != -1 {
		f = D
		g = s
		goto b
	}
H:
	aq = 0
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*int32)(unsafe.Add(a, uint32(bg+88)))
	if ar == aq {
		as = aq
		goto K
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = bh
K:
	if as == 0 {
		goto L
	}
	j = 0
	goto a
F:
	c = Fn509(m, S)
	a = m.M
	if c == 0 {
		goto M
	}
	if c != 0 {
		goto N
	}
	Fn4503(m, 16937622, 714)
	a = m.M
l:
	aa = -1
O:
	p = aa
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
	Fn2323(m, c)
	a = m.M
n:
	if p != -1 {
		C = p
		goto o
	}
M:
	ad = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, uint32(a6+88)))
	if ae == ad {
		af = ad
		goto P
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = a7
P:
	if af == 0 {
		goto Q
	}
	j = 0
	goto a
o:
	if z == 1 {
		f = C
		g = R
		goto b
	}
	D = C
	goto G
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+87))))
	if a0&1 == 0 {
		a1 = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, a1, 16928100)
		a = m.M
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(n)) {
		a2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
		p = a2 * (1 - n&3)
		goto m
	}
	T = 3
	U = int32(uint32(n) >> (uint(T) % 32))
	V = n & T
	W = U<<2 + c
	a3 = *(*int32)(unsafe.Add(a, uint32(W+8)))
	A = a3
	B = W + 4
	X = U + -1
R:
	if 3 < uint32(A) {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	o = a4 | A<<30
	Y = X + -1
	if 0 < Y {
		A = o
		B = B + -4
		X = Y
		goto R
	}
	if o < 0 {
		goto S
	}
	p = o * (1 - V)
	goto m
e:
	a5 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, a5, 16800745)
	a = m.M
	goto l
S:
	if uint32(V) < 2 {
		goto e
	}
	Z = -2147483648
	if o == Z {
		aa = Z
		goto O
	}
	goto e
Q:
	C = -1
	goto o
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9+87))))
	if ba&1 == 0 {
		bb = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, bb, 16928100)
		a = m.M
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(q)) {
		bc = *(*int32)(unsafe.Add(a, uint32(d+12)))
		s = bc * (1 - q&3)
		goto j
	}
	ag = 3
	ah = int32(uint32(q) >> (uint(ag) % 32))
	ai = q & ag
	aj = ah<<2 + d
	bd = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	E = bd
	F = aj + 4
	ak = ah + -1
T:
	if 3 < uint32(E) {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	r = be | E<<30
	al = ak + -1
	if 0 < al {
		E = r
		F = F + -4
		ak = al
		goto T
	}
	if r < 0 {
		goto U
	}
	s = r * (1 - ai)
	goto j
f:
	bf = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, bf, 16800745)
	a = m.M
	goto i
U:
	if uint32(ai) < 2 {
		goto f
	}
	am = -2147483648
	if r == am {
		an = am
		goto J
	}
	goto f
L:
	f = D
	g = -1
	goto b
s:
	at = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if at != 0 {
		av = at
		goto u
	}
	au = 16899772
	goto t
w:
	ay = b + 32
	az = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	*(*int64)(unsafe.Add(a, uint32(b+104))) = -1
	u = Fn8271(m, i, e+12, e+8, e+4, ay)
	a = m.M
	if u == az {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aB == 0 {
		goto V
	}
	if aA == 0 {
		br = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, br, 16798079)
		a = m.M
		goto c
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+84))) = aB
	*(*int64)(unsafe.Add(a, uint32(b+92))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b+88))) = H
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	bt = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b+100))) = int32(uint32(bt)>>7) & 1
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g < v {
		goto X
	}
	aC = v
Y:
	if g < 0 {
		goto Z
	}
	I = aC
aa:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = u + H*I
	if f < v {
		goto ab
	}
	aD = v
ac:
	if f < 0 {
		goto ad
	}
	J = aD
ae:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u + H*J
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aE + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = I
	*(*int32)(unsafe.Add(a, uint32(b+76))) = J
	*(*int32)(unsafe.Add(a, uint32(b+28))) = i
	K = i
	goto h
V:
	if aA < 1 {
		goto W
	}
	bs = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, bs, 16798130)
	a = m.M
	goto c
X:
	aC = g
	goto Y
Z:
	I = 0
	goto aa
ab:
	aD = f
	goto ac
ad:
	J = 0
	goto ae
}
func Fn8366(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, h, U, V, W, X, Y, v, Z, aa, ab, j, w, p, ac, x int32
	var k, ad, ae, af, ag, ah, ai, aj, ak, y, al, q, f, z, A, B int32
	var l, C, r, D, E, F, d, am, e, an, ao, G, H, ap, i, n int32
	var s, I, J, g, K, aq, o, t, L, N, ar, O, as, at, b, u int32
	var P, Q, R, S, c int32
	var au int64
	_ = ah
	T = m.G0
	h = T - 16
	m.G0 = h
	U = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if U == W {
		goto j
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, Y, 16814276)
	a = m.M
	c = X
b:
	m.G0 = h + 16
	return c
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	Z = *(*int32)(unsafe.Add(a, _consts[143]))
	if v == Z {
		c = 19619644
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	w = 19721924
	p = h + 12
	ac = m.G0
	x = 16
	k = ac - x
	m.G0 = k
	ad = *(*int32)(unsafe.Add(a, _consts[144]))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&x != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = Fn4454(m, ag, 17030080, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	q = -1
e:
	m.G0 = k + 16
	if q < 0 {
		c = 0
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if f == 0 {
		goto l
	}
	if f != 19619644 {
		d = f
		goto f
	}
l:
	if f == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	B = 19619644
	if j == B {
		c = B
		goto b
	}
	l = Fn2348(m, j, 16835495)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	C = 0
	if l == C {
		c = C
		goto b
	}
	r = 19619644
	if l != r {
		d = l
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < D {
		c = r
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, _consts[31])) = E
	if E != 0 {
		c = r
		goto b
	}
	F = 19619644
	Fn2323(m, F)
	a = m.M
	c = F
	goto b
k:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	y = *(*int32)(unsafe.Add(a, uint32(ak+3840)))
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = ai
		goto e
	}
	al = Fn1954(m, y, w, p)
	a = m.M
	q = al
	goto e
f:
	am = m.G0
	e = am - 16
	m.G0 = e
	an = Fn1424(m, 17031673, d)
	a = m.M
	if 0 <= an {
		goto m
	}
	b = -1
a:
	m.G0 = e + 16
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	if Q != 0 {
		goto g
	}
	Fn2323(m, u)
	a = m.M
g:
	R = 0
	if b < R {
		goto n
	}
	S = 19619644
o:
	c = S
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	if j == 19619644 {
		goto h
	}
	ao = Fn2340(m, j, 19717060, e+12)
	a = m.M
	if 0 <= ao {
		goto p
	}
	b = -1
	goto a
c:
	as = Fn1424(m, 17036346, d)
	a = m.M
	if 0 <= as {
		goto q
	}
	b = -1
	goto a
i:
	Fn2323(m, O)
	a = m.M
	goto c
h:
	au = Fn5697(m)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e))) = au
	g = Fn3330(m, 16783600, e)
	a = m.M
	if g == 0 {
		goto r
	}
	K = -1
	aq = Fn1423(m, g, d, 1)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if K < aq {
		goto s
	}
	if 1073741823 < o {
		b = K
		goto a
	}
	t = -1
	L = o + t
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		b = t
		goto a
	}
	Fn2323(m, g)
	a = m.M
	b = t
	goto a
p:
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G == 0 {
		goto h
	}
	H = -1
	ap = Fn1423(m, G, d, 1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if H < ap {
		goto t
	}
	if 1073741823 < n {
		b = H
		goto a
	}
	s = -1
	I = n + s
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		b = s
		goto a
	}
	Fn2323(m, i)
	a = m.M
	b = s
	goto a
t:
	if 1073741823 < n {
		goto c
	}
	J = n + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto c
	}
	O = i
	goto i
r:
	Fn4479(m)
	a = m.M
	ar = Fn1424(m, 16979146, d)
	a = m.M
	if 0 <= ar {
		goto c
	}
	b = -1
	goto a
s:
	if 1073741823 < o {
		goto c
	}
	N = o + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N == 0 {
		O = g
		goto i
	}
	goto c
q:
	Fn5396(m, d, v, aa, ab)
	a = m.M
	at = Fn1434(m, d)
	a = m.M
	b = at >> 31
	goto a
n:
	S = R
	goto o
}
func Fn8367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aZ, c, V, a0, W, p, I, X, Y, j, Z, a1, aa, a2, J, e int32
	var q, ab, ac, ad, w, ae, af, ag, ah, K, ai, aj, h, L, r, x int32
	var N, ak, al, a3, y, a4, a5, a6, O, a7, a8, a9, ba, k, am, bb int32
	var bc, f, bd, P, g, s, an, ao, ap, z, aq, ar, as, at, Q, au int32
	var av, i, R, A, S, aw, ax, ay, be, az, B, aA, aB, aC, bf, aD int32
	var t, T, aE, aF, l, aG, aH, aI, bg, aJ, u, U, aK, aL, n, aM int32
	var bh, v, bi, bj, bk, C, bl, aN, aO, d, bm, aP, aQ, D, aR, aS int32
	var aT, aU, o, bn, bo, bp, aV, aW, bq, E, br, F, G, aX, aY, H int32
	var b int32
	var bs int64
	_, _, _ = a7, bl, bp
	aZ = m.G0
	c = aZ - 16
	m.G0 = c
	V = Fn4469(m)
	a = m.M
	if l0 != 0 {
		goto x
	}
	if V != 0 {
		j = -1
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, a0, 16878815)
	a = m.M
	Z = -1
y:
	if 0 <= Z {
		goto z
	}
	b = -1
a:
	m.G0 = c + 16
	return b
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if l4 == 19619644 {
		goto n
	}
	a1 = Fn2340(m, l4, 19717060, c+12)
	a = m.M
	if 0 <= a1 {
		goto A
	}
	b = -1
	goto a
d:
	Z = j
	goto y
x:
	W = -1
	if V != 0 {
		j = W
		goto d
	}
	p = Fn3310(m, 17031673)
	a = m.M
	if p == 0 {
		j = W
		goto d
	}
	I = Fn1423(m, p, l0, 1)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		j = I
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		j = I
		goto d
	}
	Fn2323(m, p)
	a = m.M
	j = I
	goto d
e:
	aI = Fn4469(m)
	a = m.M
	if l0 != 0 {
		goto B
	}
	if aI != 0 {
		n = -1
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, bg, 16878815)
	a = m.M
	aM = -1
C:
	if 0 <= aM {
		goto D
	}
	b = -1
	goto a
o:
	Fn2323(m, aH)
	a = m.M
	goto e
n:
	a3 = m.G0
	y = a3 - 16
	m.G0 = y
	a4 = *(*int32)(unsafe.Add(a, _consts[145]))
	if a4 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 1
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if a5 != 0 {
		goto E
	}
	a6 = 1
	*(*uint8)(unsafe.Add(a, _consts[146])) = uint8(a6)
E:
	O = 19666336
	a7 = Fn9331(m, O)
	a = m.M
	a8 = Fn9332(m, O, 19551284)
	a = m.M
	if a8 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = O
p:
	a9 = Fn9342(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = a9
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	m.G0 = y + 16
	*(*int64)(unsafe.Add(a, uint32(c))) = bs
	ba = m.G0
	k = ba - 48
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	am = k + 12
	Fn3245(m, am)
	a = m.M
	bb = Fn3325(m, am, 16783600, c)
	a = m.M
	if -1 < bb {
		goto F
	}
	Fn3249(m, k+12)
	a = m.M
	f = 0
G:
	m.G0 = k + 48
	if f == 0 {
		goto H
	}
	if l0 != 0 {
		goto I
	}
	bd = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, bd, 16902401)
	a = m.M
	R = -1
q:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if -1 < R {
		goto J
	}
	if 1073741823 < A {
		b = -1
		goto a
	}
	S = -1
	aw = A + S
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		b = S
		goto a
	}
	Fn2323(m, f)
	a = m.M
	b = S
	goto a
A:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aa == 0 {
		goto n
	}
	if l0 != 0 {
		goto K
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, a2, 16902401)
	a = m.M
	L = -1
r:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if -1 < L {
		goto L
	}
	if 1073741823 < x {
		b = -1
		goto a
	}
	N = -1
	ak = x + N
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		b = N
		goto a
	}
	Fn2323(m, r)
	a = m.M
	b = N
	goto a
K:
	J = -1
	e = Fn2349(m, l0, 19724252)
	a = m.M
	if e == 0 {
		h = J
		goto b
	}
	q = Fn2333(m, aa)
	a = m.M
	if q != 0 {
		goto M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		h = J
		goto b
	}
	ac = -1
	ad = ab + ac
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		h = ac
		goto b
	}
	Fn2323(m, e)
	a = m.M
	L = -1
	goto r
b:
	L = h
	goto r
M:
	w = Fn903(m, e, q)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto s
	}
	Fn2323(m, q)
	a = m.M
s:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto t
	}
	Fn2323(m, e)
	a = m.M
t:
	if w == 0 {
		h = J
		goto b
	}
	K = 0
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ai {
		h = K
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	if aj != 0 {
		h = K
		goto b
	}
	Fn2323(m, w)
	a = m.M
	h = K
	goto b
L:
	if 1073741823 < x {
		goto e
	}
	al = x + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto e
	}
	aH = r
	goto o
H:
	ay = 0
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	az = be + 88
	B = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	if B == ay {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aB
	if aB != 0 {
		goto k
	}
	Fn2323(m, B)
	a = m.M
k:
	aC = Fn4469(m)
	a = m.M
	if l0 != 0 {
		goto N
	}
	if aC != 0 {
		l = -1
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, bf, 16878815)
	a = m.M
	aG = -1
O:
	if 0 <= aG {
		goto e
	}
	b = -1
	goto a
F:
	bc = Fn3264(m, k+12)
	a = m.M
	f = bc
	goto G
I:
	P = -1
	g = Fn2349(m, l0, 19724252)
	a = m.M
	if g == 0 {
		i = P
		goto c
	}
	s = Fn2333(m, f)
	a = m.M
	if s != 0 {
		goto P
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		i = P
		goto c
	}
	ao = -1
	ap = an + ao
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		i = ao
		goto c
	}
	Fn2323(m, g)
	a = m.M
	R = -1
	goto q
c:
	R = i
	goto q
P:
	z = Fn903(m, g, s)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto u
	}
	Fn2323(m, s)
	a = m.M
u:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto v
	}
	Fn2323(m, g)
	a = m.M
v:
	if z == 0 {
		i = P
		goto c
	}
	Q = 0
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		i = Q
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	if av != 0 {
		i = Q
		goto c
	}
	Fn2323(m, z)
	a = m.M
	i = Q
	goto c
J:
	if 1073741823 < A {
		goto e
	}
	ax = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax == 0 {
		aH = f
		goto o
	}
	goto e
g:
	aG = l
	goto O
N:
	aD = -1
	if aC != 0 {
		l = aD
		goto g
	}
	t = Fn3310(m, 16979146)
	a = m.M
	if t == 0 {
		l = aD
		goto g
	}
	T = Fn1423(m, t, l0, 1)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		l = T
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		l = T
		goto g
	}
	Fn2323(m, t)
	a = m.M
	l = T
	goto g
D:
	bh = m.G0
	v = bh - 16
	m.G0 = v
	if l3 == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+84)))
	if bj&1073741824 == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if bk != 19851308 {
		goto h
	}
	C = Fn1181(m, l2)
	a = m.M
	if C != 0 {
		goto Q
	}
	bl = Fn1182(m, l2, l3)
	a = m.M
h:
	d = Fn4821(m, 16873147, 16863940)
	a = m.M
	if d == 0 {
		goto i
	}
	bm = Fn2373(m, d)
	a = m.M
	if bm != 0 {
		goto R
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
i:
	Fn4479(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l0
	o = Fn2681(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	if o != 0 {
		goto S
	}
	Fn4479(m)
	a = m.M
S:
	bn = Fn5397(m, v+8, l2)
	a = m.M
	if -1 < bn {
		goto T
	}
	Fn4479(m)
	a = m.M
	Fn2320(m, l2)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, _consts[65]))
	bp = Fn9501(m, 17033923, 16, 1, bo)
	a = m.M
T:
	if o == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aW
	if aW != 0 {
		goto l
	}
	Fn2323(m, o)
	a = m.M
l:
	bq = Fn1434(m, l0)
	a = m.M
	if -1 < bq {
		goto j
	}
	Fn4479(m)
	a = m.M
j:
	m.G0 = v + 16
	E = 0
	br = m.G0
	F = br - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l0
	G = Fn920(m, 19712252, F+12, -2147483647, E)
	a = m.M
	if G != 0 {
		goto U
	}
	H = -1
m:
	m.G0 = F + 16
	b = H >> 31
	goto a
f:
	aM = n
	goto C
B:
	aJ = -1
	if aI != 0 {
		n = aJ
		goto f
	}
	u = Fn3310(m, 17036346)
	a = m.M
	if u == 0 {
		n = aJ
		goto f
	}
	U = Fn1423(m, u, l0, 1)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		n = U
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		n = U
		goto f
	}
	Fn2323(m, u)
	a = m.M
	n = U
	goto f
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto h
	}
	Fn2323(m, C)
	a = m.M
	goto h
R:
	D = Fn903(m, d, l2)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto w
	}
	Fn2323(m, d)
	a = m.M
w:
	if D == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto j
	}
	Fn2323(m, D)
	a = m.M
	goto j
U:
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		H = E
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		H = E
		goto m
	}
	Fn2323(m, G)
	a = m.M
	H = E
	goto m
}
func Fn8370(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var b, A, V, aP, p, aQ, W, aR, X, i, d, aS, Y, aT, c, aU int32
	var B, Z, aV, aa, q, aW, ab, ac, j, e, aX, ad, aY, r, aZ, a0 int32
	var a1, C, a2, a3, a4, a5, a6, a7, a8, k, a9, D, ba, s, ae, af int32
	var E, ag, bb, ah, bc, bd, ai, aj, be, l, bf, F, bg, n, bh, G int32
	var H, f, bi, bj, bk, bl, ak, bm, bn, al, bo, bp, bq, br, bs, am int32
	var bt, bu, I, an, bv, t, ao, ap, J, aq, bw, ar, bx, by, as, bz int32
	var u, at, au, K, av, bA, aw, bB, bC, ax, L, g, bD, bE, bF, bG int32
	var ay, bH, bI, az, bJ, bK, bL, bM, bN, aA, bO, bP, N, aB, aC, bQ int32
	var aD, bR, aE, O int32
	var bS, bT, aF, P, v, Q, aG, h, aH, aI, o, aJ, aK, R, w, S int64
	var aL, x, aM, T, y, U, aN, z, aO int64
	_, _, _, _, _, _, _, _, _, _ = aP, aQ, aS, aV, aW, aX, a2, bc, bx, bB
	b = l0 + 36
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if A != 0 {
		goto y
	}
	V = 1
z:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(V)
	if A != 0 {
		aP = Fn5057(m, b, -1, 1)
		a = m.M
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aQ = base.B2i32(p == 1)
	if p == 1 {
		goto A
	}
	W = p
B:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(W)
	aR = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if p == 1 {
		goto o
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if X&1 == 0 {
		goto p
	}
	i = X
C:
	if i&2 == 0 {
		goto D
	}
	Fn5157(m, b, 1905, b)
	a = m.M
o:
	if 2 < uint32(aR) {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4467(m, aT, 16925398)
	a = m.M
	return -1
y:
	V = A
	goto z
A:
	W = 0
	goto B
p:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	goto p
D:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aS = base.B2i32(d == i&255)
	if d == i&255 {
		goto G
	}
	Y = d
H:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Y)
	if d == i&255 {
		goto o
	}
	if d&1 != 0 {
		i = d
		goto C
	}
	goto F
G:
	Y = 0
	goto H
E:
	c = l0 + 37
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aU == 1 {
		goto q
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if B != 0 {
		goto I
	}
	Z = 1
J:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Z)
	if B != 0 {
		aV = Fn5057(m, b, -1, 1)
		a = m.M
	}
	aa = l0 + 36
	q = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aW = base.B2i32(q == 1)
	if q == 1 {
		goto K
	}
	ab = q
L:
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
	bS = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if q == 1 {
		goto r
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ac&1 == 0 {
		goto s
	}
	j = ac
M:
	if j&2 == 0 {
		goto N
	}
	Fn5157(m, b, 1905, b)
	a = m.M
r:
	aY = m.G0
	r = aY - 16
	m.G0 = r
	aZ = *(*int32)(unsafe.Add(a, _consts[145]))
	if aZ != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 1
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if a0 != 0 {
		goto O
	}
	a1 = 1
	*(*uint8)(unsafe.Add(a, _consts[146])) = uint8(a1)
O:
	C = 19666336
	a2 = Fn9331(m, C)
	a = m.M
	a3 = Fn9332(m, C, 19551284)
	a = m.M
	if a3 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = C
t:
	a4 = Fn9342(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a4
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	m.G0 = r + 16
	if bS != bT {
		goto P
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4467(m, a5, 16932394)
	a = m.M
	return -1
q:
	if l1 == -1 {
		goto c
	}
	a8 = m.G0
	k = a8 - 16
	m.G0 = k
	a9 = Fn9177(m, 19551284, k)
	a = m.M
	if a9 != 0 {
		h = 0
		goto d
	}
	aF = 9223372036854775807
	P = *(*int64)(unsafe.Add(a, uint32(k)))
	if uint64(P+9223372036) < 18446744073 {
		goto Q
	}
	v = P>>63 ^ aF
R:
	D = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Q = base.I64_extend_i32_s(D)
	if D < 1 {
		goto S
	}
	if v <= Q^9223372036854775807 {
		goto e
	}
	h = aF
d:
	if l1 < 1 {
		goto T
	}
	aH = 9223372036854775807
	if h <= l1^aH {
		goto f
	}
	o = aH
u:
	m.G0 = k + 16
	if o == 0 {
		goto U
	}
	aJ = l1
V:
	ba = m.G0
	s = ba - 16
	m.G0 = s
W:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ae == 0 {
		goto X
	}
	af = 1
	if ae != af {
		goto v
	}
	ai = af
Y:
	m.G0 = s + 16
	if ai != 0 {
		goto g
	}
	aj = 0
	be = m.G0
	l = be - 16
	m.G0 = l
	bf = Fn9177(m, 19551284, l)
	a = m.M
	if bf != 0 {
		x = 0
		goto h
	}
	aK = 9223372036854775807
	R = *(*int64)(unsafe.Add(a, uint32(l)))
	if uint64(R+9223372036) < 18446744073 {
		goto Z
	}
	w = R>>63 ^ aK
aa:
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	S = base.I64_extend_i32_s(F)
	if F < 1 {
		goto ab
	}
	if w <= S^9223372036854775807 {
		goto i
	}
	x = aK
h:
	m.G0 = l + 16
	if o-x < 1 {
		O = aj
		goto j
	}
	bg = m.G0
	n = bg - 16
	m.G0 = n
	bh = Fn9177(m, 19551284, n)
	a = m.M
	if bh != 0 {
		z = 0
		goto k
	}
	aM = 9223372036854775807
	T = *(*int64)(unsafe.Add(a, uint32(n)))
	if uint64(T+9223372036) < 18446744073 {
		goto ac
	}
	y = T>>63 ^ aM
ad:
	G = *(*int32)(unsafe.Add(a, uint32(n)+8))
	U = base.I64_extend_i32_s(G)
	if G < 1 {
		goto ae
	}
	if y <= U^9223372036854775807 {
		goto l
	}
	z = aM
k:
	m.G0 = n + 16
	aO = o - z
	if aO == 0 {
		O = aj
		goto j
	}
	H = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = Fn5362(m)
	a = m.M
	if bi == H {
		I = H
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bk = Fn5336(m)
	a = m.M
	if bj != bk {
		I = H
		goto m
	}
	bl = Fn5362(m)
	a = m.M
	if bl == 0 {
		goto a
	}
	ak = f + 8
	bm = *(*int32)(unsafe.Add(a, uint32(ak)))
	bn = Fn5336(m)
	a = m.M
	if bm != bn {
		goto a
	}
	al = f + 12
	bo = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bo & -3
	bp = *(*int32)(unsafe.Add(a, uint32(ak)))
	bq = Fn5362(m)
	a = m.M
	if bq == 0 {
		goto a
	}
	br = Fn5336(m)
	a = m.M
	if bp != br {
		goto a
	}
	bs = Fn7546(m, f)
	a = m.M
	if -1 < bs {
		goto a
	}
	am = f + 12
	bt = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bt | 2
	an = -1
af:
	if 0 <= an {
		aJ = aO
		goto V
	}
	return -1
I:
	Z = B
	goto J
K:
	ab = 0
	goto L
s:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	goto s
N:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aX = base.B2i32(e == j&255)
	if e == j&255 {
		goto ah
	}
	ad = e
ai:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ad)
	if e == j&255 {
		goto r
	}
	if e&1 != 0 {
		j = e
		goto M
	}
	goto ag
ah:
	ad = 0
	goto ai
P:
	a6 = *(*int32)(unsafe.Add(a, _consts[148]))
	if base.B2i32(a6 != 0) == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[149]))
	Fn4467(m, a7, 16852198)
	a = m.M
	return -1
j:
	return O
g:
	aC = l0 + 38
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bQ != 4 {
		goto aj
	}
	return 0
c:
	bz = m.G0
	u = bz - 16
	m.G0 = u
ak:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if at == 0 {
		goto al
	}
	au = 1
	if at != au {
		goto w
	}
	ax = au
am:
	m.G0 = u + 16
	if ax != 0 {
		goto g
	}
	L = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = Fn5362(m)
	a = m.M
	if bD == L {
		N = L
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bF = Fn5336(m)
	a = m.M
	if bE != bF {
		N = L
		goto n
	}
	bG = Fn5362(m)
	a = m.M
	if bG == 0 {
		goto b
	}
	ay = g + 8
	bH = *(*int32)(unsafe.Add(a, uint32(ay)))
	bI = Fn5336(m)
	a = m.M
	if bH != bI {
		goto b
	}
	az = g + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bJ & -3
	bK = *(*int32)(unsafe.Add(a, uint32(ay)))
	bL = Fn5362(m)
	a = m.M
	if bL == 0 {
		goto b
	}
	bM = Fn5336(m)
	a = m.M
	if bK != bM {
		goto b
	}
	bN = Fn7546(m, g)
	a = m.M
	if -1 < bN {
		goto b
	}
	aA = g + 12
	bO = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bO | 2
	aB = -1
an:
	if 0 <= aB {
		goto c
	}
	return -1
U:
	if base.B2i32(l1 == 0) == 0 {
		goto c
	}
	bv = m.G0
	t = bv - 16
	m.G0 = t
ao:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ao == 0 {
		goto ap
	}
	ap = 1
	if ao != ap {
		goto x
	}
	as = ap
aq:
	m.G0 = t + 16
	if as != 0 {
		goto g
	}
	return 0
Q:
	v = P * 1000000000
	goto R
e:
	h = v + Q
	goto d
S:
	if D == 0 {
		goto e
	}
	aG = int64(-9223372036854775807 - 1)
	if v < aG-Q {
		h = aG
		goto d
	}
	goto e
f:
	o = h + l1
	goto u
T:
	if l1 == 0 {
		goto f
	}
	aI = int64(-9223372036854775807 - 1)
	if h < aI-l1 {
		o = aI
		goto u
	}
	goto f
v:
	bb = 2
	*(*uint8)(unsafe.Add(a, uint32(s)+15)) = uint8(bb)
	ah = 1
	bc = Fn5156(m, c, s+15, ah, aJ, 0, 1)
	a = m.M
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ai = base.B2i32(bd == ah)
	goto Y
X:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if E != 0 {
		goto ar
	}
	ag = 2
as:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ag)
	if E != 0 {
		goto W
	}
	goto v
ar:
	ag = E
	goto as
Z:
	w = R * 1000000000
	goto aa
i:
	x = w + S
	goto h
ab:
	if F == 0 {
		goto i
	}
	aL = int64(-9223372036854775807 - 1)
	if w < aL-S {
		x = aL
		goto h
	}
	goto i
ac:
	y = T * 1000000000
	goto ad
l:
	z = y + U
	goto k
ae:
	if G == 0 {
		goto l
	}
	aN = int64(-9223372036854775807 - 1)
	if y < aN-U {
		z = aN
		goto k
	}
	goto l
m:
	an = I
	goto af
a:
	bu = Fn4663(m, f)
	a = m.M
	I = bu
	goto m
x:
	bw = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+15)) = uint8(bw)
	ar = 1
	bx = Fn5156(m, c, t+15, ar, 0, 0, 1)
	a = m.M
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	as = base.B2i32(by == ar)
	goto aq
ap:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if J != 0 {
		goto at
	}
	aq = 2
au:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aq)
	if J != 0 {
		goto ao
	}
	goto x
at:
	aq = J
	goto au
w:
	bA = 2
	*(*uint8)(unsafe.Add(a, uint32(u)+15)) = uint8(bA)
	aw = 1
	bB = Fn5156(m, c, u+15, aw, l1, 0, 1)
	a = m.M
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ax = base.B2i32(bC == aw)
	goto am
al:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if K != 0 {
		goto av
	}
	av = 2
aw:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(av)
	if K != 0 {
		goto ak
	}
	goto w
av:
	av = K
	goto aw
n:
	aB = N
	goto an
b:
	bP = Fn4663(m, g)
	a = m.M
	N = bP
	goto n
aj:
	aD = -1
	bR = Fn5066(m, aC, 4156, l0)
	a = m.M
	if bR == aD {
		goto ax
	}
	aE = 0
ay:
	O = aE
	goto j
ax:
	aE = aD
	goto ay
}
func Fn8435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, b, j, B, C, D, E, k, l, n, g, h, i, F, e, G int32
	var H, I, J, K, L, o, p, N, O, q, P, r, s, Q, t, R int32
	var S, T, U, u, v, w, V, f, W, X, Y, x, Z, y, aa, z int32
	var c int32
	var d int64
	A = m.G0
	b = A - 48
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l2))) = d
	j = 4
	B = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&j != 0 {
		goto c
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, E, 16927943)
	a = m.M
	c = D
a:
	m.G0 = b + 48
	return c
c:
	k = 32
	*(*int32)(unsafe.Add(a, uint32(b+k))) = l2 + k
	l = 28
	*(*int32)(unsafe.Add(a, uint32(b+l))) = l2 + l
	n = 24
	*(*int32)(unsafe.Add(a, uint32(b+n))) = l2 + n
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	g = 16
	h = 4
	*(*int32)(unsafe.Add(a, uint32(b+g))) = l2 + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2 + g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	i = 0
	F = m.G0
	e = F - g
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	G = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&h != 0 {
		goto d
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, J, 16900702)
	a = m.M
	o = I
e:
	m.G0 = e + 16
	if o == 0 {
		c = i
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if -2147481749 < p {
		goto f
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, O, 16906565)
	a = m.M
	c = N
	goto a
d:
	K = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	L = Fn4600(m, l1, l1+16, K, l3, e+12, 0)
	a = m.M
	o = L
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = p + -1900
	q = l2 + 16
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	r = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = P + r
	s = l2 + 28
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + r
	t = l2 + 24
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	S = base.I32_rem_s(R+1, int32(7))
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T != U {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if u == 19619644 {
		goto g
	}
	v = Fn3380(m, u, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2+40))) = v
	if v == 0 {
		c = i
		goto a
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if w == 19619644 {
		goto b
	}
	V = m.G0
	f = V - 16
	m.G0 = f
	W = Fn1789(m, w, f+12)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if X == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, Y, 16876685)
	a = m.M
h:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(l2+36))) = W
	x = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if y == x {
		z = x
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(y+4)))
	z = aa
i:
	if z != 0 {
		c = i
		goto a
	}
b:
	c = 1
	goto a
}
func Fn8475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, aV, b, l, aW, e, Z, aX, aY, aa, aZ, ab, a0, ac, a1, ad int32
	var p, ae, af, a2, j, y, a3, a4, a5, a6, ag, ah, k, a7, ai, a8 int32
	var aj, z, ak, al, a9, i, am, an, ao, c, ap, A, aq, B, ba, bb int32
	var bc, q, ar, bd, r, C, D, E, as, at, be, F, G, s, au, bf int32
	var av, bg, bh, t, H, u, I, aw, bi, ax, J, ay, az, aA, aB, K int32
	var L, N, aC, d, aD, n, aE, O, aF, o, aG, aH, aI, P, aJ, Q int32
	var aK, aL, aM, aN, R, S, f, aO, T, aP, U, bj, bk, bl, v, aQ int32
	var bm, w, V, W, X, aR, aS, bn, Y, g, aT, aU, h int32
	_ = a8
	x = 0
	aV = m.G0
	b = aV - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l == x {
		h = x
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aW == 0 {
		goto c
	}
	e = Fn3633(m, 19649256, l1, 0)
	a = m.M
	if e != 0 {
		goto w
	}
	Z = 0
	aX = *(*int32)(unsafe.Add(a, _consts[11]))
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*int32)(unsafe.Add(a, uint32(aY+88)))
	if aa == Z {
		ab = Z
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = aZ
x:
	a0 = Fn4470(m, ab, aX)
	a = m.M
	if a0 == 0 {
		goto k
	}
	ac = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = a1 + 88
	p = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	if p == ac {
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
	Fn2323(m, p)
	a = m.M
c:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ao == 0 {
		h = x
		goto a
	}
	c = Fn2682(m, ao)
	a = m.M
	if c != 0 {
		goto y
	}
	h = -1
a:
	m.G0 = b + 16
	return h
z:
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 19571608
	h = 1
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	h = -1
	goto a
w:
	a2 = m.G0
	j = a2 - 16
	m.G0 = j
	y = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if y == 19634640 {
		goto f
	}
	if y == 19635216 {
		goto f
	}
	a3 = Fn2866(m, y, 19634640)
	a = m.M
	if a3 != 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	a5 = Fn2866(m, a4, 19635216)
	a = m.M
	if a5 != 0 {
		goto f
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	i = -1
d:
	m.G0 = j + 16
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto l
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto l
	}
	Fn2323(m, e)
	a = m.M
l:
	if -1 < i {
		goto z
	}
	goto k
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a6 != 19646544 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ag != -1 {
		al = ag
		goto m
	}
A:
	ah = Fn2347(m, e)
	a = m.M
	if ah != -1 {
		al = ah
		goto m
	}
	k = Fn4477(m)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	if a7 == ai {
		goto B
	}
	Fn4456(m, k)
	a = m.M
	i = -1
	goto d
m:
	a9 = Fn2663(m, l, e, al, j+12)
	a = m.M
	i = a9
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	a8 = Fn4454(m, ai, 17017394, j)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		i = -1
		goto d
	}
	z = -1
	ak = aj + z
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		i = z
		goto d
	}
	Fn2323(m, k)
	a = m.M
	i = z
	goto d
y:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	A = b + 8
	aq = 4
	B = *(*int32)(unsafe.Add(a, uint32(c+aq)))
	if B == 19634640 {
		goto g
	}
	if B == 19635216 {
		goto g
	}
	ba = Fn2866(m, B, 19634640)
	a = m.M
	if ba != 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bc = Fn2866(m, bb, 19635216)
	a = m.M
	if bc != 0 {
		goto g
	}
	Fn4503(m, 16937459, 3131)
	a = m.M
	F = -1
n:
	if F == 0 {
		g = ap
		goto e
	}
	G = -1
C:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn4503(m, 16937649, 983)
	a = m.M
	I = -1
o:
	if I < 0 {
		g = G
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if aw == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = Fn617(m, bi, l1, aw)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = az
	if az != 0 {
		goto q
	}
	Fn2323(m, J)
	a = m.M
q:
	if ax < 0 {
		g = G
		goto e
	}
	if ax == 0 {
		goto p
	}
	aA = l0 + 12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB != 0 {
		L = aB
		goto r
	}
	K = Fn2681(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA))) = K
	if K != 0 {
		L = K
		goto r
	}
	aO = -1
E:
	if aO < 0 {
		g = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 19571608
	g = 1
e:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		h = g
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		h = g
		goto a
	}
	Fn2323(m, c)
	a = m.M
	h = g
	goto a
g:
	q = *(*int32)(unsafe.Add(a, uint32(A)))
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ar < q {
		as = q
		goto F
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+20)))
	r = bd + q<<3
	C = q
G:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if D == 0 {
		goto H
	}
	if D != 19635428 {
		goto I
	}
H:
	E = C + 1
	if E <= ar {
		r = r + 8
		C = E
		goto G
	}
	as = E
F:
	*(*int32)(unsafe.Add(a, uint32(A))) = as + 1
	F = 0
	goto n
I:
	at = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = C + at
	*(*int32)(unsafe.Add(a, uint32(b+12))) = D
	be = *(*int32)(unsafe.Add(a, uint32(r+4)))
	*(*int32)(unsafe.Add(a, uint32(b+aq))) = be
	F = at
	goto n
J:
	g = 0
	goto e
D:
	au = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if au == 19649256 {
		goto i
	}
	bf = Fn2866(m, au, 19649256)
	a = m.M
	if bf != 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if av == 19649712 {
		goto i
	}
	if av != 19649924 {
		bg = 0
		*(*int32)(unsafe.Add(a, uint32(b))) = bg
		bh = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, bh, 16882270)
		a = m.M
		I = -1
		goto o
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if t == 19619644 {
		u = 0
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H < 1 {
		u = 0
		goto s
	}
	if 1073741823 < uint32(H) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
K:
	u = t
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	I = base.B2i32(u != 0)
	goto o
p:
	T = b + 8
	aP = 4
	U = *(*int32)(unsafe.Add(a, uint32(c+aP)))
	if U == 19634640 {
		goto h
	}
	if U == 19635216 {
		goto h
	}
	bj = Fn2866(m, U, 19634640)
	a = m.M
	if bj != 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bl = Fn2866(m, bk, 19635216)
	a = m.M
	if bl != 0 {
		goto h
	}
	Fn4503(m, 16937459, 3131)
	a = m.M
	Y = -1
t:
	if Y != 0 {
		goto C
	}
	goto J
r:
	N = -1
	aC = 0
	d = Fn3643(m, L, aC)
	a = m.M
	if d == aC {
		f = N
		goto b
	}
	aD = 0
	n = Fn2236(m, 19920776, d, aD, aD)
	a = m.M
	if n != 0 {
		goto L
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		f = N
		goto b
	}
	O = -1
	aF = aE + O
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF == 0 {
		R = d
		S = O
		goto j
	}
	f = O
b:
	aO = f
	goto E
j:
	Fn2323(m, R)
	a = m.M
	f = S
	goto b
L:
	o = Fn3643(m, l1, n)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto u
	}
	Fn2323(m, n)
	a = m.M
u:
	if o != 0 {
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		f = N
		goto b
	}
	P = -1
	aJ = aI + P
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ == 0 {
		R = d
		S = P
		goto j
	}
	f = P
	goto b
M:
	Q = Fn2690(m, L, o)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto v
	}
	Fn2323(m, d)
	a = m.M
v:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		f = Q
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		f = Q
		goto b
	}
	R = o
	S = Q
	goto j
h:
	v = *(*int32)(unsafe.Add(a, uint32(T)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aQ < v {
		aR = v
		goto N
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+20)))
	w = bm + v<<3
	V = v
O:
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	if W == 0 {
		goto P
	}
	if W != 19635428 {
		goto Q
	}
P:
	X = V + 1
	if X <= aQ {
		w = w + 8
		V = X
		goto O
	}
	aR = X
N:
	*(*int32)(unsafe.Add(a, uint32(T))) = aR + 1
	Y = 0
	goto t
Q:
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = V + aS
	*(*int32)(unsafe.Add(a, uint32(b+12))) = W
	bn = *(*int32)(unsafe.Add(a, uint32(w+4)))
	*(*int32)(unsafe.Add(a, uint32(b+aP))) = bn
	Y = aS
	goto t
}
func Fn8623(m *base.Module, l0 int32) int32 {
	a := m.M
	var aK, b, A, O, B, aL, P, C, aM, t, D, aN, E, Q, aO, R int32
	var aP, p, F, S, aQ, T, aR, U, aS, h, V, aT, aU, W, aV, aW int32
	var i, aX, X, Y, aY, aZ, Z, a0, q, aa, ab, e, a1, a2, a3, ac int32
	var a4, a5, ad, ae, G, af, a6, c, a7, ag, u, r, ah, a8, j, a9 int32
	var ai, k, aj, ak, al, am, an, H, g, ao, ba, ap, aq, ar, as, at int32
	var au, I, d, bb, av, bc, aw, bd, l, ax, be, bf, v, ay, az, w int32
	var n, bg, aA, bh, bi, o, aB, bj, bk, J, aC, aD, x, y, aE, aF int32
	var aG, aH, f, bl, aI, s, bm, bn, K, bo, L, z, bp, aJ, bq, N int32
	_ = bq
	aK = m.G0
	b = aK - 48
	m.G0 = b
	A = Fn5319(m)
	a = m.M
	if A != 0 {
		goto o
	}
	F = 0
p:
	if F == 0 {
		goto q
	}
	S = 0
	if F < S {
		N = S
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = 12
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+T)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	U = b + 32
	aS = m.G0
	h = aS - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	V = h + T
	Fn3245(m, V)
	a = m.M
	aT = Fn3325(m, V, 17019260, U)
	a = m.M
	if -1 < aT {
		goto r
	}
	Fn3249(m, h+12)
	a = m.M
	W = 0
s:
	m.G0 = h + 48
	N = W
i:
	m.G0 = b + 48
	return N
q:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aV != 1 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	aX = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aX != 19637168 {
		goto u
	}
	X = 17002941
	Y = Fn9540(m, X)
	a = m.M
	if -1 < Y {
		goto v
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aZ, 16876201)
	a = m.M
	q = aY
w:
	if q != 0 {
		goto x
	}
	f = 0
a:
	bl = Fn4477(m)
	a = m.M
	aI = Fn5319(m)
	a = m.M
	if aI == 0 {
		goto b
	}
	s = Fn1956(m, aI, 19698520)
	a = m.M
	if s == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+87))))
	if bn&2 == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if K+-1 < 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s+12)))
	L = K<<2 + bo + -4
	z = K
y:
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if bp == l0 {
		goto z
	}
	aJ = z + -1
	if aJ < 1 {
		goto b
	}
	L = L + -4
	z = aJ
	goto y
o:
	O = Fn1956(m, A, 19698520)
	a = m.M
	if O != 0 {
		t = O
		goto A
	}
	B = -1
	aL = Fn4469(m)
	a = m.M
	if aL != 0 {
		p = B
		goto d
	}
	P = 0
	C = Fn1692(m, P)
	a = m.M
	if C == P {
		p = B
		goto d
	}
	aM = Fn1960(m, A, 19698520, C)
	a = m.M
	if aM < 0 {
		p = B
		goto d
	}
	t = C
A:
	D = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if D+-1 < 0 {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t+12)))
	E = D<<2 + aN + -4
	Q = D
C:
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if aO == l0 {
		p = 1
		goto d
	}
	R = Q + -1
	if 1 <= R {
		E = E + -4
		Q = R
		goto C
	}
B:
	aP = Fn1701(m, t, l0)
	a = m.M
	p = aP >> 31
d:
	F = p
	goto p
r:
	aU = Fn3264(m, h+12)
	a = m.M
	W = aU
	goto s
j:
	Fn2323(m, aG)
	a = m.M
	f = aH
	goto a
k:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		f = y
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		f = y
		goto a
	}
	aG = x
	aH = y
	goto j
e:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aA = 12
	bh = *(*int32)(unsafe.Add(a, uint32(bg+aA)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	bi = m.G0
	o = bi - 48
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	aB = o + aA
	Fn3245(m, aB)
	a = m.M
	bj = Fn3325(m, aB, 17017689, b)
	a = m.M
	if -1 < bj {
		goto D
	}
	Fn3249(m, o+12)
	a = m.M
	J = 0
E:
	m.G0 = o + 48
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto l
	}
	Fn2323(m, n)
	a = m.M
l:
	if w == 0 {
		f = J
		goto a
	}
	x = w
	y = J
	goto k
t:
	af = l0 + 8
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	c = Fn2792(m, a6)
	a = m.M
	if c != 0 {
		goto F
	}
	d = 0
c:
	if d != 0 {
		goto G
	}
	f = 0
	goto a
x:
	e = Fn594(m, i, 16903895)
	a = m.M
	if e != 0 {
		goto H
	}
	G = 0
I:
	if G != 0 {
		w = q
		n = G
		goto e
	}
	x = q
	y = 0
	goto k
u:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		w = aa
		n = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
	w = aa
	n = i
	goto e
v:
	Z = 0
	a0 = Fn3308(m, X, Y, 1, Z, Z)
	a = m.M
	q = a0
	goto w
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+87))))
	if a2&2 == 0 {
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ac = a3
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	a5 = Fn3437(m, q, ac, a4)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	Fn2323(m, e)
	a = m.M
m:
	G = a5
	goto I
J:
	ac = e + 16
	goto K
G:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = 12
	bc = *(*int32)(unsafe.Add(a, uint32(bb+av)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	aw = b + 16
	bd = m.G0
	l = bd - 48
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aw
	ax = l + av
	Fn3245(m, ax)
	a = m.M
	be = Fn3325(m, ax, 16958383, aw)
	a = m.M
	if -1 < be {
		goto L
	}
	Fn3249(m, l+12)
	a = m.M
	v = 0
M:
	m.G0 = l + 48
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		f = v
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		f = v
		goto a
	}
	aG = d
	aH = v
	goto j
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if !(1 <= a7) {
		d = c
		goto c
	}
	ag = 0
	u = 16
	r = ag
	ah = ag
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = *(*int32)(unsafe.Add(a, uint32(a8+u)))
	a9 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a9 != 19637168 {
		goto O
	}
	if r != 0 {
		k = r
		goto P
	}
	ai = Fn3310(m, 17002941)
	a = m.M
	if ai == 0 {
		goto f
	}
	k = ai
P:
	aj = Fn3436(m, k, j)
	a = m.M
	if aj != 0 {
		H = aj
		g = k
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto f
	}
	Fn2323(m, k)
	a = m.M
f:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am <= 1073741823 {
		goto Q
	}
	d = 0
	goto c
h:
	d = I
	goto c
n:
	Fn2323(m, au)
	a = m.M
	I = at
	goto h
Q:
	ar = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	as = 0
	if ar != 0 {
		I = as
		goto h
	}
	at = as
	au = c
	goto n
R:
	if g != 0 {
		goto S
	}
	d = c
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(c+u))) = H
	ao = ah + 1
	ba = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ao < ba {
		u = u + 4
		r = g
		ah = ao
		goto N
	}
	goto R
O:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		H = j
		g = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = an + 1
	H = j
	g = r
	goto g
S:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(ap <= 1073741823) {
		d = c
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		I = c
		goto h
	}
	at = c
	au = g
	goto n
L:
	bf = Fn3264(m, l+12)
	a = m.M
	v = bf
	goto M
D:
	bk = Fn3264(m, o+12)
	a = m.M
	J = bk
	goto E
T:
	N = f
	goto i
b:
	Fn4456(m, bl)
	a = m.M
	goto T
z:
	bq = Fn1707(m, s, z+-1, z, 0)
	a = m.M
	goto b
}
func Fn8796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bR, b, L, aM, bS, bT, bU, d, e, N, bV, bW, aN, O, bX, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, f, g, h, i, k, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, P, j, bY, aY, aZ, bZ, a0, a1, a2, b0, Q, a3, b1, R, b2 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, bj, ct, cu, cv, cw, cx int64
	var bk, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, cO, cP, cQ, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, al, am, bl, bm, bn, bo, l, n, bp int64
	var bq, br, o, bs, bt, bu, p, q, r, bv, cR, cS, cT, cU, an, ao int64
	var ap, c, aq, ar, as, at, au, bw, av, bx, aw, by, bz, bA, ax, ay int64
	var az, aA, aB, bB, bC, bD, bE, bF, aC, aD, aE, aF, aG, bG, bH, bI int64
	var bJ, bK, aH, aI, aJ, aK, aL, bL, bM, bN, bO, bP, cV, bQ int64
	_, _ = bX, b2
	bR = m.G0
	b = bR - 288
	m.G0 = b
	L = l0 + -8
	aM = L & 255
	if 6 <= uint32(aM) {
		goto f
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[150]))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[151]))))
	bU = base.I32_div_u_s(l3*bS, bT)
	d = 0
	e = l2
	N = l2
g:
	if uint32(bU) <= uint32(d) {
		goto h
	}
	base.MemoryFill(m, b+32, int32(0), int32(256))
	switch L {
	case 0, 5:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(b))) = 16938329
	bV = *(*int32)(unsafe.Add(a, _consts[65]))
	bW = m.G0
	aN = 16
	O = bW - aN
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b
	bX = Fn9572(m, bV, 17035231, b)
	a = m.M
	m.G0 = O + aN
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = b + 288
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16938329
	b0 = *(*int32)(unsafe.Add(a, _consts[65]))
	Q = 16
	a3 = b + Q
	b1 = m.G0
	R = b1 - Q
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = a3
	b2 = Fn9572(m, b0, 17035231, a3)
	a = m.M
	m.G0 = R + Q
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aS = 32
	aT = 48
	a4 = 80
	b3 = *(*int64)(unsafe.Add(a, uint32(b+a4)))
	aU = 56
	a5 = 88
	b4 = *(*int64)(unsafe.Add(a, uint32(b+a5)))
	aV = 64
	a6 = 96
	b5 = *(*int64)(unsafe.Add(a, uint32(b+a6)))
	aW = 72
	a7 = 104
	b6 = *(*int64)(unsafe.Add(a, uint32(b+a7)))
	a8 = 112
	b7 = *(*int64)(unsafe.Add(a, uint32(b+a8)))
	a9 = 120
	b8 = *(*int64)(unsafe.Add(a, uint32(b+a9)))
	ba = 128
	b9 = *(*int64)(unsafe.Add(a, uint32(b+ba)))
	bb = 136
	ca = *(*int64)(unsafe.Add(a, uint32(b+bb)))
	bc = 144
	cb = *(*int64)(unsafe.Add(a, uint32(b+bc)))
	bd = 152
	cc = *(*int64)(unsafe.Add(a, uint32(b+bd)))
	be = 160
	cd = *(*int64)(unsafe.Add(a, uint32(b+be)))
	bf = 168
	ce = *(*int64)(unsafe.Add(a, uint32(b+bf)))
	bg = 176
	cf = *(*int64)(unsafe.Add(a, uint32(b+bg)))
	bh = 184
	cg = *(*int64)(unsafe.Add(a, uint32(b+bh)))
	bi = 192
	ch = *(*int64)(unsafe.Add(a, uint32(b+bi)))
	ci = *(*int64)(unsafe.Add(a, uint32(b+200)))
	cj = *(*int64)(unsafe.Add(a, uint32(b+208)))
	ck = *(*int64)(unsafe.Add(a, uint32(b+216)))
	cl = *(*int64)(unsafe.Add(a, uint32(b+224)))
	aX = 40
	cm = *(*int64)(unsafe.Add(a, uint32(b+aW)))
	cn = *(*int64)(unsafe.Add(a, uint32(b+aV)))
	co = *(*int64)(unsafe.Add(a, uint32(b+aU)))
	cp = *(*int64)(unsafe.Add(a, uint32(b+aT)))
	cq = *(*int64)(unsafe.Add(a, uint32(b+aX)))
	cr = *(*int64)(unsafe.Add(a, uint32(b+aS)))
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	bj = cr ^ cs
	*(*int64)(unsafe.Add(a, uint32(l1))) = bj
	f = l1 + 8
	ct = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cq ^ ct
	g = l1 + 16
	cu = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cp ^ cu
	h = l1 + 24
	cv = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h))) = co ^ cv
	i = l1 + aS
	cw = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cn ^ cw
	k = l1 + aX
	cx = *(*int64)(unsafe.Add(a, uint32(k)))
	bk = cm ^ cx
	*(*int64)(unsafe.Add(a, uint32(k))) = bk
	s = l1 + bi
	cy = *(*int64)(unsafe.Add(a, uint32(s)))
	t = l1 + bh
	cz = *(*int64)(unsafe.Add(a, uint32(t)))
	u = l1 + bg
	cA = *(*int64)(unsafe.Add(a, uint32(u)))
	v = l1 + bf
	cB = *(*int64)(unsafe.Add(a, uint32(v)))
	w = l1 + be
	cC = *(*int64)(unsafe.Add(a, uint32(w)))
	x = l1 + bd
	cD = *(*int64)(unsafe.Add(a, uint32(x)))
	y = l1 + bc
	cE = *(*int64)(unsafe.Add(a, uint32(y)))
	z = l1 + bb
	cF = *(*int64)(unsafe.Add(a, uint32(z)))
	A = l1 + ba
	cG = *(*int64)(unsafe.Add(a, uint32(A)))
	B = l1 + a9
	cH = *(*int64)(unsafe.Add(a, uint32(B)))
	C = l1 + a8
	cI = *(*int64)(unsafe.Add(a, uint32(C)))
	D = l1 + a7
	cJ = *(*int64)(unsafe.Add(a, uint32(D)))
	E = l1 + a6
	cK = *(*int64)(unsafe.Add(a, uint32(E)))
	F = l1 + a5
	cL = *(*int64)(unsafe.Add(a, uint32(F)))
	G = l1 + a4
	cM = *(*int64)(unsafe.Add(a, uint32(G)))
	H = l1 + aW
	cN = *(*int64)(unsafe.Add(a, uint32(H)))
	I = l1 + aV
	cO = *(*int64)(unsafe.Add(a, uint32(I)))
	J = l1 + aU
	cP = *(*int64)(unsafe.Add(a, uint32(J)))
	K = l1 + aT
	cQ = *(*int64)(unsafe.Add(a, uint32(K)))
	S = b4 ^ cP
	T = b5 ^ cO
	U = b6 ^ cN
	V = b7 ^ cM
	W = b8 ^ cL
	X = b9 ^ cK
	Y = ca ^ cJ
	Z = cb ^ cI
	aa = cc ^ cH
	ab = cd ^ cG
	ac = ce ^ cF
	ad = cf ^ cE
	ae = cg ^ cD
	af = ch ^ cC
	ag = ci ^ cB
	ah = cj ^ cA
	ai = ck ^ cz
	aj = cl ^ cy
	ak = bk
	al = b3 ^ cQ
	am = bj
	P = 0
n:
	bl = *(*int64)(unsafe.Add(a, uint32(i)))
	bm = U ^ bl ^ Z ^ ae ^ aj
	bn = *(*int64)(unsafe.Add(a, uint32(f)))
	bo = al ^ bn ^ W ^ ab ^ ag
	l = 1
	n = bm ^ base.I64_rotl(bo, l)
	*(*int64)(unsafe.Add(a, uint32(w))) = n ^ af
	*(*int64)(unsafe.Add(a, uint32(B))) = n ^ aa
	*(*int64)(unsafe.Add(a, uint32(G))) = n ^ V
	*(*int64)(unsafe.Add(a, uint32(k))) = n ^ ak
	*(*int64)(unsafe.Add(a, uint32(l1))) = n ^ am
	bp = *(*int64)(unsafe.Add(a, uint32(g)))
	bq = S ^ bp ^ X ^ ac ^ ah
	br = ak ^ am ^ V ^ aa ^ af
	o = base.I64_rotl(bq, l) ^ br
	*(*int64)(unsafe.Add(a, uint32(v))) = o ^ ag
	*(*int64)(unsafe.Add(a, uint32(A))) = o ^ ab
	*(*int64)(unsafe.Add(a, uint32(F))) = o ^ W
	*(*int64)(unsafe.Add(a, uint32(K))) = o ^ al
	bs = o ^ bn
	*(*int64)(unsafe.Add(a, uint32(f))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(h)))
	bu = T ^ bt ^ Y ^ ad ^ ai
	p = base.I64_rotl(bu, l) ^ bo
	*(*int64)(unsafe.Add(a, uint32(u))) = p ^ ah
	*(*int64)(unsafe.Add(a, uint32(z))) = p ^ ac
	*(*int64)(unsafe.Add(a, uint32(E))) = p ^ X
	*(*int64)(unsafe.Add(a, uint32(J))) = p ^ S
	*(*int64)(unsafe.Add(a, uint32(g))) = p ^ bp
	q = base.I64_rotl(bm, l) ^ bq
	*(*int64)(unsafe.Add(a, uint32(t))) = q ^ ai
	*(*int64)(unsafe.Add(a, uint32(y))) = q ^ ad
	*(*int64)(unsafe.Add(a, uint32(D))) = q ^ Y
	*(*int64)(unsafe.Add(a, uint32(I))) = q ^ T
	*(*int64)(unsafe.Add(a, uint32(h))) = q ^ bt
	r = bu ^ base.I64_rotl(br, l)
	*(*int64)(unsafe.Add(a, uint32(i))) = bl ^ r
	*(*int64)(unsafe.Add(a, uint32(H))) = r ^ U
	*(*int64)(unsafe.Add(a, uint32(C))) = r ^ Z
	*(*int64)(unsafe.Add(a, uint32(x))) = r ^ ae
	*(*int64)(unsafe.Add(a, uint32(s))) = aj ^ r
	j = -96
	bv = bs
o:
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	aY = 3
	aZ = l1 + bY<<(uint(aY)%32)
	cR = *(*int64)(unsafe.Add(a, uint32(aZ)))
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(j)+uint32(_consts[153]))))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = base.I64_rotl(bv, cS)
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	a0 = l1 + bZ<<(uint(aY)%32)
	cT = *(*int64)(unsafe.Add(a, uint32(a0)))
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(j)+uint32(_consts[155]))))
	*(*int64)(unsafe.Add(a, uint32(a0))) = base.I64_rotl(cR, cU)
	a1 = j + 8
	if a1 != 0 {
		j = a1
		bv = cT
		goto o
	}
	an = *(*int64)(unsafe.Add(a, uint32(i)))
	ao = *(*int64)(unsafe.Add(a, uint32(f)))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	c = -1
	*(*int64)(unsafe.Add(a, uint32(i))) = an ^ ao&(ap^c)
	aq = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ap&(an^c) ^ aq
	ar = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = an&(aq^c) ^ ar
	*(*int64)(unsafe.Add(a, uint32(f))) = ao ^ aq&(ar^c)
	as = *(*int64)(unsafe.Add(a, uint32(J)))
	at = *(*int64)(unsafe.Add(a, uint32(K)))
	au = *(*int64)(unsafe.Add(a, uint32(k)))
	bw = as&(at^c) ^ au
	*(*int64)(unsafe.Add(a, uint32(k))) = bw
	av = *(*int64)(unsafe.Add(a, uint32(I)))
	bx = at ^ av&(as^c)
	*(*int64)(unsafe.Add(a, uint32(K))) = bx
	aw = *(*int64)(unsafe.Add(a, uint32(H)))
	by = as ^ aw&(av^c)
	*(*int64)(unsafe.Add(a, uint32(J))) = by
	bz = av ^ au&(aw^c)
	*(*int64)(unsafe.Add(a, uint32(I))) = bz
	bA = aw ^ at&(au^c)
	*(*int64)(unsafe.Add(a, uint32(H))) = bA
	ax = *(*int64)(unsafe.Add(a, uint32(E)))
	ay = *(*int64)(unsafe.Add(a, uint32(D)))
	az = *(*int64)(unsafe.Add(a, uint32(C)))
	aA = *(*int64)(unsafe.Add(a, uint32(F)))
	aB = *(*int64)(unsafe.Add(a, uint32(G)))
	bB = az ^ aA&(aB^c)
	*(*int64)(unsafe.Add(a, uint32(C))) = bB
	bC = ay ^ aB&(az^c)
	*(*int64)(unsafe.Add(a, uint32(D))) = bC
	bD = ax ^ az&(ay^c)
	*(*int64)(unsafe.Add(a, uint32(E))) = bD
	bE = aA ^ ay&(ax^c)
	*(*int64)(unsafe.Add(a, uint32(F))) = bE
	bF = aB ^ ax&(aA^c)
	*(*int64)(unsafe.Add(a, uint32(G))) = bF
	aC = *(*int64)(unsafe.Add(a, uint32(z)))
	aD = *(*int64)(unsafe.Add(a, uint32(y)))
	aE = *(*int64)(unsafe.Add(a, uint32(x)))
	aF = *(*int64)(unsafe.Add(a, uint32(A)))
	aG = *(*int64)(unsafe.Add(a, uint32(B)))
	bG = aE ^ aF&(aG^c)
	*(*int64)(unsafe.Add(a, uint32(x))) = bG
	bH = aD ^ aG&(aE^c)
	*(*int64)(unsafe.Add(a, uint32(y))) = bH
	bI = aC ^ aE&(aD^c)
	*(*int64)(unsafe.Add(a, uint32(z))) = bI
	bJ = aF ^ aD&(aC^c)
	*(*int64)(unsafe.Add(a, uint32(A))) = bJ
	bK = aG ^ aC&(aF^c)
	*(*int64)(unsafe.Add(a, uint32(B))) = bK
	aH = *(*int64)(unsafe.Add(a, uint32(u)))
	aI = *(*int64)(unsafe.Add(a, uint32(t)))
	aJ = *(*int64)(unsafe.Add(a, uint32(s)))
	aK = *(*int64)(unsafe.Add(a, uint32(v)))
	aL = *(*int64)(unsafe.Add(a, uint32(w)))
	bL = aJ ^ aK&(aL^c)
	*(*int64)(unsafe.Add(a, uint32(s))) = bL
	bM = aI ^ aL&(aJ^c)
	*(*int64)(unsafe.Add(a, uint32(t))) = bM
	bN = aH ^ aJ&(aI^c)
	*(*int64)(unsafe.Add(a, uint32(u))) = bN
	bO = aK ^ aI&(aH^c)
	*(*int64)(unsafe.Add(a, uint32(v))) = bO
	bP = aL ^ aH&(aK^c)
	*(*int64)(unsafe.Add(a, uint32(w))) = bP
	cV = *(*int64)(unsafe.Add(a, uint32(P<<3)+uint32(_consts[152])))
	bQ = ap ^ (ar&(ao^c) ^ cV)
	*(*int64)(unsafe.Add(a, uint32(l1))) = bQ
	a2 = P + 1
	if a2 != 24 {
		S = by
		T = bz
		U = bA
		V = bF
		W = bE
		X = bD
		Y = bC
		Z = bB
		aa = bK
		ab = bJ
		ac = bI
		ad = bH
		ae = bG
		af = bP
		ag = bO
		ah = bN
		ai = bM
		aj = bL
		ak = bw
		al = bx
		am = bQ
		P = a2
		goto n
	}
	d = d + 1
	e = e + 136
	N = N + 144
	goto g
p:
	base.MemoryCopy(m, b+32, e, int32(136))
	goto a
b:
	base.MemoryCopy(m, b+32, aR, int32(168))
	goto a
m:
	aR = l2 + d*168
	goto b
c:
	base.MemoryCopy(m, b+32, aQ, int32(72))
	goto a
l:
	aQ = l2 + d*72
	goto c
d:
	base.MemoryCopy(m, b+32, aP, int32(104))
	goto a
k:
	aP = l2 + d*104
	goto d
e:
	base.MemoryCopy(m, b+32, aO, int32(144))
	goto a
j:
	aO = N
	goto e
i:
	switch L {
	default:
		goto p
	case 1:
		aO = l2 + d*136
		goto e
	case 2:
		goto q
	case 3:
		goto r
	case 4:
	}
	aR = e
	goto b
r:
	aQ = e
	goto c
q:
	aP = e
	goto d
}
func Fn8858(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var dc, b, bU, dd, aH, bV, de, bW, df, bX, dg, bY, dh, di, bm, bn int32
	var bo, bp, bq, br, bZ, b0, bs, o, bt, bu, b1, dj, dk, dl, dm, b2 int32
	var b3, b4, p, bv, b5, bw, aS, bx, q, by, bz, bA, aT, bB, X, bC int32
	var dn, bD, b6, b7, b8, bE, bF, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, bG, ck, cl, cm, bH, cn, co, cp, bI, cq, cr, cs, bJ, ct int32
	var do, dp, h, cu, dq, dr, ds, r, Y, bK, dt, du, cv, cw, cx, cy int32
	var dv, cz, dw, i, dx, dy, dz, s, Z, bL, dA, dB, cA, cB, cC, cD int32
	var dC, dD, j, cE, dE, dF, dG, t, aa, bM, dH, dI, cF, cG, cH, cI int32
	var dJ, dK, k, cJ, dL, dM, dN, u, ab, bN, dO, dP, cK, cL, cM, cN int32
	var cO, bO, cP, cQ, cR, cS, cT, bP, cU, dQ, dR, cV, bQ, dS, cW, e int32
	var dT, f, dU, g, dV, dW, c, cX, aI, ac, l, bR, dX, aU, v, aJ int32
	var aV, dY, aK, w, aW, dZ, aX, x, aY, d0, aZ, y, aL, a0, d1, z int32
	var aM, a1, d2, A, a2, d3, B, a3, d4, C, a4, d5, D, a5, d6, E int32
	var a6, d7, F, a7, d8, ad, a8, d9, ae, a9, ea, G, ba, eb, d, cY int32
	var H, bb, ec, cZ, af, ed, bc, I, ee, bd, J, ef, be, K, eg, L int32
	var eh, N, ei, O, ej, P, ek, Q, el, R, em, S, en, T, eo, U int32
	var ep, V, eq, W, er, aN, es, aO, et, c0, aP, eu, bf, aQ, ev, c1 int32
	var ag, ew, bg, ah, ex, ai, ey, aj, ez, ak, eA, al, eB, am, eC, an int32
	var eD, ao, eE, ap, eF, aq, eG, ar, eH, as, eI, at, eJ, bh, au, eK int32
	var bi, av, eL, bj, aw, eM, bk, ax, eN, ay, eO, az, eP, aA, eQ, aB int32
	var eR, aC, eS, aD, eT, aE, eU, aF, eV, aG, eW, aR, eX, bl, eY, c2 int32
	var c3, c4, c5, c6 int32
	var n, c7, bS, c8, eZ, c9, da, bT, db int64
	_, _, _, _, _ = du, dB, dI, dP, dS
	dc = m.G0
	b = dc - 176
	m.G0 = b
	switch l0 & 255 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	case 8:
		goto E
	case 9:
		goto F
	case 10:
		goto G
	case 11, 13:
		goto a
	case 12:
		goto H
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 810
	*(*int32)(unsafe.Add(a, uint32(b))) = 16938287
	dQ = *(*int32)(unsafe.Add(a, _consts[65]))
	dR = m.G0
	cV = 16
	bQ = dR - cV
	m.G0 = bQ
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = b
	dS = Fn9572(m, dQ, 17033876, b)
	a = m.M
	m.G0 = bQ + cV
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 176
	return
w:
	cW = int32(uint32(l4) >> 6)
	if cW == 0 {
		goto I
	}
	e = l1 + 12
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	f = l1 + 8
	dU = *(*int32)(unsafe.Add(a, uint32(f)))
	g = l1 + 4
	dV = *(*int32)(unsafe.Add(a, uint32(g)))
	dW = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = l3
	cX = cW
	aI = dT
	ac = dU
	l = dV
	bR = dW
J:
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = 7
	v = base.I32_rotl(bR+dX+((ac^aI)&l^aI)+-680876936, aU) + l
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	aJ = 4
	aV = c + aJ
	dY = *(*int32)(unsafe.Add(a, uint32(aV)))
	aK = 12
	w = base.I32_rotl(aI+dY+((l^ac)&v^ac)+-389564586, aK) + v
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	aW = c + 8
	dZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = 17
	x = base.I32_rotl(ac+dZ+((v^l)&w^l)+606105819, aX) + w
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	aY = c + aK
	d0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = 22
	y = base.I32_rotl(l+d0+((w^v)&x^v)+-1044525330, aZ) + x
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	aL = 16
	a0 = c + aL
	d1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	z = base.I32_rotl(v+d1+((x^w)&y^w)+-176418897, aU) + y
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	aM = 20
	a1 = c + aM
	d2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	A = base.I32_rotl(w+d2+((y^x)&z^x)+1200080426, aK) + z
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	a2 = c + 24
	d3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	B = base.I32_rotl(d3+x+((z^y)&A^y)+-1473231341, aX) + A
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	a3 = c + 28
	d4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	C = base.I32_rotl(d4+y+((A^z)&B^z)+-45705983, aZ) + B
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	a4 = c + 32
	d5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	D = base.I32_rotl(d5+z+((B^A)&C^A)+1770035416, aU) + C
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	a5 = c + 36
	d6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	E = base.I32_rotl(d6+A+((C^B)&D^B)+-1958414417, aK) + D
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	a6 = c + 40
	d7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	F = base.I32_rotl(d7+B+((D^C)&E^C)+-42063, aX) + E
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	a7 = c + 44
	d8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ad = base.I32_rotl(d8+C+((E^D)&F^D)+-1990404162, aZ) + F
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	a8 = c + 48
	d9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ae = base.I32_rotl(d9+D+((F^E)&ad^E)+1804603682, aU) + ad
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	a9 = c + 52
	ea = *(*int32)(unsafe.Add(a, uint32(a9)))
	G = base.I32_rotl(ea+E+((ad^F)&ae^F)+-40341101, aK) + ae
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	ba = c + 56
	eb = *(*int32)(unsafe.Add(a, uint32(ba)))
	d = -1
	cY = G ^ d
	H = base.I32_rotl(eb+F+(G&ae|ad&cY)+-1502002290, aX) + G
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	bb = c + 60
	ec = *(*int32)(unsafe.Add(a, uint32(bb)))
	cZ = H ^ d
	af = base.I32_rotl(ec+ad+(H&G|ae&cZ)+1236535329, aZ) + H
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	ed = *(*int32)(unsafe.Add(a, uint32(aV)))
	bc = 5
	I = base.I32_rotl(ed+ae+(af&G|H&cY)+-165796510, bc) + af
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	ee = *(*int32)(unsafe.Add(a, uint32(a2)))
	bd = 9
	J = base.I32_rotl(ee+G+(I&H|af&cZ)+-1069501632, bd) + I
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	ef = *(*int32)(unsafe.Add(a, uint32(a7)))
	be = 14
	K = base.I32_rotl(ef+H+((J^I)&af^I)+643717713, be) + J
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	L = base.I32_rotl(eg+af+((K^J)&I^J)+-373897302, aM) + K
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	eh = *(*int32)(unsafe.Add(a, uint32(a1)))
	N = base.I32_rotl(eh+I+((L^K)&J^K)+-701558691, bc) + L
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	ei = *(*int32)(unsafe.Add(a, uint32(a6)))
	O = base.I32_rotl(ei+J+((N^L)&K^L)+38016083, bd) + N
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	ej = *(*int32)(unsafe.Add(a, uint32(bb)))
	P = base.I32_rotl(ej+K+((O^N)&L^N)+-660478335, be) + O
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	ek = *(*int32)(unsafe.Add(a, uint32(a0)))
	Q = base.I32_rotl(ek+L+((P^O)&N^O)+-405537848, aM) + P
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	el = *(*int32)(unsafe.Add(a, uint32(a5)))
	R = base.I32_rotl(el+N+((Q^P)&O^P)+568446438, bc) + Q
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	em = *(*int32)(unsafe.Add(a, uint32(ba)))
	S = base.I32_rotl(em+O+((R^Q)&P^Q)+-1019803690, bd) + R
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	en = *(*int32)(unsafe.Add(a, uint32(aY)))
	T = base.I32_rotl(en+P+((S^R)&Q^R)+-187363961, be) + S
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	eo = *(*int32)(unsafe.Add(a, uint32(a4)))
	U = base.I32_rotl(eo+Q+((T^S)&R^S)+1163531501, aM) + T
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	ep = *(*int32)(unsafe.Add(a, uint32(a9)))
	V = base.I32_rotl(ep+R+((U^T)&S^T)+-1444681467, bc) + U
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	eq = *(*int32)(unsafe.Add(a, uint32(aW)))
	W = base.I32_rotl(eq+S+((V^U)&T^U)+-51403784, bd) + V
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	er = *(*int32)(unsafe.Add(a, uint32(a3)))
	aN = base.I32_rotl(er+T+((W^V)&U^V)+1735328473, be) + W
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	es = *(*int32)(unsafe.Add(a, uint32(a8)))
	aO = base.I32_rotl(es+U+((aN^W)&V^W)+-1926607734, aM) + aN
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	et = *(*int32)(unsafe.Add(a, uint32(a1)))
	c0 = aO ^ aN
	aP = base.I32_rotl(et+V+(c0^W)+-378558, aJ) + aO
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	eu = *(*int32)(unsafe.Add(a, uint32(a4)))
	bf = 11
	aQ = base.I32_rotl(eu+W+(aP^c0)+-2022574463, bf) + aP
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	ev = *(*int32)(unsafe.Add(a, uint32(a7)))
	c1 = aQ ^ aP
	ag = base.I32_rotl(ev+aN+(c1^aO)+1839030562, aL) + aQ
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	ew = *(*int32)(unsafe.Add(a, uint32(ba)))
	bg = 23
	ah = base.I32_rotl(ew+aO+(c1^ag)+-35309556, bg) + ag
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	ex = *(*int32)(unsafe.Add(a, uint32(aV)))
	ai = base.I32_rotl(ex+aP+(ag^aQ^ah)+-1530992060, aJ) + ah
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	ey = *(*int32)(unsafe.Add(a, uint32(a0)))
	aj = base.I32_rotl(ey+aQ+(ah^ag^ai)+1272893353, bf) + ai
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	ez = *(*int32)(unsafe.Add(a, uint32(a3)))
	ak = base.I32_rotl(ez+ag+(ai^ah^aj)+-155497632, aL) + aj
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	eA = *(*int32)(unsafe.Add(a, uint32(a6)))
	al = base.I32_rotl(eA+ah+(aj^ai^ak)+-1094730640, bg) + ak
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	eB = *(*int32)(unsafe.Add(a, uint32(a9)))
	am = base.I32_rotl(eB+ai+(ak^aj^al)+681279174, aJ) + al
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	an = base.I32_rotl(eC+aj+(al^ak^am)+-358537222, bf) + am
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	eD = *(*int32)(unsafe.Add(a, uint32(aY)))
	ao = base.I32_rotl(eD+ak+(am^al^an)+-722521979, aL) + an
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	eE = *(*int32)(unsafe.Add(a, uint32(a2)))
	ap = base.I32_rotl(eE+al+(an^am^ao)+76029189, bg) + ao
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	eF = *(*int32)(unsafe.Add(a, uint32(a5)))
	aq = base.I32_rotl(eF+am+(ao^an^ap)+-640364487, aJ) + ap
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	eG = *(*int32)(unsafe.Add(a, uint32(a8)))
	ar = base.I32_rotl(eG+an+(ap^ao^aq)+-421815835, bf) + aq
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	eH = *(*int32)(unsafe.Add(a, uint32(bb)))
	as = base.I32_rotl(eH+ao+(aq^ap^ar)+530742520, aL) + ar
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	eI = *(*int32)(unsafe.Add(a, uint32(aW)))
	at = base.I32_rotl(eI+ap+(ar^aq^as)+-995338651, bg) + as
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = 6
	au = base.I32_rotl(eJ+aq+(at|(ar^d)^as)+-198630844, bh) + at
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	eK = *(*int32)(unsafe.Add(a, uint32(a3)))
	bi = 10
	av = base.I32_rotl(eK+ar+(au|(as^d)^at)+1126891415, bi) + au
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	eL = *(*int32)(unsafe.Add(a, uint32(ba)))
	bj = 15
	aw = base.I32_rotl(eL+as+(av|(at^d)^au)+-1416354905, bj) + av
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	eM = *(*int32)(unsafe.Add(a, uint32(a1)))
	bk = 21
	ax = base.I32_rotl(eM+at+(aw|(au^d)^av)+-57434055, bk) + aw
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	eN = *(*int32)(unsafe.Add(a, uint32(a8)))
	ay = base.I32_rotl(eN+au+(ax|(av^d)^aw)+1700485571, bh) + ax
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	eO = *(*int32)(unsafe.Add(a, uint32(aY)))
	az = base.I32_rotl(eO+av+(ay|(aw^d)^ax)+-1894986606, bi) + ay
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	eP = *(*int32)(unsafe.Add(a, uint32(a6)))
	aA = base.I32_rotl(eP+aw+(az|(ax^d)^ay)+-1051523, bj) + az
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	eQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	aB = base.I32_rotl(eQ+ax+(aA|(ay^d)^az)+-2054922799, bk) + aA
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	eR = *(*int32)(unsafe.Add(a, uint32(a4)))
	aC = base.I32_rotl(eR+ay+(aB|(az^d)^aA)+1873313359, bh) + aB
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC
	eS = *(*int32)(unsafe.Add(a, uint32(bb)))
	aD = base.I32_rotl(eS+az+(aC|(aA^d)^aB)+-30611744, bi) + aC
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	eT = *(*int32)(unsafe.Add(a, uint32(a2)))
	aE = base.I32_rotl(eT+aA+(aD|(aB^d)^aC)+-1560198380, bj) + aD
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	eU = *(*int32)(unsafe.Add(a, uint32(a9)))
	aF = base.I32_rotl(eU+aB+(aE|(aC^d)^aD)+1309151649, bk) + aE
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	eV = *(*int32)(unsafe.Add(a, uint32(a0)))
	aG = base.I32_rotl(eV+aC+(aF|(aD^d)^aE)+-145523070, bh) + aF
	*(*int32)(unsafe.Add(a, uint32(l1))) = aG
	eW = *(*int32)(unsafe.Add(a, uint32(a7)))
	aR = base.I32_rotl(eW+aD+(aG|(aE^d)^aF)+-1120210379, bi) + aG
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	eX = *(*int32)(unsafe.Add(a, uint32(aW)))
	bl = base.I32_rotl(eX+aE+(aR|(aF^d)^aG)+718787259, bj) + aR
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	eY = *(*int32)(unsafe.Add(a, uint32(a5)))
	c2 = aR + aI
	*(*int32)(unsafe.Add(a, uint32(e))) = c2
	c3 = bl + ac
	*(*int32)(unsafe.Add(a, uint32(f))) = c3
	c4 = aG + bR
	*(*int32)(unsafe.Add(a, uint32(l1))) = c4
	c5 = bl + l + base.I32_rotl(eY+aF+(bl|(aG^d)^aR)+-343485551, bk)
	*(*int32)(unsafe.Add(a, uint32(g))) = c5
	c6 = cX + d
	if c6 != 0 {
		c = c + 64
		cX = c6
		aI = c2
		ac = c3
		l = c5
		bR = c4
		goto J
	}
I:
	goto a
H:
	cQ = b + 48
	cR = 0
	base.MemoryFill(m, cQ, cR, int32(128))
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c8
	cS = b + 16
	cT = int32(uint32(l4) >> 7)
	if cT == cR {
		goto K
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(cS)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(cS)))
	bP = l3
	da = 0
L:
	cU = 0
	bT = da + 128
	db = c9 + bT&4294967168
	Fn8830(m, cQ, l1, cU, cU, db, int64(uint64(c9&(db^-1))>>63)+eZ, bP)
	a = m.M
	if base.I64_extend_i32_u(cT)<<7 != bT {
		bP = bP + 128
		da = bT
		goto L
	}
K:
	goto a
G:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	cO = int32(uint32(l4) >> 6)
	if cO == 0 {
		goto M
	}
	bO = l3
	c7 = 0
N:
	cP = 0
	bS = c7 + 64
	Fn8817(m, b+48, l1, cP, cP, l2+bS&4294967232, bO)
	a = m.M
	if base.I64_extend_i32_u(cO)<<6 != bS {
		bO = bO + 64
		c7 = bS
		goto N
	}
M:
	goto a
F:
	dJ = base.I32_div_u_s(l4, int32(72))
	dK = m.G0
	k = dK - 288
	m.G0 = k
	cJ = 3
	dL = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	dN = base.I32_div_u_s(dJ*dL, dM)
	u = 0
	ab = l3
	bN = l3
O:
	if uint32(dN) <= uint32(u) {
		goto P
	}
	base.MemoryFill(m, k+32, int32(0), int32(256))
	switch cJ {
	case 0, 5:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(k))) = 16938329
	dO = *(*int32)(unsafe.Add(a, _consts[65]))
	dP = Fn9489(m, dO, 17035231, k)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dC = base.I32_div_u_s(l4, int32(104))
	dD = m.G0
	j = dD - 288
	m.G0 = j
	cE = 2
	dE = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	dG = base.I32_div_u_s(dC*dE, dF)
	t = 0
	aa = l3
	bM = l3
V:
	if uint32(dG) <= uint32(t) {
		goto W
	}
	base.MemoryFill(m, j+32, int32(0), int32(256))
	switch cE {
	case 0, 5:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(j))) = 16938329
	dH = *(*int32)(unsafe.Add(a, _consts[65]))
	dI = Fn9489(m, dH, 17035231, j)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	dv = base.I32_div_u_s(l4, int32(136))
	cz = 0
	dw = m.G0
	i = dw - 288
	m.G0 = i
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	dy = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	dz = base.I32_div_u_s(dv*dx, dy)
	s = 0
	Z = l3
	bL = l3
ac:
	if uint32(dz) <= uint32(s) {
		goto ad
	}
	base.MemoryFill(m, i+32, int32(0), int32(256))
	switch cz {
	case 0, 5:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(i))) = 16938329
	dA = *(*int32)(unsafe.Add(a, _consts[65]))
	dB = Fn9489(m, dA, 17035231, i)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	do = base.I32_div_u_s(l4, int32(144))
	dp = m.G0
	h = dp - 288
	m.G0 = h
	cu = 1
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	dr = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	ds = base.I32_div_u_s(do*dq, dr)
	r = 0
	Y = l3
	bK = l3
aj:
	if uint32(ds) <= uint32(r) {
		goto ak
	}
	base.MemoryFill(m, h+32, int32(0), int32(256))
	switch cu {
	case 0, 5:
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
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(h))) = 16938329
	dt = *(*int32)(unsafe.Add(a, _consts[65]))
	du = Fn9489(m, dt, 17035231, h)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cr = int32(uint32(l4&-128) >> 7)
	if cr == 0 {
		goto aq
	}
	cs = cr
	bJ = l3
ar:
	Fn8770(m, bJ, l1)
	a = m.M
	ct = cs + -1
	if ct != 0 {
		cs = ct
		bJ = bJ + 128
		goto ar
	}
aq:
	goto a
A:
	co = int32(uint32(l4&-128) >> 7)
	if co == 0 {
		goto as
	}
	cp = co
	bI = l3
at:
	Fn8770(m, bI, l1)
	a = m.M
	cq = cp + -1
	if cq != 0 {
		cp = cq
		bI = bI + 128
		goto at
	}
as:
	goto a
z:
	cl = int32(uint32(l4&-64) >> 6)
	if cl == 0 {
		goto au
	}
	cm = cl
	bH = l3
av:
	Fn8761(m, bH, l1)
	a = m.M
	cn = cm + -1
	if cn != 0 {
		cm = cn
		bH = bH + 64
		goto av
	}
au:
	goto a
y:
	ci = int32(uint32(l4&-64) >> 6)
	if ci == 0 {
		goto aw
	}
	cj = ci
	bG = l3
ax:
	Fn8761(m, bG, l1)
	a = m.M
	ck = cj + -1
	if ck != 0 {
		cj = ck
		bG = bG + 64
		goto ax
	}
aw:
	goto a
x:
	bU = int32(uint32(l4) >> 6)
	dd = m.G0
	aH = dd - 320
	m.G0 = aH
	if bU == 0 {
		goto ay
	}
	bV = l1 + 16
	de = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = l1 + 12
	df = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = l1 + 8
	dg = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = l1 + 4
	dh = *(*int32)(unsafe.Add(a, uint32(bY)))
	di = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = l3
	bn = de
	bo = df
	bp = dg
	bq = dh
	br = di
	bZ = 0
az:
	b0 = 0
	base.MemoryFill(m, aH, b0, int32(320))
	bs = bm
	o = aH + -64
	bt = b0
aA:
	if 15 < uint32(bt) {
		goto aB
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bs)))
	b1 = 8
	b2 = int32(uint32((bu^base.I32_rotr(bu, int32(16)))&-16711936)>>(uint(b1)%32)) ^ base.I32_rotr(bu, b1)
aC:
	*(*int32)(unsafe.Add(a, uint32(o+64))) = b2
	b3 = 4
	b4 = bt + 1
	if b4 != 80 {
		bs = bs + b3
		o = o + b3
		bt = b4
		goto aA
	}
	bv = bo
	bw = bn
	bx = -40
	by = bp
	bA = aH
	bB = br
	bC = bq
	p = bv
	b5 = bw
	aS = bx
	q = by
	bz = bA
	aT = bB
	X = bC
aD:
	dn = *(*int32)(unsafe.Add(a, uint32(bz)))
	bD = aS + 40
	if uint32(bD) < 20 {
		goto aE
	}
	if 19 < uint32(aS) {
		goto aF
	}
	b7 = (q^X)&p ^ q&X
aG:
	if uint32(bD) < 60 {
		goto aH
	}
	b8 = -899497514
aI:
	bE = b8
	bF = b7
f:
	b9 = base.I32_rotl(X, int32(30))
	ca = b5 + base.I32_rotl(aT, int32(5)) + dn + bF + bE
	cb = aS + 1
	if cb != 40 {
		bv = q
		bw = p
		bx = cb
		by = b9
		bA = bz + 4
		bB = ca
		bC = aT
		p = bv
		b5 = bw
		aS = bx
		q = by
		bz = bA
		aT = bB
		X = bC
		goto aD
	}
	cc = p + bn
	*(*int32)(unsafe.Add(a, uint32(bV))) = cc
	cd = q + bo
	*(*int32)(unsafe.Add(a, uint32(bW))) = cd
	ce = b9 + bp
	*(*int32)(unsafe.Add(a, uint32(bX))) = ce
	cf = aT + bq
	*(*int32)(unsafe.Add(a, uint32(bY))) = cf
	cg = ca + br
	*(*int32)(unsafe.Add(a, uint32(l1))) = cg
	ch = bZ + 1
	if ch != bU {
		bm = bm + 64
		bn = cc
		bo = cd
		bp = ce
		bq = cf
		br = cg
		bZ = ch
		goto az
	}
ay:
	m.G0 = aH + 320
	goto a
aB:
	dj = *(*int32)(unsafe.Add(a, uint32(o+32)))
	dk = *(*int32)(unsafe.Add(a, uint32(o+52)))
	dl = *(*int32)(unsafe.Add(a, uint32(o+8)))
	dm = *(*int32)(unsafe.Add(a, uint32(o)))
	b2 = base.I32_rotl(dj^dk^dl^dm, int32(1))
	goto aC
aF:
	b6 = q ^ X ^ p
	if uint32(bD) < 40 {
		bE = 1859775393
		bF = b6
		goto f
	}
	b7 = b6
	goto aG
aE:
	bE = 1518500249
	bF = (q^p)&X ^ p
	goto f
aH:
	b8 = -1894007588
	goto aI
ak:
	m.G0 = h + 288
	goto a
b:
	Fn8797(m, h+32, l1)
	a = m.M
	r = r + 1
	Y = Y + 136
	bK = bK + 144
	goto aj
aJ:
	base.MemoryCopy(m, h+32, Y, int32(136))
	goto b
g:
	base.MemoryCopy(m, h+32, cy, int32(168))
	goto b
ap:
	cy = l3 + r*168
	goto g
h:
	base.MemoryCopy(m, h+32, cx, int32(72))
	goto b
ao:
	cx = l3 + r*72
	goto h
i:
	base.MemoryCopy(m, h+32, cw, int32(104))
	goto b
an:
	cw = l3 + r*104
	goto i
j:
	base.MemoryCopy(m, h+32, cv, int32(144))
	goto b
am:
	cv = bK
	goto j
al:
	switch cu {
	default:
		goto aJ
	case 1:
		cv = l3 + r*136
		goto j
	case 2:
		goto aK
	case 3:
		goto aL
	case 4:
	}
	cy = Y
	goto g
aL:
	cx = Y
	goto h
aK:
	cw = Y
	goto i
ad:
	m.G0 = i + 288
	goto a
c:
	Fn8797(m, i+32, l1)
	a = m.M
	s = s + 1
	Z = Z + 136
	bL = bL + 144
	goto ac
aM:
	base.MemoryCopy(m, i+32, Z, int32(136))
	goto c
k:
	base.MemoryCopy(m, i+32, cD, int32(168))
	goto c
ai:
	cD = l3 + s*168
	goto k
l:
	base.MemoryCopy(m, i+32, cC, int32(72))
	goto c
ah:
	cC = l3 + s*72
	goto l
m:
	base.MemoryCopy(m, i+32, cB, int32(104))
	goto c
ag:
	cB = l3 + s*104
	goto m
n:
	base.MemoryCopy(m, i+32, cA, int32(144))
	goto c
af:
	cA = bL
	goto n
ae:
	switch cz {
	default:
		goto aM
	case 1:
		cA = l3 + s*136
		goto n
	case 2:
		goto aN
	case 3:
		goto aO
	case 4:
	}
	cD = Z
	goto k
aO:
	cC = Z
	goto l
aN:
	cB = Z
	goto m
W:
	m.G0 = j + 288
	goto a
d:
	Fn8797(m, j+32, l1)
	a = m.M
	t = t + 1
	aa = aa + 136
	bM = bM + 144
	goto V
aP:
	base.MemoryCopy(m, j+32, aa, int32(136))
	goto d
o:
	base.MemoryCopy(m, j+32, cI, int32(168))
	goto d
ab:
	cI = l3 + t*168
	goto o
p:
	base.MemoryCopy(m, j+32, cH, int32(72))
	goto d
aa:
	cH = l3 + t*72
	goto p
q:
	base.MemoryCopy(m, j+32, cG, int32(104))
	goto d
Z:
	cG = l3 + t*104
	goto q
r:
	base.MemoryCopy(m, j+32, cF, int32(144))
	goto d
Y:
	cF = bM
	goto r
X:
	switch cE {
	default:
		goto aP
	case 1:
		cF = l3 + t*136
		goto r
	case 2:
		goto aQ
	case 3:
		goto aR
	case 4:
	}
	cI = aa
	goto o
aR:
	cH = aa
	goto p
aQ:
	cG = aa
	goto q
P:
	m.G0 = k + 288
	goto a
e:
	Fn8797(m, k+32, l1)
	a = m.M
	u = u + 1
	ab = ab + 136
	bN = bN + 144
	goto O
aS:
	base.MemoryCopy(m, k+32, ab, int32(136))
	goto e
s:
	base.MemoryCopy(m, k+32, cN, int32(168))
	goto e
U:
	cN = l3 + u*168
	goto s
t:
	base.MemoryCopy(m, k+32, cM, int32(72))
	goto e
T:
	cM = l3 + u*72
	goto t
u:
	base.MemoryCopy(m, k+32, cL, int32(104))
	goto e
S:
	cL = l3 + u*104
	goto u
v:
	base.MemoryCopy(m, k+32, cK, int32(144))
	goto e
R:
	cK = bN
	goto v
Q:
	switch cJ {
	default:
		goto aS
	case 1:
		cK = l3 + u*136
		goto v
	case 2:
		goto aT
	case 3:
		goto aU
	case 4:
	}
	cN = ab
	goto s
aU:
	cM = ab
	goto t
aT:
	cL = ab
	goto u
}
func Fn8975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a6, b, j, s, t, p, k, l, n, u, i, a7, a8, v, w, a9 int32
	var x, y, ba, z, A, B, C, D int32
	var E, F, bb, bc, bd, G, H, I, J, K, L, be, N, O, o, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, bf, d, bg, ac int64
	var bh, ad, bi, ae, bj, af, bk, ag, bl, ah, bm, q, bn, bo, ai, aj int64
	var bp, ak, al, e, am, an, c, f, ao, g, ap, aq, ar, h, as, at int64
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, r, a1, a2, a3, a4, a5 int64
	_ = a7
	a6 = m.G0
	b = a6 - 64
	m.G0 = b
	j = l0
h:
	s = *(*int32)(unsafe.Add(a, uint32(j+516)))
	if s != 0 {
		j = s
		goto h
	}
	E = *(*int64)(unsafe.Add(a, uint32(j+536)))
	F = *(*int64)(unsafe.Add(a, uint32(j+544)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	t = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E ^ 8317987319222330741
	p = l1 + l2
	k = b + 48
	l = l1
i:
	if uint32(p) <= uint32(l) {
		goto a
	}
	n = l
	u = p - l
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a7 = base.B2i32(uint32(k) <= uint32(i))
	if uint32(k) <= uint32(i) {
		x = n
		goto k
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i + v
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(a8)
	w = u + -1
	if w != 0 {
		n = n + v
		u = w
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(a9) < uint32(k) {
		goto a
	}
	x = p
k:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	bb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb + 8
	bc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+32))
	G = *(*int64)(unsafe.Add(a, uint32(b)+40))
	H = bd ^ G
	I = bc + H
	J = 16
	K = I ^ base.I64_rotl(H, J)
	L = 21
	be = *(*int64)(unsafe.Add(a, uint32(b)+8))
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	O = be + N
	o = 32
	P = K + base.I64_rotl(O, o)
	Q = base.I64_rotl(K, L) ^ P
	R = 13
	S = O ^ base.I64_rotl(N, R)
	T = I + S
	U = Q + base.I64_rotl(T, o)
	V = 17
	W = T ^ base.I64_rotl(S, V)
	X = P + W
	Y = X ^ base.I64_rotl(W, R)
	Z = U + Y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z ^ base.I64_rotl(Y, V)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(Z, o)
	aa = U ^ base.I64_rotl(Q, J)
	ab = aa + base.I64_rotl(X, o)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_rotl(aa, L) ^ ab
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab ^ G
	if uint32(k) <= uint32(i) {
		l = x
		goto i
	}
a:
	y = b + 8
	bf = *(*int64)(unsafe.Add(a, uint32(b+56)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+48)))
	z = b + 40
	A = ba - z
	d = (bf + base.I64_extend_i32_u(A)) << 56
	switch base.I32_extend8_s(A) + -1 {
	case 0:
		ah = d
		goto b
	case 1:
		ag = d
		goto c
	case 2:
		af = d
		goto d
	case 3:
		ae = d
		goto e
	case 4:
		ad = d
		goto f
	case 5:
		ac = d
		goto g
	case 6:
		goto l
	default:
		q = d
	}
m:
	B = b + 24
	bn = *(*int64)(unsafe.Add(a, uint32(B)))
	C = b + 32
	bo = *(*int64)(unsafe.Add(a, uint32(C)))
	ai = bo ^ q
	aj = bn + ai
	bp = *(*int64)(unsafe.Add(a, uint32(y)))
	D = b + 16
	ak = *(*int64)(unsafe.Add(a, uint32(D)))
	al = bp + ak
	e = 13
	am = al ^ base.I64_rotl(ak, e)
	an = aj + am
	c = 32
	f = 16
	ao = aj ^ base.I64_rotl(ai, f)
	g = 21
	ap = ao + base.I64_rotl(al, c)
	aq = base.I64_rotl(ao, g) ^ ap
	ar = base.I64_rotl(an, c) + aq
	h = 17
	as = an ^ base.I64_rotl(am, h)
	at = ap + as
	au = at ^ base.I64_rotl(as, e)
	av = ar + au
	aw = ar ^ base.I64_rotl(aq, f)
	ax = aw + base.I64_rotl(at, c)
	ay = base.I64_rotl(aw, g) ^ ax
	az = base.I64_rotl(av, c) ^ 255 + ay
	aA = av ^ base.I64_rotl(au, h)
	aB = ax ^ q + aA
	aC = aB ^ base.I64_rotl(aA, e)
	aD = az + aC
	aE = az ^ base.I64_rotl(ay, f)
	aF = aE + base.I64_rotl(aB, c)
	aG = base.I64_rotl(aE, g) ^ aF
	aH = base.I64_rotl(aD, c) + aG
	aI = aD ^ base.I64_rotl(aC, h)
	aJ = aF + aI
	aK = aJ ^ base.I64_rotl(aI, e)
	aL = aH + aK
	aM = aH ^ base.I64_rotl(aG, f)
	aN = aM + base.I64_rotl(aJ, c)
	aO = base.I64_rotl(aM, g) ^ aN
	aP = base.I64_rotl(aL, c) + aO
	aQ = aL ^ base.I64_rotl(aK, h)
	aR = aN + aQ
	aS = aR ^ base.I64_rotl(aQ, e)
	aT = aP + aS
	aU = aP ^ base.I64_rotl(aO, f)
	aV = aU + base.I64_rotl(aR, c)
	aW = base.I64_rotl(aU, g) ^ aV
	aX = base.I64_rotl(aT, c) + aW
	aY = aX ^ base.I64_rotl(aW, f)
	aZ = aT ^ base.I64_rotl(aS, h)
	a0 = aV + aZ
	r = aY + base.I64_rotl(a0, c)
	*(*int64)(unsafe.Add(a, uint32(y))) = r
	a1 = a0 ^ base.I64_rotl(aZ, e)
	a2 = aX + a1
	a3 = a2 ^ base.I64_rotl(a1, h)
	*(*int64)(unsafe.Add(a, uint32(D))) = a3
	a4 = base.I64_rotl(aY, g) ^ r
	*(*int64)(unsafe.Add(a, uint32(C))) = a4
	a5 = base.I64_rotl(a2, c)
	*(*int64)(unsafe.Add(a, uint32(B))) = a5
	m.G0 = b + 64
	return base.I32_wrap_i64(r ^ a3 ^ a5 ^ a4)
b:
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(z))))
	q = ah | bm
	goto m
c:
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(b+41))))
	ah = bl<<8 | ag
	goto b
d:
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(b+42))))
	ag = bk<<16 | af
	goto c
e:
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(b+43))))
	af = bj<<24 | ae
	goto d
f:
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(b+44))))
	ae = bi<<32 | ad
	goto e
g:
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(b+45))))
	ad = bh<<40 | ac
	goto f
l:
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(b+46))))
	ac = bg<<48 | d
	goto g
}
func Fn9027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, d, g, k, l, n, o, h, p, q, r, s, i, t, u, v int32
	var w, j, x, y, z, A, B, C, D, b, c, f int32
	e = 33
	switch l1 + -15 {
	case 0:
		f = e
		goto b
	default:
	case 3:
		goto d
	case 8:
		b = 4516
		c = e
		goto a
	}
	if l1 != 28 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if D == 0 {
		f = 59
		goto b
	}
c:
	b = 4481
	c = -1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	f = c
b:
	return f
d:
	d = 4517
	g = l4 + 24
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19544839)
	a = m.M
	if l != 0 {
		b = d
		c = 23
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19544845)
	a = m.M
	if o != 0 {
		b = d
		c = 24
		goto a
	}
	h = l4 + 24
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19544848)
	a = m.M
	if q != 0 {
		b = d
		c = 25
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19544854)
	a = m.M
	if s != 0 {
		b = d
		c = 26
		goto a
	}
	i = l4 + 24
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19544786)
	a = m.M
	if u != 0 {
		b = d
		c = 27
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19544861)
	a = m.M
	if w != 0 {
		b = d
		c = 28
		goto a
	}
	j = l4 + 24
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19544870)
	a = m.M
	if y != 0 {
		b = d
		c = 29
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19544878)
	a = m.M
	if A != 0 {
		b = d
		c = 30
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4+24)))
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19544809)
	a = m.M
	if C == 0 {
		goto c
	}
	b = 4518
	c = e
	goto a
}
func Fn9051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, w, c, n, e, x, o, h, i, y, z, b, A, B, p, q int32
	var C, D, E, j, k, F, G, H, I, d, J, r, K, L, N, s int32
	var f, t, u, O, P, v, g int32
	l = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n == l2 {
		g = l
		goto b
	}
	e = n
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	o = l0 + 884 + x<<2
	h = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if h != 0 {
		goto e
	}
	i = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0+368)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+364)))
	b = m.T0[z].(func(*base.Module, int32, int32) int32)(m, y, e)
	a = m.M
	if b < i {
		d = i
		goto a
	}
	if 127 < uint32(b) {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(b)
	d = 1
a:
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d <= l4-J {
		goto g
	}
	g = 2
b:
	m.G0 = c + 16
	return g
h:
	g = l
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	if f == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	base.MemoryCopy(m, O, u, f)
i:
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = P + f
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v != l2 {
		e = v
		goto d
	}
	goto h
e:
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h <= l4-N {
		goto j
	}
	g = 2
	goto b
f:
	if !(2047 < uint32(b)) {
		A = b&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(A)
		B = int32(uint32(b)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(B)
		d = 2
		goto a
	}
	if !(65535 < uint32(b)) {
		p = 63
		q = 128
		C = b&p | q
		*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(C)
		D = int32(uint32(b)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(D)
		E = int32(uint32(b)>>6)&p | q
		*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(E)
		d = 3
		goto a
	}
	if 1114111 < uint32(b) {
		d = i
		goto a
	}
	j = 63
	k = 128
	F = b&j | k
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(F)
	G = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(G)
	H = int32(uint32(b)>>6)&j | k
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(H)
	I = int32(uint32(b)>>12)&j | k
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(I)
	d = 4
	goto a
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+K))))
	f = d
	t = r + L + -3
	u = c + 12
	goto c
j:
	s = 1
	f = h
	t = e + s
	u = o + s
	goto c
}
func Fn9174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, b, r, f, w, x, y, aa, d, z, ab, j, s, g, A, B int32
	var ac, e, C, ad, o, D, c, E int32
	var F, t, k, h, G, ae, H, af, ag, I, J, u, K, L, N, O int64
	var P, l, n, i, Q, ah, R, ai, aj, S, T, v, U, V, W, X int64
	var Y, p, q int64
	Z = m.G0
	b = Z - 64
	m.G0 = b
	if l1 != 0 {
		goto f
	}
	F = 0
	o = 10
	p = F
	q = F
b:
	D = Fn9203(m, l0, p, q, o)
	a = m.M
	if D != 0 {
		c = D
		goto a
	}
	E = 0
g:
	m.G0 = b + 64
	return E
a:
	*(*int32)(unsafe.Add(a, _consts[6])) = c
	E = -1
	goto g
f:
	t = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch r + 2 {
	case 0:
		j = 0
		l = t
		goto c
	case 1:
		goto h
	default:
	}
	f = 28
	if 999999999 < uint32(r) {
		c = f
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	if k < 0 {
		c = f
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	x = b + 32
	h = 0
	G = 1000000000
	y = b + 60
	aa = m.G0
	d = aa - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(y))) = w
	if k|int64(-9223372036854775807-1) != h {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
d:
	Fn9588(m, d, G, h, k, h)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(x))) = ag
	m.G0 = d + 48
	I = 0
	J = *(*int64)(unsafe.Add(a, uint32(b)+40))
	u = I - J&1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if base.B2i32(u^J != I)|base.B2i32(ab != 0) != 0 {
		c = f
		goto a
	}
	if u < 0 {
		c = f
		goto a
	}
	K = 0
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	N = L + base.I64_extend_i32_u(r)
	O = base.I64_extend_i32_u(base.B2i32(uint64(N) < uint64(L))) + u
	P = K - O&1
	if P^O != K {
		c = f
		goto a
	}
	if P < 0 {
		c = f
		goto a
	}
	j = 1
	l = N
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	switch s + 2 {
	case 0:
		o = j
		p = l
		q = t
		goto b
	case 1:
		goto k
	default:
	}
	g = 28
	if 999999999 < uint32(s) {
		c = g
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if n < 0 {
		c = g
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	i = 0
	Q = 1000000000
	B = b + 28
	ac = m.G0
	e = ac - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	if n|int64(-9223372036854775807-1) != i {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
e:
	Fn9588(m, e, Q, i, n, i)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	m.G0 = e + 48
	S = 0
	T = *(*int64)(unsafe.Add(a, uint32(b)+8))
	v = S - T&1
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if base.B2i32(v^T != S)|base.B2i32(ad != 0) != 0 {
		c = g
		goto a
	}
	if v < 0 {
		c = g
		goto a
	}
	U = 0
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	W = V + base.I64_extend_i32_u(s)
	X = base.I64_extend_i32_u(base.B2i32(uint64(W) < uint64(V))) + v
	Y = U - X&1
	if Y^X != U {
		c = g
		goto a
	}
	if Y < 0 {
		c = g
		goto a
	}
	o = j | 4
	p = l
	q = W
	goto b
h:
	j = 2
	l = 0
	goto c
i:
	if uint64(k) < 2 {
		goto d
	}
	Fn9591(m, d+16, -1, 9223372036854775807, G, h)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(d)+16))
	H = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if h == H {
		goto n
	}
	z = base.B2i32(uint64(H) < uint64(h))
o:
	if z != 0 {
		goto j
	}
	goto d
n:
	z = base.B2i32(uint64(ae) < uint64(k))
	goto o
k:
	o = j | 8
	p = l
	q = t
	goto b
l:
	if uint64(n) < 2 {
		goto e
	}
	Fn9591(m, e+16, -1, 9223372036854775807, Q, i)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(e)+16))
	R = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if i == R {
		goto p
	}
	C = base.B2i32(uint64(R) < uint64(i))
q:
	if C != 0 {
		goto m
	}
	goto e
p:
	C = base.B2i32(uint64(ah) < uint64(n))
	goto q
}
func Fn9242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, r, f, w, x, y, aa, d, z, ab, j, s, g, A, B int32
	var ac, e, C, ad, o, D, c, E int32
	var F, t, k, h, G, ae, H, af, ag, I, J, u, K, L, N, O int64
	var P, l, n, i, Q, ah, R, ai, aj, S, T, v, U, V, W, X int64
	var Y, p, q int64
	Z = m.G0
	b = Z - 64
	m.G0 = b
	if l2 != 0 {
		goto f
	}
	F = 0
	o = 10
	p = F
	q = F
b:
	D = Fn9216(m, l0, (l3^-1)&1, l1, p, q, o)
	a = m.M
	if D != 0 {
		c = D
		goto a
	}
	E = 0
g:
	m.G0 = b + 64
	return E
a:
	*(*int32)(unsafe.Add(a, _consts[6])) = c
	E = -1
	goto g
f:
	t = 0
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch r + 2 {
	case 0:
		j = 0
		l = t
		goto c
	case 1:
		goto h
	default:
	}
	f = 28
	if 999999999 < uint32(r) {
		c = f
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	if k < 0 {
		c = f
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	x = b + 32
	h = 0
	G = 1000000000
	y = b + 60
	aa = m.G0
	d = aa - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(y))) = w
	if k|int64(-9223372036854775807-1) != h {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
d:
	Fn9588(m, d, G, h, k, h)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(x))) = ag
	m.G0 = d + 48
	I = 0
	J = *(*int64)(unsafe.Add(a, uint32(b)+40))
	u = I - J&1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if base.B2i32(u^J != I)|base.B2i32(ab != 0) != 0 {
		c = f
		goto a
	}
	if u < 0 {
		c = f
		goto a
	}
	K = 0
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	N = L + base.I64_extend_i32_u(r)
	O = base.I64_extend_i32_u(base.B2i32(uint64(N) < uint64(L))) + u
	P = K - O&1
	if P^O != K {
		c = f
		goto a
	}
	if P < 0 {
		c = f
		goto a
	}
	j = 1
	l = N
c:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	switch s + 2 {
	case 0:
		o = j
		p = l
		q = t
		goto b
	case 1:
		goto k
	default:
	}
	g = 28
	if 999999999 < uint32(s) {
		c = g
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if n < 0 {
		c = g
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	i = 0
	Q = 1000000000
	B = b + 28
	ac = m.G0
	e = ac - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	if n|int64(-9223372036854775807-1) != i {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
e:
	Fn9588(m, e, Q, i, n, i)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	m.G0 = e + 48
	S = 0
	T = *(*int64)(unsafe.Add(a, uint32(b)+8))
	v = S - T&1
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if base.B2i32(v^T != S)|base.B2i32(ad != 0) != 0 {
		c = g
		goto a
	}
	if v < 0 {
		c = g
		goto a
	}
	U = 0
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	W = V + base.I64_extend_i32_u(s)
	X = base.I64_extend_i32_u(base.B2i32(uint64(W) < uint64(V))) + v
	Y = U - X&1
	if Y^X != U {
		c = g
		goto a
	}
	if Y < 0 {
		c = g
		goto a
	}
	o = j | 4
	p = l
	q = W
	goto b
h:
	j = 2
	l = 0
	goto c
i:
	if uint64(k) < 2 {
		goto d
	}
	Fn9591(m, d+16, -1, 9223372036854775807, G, h)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(d)+16))
	H = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if h == H {
		goto n
	}
	z = base.B2i32(uint64(H) < uint64(h))
o:
	if z != 0 {
		goto j
	}
	goto d
n:
	z = base.B2i32(uint64(ae) < uint64(k))
	goto o
k:
	o = j | 8
	p = l
	q = t
	goto b
l:
	if uint64(n) < 2 {
		goto e
	}
	Fn9591(m, e+16, -1, 9223372036854775807, Q, i)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(e)+16))
	R = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if i == R {
		goto p
	}
	C = base.B2i32(uint64(R) < uint64(i))
q:
	if C != 0 {
		goto m
	}
	goto e
p:
	C = base.B2i32(uint64(ah) < uint64(n))
	goto q
}
func Fn9258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a1, k, Y, Z, a2, aa, ab, b, a3, ac, c, a4, v, a5, w, a6 int32
	var ad, x, a7, G, e, ae, af, ag, ah, H, ai, aj, ak, I, al, am int32
	var a8, l, n, a9, y, ba, z, bb, an, A, bc, J, f, ao, ap, aq int32
	var ar, K, as, at, au, L, av, aw, bd, o, ax, ay, az, N, be, O int32
	var bf, bg, p, aA, bh, bi, bj, P, aB, g, bk, aC, aD, bl, q, Q int32
	var r, aE, B, h, aF, bm, C, bn, aG, aH, bo, aI, aJ, bp, s, i int32
	var aK, aL, R, aM, aN, S, bq, d, br, D, bs, E, bt, aO, F, bu int32
	var T, j, aP, aQ, aR, aS, U, aT, aU, aV, V, aW, aX, bv, t, aY int32
	var W, bw, bx, X, by, aZ, a0, bz, u int32
	_, _, _, _ = bf, bh, bj, bz
	a1 = m.G0
	k = a1 - 16
	m.G0 = k
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch Y + -46 {
	case 0:
		goto m
	case 1:
		P = l0
		goto h
	default:
	}
	if Y != 0 {
		b = l0
		goto j
	}
k:
	ab = *(*int32)(unsafe.Add(a, _consts[159]))
	if ab != 0 {
		P = ab
		goto h
	}
n:
	*(*int32)(unsafe.Add(a, _consts[6])) = 48
	u = -1
g:
	m.G0 = k + 16
	return u
o:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if d&3 == 0 {
		j = d
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if br != 0 {
		goto p
	}
	aY = d - d
q:
	W = aY + 1
	if uint32(bq) < uint32(W) {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	aZ = d
	a0 = bw
s:
	bz = Fn9535(m, a0, aZ)
	a = m.M
	u = S
	goto g
h:
	Fn9293(m)
	a = m.M
	aB = P + -1
t:
	g = aB + 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bk == 47 {
		aB = g
		goto t
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[160]))
	if aD == aC {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, _consts[161]))
	q = aC
	Q = aD
	r = -1
v:
	aE = bl + Q<<3
	B = *(*int32)(unsafe.Add(a, uint32(aE+-8)))
	h = Fn9540(m, B)
	a = m.M
	if r == -1 {
		goto w
	}
	if uint32(h) <= uint32(q) {
		s = q
		i = r
		goto i
	}
w:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if h != 0 {
		goto x
	}
	if aF&255 != 47 {
		goto l
	}
x:
	bm = Fn9530(m, g, B, h)
	a = m.M
	if bm != 0 {
		s = q
		i = r
		goto i
	}
	if h == 0 {
		aI = aF
		goto y
	}
	C = h
z:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(B+-1+C))))
	if bn != 47 {
		aH = C
		goto A
	}
	aG = C + -1
	if aG != 0 {
		C = aG
		goto z
	}
	aH = 0
A:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g+aH))))
	aI = bo
y:
	aJ = aI & 255
	if aJ == 47 {
		goto l
	}
	if aJ != 0 {
		s = q
		i = r
		goto i
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	bp = *(*int32)(unsafe.Add(a, uint32(aE+-4)))
	s = h
	i = bp
i:
	aK = Q + -1
	if aK != 0 {
		q = s
		Q = aK
		r = i
		goto v
	}
	if i != -1 {
		goto B
	}
u:
	*(*int32)(unsafe.Add(a, _consts[6])) = 44
	S = -1
C:
	if S != -1 {
		goto o
	}
	u = -1
	goto g
j:
	a3 = 0
	ac = *(*int32)(unsafe.Add(a, _consts[162]))
	c = *(*int32)(unsafe.Add(a, _consts[159]))
	if c&3 == a3 {
		e = c
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a4 != 0 {
		goto D
	}
	n = c - c
E:
	if b&3 == 0 {
		f = b
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a9 != 0 {
		goto F
	}
	ax = b - b
G:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c+n+-1))))
	az = base.B2i32(ay != 47)
	N = n + ax + az + 1
	be = *(*int32)(unsafe.Add(a, _consts[163]))
	if uint32(N) <= uint32(be) {
		p = ac
		aA = c
		goto H
	}
	O = Fn9583(m, ac, N)
	a = m.M
	if O == 0 {
		goto n
	}
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[163])) = N
	*(*int32)(unsafe.Add(a, _consts[162])) = O
	bg = *(*int32)(unsafe.Add(a, _consts[159]))
	p = O
	aA = bg
H:
	bh = Fn9535(m, p, aA)
	a = m.M
	if ay == 47 {
		goto I
	}
	bi = 47
	*(*uint16)(unsafe.Add(a, uint32(p+n))) = uint16(bi)
I:
	bj = Fn9535(m, p+n+az, b)
	a = m.M
	P = p
	goto h
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if Z == 0 {
		goto k
	}
	if Z == 47 {
		goto J
	}
	aa = 0
K:
	b = l0 + aa
	goto j
J:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if a2 == 0 {
		goto k
	}
	aa = 2
	goto K
d:
	n = l - c
	goto E
b:
	ae = e + -5
	af = e + -4
L:
	ag = 4
	ah = ae + ag
	H = af + ag
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	aj = -2139062144
	if (16843008-ai|ai)&aj == aj {
		ae = ah
		af = H
		goto L
	}
	ak = ah
	I = H
M:
	al = 1
	am = ak + al
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a8 != 0 {
		ak = am
		I = I + al
		goto M
	}
	l = am
	goto d
D:
	v = c + 1
	if v&3 == 0 {
		e = v
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a5 == 0 {
		l = v
		goto d
	}
	w = c + 2
	if w&3 == 0 {
		e = w
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a6 == 0 {
		l = w
		goto d
	}
	ad = 3
	x = c + ad
	if x&ad == 0 {
		e = x
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a7 == 0 {
		l = x
		goto d
	}
	G = c + 4
	if G&3 != 0 {
		l = G
		goto d
	}
	e = G
	goto b
e:
	ax = o - b
	goto G
c:
	ao = f + -5
	ap = f + -4
N:
	aq = 4
	ar = ao + aq
	K = ap + aq
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	at = -2139062144
	if (16843008-as|as)&at == at {
		ao = ar
		ap = K
		goto N
	}
	au = ar
	L = K
O:
	av = 1
	aw = au + av
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bd != 0 {
		au = aw
		L = L + av
		goto O
	}
	o = aw
	goto e
F:
	y = b + 1
	if y&3 == 0 {
		f = y
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ba == 0 {
		o = y
		goto e
	}
	z = b + 2
	if z&3 == 0 {
		f = z
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bb == 0 {
		o = z
		goto e
	}
	an = 3
	A = b + an
	if A&an == 0 {
		f = A
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bc == 0 {
		o = A
		goto e
	}
	J = b + 4
	if J&3 != 0 {
		o = J
		goto e
	}
	f = J
	goto c
B:
	aL = g + s + -1
P:
	R = aL + 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aM == 47 {
		aL = R
		goto P
	}
	if aM != 0 {
		goto Q
	}
	aN = 17002941
R:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = aN
	S = i
	goto C
Q:
	aN = R
	goto R
r:
	if l4 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 68
	u = -1
	goto g
f:
	aY = t - d
	goto q
a:
	aP = j + -5
	aQ = j + -4
T:
	aR = 4
	aS = aP + aR
	U = aQ + aR
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	aU = -2139062144
	if (16843008-aT|aT)&aU == aU {
		aP = aS
		aQ = U
		goto T
	}
	aV = aS
	V = U
U:
	aW = 1
	aX = aV + aW
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bv != 0 {
		aV = aX
		V = V + aW
		goto U
	}
	t = aX
	goto f
p:
	D = d + 1
	if D&3 == 0 {
		j = D
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bs == 0 {
		t = D
		goto f
	}
	E = d + 2
	if E&3 == 0 {
		j = E
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bt == 0 {
		t = E
		goto f
	}
	aO = 3
	F = d + aO
	if F&aO == 0 {
		j = F
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bu == 0 {
		t = F
		goto f
	}
	T = d + 4
	if T&3 != 0 {
		t = T
		goto f
	}
	j = T
	goto a
S:
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = Fn9583(m, bx, W)
	a = m.M
	if X == 0 {
		*(*int32)(unsafe.Add(a, _consts[6])) = 48
		u = -1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = W
	*(*int32)(unsafe.Add(a, uint32(l2))) = X
	by = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aZ = by
	a0 = X
	goto s
}
func Fn9356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, c, u, C, o, b, D, E, i, X, p, F, Y, Z, G, aa int32
	var v, ab, ac, w, H, j, I, J, x, d, q, y, K, ad, L, z int32
	var r, k, N, O, e, l, s, P, f, Q, ae, R, g, n, af, t int32
	var S, ag, ah, T, ai, A, aj, ak, U, B, h, V, al int32
	_, _, _, _ = ab, ae, aj, al
	W = m.G0
	c = W - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u != 0 {
		goto e
	}
	C = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	b = l0 + 32
	if u == o {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D == 1 {
		goto h
	}
	E = D
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = E
j:
	i = 2
	X = m.G0
	p = X - 16
	m.G0 = p
	F = -100
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y != i {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z != i {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	G = F + 2
	if G != 0 {
		F = G
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa != i {
		goto a
	}
l:
	v = 0
	ab = Fn9566(m, b, i, v, v, v)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac == i {
		goto l
	}
a:
	m.G0 = p + 16
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w != 0 {
		goto m
	}
	H = 2
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if w != 0 {
		goto j
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = 0
	J = base.B2i32(j != I)
	if l1 == I {
		e = j
		l = o
		s = J
		goto b
	}
	if j == 0 {
		e = j
		l = o
		s = J
		goto b
	}
	x = l1
	d = j
	q = 0
o:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y != 0 {
		goto p
	}
	K = 1
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	if y == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c + 12
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad + 1
	z = x
	r = q
s:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	N = 0
	O = base.B2i32(k != N)
	if z == N {
		e = k
		l = r
		s = O
		goto b
	}
	if k != 0 {
		x = z
		d = k
		q = r
		goto o
	}
	e = k
	l = r
	s = O
b:
	if s == 0 {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if P == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
u:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
w:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == f {
		goto x
	}
	Q = f
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if f != f {
		goto w
	}
	if f != 2 {
		goto z
	}
	ae = Fn9567(m, b, 1, 0)
	a = m.M
z:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R == 0 {
		goto A
	}
	g = R
B:
	n = c + 12
	af = m.G0
	t = af - 16
	m.G0 = t
	S = -100
C:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if ag != g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if ah != g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	T = S + 2
	if T != 0 {
		S = T
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if ai != g {
		goto c
	}
D:
	A = 0
	aj = Fn9566(m, n, g, A, A, A)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if ak == g {
		goto D
	}
c:
	m.G0 = t + 16
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U != 0 {
		g = U
		goto B
	}
A:
	if l == 0 {
		goto d
	}
	B = l + 12
E:
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	if h == h {
		goto F
	}
	V = h
G:
	*(*int32)(unsafe.Add(a, uint32(B))) = V
	if h != h {
		goto E
	}
	if h != 2 {
		goto d
	}
	al = Fn9567(m, B, 1, 0)
	a = m.M
d:
	m.G0 = c + 16
	return 0
e:
	C = u
	goto f
h:
	E = 2
	goto i
m:
	H = w
	goto n
p:
	K = y
	goto q
r:
	if q != 0 {
		goto H
	}
	L = d
I:
	z = x + -1
	r = L
	goto s
H:
	L = q
	goto I
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto v
x:
	Q = 0
	goto y
F:
	V = 0
	goto G
}
func Fn9360(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, w, h, x, y, e, b, k, z, l, f, A, B, n, o, g int32
	var C, p, q, D, r, E, s, t, i, u, v, j, d int32
	_ = C
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, _consts[66]))
	if w == 19951440 {
		goto e
	}
	h = 19951440
	*(*int32)(unsafe.Add(a, _consts[66])) = h
	x = 0
	*(*int32)(unsafe.Add(a, _consts[164])) = x
	*(*int32)(unsafe.Add(a, _consts[165])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[166])) = 16777216
	y = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[168])) = y
	*(*int32)(unsafe.Add(a, _consts[169])) = 8388608
	*(*int32)(unsafe.Add(a, _consts[170])) = h
	*(*int32)(unsafe.Add(a, _consts[171])) = h
e:
	e = *(*int32)(unsafe.Add(a, _consts[67]))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = b & 1073741823
	if e != k {
		goto b
	}
	if c&8 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if -1 < z {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	r = b & 1073741824
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E == 0 {
		t = r
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
	if c&4 != 0 {
		goto g
	}
	s = 10
h:
	return s
a:
	return d
d:
	i = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	u = 19951512
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	v = l0 + 16
	if i == u {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = v
i:
	*(*int32)(unsafe.Add(a, _consts[173])) = v
	j = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = j
	if t == j {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	d = 62
	goto a
b:
	f = 10
	if k != 0 {
		d = f
		goto a
	}
	if b == 0 {
		goto j
	}
	if c&4 == 0 {
		d = f
		goto a
	}
j:
	if c&128 == 0 {
		o = e
		goto k
	}
	A = *(*int32)(unsafe.Add(a, _consts[172]))
	if A != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = -12
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[68])) = l0 + 16
	if B != 0 {
		goto m
	}
	n = e
n:
	o = n
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = base.B2i32(g == b)
	if g == b {
		goto o
	}
	p = g
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	if g == b {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
	q = 12
	if c&q != q {
		d = f
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if D == 0 {
		d = f
		goto a
	}
	return 56
c:
	if c&3 != 1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if !(uint32(l) <= 2147483646) {
		return 6
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l + 1
	return 0
m:
	n = e | -2147483648
	goto n
o:
	p = o | b&1073741824
	goto p
q:
	if c&8 == 0 {
		t = b
		goto d
	}
	r = b
	goto f
g:
	s = 56
	goto h
}
func Fn9411(m *base.Module, l0 float64) float64 {
	o := m.M
	var h int64
	var d, e, i int32
	var c, a, f, b, j, k, p, q, l, n, g float64
	h = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if uint32(d) < 1141899264 {
		goto c
	}
	if base.F64_ne(l0, l0) != 0 {
		g = l0
		goto b
	}
	return base.F64_copysign(float64(1.5707963267948966), l0)
b:
	return g
c:
	if 1071382527 < uint32(d) {
		goto d
	}
	if 1044381696 <= uint32(d) {
		a = l0
		e = -1
		goto a
	}
	g = l0
	goto b
a:
	f = base.F64_mul(a, a)
	b = base.F64_mul(f, f)
	j = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	k = base.F64_mul(f, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if 1071382527 < uint32(d) {
		goto e
	}
	return base.F64_sub(a, base.F64_mul(a, base.F64_add(j, k)))
d:
	c = base.F64_abs(l0)
	if 1072889855 < uint32(d) {
		goto f
	}
	if 1072037887 < uint32(d) {
		goto g
	}
	a = base.F64_div(base.F64_add(base.F64_add(c, c), float64(-1)), base.F64_add(c, float64(2)))
	e = 0
	goto a
f:
	if 1073971199 < uint32(d) {
		goto h
	}
	a = base.F64_div(base.F64_add(c, float64(-1.5)), base.F64_add(base.F64_mul(c, float64(1.5)), float64(1)))
	e = 2
	goto a
g:
	a = base.F64_div(base.F64_add(c, float64(-1)), base.F64_add(c, float64(1)))
	e = 1
	goto a
h:
	a = base.F64_div(float64(-1), c)
	e = 3
	goto a
e:
	i = e << 3
	p = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[174])))
	q = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[175])))
	l = base.F64_sub(p, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(j, k)), q), a))
	if h < 0 {
		goto i
	}
	n = l
j:
	g = n
	goto b
i:
	n = base.F64_neg(l)
	goto j
}
func Fn9441(m *base.Module, l0 float64) float64 {
	var a, k, l, d int64
	var n, e, f, o int32
	var p, q, b, g, h, r, s, t, i, j, c, u, v float64
	a = base.I64_reinterpret_f64(l0)
	if 4503599627370495 < a {
		goto c
	}
	if base.F64_ne(l0, float64(0)) != 0 {
		goto d
	}
	return math.Float64frombits(uint64(0xfff0000000000000))
b:
	return v
a:
	o = f + 614242
	p = base.F64_convert_i32_s(e + int32(uint32(o)>>20))
	q = base.F64_mul(p, float64(0.30102999566361177))
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(o&1048575+1072079006)<<32|d&4294967295), float64(-1))
	g = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(b, g)) & -4294967296)
	r = float64(0.4342944818781689)
	s = base.F64_mul(h, r)
	t = base.F64_add(q, s)
	i = base.F64_div(b, base.F64_add(b, float64(2)))
	j = base.F64_mul(i, i)
	c = base.F64_mul(j, j)
	u = base.F64_add(base.F64_mul(i, base.F64_add(g, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(j, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(b, h), g))
	v = base.F64_add(t, base.F64_add(base.F64_add(s, base.F64_sub(q, t)), base.F64_add(base.F64_mul(u, r), base.F64_add(base.F64_mul(p, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(u, h), float64(2.5082946711645275e-11))))))
	goto b
e:
	l = base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16)))
	d = l
	e = -1077
	f = base.I32_wrap_i64(int64(uint64(l) >> 32))
	goto a
c:
	if 9218868437227405311 < uint64(a) {
		v = l0
		goto b
	}
	n = -1023
	k = int64(uint64(a) >> 32)
	if k == 1072693248 {
		goto f
	}
	d = a
	e = n
	f = base.I32_wrap_i64(k)
	goto a
d:
	if -1 < a {
		goto e
	}
	return base.F64_div(base.F64_sub(l0, l0), float64(0))
f:
	if base.I32_wrap_i64(a) != 0 {
		d = a
		e = n
		f = 1072693248
		goto a
	}
	return float64(0)
}
func Fn9543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, F, G, q, h, H, r, I, J, s, i, K, t, L, u, v int32
	var j, N, w, O, P, Q, d, b, c, g, ac, k, x, l, y, R int32
	var S, T, U, z, A, n, o, V, W, X, B, C, p, Y, Z, aa int32
	var ab, D, e, f int32
	if (l1^l0)&3 == 0 {
		goto i
	}
	A = l1
	n = l2
	o = l0
d:
	if n == 0 {
		D = o
		goto c
	}
	V = A
	W = n
	X = o
j:
	B = V
	C = W
	p = X
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(Y)
	if Y != 0 {
		goto l
	}
	e = p
	f = C
a:
	if f == 0 {
		goto m
	}
	base.MemoryFill(m, e, int32(0), f)
m:
	return e
c:
	e = D
	f = 0
	goto a
i:
	E = base.B2i32(l2 != 0)
	if l1&3 != 0 {
		goto n
	}
	d = l1
	b = l2
	c = l0
	g = E
b:
	if g == 0 {
		D = c
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ac != 0 {
		goto o
	}
	e = c
	f = b
	goto a
n:
	if l2 == 0 {
		d = l1
		b = l2
		c = l0
		g = E
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
	if F == 0 {
		e = l0
		f = l2
		goto a
	}
	G = 1
	q = l0 + G
	h = l2 + -1
	H = 0
	r = l1 + G
	if r&3 == H {
		goto e
	}
	if h == 0 {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(I)
	if I == 0 {
		e = q
		f = h
		goto a
	}
	J = 2
	s = l0 + J
	i = l2 + -2
	K = 0
	t = l1 + J
	if t&3 == K {
		goto f
	}
	if i == 0 {
		goto f
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(L)
	if L == 0 {
		e = s
		f = i
		goto a
	}
	u = 3
	v = l0 + u
	j = l2 + -3
	N = 0
	w = l1 + u
	if w&u == N {
		goto g
	}
	if j == 0 {
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(O)
	if O == 0 {
		e = v
		f = j
		goto a
	}
	P = 4
	Q = l2 + -4
	d = l1 + P
	b = Q
	c = l0 + P
	g = base.B2i32(Q != 0)
	goto b
e:
	d = r
	b = h
	c = q
	g = base.B2i32(h != H)
	goto b
f:
	d = t
	b = i
	c = s
	g = base.B2i32(i != K)
	goto b
g:
	d = w
	b = j
	c = v
	g = base.B2i32(j != N)
	goto b
o:
	if uint32(b) < 4 {
		A = d
		n = b
		o = c
		goto d
	}
	k = d
	x = b
	l = c
p:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	R = -2139062144
	if (16843008-y|y)&R != R {
		V = k
		W = x
		X = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	S = 4
	T = l + S
	U = k + S
	z = x + -4
	if 3 < uint32(z) {
		k = U
		x = z
		l = T
		goto p
	}
	A = U
	n = z
	o = T
	goto d
h:
	D = aa
	goto c
l:
	Z = 1
	aa = p + Z
	ab = C + -1
	if ab != 0 {
		B = B + Z
		C = ab
		p = aa
		goto k
	}
	goto h
	goto h
}
