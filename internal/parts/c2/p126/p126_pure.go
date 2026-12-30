//go:build !arm64 && !amd64

package p126

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125"
	"math"
	"unsafe"
)

func Fn209(m *base.Module) int32 {
	a := m.M
	var y, b, k, z, l, A, n, B, C, D, E, F, G, e, H, o int32
	var I, p, J, K, L, N, O, P, f, Q, q, R, r, S, T, U int32
	var V, W, X, g, Y, s, Z, t, aa, ab, ac, ad, ae, af, h, ag int32
	var u, ah, v, ai, aj, ak, al, am, an, i, ao, w, ap, x, aq, ar int32
	var as, at, au, av, c, j, d int32
	_, _, _, _, _, _, _, _, _, _, _, _ = A, F, I, O, R, W, Z, ae, ah, am, ap, au
	y = m.G0
	b = y - 96
	m.G0 = b
	k = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[1])))
	A = m.Env.PyObject_GetOptionalAttr(m, z, l, b+92)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))) = n
		H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
		o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
		I = m.Env.PyObject_GetOptionalAttr(m, H, o, b+92)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(b)+92))
		if p != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))) = p
			Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
			q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
			R = m.Env.PyObject_GetOptionalAttr(m, Q, q, b+92)
			a = m.M
			r = *(*int32)(unsafe.Add(a, uint32(b)+92))
			if r != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))) = r
				Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
				s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
				Z = m.Env.PyObject_GetOptionalAttr(m, Y, s, b+92)
				a = m.M
				t = *(*int32)(unsafe.Add(a, uint32(b)+92))
				if t != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = t
					ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
					u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
					ah = m.Env.PyObject_GetOptionalAttr(m, ag, u, b+92)
					a = m.M
					v = *(*int32)(unsafe.Add(a, uint32(b)+92))
					if v != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))) = v
						ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
						w = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
						ap = m.Env.PyObject_GetOptionalAttr(m, ao, w, b+92)
						a = m.M
						x = *(*int32)(unsafe.Add(a, uint32(b)+92))
						if x != 0 {
							c = m.G1
							j = m.G10
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = x
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = c + 786168
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = c + 785808
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = c + 785580
							d = 0
						} else {
							aq = m.Env.PyErr_Occurred(m)
							a = m.M
							if aq != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
								ar = m.G1
								as = m.G14
								at = *(*int32)(unsafe.Add(a, uint32(as)))
								au = m.Env.PyErr_Format(m, at, ar+56908, b+80)
								a = m.M
							}
							av = m.G1
							*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[15]))) = 0
							d = -1
						}
					} else {
						ai = m.Env.PyErr_Occurred(m)
						a = m.M
						if ai != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
							aj = m.G1
							ak = m.G14
							al = *(*int32)(unsafe.Add(a, uint32(ak)))
							am = m.Env.PyErr_Format(m, al, aj+56908, b+64)
							a = m.M
						}
						an = m.G1
						*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[10]))) = 0
						d = -1
					}
				} else {
					aa = m.Env.PyErr_Occurred(m)
					a = m.M
					if aa != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
						ab = m.G1
						ac = m.G14
						ad = *(*int32)(unsafe.Add(a, uint32(ac)))
						ae = m.Env.PyErr_Format(m, ad, ab+56908, b+48)
						a = m.M
					}
					af = m.G1
					*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[8]))) = 0
					d = -1
				}
			} else {
				S = m.Env.PyErr_Occurred(m)
				a = m.M
				if S != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
					T = m.G1
					U = m.G14
					V = *(*int32)(unsafe.Add(a, uint32(U)))
					W = m.Env.PyErr_Format(m, V, T+56908, b+32)
					a = m.M
				}
				X = m.G1
				*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6]))) = 0
				d = -1
			}
		} else {
			J = m.Env.PyErr_Occurred(m)
			a = m.M
			if J != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
				K = m.G1
				L = m.G14
				N = *(*int32)(unsafe.Add(a, uint32(L)))
				O = m.Env.PyErr_Format(m, N, K+56908, b+16)
				a = m.M
			}
			P = m.G1
			*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4]))) = 0
			d = -1
		}
	} else {
		B = m.Env.PyErr_Occurred(m)
		a = m.M
		if B != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			C = m.G1
			D = m.G14
			E = *(*int32)(unsafe.Add(a, uint32(D)))
			F = m.Env.PyErr_Format(m, E, C+56908, b)
			a = m.M
		}
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2]))) = 0
		d = -1
	}
	m.G0 = b + 96
	return d
}
func Fn381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, R, b, S, t, u, z, v, T, U, e, i, V, W, X, j int32
	var A, d, Y, B, Z, C, aa, k, ab, ac, ad, D, E, ae, l, f int32
	var af, F, ag, G, ah, ai, c, w, aj, ak, H, I, J, al, n, x int32
	var K, g, o, p, q, L, N, r, s, O, P, Q, h int32
	var am int64
	_, _ = X, ad
	y = 0
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	S = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == y {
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
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 87987
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104795
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, k+104387, b)
	a = m.M
a:
	Q = m.G1
	Fn225(m, Q+87859, 187, Q+2828)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
h:
	f = 0
	if l == f {
		p = f
		q = f
		goto c
	}
	af = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[21])))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if G == 0 {
		goto l
	}
	ah = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	c = ah
m:
	w = 0
	if c == w {
		p = w
		q = w
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = m.G32
	if aj != ak {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H <= 1073741823 {
		goto o
	}
	g = c
d:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o != 0 {
		goto p
	}
	p = g
	q = 0
c:
	Fn206(m, l)
	a = m.M
	Fn206(m, q)
	a = m.M
	Fn206(m, p)
	a = m.M
	L = m.G1
	Fn225(m, L+87859, 188, L+2828)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		h = f
		goto b
	}
	r = N
	s = f
q:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		h = s
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = P
	if P != 0 {
		h = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = s
	goto b
r:
	ae = m.Env.PyObject_GetAttr(m, d, B)
	a = m.M
	l = ae
	goto h
s:
	if e == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	Y = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[20])))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	if C == 0 {
		goto r
	}
	aa = m.T0[C].(func(*base.Module, int32, int32) int32)(m, d, B)
	a = m.M
	l = aa
	goto h
f:
	if l2 != 1 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	d = j
	goto e
g:
	v = 0
	T = m.G1
	U = Fn351(m, l3, l1+l2<<2, b+64, v, b+76, l2, t, T+87987, v)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U < v {
		goto s
	}
	if l2 != 0 {
		d = e
		goto e
	}
	if e != 0 {
		d = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 87987
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104795
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, i+104387, b+32)
	a = m.M
	goto a
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l
	r = d
	s = o
	goto q
l:
	ai = m.Env.PyObject_GetAttr(m, d, F)
	a = m.M
	c = ai
	goto m
i:
	if 1073741823 < x {
		g = n
		goto d
	}
	K = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		g = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = n
	goto d
n:
	J = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if J != 0 {
		goto v
	}
	p = 0
	q = c
	goto c
o:
	I = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	n = c
	x = I
	goto i
v:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	n = J
	x = al
	goto i
}
func Fn604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, f, ak, B, al, C, D, g, am, q, an, E, c, ao, r int32
	var F, ap, d, G, H, l, I, n, o, J, aq, K, ar, as, at, s int32
	var L, N, t, u, O, au, P, Q, h, R, av, v, w, x, S, aw int32
	var T, y, U, ax, V, W, ay, az, X, aA, Y, Z, i, aB, z, aC int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	var ah, ai int64
	_, _, _, _ = am, ao, ap, aB
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[22])))
	if B < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 16 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[22]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+787092+D<<2)+788))
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(g))) = ah
	am = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	aq = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	K = 4
	ar = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = at
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	h = m.Env.PyTuple_New(m, f)
	a = m.M
	if h != 0 {
		goto o
	}
	k = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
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
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == R {
		goto r
	}
	v = h + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = aw
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = ax
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	ay = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ay != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	az = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[22])))
	if X < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 16 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[22]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+787092+Z<<2)+788))
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(i))) = ai
	aB = m.Env.PyObject_Init(m, i, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	j = i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn874(m *base.Module) int32 {
	a := m.M
	var A, b, k, B, l, C, n, D, E, F, G, H, I, e, J, o int32
	var K, p, L, N, O, P, Q, R, f, S, q, T, r, U, V, W int32
	var X, Y, Z, g, aa, s, ab, t, ac, ad, ae, af, ag, ah, h, ai int32
	var u, aj, v, w, ak, al, am, an, ao, i, ap, x, aq, y, ar, as int32
	var at, au, av, aw, c, ax, j, z, d int32
	_, _, _, _, _, _, _, _, _, _, _, _ = C, H, K, Q, T, Y, ab, ag, aj, ao, aq, av
	A = m.G0
	b = A - 96
	m.G0 = b
	k = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
	C = m.Env.PyObject_GetOptionalAttr(m, B, l, b+92)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))) = n
		J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
		o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
		K = m.Env.PyObject_GetOptionalAttr(m, J, o, b+92)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(b)+92))
		if p != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = p
			S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
			q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
			T = m.Env.PyObject_GetOptionalAttr(m, S, q, b+92)
			a = m.M
			r = *(*int32)(unsafe.Add(a, uint32(b)+92))
			if r != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))) = r
				aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
				s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
				ab = m.Env.PyObject_GetOptionalAttr(m, aa, s, b+92)
				a = m.M
				t = *(*int32)(unsafe.Add(a, uint32(b)+92))
				if t != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31]))) = t
					ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
					u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
					aj = m.Env.PyObject_GetOptionalAttr(m, ai, u, b+92)
					a = m.M
					v = *(*int32)(unsafe.Add(a, uint32(b)+92))
					if v != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33]))) = v
						ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
						x = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
						aq = m.Env.PyObject_GetOptionalAttr(m, ap, x, b+92)
						a = m.M
						y = *(*int32)(unsafe.Add(a, uint32(b)+92))
						if y != 0 {
							c = m.G1
							ax = m.G37
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = ax
							j = m.G10
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = y
							z = c + 792768
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = z
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = c + 793072
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = z
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = c + 792320
							d = 0
						} else {
							ar = m.Env.PyErr_Occurred(m)
							a = m.M
							if ar != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
								as = m.G1
								at = m.G14
								au = *(*int32)(unsafe.Add(a, uint32(at)))
								av = m.Env.PyErr_Format(m, au, as+56908, b+80)
								a = m.M
							}
							aw = m.G1
							*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[39]))) = 0
							d = -1
						}
					} else {
						w = -1
						ak = m.Env.PyErr_Occurred(m)
						a = m.M
						if ak != 0 {
							d = w
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
							al = m.G1
							am = m.G14
							an = *(*int32)(unsafe.Add(a, uint32(am)))
							ao = m.Env.PyErr_Format(m, an, al+56908, b+64)
							a = m.M
							d = w
						}
					}
				} else {
					ac = m.Env.PyErr_Occurred(m)
					a = m.M
					if ac != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
						ad = m.G1
						ae = m.G14
						af = *(*int32)(unsafe.Add(a, uint32(ae)))
						ag = m.Env.PyErr_Format(m, af, ad+56908, b+48)
						a = m.M
					}
					ah = m.G1
					*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[31]))) = 0
					d = -1
				}
			} else {
				U = m.Env.PyErr_Occurred(m)
				a = m.M
				if U != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
					V = m.G1
					W = m.G14
					X = *(*int32)(unsafe.Add(a, uint32(W)))
					Y = m.Env.PyErr_Format(m, X, V+56908, b+32)
					a = m.M
				}
				Z = m.G1
				*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[29]))) = 0
				d = -1
			}
		} else {
			L = m.Env.PyErr_Occurred(m)
			a = m.M
			if L != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
				N = m.G1
				O = m.G14
				P = *(*int32)(unsafe.Add(a, uint32(O)))
				Q = m.Env.PyErr_Format(m, P, N+56908, b+16)
				a = m.M
			}
			R = m.G1
			*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[27]))) = 0
			d = -1
		}
	} else {
		D = m.Env.PyErr_Occurred(m)
		a = m.M
		if D != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			E = m.G1
			F = m.G14
			G = *(*int32)(unsafe.Add(a, uint32(F)))
			H = m.Env.PyErr_Format(m, G, E+56908, b)
			a = m.M
		}
		I = m.G1
		*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[25]))) = 0
		d = -1
	}
	m.G0 = b + 96
	return d
}
func Fn944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, h, ak, B, al, C, D, f, am, q, an, E, c, ao, r int32
	var F, ap, d, G, H, l, I, n, o, J, aq, K, ar, as, at, s int32
	var L, N, t, u, O, au, P, Q, i, R, av, v, w, x, S, aw int32
	var T, y, U, ax, V, W, ay, az, X, aA, Y, Z, g, aB, z, aC int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	var ah, ai int64
	_, _, _, _ = am, ao, ap, aB
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 0 {
		goto j
	}
i:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[44])))
	if B < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 20 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[44]))) = D
	f = *(*int32)(unsafe.Add(a, uint32(C+789620+D<<2)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	am = m.Env.PyObject_Init(m, f, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	e = f
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-h {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + h
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	aq = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	K = 4
	ar = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = at
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	i = m.Env.PyTuple_New(m, h)
	a = m.M
	if i != 0 {
		goto o
	}
	k = 0
b:
	if h < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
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
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == R {
		goto r
	}
	v = i + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = aw
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = ax
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	ay = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ay != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	az = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[44])))
	if X < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 20 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[44]))) = Z
	g = *(*int32)(unsafe.Add(a, uint32(Y+789620+Z<<2)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(g))) = ai
	aB = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	j = g
h:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn1124(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var X, aI, c, s, b, e, g, Y, Z, o, aa, ab, h, i, ac, t int32
	var ad, d, aJ, aK, aL, aM, ae, aN, af, aO, j, ag, aP, aQ, aR, aS int32
	var ah, u, ai, aj, ak, al, v, p, aT, q, aU, aV, aW, w, x, am int32
	var an, y, ao, ap, aX, aq, ar, r, aY, z, A, B, C, as, D, E int32
	var F, at, G, k, au, H, I, av, aw, J, aZ, l, K, L, N, O int32
	var ax, P, Q, R, ay, S, n, az, T, U, aA, aB, V, a0, a1 int32
	var aC, aD, aE, aF, aG, aH, W, a2, f float64
	X = 0
	aI = m.G0
	c = aI - 48
	m.G0 = c
	s = X - l1
	b = X
g:
	e = l1 + b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	Y = l1 + l2
	Z = Y + -1
	if uint32(Z) <= uint32(e) {
		h = Y
		goto e
	}
	o = Z
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(aa+-9) < 5 {
		goto i
	}
	if aa != 32 {
		goto j
	}
i:
	ab = o + -1
	if uint32(e) < uint32(ab) {
		o = ab
		goto h
	}
	h = e + 1
e:
	i = h + s - b
	if i < 1 {
		goto a
	}
	ac = base.B2i32(g == 43) | base.B2i32(g == 45)
	t = h - ac + s
	ad = t + -3
	d = l1 + ac + b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aJ + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto k
	default:
	case 27, 59:
		goto l
	case 32, 64:
		goto m
	}
a:
	a2 = Fn1128(m, l0)
	a = m.M
	f = a2
b:
	m.G0 = c + 48
	return f
d:
	b = b + 1
	goto g
j:
	h = o + 1
	goto e
k:
	ah = 1
	if ah < i {
		goto n
	}
	u = ah
o:
	ai = u & 3
	aj = 0
	if i < 4 {
		am = aj
		an = aj
		goto p
	}
	ak = 0
	al = ak
	v = ak
q:
	p = e + v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 95
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	w = al + base.B2i32(aT != q) + base.B2i32(aU != q) + base.B2i32(aV != q) + base.B2i32(aW != q)
	x = v + 4
	if u&2147483644 != x {
		al = w
		v = x
		goto q
	}
	if ai == 0 {
		r = w
		goto r
	}
	am = w
	an = x
p:
	y = l1 + an + b
	ao = am
	ap = ai
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aq = ao + base.B2i32(aX != 95)
	ar = ap + -1
	if ar != 0 {
		y = y + 1
		ao = aq
		ap = ar
		goto s
	}
	r = aq
r:
	if h-r+s != b {
		goto t
	}
	aF = m.Env.PyOS_string_to_double(m, e, c+44, int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != h {
		W = aF
		goto c
	}
	f = aF
	goto b
l:
	if uint32(t-b) < 3 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = 223
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = base.B2i32(aM&ae == 78) & base.B2i32(aN&ae == 70)
	if ad != b {
		goto f
	}
	if af == 0 {
		goto f
	}
	if g == 45 {
		goto u
	}
	aD = math.Float64frombits(uint64(0x7ff0000000000000))
v:
	f = aD
	goto b
m:
	if ad != b {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aK&223 != 65 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aL&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto w
	}
	aC = math.Float64frombits(uint64(0x7ff8000000000000))
x:
	f = aC
	goto b
w:
	aC = math.Float64frombits(uint64(0xfff8000000000000))
	goto x
f:
	if t+-8 != b {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = 223
	ag = 73
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if af&(base.B2i32(aO&j == ag)&base.B2i32(aP&j == 78)&base.B2i32(aQ&j == ag)&base.B2i32(aR&j == 84)&base.B2i32(aS&j == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
z:
	f = aE
	goto b
u:
	aD = math.Float64frombits(uint64(0xfff0000000000000))
	goto v
y:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto z
n:
	u = i
	goto o
c:
	if base.F64_ne(W, float64(-1)) != 0 {
		goto a
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		f = float64(-1)
		goto b
	}
	goto a
t:
	if 39 < uint32(r) {
		goto A
	}
	A = e
	C = c
	D = i
	F = 0
	G = 1
	z = A
	B = C
	as = D
	E = F
	at = G
B:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(k)
	au = 95
	H = base.B2i32(k == au) | base.B2i32(k == 46) | base.B2i32(k&223 == 69)
	I = B + base.B2i32(k != au)
	av = as + -1
	if av != 0 {
		A = z + 1
		C = I
		D = av
		F = at&H | E
		G = H
		z = A
		B = C
		as = D
		E = F
		at = G
		goto B
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aw)
	if E|H != 0 {
		goto C
	}
	J = I
D:
	if J == 0 {
		goto a
	}
	aG = m.Env.PyOS_string_to_double(m, c, c+44, int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aZ != J {
		W = aG
		goto c
	}
	f = aG
	goto b
A:
	l = m.Env.PyMem_Malloc(m, r+1)
	a = m.M
	if l == 0 {
		goto a
	}
	L = e
	O = l
	P = i
	R = 0
	S = 1
	K = L
	N = O
	ax = P
	Q = R
	ay = S
E:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(n)
	az = 95
	T = base.B2i32(n == az) | base.B2i32(n == 46) | base.B2i32(n&223 == 69)
	U = N + base.B2i32(n != az)
	aA = ax + -1
	if aA != 0 {
		L = K + 1
		O = U
		P = aA
		R = ay&T | Q
		S = T
		K = L
		N = O
		ax = P
		Q = R
		ay = S
		goto E
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	if Q|T != 0 {
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	m.Env.PyMem_Free(m, l)
	a = m.M
	goto a
C:
	J = aw
	goto D
H:
	aH = m.Env.PyOS_string_to_double(m, l, c+44, int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.PyMem_Free(m, l)
	a = m.M
	if a0 == V {
		f = aH
		goto b
	}
	W = aH
	goto c
F:
	V = aB
	goto G
}
func Fn1251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, c, F, G, k, l, n, e, o, p, f, g, d, H, q, I int32
	var h, r, s, t, i, u, J, v, w, K, x, L, y, z, A, j int32
	var N, B, O, P, C, D, Q, R, S, T, b int32
	_ = S
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = m.G25
	if F != G {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != H {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != I {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	L = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn1258(m, l0, l1, l2, l3)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != O {
		goto p
	}
	P = Fn1257(m, B, l0)
	a = m.M
	if P != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	J = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = J
	goto j
h:
	u = 20
	goto i
k:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = K
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 80589
	Q = m.G13
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, D+104700, c)
	a = m.M
	b = -1
	goto a
}
func Fn1432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn1476(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn1477(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn1477(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn1478(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn1477(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn1443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, b, f, ai, B, aj, C, D, g, ak, q, al, E, c, am, r int32
	var F, an, d, G, H, l, I, n, o, J, ao, K, ap, aq, ar, s int32
	var L, N, t, u, O, as, P, Q, h, R, at, v, w, x, S, au int32
	var T, y, U, av, V, W, aw, ax, X, ay, Y, Z, i, az, z, aA int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	_, _, _, _ = ak, am, an, az
	ah = m.G0
	b = ah - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ai = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[46])))
	if B < 1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 12 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[46]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+796724+D<<2)+476))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ak = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	am = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	an = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	ao = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	K = 4
	ap = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = ar
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	h = m.Env.PyTuple_New(m, f)
	a = m.M
	if h != 0 {
		goto o
	}
	k = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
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
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	at = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if at == R {
		goto r
	}
	v = h + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = au
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = av
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	aw = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if aw != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	ax = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[46])))
	if X < 1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay != 12 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[46]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+796724+Z<<2)+476))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	az = m.Env.PyObject_Init(m, i, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	j = i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn1660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn1747(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn1748(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn1748(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn1749(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn1748(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn1764(m *base.Module) int32 {
	a := m.M
	var N, b, f, O, P, j, k, Q, l, n, R, o, c, S, T, U int32
	var p, d, V, W, q, g, X, Y, Z, r, h, aa, ab, s, t, ac int32
	var u, v, w, x, ad, y, i, ae, af, z, e, ag, ah, ai, A, B int32
	var aj, C, ak, al, D, E, am, F, G, an, H, ao, ap, I, J, K int32
	var L int32
	var aq, ar, as, at int64
	N = m.G0
	b = N - 32
	m.G0 = b
	f = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	j = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[53]))) = o
	if o == 0 {
		goto a
	}
	c = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	p = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = p
	if p == 0 {
		goto a
	}
	d = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	q = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))) = q
	if q == 0 {
		goto a
	}
	g = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	Z = m.G5
	r = m.Env.PySlice_New(m, X, Y, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[66]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[68]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[70]))) = y
	if y == 0 {
		goto a
	}
	i = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	A = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[79]))) = C
	if C == 0 {
		goto a
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	al = m.G1
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[80]))) = D
	if D == 0 {
		goto a
	}
	E = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[82]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[84]))) = H
	if H == 0 {
		goto a
	}
	ao = m.G12
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = m.G1
	I = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[85]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[87]))) = K
	if K != 0 {
		L = 0
		goto b
	}
a:
	L = -1
b:
	m.G0 = b + 32
	return L
}
func Fn1925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, J, b, r, f, s, n, t, K, L, o, N, O, P, Q, g int32
	var R, S, T, U, V, W, h, X, Y, Z, c, d, e, p, u, v int32
	var w, x, y, z, A, B, aa, ab, ac, ad, ae, i, C, D, j, E int32
	var F, k, G, H, I, l int32
	var af, ag int64
	_, _, _, _ = Q, T, Z, ae
	q = 0
	J = m.G0
	b = J - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	r = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	if l3 == q {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	s = l1 + l2<<2
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g + 11843
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g + 104795
	R = m.G13
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, g+104387, b+16)
	a = m.M
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if j == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if k == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	I = m.G1
	Fn1782(m, I+11812, 528, I+798)
	a = m.M
	l = 0
e:
	m.G0 = b + 128
	return l
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if i == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c != 0 {
		goto m
	}
	A = b + 96 | 4
n:
	B = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B + 11843
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, B+91793, b+48)
	a = m.M
	goto a
j:
	U = m.G1
	V = Fn1884(m, l3, s, b+96, b+112, l2, f, U+11843)
	a = m.M
	if V < 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h + 11843
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h + 104795
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+104387, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto l
	}
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 11843
	N = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	O = m.G13
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, o+91793, b)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	K = m.G1
	L = Fn1884(m, l3, s, b+96, b+112, l2, f, K+11843)
	a = m.M
	if L < 0 {
		goto a
	}
	goto h
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if d == 0 {
		A = b + 96 | 8
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	p = Fn1926(m, e, c, d)
	a = m.M
	if e == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto f
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto i
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		l = p
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		l = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = p
	goto e
}
func Fn2402(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn2404(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn2405(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn2405(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn2406(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn2405(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn3161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn3237(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn3238(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn3238(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn3239(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn3238(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn3432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, g, c, ac, ad, p, ae, af, ag, e, x, ah, ai, aj, y, ak int32
	var al, z, A, i, am, B, C, D, an, ao, j, b, h, f, ap, aq int32
	var E, ar, q, F, r, G, H, s, t, I, J, as, at, au, K, L int32
	var N, O, P, u, Q, k, R, S, av, T, U, aw, ax, ay, az, V int32
	var v, W, aA, X, l, Y, Z, d, n, aB, aa, o, w int32
	_, _ = aj, ay
	ab = m.G0
	g = ab - 32
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ac {
	case 0:
		goto l
	case 1:
		goto m
	default:
		w = 0
	}
g:
	m.G0 = g + 32
	return w
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3315(m, l0)
	a = m.M
	w = o
	goto g
a:
	Fn3280(m, d)
	a = m.M
	n = 0
	Fn3280(m, n)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aB == n {
		o = n
		goto b
	}
	aa = m.G1
	Fn3435(m)
	a = m.M
	Fn3304(m, aa+29050, 162, aa+2006)
	a = m.M
	o = n
	goto b
c:
	f = j
n:
	if h != 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = m.G37
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ap != aq {
		goto p
	}
	if E <= f {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(ar+f<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if F < 1073741824 {
		H = F
		s = q
		goto h
	}
	t = q
i:
	u = f + 1
	Q = t
q:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	if k == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if T != 0 {
		goto r
	}
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = U + 13366
	aw = m.G14
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, U+50000, g+16)
	a = m.M
	d = b
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	if l2 == D {
		d = C
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j = ao
	b = C
	h = an
	goto c
l:
	ad = m.G5
	if l2 == ad {
		goto s
	}
	p = 0
	if l2 == p {
		d = p
		goto a
	}
	ae = m.G1
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	m.Env.PyErr_SetString(m, ag, ae+29677)
	a = m.M
	d = p
	goto a
s:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = x + 99464
		ah = m.G35
		ai = *(*int32)(unsafe.Add(a, uint32(ah)))
		aj = m.Env.PyErr_Format(m, ai, x+5851, g)
		a = m.M
		d = 0
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = m.G37
	if y == ak {
		goto t
	}
	al = m.G32
	if y != al {
		goto u
	}
t:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z <= 1073741823 {
		goto v
	}
	j = 0
	b = e
	h = 0
	goto c
u:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i != 0 {
		goto w
	}
	d = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	A = 0
	j = A
	b = e
	h = A
	goto c
w:
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	B = *(*int32)(unsafe.Add(a, uint32(am)+112))
	if B == 0 {
		d = i
		goto a
	}
	j = -1
	b = i
	h = B
	goto c
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < W {
		X = v
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = W + 1
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = aA
x:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	w = X
	goto g
d:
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
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		o = N
		goto b
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	o = P
	goto b
o:
	I = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if I != 0 {
		u = f
		Q = I
		goto q
	}
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto d
	}
	as = m.G27
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = Fn3326(m, J, at)
	a = m.M
	if au == 0 {
		d = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	t = s
	goto i
p:
	if E <= f {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		t = r
		goto i
	}
	H = G
	s = r
	goto h
r:
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = m.Env.PySequence_Contains(m, T, az)
	a = m.M
	if V < 0 {
		d = b
		goto a
	}
	if V != 0 {
		f = u
		goto n
	}
	goto j
	goto j
}
func Fn3440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn3442(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn3443(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn3443(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn3444(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn3443(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn3550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, f, ak, B, al, C, D, g, am, q, an, E, c, ao, r int32
	var F, ap, d, G, H, l, I, n, o, J, aq, K, ar, as, at, s int32
	var L, N, t, u, O, au, P, Q, h, R, av, v, w, x, S, aw int32
	var T, y, U, ax, V, W, ay, az, X, aA, Y, Z, i, aB, z, aC int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	var ah, ai int64
	_, _, _, _ = am, ao, ap, aB
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[90])))
	if B < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 16 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[90]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+819460+D<<2)+724))
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(g))) = ah
	am = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	aq = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	K = 4
	ar = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = at
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	h = m.Env.PyTuple_New(m, f)
	a = m.M
	if h != 0 {
		goto o
	}
	k = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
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
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == R {
		goto r
	}
	v = h + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = aw
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = ax
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	ay = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ay != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	az = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[90])))
	if X < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 16 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[90]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+819460+Z<<2)+724))
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(i))) = ai
	aB = m.Env.PyObject_Init(m, i, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	j = i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn3645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn3742(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn3743(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn3743(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn3744(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn3743(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn3862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn3900(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn3901(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn3901(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn3902(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn3901(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn3990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn3997(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn3998(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn3998(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn3999(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn3998(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn4008(m *base.Module) int32 {
	a := m.M
	var B, b, o, c, i, C, D, E, F, p, d, G, H, I, J, K int32
	var L, N, O, P, Q, q, f, R, S, T, U, V, W, X, Y, r int32
	var h, Z, aa, ab, ac, ad, ae, af, s, e, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, t, j, aq, ar, as, at, au, av, u, g, aw, ax int32
	var ay, az, aA, aB, aC, aD, v, w, x, l, y, n, z, A, k int32
	var aE, aF int64
	B = m.G0
	b = B - 64
	m.G0 = b
	o = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		k = o
		goto b
	}
	i = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	C = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	aF = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_rotl(aF, int64(32))
	D = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	E = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	F = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	p = Fn4019(m, b+28, b+32, D, E, F, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97]))) = p
	if p == 0 {
		goto a
	}
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	q = Fn4019(m, b+24, b+32, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))) = q
	if q == 0 {
		goto a
	}
	f = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	r = Fn4019(m, b+20, b+32, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	s = Fn4019(m, b+16, b+32, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	t = Fn4019(m, b+12, b+32, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122]))) = t
	if t == 0 {
		goto a
	}
	j = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	u = Fn4019(m, b+8, b+32, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	v = Fn4019(m, b+4, b+32, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131]))) = v
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		k = 0
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	l = 0
	if x == l {
		A = l
		goto c
	}
	k = l
b:
	m.G0 = b + 64
	return k
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = A
	goto b
a:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		k = o
		goto b
	}
	n = -1
	z = y + n
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		k = n
		goto b
	}
	A = n
	goto c
}
func Fn4111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn4155(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn4156(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn4156(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn4157(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn4156(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn4367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, v, S, T, n, w, U, x, y, V, z, W, g, o, A int32
	var p, B, C, D, E, h, q, F, r, s, t, X, Y, u, G, Z int32
	var aa, ab, ac, ad, H, I, ae, af, J, ag, ah, ai, aj, ak, K, al int32
	var am, an, ao, c, ap, aq, ar, as, at, j, L, N, au, av, i, O int32
	var k, d, aw, ax, ay, az, aA, l, P, Q, b int32
	var aB, aC, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G23
	if f != R {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G23
	if v != S {
		goto j
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(aB, aC) != 0 {
		return 1
	}
b:
	return 0
a:
	return b
f:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if d != 0 {
		goto k
	}
	return -1
d:
	return base.B2i32(0 < k)
e:
	if i == 0 {
		b = q
		goto a
	}
	if g&2 != 0 {
		goto l
	}
	O = i
m:
	k = O
	goto d
n:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = au - av
	goto e
c:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if c != 0 {
		goto o
	}
	return -1
i:
	V = m.G24
	if f != V {
		goto p
	}
	if l0 == l1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G24
	if z != W {
		goto q
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != o {
		goto r
	}
	h = int32(uint32(g) >> 3)
s:
	q = 0
	if h == q {
		b = q
		goto a
	}
	if h == 1 {
		goto n
	}
	F = h<<2 + 8
	r = l0 + F
	s = l1 + F
	t = h
t:
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	u = X - Y
	if uint32(t) < 2 {
		i = u
		goto e
	}
	G = -4
	if u == 0 {
		r = r + G
		s = s + G
		t = t + -1
		goto t
	}
	i = u
	goto e
j:
	T = m.G24
	if v != T {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(n) {
		goto u
	}
	w = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_gt(e, base.F64_convert_i32_s(U*(w-n&3))) != 0 {
		b = w
		goto a
	}
	goto b
u:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto v
	}
	if base.F64_gt(e, float64(0)) == 0 {
		goto b
	}
	return 1
v:
	x = n & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto w
	}
	y = 1
	if uint32(y) < uint32(x) {
		b = y
		goto a
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
w:
	if x == 0 {
		goto b
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
p:
	ab = m.G25
	if f != ab {
		goto x
	}
	if l0 == l1 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = m.G25
	if ac != ad {
		goto c
	}
	H = -1
	I = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if I != H {
		goto y
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae != 0 {
		b = H
		goto a
	}
y:
	return base.B2i32(0 < I)
q:
	Z = m.G23
	if z != Z {
		goto c
	}
	aa = Fn4368(m, l0, l1)
	a = m.M
	return aa
r:
	A = 3
	p = g & A
	B = o & A
	if !(uint32(p) <= uint32(B)) {
		k = -1
		goto d
	}
	if !(uint32(B) <= uint32(p)) {
		k = 1
		goto d
	}
	C = 3
	D = int32(uint32(g) >> (uint(C) % 32))
	E = (D - int32(uint32(o)>>(uint(C)%32))) * (1 - p)
	if E != 0 {
		k = E
		goto d
	}
	h = D
	goto s
x:
	af = m.G39
	if f != af {
		goto z
	}
	if l0 == l1 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G39
	if J != ag {
		goto A
	}
	ah = Fn4369(m, l0, l1)
	a = m.M
	return ah
z:
	ak = m.G40
	if f != ak {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G40
	if K != al {
		goto B
	}
	am = Fn4371(m, l0, l1)
	a = m.M
	return am
A:
	ai = m.G40
	if J != ai {
		goto c
	}
	aj = Fn4370(m, l0, l1)
	a = m.M
	return aj
B:
	an = m.G39
	if K != an {
		goto c
	}
	ao = Fn4372(m, l0, l1)
	a = m.M
	return ao
o:
	ap = m.G12
	if c == ap {
		goto g
	}
	aq = m.G11
	if c == aq {
		goto g
	}
	ar = m.G5
	if c != ar {
		goto C
	}
g:
	as = m.G12
	j = base.B2i32(c == as)
D:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		b = j
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = j
	goto a
C:
	at = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = at
	goto D
l:
	O = 0 - i
	goto m
k:
	aw = m.G12
	if d == aw {
		goto h
	}
	ax = m.G11
	if d == ax {
		goto h
	}
	ay = m.G5
	if d != ay {
		goto E
	}
h:
	az = m.G12
	l = base.B2i32(d == az)
F:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		b = l
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
E:
	aA = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = aA
	goto F
}
func Fn4436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, f, ak, B, al, C, D, g, am, q, an, E, c, ao, r int32
	var F, ap, d, G, H, l, I, n, o, J, aq, K, ar, as, at, s int32
	var L, N, t, u, O, au, P, Q, h, R, av, v, w, x, S, aw int32
	var T, y, U, ax, V, W, ay, az, X, aA, Y, Z, i, aB, z, aC int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	var ah, ai int64
	_, _, _, _ = am, ao, ap, aB
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[132])))
	if B < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 16 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[132]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+826596+D<<2)+1408))
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(g))) = ah
	am = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	aq = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	K = 4
	ar = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = at
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	h = m.Env.PyTuple_New(m, f)
	a = m.M
	if h != 0 {
		goto o
	}
	k = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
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
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == R {
		goto r
	}
	v = h + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = aw
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = ax
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	ay = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ay != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	az = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[132])))
	if X < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 16 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[132]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+826596+Z<<2)+1408))
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(i))) = ai
	aB = m.Env.PyObject_Init(m, i, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	j = i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn4484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn4486(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn4487(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn4487(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn4488(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn4487(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn4552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn4560(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn4561(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn4561(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn4562(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn4561(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn4855(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var X, aI, c, s, b, e, g, Y, Z, o, aa, ab, h, i, ac, t int32
	var ad, d, aJ, aK, aL, aM, ae, aN, af, aO, j, ag, aP, aQ, aR, aS int32
	var ah, u, ai, aj, ak, al, v, p, aT, q, aU, aV, aW, w, x, am int32
	var an, y, ao, ap, aX, aq, ar, r, aY, z, A, B, C, as, D, E int32
	var F, at, G, k, au, H, I, av, aw, J, aZ, l, K, L, N, O int32
	var ax, P, Q, R, ay, S, n, az, T, U, aA, aB, V, a0, a1 int32
	var aC, aD, aE, aF, aG, aH, W, a2, f float64
	X = 0
	aI = m.G0
	c = aI - 48
	m.G0 = c
	s = X - l1
	b = X
g:
	e = l1 + b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	Y = l1 + l2
	Z = Y + -1
	if uint32(Z) <= uint32(e) {
		h = Y
		goto e
	}
	o = Z
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(aa+-9) < 5 {
		goto i
	}
	if aa != 32 {
		goto j
	}
i:
	ab = o + -1
	if uint32(e) < uint32(ab) {
		o = ab
		goto h
	}
	h = e + 1
e:
	i = h + s - b
	if i < 1 {
		goto a
	}
	ac = base.B2i32(g == 43) | base.B2i32(g == 45)
	t = h - ac + s
	ad = t + -3
	d = l1 + ac + b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aJ + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto k
	default:
	case 27, 59:
		goto l
	case 32, 64:
		goto m
	}
a:
	a2 = Fn4858(m, l0)
	a = m.M
	f = a2
b:
	m.G0 = c + 48
	return f
d:
	b = b + 1
	goto g
j:
	h = o + 1
	goto e
k:
	ah = 1
	if ah < i {
		goto n
	}
	u = ah
o:
	ai = u & 3
	aj = 0
	if i < 4 {
		am = aj
		an = aj
		goto p
	}
	ak = 0
	al = ak
	v = ak
q:
	p = e + v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 95
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	w = al + base.B2i32(aT != q) + base.B2i32(aU != q) + base.B2i32(aV != q) + base.B2i32(aW != q)
	x = v + 4
	if u&2147483644 != x {
		al = w
		v = x
		goto q
	}
	if ai == 0 {
		r = w
		goto r
	}
	am = w
	an = x
p:
	y = l1 + an + b
	ao = am
	ap = ai
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aq = ao + base.B2i32(aX != 95)
	ar = ap + -1
	if ar != 0 {
		y = y + 1
		ao = aq
		ap = ar
		goto s
	}
	r = aq
r:
	if h-r+s != b {
		goto t
	}
	aF = m.Env.PyOS_string_to_double(m, e, c+44, int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != h {
		W = aF
		goto c
	}
	f = aF
	goto b
l:
	if uint32(t-b) < 3 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = 223
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = base.B2i32(aM&ae == 78) & base.B2i32(aN&ae == 70)
	if ad != b {
		goto f
	}
	if af == 0 {
		goto f
	}
	if g == 45 {
		goto u
	}
	aD = math.Float64frombits(uint64(0x7ff0000000000000))
v:
	f = aD
	goto b
m:
	if ad != b {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aK&223 != 65 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aL&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto w
	}
	aC = math.Float64frombits(uint64(0x7ff8000000000000))
x:
	f = aC
	goto b
w:
	aC = math.Float64frombits(uint64(0xfff8000000000000))
	goto x
f:
	if t+-8 != b {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = 223
	ag = 73
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if af&(base.B2i32(aO&j == ag)&base.B2i32(aP&j == 78)&base.B2i32(aQ&j == ag)&base.B2i32(aR&j == 84)&base.B2i32(aS&j == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
z:
	f = aE
	goto b
u:
	aD = math.Float64frombits(uint64(0xfff0000000000000))
	goto v
y:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto z
n:
	u = i
	goto o
c:
	if base.F64_ne(W, float64(-1)) != 0 {
		goto a
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		f = float64(-1)
		goto b
	}
	goto a
t:
	if 39 < uint32(r) {
		goto A
	}
	A = e
	C = c
	D = i
	F = 0
	G = 1
	z = A
	B = C
	as = D
	E = F
	at = G
B:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(k)
	au = 95
	H = base.B2i32(k == au) | base.B2i32(k == 46) | base.B2i32(k&223 == 69)
	I = B + base.B2i32(k != au)
	av = as + -1
	if av != 0 {
		A = z + 1
		C = I
		D = av
		F = at&H | E
		G = H
		z = A
		B = C
		as = D
		E = F
		at = G
		goto B
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aw)
	if E|H != 0 {
		goto C
	}
	J = I
D:
	if J == 0 {
		goto a
	}
	aG = m.Env.PyOS_string_to_double(m, c, c+44, int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aZ != J {
		W = aG
		goto c
	}
	f = aG
	goto b
A:
	l = m.Env.PyMem_Malloc(m, r+1)
	a = m.M
	if l == 0 {
		goto a
	}
	L = e
	O = l
	P = i
	R = 0
	S = 1
	K = L
	N = O
	ax = P
	Q = R
	ay = S
E:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(n)
	az = 95
	T = base.B2i32(n == az) | base.B2i32(n == 46) | base.B2i32(n&223 == 69)
	U = N + base.B2i32(n != az)
	aA = ax + -1
	if aA != 0 {
		L = K + 1
		O = U
		P = aA
		R = ay&T | Q
		S = T
		K = L
		N = O
		ax = P
		Q = R
		ay = S
		goto E
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	if Q|T != 0 {
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	m.Env.PyMem_Free(m, l)
	a = m.M
	goto a
C:
	J = aw
	goto D
H:
	aH = m.Env.PyOS_string_to_double(m, l, c+44, int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.PyMem_Free(m, l)
	a = m.M
	if a0 == V {
		f = aH
		goto b
	}
	W = aH
	goto c
F:
	V = aB
	goto G
}
func Fn4892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn4936(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn4937(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn4937(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn4938(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn4937(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn4903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, b, f, ai, B, aj, C, D, g, ak, q, al, E, c, am, r int32
	var F, an, d, G, H, l, I, n, o, J, ao, K, ap, aq, ar, s int32
	var L, N, t, u, O, as, P, Q, h, R, at, v, w, x, S, au int32
	var T, y, U, av, V, W, aw, ax, X, ay, Y, Z, i, az, z, aA int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	_, _, _, _ = ak, am, an, az
	ah = m.G0
	b = ah - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ai = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[133])))
	if B < 1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 12 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[133]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+832628+D<<2)+908))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ak = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	am = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	an = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	ao = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	K = 4
	ap = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = ar
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	h = m.Env.PyTuple_New(m, f)
	a = m.M
	if h != 0 {
		goto o
	}
	k = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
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
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	at = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if at == R {
		goto r
	}
	v = h + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = au
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = av
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	aw = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if aw != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	ax = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[133])))
	if X < 1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay != 12 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[133]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+832628+Z<<2)+908))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	az = m.Env.PyObject_Init(m, i, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	j = i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn4977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn5015(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn5016(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn5016(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn5017(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn5016(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn5236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn5238(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn5233(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn5233(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn5239(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn5233(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn5333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn5448(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn5449(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn5449(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn5450(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn5449(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn5487(m *base.Module) int32 {
	a := m.M
	var A, b, k, B, l, C, n, D, E, F, G, H, I, f, J, o int32
	var K, p, L, N, O, P, Q, R, g, S, q, T, r, U, V, W int32
	var X, Y, Z, h, aa, s, ab, t, ac, ad, ae, af, ag, ah, i, ai int32
	var u, aj, v, w, ak, al, am, an, ao, j, ap, x, aq, y, ar, as int32
	var at, au, av, aw, c, ax, e, z, d int32
	_, _, _, _, _, _, _, _, _, _, _, _ = C, H, K, Q, T, Y, ab, ag, aj, ao, aq, av
	A = m.G0
	b = A - 96
	m.G0 = b
	k = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
	C = m.Env.PyObject_GetOptionalAttr(m, B, l, b+92)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n != 0 {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136]))) = n
		J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
		o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
		K = m.Env.PyObject_GetOptionalAttr(m, J, o, b+92)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(b)+92))
		if p != 0 {
			g = m.G1
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138]))) = p
			S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
			q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
			T = m.Env.PyObject_GetOptionalAttr(m, S, q, b+92)
			a = m.M
			r = *(*int32)(unsafe.Add(a, uint32(b)+92))
			if r != 0 {
				h = m.G1
				*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140]))) = r
				aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
				s = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
				ab = m.Env.PyObject_GetOptionalAttr(m, aa, s, b+92)
				a = m.M
				t = *(*int32)(unsafe.Add(a, uint32(b)+92))
				if t != 0 {
					i = m.G1
					*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142]))) = t
					ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
					u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
					aj = m.Env.PyObject_GetOptionalAttr(m, ai, u, b+92)
					a = m.M
					v = *(*int32)(unsafe.Add(a, uint32(b)+92))
					if v != 0 {
						j = m.G1
						*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144]))) = v
						ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
						x = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
						aq = m.Env.PyObject_GetOptionalAttr(m, ap, x, b+92)
						a = m.M
						y = *(*int32)(unsafe.Add(a, uint32(b)+92))
						if y != 0 {
							c = m.G1
							ax = m.G37
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))) = ax
							e = m.G10
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))) = y
							z = c + 843432
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))) = z
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))) = c + 843972
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154]))) = z
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155]))) = c + 842920
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))) = c + 842740
							d = 0
						} else {
							ar = m.Env.PyErr_Occurred(m)
							a = m.M
							if ar != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
								as = m.G1
								at = m.G14
								au = *(*int32)(unsafe.Add(a, uint32(at)))
								av = m.Env.PyErr_Format(m, au, as+56908, b+80)
								a = m.M
							}
							aw = m.G1
							*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[151]))) = 0
							d = -1
						}
					} else {
						w = -1
						ak = m.Env.PyErr_Occurred(m)
						a = m.M
						if ak != 0 {
							d = w
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
							al = m.G1
							am = m.G14
							an = *(*int32)(unsafe.Add(a, uint32(am)))
							ao = m.Env.PyErr_Format(m, an, al+56908, b+64)
							a = m.M
							d = w
						}
					}
				} else {
					ac = m.Env.PyErr_Occurred(m)
					a = m.M
					if ac != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
						ad = m.G1
						ae = m.G14
						af = *(*int32)(unsafe.Add(a, uint32(ae)))
						ag = m.Env.PyErr_Format(m, af, ad+56908, b+48)
						a = m.M
					}
					ah = m.G1
					*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[142]))) = 0
					d = -1
				}
			} else {
				U = m.Env.PyErr_Occurred(m)
				a = m.M
				if U != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
					V = m.G1
					W = m.G14
					X = *(*int32)(unsafe.Add(a, uint32(W)))
					Y = m.Env.PyErr_Format(m, X, V+56908, b+32)
					a = m.M
				}
				Z = m.G1
				*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[140]))) = 0
				d = -1
			}
		} else {
			L = m.Env.PyErr_Occurred(m)
			a = m.M
			if L != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
				N = m.G1
				O = m.G14
				P = *(*int32)(unsafe.Add(a, uint32(O)))
				Q = m.Env.PyErr_Format(m, P, N+56908, b+16)
				a = m.M
			}
			R = m.G1
			*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[138]))) = 0
			d = -1
		}
	} else {
		D = m.Env.PyErr_Occurred(m)
		a = m.M
		if D != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			E = m.G1
			F = m.G14
			G = *(*int32)(unsafe.Add(a, uint32(F)))
			H = m.Env.PyErr_Format(m, G, E+56908, b)
			a = m.M
		}
		I = m.G1
		*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[136]))) = 0
		d = -1
	}
	m.G0 = b + 96
	return d
}
func Fn5725(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var X, aI, c, s, b, e, g, Y, Z, o, aa, ab, h, i, ac, t int32
	var ad, d, aJ, aK, aL, aM, ae, aN, af, aO, j, ag, aP, aQ, aR, aS int32
	var ah, u, ai, aj, ak, al, v, p, aT, q, aU, aV, aW, w, x, am int32
	var an, y, ao, ap, aX, aq, ar, r, aY, z, A, B, C, as, D, E int32
	var F, at, G, k, au, H, I, av, aw, J, aZ, l, K, L, N, O int32
	var ax, P, Q, R, ay, S, n, az, T, U, aA, aB, V, a0, a1 int32
	var aC, aD, aE, aF, aG, aH, W, a2, f float64
	X = 0
	aI = m.G0
	c = aI - 48
	m.G0 = c
	s = X - l1
	b = X
g:
	e = l1 + b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	Y = l1 + l2
	Z = Y + -1
	if uint32(Z) <= uint32(e) {
		h = Y
		goto e
	}
	o = Z
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(aa+-9) < 5 {
		goto i
	}
	if aa != 32 {
		goto j
	}
i:
	ab = o + -1
	if uint32(e) < uint32(ab) {
		o = ab
		goto h
	}
	h = e + 1
e:
	i = h + s - b
	if i < 1 {
		goto a
	}
	ac = base.B2i32(g == 43) | base.B2i32(g == 45)
	t = h - ac + s
	ad = t + -3
	d = l1 + ac + b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aJ + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto k
	default:
	case 27, 59:
		goto l
	case 32, 64:
		goto m
	}
a:
	a2 = Fn5728(m, l0)
	a = m.M
	f = a2
b:
	m.G0 = c + 48
	return f
d:
	b = b + 1
	goto g
j:
	h = o + 1
	goto e
k:
	ah = 1
	if ah < i {
		goto n
	}
	u = ah
o:
	ai = u & 3
	aj = 0
	if i < 4 {
		am = aj
		an = aj
		goto p
	}
	ak = 0
	al = ak
	v = ak
q:
	p = e + v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 95
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	w = al + base.B2i32(aT != q) + base.B2i32(aU != q) + base.B2i32(aV != q) + base.B2i32(aW != q)
	x = v + 4
	if u&2147483644 != x {
		al = w
		v = x
		goto q
	}
	if ai == 0 {
		r = w
		goto r
	}
	am = w
	an = x
p:
	y = l1 + an + b
	ao = am
	ap = ai
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aq = ao + base.B2i32(aX != 95)
	ar = ap + -1
	if ar != 0 {
		y = y + 1
		ao = aq
		ap = ar
		goto s
	}
	r = aq
r:
	if h-r+s != b {
		goto t
	}
	aF = m.Env.PyOS_string_to_double(m, e, c+44, int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != h {
		W = aF
		goto c
	}
	f = aF
	goto b
l:
	if uint32(t-b) < 3 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = 223
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = base.B2i32(aM&ae == 78) & base.B2i32(aN&ae == 70)
	if ad != b {
		goto f
	}
	if af == 0 {
		goto f
	}
	if g == 45 {
		goto u
	}
	aD = math.Float64frombits(uint64(0x7ff0000000000000))
v:
	f = aD
	goto b
m:
	if ad != b {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aK&223 != 65 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aL&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto w
	}
	aC = math.Float64frombits(uint64(0x7ff8000000000000))
x:
	f = aC
	goto b
w:
	aC = math.Float64frombits(uint64(0xfff8000000000000))
	goto x
f:
	if t+-8 != b {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = 223
	ag = 73
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if af&(base.B2i32(aO&j == ag)&base.B2i32(aP&j == 78)&base.B2i32(aQ&j == ag)&base.B2i32(aR&j == 84)&base.B2i32(aS&j == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
z:
	f = aE
	goto b
u:
	aD = math.Float64frombits(uint64(0xfff0000000000000))
	goto v
y:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto z
n:
	u = i
	goto o
c:
	if base.F64_ne(W, float64(-1)) != 0 {
		goto a
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		f = float64(-1)
		goto b
	}
	goto a
t:
	if 39 < uint32(r) {
		goto A
	}
	A = e
	C = c
	D = i
	F = 0
	G = 1
	z = A
	B = C
	as = D
	E = F
	at = G
B:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(k)
	au = 95
	H = base.B2i32(k == au) | base.B2i32(k == 46) | base.B2i32(k&223 == 69)
	I = B + base.B2i32(k != au)
	av = as + -1
	if av != 0 {
		A = z + 1
		C = I
		D = av
		F = at&H | E
		G = H
		z = A
		B = C
		as = D
		E = F
		at = G
		goto B
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aw)
	if E|H != 0 {
		goto C
	}
	J = I
D:
	if J == 0 {
		goto a
	}
	aG = m.Env.PyOS_string_to_double(m, c, c+44, int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aZ != J {
		W = aG
		goto c
	}
	f = aG
	goto b
A:
	l = m.Env.PyMem_Malloc(m, r+1)
	a = m.M
	if l == 0 {
		goto a
	}
	L = e
	O = l
	P = i
	R = 0
	S = 1
	K = L
	N = O
	ax = P
	Q = R
	ay = S
E:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(n)
	az = 95
	T = base.B2i32(n == az) | base.B2i32(n == 46) | base.B2i32(n&223 == 69)
	U = N + base.B2i32(n != az)
	aA = ax + -1
	if aA != 0 {
		L = K + 1
		O = U
		P = aA
		R = ay&T | Q
		S = T
		K = L
		N = O
		ax = P
		Q = R
		ay = S
		goto E
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	if Q|T != 0 {
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	m.Env.PyMem_Free(m, l)
	a = m.M
	goto a
C:
	J = aw
	goto D
H:
	aH = m.Env.PyOS_string_to_double(m, l, c+44, int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.PyMem_Free(m, l)
	a = m.M
	if a0 == V {
		f = aH
		goto b
	}
	W = aH
	goto c
F:
	V = aB
	goto G
}
func Fn6109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn6147(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn6148(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn6148(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn6149(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn6148(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn6252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn6348(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn6349(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn6349(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn6350(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn6349(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn6611(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var X, aI, c, s, b, e, g, Y, Z, o, aa, ab, h, i, ac, t int32
	var ad, d, aJ, aK, aL, aM, ae, aN, af, aO, j, ag, aP, aQ, aR, aS int32
	var ah, u, ai, aj, ak, al, v, p, aT, q, aU, aV, aW, w, x, am int32
	var an, y, ao, ap, aX, aq, ar, r, aY, z, A, B, C, as, D, E int32
	var F, at, G, k, au, H, I, av, aw, J, aZ, l, K, L, N, O int32
	var ax, P, Q, R, ay, S, n, az, T, U, aA, aB, V, a0, a1 int32
	var aC, aD, aE, aF, aG, aH, W, a2, f float64
	X = 0
	aI = m.G0
	c = aI - 48
	m.G0 = c
	s = X - l1
	b = X
g:
	e = l1 + b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	Y = l1 + l2
	Z = Y + -1
	if uint32(Z) <= uint32(e) {
		h = Y
		goto e
	}
	o = Z
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(aa+-9) < 5 {
		goto i
	}
	if aa != 32 {
		goto j
	}
i:
	ab = o + -1
	if uint32(e) < uint32(ab) {
		o = ab
		goto h
	}
	h = e + 1
e:
	i = h + s - b
	if i < 1 {
		goto a
	}
	ac = base.B2i32(g == 43) | base.B2i32(g == 45)
	t = h - ac + s
	ad = t + -3
	d = l1 + ac + b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aJ + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto k
	default:
	case 27, 59:
		goto l
	case 32, 64:
		goto m
	}
a:
	a2 = Fn6615(m, l0)
	a = m.M
	f = a2
b:
	m.G0 = c + 48
	return f
d:
	b = b + 1
	goto g
j:
	h = o + 1
	goto e
k:
	ah = 1
	if ah < i {
		goto n
	}
	u = ah
o:
	ai = u & 3
	aj = 0
	if i < 4 {
		am = aj
		an = aj
		goto p
	}
	ak = 0
	al = ak
	v = ak
q:
	p = e + v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 95
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	w = al + base.B2i32(aT != q) + base.B2i32(aU != q) + base.B2i32(aV != q) + base.B2i32(aW != q)
	x = v + 4
	if u&2147483644 != x {
		al = w
		v = x
		goto q
	}
	if ai == 0 {
		r = w
		goto r
	}
	am = w
	an = x
p:
	y = l1 + an + b
	ao = am
	ap = ai
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aq = ao + base.B2i32(aX != 95)
	ar = ap + -1
	if ar != 0 {
		y = y + 1
		ao = aq
		ap = ar
		goto s
	}
	r = aq
r:
	if h-r+s != b {
		goto t
	}
	aF = m.Env.PyOS_string_to_double(m, e, c+44, int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != h {
		W = aF
		goto c
	}
	f = aF
	goto b
l:
	if uint32(t-b) < 3 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = 223
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = base.B2i32(aM&ae == 78) & base.B2i32(aN&ae == 70)
	if ad != b {
		goto f
	}
	if af == 0 {
		goto f
	}
	if g == 45 {
		goto u
	}
	aD = math.Float64frombits(uint64(0x7ff0000000000000))
v:
	f = aD
	goto b
m:
	if ad != b {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aK&223 != 65 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aL&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto w
	}
	aC = math.Float64frombits(uint64(0x7ff8000000000000))
x:
	f = aC
	goto b
w:
	aC = math.Float64frombits(uint64(0xfff8000000000000))
	goto x
f:
	if t+-8 != b {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = 223
	ag = 73
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if af&(base.B2i32(aO&j == ag)&base.B2i32(aP&j == 78)&base.B2i32(aQ&j == ag)&base.B2i32(aR&j == 84)&base.B2i32(aS&j == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
z:
	f = aE
	goto b
u:
	aD = math.Float64frombits(uint64(0xfff0000000000000))
	goto v
y:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto z
n:
	u = i
	goto o
c:
	if base.F64_ne(W, float64(-1)) != 0 {
		goto a
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		f = float64(-1)
		goto b
	}
	goto a
t:
	if 39 < uint32(r) {
		goto A
	}
	A = e
	C = c
	D = i
	F = 0
	G = 1
	z = A
	B = C
	as = D
	E = F
	at = G
B:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(k)
	au = 95
	H = base.B2i32(k == au) | base.B2i32(k == 46) | base.B2i32(k&223 == 69)
	I = B + base.B2i32(k != au)
	av = as + -1
	if av != 0 {
		A = z + 1
		C = I
		D = av
		F = at&H | E
		G = H
		z = A
		B = C
		as = D
		E = F
		at = G
		goto B
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aw)
	if E|H != 0 {
		goto C
	}
	J = I
D:
	if J == 0 {
		goto a
	}
	aG = m.Env.PyOS_string_to_double(m, c, c+44, int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aZ != J {
		W = aG
		goto c
	}
	f = aG
	goto b
A:
	l = m.Env.PyMem_Malloc(m, r+1)
	a = m.M
	if l == 0 {
		goto a
	}
	L = e
	O = l
	P = i
	R = 0
	S = 1
	K = L
	N = O
	ax = P
	Q = R
	ay = S
E:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(n)
	az = 95
	T = base.B2i32(n == az) | base.B2i32(n == 46) | base.B2i32(n&223 == 69)
	U = N + base.B2i32(n != az)
	aA = ax + -1
	if aA != 0 {
		L = K + 1
		O = U
		P = aA
		R = ay&T | Q
		S = T
		K = L
		N = O
		ax = P
		Q = R
		ay = S
		goto E
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	if Q|T != 0 {
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	m.Env.PyMem_Free(m, l)
	a = m.M
	goto a
C:
	J = aw
	goto D
H:
	aH = m.Env.PyOS_string_to_double(m, l, c+44, int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.PyMem_Free(m, l)
	a = m.M
	if a0 == V {
		f = aH
		goto b
	}
	W = aH
	goto c
F:
	V = aB
	goto G
}
func Fn6713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G20
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[157])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+8445)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[158])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[157])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G20
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[157])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+8445)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G19
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G20
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G20
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G18
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+40250)
	a = m.M
	return 0
r:
	aj = m.G19
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G20
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G20
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G18
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+40250)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+8445)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G18
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+40250)
	a = m.M
	return 0
}
func Fn6731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, f, ak, B, al, C, D, g, am, q, an, E, c, ao, r int32
	var F, ap, d, G, H, l, I, n, o, J, aq, K, ar, as, at, s int32
	var L, N, t, u, O, au, P, Q, h, R, av, v, w, x, S, aw int32
	var T, y, U, ax, V, W, ay, az, X, aA, Y, Z, i, aB, z, aC int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	var ah, ai int64
	_, _, _, _ = am, ao, ap, aB
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[159])))
	if B < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 16 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[159]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+854724+D<<2)+436))
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(g))) = ah
	am = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	aq = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	K = 4
	ar = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = at
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	h = m.Env.PyTuple_New(m, f)
	a = m.M
	if h != 0 {
		goto o
	}
	k = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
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
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == R {
		goto r
	}
	v = h + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = aw
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = ax
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	ay = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ay != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	az = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[159])))
	if X < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 16 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[159]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+854724+Z<<2)+436))
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(i))) = ai
	aB = m.Env.PyObject_Init(m, i, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	j = i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn6815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn6932(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn6933(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn6933(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn6934(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn6933(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn6942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, N, b, p, l, q, O, P, c, Q, r, R, s, n, S, T int32
	var t, U, V, W, X, u, Y, Z, aa, d, ab, v, ac, w, ad, x int32
	var g, ae, af, ag, y, z, h, A, B, i, C, D, E, e, ah, F int32
	var ai, G, H, j, I, J, aj, k, K, ak, L, al, am, f int32
	var an, ao int64
	_ = ag
	o = 0
	N = m.G0
	b = N - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	p = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	if l3 == o {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l <= -1 {
		goto a
	}
	if l == 0 {
		goto f
	}
	if l2 != 0 {
		goto g
	}
	q = 0
	O = m.G1
	P = Fn6927(m, l3, l1+l2<<2, b+32, b+48, q, l, O+30038)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if P < q {
		goto l
	}
	if c != 0 {
		n = c
		goto m
	}
	Q = m.G11
	r = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < r {
		goto n
	}
	R = m.G11
	*(*int32)(unsafe.Add(a, uint32(R))) = r + 1
n:
	s = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	n = s
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S != 0 {
		goto o
	}
	T = m.G11
	t = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < t {
		goto p
	}
	U = m.G11
	*(*int32)(unsafe.Add(a, uint32(U))) = t + 1
p:
	V = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W != 0 {
		e = n
		goto h
	}
	X = m.G11
	u = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < u {
		goto q
	}
	Y = m.G11
	*(*int32)(unsafe.Add(a, uint32(Y))) = u + 1
q:
	Z = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	e = n
h:
	ah = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < F {
		goto r
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = F + 1
r:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if j == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	aj = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k == 0 {
		f = aj
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = m.G5
	if 1073741823 < K {
		f = ak
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	al = m.G5
	if L != 0 {
		f = al
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	am = m.G5
	f = am
b:
	m.G0 = b + 64
	return f
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if h == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if i == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	E = m.G1
	Fn6807(m, E+30009, 112, E+839)
	a = m.M
	f = 0
	goto b
l:
	if c == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 30038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 21106
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, g+104387, b)
	a = m.M
	goto a
f:
	if l2 != 0 {
		goto g
	}
	aa = m.G11
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	if d < 1073741824 {
		goto s
	}
	ab = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
j:
	ac = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
k:
	x = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	e = x
	goto h
t:
	w = m.G11
	*(*int32)(unsafe.Add(a, uint32(w))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	if 1073741821 < d {
		goto k
	}
	ad = m.G11
	*(*int32)(unsafe.Add(a, uint32(ad))) = d + 3
	goto k
s:
	v = m.G11
	*(*int32)(unsafe.Add(a, uint32(v))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	if d != 1073741823 {
		goto t
	}
	goto j
	goto j
}
func Fn7189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, T, b, U, r, s, u, V, W, d, k, X, Y, Z, l, v int32
	var f, w, n, x, aa, y, z, g, ab, o, ac, ad, ae, A, B, af int32
	var C, D, E, F, G, e, H, ag, h, ah, ai, aj, ak, al, p, I int32
	var J, i, K, L, N, O, P, Q, c, q, R, S, j int32
	var am int64
	_, _, _ = Z, ab, ae
	t = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	U = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == t {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 78973
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104795
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, o+104387, b)
	a = m.M
a:
	G = m.G1
	Fn7028(m, G+78696, 191, G+1830)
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
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		j = c
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	c = P
	goto b
d:
	K = m.G1
	Fn7028(m, K+78696, 191, K+1830)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		c = 0
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	O = 0
	if N != 0 {
		c = O
		goto b
	}
	P = O
	Q = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
m:
	ag = m.G2
	h = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	p = Fn7178(m, ah, ag+3883, ai, e, aj, ak, al)
	a = m.M
	if p == 0 {
		i = e
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		c = p
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J == 0 {
		P = p
		Q = e
		goto h
	}
	c = p
	goto b
j:
	af = *(*int32)(unsafe.Add(a, uint32(n)+152))
	C = m.T0[af].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if C != 0 {
		e = C
		goto i
	}
	D = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		i = D
		goto d
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = E + 1
	i = F
	goto d
n:
	if d == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	w = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[163])))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[164])))
	if x < 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aa != 12 {
		goto j
	}
	y = m.G1
	z = x + -1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[164]))) = z
	g = *(*int32)(unsafe.Add(a, uint32(y+856948+z<<2)+3172))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ab = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < v {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	V = m.G1
	W = Fn7161(m, l3, l1+l2<<2, b+64, b+76, l2, r, V+78973)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < 0 {
		goto n
	}
	if l2 != 0 {
		f = d
		goto e
	}
	if d != 0 {
		f = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 78973
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104795
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, k+104387, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < u {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = u + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn7213(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var X, aI, c, s, b, e, g, Y, Z, o, aa, ab, h, i, ac, t int32
	var ad, d, aJ, aK, aL, aM, ae, aN, af, aO, j, ag, aP, aQ, aR, aS int32
	var ah, u, ai, aj, ak, al, v, p, aT, q, aU, aV, aW, w, x, am int32
	var an, y, ao, ap, aX, aq, ar, r, aY, z, A, B, C, as, D, E int32
	var F, at, G, k, au, H, I, av, aw, J, aZ, l, K, L, N, O int32
	var ax, P, Q, R, ay, S, n, az, T, U, aA, aB, V, a0, a1 int32
	var aC, aD, aE, aF, aG, aH, W, a2, f float64
	X = 0
	aI = m.G0
	c = aI - 48
	m.G0 = c
	s = X - l1
	b = X
g:
	e = l1 + b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	Y = l1 + l2
	Z = Y + -1
	if uint32(Z) <= uint32(e) {
		h = Y
		goto e
	}
	o = Z
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(aa+-9) < 5 {
		goto i
	}
	if aa != 32 {
		goto j
	}
i:
	ab = o + -1
	if uint32(e) < uint32(ab) {
		o = ab
		goto h
	}
	h = e + 1
e:
	i = h + s - b
	if i < 1 {
		goto a
	}
	ac = base.B2i32(g == 43) | base.B2i32(g == 45)
	t = h - ac + s
	ad = t + -3
	d = l1 + ac + b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aJ + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto k
	default:
	case 27, 59:
		goto l
	case 32, 64:
		goto m
	}
a:
	a2 = Fn7216(m, l0)
	a = m.M
	f = a2
b:
	m.G0 = c + 48
	return f
d:
	b = b + 1
	goto g
j:
	h = o + 1
	goto e
k:
	ah = 1
	if ah < i {
		goto n
	}
	u = ah
o:
	ai = u & 3
	aj = 0
	if i < 4 {
		am = aj
		an = aj
		goto p
	}
	ak = 0
	al = ak
	v = ak
q:
	p = e + v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 95
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	w = al + base.B2i32(aT != q) + base.B2i32(aU != q) + base.B2i32(aV != q) + base.B2i32(aW != q)
	x = v + 4
	if u&2147483644 != x {
		al = w
		v = x
		goto q
	}
	if ai == 0 {
		r = w
		goto r
	}
	am = w
	an = x
p:
	y = l1 + an + b
	ao = am
	ap = ai
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aq = ao + base.B2i32(aX != 95)
	ar = ap + -1
	if ar != 0 {
		y = y + 1
		ao = aq
		ap = ar
		goto s
	}
	r = aq
r:
	if h-r+s != b {
		goto t
	}
	aF = m.Env.PyOS_string_to_double(m, e, c+44, int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != h {
		W = aF
		goto c
	}
	f = aF
	goto b
l:
	if uint32(t-b) < 3 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = 223
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = base.B2i32(aM&ae == 78) & base.B2i32(aN&ae == 70)
	if ad != b {
		goto f
	}
	if af == 0 {
		goto f
	}
	if g == 45 {
		goto u
	}
	aD = math.Float64frombits(uint64(0x7ff0000000000000))
v:
	f = aD
	goto b
m:
	if ad != b {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aK&223 != 65 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aL&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto w
	}
	aC = math.Float64frombits(uint64(0x7ff8000000000000))
x:
	f = aC
	goto b
w:
	aC = math.Float64frombits(uint64(0xfff8000000000000))
	goto x
f:
	if t+-8 != b {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = 223
	ag = 73
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if af&(base.B2i32(aO&j == ag)&base.B2i32(aP&j == 78)&base.B2i32(aQ&j == ag)&base.B2i32(aR&j == 84)&base.B2i32(aS&j == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
z:
	f = aE
	goto b
u:
	aD = math.Float64frombits(uint64(0xfff0000000000000))
	goto v
y:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto z
n:
	u = i
	goto o
c:
	if base.F64_ne(W, float64(-1)) != 0 {
		goto a
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		f = float64(-1)
		goto b
	}
	goto a
t:
	if 39 < uint32(r) {
		goto A
	}
	A = e
	C = c
	D = i
	F = 0
	G = 1
	z = A
	B = C
	as = D
	E = F
	at = G
B:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(k)
	au = 95
	H = base.B2i32(k == au) | base.B2i32(k == 46) | base.B2i32(k&223 == 69)
	I = B + base.B2i32(k != au)
	av = as + -1
	if av != 0 {
		A = z + 1
		C = I
		D = av
		F = at&H | E
		G = H
		z = A
		B = C
		as = D
		E = F
		at = G
		goto B
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aw)
	if E|H != 0 {
		goto C
	}
	J = I
D:
	if J == 0 {
		goto a
	}
	aG = m.Env.PyOS_string_to_double(m, c, c+44, int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aZ != J {
		W = aG
		goto c
	}
	f = aG
	goto b
A:
	l = m.Env.PyMem_Malloc(m, r+1)
	a = m.M
	if l == 0 {
		goto a
	}
	L = e
	O = l
	P = i
	R = 0
	S = 1
	K = L
	N = O
	ax = P
	Q = R
	ay = S
E:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(n)
	az = 95
	T = base.B2i32(n == az) | base.B2i32(n == 46) | base.B2i32(n&223 == 69)
	U = N + base.B2i32(n != az)
	aA = ax + -1
	if aA != 0 {
		L = K + 1
		O = U
		P = aA
		R = ay&T | Q
		S = T
		K = L
		N = O
		ax = P
		Q = R
		ay = S
		goto E
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	if Q|T != 0 {
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	m.Env.PyMem_Free(m, l)
	a = m.M
	goto a
C:
	J = aw
	goto D
H:
	aH = m.Env.PyOS_string_to_double(m, l, c+44, int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.PyMem_Free(m, l)
	a = m.M
	if a0 == V {
		f = aH
		goto b
	}
	W = aH
	goto c
F:
	V = aB
	goto G
}
func Fn7242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G20
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[170])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+8445)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[171])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[170])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G20
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[170])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+8445)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G19
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G20
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G20
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G18
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+40250)
	a = m.M
	return 0
r:
	aj = m.G19
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G20
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G20
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G18
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+40250)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+8445)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G18
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+40250)
	a = m.M
	return 0
}
func Fn7254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn7296(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn7297(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn7297(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn7298(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn7297(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn7343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G20
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[172])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+8445)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[173])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[172])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G20
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[172])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+8445)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G19
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G20
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G20
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G18
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+40250)
	a = m.M
	return 0
r:
	aj = m.G19
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G20
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G20
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G18
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+40250)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+8445)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G18
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+40250)
	a = m.M
	return 0
}
func Fn7401(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, n, ab, o, p, c, q, r, ac, s, t, d, u, v, ad int32
	var w, x, e, y, z, ae, A, B, f, C, D, af, E, F, g, G int32
	var H, ag, I, J, h, K, L, ah, N, O, i, P, Q, ai, R, S int32
	var j, T, U, aj, V, W, k, X, Y, ak, Z, aa int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
	} else {
		ab = m.G5
		*(*int32)(unsafe.Add(a, uint32(ab))) = n + 1
	}
	if b == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < r {
	} else {
		ac = m.G5
		*(*int32)(unsafe.Add(a, uint32(ac))) = r + 1
	}
	if c == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < v {
	} else {
		ad = m.G5
		*(*int32)(unsafe.Add(a, uint32(ad))) = v + 1
	}
	if d == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
	} else {
		ae = m.G5
		*(*int32)(unsafe.Add(a, uint32(ae))) = z + 1
	}
	if e == 0 {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < D {
	} else {
		af = m.G5
		*(*int32)(unsafe.Add(a, uint32(af))) = D + 1
	}
	if f == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
	} else {
		ag = m.G5
		*(*int32)(unsafe.Add(a, uint32(ag))) = H + 1
	}
	if g == 0 {
	} else {
		I = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
	} else {
		ah = m.G5
		*(*int32)(unsafe.Add(a, uint32(ah))) = L + 1
	}
	if h == 0 {
	} else {
		N = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < N {
		} else {
			O = N + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = O
			if O != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
	} else {
		ai = m.G5
		*(*int32)(unsafe.Add(a, uint32(ai))) = Q + 1
	}
	if i == 0 {
	} else {
		R = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < R {
		} else {
			S = R + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = S
			if S != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = T
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
	} else {
		aj = m.G5
		*(*int32)(unsafe.Add(a, uint32(aj))) = U + 1
	}
	if j == 0 {
	} else {
		V = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < V {
		} else {
			W = V + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = W
			if W != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
	} else {
		ak = m.G5
		*(*int32)(unsafe.Add(a, uint32(ak))) = Y + 1
	}
	if k == 0 {
	} else {
		Z = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < Z {
		} else {
			aa = Z + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = aa
			if aa != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, V, b, W, r, s, v, t, X, Y, d, j, Z, aa, ab, k int32
	var w, f, x, l, y, ac, z, A, g, ad, n, ae, af, ag, B, C int32
	var ah, D, E, F, G, H, e, I, ai, o, aj, ak, J, al, p, K int32
	var L, h, N, O, P, Q, R, S, c, q, T, U, i int32
	var am int64
	_, _, _ = ab, ad, ag
	u = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	W = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == u {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 12455
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104795
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, n+104387, b)
	a = m.M
a:
	H = m.G1
	Fn7346(m, H+12431, 366, H+1454)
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
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		i = c
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = R
	goto b
d:
	N = m.G1
	Fn7346(m, N+12431, 366, N+1454)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		c = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	Q = 0
	if P != 0 {
		c = Q
		goto b
	}
	R = Q
	S = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
m:
	ai = m.G2
	o = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	J = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[179])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	p = Fn7479(m, aj, ai+4041, ak, e, J, J, al)
	a = m.M
	if p == 0 {
		h = e
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L == 0 {
		R = p
		S = e
		goto h
	}
	c = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+152))
	D = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if D != 0 {
		e = D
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
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[175])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[176])))
	if y < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ac != 12 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[176]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+861268+A<<2)+1600))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ad = m.Env.PyObject_Init(m, g, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
	goto i
f:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	f = k
	goto e
g:
	t = 0
	X = m.G1
	Y = Fn7464(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, X+12455, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < t {
		goto n
	}
	if l2 != 0 {
		f = d
		goto e
	}
	if d != 0 {
		f = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 12455
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104795
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, j+104387, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn7595(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var X, aI, c, s, b, e, g, Y, Z, o, aa, ab, h, i, ac, t int32
	var ad, d, aJ, aK, aL, aM, ae, aN, af, aO, j, ag, aP, aQ, aR, aS int32
	var ah, u, ai, aj, ak, al, v, p, aT, q, aU, aV, aW, w, x, am int32
	var an, y, ao, ap, aX, aq, ar, r, aY, z, A, B, C, as, D, E int32
	var F, at, G, k, au, H, I, av, aw, J, aZ, l, K, L, N, O int32
	var ax, P, Q, R, ay, S, n, az, T, U, aA, aB, V, a0, a1 int32
	var aC, aD, aE, aF, aG, aH, W, a2, f float64
	X = 0
	aI = m.G0
	c = aI - 48
	m.G0 = c
	s = X - l1
	b = X
g:
	e = l1 + b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	Y = l1 + l2
	Z = Y + -1
	if uint32(Z) <= uint32(e) {
		h = Y
		goto e
	}
	o = Z
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(aa+-9) < 5 {
		goto i
	}
	if aa != 32 {
		goto j
	}
i:
	ab = o + -1
	if uint32(e) < uint32(ab) {
		o = ab
		goto h
	}
	h = e + 1
e:
	i = h + s - b
	if i < 1 {
		goto a
	}
	ac = base.B2i32(g == 43) | base.B2i32(g == 45)
	t = h - ac + s
	ad = t + -3
	d = l1 + ac + b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aJ + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto k
	default:
	case 27, 59:
		goto l
	case 32, 64:
		goto m
	}
a:
	a2 = Fn7599(m, l0)
	a = m.M
	f = a2
b:
	m.G0 = c + 48
	return f
d:
	b = b + 1
	goto g
j:
	h = o + 1
	goto e
k:
	ah = 1
	if ah < i {
		goto n
	}
	u = ah
o:
	ai = u & 3
	aj = 0
	if i < 4 {
		am = aj
		an = aj
		goto p
	}
	ak = 0
	al = ak
	v = ak
q:
	p = e + v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 95
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	w = al + base.B2i32(aT != q) + base.B2i32(aU != q) + base.B2i32(aV != q) + base.B2i32(aW != q)
	x = v + 4
	if u&2147483644 != x {
		al = w
		v = x
		goto q
	}
	if ai == 0 {
		r = w
		goto r
	}
	am = w
	an = x
p:
	y = l1 + an + b
	ao = am
	ap = ai
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aq = ao + base.B2i32(aX != 95)
	ar = ap + -1
	if ar != 0 {
		y = y + 1
		ao = aq
		ap = ar
		goto s
	}
	r = aq
r:
	if h-r+s != b {
		goto t
	}
	aF = m.Env.PyOS_string_to_double(m, e, c+44, int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != h {
		W = aF
		goto c
	}
	f = aF
	goto b
l:
	if uint32(t-b) < 3 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = 223
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = base.B2i32(aM&ae == 78) & base.B2i32(aN&ae == 70)
	if ad != b {
		goto f
	}
	if af == 0 {
		goto f
	}
	if g == 45 {
		goto u
	}
	aD = math.Float64frombits(uint64(0x7ff0000000000000))
v:
	f = aD
	goto b
m:
	if ad != b {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aK&223 != 65 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aL&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto w
	}
	aC = math.Float64frombits(uint64(0x7ff8000000000000))
x:
	f = aC
	goto b
w:
	aC = math.Float64frombits(uint64(0xfff8000000000000))
	goto x
f:
	if t+-8 != b {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = 223
	ag = 73
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if af&(base.B2i32(aO&j == ag)&base.B2i32(aP&j == 78)&base.B2i32(aQ&j == ag)&base.B2i32(aR&j == 84)&base.B2i32(aS&j == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
z:
	f = aE
	goto b
u:
	aD = math.Float64frombits(uint64(0xfff0000000000000))
	goto v
y:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto z
n:
	u = i
	goto o
c:
	if base.F64_ne(W, float64(-1)) != 0 {
		goto a
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		f = float64(-1)
		goto b
	}
	goto a
t:
	if 39 < uint32(r) {
		goto A
	}
	A = e
	C = c
	D = i
	F = 0
	G = 1
	z = A
	B = C
	as = D
	E = F
	at = G
B:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(k)
	au = 95
	H = base.B2i32(k == au) | base.B2i32(k == 46) | base.B2i32(k&223 == 69)
	I = B + base.B2i32(k != au)
	av = as + -1
	if av != 0 {
		A = z + 1
		C = I
		D = av
		F = at&H | E
		G = H
		z = A
		B = C
		as = D
		E = F
		at = G
		goto B
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aw)
	if E|H != 0 {
		goto C
	}
	J = I
D:
	if J == 0 {
		goto a
	}
	aG = m.Env.PyOS_string_to_double(m, c, c+44, int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aZ != J {
		W = aG
		goto c
	}
	f = aG
	goto b
A:
	l = m.Env.PyMem_Malloc(m, r+1)
	a = m.M
	if l == 0 {
		goto a
	}
	L = e
	O = l
	P = i
	R = 0
	S = 1
	K = L
	N = O
	ax = P
	Q = R
	ay = S
E:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(n)
	az = 95
	T = base.B2i32(n == az) | base.B2i32(n == 46) | base.B2i32(n&223 == 69)
	U = N + base.B2i32(n != az)
	aA = ax + -1
	if aA != 0 {
		L = K + 1
		O = U
		P = aA
		R = ay&T | Q
		S = T
		K = L
		N = O
		ax = P
		Q = R
		ay = S
		goto E
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	if Q|T != 0 {
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	m.Env.PyMem_Free(m, l)
	a = m.M
	goto a
C:
	J = aw
	goto D
H:
	aH = m.Env.PyOS_string_to_double(m, l, c+44, int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.PyMem_Free(m, l)
	a = m.M
	if a0 == V {
		f = aH
		goto b
	}
	W = aH
	goto c
F:
	V = aB
	goto G
}
func Fn7646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G20
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[181])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+8445)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[182])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[181])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G20
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[181])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+8445)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G19
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G20
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G20
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G18
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+40250)
	a = m.M
	return 0
r:
	aj = m.G19
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G20
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G20
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G18
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+40250)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+8445)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G18
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+40250)
	a = m.M
	return 0
}
func Fn7653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn7711(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn7712(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn7712(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn7713(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn7712(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn7799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn7896(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn7897(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn7897(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn7898(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn7897(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn7914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, d, b, al, am, an, ao, ap, e, B, aq, ar, as, j, at, au int32
	var C, D, k, av, E, l, F, G, H, aw, f, s, c, ax, I, ay int32
	var t, J, u, K, L, v, w, N, g, x, O, P, az, aA, aB, h int32
	var Q, R, S, T, U, V, y, W, X, n, Y, Z, i, aa, ab, aC int32
	var aD, ac, ad, ae, o, af, ag, p, q, ah, ai, z, aE, aj, r, A int32
	_ = as
	ak = m.G0
	d = ak - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch al {
	case 0:
		goto p
	case 1:
		goto q
	default:
		A = 0
	}
h:
	m.G0 = d + 16
	return A
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7808(m, l0)
	a = m.M
	A = r
	goto h
a:
	z = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aE == z {
		r = z
		goto b
	}
	aj = m.G1
	Fn7916(m)
	a = m.M
	Fn7795(m, aj+29050, 118, aj+1337)
	a = m.M
	r = z
	goto b
i:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
d:
	if p == 0 {
		goto a
	}
	q = p
	goto i
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	if n == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
r:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	ac = m.Env.PyObject_VectorcallMethod(m, aD, d+8, int32(-2147483647), ab)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if ac == 0 {
		p = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	A = ac
	goto h
c:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		r = S
		goto b
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	r = U
	goto b
m:
	O = m.T0[x].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if O != 0 {
		V = N
		y = g
		W = O
		X = x
		goto j
	}
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		h = g
		goto c
	}
	az = m.G27
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = Fn7819(m, P, aA)
	a = m.M
	if aB == 0 {
		p = g
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	h = g
	goto c
g:
	ax = m.G37
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != ax {
		goto s
	}
	if I <= f {
		h = c
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(ay+f<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if J < 1073741824 {
		L = J
		v = t
		goto n
	}
	w = t
o:
	V = f + 1
	y = c
	W = w
	X = 0
	goto j
q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	if l2 == F {
		p = l
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if H != 0 {
		N = G
		g = l
		x = H
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = G
	s = aw
	c = l
	goto g
p:
	am = m.G5
	if l2 == am {
		goto t
	}
	if l2 == 0 {
		goto a
	}
	an = m.G1
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+29677)
	a = m.M
	goto a
t:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		B = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = B + 99464
		aq = m.G35
		ar = *(*int32)(unsafe.Add(a, uint32(aq)))
		as = m.Env.PyErr_Format(m, ar, B+5851, d)
		a = m.M
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = m.G37
	if j == at {
		goto u
	}
	au = m.G32
	if j != au {
		goto v
	}
u:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		f = C
		s = j
		c = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
	f = C
	s = j
	c = e
	goto g
v:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	E = *(*int32)(unsafe.Add(a, uint32(av)+112))
	if E == 0 {
		q = k
		goto i
	}
	N = -1
	g = k
	x = E
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
	w = v
	goto o
s:
	if I <= f {
		h = c
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+f<<2+16)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		w = u
		goto o
	}
	L = K
	v = u
	goto n
}
func Fn7922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, P, b, Q, p, q, v, r, R, S, d, i, T, U, V, j int32
	var w, f, W, x, X, y, Y, k, Z, aa, ab, z, A, ac, e, g int32
	var ad, l, ae, af, ag, B, c, C, D, E, ah, ai, aj, F, G, H int32
	var I, s, t, J, K, n, o, L, N, O, h int32
	var ak int64
	_, _ = V, ab
	u = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	Q = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	if l3 == u {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 82333
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104795
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
a:
	O = m.G1
	Fn7795(m, O+82167, 147, O+1337)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
f:
	g = 0
	if e == g {
		s = g
		t = g
		goto g
	}
	ad = m.G1
	l = m.Env.PyObject_Repr(m, e)
	a = m.M
	if l == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[186])))
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ag = m.G25
	if af == ag {
		c = l
		goto m
	}
	B = Fn7912(m, l, ae)
	a = m.M
	if B == 0 {
		goto h
	}
	c = B
m:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	E = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = Fn7913(m, b+64, 3, aj+32, F<<25>>31+int32(uint32(F)>>2)&7)
	a = m.M
	if G != 0 {
		goto n
	}
	s = c
	t = 0
g:
	Fn7769(m, t)
	a = m.M
	Fn7769(m, s)
	a = m.M
	J = m.G1
	Fn7795(m, J+82167, 148, J+1337)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		h = g
		goto b
	}
	n = K
	o = g
o:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		h = o
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		h = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = o
	goto b
p:
	ac = m.Env.PyObject_GetAttr(m, f, x)
	a = m.M
	e = ac
	goto f
q:
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	W = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[185])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if y == 0 {
		goto p
	}
	Y = m.T0[y].(func(*base.Module, int32, int32) int32)(m, f, x)
	a = m.M
	e = Y
	goto f
d:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	f = j
	goto c
e:
	r = 0
	R = m.G1
	S = Fn7900(m, l3, l1+l2<<2, b+64, r, b+60, l2, p, R+82333, r)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S < r {
		goto q
	}
	if l2 != 0 {
		f = d
		goto c
	}
	if d != 0 {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 82333
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104795
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, i+104387, b+32)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto e
h:
	s = 0
	t = e
	goto g
n:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	n = f
	o = G
	goto o
}
func Fn7948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, P, b, Q, p, q, v, r, R, S, d, i, T, U, V, j int32
	var w, f, W, x, X, y, Y, k, Z, aa, ab, z, A, ac, e, g int32
	var ad, l, ae, af, ag, B, c, C, D, E, ah, ai, aj, F, G, H int32
	var I, s, t, J, K, n, o, L, N, O, h int32
	var ak int64
	_, _ = V, ab
	u = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	Q = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	if l3 == u {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 82333
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104795
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
a:
	O = m.G1
	Fn7795(m, O+82220, 322, O+1337)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
f:
	g = 0
	if e == g {
		s = g
		t = g
		goto g
	}
	ad = m.G1
	l = m.Env.PyObject_Repr(m, e)
	a = m.M
	if l == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[186])))
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ag = m.G25
	if af == ag {
		c = l
		goto m
	}
	B = Fn7912(m, l, ae)
	a = m.M
	if B == 0 {
		goto h
	}
	c = B
m:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	E = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = Fn7913(m, b+64, 3, aj+35, F<<25>>31+int32(uint32(F)>>2)&7)
	a = m.M
	if G != 0 {
		goto n
	}
	s = c
	t = 0
g:
	Fn7769(m, t)
	a = m.M
	Fn7769(m, s)
	a = m.M
	J = m.G1
	Fn7795(m, J+82220, 323, J+1337)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		h = g
		goto b
	}
	n = K
	o = g
o:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		h = o
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		h = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = o
	goto b
p:
	ac = m.Env.PyObject_GetAttr(m, f, x)
	a = m.M
	e = ac
	goto f
q:
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	W = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[189])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if y == 0 {
		goto p
	}
	Y = m.T0[y].(func(*base.Module, int32, int32) int32)(m, f, x)
	a = m.M
	e = Y
	goto f
d:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	f = j
	goto c
e:
	r = 0
	R = m.G1
	S = Fn7900(m, l3, l1+l2<<2, b+64, r, b+60, l2, p, R+82333, r)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S < r {
		goto q
	}
	if l2 != 0 {
		f = d
		goto c
	}
	if d != 0 {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 82333
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104795
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, i+104387, b+32)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto e
h:
	s = 0
	t = e
	goto g
n:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	n = f
	o = G
	goto o
}
func Fn7982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn8075(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn8076(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn8076(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn8077(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn8076(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn7984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G20
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[191])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+8445)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[192])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[191])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G20
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[191])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+8445)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G19
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G20
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G20
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G18
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+40250)
	a = m.M
	return 0
r:
	aj = m.G19
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G20
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G20
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G18
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+40250)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+8445)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G18
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+40250)
	a = m.M
	return 0
}
func Fn8274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G20
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[193])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+8445)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[194])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[193])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G20
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[193])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+8445)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G19
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G20
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G20
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G18
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+40250)
	a = m.M
	return 0
r:
	aj = m.G19
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G20
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G20
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G18
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+40250)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+8445)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G18
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+40250)
	a = m.M
	return 0
}
func Fn8572(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var X, aI, c, s, b, e, g, Y, Z, o, aa, ab, h, i, ac, t int32
	var ad, d, aJ, aK, aL, aM, ae, aN, af, aO, j, ag, aP, aQ, aR, aS int32
	var ah, u, ai, aj, ak, al, v, p, aT, q, aU, aV, aW, w, x, am int32
	var an, y, ao, ap, aX, aq, ar, r, aY, z, A, B, C, as, D, E int32
	var F, at, G, k, au, H, I, av, aw, J, aZ, l, K, L, N, O int32
	var ax, P, Q, R, ay, S, n, az, T, U, aA, aB, V, a0, a1 int32
	var aC, aD, aE, aF, aG, aH, W, a2, f float64
	X = 0
	aI = m.G0
	c = aI - 48
	m.G0 = c
	s = X - l1
	b = X
g:
	e = l1 + b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	Y = l1 + l2
	Z = Y + -1
	if uint32(Z) <= uint32(e) {
		h = Y
		goto e
	}
	o = Z
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(aa+-9) < 5 {
		goto i
	}
	if aa != 32 {
		goto j
	}
i:
	ab = o + -1
	if uint32(e) < uint32(ab) {
		o = ab
		goto h
	}
	h = e + 1
e:
	i = h + s - b
	if i < 1 {
		goto a
	}
	ac = base.B2i32(g == 43) | base.B2i32(g == 45)
	t = h - ac + s
	ad = t + -3
	d = l1 + ac + b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aJ + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto k
	default:
	case 27, 59:
		goto l
	case 32, 64:
		goto m
	}
a:
	a2 = Fn8576(m, l0)
	a = m.M
	f = a2
b:
	m.G0 = c + 48
	return f
d:
	b = b + 1
	goto g
j:
	h = o + 1
	goto e
k:
	ah = 1
	if ah < i {
		goto n
	}
	u = ah
o:
	ai = u & 3
	aj = 0
	if i < 4 {
		am = aj
		an = aj
		goto p
	}
	ak = 0
	al = ak
	v = ak
q:
	p = e + v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 95
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	w = al + base.B2i32(aT != q) + base.B2i32(aU != q) + base.B2i32(aV != q) + base.B2i32(aW != q)
	x = v + 4
	if u&2147483644 != x {
		al = w
		v = x
		goto q
	}
	if ai == 0 {
		r = w
		goto r
	}
	am = w
	an = x
p:
	y = l1 + an + b
	ao = am
	ap = ai
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aq = ao + base.B2i32(aX != 95)
	ar = ap + -1
	if ar != 0 {
		y = y + 1
		ao = aq
		ap = ar
		goto s
	}
	r = aq
r:
	if h-r+s != b {
		goto t
	}
	aF = m.Env.PyOS_string_to_double(m, e, c+44, int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != h {
		W = aF
		goto c
	}
	f = aF
	goto b
l:
	if uint32(t-b) < 3 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = 223
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = base.B2i32(aM&ae == 78) & base.B2i32(aN&ae == 70)
	if ad != b {
		goto f
	}
	if af == 0 {
		goto f
	}
	if g == 45 {
		goto u
	}
	aD = math.Float64frombits(uint64(0x7ff0000000000000))
v:
	f = aD
	goto b
m:
	if ad != b {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aK&223 != 65 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aL&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto w
	}
	aC = math.Float64frombits(uint64(0x7ff8000000000000))
x:
	f = aC
	goto b
w:
	aC = math.Float64frombits(uint64(0xfff8000000000000))
	goto x
f:
	if t+-8 != b {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = 223
	ag = 73
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if af&(base.B2i32(aO&j == ag)&base.B2i32(aP&j == 78)&base.B2i32(aQ&j == ag)&base.B2i32(aR&j == 84)&base.B2i32(aS&j == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
z:
	f = aE
	goto b
u:
	aD = math.Float64frombits(uint64(0xfff0000000000000))
	goto v
y:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto z
n:
	u = i
	goto o
c:
	if base.F64_ne(W, float64(-1)) != 0 {
		goto a
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		f = float64(-1)
		goto b
	}
	goto a
t:
	if 39 < uint32(r) {
		goto A
	}
	A = e
	C = c
	D = i
	F = 0
	G = 1
	z = A
	B = C
	as = D
	E = F
	at = G
B:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(k)
	au = 95
	H = base.B2i32(k == au) | base.B2i32(k == 46) | base.B2i32(k&223 == 69)
	I = B + base.B2i32(k != au)
	av = as + -1
	if av != 0 {
		A = z + 1
		C = I
		D = av
		F = at&H | E
		G = H
		z = A
		B = C
		as = D
		E = F
		at = G
		goto B
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aw)
	if E|H != 0 {
		goto C
	}
	J = I
D:
	if J == 0 {
		goto a
	}
	aG = m.Env.PyOS_string_to_double(m, c, c+44, int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aZ != J {
		W = aG
		goto c
	}
	f = aG
	goto b
A:
	l = m.Env.PyMem_Malloc(m, r+1)
	a = m.M
	if l == 0 {
		goto a
	}
	L = e
	O = l
	P = i
	R = 0
	S = 1
	K = L
	N = O
	ax = P
	Q = R
	ay = S
E:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(n)
	az = 95
	T = base.B2i32(n == az) | base.B2i32(n == 46) | base.B2i32(n&223 == 69)
	U = N + base.B2i32(n != az)
	aA = ax + -1
	if aA != 0 {
		L = K + 1
		O = U
		P = aA
		R = ay&T | Q
		S = T
		K = L
		N = O
		ax = P
		Q = R
		ay = S
		goto E
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	if Q|T != 0 {
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	m.Env.PyMem_Free(m, l)
	a = m.M
	goto a
C:
	J = aw
	goto D
H:
	aH = m.Env.PyOS_string_to_double(m, l, c+44, int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.PyMem_Free(m, l)
	a = m.M
	if a0 == V {
		f = aH
		goto b
	}
	W = aH
	goto c
F:
	V = aB
	goto G
}
func Fn8585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G37
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G36
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+34567, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn8593(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G32
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn8594(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G10
	if d != ai {
		goto r
	}
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn8594(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G38
	if d != am {
		goto t
	}
	an = m.G38
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn8595(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G36
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn8594(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn8623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G20
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[195])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+8445)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[196])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[195])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G20
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[195])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+8445)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G19
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G20
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G20
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G18
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+40250)
	a = m.M
	return 0
r:
	aj = m.G19
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G20
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G20
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G18
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+40250)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+8445)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G18
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+40250)
	a = m.M
	return 0
}
func Fn8906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G20
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[197])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+8445)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[198])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[197])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G20
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[197])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+8445)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G19
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G20
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G20
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G18
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+40250)
	a = m.M
	return 0
r:
	aj = m.G19
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G20
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G20
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G18
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+40250)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+8445)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G18
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+40250)
	a = m.M
	return 0
}
func Fn9451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, u, i, X, Y, Z, e, n, aa, ab, ac, ad, o, f, p int32
	var q, v, ae, af, ag, w, x, y, z, A, g, j, k, B, ah, ai int32
	var aj, ak, C, al, D, am, an, d, ao, E, ap, aq, ar, h, r, F int32
	var as, G, H, at, au, av, s, aw, ax, I, ay, J, az, aA, aB, aC int32
	var t, K, L, N, O, P, Q, R, l, S, T, U, V, c int32
	_, _, _ = Z, aj, ar
	W = m.G0
	b = W - 80
	m.G0 = b
	if l2 < 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 57540
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 21106
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, i+104387, b)
	a = m.M
	c = u
a:
	m.G0 = b + 80
	return c
i:
	if l3 == 0 {
		goto d
	}
	e = 0
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < e {
		c = e
		goto a
	}
	if n == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&4 != 0 {
		o = n
		goto j
	}
	ac = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if ac == 0 {
		c = e
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = ad
j:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		c = e
		goto a
	}
	if o < 1 {
		g = f
		goto c
	}
	p = l1 + l2<<2
	q = l3 + 16
	v = o
k:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = m.Env.PyDict_SetItem(m, f, ae, af)
	a = m.M
	if ag <= -1 {
		goto l
	}
	w = 4
	x = v + -1
	if x == 0 {
		g = f
		goto c
	}
	p = p + w
	q = q + w
	v = x
	goto k
e:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	c = U
	goto a
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != 0 {
		goto m
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 71208
	ah = m.G14
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, B+50000, b+32)
	a = m.M
b:
	R = m.G1
	Fn9234(m, R+57486, 1094, R+2736)
	a = m.M
	l = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		c = l
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		c = l
		goto a
	}
	U = l
	V = g
	goto e
d:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A != 0 {
		g = A
		goto c
	}
	c = 0
	goto a
l:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		c = e
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z == 0 {
		U = e
		V = f
		goto e
	}
	c = e
	goto a
m:
	ak = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[199])))
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	D = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if D == 0 {
		goto o
	}
	am = m.T0[D].(func(*base.Module, int32, int32) int32)(m, k, C)
	a = m.M
	d = am
p:
	if d == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ao != 0 {
		goto q
	}
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 71208
	ap = m.G14
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, E+50000, b+48)
	a = m.M
r:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
o:
	an = m.Env.PyObject_GetAttr(m, k, C)
	a = m.M
	d = an
	goto p
q:
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h == 0 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+12))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		G = r
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	G = as
s:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	H = b + 64 | 4
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[200])))
	av = m.G8
	s = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if au != s {
		goto t
	}
	I = 24
u:
	ay = m.G8
	J = *(*int32)(unsafe.Add(a, uint32(ay+I)))
	if J == 0 {
		goto f
	}
	az = m.G8
	aA = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, az, H, -2147483645, 0)
	a = m.M
	t = aA
v:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if t != 0 {
		l = t
		goto n
	}
	goto b
f:
	aB = m.G8
	aC = m.Env.PyObject_VectorcallDict(m, aB, H, int32(-2147483645), int32(0))
	a = m.M
	t = aC
	goto v
t:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+85)))
	if aw&8 == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)+28))
	I = ax
	goto u
}
func Fn9452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, u, i, X, Y, Z, e, n, aa, ab, ac, ad, o, f, p int32
	var q, v, ae, af, ag, w, x, y, z, A, g, j, k, B, ah, ai int32
	var aj, ak, C, al, D, am, an, d, ao, E, ap, aq, ar, h, r, F int32
	var as, G, H, at, au, av, s, aw, ax, I, ay, J, az, aA, aB, aC int32
	var t, K, L, N, O, P, Q, R, l, S, T, U, V, c int32
	_, _, _ = Z, aj, ar
	W = m.G0
	b = W - 80
	m.G0 = b
	if l2 < 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 57540
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 21106
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, i+104387, b)
	a = m.M
	c = u
a:
	m.G0 = b + 80
	return c
i:
	if l3 == 0 {
		goto d
	}
	e = 0
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < e {
		c = e
		goto a
	}
	if n == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&4 != 0 {
		o = n
		goto j
	}
	ac = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if ac == 0 {
		c = e
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = ad
j:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		c = e
		goto a
	}
	if o < 1 {
		g = f
		goto c
	}
	p = l1 + l2<<2
	q = l3 + 16
	v = o
k:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = m.Env.PyDict_SetItem(m, f, ae, af)
	a = m.M
	if ag <= -1 {
		goto l
	}
	w = 4
	x = v + -1
	if x == 0 {
		g = f
		goto c
	}
	p = p + w
	q = q + w
	v = x
	goto k
e:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	c = U
	goto a
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != 0 {
		goto m
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 71208
	ah = m.G14
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, B+50000, b+32)
	a = m.M
b:
	R = m.G1
	Fn9234(m, R+57486, 1101, R+2736)
	a = m.M
	l = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		c = l
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		c = l
		goto a
	}
	U = l
	V = g
	goto e
d:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A != 0 {
		g = A
		goto c
	}
	c = 0
	goto a
l:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		c = e
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z == 0 {
		U = e
		V = f
		goto e
	}
	c = e
	goto a
m:
	ak = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[199])))
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	D = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if D == 0 {
		goto o
	}
	am = m.T0[D].(func(*base.Module, int32, int32) int32)(m, k, C)
	a = m.M
	d = am
p:
	if d == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ao != 0 {
		goto q
	}
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 71208
	ap = m.G14
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, E+50000, b+48)
	a = m.M
r:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
o:
	an = m.Env.PyObject_GetAttr(m, k, C)
	a = m.M
	d = an
	goto p
q:
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h == 0 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+12))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		G = r
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	G = as
s:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	H = b + 64 | 4
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[200])))
	av = m.G8
	s = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if au != s {
		goto t
	}
	I = 24
u:
	ay = m.G8
	J = *(*int32)(unsafe.Add(a, uint32(ay+I)))
	if J == 0 {
		goto f
	}
	az = m.G8
	aA = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, az, H, -2147483645, 0)
	a = m.M
	t = aA
v:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if t != 0 {
		l = t
		goto n
	}
	goto b
f:
	aB = m.G8
	aC = m.Env.PyObject_VectorcallDict(m, aB, H, int32(-2147483645), int32(0))
	a = m.M
	t = aC
	goto v
t:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+85)))
	if aw&8 == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)+28))
	I = ax
	goto u
}
func Fn9453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, u, i, X, Y, Z, e, n, aa, ab, ac, ad, o, f, p int32
	var q, v, ae, af, ag, w, x, y, z, A, g, j, k, B, ah, ai int32
	var aj, ak, C, al, D, am, an, d, ao, E, ap, aq, ar, h, r, F int32
	var as, G, H, at, au, av, s, aw, ax, I, ay, J, az, aA, aB, aC int32
	var t, K, L, N, O, P, Q, R, l, S, T, U, V, c int32
	_, _, _ = Z, aj, ar
	W = m.G0
	b = W - 80
	m.G0 = b
	if l2 < 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 57540
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 21106
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, i+104387, b)
	a = m.M
	c = u
a:
	m.G0 = b + 80
	return c
i:
	if l3 == 0 {
		goto d
	}
	e = 0
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < e {
		c = e
		goto a
	}
	if n == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&4 != 0 {
		o = n
		goto j
	}
	ac = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if ac == 0 {
		c = e
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = ad
j:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		c = e
		goto a
	}
	if o < 1 {
		g = f
		goto c
	}
	p = l1 + l2<<2
	q = l3 + 16
	v = o
k:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = m.Env.PyDict_SetItem(m, f, ae, af)
	a = m.M
	if ag <= -1 {
		goto l
	}
	w = 4
	x = v + -1
	if x == 0 {
		g = f
		goto c
	}
	p = p + w
	q = q + w
	v = x
	goto k
e:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	c = U
	goto a
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != 0 {
		goto m
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 71208
	ah = m.G14
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, B+50000, b+32)
	a = m.M
b:
	R = m.G1
	Fn9234(m, R+57486, 1110, R+2736)
	a = m.M
	l = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		c = l
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		c = l
		goto a
	}
	U = l
	V = g
	goto e
d:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A != 0 {
		g = A
		goto c
	}
	c = 0
	goto a
l:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		c = e
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z == 0 {
		U = e
		V = f
		goto e
	}
	c = e
	goto a
m:
	ak = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[199])))
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	D = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if D == 0 {
		goto o
	}
	am = m.T0[D].(func(*base.Module, int32, int32) int32)(m, k, C)
	a = m.M
	d = am
p:
	if d == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ao != 0 {
		goto q
	}
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 71208
	ap = m.G14
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, E+50000, b+48)
	a = m.M
r:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
o:
	an = m.Env.PyObject_GetAttr(m, k, C)
	a = m.M
	d = an
	goto p
q:
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h == 0 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+12))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		G = r
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	G = as
s:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	H = b + 64 | 4
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[200])))
	av = m.G8
	s = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if au != s {
		goto t
	}
	I = 24
u:
	ay = m.G8
	J = *(*int32)(unsafe.Add(a, uint32(ay+I)))
	if J == 0 {
		goto f
	}
	az = m.G8
	aA = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, az, H, -2147483645, 0)
	a = m.M
	t = aA
v:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if t != 0 {
		l = t
		goto n
	}
	goto b
f:
	aB = m.G8
	aC = m.Env.PyObject_VectorcallDict(m, aB, H, int32(-2147483645), int32(0))
	a = m.M
	t = aC
	goto v
t:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+85)))
	if aw&8 == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)+28))
	I = ax
	goto u
}
