//go:build !arm64 && !amd64

package p107

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p106"
	"unsafe"
)

func Fn1302(m *base.Module, l0 int32) float64 {
	b := m.M
	var a, c, d int32
	var e float64
	a = m.Env.PyFloat_FromString(m, l0)
	b = m.M
	if a != 0 {
		e = *(*float64)(unsafe.Add(b, uint32(a)+8))
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return float64(-1)
}
func Fn1444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a3, b, S, s, T, B, U, C, V, D, W, a4, a5, E, X int32
	var F, Y, G, Z, t, a6, a7, a8, a9, ba, aa, ab, H, I, bb, J int32
	var K, g, h, bc, bd, be, bf, ac, ad, bg, bh, bi, bj, L, bk, k int32
	var ae, af, bl, bm, bn, ag, d, ah, bo, N, bp, l, ai, aj, bq, br int32
	var bs, ak, i, bt, bu, O, P, al, am, an, ao, n, ap, j, aq, c int32
	var ar, as, at, au, av, aw, ax, ay, e, bv, f, az, bw, bx, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, Q, aK, aL, aM, o, aN, aO, aP int32
	var p, u, aQ, aR, v, aS, aT, w, aU, aV, q, x, by, bz, bA, y int32
	var aW, aX, z, aY, aZ, A, a0, a1, a2, r int32
	var bB, bC int64
	_, _ = a8, bA
	R = 0
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	S = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	if l3 == R {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto n
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 45282
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 20997
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, t+99579, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a2 = m.G1
	Fn1341(m, a2+45263, 65, a2+2240)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 45282
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 20997
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, x+99579, b+32)
	a = m.M
	goto c
E:
	q = h + 2
	goto b
F:
	q = h + 3
	goto b
G:
	q = l2 + I
	goto b
f:
	ad = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bj = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[2])))
	L = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3])))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bj, L, bk)
	a = m.M
	if k == 0 {
		goto H
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		d = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ae + 1
	d = k
q:
	ah = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	N = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4])))
	bp = *(*int32)(unsafe.Add(a, uint32(N)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bo, N, bp)
	a = m.M
	if l == 0 {
		goto I
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		i = l
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
	i = l
r:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = m.G23
	if bt == bu {
		goto J
	}
	n = d
	ap = b + 84
	j = 0
	aq = -2147483646
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	c = Fn1347(m, n, ap, aq)
	a = m.M
	if j == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if c == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
L:
	ay = 0
	e = m.Env.PySet_New(m, ay)
	a = m.M
	if e == ay {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bv = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[5])))
	if f == 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
M:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[6])))
	aA = m.Env.PyObject_VectorcallMethod(m, bx, b+80, int32(-2147483645), f)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if aA == 0 {
		goto a
	}
	p = aA
N:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		r = p
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		r = p
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = p
	goto e
z:
	aa = 3
	ab = l2 & aa
	if ab == aa {
		K = l2
		goto O
	}
	H = b + 64 + l2<<2
	I = 0
P:
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if bb == 0 {
		goto G
	}
	J = I + 1
	if ab^J != 3 {
		H = H + 4
		I = J
		goto P
	}
	K = l2 + J
O:
	if uint32(l2) < 3 {
		goto f
	}
	g = b + 64 + K<<2
	h = K
Q:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		q = h
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bd != 0 {
		goto R
	}
	q = h + 1
	goto b
B:
	a9 = m.G1
	ba = Fn1439(m, l3, T, b+80, b+64, l2, s, a9+45282)
	a = m.M
	if ba < 0 {
		goto c
	}
	goto z
n:
	if l2 != 3 {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto f
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	a4 = m.G1
	a5 = Fn1439(m, l3, T, b+80, b+64, l2, s, a4+45282)
	a = m.M
	if a5 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto z
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	goto o
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	goto p
R:
	be = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bf == 0 {
		goto F
	}
	ac = h + 4
	if ac != 3 {
		g = g + 16
		h = ac
		goto Q
	}
	goto f
a:
	aP = m.G1
	Fn1341(m, aP+45263, 70, aP+2240)
	a = m.M
	p = 0
	goto N
H:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto Y
	}
	bl = m.G18
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, af, bm)
	a = m.M
	if bn == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	ag = Fn1353(m, L)
	a = m.M
	if ag == 0 {
		goto a
	}
	d = ag
	goto q
l:
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
I:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto Z
	}
	bq = m.G18
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, aj, br)
	a = m.M
	if bs == 0 {
		o = d
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ak = Fn1353(m, N)
	a = m.M
	if ak == 0 {
		o = d
		goto l
	}
	i = ak
	goto r
J:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
aa:
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
ab:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto A
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	n = O
	ap = b + 80
	j = P
	aq = 3
	goto K
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto m
	}
	Q = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		aL = Q
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK
ac:
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if e == 0 {
		goto a
	}
	o = e
	goto l
}
func Fn1445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a4, b, S, s, T, B, U, C, V, D, W, a5, a6, E, X int32
	var F, Y, G, Z, t, a7, a8, a9, ba, bb, aa, ab, H, I, bc, J int32
	var K, g, h, bd, be, bf, bg, ac, ad, bh, bi, bj, bk, L, bl, k int32
	var ae, af, bm, bn, bo, ag, d, ah, bp, N, bq, l, ai, aj, br, bs int32
	var bt, ak, i, bu, bv, O, P, al, am, an, ao, n, ap, j, aq, c int32
	var ar, as, at, au, av, aw, ax, ay, e, az, bw, f, aA, bx, by, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, Q, aL, aM, aN, o, aO, aP int32
	var aQ, p, u, aR, aS, v, aT, aU, w, aV, aW, q, x, bz, bA, bB int32
	var y, aX, aY, z, aZ, a0, A, a1, a2, a3, r int32
	var bC, bD int64
	_, _ = a9, bB
	R = 0
	a4 = m.G0
	b = a4 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	S = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	if l3 == R {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto n
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 45282
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 20997
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, t+99579, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a3 = m.G1
	Fn1341(m, a3+45263, 74, a3+2240)
	a = m.M
	r = 0
e:
	m.G0 = b + 112
	return r
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 45282
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 20997
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, x+99579, b+32)
	a = m.M
	goto c
E:
	q = h + 2
	goto b
F:
	q = h + 3
	goto b
G:
	q = l2 + I
	goto b
f:
	ad = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bk = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[2])))
	L = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3])))
	bl = *(*int32)(unsafe.Add(a, uint32(L)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bk, L, bl)
	a = m.M
	if k == 0 {
		goto H
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		d = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ae + 1
	d = k
q:
	ah = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	N = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4])))
	bq = *(*int32)(unsafe.Add(a, uint32(N)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bp, N, bq)
	a = m.M
	if l == 0 {
		goto I
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		i = l
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
	i = l
r:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = m.G23
	if bu == bv {
		goto J
	}
	n = d
	ap = b + 84
	j = 0
	aq = -2147483646
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	c = Fn1347(m, n, ap, aq)
	a = m.M
	if j == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if c == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
L:
	ay = 0
	e = m.Env.PySet_New(m, ay)
	a = m.M
	if e == ay {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	az = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	f = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[8])))
	if f == 0 {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aA + 1
M:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[6])))
	aB = m.Env.PyObject_VectorcallMethod(m, by, b+80, int32(-2147483645), f)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if aB == 0 {
		goto a
	}
	p = aB
N:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		r = p
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		r = p
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = p
	goto e
z:
	aa = 3
	ab = l2 & aa
	if ab == aa {
		K = l2
		goto O
	}
	H = b + 64 + l2<<2
	I = 0
P:
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if bc == 0 {
		goto G
	}
	J = I + 1
	if ab^J != 3 {
		H = H + 4
		I = J
		goto P
	}
	K = l2 + J
O:
	if uint32(l2) < 3 {
		goto f
	}
	g = b + 64 + K<<2
	h = K
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if bd == 0 {
		q = h
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if be != 0 {
		goto R
	}
	q = h + 1
	goto b
B:
	ba = m.G1
	bb = Fn1439(m, l3, T, b+80, b+64, l2, s, ba+45282)
	a = m.M
	if bb < 0 {
		goto c
	}
	goto z
n:
	if l2 != 3 {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto f
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	a5 = m.G1
	a6 = Fn1439(m, l3, T, b+80, b+64, l2, s, a5+45282)
	a = m.M
	if a6 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto z
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	goto o
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	goto p
R:
	bf = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bf == 0 {
		goto E
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bg == 0 {
		goto F
	}
	ac = h + 4
	if ac != 3 {
		g = g + 16
		h = ac
		goto Q
	}
	goto f
a:
	aQ = m.G1
	Fn1341(m, aQ+45263, 77, aQ+2240)
	a = m.M
	p = 0
	goto N
H:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto Y
	}
	bm = m.G18
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, af, bn)
	a = m.M
	if bo == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	ag = Fn1353(m, L)
	a = m.M
	if ag == 0 {
		goto a
	}
	d = ag
	goto q
l:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
I:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto Z
	}
	br = m.G18
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, aj, bs)
	a = m.M
	if bt == 0 {
		o = d
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ak = Fn1353(m, N)
	a = m.M
	if ak == 0 {
		o = d
		goto l
	}
	i = ak
	goto r
J:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
aa:
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
ab:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto A
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	n = O
	ap = b + 80
	j = P
	aq = 3
	goto K
u:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto m
	}
	Q = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		aM = Q
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if e == 0 {
		goto a
	}
	o = e
	goto l
}
func Fn1729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bP, b, c, bQ, bR, bS, bT, bU, k, au, bV, bW, bX, E, bY, bZ int32
	var av, aw, F, b0, ax, G, H, ad, ay, az, b1, ae, h, l, b2, aA int32
	var b3, af, aB, ag, aC, aD, ah, ai, s, aE, aj, aF, aG, b4, b5, b6 int32
	var t, aH, aI, aJ, aK, aL, d, g, aM, aN, aO, b7, b8, aP, aQ, I int32
	var aR, b9, aS, ak, aT, aU, u, ca, cb, cc, cd, al, aV, aW, ce, cf int32
	var cg, J, aX, am, aY, an, aZ, a0, v, w, a1, a2, f, a3, a4, ch int32
	var ao, n, x, a5, ci, cj, a6, a7, a8, a9, ba, y, z, K, bb, bc int32
	var L, bd, be, i, ck, cl, bf, ap, cm, bg, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, e, aq, bh, bi, bj, cz, cA, N, cB, cC int32
	var cD, bk, j, cE, cF, bl, cG, cH, bm, bn, bo, bp, bq, O, br, bs int32
	var bt, bu, P, Q, bv, bw, bx, by, bz, cI, bA, bB, cJ, cK, cL, R int32
	var bC, bD, ar, A, B, C, D, S, T, U, V, W, X, Y, Z, aa int32
	var ab, bE, bF, o, p, q, r, bG, bH, bI, bJ, bK, bL, bM, bN, as int32
	var cM, bO, ac, at int32
	_, _, _, _ = bX, cd, cg, cL
	bP = m.G0
	b = bP - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bQ {
	case 0:
		goto J
	case 1:
		goto K
	default:
		at = 0
	}
r:
	m.G0 = b + 80
	return at
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1548(m, l0)
	a = m.M
	at = ac
	goto r
a:
	as = 0
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cM == as {
		ac = as
		goto c
	}
	bO = m.G1
	Fn1719(m)
	a = m.M
	Fn1535(m, bO+25400, 389, bO+1545)
	a = m.M
	ac = as
	goto c
d:
	if p == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if o == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if r == 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
s:
	bE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bE {
		o = X
		p = Y
		q = aa
		r = ab
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bF
	if bF != 0 {
		o = X
		p = Y
		q = aa
		r = ab
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	o = X
	p = Y
	q = aa
	r = ab
	goto d
m:
	if U == 0 {
		o = S
		p = T
		q = V
		r = W
		goto d
	}
	X = S
	Y = T
	Z = U
	aa = V
	ab = W
	goto s
b:
	S = A
	T = 0
	U = B
	V = C
	W = D
	goto m
t:
	ar = 0
	A = ar
	B = bD
	C = ar
	D = ar
	goto b
e:
	bC = 0
	S = bC
	T = d
	U = g
	V = bC
	W = R
	goto m
u:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto v
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	cI = Fn1680(m)
	a = m.M
	if cI != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bx
	bA = m.G1
	if n != 0 {
		goto M
	}
	bB = 20997
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA + bB
	cJ = m.G26
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, bA+42843, b+48)
	a = m.M
L:
	A = 0
	B = g
	C = n
	D = 0
	goto b
w:
	A = e
	B = g
	C = 0
	D = aq
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bv {
		goto n
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bw
	if bw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	at = P
	goto r
O:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = m.Env.PyObject_Repr(m, cA)
	a = m.M
	if N == 0 {
		goto w
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[9])))
	cC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cD = m.G14
	if cC == cD {
		j = N
		goto P
	}
	bk = Fn1730(m, N, cB)
	a = m.M
	if bk == 0 {
		goto w
	}
	j = bk
P:
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	cG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bn = 25
	bo = 31
	bp = 2
	bq = 7
	O = Fn1677(m, b+68, 3, cG+cH+1, bm<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bm)>>(uint(bp)%32))&bq|(bl<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bl)>>(uint(bp)%32))&bq))
	a = m.M
	if O == 0 {
		A = e
		B = g
		C = j
		D = aq
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto x
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		P = O
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		P = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	P = O
	goto f
y:
	bj = 0
	A = bj
	B = bh
	C = bj
	D = bi
	goto b
z:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = m.G32
	if aO == b7 {
		goto Q
	}
	b8 = m.G31
	if aO != b8 {
		goto R
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aP != 2 {
		u = aP
		goto A
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		aS = aQ
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aR + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = b9
S:
	ak = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aT <= 1073741823 {
		an = ak
		aZ = I
		a0 = aT
		goto B
	}
	v = ak
	w = I
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		y = v
		z = w
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 == 0 {
		a8 = v
		a9 = d
		ba = w
		goto D
	}
	y = v
	z = w
g:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	if K == 0 {
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	if L == 0 {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bd {
		goto p
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = be
	if be != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = m.G5
	if i != ck {
		goto T
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bf = m.Env.PyObject_Repr(m, cl)
	a = m.M
	if bf == 0 {
		bD = g
		goto t
	}
	P = bf
	goto f
h:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto E
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		ac = aJ
		goto c
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	ac = aL
	goto c
F:
	aF = m.T0[aj].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aF != 0 {
		d = aF
		g = s
		aM = aE
		aN = aj
		goto z
	}
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		t = s
		goto h
	}
	b4 = m.G27
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = Fn1560(m, aG, b5)
	a = m.M
	if b6 == 0 {
		bD = s
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	t = s
	goto h
q:
	b2 = m.G31
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ae != b2 {
		goto U
	}
	if aA <= l {
		t = h
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	af = *(*int32)(unsafe.Add(a, uint32(b3+l<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(af)))
	if aB < 1073741824 {
		aD = aB
		ah = af
		goto G
	}
	ai = af
H:
	d = ai
	g = h
	aM = l + 1
	aN = 0
	goto z
K:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad
	if l2 == ad {
		bh = H
		bi = ad
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if az != 0 {
		s = H
		aE = ay
		aj = az
		goto F
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ae = b1
	h = H
	l = ay
	goto q
J:
	bR = m.G5
	if l2 == bR {
		goto V
	}
	if l2 == 0 {
		goto a
	}
	bS = m.G1
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	m.Env.PyErr_SetString(m, bU, bS+25810)
	a = m.M
	goto a
V:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		au = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = au + 93017
		bV = m.G39
		bW = *(*int32)(unsafe.Add(a, uint32(bV)))
		bX = m.Env.PyErr_Format(m, bW, au+7102, b)
		a = m.M
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bY = m.G31
	if E == bY {
		goto W
	}
	bZ = m.G32
	if E != bZ {
		goto X
	}
W:
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		ae = E
		h = k
		l = av
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aw + 1
	ae = E
	h = k
	l = av
	goto q
X:
	F = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if F == 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	if ax != 0 {
		s = F
		aE = -1
		aj = ax
		goto F
	}
	G = 0
	X = G
	Y = G
	Z = F
	aa = G
	ab = G
	goto s
G:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aD + 1
	ai = ah
	goto H
U:
	if aA <= l {
		t = h
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h+l<<2+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aC {
		ai = ag
		goto H
	}
	aD = aC
	ah = ag
	goto G
D:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	y = a8
	z = ba
	goto g
R:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto Y
	}
	R = 0
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(an))) = a0 + 1
	v = an
	w = aZ
	goto C
Z:
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aX {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aX + 1
aa:
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741824 <= aY {
		v = am
		w = J
		goto C
	}
	an = am
	aZ = J
	a0 = aY
	goto B
A:
	if u < 3 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	ca = m.G1
	cb = m.G26
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, ca+99663, b+16)
	a = m.M
	R = 0
	goto e
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU == 2 {
		goto Z
	}
	u = aU
	goto A
ab:
	al = 0
	if u < al {
		R = al
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	aV = m.G1
	if u == 1 {
		goto ac
	}
	aW = 20997
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV + aW
	ce = m.G26
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, aV+42843, b+32)
	a = m.M
	R = al
	goto e
ac:
	aW = 100125
	goto ad
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(ch)+112))
	n = m.T0[ao].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if n == 0 {
		bx = 0
		goto u
	}
	x = m.T0[ao].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if x == 0 {
		bx = 1
		goto u
	}
	a5 = 0
	ci = m.T0[ao].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cj = Fn1674(m, ci)
	a = m.M
	if cj < a5 {
		S = x
		T = a5
		U = g
		V = n
		W = f
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		y = x
		z = n
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		y = x
		z = n
		goto g
	}
	a8 = x
	a9 = f
	ba = n
	goto D
T:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cm = m.G14
	if ap != cm {
		goto ae
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		e = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bg + 1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = cn
i:
	aq = 0
	if e != 0 {
		goto O
	}
	bh = g
	bi = aq
	goto y
ae:
	co = m.G12
	if ap == co {
		cp = m.G12
		cq = *(*int32)(unsafe.Add(a, uint32(cp)+44))
		cr = m.T0[cq].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		e = cr
		goto i
	}
	cs = m.G34
	if ap == cs {
		ct = m.G34
		cu = *(*int32)(unsafe.Add(a, uint32(ct)+44))
		cv = m.T0[cu].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		e = cv
		goto i
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[9])))
	cy = m.Env.PyObject_Format(m, i, cx)
	a = m.M
	e = cy
	goto i
M:
	bB = 100125
	goto N
}
func Fn1997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, bb, b, bc, F, G, V, bd, be, j, x, bf, bg, bh, y, W int32
	var e, X, bi, H, bj, p, Y, z, bk, bl, bm, Z, aa, ab, bn, bo int32
	var bp, ac, ad, k, ae, af, ag, ah, ai, bq, I, br, q, aj, ak, bs int32
	var bt, bu, al, f, bv, bw, J, K, am, an, ao, ap, r, aq, n, ar int32
	var d, as, at, au, av, bx, by, bz, bA, aw, ax, ay, az, aA, bB, L int32
	var bC, s, aB, aC, bD, bE, bF, aD, A, bG, bH, g, bI, aE, bJ, aF int32
	var bK, bL, h, B, aG, bM, bN, N, O, aH, aI, aJ, aK, t, aL, P int32
	var aM, u, aN, aO, aP, aQ, aR, aS, aT, aU, i, bO, bP, Q, R, aV int32
	var aW, aX, aY, o, v, aZ, a0, a1, a2, a3, a4, a5, C, D, a6, a7 int32
	var S, T, c, a8, l, E, a9, ba, w int32
	var bQ int64
	_, _ = bh, bm
	U = 0
	bb = m.G0
	b = bb - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	bc = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	if l3 == U {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 28129
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 100125
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, z+99579, b)
	a = m.M
b:
	ad = m.G1
	Fn1806(m, ad+28106, 298, ad+1136)
	a = m.M
	w = 0
c:
	m.G0 = b + 64
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		w = l
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		w = l
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		w = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	w = l
	goto c
a:
	a8 = m.G1
	Fn1806(m, a8+28106, c, a8+1136)
	a = m.M
	l = 0
	goto d
e:
	ae = m.Env.PyObject_IsInstance(m, e, k)
	a = m.M
	if ae != -1 {
		goto C
	}
	C = k
	D = 299
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		c = D
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		c = D
		goto a
	}
	S = C
	T = D
k:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = T
	goto a
E:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto l
	}
	bn = m.G18
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ab, bo)
	a = m.M
	if bp != 0 {
		goto F
	}
	c = 299
	goto a
G:
	if j == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	X = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[12])))
	H = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[13])))
	bj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bi, H, bj)
	a = m.M
	if p == 0 {
		goto E
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		k = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
	k = p
	goto e
i:
	if l2 != 1 {
		goto B
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	e = y
	goto f
j:
	bd = m.G1
	be = Fn1933(m, l3, l1+l2<<2, b+56, b+52, l2, F, bd+28129)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if be < 0 {
		goto G
	}
	if l2 != 0 {
		e = j
		goto f
	}
	if j != 0 {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 28129
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 100125
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, x+99579, b+32)
	a = m.M
	goto b
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto j
l:
	ac = Fn1809(m, H)
	a = m.M
	if ac != 0 {
		k = ac
		goto e
	}
	c = 299
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
C:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if ae == 0 {
		goto J
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		l = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + 1
	l = e
	goto d
J:
	ai = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[12])))
	I = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[14])))
	br = *(*int32)(unsafe.Add(a, uint32(I)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bq, I, br)
	a = m.M
	if q == 0 {
		goto K
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		f = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
	f = q
n:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bw = m.G23
	if bv == bw {
		goto L
	}
	r = f
	aq = b + 60
	n = 0
	ar = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	d = Fn1802(m, r, aq, ar)
	a = m.M
	if n == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if d != 0 {
		goto N
	}
	c = 301
	goto a
K:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto p
	}
	bs = m.G18
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ak, bt)
	a = m.M
	if bu != 0 {
		goto O
	}
	c = 301
	goto a
p:
	al = Fn1809(m, I)
	a = m.M
	if al != 0 {
		f = al
		goto n
	}
	c = 301
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
L:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
P:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = an + 1
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	r = J
	aq = b + 56
	n = K
	ar = 2
	goto M
N:
	bx = m.G9
	if d == bx {
		goto r
	}
	by = m.G10
	if d == by {
		goto r
	}
	bz = m.G5
	if d != bz {
		goto R
	}
r:
	bA = m.G9
	ax = base.B2i32(d == bA)
S:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if ax == 0 {
		goto T
	}
	aA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[12])))
	L = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[13])))
	bC = *(*int32)(unsafe.Add(a, uint32(L)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bB, L, bC)
	a = m.M
	if s == 0 {
		goto U
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		i = s
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aB + 1
	i = s
t:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bP = m.G23
	if bO == bP {
		goto V
	}
	o = 0
	v = i
	aZ = b + 60
	a0 = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	a1 = Fn1802(m, v, aZ, a0)
	a = m.M
	if o == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto u
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if a1 != 0 {
		l = a1
		goto d
	}
	c = 302
	goto a
R:
	aw = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto S
	}
	C = d
	D = 301
	goto D
T:
	A = 304
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[15])))
	g = Fn1799(m, bH)
	a = m.M
	if g == 0 {
		c = A
		goto a
	}
	bI = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[16])))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aF == 0 {
		goto X
	}
	bK = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, g, aE)
	a = m.M
	h = bK
Y:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto Z
	}
	if 1073741823 < B {
		goto v
	}
	aG = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	bM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bN = m.G23
	if bM == bN {
		goto aa
	}
	t = h
	aL = b + 60
	P = 0
	aM = -2147483648
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	u = Fn1802(m, t, aL, aM)
	a = m.M
	Fn1782(m, P)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if u == 0 {
		c = A
		goto a
	}
	aP = 0
	Fn1843(m, u, aP, aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		c = A
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	aS = 304
	if aR == 0 {
		S = u
		T = aS
		goto k
	}
	c = aS
	goto a
U:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto x
	}
	bD = m.G18
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aC, bE)
	a = m.M
	if bF != 0 {
		goto ac
	}
	c = 302
	goto a
x:
	aD = Fn1809(m, L)
	a = m.M
	if aD != 0 {
		i = aD
		goto t
	}
	c = 302
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
X:
	bL = m.Env.PyObject_GetAttr(m, g, aE)
	a = m.M
	h = bL
	goto Y
Z:
	if 1073741823 < B {
		c = A
		goto a
	}
	aT = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	aU = 304
	if aT != 0 {
		c = aU
		goto a
	}
	S = g
	T = aU
	goto k
aa:
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aH + 1
ad:
	aI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aI + 1
ae:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	t = N
	aL = b + 56
	P = O
	aM = 1
	goto ab
V:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aV {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aV + 1
af:
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aW {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aW + 1
ag:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto z
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	o = R
	v = Q
	aZ = b + 56
	a0 = 2
	goto W
}
func Fn2507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, b, i, be, q, r, l, bf, bg, S, bh, T, bi, U, s, V int32
	var bj, W, bk, X, t, Y, bl, Z, bm, aa, u, ab, bn, ac, bo, ad int32
	var v, ae, bp, af, bq, ag, w, ah, br, ai, bs, aj, x, ak, bt, al int32
	var bu, am, y, an, bv, ao, bw, ap, z, aq, bx, ar, by, as, A, at int32
	var bz, au, bA, av, bB, c, bC, aw, bD, ax, bE, ay, bF, az, bG, aA int32
	var bH, aB, bI, aC, bJ, aD, bK, aE, bL, d, aF, n, bM, bN, bO, B int32
	var C, o, aG, aH, aI, aJ, D, E, F, G, H, I, J, K, L, N int32
	var aK, bP, O, bQ, j, aL, aM, bR, bS, bT, aN, f, bU, bV, P, Q int32
	var aO, aP, aQ, aR, e, g, aS, aT, aU, bW, h, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, R, p, a9, ba, bb, bc int32
	var k, bX, bY, bZ, b0, b1 int64
	_ = bO
	bd = m.G0
	b = bd - 128
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	i = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	bX = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	if l3 == 0 {
		goto g
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < q {
		B = q
		goto b
	}
	if r == 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	l = 0
	bf = m.G1
	bg = Fn2467(m, l3, l1+l2<<2, b+80, l, b+32, l, r, bf+67111, l)
	a = m.M
	if bg < l {
		B = q
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if S != 0 {
		s = S
		goto o
	}
	bh = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < T {
		goto p
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = T + 1
p:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	s = U
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if V != 0 {
		t = V
		goto q
	}
	bj = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < W {
		goto r
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = W + 1
r:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	t = X
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Y != 0 {
		u = Y
		goto s
	}
	bl = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Z {
		goto t
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = Z + 1
t:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	u = aa
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ab != 0 {
		v = ab
		goto u
	}
	bn = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ac {
		goto v
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ac + 1
v:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	v = ad
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ae != 0 {
		w = ae
		goto w
	}
	bp = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < af {
		goto x
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = af + 1
x:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	w = ag
w:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah != 0 {
		x = ah
		goto y
	}
	br = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ai {
		goto z
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ai + 1
z:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	x = aj
y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak != 0 {
		y = ak
		goto A
	}
	bt = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < al {
		goto B
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = al + 1
B:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	y = am
A:
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an != 0 {
		z = an
		goto C
	}
	bv = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ao {
		goto D
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ao + 1
D:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	z = ap
C:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq != 0 {
		A = aq
		goto E
	}
	bx = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ar {
		goto F
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ar + 1
F:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	A = as
E:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at != 0 {
		D = t
		E = at
		F = s
		G = u
		H = v
		I = w
		J = x
		K = y
		L = z
		N = A
		goto i
	}
	bz = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < au {
		goto G
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = au + 1
G:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	D = t
	E = av
	F = s
	G = u
	H = v
	I = w
	J = x
	K = y
	L = z
	N = A
i:
	aK = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[23])))
	O = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[24])))
	bQ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bP, O, bQ)
	a = m.M
	if j == 0 {
		goto H
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		f = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aL + 1
	f = j
j:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = m.G23
	if bU == bV {
		goto I
	}
	e = 0
	g = f
	aS = b + 80 | 4
	aT = -2147483648
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	aU = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	h = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[26])))
	if h == 0 {
		goto K
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aV + 1
L:
	aW = m.Env.PyObject_Vectorcall(m, g, aS, aT, h)
	a = m.M
	if e == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if aW == 0 {
		goto a
	}
	a8 = aW
M:
	R = 0
N:
	p = *(*int32)(unsafe.Add(a, uint32(b+32+R)))
	if p == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	bb = R + 4
	if bb != 40 {
		R = bb
		goto N
	}
	bc = a8
O:
	m.G0 = b + 128
	return bc
b:
	C = B
P:
	o = *(*int32)(unsafe.Add(a, uint32(b+32+C)))
	if o == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	aI = C + 4
	if aI != 40 {
		C = aI
		goto P
	}
	aJ = m.G1
	Fn2362(m, aJ+67085, 718, aJ+2486)
	a = m.M
	bc = 0
	goto O
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 67111
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, n+99579, b)
	a = m.M
	B = aF
	goto b
g:
	if l2 != 0 {
		goto h
	}
	bB = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(bB)))
	if c < 1073741824 {
		goto Q
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC
R:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bD
S:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
T:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
U:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bG
V:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
W:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bI
X:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
Y:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bK
m:
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	D = d
	E = d
	F = d
	G = d
	H = d
	I = d
	J = d
	K = d
	L = d
	N = d
	goto i
Z:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = c + 9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	if c == 1073741815 {
		goto m
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = c + 10
	goto m
aa:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	if c < 1073741816 {
		goto Z
	}
	goto Y
ab:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	if c != 1073741817 {
		goto aa
	}
	goto X
ac:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	if c < 1073741818 {
		goto ab
	}
	goto W
ad:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	if c != 1073741819 {
		goto ac
	}
	goto V
ae:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	if c < 1073741820 {
		goto ad
	}
	goto U
af:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	if c != 1073741821 {
		goto ae
	}
	goto T
ag:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	if c < 1073741822 {
		goto af
	}
	goto S
Q:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	if c != 1073741823 {
		goto ag
	}
	goto R
a:
	a7 = m.G1
	Fn2362(m, a7+67085, 754, a7+2486)
	a = m.M
	a8 = 0
	goto M
H:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ah
	}
	bR = m.G18
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aM, bS)
	a = m.M
	if bT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aN = Fn2378(m, O)
	a = m.M
	if aN == 0 {
		goto a
	}
	f = aN
	goto j
I:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aO {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aO + 1
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aP {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aP + 1
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	e = Q
	g = P
	aS = b + 80
	aT = 1
	goto J
K:
	if e == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
}
func Fn2513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, b, i, be, q, r, l, bf, bg, S, bh, T, bi, U, s, V int32
	var bj, W, bk, X, t, Y, bl, Z, bm, aa, u, ab, bn, ac, bo, ad int32
	var v, ae, bp, af, bq, ag, w, ah, br, ai, bs, aj, x, ak, bt, al int32
	var bu, am, y, an, bv, ao, bw, ap, z, aq, bx, ar, by, as, A, at int32
	var bz, au, bA, av, bB, c, bC, aw, bD, ax, bE, ay, bF, az, bG, aA int32
	var bH, aB, bI, aC, bJ, aD, bK, aE, bL, d, aF, n, bM, bN, bO, B int32
	var C, o, aG, aH, aI, aJ, D, E, F, G, H, I, J, K, L, N int32
	var aK, bP, O, bQ, j, aL, aM, bR, bS, bT, aN, f, bU, bV, P, Q int32
	var aO, aP, aQ, aR, e, g, aS, aT, aU, bW, h, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, R, p, a9, ba, bb, bc int32
	var k, bX, bY, bZ, b0, b1 int64
	_ = bO
	bd = m.G0
	b = bd - 128
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	i = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	bX = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	if l3 == 0 {
		goto g
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < q {
		B = q
		goto b
	}
	if r == 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	l = 0
	bf = m.G1
	bg = Fn2467(m, l3, l1+l2<<2, b+80, l, b+32, l, r, bf+69072, l)
	a = m.M
	if bg < l {
		B = q
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if S != 0 {
		s = S
		goto o
	}
	bh = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < T {
		goto p
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = T + 1
p:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	s = U
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if V != 0 {
		t = V
		goto q
	}
	bj = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < W {
		goto r
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = W + 1
r:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	t = X
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Y != 0 {
		u = Y
		goto s
	}
	bl = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Z {
		goto t
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = Z + 1
t:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	u = aa
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ab != 0 {
		v = ab
		goto u
	}
	bn = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ac {
		goto v
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ac + 1
v:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	v = ad
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ae != 0 {
		w = ae
		goto w
	}
	bp = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < af {
		goto x
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = af + 1
x:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	w = ag
w:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah != 0 {
		x = ah
		goto y
	}
	br = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ai {
		goto z
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ai + 1
z:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	x = aj
y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak != 0 {
		y = ak
		goto A
	}
	bt = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < al {
		goto B
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = al + 1
B:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	y = am
A:
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an != 0 {
		z = an
		goto C
	}
	bv = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ao {
		goto D
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ao + 1
D:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	z = ap
C:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq != 0 {
		A = aq
		goto E
	}
	bx = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ar {
		goto F
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ar + 1
F:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	A = as
E:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at != 0 {
		D = t
		E = at
		F = s
		G = u
		H = v
		I = w
		J = x
		K = y
		L = z
		N = A
		goto i
	}
	bz = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < au {
		goto G
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = au + 1
G:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	D = t
	E = av
	F = s
	G = u
	H = v
	I = w
	J = x
	K = y
	L = z
	N = A
i:
	aK = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[23])))
	O = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[24])))
	bQ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bP, O, bQ)
	a = m.M
	if j == 0 {
		goto H
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		f = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aL + 1
	f = j
j:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = m.G23
	if bU == bV {
		goto I
	}
	e = 0
	g = f
	aS = b + 80 | 4
	aT = -2147483648
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	aU = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	h = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[34])))
	if h == 0 {
		goto K
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aV + 1
L:
	aW = m.Env.PyObject_Vectorcall(m, g, aS, aT, h)
	a = m.M
	if e == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if aW == 0 {
		goto a
	}
	a8 = aW
M:
	R = 0
N:
	p = *(*int32)(unsafe.Add(a, uint32(b+32+R)))
	if p == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	bb = R + 4
	if bb != 40 {
		R = bb
		goto N
	}
	bc = a8
O:
	m.G0 = b + 128
	return bc
b:
	C = B
P:
	o = *(*int32)(unsafe.Add(a, uint32(b+32+C)))
	if o == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	aI = C + 4
	if aI != 40 {
		C = aI
		goto P
	}
	aJ = m.G1
	Fn2362(m, aJ+69046, 1094, aJ+2486)
	a = m.M
	bc = 0
	goto O
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 69072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, n+99579, b)
	a = m.M
	B = aF
	goto b
g:
	if l2 != 0 {
		goto h
	}
	bB = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(bB)))
	if c < 1073741824 {
		goto Q
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC
R:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bD
S:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
T:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
U:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bG
V:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
W:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bI
X:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
Y:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bK
m:
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	D = d
	E = d
	F = d
	G = d
	H = d
	I = d
	J = d
	K = d
	L = d
	N = d
	goto i
Z:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = c + 9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	if c == 1073741815 {
		goto m
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = c + 10
	goto m
aa:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	if c < 1073741816 {
		goto Z
	}
	goto Y
ab:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	if c != 1073741817 {
		goto aa
	}
	goto X
ac:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	if c < 1073741818 {
		goto ab
	}
	goto W
ad:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	if c != 1073741819 {
		goto ac
	}
	goto V
ae:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	if c < 1073741820 {
		goto ad
	}
	goto U
af:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	if c != 1073741821 {
		goto ae
	}
	goto T
ag:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	if c < 1073741822 {
		goto af
	}
	goto S
Q:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	if c != 1073741823 {
		goto ag
	}
	goto R
a:
	a7 = m.G1
	Fn2362(m, a7+69046, 1131, a7+2486)
	a = m.M
	a8 = 0
	goto M
H:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ah
	}
	bR = m.G18
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aM, bS)
	a = m.M
	if bT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aN = Fn2378(m, O)
	a = m.M
	if aN == 0 {
		goto a
	}
	f = aN
	goto j
I:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aO {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aO + 1
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aP {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aP + 1
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	e = Q
	g = P
	aS = b + 80
	aT = 1
	goto J
K:
	if e == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
}
func Fn2516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, i, bf, t, u, n, bg, bh, V, bi, W, bj, X, v, Y int32
	var bk, Z, bl, aa, w, ab, bm, ac, bn, ad, x, ae, bo, af, bp, ag int32
	var y, ah, bq, ai, br, aj, z, ak, bs, al, bt, am, A, an, bu, o int32
	var ao, B, ap, bv, aq, bw, ar, C, as, bx, at, by, au, D, av, bz int32
	var aw, bA, ax, bB, c, bC, ay, bD, az, bE, aA, bF, aB, bG, aC, bH int32
	var bI, bJ, p, aD, bK, j, bL, aE, bM, aF, bN, d, aG, q, bO, bP int32
	var bQ, E, F, r, aH, aI, aJ, aK, G, H, I, J, K, L, N, O int32
	var P, Q, aL, bR, R, bS, k, aM, aN, bT, bU, bV, aO, f, bW, bX int32
	var S, T, aP, aQ, aR, aS, e, g, aT, aU, aV, bY, h, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, U, s, ba, bb, bc int32
	var bd int32
	var l, bZ, b0, b1, b2, b3 int64
	_ = bQ
	be = m.G0
	b = be - 128
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	i = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bf
	bZ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b3
	if l3 == 0 {
		goto g
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < t {
		E = t
		goto b
	}
	if u == 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	n = 0
	bg = m.G1
	bh = Fn2467(m, l3, l1+l2<<2, b+80, n, b+32, n, u, bg+69759, n)
	a = m.M
	if bh < n {
		E = t
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if V != 0 {
		v = V
		goto p
	}
	bi = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < W {
		goto q
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = W + 1
q:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	v = X
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Y != 0 {
		w = Y
		goto r
	}
	bk = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Z {
		goto s
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = Z + 1
s:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	w = aa
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ab != 0 {
		x = ab
		goto t
	}
	bm = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ac {
		goto u
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = ac + 1
u:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	x = ad
t:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ae != 0 {
		y = ae
		goto v
	}
	bo = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < af {
		goto w
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = af + 1
w:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	y = ag
v:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ah != 0 {
		z = ah
		goto x
	}
	bq = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ai {
		goto y
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = ai + 1
y:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	z = aj
x:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ak != 0 {
		A = ak
		goto z
	}
	bs = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < al {
		goto A
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = al + 1
A:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	A = am
z:
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an != 0 {
		B = an
		goto B
	}
	bu = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[41])))
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ao + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	B = o
B:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap != 0 {
		C = ap
		goto D
	}
	bv = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aq {
		goto E
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aq + 1
E:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	C = ar
D:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as != 0 {
		D = as
		goto F
	}
	bx = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < at {
		goto G
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = at + 1
G:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	D = au
F:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av != 0 {
		G = v
		H = av
		I = B
		J = w
		K = x
		L = y
		N = z
		O = A
		P = C
		Q = D
		goto i
	}
	bz = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < aw {
		goto H
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = aw + 1
H:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	G = v
	H = ax
	I = B
	J = w
	K = x
	L = y
	N = z
	O = A
	P = C
	Q = D
i:
	aL = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[23])))
	R = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[24])))
	bS = *(*int32)(unsafe.Add(a, uint32(R)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bR, R, bS)
	a = m.M
	if k == 0 {
		goto I
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		f = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aM + 1
	f = k
j:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bX = m.G23
	if bW == bX {
		goto J
	}
	e = 0
	g = f
	aT = b + 80 | 4
	aU = -2147483648
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	aV = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY
	h = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[43])))
	if h == 0 {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aW + 1
M:
	aX = m.Env.PyObject_Vectorcall(m, g, aT, aU, h)
	a = m.M
	if e == 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if aX == 0 {
		goto a
	}
	a9 = aX
N:
	U = 0
O:
	s = *(*int32)(unsafe.Add(a, uint32(b+32+U)))
	if s == 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
d:
	bc = U + 4
	if bc != 40 {
		U = bc
		goto O
	}
	bd = a9
P:
	m.G0 = b + 128
	return bd
b:
	F = E
Q:
	r = *(*int32)(unsafe.Add(a, uint32(b+32+F)))
	if r == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	aJ = F + 4
	if aJ != 40 {
		F = aJ
		goto Q
	}
	aK = m.G1
	Fn2362(m, aK+69733, 1304, aK+2486)
	a = m.M
	bd = 0
	goto P
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 69759
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 20997
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, q+99579, b)
	a = m.M
	E = aG
	goto b
g:
	if l2 != 0 {
		goto h
	}
	bB = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(bB)))
	if c < 1073741824 {
		goto R
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC
S:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bD
T:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
U:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
V:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bG
m:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	bJ = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[41])))
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aD + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	bK = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(bK)))
	if j < 1073741824 {
		goto X
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bL
Y:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
n:
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	G = d
	H = d
	I = p
	J = d
	K = d
	L = d
	N = d
	O = d
	P = d
	Q = d
	goto i
Z:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	if c == 1073741819 {
		goto m
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = c + 6
	goto m
aa:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB
	if c < 1073741820 {
		goto Z
	}
	goto V
ab:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	if c != 1073741821 {
		goto aa
	}
	goto U
ac:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	if c < 1073741822 {
		goto ab
	}
	goto T
R:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	if c != 1073741823 {
		goto ac
	}
	goto S
ad:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = j + 2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	if 1073741821 < j {
		goto n
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = j + 3
	goto n
X:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	if j != 1073741823 {
		goto ad
	}
	goto Y
a:
	a8 = m.G1
	Fn2362(m, a8+69733, 1341, a8+2486)
	a = m.M
	a9 = 0
	goto N
I:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ae
	}
	bT = m.G18
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aN, bU)
	a = m.M
	if bV == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aO = Fn2378(m, R)
	a = m.M
	if aO == 0 {
		goto a
	}
	f = aO
	goto j
J:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aP {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aP + 1
af:
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
ag:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto o
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	e = T
	g = S
	aT = b + 80
	aU = 1
	goto K
L:
	if e == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
}
func Fn2554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, be, b, D, E, F, X, G, bf, bg, Y, bh, Z, bi, aa, H int32
	var ab, bj, ac, bk, ad, I, ae, bl, af, bm, ag, J, ah, bn, ai, bo int32
	var aj, K, bp, q, bq, br, bs, r, ak, al, L, am, bt, k, bu, an int32
	var ao, bv, ap, bw, bx, aq, N, by, bz, l, O, P, Q, R, ar, bA int32
	var bB, S, bC, n, as, s, bD, bE, bF, t, at, au, u, av, aw, v int32
	var ax, ay, w, az, aA, aB, aC, bG, bH, bI, aD, c, T, d, aE, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, U, V, aF, aG, aH, aI, g, e, aJ int32
	var aK, aL, bR, i, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, x, aW int32
	var aX, h, f, aY, aZ, a0, a1, j, a2, o, y, a3, a4, z, a5, a6 int32
	var A, a7, a8, B, a9, ba, C, bb, bc, p int32
	var bd, bS, bT, bU int64
	_, _ = bs, bF
	W = 0
	be = m.G0
	b = be - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	D = m.G1
	bS = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	if l3 == W {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 36699
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 100125
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, s+99579, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if t == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aB = m.G1
	Fn2362(m, aB+36673, 2920, aB+2486)
	a = m.M
	p = 0
d:
	m.G0 = b + 128
	return p
s:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		p = o
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		p = o
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		p = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = o
	goto d
a:
	a2 = m.G1
	Fn2362(m, a2+36673, j, a2+2486)
	a = m.M
	o = 0
	goto s
n:
	T = 2952
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		h = c
		f = T
		goto b
	}
	aE = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[47])))
	bK = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[48])))
	bL = m.Env.PyDict_SetItem(m, d, bJ, bK)
	a = m.M
	if bL < 0 {
		h = c
		f = T
		goto b
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[49])))
	bO = m.Env.PyDict_SetItem(m, d, bN, bA)
	a = m.M
	if bO < 0 {
		h = c
		f = T
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G23
	if bP == bQ {
		goto C
	}
	g = c
	e = 0
	aJ = b + 96 | 4
	aK = -2147483648
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aL = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	i = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[51])))
	if i == 0 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aM + 1
F:
	aN = m.Env.PyObject_Vectorcall(m, g, aJ, aK, i)
	a = m.M
	if e == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto o
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto t
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if aN != 0 {
		o = aN
		goto s
	}
	j = 2950
	goto a
G:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto w
	}
	bG = m.G18
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, aC, bH)
	a = m.M
	if bI != 0 {
		goto H
	}
	j = 2950
	goto a
p:
	ar = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bB = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[23])))
	S = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[24])))
	bC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bB, S, bC)
	a = m.M
	if n == 0 {
		goto G
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		c = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as + 1
	c = n
	goto n
q:
	if l2 != 1 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < am {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = am + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	bt = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(bt)))
	if k < 1073741824 {
		goto J
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
K:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	bv = *(*int32)(unsafe.Add(a, uint32(ao)))
	N = bv
L:
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	if 1073741823 < N {
		goto x
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = N + 1
x:
	l = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	O = l
	P = l
	Q = l
	R = l
	goto p
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
r:
	G = 0
	bf = m.G1
	bg = Fn2467(m, l3, l1+l2<<2, b+96, G, b+64, l2, E, bf+36699, G)
	a = m.M
	if bg < G {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y != 0 {
		H = Y
		goto M
	}
	bh = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Z {
		goto N
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = Z + 1
N:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	H = aa
M:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab != 0 {
		I = ab
		goto O
	}
	bj = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ac {
		goto P
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = ac + 1
P:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	I = ad
O:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae != 0 {
		J = ae
		goto Q
	}
	bl = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < af {
		goto R
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = af + 1
R:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	J = ag
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ah != 0 {
		K = ah
		goto S
	}
	bn = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ai {
		goto T
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ai + 1
T:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	K = aj
S:
	if l2 != 0 {
		O = K
		P = H
		Q = I
		R = J
		goto p
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bp != 0 {
		O = K
		P = H
		Q = I
		R = J
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 36699
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 100125
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, q+99579, b+32)
	a = m.M
	goto e
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	goto r
V:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = k + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	if k < 1073741822 {
		goto W
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	goto x
J:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if k != 1073741823 {
		goto V
	}
	goto K
W:
	bx = m.G5
	aq = k + 3
	*(*int32)(unsafe.Add(a, uint32(bx))) = aq
	N = aq
	goto L
w:
	aD = Fn2378(m, S)
	a = m.M
	if aD != 0 {
		c = aD
		goto n
	}
	j = 2950
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
b:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if d == 0 {
		j = f
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		j = f
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		j = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = f
	goto a
C:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aF {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aF + 1
X:
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aG {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aG + 1
Y:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	g = U
	e = V
	aJ = b + 96
	aK = 1
	goto D
E:
	x = 2950
	if e == 0 {
		h = g
		f = x
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		h = g
		f = x
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		h = g
		f = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = g
	f = x
	goto b
}
func Fn3670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aR, b, T, q, U, D, V, E, W, F, X, aS, aT, G, Y int32
	var H, Z, I, aa, r, aU, aV, aW, aX, aY, ab, ac, J, K, aZ, L int32
	var N, i, j, a0, a1, a2, a3, ad, a4, a5, e, c, a6, a7, a8, ae int32
	var af, a9, s, ba, t, bb, bc, f, bd, O, be, ag, bf, bg, bh, bi int32
	var l, u, ah, bj, bk, g, bl, P, bm, ai, bn, bo, bp, bq, h, aj int32
	var ak, al, br, am, bs, an, bt, bu, k, ao, bv, bw, ap, aq, ar, as int32
	var at, au, av, aw, ax, v, ay, az, aA, Q, n, aB, aC, R, aD, d int32
	var w, aE, aF, x, aG, aH, y, aI, aJ, o, z, bx, by, bz, A, aK int32
	var aL, B, aM, aN, C, aO, aP, aQ, p int32
	var bA, bB int64
	_, _ = aW, bz
	S = 0
	aR = m.G0
	b = aR - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	T = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	if l3 == S {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	U = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 3307
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 20997
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, r+99579, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	aQ = m.G1
	Fn3569(m, aQ+3294, 134, aQ+2468)
	a = m.M
	p = 0
e:
	m.G0 = b + 112
	return p
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 3307
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 20997
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, z+99579, b+32)
	a = m.M
	goto c
C:
	o = j + 2
	goto b
D:
	o = j + 3
	goto b
E:
	o = l2 + K
	goto b
f:
	a4 = m.G9
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a4 == c {
		goto o
	}
	a6 = m.G10
	if c == a6 {
		goto o
	}
	a7 = m.G5
	if c != a7 {
		goto F
	}
o:
	a8 = m.G9
	af = base.B2i32(c == a8)
G:
	a9 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[54])))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if af != 0 {
		goto H
	}
	if t == 0 {
		goto I
	}
	bb = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	f = bb
J:
	if f != 0 {
		goto K
	}
	R = 136
p:
	aD = m.G1
	Fn3569(m, aD+3294, R, aD+2468)
	a = m.M
L:
	d = 0
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if w == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		p = d
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		p = d
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		p = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = d
	goto e
q:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		N = l2
		goto M
	}
	J = b + 64 + l2<<2
	K = 0
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if aZ == 0 {
		goto E
	}
	L = K + 1
	if ac^L != 3 {
		J = J + 4
		K = L
		goto N
	}
	N = l2 + L
M:
	if uint32(l2) < 3 {
		goto f
	}
	i = b + 64 + N<<2
	j = N
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a0 == 0 {
		o = j
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a1 != 0 {
		goto P
	}
	o = j + 1
	goto b
z:
	aX = m.G1
	aY = Fn3624(m, l3, U, b+80, b+64, l2, q, aX+3307)
	a = m.M
	if aY < 0 {
		goto c
	}
	goto q
l:
	if l2 != 3 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	goto f
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	aS = m.G1
	aT = Fn3624(m, l3, U, b+80, b+64, l2, q, aS+3307)
	a = m.M
	if aT < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto q
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	goto m
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto n
P:
	a2 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a2 == 0 {
		goto C
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a3 == 0 {
		goto D
	}
	ad = j + 4
	if ad != 3 {
		i = i + 16
		j = ad
		goto O
	}
	goto f
F:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ae {
		af = ae
		goto G
	}
	R = 135
	goto p
k:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		d = n
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = n
	goto a
r:
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	aA = m.G1
	Fn3569(m, aA+3294, ax, aA+2468)
	a = m.M
	Q = 0
	if h == Q {
		d = Q
		goto a
	}
	n = Q
	goto k
W:
	if 1073741823 < u {
		goto t
	}
	av = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aw = m.G1
	Fn3569(m, aw+3294, 136, aw+2468)
	a = m.M
	goto L
H:
	if t == 0 {
		goto X
	}
	bj = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	g = bj
Y:
	if g != 0 {
		goto Z
	}
	R = 137
	goto p
I:
	bc = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	f = bc
	goto J
K:
	bd = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[55])))
	be = m.G5
	if O == be {
		goto aa
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	bg = m.G14
	if ag == bg {
		goto u
	}
	if bf&268435456 == 0 {
		goto u
	}
aa:
	bh = m.Env.PyNumber_Remainder(m, O, f)
	a = m.M
	l = bh
ab:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto W
	}
	if 1073741823 < u {
		d = l
		goto a
	}
	ah = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		d = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = l
	goto a
u:
	bi = m.Env.PyUnicode_Format(m, O, f)
	a = m.M
	l = bi
	goto ab
X:
	bk = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	g = bk
	goto Y
Z:
	bl = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[56])))
	bm = m.G5
	if P == bm {
		goto ac
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ai)+84))
	bo = m.G14
	if ai == bo {
		goto v
	}
	if bn&268435456 == 0 {
		goto v
	}
ac:
	bp = m.Env.PyNumber_Remainder(m, P, g)
	a = m.M
	h = bp
ad:
	if h != 0 {
		goto ae
	}
	ax = 137
	v = g
	goto r
v:
	bq = m.Env.PyUnicode_Format(m, P, g)
	a = m.M
	h = bq
	goto ad
ae:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto w
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = al + 1
af:
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[57])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto ag
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	k = bt
ah:
	if k != 0 {
		goto ai
	}
	ax = 138
	v = e
	goto r
ag:
	bu = m.Env.PyObject_GetAttr(m, e, am)
	a = m.M
	k = bu
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	ao = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	ap = m.Env.PyObject_VectorcallMethod(m, bw, b+80, int32(-2147483642), int32(0))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto x
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto y
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	if ap != 0 {
		n = ap
		goto k
	}
	au = m.G1
	Fn3569(m, au+3294, 138, au+2468)
	a = m.M
	n = 0
	goto k
}
func Fn4028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, bf, b, X, I, J, Y, K, Z, L, aa, bg, bh, ab, bi, ac int32
	var bj, ad, N, ae, bk, af, bl, ag, O, bm, v, bn, bo, bp, w, ah int32
	var ai, x, aj, ak, y, al, P, Q, R, am, bq, an, br, ao, S, bs int32
	var ap, bt, aq, h, f, j, ar, as, bu, bv, at, bw, au, bx, k, by int32
	var av, aw, ax, bz, bA, bB, z, ay, az, A, aA, aB, aC, bC, l, bD int32
	var aD, bE, aE, bF, aF, bG, d, bH, bI, aG, bJ, aH, bK, bL, T, bM int32
	var aI, bN, aJ, bO, aK, bP, c, bQ, U, V, B, bR, bS, bT, aL, e int32
	var aM, bU, aN, aO, aP, C, bV, bW, aQ, bX, bY, bZ, b0, i, b1, b2 int32
	var g, aR, aS, W, b3, b4, b5, aT, b6, b7, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, n, o, p, q, r, a4, D, E, s, a5, a6, a7 int32
	var a8, F, a9, ba, G, bb, bc, H, bd, be, t int32
	var b8, b9 int64
	_, _, _ = bp, by, bB
	u = 0
	bf = m.G0
	b = bf - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	X = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	if l3 == u {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto g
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
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 31873
	by = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto F
	}
	av = k + 4790
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	if l2 < 1 {
		goto H
	}
	aw = 3
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	if l2 < 1 {
		goto J
	}
	ax = k + 20997
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, k+99579, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aC = m.G1
	Fn3911(m, aC+31861, 287, aC+720)
	a = m.M
	t = 0
c:
	m.G0 = b + 112
	return t
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto s
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto t
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if F == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		t = s
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		t = s
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	t = s
	goto c
a:
	Fn3890(m, o)
	a = m.M
	Fn3890(m, r)
	a = m.M
	a4 = m.G1
	Fn3911(m, a4+31861, q, a4+720)
	a = m.M
	D = n
	E = p
	s = 0
	goto r
d:
	bH = m.G5
	if f != bH {
		c = f
		goto u
	}
	bI = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[63])))
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aH == 0 {
		goto L
	}
	bK = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, j, aG)
	a = m.M
	T = bK
M:
	bM = m.G5
	if T != 0 {
		goto N
	}
	aI = 0
	n = d
	o = aI
	p = bM
	q = 292
	r = aI
	goto a
v:
	bD = m.G5
	if l != 0 {
		goto O
	}
	aD = 0
	n = bD
	o = aD
	p = f
	q = 290
	r = aD
	goto a
P:
	bC = m.Env.PyObject_GetAttr(m, j, at)
	a = m.M
	l = bC
	goto v
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ar + 1
Q:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = as + 1
R:
	bu = m.G5
	if h != bu {
		d = h
		goto d
	}
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[64])))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if au == 0 {
		goto P
	}
	bx = m.T0[au].(func(*base.Module, int32, int32) int32)(m, j, at)
	a = m.M
	l = bx
	goto v
n:
	switch l2 + -1 {
	case 0:
		P = 0
		Q = u
		goto w
	case 1:
		ak = u
		goto x
	case 2:
		goto S
	default:
		goto E
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if w == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
o:
	bg = m.G1
	bh = Fn3990(m, l3, l1+l2<<2, b+80, b+64, l2, I, bg+31873)
	a = m.M
	if bh < 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab != 0 {
		N = ab
		goto T
	}
	bi = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ac {
		goto U
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = ac + 1
U:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	N = ad
T:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae != 0 {
		O = ae
		goto V
	}
	bk = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < af {
		goto W
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = af + 1
W:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	O = ag
V:
	if l2 != 0 {
		h = N
		f = O
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bm != 0 {
		h = N
		f = O
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 31873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 100125
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, v+99579, b+32)
	a = m.M
	goto g
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	goto o
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	goto p
D:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	goto q
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	if P != 0 {
		S = P
		goto ab
	}
	bq = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < an {
		goto ac
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = an + 1
ac:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	S = ao
ab:
	if Q != 0 {
		h = S
		f = Q
		goto e
	}
	bs = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ap {
		goto ad
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ap + 1
ad:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	h = S
	f = aq
	goto e
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	P = y
	Q = ak
	goto w
S:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aj + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	ak = x
	goto x
F:
	av = k + 5543
	goto G
H:
	aw = 1
	goto I
J:
	ax = k + 100125
	goto K
O:
	bE = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aE {
		d = l
		goto d
	}
	bF = m.G5
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = aF
	if aF != 0 {
		d = l
		goto d
	}
	bG = m.G5
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	d = l
	goto d
u:
	bQ = m.G1
	U = 293
	V = 0
	B = m.Env.PyObject_Str(m, d)
	a = m.M
	if B == V {
		goto y
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[62])))
	bS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bT = m.G14
	if bS == bT {
		e = B
		goto ag
	}
	aL = Fn4000(m, B, bR)
	a = m.M
	if aL == 0 {
		goto y
	}
	e = aL
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+87)))
	if bU&1 == 0 {
		goto ah
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		i = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
	i = c
l:
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[65])))
	g = m.Env.PyObject_Format(m, i, b2)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if g == 0 {
		goto f
	}
	W = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	aT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aV = 25
	aW = 31
	aX = 2
	aY = 7
	aZ = Fn4004(m, b+80, 5, b6+b7+11, aU<<(uint(aV)%32)>>(uint(aW)%32)+int32(uint32(aU)>>(uint(aX)%32))&aY|(aT<<(uint(aV)%32)>>(uint(aW)%32)+int32(uint32(aT)>>(uint(aX)%32))&aY))
	a = m.M
	if aZ != 0 {
		goto ai
	}
	n = d
	o = e
	p = c
	q = U
	r = g
	goto a
L:
	bL = m.Env.PyObject_GetAttr(m, j, aG)
	a = m.M
	T = bL
	goto M
N:
	bN = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aJ {
		goto A
	}
	bO = m.G5
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = aK
	if aK != 0 {
		goto A
	}
	bP = m.G5
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
A:
	c = T
	goto u
y:
	n = d
	o = 0
	p = c
	q = U
	r = V
	goto a
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	D = d
	E = c
	s = aZ
	goto r
f:
	n = d
	o = e
	p = c
	q = U
	r = V
	goto a
ah:
	aO = *(*int32)(unsafe.Add(a, uint32(aM)+48))
	if aO == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+64))
	if aP == 0 {
		goto m
	}
	C = m.T0[aP].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if C == 0 {
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bW = m.G12
	if bV == bW {
		i = C
		goto l
	}
	aQ = Fn4003(m, C)
	a = m.M
	if aQ != 0 {
		i = aQ
		goto l
	}
	goto f
m:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX != 0 {
		goto f
	}
	bY = m.G1
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	m.Env.PyErr_SetString(m, b0, bY+64093)
	a = m.M
	goto f
}
func Fn4255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, b, X, bd, y, Y, G, Z, H, aa, be, ab, bf, I, ac, J int32
	var ad, z, bg, bh, bi, bj, ae, bk, af, K, L, ag, bl, ah, ai, N int32
	var h, i, bm, bn, bo, bp, aj, bq, br, ak, j, al, c, am, bs, bt int32
	var bu, bv, bw, bx, by, O, an, ao, bz, ap, P, p, aq, d, ar, as int32
	var at, au, bA, Q, bB, q, av, aw, bC, bD, bE, ax, e, bF, ay, bG int32
	var az, bH, bI, f, aA, aB, bJ, bK, R, S, aC, aD, aE, aF, r, k int32
	var aG, aH, aI, l, aJ, aK, aL, aM, T, bL, aN, aO, aP, bM, bN, U int32
	var V, aQ, aR, W, s, t, aS, aT, aU, aV, A, aW, aX, n, o, aY int32
	var u, v, aZ, a0, a1, a2, g, B, a3, a4, C, a5, a6, w, D, bO int32
	var bP, bQ, E, a7, a8, F, a9, ba, bb, x int32
	var bR int64
	_, _, _ = bi, bu, bQ
	bc = m.G0
	b = bc - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	bR = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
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
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto o
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + 14781
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z + 20997
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, z+99579, b+16)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	bb = m.G1
	Fn4056(m, bb+14758, 538, bb+2134)
	a = m.M
	x = 0
e:
	m.G0 = b + 96
	return x
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D + 14781
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D + 20997
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, D+99579, b+48)
	a = m.M
	goto c
D:
	w = h + 2
	goto a
E:
	w = h + 3
	goto a
f:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ak = 0
	j = m.Env.PyList_New(m, ak)
	a = m.M
	if j != 0 {
		goto F
	}
	al = m.G1
	Fn4056(m, al+14758, 539, al+2134)
	a = m.M
	g = ak
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		x = g
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		x = g
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		x = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	x = g
	goto e
p:
	af = (2 - l2) & 3
	if af == 0 {
		N = l2
		goto G
	}
	K = l2
	L = b + 72 + l2<<2
	ag = af
H:
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if bl == 0 {
		w = K
		goto a
	}
	ah = K + 1
	ai = ag + -1
	if ai != 0 {
		K = ah
		L = L + 4
		ag = ai
		goto H
	}
	N = ah
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = N
	i = b + 72 + N<<2
I:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if bm == 0 {
		w = h
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bn != 0 {
		goto J
	}
	w = h + 1
	goto a
A:
	bj = m.G1
	ae = 0
	bk = Fn4199(m, l3, Y, b+80, b+72, l2, y, bj+14781, ae)
	a = m.M
	if bk < ae {
		goto c
	}
	goto p
n:
	if l2 != 2 {
		goto C
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto f
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	be = m.G1
	ab = 0
	bf = Fn4199(m, l3, Y, b+80, b+72, l2, y, be+14781, ab)
	a = m.M
	if bf < ab {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto o
J:
	bo = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bo == 0 {
		goto D
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bp == 0 {
		goto E
	}
	aj = h + 4
	if aj != 2 {
		h = aj
		i = i + 16
		goto I
	}
	goto f
F:
	c = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if c != 0 {
		goto O
	}
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 14812
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, am+54049, b)
	a = m.M
P:
	n = 540
	o = 0
b:
	aY = m.G1
	Fn4056(m, aY+14758, n, aY+2134)
	a = m.M
	u = o
	v = 0
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if u == 0 {
		g = v
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		g = v
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		g = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	g = v
	goto g
R:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		ao = O
		goto S
	}
	an = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	ao = an
S:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= bz {
		goto T
	}
	U = 0
	V = ao
U:
	if 1073741823 < V {
		goto r
	}
	aQ = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aR = m.Env.PySet_New(m, j)
	a = m.M
	if aR != 0 {
		u = U
		v = aR
		goto Q
	}
	n = 542
	o = U
	goto b
O:
	bv = m.G5
	if c != bv {
		goto R
	}
	bw = m.G1
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	m.Env.PyErr_SetString(m, by, bw+58224)
	a = m.M
	goto P
s:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto t
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if t == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	A = 541
	if s == 0 {
		n = A
		o = d
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		n = A
		o = d
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aX
	if aX != 0 {
		n = A
		o = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = A
	o = d
	goto b
k:
	s = W
	t = 0
	goto s
u:
	W = 0
	goto k
T:
	ap = 0
	P = c + 16
	p = ap
	aq = ap
V:
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
W:
	if p == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto l
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	au = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[71])))
	Q = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[72])))
	bB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bA, Q, bB)
	a = m.M
	if q == 0 {
		goto X
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		e = q
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
	e = q
v:
	bF = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[73])))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if az == 0 {
		goto Y
	}
	bH = m.T0[az].(func(*base.Module, int32, int32) int32)(m, e, ay)
	a = m.M
	f = bH
Z:
	if f == 0 {
		W = e
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bK = m.G23
	if bJ == bK {
		goto aa
	}
	r = f
	k = 0
	aG = -2147483646
	aH = b + 84
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	aI = 0
	l = Fn4081(m, r, aH, aG, aI)
	a = m.M
	if k == aI {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	T = 0
	if l == T {
		W = T
		goto k
	}
	bL = m.Env.PyList_Extend(m, j, l)
	a = m.M
	if bL == -1 {
		s = T
		t = l
		goto s
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	aP = aq + 1
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aP < bM {
		P = P + 4
		p = d
		aq = aP
		goto V
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	U = d
	V = bN
	goto U
X:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ac
	}
	bC = m.G18
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, aw, bD)
	a = m.M
	if bE == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	ax = Fn4080(m, Q)
	a = m.M
	if ax == 0 {
		goto u
	}
	e = ax
	goto v
Y:
	bI = m.Env.PyObject_GetAttr(m, e, ay)
	a = m.M
	f = bI
	goto Z
aa:
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aC {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
ad:
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aD + 1
ae:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	r = R
	k = S
	aG = 3
	aH = b + 80
	goto ab
}
func Fn4256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, f, a7, D, E, ab, F, ac, G, ad, H, ae, I, af, J int32
	var ag, K, ah, L, ai, a8, aj, a9, ak, ba, al, bb, am, d, bc, N int32
	var bd, O, be, P, bf, Q, bg, R, bh, S, bi, i, an, T, U, ao int32
	var V, ap, W, aq, X, ar, Y, as, Z, at, aa, au, bj, av, bk, aw int32
	var g, bl, ax, ay, bm, bn, bo, c, bp, bq, br, bs, bt, bu, bv, j int32
	var k, az, aA, l, aB, aC, n, aD, aE, o, aF, aG, p, aH, aI, q int32
	var aJ, aK, r, aL, aM, s, aN, aO, e, t, bw, bx, by, u, aP, aQ int32
	var v, aR, aS, w, aT, aU, x, aV, aW, y, aX, aY, z, aZ, a0, A int32
	var a1, a2, B, a3, a4, a5, h int32
	var C, bz, bA, bB, bC int64
	_, _, _ = bl, bo, by
	a6 = m.G0
	b = a6 - 144
	m.G0 = b
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	f = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a7
	bz = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	if l3 == 0 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 59208
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 20997
	bl = base.B2i32(l2 < 7)
	if l2 < 7 {
		goto F
	}
	ax = g + 4790
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	if l2 < 7 {
		goto H
	}
	ay = 8
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, g+99579, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if y == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if z == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if A == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if B == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	a5 = m.G1
	Fn4056(m, a5+59201, 545, a5+2134)
	a = m.M
	h = 0
d:
	m.G0 = b + 144
	return h
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 7
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 59208
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 20997
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, t+99579, b+32)
	a = m.M
	goto e
a:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	br = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+136))
	j = Fn4257(m, bp, bq, br, bs, bt, bu, bv, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if k == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if l == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	n = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if n == 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	o = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if o == 0 {
		goto p
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto p
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	p = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if p == 0 {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto q
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	q = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if q == 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	r = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if r == 0 {
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	s = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if s == 0 {
		h = j
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		h = j
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		h = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = j
	goto d
t:
	switch l2 + -7 {
	case 0:
		T = 0
		goto C
	case 1:
		goto J
	default:
		goto E
	}
u:
	a8 = m.G1
	aj = 0
	a9 = Fn4199(m, l3, l1+l2<<2, b+64, b+112, l2, D, a8+59208, aj)
	a = m.M
	if a9 < aj {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ak != 0 {
		d = ak
		goto K
	}
	ba = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < al {
		goto L
	}
	bb = m.G10
	*(*int32)(unsafe.Add(a, uint32(bb))) = al + 1
L:
	am = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = am
	d = am
K:
	if 6 < uint32(l2) {
		c = d
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bc != 0 {
		goto M
	}
	e = l2
	goto b
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto u
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	goto v
x:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	goto w
y:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	goto x
z:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	goto y
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	goto z
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	goto A
D:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = E
	goto B
M:
	N = l2 + 1
	if N == 7 {
		c = d
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+112+N<<2)))
	if bd == 0 {
		e = N
		goto b
	}
	O = l2 + 2
	if O == 7 {
		c = d
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+112+O<<2)))
	if be == 0 {
		e = O
		goto b
	}
	P = l2 + 3
	if P == 7 {
		c = d
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b+112+P<<2)))
	if bf == 0 {
		e = P
		goto b
	}
	Q = l2 + 4
	if Q == 7 {
		c = d
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+112+Q<<2)))
	if bg == 0 {
		e = Q
		goto b
	}
	R = l2 + 5
	if R == 7 {
		c = d
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b+112+R<<2)))
	if bh == 0 {
		e = R
		goto b
	}
	S = l2 + 6
	if S == 7 {
		c = d
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b+112+S<<2)))
	if bi == 0 {
		e = S
		goto b
	}
	c = d
	goto a
C:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	if T != 0 {
		c = T
		goto a
	}
	bj = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < av {
		goto ac
	}
	bk = m.G10
	*(*int32)(unsafe.Add(a, uint32(bk))) = av + 1
ac:
	aw = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	c = aw
	goto a
J:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	T = i
	goto C
F:
	ax = g + 5543
	goto G
H:
	ay = 7
	goto I
}
func Fn5304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, bj, b, e, aa, ab, g, ac, ad, ae, bk, N, O, af, P, ag int32
	var ah, ai, bl, bm, aj, Q, R, ak, bn, al, am, S, t, u, bo, bp int32
	var bq, br, an, T, ao, U, ap, B, bs, bt, bu, aq, V, W, bv, X int32
	var bw, w, ar, as, bx, by, bz, at, d, C, D, j, Y, au, h, av int32
	var aw, ax, k, ay, bA, az, bB, bC, aA, bD, bE, bF, bG, aB, f, aC int32
	var aD, aE, aF, aG, aH, bH, aI, bI, aJ, bJ, bK, c, aK, E, bL, bM int32
	var aL, F, aM, bN, aN, bO, bP, bQ, aO, G, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, x, l, n, o, p, i, q, aY, Z, y, z, aZ, a0 int32
	var v, H, a1, a2, I, a3, a4, a5, a6, a7, a8, a9, A, J, bR, bS int32
	var bT, K, ba, bb, L, bc, bd, be, bf, bg, bh, bi, r int32
	var bU int64
	_, _ = bu, bT
	s = 0
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == s {
		r = s
		goto a
	}
	aa = 2
	if aa < l2 {
		goto C
	}
	ab = aa
D:
	g = m.Env.PyTuple_FromArray(m, l1+8, ab+-2)
	a = m.M
	if g != 0 {
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		r = s
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad == 0 {
		a9 = s
		goto m
	}
	r = s
a:
	m.G0 = b + 80
	return r
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto o
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	bi = m.G1
	Fn5196(m, bi+41882, 30, bi+2393)
	a = m.M
	r = s
	goto a
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 41919
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 20997
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, J+99579, b+32)
	a = m.M
	goto h
F:
	A = u + 2
	goto d
G:
	A = u + 3
	goto d
m:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = a9
	goto a
E:
	ae = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	bU = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	if l3 == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto h
	}
	if N == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
H:
	ah = 2
	if l2 < ah {
		goto L
	}
	ai = ah
M:
	bl = m.G1
	bm = Fn5290(m, l3, l1+l2<<2, b+56, e, b+72, ai, N, bl+41919, 1)
	a = m.M
	if bm < 0 {
		goto h
	}
	if 1 < l2 {
		goto f
	}
	aj = (2 - l2) & 3
	if aj == 0 {
		S = l2
		goto N
	}
	Q = b + 72 + l2<<2
	R = l2
	ak = aj
O:
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bn == 0 {
		A = R
		goto d
	}
	al = R + 1
	am = ak + -1
	if am != 0 {
		Q = Q + 4
		R = al
		ak = am
		goto O
	}
	S = al
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	t = b + 72 + S<<2
	u = S
P:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if bo == 0 {
		A = u
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bp != 0 {
		goto Q
	}
	A = u + 1
	goto d
C:
	ab = l2
	goto D
f:
	aq = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bv = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[81])))
	X = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[82])))
	bw = *(*int32)(unsafe.Add(a, uint32(X)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bv, X, bw)
	a = m.M
	if w == 0 {
		goto R
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		d = w
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ar + 1
	d = w
q:
	C = 31
	D = 0
	j = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if j != 0 {
		goto S
	}
	Y = 0
	l = D
	n = d
	o = Y
	p = Y
	i = Y
	q = C
b:
	Fn5180(m, n)
	a = m.M
	Fn5180(m, o)
	a = m.M
	Fn5180(m, p)
	a = m.M
	Fn5180(m, l)
	a = m.M
	aY = m.G1
	Fn5196(m, aY+41882, q, aY+2393)
	a = m.M
	Z = 0
	if i == Z {
		v = Z
		goto i
	}
	y = Z
	z = i
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		v = y
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		v = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	v = y
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= a5 {
		goto s
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		r = v
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		r = v
		goto a
	}
	a9 = v
	goto m
p:
	if l2 < 2 {
		goto T
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto f
L:
	ai = l2
	goto M
Q:
	bq = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bq == 0 {
		goto F
	}
	br = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if br == 0 {
		goto G
	}
	an = u + 4
	if an != 2 {
		t = t + 16
		u = an
		goto P
	}
	goto f
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 41919
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 20997
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, B+99579, b)
	a = m.M
	goto c
t:
	x = 0
	l = x
	n = x
	o = x
	p = x
	i = x
	q = 31
	goto b
R:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto W
	}
	bx = m.G18
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, as, by)
	a = m.M
	if bz == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	at = Fn5199(m, X)
	a = m.M
	if at == 0 {
		goto t
	}
	d = at
	goto q
S:
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = V
	h = m.Env.PyNumber_Add(m, j, g)
	a = m.M
	if h == 0 {
		av = 0
		l = D
		n = d
		o = j
		p = av
		i = av
		q = C
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	k = m.Env.PyDict_Copy(m, e)
	a = m.M
	if k == 0 {
		ay = 0
		l = D
		n = d
		o = ay
		p = h
		i = ay
		q = C
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bA)+64))
	if az == 0 {
		goto Y
	}
	bB = m.G1
	bC = m.Env.Py_EnterRecursiveCall(m, bB+10430)
	a = m.M
	if bC != 0 {
		goto l
	}
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, d, h, k)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aA != 0 {
		f = aA
		goto v
	}
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD != 0 {
		goto l
	}
	bE = m.G1
	bF = m.G19
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	m.Env.PyErr_SetString(m, bG, bE+41256)
	a = m.M
l:
	l = D
	n = d
	o = k
	p = h
	i = 0
	q = C
	goto b
v:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	bH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[83])))
	bI = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aJ == 0 {
		goto Z
	}
	bJ = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, W, aI)
	a = m.M
	c = bJ
aa:
	aK = 32
	if c != 0 {
		goto ab
	}
	E = 0
	l = E
	n = E
	o = E
	p = E
	i = f
	q = aK
	goto b
Y:
	aB = m.Env.PyObject_Call(m, d, h, k)
	a = m.M
	if aB == 0 {
		goto l
	}
	f = aB
	goto v
Z:
	bK = m.Env.PyObject_GetAttr(m, W, aI)
	a = m.M
	c = bK
	goto aa
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G31
	if bL != bM {
		goto ac
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aL <= F {
		goto z
	}
	if F <= aL>>1 {
		goto z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F + 1
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bN+F<<2))) = f
e:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		y = aV
		z = f
		goto r
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	y = aX
	z = f
	goto r
ae:
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto e
B:
	aQ = 0
	l = c
	n = aP
	o = aQ
	p = aQ
	i = f
	q = aK
	goto b
ac:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aO = 0
	G = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), aO)
	a = m.M
	if G != 0 {
		goto ae
	}
	aP = aO
	goto B
z:
	aN = 0
	bO = m.Env.PyList_Append(m, c, f)
	a = m.M
	if bO < aN {
		aP = aN
		goto B
	}
	goto e
	goto e
}
func Fn6149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, a3, b, e, a4, a5, N, a6, a7, a8, A, O, a9, ba, P, bb int32
	var bc, bd, d, w, be, o, bf, bg, B, bh, bi, bj, bk, h, bl, bm int32
	var bn, bo, bp, C, Q, R, p, S, T, j, U, bq, br, bs, bt, bu int32
	var q, V, W, X, Y, Z, aa, x, ab, ac, ad, ae, bv, D, bw, r int32
	var af, ag, bx, by, bz, ah, ai, aj, f, bA, ak, E, bB, al, bC, bD int32
	var g, bE, am, F, bF, an, bG, bH, k, bI, bJ, G, H, ao, ap, aq int32
	var ar, as, s, l, at, t, au, av, aw, ax, ay, az, aA, aB, aC, bK int32
	var i, bL, bM, I, J, aD, aE, aF, aG, u, n, aH, aI, bN, bO, bP int32
	var v, aJ, aK, aL, aM, aN, aO, aP, aQ, K, aR, aS, aT, aU, bQ, y int32
	var aV, aW, aX, aY, z, aZ, a0, c, bR, a1, bS, a2 int32
	L = 0
	a3 = m.G0
	b = a3 - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a4 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
		a2 = L
	}
E:
	m.G0 = b + 32
	return a2
f:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a2 = bS
	goto E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6047(m, l0)
	a = m.M
	goto f
a:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bR == 0 {
		goto b
	}
	a1 = m.G1
	Fn6153(m)
	a = m.M
	Fn6036(m, a1+89794, c, a1+816)
	a = m.M
	goto b
l:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	z = 41
	if g == 0 {
		c = z
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		c = z
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		c = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = z
	goto a
F:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto f
c:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
		goto b
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aU + 1
	goto b
h:
	bA = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[86])))
	E = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if al == 0 {
		goto G
	}
	bC = m.T0[al].(func(*base.Module, int32, int32) int32)(m, E, ak)
	a = m.M
	g = bC
H:
	if g == 0 {
		goto l
	}
	bE = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[87])))
	F = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if an == 0 {
		goto I
	}
	bG = m.T0[an].(func(*base.Module, int32, int32) int32)(m, F, am)
	a = m.M
	k = bG
J:
	if k == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bJ = m.G23
	if bI == bJ {
		goto K
	}
	as = b + 4
	s = f
	l = 0
	at = -2147483646
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	t = Fn6031(m, s, as, at)
	a = m.M
	if l == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto o
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if t != 0 {
		goto M
	}
	c = 41
	goto a
q:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		c = w
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		c = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = w
	goto a
D:
	if l2 != 0 {
		goto c
	}
	c = 42
	goto a
N:
	ae = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[88])))
	D = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[89])))
	bw = *(*int32)(unsafe.Add(a, uint32(D)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bv, D, bw)
	a = m.M
	if r == 0 {
		goto O
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		f = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	f = r
	goto h
C:
	if l2 != 0 {
		goto P
	}
	c = 39
	goto a
B:
	a5 = m.G5
	if l2 == a5 {
		goto Q
	}
	N = 37
	if l2 == 0 {
		c = N
		goto a
	}
	a6 = m.G1
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+54604)
	a = m.M
	c = N
	goto a
Q:
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a9 = m.G11
	ba = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[85])))
	if O == a9 {
		goto R
	}
	bb = m.G33
	if O != bb {
		goto S
	}
R:
	bc = Fn6151(m, A, P)
	a = m.M
	d = bc
T:
	w = 38
	if d == 0 {
		c = w
		goto a
	}
	be = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[90])))
	bf = m.G5
	if o != bf {
		goto U
	}
	bg = m.G5
	if d != bg {
		goto d
	}
	p = 0
e:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto r
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if p == 0 {
		goto N
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
V:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	q = m.Env.PyObject_VectorcallMethod(m, bu, b, int32(-2147483644), int32(0))
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	X = 39
	if q == 0 {
		c = X
		goto a
	}
	Y = Fn6152(m, l0, q, b+28)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto t
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if Y == 1 {
		goto W
	}
	if Y != 0 {
		c = X
		goto a
	}
	goto b
S:
	bd = m.Env.PyObject_GetItem(m, A, P)
	a = m.M
	d = bd
	goto T
d:
	h = m.Env.PyObject_RichCompare(m, d, o, int32(3))
	a = m.M
	if h == 0 {
		goto q
	}
	bl = m.G9
	if h == bl {
		goto u
	}
	bm = m.G10
	if h == bm {
		goto u
	}
	bn = m.G5
	if h != bn {
		goto X
	}
u:
	bo = m.G9
	C = base.B2i32(h == bo)
Y:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto v
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if C < 0 {
		goto q
	}
	p = C
	goto e
U:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = m.G34
	if B == bh {
		goto d
	}
	bi = m.G12
	if B != bi {
		goto Z
	}
	if d != o {
		goto d
	}
	p = 0
	goto e
Z:
	bj = m.G14
	if B != bj {
		goto d
	}
	if d == o {
		p = 0
		goto e
	}
	bk = m.Env.PyUnicode_Equal(m, d, o)
	a = m.M
	p = base.B2i32(bk == 0)
	goto e
X:
	bp = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	C = bp
	goto Y
W:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
P:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ad {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto b
O:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto w
	}
	bx = m.G18
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, ag, by)
	a = m.M
	if bz != 0 {
		goto ab
	}
	c = 41
	goto a
w:
	ah = Fn6039(m, D)
	a = m.M
	if ah != 0 {
		f = ah
		goto h
	}
	c = 41
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
G:
	bD = m.Env.PyObject_GetAttr(m, E, ak)
	a = m.M
	g = bD
	goto H
I:
	bH = m.Env.PyObject_GetAttr(m, F, am)
	a = m.M
	k = bH
	goto J
K:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ao {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ao + 1
ac:
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto x
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	as = b
	s = G
	l = H
	at = 3
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		i = t
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aC + 1
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = bK
ae:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bM = m.G23
	if bL == bM {
		goto af
	}
	u = i
	n = 0
	aH = -2147483645
	aI = b | 4
ag:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	bN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	v = Fn6031(m, u, aI, aH)
	a = m.M
	if n == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	aN = 42
	if v == 0 {
		c = aN
		goto a
	}
	aO = Fn6152(m, l0, v, b+28)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if aO == 1 {
		goto F
	}
	if aO != 0 {
		c = aN
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aR {
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aS
	if aS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
af:
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aD + 1
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aE + 1
ai:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	u = I
	n = J
	aH = 4
	aI = b
	goto ag
}
func Fn8575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, be, b, i, bf, bg, O, bh, bi, bj, bk, P, D, bl, Q, bm int32
	var bn, e, R, bo, E, bp, r, S, T, bq, br, bs, U, f, bt, V int32
	var bu, W, bv, bw, h, X, Y, Z, aa, ab, ac, ad, ae, af, s, bx int32
	var by, g, bz, bA, F, G, ag, ah, ai, aj, t, ak, H, al, bB, bC int32
	var u, am, an, ao, ap, aq, j, ar, as, bD, bE, v, at, au, av, aw int32
	var ax, ay, bF, z, az, aA, aB, A, k, aC, bG, aD, bH, bI, B, aE int32
	var aF, aG, aH, aI, bJ, I, bK, w, aJ, aK, bL, bM, bN, aL, d, J int32
	var aM, bO, bP, aN, bQ, bR, bS, l, bT, bU, K, L, aO, aP, aQ, aR int32
	var x, n, aS, aT, bV, aU, aV, aW, aX, aY, aZ, a0, C, a1, a2, a3 int32
	var a4, a5, y, o, p, q, a6, a7, a8, a9, ba, bb, c, bW, bc, bX int32
	var bd int32
	N = 0
	be = m.G0
	b = be - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bf {
	case 0:
		goto A
	case 1:
		goto B
	default:
		bd = N
	}
C:
	m.G0 = b + 16
	return bd
h:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bd = bX
	goto C
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8365(m, l0)
	a = m.M
	goto h
a:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bW == 0 {
		goto b
	}
	Fn8559(m, 0)
	a = m.M
	bc = m.G1
	Fn8351(m, bc+4458, c, bc+1011)
	a = m.M
	goto b
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	if o == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	if q == 0 {
		c = p
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		c = p
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = p
	goto a
j:
	y = a3
	o = 0
	p = a4
	q = a5
	goto c
k:
	a3 = e
	a4 = 123
	a5 = 0
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = A
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		aD = A
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aC + 1
	bG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = bG
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	B = m.Env.PyObject_VectorcallMethod(m, bI, b, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if B != 0 {
		goto E
	}
	c = 126
	goto a
B:
	if l2 != 0 {
		goto F
	}
	c = 125
	goto a
A:
	bg = m.G5
	if l2 == bg {
		goto G
	}
	O = 122
	if l2 == 0 {
		c = O
		goto a
	}
	bh = m.G1
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.Env.PyErr_SetString(m, bj, bh+54604)
	a = m.M
	c = O
	goto a
G:
	bk = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[91])))
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if Q == 0 {
		goto H
	}
	bm = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, D, P)
	a = m.M
	e = bm
I:
	if e != 0 {
		goto J
	}
	c = 123
	goto a
H:
	bn = m.Env.PyObject_GetAttr(m, D, P)
	a = m.M
	e = bn
	goto I
J:
	R = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[92])))
	E = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[93])))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bo, E, bp)
	a = m.M
	if r == 0 {
		goto K
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		f = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = S + 1
	f = r
m:
	bt = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[94])))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if W == 0 {
		goto L
	}
	bv = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	h = bv
M:
	X = 123
	if h != 0 {
		goto N
	}
	y = e
	o = f
	p = X
	q = 0
	goto c
K:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto O
	}
	bq = m.G18
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, T, br)
	a = m.M
	if bs == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	U = Fn8354(m, E)
	a = m.M
	if U == 0 {
		goto k
	}
	f = U
	goto m
L:
	bw = m.Env.PyObject_GetAttr(m, f, V)
	a = m.M
	h = bw
	goto M
N:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aa = 0
	ab = Fn8576(m, e, h)
	a = m.M
	if ab < aa {
		y = e
		o = aa
		p = X
		q = h
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if ab == 0 {
		goto P
	}
	s = 124
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[96])))
	g = Fn8343(m, by)
	a = m.M
	if g == 0 {
		c = s
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bA = m.G23
	if bz == bA {
		goto Q
	}
	t = g
	ak = b + 4
	H = 0
	al = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	u = Fn8355(m, t, ak, al)
	a = m.M
	Fn8319(m, H)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if u == 0 {
		c = s
		goto a
	}
	ao = 0
	Fn8388(m, u, ao, ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		c = s
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = s
	goto a
P:
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ar + 1
S:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	v = m.Env.PyObject_VectorcallMethod(m, bE, b, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	av = 125
	if v == 0 {
		c = av
		goto a
	}
	aw = Fn8557(m, l0, v, b+12)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if aw == 1 {
		goto T
	}
	if aw != 0 {
		c = av
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	A = bF
	goto e
Q:
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
U:
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ah + 1
V:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	t = F
	ak = b
	H = G
	al = 2
	goto R
T:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
F:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aB {
		A = l2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aB + 1
	A = l2
	goto e
E:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	aI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[92])))
	I = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[99])))
	bK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, I, bK)
	a = m.M
	if w == 0 {
		goto W
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		d = w
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ + 1
	d = w
v:
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bO = m.G11
	bP = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[100])))
	if aM == bO {
		goto X
	}
	bQ = m.G33
	if aM != bQ {
		goto Y
	}
X:
	bR = Fn8551(m, J, aN)
	a = m.M
	l = bR
Z:
	if l != 0 {
		goto aa
	}
	a3 = d
	a4 = 127
	a5 = 0
	goto j
W:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto w
	}
	bL = m.G18
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, aK, bM)
	a = m.M
	if bN != 0 {
		goto ab
	}
	c = 127
	goto a
w:
	aL = Fn8354(m, I)
	a = m.M
	if aL != 0 {
		d = aL
		goto v
	}
	c = 127
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
Y:
	bS = m.Env.PyObject_GetItem(m, J, aN)
	a = m.M
	l = bS
	goto Z
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = m.G23
	if bT == bU {
		goto ac
	}
	x = d
	n = 0
	aS = -2147483646
	aT = b + 4
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	bV = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	aU = Fn8355(m, x, aT, aS)
	a = m.M
	if n == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto x
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	if a0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if aU != 0 {
		goto ae
	}
	c = 127
	goto a
ac:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aO {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aO + 1
af:
	aP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aP + 1
ag:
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
	x = K
	n = L
	aS = 3
	aT = b
	goto ad
ae:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	if C == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
}
func Fn8582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, be, b, i, bf, bg, O, bh, bi, bj, bk, P, D, bl, Q, bm int32
	var bn, e, R, bo, E, bp, r, S, T, bq, br, bs, U, f, bt, V int32
	var bu, W, bv, bw, h, X, Y, Z, aa, ab, ac, ad, ae, af, s, bx int32
	var by, g, bz, bA, F, G, ag, ah, ai, aj, t, ak, H, al, bB, bC int32
	var u, am, an, ao, ap, aq, j, ar, as, bD, bE, v, at, au, av, aw int32
	var ax, ay, bF, z, az, aA, aB, A, k, aC, bG, aD, bH, bI, B, aE int32
	var aF, aG, aH, aI, bJ, I, bK, w, aJ, aK, bL, bM, bN, aL, d, J int32
	var aM, bO, bP, aN, bQ, bR, bS, l, bT, bU, K, L, aO, aP, aQ, aR int32
	var x, n, aS, aT, bV, aU, aV, aW, aX, aY, aZ, a0, C, a1, a2, a3 int32
	var a4, a5, y, o, p, q, a6, a7, a8, a9, ba, bb, c, bW, bc, bX int32
	var bd int32
	N = 0
	be = m.G0
	b = be - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bf {
	case 0:
		goto A
	case 1:
		goto B
	default:
		bd = N
	}
C:
	m.G0 = b + 16
	return bd
h:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bd = bX
	goto C
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8365(m, l0)
	a = m.M
	goto h
a:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bW == 0 {
		goto b
	}
	Fn8559(m, 0)
	a = m.M
	bc = m.G1
	Fn8351(m, bc+18475, c, bc+1011)
	a = m.M
	goto b
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	if o == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	if q == 0 {
		c = p
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		c = p
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = p
	goto a
j:
	y = a3
	o = 0
	p = a4
	q = a5
	goto c
k:
	a3 = e
	a4 = 130
	a5 = 0
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = A
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		aD = A
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aC + 1
	bG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = bG
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	B = m.Env.PyObject_VectorcallMethod(m, bI, b, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if B != 0 {
		goto E
	}
	c = 133
	goto a
B:
	if l2 != 0 {
		goto F
	}
	c = 132
	goto a
A:
	bg = m.G5
	if l2 == bg {
		goto G
	}
	O = 129
	if l2 == 0 {
		c = O
		goto a
	}
	bh = m.G1
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.Env.PyErr_SetString(m, bj, bh+54604)
	a = m.M
	c = O
	goto a
G:
	bk = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[91])))
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if Q == 0 {
		goto H
	}
	bm = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, D, P)
	a = m.M
	e = bm
I:
	if e != 0 {
		goto J
	}
	c = 130
	goto a
H:
	bn = m.Env.PyObject_GetAttr(m, D, P)
	a = m.M
	e = bn
	goto I
J:
	R = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[92])))
	E = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[93])))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bo, E, bp)
	a = m.M
	if r == 0 {
		goto K
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		f = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = S + 1
	f = r
m:
	bt = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[94])))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if W == 0 {
		goto L
	}
	bv = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	h = bv
M:
	X = 130
	if h != 0 {
		goto N
	}
	y = e
	o = f
	p = X
	q = 0
	goto c
K:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto O
	}
	bq = m.G18
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, T, br)
	a = m.M
	if bs == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	U = Fn8354(m, E)
	a = m.M
	if U == 0 {
		goto k
	}
	f = U
	goto m
L:
	bw = m.Env.PyObject_GetAttr(m, f, V)
	a = m.M
	h = bw
	goto M
N:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aa = 0
	ab = Fn8576(m, e, h)
	a = m.M
	if ab < aa {
		y = e
		o = aa
		p = X
		q = h
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if ab == 0 {
		goto P
	}
	s = 131
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[96])))
	g = Fn8343(m, by)
	a = m.M
	if g == 0 {
		c = s
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bA = m.G23
	if bz == bA {
		goto Q
	}
	t = g
	ak = b + 4
	H = 0
	al = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	u = Fn8355(m, t, ak, al)
	a = m.M
	Fn8319(m, H)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if u == 0 {
		c = s
		goto a
	}
	ao = 0
	Fn8388(m, u, ao, ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		c = s
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = s
	goto a
P:
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ar + 1
S:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	v = m.Env.PyObject_VectorcallMethod(m, bE, b, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	av = 132
	if v == 0 {
		c = av
		goto a
	}
	aw = Fn8557(m, l0, v, b+12)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if aw == 1 {
		goto T
	}
	if aw != 0 {
		c = av
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	A = bF
	goto e
Q:
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
U:
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ah + 1
V:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	t = F
	ak = b
	H = G
	al = 2
	goto R
T:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
F:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aB {
		A = l2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aB + 1
	A = l2
	goto e
E:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	aI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[92])))
	I = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[99])))
	bK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, I, bK)
	a = m.M
	if w == 0 {
		goto W
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		d = w
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ + 1
	d = w
v:
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bO = m.G11
	bP = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[101])))
	if aM == bO {
		goto X
	}
	bQ = m.G33
	if aM != bQ {
		goto Y
	}
X:
	bR = Fn8551(m, J, aN)
	a = m.M
	l = bR
Z:
	if l != 0 {
		goto aa
	}
	a3 = d
	a4 = 134
	a5 = 0
	goto j
W:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto w
	}
	bL = m.G18
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, aK, bM)
	a = m.M
	if bN != 0 {
		goto ab
	}
	c = 134
	goto a
w:
	aL = Fn8354(m, I)
	a = m.M
	if aL != 0 {
		d = aL
		goto v
	}
	c = 134
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
Y:
	bS = m.Env.PyObject_GetItem(m, J, aN)
	a = m.M
	l = bS
	goto Z
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = m.G23
	if bT == bU {
		goto ac
	}
	x = d
	n = 0
	aS = -2147483646
	aT = b + 4
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	bV = m.G13
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	aU = Fn8355(m, x, aT, aS)
	a = m.M
	if n == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto x
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	if a0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if aU != 0 {
		goto ae
	}
	c = 134
	goto a
ac:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aO {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aO + 1
af:
	aP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aP + 1
ag:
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
	x = K
	n = L
	aS = 3
	aT = b
	goto ad
ae:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	if C == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
}
func Fn9264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, b, T, a6, s, U, E, V, F, W, G, a7, a8, H, X, I int32
	var Y, t, a9, ba, bb, J, bc, bd, Z, K, L, aa, be, ab, ac, N int32
	var l, n, bf, bg, bh, bi, ad, e, c, ae, bj, af, bk, ag, bl, bm int32
	var g, bn, bo, bp, bq, ah, ai, aj, ak, al, br, am, bs, an, bt, bu int32
	var o, bv, bw, ao, ap, aq, ar, as, at, au, d, bx, av, by, aw, bz int32
	var bA, h, bB, bC, bD, bE, ax, ay, az, aA, aB, aC, aD, aE, bF, aF int32
	var bG, aG, bH, bI, p, bJ, bK, u, aH, aI, aJ, aK, aL, aM, j, aN int32
	var aO, aP, aQ, aR, v, w, x, aS, aT, O, P, Q, f, i, aU, bL int32
	var R, y, S, aV, k, z, aW, aX, A, aY, aZ, q, B, bM, bN, bO int32
	var C, a0, a1, D, a2, a3, a4, r int32
	var bP int64
	_, _ = bb, bO
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	bP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto l
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 60471
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 20997
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, t+99579, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	a4 = m.G1
	Fn9184(m, a4+60450, 143, a4+1877)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 60471
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 20997
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, B+99579, b+32)
	a = m.M
	goto c
D:
	q = l + 2
	goto b
E:
	q = l + 3
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
F:
	bj = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[104])))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ag == 0 {
		goto G
	}
	bl = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, e, af)
	a = m.M
	g = bl
H:
	if g != 0 {
		goto I
	}
	f = c
	i = 150
a:
	aU = m.G1
	Fn9184(m, aU+60450, i, aU+1877)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	R = f
	y = 0
	S = bL
J:
	if 1073741823 < S {
		k = y
		goto h
	}
	aV = S + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aV
	if aV != 0 {
		k = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	k = y
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		r = k
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		r = k
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		r = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = k
	goto e
n:
	Z = (2 - l2) & 3
	if Z == 0 {
		N = l2
		goto K
	}
	K = l2
	L = b + 72 + l2<<2
	aa = Z
L:
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	if be == 0 {
		q = K
		goto b
	}
	ab = K + 1
	ac = aa + -1
	if ac != 0 {
		K = ab
		L = L + 4
		aa = ac
		goto L
	}
	N = ab
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = N
	n = b + 72 + N<<2
M:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if bf == 0 {
		q = l
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bg != 0 {
		goto N
	}
	q = l + 1
	goto b
A:
	J = 0
	bc = m.G1
	bd = Fn9258(m, l3, U, b+56, J, b+72, l2, s, bc+60471, J)
	a = m.M
	if bd < J {
		goto c
	}
	goto n
l:
	if l2 != 2 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto f
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = 0
	a7 = m.G1
	a8 = Fn9258(m, l3, U, b+56, G, b+72, l2, s, a7+60471, G)
	a = m.M
	if a8 < G {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto m
N:
	bh = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bh == 0 {
		goto D
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bi == 0 {
		goto E
	}
	ad = l + 4
	if ad != 2 {
		l = ad
		n = n + 16
		goto M
	}
	goto f
G:
	bm = m.Env.PyObject_GetAttr(m, e, af)
	a = m.M
	g = bm
	goto H
I:
	bn = m.G9
	if g == bn {
		goto o
	}
	bo = m.G10
	if g == bo {
		goto o
	}
	bp = m.G5
	if g != bp {
		goto S
	}
o:
	bq = m.G9
	ai = base.B2i32(g == bq)
T:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if ai == 0 {
		d = c
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
U:
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[105])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto V
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	o = bt
W:
	if o == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ao = m.Env.PyObject_VectorcallMethod(m, bw, b+56, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if ao != 0 {
		goto Y
	}
	f = c
	i = 151
	goto a
j:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	f = O
	i = Q
	goto a
t:
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		f = v
		i = x
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		f = v
		i = x
		goto a
	}
	O = v
	P = w
	Q = x
	goto j
S:
	ah = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= ah {
		ai = ah
		goto T
	}
	v = c
	w = g
	x = 150
	goto t
u:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		goto Z
	}
	j = d
k:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		k = j
		goto h
	}
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	R = j
	y = j
	S = aO
	goto J
X:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay <= 1073741823 {
		goto aa
	}
	f = c
	i = 151
	goto a
q:
	bx = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[107])))
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aw == 0 {
		goto ab
	}
	bz = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, e, av)
	a = m.M
	h = bz
ac:
	if h != 0 {
		goto ad
	}
	f = d
	i = 152
	goto a
V:
	bu = m.Env.PyObject_GetAttr(m, e, am)
	a = m.M
	o = bu
	goto W
Y:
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
	d = ao
	goto q
ab:
	bA = m.Env.PyObject_GetAttr(m, e, av)
	a = m.M
	h = bA
	goto ac
ad:
	bB = m.G9
	if h == bB {
		goto x
	}
	bC = m.G10
	if h == bC {
		goto x
	}
	bD = m.G5
	if h != bD {
		goto ae
	}
x:
	bE = m.G9
	aB = base.B2i32(h == bE)
	goto u
ae:
	ax = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= ax {
		aB = ax
		goto u
	}
	v = d
	w = h
	x = 152
	goto t
aa:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	aA = 151
	if az == 0 {
		O = c
		P = c
		Q = aA
		goto j
	}
	f = c
	i = aA
	goto a
af:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if aP <= 1073741823 {
		goto ag
	}
	f = d
	i = 153
	goto a
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + 1
ah:
	bF = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[108])))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if aG == 0 {
		goto ai
	}
	bH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, e, aF)
	a = m.M
	p = bH
aj:
	if p == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	u = m.Env.PyObject_VectorcallMethod(m, bK, b+56, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	if u != 0 {
		goto ak
	}
	f = d
	i = 153
	goto a
ai:
	bI = m.Env.PyObject_GetAttr(m, e, aF)
	a = m.M
	p = bI
	goto aj
ak:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		j = u
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		j = u
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = u
	goto k
ag:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	aR = 153
	if aQ != 0 {
		f = d
		i = aR
		goto a
	}
	O = d
	P = d
	Q = aR
	goto j
}
func Fn9506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, X, bj, H, I, Y, J, Z, K, bk, bl, aa, bm, w, ab int32
	var L, bn, x, bo, bp, bq, y, ac, ad, z, ae, N, O, af, br, A int32
	var ag, i, bs, j, ah, bt, ai, k, bu, aj, ak, al, bv, bw, bx, B int32
	var am, an, ao, ap, by, bz, aq, bA, bB, o, ar, as, at, au, bC, P int32
	var bD, p, av, aw, bE, bF, bG, ax, d, ay, bH, Q, bI, q, az, aA int32
	var bJ, bK, bL, aB, e, bM, bN, R, S, aC, aD, aE, aF, l, r, aG int32
	var aH, aI, s, aJ, aK, aL, aM, bO, bP, t, u, aN, aO, T, U, aP int32
	var aQ, h, f, C, D, g, aR, aS, aT, aU, aV, aW, aX, bQ, aY, bR int32
	var aZ, bS, bT, a0, E, a1, bU, a2, bV, a3, bW, bX, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, V, W, c, bd, n, F, be, bf, G, bg, bh int32
	var v int32
	var bY int64
	_, _, _ = bq, bu, bx
	bi = m.G0
	b = bi - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bY = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	if l3 == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto e
	}
	if H == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 76841
	bu = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto B
	}
	aj = k + 4790
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 1 {
		goto D
	}
	ak = 2
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	if l2 < 1 {
		goto F
	}
	al = k + 20997
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, k+99579, b)
	a = m.M
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	ao = m.G1
	Fn9343(m, ao+75163, 466, ao+2269)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		v = n
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bg {
		v = n
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bh
	if bh != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	v = n
	goto c
a:
	bd = m.G1
	Fn9343(m, bd+75163, c, bd+2269)
	a = m.M
	n = ah
	goto g
H:
	if ai == 0 {
		goto I
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz
	aq = 468
	bA = m.G26
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	o = Fn9355(m, bB, b+60, -2147483647)
	a = m.M
	if o == ap {
		c = aq
		goto a
	}
	Fn9469(m, o, 0)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		c = aq
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	at = 468
	if as == 0 {
		V = o
		W = at
		goto i
	}
	c = at
	goto a
d:
	bs = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ah = 0
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[113])))
	ai = Fn9507(m, i, bt)
	a = m.M
	if ah <= ai {
		goto H
	}
	c = 467
	goto a
n:
	switch l2 + -1 {
	case 0:
		N = 0
		goto q
	case 1:
		goto J
	default:
		goto A
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
o:
	K = 0
	bk = m.G1
	bl = Fn9435(m, l3, l1+l2<<2, b+56, K, b+72, l2, H, bk+76841, K)
	a = m.M
	if bl < K {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa != 0 {
		L = aa
		goto K
	}
	bm = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[112])))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	L = w
K:
	if l2 != 0 {
		i = L
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bn != 0 {
		i = L
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 100125
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, x+99579, b+32)
	a = m.M
	goto e
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	goto o
z:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto p
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	if N != 0 {
		i = N
		goto d
	}
	br = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[112])))
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	i = A
	goto d
J:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	N = z
	goto q
B:
	aj = k + 5543
	goto C
D:
	ak = 1
	goto E
F:
	al = k + 100125
	goto G
i:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	c = W
	goto a
I:
	au = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[114])))
	P = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[115])))
	bD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bC, P, bD)
	a = m.M
	if p == 0 {
		goto R
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		d = p
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = av + 1
	d = p
r:
	ay = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[114])))
	Q = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[116])))
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bH, Q, bI)
	a = m.M
	if q == 0 {
		goto S
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		e = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = az + 1
	e = q
s:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bN = m.G23
	if bM == bN {
		goto T
	}
	l = 0
	r = e
	aG = b + 60
	aH = -2147483648
U:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	s = Fn9355(m, r, aG, aH)
	a = m.M
	if l == aI {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if s == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = m.G23
	if bO == bP {
		goto V
	}
	h = d
	f = 0
	C = b + 60
	D = -2147483647
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	g = Fn9355(m, h, C, D)
	a = m.M
	if f == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto v
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aX = 469
	if g == 0 {
		c = aX
		goto a
	}
	bQ = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[118])))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(bR)+76))
	if aZ == 0 {
		goto W
	}
	bS = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, j, aY, g)
	a = m.M
	a0 = bS
X:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if a0 < 0 {
		goto Y
	}
	if 1073741823 < E {
		goto w
	}
	a1 = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bU = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[119])))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(bV)+76))
	if a3 == 0 {
		goto Z
	}
	bW = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, j, a2, i)
	a = m.M
	a4 = bW
aa:
	if 0 <= a4 {
		goto ab
	}
	c = 470
	goto a
R:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto x
	}
	bE = m.G18
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, aw, bF)
	a = m.M
	if bG != 0 {
		goto ac
	}
	c = 469
	goto a
x:
	ax = Fn9362(m, P)
	a = m.M
	if ax != 0 {
		d = ax
		goto r
	}
	c = 469
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
k:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba <= 1073741823 {
		goto ad
	}
	c = 469
	goto a
S:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ae
	}
	bJ = m.G18
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aA, bK)
	a = m.M
	if bL == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aB = Fn9362(m, Q)
	a = m.M
	if aB == 0 {
		goto k
	}
	e = aB
	goto s
T:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
af:
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aD + 1
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	l = S
	r = R
	aG = b + 56
	aH = 1
	goto U
V:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aN + 1
ah:
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aO + 1
ai:
	T = 2
	U = b + 56
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		h = t
		f = u
		C = U
		D = T
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		h = t
		f = u
		C = U
		D = T
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = t
	f = u
	C = U
	D = T
	goto l
W:
	bT = m.Env.PyObject_SetAttr(m, j, aY, g)
	a = m.M
	a0 = bT
	goto X
Y:
	if 1073741823 < E {
		c = aX
		goto a
	}
	a8 = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	a9 = 469
	if a8 == 0 {
		V = g
		W = a9
		goto i
	}
	c = a9
	goto a
Z:
	bX = m.Env.PyObject_SetAttr(m, j, a2, i)
	a = m.M
	a4 = bX
	goto aa
ab:
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		n = a5
		goto g
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	n = a7
	goto g
ad:
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	bc = 469
	if bb != 0 {
		c = bc
		goto a
	}
	V = d
	W = bc
	goto i
}
func Fn9508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, aX, b, aY, S, T, ac, U, aZ, a0, s, z, a1, a2, a3, A int32
	var ad, k, a4, ae, a5, af, a6, B, a7, a8, a9, ag, ah, ba, h, bb int32
	var ai, bc, aj, bd, be, d, u, w, V, bf, ak, al, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, C, D, br, E, W, am, c, bs, an int32
	var bt, ao, bu, bv, e, F, X, bw, ap, aq, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, G, bI, H, Y, ar, f, bJ, bK, I, v, as int32
	var at, au, bL, bM, i, av, aw, ax, bN, ay, bO, az, bP, bQ, g, Z int32
	var bR, aA, aB, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, J, b3 int32
	var K, aa, aC, j, x, b4, b5, b6, b7, b8, aD, b9, ca, cb, cc, aE int32
	var L, N, O, P, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var l, n, o, p, q, r, aR, Q, aS, aT, t, R, aU, aV, aW, y int32
	var cd int64
	_, _ = a3, a9
	ab = 0
	aX = m.G0
	b = aX - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	aY = m.G1
	cd = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	if l3 == ab {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto b
	}
	if S == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 100125
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, B+99579, b)
	a = m.M
b:
	aW = m.G1
	Fn9343(m, aW+83713, 472, aW+2269)
	a = m.M
	y = 0
c:
	m.G0 = b + 112
	return y
k:
	if h == 0 {
		goto y
	}
	bb = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[122])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if aj == 0 {
		goto z
	}
	bd = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, h, ai)
	a = m.M
	d = bd
A:
	u = 474
	if d != 0 {
		goto B
	}
	w = 0
	l = w
	n = w
	o = w
	p = w
	q = u
	r = w
a:
	Fn9327(m, l)
	a = m.M
	Fn9327(m, n)
	a = m.M
	Fn9327(m, o)
	a = m.M
	Fn9327(m, r)
	a = m.M
	Fn9327(m, p)
	a = m.M
	aR = m.G1
	Fn9343(m, aR+83713, q, aR+2269)
	a = m.M
	Q = 0
C:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		t = Q
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		t = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = Q
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		y = t
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aU {
		y = t
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aV
	if aV != 0 {
		y = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	y = t
	goto c
D:
	ba = m.Env.PyObject_GetAttr(m, k, ae)
	a = m.M
	h = ba
	goto k
E:
	if s == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
e:
	a4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[121])))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if af == 0 {
		goto D
	}
	a6 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, k, ae)
	a = m.M
	h = a6
	goto k
i:
	if l2 != 1 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ad + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	k = A
	goto e
j:
	U = 0
	aZ = m.G1
	a0 = Fn9435(m, l3, l1+l2<<2, b+64, U, b+60, l2, S, aZ+84038, U)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a0 < U {
		goto E
	}
	if l2 != 0 {
		k = s
		goto e
	}
	if s != 0 {
		k = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 100125
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, z+99579, b+32)
	a = m.M
	goto b
w:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ac + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto j
y:
	aQ = m.G1
	Fn9343(m, aQ+83713, 473, aQ+2269)
	a = m.M
	t = 0
	goto d
z:
	be = m.Env.PyObject_GetAttr(m, h, ai)
	a = m.M
	d = be
	goto A
B:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G14
	if V != bf {
		goto H
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak <= 1073741823 {
		goto I
	}
	c = d
f:
	bs = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[124])))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ao == 0 {
		goto J
	}
	bu = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, h, an)
	a = m.M
	e = bu
K:
	if e != 0 {
		goto L
	}
	F = 0
	l = F
	n = c
	o = F
	p = F
	q = u
	r = F
	goto a
l:
	if 1073741823 < W {
		c = E
		goto f
	}
	am = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		c = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = E
	goto f
H:
	bg = m.G12
	if V != bg {
		goto M
	}
	bh = m.G12
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+44))
	bj = m.T0[bi].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	C = bj
m:
	if C != 0 {
		goto N
	}
	D = 0
	l = d
	n = D
	o = D
	p = D
	q = u
	r = D
	goto a
I:
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	E = d
	W = al
	goto l
M:
	bk = m.G34
	if V == bk {
		bl = m.G34
		bm = *(*int32)(unsafe.Add(a, uint32(bl)+44))
		bn = m.T0[bm].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		C = bn
		goto m
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[123])))
	bq = m.Env.PyObject_Format(m, d, bp)
	a = m.M
	C = bq
	goto m
N:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	E = C
	W = br
	goto l
J:
	bv = m.Env.PyObject_GetAttr(m, h, an)
	a = m.M
	e = bv
	goto K
L:
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = m.G14
	if X != bw {
		goto O
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap <= 1073741823 {
		goto P
	}
	f = e
g:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	v = Fn9355(m, bK, b+68, -2147483647)
	a = m.M
	if v != 0 {
		goto Q
	}
	as = I
	at = f
R:
	au = 0
	l = as
	n = c
	o = at
	p = au
	q = u
	r = au
	goto a
Q:
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[126])))
	i = m.Env.PyObject_Format(m, v, bM)
	a = m.M
	if i != 0 {
		goto S
	}
	av = 0
	l = v
	n = c
	o = f
	p = av
	q = u
	r = av
	goto a
n:
	if 1073741823 < Y {
		f = H
		goto g
	}
	ar = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		f = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = H
	goto g
O:
	bx = m.G12
	if X != bx {
		goto T
	}
	by = m.G12
	bz = *(*int32)(unsafe.Add(a, uint32(by)+44))
	bA = m.T0[bz].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	G = bA
o:
	if G != 0 {
		goto U
	}
	as = e
	at = 0
	goto R
P:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	H = e
	Y = aq
	goto n
T:
	bB = m.G34
	if X == bB {
		bC = m.G34
		bD = *(*int32)(unsafe.Add(a, uint32(bC)+44))
		bE = m.T0[bD].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		G = bE
		goto o
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[123])))
	bH = m.Env.PyObject_Format(m, e, bG)
	a = m.M
	G = bH
	goto o
U:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	H = G
	Y = bI
	goto n
S:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	bN = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[119])))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if az == 0 {
		goto V
	}
	bP = m.T0[az].(func(*base.Module, int32, int32) int32)(m, k, ay)
	a = m.M
	g = bP
W:
	if g != 0 {
		goto X
	}
	l = I
	n = c
	o = f
	p = 0
	q = 475
	r = i
	goto a
V:
	bQ = m.Env.PyObject_GetAttr(m, k, ay)
	a = m.M
	g = bQ
	goto W
X:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bR = m.G14
	if Z != bR {
		goto Y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if aA <= 1073741823 {
		goto Z
	}
	j = g
h:
	x = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	L = 25
	N = 31
	O = 2
	P = 7
	aF = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aH = Fn9453(m, b+64, 9, b9+ca+cb+cc+15, aE<<(uint(L)%32)>>(uint(N)%32)+int32(uint32(aE)>>(uint(O)%32))&P|(aD<<(uint(L)%32)>>(uint(N)%32)+int32(uint32(aD)>>(uint(O)%32))&P)|(aF<<(uint(L)%32)>>(uint(N)%32)+int32(uint32(aF)>>(uint(O)%32))&P)|(aG<<(uint(L)%32)>>(uint(N)%32)+int32(uint32(aG)>>(uint(O)%32))&P))
	a = m.M
	if aH == 0 {
		l = I
		n = c
		o = f
		p = j
		q = u
		r = i
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	Q = aH
	goto C
u:
	if 1073741823 < aa {
		j = K
		goto h
	}
	aC = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		j = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = K
	goto h
Y:
	bS = m.G12
	if Z != bS {
		goto aa
	}
	bT = m.G12
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+44))
	bV = m.T0[bU].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	J = bV
v:
	if J != 0 {
		goto ab
	}
	l = g
	n = c
	o = f
	p = 0
	q = 475
	r = i
	goto a
Z:
	aB = aA + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	K = g
	aa = aB
	goto u
aa:
	bW = m.G34
	if Z == bW {
		bX = m.G34
		bY = *(*int32)(unsafe.Add(a, uint32(bX)+44))
		bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		J = bZ
		goto v
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[123])))
	b2 = m.Env.PyObject_Format(m, g, b1)
	a = m.M
	J = b2
	goto v
ab:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	K = J
	aa = b3
	goto u
}
func Fn10236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, bw, b, bx, U, V, an, W, by, bz, j, C, bA, bB, bC, D int32
	var ao, d, E, ap, bD, bE, c, aq, ar, F, bF, bG, bH, as, at, au int32
	var bI, bJ, av, aw, G, ax, bK, X, H, ay, bL, az, Y, aA, aB, n int32
	var bM, bN, bO, bP, Z, aC, aD, aE, bQ, bR, bS, I, aF, J, aG, aa int32
	var aH, aI, aJ, ab, aK, o, p, q, aL, aM, e, aN, aO, bT, bU, K int32
	var i, aP, bV, l, bW, r, bX, bY, aQ, aR, aS, aT, aU, aV, f, g int32
	var h, aW, aX, bZ, b0, b1, b2, aY, aZ, a0, a1, ac, a2, ad, a3, L int32
	var N, a4, O, ae, af, a5, a6, b3, b4, b5, b6, b7, s, a7, a8, a9 int32
	var ba, bb, t, u, v, bc, bd, be, bf, bg, bh, ag, ah, ai, P, bi int32
	var aj, ak, bj, bk, bl, al, w, x, y, z, bm, bn, k, Q, R, bo int32
	var bp, bq, br, S, A, bs, bt, T, bu, bv, B int32
	var b8 int64
	_, _, _, _, _ = bC, bH, bP, bS, b7
	am = 0
	bw = m.G0
	b = bw - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	bx = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b8
	if l3 == am {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto a
	}
	if U == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 30607
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 100125
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, F+99579, b+48)
	a = m.M
a:
	bq = m.G1
	Fn9973(m, bq+30594, 1287, bq+2323)
	a = m.M
	B = 0
c:
	m.G0 = b + 112
	return B
n:
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		goto o
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bt
	if bt != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T == 0 {
		B = A
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bu {
		B = A
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bv
	if bv != 0 {
		B = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	B = A
	goto c
b:
	br = m.G1
	Fn9973(m, br+30594, 1289, br+2323)
	a = m.M
	S = d
	A = 0
	goto n
J:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = m.G32
	if au == bI {
		goto K
	}
	bJ = m.G31
	if au != bJ {
		goto L
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if av != 3 {
		n = av
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ax {
		X = aw
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ax + 1
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = bK
M:
	H = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		az = X
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = bL
N:
	Y = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aA <= 1073741823 {
		aI = H
		aJ = aA
		ab = Y
		aK = G
		goto q
	}
	o = H
	p = Y
	q = G
r:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		f = o
		g = p
		h = q
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM == 0 {
		aS = o
		aT = c
		aU = p
		aV = q
		goto s
	}
	f = o
	g = p
	h = q
d:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto t
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	bZ = m.G9
	if f == bZ {
		goto u
	}
	b0 = m.G10
	if f == b0 {
		goto u
	}
	b1 = m.G5
	if f != b1 {
		goto O
	}
u:
	b2 = m.G9
	a0 = base.B2i32(f == b2)
P:
	if a0 == 0 {
		goto Q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a1 < 1073741824 {
		ad = h
		a3 = a1
		goto v
	}
	L = h
w:
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N != 0 {
		goto R
	}
	ai = f
	P = L
	bi = 1290
	aj = g
	ak = h
S:
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
x:
	bl = m.G1
	Fn9973(m, bl+30594, bi, bl+2323)
	a = m.M
	al = 0
	if ak == al {
		k = ai
		Q = al
		R = aj
		goto e
	}
	w = ai
	x = al
	y = aj
	z = ak
y:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		k = w
		Q = x
		R = y
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		k = w
		Q = x
		R = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = w
	Q = x
	R = y
e:
	if k == 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	S = R
	A = Q
	goto n
T:
	if j == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
	if E == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 2
z:
	ap = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	c = m.Env.PyObject_VectorcallMethod(m, bE, b+104, int32(-2147483646), int32(0))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto A
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if c != 0 {
		goto J
	}
	goto b
l:
	if l2 != 1 {
		goto I
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ao + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	d = D
	goto g
m:
	W = 0
	by = m.G1
	bz = Fn10103(m, l3, l1+l2<<2, b+104, W, b+100, l2, U, by+30607, W)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bz < W {
		goto T
	}
	if l2 != 0 {
		d = j
		goto g
	}
	if j != 0 {
		d = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C + 30607
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C + 100125
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, C+99579, b+80)
	a = m.M
	goto a
H:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	goto m
h:
	ai = 0
	P = c
	bi = ag
	aj = d
	ak = ah
	goto S
B:
	if t == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if u == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
C:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	t = a7
	u = a8
	v = a9
	goto B
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	b3 = Fn10135(m)
	a = m.M
	if b3 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	b4 = m.G1
	b5 = m.G26
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, b4+42843, b+32)
	a = m.M
W:
	s = 0
	if i == s {
		t = O
		u = s
		v = s
		goto B
	}
	a7 = O
	a8 = s
	a9 = s
	goto C
s:
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	f = aS
	g = aU
	h = aV
	goto d
X:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto F
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(bU)+112))
	i = m.T0[K].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if i != 0 {
		goto Y
	}
	aP = 0
	O = aP
	ae = bT + 20997
	af = aP
	goto k
G:
	ag = 1289
	ah = 0
	goto h
L:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto X
	}
	goto G
q:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
	o = aI
	p = ab
	q = aK
	goto r
Z:
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aF {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aF + 1
aa:
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aG {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aG + 1
ab:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741824 <= aH {
		o = J
		p = aa
		q = I
		goto r
	}
	aI = J
	aJ = aH
	ab = aa
	aK = I
	goto q
p:
	if n < 4 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	bM = m.G1
	bN = m.G26
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, bM+99663, b)
	a = m.M
	goto G
K:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aB == 3 {
		goto Z
	}
	n = aB
	goto p
ac:
	Z = 0
	aC = 1289
	if n < Z {
		ag = aC
		ah = Z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	aD = m.G1
	if n == 1 {
		goto ad
	}
	aE = 20997
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD + aE
	bQ = m.G26
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, aD+42843, b+16)
	a = m.M
	ag = aC
	ah = Z
	goto h
ad:
	aE = 100125
	goto ae
Y:
	bV = m.G1
	l = m.T0[K].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if l == 0 {
		O = 0
		ae = bV + 100125
		af = 1
		goto k
	}
	bW = m.G1
	r = m.T0[K].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if r == 0 {
		O = l
		ae = bW + 20997
		af = 2
		goto k
	}
	bX = m.T0[K].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bY = Fn10133(m, bX, 3)
	a = m.M
	if bY < 0 {
		a7 = l
		a8 = e
		a9 = r
		goto C
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		f = l
		g = r
		h = i
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		f = l
		g = r
		h = i
		goto d
	}
	aS = l
	aT = e
	aU = r
	aV = i
	goto s
O:
	aY = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if -1 < aY {
		a0 = aY
		goto P
	}
	aZ = m.G1
	Fn9973(m, aZ+30594, 1290, aZ+2323)
	a = m.M
	w = f
	x = 0
	y = g
	z = h
	goto y
v:
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3 + 1
	L = ad
	goto w
Q:
	ac = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a2 {
		L = ac
		goto w
	}
	ad = ac
	a3 = a2
	goto v
R:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = L
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a4 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = g
	w = f
	x = N
	y = g
	z = h
	goto y
}
func Fn10238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, bE, b, bF, Y, Z, aq, aa, bG, bH, j, D, bI, bJ, bK, E int32
	var ar, d, F, as, bL, bM, at, c, au, av, G, bN, bO, bP, aw, ax int32
	var ay, bQ, bR, az, aA, H, aB, bS, ab, I, aC, bT, aD, ac, aE, aF int32
	var q, bU, bV, bW, bX, ad, aG, aH, aI, bY, bZ, b0, J, aJ, K, aK int32
	var ae, aL, aM, aN, af, aO, r, s, t, aP, aQ, e, aR, aS, b1, b2 int32
	var L, i, aT, b3, k, b4, u, b5, b6, aU, aV, aW, aX, aY, aZ, f int32
	var g, h, a0, a1, b7, b8, b9, ca, a2, a3, a4, ag, a5, ah, a6, N int32
	var O, a7, P, ai, aj, a8, a9, cb, cc, cd, ce, cf, v, ba, bb, bc int32
	var bd, be, w, x, y, bf, bg, bh, bi, bj, ak, bk, bl, bm, Q, al int32
	var am, an, ao, R, S, T, U, V, bn, bo, bp, bq, br, bs, bt, l int32
	var n, o, p, bu, z, A, W, B, bv, bw, bx, by, bz, bA, X, bB int32
	var bC, bD, C int32
	var cg int64
	_, _, _, _, _ = bK, bP, bX, b0, cf
	ap = 0
	bE = m.G0
	b = bE - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	bF = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cg
	if l3 == ap {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto a
	}
	if Y == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 60703
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 100125
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, G+99579, b+48)
	a = m.M
a:
	bD = m.G1
	Fn9973(m, bD+60690, 1300, bD+2323)
	a = m.M
	C = 0
c:
	m.G0 = b + 112
	return C
o:
	if z == 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bv {
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	if bw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	if B == 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = by
	if by != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	bz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bz {
		goto p
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bA
	if bA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X == 0 {
		C = A
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bB {
		C = A
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bC
	if bC != 0 {
		C = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	C = A
	goto c
b:
	bu = m.G1
	Fn9973(m, bu+60690, p, bu+2323)
	a = m.M
	z = l
	A = 0
	W = n
	B = o
	goto o
q:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	l = bp
	n = br
	o = bs
	p = bt
	goto b
r:
	bn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bn {
		l = R
		n = T
		o = U
		p = V
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bo
	if bo != 0 {
		l = R
		n = T
		o = U
		p = V
		goto b
	}
	bp = R
	bq = S
	br = T
	bs = U
	bt = V
	goto q
g:
	R = an
	S = c
	T = d
	U = 0
	V = ao
	goto r
h:
	l = al
	n = d
	o = 0
	p = am
	goto b
K:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G32
	if ay == bQ {
		goto L
	}
	bR = m.G31
	if ay != bR {
		goto M
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if az != 3 {
		q = az
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aB {
		ab = aA
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aB + 1
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = bS
N:
	I = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aC {
		aD = ab
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aC + 1
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = bT
O:
	ac = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aE <= 1073741823 {
		aM = I
		aN = H
		af = ac
		aO = aE
		goto t
	}
	r = I
	s = H
	t = ac
u:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		f = r
		g = s
		h = t
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ == 0 {
		aW = r
		aX = c
		aY = s
		aZ = t
		goto v
	}
	f = r
	g = s
	h = t
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	b7 = m.G9
	if f == b7 {
		goto x
	}
	b8 = m.G10
	if f == b8 {
		goto x
	}
	b9 = m.G5
	if f != b9 {
		goto P
	}
x:
	ca = m.G9
	a3 = base.B2i32(f == ca)
Q:
	if a3 == 0 {
		goto R
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a4 < 1073741824 {
		ah = h
		a6 = a4
		goto y
	}
	N = h
z:
	O = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if O != 0 {
		goto S
	}
	R = f
	S = N
	T = g
	U = h
	V = 1303
	goto r
T:
	if j == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
	if F == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 2
A:
	as = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	at = 0
	c = m.Env.PyObject_VectorcallMethod(m, bM, b+104, int32(-2147483646), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto B
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if c != 0 {
		goto K
	}
	al = at
	am = 1302
	goto h
m:
	if l2 != 1 {
		goto J
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ar {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ar + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	d = E
	goto i
n:
	aa = 0
	bG = m.G1
	bH = Fn10103(m, l3, l1+l2<<2, b+104, aa, b+100, l2, Y, bG+60703, aa)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bH < aa {
		goto T
	}
	if l2 != 0 {
		d = j
		goto i
	}
	if j != 0 {
		d = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D + 60703
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D + 100125
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, D+99579, b+80)
	a = m.M
	goto a
I:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aq {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aq + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	goto n
C:
	if w == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if y == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	bj = 1302
	ak = 0
	if x == ak {
		al = ak
		am = bj
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bk {
		al = ak
		am = bj
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	bm = 1302
	Q = 0
	if bl != 0 {
		l = Q
		n = d
		o = Q
		p = bm
		goto b
	}
	bp = Q
	bq = x
	br = d
	bs = Q
	bt = bm
	goto q
D:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	w = ba
	x = bc
	y = bb
	goto C
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	cb = Fn10135(m)
	a = m.M
	if cb != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	cc = m.G1
	cd = m.G26
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, cc+42843, b+32)
	a = m.M
W:
	v = 0
	if i == v {
		w = P
		x = v
		y = v
		goto C
	}
	ba = P
	bb = v
	bc = v
	goto D
v:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	f = aW
	g = aY
	h = aZ
	goto d
X:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto G
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(b2)+112))
	i = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if i != 0 {
		goto Y
	}
	aT = 0
	P = aT
	ai = b1 + 20997
	aj = aT
	goto l
H:
	an = 0
	ao = 1302
	goto g
M:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto X
	}
	goto H
t:
	*(*int32)(unsafe.Add(a, uint32(af))) = aO + 1
	r = aM
	s = aN
	t = af
	goto u
Z:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aJ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aJ + 1
aa:
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aK {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aK + 1
ab:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= aL {
		r = K
		s = J
		t = ae
		goto u
	}
	aM = K
	aN = J
	af = ae
	aO = aL
	goto t
s:
	if q < 4 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	bU = m.G1
	bV = m.G26
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, bU+99663, b)
	a = m.M
	goto H
L:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF == 3 {
		goto Z
	}
	q = aF
	goto s
ac:
	ad = 0
	aG = 1302
	if q < ad {
		an = ad
		ao = aG
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	aH = m.G1
	if q == 1 {
		goto ad
	}
	aI = 20997
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH + aI
	bY = m.G26
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, aH+42843, b+16)
	a = m.M
	an = ad
	ao = aG
	goto g
ad:
	aI = 100125
	goto ae
Y:
	b3 = m.G1
	k = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if k == 0 {
		P = 0
		ai = b3 + 100125
		aj = 1
		goto l
	}
	b4 = m.G1
	u = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if u == 0 {
		P = k
		ai = b4 + 20997
		aj = 2
		goto l
	}
	b5 = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b6 = Fn10133(m, b5, 3)
	a = m.M
	if b6 < 0 {
		ba = k
		bb = u
		bc = e
		goto D
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		f = k
		g = i
		h = u
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		f = k
		g = i
		h = u
		goto d
	}
	aW = k
	aX = e
	aY = i
	aZ = u
	goto v
P:
	a2 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= a2 {
		a3 = a2
		goto Q
	}
	l = f
	n = g
	o = h
	p = 1303
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(ah))) = a6 + 1
	N = ah
	goto z
R:
	ag = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a5 {
		N = ag
		goto z
	}
	ah = ag
	a6 = a5
	goto y
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a7 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = g
	z = f
	A = O
	W = g
	B = h
	goto o
}
func Fn10244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, bc, b, bd, J, K, V, L, be, bf, l, z, bg, bh, bi, A int32
	var W, f, X, Y, bj, bk, c, Z, aa, ab, bl, bm, ac, ad, B, ae int32
	var bn, N, C, af, bo, ag, O, ah, D, bp, bq, br, ai, aj, ak, o int32
	var bs, bt, bu, bv, al, am, bw, bx, by, E, an, F, ao, P, ap, aq int32
	var ar, Q, as, p, q, r, at, au, d, av, aw, bz, bA, G, j, ax int32
	var bB, n, bC, s, bD, bE, ay, az, aA, aB, aC, aD, e, g, h, bF int32
	var bG, bH, bI, aE, aF, aG, k, aH, aI, aJ, bJ, aK, bK, bL, R, aL int32
	var t, aM, aN, aO, aP, aQ, aR, H, S, T, aS, aT, bM, bN, bO, bP int32
	var bQ, u, aU, aV, aW, aX, aY, v, w, x, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, i, I, a9, ba, bb, y int32
	var bR int64
	_, _, _, _, _ = bi, br, bv, by, bQ
	U = 0
	bc = m.G0
	b = bc - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	bd = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	if l3 == U {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D + 427
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D + 100125
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, D+99579, b+48)
	a = m.M
a:
	bb = m.G1
	Fn9973(m, bb+414, 1360, bb+2323)
	a = m.M
	y = 0
d:
	m.G0 = b + 112
	return y
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		y = i
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a9 {
		y = i
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	if ba != 0 {
		y = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	y = i
	goto d
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a8 = m.G1
	Fn9973(m, a8+414, 1362, a8+2323)
	a = m.M
	i = 0
	goto b
q:
	if v == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	if x == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	if w == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	a5 = m.G1
	Fn9973(m, a5+414, 1362, a5+2323)
	a = m.M
	i = 0
	goto b
r:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	v = aU
	w = aW
	x = aV
	goto q
i:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto t
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	bM = Fn10135(m)
	a = m.M
	if bM != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	bN = m.G1
	bO = m.G26
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, bN+42843, b+32)
	a = m.M
F:
	u = 0
	if j == u {
		v = H
		w = u
		x = u
		goto q
	}
	aU = H
	aV = u
	aW = u
	goto r
j:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto u
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		i = t
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		i = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = t
	goto b
k:
	aL = m.G1
	Fn9973(m, aL+414, R, aL+2323)
	a = m.M
	t = 0
	goto j
w:
	k = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aG == 0 {
		goto G
	}
	if k != 0 {
		goto H
	}
	R = 1364
	goto k
I:
	aF = m.G1
	Fn9973(m, aF+414, 1362, aF+2323)
	a = m.M
	i = 0
	goto b
c:
	bF = m.G9
	if e == bF {
		goto x
	}
	bG = m.G10
	if e == bG {
		goto x
	}
	bH = m.G5
	if e != bH {
		goto J
	}
x:
	bI = m.G9
	aG = base.B2i32(e == bI)
	goto w
y:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	e = aA
	g = aC
	h = aD
	goto c
K:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(bA)+112))
	j = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if j != 0 {
		goto L
	}
	ax = 0
	H = ax
	S = bz + 20997
	T = ax
	goto i
l:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		e = p
		g = q
		h = r
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		aA = p
		aB = c
		aC = q
		aD = r
		goto y
	}
	e = p
	g = q
	h = r
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
	p = aq
	q = ar
	r = Q
	goto l
M:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = an + 1
N:
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ao {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ao + 1
O:
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741824 <= ap {
		p = F
		q = E
		r = P
		goto l
	}
	aq = F
	ar = E
	Q = P
	as = ap
	goto A
B:
	if o < 4 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	bs = m.G1
	bt = m.G26
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, bs+99663, b)
	a = m.M
	goto e
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak == 3 {
		goto M
	}
	o = ak
	goto B
R:
	if l == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
m:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
S:
	Y = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bk, b+104, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto C
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if c == 0 {
		goto I
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = m.G32
	if ab == bl {
		goto Q
	}
	bm = m.G31
	if ab != bm {
		goto K
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac != 3 {
		o = ac
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ae {
		N = ad
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ae + 1
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = bn
T:
	C = *(*int32)(unsafe.Add(a, uint32(N)+4))
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		ag = N
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = af + 1
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = bo
U:
	O = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if ah <= 1073741823 {
		aq = C
		ar = B
		Q = O
		as = ah
		goto A
	}
	p = C
	q = B
	r = O
	goto l
n:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	f = A
	goto m
o:
	L = 0
	be = m.G1
	bf = Fn10103(m, l3, l1+l2<<2, b+104, L, b+100, l2, J, be+427, L)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bf < L {
		goto R
	}
	if l2 != 0 {
		f = l
		goto m
	}
	if l != 0 {
		f = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z + 427
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z + 100125
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, z+99579, b+80)
	a = m.M
	goto a
D:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < V {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = V + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	goto o
P:
	if o < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	al = m.G1
	if o == 1 {
		goto X
	}
	am = 20997
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al + am
	bw = m.G26
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, al+42843, b+16)
	a = m.M
	goto e
X:
	am = 100125
	goto Y
L:
	bB = m.G1
	n = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if n == 0 {
		H = 0
		S = bB + 100125
		T = 1
		goto i
	}
	bC = m.G1
	s = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if s == 0 {
		H = n
		S = bC + 20997
		T = 2
		goto i
	}
	bD = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bE = Fn10133(m, bD, 3)
	a = m.M
	if bE < 0 {
		aU = n
		aV = s
		aW = d
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		e = n
		g = j
		h = s
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		e = n
		g = j
		h = s
		goto c
	}
	aA = n
	aB = d
	aC = j
	aD = s
	goto y
J:
	aE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aE {
		aG = aE
		goto w
	}
	R = 1363
	goto k
G:
	if k != 0 {
		goto Z
	}
	R = 1365
	goto k
H:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aH + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = g
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = h
	t = k
	goto j
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = f
	bJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aK {
		goto ad
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = aK + 1
ad:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bL
	t = k
	goto j
}
func Fn10246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, bc, b, bd, J, K, V, L, be, bf, l, z, bg, bh, bi, A int32
	var W, f, X, Y, bj, bk, c, Z, aa, ab, bl, bm, ac, ad, B, ae int32
	var bn, N, C, af, bo, ag, O, ah, D, bp, bq, br, ai, aj, ak, o int32
	var bs, bt, bu, bv, al, am, bw, bx, by, E, an, F, ao, P, ap, aq int32
	var ar, Q, as, p, q, r, at, au, d, av, aw, bz, bA, G, j, ax int32
	var bB, n, bC, s, bD, bE, ay, az, aA, aB, aC, aD, e, g, h, bF int32
	var bG, bH, bI, aE, aF, aG, k, aH, aI, aJ, bJ, aK, bK, bL, R, aL int32
	var t, aM, aN, aO, aP, aQ, aR, H, S, T, aS, aT, bM, bN, bO, bP int32
	var bQ, u, aU, aV, aW, aX, aY, v, w, x, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, i, I, a9, ba, bb, y int32
	var bR int64
	_, _, _, _, _ = bi, br, bv, by, bQ
	U = 0
	bc = m.G0
	b = bc - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	bd = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	if l3 == U {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D + 45129
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D + 100125
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, D+99579, b+48)
	a = m.M
a:
	bb = m.G1
	Fn9973(m, bb+45116, 1375, bb+2323)
	a = m.M
	y = 0
d:
	m.G0 = b + 112
	return y
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		y = i
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a9 {
		y = i
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	if ba != 0 {
		y = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	y = i
	goto d
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a8 = m.G1
	Fn9973(m, a8+45116, 1377, a8+2323)
	a = m.M
	i = 0
	goto b
q:
	if v == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	if x == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	if w == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	a5 = m.G1
	Fn9973(m, a5+45116, 1377, a5+2323)
	a = m.M
	i = 0
	goto b
r:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	v = aU
	w = aW
	x = aV
	goto q
i:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto t
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	bM = Fn10135(m)
	a = m.M
	if bM != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	bN = m.G1
	bO = m.G26
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, bN+42843, b+32)
	a = m.M
F:
	u = 0
	if j == u {
		v = H
		w = u
		x = u
		goto q
	}
	aU = H
	aV = u
	aW = u
	goto r
j:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto u
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		i = t
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		i = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = t
	goto b
k:
	aL = m.G1
	Fn9973(m, aL+45116, R, aL+2323)
	a = m.M
	t = 0
	goto j
w:
	k = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aG == 0 {
		goto G
	}
	if k != 0 {
		goto H
	}
	R = 1379
	goto k
I:
	aF = m.G1
	Fn9973(m, aF+45116, 1377, aF+2323)
	a = m.M
	i = 0
	goto b
c:
	bF = m.G9
	if e == bF {
		goto x
	}
	bG = m.G10
	if e == bG {
		goto x
	}
	bH = m.G5
	if e != bH {
		goto J
	}
x:
	bI = m.G9
	aG = base.B2i32(e == bI)
	goto w
y:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	e = aA
	g = aC
	h = aD
	goto c
K:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(bA)+112))
	j = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if j != 0 {
		goto L
	}
	ax = 0
	H = ax
	S = bz + 20997
	T = ax
	goto i
l:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		e = p
		g = q
		h = r
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		aA = p
		aB = c
		aC = q
		aD = r
		goto y
	}
	e = p
	g = q
	h = r
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
	p = aq
	q = ar
	r = Q
	goto l
M:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = an + 1
N:
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ao {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ao + 1
O:
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741824 <= ap {
		p = F
		q = E
		r = P
		goto l
	}
	aq = F
	ar = E
	Q = P
	as = ap
	goto A
B:
	if o < 4 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	bs = m.G1
	bt = m.G26
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, bs+99663, b)
	a = m.M
	goto e
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak == 3 {
		goto M
	}
	o = ak
	goto B
R:
	if l == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
m:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
S:
	Y = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bk, b+104, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto C
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if c == 0 {
		goto I
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = m.G32
	if ab == bl {
		goto Q
	}
	bm = m.G31
	if ab != bm {
		goto K
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac != 3 {
		o = ac
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ae {
		N = ad
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ae + 1
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = bn
T:
	C = *(*int32)(unsafe.Add(a, uint32(N)+4))
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		ag = N
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = af + 1
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = bo
U:
	O = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if ah <= 1073741823 {
		aq = C
		ar = B
		Q = O
		as = ah
		goto A
	}
	p = C
	q = B
	r = O
	goto l
n:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	f = A
	goto m
o:
	L = 0
	be = m.G1
	bf = Fn10103(m, l3, l1+l2<<2, b+104, L, b+100, l2, J, be+45129, L)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bf < L {
		goto R
	}
	if l2 != 0 {
		f = l
		goto m
	}
	if l != 0 {
		f = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z + 45129
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z + 100125
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, z+99579, b+80)
	a = m.M
	goto a
D:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < V {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = V + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	goto o
P:
	if o < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	al = m.G1
	if o == 1 {
		goto X
	}
	am = 20997
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al + am
	bw = m.G26
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, al+42843, b+16)
	a = m.M
	goto e
X:
	am = 100125
	goto Y
L:
	bB = m.G1
	n = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if n == 0 {
		H = 0
		S = bB + 100125
		T = 1
		goto i
	}
	bC = m.G1
	s = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if s == 0 {
		H = n
		S = bC + 20997
		T = 2
		goto i
	}
	bD = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bE = Fn10133(m, bD, 3)
	a = m.M
	if bE < 0 {
		aU = n
		aV = s
		aW = d
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		e = n
		g = j
		h = s
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		e = n
		g = j
		h = s
		goto c
	}
	aA = n
	aB = d
	aC = j
	aD = s
	goto y
J:
	aE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aE {
		aG = aE
		goto w
	}
	R = 1378
	goto k
G:
	if k != 0 {
		goto Z
	}
	R = 1380
	goto k
H:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aH + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = g
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = h
	t = k
	goto j
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = f
	bJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aK {
		goto ad
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = aK + 1
ad:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bL
	t = k
	goto j
}
func Fn10250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, bE, b, bF, Y, Z, aq, aa, bG, bH, j, D, bI, bJ, bK, E int32
	var ar, d, F, as, bL, bM, at, c, au, av, G, bN, bO, bP, aw, ax int32
	var ay, bQ, bR, az, aA, H, aB, bS, ab, I, aC, bT, aD, ac, aE, aF int32
	var q, bU, bV, bW, bX, ad, aG, aH, aI, bY, bZ, b0, J, aJ, K, aK int32
	var ae, aL, aM, aN, af, aO, r, s, t, aP, aQ, e, aR, aS, b1, b2 int32
	var L, i, aT, b3, k, b4, u, b5, b6, aU, aV, aW, aX, aY, aZ, f int32
	var g, h, a0, a1, b7, b8, b9, ca, a2, a3, a4, ag, a5, ah, a6, N int32
	var O, a7, P, ai, aj, a8, a9, cb, cc, cd, ce, cf, v, ba, bb, bc int32
	var bd, be, w, x, y, bf, bg, bh, bi, bj, ak, bk, bl, bm, Q, al int32
	var am, an, ao, R, S, T, U, V, bn, bo, bp, bq, br, bs, bt, l int32
	var n, o, p, bu, z, A, W, B, bv, bw, bx, by, bz, bA, X, bB int32
	var bC, bD, C int32
	var cg int64
	_, _, _, _, _ = bK, bP, bX, b0, cf
	ap = 0
	bE = m.G0
	b = bE - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	bF = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cg
	if l3 == ap {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto a
	}
	if Y == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 46796
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 100125
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, G+99579, b+48)
	a = m.M
a:
	bD = m.G1
	Fn9973(m, bD+46783, 1404, bD+2323)
	a = m.M
	C = 0
c:
	m.G0 = b + 112
	return C
o:
	if z == 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bv {
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	if bw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	if B == 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = by
	if by != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	bz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bz {
		goto p
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bA
	if bA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X == 0 {
		C = A
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bB {
		C = A
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bC
	if bC != 0 {
		C = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	C = A
	goto c
b:
	bu = m.G1
	Fn9973(m, bu+46783, p, bu+2323)
	a = m.M
	z = l
	A = 0
	W = n
	B = o
	goto o
q:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	l = bp
	n = br
	o = bs
	p = bt
	goto b
r:
	bn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bn {
		l = R
		n = T
		o = U
		p = V
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bo
	if bo != 0 {
		l = R
		n = T
		o = U
		p = V
		goto b
	}
	bp = R
	bq = S
	br = T
	bs = U
	bt = V
	goto q
g:
	R = an
	S = c
	T = d
	U = 0
	V = ao
	goto r
h:
	l = al
	n = d
	o = 0
	p = am
	goto b
K:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G32
	if ay == bQ {
		goto L
	}
	bR = m.G31
	if ay != bR {
		goto M
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if az != 3 {
		q = az
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aB {
		ab = aA
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aB + 1
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = bS
N:
	I = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aC {
		aD = ab
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aC + 1
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = bT
O:
	ac = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aE <= 1073741823 {
		aM = I
		aN = H
		af = ac
		aO = aE
		goto t
	}
	r = I
	s = H
	t = ac
u:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		f = r
		g = s
		h = t
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ == 0 {
		aW = r
		aX = c
		aY = s
		aZ = t
		goto v
	}
	f = r
	g = s
	h = t
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	b7 = m.G9
	if f == b7 {
		goto x
	}
	b8 = m.G10
	if f == b8 {
		goto x
	}
	b9 = m.G5
	if f != b9 {
		goto P
	}
x:
	ca = m.G9
	a3 = base.B2i32(f == ca)
Q:
	if a3 == 0 {
		goto R
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a4 < 1073741824 {
		ah = h
		a6 = a4
		goto y
	}
	N = h
z:
	O = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if O != 0 {
		goto S
	}
	R = f
	S = N
	T = g
	U = h
	V = 1407
	goto r
T:
	if j == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
	if F == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 2
A:
	as = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	at = 0
	c = m.Env.PyObject_VectorcallMethod(m, bM, b+104, int32(-2147483646), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto B
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if c != 0 {
		goto K
	}
	al = at
	am = 1406
	goto h
m:
	if l2 != 1 {
		goto J
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ar {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ar + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	d = E
	goto i
n:
	aa = 0
	bG = m.G1
	bH = Fn10103(m, l3, l1+l2<<2, b+104, aa, b+100, l2, Y, bG+46796, aa)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bH < aa {
		goto T
	}
	if l2 != 0 {
		d = j
		goto i
	}
	if j != 0 {
		d = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D + 46796
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D + 100125
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, D+99579, b+80)
	a = m.M
	goto a
I:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aq {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aq + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	goto n
C:
	if w == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if y == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	bj = 1406
	ak = 0
	if x == ak {
		al = ak
		am = bj
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bk {
		al = ak
		am = bj
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	bm = 1406
	Q = 0
	if bl != 0 {
		l = Q
		n = d
		o = Q
		p = bm
		goto b
	}
	bp = Q
	bq = x
	br = d
	bs = Q
	bt = bm
	goto q
D:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	w = ba
	x = bc
	y = bb
	goto C
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	cb = Fn10135(m)
	a = m.M
	if cb != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	cc = m.G1
	cd = m.G26
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, cc+42843, b+32)
	a = m.M
W:
	v = 0
	if i == v {
		w = P
		x = v
		y = v
		goto C
	}
	ba = P
	bb = v
	bc = v
	goto D
v:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	f = aW
	g = aY
	h = aZ
	goto d
X:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto G
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(b2)+112))
	i = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if i != 0 {
		goto Y
	}
	aT = 0
	P = aT
	ai = b1 + 20997
	aj = aT
	goto l
H:
	an = 0
	ao = 1406
	goto g
M:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto X
	}
	goto H
t:
	*(*int32)(unsafe.Add(a, uint32(af))) = aO + 1
	r = aM
	s = aN
	t = af
	goto u
Z:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aJ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aJ + 1
aa:
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aK {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aK + 1
ab:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= aL {
		r = K
		s = J
		t = ae
		goto u
	}
	aM = K
	aN = J
	af = ae
	aO = aL
	goto t
s:
	if q < 4 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	bU = m.G1
	bV = m.G26
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, bU+99663, b)
	a = m.M
	goto H
L:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF == 3 {
		goto Z
	}
	q = aF
	goto s
ac:
	ad = 0
	aG = 1406
	if q < ad {
		an = ad
		ao = aG
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	aH = m.G1
	if q == 1 {
		goto ad
	}
	aI = 20997
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH + aI
	bY = m.G26
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, aH+42843, b+16)
	a = m.M
	an = ad
	ao = aG
	goto g
ad:
	aI = 100125
	goto ae
Y:
	b3 = m.G1
	k = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if k == 0 {
		P = 0
		ai = b3 + 100125
		aj = 1
		goto l
	}
	b4 = m.G1
	u = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if u == 0 {
		P = k
		ai = b4 + 20997
		aj = 2
		goto l
	}
	b5 = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b6 = Fn10133(m, b5, 3)
	a = m.M
	if b6 < 0 {
		ba = k
		bb = u
		bc = e
		goto D
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		f = k
		g = i
		h = u
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		f = k
		g = i
		h = u
		goto d
	}
	aW = k
	aX = e
	aY = i
	aZ = u
	goto v
P:
	a2 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= a2 {
		a3 = a2
		goto Q
	}
	l = f
	n = g
	o = h
	p = 1407
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(ah))) = a6 + 1
	N = ah
	goto z
R:
	ag = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a5 {
		N = ag
		goto z
	}
	ah = ag
	a6 = a5
	goto y
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a7 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = g
	z = f
	A = O
	W = g
	B = h
	goto o
}
func Fn10852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, a9, b, ba, aa, ab, an, ac, bb, bc, l, K, bd, be, bf, L int32
	var ao, i, bg, ap, bh, aq, bi, N, bj, bk, bl, ar, as, bm, d, at int32
	var bn, bo, c, au, ad, av, aw, ax, bp, bq, br, bs, ay, az, aA, O int32
	var ae, bt, bu, q, aB, aC, t, f, bv, bw, P, u, bx, Q, by, bz int32
	var v, bA, R, aD, bB, bC, af, aE, j, bD, bE, S, aF, aG, bF, aH int32
	var bG, bH, bI, bJ, n, ag, bK, bL, w, bM, aI, ah, bN, aJ, bO, bP int32
	var x, T, aK, bQ, bR, ai, e, y, z, A, B, r, aL, aM, C, D int32
	var E, F, aN, aO, G, H, I, U, V, W, aP, aQ, o, p, aR, aS int32
	var bS, bT, X, Y, aT, aU, aV, aW, aX, s, aY, aZ, a0, aj, ak, a1 int32
	var al, g, h, a2, a3, a4, a5, k, Z, a6, a7, a8, J int32
	var bU int64
	_, _ = bf, bl
	am = 0
	a9 = m.G0
	b = a9 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	ba = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	if l3 == am {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto a
	}
	if aa == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 100125
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, N+99579, b)
	a = m.M
a:
	a8 = m.G1
	Fn10624(m, a8+83576, 527, a8+2289)
	a = m.M
	J = 0
d:
	m.G0 = b + 64
	return J
o:
	if d == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, bo, b+56, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto i
	}
	ad = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		aw = ad
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto i
	}
	aw = av
C:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if c == 0 {
		goto p
	}
	bp = m.G9
	if c == bp {
		goto q
	}
	bq = m.G10
	if c == bq {
		goto q
	}
	br = m.G5
	if c != br {
		goto D
	}
q:
	bs = m.G9
	aA = base.B2i32(c == bs)
E:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA != 0 {
		goto F
	}
	if 1073741823 < O {
		f = c
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
	f = c
r:
	bv = m.G5
	bw = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[146])))
	u = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if f != bv {
		goto G
	}
	if Q == 0 {
		goto H
	}
	by = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, u, P)
	a = m.M
	v = by
I:
	bA = m.G5
	if v != 0 {
		goto J
	}
	aj = 531
	ak = bA
s:
	a1 = m.G1
	Fn10624(m, a1+83576, aj, a1+2289)
	a = m.M
	al = ak
t:
	g = 0
	h = al
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto u
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if h == 0 {
		k = g
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		k = g
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		k = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z == 0 {
		J = k
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a6 {
		J = k
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a7
	if a7 != 0 {
		J = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	J = k
	goto d
K:
	bm = m.Env.PyObject_GetAttr(m, i, ap)
	a = m.M
	d = bm
	goto o
L:
	if l == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
j:
	bg = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[144])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if aq == 0 {
		goto K
	}
	bi = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, i, ap)
	a = m.M
	d = bi
	goto o
m:
	if l2 != 1 {
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ao {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	i = L
	goto j
n:
	ac = 0
	bb = m.G1
	bc = Fn10751(m, l3, l1+l2<<2, b+56, ac, b+52, l2, aa, bb+84038, ac)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bc < ac {
		goto L
	}
	if l2 != 0 {
		i = l
		goto j
	}
	if l != 0 {
		i = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 100125
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, K+99579, b+32)
	a = m.M
	goto a
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < an {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = an + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	goto n
O:
	a0 = m.G1
	Fn10624(m, a0+83576, 529, a0+2289)
	a = m.M
	al = ay
	goto t
p:
	aZ = m.G1
	Fn10624(m, aZ+83576, 528, aZ+2289)
	a = m.M
	k = 0
	goto e
D:
	ay = 0
	az = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if az < ay {
		goto O
	}
	aA = az
	goto E
F:
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
P:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bu, b+56, int32(-2147483647), ae)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if q == 0 {
		aj = 529
		ak = ae
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
	if t == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	if t != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	f = q
	goto r
c:
	aY = m.G1
	Fn10624(m, aY+83576, s, aY+2289)
	a = m.M
	al = f
	goto t
w:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	s = aW
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[148])))
	X = m.Env.PyUnicode_Format(m, bT, e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if X == 0 {
		goto R
	}
	if 1073741823 < Y {
		g = X
		h = f
		goto b
	}
	aT = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		g = X
		h = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = X
	h = f
	goto b
f:
	if p == 0 {
		s = o
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		s = o
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS == 0 {
		aW = o
		aX = p
		goto w
	}
	s = o
	goto c
x:
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aP {
		o = U
		p = V
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aQ
	if aQ != 0 {
		o = U
		p = V
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	o = U
	p = V
	goto f
g:
	if I == 0 {
		o = G
		p = H
		goto f
	}
	U = G
	V = H
	W = I
	goto x
l:
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aN {
		G = C
		H = D
		I = E
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aO
	if aO != 0 {
		G = C
		H = D
		I = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	G = C
	H = D
	I = E
	goto g
h:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if B == 0 {
		G = y
		H = z
		I = A
		goto g
	}
	C = y
	D = z
	E = A
	F = B
	goto l
G:
	if Q == 0 {
		goto S
	}
	bI = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, u, P)
	a = m.M
	n = bI
T:
	if n != 0 {
		goto U
	}
	aj = 534
	ak = f
	goto s
H:
	bz = m.Env.PyObject_GetAttr(m, u, P)
	a = m.M
	v = bz
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	aD = 531
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[149])))
	af = Fn10622(m, bC, b+60, -2147483647, R)
	a = m.M
	if af == 0 {
		aE = 0
		y = aD
		z = R
		A = aE
		B = aE
		r = v
		goto h
	}
	j = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if j == 0 {
		y = aD
		z = R
		A = af
		B = 0
		r = v
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = v
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[150])))
	S = m.Env.PyUnicode_Format(m, bE, j)
	a = m.M
	if S == 0 {
		aF = 0
		C = 531
		D = aF
		E = aF
		F = j
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	bF = m.G5
	if 1073741823 < aG {
		g = S
		h = bF
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	bG = m.G5
	if aH != 0 {
		g = S
		h = bG
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bH = m.G5
	g = S
	h = bH
	goto b
S:
	bJ = m.Env.PyObject_GetAttr(m, u, P)
	a = m.M
	n = bJ
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[149])))
	w = Fn10622(m, bL, b+60, -2147483647, ag)
	a = m.M
	if w == 0 {
		U = 534
		V = ag
		W = n
		goto x
	}
	bM = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[146])))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aJ == 0 {
		goto V
	}
	bO = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, ah, aI)
	a = m.M
	x = bO
W:
	if x != 0 {
		goto X
	}
	C = 534
	D = 0
	E = n
	F = w
	goto l
V:
	bP = m.Env.PyObject_GetAttr(m, ah, aI)
	a = m.M
	x = bP
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	aK = 534
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[149])))
	ai = Fn10622(m, bR, b+60, -2147483647, T)
	a = m.M
	if ai == T {
		y = aK
		z = T
		A = n
		B = w
		r = x
		goto h
	}
	e = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if e != 0 {
		goto Q
	}
	y = aK
	z = ai
	A = n
	B = w
	r = x
	goto h
R:
	if 1073741823 < Y {
		s = 533
		goto c
	}
	aU = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	aV = 533
	if aU != 0 {
		s = aV
		goto c
	}
	aW = aV
	aX = e
	goto w
}
func Fn11053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a6, b, X, u, Y, J, Z, K, aa, L, ab, a7, a8, N, ac int32
	var O, ad, P, ae, v, a9, ba, bb, bc, bd, af, ag, Q, R, be, S int32
	var T, k, l, bf, bg, bh, bi, ah, ai, w, U, bj, n, aj, bk, ak int32
	var al, p, bl, bm, am, an, ao, ap, aq, c, ar, as, bn, bo, d, at int32
	var au, av, x, aw, bp, ax, ay, h, bq, br, az, aA, aB, aC, g, aD int32
	var aE, bs, q, bt, bu, bv, bw, bx, i, aF, aG, aH, aI, by, bz, y int32
	var z, aJ, r, A, aK, aL, aM, aN, aO, V, aP, e, f, aQ, o, j int32
	var aR, aS, B, aT, aU, C, aV, aW, D, aX, aY, s, E, bA, bB, bC int32
	var F, aZ, a0, G, a1, a2, H, a3, a4, a5, t int32
	var bD, bE, I int64
	_, _, _, _ = bb, bl, bq, bC
	W = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	X = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == W {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto m
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 33778
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 20997
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, v+99579, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if G == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	a5 = m.G1
	Fn10885(m, a5+33763, 225, a5+2805)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 33778
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 20997
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, E+99579, b+32)
	a = m.M
	goto c
A:
	s = l + 2
	goto b
B:
	s = l + 3
	goto b
C:
	s = l2 + R
	goto b
f:
	ai = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[153])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[154])))
	if aj < 1 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bk != 12 {
		goto p
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[154]))) = al
	p = *(*int32)(unsafe.Add(a, uint32(ak+931188+al<<2)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	bl = m.Env.PyObject_Init(m, p, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
E:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	d = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if d != 0 {
		goto G
	}
	e = c
	f = 230
a:
	aQ = m.G1
	Fn10885(m, aQ+33763, f, aQ+2805)
	a = m.M
	o = e
	j = 0
i:
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto r
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		t = j
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		t = j
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		t = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = j
	goto e
s:
	af = 3
	ag = l2 & af
	if ag == af {
		T = l2
		goto H
	}
	Q = b + 80 + l2<<2
	R = 0
I:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto C
	}
	S = R + 1
	if ag^S != 3 {
		Q = Q + 4
		R = S
		goto I
	}
	T = l2 + S
H:
	if uint32(l2) < 3 {
		goto f
	}
	k = b + 80 + T<<2
	l = T
J:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if bf == 0 {
		s = l
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bg != 0 {
		goto K
	}
	s = l + 1
	goto b
x:
	bc = m.G1
	bd = Fn11038(m, l3, Y, b+64, b+80, l2, u, bc+33778)
	a = m.M
	if bd < 0 {
		goto c
	}
	goto s
m:
	if l2 != 3 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto f
n:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	a7 = m.G1
	a8 = Fn11038(m, l3, Y, b+64, b+80, l2, u, a7+33778)
	a = m.M
	if a8 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
o:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	goto n
y:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto o
K:
	bh = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bh == 0 {
		goto A
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bi == 0 {
		goto B
	}
	ah = l + 4
	if ah != 3 {
		k = k + 16
		l = ah
		goto J
	}
	goto f
p:
	bm = *(*int32)(unsafe.Add(a, uint32(w)+152))
	am = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if am != 0 {
		c = am
		goto D
	}
	an = 225
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		e = ao
		f = an
		goto a
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	e = aq
	f = an
	goto a
G:
	av = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[157])))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[158])))
	if aw < 1 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bp != 32 {
		goto t
	}
	ax = m.G1
	ay = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[158]))) = ay
	h = *(*int32)(unsafe.Add(a, uint32(ax+931188+ay<<2)+uint32(_consts[159])))
	I = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(h))) = I
	bq = m.Env.PyObject_Init(m, h, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	g = h
R:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
S:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + 1
T:
	bs = m.G2
	q = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[160])))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[161])))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[162])))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[163])))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[164])))
	i = Fn11051(m, bt, bs+6084, bu, g, bv, bw, bx)
	a = m.M
	if i == 0 {
		r = g
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[165])))
	y = m.Env.PyBytes_Join(m, bz, i)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if y == 0 {
		goto U
	}
	if 1073741823 < z {
		o = c
		j = y
		goto i
	}
	aJ = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		o = c
		j = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = c
	j = y
	goto i
U:
	V = 228
	if 1073741823 < z {
		e = c
		f = V
		goto a
	}
	aP = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		e = c
		f = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = c
	f = V
	goto a
l:
	A = 229
	aK = m.G1
	Fn10885(m, aK+24148, A, aK+2805)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		e = c
		f = A
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		e = c
		f = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = c
	f = A
	goto a
t:
	br = *(*int32)(unsafe.Add(a, uint32(x)+152))
	az = m.T0[br].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if az != 0 {
		g = az
		goto R
	}
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		r = aA
		goto l
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	r = aC
	goto l
}
func Fn11618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, R, a3, u, S, F, T, G, U, a4, a5, H, V, I, W int32
	var v, a6, a7, a8, a9, ba, X, J, K, Y, bb, Z, aa, L, j, k int32
	var bc, bd, be, bf, ab, ac, c, ad, bg, bh, w, ae, af, ag, ah, bi int32
	var ai, bj, aj, bk, bl, e, g, ak, bm, N, bn, n, al, am, bo, bp int32
	var bq, an, d, ao, br, bs, o, ap, aq, bt, bu, O, P, ar, as, at int32
	var au, p, l, av, aw, q, ax, ay, az, aA, aB, aC, aD, aE, x, Q int32
	var bv, bw, bx, aF, aG, by, bz, h, aH, aI, aJ, aK, bA, bB, y, z int32
	var aL, aM, r, aN, aO, aP, aQ, aR, f, aS, i, A, aT, aU, B, aV int32
	var aW, s, C, bC, bD, bE, D, aX, aY, E, aZ, a0, a1, t int32
	var bF int64
	_, _ = a8, bE
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	bF = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	if l3 == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto l
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto m
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 52891
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 20997
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, v+99579, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	a1 = m.G1
	Fn11523(m, a1+52861, 51, a1+2439)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 52891
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 20997
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, C+99579, b+32)
	a = m.M
	goto c
E:
	s = j + 2
	goto b
F:
	s = j + 3
	goto b
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if w != 0 {
		goto H
	}
	f = 63
a:
	aS = m.G1
	Fn11523(m, aS+52861, f, aS+2439)
	a = m.M
	i = 0
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		t = i
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		t = i
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		t = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = i
	goto e
o:
	X = (2 - l2) & 3
	if X == 0 {
		L = l2
		goto I
	}
	J = l2
	K = b + 56 + l2<<2
	Y = X
J:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if bb == 0 {
		s = J
		goto b
	}
	Z = J + 1
	aa = Y + -1
	if aa != 0 {
		J = Z
		K = K + 4
		Y = aa
		goto J
	}
	L = Z
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = L
	k = b + 56 + L<<2
K:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if bc == 0 {
		s = j
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bd != 0 {
		goto L
	}
	s = j + 1
	goto b
B:
	a9 = m.G1
	ba = Fn11608(m, l3, S, b+64, b+56, l2, u, a9+52891)
	a = m.M
	if ba < 0 {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto D
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto f
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	a4 = m.G1
	a5 = Fn11608(m, l3, S, b+64, b+56, l2, u, a4+52891)
	a = m.M
	if a5 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto m
L:
	be = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bf == 0 {
		goto F
	}
	ab = j + 4
	if ab != 2 {
		j = ab
		k = k + 16
		goto K
	}
	goto f
H:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	bi = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[169])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if aj == 0 {
		goto Q
	}
	bk = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	e = bk
R:
	g = 64
	if e == 0 {
		f = g
		goto a
	}
	ak = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[170])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[171])))
	bn = *(*int32)(unsafe.Add(a, uint32(N)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bm, N, bn)
	a = m.M
	if n == 0 {
		goto S
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		d = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = al + 1
	d = n
q:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	o = m.Env.PyObject_VectorcallMethod(m, bs, b+64, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if o == 0 {
		r = d
		goto s
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = m.G23
	if bt == bu {
		goto U
	}
	p = d
	l = 0
	av = b + 68
	aw = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	q = Fn11548(m, p, av, aw)
	a = m.M
	if l == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if q == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aD = b + 68
	aE = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[173])))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[174])))
	if Q != bv {
		goto W
	}
	aF = 24
X:
	aG = *(*int32)(unsafe.Add(a, uint32(x+aF)))
	if aG == 0 {
		goto v
	}
	by = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, aD, -2147483646, 0)
	a = m.M
	h = by
Y:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if h == 0 {
		f = g
		goto a
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[175])))
	y = m.Env.PyUnicode_Join(m, bB, h)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if y == 0 {
		goto Z
	}
	if 1073741823 < z {
		i = y
		goto h
	}
	aL = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		i = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = y
	goto h
Q:
	bl = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	e = bl
	goto R
y:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	f = g
	goto a
s:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if r == 0 {
		f = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aP {
		f = g
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ
	if aQ != 0 {
		f = g
		goto a
	}
	aR = r
	goto y
k:
	r = 0
	goto s
S:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto aa
	}
	bo = m.G18
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, am, bp)
	a = m.M
	if bq == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	an = Fn11526(m, N)
	a = m.M
	if an == 0 {
		goto k
	}
	d = an
	goto q
U:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
ab:
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = as + 1
ac:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto A
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	p = O
	l = P
	av = b + 64
	aw = 2
	goto V
v:
	bz = m.Env.PyObject_VectorcallDict(m, x, aD, int32(-2147483646), int32(0))
	a = m.M
	h = bz
	goto Y
W:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+85)))
	if bw&8 == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	aF = bx
	goto X
Z:
	if 1073741823 < z {
		f = g
		goto a
	}
	aM = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		f = g
		goto a
	}
	aR = h
	goto y
}
