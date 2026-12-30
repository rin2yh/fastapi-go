//go:build !arm64 && !amd64

package p96

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95"
	"math"
	"unsafe"
)

func Fn55(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = l0 + -33
	if 93 < uint32(a) {
		b = 55
	} else {
		c = int32(*(*uint8)(unsafe.Add(d, uint32(a)+uint32(_consts[0]))))
		b = c
	}
	return b
}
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
	ai = Fn4137(m)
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
		aj = Fn4137(m)
		a = m.M
		f = 0
		goto b
	}
	u = t + 12
	e = Fn4698(m, ah, u)
	a = m.M
	if e != 0 {
		goto o
	}
	ak = Fn4137(m)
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
	ah = Fn4137(m)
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
		ai = Fn4137(m)
		a = m.M
		c = 0
		goto b
	}
	s = r + 12
	f = Fn4698(m, ag, s)
	a = m.M
	if f != 0 {
		goto n
	}
	aj = Fn4137(m)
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
		b = Fn4698(m, l10, 36)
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
		Q = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, Q, 16912310)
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
				c = Fn4698(m, V, 36)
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
				X = *(*int32)(unsafe.Add(a, _consts[1]))
				Fn4116(m, X, 16794695)
				a = m.M
				n = W
			}
			if n == 0 {
				r = q
			} else {
				B = 16
				h = Fn4698(m, l10, B)
				a = m.M
				if h != 0 {
					base.MemoryFill(m, h, int32(0), B)
					*(*int32)(unsafe.Add(a, uint32(h+4))) = h + 8
					*(*int32)(unsafe.Add(a, uint32(h))) = 2
					j = h
				} else {
					Y = Fn4137(m)
					a = m.M
					j = 0
				}
				if j == 0 {
					r = q
				} else {
					*(*int32)(unsafe.Add(a, uint32(j+12))) = g
					*(*int32)(unsafe.Add(a, uint32(j+8))) = n
					Z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
					d = Fn4698(m, Z, 36)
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
func Fn473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, aH, f, aI, aJ, aK, aL, d, aM, aN, J, K, aO, h, b, aP int32
	var g, L, j, N, l, O, P, n, Q, R, o, S, T, p, U, V int32
	var q, W, X, aQ, aR, Y, Z, aa, aS, aT, aU, ab, ac, ad, aV, aW int32
	var ae, aX, C, aY, D, af, aZ, a0, a1, r, ag, ah, a2, a3, e, a4 int32
	var s, a5, t, a6, ai, u, a7, E, i, aj, ak, al, am, F, an, ao int32
	var ap, G, aq, ar, a8, k, as, H, a9, ba, v, at, w, au, av, x int32
	var aw, ax, y, ay, az, z, aA, aB, A, aC, aD, bb, bc, aE, aF, aG int32
	var I int32
	var bd, be, bf, bg, c int64
	_, _, _, _, _, _, _ = aP, aT, aU, aY, a1, a3, ba
	B = 0
	aH = m.G0
	f = aH - 48
	m.G0 = f
	bd = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(f))) = be
	aI = 16873088
	aJ = int32(*(*int8)(unsafe.Add(a, _consts[4])))
	aK = Fn12674(m, 16961944, aJ, 4)
	a = m.M
	if aK != 0 {
		goto t
	}
	aL = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = 28
	h = aL
o:
	if h == 0 {
		I = B
		goto p
	}
	b = Fn2363(m, 1, 12376)
	a = m.M
	if b != 0 {
		goto u
	}
	aP = Fn4137(m)
	a = m.M
v:
	if b == 0 {
		goto w
	}
	j = Fn2362(m, 1024)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	if N == 0 {
		goto y
	}
	Fn2365(m, N)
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
	Fn2144(m, l)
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
	Fn2144(m, n)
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
	Fn2144(m, o)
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
	Fn2144(m, p)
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
	Fn2144(m, q)
	a = m.M
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if aQ != 0 {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if aR == 0 {
		goto q
	}
z:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y == 0 {
		goto q
	}
	Fn2365(m, Y)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if Z == 0 {
		goto A
	}
	Fn2365(m, Z)
	a = m.M
A:
	aa = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aa == 0 {
		goto B
	}
	Fn2365(m, aa)
	a = m.M
B:
	Fn2365(m, b)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, _consts[6]))
	aT = Fn1132(m, aS)
	a = m.M
w:
	aU = Fn12617(m, h)
	a = m.M
	I = B
p:
	m.G0 = f + 48
	return I
t:
	d = Fn12722(m, 1184)
	a = m.M
	if d == 0 {
		h = 0
		goto o
	}
	base.MemoryFill(m, d, int32(0), int32(128))
	aM = Fn12677(m, aI, 43)
	a = m.M
	if aM != 0 {
		goto C
	}
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if aN == 114 {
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
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 5765
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 5766
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 5767
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 5768
	bf = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+132)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+140)) = bg
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = d + 128
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d + 156
	aO = Fn12651(m, d)
	a = m.M
	h = aO
	goto o
D:
	J = 8
	goto E
x:
	*(*int32)(unsafe.Add(a, uint32(b+2748))) = 37
	*(*int64)(unsafe.Add(a, uint32(b+456))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = h
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j + 1024
	*(*int32)(unsafe.Add(a, uint32(b+4))) = j
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	if l1 == 0 {
		goto F
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ab {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b+2284))) = l1
H:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b+2752))) = D
	af = b + 464
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1 < aZ {
		goto r
	}
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if a0 != 10 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f+44))) = 0
	a1 = Fn451(m, b, f+16)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if r == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto h
	}
	Fn2144(m, r)
	a = m.M
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a2 < 2 {
		goto I
	}
r:
	a3 = Fn12617(m, h)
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
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a4 != 0 {
		goto J
	}
	as = e - e
K:
	H = Fn2362(m, as+1)
	a = m.M
	if H == 0 {
		v = D
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	ba = Fn12680(m, H, a9)
	a = m.M
	v = H
i:
	at = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	if at == 0 {
		goto L
	}
	Fn2365(m, at)
	a = m.M
L:
	w = *(*int32)(unsafe.Add(a, uint32(b+2716)))
	if w == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto j
	}
	Fn2144(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b+2720)))
	if x == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto k
	}
	Fn2144(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if y == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = az
	if az != 0 {
		goto l
	}
	Fn2144(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b+2284)))
	if z == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto m
	}
	Fn2144(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b+2288)))
	if A == 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		goto n
	}
	Fn2144(m, A)
	a = m.M
n:
	bb = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if bb != 0 {
		goto M
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if bc == 0 {
		goto s
	}
M:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if aE == 0 {
		goto s
	}
	Fn2365(m, aE)
	a = m.M
s:
	aF = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if aF == 0 {
		goto N
	}
	Fn2365(m, aF)
	a = m.M
N:
	aG = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aG == 0 {
		goto O
	}
	Fn2365(m, aG)
	a = m.M
O:
	Fn2365(m, b)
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
	ac = 16998288
	ad = Fn12685(m, ac)
	a = m.M
	if -1 < ad {
		goto P
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aW, 16900328)
	a = m.M
	C = aV
Q:
	*(*int32)(unsafe.Add(a, uint32(b+2284))) = C
	if C != 0 {
		goto H
	}
	aY = Fn12617(m, h)
	a = m.M
	v = B
	goto i
P:
	ae = 0
	aX = Fn3050(m, ac, ad, 1, ae, ae)
	a = m.M
	C = aX
	goto Q
b:
	as = k - e
	goto K
a:
	aj = i + -5
	ak = i + -4
R:
	al = 4
	am = aj + al
	F = ak + al
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	ao = -2139062144
	if (16843008-an|an)&ao == ao {
		aj = am
		ak = F
		goto R
	}
	ap = am
	G = F
S:
	aq = 1
	ar = ap + aq
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a8 != 0 {
		ap = ar
		G = G + aq
		goto S
	}
	k = ar
	goto b
J:
	s = e + 1
	if s&3 == 0 {
		i = s
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a5 == 0 {
		k = s
		goto b
	}
	t = e + 2
	if t&3 == 0 {
		i = t
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a6 == 0 {
		k = t
		goto b
	}
	ai = 3
	u = e + ai
	if u&ai == 0 {
		i = u
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a7 == 0 {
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
func Fn628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, _consts[15]))
	an = Fn4103(m, am, 17043704, b)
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
	g = c<<4 + 20252432
b:
	if q != 0 {
		h = g
		goto a
	}
	Fn515(m, b+16)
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
	d = Fn507(m, l2)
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
	au = *(*int32)(unsafe.Add(a, _consts[6]))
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
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ax, 17038282)
	a = m.M
	h = aw
	goto a
z:
	if uint32(e) < 256 {
		goto B
	}
	goto h
y:
	D = Fn1656(m, d)
	a = m.M
	if D != -1 {
		i = D
		goto i
	}
	ap = 0
	E = *(*int32)(unsafe.Add(a, _consts[6]))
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
	as = Fn4118(m, G, ar)
	a = m.M
	if as == aq {
		goto e
	}
	Fn4109(m, E)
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
	Fn2144(m, d)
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
	ay = Fn516(m, l2, b+16, Q)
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
	Y = Fn624(m, l0+u, l, r, k, 2147483647, v)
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
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	if o == aB {
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13]))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14]))) = aD + -1
	Fn2197(m, o)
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
	f = Fn2372(m, 20)
	a = m.M
	if f != 0 {
		goto L
	}
	aF = Fn4137(m)
	a = m.M
	g = 0
	goto b
J:
	j = Fn2372(m, 16)
	a = m.M
	if j == 0 {
		aE = Fn4137(m)
		a = m.M
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = aa + 1
M:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	p = j
	goto K
L:
	ad = c >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = ae + 1
N:
	Fn2197(m, f)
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
func Fn763(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = Fn516(m, l0, b+52, i)
	a = m.M
	if y != 0 {
		goto e
	}
	k = 0
	z = Fn516(m, l1, b+8, k)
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
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	F = Fn4103(m, E, 16856033, b)
	a = m.M
	c = i
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == -1 {
		goto g
	}
	Fn515(m, b+52)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if U == -1 {
		goto h
	}
	Fn515(m, b+8)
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
	if G != 20154224 {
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
	if H != 20154224 {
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
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	J = Fn1132(m, I)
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
	L = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, L, 16907759)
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
		f = 20268832
		goto b
	}
	if !(uint32(e) < 2147483631) {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, O, 16928966)
		a = m.M
		f = N
		goto b
	}
	d = Fn2372(m, e+17)
	a = m.M
	if d == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20154224
	q = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = q + 1
p:
	Fn2197(m, d)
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
	r = Fn4137(m)
	a = m.M
	if r != 0 {
		s = r
		goto q
	}
	t = 0
	goto r
}
func Fn882(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn2362(m, w)
	a = m.M
	if l != 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = Fn1132(m, aj)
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
	R = Fn12678(m, e, Q)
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
	h = Fn3052(m, e)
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
	ap = *(*int32)(unsafe.Add(a, _consts[18]))
	aq = Fn4103(m, ap, 17051649, c+32)
	a = m.M
	f = ao
b:
	Fn2365(m, l)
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
	if as != 20155396 {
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
	au = *(*int32)(unsafe.Add(a, _consts[19]))
	av = Fn4103(m, au, 16946389, c+16)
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
	Fn2144(m, b)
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
	ar = Fn2166(m, b, e)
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
	Fn2144(m, b)
	a = m.M
g:
	y = ar
	goto f
u:
	an = Fn4396(m, h)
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
	Fn2144(m, h)
	a = m.M
h:
	x = an
	goto v
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[19]))
	ay = Fn4103(m, ax, 16946389, c)
	a = m.M
	f = aw
	goto b
}
func Fn1116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 16801820
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	A = Fn4103(m, z, 16797031, c)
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
	n = 16841824
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16801820
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	C = *(*int32)(unsafe.Add(a, _consts[15]))
	D = Fn4103(m, C, 16859100, c+16)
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
	n = 16902900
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
	Fn2144(m, b)
	a = m.M
	e = k
	goto a
}
func Fn1146(m *base.Module, l0 int32, l1 int32) int32 {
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
	Q = *(*int32)(unsafe.Add(a, _consts[15]))
	if l1 != 20198636 {
		goto g
	}
	u = 16920033
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(d))) = 16913587
	T = Fn4103(m, Q, 16847981, d)
	a = m.M
	m.G0 = d + 16
	b = 0
a:
	m.G0 = c + 16
	return b
f:
	U = Fn2158(m, l0, 20280248, c+12)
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
	j = *(*int32)(unsafe.Add(a, _consts[12]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	if k == v {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21]))) = W + -1
	Fn2197(m, k)
	a = m.M
	e = k
l:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	x = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Z = Fn2171(m, l0, 20280248, l)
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
	Fn2144(m, n)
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
	Fn2144(m, f)
	a = m.M
e:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, ad, 16788341)
	a = m.M
	b = ac
	goto a
r:
	l = v
	goto m
k:
	w = Fn4220(m, 20187664)
	a = m.M
	if w == 0 {
		goto r
	}
	e = w
	goto l
c:
	Fn4147(m, 16960581, 569)
	a = m.M
	r = -1
	goto d
o:
	ai = Fn1566(m, h, l1)
	a = m.M
	r = ai
	goto d
p:
	s = 20198636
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
	Fn2144(m, i)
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
	Fn2144(m, i)
	a = m.M
	b = 0
	goto a
}
func Fn1217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if J == 20190240 {
		goto f
	}
	Fn4147(m, 16961155, 2949)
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
	Fn2144(m, g)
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
	T = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, T, 16924329)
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
	Fn2144(m, i)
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
	Fn2144(m, j)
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
	N = *(*int32)(unsafe.Add(a, _consts[15]))
	O = Fn4103(m, N, 16806929, e)
	a = m.M
	f = L
	goto b
h:
	U = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	V = Fn4230(m, l1, l1+16, U, 16970140, h+12, 0)
	a = m.M
	w = V
	goto i
}
func Fn1853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, ah, B, i, j, C, D, E, k, F, ai, G, l, n, d, aj int32
	var H, o, p, I, J, K, q, L, ak, N, r, s, t, O, u, v int32
	var P, Q, R, w, S, al, T, x, y, U, e, b, V, am, an, f int32
	var W, g, X, Y, ao, ap, z, Z, aa, ab, ac, ad, ae, A, af, aq int32
	var ag, ar, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 20193232 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if ah&536870912 != 0 {
		goto g
	}
	B = 20193232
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
		return 20199428
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if d == 20193232 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if aj&536870912 != 0 {
		goto b
	}
	H = 20193232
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
	return 20199428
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
	if t != 20193232 {
		goto u
	}
	U = 1
v:
	e = 0
	b = Fn1844(m, l0, U)
	a = m.M
	if b == e {
		h = e
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if V == 20190240 {
		goto w
	}
	if V != 20193232 {
		goto x
	}
w:
	am = Fn1825(m, b, l1, 1, 0)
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
	Fn2144(m, b)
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
	O = 20193232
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
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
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
	W = Fn2158(m, l1, 20292876, f+12)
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
	Fn2144(m, g)
	a = m.M
f:
	m.G0 = f + 16
	if W < 0 {
		goto z
	}
	if W != 0 {
		ao = Fn1825(m, b, l1, 1, 0)
		a = m.M
		z = ao
		goto j
	}
	ap = Fn1838(m, b, l1, 1)
	a = m.M
	z = ap
	goto j
}
func Fn1874(m *base.Module, l0 int32) int32 {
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
		B = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4116(m, B, 16881432)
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
	K = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, K, 16885478)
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
	Fn2144(m, d)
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
func Fn1924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = Fn4245(m, 16797906, l2, 1, 2)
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
		h = 20198636
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = P
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if Q != 20225472 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if q != -1 {
		I = q
		goto e
	}
i:
	r = Fn2165(m, e)
	a = m.M
	if r != -1 {
		I = r
		goto e
	}
	f = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	s = R + 88
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	S = *(*int32)(unsafe.Add(a, uint32(d+4)))
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	if S == t {
		goto j
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn2144(m, i)
	a = m.M
b:
	c = f
	goto a
e:
	J = Fn1781(m, l0, e, I, b+12)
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
	if j != 20193232 {
		goto m
	}
	E = 17036955
	F = t
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	X = Fn4103(m, F, E, b)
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
	Fn2144(m, d)
	a = m.M
	c = f
	goto a
m:
	x = 20193232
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
	D = 17036996
s:
	W = *(*int32)(unsafe.Add(a, _consts[15]))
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
	D = 17036955
	goto s
}
func Fn2108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if n == 20198044 {
		goto i
	}
	x = 20198044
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
	ah = *(*int32)(unsafe.Add(a, _consts[15]))
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	g = Fn3052(m, 16885718)
	a = m.M
	if g == ag {
		goto d
	}
	Fn4107(m, ai, ah, g)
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
	Fn2144(m, g)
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
	t = 20278152
	u = c + 12
	aj = m.G0
	d = aj - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if v == 20193232 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if ak&536870912 != 0 {
		goto e
	}
	al = Fn2627(m, v, 20193232)
	a = m.M
	if al != 0 {
		goto e
	}
	Fn4147(m, 16960634, 2568)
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
	Fn2144(m, b)
	a = m.M
b:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	W = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = X
	if X != 0 {
		goto c
	}
	ad = 20198636
s:
	Fn2144(m, ad)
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
	Y = Fn3114(m, b, c+8)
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
	Fn2144(m, b)
	a = m.M
	f = w
	goto a
e:
	am = *(*int32)(unsafe.Add(a, _consts[24]))
	if am != 20225472 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, _consts[25]))
	if F != -1 {
		P = F
		goto l
	}
y:
	G = Fn2165(m, t)
	a = m.M
	if G != -1 {
		P = G
		goto l
	}
	e = Fn4125(m)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	H = *(*int32)(unsafe.Add(a, _consts[15]))
	if an == H {
		goto z
	}
	Fn4105(m, e)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	l = -1
	goto k
l:
	ar = Fn1781(m, i, t, P, d+12)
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
	if I != 20193232 {
		goto B
	}
	K = 17036955
	L = H
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	aq = Fn4103(m, L, K, d)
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
	Fn2144(m, e)
	a = m.M
	goto g
B:
	ao = Fn2627(m, I, 20193232)
	a = m.M
	if ao != 0 {
		goto D
	}
	J = 17036996
E:
	ap = *(*int32)(unsafe.Add(a, _consts[15]))
	K = J
	L = ap
	goto C
D:
	J = 17036955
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
	if b != 20198636 {
		goto w
	}
	goto b
x:
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au <= l2 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, av, 16900691)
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
	aw = Fn12680(m, l1, Y)
	a = m.M
	goto m
	goto m
}
func Fn2448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, h, e, w, i, j, x, y, z, k, A, X, B, l, n, C int32
	var D, o, p, E, F, G, q, H, Y, I, r, s, d, J, Z, aa int32
	var K, L, N, O, ab, ac, f, P, Q, ad, g, t, b, R, S, ae int32
	var u, T, U, V, v, c int32
	W = m.G0
	h = W - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if e == 20213584 {
		goto b
	}
	if e == 20214160 {
		goto b
	}
	w = 20213584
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
	D = 20214160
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
	d = Fn2484(m, l0, l1)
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
	c = 20150632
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
	Fn2144(m, d)
	a = m.M
g:
	if Z == aa {
		goto w
	}
	N = 20150632
x:
	c = N
	goto a
w:
	N = 20150616
	goto x
p:
	f = 0
	P = 0
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if f <= Q {
		goto z
	}
	c = 20150616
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
	if b != 20214372 {
		goto D
	}
C:
	R = t + 1
	if R <= Q {
		g = g + 8
		t = R
		goto B
	}
	c = 20150616
	goto a
D:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 1
E:
	ae = *(*int32)(unsafe.Add(a, uint32(g+4)))
	u = Fn2442(m, l1, b, ae, h+12)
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
	Fn2144(m, b)
	a = m.M
h:
	if u != 0 {
		goto F
	}
	V = 20150632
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
func Fn2512(m *base.Module, l0 int32, l1 int32) int32 {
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
	if aE != 20225472 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if F != -1 {
		K = F
		goto h
	}
k:
	G = Fn2165(m, l1)
	a = m.M
	if G != -1 {
		K = G
		goto h
	}
	d = Fn4125(m)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d+4)))
	H = *(*int32)(unsafe.Add(a, _consts[15]))
	if aF == H {
		goto l
	}
	Fn4105(m, d)
	a = m.M
	b = -1
a:
	m.G0 = c + 16
	if -1 < b {
		f = b
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o == 20213584 {
		goto m
	}
	S = 20213584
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
	aJ = *(*int32)(unsafe.Add(a, _consts[15]))
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = *(*int32)(unsafe.Add(a, uint32(aK+88)))
	if Y == u {
		Z = u
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = aL
q:
	aM = Fn4118(m, Z, aJ)
	a = m.M
	if aM == 0 {
		D = u
		goto j
	}
	aa = 0
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn2144(m, h)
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
	aq = Fn2442(m, l0, l1, ap, g+12)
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
	D = 20198636
j:
	m.G0 = g + 16
	return D
c:
	D = 0
	goto j
h:
	L = 0
	N = Fn2442(m, l0, l1, K, c+12)
	a = m.M
	if L <= N {
		goto B
	}
	b = -1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	aG = Fn4103(m, H, 17037031, c)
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
	Fn2144(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(k))) = 20214372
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
	Fn2144(m, l)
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
	*(*int32)(unsafe.Add(a, uint32(A))) = 20214372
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
	Fn2144(m, B)
	a = m.M
	f = C
	goto b
A:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn2144(m, i)
	a = m.M
f:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[26]))
	e = Fn862(m, aQ, l1)
	a = m.M
	if e == aP {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Fn4107(m, aw, aR, e)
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
	Fn2144(m, e)
	a = m.M
g:
	goto c
	goto c
}
func Fn2543(m *base.Module, l0 int32) int32 {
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
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bf, 16908126)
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
	bo = Fn12685(m, az)
	a = m.M
	aA = bo
F:
	aB = b + 20
	bp = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = 0
	aD = Fn3124(m, b, az, aA, 1, aC, aC)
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
	bs = Fn2996(m, b, 1, o)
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
	by = Fn12685(m, U)
	a = m.M
	aH = b + 20
	bz = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = 0
	aJ = Fn3124(m, b, U, by, 1, aI, aI)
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
	bC = Fn2996(m, b, 1, p)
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
	bG = Fn3006(m, b, 16998968, 6)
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
	bN = Fn2996(m, b, 1, r)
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
	bT = Fn2996(m, b, 1, s)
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
	bY = Fn12685(m, ae)
	a = m.M
	aU = b + 20
	bZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = 0
	aW = Fn3124(m, b, ae, bY, 1, aV, aV)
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
	b2 = Fn2996(m, b, 1, t)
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
	b6 = Fn3006(m, b, 16998968, 6)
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
	cd = Fn2996(m, b, 1, v)
	a = m.M
	if 0 <= cd {
		goto ac
	}
	a3 = -1
ad:
	if a3 < 0 {
		goto a
	}
	ch = Fn3011(m, b)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	ci = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[27])))
	if ci != 0 {
		goto ae
	}
	cj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[27]))) = 1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[28]))) = b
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
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	R = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[28])))
	if R == bg {
		goto ai
	}
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[28]))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[27]))) = bi + -1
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
	bk = Fn2996(m, c, Q, 127)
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
	Fn2144(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	bl = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[27])))
	if bl != 0 {
		goto ak
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[27]))) = 1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[28]))) = c
	b = 0
	goto d
ai:
	av = Fn2362(m, 36)
	a = m.M
	if av != 0 {
		c = av
		goto aj
	}
	bj = Fn4137(m)
	a = m.M
	b = bj
	goto d
r:
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(bn)
	b = c
	goto d
ak:
	Fn2365(m, c)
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
	Fn2144(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	cn = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[27])))
	if cn != 0 {
		goto al
	}
	co = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[27]))) = 1
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[28]))) = b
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
	cl = *(*int32)(unsafe.Add(a, _consts[17]))
	cm = Fn4103(m, cl, 16848229, l)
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
	if bH == 20189268 {
		bI = Fn1684(m, b, E, 10, 0)
		a = m.M
		F = bI
		goto e
	}
	q = Fn2153(m, E)
	a = m.M
	if q == 0 {
		F = -1
		goto e
	}
	bJ = Fn3003(m, b, q)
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
	Fn2144(m, q)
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
	if b7 == 20189268 {
		b8 = Fn1684(m, b, G, 10, 0)
		a = m.M
		H = b8
		goto f
	}
	u = Fn2153(m, G)
	a = m.M
	if u == 0 {
		H = -1
		goto f
	}
	b9 = Fn3003(m, b, u)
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
	Fn2144(m, u)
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
	Fn2365(m, b)
	a = m.M
	goto af
s:
	goto am
al:
	Fn2365(m, b)
	a = m.M
	goto s
}
func Fn2693(m *base.Module, l0 int32) int32 {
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
	if q != 1169 {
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
					J = *(*int32)(unsafe.Add(a, _consts[15]))
					K = Fn4103(m, J, 16991835, e)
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
											Fn2144(m, f)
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
			if y == 1169 {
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
							Fn2144(m, i)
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
			Fn1907(m, l0)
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
func Fn2694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if o != 1170 {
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
	J = *(*int32)(unsafe.Add(a, _consts[15]))
	K = Fn4103(m, J, 16991835, f)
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
	if x == 1170 {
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
	z = Fn1904(m, l0, l1, l2)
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
func Fn2697(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, c, u, l, v, Z, aa, ab, w, n, x, y, ac, z, A int32
	var B, ad, h, i, ae, af, C, d, D, E, F, G, H, o, I, ag int32
	var J, ah, f, ai, aj, ak, K, p, L, N, al, O, P, Q, R, q int32
	var S, j, r, am, an, ao, T, U, ap, g, V, W, X, Y, s, t int32
	var e int32
	k = -1
	b = Fn1649(m, l1)
	a = m.M
	if b == 0 {
		e = k
		goto a
	}
	c = Fn3353(m, 20228184, l1, 0)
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
	Fn2144(m, t)
	a = m.M
	e = s
	goto a
g:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if Z&2 == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	ab = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	w = ab + -1
	n = aa + w*28
	x = n + 91548
	if 10 < uint32(w) {
		goto i
	}
	y = n + 97240
j:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29])))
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
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	if i == ad {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31]))) = af + -1
	Fn2197(m, i)
	a = m.M
	d = i
o:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[12]))
	F = *(*int32)(unsafe.Add(a, uint32(E+3836)))
	G = F + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	o = d + -8
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	I = d + -4
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H | ag&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = D
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20193444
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
	aj = *(*int32)(unsafe.Add(a, _consts[12]))
	ak = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	K = ak + -1
	p = aj + K*28
	L = p + 91548
	if 10 < uint32(K) {
		goto s
	}
	N = p + 97240
t:
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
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
	if r == 20193232 {
		goto x
	}
	an = Fn2627(m, r, 20193232)
	a = m.M
	if an == 0 {
		goto y
	}
x:
	ao = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, ao, 16792923)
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
	Fn2144(m, c)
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
	Fn2144(m, b)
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
	C = Fn4220(m, 20190240)
	a = m.M
	if C != 0 {
		d = C
		goto o
	}
	Fn1777(m, 20193444)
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
	ap = Fn1792(m, j, b, c)
	a = m.M
	g = ap
	goto d
y:
	Fn4147(m, 16960634, 2799)
	a = m.M
	g = -1
	goto d
}
func Fn3003(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn3043(m, Q, B, l1, d, b, d)
	a = m.M
	C = l0 + 20
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = S + b
	D = d
	goto c
b:
	A = -1
	O = Fn2996(m, l0, b, c)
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
func Fn3042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, h, l, n, o, i, d, e, f, g, c, r, s, t, u, b int32
	var v, w, p, q, x, y, j, z, A, B, C int32
	if l0 == 0 {
		return 20275416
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
	s = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, s, 16786371)
	a = m.M
	return r
d:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, C, 16786321)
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
		t = *(*int32)(unsafe.Add(a, _consts[6]))
		u = Fn1132(m, t)
		a = m.M
		return u
	}
	b = Fn2372(m, d+c*(l0+1))
	a = m.M
	if b == 0 {
		v = *(*int32)(unsafe.Add(a, _consts[6]))
		w = Fn1132(m, v)
		a = m.M
		return w
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20225472
	p = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < p {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = p + 1
e:
	Fn2197(m, b)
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
func Fn3225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	S = Fn3224(m, L, l1-a, l2, l3)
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
func Fn3346(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, c, b, k, e, n, I, o, J, p, l, q, r, K, L, s int32
	var N, f, t, O, P, i, u, v, w, x, y, Q, g, z, R, S int32
	var j, A, B, C, D, E, T, h, F, U, V, G, d int32
	H = m.G0
	c = H - 48
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 20198636 {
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
	e = Fn2628(m, b, 20280032)
	a = m.M
	if e != 0 {
		goto h
	}
	n = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn2144(m, b)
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
	Fn2994(m, F)
	a = m.M
	U = Fn3065(m, F, 16998537, c)
	a = m.M
	if -1 < U {
		goto j
	}
	Fn2998(m, h+12)
	a = m.M
	G = 0
k:
	m.G0 = h + 48
	d = G
	goto a
d:
	Fn2144(m, e)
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
	Fn2994(m, z)
	a = m.M
	R = Fn3065(m, z, 16999054, y)
	a = m.M
	if -1 < R {
		goto m
	}
	Fn2998(m, g+12)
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
	Fn2144(m, b)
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
	Fn2994(m, t)
	a = m.M
	O = Fn3065(m, t, 16998105, s)
	a = m.M
	if -1 < O {
		goto o
	}
	Fn2998(m, f+12)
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
	Fn2144(m, b)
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
	P = Fn3011(m, f+12)
	a = m.M
	i = P
	goto p
m:
	S = Fn3011(m, g+12)
	a = m.M
	j = S
	goto n
j:
	V = Fn3011(m, h+12)
	a = m.M
	G = V
	goto k
}
func Fn3350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, x, i, j, y, z, A, k, B, V, C, l, n, D, o int32
	var E, p, q, F, G, H, r, I, W, J, s, t, K, L, e, u int32
	var b, c, f, N, v, O, P, Q, w, R, S, T, U, d int32
	g = 20199428
	if uint32(l2+-4) < 4294967294 {
		d = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h == 20228184 {
		goto c
	}
	x = 20228184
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
	if D == 20228640 {
		goto c
	}
	if D != 20228852 {
		d = g
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o == 20228184 {
		goto d
	}
	E = 20228184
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
	if K == 20228640 {
		goto d
	}
	if K != 20228852 {
		d = g
		goto a
	}
d:
	L = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 20198636 {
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
	if c == 20198636 {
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
	Q = 20150632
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
	w = Fn2159(m, b, c, l2)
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
	Fn2144(m, b)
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
	Fn2144(m, c)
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
	Fn2144(m, b)
	a = m.M
	goto b
u:
	Q = 20150616
	goto v
}
func Fn3660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = 20309452
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	P = m.G0
	i = P - 16
	m.G0 = i
	Q = *(*int32)(unsafe.Add(a, _consts[33]))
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
	U = *(*int32)(unsafe.Add(a, _consts[34]))
	V = Fn4235(m, 20309468, U, l2, 0, 16874838, 20231128, i+12)
	a = m.M
	r = V
i:
	m.G0 = i + 16
	s = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, _consts[35])) = t
	if t != 0 {
		goto d
	}
	Fn2144(m, O)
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
	Fn4147(m, 16960884, 96)
	a = m.M
	n = -1
k:
	if 1 < n {
		goto l
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, aa, 17005411)
	a = m.M
	c = Z
a:
	m.G0 = f + 16
	return c
c:
	Fn4147(m, 16961155, 1435)
	a = m.M
	r = 0
	goto i
l:
	d = n + -1
	if d != 0 {
		goto m
	}
	b = 20309452
b:
	if b == 0 {
		c = e
		goto a
	}
	l = 16
	E = d
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l1+l+4)))
	F = Fn571(m, ah)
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
	Fn2144(m, b)
	a = m.M
	c = e
	goto a
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	n = Y
	goto k
m:
	if !(-1 < d) {
		Fn4147(m, 16960884, 40)
		a = m.M
		b = 0
		goto b
	}
	if 20 < uint32(d) {
		goto p
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[12]))
	j = ac + d<<3
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	if k == ab {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))) = ae + -1
	Fn2197(m, k)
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
	y = *(*int32)(unsafe.Add(a, _consts[12]))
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
	w = Fn4137(m)
	a = m.M
	if w != 0 {
		g = w
		goto r
	}
	goto f
e:
	v = Fn4222(m, 20216096, d)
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
	Fn2144(m, b)
	a = m.M
	c = 0
	goto a
}
func Fn3669(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = 20309452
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 20150616
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	Y = 16984741
	Z = 16
	aa = d + Z
	x = 0
	ao = m.G0
	b = ao - Z
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	l = Fn4648(m, Y, x)
	a = m.M
	if l < x {
		n = x
		goto b
	}
	if l != 0 {
		goto q
	}
	n = 20198636
b:
	m.G0 = b + 16
	z = n
	goto d
h:
	if !(-1 < f) {
		Fn4147(m, 16960884, 40)
		a = m.M
		e = 0
		goto a
	}
	if 20 < uint32(f) {
		goto r
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[12]))
	j = af + f<<3
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	if k == ae {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))) = ah + -1
	Fn2197(m, k)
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
	E = *(*int32)(unsafe.Add(a, _consts[12]))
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
	C = Fn4137(m)
	a = m.M
	if C != 0 {
		h = C
		goto t
	}
	goto g
f:
	B = Fn4222(m, 20216096, f)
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
	ab = 16985540
	y = 0
	as = m.G0
	c = as - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	o = Fn4648(m, ab, y)
	a = m.M
	if o < y {
		p = y
		goto c
	}
	if o != 0 {
		goto w
	}
	p = 20198636
c:
	m.G0 = c + 16
	z = p
	goto d
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	if l == 1 {
		aq = Fn4649(m, b+8, b+4)
		a = m.M
		n = aq
		goto b
	}
	ar = Fn4650(m, b+8, b+4, 0, l)
	a = m.M
	n = ar
	goto b
w:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	if o == 1 {
		au = Fn4649(m, c+8, c+4)
		a = m.M
		p = au
		goto c
	}
	av = Fn4650(m, c+8, c+4, 0, o)
	a = m.M
	p = av
	goto c
}
func Fn3891(m *base.Module, l0 int32) int32 {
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
		bV = *(*int64)(unsafe.Add(a, _consts[36]))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
		bW = *(*int64)(unsafe.Add(a, _consts[37]))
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
		bb = Fn3828(m, f, ba+1)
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
			s = Fn3916(m, bi, 20198636, 1)
			a = m.M
			if s != 0 {
				bj = *(*int32)(unsafe.Add(a, uint32(l0+48)))
				bk = *(*int32)(unsafe.Add(a, uint32(bj+728)))
				bl = Fn3914(m, bk, s)
				a = m.M
				at = *(*int32)(unsafe.Add(a, uint32(s)))
				if 1073741823 < at {
				} else {
					au = at + -1
					*(*int32)(unsafe.Add(a, uint32(s))) = au
					if au != 0 {
					} else {
						Fn2144(m, s)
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
				b5 = *(*int64)(unsafe.Add(a, _consts[36]))
				*(*int64)(unsafe.Add(a, uint32(b)+56)) = b5
				b6 = *(*int64)(unsafe.Add(a, _consts[37]))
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
				bq = Fn3828(m, h, bp+1)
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
					ca = *(*int64)(unsafe.Add(a, _consts[36]))
					*(*int64)(unsafe.Add(a, uint32(b)+40)) = ca
					cb = *(*int64)(unsafe.Add(a, _consts[37]))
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
					bw = Fn3828(m, i, bv+1)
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
						bB = Fn3828(m, d, p)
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
							cf = *(*int64)(unsafe.Add(a, _consts[36]))
							*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
							cg = *(*int64)(unsafe.Add(a, _consts[37]))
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
							bI = Fn3828(m, j, bH+1)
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
								ck = *(*int64)(unsafe.Add(a, _consts[36]))
								*(*int64)(unsafe.Add(a, uint32(b)+8)) = ck
								cl = *(*int64)(unsafe.Add(a, _consts[37]))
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
								bO = Fn3828(m, k, bN+aT)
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
func Fn3937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	if j == B {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20]))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21]))) = ao + -1
	Fn2197(m, j)
	a = m.M
	d = j
l:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	D = *(*int32)(unsafe.Add(a, _consts[12]))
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
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	if l == N {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20]))) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21]))) = at + -1
	Fn2197(m, l)
	a = m.M
	e = l
o:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	P = *(*int32)(unsafe.Add(a, _consts[12]))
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
	C = Fn4220(m, 20187664)
	a = m.M
	if C == 0 {
		goto q
	}
	d = C
	goto l
c:
	b = Fn1649(m, l1)
	a = m.M
	if b != 0 {
		goto r
	}
	return -1
s:
	s = N
	goto p
n:
	O = Fn4220(m, 20187664)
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
	Fn2144(m, b)
	a = m.M
	return -1
d:
	Fn4147(m, 16960581, 569)
	a = m.M
	u = -1
	goto e
u:
	aC = Fn1566(m, f, b)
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
	Fn2144(m, b)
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
	g = Fn1648(m, aF)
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
	Fn2144(m, c)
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
	ae = Fn1648(m, ad)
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
	Fn4147(m, 16960581, 569)
	a = m.M
	x = -1
	goto i
A:
	aM = Fn1566(m, h, c)
	a = m.M
	x = aM
	goto i
B:
	al = ak
	goto C
}
func Fn3958(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = Fn3863(m, l0, 20275124, h, l1, 1, h, h)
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
	ap = *(*int32)(unsafe.Add(a, _consts[17]))
	aq = Fn4103(m, ap, 16926612, b)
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
	as = Fn3830(m, l0, ar)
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
	ag = Fn3946(m, l0)
	a = m.M
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+61))))
	if ah&4 == 0 {
		goto q
	}
	ai = Fn3941(m, l0)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aE
	A = -1
	B = 0
	aj = Fn4542(m, ai, 46, B, d+32)
	a = m.M
	if aj == A {
		q = A
		goto d
	}
	ak = Fn3952(m, l0)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	C = Fn3914(m, al, 20277648)
	a = m.M
	if C == -1 {
		D = B
		goto r
	}
	am = Fn3941(m, l0)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aG
	an = Fn4542(m, am, 115, C, d+16)
	a = m.M
	D = base.B2i32(an != -1)
r:
	E = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, _consts[38])) = F
	if F != 0 {
		goto e
	}
	Fn2144(m, 20277648)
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
	ao = Fn3857(m, l0, d, k, 1)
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
	R = Fn3946(m, l0)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+61))))
	if S&4 == t {
		goto t
	}
	T = Fn3941(m, l0)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aw
	u = -1
	v = 0
	U = Fn4542(m, T, 46, v, c+32)
	a = m.M
	if U == u {
		p = u
		goto g
	}
	V = Fn3952(m, l0)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	w = Fn3914(m, W, 20277648)
	a = m.M
	if w == -1 {
		x = v
		goto u
	}
	X = Fn3941(m, l0)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ay
	Y = Fn4542(m, X, 115, w, c+16)
	a = m.M
	x = base.B2i32(Y != -1)
u:
	y = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < y {
		goto h
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, _consts[38])) = z
	if z != 0 {
		goto h
	}
	Fn2144(m, 20277648)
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
	Z = Fn3857(m, l0, c, i, t)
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
func Fn4178(m *base.Module, l0 int32) int32 {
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
func Fn4267(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aK = Fn12505(m, d, 0)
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
	aM = Fn12502(m, p, 1)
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
	Fn12491(m, w, 1, s^128)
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
	aV = Fn12505(m, c, 0)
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
	aY = Fn12501(m, b+88, c, 0)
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
	Fn12491(m, D, 1, z^128)
	a = m.M
	E = ar
h:
	as = E
P:
	if as == 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[39]))
	a4 = Fn12625(m, a3)
	a = m.M
	Fn4723(m, a4, 1, 16893462, 16953006, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bv = *(*int32)(unsafe.Add(a, _consts[39]))
	bw = Fn12625(m, bv)
	a = m.M
	Fn4723(m, bw, 1, 16892573, 16953150, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bt = *(*int32)(unsafe.Add(a, _consts[39]))
	bu = Fn12625(m, bt)
	a = m.M
	Fn4723(m, bu, 1, 16892573, 16953426, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	br = *(*int32)(unsafe.Add(a, _consts[39]))
	bs = Fn12625(m, br)
	a = m.M
	Fn4723(m, bs, 1, 16892573, 16953118, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bp = *(*int32)(unsafe.Add(a, _consts[39]))
	bq = Fn12625(m, bp)
	a = m.M
	Fn4723(m, bq, 1, 16893462, 16953253, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bn = *(*int32)(unsafe.Add(a, _consts[39]))
	bo = Fn12625(m, bn)
	a = m.M
	Fn4723(m, bo, 1, 16893462, 16952967, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bl = *(*int32)(unsafe.Add(a, _consts[39]))
	bm = Fn12625(m, bl)
	a = m.M
	Fn4723(m, bm, 1, 16892573, 16953150, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bj = *(*int32)(unsafe.Add(a, _consts[39]))
	bk = Fn12625(m, bj)
	a = m.M
	Fn4723(m, bk, 1, 16892573, 16953426, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bh = *(*int32)(unsafe.Add(a, _consts[39]))
	bi = Fn12625(m, bh)
	a = m.M
	Fn4723(m, bi, 1, 16892573, 16953118, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bf = *(*int32)(unsafe.Add(a, _consts[39]))
	bg = Fn12625(m, bf)
	a = m.M
	Fn4723(m, bg, 1, 16893462, 16953909, -1)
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
	a6 = Fn12505(m, e, 0)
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
	a8 = Fn12502(m, G, 1)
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
	Fn12491(m, O, 1, J^128)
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
	Fn12491(m, q, 1, W)
	a = m.M
	r = W
	goto b
ag:
	V = f + 1
	goto ah
w:
	aP = *(*int32)(unsafe.Add(a, _consts[40]))
	if aP == 20541328 {
		goto ai
	}
	aQ = Fn12480(m, 20541328)
	a = m.M
ai:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, _consts[41]))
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
	*(*int32)(unsafe.Add(a, _consts[42])) = b + aS
ak:
	aa = Y << 1 & (k << 29) >> 31 & 2147483647
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(ab))) = t
	ac = 20541328
	if t == 20541400 {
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
	a0 = *(*int32)(unsafe.Add(a, _consts[40]))
	if a0 == 20541328 {
		goto al
	}
	a1 = Fn12480(m, 20541328)
	a = m.M
al:
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, _consts[41]))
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
	*(*int32)(unsafe.Add(a, _consts[42])) = b + 152
an:
	an = al << 1 & (l << 29) >> 31 & 2147483647
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ao))) = A
	ap = 20541328
	if A == 20541400 {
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
	Fn12491(m, H, 1, ay)
	a = m.M
	I = ay
	goto i
ap:
	ax = i + 1
	goto aq
Z:
	bb = *(*int32)(unsafe.Add(a, _consts[40]))
	if bb == 20541328 {
		goto ar
	}
	bc = Fn12480(m, 20541328)
	a = m.M
ar:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bd = *(*int32)(unsafe.Add(a, _consts[41]))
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
	*(*int32)(unsafe.Add(a, _consts[42])) = b + be
at:
	aC = aA << 1 & (n << 29) >> 31 & 2147483647
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(aD))) = K
	aE = 20541328
	if K == 20541400 {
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
func Fn4342(m *base.Module, l0 int32) {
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
func Fn4414(m *base.Module, l0 int32, l1 int32) {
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
	p = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[43])))
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(ah+3856)))
	q = 0
	ai = m.G0
	i = ai - 16
	m.G0 = i
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	if x == q {
		goto l
	}
	e = Fn2166(m, x, 16810104)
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
	Fn2144(m, d)
	a = m.M
f:
	D = 16837738
	at = 0
	au = m.G0
	g = au - 16
	m.G0 = g
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+8)))
	E = *(*int32)(unsafe.Add(a, uint32(aw+3840)))
	if E != 0 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, ax, 16922840)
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
		aD = *(*int32)(unsafe.Add(a, _consts[39]))
		Fn5016(m, 20299796, aD, 17055081, F)
		a = m.M
		m.G0 = r + G
	}
	s = 0
	f = Fn3052(m, 16789115)
	a = m.M
	if f == s {
		c = s
		goto b
	}
	j = Fn3052(m, 16865259)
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
	Fn2144(m, o)
	a = m.M
d:
	if p == 0 {
		goto h
	}
	aa = 17054733
s:
	ab = 0
	aI = m.G0
	ac = 16
	v = aI - ac
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ab
	aJ = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn5016(m, 20299796, aJ, aa, ab)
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
	Fn2144(m, b)
	a = m.M
i:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	return
n:
	Fn4836(m, l1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952705
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16894629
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
	al = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, l, al, 16920368)
	a = m.M
	d = ak
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	am = Fn2184(m, e)
	a = m.M
	if am != 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[15]))
	ar = Fn4108(m, l, aq, 16927714, i)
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
	Fn2144(m, e)
	a = m.M
	d = n
	goto a
u:
	as = Fn868(m, l, e, 17063712, q)
	a = m.M
	n = as
	goto v
w:
	if p == 0 {
		goto h
	}
	aa = 17055110
	goto s
c:
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4836(m, aH, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952581
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16894629
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
o:
	ay = Fn1869(m, E, D, g+12)
	a = m.M
	if ay != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	az = *(*int32)(unsafe.Add(a, _consts[22]))
	aA = Fn4103(m, az, 16857043, g)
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
	Fn4147(m, 16960581, 534)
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
	Fn2144(m, c)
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
	Fn2144(m, b)
	a = m.M
	goto c
g:
	Fn2144(m, f)
	a = m.M
	c = Q
	goto b
q:
	k = Fn4396(m, f)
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
	Fn2144(m, j)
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
	u = Fn2167(m, k, j)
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
	Fn2144(m, k)
	a = m.M
	h = u
	goto e
y:
	aG = Fn1565(m, b, 0, c)
	a = m.M
	V = aG
	goto z
}
func Fn4582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = m.G0
	k = ab - j
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	ac = Fn5018(m, aa, 16936596, i, i)
	a = m.M
	m.G0 = k + j
	if ac < 0 {
		f = o
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[44]))))
	if ad == 4 {
		goto d
	}
	p = 0
	ae = Fn4604(m, g+114053, 1894, p)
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
	ag = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[45]))) = base.B2i32(l1 != l) - base.B2i32(af != l) + ag
	*(*int32)(unsafe.Add(a, uint32(r))) = l2
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	if ah != 0 {
		goto e
	}
	u = l
f:
	v = Fn4511(m, 7, u)
	a = m.M
	if v != 0 {
		d = v
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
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
	Fn2144(m, h)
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
	aC = Fn4512(m, z, 7, W)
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
func Fn4642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	v = Fn4244(m, l1, l2, i, l3, 20238700, u, u, i, i, b+20)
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
	F = Fn2163(m, ai)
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
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	if j == x {
		goto k
	}
	d = Fn2167(m, j, 20297392)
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
	ax = *(*int32)(unsafe.Add(a, _consts[15]))
	ay = Fn4103(m, ax, 16855140, b)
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
	Fn2144(m, c)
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
	am = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, n, am, 16920368)
	a = m.M
	c = al
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = H
	an = Fn2184(m, d)
	a = m.M
	if an != 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[15]))
	as = Fn4108(m, n, ar, 16927714, k)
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
	Fn2144(m, d)
	a = m.M
	c = o
	goto b
o:
	at = Fn868(m, n, d, 16898522, H)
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
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[20])))
	if r == N {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[20]))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[21]))) = aA + -1
	Fn2197(m, r)
	a = m.M
	e = r
r:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	P = *(*int32)(unsafe.Add(a, _consts[12]))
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
	aE = Fn4117(m)
	a = m.M
	if aE == 0 {
		goto t
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[39]))
	aH = Fn12646(m, 17053893, 41, 1, aG)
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
	Fn2144(m, B)
	a = m.M
h:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ab == 0 {
		g = f
		goto d
	}
	Fn2365(m, ab)
	a = m.M
	g = f
	goto d
u:
	z = N
	goto s
q:
	O = Fn4220(m, 20187664)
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
	aI = Fn5019(m, 16846559, 17051485, l)
	a = m.M
	if !(X <= aI) {
		f = X
		goto c
	}
e:
	Y = Fn4623(m, V)
	a = m.M
	if Y != 0 {
		f = Y
		goto c
	}
	aM = Fn4117(m)
	a = m.M
	if aM != 0 {
		f = 0
		goto c
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, aO, 16799496)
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
	aL = Fn5019(m, 16955022, s, s)
	a = m.M
	if aL < s {
		f = s
		goto c
	}
	goto e
	goto e
}
func Fn4715(m *base.Module, l0 int32) int32 {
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
	X = Fn12550(m, f, f)
	a = m.M
	j = Fn2367(m, X)
	a = m.M
	if j == f {
		V = f
		goto k
	}
	g = 16986634
	Fn12408(m)
	a = m.M
	v = Fn12678(m, g, 61)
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
	ad = Fn12550(m, z, 16999572)
	a = m.M
	if ad == z {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[46]))
	if A != 0 {
		C = A
		goto o
	}
	B = 20540192
	*(*int32)(unsafe.Add(a, _consts[46])) = B
	C = B
o:
	D = Fn12544(m, 14, C)
	a = m.M
	if D == 0 {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ae == 0 {
		goto d
	}
	q = 17302480
e:
	an = Fn12550(m, 6, 17063712)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, _consts[47])) = -1
	i = 16990529
	Q = Fn12678(m, i, 61)
	a = m.M
	if Q == i {
		goto p
	}
	b = Q - i
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))))
	if ao == 0 {
		goto q
	}
p:
	*(*int32)(unsafe.Add(a, _consts[5])) = 28
	s = -1
f:
	if s == 0 {
		goto r
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[39]))
	at = Fn12646(m, 17054971, 51, 1, as)
	a = m.M
	u = ar
g:
	Fn2361(m, j)
	a = m.M
	V = u
k:
	m.G0 = c + 16
	return V
b:
	P = 0
	am = Fn12550(m, P, j)
	a = m.M
	u = P
	goto g
l:
	h = 0
	k = v - g
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[49]))))
	if Y != 0 {
		d = h
		goto a
	}
	Z = 0
	l = *(*int32)(unsafe.Add(a, _consts[50]))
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
	aa = Fn12687(m, g, n, k)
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
	ag = Fn12550(m, E, 16999436)
	a = m.M
	if ag == E {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[46]))
	if F != 0 {
		H = F
		goto v
	}
	G = 20540192
	*(*int32)(unsafe.Add(a, _consts[46])) = G
	H = G
v:
	I = Fn12544(m, 14, H)
	a = m.M
	if I == 0 {
		goto i
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ah == 0 {
		goto i
	}
	q = 17302484
	goto e
d:
	af = Fn12550(m, 0, 17063712)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[47])) = -1
	goto c
h:
	J = 0
	aj = Fn12550(m, J, 16999574)
	a = m.M
	if aj == J {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[46]))
	if K != 0 {
		N = K
		goto w
	}
	L = 20540192
	*(*int32)(unsafe.Add(a, _consts[46])) = L
	N = L
w:
	O = Fn12544(m, 14, N)
	a = m.M
	if O == 0 {
		goto j
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ak == 0 {
		goto j
	}
	q = 17302488
	goto e
i:
	ai = Fn12550(m, 0, 17063712)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[47])) = -1
	goto h
j:
	al = Fn12550(m, 0, 17063712)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[47])) = -1
	goto b
r:
	if l0 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = r
		au = *(*int32)(unsafe.Add(a, _consts[39]))
		av = m.G0
		U = 16
		t = av - U
		m.G0 = t
		*(*int32)(unsafe.Add(a, uint32(t)+12)) = c
		aw = Fn12717(m, au, 17302496, c)
		a = m.M
		m.G0 = t + U
	}
	ax = Fn12550(m, 6, 17063712)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[47])) = -1
	u = 1
	goto g
q:
	R = Fn12685(m, r)
	a = m.M
	e = Fn12722(m, b+R+2)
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
	aq = Fn12454(m, e, b, e)
	a = m.M
	s = aq
	goto f
}
func Fn4865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4147(m, 16960771, 1591)
	a = m.M
	j = -1
f:
	m.G0 = f + 16
	if j != -1 {
		goto r
	}
	G = 0
	as = *(*int32)(unsafe.Add(a, _consts[6]))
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
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	K = *(*int32)(unsafe.Add(a, uint32(av+88)))
	if K == J {
		L = J
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = aw
t:
	ax = Fn4118(m, L, au)
	a = m.M
	if ax == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, ay, 16803474)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(l1))) = -1
	N = 0
	az = *(*int32)(unsafe.Add(a, _consts[6]))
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
	aa = Fn1341(m, l0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = aa
	if base.F64_ne(aa, float64(-1)) != 0 {
		goto v
	}
	Q = 0
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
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
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aD, 17027819)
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
	A = Fn507(m, l0)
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
	Fn2144(m, e)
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
	ar = Fn1664(m, e, f+C, C, s, s, s)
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
	Fn4116(m, aE, 16803474)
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
func Fn5061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	R = Fn4245(m, 16921125, l2, q, 1)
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
	U = Fn1653(m, S, k+12)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if V == 0 {
		l = U
		goto k
	}
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, W, 16791302)
	a = m.M
	l = -1
k:
	m.G0 = k + 16
	if l != -1 {
		goto l
	}
	v = 0
	X = *(*int32)(unsafe.Add(a, _consts[6]))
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
	i = Fn4125(m)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	j = Fn1401(m, ae&-2)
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
	Fn2144(m, i)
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
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn3052(m, 16899453)
	a = m.M
	if g == E {
		goto d
	}
	Fn4107(m, s, ad, g)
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
	Fn2144(m, g)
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
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = *(*int32)(unsafe.Add(a, uint32(D+56)))
	o = ac
	p = D
	goto e
l:
	e = *(*int32)(unsafe.Add(a, _consts[6]))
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
	ag = Fn5018(m, H, 16921121, 17037674, f)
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
	Fn4105(m, i)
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
	Fn2144(m, b)
	a = m.M
	c = u
	goto a
}
func Fn5372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	A = Fn4244(m, l1, l2, e, l3, 20434760, z, z, e, e, d+12)
	a = m.M
	if A == e {
		x = e
		goto c
	}
	B = A
h:
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	R = 0
	az = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aA
	S = m.G0
	b = S - 64
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if C != 0 {
		goto i
	}
	h = 16992139
j:
	T = Fn559(m, f)
	a = m.M
	if T == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	y = Fn1673(m, f, b+60)
	a = m.M
	if y != -1 {
		goto l
	}
	U = Fn4117(m)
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
	Y = Fn4103(m, X, 16981156, b+16)
	a = m.M
	i = W
a:
	m.G0 = b + 64
	if i == 0 {
		x = R
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(d)+24))
	ag = *(*int32)(unsafe.Add(a, _consts[53]))
	ah = Fn4595(m, ag, -1, 0)
	a = m.M
	ai = 0
	D = *(*int32)(unsafe.Add(a, _consts[54]))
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
	s = *(*int32)(unsafe.Add(a, _consts[53]))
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
	Fn4611(m, s)
	a = m.M
r:
	v = -14
	w = 20150632
f:
	ay = Fn5359(m, v, l0, P)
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
	ae = *(*int32)(unsafe.Add(a, _consts[15]))
	af = Fn4103(m, ae, 16855829, b)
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
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = Fn4103(m, Z, 16980872, b+48)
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
	t = *(*int32)(unsafe.Add(a, _consts[53]))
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
	Fn4611(m, t)
	a = m.M
x:
	H = c + 4
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	ap = Fn4595(m, ao, -1, 0)
	a = m.M
	I = 20150632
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
	Fn4611(m, u)
	a = m.M
B:
	at = 0
	g = *(*int32)(unsafe.Add(a, _consts[53]))
	if g == at {
		goto C
	}
	au = Fn4595(m, g, -1, 0)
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
	Fn4611(m, g)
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
	K = 20150616
H:
	o = 0
	p = K
	goto g
G:
	K = 20150632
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
func Fn5597(m *base.Module, l0 int32) {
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
	au = *(*int32)(unsafe.Add(a, _consts[12]))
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
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	E = -1
	ay = Fn5017(m, g, 16925528, f, f)
	a = m.M
	if ay < f {
		d = E
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+8)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[55]))))
	if az == 4 {
		goto h
	}
	F = 0
	aA = Fn4604(m, h+114052, 1888, F)
	a = m.M
	if aA < F {
		d = E
		goto a
	}
h:
	Fn4803(m, h)
	a = m.M
	G = g + 72
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	H = g + 80
	j = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(g+8)))
	J = 0
	aC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[56]))) = 0 - base.B2i32(aB != J) + aC
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	if aD != 0 {
		goto i
	}
	K = J
j:
	k = Fn4511(m, 6, K)
	a = m.M
	Fn4804(m, h)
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
	Fn2144(m, j)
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
		Fn4120(m, 16868144, t, t)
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
	Fn2144(m, l)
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
	aT = Fn5614(m, l0)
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
	e = Fn5617(m, aJ+44, c)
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
	Fn2365(m, b)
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
	aP = Fn5618(m, aO, 2367, v)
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
	Fn2365(m, w)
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
	Fn2365(m, y)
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
	Fn2144(m, o)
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
	Fn2144(m, p)
	a = m.M
e:
	return
}
func Fn5625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn507(m, i)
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
	h = 20252448
	c = b
	j = l1 + 4
	r = l2 + -1
m:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	d = Fn507(m, L)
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
	Fn2144(m, c)
	a = m.M
a:
	k = 0
e:
	return k
i:
	H = Fn1648(m, 0)
	a = m.M
	return H
j:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if E != 20189268 {
		i = g
		goto c
	}
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	F = *(*int32)(unsafe.Add(a, uint32(o+n)))
	if F != 20189268 {
		i = g
		goto c
	}
	G = Fn1704(m, g, o)
	a = m.M
	return G
l:
	l = Fn558(m, b)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C <= 1073741823 {
		goto o
	}
	return l
k:
	J = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if J == 20189268 {
		b = e
		goto d
	}
	K = Fn1647(m, e)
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
	Fn2144(m, e)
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
	Fn2144(m, d)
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
	w = Fn1704(m, c, d)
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
	Fn2144(m, c)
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
	Fn2144(m, d)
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
	Fn2144(m, b)
	a = m.M
	return l
}
func Fn6016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ax = Fn4245(m, 16900173, l2, 1, 2)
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
	if D == 20158236 {
		goto o
	}
	ay = Fn2627(m, D, 20158236)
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
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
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
	k = Fn974(m, o)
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
	Fn2144(m, k)
	a = m.M
f:
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = a5
	*(*float64)(unsafe.Add(a, uint32(f))) = a6
	goto c
s:
	az = Fn4117(m)
	a = m.M
	if az != 0 {
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(f))) = -4616189618054758400
		goto c
	}
	a7 = Fn1341(m, o)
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
	*(*int32)(unsafe.Add(a, _consts[5])) = J
	Fn6017(m, b+64, base.F64_reinterpret_i64(V), base.F64_reinterpret_i64(U))
	a = m.M
	if i == J {
		goto u
	}
	g = b + 96
	K = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if K == 20158236 {
		goto v
	}
	aD = Fn2627(m, K, 20158236)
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
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn6017(m, b+96, bb, bc)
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
	*(*int32)(unsafe.Add(a, _consts[5])) = 18
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = W
g:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
u:
	aH = 0
	R = *(*int32)(unsafe.Add(a, _consts[5]))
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
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = Fn4139(m, aJ, v, v)
	a = m.M
	j = v
	goto a
w:
	l = Fn974(m, i)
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
	Fn2144(m, l)
	a = m.M
h:
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = a8
	*(*float64)(unsafe.Add(a, uint32(g))) = a9
	goto d
I:
	aE = Fn4117(m)
	a = m.M
	if aE != 0 {
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(g))) = -4616189618054758400
		goto d
	}
	ba = Fn1341(m, i)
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
	Fn4116(m, aQ, 16862776)
	a = m.M
	j = aP
	goto a
E:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	aL = 0
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	w = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[57])))
	if w == aL {
		goto U
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[57]))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[58]))) = aN + -1
	n = w
n:
	Fn2197(m, n)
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
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aI, 16862517)
	a = m.M
	j = aH
	goto a
U:
	r = Fn2372(m, 24)
	a = m.M
	if r == 0 {
		aO = Fn4137(m)
		a = m.M
		T = aO
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 20158236
	S = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < S {
		n = r
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = S + 1
	n = r
	goto n
}
func Fn6050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = Fn743(m, int32(uint32(l2)>>1), G)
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
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[60]))))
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
	if aD == 20198044 {
		goto k
	}
	a0 = Fn2627(m, aD, 20198044)
	a = m.M
	if a0 != 0 {
		goto k
	}
	a1 = Fn4136(m)
	a = m.M
	U = 0
B:
	if U == 0 {
		goto l
	}
	aE = U
	aF = 16808077
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	Fn4116(m, a3, aF)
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
	Fn2144(m, D)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, _consts[12]))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[61])))
	if a4 != 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[61]))) = 1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[62]))) = b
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
	a8 = Fn744(m, b, aI-W)
	a = m.M
	X = a8
	goto f
j:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aA == 20198044 {
		goto o
	}
	aX = Fn2627(m, aA, 20198044)
	a = m.M
	if aX != 0 {
		goto o
	}
	aY = Fn4136(m)
	a = m.M
	T = 0
G:
	if T == 0 {
		goto l
	}
	aE = T
	aF = 16943973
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
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[60]))))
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
	Fn2365(m, b)
	a = m.M
	goto m
F:
	W = V + 16
	goto n
}
func Fn6264(m *base.Module, l0 int32) {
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
		U = *(*int32)(unsafe.Add(a, _consts[12]))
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
		Z = *(*int32)(unsafe.Add(a, _consts[63]))
		if Z == Y {
		} else {
			b = 20453936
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
							Fn2144(m, c)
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
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	w = l0 + 8
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
	} else {
		Fn8245(m, x)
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
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	C = l0 + 52
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
	} else {
		Fn2365(m, D)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(C))) = 0
	}
	E = l0 + 32
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
	} else {
		Fn2365(m, F)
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
		ah = *(*int32)(unsafe.Add(a, _consts[12]))
		L = ah + 3824
		ai = *(*int32)(unsafe.Add(a, uint32(L)))
		*(*int32)(unsafe.Add(a, uint32(L))) = ai + -1
	}
	aj = *(*int32)(unsafe.Add(a, _consts[12]))
	N = aj + 3752
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(N))) = O + -1
	}
	Fn2375(m, l0+(G<<17>>31-base.B2i32(G&24 != 0))<<3)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
	} else {
		Q = P + -1
		*(*int32)(unsafe.Add(a, uint32(f))) = Q
		if Q != 0 {
		} else {
			Fn2144(m, f)
			a = m.M
		}
	}
	return
}
func Fn6267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	B = Fn4244(m, l2, l3, i, l4, 20456616, 1, 2, i, i, b+8)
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
	D = Fn2163(m, ab)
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
	ae = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, ae, 16868518)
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
	G = 16917258
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[15]))
	ak = Fn4103(m, aj, G, j)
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
	I = Fn3114(m, n, b+60)
	a = m.M
	if I == o {
		h = o
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = Fn8249(m, ao, 16999566)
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
	Fn515(m, b+16)
	a = m.M
C:
	aF = Fn4117(m)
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
	aH = Fn8306(m, aG)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	aK = Fn8309(m, U)
	a = m.M
	aL = Fn8311(m, U)
	a = m.M
	V = 0
	Fn6270(m, H, aH, aK, aL, V)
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
	G = 16923433
	goto r
t:
	p = 0
	ar = Fn516(m, n, b+16, p)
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
	N = Fn8300(m, c, t)
	a = m.M
	if N == 0 {
		u = K
		goto h
	}
	base.MemoryCopy(m, N, k, t)
	ax = Fn8301(m, c, t, s)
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
	aw = Fn8299(m, c)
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
	S = Fn8300(m, d, e)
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
	aD = Fn8301(m, d, e, E)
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
	aC = Fn8299(m, d)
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
	aI = Fn6206(m, l0, W, Y)
	a = m.M
	if aI < z {
		A = z
		goto d
	}
m:
	aJ = Fn1648(m, y)
	a = m.M
	A = aJ
	goto d
}
func Fn6270(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) {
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
	aq = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[64])))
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
	Fn2994(m, J)
	a = m.M
	as = Fn3065(m, J, 16786889, e)
	a = m.M
	if -1 < as {
		goto n
	}
	Fn2998(m, f+12)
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
	d = Fn862(m, aE, h)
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
	Fn2144(m, h)
	a = m.M
h:
	if d == 0 {
		goto d
	}
	j = Fn1648(m, l1)
	a = m.M
	if j == 0 {
		goto a
	}
	aF = Fn2171(m, d, 20286924, j)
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
	Fn2144(m, j)
	a = m.M
i:
	if aF == -1 {
		goto a
	}
	if 1024 < uint64(l2) {
		goto q
	}
	b = base.I32_wrap_i64(l2)<<4 + 20252432
e:
	if b == 0 {
		goto a
	}
	aK = Fn2170(m, d, 16876008, b)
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
	Fn2144(m, b)
	a = m.M
j:
	if aK == -1 {
		goto a
	}
	if 1024 < uint64(l3) {
		goto r
	}
	c = base.I32_wrap_i64(l3)<<4 + 20252432
f:
	if c == 0 {
		goto a
	}
	aP = Fn2170(m, d, 16796873, c)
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
	Fn2144(m, c)
	a = m.M
k:
	if aP != -1 {
		aQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		aR = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4107(m, aR, aQ, d)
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
	Fn2144(m, d)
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
	aA = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, aA, 16907809)
	a = m.M
	r = az
g:
	h = r
	goto p
n:
	at = Fn3011(m, f+12)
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
		aB = Fn3050(m, l4, q, 1, W, W)
		a = m.M
		r = aB
		goto g
	}
	if q == 0 {
		r = 20275416
		goto g
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, aD, 16907861)
	a = m.M
	r = aC
	goto g
q:
	if 1073741823 < uint64(l2) {
		goto x
	}
	aG = 0
	s = *(*int32)(unsafe.Add(a, _consts[12]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	if t == aG {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13]))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14]))) = aI + -1
	Fn2197(m, t)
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
	B = Fn1646(m, ad)
	a = m.M
	if B != 0 {
		goto C
	}
	b = 0
	goto e
y:
	k = Fn2372(m, 16)
	a = m.M
	if k == 0 {
		aJ = Fn4137(m)
		a = m.M
		b = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20189268
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = ab + 1
D:
	Fn2197(m, k)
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
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[13])))
	if w == aL {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[13]))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14]))) = aN + -1
	Fn2197(m, w)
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
	D = Fn1646(m, ai)
	a = m.M
	if D != 0 {
		goto K
	}
	c = 0
	goto f
G:
	l = Fn2372(m, 16)
	a = m.M
	if l == 0 {
		aO = Fn4137(m)
		a = m.M
		c = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20189268
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = ag + 1
L:
	Fn2197(m, l)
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
func Fn6370(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4147(m, 16960581, 265)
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 16893572
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 16787465
	*(*int32)(unsafe.Add(a, uint32(b+20))) = x
	*(*int32)(unsafe.Add(a, uint32(b+y))) = 16961615
	ah = -2
	*(*int32)(unsafe.Add(a, uint32(b+36))) = aB & ah
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aA & ah
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16889874
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(b))) = 16905434
	ai = 16781225
	z = 0
	aC = m.G0
	d = aC - y
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	q = Fn4648(m, ai, z)
	a = m.M
	if q < z {
		r = z
		goto b
	}
	if q != 0 {
		goto m
	}
	r = 20198636
b:
	m.G0 = d + 16
	j = r
a:
	m.G0 = b + 48
	return j
i:
	B = 0
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	if l == B {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20]))) = al
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21]))) = am + -1
	Fn2197(m, l)
	a = m.M
	c = l
o:
	if h != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
q:
	H = *(*int32)(unsafe.Add(a, _consts[12]))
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
	C = Fn4220(m, 20187664)
	a = m.M
	if C == 0 {
		G = B
		goto f
	}
	c = C
	goto o
p:
	D = Fn2363(m, h, 4)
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
	Fn2144(m, c)
	a = m.M
g:
	an = Fn4137(m)
	a = m.M
	G = an
	goto f
d:
	au = 0
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	if p == au {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30]))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31]))) = aw + -1
	Fn2197(m, p)
	a = m.M
	f = p
s:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+3836)))
	ab = aa + 4
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	v = f + -8
	*(*int32)(unsafe.Add(a, uint32(ac))) = v
	ad = f + -4
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac | ax&3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = Y
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 20193444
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
	Fn2144(m, e)
	a = m.M
	j = g
	goto a
r:
	X = Fn4220(m, 20190240)
	a = m.M
	if X != 0 {
		f = X
		goto s
	}
	Fn1777(m, 20193444)
	a = m.M
	w = 0
	goto t
m:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aD
	if q == 1 {
		aE = Fn4649(m, d+8, d+4)
		a = m.M
		r = aE
		goto b
	}
	aF = Fn4650(m, d+8, d+4, 0, q)
	a = m.M
	r = aF
	goto b
}
func Fn6383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6407(m *base.Module, l0 int32, l1 int32) int32 {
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
		ah = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4116(m, ah, 17011224)
		a = m.M
		return ag
	}
	i = 0
	r = Fn3114(m, l1, i)
	a = m.M
	if r == 0 {
		c = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 20198044 {
		goto f
	}
	ai = Fn2627(m, E, 20198044)
	a = m.M
	if ai != 0 {
		goto f
	}
	aj = Fn4136(m)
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
	ar = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn4116(m, ar, 17016904)
	a = m.M
	c = aq
	goto a
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = ak
	goto l
o:
	x = 0
	d = Fn3052(m, 16960298)
	a = m.M
	if d == x {
		b = x
		goto b
	}
	j = Fn3052(m, 16960314)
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
	h = Fn2362(m, 8)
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
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, an, 16865333)
	a = m.M
	f = am
i:
	if f != 0 {
		goto t
	}
	Fn2365(m, h)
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
	Fn2144(m, d)
	a = m.M
	b = U
	goto b
p:
	k = Fn4396(m, d)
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
	Fn2144(m, j)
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
	z = Fn2167(m, k, j)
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
	Fn2144(m, k)
	a = m.M
	g = z
	goto e
d:
	Fn2144(m, b)
	a = m.M
	return D
t:
	C = Fn862(m, b, f)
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
	Fn2144(m, f)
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
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn1132(m, ao)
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
	e = Fn4220(m, 20155396)
	a = m.M
	if e == 0 {
		f = 0
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 3060
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 16960329
	*(*int32)(unsafe.Add(a, uint32(e+8))) = h
	f = e
	goto i
}
func Fn6412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aj = Fn2996(m, l4, 1, b)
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
	S = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[66])))
	if S == 0 {
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	A = aH ^ 128
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[67]))))
	if uint32(A) < uint32(T) {
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[68]))))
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
	aL = Fn2996(m, l4, 1, h)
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
	aD = Fn2996(m, l4, 1, o)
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
	ax = Fn2996(m, l4, 1, n)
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
	aq = Fn2996(m, l4, 1, l)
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
	W = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[69])))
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
	X = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[70]))))
	if uint32(F) < uint32(X) {
		p = E
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[71]))))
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
	aS = Fn2996(m, l4, 1, j)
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
func Fn6424(m *base.Module, l0 int32, l1 int32) int32 {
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
		ah = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4116(m, ah, 17011224)
		a = m.M
		return ag
	}
	i = 0
	r = Fn3114(m, l1, i)
	a = m.M
	if r == 0 {
		c = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 20198044 {
		goto f
	}
	ai = Fn2627(m, E, 20198044)
	a = m.M
	if ai != 0 {
		goto f
	}
	aj = Fn4136(m)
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
	ar = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn4116(m, ar, 17016904)
	a = m.M
	c = aq
	goto a
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = ak
	goto l
o:
	x = 0
	d = Fn3052(m, 16960298)
	a = m.M
	if d == x {
		b = x
		goto b
	}
	j = Fn3052(m, 16960314)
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
	h = Fn2362(m, 8)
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
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, an, 16865333)
	a = m.M
	f = am
i:
	if f != 0 {
		goto t
	}
	Fn2365(m, h)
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
	Fn2144(m, d)
	a = m.M
	b = U
	goto b
p:
	k = Fn4396(m, d)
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
	Fn2144(m, j)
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
	z = Fn2167(m, k, j)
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
	Fn2144(m, k)
	a = m.M
	g = z
	goto e
d:
	Fn2144(m, b)
	a = m.M
	return D
t:
	C = Fn862(m, b, f)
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
	Fn2144(m, f)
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
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn1132(m, ao)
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
	e = Fn4220(m, 20155396)
	a = m.M
	if e == 0 {
		f = 0
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 3076
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 16960329
	*(*int32)(unsafe.Add(a, uint32(e+8))) = h
	f = e
	goto i
}
func Fn6432(m *base.Module, l0 int32, l1 int32) int32 {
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
		ah = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4116(m, ah, 17011224)
		a = m.M
		return ag
	}
	i = 0
	r = Fn3114(m, l1, i)
	a = m.M
	if r == 0 {
		c = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 20198044 {
		goto f
	}
	ai = Fn2627(m, E, 20198044)
	a = m.M
	if ai != 0 {
		goto f
	}
	aj = Fn4136(m)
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
	ar = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn4116(m, ar, 17016904)
	a = m.M
	c = aq
	goto a
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = ak
	goto l
o:
	x = 0
	d = Fn3052(m, 16960298)
	a = m.M
	if d == x {
		b = x
		goto b
	}
	j = Fn3052(m, 16960314)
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
	h = Fn2362(m, 8)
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
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, an, 16865333)
	a = m.M
	f = am
i:
	if f != 0 {
		goto t
	}
	Fn2365(m, h)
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
	Fn2144(m, d)
	a = m.M
	b = U
	goto b
p:
	k = Fn4396(m, d)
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
	Fn2144(m, j)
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
	z = Fn2167(m, k, j)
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
	Fn2144(m, k)
	a = m.M
	g = z
	goto e
d:
	Fn2144(m, b)
	a = m.M
	return D
t:
	C = Fn862(m, b, f)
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
	Fn2144(m, f)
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
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn1132(m, ao)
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
	e = Fn4220(m, 20155396)
	a = m.M
	if e == 0 {
		f = 0
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 3083
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 16960329
	*(*int32)(unsafe.Add(a, uint32(e+8))) = h
	f = e
	goto i
}
func Fn6475(m *base.Module, l0 int32, l1 int32) int32 {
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
		ah = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4116(m, ah, 17011224)
		a = m.M
		return ag
	}
	i = 0
	r = Fn3114(m, l1, i)
	a = m.M
	if r == 0 {
		c = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 20198044 {
		goto f
	}
	ai = Fn2627(m, E, 20198044)
	a = m.M
	if ai != 0 {
		goto f
	}
	aj = Fn4136(m)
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
	ar = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn4116(m, ar, 17016904)
	a = m.M
	c = aq
	goto a
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = ak
	goto l
o:
	x = 0
	d = Fn3052(m, 16960298)
	a = m.M
	if d == x {
		b = x
		goto b
	}
	j = Fn3052(m, 16960314)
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
	h = Fn2362(m, 8)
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
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, an, 16865333)
	a = m.M
	f = am
i:
	if f != 0 {
		goto t
	}
	Fn2365(m, h)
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
	Fn2144(m, d)
	a = m.M
	b = U
	goto b
p:
	k = Fn4396(m, d)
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
	Fn2144(m, j)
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
	z = Fn2167(m, k, j)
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
	Fn2144(m, k)
	a = m.M
	g = z
	goto e
d:
	Fn2144(m, b)
	a = m.M
	return D
t:
	C = Fn862(m, b, f)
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
	Fn2144(m, f)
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
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn1132(m, ao)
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
	e = Fn4220(m, 20155396)
	a = m.M
	if e == 0 {
		f = 0
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 3123
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 16960329
	*(*int32)(unsafe.Add(a, uint32(e+8))) = h
	f = e
	goto i
}
func Fn6479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	if q == 0 {
		goto c
	}
	i = b & 255
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[73]))))
	if uint32(i) < uint32(r) {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[74]))))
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
func Fn6491(m *base.Module, l0 int32, l1 int32) int32 {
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
		ah = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4116(m, ah, 17011224)
		a = m.M
		return ag
	}
	i = 0
	r = Fn3114(m, l1, i)
	a = m.M
	if r == 0 {
		c = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 20198044 {
		goto f
	}
	ai = Fn2627(m, E, 20198044)
	a = m.M
	if ai != 0 {
		goto f
	}
	aj = Fn4136(m)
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
	ar = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn4116(m, ar, 17016904)
	a = m.M
	c = aq
	goto a
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = ak
	goto l
o:
	x = 0
	d = Fn3052(m, 16960298)
	a = m.M
	if d == x {
		b = x
		goto b
	}
	j = Fn3052(m, 16960314)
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
	h = Fn2362(m, 8)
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
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, an, 16865333)
	a = m.M
	f = am
i:
	if f != 0 {
		goto t
	}
	Fn2365(m, h)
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
	Fn2144(m, d)
	a = m.M
	b = U
	goto b
p:
	k = Fn4396(m, d)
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
	Fn2144(m, j)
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
	z = Fn2167(m, k, j)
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
	Fn2144(m, k)
	a = m.M
	g = z
	goto e
d:
	Fn2144(m, b)
	a = m.M
	return D
t:
	C = Fn862(m, b, f)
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
	Fn2144(m, f)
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
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn1132(m, ao)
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
	e = Fn4220(m, 20155396)
	a = m.M
	if e == 0 {
		f = 0
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 3137
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 16960329
	*(*int32)(unsafe.Add(a, uint32(e+8))) = h
	f = e
	goto i
}
func Fn6502(m *base.Module, l0 int32, l1 int32) int32 {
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
		ah = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4116(m, ah, 17011224)
		a = m.M
		return ag
	}
	i = 0
	r = Fn3114(m, l1, i)
	a = m.M
	if r == 0 {
		c = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 20198044 {
		goto f
	}
	ai = Fn2627(m, E, 20198044)
	a = m.M
	if ai != 0 {
		goto f
	}
	aj = Fn4136(m)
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
	ar = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn4116(m, ar, 17016904)
	a = m.M
	c = aq
	goto a
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = ak
	goto l
o:
	x = 0
	d = Fn3052(m, 16960298)
	a = m.M
	if d == x {
		b = x
		goto b
	}
	j = Fn3052(m, 16960314)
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
	h = Fn2362(m, 8)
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
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, an, 16865333)
	a = m.M
	f = am
i:
	if f != 0 {
		goto t
	}
	Fn2365(m, h)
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
	Fn2144(m, d)
	a = m.M
	b = U
	goto b
p:
	k = Fn4396(m, d)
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
	Fn2144(m, j)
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
	z = Fn2167(m, k, j)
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
	Fn2144(m, k)
	a = m.M
	g = z
	goto e
d:
	Fn2144(m, b)
	a = m.M
	return D
t:
	C = Fn862(m, b, f)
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
	Fn2144(m, f)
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
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn1132(m, ao)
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
	e = Fn4220(m, 20155396)
	a = m.M
	if e == 0 {
		f = 0
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 3147
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 16960329
	*(*int32)(unsafe.Add(a, uint32(e+8))) = h
	f = e
	goto i
}
func Fn6571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	B = Fn4245(m, 16796268, l2, 1, 2)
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
	F = *(*int32)(unsafe.Add(a, _consts[15]))
	if b != 20198636 {
		goto g
	}
	l = 16920033
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16867139
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(d))) = 16796268
	I = Fn4103(m, F, 16847981, d)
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
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	L = Fn4103(m, K, 16941695, h)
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
	V = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[75]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<8|c&127<<1)+uint32(_consts[76]))))
	s = W
q:
	t = 4
	u = s << (uint(t) % 32)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[77]))))
	if X&t == 0 {
		j = -1
		goto r
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[78]))))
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
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, af, 16796208)
	a = m.M
	e = ae
	goto a
d:
	ad = Fn1648(m, z)
	a = m.M
	e = ad
	goto a
p:
	if 1114111 < uint32(c) {
		w = 0
		goto y
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[75]))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<8|c&127<<1)+uint32(_consts[76]))))
	w = aa
y:
	x = 4
	y = w << (uint(x) % 32)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[77]))))
	if ab&x == 0 {
		k = -1
		goto z
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[78]))))
	k = ac
z:
	if k < 0 {
		goto e
	}
	z = k
	goto d
}
func Fn6575(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = *(*int32)(unsafe.Add(a, _consts[15]))
	if l1 != 20198636 {
		goto g
	}
	s = 16920033
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16867139
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16903983
	P = Fn4103(m, L, 16847981, b)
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
	R = *(*int32)(unsafe.Add(a, _consts[15]))
	S = Fn4103(m, R, 16941301, e)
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
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[79]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<8|c&127<<1)+uint32(_consts[80]))))
	y = c
	z = ab
p:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(z*9)+uint32(_consts[81]))))
	if l0 == 0 {
		g = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 20198044 {
		g = f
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
	ag = Fn1648(m, g)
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
func Fn6613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = Fn4245(m, 16783792, l2, n, n)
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
	o = Fn1322(m, I)
	a = m.M
	if o < d {
		c = d
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = 0
	q = Fn1665(m, J, g+14, 2, 31)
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
	Fn4116(m, L, 16789440)
	a = m.M
	h = K
d:
	if h == 0 {
		c = d
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	b = Fn1648(m, o)
	a = m.M
	if b == 0 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if i == 20193232 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if O&536870912 != 0 {
		goto b
	}
	P = Fn2627(m, i, 20193232)
	a = m.M
	if P != 0 {
		goto b
	}
	Fn4147(m, 16960634, 5251)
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
	Fn2144(m, b)
	a = m.M
	c = d
	goto a
i:
	if j != 0 {
		goto j
	}
	f = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = 44
	R = *(*int32)(unsafe.Add(a, _consts[82]))
	S = Fn4139(m, R, f, f)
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
	Fn2144(m, b)
	a = m.M
	c = f
	goto a
b:
	Q = Fn1831(m, r, b)
	a = m.M
	j = Q
	goto h
j:
	e = Fn1648(m, N)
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
	Fn2144(m, b)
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
	if k == 20193232 {
		goto m
	}
	U = Fn2627(m, k, 20193232)
	a = m.M
	if U == 0 {
		goto n
	}
m:
	V = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, V, 16792923)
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
	Fn2144(m, b)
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
	Fn2144(m, e)
	a = m.M
g:
	F = 0
	if l < F {
		c = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
	c = 20198636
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
	W = Fn1792(m, y, b, e)
	a = m.M
	l = W
	goto e
n:
	Fn4147(m, 16960634, 2799)
	a = m.M
	l = -1
	goto e
}
func Fn6752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn4244(m, l1, l2, d, l3, 20466816, d, 1, d, d, c+4)
	a = m.M
	if l == d {
		b = d
		goto a
	}
	n = l
	o = j
g:
	if l2 == 0-o {
		e = 20198636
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
	b = 20150632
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
	f = Fn873(m, 20285832, c+8, -2147483646, k)
	a = m.M
	if f == k {
		b = k
		goto a
	}
	t = Fn2163(m, f)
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
	Fn2144(m, f)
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
	b = 20150616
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
	i = 20150616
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
	Fn2144(m, h)
	a = m.M
	b = i
	goto a
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0+58))))
	x = I
	goto c
}
func Fn6969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[83])))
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
	V = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[83])))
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
	Fn4116(m, ai, 16929912)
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
	e = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[84])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(l<<(uint(L)%32))+uint32(_consts[84])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[83])))
	u = ag
h:
	O = r - u
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q - O + 1
	goto r
}
func Fn7027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	y = Fn4244(m, l1, l2, g, l3, 20476228, g, 3, g, g, b+20)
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
	U = Fn1653(m, A, j+12)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if V == 0 {
		k = U
		goto k
	}
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, W, 16791302)
	a = m.M
	k = -1
k:
	m.G0 = j + 16
	if k != -1 {
		goto e
	}
	B = 0
	X = *(*int32)(unsafe.Add(a, _consts[6]))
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
	if v != 20475824 {
		goto m
	}
	am = Fn6953(m, c, e, d, 20475824)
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
	aa = Fn1653(m, G, n+12)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ab == 0 {
		o = aa
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, ac, 16791302)
	a = m.M
	o = -1
n:
	m.G0 = n + 16
	if o != -1 {
		goto g
	}
	H = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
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
	ah = Fn1653(m, af, p+12)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ai == 0 {
		u = ah
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aj, 16791302)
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
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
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
	if v == 20477916 {
		h = 0
		an = Fn6954(m, c, e, d, h, h, h, h, 20198636, h, 20477916)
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
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	aq = Fn868(m, ap, v, 16897951, b)
	a = m.M
	m.G0 = w + O
	f = aq
	goto a
}
func Fn7077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	A = Fn4244(m, l1, l2, e, l3, 20478156, e, 1, e, e, b+8)
	a = m.M
	if A == e {
		c = e
		goto a
	}
	B = A
	C = l
j:
	D = 3517
	if l2 == 0-C {
		f = 20198636
		t = D
		goto d
	}
	E = 20198636
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	if i == E {
		f = E
		t = D
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if n == 20474464 {
		goto k
	}
	F = 20474464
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
	t = 3518
d:
	u = b + 24
	W = m.G0
	g = W - 16
	m.G0 = g
	X = Fn12324(m, 20130276, g)
	a = m.M
	if X == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, _consts[82]))
	Z = Fn4141(m, Y)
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
	ag = *(*int32)(unsafe.Add(a, _consts[15]))
	ah = Fn4103(m, ag, 17046881, b)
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
	Fn4879(m, ai, j+8, b+12, 2)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b+w))) = aj
	m.G0 = j + w
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn7078(m, l0, t, ak, ac, f)
	a = m.M
	if f != 20198636 {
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
	Fn4116(m, aa, 16803517)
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
	x = Fn873(m, 20290480, b+24, -2147483646, 0)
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
	Fn2144(m, d)
	a = m.M
	c = x
	goto a
}
func Fn7099(m *base.Module, l0 int32) int32 {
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
	y = *(*int32)(unsafe.Add(a, _consts[12]))
	if y != 0 {
		goto n
	}
	Fn4734(m, 16797927, 16865884)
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
	B = Fn4775(m, y)
	a = m.M
	if B == A {
		goto d
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	an = Fn1799(m, B, 20285524, b+8)
	a = m.M
	if an < C {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 0 {
		goto b
	}
	if n == 20198636 {
		goto b
	}
	ao = Fn3366(m, n, b+12)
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
	Fn2144(m, o)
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
	h = Fn3052(m, 16920845)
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
	e = Fn7070(m, l0, as)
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
	Fn2144(m, i)
	a = m.M
g:
	if e == 0 {
		c = r
		goto a
	}
	l = 0
	at = *(*int32)(unsafe.Add(a, _consts[85]))
	g = m.T0[at].(func(*base.Module, int32, int32) int32)(m, 20474960, l)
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
	Fn2144(m, e)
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
	if ap != 20198636 {
		goto e
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	F = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = G
	if G != 0 {
		goto e
	}
	Fn2144(m, 20198636)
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
	Fn2144(m, p)
	a = m.M
	goto b
r:
	ar = Fn4396(m, h)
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
	Fn2144(m, h)
	a = m.M
h:
	q = ar
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 1
	*(*int64)(unsafe.Add(a, uint32(g+8))) = 4294967295
	s = 0
	f = Fn6983(m, e)
	a = m.M
	if f == s {
		d = s
		goto c
	}
	j = Fn6983(m, g)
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
	Fn2144(m, g)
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
	Fn2144(m, e)
	a = m.M
k:
	v = 0
	if d == v {
		c = v
		goto a
	}
	w = Fn1671(m, d)
	a = m.M
	if w != -1 {
		goto f
	}
	au = Fn4117(m)
	a = m.M
	if au == 0 {
		goto f
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[10]))
	ax = Fn4122(m, aw)
	a = m.M
	if ax == av {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, ay, 16803474)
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
	Fn2144(m, d)
	a = m.M
l:
	if w == -1 {
		goto v
	}
	az = Fn7098(m, w)
	a = m.M
	c = az
	goto a
i:
	Fn2144(m, aa)
	a = m.M
	d = ab
	goto c
u:
	u = Fn534(m, f, j)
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
	Fn2144(m, f)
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
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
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
	aC = Fn7098(m, -1)
	a = m.M
	c = aC
	goto a
}
func Fn7147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	X = Fn4245(m, 16934403, l2, 1, 3)
	a = m.M
	if X == 0 {
		f = w
		goto a
	}
f:
	x = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Fn516(m, Y, b+16, x)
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
	if h != 20198636 {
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
	L = Fn2163(m, ao)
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
	U = Fn3050(m, T, S, base.B2i32(u == 0), u, R)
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
	Fn515(m, b+16)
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
	c = Fn3114(m, h, b+60)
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
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ai, 16867040)
	a = m.M
o:
	f = 0
	goto a
n:
	aj = m.G0
	e = aj - 16
	m.G0 = e
	ak = *(*int32)(unsafe.Add(a, _consts[15]))
	if h != 20198636 {
		goto r
	}
	J = 16920033
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(e))) = 16934403
	an = Fn4103(m, ak, 16847981, e)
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
	V = 16890631
	v = 0
	as = m.G0
	d = as - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	o = Fn4648(m, V, v)
	a = m.M
	if o < v {
		p = v
		goto d
	}
	if o != 0 {
		goto v
	}
	p = 20198636
d:
	m.G0 = d + 16
	f = p
	goto a
v:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	if o == 1 {
		au = Fn4649(m, d+8, d+4)
		a = m.M
		p = au
		goto d
	}
	av = Fn4650(m, d+8, d+4, 0, o)
	a = m.M
	p = av
	goto d
}
func Fn7149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	X = Fn4245(m, 16934416, l2, 1, 3)
	a = m.M
	if X == 0 {
		f = v
		goto a
	}
f:
	w = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Fn516(m, Y, b+16, w)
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
	if h != 20198636 {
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
	K = Fn2163(m, ao)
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
	U = Fn3120(m, S, R, T, Q)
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
	Fn515(m, b+16)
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
	c = Fn3114(m, h, b+60)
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
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ai, 16867040)
	a = m.M
o:
	f = 0
	goto a
n:
	aj = m.G0
	e = aj - 16
	m.G0 = e
	ak = *(*int32)(unsafe.Add(a, _consts[15]))
	if h != 20198636 {
		goto r
	}
	I = 16920033
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(e))) = 16934416
	an = Fn4103(m, ak, 16847981, e)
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
	V = 16890631
	u = 0
	as = m.G0
	d = as - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	o = Fn4648(m, V, u)
	a = m.M
	if o < u {
		p = u
		goto d
	}
	if o != 0 {
		goto v
	}
	p = 20198636
d:
	m.G0 = d + 16
	f = p
	goto a
v:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	if o == 1 {
		au = Fn4649(m, d+8, d+4)
		a = m.M
		p = au
		goto d
	}
	av = Fn4650(m, d+8, d+4, 0, o)
	a = m.M
	p = av
	goto d
}
func Fn7550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = Fn4244(m, p, d, l2, e, 20490692, v, v, e, e, o+4)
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
	b = Fn507(m, U)
	a = m.M
	if b == 0 {
		goto j
	}
	if b != 0 {
		goto k
	}
	Fn4147(m, 16960771, 714)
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
	Fn2144(m, b)
	a = m.M
f:
	if l != -1 {
		t = l
		goto g
	}
j:
	I = 0
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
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
	N = Fn2163(m, ae)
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
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ag, 16920038)
	a = m.M
	c = af
	goto a
k:
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if W&1 == 0 {
		X = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4116(m, X, 16951298)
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
	Fn4116(m, ab, 16803312)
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
	f = Fn571(m, T)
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
	Fn2144(m, f)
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
func Fn7630(m *base.Module, l0 int32) int32 {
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
	b = Fn4221(m, w, (int32(uint32(k)>>14)&1+base.B2i32(k&24 != s))<<3)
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
	Fn2197(m, b)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if T&4 == 0 {
		goto c
	}
	Fn1893(m, b, c)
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
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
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
	Fn2144(m, l)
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
	z = *(*int32)(unsafe.Add(a, _consts[12]))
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
		ab = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4116(m, ab, 16861498)
		a = m.M
		return aa
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	o = 0
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	p = Fn572(m, ac)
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
func Fn7740(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, Y, 16838832)
	a = m.M
	c = X
b:
	m.G0 = h + 16
	return c
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	Z = *(*int32)(unsafe.Add(a, _consts[86]))
	if v == Z {
		c = 20198636
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	w = 20299796
	p = h + 12
	ac = m.G0
	x = 16
	k = ac - x
	m.G0 = k
	ad = *(*int32)(unsafe.Add(a, _consts[87]))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&x != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[15]))
	ah = Fn4103(m, ag, 17050044, k)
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
	if f != 20198636 {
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
	Fn2144(m, f)
	a = m.M
d:
	B = 20198636
	if j == B {
		c = B
		goto b
	}
	l = Fn2166(m, j, 16859857)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	C = 0
	if l == C {
		c = C
		goto b
	}
	r = 20198636
	if l != r {
		d = l
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < D {
		c = r
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = E
	if E != 0 {
		c = r
		goto b
	}
	F = 20198636
	Fn2144(m, F)
	a = m.M
	c = F
	goto b
k:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	y = *(*int32)(unsafe.Add(a, uint32(ak+3840)))
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = ai
		goto e
	}
	al = Fn1799(m, y, w, p)
	a = m.M
	q = al
	goto e
f:
	am = m.G0
	e = am - 16
	m.G0 = e
	an = Fn1321(m, 17052441, d)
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
	Fn2144(m, u)
	a = m.M
g:
	R = 0
	if b < R {
		goto n
	}
	S = 20198636
o:
	c = S
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	if j == 20198636 {
		goto h
	}
	ao = Fn2158(m, j, 20294932, e+12)
	a = m.M
	if 0 <= ao {
		goto p
	}
	b = -1
	goto a
c:
	as = Fn1321(m, 17056793, d)
	a = m.M
	if 0 <= as {
		goto q
	}
	b = -1
	goto a
i:
	Fn2144(m, O)
	a = m.M
	goto c
h:
	au = Fn5114(m)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e))) = au
	g = Fn3070(m, 16786952, e)
	a = m.M
	if g == 0 {
		goto r
	}
	K = -1
	aq = Fn1320(m, g, d, 1)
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
	Fn2144(m, g)
	a = m.M
	b = t
	goto a
p:
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G == 0 {
		goto h
	}
	H = -1
	ap = Fn1320(m, G, d, 1)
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
	Fn2144(m, i)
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
	Fn4127(m)
	a = m.M
	ar = Fn1321(m, 16998328, d)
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
	Fn4849(m, d, v, aa, ab)
	a = m.M
	at = Fn1327(m, d)
	a = m.M
	b = at >> 31
	goto a
n:
	S = R
	goto o
}
func Fn7741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	V = Fn4117(m)
	a = m.M
	if l0 != 0 {
		goto x
	}
	if V != 0 {
		j = -1
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, a0, 16902938)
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
	if l4 == 20198636 {
		goto n
	}
	a1 = Fn2158(m, l4, 20294932, c+12)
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
	p = Fn3052(m, 17052441)
	a = m.M
	if p == 0 {
		j = W
		goto d
	}
	I = Fn1320(m, p, l0, 1)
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
	Fn2144(m, p)
	a = m.M
	j = I
	goto d
e:
	aI = Fn4117(m)
	a = m.M
	if l0 != 0 {
		goto B
	}
	if aI != 0 {
		n = -1
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, bg, 16902938)
	a = m.M
	aM = -1
C:
	if 0 <= aM {
		goto D
	}
	b = -1
	goto a
o:
	Fn2144(m, aH)
	a = m.M
	goto e
n:
	a3 = m.G0
	y = a3 - 16
	m.G0 = y
	a4 = *(*int32)(unsafe.Add(a, _consts[88]))
	if a4 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = 1
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if a5 != 0 {
		goto E
	}
	a6 = 1
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(a6)
E:
	O = 20244208
	a7 = Fn12477(m, O)
	a = m.M
	a8 = Fn12478(m, O, 20130272)
	a = m.M
	if a8 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = O
p:
	a9 = Fn12488(m)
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
	Fn2994(m, am)
	a = m.M
	bb = Fn3065(m, am, 16786952, c)
	a = m.M
	if -1 < bb {
		goto F
	}
	Fn2998(m, k+12)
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
	bd = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, bd, 16925952)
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
	Fn2144(m, f)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, a2, 16925952)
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
	Fn2144(m, r)
	a = m.M
	b = N
	goto a
K:
	J = -1
	e = Fn2167(m, l0, 20302124)
	a = m.M
	if e == 0 {
		h = J
		goto b
	}
	q = Fn2152(m, aa)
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
	Fn2144(m, e)
	a = m.M
	L = -1
	goto r
b:
	L = h
	goto r
M:
	w = Fn862(m, e, q)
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
	Fn2144(m, q)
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
	Fn2144(m, e)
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
	Fn2144(m, w)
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
	be = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn2144(m, B)
	a = m.M
k:
	aC = Fn4117(m)
	a = m.M
	if l0 != 0 {
		goto N
	}
	if aC != 0 {
		l = -1
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, bf, 16902938)
	a = m.M
	aG = -1
O:
	if 0 <= aG {
		goto e
	}
	b = -1
	goto a
F:
	bc = Fn3011(m, k+12)
	a = m.M
	f = bc
	goto G
I:
	P = -1
	g = Fn2167(m, l0, 20302124)
	a = m.M
	if g == 0 {
		i = P
		goto c
	}
	s = Fn2152(m, f)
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
	Fn2144(m, g)
	a = m.M
	R = -1
	goto q
c:
	R = i
	goto q
P:
	z = Fn862(m, g, s)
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
	Fn2144(m, s)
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
	Fn2144(m, g)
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
	Fn2144(m, z)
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
	t = Fn3052(m, 16998328)
	a = m.M
	if t == 0 {
		l = aD
		goto g
	}
	T = Fn1320(m, t, l0, 1)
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
	Fn2144(m, t)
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
	if bk != 20429180 {
		goto h
	}
	C = Fn1098(m, l2)
	a = m.M
	if C != 0 {
		goto Q
	}
	bl = Fn1099(m, l2, l3)
	a = m.M
h:
	d = Fn4415(m, 16897477, 16888449)
	a = m.M
	if d == 0 {
		goto i
	}
	bm = Fn2184(m, d)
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
	Fn2144(m, d)
	a = m.M
i:
	Fn4127(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l0
	o = Fn2460(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	if o != 0 {
		goto S
	}
	Fn4127(m)
	a = m.M
S:
	bn = Fn4850(m, v+8, l2)
	a = m.M
	if -1 < bn {
		goto T
	}
	Fn4127(m)
	a = m.M
	Fn2143(m, l2)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, _consts[39]))
	bp = Fn12646(m, 17054656, 16, 1, bo)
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
	Fn2144(m, o)
	a = m.M
l:
	bq = Fn1327(m, l0)
	a = m.M
	if -1 < bq {
		goto j
	}
	Fn4127(m)
	a = m.M
j:
	m.G0 = v + 16
	E = 0
	br = m.G0
	F = br - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l0
	G = Fn873(m, 20290124, F+12, -2147483647, E)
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
	u = Fn3052(m, 17056793)
	a = m.M
	if u == 0 {
		n = aJ
		goto f
	}
	U = Fn1320(m, u, l0, 1)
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
	Fn2144(m, u)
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
	Fn2144(m, C)
	a = m.M
	goto h
R:
	D = Fn862(m, d, l2)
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
	Fn2144(m, d)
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
	Fn2144(m, D)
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
	Fn2144(m, G)
	a = m.M
	H = E
	goto m
}
func Fn7809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, E, 16951141)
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
	J = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, J, 16924329)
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
	Fn4116(m, O, 16929738)
	a = m.M
	c = N
	goto a
d:
	K = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	L = Fn4230(m, l1, l1+16, K, l3, e+12, 0)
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
	if u == 20198636 {
		goto g
	}
	v = Fn3114(m, u, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2+40))) = v
	if v == 0 {
		c = i
		goto a
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if w == 20198636 {
		goto b
	}
	V = m.G0
	f = V - 16
	m.G0 = f
	W = Fn1653(m, w, f+12)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if X == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, Y, 16900847)
	a = m.M
h:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(l2+36))) = W
	x = 0
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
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
func Fn7997(m *base.Module, l0 int32) int32 {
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
	A = Fn4796(m)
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
	Fn2994(m, V)
	a = m.M
	aT = Fn3065(m, V, 17038878, U)
	a = m.M
	if -1 < aT {
		goto r
	}
	Fn2998(m, h+12)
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
	if aX != 20216096 {
		goto u
	}
	X = 17022416
	Y = Fn12685(m, X)
	a = m.M
	if -1 < Y {
		goto v
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aZ, 16900328)
	a = m.M
	q = aY
w:
	if q != 0 {
		goto x
	}
	f = 0
a:
	bl = Fn4125(m)
	a = m.M
	aI = Fn4796(m)
	a = m.M
	if aI == 0 {
		goto b
	}
	s = Fn1801(m, aI, 20276392)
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
	O = Fn1801(m, A, 20276392)
	a = m.M
	if O != 0 {
		t = O
		goto A
	}
	B = -1
	aL = Fn4117(m)
	a = m.M
	if aL != 0 {
		p = B
		goto d
	}
	P = 0
	C = Fn1558(m, P)
	a = m.M
	if C == P {
		p = B
		goto d
	}
	aM = Fn1804(m, A, 20276392, C)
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
	aP = Fn1567(m, t, l0)
	a = m.M
	p = aP >> 31
d:
	F = p
	goto p
r:
	aU = Fn3011(m, h+12)
	a = m.M
	W = aU
	goto s
j:
	Fn2144(m, aG)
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
	Fn2994(m, aB)
	a = m.M
	bj = Fn3065(m, aB, 17037326, b)
	a = m.M
	if -1 < bj {
		goto D
	}
	Fn2998(m, o+12)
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
	Fn2144(m, n)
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
	c = Fn2567(m, a6)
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
	e = Fn574(m, i, 16927446)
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
	a0 = Fn3050(m, X, Y, 1, Z, Z)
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
	a5 = Fn3163(m, q, ac, a4)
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
	Fn2144(m, e)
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
	Fn2994(m, ax)
	a = m.M
	be = Fn3065(m, ax, 16979925, aw)
	a = m.M
	if -1 < be {
		goto L
	}
	Fn2998(m, l+12)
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
	if a9 != 20216096 {
		goto O
	}
	if r != 0 {
		k = r
		goto P
	}
	ai = Fn3052(m, 17022416)
	a = m.M
	if ai == 0 {
		goto f
	}
	k = ai
P:
	aj = Fn3162(m, k, j)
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
	Fn2144(m, k)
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
	Fn2144(m, au)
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
	bf = Fn3011(m, l+12)
	a = m.M
	v = bf
	goto M
D:
	bk = Fn3011(m, o+12)
	a = m.M
	J = bk
	goto E
T:
	N = f
	goto i
b:
	Fn4105(m, bl)
	a = m.M
	goto T
z:
	bq = Fn1573(m, s, z+-1, z, 0)
	a = m.M
	goto b
}
func Fn8169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[91]))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961452
	bV = *(*int32)(unsafe.Add(a, _consts[39]))
	bW = m.G0
	aN = 16
	O = bW - aN
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b
	bX = Fn12717(m, bV, 17055801, b)
	a = m.M
	m.G0 = O + aN
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = b + 288
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16961452
	b0 = *(*int32)(unsafe.Add(a, _consts[39]))
	Q = 16
	a3 = b + Q
	b1 = m.G0
	R = b1 - Q
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = a3
	b2 = Fn12717(m, b0, 17055801, a3)
	a = m.M
	m.G0 = R + Q
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 253)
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
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	aY = 3
	aZ = l1 + bY<<(uint(aY)%32)
	cR = *(*int64)(unsafe.Add(a, uint32(aZ)))
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(j)+uint32(_consts[94]))))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = base.I64_rotl(bv, cS)
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	a0 = l1 + bZ<<(uint(aY)%32)
	cT = *(*int64)(unsafe.Add(a, uint32(a0)))
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(j)+uint32(_consts[96]))))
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
	cV = *(*int64)(unsafe.Add(a, uint32(P<<3)+uint32(_consts[93])))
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
func Fn8348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		b = 4514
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
	b = 4479
	c = -1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	f = c
b:
	return f
d:
	d = 4515
	g = l4 + 24
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19569031)
	a = m.M
	if l != 0 {
		b = d
		c = 23
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19569037)
	a = m.M
	if o != 0 {
		b = d
		c = 24
		goto a
	}
	h = l4 + 24
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19569040)
	a = m.M
	if q != 0 {
		b = d
		c = 25
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19569046)
	a = m.M
	if s != 0 {
		b = d
		c = 26
		goto a
	}
	i = l4 + 24
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19568978)
	a = m.M
	if u != 0 {
		b = d
		c = 27
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19569053)
	a = m.M
	if w != 0 {
		b = d
		c = 28
		goto a
	}
	j = l4 + 24
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19569062)
	a = m.M
	if y != 0 {
		b = d
		c = 29
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19569070)
	a = m.M
	if A != 0 {
		b = d
		c = 30
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4+24)))
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19569001)
	a = m.M
	if C == 0 {
		goto c
	}
	b = 4516
	c = e
	goto a
}
func Fn8620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, d, E, k, F, l, h, n, G, am, b, H, an, ao, ap, o int32
	var aq, I, J, K, L, t, ar, as, N, at, au, i, O, g, P, e int32
	var Q, p, q, j, R, S, T, u, av, aw, U, ax, ay, az, V, r int32
	var W, aA, f, v, X, w, Y, aB, Z, x, y, aC, aD, aE, aF, aG int32
	var z, aa, ab, aH, ac, aI, c, aJ, ad, ae, af, aK, aL, aM, s, aN int32
	var ag int32
	var A, ah, B, ai, aO, C, aj, D, ak, aP int64
	_ = aJ
	al = m.G0
	d = al - 16
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(E) < uint32(l3) {
		goto e
	}
	k = l3
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = 0
	h = F + 8
	n = l2
b:
	if k != l {
		goto g
	}
	G = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19764908
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19764892
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if H == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	an = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	A = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A | base.I64_extend_i32_u(b+88)
	Fn8591(m, b+28, 17040216, b+40)
	a = m.M
	B = A
i:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B | base.I64_extend_i32_u(b+20)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B | base.I64_extend_i32_u(b+12)
	ai = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4630))<<(uint(ai)%64) | base.I64_extend_i32_u(b+88)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4631))<<(uint(ai)%64) | base.I64_extend_i32_u(b+28)
	Fn8591(m, b+76, 17053045, b+40)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ao == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn12725(m, ap)
	a = m.M
j:
	Fn11451(m, b+76, 4, G)
	a = m.M
	o = Fn12722(m, 12)
	a = m.M
	if o != 0 {
		goto k
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = E
	goto f
l:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 16
	return
m:
	N = h + -8
	at = *(*int32)(unsafe.Add(a, uint32(N)+4))
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	i = Fn12723(m, 32)
	a = m.M
	if i == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	O = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	g = t
	P = i
	e = O
n:
	if uint32(k) < uint32(g) {
		goto o
	}
	Q = k
p:
	p = g
	q = l2 + g<<2
	j = F + 8 + g*12
c:
	if Q == p {
		goto q
	}
	R = q + 4
	S = j + 12
	T = 1
	u = p + T
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if av != T {
		p = u
		q = R
		j = S
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if aw != 0 {
		p = u
		q = R
		j = S
		goto c
	}
	U = j + -8
	ax = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != az {
		z = P
		goto d
	}
	V = 4
	r = d + V
	W = 1
	aA = m.G0
	f = aA - 16
	m.G0 = f
	v = W + e
	if uint32(W) <= uint32(v) {
		goto r
	}
	X = 0
	Fn8633(m, X, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	J = n + 4
	K = h + 12
	L = 1
	t = l + L
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ar != L {
		l = t
		h = K
		n = J
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if as != 0 {
		l = t
		h = K
		n = J
		goto b
	}
	goto m
h:
	ah = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah | base.I64_extend_i32_u(l1)
	Fn8591(m, b+28, 17040219, b+40)
	a = m.M
	B = ah
	goto i
k:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aq
	aO = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(o))) = aO
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
	m.G0 = b + 96
	goto a
q:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = m.G0
	c = aI - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19764908
	aJ = base.B2i32(e == 1)
	if e == 1 {
		goto s
	}
	ad = 9
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	if e == 1 {
		goto u
	}
	ae = 19764892
v:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if af == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = af
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aK
	C = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = C | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = C | base.I64_extend_i32_u(c+88)
	Fn8591(m, c+28, 17040216, c+40)
	a = m.M
	D = C
x:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = D | base.I64_extend_i32_u(c+20)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = D | base.I64_extend_i32_u(c+12)
	ak = 32
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = base.I64_extend_i32_u(int32(4630))<<(uint(ak)%64) | base.I64_extend_i32_u(c+88)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(4631))<<(uint(ak)%64) | base.I64_extend_i32_u(c+28)
	Fn8591(m, c+76, 17053045, c+40)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aL == 0 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn12725(m, aM)
	a = m.M
y:
	Fn11451(m, c+76, ac, e)
	a = m.M
	s = Fn12722(m, 12)
	a = m.M
	if s != 0 {
		goto z
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Q = g
	goto p
d:
	aa = z + e<<3
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay
	ab = e + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	g = u
	P = z
	e = ab
	goto n
A:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = aG
	goto d
r:
	w = 4
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Z = Y << 1
	if uint32(v) < uint32(Z) {
		goto B
	}
	x = v
C:
	if uint32(x) < uint32(w) {
		goto D
	}
	y = x
E:
	Fn11412(m, f+w, Y, aB, y, V, 8)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aC != 1 {
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, aD, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	x = Z
	goto C
D:
	y = w
	goto E
F:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = y
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aF
	m.G0 = f + 16
	goto A
G:
	if aH == 0 {
		goto a
	}
	Fn12726(m, ac)
	a = m.M
	goto a
s:
	ad = 8
	goto t
u:
	ae = 19764884
	goto v
w:
	aj = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aj | base.I64_extend_i32_u(l1)
	Fn8591(m, c+28, 17040219, c+40)
	a = m.M
	D = aj
	goto x
z:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aN
	aP = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(s))) = aP
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ag)
	m.G0 = c + 96
	goto G
}
func Fn8671(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, i, B, b, C, f, D, r, j, g, h, k, s, t, u, v int32
	var w, E, c, l, x, n, y, o, p, q, d, e int32
	var z int64
	_ = C
	A = m.G0
	i = A - 16
	m.G0 = i
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = base.B2i32(8 < uint32(b))
	if 8 < uint32(b) {
		goto e
	}
	f = b
f:
	if uint32(l2) < uint32(f) {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l1 + 4
	if 8 < uint32(b) {
		goto h
	}
	j = r
i:
	if 8 < uint32(b) {
		goto j
	}
	g = 8
k:
	if uint32(l2) < 9 {
		goto l
	}
	if b == l2 {
		o = -1
		goto b
	}
	h = l2 << 2
	k = 0
	if uint32(l2) <= 1073741823 {
		goto m
	}
	d = k
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = i + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = -1
	e = q
	goto a
g:
	Fn8594(m, 19759952, 65, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = B
	goto f
h:
	j = D
	goto i
j:
	g = b
	goto k
b:
	d = o
	e = g
	goto a
n:
	Fn12726(m, j)
	a = m.M
	o = s
	goto b
m:
	if uint32(h) <= 2147483644 {
		goto o
	}
	d = k
	e = h
	goto a
l:
	s = -1
	if uint32(b) < 9 {
		o = s
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	u = f << 2
	if u == t {
		goto p
	}
	base.MemoryCopy(m, r, j, u)
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = f
	v = g << 2
	if 1073741823 < uint32(b) {
		goto q
	}
	if uint32(v) < 2147483645 {
		goto n
	}
q:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	w = 8
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19575720
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + w
	z = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(z)%64) | base.I64_extend_i32_u(c+w)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(z)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if uint32(b) < 9 {
		goto r
	}
	l = g << 2
	if 1073741823 < uint32(b) {
		d = k
		e = l
		goto a
	}
	if 2147483645 <= uint32(l) {
		d = k
		e = l
		goto a
	}
	x = Fn12728(m, j, h)
	a = m.M
	if x == 0 {
		goto d
	}
	p = x
	q = l
	goto c
s:
	y = f << 2
	if y == 0 {
		p = n
		q = g
		goto c
	}
	base.MemoryCopy(m, n, j, y)
	p = n
	q = g
	goto c
d:
	d = 4
	e = h
	goto a
r:
	n = Fn12723(m, h)
	a = m.M
	if n != 0 {
		goto s
	}
	goto d
	goto d
}
func Fn8698(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, b, r, S, T, s, t, l, u, e, U, V, v, w int32
	var x, W, y, c, X, Y, z, A, Z, aa, d, ab, ac, B, C, D int32
	var ad, ae, n, E, af, f, F, G, g, H, I, h, i, J, K, L int32
	var N, ag, ah, j, O, P, k, Q, R int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if p == 0 {
		goto l
	}
	q = p
	b = o
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == 2 {
		goto c
	}
	if r != 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if S == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = T
o:
	Fn12725(m, y)
	a = m.M
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto a
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[97]))
	if X < Y {
		goto p
	}
	Fn8601(m, c)
	a = m.M
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Z < 1 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn12725(m, aa)
	a = m.M
q:
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d == 0 {
		goto b
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[97]))
	if ab < ac {
		goto r
	}
	Fn8601(m, d)
	a = m.M
s:
	D = q + -1
	if D != 0 {
		q = D
		b = b + 36
		goto m
	}
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if ad != 0 {
		Fn12726(m, o)
		a = m.M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto k
	}
	E = n << 3
	if E+n != -17 {
		af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		Fn12726(m, af-E+-8)
		a = m.M
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if f == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if g == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if i == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto f
	}
	Fn2144(m, i)
	a = m.M
f:
	if h == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto g
	}
	Fn2144(m, h)
	a = m.M
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if !(ag < 1) {
		ah = *(*int32)(unsafe.Add(a, uint32(l0)+172))
		Fn12726(m, ah)
		a = m.M
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if j == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto h
	}
	Fn2144(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if k == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto i
	}
	Fn2144(m, k)
	a = m.M
i:
	return
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t == 0 {
		goto t
	}
	l = s
	u = t
u:
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[97]))
	if U < V {
		goto v
	}
	Fn8601(m, e)
	a = m.M
j:
	x = u + -1
	if x != 0 {
		l = l + 4
		u = x
		goto u
	}
t:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if W == 0 {
		goto c
	}
	y = s
	goto o
v:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto j
	}
	Fn2144(m, e)
	a = m.M
	goto j
p:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
b:
	goto s
r:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
}
func Fn8774(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, ae, e, f, z, A, B, C, u, D, af, E, ag, b, ah, ai int32
	var F, k, aj, ak, al, am, g, G, H, an, ao, ap, aq, l, I, ar int32
	var J, c, as, h, n, K, o, p, v, L, w, N, at, au, O, av int32
	var aw, ax, ay, az, P, Q, R, S, x, T, aA, U, aB, aC, y, aD int32
	var aE, V, q, aF, aG, aH, aI, i, W, X, aJ, aK, aL, aM, r, Y int32
	var aN, Z, d, aO, aa, j, s, ab, ac, ad int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	t = 0
	ae = m.G0
	e = ae - 96
	m.G0 = e
	f = Fn2624(m, 20213584, t)
	a = m.M
	if f == t {
		b = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(f+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(f+20))) = f + 32
	*(*int32)(unsafe.Add(a, uint32(f+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(f+8))) = 0
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	u = f + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = u
	D = f + -4
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | af&3
	E = z + 3824
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = u
	b = f
h:
	if b != 0 {
		goto i
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	F = ai + 88
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ah
	if k == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ak = *(*int32)(unsafe.Add(a, _consts[98]))
	if ak == 2 {
		goto k
	}
	al = 0
	am = m.G0
	g = am - 16
	m.G0 = g
	G = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = al
	H = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 95
	an = *(*int32)(unsafe.Add(a, _consts[98]))
	if an != 2 {
		goto l
	}
	Fn4273(m, H)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = G
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if ap == ao {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = g + 16
k:
	aq = *(*int32)(unsafe.Add(a, _consts[100]))
	if aj == aq {
		goto m
	}
	l = e + 56
	I = 0
	ar = m.G0
	J = 48
	c = ar - J
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(I)
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(as)
	Fn11411(m, c+36, c+47)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = aS
	m.G0 = c + J
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	o = e + 56
	aT = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
a:
	m.G0 = e + 96
	return
o:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8570(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if l2 == 0 {
		goto d
	}
	p = e + 16
	v = l1
	L = l2 << 2
p:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if N == 20213584 {
		goto q
	}
	at = Fn2627(m, N, 20213584)
	a = m.M
	if at == 0 {
		goto r
	}
q:
	au = Fn2470(m, b, w)
	a = m.M
	y = au
e:
	if -1 < y {
		goto s
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	V = aE + 88
	q = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aD
	if q == 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aG = *(*int32)(unsafe.Add(a, _consts[98]))
	if aG == 2 {
		goto u
	}
	aH = 0
	aI = m.G0
	i = aI - 16
	m.G0 = i
	W = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = aH
	X = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e + 95
	aJ = *(*int32)(unsafe.Add(a, _consts[98]))
	if aJ != 2 {
		goto v
	}
	Fn4273(m, X)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = W
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if aL == aK {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = i + 16
u:
	aM = *(*int32)(unsafe.Add(a, _consts[100]))
	if aF == aM {
		goto o
	}
	r = e + 16
	Y = 0
	aN = m.G0
	Z = 48
	d = aN - Z
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(Y)
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aO)
	Fn11411(m, d+36, d+47)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = a0
	m.G0 = d + Z
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a1 = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
j:
	h = e + 56
	n = Fn12722(m, 8)
	a = m.M
	if n != 0 {
		goto x
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn11406(m, g+4)
	a = m.M
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(n))) = 19765396
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(K)
	goto n
t:
	j = e + 16
	s = Fn12722(m, 8)
	a = m.M
	if s != 0 {
		goto y
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	goto a
s:
	aa = L + -4
	if aa != 0 {
		v = v + 4
		L = aa
		goto p
	}
	goto d
r:
	O = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if O == 20214160 {
		goto z
	}
	av = Fn2627(m, O, 20214160)
	a = m.M
	if av == 0 {
		goto g
	}
z:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if aw != 1 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ax != 20214160 {
		goto b
	}
	ay = Fn4225(m, b)
	a = m.M
	if ay != 0 {
		goto b
	}
	az = Fn4225(m, w)
	a = m.M
	if az == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	x = b + -8
	*(*int32)(unsafe.Add(a, uint32(S))) = x
	T = b + -4
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | aA&3
	U = P + 3824
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = x
b:
	aC = Fn2470(m, b, w)
	a = m.M
	y = aC
	goto e
g:
	Fn4147(m, 16960608, 3121)
	a = m.M
	y = -1
	goto e
v:
	Fn11406(m, i+4)
	a = m.M
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(s))) = 19765396
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ab)
	goto w
}
func Fn8776(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, e, b, W, X, w, j, Y, Z, aa, ab, f, x, y, ac, ad int32
	var ae, af, k, z, ag, A, c, ah, g, l, B, n, o, s, C, t int32
	var D, ai, aj, E, ak, al, am, an, ao, F, G, H, I, u, J, ap int32
	var K, aq, ar, v, as, at, L, p, au, av, aw, ax, h, N, O, ay int32
	var az, aA, aB, q, P, aC, Q, d, aD, R, i, r, S, T, U int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	V = m.G0
	e = V - 96
	m.G0 = e
	b = Fn2461(m, 0)
	a = m.M
	if b != 0 {
		goto h
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	w = X + 88
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = W
	if j == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Z = *(*int32)(unsafe.Add(a, _consts[98]))
	if Z == 2 {
		goto j
	}
	aa = 0
	ab = m.G0
	f = ab - 16
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = aa
	y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 95
	ac = *(*int32)(unsafe.Add(a, _consts[98]))
	if ac != 2 {
		goto k
	}
	Fn4273(m, y)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = x
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if ae == ad {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = f + 16
j:
	af = *(*int32)(unsafe.Add(a, _consts[100]))
	if Y == af {
		goto l
	}
	k = e + 56
	z = 0
	ag = m.G0
	A = 48
	c = ag - A
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(z)
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ah)
	Fn11411(m, c+36, c+47)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aH
	m.G0 = c + A
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = e + 56
	aI = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
a:
	m.G0 = e + 96
	return
n:
	Fn8570(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if l2 == 0 {
		goto d
	}
	o = e + 16
	s = l1
	C = l2 << 2
o:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	D = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if D == 20213584 {
		goto p
	}
	ai = Fn2627(m, D, 20213584)
	a = m.M
	if ai == 0 {
		goto q
	}
p:
	aj = Fn2470(m, b, t)
	a = m.M
	v = aj
e:
	if -1 < v {
		goto r
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	L = at + 88
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = as
	if p == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)+4))
	av = *(*int32)(unsafe.Add(a, _consts[98]))
	if av == 2 {
		goto t
	}
	aw = 0
	ax = m.G0
	h = ax - 16
	m.G0 = h
	N = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = aw
	O = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e + 95
	ay = *(*int32)(unsafe.Add(a, _consts[98]))
	if ay != 2 {
		goto u
	}
	Fn4273(m, O)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = N
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if aA == az {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = h + 16
t:
	aB = *(*int32)(unsafe.Add(a, _consts[100]))
	if au == aB {
		goto n
	}
	q = e + 16
	P = 0
	aC = m.G0
	Q = 48
	d = aC - Q
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(P)
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aD)
	Fn11411(m, d+36, d+47)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = aP
	m.G0 = d + Q
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aQ = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
i:
	g = e + 56
	l = Fn12722(m, 8)
	a = m.M
	if l != 0 {
		goto w
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11406(m, f+4)
	a = m.M
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(B)
	goto m
s:
	i = e + 16
	r = Fn12722(m, 8)
	a = m.M
	if r != 0 {
		goto x
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	goto a
r:
	R = C + -4
	if R != 0 {
		s = s + 4
		C = R
		goto o
	}
	goto d
q:
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if E == 20214160 {
		goto y
	}
	ak = Fn2627(m, E, 20214160)
	a = m.M
	if ak == 0 {
		goto g
	}
y:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if al != 1 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if am != 20214160 {
		goto b
	}
	an = Fn4225(m, b)
	a = m.M
	if an != 0 {
		goto b
	}
	ao = Fn4225(m, t)
	a = m.M
	if ao == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[12]))
	G = *(*int32)(unsafe.Add(a, uint32(F+3836)))
	H = G + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	u = b + -8
	*(*int32)(unsafe.Add(a, uint32(I))) = u
	J = b + -4
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I | ap&3
	K = F + 3824
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	*(*int32)(unsafe.Add(a, uint32(H))) = u
b:
	ar = Fn2470(m, b, t)
	a = m.M
	v = ar
	goto e
g:
	Fn4147(m, 16960608, 3121)
	a = m.M
	v = -1
	goto e
u:
	Fn11406(m, h+4)
	a = m.M
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(r))) = 19765396
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(S)
	goto v
}
func Fn8804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, o, p, d, q, g, h, e, r, s, t, u, f int32
	var c, v, w, i int32
	var j int64
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if 50 < uint32(l2) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+8)
	l = Fn8682(m, l0, 19618064, 16780778, b+32)
	a = m.M
	i = l
e:
	m.G0 = b + 48
	return i
d:
	n = int32(*(*int8)(unsafe.Add(a, uint32(l1)+25)))
	if n <= -65 {
		goto f
	}
	g = 25
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	h = l2 + -24
	e = l1 + h
	r = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if r <= -65 {
		goto g
	}
	f = 0
a:
	c = f + h
h:
	if uint32(c) < uint32(l2) {
		goto i
	}
	if l2 == c {
		goto b
	}
j:
	Fn11158(m, l1, l2, c, l2, 19578152)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11158(m, l1, l2, 0, d, 19578136)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = int32(*(*int8)(unsafe.Add(a, uint32(l1)+24)))
	if !(o <= -65) {
		g = 24
		goto c
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(l1)+23)))
	if -65 < p {
		goto l
	}
	d = 22
m:
	q = int32(*(*int8)(unsafe.Add(a, uint32(l1+d))))
	if q <= -65 {
		goto k
	}
	g = d
	goto c
l:
	d = 23
	goto m
g:
	s = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if !(s <= -65) {
		f = 1
		goto a
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if !(t <= -65) {
		f = 2
		goto a
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	if !(-64 <= u) {
		c = l2 + -20
		goto h
	}
	f = 3
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2 - c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1 + c
	j = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j | base.I64_extend_i32_u(b+24)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j | base.I64_extend_i32_u(b+16)
	w = Fn8682(m, l0, 19618064, 16777348, b+32)
	a = m.M
	i = w
	goto e
i:
	v = int32(*(*int8)(unsafe.Add(a, uint32(l1+c))))
	if v < -64 {
		goto j
	}
	goto b
	goto b
}
func Fn8839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, e, R, w, c, S, d, T, o, h, p, q, x, y, z, r int32
	var A, U, B, s, t, u, C, D, i, E, F, G, H, V, W, I int32
	var j, X, Y, Z, aa, f, J, K, ab, ac, ad, ae, k, L, af, N int32
	var b, ag, O, g, l, P, n, v int32
	var ah, ai, aj, ak, al, am, an, ao int64
	Q = m.G0
	e = Q - 48
	m.G0 = e
	R = m.G0
	w = 32
	c = R - w
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 16999558
	*(*int32)(unsafe.Add(a, uint32(c))) = 16999566
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	S = *(*int32)(unsafe.Add(a, _consts[101]))
	d = Fn867(m, S, 16835669, c)
	a = m.M
	m.G0 = c + w
	if d == 0 {
		goto h
	}
	T = 0
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, _consts[101]))
	if o == h {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if p != 0 {
		goto i
	}
	q = o
j:
	if q != h {
		goto k
	}
	t = 1
c:
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[101]))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
l:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
m:
	i = Fn12723(m, 8)
	a = m.M
	if i == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(G)
	v = H
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = e + 48
	return
n:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = e + 8
	al = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	v = 1
	goto e
o:
	O = 8
	g = e + O
	l = Fn12722(m, O)
	a = m.M
	if l != 0 {
		goto p
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	k = e + 8
	L = 0
	af = m.G0
	N = 48
	b = af - N
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(L)
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ag)
	Fn11411(m, b+36, b+47)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = ak
	m.G0 = b + N
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	v = T
	goto e
h:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	I = W + 88
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = V
	if j == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Y = *(*int32)(unsafe.Add(a, _consts[98]))
	if Y == 2 {
		goto r
	}
	Z = 0
	aa = m.G0
	f = aa - 16
	m.G0 = f
	J = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = Z
	K = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 47
	ab = *(*int32)(unsafe.Add(a, _consts[98]))
	if ab != 2 {
		goto s
	}
	Fn4273(m, K)
	a = m.M
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = J
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if ad == ac {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = f + 16
r:
	ae = *(*int32)(unsafe.Add(a, _consts[100]))
	if X != ae {
		goto q
	}
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = s
	goto c
i:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if z < 1 {
		s = y
		goto a
	}
	r = p + 16
	A = z
t:
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if U == h {
		goto u
	}
	B = A + -1
	if B == 0 {
		s = y
		goto a
	}
	r = r + 4
	A = B
	goto t
v:
	s = base.B2i32(h == 20217688)
	goto a
k:
	x = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if x != 0 {
		q = x
		goto j
	}
	goto v
u:
	t = 1
	goto c
s:
	Fn11406(m, f+4)
	a = m.M
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(P)
	goto f
}
func Fn8892(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, b, j, E, F, G, H, e, k, p, I, q, r, s, t, u int32
	var v, J, l, n, w, x, y, K, L, d, f, z, g, N, A, B int32
	var O, P, h, Q, i, R, S, T, o, U, c int32
	var V, W, C int64
	_, _ = I, R
	D = m.G0
	b = D - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[97]))
	if j <= -1 {
		goto e
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = j + 1
	F = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if F == E {
		goto f
	}
	G = 0
	H = m.G0
	e = H - 16
	m.G0 = e
	k = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if k == 1 {
		goto g
	}
	p = k
h:
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(p)
	if k != 1 {
		goto a
	}
	I = 0
	q = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	r = 1
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(q)
	if q == r {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[103]))
	if t == s {
		goto j
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[104]))
	J = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, _consts[105])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[103])) = u
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(u)
	l = s
k:
	n = *(*int32)(unsafe.Add(a, uint32(v+l)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	if x != 0 {
		goto c
	}
	Fn2144(m, n)
	a = m.M
c:
	y = l + 4
	if t<<2 != y {
		l = y
		goto k
	}
	if J == 0 {
		goto a
	}
	Fn12725(m, v)
	a = m.M
a:
	m.G0 = e + 16
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	d = L
l:
	if d == -1 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if f == d {
		goto n
	}
	z = f
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = z
	if f != d {
		d = f
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	if g == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 2
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = N + -1
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < A {
		i = l0
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	if B != 0 {
		i = l0
		goto b
	}
	Fn2144(m, l0)
	a = m.M
	i = l0
b:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = S + -1
	m.G0 = b + 48
	return i
p:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	C = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(C)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(C)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = m.G0
	o = T - 16
	m.G0 = o
	if j != -1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, o+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	p = G
	goto h
j:
	K = 0
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(K)
	goto a
i:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	O = Fn8815(m, b+28, 19766285, 24)
	a = m.M
	if O != 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	h = Fn12723(m, 12)
	a = m.M
	if h == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	W = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h))) = W
	Fn8567(m, h, 12, 4657)
	a = m.M
	i = 0
	goto b
n:
	z = d + 1
	goto o
r:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8897(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, c, v, k, l, w, x, y, g, z, b, n, A, B, C, h int32
	var o, p, D, d, E, q, r, i, s, t, j, F, e, G, f int32
	var H, I, J, K, L, N, O, P int64
	u = m.G0
	c = u - 80
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if v != 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1 + 24
a:
	m.G0 = c + 80
	return
f:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l == k {
		b = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn8841(m, c, l, w, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&1 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = c + 8
	H = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	goto a
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n == 0 {
		d = k
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn8841(m, c+40, n, A, B)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if C&1 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	h = c + 48
	L = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	if b == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = z
	goto d
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if E != 1 {
		goto i
	}
	if b == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	i = l1 + 24
	if d == 0 {
		f = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		f = i
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		f = i
		goto b
	}
	Fn2144(m, d)
	a = m.M
	f = i
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(c)+44))
	d = D
	goto e
i:
	j = l1 + 20
	F = m.G0
	e = F - 16
	m.G0 = e
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if G != 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1 + 24
	Fn9621(m, e+4)
	a = m.M
	Fn8594(m, 19576004, 29, 19576020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f = l1 + 24
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	m.G0 = e + 16
	goto k
}
func Fn8924(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, D, c, E, d, l, F, G, p, H, I, J, q, K, L, N int32
	var O, g, P, Q, i, b, R, h, r, s, S, n, t, T, u, U int32
	var V, v, j, w, W, f, X, o, x, k, Y, Z, y, aa, e, ab int32
	var z int32
	var A, B, ac, ad int64
	_ = T
	C = 0
	D = m.G0
	c = D - 32
	m.G0 = c
	E = m.G0
	d = E - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, _consts[97]))
	if C < l {
		goto e
	}
	if l == -1 {
		goto f
	}
	F = Fn4712(m)
	a = m.M
	G = 0
	p = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if F == G {
		goto g
	}
	if p&255 == 3 {
		goto h
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(H)
	Fn11401(m, d+14)
	a = m.M
h:
	I = Fn4710(m)
	a = m.M
	if I != 0 {
		goto i
	}
j:
	O = Fn11403(m)
	a = m.M
	g = O
a:
	m.G0 = d + 16
	Fn8799(m, c+4, l1)
	a = m.M
	if g == 2 {
		goto k
	}
	P = 0
	Q = m.G0
	i = Q - 16
	m.G0 = i
	b = *(*int32)(unsafe.Add(a, _consts[107]))
	if b == P {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	if b != R {
		goto m
	}
	h = b + 100
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	Fn4760(m, b)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S + -1
	n = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = n
	*(*int32)(unsafe.Add(a, _consts[12])) = n
	Fn4763(m, b, 1, n)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if b != t+114856 {
		goto o
	}
	base.MemoryCopy(m, b, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(t+3700))) = b
b:
	m.G0 = i + 16
k:
	u = -1
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[97]))
	v = V + u
	*(*int32)(unsafe.Add(a, _consts[97])) = v
	j = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if j == U {
		goto c
	}
	if 0 < v {
		goto p
	}
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8594(m, 19764260, 127, 19764324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if p&255 == 3 {
		goto j
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(L)
	Fn11402(m, d+15)
	a = m.M
	N = Fn11403(m)
	a = m.M
	g = N
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, d, 19764244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = l + 1
	q = 2
	K = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if K == J {
		g = q
		goto a
	}
	Fn8563(m)
	a = m.M
	g = q
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	Fn4738(m, 16915629, 16901368, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn4734(m, 16915629, 16955872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if g != 1 {
		goto b
	}
	T = Fn4272(m)
	a = m.M
	goto b
o:
	Fn2361(m, b)
	a = m.M
	goto b
c:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if W != -1 {
		goto q
	}
	x = u
	B = 0
r:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if k == 0 {
		goto d
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[97]))
	if Y < Z {
		goto s
	}
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
	goto c
d:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aa
	ac = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac
	e = Fn12723(m, 32)
	a = m.M
	if e == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	ad = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19591168
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(z)
	m.G0 = c + 32
	return
u:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f != 0 {
		goto v
	}
	A = 1
w:
	x = f
	B = base.I64_extend_i32_u(f)<<32 | A
	goto r
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	o = Fn12723(m, f)
	a = m.M
	if o == 0 {
		goto u
	}
	if f == 0 {
		goto x
	}
	base.MemoryCopy(m, o, X, f)
x:
	A = base.I64_extend_i32_u(o)
	goto w
s:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
	goto d
t:
	Fn11121(m, 32, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8989(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var an, d, e, G, C, ao, f, D, ap, aq, ar, H, I, i, as, J int32
	var K, at, L, au, N, O, av, P, Q, R, aw, o, S, T, U, s int32
	var t, p, ax, V, ay, az, W, j, aA, aB, aC, aD, k, X, Y, aE int32
	var aF, aG, aH, u, Z, aI, aa, b, aJ, l, v, ab, w, ac, ad, x int32
	var aK, aL, n, g, E, aM, c, aN, aO, q, aP, y, ae, af, ag, h int32
	var r, z, aQ, aR, aS, A, ah, ai, aj, B, ak, al, am, F int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	_ = av
	an = m.G0
	d = an - 64
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	C = d + 12
	ao = m.G0
	f = ao - 16
	m.G0 = f
	D = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if D == 20193232 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if ap&536870912 != 0 {
		goto a
	}
	aq = Fn2627(m, D, 20193232)
	a = m.M
	if aq != 0 {
		goto a
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	p = -1
f:
	m.G0 = f + 16
	if p < 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p != 0 {
		goto q
	}
	V = 0
r:
	w = V
g:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto h
	}
	Fn2144(m, e)
	a = m.M
h:
	if -1 < p {
		goto s
	}
	x = d + 24
	aX = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	F = 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = d + 64
	return
p:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	W = az + 88
	j = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ay
	if j == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aB = *(*int32)(unsafe.Add(a, _consts[98]))
	if aB == 2 {
		goto u
	}
	aC = 0
	aD = m.G0
	k = aD - 16
	m.G0 = k
	X = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = aC
	Y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d + 63
	aE = *(*int32)(unsafe.Add(a, _consts[98]))
	if aE != 2 {
		goto v
	}
	Fn4273(m, Y)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = X
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if aG == aF {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = k + 16
u:
	aH = *(*int32)(unsafe.Add(a, _consts[100]))
	if aA == aH {
		goto w
	}
	u = d + 24
	Z = 0
	aI = m.G0
	aa = 48
	b = aI - aa
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(Z)
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aJ)
	Fn11411(m, b+36, b+47)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = aW
	m.G0 = b + aa
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 1
	w = j
	goto g
a:
	ar = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ar != 20225472 {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if H != -1 {
		R = H
		goto k
	}
x:
	I = Fn2165(m, e)
	a = m.M
	if I != -1 {
		R = I
		goto k
	}
	i = Fn4125(m)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(i+4)))
	J = *(*int32)(unsafe.Add(a, _consts[15]))
	if as == J {
		goto y
	}
	Fn4105(m, i)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	p = -1
	goto f
k:
	aw = Fn1781(m, l2, e, R, f+12)
	a = m.M
	if aw != -3 {
		goto z
	}
	s = 0
	t = -1
c:
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	p = t
	goto f
y:
	K = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if K != 20193232 {
		goto A
	}
	N = 17036955
	O = J
B:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	av = Fn4103(m, O, N, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
	goto b
A:
	at = Fn2627(m, K, 20193232)
	a = m.M
	if at != 0 {
		goto C
	}
	L = 17036996
D:
	au = *(*int32)(unsafe.Add(a, _consts[15]))
	N = L
	O = au
	goto B
C:
	L = 17036955
	goto D
z:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == 0 {
		S = 0
		s = S
		t = S
		goto c
	}
	T = 1
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		s = o
		t = T
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = U + 1
	s = o
	t = T
	goto c
q:
	V = ax
	goto r
w:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	l = d + 24
	v = Fn12722(m, 8)
	a = m.M
	if v != 0 {
		goto E
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn11406(m, k+4)
	a = m.M
	goto j
F:
	w = j
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(v))) = 19765396
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ab)
	goto F
s:
	if w == 0 {
		goto G
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = aL
	g = w
	E = aK << 4
H:
	if E == 0 {
		goto I
	}
	aM = m.G0
	c = aM - 96
	m.G0 = c
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if aO&16 != 0 {
		B = 0
		goto l
	}
	q = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < q {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = q + 1
	if q == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = q
	if q != 0 {
		goto d
	}
	Fn2144(m, 20225472)
	a = m.M
d:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	switch aP {
	default:
	case 1:
		goto J
	case 2:
		goto K
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ae {
		h = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ae + 1
	h = y
e:
	r = Fn504(m, g, h)
	a = m.M
	if r == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	ah = 0
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto m
	}
	Fn2144(m, h)
	a = m.M
m:
	if r != 0 {
		B = r
		goto l
	}
	Fn8816(m, c+8)
	a = m.M
	B = r
l:
	m.G0 = c + 96
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto n
	}
	Fn2144(m, g)
	a = m.M
n:
	if B != 0 {
		n = n + 16
		g = B
		E = E + -16
		goto H
	}
G:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = am
	F = am
	goto i
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	F = 0
	goto i
N:
	Fn8570(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(n)+4)))
	ag = Fn1669(m, 0-a2)
	a = m.M
	if ag == 0 {
		goto O
	}
	h = ag
	goto e
J:
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(n)+4)))
	af = Fn1650(m, a1)
	a = m.M
	if af != 0 {
		h = af
		goto e
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	z = Fn4125(m)
	a = m.M
	if z == 0 {
		goto P
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aR = *(*int32)(unsafe.Add(a, _consts[98]))
	if aR == 2 {
		goto Q
	}
	Fn8564(m, c+95)
	a = m.M
Q:
	aS = *(*int32)(unsafe.Add(a, _consts[100]))
	if aQ == aS {
		goto N
	}
	Fn8565(m, c+56, z)
	a = m.M
R:
	A = c + 56
	a3 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a6
	ah = 1
	goto M
P:
	Fn8566(m, c+56)
	a = m.M
	goto R
}
func Fn9191(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, f, g, y, z, A, B, o, h, C, D, E, F, e int32
	var p, q, G, H, I, J, i, r, K, s, c, L, j, l, N, O int32
	var k, P, t, u, Q, d, n int32
	var R, S, T, U, V, W, X, Y, Z, aa, v int64
	w = m.G0
	b = w - 96
	m.G0 = b
	x = m.G0
	f = x - 16
	m.G0 = f
	g = Fn1653(m, l1, f+12)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, z, 16900847)
	a = m.M
d:
	m.G0 = f + 16
	if g != -1 {
		goto e
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	o = B + 88
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	if h != 0 {
		goto f
	}
	l = 19642038
a:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 64
	N = Fn8815(m, b+76, l, 38)
	a = m.M
	if N != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	Z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	k = Fn12723(m, 12)
	a = m.M
	if k == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aa
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(t)
	n = u
b:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	m.G0 = b + 96
	return
h:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Q = m.G0
	d = Q - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 95
	v = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(v)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(v)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(g)
	n = 0
	goto b
j:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 0 <= g {
		goto k
	}
	l = 19642038
	goto a
f:
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = *(*int32)(unsafe.Add(a, _consts[98]))
	if D == 2 {
		goto l
	}
	E = 0
	F = m.G0
	e = F - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = E
	q = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 95
	G = *(*int32)(unsafe.Add(a, _consts[98]))
	if G != 2 {
		goto m
	}
	Fn4273(m, q)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = p
	I = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if I == H {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = e + 16
l:
	J = *(*int32)(unsafe.Add(a, _consts[100]))
	if C == J {
		goto j
	}
	i = b + 32
	r = 0
	K = m.G0
	s = 48
	c = K - s
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(r)
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(L)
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
	m.G0 = c + s
	j = b + 32
	V = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	n = 1
	goto b
m:
	Fn11406(m, e+4)
	a = m.M
	goto c
k:
	if uint32(g) <= 255 {
		goto i
	}
	l = 19642000
	goto a
}
func Fn9193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, f, g, y, z, A, B, o, h, C, D, E, F, e int32
	var p, q, G, H, I, J, i, r, K, s, c, L, j, l, N, O int32
	var k, P, t, u, Q, d, n int32
	var R, S, T, U, V, W, X, Y, Z, aa, v int64
	w = m.G0
	b = w - 96
	m.G0 = b
	x = m.G0
	f = x - 16
	m.G0 = f
	g = Fn1653(m, l1, f+12)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, z, 16900847)
	a = m.M
d:
	m.G0 = f + 16
	if g != -1 {
		goto e
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	o = B + 88
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	if h != 0 {
		goto f
	}
	l = 19642038
a:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 64
	N = Fn8815(m, b+76, l, 38)
	a = m.M
	if N != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	Z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	k = Fn12723(m, 12)
	a = m.M
	if k == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aa
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(t)
	n = u
b:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(n)
	m.G0 = b + 96
	return
h:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Q = m.G0
	d = Q - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 95
	v = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(v)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(v)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(g)
	n = 0
	goto b
j:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 0 <= g {
		goto k
	}
	l = 19642038
	goto a
f:
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = *(*int32)(unsafe.Add(a, _consts[98]))
	if D == 2 {
		goto l
	}
	E = 0
	F = m.G0
	e = F - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = E
	q = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 95
	G = *(*int32)(unsafe.Add(a, _consts[98]))
	if G != 2 {
		goto m
	}
	Fn4273(m, q)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = p
	I = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if I == H {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = e + 16
l:
	J = *(*int32)(unsafe.Add(a, _consts[100]))
	if C == J {
		goto j
	}
	i = b + 32
	r = 0
	K = m.G0
	s = 48
	c = K - s
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(r)
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(L)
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
	m.G0 = c + s
	j = b + 32
	V = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	n = 1
	goto b
m:
	Fn11406(m, e+4)
	a = m.M
	goto c
k:
	if uint32(g) <= 65535 {
		goto i
	}
	l = 19642000
	goto a
}
func Fn9293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, f, d, g, e, l, q, n, r, h, s, t, u, i, v int32
	var w, o, x, j, y, z, A, B, C, k, D, E, F, G, H, c int32
	p = m.G0
	b = p - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19613817, 8)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if q == 3 {
		goto c
	}
	n = 1
	if l != 0 {
		c = n
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if r&128 != 0 {
		goto d
	}
	h = 1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, h)
	a = m.M
	if s != 0 {
		c = h
		goto a
	}
	t = Fn8682(m, d, g, 19613825, 17)
	a = m.M
	if t == 0 {
		goto b
	}
	c = h
a:
	m.G0 = b + 16
	return c
b:
	H = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = H
	goto a
c:
	o = 1
	if l != 0 {
		c = o
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if x&128 != 0 {
		goto e
	}
	j = 1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, j)
	a = m.M
	if y != 0 {
		c = j
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = Fn9162(m, z, A, d, g)
	a = m.M
	if B == 0 {
		goto b
	}
	c = j
	goto a
d:
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if u != 0 {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	v = Fn8682(m, b, 19630584, 19613825, 17)
	a = m.M
	if v != 0 {
		c = i
		goto a
	}
	w = Fn9216(m, b, 19630309, 2)
	a = m.M
	if w == 0 {
		goto b
	}
	c = i
	goto a
e:
	C = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if C != 0 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = Fn9162(m, D, E, b, 19630584)
	a = m.M
	if F != 0 {
		c = k
		goto a
	}
	G = Fn9216(m, b, 19630309, 2)
	a = m.M
	if G != 0 {
		c = k
		goto a
	}
	goto b
	goto b
}
func Fn9487(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, n, o, p, y, c, g, q, r, b, z, A, s, B, h int32
	var e, t, u, C, d, i, v, D, E, F, w, x, j, k int32
	var G int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(l) < uint32(o) {
		goto d
	}
	p = o
e:
	if uint32(p) <= uint32(f) {
		k = 0
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = *(*int32)(unsafe.Add(a, uint32(y+f<<2)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		r = g
		goto f
	}
	q = g + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	r = q
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if A&16 != 0 {
		k = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < s {
		h = r
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = s + 1
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	h = B
g:
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	e = Fn12723(m, 8)
	a = m.M
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	G = *(*int64)(unsafe.Add(a, uint32(b)))
	if G == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v == 0 {
		goto k
	}
	m.T0[v].(func(*base.Module, int32))(m, i)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D != 0 {
		Fn12726(m, i)
		a = m.M
	}
a:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	k = j
b:
	return k
i:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = l
	goto e
j:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[97]))
	if !(E < F) {
		Fn8601(m, d)
		a = m.M
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
}
func Fn9553(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, i, j, C, b, D, f, E, s, k, g, h, l, t, u, v int32
	var w, x, F, c, n, y, o, z, p, q, r, d, e int32
	var A int64
	_ = D
	B = m.G0
	i = 16
	j = B - i
	m.G0 = j
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	D = base.B2i32(uint32(i) < uint32(b))
	if uint32(i) < uint32(b) {
		goto e
	}
	f = b
f:
	if uint32(l2) < uint32(f) {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l1 + 4
	if uint32(i) < uint32(b) {
		goto h
	}
	k = s
i:
	if uint32(i) < uint32(b) {
		goto j
	}
	g = 16
k:
	if uint32(l2) < 17 {
		goto l
	}
	if b == l2 {
		p = -1
		goto b
	}
	h = l2 << 3
	l = 0
	if uint32(l2) <= 536870911 {
		goto m
	}
	d = l
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = j + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = -1
	e = r
	goto a
g:
	Fn8594(m, 19759952, 65, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = C
	goto f
h:
	k = E
	goto i
j:
	g = b
	goto k
b:
	d = p
	e = g
	goto a
n:
	Fn12726(m, k)
	a = m.M
	p = t
	goto b
m:
	if uint32(h) <= 2147483644 {
		goto o
	}
	d = l
	e = h
	goto a
l:
	t = -1
	if uint32(b) < 17 {
		p = t
		goto b
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	v = f << 3
	if v == u {
		goto p
	}
	base.MemoryCopy(m, s, k, v)
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = f
	w = g << 3
	if 536870911 < uint32(b) {
		goto q
	}
	if uint32(w) < 2147483645 {
		goto n
	}
q:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	x = 8
	F = m.G0
	c = F - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19575720
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j + x
	A = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(A)%64) | base.I64_extend_i32_u(c+x)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(A)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if uint32(b) < 17 {
		goto r
	}
	n = g << 3
	if 536870911 < uint32(b) {
		d = l
		e = n
		goto a
	}
	if 2147483645 <= uint32(n) {
		d = l
		e = n
		goto a
	}
	y = Fn12728(m, k, h)
	a = m.M
	if y == 0 {
		goto d
	}
	q = y
	r = n
	goto c
s:
	z = f << 3
	if z == 0 {
		q = o
		r = g
		goto c
	}
	base.MemoryCopy(m, o, k, z)
	q = o
	r = g
	goto c
d:
	d = 4
	e = h
	goto a
r:
	o = Fn12723(m, h)
	a = m.M
	if o != 0 {
		goto s
	}
	goto d
	goto d
}
func Fn9584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, C, k, e, D, l, f, c, E, n, o, i, p, F, g, q int32
	var G, d, h, r, s, t, u, v, w, x, y, z, A, H, b, I int32
	var j int32
	_ = B
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = k
f:
	D = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if D != 4739 {
		goto g
	}
	l = e
h:
	f = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if f != 0 {
		goto i
	}
	n = 0
	o = 4739
j:
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if n != 0 {
		g = i
		goto b
	}
	if i == 0 {
		p = o
		goto c
	}
	g = i
b:
	if g != 0 {
		j = g
		goto d
	}
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	d = G
k:
	if d != -1 {
		goto l
	}
	j = 0
d:
	*(*int32)(unsafe.Add(a, _consts[97])) = C
	return j
g:
	q = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if q != 0 {
		e = q
		goto f
	}
	goto e
c:
	F = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	g = F
	goto b
m:
	if c == 0 {
		goto e
	}
	p = c
	goto c
n:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if E&2 != 0 {
		goto m
	}
	n = base.B2i32(c == 0)
	o = c
	goto j
i:
	c = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if c == 4739 {
		l = f
		goto h
	}
	goto n
o:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if s == 0 {
		goto p
	}
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	if t != 0 {
		b = t
		goto a
	}
p:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if u == 0 {
		goto q
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		b = v
		goto a
	}
q:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if w == 0 {
		goto r
	}
	x = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, w, l2)
	a = m.M
	if x != 0 {
		b = x
		goto a
	}
r:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if y == 0 {
		goto s
	}
	z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, y, l2)
	a = m.M
	if z != 0 {
		b = z
		goto a
	}
s:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if A != 0 {
		goto t
	}
	b = 0
a:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = I + -1
	j = b
	goto d
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if h == d {
		goto u
	}
	r = h
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = r
	if h != d {
		d = h
		goto k
	}
	goto o
u:
	r = d + 1
	goto v
t:
	H = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, A, l2)
	a = m.M
	b = H
	goto a
}
func Fn9884(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, o, b, d, f, e, p, k, g, q, r, s, h, t, u, l int32
	var v, w, x, y, z, A, i, B, C, D, c int32
	var n int64
	j = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, j)
	a = m.M
	if p == j {
		goto d
	}
	c = 1
a:
	m.G0 = b + 32
	return c
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k&8388608 != 0 {
		goto e
	}
	g = 1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, g)
	a = m.M
	if q != 0 {
		c = g
		goto a
	}
	r = Fn9885(m, l0, l1)
	a = m.M
	if r == 0 {
		l = k
		goto b
	}
	c = g
	goto a
b:
	if l&8388608 != 0 {
		goto f
	}
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19774836, 2)
	a = m.M
	if v == 0 {
		goto g
	}
	c = 1
	goto a
e:
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if s != 0 {
		c = 1
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	t = Fn9885(m, l0, b+16)
	a = m.M
	if t != 0 {
		c = h
		goto a
	}
	u = Fn9216(m, b, 19630309, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	l = base.I32_wrap_i64(n)
	goto b
c:
	D = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = D
	goto a
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b
	B = Fn9162(m, A, z, b+16, 19630584)
	a = m.M
	if B != 0 {
		c = i
		goto a
	}
	C = Fn9216(m, b+16, 19630309, 2)
	a = m.M
	if C != 0 {
		c = i
		goto a
	}
	goto c
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = Fn9162(m, w, x, d, f)
	a = m.M
	if y == 0 {
		goto c
	}
	c = 1
	goto a
}
func Fn9956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, d, f, e, k, p, l, q, g, r, s, t, h, u, v int32
	var n, w, i, x, y, z, A, B, j, C, D, E, F, G, c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19613817, 8)
	a = m.M
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if p == 3 {
		goto c
	}
	l = 1
	if k != 0 {
		c = l
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto d
	}
	g = 1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, g)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	s = Fn8682(m, d, f, 19613825, 17)
	a = m.M
	if s == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 16
	return c
b:
	G = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = G
	goto a
c:
	n = 1
	if k != 0 {
		c = n
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if w&128 != 0 {
		goto e
	}
	i = 1
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, i)
	a = m.M
	if x != 0 {
		c = i
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = Fn9162(m, y, z, d, f)
	a = m.M
	if A == 0 {
		goto b
	}
	c = i
	goto a
d:
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if t != 0 {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	u = Fn8682(m, b, 19630584, 19613825, 17)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	v = Fn9216(m, b, 19630309, 2)
	a = m.M
	if v == 0 {
		goto b
	}
	c = h
	goto a
e:
	B = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if B != 0 {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = Fn9162(m, C, D, b, 19630584)
	a = m.M
	if E != 0 {
		c = j
		goto a
	}
	F = Fn9216(m, b, 19630309, 2)
	a = m.M
	if F != 0 {
		c = j
		goto a
	}
	goto b
	goto b
}
func Fn10115(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, n, D, E, c, o, p, F, G, H, I, q int32
	var J, K, L, i, d, e, r, N, j, g, O, P, Q, R, k, s int32
	var t, h, u, S, f, T, U, V, W, X, Y, Z, aa, ab, v, w int32
	var ac, ad, x, y, l int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	_ = A
	z = m.G0
	b = z - 144
	m.G0 = b
	if l1 == 0 {
		goto g
	}
	A = 0
	ae = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	B = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 143
	if B == 2 {
		q = 20505444
		goto h
	}
	C = 20505440
	n = b + 84
	D = 0
	E = m.G0
	c = E - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = D
	p = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	F = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	af = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = af
	G = *(*int32)(unsafe.Add(a, _consts[109]))
	if G != 2 {
		goto i
	}
	Fn4273(m, p)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = o
	I = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if I == H {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = c + 32
	q = 20505444
h:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn9339(m, b, J, K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L == 0 {
		goto j
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
k:
	l = 1
e:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	m.G0 = b + 144
	return
g:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(y)
	l = y
	goto e
i:
	Fn8670(m, C, c+8)
	a = m.M
	goto d
j:
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d == i {
		x = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e = Fn3114(m, d, b)
	a = m.M
	if e != 0 {
		goto m
	}
	r = b + 104
	N = m.G0
	j = N - 16
	m.G0 = j
	g = Fn4125(m)
	a = m.M
	if g == 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, _consts[98]))
	if P == 2 {
		goto o
	}
	Fn8564(m, j+15)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, _consts[100]))
	if O == Q {
		goto p
	}
	Fn8565(m, r, g)
	a = m.M
q:
	m.G0 = j + 16
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(R)
	ak = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	k = b + 112
	al = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t == 0 {
		goto f
	}
a:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if ac != 0 {
		goto r
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	x = ad
l:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(x)
	l = i
	goto e
r:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	goto k
f:
	Fn2144(m, d)
	a = m.M
	goto a
m:
	h = b + 40
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	S = m.G0
	f = S - 16
	m.G0 = f
	switch u + -3 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	case 3:
		goto u
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	Fn9351(m, b+48, 17051928, f+8)
	a = m.M
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aa)
c:
	m.G0 = f + 16
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto a
	}
	goto f
p:
	Fn8570(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8566(m, r)
	a = m.M
	goto q
v:
	ab = 512
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ab)
	goto c
s:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if (Y^25960|(Z^120))&65535 == 0 {
		goto v
	}
	goto b
u:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e+4))))
	if V^1702060386|(W^13366) != 0 {
		goto b
	}
	X = 256
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(X)
	goto c
t:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if T != 946238581 {
		goto b
	}
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(U)
	goto c
}
func Fn10171(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, e, S, o, p, q, r, s, t, d, h, T, u, U, i, j int32
	var v, V, w, x, y, z, A, k, l, W, B int32
	var C, D, E, F, c, f, G, g, H, n, I, J, K, L, X, N int64
	var O, P, Q, b int64
	_ = U
	R = m.G0
	e = R - 16
	m.G0 = e
	if 1 < uint32(l2) {
		goto g
	}
	if l2 != 0 {
		goto b
	}
	b = 0
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	m.G0 = e + 16
	return
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	u = T + -48
	if uint32(u&255) <= 9 {
		goto h
	}
	b = 0
	goto a
d:
	s = p
	t = 0
	d = q
	h = r
	goto c
b:
	p = l1
	q = l2 + -1
	r = l1 + 1
	goto d
g:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch S + -43 {
	case 0:
	default:
		goto b
	case 2:
		goto i
	}
	p = l1 + 1
	q = l2 + -2
	r = l1 + 2
	goto d
i:
	o = 1
	s = l1 + o
	t = o
	d = l2 + -2
	h = l1 + 2
	goto c
h:
	C = base.I64_extend_i32_u(u) & 255
	U = base.B2i32(17 < uint32(d))
	if 17 < uint32(d) {
		goto j
	}
	i = d
k:
	if i == 0 {
		F = C
		goto e
	}
	j = h
	v = i
	D = C
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	w = V + -48
	if uint32(w&255) <= 9 {
		goto m
	}
	b = 0
	goto a
e:
	if 17 < uint32(d) {
		goto n
	}
	y = 1
o:
	z = d + -18
	if uint32(d) < uint32(z) {
		goto p
	}
	A = z
q:
	k = A
	l = y
	c = F
r:
	if k == 0 {
		goto s
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	B = W + -48
	if uint32(B&255) <= 9 {
		goto t
	}
	b = 0
	goto a
j:
	i = 18
	goto k
u:
	F = E
	goto e
m:
	E = D*10 + base.I64_extend_i32_u(w)&255
	x = v + -1
	if x != 0 {
		j = j + 1
		v = x
		D = E
		goto l
	}
	goto u
n:
	y = h + 18
	goto o
p:
	A = 0
	goto q
s:
	if t != 0 {
		goto v
	}
	P = 0
	if P <= c {
		Q = c
		goto f
	}
	b = P
	goto a
t:
	f = 0
	G = 10
	g = 32
	H = int64(uint64(c) >> (uint(g) % 64))
	n = 4294967295
	I = c & n
	J = G * I
	K = int64(uint64(J)>>(uint(g)%64)) + G*H
	L = K&n + f*I
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = f*c + f + f*H + int64(uint64(K)>>(uint(g)%64)) + int64(uint64(L)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(e))) = L<<(uint(g)%64) | J&n
	X = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if X != 0 {
		b = f
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(e)))
	O = N + base.I64_extend_i32_u(B)&255
	if uint64(N) <= uint64(O) {
		k = k + -1
		l = l + 1
		c = O
		goto r
	}
	b = f
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	b = 1
	goto a
v:
	if 9223372036854775808 < uint64(c) {
		b = 0
		goto a
	}
	Q = 0 - c
	goto f
}
func Fn10176(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, e, s, t, u, v, w, V, x, y, z, A, B, W, C, n int32
	var D, E, F, d, X, Y, b, i, j, Z, aa, ab, h, o, ac, ad int32
	var k, ae, G, H, p, af, I, J, K, L, f, ag, g, q, N, ah int32
	var ai, aj, O, P, c int32
	var Q, R, S, r, T, ak, l, al, am, an, ao, ap, aq int64
	U = m.G0
	e = U - 48
	m.G0 = e
	s = 2
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t < 0 {
		goto e
	}
	u = s
f:
	switch u {
	default:
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	}
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if R == 1 {
		goto j
	}
	x = 2
k:
	if R == 0 {
		goto l
	}
	y = x
m:
	c = y
a:
	m.G0 = e + 48
	return c
i:
	d = e + 8
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = m.G0
	b = Y - 96
	m.G0 = b
	i = Fn1654(m, X)
	a = m.M
	if i != -1 {
		goto n
	}
	j = Fn4125(m)
	a = m.M
	if j != 0 {
		goto o
	}
	o = 19642038
c:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 64
	ac = Fn8815(m, b+76, o, 38)
	a = m.M
	if ac != 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	ap = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	k = Fn12722(m, 12)
	a = m.M
	if k == 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ae
	aq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aq
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k
	H = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(G)
	p = H
d:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(p)
	m.G0 = b + 96
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if af != 0 {
		goto r
	}
	I = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if J == I {
		goto s
	}
	K = 2
t:
	if J != 0 {
		goto u
	}
	L = 0
v:
	c = L
	goto a
b:
	c = 0
	goto a
w:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z == 0 {
		goto b
	}
	A = 2
	B = z << (uint(A) % 32)
	if uint32(B+-9) < 4294967291 {
		c = A
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = 3
	S = 0
	n = W
	D = (int32(uint32(B+-4)>>2) + 1) & C << (uint(C) % 32)
	r = S
	T = S
x:
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	l = ak<<(uint(r)%64) + T
	E = D + -8
	if E != 0 {
		n = n + 4
		D = E
		r = r + 32
		T = l
		goto x
	}
	if 255 < uint64(l) {
		c = 2
		goto a
	}
	if l == 0 {
		goto b
	}
	if l == 1 {
		goto y
	}
	F = 2
z:
	c = F
	goto a
h:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	switch V {
	default:
		c = s
		goto a
	case 1:
		goto b
	case 2:
		goto w
	}
g:
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if Q == 1 {
		goto A
	}
	v = 2
B:
	if Q == 0 {
		goto C
	}
	w = v
D:
	c = w
	goto a
e:
	u = t ^ -2147483648
	goto f
A:
	v = 1
	goto B
C:
	w = 0
	goto D
j:
	x = 1
	goto k
l:
	y = 0
	goto m
y:
	F = 1
	goto z
q:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8600(m, 20089860, 55, b+95, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(i)
	p = 0
	goto d
F:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if 0 <= i {
		goto G
	}
	o = 19642038
	goto c
o:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aa = *(*int32)(unsafe.Add(a, _consts[98]))
	if aa == 2 {
		goto H
	}
	Fn8564(m, b+95)
	a = m.M
H:
	ab = *(*int32)(unsafe.Add(a, _consts[100]))
	if Z == ab {
		goto F
	}
	h = b + 32
	Fn8565(m, h, j)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ao
	p = 1
	goto d
G:
	if uint32(i) <= 255 {
		goto E
	}
	o = 19642000
	goto c
r:
	f = 2
	ag = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ag == 0 {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+40))
	q = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if q == 0 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if N == 0 {
		goto J
	}
	m.T0[N].(func(*base.Module, int32))(m, q)
	a = m.M
J:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ah == 0 {
		c = f
		goto a
	}
	Fn12726(m, q)
	a = m.M
	c = f
	goto a
s:
	K = I
	goto t
u:
	L = K
	goto v
I:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[97]))
	if !(ai < aj) {
		Fn8601(m, g)
		a = m.M
		c = f
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		c = f
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		c = f
		goto a
	}
	Fn2144(m, g)
	a = m.M
	c = f
	goto a
}
func Fn10466(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, h, s, i, j, k, l, t, u, n, e, v, w, o, x int32
	var y, z, d, A, b, f, p, B, C, q, D, g int32
	var E, F, G, H, I, J, K, L, N, O, P, Q int64
	r = m.G0
	c = r - 48
	m.G0 = c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if t == 3 {
		o = 20514352
		goto b
	}
	u = m.G0
	n = 16
	e = u - n
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 19605080
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	Fn8573(m, c+8, 20514312, 4602, 19579843, 3, e+4)
	a = m.M
	m.G0 = e + n
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = w
b:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn8599(m, c+8, 20217688, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != 1 {
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if l != 0 {
		Fn12726(m, k)
		a = m.M
	}
	if uint32(h) < 2 {
		goto a
	}
	switch h + -2 {
	default:
	case 1:
		goto e
	}
	z = m.G0
	d = z - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 20103324
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 20103384
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = 16
	D = m.G0
	g = D - q
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(g))) = 19579843
	Fn11408(m, c+q)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8594(m, 16963262, g+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 48
	return
d:
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	f = l1 + 24
	K = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	p = l1 + 85
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+93)) = B
	C = *(*int32)(unsafe.Add(a, uint32(p)+3))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	goto a
e:
	if j == 0 {
		goto a
	}
	Fn12726(m, i)
	a = m.M
	goto a
	goto a
}
func Fn10547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, c, e, k, d, f int32
	var l, n, o, p, g, q, r, s, t, u, v, w, x, y, z, A int64
	var B, C int64
	h = m.G0
	b = h - 128
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn10249(m, l0, i+8, l2, l3)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == -1 {
	} else {
		l = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
		n = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
		o = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
		p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
		g = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
		if base.I32_wrap_i64(g) != 3 {
			u = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
			v = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
			w = *(*int64)(unsafe.Add(a, uint32(l0)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
			x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
			y = *(*int64)(unsafe.Add(a, uint32(l0)))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
			k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
			switch k {
			default:
			case 1:
				*(*int32)(unsafe.Add(a, uint32(l0))) = 2
				Fn9637(m, b+48)
				a = m.M
			case 2:
				Fn10456(m, b+88, l1, 0, l0, l3)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+92))
				f = *(*int32)(unsafe.Add(a, uint32(b)+88))
				if f == -1 {
					if d == 0 {
					} else {
						Fn9637(m, l0)
						a = m.M
						*(*int32)(unsafe.Add(a, uint32(l0))) = -1
						*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
					}
				} else {
					z = *(*int64)(unsafe.Add(a, uint32(b)+120))
					*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
					A = *(*int64)(unsafe.Add(a, uint32(b)+112))
					*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
					B = *(*int64)(unsafe.Add(a, uint32(b)+104))
					*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
					C = *(*int64)(unsafe.Add(a, uint32(b)+96))
					*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
					*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
					*(*int32)(unsafe.Add(a, uint32(l0))) = f
					Fn9637(m, b+48)
					a = m.M
				}
			}
		} else {
			Fn10456(m, b+88, l1, 0, l0, l3)
			a = m.M
			c = *(*int32)(unsafe.Add(a, uint32(b)+92))
			e = *(*int32)(unsafe.Add(a, uint32(b)+88))
			if e == -1 {
				if c == 0 {
				} else {
					Fn9637(m, l0)
					a = m.M
					*(*int32)(unsafe.Add(a, uint32(l0))) = -1
					*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
				}
			} else {
				q = *(*int64)(unsafe.Add(a, uint32(b)+120))
				*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
				r = *(*int64)(unsafe.Add(a, uint32(b)+112))
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
				s = *(*int64)(unsafe.Add(a, uint32(b)+104))
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
				t = *(*int64)(unsafe.Add(a, uint32(b)+96))
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
				*(*int32)(unsafe.Add(a, uint32(l0))) = e
				Fn9637(m, b+8)
				a = m.M
			}
		}
	}
	m.G0 = b + 128
	return
}
func Fn10559(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, s, t, c, u, d, e, f, o, b, p, v, g, h, i int32
	var j, q, k, r int32
	var w int64
	var x float64
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l < 0 {
		goto d
	}
	n = 3
e:
	switch n {
	default:
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483648
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8571(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8571(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
	if r < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	return
k:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
	if 0 <= q {
		goto m
	}
	goto a
j:
	o = -1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v != o {
		goto p
	}
	h = p
	i = o
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483643
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483644
	x = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = x
	return
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != 0 {
		goto q
	}
	f = 4
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483646
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483647
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(s)
	return
d:
	n = l ^ -2147483648
	goto e
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = c << 2
	e = Fn12723(m, d)
	a = m.M
	if e == 0 {
		goto o
	}
	if d == 0 {
		f = e
		goto c
	}
	base.MemoryCopy(m, e, u, d)
	f = e
	goto c
p:
	if b == 0 {
		h = 1
		i = 0
		goto b
	}
	g = Fn12723(m, b)
	a = m.M
	if g == 0 {
		goto n
	}
	if b == 0 {
		goto r
	}
	base.MemoryCopy(m, g, p, b)
r:
	h = g
	i = b
	goto b
}
func Fn10614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, C, k, e, D, l, f, c, E, n, o, i, p, F, g, q int32
	var G, d, h, r, s, t, H, u, I, v, w, x, y, z, A, J int32
	var b, K, j int32
	_ = B
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = k
f:
	D = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if D != 4902 {
		goto g
	}
	l = e
h:
	f = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if f != 0 {
		goto i
	}
	n = 0
	o = 4902
j:
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if n != 0 {
		g = i
		goto b
	}
	if i == 0 {
		p = o
		goto c
	}
	g = i
b:
	if g != 0 {
		j = g
		goto d
	}
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	d = G
k:
	if d != -1 {
		goto l
	}
	j = 0
d:
	*(*int32)(unsafe.Add(a, _consts[97])) = C
	return j
g:
	q = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if q != 0 {
		e = q
		goto f
	}
	goto e
c:
	F = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	g = F
	goto b
m:
	if c == 0 {
		goto e
	}
	p = c
	goto c
n:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if E&2 != 0 {
		goto m
	}
	n = base.B2i32(c == 0)
	o = c
	goto j
i:
	c = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if c == 4902 {
		l = f
		goto h
	}
	goto n
o:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if s == 0 {
		goto p
	}
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	if t != 0 {
		b = t
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
p:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I == 2 {
		b = 0
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if v == 0 {
		goto q
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if x == 0 {
		goto r
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
r:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if A == z {
		b = z
		goto a
	}
	J = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, A, l2)
	a = m.M
	b = J
a:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = K + -1
	j = b
	goto d
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if h == d {
		goto s
	}
	r = h
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = r
	if h != d {
		d = h
		goto k
	}
	goto o
s:
	r = d + 1
	goto t
}
func Fn10615(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, b, j, E, F, G, H, e, k, p, I, q, r, s, t, u int32
	var v, J, l, n, w, x, y, K, L, d, f, z, g, N, A, B int32
	var O, P, h, Q, i, R, S, T, o, U, c int32
	var V, W, C int64
	_, _ = I, R
	D = m.G0
	b = D - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[97]))
	if j <= -1 {
		goto e
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = j + 1
	F = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if F == E {
		goto f
	}
	G = 0
	H = m.G0
	e = H - 16
	m.G0 = e
	k = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if k == 1 {
		goto g
	}
	p = k
h:
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(p)
	if k != 1 {
		goto a
	}
	I = 0
	q = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	r = 1
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(q)
	if q == r {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[103]))
	if t == s {
		goto j
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[104]))
	J = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, _consts[105])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[103])) = u
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(u)
	l = s
k:
	n = *(*int32)(unsafe.Add(a, uint32(v+l)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	if x != 0 {
		goto c
	}
	Fn2144(m, n)
	a = m.M
c:
	y = l + 4
	if t<<2 != y {
		l = y
		goto k
	}
	if J == 0 {
		goto a
	}
	Fn12725(m, v)
	a = m.M
a:
	m.G0 = e + 16
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	d = L
l:
	if d == -1 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if f == d {
		goto n
	}
	z = f
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = z
	if f != d {
		d = f
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	if g == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 2
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = N + -1
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < A {
		i = l0
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	if B != 0 {
		i = l0
		goto b
	}
	Fn2144(m, l0)
	a = m.M
	i = l0
b:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = S + -1
	m.G0 = b + 48
	return i
p:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	C = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(C)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(C)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = m.G0
	o = T - 16
	m.G0 = o
	if j != -1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, o+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	p = G
	goto h
j:
	K = 0
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(K)
	goto a
i:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	O = Fn8815(m, b+28, 19766285, 24)
	a = m.M
	if O != 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	h = Fn12723(m, 12)
	a = m.M
	if h == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	W = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h))) = W
	Fn8567(m, h, 12, 4657)
	a = m.M
	i = 0
	goto b
n:
	z = d + 1
	goto o
r:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10638(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, d, e, h, w, j, i, k, l, x, f, b, c, n, y, z int32
	var o, p, q, r, s, g, A, t, u int32
	var B, C, D, E, F, G, H, I, J, K, L, N int64
	v = m.G0
	d = v - 48
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 29826162 <= uint32(e) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 0 {
		goto c
	}
	q = 0
	r = 8
d:
	if w != 0 {
		Fn12726(m, h)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = *(*int32)(unsafe.Add(a, _consts[97]))
	if s < A {
		goto e
	}
	Fn8601(m, g)
	a = m.M
a:
	m.G0 = d + 48
	return
f:
	Fn8571(m, 8, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = e * 72
	i = Fn12723(m, j)
	a = m.M
	if i == 0 {
		goto f
	}
	k = 56
	l = e * k
	x = base.I32_div_u_s(l+-56, k)
	f = d + 8
	b = i
	c = h
g:
	B = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = F
	n = 40
	y = *(*int32)(unsafe.Add(a, uint32(c+n)))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	G = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b+8))) = G
	H = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = H
	I = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b+n))) = I
	J = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = J
	K = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = K
	L = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = L
	z = *(*int32)(unsafe.Add(a, uint32(c+52)))
	*(*int32)(unsafe.Add(a, uint32(b+64))) = z
	o = 56
	N = *(*int64)(unsafe.Add(a, uint32(c+44)))
	*(*int64)(unsafe.Add(a, uint32(b+o))) = N
	p = c + o
	if p != h+l {
		b = b + 72
		c = p
		goto g
	}
	q = x + 1
	r = i
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
}
func Fn10666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var R, b, S, z, h, T, A, r, B, U, i, j, V, W, f, X int32
	var C, k, s, D, E, t, l, u, d, Y, n, o, Z, aa, g, ab int32
	var F, p, G, H, v, w, e, ac, ad, q, ae int32
	var af, ag, ah, ai, aj, c, I, J, x, K, y, L, N, O, P, Q int64
	var ak, al, am, an int64
	_, _ = X, ab
	R = m.G0
	b = R - 112
	m.G0 = b
	Fn10724(m, b, l2, l3)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S == -1 {
		goto g
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
d:
	m.G0 = b + 112
	return
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch T {
	default:
	case 1:
		goto h
	case 2:
		A = z
		goto e
	}
f:
	c = *(*int64)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h < 0 {
		goto i
	}
	B = 2
j:
	switch B {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		q = r
		goto a
	}
	if 1029 < uint64(c+5) {
		goto m
	}
	d = base.I32_wrap_i64(c)<<4 + 20252432
b:
	if d != 0 {
		q = d
		goto a
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(A)
	goto f
h:
	if z&255 != 0 {
		goto f
	}
	A = 0
	goto e
n:
	N = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = Q
	ak = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = P
	al = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = O
	am = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = N
	an = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = an
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ae
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	Fn8835(m, b+72, b+40)
	a = m.M
	if h != 0 {
		Fn12726(m, r)
		a = m.M
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac != 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q = ad
	goto a
k:
	if 1024 < uint64(c) {
		goto o
	}
	e = base.I32_wrap_i64(c)<<4 + 20252432
c:
	if e != 0 {
		q = e
		goto a
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	B = h ^ -2147483648
	goto j
m:
	if 2147483646 < uint64(c+1073741823) {
		goto p
	}
	U = 0
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	if j == U {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14]))) = W + -1
	Fn2197(m, j)
	a = m.M
	k = j
r:
	s = base.I32_wrap_i64(c)
	D = s >> 31
	*(*int32)(unsafe.Add(a, uint32(k+12))) = s ^ D - D
	E = 8
	*(*int32)(unsafe.Add(a, uint32(k+E))) = int32(uint32(s)>>30)&2 | E
	d = k
	goto b
p:
	I = c >> 63
	J = c ^ I - I
	if uint64(J) < 1152921504606846976 {
		goto s
	}
	t = 3
t:
	l = Fn1646(m, t)
	a = m.M
	if l != 0 {
		goto u
	}
	d = 0
	goto b
q:
	f = Fn2372(m, 16)
	a = m.M
	if f == 0 {
		X = Fn4137(m)
		a = m.M
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = C + 1
v:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	k = f
	goto r
u:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = t<<3 | base.I32_wrap_i64(int64(uint64(c)>>62))&2
	u = l + 12
	x = J
w:
	*(*int32)(unsafe.Add(a, uint32(u))) = base.I32_wrap_i64(x) & 1073741823
	K = int64(uint64(x) >> 30)
	if K != 0 {
		u = u + 4
		x = K
		goto w
	}
	d = l
	goto b
s:
	t = 2
	goto t
o:
	if 1073741823 < uint64(c) {
		goto x
	}
	Y = 0
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	if o == Y {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14]))) = aa + -1
	Fn2197(m, o)
	a = m.M
	p = o
z:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = base.I32_wrap_i64(c)
	G = 8
	*(*int32)(unsafe.Add(a, uint32(p+G))) = G
	e = p
	goto c
x:
	if uint64(c) < 1152921504606846976 {
		goto A
	}
	H = 3
B:
	v = Fn1646(m, H)
	a = m.M
	if v != 0 {
		goto C
	}
	e = 0
	goto c
y:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		ab = Fn4137(m)
		a = m.M
		e = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = F + 1
D:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	p = g
	goto z
C:
	y = c
	w = v + 12
E:
	*(*int32)(unsafe.Add(a, uint32(w))) = base.I32_wrap_i64(y) & 1073741823
	L = int64(uint64(y) >> 30)
	if L != 0 {
		y = L
		w = w + 4
		goto E
	}
	e = v
	goto c
A:
	H = 2
	goto B
}
func Fn10686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, c, q, j, k, r, s, d, t, e, g, b, f, h, l, i int32
	var n, u, o int32
	var v, w, x, y int64
	p = m.G0
	c = p - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn10728(m, c+8, q, l2, l3)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == -1 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
a:
	m.G0 = c + 48
	return
e:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8571(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if j == 0 {
		goto h
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[97]))
	if r < s {
		goto i
	}
	Fn8594(m, 19765812, 145, 19580544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		o = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	o = u
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	goto a
h:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto k
	}
	g = 1
b:
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		goto f
	}
	if l3 == 0 {
		h = 1
		goto c
	}
	f = Fn12723(m, l3)
	a = m.M
	if f == 0 {
		goto e
	}
	if l3 == 0 {
		h = f
		goto c
	}
	base.MemoryCopy(m, f, l2, l3)
	h = f
c:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483587
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = Fn12723(m, d)
	a = m.M
	if e == 0 {
		goto g
	}
	if d == 0 {
		g = e
		goto b
	}
	base.MemoryCopy(m, e, t, d)
	g = e
	goto b
}
func Fn10687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, d, v, w, x, c, h, i, y, j, z, k, A, l int32
	var B, n, C, D, o, e, f, g int32
	var E, F, G, H, I, J, p, q, r, s, K, L, N, O int64
	t = m.G0
	b = t - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19599473
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19599460
	u = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 95
	if u == 2 {
		goto b
	}
	d = b + 48
	v = 20539396
	w = 0
	x = m.G0
	c = x - 64
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = w
	i = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	E = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = E
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	j = 20539400
	z = *(*int32)(unsafe.Add(a, _consts[111]))
	if z != 2 {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	Fn4273(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[97])) = h
	A = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if A == k {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = c + 64
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if C != 1 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = s
	K = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = r
	L = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = q
	N = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = p
	O = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = O
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = D
c:
	m.G0 = b + 96
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o == 0 {
		goto f
	}
	Fn10592(m, l0, o+8, l2, l3, l4)
	a = m.M
	goto c
e:
	Fn8982(m, c+24, v, c)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if F == 1 {
		G = *(*int64)(unsafe.Add(a, uint32(c)+56))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = G
		H = *(*int64)(unsafe.Add(a, uint32(c)+48))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = H
		I = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = I
		J = *(*int64)(unsafe.Add(a, uint32(c)+32))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
		*(*int32)(unsafe.Add(a, uint32(d))) = 1
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	B = *(*int32)(unsafe.Add(a, _consts[112]))
	if B != 0 {
		goto g
	}
	n = l
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	goto a
g:
	n = j
	goto h
f:
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto i
	}
	if l3 == 0 {
		g = 1
		goto d
	}
	f = Fn12723(m, l3)
	a = m.M
	if f == 0 {
		goto j
	}
	if l3 == 0 {
		g = f
		goto d
	}
	base.MemoryCopy(m, f, l2, l3)
	g = f
d:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 2147483710
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
j:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, d, b, e, g, k, c, f, h, l int32
	var n, o, p, q, r, s, t, u, v, w int64
	_, _ = k, l
	i = 0
	j = m.G0
	d = j - 48
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(i)
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		goto c
	}
	if l2 == 0 {
		g = 1
		goto a
	}
	e = Fn12723(m, l2)
	a = m.M
	if e == 0 {
		goto d
	}
	if l2 == 0 {
		g = e
		goto a
	}
	base.MemoryCopy(m, e, l1, l2)
	g = e
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	k = 0
	n = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4294967296
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto e
	}
	if l2 == 0 {
		h = 1
		goto b
	}
	f = Fn12723(m, l2)
	a = m.M
	if f == 0 {
		goto f
	}
	if l2 == 0 {
		h = f
		goto b
	}
	base.MemoryCopy(m, f, l1, l2)
	h = f
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	l = 0
	s = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	t = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	u = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
	v = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
	w = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = w
	Fn9637(m, d+8)
	a = m.M
	m.G0 = d + 48
	return
f:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, c, e, k, d, f int32
	var l, n, o, p, g, q, r, s, t, u, v, w, x, y, z, A int64
	var B, C int64
	h = m.G0
	b = h - 128
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn10592(m, l0, i+8, l2, l3, l4)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == -1 {
	} else {
		l = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
		n = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
		o = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
		p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
		g = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
		if base.I32_wrap_i64(g) != 3 {
			u = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
			v = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
			w = *(*int64)(unsafe.Add(a, uint32(l0)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
			x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
			y = *(*int64)(unsafe.Add(a, uint32(l0)))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
			k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
			switch k {
			default:
			case 1:
				*(*int32)(unsafe.Add(a, uint32(l0))) = 2
				Fn9637(m, b+48)
				a = m.M
			case 2:
				Fn10456(m, b+88, l1, 0, l0, l4)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+92))
				f = *(*int32)(unsafe.Add(a, uint32(b)+88))
				if f == -1 {
					if d == 0 {
					} else {
						Fn9637(m, l0)
						a = m.M
						*(*int32)(unsafe.Add(a, uint32(l0))) = -1
						*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
					}
				} else {
					z = *(*int64)(unsafe.Add(a, uint32(b)+120))
					*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
					A = *(*int64)(unsafe.Add(a, uint32(b)+112))
					*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
					B = *(*int64)(unsafe.Add(a, uint32(b)+104))
					*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
					C = *(*int64)(unsafe.Add(a, uint32(b)+96))
					*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
					*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
					*(*int32)(unsafe.Add(a, uint32(l0))) = f
					Fn9637(m, b+48)
					a = m.M
				}
			}
		} else {
			Fn10456(m, b+88, l1, 0, l0, l4)
			a = m.M
			c = *(*int32)(unsafe.Add(a, uint32(b)+92))
			e = *(*int32)(unsafe.Add(a, uint32(b)+88))
			if e == -1 {
				if c == 0 {
				} else {
					Fn9637(m, l0)
					a = m.M
					*(*int32)(unsafe.Add(a, uint32(l0))) = -1
					*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
				}
			} else {
				q = *(*int64)(unsafe.Add(a, uint32(b)+120))
				*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
				r = *(*int64)(unsafe.Add(a, uint32(b)+112))
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
				s = *(*int64)(unsafe.Add(a, uint32(b)+104))
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
				t = *(*int64)(unsafe.Add(a, uint32(b)+96))
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
				*(*int32)(unsafe.Add(a, uint32(l0))) = e
				Fn9637(m, b+8)
				a = m.M
			}
		}
	}
	m.G0 = b + 128
	return
}
func Fn10755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, i, j, C, b, D, f, E, s, k, g, h, l, t, u, v int32
	var w, x, F, c, n, y, o, z, p, q, r, d, e int32
	var A int64
	_ = D
	B = m.G0
	i = 16
	j = B - i
	m.G0 = j
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	D = base.B2i32(uint32(i) < uint32(b))
	if uint32(i) < uint32(b) {
		goto e
	}
	f = b
f:
	if uint32(l2) < uint32(f) {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l1 + 4
	if uint32(i) < uint32(b) {
		goto h
	}
	k = s
i:
	if uint32(i) < uint32(b) {
		goto j
	}
	g = 16
k:
	if uint32(l2) < 17 {
		goto l
	}
	if b == l2 {
		p = -1
		goto b
	}
	h = l2 << 4
	l = 0
	if uint32(l2) <= 268435455 {
		goto m
	}
	d = l
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = j + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+260)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = -1
	e = r
	goto a
g:
	Fn8594(m, 19759952, 65, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = C
	goto f
h:
	k = E
	goto i
j:
	g = b
	goto k
b:
	d = p
	e = g
	goto a
n:
	Fn12726(m, k)
	a = m.M
	p = t
	goto b
m:
	if uint32(h) <= 2147483644 {
		goto o
	}
	d = l
	e = h
	goto a
l:
	t = -1
	if uint32(b) < 17 {
		p = t
		goto b
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	v = f << 4
	if v == u {
		goto p
	}
	base.MemoryCopy(m, s, k, v)
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+260)) = f
	w = g << 4
	if 268435455 < uint32(b) {
		goto q
	}
	if uint32(w) < 2147483645 {
		goto n
	}
q:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	x = 8
	F = m.G0
	c = F - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19575720
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j + x
	A = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(A)%64) | base.I64_extend_i32_u(c+x)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(A)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if uint32(b) < 17 {
		goto r
	}
	n = g << 4
	if 268435455 < uint32(b) {
		d = l
		e = n
		goto a
	}
	if 2147483645 <= uint32(n) {
		d = l
		e = n
		goto a
	}
	y = Fn12728(m, k, h)
	a = m.M
	if y == 0 {
		goto d
	}
	q = y
	r = n
	goto c
s:
	z = f << 4
	if z == 0 {
		q = o
		r = g
		goto c
	}
	base.MemoryCopy(m, o, k, z)
	q = o
	r = g
	goto c
d:
	d = 4
	e = h
	goto a
r:
	o = Fn12723(m, h)
	a = m.M
	if o != 0 {
		goto s
	}
	goto d
	goto d
}
func Fn10844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var R, b, S, z, h, T, A, r, B, U, i, j, V, W, f, X int32
	var C, k, s, D, E, t, l, u, d, Y, n, o, Z, aa, g, ab int32
	var F, p, G, H, v, w, e, ac, ad, q, ae int32
	var af, ag, ah, ai, aj, c, I, J, x, K, y, L, N, O, P, Q int64
	var ak, al, am, an int64
	_, _ = X, ab
	R = m.G0
	b = R - 112
	m.G0 = b
	Fn10904(m, b, l2, l3)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S == -1 {
		goto g
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
d:
	m.G0 = b + 112
	return
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch T {
	default:
	case 1:
		goto h
	case 2:
		A = z
		goto e
	}
f:
	c = *(*int64)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h < 0 {
		goto i
	}
	B = 2
j:
	switch B {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		q = r
		goto a
	}
	if 1029 < uint64(c+5) {
		goto m
	}
	d = base.I32_wrap_i64(c)<<4 + 20252432
b:
	if d != 0 {
		q = d
		goto a
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(A)
	goto f
h:
	if z&255 != 0 {
		goto f
	}
	A = 0
	goto e
n:
	N = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = Q
	ak = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = P
	al = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = O
	am = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = N
	an = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = an
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ae
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	Fn8835(m, b+72, b+40)
	a = m.M
	if h != 0 {
		Fn12726(m, r)
		a = m.M
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac != 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q = ad
	goto a
k:
	if 1024 < uint64(c) {
		goto o
	}
	e = base.I32_wrap_i64(c)<<4 + 20252432
c:
	if e != 0 {
		q = e
		goto a
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	B = h ^ -2147483648
	goto j
m:
	if 2147483646 < uint64(c+1073741823) {
		goto p
	}
	U = 0
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	if j == U {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14]))) = W + -1
	Fn2197(m, j)
	a = m.M
	k = j
r:
	s = base.I32_wrap_i64(c)
	D = s >> 31
	*(*int32)(unsafe.Add(a, uint32(k+12))) = s ^ D - D
	E = 8
	*(*int32)(unsafe.Add(a, uint32(k+E))) = int32(uint32(s)>>30)&2 | E
	d = k
	goto b
p:
	I = c >> 63
	J = c ^ I - I
	if uint64(J) < 1152921504606846976 {
		goto s
	}
	t = 3
t:
	l = Fn1646(m, t)
	a = m.M
	if l != 0 {
		goto u
	}
	d = 0
	goto b
q:
	f = Fn2372(m, 16)
	a = m.M
	if f == 0 {
		X = Fn4137(m)
		a = m.M
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = C + 1
v:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	k = f
	goto r
u:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = t<<3 | base.I32_wrap_i64(int64(uint64(c)>>62))&2
	u = l + 12
	x = J
w:
	*(*int32)(unsafe.Add(a, uint32(u))) = base.I32_wrap_i64(x) & 1073741823
	K = int64(uint64(x) >> 30)
	if K != 0 {
		u = u + 4
		x = K
		goto w
	}
	d = l
	goto b
s:
	t = 2
	goto t
o:
	if 1073741823 < uint64(c) {
		goto x
	}
	Y = 0
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	if o == Y {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14]))) = aa + -1
	Fn2197(m, o)
	a = m.M
	p = o
z:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = base.I32_wrap_i64(c)
	G = 8
	*(*int32)(unsafe.Add(a, uint32(p+G))) = G
	e = p
	goto c
x:
	if uint64(c) < 1152921504606846976 {
		goto A
	}
	H = 3
B:
	v = Fn1646(m, H)
	a = m.M
	if v != 0 {
		goto C
	}
	e = 0
	goto c
y:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		ab = Fn4137(m)
		a = m.M
		e = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = F + 1
D:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	p = g
	goto z
C:
	y = c
	w = v + 12
E:
	*(*int32)(unsafe.Add(a, uint32(w))) = base.I32_wrap_i64(y) & 1073741823
	L = int64(uint64(y) >> 30)
	if L != 0 {
		y = L
		w = w + 4
		goto E
	}
	e = v
	goto c
A:
	H = 2
	goto B
}
func Fn10884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, c, e, k, d, f int32
	var l, n, o, p, g, q, r, s, t, u, v, w, x, y, z, A int64
	var B, C int64
	h = m.G0
	b = h - 128
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn10252(m, l0, i+8, l2, l3)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == -1 {
	} else {
		l = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
		n = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
		o = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
		p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
		g = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
		if base.I32_wrap_i64(g) != 3 {
			u = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
			v = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
			w = *(*int64)(unsafe.Add(a, uint32(l0)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
			x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
			y = *(*int64)(unsafe.Add(a, uint32(l0)))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
			k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
			switch k {
			default:
			case 1:
				*(*int32)(unsafe.Add(a, uint32(l0))) = 2
				Fn9637(m, b+48)
				a = m.M
			case 2:
				Fn10456(m, b+88, l1, 0, l0, l3)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+92))
				f = *(*int32)(unsafe.Add(a, uint32(b)+88))
				if f == -1 {
					if d == 0 {
					} else {
						Fn9637(m, l0)
						a = m.M
						*(*int32)(unsafe.Add(a, uint32(l0))) = -1
						*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
					}
				} else {
					z = *(*int64)(unsafe.Add(a, uint32(b)+120))
					*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
					A = *(*int64)(unsafe.Add(a, uint32(b)+112))
					*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
					B = *(*int64)(unsafe.Add(a, uint32(b)+104))
					*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
					C = *(*int64)(unsafe.Add(a, uint32(b)+96))
					*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
					*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
					*(*int32)(unsafe.Add(a, uint32(l0))) = f
					Fn9637(m, b+48)
					a = m.M
				}
			}
		} else {
			Fn10456(m, b+88, l1, 0, l0, l3)
			a = m.M
			c = *(*int32)(unsafe.Add(a, uint32(b)+92))
			e = *(*int32)(unsafe.Add(a, uint32(b)+88))
			if e == -1 {
				if c == 0 {
				} else {
					Fn9637(m, l0)
					a = m.M
					*(*int32)(unsafe.Add(a, uint32(l0))) = -1
					*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
				}
			} else {
				q = *(*int64)(unsafe.Add(a, uint32(b)+120))
				*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
				r = *(*int64)(unsafe.Add(a, uint32(b)+112))
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
				s = *(*int64)(unsafe.Add(a, uint32(b)+104))
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
				t = *(*int64)(unsafe.Add(a, uint32(b)+96))
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
				*(*int32)(unsafe.Add(a, uint32(l0))) = e
				Fn9637(m, b+8)
				a = m.M
			}
		}
	}
	m.G0 = b + 128
	return
}
func Fn10897(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, d, c, e, j, k, f int32
	var l, n, o, p, q, r, s, t, u, v, w, x, y, z, A, B int64
	_, _ = j, k
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if i&16 != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741824 <= d {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = d + 1
	if d == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = d
	if d != 0 {
		goto a
	}
	Fn2144(m, 20225472)
	a = m.M
a:
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < 1073741824 {
		goto e
	}
	j = 0
	l = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	f = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	w = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
f:
	m.G0 = b + 48
	return
d:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
	k = 0
	r = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	if e == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if e != 0 {
		goto b
	}
	Fn2144(m, l1)
	a = m.M
	goto b
}
func Fn10965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, e, j, d, k, f, l, g, n, o, p, q, r, s, c int32
	var t, u, h, v, w int64
	i = m.G0
	b = i - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == -1 {
		goto d
	}
	if e == -1 {
		goto e
	}
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	t = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(d)
	u = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	h = base.I64_extend_i32_u(int32(4915)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h | base.I64_extend_i32_u(b+4)
	k = Fn8682(m, l1, 19618064, 16994482, b+32)
	a = m.M
	if k == d {
		goto b
	}
	c = 1
a:
	m.G0 = b + 48
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 24
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4644))<<32 | base.I64_extend_i32_u(b+16)
	p = Fn8682(m, l1, 19618064, 16780778, b+32)
	a = m.M
	if p == 0 {
		goto c
	}
	c = 1
	goto a
e:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(g)
	w = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4915))<<32 | base.I64_extend_i32_u(b+32)
	n = Fn8682(m, l1, 19618064, 16994485, b+16)
	a = m.M
	if n == g {
		goto b
	}
	c = 1
	goto a
d:
	if e == -1 {
		goto b
	}
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(f)
	v = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4915))<<32 | base.I64_extend_i32_u(b+32)
	l = Fn8682(m, l1, 19618064, 16994483, b+16)
	a = m.M
	if l == f {
		goto b
	}
	c = 1
	goto a
c:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+36)))
	if q != 1 {
		c = 0
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+38)))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(r)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4900))<<32 | base.I64_extend_i32_u(b+16)
	s = Fn8682(m, l1, 19618064, 16777337, b+32)
	a = m.M
	c = s
	goto a
}
func Fn10977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, b, o, N, O, P, Q, i, p, v, R, w, x, y, z, A int32
	var B, S, q, r, C, D, E, T, U, c, F, V, j, k, l, W int32
	var X, G, H, Y, Z, aa, h, e, f, ab, ac, I, n, J, K, ad int32
	var ae, af, g, s, t, ag, ah, ai, u, aj, d, ak int32
	_, _ = R, ag
	L = m.G0
	b = L - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[97]))
	if o <= -1 {
		goto f
	}
	N = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = o + 1
	O = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if O == N {
		goto g
	}
	P = 0
	Q = m.G0
	i = Q - 16
	m.G0 = i
	p = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if p == 1 {
		goto h
	}
	v = p
i:
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(v)
	if p != 1 {
		goto b
	}
	R = 0
	w = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(w)
	if w == x {
		goto j
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[103]))
	if z == y {
		goto k
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[104]))
	S = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, _consts[105])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[103])) = A
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(A)
	q = y
l:
	r = *(*int32)(unsafe.Add(a, uint32(B+q)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	if D != 0 {
		goto d
	}
	Fn2144(m, r)
	a = m.M
d:
	E = q + 4
	if z<<2 != E {
		q = E
		goto l
	}
	if S == 0 {
		goto b
	}
	Fn12725(m, B)
	a = m.M
b:
	m.G0 = i + 16
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn8609(m, b+8, 19594028, l1, l2, b+4, 1)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U != 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
o:
	Fn8599(m, b+8, 20217688, l0)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V != 1 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[97]))
	if W < X {
		goto q
	}
	Fn8601(m, c)
	a = m.M
	h = l
	e = j
	f = k
a:
	if h != 1 {
		goto r
	}
	if f != 0 {
		goto s
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	I = ac + 88
	n = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	if n == ab {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto c
	}
	Fn2144(m, n)
	a = m.M
c:
	t = 0
e:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = ah + -1
	m.G0 = b + 48
	return t
n:
	aj = m.G0
	d = aj - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19759420
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = m.G0
	u = ai - 16
	m.G0 = u
	if o != -1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, u+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	v = P
	goto i
k:
	T = 0
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(T)
	goto b
j:
	Fn10203(m, i+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	t = s
	goto e
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = aa
	e = Y
	f = Z
	goto a
q:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		h = l
		e = j
		f = k
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		h = l
		e = j
		f = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	h = l
	e = j
	f = k
	goto a
r:
	af = m.G0
	g = af - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(g))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8594(m, 16780778, g+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ad = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Fn8567(m, f, ad, ae)
	a = m.M
	t = 0
	goto e
t:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10998(m *base.Module, l0 int32) {
	a := m.M
	var o, g, p, h, Q, q, r, R, S, T, s, U, V, i, W, t int32
	var X, Y, Z, e, j, u, aa, v, w, x, y, z, A, ab, k, l int32
	var B, C, D, ac, ad, E, c, f, F, G, ae, af, H, I, J, d int32
	var K, L, N, O, P, ag, ah, ai, n, aj, b int32
	_, _ = aa, ag
	o = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	if g == 0 {
		goto g
	}
	p = -4
	h = l0 + p
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	q = Q & p
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	r = g + 4
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = R&3 | q
	S = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	T = *(*int32)(unsafe.Add(a, _consts[12]))
	s = T + 3824
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = U + -1
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V & 1
g:
	i = *(*int32)(unsafe.Add(a, _consts[97]))
	if i <= -1 {
		goto h
	}
	W = 0
	t = i + 1
	*(*int32)(unsafe.Add(a, _consts[97])) = t
	X = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if X == W {
		E = t
		goto i
	}
	Y = 0
	Z = m.G0
	e = Z - 16
	m.G0 = e
	j = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if j == 1 {
		goto j
	}
	u = j
k:
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(u)
	if j != 1 {
		goto b
	}
	aa = 0
	v = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(v)
	if v == w {
		goto l
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[103]))
	if y == x {
		goto m
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[104]))
	ab = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, _consts[105])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[103])) = z
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(z)
	k = x
n:
	l = *(*int32)(unsafe.Add(a, uint32(A+k)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	if C != 0 {
		goto d
	}
	Fn2144(m, l)
	a = m.M
d:
	D = k + 4
	if y<<2 != D {
		k = D
		goto n
	}
	if ab == 0 {
		goto b
	}
	Fn12725(m, A)
	a = m.M
b:
	m.G0 = e + 16
	ad = *(*int32)(unsafe.Add(a, _consts[97]))
	E = ad
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < E {
		goto o
	}
	Fn8601(m, f)
	a = m.M
c:
	if c == 0 {
		goto a
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[97]))
	if ae < af {
		goto p
	}
	Fn8601(m, c)
	a = m.M
a:
	J = *(*int32)(unsafe.Add(a, _consts[128]))
	if 1073741823 < J {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = J + 1
q:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if K == 0 {
		goto s
	}
	m.T0[K].(func(*base.Module, int32))(m, l0)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, _consts[128]))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, _consts[128])) = P
	if P != 0 {
		goto f
	}
	Fn2144(m, 20217688)
	a = m.M
f:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = ah + -1
	return
s:
	aj = m.G0
	b = aj - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(b))) = 19765668
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8594(m, 16780778, b+8, 19765708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ai = m.G0
	n = ai - 16
	m.G0 = n
	if i != -1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, n+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	u = Y
	goto k
m:
	ac = 0
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(ac)
	goto b
l:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
p:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
t:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11000(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, b, g, H, I, J, K, d, h, o, L, p, q, r, s, t int32
	var u, N, i, j, v, w, x, O, y, P, z, e, Q, A, B, f int32
	var R, C, D, k, l, S, T, E, U, V, W, c, X, Y, Z, aa int32
	var n int32
	var F int64
	_, _ = L, Y
	G = m.G0
	b = G - 64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[97]))
	if g <= -1 {
		goto f
	}
	H = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = g + 1
	I = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if I == H {
		goto g
	}
	J = 0
	K = m.G0
	d = K - 16
	m.G0 = d
	h = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if h == 1 {
		goto h
	}
	o = h
i:
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(o)
	if h != 1 {
		goto c
	}
	L = 0
	p = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(p)
	if p == q {
		goto j
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[103]))
	if s == r {
		goto k
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[104]))
	N = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, _consts[105])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[103])) = t
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(t)
	i = r
l:
	j = *(*int32)(unsafe.Add(a, uint32(u+i)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto e
	}
	Fn2144(m, j)
	a = m.M
e:
	x = i + 4
	if s<<2 != x {
		i = x
		goto l
	}
	if N == 0 {
		goto c
	}
	Fn12725(m, u)
	a = m.M
c:
	m.G0 = d + 16
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn8725(m, b+24, P)
	a = m.M
	if y == 0 {
		goto m
	}
	z = b + 36
	Fn8725(m, z, y)
	a = m.M
	F = base.I64_extend_i32_u(int32(4641)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F | base.I64_extend_i32_u(z)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F | base.I64_extend_i32_u(b+24)
	Fn8591(m, b+12, 17041849, b+48)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	switch Q + 1 {
	case 0:
		goto n
	case 1:
		goto a
	default:
	}
	Fn12726(m, e)
	a = m.M
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch R + 1 {
	case 0:
		goto o
	case 1:
		goto b
	default:
	}
	Fn12726(m, f)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if -1 < l {
		goto p
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, T, 16907809)
	a = m.M
	c = S
d:
	if c != 0 {
		X = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if X != 0 {
			Fn12726(m, k)
			a = m.M
		}
		Y = 0
		Z = *(*int32)(unsafe.Add(a, _consts[97]))
		*(*int32)(unsafe.Add(a, _consts[97])) = Z + -1
		m.G0 = b + 64
		return c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = m.G0
	n = aa - 16
	m.G0 = n
	if g != -1 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, n+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	o = J
	goto i
k:
	O = 0
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(O)
	goto c
j:
	Fn10203(m, d+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4641))<<32 | base.I64_extend_i32_u(b+24)
	Fn8591(m, b+12, 17041204, b+48)
	a = m.M
	goto a
n:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
	goto b
p:
	if k != 0 {
		E = 0
		U = Fn3050(m, k, l, 1, E, E)
		a = m.M
		c = U
		goto d
	}
	if l == 0 {
		c = 20275416
		goto d
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, W, 16907861)
	a = m.M
	c = V
	goto d
q:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, g, e, i, j, x, R, y, S, r, z, A, k, B, T, C int32
	var D, s, t, u, f, U, E, F, V, G, H, v, l, W, b, n int32
	var I, X, J, h, o, Y, K, p, L, Z, N, w, O, c int32
	var q, P, Q int64
	if uint32(l5) < uint32(l4) {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	d = 0
	if uint32(l5) <= uint32(l4) {
		c = d
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = l2 + l4
	i = l5 - l4
	if 3 < uint32(i) {
		goto e
	}
	j = e
	x = i
f:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if g == R {
		p = j
		goto b
	}
	y = x + -1
	if y != 0 {
		j = j + 1
		x = y
		goto f
	}
	c = d
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
b:
	L = p - e + l4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	N = L - Z
	if uint32(L) < uint32(N) {
		goto g
	}
	w = N
h:
	if uint32(w) < uint32(l4) {
		goto i
	}
	O = w
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	c = 2
	goto a
c:
	if uint32(u) <= uint32(h) {
		c = d
		goto a
	}
	o = h
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if g == Y {
		p = o
		goto b
	}
	K = o + 1
	if K != u {
		o = K
		goto k
	}
	c = d
	goto a
l:
	if uint32(l5) <= uint32(s+l4) {
		c = d
		goto a
	}
	n = t
	I = l5 + D - l4 + -4
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if g == X {
		p = n
		goto b
	}
	J = I + -1
	if J != 0 {
		n = n + 1
		I = J
		goto m
	}
	c = d
	goto a
d:
	l = 19623852
	W = m.G0
	b = W - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto n
	}
	if uint32(l3) < uint32(l5) {
		goto o
	}
	q = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l4) <= uint32(l5) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	r = g * 16843009
	z = S ^ r
	A = -2139062144
	if (16843008-z|z)&A == A {
		goto q
	}
	k = e
	B = i
r:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if g == T {
		p = k
		goto b
	}
	C = B + -1
	if C != 0 {
		k = k + 1
		B = C
		goto r
	}
	c = d
	goto a
q:
	D = e & 3
	s = 4 - D
	t = e + s
	if uint32(i) < 9 {
		goto l
	}
	u = l2 + l5
	if l5+-8 < s+l4 {
		h = t
		goto c
	}
	f = t
s:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	E = U ^ r
	F = -2139062144
	if (16843008-E|E)&F != F {
		h = f
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(f+4)))
	G = V ^ r
	H = -2139062144
	if (16843008-G|G)&H != H {
		h = f
		goto c
	}
	v = f + 8
	if uint32(v) <= uint32(u+-8) {
		f = v
		goto s
	}
	h = v
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	Q = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	P = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	w = 0
	goto h
i:
	O = l4
	goto j
}
func Fn11057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var f, l, n, c, q, t, g, u, v, w, x, y, z, A, B, C int32
	var r, D, E, h, F, G, H, I, J, s, o, S, a, i, j, K int32
	var L, N, k, O, P, d, e int32
	var p, Q, R int64
	if uint32(l5) < uint32(l4) {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	f = 0
	if uint32(l5) <= uint32(l4) {
		e = f
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	c = l2 + l4
	q = l5 - l4
	if 3 < uint32(q) {
		goto f
	}
	t = q
	g = c
g:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if n == u {
		d = g
		goto a
	}
	if l == u {
		d = g
		goto a
	}
	v = t + -1
	if v != 0 {
		t = v
		g = g + 1
		goto g
	}
	e = f
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	return
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d - c + l4
	e = 2
	goto b
e:
	N = q
	k = c
h:
	O = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if n == O {
		d = k
		goto a
	}
	if l == O {
		d = k
		goto a
	}
	P = N + -1
	if P != 0 {
		N = P
		k = k + 1
		goto h
	}
	e = f
	goto b
c:
	if uint32(r) <= uint32(i) {
		e = f
		goto b
	}
	j = i
i:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if n == K {
		d = j
		goto a
	}
	if l == K {
		d = j
		goto a
	}
	L = j + 1
	if L != r {
		j = L
		goto i
	}
	e = f
	goto b
d:
	o = 19623916
	S = m.G0
	a = S - 32
	m.G0 = a
	if uint32(l3) < uint32(l4) {
		goto j
	}
	if uint32(l3) < uint32(l5) {
		goto k
	}
	p = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l4) <= uint32(l5) {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l5
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = p | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p | base.I64_extend_i32_u(a+8)
	Fn8594(m, 16778123, a+16, o)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	x = n * 16843009
	y = w ^ x
	z = -2139062144
	if (16843008-y|y)&z != z {
		goto e
	}
	A = l * 16843009
	B = w ^ A
	C = -2139062144
	if (16843008-B|B)&C != C {
		goto e
	}
	r = l2 + l5
	D = 4 - c&3
	E = c + D
	if l5+-4 < D+l4 {
		i = E
		goto c
	}
	h = E
m:
	F = *(*int32)(unsafe.Add(b, uint32(h)))
	G = F ^ x
	H = -2139062144
	if (16843008-G|G)&H != H {
		i = h
		goto c
	}
	I = F ^ A
	J = -2139062144
	if (16843008-I|I)&J != J {
		i = h
		goto c
	}
	s = h + 4
	if uint32(s) <= uint32(r+-4) {
		h = s
		goto m
	}
	i = s
	goto c
l:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = p | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p | base.I64_extend_i32_u(a+8)
	Fn8594(m, 16778798, a+16, o)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	R = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = R | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = R | base.I64_extend_i32_u(a+8)
	Fn8594(m, 16778798, a+16, o)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	Q = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Q | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Q | base.I64_extend_i32_u(a+8)
	Fn8594(m, 16778741, a+16, o)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, b, l, T, U, V, W, X, D, n, E, t, F, u, G, d int32
	var i, f, H, v, e, o, p, q, I, Y, Z, w, aa, x, J, K int32
	var ab, r, y, L, ac, z, ad, A, ae, B, j, s, af, N, k, ag int32
	var ah, ai, aj, O, ak, h int32
	var al, am, C, P, Q, g, c, an, ao, R int64
	S = m.G0
	b = S - 48
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l != 32 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 20087228, 3)
	a = m.M
	O = W
j:
	m.G0 = b + 48
	return O
k:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	ak = m.G0
	h = ak - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(h))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19623460
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 40
	R = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(R)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(R)%64) | base.I64_extend_i32_u(h)
	Fn8594(m, 16780435, h+16, 19623476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[129]))))
	n = D & 127
	if -1 < base.I32_extend8_s(D) {
		goto l
	}
	if n == 0 {
		goto m
	}
	E = 1
	C = base.I64_extend_i32_u(n)<<8 | 92
	P = 2199023255552
n:
	Q = P | C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(Q)
	if E != 0 {
		d = 2
		goto f
	}
	t = base.I32_wrap_i64(int64(uint64(C) >> 24))
	if uint32((t+-97)&255) < 6 {
		goto o
	}
	F = t
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(F)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if uint32((u+-97)&255) < 6 {
		goto q
	}
	G = u
r:
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(G)
	d = 4
f:
	i = b + 24
	f = b + 8
	if d == 0 {
		goto g
	}
	H = d + -7
	if uint32(d) < uint32(H) {
		goto s
	}
	v = H
t:
	e = 0
u:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	p = base.I32_extend8_s(o)
	if p < 0 {
		goto v
	}
	if ((b+11)&-4-f-e)&3 != 0 {
		goto w
	}
	if uint32(v) <= uint32(e) {
		j = e
		goto h
	}
	q = e
x:
	I = f + q
	Y = *(*int32)(unsafe.Add(a, uint32(I+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if (Y|Z)&-2139062144 != 0 {
		j = q
		goto h
	}
	w = q + 8
	if uint32(w) < uint32(v) {
		q = w
		goto x
	}
	j = w
h:
	if uint32(d) <= uint32(j) {
		k = j
		goto b
	}
	s = j
y:
	af = int32(*(*int8)(unsafe.Add(a, uint32(f+s))))
	if af < 0 {
		k = s
		goto b
	}
	N = s + 1
	if d != N {
		s = N
		goto y
	}
g:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
z:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ag == 1 {
		goto k
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+40)
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = Fn8682(m, ah, ai, 16780778, b+24)
	a = m.M
	O = aj
	goto j
m:
	al = int64(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>4))+uint32(_consts[130]))))
	am = int64(*(*uint8)(unsafe.Add(a, uint32(l&15)+uint32(_consts[130]))))
	E = 0
	C = al<<16 | am<<24 | 30812
	P = 4398046511104
	goto n
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(n) | 1099511627776
	d = 1
	goto f
o:
	F = t + -32
	goto p
q:
	G = u + -32
	goto r
s:
	v = 0
	goto t
b:
	if uint32(k) < uint32(d) {
		e = k
		goto u
	}
	goto g
w:
	k = e + 1
	goto b
v:
	g = 1103806595072
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[131]))))
	switch aa + -2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
		c = g
	}
a:
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = c | base.I64_extend_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto z
d:
	k = B + 1
	goto b
c:
	A = e + 2
	if uint32(d) <= uint32(A) {
		c = 0
		goto a
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(f+A))))
	if ae <= -65 {
		B = A
		goto d
	}
	c = 2203318222848
	goto a
D:
	y = int32(*(*int8)(unsafe.Add(a, uint32(f+K))))
	switch o + -240 {
	case 0:
		goto E
	default:
	case 4:
		goto F
	}
	if 2 < uint32((p+15)&255) {
		c = g
		goto a
	}
	if y < -64 {
		goto e
	}
	c = g
	goto a
G:
	r = int32(*(*int8)(unsafe.Add(a, uint32(f+J))))
	switch o + -224 {
	case 0:
		goto H
	default:
	case 13:
		goto I
	}
	if uint32((p+31)&255) < 12 {
		goto J
	}
	if p&-2 != -18 {
		c = g
		goto a
	}
	if r < -64 {
		goto c
	}
	c = g
	goto a
K:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(f+x))))
	if -65 < ab {
		c = g
		goto a
	}
	B = x
	goto d
C:
	K = e + 1
	if uint32(K) < uint32(d) {
		goto D
	}
	c = 0
	goto a
B:
	J = e + 1
	if uint32(J) < uint32(d) {
		goto G
	}
	c = 0
	goto a
A:
	x = e + 1
	if uint32(x) < uint32(d) {
		goto K
	}
	c = 0
	goto a
I:
	if -97 < r {
		c = g
		goto a
	}
	goto c
H:
	if r&-32 == -96 {
		goto c
	}
	c = g
	goto a
J:
	if r < -64 {
		goto c
	}
	c = g
	goto a
e:
	L = e + 2
	if uint32(L) < uint32(d) {
		goto L
	}
	c = 0
	goto a
F:
	if -113 < y {
		c = g
		goto a
	}
	goto e
E:
	if uint32((y+112)&255) < 48 {
		goto e
	}
	c = g
	goto a
L:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(f+L))))
	if !(ac <= -65) {
		c = 2203318222848
		goto a
	}
	z = e + 3
	if uint32(d) <= uint32(z) {
		c = 0
		goto a
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(f+z))))
	if ad < -64 {
		B = z
		goto d
	}
	c = 3302829850624
	goto a
}
func Fn11127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, o, p, f, g, q, r, E, h, s, t, d, i, u, F, G int32
	var H, v, w, j, k, x, y, I, l, z, A, e, J, B, K, n int32
	var L, N, O, c, C, P, D, Q int32
	var R int64
	if !(uint32(l1) < 131072) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		return
	}
	b = l2 + int32(uint32(l1)>>16)*24
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch p {
	case 0:
		goto a
	case 1:
		t = 0
		goto c
	default:
	}
	f = 0
	g = p
d:
	q = int32(uint32(g) >> 1)
	r = q + f
	E = int32(*(*uint16)(unsafe.Add(a, uint32(o+r*6))))
	if uint32(l1&65535) < uint32(E) {
		goto e
	}
	h = r
f:
	s = g - q
	if 1 < uint32(s) {
		f = h
		g = s
		goto d
	}
	t = h
c:
	d = o + t*6
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	u = l1 & 65535
	if uint32(u) < uint32(i) {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if uint32((i+F)&65535) < uint32(u) {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if (i^l1)&G&1 == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
		H = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = l1&65536 | (H+l1)&65535
		return
	}
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch w {
	case 0:
		goto g
	case 1:
		A = 0
		goto h
	default:
	}
	j = 0
	k = w
i:
	x = int32(uint32(k) >> 1)
	y = x + j
	I = int32(*(*uint16)(unsafe.Add(a, uint32(v+y<<3))))
	if uint32(l1&65535) < uint32(I) {
		goto j
	}
	l = y
k:
	z = k - x
	if 1 < uint32(z) {
		j = l
		k = z
		goto i
	}
	A = l
h:
	e = v + A<<3
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if J == l1&65535 {
		goto l
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if B == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = K
	C = B << 4
m:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if P == l1&65535 {
		goto n
	}
	D = C + -16
	if D == 0 {
		goto b
	}
	c = c + 16
	C = D
	goto m
e:
	h = f
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
l:
	n = l1 & 65536
	L = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n | L
	N = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n | N
	O = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n | O
	return
j:
	l = j
	goto k
n:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	return
}
func Fn11225(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, i, B, b, C, f, D, r, j, g, h, k, s, t, u, v int32
	var w, E, c, l, x, n, y, o, p, q, d, e int32
	var z int64
	_ = C
	A = m.G0
	i = A - 16
	m.G0 = i
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	C = base.B2i32(59 < uint32(b))
	if 59 < uint32(b) {
		goto e
	}
	f = b
f:
	if uint32(l2) < uint32(f) {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l1 + 4
	if 59 < uint32(b) {
		goto h
	}
	j = r
i:
	if 59 < uint32(b) {
		goto j
	}
	g = 59
k:
	if uint32(l2) < 60 {
		goto l
	}
	if b == l2 {
		o = -1
		goto b
	}
	h = l2 << 2
	k = 0
	if uint32(l2) <= 1073741823 {
		goto m
	}
	d = k
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = i + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+240)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = -1
	e = q
	goto a
g:
	Fn8594(m, 19759952, 65, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = B
	goto f
h:
	j = D
	goto i
j:
	g = b
	goto k
b:
	d = o
	e = g
	goto a
n:
	Fn12726(m, j)
	a = m.M
	o = s
	goto b
m:
	if uint32(h) <= 2147483644 {
		goto o
	}
	d = k
	e = h
	goto a
l:
	s = -1
	if uint32(b) < 60 {
		o = s
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	u = f << 2
	if u == t {
		goto p
	}
	base.MemoryCopy(m, r, j, u)
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+240)) = f
	v = g << 2
	if 1073741823 < uint32(b) {
		goto q
	}
	if uint32(v) < 2147483645 {
		goto n
	}
q:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	w = 8
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19697296
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + w
	z = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(z)%64) | base.I64_extend_i32_u(c+w)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(z)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if uint32(b) < 60 {
		goto r
	}
	l = g << 2
	if 1073741823 < uint32(b) {
		d = k
		e = l
		goto a
	}
	if 2147483645 <= uint32(l) {
		d = k
		e = l
		goto a
	}
	x = Fn12728(m, j, h)
	a = m.M
	if x == 0 {
		goto d
	}
	p = x
	q = l
	goto c
s:
	y = f << 2
	if y == 0 {
		p = n
		q = g
		goto c
	}
	base.MemoryCopy(m, n, j, y)
	p = n
	q = g
	goto c
d:
	d = 4
	e = h
	goto a
r:
	n = Fn12723(m, h)
	a = m.M
	if n != 0 {
		goto s
	}
	goto d
	goto d
}
func Fn11242(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, i, B, b, C, f, D, r, j, g, h, k, s, t, u, v int32
	var w, E, c, l, x, n, y, o, p, q, d, e int32
	var z int64
	_ = C
	A = m.G0
	i = A - 16
	m.G0 = i
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	C = base.B2i32(17 < uint32(b))
	if 17 < uint32(b) {
		goto e
	}
	f = b
f:
	if uint32(l2) < uint32(f) {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l1 + 4
	if 17 < uint32(b) {
		goto h
	}
	j = r
i:
	if 17 < uint32(b) {
		goto j
	}
	g = 17
k:
	if uint32(l2) < 18 {
		goto l
	}
	if b == l2 {
		o = -1
		goto b
	}
	h = l2 << 2
	k = 0
	if uint32(l2) <= 1073741823 {
		goto m
	}
	d = k
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = i + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = -1
	e = q
	goto a
g:
	Fn8594(m, 19759952, 65, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = B
	goto f
h:
	j = D
	goto i
j:
	g = b
	goto k
b:
	d = o
	e = g
	goto a
n:
	Fn12726(m, j)
	a = m.M
	o = s
	goto b
m:
	if uint32(h) <= 2147483644 {
		goto o
	}
	d = k
	e = h
	goto a
l:
	s = -1
	if uint32(b) < 18 {
		o = s
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	u = f << 2
	if u == t {
		goto p
	}
	base.MemoryCopy(m, r, j, u)
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = f
	v = g << 2
	if 1073741823 < uint32(b) {
		goto q
	}
	if uint32(v) < 2147483645 {
		goto n
	}
q:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	w = 8
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19697296
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + w
	z = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(z)%64) | base.I64_extend_i32_u(c+w)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(z)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if uint32(b) < 18 {
		goto r
	}
	l = g << 2
	if 1073741823 < uint32(b) {
		d = k
		e = l
		goto a
	}
	if 2147483645 <= uint32(l) {
		d = k
		e = l
		goto a
	}
	x = Fn12728(m, j, h)
	a = m.M
	if x == 0 {
		goto d
	}
	p = x
	q = l
	goto c
s:
	y = f << 2
	if y == 0 {
		p = n
		q = g
		goto c
	}
	base.MemoryCopy(m, n, j, y)
	p = n
	q = g
	goto c
d:
	d = 4
	e = h
	goto a
r:
	n = Fn12723(m, h)
	a = m.M
	if n != 0 {
		goto s
	}
	goto d
	goto d
}
func Fn11272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, r, d, h, s, i, t, j, u, k, v, l, w, n, x int32
	var o, y, p, z, f, e, A, B, q, c int32
	if !(uint32(l3) < uint32(l2)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
		*(*int32)(unsafe.Add(a, uint32(l0))) = 6
		return
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l3))))
	switch g + -43 {
	case 0, 2:
		goto d
	default:
	}
	if uint32((g+-48)&255) < 10 {
		b = l3
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 13
	return
c:
	if uint32(b) < uint32(l2) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	return
d:
	b = l3 + 1
	goto c
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if 9 < uint32((r+-48)&255) {
		goto f
	}
	d = l2 + (b ^ -1)
	if d == 0 {
		goto b
	}
	h = b + 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	if 9 < uint32((s+-48)&255) {
		c = h
		goto a
	}
	if d == 1 {
		goto b
	}
	i = b + 2
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+i))))
	if 9 < uint32((t+-48)&255) {
		c = i
		goto a
	}
	if d == 2 {
		goto b
	}
	j = b + 3
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	if 9 < uint32((u+-48)&255) {
		c = j
		goto a
	}
	if d == 3 {
		goto b
	}
	k = b + 4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	if 9 < uint32((v+-48)&255) {
		c = k
		goto a
	}
	if d == 4 {
		goto b
	}
	l = b + 5
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l))))
	if 9 < uint32((w+-48)&255) {
		c = l
		goto a
	}
	if d == 5 {
		goto b
	}
	n = b + 6
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n))))
	if 9 < uint32((x+-48)&255) {
		c = n
		goto a
	}
	if d == 6 {
		goto b
	}
	o = b + 7
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	if 9 < uint32((y+-48)&255) {
		c = o
		goto a
	}
	if d == 7 {
		goto b
	}
	p = b + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+p))))
	if 10 <= uint32((z+-48)&255) {
		c = p
		goto a
	}
	f = b + 9
	if uint32(l2) <= uint32(f) {
		c = f
		goto a
	}
	e = f
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+e))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[132]))))
	if B != 1 {
		c = e
		goto a
	}
	q = e + 1
	if l2 != q {
		e = q
		goto g
	}
b:
	c = l2
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 13
	return
}
func Fn11341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, i, f, b, j, c, k, d, l, p, e, n, g, q, r, h int32
	o = l3 + 5
	i = l3 + 1
	if uint32(o) < uint32(i) {
		goto d
	}
	if uint32(l2) < uint32(o) {
		goto d
	}
	f = l1 + i
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((b+-48)&255) < 10 {
		j = b
		goto e
	}
	if uint32((b+-97)&255) < 6 {
		goto g
	}
	if 6 <= uint32((b+-65)&255) {
		h = i
		goto a
	}
	j = b + -55
e:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((c+-48)&255) < 10 {
		goto h
	}
	if uint32((c+-97)&255) < 6 {
		goto i
	}
	if uint32((c+-65)&255) <= 5 {
		goto j
	}
	h = l3 + 2
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 12
	return
g:
	j = b + -87
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = base.I64_extend_i32_u(l2) << 32
	return
b:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32((d+-48)&255) < 10 {
		goto k
	}
	if uint32((d+-97)&255) < 6 {
		goto l
	}
	if uint32((d+-65)&255) <= 5 {
		goto m
	}
	h = l3 + 3
	goto a
h:
	k = c & 15
	goto b
i:
	k = c + -87
	goto b
j:
	k = c + -55
	goto b
c:
	p = l3 + 4
	e = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if uint32((e+-48)&255) < 10 {
		goto n
	}
	if uint32((e+-97)&255) < 6 {
		goto o
	}
	if 5 < uint32((e+-65)&255) {
		h = p
		goto a
	}
	n = e + -55
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	g = 255
	q = 4
	r = (j&g<<8+k&g<<(uint(q)%32)+l&g)<<(uint(q)%32) + n&g
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(r)
	return
k:
	l = d & 15
	goto c
l:
	l = d + -87
	goto c
m:
	l = d + -55
	goto c
n:
	n = e & 15
	goto f
o:
	n = e + -87
	goto f
}
func Fn11717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, b, l, T, U, V, W, X, D, n, E, t, F, u, G, d int32
	var i, f, H, v, e, o, p, q, I, Y, Z, w, aa, x, J, K int32
	var ab, r, y, L, ac, z, ad, A, ae, B, j, s, af, N, k, ag int32
	var ah, ai, aj, O, ak, h int32
	var al, am, C, P, Q, g, c, an, ao, R int64
	S = m.G0
	b = S - 48
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l != 32 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 20087228, 3)
	a = m.M
	O = W
j:
	m.G0 = b + 48
	return O
k:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	ak = m.G0
	h = ak - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(h))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19774412
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 40
	R = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(R)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(R)%64) | base.I64_extend_i32_u(h)
	Fn8594(m, 16780435, h+16, 19774844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[129]))))
	n = D & 127
	if -1 < base.I32_extend8_s(D) {
		goto l
	}
	if n == 0 {
		goto m
	}
	E = 1
	C = base.I64_extend_i32_u(n)<<8 | 92
	P = 2199023255552
n:
	Q = P | C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(Q)
	if E != 0 {
		d = 2
		goto f
	}
	t = base.I32_wrap_i64(int64(uint64(C) >> 24))
	if uint32((t+-97)&255) < 6 {
		goto o
	}
	F = t
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(F)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if uint32((u+-97)&255) < 6 {
		goto q
	}
	G = u
r:
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(G)
	d = 4
f:
	i = b + 24
	f = b + 8
	if d == 0 {
		goto g
	}
	H = d + -7
	if uint32(d) < uint32(H) {
		goto s
	}
	v = H
t:
	e = 0
u:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	p = base.I32_extend8_s(o)
	if p < 0 {
		goto v
	}
	if ((b+11)&-4-f-e)&3 != 0 {
		goto w
	}
	if uint32(v) <= uint32(e) {
		j = e
		goto h
	}
	q = e
x:
	I = f + q
	Y = *(*int32)(unsafe.Add(a, uint32(I+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if (Y|Z)&-2139062144 != 0 {
		j = q
		goto h
	}
	w = q + 8
	if uint32(w) < uint32(v) {
		q = w
		goto x
	}
	j = w
h:
	if uint32(d) <= uint32(j) {
		k = j
		goto b
	}
	s = j
y:
	af = int32(*(*int8)(unsafe.Add(a, uint32(f+s))))
	if af < 0 {
		k = s
		goto b
	}
	N = s + 1
	if d != N {
		s = N
		goto y
	}
g:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
z:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ag == 1 {
		goto k
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+40)
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = Fn8682(m, ah, ai, 16780778, b+24)
	a = m.M
	O = aj
	goto j
m:
	al = int64(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>4))+uint32(_consts[130]))))
	am = int64(*(*uint8)(unsafe.Add(a, uint32(l&15)+uint32(_consts[130]))))
	E = 0
	C = al<<16 | am<<24 | 30812
	P = 4398046511104
	goto n
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(n) | 1099511627776
	d = 1
	goto f
o:
	F = t + -32
	goto p
q:
	G = u + -32
	goto r
s:
	v = 0
	goto t
b:
	if uint32(k) < uint32(d) {
		e = k
		goto u
	}
	goto g
w:
	k = e + 1
	goto b
v:
	g = 1103806595072
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[131]))))
	switch aa + -2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
		c = g
	}
a:
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = c | base.I64_extend_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto z
d:
	k = B + 1
	goto b
c:
	A = e + 2
	if uint32(d) <= uint32(A) {
		c = 0
		goto a
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(f+A))))
	if ae <= -65 {
		B = A
		goto d
	}
	c = 2203318222848
	goto a
D:
	y = int32(*(*int8)(unsafe.Add(a, uint32(f+K))))
	switch o + -240 {
	case 0:
		goto E
	default:
	case 4:
		goto F
	}
	if 2 < uint32((p+15)&255) {
		c = g
		goto a
	}
	if y < -64 {
		goto e
	}
	c = g
	goto a
G:
	r = int32(*(*int8)(unsafe.Add(a, uint32(f+J))))
	switch o + -224 {
	case 0:
		goto H
	default:
	case 13:
		goto I
	}
	if uint32((p+31)&255) < 12 {
		goto J
	}
	if p&-2 != -18 {
		c = g
		goto a
	}
	if r < -64 {
		goto c
	}
	c = g
	goto a
K:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(f+x))))
	if -65 < ab {
		c = g
		goto a
	}
	B = x
	goto d
C:
	K = e + 1
	if uint32(K) < uint32(d) {
		goto D
	}
	c = 0
	goto a
B:
	J = e + 1
	if uint32(J) < uint32(d) {
		goto G
	}
	c = 0
	goto a
A:
	x = e + 1
	if uint32(x) < uint32(d) {
		goto K
	}
	c = 0
	goto a
I:
	if -97 < r {
		c = g
		goto a
	}
	goto c
H:
	if r&-32 == -96 {
		goto c
	}
	c = g
	goto a
J:
	if r < -64 {
		goto c
	}
	c = g
	goto a
e:
	L = e + 2
	if uint32(L) < uint32(d) {
		goto L
	}
	c = 0
	goto a
F:
	if -113 < y {
		c = g
		goto a
	}
	goto e
E:
	if uint32((y+112)&255) < 48 {
		goto e
	}
	c = g
	goto a
L:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(f+L))))
	if !(ac <= -65) {
		c = 2203318222848
		goto a
	}
	z = e + 3
	if uint32(d) <= uint32(z) {
		c = 0
		goto a
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(f+z))))
	if ad < -64 {
		B = z
		goto d
	}
	c = 3302829850624
	goto a
}
func Fn11871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, l, n, c, q, t, g, u, v, w, x, y, z, A, B, C int32
	var r, D, E, h, F, G, H, I, J, s, o, U, b, i, j, K int32
	var L, N, k, O, P, d, Q, R, e int32
	var p, S, T int64
	if uint32(l5) < uint32(l4) {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	f = 0
	if uint32(l5) <= uint32(l4) {
		e = f
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	c = l2 + l4
	q = l5 - l4
	if 3 < uint32(q) {
		goto f
	}
	t = q
	g = c
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if n == u {
		d = g
		goto a
	}
	if l == u {
		d = g
		goto a
	}
	v = t + -1
	if v != 0 {
		t = v
		g = g + 1
		goto g
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	return
a:
	Q = d - c + l4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q + R
	e = R
	goto b
e:
	N = q
	k = c
h:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if n == O {
		d = k
		goto a
	}
	if l == O {
		d = k
		goto a
	}
	P = N + -1
	if P != 0 {
		N = P
		k = k + 1
		goto h
	}
	e = f
	goto b
c:
	if uint32(r) <= uint32(i) {
		e = f
		goto b
	}
	j = i
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if n == K {
		d = j
		goto a
	}
	if l == K {
		d = j
		goto a
	}
	L = j + 1
	if L != r {
		j = L
		goto i
	}
	e = f
	goto b
d:
	o = 19775728
	U = m.G0
	b = U - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto j
	}
	if uint32(l3) < uint32(l5) {
		goto k
	}
	p = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l4) <= uint32(l5) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = n * 16843009
	y = w ^ x
	z = -2139062144
	if (16843008-y|y)&z != z {
		goto e
	}
	A = l * 16843009
	B = w ^ A
	C = -2139062144
	if (16843008-B|B)&C != C {
		goto e
	}
	r = l2 + l5
	D = 4 - c&3
	E = c + D
	if l5+-4 < D+l4 {
		i = E
		goto c
	}
	h = E
m:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	G = F ^ x
	H = -2139062144
	if (16843008-G|G)&H != H {
		i = h
		goto c
	}
	I = F ^ A
	J = -2139062144
	if (16843008-I|I)&J != J {
		i = h
		goto c
	}
	s = h + 4
	if uint32(s) <= uint32(r+-4) {
		h = s
		goto m
	}
	i = s
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	T = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	S = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, b, l, T, U, V, W, X, D, n, E, t, F, u, G, d int32
	var i, f, H, v, e, o, p, q, I, Y, Z, w, aa, x, J, K int32
	var ab, r, y, L, ac, z, ad, A, ae, B, j, s, af, N, k, ag int32
	var ah, ai, aj, O, ak, h int32
	var al, am, C, P, Q, g, c, an, ao, R int64
	S = m.G0
	b = S - 48
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l != 32 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 20087228, 3)
	a = m.M
	O = W
j:
	m.G0 = b + 48
	return O
k:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	ak = m.G0
	h = ak - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(h))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 20087232
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 40
	R = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(R)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(R)%64) | base.I64_extend_i32_u(h)
	Fn8594(m, 16780435, h+16, 20087248)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[129]))))
	n = D & 127
	if -1 < base.I32_extend8_s(D) {
		goto l
	}
	if n == 0 {
		goto m
	}
	E = 1
	C = base.I64_extend_i32_u(n)<<8 | 92
	P = 2199023255552
n:
	Q = P | C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(Q)
	if E != 0 {
		d = 2
		goto f
	}
	t = base.I32_wrap_i64(int64(uint64(C) >> 24))
	if uint32((t+-97)&255) < 6 {
		goto o
	}
	F = t
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(F)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if uint32((u+-97)&255) < 6 {
		goto q
	}
	G = u
r:
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(G)
	d = 4
f:
	i = b + 24
	f = b + 8
	if d == 0 {
		goto g
	}
	H = d + -7
	if uint32(d) < uint32(H) {
		goto s
	}
	v = H
t:
	e = 0
u:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	p = base.I32_extend8_s(o)
	if p < 0 {
		goto v
	}
	if ((b+11)&-4-f-e)&3 != 0 {
		goto w
	}
	if uint32(v) <= uint32(e) {
		j = e
		goto h
	}
	q = e
x:
	I = f + q
	Y = *(*int32)(unsafe.Add(a, uint32(I+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if (Y|Z)&-2139062144 != 0 {
		j = q
		goto h
	}
	w = q + 8
	if uint32(w) < uint32(v) {
		q = w
		goto x
	}
	j = w
h:
	if uint32(d) <= uint32(j) {
		k = j
		goto b
	}
	s = j
y:
	af = int32(*(*int8)(unsafe.Add(a, uint32(f+s))))
	if af < 0 {
		k = s
		goto b
	}
	N = s + 1
	if d != N {
		s = N
		goto y
	}
g:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
z:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ag == 1 {
		goto k
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+40)
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = Fn8682(m, ah, ai, 16780778, b+24)
	a = m.M
	O = aj
	goto j
m:
	al = int64(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>4))+uint32(_consts[130]))))
	am = int64(*(*uint8)(unsafe.Add(a, uint32(l&15)+uint32(_consts[130]))))
	E = 0
	C = al<<16 | am<<24 | 30812
	P = 4398046511104
	goto n
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(n) | 1099511627776
	d = 1
	goto f
o:
	F = t + -32
	goto p
q:
	G = u + -32
	goto r
s:
	v = 0
	goto t
b:
	if uint32(k) < uint32(d) {
		e = k
		goto u
	}
	goto g
w:
	k = e + 1
	goto b
v:
	g = 1103806595072
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[131]))))
	switch aa + -2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
		c = g
	}
a:
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = c | base.I64_extend_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto z
d:
	k = B + 1
	goto b
c:
	A = e + 2
	if uint32(d) <= uint32(A) {
		c = 0
		goto a
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(f+A))))
	if ae <= -65 {
		B = A
		goto d
	}
	c = 2203318222848
	goto a
D:
	y = int32(*(*int8)(unsafe.Add(a, uint32(f+K))))
	switch o + -240 {
	case 0:
		goto E
	default:
	case 4:
		goto F
	}
	if 2 < uint32((p+15)&255) {
		c = g
		goto a
	}
	if y < -64 {
		goto e
	}
	c = g
	goto a
G:
	r = int32(*(*int8)(unsafe.Add(a, uint32(f+J))))
	switch o + -224 {
	case 0:
		goto H
	default:
	case 13:
		goto I
	}
	if uint32((p+31)&255) < 12 {
		goto J
	}
	if p&-2 != -18 {
		c = g
		goto a
	}
	if r < -64 {
		goto c
	}
	c = g
	goto a
K:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(f+x))))
	if -65 < ab {
		c = g
		goto a
	}
	B = x
	goto d
C:
	K = e + 1
	if uint32(K) < uint32(d) {
		goto D
	}
	c = 0
	goto a
B:
	J = e + 1
	if uint32(J) < uint32(d) {
		goto G
	}
	c = 0
	goto a
A:
	x = e + 1
	if uint32(x) < uint32(d) {
		goto K
	}
	c = 0
	goto a
I:
	if -97 < r {
		c = g
		goto a
	}
	goto c
H:
	if r&-32 == -96 {
		goto c
	}
	c = g
	goto a
J:
	if r < -64 {
		goto c
	}
	c = g
	goto a
e:
	L = e + 2
	if uint32(L) < uint32(d) {
		goto L
	}
	c = 0
	goto a
F:
	if -113 < y {
		c = g
		goto a
	}
	goto e
E:
	if uint32((y+112)&255) < 48 {
		goto e
	}
	c = g
	goto a
L:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(f+L))))
	if !(ac <= -65) {
		c = 2203318222848
		goto a
	}
	z = e + 3
	if uint32(d) <= uint32(z) {
		c = 0
		goto a
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(f+z))))
	if ad < -64 {
		B = z
		goto d
	}
	c = 3302829850624
	goto a
}
func Fn12122(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var av, b, c, d, aw, ax, ay, G, az, aA, H, aB, i, aC, e, aD int32
	var aE, aF, aG, I, aH, aI, J, aJ, aK, aL, j, k, K, aM, aN, L int32
	var aO, q, g, f, N, O, l, P, Q, aP, r, R, S, T, s, U int32
	var V, aQ, t, W, X, Y, u, Z, aR, v, aa, ab, w, ac, ad, aS int32
	var aT, ae, af, aU, ag, aV, x, n, h, y, z, ah, ai, aj, ak, aW int32
	var A, al, am, an, B, C, o, ao, ap, p, aX, D, aq, ar, as, aY int32
	var aZ, E, F, at, a0, au, a1, a2, a3 int32
	var a4 int64
	av = m.G0
	b = av - 32
	m.G0 = b
	Fn12116(m, b+8, l1, l2)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d != 2 {
		G = d
		goto h
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aw == 26211 {
		goto b
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ax == 25459 {
		goto b
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ay == 25452 {
		goto b
	}
	G = 2
h:
	Fn12117(m, b+20, c, G)
	a = m.M
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if az != 1 {
		goto i
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aA)
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a3 != 0 {
		goto d
	}
f:
	m.G0 = b + 32
	return
d:
	Fn12726(m, c)
	a = m.M
	goto f
j:
	Fn8672(m, 19631636, 43, 19830904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = b + 20
	aC = m.G0
	e = aC - 32
	m.G0 = e
	switch d + -3 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	case 5:
		goto m
	}
e:
	Fn12119(m, e+20, 19780540, 16)
	a = m.M
	I = 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if aH != I {
		goto n
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(aI)
	K = I
o:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(K)
	m.G0 = e + 32
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aM == 0 {
		goto p
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aN)
	goto a
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if H == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
q:
	Fn8624(m, 19830872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	K = 0
	goto o
l:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if aF^1768125281|(aG^105) != 0 {
		goto e
	}
	j = 19830888
	k = 5
	goto c
m:
	a4 = *(*int64)(unsafe.Add(a, uint32(c)))
	if a4 != 7234309766870430561 {
		goto e
	}
	j = 19830893
	k = 8
	goto c
k:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if (aD^28257|(aE^121))&65535 != 0 {
		goto e
	}
	j = 19830901
	k = 3
	goto c
n:
	J = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if J == 0 {
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Fn12120(m, e+8, J, aJ, c, d)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = aL
	k = aK
	goto c
p:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L != 0 {
		aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aO
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	q = b + 20
	g = 19780556
	f = 6
	N = Fn12675(m, g, g, f)
	a = m.M
	if N != 0 {
		goto r
	}
	O = 0
s:
	if 0 < O {
		goto t
	}
	l = 3
u:
	P = l + 2
	Q = P << 4
	aP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[133])))
	r = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[134])))
	if uint32(r) < uint32(f) {
		goto v
	}
	R = f
w:
	S = Fn12675(m, aP, g, R)
	a = m.M
	if S != 0 {
		goto x
	}
	T = r - f
y:
	if 0 < T {
		goto z
	}
	s = P
A:
	U = s + 1
	V = U << 4
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[133])))
	t = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[134])))
	if uint32(t) < uint32(f) {
		goto B
	}
	W = f
C:
	X = Fn12675(m, aQ, g, W)
	a = m.M
	if X != 0 {
		goto D
	}
	Y = t - f
E:
	if 0 < Y {
		goto F
	}
	u = U
G:
	Z = u << 4
	aR = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[133])))
	v = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[134])))
	if uint32(v) < uint32(f) {
		goto H
	}
	aa = f
I:
	ab = Fn12675(m, aR, g, aa)
	a = m.M
	if ab != 0 {
		goto J
	}
	w = v - f
K:
	if w != 0 {
		ae = l
		af = 0
		goto L
	}
	ac = int32(uint32(w)>>31) + u
	if 6 < uint32(ac) {
		goto M
	}
	ad = ac << 4
	aS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[135])))
	aT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[136])))
	ae = aS
	af = aT
L:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = af
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aU)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aV != 0 {
		goto N
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = 0
	switch n {
	case 0:
		E = h
		F = h
		goto g
	case 1:
		o = h
		ao = h
		goto O
	default:
	}
	y = 0
	z = n
P:
	ah = int32(uint32(z) >> 1)
	ai = ah + y
	aj = 4
	ak = x + ai<<(uint(aj)%32)
	aW = *(*int32)(unsafe.Add(a, uint32(ak)))
	A = *(*int32)(unsafe.Add(a, uint32(ak+aj)))
	if uint32(A) < uint32(d) {
		goto Q
	}
	al = d
R:
	am = Fn12675(m, aW, c, al)
	a = m.M
	if am != 0 {
		goto S
	}
	an = A - d
T:
	if 0 < an {
		goto U
	}
	B = ai
V:
	C = z - ah
	if 1 < uint32(C) {
		y = B
		z = C
		goto P
	}
	o = B
	ao = C
O:
	ap = 4
	p = x + o<<(uint(ap)%32)
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	D = *(*int32)(unsafe.Add(a, uint32(p+ap)))
	if uint32(D) < uint32(d) {
		goto W
	}
	aq = d
X:
	ar = Fn12675(m, aX, c, aq)
	a = m.M
	if ar != 0 {
		goto Y
	}
	as = D - d
Z:
	if as != 0 {
		E = h
		F = ao
		goto g
	}
	if uint32(n) <= uint32(o) {
		goto aa
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	E = aZ
	F = aY
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if at == 0 {
		goto ab
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0
	goto a
r:
	O = N
	goto s
t:
	l = 0
	goto u
v:
	R = r
	goto w
x:
	T = S
	goto y
z:
	s = l
	goto A
M:
	ag = 7
	Fn8611(m, ag, ag, 19951276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	W = t
	goto C
D:
	Y = X
	goto E
F:
	u = s
	goto G
H:
	aa = v
	goto I
J:
	w = ab
	goto K
N:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(a2)
	goto a
aa:
	Fn8611(m, o, n, 19830852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	al = A
	goto R
S:
	an = am
	goto T
U:
	B = y
	goto V
W:
	aq = D
	goto X
Y:
	as = ar
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(au)
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a1 == au {
		goto f
	}
	goto d
	goto d
}
func Fn12200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aN, b, E, x, aj, j, F, c, aO, G, aP, k, aQ, f, ak, aR int32
	var al, am, H, an, I, aS, aT, aU, aV, ao, J, aW, ap, aX, aY, aq int32
	var l, aZ, a0, a1, a2, a3, a4, ar, a5, n, a6, h, y, z, K, L int32
	var N, a7, o, A, as, a8, at, O, a9, ba, P, au, Q, p, av, R int32
	var S, bb, bc, T, aw, bd, be, bf, d, q, U, ax, ay, V, bg, az int32
	var bh, g, aA, bi, aB, aC, W, aD, X, bj, bk, bl, bm, bn, Y, aE int32
	var bo, r, bp, Z, bq, aF, aG, br, bs, bt, s, bu, i, B, C, aa int32
	var ab, ac, bv, t, D, aH, bw, aI, ad, bx, by, ae, aJ, af, u, aK int32
	var ag, ah, bz, bA, ai, aL, bB, bC, bD, e, bE, aM, v, bF, bG, bH int32
	var bI, bJ, bK, w int32
	_ = aO
	aN = m.G0
	b = aN - 16
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(x) <= uint32(E) {
		goto j
	}
	aj = 1
	j = E + aj
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = int32(*(*int8)(unsafe.Add(a, uint32(F+E))))
	aO = base.B2i32(-1 < c)
	if -1 < c {
		goto k
	}
	G = 2
l:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(G) <= uint32(aP-k) {
		goto e
	}
	aQ = m.G0
	f = aQ - 16
	m.G0 = f
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = ak << 1
	am = G + k
	if uint32(am) < uint32(al) {
		goto m
	}
	H = am
n:
	an = 8
	if uint32(an) < uint32(H) {
		goto o
	}
	I = an
p:
	Fn12193(m, f+4, ak, aR, I)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aS != 1 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, aT, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 16
	return w
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 13
	bE = m.G0
	aM = 16
	v = bE - aM
	m.G0 = v
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn12196(m, v+8, bF, bG, bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bK = Fn12194(m, b+4, bI, bJ)
	a = m.M
	m.G0 = v + aM
	w = bK
	goto c
r:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(c)
	ar = k + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ar
	if c != 48 {
		goto s
	}
	if uint32(x) <= uint32(j) {
		goto t
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F+j))))
	if uint32((a5+-48)&255) < 10 {
		goto u
	}
t:
	n = 0
	a6 = m.G0
	h = a6 - 16
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(z) <= uint32(y) {
		d = n
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+y))))
	if L == 101 {
		goto g
	}
	if L == 69 {
		goto g
	}
	if L != 46 {
		d = n
		goto a
	}
	N = y + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a7 != o {
		goto v
	}
	Fn12192(m, l1, o, 1)
	a = m.M
v:
	A = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = 46
	*(*uint8)(unsafe.Add(a, uint32(as+o))) = uint8(a8)
	if uint32(z) <= uint32(N) {
		goto w
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(K+N))))
	if 9 < uint32((at+-48)&255) {
		goto x
	}
	O = y + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a9 != A {
		P = as
		goto y
	}
	Fn12192(m, l1, A, 1)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = ba
y:
	au = o + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = au
	*(*uint8)(unsafe.Add(a, uint32(P+A))) = uint8(at)
	if O == z {
		d = n
		goto a
	}
	Q = O
	p = au
	av = P
z:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(K+Q))))
	if uint32((R+-48)&255) < 10 {
		goto A
	}
	if R|32 != 101 {
		d = n
		goto a
	}
g:
	bf = Fn12202(m, l0, l1)
	a = m.M
	d = bf
a:
	m.G0 = h + 16
	w = d
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	aY = m.G0
	aq = 16
	l = aY - aq
	m.G0 = l
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn12196(m, l+8, aZ, a0, a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a4 = Fn12194(m, b+4, a2, a3)
	a = m.M
	m.G0 = l + aq
	w = a4
	goto c
e:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = ao + k
	if -1 < c {
		goto r
	}
	aW = c & 191
	*(*uint8)(unsafe.Add(a, uint32(J)+1)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k + 2
	ap = 192
	aX = int32(uint32(c&ap)>>6) | ap
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aX)
	goto f
k:
	G = aj
	goto l
m:
	H = al
	goto n
o:
	I = H
	goto p
q:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aV
	m.G0 = f + 16
	goto e
d:
	s = 0
	bu = m.G0
	i = bu - 16
	m.G0 = i
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(C) <= uint32(B) {
		e = s
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+B))))
	if ab == 101 {
		goto h
	}
	if ab == 69 {
		goto h
	}
	if ab != 46 {
		e = s
		goto b
	}
	ac = B + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ac
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bv != t {
		goto B
	}
	Fn12192(m, l1, t, 1)
	a = m.M
B:
	D = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = 46
	*(*uint8)(unsafe.Add(a, uint32(aH+t))) = uint8(bw)
	if uint32(C) <= uint32(ac) {
		goto C
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aa+ac))))
	if 9 < uint32((aI+-48)&255) {
		goto D
	}
	ad = B + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ad
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bx != D {
		ae = aH
		goto E
	}
	Fn12192(m, l1, D, 1)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = by
E:
	aJ = t + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aJ
	*(*uint8)(unsafe.Add(a, uint32(ae+D))) = uint8(aI)
	if ad == C {
		e = s
		goto b
	}
	af = ad
	u = aJ
	aK = ae
F:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(aa+af))))
	if uint32((ag+-48)&255) < 10 {
		goto G
	}
	if ag|32 != 101 {
		e = s
		goto b
	}
h:
	bD = Fn12202(m, l0, l1)
	a = m.M
	e = bD
b:
	m.G0 = i + 16
	w = e
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 13
	bo = m.G0
	r = bo - 16
	m.G0 = r
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = bq + 1
	if uint32(Z) < uint32(aF) {
		goto H
	}
	aG = aF
I:
	Fn12196(m, r+8, bp, Z, aG)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bt = Fn12194(m, b+4, br, bs)
	a = m.M
	m.G0 = r + 16
	w = bt
	goto c
s:
	if 8 < uint32((c+-49)&255) {
		goto f
	}
	if uint32(x) <= uint32(j) {
		goto d
	}
	q = ar
	U = j
	ax = ao
J:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(F+U))))
	if 10 <= uint32((ay+-48)&255) {
		goto d
	}
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = V
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q != bg {
		Y = ax
		goto i
	}
	az = 1
	bh = m.G0
	g = bh - 16
	m.G0 = g
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = aA << (uint(az) % 32)
	aC = az + q
	if uint32(aC) < uint32(aB) {
		goto K
	}
	W = aC
L:
	aD = 8
	if uint32(aD) < uint32(W) {
		goto M
	}
	X = aD
N:
	Fn12193(m, g+4, aA, bi, X)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bj != 1 {
		goto O
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, bk, bl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 5
	be = Fn12195(m, l0, h+4)
	a = m.M
	d = be
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 13
	bd = Fn12195(m, l0, h+4)
	a = m.M
	d = bd
	goto a
A:
	S = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p != bb {
		T = av
		goto P
	}
	Fn12192(m, l1, p, 1)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = bc
P:
	aw = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aw
	*(*uint8)(unsafe.Add(a, uint32(T+p))) = uint8(R)
	if z != S {
		Q = S
		p = aw
		av = T
		goto z
	}
	d = n
	goto a
i:
	aE = q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aE
	*(*uint8)(unsafe.Add(a, uint32(Y+q))) = uint8(ay)
	if x != V {
		q = aE
		U = V
		ax = Y
		goto J
	}
	goto d
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = bn
	goto i
K:
	W = aB
	goto L
M:
	X = W
	goto N
O:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bm
	m.G0 = g + 16
	goto Q
H:
	aG = Z
	goto I
C:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 5
	bC = Fn12195(m, l0, i+4)
	a = m.M
	e = bC
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 13
	bB = Fn12195(m, l0, i+4)
	a = m.M
	e = bB
	goto b
G:
	ah = af + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u != bz {
		ai = aK
		goto R
	}
	Fn12192(m, l1, u, 1)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = bA
R:
	aL = u + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aL
	*(*uint8)(unsafe.Add(a, uint32(ai+u))) = uint8(ag)
	if C != ah {
		af = ah
		u = aL
		aK = ai
		goto F
	}
	e = s
	goto b
}
func Fn12269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, e, H, g, I, h, c, J, f, o, w, K, d, L, p, x int32
	var N, O, P, Q, y, i, R, j, k, S, b, z, q, r, T, A int32
	var s, l, U, B, V, C, W, t int32
	var n, D, E, u, F, v int64
	G = m.G0
	e = G - 16
	m.G0 = e
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if I != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	if l2 == 0 {
		A = l2
		goto b
	}
	h = l1
	c = l2
f:
	J = m.G0
	f = J - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	o = Fn12360(m, 2, f+8, 1, f+4)
	a = m.M
	if o == 0 {
		goto g
	}
	if o == 76 {
		goto h
	}
	w = o
i:
	*(*int32)(unsafe.Add(a, _consts[5])) = w
	d = -1
j:
	m.G0 = f + 16
	if d != -1 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, _consts[137]))
	if L == 20103312 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = 20103312
l:
	p = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(p)
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(p)
	N = *(*int32)(unsafe.Add(a, _consts[137]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if P != 0 {
		y = h
		i = c
		goto c
	}
	z = e + 8
m:
	u = *(*int64)(unsafe.Add(a, uint32(z)))
	F = u & 4294967040
	q = base.I32_wrap_i64(int64(uint64(u) >> 32))
	r = base.I32_wrap_i64(u)
	if r&255 != 0 {
		s = q
		v = F
		l = r
		goto a
	}
	if q != 8 {
		s = q
		v = F
		l = r
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = T + 1
	t = 0
d:
	m.G0 = e + 16
	return t
a:
	U = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = U + 1
	B = 255
	if l&B != B {
		goto n
	}
	t = 0
	goto d
b:
	s = A
	v = 0
	l = 255
	goto a
o:
	k = 20105040
	S = m.G0
	b = S - 32
	m.G0 = b
	if uint32(c) < uint32(d) {
		goto p
	}
	if uint32(c) < uint32(c) {
		goto q
	}
	n = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(d) <= uint32(c) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = m.G0
	j = R - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(j+15)
	Fn8594(m, 16780778, j, 20105024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if i == 0 {
		A = i
		goto b
	}
	h = y
	c = i
	goto f
k:
	Q = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	if d != 0 {
		goto s
	}
	z = 20104552
	goto m
g:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = K
	goto j
h:
	w = 8
	goto i
s:
	if uint32(c) < uint32(d) {
		goto o
	}
	y = h + d
	i = c - d
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	E = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	D = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if V != 3 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.T0[W].(func(*base.Module, int32))(m, C)
	a = m.M
t:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(s)<<32 | v | base.I64_extend_i32_u(l)&255
	t = 1
	goto d
}
func Fn12320(m *base.Module, l0 int32, l1 int32) int32 {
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
	D = Fn12350(m, l0, p, q, o)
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
	*(*int32)(unsafe.Add(a, _consts[5])) = c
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
	Fn12736(m, d, G, h, k, h)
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
	Fn12736(m, e, Q, i, n, i)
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
	Fn12739(m, d+16, -1, 9223372036854775807, G, h)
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
	Fn12739(m, e+16, -1, 9223372036854775807, Q, i)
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
func Fn12502(m *base.Module, l0 int32, l1 int32) int32 {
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
	ab = Fn12711(m, b, i, v, v, v)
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
	ae = Fn12712(m, b, 1, 0)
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
	aj = Fn12711(m, n, g, A, A, A)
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
	al = Fn12712(m, B, 1, 0)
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
func Fn12506(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, w, h, x, y, e, b, k, z, l, f, A, B, n, o, g int32
	var C, p, q, D, r, E, s, t, i, u, v, j, d int32
	_ = C
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, _consts[40]))
	if w == 20541328 {
		goto e
	}
	h = 20541328
	*(*int32)(unsafe.Add(a, _consts[40])) = h
	x = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = x
	*(*int32)(unsafe.Add(a, _consts[139])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[140])) = 16777216
	y = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[142])) = y
	*(*int32)(unsafe.Add(a, _consts[143])) = 8388608
	*(*int32)(unsafe.Add(a, _consts[144])) = h
	*(*int32)(unsafe.Add(a, _consts[145])) = h
e:
	e = *(*int32)(unsafe.Add(a, _consts[41]))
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
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
	if c&4 != 0 {
		goto g
	}
	s = 10
h:
	return s
a:
	return d
d:
	i = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	u = 20541400
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	v = l0 + 16
	if i == u {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = v
i:
	*(*int32)(unsafe.Add(a, _consts[147])) = v
	j = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = j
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
	A = *(*int32)(unsafe.Add(a, _consts[146]))
	if A != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = -12
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[42])) = l0 + 16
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
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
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
func Fn12587(m *base.Module, l0 float64) float64 {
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
