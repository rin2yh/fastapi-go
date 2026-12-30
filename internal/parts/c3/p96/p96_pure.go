//go:build !arm64 && !amd64

package p96

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p95"
	"unsafe"
)

func Fn631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, N, a2, u, O, C, P, D, Q, a3, a4, E, R, F, S int32
	var v, a5, a6, a7, a8, a9, T, G, H, U, ba, V, W, I, o, p int32
	var bb, bc, bd, be, X, Y, bf, h, bg, J, bh, r, Z, aa, bi, bj int32
	var bk, ab, c, bl, ac, bm, ad, bn, bo, e, bp, ae, bq, af, br, bs int32
	var d, bt, ag, bu, ah, bv, bw, f, bx, by, K, L, ai, aj, ak, al int32
	var i, g, am, an, bz, n, ao, w, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, l, j, k, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, q, x, aS, aT, y, aU, aV, s int32
	var z, bA, bB, bC, A, aW, aX, B, aY, aZ, a0, t int32
	var bD int64
	_, _ = a7, bC
	a1 = m.G0
	b = a1 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	bD = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto m
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto n
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 18628
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, v+88888, b)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a0 = m.G1
	Fn363(m, a0+80771, 594, a0+1587)
	a = m.M
	t = 0
f:
	m.G0 = b + 96
	return t
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 18628
	bA = m.G13
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, z+88888, b+32)
	a = m.M
	goto d
D:
	s = o + 2
	goto b
E:
	s = o + 3
	goto b
g:
	Y = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	J = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3])))
	bh = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bg, J, bh)
	a = m.M
	if r == 0 {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		c = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Z + 1
	c = r
o:
	bl = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ad == 0 {
		goto G
	}
	bn = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, h, ac)
	a = m.M
	e = bn
H:
	if e == 0 {
		goto p
	}
	bp = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[5])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if af == 0 {
		goto I
	}
	br = m.T0[af].(func(*base.Module, int32, int32) int32)(m, h, ae)
	a = m.M
	d = br
J:
	if d == 0 {
		goto p
	}
	bt = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[6])))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ah == 0 {
		goto K
	}
	bv = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, h, ag)
	a = m.M
	f = bv
L:
	if f != 0 {
		goto M
	}
	l = c
	j = d
	k = 0
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if e == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if k == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a:
	aR = m.G1
	Fn363(m, aR+80771, 596, aR+1587)
	a = m.M
	q = 0
r:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		t = q
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		t = q
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		t = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = q
	goto f
s:
	T = (2 - l2) & 3
	if T == 0 {
		I = l2
		goto N
	}
	G = l2
	H = b + 56 + l2<<2
	U = T
O:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == 0 {
		s = G
		goto b
	}
	V = G + 1
	W = U + -1
	if W != 0 {
		G = V
		H = H + 4
		U = W
		goto O
	}
	I = V
N:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = I
	p = b + 56 + I<<2
P:
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if bb == 0 {
		s = o
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bc != 0 {
		goto Q
	}
	s = o + 1
	goto b
A:
	a8 = m.G1
	a9 = Fn574(m, l3, O, b+64, b+56, l2, u, a8+81547)
	a = m.M
	if a9 < 0 {
		goto d
	}
	goto s
m:
	if l2 != 2 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto g
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	a3 = m.G1
	a4 = Fn574(m, l3, O, b+64, b+56, l2, u, a3+81547)
	a = m.M
	if a4 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bd == 0 {
		goto D
	}
	be = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if be == 0 {
		goto E
	}
	X = o + 4
	if X != 2 {
		o = X
		p = p + 16
		goto P
	}
	goto g
F:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto V
	}
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, aa, bj)
	a = m.M
	if bk == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ab = Fn366(m, J)
	a = m.M
	if ab == 0 {
		goto a
	}
	c = ab
	goto o
G:
	bo = m.Env.PyObject_GetAttr(m, h, ac)
	a = m.M
	e = bo
	goto H
p:
	aI = 0
	l = c
	j = aI
	k = aI
	goto c
I:
	bs = m.Env.PyObject_GetAttr(m, h, ae)
	a = m.M
	d = bs
	goto J
K:
	bw = m.Env.PyObject_GetAttr(m, h, ag)
	a = m.M
	f = bw
	goto L
M:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G28
	if bx == by {
		goto W
	}
	i = c
	g = 0
	am = b + 64 | 4
	an = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bz = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[7])))
	if n == 0 {
		goto Y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ao + 1
Z:
	w = m.Env.PyObject_Vectorcall(m, i, am, an, n)
	a = m.M
	if g == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if w == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		q = aD
		goto r
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	q = aF
	goto r
W:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
aa:
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto z
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	i = K
	g = L
	am = b + 64
	an = 2
	goto X
Y:
	if g == 0 {
		l = i
		j = d
		k = f
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		l = i
		j = d
		k = f
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		l = i
		j = d
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = i
	j = d
	k = f
	goto c
}
func Fn636(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G37
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn393(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		p = m.G1
		q = m.G38
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+88972, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aX, b, aY, C, D, P, aZ, a0, i, x, a1, a2, a3, y, Q int32
	var z, R, a4, E, a5, o, S, A, a6, a7, a8, T, U, V, a9, ba int32
	var bb, W, f, bc, bd, F, G, X, Y, Z, aa, k, p, ab, ac, c int32
	var ad, ae, af, ag, be, bf, bg, bh, ah, ai, j, aj, ak, bi, H, bj int32
	var q, al, am, bk, bl, bm, an, ao, ap, d, aq, bn, I, bo, r, ar int32
	var as, bp, bq, br, at, g, bs, bt, J, K, au, av, aw, ax, l, s int32
	var ay, az, t, aA, aB, aC, aD, bu, bv, L, N, aE, aF, aG, aH, aI int32
	var n, u, aJ, h, aK, aL, aM, aN, aO, aP, v, aQ, aR, aS, aT, e int32
	var B, aU, aV, aW, w int32
	var bw int64
	_, _ = a3, a8
	O = 0
	aX = m.G0
	b = aX - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	aY = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == O {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 36888
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 89434
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, A+88888, b)
	a = m.M
c:
	aW = m.G1
	Fn762(m, aW+36869, 481, aW+2085)
	a = m.M
	w = 0
d:
	m.G0 = b + 64
	return w
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		w = e
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		w = e
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		w = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = e
	goto d
a:
	aT = m.G1
	Fn762(m, aT+36869, 485, aT+2085)
	a = m.M
	e = 0
	goto b
e:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = m.G28
	if bc == bd {
		goto A
	}
	k = 0
	p = f
	ab = b + 60
	ac = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	c = Fn768(m, p, ab, ac)
	a = m.M
	if k == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	if c == 0 {
		goto a
	}
	be = m.G11
	if c == be {
		goto n
	}
	bf = m.G12
	if c == bf {
		goto n
	}
	bg = m.G5
	if c != bg {
		goto C
	}
n:
	bh = m.G11
	ai = base.B2i32(c == bh)
D:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai != 0 {
		goto E
	}
	if 1073741823 < j {
		goto o
	}
	aj = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ak = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[9])))
	H = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[10])))
	bj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bi, H, bj)
	a = m.M
	if q == 0 {
		goto F
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		d = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = al + 1
	d = q
p:
	aq = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[9])))
	I = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[11])))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bn, I, bo)
	a = m.M
	if r == 0 {
		goto G
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		g = r
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ar + 1
	g = r
q:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = m.G28
	if bs == bt {
		goto H
	}
	l = 0
	s = g
	ay = b + 60
	az = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	t = Fn768(m, s, ay, az)
	a = m.M
	if l == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if t == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = m.G28
	if bu == bv {
		goto J
	}
	aI = b + 60
	n = 0
	u = d
	aJ = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	h = Fn768(m, u, aI, aJ)
	a = m.M
	if n == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if h == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v <= 1073741823 {
		goto L
	}
	e = h
	goto b
M:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto N
	}
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, V, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	W = Fn774(m, E)
	a = m.M
	if W == 0 {
		goto a
	}
	f = W
	goto e
O:
	if i == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
j:
	R = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[9])))
	E = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[10])))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a4, E, a5)
	a = m.M
	if o == 0 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		f = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = S + 1
	f = o
	goto e
k:
	if l2 != 1 {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	z = y
	goto j
l:
	aZ = m.G1
	a0 = Fn860(m, l3, l1+l2<<2, b+56, b+52, l2, C, aZ+36888)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a0 < 0 {
		goto O
	}
	if l2 != 0 {
		z = i
		goto j
	}
	if i != 0 {
		z = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 36888
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 89434
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, x+88888, b+32)
	a = m.M
	goto c
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto l
A:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
R:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
S:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto u
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	k = G
	p = F
	ab = b + 56
	ac = 2
	goto B
v:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto a
T:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap == 0 {
		aS = c
		goto v
	}
	goto a
C:
	ah = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ah < 0 {
		goto T
	}
	ai = ah
	goto D
E:
	if 1073741823 < j {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		e = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	goto b
F:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto U
	}
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, am, bl)
	a = m.M
	if bm == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	an = Fn774(m, H)
	a = m.M
	if an != 0 {
		d = an
		goto p
	}
	goto a
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto a
	}
	aS = d
	goto v
G:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto V
	}
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, as, bq)
	a = m.M
	if br == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	at = Fn774(m, I)
	a = m.M
	if at == 0 {
		goto h
	}
	g = at
	goto q
H:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < au {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = au + 1
W:
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < av {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = av + 1
X:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	l = K
	s = J
	ay = b + 56
	az = 2
	goto I
J:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aE {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aE + 1
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aF {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aF + 1
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aI = b + 56
	n = N
	u = L
	aJ = 2
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	if v == 1073741823 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		e = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = h
	goto b
}
func Fn919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aX, b, aY, C, D, P, aZ, a0, i, x, a1, a2, a3, y, Q int32
	var z, R, a4, E, a5, o, S, A, a6, a7, a8, T, U, V, a9, ba int32
	var bb, W, f, bc, bd, F, G, X, Y, Z, aa, k, p, ab, ac, c int32
	var ad, ae, af, ag, be, bf, bg, bh, ah, ai, j, aj, ak, bi, H, bj int32
	var q, al, am, bk, bl, bm, an, ao, ap, d, aq, bn, I, bo, r, ar int32
	var as, bp, bq, br, at, g, bs, bt, J, K, au, av, aw, ax, l, s int32
	var ay, az, t, aA, aB, aC, aD, bu, bv, L, N, aE, aF, aG, aH, aI int32
	var n, u, aJ, h, aK, aL, aM, aN, aO, aP, v, aQ, aR, aS, aT, e int32
	var B, aU, aV, aW, w int32
	var bw int64
	_, _ = a3, a8
	O = 0
	aX = m.G0
	b = aX - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	aY = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == O {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 28646
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 89434
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, A+88888, b)
	a = m.M
c:
	aW = m.G1
	Fn762(m, aW+28627, 533, aW+2085)
	a = m.M
	w = 0
d:
	m.G0 = b + 64
	return w
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		w = e
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		w = e
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		w = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = e
	goto d
a:
	aT = m.G1
	Fn762(m, aT+28627, 534, aT+2085)
	a = m.M
	e = 0
	goto b
e:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = m.G28
	if bc == bd {
		goto A
	}
	k = 0
	p = f
	ab = b + 60
	ac = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	c = Fn768(m, p, ab, ac)
	a = m.M
	if k == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	if c == 0 {
		goto a
	}
	be = m.G11
	if c == be {
		goto n
	}
	bf = m.G12
	if c == bf {
		goto n
	}
	bg = m.G5
	if c != bg {
		goto C
	}
n:
	bh = m.G11
	ai = base.B2i32(c == bh)
D:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai != 0 {
		goto E
	}
	if 1073741823 < j {
		goto o
	}
	aj = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ak = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[9])))
	H = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[13])))
	bj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bi, H, bj)
	a = m.M
	if q == 0 {
		goto F
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		d = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = al + 1
	d = q
p:
	aq = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[9])))
	I = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[11])))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bn, I, bo)
	a = m.M
	if r == 0 {
		goto G
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		g = r
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ar + 1
	g = r
q:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = m.G28
	if bs == bt {
		goto H
	}
	l = 0
	s = g
	ay = b + 60
	az = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	t = Fn768(m, s, ay, az)
	a = m.M
	if l == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if t == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = m.G28
	if bu == bv {
		goto J
	}
	aI = b + 60
	n = 0
	u = d
	aJ = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	h = Fn768(m, u, aI, aJ)
	a = m.M
	if n == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if h == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v <= 1073741823 {
		goto L
	}
	e = h
	goto b
M:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto N
	}
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, V, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	W = Fn774(m, E)
	a = m.M
	if W == 0 {
		goto a
	}
	f = W
	goto e
O:
	if i == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
j:
	R = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[9])))
	E = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[13])))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a4, E, a5)
	a = m.M
	if o == 0 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		f = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = S + 1
	f = o
	goto e
k:
	if l2 != 1 {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	z = y
	goto j
l:
	aZ = m.G1
	a0 = Fn860(m, l3, l1+l2<<2, b+56, b+52, l2, C, aZ+28646)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a0 < 0 {
		goto O
	}
	if l2 != 0 {
		z = i
		goto j
	}
	if i != 0 {
		z = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 28646
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 89434
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, x+88888, b+32)
	a = m.M
	goto c
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto l
A:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
R:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
S:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto u
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	k = G
	p = F
	ab = b + 56
	ac = 2
	goto B
v:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto a
T:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap == 0 {
		aS = c
		goto v
	}
	goto a
C:
	ah = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ah < 0 {
		goto T
	}
	ai = ah
	goto D
E:
	if 1073741823 < j {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		e = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	goto b
F:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto U
	}
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, am, bl)
	a = m.M
	if bm == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	an = Fn774(m, H)
	a = m.M
	if an != 0 {
		d = an
		goto p
	}
	goto a
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto a
	}
	aS = d
	goto v
G:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto V
	}
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, as, bq)
	a = m.M
	if br == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	at = Fn774(m, I)
	a = m.M
	if at == 0 {
		goto h
	}
	g = at
	goto q
H:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < au {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = au + 1
W:
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < av {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = av + 1
X:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	l = K
	s = J
	ay = b + 56
	az = 2
	goto I
J:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aE {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aE + 1
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aF {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aF + 1
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aI = b + 56
	n = N
	u = L
	aJ = 2
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	if v == 1073741823 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		e = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = h
	goto b
}
func Fn1157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bJ, d, b, bK, bL, am, bM, bN, bO, r, an, ao, bP, bQ, e, ap int32
	var aq, ar, bR, bS, as, at, au, H, bT, av, bU, I, J, K, V, aw int32
	var ax, ay, az, aA, aB, bV, bW, A, s, h, t, i, bX, bY, aC, bZ int32
	var W, aD, X, aE, Y, aF, Z, aG, aH, b0, b1, b2, u, aI, aJ, aK int32
	var aL, aM, aa, c, ab, g, aN, b3, b4, aO, aP, L, aQ, b5, aR, ac int32
	var aS, aT, B, b6, b7, b8, b9, aU, aV, ca, cb, cc, N, aW, ad, aX int32
	var aY, ae, aZ, C, D, a0, a1, f, a2, a3, cd, af, j, E, ce, cf int32
	var a4, a5, a6, a7, a8, F, G, O, a9, ba, P, bb, bc, cg, ch, ag int32
	var bd, ci, be, Q, bf, bg, R, ah, bh, cj, bi, ai, bj, ck, bk, S int32
	var bl, bm, bn, bo, bp, bq, br, cl, bs, bt, cm, cn, co, k, l, aj int32
	var ak, bu, bv, n, o, p, bw, bx, by, bz, v, w, x, y, z, bA int32
	var bB, bC, bD, bE, bF, bG, bH, q, al, cp, bI, T, U int32
	_, _, _ = b9, cc, co
	bJ = m.G0
	d = bJ - 48
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bK {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
		U = 0
	}
h:
	m.G0 = d + 48
	return U
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn969(m, l0)
	a = m.M
	U = T
	goto h
a:
	al = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cp == al {
		T = al
		goto d
	}
	bI = m.G1
	Fn1140(m)
	a = m.M
	Fn956(m, bI+72806, q, bI+1451)
	a = m.M
	T = al
	goto d
i:
	if w == 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if z == 0 {
		q = v
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		q = v
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		q = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = v
	goto a
q:
	v = bw
	w = bx
	x = by
	y = bz
	z = 0
	goto i
b:
	bw = n
	bx = o
	by = p
	bz = 0
	goto q
c:
	aj = 414
	ak = 0
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		n = aj
		o = l
		p = ak
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		n = aj
		o = l
		p = ak
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = aj
	o = l
	p = ak
	goto b
r:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = m.G21
	if aN == b3 {
		goto J
	}
	b4 = m.G20
	if aN != b4 {
		goto K
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 2 {
		B = aO
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		aR = aP
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = b5
L:
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aS <= 1073741823 {
		aY = L
		ae = ac
		aZ = aS
		goto t
	}
	C = L
	D = ac
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		F = C
		G = D
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 == 0 {
		a6 = c
		a7 = C
		a8 = D
		goto v
	}
	F = C
	G = D
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	if O == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	if P == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ch = m.G5
	if cg != ch {
		goto M
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bd {
		be = ag
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bd + 1
	ci = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = ci
N:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bf {
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg
	if bg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	U = be
	goto h
f:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		T = aK
		goto d
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	T = aM
	goto d
O:
	aG = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aG != 0 {
		aa = A
		c = aG
		ab = s
		g = h
		goto r
	}
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		u = h
		goto f
	}
	b0 = m.G37
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = Fn981(m, aH, b1)
	a = m.M
	if b2 != 0 {
		goto P
	}
	n = 414
	o = h
	p = 0
	goto b
x:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bY = m.G20
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bX != bY {
		goto Q
	}
	if aC <= t {
		u = i
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bZ+t<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if aD < 1073741824 {
		Y = W
		aF = aD
		goto y
	}
	Z = W
z:
	aa = t + 1
	c = Z
	ab = 0
	g = i
	goto r
g:
	if s != 0 {
		goto O
	}
	t = A
	i = h
	goto x
A:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = bW
	s = bV
	h = aB
	goto g
I:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	if l2 != 0 {
		aB = az
		goto A
	}
	n = 418
	o = az
	p = aA
	goto b
H:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	if l2 != 0 {
		aB = ax
		goto A
	}
	n = 416
	o = ax
	p = ay
	goto b
G:
	bL = m.G5
	if l2 == bL {
		goto R
	}
	am = 412
	if l2 == 0 {
		q = am
		goto a
	}
	bM = m.G1
	bN = m.G13
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.Env.PyErr_SetString(m, bO, bM+22475)
	a = m.M
	q = am
	goto a
R:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
S:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ao
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = r
	e = m.Env.PyObject_VectorcallMethod(m, bQ, d+40, int32(-2147483647), ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto B
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if e == 0 {
		q = 414
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = m.G20
	if ar == bR {
		goto T
	}
	bS = m.G21
	if ar != bS {
		goto U
	}
T:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as <= 1073741823 {
		goto V
	}
	t = 0
	i = e
	goto x
C:
	if 1073741823 < V {
		A = I
		s = J
		h = K
		goto g
	}
	aw = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		A = I
		s = J
		h = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	A = I
	s = J
	h = K
	goto g
U:
	H = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if H != 0 {
		goto W
	}
	k = e
	l = 0
	goto c
V:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	au = 0
	I = au
	J = au
	K = e
	V = at
	goto C
W:
	bT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	if av == 0 {
		k = e
		l = H
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	I = -1
	J = av
	K = H
	V = bU
	goto C
y:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
	Z = Y
	goto z
Q:
	if aC <= t {
		u = i
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(i+t<<2+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aE {
		Z = X
		goto z
	}
	Y = X
	aF = aE
	goto y
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	u = h
	goto f
D:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bq = 414
	br = 0
	cl = Fn1101(m)
	a = m.M
	if cl != 0 {
		bw = bq
		bx = g
		by = j
		bz = br
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bn
	bs = m.G1
	if j != 0 {
		goto X
	}
	bt = 18628
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bs + bt
	cm = m.G38
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, bs+37992, d+32)
	a = m.M
	v = bq
	w = g
	x = j
	y = br
	z = 0
	goto i
v:
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	F = a7
	G = a8
	goto e
K:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f == 0 {
		k = c
		l = g
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	af = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	j = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if j != 0 {
		goto Z
	}
	bn = 0
	goto D
t:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ + 1
	C = aY
	D = ae
	goto u
aa:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
ab:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741824 <= aX {
		C = N
		D = ad
		goto u
	}
	aY = N
	ae = ad
	aZ = aX
	goto t
s:
	if B < 3 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	b6 = m.G1
	b7 = m.G38
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, b6+88972, d)
	a = m.M
	k = c
	l = g
	goto c
J:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aT == 2 {
		goto aa
	}
	B = aT
	goto s
ac:
	if B < 0 {
		k = c
		l = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	aU = m.G1
	if B == 1 {
		goto ad
	}
	aV = 18628
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aU + aV
	ca = m.G38
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, aU+37992, d+16)
	a = m.M
	k = c
	l = g
	goto c
ad:
	aV = 89434
	goto ae
Z:
	E = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if E == 0 {
		bn = 1
		goto D
	}
	ce = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cf = Fn1095(m, ce)
	a = m.M
	if !(0 <= cf) {
		v = 414
		w = g
		x = j
		y = E
		z = f
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		F = j
		G = E
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		F = j
		G = E
		goto e
	}
	a6 = f
	a7 = j
	a8 = E
	goto v
M:
	R = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if R == 0 {
		n = 418
		o = g
		p = 0
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bh {
		bi = ah
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bh + 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bi = cj
af:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bi
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bj {
		bk = ai
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bj + 1
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bk = ck
ag:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	U = R
	goto h
X:
	bt = 89434
	goto Y
}
func Fn1185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, a8, b, aa, t, ab, I, ac, J, ad, K, ae, L, a9, ba, N int32
	var af, O, ag, P, ah, u, bb, bc, bd, Q, be, bf, ai, aj, R, S int32
	var bg, T, U, j, k, bh, bi, bj, bk, ak, bl, l, bm, v, bn, bo int32
	var al, bp, bq, V, W, br, am, bs, bt, h, e, bu, w, bv, bw, bx int32
	var an, c, ao, ap, by, aq, bz, ar, bA, bB, f, bC, x, bD, bE, bF int32
	var as, g, at, au, av, bG, bH, aw, bI, bJ, ax, ay, az, aA, aB, n int32
	var aC, aD, aE, aF, aG, bK, bL, o, aH, aI, X, aJ, aK, y, p, aL int32
	var aM, aN, q, z, aO, aP, aQ, aR, aS, d, aT, Y, aU, A, B, aV int32
	var aW, i, C, aX, aY, D, aZ, a0, r, E, bM, bN, bO, F, a1, a2 int32
	var G, a3, a4, H, a5, a6, a7, s int32
	var bP, bQ int64
	_, _ = bd, bO
	Z = 0
	a8 = m.G0
	b = a8 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aa = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	if l3 == Z {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto l
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 68596
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 18628
	bb = m.G13
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, u+88888, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	a7 = m.G1
	Fn956(m, a7+68527, 643, a7+1451)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 68596
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 18628
	bM = m.G13
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, E+88888, b+32)
	a = m.M
	goto c
C:
	r = k + 2
	goto b
D:
	r = k + 3
	goto b
E:
	r = l2 + S
	goto b
f:
	bl = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	v = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bl != bn {
		goto F
	}
	bo = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[17])))
	if v == 0 {
		goto G
	}
	bp = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l, al)
	a = m.M
	V = bp
H:
	if V != 0 {
		A = l
		B = V
		goto I
	}
	d = 645
a:
	aT = m.G1
	Fn956(m, aT+68527, d, aT+1451)
	a = m.M
	Y = 0
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aU == Y {
		i = Y
		goto i
	}
	A = aU
	B = Y
I:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		i = B
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		i = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	i = B
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		s = i
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		s = i
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		s = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = i
	goto e
o:
	ai = 3
	aj = l2 & ai
	if aj == ai {
		U = l2
		goto J
	}
	R = b + 56 + l2<<2
	S = 0
K:
	bg = *(*int32)(unsafe.Add(a, uint32(R)))
	if bg == 0 {
		goto E
	}
	T = S + 1
	if aj^T != 3 {
		R = R + 4
		S = T
		goto K
	}
	U = l2 + T
J:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 56 + U<<2
	k = U
L:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if bh == 0 {
		r = k
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bi != 0 {
		goto M
	}
	r = k + 1
	goto b
z:
	Q = 0
	be = m.G1
	bf = Fn1094(m, l3, ab, b+80, Q, b+56, l2, t, be+68596, Q)
	a = m.M
	if bf < Q {
		goto c
	}
	goto o
l:
	if l2 != 3 {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	goto f
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = 0
	a9 = m.G1
	ba = Fn1094(m, l3, ab, b+80, L, b+56, l2, t, a9+68596, L)
	a = m.M
	if ba < L {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto m
A:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto n
M:
	bj = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bj == 0 {
		goto C
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bk == 0 {
		goto D
	}
	ak = k + 4
	if ak != 3 {
		j = j + 16
		k = ak
		goto L
	}
	goto f
F:
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[18])))
	if v == 0 {
		goto T
	}
	bs = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l, am)
	a = m.M
	h = bs
U:
	e = 646
	if h == 0 {
		d = e
		goto a
	}
	bu = m.G1
	w = m.Env.PyObject_Repr(m, h)
	a = m.M
	if w == 0 {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[19])))
	bw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bx = m.G10
	if bw == bx {
		c = w
		goto V
	}
	an = Fn1151(m, w, bv)
	a = m.M
	if an == 0 {
		goto p
	}
	c = an
V:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	by = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[20])))
	bz = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if ar == 0 {
		goto W
	}
	bA = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, W, aq)
	a = m.M
	f = bA
X:
	if f == 0 {
		aN = c
		goto r
	}
	bC = m.G1
	x = m.Env.PyObject_Repr(m, f)
	a = m.M
	if x == 0 {
		y = c
		p = f
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[19])))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bF = m.G10
	if bE == bF {
		g = x
		goto Y
	}
	as = Fn1151(m, x, bD)
	a = m.M
	if as == 0 {
		y = c
		p = f
		goto k
	}
	g = as
Y:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	av = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ay = 25
	az = 31
	aA = 2
	aB = 7
	n = Fn1098(m, b+80, 4, bI+bJ+28, ax<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(ax)>>(uint(aA)%32))&aB|(aw<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(aw)>>(uint(aA)%32))&aB))
	a = m.M
	if n == 0 {
		q = g
		z = c
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	bK = m.G4
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	o = Fn949(m, bL, b+76, -2147483647, aG)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if o == 0 {
		d = e
		goto a
	}
	X = 0
	Fn992(m, o, X, X, X)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		d = e
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		d = e
		goto a
	}
	aS = o
Z:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	d = e
	goto a
G:
	bq = m.Env.PyObject_GetAttr(m, l, al)
	a = m.M
	V = bq
	goto H
T:
	bt = m.Env.PyObject_GetAttr(m, l, am)
	a = m.M
	h = bt
	goto U
t:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	if q == 0 {
		d = e
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		d = e
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aR
	if aR != 0 {
		d = e
		goto a
	}
	aS = q
	goto Z
r:
	q = 0
	z = aN
	goto t
k:
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if y == 0 {
		d = e
		goto a
	}
	aN = y
	goto r
p:
	y = 0
	p = h
	goto k
W:
	bB = m.Env.PyObject_GetAttr(m, W, aq)
	a = m.M
	f = bB
	goto X
}
func Fn1435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a3, b, a4, H, I, U, a5, a6, k, z, a7, a8, a9, A, V int32
	var c, W, J, s, ba, K, l, bb, X, L, B, bc, bd, be, Y, Z int32
	var aa, N, ab, bf, o, O, p, P, ac, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, t, bq, br, ad, ae, bs, bt, u, af, C, ag, ah, ai int32
	var aj, ak, al, q, am, bu, an, bv, bw, bx, by, bz, Q, v, bA, e int32
	var ao, ap, bB, aq, bC, ar, bD, bE, d, as, at, bF, au, bG, bH, bI int32
	var bJ, bK, R, S, av, aw, ax, ay, r, az, aA, D, bL, bM, n, aB int32
	var w, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, g, h, x int32
	var E, aN, aO, F, aP, aQ, G, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var bN, i, j, a0, a1, a2, y int32
	var bO int64
	_, _, _, _ = a9, be, bi, bI
	T = 0
	a3 = m.G0
	b = a3 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	a4 = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	if l3 == T {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto a
	}
	if H == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B + 24221
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B + 89434
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, B+88888, b+48)
	a = m.M
a:
	a2 = m.G1
	Fn1227(m, a2+24175, 489, a2+1069)
	a = m.M
	y = 0
c:
	m.G0 = b + 128
	return y
q:
	P = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if P != 0 {
		goto z
	}
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac + 17682
	bg = m.G19
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, ac+48262, b+16)
	a = m.M
r:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	am = *(*int32)(unsafe.Add(a, uint32(s)+88))
	if am == q {
		an = q
		goto A
	}
	bu = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = bu
A:
	bv = m.G13
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.G46
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = Fn1265(m, an, by, bw)
	a = m.M
	if bz != 0 {
		goto B
	}
	ao = 491
C:
	ap = 0
	f = ap
	g = ap
	h = q
	x = ao
d:
	Fn1365(m, s, p, O, o)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if E == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aO
	if aO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if F == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if G == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if f == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aZ = m.G1
	Fn1227(m, aZ+24175, x, aZ+1069)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = bN
	j = 0
e:
	if i == 0 {
		y = j
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		y = j
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		y = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	y = j
	goto c
D:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aa + 1
E:
	N = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
F:
	bf = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	o = bf
	O = l
	p = N
	goto q
G:
	if k == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(s)+92))
	K = ba
H:
	l = *(*int32)(unsafe.Add(a, uint32(K)))
	if l == 0 {
		goto I
	}
	bb = m.G5
	if l != bb {
		goto D
	}
I:
	X = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if X != 0 {
		K = X
		goto H
	}
	L = 0
	o = L
	O = L
	p = L
	goto q
o:
	if l2 != 1 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	c = A
	goto l
p:
	a5 = m.G1
	a6 = Fn1354(m, l3, l1+l2<<2, b+104, b+100, l2, H, a5+24221)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a6 < 0 {
		goto G
	}
	if l2 != 0 {
		c = k
		goto l
	}
	if k != 0 {
		c = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z + 24221
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z + 89434
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, z+88888, b+80)
	a = m.M
	goto a
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto p
z:
	bj = m.G5
	if P == bj {
		bk = m.G1
		bl = m.G13
		bm = *(*int32)(unsafe.Add(a, uint32(bl)))
		m.Env.PyErr_SetString(m, bm, bk+51748)
		a = m.M
		goto r
	}
	bn = m.Env.PyDict_GetItemRef(m, P, c, b+104)
	a = m.M
	if bn != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+87)))
	if bp&4 == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	t = m.Env.PyTuple_Pack(m, int32(1), b+32)
	a = m.M
	if t == 0 {
		goto b
	}
	bq = m.G46
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.Env.PyErr_SetObject(m, br, t)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)+92))
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = O
	if C == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if p == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if o == 0 {
		i = c
		j = u
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		i = c
		j = u
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		i = c
		j = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = c
	j = u
	goto e
L:
	bs = m.G46
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.Env.PyErr_SetObject(m, bt, c)
	a = m.M
	goto b
M:
	bB = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[24])))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ar == 0 {
		goto N
	}
	bD = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	d = bD
O:
	if d != 0 {
		goto P
	}
	f = 0
	g = e
	h = q
	x = v
	goto d
B:
	Q = m.G1
	Fn1227(m, Q+24175, 491, Q+1069)
	a = m.M
	Fn1364(m, s, b+124, b+120, b+116)
	a = m.M
	v = 493
	bA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[25])))
	e = Fn1220(m, bA)
	a = m.M
	if e != 0 {
		goto M
	}
	ao = v
	goto C
N:
	bE = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	d = bE
	goto O
P:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bF = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bF == 0 {
		au = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = au + 17698
		bG = m.G19
		bH = *(*int32)(unsafe.Add(a, uint32(bG)))
		bI = m.Env.PyErr_Format(m, bH, au+48262, b)
		a = m.M
		f = d
		g = 0
		h = q
		x = v
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = m.G28
	if bJ == bK {
		goto Q
	}
	r = d
	az = -2147483648
	aA = b + 108
	D = 0
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	bL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	bM = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[26])))
	if n == 0 {
		aH = r
		aI = D
		goto S
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aB + 1
T:
	w = m.Env.PyObject_Vectorcall(m, r, aA, az, n)
	a = m.M
	Fn1203(m, D)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	aG = 0
	if w != 0 {
		goto U
	}
	aH = aG
	aI = 0
S:
	f = aH
	g = 0
	h = aI
	x = v
	goto d
Q:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < av {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = av + 1
V:
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
W:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	r = R
	az = 1
	aA = b + 104
	D = S
	goto R
U:
	aJ = 0
	Fn1264(m, w, aJ, aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	aM = 0
	f = aG
	g = aM
	h = aM
	x = v
	goto d
}
func Fn1439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, aZ, b, W, t, X, G, Y, H, Z, I, aa, a0, a1, J, ab int32
	var K, ac, L, ad, u, a2, a3, a4, a5, a6, ae, af, N, O, a7, P int32
	var Q, j, k, a8, a9, ba, bb, ag, R, e, ah, S, bc, ai, bd, aj int32
	var be, bf, f, ak, v, bg, al, bh, am, bi, bj, c, w, an, bk, bl int32
	var bm, bn, T, ao, ap, h, aq, bo, ar, bp, as, bq, br, g, at, o int32
	var U, d, bs, bt, bu, bv, au, av, aw, ax, ay, az, aA, aB, bw, bx int32
	var x, aC, aD, aE, aF, i, aG, l, n, aH, y, p, q, aI, aJ, aK int32
	var aL, z, aM, aN, A, aO, aP, B, aQ, aR, r, C, by, bz, bA, D int32
	var aS, aT, E, aU, aV, F, aW, aX, aY, s int32
	var bB, bC int64
	_, _ = a4, bA
	V = 0
	aZ = m.G0
	b = aZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	W = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	if l3 == V {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto o
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 26366
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 18628
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+88888, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	aY = m.G1
	Fn1227(m, aY+26343, 528, aY+1069)
	a = m.M
	s = 0
f:
	m.G0 = b + 96
	return s
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 26366
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 18628
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, C+88888, b+32)
	a = m.M
	goto d
D:
	r = k + 2
	goto c
E:
	r = k + 3
	goto c
F:
	r = l2 + O
	goto c
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + 1
G:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bc = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[29])))
	bd = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aj == 0 {
		goto H
	}
	be = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, R, ai)
	a = m.M
	f = be
I:
	ak = 0
	v = 529
	if f == ak {
		goto h
	}
	bg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[30])))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if am == 0 {
		goto J
	}
	bi = m.T0[am].(func(*base.Module, int32, int32) int32)(m, f, al)
	a = m.M
	c = bi
K:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto L
	}
	if 1073741823 < w {
		goto r
	}
	an = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bk = m.G11
	if c == bk {
		goto s
	}
	bl = m.G12
	if c == bl {
		goto s
	}
	bm = m.G5
	if c != bm {
		goto M
	}
s:
	bn = m.G11
	ap = base.B2i32(c == bn)
N:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap != 0 {
		goto O
	}
	if 1073741823 < h {
		goto t
	}
	aq = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bo = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[31])))
	bp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if as == 0 {
		goto P
	}
	bq = m.T0[as].(func(*base.Module, int32, int32) int32)(m, S, ar)
	a = m.M
	g = bq
Q:
	at = 0
	if g == at {
		l = at
		n = v
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	if o == 1073741823 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o == 0 {
		U = g
		goto u
	}
	d = g
b:
	bs = m.G11
	if d == bs {
		goto v
	}
	bt = m.G12
	if d == bt {
		goto v
	}
	bu = m.G5
	if d != bu {
		goto R
	}
v:
	bv = m.G11
	az = base.B2i32(d == bv)
S:
	if az != 0 {
		goto T
	}
	i = e
k:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
U:
	y = i
	p = d
	q = i
V:
	if p == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		s = q
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		s = q
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		s = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = q
	goto f
x:
	ae = 3
	af = l2 & ae
	if af == ae {
		Q = l2
		goto W
	}
	N = b + 80 + l2<<2
	O = 0
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a7 == 0 {
		goto F
	}
	P = O + 1
	if af^P != 3 {
		N = N + 4
		O = P
		goto X
	}
	Q = l2 + P
W:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + Q<<2
	k = Q
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a8 == 0 {
		r = k
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a9 != 0 {
		goto Z
	}
	r = k + 1
	goto c
A:
	a5 = m.G1
	a6 = Fn1354(m, l3, X, b+64, b+80, l2, t, a5+26366)
	a = m.M
	if a6 < 0 {
		goto d
	}
	goto x
o:
	if l2 != 3 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto g
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	a0 = m.G1
	a1 = Fn1354(m, l3, X, b+64, b+80, l2, t, a0+26366)
	a = m.M
	if a1 < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto x
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto p
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto q
Z:
	ba = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if ba == 0 {
		goto D
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bb == 0 {
		goto E
	}
	ag = k + 4
	if ag != 3 {
		j = j + 16
		k = ag
		goto Y
	}
	goto g
H:
	bf = m.Env.PyObject_GetAttr(m, R, ai)
	a = m.M
	f = bf
	goto I
a:
	aH = m.G1
	Fn1227(m, aH+26343, n, aH+1069)
	a = m.M
	y = e
	p = l
	q = ak
	goto V
h:
	l = 0
	n = v
	goto a
J:
	bj = m.Env.PyObject_GetAttr(m, f, al)
	a = m.M
	c = bj
	goto K
y:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto h
ag:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		l = T
		n = v
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		l = T
		n = v
		goto a
	}
	ay = c
	goto y
L:
	if 1073741823 < w {
		goto h
	}
	av = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av == 0 {
		ay = f
		goto y
	}
	goto h
M:
	T = 0
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ao < T {
		goto ag
	}
	ap = ao
	goto N
u:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = U
	goto b
O:
	if 1073741823 < h {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		d = c
		goto b
	}
	U = c
	goto u
P:
	br = m.Env.PyObject_GetAttr(m, S, ar)
	a = m.M
	g = br
	goto Q
R:
	au = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= au {
		az = au
		goto S
	}
	l = d
	n = 530
	goto a
T:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA + 1
ah:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	x = m.Env.PyObject_VectorcallMethod(m, bx, b+64, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto z
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if x == 0 {
		l = d
		n = 531
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		i = x
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		i = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = x
	goto k
}
func Fn1444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a7, b, a8, H, I, S, a9, ba, h, v, bb, bc, bd, w, T int32
	var i, U, x, be, J, bf, n, V, y, bg, bh, bi, W, X, Y, bj int32
	var bk, bl, Z, aa, e, bm, ab, bn, bo, bp, bq, br, K, L, ac, ad int32
	var ae, af, k, o, ag, ah, bs, d, ai, aj, ak, al, am, bt, bu, bv int32
	var bw, an, ao, ap, aq, ar, as, bx, N, by, p, at, au, bz, bA, bB int32
	var av, aw, ax, ay, f, bC, az, bD, aA, bE, bF, g, z, aB, aC, aD int32
	var bG, bH, bI, bJ, bK, A, q, aE, aF, aG, aH, bL, bM, aI, O, bN int32
	var aJ, aK, j, r, aL, s, aM, t, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, P, B, Q, a0, a1, C, D, a2, a3, E, F int32
	var c, a4, l, G, a5, a6, u int32
	var bO int64
	_, _, _, _ = bd, bi, bp, bI
	R = 0
	a7 = m.G0
	b = a7 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	a8 = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	if l3 == R {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 23557
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 89434
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, y+88888, b+32)
	a = m.M
b:
	aa = m.G1
	Fn1227(m, aa+23513, 560, aa+1069)
	a = m.M
	u = 0
c:
	m.G0 = b + 112
	return u
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if G == 0 {
		u = l
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		u = l
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		u = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	u = l
	goto c
a:
	a4 = m.G1
	Fn1227(m, a4+23513, c, a4+1069)
	a = m.M
	l = 0
	goto d
e:
	bm = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bm != 0 {
		goto A
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 62342
	bn = m.G19
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, ab+48262, b)
	a = m.M
	P = 561
	B = e
	Q = 0
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if Q == 0 {
		c = P
		goto a
	}
	C = P
	D = Q
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		c = C
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		c = C
		goto a
	}
	E = C
	F = D
f:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = E
	goto a
D:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto n
	}
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, Y, bk)
	a = m.M
	if bl != 0 {
		goto E
	}
	c = 561
	goto a
F:
	if h == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	U = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	be = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[33])))
	J = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[34])))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, be, J, bf)
	a = m.M
	if n == 0 {
		goto D
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		e = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
	e = n
	goto e
k:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	i = w
	goto g
l:
	a9 = m.G1
	ba = Fn1354(m, l3, l1+l2<<2, b+96, b+92, l2, H, a9+23557)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ba < 0 {
		goto F
	}
	if l2 != 0 {
		i = h
		goto g
	}
	if h != 0 {
		i = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v + 23557
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v + 89434
	bb = m.G13
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+88888, b+64)
	a = m.M
	goto b
y:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	goto l
n:
	Z = Fn1230(m, J)
	a = m.M
	if Z != 0 {
		e = Z
		goto e
	}
	c = 561
	goto a
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
o:
	C = 563
	D = g
	goto C
A:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G28
	if bq == br {
		goto I
	}
	k = 0
	o = e
	ag = b + 100
	ah = -2147483646
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	bs = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bs
	d = Fn1223(m, o, ag, ah)
	a = m.M
	if k == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	am = 561
	if d == 0 {
		c = am
		goto a
	}
	bt = m.G11
	if d == bt {
		goto q
	}
	bu = m.G12
	if d == bu {
		goto q
	}
	bv = m.G5
	if d != bv {
		goto K
	}
q:
	bw = m.G11
	ao = base.B2i32(d == bw)
L:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if ao == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		l = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + 1
	l = i
	goto d
I:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
N:
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
O:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	k = L
	o = K
	ag = b + 96
	ah = 3
	goto J
i:
	bC = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[35])))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if aA == 0 {
		goto P
	}
	bE = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, f, az)
	a = m.M
	g = bE
Q:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto R
	}
	if 1073741823 < z {
		goto t
	}
	aB = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aC != 0 {
		goto S
	}
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD + 62342
	bG = m.G19
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, aD+48262, b+16)
	a = m.M
	goto o
T:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		c = am
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = 561
	if ax == 0 {
		E = ay
		F = d
		goto f
	}
	c = ay
	goto a
K:
	an = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if an < 0 {
		goto T
	}
	ao = an
	goto L
M:
	as = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[33])))
	N = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[25])))
	by = *(*int32)(unsafe.Add(a, uint32(N)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bx, N, by)
	a = m.M
	if p == 0 {
		goto U
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		f = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = at + 1
	f = p
	goto i
U:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto u
	}
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, au, bA)
	a = m.M
	if bB != 0 {
		goto V
	}
	c = 563
	goto a
u:
	av = Fn1230(m, N)
	a = m.M
	if av != 0 {
		f = av
		goto i
	}
	c = 563
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
P:
	bF = m.Env.PyObject_GetAttr(m, f, az)
	a = m.M
	g = bF
	goto Q
W:
	P = 563
	B = q
	Q = A
	goto B
R:
	if z <= 1073741823 {
		goto X
	}
	c = 563
	goto a
S:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bK = m.G28
	if bJ != bK {
		goto Y
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + 1
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aF + 1
aa:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	bL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	bM = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[36])))
	if aI == 0 {
		goto W
	}
	aK = 1
	j = aI
	r = q
	aL = b + 96
	s = A
ab:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aM + 1
ac:
	t = m.Env.PyObject_Vectorcall(m, s, aL, aK, j)
	a = m.M
	if r == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	aT = 563
	if t == 0 {
		c = aT
		goto a
	}
	aU = 0
	Fn1264(m, t, aU, aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		c = aT
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	aX = 563
	if aW == 0 {
		E = aX
		F = t
		goto f
	}
	c = aX
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	bN = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[36])))
	if aJ == O {
		goto o
	}
	aK = -2147483648
	j = aJ
	r = O
	aL = b + 100
	s = g
	goto ab
X:
	aY = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	aZ = 563
	if aY == 0 {
		E = aZ
		F = f
		goto f
	}
	c = aZ
	goto a
}
func Fn1926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, H, br, I, J, ab, K, ac, L, ad, N, ae, O, bs, bt int32
	var g, bu, af, bv, ag, o, ah, bw, ai, bx, aj, p, ak, by, al, bz int32
	var am, q, an, bA, ao, bB, h, r, ap, aq, s, ar, as, at, t, au int32
	var P, Q, R, i, av, bC, aw, bD, ax, ay, az, aA, aB, bE, aC, bF int32
	var aD, u, v, S, T, bG, aE, bH, aF, w, bI, aG, bJ, j, bK, aH int32
	var aI, bL, bM, bN, aJ, aK, x, aL, aM, y, aN, aO, z, aP, aQ, aR int32
	var A, B, C, aS, U, V, W, X, aT, bO, Y, bP, k, aU, aV, bQ int32
	var bR, bS, aW, d, bT, bU, Z, aa, aX, aY, aZ, a0, e, c, a1, a2 int32
	var a3, bV, f, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var l, D, bh, bi, E, bj, bk, F, bl, bm, G, bn, bo, n int32
	var bp, bW, bX int64
	_, _ = bK, bN
	bq = m.G0
	b = bq - 80
	m.G0 = b
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	H = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	bW = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bX
	if l3 == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I <= -1 {
		goto b
	}
	if I == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 61224
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 18628
	bK = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto D
	}
	aH = j + 4318
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	if l2 < 0 {
		goto F
	}
	aI = 4
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, j+88888, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if x == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if z == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aR = m.G1
	Fn1783(m, aR+61198, 617, aR+2303)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
h:
	aT = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[40])))
	Y = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[41])))
	bP = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bO, Y, bP)
	a = m.M
	if k == 0 {
		goto H
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		d = k
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aU + 1
	d = k
s:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = m.G28
	if bT == bU {
		goto I
	}
	e = d
	c = 0
	a1 = b + 48 | 4
	a2 = -2147483648
J:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	a3 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	f = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[43])))
	if f == 0 {
		goto K
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a4 + 1
L:
	a5 = m.Env.PyObject_Vectorcall(m, e, a1, a2, f)
	a = m.M
	if c == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if a5 == 0 {
		goto a
	}
	l = a5
M:
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if D == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if E == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if F == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if G == 0 {
		n = l
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		n = l
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	n = l
	goto c
d:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS
	U = A
	V = B
	W = C
	X = aS
	goto h
N:
	if g == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
n:
	h = 0
	switch l2 {
	case 0:
		goto O
	case 1:
		P = h
		Q = h
		R = h
		goto v
	case 2:
		as = h
		at = h
		goto w
	case 3:
		aq = h
		goto x
	case 4:
		goto P
	default:
		goto C
	}
o:
	O = 0
	bs = m.G1
	bt = Fn1888(m, l3, l1+l2<<2, b+48, O, b+32, l2, I, bs+61224, O)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bt < O {
		goto N
	}
	if g != 0 {
		o = g
		goto Q
	}
	bu = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < af {
		goto R
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = af + 1
R:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	o = ag
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ah != 0 {
		p = ah
		goto S
	}
	bw = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ai {
		goto T
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ai + 1
T:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	p = aj
S:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ak != 0 {
		q = ak
		goto U
	}
	by = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < al {
		goto V
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = al + 1
V:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	q = am
U:
	an = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if an != 0 {
		U = o
		V = p
		W = q
		X = an
		goto h
	}
	bA = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ao {
		A = o
		B = p
		C = q
		goto d
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ao + 1
	A = o
	B = p
	C = q
	goto d
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	goto o
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	goto p
r:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	goto q
B:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	goto r
y:
	if S != 0 {
		w = S
		goto aa
	}
	bG = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aE {
		goto ab
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = aE + 1
ab:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	w = aF
aa:
	if T != 0 {
		U = u
		V = v
		W = w
		X = T
		goto h
	}
	bI = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aG {
		A = u
		B = v
		C = w
		goto d
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aG + 1
	A = u
	B = v
	C = w
	goto d
z:
	bE = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aC {
		goto ac
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = aC + 1
ac:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD
	u = az
	v = aD
	S = aA
	T = aB
	goto y
O:
	bC = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < aw {
		goto ad
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = aw + 1
ad:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = 0
	az = ax
	aA = ay
	aB = ay
	goto z
v:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if P == 0 {
		az = i
		aA = Q
		aB = R
		goto z
	}
	u = i
	v = P
	S = Q
	T = R
	goto y
w:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	P = t
	Q = as
	R = at
	goto v
x:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	as = s
	at = aq
	goto w
P:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	aq = r
	goto x
D:
	aH = j + 5029
	goto E
F:
	aI = 0
	goto G
a:
	bg = m.G1
	Fn1783(m, bg+61198, 640, bg+2303)
	a = m.M
	l = 0
	goto M
H:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto ai
	}
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aV, bR)
	a = m.M
	if bS == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aW = Fn1799(m, Y)
	a = m.M
	if aW == 0 {
		goto a
	}
	d = aW
	goto s
I:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aX {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aX + 1
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aY {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aY + 1
ak:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	e = Z
	c = aa
	a1 = b + 48
	a2 = 1
	goto J
K:
	if c == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, B, bf, C, D, V, E, W, F, X, G, Y, H, bg, bh int32
	var Z, bi, aa, bj, ab, I, ac, bk, ad, bl, ae, J, af, bm, ag, bn int32
	var ah, K, bo, l, bp, bq, br, n, ai, aj, g, o, ak, al, p, am int32
	var an, ao, q, ap, L, N, O, P, aq, bs, ar, bt, as, Q, bu, at int32
	var bv, au, R, bw, av, bx, aw, r, s, t, ax, by, bz, S, bA, i int32
	var ay, h, bB, az, aA, aB, bC, bD, bE, u, aC, aD, v, aE, aF, w int32
	var aG, aH, aI, aJ, bF, bG, bH, aK, d, bI, bJ, T, U, aL, aM, aN int32
	var aO, e, c, aP, aQ, aR, bK, f, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, j, x, a5, a6, y, a7, a8, z, a9, ba, A int32
	var bb, bc, k int32
	var bd, bL, bM int64
	_, _, _ = br, bB, bE
	be = m.G0
	b = be - 112
	m.G0 = b
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	B = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	bL = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	if l3 == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto e
	}
	if C == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 61963
	bB = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	az = h + 4318
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if l2 < 1 {
		goto E
	}
	aA = 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	if l2 < 1 {
		goto G
	}
	aB = h + 18628
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	bC = m.G13
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, h+88888, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aI = m.G1
	Fn1783(m, aI+61937, 4724, aI+2303)
	a = m.M
	k = 0
c:
	m.G0 = b + 112
	return k
t:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		k = j
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		k = j
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	k = j
	goto c
a:
	a4 = m.G1
	Fn1783(m, a4+61937, 4753, a4+2303)
	a = m.M
	j = 0
	goto t
l:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = m.G28
	if bI == bJ {
		goto I
	}
	e = d
	c = 0
	aP = b + 80 | 4
	aQ = -2147483648
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = by
	aR = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	f = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[48])))
	if f == 0 {
		goto K
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aS + 1
L:
	aT = m.Env.PyObject_Vectorcall(m, e, aP, aQ, f)
	a = m.M
	if c == 0 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto u
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto v
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if aT == 0 {
		goto a
	}
	j = aT
	goto t
M:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto N
	}
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, aJ, bG)
	a = m.M
	if bH == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aK = Fn1799(m, S)
	a = m.M
	if aK == 0 {
		goto a
	}
	d = aK
	goto l
d:
	ax = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bz = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[40])))
	S = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[41])))
	bA = *(*int32)(unsafe.Add(a, uint32(S)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bz, S, bA)
	a = m.M
	if i == 0 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ay + 1
	d = i
	goto l
o:
	g = 0
	switch l2 + -1 {
	case 0:
		L = g
		N = g
		O = g
		goto w
	case 1:
		an = g
		ao = g
		goto x
	case 2:
		al = g
		goto y
	case 3:
		goto O
	default:
		goto B
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
p:
	H = 0
	bg = m.G1
	bh = Fn1888(m, l3, l1+l2<<2, b+80, H, b+64, l2, C, bg+61963, H)
	a = m.M
	if bh < H {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Z != 0 {
		I = Z
		goto P
	}
	bi = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < aa {
		goto Q
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = aa + 1
Q:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	I = ab
P:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac != 0 {
		J = ac
		goto R
	}
	bk = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ad {
		goto S
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = ad + 1
S:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	J = ae
R:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af != 0 {
		K = af
		goto T
	}
	bm = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ag {
		goto U
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = ag + 1
U:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	K = ah
T:
	if l2 != 0 {
		r = J
		s = I
		t = K
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bo != 0 {
		r = J
		s = I
		t = K
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 61963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 89434
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, l+88888, b+32)
	a = m.M
	goto e
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	goto p
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	goto q
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	goto r
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto s
w:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	if N != 0 {
		Q = N
		goto aa
	}
	bs = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ar {
		goto ab
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ar + 1
ab:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	Q = as
aa:
	if L != 0 {
		R = L
		goto ac
	}
	bu = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < at {
		goto ad
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = at + 1
ad:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	R = au
ac:
	if O != 0 {
		r = R
		s = Q
		t = O
		goto d
	}
	bw = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < av {
		goto ae
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = av + 1
ae:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	r = R
	s = Q
	t = aw
	goto d
x:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	L = ao
	N = q
	O = an
	goto w
y:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	an = al
	ao = p
	goto x
O:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	al = o
	goto y
C:
	az = h + 5029
	goto D
E:
	aA = 1
	goto F
G:
	aB = h + 89434
	goto H
I:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aL {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aL + 1
ai:
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aM + 1
aj:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	e = T
	c = U
	aP = b + 80
	aQ = 1
	goto J
K:
	if c == 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto n
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aW, b, T, q, U, D, V, E, W, F, X, aX, aY, G, Y int32
	var H, Z, I, aa, r, aZ, a0, a1, a2, a3, ab, ac, J, K, a4, L int32
	var N, h, i, a5, a6, a7, a8, ad, d, ae, j, k, a9, ba, l, n int32
	var af, ag, O, P, ah, ai, s, e, g, t, aj, c, ak, al, am, an int32
	var bb, u, ao, bc, bd, v, ap, aq, ar, as, be, bf, w, at, au, av int32
	var aw, ax, ay, az, bg, bh, x, aA, aB, aC, aD, aE, aF, aG, Q, aH int32
	var bi, y, R, aI, f, aJ, aK, aL, aM, aN, aO, o, z, bj, bk, bl int32
	var A, aP, aQ, B, aR, aS, C, aT, aU, aV, p int32
	var bm, bn int64
	_, _ = a1, bl
	S = 0
	aW = m.G0
	b = aW - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	if l3 == S {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto m
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 42062
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 18628
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+88888, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	aV = m.G1
	Fn2215(m, aV+42029, 286, aV+741)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 42062
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 18628
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, z+88888, b+32)
	a = m.M
	goto c
B:
	o = i + 2
	goto a
C:
	o = i + 3
	goto a
D:
	o = l2 + K
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
E:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G28
	if a9 == ba {
		goto F
	}
	s = b + 68
	e = 0
	g = d
	t = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aj = 0
	c = Fn2205(m, g, s, t, aj)
	a = m.M
	if e == aj {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if c == 0 {
		goto G
	}
	bb = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != bb {
		goto H
	}
	if 1073741823 < u {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
I:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bd, b+64, int32(-2147483647), ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if v != 0 {
		goto J
	}
	Q = 302
r:
	aH = m.G1
	Fn2215(m, aH+42029, Q, aH+741)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	y = 0
	R = bi
K:
	if 1073741823 < R {
		f = y
		goto g
	}
	aI = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		f = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = y
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto s
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if k == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if j == 0 {
		p = f
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		p = f
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = f
	goto e
t:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		N = l2
		goto L
	}
	J = b + 80 + l2<<2
	K = 0
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a4 == 0 {
		goto D
	}
	L = K + 1
	if ac^L != 3 {
		J = J + 4
		K = L
		goto M
	}
	N = l2 + L
L:
	if uint32(l2) < 3 {
		goto f
	}
	h = b + 80 + N<<2
	i = N
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a5 == 0 {
		o = i
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a6 != 0 {
		goto O
	}
	o = i + 1
	goto a
y:
	a2 = m.G1
	a3 = Fn2322(m, l3, U, b+64, b+80, l2, q, a2+42062)
	a = m.M
	if a3 < 0 {
		goto c
	}
	goto t
m:
	if l2 != 3 {
		goto A
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	goto f
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	aX = m.G1
	aY = Fn2322(m, l3, U, b+64, b+80, l2, q, aX+42062)
	a = m.M
	if aY < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto t
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto n
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto o
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a7 == 0 {
		goto B
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a8 == 0 {
		goto C
	}
	ad = i + 4
	if ad != 3 {
		h = h + 16
		i = ad
		goto N
	}
	goto f
F:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
V:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
W:
	O = 2
	P = b + 64
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		s = P
		e = n
		g = l
		t = O
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		s = P
		e = n
		g = l
		t = O
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = P
	e = n
	g = l
	t = O
	goto j
X:
	aG = aE + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	y = c
	R = aG
	goto K
G:
	aF = m.G1
	Fn2215(m, aF+42029, 300, aF+741)
	a = m.M
	f = 0
	goto g
b:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
Y:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	x = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if x != 0 {
		goto Z
	}
	Q = 305
	goto r
v:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto b
H:
	if 1073741823 < u {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, bf, b+64, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if w != 0 {
		goto ab
	}
	Q = 304
	goto r
J:
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as == 0 {
		ax = v
		goto v
	}
	goto b
ab:
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto b
	}
	ax = w
	goto v
Z:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE <= 1073741823 {
		goto X
	}
	f = c
	goto g
}
func Fn3875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bO, g, bP, F, ak, r, s, al, bQ, bR, bS, am, bT, bU, an, ao int32
	var ap, G, aq, bV, ar, b, H, O, j, bW, bX, as, bY, P, at, Q int32
	var au, av, R, S, aw, ax, bZ, b0, b1, ay, az, I, aA, J, aB, aC int32
	var aD, b2, T, b3, y, aE, aF, b4, b5, b6, aG, h, aH, b7, U, b8 int32
	var z, aI, aJ, b9, ca, cb, aK, t, cc, cd, V, W, aL, aM, aN, aO int32
	var A, aP, u, aQ, ce, v, aR, aS, aT, aU, aV, aW, aX, cf, aY, aZ int32
	var K, a0, a1, k, l, n, a2, a3, a4, a5, a6, a7, a8, a9, cg, B int32
	var X, ch, c, ci, d, cj, ck, cl, cm, ba, cn, bb, Y, bc, Z, aa int32
	var bd, be, ab, bf, co, C, bg, ac, ad, bh, cp, bi, ae, w, cq, cr int32
	var cs, L, af, bj, ag, bk, ct, bl, ah, bm, cu, bn, D, ai, cv, aj int32
	var cw, e, bo, bp, cx, bq, f, br, i, bs, bt, bu, bv, E, bw, bx int32
	var by, bz, o, p, q, bA, bB, bC, bD, bE, bF, bG, cy, cz, x, bH int32
	var bI, cA, cB, bJ, bK, bL, bM, N, bN int32
	_ = bS
	bO = m.G0
	g = bO - 32
	m.G0 = g
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bP != 0 {
		bN = 0
		goto J
	}
	if l2 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = 0
	r = m.Env.PySet_New(m, ak)
	a = m.M
	if r == ak {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if s != 0 {
		goto K
	}
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = al + 82728
	bQ = m.G42
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, al+6390, g+16)
	a = m.M
	K = 0
i:
	a0 = K
	a1 = 0
L:
	k = 0
	l = a0
	n = a1
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto t
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if l == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if k == 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cg == 0 {
		goto M
	}
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(B)+88))
	if X != 0 {
		goto N
	}
	c = 0
O:
	ci = m.G37
	d = *(*int32)(unsafe.Add(a, uint32(ci)))
	if c == d {
		e = X
		goto P
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+84))
	if -1 < ck {
		goto l
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if cl&64 == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cm)+84))
	if -1 < ba {
		goto u
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if cn&64 == 0 {
		goto u
	}
	bb = 1
	if c == d {
		C = bb
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if Y == 0 {
		goto Q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if 1 <= bc {
		goto R
	}
	bg = 0
S:
	aj = bg
v:
	if aj == 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(B)+88))
	e = cw
P:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = bo
	if e != 0 {
		goto T
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)+92))
	cx = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	o = cx
	p = bq
	q = bo
e:
	if o == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if p == 0 {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	bG = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = bG + 33445
	cy = m.G6
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	x = m.Env.PyObject_CallFunction(m, cz, bG+18628, g)
	a = m.M
	if x != 0 {
		goto U
	}
	if e == 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI == 0 {
		bL = e
		goto w
	}
a:
	bM = m.G1
	Fn3775(m, bM+22065, 72, bM+1996)
	a = m.M
M:
	N = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3786(m, l0)
	a = m.M
	bN = N
J:
	m.G0 = g + 32
	return bN
K:
	am = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bT = m.G20
	if am == bT {
		goto V
	}
	bU = m.G21
	if am != bU {
		goto W
	}
V:
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if an <= 1073741823 {
		goto X
	}
	b = s
	H = 0
	O = 0
x:
	j = O
q:
	if H != 0 {
		goto Y
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = m.G20
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bW != bX {
		goto Z
	}
	if as <= j {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(bY+j<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if at < 1073741824 {
		av = at
		R = P
		goto y
	}
	S = P
z:
	I = j + 1
	aA = S
aa:
	J = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aA
	if J == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	aD = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[54])))
	T = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[55])))
	b3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, b2, T, b3)
	a = m.M
	if y == 0 {
		goto ab
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		h = y
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aE + 1
	h = y
A:
	aH = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[54])))
	U = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[56])))
	b8 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b7, U, b8)
	a = m.M
	if z == 0 {
		goto ac
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		t = z
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aI + 1
	t = z
B:
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cd = m.G28
	if cc == cd {
		goto ad
	}
	A = h
	aP = -2147483646
	u = 0
	aQ = g + 24
ae:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = t
	ce = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ce
	v = Fn3774(m, A, aQ, aP)
	a = m.M
	if u == 0 {
		goto s
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	aX = 0
	if v != 0 {
		goto af
	}
	k = aX
	l = b
	n = 0
	goto c
W:
	ap = 0
	G = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if G != 0 {
		goto ag
	}
	a0 = 0
	a1 = ap
	goto L
X:
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
	ao = 0
	b = s
	H = ao
	O = ao
	goto x
ag:
	aq = 0
	bV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bV)+112))
	if ar == aq {
		k = aq
		l = G
		n = ap
		goto c
	}
	b = G
	H = ar
	O = -1
	goto x
h:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		N = r
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	if az != 0 {
		N = r
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	N = r
	goto p
Y:
	aw = m.T0[H].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if aw != 0 {
		I = j
		aA = aw
		goto aa
	}
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto h
	}
	bZ = m.G37
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = Fn3797(m, ax, b0)
	a = m.M
	if b1 == 0 {
		K = b
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
y:
	*(*int32)(unsafe.Add(a, uint32(R))) = av + 1
	S = R
	goto z
Z:
	if as <= j {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+16+j<<2)))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		S = Q
		goto z
	}
	av = au
	R = Q
	goto y
ab:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ah
	}
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aF, b5)
	a = m.M
	if b6 == 0 {
		K = b
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aG = Fn3778(m, T)
	a = m.M
	if aG == 0 {
		K = b
		goto i
	}
	h = aG
	goto A
ac:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto E
	}
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aJ, ca)
	a = m.M
	if cb != 0 {
		goto ai
	}
	k = h
	l = b
	n = 0
	goto c
E:
	aK = Fn3778(m, U)
	a = m.M
	if aK != 0 {
		t = aK
		goto B
	}
	k = h
	l = b
	n = 0
	goto c
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ad:
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aL + 1
aj:
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aM + 1
ak:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto F
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	A = V
	aP = 3
	u = W
	aQ = g + 20
	goto ae
af:
	cf = m.Env.PySet_Add(m, r, v)
	a = m.M
	if cf != 0 {
		k = aX
		l = b
		n = v
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		j = I
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		j = I
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = I
	goto q
N:
	ch = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c = ch
	goto O
l:
	cv = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	aj = cv
	goto v
u:
	if ba&67108864 == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= ac {
		goto al
	}
	ai = 0
G:
	aj = ai
	goto v
d:
	bg = C
	goto S
Q:
	ab = c
am:
	if ab == 0 {
		goto an
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ab)+128))
	if bf != d {
		ab = bf
		goto am
	}
	C = bb
	goto d
R:
	Z = Y + 16
	aa = bc + -1
ao:
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	be = base.B2i32(bd == d)
	if bd == d {
		C = be
		goto d
	}
	if aa != 0 {
		Z = Z + 4
		aa = aa + -1
		goto ao
	}
	C = be
	goto d
an:
	co = m.G18
	C = base.B2i32(d == co)
	goto d
al:
	ad = d + 16
	bh = ac
ap:
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if c == cp {
		goto aq
	}
	bi = bh + -1
	if bi != 0 {
		ad = ad + 4
		bh = bi
		goto ap
	}
	ae = 0
ar:
	w = *(*int32)(unsafe.Add(a, uint32(d+16+ae<<2)))
	cq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+84))
	if -1 < cr {
		goto f
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if cs&64 == 0 {
		goto f
	}
	L = 1
	if c == w {
		D = L
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if af == 0 {
		goto as
	}
	bj = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if bj < 1 {
		goto f
	}
	ag = af + 16
	bk = bj
at:
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ct == w {
		D = L
		goto g
	}
	bl = bk + -1
	if bl == 0 {
		goto f
	}
	ag = ag + 4
	bk = bl
	goto at
aq:
	ai = 1
	goto G
g:
	ai = D
	goto G
au:
	D = 0
	goto g
f:
	bn = ae + 1
	if bn != ac {
		ae = bn
		goto ar
	}
	goto au
as:
	ah = c
av:
	if ah == 0 {
		goto aw
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+128))
	if bm != w {
		ah = bm
		goto av
	}
	D = L
	goto g
aw:
	cu = m.G18
	if w == cu {
		D = L
		goto g
	}
	goto f
T:
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = br + 1
ax:
	i = m.Env.PyException_GetTraceback(m, e)
	a = m.M
	if i == 0 {
		goto H
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bs + 1
H:
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bt + 1
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bu + 1
az:
	bv = *(*int32)(unsafe.Add(a, uint32(B)+92))
	E = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = e
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	if i == 0 {
		o = E
		p = 0
		q = f
		goto e
	}
aA:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		o = E
		p = i
		q = f
		goto e
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		o = E
		p = i
		q = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = E
	p = i
	q = f
	goto e
I:
	if i != 0 {
		goto aA
	}
	o = E
	p = 0
	q = f
	goto e
w:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto a
U:
	m.Env.PyException_SetCause(m, x, e)
	a = m.M
	cA = m.G6
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	m.Env.PyErr_SetObject(m, cB, x)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto a
	}
	bL = x
	goto w
}
func Fn4826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, be, b, bf, Q, R, ae, S, bg, bh, o, z, bi, bj, bk, A int32
	var af, h, bl, ag, bm, ah, bn, B, bo, bp, bq, ai, aj, br, i, ak int32
	var bs, al, bt, am, bu, bv, d, an, ao, ap, aq, c, ar, bw, bx, as int32
	var at, C, by, au, av, e, T, j, f, bz, bA, aw, bB, U, ax, V int32
	var ay, W, az, X, aA, aB, bC, bD, bE, aC, aD, aE, aF, Y, bF, aG int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, D, g, bR, aH, E int32
	var bS, bT, bU, aI, k, aJ, bV, bW, aK, bX, bY, Z, aL, aM, aN, aO int32
	var F, aP, aQ, aR, aS, aa, l, aT, aU, bZ, ab, aV, b0, b1, G, aW int32
	var aX, aY, aZ, H, I, J, K, w, L, N, a0, a1, t, u, v, a2 int32
	var a3, x, O, a4, ac, a5, a6, p, q, a7, a8, r, s, a9, ba, n int32
	var P, bb, bc, bd, y int32
	var b2 int64
	_, _ = bk, bq
	ad = 0
	be = m.G0
	b = be - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bf = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	if l3 == ad {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto a
	}
	if Q == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 89434
	bo = m.G13
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, B+88888, b)
	a = m.M
a:
	bd = m.G1
	Fn4649(m, bd+73224, 268, bd+1526)
	a = m.M
	y = 0
b:
	m.G0 = b + 80
	return y
p:
	if i != 0 {
		goto G
	}
	ak = m.G1
	Fn4649(m, ak+73224, 269, ak+1526)
	a = m.M
	n = 0
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		y = n
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		y = n
		goto b
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	if bc != 0 {
		y = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	y = n
	goto b
H:
	br = m.Env.PyObject_GetAttr(m, h, ag)
	a = m.M
	i = br
	goto p
I:
	if o == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
g:
	bl = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[58])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ah == 0 {
		goto H
	}
	bn = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, h, ag)
	a = m.M
	i = bn
	goto p
n:
	if l2 != 1 {
		goto F
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = af + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	h = A
	goto g
o:
	S = 0
	bg = m.G1
	bh = Fn4767(m, l3, l1+l2<<2, b+64, S, b+60, l2, Q, bg+74669, S)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bh < S {
		goto I
	}
	if l2 != 0 {
		h = o
		goto g
	}
	if o != 0 {
		h = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 89434
	bi = m.G13
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+88888, b+32)
	a = m.M
	goto a
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto o
G:
	bs = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[59])))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if am == 0 {
		goto L
	}
	bu = m.T0[am].(func(*base.Module, int32, int32) int32)(m, i, al)
	a = m.M
	d = bu
M:
	if d != 0 {
		goto N
	}
	an = 0
	K = an
	w = i
	L = an
	N = 269
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto r
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if K == 0 {
		x = L
		O = N
		goto h
	}
	t = K
	u = L
	v = N
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		x = u
		O = v
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		x = u
		O = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	x = u
	O = v
h:
	a4 = m.G1
	Fn4649(m, a4+73224, O, a4+1526)
	a = m.M
	ac = 0
	if d == ac {
		r = x
		s = ac
		goto j
	}
	p = x
	q = ac
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		r = p
		s = q
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		r = p
		s = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = p
	s = q
j:
	if r == 0 {
		n = s
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		n = s
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		n = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = s
	goto c
L:
	bv = m.Env.PyObject_GetAttr(m, i, al)
	a = m.M
	d = bv
	goto M
s:
	a6 = m.G1
	Fn4649(m, a6+73224, a5, a6+1526)
	a = m.M
	p = c
	q = aq
	goto d
N:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aq = 0
	c = m.Env.PyList_New(m, aq)
	a = m.M
	if c == 0 {
		a5 = 270
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bw = m.G20
	if ar == bw {
		goto O
	}
	bx = m.G21
	if ar != bx {
		goto P
	}
O:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		at = 0
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = as + 1
	at = 0
Q:
	av = at
	e = h
	T = 0
R:
	j = av
	f = 0
u:
	if T != 0 {
		goto S
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = m.G20
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bz != bA {
		goto T
	}
	if aw <= j {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bB+j<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	if ax < 1073741824 {
		W = U
		az = ax
		goto v
	}
	X = U
w:
	aa = j + 1
	l = X
U:
	if f == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ <= ab {
		goto V
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aV + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b0+ab<<2))) = l
	j = aa
	f = l
	goto u
f:
	K = c
	w = H
	L = I
	N = J
	goto q
x:
	H = e
	I = aX
	J = aW
	goto f
X:
	H = C
	I = 0
	J = 270
	goto f
P:
	C = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if C == 0 {
		t = c
		u = 0
		v = 270
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)+4))
	au = *(*int32)(unsafe.Add(a, uint32(by)+112))
	if au == 0 {
		goto X
	}
	av = -1
	e = C
	T = au
	goto R
y:
	aW = 270
	aX = 0
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	H = e
	I = aX
	J = aW
	goto f
z:
	G = l
	goto y
l:
	bR = m.G1
	aH = 271
	E = m.Env.PyObject_Repr(m, c)
	a = m.M
	if E != 0 {
		goto Y
	}
	t = g
	u = c
	v = aH
	goto i
Z:
	bG = m.G26
	if Y != bG {
		goto aa
	}
	bH = m.G26
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+44))
	bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	D = bJ
A:
	if D != 0 {
		g = D
		goto l
	}
	a5 = 271
	goto s
ab:
	if f != 0 {
		G = f
		goto y
	}
	H = e
	I = 0
	J = 270
	goto f
e:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if f == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G10
	if Y != bF {
		goto Z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		g = d
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
	g = d
	goto l
S:
	aA = m.T0[T].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aA != 0 {
		aa = j
		l = aA
		goto U
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto e
	}
	bC = m.G37
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = Fn4684(m, aB, bD)
	a = m.M
	if bE == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(W))) = az + 1
	X = W
	goto w
T:
	if aw <= j {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+16+j<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		X = V
		goto w
	}
	W = V
	az = ay
	goto v
aa:
	bK = m.G27
	if Y == bK {
		bL = m.G27
		bM = *(*int32)(unsafe.Add(a, uint32(bL)+44))
		bN = m.T0[bM].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		D = bN
		goto A
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[60])))
	bQ = m.Env.PyObject_Format(m, d, bP)
	a = m.M
	D = bQ
	goto A
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[60])))
	bT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bU = m.G10
	if bT == bU {
		k = E
		goto C
	}
	aI = Fn4827(m, E, bS)
	a = m.M
	if aI != 0 {
		k = aI
		goto C
	}
	t = g
	u = c
	v = aH
	goto i
C:
	aJ = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	bX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Z = 2
	aL = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aM = 25
	aN = 31
	aO = 7
	F = Fn4774(m, b+64, 4, bX+bY+Z, aL<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(aL)>>(uint(Z)%32))&aO|(aK<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(aK)>>(uint(Z)%32))&aO))
	a = m.M
	if F == 0 {
		K = g
		w = k
		L = c
		N = 271
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(aR <= 1073741823) {
		p = c
		q = F
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		p = c
		q = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = c
	q = F
	goto d
V:
	b1 = m.Env.PyList_Append(m, c, l)
	a = m.M
	if b1 == 0 {
		j = aa
		f = l
		goto u
	}
	goto z
	goto z
}
func Fn4907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, Y, a5, t, Z, H, aa, I, ab, J, a6, a7, K, ac, L int32
	var ad, u, a8, a9, ba, N, bb, bc, ae, O, P, af, bd, ag, ah, Q int32
	var j, k, be, bf, bg, bh, ai, aj, l, e, bi, R, bj, n, ak, al int32
	var bk, bl, bm, am, g, an, v, ao, bn, ap, bo, aq, bp, bq, f, o int32
	var br, ar, bs, as, bt, bu, c, at, au, S, bv, av, aw, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, w, T, U, x, ax, h, bH, bI int32
	var p, ay, az, aA, bJ, bK, q, aB, aC, aD, aE, aF, aG, aH, bL, bM int32
	var y, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, z, aS, aT, aU, A int32
	var B, d, aV, V, bN, W, C, X, aW, i, D, aX, aY, r, E, bO int32
	var bP, bQ, F, aZ, a0, G, a1, a2, a3, s int32
	var bR int64
	_, _ = ba, bQ
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Y = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bR = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto k
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto l
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 74858
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 18628
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+88888, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	a3 = m.G1
	Fn4649(m, a3+74818, 638, a3+1526)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 74858
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 18628
	bO = m.G13
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, E+88888, b+32)
	a = m.M
	goto c
B:
	r = j + 2
	goto b
C:
	r = j + 3
	goto b
f:
	aj = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[65])))
	R = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[66])))
	bj = *(*int32)(unsafe.Add(a, uint32(R)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bi, R, bj)
	a = m.M
	if n == 0 {
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		g = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
	g = n
m:
	an = m.Env.PyObject_IsInstance(m, l, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if an == -1 {
		goto E
	}
	if 1073741823 < v {
		goto n
	}
	ao = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if an != 0 {
		goto F
	}
	bn = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[58])))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if aq == 0 {
		goto G
	}
	bp = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, l, ap)
	a = m.M
	f = bp
H:
	o = 640
	if f == 0 {
		d = o
		goto a
	}
	br = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[59])))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if as == 0 {
		goto I
	}
	bt = m.T0[as].(func(*base.Module, int32, int32) int32)(m, f, ar)
	a = m.M
	c = bt
J:
	if c != 0 {
		goto K
	}
	z = f
L:
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		d = o
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	aU = 640
	if aT != 0 {
		d = aU
		goto a
	}
	A = z
	B = aU
i:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	d = B
a:
	aV = m.G1
	Fn4649(m, aV+74818, d, aV+1526)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V != 0 {
		goto M
	}
	i = 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		s = i
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		s = i
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		s = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = i
	goto e
o:
	ae = (2 - l2) & 3
	if ae == 0 {
		Q = l2
		goto N
	}
	O = l2
	P = b + 72 + l2<<2
	af = ae
O:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if bd == 0 {
		r = O
		goto b
	}
	ag = O + 1
	ah = af + -1
	if ah != 0 {
		O = ag
		P = P + 4
		af = ah
		goto O
	}
	Q = ag
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = Q
	k = b + 72 + Q<<2
P:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if be == 0 {
		r = j
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bf != 0 {
		goto Q
	}
	r = j + 1
	goto b
y:
	N = 0
	bb = m.G1
	bc = Fn4767(m, l3, Z, b+56, N, b+72, l2, t, bb+74858, N)
	a = m.M
	if bc < N {
		goto c
	}
	goto o
k:
	if l2 != 2 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto f
l:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = 0
	a6 = m.G1
	a7 = Fn4767(m, l3, Z, b+56, J, b+72, l2, t, a6+74858, J)
	a = m.M
	if a7 < J {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
z:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto l
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bg == 0 {
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bh == 0 {
		goto C
	}
	ai = j + 4
	if ai != 2 {
		j = ai
		k = k + 16
		goto P
	}
	goto f
p:
	if 1073741823 < W {
		i = C
		goto g
	}
	aW = W + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aW
	if aW != 0 {
		i = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	i = C
	goto g
D:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto q
	}
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, al, bl)
	a = m.M
	if bm != 0 {
		goto V
	}
	d = 639
	goto a
q:
	am = Fn4652(m, R)
	a = m.M
	if am != 0 {
		g = am
		goto m
	}
	d = 639
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
W:
	if 1073741823 < T {
		d = o
		goto a
	}
	aQ = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	aR = 640
	if aQ != 0 {
		d = aR
		goto a
	}
	A = c
	B = aR
	goto i
E:
	if v <= 1073741823 {
		goto X
	}
	d = 639
	goto a
F:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	y = m.Env.PyObject_VectorcallMethod(m, bM, b+56, int32(-2147483646), int32(0))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if y != 0 {
		goto Z
	}
	d = 641
	goto a
G:
	bq = m.Env.PyObject_GetAttr(m, l, ap)
	a = m.M
	f = bq
	goto H
I:
	bu = m.Env.PyObject_GetAttr(m, f, ar)
	a = m.M
	c = bu
	goto J
K:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = m.G10
	if S != bv {
		goto aa
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av <= 1073741823 {
		goto ab
	}
	h = c
j:
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[68])))
	p = m.Env.PyUnicode_Concat(m, bI, h)
	a = m.M
	if p != 0 {
		goto ac
	}
	z = h
	goto L
t:
	if 1073741823 < U {
		h = x
		goto j
	}
	ax = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		h = x
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = x
	goto j
aa:
	bw = m.G26
	if S != bw {
		goto ad
	}
	bx = m.G26
	by = *(*int32)(unsafe.Add(a, uint32(bx)+44))
	bz = m.T0[by].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = bz
u:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == 0 {
		goto W
	}
	U = T
	x = w
	goto t
ab:
	aw = av + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	U = aw
	x = c
	goto t
ad:
	bA = m.G27
	if S == bA {
		bB = m.G27
		bC = *(*int32)(unsafe.Add(a, uint32(bB)+44))
		bD = m.T0[bC].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		w = bD
		goto u
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[60])))
	bG = m.Env.PyObject_Format(m, c, bF)
	a = m.M
	w = bG
	goto u
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	bJ = m.G13
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	q = Fn4644(m, bK, b+60, -2147483647, aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if q == 0 {
		d = o
		goto a
	}
	aD = 0
	Fn4683(m, q, aD, aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		d = o
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	aG = 640
	if aF == 0 {
		A = q
		B = aG
		goto i
	}
	d = aG
	goto a
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		i = e
		goto g
	}
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	W = aN
	C = e
	X = e
	goto p
X:
	aO = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	aP = 639
	if aO == 0 {
		A = g
		B = aP
		goto i
	}
	d = aP
	goto a
M:
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bN
	C = 0
	X = V
	goto p
}
func Fn5000(m *base.Module) int32 {
	a := m.M
	var Y, b, z, c, i, Z, aa, ab, ac, ad, ae, af, ag, A, d, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, B, r int32
	var aw, ax, ay, az, aA, C, p, aB, aC, aD, aE, aF, aG, D, f, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, E, s, aQ, aR, aS, aT, aU, F int32
	var j, aV, aW, aX, aY, aZ, a0, a1, a2, G, k, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, H, o, bb, bc, bd, be, bf, bg, bh, I, e, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, J, t, bs, bt, bu, bv, bw, K int32
	var g, bx, by, bz, bA, bB, bC, bD, bE, bF, L, u, bG, bH, bI, bJ int32
	var bK, N, l, bL, bM, bN, bO, bP, bQ, bR, bS, O, n, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, P, q, b1, b2, b3, b4, b5, b6, Q, h, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, R, v, cg, ch, ci, cj, ck, S int32
	var T, U, x, V, y, W, X, w int32
	Y = m.G0
	b = Y - 128
	m.G0 = b
	z = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		w = z
		goto b
	}
	i = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	A = Fn5019(m, b+76, b+80, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77]))) = A
	if A == 0 {
		goto a
	}
	d = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	B = Fn5019(m, b+72, b+80, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))) = B
	if B == 0 {
		goto a
	}
	r = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[74])))
	az = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[89])))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[90])))
	C = Fn5019(m, b+68, b+80, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[91]))) = C
	if C == 0 {
		goto a
	}
	p = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[94])))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	D = Fn5019(m, b+64, b+80, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	E = Fn5019(m, b+60, b+80, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103]))) = E
	if E == 0 {
		goto a
	}
	s = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[74])))
	aT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105])))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[106])))
	F = Fn5019(m, b+56, b+80, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[107]))) = F
	if F == 0 {
		goto a
	}
	j = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74])))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	G = Fn5019(m, b+52, b+80, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113]))) = G
	if G == 0 {
		goto a
	}
	k = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	H = Fn5019(m, b+48, b+80, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117]))) = H
	if H == 0 {
		goto a
	}
	o = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[74])))
	bg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
	I = Fn5019(m, b+44, b+80, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123]))) = I
	if I == 0 {
		goto a
	}
	e = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	J = Fn5019(m, b+40, b+80, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127]))) = J
	if J == 0 {
		goto a
	}
	t = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[74])))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[129])))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[130])))
	K = Fn5019(m, b+36, b+80, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[131]))) = K
	if K == 0 {
		goto a
	}
	g = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	L = Fn5019(m, b+32, b+80, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136]))) = L
	if L == 0 {
		goto a
	}
	u = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[74])))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[139])))
	N = Fn5019(m, b+28, b+80, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140]))) = N
	if N == 0 {
		goto a
	}
	l = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74])))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[142])))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[143])))
	O = Fn5019(m, b+24, b+80, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[144]))) = O
	if O == 0 {
		goto a
	}
	n = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74])))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146])))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[147])))
	P = Fn5019(m, b+20, b+80, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[148]))) = P
	if P == 0 {
		goto a
	}
	q = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[74])))
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[151])))
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	Q = Fn5019(m, b+16, b+80, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[153]))) = Q
	if Q == 0 {
		goto a
	}
	h = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	ce = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	R = Fn5019(m, b+12, b+80, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161]))) = R
	if R == 0 {
		goto a
	}
	v = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[74])))
	cj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[163])))
	ck = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[164])))
	S = Fn5019(m, b+8, b+80, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[165]))) = S
	if S == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		w = 0
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	x = 0
	if U == x {
		X = x
		goto c
	}
	w = x
b:
	m.G0 = b + 128
	return w
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = X
	goto b
a:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		w = z
		goto b
	}
	y = -1
	W = V + y
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		w = y
		goto b
	}
	X = y
	goto c
}
func Fn6278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, F, a5, o, W, G, X, H, Y, I, Z, J, aa, a6, a7 int32
	var K, ab, L, ac, N, ad, O, ae, p, a8, a9, ba, bb, bc, af, ag int32
	var P, ah, Q, bd, ai, aj, R, h, i, be, bf, bg, bh, ak, al, am int32
	var q, S, T, U, V, an, bi, ao, ap, e, bj, bk, aq, ar, as, at int32
	var d, au, av, aw, ax, j, r, s, t, u, bl, c, bm, ay, v, az int32
	var aA, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, aK, f, w, aL, aM int32
	var x, aN, aO, y, aP, aQ, z, aR, aS, l, A, bn, bo, bp, B, aT int32
	var aU, C, aV, aW, D, aX, aY, E, aZ, a0, a1, n int32
	var a2, bq, br, g, a3 int64
	_, _, _ = ba, bj, bp
	a4 = m.G0
	b = a4 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	F = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	bq = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto n
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 18628
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, p+88888, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	a1 = m.G1
	Fn6182(m, a1+79430, 32, a1+698)
	a = m.M
	n = 0
d:
	m.G0 = b + 112
	return n
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 18628
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, A+88888, b+32)
	a = m.M
	goto b
B:
	l = i + 2
	goto a
C:
	l = i + 3
	goto a
e:
	am = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[169])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[170])))
	if an < 1 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bi != 60 {
		goto r
	}
	ao = m.G1
	ap = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[170]))) = ap
	e = *(*int32)(unsafe.Add(a, uint32(ao+805588+ap<<2)+508))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(e))) = g
	bj = m.Env.PyObject_Init(m, e, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	d = e
D:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = V
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
E:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = U
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
F:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = T
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = S
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
H:
	j = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[171])))
	s = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172])))
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	u = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175])))
	c = m.Env.X_PyObject_GC_New(m, bl)
	a = m.M
	if c == 0 {
		k = d
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	bm = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bm + 3338
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
I:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(v)
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	if s == v {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	if t == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	if r == 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aB + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	if u == 0 {
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aC + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		f = c
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE == 0 {
		aJ = d
		aK = c
		goto w
	}
	f = c
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		n = f
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		n = f
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = f
	goto d
x:
	af = 0
	ag = (af - l2) & 3
	if ag == af {
		R = l2
		goto J
	}
	P = b + 96 + l2<<2
	ah = ag
	Q = l2
K:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if bd == 0 {
		l = Q
		goto a
	}
	ai = Q + 1
	aj = ah + -1
	if aj != 0 {
		P = P + 4
		ah = aj
		Q = ai
		goto K
	}
	R = ai
J:
	if uint32(l2+-1) < 3 {
		goto e
	}
	h = b + 96 + R<<2
	i = R
L:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if be == 0 {
		l = i
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bf != 0 {
		goto M
	}
	l = i + 1
	goto a
y:
	bb = m.G1
	bc = Fn6271(m, l3, W, b+64, b+96, l2, o, bb+79869)
	a = m.M
	if bc < 0 {
		goto b
	}
	goto x
n:
	if l2 != 4 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto e
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	a6 = m.G1
	a7 = Fn6271(m, l3, W, b+64, b+96, l2, o, a6+79869)
	a = m.M
	if a7 < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto x
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto p
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto q
M:
	bg = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bg == 0 {
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bh == 0 {
		goto C
	}
	ak = 4
	al = i + ak
	if al != ak {
		h = h + 16
		i = al
		goto L
	}
	goto e
w:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	f = aK
	goto f
j:
	aF = m.G1
	Fn6182(m, aF+79430, 32, aF+698)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		f = 0
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	aI = 0
	if aH != 0 {
		f = aI
		goto f
	}
	aJ = k
	aK = aI
	goto w
r:
	bk = *(*int32)(unsafe.Add(a, uint32(q)+152))
	aq = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if aq != 0 {
		d = aq
		goto D
	}
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		k = ar
		goto j
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	k = at
	goto j
}
func Fn7425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, b, ah, bl, C, ai, S, aj, T, ak, bm, bn, U, al, V, am int32
	var D, bo, bp, bq, br, bs, an, W, X, ao, bt, ap, aq, Y, p, q int32
	var bu, bv, bw, bx, ar, c, f, as, at, by, bz, r, au, av, aw, ax int32
	var bA, ay, bB, bC, bD, az, bE, bF, aA, bG, aB, aC, aD, aE, h, aF int32
	var aG, bH, bI, Z, aa, aH, aI, bJ, E, F, u, ab, ac, g, aJ, aK int32
	var ad, d, e, bK, v, aL, aM, aN, G, aO, aP, aQ, aR, bL, aS, aT int32
	var aU, aV, aW, aX, H, I, J, aY, aZ, i, j, k, K, a0, a1, ae int32
	var af, s, t, w, L, a2, a3, a4, ag, x, y, z, a5, a6, l, n int32
	var o, a7, a8, a9, ba, N, bb, bc, O, bd, be, A, P, bM, bN, bO int32
	var Q, bf, bg, R, bh, bi, bj, B int32
	var bP int64
	_, _, _ = bq, bD, bO
	bk = m.G0
	b = bk - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ah = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bP = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	if l3 == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto q
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto r
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D + 9013
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D + 18628
	bo = m.G13
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, D+88888, b+16)
	a = m.M
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if R == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	bj = m.G1
	Fn7350(m, bj+9003, 252, bj+2462)
	a = m.M
	B = 0
d:
	m.G0 = b + 112
	return B
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bf {
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg
	if bg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 9013
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 18628
	bM = m.G13
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, P+88888, b+48)
	a = m.M
	goto b
F:
	A = p + 2
	goto a
G:
	A = p + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = as + 1
H:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	r = m.Env.PyObject_VectorcallMethod(m, bz, b+72, int32(-2147483647), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	if r != 0 {
		goto I
	}
	ae = aw
	af = 253
t:
	s = ae
	t = 0
	w = af
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	a4 = m.G1
	Fn7350(m, a4+9003, w, a4+2462)
	a = m.M
	ag = 0
	if r == ag {
		l = s
		n = ag
		o = t
		goto j
	}
	x = s
	y = ag
	z = t
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		l = x
		n = y
		o = z
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		l = x
		n = y
		o = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = x
	n = y
	o = z
j:
	if o == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if l == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if O == 0 {
		B = n
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bd {
		B = n
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = be
	if be != 0 {
		B = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	B = n
	goto d
v:
	an = (2 - l2) & 3
	if an == 0 {
		Y = l2
		goto J
	}
	W = l2
	X = b + 88 + l2<<2
	ao = an
K:
	bt = *(*int32)(unsafe.Add(a, uint32(X)))
	if bt == 0 {
		A = W
		goto a
	}
	ap = W + 1
	aq = ao + -1
	if aq != 0 {
		W = ap
		X = X + 4
		ao = aq
		goto K
	}
	Y = ap
J:
	if uint32(l2+1) < 3 {
		goto e
	}
	p = Y
	q = b + 88 + Y<<2
L:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if bu == 0 {
		A = p
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bv != 0 {
		goto M
	}
	A = p + 1
	goto a
C:
	br = m.G1
	bs = Fn7406(m, l3, ai, b+72, b+88, l2, C, br+9013)
	a = m.M
	if bs < 0 {
		goto b
	}
	goto v
q:
	if l2 != 2 {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < am {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = am + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	goto e
r:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	bm = m.G1
	bn = Fn7406(m, l3, ai, b+72, b+88, l2, C, bm+9013)
	a = m.M
	if bn < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto v
D:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	goto r
M:
	bw = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bw == 0 {
		goto F
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bx == 0 {
		goto G
	}
	ar = p + 4
	if ar != 2 {
		p = ar
		q = q + 16
		goto L
	}
	goto e
I:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	bA = m.G5
	if c != bA {
		goto R
	}
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 13808
	bB = m.G4
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, ay+89139, b)
	a = m.M
	i = 0
	j = ax
	k = 254
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		s = i
		t = j
		w = k
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		s = i
		t = j
		w = k
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a1
	if a1 != 0 {
		s = i
		t = j
		w = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	s = i
	t = j
	w = k
	goto f
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = m.G9
	bF = m.G1
	if az == bE {
		goto S
	}
	aA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[179])))
	bG = m.G22
	if az != bG {
		goto T
	}
S:
	aB = m.Env.PyDict_Size(m, c)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		u = c
		ab = aB
		ac = 1
		goto w
	}
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + aD
	u = c
	ab = aB
	ac = aD
w:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	if u != 0 {
		g = u
		aJ = ab
		aK = ac
		goto x
	}
	ae = 0
	af = 254
	goto t
x:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	d = ad
	e = ad
y:
	bK = Fn7426(m, g, aJ, b+104, b+108, b+100, aK)
	a = m.M
	switch bK + 1 {
	case 0:
		H = d
		I = e
		J = 254
		goto U
	case 1:
		goto V
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if e == 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if d == aN {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto p
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = m.Env.PySequence_Contains(m, r, v)
	a = m.M
	if aQ <= aR {
		goto W
	}
	aX = 255
X:
	H = G
	I = v
	J = aX
U:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		i = H
		j = I
		k = J
		goto n
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		i = H
		j = I
		k = J
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = H
	j = I
	k = J
	goto n
z:
	g = h
	aJ = 0
	aK = aE
	goto x
T:
	if aA == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aE = 0
	h = m.Env.PyObject_VectorcallMethod(m, aA, b+72, int32(-2147483647), aE)
	a = m.M
	if h != 0 {
		goto Z
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	ae = aF
	af = 254
	goto t
g:
	u = E
	ab = F
	ac = 0
	goto w
Y:
	bJ = m.Env.PyObject_GetIter(m, c)
	a = m.M
	E = bJ
	F = 0
	goto g
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bH = m.G21
	if aG == bH {
		goto z
	}
	bI = m.G20
	if aG == bI {
		goto z
	}
	Z = m.Env.PyObject_GetIter(m, h)
	a = m.M
	aa = 0
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		E = Z
		F = aa
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		E = Z
		F = aa
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	E = Z
	F = aa
	goto g
V:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		x = d
		y = aU
		z = e
		goto u
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	x = d
	y = aW
	z = e
	goto u
B:
	aX = 257
	goto X
W:
	if aR == 1 {
		d = G
		e = v
		goto y
	}
	bL = m.Env.PyObject_SetItem(m, f, v, G)
	a = m.M
	if 0 <= bL {
		d = G
		e = v
		goto y
	}
	goto B
	goto B
}
func Fn7458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, F, bf, Z, G, H, aa, I, ab, J, ac, K, ad, bg, bh int32
	var ae, n, af, L, ag, bi, ah, bj, ai, N, aj, bk, ak, bl, al, O int32
	var bm, o, bn, bo, bp, p, am, an, f, q, ao, ap, r, aq, ar, as int32
	var s, at, P, Q, R, S, au, t, av, T, bq, aw, br, ax, U, bs int32
	var ay, bt, az, u, v, w, aA, V, bu, W, bv, j, aB, g, bw, aC int32
	var aD, aE, bx, by, bz, x, aF, aG, y, aH, aI, z, aJ, aK, aL, aM int32
	var bA, bB, bC, aN, d, bD, bE, X, Y, aO, aP, aQ, aR, k, h, aS int32
	var aT, c, aU, aV, aW, aX, aY, aZ, a0, a1, bF, bG, bH, bI, i, A int32
	var a2, a3, a4, e, B, a5, a6, C, a7, a8, D, a9, ba, E, bb, bc int32
	var l int32
	var bd, bJ, bK int64
	_, _, _ = bp, bw, bz
	be = m.G0
	b = be - 112
	m.G0 = b
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	F = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	bJ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto f
	}
	if G == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 38631
	bw = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	aC = g + 4318
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 1 {
		goto E
	}
	aD = 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	if l2 < 1 {
		goto G
	}
	aE = g + 18628
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	bx = m.G13
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, g+88888, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aL = m.G1
	Fn7350(m, aL+38621, 500, aL+2462)
	a = m.M
	l = 0
c:
	m.G0 = b + 112
	return l
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		l = e
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		l = e
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bc
	if bc != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	l = e
	goto c
a:
	a4 = m.G1
	Fn7350(m, a4+38621, 505, a4+2462)
	a = m.M
	e = 0
	goto d
m:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = m.G28
	if bD == bE {
		goto I
	}
	k = d
	h = 0
	aS = -2147483645
	aT = b + 64 | 4
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = Fn7342(m, k, aT, aS)
	a = m.M
	if h == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto t
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if c == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+56))
	if a0 == 0 {
		goto u
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if a1 == 0 {
		goto u
	}
	bF = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	i = bF
v:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto K
	}
	if 1073741823 < A {
		e = i
		goto d
	}
	a2 = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		e = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
	goto d
L:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto M
	}
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, aM, bB)
	a = m.M
	if bC == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	aN = Fn7352(m, W)
	a = m.M
	if aN == 0 {
		goto a
	}
	d = aN
	goto m
e:
	aA = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bu = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[183])))
	W = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[184])))
	bv = *(*int32)(unsafe.Add(a, uint32(W)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bu, W, bv)
	a = m.M
	if j == 0 {
		goto L
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		d = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aB + 1
	d = j
	goto m
o:
	f = 0
	switch l2 + -1 {
	case 0:
		P = f
		Q = f
		R = f
		goto w
	case 1:
		ar = f
		as = f
		goto x
	case 2:
		ap = f
		goto y
	case 3:
		goto N
	default:
		goto B
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
p:
	bg = m.G1
	bh = Fn7406(m, l3, l1+l2<<2, b+64, b+96, l2, G, bg+38631)
	a = m.M
	if bh < 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae != 0 {
		L = ae
		goto O
	}
	n = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	L = n
O:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag != 0 {
		N = ag
		goto Q
	}
	bi = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ah {
		goto R
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = ah + 1
R:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	N = ai
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj != 0 {
		O = aj
		goto S
	}
	bk = m.G11
	ak = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ak {
		goto T
	}
	bl = m.G11
	*(*int32)(unsafe.Add(a, uint32(bl))) = ak + 1
T:
	al = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	O = al
S:
	if l2 != 0 {
		u = O
		v = N
		w = L
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bm != 0 {
		u = O
		v = N
		w = L
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 38631
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 89434
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, o+88888, b+32)
	a = m.M
	goto f
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto p
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	goto q
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	goto r
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto s
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	if R != 0 {
		T = R
		goto Z
	}
	t = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = av + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	T = t
Z:
	if Q != 0 {
		U = Q
		goto ab
	}
	bq = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < aw {
		goto ac
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = aw + 1
ac:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	U = ax
ab:
	if P != 0 {
		u = P
		v = U
		w = T
		goto e
	}
	bs = m.G11
	ay = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ay {
		goto ad
	}
	bt = m.G11
	*(*int32)(unsafe.Add(a, uint32(bt))) = ay + 1
ad:
	az = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	u = az
	v = U
	w = T
	goto e
x:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = at + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	P = ar
	Q = as
	R = s
	goto w
y:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	ar = ap
	as = r
	goto x
N:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	ap = q
	goto y
C:
	aC = g + 5029
	goto D
E:
	aD = 1
	goto F
G:
	aE = g + 89434
	goto H
I:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO + 1
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aP {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aP + 1
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	k = X
	h = Y
	aS = 4
	aT = b + 64
	goto J
u:
	if aZ == 0 {
		goto aj
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if bG != 0 {
		bH = Fn7360(m, c, V)
		a = m.M
		i = bH
		goto v
	}
aj:
	bI = Fn7361(m, c, V)
	a = m.M
	i = bI
	goto v
K:
	if 1073741823 < A {
		goto a
	}
	a3 = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn7632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aY, b, aZ, C, D, N, a0, a1, h, u, a2, a3, a4, v, O int32
	var c, P, a5, E, a6, p, Q, w, a7, a8, a9, R, S, T, ba, bb int32
	var bc, U, d, bd, V, be, W, bf, bg, e, x, X, bh, bi, F, G int32
	var Y, Z, aa, ab, q, l, ac, ad, ae, i, af, ag, ah, ai, bj, bk int32
	var bl, bm, aj, bn, bo, ak, al, am, an, n, ao, ap, aq, ar, bp, H int32
	var bq, r, as, at, br, bs, bt, au, f, bu, bv, I, J, av, aw, ax int32
	var ay, s, az, o, aA, aB, j, aC, aD, aE, aF, bw, aG, bx, aH, by int32
	var bz, aI, aJ, aK, bA, aL, bB, aM, bC, bD, aN, bE, aO, bF, aP, bG int32
	var bH, K, y, z, aQ, aR, g, aS, A, aT, aU, k, B, aV, aW, aX int32
	var t int32
	var bI int64
	_, _ = a4, a9
	L = 0
	aY = m.G0
	b = aY - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	aZ = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	if l3 == L {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 39125
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 89434
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, w+88888, b)
	a = m.M
b:
	aX = m.G1
	Fn7499(m, aX+39096, 144, aX+2191)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		t = k
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		t = k
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		t = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = k
	goto c
l:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		k = A
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		k = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = A
	goto d
a:
	aS = m.G1
	Fn7499(m, aS+39096, g, aS+2191)
	a = m.M
	A = 0
	goto l
m:
	ao = Fn7633(m, i, n)
	a = m.M
	if 0 <= ao {
		goto B
	}
	y = 147
	z = n
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		g = y
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		g = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	g = y
	goto a
n:
	k = 0
	goto d
e:
	an = m.G1
	Fn7499(m, an+39096, 146, an+2191)
	a = m.M
	goto n
f:
	bd = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[188])))
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if W == 0 {
		goto D
	}
	bf = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	e = bf
E:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto F
	}
	if 1073741823 < x {
		goto o
	}
	X = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = m.G28
	if bh == bi {
		goto G
	}
	q = e
	l = 0
	ac = b + 60
	ad = -2147483648
H:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	i = Fn7493(m, q, ac, ad)
	a = m.M
	if l == ae {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if i == 0 {
		goto e
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[189])))
	bl = m.Env.PyObject_GetOptionalAttr(m, c, bk, b+56)
	a = m.M
	if bl != 0 {
		goto I
	}
	bm = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < aj {
		goto J
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = aj + 1
J:
	bo = m.G5
	n = bo
	goto m
K:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto L
	}
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, T, bb)
	a = m.M
	if bc == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	U = Fn7512(m, E)
	a = m.M
	if U == 0 {
		goto e
	}
	d = U
	goto f
M:
	if h == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	P = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[186])))
	E = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[187])))
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a5, E, a6)
	a = m.M
	if p == 0 {
		goto K
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		d = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Q + 1
	d = p
	goto f
j:
	if l2 != 1 {
		goto A
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	c = v
	goto h
k:
	a0 = m.G1
	a1 = Fn7624(m, l3, l1+l2<<2, b+56, b+52, l2, C, a0+39125)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a1 < 0 {
		goto M
	}
	if l2 != 0 {
		c = h
		goto h
	}
	if h != 0 {
		c = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 39125
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 89434
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+88888, b+32)
	a = m.M
	goto b
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto k
D:
	bg = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	e = bg
	goto E
F:
	if 1073741823 < x {
		goto q
	}
	al = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	am = m.G1
	Fn7499(m, am+39096, 146, am+2191)
	a = m.M
	goto n
G:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
P:
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto r
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	q = F
	l = G
	ac = b + 56
	ad = 1
	goto H
I:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak != 0 {
		n = ak
		goto m
	}
	g = 147
	goto a
B:
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if ao == 0 {
		goto t
	}
	ar = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[186])))
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[190])))
	bq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bp, H, bq)
	a = m.M
	if r == 0 {
		goto R
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		f = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = as + 1
	f = r
u:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = m.G28
	if bu == bv {
		goto S
	}
	s = f
	az = b + 60
	o = 0
	aA = -2147483648
T:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	j = Fn7493(m, s, az, aA)
	a = m.M
	if o == aB {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if j != 0 {
		goto U
	}
	g = 148
	goto a
t:
	bE = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[191])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aP == 0 {
		goto V
	}
	bG = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	K = bG
W:
	if K != 0 {
		A = K
		goto l
	}
	g = 150
	goto a
R:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, at, bs)
	a = m.M
	if bt != 0 {
		goto X
	}
	g = 148
	goto a
w:
	au = Fn7512(m, H)
	a = m.M
	if au != 0 {
		f = au
		goto u
	}
	g = 148
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
S:
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = av + 1
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aw {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aw + 1
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	s = I
	az = b + 56
	o = J
	aA = 1
	goto T
U:
	bw = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[191])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if aH == 0 {
		goto aa
	}
	by = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, j)
	a = m.M
	aI = by
ab:
	if 0 <= aI {
		goto ac
	}
	y = 148
	z = j
	goto C
aa:
	bz = m.Env.PyObject_SetAttr(m, c, aG, j)
	a = m.M
	aI = bz
	goto ab
ac:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	bA = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[189])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if aM == 0 {
		goto ad
	}
	bC = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c, aL, i)
	a = m.M
	aN = bC
ae:
	if 0 <= aN {
		goto t
	}
	g = 149
	goto a
ad:
	bD = m.Env.PyObject_SetAttr(m, c, aL, i)
	a = m.M
	aN = bD
	goto ae
V:
	bH = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	K = bH
	goto W
}
func Fn7702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aY, b, aZ, D, E, J, a0, a1, l, v, a2, a3, a4, w, K int32
	var c, a5, L, a6, N, a7, x, a8, a9, ba, O, P, bb, d, Q, bc int32
	var bd, be, bf, R, S, T, U, V, bg, F, bh, s, W, X, bi, bj int32
	var bk, Y, Z, aa, ab, i, bl, ac, bm, ad, bn, bo, f, t, ae, af int32
	var bp, q, ag, bq, br, e, ah, ai, aj, bs, bt, ak, bu, bv, bw, bx int32
	var by, bz, G, H, al, am, an, ao, j, h, ap, aq, bA, bB, ar, bC int32
	var n, as, y, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, bD int32
	var bE, z, aF, aG, aH, aI, aJ, aK, aL, aM, aN, k, o, p, aO, aP int32
	var A, B, aQ, aR, aS, aT, g, aU, r, C, aV, aW, aX, u int32
	var bF int64
	_, _, _ = a4, ba, bx
	I = 0
	aY = m.G0
	b = aY - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	aZ = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	if l3 == I {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 80064
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x + 89434
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, x+88888, b+16)
	a = m.M
b:
	aX = m.G1
	Fn7499(m, aX+80010, 825, aX+2191)
	a = m.M
	u = 0
d:
	m.G0 = b + 112
	return u
j:
	Q = 826
	if d == 0 {
		g = Q
		goto a
	}
	bc = m.G11
	if d == bc {
		goto k
	}
	bd = m.G12
	if d == bd {
		goto k
	}
	be = m.G5
	if d != be {
		goto A
	}
k:
	bf = m.G11
	S = base.B2i32(d == bf)
B:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if S != 0 {
		goto e
	}
	V = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[186])))
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[193])))
	bh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bg, F, bh)
	a = m.M
	if s == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		i = s
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
	i = s
m:
	bl = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[194])))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ad == 0 {
		goto D
	}
	bn = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, i, ac)
	a = m.M
	f = bn
E:
	t = 827
	if f != 0 {
		goto F
	}
	k = i
	o = 0
	p = t
c:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if o == 0 {
		g = p
		goto a
	}
	A = o
	B = p
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		g = B
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		g = B
		goto a
	}
	aS = A
	aT = B
H:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	g = aT
a:
	aU = m.G1
	Fn7499(m, aU+80010, g, aU+2191)
	a = m.M
	r = 0
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		u = r
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		u = r
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		u = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = r
	goto d
I:
	bb = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	d = bb
	goto j
J:
	if l == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
f:
	a5 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[192])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if N == 0 {
		goto I
	}
	a7 = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	d = a7
	goto j
h:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	c = w
	goto f
i:
	a0 = m.G1
	a1 = Fn7624(m, l3, l1+l2<<2, b+80, b+76, l2, D, a0+80064)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a1 < 0 {
		goto J
	}
	if l2 != 0 {
		c = l
		goto f
	}
	if l != 0 {
		c = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 80064
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 89434
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, v+88888, b+48)
	a = m.M
	goto b
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto i
M:
	if h == 0 {
		k = e
		o = j
		p = t
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		k = e
		o = j
		p = t
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		k = e
		o = j
		p = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = e
	o = j
	p = t
	goto c
e:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		r = aJ
		goto o
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	r = aL
	goto o
N:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		g = Q
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	ab = 826
	if aa == 0 {
		aS = d
		aT = ab
		goto H
	}
	g = ab
	goto a
A:
	R = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if R < 0 {
		goto N
	}
	S = R
	goto B
C:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto p
	}
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, X, bj)
	a = m.M
	if bk != 0 {
		goto O
	}
	g = 827
	goto a
p:
	Y = Fn7512(m, F)
	a = m.M
	if Y != 0 {
		i = Y
		goto m
	}
	g = 827
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
D:
	bo = m.Env.PyObject_GetAttr(m, i, ac)
	a = m.M
	f = bo
	goto E
F:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bp = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[195])))
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	e = m.Env.PyObject_VectorcallMethod(m, br, b+80, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if e == 0 {
		A = f
		B = 828
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bs = m.G10
	if aj == bs {
		goto Q
	}
	bt = m.G5
	if e != bt {
		ak = m.G1
		bu = *(*int32)(unsafe.Add(a, uint32(aj)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = ak + 18771
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
		bv = m.G13
		bw = *(*int32)(unsafe.Add(a, uint32(bv)))
		bx = m.Env.PyErr_Format(m, bw, ak+18399, b)
		a = m.M
		k = e
		o = f
		p = 828
		goto c
	}
Q:
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bz = m.G28
	if by == bz {
		goto R
	}
	j = f
	h = 0
	ap = b + 80 | 4
	aq = -2147483646
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bA = m.G78
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	ar = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	n = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[198])))
	if n == 0 {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as + 1
T:
	y = m.Env.PyObject_Vectorcall(m, j, ap, aq, n)
	a = m.M
	if h == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if y != 0 {
		goto U
	}
	g = 827
	goto a
R:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
V:
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = am + 1
W:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	j = G
	h = H
	ap = b + 80
	aq = 3
	goto S
U:
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
X:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	z = m.Env.PyObject_VectorcallMethod(m, bE, b+80, int32(-2147483647), aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if z == 0 {
		g = 833
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
}
func Fn8142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, J, aY, A, B, K, C, L, D, aZ, a0, N, a1, O, a2 int32
	var P, E, a3, o, a4, a5, a6, p, Q, R, q, S, F, G, T, a7 int32
	var U, a8, V, h, a9, W, c, ba, X, bb, j, bc, Y, Z, aa, bd int32
	var be, bf, r, ab, ac, ad, bg, e, ae, af, ag, bh, bi, s, ah, H int32
	var ai, aj, ak, al, am, bj, bk, an, bl, ao, bm, bn, ap, bo, bp, bq int32
	var aq, br, ar, bs, bt, g, t, bu, as, bv, at, bw, bx, i, u, au int32
	var av, aw, ax, by, bz, ay, bA, I, bB, l, az, aA, bC, bD, bE, aB int32
	var aC, f, bF, bG, bH, bI, aD, aE, aF, aG, aH, aI, bJ, bK, v, aJ int32
	var aK, aL, aM, aN, aO, aP, w, x, aQ, aR, d, aS, k, y, aT, aU int32
	var z, aV, aW, n int32
	var bL int64
	_, _, _ = a6, bc, bf
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	bL = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto f
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 37174
	bc = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto B
	}
	Y = j + 4318
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 1 {
		goto D
	}
	Z = 2
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	if l2 < 1 {
		goto F
	}
	aa = j + 18628
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, j+88888, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ad = m.G1
	Fn7925(m, ad+37157, 1085, ad+2114)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
n:
	ae = 1087
	if e == 0 {
		d = ae
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
H:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	s = m.Env.PyObject_VectorcallMethod(m, bi, b+56, int32(-2147483647), ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto h
	}
	H = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		aj = H
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai
I:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if s == 0 {
		d = ae
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	bj = m.G5
	if h == bj {
		goto b
	}
	bk = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[204])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if ao == 0 {
		goto J
	}
	bm = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, an, h)
	a = m.M
	ap = bm
K:
	if 0 <= ap {
		goto L
	}
	d = 1090
a:
	aS = m.G1
	Fn7925(m, aS+37157, d, aS+2114)
	a = m.M
	k = 0
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		n = k
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		n = k
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		n = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = k
	goto d
M:
	bg = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	e = bg
	goto n
e:
	a9 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[202])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if X == 0 {
		goto M
	}
	bb = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	e = bb
	goto n
k:
	switch l2 + -1 {
	case 0:
		F = 0
		goto q
	case 1:
		goto N
	default:
		goto A
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
l:
	D = 0
	aZ = m.G1
	a0 = Fn8017(m, l3, l1+l2<<2, b+56, D, b+72, l2, A, aZ+37174, D)
	a = m.M
	if a0 < D {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N != 0 {
		E = N
		goto O
	}
	a1 = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < O {
		goto P
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = O + 1
P:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	E = P
O:
	if l2 != 0 {
		h = E
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3 != 0 {
		h = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 37174
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 89434
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, o+88888, b+32)
	a = m.M
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	goto l
z:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < K {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	if F != 0 {
		h = F
		goto e
	}
	a7 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < U {
		goto T
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = U + 1
T:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	h = V
	goto e
N:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = S + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	F = q
	goto q
B:
	Y = j + 5029
	goto C
D:
	Z = 1
	goto E
F:
	aa = j + 89434
	goto G
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		d = x
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		d = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = x
	goto a
b:
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		k = aN
		goto p
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	k = aP
	goto p
J:
	bn = m.Env.PyObject_SetAttr(m, c, an, h)
	a = m.M
	ap = bn
	goto K
L:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[205])))
	if bp == 0 {
		goto s
	}
	bq = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[206])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if ar == 0 {
		goto V
	}
	bs = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	g = bs
W:
	t = 1091
	if g == 0 {
		d = t
		goto a
	}
	bu = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[207])))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if at == 0 {
		goto X
	}
	bw = m.T0[at].(func(*base.Module, int32, int32) int32)(m, g, as)
	a = m.M
	i = bw
Y:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto Z
	}
	if 1073741823 < u {
		goto t
	}
	au = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	av = Fn8043(m, i, h)
	a = m.M
	if 0 <= av {
		goto aa
	}
	w = i
	x = 1091
	goto r
j:
	bF = m.G11
	if f == bF {
		goto u
	}
	bG = m.G12
	if f == bG {
		goto u
	}
	bH = m.G5
	if f != bH {
		goto ab
	}
u:
	bI = m.G11
	aE = base.B2i32(f == bI)
ac:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if aE == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
ad:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bK, b+56, int32(-2147483647), aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if v != 0 {
		goto ae
	}
	d = 1093
	goto a
Z:
	if 1073741823 < u {
		d = t
		goto a
	}
	aC = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		d = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = t
	goto a
s:
	ay = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[209])))
	I = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[210])))
	bB = *(*int32)(unsafe.Add(a, uint32(I)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bA, I, bB)
	a = m.M
	if l == 0 {
		goto af
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		f = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
	f = l
	goto j
V:
	bt = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	g = bt
	goto W
X:
	bx = m.Env.PyObject_GetAttr(m, g, as)
	a = m.M
	i = bx
	goto Y
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if av != 0 {
		goto s
	}
	by = m.G50
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	Fn8051(m, bz, 0)
	a = m.M
	d = 1091
	goto a
af:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto y
	}
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, aA, bD)
	a = m.M
	if bE != 0 {
		goto ag
	}
	d = 1092
	goto a
y:
	aB = Fn7944(m, I)
	a = m.M
	if aB != 0 {
		f = aB
		goto j
	}
	d = 1092
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ab:
	aD = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aD {
		aE = aD
		goto ac
	}
	w = f
	x = 1092
	goto r
ae:
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
}
func Fn8186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, bf, b, e, S, T, h, U, V, bg, K, L, W, X, Y, bh int32
	var bi, i, Z, aa, ab, ac, ad, ae, af, ag, B, ah, l, ai, C, aj int32
	var bj, ak, al, n, bk, D, bl, bm, bn, am, an, N, bo, ao, ap, aq int32
	var ar, as, c, at, au, av, aw, bp, O, bq, v, ax, ay, br, bs, bt int32
	var az, f, bu, bv, bw, bx, aA, aB, aC, aD, aE, P, by, bz, E, bA int32
	var bB, w, F, aF, aG, aH, bC, Q, bD, x, aI, aJ, bE, bF, bG, aK int32
	var d, R, y, bH, bI, bJ, bK, g, bL, bM, aL, G, aM, bN, bO, bP int32
	var bQ, aN, H, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, o, p int32
	var q, r, s, t, u, aZ, z, A, a0, a1, I, a2, a3, a4, a5, a6 int32
	var a7, a8, J, bR, bS, bT, a9, ba, bb, bc, bd, k int32
	var bU, be int64
	_, _, _ = bk, bn, bT
	j = 0
	bf = m.G0
	b = bf - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == j {
		k = j
		goto b
	}
	S = 1
	if S < l2 {
		goto A
	}
	T = S
B:
	h = m.Env.PyTuple_FromArray(m, l1+4, T+-1)
	a = m.M
	if h != 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		k = j
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V == 0 {
		a8 = j
		goto h
	}
	k = j
b:
	m.G0 = b + 64
	return k
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	bd = m.G1
	Fn7925(m, bd+7033, 1672, bd+2114)
	a = m.M
	k = j
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 7043
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 89434
	bR = m.G13
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, J+88888, b+32)
	a = m.M
	goto a
h:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = a8
	goto b
C:
	bg = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	if l3 == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto a
	}
	if K == 0 {
		goto l
	}
	if l2 == 0 {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < W {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = W + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
D:
	X = 1
	if l2 < X {
		goto F
	}
	Y = X
G:
	bh = m.G1
	bi = Fn8017(m, l3, l1+l2<<2, b+56, e, b+52, Y, K, bh+7043, 1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bi < 0 {
		goto H
	}
	if 0 < l2 {
		l = i
		goto f
	}
	Z = (1 - l2) & 7
	if Z == 0 {
		ae = l2
		goto I
	}
	aa = l2
	ab = Z
J:
	if i == 0 {
		goto k
	}
	ac = aa + 1
	ad = ab + -1
	if ad != 0 {
		aa = ac
		ab = ad
		goto J
	}
	ae = ac
I:
	if uint32(l2+6) < 7 {
		l = i
		goto f
	}
	af = ae + -1
K:
	if i == 0 {
		goto k
	}
	ag = af + 8
	if ag != 0 {
		af = ag
		goto K
	}
	l = i
f:
	ai = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[212])))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[213])))
	if aj < 1 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bj != 20 {
		goto m
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[213]))) = al
	n = *(*int32)(unsafe.Add(a, uint32(ak+820964+al<<2)+3260))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	be = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(n))) = be
	bk = m.Env.PyObject_Init(m, n, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
O:
	aw = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[209])))
	O = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[214])))
	bq = *(*int32)(unsafe.Add(a, uint32(O)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bp, O, bq)
	a = m.M
	if v == 0 {
		goto P
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		f = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ax + 1
	f = v
n:
	bu = m.G11
	if f == bu {
		goto o
	}
	bv = m.G12
	if f == bv {
		goto o
	}
	bw = m.G5
	if f != bw {
		goto Q
	}
o:
	bx = m.G11
	aC = base.B2i32(f == bx)
R:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto p
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if aC == 0 {
		goto S
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz
	E = 1683
	bA = m.G6
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	w = Fn7937(m, bB, b+60, -2147483647)
	a = m.M
	if w == P {
		o = c
		p = P
		q = E
		goto c
	}
	F = 0
	Fn8051(m, w, F)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		o = c
		p = F
		q = E
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		o = c
		p = F
		q = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = c
	s = F
	t = 0
	u = E
d:
	Fn7909(m, s)
	a = m.M
	Fn7909(m, t)
	a = m.M
	aZ = m.G1
	Fn7925(m, aZ+7033, u, aZ+2114)
	a = m.M
	z = r
	A = 0
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto r
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		k = A
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		k = A
		goto b
	}
	a8 = A
	goto h
A:
	T = l2
	goto B
c:
	r = o
	s = p
	t = 0
	u = q
	goto d
m:
	N = 0
	bo = *(*int32)(unsafe.Add(a, uint32(C)+152))
	ao = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, C, N)
	a = m.M
	if ao != 0 {
		c = ao
		goto L
	}
	ap = 1672
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		o = aq
		p = N
		q = ap
		goto c
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	o = as
	p = N
	q = ap
	goto c
H:
	if i == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 7043
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 89434
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, D+88888, b)
	a = m.M
	goto a
l:
	if l2 < 1 {
		goto T
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	l = B
	goto f
F:
	Y = l2
	goto G
t:
	aY = 0
	r = c
	s = aY
	t = aY
	u = aX
	goto d
u:
	aX = 1682
	goto t
P:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto V
	}
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, ay, bs)
	a = m.M
	if bt == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	az = Fn7944(m, O)
	a = m.M
	if az == 0 {
		goto u
	}
	f = az
	goto n
Q:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aA <= aB {
		aC = aB
		goto R
	}
	r = c
	s = f
	t = aA
	u = 1682
	goto d
S:
	aH = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[209])))
	Q = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[216])))
	bD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bC, Q, bD)
	a = m.M
	if x == 0 {
		goto W
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		d = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aI + 1
	d = x
v:
	R = 1685
	y = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[217])))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[218])))
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[209])))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[219])))
	g = Fn7931(m, y+718696, bH, c, bI, bJ, bK)
	a = m.M
	if g == 0 {
		o = c
		p = d
		q = R
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = m.G20
	if bL != bM {
		goto X
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aL <= G {
		goto w
	}
	if G <= aL>>1 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aM + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G + 1
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bN+G<<2))) = g
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		z = c
		A = aU
		goto q
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	z = c
	A = aW
	goto q
z:
	aX = 1685
	goto t
W:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto Z
	}
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, aJ, bF)
	a = m.M
	if bG == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aK = Fn7944(m, Q)
	a = m.M
	if aK == 0 {
		goto z
	}
	d = aK
	goto v
X:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aN = 0
	H = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), aN)
	a = m.M
	if H == aN {
		r = c
		s = d
		t = g
		u = R
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aO {
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aP
	if aP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto e
w:
	bO = m.Env.PyList_Append(m, d, g)
	a = m.M
	if bO < 0 {
		r = c
		s = d
		t = g
		u = R
		goto d
	}
	goto e
	goto e
}
func Fn8807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, b, f, bt, ai, J, K, aj, L, ak, N, al, O, am, P, an int32
	var Q, ao, R, bu, bv, ap, bw, aq, bx, ar, S, as, by, g, at, T int32
	var au, bz, av, bA, aw, U, ax, bB, ay, bC, az, V, aA, h, aB, W int32
	var bD, i, bE, bF, bG, j, aC, aD, c, k, aE, aF, l, aG, aH, aI int32
	var n, aJ, aK, aL, aM, o, aN, aO, aP, aQ, aR, p, aS, X, Y, Z int32
	var aa, ab, ac, aT, bH, aU, bI, aV, ad, bJ, q, aW, ae, bK, aX, bL int32
	var aY, af, bM, aZ, bN, a0, ag, r, a1, s, t, u, v, w, bO, x int32
	var y, a2, a3, z, a4, a5, A, a6, a7, B, a8, a9, C, ba, bb, D int32
	var bc, bd, d, bP, be, bf, bg, bQ, bR, bS, E, bh, bi, F, bj, bk int32
	var G, bl, bm, H, bn, bo, I, bp, bq, br, e int32
	var ah, bT, bU, bV int64
	_, _, _ = bG, bP, bS
	bs = m.G0
	b = bs - 128
	m.G0 = b
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	f = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	bT = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 53328
	bP = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	be = d + 4318
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	if l2 < 1 {
		goto E
	}
	bf = 6
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	if l2 < 1 {
		goto G
	}
	bg = d + 18628
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, d+88888, b)
	a = m.M
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if I == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	br = m.G1
	Fn8555(m, br+53315, 1123, br+2168)
	a = m.M
	e = 0
b:
	m.G0 = b + 128
	return e
c:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	x = Fn8808(m, bO, u, t, v, w, s)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		e = x
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		e = x
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		e = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	e = x
	goto b
o:
	c = 0
	switch l2 + -1 {
	case 0:
		X = c
		Y = c
		Z = c
		aa = c
		ab = c
		goto v
	case 1:
		aO = c
		aP = c
		aQ = c
		aR = c
		goto w
	case 2:
		aK = c
		aL = c
		aM = c
		goto x
	case 3:
		aH = c
		aI = c
		goto y
	case 4:
		aF = c
		goto z
	case 5:
		goto I
	default:
		goto B
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if j == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
p:
	R = 0
	bu = m.G1
	bv = Fn8685(m, l3, l1+l2<<2, b+64, R, b+96, l2, J, bu+53328, R)
	a = m.M
	if bv < R {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ap != 0 {
		S = ap
		goto J
	}
	bw = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < aq {
		goto K
	}
	bx = m.G12
	*(*int32)(unsafe.Add(a, uint32(bx))) = aq + 1
K:
	ar = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	S = ar
J:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as != 0 {
		T = as
		goto L
	}
	by = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[225])))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	T = g
L:
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if au != 0 {
		U = au
		goto N
	}
	bz = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < av {
		goto O
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = av + 1
O:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	U = aw
N:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ax != 0 {
		V = ax
		goto P
	}
	bB = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ay {
		goto Q
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ay + 1
Q:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	V = az
P:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aA != 0 {
		W = aA
		goto R
	}
	h = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aB + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	W = h
R:
	if l2 != 0 {
		s = W
		t = T
		u = S
		v = U
		w = V
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bD != 0 {
		s = W
		t = T
		u = S
		v = U
		w = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 53328
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 89434
	bE = m.G13
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, i+88888, b+32)
	a = m.M
	goto d
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto p
r:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto q
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto r
t:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto s
u:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto t
A:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	goto u
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aT {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aT + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	if Z != 0 {
		ad = Z
		goto aa
	}
	bH = m.G12
	aU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < aU {
		goto ab
	}
	bI = m.G12
	*(*int32)(unsafe.Add(a, uint32(bI))) = aU + 1
ab:
	aV = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	ad = aV
aa:
	if Y != 0 {
		ae = Y
		goto ac
	}
	bJ = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[225])))
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aW + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	ae = q
ac:
	if aa != 0 {
		af = aa
		goto ae
	}
	bK = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aX {
		goto af
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aX + 1
af:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	af = aY
ae:
	if ab != 0 {
		ag = ab
		goto ag
	}
	bM = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aZ {
		goto ah
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = aZ + 1
ah:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	ag = a0
ag:
	if X != 0 {
		s = X
		t = ae
		u = ad
		v = af
		w = ag
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a1 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	s = r
	t = ae
	u = ad
	v = af
	w = ag
	goto c
w:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aS + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	X = aO
	Y = aR
	Z = p
	aa = aQ
	ab = aP
	goto v
x:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aN + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	aO = aK
	aP = aL
	aQ = aM
	aR = o
	goto w
y:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	aK = aH
	aL = aI
	aM = n
	goto x
z:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aG + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	aH = aF
	aI = l
	goto y
I:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aE + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	aF = k
	goto z
C:
	be = d + 5029
	goto D
E:
	bf = 1
	goto F
G:
	bg = d + 89434
	goto H
}
func Fn8823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, V, a8, G, H, W, I, X, J, a9, ba, Y, bb, t, Z int32
	var K, bc, u, bd, be, bf, v, aa, ab, w, ac, L, N, ad, bg, x int32
	var ae, y, af, bh, bi, O, bj, l, ag, j, bk, ah, ai, aj, bl, bm int32
	var bn, z, ak, al, am, an, bo, bp, bq, ao, d, br, ap, bs, aq, bt int32
	var bu, f, A, ar, bv, bw, n, o, as, at, P, Q, au, av, c, e int32
	var B, C, bx, by, R, bz, bA, i, aw, D, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, bB, S, bC, p, aG, aH, bD, bE, bF, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, g, bG, bH, T, U, aR, aS, aT, aU, k, q int32
	var aV, aW, aX, aY, aZ, a0, a1, h, a2, r, E, a3, a4, F, a5, a6 int32
	var s int32
	var bI int64
	_, _, _ = bf, bk, bn
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	V = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	bI = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto f
	}
	if G == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 5123
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto D
	}
	ah = j + 4318
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 1 {
		goto F
	}
	ai = 2
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	if l2 < 1 {
		goto H
	}
	aj = j + 18628
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, j+88888, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	am = m.G1
	Fn8555(m, am+5110, 1329, am+2168)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		s = r
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		s = r
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	s = r
	goto c
a:
	a2 = m.G1
	Fn8555(m, a2+5110, h, a2+2168)
	a = m.M
	r = 0
	goto r
i:
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bH = m.G28
	if bG == bH {
		goto J
	}
	k = 0
	q = g
	aV = b + 68
	aW = -2147483646
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aX = Fn8545(m, q, aV, aW)
	a = m.M
	if k == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if aX != 0 {
		r = aX
		goto r
	}
	h = 1333
	goto a
d:
	h = 1330
	goto a
k:
	br = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[231])))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if aq == 0 {
		goto L
	}
	bt = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	f = bt
M:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto N
	}
	if 1073741823 < A {
		goto t
	}
	ar = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bw = m.G28
	if bv == bw {
		goto O
	}
	c = 0
	e = f
	B = b + 64 | 4
	C = -2147483646
l:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bx = m.G44
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	R = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bA
	i = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[234])))
	if i == 0 {
		goto P
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aw + 1
Q:
	D = m.Env.PyObject_Vectorcall(m, e, B, C, i)
	a = m.M
	if c == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if D == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	aF = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[229])))
	S = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[235])))
	bC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bB, S, bC)
	a = m.M
	if p == 0 {
		goto R
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		g = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aG + 1
	g = p
	goto i
S:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto T
	}
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, an, bp)
	a = m.M
	if bq == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ao = Fn8562(m, O)
	a = m.M
	if ao == 0 {
		goto d
	}
	d = ao
	goto k
e:
	af = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[229])))
	O = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[230])))
	bj = *(*int32)(unsafe.Add(a, uint32(O)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bi, O, bj)
	a = m.M
	if l == 0 {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		d = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
	d = l
	goto k
o:
	switch l2 + -1 {
	case 0:
		L = 0
		goto x
	case 1:
		goto U
	default:
		goto C
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
p:
	J = 0
	a9 = m.G1
	ba = Fn8685(m, l3, l1+l2<<2, b+64, J, b+56, l2, G, a9+5123, J)
	a = m.M
	if ba < J {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y != 0 {
		K = Y
		goto V
	}
	bb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[228])))
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	K = t
V:
	if l2 != 0 {
		y = K
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bc != 0 {
		y = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 5123
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 89434
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+88888, b+32)
	a = m.M
	goto f
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	goto p
B:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto q
x:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	if L != 0 {
		y = L
		goto e
	}
	bg = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[228])))
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ae {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ae + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	y = x
	goto e
U:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ac {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ac + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	L = w
	goto x
D:
	ah = j + 5029
	goto E
F:
	ai = 1
	goto G
H:
	aj = j + 89434
	goto I
L:
	bu = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	f = bu
	goto M
y:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto d
N:
	aO = 1330
	if 1073741823 < A {
		h = aO
		goto a
	}
	aP = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		h = aO
		goto a
	}
	aQ = d
	goto y
O:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = as + 1
ac:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
ad:
	P = 3
	Q = b + 64
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		c = o
		e = n
		B = Q
		C = P
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		c = o
		e = n
		B = Q
		C = P
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = o
	e = n
	B = Q
	C = P
	goto l
P:
	if c == 0 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto n
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = 1330
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		h = aL
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN == 0 {
		aQ = e
		goto y
	}
	h = aL
	goto a
R:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto z
	}
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aH, bE)
	a = m.M
	if bF != 0 {
		goto ae
	}
	h = 1333
	goto a
z:
	aI = Fn8562(m, S)
	a = m.M
	if aI != 0 {
		g = aI
		goto i
	}
	h = 1333
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
J:
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aR {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aR + 1
af:
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aS {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aS + 1
ag:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	k = U
	q = T
	aV = b + 64
	aW = 3
	goto K
}
func Fn9082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bg, b, bh, S, bi, T, bj, E, bk, q, U, V, bl, bm, bn, bo int32
	var bp, W, f, bq, X, br, Y, bs, bt, g, bu, Z, aa, ab, bv, bw int32
	var F, G, ac, ad, ae, af, o, r, ag, ah, bx, by, s, ai, aj, ak int32
	var al, bz, bA, bB, am, c, an, bC, ao, bD, ap, aq, ar, as, bE, H int32
	var bF, t, at, au, bG, bH, bI, av, j, k, B, aw, ax, ay, az, bJ int32
	var I, bK, u, aA, aB, bL, bM, bN, aC, l, n, C, aD, aE, aF, aG int32
	var bO, J, bP, v, aH, aI, bQ, bR, bS, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, h, bT, aR, bU, aS, bV, bW, i, aT, aU, bX, bY, K, L, aV int32
	var aW, aX, aY, aZ, w, p, a0, a1, a2, a3, a4, a5, d, e, a6, a7 int32
	var N, O, P, x, Q, D, a8, a9, ba, bb, bc, bd, R, y, z, be int32
	var bf, A int32
	bg = m.G0
	b = bg - 16
	m.G0 = b
	bh = m.G26
	S = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < S {
		goto D
	}
	bi = m.G26
	*(*int32)(unsafe.Add(a, uint32(bi))) = S + 1
D:
	T = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[236])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[237])))
	bk = *(*int32)(unsafe.Add(a, uint32(E)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bj, E, bk)
	a = m.M
	if q == 0 {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		f = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = U + 1
	f = q
g:
	bq = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[238])))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if Y == 0 {
		goto F
	}
	bs = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, f, X)
	a = m.M
	g = bs
G:
	bu = m.G26
	Z = 777
	if g == 0 {
		N = f
		O = bu
		P = Z
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	bv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bw = m.G28
	if bv == bw {
		goto H
	}
	o = 0
	r = g
	ag = -2147483647
	ah = b + 12
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = by
	s = Fn8850(m, r, ah, ag)
	a = m.M
	if o == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
c:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	bz = m.G26
	if s != 0 {
		goto J
	}
	N = 0
	O = bz
	P = Z
h:
	x = N
	Q = 0
	D = O
	a8 = P
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	if x == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
d:
	bd = m.G1
	Fn8860(m, bd+81975, a8, bd+2241)
	a = m.M
	R = 0
	if Q == R {
		A = R
		goto b
	}
	y = R
	z = Q
l:
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		A = y
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	if bf != 0 {
		A = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	A = y
b:
	m.G0 = b + 16
	return A
m:
	N = 0
	O = a7
	P = 777
	goto h
E:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto L
	}
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.G26
	bo = m.Env.PyErr_GivenExceptionMatches(m, V, bm)
	a = m.M
	if bo == 0 {
		a7 = bn
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	bp = m.G26
	W = Fn8866(m, E)
	a = m.M
	if W == 0 {
		a7 = bp
		goto m
	}
	f = W
	goto g
F:
	bt = m.Env.PyObject_GetAttr(m, f, X)
	a = m.M
	g = bt
	goto G
H:
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
M:
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
N:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	o = G
	r = F
	ag = 2
	ah = b + 8
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[240])))
	am = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	c = m.Env.PyObject_VectorcallMethod(m, bB, b+8, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		goto o
	}
	bC = m.G26
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ao
	if ao != 0 {
		goto o
	}
	bD = m.G26
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if c == 0 {
		ar = m.G1
		Fn8860(m, ar+81975, 777, ar+2241)
		a = m.M
		A = 0
		goto b
	}
	as = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[236])))
	H = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[241])))
	bF = *(*int32)(unsafe.Add(a, uint32(H)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bE, H, bF)
	a = m.M
	if t == 0 {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		j = t
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
	j = t
q:
	k = Fn8977(m, c, j, 1)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto P
	}
	if 1073741823 < B {
		goto r
	}
	aw = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	az = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[236])))
	I = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[242])))
	bK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, I, bK)
	a = m.M
	if u == 0 {
		goto Q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		l = u
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
	l = u
t:
	n = Fn8974(m, k, l, 1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto R
	}
	if 1073741823 < C {
		goto u
	}
	aD = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aG = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[236])))
	J = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[243])))
	bP = *(*int32)(unsafe.Add(a, uint32(J)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bO, J, bP)
	a = m.M
	if v == 0 {
		goto S
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		h = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aH + 1
	h = v
w:
	bT = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[244])))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aS == 0 {
		goto T
	}
	bV = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, h, aR)
	a = m.M
	i = bV
U:
	if i != 0 {
		goto V
	}
	x = 0
	Q = n
	D = h
	a8 = 780
	goto K
a:
	a6 = m.G1
	Fn8860(m, a6+81975, e, a6+2241)
	a = m.M
	y = 0
	z = d
	goto l
O:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto x
	}
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, au, bH)
	a = m.M
	if bI != 0 {
		goto W
	}
	d = c
	e = 778
	goto a
x:
	av = Fn8866(m, H)
	a = m.M
	if av != 0 {
		j = av
		goto q
	}
	d = c
	e = 778
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
e:
	d = k
	e = 779
	goto a
y:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	d = aP
	e = aQ
	goto a
X:
	aM = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	aN = 778
	if aM != 0 {
		d = c
		e = aN
		goto a
	}
	aO = j
	aP = c
	aQ = aN
	goto y
R:
	if 1073741823 < C {
		goto e
	}
	aK = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	aL = 779
	if aK == 0 {
		aO = l
		aP = k
		aQ = aL
		goto y
	}
	d = k
	e = aL
	goto a
P:
	if B <= 1073741823 {
		goto X
	}
	d = c
	e = 778
	goto a
Q:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto Y
	}
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, aB, bM)
	a = m.M
	if bN == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aC = Fn8866(m, I)
	a = m.M
	if aC == 0 {
		goto e
	}
	l = aC
	goto t
S:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto z
	}
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aI, bR)
	a = m.M
	if bS != 0 {
		goto Z
	}
	d = n
	e = 780
	goto a
z:
	aJ = Fn8866(m, J)
	a = m.M
	if aJ != 0 {
		h = aJ
		goto w
	}
	d = n
	e = 780
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
T:
	bW = m.Env.PyObject_GetAttr(m, h, aR)
	a = m.M
	i = bW
	goto U
V:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bY = m.G28
	if bX == bY {
		goto aa
	}
	aZ = b + 12
	w = i
	p = 0
	a0 = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	a1 = Fn8850(m, w, aZ, a0)
	a = m.M
	if p == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	if a1 != 0 {
		y = a1
		z = n
		goto l
	}
	d = n
	e = 780
	goto a
aa:
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aV {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aV + 1
ac:
	aW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aW {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aW + 1
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	aZ = b + 8
	w = K
	p = L
	a0 = 2
	goto ab
}
func Fn9725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aY, c, aZ, C, D, T, a0, a1, j, s, a2, a3, a4, t, U int32
	var p, V, b, W, a5, a6, X, Y, Z, aa, a7, a8, a9, ba, E, f int32
	var bb, bc, bd, be, ab, ac, ad, ae, bf, u, af, bg, F, ag, bh, bi int32
	var ah, ai, bj, bk, bl, bm, bn, aj, G, bo, bp, H, ak, al, am, an int32
	var bq, br, bs, bt, bu, ao, I, bv, bw, q, bx, v, J, ap, by, h int32
	var bz, bA, bB, aq, e, d, bC, ar, bD, as, at, au, bE, av, aw, bF int32
	var bG, ax, bH, ay, az, bI, bJ, aA, aB, bK, aC, bL, aD, bM, aE, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, k, i, bX, aF, w, x, aG int32
	var aH, o, aI, bY, K, y, L, N, aJ, l, aK, aL, aM, g, aN, aO int32
	var aP, z, O, P, aQ, n, A, aR, aS, aT, aU, B, bZ, b0, b1, aV int32
	var r int32
	var b2, b3, b4, aW, Q, b5, b6, aX, R int64
	_, _, _ = a4, bV, b1
	S = 0
	aY = m.G0
	c = aY - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = S
	aZ = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = b2
	if l3 == S {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B + 58271
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B + 89434
	bZ = m.G13
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, B+88888, c+16)
	a = m.M
a:
	aV = m.G1
	Fn9467(m, aV+58263, 705, aV+2593)
	a = m.M
	r = 0
f:
	m.G0 = c + 96
	return r
B:
	if j == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
j:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = V + 1
C:
	b = p
	W = 8
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a6 = m.G26
	if a5 != a6 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X&1 == 0 {
		goto F
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		f = b
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 1
	f = b
q:
	bb = m.G11
	if f == bb {
		goto r
	}
	bc = m.G12
	if f == bc {
		goto r
	}
	bd = m.G5
	if f != bd {
		goto G
	}
r:
	be = m.G11
	ac = base.B2i32(f == be)
H:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bf = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[246])))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac == 0 {
		goto I
	}
	bg = m.G26
	if af != bg {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F&1 == 0 {
		goto J
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 1
K:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[247])))
	e = bi
	d = b
L:
	bC = m.G5
	if e == bC {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ar) {
		goto M
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = bD * (1 - ar&3)
	if as != 0 {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		k = e
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at + 1
	k = e
	i = d
c:
	if k == 0 {
		aF = i
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	y = k
	L = i
	N = bX
O:
	if 1073741823 < N {
		l = y
		goto g
	}
	aJ = N + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aJ
	if aJ != 0 {
		l = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	l = y
g:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aK {
		g = l
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	if aL != 0 {
		g = l
		goto d
	}
	aM = l
P:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = aM
d:
	aN = W + -1
	if aN != 0 {
		b = g
		W = aN
		goto D
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		n = g
		goto m
	}
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	z = g
	O = g
	P = aP
Q:
	if 1073741823 < P {
		n = z
		goto m
	}
	aQ = P + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aQ
	if aQ != 0 {
		n = z
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	n = z
m:
	A = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if A == 0 {
		r = n
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		r = n
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		r = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = n
	goto f
o:
	if l2 != 1 {
		goto A
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = t
	p = t
	goto j
p:
	a0 = m.G1
	a1 = Fn9620(m, l3, l1+l2<<2, c+80, c+92, l2, C, a0+58271)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if a1 < 0 {
		goto B
	}
	if l2 != 0 {
		p = j
		goto j
	}
	if j != 0 {
		p = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s + 58271
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = s + 89434
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, s+88888, c+48)
	a = m.M
	goto a
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = D
	goto p
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	y = d
	L = d
	N = K
	goto O
b:
	aI = m.G1
	Fn9467(m, aI+58263, o, aI+2593)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	z = 0
	O = b
	P = bY
	goto Q
v:
	if E != 0 {
		f = E
		goto q
	}
	o = 707
	goto b
E:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[246])))
	ba = m.Env.PyNumber_And(m, b, a9)
	a = m.M
	E = ba
	goto v
F:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X&2 == 0 {
		aa = Z
		goto T
	}
	aa = 1073741824 - Z
T:
	a7 = m.Env.PyLong_FromLong(m, aa&1)
	a = m.M
	E = a7
	goto v
w:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		o = w
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		o = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = w
	goto b
G:
	ab = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ab {
		ac = ab
		goto H
	}
	w = 707
	x = f
	goto w
t:
	w = 708
	x = aF
	goto w
U:
	bW = m.Env.PyNumber_Xor(m, h, aq)
	a = m.M
	k = bW
	i = h
	goto c
h:
	if h != 0 {
		goto V
	}
	o = 708
	goto b
W:
	by = m.Env.PyLong_FromLong(m, int32(uint32(G)>>1))
	a = m.M
	h = by
	goto h
I:
	bp = m.G26
	if af != bp {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H&1 == 0 {
		goto X
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if ak <= 1073741823 {
		goto Y
	}
	g = b
	goto d
k:
	bo = m.Env.PyNumber_Rshift(m, b, u)
	a = m.M
	h = bo
	goto h
J:
	ah = F & 2
	ai = int32(uint32(F) >> 3)
	if ai == 1 {
		goto Z
	}
	if ai != 2 {
		goto aa
	}
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	aW = b3<<30 | b4
	if ah != 0 {
		goto ab
	}
	Q = aW
ac:
	if Q < 0 {
		goto k
	}
	bj = m.Env.PyLong_FromLongLong(m, int64(uint64(Q)>>1))
	a = m.M
	h = bj
	goto h
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ah != 0 {
		goto ad
	}
	G = aj
ae:
	if 0 <= G {
		goto W
	}
	goto k
aa:
	bk = m.G26
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+48))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+48))
	bn = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, b, u)
	a = m.M
	h = bn
	goto h
ab:
	Q = 0 - aW
	goto ac
ad:
	G = 0 - aj
	goto ae
x:
	if 1073741823 < J {
		g = v
		goto d
	}
	ap = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		g = v
		goto d
	}
	aM = v
	goto P
i:
	if q != 0 {
		goto af
	}
	o = 710
	goto b
ag:
	bw = m.Env.PyLong_FromLong(m, int32(uint32(I)>>1))
	a = m.M
	q = bw
	goto i
n:
	bv = m.Env.PyNumber_InPlaceRshift(m, b, u)
	a = m.M
	q = bv
	goto i
X:
	am = H & 2
	an = int32(uint32(H) >> 3)
	if an == 1 {
		goto ah
	}
	if an != 2 {
		goto ai
	}
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	aX = b5<<30 | b6
	if am != 0 {
		goto aj
	}
	R = aX
ak:
	if R < 0 {
		goto n
	}
	bq = m.Env.PyLong_FromLongLong(m, int64(uint64(R)>>1))
	a = m.M
	q = bq
	goto i
Y:
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	v = b
	J = al
	goto x
ah:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if am != 0 {
		goto al
	}
	I = ao
am:
	if 0 <= I {
		goto ag
	}
	goto n
ai:
	br = m.G26
	bs = *(*int32)(unsafe.Add(a, uint32(br)+48))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+48))
	bu = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, b, u)
	a = m.M
	q = bu
	goto i
aj:
	R = 0 - aX
	goto ak
al:
	I = 0 - ao
	goto am
af:
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	v = q
	J = bx
	goto x
V:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bA = m.G26
	bB = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[247])))
	if bz != bA {
		goto U
	}
	e = aq
	d = h
	goto L
l:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bJ)+48))
	if aA == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+56))
	if aB == 0 {
		goto e
	}
	bK = m.G43
	aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	if bK == aC {
		goto an
	}
	k = aC
	i = d
	goto c
y:
	bH = m.G26
	ay = *(*int32)(unsafe.Add(a, uint32(bH)+48))
	if ay == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	if az == 0 {
		goto l
	}
	bI = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	k = bI
	i = d
	goto c
M:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bG&1 == 0 {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax <= 1073741823 {
		goto ao
	}
	l = d
	goto g
N:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(au) {
		goto y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = bE * (1 - au&3)
	if av != 0 {
		goto ap
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw <= 1073741823 {
		goto aq
	}
	l = d
	goto g
ap:
	bF = m.Env.PyLong_FromSsize_t(m, av^as)
	a = m.M
	k = bF
	i = d
	goto c
aq:
	K = aw + 1
	goto u
ao:
	K = ax + 1
	goto u
e:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 94
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bP
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 80
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, bS+89279, c)
	a = m.M
	aF = d
	goto t
an:
	bL = m.G43
	aD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aD {
		goto e
	}
	bM = m.G43
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = aE
	if aE != 0 {
		goto e
	}
	bN = m.G43
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	goto e
}
func Fn9981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, b, ab, bh, y, ac, L, ad, N, ae, O, bi, bj, P, af, Q int32
	var ag, z, bk, bl, bm, R, bn, bo, ah, S, T, ai, bp, aj, ak, U int32
	var i, j, bq, br, bs, bt, al, c, g, am, an, ao, bu, bv, q, ap int32
	var aq, bw, bx, d, ar, as, at, au, av, by, bz, aw, ax, ay, r, bA int32
	var az, bB, V, A, B, C, aA, D, e, s, f, h, bC, bD, aB, bE int32
	var W, aC, X, aD, Y, aE, Z, aF, aG, bF, bG, bH, aH, aI, aJ, E int32
	var k, aK, aL, aM, aN, bI, bJ, F, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aa, t, u, v, aZ, a0, a1, a2, a3, l, n, a4, o int32
	var p, a5, a6, G, a7, a8, H, a9, ba, w, I, bK, bL, bM, J, bb int32
	var bc, K, bd, be, bf, x int32
	var bN int64
	_, _ = bm, bM
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ab = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	bN = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	if l3 == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto n
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto o
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 9380
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 18628
	bk = m.G13
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, z+88888, b)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	bf = m.G1
	Fn9872(m, bf+9353, 165, bf+2403)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 9380
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 18628
	bK = m.G13
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, I+88888, b+32)
	a = m.M
	goto c
G:
	w = i + 2
	goto a
H:
	w = i + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = am + 1
I:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
J:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bv, b+64, int32(-2147483647), ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if q == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, bx, b+64, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if d == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = m.G20
	if av == by {
		goto L
	}
	bz = m.G21
	if av != bz {
		goto M
	}
L:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw <= 1073741823 {
		goto N
	}
	D = 0
	e = d
	s = 0
i:
	f = 0
	h = D
j:
	if s != 0 {
		goto O
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bD = m.G20
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bC != bD {
		goto P
	}
	if aB <= h {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bE+h<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if aC < 1073741824 {
		Y = W
		aE = aC
		goto t
	}
	Z = W
u:
	E = h + 1
	k = Z
Q:
	if f == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	aN = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, bJ, b+64, int32(-2147483645), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if F != 0 {
		goto S
	}
	t = k
	u = 172
	v = e
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		l = t
		n = u
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		l = t
		n = u
		goto b
	}
	a1 = t
	a2 = u
	a3 = v
T:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	l = a1
	n = a2
b:
	a4 = m.G1
	Fn9872(m, a4+9353, n, a4+2403)
	a = m.M
	o = l
	p = 0
x:
	if o == 0 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto l
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		x = p
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		x = p
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		x = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = p
	goto e
y:
	ah = (2 - l2) & 3
	if ah == 0 {
		U = l2
		goto U
	}
	S = l2
	T = b + 56 + l2<<2
	ai = ah
V:
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if bp == 0 {
		w = S
		goto a
	}
	aj = S + 1
	ak = ai + -1
	if ak != 0 {
		S = aj
		T = T + 4
		ai = ak
		goto V
	}
	U = aj
U:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = U
	j = b + 56 + U<<2
W:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if bq == 0 {
		w = i
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if br != 0 {
		goto X
	}
	w = i + 1
	goto a
D:
	R = 0
	bn = m.G1
	bo = Fn9955(m, l3, ac, b+64, R, b+56, l2, y, bn+9380, R)
	a = m.M
	if bo < R {
		goto c
	}
	goto y
n:
	if l2 != 2 {
		goto F
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto f
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = 0
	bi = m.G1
	bj = Fn9955(m, l3, ac, b+64, O, b+56, l2, y, bi+9380, O)
	a = m.M
	if bj < O {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	goto o
X:
	bs = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bs == 0 {
		goto G
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bt == 0 {
		goto H
	}
	al = i + 4
	if al != 2 {
		i = al
		j = j + 16
		goto W
	}
	goto f
s:
	l = 0
	n = 171
	goto b
z:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aY = 171
	aa = 0
	if r == aa {
		l = aa
		n = aY
		goto b
	}
	t = aa
	u = aY
	v = r
	goto w
K:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto s
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	aU = 171
	aV = 0
	if aT != 0 {
		l = aV
		n = aU
		goto b
	}
	a1 = aV
	a2 = aU
	a3 = g
	goto T
B:
	if 1073741823 < V {
		D = A
		e = B
		s = C
		goto i
	}
	aA = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		D = A
		e = B
		s = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	D = A
	e = B
	s = C
	goto i
M:
	r = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if r == 0 {
		goto z
	}
	bA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bA)+112))
	if az == 0 {
		goto z
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	V = bB
	A = -1
	B = r
	C = az
	goto B
N:
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = 0
	V = ax
	A = ay
	B = d
	C = ay
	goto B
g:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		o = f
		p = c
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
	o = f
	p = c
	goto x
O:
	aF = m.T0[s].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aF != 0 {
		E = h
		k = aF
		goto Q
	}
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto g
	}
	bF = m.G37
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = Fn9894(m, aG, bG)
	a = m.M
	if bH != 0 {
		goto ac
	}
	t = f
	u = 171
	v = e
	goto w
t:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
	Z = Y
	goto u
P:
	if aB <= h {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(e+16+h<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		Z = X
		goto u
	}
	Y = X
	aE = aD
	goto t
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		f = k
		h = E
		goto j
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		f = k
		h = E
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	f = k
	h = E
	goto j
}
func Fn10013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a3, b, a4, C, D, R, E, a5, a6, l, w, a7, a8, a9, x int32
	var S, j, ba, T, bb, U, bc, y, bd, be, bf, V, W, bg, d, X int32
	var bh, Y, bi, Z, bj, bk, o, bl, bm, n, aa, ab, ac, ad, ae, af int32
	var bn, ag, bo, ah, bp, bq, c, ai, br, bs, bt, aj, F, ak, al, am int32
	var an, bu, bv, bw, bx, by, ao, G, bz, ap, H, aq, ar, as, at, bA int32
	var q, I, J, z, au, e, av, bB, K, bC, r, aw, ax, bD, bE, bF int32
	var ay, az, L, aA, f, bG, aB, bH, aC, bI, bJ, g, A, aD, bK, bL int32
	var N, O, aE, aF, aG, aH, s, p, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, h, i, aU, t, u, aV, aW, aX, aY, k, B, aZ int32
	var a0, a1, v int32
	var bM, bN, bO, a2, P int64
	_, _ = a9, bf
	Q = 0
	a3 = m.G0
	b = a3 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	a4 = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	if l3 == Q {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 37461
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 89434
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, y+88888, b)
	a = m.M
b:
	a1 = m.G1
	Fn9872(m, a1+37442, 413, a1+2403)
	a = m.M
	v = 0
d:
	m.G0 = b + 64
	return v
n:
	if d == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
A:
	bh = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[256])))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if Z == 0 {
		goto B
	}
	bj = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, j, Y)
	a = m.M
	o = bj
C:
	if o == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	n = m.Env.PyObject_VectorcallMethod(m, bm, b+56, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if n == 0 {
		goto c
	}
	bn = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[258])))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ah == 0 {
		goto E
	}
	bp = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, ag)
	a = m.M
	c = bp
F:
	ai = 418
	if c != 0 {
		goto G
	}
	h = 0
	i = ai
a:
	aU = m.G1
	Fn9872(m, aU+37442, i, aU+2403)
	a = m.M
	t = h
	u = 0
H:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto r
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if t == 0 {
		k = u
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		k = u
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		k = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = u
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		v = k
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		v = k
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		v = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = k
	goto d
I:
	bg = m.Env.PyObject_GetAttr(m, j, T)
	a = m.M
	d = bg
	goto n
J:
	if l == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	ba = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[255])))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if U == 0 {
		goto I
	}
	bc = m.T0[U].(func(*base.Module, int32, int32) int32)(m, j, T)
	a = m.M
	d = bc
	goto n
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	j = x
	goto h
m:
	E = 0
	a5 = m.G1
	a6 = Fn9955(m, l3, l1+l2<<2, b+56, E, b+52, l2, C, a5+37461, E)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 < E {
		goto J
	}
	if l2 != 0 {
		j = l
		goto h
	}
	if l != 0 {
		j = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 37461
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 89434
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, w+88888, b+32)
	a = m.M
	goto b
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto m
s:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	h = aS
	i = aT
	goto a
i:
	bG = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[259])))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aC == 0 {
		goto M
	}
	bI = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, f, aB)
	a = m.M
	g = bI
N:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto O
	}
	if 1073741823 < A {
		goto t
	}
	aD = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bL = m.G28
	if bK == bL {
		goto P
	}
	s = g
	p = 0
	aI = b + 60
	aJ = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	aK = Fn9866(m, s, aI, aJ)
	a = m.M
	if p == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if aK == 0 {
		goto R
	}
	t = e
	u = aK
	goto H
S:
	if 1073741823 < I {
		h = 0
		i = ai
		goto a
	}
	az = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	L = 0
	aA = 418
	if az == L {
		aR = c
		aS = L
		aT = aA
		goto s
	}
	h = L
	i = aA
	goto a
f:
	av = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[260])))
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[261])))
	bC = *(*int32)(unsafe.Add(a, uint32(K)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bB, K, bC)
	a = m.M
	if r == 0 {
		goto T
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		f = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
	f = r
	goto i
v:
	if 1073741823 < J {
		e = z
		goto f
	}
	au = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		e = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = z
	goto f
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 0 {
		goto S
	}
	J = I
	z = q
	goto v
U:
	bA = m.Env.PyLong_FromLong(m, int32(uint32(G)>>16))
	a = m.M
	q = bA
	goto g
c:
	at = m.G1
	Fn9872(m, at+37442, 417, at+2403)
	a = m.M
	k = 0
	goto e
B:
	bk = m.Env.PyObject_GetAttr(m, j, Y)
	a = m.M
	o = bk
	goto C
D:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto c
	}
	H = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		ar = H
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq
V:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
E:
	bq = m.Env.PyObject_GetAttr(m, n, ag)
	a = m.M
	c = bq
	goto F
G:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = m.G26
	bt = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[262])))
	if br != bs {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F&1 == 0 {
		goto W
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak <= 1073741823 {
		goto X
	}
	e = c
	goto f
k:
	bz = m.Env.PyNumber_Rshift(m, c, aj)
	a = m.M
	q = bz
	goto g
W:
	am = F & 2
	an = int32(uint32(F) >> 3)
	if an == 1 {
		goto Y
	}
	if an != 2 {
		goto Z
	}
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	a2 = bN<<30 | bO
	if am != 0 {
		goto aa
	}
	P = a2
ab:
	if P < 0 {
		goto k
	}
	bu = m.Env.PyLong_FromLongLong(m, int64(uint64(P)>>16))
	a = m.M
	q = bu
	goto g
X:
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	J = al
	z = c
	goto v
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am != 0 {
		goto ac
	}
	G = ao
ad:
	if 0 <= G {
		goto U
	}
	goto k
Z:
	bv = m.G26
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+48))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+48))
	by = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	q = by
	goto g
aa:
	P = 0 - a2
	goto ab
ac:
	G = 0 - ao
	goto ad
T:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto w
	}
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, ax, bE)
	a = m.M
	if bF != 0 {
		goto ae
	}
	h = e
	i = 419
	goto a
w:
	ay = Fn9879(m, K)
	a = m.M
	if ay != 0 {
		f = ay
		goto i
	}
	h = e
	i = 419
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
M:
	bJ = m.Env.PyObject_GetAttr(m, f, aB)
	a = m.M
	g = bJ
	goto N
O:
	if A <= 1073741823 {
		goto af
	}
	h = e
	i = 419
	goto a
P:
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aE + 1
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aF + 1
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	s = N
	p = O
	aI = b + 56
	aJ = 2
	goto Q
R:
	h = e
	i = 419
	goto a
af:
	aP = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	aQ = 419
	if aP != 0 {
		h = e
		i = aQ
		goto a
	}
	aR = f
	aS = e
	aT = aQ
	goto s
}
