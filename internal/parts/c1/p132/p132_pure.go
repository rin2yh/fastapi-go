//go:build !arm64 && !amd64

package p132

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p131"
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
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))) = d + 912484
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))) = d + 912268
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))) = d + 912032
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
											a3 = m.Env.PyErr_Format(m, a2, a0+78210, b+128)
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
										aV = m.Env.PyErr_Format(m, aU, aS+78210, b+112)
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
									aN = m.Env.PyErr_Format(m, aM, aK+78210, b+96)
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
								aF = m.Env.PyErr_Format(m, aE, aC+78210, b+80)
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
							ax = m.Env.PyErr_Format(m, aw, au+78210, b+64)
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
						ap = m.Env.PyErr_Format(m, ao, am+78210, b+48)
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
					ah = m.Env.PyErr_Format(m, ag, ae+78210, b+32)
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
				Z = m.Env.PyErr_Format(m, Y, W+78210, b+16)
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
			R = m.Env.PyErr_Format(m, Q, O+78210, b)
			a = m.M
		}
		S = m.G1
		*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))) = 0
		c = -1
	}
	m.G0 = b + 144
	return c
}
func Fn532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ap, b, aq, u, v, z, w, ar, as, f, r, at, au, av, s int32
	var A, c, aw, d, B, ax, C, ay, D, az, t, aA, aB, aC, E, F int32
	var aD, e, G, H, aE, I, aF, J, aG, aH, g, K, L, aI, N, aJ int32
	var O, aK, aL, j, k, l, n, P, Q, R, S, T, U, aM, aN, h int32
	var V, W, X, Y, Z, aa, ab, ac, aO, ad, ae, aP, aQ, aR, aS, af int32
	var ag, ah, ai, aj, i, ak, x, al, o, p, am, an, ao, q int32
	var aT int64
	_, _, _ = av, aC, aS
	y = 0
	ap = m.G0
	b = ap - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	aq = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	if l3 == y {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + 91164
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t + 107829
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, t+107209, b+16)
	a = m.M
a:
	ao = m.G1
	Fn277(m, ao+91050, 1089, ao+2009)
	a = m.M
	q = 0
c:
	m.G0 = b + 96
	return q
h:
	G = 1090
	H = 0
	if e != 0 {
		goto s
	}
	k = 0
	l = H
	n = G
i:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if k == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	if l == 0 {
		i = n
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		i = n
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U == 0 {
		ai = l
		aj = n
		goto k
	}
	i = n
b:
	ak = m.G1
	Fn277(m, ak+91050, i, ak+2009)
	a = m.M
	x = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al == x {
		q = x
		goto c
	}
	o = x
	p = al
l:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		q = o
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		q = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = o
	goto c
t:
	aD = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	e = aD
	goto h
u:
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
e:
	aw = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[28])))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
v:
	ax = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[29])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if D == 0 {
		goto t
	}
	az = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	e = az
	goto h
f:
	if l2 != 1 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	c = s
	goto e
g:
	w = 0
	ar = m.G1
	as = Fn411(m, l3, l1+l2<<2, b+80, w, b+76, l2, u, ar+91164, w)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if as < w {
		goto u
	}
	if l2 != 0 {
		c = f
		goto e
	}
	if f != 0 {
		c = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 91164
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 107829
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, r+107209, b+48)
	a = m.M
	goto a
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto g
k:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	i = aj
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	h = m.Env.PyObject_VectorcallMethod(m, aN, b+80, int32(-2147483645), int32(0))
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ab = 1090
	if h == 0 {
		i = ab
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = m.G33
	if ac != aO {
		goto z
	}
	o = h
	p = c
	goto l
s:
	aE = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[30])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if J == 0 {
		goto A
	}
	aG = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, I)
	a = m.M
	g = aG
B:
	if g == 0 {
		k = e
		l = H
		n = G
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto p
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aI = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[31])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if O == 0 {
		goto C
	}
	aK = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	j = aK
D:
	if j != 0 {
		goto y
	}
	k = 0
	l = g
	n = 1091
	goto i
A:
	aH = m.Env.PyObject_GetAttr(m, e, I)
	a = m.M
	g = aH
	goto B
C:
	aL = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	j = aL
	goto D
z:
	ad = m.G5
	if h == ad {
		o = ad
		p = c
		goto l
	}
	ae = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, ae+29047, b)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		i = ab
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	ah = 1090
	if ag != 0 {
		i = ah
		goto b
	}
	ai = h
	aj = ah
	goto k
}
func Fn603(m *base.Module) int32 {
	a := m.M
	var O, b, t, c, k, P, Q, R, S, T, u, l, U, V, W, X int32
	var Y, v, n, Z, aa, ab, ac, ad, w, o, ae, af, ag, ah, ai, x int32
	var h, aj, ak, al, am, an, ao, y, i, ap, z, aq, ar, as, at, A int32
	var j, au, B, av, aw, ax, ay, C, f, az, aA, aB, aC, aD, aE, aF int32
	var D, p, aG, aH, aI, aJ, aK, E, g, aL, aM, aN, aO, aP, aQ, aR int32
	var F, d, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, G, e, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, H, I, J, r, K int32
	var s, L, N, q int32
	var bf int64
	O = m.G0
	b = O - 96
	m.G0 = b
	t = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		q = t
		goto b
	}
	k = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	u = Fn620(m, b+44, b+48, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38]))) = u
	if u == 0 {
		goto a
	}
	l = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	X = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	v = Fn620(m, b+40, b+48, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[41]))) = v
	if v == 0 {
		goto a
	}
	n = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	w = Fn620(m, b+36, b+48, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46]))) = w
	if w == 0 {
		goto a
	}
	o = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	x = Fn620(m, b+32, b+48, ag, ah, ai, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	y = Fn620(m, b+28, b+48, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57]))) = y
	if y == 0 {
		goto a
	}
	i = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	aq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
	A = Fn620(m, b+24, b+48, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62]))) = A
	if A == 0 {
		goto a
	}
	j = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	B = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	C = Fn620(m, b+20, b+48, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66]))) = C
	if C == 0 {
		goto a
	}
	f = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	D = Fn620(m, b+16, b+48, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72]))) = D
	if D == 0 {
		goto a
	}
	p = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	E = Fn620(m, b+12, b+48, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[76]))) = E
	if E == 0 {
		goto a
	}
	g = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	F = Fn620(m, b+8, b+48, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	bf = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bf
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	G = Fn620(m, b+4, b+48, a1, a0, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93]))) = G
	if G == 0 {
		goto a
	}
	e = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	H = Fn620(m, b, b+48, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100]))) = H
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
	m.G0 = b + 96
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
func Fn649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, aH, aI, aJ, aK, aL, c, L, aM, d, aN, aO, aP, aQ, N int32
	var aR, O, x, P, y, z, Q, R, A, S, aS, h, T, B, C, U int32
	var aT, V, D, f, aU, aV, aW, p, E, W, F, X, aX, Y, G, Z int32
	var aY, aa, i, H, aZ, I, a0, ab, ac, ad, q, ae, af, a1, a2, a3 int32
	var ag, a4, a5, a6, j, ah, ai, a7, aj, ak, r, al, am, k, an, ao int32
	var a8, ap, aq, ar, a9, as, ba, bb, bc, bd, be, s, bf, J, at, au int32
	var bg, bh, bi, bj, t, av, aw, bk, bl, bm, bn, ax, ay, bo, K, g int32
	var l, az, aA, aB, bp, bq, br, bs, bt, bu, bv, bw, n, o, u, bx int32
	var v, aC, aD, w, aE, aF, e int32
	_, _, _ = a6, bt, bx
	aG = m.G0
	b = aG - 64
	m.G0 = b
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aI)
	if aH == 0 {
		goto w
	}
	aJ = m.G1
	aK = m.G34
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+58629)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
w:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
x:
	aM = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	if l1 == d {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if -1 < aO {
		goto g
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aP&64 == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+84))
	if -1 < N {
		goto m
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aR&64 == 0 {
		goto m
	}
	O = 1
	if l1 == d {
		h = O
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if x == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= P {
		goto A
	}
	T = 0
B:
	I = T
n:
	if I == 0 {
		goto C
	}
y:
	a0 = Fn652(m, c)
	a = m.M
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
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if 0 <= a0 {
		goto f
	}
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aE = Fn636(m, l0, w, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(w)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aE != 1 {
		goto D
	}
	e = aF
	goto b
f:
	a9 = m.G5
	if l3 == a9 {
		s = 0
		goto i
	}
	as = 0
	if l3 == as {
		s = as
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bb = m.G28
	if ba == bb {
		s = l3
		goto i
	}
	bc = m.G1
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+68478)
	a = m.M
	goto a
C:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[101])))
	if a2 != a3 {
		goto E
	}
	ag = Fn649(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	k = ag
j:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if k == 0 {
		goto F
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a8)
	e = k
	goto b
g:
	aZ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	I = aZ
	goto n
m:
	if N&67108864 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= B {
		goto G
	}
	H = 0
q:
	I = H
	goto n
c:
	T = h
	goto B
z:
	A = l1
H:
	if A == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != d {
		A = S
		goto H
	}
	h = O
	goto c
A:
	y = x + 16
	z = P + -1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = base.B2i32(Q == d)
	if Q == d {
		h = R
		goto c
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto J
	}
	h = R
	goto c
I:
	aS = m.G23
	h = base.B2i32(d == aS)
	goto c
G:
	C = d + 16
	U = B
K:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if l1 == aT {
		goto L
	}
	V = U + -1
	if V != 0 {
		C = C + 4
		U = V
		goto K
	}
	D = 0
M:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if -1 < aV {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aW&64 == 0 {
		goto d
	}
	p = 1
	if l1 == f {
		i = p
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if E == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if W < 1 {
		goto d
	}
	F = E + 16
	X = W
O:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if aX == f {
		i = p
		goto e
	}
	Y = X + -1
	if Y == 0 {
		goto d
	}
	F = F + 4
	X = Y
	goto O
L:
	H = 1
	goto q
e:
	H = i
	goto q
P:
	i = 0
	goto e
d:
	aa = D + 1
	if aa != B {
		D = aa
		goto M
	}
	goto P
N:
	G = l1
Q:
	if G == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if Z != f {
		G = Z
		goto Q
	}
	i = p
	goto e
R:
	aY = m.G23
	if f == aY {
		i = p
		goto e
	}
	goto d
S:
	Fn641(m, l0)
	a = m.M
	goto f
E:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[102])))
	a6 = m.Env.PyObject_GetOptionalAttr(m, c, a5, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto S
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	e = aj
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	r = Fn611(m, j, b+32|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		k = r
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		k = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = r
	goto j
U:
	ak = 2
	goto V
F:
	ap = 0
	aq = Fn635(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ap)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 1 {
		e = ar
		goto b
	}
	Fn637(m, aq, ar, 0)
	a = m.M
	e = ap
	goto b
i:
	bf = m.G5
	if l2 == bf {
		goto W
	}
	J = l2
X:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if au&1073741824 == 0 {
		goto Y
	}
	if J != 0 {
		goto Z
	}
	n = l1
	o = 0
	u = at
k:
	m.Env.PyErr_SetObject(m, u, n)
	a = m.M
	if s == 0 {
		goto aa
	}
	bx = m.Env.PyException_SetTraceback(m, n, s)
	a = m.M
aa:
	if o == 0 {
		goto a
	}
	v = o
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
W:
	J = 0
	goto X
Y:
	if -1 < au {
		goto s
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bj&64 == 0 {
		goto s
	}
	if J == 0 {
		goto ac
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if av&1073741824 == 0 {
		ax = av
		goto t
	}
	aw = 0
	if t != l1 {
		goto ad
	}
	n = l2
	o = aw
	u = l1
	goto k
Z:
	bg = m.G1
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+61986)
	a = m.M
	goto a
s:
	bu = m.G1
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+48297)
	a = m.M
	goto a
l:
	l = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if l == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if bp&64 == 0 {
		goto ae
	}
	n = l
	o = l
	u = l1
	goto k
v:
	if K == 0 {
		goto a
	}
	g = K
	goto l
t:
	if ax&67108864 == 0 {
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ay {
		g = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay + 1
	g = l2
	goto l
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+84))
	ax = bn
	goto t
ac:
	bl = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	K = bl
	goto v
ad:
	bk = m.Env.PyObject_IsSubclass(m, t, l1)
	a = m.M
	switch bk + 1 {
	case 0:
		goto a
	case 1:
		goto ag
	default:
		n = l2
		o = aw
		u = t
		goto k
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bo = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	K = bo
	goto v
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	bq = m.G1
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+97379, b)
	a = m.M
	v = l
	goto ab
D:
	Fn637(m, aE, aF, 0)
	a = m.M
	e = w
	goto b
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
	aR = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[103])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 62029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107829
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, v+107209, b)
	a = m.M
b:
	ad = m.G1
	Fn780(m, ad+61579, 632, ad+2244)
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
	Fn780(m, af+61579, n, af+2244)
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
	J = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[104])))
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
	al = Fn927(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, ak+62029, y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 62029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107829
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, t+107209, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[105])))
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
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[106])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[107])))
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
	aH = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[109])))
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
	ar = m.Env.PyErr_Format(m, aq, n+107209, b)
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
	aG = m.Env.PyErr_Format(m, aF, o+107209, b+32)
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
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[110])))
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
	aH = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[112])))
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
	ar = m.Env.PyErr_Format(m, aq, n+107209, b)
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
	aG = m.Env.PyErr_Format(m, aF, o+107209, b+32)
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
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[113])))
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
func Fn2233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ah, b, ai, u, v, z, aj, ak, h, n, al, am, an, o, A int32
	var c, B, C, ao, ap, e, D, E, p, aq, ar, as, F, G, at, H int32
	var I, au, av, aw, ax, J, q, K, L, ay, w, N, az, aA, i, aB int32
	var aC, aD, O, P, Q, r, x, aE, aF, aG, R, S, aH, aI, d, T int32
	var U, aJ, aK, V, aL, W, aM, aN, aO, aP, j, s, t, X, Y, k int32
	var Z, aa, ab, ac, ad, f, g, ae, af, ag, l int32
	var aQ int64
	var aR float64
	_, _ = an, as
	y = 0
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	ai = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == y {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 46387
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107829
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+107209, b)
	a = m.M
a:
	ag = m.G1
	Fn2071(m, ag+46361, 559, ag+2406)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		l = f
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = f
	goto d
q:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		f = j
		g = c
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		f = j
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
	g = c
	goto b
c:
	Z = m.G1
	Fn2071(m, Z+46361, k, Z+2406)
	a = m.M
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab != 0 {
		f = aa
		g = ab
		goto b
	}
	l = aa
	goto d
r:
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[116])))
	if e != H {
		goto s
	}
	q = 1
e:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if q == 0 {
		goto t
	}
	ay = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[119])))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		f = w
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[119])))
	f = aA
	g = c
	goto b
u:
	if h == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
v:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, ap, b+64, int32(-2147483647), C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if e != 0 {
		goto r
	}
	k = 560
	goto c
g:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	c = o
	goto f
h:
	aj = m.G1
	ak = Fn2161(m, l3, l1+l2<<2, b+64, b+60, l2, u, aj+46387)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ak < 0 {
		goto u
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 46387
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107829
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+107209, b+32)
	a = m.M
	goto a
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto h
k:
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < X {
		k = t
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	if Y != 0 {
		k = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = t
	goto c
s:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = m.G27
	if I == au {
		av = *(*int32)(unsafe.Add(a, uint32(e)+8))
		q = av & 1
		goto e
	}
	aw = m.G25
	if I == aw {
		aR = *(*float64)(unsafe.Add(a, uint32(e)+8))
		q = base.F64_eq(aR, float64(0))
		goto e
	}
	ax = m.Env.PyObject_RichCompare(m, e, H, int32(2))
	a = m.M
	J = Fn2173(m, ax)
	a = m.M
	if 0 <= J {
		q = J
		goto e
	}
	s = e
	t = 560
	goto k
t:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		aB = m.G1
		aC = m.G6
		aD = *(*int32)(unsafe.Add(a, uint32(aC)))
		m.Env.PyErr_SetString(m, aD, aB+53309)
		a = m.M
		k = 562
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	P = b + 68
	Q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[117])))
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[118])))
	if x != aE {
		goto z
	}
	R = 24
A:
	S = *(*int32)(unsafe.Add(a, uint32(r+R)))
	if S == 0 {
		goto l
	}
	aH = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, P, -2147483646, 0)
	a = m.M
	d = aH
B:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if d != 0 {
		goto C
	}
	k = 562
	goto c
l:
	aI = m.Env.PyObject_VectorcallDict(m, r, P, int32(-2147483646), int32(0))
	a = m.M
	d = aI
	goto B
z:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aF&8 == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)+28))
	R = aG
	goto A
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = m.G11
	if aJ != aK {
		goto D
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if V <= aL>>1 {
		goto E
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+W<<2)))
	j = aN
n:
	if j != 0 {
		goto q
	}
	s = d
	t = 562
	goto k
D:
	aP = Fn2215(m, d)
	a = m.M
	j = aP
	goto n
E:
	aO = Fn2214(m, d)
	a = m.M
	j = aO
	goto n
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
	aS = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[114])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 92642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107829
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, q+107209, b)
	a = m.M
a:
	O = m.G1
	Fn2071(m, O+92537, 564, O+2406)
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
	Fn2071(m, am+92537, i, am+2406)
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
	X = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[127])))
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
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[128])))
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[118])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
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
	p = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[120])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[121])))
	if E < 1 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ax != 32 {
		goto o
	}
	F = m.G1
	G = E + -1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[121]))) = G
	f = *(*int32)(unsafe.Add(a, uint32(F+927284+G<<2)+1420))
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
	at = Fn2161(m, l3, l1+l2<<2, b+64, b+60, l2, v, as+92642)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 92642
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107829
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+107209, b+32)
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
	Fn2591(m, as+60481, 1196, as+2886)
	a = m.M
	k = i
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 60504
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107829
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+107209, b+32)
	a = m.M
	goto a
f:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = an
	goto b
u:
	au = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[129])))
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
	aw = Fn2694(m, l3, l1+l2<<2, b+64, c, b+76, D, u, av+60504, 1)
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
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[130])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[131])))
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
	Fn2591(m, ag+60481, 1197, ag+2886)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 60504
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107829
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, o+107209, b)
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
	m.Env.PyErr_SetString(m, aM, aK+53462)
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
	ar = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aT = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[133])))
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
	aw = m.Env.PyErr_Format(m, av, l+107209, b)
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
	aS = m.Env.PyErr_Format(m, aR, r+107209, b+32)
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
	T = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[134])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[135])))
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
	aV = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[136])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 60006
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107829
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, s+107209, b)
	a = m.M
b:
	an = m.G1
	Fn3230(m, an+59986, 21, an+1058)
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
	d = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[137])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[138])))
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
	Fn3230(m, ak+59986, n, ak+1058)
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
	ar = Fn3343(m, l3, l1+l2<<2, b+56, b+52, l2, y, aq+60006)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 60006
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107829
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, q+107209, b+32)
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
func Fn3427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, aH, aI, aJ, aK, aL, c, L, aM, d, aN, aO, aP, aQ, N int32
	var aR, O, x, P, y, z, Q, R, A, S, aS, h, T, B, C, U int32
	var aT, V, D, f, aU, aV, aW, p, E, W, F, X, aX, Y, G, Z int32
	var aY, aa, i, H, aZ, I, a0, ab, ac, ad, q, ae, af, a1, a2, a3 int32
	var ag, a4, a5, a6, j, ah, ai, a7, aj, ak, r, al, am, k, an, ao int32
	var a8, ap, aq, ar, a9, as, ba, bb, bc, bd, be, s, bf, J, at, au int32
	var bg, bh, bi, bj, t, av, aw, bk, bl, bm, bn, ax, ay, bo, K, g int32
	var l, az, aA, aB, bp, bq, br, bs, bt, bu, bv, bw, n, o, u, bx int32
	var v, aC, aD, w, aE, aF, e int32
	_, _, _ = a6, bt, bx
	aG = m.G0
	b = aG - 64
	m.G0 = b
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aI)
	if aH == 0 {
		goto w
	}
	aJ = m.G1
	aK = m.G34
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+58629)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
w:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
x:
	aM = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	if l1 == d {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if -1 < aO {
		goto g
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aP&64 == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+84))
	if -1 < N {
		goto m
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aR&64 == 0 {
		goto m
	}
	O = 1
	if l1 == d {
		h = O
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if x == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= P {
		goto A
	}
	T = 0
B:
	I = T
n:
	if I == 0 {
		goto C
	}
y:
	a0 = Fn3430(m, c)
	a = m.M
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
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if 0 <= a0 {
		goto f
	}
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aE = Fn3414(m, l0, w, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(w)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aE != 1 {
		goto D
	}
	e = aF
	goto b
f:
	a9 = m.G5
	if l3 == a9 {
		s = 0
		goto i
	}
	as = 0
	if l3 == as {
		s = as
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bb = m.G28
	if ba == bb {
		s = l3
		goto i
	}
	bc = m.G1
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+68478)
	a = m.M
	goto a
C:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[139])))
	if a2 != a3 {
		goto E
	}
	ag = Fn3427(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	k = ag
j:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if k == 0 {
		goto F
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a8)
	e = k
	goto b
g:
	aZ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	I = aZ
	goto n
m:
	if N&67108864 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= B {
		goto G
	}
	H = 0
q:
	I = H
	goto n
c:
	T = h
	goto B
z:
	A = l1
H:
	if A == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != d {
		A = S
		goto H
	}
	h = O
	goto c
A:
	y = x + 16
	z = P + -1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = base.B2i32(Q == d)
	if Q == d {
		h = R
		goto c
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto J
	}
	h = R
	goto c
I:
	aS = m.G23
	h = base.B2i32(d == aS)
	goto c
G:
	C = d + 16
	U = B
K:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if l1 == aT {
		goto L
	}
	V = U + -1
	if V != 0 {
		C = C + 4
		U = V
		goto K
	}
	D = 0
M:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if -1 < aV {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aW&64 == 0 {
		goto d
	}
	p = 1
	if l1 == f {
		i = p
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if E == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if W < 1 {
		goto d
	}
	F = E + 16
	X = W
O:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if aX == f {
		i = p
		goto e
	}
	Y = X + -1
	if Y == 0 {
		goto d
	}
	F = F + 4
	X = Y
	goto O
L:
	H = 1
	goto q
e:
	H = i
	goto q
P:
	i = 0
	goto e
d:
	aa = D + 1
	if aa != B {
		D = aa
		goto M
	}
	goto P
N:
	G = l1
Q:
	if G == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if Z != f {
		G = Z
		goto Q
	}
	i = p
	goto e
R:
	aY = m.G23
	if f == aY {
		i = p
		goto e
	}
	goto d
S:
	Fn3419(m, l0)
	a = m.M
	goto f
E:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[140])))
	a6 = m.Env.PyObject_GetOptionalAttr(m, c, a5, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto S
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	e = aj
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	r = Fn3393(m, j, b+32|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		k = r
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		k = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = r
	goto j
U:
	ak = 2
	goto V
F:
	ap = 0
	aq = Fn3413(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ap)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 1 {
		e = ar
		goto b
	}
	Fn3415(m, aq, ar, 0)
	a = m.M
	e = ap
	goto b
i:
	bf = m.G5
	if l2 == bf {
		goto W
	}
	J = l2
X:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if au&1073741824 == 0 {
		goto Y
	}
	if J != 0 {
		goto Z
	}
	n = l1
	o = 0
	u = at
k:
	m.Env.PyErr_SetObject(m, u, n)
	a = m.M
	if s == 0 {
		goto aa
	}
	bx = m.Env.PyException_SetTraceback(m, n, s)
	a = m.M
aa:
	if o == 0 {
		goto a
	}
	v = o
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
W:
	J = 0
	goto X
Y:
	if -1 < au {
		goto s
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bj&64 == 0 {
		goto s
	}
	if J == 0 {
		goto ac
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if av&1073741824 == 0 {
		ax = av
		goto t
	}
	aw = 0
	if t != l1 {
		goto ad
	}
	n = l2
	o = aw
	u = l1
	goto k
Z:
	bg = m.G1
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+61986)
	a = m.M
	goto a
s:
	bu = m.G1
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+48297)
	a = m.M
	goto a
l:
	l = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if l == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if bp&64 == 0 {
		goto ae
	}
	n = l
	o = l
	u = l1
	goto k
v:
	if K == 0 {
		goto a
	}
	g = K
	goto l
t:
	if ax&67108864 == 0 {
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ay {
		g = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay + 1
	g = l2
	goto l
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+84))
	ax = bn
	goto t
ac:
	bl = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	K = bl
	goto v
ad:
	bk = m.Env.PyObject_IsSubclass(m, t, l1)
	a = m.M
	switch bk + 1 {
	case 0:
		goto a
	case 1:
		goto ag
	default:
		n = l2
		o = aw
		u = t
		goto k
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bo = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	K = bo
	goto v
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	bq = m.G1
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+97379, b)
	a = m.M
	v = l
	goto ab
D:
	Fn3415(m, aE, aF, 0)
	a = m.M
	e = w
	goto b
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
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aP = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[142])))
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
	ay = m.Env.PyErr_Format(m, ax, k+107209, b)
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
	aO = m.Env.PyErr_Format(m, aN, r+107209, b+32)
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
	l = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[143])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[144])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aG != 68 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[144]))) = T
	n = *(*int32)(unsafe.Add(a, uint32(S+944772+T<<2)+644))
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
	aK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[145])))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[146])))
	aL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[147])))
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
func Fn4605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ak, b, al, r, y, am, an, e, z, ao, ap, aq, ar, as, s int32
	var at, au, av, aw, A, B, C, ax, t, ay, j, D, E, az, aA, aB int32
	var F, c, aC, G, aD, H, aE, aF, h, aG, aH, u, v, I, J, K int32
	var L, N, k, i, O, d, P, Q, R, S, T, U, aI, aJ, aK, aL int32
	var g, V, n, W, aM, aN, X, Y, Z, aa, ab, ac, ad, ae, o, aO int32
	var aP, aQ, af, aR, w, p, ag, f, q, ah, ai, aj, l int32
	var aS int64
	_, _, _ = as, aw, aQ
	x = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	al = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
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
	if l2 != 0 {
		goto h
	}
	y = 0
	am = m.G1
	an = Fn4584(m, l3, l1+l2<<2, b+72, b+68, y, r, am+69489)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an < y {
		goto r
	}
	if e != 0 {
		goto s
	}
	z = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 69489
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, z+97321, b+48)
	a = m.M
a:
	aj = m.G1
	Fn4497(m, aj+69461, 135, aj+1938)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		l = f
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		l = f
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = f
	goto d
i:
	if 1073741823 < w {
		f = p
		goto b
	}
	ag = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		f = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = p
	goto b
c:
	af = m.G1
	Fn4497(m, af+69461, 138, af+1938)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	w = aR
	p = 0
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 69489
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 29282
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, o+107209, b+16)
	a = m.M
	goto a
s:
	C = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[150])))
	t = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[151])))
	ay = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ax, t, ay)
	a = m.M
	if j == 0 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		c = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
	c = j
j:
	aC = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[152])))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if H == 0 {
		goto u
	}
	aE = m.T0[H].(func(*base.Module, int32, int32) int32)(m, e, G)
	a = m.M
	h = aE
v:
	if h == 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G32
	if aG == aH {
		goto x
	}
	N = b + 76
	k = c
	i = 0
	O = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	d = Fn4495(m, k, N, O)
	a = m.M
	if i == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if d == 0 {
		goto f
	}
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[153])))
	if aJ == 0 {
		goto m
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[154])))
	g = Fn4490(m, aL)
	a = m.M
	if g == 0 {
		goto c
	}
	V = m.Env.PyObject_IsInstance(m, d, g)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if V == -1 {
		goto z
	}
	if 1073741823 < n {
		goto n
	}
	W = n + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if V != 0 {
		goto m
	}
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	X = 0
	Fn4532(m, aN, X, X)
	a = m.M
	goto c
r:
	if e == 0 {
		goto a
	}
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
g:
	if l2 != 0 {
		goto h
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 69489
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, s+97321, b)
	a = m.M
	goto a
o:
	f = 0
	goto b
f:
	ae = m.G1
	Fn4497(m, ae+69461, 137, ae+1938)
	a = m.M
	goto o
t:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto A
	}
	az = m.G20
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, E, aA)
	a = m.M
	if aB == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	F = Fn4500(m, t)
	a = m.M
	if F == 0 {
		goto f
	}
	c = F
	goto j
u:
	aF = m.Env.PyObject_GetAttr(m, e, G)
	a = m.M
	h = aF
	goto v
w:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ad = m.G1
	Fn4497(m, ad+69461, 137, ad+1938)
	a = m.M
	goto o
x:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
B:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
C:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto q
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	N = b + 72
	k = u
	i = v
	O = 2
	goto y
z:
	if 1073741823 < n {
		goto c
	}
	aa = n + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
m:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(Y <= 1073741823) {
		f = d
		goto b
	}
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	w = Z
	p = d
	goto i
}
func Fn4848(m *base.Module, l0 int32) {
	a := m.M
	var au, av, aw, ax, ay, az, aA, b, z, A, c, B, C, d, D, E int32
	var e, F, G, f, H, I, g, J, K, h, L, N, i, O, P, j int32
	var Q, R, k, S, T, l, U, V, n, W, X, o, Y, Z, p, aa int32
	var ab, q, ac, ad, r, ae, af, s, ag, ah, t, ai, aj, u, ak, al int32
	var v, am, an, w, ao, ap, x, aq, ar, aB, as, y, aC, at, aD int32
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+196))
	if av == 0 {
		goto a
	}
	aw = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aw != 0 {
		goto a
	}
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if az != ax+2534 {
		goto a
	}
	aA = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aA != 0 {
		goto x
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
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
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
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
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	aB = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[155])))
	if 7 < y {
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if aC != 104 {
		goto y
	}
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[155]))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(at+948100+y<<2)+uint32(_consts[156]))) = l0
	return
x:
	return
y:
	aD = *(*int32)(unsafe.Add(a, uint32(as)+160))
	m.T0[aD].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto x
}
func Fn5272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, E, au, k, F, v, G, w, H, av, aw, x, I, y, J int32
	var l, ax, ay, az, aA, aB, K, z, A, L, aC, N, O, B, e, f int32
	var aD, aE, aF, aG, P, Q, n, C, D, R, aH, S, T, g, aI, aJ int32
	var U, V, W, X, c, Y, Z, aK, o, aL, aM, aa, aN, p, ab, ac int32
	var h, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, i, s int32
	var aO, aP, aQ, t, an, ao, u, ap, aq, ar, j int32
	var aR, as int64
	_, _, _ = az, aI, aQ
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 42639
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+107209, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn5172(m, ar+42612, 11, ar+1420)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 42639
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29282
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, s+107209, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
e:
	Q = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[159])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[160])))
	if R < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aH != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[160]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+954164+T<<2)+408))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	as = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(g))) = as
	aI = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aK = m.G2
	o = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161])))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[162])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[163])))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[164])))
	p = Fn5275(m, aL, aK+2840, aM, c, aa, aa, aN)
	a = m.M
	if p == 0 {
		h = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		j = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		i = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD == 0 {
		i = e
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aE != 0 {
		goto z
	}
	i = e + 1
	goto a
o:
	aA = m.G1
	aB = Fn5273(m, l3, F, b+56, b+72, l2, k, aA+42639)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn5273(m, l3, F, b+56, b+72, l2, k, av+42639)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aG == 0 {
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
	Fn5172(m, ad+42612, 11, ad+1420)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = h
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	U = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto h
}
func Fn5284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, E, au, k, F, v, G, w, H, av, aw, x, I, y, J int32
	var l, ax, ay, az, aA, aB, K, z, A, L, aC, N, O, B, e, f int32
	var aD, aE, aF, aG, P, Q, n, C, D, R, aH, S, T, g, aI, aJ int32
	var U, V, W, X, c, Y, Z, aK, o, aL, aM, aa, aN, p, ab, ac int32
	var h, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, i, s int32
	var aO, aP, aQ, t, an, ao, u, ap, aq, ar, j int32
	var aR, as int64
	_, _, _ = az, aI, aQ
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 42784
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+107209, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn5172(m, ar+42757, 29, ar+1420)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 42784
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29282
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, s+107209, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
e:
	Q = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[167])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[168])))
	if R < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aH != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[168]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+954164+T<<2)+480))
	as = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(g))) = as
	aI = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aK = m.G2
	o = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161])))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[170])))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[164])))
	p = Fn5275(m, aL, aK+2842, aM, c, aa, aa, aN)
	a = m.M
	if p == 0 {
		h = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		j = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		i = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD == 0 {
		i = e
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aE != 0 {
		goto z
	}
	i = e + 1
	goto a
o:
	aA = m.G1
	aB = Fn5273(m, l3, F, b+56, b+72, l2, k, aA+42784)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn5273(m, l3, F, b+56, b+72, l2, k, av+42784)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aG == 0 {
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
	Fn5172(m, ad+42757, 29, ad+1420)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = h
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	U = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto h
}
func Fn5638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, aI, aJ, aK, aL, aM, c, L, aN, d, aO, aP, aQ, aR, N int32
	var aS, O, x, P, y, z, Q, R, A, S, aT, h, T, B, C, U int32
	var aU, V, D, f, aV, aW, aX, p, E, W, F, X, aY, Y, G, Z int32
	var aZ, aa, i, H, a0, I, a1, ab, ac, ad, q, ae, af, a2, a3, a4 int32
	var ag, a5, a6, a7, j, ah, ai, a8, aj, ak, al, r, am, an, k, ao int32
	var ap, a9, aq, ar, as, ba, at, bb, bc, bd, be, bf, s, bg, J, au int32
	var av, bh, bi, bj, bk, t, aw, ax, bl, bm, bn, bo, ay, az, bp, K int32
	var g, l, aA, aB, aC, bq, br, bs, bt, bu, bv, bw, bx, n, o, u int32
	var by, v, aD, aE, w, aF, aG, e int32
	_, _, _ = a7, bu, by
	aH = m.G0
	b = aH - 64
	m.G0 = b
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aJ)
	if aI == 0 {
		goto w
	}
	aK = m.G1
	aL = m.G34
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+58629)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
w:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
x:
	aN = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	if l1 == d {
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+84))
	if -1 < aP {
		goto g
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aQ&64 == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	if -1 < N {
		goto m
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aS&64 == 0 {
		goto m
	}
	O = 1
	if l1 == d {
		h = O
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if x == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= P {
		goto A
	}
	T = 0
B:
	I = T
n:
	if I == 0 {
		goto C
	}
y:
	a1 = Fn5641(m, c)
	a = m.M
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
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if 0 <= a1 {
		goto f
	}
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aF = Fn5626(m, l0, w, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(w)
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aF != 1 {
		goto D
	}
	e = aG
	goto b
f:
	ba = m.G5
	if l3 == ba {
		s = 0
		goto i
	}
	at = 0
	if l3 == at {
		s = at
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bc = m.G28
	if bb == bc {
		s = l3
		goto i
	}
	bd = m.G1
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	m.Env.PyErr_SetString(m, bf, bd+68478)
	a = m.M
	goto a
C:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[171])))
	if a3 != a4 {
		goto E
	}
	ag = Fn5638(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	k = ag
j:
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
	if k == 0 {
		goto F
	}
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a9)
	e = k
	goto b
g:
	a0 = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	I = a0
	goto n
m:
	if N&67108864 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= B {
		goto G
	}
	H = 0
q:
	I = H
	goto n
c:
	T = h
	goto B
z:
	A = l1
H:
	if A == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != d {
		A = S
		goto H
	}
	h = O
	goto c
A:
	y = x + 16
	z = P + -1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = base.B2i32(Q == d)
	if Q == d {
		h = R
		goto c
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto J
	}
	h = R
	goto c
I:
	aT = m.G23
	h = base.B2i32(d == aT)
	goto c
G:
	C = d + 16
	U = B
K:
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if l1 == aU {
		goto L
	}
	V = U + -1
	if V != 0 {
		C = C + 4
		U = V
		goto K
	}
	D = 0
M:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+84))
	if -1 < aW {
		goto d
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aX&64 == 0 {
		goto d
	}
	p = 1
	if l1 == f {
		i = p
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if E == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if W < 1 {
		goto d
	}
	F = E + 16
	X = W
O:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if aY == f {
		i = p
		goto e
	}
	Y = X + -1
	if Y == 0 {
		goto d
	}
	F = F + 4
	X = Y
	goto O
L:
	H = 1
	goto q
e:
	H = i
	goto q
P:
	i = 0
	goto e
d:
	aa = D + 1
	if aa != B {
		D = aa
		goto M
	}
	goto P
N:
	G = l1
Q:
	if G == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if Z != f {
		G = Z
		goto Q
	}
	i = p
	goto e
R:
	aZ = m.G23
	if f == aZ {
		i = p
		goto e
	}
	goto d
S:
	Fn5631(m, l0)
	a = m.M
	goto f
E:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[172])))
	a7 = m.Env.PyObject_GetOptionalAttr(m, c, a6, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto S
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	e = aj
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	al = 0
	r = Fn5607(m, j, b+32|4, ak+base.B2i32(l3 != al)|-2147483648, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		k = r
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		k = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = r
	goto j
U:
	ak = 2
	goto V
F:
	aq = 0
	ar = Fn5625(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar == 1 {
		e = as
		goto b
	}
	Fn5627(m, ar, as, 0)
	a = m.M
	e = aq
	goto b
i:
	bg = m.G5
	if l2 == bg {
		goto W
	}
	J = l2
X:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if av&1073741824 == 0 {
		goto Y
	}
	if J != 0 {
		goto Z
	}
	n = l1
	o = 0
	u = au
k:
	m.Env.PyErr_SetObject(m, u, n)
	a = m.M
	if s == 0 {
		goto aa
	}
	by = m.Env.PyException_SetTraceback(m, n, s)
	a = m.M
aa:
	if o == 0 {
		goto a
	}
	v = o
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
W:
	J = 0
	goto X
Y:
	if -1 < av {
		goto s
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bk&64 == 0 {
		goto s
	}
	if J == 0 {
		goto ac
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if aw&1073741824 == 0 {
		ay = aw
		goto t
	}
	ax = 0
	if t != l1 {
		goto ad
	}
	n = l2
	o = ax
	u = l1
	goto k
Z:
	bh = m.G1
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.Env.PyErr_SetString(m, bj, bh+61986)
	a = m.M
	goto a
s:
	bv = m.G1
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	m.Env.PyErr_SetString(m, bx, bv+48297)
	a = m.M
	goto a
l:
	l = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if l == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if bq&64 == 0 {
		goto ae
	}
	n = l
	o = l
	u = l1
	goto k
v:
	if K == 0 {
		goto a
	}
	g = K
	goto l
t:
	if ay&67108864 == 0 {
		goto af
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < az {
		g = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = az + 1
	g = l2
	goto l
ag:
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+84))
	ay = bo
	goto t
ac:
	bm = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	K = bm
	goto v
ad:
	bl = m.Env.PyObject_IsSubclass(m, t, l1)
	a = m.M
	switch bl + 1 {
	case 0:
		goto a
	case 1:
		goto ag
	default:
		n = l2
		o = ax
		u = t
		goto k
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bp = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	K = bp
	goto v
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	br = m.G1
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, br+97379, b)
	a = m.M
	v = l
	goto ab
D:
	Fn5627(m, aF, aG, 0)
	a = m.M
	e = w
	goto b
}
func Fn5961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, ab, o, b, v, ac, w, r, x, ad, y, z, s, A, B, C int32
	var g, D, E, p, ae, F, q, G, H, h, i, I, J, t, K, L int32
	var e, u, j, d, N, af, O, P, Q, R, S, T, U, V, c, ag int32
	var k, W, X, f, Y, Z, l, n int32
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[173])))
	if l3 != 0 {
		goto i
	}
	o = l0
j:
	b = m.Env.PyImport_GetModule(m, o)
	a = m.M
	if b != 0 {
		goto k
	}
	v = 0
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto l
	}
	w = v
m:
	h = v
	i = w
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = e
		goto b
	}
	if l1 == 0 {
		c = u
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	N = l2 << 2
	if N == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, af, l1, N)
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
o:
	if l2 == 1 {
		c = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
p:
	if l2 == 2 {
		c = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
q:
	if l2 == 3 {
		c = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
	c = d
a:
	if e != 0 {
		k = e
		goto r
	}
	ag = m.Env.PyImport_ImportModuleLevelObject(m, l0, ab, j, c, l4)
	a = m.M
	k = ag
r:
	if c == 0 {
		f = k
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		f = k
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		l = f
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
s:
	t = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		e = t
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		e = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = t
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= 1073741823 {
		goto t
	}
	return 0
k:
	if l1 == 0 {
		goto u
	}
	if l2 == 0 {
		n = b
		goto d
	}
	r = l1
	x = l2
v:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	y = m.Env.PyObject_HasAttrWithError(m, b, ad)
	a = m.M
	if y != 0 {
		goto w
	}
	z = 6
x:
	if y == -1 {
		goto y
	}
	s = z
z:
	if s == 0 {
		goto A
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto s
	}
i:
	o = l3
	goto j
l:
	w = -1
	goto m
u:
	B = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch B + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	C = 0
	g = m.Env.PyUnicode_Substring(m, o, C, B)
	a = m.M
	if g == C {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	p = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if p != 0 {
		q = 1
		goto B
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae != 0 {
		goto C
	}
	F = 0
D:
	q = F
B:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		h = p
		i = q
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		h = p
		i = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
	i = q
	goto f
A:
	A = x + -1
	if A != 0 {
		r = r + 4
		x = A
		goto v
	}
	n = b
	goto d
w:
	z = 0
	goto x
y:
	s = 5
	goto z
C:
	F = -1
	goto D
t:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn6576(m *base.Module, l0 int32) {
	a := m.M
	var au, av, aw, ax, ay, az, aA, b, z, A, c, B, C, d, D, E int32
	var e, F, G, f, H, I, g, J, K, h, L, N, i, O, P, j int32
	var Q, R, k, S, T, l, U, V, n, W, X, o, Y, Z, p, aa int32
	var ab, q, ac, ad, r, ae, af, s, ag, ah, t, ai, aj, u, ak, al int32
	var v, am, an, w, ao, ap, x, aq, ar, aB, as, y, aC, at, aD int32
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+196))
	if av == 0 {
		goto a
	}
	aw = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aw != 0 {
		goto a
	}
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if az != ax+3478 {
		goto a
	}
	aA = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aA != 0 {
		goto x
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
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
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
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
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	aB = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[174])))
	if 7 < y {
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if aC != 96 {
		goto y
	}
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[174]))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(at+963572+y<<2)+uint32(_consts[175]))) = l0
	return
x:
	return
y:
	aD = *(*int32)(unsafe.Add(a, uint32(as)+160))
	m.T0[aD].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto x
}
func Fn6892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, G, av, l, H, v, I, w, J, x, aw, ax, y, K, z int32
	var L, n, ay, az, aA, A, aB, aC, N, B, C, O, aD, P, Q, D int32
	var e, f, aE, aF, aG, aH, R, S, o, E, F, T, aI, U, V, g int32
	var aJ, aK, W, X, Y, Z, c, aa, ab, aL, h, aM, aN, aO, aP, aQ int32
	var p, ac, ad, i, ae, af, ag, ah, ai, aj, d, q, ak, al, r, am int32
	var an, j, s, aR, aS, aT, t, ao, ap, u, aq, ar, as, k int32
	var aU, at int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 68033
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+107209, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn6255(m, as+67996, 2313, as+2714)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 68033
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29282
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+107209, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[178])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[179])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[179]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+963572+V<<2)+uint32(_consts[180])))
	at = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(g))) = at
	aJ = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	p = Fn6695(m, aM, aL+3535, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = p
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		ai = p
		aj = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		k = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto w
	}
	B = l2
	C = b + 72 + l2<<2
	O = N
x:
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD == 0 {
		j = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto x
	}
	D = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = D
	f = b + 72 + D<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	A = 0
	aB = m.G1
	aC = Fn6687(m, l3, H, b+56, A, b+72, l2, l, aB+68033, A)
	a = m.M
	if aC < A {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	aw = m.G1
	ax = Fn6687(m, l3, H, b+56, x, b+72, l2, l, aw+68033, x)
	a = m.M
	if ax < x {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ai
	goto f
h:
	ae = m.G1
	Fn6255(m, ae+67996, 2313, ae+2714)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		d = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 0
	if ag != 0 {
		d = ah
		goto f
	}
	ai = ah
	aj = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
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
	Fn6255(m, al+68033, c, al+2714)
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
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[187])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[188])))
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
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[186])))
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
	m.Env.PyErr_SetString(m, as, aq+68759)
	a = m.M
	c = v
	goto a
B:
	at = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[186])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[189])))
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
func Fn7117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 95317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+107209, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn7008(m, aq+94367, 142, aq+808)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 95317
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29282
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+107209, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[192])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[193])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[193]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+973220+T<<2)+592))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	p = Fn7119(m, aK, aJ+4001, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn7109(m, l3, F, b+56, b+72, l2, l, az+95317)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7109(m, l3, F, b+56, b+72, l2, l, au+95317)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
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
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn7008(m, ac+94367, 142, ac+808)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn7123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 95317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+107209, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn7008(m, aq+94763, 230, aq+808)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 95317
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29282
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+107209, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[199])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[200])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[200]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+973220+T<<2)+628))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	p = Fn7119(m, aK, aJ+4002, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn7109(m, l3, F, b+56, b+72, l2, l, az+95317)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7109(m, l3, F, b+56, b+72, l2, l, au+95317)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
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
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn7008(m, ac+94763, 230, ac+808)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn7126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 95317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+107209, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn7008(m, aq+95160, 318, aq+808)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 95317
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29282
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+107209, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[203])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[204])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[204]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+973220+T<<2)+664))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	p = Fn7119(m, aK, aJ+4003, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn7109(m, l3, F, b+56, b+72, l2, l, az+95317)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7109(m, l3, F, b+56, b+72, l2, l, au+95317)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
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
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn7008(m, ac+95160, 318, ac+808)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn7295(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, k, I, J, K, L, N, O, P, s, h, Q, R int32
	var S, T, U, V, W, X, Y, t, i, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, u, f, ai, aj, ak, al, am, an, ao, ap, aq, v, g, ar int32
	var as, at, au, av, aw, ax, ay, az, w, j, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, x, l, aJ, aK, aL, aM, aN, y, e, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, z, d, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, A, n, bd, be, bf, bg, B, C, D int32
	var p, E, q, F, G, o int32
	var bh, bi, bj int64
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
	k = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	N = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[211])))
	O = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[212])))
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213])))
	s = Fn7313(m, b+44, b+48, N, O, P, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[214]))) = s
	if s == 0 {
		goto a
	}
	h = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	t = Fn7313(m, b+40, b+48, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[211])))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	u = Fn7313(m, b+36, b+48, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	bh = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bh
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227])))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	v = Fn7313(m, b+32, b+48, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	bi = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bi
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[211])))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[227])))
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231])))
	w = Fn7313(m, b+28, b+48, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[232]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[211])))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[227])))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[238])))
	x = Fn7313(m, b+24, b+48, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[239]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[211])))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[241])))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[242])))
	y = Fn7313(m, b+20, b+48, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[243]))) = y
	if y == 0 {
		goto a
	}
	e = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227])))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	z = Fn7313(m, b+16, b+48, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249]))) = z
	if z == 0 {
		goto a
	}
	d = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[252])))
	A = Fn7313(m, b+12, b+48, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	bj = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_rotl(bj, int64(32))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[211])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[227])))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[255])))
	B = Fn7313(m, b+8, b+48, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[256]))) = B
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
func Fn7426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 95317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+107209, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn7312(m, aq+95286, 423, aq+3488)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 95317
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29282
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+107209, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[259])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[260])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[260]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+975092+T<<2)+780))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[261])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[262])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[263])))
	p = Fn7428(m, aK, aJ+4184, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn7418(m, l3, F, b+56, b+72, l2, l, az+95317)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7418(m, l3, F, b+56, b+72, l2, l, au+95317)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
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
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn7312(m, ac+95286, 423, ac+3488)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn8864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aP = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[264])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 82012
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107829
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+107209, b)
	a = m.M
a:
	K = m.G1
	Fn8638(m, K+81993, 1070, K+1614)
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
	Fn8638(m, al+81993, w, al+1614)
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
	L = Fn8865(m, aC, e)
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
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[265])))
	v = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[266])))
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
	aq = Fn8739(m, l3, l1+l2<<2, b+64, b+60, l2, t, ap+82012)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 82012
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107829
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, k+107209, b+32)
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
	J = Fn8634(m, v)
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
	Fn8638(m, ai+81993, h, ai+1614)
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
	P = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[267])))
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
	R = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[268])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[269])))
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
func Fn9095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, E, am, n, F, t, G, u, H, v, an, ao, w, I, x int32
	var J, o, ap, aq, ar, y, as, at, K, z, A, L, au, N, O, B int32
	var e, f, av, aw, ax, ay, P, h, i, g, Q, az, aA, c, R, S int32
	var T, aB, aC, U, V, aD, aE, aF, aG, W, X, Y, aH, aI, j, Z int32
	var aa, C, aJ, p, D, ab, d, ac, ad, ae, af, k, q, aK, aL, aM int32
	var r, ag, ah, s, ai, aj, ak, l int32
	var aN int64
	_, _ = ar, aM
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aN = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto h
	}
	F = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 11427
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+107209, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn8914(m, ak+11417, 103, ak+1770)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 11427
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+107209, b+32)
	a = m.M
	goto b
s:
	k = e + 2
	goto a
t:
	k = e + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	c = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if c != 0 {
		goto v
	}
	T = m.G1
	Fn8914(m, T+11417, 105, T+1770)
	a = m.M
	d = 0
f:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if h == 0 {
		l = d
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		l = d
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		l = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = d
	goto d
l:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 56 + l2<<2
	L = K
x:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 56 + B<<2
y:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		k = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto z
	}
	k = e + 1
	goto a
p:
	y = 0
	as = m.G1
	at = Fn9075(m, l3, F, b+64, y, b+56, l2, n, as+11427, y)
	a = m.M
	if at < y {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = 0
	an = m.G1
	ao = Fn9075(m, l3, F, b+64, v, b+56, l2, n, an+11427, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto i
z:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
v:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[273])))
	if c != aC {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= 1073741823 {
		goto F
	}
	d = c
	goto f
m:
	if 1073741823 < D {
		d = p
		goto f
	}
	ab = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		d = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = p
	goto f
E:
	aD = m.G26
	if c == aD {
		goto n
	}
	aE = m.G14
	if c == aE {
		goto n
	}
	aF = m.G5
	if c != aF {
		goto G
	}
n:
	aG = m.G26
	Y = base.B2i32(c == aG)
H:
	aH = m.G26
	aI = m.G14
	if Y != 0 {
		goto I
	}
	j = aH
J:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		C = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
	C = j
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	p = C
	D = aJ
	goto m
F:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	p = c
	D = V
	goto m
K:
	aa = m.G1
	Fn8914(m, aa+11417, 108, aa+1770)
	a = m.M
	C = W
	goto o
G:
	W = 0
	X = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if X < W {
		goto K
	}
	Y = X
	goto H
I:
	j = aI
	goto J
}
func Fn9098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, E, am, n, F, t, G, u, H, v, an, ao, w, I, x int32
	var J, o, ap, aq, ar, y, as, at, K, z, A, L, au, N, O, B int32
	var e, f, av, aw, ax, ay, P, h, i, g, Q, az, aA, c, R, S int32
	var T, aB, aC, U, V, aD, aE, aF, aG, W, X, Y, aH, aI, j, Z int32
	var aa, C, aJ, p, D, ab, d, ac, ad, ae, af, k, q, aK, aL, aM int32
	var r, ag, ah, s, ai, aj, ak, l int32
	var aN int64
	_, _ = ar, aM
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aN = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto h
	}
	F = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 72343
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+107209, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn8914(m, ak+72333, 124, ak+1770)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 72343
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+107209, b+32)
	a = m.M
	goto b
s:
	k = e + 2
	goto a
t:
	k = e + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	c = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if c != 0 {
		goto v
	}
	T = m.G1
	Fn8914(m, T+72333, 126, T+1770)
	a = m.M
	d = 0
f:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if h == 0 {
		l = d
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		l = d
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		l = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = d
	goto d
l:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 56 + l2<<2
	L = K
x:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 56 + B<<2
y:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		k = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto z
	}
	k = e + 1
	goto a
p:
	y = 0
	as = m.G1
	at = Fn9075(m, l3, F, b+64, y, b+56, l2, n, as+72343, y)
	a = m.M
	if at < y {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = 0
	an = m.G1
	ao = Fn9075(m, l3, F, b+64, v, b+56, l2, n, an+72343, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto i
z:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
v:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[273])))
	if c != aC {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= 1073741823 {
		goto F
	}
	d = c
	goto f
m:
	if 1073741823 < D {
		d = p
		goto f
	}
	ab = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		d = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = p
	goto f
E:
	aD = m.G26
	if c == aD {
		goto n
	}
	aE = m.G14
	if c == aE {
		goto n
	}
	aF = m.G5
	if c != aF {
		goto G
	}
n:
	aG = m.G26
	Y = base.B2i32(c == aG)
H:
	aH = m.G26
	aI = m.G14
	if Y != 0 {
		goto I
	}
	j = aH
J:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		C = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
	C = j
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	p = C
	D = aJ
	goto m
F:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	p = c
	D = V
	goto m
K:
	aa = m.G1
	Fn8914(m, aa+72333, 129, aa+1770)
	a = m.M
	C = W
	goto o
G:
	W = 0
	X = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if X < W {
		goto K
	}
	Y = X
	goto H
I:
	j = aI
	goto J
}
func Fn9101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, E, am, n, F, t, G, u, H, v, an, ao, w, I, x int32
	var J, o, ap, aq, ar, y, as, at, K, z, A, L, au, N, O, B int32
	var e, f, av, aw, ax, ay, P, h, i, g, Q, az, aA, c, R, S int32
	var T, aB, aC, U, V, aD, aE, aF, aG, W, X, Y, aH, aI, j, Z int32
	var aa, C, aJ, p, D, ab, d, ac, ad, ae, af, k, q, aK, aL, aM int32
	var r, ag, ah, s, ai, aj, ak, l int32
	var aN int64
	_, _ = ar, aM
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aN = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto h
	}
	F = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 12489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+107209, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn8914(m, ak+12479, 145, ak+1770)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 12489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+107209, b+32)
	a = m.M
	goto b
s:
	k = e + 2
	goto a
t:
	k = e + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	c = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if c != 0 {
		goto v
	}
	T = m.G1
	Fn8914(m, T+12479, 147, T+1770)
	a = m.M
	d = 0
f:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if h == 0 {
		l = d
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		l = d
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		l = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = d
	goto d
l:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 56 + l2<<2
	L = K
x:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 56 + B<<2
y:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		k = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto z
	}
	k = e + 1
	goto a
p:
	y = 0
	as = m.G1
	at = Fn9075(m, l3, F, b+64, y, b+56, l2, n, as+12489, y)
	a = m.M
	if at < y {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = 0
	an = m.G1
	ao = Fn9075(m, l3, F, b+64, v, b+56, l2, n, an+12489, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto i
z:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
v:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[273])))
	if c != aC {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= 1073741823 {
		goto F
	}
	d = c
	goto f
m:
	if 1073741823 < D {
		d = p
		goto f
	}
	ab = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		d = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = p
	goto f
E:
	aD = m.G26
	if c == aD {
		goto n
	}
	aE = m.G14
	if c == aE {
		goto n
	}
	aF = m.G5
	if c != aF {
		goto G
	}
n:
	aG = m.G26
	Y = base.B2i32(c == aG)
H:
	aH = m.G26
	aI = m.G14
	if Y != 0 {
		goto I
	}
	j = aH
J:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		C = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
	C = j
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	p = C
	D = aJ
	goto m
F:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	p = c
	D = V
	goto m
K:
	aa = m.G1
	Fn8914(m, aa+12479, 150, aa+1770)
	a = m.M
	C = W
	goto o
G:
	W = 0
	X = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if X < W {
		goto K
	}
	Y = X
	goto H
I:
	j = aI
	goto J
}
func Fn9104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, E, am, n, F, t, G, u, H, v, an, ao, w, I, x int32
	var J, o, ap, aq, ar, y, as, at, K, z, A, L, au, N, O, B int32
	var e, f, av, aw, ax, ay, P, h, i, g, Q, az, aA, c, R, S int32
	var T, aB, aC, U, V, aD, aE, aF, aG, W, X, Y, aH, aI, j, Z int32
	var aa, C, aJ, p, D, ab, d, ac, ad, ae, af, k, q, aK, aL, aM int32
	var r, ag, ah, s, ai, aj, ak, l int32
	var aN int64
	_, _ = ar, aM
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aN = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto h
	}
	F = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 73172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+107209, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn8914(m, ak+73162, 166, ak+1770)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 73172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+107209, b+32)
	a = m.M
	goto b
s:
	k = e + 2
	goto a
t:
	k = e + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	c = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if c != 0 {
		goto v
	}
	T = m.G1
	Fn8914(m, T+73162, 168, T+1770)
	a = m.M
	d = 0
f:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if h == 0 {
		l = d
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		l = d
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		l = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = d
	goto d
l:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 56 + l2<<2
	L = K
x:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 56 + B<<2
y:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		k = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto z
	}
	k = e + 1
	goto a
p:
	y = 0
	as = m.G1
	at = Fn9075(m, l3, F, b+64, y, b+56, l2, n, as+73172, y)
	a = m.M
	if at < y {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = 0
	an = m.G1
	ao = Fn9075(m, l3, F, b+64, v, b+56, l2, n, an+73172, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto i
z:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
v:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[273])))
	if c != aC {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= 1073741823 {
		goto F
	}
	d = c
	goto f
m:
	if 1073741823 < D {
		d = p
		goto f
	}
	ab = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		d = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = p
	goto f
E:
	aD = m.G26
	if c == aD {
		goto n
	}
	aE = m.G14
	if c == aE {
		goto n
	}
	aF = m.G5
	if c != aF {
		goto G
	}
n:
	aG = m.G26
	Y = base.B2i32(c == aG)
H:
	aH = m.G26
	aI = m.G14
	if Y != 0 {
		goto I
	}
	j = aH
J:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		C = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
	C = j
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	p = C
	D = aJ
	goto m
F:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	p = c
	D = V
	goto m
K:
	aa = m.G1
	Fn8914(m, aa+73162, 171, aa+1770)
	a = m.M
	C = W
	goto o
G:
	W = 0
	X = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if X < W {
		goto K
	}
	Y = X
	goto H
I:
	j = aI
	goto J
}
func Fn9480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, C, at, u, v, D, w, E, au, av, F, aw, G, ax, H int32
	var x, ay, l, az, aA, aB, n, I, J, o, K, y, z, L, aC, N int32
	var aD, O, g, P, p, A, Q, aE, R, S, c, aF, h, aG, T, U int32
	var V, aH, aI, aJ, q, W, X, Y, aK, Z, aa, ab, ac, d, B, ad int32
	var ae, af, aL, i, aM, aN, aO, aP, aQ, r, ag, ah, j, ai, aj, ak int32
	var al, am, an, e, s, ao, ap, t, aq, ar, k int32
	var aR, f int64
	_, _, _, _ = aB, aF, aG, aJ
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aR = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[278])))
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 75268
	aG = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = h + 7868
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
	V = h + 29282
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, h+107209, b)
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
	Fn9258(m, Y+75232, 443, Y+3054)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		k = e
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		k = e
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = e
	goto c
l:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	e = an
	goto a
h:
	ai = m.G1
	Fn9258(m, ai+75232, 443, ai+3054)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		e = 0
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	al = 0
	if ak != 0 {
		e = al
		goto a
	}
	am = j
	an = al
	goto l
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = A
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = af + 1
z:
	aL = m.G2
	i = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[281])))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[282])))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[283])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[284])))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[285])))
	r = Fn9421(m, aM, aL+5323, aN, d, aO, aP, aQ)
	a = m.M
	if r == 0 {
		j = d
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		e = r
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah == 0 {
		am = d
		an = r
		goto l
	}
	e = r
	goto a
n:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+152))
	Z = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if Z != 0 {
		d = Z
		goto m
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		j = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	j = ac
	goto h
d:
	P = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[279])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[280])))
	if Q < 1 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aE != 60 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[280]))) = S
	c = *(*int32)(unsafe.Add(a, uint32(R+991300+S<<2)+1808))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	aF = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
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
	au = m.G1
	av = Fn9409(m, l3, l1+l2<<2, b+56, b+72, l2, u, au+75268)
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
		g = x
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay != 0 {
		g = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 75268
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107829
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, l+107209, b+32)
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
		g = y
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
	g = O
	goto d
A:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	y = o
	goto o
r:
	T = h + 8549
	goto s
t:
	U = 1
	goto u
v:
	V = h + 107829
	goto w
}
func Fn10329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	aM = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[287])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 87686
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+107209, b)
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
	Fn10082(m, am+86183, 1560, am+1036)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 87686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+107209, b+32)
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
	R = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[288])))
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
	V = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[289])))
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
	Fn10082(m, ac+86183, p, ac+1036)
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
	av = Fn10183(m, l3, F, b+56, y, b+72, l2, l, au+87686, y)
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
	aq = Fn10183(m, l3, F, b+56, v, b+72, l2, l, ap+87686, v)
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
	Fn10082(m, ad+86183, 1561, ad+1036)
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
func Fn10741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	aG = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[291])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 74120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+107209, b)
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
	Fn10672(m, ai+74053, 119, ai+3015)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 74120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29282
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+107209, b+32)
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
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[292])))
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
	Fn10672(m, O+74053, 127, O+3015)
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
	ar = Fn10728(m, l3, A, b+64, b+56, l2, k, aq+74120)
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
	am = Fn10728(m, l3, A, b+64, b+56, l2, k, al+74120)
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
	aA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[294])))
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
	Fn10672(m, Y+74053, 130, Y+3015)
	a = m.M
F:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	n = V
	y = aC
	goto D
}
func Fn11042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	an = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[296])))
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
	aE = m.Env.PyErr_Format(m, aD, g+107209, b)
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
	Fn10794(m, ad+7160, 380, ad+3421)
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
	Fn10794(m, ah+7160, 381, ah+3421)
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
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[298])))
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
	f = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[299])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[300])))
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
	ap = Fn10983(m, l3, l1+l2<<2, b+56, t, b+72, l2, q, ao+7191, t)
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
	j = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[297])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107829
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+107209, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[297])))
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
	aa = g + 107829
	goto x
}
func Fn11070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aL = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[301])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 107829
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, p+107209, b+16)
	a = m.M
a:
	ak = m.G1
	Fn10794(m, ak+26497, 606, ak+3421)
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
	Fn10794(m, af+26497, 612, af+3421)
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
	Fn10794(m, ac+26497, 610, ac+3421)
	a = m.M
	f = g
	goto d
e:
	aC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aC != 0 {
		goto s
	}
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 71180
	aD = m.G17
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, J+68169, b)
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
	I = Fn10801(m, w)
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
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[302])))
	d = Fn10779(m, at, g, g, g, g)
	a = m.M
	if d == g {
		goto r
	}
	D = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[303])))
	w = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[304])))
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
	ao = Fn10983(m, l3, l1+l2<<2, b+80, u, b+76, l2, s, an+26535, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n + 107829
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+107209, b+48)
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
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[305])))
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
	V = Fn10786(m, k, S, T, U)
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
func Fn11077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[306])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107829
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, r+107209, b)
	a = m.M
a:
	ad = m.G1
	Fn10794(m, ad+25729, 676, ad+3421)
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
	Fn10794(m, Z+25729, 680, Z+3421)
	a = m.M
	k = Q
	goto b
e:
	Y = m.G1
	Fn10794(m, Y+25729, 679, Y+3421)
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
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[308])))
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
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[307])))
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
	ah = Fn10983(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, ag+25789, w)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107829
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, p+107209, b+32)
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
	Fn10794(m, V+25729, 680, V+3421)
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
func Fn11488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn11418(m, at+41951, 101, at+1730)
	a = m.M
	n = i
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 42042
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 107829
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, u+107209, b+48)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = ao
	goto b
s:
	av = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[309])))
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
	ax = Fn11479(m, l3, l1+l2<<2, b+80, d, b+92, E, v, aw+42042, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 80213
	aD = m.G17
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, S+68169, b+32)
	a = m.M
D:
	T = 0
	k = T
	l = T
c:
	Fn11405(m, k)
	a = m.M
	Fn11405(m, l)
	a = m.M
	ah = m.G1
	Fn11418(m, ah+41951, 104, ah+1730)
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107829
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, s+107209, b)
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
	m.Env.PyErr_SetString(m, aM, aK+53462)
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
func Fn11628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, e, f int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, g, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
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
	G = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 24160
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+107209, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn11509(m, ar+24123, 133, ar+1690)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 24160
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29282
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+107209, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[312])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[313])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 24 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[313]))) = U
	g = *(*int32)(unsafe.Add(a, uint32(T+1028132+U<<2)+536))
	E = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(g))) = E
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[314])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[315])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[316])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[317])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[318])))
	p = Fn11607(m, aK, aJ+6588, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn11605(m, l3, G, b+56, b+72, l2, l, az+24160)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn11605(m, l3, G, b+56, b+72, l2, l, au+24160)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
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
	Q = e + 4
	if Q != 2 {
		e = Q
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
	Fn11509(m, ad+24123, 133, ad+1690)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn12162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[319])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 90375
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107829
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, p+107209, b)
	a = m.M
a:
	ak = m.G1
	Fn11851(m, ak+90206, 674, ak+1278)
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
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[321])))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aC = m.G33
	if aB == aC {
		d = q
		goto s
	}
	F = Fn12038(m, q, aA)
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
	I = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[322])))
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
	Fn11810(m, u)
	a = m.M
	Fn11810(m, t)
	a = m.M
	Fn11810(m, s)
	a = m.M
	ah = m.G1
	Fn11851(m, ah+90206, 675, ah+1278)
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
	B = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[320])))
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
	ao = Fn12037(m, l3, l1+l2<<2, b+64, b+60, l2, w, an+90375)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 90375
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107829
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+107209, b+32)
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
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[323])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[324])))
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
	aa = Fn12081(m, b+64, 3, aS+aT+1, V<<(uint(W)%32)>>(uint(X)%32)+int32(uint32(V)>>(uint(Y)%32))&Z|(U<<(uint(W)%32)>>(uint(X)%32)+int32(uint32(U)>>(uint(Y)%32))&Z))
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
	P = Fn12163(m, r)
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
	m.Env.PyErr_SetString(m, aN, aL+78037)
	a = m.M
	goto c
}
func Fn12184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, e, f int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, g, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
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
	G = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 73344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+107209, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn11851(m, ar+73321, 788, ar+1278)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 73344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29282
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+107209, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[327])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[328])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 24 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[328]))) = U
	g = *(*int32)(unsafe.Add(a, uint32(T+1029956+U<<2)+4000))
	E = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(g))) = E
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[329])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[330])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[331])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[332])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[333])))
	p = Fn12056(m, aK, aJ+6797, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn12037(m, l3, G, b+56, b+72, l2, l, az+73344)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn12037(m, l3, G, b+56, b+72, l2, l, au+73344)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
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
	Q = e + 4
	if Q != 2 {
		e = Q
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
	Fn11851(m, ad+73321, 788, ad+1278)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn12260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[319])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107829
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, q+107209, b)
	a = m.M
a:
	al = m.G1
	Fn11851(m, al+41116, 1886, al+1278)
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
	y = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[335])))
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
	Fn11810(m, i)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn11810(m, aV)
	a = m.M
	ag = m.G1
	Fn11851(m, ag+41116, j, ag+1278)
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
	F = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[334])))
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
	ap = Fn12037(m, l3, l1+l2<<2, b+64, b+76, l2, v, ao+41169)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107829
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, o+107209, b+32)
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
		aD = Fn12212(m, c, y)
		a = m.M
		d = aD
		goto k
	}
z:
	aE = Fn12213(m, c, y)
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
	Q = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[336])))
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
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[337])))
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
	m.Env.PyErr_SetString(m, aQ, aO+53462)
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[338])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[339])))
	ac = Fn12039(m, b+64, aU)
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
