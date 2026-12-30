//go:build !arm64 && !amd64

package p124

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p123"
	"unsafe"
)

func Fn371(m *base.Module) int32 {
	a := m.M
	var C, b, l, D, n, E, o, F, G, H, I, J, K, e, L, p int32
	var N, q, O, P, Q, R, S, T, f, U, r, V, s, W, X, Y int32
	var Z, aa, ab, g, ac, t, ad, u, ae, af, ag, ah, ai, aj, h, ak int32
	var v, al, w, am, an, ao, ap, aq, ar, i, as, x, at, y, au, av int32
	var aw, ax, ay, az, j, aA, z, aB, A, aC, aD, aE, aF, aG, aH, c int32
	var B, k, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = E, J, N, S, V, aa, ad, ai, al, aq, at, ay, aB, aG
	C = m.G0
	b = C - 112
	m.G0 = b
	l = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[1])))
	E = m.Env.PyObject_GetOptionalAttr(m, D, n, b+108)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))) = o
		L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
		p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
		N = m.Env.PyObject_GetOptionalAttr(m, L, p, b+108)
		a = m.M
		q = *(*int32)(unsafe.Add(a, uint32(b)+108))
		if q != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))) = q
			U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
			r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
			V = m.Env.PyObject_GetOptionalAttr(m, U, r, b+108)
			a = m.M
			s = *(*int32)(unsafe.Add(a, uint32(b)+108))
			if s != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))) = s
				ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
				t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
				ad = m.Env.PyObject_GetOptionalAttr(m, ac, t, b+108)
				a = m.M
				u = *(*int32)(unsafe.Add(a, uint32(b)+108))
				if u != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = u
					ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
					v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
					al = m.Env.PyObject_GetOptionalAttr(m, ak, v, b+108)
					a = m.M
					w = *(*int32)(unsafe.Add(a, uint32(b)+108))
					if w != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))) = w
						as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
						x = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
						at = m.Env.PyObject_GetOptionalAttr(m, as, x, b+108)
						a = m.M
						y = *(*int32)(unsafe.Add(a, uint32(b)+108))
						if y != 0 {
							j = m.G1
							*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12]))) = y
							aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
							z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
							aB = m.Env.PyObject_GetOptionalAttr(m, aA, z, b+108)
							a = m.M
							A = *(*int32)(unsafe.Add(a, uint32(b)+108))
							if A != 0 {
								c = m.G1
								B = m.G17
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = B
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = B
								k = m.G9
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = k
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = k
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = k
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = A
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = c + 905856
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = c + 905448
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = c + 906100
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = c + 905716
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = c + 905348
								d = 0
							} else {
								aC = m.Env.PyErr_Occurred(m)
								a = m.M
								if aC != 0 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
									aD = m.G1
									aE = m.G15
									aF = *(*int32)(unsafe.Add(a, uint32(aE)))
									aG = m.Env.PyErr_Format(m, aF, aD+89092, b+96)
									a = m.M
								}
								aH = m.G1
								*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[19]))) = 0
								d = -1
							}
						} else {
							au = m.Env.PyErr_Occurred(m)
							a = m.M
							if au != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
								av = m.G1
								aw = m.G15
								ax = *(*int32)(unsafe.Add(a, uint32(aw)))
								ay = m.Env.PyErr_Format(m, ax, av+89092, b+80)
								a = m.M
							}
							az = m.G1
							*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[12]))) = 0
							d = -1
						}
					} else {
						am = m.Env.PyErr_Occurred(m)
						a = m.M
						if am != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
							an = m.G1
							ao = m.G15
							ap = *(*int32)(unsafe.Add(a, uint32(ao)))
							aq = m.Env.PyErr_Format(m, ap, an+89092, b+64)
							a = m.M
						}
						ar = m.G1
						*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[10]))) = 0
						d = -1
					}
				} else {
					ae = m.Env.PyErr_Occurred(m)
					a = m.M
					if ae != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
						af = m.G1
						ag = m.G15
						ah = *(*int32)(unsafe.Add(a, uint32(ag)))
						ai = m.Env.PyErr_Format(m, ah, af+89092, b+48)
						a = m.M
					}
					aj = m.G1
					*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[8]))) = 0
					d = -1
				}
			} else {
				W = m.Env.PyErr_Occurred(m)
				a = m.M
				if W != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
					X = m.G1
					Y = m.G15
					Z = *(*int32)(unsafe.Add(a, uint32(Y)))
					aa = m.Env.PyErr_Format(m, Z, X+89092, b+32)
					a = m.M
				}
				ab = m.G1
				*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[6]))) = 0
				d = -1
			}
		} else {
			O = m.Env.PyErr_Occurred(m)
			a = m.M
			if O != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
				P = m.G1
				Q = m.G15
				R = *(*int32)(unsafe.Add(a, uint32(Q)))
				S = m.Env.PyErr_Format(m, R, P+89092, b+16)
				a = m.M
			}
			T = m.G1
			*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4]))) = 0
			d = -1
		}
	} else {
		F = m.Env.PyErr_Occurred(m)
		a = m.M
		if F != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			G = m.G1
			H = m.G15
			I = *(*int32)(unsafe.Add(a, uint32(H)))
			J = m.Env.PyErr_Format(m, I, G+89092, b)
			a = m.M
		}
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2]))) = 0
		d = -1
	}
	m.G0 = b + 112
	return d
}
func Fn523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ab, b, x, y, c, z, ac, o, p, A, q, B, C, D, ad int32
	var E, ae, F, r, s, G, af, H, I, t, d, e, ag, ah, ai, aj int32
	var J, u, K, v, L, h, ak, al, am, an, N, ao, i, O, P, j int32
	var Q, R, S, ap, T, aq, ar, f, k, as, at, au, l, U, V, n int32
	var W, X, Y, Z, aa, g int32
	var av int64
	_, _ = am, au
	w = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = 2
	if x < l2 {
		goto k
	}
	y = x
l:
	c = m.Env.PyTuple_FromArray(m, l1+8, y+-2)
	a = m.M
	if c == 0 {
		g = w
		goto a
	}
	z = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	av = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	if l3 == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto i
	}
	if o == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
m:
	C = 2
	if l2 < C {
		goto q
	}
	D = C
r:
	ad = m.G1
	E = 0
	ae = Fn524(m, l3, l1+l2<<2, b+56, 0, b+72, D, o, ad+80910, E)
	a = m.M
	if ae < E {
		goto i
	}
	if 1 < l2 {
		goto b
	}
	F = (2 - l2) & 3
	if F == 0 {
		t = l2
		goto s
	}
	r = b + 72 + l2<<2
	s = l2
	G = F
t:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if af == 0 {
		f = s
		goto c
	}
	H = s + 1
	I = G + -1
	if I != 0 {
		r = r + 4
		s = H
		G = I
		goto t
	}
	t = H
s:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = b + 72 + t<<2
	e = t
u:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag == 0 {
		f = e
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ah != 0 {
		goto v
	}
	f = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 80910
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 30434
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+123345, b+32)
	a = m.M
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aa = m.G1
	Fn388(m, aa+80774, 119, aa+2422)
	a = m.M
	g = w
a:
	m.G0 = b + 80
	return g
k:
	y = l2
	goto l
w:
	f = e + 2
	goto c
x:
	f = e + 3
	goto c
b:
	an = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < N {
		goto y
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = N + 1
y:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = m.G5
	if 1073741824 <= S {
		g = ap
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	aq = m.G5
	if T != 0 {
		g = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = m.G5
	g = ar
	goto a
h:
	if l2 < 2 {
		goto z
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto b
q:
	D = l2
	goto r
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ai == 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aj == 0 {
		goto x
	}
	J = e + 4
	if J != 2 {
		d = d + 16
		e = J
		goto u
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 80910
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, h+123345, b)
	a = m.M
	goto d
}
func Fn630(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G36
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn631(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn633(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn632(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn634(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn1505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G36
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn1514(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn1515(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn1516(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn1517(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn1566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, x, Y, g, y, o, z, p, A, q, Z, aa, r, B, s int32
	var C, h, ab, ac, ad, t, ae, af, D, u, v, E, ag, F, G, w int32
	var c, d, ah, ai, aj, ak, H, I, al, am, an, ao, e, J, K, L int32
	var N, i, O, P, j, Q, R, f, k, ap, aq, ar, l, S, T, n int32
	var U, V, W int32
	var as int64
	_, _ = ad, ar
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	as = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	if l3 == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto i
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto j
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 103567
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, h+123345, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	W = m.G1
	Fn1370(m, W+103510, 534, W+2819)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 103567
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 30434
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+123345, b+32)
	a = m.M
	goto c
o:
	f = c + 2
	goto a
p:
	f = c + 3
	goto a
b:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	e = Fn1362(m, ao, b+60, -2147483647)
	a = m.M
	if e == I {
		goto g
	}
	J = 0
	Fn1403(m, e, J, J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	N = m.G1
	Fn1370(m, N+103510, 535, N+2819)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
r:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag == 0 {
		f = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto r
	}
	w = F
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah == 0 {
		f = c
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ai != 0 {
		goto t
	}
	f = c + 1
	goto a
l:
	t = 0
	ae = m.G1
	af = Fn1495(m, l3, y, b+56, t, b+72, l2, g, ae+103567, t)
	a = m.M
	if af < t {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	Z = m.G1
	aa = Fn1495(m, l3, y, b+56, q, b+72, l2, g, Z+103567, q)
	a = m.M
	if aa < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto j
t:
	aj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aj == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ak == 0 {
		goto p
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn1822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, c, s, ah, d, t, e, u, f, v, g, w, h, x, y, l int32
	var z, ai, A, B, i, aj, n, ak, al, am, C, an, D, E, F, G int32
	var b, H, I, J, K, L, ao, o, ap, aq, N, ar, p, O, P, k int32
	var Q, R, S, T, U, V, j, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, q int32
	var r int64
	_, _ = aj, am
	ag = m.G0
	c = ag - 32
	m.G0 = c
	if l3 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto e
	}
	if s == 0 {
		goto d
	}
	ah = m.G1
	Fn1813(m, ah+40698, l3)
	a = m.M
e:
	C = m.G1
	Fn1633(m, C+40646, 52, C+1586)
	a = m.M
	q = 0
b:
	m.G0 = c + 32
	return q
a:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		q = j
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		q = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = j
	goto b
j:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	j = V
	goto a
c:
	Q = m.G1
	Fn1633(m, Q+40646, 52, Q+1586)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		j = 0
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	T = 0
	if S != 0 {
		j = T
		goto a
	}
	U = k
	V = T
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
q:
	ao = m.G2
	o = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	N = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	p = Fn1815(m, ap, ao+846, aq, b, N, N, ar)
	a = m.M
	if p == 0 {
		k = b
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		j = p
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P == 0 {
		U = b
		V = p
		goto j
	}
	j = p
	goto a
l:
	an = *(*int32)(unsafe.Add(a, uint32(l)+152))
	D = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if D != 0 {
		b = D
		goto k
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		k = E
		goto c
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	k = G
	goto c
d:
	if l2 != 5 {
		goto r
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
s:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
t:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
v:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
w:
	y = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[30])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[31])))
	if z < 1 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ai != 28 {
		goto l
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[31]))) = B
	i = *(*int32)(unsafe.Add(a, uint32(A+913364+B<<2)+960))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(i))) = r
	aj = m.Env.PyObject_Init(m, i, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	b = i
	goto k
r:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 40698
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n + 30434
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+123345, c)
	a = m.M
	goto e
}
func Fn2161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, V, b, W, p, q, u, X, Y, f, j, Z, aa, ab, k, v int32
	var e, ac, w, ad, r, ae, h, x, l, af, ag, ah, y, z, A, ai int32
	var aj, ak, B, d, al, C, am, D, an, ao, c, n, E, F, ap, aq int32
	var o, G, s, H, I, J, K, L, N, O, P, Q, R, g, S, T int32
	var U, i int32
	var ar int64
	_, _ = ab, ah
	t = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	W = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	if l3 == t {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 414
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 123923
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+123345, b)
	a = m.M
a:
	U = m.G1
	Fn2018(m, U+391, 242, U+2191)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
f:
	if e == 0 {
		i = g
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		i = g
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto c
b:
	R = m.G1
	Fn2018(m, R+391, 244, R+2191)
	a = m.M
	g = 0
	goto f
n:
	if 1073741823 < n {
		goto b
	}
	Q = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		g = N
		goto f
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	g = P
	goto f
g:
	al = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[39])))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if D == 0 {
		goto o
	}
	an = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	c = an
p:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto n
	}
	if 1073741823 < n {
		goto k
	}
	E = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	o = m.Env.PyObject_VectorcallMethod(m, aq, b+56, int32(-2147483646), int32(0))
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto h
	}
	s = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		I = s
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto h
	}
	I = H
r:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if o == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
s:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto t
	}
	ai = m.G11
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_GivenExceptionMatches(m, A, aj)
	a = m.M
	if ak == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	B = Fn2025(m, r)
	a = m.M
	if B == 0 {
		goto b
	}
	d = B
	goto g
u:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	ac = m.G5
	if e == ac {
		goto d
	}
	w = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[37])))
	r = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[38])))
	ae = *(*int32)(unsafe.Add(a, uint32(r)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ad, r, ae)
	a = m.M
	if h == 0 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		d = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
	d = h
	goto g
i:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		e = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
	e = k
	goto e
j:
	X = m.G1
	Y = Fn2128(m, l3, l1+l2<<2, b+56, b+52, l2, p, X+414)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y < 0 {
		goto u
	}
	if l2 != 0 {
		e = f
		goto e
	}
	if f != 0 {
		e = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 414
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 123923
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, j+123345, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < u {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = u + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto j
o:
	ao = m.Env.PyObject_GetAttr(m, d, C)
	a = m.M
	c = ao
	goto p
}
func Fn2274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, U, b, V, o, p, t, W, X, e, i, Y, Z, aa, j, u int32
	var d, f, ab, ac, ad, k, ae, af, ag, v, w, x, y, z, l, q int32
	var ah, ai, aj, A, B, ak, al, c, C, D, E, F, am, an, n, G int32
	var r, H, I, J, K, L, N, O, P, Q, R, g, S, T, h int32
	var ao int64
	_, _ = aa, ag
	s = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	V = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == s {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 123923
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+123345, b)
	a = m.M
a:
	Q = m.G1
	Fn2182(m, Q+103007, 120, Q+1291)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
d:
	if d == 0 {
		h = g
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		h = g
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
	goto b
e:
	R = m.G1
	Fn2182(m, R+103007, 121, R+1291)
	a = m.M
	g = 0
	goto d
n:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	y = b + 68
	z = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[42])))
	q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[43])))
	if q != ah {
		goto p
	}
	A = 24
q:
	B = *(*int32)(unsafe.Add(a, uint32(l+A)))
	if B == 0 {
		goto i
	}
	ak = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, y, -2147483646, 0)
	a = m.M
	c = ak
r:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto j
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if c == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
s:
	F = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	an = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	n = m.Env.PyObject_VectorcallMethod(m, an, b+64, int32(-2147483646), int32(0))
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto f
	}
	r = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		I = r
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto f
	}
	I = H
t:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if n == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		g = N
		goto d
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	g = P
	goto d
u:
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
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto n
	}
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+54851)
	a = m.M
	goto e
g:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		d = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	d = j
	goto c
h:
	W = m.G1
	X = Fn2258(m, l3, l1+l2<<2, b+64, b+60, l2, o, W+103078)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X < 0 {
		goto u
	}
	if l2 != 0 {
		d = e
		goto c
	}
	if e != 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 123923
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+123345, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < t {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = t + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	goto h
i:
	al = m.Env.PyObject_VectorcallDict(m, l, y, int32(-2147483646), int32(0))
	a = m.M
	c = al
	goto r
p:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(q)+85)))
	if ai&8 == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)+28))
	A = aj
	goto q
}
func Fn2275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, U, b, V, o, p, t, W, X, e, i, Y, Z, aa, j, u int32
	var d, f, ab, ac, ad, k, ae, af, ag, v, w, x, y, z, l, q int32
	var ah, ai, aj, A, B, ak, al, c, C, D, E, F, am, an, n, G int32
	var r, H, I, J, K, L, N, O, P, Q, R, g, S, T, h int32
	var ao int64
	_, _ = aa, ag
	s = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	V = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == s {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 123923
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+123345, b)
	a = m.M
a:
	Q = m.G1
	Fn2182(m, Q+100051, 153, Q+1291)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
d:
	if d == 0 {
		h = g
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		h = g
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
	goto b
e:
	R = m.G1
	Fn2182(m, R+100051, 154, R+1291)
	a = m.M
	g = 0
	goto d
n:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	y = b + 68
	z = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[42])))
	q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[43])))
	if q != ah {
		goto p
	}
	A = 24
q:
	B = *(*int32)(unsafe.Add(a, uint32(l+A)))
	if B == 0 {
		goto i
	}
	ak = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, y, -2147483646, 0)
	a = m.M
	c = ak
r:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto j
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if c == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
s:
	F = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	an = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	n = m.Env.PyObject_VectorcallMethod(m, an, b+64, int32(-2147483646), int32(0))
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto f
	}
	r = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		I = r
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto f
	}
	I = H
t:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if n == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		g = N
		goto d
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	g = P
	goto d
u:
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
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto n
	}
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+54851)
	a = m.M
	goto e
g:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		d = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	d = j
	goto c
h:
	W = m.G1
	X = Fn2258(m, l3, l1+l2<<2, b+64, b+60, l2, o, W+103078)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X < 0 {
		goto u
	}
	if l2 != 0 {
		d = e
		goto c
	}
	if e != 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 123923
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+123345, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < t {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = t + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	goto h
i:
	al = m.Env.PyObject_VectorcallDict(m, l, y, int32(-2147483646), int32(0))
	a = m.M
	c = al
	goto r
p:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(q)+85)))
	if ai&8 == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)+28))
	A = aj
	goto q
}
func Fn3214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G36
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn3215(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn3216(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn3217(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn3218(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn3656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G36
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn3661(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn3662(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn3663(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn3664(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn3688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, w, aj, t, x, ak, al, e, am, y, an, z, u, A, ao int32
	var B, ap, C, aq, k, ar, D, as, v, l, at, au, av, E, F, n int32
	var G, H, I, g, h, J, o, K, aw, L, N, f, ax, ay, O, P int32
	var Q, R, c, S, T, az, p, aA, aB, U, aC, q, V, W, i, X int32
	var Y, Z, aa, ab, ac, d, r, ad, ae, s, af, ag, j int32
	var aD, ah int64
	_, _ = av, ax
	ai = m.G0
	b = ai - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	w = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	aD = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	if l3 == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t <= -1 {
		goto a
	}
	if t == 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	x = 0
	ak = m.G1
	al = Fn3632(m, l3, l1+l2<<2, b+24, b+40, x, t, ak+17048)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if al < x {
		goto m
	}
	if e != 0 {
		u = e
		goto n
	}
	am = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < y {
		goto o
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = y + 1
o:
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	u = z
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A != 0 {
		g = A
		h = u
		goto i
	}
	ao = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < B {
		goto p
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = B + 1
p:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	g = C
	h = u
i:
	J = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[49])))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[50])))
	if K < 1 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aw != 20 {
		goto j
	}
	L = m.G1
	N = K + -1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[50]))) = N
	f = *(*int32)(unsafe.Add(a, uint32(L+926020+N<<2)+2348))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	ax = m.Env.PyObject_Init(m, f, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = T + 1
s:
	az = m.G2
	p = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51])))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	U = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
	q = Fn3643(m, aA, az+2108, aB, c, U, U, aC)
	a = m.M
	if q == 0 {
		i = c
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		d = q
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W == 0 {
		ab = q
		ac = c
		goto k
	}
	d = q
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if r == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s == 0 {
		j = d
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		j = d
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = d
c:
	m.G0 = b + 48
	return j
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if n == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	I = m.G1
	Fn3437(m, I+16965, 586, I+1025)
	a = m.M
	j = 0
	goto c
m:
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 17048
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, l+123345, b)
	a = m.M
	goto a
g:
	if l2 != 0 {
		goto h
	}
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(aq)))
	if k < 1073741824 {
		goto t
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
l:
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	g = v
	h = v
	goto i
t:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(D))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	if k == 1073741823 {
		goto l
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = k + 2
	goto l
k:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = ab
	goto b
d:
	X = m.G1
	Fn3437(m, X+16965, 586, X+1025)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		d = 0
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	aa = 0
	if Z != 0 {
		d = aa
		goto b
	}
	ab = aa
	ac = i
	goto k
j:
	ay = *(*int32)(unsafe.Add(a, uint32(o)+152))
	O = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if O != 0 {
		c = O
		goto q
	}
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		i = P
		goto d
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	i = R
	goto d
}
func Fn3703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G36
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn3704(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn3706(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn3705(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn3707(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn5672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G36
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn5676(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn5677(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn5678(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn5679(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn5673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G36
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn5681(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn5683(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn5682(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn5684(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn6508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G36
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn6509(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn6510(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn6511(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn6512(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn6516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, f, ag, i, ah, u, ai, aj, ak, al, v, o, am, w, an, ao int32
	var ap, aq, x, ar, y, p, as, z, at, au, b, A, B, C, av, aw int32
	var j, D, q, E, F, G, H, I, g, ax, ay, az, aA, J, K, aB int32
	var L, r, aC, N, aD, aE, e, h, aF, O, aG, P, aH, aI, c, k int32
	var Q, R, S, aJ, aK, l, T, s, U, V, W, X, Y, Z, aa, ab int32
	var ac, d, t, aL, ad, n, ae int32
	af = m.G0
	f = af - 16
	m.G0 = f
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ag != 0 {
		ae = 0
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = m.G5
	if l2 == ah {
		goto j
	}
	u = 226
	if l2 == 0 {
		d = u
		goto a
	}
	ai = m.G1
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.Env.PyErr_SetString(m, ak, ai+78268)
	a = m.M
	d = u
a:
	t = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aL == t {
		n = t
		goto b
	}
	ad = m.G1
	Fn6495(m)
	a = m.M
	Fn6319(m, ad+42940, d, ad+2770)
	a = m.M
	n = t
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6332(m, l0)
	a = m.M
	ae = n
i:
	m.G0 = f + 16
	return ae
j:
	al = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[55])))
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	w = *(*int32)(unsafe.Add(a, uint32(am)+76))
	if w == 0 {
		goto k
	}
	an = m.G5
	ao = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, o, v, an)
	a = m.M
	x = ao
l:
	if 0 <= x {
		goto m
	}
	d = 237
	goto a
k:
	ap = m.G5
	aq = m.Env.PyObject_SetAttr(m, o, v, ap)
	a = m.M
	x = aq
	goto l
m:
	ar = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[56])))
	p = *(*int32)(unsafe.Add(a, uint32(i)+12))
	as = *(*int32)(unsafe.Add(a, uint32(p)+4))
	z = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if z == 0 {
		goto n
	}
	at = m.T0[z].(func(*base.Module, int32, int32) int32)(m, p, y)
	a = m.M
	b = at
o:
	A = 238
	if b == 0 {
		d = A
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
p:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	j = m.Env.PyObject_VectorcallMethod(m, aw, f+8, int32(-2147483647), C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto c
	}
	q = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		F = q
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto c
	}
	F = E
q:
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	if j == 0 {
		d = A
		goto a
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
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = m.G31
	if g == ax {
		goto g
	}
	ay = m.G30
	if g == ay {
		goto g
	}
	az = m.G5
	if g != az {
		goto r
	}
g:
	aA = m.G31
	K = base.B2i32(g == aA)
s:
	if K == 0 {
		goto d
	}
	aB = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[58])))
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if N == 0 {
		goto t
	}
	aD = m.T0[N].(func(*base.Module, int32, int32) int32)(m, r, L)
	a = m.M
	e = aD
u:
	h = 240
	if e == 0 {
		d = h
		goto a
	}
	aF = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[59])))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if P == 0 {
		goto v
	}
	aH = m.T0[P].(func(*base.Module, int32, int32) int32)(m, e, O)
	a = m.M
	c = aH
w:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto x
	}
	if 1073741823 < k {
		goto h
	}
	Q = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
y:
	S = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aK, f+8, int32(-2147483646), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto e
	}
	s = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		V = s
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto e
	}
	V = U
z:
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if l == 0 {
		d = h
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		n = Z
		goto b
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	n = ab
	goto b
n:
	au = m.Env.PyObject_GetAttr(m, p, y)
	a = m.M
	b = au
	goto o
r:
	J = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= J {
		K = J
		goto s
	}
	d = 239
	goto a
x:
	if 1073741823 < k {
		d = h
		goto a
	}
	ac = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		d = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = h
	goto a
t:
	aE = m.Env.PyObject_GetAttr(m, r, L)
	a = m.M
	e = aE
	goto u
v:
	aI = m.Env.PyObject_GetAttr(m, e, O)
	a = m.M
	c = aI
	goto w
}
func Fn7531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, ae, b, l, af, ag, v, ah, ai, aj, ak, w, n, al, x, am int32
	var an, c, o, y, z, ao, ap, g, A, p, B, C, D, E, F, G int32
	var aq, j, H, I, J, q, K, ar, r, as, h, L, N, at, au, av int32
	var O, d, aw, ax, s, t, P, Q, R, S, f, i, T, U, ay, V int32
	var W, X, Y, Z, k, aa, ab, e, az, ac, aA, ad int32
	u = 0
	ae = m.G0
	b = ae - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch af {
	case 0:
		goto m
	case 1:
		goto n
	default:
		ad = u
	}
o:
	m.G0 = b + 16
	return ad
g:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = aA
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7386(m, l0)
	a = m.M
	goto g
a:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if az == 0 {
		goto b
	}
	ac = m.G1
	Fn7503(m)
	a = m.M
	Fn7375(m, ac+19277, e, ac+2679)
	a = m.M
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	K = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[64])))
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[65])))
	as = *(*int32)(unsafe.Add(a, uint32(r)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ar, r, as)
	a = m.M
	if h == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		d = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	d = h
h:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = m.G43
	if aw == ax {
		goto q
	}
	f = 0
	i = d
	T = b + 8
	U = -2147483647
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	ay = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	V = Fn7372(m, i, T, U)
	a = m.M
	if f == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if V != 0 {
		goto s
	}
	e = 212
	goto a
n:
	if l2 != 0 {
		goto t
	}
	e = 211
	goto a
m:
	ag = m.G5
	if l2 == ag {
		goto u
	}
	v = 209
	if l2 == 0 {
		e = v
		goto a
	}
	ah = m.G1
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+78268)
	a = m.M
	e = v
	goto a
u:
	ak = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[62])))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	al = *(*int32)(unsafe.Add(a, uint32(n)+4))
	x = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if x == 0 {
		goto v
	}
	am = m.T0[x].(func(*base.Module, int32, int32) int32)(m, n, w)
	a = m.M
	c = am
w:
	o = 211
	if c == 0 {
		e = o
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
x:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ap, b+4, int32(-2147483647), z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto e
	}
	p = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		C = p
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto e
	}
	C = B
y:
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if g == 0 {
		e = o
		goto a
	}
	E = Fn7502(m, l0, g, b+12)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if E == 1 {
		goto z
	}
	if E != 0 {
		e = o
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	q = aq
	goto c
v:
	an = m.Env.PyObject_GetAttr(m, n, w)
	a = m.M
	c = an
	goto w
z:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
t:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < J {
		q = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = J + 1
	q = l2
	goto c
p:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto k
	}
	at = m.G11
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, N, au)
	a = m.M
	if av != 0 {
		goto A
	}
	e = 212
	goto a
k:
	O = Fn7378(m, r)
	a = m.M
	if O != 0 {
		d = O
		goto h
	}
	e = 212
	goto a
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
q:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
B:
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
C:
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
	f = t
	i = s
	T = b + 4
	U = 2
	goto r
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	if k == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn7894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, ae, b, t, af, ag, u, ah, ai, aj, ak, v, j, al, w, am int32
	var an, c, k, x, y, ao, ap, f, z, l, A, B, C, D, E, F int32
	var n, G, H, h, I, J, aq, K, o, ar, L, as, at, d, p, N int32
	var O, au, av, g, P, q, Q, R, S, T, U, V, r, W, X, Y int32
	var Z, aw, i, aa, ab, e, ax, ac, ay, ad int32
	s = 0
	ae = m.G0
	b = ae - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch af {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
		ad = s
	}
p:
	m.G0 = b + 16
	return ad
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = ay
	goto p
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7752(m, l0)
	a = m.M
	goto d
a:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ax == 0 {
		goto b
	}
	ac = m.G1
	Fn7886(m)
	a = m.M
	Fn7739(m, ac+73128, e, ac+2712)
	a = m.M
	goto b
q:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto d
c:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		goto b
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = Z + 1
	goto b
i:
	aq = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[68])))
	o = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if L == 0 {
		goto r
	}
	as = m.T0[L].(func(*base.Module, int32, int32) int32)(m, o, K)
	a = m.M
	d = as
s:
	p = 57
	if d == 0 {
		e = p
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
t:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	g = m.Env.PyObject_VectorcallMethod(m, av, b+4, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto f
	}
	q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		R = q
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto f
	}
	R = Q
u:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if g == 0 {
		e = p
		goto a
	}
	T = Fn7885(m, l0, g, b+12)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if T == 1 {
		goto q
	}
	if T != 0 {
		e = p
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
o:
	if l2 != 0 {
		goto c
	}
	e = 57
	goto a
n:
	if l2 != 0 {
		goto i
	}
	e = 56
	goto a
m:
	ag = m.G5
	if l2 == ag {
		goto v
	}
	u = 55
	if l2 == 0 {
		e = u
		goto a
	}
	ah = m.G1
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+78268)
	a = m.M
	e = u
	goto a
v:
	ak = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[66])))
	j = *(*int32)(unsafe.Add(a, uint32(t)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+4))
	w = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if w == 0 {
		goto w
	}
	am = m.T0[w].(func(*base.Module, int32, int32) int32)(m, j, v)
	a = m.M
	c = am
x:
	k = 56
	if c == 0 {
		e = k
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
y:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	f = m.Env.PyObject_VectorcallMethod(m, ap, b+4, int32(-2147483647), y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto g
	}
	l = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		B = l
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto g
	}
	B = A
z:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if f == 0 {
		e = k
		goto a
	}
	D = Fn7885(m, l0, f, b+12)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto k
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if D == 1 {
		goto A
	}
	if D != 0 {
		e = k
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto l
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto i
w:
	an = m.Env.PyObject_GetAttr(m, j, v)
	a = m.M
	c = an
	goto x
A:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto d
r:
	at = m.Env.PyObject_GetAttr(m, o, K)
	a = m.M
	d = at
	goto s
}
func Fn7911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, ae, b, t, af, ag, u, ah, ai, aj, ak, v, j, al, w, am int32
	var an, c, k, x, y, ao, ap, f, z, l, A, B, C, D, E, F int32
	var n, G, H, h, I, J, aq, K, o, ar, L, as, at, d, p, N int32
	var O, au, av, g, P, q, Q, R, S, T, U, V, r, W, X, Y int32
	var Z, aw, i, aa, ab, e, ax, ac, ay, ad int32
	s = 0
	ae = m.G0
	b = ae - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch af {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
		ad = s
	}
p:
	m.G0 = b + 16
	return ad
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = ay
	goto p
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7752(m, l0)
	a = m.M
	goto d
a:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ax == 0 {
		goto b
	}
	ac = m.G1
	Fn7886(m)
	a = m.M
	Fn7739(m, ac+73128, e, ac+2712)
	a = m.M
	goto b
q:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto d
c:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		goto b
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = Z + 1
	goto b
i:
	aq = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[68])))
	o = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if L == 0 {
		goto r
	}
	as = m.T0[L].(func(*base.Module, int32, int32) int32)(m, o, K)
	a = m.M
	d = as
s:
	p = 103
	if d == 0 {
		e = p
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
t:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	g = m.Env.PyObject_VectorcallMethod(m, av, b+4, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto f
	}
	q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		R = q
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto f
	}
	R = Q
u:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if g == 0 {
		e = p
		goto a
	}
	T = Fn7885(m, l0, g, b+12)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if T == 1 {
		goto q
	}
	if T != 0 {
		e = p
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
o:
	if l2 != 0 {
		goto c
	}
	e = 103
	goto a
n:
	if l2 != 0 {
		goto i
	}
	e = 102
	goto a
m:
	ag = m.G5
	if l2 == ag {
		goto v
	}
	u = 101
	if l2 == 0 {
		e = u
		goto a
	}
	ah = m.G1
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+78268)
	a = m.M
	e = u
	goto a
v:
	ak = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[66])))
	j = *(*int32)(unsafe.Add(a, uint32(t)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+4))
	w = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if w == 0 {
		goto w
	}
	am = m.T0[w].(func(*base.Module, int32, int32) int32)(m, j, v)
	a = m.M
	c = am
x:
	k = 102
	if c == 0 {
		e = k
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
y:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	f = m.Env.PyObject_VectorcallMethod(m, ap, b+4, int32(-2147483647), y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto g
	}
	l = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		B = l
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto g
	}
	B = A
z:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if f == 0 {
		e = k
		goto a
	}
	D = Fn7885(m, l0, f, b+12)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto k
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if D == 1 {
		goto A
	}
	if D != 0 {
		e = k
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto l
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto i
w:
	an = m.Env.PyObject_GetAttr(m, j, v)
	a = m.M
	c = an
	goto x
A:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto d
r:
	at = m.Env.PyObject_GetAttr(m, o, K)
	a = m.M
	d = at
	goto s
}
func Fn8761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G36
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn8767(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn8768(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn8769(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn8770(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn8784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, d, b, az, aA, z, aB, aC, aD, f, K, aE, aF, aG, o, aH int32
	var aI, L, N, A, p, O, aJ, P, q, B, Q, R, aK, g, C, e int32
	var aL, S, aM, D, T, E, U, V, F, G, W, h, H, X, Y, aN int32
	var aO, aP, Z, aa, i, ab, r, ac, ad, ae, c, af, aQ, aR, aS, ag int32
	var aT, ah, aU, ai, aj, aV, aW, aX, aY, j, ak, al, s, am, an, ao int32
	var t, ap, aq, k, ar, as, at, au, av, l, n, u, aw, v, w, x int32
	var I, aZ, ax, y, J int32
	_, _, _ = aG, aS, aX
	ay = m.G0
	d = ay - 48
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch az {
	case 0:
		goto q
	case 1:
		goto r
	default:
		J = 0
	}
i:
	m.G0 = d + 48
	return J
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8639(m, l0)
	a = m.M
	J = y
	goto i
c:
	Fn8602(m, w)
	a = m.M
	Fn8602(m, v)
	a = m.M
	Fn8602(m, x)
	a = m.M
	I = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aZ == I {
		y = I
		goto b
	}
	ax = m.G1
	Fn8789(m)
	a = m.M
	Fn8628(m, ax+33520, 213, ax+775)
	a = m.M
	y = I
	goto b
d:
	aw = 0
	v = u
	w = aw
	x = aw
	goto c
a:
	v = l
	w = n
	x = 0
	goto c
e:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		y = at
		goto b
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	y = av
	goto b
s:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = h
	goto e
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	if r == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if c != 0 {
		goto t
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = af + 55918
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, af+76954, d+16)
	a = m.M
	l = 0
	n = i
	goto a
l:
	X = m.T0[H].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if X != 0 {
		Z = W
		aa = X
		i = h
		ab = H
		goto k
	}
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		k = h
		goto e
	}
	aN = m.G22
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = Fn8650(m, Y, aO)
	a = m.M
	if aP != 0 {
		goto s
	}
	l = 0
	n = h
	goto a
g:
	aL = m.G20
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C != aL {
		goto u
	}
	if S <= g {
		k = e
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aM+g<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if T < 1073741824 {
		V = T
		F = D
		goto m
	}
	G = D
n:
	Z = g + 1
	aa = G
	i = e
	ab = 0
	goto k
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	if l2 == B {
		l = B
		n = q
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if R != 0 {
		W = Q
		h = q
		H = R
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = Q
	C = aK
	e = q
	goto g
q:
	aA = m.G5
	if l2 == aA {
		goto v
	}
	z = 0
	if l2 == z {
		u = z
		goto d
	}
	aB = m.G1
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+34336)
	a = m.M
	u = z
	goto d
v:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = K + 116176
		aE = m.G27
		aF = *(*int32)(unsafe.Add(a, uint32(aE)))
		aG = m.Env.PyErr_Format(m, aF, K+11168, d)
		a = m.M
		u = 0
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = m.G20
	if o == aH {
		goto w
	}
	aI = m.G21
	if o != aI {
		goto x
	}
w:
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		g = L
		C = o
		e = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	g = L
	C = o
	e = f
	goto g
x:
	A = 0
	p = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if p == A {
		u = A
		goto d
	}
	O = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aJ)+112))
	if P == O {
		v = A
		w = p
		x = O
		goto c
	}
	W = -1
	h = p
	H = P
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
	G = F
	goto n
u:
	if S <= g {
		k = e
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		G = E
		goto n
	}
	V = U
	F = E
	goto m
t:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		ah = ae
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = aT
y:
	aU = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if ai == 0 {
		aj = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = aj + 20078
		aV = m.G15
		aW = *(*int32)(unsafe.Add(a, uint32(aV)))
		aX = m.Env.PyErr_Format(m, aW, aj+76954, d+32)
		a = m.M
		l = c
		n = i
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = Fn8778(m, ai, aY, c)
	a = m.M
	if j == 0 {
		l = c
		n = i
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	s = 0
	am = Fn8773(m, j, s, s)
	a = m.M
	if am == s {
		v = s
		w = i
		x = j
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	J = am
	goto i
}
func Fn8815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G36
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn8822(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn8824(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn8823(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn8825(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn9253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G36
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn9254(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn9255(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn9256(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn9257(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn9261(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G36
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn9263(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn9265(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn9264(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn9266(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn9289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, z, Y, g, A, o, B, p, C, q, Z, aa, r, D, s int32
	var E, h, ab, ac, ad, t, ae, af, F, u, v, G, ag, H, I, w int32
	var c, d, ah, ai, aj, ak, J, x, al, am, an, ao, e, y, K, L int32
	var N, i, O, P, j, Q, R, f, k, ap, aq, ar, l, S, T, n int32
	var U, V, W int32
	var as int64
	_, _ = ad, ar
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	as = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	if l3 == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto i
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto j
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 83454
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, h+123345, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	W = m.G1
	Fn8947(m, W+83316, 232, W+967)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 83454
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 30434
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+123345, b+32)
	a = m.M
	goto c
o:
	f = c + 2
	goto a
p:
	f = c + 3
	goto a
b:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	an = m.G6
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	e = Fn8957(m, ao, b+60, -2147483647, x)
	a = m.M
	if e == x {
		goto g
	}
	y = 0
	Fn8996(m, e, y, y, y)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	N = m.G1
	Fn8947(m, N+83316, 233, N+967)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
k:
	F = (2 - l2) & 3
	if F == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	G = F
r:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag == 0 {
		f = u
		goto a
	}
	H = u + 1
	I = G + -1
	if I != 0 {
		u = H
		v = v + 4
		G = I
		goto r
	}
	w = H
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah == 0 {
		f = c
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ai != 0 {
		goto t
	}
	f = c + 1
	goto a
l:
	t = 0
	ae = m.G1
	af = Fn9245(m, l3, A, b+56, t, b+72, l2, g, ae+83454, t)
	a = m.M
	if af < t {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	Z = m.G1
	aa = Fn9245(m, l3, A, b+56, q, b+72, l2, g, Z+83454, q)
	a = m.M
	if aa < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto j
t:
	aj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aj == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ak == 0 {
		goto p
	}
	J = c + 4
	if J != 2 {
		c = J
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn9293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, z, Y, g, A, o, B, p, C, q, Z, aa, r, D, s int32
	var E, h, ab, ac, ad, t, ae, af, F, u, v, G, ag, H, I, w int32
	var c, d, ah, ai, aj, ak, J, x, al, am, an, ao, e, y, K, L int32
	var N, i, O, P, j, Q, R, f, k, ap, aq, ar, l, S, T, n int32
	var U, V, W int32
	var as int64
	_, _ = ad, ar
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	as = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	if l3 == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto i
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto j
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 87683
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, h+123345, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	W = m.G1
	Fn8947(m, W+87596, 258, W+967)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 87683
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 30434
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+123345, b+32)
	a = m.M
	goto c
o:
	f = c + 2
	goto a
p:
	f = c + 3
	goto a
b:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	an = m.G6
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	e = Fn8957(m, ao, b+60, -2147483647, x)
	a = m.M
	if e == x {
		goto g
	}
	y = 0
	Fn8996(m, e, y, y, y)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	N = m.G1
	Fn8947(m, N+87596, 259, N+967)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
k:
	F = (2 - l2) & 3
	if F == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	G = F
r:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag == 0 {
		f = u
		goto a
	}
	H = u + 1
	I = G + -1
	if I != 0 {
		u = H
		v = v + 4
		G = I
		goto r
	}
	w = H
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah == 0 {
		f = c
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ai != 0 {
		goto t
	}
	f = c + 1
	goto a
l:
	t = 0
	ae = m.G1
	af = Fn9245(m, l3, A, b+56, t, b+72, l2, g, ae+87683, t)
	a = m.M
	if af < t {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	Z = m.G1
	aa = Fn9245(m, l3, A, b+56, q, b+72, l2, g, Z+87683, q)
	a = m.M
	if aa < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto j
t:
	aj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aj == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ak == 0 {
		goto p
	}
	J = c + 4
	if J != 2 {
		c = J
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn9686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G36
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn9698(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn9699(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn9700(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn9701(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn10263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G36
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn10264(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn10265(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn10266(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn10267(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn10271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G36
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn10272(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn10274(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn10273(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn10275(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn10582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, F, b, G, l, n, p, q, H, I, e, h, J, K, L, i int32
	var r, d, N, s, O, t, P, j, Q, R, S, u, v, T, c, U int32
	var V, W, X, w, x, y, z, Y, Z, f, A, B, g, C, D, E int32
	var k int32
	var aa int64
	_, _ = L, S
	o = 0
	F = m.G0
	b = F - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	G = m.G1
	aa = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	if l3 == o {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 76
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 123923
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, j+123345, b)
	a = m.M
a:
	E = m.G1
	Fn10459(m, E+55, 110, E+1804)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
f:
	if c == 0 {
		goto g
	}
	U = m.G31
	if c == U {
		goto h
	}
	V = m.G30
	if c == V {
		goto h
	}
	W = m.G5
	if c != W {
		goto m
	}
h:
	X = m.G31
	x = base.B2i32(c == X)
n:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	Y = m.G31
	Z = m.G30
	if x != 0 {
		goto o
	}
	f = Y
p:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		g = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	g = f
j:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		k = g
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = g
	goto c
q:
	T = m.Env.PyObject_GetAttr(m, d, s)
	a = m.M
	c = T
	goto f
r:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	N = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[76])))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if t == 0 {
		goto q
	}
	P = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	c = P
	goto f
d:
	if l2 != 1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	d = i
	goto b
e:
	q = 76
	H = m.G1
	I = Fn10565(m, l3, l1+l2<<2, b+64, b+q, l2, l, H+q)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I < 0 {
		goto r
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 76
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 123923
	J = m.G10
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, h+123345, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto e
g:
	Fn10436(m, c)
	a = m.M
	B = m.G1
	Fn10459(m, B+55, 112, B+1804)
	a = m.M
	g = 0
	goto j
m:
	w = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if w < 0 {
		goto g
	}
	x = w
	goto n
o:
	f = Z
	goto p
}
func Fn11228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G36
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn11230(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn11232(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn11231(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn11233(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn11229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G36
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn11234(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn11235(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn11236(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn11237(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn11891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, z, Y, g, A, o, B, p, C, q, Z, aa, r, D, s int32
	var E, h, ab, ac, ad, t, ae, af, F, u, v, G, ag, H, I, w int32
	var c, d, ah, ai, aj, ak, J, x, al, am, an, ao, e, y, K, L int32
	var N, i, O, P, j, Q, R, f, k, ap, aq, ar, l, S, T, n int32
	var U, V, W int32
	var as int64
	_, _ = ad, ar
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	as = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	if l3 == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto i
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto j
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 11472
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, h+123345, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	W = m.G1
	Fn11698(m, W+11410, 152, W+1714)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 11472
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 30434
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+123345, b+32)
	a = m.M
	goto c
o:
	f = c + 2
	goto a
p:
	f = c + 3
	goto a
b:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	an = m.G6
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	e = Fn11686(m, ao, b+60, -2147483647, x)
	a = m.M
	if e == x {
		goto g
	}
	y = 0
	Fn11732(m, e, y, y, y)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	N = m.G1
	Fn11698(m, N+11410, 153, N+1714)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
k:
	F = (2 - l2) & 3
	if F == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	G = F
r:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag == 0 {
		f = u
		goto a
	}
	H = u + 1
	I = G + -1
	if I != 0 {
		u = H
		v = v + 4
		G = I
		goto r
	}
	w = H
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah == 0 {
		f = c
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ai != 0 {
		goto t
	}
	f = c + 1
	goto a
l:
	t = 0
	ae = m.G1
	af = Fn11866(m, l3, A, b+56, t, b+72, l2, g, ae+11472, t)
	a = m.M
	if af < t {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	Z = m.G1
	aa = Fn11866(m, l3, A, b+56, q, b+72, l2, g, Z+11472, q)
	a = m.M
	if aa < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto j
t:
	aj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aj == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ak == 0 {
		goto p
	}
	J = c + 4
	if J != 2 {
		c = J
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn11892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, z, Y, g, A, o, B, p, C, q, Z, aa, r, D, s int32
	var E, h, ab, ac, ad, t, ae, af, F, u, v, G, ag, H, I, w int32
	var c, d, ah, ai, aj, ak, J, x, al, am, an, ao, e, y, K, L int32
	var N, i, O, P, j, Q, R, f, k, ap, aq, ar, l, S, T, n int32
	var U, V, W int32
	var as int64
	_, _ = ad, ar
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	as = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	if l3 == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto i
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto j
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 49377
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, h+123345, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	W = m.G1
	Fn11698(m, W+49312, 155, W+1714)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 49377
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 30434
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+123345, b+32)
	a = m.M
	goto c
o:
	f = c + 2
	goto a
p:
	f = c + 3
	goto a
b:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	an = m.G6
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	e = Fn11686(m, ao, b+60, -2147483647, x)
	a = m.M
	if e == x {
		goto g
	}
	y = 0
	Fn11732(m, e, y, y, y)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	N = m.G1
	Fn11698(m, N+49312, 156, N+1714)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
k:
	F = (2 - l2) & 3
	if F == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	G = F
r:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag == 0 {
		f = u
		goto a
	}
	H = u + 1
	I = G + -1
	if I != 0 {
		u = H
		v = v + 4
		G = I
		goto r
	}
	w = H
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah == 0 {
		f = c
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ai != 0 {
		goto t
	}
	f = c + 1
	goto a
l:
	t = 0
	ae = m.G1
	af = Fn11866(m, l3, A, b+56, t, b+72, l2, g, ae+49377, t)
	a = m.M
	if af < t {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	Z = m.G1
	aa = Fn11866(m, l3, A, b+56, q, b+72, l2, g, Z+49377, q)
	a = m.M
	if aa < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto j
t:
	aj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aj == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ak == 0 {
		goto p
	}
	J = c + 4
	if J != 2 {
		c = J
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn11911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G36
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn11915(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn11917(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn11916(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn11918(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn11961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, Z, b, aa, x, y, B, z, ab, ac, g, r, ad, ae, af, s int32
	var C, k, D, t, E, ag, F, G, l, ah, u, ai, aj, ak, H, I int32
	var al, J, K, L, N, O, P, c, Q, v, d, am, an, ao, ap, n int32
	var R, aq, ar, as, at, e, o, p, S, T, i, j, U, f, h, V int32
	var W, w, X, Y, q int32
	var au int64
	_, _, _ = af, ah, ak
	A = 0
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	aa = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == A {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 291
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 123923
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, u+123345, b)
	a = m.M
a:
	P = m.G1
	Fn11698(m, P+277, 1042, P+1714)
	a = m.M
	q = 0
d:
	m.G0 = b + 80
	return q
c:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = f
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		q = f
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	if Y != 0 {
		q = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = f
	goto d
b:
	U = m.G1
	Fn11698(m, U+277, j, U+1714)
	a = m.M
	f = 0
	h = i
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
o:
	v = 1062
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		i = c
		j = v
		goto b
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[86])))
	ao = m.G31
	ap = m.Env.PyDict_SetItem(m, d, an, ao)
	a = m.M
	if ap < 0 {
		goto k
	}
	n = m.G1
	R = 0
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88])))
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[89])))
	at = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[90])))
	e = Fn11687(m, n+858976, R, aq, c, ar, as, at)
	a = m.M
	if e == R {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		f = e
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		f = e
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		f = e
		h = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	h = c
	goto c
l:
	al = *(*int32)(unsafe.Add(a, uint32(t)+152))
	J = m.T0[al].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if J != 0 {
		c = J
		goto j
	}
	K = 1042
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		i = L
		j = K
		goto b
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	i = O
	j = K
	goto b
p:
	if g == 0 {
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
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	D = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[84])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[85])))
	if E < 1 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ag != 12 {
		goto l
	}
	F = m.G1
	G = E + -1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[85]))) = G
	l = *(*int32)(unsafe.Add(a, uint32(F+985988+G<<2)+2600))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	ah = m.Env.PyObject_Init(m, l, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	c = l
	goto j
g:
	if l2 != 1 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	k = s
	goto f
h:
	z = 0
	ab = m.G1
	ac = Fn11866(m, l3, l1+l2<<2, b+64, z, b+76, l2, x, ab+291, z)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac < z {
		goto p
	}
	if l2 != 0 {
		k = g
		goto f
	}
	if g != 0 {
		k = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 291
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 123923
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, r+123345, b+32)
	a = m.M
	goto a
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < B {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = B + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto h
k:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		i = c
		j = v
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		i = c
		j = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = c
	j = v
	goto b
}
func Fn12203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G36
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn12204(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn12205(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn12206(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn12207(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn12610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G36
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn12611(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn12613(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn12612(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn12614(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn12632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G35
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G35
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G36
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G36
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G36
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G35
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G41
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G41
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G41
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G41
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 15659
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+123706, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G41
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G41
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G41
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G41
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 15659
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+123706, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G35
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G36
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn12882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G35
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G35
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G36
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G36
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G36
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G35
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G41
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G41
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G41
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G41
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+123706, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G41
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G41
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G41
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G41
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+123706, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G35
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G36
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn13030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G35
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G35
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G36
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G36
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G36
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G35
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G41
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G41
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G41
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G41
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+123706, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G41
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G41
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G41
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G41
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+123706, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G35
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G36
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn13044(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G36
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn13054(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn13055(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn13056(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn13057(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn13145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, V, b, W, o, p, u, q, X, Y, e, g, Z, aa, ab, h int32
	var v, d, ac, w, ad, x, ae, af, i, ag, ah, ai, y, z, aj, ak int32
	var A, f, al, am, an, B, C, D, j, r, ao, ap, aq, E, F, ar int32
	var as, c, G, H, I, J, K, at, au, L, N, s, O, P, Q, k int32
	var R, l, S, T, U, n int32
	var av int64
	_, _ = ab, ai
	t = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	W = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == t {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 74106
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 123923
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, i+123345, b)
	a = m.M
a:
	U = m.G1
	Fn13086(m, U+73789, 59, U+1379)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
h:
	if 0 <= A {
		goto m
	}
	k = 60
d:
	R = m.G1
	Fn13086(m, R+73789, k, R+1379)
	a = m.M
	l = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		n = l
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = l
	goto c
o:
	aj = m.G5
	ak = m.Env.PyObject_SetAttr(m, d, w, aj)
	a = m.M
	A = ak
	goto h
p:
	if e == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	ac = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[92])))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ad)+76))
	if x == 0 {
		goto o
	}
	ae = m.G5
	af = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, d, w, ae)
	a = m.M
	A = af
	goto h
f:
	if l2 != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	d = h
	goto b
g:
	q = 0
	X = m.G1
	Y = Fn13133(m, l3, l1+l2<<2, b+64, q, b+60, l2, o, X+74106, q)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y < q {
		goto p
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 74106
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 123923
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, g+123345, b+32)
	a = m.M
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < u {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = u + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	goto g
m:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		al = m.G1
		am = m.G6
		an = *(*int32)(unsafe.Add(a, uint32(am)))
		m.Env.PyErr_SetString(m, an, al+54851)
		a = m.M
		k = 61
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	C = b + 68
	D = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[93])))
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[94])))
	if r != ao {
		goto s
	}
	E = 24
t:
	F = *(*int32)(unsafe.Add(a, uint32(j+E)))
	if F == 0 {
		goto i
	}
	ar = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, C, -2147483646, 0)
	a = m.M
	c = ar
u:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	I = 61
	if c == 0 {
		k = I
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
v:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	L = m.Env.PyObject_VectorcallMethod(m, au, b+64, int32(-2147483647), K)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto e
	}
	s = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		P = s
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto e
	}
	P = O
w:
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if L != 0 {
		l = L
		goto n
	}
	k = I
	goto d
i:
	as = m.Env.PyObject_VectorcallDict(m, j, C, int32(-2147483646), int32(0))
	a = m.M
	c = as
	goto u
s:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r)+85)))
	if ap&8 == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)+28))
	E = aq
	goto t
}
func Fn13160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G36
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn13163(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn13164(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn13165(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn13166(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn13161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G35
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G35
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G36
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G36
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G36
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G35
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G41
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G41
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G41
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G41
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+123706, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G41
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G41
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G41
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G41
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+123706, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G35
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G36
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn13350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G36
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn13353(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn13354(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn13355(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn13356(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn13358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G36
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn13360(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn13362(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn13361(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn13363(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn13377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G35
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G35
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G36
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G36
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G36
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G35
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G41
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G41
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G41
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G41
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+123706, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G41
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G41
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G41
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G41
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+123706, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G35
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G36
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn13387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, c, af, p, i, t, u, ag, ah, ai, b, v, w, o, x, y int32
	var j, z, A, aj, ak, d, B, C, q, r, al, am, an, ao, D, E int32
	var F, G, k, H, I, ap, aq, l, J, K, L, N, ar, as, n, at int32
	var au, av, aw, O, P, Q, ax, R, ay, S, az, T, aA, aB, U, aC int32
	var e, f, V, W, X, Y, h, s, aD, Z, aE, aa, aF, ab, aG, ac int32
	var aH, aI, g, ad int32
	_ = ai
	ae = m.G0
	c = ae - 16
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if af != 0 {
		ad = 0
		goto n
	}
	p = 291
	if l2 == 0 {
		h = p
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if t != 0 {
		goto o
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 116176
	ag = m.G27
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, u+11168, c)
	a = m.M
	h = p
b:
	s = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aD == s {
		g = s
		goto a
	}
	Z = m.G1
	Fn13359(m)
	a = m.M
	Fn13203(m, Z+33520, h, Z+2568)
	a = m.M
	g = s
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn13214(m, l0)
	a = m.M
	ad = g
n:
	m.G0 = c + 16
	return ad
p:
	aE = m.G30
	aa = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aa {
		goto q
	}
	aF = m.G30
	*(*int32)(unsafe.Add(a, uint32(aF))) = aa + 1
q:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = m.G30
	if 1073741823 < ab {
		g = aG
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	aH = m.G30
	if ac != 0 {
		g = aH
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aI = m.G30
	g = aI
	goto a
o:
	b = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if b == 0 {
		h = p
		goto b
	}
	v = m.Env.PyIter_Next(m, b)
	a = m.M
	if v == 0 {
		goto r
	}
	w = v
s:
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	if o == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	if y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
t:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	d = m.Env.PyObject_VectorcallMethod(m, ak, c+8, int32(-2147483647), A)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	q = 292
	r = 0
	if d == r {
		e = q
		f = r
		goto c
	}
	al = m.G31
	if d == al {
		goto g
	}
	am = m.G30
	if d == am {
		goto g
	}
	an = m.G5
	if d != an {
		goto u
	}
g:
	ao = m.G31
	E = base.B2i32(d == ao)
v:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if E != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
w:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	l = m.Env.PyObject_VectorcallMethod(m, aq, c+8, int32(-2147483647), I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		e = q
		f = r
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ar = m.G5
	if l != ar {
		goto k
	}
e:
	U = m.Env.PyIter_Next(m, b)
	a = m.M
	if U != 0 {
		w = U
		goto s
	}
r:
	aC = Fn13388(m)
	a = m.M
	if aC == 0 {
		goto p
	}
	e = 291
	f = 0
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	if f == 0 {
		h = e
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		h = e
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		h = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = e
	goto b
u:
	D = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= D {
		E = D
		goto v
	}
	e = q
	f = d
	goto c
k:
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	at = m.G31
	if n == at {
		goto m
	}
	au = m.G30
	if n == au {
		goto m
	}
	av = m.G5
	if n != av {
		goto x
	}
m:
	aw = m.G31
	Q = base.B2i32(n == aw)
y:
	if Q == 0 {
		goto e
	}
	ax = m.G31
	R = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < R {
		goto z
	}
	ay = m.G31
	*(*int32)(unsafe.Add(a, uint32(ay))) = R + 1
z:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	az = m.G31
	if 1073741823 < S {
		g = az
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	aA = m.G31
	if T != 0 {
		g = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aB = m.G31
	g = aB
	goto a
j:
	as = m.G5
	if l == as {
		goto e
	}
	goto k
x:
	O = 0
	P = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if O <= P {
		Q = P
		goto y
	}
	e = 291
	f = O
	goto c
}
func Fn13413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, v, w, c, x, e, k, y, l, z, af, ag, A, n, o int32
	var B, C, p, D, q, ah, E, F, G, ai, aj, r, H, s, I, ak int32
	var J, t, K, u, L, f, al, am, an, ao, ap, g, N, O, h, P int32
	var Q, R, S, T, aq, ar, d, U, V, W, X, i, Y, Z, j, aa int32
	var ab, ac, ad int32
	_ = an
	ae = m.G0
	b = ae - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	v = 2
	if v < l2 {
		goto m
	}
	w = v
n:
	c = m.Env.PyTuple_FromArray(m, l1+8, w+-2)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if l3 == x {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	if uint32(l2) < 2 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	af = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if ag&4 == 0 {
		goto q
	}
	A = l1 + l2<<2
	n = 0
r:
	o = n << 2
	B = *(*int32)(unsafe.Add(a, uint32(l3+16+o)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C == 0 {
		goto s
	}
	p = b + 32
	D = C
	q = b + 32
t:
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if ah == B {
		goto u
	}
	E = 4
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F != 0 {
		p = p + E
		D = F
		q = q + E
		goto t
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	G = b + 28
	ai = m.G1
	aj = Fn13325(m, B, G, G, b+40, ai+12304)
	a = m.M
	switch aj + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto v
	}
j:
	J = n + 1
	if J != e {
		n = J
		goto r
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	aq = m.G57
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	d = Fn13193(m, ar, b+44, -2147483648)
	a = m.M
	if d == 0 {
		goto b
	}
	U = 0
	Fn13237(m, d, U, U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	X = m.G1
	Fn13203(m, X+12270, 608, X+2568)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if i == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	m.G0 = b + 48
	return 0
m:
	w = l2
	goto n
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if g == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if h == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	T = m.G1
	Fn13203(m, T+12270, 598, T+2568)
	a = m.M
	goto e
q:
	ao = m.G1
	ap = Fn13326(m, l3, b+28, b+32, 0, e, ao+12304, 1)
	a = m.M
	if -1 < ap {
		goto k
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 12304
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 30434
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, f+123345, b)
	a = m.M
	goto a
h:
	if l2 < 2 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	goto k
v:
	s = *(*int32)(unsafe.Add(a, uint32(A+o)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b+32+ak<<2))) = s
	goto j
u:
	r = *(*int32)(unsafe.Add(a, uint32(A+o)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	goto j
}
func Fn13513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G36
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn13515(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn13516(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn13517(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn13518(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn13718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G36
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn13723(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn13724(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn13725(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn13726(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn13750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G35
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G35
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G36
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G36
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G36
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G35
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G41
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G41
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G41
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G41
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+123706, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G41
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G41
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G41
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G41
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+123706, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G35
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G36
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn14361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G36
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn14362(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn14364(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn14363(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn14365(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
