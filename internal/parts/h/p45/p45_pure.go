//go:build !arm64 && !amd64

package p45

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44"
	"math"
	"unsafe"
)

func Fn46(m *base.Module) int32 {
	a := m.M
	var aw, b, ax, c, ay, F, v, z, A, az, aA, G, B, H, I, J int32
	var K, w, aB, aC, aD, t, aE, aF, L, aG, C, u, x, y, aH, aI int32
	var d, N, O, aJ, k, aK, P, aL, e, Q, R, aM, l, aN, S, aO int32
	var f, T, U, aP, n, aQ, V, aR, g, W, X, aS, o, aT, Y, aU int32
	var h, Z, aa, aV, p, aW, ab, aX, i, ac, ad, aY, q, aZ, ae, a0 int32
	var j, af, ag, a1, r, a2, ah, a3, ai, a4, aj, ak, a5, a6, al, D int32
	var a7, am, E int32
	var an, ao, s, a8, a9, ap, ba, bb, aq, bc, bd, ar, be, bf, as, bg int64
	var bh, at, bi, bj, au, bk, bl, av, bm, bn int64
	_, _, _ = aE, aG, a7
	aw = m.G0
	b = aw - 352
	m.G0 = b
	ax = m.G0
	c = ax - 16
	m.G0 = c
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if ay != 0 {
		Fn5245(m, 16938763, 17020737)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		an = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = an
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(c))) = 16851764
		F = 2
		v = 0
		for {
			z = F + -1
			A = v + 8
			az = *(*int32)(unsafe.Add(a, uint32(c+v)))
			if az != 0 {
				F = z
				v = A
				continue
			}
			break
			break
		}
		if z == 1 {
		} else {
			E = 0
			aA = *(*int32)(unsafe.Add(a, _consts[1]))
			G = E - z
			B = E
			H = v + E
			for {
				I = G + 1
				J = 8
				K = H + J
				w = B + J
				aB = *(*int32)(unsafe.Add(a, uint32(aA+B)))
				if aB != 0 {
					G = I
					B = w
					H = K
					continue
				}
				break
				break
			}
			if 536870910 < uint32(I) {
			} else {
				aC = 0
				aD = *(*int32)(unsafe.Add(a, _consts[2]))
				t = Fn2552(m, aD, K)
				a = m.M
				if t == aC {
				} else {
					aE = 0
					aF = *(*int32)(unsafe.Add(a, _consts[2]))
					L = *(*int32)(unsafe.Add(a, _consts[1]))
					if aF == L {
					} else {
						if w == 0 {
						} else {
							base.MemoryCopy(m, t, L, w)
						}
					}
					if A == 0 {
					} else {
						base.MemoryCopy(m, t+w+-8, c, A)
					}
					aG = 0
					*(*int32)(unsafe.Add(a, _consts[1])) = t
					*(*int32)(unsafe.Add(a, _consts[2])) = t
				}
			}
		}
		m.G0 = c + 16
		C = 0
		base.MemoryFill(m, b+72, C, int32(268))
		ao = -1
		*(*int64)(unsafe.Add(a, uint32(b+76))) = ao
		*(*int64)(unsafe.Add(a, uint32(b+84))) = ao
		*(*int64)(unsafe.Add(a, uint32(b+92))) = 8589934591
		*(*int64)(unsafe.Add(a, uint32(b+340))) = 4294967297
		*(*int32)(unsafe.Add(a, uint32(b+348))) = C
		u = 1
		*(*int32)(unsafe.Add(a, uint32(b+232))) = u
		*(*int32)(unsafe.Add(a, uint32(b+256))) = -1
		s = 0
		*(*int64)(unsafe.Add(a, uint32(b+180))) = s
		*(*int32)(unsafe.Add(a, uint32(b+168))) = u
		*(*int64)(unsafe.Add(a, uint32(b+188))) = s
		*(*int64)(unsafe.Add(a, uint32(b+248))) = -4294967296
		*(*int32)(unsafe.Add(a, uint32(b+216))) = u
		*(*int32)(unsafe.Add(a, uint32(b+196))) = u
		*(*int64)(unsafe.Add(a, uint32(b+204))) = s
		*(*int64)(unsafe.Add(a, uint32(b+48))) = 4294967299
		*(*int64)(unsafe.Add(a, uint32(b+56))) = s
		*(*int64)(unsafe.Add(a, uint32(b+64))) = s
		*(*int64)(unsafe.Add(a, uint32(b+80))) = s
		*(*int32)(unsafe.Add(a, uint32(b+240))) = 4300
		*(*int32)(unsafe.Add(a, uint32(b+260))) = C
		*(*int32)(unsafe.Add(a, uint32(b+236))) = u
		x = 0
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+168)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+280)) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
		y = b + 284
		aH = *(*int32)(unsafe.Add(a, uint32(y)))
		Fn4872(m, b+32, y, aH, 17038684)
		a = m.M
		aI = *(*int32)(unsafe.Add(a, uint32(y)))
		Fn4872(m, b+32, y, aI, 17038748)
		a = m.M
		d = b + 32
		N = b + 264
		O = 0
		aJ = m.G0
		k = aJ - 16
		m.G0 = k
		Fn5221(m, k, b+48, O)
		a = m.M
		aK = *(*int32)(unsafe.Add(a, uint32(k)))
		if aK == O {
			P = Fn2583(m, 17038768)
			a = m.M
			if P != 0 {
				aL = *(*int32)(unsafe.Add(a, uint32(N)))
				Fn2578(m, aL)
				a = m.M
				ap = 0
				*(*int64)(unsafe.Add(a, uint32(d))) = ap
				*(*int32)(unsafe.Add(a, uint32(N))) = P
				*(*int64)(unsafe.Add(a, uint32(d)+8)) = ap
			} else {
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
				*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16929571
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16878784
				*(*int32)(unsafe.Add(a, uint32(d))) = 1
			}
		} else {
			a8 = *(*int64)(unsafe.Add(a, uint32(k)+8))
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = a8
			a9 = *(*int64)(unsafe.Add(a, uint32(k)))
			*(*int64)(unsafe.Add(a, uint32(d))) = a9
		}
		m.G0 = k + 16
		e = b + 32
		Q = b + 304
		R = 0
		aM = m.G0
		l = aM - 16
		m.G0 = l
		Fn5221(m, l, b+48, R)
		a = m.M
		aN = *(*int32)(unsafe.Add(a, uint32(l)))
		if aN == R {
			S = Fn2583(m, 17038796)
			a = m.M
			if S != 0 {
				aO = *(*int32)(unsafe.Add(a, uint32(Q)))
				Fn2578(m, aO)
				a = m.M
				aq = 0
				*(*int64)(unsafe.Add(a, uint32(e))) = aq
				*(*int32)(unsafe.Add(a, uint32(Q))) = S
				*(*int64)(unsafe.Add(a, uint32(e)+8)) = aq
			} else {
				*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
				*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16929571
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16878784
				*(*int32)(unsafe.Add(a, uint32(e))) = 1
			}
		} else {
			ba = *(*int64)(unsafe.Add(a, uint32(l)+8))
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = ba
			bb = *(*int64)(unsafe.Add(a, uint32(l)))
			*(*int64)(unsafe.Add(a, uint32(e))) = bb
		}
		m.G0 = l + 16
		f = b + 32
		T = b + 312
		U = 0
		aP = m.G0
		n = aP - 16
		m.G0 = n
		Fn5221(m, n, b+48, U)
		a = m.M
		aQ = *(*int32)(unsafe.Add(a, uint32(n)))
		if aQ == U {
			V = Fn2583(m, 17038796)
			a = m.M
			if V != 0 {
				aR = *(*int32)(unsafe.Add(a, uint32(T)))
				Fn2578(m, aR)
				a = m.M
				ar = 0
				*(*int64)(unsafe.Add(a, uint32(f))) = ar
				*(*int32)(unsafe.Add(a, uint32(T))) = V
				*(*int64)(unsafe.Add(a, uint32(f)+8)) = ar
			} else {
				*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
				*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16929571
				*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16878784
				*(*int32)(unsafe.Add(a, uint32(f))) = 1
			}
		} else {
			bc = *(*int64)(unsafe.Add(a, uint32(n)+8))
			*(*int64)(unsafe.Add(a, uint32(f)+8)) = bc
			bd = *(*int64)(unsafe.Add(a, uint32(n)))
			*(*int64)(unsafe.Add(a, uint32(f))) = bd
		}
		m.G0 = n + 16
		g = b + 32
		W = b + 308
		X = 0
		aS = m.G0
		o = aS - 16
		m.G0 = o
		Fn5221(m, o, b+48, X)
		a = m.M
		aT = *(*int32)(unsafe.Add(a, uint32(o)))
		if aT == X {
			Y = Fn2583(m, 17038796)
			a = m.M
			if Y != 0 {
				aU = *(*int32)(unsafe.Add(a, uint32(W)))
				Fn2578(m, aU)
				a = m.M
				as = 0
				*(*int64)(unsafe.Add(a, uint32(g))) = as
				*(*int32)(unsafe.Add(a, uint32(W))) = Y
				*(*int64)(unsafe.Add(a, uint32(g)+8)) = as
			} else {
				*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
				*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16929571
				*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16878784
				*(*int32)(unsafe.Add(a, uint32(g))) = 1
			}
		} else {
			be = *(*int64)(unsafe.Add(a, uint32(o)+8))
			*(*int64)(unsafe.Add(a, uint32(g)+8)) = be
			bf = *(*int64)(unsafe.Add(a, uint32(o)))
			*(*int64)(unsafe.Add(a, uint32(g))) = bf
		}
		m.G0 = o + 16
		h = b + 32
		Z = b + 316
		aa = 0
		aV = m.G0
		p = aV - 16
		m.G0 = p
		Fn5221(m, p, b+48, aa)
		a = m.M
		aW = *(*int32)(unsafe.Add(a, uint32(p)))
		if aW == aa {
			ab = Fn2583(m, 17038796)
			a = m.M
			if ab != 0 {
				aX = *(*int32)(unsafe.Add(a, uint32(Z)))
				Fn2578(m, aX)
				a = m.M
				at = 0
				*(*int64)(unsafe.Add(a, uint32(h))) = at
				*(*int32)(unsafe.Add(a, uint32(Z))) = ab
				*(*int64)(unsafe.Add(a, uint32(h)+8)) = at
			} else {
				*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16929571
				*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16878784
				*(*int32)(unsafe.Add(a, uint32(h))) = 1
			}
		} else {
			bg = *(*int64)(unsafe.Add(a, uint32(p)+8))
			*(*int64)(unsafe.Add(a, uint32(h)+8)) = bg
			bh = *(*int64)(unsafe.Add(a, uint32(p)))
			*(*int64)(unsafe.Add(a, uint32(h))) = bh
		}
		m.G0 = p + 16
		i = b + 32
		ac = b + 292
		ad = 0
		aY = m.G0
		q = aY - 16
		m.G0 = q
		Fn5221(m, q, b+48, ad)
		a = m.M
		aZ = *(*int32)(unsafe.Add(a, uint32(q)))
		if aZ == ad {
			ae = Fn2583(m, 17038804)
			a = m.M
			if ae != 0 {
				a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
				Fn2578(m, a0)
				a = m.M
				au = 0
				*(*int64)(unsafe.Add(a, uint32(i))) = au
				*(*int32)(unsafe.Add(a, uint32(ac))) = ae
				*(*int64)(unsafe.Add(a, uint32(i)+8)) = au
			} else {
				*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
				*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16929571
				*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16878784
				*(*int32)(unsafe.Add(a, uint32(i))) = 1
			}
		} else {
			bi = *(*int64)(unsafe.Add(a, uint32(q)+8))
			*(*int64)(unsafe.Add(a, uint32(i)+8)) = bi
			bj = *(*int64)(unsafe.Add(a, uint32(q)))
			*(*int64)(unsafe.Add(a, uint32(i))) = bj
		}
		m.G0 = q + 16
		j = b + 32
		af = b + 296
		ag = 0
		a1 = m.G0
		r = a1 - 16
		m.G0 = r
		Fn5221(m, r, b+48, ag)
		a = m.M
		a2 = *(*int32)(unsafe.Add(a, uint32(r)))
		if a2 == ag {
			ah = Fn2583(m, 17038824)
			a = m.M
			if ah != 0 {
				a3 = *(*int32)(unsafe.Add(a, uint32(af)))
				Fn2578(m, a3)
				a = m.M
				av = 0
				*(*int64)(unsafe.Add(a, uint32(j))) = av
				*(*int32)(unsafe.Add(a, uint32(af))) = ah
				*(*int64)(unsafe.Add(a, uint32(j)+8)) = av
			} else {
				*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
				*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16929571
				*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16878784
				*(*int32)(unsafe.Add(a, uint32(j))) = 1
			}
		} else {
			bk = *(*int64)(unsafe.Add(a, uint32(r)+8))
			*(*int64)(unsafe.Add(a, uint32(j)+8)) = bk
			bl = *(*int64)(unsafe.Add(a, uint32(r)))
			*(*int64)(unsafe.Add(a, uint32(j))) = bl
		}
		m.G0 = r + 16
		ai = b + 48
		Fn5222(m, b+32, ai)
		a = m.M
		Fn4878(m, ai)
		a = m.M
		bm = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
		bn = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
		a4 = *(*int32)(unsafe.Add(a, uint32(b+16)))
		if base.B2i32(a4 != 0) == 0 {
			am = x
		} else {
			aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
			if aj != 0 {
				ak = aj
			} else {
				ak = 16977880
			}
			*(*int32)(unsafe.Add(a, uint32(b))) = ak
			a5 = *(*int32)(unsafe.Add(a, _consts[3]))
			a6 = m.G0
			al = 16
			D = a6 - al
			m.G0 = D
			*(*int32)(unsafe.Add(a, uint32(D)+12)) = b
			a7 = Fn9572(m, a5, 17033692, b)
			a = m.M
			m.G0 = D + al
			am = -1
		}
		m.G0 = b + 352
		return am
	}
}
func Fn139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var g, y, l, z, A, B, Z, C, D, aa, ab, n, E, F, d, ac int32
	var ad, o, ae, p, e, af, f, G, H, q, k, r, ag, I, J, ah int32
	var ai, K, L, h, aj, ak, al, am, c, N, an, s, t, ao, u, O int32
	var P, i, Q, R, ap, aq, b, S, v, w, T, U, V, W, X, ar int32
	var as, Y, j, x int32
	_, _, _ = ad, ae, af
	if l2 == 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1 <= g {
		goto g
	}
	d = 0
h:
	if d == g {
		h = l2
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(d) < 1073741825 {
		goto i
	}
	ad = Fn4493(m)
	a = m.M
	f = 0
a:
	if f != 0 {
		goto j
	}
	return 0
g:
	y = 0
	l = l2 + 8
	z = g
k:
	A = 1
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if Z != 22 {
		n = A
		goto c
	}
	C = 4
	D = *(*int32)(unsafe.Add(a, uint32(B+C)))
	aa = *(*int32)(unsafe.Add(a, uint32(D+C)))
	if aa != 19646544 {
		n = A
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D+8)))
	n = base.B2i32(ab != 0)
c:
	E = n + y
	F = z + -1
	if F != 0 {
		y = E
		l = l + 4
		z = F
		goto k
	}
	d = E
	goto h
b:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	switch aj {
	case 0:
		goto d
	case 1:
		goto l
	default:
	}
m:
	an = Fn140(m, l0, h, l3, l4, l5, l6, l7)
	a = m.M
	s = an
n:
	t = 0
	if s == t {
		x = t
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	O = 8
	P = 4
	i = *(*int32)(unsafe.Add(a, uint32(u+P)))
	Q = *(*int32)(unsafe.Add(a, uint32(i+P)))
	R = Q + O
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ap) < uint32(R) {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i+12)))
	T = i
	U = Q
	V = R
	W = aq
p:
	*(*int32)(unsafe.Add(a, uint32(T+4))) = V
	X = W + U
	if X != 0 {
		goto q
	}
r:
	ar = Fn4493(m)
	a = m.M
	j = ar
s:
	if j == 0 {
		x = t
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j+4))) = ao
	x = j
e:
	return x
j:
	if g < 1 {
		goto t
	}
	G = 8
	H = g
	q = l2 + G
	k = 0
u:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if ag != 22 {
		goto f
	}
	I = 4
	J = *(*int32)(unsafe.Add(a, uint32(r+I)))
	ah = *(*int32)(unsafe.Add(a, uint32(J+I)))
	if ah != 19646544 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if ai == 0 {
		K = k
		goto v
	}
f:
	*(*int32)(unsafe.Add(a, uint32(f+G+k<<2))) = r
	K = k + 1
v:
	L = H + -1
	if L != 0 {
		H = L
		q = q + 4
		k = K
		goto u
	}
t:
	h = f
	goto b
i:
	if d != 0 {
		goto w
	}
	o = 0
x:
	if !(uint32(o) < 4294967284) {
		ae = Fn4493(m)
		a = m.M
		f = 0
		goto a
	}
	p = o + 12
	e = Fn5197(m, ac, p)
	a = m.M
	if e != 0 {
		goto y
	}
	af = Fn4493(m)
	a = m.M
	f = 0
	goto a
w:
	o = d<<2 + -4
	goto x
y:
	if p == 0 {
		goto z
	}
	base.MemoryFill(m, e, int32(0), p)
z:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	f = e
	goto a
d:
	am = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = Fn5197(m, am, 36)
	a = m.M
	if c == 0 {
		goto A
	}
	N = 20
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l6
	*(*int32)(unsafe.Add(a, uint32(c+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+N))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+4))) = h
A:
	s = c
	goto n
l:
	ak = *(*int32)(unsafe.Add(a, uint32(h+8)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al != 22 {
		goto m
	}
	goto d
q:
	as = *(*int32)(unsafe.Add(a, uint32(u+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(as+8)))
	if Y == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = Y
B:
	j = X
	goto s
o:
	b = Fn2579(m, 8208)
	a = m.M
	if b == 0 {
		goto r
	}
	S = 8
	*(*int32)(unsafe.Add(a, uint32(b+S))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	v = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = v
	*(*int32)(unsafe.Add(a, uint32(i+S))) = b
	w = (b+23)&-8 - v
	*(*int32)(unsafe.Add(a, uint32(b+4))) = w
	T = b
	U = w
	V = w + O
	W = v
	goto p
}
func Fn216(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, ah, y, z, e, i, A, B, ai, C, D, E, F, aj, ak, f int32
	var al, am, an, ao, G, ap, aq, j, H, ar, as, at, k, au, I, av int32
	var J, K, l, L, aw, ax, ay, n, az, N, aA, O, P, o, Q, p int32
	var aB, q, R, r, S, T, g, U, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, b, c, aL, V, aM, W, aN, X, aO, Y, aP, Z, aa, aQ, aR int32
	var s, aS, t, aT, aU, aV, aW, ab, aX, aY, aZ, ac, a0, a1, ad, u int32
	var a2, a3, ae, v, a4, w, a5, a6, d, af, a7, h, ag, a8 int32
	x = l0 + 92
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	y = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z + 1
	if z == 4000 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	if e != 0 {
		goto n
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ak != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != al {
		goto i
	}
	am = Fn64(m, l0)
	a = m.M
	if -1 < am {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	h = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0+92))) = ah
	ag = l0 + 88
	a8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a8 + -1
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aj, 16891482)
	a = m.M
	goto h
n:
	i = m.G0
	A = *(*int32)(unsafe.Add(a, uint32(e+788)))
	B = 8192
	if uint32(A+B) < uint32(i) {
		F = 0
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if ai != 0 {
		D = 1
		E = A
		goto q
	}
	Fn4007(m, e)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(e+788)))
	D = base.B2i32(uint32(i) <= uint32(C+B))
	E = C
q:
	F = D & base.B2i32(uint32(E+-16384) <= uint32(i))
p:
	m.G0 = i
	if F == 0 {
		goto h
	}
	goto g
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(ao+f<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(G+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(G+12)))
	j = Fn213(m, l0)
	a = m.M
	if j == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if H != ar {
		k = H
		goto r
	}
	as = Fn64(m, l0)
	a = m.M
	if as < 0 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = at
r:
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = *(*int32)(unsafe.Add(a, uint32(au+k<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	if av != 700 {
		J = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	J = I
t:
	K = J
u:
	if K == 0 {
		goto b
	}
	l = Fn213(m, l0)
	a = m.M
	if l == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != aw {
		n = L
		goto v
	}
	ax = Fn64(m, l0)
	a = m.M
	if ax < 0 {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = ay
v:
	az = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(az+n<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	if aA != 704 {
		O = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	O = N
x:
	P = O
y:
	if P == 0 {
		goto b
	}
	o = Fn165(m, l0)
	a = m.M
	if o == 0 {
		goto b
	}
	Q = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p+-1 < Q {
		g = Q
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = p<<2 + aB + -4
	R = p
z:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(S+-4) < 3 {
		goto A
	}
	if S != 0 {
		g = r
		goto j
	}
A:
	T = R + -1
	if 0 < T {
		q = q + -4
		R = T
		goto z
	}
	g = r
j:
	if g == 0 {
		goto a
	}
	U = 20
	aC = *(*int32)(unsafe.Add(a, uint32(g+U)))
	aD = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+U)))
	if l != 0 {
		goto B
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aG, 16848752)
	a = m.M
	c = aF
e:
	if c == 0 {
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aL == 0 {
		h = c
		goto d
	}
C:
	V = 0
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	W = *(*int32)(unsafe.Add(a, uint32(aM+88)))
	if W == V {
		X = V
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = aN
D:
	if X == 0 {
		h = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
o:
	an = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if an != 0 {
		goto a
	}
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO != 0 {
		goto a
	}
	Y = Fn213(m, l0)
	a = m.M
	if Y != 0 {
		h = Y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP != 0 {
		goto a
	}
	Z = l0 + 88
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa + 1
	if aa == 4000 {
		goto E
	}
	aQ = Fn5331(m)
	a = m.M
	aR = Fn4006(m, aQ, 1)
	a = m.M
	if aR == 0 {
		goto F
	}
E:
	Fn95(m, l0)
	a = m.M
F:
	s = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS != 0 {
		d = s
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if t != aT {
		goto k
	}
	aU = Fn64(m, l0)
	a = m.M
	if -1 < aU {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
l:
	d = 0
c:
	af = l0 + 88
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a7 + -1
	if d != 0 {
		h = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = 0
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	P = 0
	goto y
B:
	if j == 0 {
		aH = 0
		aI = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aI, 16848717)
		a = m.M
		c = aH
		goto e
	}
	if o == 0 {
		aJ = 0
		aK = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aK, 16848787)
		a = m.M
		c = aJ
		goto e
	}
	b = Fn5197(m, aE, 36)
	a = m.M
	if b == 0 {
		c = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 6
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aD
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aC
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ap
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aq
	*(*int32)(unsafe.Add(a, uint32(b+12))) = o
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l
	c = b
	goto e
k:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aW+t<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	aZ = Fn70(m, l0, 622)
	a = m.M
	if aZ == 0 {
		goto f
	}
	ac = Fn219(m, l0)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 != 0 {
		goto f
	}
	a1 = Fn70(m, l0, 11)
	a = m.M
	if a1 == 0 {
		goto f
	}
	ad = Fn165(m, l0)
	a = m.M
	if ad == 0 {
		goto f
	}
	u = Fn76(m, l0)
	a = m.M
	if u == 0 {
		d = s
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u+24)))
	a3 = *(*int32)(unsafe.Add(a, uint32(u+20)))
	if ac != 0 {
		v = ac
		goto m
	}
	ae = Fn123(m, l0)
	a = m.M
	if ae != 0 {
		v = ae
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	v = 0
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	w = Fn3774(m, v, ad, aY, aX, a3, a2, a4)
	a = m.M
	if w == 0 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a5 == 0 {
		d = w
		goto c
	}
H:
	a6 = Fn4469(m)
	a = m.M
	if a6 == 0 {
		d = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto l
G:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aV != 0 {
		d = s
		goto c
	}
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t
	goto l
}
func Fn234(m *base.Module, l0 int32) {
	a := m.M
	var p, q, b, d, r, s, aj, t, u, v, w, ak, al, am, x, y int32
	var an, c, e, z, A, ao, B, C, D, E, ap, aq, F, f, ar, as int32
	var at, i, au, G, av, H, I, aw, J, ax, ay, az, j, aA, K, aB int32
	var L, N, aC, O, aD, aE, aF, k, aG, P, aH, Q, R, S, aI, T int32
	var aJ, U, aK, aL, aM, l, aN, V, aO, W, g, n, X, aP, aQ, Y int32
	var Z, aR, aa, aS, o, ab, ac, ad, ae, aT, af, aU, ag, aV, ah, ai int32
	var aW, h int32
	_ = aT
	p = l0 + 88
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	if q == 4000 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto i
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if al == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	h = am
a:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = h + -1
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ak, 16891482)
	a = m.M
	goto e
i:
	d = m.G0
	r = *(*int32)(unsafe.Add(a, uint32(b+788)))
	s = 8192
	if uint32(r+s) < uint32(d) {
		w = 0
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if aj != 0 {
		u = 1
		v = r
		goto l
	}
	Fn4007(m, b)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b+788)))
	u = base.B2i32(uint32(d) <= uint32(t+s))
	v = t
l:
	w = u & base.B2i32(uint32(v+-16384) <= uint32(d))
k:
	m.G0 = d
	if w == 0 {
		goto e
	}
	goto d
j:
	x = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if y == 4000 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	if c != 0 {
		goto m
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aq != 0 {
		goto b
	}
	F = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != ar {
		i = f
		goto n
	}
	as = Fn64(m, l0)
	a = m.M
	if as < 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = at
n:
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(au+i<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if av != 14 {
		H = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	H = G
p:
	I = H
q:
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if J != ax {
		j = J
		goto r
	}
	ay = Fn64(m, l0)
	a = m.M
	if ay < 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = az
r:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(aA+j<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	if aB != 15 {
		L = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	L = K
t:
	N = L
u:
	if N != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if O != aD {
		k = O
		goto v
	}
	aE = Fn64(m, l0)
	a = m.M
	if aE < 0 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = aF
v:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aG+k<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	if aH != 31 {
		Q = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	Q = P
x:
	R = Q
y:
	if R != 0 {
		goto c
	}
b:
	S = l0 + 88
	aI = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aI + -1
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = an
	aW = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	h = aW
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ap, 16891482)
	a = m.M
	goto g
m:
	e = m.G0
	z = *(*int32)(unsafe.Add(a, uint32(c+788)))
	A = 8192
	if uint32(z+A) < uint32(e) {
		E = 0
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if ao != 0 {
		C = 1
		D = z
		goto A
	}
	Fn4007(m, c)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c+788)))
	C = base.B2i32(uint32(e) <= uint32(B+A))
	D = B
A:
	E = C & base.B2i32(uint32(D+-16384) <= uint32(e))
z:
	m.G0 = e
	if E == 0 {
		goto g
	}
	goto f
c:
	T = l0 + 88
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aJ + -1
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if U != aK {
		l = U
		goto B
	}
	aL = Fn64(m, l0)
	a = m.M
	if aL < 0 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = aM
B:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	V = *(*int32)(unsafe.Add(a, uint32(aN+l<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	if aO != 721 {
		W = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	W = V
D:
	g = W
E:
	if g == 0 {
		goto h
	}
	n = Fn233(m, l0)
	a = m.M
	if n == 0 {
		goto h
	}
	X = 0
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	aQ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Y = 16
	Z = *(*int32)(unsafe.Add(a, uint32(g+Y)))
	aR = *(*int32)(unsafe.Add(a, uint32(n+28)))
	aa = *(*int32)(unsafe.Add(a, uint32(n+32)))
	aS = m.G0
	o = aS - Y
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = X
	ab = -5
	if Z == ab {
		goto F
	}
	ac = Z + 1
G:
	ad = -5
	if aa == ad {
		goto H
	}
	ae = aa + 1
I:
	aT = Fn89(m, l0, aP, aQ, ac, aR, ae, 16923472, X)
	a = m.M
	m.G0 = o + 16
	af = 0
	aU = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = *(*int32)(unsafe.Add(a, uint32(aU+88)))
	if ag == af {
		ah = af
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = aV
J:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if ah == 0 {
		h = ai
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = ai
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	I = 0
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = 0
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	R = 0
	goto y
C:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto E
F:
	ac = ab
	goto G
H:
	ae = ad
	goto I
}
func Fn290(m *base.Module, l0 int32) {
	a := m.M
	var k, l, c, e, n, o, ab, p, q, r, s, ac, t, ad, u, g int32
	var ae, af, v, w, ag, ah, ai, h, aj, x, ak, y, z, A, B, d int32
	var f, C, D, al, E, F, G, H, am, an, I, ao, J, ap, aq, ar int32
	var K, as, at, au, L, av, aw, ax, i, ay, N, az, O, b, aA, P int32
	var aB, aC, Q, R, aD, S, aE, j, T, U, V, W, aF, X, aG, Y int32
	var aH, Z, aa, aI int32
	_ = aF
	k = l0 + 88
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l + 1
	if l == 4000 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	if c != 0 {
		goto i
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = l0 + 60
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if ad != 0 {
		goto a
	}
	u = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn308(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if ae != 0 {
		goto a
	}
	af = Fn289(m, l0)
	a = m.M
	if af == 0 {
		goto c
	}
	v = 12
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	if w != ag {
		h = w
		goto j
	}
	ah = Fn64(m, l0)
	a = m.M
	if ah < 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = ai
j:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(aj+h<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	if ak != v {
		y = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	y = x
l:
	z = y
m:
	if z == 0 {
		goto c
	}
	A = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + 1
	if B == 4000 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if d != 0 {
		goto n
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ac, 16891482)
	a = m.M
	goto f
i:
	e = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(c+788)))
	o = 8192
	if uint32(n+o) < uint32(e) {
		s = 0
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if ab != 0 {
		q = 1
		r = n
		goto p
	}
	Fn4007(m, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c+788)))
	q = base.B2i32(uint32(e) <= uint32(p+o))
	r = p
p:
	s = q & base.B2i32(uint32(r+-16384) <= uint32(e))
o:
	m.G0 = e
	if s == 0 {
		goto f
	}
	goto e
a:
	aa = l0 + 88
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + -1
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	at = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if at != 0 {
		goto a
	}
	au = Fn165(m, l0)
	a = m.M
	if au == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	av = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != av {
		i = L
		goto q
	}
	aw = Fn64(m, l0)
	a = m.M
	if aw < 0 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = ax
q:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(ay+i<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	if az != 11 {
		O = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	O = N
s:
	b = O
t:
	if b == 0 {
		goto d
	}
	aA = Fn66(m, 1, 23, l0)
	a = m.M
	if aA == 0 {
		goto d
	}
	P = 0
	aB = *(*int32)(unsafe.Add(a, _consts[7]))
	aC = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Q = 16
	R = *(*int32)(unsafe.Add(a, uint32(b+Q)))
	aD = *(*int32)(unsafe.Add(a, uint32(b+20)))
	S = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aE = m.G0
	j = aE - Q
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = P
	T = -5
	if R == T {
		goto u
	}
	U = R + 1
v:
	V = -5
	if S == V {
		goto w
	}
	W = S + 1
x:
	aF = Fn89(m, l0, aB, aC, U, aD, W, 17030818, P)
	a = m.M
	m.G0 = j + 16
	X = 0
	aG = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = *(*int32)(unsafe.Add(a, uint32(aG+88)))
	if Y == X {
		Z = X
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = aH
y:
	if Z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = 0
	goto m
h:
	an = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if an != 0 {
		goto b
	}
	I = l0 + 92
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if ao == 0 {
		goto b
	}
	J = l0 + 8
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn309(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if aq == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar != 0 {
		goto b
	}
	Fn308(m, l0)
	a = m.M
b:
	K = l0 + 88
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = as + -1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, am, 16891482)
	a = m.M
	goto h
n:
	f = m.G0
	C = *(*int32)(unsafe.Add(a, uint32(d+788)))
	D = 8192
	if uint32(C+D) < uint32(f) {
		H = 0
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if al != 0 {
		F = 1
		G = C
		goto A
	}
	Fn4007(m, d)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d+788)))
	F = base.B2i32(uint32(f) <= uint32(E+D))
	G = E
A:
	H = F & base.B2i32(uint32(G+-16384) <= uint32(f))
z:
	m.G0 = f
	if H == 0 {
		goto h
	}
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto t
u:
	U = T
	goto v
w:
	W = V
	goto x
}
func Fn306(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, d, f, w, x, au, y, z, A, B, av, C, aw, D, ax int32
	var E, F, e, g, G, H, ay, I, J, K, L, az, aA, N, k, aB int32
	var aC, aD, l, aE, O, aF, P, c, aG, Q, aH, aI, R, S, aJ, T int32
	var aK, n, U, V, W, X, aL, Y, aM, Z, aN, aa, aO, aP, ab, ac int32
	var aQ, aR, aS, ad, ae, o, p, af, aT, aU, aV, aW, aX, aY, aZ, q int32
	var a0, a1, r, ag, a2, a3, a4, a5, a6, a7, ah, a8, ai, a9, ba, aj int32
	var ak, bb, bc, h, bd, i, be, bf, bg, bh, al, am, bi, bj, bk, an int32
	var s, ao, bl, bm, bn, t, bo, bp, bq, ap, b, aq, br, ar, bs, as int32
	var j, at, bt int32
	_ = aL
	u = l0 + 88
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + 1
	if v == 4000 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if d != 0 {
		goto r
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	C = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw != 0 {
		j = C
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if ax == 0 {
		goto i
	}
	E = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F + 1
	if F == 4000 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	if e != 0 {
		goto s
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, av, 16891482)
	a = m.M
	goto h
r:
	f = m.G0
	w = *(*int32)(unsafe.Add(a, uint32(d+788)))
	x = 8192
	if uint32(w+x) < uint32(f) {
		B = 0
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if au != 0 {
		z = 1
		A = w
		goto u
	}
	Fn4007(m, d)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d+788)))
	z = base.B2i32(uint32(f) <= uint32(y+x))
	A = y
u:
	B = z & base.B2i32(uint32(A+-16384) <= uint32(f))
t:
	m.G0 = f
	if B == 0 {
		goto h
	}
	goto g
c:
	at = l0 + 88
	bt = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bt + -1
	return j
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
	j = as
	goto c
e:
	ar = l0 + 88
	bs = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bs + -1
	as = 0
	goto k
i:
	aj = l0 + 88
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak + 1
	if ak == 4000 {
		goto v
	}
	bb = Fn5331(m)
	a = m.M
	bc = Fn4006(m, bb, 1)
	a = m.M
	if bc == 0 {
		goto w
	}
v:
	Fn95(m, l0)
	a = m.M
w:
	h = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bd != 0 {
		b = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != be {
		goto l
	}
	bf = Fn64(m, l0)
	a = m.M
	if -1 < bf {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
m:
	b = 0
a:
	aq = l0 + 88
	br = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = br + -1
	if b != 0 {
		j = b
		goto c
	}
	as = b
	goto k
n:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aA != 0 {
		goto e
	}
	N = l0 + 8
	k = *(*int32)(unsafe.Add(a, uint32(N)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k != aB {
		l = k
		goto y
	}
	aC = Fn64(m, l0)
	a = m.M
	if aC < 0 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = aD
y:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = *(*int32)(unsafe.Add(a, uint32(aE+l<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if aF != 35 {
		P = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	P = O
A:
	c = P
B:
	if c == 0 {
		goto o
	}
	aG = Fn210(m, l0)
	a = m.M
	if aG == 0 {
		goto o
	}
	Q = 0
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	aI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	R = 16
	S = *(*int32)(unsafe.Add(a, uint32(c+R)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	T = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aK = m.G0
	n = aK - R
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	U = -5
	if S == U {
		goto C
	}
	V = S + 1
D:
	W = -5
	if T == W {
		goto E
	}
	X = T + 1
F:
	aL = Fn89(m, l0, aH, aI, V, aJ, X, 16892801, Q)
	a = m.M
	m.G0 = n + 16
	Y = 0
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = *(*int32)(unsafe.Add(a, uint32(aM+88)))
	if Z == Y {
		aa = Y
		goto G
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = aN
G:
	if aa == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, az, 16891482)
	a = m.M
	goto n
s:
	g = m.G0
	G = *(*int32)(unsafe.Add(a, uint32(e+788)))
	H = 8192
	if uint32(G+H) < uint32(g) {
		L = 0
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if ay != 0 {
		J = 1
		K = G
		goto I
	}
	Fn4007(m, e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e+788)))
	J = base.B2i32(uint32(g) <= uint32(I+H))
	K = I
I:
	L = J & base.B2i32(uint32(K+-16384) <= uint32(g))
H:
	m.G0 = g
	if L == 0 {
		goto n
	}
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
	ai = l0 + 88
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a9 + -1
	ba = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ba != 0 {
		j = C
		goto c
	}
	goto i
o:
	*(*int32)(unsafe.Add(a, uint32(N))) = k
	aO = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aO == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP != 0 {
		goto e
	}
	ab = l0 + 88
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac + 1
	if ac == 4000 {
		goto J
	}
	aQ = Fn5331(m)
	a = m.M
	aR = Fn4006(m, aQ, 1)
	a = m.M
	if aR == 0 {
		goto K
	}
J:
	Fn95(m, l0)
	a = m.M
K:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS != 0 {
		goto b
	}
	ad = l0 + 8
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	o = Fn70(m, l0, 16)
	a = m.M
	if o == 0 {
		goto p
	}
	p = Fn221(m, l0)
	a = m.M
	if p == 0 {
		goto p
	}
	af = 0
	aT = *(*int32)(unsafe.Add(a, _consts[7]))
	aU = *(*int32)(unsafe.Add(a, uint32(o+12)))
	aV = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aW = *(*int32)(unsafe.Add(a, uint32(p+28)))
	aX = *(*int32)(unsafe.Add(a, uint32(p+32)))
	Fn198(m, l0, aT, aU, aV, aW, aX, 16975521, af)
	a = m.M
	aY = Fn4469(m)
	a = m.M
	if aY == af {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	ah = l0 + 88
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a8 + -1
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto B
C:
	V = U
	goto D
E:
	X = W
	goto F
p:
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ != 0 {
		goto b
	}
	q = Fn70(m, l0, 16)
	a = m.M
	if q == 0 {
		goto d
	}
	a0 = Fn165(m, l0)
	a = m.M
	if a0 == 0 {
		goto d
	}
	a1 = Fn70(m, l0, 22)
	a = m.M
	if a1 == 0 {
		goto d
	}
	r = Fn165(m, l0)
	a = m.M
	if r == 0 {
		goto d
	}
	ag = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[7]))
	a3 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	a4 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	a5 = *(*int32)(unsafe.Add(a, uint32(r+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(r+32)))
	Fn198(m, l0, a2, a3, a4, a5, a6, 16880050, ag)
	a = m.M
	a7 = Fn4469(m)
	a = m.M
	if a7 == ag {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae
	goto b
l:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = *(*int32)(unsafe.Add(a, uint32(bh+i<<2)))
	am = 16
	bi = *(*int32)(unsafe.Add(a, uint32(al+am)))
	bj = *(*int32)(unsafe.Add(a, uint32(al+12)))
	bk = Fn70(m, l0, am)
	a = m.M
	if bk == 0 {
		goto q
	}
	an = Fn210(m, l0)
	a = m.M
	if an == 0 {
		goto q
	}
	s = Fn76(m, l0)
	a = m.M
	if s == 0 {
		b = h
		goto a
	}
	ao = 20
	bl = *(*int32)(unsafe.Add(a, uint32(s+ao)))
	bm = *(*int32)(unsafe.Add(a, uint32(s+24)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+ao)))
	t = Fn3794(m, an, 1, bj, bi, bl, bm, bn)
	a = m.M
	if t == 0 {
		goto L
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bo == 0 {
		b = t
		goto a
	}
L:
	bp = Fn4469(m)
	a = m.M
	if bp == 0 {
		b = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto m
x:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bg != 0 {
		b = h
		goto a
	}
	goto l
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	bq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bq != 0 {
		b = h
		goto a
	}
	ap = Fn171(m, l0)
	a = m.M
	if ap != 0 {
		b = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto m
}
func Fn610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, ac, c, b, ad, h, ae, q, v, w, af, ag, ah, x, y, ai int32
	var aj, r, z, k, A, B, i, C, D, E, F, s, G, H, l, I int32
	var n, o, ak, al, J, f, K, L, N, O, t, P, am, Q, an, d int32
	var R, ao, j, S, T, u, U, V, W, X, e, Y, Z, aa, ab, g int32
	p = 0
	ac = m.G0
	c = ac - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	b = Fn920(m, l1, c+12, -2147483647, p)
	a = m.M
	if b == p {
		g = p
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ad != 19608672 {
		goto h
	}
	g = b
a:
	m.G0 = c + 16
	return g
h:
	h = Fn591(m, b)
	a = m.M
	if h != 0 {
		goto i
	}
	ae = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if w != 0 {
		goto j
	}
	af = Fn4470(m, 0, v)
	a = m.M
	x = af
k:
	if x == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	y = 0
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	aj = m.G0
	r = aj - 16
	m.G0 = r
	z = q + 88
	k = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	if k == y {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		goto c
	}
	Fn2323(m, k)
	a = m.M
c:
	i = Fn3324(m, 16953720, c)
	a = m.M
	if i == 0 {
		goto d
	}
	Fn4458(m, q, ai, i)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	m.G0 = r + 16
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		g = ae
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	s = 0
	if F == s {
		aa = s
		ab = b
		goto e
	}
	g = s
	goto a
e:
	Fn2323(m, ab)
	a = m.M
	g = aa
	goto a
i:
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
	l = 0
	I = 0
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	if o == I {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9]))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10]))) = al + -1
	Fn2386(m, o)
	a = m.M
	f = o
n:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	t = f + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = t
	P = f + -4
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | am&3
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l
	*(*int32)(unsafe.Add(a, uint32(f+8))) = l
	Q = K + 3824
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = t
	d = f
o:
	if d == 0 {
		e = l
		goto b
	}
	R = 0
	ao = Fn1710(m, d, h)
	a = m.M
	if ao < R {
		goto p
	}
	j = 19619644
q:
	if j != 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		e = l
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	u = 0
	if T == u {
		W = d
		X = u
		goto g
	}
	e = u
b:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		g = e
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		g = e
		goto a
	}
	aa = e
	ab = h
	goto e
j:
	ag = *(*int32)(unsafe.Add(a, uint32(w+4)))
	ah = Fn4470(m, ag, v)
	a = m.M
	x = ah
	goto k
s:
	d = I
	goto o
m:
	J = Fn4588(m, 19608672)
	a = m.M
	if J == 0 {
		goto s
	}
	f = J
	goto n
g:
	Fn2323(m, W)
	a = m.M
	e = X
	goto b
r:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if U <= 1073741823 {
		goto t
	}
	e = d
	goto b
p:
	j = R
	goto q
t:
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		e = d
		goto b
	}
	W = j
	X = d
	goto g
}
func Fn713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, e, au, z, j, J, A, B, p, av, aw, ax, f, ay, az, aA int32
	var K, aB, b, aC, s, aD, t, aE, L, u, aF, C, k, N, O, P int32
	var Q, D, R, S, T, E, U, V, aG, q, W, aH, aI, F, X, v int32
	var aJ, aK, aL, g, aM, aN, aO, Y, aP, c, aQ, w, aR, x, aS, Z int32
	var y, aT, G, l, aa, ab, ac, ad, H, ae, af, ag, I, ah, ai, aU int32
	var r, aj, aV, aW, aX, ak, n, o, aY, d, aZ, al, am, an, a0, ao int32
	var a1, a2, a3, ap, a4, a5, a6, a7, a8, aq, ar, a9, as, ba, bb, h int32
	var i int32
	_, _, _ = aB, aP, a8
	at = m.G0
	e = at - 16
	m.G0 = e
	if l3 == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	z = au + l2
g:
	j = 0
	J = Fn4625(m, l1, l2, j, l3, 19573652, j, 2, j, j, e+8)
	a = m.M
	if J == j {
		i = j
		goto a
	}
	A = J
	B = z
j:
	if B != 0 {
		goto k
	}
	ak = 0
l:
	n = 16980459
	o = ak
h:
	aY = m.G0
	d = aY - 48
	m.G0 = d
	if l0 != 0 {
		goto m
	}
	Fn4503(m, 16937790, 3475)
	a = m.M
	h = 0
b:
	m.G0 = d + 48
	i = h
a:
	m.G0 = e + 16
	return i
i:
	if l1 == 0 {
		z = l2
		goto g
	}
	if 3 <= uint32(l2) {
		z = l2
		goto g
	}
	A = l1
	B = l2
	goto j
k:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p != 0 {
		goto n
	}
	F = 0
o:
	X = 4
	v = *(*int32)(unsafe.Add(a, uint32(A+X)))
	aJ = *(*int32)(unsafe.Add(a, uint32(v+X)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+87))))
	if aK&16 != 0 {
		goto p
	}
	aL = m.G0
	g = aL - 16
	m.G0 = g
	aM = *(*int32)(unsafe.Add(a, _consts[11]))
	if v != 19619644 {
		goto q
	}
	Y = 16896318
r:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17022718
	*(*int32)(unsafe.Add(a, uint32(g))) = 16911303
	aP = Fn4454(m, aM, 16823403, g)
	a = m.M
	m.G0 = g + 16
	i = 0
	goto a
n:
	av = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+87))))
	if aw&16 != 0 {
		goto s
	}
	ax = m.G0
	f = ax - 16
	m.G0 = f
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	if p != 19619644 {
		goto t
	}
	K = 16896318
u:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17028085
	*(*int32)(unsafe.Add(a, uint32(f))) = 16911303
	aB = Fn4454(m, ay, 16823403, f)
	a = m.M
	m.G0 = f + 16
	i = 0
	goto a
s:
	b = Fn3380(m, p, e+4)
	a = m.M
	if b == 0 {
		goto v
	}
	if b&3 == 0 {
		k = b
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aC != 0 {
		goto w
	}
	W = b - b
x:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if W == aH {
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aI, 16842662)
	a = m.M
v:
	i = 0
	goto a
t:
	az = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+12)))
	K = aA
	goto u
y:
	if B == 1 {
		n = b
		o = 0
		goto h
	}
	F = b
	goto o
d:
	W = q - b
	goto x
c:
	N = k + -5
	O = k + -4
z:
	P = 4
	Q = N + P
	D = O + P
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = D
		goto z
	}
	T = Q
	E = D
A:
	U = 1
	V = T + U
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aG != 0 {
		T = V
		E = E + U
		goto A
	}
	q = V
	goto d
w:
	s = b + 1
	if s&3 == 0 {
		k = s
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aD == 0 {
		q = s
		goto d
	}
	t = b + 2
	if t&3 == 0 {
		k = t
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aE == 0 {
		q = t
		goto d
	}
	L = 3
	u = b + L
	if u&L == 0 {
		k = u
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aF == 0 {
		q = u
		goto d
	}
	C = b + 4
	if C&3 != 0 {
		q = C
		goto d
	}
	k = C
	goto c
p:
	c = Fn3380(m, v, e)
	a = m.M
	if c != 0 {
		goto B
	}
	i = 0
	goto a
q:
	aN = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	Y = aO
	goto r
B:
	if c&3 == 0 {
		l = c
		goto e
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aQ != 0 {
		goto C
	}
	aj = c - c
D:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj != aV {
		aW = 0
		aX = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aX, 16842662)
		a = m.M
		i = aW
		goto a
	}
	if F != 0 {
		n = F
		o = c
		goto h
	}
	ak = c
	goto l
f:
	aj = r - c
	goto D
e:
	aa = l + -5
	ab = l + -4
E:
	ac = 4
	ad = aa + ac
	H = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = H
		goto E
	}
	ag = ad
	I = H
F:
	ah = 1
	ai = ag + ah
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aU != 0 {
		ag = ai
		I = I + ah
		goto F
	}
	r = ai
	goto f
C:
	w = c + 1
	if w&3 == 0 {
		l = w
		goto e
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aR == 0 {
		r = w
		goto f
	}
	x = c + 2
	if x&3 == 0 {
		l = x
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aS == 0 {
		r = x
		goto f
	}
	Z = 3
	y = c + Z
	if y&Z == 0 {
		l = y
		goto e
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aT == 0 {
		r = y
		goto f
	}
	G = c + 4
	if G&3 != 0 {
		r = G
		goto f
	}
	l = G
	goto e
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = *(*int32)(unsafe.Add(a, uint32(aZ+84)))
	if al&134217728 == 0 {
		goto G
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if am != 0 {
		goto H
	}
	an = 0
	a0 = Fn3338(m, n, o)
	a = m.M
	if a0 < an {
		goto I
	}
	ao = 19697544
J:
	h = ao
	goto b
G:
	if al&268435456 == 0 {
		goto K
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, a3, 16924871)
	a = m.M
	h = a2
	goto b
H:
	a1 = Fn3339(m, l0+16, am, n, o)
	a = m.M
	h = a1
	goto b
I:
	ao = an
	goto J
K:
	ap = 0
	a4 = Fn524(m, l0, d+4, ap)
	a = m.M
	if !(-1 < a4) {
		a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		a6 = *(*int32)(unsafe.Add(a, uint32(a5+12)))
		*(*int32)(unsafe.Add(a, uint32(d))) = a6
		a7 = *(*int32)(unsafe.Add(a, _consts[11]))
		a8 = Fn4454(m, a7, 16920786, d)
		a = m.M
		h = ap
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aq != 0 {
		goto L
	}
	Fn519(m, d+4)
	a = m.M
	ar = 0
	a9 = Fn3338(m, n, o)
	a = m.M
	if a9 < ar {
		goto M
	}
	as = 19697544
N:
	h = as
	goto b
L:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = Fn3339(m, ba, aq, n, o)
	a = m.M
	Fn519(m, d+4)
	a = m.M
	h = bb
	goto b
M:
	as = ar
	goto N
}
func Fn761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, T, U, V, h, W, s, t, u, v, X, l, n, w, Y, i int32
	var x, y, Z, z, j, A, B, C, aa, D, ab, E, o, c, ac, ad int32
	var F, b, p, ae, af, ag, ah, e, G, ai, H, I, J, f, K, L int32
	var N, q, O, aj, r, P, k, Q, R, S, ak, g int32
	d = Fn509(m, l1)
	a = m.M
	if d == 0 {
		goto h
	}
	if d != 0 {
		goto i
	}
	Fn4503(m, 16937622, 714)
	a = m.M
d:
	z = -1
j:
	j = z
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	if j != -1 {
		o = j
		goto g
	}
h:
	C = 0
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	D = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if D == C {
		E = C
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = ab
k:
	if E == 0 {
		goto l
	}
	return 0
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c < o {
		goto m
	}
	if -1 < c {
		goto n
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ad, 16883941)
	a = m.M
	return ac
i:
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if U&1 == 0 {
		V = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, V, 16928100)
		a = m.M
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(h)) {
		W = *(*int32)(unsafe.Add(a, uint32(d+12)))
		j = W * (1 - h&3)
		goto e
	}
	s = 3
	t = int32(uint32(h) >> (uint(s) % 32))
	u = h & s
	v = t<<2 + d
	X = *(*int32)(unsafe.Add(a, uint32(v+8)))
	l = X
	n = v + 4
	w = t + -1
o:
	if 3 < uint32(l) {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	i = Y | l<<30
	x = w + -1
	if 0 < x {
		l = i
		n = n + -4
		w = x
		goto o
	}
	if i < 0 {
		goto p
	}
	j = i * (1 - u)
	goto e
b:
	Z = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, Z, 16800745)
	a = m.M
	goto d
p:
	if uint32(u) < 2 {
		goto b
	}
	y = -2147483648
	if i == y {
		z = y
		goto j
	}
	goto b
l:
	o = -1
	goto g
a:
	return g
m:
	r = 0
	P = o - c
	k = Fn709(m, l0, P, r, 48)
	a = m.M
	if k == r {
		g = r
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k+20)))
	R = Q + P
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	switch S + -43 {
	case 0, 2:
		goto q
	default:
		g = k
		goto a
	}
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = Fn2328(m, 19573120)
	a = m.M
	if b == 0 {
		return 0
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = p
	if -1 < c {
		goto r
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, af, 16883995)
	a = m.M
	f = ae
c:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = f
	if f != 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		g = p
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		g = p
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
r:
	if c == 0 {
		f = 19690960
		goto c
	}
	if !(uint32(c) < 2147483631) {
		ag = 0
		ah = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, ah, 16905618)
		a = m.M
		f = ag
		goto c
	}
	e = Fn2589(m, c+17)
	a = m.M
	if e == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19575216
	G = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < G {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = G + 1
u:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = c
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c+16))) = uint8(ai)
	I = e
v:
	J = I
w:
	f = J
	goto c
t:
	H = Fn4493(m)
	a = m.M
	if H != 0 {
		I = H
		goto v
	}
	J = 0
	goto w
s:
	N = 16
	q = f + N
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(b+N))) = q
	O = 8
	aj = *(*int32)(unsafe.Add(a, uint32(f+O)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aj
	*(*int32)(unsafe.Add(a, uint32(b+O))) = c
	if c == 0 {
		return b
	}
	if F == 0 {
		return b
	}
	if c == 0 {
		return b
	}
	base.MemoryCopy(m, q, F, c)
	return b
q:
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(S)
	ak = 48
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(ak)
	g = k
	goto a
}
func Fn844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, e, au, z, j, I, A, B, n, av, aw, ax, f, ay, az, aA int32
	var J, aB, b, aC, s, aD, t, aE, K, u, aF, C, k, L, N, O int32
	var P, D, Q, R, S, E, T, U, aG, o, V, aH, aI, W, X, v int32
	var aJ, aK, aL, g, aM, aN, aO, Y, aP, c, aQ, w, aR, x, aS, Z int32
	var y, aT, F, l, aa, ab, ac, ad, G, ae, af, ag, H, ah, ai, aU int32
	var p, aj, aV, aW, aX, ak, q, r, aY, d, aZ, al, am, an, a0, ao int32
	var a1, a2, a3, ap, a4, a5, a6, a7, a8, aq, ar, a9, as, ba, bb, h int32
	var i int32
	_, _, _ = aB, aP, a8
	at = m.G0
	e = at - 16
	m.G0 = e
	if l3 == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	z = au + l2
g:
	j = 0
	I = Fn4625(m, l1, l2, j, l3, 19575748, j, 2, j, j, e+8)
	a = m.M
	if I == j {
		i = j
		goto a
	}
	A = I
	B = z
i:
	if B != 0 {
		goto j
	}
	ak = 0
k:
	q = 0
	r = ak
l:
	aY = m.G0
	d = aY - 48
	m.G0 = d
	if l0 != 0 {
		goto m
	}
	Fn4503(m, 16937790, 3475)
	a = m.M
	h = 0
b:
	m.G0 = d + 48
	i = h
a:
	m.G0 = e + 16
	return i
h:
	if l1 == 0 {
		z = l2
		goto g
	}
	if 3 <= uint32(l2) {
		z = l2
		goto g
	}
	A = l1
	B = l2
	goto i
j:
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	if n != 0 {
		goto n
	}
	W = 0
o:
	X = 4
	v = *(*int32)(unsafe.Add(a, uint32(A+X)))
	aJ = *(*int32)(unsafe.Add(a, uint32(v+X)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+87))))
	if aK&16 != 0 {
		goto p
	}
	aL = m.G0
	g = aL - 16
	m.G0 = g
	aM = *(*int32)(unsafe.Add(a, _consts[11]))
	if v != 19619644 {
		goto q
	}
	Y = 16896318
r:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17022718
	*(*int32)(unsafe.Add(a, uint32(g))) = 16911303
	aP = Fn4454(m, aM, 16823403, g)
	a = m.M
	m.G0 = g + 16
	i = 0
	goto a
n:
	av = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+87))))
	if aw&16 != 0 {
		goto s
	}
	ax = m.G0
	f = ax - 16
	m.G0 = f
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	if n != 19619644 {
		goto t
	}
	J = 16896318
u:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17028085
	*(*int32)(unsafe.Add(a, uint32(f))) = 16911303
	aB = Fn4454(m, ay, 16823403, f)
	a = m.M
	m.G0 = f + 16
	i = 0
	goto a
s:
	b = Fn3380(m, n, e+4)
	a = m.M
	if b == 0 {
		goto v
	}
	if b&3 == 0 {
		k = b
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aC != 0 {
		goto w
	}
	V = b - b
x:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if V == aH {
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aI, 16842662)
	a = m.M
v:
	i = 0
	goto a
t:
	az = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+12)))
	J = aA
	goto u
y:
	if B == 1 {
		ak = b
		goto k
	}
	W = b
	goto o
d:
	V = o - b
	goto x
c:
	L = k + -5
	N = k + -4
z:
	O = 4
	P = L + O
	D = N + O
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = D
		goto z
	}
	S = P
	E = D
A:
	T = 1
	U = S + T
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aG != 0 {
		S = U
		E = E + T
		goto A
	}
	o = U
	goto d
w:
	s = b + 1
	if s&3 == 0 {
		k = s
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aD == 0 {
		o = s
		goto d
	}
	t = b + 2
	if t&3 == 0 {
		k = t
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aE == 0 {
		o = t
		goto d
	}
	K = 3
	u = b + K
	if u&K == 0 {
		k = u
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aF == 0 {
		o = u
		goto d
	}
	C = b + 4
	if C&3 != 0 {
		o = C
		goto d
	}
	k = C
	goto c
p:
	c = Fn3380(m, v, e)
	a = m.M
	if c != 0 {
		goto B
	}
	i = 0
	goto a
q:
	aN = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	Y = aO
	goto r
B:
	if c&3 == 0 {
		l = c
		goto e
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aQ != 0 {
		goto C
	}
	aj = c - c
D:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj == aV {
		q = c
		r = W
		goto l
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aX, 16842662)
	a = m.M
	i = aW
	goto a
f:
	aj = p - c
	goto D
e:
	aa = l + -5
	ab = l + -4
E:
	ac = 4
	ad = aa + ac
	G = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = G
		goto E
	}
	ag = ad
	H = G
F:
	ah = 1
	ai = ag + ah
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aU != 0 {
		ag = ai
		H = H + ah
		goto F
	}
	p = ai
	goto f
C:
	w = c + 1
	if w&3 == 0 {
		l = w
		goto e
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aR == 0 {
		p = w
		goto f
	}
	x = c + 2
	if x&3 == 0 {
		l = x
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aS == 0 {
		p = x
		goto f
	}
	Z = 3
	y = c + Z
	if y&Z == 0 {
		l = y
		goto e
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aT == 0 {
		p = y
		goto f
	}
	F = c + 4
	if F&3 != 0 {
		p = F
		goto f
	}
	l = F
	goto e
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = *(*int32)(unsafe.Add(a, uint32(aZ+84)))
	if al&134217728 == 0 {
		goto G
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if am != 0 {
		goto H
	}
	an = 0
	a0 = Fn3338(m, r, q)
	a = m.M
	if a0 < an {
		goto I
	}
	ao = 19697544
J:
	h = ao
	goto b
G:
	if al&268435456 == 0 {
		goto K
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, a3, 16924871)
	a = m.M
	h = a2
	goto b
H:
	a1 = Fn3339(m, l0+16, am, r, q)
	a = m.M
	h = a1
	goto b
I:
	ao = an
	goto J
K:
	ap = 0
	a4 = Fn524(m, l0, d+4, ap)
	a = m.M
	if !(-1 < a4) {
		a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		a6 = *(*int32)(unsafe.Add(a, uint32(a5+12)))
		*(*int32)(unsafe.Add(a, uint32(d))) = a6
		a7 = *(*int32)(unsafe.Add(a, _consts[11]))
		a8 = Fn4454(m, a7, 16920786, d)
		a = m.M
		h = ap
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aq != 0 {
		goto L
	}
	Fn519(m, d+4)
	a = m.M
	ar = 0
	a9 = Fn3338(m, r, q)
	a = m.M
	if a9 < ar {
		goto M
	}
	as = 19697544
N:
	h = as
	goto b
L:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = Fn3339(m, ba, aq, r, q)
	a = m.M
	Fn519(m, d+4)
	a = m.M
	h = bb
	goto b
M:
	as = ar
	goto N
}
func Fn949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var i, E, F, c, j, a, k, g, G, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, d, H, h, A, B, e, C, D, f int32
	_ = G
	i = 19620436
	E = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if E != 19576648 {
		f = i
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1+4)))
	if F != 19576648 {
		f = i
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if c == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < j {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = j + 1
d:
	a = *(*int32)(unsafe.Add(b, uint32(l1+8)))
	if a != 0 {
		goto e
	}
	g = base.B2i32(c != 0)
f:
	G = base.B2i32(a != 0)
	switch l2 {
	default:
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	}
	o = 19571624
	if a != 0 {
		goto l
	}
	p = o
m:
	if c != 0 {
		goto n
	}
	q = p
o:
	d = q
b:
	if c == 0 {
		e = d
		goto c
	}
	h = d
p:
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < A {
		e = h
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = B
	if B != 0 {
		e = h
		goto c
	}
	Fn2323(m, c)
	b = m.M
	e = h
c:
	if a == 0 {
		f = e
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < C {
		f = e
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = D
	if D != 0 {
		f = e
		goto a
	}
	Fn2323(m, a)
	b = m.M
	f = e
a:
	return f
q:
	H = Fn2341(m, c, a, l2)
	b = m.M
	h = H
	goto p
e:
	k = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < k {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = k + 1
r:
	if c != 0 {
		goto q
	}
	g = 0
	goto f
k:
	x = 19571608
	if a != 0 {
		goto s
	}
	y = x
t:
	if c != 0 {
		goto u
	}
	z = y
v:
	d = z
	goto b
g:
	u = 19571608
	if g != 0 {
		goto w
	}
	v = u
x:
	if a != 0 {
		goto y
	}
	w = v
z:
	d = w
	goto b
j:
	r = 19571624
	if g != 0 {
		goto A
	}
	s = r
B:
	if a != 0 {
		goto C
	}
	t = s
D:
	d = t
	goto b
i:
	if base.B2i32(a == 0)^g != 0 {
		goto E
	}
	n = 19571608
F:
	d = n
	goto b
h:
	if base.B2i32(a == 0)^g != 0 {
		goto G
	}
	l = 19571624
H:
	d = l
	goto b
G:
	l = 19571608
	goto H
E:
	n = 19571624
	goto F
l:
	p = 19571608
	goto m
n:
	q = o
	goto o
A:
	s = 19571608
	goto B
C:
	t = r
	goto D
w:
	v = 19571624
	goto x
y:
	w = u
	goto z
s:
	y = 19571624
	goto t
u:
	z = x
	goto v
}
func Fn1056(m *base.Module, l0 int32) int32 {
	a := m.M
	var ag, e, b, ah, h, B, ai, aj, C, q, ak, k, i, al, d, n int32
	var am, r, D, an, ao, ap, E, F, s, G, aq, ar, g, c, H, I int32
	var J, t, K, u, v, L, N, O, w, P, as, Q, x, y, R, at int32
	var au, S, T, U, V, W, X, av, z, l, A, aw, Y, Z, o, aa int32
	var ab, j, ac, ad, p, ae, af, f int32
	_, _, _, _, _ = an, ao, aq, ar, au
	ag = m.G0
	e = ag - 32
	m.G0 = e
	b = Fn2867(m, l0, 19699744)
	a = m.M
	if b == 0 {
		goto f
	}
	ah = 0
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B+85))))
	if ai&8 == ah {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(B+28)))
	C = *(*int32)(unsafe.Add(a, uint32(b+aj)))
	if C != 0 {
		goto k
	}
j:
	q = 0
	ak = Fn889(m, h, b, q, q, q)
	a = m.M
	c = ak
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	J = 0
	if c == J {
		f = J
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if t != 19579228 {
		goto m
	}
	f = c
a:
	m.G0 = e + 32
	return f
f:
	f = 0
	goto a
k:
	k = 0
	i = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, k, k, k)
	a = m.M
	al = m.G0
	d = al - 64
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if i != 0 {
		goto n
	}
	if n == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if am != 0 {
		g = 0
		goto b
	}
o:
	r = 0
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	if b == r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	an = Fn4459(m, h, D, 16854222, d+16)
	a = m.M
	g = r
b:
	m.G0 = d + 64
	c = g
	goto l
n:
	if n == 0 {
		g = i
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ap == 0 {
		g = i
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto h
	}
	Fn2323(m, i)
	a = m.M
h:
	s = 0
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	if b == s {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b
	aq = Fn4489(m, h, G, 16794399, d+48)
	a = m.M
	g = s
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	ao = Fn4459(m, h, D, 16854176, d)
	a = m.M
	g = r
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	ar = Fn4489(m, h, G, 16794356, d+32)
	a = m.M
	g = s
	goto b
m:
	K = 19579228
	u = *(*int32)(unsafe.Add(a, uint32(t+172)))
	if u != 0 {
		goto r
	}
	v = t
s:
	if v != K {
		goto t
	}
	y = 1
i:
	if y != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	R = 0
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	au = Fn4454(m, at, 16950076, e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = R
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = R
		goto a
	}
v:
	Fn2323(m, c)
	a = m.M
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[15]))
	W = 16
	X = e + W
	av = m.G0
	z = av - W
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = X
	l = Fn3324(m, 16991413, X)
	a = m.M
	if l != 0 {
		goto w
	}
	p = -1
c:
	m.G0 = z + 16
	if p != 0 {
		goto x
	}
	f = c
	goto a
d:
	y = x
	goto i
r:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if O < 1 {
		x = N
		goto d
	}
	w = u + 16
	P = O
y:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == K {
		goto z
	}
	Q = P + -1
	if Q == 0 {
		x = N
		goto d
	}
	w = w + 4
	P = Q
	goto y
A:
	x = 0
	goto d
t:
	L = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if L != 0 {
		v = L
		goto s
	}
	goto A
z:
	y = 1
	goto i
x:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		f = U
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		f = U
		goto a
	}
	goto v
w:
	A = 0
	aw = *(*int32)(unsafe.Add(a, _consts[16]))
	if V != 0 {
		goto B
	}
	Y = aw
C:
	Z = 0
	o = Fn3700(m, l, Y, 1, Z, Z)
	a = m.M
	if o != 0 {
		goto D
	}
	j = -1
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		p = j
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		p = j
		goto c
	}
	Fn2323(m, l)
	a = m.M
	p = j
	goto c
D:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		j = A
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		j = A
		goto e
	}
	Fn2323(m, o)
	a = m.M
	j = A
	goto e
B:
	Y = V
	goto C
}
func Fn1095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, c, q, f, e, g, h, r, s, t, i, u, P, v, j, k int32
	var l, Q, n, R, S, w, T, x, U, V, W, X, y, z, o, A int32
	var B, Y, Z, C, D, b, E, aa, F, G, H, I, J, K, p, L int32
	var ab, N, ac, d int32
	_ = X
	O = m.G0
	c = O - 16
	m.G0 = c
	if l1 != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q <= 1073741823 {
		goto g
	}
	d = l0
a:
	m.G0 = c + 16
	return d
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == e {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto h
	}
	h = f
i:
	if h != e {
		goto j
	}
	k = 1
d:
	if k != 0 {
		goto c
	}
	l = 0
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n == l {
		w = l
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(n+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+84)))
	w = S << 3 >> 31 & n
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = 12
	U = *(*int32)(unsafe.Add(a, uint32(T+x)))
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+x)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	X = Fn4454(m, Q, 16798936, c)
	a = m.M
	d = l
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	d = l0
	goto a
c:
	y = 19581192
	z = 0
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	if o&4 == z {
		D = A
		goto l
	}
	B = *(*int32)(unsafe.Add(a, _consts[19]))
	Y = *(*int32)(unsafe.Add(a, uint32(B+16)))
	Z = *(*int32)(unsafe.Add(a, uint32(B+12)))
	C = Y + Z
	D = A + C<<2 + (C+3)&-4 + 4
l:
	b = Fn4589(m, D, (int32(uint32(o)>>14)&1+base.B2i32(o&24 != z))<<3)
	a = m.M
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = y
	E = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < E {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = E + 1
m:
	Fn2386(m, b)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if aa&4 == 0 {
		goto e
	}
	Fn2054(m, b, y)
	a = m.M
e:
	if b != 0 {
		goto n
	}
	d = 0
	goto a
b:
	k = j
	goto d
h:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if t < 1 {
		j = s
		goto b
	}
	i = g + 16
	u = t
o:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P == e {
		goto p
	}
	v = u + -1
	if v == 0 {
		j = s
		goto b
	}
	i = i + 4
	u = v
	goto o
q:
	j = base.B2i32(e == 19638760)
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if r != 0 {
		h = r
		goto i
	}
	goto q
p:
	k = 1
	goto d
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < G {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = G + 1
s:
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	p = b + -8
	*(*int32)(unsafe.Add(a, uint32(K))) = p
	L = b + -4
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | ab&3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	N = H + 3824
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = p
	d = b
	goto a
}
func Fn1229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, c, d, h, w, x, y, i, j, k, l, e, n, z, o, A int32
	var p, q, f, r, B, b, g, s, t int32
	var u int64
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if d != v {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = 19731580
		h = d + 8
		w = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = w
		x = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = x
		y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = y + -1
		Fn2386(m, d)
		a = m.M
		i = *(*int32)(unsafe.Add(a, _consts[8]))
		j = *(*int32)(unsafe.Add(a, uint32(i+3836)))
		k = j + 4
		l = *(*int32)(unsafe.Add(a, uint32(k)))
		e = d + -8
		*(*int32)(unsafe.Add(a, uint32(l))) = e
		n = d + -4
		z = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = l | z&3
		o = i + 3824
		A = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
		*(*int32)(unsafe.Add(a, uint32(e))) = j
		*(*int32)(unsafe.Add(a, uint32(k))) = e
		return d
	}
	if l0 != 0 {
		goto b
	}
	p = c + 114812
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if 1073741823 < q {
		t = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = q + 1
	return p
a:
	return t
b:
	f = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(r+152)))
	b = m.T0[B].(func(*base.Module, int32, int32) int32)(m, r, f)
	a = m.M
	if b == f {
		t = f
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = u
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g
	*(*int64)(unsafe.Add(a, uint32(b+24))) = u
	*(*uint8)(unsafe.Add(a, uint32(b+32))) = uint8(g)
	if l1 == g {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	return b
c:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 19731580
	return b
}
func Fn1312(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, b, D, E, F, f, d, G, H, I, J, K, L, N, O, k int32
	var c, o, P, Q, R, S, T, n, p, U, l, V, W, X, e, q int32
	var r, s, Y, g, t, Z, aa, u, v, w, x, ab, h, y, ac, ad int32
	var z, i, A, B, j int32
	_, _, _ = I, O, R
	C = m.G0
	b = C - 64
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if D != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[24]))
	j = E
b:
	m.G0 = b + 64
	return j
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	f = Fn2333(m, F)
	a = m.M
	if f == 0 {
		j = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if d != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16799253
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = Fn4454(m, H, 16793923, b)
	a = m.M
	i = G
d:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		j = i
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		j = i
		goto b
	}
	Fn2323(m, f)
	a = m.M
	j = i
	goto b
f:
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16878777
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[11]))
		O = Fn4454(m, N, 16834694, b+16)
		a = m.M
		i = L
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if c < 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if o <= c {
		goto a
	}
	if k < 0 {
		goto a
	}
	if o < k {
		goto a
	}
	if k != c+1 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&16 != 0 {
		goto g
	}
	R = Fn4492(m)
	a = m.M
	e = -1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if uint32(e) < 65536 {
		goto h
	}
	q = 16946852
i:
	if uint32(e) < 256 {
		goto j
	}
	r = q
k:
	s = b + 32
	Y = m.G0
	g = Y - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	t = g + 12
	Fn3245(m, t)
	a = m.M
	Z = Fn3325(m, t, r, s)
	a = m.M
	if -1 < Z {
		goto l
	}
	Fn3249(m, g+12)
	a = m.M
	u = 0
m:
	m.G0 = g + 48
	i = u
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	v = -1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + v
	w = 48
	x = b + w
	ab = m.G0
	h = ab - w
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	y = h + 12
	Fn3245(m, y)
	a = m.M
	ac = Fn3325(m, y, 16946632, x)
	a = m.M
	if v < ac {
		goto n
	}
	Fn3249(m, h+12)
	a = m.M
	z = 0
o:
	m.G0 = h + 48
	i = z
	goto d
g:
	if c < 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if c < S {
		goto q
	}
p:
	T = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4467(m, T, 16906276)
	a = m.M
	e = -1
	goto c
q:
	n = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if n&32 == 0 {
		goto r
	}
	if n&64 != 0 {
		goto s
	}
	p = 28
t:
	l = d + p
u:
	switch int32(uint32(n)>>2)&7 + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	X = *(*int32)(unsafe.Add(a, uint32(l+c<<2)))
	e = X
	goto c
r:
	U = *(*int32)(unsafe.Add(a, uint32(d+28)))
	l = U
	goto u
s:
	p = 20
	goto t
w:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l+c<<1))))
	e = W
	goto c
v:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l+c))))
	e = V
	goto c
h:
	q = 16946970
	goto i
j:
	r = 16947088
	goto k
l:
	aa = Fn3264(m, g+12)
	a = m.M
	u = aa
	goto m
n:
	ad = Fn3264(m, h+12)
	a = m.M
	z = ad
	goto o
}
func Fn1359(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, d, e, s, t, h, i, j, b, k, u, v, f, w, x, l int32
	var n, y, o, g, z, A, p, q, B, C, D, E, c int32
	_, _, _ = x, A, E
	r = m.G0
	d = r - 48
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 19601172 {
		goto e
	}
	if e != 19600612 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s&-2+25))))
	if t&1 == 0 {
		goto b
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	c = l0
a:
	m.G0 = d + 48
	return c
b:
	i = *(*int32)(unsafe.Add(a, uint32(e+40)))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto c
	}
	b = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	c = 0
	goto a
c:
	B = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	E = Fn4454(m, D, 16925945, d)
	a = m.M
	c = C
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if k == 19601172 {
		goto g
	}
	if k != 19600612 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+36)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u&-2+25))))
	if v&1 == 0 {
		goto d
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	f = 0
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = Fn4454(m, w, 16896451, d+16)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = f
	goto a
d:
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(y+112)))
	if base.B2i32(o != 0)&base.B2i32(o != 51) != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = b
	g = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = Fn4454(m, z, 16951602, d+32)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		c = g
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		c = g
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = g
	goto a
}
func Fn1446(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, ae, b, o, I, af, ag, ah, J, v, i, K, L, ai, w, x int32
	var N, aj, p, O, j, y, z, ak, al, am, e, an, P, A, Q, ao int32
	var R, k, ap, aq, S, T, B, C, U, V, W, D, X, ar, Y, E int32
	var F, Z, as, G, at, c, q, au, av, aw, ax, ay, f, aa, az, ab int32
	var l, H, d, aA, aB, aC, aD, r, s, g, t, ac, ad, h int32
	var n int64
	_ = aD
	u = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if I&268435456 == u {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+87))))
	if ag&16 != 0 {
		goto m
	}
	Fn4503(m, 16937790, 9518)
	a = m.M
	k = 0
c:
	if k == 0 {
		h = u
		goto a
	}
	ap = Fn3380(m, k, b+60)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	r = ap
	s = aq
	g = k
d:
	t = Fn5794(m, r, s, 16800183, l0, l0, 550)
	a = m.M
	Fn519(m, b+16)
	a = m.M
	if g == 0 {
		h = t
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		h = t
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		h = t
		goto a
	}
	Fn2323(m, g)
	a = m.M
	h = t
a:
	m.G0 = b + 64
	return h
l:
	if I&134217728 == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	r = l0 + 16
	s = S
	g = 0
	goto d
m:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if ah&64 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < J {
		R = l0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = J + 1
	k = l0
	goto c
g:
	k = R
	goto c
o:
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = Fn3297(m, v, 127)
	a = m.M
	if i == 0 {
		k = 0
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if K&32 == 0 {
		goto p
	}
	if K&64 != 0 {
		goto q
	}
	L = 28
r:
	w = i + L
s:
	x = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if x&32 == 0 {
		goto t
	}
	if x&64 != 0 {
		goto u
	}
	N = 28
v:
	p = l0 + N
w:
	if v < 1 {
		goto h
	}
	O = 0
	j = O
	y = O
	z = p
x:
	switch int32(uint32(x)>>2)&7 + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(p+y)))
	e = am
i:
	if 126 < uint32(e) {
		goto A
	}
	A = e
j:
	*(*uint8)(unsafe.Add(a, uint32(w+j))) = uint8(A)
	Q = j + 1
	if v != Q {
		j = Q
		y = y + 4
		z = z + 2
		goto x
	}
h:
	R = i
	goto g
p:
	ai = *(*int32)(unsafe.Add(a, uint32(i+28)))
	w = ai
	goto s
q:
	L = 20
	goto r
t:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	p = aj
	goto w
u:
	N = 20
	goto v
B:
	ao = 63
	*(*uint16)(unsafe.Add(a, uint32(w+j))) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(i+8))) = j + 1
	goto h
z:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	e = al
	goto i
y:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(p+j))))
	e = ak
	goto i
A:
	if e == 127 {
		goto C
	}
	an = Fn3267(m, e)
	a = m.M
	if an != 0 {
		A = 32
		goto j
	}
C:
	P = Fn3273(m, e)
	a = m.M
	if P < 0 {
		goto B
	}
	A = P + 48
	goto j
n:
	if o == 19573120 {
		goto D
	}
	T = 19573120
	B = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if B != 0 {
		goto E
	}
	C = o
F:
	if C != T {
		goto G
	}
	F = 1
k:
	if F == 0 {
		goto H
	}
D:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	as = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = as
	s = Z
	g = 0
	goto d
H:
	G = 0
	at = Fn524(m, l0, b+16, G)
	a = m.M
	if at != 0 {
		goto I
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if -1 < c {
		goto J
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, av, 16883995)
	a = m.M
	d = au
b:
	if d != 0 {
		goto K
	}
	Fn519(m, b+16)
	a = m.M
	h = G
	goto a
e:
	F = E
	goto k
E:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if W < 1 {
		E = V
		goto e
	}
	D = B + 16
	X = W
L:
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	if ar == T {
		goto M
	}
	Y = X + -1
	if Y == 0 {
		E = V
		goto e
	}
	D = D + 4
	X = Y
	goto L
N:
	E = 0
	goto e
G:
	U = *(*int32)(unsafe.Add(a, uint32(C+128)))
	if U != 0 {
		C = U
		goto F
	}
	goto N
M:
	F = 1
	goto k
K:
	r = d + 16
	s = c
	g = d
	goto d
I:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int32)(unsafe.Add(a, _consts[11]))
	aD = Fn4454(m, aC, 17024053, b)
	a = m.M
	h = G
	goto a
J:
	if q == 0 {
		goto O
	}
	if c == 1 {
		aw = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
		d = aw*24 + 19690980
		goto b
	}
O:
	if c == 0 {
		d = 19690960
		goto b
	}
	if !(uint32(c) < 2147483631) {
		ax = 0
		ay = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, ay, 16905618)
		a = m.M
		d = ax
		goto b
	}
	f = Fn2589(m, c+17)
	a = m.M
	if f == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	aa = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aa + 1
Q:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = c
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(f+c+16))) = uint8(az)
	l = f
R:
	if q == 0 {
		H = l
		goto f
	}
	if c == 0 {
		H = l
		goto f
	}
	base.MemoryCopy(m, l+16, q, c)
	d = l
	goto b
f:
	d = H
	goto b
P:
	ab = Fn4493(m)
	a = m.M
	if ab != 0 {
		l = ab
		goto R
	}
	H = 0
	goto f
}
func Fn1447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, d, h, i, u, E, F, v, b, w, e, G, H, x, o, p int32
	var q, I, c, J, y, K, r, L, N, O, P, Q, R, S, T, U int32
	var z, V, A, W, B, X, j, s, Y, Z, k, aa, ab, C, f, ac int32
	var ad, ae, g int32
	var af, ag, t, l, n float64
	_, _, _, _, _ = K, O, Q, U, ae
	D = m.G0
	d = D - 32
	m.G0 = d
	h = l0 + l1
	if uint32(h) <= uint32(l0) {
		b = l0
		goto c
	}
	i = l0
	u = l1
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[26]))))
	if F&8 == 0 {
		b = i
		goto c
	}
	v = u + -1
	if v != 0 {
		i = i + 1
		u = v
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = Fn4454(m, ad, 16961735, d)
	a = m.M
	g = ac
a:
	m.G0 = d + 32
	return g
c:
	if b == h {
		goto i
	}
	w = h + -1
	if uint32(w) <= uint32(b) {
		o = h
		goto b
	}
	e = w
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[26]))))
	if H&8 == 0 {
		goto k
	}
	x = e + -1
	if uint32(x) <= uint32(b) {
		goto l
	}
	e = x
	goto j
b:
	p = 0
	q = d + 28
	I = m.G0
	c = I - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, _consts[27])) = p
	af = Fn5800(m, b, c+44)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if J != b {
		t = af
		goto m
	}
	ag = Fn5792(m, b, c+44)
	a = m.M
	t = ag
m:
	y = *(*int32)(unsafe.Add(a, _consts[27]))
	if y != 48 {
		goto n
	}
	K = Fn4493(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b
o:
	l = float64(-1)
d:
	if q == 0 {
		n = l
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	n = l
e:
	m.G0 = c + 48
	S = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if S == o {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	U = Fn4454(m, T, 16961735, d+16)
	a = m.M
	g = p
	goto a
l:
	o = e + 0
	goto b
k:
	o = e + 1
	goto b
n:
	r = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if q != 0 {
		goto f
	}
	if r == b {
		goto q
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if L == 0 {
		goto f
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	O = Fn4454(m, N, 17025171, c)
	a = m.M
	n = float64(-1)
	goto e
f:
	if r == b {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
		P = *(*int32)(unsafe.Add(a, _consts[6]))
		Q = Fn4454(m, P, 17025171, c+16)
		a = m.M
		goto o
	}
	if y != 68 {
		l = t
		goto d
	}
	l = t
	goto d
p:
	if base.F64_ne(n, float64(-1)) != 0 {
		goto r
	}
	z = 0
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, uint32(V+88)))
	if A == z {
		B = z
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(A+4)))
	B = W
s:
	if B != 0 {
		g = p
		goto a
	}
r:
	X = 0
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	s = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	if s == X {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28]))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29]))) = Z + -1
	f = s
g:
	Fn2386(m, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f+8))) = n
	g = f
	goto a
t:
	k = Fn2589(m, 16)
	a = m.M
	if k == 0 {
		aa = *(*int32)(unsafe.Add(a, _consts[4]))
		ab = Fn1228(m, aa)
		a = m.M
		g = ab
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19603868
	C = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < C {
		f = k
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = C + 1
	f = k
	goto g
}
func Fn1509(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, o, p, c, q, r, s, d, t, u, v, e, w, x int32
	var i, y, j, z, f, g, A, F, B, G, k, C, h, D, E int32
	l = l0 + 16
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			if o != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	p = l0 + 28
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	s = l0 + 32
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = u
			if u != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	v = l0 + 36
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
		w = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = x
			if x != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	y = *(*int32)(unsafe.Add(a, uint32(i+32)))
	j = i + 40
	if uint32(y) <= uint32(j) {
		k = i
	} else {
		z = y
		for {
			f = z + -4
			g = *(*int32)(unsafe.Add(a, uint32(f)))
			A = 1
			*(*int32)(unsafe.Add(a, uint32(f))) = A
			if g&A != 0 {
			} else {
				F = *(*int32)(unsafe.Add(a, uint32(g)))
				B = F + -1
				*(*int32)(unsafe.Add(a, uint32(g))) = B
				if B != 0 {
				} else {
					Fn2323(m, g)
					a = m.M
				}
			}
			if uint32(j) < uint32(f) {
				z = f
				continue
			}
			break
			break
		}
		G = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		k = G
	}
	*(*int32)(unsafe.Add(a, uint32(k+32))) = j
	C = k + 20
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
	return 0
}
func Fn1597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, r, I, s, h, i, t, u, c, j, v, J, w, k, l int32
	var x, y, d, z, K, A, n, o, B, C, e, D, L, E, p, q int32
	var F, G, f, g int32
	H = m.G0
	b = H - 16
	m.G0 = b
	r = 19702064
	I = Fn2340(m, l1, r, b+12)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == 0 {
		c = I
	} else {
		h = Fn2355(m, l0, r, s)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		t = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < t {
			c = h
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = u
			if u != 0 {
				c = h
			} else {
				Fn2323(m, i)
				a = m.M
				c = h
			}
		}
	}
	j = -1
	if c < 0 {
		g = j
	} else {
		v = 19702160
		J = Fn2340(m, l1, v, b+12)
		a = m.M
		w = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if w == 0 {
			d = J
		} else {
			k = Fn2355(m, l0, v, w)
			a = m.M
			l = *(*int32)(unsafe.Add(a, uint32(b)+12))
			x = *(*int32)(unsafe.Add(a, uint32(l)))
			if 1073741823 < x {
				d = k
			} else {
				y = x + -1
				*(*int32)(unsafe.Add(a, uint32(l))) = y
				if y != 0 {
					d = k
				} else {
					Fn2323(m, l)
					a = m.M
					d = k
				}
			}
		}
		if d < 0 {
			g = j
		} else {
			z = 19702692
			K = Fn2340(m, l1, z, b+12)
			a = m.M
			A = *(*int32)(unsafe.Add(a, uint32(b)+12))
			if A == 0 {
				e = K
			} else {
				n = Fn2355(m, l0, z, A)
				a = m.M
				o = *(*int32)(unsafe.Add(a, uint32(b)+12))
				B = *(*int32)(unsafe.Add(a, uint32(o)))
				if 1073741823 < B {
					e = n
				} else {
					C = B + -1
					*(*int32)(unsafe.Add(a, uint32(o))) = C
					if C != 0 {
						e = n
					} else {
						Fn2323(m, o)
						a = m.M
						e = n
					}
				}
			}
			if e < 0 {
				g = j
			} else {
				D = 19700160
				L = Fn2340(m, l1, D, b+12)
				a = m.M
				E = *(*int32)(unsafe.Add(a, uint32(b)+12))
				if E == 0 {
					f = L
				} else {
					p = Fn2355(m, l0, D, E)
					a = m.M
					q = *(*int32)(unsafe.Add(a, uint32(b)+12))
					F = *(*int32)(unsafe.Add(a, uint32(q)))
					if 1073741823 < F {
						f = p
					} else {
						G = F + -1
						*(*int32)(unsafe.Add(a, uint32(q))) = G
						if G != 0 {
							f = p
						} else {
							Fn2323(m, q)
							a = m.M
							f = p
						}
					}
				}
				g = f >> 31
			}
		}
	}
	m.G0 = b + 16
	return g
}
func Fn1750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, O, P, x, f, b, n, y, o, Q, R, z, A, p, g int32
	var q, B, C, h, c, r, D, s, S, T, E, F, t, i, u, G int32
	var H, I, d, e, v, U, V, w, J, K, L, N, j int32
	k = -1
	l = l2 + l4<<2
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+1564)))
	x = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, O, l1, l0)
	a = m.M
	if x < 0 {
		j = k
		goto a
	}
	if x == 0 {
		goto d
	}
	f = l3 - l4
	if 2 <= f {
		goto e
	}
	g = 1
	q = 0
b:
	if g < f {
		goto f
	}
	B = f
g:
	H = q + l4
	I = B + l4
h:
	d = I
	e = H + 1
i:
	if e < d {
		goto j
	}
	return d
a:
	return j
d:
	C = 1
	h = l4 + C
	if h < 2 {
		i = C
		u = 0
		goto c
	}
	r = 1
	s = 0
	c = r
	D = s
k:
	S = *(*int32)(unsafe.Add(a, uint32(l-c<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+1564)))
	E = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, S, l1, l0)
	a = m.M
	if E < 0 {
		j = k
		goto a
	}
	if E == 0 {
		goto l
	}
	i = c
	u = D
c:
	if i < h {
		goto m
	}
	G = h
n:
	H = l4 - G
	I = l4 - u
	goto h
e:
	n = 1
	o = 0
	b = n
	y = o
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l+b<<2)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+1564)))
	z = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, Q, l1, l0)
	a = m.M
	if z < 0 {
		j = k
		goto a
	}
	if z != 0 {
		goto p
	}
	g = b
	q = y
	goto b
q:
	g = p
	q = b
	goto b
p:
	A = 1
	p = b<<(uint(A)%32) | A
	if p < f {
		n = p
		o = b
		b = n
		y = o
		goto o
	}
	goto q
f:
	B = g
	goto g
r:
	i = t
	u = c
	goto c
l:
	F = 1
	t = c<<(uint(F)%32) | F
	if t < h {
		r = t
		s = c
		c = r
		D = s
		goto k
	}
	goto r
m:
	G = i
	goto n
s:
	j = N
	goto a
j:
	v = (d-e)>>1 + e
	U = *(*int32)(unsafe.Add(a, uint32(l2+v<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+1564)))
	w = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, U, l1, l0)
	a = m.M
	if w != 0 {
		goto t
	}
	J = v
u:
	K = 1
	if w < K {
		goto v
	}
	L = v + K
w:
	N = -1
	if N < w {
		d = J
		e = L
		goto i
	}
	goto s
t:
	J = d
	goto u
v:
	L = e
	goto w
}
func Fn1769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, am, c, r, an, ao, z, k, A, B, C, D, ap, E, F, aq int32
	var G, H, ar, I, as, at, s, J, l, K, L, N, O, au, P, Q int32
	var av, R, S, aw, T, ax, ay, t, az, g, u, aA, U, V, W, n int32
	var aB, X, Y, Z, v, w, b, aC, aD, d, aa, ab, ac, ad, aE, o int32
	var p, aF, aG, h, aH, ae, q, af, ag, e, aI, ah, ai, x, y, aj int32
	var i, ak, al, aJ, aK, f int32
	_, _ = aH, aI
	j = 0
	am = m.G0
	c = am - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	r = 2147483647
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	if uint32(l2+-1) < 3 {
		goto n
	}
	an = Fn4626(m, 16781838, l2, 1, 3)
	a = m.M
	if an == 0 {
		f = j
		goto a
	}
n:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		g = r
		goto d
	}
	z = 4
	k = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	A = c + 12
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, uint32(k+z)))
	if C != 19610276 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if 15 < uint32(D) {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k+12)))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ap * (E - D&3)
	s = E
f:
	if s == 0 {
		f = j
		goto a
	}
	if l2 == 2 {
		g = r
		goto d
	}
	J = 8
	l = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	K = c + J
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	N = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if N != 19610276 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if 15 < uint32(O) {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l+12)))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = au * (P - O&3)
	t = P
h:
	if t == 0 {
		f = j
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = az
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < u {
		n = u
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = aA + u
	V = 0
	if V < U {
		goto p
	}
	W = V
q:
	n = W
o:
	if -1 < g {
		v = g
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = aB + g
	Y = 0
	if Y < X {
		goto s
	}
	Z = Y
t:
	v = Z
r:
	if uint32(v) <= uint32(n) {
		goto c
	}
	w = n << 2
	b = n
u:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(aC) <= uint32(b) {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = *(*int32)(unsafe.Add(a, uint32(aD+w)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
v:
	ab = Fn2344(m, d, ao, 2)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
i:
	if ab < 1 {
		goto w
	}
	if 1029 < uint32(b+5) {
		goto x
	}
	i = b<<4 + 19674560
b:
	f = i
a:
	m.G0 = c + 16
	return f
e:
	F = *(*int32)(unsafe.Add(a, uint32(C+48)))
	if F == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F+132)))
	if aq == 0 {
		goto j
	}
	G = Fn507(m, k, 0)
	a = m.M
	if G != -1 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if H == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if ar != 0 {
		I = 0
		goto y
	}
k:
	*(*int32)(unsafe.Add(a, uint32(A))) = G
	I = 1
y:
	s = I
	goto f
j:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4466(m, B, at, 16920040)
	a = m.M
	s = as
	goto f
g:
	Q = *(*int32)(unsafe.Add(a, uint32(N+48)))
	if Q == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(Q+132)))
	if av == 0 {
		goto l
	}
	R = Fn507(m, l, 0)
	a = m.M
	if R != -1 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(L+88)))
	if S == 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if aw != 0 {
		T = 0
		goto z
	}
m:
	*(*int32)(unsafe.Add(a, uint32(K))) = R
	T = 1
z:
	t = T
	goto h
l:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4466(m, L, ay, 16920040)
	a = m.M
	t = ax
	goto h
p:
	W = U
	goto q
s:
	Z = X
	goto t
c:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aK, 16784903)
	a = m.M
	f = aJ
	goto a
w:
	ak = 0
	if ab < ak {
		f = ak
		goto a
	}
	al = b + 1
	if v != al {
		w = w + 4
		b = al
		goto u
	}
	goto c
x:
	if 2147483646 < uint32(b+1073741823) {
		goto A
	}
	aE = 0
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	if p == aE {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31]))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32]))) = aG + -1
	Fn2386(m, p)
	a = m.M
	q = p
C:
	af = b >> 31
	*(*int32)(unsafe.Add(a, uint32(q+12))) = b ^ af - af
	ag = 8
	*(*int32)(unsafe.Add(a, uint32(q+ag))) = int32(uint32(b)>>30)&2 | ag
	i = q
	goto b
A:
	e = Fn2589(m, 20)
	a = m.M
	if e != 0 {
		goto D
	}
	aI = Fn4493(m)
	a = m.M
	i = 0
	goto b
B:
	h = Fn2589(m, 16)
	a = m.M
	if h == 0 {
		aH = Fn4493(m)
		a = m.M
		i = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19610276
	ae = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = ae + 1
E:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	q = h
	goto C
D:
	ah = b >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	ai = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < ai {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = ai + 1
F:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = int32(uint32(b)>>30)&2 | 16
	x = e + 12
	y = b ^ ah - ah
G:
	*(*int32)(unsafe.Add(a, uint32(x))) = y & 1073741823
	aj = int32(uint32(y) >> 30)
	if aj != 0 {
		x = x + 4
		y = aj
		goto G
	}
	i = e
	goto b
}
func Fn1928(m *base.Module, l0 int32) {
	a := m.M
	var j, z, k, b, A, c, l, d, n, o, e, p, q, r, f, s int32
	var g, t, u, h, v, w, x, B, C, i, y, D int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + -1
	if j != 1 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
	k = int32(1) << (uint(z) % 32)
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
	if A == 0 {
		goto h
	}
	if b < 1 {
		goto b
	}
	c = int32(int64(k)+int64(l0)) + 24
	l = b
i:
	d = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	r = l + -1
	if r != 0 {
		c = c + 8
		l = r
		goto i
	}
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if B != 3 {
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
	if C != 1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	if 79 < uint32(y) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34]))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35]))) = l0
	return
a:
	return
h:
	if b < 1 {
		goto b
	}
	f = int32(int64(k)+int64(l0)) + 28
	s = b
j:
	g = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	if g == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
f:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto g
	}
	Fn2323(m, h)
	a = m.M
g:
	x = s + -1
	if x != 0 {
		f = f + 12
		s = x
		goto j
	}
	goto b
e:
	Fn2582(m, l0)
	a = m.M
	goto a
}
func Fn1938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, Q, x, i, j, y, z, A, k, B, R, C, l, n, b, o int32
	var p, S, D, T, E, U, F, G, H, V, d, g, q, W, I, X int32
	var h, r, J, K, L, e, s, N, O, Y, t, u, v, w, Z, P int32
	var c int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19614240 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f+84)))
	if Q&536870912 != 0 {
		goto c
	}
	x = 19614240
	i = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if i != 0 {
		goto f
	}
	j = f
g:
	if j != x {
		goto h
	}
	n = 1
d:
	if n == 0 {
		return 0
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if o == 0 {
		goto i
	}
	p = 0
	if b < p {
		c = p
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if S <= b {
		c = p
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(D+5))))
	E = o + 4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	F = 2
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E+U<<(uint(F)%32)+b))))
	H = *(*int32)(unsafe.Add(a, uint32(int32(int64(D)+int64(int32(1)<<(uint(T)%32)))+G<<3+20)))
	V = *(*int32)(unsafe.Add(a, uint32(E+G<<(uint(F)%32))))
	t = H + 12
	u = b
	v = V
	w = H
e:
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	if l2 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
j:
	if l3 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
k:
	P = 1
	if l4 == 0 {
		c = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = Z
	c = P
a:
	return c
b:
	n = l
	goto d
f:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if A < 1 {
		l = z
		goto b
	}
	k = i + 16
	B = A
l:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if R == x {
		goto m
	}
	C = B + -1
	if C == 0 {
		l = z
		goto b
	}
	k = k + 4
	B = C
	goto l
n:
	l = 0
	goto b
h:
	y = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if y != 0 {
		j = y
		goto g
	}
	goto n
m:
	n = 1
	goto d
i:
	d = 0
	if b < d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	q = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if q <= b {
		c = d
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	I = int32(int64(g)+int64(int32(1)<<(uint(W)%32))) + 20
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	if X == 0 {
		goto o
	}
	h = I + b<<3
	r = b
p:
	J = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if J != 0 {
		goto q
	}
	K = r + 1
	if q != K {
		h = h + 8
		r = K
		goto p
	}
	c = d
	goto a
o:
	e = I + b*12
	s = b
r:
	N = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if N != 0 {
		goto s
	}
	O = s + 1
	if q != O {
		e = e + 12
		s = O
		goto r
	}
	c = d
	goto a
q:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	t = L + 12
	u = r
	v = J
	w = L
	goto e
s:
	Y = *(*int32)(unsafe.Add(a, uint32(e+4)))
	t = e
	u = s
	v = N
	w = Y
	goto e
}
func Fn1954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, b, f, ab, w, j, k, x, y, z, l, A, ac, B, n, o int32
	var ad, ae, C, d, af, ag, ah, ai, D, E, aj, ak, F, c, al, G int32
	var am, an, H, g, I, J, p, K, q, r, L, N, O, s, P, ao int32
	var Q, t, u, R, ap, S, T, aq, U, V, W, ar, e, X, Y, Z int32
	var h, i, v int32
	_, _, _ = ad, ah, aq
	aa = m.G0
	b = aa - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19614240 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f+84)))
	if ab&536870912 != 0 {
		goto b
	}
	w = 19614240
	j = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if j != 0 {
		goto j
	}
	k = f
k:
	if k != w {
		goto l
	}
	o = 1
f:
	if o != 0 {
		goto b
	}
	ad = 0
	ae = m.G0
	C = 16
	d = ae - C
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2568
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = *(*int32)(unsafe.Add(a, _consts[12]))
	ah = Fn4459(m, af, ag, 16855515, d)
	a = m.M
	m.G0 = d + C
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	v = -1
g:
	m.G0 = b + 16
	return v
b:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ai != 19646544 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if D != -1 {
		W = D
		goto h
	}
m:
	E = Fn2347(m, l1)
	a = m.M
	if E != -1 {
		W = E
		goto h
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	F = ak + 88
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aj
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	if al == G {
		goto n
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	H = an + 88
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	if g == am {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto a
	}
	Fn2323(m, g)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	v = -1
	goto g
c:
	o = n
	goto f
j:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if z < 1 {
		n = y
		goto c
	}
	l = j + 16
	A = z
o:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if ac == w {
		goto p
	}
	B = A + -1
	if B == 0 {
		n = y
		goto c
	}
	l = l + 4
	A = B
	goto o
q:
	n = 0
	goto c
l:
	x = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if x != 0 {
		k = x
		goto k
	}
	goto q
p:
	o = 1
	goto f
h:
	ar = Fn1934(m, l0, l1, W, b+12)
	a = m.M
	if ar != -3 {
		goto r
	}
	h = 0
	i = -1
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	v = i
	goto g
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p != 19614240 {
		goto s
	}
	S = 17017318
	T = G
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	aq = Fn4454(m, T, S, b)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
s:
	K = 19614240
	q = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if q != 0 {
		goto u
	}
	r = p
v:
	if r != K {
		goto w
	}
	u = 1
i:
	if u != 0 {
		goto x
	}
	R = 17017359
y:
	ap = *(*int32)(unsafe.Add(a, _consts[11]))
	S = R
	T = ap
	goto t
e:
	u = t
	goto i
u:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if O < 1 {
		t = N
		goto e
	}
	s = q + 16
	P = O
z:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if ao == K {
		goto A
	}
	Q = P + -1
	if Q == 0 {
		t = N
		goto e
	}
	s = s + 4
	P = Q
	goto z
B:
	t = 0
	goto e
w:
	L = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if L != 0 {
		r = L
		goto v
	}
	goto B
A:
	u = 1
	goto i
x:
	R = 17017318
	goto y
r:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		X = 0
		h = X
		i = X
		goto d
	}
	Y = 1
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		h = e
		i = Y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
	h = e
	i = Y
	goto d
}
func Fn1979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, f, h, aj, C, k, l, D, E, F, n, G, ak, H, o, p int32
	var al, am, an, I, g, ao, ap, aq, ar, q, as, J, K, at, au, L int32
	var e, av, N, aw, ax, O, i, P, Q, r, R, s, t, S, T, U int32
	var u, V, ay, W, v, w, X, az, Y, Z, aA, aa, ab, ac, x, aB int32
	var j, aC, y, z, ad, c, A, ae, af, B, ag, ah, b, d int32
	_, _, _ = am, aq, aA
	ai = m.G0
	f = ai - 16
	m.G0 = f
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if aj&32 != 0 {
		goto i
	}
	if l2 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
j:
	if h == 19614240 {
		goto k
	}
	C = 19614240
	k = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if k != 0 {
		goto l
	}
	l = h
m:
	if l != C {
		goto n
	}
	p = 1
f:
	if p == 0 {
		goto o
	}
k:
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, al, 16855102)
	a = m.M
	d = -1
b:
	m.G0 = f + 16
	return d
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ar != 0 {
		goto p
	}
	q = 0
	if l2 == q {
		d = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	d = q
	goto b
o:
	am = 0
	an = m.G0
	I = 16
	g = an - I
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 3288
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	ap = *(*int32)(unsafe.Add(a, _consts[12]))
	aq = Fn4459(m, ao, ap, 16855515, g)
	a = m.M
	m.G0 = g + I
	d = -1
	goto b
d:
	p = o
	goto f
l:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if F < 1 {
		o = E
		goto d
	}
	n = k + 16
	G = F
q:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if ak == C {
		goto r
	}
	H = G + -1
	if H == 0 {
		o = E
		goto d
	}
	n = n + 4
	G = H
	goto q
s:
	o = 0
	goto d
n:
	D = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if D != 0 {
		l = D
		goto m
	}
	goto s
r:
	p = 1
	goto f
p:
	as = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if as != 19646544 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if J != -1 {
		x = J
		goto g
	}
t:
	K = Fn2347(m, l1)
	a = m.M
	if K != -1 {
		x = K
		goto g
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	L = au + 88
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = at
	av = *(*int32)(unsafe.Add(a, uint32(e+4)))
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	if av == N {
		goto u
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	O = ax + 88
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = e
	if i == aw {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	ac = -1
	if l2 == 0 {
		d = ac
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	d = ac
	goto b
g:
	aB = m.G0
	j = aB - 16
	m.G0 = j
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aC != 0 {
		goto v
	}
	y = 0
	if l2 == y {
		b = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = y
a:
	m.G0 = j + 16
	d = b
	goto b
u:
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r != 19614240 {
		goto w
	}
	Y = 17017318
	Z = N
x:
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	aA = Fn4454(m, Z, Y, f)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
	goto c
w:
	R = 19614240
	s = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if s != 0 {
		goto y
	}
	t = r
z:
	if t != R {
		goto A
	}
	w = 1
h:
	if w != 0 {
		goto B
	}
	X = 17017359
C:
	az = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = X
	Z = az
	goto x
e:
	w = v
	goto h
y:
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if U < 1 {
		v = T
		goto e
	}
	u = s + 16
	V = U
D:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if ay == R {
		goto E
	}
	W = V + -1
	if W == 0 {
		v = T
		goto e
	}
	u = u + 4
	V = W
	goto D
F:
	v = 0
	goto e
A:
	S = *(*int32)(unsafe.Add(a, uint32(t+128)))
	if S != 0 {
		t = S
		goto z
	}
	goto F
E:
	w = 1
	goto h
B:
	X = 17017318
	goto C
v:
	z = Fn1934(m, l0, l1, x, j+12)
	a = m.M
	if z != -3 {
		goto G
	}
	ad = -1
	if l2 == 0 {
		b = ad
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = ad
	goto a
G:
	if z == -1 {
		goto H
	}
	c = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if c != 0 {
		goto I
	}
H:
	A = 0
	if l2 == A {
		b = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = A
	goto a
I:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if ae == 0 {
		goto J
	}
	Fn1942(m, ae, 2, l0, l1, 0)
	a = m.M
J:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
K:
	Fn1972(m, l0, x, z, c)
	a = m.M
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = c
		b = 1
		goto a
	}
	B = 1
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		b = B
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		b = B
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = B
	goto a
}
func Fn2036(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, p, q, C, D, E, b, h, r, F, s, G, H, d, f, I int32
	var J, i, j, t, u, K, k, l, v, w, n, e, x, y, L, o int32
	var z, A, B, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 0 {
		return 0
	}
	p = l0 + 12
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	C = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if q != C {
		D = 0
		E = *(*int32)(unsafe.Add(a, _consts[36]))
		Fn4467(m, E, 16856977)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(p))) = -1
		return D
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	h = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if h == 0 {
		goto d
	}
	if q <= b {
		goto a
	}
	r = h + 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	s = 2
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r+F<<(uint(s)%32)+b))))
	H = *(*int32)(unsafe.Add(a, uint32(r+G<<(uint(s)%32))))
	n = b
	e = H
c:
	x = l0 + 24
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn4467(m, L, 16861023)
	a = m.M
a:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		g = o
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		g = o
		goto b
	}
	Fn2323(m, c)
	a = m.M
	return 0
b:
	return g
e:
	*(*int32)(unsafe.Add(a, uint32(x))) = y + -1
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = n + 1
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	g = e
	goto b
d:
	d = *(*int32)(unsafe.Add(a, uint32(c+24)))
	f = *(*int32)(unsafe.Add(a, uint32(d+16)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	if I == 0 {
		goto f
	}
	if f <= b {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	i = b
	j = int32(int64(int32(1)<<(uint(J)%32))+int64(b<<3)) + d + 24
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if t != 0 {
		n = i
		e = t
		goto c
	}
	u = i + 1
	if f != u {
		i = u
		j = j + 8
		goto g
	}
	goto a
f:
	if f <= b {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	k = b
	l = int32(int64(int32(1)<<(uint(K)%32))+int64(b*12)) + d + 28
h:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v != 0 {
		n = k
		e = v
		goto c
	}
	w = k + 1
	if f == w {
		goto a
	}
	k = w
	l = l + 12
	goto h
}
func Fn2056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, ao, ap, e, A, B, C, D, E, c, F, aq, f, ar, as int32
	var at, r, s, G, H, I, t, J, au, K, L, u, av, g, h, aw int32
	var ax, N, O, v, P, Q, ay, az, R, S, d, T, aA, w, aB, U int32
	var i, aC, j, V, k, W, X, l, Y, Z, aa, n, ab, o, ac, ad int32
	var p, ae, af, ag, aD, aE, q, ah, aF, b, ai, aj, ak, al, x, am int32
	var aG, an, aH int32
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z < y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
j:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = ao + ap
	if e == 0 {
		u = y
		goto h
	}
	A = 3
	B = e & A
	C = 0
	if uint32(e+-1) < uint32(A) {
		G = C
		H = C
		goto k
	}
	D = 0
	E = D
	c = l1 + 16
	F = D
l:
	aq = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	f = 0
	ar = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	as = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	r = E + base.B2i32(aq != f) + base.B2i32(ar != f) + base.B2i32(as != f) + base.B2i32(at != f)
	s = F + 4
	if e&-4 != s {
		E = r
		c = c + 16
		F = s
		goto l
	}
	if B == 0 {
		u = r
		goto h
	}
	G = r
	H = s
k:
	I = G
	t = H<<2 + l1 + 4
	J = B
m:
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	K = I + base.B2i32(au != 0)
	L = J + -1
	if L != 0 {
		I = K
		t = t + 4
		J = L
		goto m
	}
	u = K
h:
	av = 0
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	if h == av {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38]))) = ax + -1
	Fn2386(m, h)
	a = m.M
	b = h
o:
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+3836)))
	ak = aj + 4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	x = b + -8
	*(*int32)(unsafe.Add(a, uint32(al))) = x
	am = b + -4
	aG = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al | aG&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = u
	an = ai + 3824
	aH = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aH + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak))) = x
	return b
n:
	N = 19611248
	O = 0
	v = *(*int32)(unsafe.Add(a, _consts[39]))
	P = *(*int32)(unsafe.Add(a, _consts[40]))
	if v&4 == O {
		S = P
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, _consts[41]))
	ay = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	az = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	R = ay + az
	S = P + R<<2 + (R+3)&-4 + 4
p:
	d = Fn4589(m, S, (int32(uint32(v)>>14)&1+base.B2i32(v&24 != O))<<3)
	a = m.M
	if d == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = N
	T = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < T {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = T + 1
q:
	Fn2386(m, d)
	a = m.M
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if aA&4 == 0 {
		goto i
	}
	Fn2054(m, d, N)
	a = m.M
i:
	if d != 0 {
		b = d
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + -1
	if w != 1 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
	U = int32(1) << (uint(aB) % 32)
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
	if aC == 0 {
		goto r
	}
	if i < 1 {
		goto b
	}
	j = int32(int64(U)+int64(l0)) + 24
	V = i
s:
	k = *(*int32)(unsafe.Add(a, uint32(j+-4)))
	if k == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto c
	}
	Fn2323(m, k)
	a = m.M
c:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	if l == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto d
	}
	Fn2323(m, l)
	a = m.M
d:
	aa = V + -1
	if aa != 0 {
		j = j + 8
		V = aa
		goto s
	}
b:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if aD != 3 {
		goto e
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
	if aE != 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34])))
	if 79 < uint32(ah) {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34]))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35]))) = l0
t:
	return 0
a:
	goto t
r:
	if i < 1 {
		goto b
	}
	n = int32(int64(U)+int64(l0)) + 28
	ab = i
u:
	o = *(*int32)(unsafe.Add(a, uint32(n+-4)))
	if o == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto f
	}
	Fn2323(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto g
	}
	Fn2323(m, p)
	a = m.M
g:
	ag = ab + -1
	if ag != 0 {
		n = n + 12
		ab = ag
		goto u
	}
	goto b
e:
	Fn2582(m, l0)
	a = m.M
	goto a
}
func Fn2067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, I, J, i, r, c, s, t, u, K, j, v, d, w, e, f int32
	var x, g, L, y, N, z, O, k, P, A, B, C, l, n, D, Q int32
	var E, F, o, R, S, p, G, q, H, h, T, U int32
	_ = U
	b = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I+16)))
	if b != l1+J {
		h = 0
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	r = i << 2
	c = Fn2579(m, r+(i+3)&508+4)
	a = m.M
	if c == 0 {
		goto c
	}
	s = 1
	t = c + s
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(u)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(i)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(K)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if j == u {
		goto d
	}
	v = 4
	base.MemoryCopy(m, c+r+v, b+j<<2+v, j)
d:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if d == 0 {
		goto b
	}
	w = d & 3
	if uint32(d) < 4 {
		B = 0
		goto e
	}
	e = 0
f:
	f = c + e
	x = 4
	g = b + e
	L = *(*int32)(unsafe.Add(a, uint32(g+x)))
	*(*int32)(unsafe.Add(a, uint32(f+x))) = L
	y = 8
	N = *(*int32)(unsafe.Add(a, uint32(g+y)))
	*(*int32)(unsafe.Add(a, uint32(f+y))) = N
	z = 12
	O = *(*int32)(unsafe.Add(a, uint32(g+z)))
	*(*int32)(unsafe.Add(a, uint32(f+z))) = O
	k = 16
	P = *(*int32)(unsafe.Add(a, uint32(g+k)))
	*(*int32)(unsafe.Add(a, uint32(f+k))) = P
	A = e + k
	if d<<2&1008 != A {
		e = A
		goto f
	}
	if w == 0 {
		goto b
	}
	B = d & 252
e:
	C = B<<2 + 4
	l = b + C
	n = c + C
	D = w
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	E = 4
	F = D + -1
	if F != 0 {
		l = l + E
		n = n + E
		D = F
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = c
	o = 0
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+16)))
	p = l1 + S
	*(*uint8)(unsafe.Add(a, uint32(p+3))) = uint8(o)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if G == o {
		h = o
		goto a
	}
	q = 0
	H = G << 2
	if H == q {
		h = q
		goto a
	}
	base.MemoryFill(m, p+4, int32(0), H)
	h = q
a:
	return h
c:
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	U = Fn1228(m, T)
	a = m.M
	return -1
}
func Fn2123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, ad, w, ae, x, af, o, y, ag, d, ah, i, z, ai, A, B int32
	var p, j, f, aj, C, D, E, F, g, ak, al, am, q, an, r, G int32
	var H, ao, I, J, s, ap, e, K, aq, L, ar, N, as, at, au, O int32
	var P, av, aw, Q, R, S, b, T, U, ax, ay, az, aA, V, k, aB int32
	var t, W, c, aC, u, X, l, Y, Z, aa, ab, v, ac, aD, aE, n int32
	_, _, _, _ = aj, as, ay, aB
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ad != 19614452 {
		goto i
	}
	if 1073741823 < h {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
j:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w + 1
k:
	ae = Fn1961(m, l0, l1, l3, l2)
	a = m.M
	o = ae
l:
	if o != 0 {
		n = o
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < y {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 1
m:
	ag = m.G0
	d = ag - 16
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ah == i {
		goto n
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	p = z
	j = int32(1) << (uint(z) % 32)
o:
	if 28 < uint32(p) {
		goto p
	}
	f = Fn2579(m, int32(4)<<(uint(p)%32))
	a = m.M
	if f != 0 {
		goto q
	}
p:
	aj = Fn4493(m)
	a = m.M
	e = -1
c:
	m.G0 = d + 16
	if -1 < e {
		goto r
	}
	K = 0
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	L = *(*int32)(unsafe.Add(a, uint32(aq+88)))
	if L == K {
		N = K
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = ar
s:
	if N == 0 {
		as = 0
		at = *(*int32)(unsafe.Add(a, _consts[43]))
		au = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4458(m, au, at, l1)
		a = m.M
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	if P != 0 {
		goto d
	}
	Fn2323(m, l1)
	a = m.M
d:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	V = aA + 88
	k = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = az
	aB = Fn1970(m, l0, l1, l3)
	a = m.M
	if k == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	W = t + 88
	c = *(*int32)(unsafe.Add(a, uint32(W)))
	if c != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = k
e:
	return -1
b:
	return n
i:
	if 1073741823 < h {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
u:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = x + 1
v:
	af = Fn1962(m, l0, l1, l3, l2)
	a = m.M
	o = af
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = v
	if v != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = b
y:
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = b
	ac = l0 + 52
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(aE+e<<2))) = b
	n = 0
	goto b
r:
	av = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+e<<2)))
	if aw == 0 {
		goto z
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < R {
		n = Q
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	if S != 0 {
		n = Q
		goto b
	}
	Fn2323(m, l1)
	a = m.M
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	s = Fn1934(m, l0, l1, l3, d+12)
	a = m.M
	if s != -1 {
		goto A
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J+16)))
	e = ap
	goto c
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	B = int32(1) << (uint(A) % 32)
	if ai == B {
		J = i
		goto f
	}
	p = A
	j = B
	goto o
q:
	C = 1
	if C < j {
		goto B
	}
	D = C
C:
	E = D << 2
	if E == 0 {
		goto D
	}
	base.MemoryFill(m, f, int32(0), E)
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if F == 0 {
		goto g
	}
	g = F
E:
	ak = *(*int32)(unsafe.Add(a, uint32(g+4)))
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	q = Fn1934(m, l0, al, ak, d+8)
	a = m.M
	if q != -1 {
		goto F
	}
	an = *(*int32)(unsafe.Add(a, uint32(am+16)))
	r = an
G:
	if -1 < r {
		goto H
	}
	Fn2582(m, f)
	a = m.M
	e = -1
	goto c
B:
	D = j
	goto C
g:
	H = l0 + 40
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn2582(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = j
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	I = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = I
	J = I
	goto f
F:
	r = q | q>>31
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(f+r<<2))) = g
	G = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if G != 0 {
		g = G
		goto E
	}
	goto g
A:
	e = s | s>>31
	goto c
z:
	b = Fn2579(m, 16)
	a = m.M
	if b != 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	if U != 0 {
		goto h
	}
	Fn2323(m, l1)
	a = m.M
h:
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	ay = Fn1228(m, ax)
	a = m.M
	goto d
a:
	goto e
t:
	aC = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aC == 0 {
		goto I
	}
	u = t + 88
	X = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	Fn1187(m, c, k)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	if l == X {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto a
	}
	Fn2323(m, l)
	a = m.M
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(t+88))) = k
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(v+8))) = b
	goto y
}
func Fn2125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, y, e, l, z, n, o, h, f, c, A, B, p, q, r int32
	var s, d, C, D, E, i, F, j, t, u, G, v, w, k, H, g int32
	_ = B
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if y == e {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	h = l
	f = int32(1) << (uint(l) % 32)
e:
	if 28 < uint32(h) {
		goto f
	}
	c = Fn2579(m, int32(4)<<(uint(h)%32))
	a = m.M
	if c != 0 {
		goto g
	}
f:
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = Fn1228(m, A)
	a = m.M
	g = -1
a:
	m.G0 = b + 16
	return g
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	k = Fn1934(m, l0, l1, l2, b+12)
	a = m.M
	if k != -1 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(w+16)))
	g = H
	goto a
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	o = int32(1) << (uint(n) % 32)
	if z == o {
		w = e
		goto b
	}
	h = n
	f = o
	goto e
g:
	p = 1
	if p < f {
		goto i
	}
	q = p
j:
	r = q << 2
	if r == 0 {
		goto k
	}
	base.MemoryFill(m, c, int32(0), r)
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if s == 0 {
		goto c
	}
	d = s
l:
	C = *(*int32)(unsafe.Add(a, uint32(d+4)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	i = Fn1934(m, l0, D, C, b+8)
	a = m.M
	if i != -1 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(E+16)))
	j = F
n:
	if -1 < j {
		goto o
	}
	Fn2582(m, c)
	a = m.M
	g = -1
	goto a
i:
	q = f
	goto j
c:
	u = l0 + 40
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn2582(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = f
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	v = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = v
	w = v
	goto b
m:
	j = i | i>>31
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c+j<<2))) = d
	t = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if t != 0 {
		d = t
		goto l
	}
	goto c
h:
	g = k | k>>31
	goto a
}
func Fn2194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, p, q, r, s, t, f, u, d, j, v, w, x, y, z int32
	var A, B, C, D, g, E, k, h, F, G, H, I, J, i, l, n int32
	var K, e, L, N, O, b int32
	_, _ = A, G
	o = m.G0
	c = o - 32
	m.G0 = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if p&1 != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if r&1 == 0 {
		goto f
	}
e:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, t, 16795957)
	a = m.M
	b = s
a:
	m.G0 = c + 32
	return b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	d = f + base.B2i32(u == 64)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if j == 0 {
		goto b
	}
	if j != 90 {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if v == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if w != 0 {
		goto b
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	switch B {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, O, 16925710)
	a = m.M
	b = N
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[44]))
	A = Fn4454(m, z, 16834027, c+16)
	a = m.M
	b = y
	goto a
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if x == 0 {
		goto c
	}
	goto b
i:
	g = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	h = l1>>31&k + l1
	if h < g {
		goto j
	}
	if h < k {
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	F = *(*int32)(unsafe.Add(a, _consts[25]))
	G = Fn4454(m, F, 16933664, c)
	a = m.M
	b = g
	goto a
h:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, D, 16779039)
	a = m.M
	b = C
	goto a
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	i = H + J*h
	l = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if l == 0 {
		e = i
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n < 0 {
		e = i
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	e = K + n
d:
	if e == 0 {
		b = g
		goto a
	}
	L = Fn2176(m, l0, e, d)
	a = m.M
	b = L
	goto a
}
func Fn2307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, h, b, V, W, X, Y, Z, u, i, v, aa, ab, w, ac, x int32
	var j, y, ad, k, ae, af, ag, z, A, ah, l, n, ai, e, o, aj int32
	var ak, al, am, an, B, C, d, ao, D, E, ap, F, aq, G, H, ar int32
	var I, J, K, as, f, L, p, N, at, au, q, av, aw, ax, O, P int32
	var ay, r, s, Q, R, S, t, T, g, c int32
	_, _ = Z, ar
	if l1 == 0 {
		U = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, U, 16889260)
		a = m.M
		return -1
	}
	h = -1
	b = Fn2349(m, l0, 19700032)
	a = m.M
	if b == 0 {
		c = h
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if W&32 != 0 {
		goto j
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = Fn4454(m, Y, 16779323, X)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		c = h
		goto a
	}
	i = -1
	v = u + i
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v == 0 {
		g = i
		goto b
	}
	c = i
a:
	return c
b:
	Fn2323(m, b)
	a = m.M
	c = g
	goto a
j:
	if l1 == 19619644 {
		goto k
	}
	if l1 != 0 {
		goto l
	}
	w = 0
m:
	if w != 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, ac, 16895810)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		c = h
		goto a
	}
	j = -1
	y = x + j
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y == 0 {
		g = j
		goto b
	}
	c = j
	goto a
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		c = h
		goto a
	}
	t = -1
	T = S + t
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		c = t
		goto a
	}
	g = t
	goto b
f:
	s = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		c = s
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		c = s
		goto a
	}
	g = s
	goto b
k:
	at = 19699040
	au = 19619644
	q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if av&32 != 0 {
		goto o
	}
	if q == 19614240 {
		goto p
	}
	aw = Fn2866(m, q, 19614240)
	a = m.M
	if aw == 0 {
		goto q
	}
p:
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, ax, 16789825)
	a = m.M
	r = -1
g:
	if r == -1 {
		goto e
	}
	goto f
n:
	ad = 19699040
	k = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if ae&32 != 0 {
		goto r
	}
	if k == 19614240 {
		goto s
	}
	af = Fn2866(m, k, 19614240)
	a = m.M
	if af == 0 {
		goto t
	}
s:
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, ag, 16789825)
	a = m.M
	l = -1
h:
	if l == -1 {
		goto e
	}
	n = 19699116
	ai = m.G0
	e = ai - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if aj&32 != 0 {
		goto u
	}
	if o == 19614240 {
		goto v
	}
	ak = Fn2866(m, o, 19614240)
	a = m.M
	if ak == 0 {
		goto w
	}
v:
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, al, 16855102)
	a = m.M
	f = -1
c:
	m.G0 = e + 16
	if f != -1 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		c = -1
		goto a
	}
	p = -1
	N = L + p
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N == 0 {
		g = p
		goto b
	}
	c = p
	goto a
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+64)))
	w = base.B2i32(ab != 0)
	goto m
r:
	z = *(*int32)(unsafe.Add(a, _consts[45]))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = z + 1
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + 1
y:
	ah = Fn1946(m, b, ad, l1)
	a = m.M
	l = ah
	goto h
t:
	Fn4503(m, 16937485, 2799)
	a = m.M
	l = -1
	goto h
u:
	am = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if am != 0 {
		goto z
	}
	f = 0
	goto c
w:
	Fn4503(m, 16937485, 3288)
	a = m.M
	f = -1
	goto c
z:
	an = *(*int32)(unsafe.Add(a, _consts[47]))
	if an != 19646544 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, _consts[48]))
	if B != -1 {
		K = B
		goto i
	}
A:
	C = Fn2347(m, n)
	a = m.M
	if C != -1 {
		K = C
		goto i
	}
	d = Fn4477(m)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	if ao == D {
		goto B
	}
	Fn4456(m, d)
	a = m.M
d:
	f = -1
	goto c
i:
	as = Fn1978(m, b, n, K, 0)
	a = m.M
	f = as
	goto c
B:
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if E != 19614240 {
		goto C
	}
	G = 17017318
	H = D
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	ar = Fn4454(m, H, G, e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
	goto d
C:
	ap = Fn2866(m, E, 19614240)
	a = m.M
	if ap != 0 {
		goto E
	}
	F = 17017359
F:
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	G = F
	H = aq
	goto D
E:
	F = 17017318
	goto F
o:
	O = *(*int32)(unsafe.Add(a, _consts[45]))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = O + 1
G:
	P = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = P + 1
H:
	ay = Fn1946(m, b, at, au)
	a = m.M
	r = ay
	goto g
q:
	Fn4503(m, 16937485, 2799)
	a = m.M
	r = -1
	goto g
}
func Fn2318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var J, c, b, u, K, v, i, L, w, N, x, j, O, P, y, Q int32
	var z, k, R, S, T, l, A, U, n, V, o, W, p, X, Y, Z int32
	var f, aa, B, q, ab, C, ac, ad, ae, D, h, E, af, d, g, F int32
	var ag, ah, e, ai, aj, ak, al, r, am, an, G, ao, ap, aq, ar, as int32
	var at, au, av, H, aw, s, ax, t, ay, az, aA, I, aB, aC int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = L, O, P, R, S, T, V, Y, Z, ab, ag, ai, ak, al, am, ao
	_, _, _, _, _, _, _, _ = ap, aq, at, au, av, aw, az, aA
	J = m.G0
	c = J - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	u = c + 64
	K = m.G0
	v = 16
	i = K - v
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	L = Fn9572(m, b, 17032171, u)
	a = m.M
	m.G0 = i + v
	if l5 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+48)) = l5
		w = c + 48
		N = m.G0
		x = 16
		j = N - x
		m.G0 = j
		*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
		O = Fn9572(m, b, 17032007, w)
		a = m.M
		m.G0 = j + x
	}
	P = Fn9475(m, b)
	a = m.M
	if l1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	y = c + 32
	Q = m.G0
	z = 16
	k = Q - z
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = y
	R = Fn9572(m, b, 16930259, y)
	a = m.M
	m.G0 = k + z
g:
	T = Fn9475(m, b)
	a = m.M
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
		l = 16
		A = c + l
		U = m.G0
		n = U - l
		m.G0 = n
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
		V = Fn9572(m, b, 16835000, A)
		a = m.M
		m.G0 = n + l
	}
	o = 10
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == W {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if p == X {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(o)
h:
	Z = Fn9475(m, b)
	a = m.M
	if uint32(l0) < 256 {
		goto a
	}
	if l0 == -842150451 {
		goto a
	}
	if l0 == -572662307 {
		goto a
	}
	if l0 == -33686019 {
		goto a
	}
	if 4294967039 < uint32(l0) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(f) < 256 {
		goto a
	}
	if f == -842150451 {
		goto a
	}
	if f == -572662307 {
		goto a
	}
	if f == -33686019 {
		goto a
	}
	if uint32(f) < 4294967040 {
		goto i
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	aa = m.G0
	B = 16
	q = aa - B
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	ab = Fn9572(m, b, 17035940, c)
	a = m.M
	m.G0 = q + B
j:
	aA = Fn9475(m, b)
	a = m.M
	I = 16930281
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = Fn9480(m, aB)
	a = m.M
	Fn5228(m, aC, 1, I, I, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = Fn9501(m, 16929485, 16, 1, b)
	a = m.M
	goto g
c:
	Y = Fn9491(m, b, o)
	a = m.M
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(f+84)))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if -1 < ac {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h = ad
d:
	if -1 < h {
		E = h
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 8
	E = -1
l:
	Fn5769(m, E, l0+(C<<17>>31-base.B2i32(C&24 != 0))<<3)
	a = m.M
	af = m.G0
	d = af - 80
	m.G0 = d
	if uint32(l0) < 256 {
		goto b
	}
	if l0 == -842150451 {
		goto b
	}
	if l0 == -572662307 {
		goto b
	}
	if l0 == -33686019 {
		goto b
	}
	if 4294967039 < uint32(l0) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(g) < 256 {
		goto b
	}
	if g == -842150451 {
		goto b
	}
	if g == -572662307 {
		goto b
	}
	if g == -33686019 {
		goto b
	}
	if uint32(g) < 4294967040 {
		goto m
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = Fn9489(m, F, 17035940, d)
	a = m.M
	H = F
n:
	aw = Fn9475(m, H)
	a = m.M
	m.G0 = d + 80
	s = 10
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == ax {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if t == ay {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(s)
o:
	goto j
k:
	ae = Fn9469(m, b)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ae == 0 {
		h = D
		goto d
	}
	Fn9470(m, b)
	a = m.M
	h = D
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l0
	ah = 0
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = Fn9489(m, e, 17034038, d+64)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aj
	ak = Fn9489(m, e, 17035056, d+48)
	a = m.M
	al = Fn9475(m, e)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	am = Fn9489(m, e, 17034060, d+32)
	a = m.M
	if r == ah {
		G = 16965554
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(r+12)))
	G = an
p:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	ao = Fn9489(m, e, 17033830, d+16)
	a = m.M
	ap = Fn9501(m, 17032190, 18, 1, e)
	a = m.M
	aq = Fn9475(m, e)
	a = m.M
	ar = Fn5348(m)
	a = m.M
	as = Fn4477(m)
	a = m.M
	at = Fn2332(m, l0, e, 0)
	a = m.M
	au = Fn9475(m, e)
	a = m.M
	Fn4456(m, as)
	a = m.M
	Fn5351(m, ar)
	a = m.M
	av = Fn9492(m, 10, e)
	a = m.M
	H = e
	goto n
e:
	az = Fn9491(m, b, s)
	a = m.M
	goto o
}
func Fn2320(m *base.Module, l0 int32) {
	a := m.M
	var ah, c, g, D, ai, E, q, aj, b, F, ak, G, r, al, am, H int32
	var an, I, s, ao, ap, t, J, aq, K, u, ar, as, L, v, N, at int32
	var w, au, av, aw, ax, j, k, l, ay, f, az, n, aA, aB, O, P int32
	var aC, aD, aE, x, Q, aF, y, R, S, T, aG, aH, aI, U, aJ, aK int32
	var e, aL, V, W, aM, aN, aO, aP, aQ, aR, aS, h, z, aT, aU, aV int32
	var X, Y, Z, aW, aX, aY, aZ, a0, a1, aa, o, ab, ac, a2, a3, p int32
	var d, a4, i, ad, ae, a5, A, af, a6, B, a7, C, a8, a9, ag, ba int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aj, al, ao, ap, ar, au, av, aw, aO, aS, aY, aZ, a6, a9, ba
	ah = m.G0
	c = ah - 80
	m.G0 = c
	if uint32(l0) < 256 {
		goto a
	}
	if l0 == -842150451 {
		goto a
	}
	if l0 == -572662307 {
		goto a
	}
	if l0 == -33686019 {
		goto a
	}
	if 4294967039 < uint32(l0) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(g) < 256 {
		goto a
	}
	if g == -842150451 {
		goto a
	}
	if g == -572662307 {
		goto a
	}
	if g == -33686019 {
		goto a
	}
	if uint32(g) < 4294967040 {
		goto k
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = m.G0
	E = 16
	q = ai - E
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	aj = Fn9572(m, D, 17035940, c)
	a = m.M
	m.G0 = q + E
	ag = D
l:
	ba = Fn9475(m, ag)
	a = m.M
	m.G0 = c + 80
	return
k:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	F = c + 64
	ak = m.G0
	G = 16
	r = ak - G
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = F
	al = Fn9572(m, b, 17034038, F)
	a = m.M
	m.G0 = r + G
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = am
	H = c + 48
	an = m.G0
	I = 16
	s = an - I
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = H
	ao = Fn9572(m, b, 17035056, H)
	a = m.M
	m.G0 = s + I
	ap = Fn9475(m, b)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	J = c + 32
	aq = m.G0
	K = 16
	u = aq - K
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = J
	ar = Fn9572(m, b, 17034060, J)
	a = m.M
	m.G0 = u + K
	if t == 0 {
		L = 16965554
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(t+12)))
	L = as
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	v = 16
	N = c + v
	at = m.G0
	w = at - v
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = N
	au = Fn9572(m, b, 17033830, N)
	a = m.M
	m.G0 = w + v
	av = Fn9501(m, 17032190, 18, 1, b)
	a = m.M
	aw = Fn9475(m, b)
	a = m.M
	ax = 0
	j = *(*int32)(unsafe.Add(a, _consts[49]))
	if j != 0 {
		goto n
	}
	k = Fn2575(m, 8)
	a = m.M
	if k == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	l = Fn5349(m, k)
	a = m.M
	Fn2578(m, k)
	a = m.M
	if l == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	f = Fn5298(m, ay, 4)
	a = m.M
	if f == 0 {
		goto o
	}
	az = Fn5698(m)
	a = m.M
	n = f + 16
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aA | 2
	*(*int32)(unsafe.Add(a, uint32(f+108))) = az
	aB = 0
	O = *(*int32)(unsafe.Add(a, _consts[49]))
	if O == aB {
		goto p
	}
	P = O + 16
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aC & -9
p:
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = f
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aE | 8
	*(*int32)(unsafe.Add(a, uint32(f+100))) = aD
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50]))) = Q + -1
	if Q != 1 {
		goto q
	}
	Fn5158(m, x+114852)
	a = m.M
q:
	Fn2578(m, l)
	a = m.M
	y = f
r:
	Fn4658(m, y)
	a = m.M
	R = 1
	S = y
s:
	T = S + 100
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aG + 1
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	U = aI + 88
	aJ = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aH
	aK = m.G0
	e = aK - 16
	m.G0 = e
	aL = Fn7545(m)
	a = m.M
	if aL != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = *(*int32)(unsafe.Add(a, uint32(V+788)))
	if uint32(W) <= uint32(e) {
		goto f
	}
	if uint32(e) < uint32(W+-16384) {
		goto f
	}
	aM = Fn4010(m, V, 16796815)
	a = m.M
	if aM != 0 {
		goto b
	}
f:
	Fn9471(m, b)
	a = m.M
	if l0 != 0 {
		goto t
	}
	aN = Fn4657(m)
	a = m.M
	aO = Fn9501(m, 16979013, 5, 1, b)
	a = m.M
	Fn4658(m, aN)
	a = m.M
g:
	aW = Fn9474(m, b)
	a = m.M
	if aW != 0 {
		goto h
	}
b:
	m.G0 = e + 16
	aZ = Fn9475(m, b)
	a = m.M
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = a1 + 88
	o = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aJ
	if o == a0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto c
	}
	Fn2323(m, o)
	a = m.M
c:
	a2 = 0
	a3 = m.G0
	p = a3 - 16
	m.G0 = p
	d = *(*int32)(unsafe.Add(a, _consts[49]))
	if d == a2 {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[4]))
	if d != a4 {
		goto v
	}
	i = d + 100
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	Fn5277(m, d)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a5 + -1
	A = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = A
	*(*int32)(unsafe.Add(a, _consts[8])) = A
	Fn5280(m, d, 1, A)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if d != af+114856 {
		goto x
	}
	base.MemoryCopy(m, d, int32(17459824), int32(840))
	*(*int32)(unsafe.Add(a, uint32(af+3700))) = d
d:
	m.G0 = p + 16
	B = 10
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == a7 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if C == a8 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 1
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(B)
y:
	ag = b
	goto l
o:
	Fn5245(m, 16892271, 16932312)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn5700(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aF = *(*int32)(unsafe.Add(a, _consts[4]))
	if j == aF {
		R = ax
		S = j
		goto s
	}
	y = j
	goto r
h:
	aX = *(*int32)(unsafe.Add(a, _consts[51]))
	aY = Fn4497(m, aX)
	a = m.M
	Fn9471(m, b)
	a = m.M
	goto b
t:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(0 < aP) {
		aQ = Fn4657(m)
		a = m.M
		aR = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0
		*(*int32)(unsafe.Add(a, uint32(e))) = aR
		aS = Fn9489(m, b, 16978716, e)
		a = m.M
		Fn4658(m, aQ)
		a = m.M
		goto g
	}
	h = Fn2334(m, l0)
	a = m.M
	if h == 0 {
		goto b
	}
	z = Fn3380(m, h, e+12)
	a = m.M
	if z != 0 {
		goto z
	}
	X = 1
A:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto j
	}
	Fn2323(m, h)
	a = m.M
j:
	if z == 0 {
		goto b
	}
	if X == 0 {
		goto h
	}
	goto g
z:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = Fn9501(m, z, 1, aT, b)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = base.B2i32(aU == aV)
	goto A
v:
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	Fn5249(m, 16891864, 16877206, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn5245(m, 16891864, 16932489)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if R != 1 {
		goto d
	}
	a6 = Fn4657(m)
	a = m.M
	goto d
x:
	Fn2578(m, d)
	a = m.M
	goto d
i:
	a9 = Fn9491(m, b, B)
	a = m.M
	goto y
}
func Fn2337(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, j, u, k, N, O, P, e, Q, v, w, p, n, R, x, b int32
	var S, h, y, T, U, z, q, V, l, i, W, c, o, X, r, A int32
	var Y, Z, aa, B, C, s, D, ab, ac, g, f, E, F, ad, ae, t int32
	var af, ag, G, H, I, ah, J, ai, K, aj, d int32
	_, _, _, _, _ = Y, Z, ab, ac, ag
	L = m.G0
	j = L - 16
	m.G0 = j
	if l0 != 0 {
		goto g
	}
	u = 16979853
	k = Fn9540(m, u)
	a = m.M
	if uint32(k) < 2147483631 {
		goto h
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, O, 16876307)
	a = m.M
	n = N
c:
	d = n
a:
	m.G0 = j + 16
	return d
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if R != 19575216 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < x {
		d = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	d = l0
	goto a
h:
	switch k {
	case 0:
		p = 19690960
		goto d
	case 1:
		goto j
	default:
	}
	e = Fn2589(m, k+17)
	a = m.M
	if e != 0 {
		goto k
	}
	Q = Fn4493(m)
	a = m.M
	n = Q
	goto c
d:
	n = p
	goto c
j:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	n = P*24 + 19690980
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19575216
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < v {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = v + 1
l:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = k
	w = k + 1
	if w == 0 {
		p = e
		goto d
	}
	base.MemoryCopy(m, e+16, u, w)
	p = e
	goto d
i:
	b = Fn2867(m, l0, 19699428)
	a = m.M
	if b == 0 {
		goto m
	}
	S = 0
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(y+85))))
	if T&8 == S {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(y+28)))
	z = *(*int32)(unsafe.Add(a, uint32(b+U)))
	if z != 0 {
		goto o
	}
n:
	q = 0
	V = Fn889(m, h, b, q, q, q)
	a = m.M
	f = V
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	if f != 0 {
		goto q
	}
	d = 0
	goto a
m:
	I = 0
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	J = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if J == I {
		K = I
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = ai
r:
	if K == 0 {
		goto s
	}
	d = 0
	goto a
o:
	l = 0
	i = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, l, l, l)
	a = m.M
	W = m.G0
	c = W - 64
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if i != 0 {
		goto t
	}
	if o == 0 {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if X != 0 {
		g = 0
		goto b
	}
u:
	r = 0
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	if b == r {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	Y = Fn4459(m, h, A, 16854222, c+16)
	a = m.M
	g = r
b:
	m.G0 = c + 64
	f = g
	goto p
t:
	if o == 0 {
		g = i
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if aa == 0 {
		g = i
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto f
	}
	Fn2323(m, i)
	a = m.M
f:
	s = 0
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	if b == s {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	ab = Fn4489(m, h, D, 16794399, c+48)
	a = m.M
	g = s
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	Z = Fn4459(m, h, A, 16854176, c)
	a = m.M
	g = r
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	ac = Fn4489(m, h, D, 16794356, c+32)
	a = m.M
	g = s
	goto b
q:
	ad = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&8 != 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = l0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	t = 0
	af = *(*int32)(unsafe.Add(a, _consts[11]))
	ag = Fn4454(m, af, 16951077, j)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		d = t
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		d = t
		goto a
	}
	Fn2323(m, f)
	a = m.M
	d = t
	goto a
s:
	aj = Fn804(m, l0)
	a = m.M
	d = aj
	goto a
}
func Fn2340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	S = Fn4454(m, R, 17024118, c)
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
	if d != 132 {
		goto h
	}
	s = 1
	t = Fn2343(m, l0, l1, 0, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	if t != 0 {
		b = s
		goto a
	}
	i = 0
	T = *(*int32)(unsafe.Add(a, _consts[4]))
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
	if d != 978 {
		goto l
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	e = Fn2926(m, l0, l1, c+12)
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
	if d != 964 {
		goto q
	}
	y = 1
	z = Fn2294(m, l0, l1, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	if z != 0 {
		b = y
		goto a
	}
	n = 0
	W = *(*int32)(unsafe.Add(a, _consts[4]))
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
	D = Fn3380(m, l1, 0)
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
	ac = *(*int32)(unsafe.Add(a, _consts[53]))
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if F == p {
		G = p
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = ae
w:
	af = Fn4470(m, G, ac)
	a = m.M
	if af == 0 {
		goto d
	}
	H = 0
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn2323(m, g)
	a = m.M
c:
	b = p
	goto a
}
func Fn2432(m *base.Module, l0 int32) {
	a := m.M
	var C, D, E, an, F, ao, ap, h, s, G, H, I, J, K, i, e int32
	var p, aq, ar, as, L, at, N, au, O, av, t, q, P, aw, Q, ax int32
	var R, f, ay, g, u, S, az, aA, aB, j, T, aC, b, d, U, V int32
	var W, X, r, aD, k, l, Y, Z, aa, ab, ac, v, w, n, ad, x int32
	var ae, y, af, z, ag, c, ah, ai, aE, A, aj, aF, ak, aG, aH, aI int32
	var aJ, al, aK, B, aL, o, am, aM int32
	_ = aL
	C = l0 + 14
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	E = D & 253
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(E)
	an = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if D&1 != 0 {
		i = 74
		goto b
	}
	F = 73
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	if ao&4 != 0 {
		i = F
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	h = ap + 3
	s = int32(uint32(h) >> 2)
	if 19 < uint32(h) {
		goto f
	}
	G = 1
	if 7 < uint32(h) {
		goto g
	}
	H = G
h:
	i = H
b:
	e = an + i*12
	p = e + 712
	aq = *(*int32)(unsafe.Add(a, uint32(e+720)))
	if 32768 < uint32(aq) {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+716)))
	if ar != l0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if as != l0 {
		goto c
	}
	L = l0 + 15
	at = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = 32
	au = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	if uint32(au) < 4097 {
		goto i
	}
	O = 8
j:
	av = at&1 | O
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(av)
	t = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	q = base.I32_div_s(p-t+-712, int32(12))
	P = t + 168
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(aw) <= uint32(q) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = q
k:
	Q = t + 172
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(q) <= uint32(ax) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = q
	return
f:
	if 32771 < uint32(h) {
		i = F
		goto b
	}
	if uint32(h) < 68 {
		goto l
	}
	I = s
m:
	J = I + -1
	K = base.I32_clz(J)
	i = int32(uint32(J)>>(uint(29-K)%32))&3 - K<<2 + 121
	goto b
g:
	H = (s + G) & 14
	goto h
l:
	I = (s + 3) & 60
	goto m
d:
	return
c:
	*(*uint8)(unsafe.Add(a, uint32(l0+14))) = uint8(E)
	R = l0 + 44
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if u == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u+48))) = g
n:
	if g == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g+52))) = u
o:
	S = e + 716
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	if l0 != az {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aA
p:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 != aB {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	j = *(*int32)(unsafe.Add(a, uint32(e+720)))
	if 512 < uint32(j) {
		goto a
	}
	T = j + 3
	aC = *(*int32)(unsafe.Add(a, uint32(f+T&-4+196)))
	if g != 0 {
		goto q
	}
	b = 17089152
r:
	if aC == b {
		goto a
	}
	d = int32(uint32(T) >> 2)
	if uint32(j) < 5 {
		n = 0
		goto s
	}
	if 16 < uint32(j) {
		goto t
	}
	X = (d + 1) & 14
u:
	r = e + 700
v:
	aD = *(*int32)(unsafe.Add(a, uint32(r+8)))
	k = aD + 3
	l = int32(uint32(k) >> 2)
	if 19 < uint32(k) {
		goto w
	}
	Y = 1
	if 7 < uint32(k) {
		goto x
	}
	Z = Y
y:
	v = Z
e:
	if uint32(r) <= uint32(f+712) {
		goto z
	}
	if X == v {
		r = r + -12
		goto v
	}
z:
	if uint32(l) < uint32(d) {
		goto A
	}
	w = d
B:
	if uint32(d) < uint32(w) {
		goto a
	}
	n = w
s:
	ad = d - n
	x = (ad + 1) & 7
	if x == 0 {
		z = n
		goto C
	}
	ae = x
	y = n<<2 + f + 196
D:
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	af = ae + -1
	if af != 0 {
		ae = af
		y = y + 4
		goto D
	}
	z = n + x
C:
	if uint32(ad) < 7 {
		goto a
	}
	ag = d - z + 1
	c = f + z<<2
E:
	*(*int32)(unsafe.Add(a, uint32(c+224))) = b
	*(*int32)(unsafe.Add(a, uint32(c+220))) = b
	*(*int32)(unsafe.Add(a, uint32(c+216))) = b
	*(*int32)(unsafe.Add(a, uint32(c+212))) = b
	*(*int32)(unsafe.Add(a, uint32(c+208))) = b
	*(*int32)(unsafe.Add(a, uint32(c+204))) = b
	*(*int32)(unsafe.Add(a, uint32(c+200))) = b
	*(*int32)(unsafe.Add(a, uint32(c+196))) = b
	ah = ag + -8
	if ah != 0 {
		ag = ah
		c = c + 32
		goto E
	}
a:
	ai = f + 164
	aE = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aE + -1
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = 0
	A = l0 + 14
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aj&1 == 0 {
		al = aj
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	ak = aF + 176
	aG = *(*int32)(unsafe.Add(a, uint32(ak)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0+12))))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aG - aH*aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	al = aJ
F:
	aK = al & 254
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	B = ay + 20
	aL = Fn2486(m, l0, B)
	a = m.M
	o = (l0 + -1) & -4194304
	am = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if am != 0 {
		goto G
	}
	Fn2487(m, o, B)
	a = m.M
	return
i:
	O = N
	goto j
q:
	b = g
	goto r
t:
	if uint32(j) < 65 {
		goto H
	}
	U = d
I:
	V = U + -1
	W = base.I32_clz(V)
	X = int32(uint32(V)>>(uint(29-W)%32))&3 - W<<2 + 121
	goto u
H:
	U = (d + 3) & 60
	goto I
w:
	if uint32(k) <= 32771 {
		goto J
	}
	v = 73
	goto e
x:
	Z = (l + Y) & 14
	goto y
J:
	if uint32(k) < 68 {
		goto K
	}
	aa = l
L:
	ab = aa + -1
	ac = base.I32_clz(ab)
	v = int32(uint32(ab)>>(uint(29-ac)%32))&3 - ac<<2 + 121
	goto e
K:
	aa = (l + 3) & 60
	goto L
A:
	w = l + 1
	goto B
G:
	aM = *(*int32)(unsafe.Add(a, uint32(o+80)))
	if am == aM {
		Fn2488(m, o, B)
		a = m.M
		return
	}
	Fn2489(m, o, 0)
	a = m.M
	goto d
}
func Fn2435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, k, C, l, d, n, D, o, e, p, E, q, f, r, F int32
	var s, g, h, G, i, t, N, H, u, v, O, I, w, x, P, J int32
	var y, z, Q, K, A, B, L, b int32
	j = l0 + 40
b:
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	k = c & 3
	if k != 1 {
		goto c
	}
	C = Fn9226(m)
	a = m.M
	if C != 0 {
		goto d
	}
e:
	l = l0 + 40
f:
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	n = d & 3
	if n != 1 {
		goto g
	}
	D = Fn9226(m)
	a = m.M
	if D != 0 {
		goto h
	}
i:
	o = l0 + 40
j:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = e & 3
	if p != 1 {
		goto k
	}
	E = Fn9226(m)
	a = m.M
	if E != 0 {
		goto l
	}
m:
	q = l0 + 40
n:
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	r = f & 3
	if r != 1 {
		goto o
	}
	F = Fn9226(m)
	a = m.M
	if F != 0 {
		goto p
	}
q:
	s = l0 + 40
r:
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	h = g & 3
	G = 1
	i = base.B2i32(h != G)
	if h == G {
		b = i
		goto a
	}
	if l1 == h {
		b = i
		goto a
	}
	if l2|base.B2i32(h != 3) == 0 {
		b = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	N = base.B2i32(t == g)
	if t == g {
		goto s
	}
	H = t
t:
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	if N == 0 {
		goto r
	}
	b = i
a:
	return b
u:
	b = A
	goto a
c:
	A = 1
	if l1 == k {
		b = A
		goto a
	}
	if l2|base.B2i32(k != 3) == 0 {
		b = A
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B == c {
		goto v
	}
	L = B
w:
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if B != c {
		goto b
	}
	goto u
d:
	*(*int32)(unsafe.Add(a, _consts[27])) = C
	goto e
g:
	y = 1
	if l1 == n {
		b = y
		goto a
	}
	if l2|base.B2i32(n != 3) == 0 {
		b = y
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = base.B2i32(z == d)
	if z == d {
		goto x
	}
	K = z
y:
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if Q == 0 {
		goto f
	}
	b = y
	goto a
h:
	*(*int32)(unsafe.Add(a, _consts[27])) = D
	goto i
k:
	w = 1
	if l1 == p {
		b = w
		goto a
	}
	if l2|base.B2i32(p != 3) == 0 {
		b = w
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	P = base.B2i32(x == e)
	if x == e {
		goto z
	}
	J = x
A:
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	if P == 0 {
		goto j
	}
	b = w
	goto a
l:
	*(*int32)(unsafe.Add(a, _consts[27])) = E
	goto m
o:
	u = 1
	if l1 == r {
		b = u
		goto a
	}
	if l2|base.B2i32(r != 3) == 0 {
		b = u
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	O = base.B2i32(v == f)
	if v == f {
		goto B
	}
	I = v
C:
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	if O == 0 {
		goto n
	}
	b = u
	goto a
p:
	*(*int32)(unsafe.Add(a, _consts[27])) = F
	goto q
s:
	H = g&-4 | l1
	goto t
B:
	I = f&-4 | l1
	goto C
z:
	J = e&-4 | l1
	goto A
x:
	K = d&-4 | l1
	goto y
v:
	L = c&-4 | l1
	goto w
}
func Fn2500(m *base.Module) {
	a := m.M
	var k, f, D, g, l, n, o, h, E, p, d, F, q, r, G, i int32
	var s, j, t, H, u, I, J, K, v, L, e, N, w, O, P, Q int32
	var R, S, T, U, V, W, X, b, x, c, Y, Z, aa, y, z, A int32
	var B, C int32
	_, _, _, _, _ = D, F, K, P, S
	k = 10000
	f = 0
b:
	D = 0
	g = *(*int32)(unsafe.Add(a, _consts[54]))
	if g != 0 {
		goto c
	}
	l = 1
d:
	*(*int32)(unsafe.Add(a, _consts[54])) = l
	if g == 0 {
		goto e
	}
	n = f + -1
	if uint32(f) < 2 {
		goto f
	}
	o = Fn9226(m)
	a = m.M
	if o != 0 {
		goto g
	}
a:
	if uint32(n) < 100 {
		goto h
	}
	q = 100
i:
	r = k + -1
	if r != 0 {
		k = r
		f = q
		goto b
	}
	Fn2427(m, 21, 17037361, 0)
	a = m.M
e:
	G = 0
	i = *(*int32)(unsafe.Add(a, _consts[55]))
	s = 16384
	if uint32(i) < uint32(s) {
		goto j
	}
	j = s
k:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[56]))) = uint8(t)
	*(*int32)(unsafe.Add(a, _consts[55])) = i + 1
	H = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if H != t {
		u = 19930080
		I = *(*int32)(unsafe.Add(a, _consts[3]))
		J = Fn9540(m, u)
		a = m.M
		K = Fn9501(m, u, 1, J, I)
		a = m.M
	}
	v = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = 992
	L = 10
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[56]))) = uint8(L)
	*(*int32)(unsafe.Add(a, _consts[54])) = v
	*(*int32)(unsafe.Add(a, _consts[58])) = v
	e = G
l:
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	if N != 0 {
		goto m
	}
	Fn2428(m, e+19626400)
	a = m.M
m:
	w = e + 20
	if w != 760 {
		e = w
		goto l
	}
	O = *(*int32)(unsafe.Add(a, _consts[60]))
	if O != 0 {
		goto n
	}
	Fn2428(m, 19626780)
	a = m.M
n:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[62])) = Q
	R = *(*int32)(unsafe.Add(a, _consts[63]))
	if R != 0 {
		goto o
	}
	Fn2428(m, 19626800)
	a = m.M
o:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[65])) = T
	U = *(*int32)(unsafe.Add(a, _consts[66]))
	if U != 0 {
		goto p
	}
	Fn2428(m, 19626440)
	a = m.M
p:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[67]))
	if W == V {
		goto q
	}
	X = m.G0
	b = X - 96
	m.G0 = b
	x = 17038680
	*(*int32)(unsafe.Add(a, uint32(b+80))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 21474836482
	Fn2479(m, 17033509, b+64)
	a = m.M
	c = 0
r:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if Y != 0 {
		goto s
	}
	Fn2428(m, c+19626400)
	a = m.M
s:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	y = 16974481
	if c == 460 {
		goto t
	}
	z = 17038680
u:
	if c == 180 {
		goto v
	}
	A = z
w:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	Fn2479(m, 17033598, b+48)
	a = m.M
	B = c + 20
	if B != 760 {
		c = B
		goto r
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	Fn2479(m, 17035284, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	Fn2479(m, 17035266, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = 16895272
	Fn2479(m, 17033812, b)
	a = m.M
	m.G0 = b + 96
q:
	return
c:
	l = g
	goto d
f:
	h = 0
	E = m.G0
	p = 16
	d = E - p
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(h)
	F = Fn9178(m, 19551288, h, d, h)
	a = m.M
	m.G0 = d + p
	goto a
g:
	*(*int32)(unsafe.Add(a, _consts[27])) = o
	goto a
h:
	q = n
	goto i
j:
	j = i
	goto k
t:
	z = y
	goto u
v:
	A = y
	goto w
}
func Fn2531(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) {
	b := m.M
	var I, J, a, K, d, o, p, q, L, r, h, N, O, i, s, P int32
	var j, Q, t, R, u, S, v, w, T, x, k, U, V, y, z, A int32
	var W, B, l, X, C int32
	var D, c, f, e, n, g, E, F, G, H int64
	_, _, _, _, _, _, _ = K, N, Q, R, S, U, X
	I = 0
	J = m.G0
	a = J - 128
	m.G0 = a
	*(*uint8)(unsafe.Add(b, uint32(a)+96)) = uint8(I)
	K = base.B2i32(l1 == 0)
	if l1 == 0 {
		d = 17032561
	} else {
		d = 16974846
	}
	D = l0 >> 63
	c = l0 ^ D - D
	if l1 == 0 {
		f = 1000
	} else {
		f = 1024
	}
	if f <= c {
		*(*int32)(unsafe.Add(b, uint32(a)+72)) = d
		if l1 == 0 {
			t = 17038680
		} else {
			t = 16874214
		}
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = t
		if l1 == 0 {
			e = 1000000
		} else {
			e = 1048576
		}
		R = base.B2i32(uint64(c) < uint64(e))
		if uint64(c) < uint64(e) {
			u = 16966958
		} else {
			u = 16964981
		}
		if uint64(c) < uint64(e) {
			n = f
		} else {
			n = e
		}
		g = n * f
		S = base.B2i32(uint64(c) < uint64(g))
		if uint64(c) < uint64(g) {
			v = u
		} else {
			v = 16968537
		}
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = v
		w = a + 64
		T = m.G0
		x = 16
		k = T - x
		m.G0 = k
		*(*int32)(unsafe.Add(b, uint32(k)+12)) = w
		U = Fn2476(m, a+88, 8, 16832087, w)
		b = m.M
		m.G0 = k + x
		if uint64(c) < uint64(g) {
			E = n
		} else {
			E = g
		}
		V = base.I32_div_u_s(base.I32_wrap_i64(E), int32(10))
		F = base.I64_div_s(l0, base.I64_extend_i32_u(V))
		G = 10
		H = base.I64_div_s(F, G)
		*(*uint32)(unsafe.Add(b, uint32(a)+48)) = uint32(H)
		y = base.I32_wrap_i64(F - H*G)
		z = y >> 31
		*(*int32)(unsafe.Add(b, uint32(a)+52)) = y ^ z - z
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = a + 88
		A = a + 48
		W = m.G0
		B = 16
		l = W - B
		m.G0 = l
		*(*int32)(unsafe.Add(b, uint32(l)+12)) = A
		X = Fn2476(m, a+96, 32, 16823252, A)
		b = m.M
		m.G0 = l + B
	} else {
		if l0 == 1 {
			O = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
			if O == 66 {
			} else {
				*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
				*(*int64)(unsafe.Add(b, uint32(a)+16)) = 1
				i = 16
				s = a + i
				P = m.G0
				j = P - i
				m.G0 = j
				*(*int32)(unsafe.Add(b, uint32(j)+12)) = s
				Q = Fn2476(m, a+96, 32, 16823265, s)
				b = m.M
				m.G0 = j + i
			}
		} else {
			*(*int64)(unsafe.Add(b, uint32(a)+32)) = l0
			if l0 == 0 {
				o = 17038680
			} else {
				o = d
			}
			*(*int32)(unsafe.Add(b, uint32(a)+40)) = o
			p = 32
			q = a + p
			L = m.G0
			r = 16
			h = L - r
			m.G0 = h
			*(*int32)(unsafe.Add(b, uint32(h)+12)) = q
			N = Fn2476(m, a+96, p, 16823265, q)
			b = m.M
			m.G0 = h + r
		}
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 96
	if l3 != 0 {
		C = 16823293
	} else {
		C = 16835002
	}
	Fn2509(m, 993, l2, C, a)
	b = m.M
	m.G0 = a + 128
	return
}
func Fn2632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, x, y, i, j, b, k, z, A, l, g, n, o, p, q, B int32
	var C, r, D, E, e, F, h, s, t, c, u, v, w, d int32
	f = 0
	x = Fn2344(m, l1, 19674560, f)
	a = m.M
	switch x + 1 {
	case 0:
		d = f
		goto a
	default:
	case 2:
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		b = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	b = l1
c:
	k = Fn2344(m, b, 19674560, 0)
	a = m.M
	if k != 0 {
		l = k
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	A = Fn2344(m, b, z, 5)
	a = m.M
	l = A
f:
	switch l + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if r != 19674576 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = Fn547(m, D, b)
	a = m.M
	c = E
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		d = c
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		d = c
		goto a
	}
	w = c
j:
	Fn2323(m, b)
	a = m.M
	d = w
a:
	return d
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn547(m, y, l1)
	a = m.M
	if i != 0 {
		b = i
		goto c
	}
	d = f
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4467(m, C, 16906221)
	a = m.M
	return B
g:
	g = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		d = g
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o == 0 {
		w = g
		goto j
	}
	d = g
	goto a
i:
	e = Fn548(m, b, r)
	a = m.M
	if e == 0 {
		c = 0
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = Fn547(m, F, e)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		c = h
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		c = h
		goto b
	}
	Fn2323(m, e)
	a = m.M
	c = h
	goto b
}
func Fn2726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var at, B, f, au, d, av, C, D, e, aw, E, ax, F, i, G, H int32
	var I, J, j, K, k, L, ay, l, N, O, b, n, P, o, p, Q int32
	var R, S, q, T, az, U, r, s, t, aA, aB, V, aC, W, aD, X int32
	var aE, Y, g, Z, aa, ab, u, ac, ad, v, ae, af, ag, ah, w, ai int32
	var x, aj, ak, al, y, am, an, ao, h, z, ap, A, aq, aF, ar, as int32
	var c int32
	_ = ax
	at = m.G0
	B = 16
	f = at - B
	m.G0 = f
	au = m.G0
	d = au - B
	m.G0 = d
	av = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if av != 19646544 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if C != -1 {
		H = C
		goto e
	}
h:
	D = Fn2347(m, l1)
	a = m.M
	if D != -1 {
		H = D
		goto e
	}
	e = Fn4477(m)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e+4)))
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	if aw == E {
		goto i
	}
	Fn4456(m, e)
	a = m.M
	b = -1
a:
	m.G0 = d + 16
	if b <= -1 {
		goto j
	}
	c = 19619644
b:
	m.G0 = f + 16
	return c
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if n == 19634640 {
		goto f
	}
	P = 19634640
	o = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if o != 0 {
		goto k
	}
	p = n
l:
	if p != P {
		goto m
	}
	s = 1
g:
	if s != 0 {
		goto f
	}
	c = 0
	goto b
e:
	I = 0
	J = Fn2663(m, l0, l1, H, d+12)
	a = m.M
	if I <= J {
		goto n
	}
	b = -1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ax = Fn4454(m, E, 17017394, d)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		b = -1
		goto a
	}
	i = -1
	G = F + i
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		b = i
		goto a
	}
	Fn2323(m, e)
	a = m.M
	b = i
	goto a
n:
	if J == 0 {
		b = I
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = -1
	*(*int32)(unsafe.Add(a, uint32(j+4))) = K
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 19635428
	L = l0 + 12
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + K
	l = 1
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		b = l
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		b = l
		goto a
	}
	Fn2323(m, k)
	a = m.M
	b = l
	goto a
f:
	t = 0
	aA = *(*int32)(unsafe.Add(a, _consts[11]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	V = *(*int32)(unsafe.Add(a, uint32(aB+88)))
	if V == t {
		W = t
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aC
o:
	aD = Fn4470(m, W, aA)
	a = m.M
	if aD == 0 {
		c = t
		goto b
	}
	X = 0
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = aE + 88
	g = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	if g == X {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	ab = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ad = u + ac<<3
	if uint32(ad) < uint32(u) {
		w = ab
		goto p
	}
	v = u
	ae = 0
q:
	af = *(*int32)(unsafe.Add(a, uint32(v+4)))
	ag = (af^af<<16^89869747)*-650169129 ^ ae
	ah = v + 8
	if uint32(ah) <= uint32(ad) {
		v = ah
		ae = ag
		goto q
	}
	w = ag
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if (ai+ac)&1 != 0 {
		goto r
	}
	x = w ^ -444359339
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if (ai-aj)&1 != 0 {
		goto t
	}
	ak = x
u:
	al = 1927868237
	y = ak ^ (aj*al + al)
	am = (int32(uint32(y)>>25)^int32(uint32(y)>>11)^y)*69069 + 907133923
	if am == -1 {
		goto v
	}
	an = am
w:
	ao = Fn2663(m, l0, l1, an, f+12)
	a = m.M
	if ao < 0 {
		c = ab
		goto b
	}
	h = 19619644
	if ao == 0 {
		c = h
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = -1
	*(*int32)(unsafe.Add(a, uint32(z+4))) = ap
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 19635428
	aq = l0 + 12
	aF = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aF + ap
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		c = h
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = as
	if as != 0 {
		c = h
		goto b
	}
	Fn2323(m, A)
	a = m.M
	c = h
	goto b
d:
	s = r
	goto g
k:
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if S < 1 {
		r = R
		goto d
	}
	q = o + 16
	T = S
x:
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if az == P {
		goto y
	}
	U = T + -1
	if U == 0 {
		r = R
		goto d
	}
	q = q + 4
	T = U
	goto x
z:
	r = 0
	goto d
m:
	Q = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if Q != 0 {
		p = Q
		goto l
	}
	goto z
y:
	s = 1
	goto g
r:
	x = w
	goto s
t:
	ak = x ^ 1827548628
	goto u
v:
	an = 590923713
	goto w
}
func Fn2798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, c, J, K, q, d, L, N, O, P, Q, f, g, R, S, T int32
	var j, U, V, r, s, e, t, u, k, W, v, l, b, w, n, x int32
	var y, z, h, X, Y, o, A, B, C, D, E, F, p, G, Z, H int32
	var aa, i int32
	_, _ = J, O
	I = m.G0
	c = I - 16
	m.G0 = c
	if l0 != 0 {
		goto f
	}
	i = 19731580
a:
	m.G0 = c + 16
	return i
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	if -1 < l0 {
		goto g
	}
	J = 0
	K = m.G0
	q = 16
	d = K - q
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16937735
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	O = Fn4459(m, L, N, 16855515, d)
	a = m.M
	m.G0 = d + q
b:
	i = 0
	goto a
c:
	w = l0
	n = b + 16
	x = 0
h:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + 4
	z = 1
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	if x&z != 0 {
		o = z
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+85))))
	o = int32(uint32(Y&64) >> 6)
i:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
j:
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	B = w + -1
	if B != 0 {
		w = B
		n = n + 4
		x = o
		goto h
	}
	if o == 0 {
		i = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	p = b + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	G = b + -4
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | Z&3
	H = C + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	i = b
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	b = l
	goto c
g:
	if 20 < uint32(l0) {
		goto k
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	f = Q + l0<<3
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	if g == P {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))) = S + -1
	Fn2386(m, g)
	a = m.M
	l = g
	goto d
l:
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	v = Fn1228(m, W)
	a = m.M
	if v != 0 {
		b = v
		goto c
	}
	goto b
e:
	T = 19637168
	if -1 < l0 {
		goto m
	}
	Fn4503(m, 16938269, 2056)
	a = m.M
	k = 0
n:
	if k != 0 {
		l = k
		goto d
	}
	goto b
k:
	if 536870907 < uint32(l0) {
		goto l
	}
	goto e
m:
	j = 0
	U = *(*int32)(unsafe.Add(a, _consts[70]))
	V = *(*int32)(unsafe.Add(a, _consts[71]))
	r = 3
	s = *(*int32)(unsafe.Add(a, _consts[72]))
	e = Fn4589(m, (U+V*l0+r)&-4, (int32(uint32(s)>>14)&1+base.B2i32(s&24 != j))<<(uint(r)%32))
	a = m.M
	if e == j {
		u = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = T
	t = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741823 < t {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = t + 1
p:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l0
	u = e
o:
	k = u
	goto n
}
func Fn3030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, H, e, I, J, K, j, o, t, u, L, N, v, w, b, O int32
	var g, x, P, Q, y, p, R, k, h, S, c, l, T, q, z, U int32
	var V, W, A, B, r, C, X, Y, f, n, s, D, E, F, G, Z int32
	var d int32
	_, _, _, _ = U, V, X, Y
	i = 0
	H = m.G0
	e = H - 16
	m.G0 = e
	I = Fn2340(m, l0, 19702824, e+12)
	a = m.M
	if I < i {
		d = i
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = Fn2349(m, K, 19702824)
	a = m.M
	if j != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < t {
		d = i
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	if u != 0 {
		d = i
		goto a
	}
	Fn2323(m, o)
	a = m.M
	d = i
a:
	m.G0 = e + 16
	return d
c:
	Z = Fn3037(m, l0, l1)
	a = m.M
	d = Z
	goto a
f:
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[74])))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto d
	}
	Fn2323(m, j)
	a = m.M
d:
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j == N {
		goto g
	}
	O = 0
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, uint32(b+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x+85))))
	if P&8 == O {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x+28)))
	y = *(*int32)(unsafe.Add(a, uint32(b+Q)))
	if y != 0 {
		goto i
	}
h:
	p = 0
	R = Fn889(m, g, b, p, p, p)
	a = m.M
	n = R
j:
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		d = n
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = E
	if E != 0 {
		d = n
		goto a
	}
	Fn2323(m, s)
	a = m.M
	d = n
	goto a
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
	goto c
i:
	k = 0
	h = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, k, k, k)
	a = m.M
	S = m.G0
	c = S - 64
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if h != 0 {
		goto k
	}
	if l == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if T != 0 {
		f = 0
		goto b
	}
l:
	q = 0
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	if b == q {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	U = Fn4459(m, g, z, 16854222, c+16)
	a = m.M
	f = q
b:
	m.G0 = c + 64
	n = f
	goto j
k:
	if l == 0 {
		f = h
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if W == 0 {
		f = h
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
e:
	r = 0
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	if b == r {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	X = Fn4489(m, g, C, 16794399, c+48)
	a = m.M
	f = r
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	V = Fn4459(m, g, z, 16854176, c)
	a = m.M
	f = q
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	Y = Fn4489(m, g, C, 16794356, c+32)
	a = m.M
	f = r
	goto b
}
func Fn3036(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, ao, b, ap, c, aq, ar, E, F, as, at, s, k, G, H, I int32
	var J, t, K, au, L, av, N, u, v, O, P, aw, ax, l, n, ay int32
	var az, Q, d, R, S, T, U, V, w, W, aA, X, aB, x, y, Y int32
	var aC, Z, aa, aD, aE, h, aF, e, z, aG, aH, A, B, ab, ac, g int32
	var ad, aI, ae, af, ag, ah, o, aJ, C, D, ai, aK, aj, aL, p, f int32
	var q, ak, al, r, am, an, i int32
	j = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	ap = Fn2340(m, l0, 19700032, b+12)
	a = m.M
	if ap < j {
		i = j
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+87))))
	if ar&32 != 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	ax = 0
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	if n == ax {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37]))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[38]))) = az + -1
	Fn2386(m, n)
	a = m.M
	d = n
k:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3836)))
	U = T + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	w = d + -8
	*(*int32)(unsafe.Add(a, uint32(V))) = w
	W = d + -4
	aA = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V | aA&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = R
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = R
	X = S + 3824
	aB = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aB + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = w
	x = d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	y = x
g:
	if y != 0 {
		goto m
	}
	f = 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto d
	}
	Fn2323(m, q)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		i = f
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		i = f
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		i = f
		goto a
	}
	Fn2323(m, r)
	a = m.M
	i = f
a:
	m.G0 = b + 16
	return i
i:
	if c == 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&32 != 0 {
		goto o
	}
n:
	Fn4503(m, 16937485, 4552)
	a = m.M
	u = 0
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		y = u
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = P
	if P != 0 {
		goto q
	}
	Fn2323(m, v)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = aw
	goto g
o:
	s = 0
	k = Fn2003(m, c, s)
	a = m.M
	if k == s {
		N = s
		goto r
	}
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	H = *(*int32)(unsafe.Add(a, uint32(G+3836)))
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	t = k + -8
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	K = k + -4
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J | au&3
	L = G + 3824
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	N = k
r:
	u = N
	goto p
j:
	Q = Fn4588(m, 19611248)
	a = m.M
	if Q != 0 {
		d = Q
		goto k
	}
	Fn1928(m, 19614452)
	a = m.M
	x = 0
	goto l
m:
	Y = 0
	aC = Fn2340(m, l0, 19699560, b+8)
	a = m.M
	if aC < Y {
		f = Y
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z == 0 {
		goto s
	}
	aa = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = Fn3003(m, aD, Z)
	a = m.M
	if aE < aa {
		f = aa
		goto c
	}
s:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aF = m.G0
	e = aF - 16
	m.G0 = e
	if h == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if z == 19614240 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if aG&536870912 != 0 {
		goto e
	}
	aH = Fn2866(m, z, 19614240)
	a = m.M
	if aH != 0 {
		goto e
	}
t:
	Fn4503(m, 16937485, 3817)
	a = m.M
	p = 0
f:
	m.G0 = e + 16
	f = p
	goto c
e:
	A = 0
	B = h + 8
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	ac = Fn1692(m, ab)
	a = m.M
	if ac == A {
		p = A
		goto f
	}
	g = ac
	ad = ab
u:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if ad == aI {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto h
	}
	Fn2323(m, g)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	ah = Fn1692(m, ag)
	a = m.M
	if ah != 0 {
		g = ah
		ad = ag
		goto u
	}
	p = A
	goto f
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	aJ = Fn1938(m, h, e+12, e+8, o, o)
	a = m.M
	if aJ == o {
		goto w
	}
	C = 0
x:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ai + 1
y:
	aK = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(aK+C))) = D
	aj = 0
	aL = Fn1938(m, h, e+12, e+8, aj, aj)
	a = m.M
	if aL != 0 {
		C = C + 4
		goto x
	}
w:
	p = g
	goto f
}
func Fn3052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, u, v, w, k, x, y, z, A, c, B, e, f, g, l int32
	var n, o, C, p, h, i, q, r, j, D, s, E, F, G, H, d int32
	_, _ = z, H
	t = m.G0
	b = t - 32
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if u == 19637168 {
		goto d
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, w, 16900653)
	a = m.M
	d = v
b:
	m.G0 = b + 32
	return d
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if k != 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17038680
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[11]))
		z = Fn4454(m, y, 16914567, b+16)
		a = m.M
		d = x
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if -1 < B {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if f+-1 < 0 {
		h = c
		goto c
	}
	g = f<<2 + e + 12
	l = f
e:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(n+76)))
	if o == 1181 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if o == C {
		h = n
		goto c
	}
f:
	p = l + -1
	if 0 < p {
		g = g + -4
		l = p
		goto e
	}
	if c == 0 {
		goto a
	}
	h = c
c:
	i = h
g:
	q = *(*int32)(unsafe.Add(a, uint32(i+76)))
	if q == l2 {
		goto a
	}
	if q != 1181 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if r != 0 {
		i = r
		goto g
	}
a:
	j = 0
	D = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, A, j)
	a = m.M
	if D < j {
		goto i
	}
	s = 19619644
j:
	d = s
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16941682
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	H = Fn4454(m, G, 16796396, b)
	a = m.M
	d = F
	goto b
i:
	s = j
	goto j
}
func Fn3152(m *base.Module, l0 int32) {
	a := m.M
	var b, i, j, c, k, l, d, n, o, e, p, q, f, r, s, g int32
	var t, u, h, v, w int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[75])))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[75]))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[76])))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[76]))) = 0
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77])))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77]))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = o
			if o != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78]))) = 0
		p = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = q
			if q != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = 0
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
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[80])))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = u
			if u != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = w
			if w != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	return
}
func Fn3174(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, k, l, c, n, o, p, d, q, r, s, e, t, u int32
	var v, f, w, x, y, g, z, A, B, h, C, D int32
	i = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(i))) = 0
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			if k != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	l = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	p = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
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
	s = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = u
			if u != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	v = l0 + 24
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	y = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		z = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = A
			if A != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	B = l0 + 32
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(B))) = 0
		C = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = D
			if D != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	Fn2068(m, l0)
	a = m.M
	return 0
}
func Fn3224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, f, ai, k, I, aj, ak, al, am, an, l, B, ao, n, J, ap int32
	var aq, ar, as, at, au, K, d, av, aw, o, C, ax, ay, L, az, c int32
	var aA, p, N, O, q, aB, aC, aD, b, P, aE, aF, i, aG, aH, Q int32
	var aI, aJ, g, D, aK, aL, E, R, aM, S, aN, aO, T, aP, r, U int32
	var V, s, aQ, aR, F, W, aS, aT, aU, X, aV, t, Y, Z, u, aW int32
	var aX, j, aY, aZ, aa, a0, a1, h, G, a2, a3, H, ab, a4, v, ac int32
	var ad, w, a5, a6, ae, a7, x, a8, a9, y, af, ag, z, ba, bb, e int32
	var A int64
	_ = an
	ah = m.G0
	f = ah - 16
	m.G0 = f
	if l2 == 0 {
		goto j
	}
	ai = m.G0
	k = ai - 16
	m.G0 = k
	I = 1
	if l2 == 0 {
		l = I
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aj == 19611248 {
		goto v
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	l = 0
b:
	m.G0 = k + 16
	if l != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = f + 16
	return e
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	B = 0
	ao = m.G0
	n = ao - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	J = 4
	ap = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if aq&J != 0 {
		goto w
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, as, 16900702)
	a = m.M
	K = ar
x:
	m.G0 = n + 16
	if K == 0 {
		e = B
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if av != 4 {
		goto y
	}
	aw = 0
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82])))
	if C == aw {
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82]))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83]))) = ay + -1
	c = C
A:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	aA = Fn3247(m, c, 5, 127)
	a = m.M
	if -1 < aA {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		goto c
	}
	Fn2323(m, p)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[83])))
	if aB != 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[83]))) = 1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[82]))) = c
	b = 0
d:
	if b == 0 {
		e = B
		goto a
	}
	P = 4
	aE = *(*int32)(unsafe.Add(a, uint32(d+P)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+87))))
	if aF&P == 0 {
		goto D
	}
	i = 40
	aG = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(aG) < uint32(i) {
		goto E
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < aH-Q {
		g = Q
		goto k
	}
E:
	aI = Fn3247(m, b, 1, i)
	a = m.M
	if 0 <= aI {
		goto F
	}
	R = -1
G:
	if R < 0 {
		goto H
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aM < 1 {
		goto e
	}
	S = 0
	aN = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aO = Fn3136(m, b, aN)
	a = m.M
	if aO < S {
		goto l
	}
	T = d + 8
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	if aP < 2 {
		goto e
	}
	F = d + 20
	W = 1
I:
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	aT = Fn3257(m, b, 17032464, 2)
	a = m.M
	if aT <= -1 {
		goto m
	}
	aU = Fn3136(m, b, aS)
	a = m.M
	if aU <= -1 {
		goto l
	}
	X = W + 1
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	if aV <= X {
		goto e
	}
	F = F + 4
	W = X
	goto I
v:
	ak = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ak == 0 {
		l = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 16942334
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	an = Fn4454(m, am, 16804505, k)
	a = m.M
	l = al
	goto b
w:
	at = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	au = Fn4600(m, l1, l1+16, at, 16942332, n+12, 0)
	a = m.M
	K = au
	goto x
m:
	if b == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ag
	if ag != 0 {
		goto f
	}
	Fn2323(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	ba = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[83])))
	if ba != 0 {
		goto J
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[83]))) = 1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[82]))) = b
K:
	e = 0
	goto a
o:
	a7 = Fn3264(m, b)
	a = m.M
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[83])))
	if a8 != 0 {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[83]))) = 1
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[82]))) = b
M:
	e = a7
	goto a
y:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
N:
	e = d
	goto a
z:
	L = Fn2579(m, 36)
	a = m.M
	if L != 0 {
		c = L
		goto A
	}
	az = Fn4493(m)
	a = m.M
	b = az
	goto d
B:
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(aD)
	b = c
	goto d
C:
	Fn2582(m, c)
	a = m.M
	b = 0
	goto d
D:
	a4 = Fn3136(m, b, d)
	a = m.M
	if -1 < a4 {
		goto o
	}
	if b == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	if ad != 0 {
		goto g
	}
	Fn2323(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[83])))
	if a5 != 0 {
		goto O
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[83]))) = 1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[82]))) = b
P:
	e = B
	goto a
e:
	j = 41
	aY = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(aY) < uint32(j) {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < aZ-aa {
		h = aa
		goto q
	}
Q:
	a0 = Fn3247(m, b, 1, j)
	a = m.M
	if 0 <= a0 {
		goto R
	}
	ab = -1
S:
	if ab <= -1 {
		goto m
	}
	goto o
l:
	if b == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		goto h
	}
	Fn2323(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[83])))
	if aW != 0 {
		goto T
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[83]))) = 1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[82]))) = b
U:
	e = S
	goto a
H:
	if b == 0 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto i
	}
	Fn2323(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[83])))
	if aQ != 0 {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[83]))) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[82]))) = b
W:
	e = 0
	goto a
k:
	D = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch aK + -1 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(D+g<<2))) = i
	E = g
t:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = E + 1
	R = 0
	goto G
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(b+20)))
	g = aJ
	goto k
Y:
	*(*uint16)(unsafe.Add(a, uint32(D+g<<1))) = uint16(i)
	E = g
	goto t
X:
	*(*uint8)(unsafe.Add(a, uint32(D+g))) = uint8(i)
	aL = *(*int32)(unsafe.Add(a, uint32(b+20)))
	E = aL
	goto t
s:
	goto W
V:
	Fn2582(m, b)
	a = m.M
	goto s
r:
	goto U
T:
	Fn2582(m, b)
	a = m.M
	goto r
q:
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch a2 + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(G+h<<2))) = j
	H = h
u:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = H + 1
	ab = 0
	goto S
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	h = a1
	goto q
aa:
	*(*uint16)(unsafe.Add(a, uint32(G+h<<1))) = uint16(j)
	H = h
	goto u
Z:
	*(*uint8)(unsafe.Add(a, uint32(G+h))) = uint8(j)
	a3 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	H = a3
	goto u
p:
	goto P
O:
	Fn2582(m, b)
	a = m.M
	goto p
L:
	Fn2582(m, b)
	a = m.M
	goto M
n:
	goto K
J:
	Fn2582(m, b)
	a = m.M
	goto n
}
func Fn3233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, p, B, S, g, h, C, i, c, q, D, T, E, U, d, V int32
	var F, G, H, j, r, k, s, I, W, J, X, e, Y, K, L, N int32
	var l, t, n, u, O, Z, P, aa, f, ab, Q, R, v, o, w, ac int32
	var ad, ae, x, y, z, A int32
	_ = ae
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if p&32 == 0 {
		goto h
	}
	if p&64 != 0 {
		goto i
	}
	B = 28
j:
	g = l0 + B
k:
	if b < l2 {
		goto l
	}
	y = 0
	z = b
	A = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	*(*int32)(unsafe.Add(a, uint32(l3))) = y
	return A
h:
	S = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	g = S
	goto k
i:
	B = 20
	goto j
l:
	h = l2 - b
	switch int32(uint32(p)>>2)&7 + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	N = 0
	l = N
	t = g + b<<2
	n = N
o:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	O = -1
	if 1114111 < uint32(u) {
		f = O
		goto e
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(u)>>6)&67108862)+uint32(_consts[84]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<8|u&127<<1)+uint32(_consts[85]))))
	if uint32((P+-16)&65535) < 65526 {
		f = O
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(P<<4)+uint32(_consts[86]))))
	f = aa
e:
	if f < 0 {
		v = l
		o = n
		goto a
	}
	ab = base.I32_div_u_s(f^2147483647, int32(10))
	if ab < l {
		w = n
		goto b
	}
	Q = f + l*10
	R = n + 1
	if h == R {
		x = Q
		goto c
	}
	l = Q
	t = t + 4
	n = R
	goto o
c:
	y = x
	z = l2
	A = h
	goto d
b:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = Fn4454(m, ad, 16877573, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + w
	return -1
a:
	y = v
	z = b + o
	A = o
	goto d
n:
	H = 0
	j = H
	r = g + b<<1
	k = H
p:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	I = -1
	if 1114111 < uint32(s) {
		e = I
		goto f
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(s)>>6)&67108862)+uint32(_consts[84]))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(W<<8|s&127<<1)+uint32(_consts[85]))))
	if uint32((J+-16)&65535) < 65526 {
		e = I
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(J<<4)+uint32(_consts[86]))))
	e = X
f:
	if e < 0 {
		v = j
		o = k
		goto a
	}
	Y = base.I32_div_u_s(e^2147483647, int32(10))
	if Y < j {
		w = k
		goto b
	}
	K = e + j*10
	L = k + 1
	if h != L {
		j = K
		r = r + 2
		k = L
		goto p
	}
	x = K
	goto c
m:
	C = 0
	i = C
	c = C
q:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g+b+c))))
	D = -1
	if 1114111 < uint32(q) {
		d = D
		goto g
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>6)&67108862)+uint32(_consts[84]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(T<<8|q&127<<1)+uint32(_consts[85]))))
	if uint32((E+-16)&65535) < 65526 {
		d = D
		goto g
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(E<<4)+uint32(_consts[86]))))
	d = U
g:
	if d < 0 {
		v = i
		o = c
		goto a
	}
	V = base.I32_div_u_s(d^2147483647, int32(10))
	if V < i {
		w = c
		goto b
	}
	F = d + i*10
	G = c + 1
	if h != G {
		i = F
		c = G
		goto q
	}
	x = F
	goto c
}
func Fn3327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var V, eH, t, bz, bA, bB, bC, bD, aC, eI, eJ, bE, eK, eL, eM, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, eN, bP, bQ, eO, eP, bR, bS int32
	var bT, eQ, bU, eR, eS, bV, bW, eT, bX, eU, bY, aD, bZ, b, b0, b1 int32
	var b2, b3, b4, b5, W, aE, b6, eV, b7, b8, b9, ca, cb, aF, cc, aG int32
	var eW, aH, aI, l, aJ, u, X, Y, cd, eX, aK, eY, ce, cf, C, Z int32
	var eZ, e0, e1, e2, aL, cg, an, ao, aM, aN, aO, ch, ci, aP, ap, cj int32
	var aQ, ck, aq, aR, cl, cm, ar, cn, d, aa, e3, e4, e5, e6, co, aS int32
	var aT, cp, cq, aU, e7, e8, e9, fa, as, aV, at, aW, ab, ac, au, cr int32
	var aX, av, cs, aY, ct, aw, aZ, cu, cv, f, e, cw, fb, fc, cx, cy int32
	var fd, ad, ax, fe, v, cz, ff, w, a0, ae, ay, cA, fg, fh, fi, af int32
	var fj, fk, cB, cC, cD, cE, cF, cG, fl, fm, cH, p, cI, fn, az, cJ int32
	var a1, cK, a2, cL, cM, a3, cN, a4, cO, x, fo, cP, q, r, c, n int32
	var y, cQ, fp, cR, cS, g, o, D, z, cT, fq, cU, cV, fr, cW, fs int32
	var cX, cY, ft, a5, cZ, ag, c0, c1, E, F, fu, c2, fv, c3, fw, fx int32
	var c4, a6, a7, G, c5, c6, a8, a9, c7, fy, c8, c9, da, db, dc, h int32
	var i, fz, dd, fA, de, fB, df, fC, dg, fD, fE, fF, fG, dh, di, fH int32
	var dj, dk, fI, ba, dl, ah, dm, dn, H, I, fJ, do, fK, fL, fM, dp int32
	var bb, bc, J, dq, dr, bd, be, ds, fN, dt, du, dv, dw, dx, j, k int32
	var fO, dy, fP, dz, fQ, fR, fS, fT, fU, fV, dA, dB, fW, dC, dD, fX int32
	var dE, dF, dG, ai, dH, dI, K, L, fY, dJ, fZ, dK, f0, f1, dL, bf int32
	var dM, bg, bh, bi, f2, dN, dO, f3, dP, dQ, f4, dR, dS, dT, aj, dU int32
	var dV, N, O, f5, dW, f6, dX, f7, f8, dY, bj, dZ, bk, bl, bm, f9 int32
	var d0, d1, ga, d2, d3, gb, d4, d5, d6, ak, d7, d8, P, Q, gc, d9 int32
	var gd, ge, gf, ea, bn, eb, bo, bp, bq, gg, ec, ed, gh, ee, ef, gi int32
	var eg, eh, ei, al, ej, ek, R, S, gj, el, gk, em, gl, gm, en, br int32
	var eo, bs, bt, bu, gn, ep, eq, gp, T, A, aA, er, gq, gr, gs, am int32
	var gt, gu, es, et, eu, ev, ew, ex, gv, gw, ey, s, ez, gx, aB, eA int32
	var bv, eB, bw, eC, eD, bx, eE, by, eF, B, eG, gy, U int32
	_, _ = fe, fr
	V = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	eH = base.B2i32(l3 < V)
	if base.B2i32(l3 != -1)&eH != 0 {
		goto n
	}
	if V < l2 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if t != 0 {
		goto C
	}
	aD = 0
o:
	return aD
n:
	if l3 < V {
		goto D
	}
	bZ = V
E:
	if l3 == -1 {
		goto F
	}
	b = bZ
G:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if b0&64 != 0 {
		b5 = 127
		goto H
	}
	b1 = 2
	b2 = int32(uint32(b0)>>(uint(b1)%32)) & 7
	if b2 == b1 {
		goto I
	}
	b3 = 1114111
J:
	if b2 == 1 {
		goto K
	}
	b4 = b3
L:
	b5 = b4
H:
	if l2 < b {
		goto M
	}
	W = l2
N:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(aE) < uint32(b5) {
		goto O
	}
	cw = aE
P:
	if W == 0 {
		goto i
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fc = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if fb-fc < W {
		cx = cw
		goto p
	}
i:
	ad = l2 - b
	ax = 0
	fe = base.B2i32(ax < ad)
	if ax < ad {
		goto Q
	}
	v = ax
R:
	cz = l4 & 1
	if cz != 0 {
		goto S
	}
	if ax < ad {
		goto T
	}
S:
	ff = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	q = ff
U:
	r = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == r {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	y = n & 32
	if y == 0 {
		goto V
	}
	if n&64 != 0 {
		goto W
	}
	cQ = 28
X:
	cR = l1 + cQ
Y:
	cS = 7
	g = int32(uint32(n)>>2) & cS
	o = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = int32(uint32(o)>>2) & cS
	z = o & 32
	if z == 0 {
		goto Z
	}
	if o&64 != 0 {
		goto aa
	}
	cT = 28
ab:
	cU = c + cT
ac:
	if g != D {
		goto ad
	}
	cV = g * b
	if cV == 0 {
		goto q
	}
	base.MemoryCopy(m, cU+g*q, cR+g*r, cV)
q:
	eq = l0 + 20
	gp = *(*int32)(unsafe.Add(a, uint32(eq)))
	T = gp + b
	*(*int32)(unsafe.Add(a, uint32(eq))) = T
	if cz == 0 {
		U = r
		goto g
	}
	if ad < 1 {
		U = r
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = 32
	er = *(*int32)(unsafe.Add(a, uint32(A+4)))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(er+87))))
	if gq&16 != 0 {
		goto ae
	}
	Fn4503(m, 16937790, 10231)
	a = m.M
	B = -1
d:
	if B == -1 {
		U = -1
		goto g
	}
	eG = l0 + 20
	gy = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = gy + v
	U = 0
g:
	return U
C:
	bz = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if bz&64 != 0 {
		aC = 127
		goto af
	}
	bA = 2
	bB = int32(uint32(bz)>>(uint(bA)%32)) & 7
	if bB == bA {
		goto ag
	}
	bC = 1114111
ah:
	if bB == 1 {
		goto ai
	}
	bD = bC
aj:
	aC = bD
af:
	eI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(eI) < uint32(aC) {
		goto ak
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if t <= eJ-bE {
		bV = bE
		goto r
	}
ak:
	eK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eK != 0 {
		goto s
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if eL != 0 {
		goto s
	}
	eM = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+33))) = uint8(eM)
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bF {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bF + 1
al:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	bG = l1 + 16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH&64 != 0 {
		bM = 127
		goto am
	}
	bI = 2
	bJ = int32(uint32(bH)>>(uint(bI)%32)) & 7
	if bJ == bI {
		goto an
	}
	bK = 1114111
ao:
	if bJ == 1 {
		goto ap
	}
	bL = bK
aq:
	bM = bL
am:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bN&32 == 0 {
		goto ar
	}
	if bN&64 != 0 {
		goto as
	}
	bO = 28
at:
	bP = l1 + bO
au:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = bP
	bQ = 0
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if eO != 0 {
		bR = bQ
		bS = bQ
		goto av
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	bR = int32(uint32(eP)>>2) & 7
	bS = t
av:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = bS
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bR
	bT = l0 + 20
	eQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = eQ + t
	aD = 0
	goto o
ag:
	bC = 65535
	goto ah
ai:
	bD = 255
	goto aj
t:
	aD = bY
	goto o
r:
	bW = 0
	eT = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3299(m, eT, bV, l1, bW, t)
	a = m.M
	bX = l0 + 20
	eU = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = eU + t
	bY = bW
	goto t
s:
	bU = -1
	eR = Fn3247(m, l0, t, aC)
	a = m.M
	if eR == bU {
		bY = bU
		goto t
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bV = eS
	goto r
an:
	bK = 65535
	goto ao
ap:
	bL = 255
	goto aq
ar:
	eN = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bP = eN
	goto au
as:
	bO = 20
	goto at
D:
	bZ = l3
	goto E
F:
	b = V
	goto G
I:
	b3 = 65535
	goto J
K:
	b4 = 255
	goto L
M:
	W = b
	goto N
p:
	cy = -1
	fd = Fn3247(m, l0, W, cx)
	a = m.M
	if fd == cy {
		U = cy
		goto g
	}
	goto i
aw:
	if W == 0 {
		goto i
	}
	cx = e
	goto p
O:
	b6 = 0
	eV = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if b != eV {
		goto ax
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if b7&64 == 0 {
		goto ay
	}
	e = 127
c:
	if uint32(aE) < uint32(e) {
		goto aw
	}
	cw = e
	goto P
ax:
	if b6 != b {
		goto az
	}
	e = 127
	goto c
ay:
	b8 = 2
	b9 = int32(uint32(b7)>>(uint(b8)%32)) & 7
	if b9 == b8 {
		goto aA
	}
	ca = 1114111
aB:
	if b9 == 1 {
		goto aC
	}
	cb = ca
aD:
	e = cb
	goto c
aA:
	ca = 65535
	goto aB
aC:
	cb = 255
	goto aD
az:
	aF = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aF&64 != 0 {
		e = 127
		goto c
	}
	cc = l1 + 28
	aG = int32(uint32(aF)>>2) & 7
	if aF&32 != 0 {
		aH = cc
		goto aE
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cc)))
	aH = eW
aE:
	aI = aG * b6
	l = aH + aI
	aJ = aG * b
	u = aH + aJ
	switch aG + -1 {
	default:
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
		goto aH
	}
	X = l
aI:
	if uint32(X) < uint32(u) {
		goto aJ
	}
	e = 127
	goto c
b:
	e = f
	goto c
aF:
	ar = l + (aJ-aI)&-8
	if uint32(l) < uint32(ar) {
		goto aK
	}
	ab = 127
	ac = l
	au = -128
j:
	if uint32(u) <= uint32(ac) {
		f = ab
		goto b
	}
	cr = ab
	aX = ac
	av = au
aL:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if av&cs == 0 {
		aZ = cr
		cu = av
		goto u
	}
	aY = av
aM:
	if aY != -128 {
		goto aN
	}
	ct = 255
	aw = -256
aO:
	if aw&cs == 0 {
		aZ = ct
		cu = aw
		goto u
	}
	aY = aw
	goto aM
aH:
	ce = l + (aJ-aI)&-16
	if uint32(l) < uint32(ce) {
		goto aP
	}
	aN = 127
	aO = l
	ch = -128
aQ:
	if uint32(u) <= uint32(aO) {
		f = aN
		goto b
	}
	ci = aN
	aP = aO
	ap = ch
aR:
	cj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if cj&ap == 0 {
		aR = ci
		cl = ap
		goto v
	}
	aQ = ap
aS:
	if aQ != -128 {
		goto aT
	}
	ck = 255
	aq = -256
aU:
	if aq&cj == 0 {
		aR = ck
		cl = aq
		goto v
	}
	aQ = aq
	goto aS
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	if X&3 == 0 {
		goto aV
	}
	aK = X
aW:
	eY = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	if -1 < eY {
		X = aK + 1
		goto aI
	}
	f = 255
	goto b
aV:
	Y = X
aX:
	cd = Y + 4
	if uint32(u) < uint32(cd) {
		goto aY
	}
	eX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if eX&-2139062144 == 0 {
		Y = cd
		goto aX
	}
	e = 255
	goto c
aY:
	if Y != u {
		aK = Y
		goto aW
	}
	e = 127
	goto c
aP:
	cf = 127
	C = l
	Z = -128
aZ:
	eZ = *(*int32)(unsafe.Add(a, uint32(C+4)))
	e0 = *(*int32)(unsafe.Add(a, uint32(C)))
	e1 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	e2 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	aL = eZ | e0 | e1 | e2
	if aL&Z == 0 {
		an = cf
		ao = Z
		goto w
	}
	cg = 1114111
	if Z == -128 {
		goto a0
	}
	if Z == -65536 {
		f = cg
		goto b
	}
a1:
	if 65536 <= uint32(aL) {
		f = cg
		goto b
	}
	an = 65535
	ao = -65536
w:
	aM = C + 16
	if uint32(aM) < uint32(ce) {
		cf = an
		C = aM
		Z = ao
		goto aZ
	}
	aN = an
	aO = aM
	ch = ao
	goto aQ
a0:
	if 256 <= uint32(aL) {
		goto a1
	}
	an = 255
	ao = -256
	goto w
v:
	cm = aP + 4
	if uint32(u) <= uint32(cm) {
		f = aR
		goto b
	}
	ci = aR
	aP = cm
	ap = cl
	goto aR
a2:
	f = 1114111
	goto b
aT:
	if aQ == -65536 {
		goto a2
	}
	ck = 65535
	aq = -65536
	goto aU
aK:
	cn = 127
	d = l
	aa = -128
a3:
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(d+4))))
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(d+6))))
	co = e3 | e4 | e5 | e6
	if co&aa&65535 == 0 {
		as = cn
		aV = d
		at = aa
		goto k
	}
	if aa == -128 {
		goto a4
	}
	if aa != -256 {
		goto a5
	}
	e = 65535
	goto c
a6:
	ab = as
	ac = aW
	au = at
	goto j
k:
	aW = aV + 8
	if uint32(aW) < uint32(ar) {
		cn = as
		d = aW
		aa = at
		goto a3
	}
	goto a6
a7:
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(d+10))))
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(d+8))))
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(d+12))))
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(d+14))))
	if 256 <= uint32(e7|e8|e9|fa) {
		f = aS
		goto b
	}
	as = 255
	aV = aT
	at = -256
	goto k
a5:
	cp = 65535
	cq = -65536
	aU = d + 8
	if uint32(ar) <= uint32(aU) {
		ab = cp
		ac = aU
		au = cq
		goto j
	}
	as = cp
	aV = aU
	at = cq
	goto k
a4:
	aS = 65535
	if 256 <= uint32(co&aS) {
		f = aS
		goto b
	}
	aT = d + 8
	if uint32(aT) < uint32(ar) {
		goto a7
	}
	ab = 255
	ac = aT
	au = -256
	goto j
a8:
	f = aZ
	goto b
u:
	cv = aX + 2
	if uint32(cv) < uint32(u) {
		cr = aZ
		aX = cv
		av = cu
		goto aL
	}
	goto a8
a9:
	e = 65535
	goto c
aN:
	if aY == -256 {
		goto a9
	}
	ct = 65535
	aw = -65536
	goto aO
Q:
	v = ad
	goto R
T:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = l0 + 20
	ae = *(*int32)(unsafe.Add(a, uint32(a0)))
	ay = 32
	cA = *(*int32)(unsafe.Add(a, uint32(w+4)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(cA+87))))
	if fg&16 != 0 {
		goto ba
	}
	Fn4503(m, 16937790, 10231)
	a = m.M
	x = -1
e:
	if x == -1 {
		U = -1
		goto g
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a0)))
	cP = fo + v
	*(*int32)(unsafe.Add(a, uint32(a0))) = cP
	q = cP
	goto U
ba:
	if cA != 19646544 {
		goto l
	}
	fh = *(*int32)(unsafe.Add(a, uint32(w)))
	if fh != 1 {
		goto l
	}
	fi = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if fi != -1 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if af&3 == 0 {
		goto bb
	}
l:
	fj = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, fj, 16927319)
	a = m.M
	x = -1
	goto e
bb:
	if !(-1 < ae) {
		fk = *(*int32)(unsafe.Add(a, _consts[25]))
		Fn4467(m, fk, 16906276)
		a = m.M
		x = -1
		goto e
	}
	cB = af & 64
	if cB != 0 {
		cG = 127
		goto bc
	}
	cC = 2
	cD = int32(uint32(af)>>(uint(cC)%32)) & 7
	if cD == cC {
		goto bd
	}
	cE = 1114111
be:
	if cD == 1 {
		goto bf
	}
	cF = cE
bg:
	cG = cF
bc:
	if uint32(ay) <= uint32(cG) {
		goto bh
	}
	fl = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, fl, 16842603)
	a = m.M
	x = -1
	goto e
bd:
	cE = 65535
	goto be
bf:
	cF = 255
	goto bg
bh:
	fm = *(*int32)(unsafe.Add(a, uint32(w+8)))
	cH = fm - ae
	if cH < v {
		goto bi
	}
	p = v
bj:
	if !(1 <= p) {
		x = 0
		goto e
	}
	if af&32 == 0 {
		goto bk
	}
	if cB != 0 {
		goto bl
	}
	cI = 28
bm:
	az = w + cI
bn:
	switch int32(uint32(af)>>2)&7 + -1 {
	default:
	case 1:
		goto bo
	case 2:
		goto bp
	case 3:
		goto bq
	}
	if p == 0 {
		goto h
	}
	base.MemoryFill(m, az+ae, ay, p)
	x = p
	goto e
bi:
	p = cH
	goto bj
bk:
	fn = *(*int32)(unsafe.Add(a, uint32(w+28)))
	az = fn
	goto bn
bl:
	cI = 20
	goto bm
bp:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	x = p
	goto e
bq:
	cM = 2
	a3 = az + ae<<(uint(cM)%32)
	cN = a3 + p<<(uint(cM)%32)
	if uint32(cN) <= uint32(a3) {
		goto h
	}
	a4 = a3
br:
	*(*int32)(unsafe.Add(a, uint32(a4))) = ay
	cO = a4 + 4
	if uint32(cO) < uint32(cN) {
		a4 = cO
		goto br
	}
	goto h
bo:
	cJ = 1
	a1 = az + ae<<(uint(cJ)%32)
	cK = a1 + p<<(uint(cJ)%32)
	if uint32(cK) <= uint32(a1) {
		goto h
	}
	a2 = a1
bs:
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(ay)
	cL = a2 + 2
	if uint32(cL) < uint32(cK) {
		a2 = cL
		goto bs
	}
	goto h
a:
	goto q
V:
	fp = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	cR = fp
	goto Y
W:
	cQ = 20
	goto X
Z:
	fq = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cU = fq
	goto ac
aa:
	cT = 20
	goto ab
ad:
	fr = base.B2i32(g != 1)
	if g != 1 {
		goto x
	}
	if D != 2 {
		goto x
	}
	if z == 0 {
		goto bt
	}
	if o&64 != 0 {
		goto bu
	}
	cW = 28
bv:
	cX = c + cW
bw:
	if y == 0 {
		goto bx
	}
	if n&64 != 0 {
		goto by
	}
	cY = 28
bz:
	a5 = l1 + cY
bA:
	cZ = cX + q<<1
	ag = a5 + r
	c0 = ag + b
	c1 = ag + b&-4
	if uint32(c1) <= uint32(ag) {
		a7 = cZ
		G = ag
		goto bB
	}
	E = cZ
	F = ag
bC:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(fu)
	c2 = 2
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(F+1))))
	*(*uint16)(unsafe.Add(a, uint32(E+c2))) = uint16(fv)
	c3 = 4
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(F+c2))))
	*(*uint16)(unsafe.Add(a, uint32(E+c3))) = uint16(fw)
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(F+3))))
	*(*uint16)(unsafe.Add(a, uint32(E+6))) = uint16(fx)
	c4 = E + 8
	a6 = F + c3
	if uint32(a6) < uint32(c1) {
		E = c4
		F = a6
		goto bC
	}
	a7 = c4
	G = a6
bB:
	if uint32(c0) <= uint32(G) {
		goto a
	}
	c5 = b + r + a5
	c6 = (c5 - G) & 7
	if c6 != 0 {
		goto bD
	}
	db = G
	dc = a7
bE:
	if 4294967288 < uint32(G-c5) {
		goto a
	}
	h = db
	i = dc
bF:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(fz)
	dd = 2
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	*(*uint16)(unsafe.Add(a, uint32(i+dd))) = uint16(fA)
	de = 4
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(h+dd))))
	*(*uint16)(unsafe.Add(a, uint32(i+de))) = uint16(fB)
	df = 6
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	*(*uint16)(unsafe.Add(a, uint32(i+df))) = uint16(fC)
	dg = 8
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(h+de))))
	*(*uint16)(unsafe.Add(a, uint32(i+dg))) = uint16(fD)
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	*(*uint16)(unsafe.Add(a, uint32(i+10))) = uint16(fE)
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(h+df))))
	*(*uint16)(unsafe.Add(a, uint32(i+12))) = uint16(fF)
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	*(*uint16)(unsafe.Add(a, uint32(i+14))) = uint16(fG)
	dh = h + dg
	if uint32(dh) < uint32(c0) {
		h = dh
		i = i + 16
		goto bF
	}
	goto a
x:
	if g != 1 {
		goto y
	}
	if D != 4 {
		goto y
	}
	if z == 0 {
		goto bG
	}
	if o&64 != 0 {
		goto bH
	}
	di = 28
bI:
	dj = c + di
bJ:
	if y == 0 {
		goto bK
	}
	if n&64 != 0 {
		goto bL
	}
	dk = 28
bM:
	ba = l1 + dk
bN:
	dl = dj + q<<2
	ah = ba + r
	dm = ah + b
	dn = ah + b&-4
	if uint32(dn) <= uint32(ah) {
		bc = dl
		J = ah
		goto bO
	}
	H = dl
	I = ah
bP:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*int32)(unsafe.Add(a, uint32(H))) = fJ
	do = 4
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(I+1))))
	*(*int32)(unsafe.Add(a, uint32(H+do))) = fK
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(I+2))))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = fL
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(I+3))))
	*(*int32)(unsafe.Add(a, uint32(H+12))) = fM
	dp = H + 16
	bb = I + do
	if uint32(bb) < uint32(dn) {
		H = dp
		I = bb
		goto bP
	}
	bc = dp
	J = bb
bO:
	if uint32(dm) <= uint32(J) {
		goto a
	}
	dq = b + r + ba
	dr = (dq - J) & 7
	if dr != 0 {
		goto bQ
	}
	dw = J
	dx = bc
bR:
	if 4294967288 < uint32(J-dq) {
		goto a
	}
	j = dw
	k = dx
bS:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(k))) = fO
	dy = 4
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	*(*int32)(unsafe.Add(a, uint32(k+dy))) = fP
	dz = 8
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	*(*int32)(unsafe.Add(a, uint32(k+dz))) = fQ
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	*(*int32)(unsafe.Add(a, uint32(k+12))) = fR
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(j+dy))))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = fS
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	*(*int32)(unsafe.Add(a, uint32(k+20))) = fT
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	*(*int32)(unsafe.Add(a, uint32(k+24))) = fU
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	*(*int32)(unsafe.Add(a, uint32(k+28))) = fV
	dA = j + dz
	if uint32(dA) < uint32(dm) {
		j = dA
		k = k + 32
		goto bS
	}
	goto a
bt:
	fs = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cX = fs
	goto bw
bu:
	cW = 20
	goto bv
bx:
	ft = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	a5 = ft
	goto bA
by:
	cY = 20
	goto bz
bD:
	a8 = G
	a9 = a7
	c7 = c6
bT:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(fy)
	c8 = a9 + 2
	c9 = a8 + 1
	da = c7 + -1
	if da != 0 {
		a8 = c9
		a9 = c8
		c7 = da
		goto bT
	}
	db = c9
	dc = c8
	goto bE
y:
	if g != 2 {
		goto z
	}
	if D != 4 {
		goto z
	}
	if z == 0 {
		goto bU
	}
	if o&64 != 0 {
		goto bV
	}
	dB = 28
bW:
	dC = c + dB
bX:
	if y == 0 {
		goto bY
	}
	if n&64 != 0 {
		goto bZ
	}
	dD = 28
b0:
	dE = l1 + dD
b1:
	dF = dC + q<<2
	dG = 1
	ai = dE + 0
	dH = ai + b<<(uint(dG)%32)
	dI = ai + b&2147483644<<(uint(dG)%32)
	if uint32(dI) <= uint32(ai) {
		dM = dF
		bg = ai
		goto b2
	}
	K = dF
	L = ai
b3:
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	*(*int32)(unsafe.Add(a, uint32(K))) = fY
	dJ = 4
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(L+2))))
	*(*int32)(unsafe.Add(a, uint32(K+dJ))) = fZ
	dK = 8
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(L+dJ))))
	*(*int32)(unsafe.Add(a, uint32(K+dK))) = f0
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(L+6))))
	*(*int32)(unsafe.Add(a, uint32(K+12))) = f1
	dL = K + 16
	bf = L + dK
	if uint32(bf) < uint32(dI) {
		K = dL
		L = bf
		goto b3
	}
	dM = dL
	bg = bf
b2:
	if uint32(dH) <= uint32(bg) {
		goto a
	}
	bh = dM
	bi = bg
b4:
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	*(*int32)(unsafe.Add(a, uint32(bh))) = f2
	dN = bi + 2
	if uint32(dN) < uint32(dH) {
		bh = bh + 4
		bi = dN
		goto b4
	}
	goto a
bG:
	fH = *(*int32)(unsafe.Add(a, uint32(c+28)))
	dj = fH
	goto bJ
bH:
	di = 20
	goto bI
bK:
	fI = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ba = fI
	goto bN
bL:
	dk = 20
	goto bM
bQ:
	bd = J
	be = bc
	ds = dr
b5:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*int32)(unsafe.Add(a, uint32(be))) = fN
	dt = be + 4
	du = bd + 1
	dv = ds + -1
	if dv != 0 {
		bd = du
		be = dt
		ds = dv
		goto b5
	}
	dw = du
	dx = dt
	goto bR
z:
	if g != 2 {
		goto A
	}
	if D != 1 {
		goto A
	}
	if z == 0 {
		goto b6
	}
	if o&64 != 0 {
		goto b7
	}
	dO = 28
b8:
	dP = c + dO
b9:
	if y == 0 {
		goto ca
	}
	if n&64 != 0 {
		goto cb
	}
	dQ = 28
cc:
	dR = l1 + dQ
cd:
	dS = dP + q
	dT = 1
	aj = dR + 0
	dU = aj + b<<(uint(dT)%32)
	dV = aj + b&2147483644<<(uint(dT)%32)
	if uint32(dV) <= uint32(aj) {
		dZ = dS
		bk = aj
		goto ce
	}
	N = dS
	O = aj
cf:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(f5)
	dW = 2
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(O+dW))))
	*(*uint8)(unsafe.Add(a, uint32(N+1))) = uint8(f6)
	dX = 4
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(O+dX))))
	*(*uint8)(unsafe.Add(a, uint32(N+dW))) = uint8(f7)
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(O+6))))
	*(*uint8)(unsafe.Add(a, uint32(N+3))) = uint8(f8)
	dY = N + dX
	bj = O + 8
	if uint32(bj) < uint32(dV) {
		N = dY
		O = bj
		goto cf
	}
	dZ = dY
	bk = bj
ce:
	if uint32(dU) <= uint32(bk) {
		goto a
	}
	bl = dZ
	bm = bk
cg:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(f9)
	d0 = bm + 2
	if uint32(d0) < uint32(dU) {
		bl = bl + 1
		bm = d0
		goto cg
	}
	goto a
bU:
	fW = *(*int32)(unsafe.Add(a, uint32(c+28)))
	dC = fW
	goto bX
bV:
	dB = 20
	goto bW
bY:
	fX = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	dE = fX
	goto b1
bZ:
	dD = 20
	goto b0
A:
	if g != 4 {
		goto B
	}
	if D != 1 {
		goto B
	}
	if z == 0 {
		goto ch
	}
	if o&64 != 0 {
		goto ci
	}
	d1 = 28
cj:
	d2 = c + d1
ck:
	if y == 0 {
		goto cl
	}
	if n&64 != 0 {
		goto cm
	}
	d3 = 28
cn:
	d4 = l1 + d3
co:
	d5 = d2 + q
	d6 = 2
	ak = d4 + 0
	d7 = ak + b<<(uint(d6)%32)
	d8 = ak + b&1073741820<<(uint(d6)%32)
	if uint32(d8) <= uint32(ak) {
		eb = d5
		bo = ak
		goto cp
	}
	P = d5
	Q = ak
cq:
	gc = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(gc)
	d9 = 4
	gd = *(*int32)(unsafe.Add(a, uint32(Q+d9)))
	*(*uint8)(unsafe.Add(a, uint32(P+1))) = uint8(gd)
	ge = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	*(*uint8)(unsafe.Add(a, uint32(P+2))) = uint8(ge)
	gf = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	*(*uint8)(unsafe.Add(a, uint32(P+3))) = uint8(gf)
	ea = P + d9
	bn = Q + 16
	if uint32(bn) < uint32(d8) {
		P = ea
		Q = bn
		goto cq
	}
	eb = ea
	bo = bn
cp:
	if uint32(d7) <= uint32(bo) {
		goto a
	}
	bp = eb
	bq = bo
cr:
	gg = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(gg)
	ec = bq + 4
	if uint32(ec) < uint32(d7) {
		bp = bp + 1
		bq = ec
		goto cr
	}
	goto a
b6:
	f3 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	dP = f3
	goto b9
b7:
	dO = 20
	goto b8
ca:
	f4 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	dR = f4
	goto cd
cb:
	dQ = 20
	goto cc
B:
	if z == 0 {
		goto cs
	}
	if o&64 != 0 {
		goto ct
	}
	ed = 28
cu:
	ee = c + ed
cv:
	if y == 0 {
		goto cw
	}
	if n&64 != 0 {
		goto cx
	}
	ef = 28
cy:
	eg = l1 + ef
cz:
	eh = ee + q<<1
	ei = 2
	al = eg + 0
	ej = al + b<<(uint(ei)%32)
	ek = al + b&1073741820<<(uint(ei)%32)
	if uint32(ek) <= uint32(al) {
		eo = eh
		bs = al
		goto cA
	}
	R = eh
	S = al
cB:
	gj = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(gj)
	el = 4
	gk = *(*int32)(unsafe.Add(a, uint32(S+el)))
	*(*uint16)(unsafe.Add(a, uint32(R+2))) = uint16(gk)
	em = 8
	gl = *(*int32)(unsafe.Add(a, uint32(S+em)))
	*(*uint16)(unsafe.Add(a, uint32(R+el))) = uint16(gl)
	gm = *(*int32)(unsafe.Add(a, uint32(S+12)))
	*(*uint16)(unsafe.Add(a, uint32(R+6))) = uint16(gm)
	en = R + em
	br = S + 16
	if uint32(br) < uint32(ek) {
		R = en
		S = br
		goto cB
	}
	eo = en
	bs = br
cA:
	if uint32(ej) <= uint32(bs) {
		goto a
	}
	bt = eo
	bu = bs
cC:
	gn = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*uint16)(unsafe.Add(a, uint32(bt))) = uint16(gn)
	ep = bu + 4
	if uint32(ep) < uint32(ej) {
		bt = bt + 2
		bu = ep
		goto cC
	}
	goto a
ch:
	ga = *(*int32)(unsafe.Add(a, uint32(c+28)))
	d2 = ga
	goto ck
ci:
	d1 = 20
	goto cj
cl:
	gb = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	d4 = gb
	goto co
cm:
	d3 = 20
	goto cn
cs:
	gh = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ee = gh
	goto cv
ct:
	ed = 20
	goto cu
cw:
	gi = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	eg = gi
	goto cz
cx:
	ef = 20
	goto cy
ae:
	if er != 19646544 {
		goto m
	}
	gr = *(*int32)(unsafe.Add(a, uint32(A)))
	if gr != 1 {
		goto m
	}
	gs = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if gs != -1 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if am&3 == 0 {
		goto cD
	}
m:
	gt = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, gt, 16927319)
	a = m.M
	B = -1
	goto d
cD:
	if !(-1 < T) {
		gu = *(*int32)(unsafe.Add(a, _consts[25]))
		Fn4467(m, gu, 16906276)
		a = m.M
		B = -1
		goto d
	}
	es = am & 64
	if es != 0 {
		ex = 127
		goto cE
	}
	et = 2
	eu = int32(uint32(am)>>(uint(et)%32)) & 7
	if eu == et {
		goto cF
	}
	ev = 1114111
cG:
	if eu == 1 {
		goto cH
	}
	ew = ev
cI:
	ex = ew
cE:
	if uint32(aA) <= uint32(ex) {
		goto cJ
	}
	gv = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, gv, 16842603)
	a = m.M
	B = -1
	goto d
cF:
	ev = 65535
	goto cG
cH:
	ew = 255
	goto cI
cJ:
	gw = *(*int32)(unsafe.Add(a, uint32(A+8)))
	ey = gw - T
	if ey < v {
		goto cK
	}
	s = v
cL:
	if !(1 <= s) {
		B = 0
		goto d
	}
	if am&32 == 0 {
		goto cM
	}
	if es != 0 {
		goto cN
	}
	ez = 28
cO:
	aB = A + ez
cP:
	switch int32(uint32(am)>>2)&7 + -1 {
	default:
	case 1:
		goto cQ
	case 2:
		goto cR
	case 3:
		goto cS
	}
	if s == 0 {
		goto f
	}
	base.MemoryFill(m, aB+T, aA, s)
	B = s
	goto d
cK:
	s = ey
	goto cL
cM:
	gx = *(*int32)(unsafe.Add(a, uint32(A+28)))
	aB = gx
	goto cP
cN:
	ez = 20
	goto cO
cR:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = s
	goto d
cS:
	eD = 2
	bx = aB + T<<(uint(eD)%32)
	eE = bx + s<<(uint(eD)%32)
	if uint32(eE) <= uint32(bx) {
		goto f
	}
	by = bx
cT:
	*(*int32)(unsafe.Add(a, uint32(by))) = aA
	eF = by + 4
	if uint32(eF) < uint32(eE) {
		by = eF
		goto cT
	}
	goto f
cQ:
	eA = 1
	bv = aB + T<<(uint(eA)%32)
	eB = bv + s<<(uint(eA)%32)
	if uint32(eB) <= uint32(bv) {
		goto f
	}
	bw = bv
cU:
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(aA)
	eC = bw + 2
	if uint32(eC) < uint32(eB) {
		bw = eC
		goto cU
	}
	goto f
	goto f
}
func Fn3329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, k, B, C, D, l, c, E, F, G, H, I, d, J, K, n int32
	var o, p, q, r, s, L, N, t, b, u, O, f, v, g, w, h int32
	var x, y, i, z, j, A int32
	_, _ = C, G
	e = l3
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if B&16 == 0 {
		C = 0
		D = m.G0
		l = 16
		c = D - l
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c))) = 16937790
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 10231
		E = *(*int32)(unsafe.Add(a, _consts[4]))
		F = *(*int32)(unsafe.Add(a, _consts[12]))
		G = Fn4459(m, E, F, 16855515, c)
		a = m.M
		m.G0 = c + l
		return -1
	}
	if k != 19646544 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H != 1 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if I != -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d&3 == 0 {
		goto c
	}
b:
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, J, 16927319)
	a = m.M
	return -1
c:
	if !(-1 < l1) {
		K = *(*int32)(unsafe.Add(a, _consts[25]))
		Fn4467(m, K, 16906276)
		a = m.M
		return -1
	}
	n = d & 64
	if n != 0 {
		s = 127
		goto d
	}
	o = 2
	p = int32(uint32(d)>>(uint(o)%32)) & 7
	if p == o {
		goto e
	}
	q = 1114111
f:
	if p == 1 {
		goto g
	}
	r = q
h:
	s = r
d:
	if uint32(e) <= uint32(s) {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, L, 16842603)
	a = m.M
	return -1
e:
	q = 65535
	goto f
g:
	r = 255
	goto h
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = N - l1
	if t < l2 {
		goto j
	}
	b = l2
k:
	if !(1 <= b) {
		return 0
	}
	if d&32 == 0 {
		goto l
	}
	if n != 0 {
		goto m
	}
	u = 28
n:
	f = l0 + u
o:
	switch int32(uint32(d)>>2)&7 + -1 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	if b == 0 {
		goto a
	}
	base.MemoryFill(m, f+l1, e, b)
	return b
j:
	b = t
	goto k
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f = O
	goto o
m:
	u = 20
	goto n
q:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return b
r:
	y = 2
	i = f + l1<<(uint(y)%32)
	z = i + b<<(uint(y)%32)
	if uint32(z) <= uint32(i) {
		goto a
	}
	j = i
s:
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	A = j + 4
	if uint32(A) < uint32(z) {
		j = A
		goto s
	}
	goto a
p:
	v = 1
	g = f + l1<<(uint(v)%32)
	w = g + b<<(uint(v)%32)
	if uint32(w) <= uint32(g) {
		goto a
	}
	h = g
t:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(e)
	x = h + 2
	if uint32(x) < uint32(w) {
		h = x
		goto t
	}
	goto a
	goto a
}
func Fn3346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, e, r, s, t, u, i, c, v, j, g, w, x, y, z, k int32
	var l, J, A, B, C, h, n, o, K, D, E, p, b, q, L, F int32
	var N, G, O, H, P, I, d int32
	if (l2|l0)&3 != 0 {
		goto f
	}
	if uint32(l0+4) <= uint32(l1) {
		goto g
	}
	i = l2
	c = l0
c:
	if uint32(l1) <= uint32(c) {
		k = c
		goto d
	}
	v = l1 - c
	j = i
	g = c
	w = v
h:
	x = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if x < 0 {
		k = g
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(x)
	y = 1
	z = w + -1
	if z != 0 {
		j = j + y
		g = g + y
		w = z
		goto h
	}
	k = c + v
d:
	return k - l0
f:
	l = l1 - l0
	if l < 4 {
		b = l0
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = J & -2139062144
	if A == 0 {
		goto i
	}
	d = int32(uint32(base.I32_ctz(A)+-7) >> 3)
a:
	if d == 0 {
		goto j
	}
	base.MemoryCopy(m, l2, l0, d)
j:
	return d
g:
	f = l2
	e = l0
k:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r&-2139062144 == 0 {
		goto l
	}
	i = f
	c = e
	goto c
m:
	i = t
	c = u
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	s = 4
	t = f + s
	u = e + s
	if uint32(e+8) <= uint32(l1) {
		f = t
		e = u
		goto k
	}
	goto m
b:
	q = 0
	switch l1 - b {
	case 0:
		d = l
		goto a
	case 1:
		H = q
		goto n
	case 2:
		G = q
		goto o
	case 3:
		F = q
		goto p
	default:
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	F = L << 24
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	G = N<<16 | F
o:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	H = O<<8 | G
n:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	I = (H | P) & -2139062144
	if I == 0 {
		d = l
		goto a
	}
	d = b - l0 + int32(uint32(base.I32_ctz(I)+-7)>>3)
	goto a
i:
	B = -4
	C = l1 + B
	h = (l0 + 4) & B
	if uint32(C) < uint32(h) {
		b = h
		goto b
	}
	n = h
	o = h - l0
q:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	D = K & -2139062144
	if D == 0 {
		goto r
	}
	d = int32(uint32(base.I32_ctz(D)+-7)>>3) + o
	goto a
e:
	b = p
	goto b
r:
	E = 4
	p = n + E
	if uint32(p) <= uint32(C) {
		n = p
		o = o + E
		goto q
	}
	goto e
	goto e
}
func Fn3422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, c, f, d, o, p, J, q, K, L, g, r, s, t, e, u int32
	var N, O, v, P, w, Q, x, R, y, h, z, A, B, S, C, T int32
	var i, D, U, V, W, X, j, E, k, F, Y, Z, l, G, n, H int32
	var b int32
	_ = X
	I = m.G0
	c = I - 16
	m.G0 = c
	f = -1
	d = Fn1784(m, l0)
	a = m.M
	if d == 0 {
		b = f
		goto a
	}
	o = c + 12
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 19611248 {
		goto e
	}
	if p != 19614240 {
		goto f
	}
e:
	J = Fn1954(m, l1, d, o)
	a = m.M
	g = J
b:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	if g != 0 {
		goto g
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	b = t
a:
	m.G0 = c + 16
	return b
f:
	q = Fn506(m, l1, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	if q != 0 {
		g = 1
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[43]))
	L = Fn4474(m, K)
	a = m.M
	if L == 0 {
		g = -1
		goto b
	}
	Fn4479(m)
	a = m.M
	g = 0
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 0 {
		goto h
	}
	u = 0
	N = *(*int32)(unsafe.Add(a, _consts[87]))
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if v == u {
		w = u
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = P
i:
	Q = Fn4470(m, w, N)
	a = m.M
	if Q == 0 {
		b = f
		goto a
	}
	x = 0
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	y = R + 88
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if h == x {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
c:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	b = B
	goto a
h:
	if e == 19619644 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 19619644
		b = 0
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e+4)))
	C = *(*int32)(unsafe.Add(a, uint32(S+84)))
	if C&16777216 == 0 {
		goto j
	}
	T = m.G0
	i = T - 16
	m.G0 = i
	D = Fn1789(m, e, i+12)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if U == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, V, 16876685)
	a = m.M
k:
	m.G0 = i + 16
	if uint32(D) < 1114112 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1114112
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	X = Fn4454(m, W, 17004066, c)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		b = f
		goto a
	}
	k = -1
	F = E + k
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		b = k
		goto a
	}
	Fn2323(m, j)
	a = m.M
	b = k
	goto a
j:
	if C&268435456 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	b = 0
	goto a
l:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Y
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	b = 0
	goto a
m:
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, Z, 16835198)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = f
		goto a
	}
	n = -1
	H = G + n
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		b = n
		goto a
	}
	Fn2323(m, l)
	a = m.M
	b = n
	goto a
}
func Fn3423(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, G, H, I, r, i, J, K, L, N, s, d, t, O, P, Q int32
	var e, R, u, v, S, T, c, w, x, U, l, n, y, V, j, z int32
	var g, o, p, W, X, Y, b, h, A, f, B, Z, C, aa, k, q int32
	var D, ab, E int32
	_, _ = H, L
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if G&16 == 0 {
		H = 0
		I = m.G0
		r = 16
		i = I - r
		m.G0 = i
		*(*int32)(unsafe.Add(a, uint32(i))) = 16937790
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = 9518
		J = *(*int32)(unsafe.Add(a, _consts[4]))
		K = *(*int32)(unsafe.Add(a, _consts[12]))
		L = Fn4459(m, J, K, 16855515, i)
		a = m.M
		m.G0 = i + r
		return 0
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if N&64 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < s {
		E = l0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
	return l0
d:
	return E
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d != 0 {
		goto k
	}
	c = 19697544
b:
	if c == 0 {
		return 0
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if w&32 == 0 {
		goto l
	}
	if w&64 != 0 {
		goto m
	}
	x = 28
n:
	l = c + x
o:
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if n&32 == 0 {
		goto p
	}
	if n&64 != 0 {
		goto q
	}
	y = 28
r:
	j = l0 + y
s:
	if d < 1 {
		goto e
	}
	z = 0
	g = z
	o = z
	p = j
t:
	switch int32(uint32(n)>>2)&7 + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j+o)))
	b = Y
f:
	if 126 < uint32(b) {
		goto w
	}
	q = b
g:
	*(*uint8)(unsafe.Add(a, uint32(l+g))) = uint8(q)
	D = g + 1
	if d != D {
		g = D
		o = o + 4
		p = p + 2
		goto t
	}
e:
	E = c
	goto d
k:
	t = 1
	if !(-1 < d) {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, P, 16782917)
		a = m.M
		c = O
		goto b
	}
	if !(uint32(d) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(t))%32)))) {
		Q = Fn4493(m)
		a = m.M
		c = Q
		goto b
	}
	e = Fn2589(m, 20+t*(d+1))
	a = m.M
	if e == 0 {
		R = Fn4493(m)
		a = m.M
		c = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19646544
	u = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < u {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = u + 1
x:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = d
	v = e + 16
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = S&-256 | 4 | 64 | 32
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(e+20+d))) = uint8(T)
	c = e
	goto b
l:
	U = *(*int32)(unsafe.Add(a, uint32(c+28)))
	l = U
	goto o
m:
	x = 20
	goto n
p:
	V = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	j = V
	goto s
q:
	y = 20
	goto r
y:
	ab = 63
	*(*uint16)(unsafe.Add(a, uint32(l+g))) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g + 1
	goto e
v:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	b = X
	goto f
u:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j+g))))
	b = W
	goto f
w:
	if b == 127 {
		goto z
	}
	h = 1
	if 5759 < b {
		goto A
	}
	A = b + -9
	if 23 < uint32(A) {
		goto h
	}
	if int32(1)<<(uint(A)%32)&16252959 == 0 {
		goto h
	}
	f = h
a:
	if f != 0 {
		q = 32
		goto g
	}
z:
	B = -1
	if 1114111 < uint32(b) {
		k = B
		goto i
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[84]))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<8|b&127<<1)+uint32(_consts[85]))))
	if uint32((C+-16)&65535) < 65526 {
		k = B
		goto i
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(C<<4)+uint32(_consts[86]))))
	k = aa
i:
	if k < 0 {
		goto y
	}
	q = k + 48
	goto g
c:
	f = 0
	goto a
h:
	if b == 133 {
		f = h
		goto a
	}
	if b == 160 {
		f = h
		goto a
	}
	goto c
A:
	switch b + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		f = h
		goto a
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto c
	default:
	}
	if b == 5760 {
		f = h
		goto a
	}
	if b == 12288 {
		f = h
		goto a
	}
	goto c
	goto c
}
func Fn3450(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var fF, B, fG, fH, fI, fJ, fK, bF, fL, fM, fN, fO, fP, bG, fQ, aB int32
	var aH, bH, fR, bI, bJ, bK, bL, bM, bN, bO, C, bP, bQ, fS, bR, aI int32
	var bS, fT, bT, bU, fU, fV, fW, fX, D, fY, aC, aJ, bV, fZ, bW, bX int32
	var bY, bZ, b0, b1, b2, E, b3, b4, f0, b5, aK, b6, f1, b7, b8, f2 int32
	var f3, f4, f5, F, b9, c, d, f6, f7, ca, cb, cc, cd, ce, aD, p int32
	var cf, cg, ch, ci, aL, cj, G, ck, aM, cl, cm, cn, aN, ao, aE, aF int32
	var aG, H, f8, f9, ga, e, gb, co, cp, gc, gd, aO, ge, gf, gg, gh int32
	var b, v, q, w, cq, gi, cr, cs, r, s, I, x, ct, gj, cu, cv int32
	var cw, gk, cx, gl, cy, cz, cA, gm, aP, cB, ap, cC, cD, J, K, gn int32
	var cE, gp, cF, gq, gr, cG, aQ, aR, L, cH, cI, aS, aT, cJ, gs, cK int32
	var cL, cM, cN, cO, f, g, gt, cP, gu, cQ, gv, cR, gw, cS, gx, gy int32
	var gz, gA, cT, cU, gB, cV, cW, cX, gC, aU, cY, aq, cZ, c0, N, O int32
	var gD, c1, gE, gF, gG, c2, aV, aW, P, c3, c4, aX, aY, c5, gH, c6 int32
	var c7, c8, c9, da, h, i, gI, db, gJ, dc, gK, gL, gM, gN, gO, gP int32
	var dd, de, gQ, df, dg, dh, gR, di, dj, dk, ar, dl, dm, Q, R, gS int32
	var dn, gT, do, gU, gV, dp, aZ, dq, a0, a1, a2, gW, dr, ds, gX, dt int32
	var du, gY, dv, dw, dx, as, dy, dz, S, T, gZ, dA, g0, dB, g1, g2 int32
	var dC, a3, dD, a4, a5, a6, g3, dE, dF, g4, dG, dH, g5, dI, dJ, dK int32
	var at, dL, dM, U, V, g6, dN, g7, g8, g9, dO, a7, dP, a8, a9, ba int32
	var ha, dQ, dR, hb, dS, dT, dU, hc, dV, dW, dX, au, dY, dZ, W, X int32
	var hd, d0, he, d1, hf, hg, d2, bb, d3, bc, bd, be, hh, d4, Y, t int32
	var y, d5, hi, d6, d7, j, u, Z, z, d8, hj, d9, ea, hk, eb, hl int32
	var ec, ed, hm, bf, ee, av, ef, eg, aa, ab, hn, eh, ho, ei, hp, hq int32
	var ej, bg, bh, ac, ek, el, bi, bj, em, hr, en, eo, ep, eq, er, k int32
	var l, hs, es, ht, et, hu, eu, hv, ev, hw, hx, hy, hz, ew, ex, hA int32
	var ey, ez, hB, bk, eA, aw, eB, eC, ad, ae, hC, eD, hD, hE, hF, eE int32
	var bl, bm, af, eF, eG, bn, bo, eH, hG, eI, eJ, eK, eL, eM, n, o int32
	var hH, eN, hI, eO, hJ, hK, hL, hM, hN, hO, eP, eQ, hP, eR, eS, hQ int32
	var eT, eU, eV, ax, eW, eX, ag, ah, hR, eY, hS, eZ, hT, hU, e0, bp int32
	var e1, bq, br, bs, hV, e2, e3, hW, e4, e5, hX, e6, e7, e8, ay, e9 int32
	var fa, ai, aj, hY, fb, hZ, fc, h0, h1, fd, bt, fe, bu, bv, bw, h2 int32
	var ff, fg, h3, fh, fi, h4, fj, fk, fl, az, fm, fn, ak, al, h5, fo int32
	var h6, h7, h8, fp, bx, fq, by, bz, bA, h9, fr, fs, ia, ft, fu, ib int32
	var fv, fw, fx, aA, fy, fz, am, an, ic, fA, id, fB, ie, ig, fC, bB int32
	var fD, bC, bD, bE, ih, fE, A int32
	_, _, _, _, _, _ = fK, fP, fX, f5, gk, hk
	fF = m.G0
	B = fF - 32
	m.G0 = B
	fG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(fG+87))))
	if fH&16 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = l0
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[11]))
	fK = Fn4454(m, fJ, 16951421, B)
	a = m.M
	A = fI
d:
	m.G0 = B + 32
	return A
t:
	bF = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(bF+87))))
	if fL&16 == 0 {
		fM = *(*int32)(unsafe.Add(a, uint32(bF+12)))
		*(*int32)(unsafe.Add(a, uint32(B)+16)) = fM
		fN = 0
		fO = *(*int32)(unsafe.Add(a, _consts[11]))
		fP = Fn4454(m, fO, 16835249, B+16)
		a = m.M
		A = fN
		goto d
	}
	bG = 19697544
	if l0 != bG {
		goto u
	}
	fQ = m.G0
	aB = fQ - 16
	m.G0 = aB
	aH = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aH != 19646544 {
		goto v
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bH {
		D = l1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bH + 1
	D = l1
e:
	m.G0 = aB + 16
	A = D
	goto d
u:
	if l1 != bG {
		goto w
	}
	fY = m.G0
	aC = fY - 16
	m.G0 = aC
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aJ != 19646544 {
		goto x
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bV {
		F = l0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bV + 1
	F = l0
f:
	m.G0 = aC + 16
	A = F
	goto d
v:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if fR&16 == 0 {
		goto y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if bJ&64 != 0 {
		bO = 127
		goto z
	}
	bK = 2
	bL = int32(uint32(bJ)>>(uint(bK)%32)) & 7
	if bL == bK {
		goto A
	}
	bM = 1114111
B:
	if bL == 1 {
		goto C
	}
	bN = bM
D:
	bO = bN
z:
	C = Fn3297(m, bI, bO)
	a = m.M
	if C != 0 {
		goto E
	}
	D = 0
	goto e
y:
	fU = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = fU
	fV = 0
	fW = *(*int32)(unsafe.Add(a, _consts[11]))
	fX = Fn4454(m, fW, 16779759, aB)
	a = m.M
	D = fV
	goto e
A:
	bM = 65535
	goto B
C:
	bN = 255
	goto D
E:
	bP = *(*int32)(unsafe.Add(a, uint32(C+16)))
	if bP&32 == 0 {
		goto F
	}
	if bP&64 != 0 {
		goto G
	}
	bQ = 28
H:
	bR = C + bQ
I:
	aI = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aI&32 == 0 {
		goto J
	}
	if aI&64 != 0 {
		goto K
	}
	bS = 28
L:
	bT = l1 + bS
M:
	bU = int32(uint32(aI)>>2) & 7 * bI
	if bU != 0 {
		goto N
	}
	D = C
	goto e
F:
	fS = *(*int32)(unsafe.Add(a, uint32(C+28)))
	bR = fS
	goto I
G:
	bQ = 20
	goto H
J:
	fT = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bT = fT
	goto M
K:
	bS = 20
	goto L
N:
	base.MemoryCopy(m, bR, bT, bU)
	D = C
	goto e
w:
	b9 = 8
	c = *(*int32)(unsafe.Add(a, uint32(l0+b9)))
	d = *(*int32)(unsafe.Add(a, uint32(l1+b9)))
	if c <= d^2147483647 {
		goto O
	}
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, f7, 16800623)
	a = m.M
	A = f6
	goto d
x:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+87))))
	if fZ&16 == 0 {
		goto P
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bX = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bX&64 != 0 {
		b2 = 127
		goto Q
	}
	bY = 2
	bZ = int32(uint32(bX)>>(uint(bY)%32)) & 7
	if bZ == bY {
		goto R
	}
	b0 = 1114111
S:
	if bZ == 1 {
		goto T
	}
	b1 = b0
U:
	b2 = b1
Q:
	E = Fn3297(m, bW, b2)
	a = m.M
	if E != 0 {
		goto V
	}
	F = 0
	goto f
P:
	f2 = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = f2
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[11]))
	f5 = Fn4454(m, f4, 16779759, aC)
	a = m.M
	F = f3
	goto f
R:
	b0 = 65535
	goto S
T:
	b1 = 255
	goto U
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(E+16)))
	if b3&32 == 0 {
		goto W
	}
	if b3&64 != 0 {
		goto X
	}
	b4 = 28
Y:
	b5 = E + b4
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aK&32 == 0 {
		goto aa
	}
	if aK&64 != 0 {
		goto ab
	}
	b6 = 28
ac:
	b7 = l0 + b6
ad:
	b8 = int32(uint32(aK)>>2) & 7 * bW
	if b8 != 0 {
		goto ae
	}
	F = E
	goto f
W:
	f0 = *(*int32)(unsafe.Add(a, uint32(E+28)))
	b5 = f0
	goto Z
X:
	b4 = 20
	goto Y
aa:
	f1 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b7 = f1
	goto ad
ab:
	b6 = 20
	goto ac
ae:
	base.MemoryCopy(m, b5, b7, b8)
	F = E
	goto f
O:
	ca = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ca&64 != 0 {
		aD = 127
		goto af
	}
	cb = 2
	cc = int32(uint32(ca)>>(uint(cb)%32)) & 7
	if cc == cb {
		goto ag
	}
	cd = 1114111
ah:
	if cc == 1 {
		goto ai
	}
	ce = cd
aj:
	aD = ce
af:
	p = d + c
	cf = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if cf&64 != 0 {
		G = aD
		goto ak
	}
	cg = 2
	ch = int32(uint32(cf)>>(uint(cg)%32)) & 7
	if ch == cg {
		goto al
	}
	ci = 1114111
am:
	if ch == 1 {
		goto an
	}
	aL = ci
ao:
	if uint32(aL) < uint32(aD) {
		goto ap
	}
	cj = aL
aq:
	G = cj
ak:
	if p != 0 {
		goto ar
	}
	b = 19697544
c:
	if b != 0 {
		goto as
	}
	A = 0
	goto d
ag:
	cd = 65535
	goto ah
ai:
	ce = 255
	goto aj
al:
	ci = 65535
	goto am
an:
	aL = 255
	goto ao
ap:
	cj = aD
	goto aq
as:
	v = 0
	if c == v {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	w = q & 32
	if w == 0 {
		goto at
	}
	if q&64 != 0 {
		goto au
	}
	cq = 28
av:
	cr = l0 + cq
aw:
	cs = 7
	r = int32(uint32(q)>>2) & cs
	s = *(*int32)(unsafe.Add(a, uint32(b+16)))
	I = int32(uint32(s)>>2) & cs
	x = s & 32
	if x == 0 {
		goto ax
	}
	if s&64 != 0 {
		goto ay
	}
	ct = 28
az:
	cu = b + ct
aA:
	if r != I {
		goto aB
	}
	cv = r * c
	if cv == 0 {
		goto h
	}
	cw = r * v
	base.MemoryCopy(m, cu+cw, cr+cw, cv)
h:
	Y = 0
	if d == Y {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	y = t & 32
	if y == 0 {
		goto aC
	}
	if t&64 != 0 {
		goto aD
	}
	d5 = 28
aE:
	d6 = l1 + d5
aF:
	d7 = 7
	j = int32(uint32(t)>>2) & d7
	u = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Z = int32(uint32(u)>>2) & d7
	z = u & 32
	if z == 0 {
		goto aG
	}
	if u&64 != 0 {
		goto aH
	}
	d8 = 28
aI:
	d9 = b + d8
aJ:
	if j != Z {
		goto aK
	}
	ea = j * d
	if ea == 0 {
		goto i
	}
	base.MemoryCopy(m, d9+j*c, d6+j*Y, ea)
i:
	A = b
	goto d
ar:
	if 128 <= uint32(G) {
		goto aL
	}
	ck = 1
	ao = 20
	aE = ck
	aF = 0
	aG = 64
	H = ck
g:
	if -1 < p {
		goto aM
	}
	f8 = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, f9, 16782917)
	a = m.M
	b = f8
	goto c
aN:
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, gh, 16782867)
	a = m.M
	b = gg
	goto c
aL:
	aM = 28
	if !(256 <= uint32(G)) {
		cl = 1
		cm = 0
		ao = aM
		aE = cl
		aF = cm
		aG = cm
		H = cl
		goto g
	}
	if !(65536 <= uint32(G)) {
		cn = 0
		ao = aM
		aE = cn
		aF = 1
		aG = cn
		H = 2
		goto g
	}
	if 1114112 <= uint32(G) {
		goto aN
	}
	aN = 0
	ao = aM
	aE = aN
	aF = aN
	aG = aN
	H = 4
	goto g
aM:
	if !(uint32(p) < uint32(int32(uint32(ao^2147483647)>>(uint(base.I32_ctz(H))%32)))) {
		ga = Fn4493(m)
		a = m.M
		b = ga
		goto c
	}
	e = Fn2589(m, ao+H*(p+1))
	a = m.M
	if e == 0 {
		gb = Fn4493(m)
		a = m.M
		b = gb
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19646544
	co = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < co {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = co + 1
aO:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = p
	cp = e + 16
	gc = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = gc&-256 | H<<2 | aG | 32
	if !(127 < uint32(G)) {
		gd = 0
		*(*uint8)(unsafe.Add(a, uint32(e+20+p))) = uint8(gd)
		b = e
		goto c
	}
	aO = e + 28
	if aE != 0 {
		ge = 0
		*(*uint8)(unsafe.Add(a, uint32(aO+p))) = uint8(ge)
		*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
		b = e
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
	if aF != 0 {
		gf = 0
		*(*uint16)(unsafe.Add(a, uint32(aO+p<<1))) = uint16(gf)
		b = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aO+p<<2))) = 0
	b = e
	goto c
a:
	goto h
at:
	gi = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cr = gi
	goto aw
au:
	cq = 20
	goto av
ax:
	gj = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cu = gj
	goto aA
ay:
	ct = 20
	goto az
aB:
	gk = base.B2i32(r != 1)
	if r != 1 {
		goto j
	}
	if I != 2 {
		goto j
	}
	if x == 0 {
		goto aP
	}
	if s&64 != 0 {
		goto aQ
	}
	cx = 28
aR:
	cy = b + cx
aS:
	cz = 0
	if w == cz {
		goto aT
	}
	if q&64 != 0 {
		goto aU
	}
	cA = 28
aV:
	aP = l0 + cA
aW:
	cB = cy + cz
	ap = aP + v
	cC = ap + c
	cD = ap + c&-4
	if uint32(cD) <= uint32(ap) {
		aR = cB
		L = ap
		goto aX
	}
	J = cB
	K = ap
aY:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(gn)
	cE = 2
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	*(*uint16)(unsafe.Add(a, uint32(J+cE))) = uint16(gp)
	cF = 4
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(K+cE))))
	*(*uint16)(unsafe.Add(a, uint32(J+cF))) = uint16(gq)
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(K+3))))
	*(*uint16)(unsafe.Add(a, uint32(J+6))) = uint16(gr)
	cG = J + 8
	aQ = K + cF
	if uint32(aQ) < uint32(cD) {
		J = cG
		K = aQ
		goto aY
	}
	aR = cG
	L = aQ
aX:
	if uint32(cC) <= uint32(L) {
		goto a
	}
	cH = c + v + aP
	cI = (cH - L) & 7
	if cI != 0 {
		goto aZ
	}
	cN = L
	cO = aR
a0:
	if 4294967288 < uint32(L-cH) {
		goto a
	}
	f = cN
	g = cO
a1:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(gt)
	cP = 2
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	*(*uint16)(unsafe.Add(a, uint32(g+cP))) = uint16(gu)
	cQ = 4
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(f+cP))))
	*(*uint16)(unsafe.Add(a, uint32(g+cQ))) = uint16(gv)
	cR = 6
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	*(*uint16)(unsafe.Add(a, uint32(g+cR))) = uint16(gw)
	cS = 8
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(f+cQ))))
	*(*uint16)(unsafe.Add(a, uint32(g+cS))) = uint16(gx)
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(gy)
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(f+cR))))
	*(*uint16)(unsafe.Add(a, uint32(g+12))) = uint16(gz)
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+14))) = uint16(gA)
	cT = f + cS
	if uint32(cT) < uint32(cC) {
		f = cT
		g = g + 16
		goto a1
	}
	goto a
j:
	if r != 1 {
		goto k
	}
	if I != 4 {
		goto k
	}
	if x == 0 {
		goto a2
	}
	if s&64 != 0 {
		goto a3
	}
	cU = 28
a4:
	cV = b + cU
a5:
	cW = 0
	if w == cW {
		goto a6
	}
	if q&64 != 0 {
		goto a7
	}
	cX = 28
a8:
	aU = l0 + cX
a9:
	cY = cV + cW
	aq = aU + v
	cZ = aq + c
	c0 = aq + c&-4
	if uint32(c0) <= uint32(aq) {
		aW = cY
		P = aq
		goto ba
	}
	N = cY
	O = aq
bb:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*int32)(unsafe.Add(a, uint32(N))) = gD
	c1 = 4
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	*(*int32)(unsafe.Add(a, uint32(N+c1))) = gE
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = gF
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(O+3))))
	*(*int32)(unsafe.Add(a, uint32(N+12))) = gG
	c2 = N + 16
	aV = O + c1
	if uint32(aV) < uint32(c0) {
		N = c2
		O = aV
		goto bb
	}
	aW = c2
	P = aV
ba:
	if uint32(cZ) <= uint32(P) {
		goto a
	}
	c3 = c + v + aU
	c4 = (c3 - P) & 7
	if c4 != 0 {
		goto bc
	}
	c9 = P
	da = aW
bd:
	if 4294967288 < uint32(P-c3) {
		goto a
	}
	h = c9
	i = da
be:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(i))) = gI
	db = 4
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	*(*int32)(unsafe.Add(a, uint32(i+db))) = gJ
	dc = 8
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	*(*int32)(unsafe.Add(a, uint32(i+dc))) = gK
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = gL
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(h+db))))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = gM
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	*(*int32)(unsafe.Add(a, uint32(i+20))) = gN
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	*(*int32)(unsafe.Add(a, uint32(i+24))) = gO
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	*(*int32)(unsafe.Add(a, uint32(i+28))) = gP
	dd = h + dc
	if uint32(dd) < uint32(cZ) {
		h = dd
		i = i + 32
		goto be
	}
	goto a
aP:
	gl = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cy = gl
	goto aS
aQ:
	cx = 20
	goto aR
aT:
	gm = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aP = gm
	goto aW
aU:
	cA = 20
	goto aV
aZ:
	aS = L
	aT = aR
	cJ = cI
bf:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(gs)
	cK = aT + 2
	cL = aS + 1
	cM = cJ + -1
	if cM != 0 {
		aS = cL
		aT = cK
		cJ = cM
		goto bf
	}
	cN = cL
	cO = cK
	goto a0
k:
	if r != 2 {
		goto l
	}
	if I != 4 {
		goto l
	}
	if x == 0 {
		goto bg
	}
	if s&64 != 0 {
		goto bh
	}
	de = 28
bi:
	df = b + de
bj:
	dg = 0
	if w == dg {
		goto bk
	}
	if q&64 != 0 {
		goto bl
	}
	dh = 28
bm:
	di = l0 + dh
bn:
	dj = df + dg
	dk = 1
	ar = di + 0
	dl = ar + c<<(uint(dk)%32)
	dm = ar + c&2147483644<<(uint(dk)%32)
	if uint32(dm) <= uint32(ar) {
		dq = dj
		a0 = ar
		goto bo
	}
	Q = dj
	R = ar
bp:
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	*(*int32)(unsafe.Add(a, uint32(Q))) = gS
	dn = 4
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(R+2))))
	*(*int32)(unsafe.Add(a, uint32(Q+dn))) = gT
	do = 8
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(R+dn))))
	*(*int32)(unsafe.Add(a, uint32(Q+do))) = gU
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(R+6))))
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = gV
	dp = Q + 16
	aZ = R + do
	if uint32(aZ) < uint32(dm) {
		Q = dp
		R = aZ
		goto bp
	}
	dq = dp
	a0 = aZ
bo:
	if uint32(dl) <= uint32(a0) {
		goto a
	}
	a1 = dq
	a2 = a0
bq:
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	*(*int32)(unsafe.Add(a, uint32(a1))) = gW
	dr = a2 + 2
	if uint32(dr) < uint32(dl) {
		a1 = a1 + 4
		a2 = dr
		goto bq
	}
	goto a
a2:
	gB = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cV = gB
	goto a5
a3:
	cU = 20
	goto a4
a6:
	gC = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aU = gC
	goto a9
a7:
	cX = 20
	goto a8
bc:
	aX = P
	aY = aW
	c5 = c4
br:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	*(*int32)(unsafe.Add(a, uint32(aY))) = gH
	c6 = aY + 4
	c7 = aX + 1
	c8 = c5 + -1
	if c8 != 0 {
		aX = c7
		aY = c6
		c5 = c8
		goto br
	}
	c9 = c7
	da = c6
	goto bd
l:
	if r != 2 {
		goto m
	}
	if I != 1 {
		goto m
	}
	if x == 0 {
		goto bs
	}
	if s&64 != 0 {
		goto bt
	}
	ds = 28
bu:
	dt = b + ds
bv:
	if w == 0 {
		goto bw
	}
	if q&64 != 0 {
		goto bx
	}
	du = 28
by:
	dv = l0 + du
bz:
	dw = dt + v
	dx = 1
	as = dv + 0
	dy = as + c<<(uint(dx)%32)
	dz = as + c&2147483644<<(uint(dx)%32)
	if uint32(dz) <= uint32(as) {
		dD = dw
		a4 = as
		goto bA
	}
	S = dw
	T = as
bB:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(gZ)
	dA = 2
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(T+dA))))
	*(*uint8)(unsafe.Add(a, uint32(S+1))) = uint8(g0)
	dB = 4
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(T+dB))))
	*(*uint8)(unsafe.Add(a, uint32(S+dA))) = uint8(g1)
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(T+6))))
	*(*uint8)(unsafe.Add(a, uint32(S+3))) = uint8(g2)
	dC = S + dB
	a3 = T + 8
	if uint32(a3) < uint32(dz) {
		S = dC
		T = a3
		goto bB
	}
	dD = dC
	a4 = a3
bA:
	if uint32(dy) <= uint32(a4) {
		goto a
	}
	a5 = dD
	a6 = a4
bC:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(g3)
	dE = a6 + 2
	if uint32(dE) < uint32(dy) {
		a5 = a5 + 1
		a6 = dE
		goto bC
	}
	goto a
bg:
	gQ = *(*int32)(unsafe.Add(a, uint32(b+28)))
	df = gQ
	goto bj
bh:
	de = 20
	goto bi
bk:
	gR = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	di = gR
	goto bn
bl:
	dh = 20
	goto bm
m:
	if r != 4 {
		goto n
	}
	if I != 1 {
		goto n
	}
	if x == 0 {
		goto bD
	}
	if s&64 != 0 {
		goto bE
	}
	dF = 28
bF:
	dG = b + dF
bG:
	if w == 0 {
		goto bH
	}
	if q&64 != 0 {
		goto bI
	}
	dH = 28
bJ:
	dI = l0 + dH
bK:
	dJ = dG + v
	dK = 2
	at = dI + 0
	dL = at + c<<(uint(dK)%32)
	dM = at + c&1073741820<<(uint(dK)%32)
	if uint32(dM) <= uint32(at) {
		dP = dJ
		a8 = at
		goto bL
	}
	U = dJ
	V = at
bM:
	g6 = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(g6)
	dN = 4
	g7 = *(*int32)(unsafe.Add(a, uint32(V+dN)))
	*(*uint8)(unsafe.Add(a, uint32(U+1))) = uint8(g7)
	g8 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	*(*uint8)(unsafe.Add(a, uint32(U+2))) = uint8(g8)
	g9 = *(*int32)(unsafe.Add(a, uint32(V+12)))
	*(*uint8)(unsafe.Add(a, uint32(U+3))) = uint8(g9)
	dO = U + dN
	a7 = V + 16
	if uint32(a7) < uint32(dM) {
		U = dO
		V = a7
		goto bM
	}
	dP = dO
	a8 = a7
bL:
	if uint32(dL) <= uint32(a8) {
		goto a
	}
	a9 = dP
	ba = a8
bN:
	ha = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(ha)
	dQ = ba + 4
	if uint32(dQ) < uint32(dL) {
		a9 = a9 + 1
		ba = dQ
		goto bN
	}
	goto a
bs:
	gX = *(*int32)(unsafe.Add(a, uint32(b+28)))
	dt = gX
	goto bv
bt:
	ds = 20
	goto bu
bw:
	gY = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	dv = gY
	goto bz
bx:
	du = 20
	goto by
n:
	if x == 0 {
		goto bO
	}
	if s&64 != 0 {
		goto bP
	}
	dR = 28
bQ:
	dS = b + dR
bR:
	dT = 0
	if w == dT {
		goto bS
	}
	if q&64 != 0 {
		goto bT
	}
	dU = 28
bU:
	dV = l0 + dU
bV:
	dW = dS + dT
	dX = 2
	au = dV + 0
	dY = au + c<<(uint(dX)%32)
	dZ = au + c&1073741820<<(uint(dX)%32)
	if uint32(dZ) <= uint32(au) {
		d3 = dW
		bc = au
		goto bW
	}
	W = dW
	X = au
bX:
	hd = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(hd)
	d0 = 4
	he = *(*int32)(unsafe.Add(a, uint32(X+d0)))
	*(*uint16)(unsafe.Add(a, uint32(W+2))) = uint16(he)
	d1 = 8
	hf = *(*int32)(unsafe.Add(a, uint32(X+d1)))
	*(*uint16)(unsafe.Add(a, uint32(W+d0))) = uint16(hf)
	hg = *(*int32)(unsafe.Add(a, uint32(X+12)))
	*(*uint16)(unsafe.Add(a, uint32(W+6))) = uint16(hg)
	d2 = W + d1
	bb = X + 16
	if uint32(bb) < uint32(dZ) {
		W = d2
		X = bb
		goto bX
	}
	d3 = d2
	bc = bb
bW:
	if uint32(dY) <= uint32(bc) {
		goto a
	}
	bd = d3
	be = bc
bY:
	hh = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*uint16)(unsafe.Add(a, uint32(bd))) = uint16(hh)
	d4 = be + 4
	if uint32(d4) < uint32(dY) {
		bd = bd + 2
		be = d4
		goto bY
	}
	goto a
bD:
	g4 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	dG = g4
	goto bG
bE:
	dF = 20
	goto bF
bH:
	g5 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	dI = g5
	goto bK
bI:
	dH = 20
	goto bJ
bO:
	hb = *(*int32)(unsafe.Add(a, uint32(b+28)))
	dS = hb
	goto bR
bP:
	dR = 20
	goto bQ
bS:
	hc = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	dV = hc
	goto bV
bT:
	dU = 20
	goto bU
b:
	goto i
aC:
	hi = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	d6 = hi
	goto aF
aD:
	d5 = 20
	goto aE
aG:
	hj = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d9 = hj
	goto aJ
aH:
	d8 = 20
	goto aI
aK:
	hk = base.B2i32(j != 1)
	if j != 1 {
		goto o
	}
	if Z != 2 {
		goto o
	}
	if z == 0 {
		goto bZ
	}
	if u&64 != 0 {
		goto b0
	}
	eb = 28
b1:
	ec = b + eb
b2:
	if y == 0 {
		goto b3
	}
	if t&64 != 0 {
		goto b4
	}
	ed = 28
b5:
	bf = l1 + ed
b6:
	ee = ec + c<<1
	av = bf + Y
	ef = av + d
	eg = av + d&-4
	if uint32(eg) <= uint32(av) {
		bh = ee
		ac = av
		goto b7
	}
	aa = ee
	ab = av
b8:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(hn)
	eh = 2
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(ab+1))))
	*(*uint16)(unsafe.Add(a, uint32(aa+eh))) = uint16(ho)
	ei = 4
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ab+eh))))
	*(*uint16)(unsafe.Add(a, uint32(aa+ei))) = uint16(hp)
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(ab+3))))
	*(*uint16)(unsafe.Add(a, uint32(aa+6))) = uint16(hq)
	ej = aa + 8
	bg = ab + ei
	if uint32(bg) < uint32(eg) {
		aa = ej
		ab = bg
		goto b8
	}
	bh = ej
	ac = bg
b7:
	if uint32(ef) <= uint32(ac) {
		goto b
	}
	ek = d + Y + bf
	el = (ek - ac) & 7
	if el != 0 {
		goto b9
	}
	eq = ac
	er = bh
ca:
	if 4294967288 < uint32(ac-ek) {
		goto b
	}
	k = eq
	l = er
cb:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(hs)
	es = 2
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	*(*uint16)(unsafe.Add(a, uint32(l+es))) = uint16(ht)
	et = 4
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(k+es))))
	*(*uint16)(unsafe.Add(a, uint32(l+et))) = uint16(hu)
	eu = 6
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	*(*uint16)(unsafe.Add(a, uint32(l+eu))) = uint16(hv)
	ev = 8
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(k+et))))
	*(*uint16)(unsafe.Add(a, uint32(l+ev))) = uint16(hw)
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(k+5))))
	*(*uint16)(unsafe.Add(a, uint32(l+10))) = uint16(hx)
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(k+eu))))
	*(*uint16)(unsafe.Add(a, uint32(l+12))) = uint16(hy)
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(k+7))))
	*(*uint16)(unsafe.Add(a, uint32(l+14))) = uint16(hz)
	ew = k + ev
	if uint32(ew) < uint32(ef) {
		k = ew
		l = l + 16
		goto cb
	}
	goto b
o:
	if j != 1 {
		goto p
	}
	if Z != 4 {
		goto p
	}
	if z == 0 {
		goto cc
	}
	if u&64 != 0 {
		goto cd
	}
	ex = 28
ce:
	ey = b + ex
cf:
	if y == 0 {
		goto cg
	}
	if t&64 != 0 {
		goto ch
	}
	ez = 28
ci:
	bk = l1 + ez
cj:
	eA = ey + c<<2
	aw = bk + Y
	eB = aw + d
	eC = aw + d&-4
	if uint32(eC) <= uint32(aw) {
		bm = eA
		af = aw
		goto ck
	}
	ad = eA
	ae = aw
cl:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*int32)(unsafe.Add(a, uint32(ad))) = hC
	eD = 4
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(ae+1))))
	*(*int32)(unsafe.Add(a, uint32(ad+eD))) = hD
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(ae+2))))
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = hE
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(ae+3))))
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = hF
	eE = ad + 16
	bl = ae + eD
	if uint32(bl) < uint32(eC) {
		ad = eE
		ae = bl
		goto cl
	}
	bm = eE
	af = bl
ck:
	if uint32(eB) <= uint32(af) {
		goto b
	}
	eF = d + Y + bk
	eG = (eF - af) & 7
	if eG != 0 {
		goto cm
	}
	eL = af
	eM = bm
cn:
	if 4294967288 < uint32(af-eF) {
		goto b
	}
	n = eL
	o = eM
co:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*int32)(unsafe.Add(a, uint32(o))) = hH
	eN = 4
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	*(*int32)(unsafe.Add(a, uint32(o+eN))) = hI
	eO = 8
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	*(*int32)(unsafe.Add(a, uint32(o+eO))) = hJ
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = hK
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(n+eN))))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = hL
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(n+5))))
	*(*int32)(unsafe.Add(a, uint32(o+20))) = hM
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(n+6))))
	*(*int32)(unsafe.Add(a, uint32(o+24))) = hN
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(n+7))))
	*(*int32)(unsafe.Add(a, uint32(o+28))) = hO
	eP = n + eO
	if uint32(eP) < uint32(eB) {
		n = eP
		o = o + 32
		goto co
	}
	goto b
bZ:
	hl = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ec = hl
	goto b2
b0:
	eb = 20
	goto b1
b3:
	hm = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bf = hm
	goto b6
b4:
	ed = 20
	goto b5
b9:
	bi = ac
	bj = bh
	em = el
cp:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(hr)
	en = bj + 2
	eo = bi + 1
	ep = em + -1
	if ep != 0 {
		bi = eo
		bj = en
		em = ep
		goto cp
	}
	eq = eo
	er = en
	goto ca
p:
	if j != 2 {
		goto q
	}
	if Z != 4 {
		goto q
	}
	if z == 0 {
		goto cq
	}
	if u&64 != 0 {
		goto cr
	}
	eQ = 28
cs:
	eR = b + eQ
ct:
	if y == 0 {
		goto cu
	}
	if t&64 != 0 {
		goto cv
	}
	eS = 28
cw:
	eT = l1 + eS
cx:
	eU = eR + c<<2
	eV = 1
	ax = eT + 0
	eW = ax + d<<(uint(eV)%32)
	eX = ax + d&2147483644<<(uint(eV)%32)
	if uint32(eX) <= uint32(ax) {
		e1 = eU
		bq = ax
		goto cy
	}
	ag = eU
	ah = ax
cz:
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	*(*int32)(unsafe.Add(a, uint32(ag))) = hR
	eY = 4
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(ah+2))))
	*(*int32)(unsafe.Add(a, uint32(ag+eY))) = hS
	eZ = 8
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(ah+eY))))
	*(*int32)(unsafe.Add(a, uint32(ag+eZ))) = hT
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(ah+6))))
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = hU
	e0 = ag + 16
	bp = ah + eZ
	if uint32(bp) < uint32(eX) {
		ag = e0
		ah = bp
		goto cz
	}
	e1 = e0
	bq = bp
cy:
	if uint32(eW) <= uint32(bq) {
		goto b
	}
	br = e1
	bs = bq
cA:
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	*(*int32)(unsafe.Add(a, uint32(br))) = hV
	e2 = bs + 2
	if uint32(e2) < uint32(eW) {
		br = br + 4
		bs = e2
		goto cA
	}
	goto b
cc:
	hA = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ey = hA
	goto cf
cd:
	ex = 20
	goto ce
cg:
	hB = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bk = hB
	goto cj
ch:
	ez = 20
	goto ci
cm:
	bn = af
	bo = bm
	eH = eG
cB:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	*(*int32)(unsafe.Add(a, uint32(bo))) = hG
	eI = bo + 4
	eJ = bn + 1
	eK = eH + -1
	if eK != 0 {
		bn = eJ
		bo = eI
		eH = eK
		goto cB
	}
	eL = eJ
	eM = eI
	goto cn
q:
	if j != 2 {
		goto r
	}
	if Z != 1 {
		goto r
	}
	if z == 0 {
		goto cC
	}
	if u&64 != 0 {
		goto cD
	}
	e3 = 28
cE:
	e4 = b + e3
cF:
	if y == 0 {
		goto cG
	}
	if t&64 != 0 {
		goto cH
	}
	e5 = 28
cI:
	e6 = l1 + e5
cJ:
	e7 = e4 + c
	e8 = 1
	ay = e6 + 0
	e9 = ay + d<<(uint(e8)%32)
	fa = ay + d&2147483644<<(uint(e8)%32)
	if uint32(fa) <= uint32(ay) {
		fe = e7
		bu = ay
		goto cK
	}
	ai = e7
	aj = ay
cL:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(hY)
	fb = 2
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(aj+fb))))
	*(*uint8)(unsafe.Add(a, uint32(ai+1))) = uint8(hZ)
	fc = 4
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+fc))))
	*(*uint8)(unsafe.Add(a, uint32(ai+fb))) = uint8(h0)
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+6))))
	*(*uint8)(unsafe.Add(a, uint32(ai+3))) = uint8(h1)
	fd = ai + fc
	bt = aj + 8
	if uint32(bt) < uint32(fa) {
		ai = fd
		aj = bt
		goto cL
	}
	fe = fd
	bu = bt
cK:
	if uint32(e9) <= uint32(bu) {
		goto b
	}
	bv = fe
	bw = bu
cM:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(h2)
	ff = bw + 2
	if uint32(ff) < uint32(e9) {
		bv = bv + 1
		bw = ff
		goto cM
	}
	goto b
cq:
	hP = *(*int32)(unsafe.Add(a, uint32(b+28)))
	eR = hP
	goto ct
cr:
	eQ = 20
	goto cs
cu:
	hQ = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	eT = hQ
	goto cx
cv:
	eS = 20
	goto cw
r:
	if j != 4 {
		goto s
	}
	if Z != 1 {
		goto s
	}
	if z == 0 {
		goto cN
	}
	if u&64 != 0 {
		goto cO
	}
	fg = 28
cP:
	fh = b + fg
cQ:
	if y == 0 {
		goto cR
	}
	if t&64 != 0 {
		goto cS
	}
	fi = 28
cT:
	fj = l1 + fi
cU:
	fk = fh + c
	fl = 2
	az = fj + 0
	fm = az + d<<(uint(fl)%32)
	fn = az + d&1073741820<<(uint(fl)%32)
	if uint32(fn) <= uint32(az) {
		fq = fk
		by = az
		goto cV
	}
	ak = fk
	al = az
cW:
	h5 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(h5)
	fo = 4
	h6 = *(*int32)(unsafe.Add(a, uint32(al+fo)))
	*(*uint8)(unsafe.Add(a, uint32(ak+1))) = uint8(h6)
	h7 = *(*int32)(unsafe.Add(a, uint32(al+8)))
	*(*uint8)(unsafe.Add(a, uint32(ak+2))) = uint8(h7)
	h8 = *(*int32)(unsafe.Add(a, uint32(al+12)))
	*(*uint8)(unsafe.Add(a, uint32(ak+3))) = uint8(h8)
	fp = ak + fo
	bx = al + 16
	if uint32(bx) < uint32(fn) {
		ak = fp
		al = bx
		goto cW
	}
	fq = fp
	by = bx
cV:
	if uint32(fm) <= uint32(by) {
		goto b
	}
	bz = fq
	bA = by
cX:
	h9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(h9)
	fr = bA + 4
	if uint32(fr) < uint32(fm) {
		bz = bz + 1
		bA = fr
		goto cX
	}
	goto b
cC:
	hW = *(*int32)(unsafe.Add(a, uint32(b+28)))
	e4 = hW
	goto cF
cD:
	e3 = 20
	goto cE
cG:
	hX = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	e6 = hX
	goto cJ
cH:
	e5 = 20
	goto cI
s:
	if z == 0 {
		goto cY
	}
	if u&64 != 0 {
		goto cZ
	}
	fs = 28
c0:
	ft = b + fs
c1:
	if y == 0 {
		goto c2
	}
	if t&64 != 0 {
		goto c3
	}
	fu = 28
c4:
	fv = l1 + fu
c5:
	fw = ft + c<<1
	fx = 2
	aA = fv + 0
	fy = aA + d<<(uint(fx)%32)
	fz = aA + d&1073741820<<(uint(fx)%32)
	if uint32(fz) <= uint32(aA) {
		fD = fw
		bC = aA
		goto c6
	}
	am = fw
	an = aA
c7:
	ic = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(ic)
	fA = 4
	id = *(*int32)(unsafe.Add(a, uint32(an+fA)))
	*(*uint16)(unsafe.Add(a, uint32(am+2))) = uint16(id)
	fB = 8
	ie = *(*int32)(unsafe.Add(a, uint32(an+fB)))
	*(*uint16)(unsafe.Add(a, uint32(am+fA))) = uint16(ie)
	ig = *(*int32)(unsafe.Add(a, uint32(an+12)))
	*(*uint16)(unsafe.Add(a, uint32(am+6))) = uint16(ig)
	fC = am + fB
	bB = an + 16
	if uint32(bB) < uint32(fz) {
		am = fC
		an = bB
		goto c7
	}
	fD = fC
	bC = bB
c6:
	if uint32(fy) <= uint32(bC) {
		goto b
	}
	bD = fD
	bE = bC
c8:
	ih = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*uint16)(unsafe.Add(a, uint32(bD))) = uint16(ih)
	fE = bE + 4
	if uint32(fE) < uint32(fy) {
		bD = bD + 2
		bE = fE
		goto c8
	}
	goto b
cN:
	h3 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	fh = h3
	goto cQ
cO:
	fg = 20
	goto cP
cR:
	h4 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	fj = h4
	goto cU
cS:
	fi = 20
	goto cT
cY:
	ia = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ft = ia
	goto c1
cZ:
	fs = 20
	goto c0
c2:
	ib = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	fv = ib
	goto c5
c3:
	fu = 20
	goto c4
}
func Fn3526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, d, ak, v, h, E, w, x, k, al, am, an, e, ao, ap, aq int32
	var F, ar, b, as, o, at, p, au, G, q, av, y, i, H, I, J int32
	var K, z, L, N, O, A, P, Q, aw, l, R, ax, ay, S, T, r int32
	var az, aA, aB, f, aC, aD, aE, U, aF, c, aG, s, aH, t, aI, V int32
	var u, aJ, B, j, W, X, Y, Z, C, aa, ab, ac, D, ad, ae, aK int32
	var n, af, aL, aM, aN, ag, ah, ai, aO, g int32
	_, _ = ar, aF
	aj = m.G0
	d = aj - 16
	m.G0 = d
	if l3 == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	v = ak + l2
f:
	h = 0
	E = Fn4625(m, l1, l2, h, l3, 19647588, h, 2, h, h, d+8)
	a = m.M
	if E == h {
		g = h
		goto a
	}
	w = E
	x = v
h:
	if x != 0 {
		goto i
	}
	ag = 0
j:
	ah = 0
	ai = ag
k:
	aO = Fn3357(m, l0, ai, ah)
	a = m.M
	g = aO
a:
	m.G0 = d + 16
	return g
g:
	if l1 == 0 {
		v = l2
		goto f
	}
	if 3 <= uint32(l2) {
		v = l2
		goto f
	}
	w = l1
	x = l2
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(w)))
	if k != 0 {
		goto l
	}
	S = 0
m:
	T = 4
	r = *(*int32)(unsafe.Add(a, uint32(w+T)))
	az = *(*int32)(unsafe.Add(a, uint32(r+T)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+87))))
	if aA&16 != 0 {
		goto n
	}
	aB = m.G0
	f = aB - 16
	m.G0 = f
	aC = *(*int32)(unsafe.Add(a, _consts[11]))
	if r != 19619644 {
		goto o
	}
	U = 16896318
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17022718
	*(*int32)(unsafe.Add(a, uint32(f))) = 16910989
	aF = Fn4454(m, aC, 16823403, f)
	a = m.M
	m.G0 = f + 16
	g = 0
	goto a
l:
	al = *(*int32)(unsafe.Add(a, uint32(k+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&16 != 0 {
		goto q
	}
	an = m.G0
	e = an - 16
	m.G0 = e
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	if k != 19619644 {
		goto r
	}
	F = 16896318
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17028085
	*(*int32)(unsafe.Add(a, uint32(e))) = 16910989
	ar = Fn4454(m, ao, 16823403, e)
	a = m.M
	m.G0 = e + 16
	g = 0
	goto a
q:
	b = Fn3380(m, k, d+4)
	a = m.M
	if b == 0 {
		goto t
	}
	if b&3 == 0 {
		i = b
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if as != 0 {
		goto u
	}
	R = b - b
v:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R == ax {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ay, 16842662)
	a = m.M
t:
	g = 0
	goto a
r:
	ap = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	F = aq
	goto s
w:
	if x == 1 {
		ag = b
		goto j
	}
	S = b
	goto m
c:
	R = l - b
	goto v
b:
	H = i + -5
	I = i + -4
x:
	J = 4
	K = H + J
	z = I + J
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = z
		goto x
	}
	O = K
	A = z
y:
	P = 1
	Q = O + P
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aw != 0 {
		O = Q
		A = A + P
		goto y
	}
	l = Q
	goto c
u:
	o = b + 1
	if o&3 == 0 {
		i = o
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if at == 0 {
		l = o
		goto c
	}
	p = b + 2
	if p&3 == 0 {
		i = p
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if au == 0 {
		l = p
		goto c
	}
	G = 3
	q = b + G
	if q&G == 0 {
		i = q
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if av == 0 {
		l = q
		goto c
	}
	y = b + 4
	if y&3 != 0 {
		l = y
		goto c
	}
	i = y
	goto b
n:
	c = Fn3380(m, r, d)
	a = m.M
	if c != 0 {
		goto z
	}
	g = 0
	goto a
o:
	aD = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	U = aE
	goto p
z:
	if c&3 == 0 {
		j = c
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aG != 0 {
		goto A
	}
	af = c - c
B:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if af == aL {
		ah = c
		ai = S
		goto k
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aN, 16842662)
	a = m.M
	g = aM
	goto a
e:
	af = n - c
	goto B
d:
	W = j + -5
	X = j + -4
C:
	Y = 4
	Z = W + Y
	C = X + Y
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	ab = -2139062144
	if (16843008-aa|aa)&ab == ab {
		W = Z
		X = C
		goto C
	}
	ac = Z
	D = C
D:
	ad = 1
	ae = ac + ad
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aK != 0 {
		ac = ae
		D = D + ad
		goto D
	}
	n = ae
	goto e
A:
	s = c + 1
	if s&3 == 0 {
		j = s
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aH == 0 {
		n = s
		goto e
	}
	t = c + 2
	if t&3 == 0 {
		j = t
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aI == 0 {
		n = t
		goto e
	}
	V = 3
	u = c + V
	if u&V == 0 {
		j = u
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aJ == 0 {
		n = u
		goto e
	}
	B = c + 4
	if B&3 != 0 {
		n = B
		goto e
	}
	j = B
	goto d
}
func Fn3559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aJ, d, L, f, c, aK, aL, aM, b, aN, aO, N, aP, O, P, t int32
	var u, Q, aQ, R, v, S, T, aR, U, w, V, W, aS, X, i, aT int32
	var g, j, Y, aU, Z, x, y, aa, aV, ab, z, A, ac, aW, ad, k int32
	var l, ae, aX, e, aY, af, aZ, a0, ag, a1, B, a2, a3, ah, ai, C int32
	var a4, h, aj, ak, al, n, am, an, ao, ap, D, aq, ar, E, F, as int32
	var a5, at, au, av, G, o, aw, p, q, ax, ay, H, az, aA, I, aB int32
	var aC, r, aD, J, aE, aF, K, aG, s, aH, aI int32
	var a6, a7 int64
	aJ = m.G0
	d = aJ - 16
	m.G0 = d
	if 1 <= l2 {
		goto k
	}
	aI = 0
l:
	m.G0 = d + 16
	return aI
k:
	L = 0
	f = L
	c = L
m:
	switch l0 + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1+c<<2)))
	b = aM
f:
	if 1114111 < uint32(b) {
		N = 0
		goto p
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[84]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<8|b&127<<1)+uint32(_consts[85]))))
	N = aO
p:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(N<<4)+uint32(_consts[89]))))
	if int32(uint32(aP)>>7)&1 == 0 {
		goto q
	}
	O = d + 4
	if b != 931 {
		goto r
	}
	P = -1
	t = c + P
	switch l0 + P {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	if t < 0 {
		goto a
	}
	w = c<<2 + l1 + -4
	V = c
u:
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	aS = Fn3288(m, W)
	a = m.M
	if aS == 0 {
		i = W
		goto d
	}
	X = V + -1
	if X < 1 {
		goto a
	}
	w = w + -4
	V = X
	goto u
v:
	aI = s
	goto l
o:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l1+c<<1))))
	b = aL
	goto f
n:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	b = aK
	goto f
e:
	aH = c + 1
	if aH != l2 {
		f = s
		c = aH
		goto m
	}
	goto v
g:
	if o == 1 {
		J = f
		aE = 0
		goto w
	}
	aw = 0
	p = l3 + f<<2
	q = d + 4
	ax = aw
x:
	ay = *(*int32)(unsafe.Add(a, uint32(l4)))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(H) < uint32(ay) {
		goto y
	}
	az = H
z:
	*(*int32)(unsafe.Add(a, uint32(l4))) = az
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	aA = *(*int32)(unsafe.Add(a, uint32(l4)))
	I = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if uint32(I) < uint32(aA) {
		goto A
	}
	aB = I
B:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aB
	*(*int32)(unsafe.Add(a, uint32(p+4))) = I
	aC = 8
	r = ax + -2
	if aw-o&-2 != r {
		p = p + aC
		q = q + aC
		ax = r
		goto x
	}
	aD = f - r
	if o&1 == 0 {
		s = aD
		goto e
	}
	J = aD
	aE = 0 - r
w:
	aF = *(*int32)(unsafe.Add(a, uint32(l4)))
	K = *(*int32)(unsafe.Add(a, uint32(d+4+aE<<2)))
	if uint32(K) < uint32(aF) {
		goto C
	}
	aG = K
D:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aG
	*(*int32)(unsafe.Add(a, uint32(l3+J<<2))) = K
	s = J + 1
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	o = 1
	goto g
h:
	if 1 <= G {
		o = G
		goto g
	}
	s = f
	goto e
q:
	if 1114111 < uint32(b) {
		ag = 0
		goto F
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[84]))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<8|b&127<<1)+uint32(_consts[85]))))
	ag = a0
F:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<4)+uint32(_consts[89]))))
	if int32(uint32(a1)>>3)&1 == 0 {
		goto E
	}
	B = d + 4
	if 1114111 < uint32(b) {
		ah = 0
		goto G
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[84]))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<8|b&127<<1)+uint32(_consts[85]))))
	ah = a3
G:
	ai = ah << 4
	C = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[90])))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[91]))))
	if a4&64 == 0 {
		goto H
	}
	h = C >> 24
	if h < 1 {
		goto i
	}
	aj = h & 3
	ak = C & 65535 << 2
	if uint32(h) < 4 {
		aq = 0
		goto I
	}
	al = 0
	n = al
	am = al
J:
	an = B + n
	ao = ak + 17119552 + n
	a6 = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(an))) = a6
	ap = 8
	a7 = *(*int64)(unsafe.Add(a, uint32(ao+ap)))
	*(*int64)(unsafe.Add(a, uint32(an+ap))) = a7
	D = am + 4
	if h&2147483644 != D {
		n = n + 16
		am = D
		goto J
	}
	if aj == 0 {
		goto i
	}
	aq = D
I:
	ar = aq << 2
	E = ar + ak + 17119552
	F = B + ar
	as = aj
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	at = 4
	au = as + -1
	if au != 0 {
		E = E + at
		F = F + at
		as = au
		goto K
	}
i:
	av = h
L:
	G = av
	goto h
j:
	G = af
	goto h
r:
	aY = Fn3283(m, b, O)
	a = m.M
	af = aY
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(O))) = e
	af = 1
	goto j
a:
	e = 963
	goto b
d:
	aT = Fn3287(m, i)
	a = m.M
	if aT == 0 {
		goto a
	}
	g = c + 1
	if l2 <= g {
		k = i
		l = g
		goto c
	}
	switch l0 + -1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	z = c<<2 + l1 + 4
	A = g
O:
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	aW = Fn3288(m, ac)
	a = m.M
	if aW == 0 {
		k = ac
		l = A
		goto c
	}
	ad = A + 1
	if l2 == ad {
		e = 962
		goto b
	}
	z = z + 4
	A = ad
	goto O
P:
	v = c<<1 + l1 + -2
	S = c
Q:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	aR = Fn3288(m, T)
	a = m.M
	if aR == 0 {
		i = T
		goto d
	}
	U = S + -1
	if U < 1 {
		goto a
	}
	v = v + -2
	S = U
	goto Q
R:
	u = c
S:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+u))))
	aQ = Fn3288(m, Q)
	a = m.M
	if aQ == 0 {
		i = Q
		goto d
	}
	R = u + -1
	if R < 1 {
		goto a
	}
	u = R
	goto S
s:
	if t < 0 {
		goto a
	}
	goto R
t:
	if t < 0 {
		goto a
	}
	goto P
c:
	ae = 962
	if l == l2 {
		e = ae
		goto b
	}
	aX = Fn3287(m, k)
	a = m.M
	if aX == 0 {
		e = ae
		goto b
	}
	goto a
N:
	x = c<<1 + l1 + 2
	y = g
T:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	aV = Fn3288(m, aa)
	a = m.M
	if aV == 0 {
		k = aa
		l = y
		goto c
	}
	ab = y + 1
	if l2 != ab {
		x = x + 2
		y = ab
		goto T
	}
	e = 962
	goto b
M:
	j = g
U:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	aU = Fn3288(m, Y)
	a = m.M
	if aU == 0 {
		k = Y
		l = j
		goto c
	}
	Z = j + 1
	if l2 != Z {
		j = Z
		goto U
	}
	e = 962
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(B))) = C + b
	av = 1
	goto L
y:
	az = ay
	goto z
A:
	aB = aA
	goto B
C:
	aG = aF
	goto D
}
func Fn3563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, Q, b, i, R, g, d, p, q, r, s, S, t, u, T, v int32
	var w, U, j, V, W, k, e, x, y, z, A, X, B, C, Y, D int32
	var E, Z, l, aa, ab, n, ac, h, F, G, H, I, J, K, o, L int32
	var N, ad, ae, af, ag, ah, ai, O, aj, ak, al, am, an, P, c int32
	_, _ = ah, am
	f = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	i = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if uint32(l2+-1) < 3 {
		goto m
	}
	R = Fn4626(m, 16874407, l2, 1, 3)
	a = m.M
	if R == 0 {
		c = f
		goto a
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		h = i
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = b + 28
	if d == 19619644 {
		j = 1
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if r != 19610276 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(s) {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = S * (t - s&3)
	k = t
f:
	if k == 0 {
		c = f
		goto a
	}
	if l2 == 2 {
		h = i
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	x = b + 24
	if e == 19619644 {
		l = 1
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if z != 19610276 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 15 < uint32(A) {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(e+12)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = X * (B - A&3)
	n = B
h:
	if n == 0 {
		c = f
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = ac
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+84)))
	if H&67108864 == 0 {
		goto n
	}
	I = 19571624
	J = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if J < 1 {
		c = I
		goto a
	}
	K = J
	o = g + 16
o:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(L+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if ad&16 != 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = Fn4454(m, ag, 16830672, b+16)
	a = m.M
	c = af
a:
	m.G0 = b + 32
	return c
i:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4466(m, q, W, 16920040)
	a = m.M
	k = V
	goto f
b:
	k = j
	goto f
e:
	u = *(*int32)(unsafe.Add(a, uint32(r+48)))
	if u == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(u+132)))
	if T == 0 {
		goto i
	}
	v = Fn507(m, d, 0)
	a = m.M
	if v != -1 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if w == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if U != 0 {
		j = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(p))) = v
	j = 1
	goto b
k:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4466(m, y, ab, 16920040)
	a = m.M
	n = aa
	goto h
c:
	n = l
	goto h
g:
	C = *(*int32)(unsafe.Add(a, uint32(z+48)))
	if C == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C+132)))
	if Y == 0 {
		goto k
	}
	D = Fn507(m, e, 0)
	a = m.M
	if D != -1 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if E == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if Z != 0 {
		l = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(x))) = D
	l = 1
	goto c
n:
	if H&268435456 != 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	am = Fn4454(m, al, 16830780, b)
	a = m.M
	c = ak
	goto a
r:
	c = 19571608
	goto a
p:
	ai = Fn3435(m, l0, L, F, h, -1)
	a = m.M
	if ai != 0 {
		goto r
	}
	O = K + -1
	if O == 0 {
		c = I
		goto a
	}
	K = O
	o = o + 4
	goto o
q:
	an = Fn3435(m, l0, g, F, h, -1)
	a = m.M
	if an != 0 {
		goto s
	}
	P = 19571624
t:
	c = P
	goto a
s:
	P = 19571608
	goto t
}
func Fn3564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, Q, b, i, R, g, d, p, q, r, s, S, t, u, T, v int32
	var w, U, j, V, W, k, e, x, y, z, A, X, B, C, Y, D int32
	var E, Z, l, aa, ab, n, ac, h, F, G, H, I, J, K, o, L int32
	var N, ad, ae, af, ag, ah, ai, O, aj, ak, al, am, an, P, c int32
	_, _ = ah, am
	f = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	i = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if uint32(l2+-1) < 3 {
		goto m
	}
	R = Fn4626(m, 16874418, l2, 1, 3)
	a = m.M
	if R == 0 {
		c = f
		goto a
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		h = i
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = b + 28
	if d == 19619644 {
		j = 1
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if r != 19610276 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(s) {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = S * (t - s&3)
	k = t
f:
	if k == 0 {
		c = f
		goto a
	}
	if l2 == 2 {
		h = i
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	x = b + 24
	if e == 19619644 {
		l = 1
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if z != 19610276 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 15 < uint32(A) {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(e+12)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = X * (B - A&3)
	n = B
h:
	if n == 0 {
		c = f
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = ac
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+84)))
	if H&67108864 == 0 {
		goto n
	}
	I = 19571624
	J = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if J < 1 {
		c = I
		goto a
	}
	K = J
	o = g + 16
o:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(L+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if ad&16 != 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = Fn4454(m, ag, 16830727, b+16)
	a = m.M
	c = af
a:
	m.G0 = b + 32
	return c
i:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4466(m, q, W, 16920040)
	a = m.M
	k = V
	goto f
b:
	k = j
	goto f
e:
	u = *(*int32)(unsafe.Add(a, uint32(r+48)))
	if u == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(u+132)))
	if T == 0 {
		goto i
	}
	v = Fn507(m, d, 0)
	a = m.M
	if v != -1 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if w == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if U != 0 {
		j = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(p))) = v
	j = 1
	goto b
k:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4466(m, y, ab, 16920040)
	a = m.M
	n = aa
	goto h
c:
	n = l
	goto h
g:
	C = *(*int32)(unsafe.Add(a, uint32(z+48)))
	if C == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C+132)))
	if Y == 0 {
		goto k
	}
	D = Fn507(m, e, 0)
	a = m.M
	if D != -1 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if E == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if Z != 0 {
		l = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(x))) = D
	l = 1
	goto c
n:
	if H&268435456 != 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	am = Fn4454(m, al, 16830843, b)
	a = m.M
	c = ak
	goto a
r:
	c = 19571608
	goto a
p:
	ai = Fn3435(m, l0, L, F, h, 1)
	a = m.M
	if ai != 0 {
		goto r
	}
	O = K + -1
	if O == 0 {
		c = I
		goto a
	}
	K = O
	o = o + 4
	goto o
q:
	an = Fn3435(m, l0, g, F, h, 1)
	a = m.M
	if an != 0 {
		goto s
	}
	P = 19571624
t:
	c = P
	goto a
s:
	P = 19571608
	goto t
}
func Fn3568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, i, u, T, f, v, g, k, w, x, b, U, V, y, W, X int32
	var Y, z, Z, aa, ab, A, ac, l, B, n, C, D, c, ad, ae, E int32
	var af, ag, ah, F, ai, aj, ak, G, al, o, H, p, am, an, I, ao int32
	var q, ap, aq, J, ar, r, as, at, K, au, s, L, N, d, av, aw int32
	var O, ax, ay, az, P, aA, aB, aC, Q, aD, t, R, h, S, e int32
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j&32 == 0 {
		goto c
	}
	if j&64 != 0 {
		goto d
	}
	u = 28
e:
	f = l0 + u
f:
	v = int32(uint32(j)>>2) & 7
	g = 19571624
	switch i {
	case 0:
		e = g
		goto a
	case 1:
		goto g
	default:
	}
	if 1 <= i {
		goto h
	}
	h = 0
b:
	if h != 0 {
		goto i
	}
	S = 19571624
j:
	e = S
a:
	return e
c:
	T = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f = T
	goto f
d:
	u = 20
	goto e
k:
	s = f
	L = i
	N = 0
l:
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1114111 < uint32(d) {
		O = 0
		goto m
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[84]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<8|d&127<<1)+uint32(_consts[85]))))
	O = aw
m:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(O<<4)+uint32(_consts[89]))))
	if int32(uint32(ax)>>7)&1 != 0 {
		e = g
		goto a
	}
	if 1114111 < uint32(d) {
		P = 0
		goto n
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[84]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<8|d&127<<1)+uint32(_consts[85]))))
	P = az
n:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(P<<4)+uint32(_consts[89]))))
	if int32(uint32(aA)>>6)&1 != 0 {
		e = g
		goto a
	}
	if N != 0 {
		t = 1
		goto o
	}
	if 1114111 < uint32(d) {
		Q = 0
		goto p
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[84]))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<8|d&127<<1)+uint32(_consts[85]))))
	Q = aC
p:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<4)+uint32(_consts[89]))))
	t = base.B2i32(int32(uint32(aD)>>3)&1 != 0)
o:
	R = L + -1
	if R != 0 {
		s = s + 4
		L = R
		N = t
		goto l
	}
	h = t
	goto b
g:
	switch v + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1114111 < uint32(r) {
		K = 0
		goto s
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(r)>>6)&67108862)+uint32(_consts[84]))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<8|r&127<<1)+uint32(_consts[85]))))
	K = at
s:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(K<<4)+uint32(_consts[89]))))
	h = int32(uint32(au)>>3) & 1
	goto b
h:
	switch v + -1 {
	case 0:
		goto t
	case 1:
	default:
		goto k
	}
	n = f
	C = i
	D = 0
u:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if 1114111 < uint32(c) {
		E = 0
		goto v
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[84]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<8|c&127<<1)+uint32(_consts[85]))))
	E = ae
v:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(E<<4)+uint32(_consts[89]))))
	if int32(uint32(af)>>7)&1 != 0 {
		e = g
		goto a
	}
	if 1114111 < uint32(c) {
		F = 0
		goto w
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[84]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<8|c&127<<1)+uint32(_consts[85]))))
	F = ah
w:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(F<<4)+uint32(_consts[89]))))
	if int32(uint32(ai)>>6)&1 != 0 {
		e = g
		goto a
	}
	if D != 0 {
		o = 1
		goto x
	}
	if 1114111 < uint32(c) {
		G = 0
		goto y
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[84]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<8|c&127<<1)+uint32(_consts[85]))))
	G = ak
y:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(G<<4)+uint32(_consts[89]))))
	o = base.B2i32(int32(uint32(al)>>3)&1 != 0)
x:
	H = C + -1
	if H != 0 {
		n = n + 2
		C = H
		D = o
		goto u
	}
	h = o
	goto b
t:
	k = f
	w = i
	x = 0
z:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 1114111 < uint32(b) {
		y = 0
		goto A
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[84]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<8|b&127<<1)+uint32(_consts[85]))))
	y = V
A:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(y<<4)+uint32(_consts[89]))))
	if int32(uint32(W)>>7)&1 != 0 {
		e = g
		goto a
	}
	if 1114111 < uint32(b) {
		z = 0
		goto B
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[84]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<8|b&127<<1)+uint32(_consts[85]))))
	z = Y
B:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(z<<4)+uint32(_consts[89]))))
	if int32(uint32(Z)>>6)&1 != 0 {
		e = g
		goto a
	}
	if x != 0 {
		l = 1
		goto C
	}
	if 1114111 < uint32(b) {
		A = 0
		goto D
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[84]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<8|b&127<<1)+uint32(_consts[85]))))
	A = ab
D:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(A<<4)+uint32(_consts[89]))))
	l = base.B2i32(int32(uint32(ac)>>3)&1 != 0)
C:
	B = w + -1
	if B != 0 {
		k = k + 1
		w = B
		x = l
		goto z
	}
	h = l
	goto b
r:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if 1114111 < uint32(q) {
		J = 0
		goto E
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>6)&67108862)+uint32(_consts[84]))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<8|q&127<<1)+uint32(_consts[85]))))
	J = aq
E:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(J<<4)+uint32(_consts[89]))))
	h = int32(uint32(ar)>>3) & 1
	goto b
q:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 1114111 < uint32(p) {
		I = 0
		goto F
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>6)&67108862)+uint32(_consts[84]))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<8|p&127<<1)+uint32(_consts[85]))))
	I = an
F:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(I<<4)+uint32(_consts[89]))))
	h = int32(uint32(ao)>>3) & 1
	goto b
i:
	S = 19571608
	goto j
}
func Fn3571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, p, u, K, f, v, r, w, x, e, k, y, g, L, z, s int32
	var A, c, N, l, B, h, C, D, O, P, Q, b, R, E, n, F int32
	var i, G, t, H, d, o, I, j, S, J int32
	q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q&32 == 0 {
		goto q
	}
	if q&64 != 0 {
		goto r
	}
	u = 28
s:
	f = l0 + u
t:
	v = int32(uint32(q)>>2) & 7
	switch p {
	case 0:
		goto a
	case 1:
		goto u
	default:
	}
	if 1 <= p {
		goto v
	}
	return 19571608
q:
	K = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f = K
	goto t
r:
	u = 20
	goto s
a:
	return 19571624
w:
	t = f
	H = p
x:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if uint32(d) < 128 {
		goto y
	}
	o = 1
	if 5759 < d {
		goto z
	}
	I = d + -9
	if 23 < uint32(I) {
		goto j
	}
	if int32(1)<<(uint(I)%32)&16252959 == 0 {
		goto j
	}
	j = o
b:
	if j != 0 {
		goto k
	}
	goto a
u:
	switch v + -1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	b = Q
l:
	if 127 < uint32(b) {
		goto C
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))))
	if R != 0 {
		goto D
	}
	E = 19571624
E:
	return E
v:
	switch v + -1 {
	case 0:
		goto F
	case 1:
		goto w
	default:
	}
	s = f
	A = p
G:
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	if 127 < uint32(c) {
		goto H
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))))
	C = N
I:
	if C == 0 {
		goto a
	}
	D = A + -1
	if D != 0 {
		s = s + 4
		A = D
		goto G
	}
	return 19571608
F:
	r = f
	w = p
J:
	x = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	e = x & 255
	if -1 < x {
		goto K
	}
	k = 1
	if 5759 < e {
		goto L
	}
	y = e + -9
	if 23 < uint32(y) {
		goto m
	}
	if int32(1)<<(uint(y)%32)&16252959 == 0 {
		goto m
	}
	g = k
c:
	if g != 0 {
		goto n
	}
	goto a
M:
	return 19571608
n:
	z = w + -1
	if z != 0 {
		r = r + 1
		w = z
		goto J
	}
	goto M
K:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[92]))))
	if L == 0 {
		goto a
	}
	goto n
g:
	g = 0
	goto c
m:
	if e == 133 {
		g = k
		goto c
	}
	if e == 160 {
		g = k
		goto c
	}
	goto g
L:
	switch e + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		g = k
		goto c
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto g
	default:
	}
	if e == 5760 {
		g = k
		goto c
	}
	if e == 12288 {
		g = k
		goto c
	}
	goto g
H:
	l = 1
	if 5759 < c {
		goto N
	}
	B = c + -9
	if 23 < uint32(B) {
		goto o
	}
	if int32(1)<<(uint(B)%32)&16252959 == 0 {
		goto o
	}
	h = l
d:
	C = h
	goto I
h:
	h = 0
	goto d
o:
	if c == 133 {
		h = l
		goto d
	}
	if c == 160 {
		h = l
		goto d
	}
	goto h
N:
	switch c + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		h = l
		goto d
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto h
	default:
	}
	if c == 5760 {
		h = l
		goto d
	}
	if c == 12288 {
		h = l
		goto d
	}
	goto h
B:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	b = P
	goto l
A:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	b = O
	goto l
C:
	n = 1
	if 5759 < b {
		goto O
	}
	F = b + -9
	if 23 < uint32(F) {
		goto p
	}
	if int32(1)<<(uint(F)%32)&16252959 == 0 {
		goto p
	}
	i = n
e:
	if i != 0 {
		goto P
	}
	G = 19571624
Q:
	return G
D:
	E = 19571608
	goto E
i:
	i = 0
	goto e
p:
	if b == 133 {
		i = n
		goto e
	}
	if b == 160 {
		i = n
		goto e
	}
	goto i
O:
	switch b + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		i = n
		goto e
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto i
	default:
	}
	if b == 5760 {
		i = n
		goto e
	}
	if b == 12288 {
		i = n
		goto e
	}
	goto i
P:
	G = 19571608
	goto Q
R:
	return 19571608
k:
	J = H + -1
	if J != 0 {
		t = t + 2
		H = J
		goto x
	}
	goto R
y:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[92]))))
	if S == 0 {
		goto a
	}
	goto k
f:
	j = 0
	goto b
j:
	if d == 133 {
		j = o
		goto b
	}
	if d == 160 {
		j = o
		goto b
	}
	goto f
z:
	switch d + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		j = o
		goto b
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto f
	default:
	}
	if d == 5760 {
		j = o
		goto b
	}
	if d == 12288 {
		j = o
		goto b
	}
	goto f
	goto f
}
func Fn3576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, q, U, f, r, i, g, s, l, c, V, W, t, X, u, Y int32
	var Z, v, aa, ab, w, ac, ad, ae, x, af, y, z, n, d, ag, ah int32
	var A, ai, B, aj, ak, C, al, am, D, an, ao, ap, E, aq, F, ar int32
	var as, at, b, o, au, av, G, aw, H, ax, ay, I, az, aA, J, aB int32
	var aC, aD, K, aE, j, L, N, p, e, aF, aG, O, aH, P, aI, aJ int32
	var Q, aK, aL, R, aM, aN, aO, S, aP, T, h int32
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k&32 == 0 {
		goto h
	}
	if k&64 != 0 {
		goto i
	}
	q = 28
j:
	f = l0 + q
k:
	r = int32(uint32(k)>>2) & 7
	i = 19571624
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch g {
	case 0:
		h = i
		goto a
	case 1:
		goto l
	default:
	}
	if g < 1 {
		goto b
	}
	switch r + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	N = g
	p = f
o:
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1114111 < uint32(e) {
		O = 0
		goto p
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&67108862)+uint32(_consts[84]))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<8|e&127<<1)+uint32(_consts[85]))))
	O = aG
p:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(O<<4)+uint32(_consts[89]))))
	if aH&1 != 0 {
		goto c
	}
	if 1114111 < uint32(e) {
		goto q
	}
	P = 1
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&67108862)+uint32(_consts[84]))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<8|e&127<<(uint(P)%32))+uint32(_consts[85]))))
	if 65525 < uint32((aJ+-16)&65535) {
		Q = P
		goto r
	}
q:
	Q = 0
r:
	if Q != 0 {
		goto c
	}
	if 1114111 < uint32(e) {
		R = 0
		goto s
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&67108862)+uint32(_consts[84]))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<8|e&127<<1)+uint32(_consts[85]))))
	R = aL
s:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(R<<4)+uint32(_consts[89]))))
	if int32(uint32(aM)>>2)&1 != 0 {
		goto c
	}
	if 1114111 < uint32(e) {
		S = 0
		goto t
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&67108862)+uint32(_consts[84]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<8|e&127<<1)+uint32(_consts[85]))))
	S = aO
t:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(S<<4)+uint32(_consts[89]))))
	if int32(uint32(aP)>>11)&1 == 0 {
		h = i
		goto a
	}
c:
	T = N + -1
	if T != 0 {
		N = T
		p = p + 4
		goto o
	}
b:
	h = 19571608
a:
	return h
h:
	U = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f = U
	goto k
i:
	q = 20
	goto j
l:
	switch r + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	b = at
g:
	o = 1
	if 1114111 < uint32(b) {
		G = 0
		goto w
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[84]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<8|b&127<<1)+uint32(_consts[85]))))
	G = av
w:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(G<<4)+uint32(_consts[89]))))
	if aw&1 != 0 {
		j = o
		goto d
	}
	if 1114111 < uint32(b) {
		goto x
	}
	H = 1
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[84]))))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<8|b&127<<(uint(H)%32))+uint32(_consts[85]))))
	if 65525 < uint32((ay+-16)&65535) {
		I = H
		goto y
	}
x:
	I = 0
y:
	if I != 0 {
		j = o
		goto d
	}
	if 1114111 < uint32(b) {
		J = 0
		goto z
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[84]))))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az<<8|b&127<<1)+uint32(_consts[85]))))
	J = aA
z:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(J<<4)+uint32(_consts[89]))))
	if int32(uint32(aB)>>2)&1 != 0 {
		j = o
		goto d
	}
	if 1114111 < uint32(b) {
		K = 0
		goto A
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[84]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<8|b&127<<1)+uint32(_consts[85]))))
	K = aD
A:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(K<<4)+uint32(_consts[89]))))
	j = base.B2i32(int32(uint32(aE)>>11)&1 != 0)
d:
	if j != 0 {
		goto B
	}
	L = 19571624
C:
	return L
n:
	z = g
	n = f
D:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if 1114111 < uint32(d) {
		A = 0
		goto E
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[84]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<8|d&127<<1)+uint32(_consts[85]))))
	A = ah
E:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(A<<4)+uint32(_consts[89]))))
	if ai&1 != 0 {
		goto e
	}
	if 1114111 < uint32(d) {
		goto F
	}
	B = 1
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[84]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<8|d&127<<(uint(B)%32))+uint32(_consts[85]))))
	if 65525 < uint32((ak+-16)&65535) {
		C = B
		goto G
	}
F:
	C = 0
G:
	if C != 0 {
		goto e
	}
	if 1114111 < uint32(d) {
		D = 0
		goto H
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[84]))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<8|d&127<<1)+uint32(_consts[85]))))
	D = am
H:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[89]))))
	if int32(uint32(an)>>2)&1 != 0 {
		goto e
	}
	if 1114111 < uint32(d) {
		E = 0
		goto I
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[84]))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<8|d&127<<1)+uint32(_consts[85]))))
	E = ap
I:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(E<<4)+uint32(_consts[89]))))
	if int32(uint32(aq)>>11)&1 == 0 {
		h = i
		goto a
	}
e:
	F = z + -1
	if F != 0 {
		z = F
		n = n + 2
		goto D
	}
	goto b
m:
	s = g
	l = f
J:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 1114111 < uint32(c) {
		t = 0
		goto K
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[84]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<8|c&127<<1)+uint32(_consts[85]))))
	t = W
K:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(t<<4)+uint32(_consts[89]))))
	if X&1 != 0 {
		goto f
	}
	if 1114111 < uint32(c) {
		goto L
	}
	u = 1
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[84]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<8|c&127<<(uint(u)%32))+uint32(_consts[85]))))
	if 65525 < uint32((Z+-16)&65535) {
		v = u
		goto M
	}
L:
	v = 0
M:
	if v != 0 {
		goto f
	}
	if 1114111 < uint32(c) {
		w = 0
		goto N
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[84]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<8|c&127<<1)+uint32(_consts[85]))))
	w = ab
N:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(w<<4)+uint32(_consts[89]))))
	if int32(uint32(ac)>>2)&1 != 0 {
		goto f
	}
	if 1114111 < uint32(c) {
		x = 0
		goto O
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[84]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<8|c&127<<1)+uint32(_consts[85]))))
	x = ae
O:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(x<<4)+uint32(_consts[89]))))
	if int32(uint32(af)>>11)&1 == 0 {
		h = i
		goto a
	}
f:
	y = s + -1
	if y != 0 {
		s = y
		l = l + 1
		goto J
	}
	goto b
v:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	b = as
	goto g
u:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	b = ar
	goto g
B:
	L = 19571608
	goto C
}
func Fn4028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, b, o, p, J, K, q, c, r, s, t, d, u, e, f, L int32
	var g, l, N, v, O, w, P, n, x, h, y, Q, z, i, A, B int32
	var C, D, j, k, E, R, F, G, H int32
	_ = K
	I = m.G0
	b = I - 48
	m.G0 = b
	if l1 < 11 {
		goto c
	}
	o = Fn2579(m, l1<<2+4)
	a = m.M
	if o == 0 {
		goto d
	}
	p = o + 4
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	c = p
e:
	r = 3
	s = l1 & r
	if uint32(l1+-1) < uint32(r) {
		x = 0
		goto f
	}
	t = 0
	d = t
	u = t
g:
	e = c + d
	f = l0 + d
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	g = -2
	*(*int32)(unsafe.Add(a, uint32(e))) = L & g
	l = 4
	N = *(*int32)(unsafe.Add(a, uint32(f+l)))
	*(*int32)(unsafe.Add(a, uint32(e+l))) = N & g
	v = 8
	O = *(*int32)(unsafe.Add(a, uint32(f+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = O & g
	w = 12
	P = *(*int32)(unsafe.Add(a, uint32(f+w)))
	*(*int32)(unsafe.Add(a, uint32(e+w))) = P & g
	n = u + l
	if l1&-4 != n {
		d = d + 16
		u = n
		goto g
	}
	if s == 0 {
		i = c
		goto a
	}
	x = n
f:
	h = x << 2
	y = s
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	*(*int32)(unsafe.Add(a, uint32(c+h))) = Q & -2
	z = y + -1
	if z != 0 {
		h = h + 4
		y = z
		goto h
	}
	i = c
a:
	A = Fn3437(m, 19697544, i, l1)
	a = m.M
	B = i + -4
	if B == b {
		goto i
	}
	Fn2582(m, B)
	a = m.M
i:
	if l1+-1 < 0 {
		H = A
		goto j
	}
	C = A
k:
	D = l1
	j = l1<<2 + l0 + -4
l:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if k&E != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	F = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto b
	}
	Fn2323(m, k)
	a = m.M
b:
	G = D + -1
	if 0 < G {
		D = G
		j = j + -4
		goto l
	}
	H = C
j:
	m.G0 = b + 48
	return H
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	q = b | 4
	if l1 < 1 {
		i = q
		goto a
	}
	c = q
	goto e
d:
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	K = Fn1228(m, J)
	a = m.M
	C = 0
	goto k
}
func Fn4029(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, e, b, z, A, ag, ah, B, f, C, D, E, g, h, i, ai int32
	var j, q, aj, F, ak, G, al, r, H, I, k, am, J, c, K, L int32
	var s, an, N, O, P, Q, t, l, d, R, u, v, S, w, x, T int32
	var U, ao, V, W, X, n, y, Y, Z, aa, o, p, ab, ap, ac, ad int32
	var ae int32
	_ = ah
	af = m.G0
	e = af - 48
	m.G0 = e
	b = l1 << 1
	if b < 11 {
		goto f
	}
	z = Fn2579(m, l1<<3|4)
	a = m.M
	if z == 0 {
		goto g
	}
	A = z + 4
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	f = A
h:
	C = 0
	if uint32(b+-1) < 3 {
		H = C
		goto i
	}
	D = 0
	E = D
	g = D
j:
	h = f + g
	i = l0 + g
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	j = -2
	*(*int32)(unsafe.Add(a, uint32(h))) = ai & j
	q = 4
	aj = *(*int32)(unsafe.Add(a, uint32(i+q)))
	*(*int32)(unsafe.Add(a, uint32(h+q))) = aj & j
	F = 8
	ak = *(*int32)(unsafe.Add(a, uint32(i+F)))
	*(*int32)(unsafe.Add(a, uint32(h+F))) = ak & j
	G = 12
	al = *(*int32)(unsafe.Add(a, uint32(i+G)))
	*(*int32)(unsafe.Add(a, uint32(h+G))) = al & j
	r = E + q
	if b&-4 != r {
		E = r
		g = g + 16
		goto j
	}
	if b&2 == 0 {
		c = f
		goto c
	}
	H = r
i:
	I = H << 2
	k = C
k:
	am = *(*int32)(unsafe.Add(a, uint32(l0+I+k)))
	*(*int32)(unsafe.Add(a, uint32(f+I+k))) = am & -2
	J = k + 4
	if J != 8 {
		k = J
		goto k
	}
	c = f
c:
	K = 1
	if l1 < K {
		t = K
		goto d
	}
	L = l1
	s = c
l:
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	N = *(*int32)(unsafe.Add(a, uint32(an+4)))
	O = 19646544
	P = base.B2i32(N == O)
	if N != O {
		t = P
		goto d
	}
	Q = L + -1
	if Q != 0 {
		L = Q
		s = s + 8
		goto l
	}
	t = P
d:
	l = 0
	d = Fn1944(m, l1, t)
	a = m.M
	if d == l {
		n = l
		goto a
	}
	if l1 < 1 {
		goto b
	}
	R = 8
	u = c
	v = c + 4
	S = l1
m:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(u)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
n:
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < U {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = U + 1
o:
	ao = Fn1946(m, d, x, w)
	a = m.M
	if -1 < ao {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		n = l
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		n = l
		goto a
	}
	Fn2323(m, d)
	a = m.M
	y = 0
q:
	Y = c + -4
	if Y == e {
		goto r
	}
	Fn2582(m, Y)
	a = m.M
r:
	if b+-1 < 0 {
		ae = y
		goto s
	}
	Z = y
t:
	aa = b
	o = l1<<3 + l0 + -4
u:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if p&ab != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto e
	}
	Fn2323(m, p)
	a = m.M
e:
	ad = aa + -1
	if 0 < ad {
		aa = ad
		o = o + -4
		goto u
	}
	ae = Z
s:
	m.G0 = e + 48
	return ae
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	B = e | 4
	if b < 1 {
		c = B
		goto c
	}
	f = B
	goto h
g:
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = Fn1228(m, ag)
	a = m.M
	Z = 0
	goto t
a:
	y = n
	goto q
b:
	n = d
	goto a
p:
	X = S + -1
	if X != 0 {
		u = u + R
		v = v + R
		S = X
		goto m
	}
	goto b
	goto b
}
func Fn4227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, b, c, F, r, j, G, H, s, t, f, af, I, ag, k, u int32
	var ah, v, g, ai, aj, ak, J, al, am, K, L, N, l, w, an, x int32
	var h, ao, ap, aq, O, ar, as, P, Q, at, y, n, R, au, S, d int32
	var T, z, av, aw, U, ax, V, W, o, A, X, Y, B, ay, C, p int32
	var az, Z, e, aa, D, aA, aB, ab, aC, ac, ad, q, E, i int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	ae = m.G0
	b = ae - 64
	m.G0 = b
	if l2 != 0 {
		goto h
	}
	B = 0
d:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	C = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	p = -1
	az = m.G0
	Z = 16
	e = az - Z
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
	aa = C + 8
	aO = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aO
	D = C + Z
	aA = *(*int32)(unsafe.Add(a, uint32(D)))
	aB = Fn4148(m, e, aA+1)
	a = m.M
	if aB == p {
		E = p
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(C+12))) = aC
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = ac + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	if ad == 0 {
		E = p
		goto e
	}
	q = ab + ac*44
	*(*int32)(unsafe.Add(a, uint32(q))) = 118
	*(*int32)(unsafe.Add(a, uint32(q+4))) = B
	aP = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(q+8))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(q+16))) = aQ
	E = 0
e:
	m.G0 = e + 16
	if E == -1 {
		i = p
		goto a
	}
f:
	i = 0
a:
	m.G0 = b + 64
	return i
h:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c < 1 {
		B = c
		goto d
	}
	F = 8
	r = 0
	j = r
	G = r
	H = 1
i:
	s = l2 + F + j<<2
	t = c<<(uint(F)%32) + -256 - j*255
	f = j + 1
j:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	I = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = base.B2i32(I != 25)
	if (ag|G)&1 != 0 {
		goto k
	}
	if 255 < uint32(f+-1) {
		goto l
	}
	if c-f < 8388607 {
		goto m
	}
l:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	k = b + 32
	u = 0
	ah = m.G0
	v = ah - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	g = Fn3324(m, 16789925, u)
	a = m.M
	if g == u {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	J = 1
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn4522(m, g, ai, aj, ak+J, al, am+J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
b:
	m.G0 = v + 16
	i = -1
	goto a
n:
	if H&1 == 0 {
		goto f
	}
	B = c
	goto d
o:
	X = 1
	Y = f + X
	if r-c+Y != X {
		s = s + 4
		t = t + -255
		f = Y
		goto j
	}
	goto n
m:
	at = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	y = *(*int32)(unsafe.Add(a, uint32(at+28)))
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	n = -1
	R = b + 48
	au = m.G0
	S = 16
	d = au - S
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	T = y + 8
	aJ = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aJ
	z = y + S
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	aw = Fn4148(m, d, av+1)
	a = m.M
	if aw == n {
		A = n
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(y+12))) = ax
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	W = V + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = W
	if W == 0 {
		A = n
		goto g
	}
	o = U + V*44
	*(*int32)(unsafe.Add(a, uint32(o))) = 117
	*(*int32)(unsafe.Add(a, uint32(o+4))) = t
	aK = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(o+8))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(o+16))) = aL
	A = 0
g:
	m.G0 = d + 16
	if A == -1 {
		i = n
		goto a
	}
	if c != f {
		j = f
		G = 1
		H = 0
		goto i
	}
	goto f
k:
	if I != 25 {
		goto o
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	N = 16
	l = b + N
	w = 0
	an = m.G0
	x = an - N
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = w
	h = Fn3324(m, 16789782, w)
	a = m.M
	if h == w {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	O = 1
	ar = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn4522(m, h, ao, ap, aq+O, ar, as+O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
c:
	m.G0 = x + 16
	i = -1
	goto a
}
func Fn4543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, e, n, o, p, z, f, A, af, b, B, h, C, ag, D, ah int32
	var q, E, F, r, G, ai, aj, H, I, ak, J, s, K, al, c, t int32
	var am, an, L, ao, N, O, u, P, i, ap, d, Q, v, aq, ar, R int32
	var as, S, T, j, w, at, au, x, U, k, av, aw, ax, V, ay, W int32
	var l, X, az, Y, g, Z, aA, aa, aB, aC, ab, ac, aD, ad, y int32
	var aE, aF, aG, aH, aI int64
	ae = m.G0
	e = ae - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto a
	}
	o = 0
	p = n
e:
	*(*int32)(unsafe.Add(a, uint32(p+4))) = o
	z = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if z != 0 {
		o = o + 1
		p = z
		goto e
	}
	f = n
f:
	A = *(*int32)(unsafe.Add(a, uint32(f+4)))
	af = m.G0
	b = af - 16
	m.G0 = b
	B = l1 + 28
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	C = l1 + 24
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	D = -1
	ah = Fn4148(m, b, A)
	a = m.M
	if ah == D {
		H = D
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(C))) = q
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(B))) = E
	if E <= h {
		goto h
	}
	F = h
	r = q + h<<2
i:
	*(*int32)(unsafe.Add(a, uint32(r))) = -111
	G = F + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if G < ai {
		F = G
		r = r + 4
		goto i
	}
h:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	*(*int32)(unsafe.Add(a, uint32(q+A<<2))) = aj
	H = 0
g:
	m.G0 = b + 16
	if H != -1 {
		goto j
	}
	y = -1
b:
	m.G0 = e + 16
	return y
a:
	l = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if l == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if X < 1 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Y = X
	g = az
m:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(Z+-263) < 3 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Z<<3)+uint32(_consts[93])))
	if aA&8 == 0 {
		goto o
	}
n:
	aa = g + 4
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	aC = *(*int32)(unsafe.Add(a, uint32(l+aB<<2)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aC
o:
	ab = g + 24
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac < 0 {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l+ac<<2)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD
p:
	ad = Y + -1
	if ad != 0 {
		Y = ad
		g = g + 44
		goto m
	}
l:
	Fn2582(m, l)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l1+24))) = 0
k:
	y = 0
	goto b
j:
	I = f + 20
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	if ak < 1 {
		goto q
	}
	J = 0
	s = J
	K = J
r:
	al = *(*int32)(unsafe.Add(a, uint32(f+12)))
	c = al + s
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(t+-263) < 3 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t<<3)+uint32(_consts[93])))
	if am&8 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	O = an
s:
	u = 16
	aE = *(*int64)(unsafe.Add(a, uint32(c+u)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aE
	P = 8
	aF = *(*int64)(unsafe.Add(a, uint32(c+P)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aF
	i = -1
	ap = m.G0
	d = ap - u
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	Q = l1 + P
	aG = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aG
	v = l1 + u
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	ar = Fn4148(m, d, aq+1)
	a = m.M
	if ar == i {
		w = i
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = as
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	if T == 0 {
		w = i
		goto d
	}
	j = R + S*44
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j+4))) = O
	aH = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(j+8))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(j+16))) = aI
	w = 0
d:
	m.G0 = d + 16
	if w == -1 {
		y = i
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	au = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	x = at + au*44
	U = x + -20
	k = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if k == 0 {
		goto t
	}
	av = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(U))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(k+44)))
	*(*int32)(unsafe.Add(a, uint32(x+-16))) = aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k+48))))
	*(*int32)(unsafe.Add(a, uint32(x+-12))) = ax & 1
u:
	V = K + 1
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if V < ay {
		s = s + 32
		K = V
		goto r
	}
q:
	W = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if W != 0 {
		f = W
		goto f
	}
	goto a
c:
	L = 4
	ao = *(*int32)(unsafe.Add(a, uint32(c+24)))
	N = *(*int32)(unsafe.Add(a, uint32(ao+L)))
	*(*int32)(unsafe.Add(a, uint32(c+L))) = N
	O = N
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(U))) = -1
	goto u
}
func Fn4781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, n, E, ak, al, F, am, b, an, x, f, ao, ap, aq, ar, G int32
	var as, at, au, av, aw, ax, e, y, s, ay, H, az, o, I, J, K int32
	var L, aA, N, t, O, P, aB, aC, z, aD, A, g, aE, aF, aG, aH int32
	var Q, aI, aJ, aK, aL, aM, aN, u, R, p, h, B, aO, c, C, d int32
	var aP, S, aQ, aR, q, T, U, D, V, v, W, X, Y, Z, aS, w int32
	var aa, ab, ac, i, j, k, l, ad, ae, af, ag, ah, ai, r int32
	aj = m.G0
	n = aj - 16
	m.G0 = n
	E = Fn9540(m, l0)
	a = m.M
	if -1 < E {
		goto o
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, al, 16876201)
	a = m.M
	b = ak
p:
	if b != 0 {
		goto q
	}
	r = 0
b:
	m.G0 = n + 16
	return r
q:
	if l3 == 0 {
		goto r
	}
	an = 0
	x = Fn9540(m, l3)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	if ao == an {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	ar = Fn3308(m, l3, x, ap, aq, 0)
	a = m.M
	e = ar
f:
	if e != 0 {
		goto t
	}
	y = 0
	j = y
	k = y
	l = y
g:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	if l == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto d
	}
	Fn2323(m, l)
	a = m.M
d:
	if j == 0 {
		r = k
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		r = k
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		r = k
		goto b
	}
	Fn2323(m, j)
	a = m.M
	r = k
	goto b
o:
	F = 0
	am = Fn3308(m, l0, E, 1, F, F)
	a = m.M
	b = am
	goto p
c:
	B = 0
	aO = m.G0
	c = aO - 32
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	d = Fn4783(m, C, b)
	a = m.M
	if d == B {
		i = B
		goto a
	}
	if h != 0 {
		S = h
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	S = aP
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(C+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+3856)))
	q = Fn2348(m, aR, 16870169)
	a = m.M
	if q != 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		i = B
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	D = 0
	if U == D {
		ac = D
		goto i
	}
	i = D
a:
	m.G0 = c + 32
	j = p
	k = i
	l = h
	goto g
j:
	aD = 0
	A = Fn9540(m, l2)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	if aE == aD {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	aH = Fn3308(m, l2, A, aF, aG, 0)
	a = m.M
	u = aH
k:
	if u != 0 {
		p = z
		h = u
		goto c
	}
	R = 0
	j = z
	k = R
	l = R
	goto g
t:
	if l2 != 0 {
		z = e
		goto j
	}
	ay = 0
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	if H == ay {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(H+3856)))
	o = Fn2348(m, az, 16870169)
	a = m.M
	if o == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	I = Fn920(m, 19705032, n+8, -2147483646, 0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	if K != 0 {
		goto l
	}
	Fn2323(m, o)
	a = m.M
l:
	if I != 0 {
		p = e
		h = I
		goto c
	}
y:
	L = 0
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	N = aA + 88
	t = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if t == L {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = P
	if P != 0 {
		goto e
	}
	Fn2323(m, t)
	a = m.M
e:
	p = e
	h = 0
	goto c
r:
	s = 0
	if l2 == s {
		p = s
		h = s
		goto c
	}
	z = s
	goto j
s:
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	if G != 0 {
		as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
		at = Fn3339(m, l3, x, G, as)
		a = m.M
		e = at
		goto f
	}
	au = Fn5310(m, f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(au+76)))
	aw = Fn3358(m, av)
	a = m.M
	ax = Fn3371(m, l3, x, aw, 0)
	a = m.M
	e = ax
	goto f
x:
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = Fn9480(m, aB)
	a = m.M
	Fn5228(m, aC, 1, 16819958, 16841581, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	if Q != 0 {
		aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
		aJ = Fn3339(m, l2, A, Q, aI)
		a = m.M
		u = aJ
		goto k
	}
	aK = Fn5310(m, g)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(aK+76)))
	aM = Fn3358(m, aL)
	a = m.M
	aN = Fn3371(m, l2, A, aM, 0)
	a = m.M
	u = aN
	goto k
i:
	Fn2323(m, d)
	a = m.M
	i = ac
	goto a
v:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	v = Fn921(m, q, 19704968, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto m
	}
	Fn2323(m, q)
	a = m.M
m:
	if v == 0 {
		w = V
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		goto n
	}
	Fn2323(m, v)
	a = m.M
n:
	aS = Fn4784(m, C, b, d, l1)
	a = m.M
	w = aS
z:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		i = w
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		i = w
		goto a
	}
	ac = w
	goto i
}
func Fn4919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, h, i, C, j, D, Y, E, F, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, b, ak, G, k, al, e, f, H, l, n, I, J int32
	var am, c, an, K, L, ao, s, t, u, N, g, v, O, ap, P, Q int32
	var R, aq, S, w, T, ar, as, U, at, V, au, x, y, o, z, A int32
	var B, p, W, q, r, d int32
	X = m.G0
	h = X - 16
	m.G0 = h
	i = -1
	C = h + 12
	j = 17256016
	D = 16783275
f:
	Y = Fn9534(m, l1, D)
	a = m.M
	if Y == 0 {
		goto g
	}
	E = j + 36
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 0 {
		j = E
		D = F
		goto f
	}
	Z = Fn9534(m, l1, 16837874)
	a = m.M
	if Z != 0 {
		goto h
	}
	b = 17258656
a:
	ak = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(C))) = l0 + ak
	k = b
e:
	if k == 0 {
		d = i
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if al == 12 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+364))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16784743
	*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16837996
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
	d = i
b:
	m.G0 = h + 16
	return d
j:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0+364))) = G
	*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16898316
	*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16837996
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
	k = G
	goto e
h:
	ab = Fn9534(m, l1, 16905193)
	a = m.M
	if ab != 0 {
		goto k
	}
	b = 17258692
	goto a
g:
	aa = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(C))) = l0 + aa + 40
	k = j
	goto e
k:
	ac = Fn9534(m, l1, 16853105)
	a = m.M
	if ac == 0 {
		b = 17258728
		goto a
	}
	ad = Fn9534(m, l1, 16905176)
	a = m.M
	if ad == 0 {
		b = 17258764
		goto a
	}
	ae = Fn9534(m, l1, 16910525)
	a = m.M
	if ae == 0 {
		b = 17258800
		goto a
	}
	af = Fn9534(m, l1, 16792407)
	a = m.M
	if af == 0 {
		b = 17258836
		goto a
	}
	ag = Fn9534(m, l1, 16910460)
	a = m.M
	if ag == 0 {
		b = 17258872
		goto a
	}
	ah = Fn9534(m, l1, 16927066)
	a = m.M
	if ah == 0 {
		b = 17258908
		goto a
	}
	ai = Fn9534(m, l1, 16783197)
	a = m.M
	if ai == 0 {
		b = 17258944
		goto a
	}
	aj = Fn9534(m, l1, 16789747)
	a = m.M
	if aj != 0 {
		goto j
	}
	b = 17258980
	goto a
i:
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f = Fn9578(m, l2<<2)
	a = m.M
	if f == 0 {
		goto l
	}
	if 1 <= l2 {
		goto m
	}
	R = 0
n:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq < 1 {
		goto o
	}
	S = 0
	w = S
	T = S
p:
	ar = *(*int32)(unsafe.Add(a, uint32(e+4)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+w)))
	Fn9581(m, as)
	a = m.M
	U = T + 1
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if U < at {
		w = w + 4
		T = U
		goto p
	}
o:
	V = e + 4
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn9581(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V))) = f
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	x = 0
	y = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o == x {
		q = y
		r = o
		goto c
	}
	if o != y&255 {
		q = y
		r = o
		goto c
	}
	z = l1 + 1
	A = 16813798
q:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if p == 0 {
		q = B
		r = p
		goto c
	}
	W = 1
	if p == B&255 {
		z = z + W
		A = A + W
		goto q
	}
	q = B
	r = p
c:
	if r-q&255 != 0 {
		d = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+272))) = 1
	d = x
	goto b
m:
	H = 0
	l = H
	n = H
r:
	I = *(*int32)(unsafe.Add(a, uint32(l3+l)))
	J = 0
	am = m.G0
	c = am - 16
	m.G0 = c
	an = Fn9540(m, I)
	a = m.M
	K = Fn3394(m, I, an, c+12, c+8, J, 1)
	a = m.M
	if K != -2 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+364))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16838319
	*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16837996
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
	g = J
d:
	m.G0 = c + 16
	if g != 0 {
		goto t
	}
	if n == 0 {
		goto u
	}
	v = f
	O = n
v:
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn9581(m, ap)
	a = m.M
	P = O + -1
	if P != 0 {
		v = v + 4
		O = P
		goto v
	}
u:
	Fn9581(m, f)
	a = m.M
	d = i
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0+364))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16784650
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
	d = i
	goto b
w:
	R = l2
	goto n
t:
	*(*int32)(unsafe.Add(a, uint32(f+l))) = g
	Q = n + 1
	if l2 != Q {
		l = l + 4
		n = Q
		goto r
	}
	goto w
s:
	if !(-1 < K) {
		L = 0
		*(*int32)(unsafe.Add(a, uint32(l0+364))) = L
		*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16929571
		*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16835071
		*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
		g = L
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = ao<<2 + 4
	t = Fn9577(m, s)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t == 0 {
		Fn2578(m, u)
		a = m.M
		N = 0
		*(*int32)(unsafe.Add(a, uint32(l0+364))) = N
		*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16929571
		*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16835071
		*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
		g = N
		goto d
	}
	if s == 0 {
		goto x
	}
	base.MemoryCopy(m, t, u, s)
x:
	Fn2578(m, u)
	a = m.M
	g = t
	goto d
}
func Fn4979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, D, b, E, F, G, H, n, c, I, J, o, h, K, L, p int32
	var N, q, r, s, i, e, O, t, P, j, k, u, v, Q, R, d int32
	var f, w, x, y, S, z, g, A, B, l int32
	_, _ = C, J
	C = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, _consts[99]))
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4458(m, F, E, l3)
	a = m.M
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	n = H + 88
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if c != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 10
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	J = Fn4454(m, I, 16794318, b)
	a = m.M
	l = -1
c:
	m.G0 = b + 32
	return l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	h = -1
	if h < l2 {
		goto h
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, L, 16884651)
	a = m.M
	d = h
	f = K
a:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	if f == 0 {
		l = d
		goto c
	}
	y = 0
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	z = S + 88
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if g == y {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
b:
	l = d
	goto c
h:
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	N = *(*int32)(unsafe.Add(a, uint32(p+8)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	r = Fn1784(m, l2)
	a = m.M
	if r == 0 {
		d = h
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	s = 0
	if q&255 == s {
		goto e
	}
	i = q
i:
	e = i & 255
	if 15 < uint32(e) {
		goto j
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[100]))))
	j = O
k:
	k = int32(1) << (uint(j) % 32)
	u = Fn4942(m, N, p, b+16|4, -2147483645, base.I32_extend8_s(j), 10)
	a = m.M
	if u == 0 {
		goto f
	}
	v = 0
	if v <= u {
		goto l
	}
	d = -1
	f = v
	goto a
e:
	d = s
	f = 1
	goto a
j:
	t = 4
	P = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(t)%32)))+uint32(_consts[100]))))
	j = P + t
	goto k
f:
	if e != k&255 {
		i = int32(int64(i) ^ int64(k))
		goto i
	}
	goto e
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	R = Q & int32(int64(k)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
	goto f
}
func Fn5132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, al, b, A, B, l, d, e, r, am, f, g, s, C, D, c int32
	var E, an, ao, h, ap, j, t, F, G, H, I, J, u, K, L, aq int32
	var N, n, O, o, i, P, v, ar, Q, R, S, as, p, T, U, V int32
	var W, X, w, Y, Z, aa, ab, ac, ad, at, x, ae, af, ag, ah, y int32
	var z, ai, aj, ak, q int32
	_ = ao
	k = 0
	al = m.G0
	b = al - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if A == k {
		D = k
		goto o
	}
	B = 0
	l = l2 + 1
	d = B
	e = B
	r = A
e:
	switch r & 255 {
	case 0:
		goto p
	default:
	case 9, 32, 35, 38, 44, 58:
		f = d
		g = e
		goto a
	case 40, 91, 123:
		goto q
	case 41, 93, 125:
		goto r
	}
	f = d
	g = e + base.B2i32(d == 0)
a:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	C = l + 1
	if 0 < f {
		l = C
		d = f
		e = g
		r = s
		goto e
	}
	if s&255 != k {
		l = C
		d = f
		e = g
		r = s
		goto e
	}
	D = g
o:
	c = D
s:
	if -1 < c {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	q = k
b:
	m.G0 = b + 16
	return q
t:
	if c != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	q = l0
	goto b
r:
	f = d + -1
	g = e
	goto a
q:
	f = d + 1
	g = e + base.B2i32(d == 0)
	goto a
p:
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, am, 16800365)
	a = m.M
	c = -1
	goto s
u:
	if c <= l1 {
		h = l0
		goto f
	}
	E = Fn2579(m, c<<2)
	a = m.M
	if E != 0 {
		h = E
		goto f
	}
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = Fn1228(m, an)
	a = m.M
g:
	q = 0
	goto b
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	j = 0
	t = h
v:
	F = Fn5127(m, b+8, b+4)
	a = m.M
	if F == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	G = j + 1
	if c != G {
		j = G
		t = t + 4
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if I == 0 {
		goto h
	}
	J = I
	u = H + 1
x:
	K = J & 255
	L = K + -32
	if 26 < uint32(L) {
		goto y
	}
	if int32(1)<<(uint(L)%32)&67112961 != 0 {
		goto i
	}
y:
	if K == 9 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aq, 16800391)
	a = m.M
	ag = c
z:
	ah = ag
	y = h
A:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aj
	if aj != 0 {
		goto j
	}
	Fn2323(m, z)
	a = m.M
j:
	ak = ah + -1
	if ak != 0 {
		ah = ak
		y = y + 4
		goto A
	}
B:
	if h == l0 {
		goto g
	}
	Fn2582(m, h)
	a = m.M
	goto g
w:
	n = b + 8
	O = b + 4
	o = j ^ -1 + c
	i = Fn2792(m, o)
	a = m.M
	if o < 1 {
		goto k
	}
	if i == 0 {
		goto C
	}
	P = o
	v = i + 16
D:
	ar = Fn4477(m)
	a = m.M
	Q = Fn5127(m, n, O)
	a = m.M
	Fn4456(m, ar)
	a = m.M
	if Q == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q
E:
	R = P + -1
	if R != 0 {
		P = R
		v = v + 4
		goto D
	}
k:
	if i == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	Z = 0
	if Y == Z {
		af = w
		goto l
	}
	aa = w
	ab = Y
F:
	ac = ab & 255
	ad = ac + -32
	if 26 < uint32(ad) {
		goto G
	}
	if int32(1)<<(uint(ad)%32)&67112961 != 0 {
		goto m
	}
G:
	if ac == 9 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, at, 16800391)
	a = m.M
H:
	if j == 0 {
		goto B
	}
	ag = j
	goto z
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	q = h
	goto b
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if N != 0 {
		J = N
		u = u + 1
		goto x
	}
	goto h
C:
	S = o
I:
	as = Fn4477(m)
	a = m.M
	p = Fn5127(m, n, O)
	a = m.M
	Fn4456(m, as)
	a = m.M
	if p == 0 {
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
	V = S + -1
	if V != 0 {
		S = V
		goto I
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 0
	goto H
n:
	af = x
	goto l
m:
	x = aa + 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ae != Z {
		aa = x
		ab = ae
		goto F
	}
	goto n
	goto n
}
func Fn5141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, b, u, av, y, d, K, aw, ax, ay, l, az, L, N, O, v int32
	var aA, z, e, P, aB, aC, aD, n, aE, Q, R, A, S, B, T, U int32
	var aF, C, f, V, aG, aH, aI, o, aJ, W, X, c, D, Y, Z, aK int32
	var E, g, aa, aL, aM, aN, p, aO, ab, ac, ad, ae, af, aP, F, h int32
	var ag, aQ, aR, aS, q, aT, ah, ai, w, aU, G, i, aj, aV, aW, aX int32
	var r, aY, ak, al, am, an, aZ, H, j, ao, a0, a1, a2, s, a3, ap int32
	var aq, x, a4, I, k, ar, a5, a6, a7, t, a8, as, at, J int32
	au = m.G0
	b = au - 64
	m.G0 = b
	if l0 != 0 {
		goto v
	}
	u = 0
	av = m.G0
	y = av - 16
	m.G0 = y
	d = Fn3246(m, u)
	a = m.M
	if d == u {
		goto a
	}
	if l1 == 0 {
		goto l
	}
	K = -1
	aw = Fn3261(m, d, l1, K)
	a = m.M
	if K < aw {
		goto w
	}
	Fn3248(m, d)
	a = m.M
a:
	m.G0 = y + 16
b:
	J = -1
m:
	m.G0 = b + 64
	return J
v:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch O {
	case 0:
		J = O
		goto m
	case 1:
		goto x
	default:
	}
	v = 0
	aA = m.G0
	z = aA - 16
	m.G0 = z
	e = Fn3246(m, v)
	a = m.M
	if e == v {
		goto c
	}
	if l1 == 0 {
		goto n
	}
	P = -1
	aB = Fn3261(m, e, l1, P)
	a = m.M
	if P < aB {
		goto y
	}
	Fn3248(m, e)
	a = m.M
c:
	m.G0 = z + 16
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = u
	ay = Fn3332(m, d, 16851973, u)
	a = m.M
	if -1 < ay {
		goto z
	}
	Fn3248(m, d)
	a = m.M
	goto a
w:
	ax = Fn3260(m, d, 17032206, 2)
	a = m.M
	if -1 < ax {
		goto l
	}
	Fn3248(m, d)
	a = m.M
	goto a
z:
	l = Fn3265(m, d)
	a = m.M
	if l == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4462(m, az, l)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto a
	}
	Fn2323(m, l)
	a = m.M
	goto a
x:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2))))
	S = A & 8
	if S == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if B == 0 {
		goto j
	}
	if B == 51315440 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 51315440
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	T = b + 48
	U = 0
	aF = m.G0
	C = aF - 16
	m.G0 = C
	f = Fn3246(m, U)
	a = m.M
	if f == U {
		goto d
	}
	if l1 == 0 {
		goto o
	}
	V = -1
	aG = Fn3261(m, f, l1, V)
	a = m.M
	if V < aG {
		goto A
	}
	Fn3248(m, f)
	a = m.M
d:
	m.G0 = C + 16
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = v
	aD = Fn3332(m, e, 16875356, v)
	a = m.M
	if -1 < aD {
		goto B
	}
	Fn3248(m, e)
	a = m.M
	goto c
y:
	aC = Fn3260(m, e, 17032206, 2)
	a = m.M
	if -1 < aC {
		goto n
	}
	Fn3248(m, e)
	a = m.M
	goto c
B:
	n = Fn3265(m, e)
	a = m.M
	if n == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4462(m, aE, n)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto c
	}
	Fn2323(m, n)
	a = m.M
	goto c
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if A&1 == 0 {
		goto C
	}
	if c == 0 {
		goto p
	}
	if uint32(c&-65536) < 51314689 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(c) >> 24)
	D = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = int32(uint32(c)>>(uint(D)%32)) & 255
	Y = b + D
	Z = 0
	aK = m.G0
	E = aK - D
	m.G0 = E
	g = Fn3246(m, Z)
	a = m.M
	if g == Z {
		goto e
	}
	if l1 == 0 {
		goto q
	}
	aa = -1
	aL = Fn3261(m, g, l1, aa)
	a = m.M
	if aa < aL {
		goto E
	}
	Fn3248(m, g)
	a = m.M
e:
	m.G0 = E + 16
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = T
	aI = Fn3332(m, f, 17004108, T)
	a = m.M
	if -1 < aI {
		goto F
	}
	Fn3248(m, f)
	a = m.M
	goto d
A:
	aH = Fn3260(m, f, 17032206, 2)
	a = m.M
	if -1 < aH {
		goto o
	}
	Fn3248(m, f)
	a = m.M
	goto d
F:
	o = Fn3265(m, f)
	a = m.M
	if o == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4462(m, aJ, o)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto d
	}
	Fn2323(m, o)
	a = m.M
	goto d
k:
	if A&6 != 4 {
		J = 0
		goto m
	}
	x = 0
	a4 = m.G0
	I = a4 - 16
	m.G0 = I
	k = Fn3246(m, x)
	a = m.M
	if k == x {
		goto f
	}
	if l1 == 0 {
		goto r
	}
	ar = -1
	a5 = Fn3261(m, k, l1, ar)
	a = m.M
	if ar < a5 {
		goto G
	}
	Fn3248(m, k)
	a = m.M
f:
	m.G0 = I + 16
	goto b
C:
	if c == 0 {
		goto k
	}
	if c&-65536 == 51314688 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(c) >> 24)
	am = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(c)>>(uint(am)%32)) & 255
	an = 0
	aZ = m.G0
	H = aZ - am
	m.G0 = H
	j = Fn3246(m, an)
	a = m.M
	if j == an {
		goto g
	}
	if l1 == 0 {
		goto s
	}
	ao = -1
	a0 = Fn3261(m, j, l1, ao)
	a = m.M
	if ao < a0 {
		goto H
	}
	Fn3248(m, j)
	a = m.M
g:
	m.G0 = H + 16
	goto b
p:
	if S == 0 {
		goto k
	}
	w = 0
	aU = m.G0
	G = aU - 16
	m.G0 = G
	i = Fn3246(m, w)
	a = m.M
	if i == w {
		goto h
	}
	if l1 == 0 {
		goto t
	}
	aj = -1
	aV = Fn3261(m, i, l1, aj)
	a = m.M
	if aj < aV {
		goto I
	}
	Fn3248(m, i)
	a = m.M
h:
	m.G0 = G + 16
	goto b
D:
	if 50462719 < uint32(c) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = int32(uint32(c) >> 24)
	ad = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = int32(uint32(c)>>(uint(ad)%32)) & 255
	ae = b + 32
	af = 0
	aP = m.G0
	F = aP - ad
	m.G0 = F
	h = Fn3246(m, af)
	a = m.M
	if h == af {
		goto i
	}
	if l1 == 0 {
		goto u
	}
	ag = -1
	aQ = Fn3261(m, h, l1, ag)
	a = m.M
	if ag < aQ {
		goto J
	}
	Fn3248(m, h)
	a = m.M
i:
	m.G0 = F + 16
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Y
	aN = Fn3332(m, g, 17015740, Y)
	a = m.M
	if -1 < aN {
		goto K
	}
	Fn3248(m, g)
	a = m.M
	goto e
E:
	aM = Fn3260(m, g, 17032206, 2)
	a = m.M
	if -1 < aM {
		goto q
	}
	Fn3248(m, g)
	a = m.M
	goto e
K:
	p = Fn3265(m, g)
	a = m.M
	if p == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4462(m, aO, p)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto e
	}
	Fn2323(m, p)
	a = m.M
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ae
	aS = Fn3332(m, h, 17015787, ae)
	a = m.M
	if -1 < aS {
		goto L
	}
	Fn3248(m, h)
	a = m.M
	goto i
J:
	aR = Fn3260(m, h, 17032206, 2)
	a = m.M
	if -1 < aR {
		goto u
	}
	Fn3248(m, h)
	a = m.M
	goto i
L:
	q = Fn3265(m, h)
	a = m.M
	if q == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4462(m, aT, q)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto i
	}
	Fn2323(m, q)
	a = m.M
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = w
	aX = Fn3332(m, i, 16967247, w)
	a = m.M
	if -1 < aX {
		goto M
	}
	Fn3248(m, i)
	a = m.M
	goto h
I:
	aW = Fn3260(m, i, 17032206, 2)
	a = m.M
	if -1 < aW {
		goto t
	}
	Fn3248(m, i)
	a = m.M
	goto h
M:
	r = Fn3265(m, i)
	a = m.M
	if r == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4462(m, aY, r)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto h
	}
	Fn2323(m, r)
	a = m.M
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = b
	a2 = Fn3332(m, j, 17015707, b)
	a = m.M
	if -1 < a2 {
		goto N
	}
	Fn3248(m, j)
	a = m.M
	goto g
H:
	a1 = Fn3260(m, j, 17032206, 2)
	a = m.M
	if -1 < a1 {
		goto s
	}
	Fn3248(m, j)
	a = m.M
	goto g
N:
	s = Fn3265(m, j)
	a = m.M
	if s == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4462(m, a3, s)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto g
	}
	Fn2323(m, s)
	a = m.M
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = x
	a7 = Fn3332(m, k, 16863772, x)
	a = m.M
	if -1 < a7 {
		goto O
	}
	Fn3248(m, k)
	a = m.M
	goto f
G:
	a6 = Fn3260(m, k, 17032206, 2)
	a = m.M
	if -1 < a6 {
		goto r
	}
	Fn3248(m, k)
	a = m.M
	goto f
O:
	t = Fn3265(m, k)
	a = m.M
	if t == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4462(m, a8, t)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto f
	}
	Fn2323(m, t)
	a = m.M
	goto f
}
func Fn5164(m *base.Module, l0 int32) {
	a := m.M
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, p, q, r, c, d, e, s, t, u, f, g, h int32
	var W, v, i, w, x, j, k, l, y, z, n, o, b, A, X, Y int32
	var Z, aa, ab int32
	_ = W
	if l0 != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[108]))
	Fn9580(m, B)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = C
	D = *(*int32)(unsafe.Add(a, _consts[102]))
	Fn9580(m, D)
	a = m.M
	E = 0
	*(*int32)(unsafe.Add(a, _consts[102])) = E
	F = *(*int32)(unsafe.Add(a, _consts[103]))
	Fn9580(m, F)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = G
	H = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn9580(m, H)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = I
	J = *(*int32)(unsafe.Add(a, _consts[105]))
	Fn9580(m, J)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = K
	L = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn9580(m, L)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = N
	O = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn9580(m, O)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = P
	Q = *(*int32)(unsafe.Add(a, _consts[107]))
	Fn9580(m, Q)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
g:
	return
f:
	R = *(*int32)(unsafe.Add(a, _consts[102]))
	Fn9580(m, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, _consts[103]))
	Fn9580(m, S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn9580(m, T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, _consts[105]))
	Fn9580(m, U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn9580(m, V)
	a = m.M
	p = 0
	q = 17276500
	r = Fn9555(m, q)
	a = m.M
	if 536870910 < uint32(r) {
		e = p
		goto b
	}
	c = r<<2 + 4
	d = Fn9577(m, c)
	a = m.M
	if d == 0 {
		e = p
		goto b
	}
	if c == 0 {
		goto h
	}
	base.MemoryCopy(m, d, q, c)
h:
	e = d
b:
	*(*int32)(unsafe.Add(a, _consts[102])) = e
	s = 0
	t = 17276500
	u = Fn9555(m, t)
	a = m.M
	if 536870910 < uint32(u) {
		h = s
		goto c
	}
	f = u<<2 + 4
	g = Fn9577(m, f)
	a = m.M
	if g == 0 {
		h = s
		goto c
	}
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, g, t, f)
i:
	h = g
c:
	*(*int32)(unsafe.Add(a, _consts[103])) = h
	W = 0
	v = *(*int32)(unsafe.Add(a, _consts[107]))
	if v != 0 {
		goto j
	}
	i = 17276500
k:
	w = 0
	x = Fn9555(m, i)
	a = m.M
	if 536870910 < uint32(x) {
		l = w
		goto d
	}
	j = x<<2 + 4
	k = Fn9577(m, j)
	a = m.M
	if k == 0 {
		l = w
		goto d
	}
	if j == 0 {
		goto l
	}
	base.MemoryCopy(m, k, i, j)
l:
	l = k
d:
	*(*int32)(unsafe.Add(a, _consts[104])) = l
	y = 0
	z = Fn9555(m, l0)
	a = m.M
	if 536870910 < uint32(z) {
		b = y
		goto e
	}
	n = z<<2 + 4
	o = Fn9577(m, n)
	a = m.M
	if o == 0 {
		b = y
		goto e
	}
	if n == 0 {
		goto m
	}
	base.MemoryCopy(m, o, l0, n)
m:
	b = o
e:
	*(*int32)(unsafe.Add(a, _consts[105])) = b
	A = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = A
	X = *(*int32)(unsafe.Add(a, _consts[102]))
	if X == A {
		goto a
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[103]))
	if Z == Y {
		goto a
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[104]))
	if ab == aa {
		goto a
	}
	if b != 0 {
		goto g
	}
a:
	Fn5245(m, 16875231, 16779072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	i = v
	goto k
}
func Fn5407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, ah, b, k, F, ai, G, aj, H, I, u, v, J, K, L, w int32
	var N, ak, O, x, y, P, al, z, am, l, d, an, ao, ap, aq, ar int32
	var f, Q, as, R, i, A, g, B, S, n, c, at, o, au, p, av int32
	var T, q, aw, C, h, U, V, W, X, D, Y, Z, aa, E, ab, ac int32
	var ax, j, ad, ae, ay, r, s, af, ag, az, aA, e int32
	_ = aA
	t = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l4))) = t
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = *(*int32)(unsafe.Add(a, uint32(k+84)))
	if F&268435456 == t {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ai | 2048
	G = Fn3380(m, l0, b+60)
	a = m.M
	if G == 0 {
		e = t
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = aj
	c = G
e:
	if c&3 == 0 {
		h = c
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if at != 0 {
		goto j
	}
	ad = c - c
k:
	if ad == n {
		e = c
		goto a
	}
	ae = 0
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ay, 16816769)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	if r == ae {
		e = ae
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = s
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = s
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		e = s
		goto a
	}
	Fn2323(m, r)
	a = m.M
	e = s
a:
	m.G0 = b + 64
	return e
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	az = *(*int32)(unsafe.Add(a, _consts[11]))
	aA = Fn4454(m, az, 16796429, b)
	a = m.M
	e = z
	goto a
i:
	if F&134217728 != 0 {
		H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
		n = H
		c = l0 + 16
		goto e
	}
	if k == 19573120 {
		goto m
	}
	I = 19573120
	u = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if u != 0 {
		goto n
	}
	v = k
o:
	if v != I {
		goto p
	}
	y = 1
h:
	if y == 0 {
		goto q
	}
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	al = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = P
	c = al
	goto e
q:
	z = 0
	am = Fn524(m, l0, b+16, z)
	a = m.M
	if am != 0 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if -1 < d {
		goto r
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ao, 16883995)
	a = m.M
	g = an
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	Fn519(m, b+16)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	if B == 0 {
		e = z
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(B+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	n = S
	c = B + 16
	goto e
f:
	y = x
	goto h
n:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if L < 1 {
		x = K
		goto f
	}
	w = u + 16
	N = L
s:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if ak == I {
		goto t
	}
	O = N + -1
	if O == 0 {
		x = K
		goto f
	}
	w = w + 4
	N = O
	goto s
u:
	x = 0
	goto f
p:
	J = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if J != 0 {
		v = J
		goto o
	}
	goto u
t:
	y = 1
	goto h
r:
	if l == 0 {
		goto v
	}
	if d == 1 {
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
		g = ap*24 + 19690980
		goto c
	}
v:
	if d == 0 {
		g = 19690960
		goto c
	}
	if !(uint32(d) < 2147483631) {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, ar, 16905618)
		a = m.M
		g = aq
		goto c
	}
	f = Fn2589(m, d+17)
	a = m.M
	if f == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	Q = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = Q + 1
x:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = d
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(f+d+16))) = uint8(as)
	i = f
y:
	if l == 0 {
		A = i
		goto g
	}
	if d == 0 {
		A = i
		goto g
	}
	base.MemoryCopy(m, i+16, l, d)
	g = i
	goto c
g:
	g = A
	goto c
w:
	R = Fn4493(m)
	a = m.M
	if R != 0 {
		i = R
		goto y
	}
	A = 0
	goto g
d:
	ad = j - c
	goto k
b:
	U = h + -5
	V = h + -4
z:
	W = 4
	X = U + W
	D = V + W
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	Z = -2139062144
	if (16843008-Y|Y)&Z == Z {
		U = X
		V = D
		goto z
	}
	aa = X
	E = D
A:
	ab = 1
	ac = aa + ab
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ax != 0 {
		aa = ac
		E = E + ab
		goto A
	}
	j = ac
	goto d
j:
	o = c + 1
	if o&3 == 0 {
		h = o
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if au == 0 {
		j = o
		goto d
	}
	p = c + 2
	if p&3 == 0 {
		h = p
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if av == 0 {
		j = p
		goto d
	}
	T = 3
	q = c + T
	if q&T == 0 {
		h = q
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aw == 0 {
		j = q
		goto d
	}
	C = c + 4
	if C&3 != 0 {
		j = C
		goto d
	}
	h = C
	goto b
}
func Fn5659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, f, ag, c, b, A, ah, B, ai, aj, C, ak, r, h, al, d int32
	var l, am, s, D, an, ao, ap, E, F, t, G, aq, ar, g, n, k int32
	var as, i, at, au, j, av, H, aw, I, ax, J, o, K, L, ay, az int32
	var N, aA, aB, u, O, aC, aD, P, Q, aE, R, S, aF, T, U, V int32
	var W, p, X, v, Y, Z, q, w, aa, ab, x, aG, ac, ad, ae, y int32
	var z, e int32
	_, _, _, _, _ = an, ao, aq, ar, aF
	af = m.G0
	f = af - 16
	m.G0 = f
	if l2 == 0 {
		c = l0
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	c = ag
g:
	if c != 0 {
		goto h
	}
	e = 0
a:
	m.G0 = f + 16
	return e
h:
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if l3 != 0 {
		goto i
	}
	A = 19619644
j:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	ah = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ah
	B = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B+85))))
	if ai&8 == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(B+28)))
	C = *(*int32)(unsafe.Add(a, uint32(c+aj)))
	if C != 0 {
		goto l
	}
k:
	ak = Fn889(m, b, c, f+4, 3, 0)
	a = m.M
	n = ak
m:
	if n != 0 {
		goto n
	}
	k = 0
	as = m.G0
	i = as - 16
	m.G0 = i
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	au = Fn5581(m, at, 16913276, k, k)
	a = m.M
	if au < k {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[111]))))
	if av == 4 {
		goto o
	}
	H = 0
	aw = Fn5066(m, j+114053, 1895, H)
	a = m.M
	if aw < H {
		goto d
	}
o:
	Fn5327(m, j)
	a = m.M
	I = b + 76
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = k
	J = b + 84
	o = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(b+8)))
	L = 0
	ay = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[112]))) = 0 - base.B2i32(ax != L) + ay
	*(*int32)(unsafe.Add(a, uint32(J))) = k
	az = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	if az != 0 {
		goto p
	}
	N = L
q:
	aA = Fn4952(m, 7, N)
	a = m.M
	if aA != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	if aB != 0 {
		goto r
	}
b:
	Fn5328(m, j)
	a = m.M
	if o == 0 {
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
	m.G0 = i + 16
	V = -1
	W = l1 + 16
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	if p == 0 {
		e = V
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		e = V
		goto a
	}
	v = -1
	Y = X + v
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y == 0 {
		y = v
		z = p
		goto e
	}
	e = v
	goto a
i:
	A = l3
	goto j
l:
	r = 0
	h = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, f+4, 3, r)
	a = m.M
	al = m.G0
	d = al - 64
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if h != 0 {
		goto s
	}
	if l == 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if am != 0 {
		g = 0
		goto c
	}
t:
	s = 0
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	if c == s {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	an = Fn4459(m, b, D, 16854222, d+16)
	a = m.M
	g = s
c:
	m.G0 = d + 64
	n = g
	goto m
s:
	if l == 0 {
		g = h
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ap == 0 {
		g = h
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto f
	}
	Fn2323(m, h)
	a = m.M
f:
	t = 0
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	if c == t {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c
	aq = Fn4489(m, b, G, 16794399, d+48)
	a = m.M
	g = t
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	ao = Fn4459(m, b, D, 16854176, d)
	a = m.M
	g = s
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	ar = Fn4489(m, b, G, 16794356, d+32)
	a = m.M
	g = t
	goto c
e:
	Fn2323(m, z)
	a = m.M
	e = y
	goto a
n:
	if n == 19619644 {
		goto w
	}
	Z = l1 + 16
	q = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = n
	w = 0
	if q == w {
		e = w
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		e = w
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	x = 0
	if ab == x {
		y = x
		z = q
		goto e
	}
	e = x
	goto a
p:
	N = 27823
	goto q
r:
	u = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if u == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(u+24)))
	if O == 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O+25))))
	if aC == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	Q = aD & -2
	aE = Fn4954(m, Q, 7, i+12)
	a = m.M
	if !(P <= aE) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if R&64 != 0 {
		goto b
	}
	S = R | 64
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = S
	aF = Fn4953(m, Q, 7, S)
	a = m.M
	goto b
w:
	aG = 0
	ac = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < ac {
		e = aG
		goto a
	}
	ad = 0
	ae = ac + -1
	*(*int32)(unsafe.Add(a, _consts[46])) = ae
	if ae != 0 {
		e = ad
		goto a
	}
	y = ad
	z = 19619644
	goto e
}
func Fn5666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, s, b, t, e, l, u, v, w, x, y, z, n, f, A, B int32
	var o, C, D, E, F, G, H, g, I, J, p, K, L, N, O, P int32
	var Q, R, S, h, q, T, j, U, i, r, V, k, W, X, c int32
	_, _, _ = H, Q, X
	d = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 40
	t = m.G0
	e = t - 16
	m.G0 = e
	if l1 == d {
		goto b
	}
	l = 4
	u = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if v&l == 0 {
		goto b
	}
	if l2 == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	x = *(*int32)(unsafe.Add(a, uint32(w+84)))
	if x&536870912 == 0 {
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b + 32
	y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	z = Fn4610(m, l1+16, y, l2, 0, 16963276, 19850236, e+12)
	a = m.M
	n = z
j:
	m.G0 = e + 16
	if n == 0 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if f == 0 {
		goto c
	}
	if f == 19619644 {
		goto c
	}
	if f != 0 {
		goto k
	}
	o = 0
l:
	if o != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	D = *(*int32)(unsafe.Add(a, uint32(C+4)))
	E = *(*int32)(unsafe.Add(a, uint32(D+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	H = Fn4454(m, G, 16823573, b)
	a = m.M
	c = F
a:
	m.G0 = b + 48
	return c
b:
	Fn4503(m, 16938006, 1435)
	a = m.M
	n = 0
	goto j
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if g == 0 {
		goto d
	}
	if g == 19619644 {
		goto d
	}
	if g != 0 {
		goto m
	}
	p = 0
n:
	if p != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = Fn4454(m, P, 16823612, b+16)
	a = m.M
	c = O
	goto a
k:
	A = *(*int32)(unsafe.Add(a, uint32(f+4)))
	B = *(*int32)(unsafe.Add(a, uint32(A+64)))
	o = base.B2i32(B != 0)
	goto l
d:
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	S = *(*int32)(unsafe.Add(a, uint32(R+132)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if h == 0 {
		goto g
	}
	if h == 19619644 {
		goto g
	}
	q = 0
	T = Fn4076(m, h)
	a = m.M
	if q <= T {
		goto e
	}
	c = q
	goto a
m:
	I = *(*int32)(unsafe.Add(a, uint32(g+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I+64)))
	p = base.B2i32(J != 0)
	goto n
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i == 0 {
		goto h
	}
	r = 19619644
	if i == r {
		goto h
	}
	V = Fn4074(m, i)
	a = m.M
	if V < 0 {
		goto f
	}
	c = r
	goto a
g:
	if h != 19619644 {
		goto e
	}
	j = 0
	U = Fn4076(m, j)
	a = m.M
	if U < j {
		c = j
		goto a
	}
	goto e
f:
	X = Fn4076(m, S)
	a = m.M
	c = 0
	goto a
h:
	k = 19619644
	if i != k {
		c = k
		goto a
	}
	W = Fn4074(m, 0)
	a = m.M
	if -1 < W {
		c = k
		goto a
	}
	goto f
	goto f
}
func Fn5802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, e, x, f, k, g, b, l, y, h, n, z, A, o, B int32
	var C, D, E, d, p, q, F, i, r, s, j, t, u, G, H, v int32
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	if e == w {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = x
	b = e
c:
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 8589934592
	l = 20
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b+l))) = y
	h = b + 24
	n = l0 + 4
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z & 1048575
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	o = int32(uint32(A)>>(uint(l)%32)) & 2047
	*(*int32)(unsafe.Add(a, uint32(l2))) = o + -1075
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1074
e:
	if l1 == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if C != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if D == 0 {
		goto g
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = E - l1
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	if -1075 < d {
		goto a
	}
	p = -1074
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	if 4294966190 < uint32(d) {
		i = p
		goto h
	}
	q = b + 24
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = F
	i = -1106
h:
	if i == d {
		goto a
	}
	r = b + 24
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	j = i - d
	t = int32(uint32(s) >> (uint(j) % 32))
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	u = b + 20
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = int32(int64(s<<(uint(32-j)%32)) | int64(int32(uint32(G)>>(uint(j)%32))))
	v = t
i:
	if v != 0 {
		goto j
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 1
j:
	return b
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	if 288 < uint32((f-c+-6224)>>3+4) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = f + 32
	g = f
l:
	*(*int64)(unsafe.Add(a, uint32(g+4))) = 8589934593
	b = g
	goto c
k:
	k = Fn2579(m, 32)
	a = m.M
	if k != 0 {
		g = k
		goto l
	}
	return 0
d:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B | 1048576
	goto e
a:
	H = *(*int32)(unsafe.Add(a, uint32(b+24)))
	v = H
	goto i
}
func Fn5822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var al, am, g, an, h, ao, C, i, ap, q, c, D, E, F, G, r int32
	var H, I, J, s, K, L, aq, e, N, ar, O, P, Q, as, j, at int32
	var k, au, R, l, av, t, d, S, T, U, V, u, W, X, Y, v int32
	var Z, aa, aw, f, ab, ac, ad, b, w, x, y, z, ae, af, ag, ah int32
	var n, A, B, ai, aj, ax, o, p, ak int32
	if l4 != 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, _consts[115]))
	if al < 1 {
		goto i
	}
	if l0&3 == 0 {
		c = l0
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if am != 0 {
		goto j
	}
	N = l0 - l0
k:
	ar = Fn3394(m, l0, N, l1, l2, l3, l5)
	a = m.M
	return ar
f:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if l2 == ak {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = (p - b) >> 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 0
e:
	return o
g:
	ax = Fn5818(m, l0, l1, l2, l3, l5)
	a = m.M
	o = ax
	goto e
i:
	O = *(*int32)(unsafe.Add(a, _consts[116]))
	if O != -1 {
		Q = O
		goto m
	}
	P = Fn5820(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[116])) = P
	Q = P
m:
	if Q == 0 {
		goto g
	}
	if l0&3 == 0 {
		d = l0
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if as != 0 {
		goto n
	}
	ab = l0 - l0
o:
	switch l5 + -1 {
	case 0:
		goto p
	case 1:
		ac = 0
		goto h
	default:
		o = -3
		goto e
	}
c:
	N = e - l0
	goto k
a:
	D = c + -5
	E = c + -4
q:
	F = 4
	G = D + F
	r = E + F
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = r
		goto q
	}
	J = G
	s = r
r:
	K = 1
	L = J + K
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aq != 0 {
		J = L
		s = s + K
		goto r
	}
	e = L
	goto c
j:
	g = l0 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if an == 0 {
		e = g
		goto c
	}
	h = l0 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ao == 0 {
		e = h
		goto c
	}
	C = 3
	i = l0 + C
	if i&C == 0 {
		c = i
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ap == 0 {
		e = i
		goto c
	}
	q = l0 + 4
	if q&3 != 0 {
		e = q
		goto c
	}
	c = q
	goto a
d:
	ab = f - l0
	goto o
b:
	S = d + -5
	T = d + -4
s:
	U = 4
	V = S + U
	u = T + U
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = u
		goto s
	}
	Y = V
	v = u
t:
	Z = 1
	aa = Y + Z
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aw != 0 {
		Y = aa
		v = v + Z
		goto t
	}
	f = aa
	goto d
n:
	j = l0 + 1
	if j&3 == 0 {
		d = j
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if at == 0 {
		f = j
		goto d
	}
	k = l0 + 2
	if k&3 == 0 {
		d = k
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if au == 0 {
		f = k
		goto d
	}
	R = 3
	l = l0 + R
	if l&R == 0 {
		d = l
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if av == 0 {
		f = l
		goto d
	}
	t = l0 + 4
	if t&3 != 0 {
		f = t
		goto d
	}
	d = t
	goto b
h:
	ad = ab + 1
	if uint32(ad) <= 536870911 {
		goto u
	}
	return -1
p:
	ac = 1
	goto h
u:
	b = Fn2575(m, ad<<2)
	a = m.M
	if b == 0 {
		o = -1
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w == 0 {
		p = b
		goto f
	}
	if ac != 0 {
		goto v
	}
	x = l0 + 1
	y = b
	z = w
w:
	ae = z & 255
	if base.I32_extend8_s(z) < 0 {
		goto x
	}
	af = ae
y:
	*(*int32)(unsafe.Add(a, uint32(y))) = af
	ag = y + 4
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ah != 0 {
		x = x + 1
		y = ag
		z = ah
		goto w
	}
	p = ag
	goto f
v:
	n = 0
	A = b
	B = w
z:
	if base.I32_extend8_s(B) < 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = B & 255
	ai = A + 4
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1+n))))
	if aj == 0 {
		p = ai
		goto f
	}
	n = n + 1
	A = ai
	B = aj
	goto z
x:
	af = ae | 56320
	goto y
A:
	Fn2578(m, b)
	a = m.M
	if l2 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
B:
	if l3 == 0 {
		o = -2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16838319
	return -2
}
func Fn5943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, af, b, S, ag, g, T, ah, ai, aj, ak, al, am, U, e, an int32
	var y, h, z, A, B, i, V, j, k, c, C, l, D, E, F, n int32
	var W, o, p, G, q, H, I, J, r, X, s, t, K, u, L, N int32
	var O, v, Y, w, x, ao, Z, ap, aq, ar, as, aa, f, P, ab, ac int32
	var at, au, av, d int32
	var ad, ae, Q int64
	_ = av
	R = 0
	af = m.G0
	b = af - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 60
	S = 16
	ag = m.G0
	g = ag - S
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b + S
	T = 4
	ah = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+87))))
	if ai&T != 0 {
		goto i
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ak, 16900702)
	a = m.M
	U = aj
j:
	m.G0 = g + 16
	if U == 0 {
		d = R
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if e == 0 {
		goto f
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if an == 0 {
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h == 0 {
		j = y
		k = h
		goto b
	}
	if h != y&255 {
		j = y
		k = h
		goto b
	}
	z = e + 1
	A = 16792124
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if i == 0 {
		j = B
		k = i
		goto b
	}
	V = 1
	if i == B&255 {
		z = z + V
		A = A + V
		goto k
	}
	j = B
	k = i
b:
	if k-j&255 != 0 {
		c = e
		goto l
	}
f:
	c = 16927066
l:
	C = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 0 {
		o = C
		p = l
		goto c
	}
	if l != C&255 {
		o = C
		p = l
		goto c
	}
	D = c + 1
	E = 16927067
m:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if n == 0 {
		o = F
		p = n
		goto c
	}
	W = 1
	if n == F&255 {
		D = D + W
		E = E + W
		goto m
	}
	o = F
	p = n
c:
	if p-o&255 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ad = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
g:
	if l2 == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ao < 1 {
		goto h
	}
	Z = 32
	ap = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if aq&Z != 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, ar, 16926694)
	a = m.M
	aa = -1
p:
	if aa < 0 {
		d = 0
		goto a
	}
h:
	f = Fn4928(m, b+32)
	a = m.M
	if f != 0 {
		goto q
	}
	d = 0
a:
	m.G0 = b + 64
	return d
i:
	al = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	am = Fn4600(m, l1, l1+16, al, 16881067, g+12, 0)
	a = m.M
	U = am
	goto j
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	av = Fn4454(m, au, 17027274, b)
	a = m.M
	d = at
	goto a
n:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if q == 0 {
		s = G
		t = q
		goto d
	}
	if q != G&255 {
		s = G
		t = q
		goto d
	}
	H = c + 1
	I = 16780760
s:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if r == 0 {
		s = J
		t = r
		goto d
	}
	X = 1
	if r == J&255 {
		H = H + X
		I = I + X
		goto s
	}
	s = J
	t = r
d:
	if t-s&255 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1
		ae = 4294967297
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if u == 0 {
		w = K
		x = u
		goto e
	}
	if u != K&255 {
		w = K
		x = u
		goto e
	}
	L = c + 1
	N = 16778146
t:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if v == 0 {
		w = O
		x = v
		goto e
	}
	Y = 1
	if v == O&255 {
		L = L + Y
		N = N + Y
		goto t
	}
	w = O
	x = v
e:
	if x-w&255 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	goto g
o:
	as = Fn4930(m, l2, b+Z, 1)
	a = m.M
	aa = as
	goto p
q:
	P = Fn2315(m, f)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		d = P
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		d = P
		goto a
	}
	Fn2323(m, f)
	a = m.M
	d = P
	goto a
}
func Fn5945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, d, P, Q, n, h, t, o, u, v, R, w, p, e, x, S int32
	var y, f, z, A, T, U, V, W, X, Y, Z, aa, ab, ac, q, B int32
	var ad, C, D, i, E, j, ae, k, af, F, ag, ah, ai, aj, g, b int32
	var ak, r, s, al, am, G, H, an, ao, ap, aq, I, ar, as, at, J int32
	var au, K, av, L, N, aw, c int32
	var l, ax int64
	_, _, _, _, _, _, _, _, _, _, _ = X, ab, ac, ad, ae, af, aj, an, ao, as, aw
	O = m.G0
	d = O - 32
	m.G0 = d
	if l3 == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	n = P + l2
c:
	h = 0
	t = 1
	o = Fn4625(m, l1, l2, h, l3, 19854836, t, t, h, h, d+24)
	a = m.M
	if o == h {
		c = h
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	if n == 1 {
		p = 0
		e = u
		goto d
	}
	v = 0
	R = *(*int32)(unsafe.Add(a, uint32(o+4)))
	w = Fn2345(m, R)
	a = m.M
	if w < v {
		c = v
		goto a
	}
	p = w
	e = u
d:
	if e != 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if x != 0 {
		goto j
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 32
	return c
h:
	if l1 == 0 {
		n = l2
		goto c
	}
	if l2 != 1 {
		n = l2
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = 0
	e = Q
	goto d
e:
	if p == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b+3664)))
	if ak != 5 {
		goto l
	}
k:
	r = 0
	if b == r {
		c = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if s != 0 {
		goto m
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	S = m.G0
	y = 48
	f = S - y
	m.G0 = f
	z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	A = *(*int32)(unsafe.Add(a, uint32(z+y)))
	if A == 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(A+132)))
	if T != 0 {
		goto o
	}
n:
	U = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = Fn4454(m, W, 16831349, f)
	a = m.M
	g = V
b:
	m.G0 = f + 48
	if g != 0 {
		b = g
		goto e
	}
	c = 0
	goto a
j:
	b = x
	goto e
o:
	l = Fn1813(m, e)
	a = m.M
	if l != -1 {
		goto p
	}
	Y = Fn4469(m)
	a = m.M
	if Y == 0 {
		goto f
	}
	g = 0
	goto b
q:
	ac = 920
	q = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if q != 0 {
		goto r
	}
	B = 1
s:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(B)
	if q == 0 {
		goto t
	}
	ad = Fn5057(m, 19666088, -1, 0)
	a = m.M
t:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[122]))
	if D == C {
		j = C
		goto g
	}
	i = D
u:
	ax = *(*int64)(unsafe.Add(a, uint32(i+3648)))
	if l != ax {
		goto v
	}
	j = i
g:
	ae = 920
	k = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	af = base.B2i32(k == 1)
	if k == 1 {
		goto w
	}
	F = k
x:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(F)
	if k == 1 {
		goto y
	}
	Fn5083(m, 19666088)
	a = m.M
y:
	if j != 0 {
		g = j
		goto b
	}
	ag = Fn4469(m)
	a = m.M
	if ag == 0 {
		goto z
	}
	g = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = Fn4454(m, aa, 16959368, f+16)
	a = m.M
	g = Z
	goto b
p:
	if -1 < l {
		goto q
	}
	goto f
r:
	B = q
	goto s
A:
	j = 0
	goto g
v:
	E = *(*int32)(unsafe.Add(a, uint32(i+3644)))
	if E != 0 {
		i = E
		goto u
	}
	goto A
w:
	F = 0
	goto x
z:
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = l
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[123]))
	aj = Fn4454(m, ai, 16922122, f+32)
	a = m.M
	g = ah
	goto b
B:
	ap = *(*int32)(unsafe.Add(a, uint32(b+3704)))
	if ap != 0 {
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, _consts[124]))
	if b != aq {
		goto D
	}
C:
	I = 0
	ar = *(*int32)(unsafe.Add(a, _consts[125]))
	as = Fn4454(m, ar, 16879840, I)
	a = m.M
	c = I
	goto a
l:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[125]))
	if e != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 16779602
	an = Fn4454(m, H, 16841643, d)
	a = m.M
	c = G
	goto a
m:
	if s == 0 {
		c = r
		goto a
	}
	if b != s {
		goto B
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[125]))
	Fn4467(m, am, 16841604)
	a = m.M
	c = al
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16779602
	ao = Fn4454(m, H, 16960397, d+16)
	a = m.M
	c = G
	goto a
D:
	at = Fn5287(m, b)
	a = m.M
	if at != 0 {
		goto F
	}
	Fn5279(m, b)
	a = m.M
G:
	c = 19619644
	goto a
F:
	J = Fn5331(m)
	a = m.M
	au = Fn5320(m, J)
	a = m.M
	if au != b {
		goto H
	}
	L = 0
	N = J
I:
	Fn5243(m, N)
	a = m.M
	aw = Fn5332(m, L)
	a = m.M
	goto G
J:
	av = Fn5332(m, K)
	a = m.M
	L = av
	N = K
	goto I
H:
	K = Fn5300(m, b, 2)
	a = m.M
	goto J
}
func Fn5951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, b, Q, R, q, i, w, r, x, y, S, z, s, d, A, B int32
	var T, C, e, D, E, U, V, W, X, Y, Z, aa, ab, ac, ad, t int32
	var F, ae, G, H, l, I, n, af, o, ag, J, ah, ai, aj, ak, f int32
	var j, al, u, K, am, an, g, ao, L, h, k, v, N, O, c int32
	var p, ap int64
	_, _, _, _, _, _, _, _, _ = Y, ac, ad, ae, af, ag, ak, am, an
	P = m.G0
	b = P - 64
	m.G0 = b
	if l3 == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	q = Q + l2
c:
	i = 0
	w = 1
	r = Fn4625(m, l1, l2, i, l3, 19855060, w, w, i, i, b+28)
	a = m.M
	if r == i {
		c = i
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if q == 1 {
		s = 0
		d = x
		goto d
	}
	y = 0
	S = *(*int32)(unsafe.Add(a, uint32(r+4)))
	z = Fn2345(m, S)
	a = m.M
	if z < y {
		c = y
		goto a
	}
	s = z
	d = x
d:
	A = base.B2i32(d == 19619644) | base.B2i32(d == 0)
	if A != 1 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	if B != 0 {
		goto j
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 64
	return c
h:
	if l1 == 0 {
		q = l2
		goto c
	}
	if l2 != 1 {
		q = l2
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = 0
	d = R
	goto d
e:
	if s == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(j+3664)))
	if al != 5 {
		goto l
	}
k:
	if j != 0 {
		goto m
	}
	c = 0
	goto a
i:
	T = m.G0
	C = 48
	e = T - C
	m.G0 = e
	D = *(*int32)(unsafe.Add(a, uint32(d+4)))
	E = *(*int32)(unsafe.Add(a, uint32(D+C)))
	if E == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(E+132)))
	if U != 0 {
		goto o
	}
n:
	V = *(*int32)(unsafe.Add(a, uint32(D+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = Fn4454(m, X, 16831349, e)
	a = m.M
	f = W
b:
	m.G0 = e + 48
	if f != 0 {
		j = f
		goto e
	}
	c = 0
	goto a
j:
	j = B
	goto e
o:
	p = Fn1813(m, d)
	a = m.M
	if p != -1 {
		goto p
	}
	Z = Fn4469(m)
	a = m.M
	if Z == 0 {
		goto f
	}
	f = 0
	goto b
q:
	ad = 920
	t = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if t != 0 {
		goto r
	}
	F = 1
s:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(F)
	if t == 0 {
		goto t
	}
	ae = Fn5057(m, 19666088, -1, 0)
	a = m.M
t:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[122]))
	if H == G {
		n = G
		goto g
	}
	l = H
u:
	ap = *(*int64)(unsafe.Add(a, uint32(l+3648)))
	if p != ap {
		goto v
	}
	n = l
g:
	af = 920
	o = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	ag = base.B2i32(o == 1)
	if o == 1 {
		goto w
	}
	J = o
x:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(J)
	if o == 1 {
		goto y
	}
	Fn5083(m, 19666088)
	a = m.M
y:
	if n != 0 {
		f = n
		goto b
	}
	ah = Fn4469(m)
	a = m.M
	if ah == 0 {
		goto z
	}
	f = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = Fn4454(m, ab, 16959368, e+16)
	a = m.M
	f = aa
	goto b
p:
	if -1 < p {
		goto q
	}
	goto f
r:
	F = t
	goto s
A:
	n = 0
	goto g
v:
	I = *(*int32)(unsafe.Add(a, uint32(l+3644)))
	if I != 0 {
		l = I
		goto u
	}
	goto A
w:
	J = 0
	goto x
z:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = p
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[123]))
	ak = Fn4454(m, aj, 16922122, e+32)
	a = m.M
	f = ai
	goto b
m:
	g = b + 36
	ao = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if ao != 0 {
		goto B
	}
	L = 1
C:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = L
	h = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = h & 256
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h & 2048
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h & 1024
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h & 65536
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h & 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = h & 32
	k = Fn4928(m, b+36)
	a = m.M
	if k == 0 {
		c = 0
		goto a
	}
	v = Fn2315(m, k)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		c = v
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		c = v
		goto a
	}
	Fn2323(m, k)
	a = m.M
	c = v
	goto a
l:
	u = 0
	K = *(*int32)(unsafe.Add(a, _consts[125]))
	if A != u {
		*(*int32)(unsafe.Add(a, uint32(b))) = 16881995
		am = Fn4454(m, K, 16841643, b)
		a = m.M
		c = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16881995
	an = Fn4454(m, K, 16960397, b+16)
	a = m.M
	c = u
	goto a
B:
	L = 2
	goto C
}
func Fn5953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, c, W, s, j, x, k, t, X, h, y, i, Y, Z, aa, e int32
	var ab, ac, ad, z, ae, A, af, B, u, v, ag, f, o, ah, b, ai int32
	var C, l, aj, ak, D, E, al, F, G, am, an, ao, d, ap, H, I int32
	var aq, J, ar, n, p, K, L, q, N, O, P, r, Q, R, S, T int32
	var as, at, au, U, g int32
	var w int64
	_, _, _, _, _, _ = ae, al, am, an, ao, at
	V = m.G0
	c = V - 48
	m.G0 = c
	if l3 == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	s = W + l2
f:
	j = 0
	x = Fn4625(m, l1, l2, j, l3, 19855216, 2, 3, j, j, c)
	a = m.M
	if x == j {
		g = j
		goto a
	}
	k = x
	t = s
i:
	X = *(*int32)(unsafe.Add(a, uint32(k+4)))
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	y = 0
	if t == 2 {
		u = y
		v = y
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if i == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+87))))
	if Z&32 != 0 {
		goto j
	}
	aa = m.G0
	e = aa - 16
	m.G0 = e
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	if i != 19619644 {
		goto k
	}
	z = 16896318
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16795654
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17028745
	*(*int32)(unsafe.Add(a, uint32(e))) = 16936750
	ae = Fn4454(m, ab, 16823403, e)
	a = m.M
	m.G0 = e + 16
	g = 0
a:
	m.G0 = c + 48
	return g
h:
	if l1 == 0 {
		s = l2
		goto f
	}
	if l2&-2 != 2 {
		s = l2
		goto f
	}
	k = l1
	t = l2
	goto i
c:
	ag = 0
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	o = 16839860
	ah = m.G0
	b = ah - 64
	m.G0 = b
	if h != 0 {
		goto m
	}
	ai = Fn5303(m)
	a = m.M
	l = ai
n:
	aj = Fn5287(m, l)
	a = m.M
	if aj == 0 {
		goto o
	}
	if v == 0 {
		d = l
		goto b
	}
	ak = Fn5288(m, l)
	a = m.M
	if ak == 5 {
		d = l
		goto b
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[125]))
	if h != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	al = Fn4454(m, E, 16841643, b)
	a = m.M
	d = D
b:
	m.G0 = b + 64
	if d == 0 {
		g = ag
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	ap = Fn4391(m, f, X, 0, c+24)
	a = m.M
	if -1 < ap {
		goto q
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if I != -5524 {
		goto r
	}
	Fn4479(m)
	a = m.M
	J = 0
s:
	ar = Fn4473(m, f, J)
	a = m.M
	if ar == 0 {
		N = -1
		goto t
	}
	n = Fn4461(m, f)
	a = m.M
	p = Fn1184(m, n)
	a = m.M
	if p != 0 {
		goto u
	}
	q = n
d:
	Fn4451(m, f, q)
	a = m.M
	N = 0
t:
	if -1 < N {
		g = H
		goto a
	}
	O = 0
	P = f + 88
	r = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	if r == O {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	if R != 0 {
		goto e
	}
	Fn2323(m, r)
	a = m.M
e:
	g = H
	goto a
g:
	A = 0
	af = *(*int32)(unsafe.Add(a, uint32(k+12)))
	B = Fn2345(m, af)
	a = m.M
	if B < A {
		g = A
		goto a
	}
	u = i
	v = B
	goto c
j:
	if t != 3 {
		goto g
	}
	u = i
	v = 0
	goto c
k:
	ac = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	z = ad
	goto l
m:
	C = Fn5305(m, h)
	a = m.M
	if C != 0 {
		l = C
		goto n
	}
	d = 0
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	ao = Fn4454(m, E, 16960397, b+16)
	a = m.M
	d = D
	goto b
o:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[125]))
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
		am = Fn4454(m, G, 17003731, b+32)
		a = m.M
		d = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	an = Fn4454(m, G, 17003773, b+48)
	a = m.M
	d = F
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	S = c + 24
	T = 0
	as = Fn5954(m, f, d, S, T, u, c+16)
	a = m.M
	at = Fn4383(m, S, T)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if as < 0 {
		goto v
	}
	U = 19619644
w:
	g = U
	goto a
r:
	aq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[127])))
	J = aq
	goto s
u:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		q = p
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		q = p
		goto d
	}
	Fn2323(m, n)
	a = m.M
	q = p
	goto d
v:
	U = au
	goto w
}
func Fn5958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, n, L, o, i, s, t, k, u, v, e, N, O, P, f, Q int32
	var R, S, w, T, g, x, U, y, z, l, V, b, W, A, j, X int32
	var Y, B, C, Z, D, E, aa, ab, ac, d, p, q, ad, ae, af, r int32
	var ag, ah, h, ai, F, aj, G, ak, H, al, I, am, J, an, ao, c int32
	_, _, _, _, _, _ = T, Z, aa, ab, ac, ai
	K = m.G0
	n = K - 16
	m.G0 = n
	if l3 == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	o = L + l2
d:
	i = 0
	s = 2
	t = Fn4625(m, l1, l2, i, l3, 19855556, s, s, i, i, n+4)
	a = m.M
	if t == i {
		c = i
		goto a
	}
	k = t
	u = o
f:
	v = 4
	e = *(*int32)(unsafe.Add(a, uint32(k+v)))
	N = *(*int32)(unsafe.Add(a, uint32(e+v)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&32 != 0 {
		goto g
	}
	P = m.G0
	f = P - 16
	m.G0 = f
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	if e != 19619644 {
		goto h
	}
	w = 16896318
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16795654
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17022865
	*(*int32)(unsafe.Add(a, uint32(f))) = 16807353
	T = Fn4454(m, Q, 16823403, f)
	a = m.M
	m.G0 = f + 16
	c = 0
a:
	m.G0 = n + 16
	return c
e:
	if l1 == 0 {
		o = l2
		goto d
	}
	if l2 != 2 {
		o = l2
		goto d
	}
	k = l1
	u = 2
	goto f
g:
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == 2 {
		z = 0
		goto j
	}
	x = 0
	U = *(*int32)(unsafe.Add(a, uint32(k+8)))
	y = Fn2345(m, U)
	a = m.M
	if y < x {
		c = x
		goto a
	}
	z = y
j:
	l = 16839874
	V = m.G0
	b = V - 64
	m.G0 = b
	if g != 0 {
		goto k
	}
	W = Fn5303(m)
	a = m.M
	j = W
l:
	X = Fn5287(m, j)
	a = m.M
	if X == 0 {
		goto m
	}
	if z == 0 {
		d = j
		goto b
	}
	Y = Fn5288(m, j)
	a = m.M
	if Y == 5 {
		d = j
		goto b
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[125]))
	if g != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	Z = Fn4454(m, C, 16841643, b)
	a = m.M
	d = B
b:
	m.G0 = b + 64
	if d == 0 {
		c = 0
		goto a
	}
	p = 0
	if e == p {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if q == 19614240 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if ad&536870912 != 0 {
		goto c
	}
	ae = Fn2866(m, q, 19614240)
	a = m.M
	if ae != 0 {
		goto c
	}
o:
	Fn4503(m, 16937485, 4611)
	a = m.M
	r = -1
p:
	if r < 0 {
		c = p
		goto a
	}
	if r != 0 {
		goto q
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ah, 16795291)
	a = m.M
	c = ag
	goto a
h:
	R = *(*int32)(unsafe.Add(a, uint32(e+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+12)))
	w = S
	goto i
k:
	A = Fn5305(m, g)
	a = m.M
	if A != 0 {
		j = A
		goto l
	}
	d = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	ac = Fn4454(m, C, 16960397, b+16)
	a = m.M
	d = B
	goto b
m:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[125]))
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
		aa = Fn4454(m, E, 17003731, b+32)
		a = m.M
		d = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	ab = Fn4454(m, E, 17003773, b+48)
	a = m.M
	d = D
	goto b
c:
	af = *(*int32)(unsafe.Add(a, uint32(e+8)))
	r = af
	goto p
q:
	h = Fn2576(m, 1, 32)
	a = m.M
	if h != 0 {
		goto r
	}
	ai = Fn4493(m)
	a = m.M
r:
	if h == 0 {
		c = p
		goto a
	}
	F = 0
	aj = Fn4410(m, h, d, e, F)
	a = m.M
	if !(-1 < aj) {
		Fn2578(m, h)
		a = m.M
		c = F
		goto a
	}
	G = 0
	ak = Fn4425(m, h, G, G)
	a = m.M
	Fn2578(m, h)
	a = m.M
	if !(ak <= -1) {
		c = 19619644
		goto a
	}
	H = 0
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if I == H {
		J = H
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = am
s:
	if J != 0 {
		c = 0
		goto a
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn4467(m, ao, 16838466)
	a = m.M
	c = an
	goto a
}
func Fn5988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, d, f, K, L, N, g, ae, af, b, O, k, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, l, at, au, av, P, n, Q int32
	var aw, y, o, ax, R, c, ay, p, az, z, q, aA, S, T, aB, aC int32
	var aD, aE, A, B, C, r, aF, U, aG, h, aH, aI, s, aJ, V, aK int32
	var D, E, aL, aM, t, u, aN, aO, i, aP, W, v, F, X, Y, G int32
	var w, H, j, x int32
	var aQ, aR, I, Z, aS, e, aa, ab, J, ac int64
	_, _, _, _, _, _, _, _, _, _, _ = al, an, as, au, ax, aA, aC, aF, aH, aJ, aP
	ad = m.G0
	d = ad - 32
	m.G0 = d
	if l1 == 0 {
		goto d
	}
	if l2 != 1 {
		goto d
	}
	if l3 == 0 {
		N = l1
		goto h
	}
d:
	f = 0
	K = 1
	L = Fn4625(m, l1, l2, f, l3, 19856744, K, K, f, f, d+12)
	a = m.M
	if L == f {
		x = f
		goto b
	}
	N = L
h:
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	ae = 0
	aQ = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aR
	af = m.G0
	b = af - 64
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if O != 0 {
		goto i
	}
	k = 16972970
j:
	ag = Fn575(m, g)
	a = m.M
	if ag == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	I = Fn1816(m, g, b+60)
	a = m.M
	if I != -1 {
		goto l
	}
	ah = Fn4469(m)
	a = m.M
	if ah != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai != 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9223372036854775807
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[13]))
	al = Fn4454(m, ak, 16959614, b+16)
	a = m.M
	l = aj
c:
	m.G0 = b + 64
	if l == 0 {
		x = ae
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(d)+24))
	at = *(*int32)(unsafe.Add(a, _consts[130]))
	au = Fn5057(m, at, -1, 0)
	a = m.M
	av = 0
	P = *(*int32)(unsafe.Add(a, _consts[131]))
	if P == av {
		goto m
	}
	n = P
n:
	aS = *(*int64)(unsafe.Add(a, uint32(n+8)))
	if aS == Z {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if Q != 0 {
		n = Q
		goto n
	}
m:
	aw = 0
	y = *(*int32)(unsafe.Add(a, _consts[130]))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ax = base.B2i32(o == 1)
	if o == 1 {
		goto p
	}
	R = o
q:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(R)
	if o == 1 {
		goto r
	}
	Fn5083(m, y)
	a = m.M
r:
	D = -14
	E = -1
g:
	aL = Fn5977(m, D, l0, Z)
	a = m.M
	if aL != 0 {
		x = 0
		goto b
	}
	e = base.I64_extend_i32_s(E)
	if 1029 < uint64(e+5) {
		goto s
	}
	j = base.I32_wrap_i64(e)<<4 + 19674560
a:
	x = j
b:
	m.G0 = d + 32
	return x
i:
	k = O
	goto j
k:
	ao = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	as = Fn4454(m, ar, 16831319, b)
	a = m.M
	l = aq
	goto c
t:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = I
	l = 1
	goto c
e:
	l = 0
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	an = Fn4454(m, am, 16959330, b+48)
	a = m.M
	goto e
l:
	if -1 < I {
		goto t
	}
	goto f
o:
	c = *(*int32)(unsafe.Add(a, uint32(n+20)))
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + p
	az = 0
	z = *(*int32)(unsafe.Add(a, _consts[130]))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aA = base.B2i32(q == p)
	if q == p {
		goto u
	}
	S = q
v:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(S)
	if q == p {
		goto w
	}
	Fn5083(m, z)
	a = m.M
w:
	T = c + 4
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	aC = Fn5057(m, aB, -1, 0)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aD != 0 {
		goto x
	}
	A = -14
	B = -1
y:
	C = *(*int32)(unsafe.Add(a, uint32(T)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aF = base.B2i32(r == 1)
	if r == 1 {
		goto z
	}
	U = r
A:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(U)
	if r == 1 {
		goto B
	}
	Fn5083(m, C)
	a = m.M
B:
	aG = 0
	h = *(*int32)(unsafe.Add(a, _consts[130]))
	if h == aG {
		goto C
	}
	aH = Fn5057(m, h, -1, 0)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + -1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aJ = base.B2i32(s == 1)
	if s == 1 {
		goto D
	}
	V = s
E:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(V)
	if s == 1 {
		goto F
	}
	Fn5083(m, h)
	a = m.M
F:
	D = A
	E = B
	goto g
p:
	R = aw
	goto q
u:
	S = az
	goto v
x:
	aE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	A = 0
	B = aE
	goto y
z:
	U = 0
	goto A
C:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + -1
	D = A
	E = B
	goto g
D:
	V = 0
	goto E
s:
	if 2147483646 < uint64(e+1073741823) {
		goto G
	}
	aM = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[31])))
	if u == aM {
		goto H
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[31]))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32]))) = aO + -1
	Fn2386(m, u)
	a = m.M
	v = u
I:
	F = base.I32_wrap_i64(e)
	X = F >> 31
	*(*int32)(unsafe.Add(a, uint32(v+12))) = F ^ X - X
	Y = 8
	*(*int32)(unsafe.Add(a, uint32(v+Y))) = int32(uint32(F)>>30)&2 | Y
	j = v
	goto a
G:
	aa = e >> 63
	ab = e ^ aa - aa
	if uint64(ab) < 1152921504606846976 {
		goto J
	}
	G = 3
K:
	w = Fn1781(m, G)
	a = m.M
	if w != 0 {
		goto L
	}
	j = 0
	goto a
H:
	i = Fn2589(m, 16)
	a = m.M
	if i == 0 {
		aP = Fn4493(m)
		a = m.M
		j = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19610276
	W = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = W + 1
M:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	v = i
	goto I
L:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = G<<3 | base.I32_wrap_i64(int64(uint64(e)>>62))&2
	H = w + 12
	J = ab
N:
	*(*int32)(unsafe.Add(a, uint32(H))) = base.I32_wrap_i64(J) & 1073741823
	ac = int64(uint64(J) >> 30)
	if ac != 0 {
		H = H + 4
		J = ac
		goto N
	}
	j = w
	goto a
J:
	G = 2
	goto K
}
func Fn5991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, e, g, H, I, J, h, ab, ac, b, K, l, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, n, aq, ar, as, L, o, N int32
	var at, y, p, au, O, d, av, q, aw, z, r, ax, P, Q, ay, az int32
	var aA, aB, A, B, C, s, aC, R, aD, i, aE, aF, t, aG, S, aH int32
	var D, c, aI, aJ, u, v, aK, aL, j, aM, T, w, U, V, f, aN int32
	var W, X, E, F, Y, k, x int32
	var aO, aP, G, Z, aQ int64
	_, _, _, _, _, _, _, _, _, _, _, _ = ai, ak, ap, ar, au, ax, az, aC, aE, aG, aM, aN
	aa = m.G0
	e = aa - 32
	m.G0 = e
	if l1 == 0 {
		goto d
	}
	if l2 != 1 {
		goto d
	}
	if l3 == 0 {
		J = l1
		goto h
	}
d:
	g = 0
	H = 1
	I = Fn4625(m, l1, l2, g, l3, 19856960, H, H, g, g, e+12)
	a = m.M
	if I == g {
		x = g
		goto b
	}
	J = I
h:
	h = *(*int32)(unsafe.Add(a, uint32(J)))
	ab = 0
	aO = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aP
	ac = m.G0
	b = ac - 64
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if K != 0 {
		goto i
	}
	l = 16972970
j:
	ad = Fn575(m, h)
	a = m.M
	if ad == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	G = Fn1816(m, h, b+60)
	a = m.M
	if G != -1 {
		goto l
	}
	ae = Fn4469(m)
	a = m.M
	if ae != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af != 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9223372036854775807
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[13]))
	ai = Fn4454(m, ah, 16959614, b+16)
	a = m.M
	n = ag
c:
	m.G0 = b + 64
	if n == 0 {
		x = ab
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(e)+24))
	aq = *(*int32)(unsafe.Add(a, _consts[130]))
	ar = Fn5057(m, aq, -1, 0)
	a = m.M
	as = 0
	L = *(*int32)(unsafe.Add(a, _consts[131]))
	if L == as {
		goto m
	}
	o = L
n:
	aQ = *(*int64)(unsafe.Add(a, uint32(o+8)))
	if aQ == Z {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if N != 0 {
		o = N
		goto n
	}
m:
	at = 0
	y = *(*int32)(unsafe.Add(a, _consts[130]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	au = base.B2i32(p == 1)
	if p == 1 {
		goto p
	}
	O = p
q:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(O)
	if p == 1 {
		goto r
	}
	Fn5083(m, y)
	a = m.M
r:
	D = -14
	c = -1
g:
	aI = Fn5977(m, D, l0, Z)
	a = m.M
	if aI != 0 {
		x = 0
		goto b
	}
	if 1029 < uint32(c+5) {
		goto s
	}
	k = c<<4 + 19674560
a:
	x = k
b:
	m.G0 = e + 32
	return x
i:
	l = K
	goto j
k:
	al = *(*int32)(unsafe.Add(a, uint32(h+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	ap = Fn4454(m, ao, 16831319, b)
	a = m.M
	n = an
	goto c
t:
	*(*int64)(unsafe.Add(a, uint32(e+24))) = G
	n = 1
	goto c
e:
	n = 0
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = Fn4454(m, aj, 16959330, b+48)
	a = m.M
	goto e
l:
	if -1 < G {
		goto t
	}
	goto f
o:
	d = *(*int32)(unsafe.Add(a, uint32(o+20)))
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = av + q
	aw = 0
	z = *(*int32)(unsafe.Add(a, _consts[130]))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ax = base.B2i32(r == q)
	if r == q {
		goto u
	}
	P = r
v:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(P)
	if r == q {
		goto w
	}
	Fn5083(m, z)
	a = m.M
w:
	Q = d + 4
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	az = Fn5057(m, ay, -1, 0)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aA != 0 {
		goto x
	}
	A = -14
	B = -1
y:
	C = *(*int32)(unsafe.Add(a, uint32(Q)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aC = base.B2i32(s == 1)
	if s == 1 {
		goto z
	}
	R = s
A:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(R)
	if s == 1 {
		goto B
	}
	Fn5083(m, C)
	a = m.M
B:
	aD = 0
	i = *(*int32)(unsafe.Add(a, _consts[130]))
	if i == aD {
		goto C
	}
	aE = Fn5057(m, i, -1, 0)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + -1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aG = base.B2i32(t == 1)
	if t == 1 {
		goto D
	}
	S = t
E:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(S)
	if t == 1 {
		goto F
	}
	Fn5083(m, i)
	a = m.M
F:
	D = A
	c = B
	goto g
p:
	O = at
	goto q
u:
	P = aw
	goto v
x:
	aB = *(*int32)(unsafe.Add(a, uint32(d+16)))
	A = 0
	B = aB
	goto y
z:
	R = 0
	goto A
C:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + -1
	D = A
	c = B
	goto g
D:
	S = 0
	goto E
s:
	if 2147483646 < uint32(c+1073741823) {
		goto G
	}
	aJ = 0
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	if v == aJ {
		goto H
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[32]))) = aL + -1
	Fn2386(m, v)
	a = m.M
	w = v
I:
	U = c >> 31
	*(*int32)(unsafe.Add(a, uint32(w+12))) = c ^ U - U
	V = 8
	*(*int32)(unsafe.Add(a, uint32(w+V))) = int32(uint32(c)>>30)&2 | V
	k = w
	goto a
G:
	f = Fn2589(m, 20)
	a = m.M
	if f != 0 {
		goto J
	}
	aN = Fn4493(m)
	a = m.M
	k = 0
	goto a
H:
	j = Fn2589(m, 16)
	a = m.M
	if j == 0 {
		aM = Fn4493(m)
		a = m.M
		k = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	T = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = T + 1
K:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	w = j
	goto I
J:
	W = c >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	X = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = X + 1
L:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(c)>>30)&2 | 16
	E = f + 12
	F = c ^ W - W
M:
	*(*int32)(unsafe.Add(a, uint32(E))) = F & 1073741823
	Y = int32(uint32(F) >> 30)
	if Y != 0 {
		E = E + 4
		F = Y
		goto M
	}
	k = f
	goto a
}
func Fn6001(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, j, k, l, d, n, o, p, e, q, r, s, f, t, u int32
	var v, g, w, x, y, h, z, A, B, i, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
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
	}
	l = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = o
			if o != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	p = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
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
	s = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = u
			if u != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	v = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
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
	y = b + 20
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		z = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = A
			if A != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	B = b + 24
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(B))) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, d, ak, C, i, D, e, al, am, w, E, F, G, c, an, ao int32
	var ap, l, aq, H, I, J, K, ar, x, y, L, as, n, N, O, at int32
	var P, f, Q, R, S, au, T, av, U, aw, ax, V, W, z, o, ay int32
	var p, X, Y, az, aA, aB, Z, aC, aD, aE, aF, aG, q, aH, r, s int32
	var aI, b, aa, aJ, ab, aK, ac, aL, t, u, aM, aN, j, aO, ad, v int32
	var ae, af, g, aP, ag, ah, A, B, ai, k, h int32
	_, _, _ = aG, aO, aP
	aj = m.G0
	d = aj - 48
	m.G0 = d
	if l3 != 0 {
		goto n
	}
	C = 0
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	if l3 != 0 {
		goto f
	}
	if l1 == 0 {
		goto f
	}
	if uint32(l2+-2) < 3 {
		e = l1
		goto p
	}
f:
	i = 0
	D = Fn4625(m, l1, l2, i, l3, 19858516, 2, 4, i, i, d+16)
	a = m.M
	if D == i {
		h = i
		goto a
	}
	e = D
p:
	al = *(*int32)(unsafe.Add(a, uint32(e+4)))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	w = 19619644
	E = C + l2
	F = E + -2
	if F != 0 {
		goto q
	}
	r = 0
	s = w
c:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = Fn6110(m, am, al, r, aI, s)
	a = m.M
	if b != -1 {
		goto g
	}
	aa = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if ab == aa {
		ac = aa
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = aK
r:
	if ac == 0 {
		goto g
	}
	h = 0
a:
	m.G0 = d + 48
	return h
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	C = ak
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if G != 0 {
		goto s
	}
	W = F
	z = 0
t:
	o = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if o == 0 {
		goto h
	}
	ay = m.G0
	p = ay - 16
	m.G0 = p
	if o == 19619644 {
		q = 1
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(o+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+48)))
	if Y == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(Y+132)))
	if az == 0 {
		goto i
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[13]))
	Z = Fn507(m, o, aB)
	a = m.M
	if Z != -1 {
		goto u
	}
	aC = Fn4469(m)
	a = m.M
	if aC != 0 {
		q = aA
		goto d
	}
u:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = Z
	q = 1
d:
	m.G0 = p + 16
	if q != 0 {
		goto v
	}
	h = 0
	goto a
s:
	c = Fn509(m, G)
	a = m.M
	if c == 0 {
		goto w
	}
	if c != 0 {
		goto x
	}
	Fn4503(m, 16937622, 714)
	a = m.M
j:
	P = -1
y:
	f = P
k:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto l
	}
	Fn2323(m, c)
	a = m.M
l:
	if f != -1 {
		goto z
	}
w:
	S = 0
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	T = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if T == S {
		U = S
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = av
A:
	if U == 0 {
		goto m
	}
	h = 0
	goto a
B:
	V = E + -3
	if V == 0 {
		r = f
		s = w
		goto c
	}
	W = V
	z = f
	goto t
m:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ax, 16884948)
	a = m.M
	h = aw
	goto a
z:
	if -1 < f {
		goto B
	}
	goto m
x:
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if ao&1 == 0 {
		ap = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, ap, 16928100)
		a = m.M
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(l)) {
		aq = *(*int32)(unsafe.Add(a, uint32(c+12)))
		f = aq * (1 - l&3)
		goto k
	}
	H = 3
	I = int32(uint32(l) >> (uint(H) % 32))
	J = l & H
	K = I<<2 + c
	ar = *(*int32)(unsafe.Add(a, uint32(K+8)))
	x = ar
	y = K + 4
	L = I + -1
C:
	if 3 < uint32(x) {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	n = as | x<<30
	N = L + -1
	if 0 < N {
		x = n
		y = y + -4
		L = N
		goto C
	}
	if n < 0 {
		goto D
	}
	f = n * (1 - J)
	goto k
e:
	at = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, at, 16800745)
	a = m.M
	goto j
D:
	if uint32(J) < 2 {
		goto e
	}
	O = -2147483648
	if n == O {
		P = O
		goto y
	}
	goto e
h:
	aH = *(*int32)(unsafe.Add(a, uint32(e+16)))
	r = z
	s = aH
	goto c
v:
	if W == 1 {
		r = z
		s = w
		goto c
	}
	goto h
i:
	aD = *(*int32)(unsafe.Add(a, uint32(X+12)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[11]))
	aG = Fn4454(m, aF, 17024217, p)
	a = m.M
	q = aE
	goto d
g:
	if 1029 < uint32(b+5) {
		goto E
	}
	k = b<<4 + 19674560
b:
	h = k
	goto a
E:
	if 2147483646 < uint32(b+1073741823) {
		goto F
	}
	aL = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[31])))
	if u == aL {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[31]))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32]))) = aN + -1
	Fn2386(m, u)
	a = m.M
	v = u
H:
	ae = b >> 31
	*(*int32)(unsafe.Add(a, uint32(v+12))) = b ^ ae - ae
	af = 8
	*(*int32)(unsafe.Add(a, uint32(v+af))) = int32(uint32(b)>>30)&2 | af
	k = v
	goto b
F:
	g = Fn2589(m, 20)
	a = m.M
	if g != 0 {
		goto I
	}
	aP = Fn4493(m)
	a = m.M
	k = 0
	goto b
G:
	j = Fn2589(m, 16)
	a = m.M
	if j == 0 {
		aO = Fn4493(m)
		a = m.M
		k = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	ad = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < ad {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = ad + 1
J:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	v = j
	goto H
I:
	ag = b >> 31
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	ah = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < ah {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = ah + 1
K:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = int32(uint32(b)>>30)&2 | 16
	A = g + 12
	B = b ^ ag - ag
L:
	*(*int32)(unsafe.Add(a, uint32(A))) = B & 1073741823
	ai = int32(uint32(B) >> 30)
	if ai != 0 {
		A = A + 4
		B = ai
		goto L
	}
	k = g
	goto b
}
func Fn6112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, d, ak, C, i, D, e, al, am, w, E, F, G, c, an, ao int32
	var ap, l, aq, H, I, J, K, ar, x, y, L, as, n, N, O, at int32
	var P, f, Q, R, S, au, T, av, U, aw, ax, V, W, z, o, ay int32
	var p, X, Y, az, aA, aB, Z, aC, aD, aE, aF, aG, q, aH, r, s int32
	var aI, b, aa, aJ, ab, aK, ac, aL, t, u, aM, aN, j, aO, ad, v int32
	var ae, af, g, aP, ag, ah, A, B, ai, k, h int32
	_, _, _ = aG, aO, aP
	aj = m.G0
	d = aj - 48
	m.G0 = d
	if l3 != 0 {
		goto n
	}
	C = 0
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	if l3 != 0 {
		goto f
	}
	if l1 == 0 {
		goto f
	}
	if uint32(l2+-2) < 3 {
		e = l1
		goto p
	}
f:
	i = 0
	D = Fn4625(m, l1, l2, i, l3, 19858692, 2, 4, i, i, d+16)
	a = m.M
	if D == i {
		h = i
		goto a
	}
	e = D
p:
	al = *(*int32)(unsafe.Add(a, uint32(e+4)))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	w = 19619644
	E = C + l2
	F = E + -2
	if F != 0 {
		goto q
	}
	r = 0
	s = w
c:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = Fn6113(m, am, al, r, aI, s)
	a = m.M
	if b != -1 {
		goto g
	}
	aa = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if ab == aa {
		ac = aa
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = aK
r:
	if ac == 0 {
		goto g
	}
	h = 0
a:
	m.G0 = d + 48
	return h
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	C = ak
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if G != 0 {
		goto s
	}
	W = F
	z = 0
t:
	o = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if o == 0 {
		goto h
	}
	ay = m.G0
	p = ay - 16
	m.G0 = p
	if o == 19619644 {
		q = 1
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(o+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+48)))
	if Y == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(Y+132)))
	if az == 0 {
		goto i
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[13]))
	Z = Fn507(m, o, aB)
	a = m.M
	if Z != -1 {
		goto u
	}
	aC = Fn4469(m)
	a = m.M
	if aC != 0 {
		q = aA
		goto d
	}
u:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = Z
	q = 1
d:
	m.G0 = p + 16
	if q != 0 {
		goto v
	}
	h = 0
	goto a
s:
	c = Fn509(m, G)
	a = m.M
	if c == 0 {
		goto w
	}
	if c != 0 {
		goto x
	}
	Fn4503(m, 16937622, 714)
	a = m.M
j:
	P = -1
y:
	f = P
k:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto l
	}
	Fn2323(m, c)
	a = m.M
l:
	if f != -1 {
		goto z
	}
w:
	S = 0
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	T = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if T == S {
		U = S
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = av
A:
	if U == 0 {
		goto m
	}
	h = 0
	goto a
B:
	V = E + -3
	if V == 0 {
		r = f
		s = w
		goto c
	}
	W = V
	z = f
	goto t
m:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ax, 16884948)
	a = m.M
	h = aw
	goto a
z:
	if -1 < f {
		goto B
	}
	goto m
x:
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if ao&1 == 0 {
		ap = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, ap, 16928100)
		a = m.M
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(l)) {
		aq = *(*int32)(unsafe.Add(a, uint32(c+12)))
		f = aq * (1 - l&3)
		goto k
	}
	H = 3
	I = int32(uint32(l) >> (uint(H) % 32))
	J = l & H
	K = I<<2 + c
	ar = *(*int32)(unsafe.Add(a, uint32(K+8)))
	x = ar
	y = K + 4
	L = I + -1
C:
	if 3 < uint32(x) {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	n = as | x<<30
	N = L + -1
	if 0 < N {
		x = n
		y = y + -4
		L = N
		goto C
	}
	if n < 0 {
		goto D
	}
	f = n * (1 - J)
	goto k
e:
	at = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, at, 16800745)
	a = m.M
	goto j
D:
	if uint32(J) < 2 {
		goto e
	}
	O = -2147483648
	if n == O {
		P = O
		goto y
	}
	goto e
h:
	aH = *(*int32)(unsafe.Add(a, uint32(e+16)))
	r = z
	s = aH
	goto c
v:
	if W == 1 {
		r = z
		s = w
		goto c
	}
	goto h
i:
	aD = *(*int32)(unsafe.Add(a, uint32(X+12)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[11]))
	aG = Fn4454(m, aF, 17024217, p)
	a = m.M
	q = aE
	goto d
g:
	if 1029 < uint32(b+5) {
		goto E
	}
	k = b<<4 + 19674560
b:
	h = k
	goto a
E:
	if 2147483646 < uint32(b+1073741823) {
		goto F
	}
	aL = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[31])))
	if u == aL {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[31]))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32]))) = aN + -1
	Fn2386(m, u)
	a = m.M
	v = u
H:
	ae = b >> 31
	*(*int32)(unsafe.Add(a, uint32(v+12))) = b ^ ae - ae
	af = 8
	*(*int32)(unsafe.Add(a, uint32(v+af))) = int32(uint32(b)>>30)&2 | af
	k = v
	goto b
F:
	g = Fn2589(m, 20)
	a = m.M
	if g != 0 {
		goto I
	}
	aP = Fn4493(m)
	a = m.M
	k = 0
	goto b
G:
	j = Fn2589(m, 16)
	a = m.M
	if j == 0 {
		aO = Fn4493(m)
		a = m.M
		k = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	ad = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < ad {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = ad + 1
J:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	v = j
	goto H
I:
	ag = b >> 31
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	ah = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < ah {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = ah + 1
K:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = int32(uint32(b)>>30)&2 | 16
	A = g + 12
	B = b ^ ag - ag
L:
	*(*int32)(unsafe.Add(a, uint32(A))) = B & 1073741823
	ai = int32(uint32(B) >> 30)
	if ai != 0 {
		A = A + 4
		B = ai
		goto L
	}
	k = g
	goto b
}
func Fn6159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, aa, c, ab, ac, ad, e, ae, af, ag, t, ah, b, ai, u, aj int32
	var f, v, w, x, y, z, A, ak, al, am, B, C, j, D, an, E int32
	var d, k, ao, F, G, ap, l, p, H, I, q, J, K, g, h, L int32
	var N, O, P, Q, R, S, aq, ar, i, n, T, U, as, V, at, W int32
	var au, X, av, r, Y, Z, o int32
	_ = ah
	if l2 == 2 {
		goto f
	}
	s = 2
	aa = Fn4626(m, 16849334, l2, s, s)
	a = m.M
	if aa == 0 {
		return 0
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if ac&2 != 0 {
		goto g
	}
	ad = m.G0
	e = ad - 16
	m.G0 = e
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	if c != 19619644 {
		goto h
	}
	t = 16896318
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16785353
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(e))) = 16849334
	ah = Fn4454(m, ae, 16823403, e)
	a = m.M
	m.G0 = e + 16
	return 0
g:
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ai != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u <= 1073741823 {
		goto k
	}
	return b
h:
	af = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+12)))
	t = ag
	goto i
j:
	aj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
l:
	w = 0
	x = Fn2344(m, f, b, w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	if x < 0 {
		o = w
		goto a
	}
	if x != 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A <= 1073741823 {
		goto n
	}
	return b
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1
	return b
a:
	return o
m:
	ak = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ak != 0 {
		goto o
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4467(m, am, 16906358)
	a = m.M
	return al
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
	return b
o:
	B = c + 12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		E = C
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 1
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	E = an
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = b
	d = 0
	k = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if d < k {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4467(m, ao, 16906358)
	a = m.M
	r = -1
c:
	if r == 0 {
		return j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		o = d
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		o = d
		goto a
	}
	Fn2323(m, j)
	a = m.M
	o = d
	goto a
q:
	F = k >> 1
	if F <= d {
		W = d
		goto r
	}
	G = c + 12
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	l = ap
	p = d
s:
	H = 1
	I = p << (uint(H) % 32)
	q = I | H
	J = I + 2
	if k <= J {
		i = q
		n = l
		goto t
	}
	K = 2
	g = *(*int32)(unsafe.Add(a, uint32(l+J<<(uint(K)%32))))
	h = *(*int32)(unsafe.Add(a, uint32(l+q<<(uint(K)%32))))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
u:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
v:
	O = Fn2344(m, h, g, 0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	if O < 0 {
		X = -1
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if k != aq {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	i = O ^ 1 + q
	n = ar
t:
	T = 2
	U = n + i<<(uint(T)%32)
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	V = n + p<<(uint(T)%32)
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = at
	*(*int32)(unsafe.Add(a, uint32(V))) = as
	if i < F {
		l = n
		p = i
		goto s
	}
	W = i
r:
	au = Fn6158(m, c, d, W)
	a = m.M
	X = au
w:
	r = X
	goto c
x:
	av = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn4467(m, av, 16857018)
	a = m.M
	r = -1
	goto c
}
func Fn6168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, aa, c, ab, ac, ad, e, ae, af, ag, t, ah, b, ai, u, aj int32
	var f, v, w, x, y, z, A, ak, al, am, B, C, j, D, an, E int32
	var d, k, ao, F, G, ap, l, p, H, I, q, J, K, g, h, L int32
	var N, O, P, Q, R, S, aq, ar, i, n, T, U, as, V, at, W int32
	var au, X, av, r, Y, Z, o int32
	_ = ah
	if l2 == 2 {
		goto f
	}
	s = 2
	aa = Fn4626(m, 16781964, l2, s, s)
	a = m.M
	if aa == 0 {
		return 0
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if ac&2 != 0 {
		goto g
	}
	ad = m.G0
	e = ad - 16
	m.G0 = e
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	if c != 19619644 {
		goto h
	}
	t = 16896318
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16785353
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(e))) = 16781964
	ah = Fn4454(m, ae, 16823403, e)
	a = m.M
	m.G0 = e + 16
	return 0
g:
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ai != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u <= 1073741823 {
		goto k
	}
	return b
h:
	af = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+12)))
	t = ag
	goto i
j:
	aj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
l:
	w = 0
	x = Fn2344(m, b, f, w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	if x < 0 {
		o = w
		goto a
	}
	if x != 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A <= 1073741823 {
		goto n
	}
	return b
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1
	return b
a:
	return o
m:
	ak = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ak != 0 {
		goto o
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4467(m, am, 16906358)
	a = m.M
	return al
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
	return b
o:
	B = c + 12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		E = C
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 1
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	E = an
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = b
	d = 0
	k = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if d < k {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4467(m, ao, 16906358)
	a = m.M
	r = -1
c:
	if !(r <= -1) {
		return j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		o = d
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		o = d
		goto a
	}
	Fn2323(m, j)
	a = m.M
	o = d
	goto a
q:
	F = k >> 1
	if F <= d {
		W = d
		goto r
	}
	G = c + 12
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	l = ap
	p = d
s:
	H = 1
	I = p << (uint(H) % 32)
	q = I | H
	J = I + 2
	if k <= J {
		i = q
		n = l
		goto t
	}
	K = 2
	g = *(*int32)(unsafe.Add(a, uint32(l+q<<(uint(K)%32))))
	h = *(*int32)(unsafe.Add(a, uint32(l+J<<(uint(K)%32))))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
u:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
v:
	O = Fn2344(m, h, g, 0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	if O < 0 {
		X = -1
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if k != aq {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	i = O ^ 1 + q
	n = ar
t:
	T = 2
	U = n + i<<(uint(T)%32)
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	V = n + p<<(uint(T)%32)
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = at
	*(*int32)(unsafe.Add(a, uint32(V))) = as
	if i < F {
		l = n
		p = i
		goto s
	}
	W = i
r:
	au = Fn6167(m, c, d, W)
	a = m.M
	X = au
w:
	r = X
	goto c
x:
	av = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn4467(m, av, 16857018)
	a = m.M
	r = -1
	goto c
}
func Fn6176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, p, h, q, r, Q, s, t, u, v, c, w, x, i, j int32
	var y, b, z, A, B, C, D, d, E, F, k, l, G, n, H, I int32
	var R, J, K, L, N, e, O, P, S, o int32
	if !(1 <= l2) {
		return 2
	}
	switch l1 + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	i = l0
	j = 2
	y = l2
h:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if 94 < uint32(b+-32) {
		goto i
	}
	z = 2
	if b == 34 {
		goto j
	}
	A = 1
k:
	if b == 92 {
		goto l
	}
	B = A
m:
	d = B
b:
	if d^2147483647 < j {
		goto a
	}
	E = d + j
	F = y + -1
	if F != 0 {
		i = i + 4
		j = E
		y = F
		goto h
	}
	o = E
c:
	return o
a:
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, S, 16895087)
	a = m.M
	return -1
g:
	k = l0
	l = l1
	G = l2
n:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if uint32((n+-32)&65535) < 95 {
		goto o
	}
	H = 6
	I = (n + -8) & 65535
	if uint32(H) <= uint32(I) {
		e = H
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[132]))))
	e = R
d:
	if e^2147483647 < l {
		goto a
	}
	O = e + l
	P = G + -1
	if P != 0 {
		k = k + 2
		l = O
		G = P
		goto n
	}
	o = O
	goto c
f:
	f = l0
	g = 2
	p = l2
p:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((h+-32)&255) < 95 {
		goto q
	}
	q = 6
	r = (h + -8) & 255
	if uint32(q) <= uint32(r) {
		c = q
		goto e
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[132]))))
	c = Q
e:
	if c^2147483647 < g {
		goto a
	}
	w = c + g
	x = p + -1
	if x != 0 {
		f = f + 1
		g = w
		p = x
		goto p
	}
	o = w
	goto c
q:
	s = 2
	t = h & 255
	if t == 34 {
		goto r
	}
	u = 1
s:
	if t == 92 {
		goto t
	}
	v = u
u:
	c = v
	goto e
r:
	u = s
	goto s
t:
	v = s
	goto u
i:
	C = b + -8
	if 5 < uint32(C) {
		goto v
	}
	if int32(base.Ui32(int32(55))>>(uint(C&255)%32))&1 != 0 {
		d = 2
		goto b
	}
v:
	if 65535 < uint32(b) {
		goto w
	}
	D = 6
x:
	d = D
	goto b
j:
	A = z
	goto k
l:
	B = z
	goto m
w:
	D = 12
	goto x
o:
	J = 2
	K = n & 65535
	if K == 34 {
		goto y
	}
	L = 1
z:
	if K == 92 {
		goto A
	}
	N = L
B:
	e = N
	goto d
y:
	L = J
	goto z
A:
	N = J
	goto B
}
func Fn6190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, h, c, y, g, i, z, A, B, C, D, E, j, d, F, b int32
	var G, f, k, l, n, H, o, I, p, J, q, K, r, L, s, N int32
	var t, O, u, v, w, e int32
	x = m.G0
	h = 16
	c = x - h
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	y = m.G0
	g = y - h
	m.G0 = g
	if l1 == 0 {
		goto c
	}
	i = 4
	z = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&i == 0 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+84)))
	if C&536870912 == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	D = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	E = Fn4610(m, l1+16, D, l2, 0, 16843453, 19860796, g+12)
	a = m.M
	j = E
e:
	m.G0 = g + 16
	if j != 0 {
		goto f
	}
	e = 0
b:
	m.G0 = c + 16
	return e
f:
	d = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if b == d {
		e = d
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = Fn2348(m, G, 16795051)
	a = m.M
	if f == 0 {
		goto a
	}
	k = Fn2345(m, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		o = k
		goto g
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto h
	}
	Fn2323(m, f)
	a = m.M
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	o = H
g:
	if base.I32_extend8_s(o) < 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = Fn2348(m, I, 16871337)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = p
	if p == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = Fn2348(m, J, 16871349)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+16))) = q
	if q == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = Fn2348(m, K, 16871326)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	if r == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = Fn2348(m, L, 16799518)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+24))) = s
	if s == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = Fn2348(m, N, 16787870)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+28))) = t
	if t == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = Fn2348(m, O, 16791495)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+32))) = u
	if u == 0 {
		goto a
	}
	e = b
	goto b
c:
	Fn4503(m, 16938006, 1435)
	a = m.M
	j = 0
	goto e
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		e = d
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		e = d
		goto b
	}
	Fn2323(m, b)
	a = m.M
	e = d
	goto b
}
func Fn6398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, b, f, q, C, g, D, i, E, r, s, j, t, u, F, k int32
	var G, v, H, I, J, K, l, L, N, O, w, d, x, P, Q, y int32
	var R, S, n, T, U, o, z, e, h, p, V, W, X, Y, A, Z int32
	var aa, c int32
	_, _, _, _, _ = K, Q, U, W, aa
	B = m.G0
	b = B - 64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = 19864640
	C = m.G0
	g = C - 16
	m.G0 = g
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f+85))))
	if D&2 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f+448)))
	if i == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if E == q {
		l = i
		goto c
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(f+172)))
	s = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if s < 2 {
		goto b
	}
	j = r + 20
	t = s + -1
f:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u+85))))
	if F&2 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(u+448)))
	if k == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if G == q {
		l = k
		goto c
	}
d:
	v = t + -1
	if v != 0 {
		j = j + 4
		t = v
		goto f
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	K = Fn4454(m, J, 16899538, g)
	a = m.M
	l = I
c:
	m.G0 = g + 16
	L = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if L != 0 {
		goto g
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn4467(m, O, 16923935)
	a = m.M
	c = N
a:
	m.G0 = b + 64
	return c
g:
	w = 12
	d = *(*int32)(unsafe.Add(a, uint32(l+w)))
	x = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	if l4 != x {
		P = *(*int32)(unsafe.Add(a, uint32(d+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
		Q = Fn4454(m, P, 17013864, b+48)
		a = m.M
		c = 0
		goto a
	}
	if l2 < 0 {
		goto h
	}
	y = 8
	R = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	S = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	e = l2
	h = R
	p = S
i:
	if h <= p-e {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + e
	W = Fn4454(m, V, 17014391, b+32)
	a = m.M
	c = 0
	goto a
k:
	Z = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	aa = Fn4454(m, Z, 16846893, b+16)
	a = m.M
	c = 0
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(n+l2 < 1) {
		T = *(*int32)(unsafe.Add(a, uint32(d+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		U = Fn4454(m, T, 16914741, b)
		a = m.M
		c = 0
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	z = o + l2
	if z <= -1 {
		goto k
	}
	e = z
	h = n
	p = o
	goto i
j:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = Fn6403(m, l0, l3, X+e, d)
	a = m.M
	if Y != 0 {
		goto l
	}
	A = 19619644
m:
	c = A
	goto a
l:
	A = 0
	goto m
}
func Fn6509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, E, F, G, c, f, g, h, i, j, k, l, n, o, p, q int32
	var r, s, d, t, u, v, w, x, y, z, A, B, C, D, b int32
	_ = F
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 19619052 {
		goto b
	}
	E = Fn2866(m, e, 19619052)
	a = m.M
	if E != 0 {
		goto b
	}
	F = Fn4492(m)
	a = m.M
	c = 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto d
	}
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, f, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if h == 0 {
		goto e
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if j == 0 {
		goto f
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if l == 0 {
		goto g
	}
	n = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if o == 0 {
		goto h
	}
	p = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o, l2)
	a = m.M
	if p != 0 {
		b = p
		goto a
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if q == 0 {
		goto i
	}
	r = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if r != 0 {
		b = r
		goto a
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if s == 0 {
		goto j
	}
	d = s
k:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if u == 0 {
		goto l
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		b = v
		goto a
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if w == 0 {
		goto m
	}
	x = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, w, l2)
	a = m.M
	if x != 0 {
		b = x
		goto a
	}
m:
	if t != 0 {
		d = t
		goto k
	}
j:
	y = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if y == 0 {
		goto n
	}
	z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, y, l2)
	a = m.M
	if z != 0 {
		b = z
		goto a
	}
n:
	A = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if A == 0 {
		goto o
	}
	B = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, A, l2)
	a = m.M
	if B != 0 {
		b = B
		goto a
	}
o:
	C = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if C == 0 {
		goto p
	}
	D = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, C, l2)
	a = m.M
	if D != 0 {
		b = D
		goto a
	}
p:
	b = 0
a:
	return b
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = G
	goto c
}
func Fn6526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, e, B, C, f, h, i, D, j, k, r, l, E, n, g, F int32
	var G, s, H, t, I, J, u, K, v, L, N, w, x, c int32
	var b, O, P, o, Q, R, d, y, p, z, q int64
	_, _ = E, N
	A = m.G0
	e = A - 16
	m.G0 = e
	if l2 != 19619644 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+100))))
	if B == 0 {
		goto d
	}
	c = l1 + 48
a:
	m.G0 = e + 16
	return c
c:
	C = Fn6530(m, l2, e+8)
	a = m.M
	if C != 0 {
		c = 0
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2+23))))
	b = *(*int64)(unsafe.Add(a, uint32(e)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1+f<<2+32)))
	O = *(*int64)(unsafe.Add(a, uint32(i)))
	if O <= b {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	c = D
	goto a
d:
	c = l0 + 28
	goto a
b:
	s = l1 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1+92))))
	if H != 0 {
		c = s
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2+13))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2+14))))
	u = I<<8 | J
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = m.T0[K].(func(*base.Module, int32, int32) int64)(m, t, u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	R = m.T0[L].(func(*base.Module, int32, int32) int64)(m, v, u)
	a = m.M
	d = int64(*(*int32)(unsafe.Add(a, uint32(l1+80))))
	N = base.B2i32(f == base.B2i32(-1 < d))
	if f == base.B2i32(-1 < d) {
		goto f
	}
	y = d
g:
	p = Q + y
	if f == base.B2i32(-1 < d) {
		goto h
	}
	z = 0
i:
	q = R - z
	if q <= p {
		goto j
	}
	w = base.B2i32(p <= b) & base.B2i32(b < q)
k:
	if w != 0 {
		goto l
	}
	x = 0
m:
	c = s + x
	goto a
e:
	P = *(*int64)(unsafe.Add(a, uint32(i+h<<3+-8)))
	if P < b {
		goto b
	}
	j = h
	k = 0
n:
	r = 1
	l = int32(uint32(j+k) >> (uint(r) % 32))
	o = *(*int64)(unsafe.Add(a, uint32(i+l<<3)))
	E = base.B2i32(b < o)
	if b < o {
		goto o
	}
	n = l + r
p:
	if b < o {
		goto q
	}
	g = j
r:
	if uint32(n) < uint32(g) {
		j = g
		k = n
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	G = *(*int32)(unsafe.Add(a, uint32(F+g<<2+-4)))
	c = G
	goto a
o:
	n = k
	goto p
q:
	g = l
	goto r
j:
	w = base.B2i32(b < q) | base.B2i32(p <= b)
	goto k
f:
	y = 0
	goto g
h:
	z = d
	goto i
l:
	x = 16
	goto m
}
func Fn6538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c, f, b, q, g, h, i, j, r, s, k, l, n, o, p, t int32
	var u, d, e, v, w, x, y, z, A, B, C int32
	c = Fn6540(m, l0, l3)
	a = m.M
	if c == 0 {
		goto a
	}
	f = 0
	b = Fn6540(m, l0, f)
	a = m.M
	if b == f {
		d = f
		e = f
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
h:
	if l2 != 0 {
		goto i
	}
	g = 0
	k = g
	l = g
	n = g
	o = g
	p = 1
e:
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(l7)+45)) = uint16(t)
	*(*uint8)(unsafe.Add(a, uint32(l7)+44)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l7)+40)) = l6
	*(*int32)(unsafe.Add(a, uint32(l7)+36)) = l5
	*(*int32)(unsafe.Add(a, uint32(l7)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(l7)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l7)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(l7)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l7)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(l7)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l7)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l7))) = c
	*(*uint8)(unsafe.Add(a, uint32(l7)+47)) = uint8(t)
a:
	return
d:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
f:
	if b == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	if d == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
	return
g:
	d = l1
	e = u
	goto d
i:
	h = Fn6540(m, l0, l4)
	a = m.M
	if h == 0 {
		u = 0
		goto g
	}
	i = l4 - l3
	j = Fn6540(m, l0, i)
	a = m.M
	if j == 0 {
		u = h
		goto g
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < s {
		k = j
		l = l4
		n = i
		o = h
		p = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = s + 1
	k = j
	l = l4
	n = i
	o = h
	p = r
	goto e
}
func Fn6545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, f, j, v, p, w, q, x, y, z, A, k, B, C, D, E int32
	var l, F, G, H, g, n, I, J, h, K, r, d, s, i, o, L int32
	var N, O, P, Q, b int32
	var c, e, t float64
	_, _ = G, O
	u = m.G0
	f = u - 16
	m.G0 = f
	c = Fn1450(m, l0)
	a = m.M
	if base.F64_ne(c, float64(-1)) != 0 {
		goto f
	}
	j = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if p == j {
		q = j
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = w
g:
	if q != 0 {
		b = j
		goto a
	}
f:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = x
	e = m.T0[l1].(func(*base.Module, float64) float64)(m, c)
	a = m.M
	if base.F64_ne(c, c) != 0 {
		goto h
	}
	if base.F64_ne(e, e) != 0 {
		goto c
	}
h:
	t = base.F64_abs(e)
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto d
	}
	if base.F64_ne(t, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto d
	}
	if l2 == 0 {
		goto c
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, z, 16838435)
	a = m.M
	b = y
a:
	m.G0 = f + 16
	return b
c:
	if l3 == 0 {
		goto i
	}
	i = 0
	o = Fn5795(m, c, 114, i, 2, i)
	a = m.M
	if o == i {
		b = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	O = Fn4454(m, N, l3, f)
	a = m.M
	Fn2582(m, o)
	a = m.M
	b = L
	goto a
d:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(e)<<1) {
		goto b
	}
	A = 0
	k = *(*int32)(unsafe.Add(a, _consts[27]))
	if k == A {
		goto b
	}
	if k == 68 {
		goto j
	}
	if k != 18 {
		goto k
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, C, 16838176)
	a = m.M
	b = B
	goto a
b:
	H = 0
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	if n == H {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28]))) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))) = J + -1
	d = n
e:
	Fn2386(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+8))) = e
	s = d
m:
	b = s
	goto a
k:
	l = 0
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = Fn4495(m, F, l, l)
	a = m.M
	b = l
	goto a
j:
	if base.F64_lt(t, float64(1.5)) != 0 {
		goto b
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, E, 16838435)
	a = m.M
	b = D
	goto a
l:
	h = Fn2589(m, 16)
	a = m.M
	if h == 0 {
		K = Fn4493(m)
		a = m.M
		s = K
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19603868
	r = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < r {
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = r + 1
	d = h
	goto e
i:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, Q, 16838176)
	a = m.M
	b = P
	goto a
}
func Fn6568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, i, E, o, F, p, G, q, r, j, H, s, I, t, J int32
	var u, k, K, v, L, w, N, x, O, P, Q, R, S, f, l, T int32
	var U, g, V, y, e, z int32
	var W, A, b, X, B, c, Y, C, d, h float64
	if l2 == 3 {
		goto f
	}
	n = 3
	D = Fn4626(m, 16939711, l2, n, n)
	a = m.M
	if D == 0 {
		return 0
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if E != 19603868 {
		goto g
	}
	W = *(*float64)(unsafe.Add(a, uint32(i+8)))
	b = W
b:
	r = 4
	j = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	H = *(*int32)(unsafe.Add(a, uint32(j+r)))
	if H != 19603868 {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(j+8)))
	c = X
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if K != 19603868 {
		goto i
	}
	Y = *(*float64)(unsafe.Add(a, uint32(k+8)))
	d = Y
d:
	h = Fn9433(m, b, c, d)
	a = m.M
	if uint64(base.I64_reinterpret_f64(h)<<1) <= 18437736874454810623 {
		goto a
	}
	if base.F64_eq(h, h) != 0 {
		goto j
	}
	if base.F64_ne(b, b)|base.F64_ne(c, c) != 0 {
		goto a
	}
	if base.F64_ne(d, d) != 0 {
		goto a
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, P, 16939690)
	a = m.M
	return O
g:
	A = Fn1450(m, i)
	a = m.M
	if base.F64_ne(A, float64(-1)) != 0 {
		b = A
		goto b
	}
	o = 0
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if p == o {
		q = o
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = G
k:
	if q == 0 {
		b = float64(-1)
		goto b
	}
	return 0
h:
	B = Fn1450(m, j)
	a = m.M
	if base.F64_ne(B, float64(-1)) != 0 {
		c = B
		goto c
	}
	s = 0
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if t == s {
		u = s
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = J
l:
	if u == 0 {
		c = float64(-1)
		goto c
	}
	return 0
i:
	C = Fn1450(m, k)
	a = m.M
	if base.F64_ne(C, float64(-1)) != 0 {
		d = C
		goto d
	}
	v = 0
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, uint32(L+88)))
	if w == v {
		x = v
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = N
m:
	if x == 0 {
		d = float64(-1)
		goto d
	}
	return 0
a:
	S = 0
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	if l == S {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = U + -1
	e = l
e:
	Fn2386(m, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e+8))) = h
	z = e
o:
	return z
j:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(b)<<1) {
		goto a
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto a
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(d)<<1) {
		goto a
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, R, 16939674)
	a = m.M
	return Q
n:
	g = Fn2589(m, 16)
	a = m.M
	if g == 0 {
		V = Fn4493(m)
		a = m.M
		z = V
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19603868
	y = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < y {
		e = g
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = y + 1
	e = g
	goto e
}
func Fn6672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, ad, b, B, ae, C, af, ag, D, E, ah, F, ai, G, e, t int32
	var aj, H, I, k, J, K, l, L, N, O, n, f, u, P, ak, Q int32
	var al, v, R, S, T, w, o, p, am, x, U, V, an, ao, W, X int32
	var Y, c, ap, q, r, aq, ar, g, as, Z, s, aa, d, at, ab, y int32
	var z, ac, h, i, au int32
	var j int64
	_, _ = as, at
	A = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	if l2 == 2 {
		goto f
	}
	B = 2
	ae = Fn4626(m, 16781499, l2, B, B)
	a = m.M
	if ae == 0 {
		i = A
		goto a
	}
f:
	C = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = Fn524(m, af, b+16, C)
	a = m.M
	if ag != 0 {
		i = C
		goto a
	}
	D = 0
	E = 4
	ah = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	F = Fn1806(m, ah, b+12, E, 23)
	a = m.M
	if F < D {
		i = D
		goto a
	}
	if uint32(F) < 5 {
		goto g
	}
	ai = 0
	G = *(*int32)(unsafe.Add(a, _consts[15]))
	e = Fn3310(m, 16906712)
	a = m.M
	if e != 0 {
		goto h
	}
	O = -1
i:
	if O < 0 {
		i = ai
		goto a
	}
g:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f < 1 {
		c = n
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&1 != 0 {
		goto j
	}
	v = n
	R = u
	S = f
k:
	if f == 1 {
		c = v
		goto d
	}
	T = S + 2
	w = v
	o = R
l:
	p = 8
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	x = 1
	U = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32(w)>>(uint(p)%32))^am)<<(uint(x)%32))+uint32(_consts[133]))))
	V = 65280
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o+x))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32(w<<(uint(p)%32)&V^U)>>(uint(p)%32))^an)<<(uint(x)%32))+uint32(_consts[133]))))
	W = U<<(uint(p)%32)&V ^ ao
	X = 2
	Y = T + -2
	if X < Y {
		T = Y
		w = W
		o = o + X
		goto l
	}
	c = W
d:
	if 1024 < uint32(c) {
		goto m
	}
	h = c<<4 + 19674560
b:
	i = h
a:
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if au == 0 {
		goto n
	}
	Fn519(m, b+16)
	a = m.M
n:
	m.G0 = b + 64
	return i
h:
	t = 0
	aj = *(*int32)(unsafe.Add(a, _consts[16]))
	if G != 0 {
		goto o
	}
	H = aj
p:
	I = 0
	k = Fn3700(m, e, H, 1, I, I)
	a = m.M
	if k != 0 {
		goto q
	}
	l = -1
c:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	O = l
	goto i
q:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		l = t
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		l = t
		goto c
	}
	Fn2323(m, k)
	a = m.M
	l = t
	goto c
o:
	H = G
	goto p
j:
	P = 8
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	Q = 1
	al = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32(n)>>(uint(P)%32))^ak)<<(uint(Q)%32))+uint32(_consts[133]))))
	v = n<<(uint(P)%32)&65280 ^ al
	R = u + Q
	S = f + -1
	goto k
m:
	if 1073741823 < uint32(c) {
		goto r
	}
	ap = 0
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31])))
	if r == ap {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31]))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[32]))) = ar + -1
	Fn2386(m, r)
	a = m.M
	s = r
t:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = c
	aa = 8
	*(*int32)(unsafe.Add(a, uint32(s+aa))) = aa
	h = s
	goto b
r:
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto u
	}
	at = Fn4493(m)
	a = m.M
	h = 0
	goto b
s:
	g = Fn2589(m, 16)
	a = m.M
	if g == 0 {
		as = Fn4493(m)
		a = m.M
		h = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	Z = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = Z + 1
v:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	s = g
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	ab = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < ab {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = ab + 1
w:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 16
	y = c
	z = d + 12
x:
	*(*int32)(unsafe.Add(a, uint32(z))) = y & 1073741823
	ac = int32(uint32(y) >> 30)
	if ac != 0 {
		y = ac
		z = z + 4
		goto x
	}
	h = d
	goto b
}
func Fn6676(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, ab, bh, bi, bj, z, bk, bl, N, bm, I, ac, bn, bo, ad, bp int32
	var bq, ae, br, bs, bt, bu, A, af, ag, O, bv, J, ah, bw, bx, ai int32
	var by, bz, aj, bA, bB, bC, bD, B, ak, r, al, bE, am, P, v, bF int32
	var an, ao, ap, C, bG, bH, bI, d, bJ, aq, ar, Q, e, bK, as, at int32
	var au, D, bL, bM, bN, f, bO, av, aw, R, g, bP, ax, ay, az, E int32
	var bQ, bR, bS, h, bT, aA, aB, S, i, bU, aC, aD, aE, F, bV, bW int32
	var bX, j, bY, aF, aG, T, k, bZ, aH, aI, aJ, s, aK, b0, aL, U int32
	var w, b1, aM, aN, aO, t, aP, b2, aQ, V, x, b3, aR, aS, aT, G int32
	var b4, b5, b6, l, b7, aU, aV, W, n, b8, aW, aX, aY, u, aZ, b9 int32
	var a0, X, y, ca, a1, a2, a3, H, cb, cc, cd, o, ce, a4, a5, Y int32
	var p, cf, a6, a7, cg, K, L, ch, ci, a8, q, a9, ba, bb, bc, bd int32
	var Z, be, cj, bf, ck, aa, bg, b int32
	_, _, _ = bi, bt, bC
	c = -1
	ab = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ab == 19619052 {
		goto z
	}
	bh = Fn2866(m, ab, 19619052)
	a = m.M
	if bh != 0 {
		goto z
	}
	bi = Fn4492(m)
	a = m.M
	z = 0
C:
	if z == 0 {
		b = c
		goto a
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	N = Fn4508(m, 16839789, bl, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = N
	bm = m.G0
	I = bm - 16
	m.G0 = I
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ac == 19619052 {
		goto A
	}
	bn = Fn2866(m, ac, 19619052)
	a = m.M
	if bn != 0 {
		goto A
	}
	bo = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, bo, 16899825)
	a = m.M
	A = -1
b:
	m.G0 = I + 16
	if A < 0 {
		b = c
		goto a
	}
	af = 4
	ag = 0
	O = Fn4508(m, 16889915, ag, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z+af))) = O
	bv = m.G0
	J = bv - 16
	m.G0 = J
	ah = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	if ah == 19619052 {
		goto B
	}
	bw = Fn2866(m, ah, 19619052)
	a = m.M
	if bw != 0 {
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, bx, 16899825)
	a = m.M
	B = -1
c:
	m.G0 = J + 16
	if B < 0 {
		b = c
		goto a
	}
	ak = 64
	r = Fn2589(m, 81)
	a = m.M
	if r == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 19575216
	al = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < al {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = al + 1
E:
	Fn2386(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(r+8))) = ak
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(r+80))) = uint8(bE)
	P = r
F:
	base.MemoryCopy(m, P+16, int32(17564672), ak)
	v = P
G:
	bF = Fn5134(m, l0, 16949483, v)
	a = m.M
	if v == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao != 0 {
		goto d
	}
	Fn2323(m, v)
	a = m.M
d:
	if bF < 0 {
		b = c
		goto a
	}
	ap = 16943512
	C = Fn9540(m, ap)
	a = m.M
	if uint32(C) < 2147483631 {
		goto H
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bH, 16876307)
	a = m.M
	e = bG
e:
	bK = Fn5134(m, l0, 16949475, e)
	a = m.M
	if e == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto f
	}
	Fn2323(m, e)
	a = m.M
f:
	if bK < 0 {
		b = c
		goto a
	}
	au = 16777684
	D = Fn9540(m, au)
	a = m.M
	if uint32(D) < 2147483631 {
		goto I
	}
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bM, 16876307)
	a = m.M
	g = bL
g:
	bP = Fn5134(m, l0, 16949414, g)
	a = m.M
	if g == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto h
	}
	Fn2323(m, g)
	a = m.M
h:
	if bP < 0 {
		b = c
		goto a
	}
	az = 16943447
	E = Fn9540(m, az)
	a = m.M
	if uint32(E) < 2147483631 {
		goto J
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bR, 16876307)
	a = m.M
	i = bQ
i:
	bU = Fn5134(m, l0, 16949402, i)
	a = m.M
	if i == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto j
	}
	Fn2323(m, i)
	a = m.M
j:
	if bU < 0 {
		b = c
		goto a
	}
	aE = 16835576
	F = Fn9540(m, aE)
	a = m.M
	if uint32(F) < 2147483631 {
		goto K
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bW, 16876307)
	a = m.M
	k = bV
k:
	bZ = Fn5134(m, l0, 16949367, k)
	a = m.M
	if k == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto l
	}
	Fn2323(m, k)
	a = m.M
l:
	if bZ < 0 {
		b = c
		goto a
	}
	aJ = 85
	s = Fn2589(m, 102)
	a = m.M
	if s == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 19575216
	aK = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aK {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aK + 1
M:
	Fn2386(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(s+8))) = aJ
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(s+101))) = uint8(b0)
	U = s
N:
	base.MemoryCopy(m, U+16, int32(17565568), aJ)
	w = U
O:
	b1 = Fn5134(m, l0, 16949459, w)
	a = m.M
	if w == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto m
	}
	Fn2323(m, w)
	a = m.M
m:
	if b1 < 0 {
		b = c
		goto a
	}
	aO = 85
	t = Fn2589(m, 102)
	a = m.M
	if t == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 19575216
	aP = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aP {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aP + 1
Q:
	Fn2386(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(t+8))) = aO
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(t+101))) = uint8(b2)
	V = t
R:
	base.MemoryCopy(m, V+16, int32(17564800), aO)
	x = V
S:
	b3 = Fn5134(m, l0, 16949442, x)
	a = m.M
	if x == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto n
	}
	Fn2323(m, x)
	a = m.M
n:
	if b3 < 0 {
		b = c
		goto a
	}
	aT = 17031091
	G = Fn9540(m, aT)
	a = m.M
	if uint32(G) < 2147483631 {
		goto T
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, b5, 16876307)
	a = m.M
	n = b4
o:
	b8 = Fn5134(m, l0, 16949429, n)
	a = m.M
	if n == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		goto p
	}
	Fn2323(m, n)
	a = m.M
p:
	if b8 < 0 {
		b = c
		goto a
	}
	aY = 32
	u = Fn2589(m, 49)
	a = m.M
	if u == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 19575216
	aZ = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aZ {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aZ + 1
V:
	Fn2386(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(u+8))) = aY
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(u+48))) = uint8(b9)
	X = u
W:
	base.MemoryCopy(m, X+16, int32(17566016), aY)
	y = X
X:
	ca = Fn5134(m, l0, 16949499, y)
	a = m.M
	if y == 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	if a2 != 0 {
		goto q
	}
	Fn2323(m, y)
	a = m.M
q:
	if ca < 0 {
		b = c
		goto a
	}
	a3 = 16946107
	H = Fn9540(m, a3)
	a = m.M
	if uint32(H) < 2147483631 {
		goto Y
	}
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, cc, 16876307)
	a = m.M
	p = cb
r:
	cf = Fn5134(m, l0, 16949383, p)
	a = m.M
	if p == 0 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		goto s
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		goto s
	}
	Fn2323(m, p)
	a = m.M
s:
	if cf < 0 {
		b = c
		goto a
	}
	cg = 0
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[37])))
	if L == cg {
		goto Z
	}
	ch = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[37]))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[38]))) = ci + -1
	Fn2386(m, L)
	a = m.M
	q = L
aa:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[8]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+3836)))
	bc = bb + 4
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	Z = q + -8
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z
	be = q + -4
	cj = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bd | cj&3
	*(*int32)(unsafe.Add(a, uint32(q+28))) = a9
	*(*int32)(unsafe.Add(a, uint32(q+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(q+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(q+8))) = a9
	bf = ba + 3824
	ck = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ck + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc))) = Z
	aa = q
ab:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = aa
	if aa != 0 {
		goto ac
	}
	bg = -1
ad:
	b = bg
a:
	return b
z:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = bj
	goto C
A:
	if N != 0 {
		goto ae
	}
	ad = -1
	bp = Fn4469(m)
	a = m.M
	if bp != 0 {
		A = ad
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, bq, 16965334)
	a = m.M
	A = ad
	goto b
ae:
	ae = Fn2277(m, l0)
	a = m.M
	if ae == 0 {
		br = *(*int32)(unsafe.Add(a, _consts[12]))
		bs = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(I))) = bs
		bt = Fn4454(m, br, 16940840, I)
		a = m.M
		A = -1
		goto b
	}
	bu = Fn2031(m, ae, 16839811, N)
	a = m.M
	A = bu
	goto b
B:
	if O != 0 {
		goto af
	}
	ai = -1
	by = Fn4469(m)
	a = m.M
	if by != 0 {
		B = ai
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, bz, 16965334)
	a = m.M
	B = ai
	goto c
af:
	aj = Fn2277(m, l0)
	a = m.M
	if aj == 0 {
		bA = *(*int32)(unsafe.Add(a, _consts[12]))
		bB = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(J))) = bB
		bC = Fn4454(m, bA, 16940840, J)
		a = m.M
		B = -1
		goto c
	}
	bD = Fn2031(m, aj, 16889924, O)
	a = m.M
	B = bD
	goto c
ag:
	v = 0
	goto G
D:
	am = Fn4493(m)
	a = m.M
	if am != 0 {
		P = am
		goto F
	}
	goto ag
H:
	switch C {
	case 0:
		Q = 19690960
		goto t
	case 1:
		goto ah
	default:
	}
	d = Fn2589(m, C+17)
	a = m.M
	if d != 0 {
		goto ai
	}
	bJ = Fn4493(m)
	a = m.M
	e = bJ
	goto e
t:
	e = Q
	goto e
ah:
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	e = bI*24 + 19690980
	goto e
ai:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19575216
	aq = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aq + 1
aj:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = C
	ar = C + 1
	if ar == 0 {
		Q = d
		goto t
	}
	base.MemoryCopy(m, d+16, ap, ar)
	Q = d
	goto t
I:
	switch D {
	case 0:
		R = 19690960
		goto u
	case 1:
		goto ak
	default:
	}
	f = Fn2589(m, D+17)
	a = m.M
	if f != 0 {
		goto al
	}
	bO = Fn4493(m)
	a = m.M
	g = bO
	goto g
u:
	g = R
	goto g
ak:
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	g = bN*24 + 19690980
	goto g
al:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	av = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < av {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = av + 1
am:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = D
	aw = D + 1
	if aw == 0 {
		R = f
		goto u
	}
	base.MemoryCopy(m, f+16, au, aw)
	R = f
	goto u
J:
	switch E {
	case 0:
		S = 19690960
		goto v
	case 1:
		goto an
	default:
	}
	h = Fn2589(m, E+17)
	a = m.M
	if h != 0 {
		goto ao
	}
	bT = Fn4493(m)
	a = m.M
	i = bT
	goto i
v:
	i = S
	goto i
an:
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	i = bS*24 + 19690980
	goto i
ao:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19575216
	aA = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aA {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aA + 1
ap:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = E
	aB = E + 1
	if aB == 0 {
		S = h
		goto v
	}
	base.MemoryCopy(m, h+16, az, aB)
	S = h
	goto v
K:
	switch F {
	case 0:
		T = 19690960
		goto w
	case 1:
		goto aq
	default:
	}
	j = Fn2589(m, F+17)
	a = m.M
	if j != 0 {
		goto ar
	}
	bY = Fn4493(m)
	a = m.M
	k = bY
	goto k
w:
	k = T
	goto k
aq:
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	k = bX*24 + 19690980
	goto k
ar:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19575216
	aF = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aF + 1
as:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(j+8))) = F
	aG = F + 1
	if aG == 0 {
		T = j
		goto w
	}
	base.MemoryCopy(m, j+16, aE, aG)
	T = j
	goto w
at:
	w = 0
	goto O
L:
	aL = Fn4493(m)
	a = m.M
	if aL != 0 {
		U = aL
		goto N
	}
	goto at
au:
	x = 0
	goto S
P:
	aQ = Fn4493(m)
	a = m.M
	if aQ != 0 {
		V = aQ
		goto R
	}
	goto au
T:
	switch G {
	case 0:
		W = 19690960
		goto x
	case 1:
		goto av
	default:
	}
	l = Fn2589(m, G+17)
	a = m.M
	if l != 0 {
		goto aw
	}
	b7 = Fn4493(m)
	a = m.M
	n = b7
	goto o
x:
	n = W
	goto o
av:
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	n = b6*24 + 19690980
	goto o
aw:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 19575216
	aU = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aU {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aU + 1
ax:
	Fn2386(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(l+8))) = G
	aV = G + 1
	if aV == 0 {
		W = l
		goto x
	}
	base.MemoryCopy(m, l+16, aT, aV)
	W = l
	goto x
ay:
	y = 0
	goto X
U:
	a0 = Fn4493(m)
	a = m.M
	if a0 != 0 {
		X = a0
		goto W
	}
	goto ay
Y:
	switch H {
	case 0:
		Y = 19690960
		goto y
	case 1:
		goto az
	default:
	}
	o = Fn2589(m, H+17)
	a = m.M
	if o != 0 {
		goto aA
	}
	ce = Fn4493(m)
	a = m.M
	p = ce
	goto r
y:
	p = Y
	goto r
az:
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	p = cd*24 + 19690980
	goto r
aA:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 19575216
	a4 = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < a4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = a4 + 1
aB:
	Fn2386(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(o+8))) = H
	a5 = H + 1
	if a5 == 0 {
		Y = o
		goto y
	}
	base.MemoryCopy(m, o+16, a3, a5)
	Y = o
	goto y
Z:
	a8 = Fn4588(m, 19611248)
	a = m.M
	if a8 != 0 {
		q = a8
		goto aa
	}
	Fn1928(m, 19614452)
	a = m.M
	aa = 0
	goto ab
ac:
	bg = 0
	goto ad
}
func Fn6687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aN, d, aO, aP, aQ, aR, aS, S, aT, T, aU, aV, U, aW, aX, aY int32
	var aZ, a0, E, e, F, V, a1, b, p, g, W, X, Y, q, i, Z int32
	var a2, G, H, aa, ab, ac, ad, r, y, ae, I, af, ag, ah, ai, z int32
	var a3, aj, ak, s, j, a4, al, f, J, am, a5, c, t, h, an, ao int32
	var ap, u, k, aq, a6, K, L, ar, as, at, au, v, A, av, N, aw int32
	var ax, ay, az, B, a7, aA, aB, w, l, a8, aC, x int32
	var n, C, aD, aE, aF, O, aG, aH, P, o, D, aI, aJ, aK, Q, aL int64
	var aM, R int64
	_, _, _, _, _, _ = a1, a3, a4, a5, a7, a8
	aN = m.G0
	d = aN - 48
	m.G0 = d
	aO = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if aP&16 == 0 {
		goto h
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aR, 16880272)
	a = m.M
	x = aQ
a:
	m.G0 = d + 48
	return x
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	S = *(*int32)(unsafe.Add(a, uint32(aS+80)))
	if S != 0 {
		goto i
	}
	T = 0
j:
	if T == 0 {
		aU = 0
		aV = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, aV, 16928316)
		a = m.M
		x = aU
		goto a
	}
	U = 0
	aW = Fn524(m, l1, d+4, U)
	a = m.M
	if aW == -1 {
		x = U
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aX < 2 {
		goto k
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[140]))
	Fn4467(m, aZ, 16863129)
	a = m.M
	Fn519(m, d+4)
	a = m.M
	x = aY
	goto a
i:
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	T = base.B2i32(aT != 0)
	goto j
k:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a0 < 2049 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, E)
	a = m.M
	e = l0 + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if F != 0 {
		goto m
	}
	V = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(V)
	if F != 0 {
		a1 = Fn5057(m, e, -1, 1)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	C = base.I64_extend_i32_u(g)
	if uint64(2305843009213693951-n) < uint64(C) {
		goto o
	}
	W = 64
	aD = n & 63
	aE = 0
	X = base.B2i32(aD == aE)
	Y = base.B2i32(n != aE) & X
	if Y != 0 {
		goto p
	}
	q = base.I32_wrap_i64(aD)
q:
	i = W - q
	if uint32(i) < uint32(g) {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
		goto s
	}
	base.MemoryCopy(m, Z+q, p, g)
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	P = n + C
c:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
o:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a3 = base.B2i32(z == 1)
	if z == 1 {
		goto t
	}
	aj = z
u:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aj)
	if z == 1 {
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ak&1 == 0 {
		goto e
	}
	s = ak
v:
	if s&2 == 0 {
		goto w
	}
	Fn5157(m, e, 1905, e)
	a = m.M
d:
	if E != 0 {
		goto x
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn519(m, d+4)
	a = m.M
	x = 19619644
	goto a
l:
	f = l0 + 8
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if J != 0 {
		goto y
	}
	am = 1
z:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(am)
	if J != 0 {
		a5 = Fn5057(m, f, -1, 1)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int64)(unsafe.Add(a, uint32(c)+8))
	D = base.I64_extend_i32_u(h)
	if uint64(2305843009213693951-o) < uint64(D) {
		goto A
	}
	an = 64
	aI = o & 63
	aJ = 0
	ao = base.B2i32(aI == aJ)
	ap = base.B2i32(o != aJ) & ao
	if ap != 0 {
		goto B
	}
	u = base.I32_wrap_i64(aI)
C:
	k = an - u
	if uint32(k) < uint32(h) {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto E
	}
	base.MemoryCopy(m, aq+u, t, h)
E:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	R = o + D
f:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
A:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	a7 = base.B2i32(B == 1)
	if B == 1 {
		goto F
	}
	aA = B
G:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aA)
	if B == 1 {
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aB&1 == 0 {
		goto g
	}
	w = aB
H:
	if w&2 == 0 {
		goto I
	}
	Fn5157(m, f, 1905, f)
	a = m.M
J:
	goto b
m:
	V = F
	goto n
r:
	if q != 0 {
		goto K
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if X^Y != 0 {
		goto L
	}
	Fn8741(m, H, G, 1)
	a = m.M
L:
	aF = C & 63
	if aF == 0 {
		goto M
	}
	aa = base.I32_wrap_i64(aF)
N:
	ab = g - aa
	Fn8741(m, H, p, int32(uint32(ab)>>6))
	a = m.M
	ac = ab & -64
	ad = g - ac
	if ad == 0 {
		goto O
	}
	base.MemoryCopy(m, G, p+ac, ad)
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	P = n + C
	goto c
p:
	q = W
	goto q
K:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		goto P
	}
	base.MemoryCopy(m, r+q, p, i)
P:
	O = n + base.I64_extend_i32_u(i)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	ae = p + i
	if O == 0 {
		goto Q
	}
	Fn8741(m, y, r, 1)
	a = m.M
Q:
	I = g - i
	aG = base.I64_extend_i32_u(I)
	aH = aG & 63
	if aH == 0 {
		goto R
	}
	af = base.I32_wrap_i64(aH)
S:
	ag = I - af
	Fn8741(m, y, ae, int32(uint32(ag)>>6))
	a = m.M
	ah = ag & -64
	ai = I - ah
	if ai == 0 {
		goto T
	}
	base.MemoryCopy(m, r, ae+ah, ai)
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	P = O + aG
	goto c
M:
	aa = 64
	goto N
R:
	af = 64
	goto S
t:
	aj = 0
	goto u
e:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	goto e
w:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a4 = base.B2i32(j == s&255)
	if j == s&255 {
		goto V
	}
	al = j
W:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(al)
	if j == s&255 {
		goto d
	}
	if j&1 != 0 {
		s = j
		goto v
	}
	goto U
V:
	al = 0
	goto W
x:
	Fn5299(m, E)
	a = m.M
	goto b
y:
	am = J
	goto z
D:
	if u != 0 {
		goto X
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao^ap != 0 {
		goto Y
	}
	Fn8741(m, L, K, 1)
	a = m.M
Y:
	aK = D & 63
	if aK == 0 {
		goto Z
	}
	ar = base.I32_wrap_i64(aK)
aa:
	as = h - ar
	Fn8741(m, L, t, int32(uint32(as)>>6))
	a = m.M
	at = as & -64
	au = h - at
	if au == 0 {
		goto ab
	}
	base.MemoryCopy(m, K, t+at, au)
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	R = o + D
	goto f
B:
	u = an
	goto C
X:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		goto ac
	}
	base.MemoryCopy(m, v+u, t, k)
ac:
	Q = o + base.I64_extend_i32_u(k)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	av = t + k
	if Q == 0 {
		goto ad
	}
	Fn8741(m, A, v, 1)
	a = m.M
ad:
	N = h - k
	aL = base.I64_extend_i32_u(N)
	aM = aL & 63
	if aM == 0 {
		goto ae
	}
	aw = base.I32_wrap_i64(aM)
af:
	ax = N - aw
	Fn8741(m, A, av, int32(uint32(ax)>>6))
	a = m.M
	ay = ax & -64
	az = N - ay
	if az == 0 {
		goto ag
	}
	base.MemoryCopy(m, v, av+ay, az)
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	R = Q + aL
	goto f
Z:
	ar = 64
	goto aa
ae:
	aw = 64
	goto af
F:
	aA = 0
	goto G
g:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	goto g
I:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	a8 = base.B2i32(l == w&255)
	if l == w&255 {
		goto ai
	}
	aC = l
aj:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aC)
	if l == w&255 {
		goto J
	}
	if l&1 != 0 {
		w = l
		goto H
	}
	goto ah
ai:
	aC = 0
	goto aj
}
func Fn6701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aN, d, aO, aP, aQ, aR, aS, S, aT, T, aU, aV, U, aW, aX, aY int32
	var aZ, a0, E, e, F, V, a1, b, p, g, W, X, Y, q, i, Z int32
	var a2, G, H, aa, ab, ac, ad, r, y, ae, I, af, ag, ah, ai, z int32
	var a3, aj, ak, s, j, a4, al, f, J, am, a5, c, t, h, an, ao int32
	var ap, u, k, aq, a6, K, L, ar, as, at, au, v, A, av, N, aw int32
	var ax, ay, az, B, a7, aA, aB, w, l, a8, aC, x int32
	var n, C, aD, aE, aF, O, aG, aH, P, o, D, aI, aJ, aK, Q, aL int64
	var aM, R int64
	_, _, _, _, _, _ = a1, a3, a4, a5, a7, a8
	aN = m.G0
	d = aN - 48
	m.G0 = d
	aO = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if aP&16 == 0 {
		goto h
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aR, 16880272)
	a = m.M
	x = aQ
a:
	m.G0 = d + 48
	return x
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	S = *(*int32)(unsafe.Add(a, uint32(aS+80)))
	if S != 0 {
		goto i
	}
	T = 0
j:
	if T == 0 {
		aU = 0
		aV = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, aV, 16928316)
		a = m.M
		x = aU
		goto a
	}
	U = 0
	aW = Fn524(m, l1, d+4, U)
	a = m.M
	if aW == -1 {
		x = U
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aX < 2 {
		goto k
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[140]))
	Fn4467(m, aZ, 16863129)
	a = m.M
	Fn519(m, d+4)
	a = m.M
	x = aY
	goto a
i:
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	T = base.B2i32(aT != 0)
	goto j
k:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a0 < 2049 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, E)
	a = m.M
	e = l0 + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if F != 0 {
		goto m
	}
	V = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(V)
	if F != 0 {
		a1 = Fn5057(m, e, -1, 1)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	C = base.I64_extend_i32_u(g)
	if uint64(2305843009213693951-n) < uint64(C) {
		goto o
	}
	W = 64
	aD = n & 63
	aE = 0
	X = base.B2i32(aD == aE)
	Y = base.B2i32(n != aE) & X
	if Y != 0 {
		goto p
	}
	q = base.I32_wrap_i64(aD)
q:
	i = W - q
	if uint32(i) < uint32(g) {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
		goto s
	}
	base.MemoryCopy(m, Z+q, p, g)
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	P = n + C
c:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
o:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a3 = base.B2i32(z == 1)
	if z == 1 {
		goto t
	}
	aj = z
u:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aj)
	if z == 1 {
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ak&1 == 0 {
		goto e
	}
	s = ak
v:
	if s&2 == 0 {
		goto w
	}
	Fn5157(m, e, 1905, e)
	a = m.M
d:
	if E != 0 {
		goto x
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn519(m, d+4)
	a = m.M
	x = 19619644
	goto a
l:
	f = l0 + 8
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if J != 0 {
		goto y
	}
	am = 1
z:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(am)
	if J != 0 {
		a5 = Fn5057(m, f, -1, 1)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int64)(unsafe.Add(a, uint32(c)+8))
	D = base.I64_extend_i32_u(h)
	if uint64(2305843009213693951-o) < uint64(D) {
		goto A
	}
	an = 64
	aI = o & 63
	aJ = 0
	ao = base.B2i32(aI == aJ)
	ap = base.B2i32(o != aJ) & ao
	if ap != 0 {
		goto B
	}
	u = base.I32_wrap_i64(aI)
C:
	k = an - u
	if uint32(k) < uint32(h) {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto E
	}
	base.MemoryCopy(m, aq+u, t, h)
E:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	R = o + D
f:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
A:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	a7 = base.B2i32(B == 1)
	if B == 1 {
		goto F
	}
	aA = B
G:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aA)
	if B == 1 {
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aB&1 == 0 {
		goto g
	}
	w = aB
H:
	if w&2 == 0 {
		goto I
	}
	Fn5157(m, f, 1905, f)
	a = m.M
J:
	goto b
m:
	V = F
	goto n
r:
	if q != 0 {
		goto K
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if X^Y != 0 {
		goto L
	}
	Fn8751(m, H, G, 1)
	a = m.M
L:
	aF = C & 63
	if aF == 0 {
		goto M
	}
	aa = base.I32_wrap_i64(aF)
N:
	ab = g - aa
	Fn8751(m, H, p, int32(uint32(ab)>>6))
	a = m.M
	ac = ab & -64
	ad = g - ac
	if ad == 0 {
		goto O
	}
	base.MemoryCopy(m, G, p+ac, ad)
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	P = n + C
	goto c
p:
	q = W
	goto q
K:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		goto P
	}
	base.MemoryCopy(m, r+q, p, i)
P:
	O = n + base.I64_extend_i32_u(i)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	ae = p + i
	if O == 0 {
		goto Q
	}
	Fn8751(m, y, r, 1)
	a = m.M
Q:
	I = g - i
	aG = base.I64_extend_i32_u(I)
	aH = aG & 63
	if aH == 0 {
		goto R
	}
	af = base.I32_wrap_i64(aH)
S:
	ag = I - af
	Fn8751(m, y, ae, int32(uint32(ag)>>6))
	a = m.M
	ah = ag & -64
	ai = I - ah
	if ai == 0 {
		goto T
	}
	base.MemoryCopy(m, r, ae+ah, ai)
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	P = O + aG
	goto c
M:
	aa = 64
	goto N
R:
	af = 64
	goto S
t:
	aj = 0
	goto u
e:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	goto e
w:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a4 = base.B2i32(j == s&255)
	if j == s&255 {
		goto V
	}
	al = j
W:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(al)
	if j == s&255 {
		goto d
	}
	if j&1 != 0 {
		s = j
		goto v
	}
	goto U
V:
	al = 0
	goto W
x:
	Fn5299(m, E)
	a = m.M
	goto b
y:
	am = J
	goto z
D:
	if u != 0 {
		goto X
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao^ap != 0 {
		goto Y
	}
	Fn8751(m, L, K, 1)
	a = m.M
Y:
	aK = D & 63
	if aK == 0 {
		goto Z
	}
	ar = base.I32_wrap_i64(aK)
aa:
	as = h - ar
	Fn8751(m, L, t, int32(uint32(as)>>6))
	a = m.M
	at = as & -64
	au = h - at
	if au == 0 {
		goto ab
	}
	base.MemoryCopy(m, K, t+at, au)
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	R = o + D
	goto f
B:
	u = an
	goto C
X:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		goto ac
	}
	base.MemoryCopy(m, v+u, t, k)
ac:
	Q = o + base.I64_extend_i32_u(k)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	av = t + k
	if Q == 0 {
		goto ad
	}
	Fn8751(m, A, v, 1)
	a = m.M
ad:
	N = h - k
	aL = base.I64_extend_i32_u(N)
	aM = aL & 63
	if aM == 0 {
		goto ae
	}
	aw = base.I32_wrap_i64(aM)
af:
	ax = N - aw
	Fn8751(m, A, av, int32(uint32(ax)>>6))
	a = m.M
	ay = ax & -64
	az = N - ay
	if az == 0 {
		goto ag
	}
	base.MemoryCopy(m, v, av+ay, az)
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	R = Q + aL
	goto f
Z:
	ar = 64
	goto aa
ae:
	aw = 64
	goto af
F:
	aA = 0
	goto G
g:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	goto g
I:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	a8 = base.B2i32(l == w&255)
	if l == w&255 {
		goto ai
	}
	aC = l
aj:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aC)
	if l == w&255 {
		goto J
	}
	if l&1 != 0 {
		w = l
		goto H
	}
	goto ah
ai:
	aC = 0
	goto aj
}
func Fn6718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, C, D, E, F, p, G, q, H, I, r, J, K, L int32
	var N, O, l, c, n, s, P, Q, R, S, T, j, U, t, u, g int32
	var e, V, v, d, o, w, W, X, Y, Z, aa, k, ab, x, y, h int32
	var f, ac, z, i int32
	_, _, _, _, _, _, _, _ = P, T, U, V, W, aa, ab, ac
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto f
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, E, 16880272)
	a = m.M
	i = D
a:
	m.G0 = b + 48
	return i
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = *(*int32)(unsafe.Add(a, uint32(F+80)))
	if p != 0 {
		goto g
	}
	q = 0
h:
	if q == 0 {
		H = 0
		I = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, I, 16928316)
		a = m.M
		i = H
		goto a
	}
	r = 0
	J = Fn524(m, l1, b+4, r)
	a = m.M
	if J == -1 {
		i = r
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K < 2 {
		goto i
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[140]))
	Fn4467(m, N, 16863129)
	a = m.M
	Fn519(m, b+4)
	a = m.M
	i = L
	goto a
g:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	q = base.B2i32(G != 0)
	goto h
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O < 2049 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, l)
	a = m.M
	c = l0 + 8
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if n != 0 {
		goto k
	}
	s = 1
l:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(s)
	if n != 0 {
		P = Fn5057(m, c, -1, 1)
		a = m.M
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn8780(m, Q, R, S)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	U = base.B2i32(j == 1)
	if j == 1 {
		goto m
	}
	t = j
n:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(t)
	if j == 1 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if u&1 == 0 {
		goto d
	}
	g = u
o:
	if g&2 == 0 {
		goto p
	}
	Fn5157(m, c, 1905, c)
	a = m.M
c:
	if l != 0 {
		goto q
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn519(m, b+4)
	a = m.M
	i = 19619644
	goto a
j:
	d = l0 + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o != 0 {
		goto r
	}
	w = 1
s:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(w)
	if o != 0 {
		W = Fn5057(m, d, -1, 1)
		a = m.M
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = Fn8780(m, X, Y, Z)
	a = m.M
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ab = base.B2i32(k == 1)
	if k == 1 {
		goto t
	}
	x = k
u:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(x)
	if k == 1 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y&1 == 0 {
		goto e
	}
	h = y
v:
	if h&2 == 0 {
		goto w
	}
	Fn5157(m, d, 1905, d)
	a = m.M
x:
	goto b
k:
	s = n
	goto l
m:
	t = 0
	goto n
d:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto d
p:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	V = base.B2i32(e == g&255)
	if e == g&255 {
		goto z
	}
	v = e
A:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	if e == g&255 {
		goto c
	}
	if e&1 != 0 {
		g = e
		goto o
	}
	goto y
z:
	v = 0
	goto A
q:
	Fn5299(m, l)
	a = m.M
	goto b
r:
	w = o
	goto s
t:
	x = 0
	goto u
e:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto e
w:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ac = base.B2i32(f == h&255)
	if f == h&255 {
		goto C
	}
	z = f
D:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(z)
	if f == h&255 {
		goto x
	}
	if f&1 != 0 {
		h = f
		goto v
	}
	goto B
C:
	z = 0
	goto D
}
func Fn6726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, C, D, E, F, p, G, q, H, I, r, J, K, L int32
	var N, O, l, c, n, s, P, Q, R, S, T, j, U, t, u, g int32
	var e, V, v, d, o, w, W, X, Y, Z, aa, k, ab, x, y, h int32
	var f, ac, z, i int32
	_, _, _, _, _, _, _, _ = P, T, U, V, W, aa, ab, ac
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto f
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, E, 16880272)
	a = m.M
	i = D
a:
	m.G0 = b + 48
	return i
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = *(*int32)(unsafe.Add(a, uint32(F+80)))
	if p != 0 {
		goto g
	}
	q = 0
h:
	if q == 0 {
		H = 0
		I = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, I, 16928316)
		a = m.M
		i = H
		goto a
	}
	r = 0
	J = Fn524(m, l1, b+4, r)
	a = m.M
	if J == -1 {
		i = r
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K < 2 {
		goto i
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[140]))
	Fn4467(m, N, 16863129)
	a = m.M
	Fn519(m, b+4)
	a = m.M
	i = L
	goto a
g:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	q = base.B2i32(G != 0)
	goto h
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O < 2049 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, l)
	a = m.M
	c = l0 + 8
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if n != 0 {
		goto k
	}
	s = 1
l:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(s)
	if n != 0 {
		P = Fn5057(m, c, -1, 1)
		a = m.M
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn8789(m, Q, R, S)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	U = base.B2i32(j == 1)
	if j == 1 {
		goto m
	}
	t = j
n:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(t)
	if j == 1 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if u&1 == 0 {
		goto d
	}
	g = u
o:
	if g&2 == 0 {
		goto p
	}
	Fn5157(m, c, 1905, c)
	a = m.M
c:
	if l != 0 {
		goto q
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn519(m, b+4)
	a = m.M
	i = 19619644
	goto a
j:
	d = l0 + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o != 0 {
		goto r
	}
	w = 1
s:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(w)
	if o != 0 {
		W = Fn5057(m, d, -1, 1)
		a = m.M
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = Fn8789(m, X, Y, Z)
	a = m.M
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ab = base.B2i32(k == 1)
	if k == 1 {
		goto t
	}
	x = k
u:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(x)
	if k == 1 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y&1 == 0 {
		goto e
	}
	h = y
v:
	if h&2 == 0 {
		goto w
	}
	Fn5157(m, d, 1905, d)
	a = m.M
x:
	goto b
k:
	s = n
	goto l
m:
	t = 0
	goto n
d:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto d
p:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	V = base.B2i32(e == g&255)
	if e == g&255 {
		goto z
	}
	v = e
A:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	if e == g&255 {
		goto c
	}
	if e&1 != 0 {
		g = e
		goto o
	}
	goto y
z:
	v = 0
	goto A
q:
	Fn5299(m, l)
	a = m.M
	goto b
r:
	w = o
	goto s
t:
	x = 0
	goto u
e:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto e
w:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ac = base.B2i32(f == h&255)
	if f == h&255 {
		goto C
	}
	z = f
D:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(z)
	if f == h&255 {
		goto x
	}
	if f&1 != 0 {
		h = f
		goto v
	}
	goto B
C:
	z = 0
	goto D
}
func Fn6741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, C, D, E, F, p, G, q, H, I, r, J, K, L int32
	var N, O, l, c, n, s, P, Q, R, S, T, j, U, t, u, g int32
	var e, V, v, d, o, w, W, X, Y, Z, aa, k, ab, x, y, h int32
	var f, ac, z, i int32
	_, _, _, _, _, _, _, _ = P, T, U, V, W, aa, ab, ac
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto f
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, E, 16880272)
	a = m.M
	i = D
a:
	m.G0 = b + 48
	return i
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = *(*int32)(unsafe.Add(a, uint32(F+80)))
	if p != 0 {
		goto g
	}
	q = 0
h:
	if q == 0 {
		H = 0
		I = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, I, 16928316)
		a = m.M
		i = H
		goto a
	}
	r = 0
	J = Fn524(m, l1, b+4, r)
	a = m.M
	if J == -1 {
		i = r
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K < 2 {
		goto i
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[140]))
	Fn4467(m, N, 16863129)
	a = m.M
	Fn519(m, b+4)
	a = m.M
	i = L
	goto a
g:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	q = base.B2i32(G != 0)
	goto h
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O < 2049 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, l)
	a = m.M
	c = l0 + 8
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if n != 0 {
		goto k
	}
	s = 1
l:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(s)
	if n != 0 {
		P = Fn5057(m, c, -1, 1)
		a = m.M
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn8802(m, Q, R, S)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	U = base.B2i32(j == 1)
	if j == 1 {
		goto m
	}
	t = j
n:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(t)
	if j == 1 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if u&1 == 0 {
		goto d
	}
	g = u
o:
	if g&2 == 0 {
		goto p
	}
	Fn5157(m, c, 1905, c)
	a = m.M
c:
	if l != 0 {
		goto q
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn519(m, b+4)
	a = m.M
	i = 19619644
	goto a
j:
	d = l0 + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o != 0 {
		goto r
	}
	w = 1
s:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(w)
	if o != 0 {
		W = Fn5057(m, d, -1, 1)
		a = m.M
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = Fn8802(m, X, Y, Z)
	a = m.M
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ab = base.B2i32(k == 1)
	if k == 1 {
		goto t
	}
	x = k
u:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(x)
	if k == 1 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y&1 == 0 {
		goto e
	}
	h = y
v:
	if h&2 == 0 {
		goto w
	}
	Fn5157(m, d, 1905, d)
	a = m.M
x:
	goto b
k:
	s = n
	goto l
m:
	t = 0
	goto n
d:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto d
p:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	V = base.B2i32(e == g&255)
	if e == g&255 {
		goto z
	}
	v = e
A:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	if e == g&255 {
		goto c
	}
	if e&1 != 0 {
		g = e
		goto o
	}
	goto y
z:
	v = 0
	goto A
q:
	Fn5299(m, l)
	a = m.M
	goto b
r:
	w = o
	goto s
t:
	x = 0
	goto u
e:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto e
w:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ac = base.B2i32(f == h&255)
	if f == h&255 {
		goto C
	}
	z = f
D:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(z)
	if f == h&255 {
		goto x
	}
	if f&1 != 0 {
		h = f
		goto v
	}
	goto B
C:
	z = 0
	goto D
}
func Fn6973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aS, d, e, T, U, h, aT, i, V, aU, j, aV, v, aW, W, X int32
	var w, Y, Z, aX, x, aY, aa, aZ, a0, a1, a2, k, ab, a3, a4, a5 int32
	var ac, y, l, z, A, ad, ae, af, B, ag, a6, ah, C, D, n, ai int32
	var a7, o, a8, E, a9, aj, ak, F, al, am, ba, G, bb, an, bc, bd int32
	var be, bf, p, ao, bg, bh, bi, ap, bj, bk, aq, bl, b, bm, bn, bo int32
	var ar, bp, f, bq, q, br, as, at, bs, bt, bu, bv, bw, au, H, r int32
	var I, J, av, aw, ax, K, ay, bx, az, L, N, by, bz, bA, bB, bC int32
	var aA, aB, s, bD, bE, c, bF, aC, aD, O, aE, t, aF, aG, P, aH int32
	var Q, aI, aJ, aK, u, aL, bG, aM, bH, R, aN, bI, S, aO, aP, aQ int32
	var aR, bJ, g int32
	_, _, _, _, _, _, _, _, _ = a2, a4, bf, bh, bp, bv, bC, bF, bI
	aS = m.G0
	d = aS - 16
	m.G0 = d
	if l2 == 0 {
		goto e
	}
	if l3 != 1 {
		goto e
	}
	if l4 == 0 {
		h = l2
		goto u
	}
e:
	e = 0
	T = 1
	U = Fn4625(m, l2, l3, e, l4, 19880632, T, T, e, e, d+12)
	a = m.M
	if U == e {
		g = e
		goto a
	}
	h = U
u:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	V = 19879096
	aU = m.G0
	j = aU - 16
	m.G0 = j
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(i+85))))
	if aV&2 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(i+448)))
	if v == 0 {
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if aW == V {
		k = v
		goto g
	}
v:
	W = *(*int32)(unsafe.Add(a, uint32(i+172)))
	X = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if X < 2 {
		goto f
	}
	w = W + 20
	Y = X + -1
w:
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(Z+85))))
	if aX&2 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(Z+448)))
	if x == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x+44)))
	if aY == V {
		k = x
		goto g
	}
h:
	aa = Y + -1
	if aa != 0 {
		w = w + 4
		Y = aa
		goto w
	}
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[11]))
	a2 = Fn4454(m, a1, 16899538, j)
	a = m.M
	k = a0
g:
	m.G0 = j + 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if ab == 19619052 {
		goto i
	}
	a3 = Fn2866(m, ab, 19619052)
	a = m.M
	if a3 != 0 {
		goto i
	}
	a4 = Fn4492(m)
	a = m.M
	ac = 0
x:
	y = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	l = *(*int32)(unsafe.Add(a, uint32(ac+52)))
	if y == l {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(y+172)))
	if z != 0 {
		goto y
	}
	A = y
z:
	if A != l {
		goto A
	}
	D = 1
k:
	if D != 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = 19879096
	a7 = m.G0
	o = a7 - 16
	m.G0 = o
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(n+85))))
	if a8&2 == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(n+448)))
	if E == 0 {
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E+44)))
	if a9 == ai {
		p = E
		goto m
	}
B:
	aj = *(*int32)(unsafe.Add(a, uint32(n+172)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if ak < 2 {
		goto l
	}
	F = aj + 20
	al = ak + -1
C:
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(am+85))))
	if ba&2 == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(am+448)))
	if G == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G+44)))
	if bb == ai {
		p = G
		goto m
	}
n:
	an = al + -1
	if an != 0 {
		F = F + 4
		al = an
		goto C
	}
l:
	bc = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[11]))
	bf = Fn4454(m, be, 16899538, o)
	a = m.M
	p = bd
m:
	m.G0 = o + 16
	ao = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ao == 19619052 {
		goto o
	}
	bg = Fn2866(m, ao, 19619052)
	a = m.M
	if bg != 0 {
		goto o
	}
	bh = Fn4492(m)
	a = m.M
	ap = 0
D:
	bj = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	bl = m.G0
	b = bl - 16
	m.G0 = b
	bm = *(*int32)(unsafe.Add(a, _consts[11]))
	if aq != 19619644 {
		goto E
	}
	ar = 16896318
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(b))) = 16921600
	bp = Fn4454(m, bm, 16823403, b)
	a = m.M
	m.G0 = b + 16
	g = 0
a:
	m.G0 = d + 16
	return g
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ac = a5
	goto x
j:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	bq = m.G0
	q = bq - 16
	m.G0 = q
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if br&2 != 0 {
		goto G
	}
	at = 16893528
H:
	bs = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[11]))
	bv = Fn4454(m, bu, at, q)
	a = m.M
	au = bt
I:
	m.G0 = q + 16
	H = *(*int32)(unsafe.Add(a, uint32(f+4)))
	r = *(*int32)(unsafe.Add(a, uint32(au+52)))
	if H == r {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(H+172)))
	if I != 0 {
		goto J
	}
	J = H
K:
	if J != r {
		goto L
	}
	N = 1
q:
	if N != 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[11]))
	bC = Fn4454(m, bB, 17031177, d)
	a = m.M
	g = bA
	goto a
b:
	D = C
	goto k
y:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if af < 1 {
		C = ae
		goto b
	}
	B = z + 16
	ag = af
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a6 == l {
		goto N
	}
	ah = ag + -1
	if ah == 0 {
		C = ae
		goto b
	}
	B = B + 4
	ag = ah
	goto M
O:
	C = base.B2i32(l == 19638760)
	goto b
A:
	ad = *(*int32)(unsafe.Add(a, uint32(A+128)))
	if ad != 0 {
		A = ad
		goto z
	}
	goto O
N:
	D = 1
	goto k
o:
	bi = *(*int32)(unsafe.Add(a, uint32(p+12)))
	ap = bi
	goto D
E:
	bn = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	ar = bo
	goto F
P:
	bw = *(*int32)(unsafe.Add(a, uint32(as+12)))
	au = bw
	goto I
G:
	as = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if as != 0 {
		goto P
	}
	at = 16899772
	goto H
p:
	aA = 0
	aB = l0 + 20
	s = *(*int32)(unsafe.Add(a, uint32(aB)))
	if s == aA {
		goto Q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aD = bD
	O = s
	aE = bE
R:
	t = aE + 1
	if t <= aD {
		goto r
	}
	aF = 3
	if t < 9 {
		goto S
	}
	aG = 6
T:
	P = t>>(uint(aF)%32) + t + aG
	if 536870911 < uint32(P) {
		goto s
	}
	aH = 1
	if uint32(aH) < uint32(P) {
		goto U
	}
	Q = aH
V:
	aI = Q << 2
	aJ = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if aJ == O+16 {
		goto W
	}
	aK = Fn2581(m, aJ, aI)
	a = m.M
	if aK != 0 {
		R = aK
		goto c
	}
s:
	bI = Fn4493(m)
	a = m.M
	S = -1
t:
	if S < 0 {
		g = aA
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aO + 1
X:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aQ = aP + 4
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	*(*int32)(unsafe.Add(a, uint32(bJ+aR<<2))) = f
	g = 19619644
	goto a
d:
	N = L
	goto q
J:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if ax < 1 {
		L = aw
		goto d
	}
	K = I + 16
	ay = ax
Y:
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if bx == r {
		goto Z
	}
	az = ay + -1
	if az == 0 {
		L = aw
		goto d
	}
	K = K + 4
	ay = az
	goto Y
aa:
	L = base.B2i32(r == 19638760)
	goto d
L:
	av = *(*int32)(unsafe.Add(a, uint32(J+128)))
	if av != 0 {
		J = av
		goto K
	}
	goto aa
Z:
	N = 1
	goto q
Q:
	c = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB))) = c
	if c == 0 {
		bF = Fn4493(m)
		a = m.M
		S = -1
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = c + 16
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aC
	aD = aC
	O = c
	aE = 0
	goto R
r:
	S = 0
	goto t
S:
	aG = aF
	goto T
U:
	Q = P
	goto V
c:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(aN+12))) = R
	*(*int32)(unsafe.Add(a, uint32(aN+8))) = Q
	goto r
W:
	u = Fn2579(m, aI)
	a = m.M
	if u == 0 {
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bG = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = bG << 2
	if aM == 0 {
		R = u
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	base.MemoryCopy(m, u, bH, aM)
	R = u
	goto c
}
func Fn6977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var J, j, K, h, k, e, o, p, q, L, b, N, r, O, f, l int32
	var s, P, Q, R, t, S, T, U, u, V, v, W, g, w, X, Y int32
	var x, d, Z, i, aa, y, z, ab, ac, ad, ae, af, A, ag, n, c int32
	var B, C, D, E, F, ah, G, H, I int32
	_, _ = ae, ah
	J = m.G0
	j = J - 16
	m.G0 = j
	if l4 == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	k = K
c:
	e = 0
	o = Fn4625(m, l2, l3, e, l4, 19880748, e, 1, e, e, j+12)
	a = m.M
	if o == e {
		I = e
		goto g
	}
	p = o
	q = k
h:
	if l3 == 0-q {
		b = 19619644
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	b = L
i:
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	r = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if r&268435456 == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if O != 1 {
		d = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+16)))
	l = f & 32
	switch int32(uint32(f)>>2)&7 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if l == 0 {
		goto m
	}
	if f&64 != 0 {
		goto n
	}
	u = 28
o:
	v = b + u
p:
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	g = W
b:
	if g == 42 {
		goto q
	}
	w = b
r:
	d = w
a:
	Z = m.G0
	i = Z - 16
	m.G0 = i
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if aa&2 != 0 {
		goto s
	}
	z = 16893528
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	ae = Fn4454(m, ad, z, i)
	a = m.M
	A = ac
u:
	m.G0 = i + 16
	ag = *(*int32)(unsafe.Add(a, uint32(A+56)))
	n = 0
	c = Fn4588(m, ag)
	a = m.M
	if c == n {
		G = n
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = n
	*(*int32)(unsafe.Add(a, uint32(c+24))) = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l0
	D = Fn2579(m, 64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = D
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	ah = Fn4493(m)
	a = m.M
	H = 0
y:
	I = H
g:
	m.G0 = j + 16
	return I
f:
	h = 0
	if l2 == h {
		k = h
		goto c
	}
	if uint32(l3) < 2 {
		p = l2
		q = h
		goto h
	}
	k = h
	goto c
j:
	if r&134217728 == 0 {
		d = b
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if X != 1 {
		d = b
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if Y == 42 {
		goto z
	}
	x = b
A:
	d = x
	goto a
l:
	if l == 0 {
		goto B
	}
	if f&64 != 0 {
		goto C
	}
	t = 28
D:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(b+t))))
	g = S
	goto b
k:
	if l == 0 {
		goto E
	}
	if f&64 != 0 {
		goto F
	}
	s = 28
G:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
	g = P
	goto b
E:
	Q = *(*int32)(unsafe.Add(a, uint32(b+28)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	g = R
	goto b
F:
	s = 20
	goto G
B:
	T = *(*int32)(unsafe.Add(a, uint32(b+28)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	g = U
	goto b
C:
	t = 20
	goto D
m:
	V = *(*int32)(unsafe.Add(a, uint32(b+28)))
	v = V
	goto p
n:
	u = 20
	goto o
q:
	w = 19619644
	goto r
z:
	x = 19619644
	goto A
H:
	af = *(*int32)(unsafe.Add(a, uint32(y+12)))
	A = af
	goto u
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if y != 0 {
		goto H
	}
	z = 16899772
	goto t
d:
	H = G
	goto y
x:
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 34359738368
	Fn4583(m, c)
	a = m.M
	G = c
	goto d
}
func Fn7015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, x, f, y, z, A, B, k, C, l, g, D, h, E, F int32
	var G, H, I, J, K, L, N, O, P, n, o, p, q, r, s, t int32
	var b, Q, R, S, T, U, u, V, v, w, i, W, j, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, c int32
	if l3 < 1048577 {
		s = l2
		t = l3
		goto b
	}
	d = l2
	e = l3
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	f = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	z = *(*int32)(unsafe.Add(a, uint32(y+36)))
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, d, 1048576, f)
	a = m.M
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if k == f {
		l = f
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(k+4)))
	l = C
f:
	if l != 0 {
		c = 0
		goto a
	}
	if A != 0 {
		goto g
	}
	g = l1 + 8
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	h = l0 + 72
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(E+24)))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(I+32)))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(N+28)))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	n = 0
	Fn7017(m, l0, G, K, P, n)
	a = m.M
	return n
a:
	return c
b:
	b = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	S = *(*int32)(unsafe.Add(a, uint32(R+36)))
	T = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, Q, s, t, b)
	a = m.M
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if u == b {
		v = b
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = V
h:
	if v != 0 {
		c = b
		goto a
	}
	if T != 0 {
		c = 19619644
		goto a
	}
	w = 0
	i = l1 + 8
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	j = l0 + 72
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+24)))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+32)))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+28)))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	Fn7017(m, l0, Z, ad, ah, w)
	a = m.M
	c = w
	goto a
c:
	s = r
	t = q
	goto b
g:
	o = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, _consts[46])) = p
	if p != 0 {
		goto d
	}
	Fn2323(m, 19619644)
	a = m.M
d:
	q = e + -1048576
	r = d + 1048576
	if 2097152 < e {
		d = r
		e = q
		goto e
	}
	goto c
	goto c
}
func Fn7016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, c, u, d, v, w, x, y, h, z, i, e, A, f int32
	var B, C, D, E, F, G, H, I, J, K, L, j, N, O, P, k int32
	var l, Q, n, b, o, R, p, q, S, T, g int32
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if r == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, t, 16929156)
		a = m.M
		return s
	}
	c = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	v = *(*int32)(unsafe.Add(a, uint32(d+72)))
	w = *(*int32)(unsafe.Add(a, uint32(v+36)))
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, 17038680, c, 1)
	a = m.M
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if h == c {
		i = c
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = z
d:
	if i != 0 {
		g = c
		goto a
	}
	if x != 0 {
		goto e
	}
	e = l0 + 8
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	f = d + 72
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(B+24)))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(F+32)))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(J+28)))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	j = 0
	Fn7017(m, d, D, H, L, j)
	a = m.M
	return j
a:
	return g
e:
	N = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	O = *(*int32)(unsafe.Add(a, uint32(N+4)))
	P = *(*int32)(unsafe.Add(a, uint32(d+60)))
	if O != P {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, _consts[46])) = l
	if l != 0 {
		goto b
	}
	Fn2323(m, 19619644)
	a = m.M
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	n = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if n != 0 {
		goto g
	}
	b = 19619644
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		g = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
	return b
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if R != 0 {
		goto i
	}
	return 19619644
g:
	b = n
	goto h
i:
	p = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, _consts[46])) = q
	if q != 0 {
		goto c
	}
	Fn2323(m, 19619644)
	a = m.M
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	T = Fn888(m, S)
	a = m.M
	g = T
	goto a
}
func Fn7096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, p, q, c, e, X, Y, B, Z, aa, f, r, ab, ac, s, C int32
	var k, ad, ae, D, af, ag, g, t, ah, ai, u, E, d, l, F, v int32
	var aj, G, o, H, I, n, ak, al, J, am, an, h, w, ao, ap, x int32
	var K, y, L, N, aq, O, i, ar, as, P, at, au, j, z, av, aw int32
	var A, Q, R, S, ax, T, U, V, b int32
	if !(1 <= l3) {
		return 0
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = l3
	q = W
n:
	c = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	e = c & 255
	if c < 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(X) < uint32(e) {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	B = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < Y-B {
		f = B
		goto c
	}
p:
	Z = Fn3247(m, l4, 1, e)
	a = m.M
	if 0 <= Z {
		goto q
	}
	C = -1
r:
	if C < 0 {
		goto b
	}
s:
	R = 1
	S = -1
t:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = ax + R
	*(*int32)(unsafe.Add(a, uint32(l2))) = T
	U = 0
	V = p + S
	if U < V {
		p = V
		q = T
		goto n
	}
	b = U
a:
	return b
d:
	R = 2
	S = -2
	goto t
b:
	b = -4
	goto a
o:
	if 62 < uint32((c+95)&255) {
		goto u
	}
	k = e + 65216
	ad = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(ad) < uint32(k) {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	D = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < ae-D {
		g = D
		goto e
	}
v:
	af = Fn3247(m, l4, 1, k)
	a = m.M
	if 0 <= af {
		goto w
	}
	E = -1
x:
	if 0 <= E {
		goto s
	}
	goto b
c:
	r = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch ab + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(r+f<<2))) = e
	s = f
f:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = s + 1
	C = 0
	goto r
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	f = aa
	goto c
z:
	*(*uint16)(unsafe.Add(a, uint32(r+f<<1))) = uint16(e)
	s = f
	goto f
y:
	*(*uint8)(unsafe.Add(a, uint32(r+f))) = uint8(e)
	ac = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	s = ac
	goto f
u:
	if base.B2i32(c != -128)&base.B2i32(uint32(c) < 4294967200) != 0 {
		goto g
	}
	if uint32((c+32)&255) <= 10 {
		goto g
	}
	return 1
e:
	t = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch ah + -1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(t+g<<2))) = k
	u = g
h:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = u + 1
	E = 0
	goto x
w:
	ag = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	g = ag
	goto e
B:
	*(*uint16)(unsafe.Add(a, uint32(t+g<<1))) = uint16(k)
	u = g
	goto h
A:
	*(*uint8)(unsafe.Add(a, uint32(t+g))) = uint8(k)
	ai = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	u = ai
	goto h
g:
	if p == 1 {
		return -2
	}
	d = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(q+d))))
	if uint32(l) < 64 {
		b = d
		goto a
	}
	if uint32(l+-253) < 3 {
		b = d
		goto a
	}
	if l == 127 {
		b = d
		goto a
	}
	if base.I32_extend8_s(l) < 0 {
		goto C
	}
	F = -64
D:
	v = F + l
	aj = base.B2i32(93 < uint32(v&255))
	if 93 < uint32(v&255) {
		goto E
	}
	G = 33
F:
	o = (G + v) & 255
	if uint32(c) < 4294967264 {
		goto G
	}
	H = 63
H:
	I = (H+c)<<1 | aj
	if I&255 != 0 {
		goto i
	}
	if o != 64 {
		goto i
	}
	n = 65340
	ak = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(ak) < uint32(n) {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	J = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < al-J {
		h = J
		goto j
	}
I:
	am = Fn3247(m, l4, 1, n)
	a = m.M
	if 0 <= am {
		goto J
	}
	K = -1
K:
	if K < 0 {
		goto b
	}
	goto d
C:
	F = -65
	goto D
E:
	G = -61
	goto F
i:
	y = (I + 33) & 255 << 3
	L = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[141])))
	if L == 0 {
		b = d
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[142]))))
	if uint32(o) < uint32(N) {
		b = d
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[143]))))
	if uint32(aq) < uint32(o) {
		b = d
		goto a
	}
	O = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(L+(o-N)<<(uint(O)%32)))))
	if i == 65534 {
		b = O
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(ar) < uint32(i) {
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	P = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < as-P {
		j = P
		goto k
	}
L:
	at = Fn3247(m, l4, 1, i)
	a = m.M
	if 0 <= at {
		goto M
	}
	Q = -1
N:
	if 0 <= Q {
		goto d
	}
	goto b
G:
	H = 127
	goto H
j:
	w = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch ao + -1 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(w+h<<2))) = n
	x = h
l:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = x + 1
	K = 0
	goto K
J:
	an = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	h = an
	goto j
P:
	*(*uint16)(unsafe.Add(a, uint32(w+h<<1))) = uint16(n)
	x = h
	goto l
O:
	*(*uint8)(unsafe.Add(a, uint32(w+h))) = uint8(n)
	ap = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	x = ap
	goto l
k:
	z = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	av = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch av + -1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(z+j<<2))) = i
	A = j
m:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = A + 1
	Q = 0
	goto N
M:
	au = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	j = au
	goto k
R:
	*(*uint16)(unsafe.Add(a, uint32(z+j<<1))) = uint16(i)
	A = j
	goto m
Q:
	*(*uint8)(unsafe.Add(a, uint32(z+j))) = uint8(i)
	aw = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	A = aw
	goto m
}
func Fn7175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var L, b, c, q, r, s, h, t, u, N, v, O, k, P, Q, R int32
	var i, S, w, x, T, U, V, W, X, y, Y, l, n, d, Z, z int32
	var A, e, aa, j, B, C, o, D, E, f, F, G, H, ab, p, ac int32
	var I, ad, J, K, g int32
	_ = W
	L = m.G0
	b = L - 16
	m.G0 = b
	if l2 == 0 {
		goto c
	}
	if l3 != 1 {
		goto c
	}
	if l4 == 0 {
		s = l2
		goto g
	}
c:
	c = 0
	q = 1
	r = Fn4625(m, l2, l3, c, l4, 19883684, q, q, c, c, b+4)
	a = m.M
	if r == c {
		g = c
		goto a
	}
	s = r
g:
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(h+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if N&32 != 0 {
		k = t
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if v == 0 {
		k = t
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(v+12)))
	k = base.B2i32(O != 0)
d:
	if k != 0 {
		goto h
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, Q, 16798628)
	a = m.M
	g = P
a:
	m.G0 = b + 16
	return g
h:
	R = m.G0
	i = R - 16
	m.G0 = i
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if S&2 != 0 {
		goto i
	}
	x = 16893528
j:
	T = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	W = Fn4454(m, V, x, i)
	a = m.M
	y = U
k:
	m.G0 = i + 16
	Y = Fn581(m, h)
	a = m.M
	if Y < 1 {
		goto l
	}
	l = 0
	n = l
m:
	d = Fn508(m, h, n)
	a = m.M
	if d == 0 {
		g = l
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(y+20)))
	z = 1
	A = 0
	e = Fn7147(m, l0, d, A)
	a = m.M
	if e == A {
		f = z
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	j = Fn920(m, Z, b+8, -2147483646, 0)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	if j == 0 {
		f = z
		goto b
	}
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		f = o
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		f = o
		goto b
	}
	Fn2323(m, j)
	a = m.M
	f = o
b:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	if f != 0 {
		g = l
		goto a
	}
	H = n + 1
	ab = Fn581(m, h)
	a = m.M
	if H < ab {
		n = H
		goto m
	}
l:
	p = 0
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(ac+88)))
	if I == p {
		J = p
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = ad
n:
	if J != 0 {
		goto o
	}
	K = 19619644
p:
	g = K
	goto a
q:
	X = *(*int32)(unsafe.Add(a, uint32(w+12)))
	y = X
	goto k
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if w != 0 {
		goto q
	}
	x = 16899772
	goto j
o:
	K = p
	goto p
}
func Fn7181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, p, e, A, B, C, b, D, E, F, q, G, r, H, I, J int32
	var d, f, s, K, L, N, t, O, P, Q, u, R, v, S, c, g int32
	var h, i, j, T, U, k, l, V, W, n, w, X, Y, x, Z, y int32
	var o int32
	_, _ = G, J
	z = m.G0
	p = 16
	e = z - p
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if B&p != 0 {
		goto c
	}
	C = m.G0
	b = C - 16
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	if l1 != 19619644 {
		goto d
	}
	q = 16896318
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16842761
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(b))) = 16871913
	G = Fn4454(m, D, 16823403, b)
	a = m.M
	m.G0 = b + 16
	o = 0
b:
	m.G0 = e + 16
	return o
c:
	r = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if r == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = Fn4454(m, I, 16917679, e)
	a = m.M
	o = H
	goto b
d:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	q = F
	goto e
f:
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
	u = 28
k:
	v = l1 + u
l:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	c = S
a:
	g = 345
	h = 0
m:
	i = base.I32_div_s(g+h, int32(2))
	j = i * 12
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	if uint32(T) <= uint32(c) {
		goto n
	}
	k = i + -1
	l = h
o:
	if l <= k {
		g = k
		h = l
		goto m
	}
	n = 16871973
p:
	w = Fn9540(m, n)
	a = m.M
	if -1 < w {
		goto q
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, Y, 16876201)
	a = m.M
	y = X
r:
	o = y
	goto b
h:
	if f == 0 {
		goto s
	}
	if d&64 != 0 {
		goto t
	}
	t = 28
u:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l1+t))))
	c = O
	goto a
g:
	if f == 0 {
		goto v
	}
	if d&64 != 0 {
		goto w
	}
	s = 28
x:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1+s))))
	c = K
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	c = N
	goto a
w:
	s = 20
	goto x
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	c = Q
	goto a
t:
	t = 20
	goto u
i:
	R = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	v = R
	goto l
j:
	u = 20
	goto k
y:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[145]))))
	W = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[146])))
	n = W
	goto p
n:
	U = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	if uint32(c) <= uint32(U) {
		goto y
	}
	k = g
	l = i + 1
	goto o
q:
	x = 0
	Z = Fn3308(m, n, w, 1, x, x)
	a = m.M
	y = Z
	goto r
}
func Fn7201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, E, c, F, G, H, d, I, J, K, o, L, p, b, N, O int32
	var P, e, Q, R, S, q, T, U, r, V, s, W, t, X, Y, Z int32
	var aa, g, h, u, v, f, ab, w, i, x, y, z, ac, ad, ae, A int32
	var af, ag, ah, ai, j, B, C, k, l, D int32
	_, _, _ = L, T, ai
	if l2 == 2 {
		goto e
	}
	n = 2
	E = Fn4626(m, 16923723, l2, n, n)
	a = m.M
	if E == 0 {
		return 0
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(c+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if G&16 != 0 {
		goto f
	}
	H = m.G0
	d = H - 16
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	if c != 19619644 {
		goto g
	}
	o = 16896318
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(d))) = 16923723
	L = Fn4454(m, I, 16823403, d)
	a = m.M
	m.G0 = d + 16
	return 0
f:
	p = 4
	b = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	N = *(*int32)(unsafe.Add(a, uint32(b+p)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&16 != 0 {
		goto i
	}
	P = m.G0
	e = P - 16
	m.G0 = e
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	if b != 19619644 {
		goto j
	}
	q = 16896318
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16982844
	*(*int32)(unsafe.Add(a, uint32(e))) = 16923723
	T = Fn4454(m, Q, 16823403, e)
	a = m.M
	m.G0 = e + 16
	return 0
g:
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J+12)))
	o = K
	goto h
i:
	U = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if U != 0 {
		goto l
	}
	return 19571608
j:
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+12)))
	q = S
	goto k
l:
	r = 0
	V = Fn3444(m, c, 16974198)
	a = m.M
	if V == r {
		g = 1
		h = r
		goto b
	}
	s = 1
	W = Fn3444(m, c, 16974030)
	a = m.M
	if W != 0 {
		goto m
	}
	g = 1
	h = s
b:
	u = Fn7202(m, l0, b, g, h, 0)
	a = m.M
	if u != 1 {
		k = u
		goto a
	}
	if g != 0 {
		goto n
	}
	v = 3201
o:
	f = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, h)
	a = m.M
	if f != 0 {
		goto p
	}
	return 0
m:
	t = 0
	X = Fn3444(m, c, 16972978)
	a = m.M
	if X == 0 {
		g = t
		h = 0
		goto b
	}
	Y = Fn3444(m, c, 16972789)
	a = m.M
	if Y == 0 {
		g = t
		h = s
		goto b
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aa, 16866879)
	a = m.M
	return Z
a:
	if k != 0 {
		goto q
	}
	l = 19571608
r:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = D + 1
s:
	return l
p:
	ab = m.G0
	w = 16
	i = ab - w
	m.G0 = i
	x = 4
	y = *(*int32)(unsafe.Add(a, uint32(f+x)))
	z = *(*int32)(unsafe.Add(a, uint32(b+x)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if ac&w == 0 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if ad&16 == 0 {
		goto c
	}
	if b != f {
		goto t
	}
	j = 0
d:
	m.G0 = i + 16
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		k = j
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		k = j
		goto a
	}
	Fn2323(m, f)
	a = m.M
	k = j
	goto a
n:
	v = 3200
	goto o
c:
	A = 12
	af = *(*int32)(unsafe.Add(a, uint32(y+A)))
	ag = *(*int32)(unsafe.Add(a, uint32(z+A)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = af
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	ai = Fn4454(m, ah, 16831626, i)
	a = m.M
	j = -1
	goto d
t:
	ae = Fn3443(m, b, f)
	a = m.M
	j = ae
	goto d
q:
	l = 19571624
	goto r
}
func Fn7319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, j, k, l, e, A, B, f, C, n, D, E, o, p, q, F int32
	var g, r, h, s, d, t, u, i, v, b, G, H, w, x, y, c int32
	z = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	switch z + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Fn4467(m, C, 16985990)
	a = m.M
	return -1
a:
	return c
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4458(m, H, G, b)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w <= 1073741823 {
		goto e
	}
	return -1
d:
	n = l1 + 58
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	E = D & 254
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(E)
	o = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if o == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if p != 0 {
		goto g
	}
	q = 19619644
h:
	F = Fn1183(m, o, q)
	a = m.M
	if 0 <= F {
		goto i
	}
	return -1
c:
	j = l1 + 44
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		*(*int32)(unsafe.Add(a, uint32(j))) = 0
		b = k
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if e == 0 {
		goto j
	}
	if e != 19619644 {
		goto k
	}
j:
	A = Fn888(m, l)
	a = m.M
	f = A
l:
	if f != 0 {
		b = f
		goto b
	}
	return -1
k:
	B = Fn903(m, l, e)
	a = m.M
	f = B
	goto l
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	c = 0
	goto a
i:
	g = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	h = 1
	s = l1 + 28
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if d == 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		c = h
		goto a
	}
	Fn2323(m, d)
	a = m.M
	return 1
g:
	q = p
	goto h
e:
	x = -1
	y = w + x
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		c = x
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return -1
}
func Fn7332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, b int32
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0+36)))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0+40)))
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
	x = *(*int32)(unsafe.Add(a, uint32(l0+44)))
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
	z = *(*int32)(unsafe.Add(a, uint32(l0+48)))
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
	B = Fn2065(m, l0, l1, l2)
	a = m.M
	b = B
a:
	return b
}
func Fn7367(m *base.Module, l0 int32) {
	a := m.M
	var ap, j, aq, ar, as, at, z, au, av, k, l, aw, ax, A, e, B int32
	var C, D, E, F, r, G, ay, H, az, b, I, J, aA, aB, K, aC int32
	var c, aD, s, aE, aF, aG, L, N, aH, t, aI, u, aJ, aK, aL, O int32
	var P, aM, v, n, aN, w, aO, aP, aQ, Q, R, aR, x, aS, f, o int32
	var aT, S, y, T, U, V, W, X, Y, Z, aa, aU, aV, ab, p, ac int32
	var ad, aW, g, ae, af, aX, aY, d, aZ, a0, h, a1, a2, a3, a4, ag int32
	var a5, a6, i, q, ah, ai, aj, ak, al, am, an, ao int32
	ap = m.G0
	j = ap - 16
	m.G0 = j
	aq = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if aq != 0 {
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+58))))
	if ar&8 == 0 {
		goto c
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	z = at + 88
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	av = 0
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	if l == av {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38]))) = ax + -1
	Fn2386(m, l)
	a = m.M
	e = l
n:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	r = e + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = r
	G = e + -4
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | ay&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = B
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = B
	H = C + 3824
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = r
	b = e
o:
	if b == 0 {
		goto d
	}
	I = 17031395
	J = Fn9540(m, I)
	a = m.M
	if -1 < J {
		goto p
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, aB, 16876201)
	a = m.M
	c = aA
q:
	if c == 0 {
		goto b
	}
	aD = 19716328
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if aE&32 != 0 {
		goto r
	}
	if s == 19614240 {
		goto s
	}
	aF = Fn2866(m, s, 19614240)
	a = m.M
	if aF == 0 {
		goto t
	}
s:
	aG = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aG, 16789825)
	a = m.M
	t = -1
h:
	if t < 0 {
		goto b
	}
	aI = 19722508
	u = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if aJ&32 != 0 {
		goto u
	}
	if u == 19614240 {
		goto v
	}
	aK = Fn2866(m, u, 19614240)
	a = m.M
	if aK == 0 {
		goto w
	}
v:
	aL = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aL, 16789825)
	a = m.M
	v = -1
i:
	if v < 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if n == 0 {
		goto x
	}
	aN = 19721580
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if aO&32 != 0 {
		goto y
	}
	if w == 19614240 {
		goto z
	}
	aP = Fn2866(m, w, 19614240)
	a = m.M
	if aP == 0 {
		goto A
	}
z:
	aQ = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aQ, 16789825)
	a = m.M
	x = -1
j:
	if x < 0 {
		goto b
	}
x:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = Fn2349(m, aS, 19707820)
	a = m.M
	if f == 0 {
		goto b
	}
	o = Fn903(m, f, b)
	a = m.M
	if o != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	aT = m.G0
	S = 16
	y = aT - S
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j
	Fn4472(m, 16960510, j, 0)
	a = m.M
	m.G0 = y + S
f:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	if c == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = aV + 88
	p = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = au
	if p == aU {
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
	Fn2323(m, p)
	a = m.M
c:
	aW = m.G0
	g = aW - 32
	m.G0 = g
	ae = l0 + 58
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af&1 == 0 {
		goto C
	}
	aX = af & 254
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aX)
	aY = Fn4477(m)
	a = m.M
	d = Fn1927(m)
	a = m.M
	if d == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a0 = Fn2857(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a0
	h = Fn3330(m, 16924622, g+16)
	a = m.M
	if h == 0 {
		goto a
	}
	a1 = Fn1964(m, d, 19716328, h)
	a = m.M
	if a1 < 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	a3 = Fn1964(m, d, 19711360, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = Fn1964(m, d, 19712724, l0)
	a = m.M
	if a4 < 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if ag == 0 {
		goto D
	}
	a5 = Fn1964(m, d, 19721580, ag)
	a = m.M
	if a5 < 0 {
		goto a
	}
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = Fn2349(m, a6, 19707820)
	a = m.M
	if i == 0 {
		goto a
	}
	q = Fn903(m, i, d)
	a = m.M
	if q != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	Fn4471(m, 16960510, g)
	a = m.M
g:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto a
	}
	Fn2323(m, i)
	a = m.M
a:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto l
	}
	Fn2323(m, d)
	a = m.M
l:
	if h == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
e:
	Fn4456(m, aY)
	a = m.M
C:
	m.G0 = g + 32
	m.G0 = j + 16
	return
m:
	A = Fn4588(m, 19611248)
	a = m.M
	if A != 0 {
		e = A
		goto n
	}
	Fn1928(m, 19614452)
	a = m.M
	b = 0
	goto o
p:
	K = 0
	aC = Fn3308(m, I, J, 1, K, K)
	a = m.M
	c = aC
	goto q
r:
	L = *(*int32)(unsafe.Add(a, _consts[148]))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = L + 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
G:
	aH = Fn1946(m, b, aD, c)
	a = m.M
	t = aH
	goto h
t:
	Fn4503(m, 16937485, 2799)
	a = m.M
	t = -1
	goto h
u:
	O = *(*int32)(unsafe.Add(a, _consts[149]))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = O + 1
H:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = P + 1
I:
	aM = Fn1946(m, b, aI, l0)
	a = m.M
	v = aM
	goto i
w:
	Fn4503(m, 16937485, 2799)
	a = m.M
	v = -1
	goto i
y:
	Q = *(*int32)(unsafe.Add(a, _consts[150]))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = Q + 1
J:
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
K:
	aR = Fn1946(m, b, aN, n)
	a = m.M
	x = aR
	goto j
A:
	Fn4503(m, 16937485, 2799)
	a = m.M
	x = -1
	goto j
B:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto f
	}
	Fn2323(m, o)
	a = m.M
	goto f
E:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto g
	}
	Fn2323(m, q)
	a = m.M
	goto g
}
func Fn7435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, r, ak, al, am int32
	var an, n, ao, ap, c, aq, e, s, h, ar, t, as, o, at, au, av int32
	var p, u, v, aw, ax, w, j, x, y, ay, az, aA, z, aB, q, A int32
	var B, aC, aD, aE, C, k, D, aF, aG, aH, l, aI, d, aJ, E, F int32
	var G, H, aK, I, aL, J, aM, K, L, aN, aO, aP, aQ, aR, aS, aT int32
	var N, aU, O, P, Q, R, S, i int32
	var f, aV, aW, aX, aY, T, g, U, V, W, X, Y, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8 int64
	_, _, _, _, _, _ = aa, af, aj, an, at, aH
	Z = m.G0
	b = Z - 192
	m.G0 = b
	aa = base.B2i32(l2 == -2)
	if l2 == -2 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if ab != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if ac != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16799446
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	af = Fn4454(m, ae, 16875144, b)
	a = m.M
	i = ad
b:
	m.G0 = b + 192
	return i
d:
	if l2 == -2 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if ag != -1 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16799446
		ah = 0
		ai = *(*int32)(unsafe.Add(a, _consts[6]))
		aj = Fn4454(m, ai, 16923435, b+16)
		a = m.M
		i = ah
		goto b
	}
h:
	r = l1 + 40
	if l3 != 0 {
		goto i
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ak&255 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16799446
		al = 0
		am = *(*int32)(unsafe.Add(a, _consts[6]))
		an = Fn4454(m, am, 16845422, b+32)
		a = m.M
		i = al
		goto b
	}
i:
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, n)
	a = m.M
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ao != 1 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	c = b + 48
	aq = m.G0
	e = aq - 64
	m.G0 = e
	s = Fn9201(m, ap, e)
	a = m.M
	if s == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = s
	o = -1
f:
	m.G0 = e + 64
	k = o
e:
	if n != 0 {
		goto l
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	at = base.B2i32(l2 != -2)
	if l2 != -2 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	av = m.G0
	p = av - 16
	m.G0 = p
	u = Fn9258(m, au, p+12, 19949976, 19949980, 1)
	a = m.M
	v = -1
	if u != v {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 44
	w = v
n:
	m.G0 = p + 16
	k = w
	goto e
k:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	aV = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	aY = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = f
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = h
	T = *(*int64)(unsafe.Add(a, uint32(e)+56))
	g = 1000000000
	U = base.I64_div_u_s(T, g)
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(e)+48))
	W = base.I64_div_u_s(V, g)
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(e)+40))
	Y = base.I64_div_u_s(X, g)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = Y
	aZ = X - Y*g
	*(*uint32)(unsafe.Add(a, uint32(c)+80)) = uint32(aZ)
	a0 = V - W*g
	*(*uint32)(unsafe.Add(a, uint32(c)+96)) = uint32(a0)
	a1 = T - U*g
	*(*uint32)(unsafe.Add(a, uint32(c)+112)) = uint32(a1)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = f
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	t = (ar + -2) & 255
	if 5 < uint32(t) {
		o = h
		goto f
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[151]))))
	*(*int32)(unsafe.Add(a, uint32(b+72))) = as
	o = h
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if l2 != -2 {
		goto o
	}
	if l3 != 0 {
		goto p
	}
o:
	x = b + 48
	y = base.B2i32(l3 == 0)
	if l2 == -2 {
		goto q
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ay != 47 {
		goto r
	}
q:
	az = Fn9288(m, j, x, y)
	a = m.M
	z = az
s:
	k = z
	goto e
m:
	aw = *(*int32)(unsafe.Add(a, _consts[152]))
	ax = Fn9241(m, u, aw, b+48, 1)
	a = m.M
	w = ax
	goto n
p:
	aB = m.G0
	q = aB - 16
	m.G0 = q
	A = Fn9258(m, j, q+12, 19949976, 19949980, 1)
	a = m.M
	B = -1
	if A != B {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 44
	C = B
u:
	m.G0 = q + 16
	k = C
	goto e
r:
	aA = Fn9241(m, l2, j, x, y)
	a = m.M
	z = aA
	goto s
t:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[152]))
	aE = Fn9241(m, A, aD, b+48, aC)
	a = m.M
	C = aE
	goto u
v:
	if k == 0 {
		goto w
	}
	D = 0
	aF = *(*int32)(unsafe.Add(a, _consts[51]))
	aG = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	aH = Fn4495(m, aF, aG, D)
	a = m.M
	i = D
	goto b
l:
	Fn5299(m, n)
	a = m.M
	goto v
w:
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aI = *(*int32)(unsafe.Add(a, uint32(l+16)))
	d = Fn2762(m, aI)
	a = m.M
	if d == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+72)))
	E = Fn1784(m, aJ)
	a = m.M
	if E == 0 {
		goto a
	}
	F = 0
	Fn2763(m, d, F, E)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(b+56)))
	G = Fn1786(m, a2)
	a = m.M
	if G == F {
		goto a
	}
	Fn2763(m, d, 1, G)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(b+48)))
	H = Fn1786(m, a3)
	a = m.M
	if H == 0 {
		goto a
	}
	Fn2763(m, d, 2, H)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b+64)))
	I = Fn1784(m, aK)
	a = m.M
	if I == 0 {
		goto a
	}
	Fn2763(m, d, 3, I)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b+76)))
	J = Fn7423(m, aL)
	a = m.M
	if J == 0 {
		goto a
	}
	Fn2763(m, d, 4, J)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b+80)))
	K = Fn7424(m, aM)
	a = m.M
	if K == 0 {
		goto a
	}
	Fn2763(m, d, 5, K)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b+96)))
	L = Fn1811(m, a4)
	a = m.M
	if L == 0 {
		goto a
	}
	Fn2763(m, d, 6, L)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b+160)))
	aO = *(*int32)(unsafe.Add(a, uint32(b+144)))
	a5 = *(*int64)(unsafe.Add(a, uint32(b+120)))
	aP = *(*int32)(unsafe.Add(a, uint32(b+128)))
	aQ = Fn7509(m, l, d, 7, 10, 13, a5, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b+136)))
	aR = Fn7509(m, l, d, 8, 11, 14, a6, aO)
	a = m.M
	if aR < 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b+152)))
	aS = Fn7509(m, l, d, 9, 12, 15, a7, aN)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+104)))
	N = Fn1784(m, aT)
	a = m.M
	if N == 0 {
		goto a
	}
	Fn2763(m, d, 16, N)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b+112)))
	O = Fn1784(m, aU)
	a = m.M
	if O == 0 {
		goto a
	}
	Fn2763(m, d, 17, O)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b+88)))
	P = Fn1786(m, a8)
	a = m.M
	if P == 0 {
		goto a
	}
	Fn2763(m, d, 18, P)
	a = m.M
	S = d
x:
	i = S
	goto b
c:
	S = 0
	goto x
a:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
	goto c
}
func Fn7437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, P, b, Q, n, t, u, v, R, S, T, e, U, V, W, w int32
	var o, X, Y, p, Z, d, x, y, i, aa, ab, ac, ad, ae, q, r int32
	var j, af, ag, z, A, B, C, ah, D, ai, E, F, s, G, H, f int32
	var aj, ak, al, am, I, an, ao, ap, g, J, aq, ar, c, h, as, K int32
	var L, k, N, O int32
	var at, au, av, aw, ax, ay, az int64
	_, _ = am, ar
	l = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	at = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	if l1 == l {
		goto e
	}
	if l2 != 1 {
		goto e
	}
	if l3 == 0 {
		v = l1
		goto f
	}
e:
	n = 0
	t = 1
	u = Fn4625(m, l1, l2, n, l3, 19891612, t, t, n, n, b+76)
	a = m.M
	if u != 0 {
		v = u
		goto f
	}
	c = 0
	h = l
a:
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2582(m, as)
	a = m.M
	if c == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto d
	}
	Fn2323(m, k)
	a = m.M
d:
	m.G0 = b + 80
	return h
f:
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	S = Fn7433(m, R, b+16)
	a = m.M
	if S == 0 {
		T = *(*int32)(unsafe.Add(a, uint32(b)+68))
		c = T
		h = l
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	V = 0
	W = m.G0
	w = 16
	o = W - w
	m.G0 = o
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	Y = Fn5582(m, X, 16840318, 17018037, b)
	a = m.M
	m.G0 = o + w
	if Y < 0 {
		c = e
		h = V
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, p)
	a = m.M
	Z = m.G0
	d = Z - 160
	m.G0 = d
	x = -1
	y = Fn9258(m, U, d+156, 19949948, 19949952, 1)
	a = m.M
	if y == x {
		g = x
		goto b
	}
	i = -1
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[161]))
	ac = Fn9252(m, y, ab, d+8, aa)
	a = m.M
	if ac == i {
		g = i
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ad&61440 == 16384 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 54
	g = i
b:
	m.G0 = d + 160
	if p != 0 {
		goto i
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ae = 0
	q = *(*int32)(unsafe.Add(a, uint32(d)+156))
	r = Fn9540(m, q)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[161]))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if af != 46 {
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ag != 0 {
		goto g
	}
	z = 1
	A = 0
	B = r + z
	E = B
	F = z
	s = A
	G = B
	H = A
j:
	f = Fn9577(m, E+H+1)
	a = m.M
	if f != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 48
	g = i
	goto b
g:
	C = r + 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	D = base.B2i32(ah != 0)
	ai = Fn9540(m, j)
	a = m.M
	E = C + D
	F = ae
	s = D
	G = C
	H = ai
	goto j
k:
	aj = 47
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aj)
	ak = Fn9536(m, f+1, q)
	a = m.M
	if s == 0 {
		goto l
	}
	al = 47
	*(*uint8)(unsafe.Add(a, uint32(f+G))) = uint8(al)
l:
	if F != 0 {
		goto m
	}
	am = Fn9536(m, ak+r+s, j)
	a = m.M
m:
	I = 0
	an = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = f
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	if ao == I {
		goto n
	}
	Fn9580(m, an)
	a = m.M
n:
	ap = 1
	*(*uint8)(unsafe.Add(a, _consts[163])) = uint8(ap)
	g = I
	goto b
o:
	if g != 0 {
		goto p
	}
	c = e
	h = 19619644
	goto a
i:
	Fn5299(m, p)
	a = m.M
	goto o
p:
	J = 0
	aq = *(*int32)(unsafe.Add(a, _consts[51]))
	ar = Fn4495(m, aq, e, J)
	a = m.M
	c = e
	h = J
	goto a
}
func Fn7612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, C, k, l, D, E, F, n, G, an, H, o, p, q, I, r int32
	var s, J, K, L, t, N, ao, O, u, v, h, e, i, P, Q, w int32
	var R, ap, g, c, S, T, aq, ar, U, as, at, V, W, X, Y, au int32
	var av, Z, aa, b, ab, ac, ad, ae, aw, f, af, ag, x, y, ah, ai int32
	var z, aj, ak, al, am, A, B, d int32
	_, _ = at, av
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 19897088 {
		goto m
	}
	C = 19897088
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto n
	}
	l = j
o:
	if l != C {
		goto p
	}
	p = 1
f:
	if p == 0 {
		return 19620436
	}
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 19897088 {
		goto g
	}
	I = 19897088
	r = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if r != 0 {
		goto q
	}
	s = q
r:
	if s != I {
		goto s
	}
	v = 1
h:
	if v != 0 {
		goto g
	}
	return 19620436
c:
	p = o
	goto f
n:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if F < 1 {
		o = E
		goto c
	}
	n = k + 16
	G = F
t:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if an == C {
		goto u
	}
	H = G + -1
	if H == 0 {
		o = E
		goto c
	}
	n = n + 4
	G = H
	goto t
v:
	o = 0
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if D != 0 {
		l = D
		goto o
	}
	goto v
u:
	p = 1
	goto f
g:
	h = 0
	e = Fn7609(m, l0)
	a = m.M
	if e == h {
		d = h
		goto a
	}
	i = Fn7609(m, l1)
	a = m.M
	if i != 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		d = h
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	w = 0
	if Q == w {
		A = e
		B = w
		goto d
	}
	d = w
a:
	return d
e:
	v = u
	goto h
q:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if L < 1 {
		u = K
		goto e
	}
	t = r + 16
	N = L
x:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if ao == I {
		goto y
	}
	O = N + -1
	if O == 0 {
		u = K
		goto e
	}
	t = t + 4
	N = O
	goto x
z:
	u = 0
	goto e
s:
	J = *(*int32)(unsafe.Add(a, uint32(s+128)))
	if J != 0 {
		s = J
		goto r
	}
	goto z
y:
	v = 1
	goto h
d:
	Fn2323(m, A)
	a = m.M
	d = B
	goto a
w:
	R = 0
	ap = m.G0
	g = ap - 32
	m.G0 = g
	c = Fn546(m, e, i)
	a = m.M
	if c == R {
		b = R
		goto b
	}
	S = 4
	T = *(*int32)(unsafe.Add(a, uint32(c+S)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if aq&S != 0 {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(T+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	U = 0
	as = *(*int32)(unsafe.Add(a, _consts[11]))
	at = Fn4454(m, as, 17007450, g)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		b = U
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W == 0 {
		goto i
	}
	b = U
b:
	m.G0 = g + 32
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto j
	}
	Fn2323(m, e)
	a = m.M
j:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto k
	}
	Fn2323(m, i)
	a = m.M
k:
	if b == 0 {
		d = h
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+20)))
	f = Fn7606(m, aw, 19897088)
	a = m.M
	if f != 0 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		d = h
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	x = 0
	if ag == x {
		A = b
		B = x
		goto d
	}
	d = x
	goto a
i:
	Fn2323(m, c)
	a = m.M
	b = 0
	goto b
A:
	X = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if X == 2 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = X
	Y = 0
	au = *(*int32)(unsafe.Add(a, _consts[11]))
	av = Fn4454(m, au, 16919037, g+16)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		b = Y
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		b = Y
		goto b
	}
	goto i
B:
	y = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ah {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ah + 1
C:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
D:
	z = Fn2800(m, y, f)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto l
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto l
	}
	Fn2323(m, f)
	a = m.M
l:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		d = z
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		d = z
		goto a
	}
	A = b
	B = z
	goto d
}
func Fn7718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int64 {
	a := m.M
	var au, l, N, av, aw, n, O, ax, ay, o, D, P, az, aA, aB, b int32
	var aC, x, Q, aD, aE, aF, aG, R, p, S, aH, aI, q, E, T, aJ int32
	var aK, aL, c, aM, y, U, aN, aO, aP, aQ, V, r, W, aR, aS, s int32
	var F, X, aT, aU, aV, d, aW, z, Y, aX, aY, aZ, a0, Z, t, aa int32
	var a1, a2, u, G, ab, a3, a4, a5, e, a6, A, ac, a7, a8, a9, ba int32
	var ad, v, ae, bb, bc, w, H, af, bd, be, bf int32
	var ag, f, I, bg, bh, bi, ah, B, J, ai, g, bj, bk, bl, aj, i int64
	var ak, al, am, bm, bn, bo, an, C, ao, ap, K, j, bp, bq, br, aq int64
	var k, L, ar, as, at, h int64
	_, _, _, _, _, _ = aw, aE, aO, aY, a8, bf
	au = m.G0
	l = au - 16
	m.G0 = l
	N = -10000
	if uint32(N) < uint32(l0+N) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l0
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	aw = Fn4454(m, av, 16933465, l)
	a = m.M
	f = -1
m:
	I = -1
	aB = m.G0
	b = aB - 64
	m.G0 = b
	aC = Fn5457(m, f+-62135683200, b+16)
	a = m.M
	if aC != 0 {
		B = I
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Q = x + 1900
	if 4294957296 < uint32(x+-8100) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	aE = Fn4454(m, aD, 16933465, b)
	a = m.M
	B = I
g:
	m.G0 = b + 64
	if B == -1 {
		h = I
		goto a
	}
	J = -1
	ai = B - f
	g = f - ai
	aL = m.G0
	c = aL - 64
	m.G0 = c
	aM = Fn5457(m, g+-62135683200, c+16)
	a = m.M
	if aM != 0 {
		i = J
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	U = y + 1900
	if 4294957296 < uint32(y+-8100) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
	aO = Fn4454(m, aN, 16933465, c)
	a = m.M
	i = J
h:
	m.G0 = c + 64
	if i == -1 {
		h = J
		goto a
	}
	if i != f {
		goto p
	}
	if l6 != 0 {
		goto q
	}
	ak = -86400
r:
	al = g + ak
	aV = m.G0
	d = aV - 64
	m.G0 = d
	am = -1
	aW = Fn5457(m, al+-62135683200, d+16)
	a = m.M
	if aW != 0 {
		C = am
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Y = z + 1900
	if 4294957296 < uint32(z+-8100) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	aY = Fn4454(m, aX, 16933465, d)
	a = m.M
	C = am
i:
	m.G0 = d + 64
	if C == -1 {
		h = -1
		goto a
	}
	ao = C - al
	if ai != ao {
		ap = ao
		goto j
	}
	h = g
a:
	m.G0 = l + 16
	return h
l:
	n = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[164])))
	if uint32(l1) < 3 {
		o = n
		goto b
	}
	if l0&3 != 0 {
		o = n
		goto b
	}
	O = l0 & 65535
	ax = base.I32_rem_u_s(O, int32(100))
	if ax == 0 {
		goto t
	}
	o = n + 1
b:
	D = l0 + -1
	P = D & 65535
	az = base.I32_div_u_s(P, int32(100))
	aA = base.I32_div_u_s(P, int32(400))
	ag = 60
	f = ((base.I64_extend_i32_s(l2+D*365+int32(uint32(D)>>2)-az+aA+o)*24+base.I64_extend_i32_u(l3))*ag+base.I64_extend_i32_u(l4))*ag + base.I64_extend_i32_u(l5)
	goto m
t:
	ay = base.I32_rem_u_s(O, int32(400))
	if ay != 0 {
		o = n
		goto b
	}
	o = n + 1
	goto b
n:
	bg = int64(*(*int32)(unsafe.Add(a, uint32(b)+16)))
	bh = int64(*(*int32)(unsafe.Add(a, uint32(b)+20)))
	bi = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	R = aG + 1
	p = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[164])))
	if R < 3 {
		q = p
		goto c
	}
	if x&3 != 0 {
		q = p
		goto c
	}
	S = Q & 65535
	aH = base.I32_rem_u_s(S, int32(100))
	if aH == 0 {
		goto u
	}
	q = p + 1
c:
	E = x + 1899
	T = E & 65535
	aJ = base.I32_div_u_s(T, int32(100))
	aK = base.I32_div_u_s(T, int32(400))
	ah = 60
	B = ((base.I64_extend_i32_s(E*365+aF+int32(uint32(E)>>2)-aJ+aK+q)*24+bi)*ah+bh)*ah + bg
	goto g
u:
	aI = base.I32_rem_u_s(S, int32(400))
	if aI != 0 {
		q = p
		goto c
	}
	q = p + 1
	goto c
o:
	bj = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	bk = int64(*(*int32)(unsafe.Add(a, uint32(c)+20)))
	bl = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	V = aQ + 1
	r = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[164])))
	if V < 3 {
		s = r
		goto d
	}
	if y&3 != 0 {
		s = r
		goto d
	}
	W = U & 65535
	aR = base.I32_rem_u_s(W, int32(100))
	if aR == 0 {
		goto v
	}
	s = r + 1
d:
	F = y + 1899
	X = F & 65535
	aT = base.I32_div_u_s(X, int32(100))
	aU = base.I32_div_u_s(X, int32(400))
	aj = 60
	i = ((base.I64_extend_i32_s(F*365+aP+int32(uint32(F)>>2)-aT+aU+s)*24+bl)*aj+bk)*aj + bj
	goto h
v:
	aS = base.I32_rem_u_s(W, int32(400))
	if aS != 0 {
		s = r
		goto d
	}
	s = r + 1
	goto d
j:
	K = -1
	j = f - ap
	a5 = m.G0
	e = a5 - 64
	m.G0 = e
	a6 = Fn5457(m, j+-62135683200, e+16)
	a = m.M
	if a6 != 0 {
		k = K
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ac = A + 1900
	if 4294957296 < uint32(A+-8100) {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	a7 = *(*int32)(unsafe.Add(a, _consts[6]))
	a8 = Fn4454(m, a7, 16933465, e)
	a = m.M
	k = K
k:
	m.G0 = e + 64
	if k == -1 {
		h = K
		goto a
	}
	bf = base.B2i32(k == f)
	if k == f {
		goto x
	}
	L = g
y:
	if i == f {
		h = L
		goto a
	}
	if k == f {
		h = L
		goto a
	}
	if g < j {
		goto z
	}
	ar = j
A:
	if j < g {
		goto B
	}
	as = j
C:
	if l6 != 0 {
		goto D
	}
	at = as
E:
	h = at
	goto a
p:
	ap = i - g
	goto j
q:
	ak = 86400
	goto r
s:
	bm = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	bn = int64(*(*int32)(unsafe.Add(a, uint32(d)+20)))
	bo = int64(*(*int32)(unsafe.Add(a, uint32(d)+24)))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Z = a0 + 1
	t = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[164])))
	if Z < 3 {
		u = t
		goto e
	}
	if z&3 != 0 {
		u = t
		goto e
	}
	aa = Y & 65535
	a1 = base.I32_rem_u_s(aa, int32(100))
	if a1 == 0 {
		goto F
	}
	u = t + 1
e:
	G = z + 1899
	ab = G & 65535
	a3 = base.I32_div_u_s(ab, int32(100))
	a4 = base.I32_div_u_s(ab, int32(400))
	an = 60
	C = ((base.I64_extend_i32_s(G*365+aZ+int32(uint32(G)>>2)-a3+a4+u)*24+bo)*an+bn)*an + bm
	goto i
F:
	a2 = base.I32_rem_u_s(aa, int32(400))
	if a2 != 0 {
		u = t
		goto e
	}
	u = t + 1
	goto e
w:
	bp = int64(*(*int32)(unsafe.Add(a, uint32(e)+16)))
	bq = int64(*(*int32)(unsafe.Add(a, uint32(e)+20)))
	br = int64(*(*int32)(unsafe.Add(a, uint32(e)+24)))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ad = ba + 1
	v = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[164])))
	if ad < 3 {
		w = v
		goto f
	}
	if A&3 != 0 {
		w = v
		goto f
	}
	ae = ac & 65535
	bb = base.I32_rem_u_s(ae, int32(100))
	if bb == 0 {
		goto G
	}
	w = v + 1
f:
	H = A + 1899
	af = H & 65535
	bd = base.I32_div_u_s(af, int32(100))
	be = base.I32_div_u_s(af, int32(400))
	aq = 60
	k = ((base.I64_extend_i32_s(H*365+a9+int32(uint32(H)>>2)-bd+be+w)*24+br)*aq+bq)*aq + bp
	goto k
G:
	bc = base.I32_rem_u_s(ae, int32(400))
	if bc != 0 {
		w = v
		goto f
	}
	w = v + 1
	goto f
x:
	L = j
	goto y
z:
	ar = g
	goto A
B:
	as = g
	goto C
D:
	at = ar
	goto E
}
func Fn7768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, d, aq, p, z, j, K, q, A, ar, k, as, at, au, e, av int32
	var aw, ax, L, ay, b, az, r, aA, s, aB, N, t, aC, B, h, O int32
	var P, Q, R, C, S, T, U, D, V, W, aD, l, X, aE, aF, E int32
	var u, aG, aH, aI, f, aJ, aK, aL, Y, aM, c, aN, v, aO, w, aP int32
	var Z, x, aQ, F, i, aa, ab, ac, ad, G, ae, af, ag, H, ah, ai int32
	var aR, n, aj, aS, aT, aU, ak, y, I, o, J, al, am, an, aV, ao int32
	var g int32
	_, _ = ay, aM
	ap = m.G0
	d = ap - 32
	m.G0 = d
	if l3 == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	z = l2 + aq + -1
f:
	j = 0
	K = Fn4625(m, l1, l2, j, l3, 19902436, 1, 3, j, j, d+20)
	a = m.M
	if K == j {
		g = j
		goto a
	}
	q = K
	A = z
j:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if A != 0 {
		goto k
	}
	ak = 0
l:
	y = 16980459
	I = ak
g:
	o = Fn4105(m, y)
	a = m.M
	if o != 0 {
		goto m
	}
	ao = 0
n:
	g = ao
a:
	m.G0 = d + 32
	return g
i:
	p = l2 + -1
	if l1 == 0 {
		z = p
		goto f
	}
	if uint32(p) < 3 {
		q = l1
		A = p
		goto j
	}
	z = p
	goto f
k:
	k = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if k != 0 {
		goto o
	}
	E = 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(q+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(u+4)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if aH&16 != 0 {
		goto q
	}
	aI = m.G0
	f = aI - 16
	m.G0 = f
	aJ = *(*int32)(unsafe.Add(a, _consts[11]))
	if u != 19619644 {
		goto r
	}
	Y = 16896318
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17022718
	*(*int32)(unsafe.Add(a, uint32(f))) = 16910989
	aM = Fn4454(m, aJ, 16823403, f)
	a = m.M
	m.G0 = f + 16
	g = 0
	goto a
o:
	as = *(*int32)(unsafe.Add(a, uint32(k+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&16 != 0 {
		goto t
	}
	au = m.G0
	e = au - 16
	m.G0 = e
	av = *(*int32)(unsafe.Add(a, _consts[11]))
	if k != 19619644 {
		goto u
	}
	L = 16896318
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17028085
	*(*int32)(unsafe.Add(a, uint32(e))) = 16910989
	ay = Fn4454(m, av, 16823403, e)
	a = m.M
	m.G0 = e + 16
	g = 0
	goto a
t:
	b = Fn3380(m, k, d+16)
	a = m.M
	if b == 0 {
		goto w
	}
	if b&3 == 0 {
		h = b
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if az != 0 {
		goto x
	}
	X = b - b
y:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if X == aE {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aF, 16842662)
	a = m.M
w:
	g = 0
	goto a
u:
	aw = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	L = ax
	goto v
z:
	if A == 1 {
		y = b
		I = 0
		goto g
	}
	E = b
	goto p
c:
	X = l - b
	goto y
b:
	O = h + -5
	P = h + -4
A:
	Q = 4
	R = O + Q
	C = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = C
		goto A
	}
	U = R
	D = C
B:
	V = 1
	W = U + V
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aD != 0 {
		U = W
		D = D + V
		goto B
	}
	l = W
	goto c
x:
	r = b + 1
	if r&3 == 0 {
		h = r
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aA == 0 {
		l = r
		goto c
	}
	s = b + 2
	if s&3 == 0 {
		h = s
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aB == 0 {
		l = s
		goto c
	}
	N = 3
	t = b + N
	if t&N == 0 {
		h = t
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aC == 0 {
		l = t
		goto c
	}
	B = b + 4
	if B&3 != 0 {
		l = B
		goto c
	}
	h = B
	goto b
q:
	c = Fn3380(m, u, d+12)
	a = m.M
	if c != 0 {
		goto C
	}
	g = 0
	goto a
r:
	aK = *(*int32)(unsafe.Add(a, uint32(u+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	Y = aL
	goto s
C:
	if c&3 == 0 {
		i = c
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aN != 0 {
		goto D
	}
	aj = c - c
E:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj != aS {
		aT = 0
		aU = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aU, 16842662)
		a = m.M
		g = aT
		goto a
	}
	if E != 0 {
		y = E
		I = c
		goto g
	}
	ak = c
	goto l
e:
	aj = n - c
	goto E
d:
	aa = i + -5
	ab = i + -4
F:
	ac = 4
	ad = aa + ac
	G = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = G
		goto F
	}
	ag = ad
	H = G
G:
	ah = 1
	ai = ag + ah
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aR != 0 {
		ag = ai
		H = H + ah
		goto G
	}
	n = ai
	goto e
D:
	v = c + 1
	if v&3 == 0 {
		i = v
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aO == 0 {
		n = v
		goto e
	}
	w = c + 2
	if w&3 == 0 {
		i = w
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aP == 0 {
		n = w
		goto e
	}
	Z = 3
	x = c + Z
	if x&Z == 0 {
		i = x
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aQ == 0 {
		n = x
		goto e
	}
	F = c + 4
	if F&3 != 0 {
		n = F
		goto e
	}
	i = F
	goto d
m:
	J = *(*int32)(unsafe.Add(a, uint32(o+16)))
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto h
	}
	Fn2323(m, o)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < an {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = an + 1
H:
	aV = Fn4117(m, ar, J, y, I)
	a = m.M
	ao = aV
	goto n
}
func Fn7769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, d, aq, p, z, j, K, q, A, ar, k, as, at, au, e, av int32
	var aw, ax, L, ay, b, az, r, aA, s, aB, N, t, aC, B, h, O int32
	var P, Q, R, C, S, T, U, D, V, W, aD, l, X, aE, aF, E int32
	var u, aG, aH, aI, f, aJ, aK, aL, Y, aM, c, aN, v, aO, w, aP int32
	var Z, x, aQ, F, i, aa, ab, ac, ad, G, ae, af, ag, H, ah, ai int32
	var aR, n, aj, aS, aT, aU, ak, y, I, o, J, al, am, an, aV, ao int32
	var g int32
	_, _ = ay, aM
	ap = m.G0
	d = ap - 32
	m.G0 = d
	if l3 == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	z = l2 + aq + -1
f:
	j = 0
	K = Fn4625(m, l1, l2, j, l3, 19902516, 1, 3, j, j, d+20)
	a = m.M
	if K == j {
		g = j
		goto a
	}
	q = K
	A = z
j:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if A != 0 {
		goto k
	}
	ak = 0
l:
	y = 16980459
	I = ak
g:
	o = Fn4105(m, y)
	a = m.M
	if o != 0 {
		goto m
	}
	ao = 0
n:
	g = ao
a:
	m.G0 = d + 32
	return g
i:
	p = l2 + -1
	if l1 == 0 {
		z = p
		goto f
	}
	if uint32(p) < 3 {
		q = l1
		A = p
		goto j
	}
	z = p
	goto f
k:
	k = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if k != 0 {
		goto o
	}
	E = 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(q+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(u+4)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if aH&16 != 0 {
		goto q
	}
	aI = m.G0
	f = aI - 16
	m.G0 = f
	aJ = *(*int32)(unsafe.Add(a, _consts[11]))
	if u != 19619644 {
		goto r
	}
	Y = 16896318
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17022718
	*(*int32)(unsafe.Add(a, uint32(f))) = 16911303
	aM = Fn4454(m, aJ, 16823403, f)
	a = m.M
	m.G0 = f + 16
	g = 0
	goto a
o:
	as = *(*int32)(unsafe.Add(a, uint32(k+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&16 != 0 {
		goto t
	}
	au = m.G0
	e = au - 16
	m.G0 = e
	av = *(*int32)(unsafe.Add(a, _consts[11]))
	if k != 19619644 {
		goto u
	}
	L = 16896318
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17028085
	*(*int32)(unsafe.Add(a, uint32(e))) = 16911303
	ay = Fn4454(m, av, 16823403, e)
	a = m.M
	m.G0 = e + 16
	g = 0
	goto a
t:
	b = Fn3380(m, k, d+16)
	a = m.M
	if b == 0 {
		goto w
	}
	if b&3 == 0 {
		h = b
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if az != 0 {
		goto x
	}
	X = b - b
y:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if X == aE {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aF, 16842662)
	a = m.M
w:
	g = 0
	goto a
u:
	aw = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	L = ax
	goto v
z:
	if A == 1 {
		y = b
		I = 0
		goto g
	}
	E = b
	goto p
c:
	X = l - b
	goto y
b:
	O = h + -5
	P = h + -4
A:
	Q = 4
	R = O + Q
	C = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = C
		goto A
	}
	U = R
	D = C
B:
	V = 1
	W = U + V
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aD != 0 {
		U = W
		D = D + V
		goto B
	}
	l = W
	goto c
x:
	r = b + 1
	if r&3 == 0 {
		h = r
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aA == 0 {
		l = r
		goto c
	}
	s = b + 2
	if s&3 == 0 {
		h = s
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aB == 0 {
		l = s
		goto c
	}
	N = 3
	t = b + N
	if t&N == 0 {
		h = t
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aC == 0 {
		l = t
		goto c
	}
	B = b + 4
	if B&3 != 0 {
		l = B
		goto c
	}
	h = B
	goto b
q:
	c = Fn3380(m, u, d+12)
	a = m.M
	if c != 0 {
		goto C
	}
	g = 0
	goto a
r:
	aK = *(*int32)(unsafe.Add(a, uint32(u+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	Y = aL
	goto s
C:
	if c&3 == 0 {
		i = c
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aN != 0 {
		goto D
	}
	aj = c - c
E:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj != aS {
		aT = 0
		aU = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aU, 16842662)
		a = m.M
		g = aT
		goto a
	}
	if E != 0 {
		y = E
		I = c
		goto g
	}
	ak = c
	goto l
e:
	aj = n - c
	goto E
d:
	aa = i + -5
	ab = i + -4
F:
	ac = 4
	ad = aa + ac
	G = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = G
		goto F
	}
	ag = ad
	H = G
G:
	ah = 1
	ai = ag + ah
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aR != 0 {
		ag = ai
		H = H + ah
		goto G
	}
	n = ai
	goto e
D:
	v = c + 1
	if v&3 == 0 {
		i = v
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aO == 0 {
		n = v
		goto e
	}
	w = c + 2
	if w&3 == 0 {
		i = w
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aP == 0 {
		n = w
		goto e
	}
	Z = 3
	x = c + Z
	if x&Z == 0 {
		i = x
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aQ == 0 {
		n = x
		goto e
	}
	F = c + 4
	if F&3 != 0 {
		n = F
		goto e
	}
	i = F
	goto d
m:
	J = *(*int32)(unsafe.Add(a, uint32(o+20)))
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto h
	}
	Fn2323(m, o)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < an {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = an + 1
H:
	aV = Fn4119(m, ar, J, y, I)
	a = m.M
	ao = aV
	goto n
}
func Fn7771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, ah, b, ai, w, aj, ak, C, D, p, al, am, E, F, G, H int32
	var I, J, K, an, L, k, ao, ap, c, aq, q, ar, r, as, N, s int32
	var at, x, j, O, P, Q, R, y, S, T, U, z, V, W, au, l int32
	var X, av, aw, ax, i, ay, az, aA, Y, aB, A, aC, aD, aE, e, f int32
	var t, Z, aF, aa, ab, ac, aG, ad, ae, af, g, aH, ag, B, aI, d int32
	var u, aJ, aK, aL, v, h, aM int32
	var n int64
	_ = aB
	o = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	if uint32(l2+-1) < 2 {
		goto k
	}
	ai = Fn4626(m, 16911159, l2, 1, 2)
	a = m.M
	if ai == 0 {
		h = o
		goto a
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(w+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&16 == 0 {
		goto l
	}
	C = Fn3380(m, w, b+12)
	a = m.M
	if C == 0 {
		h = o
		goto a
	}
	D = b + 16
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if D != 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, _consts[140]))
	Fn4467(m, am, 16890042)
	a = m.M
	J = -1
n:
	if -1 < J {
		goto g
	}
	h = o
a:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aM == 0 {
		goto o
	}
	Fn519(m, b+16)
	a = m.M
o:
	m.G0 = b + 64
	return h
g:
	L = 0
	if l2 < 2 {
		A = L
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 19619644 {
		A = 0
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if ap&16 == 0 {
		goto p
	}
	c = Fn3380(m, k, b+12)
	a = m.M
	if c == 0 {
		goto q
	}
	if c&3 == 0 {
		j = c
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aq != 0 {
		goto r
	}
	X = c - c
s:
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X == av {
		A = c
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aw, 16842662)
	a = m.M
q:
	h = 0
	goto a
l:
	K = 0
	an = Fn524(m, w, b+16, K)
	a = m.M
	if an != 0 {
		h = K
		goto a
	}
	goto g
m:
	if p == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
h:
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 1
	F = b + 24
	*(*int32)(unsafe.Add(a, uint32(F))) = al
	*(*int32)(unsafe.Add(a, uint32(b+20))) = p
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = G
	*(*int64)(unsafe.Add(a, uint32(b+52))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = G
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b+40))) = H
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b+44))) = I & F
	J = I
	goto n
e:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aE = m.G0
	e = aE - 32
	m.G0 = e
	f = Fn790(m, aC, aD, A, e+28, e+24)
	a = m.M
	if f == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if t != -1 {
		goto t
	}
	g = f
b:
	m.G0 = e + 32
	if g == 0 {
		h = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	ag = 16866112
	B = 0
	aI = m.G0
	d = aI - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	u = Fn5126(m, ag, B)
	a = m.M
	if u < B {
		v = B
		goto f
	}
	if u != 0 {
		goto u
	}
	v = 19619644
f:
	m.G0 = d + 16
	h = v
	goto a
p:
	ax = m.G0
	i = ax - 16
	m.G0 = i
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	if k != 19619644 {
		goto v
	}
	Y = 16896318
w:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16982844
	*(*int32)(unsafe.Add(a, uint32(i))) = 16911159
	aB = Fn4454(m, ay, 16823403, i)
	a = m.M
	m.G0 = i + 16
	h = 0
	goto a
d:
	X = l - c
	goto s
c:
	O = j + -5
	P = j + -4
x:
	Q = 4
	R = O + Q
	y = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = y
		goto x
	}
	U = R
	z = y
y:
	V = 1
	W = U + V
	au = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if au != 0 {
		U = W
		z = z + V
		goto y
	}
	l = W
	goto d
r:
	q = c + 1
	if q&3 == 0 {
		j = q
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ar == 0 {
		l = q
		goto d
	}
	r = c + 2
	if r&3 == 0 {
		j = r
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if as == 0 {
		l = r
		goto d
	}
	N = 3
	s = c + N
	if s&N == 0 {
		j = s
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if at == 0 {
		l = s
		goto d
	}
	x = c + 4
	if x&3 != 0 {
		l = x
		goto d
	}
	j = x
	goto c
v:
	az = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+12)))
	Y = aA
	goto w
i:
	g = 0
	goto b
t:
	Z = *(*int32)(unsafe.Add(a, _consts[15]))
	if t < 256 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	aF = Fn3699(m, Z, 1, 17032218, e)
	a = m.M
	if aF <= -1 {
		goto A
	}
	g = f
	goto b
j:
	Fn2323(m, f)
	a = m.M
	goto i
z:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	aG = Fn3699(m, Z, 1, 17032307, e+16)
	a = m.M
	if aG <= -1 {
		goto B
	}
	g = f
	goto b
A:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		g = aa
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac == 0 {
		goto j
	}
	g = aa
	goto b
B:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		g = ad
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		g = ad
		goto b
	}
	goto j
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ
	if u == 1 {
		aK = Fn5127(m, d+8, d+4)
		a = m.M
		v = aK
		goto f
	}
	aL = Fn5128(m, d+8, d+4, 0, u)
	a = m.M
	v = aL
	goto f
}
func Fn7801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, ac, b, ad, w, ae, af, D, E, p, ag, ah, F, G, H, I int32
	var J, K, L, ai, k, aj, ak, c, al, q, am, r, an, N, s, ao int32
	var x, j, O, P, Q, R, y, S, T, U, z, V, W, ap, l, X int32
	var aq, ar, as, f, at, au, av, Y, aw, t, e, ax, ay, az, aA, aB int32
	var g, Z, aC, aa, n, A, h, aD, ab, B, aE, d, u, aF, aG, aH int32
	var v, i, aI int32
	var o int64
	_ = aw
	C = 0
	ac = m.G0
	b = ac - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	if uint32(l2+-1) < 2 {
		goto j
	}
	ad = Fn4626(m, 16910757, l2, 1, 2)
	a = m.M
	if ad == 0 {
		i = C
		goto a
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(w+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&16 == 0 {
		goto k
	}
	D = Fn3380(m, w, b+12)
	a = m.M
	if D == 0 {
		goto l
	}
	E = b + 16
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E != 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, _consts[140]))
	Fn4467(m, ah, 16890042)
	a = m.M
	K = -1
n:
	if -1 < K {
		goto h
	}
l:
	i = 0
a:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aI == 0 {
		goto o
	}
	Fn519(m, b+16)
	a = m.M
o:
	m.G0 = b + 64
	return i
h:
	if l2 < 2 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 19619644 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&16 == 0 {
		goto p
	}
	c = Fn3380(m, k, b+12)
	a = m.M
	if c == 0 {
		goto q
	}
	if c&3 == 0 {
		j = c
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if al != 0 {
		goto r
	}
	X = c - c
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X == aq {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ar, 16842662)
	a = m.M
q:
	i = 0
	goto a
k:
	L = 0
	ai = Fn524(m, w, b+16, L)
	a = m.M
	if ai != 0 {
		i = L
		goto a
	}
	goto h
m:
	if p == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
i:
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 1
	G = b + 24
	*(*int32)(unsafe.Add(a, uint32(G))) = ag
	*(*int32)(unsafe.Add(a, uint32(b+20))) = p
	H = 1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = H
	*(*int64)(unsafe.Add(a, uint32(b+52))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = H
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b+40))) = I
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b+44))) = J & G
	K = J
	goto n
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if -1 < e {
		goto t
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ay, 16883995)
	a = m.M
	h = ax
c:
	if h == 0 {
		i = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	ab = 16866112
	B = 0
	aE = m.G0
	d = aE - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	u = Fn5126(m, ab, B)
	a = m.M
	if u < B {
		v = B
		goto f
	}
	if u != 0 {
		goto u
	}
	v = 19619644
f:
	m.G0 = d + 16
	i = v
	goto a
p:
	as = m.G0
	f = as - 16
	m.G0 = f
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	if k != 19619644 {
		goto v
	}
	Y = 16896318
w:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982844
	*(*int32)(unsafe.Add(a, uint32(f))) = 16910757
	aw = Fn4454(m, at, 16823403, f)
	a = m.M
	m.G0 = f + 16
	i = 0
	goto a
d:
	X = l - c
	goto s
b:
	O = j + -5
	P = j + -4
x:
	Q = 4
	R = O + Q
	y = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = y
		goto x
	}
	U = R
	z = y
y:
	V = 1
	W = U + V
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ap != 0 {
		U = W
		z = z + V
		goto y
	}
	l = W
	goto d
r:
	q = c + 1
	if q&3 == 0 {
		j = q
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if am == 0 {
		l = q
		goto d
	}
	r = c + 2
	if r&3 == 0 {
		j = r
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if an == 0 {
		l = r
		goto d
	}
	N = 3
	s = c + N
	if s&N == 0 {
		j = s
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ao == 0 {
		l = s
		goto d
	}
	x = c + 4
	if x&3 != 0 {
		l = x
		goto d
	}
	j = x
	goto b
v:
	au = *(*int32)(unsafe.Add(a, uint32(k+4)))
	av = *(*int32)(unsafe.Add(a, uint32(au+12)))
	Y = av
	goto w
t:
	if t == 0 {
		goto z
	}
	if e == 1 {
		az = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
		h = az*24 + 19690980
		goto c
	}
z:
	if e == 0 {
		h = 19690960
		goto c
	}
	if !(uint32(e) < 2147483631) {
		aA = 0
		aB = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, aB, 16905618)
		a = m.M
		h = aA
		goto c
	}
	g = Fn2589(m, e+17)
	a = m.M
	if g == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	Z = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = Z + 1
B:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = e
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(g+e+16))) = uint8(aC)
	n = g
C:
	if t == 0 {
		A = n
		goto g
	}
	if e == 0 {
		A = n
		goto g
	}
	base.MemoryCopy(m, n+16, t, e)
	h = n
	goto c
g:
	h = A
	goto c
A:
	aa = Fn4493(m)
	a = m.M
	if aa != 0 {
		n = aa
		goto C
	}
	A = 0
	goto g
u:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aF
	if u == 1 {
		aG = Fn5127(m, d+8, d+4)
		a = m.M
		v = aG
		goto f
	}
	aH = Fn5128(m, d+8, d+4, 0, u)
	a = m.M
	v = aH
	goto f
}
func Fn7962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, u, v, ae, l, n, w, x, o, D, E, F, G, af, c, ag int32
	var ah, p, ai, H, q, I, J, K, aj, L, ak, h, al, y, am, an int32
	var ao, i, ap, f, aq, ar, as, N, O, at, P, z, Q, A, R, au int32
	var av, S, T, aw, ax, g, b, ay, r, s, az, aA, k, aB, U, t int32
	var V, W, j, aC, X, Y, B, C, Z, d, aa, ab, ac, e int32
	_, _ = aB, aC
	ad = m.G0
	u = ad - 16
	m.G0 = u
	v = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	w = l1 + 16
	x = ae
e:
	o = 0
	D = Fn4625(m, w, v, l2, o, 19906948, o, 1, o, o, u+12)
	a = m.M
	if D != 0 {
		E = D
		F = x
		goto f
	}
	e = -1
a:
	m.G0 = u + 16
	return e
f:
	G = 0
	if v == G-F {
		c = G
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	c = af
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ag < 1 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, _consts[140]))
	Fn4467(m, ah, 16923658)
	a = m.M
	e = -1
	goto a
i:
	l = 0
	n = l1 + 16
	if n == l {
		w = n
		x = l
		goto e
	}
	if uint32(v) < 2 {
		E = n
		F = l
		goto f
	}
	w = n
	x = l
	goto e
k:
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 0
	p = 0
	if c == p {
		e = p
		goto a
	}
	if c == 19619644 {
		e = p
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ai != 19575216 {
		goto l
	}
	H = l0 + 8
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
m:
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	if q == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	if K != 0 {
		goto d
	}
	Fn2323(m, q)
	a = m.M
d:
	aj = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = aj
	e = p
	goto a
l:
	L = -1
	ak = m.G0
	h = ak - 48
	m.G0 = h
	al = Fn524(m, c, h+4, 8)
	a = m.M
	if 0 <= al {
		goto n
	}
	b = -1
o:
	m.G0 = h + 48
	if b < 0 {
		e = L
		goto a
	}
	if 1029 < uint32(b+5) {
		goto p
	}
	d = b<<4 + 19674560
c:
	if d == 0 {
		e = L
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto g
	}
	Fn2323(m, d)
	a = m.M
g:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = ac
	e = ac
	goto a
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if y != 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, am, 16996673)
	a = m.M
	g = -1
b:
	Fn519(m, h+4)
	a = m.M
	b = g
	goto o
q:
	an = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if !(an < 1) {
		ao = *(*int32)(unsafe.Add(a, _consts[140]))
		Fn4467(m, ao, 16923658)
		a = m.M
		g = -1
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i == 0 {
		g = 0
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = ap + i
	aq = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if uint32(f) <= uint32(aq) {
		goto r
	}
	ar = Fn7984(m, l0, f)
	a = m.M
	if !(0 <= ar) {
		g = -1
		goto b
	}
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Q = l0 + 16
	A = *(*int32)(unsafe.Add(a, uint32(Q)))
	if z <= A {
		S = z
		T = P
		goto s
	}
	R = z - A
	if R == 0 {
		goto t
	}
	base.MemoryFill(m, P+A+16, int32(0), R)
t:
	au = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = au
	T = av
s:
	if i == 0 {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	base.MemoryCopy(m, T+S+16, aw, i)
u:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = f
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(f) <= uint32(ax) {
		g = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = f
	g = i
	goto b
r:
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if as == 1 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(N) < uint32(f) {
		goto v
	}
	O = N
w:
	at = Fn7988(m, l0, O)
	a = m.M
	if 0 <= at {
		goto h
	}
	g = -1
	goto b
v:
	O = f
	goto w
p:
	if 2147483646 < uint32(b+1073741823) {
		goto x
	}
	ay = 0
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	if s == ay {
		goto y
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31]))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32]))) = aA + -1
	Fn2386(m, s)
	a = m.M
	t = s
z:
	V = b >> 31
	*(*int32)(unsafe.Add(a, uint32(t+12))) = b ^ V - V
	W = 8
	*(*int32)(unsafe.Add(a, uint32(t+W))) = int32(uint32(b)>>30)&2 | W
	d = t
	goto c
x:
	j = Fn2589(m, 20)
	a = m.M
	if j != 0 {
		goto A
	}
	aC = Fn4493(m)
	a = m.M
	d = 0
	goto c
y:
	k = Fn2589(m, 16)
	a = m.M
	if k == 0 {
		aB = Fn4493(m)
		a = m.M
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19610276
	U = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < U {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = U + 1
B:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 1
	t = k
	goto z
A:
	X = b >> 31
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	Y = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < Y {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = Y + 1
C:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = int32(uint32(b)>>30)&2 | 16
	B = j + 12
	C = b ^ X - X
D:
	*(*int32)(unsafe.Add(a, uint32(B))) = C & 1073741823
	Z = int32(uint32(C) >> 30)
	if Z != 0 {
		B = B + 4
		C = Z
		goto D
	}
	d = j
	goto c
}
func Fn8013(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, f, ab, w, ac, b, c, g, x, y, ad, h, z, A, B, C int32
	var ae, D, E, af, ag, ah, F, o, ai, G, H, aj, I, l, J, K int32
	var L, ak, al, am, N, p, an, i, q, ao, ap, O, P, Q, j, r int32
	var R, aq, ar, as, at, au, av, s, d int32
	var S, T, U, V, W, X, t, k, n, u, e, aw, Y, v, ax, Z int64
	_ = ah
	aa = m.G0
	f = aa - 16
	m.G0 = f
	ab = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ab == 0 {
		goto c
	}
	S = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if S == -1 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if T == S {
		goto c
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	V = 0
	w = l0 + 64
	W = *(*int64)(unsafe.Add(a, uint32(w)))
	if W < V {
		goto l
	}
	X = W - U
m:
	t = U - T + X
	if t == 0 {
		goto e
	}
	ac = m.G0
	b = ac - 32
	m.G0 = b
	k = -1
	c = Fn1811(m, 0-t)
	a = m.M
	if c == 0 {
		e = k
		goto a
	}
	g = Fn1784(m, 1)
	a = m.M
	if g != 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		e = k
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		e = k
		goto a
	}
	Fn2323(m, c)
	a = m.M
	e = k
a:
	m.G0 = b + 32
	if 0 <= e {
		goto o
	}
	d = 0
b:
	m.G0 = f + 16
	return d
c:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	d = 19619644
	goto b
e:
	o = l0 + 80
p:
	Y = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	v = *(*int64)(unsafe.Add(a, uint32(o)))
	if Y <= v {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	G = Fn8015(m, l0, ai+base.I32_wrap_i64(v), base.I32_wrap_i64(Y-v))
	a = m.M
	switch G + 2 {
	case 0:
		goto q
	case 1:
		d = 0
		goto b
	default:
	}
	ax = *(*int64)(unsafe.Add(a, uint32(o)))
	Z = ax + base.I64_extend_i32_u(G)
	*(*int64)(unsafe.Add(a, uint32(w))) = Z
	*(*int64)(unsafe.Add(a, uint32(o))) = Z
	Q = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	r = j + 12
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if R&16 == Q {
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aq & -17
	Fn4587(m, j)
	a = m.M
r:
	if R&8 == 0 {
		goto f
	}
	ar = Fn4669(m, j)
	a = m.M
	if 0 <= ar {
		goto f
	}
	s = -1
g:
	if 0 <= s {
		goto p
	}
	d = Q
	goto b
l:
	X = V
	goto m
o:
	F = l0 + 64
	aw = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(F))) = aw - t
	goto e
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	h = Fn921(m, ad, 19720692, b+16)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto i
	}
	Fn2323(m, g)
	a = m.M
i:
	if h == 0 {
		e = k
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	n = Fn7886(m, h, ae)
	a = m.M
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
	u = -1
	if u < n {
		goto s
	}
	af = Fn4469(m)
	a = m.M
	if af != 0 {
		e = u
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	ag = *(*int32)(unsafe.Add(a, _consts[51]))
	ah = Fn4454(m, ag, 16922022, b)
	a = m.M
	e = u
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = n
	e = n
	goto a
q:
	H = 0
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	I = aj + 88
	l = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	if l == H {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto d
	}
	Fn2323(m, l)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16880008
	L = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	ak = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	al = *(*int32)(unsafe.Add(a, _consts[165]))
	am = m.G0
	N = 16
	p = am - N
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	i = Fn910(m, an, al, 16852402, f)
	a = m.M
	m.G0 = p + N
	if i == 0 {
		d = L
		goto b
	}
	q = 0
	ao = *(*int32)(unsafe.Add(a, _consts[165]))
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4458(m, ap, ao, i)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = q
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		d = q
		goto b
	}
	Fn2323(m, i)
	a = m.M
	d = q
	goto b
f:
	as = *(*int32)(unsafe.Add(a, uint32(j+8)))
	at = Fn5362(m)
	a = m.M
	if at == 0 {
		goto k
	}
	au = Fn5336(m)
	a = m.M
	if as != au {
		goto k
	}
	av = Fn7546(m, j)
	a = m.M
	if !(0 <= av) {
		s = -1
		goto g
	}
k:
	s = 0
	goto g
}
func Fn8074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, h, b, F, c, i, j, k, p, d, q, l, G, r, s, e int32
	var t, n, u, f, v, w, x, g, y, z, A, B, C, H, D, I int32
	var o int32
	E = m.G0
	h = E - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	i = l1 + 16
	j = F + b
c:
	k = 0
	p = Fn4625(m, i, b, l2, k, 19910616, 2, 3, k, k, h+4)
	a = m.M
	if p != 0 {
		d = p
		q = j
		goto d
	}
	o = -1
e:
	m.G0 = h + 16
	return o
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	r = Fn2345(m, G)
	a = m.M
	if 0 <= r {
		goto h
	}
	o = -1
	goto e
g:
	c = l1 + 16
	if c == 0 {
		i = c
		j = b
		goto c
	}
	if b&-2 != 2 {
		i = c
		j = b
		goto c
	}
	d = c
	q = b
	goto d
h:
	s = 19722160
	if q == 2 {
		n = s
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if e == 0 {
		n = s
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
i:
	n = e
f:
	u = l0 + 12
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	if f == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto a
	}
	Fn2323(m, f)
	a = m.M
a:
	x = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
j:
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	if g == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
b:
	B = 0
	C = l0 + 16
	H = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if r != 0 {
		goto k
	}
	D = B
l:
	I = H&224 | D
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(I)
	o = B
	goto e
k:
	D = 2
	goto l
}
func Fn8084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, b int32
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+32)))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+68)))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0+76)))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0+84)))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0+40)))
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
	x = *(*int32)(unsafe.Add(a, uint32(l0+96)))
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
	z = *(*int32)(unsafe.Add(a, uint32(l0+104)))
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
	b = 0
a:
	return b
}
func Fn8085(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, u, c, v, w, x, y, z, f, A, B, C, j, d, k, D int32
	var E, h, F, G, l, n, o, e, H, p, q, r, g, s, t, I int32
	var b int32
	_ = G
	i = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i < v {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, w, 16798682)
	a = m.M
	b = i
a:
	m.G0 = c + 16
	return b
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != 0 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, z, 16930704)
		a = m.M
		b = y
		goto a
	}
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+55))) = uint8(f)
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	C = *(*int32)(unsafe.Add(a, uint32(B+60)))
	if A == C {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	j = 0
	d = Fn920(m, 19719700, c+12, -2147483647, j)
	a = m.M
	if d == j {
		b = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if D&16 != 0 {
		e = d
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	h = 0
	F = *(*int32)(unsafe.Add(a, _consts[51]))
	G = Fn4454(m, F, 17023640, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = h
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = h
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = h
	goto a
c:
	H = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if H == 0 {
		goto g
	}
	b = e
	goto a
f:
	o = Fn8086(m, l0, -1)
	a = m.M
	if o == 0 {
		b = f
		goto a
	}
	e = o
	goto c
g:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	r = l0 + 84
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
b:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0+53))))
	*(*uint8)(unsafe.Add(a, uint32(l0+55))) = uint8(I)
	b = f
	goto a
}
func Fn8171(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, c, g, l, n, B, f, o, h, p, C, D, b, i, q, r int32
	var E, s, F, t, j, G, H, d, u, v, w, x, k, y, z, e int32
	A = m.G0
	c = A - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if g == 19619644 {
		h = 0
		p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		C = *(*int32)(unsafe.Add(a, uint32(p+4)))
		D = *(*int32)(unsafe.Add(a, uint32(C+112)))
		b = m.T0[D].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		if b == h {
			e = h
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			if i != 0 {
				r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
				if r != 0 {
					s = 0
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
					*(*int32)(unsafe.Add(a, uint32(c))) = i
					F = m.G0
					t = 16
					j = F - t
					m.G0 = j
					G = *(*int32)(unsafe.Add(a, _consts[4]))
					*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
					H = Fn922(m, G, s, r, c)
					a = m.M
					m.G0 = j + t
					d = H
				} else {
					E = Fn547(m, i, b)
					a = m.M
					d = E
				}
				u = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < u {
				} else {
					v = u + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = v
					if v != 0 {
					} else {
						Fn2323(m, b)
						a = m.M
					}
				}
				if d == 0 {
					e = h
				} else {
					w = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < w {
					} else {
						*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
					}
					x = l0 + 8
					k = *(*int32)(unsafe.Add(a, uint32(x)))
					*(*int32)(unsafe.Add(a, uint32(x))) = d
					y = *(*int32)(unsafe.Add(a, uint32(k)))
					if 1073741823 < y {
					} else {
						z = y + -1
						*(*int32)(unsafe.Add(a, uint32(k))) = z
						if z != 0 {
						} else {
							Fn2323(m, k)
							a = m.M
						}
					}
					e = d
				}
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < q {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
				}
				*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
				e = b
			}
		}
	} else {
		l = l0 + 8
		*(*int32)(unsafe.Add(a, uint32(l))) = g
		n = *(*int32)(unsafe.Add(a, _consts[46]))
		if 1073741823 < n {
			f = g
		} else {
			*(*int32)(unsafe.Add(a, _consts[46])) = n + 1
			B = *(*int32)(unsafe.Add(a, uint32(l)))
			f = B
		}
		*(*int32)(unsafe.Add(a, uint32(l0+20))) = 19619644
		o = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < o {
			e = f
		} else {
			*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
			e = f
		}
	}
	m.G0 = c + 16
	return e
}
func Fn8342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, x, y, z, c, A, f, g, B, C, D, E, h, i, F, G int32
	var H, j, I, k, l, n, J, o, b, K, e, L, N, O, P, d int32
	var p, Q, q, R, r, s, S, T, t, u, U, v int32
	_ = E
	if l3 != 0 {
		goto c
	}
	if l4 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if w == 0 {
		goto a
	}
c:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, y, 16803670)
	a = m.M
	return x
a:
	z = m.G0
	c = z - 16
	m.G0 = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if A&2 != 0 {
		goto d
	}
	g = 16893528
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	E = Fn4454(m, D, g, c)
	a = m.M
	h = C
f:
	m.G0 = c + 16
	i = l0 + 144
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	if F == 0 {
		goto g
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, H, 16876874)
	a = m.M
	return G
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if f != 0 {
		h = f
		goto f
	}
	g = 16899772
	goto e
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+144))) = 0
		return 19619644
	}
	I = *(*int32)(unsafe.Add(a, uint32(h+12)))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = k
	*(*int64)(unsafe.Add(a, uint32(l0+104))) = -1
	l = l0 + 116
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == k {
		o = j
		goto h
	}
	Fn2582(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	o = J
h:
	b = l0 + 12
	*(*int64)(unsafe.Add(a, uint32(l0+120))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = K + 44
	L = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	switch L + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	P = Fn8291(m, b, e, 1)
	a = m.M
	d = P
b:
	p = 0
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, uint32(Q+88)))
	if q == p {
		r = p
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = R
k:
	if r == 0 {
		goto l
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0+144))) = s
	return s
j:
	O = Fn8290(m, b, e, 1)
	a = m.M
	d = O
	goto b
i:
	N = Fn8289(m, b, e, 1)
	a = m.M
	d = N
	goto b
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	T = Fn8292(m, I, S, b, d)
	a = m.M
	t = 0
	if d == t {
		v = t
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(l0+96))) = base.B2i32(u == U)
	v = u
m:
	*(*int32)(unsafe.Add(a, uint32(l0+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = v
	return T
}
func Fn8358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var F, n, G, H, I, J, K, L, i, o, N, f, p, q, O, g int32
	var P, r, s, t, d, b, Q, u, v, R, j, w, S, k, x, y int32
	var z, T, h, U, A, B, C, D, e, c, V, E, l int32
	_, _, _, _, _, _, _, _, _, _ = L, N, O, P, Q, R, S, T, U, V
	F = 0
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	G = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	if G&1024 == F {
		H = *(*int32)(unsafe.Add(a, _consts[36]))
		Fn4467(m, H, 16807987)
		a = m.M
		return -1
	}
	I = *(*int32)(unsafe.Add(a, uint32(n+3724)))
	if I != 0 {
		J = *(*int32)(unsafe.Add(a, _consts[166]))
		Fn4467(m, J, 16852150)
		a = m.M
		return -1
	}
	if l5 != 0 {
		K = Fn8354(m, l4, l1, l2, l3, l5)
		a = m.M
		return K
	}
	L = 920
	i = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if i != 0 {
		goto e
	}
	o = 1
f:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(o)
	if i == 0 {
		goto g
	}
	N = Fn5057(m, 19666088, -1, 0)
	a = m.M
g:
	f = l4 + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 24
	p = l0 + 28
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(l4+12))) = q
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	O = 920
	g = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	P = base.B2i32(g == 1)
	if g == 1 {
		goto h
	}
	r = g
i:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(r)
	if g == 1 {
		goto a
	}
	s = 19666088
	t = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if t&1 == 0 {
		goto b
	}
	d = t
j:
	if d&2 == 0 {
		goto k
	}
	Fn5157(m, s, 1905, s)
	a = m.M
a:
	v = Fn8354(m, l4, l1, l2, l3, 0)
	a = m.M
	if -1 < v {
		l = v
		goto c
	}
	R = 920
	j = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if j != 0 {
		goto l
	}
	w = 1
m:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(w)
	if j == 0 {
		goto n
	}
	S = Fn5057(m, 19666088, -1, 0)
	a = m.M
n:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto o
	}
	x = l4 + 12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(k+4))) = y
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l4+8))) = z
	*(*int32)(unsafe.Add(a, uint32(x))) = z
o:
	T = 920
	h = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	U = base.B2i32(h == 1)
	if h == 1 {
		goto p
	}
	A = h
q:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(A)
	B = -1
	if h == 1 {
		l = B
		goto c
	}
	C = 19666088
	D = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if D&1 == 0 {
		goto d
	}
	e = D
r:
	if e&2 == 0 {
		goto s
	}
	Fn5157(m, C, 1905, C)
	a = m.M
t:
	l = B
c:
	return l
e:
	o = i
	goto f
h:
	r = 0
	goto i
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	goto b
k:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	Q = base.B2i32(b == d&255)
	if b == d&255 {
		goto v
	}
	u = b
w:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(u)
	if b == d&255 {
		goto a
	}
	if b&1 != 0 {
		d = b
		goto j
	}
	goto u
v:
	u = 0
	goto w
l:
	w = j
	goto m
p:
	A = 0
	goto q
d:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto d
s:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	V = base.B2i32(c == e&255)
	if c == e&255 {
		goto y
	}
	E = c
z:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(E)
	if c == e&255 {
		goto t
	}
	if c&1 != 0 {
		e = c
		goto r
	}
	goto x
y:
	E = 0
	goto z
}
func Fn8377(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, z, P, Q, k, R, S, T, r, U, V, l, s, c, W, t int32
	var e, X, Y, Z, aa, A, ab, ac, u, f, ad, ae, af, ag, B, n int32
	var C, v, g, ah, ai, aj, ak, D, al, am, an, h, ao, ap, aq, ar int32
	var E, as, F, at, o, w, au, av, p, aw, G, j, i, ax, H, I int32
	var x, b int32
	var y, J, K, ay int64
	var L, q, N, O float64
	_ = U
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if z == 19619052 {
		goto c
	}
	P = Fn2866(m, z, 19619052)
	a = m.M
	if P != 0 {
		goto c
	}
	Fn4503(m, 16937706, 833)
	a = m.M
	k = 0
j:
	R = *(*int32)(unsafe.Add(a, _consts[167]))
	if R != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = 1
	S = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if S != 0 {
		goto k
	}
	T = 1
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(T)
k:
	r = 19666336
	U = Fn9331(m, r)
	a = m.M
	V = Fn9332(m, r, 19551284)
	a = m.M
	if V != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = r
d:
	l = 0
	s = Fn2882(m, l, 19918268, l, l, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+20))) = s
	c = -1
	if s == 0 {
		b = c
		goto a
	}
	W = Fn2031(m, k, 16902530, s)
	a = m.M
	if W < 0 {
		b = c
		goto a
	}
	t = 0
	e = Fn2882(m, t, 19918288, t, l0, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+4))) = e
	if e == 0 {
		b = c
		goto a
	}
	X = Fn2836(m, e)
	a = m.M
	if X != 0 {
		goto e
	}
	Y = Fn2928(m, e)
	a = m.M
	if 0 <= Y {
		goto e
	}
	A = -1
l:
	if A < 0 {
		b = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ac = Fn2031(m, k, 16894593, ab)
	a = m.M
	if ac < 0 {
		b = c
		goto a
	}
	u = 0
	f = Fn2882(m, u, 19918308, u, l0, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = f
	if f == 0 {
		b = c
		goto a
	}
	ad = Fn2836(m, f)
	a = m.M
	if ad != 0 {
		goto f
	}
	ae = Fn2928(m, f)
	a = m.M
	if 0 <= ae {
		goto f
	}
	B = -1
m:
	if B < 0 {
		b = c
		goto a
	}
	n = 0
	C = Fn2882(m, n, 19918328, n, n, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+16))) = C
	if C == 0 {
		b = c
		goto a
	}
	v = 0
	g = Fn2882(m, v, 19918348, v, l0, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = g
	if g == 0 {
		b = c
		goto a
	}
	ah = Fn2836(m, g)
	a = m.M
	if ah != 0 {
		goto g
	}
	ai = Fn2928(m, g)
	a = m.M
	if 0 <= ai {
		goto g
	}
	D = -1
n:
	if D < 0 {
		b = c
		goto a
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[36]))
	an = Fn2031(m, k, 16838532, am)
	a = m.M
	if an < al {
		b = c
		goto a
	}
	h = Fn2774(m, 19918368, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == 0 {
		b = c
		goto a
	}
	ao = Fn2836(m, h)
	a = m.M
	if ao != 0 {
		goto h
	}
	ap = Fn2928(m, h)
	a = m.M
	if 0 <= ap {
		goto h
	}
	E = -1
o:
	if E < 0 {
		b = c
		goto a
	}
	y = 9223372036854775807
	as = m.G0
	F = as - 16
	J = 1000000000
	K = base.I64_div_s(y, J)
	if y-K*J != 0 {
		goto p
	}
	q = base.F64_convert_i64_s(K)
q:
	*(*float64)(unsafe.Add(a, uint32(F)+8)) = q
	ay = *(*int64)(unsafe.Add(a, _consts[170]))
	N = base.F64_mul(base.F64_convert_i64_s(ay), float64(1e-06))
	if base.F64_gt(N, q) != 0 {
		goto r
	}
	O = N
s:
	at = 0
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	w = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	if w == at {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28]))) = au
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29]))) = av + -1
	j = w
i:
	Fn2386(m, j)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j+8))) = base.F64_floor(O)
	i = j
u:
	ax = Fn5134(m, l0, 16945229, i)
	a = m.M
	if i == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto b
	}
	Fn2323(m, i)
	a = m.M
b:
	if ax < 0 {
		b = c
		goto a
	}
	x = d + 24
	*(*int32)(unsafe.Add(a, uint32(d+28))) = x
	*(*int32)(unsafe.Add(a, uint32(x))) = x
	b = 0
a:
	return b
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = Q
	goto j
e:
	Z = Fn2857(m, e)
	a = m.M
	aa = Fn5134(m, l0, Z, e)
	a = m.M
	A = aa
	goto l
f:
	af = Fn2857(m, f)
	a = m.M
	ag = Fn5134(m, l0, af, f)
	a = m.M
	B = ag
	goto m
g:
	aj = Fn2857(m, g)
	a = m.M
	ak = Fn5134(m, l0, aj, g)
	a = m.M
	D = ak
	goto n
h:
	aq = Fn2857(m, h)
	a = m.M
	ar = Fn5134(m, l0, aq, h)
	a = m.M
	E = ar
	goto o
p:
	L = base.F64_convert_i64_s(y)
	*(*float64)(unsafe.Add(a, uint32(F)+8)) = L
	q = base.F64_div(L, float64(1e+09))
	goto q
r:
	O = q
	goto s
t:
	p = Fn2589(m, 16)
	a = m.M
	if p == 0 {
		aw = Fn4493(m)
		a = m.M
		i = aw
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19603868
	G = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < G {
		j = p
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = G + 1
	j = p
	goto i
}
func Fn8540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, l, N, q, d, r, e, O, P, f, Q, R, S, b, s, T int32
	var t, U, u, v, V, n, w, W, g, X, h, x, Y, Z, y, aa int32
	var z, ab, A, i, o, j, ac, B, C, D, p, E, F, c, G, ad int32
	var H, ae, I, af, J, K, ag, k int32
	L = m.G0
	l = L - 16
	m.G0 = l
	if l3 != 0 {
		goto i
	}
	q = 0
j:
	if l3 != 0 {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	if uint32(l2+-1) < 2 {
		e = l1
		goto k
	}
c:
	d = 0
	r = Fn4625(m, l1, l2, d, l3, 19922916, 1, 2, d, d, l+4)
	a = m.M
	if r == d {
		k = d
		goto b
	}
	e = r
k:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = m.G0
	f = P - 16
	m.G0 = f
	Q = Fn1789(m, O, f+12)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if R == 0 {
		b = Q
		goto l
	}
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, S, 16788227)
	a = m.M
	b = -1
l:
	m.G0 = f + 16
	if b != -1 {
		goto d
	}
	s = 0
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if t == s {
		u = s
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = U
m:
	if u == 0 {
		goto d
	}
	k = 0
b:
	m.G0 = l + 16
	return k
i:
	N = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	q = N
	goto j
d:
	v = q + l2
	if 2 <= l2 {
		goto n
	}
	n = 19619644
	w = v + -1
o:
	if w == 0 {
		g = 19619644
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+8)))
	g = W
p:
	if n != 19619644 {
		goto q
	}
	i = 0
e:
	if g == 19619644 {
		o = -1
		goto f
	}
	if g != 19571608 {
		goto r
	}
	o = 1
f:
	j = 2147483647
	if b < 0 {
		c = j
		goto a
	}
	if 254 < uint32(b) {
		goto s
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))))
	if b != ac {
		c = j
		goto a
	}
s:
	B = Fn4144(m, b, i)
	a = m.M
	C = Fn4145(m, b, i)
	a = m.M
	if B < 0 {
		c = j
		goto a
	}
	if C < 0 {
		c = j
		goto a
	}
	D = C - B
	if o != 0 {
		goto t
	}
	p = 0
u:
	if b&2147483646 != 264 {
		goto v
	}
	E = p
w:
	if b != 263 {
		goto x
	}
	F = p
y:
	c = F
a:
	if c == -1 {
		goto g
	}
	if c != 2147483647 {
		K = c
		goto h
	}
	G = 16875826
z:
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ad, G)
	a = m.M
g:
	H = 0
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if I == H {
		J = H
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = af
A:
	if J == 0 {
		goto B
	}
	k = 0
	goto b
n:
	V = *(*int32)(unsafe.Add(a, uint32(e+4)))
	n = V
	w = v + -2
	goto o
h:
	ag = Fn1784(m, K)
	a = m.M
	k = ag
	goto b
q:
	X = m.G0
	h = X - 16
	m.G0 = h
	x = Fn1789(m, n, h+12)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if Y == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, Z, 16876685)
	a = m.M
C:
	m.G0 = h + 16
	if x != -1 {
		i = x
		goto e
	}
	y = 0
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if z == y {
		A = y
		goto D
	}
	ab = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = ab
D:
	if A != 0 {
		goto g
	}
	i = -1
	goto e
r:
	if g != 19571624 {
		G = 16895723
		goto z
	}
	o = 0
	goto f
t:
	p = D
	goto u
v:
	E = D
	goto w
x:
	F = E
	goto y
B:
	K = -1
	goto h
}
func Fn8728(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, b, g int32
	c = 0
	for {
		d = l0 + c
		e = 0
		*(*uint16)(unsafe.Add(a, uint32(d+152))) = uint16(e)
		*(*uint16)(unsafe.Add(a, uint32(d+148))) = uint16(e)
		f = c + 8
		if f != 1144 {
			c = f
			continue
		}
		break
		break
	}
	b = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2744)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2740)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2736)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2732)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2728)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2724)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2720)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2716)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2712)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2708)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2704)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2700)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2696)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2692)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2688)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2684)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2556)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2552)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2548)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2544)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2540)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2536)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2532)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2528)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2524)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2520)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2516)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2512)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2508)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2504)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2500)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2496)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2492)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2488)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2484)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2480)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2476)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2472)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2468)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2464)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2460)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2456)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2452)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2448)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2444)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2440)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[172]))) = 0
	g = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1172)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[173]))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28]))) = b
	return
}
func Fn8729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, z, h, i, j, A, k, B, C, l, n, D, o, e, f int32
	var p, q, E, r, F, G, s, H, g, t, d, I, u, J, v, K int32
	var w, L, x, y, N, O, P, Q, R int32
	b = l2
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[174])))
	if c < 14 {
		D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[175]))))
		o = int32(int64(D) | int64(l3<<(uint(c)%32)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[175]))) = uint16(o)
		e = c + 3
		f = o
	} else {
		z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[175]))))
		h = int32(int64(z) | int64(l3<<(uint(c)%32)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[175]))) = uint16(h)
		i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		j = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + j
		A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*uint8)(unsafe.Add(a, uint32(i+A))) = uint8(h)
		k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k + j
		B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))))
		*(*uint8)(unsafe.Add(a, uint32(k+B))) = uint8(C)
		l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[174])))
		n = int32(uint32(l3&65535) >> (uint(16-l) % 32))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[175]))) = uint16(n)
		e = l + -13
		f = n
	}
	if e < 9 {
		if e < 1 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s + 1
			H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*uint8)(unsafe.Add(a, uint32(s+H))) = uint8(f)
		}
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		q = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p + q
		E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*uint8)(unsafe.Add(a, uint32(p+E))) = uint8(f)
		r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + q
		F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))))
		*(*uint8)(unsafe.Add(a, uint32(r+F))) = uint8(G)
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[174]))) = g
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[175]))) = uint16(g)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + d
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(t+I))) = uint8(b)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u + d
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = 8
	K = int32(uint32(b) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(u+J))) = uint8(K)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + d
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = b ^ 65535
	*(*uint8)(unsafe.Add(a, uint32(w+L))) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + d
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = int32(uint32(x) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(y+N))) = uint8(O)
	if b == g {
	} else {
		if b == 0 {
		} else {
			P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			base.MemoryCopy(m, P+Q, l1, b)
		}
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R + b
	return
}
func Fn8745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bx, ef, gc, gd, ge, f4, gf, gg, f5 int64
	var gh, gi, gj, dz, by, gk, hc, f6, c, l, hd, n, he, u, hf, hg int32
	var d, gl, dA, bz, y, f7, hh, eg, C, dB, eh, hi, dC, D, ei, hj int32
	var ej, E, ek, hk, el, F, dD, em, hl, G, dE, en, hm, H, eo, hn int32
	var I, ep, ho, J, eq, hp, K, er, hq, L, es, hr, N, et, hs, bA int32
	var eu, ht, bB, ev, hu, O, ew, hv, h, gm, P, ex, hw, gn, bC, hx int32
	var ey, Q, hy, ez, R, hz, eA, S, hA, T, hB, U, hC, V, hD, W int32
	var hE, X, hF, Y, hG, Z, hH, aa, hI, ab, hJ, ac, hK, ad, hL, dF int32
	var hM, dG, hN, gp, dH, hO, eB, dI, hP, gq, bD, hQ, eC, bE, hR, bF int32
	var hS, bG, hT, bH, hU, bI, hV, bJ, hW, bK, hX, bL, hY, bM, hZ, bN int32
	var h0, bO, h1, bP, h2, bQ, h3, eD, bR, h4, eE, bS, h5, eF, bT, h6 int32
	var eG, bU, h7, bV, h8, bW, h9, bX, ia, bY, ib, bZ, ic, b0, id, b1 int32
	var ie, b2, ig, b3, ih, dJ, ii, eH, ij, gr, gs, gt, gu, gv, gw, gx int32
	var gy, o, ik, p, il, v, im, in, e, gz, dK, b4, z, f8, io, eI int32
	var ae, dL, eJ, ip, dM, af, eK, iq, eL, ag, eM, ir, eN, ah, dN, eO int32
	var is, ai, dO, eP, it, aj, eQ, iu, ak, eR, iv, al, eS, iw, am, eT int32
	var ix, an, eU, iy, ao, eV, iz, b5, eW, iA, b6, eX, iB, ap, eY, iC int32
	var i, gA, aq, eZ, iD, gB, b7, iE, e0, ar, iF, e1, as, iG, e2, at int32
	var iH, au, iI, av, iJ, aw, iK, ax, iL, ay, iM, az, iN, aA, iO, aB int32
	var iP, aC, iQ, aD, iR, aE, iS, dP, iT, dQ, iU, gC, dR, iV, e3, dS int32
	var iW, gD, b8, iX, e4, b9, iY, ca, iZ, cb, i0, cc, i1, cd, i2, ce int32
	var i3, cf, i4, cg, i5, ch, i6, ci, i7, cj, i8, ck, i9, cl, ja, e5 int32
	var cm, jb, e6, cn, jc, e7, co, jd, e8, cp, je, cq, jf, cr, jg, cs int32
	var jh, ct, ji, cu, jj, cv, jk, cw, jl, cx, jm, cy, jn, dT, jo, e9 int32
	var jp, gE, gF, gG, gH, gI, gJ, gK, dU, b, gL, q, jq, r, jr, w int32
	var js, jt, f, gM, dV, cz, A, f9, ju, fa, aF, dW, fb, jv, dX, aG int32
	var fc, jw, fd, aH, fe, jx, ff, aI, dY, fg, jy, aJ, dZ, fh, jz, aK int32
	var fi, jA, aL, fj, jB, aM, fk, jC, aN, fl, jD, aO, fm, jE, aP, fn int32
	var jF, cA, fo, jG, cB, fp, jH, aQ, fq, jI, j, gN, aR, fr, jJ, gO int32
	var cC, jK, fs, aS, jL, ft, aT, jM, fu, aU, jN, aV, jO, aW, jP, aX int32
	var jQ, aY, jR, aZ, jS, a0, jT, a1, jU, a2, jV, a3, jW, a4, jX, a5 int32
	var jY, d0, jZ, d1, j0, gP, d2, j1, fv, d3, j2, gQ, cD, j3, fw, cE int32
	var j4, cF, j5, cG, j6, cH, j7, cI, j8, cJ, j9, cK, ka, cL, kb, cM int32
	var kc, cN, kd, cO, ke, cP, kf, cQ, kg, fx, cR, kh, fy, cS, ki, fz int32
	var cT, kj, fA, cU, kk, cV, kl, cW, km, cX, kn, cY, ko, cZ, kp, c0 int32
	var kq, c1, kr, c2, ks, c3, kt, d4, ku, fB, kv, gR, gS, gT, gU, gV int32
	var ga, gW, gX, gY, s, kw, t, kx, x, ky, kz, g, gZ, d5, c4, B int32
	var gb, kA, fC, a6, d6, fD, kB, d7, a7, fE, kC, fF, a8, fG, kD, fH int32
	var a9, d8, fI, kE, ba, d9, fJ, kF, bb, fK, kG, bc, fL, kH, bd, fM int32
	var kI, be, fN, kJ, bf, fO, kK, bg, fP, kL, c5, fQ, kM, c6, fR, kN int32
	var bh, fS, kO, k, g0, bi, fT, kP, g1, c7, kQ, fU, bj, kR, fV, bk int32
	var kS, fW, bl, kT, bm, kU, bn, kV, bo, kW, bp, kX, bq, kY, br, kZ int32
	var bs, k0, bt, k1, bu, k2, bv, k3, bw, k4, ea, k5, eb, k6, g2, ec int32
	var k7, fX, ed, k8, g3, c8, k9, fY, c9, la, da, lb, db, lc, dc, ld int32
	var dd, le, de, lf, df, lg, dg, lh, dh, li, di, lj, dj, lk, dk, ll int32
	var dl, lm, fZ, dm, ln, f0, dn, lo, f1, do, lp, f2, dp, lq, dq, lr int32
	var dr, ls, ds, lt, dt, lu, du, lv, dv, lw, dw, lx, dx, ly, dy, lz int32
	var ee, lA, f3, lB, g4, g5, g6, g7, g8, g9, ha, hb int32
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ef = base.I64_extend_i32_u(l2)
	if uint64(2305843009213693951-bx) < uint64(ef) {
		hb = 3
	} else {
		gh = 64
		gc = bx & 63
		gd = 0
		gi = base.B2i32(gc == gd)
		gj = base.B2i32(bx != gd) & gi
		if gj != 0 {
			dz = gh
		} else {
			dz = base.I32_wrap_i64(gc)
		}
		by = gh - dz
		if uint32(by) < uint32(l2) {
			if dz != 0 {
				dU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				b = *(*int32)(unsafe.Add(a, uint32(l0)))
				if by == 0 {
				} else {
					base.MemoryCopy(m, dU+dz, l1, by)
				}
				f4 = bx + base.I64_extend_i32_u(by)
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f4
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dU
				*(*int32)(unsafe.Add(a, uint32(l0))) = b
				gL = l1 + by
				if f4 == 0 {
				} else {
					q = b + 12
					jq = *(*int32)(unsafe.Add(a, uint32(q)))
					r = b + 8
					jr = *(*int32)(unsafe.Add(a, uint32(r)))
					w = b + 4
					js = *(*int32)(unsafe.Add(a, uint32(w)))
					jt = *(*int32)(unsafe.Add(a, uint32(b)))
					f = dU
					gM = 1
					dV = jq
					cz = jr
					A = js
					f9 = jt
					for {
						ju = *(*int32)(unsafe.Add(a, uint32(f)))
						fa = 7
						aF = base.I32_rotl(f9+ju+((cz^dV)&A^dV)+-680876936, fa) + A
						*(*int32)(unsafe.Add(a, uint32(b))) = aF
						dW = 4
						fb = f + dW
						jv = *(*int32)(unsafe.Add(a, uint32(fb)))
						dX = 12
						aG = base.I32_rotl(dV+jv+((A^cz)&aF^cz)+-389564586, dX) + aF
						*(*int32)(unsafe.Add(a, uint32(q))) = aG
						fc = f + 8
						jw = *(*int32)(unsafe.Add(a, uint32(fc)))
						fd = 17
						aH = base.I32_rotl(cz+jw+((aF^A)&aG^A)+606105819, fd) + aG
						*(*int32)(unsafe.Add(a, uint32(r))) = aH
						fe = f + dX
						jx = *(*int32)(unsafe.Add(a, uint32(fe)))
						ff = 22
						aI = base.I32_rotl(A+jx+((aG^aF)&aH^aF)+-1044525330, ff) + aH
						*(*int32)(unsafe.Add(a, uint32(w))) = aI
						dY = 16
						fg = f + dY
						jy = *(*int32)(unsafe.Add(a, uint32(fg)))
						aJ = base.I32_rotl(aF+jy+((aH^aG)&aI^aG)+-176418897, fa) + aI
						*(*int32)(unsafe.Add(a, uint32(b))) = aJ
						dZ = 20
						fh = f + dZ
						jz = *(*int32)(unsafe.Add(a, uint32(fh)))
						aK = base.I32_rotl(aG+jz+((aI^aH)&aJ^aH)+1200080426, dX) + aJ
						*(*int32)(unsafe.Add(a, uint32(q))) = aK
						fi = f + 24
						jA = *(*int32)(unsafe.Add(a, uint32(fi)))
						aL = base.I32_rotl(jA+aH+((aJ^aI)&aK^aI)+-1473231341, fd) + aK
						*(*int32)(unsafe.Add(a, uint32(r))) = aL
						fj = f + 28
						jB = *(*int32)(unsafe.Add(a, uint32(fj)))
						aM = base.I32_rotl(jB+aI+((aK^aJ)&aL^aJ)+-45705983, ff) + aL
						*(*int32)(unsafe.Add(a, uint32(w))) = aM
						fk = f + 32
						jC = *(*int32)(unsafe.Add(a, uint32(fk)))
						aN = base.I32_rotl(jC+aJ+((aL^aK)&aM^aK)+1770035416, fa) + aM
						*(*int32)(unsafe.Add(a, uint32(b))) = aN
						fl = f + 36
						jD = *(*int32)(unsafe.Add(a, uint32(fl)))
						aO = base.I32_rotl(jD+aK+((aM^aL)&aN^aL)+-1958414417, dX) + aN
						*(*int32)(unsafe.Add(a, uint32(q))) = aO
						fm = f + 40
						jE = *(*int32)(unsafe.Add(a, uint32(fm)))
						aP = base.I32_rotl(jE+aL+((aN^aM)&aO^aM)+-42063, fd) + aO
						*(*int32)(unsafe.Add(a, uint32(r))) = aP
						fn = f + 44
						jF = *(*int32)(unsafe.Add(a, uint32(fn)))
						cA = base.I32_rotl(jF+aM+((aO^aN)&aP^aN)+-1990404162, ff) + aP
						*(*int32)(unsafe.Add(a, uint32(w))) = cA
						fo = f + 48
						jG = *(*int32)(unsafe.Add(a, uint32(fo)))
						cB = base.I32_rotl(jG+aN+((aP^aO)&cA^aO)+1804603682, fa) + cA
						*(*int32)(unsafe.Add(a, uint32(b))) = cB
						fp = f + 52
						jH = *(*int32)(unsafe.Add(a, uint32(fp)))
						aQ = base.I32_rotl(jH+aO+((cA^aP)&cB^aP)+-40341101, dX) + cB
						*(*int32)(unsafe.Add(a, uint32(q))) = aQ
						fq = f + 56
						jI = *(*int32)(unsafe.Add(a, uint32(fq)))
						j = -1
						gN = aQ ^ j
						aR = base.I32_rotl(jI+aP+(aQ&cB|cA&gN)+-1502002290, fd) + aQ
						*(*int32)(unsafe.Add(a, uint32(r))) = aR
						fr = f + 60
						jJ = *(*int32)(unsafe.Add(a, uint32(fr)))
						gO = aR ^ j
						cC = base.I32_rotl(jJ+cA+(aR&aQ|cB&gO)+1236535329, ff) + aR
						*(*int32)(unsafe.Add(a, uint32(w))) = cC
						jK = *(*int32)(unsafe.Add(a, uint32(fb)))
						fs = 5
						aS = base.I32_rotl(jK+cB+(cC&aQ|aR&gN)+-165796510, fs) + cC
						*(*int32)(unsafe.Add(a, uint32(b))) = aS
						jL = *(*int32)(unsafe.Add(a, uint32(fi)))
						ft = 9
						aT = base.I32_rotl(jL+aQ+(aS&aR|cC&gO)+-1069501632, ft) + aS
						*(*int32)(unsafe.Add(a, uint32(q))) = aT
						jM = *(*int32)(unsafe.Add(a, uint32(fn)))
						fu = 14
						aU = base.I32_rotl(jM+aR+((aT^aS)&cC^aS)+643717713, fu) + aT
						*(*int32)(unsafe.Add(a, uint32(r))) = aU
						jN = *(*int32)(unsafe.Add(a, uint32(f)))
						aV = base.I32_rotl(jN+cC+((aU^aT)&aS^aT)+-373897302, dZ) + aU
						*(*int32)(unsafe.Add(a, uint32(w))) = aV
						jO = *(*int32)(unsafe.Add(a, uint32(fh)))
						aW = base.I32_rotl(jO+aS+((aV^aU)&aT^aU)+-701558691, fs) + aV
						*(*int32)(unsafe.Add(a, uint32(b))) = aW
						jP = *(*int32)(unsafe.Add(a, uint32(fm)))
						aX = base.I32_rotl(jP+aT+((aW^aV)&aU^aV)+38016083, ft) + aW
						*(*int32)(unsafe.Add(a, uint32(q))) = aX
						jQ = *(*int32)(unsafe.Add(a, uint32(fr)))
						aY = base.I32_rotl(jQ+aU+((aX^aW)&aV^aW)+-660478335, fu) + aX
						*(*int32)(unsafe.Add(a, uint32(r))) = aY
						jR = *(*int32)(unsafe.Add(a, uint32(fg)))
						aZ = base.I32_rotl(jR+aV+((aY^aX)&aW^aX)+-405537848, dZ) + aY
						*(*int32)(unsafe.Add(a, uint32(w))) = aZ
						jS = *(*int32)(unsafe.Add(a, uint32(fl)))
						a0 = base.I32_rotl(jS+aW+((aZ^aY)&aX^aY)+568446438, fs) + aZ
						*(*int32)(unsafe.Add(a, uint32(b))) = a0
						jT = *(*int32)(unsafe.Add(a, uint32(fq)))
						a1 = base.I32_rotl(jT+aX+((a0^aZ)&aY^aZ)+-1019803690, ft) + a0
						*(*int32)(unsafe.Add(a, uint32(q))) = a1
						jU = *(*int32)(unsafe.Add(a, uint32(fe)))
						a2 = base.I32_rotl(jU+aY+((a1^a0)&aZ^a0)+-187363961, fu) + a1
						*(*int32)(unsafe.Add(a, uint32(r))) = a2
						jV = *(*int32)(unsafe.Add(a, uint32(fk)))
						a3 = base.I32_rotl(jV+aZ+((a2^a1)&a0^a1)+1163531501, dZ) + a2
						*(*int32)(unsafe.Add(a, uint32(w))) = a3
						jW = *(*int32)(unsafe.Add(a, uint32(fp)))
						a4 = base.I32_rotl(jW+a0+((a3^a2)&a1^a2)+-1444681467, fs) + a3
						*(*int32)(unsafe.Add(a, uint32(b))) = a4
						jX = *(*int32)(unsafe.Add(a, uint32(fc)))
						a5 = base.I32_rotl(jX+a1+((a4^a3)&a2^a3)+-51403784, ft) + a4
						*(*int32)(unsafe.Add(a, uint32(q))) = a5
						jY = *(*int32)(unsafe.Add(a, uint32(fj)))
						d0 = base.I32_rotl(jY+a2+((a5^a4)&a3^a4)+1735328473, fu) + a5
						*(*int32)(unsafe.Add(a, uint32(r))) = d0
						jZ = *(*int32)(unsafe.Add(a, uint32(fo)))
						d1 = base.I32_rotl(jZ+a3+((d0^a5)&a4^a5)+-1926607734, dZ) + d0
						*(*int32)(unsafe.Add(a, uint32(w))) = d1
						j0 = *(*int32)(unsafe.Add(a, uint32(fh)))
						gP = d1 ^ d0
						d2 = base.I32_rotl(j0+a4+(gP^a5)+-378558, dW) + d1
						*(*int32)(unsafe.Add(a, uint32(b))) = d2
						j1 = *(*int32)(unsafe.Add(a, uint32(fk)))
						fv = 11
						d3 = base.I32_rotl(j1+a5+(d2^gP)+-2022574463, fv) + d2
						*(*int32)(unsafe.Add(a, uint32(q))) = d3
						j2 = *(*int32)(unsafe.Add(a, uint32(fn)))
						gQ = d3 ^ d2
						cD = base.I32_rotl(j2+d0+(gQ^d1)+1839030562, dY) + d3
						*(*int32)(unsafe.Add(a, uint32(r))) = cD
						j3 = *(*int32)(unsafe.Add(a, uint32(fq)))
						fw = 23
						cE = base.I32_rotl(j3+d1+(gQ^cD)+-35309556, fw) + cD
						*(*int32)(unsafe.Add(a, uint32(w))) = cE
						j4 = *(*int32)(unsafe.Add(a, uint32(fb)))
						cF = base.I32_rotl(j4+d2+(cD^d3^cE)+-1530992060, dW) + cE
						*(*int32)(unsafe.Add(a, uint32(b))) = cF
						j5 = *(*int32)(unsafe.Add(a, uint32(fg)))
						cG = base.I32_rotl(j5+d3+(cE^cD^cF)+1272893353, fv) + cF
						*(*int32)(unsafe.Add(a, uint32(q))) = cG
						j6 = *(*int32)(unsafe.Add(a, uint32(fj)))
						cH = base.I32_rotl(j6+cD+(cF^cE^cG)+-155497632, dY) + cG
						*(*int32)(unsafe.Add(a, uint32(r))) = cH
						j7 = *(*int32)(unsafe.Add(a, uint32(fm)))
						cI = base.I32_rotl(j7+cE+(cG^cF^cH)+-1094730640, fw) + cH
						*(*int32)(unsafe.Add(a, uint32(w))) = cI
						j8 = *(*int32)(unsafe.Add(a, uint32(fp)))
						cJ = base.I32_rotl(j8+cF+(cH^cG^cI)+681279174, dW) + cI
						*(*int32)(unsafe.Add(a, uint32(b))) = cJ
						j9 = *(*int32)(unsafe.Add(a, uint32(f)))
						cK = base.I32_rotl(j9+cG+(cI^cH^cJ)+-358537222, fv) + cJ
						*(*int32)(unsafe.Add(a, uint32(q))) = cK
						ka = *(*int32)(unsafe.Add(a, uint32(fe)))
						cL = base.I32_rotl(ka+cH+(cJ^cI^cK)+-722521979, dY) + cK
						*(*int32)(unsafe.Add(a, uint32(r))) = cL
						kb = *(*int32)(unsafe.Add(a, uint32(fi)))
						cM = base.I32_rotl(kb+cI+(cK^cJ^cL)+76029189, fw) + cL
						*(*int32)(unsafe.Add(a, uint32(w))) = cM
						kc = *(*int32)(unsafe.Add(a, uint32(fl)))
						cN = base.I32_rotl(kc+cJ+(cL^cK^cM)+-640364487, dW) + cM
						*(*int32)(unsafe.Add(a, uint32(b))) = cN
						kd = *(*int32)(unsafe.Add(a, uint32(fo)))
						cO = base.I32_rotl(kd+cK+(cM^cL^cN)+-421815835, fv) + cN
						*(*int32)(unsafe.Add(a, uint32(q))) = cO
						ke = *(*int32)(unsafe.Add(a, uint32(fr)))
						cP = base.I32_rotl(ke+cL+(cN^cM^cO)+530742520, dY) + cO
						*(*int32)(unsafe.Add(a, uint32(r))) = cP
						kf = *(*int32)(unsafe.Add(a, uint32(fc)))
						cQ = base.I32_rotl(kf+cM+(cO^cN^cP)+-995338651, fw) + cP
						*(*int32)(unsafe.Add(a, uint32(w))) = cQ
						kg = *(*int32)(unsafe.Add(a, uint32(f)))
						fx = 6
						cR = base.I32_rotl(kg+cN+(cQ|(cO^j)^cP)+-198630844, fx) + cQ
						*(*int32)(unsafe.Add(a, uint32(b))) = cR
						kh = *(*int32)(unsafe.Add(a, uint32(fj)))
						fy = 10
						cS = base.I32_rotl(kh+cO+(cR|(cP^j)^cQ)+1126891415, fy) + cR
						*(*int32)(unsafe.Add(a, uint32(q))) = cS
						ki = *(*int32)(unsafe.Add(a, uint32(fq)))
						fz = 15
						cT = base.I32_rotl(ki+cP+(cS|(cQ^j)^cR)+-1416354905, fz) + cS
						*(*int32)(unsafe.Add(a, uint32(r))) = cT
						kj = *(*int32)(unsafe.Add(a, uint32(fh)))
						fA = 21
						cU = base.I32_rotl(kj+cQ+(cT|(cR^j)^cS)+-57434055, fA) + cT
						*(*int32)(unsafe.Add(a, uint32(w))) = cU
						kk = *(*int32)(unsafe.Add(a, uint32(fo)))
						cV = base.I32_rotl(kk+cR+(cU|(cS^j)^cT)+1700485571, fx) + cU
						*(*int32)(unsafe.Add(a, uint32(b))) = cV
						kl = *(*int32)(unsafe.Add(a, uint32(fe)))
						cW = base.I32_rotl(kl+cS+(cV|(cT^j)^cU)+-1894986606, fy) + cV
						*(*int32)(unsafe.Add(a, uint32(q))) = cW
						km = *(*int32)(unsafe.Add(a, uint32(fm)))
						cX = base.I32_rotl(km+cT+(cW|(cU^j)^cV)+-1051523, fz) + cW
						*(*int32)(unsafe.Add(a, uint32(r))) = cX
						kn = *(*int32)(unsafe.Add(a, uint32(fb)))
						cY = base.I32_rotl(kn+cU+(cX|(cV^j)^cW)+-2054922799, fA) + cX
						*(*int32)(unsafe.Add(a, uint32(w))) = cY
						ko = *(*int32)(unsafe.Add(a, uint32(fk)))
						cZ = base.I32_rotl(ko+cV+(cY|(cW^j)^cX)+1873313359, fx) + cY
						*(*int32)(unsafe.Add(a, uint32(b))) = cZ
						kp = *(*int32)(unsafe.Add(a, uint32(fr)))
						c0 = base.I32_rotl(kp+cW+(cZ|(cX^j)^cY)+-30611744, fy) + cZ
						*(*int32)(unsafe.Add(a, uint32(q))) = c0
						kq = *(*int32)(unsafe.Add(a, uint32(fi)))
						c1 = base.I32_rotl(kq+cX+(c0|(cY^j)^cZ)+-1560198380, fz) + c0
						*(*int32)(unsafe.Add(a, uint32(r))) = c1
						kr = *(*int32)(unsafe.Add(a, uint32(fp)))
						c2 = base.I32_rotl(kr+cY+(c1|(cZ^j)^c0)+1309151649, fA) + c1
						*(*int32)(unsafe.Add(a, uint32(w))) = c2
						ks = *(*int32)(unsafe.Add(a, uint32(fg)))
						c3 = base.I32_rotl(ks+cZ+(c2|(c0^j)^c1)+-145523070, fx) + c2
						*(*int32)(unsafe.Add(a, uint32(b))) = c3
						kt = *(*int32)(unsafe.Add(a, uint32(fn)))
						d4 = base.I32_rotl(kt+c0+(c3|(c1^j)^c2)+-1120210379, fy) + c3
						*(*int32)(unsafe.Add(a, uint32(q))) = d4
						ku = *(*int32)(unsafe.Add(a, uint32(fc)))
						fB = base.I32_rotl(ku+c1+(d4|(c2^j)^c3)+718787259, fz) + d4
						*(*int32)(unsafe.Add(a, uint32(r))) = fB
						kv = *(*int32)(unsafe.Add(a, uint32(fl)))
						gR = d4 + dV
						*(*int32)(unsafe.Add(a, uint32(q))) = gR
						gS = fB + cz
						*(*int32)(unsafe.Add(a, uint32(r))) = gS
						gT = c3 + f9
						*(*int32)(unsafe.Add(a, uint32(b))) = gT
						gU = fB + A + base.I32_rotl(kv+c2+(fB|(c3^j)^d4)+-343485551, fA)
						*(*int32)(unsafe.Add(a, uint32(w))) = gU
						gV = gM + j
						if gV != 0 {
							f = f + 64
							gM = gV
							dV = gR
							cz = gS
							A = gU
							f9 = gT
							continue
						}
						break
						break
					}
				}
				ga = l2 - by
				gf = base.I64_extend_i32_u(ga)
				gg = gf & 63
				if gg == 0 {
					gW = 64
				} else {
					gW = base.I32_wrap_i64(gg)
				}
				gX = ga - gW
				gY = int32(uint32(gX) >> 6)
				if gY == 0 {
				} else {
					s = b + 12
					kw = *(*int32)(unsafe.Add(a, uint32(s)))
					t = b + 8
					kx = *(*int32)(unsafe.Add(a, uint32(t)))
					x = b + 4
					ky = *(*int32)(unsafe.Add(a, uint32(x)))
					kz = *(*int32)(unsafe.Add(a, uint32(b)))
					g = gL
					gZ = gY
					d5 = kw
					c4 = kx
					B = ky
					gb = kz
					for {
						kA = *(*int32)(unsafe.Add(a, uint32(g)))
						fC = 7
						a6 = base.I32_rotl(gb+kA+((c4^d5)&B^d5)+-680876936, fC) + B
						*(*int32)(unsafe.Add(a, uint32(b))) = a6
						d6 = 4
						fD = g + d6
						kB = *(*int32)(unsafe.Add(a, uint32(fD)))
						d7 = 12
						a7 = base.I32_rotl(d5+kB+((B^c4)&a6^c4)+-389564586, d7) + a6
						*(*int32)(unsafe.Add(a, uint32(s))) = a7
						fE = g + 8
						kC = *(*int32)(unsafe.Add(a, uint32(fE)))
						fF = 17
						a8 = base.I32_rotl(c4+kC+((a6^B)&a7^B)+606105819, fF) + a7
						*(*int32)(unsafe.Add(a, uint32(t))) = a8
						fG = g + d7
						kD = *(*int32)(unsafe.Add(a, uint32(fG)))
						fH = 22
						a9 = base.I32_rotl(B+kD+((a7^a6)&a8^a6)+-1044525330, fH) + a8
						*(*int32)(unsafe.Add(a, uint32(x))) = a9
						d8 = 16
						fI = g + d8
						kE = *(*int32)(unsafe.Add(a, uint32(fI)))
						ba = base.I32_rotl(a6+kE+((a8^a7)&a9^a7)+-176418897, fC) + a9
						*(*int32)(unsafe.Add(a, uint32(b))) = ba
						d9 = 20
						fJ = g + d9
						kF = *(*int32)(unsafe.Add(a, uint32(fJ)))
						bb = base.I32_rotl(a7+kF+((a9^a8)&ba^a8)+1200080426, d7) + ba
						*(*int32)(unsafe.Add(a, uint32(s))) = bb
						fK = g + 24
						kG = *(*int32)(unsafe.Add(a, uint32(fK)))
						bc = base.I32_rotl(kG+a8+((ba^a9)&bb^a9)+-1473231341, fF) + bb
						*(*int32)(unsafe.Add(a, uint32(t))) = bc
						fL = g + 28
						kH = *(*int32)(unsafe.Add(a, uint32(fL)))
						bd = base.I32_rotl(kH+a9+((bb^ba)&bc^ba)+-45705983, fH) + bc
						*(*int32)(unsafe.Add(a, uint32(x))) = bd
						fM = g + 32
						kI = *(*int32)(unsafe.Add(a, uint32(fM)))
						be = base.I32_rotl(kI+ba+((bc^bb)&bd^bb)+1770035416, fC) + bd
						*(*int32)(unsafe.Add(a, uint32(b))) = be
						fN = g + 36
						kJ = *(*int32)(unsafe.Add(a, uint32(fN)))
						bf = base.I32_rotl(kJ+bb+((bd^bc)&be^bc)+-1958414417, d7) + be
						*(*int32)(unsafe.Add(a, uint32(s))) = bf
						fO = g + 40
						kK = *(*int32)(unsafe.Add(a, uint32(fO)))
						bg = base.I32_rotl(kK+bc+((be^bd)&bf^bd)+-42063, fF) + bf
						*(*int32)(unsafe.Add(a, uint32(t))) = bg
						fP = g + 44
						kL = *(*int32)(unsafe.Add(a, uint32(fP)))
						c5 = base.I32_rotl(kL+bd+((bf^be)&bg^be)+-1990404162, fH) + bg
						*(*int32)(unsafe.Add(a, uint32(x))) = c5
						fQ = g + 48
						kM = *(*int32)(unsafe.Add(a, uint32(fQ)))
						c6 = base.I32_rotl(kM+be+((bg^bf)&c5^bf)+1804603682, fC) + c5
						*(*int32)(unsafe.Add(a, uint32(b))) = c6
						fR = g + 52
						kN = *(*int32)(unsafe.Add(a, uint32(fR)))
						bh = base.I32_rotl(kN+bf+((c5^bg)&c6^bg)+-40341101, d7) + c6
						*(*int32)(unsafe.Add(a, uint32(s))) = bh
						fS = g + 56
						kO = *(*int32)(unsafe.Add(a, uint32(fS)))
						k = -1
						g0 = bh ^ k
						bi = base.I32_rotl(kO+bg+(bh&c6|c5&g0)+-1502002290, fF) + bh
						*(*int32)(unsafe.Add(a, uint32(t))) = bi
						fT = g + 60
						kP = *(*int32)(unsafe.Add(a, uint32(fT)))
						g1 = bi ^ k
						c7 = base.I32_rotl(kP+c5+(bi&bh|c6&g1)+1236535329, fH) + bi
						*(*int32)(unsafe.Add(a, uint32(x))) = c7
						kQ = *(*int32)(unsafe.Add(a, uint32(fD)))
						fU = 5
						bj = base.I32_rotl(kQ+c6+(c7&bh|bi&g0)+-165796510, fU) + c7
						*(*int32)(unsafe.Add(a, uint32(b))) = bj
						kR = *(*int32)(unsafe.Add(a, uint32(fK)))
						fV = 9
						bk = base.I32_rotl(kR+bh+(bj&bi|c7&g1)+-1069501632, fV) + bj
						*(*int32)(unsafe.Add(a, uint32(s))) = bk
						kS = *(*int32)(unsafe.Add(a, uint32(fP)))
						fW = 14
						bl = base.I32_rotl(kS+bi+((bk^bj)&c7^bj)+643717713, fW) + bk
						*(*int32)(unsafe.Add(a, uint32(t))) = bl
						kT = *(*int32)(unsafe.Add(a, uint32(g)))
						bm = base.I32_rotl(kT+c7+((bl^bk)&bj^bk)+-373897302, d9) + bl
						*(*int32)(unsafe.Add(a, uint32(x))) = bm
						kU = *(*int32)(unsafe.Add(a, uint32(fJ)))
						bn = base.I32_rotl(kU+bj+((bm^bl)&bk^bl)+-701558691, fU) + bm
						*(*int32)(unsafe.Add(a, uint32(b))) = bn
						kV = *(*int32)(unsafe.Add(a, uint32(fO)))
						bo = base.I32_rotl(kV+bk+((bn^bm)&bl^bm)+38016083, fV) + bn
						*(*int32)(unsafe.Add(a, uint32(s))) = bo
						kW = *(*int32)(unsafe.Add(a, uint32(fT)))
						bp = base.I32_rotl(kW+bl+((bo^bn)&bm^bn)+-660478335, fW) + bo
						*(*int32)(unsafe.Add(a, uint32(t))) = bp
						kX = *(*int32)(unsafe.Add(a, uint32(fI)))
						bq = base.I32_rotl(kX+bm+((bp^bo)&bn^bo)+-405537848, d9) + bp
						*(*int32)(unsafe.Add(a, uint32(x))) = bq
						kY = *(*int32)(unsafe.Add(a, uint32(fN)))
						br = base.I32_rotl(kY+bn+((bq^bp)&bo^bp)+568446438, fU) + bq
						*(*int32)(unsafe.Add(a, uint32(b))) = br
						kZ = *(*int32)(unsafe.Add(a, uint32(fS)))
						bs = base.I32_rotl(kZ+bo+((br^bq)&bp^bq)+-1019803690, fV) + br
						*(*int32)(unsafe.Add(a, uint32(s))) = bs
						k0 = *(*int32)(unsafe.Add(a, uint32(fG)))
						bt = base.I32_rotl(k0+bp+((bs^br)&bq^br)+-187363961, fW) + bs
						*(*int32)(unsafe.Add(a, uint32(t))) = bt
						k1 = *(*int32)(unsafe.Add(a, uint32(fM)))
						bu = base.I32_rotl(k1+bq+((bt^bs)&br^bs)+1163531501, d9) + bt
						*(*int32)(unsafe.Add(a, uint32(x))) = bu
						k2 = *(*int32)(unsafe.Add(a, uint32(fR)))
						bv = base.I32_rotl(k2+br+((bu^bt)&bs^bt)+-1444681467, fU) + bu
						*(*int32)(unsafe.Add(a, uint32(b))) = bv
						k3 = *(*int32)(unsafe.Add(a, uint32(fE)))
						bw = base.I32_rotl(k3+bs+((bv^bu)&bt^bu)+-51403784, fV) + bv
						*(*int32)(unsafe.Add(a, uint32(s))) = bw
						k4 = *(*int32)(unsafe.Add(a, uint32(fL)))
						ea = base.I32_rotl(k4+bt+((bw^bv)&bu^bv)+1735328473, fW) + bw
						*(*int32)(unsafe.Add(a, uint32(t))) = ea
						k5 = *(*int32)(unsafe.Add(a, uint32(fQ)))
						eb = base.I32_rotl(k5+bu+((ea^bw)&bv^bw)+-1926607734, d9) + ea
						*(*int32)(unsafe.Add(a, uint32(x))) = eb
						k6 = *(*int32)(unsafe.Add(a, uint32(fJ)))
						g2 = eb ^ ea
						ec = base.I32_rotl(k6+bv+(g2^bw)+-378558, d6) + eb
						*(*int32)(unsafe.Add(a, uint32(b))) = ec
						k7 = *(*int32)(unsafe.Add(a, uint32(fM)))
						fX = 11
						ed = base.I32_rotl(k7+bw+(ec^g2)+-2022574463, fX) + ec
						*(*int32)(unsafe.Add(a, uint32(s))) = ed
						k8 = *(*int32)(unsafe.Add(a, uint32(fP)))
						g3 = ed ^ ec
						c8 = base.I32_rotl(k8+ea+(g3^eb)+1839030562, d8) + ed
						*(*int32)(unsafe.Add(a, uint32(t))) = c8
						k9 = *(*int32)(unsafe.Add(a, uint32(fS)))
						fY = 23
						c9 = base.I32_rotl(k9+eb+(g3^c8)+-35309556, fY) + c8
						*(*int32)(unsafe.Add(a, uint32(x))) = c9
						la = *(*int32)(unsafe.Add(a, uint32(fD)))
						da = base.I32_rotl(la+ec+(c8^ed^c9)+-1530992060, d6) + c9
						*(*int32)(unsafe.Add(a, uint32(b))) = da
						lb = *(*int32)(unsafe.Add(a, uint32(fI)))
						db = base.I32_rotl(lb+ed+(c9^c8^da)+1272893353, fX) + da
						*(*int32)(unsafe.Add(a, uint32(s))) = db
						lc = *(*int32)(unsafe.Add(a, uint32(fL)))
						dc = base.I32_rotl(lc+c8+(da^c9^db)+-155497632, d8) + db
						*(*int32)(unsafe.Add(a, uint32(t))) = dc
						ld = *(*int32)(unsafe.Add(a, uint32(fO)))
						dd = base.I32_rotl(ld+c9+(db^da^dc)+-1094730640, fY) + dc
						*(*int32)(unsafe.Add(a, uint32(x))) = dd
						le = *(*int32)(unsafe.Add(a, uint32(fR)))
						de = base.I32_rotl(le+da+(dc^db^dd)+681279174, d6) + dd
						*(*int32)(unsafe.Add(a, uint32(b))) = de
						lf = *(*int32)(unsafe.Add(a, uint32(g)))
						df = base.I32_rotl(lf+db+(dd^dc^de)+-358537222, fX) + de
						*(*int32)(unsafe.Add(a, uint32(s))) = df
						lg = *(*int32)(unsafe.Add(a, uint32(fG)))
						dg = base.I32_rotl(lg+dc+(de^dd^df)+-722521979, d8) + df
						*(*int32)(unsafe.Add(a, uint32(t))) = dg
						lh = *(*int32)(unsafe.Add(a, uint32(fK)))
						dh = base.I32_rotl(lh+dd+(df^de^dg)+76029189, fY) + dg
						*(*int32)(unsafe.Add(a, uint32(x))) = dh
						li = *(*int32)(unsafe.Add(a, uint32(fN)))
						di = base.I32_rotl(li+de+(dg^df^dh)+-640364487, d6) + dh
						*(*int32)(unsafe.Add(a, uint32(b))) = di
						lj = *(*int32)(unsafe.Add(a, uint32(fQ)))
						dj = base.I32_rotl(lj+df+(dh^dg^di)+-421815835, fX) + di
						*(*int32)(unsafe.Add(a, uint32(s))) = dj
						lk = *(*int32)(unsafe.Add(a, uint32(fT)))
						dk = base.I32_rotl(lk+dg+(di^dh^dj)+530742520, d8) + dj
						*(*int32)(unsafe.Add(a, uint32(t))) = dk
						ll = *(*int32)(unsafe.Add(a, uint32(fE)))
						dl = base.I32_rotl(ll+dh+(dj^di^dk)+-995338651, fY) + dk
						*(*int32)(unsafe.Add(a, uint32(x))) = dl
						lm = *(*int32)(unsafe.Add(a, uint32(g)))
						fZ = 6
						dm = base.I32_rotl(lm+di+(dl|(dj^k)^dk)+-198630844, fZ) + dl
						*(*int32)(unsafe.Add(a, uint32(b))) = dm
						ln = *(*int32)(unsafe.Add(a, uint32(fL)))
						f0 = 10
						dn = base.I32_rotl(ln+dj+(dm|(dk^k)^dl)+1126891415, f0) + dm
						*(*int32)(unsafe.Add(a, uint32(s))) = dn
						lo = *(*int32)(unsafe.Add(a, uint32(fS)))
						f1 = 15
						do = base.I32_rotl(lo+dk+(dn|(dl^k)^dm)+-1416354905, f1) + dn
						*(*int32)(unsafe.Add(a, uint32(t))) = do
						lp = *(*int32)(unsafe.Add(a, uint32(fJ)))
						f2 = 21
						dp = base.I32_rotl(lp+dl+(do|(dm^k)^dn)+-57434055, f2) + do
						*(*int32)(unsafe.Add(a, uint32(x))) = dp
						lq = *(*int32)(unsafe.Add(a, uint32(fQ)))
						dq = base.I32_rotl(lq+dm+(dp|(dn^k)^do)+1700485571, fZ) + dp
						*(*int32)(unsafe.Add(a, uint32(b))) = dq
						lr = *(*int32)(unsafe.Add(a, uint32(fG)))
						dr = base.I32_rotl(lr+dn+(dq|(do^k)^dp)+-1894986606, f0) + dq
						*(*int32)(unsafe.Add(a, uint32(s))) = dr
						ls = *(*int32)(unsafe.Add(a, uint32(fO)))
						ds = base.I32_rotl(ls+do+(dr|(dp^k)^dq)+-1051523, f1) + dr
						*(*int32)(unsafe.Add(a, uint32(t))) = ds
						lt = *(*int32)(unsafe.Add(a, uint32(fD)))
						dt = base.I32_rotl(lt+dp+(ds|(dq^k)^dr)+-2054922799, f2) + ds
						*(*int32)(unsafe.Add(a, uint32(x))) = dt
						lu = *(*int32)(unsafe.Add(a, uint32(fM)))
						du = base.I32_rotl(lu+dq+(dt|(dr^k)^ds)+1873313359, fZ) + dt
						*(*int32)(unsafe.Add(a, uint32(b))) = du
						lv = *(*int32)(unsafe.Add(a, uint32(fT)))
						dv = base.I32_rotl(lv+dr+(du|(ds^k)^dt)+-30611744, f0) + du
						*(*int32)(unsafe.Add(a, uint32(s))) = dv
						lw = *(*int32)(unsafe.Add(a, uint32(fK)))
						dw = base.I32_rotl(lw+ds+(dv|(dt^k)^du)+-1560198380, f1) + dv
						*(*int32)(unsafe.Add(a, uint32(t))) = dw
						lx = *(*int32)(unsafe.Add(a, uint32(fR)))
						dx = base.I32_rotl(lx+dt+(dw|(du^k)^dv)+1309151649, f2) + dw
						*(*int32)(unsafe.Add(a, uint32(x))) = dx
						ly = *(*int32)(unsafe.Add(a, uint32(fI)))
						dy = base.I32_rotl(ly+du+(dx|(dv^k)^dw)+-145523070, fZ) + dx
						*(*int32)(unsafe.Add(a, uint32(b))) = dy
						lz = *(*int32)(unsafe.Add(a, uint32(fP)))
						ee = base.I32_rotl(lz+dv+(dy|(dw^k)^dx)+-1120210379, f0) + dy
						*(*int32)(unsafe.Add(a, uint32(s))) = ee
						lA = *(*int32)(unsafe.Add(a, uint32(fE)))
						f3 = base.I32_rotl(lA+dw+(ee|(dx^k)^dy)+718787259, f1) + ee
						*(*int32)(unsafe.Add(a, uint32(t))) = f3
						lB = *(*int32)(unsafe.Add(a, uint32(fN)))
						g4 = ee + d5
						*(*int32)(unsafe.Add(a, uint32(s))) = g4
						g5 = f3 + c4
						*(*int32)(unsafe.Add(a, uint32(t))) = g5
						g6 = dy + gb
						*(*int32)(unsafe.Add(a, uint32(b))) = g6
						g7 = f3 + B + base.I32_rotl(lB+dx+(f3|(dy^k)^ee)+-343485551, f2)
						*(*int32)(unsafe.Add(a, uint32(x))) = g7
						g8 = gZ + k
						if g8 != 0 {
							g = g + 64
							gZ = g8
							d5 = g4
							c4 = g5
							B = g7
							gb = g6
							continue
						}
						break
						break
					}
				}
				g9 = gX & -64
				ha = ga - g9
				if ha == 0 {
				} else {
					base.MemoryCopy(m, dU, gL+g9, ha)
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dU
				*(*int32)(unsafe.Add(a, uint32(l0))) = b
				f5 = f4 + gf
			} else {
				f6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				c = *(*int32)(unsafe.Add(a, uint32(l0)))
				if gi^gj != 0 {
				} else {
					l = c + 12
					hd = *(*int32)(unsafe.Add(a, uint32(l)))
					n = c + 8
					he = *(*int32)(unsafe.Add(a, uint32(n)))
					u = c + 4
					hf = *(*int32)(unsafe.Add(a, uint32(u)))
					hg = *(*int32)(unsafe.Add(a, uint32(c)))
					d = f6
					gl = 1
					dA = hd
					bz = he
					y = hf
					f7 = hg
					for {
						hh = *(*int32)(unsafe.Add(a, uint32(d)))
						eg = 7
						C = base.I32_rotl(f7+hh+((bz^dA)&y^dA)+-680876936, eg) + y
						*(*int32)(unsafe.Add(a, uint32(c))) = C
						dB = 4
						eh = d + dB
						hi = *(*int32)(unsafe.Add(a, uint32(eh)))
						dC = 12
						D = base.I32_rotl(dA+hi+((y^bz)&C^bz)+-389564586, dC) + C
						*(*int32)(unsafe.Add(a, uint32(l))) = D
						ei = d + 8
						hj = *(*int32)(unsafe.Add(a, uint32(ei)))
						ej = 17
						E = base.I32_rotl(bz+hj+((C^y)&D^y)+606105819, ej) + D
						*(*int32)(unsafe.Add(a, uint32(n))) = E
						ek = d + dC
						hk = *(*int32)(unsafe.Add(a, uint32(ek)))
						el = 22
						F = base.I32_rotl(y+hk+((D^C)&E^C)+-1044525330, el) + E
						*(*int32)(unsafe.Add(a, uint32(u))) = F
						dD = 16
						em = d + dD
						hl = *(*int32)(unsafe.Add(a, uint32(em)))
						G = base.I32_rotl(C+hl+((E^D)&F^D)+-176418897, eg) + F
						*(*int32)(unsafe.Add(a, uint32(c))) = G
						dE = 20
						en = d + dE
						hm = *(*int32)(unsafe.Add(a, uint32(en)))
						H = base.I32_rotl(D+hm+((F^E)&G^E)+1200080426, dC) + G
						*(*int32)(unsafe.Add(a, uint32(l))) = H
						eo = d + 24
						hn = *(*int32)(unsafe.Add(a, uint32(eo)))
						I = base.I32_rotl(hn+E+((G^F)&H^F)+-1473231341, ej) + H
						*(*int32)(unsafe.Add(a, uint32(n))) = I
						ep = d + 28
						ho = *(*int32)(unsafe.Add(a, uint32(ep)))
						J = base.I32_rotl(ho+F+((H^G)&I^G)+-45705983, el) + I
						*(*int32)(unsafe.Add(a, uint32(u))) = J
						eq = d + 32
						hp = *(*int32)(unsafe.Add(a, uint32(eq)))
						K = base.I32_rotl(hp+G+((I^H)&J^H)+1770035416, eg) + J
						*(*int32)(unsafe.Add(a, uint32(c))) = K
						er = d + 36
						hq = *(*int32)(unsafe.Add(a, uint32(er)))
						L = base.I32_rotl(hq+H+((J^I)&K^I)+-1958414417, dC) + K
						*(*int32)(unsafe.Add(a, uint32(l))) = L
						es = d + 40
						hr = *(*int32)(unsafe.Add(a, uint32(es)))
						N = base.I32_rotl(hr+I+((K^J)&L^J)+-42063, ej) + L
						*(*int32)(unsafe.Add(a, uint32(n))) = N
						et = d + 44
						hs = *(*int32)(unsafe.Add(a, uint32(et)))
						bA = base.I32_rotl(hs+J+((L^K)&N^K)+-1990404162, el) + N
						*(*int32)(unsafe.Add(a, uint32(u))) = bA
						eu = d + 48
						ht = *(*int32)(unsafe.Add(a, uint32(eu)))
						bB = base.I32_rotl(ht+K+((N^L)&bA^L)+1804603682, eg) + bA
						*(*int32)(unsafe.Add(a, uint32(c))) = bB
						ev = d + 52
						hu = *(*int32)(unsafe.Add(a, uint32(ev)))
						O = base.I32_rotl(hu+L+((bA^N)&bB^N)+-40341101, dC) + bB
						*(*int32)(unsafe.Add(a, uint32(l))) = O
						ew = d + 56
						hv = *(*int32)(unsafe.Add(a, uint32(ew)))
						h = -1
						gm = O ^ h
						P = base.I32_rotl(hv+N+(O&bB|bA&gm)+-1502002290, ej) + O
						*(*int32)(unsafe.Add(a, uint32(n))) = P
						ex = d + 60
						hw = *(*int32)(unsafe.Add(a, uint32(ex)))
						gn = P ^ h
						bC = base.I32_rotl(hw+bA+(P&O|bB&gn)+1236535329, el) + P
						*(*int32)(unsafe.Add(a, uint32(u))) = bC
						hx = *(*int32)(unsafe.Add(a, uint32(eh)))
						ey = 5
						Q = base.I32_rotl(hx+bB+(bC&O|P&gm)+-165796510, ey) + bC
						*(*int32)(unsafe.Add(a, uint32(c))) = Q
						hy = *(*int32)(unsafe.Add(a, uint32(eo)))
						ez = 9
						R = base.I32_rotl(hy+O+(Q&P|bC&gn)+-1069501632, ez) + Q
						*(*int32)(unsafe.Add(a, uint32(l))) = R
						hz = *(*int32)(unsafe.Add(a, uint32(et)))
						eA = 14
						S = base.I32_rotl(hz+P+((R^Q)&bC^Q)+643717713, eA) + R
						*(*int32)(unsafe.Add(a, uint32(n))) = S
						hA = *(*int32)(unsafe.Add(a, uint32(d)))
						T = base.I32_rotl(hA+bC+((S^R)&Q^R)+-373897302, dE) + S
						*(*int32)(unsafe.Add(a, uint32(u))) = T
						hB = *(*int32)(unsafe.Add(a, uint32(en)))
						U = base.I32_rotl(hB+Q+((T^S)&R^S)+-701558691, ey) + T
						*(*int32)(unsafe.Add(a, uint32(c))) = U
						hC = *(*int32)(unsafe.Add(a, uint32(es)))
						V = base.I32_rotl(hC+R+((U^T)&S^T)+38016083, ez) + U
						*(*int32)(unsafe.Add(a, uint32(l))) = V
						hD = *(*int32)(unsafe.Add(a, uint32(ex)))
						W = base.I32_rotl(hD+S+((V^U)&T^U)+-660478335, eA) + V
						*(*int32)(unsafe.Add(a, uint32(n))) = W
						hE = *(*int32)(unsafe.Add(a, uint32(em)))
						X = base.I32_rotl(hE+T+((W^V)&U^V)+-405537848, dE) + W
						*(*int32)(unsafe.Add(a, uint32(u))) = X
						hF = *(*int32)(unsafe.Add(a, uint32(er)))
						Y = base.I32_rotl(hF+U+((X^W)&V^W)+568446438, ey) + X
						*(*int32)(unsafe.Add(a, uint32(c))) = Y
						hG = *(*int32)(unsafe.Add(a, uint32(ew)))
						Z = base.I32_rotl(hG+V+((Y^X)&W^X)+-1019803690, ez) + Y
						*(*int32)(unsafe.Add(a, uint32(l))) = Z
						hH = *(*int32)(unsafe.Add(a, uint32(ek)))
						aa = base.I32_rotl(hH+W+((Z^Y)&X^Y)+-187363961, eA) + Z
						*(*int32)(unsafe.Add(a, uint32(n))) = aa
						hI = *(*int32)(unsafe.Add(a, uint32(eq)))
						ab = base.I32_rotl(hI+X+((aa^Z)&Y^Z)+1163531501, dE) + aa
						*(*int32)(unsafe.Add(a, uint32(u))) = ab
						hJ = *(*int32)(unsafe.Add(a, uint32(ev)))
						ac = base.I32_rotl(hJ+Y+((ab^aa)&Z^aa)+-1444681467, ey) + ab
						*(*int32)(unsafe.Add(a, uint32(c))) = ac
						hK = *(*int32)(unsafe.Add(a, uint32(ei)))
						ad = base.I32_rotl(hK+Z+((ac^ab)&aa^ab)+-51403784, ez) + ac
						*(*int32)(unsafe.Add(a, uint32(l))) = ad
						hL = *(*int32)(unsafe.Add(a, uint32(ep)))
						dF = base.I32_rotl(hL+aa+((ad^ac)&ab^ac)+1735328473, eA) + ad
						*(*int32)(unsafe.Add(a, uint32(n))) = dF
						hM = *(*int32)(unsafe.Add(a, uint32(eu)))
						dG = base.I32_rotl(hM+ab+((dF^ad)&ac^ad)+-1926607734, dE) + dF
						*(*int32)(unsafe.Add(a, uint32(u))) = dG
						hN = *(*int32)(unsafe.Add(a, uint32(en)))
						gp = dG ^ dF
						dH = base.I32_rotl(hN+ac+(gp^ad)+-378558, dB) + dG
						*(*int32)(unsafe.Add(a, uint32(c))) = dH
						hO = *(*int32)(unsafe.Add(a, uint32(eq)))
						eB = 11
						dI = base.I32_rotl(hO+ad+(dH^gp)+-2022574463, eB) + dH
						*(*int32)(unsafe.Add(a, uint32(l))) = dI
						hP = *(*int32)(unsafe.Add(a, uint32(et)))
						gq = dI ^ dH
						bD = base.I32_rotl(hP+dF+(gq^dG)+1839030562, dD) + dI
						*(*int32)(unsafe.Add(a, uint32(n))) = bD
						hQ = *(*int32)(unsafe.Add(a, uint32(ew)))
						eC = 23
						bE = base.I32_rotl(hQ+dG+(gq^bD)+-35309556, eC) + bD
						*(*int32)(unsafe.Add(a, uint32(u))) = bE
						hR = *(*int32)(unsafe.Add(a, uint32(eh)))
						bF = base.I32_rotl(hR+dH+(bD^dI^bE)+-1530992060, dB) + bE
						*(*int32)(unsafe.Add(a, uint32(c))) = bF
						hS = *(*int32)(unsafe.Add(a, uint32(em)))
						bG = base.I32_rotl(hS+dI+(bE^bD^bF)+1272893353, eB) + bF
						*(*int32)(unsafe.Add(a, uint32(l))) = bG
						hT = *(*int32)(unsafe.Add(a, uint32(ep)))
						bH = base.I32_rotl(hT+bD+(bF^bE^bG)+-155497632, dD) + bG
						*(*int32)(unsafe.Add(a, uint32(n))) = bH
						hU = *(*int32)(unsafe.Add(a, uint32(es)))
						bI = base.I32_rotl(hU+bE+(bG^bF^bH)+-1094730640, eC) + bH
						*(*int32)(unsafe.Add(a, uint32(u))) = bI
						hV = *(*int32)(unsafe.Add(a, uint32(ev)))
						bJ = base.I32_rotl(hV+bF+(bH^bG^bI)+681279174, dB) + bI
						*(*int32)(unsafe.Add(a, uint32(c))) = bJ
						hW = *(*int32)(unsafe.Add(a, uint32(d)))
						bK = base.I32_rotl(hW+bG+(bI^bH^bJ)+-358537222, eB) + bJ
						*(*int32)(unsafe.Add(a, uint32(l))) = bK
						hX = *(*int32)(unsafe.Add(a, uint32(ek)))
						bL = base.I32_rotl(hX+bH+(bJ^bI^bK)+-722521979, dD) + bK
						*(*int32)(unsafe.Add(a, uint32(n))) = bL
						hY = *(*int32)(unsafe.Add(a, uint32(eo)))
						bM = base.I32_rotl(hY+bI+(bK^bJ^bL)+76029189, eC) + bL
						*(*int32)(unsafe.Add(a, uint32(u))) = bM
						hZ = *(*int32)(unsafe.Add(a, uint32(er)))
						bN = base.I32_rotl(hZ+bJ+(bL^bK^bM)+-640364487, dB) + bM
						*(*int32)(unsafe.Add(a, uint32(c))) = bN
						h0 = *(*int32)(unsafe.Add(a, uint32(eu)))
						bO = base.I32_rotl(h0+bK+(bM^bL^bN)+-421815835, eB) + bN
						*(*int32)(unsafe.Add(a, uint32(l))) = bO
						h1 = *(*int32)(unsafe.Add(a, uint32(ex)))
						bP = base.I32_rotl(h1+bL+(bN^bM^bO)+530742520, dD) + bO
						*(*int32)(unsafe.Add(a, uint32(n))) = bP
						h2 = *(*int32)(unsafe.Add(a, uint32(ei)))
						bQ = base.I32_rotl(h2+bM+(bO^bN^bP)+-995338651, eC) + bP
						*(*int32)(unsafe.Add(a, uint32(u))) = bQ
						h3 = *(*int32)(unsafe.Add(a, uint32(d)))
						eD = 6
						bR = base.I32_rotl(h3+bN+(bQ|(bO^h)^bP)+-198630844, eD) + bQ
						*(*int32)(unsafe.Add(a, uint32(c))) = bR
						h4 = *(*int32)(unsafe.Add(a, uint32(ep)))
						eE = 10
						bS = base.I32_rotl(h4+bO+(bR|(bP^h)^bQ)+1126891415, eE) + bR
						*(*int32)(unsafe.Add(a, uint32(l))) = bS
						h5 = *(*int32)(unsafe.Add(a, uint32(ew)))
						eF = 15
						bT = base.I32_rotl(h5+bP+(bS|(bQ^h)^bR)+-1416354905, eF) + bS
						*(*int32)(unsafe.Add(a, uint32(n))) = bT
						h6 = *(*int32)(unsafe.Add(a, uint32(en)))
						eG = 21
						bU = base.I32_rotl(h6+bQ+(bT|(bR^h)^bS)+-57434055, eG) + bT
						*(*int32)(unsafe.Add(a, uint32(u))) = bU
						h7 = *(*int32)(unsafe.Add(a, uint32(eu)))
						bV = base.I32_rotl(h7+bR+(bU|(bS^h)^bT)+1700485571, eD) + bU
						*(*int32)(unsafe.Add(a, uint32(c))) = bV
						h8 = *(*int32)(unsafe.Add(a, uint32(ek)))
						bW = base.I32_rotl(h8+bS+(bV|(bT^h)^bU)+-1894986606, eE) + bV
						*(*int32)(unsafe.Add(a, uint32(l))) = bW
						h9 = *(*int32)(unsafe.Add(a, uint32(es)))
						bX = base.I32_rotl(h9+bT+(bW|(bU^h)^bV)+-1051523, eF) + bW
						*(*int32)(unsafe.Add(a, uint32(n))) = bX
						ia = *(*int32)(unsafe.Add(a, uint32(eh)))
						bY = base.I32_rotl(ia+bU+(bX|(bV^h)^bW)+-2054922799, eG) + bX
						*(*int32)(unsafe.Add(a, uint32(u))) = bY
						ib = *(*int32)(unsafe.Add(a, uint32(eq)))
						bZ = base.I32_rotl(ib+bV+(bY|(bW^h)^bX)+1873313359, eD) + bY
						*(*int32)(unsafe.Add(a, uint32(c))) = bZ
						ic = *(*int32)(unsafe.Add(a, uint32(ex)))
						b0 = base.I32_rotl(ic+bW+(bZ|(bX^h)^bY)+-30611744, eE) + bZ
						*(*int32)(unsafe.Add(a, uint32(l))) = b0
						id = *(*int32)(unsafe.Add(a, uint32(eo)))
						b1 = base.I32_rotl(id+bX+(b0|(bY^h)^bZ)+-1560198380, eF) + b0
						*(*int32)(unsafe.Add(a, uint32(n))) = b1
						ie = *(*int32)(unsafe.Add(a, uint32(ev)))
						b2 = base.I32_rotl(ie+bY+(b1|(bZ^h)^b0)+1309151649, eG) + b1
						*(*int32)(unsafe.Add(a, uint32(u))) = b2
						ig = *(*int32)(unsafe.Add(a, uint32(em)))
						b3 = base.I32_rotl(ig+bZ+(b2|(b0^h)^b1)+-145523070, eD) + b2
						*(*int32)(unsafe.Add(a, uint32(c))) = b3
						ih = *(*int32)(unsafe.Add(a, uint32(et)))
						dJ = base.I32_rotl(ih+b0+(b3|(b1^h)^b2)+-1120210379, eE) + b3
						*(*int32)(unsafe.Add(a, uint32(l))) = dJ
						ii = *(*int32)(unsafe.Add(a, uint32(ei)))
						eH = base.I32_rotl(ii+b1+(dJ|(b2^h)^b3)+718787259, eF) + dJ
						*(*int32)(unsafe.Add(a, uint32(n))) = eH
						ij = *(*int32)(unsafe.Add(a, uint32(er)))
						gr = dJ + dA
						*(*int32)(unsafe.Add(a, uint32(l))) = gr
						gs = eH + bz
						*(*int32)(unsafe.Add(a, uint32(n))) = gs
						gt = b3 + f7
						*(*int32)(unsafe.Add(a, uint32(c))) = gt
						gu = eH + y + base.I32_rotl(ij+b2+(eH|(b3^h)^dJ)+-343485551, eG)
						*(*int32)(unsafe.Add(a, uint32(u))) = gu
						gv = gl + h
						if gv != 0 {
							d = d + 64
							gl = gv
							dA = gr
							bz = gs
							y = gu
							f7 = gt
							continue
						}
						break
						break
					}
				}
				ge = ef & 63
				if ge == 0 {
					gw = 64
				} else {
					gw = base.I32_wrap_i64(ge)
				}
				gx = l2 - gw
				gy = int32(uint32(gx) >> 6)
				if gy == 0 {
				} else {
					o = c + 12
					ik = *(*int32)(unsafe.Add(a, uint32(o)))
					p = c + 8
					il = *(*int32)(unsafe.Add(a, uint32(p)))
					v = c + 4
					im = *(*int32)(unsafe.Add(a, uint32(v)))
					in = *(*int32)(unsafe.Add(a, uint32(c)))
					e = l1
					gz = gy
					dK = ik
					b4 = il
					z = im
					f8 = in
					for {
						io = *(*int32)(unsafe.Add(a, uint32(e)))
						eI = 7
						ae = base.I32_rotl(f8+io+((b4^dK)&z^dK)+-680876936, eI) + z
						*(*int32)(unsafe.Add(a, uint32(c))) = ae
						dL = 4
						eJ = e + dL
						ip = *(*int32)(unsafe.Add(a, uint32(eJ)))
						dM = 12
						af = base.I32_rotl(dK+ip+((z^b4)&ae^b4)+-389564586, dM) + ae
						*(*int32)(unsafe.Add(a, uint32(o))) = af
						eK = e + 8
						iq = *(*int32)(unsafe.Add(a, uint32(eK)))
						eL = 17
						ag = base.I32_rotl(b4+iq+((ae^z)&af^z)+606105819, eL) + af
						*(*int32)(unsafe.Add(a, uint32(p))) = ag
						eM = e + dM
						ir = *(*int32)(unsafe.Add(a, uint32(eM)))
						eN = 22
						ah = base.I32_rotl(z+ir+((af^ae)&ag^ae)+-1044525330, eN) + ag
						*(*int32)(unsafe.Add(a, uint32(v))) = ah
						dN = 16
						eO = e + dN
						is = *(*int32)(unsafe.Add(a, uint32(eO)))
						ai = base.I32_rotl(ae+is+((ag^af)&ah^af)+-176418897, eI) + ah
						*(*int32)(unsafe.Add(a, uint32(c))) = ai
						dO = 20
						eP = e + dO
						it = *(*int32)(unsafe.Add(a, uint32(eP)))
						aj = base.I32_rotl(af+it+((ah^ag)&ai^ag)+1200080426, dM) + ai
						*(*int32)(unsafe.Add(a, uint32(o))) = aj
						eQ = e + 24
						iu = *(*int32)(unsafe.Add(a, uint32(eQ)))
						ak = base.I32_rotl(iu+ag+((ai^ah)&aj^ah)+-1473231341, eL) + aj
						*(*int32)(unsafe.Add(a, uint32(p))) = ak
						eR = e + 28
						iv = *(*int32)(unsafe.Add(a, uint32(eR)))
						al = base.I32_rotl(iv+ah+((aj^ai)&ak^ai)+-45705983, eN) + ak
						*(*int32)(unsafe.Add(a, uint32(v))) = al
						eS = e + 32
						iw = *(*int32)(unsafe.Add(a, uint32(eS)))
						am = base.I32_rotl(iw+ai+((ak^aj)&al^aj)+1770035416, eI) + al
						*(*int32)(unsafe.Add(a, uint32(c))) = am
						eT = e + 36
						ix = *(*int32)(unsafe.Add(a, uint32(eT)))
						an = base.I32_rotl(ix+aj+((al^ak)&am^ak)+-1958414417, dM) + am
						*(*int32)(unsafe.Add(a, uint32(o))) = an
						eU = e + 40
						iy = *(*int32)(unsafe.Add(a, uint32(eU)))
						ao = base.I32_rotl(iy+ak+((am^al)&an^al)+-42063, eL) + an
						*(*int32)(unsafe.Add(a, uint32(p))) = ao
						eV = e + 44
						iz = *(*int32)(unsafe.Add(a, uint32(eV)))
						b5 = base.I32_rotl(iz+al+((an^am)&ao^am)+-1990404162, eN) + ao
						*(*int32)(unsafe.Add(a, uint32(v))) = b5
						eW = e + 48
						iA = *(*int32)(unsafe.Add(a, uint32(eW)))
						b6 = base.I32_rotl(iA+am+((ao^an)&b5^an)+1804603682, eI) + b5
						*(*int32)(unsafe.Add(a, uint32(c))) = b6
						eX = e + 52
						iB = *(*int32)(unsafe.Add(a, uint32(eX)))
						ap = base.I32_rotl(iB+an+((b5^ao)&b6^ao)+-40341101, dM) + b6
						*(*int32)(unsafe.Add(a, uint32(o))) = ap
						eY = e + 56
						iC = *(*int32)(unsafe.Add(a, uint32(eY)))
						i = -1
						gA = ap ^ i
						aq = base.I32_rotl(iC+ao+(ap&b6|b5&gA)+-1502002290, eL) + ap
						*(*int32)(unsafe.Add(a, uint32(p))) = aq
						eZ = e + 60
						iD = *(*int32)(unsafe.Add(a, uint32(eZ)))
						gB = aq ^ i
						b7 = base.I32_rotl(iD+b5+(aq&ap|b6&gB)+1236535329, eN) + aq
						*(*int32)(unsafe.Add(a, uint32(v))) = b7
						iE = *(*int32)(unsafe.Add(a, uint32(eJ)))
						e0 = 5
						ar = base.I32_rotl(iE+b6+(b7&ap|aq&gA)+-165796510, e0) + b7
						*(*int32)(unsafe.Add(a, uint32(c))) = ar
						iF = *(*int32)(unsafe.Add(a, uint32(eQ)))
						e1 = 9
						as = base.I32_rotl(iF+ap+(ar&aq|b7&gB)+-1069501632, e1) + ar
						*(*int32)(unsafe.Add(a, uint32(o))) = as
						iG = *(*int32)(unsafe.Add(a, uint32(eV)))
						e2 = 14
						at = base.I32_rotl(iG+aq+((as^ar)&b7^ar)+643717713, e2) + as
						*(*int32)(unsafe.Add(a, uint32(p))) = at
						iH = *(*int32)(unsafe.Add(a, uint32(e)))
						au = base.I32_rotl(iH+b7+((at^as)&ar^as)+-373897302, dO) + at
						*(*int32)(unsafe.Add(a, uint32(v))) = au
						iI = *(*int32)(unsafe.Add(a, uint32(eP)))
						av = base.I32_rotl(iI+ar+((au^at)&as^at)+-701558691, e0) + au
						*(*int32)(unsafe.Add(a, uint32(c))) = av
						iJ = *(*int32)(unsafe.Add(a, uint32(eU)))
						aw = base.I32_rotl(iJ+as+((av^au)&at^au)+38016083, e1) + av
						*(*int32)(unsafe.Add(a, uint32(o))) = aw
						iK = *(*int32)(unsafe.Add(a, uint32(eZ)))
						ax = base.I32_rotl(iK+at+((aw^av)&au^av)+-660478335, e2) + aw
						*(*int32)(unsafe.Add(a, uint32(p))) = ax
						iL = *(*int32)(unsafe.Add(a, uint32(eO)))
						ay = base.I32_rotl(iL+au+((ax^aw)&av^aw)+-405537848, dO) + ax
						*(*int32)(unsafe.Add(a, uint32(v))) = ay
						iM = *(*int32)(unsafe.Add(a, uint32(eT)))
						az = base.I32_rotl(iM+av+((ay^ax)&aw^ax)+568446438, e0) + ay
						*(*int32)(unsafe.Add(a, uint32(c))) = az
						iN = *(*int32)(unsafe.Add(a, uint32(eY)))
						aA = base.I32_rotl(iN+aw+((az^ay)&ax^ay)+-1019803690, e1) + az
						*(*int32)(unsafe.Add(a, uint32(o))) = aA
						iO = *(*int32)(unsafe.Add(a, uint32(eM)))
						aB = base.I32_rotl(iO+ax+((aA^az)&ay^az)+-187363961, e2) + aA
						*(*int32)(unsafe.Add(a, uint32(p))) = aB
						iP = *(*int32)(unsafe.Add(a, uint32(eS)))
						aC = base.I32_rotl(iP+ay+((aB^aA)&az^aA)+1163531501, dO) + aB
						*(*int32)(unsafe.Add(a, uint32(v))) = aC
						iQ = *(*int32)(unsafe.Add(a, uint32(eX)))
						aD = base.I32_rotl(iQ+az+((aC^aB)&aA^aB)+-1444681467, e0) + aC
						*(*int32)(unsafe.Add(a, uint32(c))) = aD
						iR = *(*int32)(unsafe.Add(a, uint32(eK)))
						aE = base.I32_rotl(iR+aA+((aD^aC)&aB^aC)+-51403784, e1) + aD
						*(*int32)(unsafe.Add(a, uint32(o))) = aE
						iS = *(*int32)(unsafe.Add(a, uint32(eR)))
						dP = base.I32_rotl(iS+aB+((aE^aD)&aC^aD)+1735328473, e2) + aE
						*(*int32)(unsafe.Add(a, uint32(p))) = dP
						iT = *(*int32)(unsafe.Add(a, uint32(eW)))
						dQ = base.I32_rotl(iT+aC+((dP^aE)&aD^aE)+-1926607734, dO) + dP
						*(*int32)(unsafe.Add(a, uint32(v))) = dQ
						iU = *(*int32)(unsafe.Add(a, uint32(eP)))
						gC = dQ ^ dP
						dR = base.I32_rotl(iU+aD+(gC^aE)+-378558, dL) + dQ
						*(*int32)(unsafe.Add(a, uint32(c))) = dR
						iV = *(*int32)(unsafe.Add(a, uint32(eS)))
						e3 = 11
						dS = base.I32_rotl(iV+aE+(dR^gC)+-2022574463, e3) + dR
						*(*int32)(unsafe.Add(a, uint32(o))) = dS
						iW = *(*int32)(unsafe.Add(a, uint32(eV)))
						gD = dS ^ dR
						b8 = base.I32_rotl(iW+dP+(gD^dQ)+1839030562, dN) + dS
						*(*int32)(unsafe.Add(a, uint32(p))) = b8
						iX = *(*int32)(unsafe.Add(a, uint32(eY)))
						e4 = 23
						b9 = base.I32_rotl(iX+dQ+(gD^b8)+-35309556, e4) + b8
						*(*int32)(unsafe.Add(a, uint32(v))) = b9
						iY = *(*int32)(unsafe.Add(a, uint32(eJ)))
						ca = base.I32_rotl(iY+dR+(b8^dS^b9)+-1530992060, dL) + b9
						*(*int32)(unsafe.Add(a, uint32(c))) = ca
						iZ = *(*int32)(unsafe.Add(a, uint32(eO)))
						cb = base.I32_rotl(iZ+dS+(b9^b8^ca)+1272893353, e3) + ca
						*(*int32)(unsafe.Add(a, uint32(o))) = cb
						i0 = *(*int32)(unsafe.Add(a, uint32(eR)))
						cc = base.I32_rotl(i0+b8+(ca^b9^cb)+-155497632, dN) + cb
						*(*int32)(unsafe.Add(a, uint32(p))) = cc
						i1 = *(*int32)(unsafe.Add(a, uint32(eU)))
						cd = base.I32_rotl(i1+b9+(cb^ca^cc)+-1094730640, e4) + cc
						*(*int32)(unsafe.Add(a, uint32(v))) = cd
						i2 = *(*int32)(unsafe.Add(a, uint32(eX)))
						ce = base.I32_rotl(i2+ca+(cc^cb^cd)+681279174, dL) + cd
						*(*int32)(unsafe.Add(a, uint32(c))) = ce
						i3 = *(*int32)(unsafe.Add(a, uint32(e)))
						cf = base.I32_rotl(i3+cb+(cd^cc^ce)+-358537222, e3) + ce
						*(*int32)(unsafe.Add(a, uint32(o))) = cf
						i4 = *(*int32)(unsafe.Add(a, uint32(eM)))
						cg = base.I32_rotl(i4+cc+(ce^cd^cf)+-722521979, dN) + cf
						*(*int32)(unsafe.Add(a, uint32(p))) = cg
						i5 = *(*int32)(unsafe.Add(a, uint32(eQ)))
						ch = base.I32_rotl(i5+cd+(cf^ce^cg)+76029189, e4) + cg
						*(*int32)(unsafe.Add(a, uint32(v))) = ch
						i6 = *(*int32)(unsafe.Add(a, uint32(eT)))
						ci = base.I32_rotl(i6+ce+(cg^cf^ch)+-640364487, dL) + ch
						*(*int32)(unsafe.Add(a, uint32(c))) = ci
						i7 = *(*int32)(unsafe.Add(a, uint32(eW)))
						cj = base.I32_rotl(i7+cf+(ch^cg^ci)+-421815835, e3) + ci
						*(*int32)(unsafe.Add(a, uint32(o))) = cj
						i8 = *(*int32)(unsafe.Add(a, uint32(eZ)))
						ck = base.I32_rotl(i8+cg+(ci^ch^cj)+530742520, dN) + cj
						*(*int32)(unsafe.Add(a, uint32(p))) = ck
						i9 = *(*int32)(unsafe.Add(a, uint32(eK)))
						cl = base.I32_rotl(i9+ch+(cj^ci^ck)+-995338651, e4) + ck
						*(*int32)(unsafe.Add(a, uint32(v))) = cl
						ja = *(*int32)(unsafe.Add(a, uint32(e)))
						e5 = 6
						cm = base.I32_rotl(ja+ci+(cl|(cj^i)^ck)+-198630844, e5) + cl
						*(*int32)(unsafe.Add(a, uint32(c))) = cm
						jb = *(*int32)(unsafe.Add(a, uint32(eR)))
						e6 = 10
						cn = base.I32_rotl(jb+cj+(cm|(ck^i)^cl)+1126891415, e6) + cm
						*(*int32)(unsafe.Add(a, uint32(o))) = cn
						jc = *(*int32)(unsafe.Add(a, uint32(eY)))
						e7 = 15
						co = base.I32_rotl(jc+ck+(cn|(cl^i)^cm)+-1416354905, e7) + cn
						*(*int32)(unsafe.Add(a, uint32(p))) = co
						jd = *(*int32)(unsafe.Add(a, uint32(eP)))
						e8 = 21
						cp = base.I32_rotl(jd+cl+(co|(cm^i)^cn)+-57434055, e8) + co
						*(*int32)(unsafe.Add(a, uint32(v))) = cp
						je = *(*int32)(unsafe.Add(a, uint32(eW)))
						cq = base.I32_rotl(je+cm+(cp|(cn^i)^co)+1700485571, e5) + cp
						*(*int32)(unsafe.Add(a, uint32(c))) = cq
						jf = *(*int32)(unsafe.Add(a, uint32(eM)))
						cr = base.I32_rotl(jf+cn+(cq|(co^i)^cp)+-1894986606, e6) + cq
						*(*int32)(unsafe.Add(a, uint32(o))) = cr
						jg = *(*int32)(unsafe.Add(a, uint32(eU)))
						cs = base.I32_rotl(jg+co+(cr|(cp^i)^cq)+-1051523, e7) + cr
						*(*int32)(unsafe.Add(a, uint32(p))) = cs
						jh = *(*int32)(unsafe.Add(a, uint32(eJ)))
						ct = base.I32_rotl(jh+cp+(cs|(cq^i)^cr)+-2054922799, e8) + cs
						*(*int32)(unsafe.Add(a, uint32(v))) = ct
						ji = *(*int32)(unsafe.Add(a, uint32(eS)))
						cu = base.I32_rotl(ji+cq+(ct|(cr^i)^cs)+1873313359, e5) + ct
						*(*int32)(unsafe.Add(a, uint32(c))) = cu
						jj = *(*int32)(unsafe.Add(a, uint32(eZ)))
						cv = base.I32_rotl(jj+cr+(cu|(cs^i)^ct)+-30611744, e6) + cu
						*(*int32)(unsafe.Add(a, uint32(o))) = cv
						jk = *(*int32)(unsafe.Add(a, uint32(eQ)))
						cw = base.I32_rotl(jk+cs+(cv|(ct^i)^cu)+-1560198380, e7) + cv
						*(*int32)(unsafe.Add(a, uint32(p))) = cw
						jl = *(*int32)(unsafe.Add(a, uint32(eX)))
						cx = base.I32_rotl(jl+ct+(cw|(cu^i)^cv)+1309151649, e8) + cw
						*(*int32)(unsafe.Add(a, uint32(v))) = cx
						jm = *(*int32)(unsafe.Add(a, uint32(eO)))
						cy = base.I32_rotl(jm+cu+(cx|(cv^i)^cw)+-145523070, e5) + cx
						*(*int32)(unsafe.Add(a, uint32(c))) = cy
						jn = *(*int32)(unsafe.Add(a, uint32(eV)))
						dT = base.I32_rotl(jn+cv+(cy|(cw^i)^cx)+-1120210379, e6) + cy
						*(*int32)(unsafe.Add(a, uint32(o))) = dT
						jo = *(*int32)(unsafe.Add(a, uint32(eK)))
						e9 = base.I32_rotl(jo+cw+(dT|(cx^i)^cy)+718787259, e7) + dT
						*(*int32)(unsafe.Add(a, uint32(p))) = e9
						jp = *(*int32)(unsafe.Add(a, uint32(eT)))
						gE = dT + dK
						*(*int32)(unsafe.Add(a, uint32(o))) = gE
						gF = e9 + b4
						*(*int32)(unsafe.Add(a, uint32(p))) = gF
						gG = cy + f8
						*(*int32)(unsafe.Add(a, uint32(c))) = gG
						gH = e9 + z + base.I32_rotl(jp+cx+(e9|(cy^i)^dT)+-343485551, e8)
						*(*int32)(unsafe.Add(a, uint32(v))) = gH
						gI = gz + i
						if gI != 0 {
							e = e + 64
							gz = gI
							dK = gE
							b4 = gF
							z = gH
							f8 = gG
							continue
						}
						break
						break
					}
				}
				gJ = gx & -64
				gK = l2 - gJ
				if gK == 0 {
				} else {
					base.MemoryCopy(m, f6, l1+gJ, gK)
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f6
				*(*int32)(unsafe.Add(a, uint32(l0))) = c
				f5 = bx + ef
			}
		} else {
			gk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			hc = *(*int32)(unsafe.Add(a, uint32(l0)))
			if l2 == 0 {
			} else {
				base.MemoryCopy(m, gk+dz, l1, l2)
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gk
			*(*int32)(unsafe.Add(a, uint32(l0))) = hc
			f5 = bx + ef
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f5
		hb = 0
	}
	return hb
}
func Fn8755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, C, bi, bj, bk, L, bl, bm, N int64
	var bn, bo, bp, w, r, bq, c7, O, c, c8, x, br, c9, bs, da, bt int32
	var db, bu, dc, dd, P, Q, R, S, T, U, bv, bw, V, d, W, X int32
	var bx, de, df, dg, dh, by, bz, bA, e, Y, bB, Z, D, aa, f, ab int32
	var ac, ad, E, ae, s, af, di, ag, bC, bD, bE, ah, ai, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, dj, y, bR, dk, bS, dl, bT int32
	var dm, bU, dn, do, aj, ak, al, am, an, ao, bV, bW, ap, g, aq, ar int32
	var bX, dp, dq, dr, ds, bY, bZ, b0, h, as, b1, at, F, au, i, av int32
	var aw, ax, G, ay, t, az, dt, aA, b2, b3, b4, aB, aC, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, z, b, cg, du, A, ch, dv, ci int32
	var dw, cj, dx, ck, dy, dz, aD, aE, aF, aG, aH, aI, cl, cm, aJ, j int32
	var aK, aL, cn, dA, dB, dC, dD, co, cp, cq, k, aM, cr, aN, H, aO int32
	var l, aP, aQ, aR, I, aS, u, aT, dE, aU, cs, ct, cu, aV, aW, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, aX, cE, cF, cG, dF, B, cH, dG int32
	var cI, dH, cJ, dI, cK, dJ, dK, aY, aZ, a0, a1, a2, a3, cL, cM, a4 int32
	var n, a5, a6, cN, dL, dM, dN, dO, cO, cP, cQ, o, a7, cR, a8, J int32
	var a9, p, ba, bb, bc, K, bd, v, be, dP, bf, cS, cT, cU, bg, bh int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	C = base.I64_extend_i32_u(l2)
	if uint64(2305843009213693951-q) < uint64(C) {
		c6 = 3
		goto f
	}
	bn = 64
	bi = q & 63
	bj = 0
	bo = base.B2i32(bi == bj)
	bp = base.B2i32(q != bj) & bo
	if bp != 0 {
		goto g
	}
	w = base.I32_wrap_i64(bi)
h:
	r = bn - w
	if uint32(r) < uint32(l2) {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 == 0 {
		goto j
	}
	base.MemoryCopy(m, bq+w, l1, l2)
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(l0))) = c7
	N = q + C
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	c6 = 0
f:
	return c6
i:
	if w != 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bo^bp != 0 {
		goto l
	}
	c8 = m.G0
	x = c8 - 320
	m.G0 = x
	br = c + 16
	c9 = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = c + 12
	da = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = c + 8
	db = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = c + 4
	dc = *(*int32)(unsafe.Add(a, uint32(bu)))
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	P = O
	Q = c9
	R = da
	S = db
	T = dc
	U = dd
	bv = 0
m:
	bw = 0
	base.MemoryFill(m, x, bw, int32(320))
	V = P
	d = x + -64
	W = bw
n:
	if 15 < uint32(W) {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(V)))
	bx = 8
	by = int32(uint32((X^base.I32_rotr(X, int32(16)))&-16711936)>>(uint(bx)%32)) ^ base.I32_rotr(X, bx)
p:
	*(*int32)(unsafe.Add(a, uint32(d+64))) = by
	bz = 4
	bA = W + 1
	if bA != 80 {
		V = V + bz
		d = d + bz
		W = bA
		goto n
	}
	Y = R
	Z = Q
	aa = -40
	ab = S
	ad = x
	ae = U
	af = T
	e = Y
	bB = Z
	D = aa
	f = ab
	ac = ad
	E = ae
	s = af
q:
	di = *(*int32)(unsafe.Add(a, uint32(ac)))
	ag = D + 40
	if uint32(ag) < 20 {
		goto r
	}
	if 19 < uint32(D) {
		goto s
	}
	bD = (f^s)&e ^ f&s
t:
	if uint32(ag) < 60 {
		goto u
	}
	bE = -899497514
v:
	ah = bE
	ai = bD
b:
	bF = base.I32_rotl(s, int32(30))
	bG = bB + base.I32_rotl(E, int32(5)) + di + ai + ah
	bH = D + 1
	if bH != 40 {
		Y = f
		Z = e
		aa = bH
		ab = bF
		ad = ac + 4
		ae = bG
		af = E
		e = Y
		bB = Z
		D = aa
		f = ab
		ac = ad
		E = ae
		s = af
		goto q
	}
	bI = e + Q
	*(*int32)(unsafe.Add(a, uint32(br))) = bI
	bJ = f + R
	*(*int32)(unsafe.Add(a, uint32(bs))) = bJ
	bK = bF + S
	*(*int32)(unsafe.Add(a, uint32(bt))) = bK
	bL = E + T
	*(*int32)(unsafe.Add(a, uint32(bu))) = bL
	bM = bG + U
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	bN = bv + 1
	if bN != 1 {
		P = P + 64
		Q = bI
		R = bJ
		S = bK
		T = bL
		U = bM
		bv = bN
		goto m
	}
	m.G0 = x + 320
l:
	bk = C & 63
	if bk == 0 {
		goto w
	}
	bO = base.I32_wrap_i64(bk)
x:
	bP = l2 - bO
	bQ = int32(uint32(bP) >> 6)
	dj = m.G0
	y = dj - 320
	m.G0 = y
	if bQ == 0 {
		goto y
	}
	bR = c + 16
	dk = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = c + 12
	dl = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = c + 8
	dm = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = c + 4
	dn = *(*int32)(unsafe.Add(a, uint32(bU)))
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = l1
	ak = dk
	al = dl
	am = dm
	an = dn
	ao = do
	bV = 0
z:
	bW = 0
	base.MemoryFill(m, y, bW, int32(320))
	ap = aj
	g = y + -64
	aq = bW
A:
	if 15 < uint32(aq) {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, uint32(ap)))
	bX = 8
	bY = int32(uint32((ar^base.I32_rotr(ar, int32(16)))&-16711936)>>(uint(bX)%32)) ^ base.I32_rotr(ar, bX)
C:
	*(*int32)(unsafe.Add(a, uint32(g+64))) = bY
	bZ = 4
	b0 = aq + 1
	if b0 != 80 {
		ap = ap + bZ
		g = g + bZ
		aq = b0
		goto A
	}
	as = al
	at = ak
	au = -40
	av = am
	ax = y
	ay = ao
	az = an
	h = as
	b1 = at
	F = au
	i = av
	aw = ax
	G = ay
	t = az
D:
	dt = *(*int32)(unsafe.Add(a, uint32(aw)))
	aA = F + 40
	if uint32(aA) < 20 {
		goto E
	}
	if 19 < uint32(F) {
		goto F
	}
	b3 = (i^t)&h ^ i&t
G:
	if uint32(aA) < 60 {
		goto H
	}
	b4 = -899497514
I:
	aB = b4
	aC = b3
c:
	b5 = base.I32_rotl(t, int32(30))
	b6 = b1 + base.I32_rotl(G, int32(5)) + dt + aC + aB
	b7 = F + 1
	if b7 != 40 {
		as = i
		at = h
		au = b7
		av = b5
		ax = aw + 4
		ay = b6
		az = G
		h = as
		b1 = at
		F = au
		i = av
		aw = ax
		G = ay
		t = az
		goto D
	}
	b8 = h + ak
	*(*int32)(unsafe.Add(a, uint32(bR))) = b8
	b9 = i + al
	*(*int32)(unsafe.Add(a, uint32(bS))) = b9
	ca = b5 + am
	*(*int32)(unsafe.Add(a, uint32(bT))) = ca
	cb = G + an
	*(*int32)(unsafe.Add(a, uint32(bU))) = cb
	cc = b6 + ao
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	cd = bV + 1
	if cd != bQ {
		aj = aj + 64
		ak = b8
		al = b9
		am = ca
		an = cb
		ao = cc
		bV = cd
		goto z
	}
y:
	m.G0 = y + 320
	ce = bP & -64
	cf = l2 - ce
	if cf == 0 {
		goto J
	}
	base.MemoryCopy(m, O, l1+ce, cf)
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	N = q + C
	goto a
g:
	w = bn
	goto h
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto K
	}
	base.MemoryCopy(m, z+w, l1, r)
K:
	L = q + base.I64_extend_i32_u(r)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	cg = l1 + r
	if L == 0 {
		goto L
	}
	du = m.G0
	A = du - 320
	m.G0 = A
	ch = b + 16
	dv = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = b + 12
	dw = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = b + 8
	dx = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = b + 4
	dy = *(*int32)(unsafe.Add(a, uint32(ck)))
	dz = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = z
	aE = dv
	aF = dw
	aG = dx
	aH = dy
	aI = dz
	cl = 0
M:
	cm = 0
	base.MemoryFill(m, A, cm, int32(320))
	aJ = aD
	j = A + -64
	aK = cm
N:
	if 15 < uint32(aK) {
		goto O
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cn = 8
	co = int32(uint32((aL^base.I32_rotr(aL, int32(16)))&-16711936)>>(uint(cn)%32)) ^ base.I32_rotr(aL, cn)
P:
	*(*int32)(unsafe.Add(a, uint32(j+64))) = co
	cp = 4
	cq = aK + 1
	if cq != 80 {
		aJ = aJ + cp
		j = j + cp
		aK = cq
		goto N
	}
	aM = aF
	aN = aE
	aO = -40
	aP = aG
	aR = A
	aS = aI
	aT = aH
	k = aM
	cr = aN
	H = aO
	l = aP
	aQ = aR
	I = aS
	u = aT
Q:
	dE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aU = H + 40
	if uint32(aU) < 20 {
		goto R
	}
	if 19 < uint32(H) {
		goto S
	}
	ct = (l^u)&k ^ l&u
T:
	if uint32(aU) < 60 {
		goto U
	}
	cu = -899497514
V:
	aV = cu
	aW = ct
d:
	cv = base.I32_rotl(u, int32(30))
	cw = cr + base.I32_rotl(I, int32(5)) + dE + aW + aV
	cx = H + 1
	if cx != 40 {
		aM = l
		aN = k
		aO = cx
		aP = cv
		aR = aQ + 4
		aS = cw
		aT = I
		k = aM
		cr = aN
		H = aO
		l = aP
		aQ = aR
		I = aS
		u = aT
		goto Q
	}
	cy = k + aE
	*(*int32)(unsafe.Add(a, uint32(ch))) = cy
	cz = l + aF
	*(*int32)(unsafe.Add(a, uint32(ci))) = cz
	cA = cv + aG
	*(*int32)(unsafe.Add(a, uint32(cj))) = cA
	cB = I + aH
	*(*int32)(unsafe.Add(a, uint32(ck))) = cB
	cC = cw + aI
	*(*int32)(unsafe.Add(a, uint32(b))) = cC
	cD = cl + 1
	if cD != 1 {
		aD = aD + 64
		aE = cy
		aF = cz
		aG = cA
		aH = cB
		aI = cC
		cl = cD
		goto M
	}
	m.G0 = A + 320
L:
	aX = l2 - r
	bl = base.I64_extend_i32_u(aX)
	bm = bl & 63
	if bm == 0 {
		goto W
	}
	cE = base.I32_wrap_i64(bm)
X:
	cF = aX - cE
	cG = int32(uint32(cF) >> 6)
	dF = m.G0
	B = dF - 320
	m.G0 = B
	if cG == 0 {
		goto Y
	}
	cH = b + 16
	dG = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = b + 12
	dH = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = b + 8
	dI = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = b + 4
	dJ = *(*int32)(unsafe.Add(a, uint32(cK)))
	dK = *(*int32)(unsafe.Add(a, uint32(b)))
	aY = cg
	aZ = dG
	a0 = dH
	a1 = dI
	a2 = dJ
	a3 = dK
	cL = 0
Z:
	cM = 0
	base.MemoryFill(m, B, cM, int32(320))
	a4 = aY
	n = B + -64
	a5 = cM
aa:
	if 15 < uint32(a5) {
		goto ab
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	cN = 8
	cO = int32(uint32((a6^base.I32_rotr(a6, int32(16)))&-16711936)>>(uint(cN)%32)) ^ base.I32_rotr(a6, cN)
ac:
	*(*int32)(unsafe.Add(a, uint32(n+64))) = cO
	cP = 4
	cQ = a5 + 1
	if cQ != 80 {
		a4 = a4 + cP
		n = n + cP
		a5 = cQ
		goto aa
	}
	a7 = a0
	a8 = aZ
	a9 = -40
	ba = a1
	bc = B
	bd = a3
	be = a2
	o = a7
	cR = a8
	J = a9
	p = ba
	bb = bc
	K = bd
	v = be
ad:
	dP = *(*int32)(unsafe.Add(a, uint32(bb)))
	bf = J + 40
	if uint32(bf) < 20 {
		goto ae
	}
	if 19 < uint32(J) {
		goto af
	}
	cT = (p^v)&o ^ p&v
ag:
	if uint32(bf) < 60 {
		goto ah
	}
	cU = -899497514
ai:
	bg = cU
	bh = cT
e:
	cV = base.I32_rotl(v, int32(30))
	cW = cR + base.I32_rotl(K, int32(5)) + dP + bh + bg
	cX = J + 1
	if cX != 40 {
		a7 = p
		a8 = o
		a9 = cX
		ba = cV
		bc = bb + 4
		bd = cW
		be = K
		o = a7
		cR = a8
		J = a9
		p = ba
		bb = bc
		K = bd
		v = be
		goto ad
	}
	cY = o + aZ
	*(*int32)(unsafe.Add(a, uint32(cH))) = cY
	cZ = p + a0
	*(*int32)(unsafe.Add(a, uint32(cI))) = cZ
	c0 = cV + a1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = c0
	c1 = K + a2
	*(*int32)(unsafe.Add(a, uint32(cK))) = c1
	c2 = cW + a3
	*(*int32)(unsafe.Add(a, uint32(b))) = c2
	c3 = cL + 1
	if c3 != cG {
		aY = aY + 64
		aZ = cY
		a0 = cZ
		a1 = c0
		a2 = c1
		a3 = c2
		cL = c3
		goto Z
	}
Y:
	m.G0 = B + 320
	c4 = cF & -64
	c5 = aX - c4
	if c5 == 0 {
		goto aj
	}
	base.MemoryCopy(m, z, cg+c4, c5)
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	N = L + bl
	goto a
o:
	de = *(*int32)(unsafe.Add(a, uint32(d+32)))
	df = *(*int32)(unsafe.Add(a, uint32(d+52)))
	dg = *(*int32)(unsafe.Add(a, uint32(d+8)))
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	by = base.I32_rotl(de^df^dg^dh, int32(1))
	goto p
s:
	bC = f ^ s ^ e
	if uint32(ag) < 40 {
		ah = 1859775393
		ai = bC
		goto b
	}
	bD = bC
	goto t
r:
	ah = 1518500249
	ai = (f^e)&s ^ e
	goto b
u:
	bE = -1894007588
	goto v
w:
	bO = 64
	goto x
B:
	dp = *(*int32)(unsafe.Add(a, uint32(g+32)))
	dq = *(*int32)(unsafe.Add(a, uint32(g+52)))
	dr = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	bY = base.I32_rotl(dp^dq^dr^ds, int32(1))
	goto C
F:
	b2 = i ^ t ^ h
	if uint32(aA) < 40 {
		aB = 1859775393
		aC = b2
		goto c
	}
	b3 = b2
	goto G
E:
	aB = 1518500249
	aC = (i^h)&t ^ h
	goto c
H:
	b4 = -1894007588
	goto I
O:
	dA = *(*int32)(unsafe.Add(a, uint32(j+32)))
	dB = *(*int32)(unsafe.Add(a, uint32(j+52)))
	dC = *(*int32)(unsafe.Add(a, uint32(j+8)))
	dD = *(*int32)(unsafe.Add(a, uint32(j)))
	co = base.I32_rotl(dA^dB^dC^dD, int32(1))
	goto P
S:
	cs = l ^ u ^ k
	if uint32(aU) < 40 {
		aV = 1859775393
		aW = cs
		goto d
	}
	ct = cs
	goto T
R:
	aV = 1518500249
	aW = (l^k)&u ^ k
	goto d
U:
	cu = -1894007588
	goto V
W:
	cE = 64
	goto X
ab:
	dL = *(*int32)(unsafe.Add(a, uint32(n+32)))
	dM = *(*int32)(unsafe.Add(a, uint32(n+52)))
	dN = *(*int32)(unsafe.Add(a, uint32(n+8)))
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	cO = base.I32_rotl(dL^dM^dN^dO, int32(1))
	goto ac
af:
	cS = p ^ v ^ o
	if uint32(bf) < 40 {
		bg = 1859775393
		bh = cS
		goto e
	}
	cT = cS
	goto ag
ae:
	bg = 1518500249
	bh = (p^o)&v ^ o
	goto e
ah:
	cU = -1894007588
	goto ai
}
func Fn8966(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, y, n, o, h, z, e, i, j, k, p, A, q, l, r, B int32
	var c, f, s, t, C, D, g, u, v, w, d int32
	var x int64
	b = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	y = *(*int32)(unsafe.Add(a, uint32(b+184)))
	if y != 0 {
		goto b
	}
	n = -1
	o = *(*int32)(unsafe.Add(a, uint32(l0+508)))
	if 1073741823 < uint32(o) {
		d = n
		goto a
	}
	h = Fn8870(m, l0, o<<2, 8688)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+184))) = h
	if h == 0 {
		d = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0+508)))
	*(*int32)(unsafe.Add(a, uint32(b+188))) = z
b:
	e = -1
	i = *(*int32)(unsafe.Add(a, uint32(b+176)))
	if i < 0 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+164)))
	k = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if uint32(k) <= uint32(i) {
		goto c
	}
	c = i
	f = j
d:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = c + 1
	s = f + c*28
	t = *(*int32)(unsafe.Add(a, uint32(b+180)))
	if t == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+184)))
	D = *(*int32)(unsafe.Add(a, uint32(C+t<<2+-4)))
	g = f + D*28
	u = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if u == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f+u*28+24))) = c
f:
	v = g + 20
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = c
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(g+16))) = c
e:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(s+20))) = x
	*(*int64)(unsafe.Add(a, uint32(s+12))) = x
	d = c
a:
	return d
c:
	if j == 0 {
		goto h
	}
	if 76695844 < uint32(k) {
		d = e
		goto a
	}
	p = Fn8965(m, l0, j, k*56, 8718)
	a = m.M
	if p == 0 {
		d = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+172)))
	l = p
	r = A << 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+164))) = l
	*(*int32)(unsafe.Add(a, uint32(b+172))) = r
	B = *(*int32)(unsafe.Add(a, uint32(b+176)))
	c = B
	f = l
	goto d
h:
	q = Fn8870(m, l0, 896, 8723)
	a = m.M
	if q == 0 {
		d = e
		goto a
	}
	l = q
	r = 32
	goto i
}
func Fn9082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var p, f, a, j, c, w, x, y, z, A, B, C, D, q, r, k int32
	var E, l, F, s, t, n, G, o, H, u, g, h, d, e, v, i int32
	p = l2 - l1
	if p < 1 {
		goto d
	}
	f = 0
	a = l1
	j = p
	c = f
e:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0+72+w))))
	switch x {
	case 0, 1, 8:
		g = a
		h = f
		goto b
	case 2:
		goto f
	default:
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	}
	d = a + 1
	e = c
a:
	v = l2 - d
	if 0 < v {
		a = d
		j = v
		c = e
		goto e
	}
d:
	i = -1
c:
	return i
k:
	d = u
	e = c + -1
	goto a
b:
	*(*int32)(unsafe.Add(b, uint32(l3))) = g
	return h
g:
	s = -1
	t = 1
	n = a + t
	if l2-n < t {
		i = s
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if G == 93 {
		goto l
	}
	d = n
	e = c
	goto a
f:
	q = -1
	r = 1
	k = a + r
	if l2-k < r {
		i = q
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if E == 33 {
		goto m
	}
	d = k
	e = c
	goto a
j:
	if 4 <= uint32(j) {
		goto n
	}
	return -2
i:
	if 3 <= uint32(j) {
		goto o
	}
	return -2
h:
	if j == 1 {
		return -2
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0+352)))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, a)
	b = m.M
	if z != 0 {
		g = a
		h = f
		goto b
	}
	d = a + 2
	e = c
	goto a
o:
	A = *(*int32)(unsafe.Add(b, uint32(l0+356)))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, a)
	b = m.M
	if B != 0 {
		g = a
		h = f
		goto b
	}
	d = a + 3
	e = c
	goto a
n:
	C = *(*int32)(unsafe.Add(b, uint32(l0+360)))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, a)
	b = m.M
	if D != 0 {
		g = a
		h = f
		goto b
	}
	d = a + 4
	e = c
	goto a
m:
	l = a + 2
	if l2-l < 1 {
		i = q
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if F != 91 {
		d = l
		e = c
		goto a
	}
	d = a + 3
	e = c + 1
	goto a
l:
	o = a + 2
	if l2-o < 1 {
		i = s
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if H != 62 {
		d = o
		e = c
		goto a
	}
	u = a + 3
	if c != 0 {
		goto k
	}
	g = u
	h = 42
	goto b
}
func Fn9359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, f, u, j, v, P, k, Q, l, w, R, n, b, x, S, T int32
	var y, U, V, z, W, o, A, X, p, g, B, C, Y, q, Z, aa int32
	var ab, c, D, E, F, G, ac, h, ad, ae, H, r, I, J, K, i int32
	var af, ag, d, L, ah, s, N, ai, t, e int32
	_, _ = ad, ag
	O = m.G0
	f = O - 16
	m.G0 = f
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u&15 != 0 {
		k = u
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto f
	}
	v = 10
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	if j != 0 {
		goto h
	}
	e = 0
a:
	m.G0 = f + 16
	return e
e:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Q&15 != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		goto j
	}
	w = 10
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	n = l & 10
l:
	if n != 10 {
		e = n
		goto a
	}
	b = l0 + 4
	x = -100
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if T != 0 {
		goto b
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U == y {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	z = x + 2
	if z != 0 {
		x = z
		goto m
	}
b:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if W&15 != 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 0 {
		goto o
	}
	A = 10
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	p = o & 10
q:
	if p != 10 {
		e = p
		goto a
	}
r:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	B = g & 1073741823
	if B != 0 {
		goto s
	}
	C = 0
	if base.B2i32(g != C)&base.B2i32(k&4 == 0) == C {
		goto c
	}
s:
	if k&3 != 2 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[177]))
	if Y == 19951440 {
		goto t
	}
	q = 19951440
	*(*int32)(unsafe.Add(a, _consts[177])) = q
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[178])) = Z
	*(*int32)(unsafe.Add(a, _consts[179])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[180])) = 16777216
	aa = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, _consts[182])) = aa
	*(*int32)(unsafe.Add(a, _consts[183])) = 8388608
	*(*int32)(unsafe.Add(a, _consts[184])) = q
	*(*int32)(unsafe.Add(a, _consts[185])) = q
t:
	ab = *(*int32)(unsafe.Add(a, _consts[186]))
	if B != ab {
		goto d
	}
	e = 16
	goto a
f:
	v = j
	goto g
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = P
	goto e
i:
	R = Fn9360(m, l0)
	a = m.M
	n = R
	goto l
j:
	w = l
	goto k
n:
	X = Fn9360(m, l0)
	a = m.M
	p = X
	goto q
o:
	A = o
	goto p
u:
	e = t
	goto a
c:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ah&15 != 0 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s != 0 {
		goto w
	}
	N = 10
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	t = s & 10
y:
	if t == 10 {
		goto r
	}
	goto u
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == c {
		goto z
	}
	D = c
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	if c != c {
		goto d
	}
	E = g | -2147483648
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F == g {
		goto B
	}
	G = F
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	ac = m.G0
	h = ac - 16
	m.G0 = h
	ad = Fn9352(m, 1, h+12)
	a = m.M
	if l1 == 0 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 999999999 < uint32(ae) {
		i = 28
		goto E
	}
D:
	H = 0
	r = Fn9566(m, b, E, 19551288, l1, 2)
	a = m.M
	I = H - r
	if r&-17 != -27 {
		goto F
	}
	J = I
G:
	if r != -73 {
		goto H
	}
	K = I
I:
	i = K
E:
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = Fn9352(m, af, 0)
	a = m.M
	m.G0 = h + 16
J:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == d {
		goto K
	}
	L = d
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	if d != d {
		goto J
	}
	if i == 27 {
		goto c
	}
	if i != 0 {
		e = i
		goto a
	}
	goto c
z:
	D = c + 1
	goto A
B:
	G = E
	goto C
F:
	J = H
	goto G
H:
	K = J
	goto I
K:
	L = d + -1
	goto L
v:
	ai = Fn9360(m, l0)
	a = m.M
	t = ai
	goto y
w:
	N = s
	goto x
}
func Fn9589(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3&64 == 0 {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l1 << (uint(c) % 64)
			b = int64(uint64(l1)>>(uint(base.I64_extend_i32_u(64-l3))%64)) | l2<<(uint(c)%64)
		}
	} else {
		a = 0
		b = l1 << (uint(base.I64_extend_i32_u(l3+-64)) % 64)
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}
