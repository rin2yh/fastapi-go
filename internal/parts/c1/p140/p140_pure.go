//go:build !arm64 && !amd64

package p140

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p139"
	"unsafe"
)

func Fn522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, s, t, w, u, Y, Z, e, k, aa, ab, ac, l int32
	var x, g, y, n, z, ad, A, B, c, ae, o, af, ag, ah, C, D int32
	var ai, E, F, G, H, I, f, J, aj, p, ak, al, K, am, q, L int32
	var N, h, O, P, Q, R, S, T, d, r, U, V, i int32
	var an, j int64
	_, _, _ = ac, ae, ah
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == v {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 15856
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+105968, b)
	a = m.M
a:
	I = m.G1
	Fn277(m, I+15852, 993, I+2009)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = d
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		i = d
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	d = S
	goto b
d:
	O = m.G1
	Fn277(m, O+15852, 993, O+2009)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		d = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	R = 0
	if Q != 0 {
		d = R
		goto b
	}
	S = R
	T = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	aj = m.G2
	p = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	K = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	q = Fn466(m, ak, aj+34, al, f, K, K, am)
	a = m.M
	if q == 0 {
		h = f
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		d = q
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N == 0 {
		S = q
		T = f
		goto h
	}
	d = q
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		h = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	h = H
	goto d
n:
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
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[1])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	if z < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 40 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+902580+B<<2)+3232))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	ae = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	u = 0
	Y = m.G1
	Z = Fn410(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Y+15856, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < u {
		goto n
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 15856
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, s, t, w, u, Y, Z, e, k, aa, ab, ac, l int32
	var x, g, y, n, z, ad, A, B, c, ae, o, af, ag, ah, C, D int32
	var ai, E, F, G, H, I, f, J, aj, p, ak, al, K, am, q, L int32
	var N, h, O, P, Q, R, S, T, d, r, U, V, i int32
	var an, j int64
	_, _, _ = ac, ae, ah
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == v {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 26092
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+105968, b)
	a = m.M
a:
	I = m.G1
	Fn277(m, I+26088, 1033, I+2009)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = d
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		i = d
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	d = S
	goto b
d:
	O = m.G1
	Fn277(m, O+26088, 1033, O+2009)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		d = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	R = 0
	if Q != 0 {
		d = R
		goto b
	}
	S = R
	T = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	aj = m.G2
	p = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	K = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	q = Fn466(m, ak, aj+36, al, f, K, K, am)
	a = m.M
	if q == 0 {
		h = f
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		d = q
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N == 0 {
		S = q
		T = f
		goto h
	}
	d = q
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		h = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	h = H
	goto d
n:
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
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	if z < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 44 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+902580+B<<2)+3304))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	ae = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	u = 0
	Y = m.G1
	Z = Fn410(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Y+26092, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < u {
		goto n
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 26092
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn747(m *base.Module) int32 {
	a := m.M
	var z, b, k, A, l, B, n, C, D, E, F, G, H, e, I, o int32
	var J, p, K, L, N, O, P, Q, f, R, q, S, r, T, U, V int32
	var W, X, Y, g, Z, s, aa, t, ab, ac, ad, ae, af, ag, h, ah int32
	var u, ai, v, aj, ak, al, am, an, ao, i, ap, w, aq, x, ar, as int32
	var at, au, av, aw, c, ax, ay, j, y, d int32
	_, _, _, _, _, _, _, _, _, _, _, _ = B, G, J, P, S, X, aa, af, ai, an, aq, av
	z = m.G0
	b = z - 96
	m.G0 = b
	k = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	B = m.Env.PyObject_GetOptionalAttr(m, A, l, b+92)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))) = n
		I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
		o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
		J = m.Env.PyObject_GetOptionalAttr(m, I, o, b+92)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(b)+92))
		if p != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))) = p
			R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
			q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
			S = m.Env.PyObject_GetOptionalAttr(m, R, q, b+92)
			a = m.M
			r = *(*int32)(unsafe.Add(a, uint32(b)+92))
			if r != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = r
				Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
				s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
				aa = m.Env.PyObject_GetOptionalAttr(m, Z, s, b+92)
				a = m.M
				t = *(*int32)(unsafe.Add(a, uint32(b)+92))
				if t != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20]))) = t
					ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
					u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
					ai = m.Env.PyObject_GetOptionalAttr(m, ah, u, b+92)
					a = m.M
					v = *(*int32)(unsafe.Add(a, uint32(b)+92))
					if v != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22]))) = v
						ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
						w = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
						aq = m.Env.PyObject_GetOptionalAttr(m, ap, w, b+92)
						a = m.M
						x = *(*int32)(unsafe.Add(a, uint32(b)+92))
						if x != 0 {
							c = m.G1
							ax = m.G33
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = ax
							ay = m.G11
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = ay
							j = m.G9
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = x
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = c + 911192
							y = c + 911028
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = y
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = c + 911328
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = y
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = c + 910716
							d = 0
						} else {
							ar = m.Env.PyErr_Occurred(m)
							a = m.M
							if ar != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
								as = m.G1
								at = m.G17
								au = *(*int32)(unsafe.Add(a, uint32(at)))
								av = m.Env.PyErr_Format(m, au, as+77045, b+80)
								a = m.M
							}
							aw = m.G1
							*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[29]))) = 0
							d = -1
						}
					} else {
						aj = m.Env.PyErr_Occurred(m)
						a = m.M
						if aj != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
							ak = m.G1
							al = m.G17
							am = *(*int32)(unsafe.Add(a, uint32(al)))
							an = m.Env.PyErr_Format(m, am, ak+77045, b+64)
							a = m.M
						}
						ao = m.G1
						*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[22]))) = 0
						d = -1
					}
				} else {
					ab = m.Env.PyErr_Occurred(m)
					a = m.M
					if ab != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
						ac = m.G1
						ad = m.G17
						ae = *(*int32)(unsafe.Add(a, uint32(ad)))
						af = m.Env.PyErr_Format(m, ae, ac+77045, b+48)
						a = m.M
					}
					ag = m.G1
					*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[20]))) = 0
					d = -1
				}
			} else {
				T = m.Env.PyErr_Occurred(m)
				a = m.M
				if T != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
					U = m.G1
					V = m.G17
					W = *(*int32)(unsafe.Add(a, uint32(V)))
					X = m.Env.PyErr_Format(m, W, U+77045, b+32)
					a = m.M
				}
				Y = m.G1
				*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[18]))) = 0
				d = -1
			}
		} else {
			K = m.Env.PyErr_Occurred(m)
			a = m.M
			if K != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
				L = m.G1
				N = m.G17
				O = *(*int32)(unsafe.Add(a, uint32(N)))
				P = m.Env.PyErr_Format(m, O, L+77045, b+16)
				a = m.M
			}
			Q = m.G1
			*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[16]))) = 0
			d = -1
		}
	} else {
		C = m.Env.PyErr_Occurred(m)
		a = m.M
		if C != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			D = m.G1
			E = m.G17
			F = *(*int32)(unsafe.Add(a, uint32(E)))
			G = m.Env.PyErr_Format(m, F, D+77045, b)
			a = m.M
		}
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14]))) = 0
		d = -1
	}
	m.G0 = b + 96
	return d
}
func Fn809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, as, at, au, av, aw, c, E, ax, d, ay, az, aA, aB, F int32
	var aC, G, r, H, s, t, I, J, u, K, aD, g, L, v, w, N int32
	var aE, O, x, f, aF, aG, aH, l, y, P, z, Q, aI, R, A, S int32
	var aJ, T, h, B, aK, C, aL, U, V, W, n, X, Y, aM, aN, aO int32
	var Z, aP, aQ, aR, i, aa, ab, aS, ac, ad, o, ae, af, j, ag, ah int32
	var aT, D, p, ai, aj, aU, aV, k, ak, al, am, an, ao, q, ap, aq int32
	var e int32
	_, _ = aR, aV
	ar = m.G0
	b = ar - 32
	m.G0 = b
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(at)
	if as == 0 {
		goto q
	}
	au = m.G1
	av = m.G34
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+57644)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
r:
	ax = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(ax)))
	if l1 == d {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto f
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aA&64 == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < F {
		goto k
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aC&64 == 0 {
		goto k
	}
	G = 1
	if l1 == d {
		g = G
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= H {
		goto u
	}
	L = 0
v:
	C = L
l:
	if C == 0 {
		goto w
	}
s:
	aL = Fn812(m, c)
	a = m.M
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
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == W {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if 0 <= aL {
		goto e
	}
x:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	ap = Fn794(m, l0, q, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap != 1 {
		goto y
	}
	e = aq
	goto a
e:
	Fn813(m, l1, l2, l3)
	a = m.M
	goto x
w:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[35])))
	if aN != aO {
		goto z
	}
	Z = Fn809(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	j = Z
h:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if j == 0 {
		goto A
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aT)
	e = j
	goto a
f:
	aK = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aK
	goto l
k:
	if F&67108864 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto B
	}
	B = 0
o:
	C = B
	goto l
b:
	L = g
	goto v
t:
	u = l1
C:
	if u == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if K != d {
		u = K
		goto C
	}
	g = G
	goto b
u:
	s = r + 16
	t = H + -1
E:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	J = base.B2i32(I == d)
	if I == d {
		g = J
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto E
	}
	g = J
	goto b
D:
	aD = m.G23
	g = base.B2i32(d == aD)
	goto b
B:
	w = d + 16
	N = v
F:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aE {
		goto G
	}
	O = N + -1
	if O != 0 {
		w = w + 4
		N = O
		goto F
	}
	x = 0
H:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aH&64 == 0 {
		goto c
	}
	l = 1
	if l1 == f {
		h = l
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto I
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if P < 1 {
		goto c
	}
	z = y + 16
	Q = P
J:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if aI == f {
		h = l
		goto d
	}
	R = Q + -1
	if R == 0 {
		goto c
	}
	z = z + 4
	Q = R
	goto J
G:
	B = 1
	goto o
d:
	B = h
	goto o
K:
	h = 0
	goto d
c:
	T = x + 1
	if T != v {
		x = T
		goto H
	}
	goto K
I:
	A = l1
L:
	if A == 0 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != f {
		A = S
		goto L
	}
	h = l
	goto d
M:
	aJ = m.G23
	if f == aJ {
		h = l
		goto d
	}
	goto c
N:
	Fn799(m, l0)
	a = m.M
	goto e
z:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[36])))
	aR = m.Env.PyObject_GetOptionalAttr(m, c, aQ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto O
	}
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
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto N
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ac)
	e = ac
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto P
	}
	ad = 1
Q:
	o = Fn770(m, i, b|4, ad+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		j = o
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		j = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = o
	goto h
P:
	ad = 2
	goto Q
A:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = Fn801(m, aU, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = Fn794(m, l0, k, b+28)
	a = m.M
	if k == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak == 1 {
		e = ao
		goto a
	}
	Fn795(m, ak, ao, 0)
	a = m.M
	e = an
	goto a
y:
	Fn795(m, ap, aq, 0)
	a = m.M
	e = q
	goto a
}
func Fn1618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, O, b, P, r, s, w, Q, R, f, k, S, T, U, l, x int32
	var d, V, y, W, z, X, n, Y, Z, aa, A, B, ab, c, o, ac int32
	var ad, ae, af, C, D, g, E, ag, F, ah, G, ai, aj, e, H, i int32
	var t, h, u, I, J, p, q, K, L, N, j int32
	var ak int64
	_, _ = U, aa
	v = 0
	O = m.G0
	b = O - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	P = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	if l3 == v {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 12453
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 106588
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, n+105968, b)
	a = m.M
a:
	N = m.G1
	Fn1537(m, N+12431, 310, N+1088)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
h:
	o = 0
	if c == o {
		u = o
		goto d
	}
	ac = m.G26
	if c == ac {
		goto i
	}
	ad = m.G14
	if c == ad {
		goto i
	}
	ae = m.G5
	if c != ae {
		goto n
	}
i:
	af = m.G26
	D = base.B2i32(c == af)
o:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != 0 {
		goto p
	}
	if 1073741823 < g {
		goto j
	}
	E = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	ag = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[39])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if G == 0 {
		goto q
	}
	ai = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	e = ai
r:
	H = 0
	if e == H {
		u = H
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
	if i == 1073741823 {
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if i == 0 {
		t = e
		goto k
	}
	h = e
b:
	p = d
	q = h
s:
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		j = q
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	if L != 0 {
		j = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
	goto c
t:
	ab = m.Env.PyObject_GetAttr(m, d, y)
	a = m.M
	c = ab
	goto h
u:
	if f == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	V = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[38])))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(W)+72))
	if z == 0 {
		goto t
	}
	X = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, y)
	a = m.M
	c = X
	goto h
f:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	d = l
	goto e
g:
	Q = m.G1
	R = Fn1584(m, l3, l1+l2<<2, b+64, b+76, l2, r, Q+12453)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R < 0 {
		goto u
	}
	if l2 != 0 {
		d = f
		goto e
	}
	if f != 0 {
		d = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 12453
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	S = m.G16
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, k+105968, b+32)
	a = m.M
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
d:
	Fn1522(m, u)
	a = m.M
	I = m.G1
	Fn1537(m, I+12431, 316, I+1088)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		j = o
		goto c
	}
	p = J
	q = o
	goto s
n:
	C = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= C {
		D = C
		goto o
	}
	u = c
	goto d
k:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = t
	goto b
p:
	if 1073741823 < g {
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	if g == 1073741823 {
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		h = c
		goto b
	}
	t = c
	goto k
q:
	aj = m.Env.PyObject_GetAttr(m, d, F)
	a = m.M
	e = aj
	goto r
}
func Fn1700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, T, b, U, p, q, u, r, V, W, d, i, X, Y, Z, j int32
	var v, c, e, aa, w, ab, x, ac, k, ad, ae, af, y, z, ag, A int32
	var B, C, f, ah, D, ai, E, aj, ak, F, G, H, I, J, K, L int32
	var s, l, n, N, O, o, P, g, Q, R, S, h int32
	var al int64
	_, _ = Z, af
	t = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	U = m.G1
	al = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	if l3 == t {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 106588
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, k+105968, b)
	a = m.M
a:
	S = m.G1
	Fn1655(m, S+84061, 10, S+2352)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
c:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		h = g
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = g
	goto b
d:
	P = m.G1
	Fn1655(m, P+84061, o, P+2352)
	a = m.M
	g = 0
	goto c
h:
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		o = l
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		o = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = l
	goto d
n:
	L = m.G1
	Fn1655(m, L+84061, 11, L+2352)
	a = m.M
	s = 0
	if c == s {
		h = s
		goto b
	}
	g = s
	goto c
i:
	if 0 <= A {
		goto o
	}
	l = 11
	n = e
	goto h
p:
	ag = m.Env.PyObject_SetAttr(m, c, w, e)
	a = m.M
	A = ag
	goto i
q:
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto n
	}
	aa = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[41])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ab)+76))
	if x == 0 {
		goto p
	}
	ac = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, c, w, e)
	a = m.M
	A = ac
	goto i
f:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		c = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
	c = j
	goto e
g:
	r = 0
	V = m.G1
	W = Fn1701(m, l3, l1+l2<<2, b+64, r, b+76, l2, p, V+86488, r)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < r {
		goto q
	}
	if l2 != 0 {
		c = d
		goto e
	}
	if d != 0 {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 106588
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, i+105968, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < u {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = u + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto g
o:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto j
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		o = 12
		goto d
	}
	ah = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[42])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ai)+76))
	if E == 0 {
		goto s
	}
	aj = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, c, D, f)
	a = m.M
	F = aj
t:
	if 0 <= F {
		goto u
	}
	l = 12
	n = f
	goto h
s:
	ak = m.Env.PyObject_SetAttr(m, c, D, f)
	a = m.M
	F = ak
	goto t
u:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		g = I
		goto c
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	g = K
	goto c
}
func Fn2614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, as, at, au, av, aw, c, E, ax, d, ay, az, aA, aB, F int32
	var aC, G, r, H, s, t, I, J, u, K, aD, g, L, v, w, N int32
	var aE, O, x, f, aF, aG, aH, l, y, P, z, Q, aI, R, A, S int32
	var aJ, T, h, B, aK, C, aL, U, V, W, n, X, Y, aM, aN, aO int32
	var Z, aP, aQ, aR, i, aa, ab, aS, ac, ad, o, ae, af, j, ag, ah int32
	var aT, D, p, ai, aj, aU, aV, k, ak, al, am, an, ao, q, ap, aq int32
	var e int32
	_, _ = aR, aV
	ar = m.G0
	b = ar - 32
	m.G0 = b
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(at)
	if as == 0 {
		goto q
	}
	au = m.G1
	av = m.G34
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+57644)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
r:
	ax = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(ax)))
	if l1 == d {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto f
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aA&64 == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < F {
		goto k
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aC&64 == 0 {
		goto k
	}
	G = 1
	if l1 == d {
		g = G
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= H {
		goto u
	}
	L = 0
v:
	C = L
l:
	if C == 0 {
		goto w
	}
s:
	aL = Fn2617(m, c)
	a = m.M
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
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == W {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if 0 <= aL {
		goto e
	}
x:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	ap = Fn2599(m, l0, q, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap != 1 {
		goto y
	}
	e = aq
	goto a
e:
	Fn2618(m, l1, l2, l3)
	a = m.M
	goto x
w:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[43])))
	if aN != aO {
		goto z
	}
	Z = Fn2614(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	j = Z
h:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if j == 0 {
		goto A
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aT)
	e = j
	goto a
f:
	aK = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aK
	goto l
k:
	if F&67108864 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto B
	}
	B = 0
o:
	C = B
	goto l
b:
	L = g
	goto v
t:
	u = l1
C:
	if u == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if K != d {
		u = K
		goto C
	}
	g = G
	goto b
u:
	s = r + 16
	t = H + -1
E:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	J = base.B2i32(I == d)
	if I == d {
		g = J
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto E
	}
	g = J
	goto b
D:
	aD = m.G23
	g = base.B2i32(d == aD)
	goto b
B:
	w = d + 16
	N = v
F:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aE {
		goto G
	}
	O = N + -1
	if O != 0 {
		w = w + 4
		N = O
		goto F
	}
	x = 0
H:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aH&64 == 0 {
		goto c
	}
	l = 1
	if l1 == f {
		h = l
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto I
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if P < 1 {
		goto c
	}
	z = y + 16
	Q = P
J:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if aI == f {
		h = l
		goto d
	}
	R = Q + -1
	if R == 0 {
		goto c
	}
	z = z + 4
	Q = R
	goto J
G:
	B = 1
	goto o
d:
	B = h
	goto o
K:
	h = 0
	goto d
c:
	T = x + 1
	if T != v {
		x = T
		goto H
	}
	goto K
I:
	A = l1
L:
	if A == 0 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != f {
		A = S
		goto L
	}
	h = l
	goto d
M:
	aJ = m.G23
	if f == aJ {
		h = l
		goto d
	}
	goto c
N:
	Fn2604(m, l0)
	a = m.M
	goto e
z:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[44])))
	aR = m.Env.PyObject_GetOptionalAttr(m, c, aQ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto O
	}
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
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto N
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ac)
	e = ac
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto P
	}
	ad = 1
Q:
	o = Fn2575(m, i, b|4, ad+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		j = o
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		j = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = o
	goto h
P:
	ad = 2
	goto Q
A:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = Fn2606(m, aU, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = Fn2599(m, l0, k, b+28)
	a = m.M
	if k == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak == 1 {
		e = ao
		goto a
	}
	Fn2600(m, ak, ao, 0)
	a = m.M
	e = an
	goto a
y:
	Fn2600(m, ap, aq, 0)
	a = m.M
	e = q
	goto a
}
func Fn2749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, d, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, e, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, c, q, T, U, j int32
	var ao, r int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 90724
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+105968, b)
	a = m.M
a:
	I = m.G1
	Fn2583(m, I+90630, 470, I+2886)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = c
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = R
	goto b
d:
	N = m.G1
	Fn2583(m, N+90630, 470, N+2886)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		c = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		c = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	p = Fn2751(m, aj, ai+1296, ak, f, al, am, an)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		c = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	c = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
	if d == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[46])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[47])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 32 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[47]))) = B
	e = *(*int32)(unsafe.Add(a, uint32(A+923956+B<<2)+2484))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	ad = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	u = 0
	X = m.G1
	Y = Fn2685(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+90724, u)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 90724
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn3039(m *base.Module) int32 {
	a := m.M
	var R, b, c, S, T, l, d, U, V, n, o, p, q, r, W, s int32
	var t, X, u, e, Y, Z, aa, v, f, ab, ac, w, g, ad, ae, x int32
	var h, af, ag, y, z, ah, A, B, i, ai, aj, C, D, ak, E, F int32
	var al, G, H, am, I, j, an, J, ao, ap, K, L, N, k, aq, ar int32
	var O, as, at, P, Q int32
	var au, av int64
	R = m.G0
	b = R - 16
	m.G0 = b
	c = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	l = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = l
	if l == 0 {
		goto a
	}
	d = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	n = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[60]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[62]))) = u
	if u == 0 {
		goto a
	}
	e = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	aa = m.G5
	v = m.Env.PySlice_New(m, Y, Z, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = v
	if v == 0 {
		goto a
	}
	f = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[63])))
	A = m.G5
	B = m.Env.PySlice_New(m, ah, A, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[75]))) = B
	if B == 0 {
		goto a
	}
	i = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	C = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[80]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[81]))) = G
	if G == 0 {
		goto a
	}
	H = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	I = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[82]))) = I
	if I == 0 {
		goto a
	}
	j = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	au = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	J = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85]))) = J
	if J == 0 {
		goto a
	}
	ao = m.G14
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = m.G1
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[86]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[88]))) = N
	if N == 0 {
		goto a
	}
	k = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	O = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90]))) = O
	if O == 0 {
		goto a
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	at = m.G1
	P = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[91]))) = P
	if P != 0 {
		Q = 0
		goto b
	}
a:
	Q = -1
b:
	m.G0 = b + 16
	return Q
}
func Fn3153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, V, b, W, s, t, v, X, Y, e, k, Z, aa, ab, l, w int32
	var g, x, n, y, ac, z, A, c, ad, o, ae, af, ag, B, C, ah int32
	var D, E, F, G, H, f, I, ai, p, aj, ak, J, al, q, K, L int32
	var h, N, O, P, Q, R, S, d, r, T, U, i int32
	var am, j int64
	_, _, _ = ab, ad, ag
	u = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	W = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == u {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 19880
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+105968, b)
	a = m.M
a:
	H = m.G1
	Fn3051(m, H+19868, 107, H+1860)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		i = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn3051(m, N+19868, 107, N+1860)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ai = m.G2
	p = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	J = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	q = Fn3155(m, aj, ai+1556, ak, f, J, J, al)
	a = m.M
	if q == 0 {
		h = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = q
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = q
		S = f
		goto h
	}
	d = q
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		h = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	h = G
	goto d
n:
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
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[93])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[94])))
	if y < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 40 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[94]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+928052+A<<2)+1356))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	ad = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	X = m.G1
	Y = Fn3139(m, l3, l1+l2<<2, b+64, b+76, l2, s, X+19880)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < 0 {
		goto n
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 19880
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn3784(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, c, a4, e, a5, a6, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[102])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[108])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[109])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[110])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[111])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[112])))
	ai = m.G5
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[113])))
	am = m.G26
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[114])))
	aq = m.G14
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[115])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[116])))
	ay = m.G14
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[117])))
	aC = m.G26
	aD = m.Env.PyDict_SetItem(m, b, aB, aC)
	a = m.M
	if aD < 0 {
		goto a
	}
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[118])))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aI = m.Env.PyDict_SetItem(m, b, aF, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[119])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[121])))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = m.Env.PyDict_SetItem(m, b, aS, aU)
	a = m.M
	if aV < 0 {
		goto a
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[122])))
	aY = m.G5
	aZ = m.Env.PyDict_SetItem(m, b, aX, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[123])))
	a2 = m.G5
	a3 = m.Env.PyDict_SetItem(m, b, a1, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	a4 = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e {
		goto c
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	return c
b:
	h = m.G1
	Fn3797(m, h+87088, 1239, h+1634)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn3785(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, c, a4, e, a5, a6, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[102])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[108])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[109])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[110])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[111])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[112])))
	ai = m.G5
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[113])))
	am = m.G26
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[114])))
	aq = m.G14
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[115])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[116])))
	ay = m.G14
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[117])))
	aC = m.G26
	aD = m.Env.PyDict_SetItem(m, b, aB, aC)
	a = m.M
	if aD < 0 {
		goto a
	}
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[118])))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aI = m.Env.PyDict_SetItem(m, b, aF, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[119])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[121])))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = m.Env.PyDict_SetItem(m, b, aS, aU)
	a = m.M
	if aV < 0 {
		goto a
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[122])))
	aY = m.G5
	aZ = m.Env.PyDict_SetItem(m, b, aX, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[123])))
	a2 = m.G5
	a3 = m.Env.PyDict_SetItem(m, b, a1, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	a4 = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e {
		goto c
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	return c
b:
	h = m.G1
	Fn3797(m, h+87088, 1427, h+1634)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn3787(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, c, a4, e, a5, a6, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[102])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[108])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[110])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[111])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[112])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[113])))
	ai = m.G26
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[114])))
	am = m.G14
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[115])))
	aq = m.G14
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[116])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[117])))
	ay = m.G26
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[118])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.Env.PyDict_SetItem(m, b, aB, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[119])))
	aH = m.G5
	aI = m.Env.PyDict_SetItem(m, b, aG, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[124])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[121])))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = m.Env.PyDict_SetItem(m, b, aS, aU)
	a = m.M
	if aV < 0 {
		goto a
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[122])))
	aY = m.G5
	aZ = m.Env.PyDict_SetItem(m, b, aX, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[123])))
	a2 = m.G5
	a3 = m.Env.PyDict_SetItem(m, b, a1, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	a4 = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e {
		goto c
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	return c
b:
	h = m.G1
	Fn3797(m, h+87088, 1824, h+1634)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn3788(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, c, a4, e, a5, a6, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[102])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[108])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[110])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[111])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[112])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[113])))
	ai = m.G26
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[114])))
	am = m.G14
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[115])))
	aq = m.G14
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[116])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[117])))
	ay = m.G26
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[118])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.Env.PyDict_SetItem(m, b, aB, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[119])))
	aH = m.G5
	aI = m.Env.PyDict_SetItem(m, b, aG, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[124])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[121])))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = m.Env.PyDict_SetItem(m, b, aS, aU)
	a = m.M
	if aV < 0 {
		goto a
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[122])))
	aY = m.G5
	aZ = m.Env.PyDict_SetItem(m, b, aX, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[123])))
	a2 = m.G5
	a3 = m.Env.PyDict_SetItem(m, b, a1, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	a4 = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e {
		goto c
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	return c
b:
	h = m.G1
	Fn3797(m, h+87088, 2223, h+1634)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn3789(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, c, a4, e, a5, a6, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[102])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[108])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[110])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[111])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[112])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[113])))
	ai = m.G26
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[114])))
	am = m.G14
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[115])))
	aq = m.G14
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[116])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[117])))
	ay = m.G26
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[118])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.Env.PyDict_SetItem(m, b, aB, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[119])))
	aH = m.G5
	aI = m.Env.PyDict_SetItem(m, b, aG, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[124])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[121])))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = m.Env.PyDict_SetItem(m, b, aS, aU)
	a = m.M
	if aV < 0 {
		goto a
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[122])))
	aY = m.G5
	aZ = m.Env.PyDict_SetItem(m, b, aX, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[123])))
	a2 = m.G5
	a3 = m.Env.PyDict_SetItem(m, b, a1, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	a4 = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e {
		goto c
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	return c
b:
	h = m.G1
	Fn3797(m, h+87088, 2627, h+1634)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn3790(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, c, a4, e, a5, a6, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[102])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[108])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[110])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[111])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[112])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[113])))
	ai = m.G26
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[114])))
	am = m.G14
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[115])))
	aq = m.G14
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[116])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[117])))
	ay = m.G26
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[118])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.Env.PyDict_SetItem(m, b, aB, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[119])))
	aH = m.G5
	aI = m.Env.PyDict_SetItem(m, b, aG, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[124])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[121])))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = m.Env.PyDict_SetItem(m, b, aS, aU)
	a = m.M
	if aV < 0 {
		goto a
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[122])))
	aY = m.G5
	aZ = m.Env.PyDict_SetItem(m, b, aX, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[123])))
	a2 = m.G5
	a3 = m.Env.PyDict_SetItem(m, b, a1, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	a4 = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e {
		goto c
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	return c
b:
	h = m.G1
	Fn3797(m, h+87088, 3031, h+1634)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn3791(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, c, a4, e, a5, a6, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[102])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[108])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[110])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[111])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[112])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[113])))
	ai = m.G26
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[114])))
	am = m.G14
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[115])))
	aq = m.G14
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[116])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[117])))
	ay = m.G26
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[118])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.Env.PyDict_SetItem(m, b, aB, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[119])))
	aH = m.G5
	aI = m.Env.PyDict_SetItem(m, b, aG, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[124])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[121])))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = m.Env.PyDict_SetItem(m, b, aS, aU)
	a = m.M
	if aV < 0 {
		goto a
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[122])))
	aY = m.G5
	aZ = m.Env.PyDict_SetItem(m, b, aX, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[123])))
	a2 = m.G5
	a3 = m.Env.PyDict_SetItem(m, b, a1, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	a4 = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e {
		goto c
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	return c
b:
	h = m.G1
	Fn3797(m, h+87088, 3430, h+1634)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn3792(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, c, a4, e, a5, a6, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[102])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[108])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[110])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[111])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[112])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[113])))
	ai = m.G26
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[114])))
	am = m.G14
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[115])))
	aq = m.G14
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[116])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[117])))
	ay = m.G26
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[118])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.Env.PyDict_SetItem(m, b, aB, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[119])))
	aH = m.G5
	aI = m.Env.PyDict_SetItem(m, b, aG, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[124])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[121])))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = m.Env.PyDict_SetItem(m, b, aS, aU)
	a = m.M
	if aV < 0 {
		goto a
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[122])))
	aY = m.G5
	aZ = m.Env.PyDict_SetItem(m, b, aX, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[123])))
	a2 = m.G5
	a3 = m.Env.PyDict_SetItem(m, b, a1, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	a4 = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e {
		goto c
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	return c
b:
	h = m.G1
	Fn3797(m, h+87088, 3829, h+1634)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn3793(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, c, a4, e, a5, a6, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[102])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[108])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[110])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[111])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[112])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[113])))
	ai = m.G26
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[114])))
	am = m.G14
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[115])))
	aq = m.G14
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[116])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[117])))
	ay = m.G26
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[118])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.Env.PyDict_SetItem(m, b, aB, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[119])))
	aH = m.G5
	aI = m.Env.PyDict_SetItem(m, b, aG, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[124])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[121])))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = m.Env.PyDict_SetItem(m, b, aS, aU)
	a = m.M
	if aV < 0 {
		goto a
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[122])))
	aY = m.G5
	aZ = m.Env.PyDict_SetItem(m, b, aX, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[123])))
	a2 = m.G5
	a3 = m.Env.PyDict_SetItem(m, b, a1, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	a4 = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e {
		goto c
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	return c
b:
	h = m.G1
	Fn3797(m, h+87088, 4228, h+1634)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn3794(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, c, a4, e, a5, a6, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[102])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[108])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[110])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[111])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[112])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[113])))
	ai = m.G26
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[114])))
	am = m.G14
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[115])))
	aq = m.G14
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[116])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[117])))
	ay = m.G26
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[118])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.Env.PyDict_SetItem(m, b, aB, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[119])))
	aH = m.G5
	aI = m.Env.PyDict_SetItem(m, b, aG, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[124])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[121])))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = m.Env.PyDict_SetItem(m, b, aS, aU)
	a = m.M
	if aV < 0 {
		goto a
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[122])))
	aY = m.G5
	aZ = m.Env.PyDict_SetItem(m, b, aX, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[123])))
	a2 = m.G5
	a3 = m.Env.PyDict_SetItem(m, b, a1, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	a4 = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e {
		goto c
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	return c
b:
	h = m.G1
	Fn3797(m, h+87088, 4632, h+1634)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn4016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, L, b, N, l, n, r, o, O, P, e, g, Q, R, S, h int32
	var s, c, t, d, u, T, U, V, i, W, X, Y, v, w, x, y int32
	var Z, aa, j, z, A, B, C, D, E, F, ab, ac, ad, G, H, I int32
	var ae, p, k, J, K, f int32
	var af int64
	_, _, _, _ = S, V, Y, ad
	q = 0
	L = m.G0
	b = L - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	N = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	if l3 == q {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 38201
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 106588
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, i+105968, b+32)
	a = m.M
a:
	K = m.G1
	Fn3797(m, K+37860, 5156, K+1634)
	a = m.M
	f = 0
b:
	m.G0 = b + 112
	return f
g:
	if 1073741823 < p {
		f = k
		goto b
	}
	J = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
	goto b
c:
	I = m.G1
	Fn3797(m, I+37860, 5157, I+1634)
	a = m.M
	if c != 0 {
		goto l
	}
	f = 0
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
n:
	y = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if y == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	j = m.Env.PyObject_VectorcallMethod(m, aa, b+96, int32(-2147483645), int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if j == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D <= 1073741823 {
		goto p
	}
	f = c
	goto b
q:
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if d != 0 {
		goto m
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 58882
	T = m.G17
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, u+67114, b)
	a = m.M
	goto c
e:
	if l2 != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
	c = h
	goto d
f:
	o = 0
	O = m.G1
	P = Fn3957(m, l3, l1+l2<<2, b+96, o, b+92, l2, l, O+38201, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if P < o {
		goto q
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g + 38201
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g + 106588
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, g+105968, b+64)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	goto f
o:
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F + 73019
	ab = m.G17
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, F+67114, b+16)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
p:
	E = D + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	p = E
	k = c
	goto g
l:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	p = ae
	k = 0
	goto g
}
func Fn4582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, h, p, O, q, r, d, P, Q, s, t, u, v, c, w, x int32
	var e, i, j, k, l, R, b, S, y, n, z, A, B, C, D, E int32
	var f, F, G, H, I, J, K, g int32
	var L, N int64
	_ = P
	o = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[128])))
	if p < 1 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if O != 20 {
		goto c
	}
	q = m.G1
	r = p + -1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[128]))) = r
	d = *(*int32)(unsafe.Add(a, uint32(q+939780+r<<2)+916))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	L = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(d))) = L
	P = m.Env.PyObject_Init(m, d, h)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < w {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
k:
	e = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	b = m.Env.X_PyObject_GC_New(m, R)
	a = m.M
	if b == 0 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	S = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S + 2403
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
l:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(n)
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if j == n {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if k == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if i == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if l == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = C + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		g = b
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E == 0 {
		J = b
		K = c
		goto h
	}
	g = b
a:
	return g
h:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	g = J
	goto a
b:
	F = m.G1
	Fn4479(m, F+34747, 121, F+1938)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		g = 0
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	I = 0
	if H != 0 {
		g = I
		goto a
	}
	J = I
	K = f
	goto h
c:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+152))
	s = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, h, 0)
	a = m.M
	if s != 0 {
		c = s
		goto i
	}
	t = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < u {
		f = t
		goto b
	}
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(v))) = u + 1
	f = v
	goto b
}
func Fn4984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, j, ah, p, g, d, y, ai, aj, ak, z, al, am, A, B, C int32
	var k, an, D, q, b, l, c, ao, ap, E, aq, r, F, s, G, H int32
	var t, u, I, J, ar, as, at, K, L, N, O, P, n, Q, o, R int32
	var S, T, au, v, av, h, U, aw, ax, V, W, ay, az, aA, w, aB int32
	var i, x, aC, X, Y, aD, Z, aE, aa, aF, ab, aG, aH, e, ac, aI int32
	var ad, ae, f, af int32
	_ = ak
	ag = m.G0
	j = ag - 16
	m.G0 = j
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ah != 0 {
		af = 0
		goto n
	}
	p = 0
	if l2 == p {
		e = p
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d != 0 {
		goto o
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 97778
	ai = m.G43
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, y+10539, j)
	a = m.M
	e = 0
a:
	Fn4597(m, e)
	a = m.M
	ac = 0
	Fn4597(m, ac)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aI == ac {
		f = p
		goto b
	}
	ad = 0
	Fn4929(m, ad)
	a = m.M
	ae = m.G1
	Fn4640(m, ae+37049, 941, ae+1823)
	a = m.M
	f = ad
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4651(m, l0)
	a = m.M
	af = f
n:
	m.G0 = j + 16
	return af
o:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = m.G11
	if z == al {
		goto p
	}
	am = m.G13
	if z != am {
		goto q
	}
p:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A <= 1073741823 {
		goto r
	}
	q = 0
	b = d
	l = 0
g:
	c = q
d:
	if l != 0 {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = m.G11
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao != ap {
		goto t
	}
	if E <= c {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(aq+c<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if F < 1073741824 {
		H = F
		t = r
		goto h
	}
	u = r
i:
	n = c + 1
	Q = u
u:
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	if o == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	T = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[134])))
	v = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[135])))
	av = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, au, v, av)
	a = m.M
	if h == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if U < 1073741824 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax != h {
		c = n
		goto d
	}
f:
	aD = m.G26
	Z = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < Z {
		goto x
	}
	aE = m.G26
	*(*int32)(unsafe.Add(a, uint32(aE))) = Z + 1
x:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = m.G26
	if 1073741823 < aa {
		f = aF
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	aG = m.G26
	if ab != 0 {
		f = aG
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aH = m.G26
	f = aH
	goto b
q:
	C = 0
	k = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if k == C {
		e = C
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)+4))
	D = *(*int32)(unsafe.Add(a, uint32(an)+112))
	if D == 0 {
		e = k
		goto a
	}
	q = -1
	b = k
	l = D
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	B = 0
	q = B
	b = d
	l = B
	goto g
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	N = m.G14
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		f = N
		goto b
	}
	P = m.G14
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	f = P
	goto b
s:
	I = m.T0[l].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if I != 0 {
		n = c
		Q = I
		goto u
	}
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto c
	}
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = Fn4675(m, J, as)
	a = m.M
	if at != 0 {
		goto y
	}
	e = b
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
	u = t
	goto i
t:
	if E <= c {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+16+c<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		u = s
		goto i
	}
	H = G
	t = s
	goto h
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
k:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	X = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if 1073741823 < x {
		goto l
	}
	Y = x + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	if X != i {
		c = n
		goto d
	}
	goto f
v:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto m
	}
	ay = m.G20
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, W, az)
	a = m.M
	if aA != 0 {
		goto z
	}
	e = b
	goto a
w:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	i = h
	x = V
	goto k
m:
	w = Fn4647(m, v)
	a = m.M
	if w != 0 {
		goto A
	}
	e = b
	goto a
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
A:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	i = w
	x = aB
	goto k
l:
	if X != i {
		c = n
		goto d
	}
	goto f
	goto f
}
func Fn5023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, i, x, p, y, q, z, T, U, r, A, s, B int32
	var j, V, W, X, Y, Z, C, t, u, D, aa, E, F, v, c, d int32
	var ab, ac, ad, ae, G, e, f, k, H, I, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 80345
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29034
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+105968, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn4640(m, Q+80318, 1420, Q+1823)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 80345
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29034
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+105968, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn5024(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		h = k
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto q
	}
	v = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		g = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn4906(m, l3, x, b+56, b+72, l2, i, Y+80345)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	T = m.G1
	U = Fn4906(m, l3, x, b+56, b+72, l2, i, T+80345)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn5037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, j, ai, k, l, c, x, aj, ak, al, y, z, am, an, A, B int32
	var q, n, C, ao, D, r, b, o, d, ap, aq, E, ar, s, F, t int32
	var G, H, u, v, I, J, as, at, au, K, L, N, O, P, Q, R int32
	var p, S, T, U, av, w, aw, i, V, W, ax, ay, az, X, e, aA int32
	var Y, Z, aa, aB, ab, aC, ac, aD, ad, aE, aF, g, h, aG, ae, af int32
	var f, ag int32
	_ = al
	ah = m.G0
	j = ah - 16
	m.G0 = j
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ai != 0 {
		ag = 0
		goto m
	}
	k = 0
	if l2 == k {
		g = k
		h = k
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if c != 0 {
		goto n
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(j))) = x + 97778
	aj = m.G43
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, x+10539, j)
	a = m.M
	y = 0
	g = y
	h = y
b:
	Fn4597(m, h)
	a = m.M
	Fn4597(m, g)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aG == 0 {
		f = k
		goto a
	}
	ae = 0
	Fn4929(m, ae)
	a = m.M
	af = m.G1
	Fn4640(m, af+37049, 1592, af+1823)
	a = m.M
	f = ae
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4651(m, l0)
	a = m.M
	ag = f
m:
	m.G0 = j + 16
	return ag
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = m.G11
	if z == am {
		goto o
	}
	an = m.G13
	if z != an {
		goto p
	}
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A <= 1073741823 {
		goto q
	}
	r = 0
	b = c
	o = 0
f:
	d = r
r:
	if o != 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = m.G11
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ap != aq {
		goto t
	}
	if E <= d {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(ar+d<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if F < 1073741824 {
		H = F
		u = s
		goto g
	}
	v = s
h:
	Q = d + 1
	R = v
u:
	p = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	if p == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	U = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[134])))
	w = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[138])))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, av, w, aw)
	a = m.M
	if i == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		e = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	e = i
i:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Y = m.Env.PyObject_IsInstance(m, aA, e)
	a = m.M
	if Y != -1 {
		goto w
	}
	g = e
	h = b
	goto b
p:
	q = 0
	n = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if n == q {
		g = q
		h = q
		goto b
	}
	C = 0
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ao)+112))
	if D == C {
		g = C
		h = n
		goto b
	}
	r = -1
	b = n
	o = D
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	B = 0
	r = B
	b = c
	o = B
	goto f
e:
	g = 0
	h = b
	goto b
j:
	aB = m.G26
	ab = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ab {
		goto x
	}
	aC = m.G26
	*(*int32)(unsafe.Add(a, uint32(aC))) = ab + 1
x:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = m.G26
	if 1073741823 < ac {
		f = aD
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	aE = m.G26
	if ad != 0 {
		f = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aF = m.G26
	f = aF
	goto a
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	N = m.G14
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		f = N
		goto a
	}
	P = m.G14
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	f = P
	goto a
s:
	I = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if I != 0 {
		Q = d
		R = I
		goto u
	}
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto c
	}
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = Fn4675(m, J, at)
	a = m.M
	if au == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
	v = u
	goto h
t:
	if E <= d {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		v = t
		goto h
	}
	H = G
	u = t
	goto g
v:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto y
	}
	ax = m.G20
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, W, ay)
	a = m.M
	if az == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	X = Fn4647(m, w)
	a = m.M
	if X == 0 {
		goto e
	}
	e = X
	goto i
w:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if Y == 0 {
		d = Q
		goto r
	}
	goto j
	goto j
}
func Fn6223(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, c, a4, e, a5, a6, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[142])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[143])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[147])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[148])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[149])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[150])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[151])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[152])))
	ai = m.G26
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[153])))
	am = m.G14
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[154])))
	aq = m.G14
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[155])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[156])))
	ay = m.G26
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[157])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.Env.PyDict_SetItem(m, b, aB, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[158])))
	aH = m.G5
	aI = m.Env.PyDict_SetItem(m, b, aG, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[159])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[160])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[161])))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = m.Env.PyDict_SetItem(m, b, aS, aU)
	a = m.M
	if aV < 0 {
		goto a
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[162])))
	aY = m.G5
	aZ = m.Env.PyDict_SetItem(m, b, aX, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[163])))
	a2 = m.G5
	a3 = m.Env.PyDict_SetItem(m, b, a1, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	a4 = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e {
		goto c
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	return c
b:
	h = m.G1
	Fn6231(m, h+87391, 3916, h+2714)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6224(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, c, a4, e, a5, a6, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[142])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[143])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[147])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[148])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[149])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[150])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[151])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[152])))
	ai = m.G26
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[153])))
	am = m.G14
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[154])))
	aq = m.G14
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[155])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[156])))
	ay = m.G26
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[157])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.Env.PyDict_SetItem(m, b, aB, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[158])))
	aH = m.G5
	aI = m.Env.PyDict_SetItem(m, b, aG, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[159])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[160])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[161])))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = m.Env.PyDict_SetItem(m, b, aS, aU)
	a = m.M
	if aV < 0 {
		goto a
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[162])))
	aY = m.G5
	aZ = m.Env.PyDict_SetItem(m, b, aX, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[163])))
	a2 = m.G5
	a3 = m.Env.PyDict_SetItem(m, b, a1, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	a4 = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e {
		goto c
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	return c
b:
	h = m.G1
	Fn6231(m, h+87391, 4319, h+2714)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6225(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, c, a4, e, a5, a6, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[142])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[143])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[147])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[148])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[149])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[150])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[151])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[152])))
	ai = m.G26
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[153])))
	am = m.G14
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[154])))
	aq = m.G14
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[155])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[156])))
	ay = m.G26
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[157])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.Env.PyDict_SetItem(m, b, aB, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[158])))
	aH = m.G5
	aI = m.Env.PyDict_SetItem(m, b, aG, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[159])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[160])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[161])))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = m.Env.PyDict_SetItem(m, b, aS, aU)
	a = m.M
	if aV < 0 {
		goto a
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[162])))
	aY = m.G5
	aZ = m.Env.PyDict_SetItem(m, b, aX, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[163])))
	a2 = m.G5
	a3 = m.Env.PyDict_SetItem(m, b, a1, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	a4 = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e {
		goto c
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	return c
b:
	h = m.G1
	Fn6231(m, h+87391, 4727, h+2714)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6226(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, c, a4, e, a5, a6, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[142])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[143])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[147])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[148])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[149])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[150])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[151])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[152])))
	ai = m.G26
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[153])))
	am = m.G14
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[154])))
	aq = m.G14
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[155])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[156])))
	ay = m.G26
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[157])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.Env.PyDict_SetItem(m, b, aB, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[158])))
	aH = m.G5
	aI = m.Env.PyDict_SetItem(m, b, aG, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[159])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[160])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[161])))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = m.Env.PyDict_SetItem(m, b, aS, aU)
	a = m.M
	if aV < 0 {
		goto a
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[162])))
	aY = m.G5
	aZ = m.Env.PyDict_SetItem(m, b, aX, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[163])))
	a2 = m.G5
	a3 = m.Env.PyDict_SetItem(m, b, a1, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	a4 = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e {
		goto c
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	return c
b:
	h = m.G1
	Fn6231(m, h+87391, 5135, h+2714)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6227(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, c, a4, e, a5, a6, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[142])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[143])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[147])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[148])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[149])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[150])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[151])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[152])))
	ai = m.G26
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[153])))
	am = m.G14
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[154])))
	aq = m.G14
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[155])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[156])))
	ay = m.G26
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[157])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.Env.PyDict_SetItem(m, b, aB, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[158])))
	aH = m.G5
	aI = m.Env.PyDict_SetItem(m, b, aG, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[159])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[160])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[161])))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = m.Env.PyDict_SetItem(m, b, aS, aU)
	a = m.M
	if aV < 0 {
		goto a
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[162])))
	aY = m.G5
	aZ = m.Env.PyDict_SetItem(m, b, aX, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[163])))
	a2 = m.G5
	a3 = m.Env.PyDict_SetItem(m, b, a1, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	a4 = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e {
		goto c
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	return c
b:
	h = m.G1
	Fn6231(m, h+87391, 5538, h+2714)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6228(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, c, a4, e, a5, a6, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[142])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[143])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[147])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[148])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[149])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[150])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[151])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[152])))
	ai = m.G26
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[153])))
	am = m.G14
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[154])))
	aq = m.G14
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[155])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[156])))
	ay = m.G26
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[157])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.Env.PyDict_SetItem(m, b, aB, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[158])))
	aH = m.G5
	aI = m.Env.PyDict_SetItem(m, b, aG, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[159])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[160])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[161])))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = m.Env.PyDict_SetItem(m, b, aS, aU)
	a = m.M
	if aV < 0 {
		goto a
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[162])))
	aY = m.G5
	aZ = m.Env.PyDict_SetItem(m, b, aX, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[163])))
	a2 = m.G5
	a3 = m.Env.PyDict_SetItem(m, b, a1, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	a4 = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e {
		goto c
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	return c
b:
	h = m.G1
	Fn6231(m, h+87391, 5941, h+2714)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6229(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, c, a4, e, a5, a6, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[142])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[143])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[147])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[148])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[149])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[150])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[151])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[152])))
	ai = m.G26
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[153])))
	am = m.G14
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[154])))
	aq = m.G14
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[155])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[156])))
	ay = m.G26
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[157])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.Env.PyDict_SetItem(m, b, aB, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[158])))
	aH = m.G5
	aI = m.Env.PyDict_SetItem(m, b, aG, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[159])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[160])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[161])))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = m.Env.PyDict_SetItem(m, b, aS, aU)
	a = m.M
	if aV < 0 {
		goto a
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[162])))
	aY = m.G5
	aZ = m.Env.PyDict_SetItem(m, b, aX, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[163])))
	a2 = m.G5
	a3 = m.Env.PyDict_SetItem(m, b, a1, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	a4 = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e {
		goto c
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	return c
b:
	h = m.G1
	Fn6231(m, h+87391, 6349, h+2714)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6230(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, c, a4, e, a5, a6, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[142])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[143])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[147])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[148])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[149])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[150])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[151])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[152])))
	ai = m.G26
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[153])))
	am = m.G14
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[154])))
	aq = m.G14
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[155])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[156])))
	ay = m.G26
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[157])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.Env.PyDict_SetItem(m, b, aB, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[158])))
	aH = m.G5
	aI = m.Env.PyDict_SetItem(m, b, aG, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[159])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[160])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[161])))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = m.Env.PyDict_SetItem(m, b, aS, aU)
	a = m.M
	if aV < 0 {
		goto a
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[162])))
	aY = m.G5
	aZ = m.Env.PyDict_SetItem(m, b, aX, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[163])))
	a2 = m.G5
	a3 = m.Env.PyDict_SetItem(m, b, a1, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	a4 = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e {
		goto c
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	return c
b:
	h = m.G1
	Fn6231(m, h+87391, 6757, h+2714)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, r, s, w, t, Y, Z, e, i, aa, ab, ac, j int32
	var x, f, y, k, z, ad, A, B, l, ae, n, af, ag, ah, C, D int32
	var ai, E, F, G, H, I, c, u, J, K, aj, o, ak, al, am, an int32
	var p, L, N, g, O, P, Q, R, S, T, d, q, U, V, h int32
	var ao int64
	_, _, _ = ac, ae, ah
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 50854
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 106588
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, n+105968, b)
	a = m.M
a:
	I = m.G1
	Fn6231(m, I+50814, 282, I+2714)
	a = m.M
	h = 0
c:
	m.G0 = b + 80
	return h
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		h = d
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		h = d
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		h = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	d = S
	goto b
d:
	O = m.G1
	Fn6231(m, O+50814, 282, O+2714)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		d = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	R = 0
	if Q != 0 {
		d = R
		goto b
	}
	S = R
	T = g
	goto h
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
n:
	aj = m.G2
	o = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[167])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[168])))
	am = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
	an = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[170])))
	p = Fn6698(m, aj+3490, ak, c, al, am, an)
	a = m.M
	if p == 0 {
		g = c
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		d = p
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N == 0 {
		S = p
		T = c
		goto h
	}
	d = p
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+152))
	E = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, k, 0)
	a = m.M
	if E != 0 {
		c = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		g = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	g = H
	goto d
o:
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
e:
	y = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[165])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[166])))
	if z < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ad != 72 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[166]))) = B
	l = *(*int32)(unsafe.Add(a, uint32(A+956260+B<<2)+uint32(_consts[171])))
	base.MemoryFill(m, l, int32(0), int32(72))
	ae = m.Env.PyObject_Init(m, l, k)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	c = l
	goto i
f:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = x + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	f = j
	goto e
g:
	t = 0
	Y = m.G1
	Z = Fn6662(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, Y+50854, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < t {
		goto o
	}
	if l2 != 0 {
		f = e
		goto e
	}
	if e != 0 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 50854
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 106588
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, i+105968, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn6839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, r, s, w, t, X, Y, d, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, e, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, c, q, T, U, j int32
	var ao, u int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 15244
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+105968, b)
	a = m.M
a:
	I = m.G1
	Fn6231(m, I+15212, 2134, I+2714)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = c
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = R
	goto b
d:
	N = m.G1
	Fn6231(m, N+15212, 2134, N+2714)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		c = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		c = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	p = Fn6670(m, aj, ai+3507, ak, f, al, am, an)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		c = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	c = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
	if d == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[173])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[174])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 28 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[174]))) = B
	e = *(*int32)(unsafe.Add(a, uint32(A+956260+B<<2)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	ad = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	t = 0
	X = m.G1
	Y = Fn6662(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, X+15244, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < t {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 15244
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+105968, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn6851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, s, t, w, u, Y, Z, d, j, aa, ab, ac, k int32
	var x, g, y, l, z, ad, A, B, e, ae, n, af, ag, ah, C, D int32
	var ai, E, F, G, H, I, f, J, aj, o, ak, al, K, am, p, L int32
	var N, h, O, P, Q, R, S, T, c, q, U, V, i int32
	var an, r int64
	_, _, _ = ac, ae, ah
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == v {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 24827
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 106588
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, n+105968, b)
	a = m.M
a:
	I = m.G1
	Fn6231(m, I+24811, 2193, I+2714)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		i = c
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		i = c
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	c = S
	goto b
d:
	O = m.G1
	Fn6231(m, O+24811, 2193, O+2714)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		c = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	R = 0
	if Q != 0 {
		c = R
		goto b
	}
	S = R
	T = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	aj = m.G2
	o = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[183])))
	K = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[184])))
	am = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[170])))
	p = Fn6670(m, ak, aj+3508, al, f, K, K, am)
	a = m.M
	if p == 0 {
		h = f
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		c = p
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N == 0 {
		S = p
		T = f
		goto h
	}
	c = p
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+152))
	E = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		h = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	h = H
	goto d
n:
	if d == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	y = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[181])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[182])))
	if z < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ad != 32 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[182]))) = B
	e = *(*int32)(unsafe.Add(a, uint32(A+956260+B<<2)+uint32(_consts[185])))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	ae = m.Env.PyObject_Init(m, e, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	g = k
	goto e
g:
	u = 0
	Y = m.G1
	Z = Fn6662(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Y+24827, u)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < u {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 24827
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 106588
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn6853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, s, t, w, u, Y, Z, e, k, aa, ab, ac, l int32
	var x, h, y, n, z, ad, A, B, c, ae, o, af, ag, ah, C, D int32
	var ai, E, F, G, H, I, f, J, aj, p, ak, al, K, am, q, L int32
	var N, i, O, P, Q, R, S, T, d, r, U, V, j int32
	var an, g int64
	_, _, _ = ac, ae, ah
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == v {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 15129
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+105968, b)
	a = m.M
a:
	I = m.G1
	Fn6231(m, I+15113, 2201, I+2714)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		j = d
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	d = S
	goto b
d:
	O = m.G1
	Fn6231(m, O+15113, 2201, O+2714)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		d = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	R = 0
	if Q != 0 {
		d = R
		goto b
	}
	S = R
	T = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
m:
	aj = m.G2
	p = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[175])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[188])))
	K = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[170])))
	q = Fn6670(m, ak, aj+3509, al, f, K, K, am)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		d = q
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N == 0 {
		S = q
		T = f
		goto h
	}
	d = q
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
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
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[186])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[187])))
	if z < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 48 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[187]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+956260+B<<2)+uint32(_consts[190])))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	ae = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	h = l
	goto e
g:
	u = 0
	Y = m.G1
	Z = Fn6662(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Y+15129, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < u {
		goto n
	}
	if l2 != 0 {
		h = e
		goto e
	}
	if e != 0 {
		h = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 15129
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn6855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, s, t, w, u, Y, Z, e, k, aa, ab, ac, l int32
	var x, g, y, n, z, ad, A, B, c, ae, o, af, ag, ah, C, D int32
	var ai, E, F, G, H, I, f, J, aj, p, ak, al, K, am, q, L int32
	var N, h, O, P, Q, R, S, T, d, r, U, V, i int32
	var an, j int64
	_, _, _ = ac, ae, ah
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == v {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 6388
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+105968, b)
	a = m.M
a:
	I = m.G1
	Fn6231(m, I+6372, 2215, I+2714)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = d
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		i = d
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	d = S
	goto b
d:
	O = m.G1
	Fn6231(m, O+6372, 2215, O+2714)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		d = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	R = 0
	if Q != 0 {
		d = R
		goto b
	}
	S = R
	T = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	aj = m.G2
	p = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[175])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[193])))
	K = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[194])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[170])))
	q = Fn6670(m, ak, aj+3510, al, f, K, K, am)
	a = m.M
	if q == 0 {
		h = f
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		d = q
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N == 0 {
		S = q
		T = f
		goto h
	}
	d = q
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		h = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	h = H
	goto d
n:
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
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[191])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[192])))
	if z < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 44 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[192]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+956260+B<<2)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	ae = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	u = 0
	Y = m.G1
	Z = Fn6662(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Y+6388, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < u {
		goto n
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 6388
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn6879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, s, t, w, u, Y, Z, e, k, aa, ab, ac, l int32
	var x, h, y, n, z, ad, A, B, c, ae, o, af, ag, ah, C, D int32
	var ai, E, F, G, H, I, f, J, aj, p, ak, al, K, am, q, L int32
	var N, i, O, P, Q, R, S, T, d, r, U, V, j int32
	var an, g int64
	_, _, _ = ac, ae, ah
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == v {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 25635
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+105968, b)
	a = m.M
a:
	I = m.G1
	Fn6231(m, I+25619, 2396, I+2714)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		j = d
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	d = S
	goto b
d:
	O = m.G1
	Fn6231(m, O+25619, 2396, O+2714)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		d = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	R = 0
	if Q != 0 {
		d = R
		goto b
	}
	S = R
	T = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
m:
	aj = m.G2
	p = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[175])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[199])))
	K = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[170])))
	q = Fn6670(m, ak, aj+3517, al, f, K, K, am)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		d = q
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N == 0 {
		S = q
		T = f
		goto h
	}
	d = q
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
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
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[197])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[198])))
	if z < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 48 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[198]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+956260+B<<2)+uint32(_consts[201])))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	ae = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	h = l
	goto e
g:
	u = 0
	Y = m.G1
	Z = Fn6662(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Y+25635, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < u {
		goto n
	}
	if l2 != 0 {
		h = e
		goto e
	}
	if e != 0 {
		h = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 25635
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn6906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, e, l, Z, aa, ab, n int32
	var x, g, y, o, z, ac, A, B, c, ad, p, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, q int32
	var K, L, i, N, O, P, Q, R, S, d, r, T, U, j int32
	var ao, k int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 16069
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 106588
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, p+105968, b)
	a = m.M
a:
	I = m.G1
	Fn6231(m, I+16043, 2977, I+2714)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn6231(m, N+16043, 2977, N+2714)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	q = Fn6670(m, aj, ai+3521, ak, f, al, am, an)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = q
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = q
		S = f
		goto h
	}
	d = q
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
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
e:
	y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[202])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[203])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ac != 44 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[203]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+956260+B<<2)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	ad = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto e
g:
	u = 0
	X = m.G1
	Y = Fn6662(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+16069, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
		goto n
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 16069
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106588
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn6921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, r, s, w, t, X, Y, d, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, e, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, c, q, T, U, j int32
	var ao, u int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 24466
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+105968, b)
	a = m.M
a:
	I = m.G1
	Fn6231(m, I+24440, 3315, I+2714)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = c
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = R
	goto b
d:
	N = m.G1
	Fn6231(m, N+24440, 3315, N+2714)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		c = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		c = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	p = Fn6670(m, aj, ai+3525, ak, f, al, am, an)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		c = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	c = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
	if d == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[208])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[209])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 28 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[209]))) = B
	e = *(*int32)(unsafe.Add(a, uint32(A+956260+B<<2)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	ad = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	t = 0
	X = m.G1
	Y = Fn6662(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, X+24466, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < t {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 24466
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+105968, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn6949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, r, s, w, t, X, Y, d, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, e, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, c, q, T, U, j int32
	var ao, u int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 44794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+105968, b)
	a = m.M
a:
	I = m.G1
	Fn6231(m, I+44768, 7166, I+2714)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = c
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = R
	goto b
d:
	N = m.G1
	Fn6231(m, N+44768, 7166, N+2714)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		c = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		c = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	p = Fn6670(m, aj, ai+3526, ak, f, al, am, an)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		c = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	c = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
	if d == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[214])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[215])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 28 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[215]))) = B
	e = *(*int32)(unsafe.Add(a, uint32(A+956260+B<<2)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	ad = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	t = 0
	X = m.G1
	Y = Fn6662(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, X+44794, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < t {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 44794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+105968, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn6951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, r, s, w, t, X, Y, d, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, e, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, c, q, T, U, j int32
	var ao, u int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 47198
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+105968, b)
	a = m.M
a:
	I = m.G1
	Fn6231(m, I+47172, 7182, I+2714)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = c
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = R
	goto b
d:
	N = m.G1
	Fn6231(m, N+47172, 7182, N+2714)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		c = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		c = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[223])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[224])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[225])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	p = Fn6670(m, aj, ai+3527, ak, f, al, am, an)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		c = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	c = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
	if d == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[221])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[222])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 28 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[222]))) = B
	e = *(*int32)(unsafe.Add(a, uint32(A+956260+B<<2)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	ad = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	t = 0
	X = m.G1
	Y = Fn6662(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, X+47198, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < t {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 47198
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+105968, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn6955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, L, b, N, l, n, r, o, O, P, e, g, Q, R, S, h int32
	var s, c, t, d, u, T, U, V, i, W, X, Y, v, w, x, y int32
	var Z, aa, j, z, A, B, C, D, E, F, ab, ac, ad, G, H, I int32
	var ae, p, k, J, K, f int32
	var af int64
	_, _, _, _ = S, V, Y, ad
	q = 0
	L = m.G0
	b = L - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	N = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	if l3 == q {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 38201
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 106588
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, i+105968, b+32)
	a = m.M
a:
	K = m.G1
	Fn6231(m, K+37720, 7245, K+2714)
	a = m.M
	f = 0
b:
	m.G0 = b + 112
	return f
g:
	if 1073741823 < p {
		f = k
		goto b
	}
	J = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
	goto b
c:
	I = m.G1
	Fn6231(m, I+37720, 7246, I+2714)
	a = m.M
	if c != 0 {
		goto l
	}
	f = 0
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
n:
	y = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if y == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	j = m.Env.PyObject_VectorcallMethod(m, aa, b+96, int32(-2147483645), int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if j == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D <= 1073741823 {
		goto p
	}
	f = c
	goto b
q:
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if d != 0 {
		goto m
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 58882
	T = m.G17
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, u+67114, b)
	a = m.M
	goto c
e:
	if l2 != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
	c = h
	goto d
f:
	o = 0
	O = m.G1
	P = Fn6662(m, l3, l1+l2<<2, b+96, o, b+92, l2, l, O+38201, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if P < o {
		goto q
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g + 38201
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g + 106588
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, g+105968, b+64)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	goto f
o:
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F + 65964
	ab = m.G17
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, F+67114, b+16)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
p:
	E = D + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	p = E
	k = c
	goto g
l:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	p = ae
	k = 0
	goto g
}
func Fn7644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, P, b, Q, p, q, t, R, S, d, j, T, U, V, k, u int32
	var c, W, v, X, w, Y, l, Z, aa, ab, x, y, ac, e, z, A int32
	var B, ad, ae, C, af, D, ag, ah, f, E, F, ai, G, aj, ak, n int32
	var al, am, h, H, I, g, J, an, K, L, r, o, N, O, i int32
	var ao int64
	_, _ = V, ab
	s = 0
	P = m.G0
	b = P - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	Q = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == s {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 59563
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 106588
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+105968, b)
	a = m.M
a:
	O = m.G1
	Fn7596(m, O+59535, 148, O+2777)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
g:
	z = 150
	if e == 0 {
		g = z
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ad = m.G5
	if e == ad {
		goto i
	}
	ae = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[231])))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if D == 0 {
		goto m
	}
	ag = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	f = ag
n:
	if f == 0 {
		g = z
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ai = m.G5
	if f == ai {
		goto i
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	n = 151
	al = m.G34
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	h = Fn7595(m, am, b+60, -2147483647)
	a = m.M
	if h == G {
		g = n
		goto b
	}
	Fn7637(m, h)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		g = n
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = n
b:
	J = m.G1
	Fn7596(m, J+59535, g, J+2777)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	r = an
	o = 0
o:
	if 1073741823 < r {
		i = o
		goto c
	}
	N = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		i = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = o
	goto c
p:
	ac = m.Env.PyObject_GetAttr(m, c, v)
	a = m.M
	e = ac
	goto g
q:
	if d == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	W = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[230])))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if w == 0 {
		goto p
	}
	Y = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	e = Y
	goto g
e:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		c = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
	c = k
	goto d
f:
	R = m.G1
	S = Fn7636(m, l3, l1+l2<<2, b+56, b+52, l2, p, R+59563)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S < 0 {
		goto q
	}
	if l2 != 0 {
		c = d
		goto d
	}
	if d != 0 {
		c = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 59563
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 106588
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, j+105968, b+32)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto f
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K <= 1073741823 {
		goto s
	}
	i = c
	goto c
m:
	ah = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	f = ah
	goto n
s:
	L = K + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	r = L
	o = c
	goto o
}
func Fn8321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, e, l, Y, Z, aa, n, w int32
	var g, x, o, y, ab, z, A, c, ac, p, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, q, J int32
	var K, i, L, N, O, P, Q, R, d, r, S, T, j int32
	var an, k int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 50939
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 106588
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, p+105968, b)
	a = m.M
a:
	H = m.G1
	Fn8126(m, H+50916, 191, H+1010)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		j = d
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = Q
	goto b
d:
	L = m.G1
	Fn8126(m, L+50916, 191, L+1010)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		d = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		d = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[237])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	q = Fn8302(m, ai, ah+4634, aj, f, ak, al, am)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		d = q
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = q
		R = f
		goto h
	}
	d = q
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if D != 0 {
		f = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
	goto d
n:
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
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	x = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[234])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[235])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ab != 44 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[235]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+974612+A<<2)+2048))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	ac = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto e
g:
	W = m.G1
	X = Fn8279(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+50939)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 50939
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106588
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, l+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn8355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, i, x, p, y, q, z, T, U, r, A, s, B int32
	var j, V, W, X, Y, Z, C, t, u, D, aa, E, F, v, c, d int32
	var ab, ac, ad, ae, G, e, f, k, H, I, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 48419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29034
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+105968, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn8126(m, Q+48394, 312, Q+1010)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 48419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29034
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+105968, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn8356(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		h = k
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto q
	}
	v = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		g = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn8279(m, l3, x, b+56, b+72, l2, i, Y+48419)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	T = m.G1
	U = Fn8279(m, l3, x, b+56, b+72, l2, i, T+48419)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn8680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, i, x, p, y, q, z, T, U, r, A, s, B int32
	var j, V, W, X, Y, Z, C, t, u, D, aa, E, F, v, c, d int32
	var ab, ac, ad, ae, G, e, f, k, H, I, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 69686
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29034
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+105968, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn8515(m, Q+69667, 495, Q+1614)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 69686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29034
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+105968, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn8681(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		h = k
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto q
	}
	v = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		g = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn8615(m, l3, x, b+56, b+72, l2, i, Y+69686)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	T = m.G1
	U = Fn8615(m, l3, x, b+56, b+72, l2, i, T+69686)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn9043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, i, q, v, X, Y, Z, w, x, l, y, n, c, z, aa, ab int32
	var ac, A, ad, ae, j, s, B, C, D, af, ag, ah, ai, aj, ak, al int32
	var am, E, F, an, k, t, r, G, H, ao, I, ap, aq, ar, o, b int32
	var u, as, J, at, au, K, av, aw, ax, ay, L, d, N, O, p, e int32
	var f, P, g, Q, R, S, T, h int32
	var az, aA, U, V int64
	var aB float64
	_, _ = ac, ar
	W = m.G0
	i = W - 32
	m.G0 = i
	if l2 == 0 {
		goto g
	}
	q = 0
	v = m.Env.PyDict_Size(m, l2)
	a = m.M
	if v < q {
		h = q
		goto a
	}
	if v == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if Y&4 != 0 {
		goto k
	}
	Z = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if Z == 0 {
		h = q
		goto a
	}
k:
	w = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if w == 0 {
		h = q
		goto a
	}
	l = w
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < y {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 1
m:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if c != 0 {
		goto n
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 24859
	aa = m.G17
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, z+67114, i)
	a = m.M
o:
	e = 0
	f = 628
b:
	Fn8749(m, e)
	a = m.M
	P = m.G1
	Fn8790(m, P+41570, f, P+1770)
	a = m.M
	g = 0
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		h = g
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		h = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = g
a:
	m.G0 = i + 32
	return h
g:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x != 0 {
		l = x
		goto l
	}
	h = 0
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(n)+60))
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = t
	if r == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	ao = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if ao != 0 {
		goto p
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I + 48265
	ap = m.G17
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, I+67114, i+16)
	a = m.M
	e = 0
	f = 629
	goto b
n:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = m.G27
	ae = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[245])))
	if A != ad {
		goto q
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s&1 == 0 {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		t = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B + 1
	t = j
	goto e
c:
	if k != 0 {
		t = k
		goto e
	}
	goto o
s:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != 0 {
		goto t
	}
	F = E
u:
	an = m.Env.PyLong_FromLong(m, F+1)
	a = m.M
	k = an
	goto c
q:
	ak = m.G25
	if A != ak {
		goto v
	}
	aB = *(*float64)(unsafe.Add(a, uint32(c)+8))
	al = m.Env.PyFloat_FromDouble(m, base.F64_add(aB, float64(1)))
	a = m.M
	k = al
	goto c
r:
	C = s & 2
	D = int32(uint32(s) >> 3)
	if D == 1 {
		goto s
	}
	if D != 2 {
		goto w
	}
	az = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	U = az<<30 | aA
	if C != 0 {
		goto x
	}
	V = U
y:
	af = m.Env.PyLong_FromLongLong(m, V+1)
	a = m.M
	k = af
	goto c
w:
	ag = m.G27
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	k = aj
	goto c
x:
	V = 0 - U
	goto y
v:
	am = m.Env.PyNumber_InPlaceAdd(m, c, j)
	a = m.M
	k = am
	goto c
t:
	F = 0 - E
	goto u
p:
	o = 629
	b = m.Env.PyDict_Copy(m, l)
	a = m.M
	if b == 0 {
		e = 0
		f = o
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+76))
	as = *(*int32)(unsafe.Add(a, uint32(u)+4))
	J = *(*int32)(unsafe.Add(a, uint32(as)+64))
	if J == 0 {
		goto z
	}
	at = m.G1
	au = m.Env.Py_EnterRecursiveCall(m, at+14034)
	a = m.M
	if au != 0 {
		e = b
		f = o
		goto b
	}
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, u, l1, b)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if K != 0 {
		d = K
		goto i
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av != 0 {
		e = b
		f = o
		goto b
	}
	aw = m.G1
	ax = m.G24
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.Env.PyErr_SetString(m, ay, aw+52893)
	a = m.M
	e = b
	f = o
	goto b
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= p {
		g = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	if p == 1073741823 {
		g = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		g = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = d
	goto d
z:
	L = m.Env.PyObject_Call(m, u, l1, b)
	a = m.M
	if L == 0 {
		e = b
		f = o
		goto b
	}
	d = L
	goto i
}
func Fn9164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, as, at, au, av, aw, c, E, ax, d, ay, az, aA, aB, F int32
	var aC, G, r, H, s, t, I, J, u, K, aD, g, L, v, w, N int32
	var aE, O, x, f, aF, aG, aH, l, y, P, z, Q, aI, R, A, S int32
	var aJ, T, h, B, aK, C, aL, U, V, W, n, X, Y, aM, aN, aO int32
	var Z, aP, aQ, aR, i, aa, ab, aS, ac, ad, o, ae, af, j, ag, ah int32
	var aT, D, p, ai, aj, aU, aV, k, ak, al, am, an, ao, q, ap, aq int32
	var e int32
	_, _ = aR, aV
	ar = m.G0
	b = ar - 32
	m.G0 = b
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(at)
	if as == 0 {
		goto q
	}
	au = m.G1
	av = m.G34
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+57644)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
r:
	ax = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(ax)))
	if l1 == d {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto f
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aA&64 == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < F {
		goto k
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aC&64 == 0 {
		goto k
	}
	G = 1
	if l1 == d {
		g = G
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= H {
		goto u
	}
	L = 0
v:
	C = L
l:
	if C == 0 {
		goto w
	}
s:
	aL = Fn9167(m, c)
	a = m.M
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
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == W {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if 0 <= aL {
		goto e
	}
x:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	ap = Fn9149(m, l0, q, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap != 1 {
		goto y
	}
	e = aq
	goto a
e:
	Fn9168(m, l1, l2, l3)
	a = m.M
	goto x
w:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[246])))
	if aN != aO {
		goto z
	}
	Z = Fn9164(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	j = Z
h:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if j == 0 {
		goto A
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aT)
	e = j
	goto a
f:
	aK = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aK
	goto l
k:
	if F&67108864 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto B
	}
	B = 0
o:
	C = B
	goto l
b:
	L = g
	goto v
t:
	u = l1
C:
	if u == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if K != d {
		u = K
		goto C
	}
	g = G
	goto b
u:
	s = r + 16
	t = H + -1
E:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	J = base.B2i32(I == d)
	if I == d {
		g = J
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto E
	}
	g = J
	goto b
D:
	aD = m.G23
	g = base.B2i32(d == aD)
	goto b
B:
	w = d + 16
	N = v
F:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aE {
		goto G
	}
	O = N + -1
	if O != 0 {
		w = w + 4
		N = O
		goto F
	}
	x = 0
H:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aH&64 == 0 {
		goto c
	}
	l = 1
	if l1 == f {
		h = l
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto I
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if P < 1 {
		goto c
	}
	z = y + 16
	Q = P
J:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if aI == f {
		h = l
		goto d
	}
	R = Q + -1
	if R == 0 {
		goto c
	}
	z = z + 4
	Q = R
	goto J
G:
	B = 1
	goto o
d:
	B = h
	goto o
K:
	h = 0
	goto d
c:
	T = x + 1
	if T != v {
		x = T
		goto H
	}
	goto K
I:
	A = l1
L:
	if A == 0 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != f {
		A = S
		goto L
	}
	h = l
	goto d
M:
	aJ = m.G23
	if f == aJ {
		h = l
		goto d
	}
	goto c
N:
	Fn9154(m, l0)
	a = m.M
	goto e
z:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[247])))
	aR = m.Env.PyObject_GetOptionalAttr(m, c, aQ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto O
	}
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
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto N
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ac)
	e = ac
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto P
	}
	ad = 1
Q:
	o = Fn9126(m, i, b|4, ad+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		j = o
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		j = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = o
	goto h
P:
	ad = 2
	goto Q
A:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = Fn9156(m, aU, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = Fn9149(m, l0, k, b+28)
	a = m.M
	if k == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak == 1 {
		e = ao
		goto a
	}
	Fn9150(m, ak, ao, 0)
	a = m.M
	e = an
	goto a
y:
	Fn9150(m, ap, aq, 0)
	a = m.M
	e = q
	goto a
}
func Fn10123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, n, v, U, w, x, c, V, W, X, Y, Z int32
	var j, y, z, aa, A, B, ab, g, o, C, p, D, E, F, G, h int32
	var H, q, r, s, ac, ad, t, I, ae, af, ag, ah, ai, J, K, aj int32
	var ak, L, al, am, an, ao, ap, N, aq, ar, as, at, d, au, av, aw int32
	var ax, ay, k, O, P, b, az, aA, i, Q, l int32
	var aB, aC, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G25
	if f != R {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G25
	if u != S {
		goto i
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_le(aB, aC) != 0 {
		return 1
	}
c:
	return 0
d:
	return base.B2i32(l < 1)
e:
	if i != 0 {
		goto j
	}
	return 1
k:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = az - aA
	goto e
a:
	return b
b:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if d != 0 {
		goto l
	}
	return -1
h:
	aa = m.G27
	if f != aa {
		goto m
	}
	A = 1
	if l0 == l1 {
		b = A
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G27
	if B != ab {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != o {
		goto o
	}
	h = int32(uint32(g) >> 3)
p:
	if h == 0 {
		b = A
		goto a
	}
	if h == 1 {
		goto k
	}
	H = h<<2 + 8
	q = l0 + H
	r = l1 + H
	s = h
q:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	t = ac - ad
	if uint32(s) < 2 {
		i = t
		goto e
	}
	I = -4
	if t == 0 {
		q = q + I
		r = r + I
		s = s + -1
		goto q
	}
	i = t
	goto e
i:
	T = m.G27
	if u != T {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(n) {
		goto r
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_le(e, base.F64_convert_i32_s(U*(v-n&3))) != 0 {
		b = v
		goto a
	}
	goto c
r:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto s
	}
	if base.F64_le(e, float64(0)) == 0 {
		goto c
	}
	return 1
s:
	w = n & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto t
	}
	x = 1
	if uint32(x) < uint32(w) {
		goto c
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		b = x
		goto a
	}
u:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if c != 0 {
		goto v
	}
	return -1
t:
	if w == 0 {
		return 1
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto u
v:
	V = m.G26
	if c == V {
		goto f
	}
	W = m.G14
	if c == W {
		goto f
	}
	X = m.G5
	if c != X {
		goto w
	}
f:
	Y = m.G26
	j = base.B2i32(c == Y)
x:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		b = j
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
w:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto x
m:
	ag = m.G33
	if f != ag {
		goto y
	}
	if l0 != l1 {
		goto z
	}
	return 1
n:
	ae = m.G25
	if B != ae {
		goto b
	}
	af = Fn10098(m, l0, l1)
	a = m.M
	return af
o:
	C = 3
	p = g & C
	D = o & C
	if !(uint32(p) <= uint32(D)) {
		l = -1
		goto d
	}
	if !(uint32(D) <= uint32(p)) {
		l = 1
		goto d
	}
	E = 3
	F = int32(uint32(g) >> (uint(E) % 32))
	G = (F - int32(uint32(o)>>(uint(E)%32))) * (1 - p)
	if G != 0 {
		l = G
		goto d
	}
	h = F
	goto p
y:
	ak = m.G42
	if f != ak {
		goto A
	}
	if l0 != l1 {
		goto B
	}
	return 1
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = m.G33
	if ah != ai {
		goto b
	}
	J = -1
	K = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if K != J {
		goto C
	}
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj != 0 {
		b = J
		goto a
	}
C:
	return base.B2i32(K < 1)
A:
	ap = m.G38
	if f != ap {
		goto b
	}
	if l0 != l1 {
		goto D
	}
	return 1
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G42
	if L == al {
		am = Fn10124(m, l0, l1)
		a = m.M
		return am
	}
	an = m.G38
	if L != an {
		goto b
	}
	ao = Fn10125(m, l0, l1)
	a = m.M
	return ao
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G38
	if N == aq {
		ar = Fn10126(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G42
	if N != as {
		goto b
	}
	at = Fn10127(m, l0, l1)
	a = m.M
	return at
l:
	au = m.G26
	if d == au {
		goto g
	}
	av = m.G14
	if d == av {
		goto g
	}
	aw = m.G5
	if d != aw {
		goto E
	}
g:
	ax = m.G26
	k = base.B2i32(d == ax)
F:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		b = k
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = k
	goto a
E:
	ay = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	k = ay
	goto F
j:
	if g&2 != 0 {
		goto G
	}
	Q = i
H:
	l = Q
	goto d
G:
	Q = 0 - i
	goto H
}
func Fn10158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, S, b, T, p, q, u, r, U, V, d, l, W, X, Y, n int32
	var v, h, w, Z, s, aa, i, x, o, ab, ac, ad, y, z, A, ae int32
	var af, ag, B, c, ah, C, ai, D, aj, ak, e, E, F, G, H, I int32
	var al, am, j, J, K, L, N, O, an, f, g, P, Q, R, k int32
	var ao int64
	_, _ = Y, ad
	t = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	T = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == t {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 96277
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, o+105968, b)
	a = m.M
a:
	R = m.G1
	Fn9954(m, R+96250, 879, R+1036)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
c:
	if f == 0 {
		k = g
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		k = g
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		k = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = g
	goto b
h:
	Fn9921(m, N)
	a = m.M
	Fn9921(m, L)
	a = m.M
	O = m.G1
	Fn9954(m, O+96250, 883, O+1036)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = an
	g = 0
	goto c
i:
	L = K
	N = 0
	goto h
j:
	K = 0
	goto i
d:
	ah = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[251])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	if D == 0 {
		goto o
	}
	aj = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	e = aj
p:
	if e != 0 {
		goto q
	}
	L = 0
	N = c
	goto h
r:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto s
	}
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_GivenExceptionMatches(m, A, af)
	a = m.M
	if ag == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	B = Fn9957(m, s)
	a = m.M
	if B == 0 {
		goto j
	}
	c = B
	goto d
t:
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[249])))
	s = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[250])))
	aa = *(*int32)(unsafe.Add(a, uint32(s)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, Z, s, aa)
	a = m.M
	if i == 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < x {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = x + 1
	c = i
	goto d
f:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < v {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	h = n
	goto e
g:
	r = 0
	U = m.G1
	V = Fn10054(m, l3, l1+l2<<2, b+64, r, b+76, l2, p, U+96277, r)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V < r {
		goto t
	}
	if l2 != 0 {
		h = d
		goto e
	}
	if d != 0 {
		h = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 96277
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106588
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, l+105968, b+32)
	a = m.M
	goto a
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < u {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = u + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto g
o:
	ak = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	e = ak
	goto p
q:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto k
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	G = m.Env.PyObject_IsInstance(m, h, e)
	a = m.M
	if G == -1 {
		K = e
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	al = m.G14
	am = m.G26
	if G != 0 {
		goto w
	}
	j = al
x:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		f = h
		g = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
	f = h
	g = j
	goto c
w:
	j = am
	goto x
}
func Fn10950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, e, l, Z, aa, ab, n int32
	var x, g, y, o, z, ac, A, B, c, ad, p, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, q int32
	var K, L, i, N, O, P, Q, R, S, d, r, T, U, j int32
	var ao, k int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 20116
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 106588
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, p+105968, b)
	a = m.M
a:
	I = m.G1
	Fn10664(m, I+20084, 693, I+3421)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn10664(m, N+20084, 693, N+3421)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[256])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[257])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[258])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[259])))
	q = Fn10863(m, aj, ai+6031, ak, f, al, am, an)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = q
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = q
		S = f
		goto h
	}
	d = q
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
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
e:
	y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[253])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[254])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ac != 44 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[254]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+1013348+B<<2)+3940))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	ad = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto e
g:
	u = 0
	X = m.G1
	Y = Fn10852(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+20116, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
		goto n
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 20116
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106588
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn10962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, P, b, d, Q, p, q, s, R, S, f, j, T, U, V, k int32
	var t, e, l, W, X, c, u, Y, Z, n, v, r, w, x, y, z int32
	var A, B, C, D, o, aa, ab, ac, E, F, G, g, H, I, J, K int32
	var L, N, O, h int32
	var ad int64
	_, _ = V, ac
	i = 0
	P = m.G0
	b = P - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		h = i
		goto b
	}
	Q = m.G1
	ad = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	if l3 == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, o+105968, b)
	a = m.M
a:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	O = m.G1
	Fn10664(m, O+82464, 779, O+3421)
	a = m.M
	h = i
b:
	m.G0 = b + 64
	return h
d:
	if e == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		h = g
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
	goto b
j:
	G = m.G1
	Fn10664(m, G+82464, 780, G+3421)
	a = m.M
	g = l
	goto d
n:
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[261])))
	c = Fn10656(m, X, b+60, -2147483647, l)
	a = m.M
	if c == l {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, Z, b+56, int32(-2147483646), int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto f
	}
	r = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		x = r
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto f
	}
	x = w
p:
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if n == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto k
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	if A != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	B = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
		g = B
		goto d
	}
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(D))) = C + 1
	g = D
	goto d
g:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < t {
		e = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
	e = k
	goto c
h:
	R = m.G1
	S = Fn10852(m, l3, l1+l2<<2, b+56, d, b+52, l2, p, R+86488, 1)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S < 0 {
		goto n
	}
	if l2 != 0 {
		e = f
		goto c
	}
	if f != 0 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 106588
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, j+105968, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < s {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto h
}
func Fn11277(m *base.Module) int32 {
	a := m.M
	var H, b, p, c, d, I, J, K, L, N, O, P, Q, R, q, r int32
	var l, S, T, U, V, s, e, W, X, Y, Z, aa, ab, ac, t, f int32
	var ad, ae, af, ag, ah, ai, aj, u, g, ak, al, v, am, an, ao, ap int32
	var w, h, aq, x, ar, as, at, au, y, i, av, aw, ax, ay, az, aA int32
	var z, j, aB, A, aC, aD, aE, aF, B, C, D, n, E, o, F, G int32
	var k int32
	H = m.G0
	b = H - 64
	m.G0 = b
	p = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		k = p
		goto b
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[270])))
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[271])))
	q = Fn11288(m, b+28, b+32, P, Q, R, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272]))) = q
	if q == 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	l = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[269])))
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[274])))
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[275])))
	s = Fn11288(m, b+24, b+32, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[276]))) = s
	if s == r {
		goto a
	}
	e = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[269])))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[270])))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[279])))
	t = Fn11288(m, b+20, b+32, aa, ab, ac, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[280]))) = t
	if t == 0 {
		goto a
	}
	f = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[269])))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[270])))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[283])))
	u = Fn11288(m, b+16, b+32, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[269])))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[288])))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[289])))
	w = Fn11288(m, b+12, b+32, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[290]))) = w
	if w == 0 {
		goto a
	}
	h = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[269])))
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[293])))
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[294])))
	y = Fn11288(m, b+8, b+32, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[295]))) = y
	if y == 0 {
		goto a
	}
	i = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[269])))
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[297])))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[298])))
	z = Fn11288(m, b+4, b+32, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[299]))) = z
	if z == 0 {
		goto a
	}
	j = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	A = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[269])))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[301])))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[302])))
	B = Fn11288(m, b, b+32, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[303]))) = B
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		k = 0
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	n = 0
	if D == n {
		G = n
		goto c
	}
	k = n
b:
	m.G0 = b + 64
	return k
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = G
	goto b
a:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		k = p
		goto b
	}
	o = -1
	F = E + o
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		k = o
		goto b
	}
	G = o
	goto c
}
func Fn11921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, V, b, W, s, t, v, X, Y, e, k, Z, aa, ab, l, w int32
	var g, x, n, y, ac, z, A, c, ad, o, ae, af, ag, B, C, ah int32
	var D, E, F, G, H, f, I, ai, p, aj, ak, J, al, q, K, L int32
	var h, N, O, P, Q, R, S, d, r, T, U, i int32
	var am, j int64
	_, _, _ = ab, ad, ag
	u = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	W = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == u {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 71770
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+105968, b)
	a = m.M
a:
	H = m.G1
	Fn11719(m, H+71760, 161, H+1278)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		i = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn11719(m, N+71760, 161, N+1278)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ai = m.G2
	p = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[307])))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[308])))
	J = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[309])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[310])))
	q = Fn11923(m, aj, ai+6674, ak, f, J, J, al)
	a = m.M
	if q == 0 {
		h = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = q
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = q
		S = f
		goto h
	}
	d = q
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		h = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	h = G
	goto d
n:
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
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[305])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[306])))
	if y < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 40 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[306]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+1021700+A<<2)+3820))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	ad = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	X = m.G1
	Y = Fn11904(m, l3, l1+l2<<2, b+64, b+76, l2, s, X+71770)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < 0 {
		goto n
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 71770
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn11950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, n, v, U, w, x, c, V, W, X, Y, Z int32
	var j, y, z, aa, A, B, ab, g, o, C, p, D, E, F, G, h int32
	var H, q, r, s, ac, ad, t, I, ae, af, ag, ah, ai, J, K, aj int32
	var ak, L, al, am, an, ao, ap, N, aq, ar, as, at, d, au, av, aw int32
	var ax, ay, k, O, P, b, az, aA, i, Q, l int32
	var aB, aC, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G25
	if f != R {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G25
	if u != S {
		goto i
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_le(aB, aC) != 0 {
		return 1
	}
c:
	return 0
d:
	return base.B2i32(l < 1)
e:
	if i != 0 {
		goto j
	}
	return 1
k:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = az - aA
	goto e
a:
	return b
b:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if d != 0 {
		goto l
	}
	return -1
h:
	aa = m.G27
	if f != aa {
		goto m
	}
	A = 1
	if l0 == l1 {
		b = A
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G27
	if B != ab {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != o {
		goto o
	}
	h = int32(uint32(g) >> 3)
p:
	if h == 0 {
		b = A
		goto a
	}
	if h == 1 {
		goto k
	}
	H = h<<2 + 8
	q = l0 + H
	r = l1 + H
	s = h
q:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	t = ac - ad
	if uint32(s) < 2 {
		i = t
		goto e
	}
	I = -4
	if t == 0 {
		q = q + I
		r = r + I
		s = s + -1
		goto q
	}
	i = t
	goto e
i:
	T = m.G27
	if u != T {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(n) {
		goto r
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_le(e, base.F64_convert_i32_s(U*(v-n&3))) != 0 {
		b = v
		goto a
	}
	goto c
r:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto s
	}
	if base.F64_le(e, float64(0)) == 0 {
		goto c
	}
	return 1
s:
	w = n & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto t
	}
	x = 1
	if uint32(x) < uint32(w) {
		goto c
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		b = x
		goto a
	}
u:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if c != 0 {
		goto v
	}
	return -1
t:
	if w == 0 {
		return 1
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto u
v:
	V = m.G26
	if c == V {
		goto f
	}
	W = m.G14
	if c == W {
		goto f
	}
	X = m.G5
	if c != X {
		goto w
	}
f:
	Y = m.G26
	j = base.B2i32(c == Y)
x:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		b = j
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
w:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto x
m:
	ag = m.G33
	if f != ag {
		goto y
	}
	if l0 != l1 {
		goto z
	}
	return 1
n:
	ae = m.G25
	if B != ae {
		goto b
	}
	af = Fn11958(m, l0, l1)
	a = m.M
	return af
o:
	C = 3
	p = g & C
	D = o & C
	if !(uint32(p) <= uint32(D)) {
		l = -1
		goto d
	}
	if !(uint32(D) <= uint32(p)) {
		l = 1
		goto d
	}
	E = 3
	F = int32(uint32(g) >> (uint(E) % 32))
	G = (F - int32(uint32(o)>>(uint(E)%32))) * (1 - p)
	if G != 0 {
		l = G
		goto d
	}
	h = F
	goto p
y:
	ak = m.G42
	if f != ak {
		goto A
	}
	if l0 != l1 {
		goto B
	}
	return 1
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = m.G33
	if ah != ai {
		goto b
	}
	J = -1
	K = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if K != J {
		goto C
	}
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj != 0 {
		b = J
		goto a
	}
C:
	return base.B2i32(K < 1)
A:
	ap = m.G38
	if f != ap {
		goto b
	}
	if l0 != l1 {
		goto D
	}
	return 1
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G42
	if L == al {
		am = Fn11959(m, l0, l1)
		a = m.M
		return am
	}
	an = m.G38
	if L != an {
		goto b
	}
	ao = Fn11960(m, l0, l1)
	a = m.M
	return ao
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G38
	if N == aq {
		ar = Fn11961(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G42
	if N != as {
		goto b
	}
	at = Fn11962(m, l0, l1)
	a = m.M
	return at
l:
	au = m.G26
	if d == au {
		goto g
	}
	av = m.G14
	if d == av {
		goto g
	}
	aw = m.G5
	if d != aw {
		goto E
	}
g:
	ax = m.G26
	k = base.B2i32(d == ax)
F:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		b = k
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = k
	goto a
E:
	ay = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	k = ay
	goto F
j:
	if g&2 != 0 {
		goto G
	}
	Q = i
H:
	l = Q
	goto d
G:
	Q = 0 - i
	goto H
}
func Fn11970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, V, b, W, s, t, v, X, Y, e, k, Z, aa, ab, l, w int32
	var g, x, n, y, ac, z, A, c, ad, o, ae, af, ag, B, C, ah int32
	var D, E, F, G, H, f, I, ai, p, aj, ak, J, al, q, K, L int32
	var h, N, O, P, Q, R, S, d, r, T, U, i int32
	var am, j int64
	_, _, _ = ab, ad, ag
	u = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	W = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == u {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 53754
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+105968, b)
	a = m.M
a:
	H = m.G1
	Fn11719(m, H+53744, 252, H+1278)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		i = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn11719(m, N+53744, 252, N+1278)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ai = m.G2
	p = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[307])))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[313])))
	J = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[314])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[310])))
	q = Fn11923(m, aj, ai+6676, ak, f, J, J, al)
	a = m.M
	if q == 0 {
		h = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = q
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = q
		S = f
		goto h
	}
	d = q
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		h = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	h = G
	goto d
n:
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
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[311])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[312])))
	if y < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 44 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[312]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+1021700+A<<2)+3892))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	ad = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	X = m.G1
	Y = Fn11904(m, l3, l1+l2<<2, b+64, b+76, l2, s, X+53754)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < 0 {
		goto n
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 53754
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn12032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, e, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, r int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 15395
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+105968, b)
	a = m.M
a:
	H = m.G1
	Fn11719(m, H+15344, 677, H+1278)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn11719(m, L+15344, 677, L+1278)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[318])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[319])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[320])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[310])))
	p = Fn11923(m, ai, ah+6677, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
	goto d
n:
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[316])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[317])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 32 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[317]))) = A
	e = *(*int32)(unsafe.Add(a, uint32(z+1021700+A<<2)+3928))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	ac = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn11904(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+15395)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 15395
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn12035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, e, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, r int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 90724
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+105968, b)
	a = m.M
a:
	H = m.G1
	Fn11719(m, H+90476, 689, H+1278)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn11719(m, L+90476, 689, L+1278)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[323])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[324])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[325])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[310])))
	p = Fn11923(m, ai, ah+6678, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
	goto d
n:
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[321])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[322])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 32 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[322]))) = A
	e = *(*int32)(unsafe.Add(a, uint32(z+1021700+A<<2)+3964))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	ac = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn11904(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+90724)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 90724
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn12117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, i, x, p, y, q, z, T, U, r, A, s, B int32
	var j, V, W, X, Y, Z, C, t, u, D, aa, E, F, v, c, d int32
	var ab, ac, ad, ae, G, e, f, k, H, I, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 58140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29034
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+105968, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn11719(m, Q+58084, 1648, Q+1278)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 58140
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29034
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+105968, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn12118(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		h = k
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto q
	}
	v = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		g = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn11904(m, l3, x, b+56, b+72, l2, i, Y+58140)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	T = m.G1
	U = Fn11904(m, l3, x, b+56, b+72, l2, i, T+58140)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn12168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, e, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, r int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 15395
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+105968, b)
	a = m.M
a:
	H = m.G1
	Fn11719(m, H+15373, 2346, H+1278)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn11719(m, L+15373, 2346, L+1278)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[330])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[319])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[331])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[310])))
	p = Fn11923(m, ai, ah+6688, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
	goto d
n:
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[328])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[329])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 32 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[329]))) = A
	e = *(*int32)(unsafe.Add(a, uint32(z+1021700+A<<2)+uint32(_consts[332])))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	ac = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn11904(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+15395)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 15395
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn12451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, i, x, p, y, q, z, T, U, r, A, s, B int32
	var j, V, W, X, Y, Z, C, t, u, D, aa, E, F, v, c, d int32
	var ab, ac, ad, ae, G, e, f, k, H, I, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 73331
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29034
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+105968, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn12389(m, Q+73302, 29, Q+2304)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 73331
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29034
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+105968, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn12452(m, l0, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		h = k
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto q
	}
	v = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		g = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn12446(m, l3, x, b+56, b+72, l2, i, Y+73331)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	T = m.G1
	U = Fn12446(m, l3, x, b+56, b+72, l2, i, T+73331)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
