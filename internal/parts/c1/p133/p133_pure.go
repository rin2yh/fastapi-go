//go:build !arm64 && !amd64

package p133

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p132"
	"unsafe"
)

func Fn239(m *base.Module) int32 {
	a := m.M
	var J, b, p, K, q, L, r, N, O, P, Q, R, S, e, T, s int32
	var U, t, V, W, X, Y, Z, aa, f, ab, u, ac, v, ad, ae, af int32
	var ag, ah, ai, g, aj, w, ak, x, al, am, an, ao, ap, aq, h, ar int32
	var y, as, z, at, au, av, aw, ax, ay, i, az, A, aA, B, aB, aC int32
	var aD, aE, aF, aG, j, aH, C, aI, D, aJ, aK, aL, aM, aN, aO, k int32
	var aP, E, aQ, F, aR, aS, aT, aU, aV, aW, l, aX, G, aY, H, aZ int32
	var a0, a1, a2, a3, a4, n, a5, I, d, o, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = L, R, U, Z, ac, ah, ak, ap, as, ax, aA, aF, aI, aN, aQ, aV
	_, _ = aY, a3
	J = m.G0
	b = J - 144
	m.G0 = b
	p = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[1])))
	L = m.Env.PyObject_GetOptionalAttr(m, K, q, b+140)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if r != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))) = r
		T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
		s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
		U = m.Env.PyObject_GetOptionalAttr(m, T, s, b+140)
		a = m.M
		t = *(*int32)(unsafe.Add(a, uint32(b)+140))
		if t != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))) = t
			ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
			u = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
			ac = m.Env.PyObject_GetOptionalAttr(m, ab, u, b+140)
			a = m.M
			v = *(*int32)(unsafe.Add(a, uint32(b)+140))
			if v != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))) = v
				aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
				w = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
				ak = m.Env.PyObject_GetOptionalAttr(m, aj, w, b+140)
				a = m.M
				x = *(*int32)(unsafe.Add(a, uint32(b)+140))
				if x != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = x
					ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
					y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
					as = m.Env.PyObject_GetOptionalAttr(m, ar, y, b+140)
					a = m.M
					z = *(*int32)(unsafe.Add(a, uint32(b)+140))
					if z != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))) = z
						az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
						A = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
						aA = m.Env.PyObject_GetOptionalAttr(m, az, A, b+140)
						a = m.M
						B = *(*int32)(unsafe.Add(a, uint32(b)+140))
						if B != 0 {
							j = m.G1
							*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12]))) = B
							aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
							C = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
							aI = m.Env.PyObject_GetOptionalAttr(m, aH, C, b+140)
							a = m.M
							D = *(*int32)(unsafe.Add(a, uint32(b)+140))
							if D != 0 {
								k = m.G1
								*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14]))) = D
								aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
								E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
								aQ = m.Env.PyObject_GetOptionalAttr(m, aP, E, b+140)
								a = m.M
								F = *(*int32)(unsafe.Add(a, uint32(b)+140))
								if F != 0 {
									l = m.G1
									*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16]))) = F
									aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
									G = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17])))
									aY = m.Env.PyObject_GetOptionalAttr(m, aX, G, b+140)
									a = m.M
									H = *(*int32)(unsafe.Add(a, uint32(b)+140))
									if H != 0 {
										n = m.G1
										*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18]))) = H
										a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
										I = Fn278(m, a5)
										a = m.M
										*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[20]))) = I
										if I != 0 {
											d = m.G1
											o = m.G9
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))) = o
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22]))) = o
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))) = o
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))) = d + 914836
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))) = d + 914620
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))) = d + 914384
											c = 0
										} else {
											c = -1
										}
									} else {
										aZ = m.Env.PyErr_Occurred(m)
										a = m.M
										if aZ != 0 {
										} else {
											*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
											a0 = m.G1
											a1 = m.G17
											a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
											a3 = m.Env.PyErr_Format(m, a2, a0+78280, b+128)
											a = m.M
										}
										a4 = m.G1
										*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[18]))) = 0
										c = -1
									}
								} else {
									aR = m.Env.PyErr_Occurred(m)
									a = m.M
									if aR != 0 {
									} else {
										*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
										aS = m.G1
										aT = m.G17
										aU = *(*int32)(unsafe.Add(a, uint32(aT)))
										aV = m.Env.PyErr_Format(m, aU, aS+78280, b+112)
										a = m.M
									}
									aW = m.G1
									*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[16]))) = 0
									c = -1
								}
							} else {
								aJ = m.Env.PyErr_Occurred(m)
								a = m.M
								if aJ != 0 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
									aK = m.G1
									aL = m.G17
									aM = *(*int32)(unsafe.Add(a, uint32(aL)))
									aN = m.Env.PyErr_Format(m, aM, aK+78280, b+96)
									a = m.M
								}
								aO = m.G1
								*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[14]))) = 0
								c = -1
							}
						} else {
							aB = m.Env.PyErr_Occurred(m)
							a = m.M
							if aB != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
								aC = m.G1
								aD = m.G17
								aE = *(*int32)(unsafe.Add(a, uint32(aD)))
								aF = m.Env.PyErr_Format(m, aE, aC+78280, b+80)
								a = m.M
							}
							aG = m.G1
							*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[12]))) = 0
							c = -1
						}
					} else {
						at = m.Env.PyErr_Occurred(m)
						a = m.M
						if at != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
							au = m.G1
							av = m.G17
							aw = *(*int32)(unsafe.Add(a, uint32(av)))
							ax = m.Env.PyErr_Format(m, aw, au+78280, b+64)
							a = m.M
						}
						ay = m.G1
						*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[10]))) = 0
						c = -1
					}
				} else {
					al = m.Env.PyErr_Occurred(m)
					a = m.M
					if al != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
						am = m.G1
						an = m.G17
						ao = *(*int32)(unsafe.Add(a, uint32(an)))
						ap = m.Env.PyErr_Format(m, ao, am+78280, b+48)
						a = m.M
					}
					aq = m.G1
					*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[8]))) = 0
					c = -1
				}
			} else {
				ad = m.Env.PyErr_Occurred(m)
				a = m.M
				if ad != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
					ae = m.G1
					af = m.G17
					ag = *(*int32)(unsafe.Add(a, uint32(af)))
					ah = m.Env.PyErr_Format(m, ag, ae+78280, b+32)
					a = m.M
				}
				ai = m.G1
				*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6]))) = 0
				c = -1
			}
		} else {
			V = m.Env.PyErr_Occurred(m)
			a = m.M
			if V != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
				W = m.G1
				X = m.G17
				Y = *(*int32)(unsafe.Add(a, uint32(X)))
				Z = m.Env.PyErr_Format(m, Y, W+78280, b+16)
				a = m.M
			}
			aa = m.G1
			*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4]))) = 0
			c = -1
		}
	} else {
		N = m.Env.PyErr_Occurred(m)
		a = m.M
		if N != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = q
			O = m.G1
			P = m.G17
			Q = *(*int32)(unsafe.Add(a, uint32(P)))
			R = m.Env.PyErr_Format(m, Q, O+78280, b)
			a = m.M
		}
		S = m.G1
		*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))) = 0
		c = -1
	}
	m.G0 = b + 144
	return c
}
func Fn480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, t, ar, k, H, u, I, v, J, w, K, x, L, y, as int32
	var at, z, N, A, O, B, P, C, Q, l, au, av, aw, D, ax, ay int32
	var R, S, E, T, F, az, U, V, G, c, d, aA, aB, aC, aD, W int32
	var X, e, f, g, h, n, Y, Z, aa, ab, ac, ad, ae, af, i, o int32
	var aE, aF, aG, p, ag, ah, q, ai, aj, r, ak, al, s, am, an, ao int32
	var j int32
	var ap, aH, aI int64
	_, _ = aw, aG
	aq = m.G0
	b = aq - 112
	m.G0 = b
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	t = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	aH = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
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
	H = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 37370
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+107279, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	ao = m.G1
	Fn277(m, ao+37354, 578, ao+2009)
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
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 37370
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29282
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+107279, b+32)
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
	n = Fn481(m, e, f, g, h)
	a = m.M
	if e == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if h == 0 {
		j = n
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		j = n
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		j = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = n
	goto e
p:
	R = 0
	S = (R - l2) & 3
	if S == R {
		G = l2
		goto v
	}
	E = b + 96 + l2<<2
	T = S
	F = l2
w:
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if az == 0 {
		i = F
		goto a
	}
	U = F + 1
	V = T + -1
	if V != 0 {
		E = E + 4
		T = V
		F = U
		goto w
	}
	G = U
v:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + G<<2
	d = G
x:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA == 0 {
		i = d
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aB != 0 {
		goto y
	}
	i = d + 1
	goto a
q:
	D = 0
	ax = m.G1
	ay = Fn411(m, l3, H, b+64, D, b+96, l2, k, ax+37370, D)
	a = m.M
	if ay < D {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	y = 0
	as = m.G1
	at = Fn411(m, l3, H, b+64, y, b+96, l2, k, as+37370, y)
	a = m.M
	if at < y {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
y:
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aC == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aD == 0 {
		goto u
	}
	W = 4
	X = d + W
	if X != W {
		c = c + 16
		d = X
		goto x
	}
	goto b
	goto b
}
func Fn945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, am, b, an, t, u, B, v, ao, ap, e, l, aq, ar, as, n int32
	var C, c, D, o, E, at, F, G, f, au, p, av, aw, ax, H, I int32
	var ay, J, K, L, N, O, g, P, az, i, aA, aB, aC, aD, aE, d int32
	var j, Q, R, S, T, U, aF, V, aG, W, aH, aI, h, X, Y, q int32
	var w, aJ, aK, aL, Z, aa, aM, aN, x, ab, ac, ad, ae, af, ag, ah int32
	var ai, y, aj, r, s, ak, al, k int32
	var aO, z int64
	_, _, _ = as, au, ax
	A = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	an = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == A {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 18255
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, p+107279, b)
	a = m.M
a:
	O = m.G1
	Fn780(m, O+18170, 153, O+2244)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
h:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = s
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = s
	goto c
b:
	ai = m.G1
	Fn780(m, ai+18170, 155, ai+2244)
	a = m.M
	y = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == y {
		k = y
		goto c
	}
	r = aj
	s = y
	goto h
i:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto b
r:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	aF = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[38])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if W == 0 {
		goto s
	}
	aH = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	h = aH
t:
	if h == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	X = b + 68
	Y = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[39])))
	w = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[40])))
	if w != aJ {
		goto v
	}
	Z = 24
w:
	aa = *(*int32)(unsafe.Add(a, uint32(q+Z)))
	if aa == 0 {
		goto k
	}
	aM = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, X, -2147483646, 0)
	a = m.M
	x = aM
x:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if x == 0 {
		goto b
	}
	r = c
	s = x
	goto h
d:
	Q = m.G1
	Fn780(m, Q+34246, 155, Q+2244)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S == 0 {
		ah = j
		goto i
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
y:
	az = m.G2
	i = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	d = Fn939(m, aA, az+313, aB, g, aC, aD, aE)
	a = m.M
	if d != 0 {
		goto r
	}
	j = g
	goto d
o:
	ay = *(*int32)(unsafe.Add(a, uint32(o)+152))
	J = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if J != 0 {
		g = J
		goto n
	}
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		j = K
		goto d
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	j = N
	goto d
z:
	if e == 0 {
		goto a
	}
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
e:
	D = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[31])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[32])))
	if E < 1 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if at != 28 {
		goto o
	}
	F = m.G1
	G = E + -1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[32]))) = G
	f = *(*int32)(unsafe.Add(a, uint32(F+916916+G<<2)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(f))) = z
	au = m.Env.PyObject_Init(m, f, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
	goto n
f:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	c = n
	goto e
g:
	v = 0
	ao = m.G1
	ap = Fn927(m, l3, l1+l2<<2, b+64, v, b+60, l2, t, ao+18255, v)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap < v {
		goto z
	}
	if l2 != 0 {
		c = e
		goto e
	}
	if e != 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 18255
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107899
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+107279, b+32)
	a = m.M
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto g
s:
	aI = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	h = aI
	goto t
u:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto b
	}
	ah = d
	goto i
k:
	aN = m.Env.PyObject_VectorcallDict(m, q, X, int32(-2147483646), int32(0))
	a = m.M
	x = aN
	goto x
v:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(w)+85)))
	if aK&8 == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)+28))
	Z = aL
	goto w
}
func Fn957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, E, as, w, x, F, y, G, z, at, au, H, av, k, I int32
	var A, aw, l, ax, ay, az, n, J, K, o, L, B, C, N, aA, p int32
	var O, f, P, q, D, Q, aB, R, S, c, aC, g, aD, T, U, V int32
	var aE, aF, aG, r, W, X, Y, aH, Z, aa, ab, ac, d, ad, ae, aI int32
	var h, aJ, aK, aL, aM, aN, s, af, ag, i, ah, ai, aj, ak, al, am int32
	var e, t, an, ao, u, ap, aq, j int32
	var aO, v int64
	_, _, _, _ = az, aC, aD, aG
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aO = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
	}
	if w == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 46358
	aD = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = g + 7868
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto t
	}
	U = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto v
	}
	V = g + 29282
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, g+107279, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	Y = m.G1
	Fn780(m, Y+46281, 186, Y+2244)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		j = e
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		j = e
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = e
	goto c
l:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	e = am
	goto a
h:
	ah = m.G1
	Fn780(m, ah+46281, 186, ah+2244)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		e = 0
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	ak = 0
	if aj != 0 {
		e = ak
		goto a
	}
	al = i
	am = ak
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
y:
	aI = m.G2
	h = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	s = Fn939(m, aJ, aI+314, aK, d, aL, aM, aN)
	a = m.M
	if s == 0 {
		i = d
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		e = s
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		al = d
		am = s
		goto l
	}
	e = s
	goto a
n:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+152))
	Z = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if Z != 0 {
		d = Z
		goto m
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto h
d:
	P = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[45])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[46])))
	if Q < 1 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aB != 36 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[46]))) = S
	c = *(*int32)(unsafe.Add(a, uint32(R+916916+S<<2)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	aC = m.Env.PyObject_Init(m, c, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto m
i:
	switch l2 + -1 {
	case 0:
		B = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	z = 0
	at = m.G1
	au = Fn927(m, l3, l1+l2<<2, b+56, z, b+72, l2, w, at+46358, z)
	a = m.M
	if au < z {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H != 0 {
		A = H
		goto A
	}
	av = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[44])))
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	A = k
A:
	if l2 != 0 {
		f = A
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw != 0 {
		f = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 46358
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107899
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+107279, b+32)
	a = m.M
	goto e
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto j
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	if B != 0 {
		f = B
		goto d
	}
	aA = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[44])))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	f = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	B = o
	goto o
r:
	T = g + 8549
	goto s
t:
	U = 1
	goto u
v:
	V = g + 107899
	goto w
}
func Fn1024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ai, b, aj, w, x, F, y, ak, al, j, t, am, an, ao, u int32
	var G, f, z, A, g, v, ap, aq, ar, H, I, as, J, at, K, au int32
	var av, d, L, N, aw, p, ax, ay, B, az, aA, aB, e, aC, aD, aE int32
	var aF, aG, C, O, P, Q, aH, q, R, S, o, c, T, aI, U, aJ int32
	var V, aK, aL, r, W, X, Y, aM, Z, aN, aa, aO, aP, D, ab, ac int32
	var ad, ae, k, l, n, af, aQ, h, i, ag, ah, s int32
	var aR int64
	_, _ = ao, ar
	E = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	aj = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == E {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 62099
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, v+107279, b)
	a = m.M
b:
	ad = m.G1
	Fn780(m, ad+61649, 632, ad+2244)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
c:
	if h == 0 {
		s = i
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		s = i
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		s = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = i
	goto d
a:
	Fn746(m, l)
	a = m.M
	Fn746(m, k)
	a = m.M
	af = m.G1
	Fn780(m, af+61649, n, af+2244)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = aQ
	i = z
	goto c
j:
	k = ae
	l = 0
	n = A
	goto a
r:
	as = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[51])))
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if K == 0 {
		goto s
	}
	au = m.T0[K].(func(*base.Module, int32, int32) int32)(m, g, J)
	a = m.M
	d = au
t:
	if d != 0 {
		goto u
	}
	k = 0
	l = g
	n = A
	goto a
v:
	if j == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	z = 0
	A = 634
	g = Fn948(m, f, z, z)
	a = m.M
	if g != 0 {
		goto r
	}
	ae = 0
	goto j
h:
	if l2 != 1 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	f = u
	goto g
i:
	y = 0
	ak = m.G1
	al = Fn927(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, ak+62099, y)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < y {
		goto v
	}
	if l2 != 0 {
		f = j
		goto g
	}
	if j != 0 {
		f = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 62099
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107899
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, t+107279, b+32)
	a = m.M
	goto b
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto i
s:
	av = m.Env.PyObject_GetAttr(m, g, J)
	a = m.M
	d = av
	goto t
u:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aw = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[52])))
	ax = m.G5
	if p != ax {
		goto y
	}
	ay = m.G5
	if d != ay {
		goto e
	}
	q = 1
f:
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
	o = 0
	c = Fn948(m, f, o, o)
	a = m.M
	if q == o {
		goto z
	}
	T = 635
	if c != 0 {
		goto A
	}
	k = 0
	l = o
	n = T
	goto a
B:
	aH = m.Env.PyUnicode_Equal(m, d, p)
	a = m.M
	q = base.B2i32(aH != 0)
	goto f
e:
	e = m.Env.PyObject_RichCompare(m, d, p, int32(2))
	a = m.M
	if e == 0 {
		ae = d
		goto j
	}
	aC = m.G26
	if e == aC {
		goto m
	}
	aD = m.G14
	if e == aD {
		goto m
	}
	aE = m.G5
	if e != aE {
		goto C
	}
m:
	aF = m.G26
	C = base.B2i32(e == aF)
D:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	Q = 0
	if C < Q {
		k = d
		l = Q
		n = A
		goto a
	}
	q = C
	goto f
y:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = m.G25
	if B == az {
		goto e
	}
	aA = m.G27
	if B != aA {
		goto E
	}
	if d != p {
		goto e
	}
	q = 1
	goto f
E:
	aB = m.G33
	if B != aB {
		goto e
	}
	if d != p {
		goto B
	}
	q = 1
	goto f
C:
	aG = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	C = aG
	goto D
z:
	Y = 637
	if c != 0 {
		goto F
	}
	k = 0
	l = o
	n = Y
	goto a
A:
	aI = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[53])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if V == 0 {
		goto G
	}
	aK = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	r = aK
H:
	if r != 0 {
		goto I
	}
	k = c
	l = o
	n = T
	goto a
G:
	aL = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	r = aL
	goto H
I:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(W <= 1073741823) {
		h = f
		i = r
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		h = f
		i = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = f
	i = r
	goto c
F:
	aM = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[54])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if aa == 0 {
		goto J
	}
	aO = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	D = aO
K:
	if D != 0 {
		goto L
	}
	k = 0
	l = c
	n = Y
	goto a
J:
	aP = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	D = aP
	goto K
L:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	h = f
	i = D
	goto c
}
func Fn1174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, t, ar, k, H, u, I, v, J, w, K, x, L, y, as int32
	var at, z, N, A, O, B, P, C, Q, l, au, av, aw, D, ax, ay int32
	var R, S, E, T, F, az, U, V, G, c, d, aA, aB, aC, aD, W int32
	var X, e, f, g, h, n, Y, Z, aa, ab, ac, ad, ae, af, i, o int32
	var aE, aF, aG, p, ag, ah, q, ai, aj, r, ak, al, s, am, an, ao int32
	var j int32
	var ap, aH, aI int64
	_, _ = aw, aG
	aq = m.G0
	b = aq - 112
	m.G0 = b
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	t = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	aH = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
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
	H = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 19440
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+107279, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	ao = m.G1
	Fn780(m, ao+19413, 3143, ao+2244)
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
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 19440
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29282
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+107279, b+32)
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
	n = Fn1175(m, e, f, g, h)
	a = m.M
	if e == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if h == 0 {
		j = n
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		j = n
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		j = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = n
	goto e
p:
	R = 0
	S = (R - l2) & 3
	if S == R {
		G = l2
		goto v
	}
	E = b + 96 + l2<<2
	T = S
	F = l2
w:
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if az == 0 {
		i = F
		goto a
	}
	U = F + 1
	V = T + -1
	if V != 0 {
		E = E + 4
		T = V
		F = U
		goto w
	}
	G = U
v:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + G<<2
	d = G
x:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA == 0 {
		i = d
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aB != 0 {
		goto y
	}
	i = d + 1
	goto a
q:
	D = 0
	ax = m.G1
	ay = Fn927(m, l3, H, b+64, D, b+96, l2, k, ax+19440, D)
	a = m.M
	if ay < D {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	y = 0
	as = m.G1
	at = Fn927(m, l3, H, b+64, y, b+96, l2, k, as+19440, y)
	a = m.M
	if at < y {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
y:
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aC == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aD == 0 {
		goto u
	}
	W = 4
	X = d + W
	if X != W {
		c = c + 16
		d = X
		goto x
	}
	goto b
	goto b
}
func Fn1711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, am, b, F, l, G, s, H, t, I, u, J, v, an, ao, w int32
	var K, x, L, y, N, n, ap, aq, ar, z, as, at, O, P, A, B int32
	var au, C, D, d, e, av, aw, ax, ay, Q, az, R, h, i, f, aA int32
	var S, aB, aC, c, aD, T, U, V, W, X, Y, g, Z, aa, ab, ac int32
	var ad, ae, j, o, aE, aF, aG, p, af, ag, q, ah, ai, r, aj, ak int32
	var al, k int32
	var aH, aI int64
	_, _ = ar, aG
	E = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == E {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto i
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 42526
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+107279, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn1659(m, al+42490, 14, al+2352)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 42526
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29282
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+107279, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + B
	goto a
e:
	az = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[60])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if S == 0 {
		goto w
	}
	aB = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	c = aB
x:
	if c == 0 {
		goto l
	}
	aD = m.Env.PyObject_SetItem(m, c, i, h)
	a = m.M
	if aD < 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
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
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if i == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if h == 0 {
		k = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		k = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
p:
	O = 3
	P = l2 & O
	if P == O {
		D = l2
		goto y
	}
	A = b + 80 + l2<<2
	B = 0
z:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		goto v
	}
	C = B + 1
	if P^C != 3 {
		A = A + 4
		B = C
		goto z
	}
	D = l2 + C
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + D<<2
	e = D
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av == 0 {
		j = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aw != 0 {
		goto B
	}
	j = e + 1
	goto a
q:
	z = 0
	as = m.G1
	at = Fn1705(m, l3, G, b+64, z, b+80, l2, l, as+42526, z)
	a = m.M
	if at < z {
		goto b
	}
	goto p
i:
	if l2 != 3 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = 0
	an = m.G1
	ao = Fn1705(m, l3, G, b+64, v, b+80, l2, l, an+42526, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto j
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto k
B:
	ax = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ay == 0 {
		goto u
	}
	Q = e + 4
	if Q != 3 {
		d = d + 16
		e = Q
		goto A
	}
	goto e
w:
	aC = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	c = aC
	goto x
l:
	Fn1644(m, c)
	a = m.M
	Y = m.G1
	Fn1659(m, Y+42490, 15, Y+2352)
	a = m.M
	g = 0
	goto n
}
func Fn1722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, am, b, F, l, G, s, H, t, I, u, J, v, an, ao, w int32
	var K, x, L, y, N, n, ap, aq, ar, z, as, at, O, P, A, B int32
	var au, C, D, d, e, av, aw, ax, ay, Q, az, R, h, i, f, aA int32
	var S, aB, aC, c, aD, T, U, V, W, X, Y, g, Z, aa, ab, ac int32
	var ad, ae, j, o, aE, aF, aG, p, af, ag, q, ah, ai, r, aj, ak int32
	var al, k int32
	var aH, aI int64
	_, _ = ar, aG
	E = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == E {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto i
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 42474
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+107279, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn1659(m, al+42438, 28, al+2352)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 42474
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29282
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+107279, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + B
	goto a
e:
	az = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[63])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if S == 0 {
		goto w
	}
	aB = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	c = aB
x:
	if c == 0 {
		goto l
	}
	aD = m.Env.PyObject_SetItem(m, c, i, h)
	a = m.M
	if aD < 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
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
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if i == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if h == 0 {
		k = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		k = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
p:
	O = 3
	P = l2 & O
	if P == O {
		D = l2
		goto y
	}
	A = b + 80 + l2<<2
	B = 0
z:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		goto v
	}
	C = B + 1
	if P^C != 3 {
		A = A + 4
		B = C
		goto z
	}
	D = l2 + C
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + D<<2
	e = D
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av == 0 {
		j = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aw != 0 {
		goto B
	}
	j = e + 1
	goto a
q:
	z = 0
	as = m.G1
	at = Fn1705(m, l3, G, b+64, z, b+80, l2, l, as+42474, z)
	a = m.M
	if at < z {
		goto b
	}
	goto p
i:
	if l2 != 3 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = 0
	an = m.G1
	ao = Fn1705(m, l3, G, b+64, v, b+80, l2, l, an+42474, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto j
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto k
B:
	ax = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ay == 0 {
		goto u
	}
	Q = e + 4
	if Q != 3 {
		d = d + 16
		e = Q
		goto A
	}
	goto e
w:
	aC = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	c = aC
	goto x
l:
	Fn1644(m, c)
	a = m.M
	Y = m.G1
	Fn1659(m, Y+42438, 29, Y+2352)
	a = m.M
	g = 0
	goto n
}
func Fn2006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, s, B, t, C, aj, ak, u, D, v, E int32
	var l, al, am, an, ao, ap, F, w, x, G, aq, H, I, y, e, f int32
	var ar, as, at, au, J, av, K, d, g, aw, L, ax, ay, c, az, aA int32
	var N, n, O, aB, aC, aD, P, o, Q, R, aE, S, T, U, V, W int32
	var X, h, Y, Z, aa, ab, i, p, aF, aG, aH, q, ac, ad, r, ae int32
	var af, ag, j int32
	var aI int64
	_, _ = an, aH
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aI = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 43612
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+107279, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ag = m.G1
	Fn1914(m, ag+43579, 65, ag+2217)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 43612
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29282
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, p+107279, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
e:
	av = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[66])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto u
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, g, K)
	a = m.M
	c = ax
v:
	if c == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = m.G11
	if az != aA {
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N <= n {
		goto k
	}
	if n <= N>>1 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aB+n<<2))) = d
f:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto m
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
m:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if d == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto d
o:
	F = (2 - l2) & 3
	if F == 0 {
		y = l2
		goto y
	}
	w = l2
	x = b + 72 + l2<<2
	G = F
z:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if aq == 0 {
		i = w
		goto a
	}
	H = w + 1
	I = G + -1
	if I != 0 {
		w = H
		x = x + 4
		G = I
		goto z
	}
	y = H
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
A:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if ar == 0 {
		i = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if as != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	ao = m.G1
	ap = Fn2001(m, l3, A, b+56, b+72, l2, k, ao+43612)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	aj = m.G1
	ak = Fn2001(m, l3, A, b+56, b+72, l2, k, aj+43612)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
B:
	at = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if au == 0 {
		goto t
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto A
	}
	goto e
u:
	ay = m.Env.PyObject_GetAttr(m, g, K)
	a = m.M
	c = ay
	goto v
h:
	Fn1893(m, c)
	a = m.M
	S = m.G1
	Fn1914(m, S+43579, 66, S+2217)
	a = m.M
	h = 0
	goto m
k:
	aE = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aE {
		goto f
	}
	goto h
w:
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = 0
	o = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483646), P)
	a = m.M
	if o == P {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
}
func Fn2234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aq, b, ar, v, w, B, as, at, e, n, au, av, aw, o, C int32
	var c, D, p, E, ax, F, G, f, ay, q, az, aA, aB, H, I, aC int32
	var J, K, L, N, O, g, P, aD, j, aE, aF, aG, aH, aI, d, k int32
	var Q, R, S, T, U, V, W, aJ, X, aK, Y, aL, aM, h, Z, aa int32
	var r, x, aN, aO, aP, ab, ac, aQ, aR, y, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, i, am, z, an, s, t, ao, ap, l int32
	var aS, u int64
	_, _, _ = aw, ay, aB
	A = 0
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	ar = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	if l3 == A {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 92712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107899
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, q+107279, b)
	a = m.M
a:
	O = m.G1
	Fn2071(m, O+92607, 564, O+2406)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
h:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		l = t
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = t
	goto c
b:
	am = m.G1
	Fn2071(m, am+92607, i, am+2406)
	a = m.M
	z = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an == z {
		l = z
		goto c
	}
	s = an
	t = z
	goto h
i:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	i = ak
	goto b
r:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	aJ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[76])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if Y == 0 {
		goto s
	}
	aL = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	h = aL
t:
	if h == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Z = b + 68
	aa = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[77])))
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[78])))
	if x != aN {
		goto v
	}
	ab = 24
w:
	ac = *(*int32)(unsafe.Add(a, uint32(r+ab)))
	if ac == 0 {
		goto k
	}
	aQ = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, Z, -2147483646, 0)
	a = m.M
	y = aQ
x:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if y != 0 {
		s = c
		t = y
		goto h
	}
	i = 565
	goto b
d:
	Q = 565
	R = m.G1
	Fn2071(m, R+37248, Q, R+2406)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		i = Q
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	U = 565
	if T == 0 {
		ak = U
		al = k
		goto i
	}
	i = U
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
y:
	aD = m.G2
	j = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74])))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	d = Fn2225(m, aE, aD+1014, aF, g, aG, aH, aI)
	a = m.M
	if d != 0 {
		goto r
	}
	k = g
	goto d
o:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+152))
	J = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if J != 0 {
		g = J
		goto n
	}
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		k = K
		goto d
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	k = N
	goto d
z:
	if e == 0 {
		goto a
	}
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
e:
	D = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[69])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[70])))
	if E < 1 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ax != 32 {
		goto o
	}
	F = m.G1
	G = E + -1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[70]))) = G
	f = *(*int32)(unsafe.Add(a, uint32(F+929636+G<<2)+1420))
	u = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(f))) = u
	ay = m.Env.PyObject_Init(m, f, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
	goto n
f:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	c = o
	goto e
g:
	as = m.G1
	at = Fn2161(m, l3, l1+l2<<2, b+64, b+60, l2, v, as+92712)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at < 0 {
		goto z
	}
	if l2 != 0 {
		c = e
		goto e
	}
	if e != 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 92712
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+107279, b+32)
	a = m.M
	goto a
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto g
s:
	aM = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	h = aM
	goto t
u:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah <= 1073741823 {
		goto C
	}
	i = 566
	goto b
k:
	aR = m.Env.PyObject_VectorcallDict(m, r, Z, int32(-2147483646), int32(0))
	a = m.M
	y = aR
	goto x
v:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aO&8 == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ab = aP
	goto w
C:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	aj = 566
	if ai != 0 {
		i = aj
		goto b
	}
	ak = aj
	al = d
	goto i
}
func Fn2238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, y, ao, q, r, z, s, A, ap, aq, B, ar, C, as, D int32
	var t, at, j, au, av, aw, k, E, F, l, G, u, v, H, ax, I int32
	var ay, J, c, g, K, az, aA, L, d, aB, N, O, P, aC, aD, aE int32
	var n, Q, R, S, aF, T, aG, U, aH, e, V, W, X, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, Y, Z, aa, aQ, ab, aR, aS, ac, ad, ae, af int32
	var w, x, ag, f, h, ah, ai, o, aj, ak, p, al, am, i int32
	var aT int64
	_, _, _, _ = aw, aB, aE, aM
	an = m.G0
	b = an - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	y = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	aT = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	if l3 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 12971
	aB = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	N = d + 7868
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 1 {
		goto t
	}
	O = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	if l2 < 1 {
		goto v
	}
	P = d + 29282
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, d+107279, b)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	S = m.G1
	Fn2071(m, S+12945, 572, S+2406)
	a = m.M
	i = 0
b:
	m.G0 = b + 96
	return i
f:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if p == 0 {
		i = f
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		i = f
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		i = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = f
	goto b
h:
	ag = m.G1
	Fn2071(m, ag+12945, w, ag+2406)
	a = m.M
	f = 0
	h = x
	goto f
m:
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+56))
	if W == 0 {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if X != 0 {
		goto y
	}
x:
	aI = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = m.G1
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, aJ+10760, b+32)
	a = m.M
z:
	w = 575
	x = e
	goto h
A:
	aF = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < T {
		goto n
	}
	aG = m.G5
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = U
	if U != 0 {
		goto n
	}
	aH = m.G5
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
n:
	e = L
	goto m
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
B:
	az = m.G5
	if c != az {
		e = c
		goto m
	}
	aA = m.G5
	L = m.Env.PyList_New(m, int32(0))
	a = m.M
	if L != 0 {
		goto A
	}
	w = 574
	x = aA
	goto h
i:
	switch l2 + -1 {
	case 0:
		u = 0
		goto o
	case 1:
		goto C
	default:
		goto q
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	ap = m.G1
	aq = Fn2161(m, l3, l1+l2<<2, b+72, b+88, l2, q, ap+12971)
	a = m.M
	if aq < 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if B != 0 {
		t = B
		goto D
	}
	ar = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < C {
		goto E
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = C + 1
E:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	t = D
D:
	if l2 != 0 {
		c = t
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at != 0 {
		c = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 12971
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j + 107899
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, j+107279, b+48)
	a = m.M
	goto d
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	goto k
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	if u != 0 {
		c = u
		goto c
	}
	ax = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto I
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = I + 1
I:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	c = J
	goto c
C:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	u = l
	goto o
r:
	N = d + 8549
	goto s
t:
	O = 1
	goto u
v:
	P = d + 107899
	goto w
y:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[81])))
	aP = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, g, aO, e)
	a = m.M
	if aP < 0 {
		goto z
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[82])))
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[76])))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aQ)+76))
	if ab == 0 {
		goto K
	}
	aR = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, g, aa, Z)
	a = m.M
	ac = aR
L:
	if 0 <= ac {
		goto M
	}
	w = 576
	x = e
	goto h
K:
	aS = m.Env.PyObject_SetAttr(m, g, aa, Z)
	a = m.M
	ac = aS
	goto L
M:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		f = ad
		h = e
		goto f
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	f = af
	h = e
	goto f
}
func Fn2793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aj, b, ak, r, s, y, t, al, am, f, l, an, ao, ap, n int32
	var z, c, A, aq, B, ar, C, as, o, at, au, av, D, E, aw, d int32
	var u, F, ax, ay, g, G, az, aA, j, H, I, J, K, L, N, aB int32
	var h, O, aC, aD, P, Q, R, S, T, U, V, e, i, W, X, Y int32
	var Z, aa, v, ab, ac, ad, ae, w, af, p, q, ag, ah, ai, k int32
	var aE int64
	_, _ = ap, av
	x = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ak = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 90445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107899
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, o+107279, b)
	a = m.M
a:
	ai = m.G1
	Fn2591(m, ai+89678, 1014, ai+2886)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
i:
	u = 0
	if d != 0 {
		goto s
	}
	e = 0
	i = u
d:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if i == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if e == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto b
	}
	v = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		ac = v
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab
t:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	ae = m.G1
	Fn2591(m, ae+89678, 1015, ae+2886)
	a = m.M
	w = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af == w {
		k = w
		goto c
	}
	p = w
	q = af
u:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		k = p
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		k = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = p
	goto c
v:
	aw = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	d = aw
	goto i
w:
	if f == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
x:
	aq = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[84])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if C == 0 {
		goto v
	}
	as = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	d = as
	goto i
g:
	if l2 != 1 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	c = n
	goto f
h:
	t = 0
	al = m.G1
	am = Fn2694(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, al+90445, t)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < t {
		goto w
	}
	if l2 != 0 {
		c = f
		goto f
	}
	if f != 0 {
		c = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 90445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107899
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+107279, b+32)
	a = m.M
	goto a
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto h
s:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
A:
	ax = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ay = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[85])))
	if g == 0 {
		e = d
		i = u
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
B:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[86])))
	j = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483647), g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if j == 0 {
		e = 0
		i = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aB = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[87])))
	if h == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
D:
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[88])))
	P = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483647), h)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if P == 0 {
		goto b
	}
	p = P
	q = c
	goto u
C:
	e = 0
	i = j
	goto d
}
func Fn2817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, at, b, c, x, y, g, z, A, au, u, v, B, C, D, av int32
	var aw, e, E, F, G, H, I, J, K, L, N, O, n, P, o, ax int32
	var ay, az, d, aA, Q, aB, R, aC, aD, f, p, w, aE, aF, h, j int32
	var aG, S, aH, aI, T, aJ, aK, aL, aM, U, q, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, r, s, ag, l, ah, ai, aj, ak, al, am int32
	var an, t, aN, aO, aP, ao, ap, aq, ar, as, k int32
	var aQ int64
	_, _ = az, aP
	i = 0
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == i {
		k = i
		goto b
	}
	x = 1
	if x < l2 {
		goto s
	}
	y = x
t:
	g = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if g != 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		k = i
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A == 0 {
		an = i
		goto f
	}
	k = i
b:
	m.G0 = b + 80
	return k
a:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	as = m.G1
	Fn2591(m, as+60551, 1196, as+2886)
	a = m.M
	k = i
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 60574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107899
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+107279, b+32)
	a = m.M
	goto a
f:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = an
	goto b
u:
	au = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto j
	}
	if l2 == 0 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
v:
	C = 1
	if l2 < C {
		goto x
	}
	D = C
y:
	av = m.G1
	aw = Fn2694(m, l3, l1+l2<<2, b+64, c, b+76, D, u, av+60574, 1)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw < 0 {
		goto z
	}
	if 0 < l2 {
		d = e
		goto c
	}
	E = (1 - l2) & 7
	if E == 0 {
		J = l2
		goto A
	}
	F = l2
	G = E
B:
	if e == 0 {
		goto i
	}
	H = F + 1
	I = G + -1
	if I != 0 {
		F = H
		G = I
		goto B
	}
	J = H
A:
	if uint32(l2+6) < 7 {
		d = e
		goto c
	}
	K = J + -1
C:
	if e == 0 {
		goto i
	}
	L = K + 8
	if L != 0 {
		K = L
		goto C
	}
	d = e
c:
	aA = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[89])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if R == 0 {
		goto D
	}
	aC = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	f = aC
E:
	p = 0
	if f == p {
		r = p
		s = p
		goto d
	}
	w = 0
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[90])))
	h = m.Env.PyNumber_Add(m, aF, g)
	a = m.M
	if h == w {
		r = w
		s = w
		goto d
	}
	j = m.Env.PyDict_Copy(m, c)
	a = m.M
	if j != 0 {
		goto F
	}
	r = 0
	s = h
d:
	Fn2567(m, f)
	a = m.M
	Fn2567(m, s)
	a = m.M
	Fn2567(m, r)
	a = m.M
	ag = m.G1
	Fn2591(m, ag+60551, 1197, ag+2886)
	a = m.M
	l = p
k:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		k = l
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		k = l
		goto b
	}
	an = l
	goto f
s:
	y = l2
	goto t
j:
	if l2 < 1 {
		goto G
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		d = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = P + 1
	d = n
	goto c
x:
	D = l2
	goto y
z:
	if e == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 60574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107899
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, o+107279, b)
	a = m.M
	goto a
D:
	aD = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	f = aD
	goto E
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aG)+64))
	if S == 0 {
		goto H
	}
	aH = m.G1
	aI = m.Env.Py_EnterRecursiveCall(m, aH+14230)
	a = m.M
	if aI != 0 {
		goto e
	}
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, f, h, j)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if T != 0 {
		q = T
		goto n
	}
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ != 0 {
		goto e
	}
	aK = m.G1
	aL = m.G24
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+53532)
	a = m.M
e:
	r = j
	s = h
	goto d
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
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		l = ad
		goto k
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	l = af
	goto k
H:
	U = m.Env.PyObject_Call(m, f, h, j)
	a = m.M
	if U == 0 {
		goto e
	}
	q = U
	goto n
}
func Fn3016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, H, ar, k, I, u, J, v, K, w, as, at, x, L, y int32
	var N, l, au, av, aw, z, ax, ay, O, A, B, P, az, Q, R, C int32
	var f, g, aA, aB, aC, aD, S, aE, T, D, n, aF, U, aG, aH, c int32
	var h, V, W, X, Y, aI, aJ, aK, aL, d, Z, aa, aM, ab, aN, ac int32
	var aO, aP, E, F, G, ad, ae, af, ag, o, p, ah, ai, e, q, aj int32
	var ak, i, r, aQ, aR, aS, s, al, am, t, an, ao, ap, j int32
	var aT int64
	_, _ = aw, aS
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aT = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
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
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto i
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 9223
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+107279, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ap = m.G1
	Fn2925(m, ap+9156, 106, ap+873)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 9223
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29282
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, r+107279, b+32)
	a = m.M
	goto b
t:
	i = f + 2
	goto a
u:
	i = f + 3
	goto a
e:
	aE = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[93])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if U == 0 {
		goto v
	}
	aG = m.T0[U].(func(*base.Module, int32, int32) int32)(m, n, T)
	a = m.M
	c = aG
w:
	h = 0
	if c == h {
		F = h
		G = h
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+52))
	X = *(*int32)(unsafe.Add(a, uint32(V)+56))
	if X == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto k
	}
	aI = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	d = aI
l:
	if d != 0 {
		goto x
	}
	F = 0
	G = c
j:
	Fn2905(m, G)
	a = m.M
	Fn2905(m, F)
	a = m.M
	ad = m.G1
	Fn2925(m, ad+9156, 112, ad+873)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae != 0 {
		o = h
		p = ae
		goto m
	}
	e = h
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = e
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		j = e
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = e
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		C = l2
		goto y
	}
	A = l2
	B = b + 72 + l2<<2
	P = O
z:
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if az == 0 {
		i = A
		goto a
	}
	Q = A + 1
	R = P + -1
	if R != 0 {
		A = Q
		B = B + 4
		P = R
		goto z
	}
	C = Q
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = C
	g = b + 72 + C<<2
A:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if aA == 0 {
		i = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aB != 0 {
		goto B
	}
	i = f + 1
	goto a
q:
	z = 0
	ax = m.G1
	ay = Fn3010(m, l3, I, b+56, z, b+72, l2, k, ax+9223, z)
	a = m.M
	if ay < z {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	as = m.G1
	at = Fn3010(m, l3, I, b+56, w, b+72, l2, k, as+9223, w)
	a = m.M
	if at < w {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto i
B:
	aC = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aC == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aD == 0 {
		goto u
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto A
	}
	goto e
v:
	aH = m.Env.PyObject_GetAttr(m, n, T)
	a = m.M
	c = aH
	goto w
m:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		e = o
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		e = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = o
	goto g
G:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	o = E
	p = n
	goto m
k:
	if W == 0 {
		goto H
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if aJ != 0 {
		aK = Fn3017(m, c, D)
		a = m.M
		d = aK
		goto l
	}
H:
	aL = Fn3018(m, c, D)
	a = m.M
	d = aL
	goto l
x:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aM = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[94])))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if ac == 0 {
		goto I
	}
	aO = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, d, ab)
	a = m.M
	E = aO
J:
	if E != 0 {
		goto G
	}
	F = d
	G = 0
	goto j
I:
	aP = m.Env.PyObject_GetAttr(m, d, ab)
	a = m.M
	E = aP
	goto J
}
func Fn3204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ap, b, aq, u, v, E, ar, as, h, w, F, x, G, i, at int32
	var H, I, au, av, aw, J, K, y, L, p, z, j, k, N, ax, O int32
	var ay, A, az, l, P, Q, aA, aB, aC, aD, aE, R, e, aF, S, aG int32
	var T, aH, aI, c, q, U, V, W, aJ, aK, r, X, B, Y, Z, aa int32
	var aL, aM, ab, aN, ac, aO, d, ad, ae, aP, aQ, af, ag, ah, C, aR int32
	var ai, aS, aT, f, g, aj, s, n, ak, al, t, am, an, ao, o int32
	var aU int64
	_ = aw
	D = 0
	ap = m.G0
	b = ap - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	aq = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	if l3 == D {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u <= -1 {
		goto b
	}
	if u == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 69396
	at = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	if -1 < l2 {
		goto r
	}
	H = i + 8549
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	if -1 < l2 {
		goto t
	}
	I = i + 29282
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, i+107279, b)
	a = m.M
b:
	ao = m.G1
	Fn3061(m, ao+69384, 482, ao+1860)
	a = m.M
	o = 0
c:
	m.G0 = b + 32
	return o
j:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
v:
	ax = m.G5
	if k != ax {
		d = k
		goto d
	}
	O = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[97])))
	A = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[98])))
	az = *(*int32)(unsafe.Add(a, uint32(A)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, ay, A, az)
	a = m.M
	if l == 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		e = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
	e = l
k:
	aF = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[98])))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if T == 0 {
		goto x
	}
	aH = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	c = aH
y:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto z
	}
	if 1073741823 < q {
		goto l
	}
	U = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
A:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	r = m.Env.PyObject_VectorcallMethod(m, aK, b+24, int32(-2147483647), W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto f
	}
	B = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		Z = B
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y
B:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	aL = m.G5
	if r != 0 {
		goto C
	}
	f = aL
	g = 492
a:
	aj = m.G1
	Fn3061(m, aj+69384, g, aj+1860)
	a = m.M
	s = f
	n = 0
D:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t == 0 {
		o = n
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		o = n
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = n
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = j
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
	j = p
	goto e
E:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741824 <= L {
		j = y
		goto e
	}
	p = y
	z = L
	goto g
F:
	if h == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	switch l2 {
	case 0:
		goto G
	case 1:
		goto E
	default:
		goto q
	}
i:
	ar = m.G1
	as = Fn3150(m, l3, l1+l2<<2, b+24, b+20, l2, u, ar+69396)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if as < 0 {
		goto F
	}
	if h != 0 {
		k = h
		goto j
	}
	w = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if F < 1073741824 {
		p = w
		z = F
		goto g
	}
	j = w
	goto e
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	goto i
G:
	x = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if G < 1073741824 {
		p = x
		z = G
		goto g
	}
	j = x
	goto e
r:
	H = i + 7868
	goto s
t:
	I = i + 107899
	goto u
z:
	C = 492
	aR = m.G5
	if 1073741823 < q {
		f = aR
		g = C
		goto a
	}
	ai = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	aS = m.G5
	if ai != 0 {
		f = aS
		g = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aT = m.G5
	f = aT
	g = C
	goto a
d:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
I:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	af = m.Env.PyObject_VectorcallMethod(m, aQ, b+24, int32(-2147483647), ae)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if af == 0 {
		goto J
	}
	s = d
	n = af
	goto D
w:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto o
	}
	aA = m.G20
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.G5
	aD = m.Env.PyErr_GivenExceptionMatches(m, Q, aB)
	a = m.M
	if aD != 0 {
		goto K
	}
	f = aC
	g = 492
	goto a
o:
	aE = m.G5
	R = Fn3064(m, A)
	a = m.M
	if R != 0 {
		e = R
		goto k
	}
	f = aE
	g = 492
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
x:
	aI = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	c = aI
	goto y
C:
	aM = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ab {
		d = r
		goto d
	}
	aN = m.G5
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ac
	if ac != 0 {
		d = r
		goto d
	}
	aO = m.G5
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	d = r
	goto d
J:
	f = d
	g = 493
	goto a
}
func Fn3342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, ao, b, ap, y, z, J, aq, ar, f, q, as, at, au, r, K int32
	var c, av, L, N, O, s, aw, ax, ay, P, Q, t, az, aA, aB, d int32
	var aC, aD, A, aE, R, S, e, aF, aG, aH, aI, aJ, u, T, U, aK int32
	var h, B, V, C, W, X, Y, Z, i, aa, D, E, F, aL, aM, G int32
	var ab, aN, aO, j, aP, aQ, k, ac, v, ad, ae, af, ag, ah, aR, aS int32
	var w, aT, aU, l, H, ai, aj, n, ak, x, o, al, am, an, p int32
	var aV int64
	var g float64
	_, _ = au, ay
	I = 0
	ao = m.G0
	b = ao - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	ap = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	if l3 == I {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 60076
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107899
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, s+107279, b)
	a = m.M
b:
	an = m.G1
	Fn3230(m, an+60056, 21, an+1058)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
i:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		p = o
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		p = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = o
	goto d
t:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = m.G58
	if t == az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if aA&1 == 0 {
		goto c
	}
	aB = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[101])))
	aC = m.G5
	if d == aC {
		goto m
	}
	if c == d {
		goto a
	}
	aD = m.G25
	if t != aD {
		goto u
	}
	g = *(*float64)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(A) {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_lt(g, base.F64_convert_i32_s(aE*(1-A&3))) == 0 {
		goto a
	}
c:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	w = 29
	aT = m.G34
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	l = Fn3260(m, aU, b+60, -2147483647)
	a = m.M
	if l == ah {
		n = w
		goto e
	}
	H = 0
	Fn3266(m, l, H, H, H)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		n = w
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		n = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = w
e:
	ak = m.G1
	Fn3230(m, ak+60056, n, ak+1058)
	a = m.M
	x = 0
n:
	if c == 0 {
		p = x
		goto d
	}
	o = x
	goto i
w:
	if f == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	av = m.G5
	if c != av {
		goto t
	}
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		o = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	o = O
	goto i
k:
	if l2 != 1 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		c = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
	c = r
	goto f
l:
	aq = m.G1
	ar = Fn3343(m, l3, l1+l2<<2, b+56, b+52, l2, y, aq+60076)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ar < 0 {
		goto w
	}
	if l2 != 0 {
		c = f
		goto f
	}
	if f != 0 {
		c = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 60076
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107899
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, q+107279, b+32)
	a = m.M
	goto b
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto l
a:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		x = ae
		goto n
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	x = ag
	goto n
o:
	if ad != 0 {
		goto c
	}
	goto a
g:
	ad = int32(uint32(v) >> 31)
	goto o
j:
	if k == 0 {
		goto a
	}
	if h&2 != 0 {
		goto y
	}
	ac = k
z:
	v = ac
	goto g
A:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = aP - aQ
	goto j
p:
	n = 27
	goto e
h:
	if 0 <= j {
		ad = j
		goto o
	}
	goto p
m:
	aN = m.Env.PyObject_RichCompare(m, c, d, int32(0))
	a = m.M
	aO = Fn3344(m, aN)
	a = m.M
	j = aO
	goto h
u:
	aK = m.G27
	if t != aK {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != B {
		goto B
	}
	i = int32(uint32(h) >> 3)
C:
	if i == 0 {
		goto a
	}
	if i == 1 {
		goto A
	}
	aa = i<<2 + 8
	D = c + aa
	E = i
	F = d + aa
D:
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aL - aM
	if uint32(E) < 2 {
		k = G
		goto j
	}
	ab = -4
	if G == 0 {
		D = D + ab
		E = E + -1
		F = F + ab
		goto D
	}
	k = G
	goto j
v:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto E
	}
	if base.F64_lt(g, float64(0)) != 0 {
		goto c
	}
	goto a
E:
	R = A & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto F
	}
	if 1 < uint32(R) {
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto c
	}
G:
	S = 0
	e = m.Env.PyObject_RichCompare(m, c, d, S)
	a = m.M
	if e == S {
		goto p
	}
	aF = m.G26
	if e == aF {
		goto q
	}
	aG = m.G14
	if e == aG {
		goto q
	}
	aH = m.G5
	if e != aH {
		goto H
	}
q:
	aI = m.G26
	u = base.B2i32(e == aI)
I:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		j = u
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		j = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = u
	goto h
F:
	if R == 0 {
		goto c
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto G
H:
	aJ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	u = aJ
	goto I
B:
	V = 3
	C = h & V
	W = B & V
	if !(uint32(C) <= uint32(W)) {
		v = -1
		goto g
	}
	if !(uint32(W) <= uint32(C)) {
		v = 1
		goto g
	}
	X = 3
	Y = int32(uint32(h) >> (uint(X) % 32))
	Z = (Y - int32(uint32(B)>>(uint(X)%32))) * (1 - C)
	if Z != 0 {
		v = Z
		goto g
	}
	i = Y
	goto C
y:
	ac = 0 - k
	goto z
}
func Fn3861(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, s, b, c, t, u, i, v, w, x, y, j, k, z, A, d int32
	var B, l, C, n, D, o, p, E, F, e, G, H, I, J, f, q int32
	var r, g int32
	h = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if t == h {
		goto d
	}
	i = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G34
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 58699
f:
	m.Env.PyErr_SetString(m, y, i+j)
	a = m.M
	g = h
a:
	m.G0 = b + 16
	return g
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if k == 0 {
		goto g
	}
	z = m.G5
	A = Fn3828(m, c, k, z, b+8)
	a = m.M
	f = A
b:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 1 {
		goto h
	}
	g = r
	goto a
e:
	j = 58727
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[103])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn3827(m, d, D, b+12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o != 1 {
		goto k
	}
	e = p
c:
	if e != 0 {
		goto l
	}
	G = Fn3829(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn3830(m, c, I, b+8, 0)
	a = m.M
	f = J
	goto b
j:
	E = *(*int32)(unsafe.Add(a, uint32(l)+112))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	e = F
	goto c
k:
	Fn3834(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn3834(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn4318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, j, F, u, G, v, H, au, av, w, I, x, J int32
	var k, aw, ax, ay, az, aA, K, y, z, L, aB, N, O, A, e, f int32
	var aC, aD, aE, aF, P, Q, l, B, C, R, aG, S, T, n, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, D, aK, aa, aL, o, ab, ac, g int32
	var ad, ae, af, ag, ah, ai, d, p, aj, ak, q, al, am, h, r, aM int32
	var aN, aO, s, an, ao, t, ap, aq, ar, i int32
	var aP int64
	_, _, _ = ay, aH, aO
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aP = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	if l3 == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto j
	}
	F = l1 + l2<<2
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 12196
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29282
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, k+107279, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ar = m.G1
	Fn4167(m, ar+12176, 102, ar+843)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 12196
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29282
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, r+107279, b+32)
	a = m.M
	goto b
r:
	h = e + 2
	goto a
s:
	h = e + 3
	goto a
e:
	Q = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[106])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[107])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aG != 68 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[107]))) = T
	n = *(*int32)(unsafe.Add(a, uint32(S+947124+T<<2)+644))
	base.MemoryFill(m, n, int32(0), int32(68))
	aH = m.Env.PyObject_Init(m, n, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
v:
	aJ = m.G2
	D = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[108])))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	aL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[110])))
	o = Fn4298(m, aJ+2229, aK, c, aa, aa, aL)
	a = m.M
	if o == 0 {
		g = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = o
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = o
		ai = c
		goto m
	}
	d = o
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		i = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		i = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		A = l2
		goto w
	}
	y = l2
	z = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if aB == 0 {
		h = y
		goto a
	}
	N = y + 1
	O = L + -1
	if O != 0 {
		y = N
		z = z + 4
		L = O
		goto x
	}
	A = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = A
	f = b + 72 + A<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		h = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	h = e + 1
	goto a
o:
	az = m.G1
	aA = Fn4296(m, l3, F, b+56, b+72, l2, j, az+12196)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	au = m.G1
	av = Fn4296(m, l3, F, b+56, b+72, l2, j, au+12196)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn4167(m, ad+12176, 102, ad+843)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = g
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
	goto h
}
func Fn4460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, E, ar, v, w, F, x, G, as, at, H, au, k, I, y int32
	var av, l, aw, ax, ay, n, J, K, o, L, z, A, N, az, p, O int32
	var e, P, q, B, Q, aA, R, S, g, aB, f, aC, T, U, V, aD int32
	var aE, aF, r, W, X, Y, aG, Z, aa, ab, ac, c, ad, ae, aH, h int32
	var aI, aJ, aK, aL, aM, s, af, ag, C, ah, i, ai, D, aj, ak, d int32
	var t, al, am, u, an, ao, j int32
	var aN, ap int64
	_, _, _, _ = ay, aB, aC, aF
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	if l3 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 79963
	aC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = f + 7868
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto t
	}
	U = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto v
	}
	V = f + 29282
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, f+107279, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	Y = m.G1
	Fn4343(m, Y+79895, 86, Y+2051)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		j = d
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		j = d
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto c
h:
	ai = m.G1
	Fn4343(m, ai+79895, 86, ai+2051)
	a = m.M
	D = 0
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		d = D
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		d = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = D
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
y:
	aH = m.G2
	h = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	s = Fn4451(m, aI, aH+2333, aJ, c, aK, aL, aM)
	a = m.M
	if s == 0 {
		i = c
		goto h
	}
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
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = C
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		d = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
	d = s
	goto a
n:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+152))
	Z = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto l
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto h
d:
	P = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[114])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[115])))
	if Q < 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aA != 16 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[115]))) = S
	g = *(*int32)(unsafe.Add(a, uint32(R+948516+S<<2)+764))
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(g))) = ap
	aB = m.Env.PyObject_Init(m, g, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto l
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	as = m.G1
	at = Fn4449(m, l3, l1+l2<<2, b+56, b+72, l2, v, as+79963)
	a = m.M
	if at < 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H != 0 {
		y = H
		goto A
	}
	au = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[113])))
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	y = k
A:
	if l2 != 0 {
		e = y
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av != 0 {
		e = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 79963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107899
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+107279, b+32)
	a = m.M
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto j
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if z != 0 {
		e = z
		goto d
	}
	az = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[113])))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
	goto o
r:
	T = f + 8549
	goto s
t:
	U = 1
	goto u
v:
	V = f + 107899
	goto w
}
func Fn4467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ai, b, D, i, E, s, F, t, G, u, H, aj, ak, v, I int32
	var w, J, x, K, j, al, am, an, ao, ap, L, N, y, z, aq, A int32
	var B, d, e, ar, as, at, au, O, c, P, av, aw, ax, Q, ay, az int32
	var aA, R, aB, aC, aD, S, T, U, f, k, V, W, l, X, Y, n int32
	var Z, aa, g, o, aE, aF, aG, p, ab, ac, q, ad, ae, r, af, ag int32
	var ah, h int32
	var aH, aI int64
	_, _ = an, aG
	C = 0
	ai = m.G0
	b = ai - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == C {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto k
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 97211
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29282
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, j+107279, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ah = m.G1
	Fn4343(m, ah+97177, 138, ah+2051)
	a = m.M
	h = 0
e:
	m.G0 = b + 96
	return h
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 97211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29282
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+107279, b+32)
	a = m.M
	goto c
s:
	g = e + 2
	goto a
t:
	g = e + 3
	goto a
u:
	g = l2 + z
	goto a
b:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto h
	}
	P = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[123])))
	aw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[124])))
	ax = m.Env.PyDict_SetItem(m, c, av, aw)
	a = m.M
	if ax < 0 {
		goto n
	}
	Q = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[125])))
	az = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[126])))
	aA = m.Env.PyDict_SetItem(m, c, ay, az)
	a = m.M
	if aA < 0 {
		goto n
	}
	R = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[127])))
	aC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[128])))
	aD = m.Env.PyDict_SetItem(m, c, aB, aC)
	a = m.M
	if -1 < aD {
		f = c
		goto v
	}
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	U = m.G1
	Fn4343(m, U+97177, 143, U+2051)
	a = m.M
	f = 0
v:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 0 {
		h = f
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		h = f
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		h = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = f
	goto e
o:
	L = 3
	N = l2 & L
	if N == L {
		B = l2
		goto w
	}
	y = b + 80 + l2<<2
	z = 0
x:
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if aq == 0 {
		goto u
	}
	A = z + 1
	if N^A != 3 {
		y = y + 4
		z = A
		goto x
	}
	B = l2 + A
w:
	if uint32(l2) < 3 {
		goto b
	}
	d = b + 80 + B<<2
	e = B
y:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar == 0 {
		g = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if as != 0 {
		goto z
	}
	g = e + 1
	goto a
p:
	ao = m.G1
	ap = Fn4449(m, l3, E, b+64, b+80, l2, i, ao+97211)
	a = m.M
	if ap < 0 {
		goto c
	}
	goto o
k:
	if l2 != 3 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	aj = m.G1
	ak = Fn4449(m, l3, E, b+64, b+80, l2, i, aj+97211)
	a = m.M
	if ak < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto o
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto l
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto m
z:
	at = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if au == 0 {
		goto t
	}
	O = e + 4
	if O != 3 {
		d = d + 16
		e = O
		goto y
	}
	goto b
	goto b
}
func Fn5003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, al, b, am, x, y, B, an, ao, f, q, ap, aq, ar, r, C int32
	var h, as, D, at, E, au, s, av, aw, ax, F, G, ay, d, i, az int32
	var H, aA, I, aB, aC, e, J, K, L, t, N, aD, O, P, j, aE int32
	var aF, Q, R, S, T, g, U, aG, k, aH, aI, aJ, aK, aL, c, V int32
	var W, X, Y, aM, aN, z, l, Z, aa, ab, u, aO, aP, ac, ad, ae int32
	var n, o, af, ag, v, w, ah, ai, aj, p int32
	var aQ, ak int64
	_, _, _, _ = ar, ax, aE, aP
	A = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	am = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == A {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 76757
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107899
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, s+107279, b)
	a = m.M
a:
	aj = m.G1
	Fn4659(m, aj+76730, 940, aj+1823)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
h:
	i = 0
	if d == i {
		n = i
		o = i
		goto c
	}
	az = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[131])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if I == 0 {
		goto q
	}
	aB = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, H)
	a = m.M
	e = aB
r:
	if e != 0 {
		goto s
	}
	n = d
	o = 0
c:
	Fn4616(m, n)
	a = m.M
	Fn4616(m, o)
	a = m.M
	af = m.G1
	Fn4659(m, af+76730, 941, af+1823)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		p = i
		goto b
	}
	v = ag
	w = i
t:
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		p = w
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ai
	if ai != 0 {
		p = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = w
	goto b
u:
	ay = m.Env.PyObject_GetAttr(m, h, D)
	a = m.M
	d = ay
	goto h
v:
	if f == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	as = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[130])))
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if E == 0 {
		goto u
	}
	au = m.T0[E].(func(*base.Module, int32, int32) int32)(m, h, D)
	a = m.M
	d = au
	goto h
f:
	if l2 != 1 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	h = r
	goto d
g:
	an = m.G1
	ao = Fn4926(m, l3, l1+l2<<2, b+64, b+76, l2, x, an+76757)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao < 0 {
		goto v
	}
	if l2 != 0 {
		h = f
		goto d
	}
	if f != 0 {
		h = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 76757
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+107279, b+32)
	a = m.M
	goto a
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto g
q:
	aC = m.Env.PyObject_GetAttr(m, d, H)
	a = m.M
	e = aC
	goto r
s:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	L = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[132])))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[133])))
	if N < 1 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aD != 16 {
		goto j
	}
	O = m.G1
	P = N + -1
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[133]))) = P
	j = *(*int32)(unsafe.Add(a, uint32(O+950452+P<<2)+3680))
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(j))) = ak
	aE = m.Env.PyObject_Init(m, j, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	g = j
y:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
z:
	aG = m.G2
	k = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	c = Fn4943(m, aH, aG+2555, aI, g, aJ, aK, aL)
	a = m.M
	if c == 0 {
		l = g
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aN)
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	if aM != z {
		Fn4676(m, c)
		a = m.M
		n = c
		o = z
		goto c
	}
	u = 0
	aO = m.G5
	aP = Fn4679(m, c, aO, b+64, u)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac == u {
		n = c
		o = u
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	v = h
	w = ac
	goto t
e:
	Z = m.G1
	Fn4659(m, Z+36669, 941, Z+1823)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	n = 0
	o = e
	goto c
j:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+152))
	Q = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if Q != 0 {
		g = Q
		goto y
	}
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		l = R
		goto e
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	l = T
	goto e
}
func Fn5478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, aq, b, C, u, v, D, w, E, x, F, ar, as, G, at, h int32
	var H, i, au, y, av, j, I, z, A, J, B, K, aw, k, L, f int32
	var ax, N, O, ay, az, aA, c, aB, P, Q, d, aC, R, aD, aE, S int32
	var T, aF, U, aG, V, aH, aI, W, X, Y, Z, aa, ab, e, l, ac int32
	var ad, n, ae, af, o, ag, ah, ai, p, aJ, aK, aL, q, aj, ak, r int32
	var al, am, s, an, ao, ap, g int32
	var aM, aN int64
	_, _, _ = ax, aA, aL
	t = 0
	aq = m.G0
	b = aq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == t {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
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
		goto l
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 29282
	ax = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto r
	}
	N = f + 7868
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 2 {
		goto t
	}
	O = 3
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, f+107279, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ap = m.G1
	Fn5391(m, ap+86992, 9, ap+2585)
	a = m.M
	g = 0
c:
	m.G0 = b + 96
	return g
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29282
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, p+107279, b+32)
	a = m.M
	goto d
a:
	aB = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[142])))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aC)+76))
	if R == 0 {
		goto v
	}
	aD = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, d, P, Q)
	a = m.M
	S = aD
w:
	T = 0
	if T <= S {
		goto x
	}
	aa = 12
y:
	ab = m.G1
	Fn5391(m, ab+86992, aa, ab+2585)
	a = m.M
	e = T
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		g = e
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		g = e
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		g = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = e
	goto c
i:
	switch l2 + -2 {
	case 0:
		z = t
		goto o
	case 1:
		goto z
	default:
		goto q
	}
j:
	ar = m.G1
	as = Fn5479(m, l3, l1+l2<<2, b+64, b+80, l2, u, ar+87756)
	a = m.M
	if as < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G != 0 {
		i = G
		goto A
	}
	at = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[141])))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	i = h
A:
	if 1 < uint32(l2) {
		c = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if au == 0 {
		ai = l2
		goto m
	}
	y = l2 + 1
	if y == 2 {
		c = i
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+80+y<<2)))
	if av == 0 {
		ai = y
		goto m
	}
	c = i
	goto a
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	goto j
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto k
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto l
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	if z != 0 {
		c = z
		goto a
	}
	aw = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[141])))
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	c = k
	goto a
z:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	z = j
	goto o
r:
	N = f + 8549
	goto s
t:
	O = 2
	goto u
v:
	aE = m.Env.PyObject_SetAttr(m, d, P, Q)
	a = m.M
	S = aE
	goto w
x:
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[143])))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	if V == 0 {
		goto J
	}
	aH = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, d, U, c)
	a = m.M
	W = aH
K:
	if 0 <= W {
		goto L
	}
	aa = 13
	goto y
J:
	aI = m.Env.PyObject_SetAttr(m, d, U, c)
	a = m.M
	W = aI
	goto K
L:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		e = X
		goto n
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	e = Z
	goto n
}
func Fn5975(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, e, f, p, q, g, b, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, h, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var d, i, j, k, l, n int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = q
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(33))
	a = m.M
	if b == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[144])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[145])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[146])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	h = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	F = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	G = m.Env.PyDict_SetItem(m, b, E, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[149])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	L = m.Env.PyDict_SetItem(m, b, I, K)
	a = m.M
	if L < 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[150])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	R = m.Env.PyDict_SetItem(m, b, O, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[151])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	W = m.Env.PyDict_SetItem(m, b, T, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[152])))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	ab = m.Env.PyDict_SetItem(m, b, Y, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[153])))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	ag = m.Env.PyDict_SetItem(m, b, ad, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[154])))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+36))
	al = m.Env.PyDict_SetItem(m, b, ai, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[155])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[156])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[157])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[158])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[159])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[160])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[161])))
	aM = m.G5
	aN = m.Env.PyDict_SetItem(m, b, aL, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[162])))
	aQ = m.G5
	aR = m.Env.PyDict_SetItem(m, b, aP, aQ)
	a = m.M
	if aR < 0 {
		goto a
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[163])))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+40))
	aW = m.Env.PyDict_SetItem(m, b, aT, aV)
	a = m.M
	if aW < 0 {
		goto a
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[164])))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
	a1 = m.Env.PyDict_SetItem(m, b, aY, a0)
	a = m.M
	if a1 < 0 {
		goto a
	}
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[165])))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+48))
	a6 = m.Env.PyDict_SetItem(m, b, a3, a5)
	a = m.M
	if a6 < 0 {
		goto a
	}
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[166])))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+52))
	bb = m.Env.PyDict_SetItem(m, b, a8, ba)
	a = m.M
	if bb < 0 {
		goto a
	}
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[167])))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+56))
	bg = m.Env.PyDict_SetItem(m, b, bd, bf)
	a = m.M
	if bg < 0 {
		goto a
	}
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[168])))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+60))
	bl = m.Env.PyDict_SetItem(m, b, bi, bk)
	a = m.M
	if bl < 0 {
		goto a
	}
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[169])))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+64))
	bq = m.Env.PyDict_SetItem(m, b, bn, bp)
	a = m.M
	if bq < 0 {
		goto a
	}
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[170])))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+68))
	bv = m.Env.PyDict_SetItem(m, b, bs, bu)
	a = m.M
	if bv < 0 {
		goto a
	}
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[171])))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+72))
	bA = m.Env.PyDict_SetItem(m, b, bx, bz)
	a = m.M
	if bA < 0 {
		goto a
	}
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[172])))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+76))
	bF = m.Env.PyDict_SetItem(m, b, bC, bE)
	a = m.M
	if bF < 0 {
		goto a
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[173])))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+80))
	bK = m.Env.PyDict_SetItem(m, b, bH, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[174])))
	bN = m.G5
	bO = m.Env.PyDict_SetItem(m, b, bM, bN)
	a = m.M
	if bO < 0 {
		goto a
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[175])))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+84))
	bT = m.Env.PyDict_SetItem(m, b, bQ, bS)
	a = m.M
	if bT < 0 {
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[176])))
	bW = m.G26
	bX = m.Env.PyDict_SetItem(m, b, bV, bW)
	a = m.M
	if bX < 0 {
		goto a
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[177])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+88))
	b2 = m.Env.PyDict_SetItem(m, b, bZ, b1)
	a = m.M
	if b2 < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	n = m.G1
	Fn5981(m, n+88390, 500, n+1665)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, an, b, f, ao, ap, v, aq, ar, as, at, w, q, au, x, av int32
	var aw, d, l, ax, ay, az, aA, y, z, A, B, g, C, D, aB, aC int32
	var i, E, F, G, H, I, J, r, K, L, n, N, O, P, Q, R int32
	var aD, S, s, aE, T, aF, aG, aH, aI, U, e, V, o, W, h, aJ int32
	var aK, aL, j, X, Y, aM, aN, aO, k, Z, aa, ab, ac, ad, ae, af int32
	var ag, p, ah, ai, t, aj, ak, c, aP, al, aQ, am int32
	u = 0
	an = m.G0
	b = an - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ao {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
		am = u
	}
u:
	m.G0 = b + 16
	return am
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = aQ
	goto u
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto c
a:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aP == 0 {
		goto b
	}
	Fn6696(m, 0)
	a = m.M
	al = m.G1
	Fn6255(m, al+68103, c, al+2714)
	a = m.M
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		h = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		h = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
	h = o
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	j = m.Env.PyObject_VectorcallMethod(m, aL, b, int32(-2147483646), int32(0))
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
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if j == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	k = m.Env.PyObject_VectorcallMethod(m, aO, b, int32(-2147483645), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	ad = 2317
	if k == 0 {
		c = ad
		goto a
	}
	ae = Fn6701(m, l0, k, b+12)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if ae == 1 {
		goto w
	}
	if ae != 0 {
		c = ad
		goto a
	}
	goto b
l:
	aD = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[178])))
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	if T == 0 {
		goto x
	}
	aF = m.G26
	aG = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, s, S, aF)
	a = m.M
	U = aG
y:
	if 0 <= U {
		goto f
	}
	c = 2316
	goto a
z:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		c = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
t:
	if l2 != 0 {
		goto A
	}
	c = 2317
	goto a
s:
	if l2 != 0 {
		goto l
	}
	c = 2315
	goto a
r:
	ap = m.G5
	if l2 == ap {
		goto B
	}
	v = 2313
	if l2 == 0 {
		c = v
		goto a
	}
	aq = m.G1
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+68829)
	a = m.M
	c = v
	goto a
B:
	at = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[178])))
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(q)+4))
	x = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if x == 0 {
		goto C
	}
	av = m.T0[x].(func(*base.Module, int32, int32) int32)(m, q, w)
	a = m.M
	d = av
D:
	l = 2314
	if d == 0 {
		c = l
		goto a
	}
	ax = m.G26
	if d == ax {
		goto m
	}
	ay = m.G14
	if d == ay {
		goto m
	}
	az = m.G5
	if d != az {
		goto E
	}
m:
	aA = m.G26
	z = base.B2i32(d == aA)
F:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto n
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if z != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
G:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	i = m.Env.PyObject_VectorcallMethod(m, aC, b, int32(-2147483647), D)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto o
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	G = 2315
	if i == 0 {
		c = G
		goto a
	}
	H = Fn6701(m, l0, i, b+12)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto p
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if H == 1 {
		goto H
	}
	if H != 0 {
		c = G
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		goto q
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto l
C:
	aw = m.Env.PyObject_GetAttr(m, q, w)
	a = m.M
	d = aw
	goto D
E:
	y = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if y < 0 {
		goto z
	}
	z = y
	goto F
H:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
A:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
x:
	aH = m.G26
	aI = m.Env.PyObject_SetAttr(m, s, S, aH)
	a = m.M
	U = aI
	goto y
v:
	t = 2317
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		c = t
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = t
	goto a
w:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
}
func Fn7674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, al, b, am, r, s, w, an, ao, h, k, ap, aq, ar, l, x int32
	var i, as, y, at, z, au, n, av, aw, ax, A, B, ay, c, az, C int32
	var aA, D, aB, aC, E, aD, F, G, f, H, I, aE, J, aF, K, aG int32
	var aH, d, o, L, aI, N, aJ, O, aK, aL, P, aM, Q, R, e, S int32
	var T, U, V, aN, aO, W, X, t, Y, Z, aa, ab, ac, aP, aQ, aR int32
	var g, ad, ae, af, ag, u, ah, p, q, ai, aj, ak, j int32
	var aS int64
	_, _ = ar, ax
	v = 0
	al = m.G0
	b = al - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	am = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == v {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 26156
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107899
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+107279, b)
	a = m.M
a:
	ak = m.G1
	Fn7625(m, ak+26144, 159, ak+2777)
	a = m.M
	j = 0
d:
	m.G0 = b + 64
	return j
i:
	if c == 0 {
		goto b
	}
	az = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[184])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if D == 0 {
		goto q
	}
	aB = m.G1
	aC = m.Env.Py_EnterRecursiveCall(m, aB+14230)
	a = m.M
	if aC != 0 {
		g = c
		goto c
	}
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, c, C, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if E != 0 {
		f = E
		goto j
	}
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD != 0 {
		g = c
		goto c
	}
	ac = c
r:
	aP = m.G1
	aQ = m.G24
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+53532)
	a = m.M
	g = ac
c:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto b
	}
	af = g
s:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
b:
	ag = m.G1
	Fn7625(m, ag+26144, 162, ag+2777)
	a = m.M
	u = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah == u {
		j = u
		goto d
	}
	p = ah
	q = u
t:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		j = q
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		j = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
	goto d
u:
	ay = m.Env.PyObject_GetAttr(m, i, y)
	a = m.M
	c = ay
	goto i
v:
	if h == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	as = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[183])))
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	z = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if z == 0 {
		goto u
	}
	au = m.T0[z].(func(*base.Module, int32, int32) int32)(m, i, y)
	a = m.M
	c = au
	goto i
g:
	if l2 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	i = l
	goto e
h:
	an = m.G1
	ao = Fn7665(m, l3, l1+l2<<2, b+56, b+52, l2, r, an+26156)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao < 0 {
		goto v
	}
	if l2 != 0 {
		i = h
		goto e
	}
	if h != 0 {
		i = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 26156
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+107279, b+32)
	a = m.M
	goto a
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto h
j:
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
k:
	aE = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[183])))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if K == 0 {
		goto y
	}
	aG = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	d = aG
z:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto A
	}
	if 1073741823 < o {
		goto l
	}
	L = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aI = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[185])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	if O == 0 {
		goto B
	}
	aK = m.G1
	aL = m.Env.Py_EnterRecursiveCall(m, aK+14230)
	a = m.M
	if aL != 0 {
		g = d
		goto c
	}
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, d, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P != 0 {
		e = P
		goto m
	}
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		ac = d
		goto r
	}
	g = d
	goto c
q:
	F = 0
	G = m.Env.PyObject_Call(m, c, C, F)
	a = m.M
	if G == F {
		g = c
		goto c
	}
	f = G
	goto j
y:
	aH = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	d = aH
	goto z
A:
	if 1073741823 < o {
		goto b
	}
	ab = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto b
	}
	af = f
	goto s
m:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
C:
	V = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	W = m.Env.PyObject_VectorcallMethod(m, aO, b+56, int32(-2147483646), int32(0))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto f
	}
	t = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		Z = t
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y
D:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if W == 0 {
		goto b
	}
	p = i
	q = W
	goto t
B:
	Q = 0
	R = m.Env.PyObject_Call(m, d, N, Q)
	a = m.M
	if R == Q {
		g = d
		goto c
	}
	e = R
	goto m
}
func Fn8903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, an, b, ao, t, u, C, ap, aq, f, k, ar, as, at, l, D int32
	var c, E, au, v, av, j, F, n, aw, ax, ay, G, H, I, az, aA int32
	var aB, J, K, e, aC, L, o, N, p, O, aD, P, aE, Q, aF, aG int32
	var d, aH, R, aI, S, aJ, aK, g, aL, aM, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, h, ai, aj, ak, aN, w, q int32
	var al, x, y, r, aO, s, z, A, am, i int32
	var aP int64
	_, _ = at, ay
	B = 0
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ao = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	if l3 == B {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 82082
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107899
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+107279, b)
	a = m.M
a:
	K = m.G1
	Fn8677(m, K+82063, 1070, K+1614)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
j:
	if 1073741823 < z {
		i = s
		goto c
	}
	am = z + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = am
	if am != 0 {
		i = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	i = s
	goto c
d:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	s = y
	z = aO
	A = r
	goto j
e:
	al = m.G1
	Fn8677(m, al+82063, w, al+1614)
	a = m.M
	x = 0
	if q == x {
		i = x
		goto c
	}
	y = x
	r = q
	goto d
f:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = Fn8904(m, aC, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if L < 0 {
		goto u
	}
	if 1073741823 < o {
		goto k
	}
	N = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if L == 0 {
		goto v
	}
	if p <= 1073741823 {
		goto w
	}
	i = c
	goto c
x:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto l
	}
	az = m.G20
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, I, aA)
	a = m.M
	if aB != 0 {
		goto y
	}
	w = 1071
	q = c
	goto e
z:
	if f == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	E = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[189])))
	v = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[190])))
	av = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, au, v, av)
	a = m.M
	if j == 0 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = F + 1
	e = j
	goto f
h:
	if l2 != 1 {
		goto t
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	c = l
	goto g
i:
	ap = m.G1
	aq = Fn8778(m, l3, l1+l2<<2, b+64, b+60, l2, t, ap+82082)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq < 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 82082
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107899
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, k+107279, b+32)
	a = m.M
	goto a
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto i
l:
	J = Fn8673(m, v)
	a = m.M
	if J != 0 {
		e = J
		goto f
	}
	w = 1071
	q = c
	goto e
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	w = aj
	q = aN
	goto e
b:
	ai = m.G1
	Fn8677(m, ai+82063, h, ai+1614)
	a = m.M
	y = 0
	r = c
	goto d
C:
	ag = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	ah = 1071
	if ag == 0 {
		aj = ah
		ak = e
		goto m
	}
	h = ah
	goto b
n:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ac = 1073
	if d == 0 {
		h = ac
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		h = ac
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	af = 1073
	if ae != 0 {
		h = af
		goto b
	}
	aj = af
	ak = d
	goto m
u:
	if o <= 1073741823 {
		goto C
	}
	h = 1071
	goto b
v:
	if 1073741823 < p {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
D:
	aD = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[191])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if Q == 0 {
		goto E
	}
	aF = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	d = aF
F:
	if d == 0 {
		goto n
	}
	aH = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[192])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if S == 0 {
		goto G
	}
	aJ = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	g = aJ
H:
	if g == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	T = m.Env.PyObject_VectorcallMethod(m, aM, b+64, int32(-2147483645), int32(0))
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto q
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto r
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if T != 0 {
		y = T
		r = c
		goto d
	}
	h = 1073
	goto b
w:
	O = p + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	s = c
	z = O
	A = c
	goto j
E:
	aG = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	d = aG
	goto F
G:
	aK = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	g = aK
	goto H
}
func Fn9194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ao, b, ap, w, x, E, y, aq, ar, g, o, as, at, au, p int32
	var F, i, G, q, H, av, I, J, j, aw, r, ax, ay, az, K, L int32
	var aA, N, O, P, Q, R, S, d, T, k, aB, aC, aD, aE, c, z int32
	var A, U, aF, V, B, aG, W, aH, aI, e, s, aJ, X, aK, Y, aL int32
	var aM, Z, t, aa, aN, ab, ac, aO, ad, aP, aQ, ae, af, ag, ah, l int32
	var ai, aR, u, C, aj, f, h, ak, al, v, am, an, n int32
	var aS int64
	_, _, _ = au, aw, az
	D = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	ap = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	if l3 == D {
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 75597
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107899
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, r+107279, b)
	a = m.M
a:
	S = m.G1
	Fn8953(m, S+75573, 453, S+1770)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
b:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		n = f
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		n = f
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		n = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = f
	goto c
o:
	aF = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[201])))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if W == 0 {
		goto p
	}
	aH = m.T0[W].(func(*base.Module, int32, int32) int32)(m, B, V)
	a = m.M
	e = aH
q:
	s = 468
	if e == 0 {
		l = s
		goto d
	}
	aJ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[201])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aK)+76))
	if Y == 0 {
		goto r
	}
	aL = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, X, e)
	a = m.M
	Z = aL
s:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z < 0 {
		goto t
	}
	if 1073741823 < t {
		goto j
	}
	aa = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aN = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[202])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if ad == 0 {
		goto u
	}
	aP = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, ac)
	a = m.M
	ae = aP
v:
	if 0 <= ae {
		goto w
	}
	l = 469
d:
	ai = m.G1
	Fn8953(m, ai+75573, l, ai+1770)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 0
	C = aR
x:
	if 1073741823 < C {
		f = u
		h = d
		goto b
	}
	aj = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		f = u
		h = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = u
	h = d
	goto b
e:
	U = m.G1
	Fn8953(m, U+75573, z, U+1770)
	a = m.M
	f = 0
	h = A
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
y:
	k = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[197])))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[198])))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[199])))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[200])))
	c = Fn8937(m, k+860124, 0, aB, d, aC, aD, aE)
	a = m.M
	if c != 0 {
		goto o
	}
	z = 454
	A = d
	goto e
l:
	aA = *(*int32)(unsafe.Add(a, uint32(q)+152))
	N = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if N != 0 {
		d = N
		goto k
	}
	O = 453
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		z = O
		A = P
		goto e
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	z = O
	A = R
	goto e
z:
	if g == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[195])))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[196])))
	if H < 1 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if av != 12 {
		goto l
	}
	I = m.G1
	J = H + -1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[196]))) = J
	j = *(*int32)(unsafe.Add(a, uint32(I+991316+J<<2)+2652))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	aw = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	d = j
	goto k
g:
	if l2 != 1 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	i = p
	goto f
h:
	y = 0
	aq = m.G1
	ar = Fn9114(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, aq+75597, y)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar < y {
		goto z
	}
	if l2 != 0 {
		i = g
		goto f
	}
	if g != 0 {
		i = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 75597
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107899
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+107279, b+32)
	a = m.M
	goto a
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto h
p:
	aI = m.Env.PyObject_GetAttr(m, B, V)
	a = m.M
	e = aI
	goto q
r:
	aM = m.Env.PyObject_SetAttr(m, c, X, e)
	a = m.M
	Z = aM
	goto s
t:
	if 1073741823 < t {
		l = s
		goto d
	}
	ah = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		l = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = s
	goto d
u:
	aQ = m.Env.PyObject_SetAttr(m, c, ab, ac)
	a = m.M
	ae = aQ
	goto v
w:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(af <= 1073741823) {
		f = c
		h = d
		goto b
	}
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	u = c
	C = ag
	goto x
}
func Fn9522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, C, at, u, v, D, w, E, au, av, F, aw, G, ax, H int32
	var x, ay, k, az, aA, aB, l, I, J, n, K, y, z, L, aC, N int32
	var aD, O, f, P, o, A, Q, aE, R, S, e, aF, g, aG, T, U int32
	var V, aH, aI, aJ, p, W, X, Y, aK, Z, aa, ab, ac, c, B, ad int32
	var ae, af, aL, h, aM, aN, aO, aP, aQ, q, ag, ah, i, ai, aj, ak int32
	var al, am, an, d, r, ao, ap, s, aq, ar, j int32
	var aR, t int64
	_, _, _, _ = aB, aF, aG, aJ
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aR = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 60739
	aG = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = g + 7868
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto t
	}
	U = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto v
	}
	V = g + 29282
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, g+107279, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	Y = m.G1
	Fn9297(m, Y+60702, 486, Y+3054)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		j = d
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		j = d
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	d = an
	goto a
h:
	ai = m.G1
	Fn9297(m, ai+60702, 486, ai+3054)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		d = 0
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	al = 0
	if ak != 0 {
		d = al
		goto a
	}
	am = i
	an = al
	goto l
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
z:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	q = Fn9460(m, aM, aL+5354, aN, c, aO, aP, aQ)
	a = m.M
	if q == 0 {
		i = c
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		d = q
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah == 0 {
		am = c
		an = q
		goto l
	}
	d = q
	goto a
n:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	Z = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto m
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto h
d:
	P = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[205])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[206])))
	if Q < 1 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aE != 32 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[206]))) = S
	e = *(*int32)(unsafe.Add(a, uint32(R+994404+S<<2)+1880))
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	aF = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto m
i:
	switch l2 + -1 {
	case 0:
		y = 0
		goto o
	case 1:
		goto A
	default:
		goto q
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	au = m.G1
	av = Fn9448(m, l3, l1+l2<<2, b+56, b+72, l2, u, au+60739)
	a = m.M
	if av < 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		x = F
		goto B
	}
	aw = m.G14
	G = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < G {
		goto C
	}
	ax = m.G14
	*(*int32)(unsafe.Add(a, uint32(ax))) = G + 1
C:
	H = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	x = H
B:
	if l2 != 0 {
		f = x
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay != 0 {
		f = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 60739
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107899
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+107279, b+32)
	a = m.M
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	goto j
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if y != 0 {
		f = y
		goto d
	}
	aC = m.G14
	N = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < N {
		goto G
	}
	aD = m.G14
	*(*int32)(unsafe.Add(a, uint32(aD))) = N + 1
G:
	O = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	f = O
	goto d
A:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = n
	goto o
r:
	T = g + 8549
	goto s
t:
	U = 1
	goto u
v:
	V = g + 107899
	goto w
}
func Fn9900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, ap, b, aq, A, B, I, ar, as, g, q, at, au, av, r, J int32
	var h, K, s, L, aw, N, O, k, ax, t, ay, az, aA, P, Q, aB int32
	var R, S, T, U, V, W, c, X, i, l, Y, aC, aD, aE, aF, C int32
	var Z, aG, j, n, aH, aI, aJ, D, u, E, aa, ab, ac, ad, aK, v int32
	var aL, F, ae, af, aM, w, aN, G, ag, ah, ai, aj, d, o, x, y int32
	var ak, e, f, al, am, z, an, ao, p int32
	var aO int64
	_, _, _ = av, ax, aA
	H = 0
	ap = m.G0
	b = ap - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	aq = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == H {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 37509
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 107899
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, t+107279, b)
	a = m.M
b:
	W = m.G1
	Fn9793(m, W+37504, 39, W+3039)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
a:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		p = e
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		p = e
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ao
	if ao != 0 {
		p = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = e
	goto c
d:
	ak = m.G1
	Fn9793(m, ak+37504, x, ak+3039)
	a = m.M
	e = 0
	f = y
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		Y = h
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if l < 1073741824 {
		goto s
	}
	Y = i
r:
	aC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+64))
	if aD != 0 {
		goto l
	}
t:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	if n < 1073741824 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	u = aI
e:
	E = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[215])))
	ab = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[216])))
	ac = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[217])))
	if u&268435456 == 0 {
		goto v
	}
	ad = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[220])))
	v = Fn9800(m, ad+870808, ac, c, ab, aa, aK)
	a = m.M
	if v != 0 {
		goto w
	}
	x = 43
	y = c
	goto d
m:
	aB = *(*int32)(unsafe.Add(a, uint32(s)+152))
	R = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if R != 0 {
		c = R
		goto k
	}
	S = 39
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		x = S
		y = T
		goto d
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	x = S
	y = V
	goto d
x:
	if g == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	K = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[213])))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[214])))
	if L < 1 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aw != 12 {
		goto m
	}
	N = m.G1
	O = L + -1
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[214]))) = O
	k = *(*int32)(unsafe.Add(a, uint32(N+997956+O<<2)+884))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	ax = m.Env.PyObject_Init(m, k, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	c = k
	goto k
h:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	h = r
	goto f
i:
	ar = m.G1
	as = Fn9895(m, l3, l1+l2<<2, b+64, b+76, l2, A, ar+37509)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if as < 0 {
		goto x
	}
	if l2 != 0 {
		h = g
		goto f
	}
	if g != 0 {
		h = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 37509
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107899
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+107279, b+32)
	a = m.M
	goto b
p:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto i
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		e = C
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = aG
	f = c
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = l + 1
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+64))
	if l == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	if l != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if aF == 0 {
		goto t
	}
	goto l
u:
	*(*int32)(unsafe.Add(a, uint32(j))) = n + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aJ)+84))
	if n == 1073741823 {
		u = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	if n != 0 {
		u = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	u = D
	goto e
g:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= o {
		e = d
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		e = d
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		e = d
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = d
	f = c
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj + 1
	d = ah
	goto g
v:
	af = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[218])))
	w = Fn9800(m, af+870824, ac, c, ab, aa, aM)
	a = m.M
	if w != 0 {
		goto A
	}
	x = 47
	y = c
	goto d
w:
	aL = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = F
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if ae < 1073741824 {
		ah = v
		ai = F
		aj = ae
		goto o
	}
	d = v
	goto g
A:
	aN = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = G
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		d = w
		goto g
	}
	ah = w
	ai = G
	aj = ag
	goto o
}
func Fn10348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, B, ak, k, C, s, D, t, E, u, al, am, v, F, w int32
	var G, l, an, ao, ap, x, aq, ar, H, y, z, I, as, J, K, A int32
	var e, f, at, au, av, aw, L, ax, N, d, g, ay, O, az, aA, c int32
	var aB, aC, P, n, Q, aD, aE, aF, R, o, S, T, aG, U, V, W int32
	var X, Y, Z, h, aa, ab, ac, ad, i, p, aH, aI, aJ, q, ae, af int32
	var r, ag, ah, ai, j int32
	var aK int64
	_, _ = ap, aJ
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aK = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 7598
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+107279, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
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
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ai = m.G1
	Fn10121(m, ai+7571, 1126, ai+1036)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 7598
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29282
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+107279, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
e:
	ax = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[223])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if O == 0 {
		goto u
	}
	az = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, N)
	a = m.M
	c = az
v:
	if c == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G11
	if aB != aC {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P <= n {
		goto k
	}
	if n <= P>>1 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aD+n<<2))) = d
f:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto m
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if d == 0 {
		j = h
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		j = h
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto d
o:
	H = (2 - l2) & 3
	if H == 0 {
		A = l2
		goto y
	}
	y = l2
	z = b + 72 + l2<<2
	I = H
z:
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if as == 0 {
		i = y
		goto a
	}
	J = y + 1
	K = I + -1
	if K != 0 {
		y = J
		z = z + 4
		I = K
		goto z
	}
	A = J
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = A
	f = b + 72 + A<<2
A:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		i = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	x = 0
	aq = m.G1
	ar = Fn10222(m, l3, C, b+56, x, b+72, l2, k, aq+7598, x)
	a = m.M
	if ar < x {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = 0
	al = m.G1
	am = Fn10222(m, l3, C, b+56, u, b+72, l2, k, al+7598, u)
	a = m.M
	if am < u {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
B:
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
		goto A
	}
	goto e
u:
	aA = m.Env.PyObject_GetAttr(m, g, N)
	a = m.M
	c = aA
	goto v
h:
	Fn10088(m, c)
	a = m.M
	U = m.G1
	Fn10121(m, U+7571, 1131, U+1036)
	a = m.M
	h = 0
	goto m
k:
	aG = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aG {
		goto f
	}
	goto h
w:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	R = 0
	o = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), R)
	a = m.M
	if o == R {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
}
func Fn10368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, E, ao, l, F, t, G, u, H, v, ap, aq, w, I, x int32
	var J, n, ar, as, at, y, au, av, K, z, A, L, aw, N, O, B int32
	var g, h, ax, ay, az, aA, P, d, c, e, Q, aB, R, aC, S, aD int32
	var aE, T, o, U, aF, V, aG, W, aH, aI, X, Y, Z, aa, C, ab int32
	var p, ac, ad, D, i, ae, af, f, ag, ah, j, q, aJ, aK, aL, r int32
	var ai, aj, s, ak, al, am, k int32
	var aM int64
	_, _ = at, aL
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	aM = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+107279, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	am = m.G1
	Fn10121(m, am+86253, 1560, am+1036)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+107279, b+32)
	a = m.M
	goto b
q:
	j = g + 2
	goto a
r:
	j = g + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if e == 0 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
t:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	aB = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[227])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aC)+76))
	if S == 0 {
		goto u
	}
	aD = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, c, R, e)
	a = m.M
	T = aD
v:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if T < 0 {
		goto w
	}
	if 1073741823 < o {
		goto l
	}
	U = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aF = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[228])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	if W == 0 {
		goto x
	}
	aH = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, d)
	a = m.M
	X = aH
y:
	if 0 <= X {
		goto z
	}
	p = 1562
g:
	ac = m.G1
	Fn10121(m, ac+86253, p, ac+1036)
	a = m.M
	i = 0
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		f = i
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		f = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = i
i:
	if d == 0 {
		k = f
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		k = f
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = f
	goto d
m:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto A
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
B:
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if aw == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto B
	}
	B = N
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = B
	h = b + 72 + B<<2
C:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if ax == 0 {
		j = g
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ay != 0 {
		goto D
	}
	j = g + 1
	goto a
n:
	y = 0
	au = m.G1
	av = Fn10222(m, l3, F, b+56, y, b+72, l2, l, au+87756, y)
	a = m.M
	if av < y {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = 0
	ap = m.G1
	aq = Fn10222(m, l3, F, b+56, v, b+72, l2, l, ap+87756, v)
	a = m.M
	if aq < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto k
D:
	az = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if az == 0 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aA == 0 {
		goto r
	}
	P = g + 4
	if P != 2 {
		g = P
		h = h + 16
		goto C
	}
	goto e
s:
	ad = m.G1
	Fn10121(m, ad+86253, 1561, ad+1036)
	a = m.M
	D = 0
	if c == D {
		f = D
		goto i
	}
	i = D
	goto h
u:
	aE = m.Env.PyObject_SetAttr(m, c, R, e)
	a = m.M
	T = aE
	goto v
w:
	C = 1561
	if 1073741823 < o {
		p = C
		goto g
	}
	ab = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		p = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = C
	goto g
x:
	aI = m.Env.PyObject_SetAttr(m, c, V, d)
	a = m.M
	X = aI
	goto y
z:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
}
func Fn10780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, z, ak, k, A, r, B, s, C, al, am, t, D, u, E int32
	var l, an, ao, ap, aq, ar, F, v, w, G, as, H, I, x, e, f int32
	var at, au, av, aw, J, g, c, K, ax, ay, h, L, N, O, az, P int32
	var Q, R, S, T, U, aA, aB, V, W, X, Y, aC, n, y, Z, d int32
	var aa, ab, ac, ad, i, o, aD, aE, aF, p, ae, af, q, ag, ah, ai int32
	var j int32
	var aG int64
	_, _ = ap, aF
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	aG = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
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
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 74190
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+107279, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ai = m.G1
	Fn10711(m, ai+74123, 119, ai+3015)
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
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 74190
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29282
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+107279, b+32)
	a = m.M
	goto b
q:
	i = e + 2
	goto a
r:
	i = e + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, ay, b+64, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if h != 0 {
		goto t
	}
	O = m.G1
	Fn10711(m, O+74123, 127, O+3015)
	a = m.M
	d = 0
f:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if g == 0 {
		j = d
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		j = d
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = d
	goto d
l:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto u
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
v:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto v
	}
	x = H
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = x
	f = b + 56 + x<<2
w:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		i = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto x
	}
	i = e + 1
	goto a
n:
	aq = m.G1
	ar = Fn10767(m, l3, A, b+64, b+56, l2, k, aq+74190)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	al = m.G1
	am = Fn10767(m, l3, A, b+64, b+56, l2, k, al+74190)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
x:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if av == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aw == 0 {
		goto r
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto w
	}
	goto e
t:
	az = m.G5
	if h != az {
		goto C
	}
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		d = P
		goto f
	}
	R = m.G5
	S = Q + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	n = R
	y = S
D:
	if 1073741823 < y {
		d = n
		goto f
	}
	Z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		d = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = n
	goto f
C:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	U = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	V = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483644), int32(0))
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
	if V != 0 {
		goto F
	}
	Y = m.G1
	Fn10711(m, Y+74123, 130, Y+3015)
	a = m.M
F:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	n = V
	y = aC
	goto D
}
func Fn11028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aj, b, ak, r, s, z, t, al, am, g, n, an, ao, ap, o int32
	var A, i, aq, B, ar, C, as, p, at, au, av, D, E, aw, c, F int32
	var ax, ay, G, az, u, H, I, v, aA, aB, aC, aD, J, aE, aF, aG int32
	var w, K, L, x, j, N, O, d, P, Q, aH, R, h, aI, aJ, S int32
	var T, U, V, W, X, aK, Y, aL, aM, aN, Z, aa, ab, ac, e, k int32
	var ad, ae, af, f, q, ag, ah, ai, l int32
	var aO int64
	_, _, _, _, _ = ap, av, aD, aG, aN
	y = 0
	aj = m.G0
	b = aj - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y
	ak = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	if l3 == y {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p + 70737
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p + 107899
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+107279, b+48)
	a = m.M
b:
	ai = m.G1
	Fn10833(m, ai+70608, 65, ai+3421)
	a = m.M
	l = 0
c:
	m.G0 = b + 128
	return l
j:
	if c == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G13
	if F == ax {
		goto t
	}
	ay = m.G11
	if F != ay {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G != 1 {
		v = G
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(az)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if H <= 1073741823 {
		L = H
		x = u
		goto l
	}
	j = u
m:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		e = j
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == 0 {
		U = j
		V = c
		goto n
	}
	e = j
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= k {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	if k == 1073741823 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		f = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if q == 0 {
		l = f
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		l = f
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		l = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = f
	goto c
v:
	aw = m.Env.PyObject_GetAttr(m, i, B)
	a = m.M
	c = aw
	goto j
w:
	if g == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	aq = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[235])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if C == 0 {
		goto v
	}
	as = m.T0[C].(func(*base.Module, int32, int32) int32)(m, i, B)
	a = m.M
	c = as
	goto j
h:
	if l2 != 1 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	i = o
	goto g
i:
	t = 0
	al = m.G1
	am = Fn11022(m, l3, l1+l2<<2, b+112, t, b+124, l2, r, al+70737, t)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if am < t {
		goto w
	}
	if l2 != 0 {
		i = g
		goto g
	}
	if g != 0 {
		i = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n + 70737
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n + 107899
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+107279, b+80)
	a = m.M
	goto b
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	goto i
a:
	af = m.G1
	Fn10833(m, af+70608, 67, af+3421)
	a = m.M
	f = 0
	goto e
f:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
z:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
A:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aK = Fn11030(m)
	a = m.M
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 29282
	aL = m.G34
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, Y+56102, b+32)
	a = m.M
	goto a
n:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	e = U
	goto d
u:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto q
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	h = m.T0[R].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if h == 0 {
		goto A
	}
	aI = m.T0[R].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aJ = Fn11029(m, aI, 1)
	a = m.M
	if aJ < 0 {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		e = h
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		e = h
		goto d
	}
	U = h
	V = d
	goto n
l:
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
	j = x
	goto m
B:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741824 <= K {
		j = w
		goto m
	}
	L = K
	x = w
	goto l
k:
	if v < 2 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	aA = m.G1
	aB = m.G34
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, aA+107363, b)
	a = m.M
	goto f
t:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I == 1 {
		goto B
	}
	v = I
	goto k
C:
	if v < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 29282
	aE = m.G34
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, J+56102, b+16)
	a = m.M
	goto f
}
func Fn11036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, C, as, u, v, D, w, E, x, at, au, F, av, G, aw int32
	var H, y, ax, l, ay, az, aA, n, I, J, o, K, z, A, L, aB int32
	var N, aC, O, f, P, p, B, Q, aD, R, S, c, aE, g, aF, T int32
	var U, V, aG, aH, aI, q, W, X, Y, aJ, Z, aa, ab, ac, d, ad int32
	var ae, aK, h, aL, aM, aN, aO, aP, r, af, ag, i, ah, ai, aj, ak int32
	var al, am, e, s, an, ao, t, ap, aq, j int32
	var aQ, k int64
	_, _, _, _ = aA, aE, aF, aI
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aQ = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 79963
	aF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = g + 7868
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto t
	}
	U = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto v
	}
	V = g + 29282
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, g+107279, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	Y = m.G1
	Fn10833(m, Y+79934, 124, Y+3421)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		j = e
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		j = e
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = e
	goto c
l:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	e = am
	goto a
h:
	ah = m.G1
	Fn10833(m, ah+79934, 124, ah+3421)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		e = 0
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	ak = 0
	if aj != 0 {
		e = ak
		goto a
	}
	al = i
	am = ak
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
y:
	aK = m.G2
	h = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[241])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[242])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[243])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[244])))
	r = Fn11033(m, aL, aK+6169, aM, d, aN, aO, aP)
	a = m.M
	if r == 0 {
		i = d
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		e = r
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		al = d
		am = r
		goto l
	}
	e = r
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+152))
	Z = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if Z != 0 {
		d = Z
		goto m
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto h
d:
	P = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[238])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[239])))
	if Q < 1 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aD != 44 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[239]))) = S
	c = *(*int32)(unsafe.Add(a, uint32(R+1024708+S<<2)+3436))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	aE = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto m
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	x = 0
	at = m.G1
	au = Fn11022(m, l3, l1+l2<<2, b+56, x, b+72, l2, u, at+79963, x)
	a = m.M
	if au < x {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		y = F
		goto A
	}
	av = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < G {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = G + 1
B:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	y = H
A:
	if l2 != 0 {
		f = y
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax != 0 {
		f = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 79963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107899
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+107279, b+32)
	a = m.M
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	goto j
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if z != 0 {
		f = z
		goto d
	}
	aB = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < N {
		goto F
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = N + 1
F:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	f = O
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
	goto o
r:
	T = g + 8549
	goto s
t:
	U = 1
	goto u
v:
	V = g + 107899
	goto w
}
func Fn11081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, A, an, q, r, B, s, C, t, ao, ap, D, aq, j, E int32
	var u, ar, k, as, at, au, l, F, G, n, H, v, w, I, av, o int32
	var J, e, d, K, L, aw, ax, c, N, O, x, P, y, ay, f, Q int32
	var az, aA, R, S, T, U, V, W, X, g, aB, Y, Z, aa, aC, aD int32
	var aE, p, ab, ac, ad, z, ae, af, ag, ah, h, ai, aj, ak, al, i int32
	var aF int64
	_, _, _ = au, aB, aE
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	if l3 == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto e
	}
	if q == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 7191
	aB = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	Y = g + 7868
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 1 {
		goto u
	}
	Z = 2
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	if l2 < 1 {
		goto w
	}
	aa = g + 29282
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, g+107279, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ad = m.G1
	Fn10833(m, ad+7160, 380, ad+3421)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
j:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if e == 0 {
		i = h
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		i = h
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = h
	goto c
a:
	ah = m.G1
	Fn10833(m, ah+7160, 381, ah+3421)
	a = m.M
	h = 0
	goto j
y:
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		af = z
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto a
	}
	af = ae
z:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
A:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483647), L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if c == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		y = x
		goto B
	}
	P = x + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	y = P
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ay = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[249])))
	if f == 0 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
C:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[250])))
	R = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483647), f)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if R == 0 {
		goto a
	}
	h = R
	goto j
g:
	switch l2 + -1 {
	case 0:
		v = 0
		goto p
	case 1:
		goto D
	default:
		goto r
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	t = 0
	ao = m.G1
	ap = Fn11022(m, l3, l1+l2<<2, b+56, t, b+72, l2, q, ao+7191, t)
	a = m.M
	if ap < t {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		u = D
		goto E
	}
	aq = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[247])))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = j
E:
	if l2 != 0 {
		e = u
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar != 0 {
		e = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 7191
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107899
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+107279, b+32)
	a = m.M
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	goto h
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	if v != 0 {
		e = v
		goto d
	}
	av = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[247])))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	e = o
	goto d
D:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	v = n
	goto p
s:
	Y = g + 8549
	goto t
u:
	Z = 1
	goto v
w:
	aa = g + 107899
	goto x
}
func Fn11106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, al, b, am, s, t, z, u, an, ao, f, n, ap, aq, ar, o int32
	var A, e, B, as, v, at, h, C, p, au, av, aw, D, E, F, ax int32
	var ay, az, G, d, aA, H, aB, I, aC, aD, c, q, J, K, L, aE int32
	var aF, i, N, O, aG, aH, w, x, P, Q, R, S, j, g, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, k, r, ai int32
	var aj, ak, l int32
	var aI int64
	_, _ = ar, aw
	y = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	am = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == y {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 16494
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+107279, b)
	a = m.M
b:
	ak = m.G1
	Fn10833(m, ak+16430, 573, ak+3421)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		l = k
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		l = k
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = k
	goto c
a:
	ah = m.G1
	Fn10833(m, ah+16430, 581, ah+3421)
	a = m.M
	k = 0
	goto i
d:
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[253])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto r
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, H)
	a = m.M
	c = aC
s:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto t
	}
	if 1073741823 < q {
		goto j
	}
	J = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
u:
	L = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	i = m.Env.PyObject_VectorcallMethod(m, aF, b+64, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if i == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G32
	if aG == aH {
		goto w
	}
	j = c
	g = 0
	T = b + 68
	U = -2147483646
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	V = 0
	W = Fn10825(m, j, T, U, V)
	a = m.M
	if g == V {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if W == 0 {
		goto a
	}
	k = W
	goto i
y:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto z
	}
	ax = m.G20
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, F, ay)
	a = m.M
	if az == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	G = Fn10840(m, v)
	a = m.M
	if G == 0 {
		goto a
	}
	d = G
	goto d
A:
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	B = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[251])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[252])))
	at = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, as, v, at)
	a = m.M
	if h == 0 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	d = h
	goto d
g:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	e = o
	goto f
h:
	u = 0
	an = m.G1
	ao = Fn11022(m, l3, l1+l2<<2, b+64, u, b+60, l2, s, an+16494, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < u {
		goto A
	}
	if l2 != 0 {
		e = f
		goto f
	}
	if f != 0 {
		e = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 16494
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+107279, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto h
r:
	aD = m.Env.PyObject_GetAttr(m, d, H)
	a = m.M
	c = aD
	goto s
n:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto a
v:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto a
	}
	ag = c
	goto n
t:
	if 1073741823 < q {
		goto a
	}
	ad = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad == 0 {
		ag = d
		goto n
	}
	goto a
w:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
D:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
E:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto o
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	j = w
	g = x
	T = b + 64
	U = 3
	goto x
}
func Fn11109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, al, b, am, s, t, A, u, an, ao, e, n, ap, aq, ar, o int32
	var B, v, as, C, g, at, d, D, au, w, av, i, E, p, aw, ax int32
	var ay, F, G, H, az, aA, aB, I, c, aC, J, aD, aE, aF, K, aG int32
	var aH, j, L, N, aI, aJ, x, y, O, P, Q, R, S, k, h, T int32
	var aK, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, q, ag, ah int32
	var f, r, ai, aj, ak, l int32
	var aL int64
	_, _, _ = ar, ay, aF
	z = 0
	al = m.G0
	b = al - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	am = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	if l3 == z {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 26535
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 107899
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, p+107279, b+16)
	a = m.M
a:
	ak = m.G1
	Fn10833(m, ak+26497, 606, ak+3421)
	a = m.M
	l = 0
c:
	m.G0 = b + 96
	return l
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = f
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		l = f
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		l = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = f
	goto c
j:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		f = q
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		f = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = q
	goto d
b:
	af = m.G1
	Fn10833(m, af+26497, 612, af+3421)
	a = m.M
	q = 0
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
r:
	ac = m.G1
	Fn10833(m, ac+26497, 610, ac+3421)
	a = m.M
	f = g
	goto d
e:
	aC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aC != 0 {
		goto s
	}
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 71250
	aD = m.G17
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, J+68239, b)
	a = m.M
	goto k
t:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto u
	}
	az = m.G20
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, H, aA)
	a = m.M
	if aB == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	I = Fn10840(m, w)
	a = m.M
	if I == 0 {
		goto b
	}
	c = I
	goto e
v:
	if e == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
f:
	as = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g = 0
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[256])))
	d = Fn10818(m, at, g, g, g, g)
	a = m.M
	if d == g {
		goto r
	}
	D = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[251])))
	w = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[257])))
	av = *(*int32)(unsafe.Add(a, uint32(w)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, au, w, av)
	a = m.M
	if i == 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	c = i
	goto e
h:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	v = o
	goto f
i:
	u = 0
	an = m.G1
	ao = Fn11022(m, l3, l1+l2<<2, b+80, u, b+76, l2, s, an+26535, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao < u {
		goto v
	}
	if l2 != 0 {
		v = e
		goto f
	}
	if e != 0 {
		v = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n + 26535
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+107279, b+48)
	a = m.M
	goto a
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto i
s:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	j = m.Env.PyObject_VectorcallMethod(m, aH, b+80, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if j == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G32
	if aI == aJ {
		goto z
	}
	S = b + 84
	k = c
	h = 0
	T = -2147483646
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	aK = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	U = 0
	V = Fn10825(m, k, S, T, U)
	a = m.M
	if h == U {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if V != 0 {
		q = V
		goto j
	}
	goto b
z:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
B:
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
C:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	S = b + 80
	k = x
	h = y
	T = 3
	goto A
}
func Fn11116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ae, b, af, u, v, A, w, ag, ah, i, p, ai, aj, ak, q int32
	var B, e, C, D, al, am, d, E, F, an, ao, ap, aq, r, ar, as int32
	var at, G, H, I, J, j, K, L, N, au, av, g, O, P, l, x int32
	var c, aw, ax, ay, az, Q, R, S, T, U, f, V, n, W, X, Y int32
	var Z, k, aA, s, y, aa, h, t, ab, ac, ad, o int32
	var aB int64
	_, _ = ak, at
	z = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	af = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == z {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 25789
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107899
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, r+107279, b)
	a = m.M
a:
	ad = m.G1
	Fn10833(m, ad+25729, 676, ad+3421)
	a = m.M
	o = 0
f:
	m.G0 = b + 64
	return o
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		o = h
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab {
		o = h
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ac
	if ac != 0 {
		o = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = h
	goto f
j:
	if 1073741823 < y {
		h = s
		goto d
	}
	aa = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		h = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = s
	goto d
b:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	s = k
	y = aA
	goto j
t:
	Z = m.G1
	Fn10833(m, Z+25729, 680, Z+3421)
	a = m.M
	k = Q
	goto b
e:
	Y = m.G1
	Fn10833(m, Y+25729, 679, Y+3421)
	a = m.M
	h = 0
	goto d
u:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
k:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if J != 0 {
		goto v
	}
	if 1073741823 < j {
		goto l
	}
	K = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = L + 1
w:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	g = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483647), N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if g == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
	if l == 1073741823 {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if l == 0 {
		x = g
		goto n
	}
	c = g
c:
	aw = m.G26
	if c == aw {
		goto o
	}
	ax = m.G14
	if c == ax {
		goto o
	}
	ay = m.G5
	if c != ay {
		goto x
	}
o:
	az = m.G26
	S = base.B2i32(c == az)
y:
	if S != 0 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T <= 1073741823 {
		goto A
	}
	h = c
	goto d
B:
	I = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if I < 0 {
		goto u
	}
	J = I
	goto k
C:
	if i == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
g:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
D:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	d = m.Env.PyObject_VectorcallMethod(m, am, b+56, int32(-2147483647), D)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto p
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if d == 0 {
		goto e
	}
	an = m.G26
	if d == an {
		goto q
	}
	ao = m.G14
	if d == ao {
		goto q
	}
	ap = m.G5
	if d != ap {
		goto B
	}
q:
	aq = m.G26
	J = base.B2i32(d == aq)
	goto k
h:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	e = q
	goto g
i:
	w = 0
	ag = m.G1
	ah = Fn11022(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, ag+25789, w)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah < w {
		goto C
	}
	if l2 != 0 {
		e = i
		goto g
	}
	if i != 0 {
		e = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 25789
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107899
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, p+107279, b+32)
	a = m.M
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto i
n:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = x
	goto c
v:
	if 1073741823 < j {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	if j == 1073741823 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = d
		goto c
	}
	x = d
	goto n
x:
	Q = 0
	R = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if R < Q {
		goto t
	}
	S = R
	goto y
z:
	f = m.Env.PySequence_List(m, c)
	a = m.M
	if f != 0 {
		goto G
	}
	V = m.G1
	Fn10833(m, V+25729, 680, V+3421)
	a = m.M
	k = 0
	goto b
A:
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	s = c
	y = U
	goto j
G:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		k = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	if n == 1073741823 {
		k = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		k = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = f
	goto b
}
func Fn11254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, au, y, z, e, h, p, A, B, q, av, aw, C, D, E int32
	var r, s, t, F, G, u, H, v, ax, I, J, ay, az, w, K, x int32
	var L, N, aA, aB, f, O, P, Q, R, S, T, U, V, i, W, c int32
	var X, Y, aC, aD, d, Z, aa, aE, ab, aF, ac, aG, j, aH, aI, aJ int32
	var aK, ad, k, ae, af, ag, ah, ai, aj, g, ak, al, am, an, l, aL int32
	var aM, aN, n, ao, ap, aq, ar, as, o int32
	var aO int64
	_, _ = aJ, aN
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	au = m.G1
	y = 1
	if y < l2 {
		goto n
	}
	z = y
o:
	e = m.Env.PyTuple_FromArray(m, l1+4, z+-1)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	if l3 == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto b
	}
	if h == 0 {
		goto f
	}
	if l2 == 0 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
p:
	B = 1
	if l2 < B {
		goto r
	}
	q = B
s:
	av = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+87)))
	if aw&4 == 0 {
		goto t
	}
	C = 2
	D = l1 + l2<<(uint(C)%32)
	E = q << (uint(C) % 32)
	r = b + 72 + E
	s = 0
u:
	t = s << 2
	F = *(*int32)(unsafe.Add(a, uint32(l3+16+t)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G == 0 {
		goto v
	}
	u = r + 4
	H = G
	v = b + 64 + E
w:
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if ax == F {
		goto x
	}
	I = 4
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if J != 0 {
		u = u + I
		H = J
		v = v + I
		goto w
	}
v:
	ay = m.G1
	az = Fn11248(m, F, b+72, r, b+68, ay+87756)
	a = m.M
	switch az + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto y
	}
g:
	N = s + 1
	if N != h {
		s = N
		goto u
	}
z:
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 0 < l2 {
		c = f
		goto c
	}
	O = (1 - l2) & 7
	if O == 0 {
		T = l2
		goto A
	}
	P = l2
	Q = O
B:
	if f == 0 {
		goto h
	}
	R = P + 1
	S = Q + -1
	if S != 0 {
		P = R
		Q = S
		goto B
	}
	T = R
A:
	if uint32(l2+6) < 7 {
		c = f
		goto c
	}
	U = T + -1
C:
	if f == 0 {
		goto h
	}
	V = U + 8
	if V != 0 {
		U = V
		goto C
	}
	c = f
c:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
D:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aD, b+72, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if d == 0 {
		goto d
	}
	aE = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[263])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	if ac == 0 {
		goto E
	}
	aG = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, d)
	a = m.M
	ad = aG
F:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad < 0 {
		goto G
	}
	if 1073741823 < k {
		goto j
	}
	ae = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		g = af
		goto k
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	g = ah
k:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto l
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		o = g
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = g
e:
	m.G0 = b + 80
	return o
n:
	z = l2
	goto o
a:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	as = m.G1
	Fn11201(m, as+87277, 83, as+1381)
	a = m.M
	o = 0
	goto e
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107899
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, l+107279, b+32)
	a = m.M
	goto b
d:
	aj = m.G1
	Fn11201(m, aj+87277, 84, aj+1381)
	a = m.M
	g = 0
	goto k
E:
	aK = m.Env.PyObject_SetAttr(m, c, ab, d)
	a = m.M
	ad = aK
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 107899
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, j+107279, b)
	a = m.M
	goto a
f:
	if l2 < 1 {
		goto H
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	c = i
	goto c
r:
	q = l2
	goto s
t:
	aA = m.G1
	aB = Fn11249(m, l3, b+72, b+64, q, h, aA+87756, 1)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto z
y:
	x = *(*int32)(unsafe.Add(a, uint32(D+t)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto g
x:
	w = *(*int32)(unsafe.Add(a, uint32(D+t)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
J:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	goto g
G:
	if 1073741823 < k {
		goto d
	}
	ai = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
}
func Fn11527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, au, b, d, y, z, h, A, B, av, v, w, C, D, E, aw int32
	var ax, g, F, G, H, I, J, K, L, N, O, P, r, Q, s, ay int32
	var az, aA, c, aB, R, aC, S, aD, aE, aF, j, T, U, e, V, W int32
	var f, x, aG, X, aH, aI, Y, aJ, aK, aL, aM, Z, t, aa, ab, ac int32
	var ad, ae, af, ag, k, l, ah, p, q, ai, aj, o, ak, al, am, an int32
	var ao, u, aN, aO, aP, ap, aq, ar, as, at, n int32
	var aQ int64
	_, _, _ = aA, aF, aP
	i = 0
	au = m.G0
	b = au - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		n = i
		goto b
	}
	y = 1
	if y < l2 {
		goto q
	}
	z = y
r:
	h = m.Env.PyTuple_FromArray(m, l1+4, z+-1)
	a = m.M
	if h != 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		n = i
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B == 0 {
		ao = i
		goto g
	}
	n = i
b:
	m.G0 = b + 96
	return n
a:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	at = m.G1
	Fn11457(m, at+41951, 101, at+1730)
	a = m.M
	n = i
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 42042
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 107899
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, u+107279, b+48)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = ao
	goto b
s:
	av = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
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
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
t:
	D = 1
	if l2 < D {
		goto v
	}
	E = D
w:
	aw = m.G1
	ax = Fn11518(m, l3, l1+l2<<2, b+80, d, b+92, E, v, aw+42042, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ax < 0 {
		goto x
	}
	if 0 < l2 {
		c = g
		goto d
	}
	F = (1 - l2) & 7
	if F == 0 {
		K = l2
		goto y
	}
	G = l2
	H = F
z:
	if g == 0 {
		goto j
	}
	I = G + 1
	J = H + -1
	if J != 0 {
		G = I
		H = J
		goto z
	}
	K = I
y:
	if uint32(l2+6) < 7 {
		c = g
		goto d
	}
	L = K + -1
A:
	if g == 0 {
		goto j
	}
	N = L + 8
	if N != 0 {
		L = N
		goto A
	}
	c = g
d:
	aB = m.G5
	if c == aB {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aC = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if aC != 0 {
		goto C
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 80283
	aD = m.G17
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, S+68239, b+32)
	a = m.M
D:
	T = 0
	k = T
	l = T
c:
	Fn11444(m, k)
	a = m.M
	Fn11444(m, l)
	a = m.M
	ah = m.G1
	Fn11457(m, ah+41951, 104, ah+1730)
	a = m.M
	p = 0
e:
	if c == 0 {
		o = p
		goto f
	}
	q = p
l:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		o = q
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		o = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = q
f:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		n = o
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		n = o
		goto b
	}
	ao = o
	goto g
q:
	z = l2
	goto r
k:
	if l2 < 1 {
		goto E
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		c = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Q + 1
	c = r
	goto d
v:
	E = l2
	goto w
x:
	if g == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 42042
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107899
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, s+107279, b)
	a = m.M
	goto a
B:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		q = ae
		goto l
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	q = ag
	goto l
F:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	e = m.Env.PyNumber_Add(m, j, h)
	a = m.M
	if e != 0 {
		goto H
	}
	k = j
	l = 0
	goto c
C:
	j = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if j != 0 {
		goto F
	}
	goto D
H:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	f = m.Env.PyDict_Copy(m, d)
	a = m.M
	if f == 0 {
		k = 0
		l = e
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aG)+64))
	if X == 0 {
		goto I
	}
	aH = m.G1
	aI = m.Env.Py_EnterRecursiveCall(m, aH+14230)
	a = m.M
	if aI != 0 {
		k = f
		l = e
		goto c
	}
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, x, e, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Y != 0 {
		t = Y
		goto o
	}
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ != 0 {
		k = f
		l = e
		goto c
	}
	aK = m.G1
	aL = m.G24
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+53532)
	a = m.M
	k = f
	l = e
	goto c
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
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		p = t
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		p = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = t
	goto e
I:
	Z = m.Env.PyObject_Call(m, x, e, f)
	a = m.M
	if Z == 0 {
		k = f
		l = e
		goto c
	}
	t = Z
	goto o
}
func Fn12155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ak, b, al, v, w, A, am, an, e, n, ao, ap, aq, o, B int32
	var c, C, ar, x, as, h, D, p, at, au, av, E, F, G, aw, ax int32
	var ay, H, I, f, J, K, L, N, O, az, aA, P, Q, R, S, aB int32
	var y, aC, i, T, U, aD, aE, aF, V, g, W, X, Y, Z, aa, aG int32
	var aH, ab, ac, ad, aI, q, ae, r, s, af, ag, d, ah, aJ, t, u int32
	var j, k, ai, aj, l int32
	var aK int64
	_, _ = aq, av
	z = 0
	ak = m.G0
	b = ak - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	al = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	if l3 == z {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 3822
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+107279, b)
	a = m.M
b:
	I = m.G1
	Fn11890(m, I+3812, 355, I+1278)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
d:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		l = j
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		l = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto c
e:
	if u == 0 {
		l = t
		goto c
	}
	j = t
	k = u
	goto d
a:
	ah = m.G1
	Fn11890(m, ah+3812, d, ah+1278)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = 0
	u = aJ
	goto e
f:
	J = m.Env.PyObject_IsInstance(m, c, f)
	a = m.M
	if J != -1 {
		goto s
	}
	r = f
	s = 373
t:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		d = s
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		d = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = s
	goto a
u:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto j
	}
	aw = m.G20
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_GivenExceptionMatches(m, G, ax)
	a = m.M
	if ay != 0 {
		goto v
	}
	d = 373
	goto a
w:
	if e == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	C = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[266])))
	x = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[267])))
	as = *(*int32)(unsafe.Add(a, uint32(x)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ar, x, as)
	a = m.M
	if h == 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		f = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	f = h
	goto f
h:
	if l2 != 1 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto g
i:
	am = m.G1
	an = Fn12076(m, l3, l1+l2<<2, b+56, b+52, l2, v, am+3822)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an < 0 {
		goto w
	}
	if l2 != 0 {
		c = e
		goto g
	}
	if e != 0 {
		c = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 3822
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+107279, b+32)
	a = m.M
	goto b
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
j:
	H = Fn11897(m, x)
	a = m.M
	if H != 0 {
		f = H
		goto f
	}
	d = 373
	goto a
v:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
s:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if J == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
A:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483647), O)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if P != 0 {
		j = P
		k = c
		goto d
	}
	d = 374
	goto a
z:
	S = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[266])))
	y = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[268])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aB, y, aC)
	a = m.M
	if i == 0 {
		goto B
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		g = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	g = i
m:
	W = m.Env.PyObject_IsInstance(m, c, g)
	a = m.M
	if W != -1 {
		goto C
	}
	r = g
	s = 375
	goto t
B:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto n
	}
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, U, aE)
	a = m.M
	if aF != 0 {
		goto D
	}
	d = 375
	goto a
n:
	V = Fn11897(m, y)
	a = m.M
	if V != 0 {
		g = V
		goto m
	}
	d = 375
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
C:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if W == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
F:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, aH, b+56, int32(-2147483647), aa)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if ab != 0 {
		j = ab
		k = c
		goto d
	}
	d = 376
	goto a
E:
	aI = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[269])))
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		t = q
		u = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
	t = q
	u = c
	goto e
}
func Fn12163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, G, ap, n, H, x, I, y, J, aq, ar, z, K, A, L int32
	var o, as, at, au, av, aw, N, B, C, O, ax, P, Q, D, g, h int32
	var ay, az, aA, aB, R, aC, S, aD, c, aE, T, aF, aG, d, j, aH int32
	var U, aI, V, aJ, aK, e, E, i, W, X, F, Y, Z, aa, ab, ac int32
	var p, q, ad, ae, r, s, af, ag, f, t, ah, ai, k, u, aL, aM int32
	var aN, v, aj, ak, w, al, am, an, l int32
	var aO int64
	_, _ = au, aN
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aO = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto i
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 4876
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+107279, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	an = m.G1
	Fn11890(m, an+4851, 423, an+1278)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 4876
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29282
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, u+107279, b+32)
	a = m.M
	goto b
r:
	k = g + 2
	goto a
s:
	k = g + 3
	goto a
e:
	aC = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[274])))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if T == 0 {
		goto t
	}
	aF = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	d = aF
u:
	j = 0
	if d == j {
		p = j
		q = j
		goto g
	}
	aH = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[274])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if V == 0 {
		goto v
	}
	aJ = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	e = aJ
w:
	E = 0
	if e == E {
		p = E
		q = E
		goto g
	}
	i = m.Env.PyNumber_Rshift(m, e, aD)
	a = m.M
	if i != 0 {
		goto x
	}
	p = 0
	q = e
g:
	Fn11849(m, d)
	a = m.M
	Fn11849(m, q)
	a = m.M
	Fn11849(m, p)
	a = m.M
	ad = m.G1
	Fn11890(m, ad+4851, 434, ad+1278)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		f = j
		goto h
	}
	r = ae
	s = j
y:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		f = s
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		f = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = s
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		l = f
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		l = f
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = f
	goto d
k:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto z
	}
	B = l2
	C = b + 72 + l2<<2
	O = N
A:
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
		goto A
	}
	D = P
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = D
	h = b + 72 + D<<2
B:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if ay == 0 {
		k = g
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if az != 0 {
		goto C
	}
	k = g + 1
	goto a
o:
	av = m.G1
	aw = Fn12076(m, l3, H, b+56, b+72, l2, n, av+4876)
	a = m.M
	if aw < 0 {
		goto b
	}
	goto k
i:
	if l2 != 2 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aq = m.G1
	ar = Fn12076(m, l3, H, b+56, b+72, l2, n, aq+4876)
	a = m.M
	if ar < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto j
C:
	aA = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aA == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aB == 0 {
		goto s
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto B
	}
	goto e
t:
	aG = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	d = aG
	goto u
v:
	aK = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	e = aK
	goto w
x:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	F = 0
	Y = Fn12164(m, d, i, F)
	a = m.M
	if Y == F {
		p = i
		q = F
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	r = c
	s = Y
	goto y
}
func Fn12201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, al, b, am, w, x, z, an, ao, g, n, ap, aq, ar, o, A int32
	var e, as, B, at, C, au, p, av, aw, ax, D, E, ay, h, j, az int32
	var q, aA, aB, aC, F, d, G, H, aD, I, aE, J, aF, aG, c, K int32
	var aH, L, N, O, r, aI, aJ, P, aK, aL, aM, aN, i, aO, aP, f int32
	var Q, R, S, T, aQ, aR, U, aS, aT, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, s, t, u, ah, k, v, ai, aj, ak, l int32
	var aU int64
	_, _ = ar, ax
	y = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	am = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	if l3 == y {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 90445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, p+107279, b)
	a = m.M
a:
	ak = m.G1
	Fn11890(m, ak+90276, 674, ak+1278)
	a = m.M
	l = 0
b:
	m.G0 = b + 80
	return l
j:
	j = 0
	if h == j {
		s = j
		t = j
		u = j
		goto d
	}
	az = m.G1
	q = m.Env.PyObject_Str(m, h)
	a = m.M
	if q == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[277])))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aC = m.G33
	if aB == aC {
		d = q
		goto s
	}
	F = Fn12077(m, q, aA)
	a = m.M
	if F == 0 {
		goto k
	}
	d = F
s:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto l
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aD = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[278])))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if J == 0 {
		goto t
	}
	aF = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, I)
	a = m.M
	c = aF
u:
	if c != 0 {
		goto v
	}
	ab = 0
w:
	s = ab
	t = d
	u = 0
d:
	Fn11849(m, u)
	a = m.M
	Fn11849(m, t)
	a = m.M
	Fn11849(m, s)
	a = m.M
	ah = m.G1
	Fn11890(m, ah+90276, 675, ah+1278)
	a = m.M
	k = j
x:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		l = k
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		l = k
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		l = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	l = k
	goto b
y:
	ay = m.Env.PyObject_GetAttr(m, e, B)
	a = m.M
	h = ay
	goto j
z:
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
	as = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[276])))
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if C == 0 {
		goto y
	}
	au = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, B)
	a = m.M
	h = au
	goto j
h:
	if l2 != 1 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	e = o
	goto e
i:
	an = m.G1
	ao = Fn12076(m, l3, l1+l2<<2, b+64, b+60, l2, w, an+90445)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < 0 {
		goto z
	}
	if l2 != 0 {
		e = g
		goto e
	}
	if g != 0 {
		e = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 90445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+107279, b+32)
	a = m.M
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto i
k:
	ag = 0
	s = ag
	t = ag
	u = h
	goto d
t:
	aG = m.Env.PyObject_GetAttr(m, e, I)
	a = m.M
	c = aG
	goto u
C:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	k = aa
	goto x
c:
	s = 0
	t = d
	u = c
	goto d
v:
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if aH&1 == 0 {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		i = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	i = c
f:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[279])))
	f = m.Env.PyObject_Format(m, i, aP)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if f == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto p
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = 25
	X = 31
	Y = 2
	Z = 7
	aa = Fn12120(m, b+64, 3, aS+aT+1, V<<(uint(W)%32)>>(uint(X)%32)+int32(uint32(V)>>(uint(Y)%32))&Z|(U<<(uint(W)%32)>>(uint(X)%32)+int32(uint32(U)>>(uint(Y)%32))&Z))
	a = m.M
	if aa != 0 {
		goto C
	}
	ab = f
	goto w
D:
	N = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if N == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+64))
	if O == 0 {
		goto g
	}
	r = m.T0[O].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if r == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aJ = m.G27
	if aI == aJ {
		i = r
		goto f
	}
	P = Fn12202(m, r)
	a = m.M
	if P != 0 {
		i = P
		goto f
	}
	goto c
g:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK != 0 {
		goto c
	}
	aL = m.G1
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+78107)
	a = m.M
	goto c
}
func Fn12217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, al, b, am, w, x, z, an, ao, g, n, ap, aq, ar, o, A int32
	var e, as, B, at, C, au, p, av, aw, ax, D, E, ay, h, j, az int32
	var q, aA, aB, aC, F, d, G, H, aD, I, aE, J, aF, aG, c, K int32
	var aH, L, N, O, r, aI, aJ, P, aK, aL, aM, aN, i, aO, aP, f int32
	var Q, R, S, T, aQ, aR, U, aS, aT, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, s, t, u, ah, k, v, ai, aj, ak, l int32
	var aU int64
	_, _ = ar, ax
	y = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	am = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	if l3 == y {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 51073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, p+107279, b)
	a = m.M
a:
	ak = m.G1
	Fn11890(m, ak+50972, 759, ak+1278)
	a = m.M
	l = 0
b:
	m.G0 = b + 80
	return l
j:
	j = 0
	if h == j {
		s = j
		t = j
		u = j
		goto d
	}
	az = m.G1
	q = m.Env.PyObject_Str(m, h)
	a = m.M
	if q == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[277])))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aC = m.G33
	if aB == aC {
		d = q
		goto s
	}
	F = Fn12077(m, q, aA)
	a = m.M
	if F == 0 {
		goto k
	}
	d = F
s:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto l
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aD = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[281])))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if J == 0 {
		goto t
	}
	aF = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, I)
	a = m.M
	c = aF
u:
	if c != 0 {
		goto v
	}
	ab = 0
w:
	s = ab
	t = d
	u = 0
d:
	Fn11849(m, u)
	a = m.M
	Fn11849(m, t)
	a = m.M
	Fn11849(m, s)
	a = m.M
	ah = m.G1
	Fn11890(m, ah+50972, 761, ah+1278)
	a = m.M
	k = j
x:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		l = k
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		l = k
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		l = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	l = k
	goto b
y:
	ay = m.Env.PyObject_GetAttr(m, e, B)
	a = m.M
	h = ay
	goto j
z:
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
	as = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[276])))
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if C == 0 {
		goto y
	}
	au = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, B)
	a = m.M
	h = au
	goto j
h:
	if l2 != 1 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	e = o
	goto e
i:
	an = m.G1
	ao = Fn12076(m, l3, l1+l2<<2, b+64, b+60, l2, w, an+51073)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < 0 {
		goto z
	}
	if l2 != 0 {
		e = g
		goto e
	}
	if g != 0 {
		e = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 51073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+107279, b+32)
	a = m.M
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto i
k:
	ag = 0
	s = ag
	t = ag
	u = h
	goto d
t:
	aG = m.Env.PyObject_GetAttr(m, e, I)
	a = m.M
	c = aG
	goto u
C:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	k = aa
	goto x
c:
	s = 0
	t = d
	u = c
	goto d
v:
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if aH&1 == 0 {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		i = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	i = c
f:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[279])))
	f = m.Env.PyObject_Format(m, i, aP)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if f == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto p
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = 25
	X = 31
	Y = 2
	Z = 7
	aa = Fn12120(m, b+64, 3, aS+aT+1, V<<(uint(W)%32)>>(uint(X)%32)+int32(uint32(V)>>(uint(Y)%32))&Z|(U<<(uint(W)%32)>>(uint(X)%32)+int32(uint32(U)>>(uint(Y)%32))&Z))
	a = m.M
	if aa != 0 {
		goto C
	}
	ab = f
	goto w
D:
	N = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if N == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+64))
	if O == 0 {
		goto g
	}
	r = m.T0[O].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if r == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aJ = m.G27
	if aI == aJ {
		i = r
		goto f
	}
	P = Fn12202(m, r)
	a = m.M
	if P != 0 {
		i = P
		goto f
	}
	goto c
g:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK != 0 {
		goto c
	}
	aL = m.G1
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+78107)
	a = m.M
	goto c
}
func Fn12299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, am, b, an, v, w, C, ao, ap, f, o, aq, ar, as, p, D int32
	var k, E, at, F, au, G, av, q, aw, ax, ay, H, I, az, c, r int32
	var x, aA, y, J, K, L, N, aB, aC, aD, aE, d, O, P, aF, Q int32
	var aG, R, aH, aI, e, S, T, aJ, U, aK, V, aL, aM, W, aN, aO int32
	var aP, aQ, X, z, l, Y, Z, aR, aS, aa, ab, aT, aU, ac, A, ad int32
	var ae, af, g, i, j, aV, ag, s, t, ah, ai, h, u, aj, ak, al int32
	var n int32
	var aW int64
	_, _ = as, ay
	B = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	an = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == B {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 41169
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107899
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, q+107279, b)
	a = m.M
a:
	al = m.G1
	Fn11890(m, al+41116, 1886, al+1278)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
h:
	r = 1892
	x = 0
	if c == x {
		goto i
	}
	aA = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[283])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+52))
	L = *(*int32)(unsafe.Add(a, uint32(J)+56))
	if L == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if N == 0 {
		goto j
	}
	aB = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	d = aB
k:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	if d != 0 {
		goto t
	}
	g = 0
	i = c
	j = r
b:
	Fn11849(m, i)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn11849(m, aV)
	a = m.M
	ag = m.G1
	Fn11890(m, ag+41116, j, ag+1278)
	a = m.M
	if g == 0 {
		h = x
		goto d
	}
	s = x
	t = g
u:
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		h = s
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		h = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = s
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		n = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		n = h
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	if ak != 0 {
		n = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = h
	goto c
v:
	az = m.Env.PyObject_GetAttr(m, k, F)
	a = m.M
	c = az
	goto h
w:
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
e:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	at = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[282])))
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	G = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if G == E {
		goto v
	}
	av = m.T0[G].(func(*base.Module, int32, int32) int32)(m, k, F)
	a = m.M
	c = av
	goto h
f:
	if l2 != 1 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	k = p
	goto e
g:
	ao = m.G1
	ap = Fn12076(m, l3, l1+l2<<2, b+64, b+76, l2, v, ao+41169)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap < 0 {
		goto w
	}
	if l2 != 0 {
		k = f
		goto e
	}
	if f != 0 {
		k = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 41169
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107899
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, o+107279, b+32)
	a = m.M
	goto a
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto g
i:
	af = 0
	g = af
	i = af
	j = r
	goto b
j:
	if K == 0 {
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if aC != 0 {
		aD = Fn12251(m, c, y)
		a = m.M
		d = aD
		goto k
	}
z:
	aE = Fn12252(m, c, y)
	a = m.M
	d = aE
	goto k
t:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aF = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[284])))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if R == 0 {
		goto A
	}
	aH = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	e = aH
B:
	if e == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aJ = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[285])))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aK)+64))
	if V == 0 {
		goto C
	}
	aL = m.G1
	aM = m.Env.Py_EnterRecursiveCall(m, aL+14230)
	a = m.M
	if aM != 0 {
		goto n
	}
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, e, U, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if W != 0 {
		l = W
		goto o
	}
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN != 0 {
		goto n
	}
	aO = m.G1
	aP = m.G24
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+53532)
	a = m.M
n:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	g = X
	i = e
	j = r
	goto b
A:
	aI = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	e = aI
	goto B
o:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[286])))
	aa = m.Env.PyUnicode_Join(m, aS, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = 1893
	if aa != 0 {
		goto D
	}
	g = l
	i = 0
	j = ab
	goto b
C:
	z = m.Env.PyObject_Call(m, e, U, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	if z != 0 {
		l = z
		goto o
	}
	g = 0
	i = e
	j = r
	goto b
D:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[287])))
	ac = Fn12078(m, b+64, aU)
	a = m.M
	if ac == 0 {
		g = l
		i = 0
		j = ab
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	s = ac
	t = l
	goto u
}
